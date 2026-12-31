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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 13033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 29282
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, a4+107279, b+32)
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
	Fn1659(m, ht+13012, 98, ht+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 13033
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29282
	jR = m.G16
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, bB+107279, b+64)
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
	hD = Fn1705(m, l3, cM, b+96, bQ, b+128, l2, a3, hC+13033, bQ)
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
	hy = Fn1705(m, l3, cM, b+96, bL, b+128, l2, a3, hx+13033, bL)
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
	Fn1659(m, g6+13012, N, g6+2352)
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
	il = m.Env.Py_EnterRecursiveCall(m, ik+14230)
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
	m.Env.PyErr_SetString(m, ip, in+53532)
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
	Fn1659(m, fH+13012, ab, fH+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = fK + 44492
	ju = m.G43
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fK+10711, b)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jI
		jJ = m.G16
		jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
		jL = m.Env.PyErr_Format(m, jK, f0+29047, b+16)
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
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gQ, b, co, aQ, cp, bx, cq, by, cr, bz, cs, bA, gR, gS, bB int32
	var ct, bC, cu, bD, cv, aR, gT, gU, gV, bE, gW, gX, cw, cx, bF, bG int32
	var gY, bH, bI, ac, ad, gZ, g0, g1, g2, cy, d, S, c, bJ, cz, g3 int32
	var g4, g5, g6, cA, cB, cC, cD, g7, g8, cE, g9, ha, hb, k, cF, cG int32
	var hc, bK, hd, as, cH, cI, he, hf, hg, cJ, B, hh, cK, hi, cL, hj int32
	var hk, t, aS, cM, cN, hl, hm, aT, aU, cO, cP, cQ, cR, ae, at, cS int32
	var cT, bL, u, cU, cV, cW, cX, cY, cZ, hn, ho, c0, aV, c1, hp, c2 int32
	var hq, hr, hs, bM, aW, c3, c4, c5, c6, c7, c8, bN, ht, hu, hv, hw int32
	var c9, aX, da, hx, hy, hz, db, hA, bO, hB, au, dc, dd, hC, hD, hE int32
	var de, bP, hF, hG, df, hH, hI, hJ, bQ, av, hK, bR, T, hL, dg, bS int32
	var dh, bT, di, hM, U, l, n, dj, dk, hN, bU, hO, aw, dl, dm, hP int32
	var hQ, hR, dn, v, hS, do, hT, dp, hU, hV, w, aY, dq, hW, hX, af int32
	var ag, dr, ds, bV, bW, dt, du, G, V, aZ, a0, dv, ah, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, f, dK, hY, hZ, h0 int32
	var dL, a1, dM, dN, dO, ai, a2, dP, dQ, bX, dR, h1, a3, W, H, h2 int32
	var dS, h3, h4, h5, h6, h7, bY, dT, bZ, dU, h8, dV, b0, dW, h9, ia int32
	var b1, b2, dX, ib, dY, ic, id, ie, e, a4, dZ, ig, b3, ih, ax, d0 int32
	var d1, ii, ij, ik, d2, C, il, d3, im, d4, in, io, D, d5, d6, ip int32
	var iq, ay, az, d7, d8, b4, b5, d9, ea, I, X, a5, a6, ir, is, eb int32
	var o, ec, ed, ee, ef, it, iu, eg, a7, eh, iv, ei, iw, ix, iy, ej int32
	var a8, ek, el, em, en, eo, ep, a9, iz, iA, iB, iC, eq, iD, b6, iE int32
	var aA, er, es, iF, iG, iH, et, E, iI, eu, iJ, ev, iK, iL, F, b7 int32
	var ew, ex, iM, iN, aB, aC, ey, ez, b8, b9, eA, eB, J, Y, ba, bb int32
	var ca, aj, eC, eD, eE, eF, eG, eH, iO, iP, iQ, eI, eJ, eK, iR, eL int32
	var iS, cb, eM, eN, cc, eO, eP, cd, eQ, eR, eS, bc, eT, eU, eV, eW int32
	var eX, iT, eY, iU, eZ, iV, iW, e0, e1, iX, ce, iY, aD, e2, e3, iZ int32
	var i0, i1, e4, cf, e5, e6, Z, i2, e7, i3, e8, i4, i5, x, e9, fa int32
	var fb, i6, i7, fc, i8, i9, ja, bd, jb, jc, be, cg, fd, fe, ff, fg int32
	var aE, fh, fi, fj, fk, jd, bf, fl, fm, ch, fn, fo, fp, fq, fr, aF int32
	var fs, je, jf, jg, ft, fu, fv, fw, jh, ji, fx, jj, jk, jl, aa, fy int32
	var fz, jm, jn, ak, fA, fB, fC, fD, fE, fF, fG, fH, fI, jo, jp, jq int32
	var fJ, fK, fL, fM, fN, fO, ci, fP, fQ, aG, aH, aI, aJ, fR, al, am int32
	var an, ao, ap, fS, bg, fT, fU, fV, fW, fX, fY, ab, jr, fZ, js, f0 int32
	var jt, ju, y, cj, f1, f2, jv, jw, bh, ck, f3, f4, f5, f6, aq, f7 int32
	var aK, f8, cl, ar, f9, ga, gb, gc, cm, gd, jx, jy, jz, ge, gf, gg int32
	var gh, gi, g, h, i, gj, aL, aM, gk, bi, bj, bk, bl, bm, gl, gm int32
	var K, L, N, O, P, bn, gn, gp, p, Q, z, q, r, R, bo, gq int32
	var gr, gs, gt, bp, gu, gv, gw, gx, gy, gz, gA, s, A, j, gB, gC int32
	var bq, gD, gE, br, gF, gG, bs, gH, gI, aN, bt, jA, jB, jC, bu, gJ int32
	var gK, bv, gL, gM, bw, gN, gO, gP, aO, aP int32
	var jD, jE int64
	_, _ = gV, jC
	cn = 0
	gQ = m.G0
	b = gQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	co = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == cn {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto j
	}
	if aQ == 0 {
		goto U
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 29282
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aR+107279, b)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bv == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	gP = m.G1
	Fn2266(m, gP+65321, 290, gP+777)
	a = m.M
	aO = 0
	aP = b
l:
	m.G0 = aP + 112
	return aO
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 29282
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bt+107279, b+32)
	a = m.M
	goto j
aW:
	aN = ad + 2
	goto e
aX:
	aN = ad + 3
	goto e
aY:
	aN = l2 + bG
	goto e
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
aZ:
	g3 = m.G26
	if c == g3 {
		goto X
	}
	g4 = m.G14
	if c == g4 {
		goto X
	}
	g5 = m.G5
	if c != g5 {
		goto a0
	}
X:
	g6 = m.G26
	cC = base.B2i32(c == g6)
a1:
	if cC != 0 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G9
	g8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[20])))
	if cD == g7 {
		goto a3
	}
	g9 = m.G10
	if cD != g9 {
		goto a4
	}
a3:
	ha = Fn2392(m, d, cE)
	a = m.M
	k = ha
a5:
	if k != 0 {
		goto a6
	}
	g = 0
	h = c
	i = 293
a:
	gj = 0
	K = g
	L = h
	N = gj
	O = gj
	P = i
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	p = K
	Q = L
	z = b
	q = N
	r = O
	R = P
c:
	bo = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bo == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bp == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	gA = m.G1
	Fn2266(m, gA+65321, R, gA+777)
	a = m.M
	s = 0
	A = Q
	j = z
d:
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gB {
		goto Y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gC
	if gC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if bq == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if br == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if bs == 0 {
		aO = s
		aP = j
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gH {
		aO = s
		aP = j
		goto l
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI
	if gI != 0 {
		aO = s
		aP = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aO = s
	aP = j
	goto l
Z:
	cw = 3
	cx = l2 & cw
	if cx == cw {
		bI = l2
		goto a7
	}
	bF = b + 88 + l2<<2
	bG = 0
a8:
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gY == 0 {
		goto aY
	}
	bH = bG + 1
	if cx^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a8
	}
	bI = l2 + bH
a7:
	if uint32(l2) < 3 {
		goto m
	}
	ac = b + 88 + bI<<2
	ad = bI
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gZ == 0 {
		aN = ad
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if g0 != 0 {
		goto ba
	}
	aN = ad + 1
	goto e
aT:
	bE = 0
	gW = m.G1
	gX = Fn2356(m, l3, cp, b+64, bE, b+88, l2, aQ, gW+65493, bE)
	a = m.M
	if gX < bE {
		goto j
	}
	goto Z
U:
	if l2 != 3 {
		goto aV
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	goto m
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = 0
	gR = m.G1
	gS = Fn2356(m, l3, cp, b+64, bA, b+88, l2, aQ, gR+65493, bA)
	a = m.M
	if gS < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto Z
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cr {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cr + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	goto V
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	goto W
ba:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if g1 == 0 {
		goto aW
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if g2 == 0 {
		goto aX
	}
	cy = ad + 4
	if cy != 3 {
		ac = ac + 16
		ad = cy
		goto a9
	}
	goto m
aa:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	K = bi
	L = c
	N = bk
	O = bl
	P = bm
	goto n
f:
	gk = 0
	bi = aL
	bj = k
	bk = gk
	bl = gk
	bm = aM
	goto aa
ab:
	aL = 0
	aM = 293
	goto f
a0:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cA <= cB {
		cC = cB
		goto a1
	}
	g = cA
	h = c
	i = 292
	goto a
ac:
	jr = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[21])))
	js = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if f0 == 0 {
		goto bh
	}
	jt = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, ab, fZ)
	a = m.M
	y = jt
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	cj = 296
	if y == 0 {
		g = aX
		h = c
		i = cj
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f1 {
		goto ad
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f2
	if f2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jw = m.G32
	if jv == jw {
		goto bj
	}
	aq = 0
	f7 = b + 68
	aK = y
	f8 = -2147483648
bk:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = Fn2257(m, aK, f7, f8, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	if aq == cl {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	gb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if ar == cm {
		g = cm
		h = c
		i = cj
		goto a
	}
	gd = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[22])))
	jz = m.Env.PyObject_SetItem(m, d, jy, ar)
	a = m.M
	if jz < gd {
		g = gd
		h = c
		i = cj
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		s = gg
		A = c
		j = b
		goto d
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	s = gi
	A = c
	j = b
	goto d
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bl
	}
	f = c
o:
	dK = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[23])))
	h0 = m.Env.PyObject_SetItem(m, d, hZ, f)
	a = m.M
	if dK <= h0 {
		goto bm
	}
	g = dK
	h = f
	i = 307
	goto a
a4:
	hb = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	k = hb
	goto a5
a6:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
	bK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[25])))
	hd = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bK, hd)
	a = m.M
	if as == cF {
		goto bn
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cH {
		B = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + 1
	B = as
ag:
	hh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[26])))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cL == 0 {
		goto bo
	}
	hj = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, B, cK)
	a = m.M
	t = hj
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aS = 293
	if t == 0 {
		aL = B
		aM = aS
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	hl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hm = m.G32
	if hl == hm {
		goto bq
	}
	ae = 0
	at = t
	cS = b + 68
	cT = -2147483648
br:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	u = Fn2257(m, at, cS, cT, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if ae == bL {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	if u == cZ {
		aL = cW
		aM = aS
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ho = m.G11
	if hn != ho {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= aV {
		goto aj
	}
	if aV <= c0>>1 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV + 1
	hp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hp+aV<<2))) = u
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[23])))
	hv = m.G5
	hw = m.Env.PyObject_SetItem(m, d, hu, hv)
	a = m.M
	if bN <= hw {
		goto bu
	}
	c9 = 0
	p = c9
	Q = c
	z = b
	q = bN
	r = c9
	R = 294
	goto c
bn:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bv
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cI, hf)
	a = m.M
	if hg == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cJ = Fn2273(m, bK)
	a = m.M
	if cJ == 0 {
		goto ab
	}
	B = cJ
	goto ag
bo:
	hk = m.Env.PyObject_GetAttr(m, B, cK)
	a = m.M
	t = hk
	goto bp
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cO + 1
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto am
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ae = aT
	at = aU
	cS = b + 64
	cT = 1
	goto br
bs:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bM = 0
	aW = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), bM)
	a = m.M
	if aW == bM {
		aL = bM
		aM = aS
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto p
aj:
	c2 = 0
	hq = m.Env.PyList_Append(m, k, u)
	a = m.M
	if hq < c2 {
		aL = c2
		aM = aS
		goto f
	}
	goto p
bu:
	aX = 0
	da = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
	hy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	hz = m.Env.PyObject_SetItem(m, d, hx, hy)
	a = m.M
	if !(aX <= hz) {
		g = aX
		h = c
		i = 295
		goto a
	}
	db = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[24])))
	bO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
	hB = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bO, hB)
	a = m.M
	if au == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	ab = au
	goto ac
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto an
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dd, hD)
	a = m.M
	if hE != 0 {
		goto bA
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	g = de
	h = c
	i = 296
	goto a
an:
	bP = Fn2273(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if bP != 0 {
		ab = bP
		goto ac
	}
	g = aX
	h = c
	i = 296
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
g:
	fS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = U
	if bg == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if am == 0 {
		K = al
		L = c
		N = an
		O = ao
		P = ap
		goto n
	}
	bi = al
	bj = am
	bk = an
	bl = ao
	bm = ap
	goto aa
h:
	fR = 0
	al = fR
	am = fR
	an = aH
	ao = aI
	ap = aJ
	goto g
i:
	aH = ai
	aI = 0
	aJ = aG
	goto h
ao:
	al = 0
	am = e
	an = fP
	ao = fQ
	ap = a4
	goto g
G:
	fP = ci
	fQ = 0
	goto ao
ap:
	aH = 0
	aI = a9
	aJ = 305
	goto h
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[31])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == e0 {
		goto bB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	Z = aD
bD:
	i2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[32])))
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e8 == 0 {
		goto bE
	}
	i4 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, Z, e7)
	a = m.M
	x = i4
bF:
	if x != 0 {
		goto bG
	}
	g = 0
	h = f
	i = 308
	goto a
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == ai {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
H:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	dR = *(*int32)(unsafe.Add(a, uint32(av)+88))
	h1 = m.G34
	a3 = 301
	if dR == bX {
		aG = a3
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h1)))
	if W == H {
		goto I
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(h2)+84))
	if dS&67108864 == 0 {
		goto bH
	}
	h3 = Fn2402(m, W, H)
	a = m.M
	b1 = h3
aq:
	if b1 == 0 {
		aG = a3
		goto i
	}
I:
	b2 = m.G1
	Fn2266(m, b2+65321, 301, b2+777)
	a = m.M
	Fn2389(m, av, b+108, b+100, b+104)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ib = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	if dX == ib {
		goto bI
	}
	ic = m.G10
	if dX != ic {
		goto bJ
	}
bI:
	id = Fn2392(m, d, dY)
	a = m.M
	e = id
bK:
	a4 = 303
	if e == 0 {
		aG = a4
		goto i
	}
	dZ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b3, ih)
	a = m.M
	if ax == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d0 + 1
	C = ax
ar:
	il = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[33])))
	im = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if d4 == 0 {
		goto bM
	}
	in = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, C, d3)
	a = m.M
	D = in
bN:
	if D == 0 {
		fP = ai
		fQ = C
		goto ao
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iq = m.G32
	if ip == iq {
		goto bO
	}
	I = 0
	X = D
	a5 = -2147483647
	a6 = bQ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	eb = 0
	o = Fn2257(m, X, a6, a5, eb)
	a = m.M
	if I == eb {
		goto K
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if o != 0 {
		goto bP
	}
	ci = 0
	goto G
au:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto b
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto b
	}
	dO = a1
	goto au
bR:
	if 1073741823 < aY {
		goto b
	}
	dL = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL == 0 {
		dO = v
		goto au
	}
	goto b
bl:
	df = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[28])))
	hJ = m.Env.PyObject_SetItem(m, d, hI, c)
	a = m.M
	if !(df <= hJ) {
		g = df
		h = c
		i = 299
		goto a
	}
	bQ = b + 68
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = hK
bS:
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	if T == 0 {
		goto bT
	}
	hL = m.G5
	if T != hL {
		goto bU
	}
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dg != 0 {
		bR = dg
		goto bS
	}
	bS = 0
	U = bS
	l = bS
	n = bS
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[24])))
	bU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	hO = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bU, hO)
	a = m.M
	if aw == dj {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	v = aw
av:
	hS = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[35])))
	hT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dp == 0 {
		goto bX
	}
	hU = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, v, do)
	a = m.M
	w = hU
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto bR
	}
	if 1073741823 < aY {
		goto aw
	}
	dq = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = m.G32
	if hW == hX {
		goto bZ
	}
	G = 0
	V = w
	aZ = bQ
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	dv = 0
	ah = Fn2257(m, V, aZ, a0, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if G == dv {
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ax
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ah == dA {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if l == dD {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if n == 0 {
		f = ah
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		f = ah
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		f = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = ah
	goto o
bU:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dh + 1
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < di {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = di + 1
b1:
	hM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = bT
	n = hM
	goto bV
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto b2
	}
	hP = m.G20
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dm, hQ)
	a = m.M
	if hR == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dn = Fn2273(m, bU)
	a = m.M
	if dn == 0 {
		goto b
	}
	v = dn
	goto av
bX:
	hV = m.Env.PyObject_GetAttr(m, v, do)
	a = m.M
	w = hV
	goto bY
bZ:
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ds + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	bV = 2
	bW = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = af
	V = ag
	aZ = bW
	a0 = bV
	goto L
bH:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+84))
	if -1 < h5 {
		goto q
	}
	if -1 < dS {
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h6&1073741824 == 0 {
		goto q
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if h7&64 == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bY == 0 {
		goto b5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if dT < 1 {
		aG = a3
		goto i
	}
	bZ = bY + 16
	dU = dT
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if h8 == H {
		goto I
	}
	dV = dU + -1
	if dV == 0 {
		aG = a3
		goto i
	}
	bZ = bZ + 4
	dU = dV
	goto b6
q:
	ia = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	b1 = ia
	goto aq
b5:
	b0 = W
b7:
	if b0 == 0 {
		goto b8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if dW != H {
		b0 = dW
		goto b7
	}
	goto I
b8:
	h9 = m.G23
	b1 = base.B2i32(H == h9)
	goto aq
bJ:
	ie = m.Env.PyObject_GetItem(m, d, dY)
	a = m.M
	e = ie
	goto bK
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto b9
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, d1, ij)
	a = m.M
	if ik == 0 {
		ci = ai
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d2 = Fn2273(m, b3)
	a = m.M
	if d2 == 0 {
		ci = ai
		goto G
	}
	C = d2
	goto ar
bM:
	io = m.Env.PyObject_GetAttr(m, C, d3)
	a = m.M
	D = io
	goto bN
bO:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
ca:
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
cb:
	b4 = 2
	b5 = b + 64
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = az
	X = ay
	a5 = b4
	a6 = b5
	goto J
bP:
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iu = m.G11
	if it != iu {
		goto cc
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eg <= a7 {
		goto az
	}
	if a7 <= eg>>1 {
		goto az
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	iv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+a7<<2))) = o
r:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	a9 = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[23])))
	iB = m.G5
	iC = m.Env.PyObject_SetItem(m, d, iA, iB)
	a = m.M
	if a9 <= iC {
		goto ce
	}
	aH = 0
	aI = a9
	aJ = 304
	goto h
cc:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), ej)
	a = m.M
	if a8 != 0 {
		goto cf
	}
	al = o
	am = e
	an = ej
	ao = 0
	ap = a4
	goto g
az:
	ei = 0
	iw = m.Env.PyList_Append(m, e, o)
	a = m.M
	if ei <= iw {
		goto r
	}
	al = o
	am = e
	an = ei
	ao = 0
	ap = a4
	goto g
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto r
ce:
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[24])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	iE = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b6, iE)
	a = m.M
	if aA == 0 {
		goto cg
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		E = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = er + 1
	E = aA
aC:
	iI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[21])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ev == 0 {
		goto ch
	}
	iK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, E, eu)
	a = m.M
	F = iK
ci:
	b7 = 305
	if F == 0 {
		aH = E
		aI = a9
		aJ = b7
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iN = m.G32
	if iM == iN {
		goto cj
	}
	J = 0
	Y = F
	ba = -2147483648
	bb = bQ
P:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	aj = Fn2257(m, Y, bb, ba, ca)
	a = m.M
	if J == ca {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	eE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	if aj != 0 {
		goto ck
	}
	eG = 0
	aH = eG
	aI = eG
	aJ = b7
	goto h
cg:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cl
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, es, iG)
	a = m.M
	if iH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	et = Fn2273(m, b6)
	a = m.M
	if et == 0 {
		goto ap
	}
	E = et
	goto aC
ch:
	iL = m.Env.PyObject_GetAttr(m, E, eu)
	a = m.M
	F = iL
	goto ci
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez + 1
cn:
	b8 = 1
	b9 = b + 64
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	J = aC
	Y = aB
	ba = b8
	bb = b9
	goto P
ck:
	eH = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[22])))
	iQ = m.Env.PyObject_SetItem(m, d, iP, aj)
	a = m.M
	if !(eH <= iQ) {
		eI = 0
		al = aj
		am = eI
		an = eH
		ao = eI
		ap = b7
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	iR = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eL {
		goto co
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eL + 1
co:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = U
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if bc == eT {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	iT = m.G5
	if n == 0 {
		s = iT
		A = c
		j = b
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	iU = m.G5
	if 1073741823 < eY {
		s = iU
		A = c
		j = b
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	iV = m.G5
	if eZ != 0 {
		s = iV
		A = c
		j = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	iW = m.G5
	s = iW
	A = c
	j = b
	goto d
bB:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aJ
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, e3, i0)
	a = m.M
	if i1 != 0 {
		goto cp
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	e5 = e4
cq:
	e6 = 0
	p = e6
	Q = f
	z = b
	q = e5
	r = e6
	R = 308
	goto c
aJ:
	cf = Fn2273(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	if cf != 0 {
		Z = cf
		goto bD
	}
	e5 = 0
	goto cq
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	i5 = m.Env.PyObject_GetAttr(m, Z, e7)
	a = m.M
	x = i5
	goto bF
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = m.G9
	i7 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[23])))
	if fb == i6 {
		goto cr
	}
	i8 = m.G10
	if fb != i8 {
		goto cs
	}
cr:
	i9 = Fn2392(m, d, fc)
	a = m.M
	bd = i9
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd != 0 {
		goto cu
	}
	fF = x
	fG = 0
	fH = 308
cv:
	p = fF
	Q = f
	z = b
	q = fG
	r = 0
	R = fH
	goto c
cs:
	ja = m.Env.PyObject_GetItem(m, d, fc)
	a = m.M
	bd = ja
	goto ct
cw:
	fI = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[22])))
	jq = m.Env.PyObject_SetItem(m, d, jp, ak)
	a = m.M
	if fI <= jq {
		goto cx
	}
	g = fI
	h = f
	i = 309
	goto a
cu:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jc = m.G32
	if jb == jc {
		goto cy
	}
	aE = x
	fh = 0
	fi = b + 68
	fj = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	fk = 0
	jd = Fn2257(m, aE, fi, fj, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == fk {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fr = 308
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		goto cA
	}
	g = 0
	h = f
	i = fr
	goto a
cy:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
cC:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	aE = cg
	fh = be
	fi = b + 64
	fj = 2
	goto cz
cA:
	fs = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[28])))
	jg = m.Env.PyObject_SetItem(m, d, jf, aF)
	a = m.M
	if !(fs <= jg) {
		g = fs
		h = f
		i = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fv + 1
cD:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jh = m.G9
	ji = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[28])))
	if fw == jh {
		goto cE
	}
	jj = m.G10
	if fw != jj {
		goto cF
	}
cE:
	jk = Fn2392(m, d, fx)
	a = m.M
	aa = jk
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	fy = 309
	if aa != 0 {
		goto cH
	}
	fz = 0
	p = S
	Q = f
	z = b
	q = fz
	r = fz
	R = fy
	goto c
cF:
	jl = m.Env.PyObject_GetItem(m, d, fx)
	a = m.M
	aa = jl
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aP
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	if ak != 0 {
		goto cw
	}
	fF = fE
	fG = 0
	fH = fy
	goto cv
cx:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		fO = fL
		goto cI
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	fO = fN
cI:
	s = fO
	A = f
	j = b
	goto d
bh:
	ju = m.Env.PyObject_GetAttr(m, ab, fZ)
	a = m.M
	y = ju
	goto bi
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f3 + 1
cJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto aS
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aq = ck
	f7 = b + 64
	aK = bh
	f8 = 1
	goto bk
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
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	jL = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 76308
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 29282
	gQ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a4
	}
	cI = aH + 7868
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
	gT = m.Env.PyErr_Format(m, gS, aH+107279, b)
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
	Fn2925(m, gB+76250, 211, gB+873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL + 76308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL + 29282
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, bL+107279, b+48)
	a = m.M
	goto u
f:
	cK = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[40])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[41])))
	if cL < 1 {
		goto R
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if gU != 12 {
		goto R
	}
	cM = m.G1
	cN = cL + -1
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[41]))) = cN
	aI = *(*int32)(unsafe.Add(a, uint32(cM+936868+cN<<2)+708))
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[42])))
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
	af = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[43])))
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
	Fn2925(m, gd+76250, t, gd+873)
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
	gI = Fn3010(m, l3, l1+l2<<2, b+80, bW, b+112, l2, bR, gH+76308, bW)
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
	cI = aH + 8549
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
	c1 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[44])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[44])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[46])))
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
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[47])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[48])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[45])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[50])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[51])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[52])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[51])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[53])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[54])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[55])))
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
	iB = m.Env.PyErr_Format(m, iA, iy+72199, b+32)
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
	be = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[56])))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[57])))
	if eq < 1 {
		goto aB
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if iE != 20 {
		goto aB
	}
	er = m.G1
	es = eq + -1
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[57]))) = es
	at = *(*int32)(unsafe.Add(a, uint32(er+936868+es<<2)+744))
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
	bf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[58])))
	bg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60])))
	bi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	iH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62])))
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
	m.Env.PyErr_SetString(m, iN, iL+58699)
	a = m.M
	f3 = ck
	goto Z
I:
	bk = 220
	eI = m.G1
	Fn2925(m, eI+36579, bk, eI+873)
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
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[63])))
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[64])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[45])))
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[65])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[66])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[67])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[43])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[48])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[68])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[69])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[68])))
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
	hT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hT
	kx = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9 + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 29282
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, a9+107279, b+96)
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
	Fn6255(m, hR+86517, 901, hR+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7 + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7 + 29282
	ku = m.G16
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, b7+107279, b+128)
	a = m.M
	goto k
c:
	ic = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[74])))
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
	Fn6255(m, hs+86517, q, hs+2714)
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
	hV = Fn6687(m, l3, l1+l2<<2, b+160, ci, b+192, l2, ce, hU+87756, ci)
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
	dv = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[75])))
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
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[76])))
	cq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[77])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[78])))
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
	Fn6255(m, hp+86517, ai, hp+2714)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[79])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[76])))
	cu = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[80])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[81])))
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
	kt = m.Env.PyErr_Format(m, ks, kq+56102, b+80)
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
	cV = i1 + 29282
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
	iX = m.Env.PyErr_Format(m, iW, iU+107363, b+48)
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
	ew = 29282
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	iY = m.G34
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, ev+56102, b+64)
	a = m.M
	u = cz
	v = d
	w = eu
	goto b
bW:
	ew = 107899
	goto bX
bR:
	i3 = m.G1
	W = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if W == 0 {
		cV = i3 + 107899
		cW = 1
		cX = eH
		goto L
	}
	i4 = m.G1
	ay = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		cV = i4 + 29282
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
	eW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[82])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[83])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[84])))
	o = Fn6228(m, jk)
	a = m.M
	if o == 0 {
		q = 919
		goto a
	}
	jl = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[82])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[75])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[79])))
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
	I = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[85])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[86])))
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
	ko = m.Env.PyErr_Format(m, kn, kl+56102, b+32)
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
	cR = jL + 29282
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
	jH = m.Env.PyErr_Format(m, jG, jE+107363, b)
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
	fK = 29282
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fJ + fK
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fJ+56102, b+16)
	a = m.M
	u = cH
	v = e
	w = fI
	goto b
cy:
	fK = 107899
	goto cz
ct:
	jN = m.G1
	Z = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z == 0 {
		cR = jN + 107899
		cS = 0
		cT = 1
		goto M
	}
	jO = m.G1
	aF = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aF == 0 {
		cR = jO + 29282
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
	ga = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[87])))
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
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[88])))
	l = Fn6228(m, j0)
	a = m.M
	if l == 0 {
		goto aF
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[89])))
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
	Fn6255(m, gW+86517, 924, gW+2714)
	a = m.M
	aj = 0
	ak = g
	goto H
cD:
	j3 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[86])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[87])))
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
	K = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[90])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[91])))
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
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a1, b, n, B, C, G, a2, a3, H, a4, I, a5, J, g, K int32
	var a6, o, L, d, N, a7, O, a8, P, h, Q, a9, R, ba, S, i int32
	var bb, j, k, D, bc, bd, be, bf, p, bg, bh, bi, q, bj, bk, bl int32
	var bm, T, c, bn, U, bo, bp, V, W, bq, X, br, Y, bs, bt, Z int32
	var bu, aa, bv, ab, bw, bx, ac, ad, ae, by, bz, f, af, ag, r, bA int32
	var ah, bB, ai, bC, bD, aj, s, ak, bE, al, bF, am, bG, bH, an, bI int32
	var ao, bJ, ap, bK, bL, aq, ar, as, at, au, e, av, l, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, bN, bO int32
	var bP, bQ, t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU int32
	var aV, y, aW, aX, z, aY, aZ, a0, A int32
	var E, bR, bS, bT, bU int64
	_, _, _, _ = bf, bi, bl, bQ
	F = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	n = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == F {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107899
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+107279, b+16)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	a0 = m.G1
	Fn7312(m, a0+86098, 59, a0+3488)
	a = m.M
	A = 0
j:
	m.G0 = b + 160
	return A
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aL+97391, b+80)
	a = m.M
	goto b
y:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if U == 0 {
		goto z
	}
	bo = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = bo
A:
	W = 0
	if W <= V {
		goto B
	}
	e = 154
a:
	av = m.G1
	Fn7312(m, av+86098, e, av+3488)
	a = m.M
	l = W
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		A = l
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		A = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = l
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 107899
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, q+107279, b+48)
	a = m.M
	goto b
k:
	if l2 != 1 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 87756
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+97391, b)
	a = m.M
	goto b
l:
	a2 = m.G1
	a3 = Fn7418(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+87756)
	a = m.M
	if a3 < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H != 0 {
		g = H
		goto D
	}
	a4 = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < I {
		goto E
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	g = J
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K != 0 {
		d = K
		goto F
	}
	a6 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98])))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	d = o
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		h = N
		goto H
	}
	a7 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < O {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	h = P
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Q != 0 {
		i = Q
		goto J
	}
	a9 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < R {
		goto K
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	i = S
J:
	if l2 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto C
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto M
	}
	aK = b + 96 | 4
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	goto l
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k != 0 {
		goto y
	}
	aK = b + 96 | 8
	goto m
z:
	bp = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = bp
	goto A
B:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[96])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if Y == 0 {
		goto O
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, j)
	a = m.M
	Z = bs
P:
	if 0 <= Z {
		goto Q
	}
	e = 155
	goto a
O:
	bt = m.Env.PyObject_SetAttr(m, c, X, j)
	a = m.M
	Z = bt
	goto P
Q:
	bu = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[99])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ab == 0 {
		goto R
	}
	bw = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, k)
	a = m.M
	ac = bw
S:
	if 0 <= ac {
		goto T
	}
	e = 156
	goto a
R:
	bx = m.Env.PyObject_SetAttr(m, c, aa, k)
	a = m.M
	ac = bx
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
U:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	r = 157
	if f == 0 {
		e = r
		goto a
	}
	bA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[101])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ai == 0 {
		goto V
	}
	bC = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, f)
	a = m.M
	aj = bC
W:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj < 0 {
		goto X
	}
	if 1073741823 < s {
		goto v
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[102])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if am == 0 {
		goto Y
	}
	bG = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, h)
	a = m.M
	an = bG
Z:
	if 0 <= an {
		goto aa
	}
	e = 158
	goto a
V:
	bD = m.Env.PyObject_SetAttr(m, c, ah, f)
	a = m.M
	aj = bD
	goto W
X:
	if 1073741823 < s {
		e = r
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = r
	goto a
Y:
	bH = m.Env.PyObject_SetAttr(m, c, al, h)
	a = m.M
	an = bH
	goto Z
aa:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto ab
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bK
ac:
	if 0 <= aq {
		goto ad
	}
	e = 159
	goto a
ab:
	bL = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bL
	goto ac
ad:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto n
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto n
}
func Fn9224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	je = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	lw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 47007
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4 + 29282
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, b4+107279, b+16)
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
	Fn8953(m, jb+46997, 828, jb+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 47007
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 29282
	lt = m.G16
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cG+107279, b+48)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[106])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[107])))
	if em < 1 {
		goto ah
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if jr != 20 {
		goto ah
	}
	en = m.G1
	eo = em + -1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[107]))) = eo
	aZ = *(*int32)(unsafe.Add(a, uint32(en+991316+eo<<2)+2832))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[108])))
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
	Fn8953(m, iK+46997, d6, iK+1770)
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
	jl = Fn9114(m, l3, eb, b+80, cO, b+72, l2, b3, jk+47007, cO)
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
	jg = Fn9114(m, l3, eb, b+80, cL, b+72, l2, b3, jf+47007, cL)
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
	jy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[109])))
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[110])))
	jA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[111])))
	jB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[112])))
	g = Fn8937(m, a6+860392, eC, jy, e, jz, jA, jB)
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
	jC = m.G11
	if eE == jC {
		goto by
	}
	jD = m.G13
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
	jG = m.G11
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
	ac = Fn9226(m, g, H)
	a = m.M
	if ac == dL {
		a5 = H
		bh = dL
		goto o
	}
	lm = m.G26
	if ac == lm {
		goto aq
	}
	ln = m.G14
	if ac == ln {
		goto aq
	}
	lo = m.G5
	if ac != lo {
		goto bF
	}
aq:
	lp = m.G26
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
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[113])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[114])))
	f = Fn8937(m, a8+860408, eV, jL, e, jM, jN, jO)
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
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn8977(m, eO, jJ)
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
	jP = m.G11
	if eY == jP {
		goto bP
	}
	jQ = m.G13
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
	jT = m.G11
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
	ab = Fn9225(m, f, G)
	a = m.M
	if ab == dH {
		a3 = G
		a4 = dH
		goto q
	}
	lf = m.G26
	if ab == lf {
		goto ay
	}
	lg = m.G14
	if ab == lg {
		goto ay
	}
	lh = m.G5
	if ab != lh {
		goto bW
	}
ay:
	li = m.G26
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
	jV = m.G15
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = Fn8977(m, e8, jW)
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
	jZ = m.G11
	if fg == jZ {
		goto b5
	}
	j0 = m.G13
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
	j3 = m.G11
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
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[111])))
	df = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[115])))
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
	ke = m.G32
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
	aT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[116])))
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
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = Fn8977(m, fq, j6)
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
	ka = m.G20
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fw = Fn8951(m, df)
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
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[117])))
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
	kj = m.G11
	if fY == kj {
		goto cp
	}
	kk = m.G13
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
	ko = m.G11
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
	hb = Fn9148(m, g8, o)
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
	kq = m.G15
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = Fn8977(m, gc, kr)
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
	kw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[118])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[119])))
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
	kD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kE = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[120])))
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
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+78280, b)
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
	kJ = m.G11
	if gD == kJ {
		goto cJ
	}
	kK = m.G13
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
	kN = m.G11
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
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[121])))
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
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn8977(m, gQ, kQ)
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
	hi = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[108])))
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
	k0 = m.G11
	if hk == k0 {
		goto cY
	}
	k1 = m.G13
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
	k5 = m.G11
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
	hH = Fn9148(m, i, F)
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
	k7 = m.G15
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = Fn8977(m, hv, k8)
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
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	lj = *(*int64)(unsafe.Add(a, uint32(gO)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 37541
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn + 107899
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bn+107279, d)
	a = m.M
i:
	gM = m.G1
	Fn9547(m, gM+37533, 82, gM+3069)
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
	Fn9549(m, aN, ao, an, ap)
	a = m.M
	gm = m.G1
	Fn9547(m, gm+37533, B, gm+3069)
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
	Fn9547(m, gl+37533, gf, gl+3069)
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[123])))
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
	Fn9534(m, A)
	a = m.M
	kL = m.G3
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = Fn9546(m, aN, kM)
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
	Fn9549(m, aN, ao, an, ap)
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[124])))
	W = Fn9544(m, kA, bF, bF)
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
	Fn9547(m, cU+37533, Y, cU+3069)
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
	hi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[125])))
	bV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[126])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[123])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[127])))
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
	a8 = Fn9545(m, hh, d+60, -2147483647)
	a = m.M
	if a8 == bT {
		goto L
	}
	Fn9600(m, a8, 0)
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
	Fn9547(m, cC+37533, 87, cC+3069)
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
	cr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[128])))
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
	gQ = Fn9599(m, l3, l1+l2<<2, d+56, bP, d+52, l2, bN, gP+37541, bP)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bk + 37541
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bk + 107899
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bk+107279, d+32)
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
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[129])))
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
	bW = Fn9556(m, bV)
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
	bb = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[130])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[131])))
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
	be = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[132])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[133])))
	U = Fn9544(m, ko, bD, bD)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[134])))
	da = Fn9601(m, b, h7)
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
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[135])))
	df = Fn9601(m, b, h9)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[136])))
	dh = Fn9601(m, b, ib)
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
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[137])))
	dj = Fn9601(m, b, id)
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[138])))
	dk = Fn9601(m, b, ig)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[139])))
	dp = Fn9601(m, b, ii)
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
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[140])))
	dr = Fn9601(m, b, ik)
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[141])))
	dt = Fn9601(m, b, im)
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[142])))
	du = Fn9601(m, b, io)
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[143])))
	dA = Fn9601(m, b, iq)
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[144])))
	dB = Fn9601(m, b, is)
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[145])))
	dG = Fn9601(m, b, iu)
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[146])))
	dI = Fn9601(m, b, iw)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[147])))
	dK = Fn9601(m, b, iy)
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[148])))
	dL = Fn9601(m, b, iA)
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[149])))
	dR = Fn9601(m, b, iC)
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[150])))
	dS = Fn9601(m, b, iE)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[151])))
	j = Fn9544(m, j8, bA, bA)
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[151])))
	e = Fn9544(m, jE, bz, bz)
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[152])))
	i = Fn9544(m, jo, by, by)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[153])))
	g = Fn9544(m, i2, bx, bx)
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[153])))
	f = Fn9544(m, iG, bw, bw)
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
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[138])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[137])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[138])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[136])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[135])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[136])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[142])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[141])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[142])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[140])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[139])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[140])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[143])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[143])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[144])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[144])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[145])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[145])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[146])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[146])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[147])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[147])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[148])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[148])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[149])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[149])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[150])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[150])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[134])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[132])))
	kv = m.Env.PyObject_SetItem(m, c, ku, aa)
	a = m.M
	if kv < fz {
		fD = fz
		goto aI
	}
	fA = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[134])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[131])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[130])))
	kH = m.Env.PyObject_SetItem(m, c, kG, ab)
	a = m.M
	if kH < fJ {
		fU = fJ
		goto Z
	}
	fK = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[131])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[154])))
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
	bi = Fn9545(m, lb, d+60, -2147483647)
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
	Fn9600(m, bi, 0)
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
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[129])))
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
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11901(m, l0)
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
	Fn12098(m)
	a = m.M
	Fn11890(m, hw+73414, c, hw+1278)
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
	hi = 107899
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hh + hi
	kW = m.G34
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, hh+56102, b+32)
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
	kV = Fn12151(m)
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
	Fn11912(m, l0+16)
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
	gg = Fn12119(m, jZ, j0)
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
	f8 = Fn12097(m, jO, jP)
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
	f9 = Fn12097(m, jQ, jR)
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[156])))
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
	iC = Fn12151(m)
	a = m.M
	if iC != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	ew = m.G1
	if N != 0 {
		goto a8
	}
	ex = 29282
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew + ex
	iD = m.G34
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, ew+56102, b+80)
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
	iB = Fn12151(m)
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
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+38944)
	a = m.M
	c = cL
	goto a
bc:
	hD = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[155])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[155])))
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
	cS = Fn12119(m, D, L)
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
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[157])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hP = m.G33
	if hO == hP {
		t = a0
		goto bj
	}
	cY = Fn12077(m, a0, hN)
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
	h1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[159])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[157])))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hU = m.G33
	if hT == hU {
		E = a1
		goto P
	}
	c0 = Fn12077(m, a1, hS)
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
	hV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[161])))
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
	ad = Fn12120(m, b+128, 4, hX+hY+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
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
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	ae = Fn11883(m, h0, b+168, -2147483647)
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
	Fn11924(m, ae, bP, bP, bP)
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
	h3 = m.G20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, di, h4)
	a = m.M
	if h5 != 0 {
		goto bm
	}
	c = 828
	goto a
T:
	dj = Fn11897(m, bQ)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[162])))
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
	h8 = m.G13
	if do == h8 {
		goto bo
	}
	h9 = m.G11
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
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ib+107363, b+48)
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
	dx = 29282
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	ig = m.G34
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, dw+56102, b+64)
	a = m.M
	x = e
	y = dv
	z = bS
	goto c
bw:
	dx = 107899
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
	il = Fn12152(m, ik, 2)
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
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[162])))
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
	io = m.G13
	if dU == io {
		goto bz
	}
	ip = m.G11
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
	is = m.G34
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, ir+107363, b+96)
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
	d3 = 29282
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d2 + d3
	iv = m.G34
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, d2+56102, b+112)
	a = m.M
	x = f
	y = d1
	z = bZ
	goto c
bH:
	d3 = 107899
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
	iA = Fn12152(m, iz, 2)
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
	ex = 107899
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
	b5 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[163])))
	iI = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == iI {
		goto bK
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+84))
	iK = m.G33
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
	iN = m.G16
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	at = Fn11883(m, iO, b+132, -2147483647)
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
	Fn11924(m, at, b7, b7, b7)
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
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[156])))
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
	iS = m.G26
	if u == iS {
		goto ao
	}
	iT = m.G14
	if u == iT {
		goto ao
	}
	iU = m.G5
	if u != iU {
		goto bO
	}
ao:
	iV = m.G26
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[157])))
	iY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iZ = m.G33
	if iY == iZ {
		v = a7
		goto bR
	}
	eQ = Fn12077(m, a7, iX)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[157])))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i4 = m.G33
	if i3 == i4 {
		F = a8
		goto bS
	}
	eS = Fn12077(m, a8, i2)
	a = m.M
	if eS == 0 {
		aY = eR
		aZ = v
		goto p
	}
	F = eS
bS:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[164])))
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
	au = Fn12120(m, b+164, 3, i7+i8+18, eU<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eU)>>(uint(eX)%32))&eY|(eT<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eT)>>(uint(eX)%32))&eY))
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
	e7 = Fn12119(m, eO, jb)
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
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	av = Fn11883(m, ja, b+132, -2147483647)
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
	Fn11924(m, av, b8, b8, b8)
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
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[165])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[157])))
	jj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jk = m.G33
	if jj == jk {
		r = bb
		goto b0
	}
	ff = Fn12077(m, bb, ji)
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
	fi = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[166])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[157])))
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	js = m.G33
	if jr == js {
		I = bc
		goto b4
	}
	fl = Fn12077(m, bc, jq)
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[167])))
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
	aw = Fn12120(m, b+164, 3, jv+jw+1, fp<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fp)>>(uint(fs)%32))&ft|(fo<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fo)>>(uint(fs)%32))&ft))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[168])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[162])))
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
	jB = m.G13
	if fJ == jB {
		goto b6
	}
	jC = m.G11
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
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+107363, b)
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
	fS = 29282
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fR + fS
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fR+56102, b+16)
	a = m.M
	x = g
	y = fQ
	z = ce
	goto c
ce:
	fS = 107899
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
	jN = Fn12152(m, jM, 2)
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
	jV = m.G26
	if w == jV {
		goto aH
	}
	jW = m.G14
	if w == jW {
		goto aH
	}
	jX = m.G5
	if w != jX {
		goto cg
	}
aH:
	jY = m.G26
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
	gl = Fn12119(m, bf, j2)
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
	Fn11912(m, l0+16)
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[157])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	j7 = m.G33
	if j6 == j7 {
		l = bi
		goto cl
	}
	gq = Fn12077(m, bi, j5)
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
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[157])))
	kb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kc = m.G33
	if kb == kc {
		A = bk
		goto cm
	}
	gr = Fn12077(m, bk, ka)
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
	kf = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[157])))
	kg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kh = m.G33
	if kg == kh {
		J = bl
		goto aI
	}
	gs = Fn12077(m, bl, kf)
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
	ki = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[171])))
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
	aD = Fn12120(m, b+128, 6, kl+km+kn+45, gu<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gu)>>(uint(cl)%32))&cm|(gt<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gt)>>(uint(cl)%32))&cm)|(gv<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gv)>>(uint(cl)%32))&cm))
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
	ko = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	aE = Fn11883(m, kp, b+124, -2147483647)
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
	Fn11924(m, aE, cn, cn, cn)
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[156])))
	B = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483646), int32(0))
	a = m.M
	Fn11849(m, bn)
	a = m.M
	if B == 0 {
		c = 845
		goto a
	}
	ku = m.G26
	if B == ku {
		goto aN
	}
	kv = m.G14
	if B == kv {
		goto aN
	}
	kw = m.G5
	if B != kw {
		goto co
	}
aN:
	kx = m.G26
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
	Fn11912(m, l0+16)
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[157])))
	kB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kC = m.G33
	if kB == kC {
		s = bp
		goto cs
	}
	gV = Fn12077(m, bp, kA)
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
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[157])))
	kG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	kH = m.G33
	if kG == kH {
		C = bq
		goto ct
	}
	gW = Fn12077(m, bq, kF)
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
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[157])))
	kL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kM = m.G33
	if kL == kM {
		K = br
		goto cu
	}
	gX = Fn12077(m, br, kK)
	a = m.M
	if gX == 0 {
		goto aP
	}
	K = gX
cu:
	cs = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[171])))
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
	aG = Fn12120(m, b+128, 6, kQ+kR+kS+45, gZ<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gZ)>>(uint(cv)%32))&cw|(gY<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gY)>>(uint(cv)%32))&cw)|(g0<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(g0)>>(uint(cv)%32))&cw))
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
	kT = m.G12
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	aH = Fn11883(m, kU, b+124, -2147483647)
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
	Fn11924(m, aH, cx, cx, cx)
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
	hi = 29282
	goto a0
}
