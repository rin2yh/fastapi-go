//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p66"
	"unsafe"
)

func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, bm, gR, c1, b1, b2, c2, gS, gT, c3, gU, c4, gV, c5, b3 int32
	var c6, gW, c7, gX, c8, b4, c9, gY, da, gZ, db, b5, dc, g0, dd, g1 int32
	var de, b6, df, bn, dg, b7, g2, bo, g3, g4, g5, bp, dh, di, b8, dj int32
	var g6, dk, g7, g8, g9, Y, ha, dl, hb, dm, hc, hd, bq, dn, he, b9 int32
	var ca, z, A, cb, cc, Z, do, c, dp, br, hf, hg, hh, bs, dq, dr int32
	var bt, ds, dt, bu, du, dv, bv, dw, dx, bw, dy, dz, dA, dB, hi, hj int32
	var dC, dD, dE, dF, bx, s, k, hk, dG, cd, q, by, ce, B, r, hl int32
	var hm, dH, hn, cf, dI, cg, dJ, dK, ch, ci, dL, dM, ho, hp, hq, dN int32
	var dO, dP, dQ, dR, hr, cj, hs, ay, dS, dT, ht, hu, hv, dU, dV, t int32
	var u, hw, hx, ck, cl, dW, dX, dY, dZ, d0, aa, az, d1, h, d2, d3 int32
	var d4, d5, cm, d6, C, d7, hy, cn, hz, aA, d8, d9, hA, hB, hC, ea int32
	var v, hD, hE, co, cp, eb, ec, ed, ee, ef, ab, aB, eg, d, eh, ei int32
	var ej, ek, bz, g, ac, f, aC, hF, hG, hH, hI, el, em, en, eo, hJ int32
	var hK, hL, hM, hN, hO, hP, ep, eq, er, es, hQ, hR, hS, et, ad, j int32
	var l, n, H, o, eu, cq, ev, hT, hU, i, ew, ex, ey, ez, hV, cr int32
	var hW, aD, eA, eB, hX, hY, hZ, eC, w, h0, h1, cs, ct, eD, eE, eF int32
	var eG, I, ae, eH, eI, h2, J, eJ, e, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, h3, h4, eV, eW, bA, eX, h5, cu, bB, eY, h6, eZ int32
	var cv, e0, e1, aE, h7, h8, h9, ia, cw, e2, e3, e4, ib, ic, id, bC int32
	var e5, bD, e6, cx, e7, e8, cy, e9, fa, aF, aG, aH, fb, fc, cz, p int32
	var fd, fe, ff, ie, ig, bE, af, fg, ih, ag, ii, aI, fh, ij, ik, fi int32
	var fj, fk, fl, fm, fn, K, D, E, fo, fp, fq, fr, fs, ft, il, bF int32
	var fu, fv, fw, fx, fy, fz, im, in, io, ip, ah, fA, fB, fC, iq, fD int32
	var fE, ir, is, it, iu, fF, fG, cA, cB, cC, fH, fI, iv, iw, ix, iy int32
	var iz, bG, bH, bI, cD, L, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var fJ, cE, F, fK, fL, fM, iA, cF, iB, aJ, fN, fO, iC, iD, iE, fP int32
	var x, iF, iG, cG, cH, fQ, fR, fS, fT, fU, aK, as, fV, N, fW, fX int32
	var fY, fZ, iH, cI, iI, iJ, f0, f1, bJ, f2, bK, f3, f4, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, y, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, f5, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, at, au, av, bL, aw, cY, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ax, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, cZ, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var gj, gk, O, P, Q, R, S, T, U, V, W, X, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, G, bV int32
	var gE, gF, bW, gG, gH, bX, gI, gJ, bY, gK, gL, bZ, gM, gN, b0, gO int32
	var gP, bl int32
	var c0, iK, iL, iM int64
	_, _, _, _, _ = g5, hh, ia, id, iz
	gQ = m.G0
	b = gQ - 176
	m.G0 = b
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	bm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gR
	iK = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto k
	}
	if b1 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br + 71613
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br + 102944
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+102398, b+48)
	a = m.M
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bw == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	dA = m.G1
	Fn956(m, dA+71570, 109, dA+2608)
	a = m.M
	bl = 0
f:
	m.G0 = b + 176
	return bl
b:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bV == 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gE {
		goto q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gF
	if gF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW == 0 {
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gG {
		goto r
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gH
	if gH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto s
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gI {
		goto s
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gJ
	if gJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto t
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ == 0 {
		goto u
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gM {
		goto u
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gN
	if gN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 == 0 {
		bl = G
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gO {
		bl = G
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gP
	if gP != 0 {
		bl = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bl = G
	goto f
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hi = m.G12
	if dB == hi {
		goto aW
	}
	hj = m.G29
	if dB != hj {
		goto aX
	}
aW:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dC <= 1073741823 {
		goto aY
	}
	cd = 0
	q = Z
	by = 0
ae:
	ce = b + 116
	B = cd
	r = 0
af:
	if by != 0 {
		goto aZ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G12
	dH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hl != hm {
		goto a0
	}
	if dH <= B {
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(hn+B<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dI < 1073741824 {
		dK = dI
		ch = cf
		goto ag
	}
	ci = cf
ah:
	cE = B + 1
	F = ci
a1:
	if r == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	fM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	cF = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[5])))
	iB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cF, iB)
	a = m.M
	if aJ == 0 {
		goto a2
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fN {
		x = aJ
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fN + 1
	x = aJ
ai:
	iF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iG = m.G28
	if iF == iG {
		goto a3
	}
	fU = -2147483647
	aK = x
	as = 0
	fV = ce
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	N = Fn966(m, aK, fV, fU)
	a = m.M
	if as == 0 {
		goto w
	}
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto w
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto aj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	if N == 0 {
		bJ = F
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iH <= cI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cI + 1
	iI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cI<<2))) = N
	B = cE
	r = F
	goto af
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	do = 0
	c = m.Env.PyList_New(m, do)
	a = m.M
	if c != 0 {
		goto aV
	}
	dp = m.G1
	Fn956(m, dp+71570, 137, dp+2608)
	a = m.M
	G = do
	goto b
ac:
	if l2 != 1 {
		goto aU
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	g6 = m.G23
	dk = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dk {
		goto a7
	}
	g7 = m.G23
	*(*int32)(unsafe.Add(a, uint32(g7))) = dk + 1
a7:
	g8 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g8
	g9 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(g9)))
	if Y < 1073741824 {
		goto a8
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ha
a9:
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hb
ak:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	bq = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	he = m.G23
	b9 = m.G5
	ca = he
	z = b9
	A = b9
	cb = b9
	cc = bq
	goto x
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bp == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto e
ad:
	gS = m.G1
	gT = Fn1096(m, l3, l1+l2<<2, b+112, b+144, l2, b1, gS+71613)
	a = m.M
	if gT < 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c3 != 0 {
		b3 = c3
		goto bb
	}
	gU = m.G23
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c4 {
		goto bc
	}
	gV = m.G23
	*(*int32)(unsafe.Add(a, uint32(gV))) = c4 + 1
bc:
	c5 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	b3 = c5
bb:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 != 0 {
		b4 = c6
		goto bd
	}
	gW = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < c7 {
		goto be
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = c7 + 1
be:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	b4 = c8
bd:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c9 != 0 {
		b5 = c9
		goto bf
	}
	gY = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < da {
		goto bg
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = da + 1
bg:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	b5 = db
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dc != 0 {
		b6 = dc
		goto bh
	}
	g0 = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < dd {
		goto bi
	}
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g1))) = dd + 1
bi:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	b6 = de
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if df != 0 {
		b7 = df
		goto bj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	b7 = bn
bj:
	if l2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if g2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 71613
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 102944
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bo+102398, b+80)
	a = m.M
	goto k
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c2 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	goto ad
bm:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	if 1073741821 < Y {
		goto ak
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = Y + 3
	goto ak
a8:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	if Y != 1073741823 {
		goto bm
	}
	goto a9
i:
	if Q == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gs {
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gt
	if gt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gu {
		goto C
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gv
	if gv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gw {
		goto D
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gx
	if gx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if V == 0 {
		goto E
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto E
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if W == 0 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto F
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if X == 0 {
		G = O
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		G = O
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gD
	if gD != 0 {
		G = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = O
	goto b
G:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gj {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gk
	if gk != 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	O = bb
	P = bc
	Q = bd
	R = be
	S = bf
	T = bg
	U = bh
	V = bi
	W = bj
	X = bk
	goto i
H:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto al
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if av == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	if at == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	if aw == 0 {
		goto K
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto K
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto L
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	if ax == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	gi = m.G1
	Fn956(m, gi+71570, cY, gi+2608)
	a = m.M
	cZ = 0
	if bM == cZ {
		O = cZ
		P = bL
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = bU
		goto i
	}
	ba = bM
	bb = cZ
	bc = bL
	bd = bN
	be = bO
	bf = bP
	bg = bQ
	bh = bR
	bi = bS
	bj = bT
	bk = bU
	goto G
N:
	at = cJ
	au = cK
	av = cL
	bL = cM
	aw = cN
	cY = cO
	bM = cP
	bN = cQ
	bO = cR
	bP = cS
	bQ = cT
	bR = cU
	bS = cV
	bT = cW
	bU = cX
	ax = 0
	goto H
c:
	f5 = 0
	cJ = aX
	cK = f5
	cL = aY
	cM = aZ
	cN = f5
	cO = a0
	cP = a1
	cQ = a2
	cR = a3
	cS = a4
	cT = a5
	cU = a6
	cV = a7
	cW = a8
	cX = a9
	goto N
O:
	y = 0
	aX = f2
	aY = q
	aZ = y
	a0 = 137
	a1 = 0
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
	a8 = y
	a9 = y
	goto c
d:
	aX = 0
	aY = aL
	aZ = aM
	a0 = aN
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	goto c
aX:
	dE = 137
	dF = 0
	bx = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if bx != 0 {
		goto bn
	}
	s = 0
	aL = s
	aM = s
	aN = dE
	aO = dF
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	aW = s
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC + 1
	dD = 0
	cd = dD
	q = Z
	by = dD
	goto ae
bn:
	k = 0
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if dG == k {
		at = k
		au = k
		av = bx
		bL = k
		aw = k
		cY = dE
		bM = dF
		bN = k
		bO = k
		bP = k
		bQ = k
		bR = k
		bS = k
		bT = k
		bU = k
		ax = k
		goto H
	}
	cd = -1
	q = bx
	by = dG
	goto ae
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f3 {
		goto O
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f4
	if f4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto O
h:
	f2 = 0
	bK = bJ
	goto am
a:
	fJ = m.G1
	Fn956(m, fJ+71570, ai, fJ+2608)
	a = m.M
	ba = c
	bb = 0
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	goto G
bo:
	d7 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[4])))
	cn = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	hz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hy, cn, hz)
	a = m.M
	if aA == 0 {
		goto bp
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		v = aA
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8 + 1
	v = aA
an:
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hE = m.G28
	if hD == hE {
		goto bq
	}
	ef = -2147483647
	ab = 0
	aB = v
	eg = ce
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = Fn966(m, aB, eg, ef)
	a = m.M
	if ab == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	bz = 0
	if d == bz {
		cD = bz
		goto Q
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bs
	}
	ac = 0
	ai = 140
	aj = ac
	ak = h
	al = d
	am = ac
	an = ac
	ao = ac
	ap = ac
	aq = ac
	ar = bz
	goto a
ap:
	C = 0
	ai = 138
	aj = C
	ak = C
	al = C
	am = C
	an = C
	ao = C
	ap = C
	aq = C
	ar = d6
	goto a
R:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = m.G28
	if hw == hx {
		goto bt
	}
	d0 = -2147483647
	aa = 0
	az = u
	d1 = ce
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	h = Fn966(m, az, d1, d0)
	a = m.M
	if aa == 0 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	cm = 0
	if h != 0 {
		goto bo
	}
	d6 = cm
	goto ap
ar:
	d6 = 0
	goto ap
bv:
	dV = 0
	if r == dV {
		goto bw
	}
	bJ = r
	goto h
g:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if r == 0 {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dR = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	hs = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hr, cj, hs)
	a = m.M
	if ay == 0 {
		goto bx
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		u = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS + 1
	u = ay
	goto R
aZ:
	dL = m.T0[by].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dL != 0 {
		cE = B
		F = dL
		goto a1
	}
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto g
	}
	ho = m.G30
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = Fn981(m, dM, hp)
	a = m.M
	if hq == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(ch))) = dK + 1
	ci = ch
	goto ah
a0:
	if dH <= B {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q+16+B<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dJ {
		ci = cg
		goto ah
	}
	dK = dJ
	ch = cg
	goto ag
bx:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto by
	}
	ht = m.G17
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dT, hu)
	a = m.M
	if hv == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dU = Fn959(m, cj)
	a = m.M
	if dU != 0 {
		u = dU
		goto R
	}
	goto ar
bw:
	t = 0
	aL = q
	aM = t
	aN = 137
	aO = dV
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	aW = t
	goto d
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dW + 1
bz:
	dX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dX + 1
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto at
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	d0 = 2
	aa = cl
	az = ck
	d1 = b + 112
	goto bu
Q:
	L = 0
	ai = 139
	aj = L
	ak = h
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = cD
	goto a
bp:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto bB
	}
	hA = m.G17
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, d9, hB)
	a = m.M
	if hC == 0 {
		cD = cm
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	ea = Fn959(m, cn)
	a = m.M
	if ea == 0 {
		cD = cm
		goto Q
	}
	v = ea
	goto an
bq:
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eb {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eb + 1
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ec {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ec + 1
bD:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ef = 2
	ab = cp
	aB = co
	eg = b + 112
	goto br
bs:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		aC = 0
		ai = 141
		aj = aC
		ak = h
		al = d
		am = g
		an = aC
		ao = aC
		ap = aC
		aq = aC
		ar = bz
		goto a
	}
	hF = m.G23
	if z == hF {
		goto av
	}
	hG = m.G24
	if z == hG {
		goto av
	}
	hH = m.G5
	if z != hH {
		goto bE
	}
av:
	hI = m.G23
	en = base.B2i32(z == hI)
bF:
	if en == 0 {
		goto aw
	}
	eo = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[8])))
	hL = m.Env.PyDict_SetItem(m, f, hK, z)
	a = m.M
	if eo <= hL {
		goto aw
	}
	bG = 143
	bH = eo
U:
	bI = 0
	ai = bG
	aj = bI
	ak = h
	al = d
	am = g
	an = f
	ao = bI
	ap = bI
	aq = bI
	ar = bH
	goto a
bE:
	el = 0
	em = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if el <= em {
		en = em
		goto bF
	}
	bG = 142
	bH = el
	goto U
aw:
	hM = m.G23
	if A == hM {
		goto ax
	}
	hN = m.G24
	if A == hN {
		goto ax
	}
	hO = m.G5
	if A != hO {
		goto bG
	}
ax:
	hP = m.G23
	er = base.B2i32(A == hP)
bH:
	if er == 0 {
		goto ay
	}
	es = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9])))
	hS = m.Env.PyDict_SetItem(m, f, hR, A)
	a = m.M
	if es <= hS {
		goto ay
	}
	bG = 145
	bH = es
	goto U
bG:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ep <= eq {
		er = eq
		goto bH
	}
	bG = 144
	bH = ep
	goto U
ay:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bI:
	ad = 0
	j = ad
	l = ad
	n = ad
	H = ad
	o = ad
	eu = -1
	cq = ad
bJ:
	ev = eu + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= ev {
		goto bK
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(hU+cq)))
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ew {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + 1
bL:
	if H == 0 {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	ez = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[4])))
	cr = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[10])))
	hW = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hV, cr, hW)
	a = m.M
	if aD == 0 {
		goto bM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		w = aD
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA + 1
	w = aD
az:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h1 = m.G28
	if h0 == h1 {
		goto bN
	}
	I = 0
	ae = w
	eH = -2147483647
	eI = b + 112 | 4
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	h2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[11])))
	if J == 0 {
		eR = I
		eS = ae
		goto bP
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ + 1
bQ:
	e = m.Env.PyObject_Vectorcall(m, ae, eI, eH, J)
	a = m.M
	if I == 0 {
		goto W
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto W
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eO {
		goto aB
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eP
	if eP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if e != 0 {
		goto bR
	}
	eQ = 0
	eR = eQ
	eS = eQ
bP:
	eT = 0
	cJ = eR
	cK = eS
	cL = eT
	cM = i
	cN = eT
	cO = 147
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aC:
	aL = 0
	aM = i
	aN = 147
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = n
	aU = o
	aV = l
	aW = j
	goto d
X:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aD:
	iv = Fn1105(m)
	a = m.M
	if iv != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	iw = m.G1
	ix = m.G35
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, iw+44210, b+32)
	a = m.M
bS:
	cJ = 0
	cK = af
	cL = 0
	cM = i
	cN = cC
	cO = cz
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aE:
	aL = 0
	aM = i
	aN = fG
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = j
	goto d
bK:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto aF
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	ir = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ir == 0 {
		goto aG
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[12])))
	iu = m.Env.PyDict_SetItem(m, f, it, g)
	a = m.M
	if 0 <= iu {
		goto aG
	}
	ai = 158
	aj = H
	ak = h
	al = d
	am = g
	an = f
	ao = n
	ap = o
	aq = l
	ar = j
	goto a
bT:
	aL = fC
	aM = i
	aN = 156
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = ah
	goto d
bM:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bU
	}
	hX = m.G17
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, eB, hY)
	a = m.M
	if hZ == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	eC = Fn959(m, cr)
	a = m.M
	if eC == 0 {
		goto aC
	}
	w = eC
	goto az
bN:
	cs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eD + 1
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eE + 1
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	I = ct
	ae = cs
	eH = 2
	eI = b + 112
	goto bO
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h3 = m.G29
	if eU == h3 {
		goto bX
	}
	h4 = m.G12
	if eU != h4 {
		goto bY
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV != 3 {
		aE = eV
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eX {
		cu = eW
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eX + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = h5
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eY {
		eZ = cu
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eY + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eZ = h6
b0:
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if e0 <= 1073741823 {
		e8 = e0
		cy = cv
		e9 = bA
		fa = bB
		goto aJ
	}
	aF = cv
	aG = bA
	aH = bB
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		K = aF
		D = aG
		E = aH
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc == 0 {
		fk = aF
		fl = aG
		fm = e
		fn = aH
		goto aL
	}
	K = aF
	D = aG
	E = aH
j:
	if n == 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto aa
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	il = m.G1
	bF = Fn1104(m, il+867120, g, E)
	a = m.M
	if bF != 0 {
		goto b1
	}
	fG = 154
	goto aE
aL:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	K = fk
	D = fl
	E = fn
	goto j
b2:
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ig)+112))
	af = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if af != 0 {
		goto b3
	}
	fg = 0
	cA = fg
	cB = ie + 21592
	cC = fg
	goto X
aN:
	aX = 0
	aY = e
	aZ = i
	a0 = fd
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
bY:
	cz = 147
	p = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if p != 0 {
		goto b2
	}
	fd = cz
	goto aN
aJ:
	*(*int32)(unsafe.Add(a, uint32(cy))) = e8 + 1
	aF = cy
	aG = e9
	aH = fa
	goto aK
b4:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
b5:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = e6 + 1
b6:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741824 <= e7 {
		aF = cx
		aG = bC
		aH = bD
		goto aK
	}
	e8 = e7
	cy = cx
	e9 = bC
	fa = bD
	goto aJ
aI:
	if aE < 4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	h7 = m.G1
	h8 = m.G35
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, h7+102482, b)
	a = m.M
	fd = 147
	goto aN
bX:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e1 == 3 {
		goto b4
	}
	aE = e1
	goto aI
b7:
	cw = 0
	e2 = 147
	if !(cw <= aE) {
		aX = cw
		aY = e
		aZ = i
		a0 = e2
		a1 = c
		a2 = h
		a3 = d
		a4 = g
		a5 = f
		a6 = n
		a7 = o
		a8 = l
		a9 = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	e3 = m.G1
	if aE == 1 {
		goto b8
	}
	e4 = 21592
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + e4
	ib = m.G35
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, e3+44210, b+16)
	a = m.M
	aX = cw
	aY = e
	aZ = i
	a0 = e2
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
b8:
	e4 = 102944
	goto b9
b3:
	ih = m.G1
	ag = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		cA = 1
		cB = ih + 102944
		cC = 0
		goto X
	}
	ii = m.G1
	aI = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aI == 0 {
		cA = 2
		cB = ii + 21592
		cC = ag
		goto X
	}
	fh = 0
	ij = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ik = Fn1103(m, ij, 3)
	a = m.M
	if !(fh <= ik) {
		at = aI
		au = af
		av = fh
		bL = i
		aw = ag
		cY = cz
		bM = c
		bN = h
		bO = d
		bP = g
		bQ = f
		bR = n
		bS = o
		bT = l
		bU = j
		ax = p
		goto H
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		K = aI
		D = af
		E = ag
		goto j
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		K = aI
		D = af
		E = ag
		goto j
	}
	fk = aI
	fl = af
	fm = p
	fn = ag
	goto aL
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+52))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+56))
	if fy == 0 {
		goto aP
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if fz == 0 {
		goto aP
	}
	im = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	ah = im
aQ:
	if ah != 0 {
		goto ca
	}
	fG = 155
	goto aE
aP:
	if fx == 0 {
		goto cb
	}
	in = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if in != 0 {
		io = Fn960(m, d, i)
		a = m.M
		ah = io
		goto aQ
	}
cb:
	ip = Fn961(m, d, i)
	a = m.M
	ah = ip
	goto aQ
ca:
	if j == 0 {
		goto ab
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto ab
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fC = 0
	iq = m.Env.PyDict_SetItem(m, g, ah, D)
	a = m.M
	if fC <= iq {
		j = ah
		l = K
		n = D
		H = i
		o = E
		eu = ev
		cq = cq + 4
		goto bJ
	}
	goto bT
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fF + 1
cc:
	ba = c
	bb = f
	bc = H
	bd = h
	be = d
	bf = g
	bg = f
	bh = n
	bi = o
	bj = l
	bk = j
	goto G
a2:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cd
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, fO, iD)
	a = m.M
	if iE == 0 {
		bJ = F
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	fP = Fn959(m, cF)
	a = m.M
	if fP == 0 {
		bJ = F
		goto h
	}
	x = fP
	goto ai
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fQ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fQ + 1
ce:
	fR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fR {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fR + 1
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	fU = 2
	aK = cG
	as = cH
	fV = b + 112
	goto a4
a5:
	iJ = m.Env.PyList_Append(m, c, N)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	if iJ == 0 {
		B = cE
		r = F
		goto af
	}
	f2 = N
	bK = F
	goto am
}
func Fn1877(m *base.Module) int32 {
	a := m.M
	var bH, b, au, c, X, bI, bJ, bK, bL, bM, av, Y, bN, bO, bP, bQ int32
	var bR, aw, C, bS, bT, bU, bV, bW, bX, ax, j, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ay, q, b7, b8, b9, ca, cb, cc, cd, az, D, ce int32
	var cf, cg, ch, ci, cj, aA, E, ck, cl, cm, cn, co, cp, aB, Z, cq int32
	var cr, cs, ct, cu, aC, F, cv, cw, cx, cy, cz, cA, aD, h, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, aE, G, cL, cM, cN, cO, cP, cQ int32
	var aF, aa, cR, cS, cT, cU, cV, aG, r, cW, cX, cY, cZ, c0, c1, c2 int32
	var aH, H, c3, c4, c5, c6, c7, c8, aI, I, c9, da, db, dc, dd, de int32
	var aJ, aK, aq, df, dg, dh, di, aL, ab, dj, dk, dl, dm, dn, aM, k int32
	var do, dp, dq, dr, ds, dt, du, dv, aN, o, dw, dx, dy, dz, dA, dB int32
	var dC, dD, aO, J, dE, dF, dG, dH, dI, aP, d, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aQ, s, d7, d8, d9, ea, eb, ec, ed, aR, K, ee, aS int32
	var ef, eg, eh, ei, aT, L, ej, ek, el, em, en, eo, aU, l, ep, eq int32
	var er, es, et, eu, ev, ew, aV, ac, ex, ey, ez, eA, eB, aW, n, eC int32
	var eD, aX, eE, eF, eG, eH, eI, eJ, aY, ad, eK, eL, eM, eN, eO, aZ int32
	var t, eP, eQ, a0, eR, eS, eT, eU, a1, ae, eV, eW, eX, eY, eZ, a2 int32
	var af, e0, e1, e2, e3, e4, a3, N, e5, e6, e7, e8, e9, fa, a4, u int32
	var fb, fc, fd, fe, ff, fg, fh, a5, v, fi, fj, fk, fl, fm, fn, fo int32
	var a6, ag, fp, fq, fr, fs, ft, a7, ah, fu, fv, fw, fx, fy, a8, O int32
	var fz, fA, fB, fC, fD, fE, a9, P, fF, ba, fG, fH, fI, fJ, bb, Q int32
	var fK, fL, fM, fN, fO, fP, bc, R, fQ, fR, fS, fT, fU, fV, bd, ai int32
	var fW, fX, fY, fZ, f0, be, aj, f1, f2, f3, f4, f5, bf, w, f6, f7 int32
	var f8, f9, ga, gb, gc, bg, S, gd, ge, gf, gg, gh, gi, bh, T, gj int32
	var gk, gl, gm, gn, gp, bi, x, gq, gr, gs, gt, gu, gv, gw, bj, f int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bk, g, gI, gJ, gK int32
	var gL, ar, gM, gN, gO, gP, gQ, bl, U, gR, gS, gT, gU, gV, gW, bm int32
	var V, gX, gY, gZ, g0, g1, g2, bn, ak, g3, g4, g5, g6, g7, bo, al int32
	var g8, g9, ha, hb, hc, bp, y, hd, he, hf, hg, hh, hi, hj, bq, z int32
	var hk, hl, hm, hn, ho, hp, hq, br, A, hr, hs, ht, hu, hv, hw, hx int32
	var bs, am, hy, hz, hA, hB, bt, an, hC, hD, hE, hF, hG, bu, ao, hH int32
	var hI, hJ, hK, hL, bv, p, hM, hN, hO, hP, hQ, hR, hS, hT, bw, W int32
	var hU, hV, hW, hX, hY, hZ, bx, B, h0, h1, h2, h3, h4, h5, h6, by int32
	var e, h7, h8, h9, ia, ib, ic, id, ie, bz, ig, ih, ii, ij, bA, i int32
	var ik, il, im, in, io, ip, iq, ir, is, it, bB, bC, bD, as, bE, at int32
	var bF, bG, ap int32
	var iu, iv, iw, ix, iy, iz int64
	bH = m.G0
	b = bH - 336
	m.G0 = b
	au = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ap = au
		goto b
	}
	X = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	bM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	av = Fn1903(m, b+252, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = av
	if av == 0 {
		goto a
	}
	Y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	aw = Fn1903(m, b+248, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))) = aw
	if aw == 0 {
		goto a
	}
	C = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	ax = Fn1903(m, b+244, b+256, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	ay = Fn1903(m, b+240, b+256, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = ay
	if ay == 0 {
		goto a
	}
	q = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	az = Fn1903(m, b+236, b+256, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41]))) = az
	if az == 0 {
		goto a
	}
	D = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	aA = Fn1903(m, b+232, b+256, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	aB = Fn1903(m, b+228, b+256, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50]))) = aB
	if aB == 0 {
		goto a
	}
	Z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	aC = Fn1903(m, b+224, b+256, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[54]))) = aC
	if aC == 0 {
		goto a
	}
	F = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	aD = Fn1903(m, b+220, b+256, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	aE = Fn1903(m, b+216, b+256, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))) = aE
	if aE == 0 {
		goto a
	}
	G = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	aF = Fn1903(m, b+212, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73]))) = aF
	if aF == 0 {
		goto a
	}
	aa = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[75])))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[76])))
	aG = Fn1903(m, b+208, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[77]))) = aG
	if aG == 0 {
		goto a
	}
	r = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	aH = Fn1903(m, b+204, b+256, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84]))) = aH
	if aH == 0 {
		goto a
	}
	H = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	aI = Fn1903(m, b+200, b+256, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90]))) = aI
	if aI == 0 {
		goto a
	}
	I = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = da
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	aJ = Fn1903(m, b+196, b+256, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aK
	aq = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[97])))
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[98])))
	aL = Fn1903(m, b+192, b+256, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99]))) = aL
	if aL == aK {
		goto a
	}
	ab = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	aM = Fn1903(m, b+188, b+256, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))) = aM
	if aM == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	iu = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iu
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	aN = Fn1903(m, b+184, b+256, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = aN
	if aN == 0 {
		goto a
	}
	o = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	aO = Fn1903(m, b+180, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	iv = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iv
	dE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	dH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	aP = Fn1903(m, b+176, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122]))) = aP
	if aP == 0 {
		goto a
	}
	d = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	aQ = Fn1903(m, b+172, b+256, d5, d4, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	aR = Fn1903(m, b+168, b+256, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = aR
	if aR == 0 {
		goto a
	}
	K = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ee
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aS
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	aT = Fn1903(m, b+164, b+256, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156]))) = aT
	if aT == 0 {
		goto a
	}
	L = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	aU = Fn1903(m, b+160, b+256, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161]))) = aU
	if aU == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eq
	iw = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iw
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	aV = Fn1903(m, b+156, b+256, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169]))) = aV
	if aV == 0 {
		goto a
	}
	ac = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[171])))
	eB = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	aW = Fn1903(m, b+152, b+256, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173]))) = aW
	if aW == 0 {
		goto a
	}
	n = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eD
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aX
	eE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	aY = Fn1903(m, b+148, b+256, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178]))) = aY
	if aY == 0 {
		goto a
	}
	ad = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[180])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181])))
	aZ = Fn1903(m, b+144, b+256, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eQ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a0
	eR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	eT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	eU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	a1 = Fn1903(m, b+140, b+256, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187]))) = a1
	if a1 == 0 {
		goto a
	}
	ae = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[189])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[190])))
	a2 = Fn1903(m, b+136, b+256, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[191]))) = a2
	if a2 == 0 {
		goto a
	}
	af = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[193])))
	a3 = Fn1903(m, b+132, b+256, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[194]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	a4 = Fn1903(m, b+128, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[198]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	fh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	a5 = Fn1903(m, b+124, b+256, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203]))) = a5
	if a5 == 0 {
		goto a
	}
	v = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	a6 = Fn1903(m, b+120, b+256, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208]))) = a6
	if a6 == 0 {
		goto a
	}
	ag = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	fs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	ft = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	a7 = Fn1903(m, b+116, b+256, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[212]))) = a7
	if a7 == 0 {
		goto a
	}
	ah = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214])))
	fy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	a8 = Fn1903(m, b+112, b+256, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216]))) = a8
	if a8 == 0 {
		goto a
	}
	O = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	fD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	fE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	a9 = Fn1903(m, b+108, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[219]))) = a9
	if a9 == 0 {
		goto a
	}
	P = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ba
	fG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[221])))
	fJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222])))
	bb = Fn1903(m, b+104, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223]))) = bb
	if bb == 0 {
		goto a
	}
	Q = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	fO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	fP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[227])))
	bc = Fn1903(m, b+100, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[228]))) = bc
	if bc == 0 {
		goto a
	}
	R = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	fU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[231])))
	fV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[232])))
	bd = Fn1903(m, b+96, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[233]))) = bd
	if bd == 0 {
		goto a
	}
	ai = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[15])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[176])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[235])))
	be = Fn1903(m, b+92, b+256, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[236]))) = be
	if be == 0 {
		goto a
	}
	aj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[15])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[238])))
	bf = Fn1903(m, b+88, b+256, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[239]))) = bf
	if bf == 0 {
		goto a
	}
	w = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	gb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	gc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	bg = Fn1903(m, b+84, b+256, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242]))) = bg
	if bg == 0 {
		goto a
	}
	S = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	gh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[244])))
	gi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[245])))
	bh = Fn1903(m, b+80, b+256, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[246]))) = bh
	if bh == 0 {
		goto a
	}
	T = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	gn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[249])))
	bi = Fn1903(m, b+76, b+256, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[250]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[253])))
	bj = Fn1903(m, b+72, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[254]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gD
	ix = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = ix
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	bk = Fn1903(m, b+68, b+256, gG, gF, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263]))) = bk
	if bk == 0 {
		goto a
	}
	g = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gL
	iy = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iy
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ar
	gM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	gP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	bl = Fn1903(m, b+64, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = bl
	if bl == 0 {
		goto a
	}
	U = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	gV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273])))
	gW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[274])))
	bm = Fn1903(m, b+60, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[275]))) = bm
	if bm == 0 {
		goto a
	}
	V = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	g1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[277])))
	g2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[278])))
	bn = Fn1903(m, b+56, b+256, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[279]))) = bn
	if bn == 0 {
		goto a
	}
	ak = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[15])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[281])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[282])))
	bo = Fn1903(m, b+52, b+256, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[283]))) = bo
	if bo == 0 {
		goto a
	}
	al = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	hb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[176])))
	hc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[285])))
	bp = Fn1903(m, b+48, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[286]))) = bp
	if bp == 0 {
		goto a
	}
	y = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	hj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[288])))
	bq = Fn1903(m, b+44, b+256, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[289]))) = bq
	if bq == 0 {
		goto a
	}
	z = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	hp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[293])))
	hq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[294])))
	br = Fn1903(m, b+40, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[295]))) = br
	if br == 0 {
		goto a
	}
	A = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[298])))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	bs = Fn1903(m, b+36, b+256, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[300]))) = bs
	if bs == 0 {
		goto a
	}
	am = m.G1
	iz = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iz
	hy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
	hA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[302])))
	hB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[303])))
	bt = Fn1903(m, b+32, b+256, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[304]))) = bt
	if bt == 0 {
		goto a
	}
	an = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[306])))
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[307])))
	bu = Fn1903(m, b+28, b+256, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[308]))) = bu
	if bu == 0 {
		goto a
	}
	ao = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	hK = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[310])))
	hL = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[311])))
	bv = Fn1903(m, b+24, b+256, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[312]))) = bv
	if bv == 0 {
		goto a
	}
	p = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[318])))
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[319])))
	bw = Fn1903(m, b+20, b+256, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[320]))) = bw
	if bw == 0 {
		goto a
	}
	W = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	hY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[323])))
	hZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[324])))
	bx = Fn1903(m, b+16, b+256, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[325]))) = bx
	if bx == 0 {
		goto a
	}
	B = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	h6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[331])))
	by = Fn1903(m, b+12, b+256, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332]))) = by
	if by == 0 {
		goto a
	}
	e = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ie
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bz
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340])))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[341])))
	bA = Fn1903(m, b+8, b+256, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342]))) = bA
	if bA == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347])))
	bB = Fn1903(m, b+4, b+256, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348]))) = bB
	if bB == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		ap = 0
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	as = 0
	if bD == as {
		bG = as
		goto c
	}
	ap = as
b:
	m.G0 = b + 336
	return ap
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ap = bG
	goto b
a:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		ap = au
		goto b
	}
	at = -1
	bF = bE + at
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		ap = at
		goto b
	}
	bG = at
	goto c
}
func Fn2601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, hD, c, hE, hF, r, dG, aL, hG, hH, j, dH, hI, cn, hJ, as int32
	var co, cp, cq, dI, hK, hL, f, aM, dJ, dK, al, hM, hN, aN, hO, hP int32
	var e, dL, dM, cr, hQ, hR, dN, hS, at, hT, hU, b, dO, dP, dQ, bC int32
	var aO, dR, dS, dT, d, dU, hV, hW, hX, dV, hY, hZ, h0, dW, h1, h2 int32
	var h3, dX, h4, h5, h6, dY, h7, h8, h9, dZ, ia, ib, ic, d0, id, ie int32
	var ig, cs, g, ih, d1, ii, d2, ij, ik, w, d3, ct, il, im, v, d4 int32
	var cu, d5, d6, d7, d8, in, io, d9, ea, eb, ec, ed, bD, ee, ef, eg int32
	var eh, ei, ej, ek, aP, ip, el, em, iq, cv, bE, bF, bG, en, bH, aQ int32
	var p, eo, ep, i, y, h, ir, is, eq, it, cw, er, cx, es, et, cy int32
	var cz, eu, ev, iu, iv, iw, ew, ex, ey, ix, iy, aR, iz, iA, aS, aT int32
	var ez, eA, cA, cB, eB, eC, am, bI, bJ, aU, aj, eD, eE, eF, eG, iB int32
	var eH, iC, eI, iD, iE, an, cC, eJ, eK, z, bK, eL, eM, aV, eN, eO int32
	var eP, eQ, cD, iF, iG, n, eR, cE, eS, eT, eU, eV, iH, iI, cF, A int32
	var eW, eX, cG, iJ, iK, iL, iM, eY, eZ, e0, e1, e2, e3, cH, iN, iO int32
	var B, e4, e5, iP, iQ, iR, iS, e6, e7, e8, e9, fa, fb, iT, iU, fc int32
	var fd, fe, iV, cI, ff, iW, iX, u, l, bL, iY, iZ, au, fg, i0, i1 int32
	var i2, fh, fi, i3, i4, av, fj, i5, i6, i7, fk, fl, fm, i8, i9, ja int32
	var q, jb, jc, jd, je, fn, fo, fp, ao, fq, jf, fr, jg, fs, jh, ji int32
	var E, aW, cJ, x, ft, jj, jk, jl, fu, fv, fw, fx, jm, jn, ak, jo int32
	var fy, jp, fz, jq, jr, ap, fA, fB, fC, cK, js, jt, ju, fD, fE, fF int32
	var cL, jv, jw, aw, fG, fH, fI, jx, jy, jz, fJ, fK, jA, jB, ax, fL int32
	var jC, jD, jE, fM, fN, cM, jF, jG, jH, ay, az, fO, fP, jI, jJ, fQ int32
	var fR, fS, fT, bM, bN, bO, cN, cO, cP, aX, aY, fU, fV, fW, fX, cQ int32
	var cR, aZ, o, fY, fZ, jK, f0, jL, f1, jM, jN, F, f2, jO, jP, a0 int32
	var jQ, jR, jS, jT, a1, jU, jV, f3, f4, jW, jX, jY, jZ, j0, k, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, cS, j1, gd, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, bP, C, kd, ge, ke, gf, kf, kg, s, cT, kh int32
	var gg, gh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, bQ, gi, kt int32
	var cU, bR, gj, D, ku, kv, gk, kw, kx, gl, gm, gn, gp, gq, G, gr int32
	var gs, gt, gu, gv, gw, gx, bS, gy, ky, kz, gz, gA, gB, gC, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, gD, gE, aq, ar, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, c6, bT, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, gF, gG, di, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, gH, gI, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var gJ, gK, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, dj int32
	var dk, dl, dm, dn, g3, g4, g5, g6, g7, g8, g9, do, dp, dq, dr, ds int32
	var dt, du, dv, ha, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, hb, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, hc, hd int32
	var he, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC int32
	t = 0
	hD = m.G0
	c = hD - 32
	m.G0 = c
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[349])))
	r = Fn2521(m, hF, t, t, t, t)
	a = m.M
	if r != 0 {
		goto aN
	}
	dG = 0
	co = 35
	cp = dG
	cq = dG
L:
	dI = 0
	dj = co
	dk = cp
	dl = cq
	dm = dI
	dn = dI
M:
	g3 = dj
	g4 = dk
	g5 = dl
	g6 = dm
	g7 = dn
	g8 = 0
aO:
	g9 = 0
	do = g3
	dp = g4
	dq = g5
	dr = g6
	ds = g7
	dt = g9
	du = g8
	dv = g9
N:
	ha = 0
	dw = do
	dx = dp
	dy = dq
	dz = dr
	dA = ds
	dB = dt
	dC = du
	dD = dv
	dE = ha
	dF = ha
O:
	hb = 0
	U = c
	V = t
	W = r
	X = dw
	Y = dx
	Z = dy
	aa = dz
	ab = dA
	ac = dB
	ad = dC
	ae = dD
	af = dE
	ag = dF
	ah = hb
	ai = hb
a:
	hc = m.G1
	Fn2524(m, hc+35960, X, hc+2089)
	a = m.M
	hd = U
	he = V
	bq = W
	br = Y
	bs = Z
	bt = aa
	bu = ab
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
	bA = ah
	bB = ai
aP:
	if bq == 0 {
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hf {
		goto m
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hg
	if hg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
m:
	if br == 0 {
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hh {
		goto n
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	if hi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
n:
	if bs == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
o:
	if bt == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	if bu == 0 {
		goto q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hn {
		goto q
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ho
	if ho != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	if bw == 0 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hp {
		goto r
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hq
	if hq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	if bx == 0 {
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto s
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ht {
		goto t
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hu
	if hu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto u
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bz == 0 {
		goto v
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hx {
		goto v
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hy
	if hy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
v:
	if bA == 0 {
		goto w
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hz {
		goto w
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hA
	if hA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
w:
	if bB == 0 {
		goto x
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hB {
		goto x
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hC
	if hC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	m.G0 = hd + 32
	return he
aQ:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[350])))
	f = Fn2522(m, as, hL)
	a = m.M
	if f != 0 {
		goto aR
	}
	dO = 37
	dP = as
	dQ = 0
aS:
	bC = 0
	ee = dO
	ef = dP
	eg = dQ
	eh = bC
	ei = bC
	ej = bC
	ek = bC
aT:
	aP = 0
	a2 = ee
	a3 = ef
	a4 = eg
	a5 = eh
	a6 = ei
	a7 = ej
	a8 = ek
	a9 = aP
	ba = aP
	bb = aP
	bc = aP
	bd = aP
f:
	c6 = a2
	bT = a3
	c7 = a4
	c8 = a5
	c9 = a6
	da = a7
	db = a8
	dc = a9
	dd = ba
	de = bb
	df = bc
	dg = bd
	dh = 0
aU:
	gF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gF {
		goto P
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gG
	if gG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
P:
	di = 0
	if dg == di {
		be = c6
		bf = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		bl = dd
		bm = de
		bn = df
		bo = dh
		bp = di
		goto y
	}
	bU = c6
	bV = c7
	bW = c8
	bX = c9
	bY = da
	bZ = db
	b0 = dc
	b1 = dd
	b2 = de
	b3 = df
	b4 = dg
	b5 = dh
	b6 = di
aV:
	gH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gH {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gI
	if gI != 0 {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	be = bU
	bf = bV
	bg = bW
	bh = bX
	bi = bY
	bj = bZ
	bk = b0
	bl = b1
	bm = b2
	bn = b3
	bo = b5
	bp = b6
y:
	if bl == 0 {
		aA = be
		aB = bf
		aC = bg
		aD = bh
		aE = bi
		aF = bj
		aG = bk
		aH = bm
		aI = bn
		aJ = bo
		aK = bp
		goto g
	}
	H = be
	I = bf
	J = bg
	K = bh
	L = bi
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bo
	T = bp
c:
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aA = H
	aB = I
	aC = J
	aD = K
	aE = L
	aF = N
	aG = O
	aH = Q
	aI = R
	aJ = S
	aK = T
g:
	if aK == 0 {
		U = c
		V = t
		W = r
		X = aA
		Y = j
		Z = f
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		af = aG
		ag = aH
		ah = aI
		ai = aJ
		goto a
	}
	b7 = c
	b8 = t
	b9 = r
	ca = aA
	cb = j
	cc = f
	cd = aB
	ce = aC
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	ck = aI
	cl = aJ
	cm = aK
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gL {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gM
	if gM != 0 {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gN = b7
	gO = b8
	gP = b9
	gQ = ca
	gR = cb
	gS = cc
	gT = cd
	gU = ce
	gV = cf
	gW = cg
	gX = ch
	gY = ci
	gZ = cj
	g0 = ck
	g1 = cl
	g2 = cm
aX:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	U = gN
	V = gO
	W = gP
	X = gQ
	Y = gR
	Z = gS
	aa = gT
	ab = gU
	ac = gV
	ad = gW
	ae = gX
	af = gY
	ag = gZ
	ah = g0
	ai = g1
	goto a
aN:
	aL = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[351])))
	j = Fn2521(m, hH, aL, aL, aL, aL)
	a = m.M
	if j == 0 {
		co = 36
		cp = 0
		cq = aL
		goto L
	}
	dH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	cn = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[352])))
	as = Fn2521(m, hJ, c+20, 1, cn, cn)
	a = m.M
	if as != 0 {
		goto aQ
	}
	co = 37
	cp = j
	cq = cn
	goto L
Q:
	dj = 39
	dk = j
	dl = f
	dm = 0
	dn = al
	goto M
b:
	ar = 0
	a2 = 45
	a3 = d
	a4 = e
	a5 = b
	a6 = ar
	a7 = aq
	a8 = ar
	a9 = ar
	ba = ar
	bb = ar
	bc = ar
	bd = ar
	goto f
R:
	do = 55
	dp = j
	dq = f
	dr = e
	ds = b
	dt = gE
	du = d
	dv = g
	goto N
z:
	gD = 0
	a2 = c0
	a3 = c1
	a4 = e
	a5 = b
	a6 = c2
	a7 = d
	a8 = g
	a9 = c3
	ba = c4
	bb = c5
	bc = gD
	bd = gD
	goto f
h:
	eo = 16
	ep = 0
	i = ep
	y = bH
	h = ep
i:
	if aQ != 0 {
		goto aY
	}
	ir = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = m.G12
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ir != is {
		goto aZ
	}
	if eq <= y {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(it+y<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(cw)))
	if er < 1073741824 {
		et = er
		cy = cw
		goto S
	}
	cz = cw
T:
	aZ = y + 1
	o = cz
a0:
	if i == 0 {
		goto A
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto A
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	jK = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[353])))
	jL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if f1 == 0 {
		goto a1
	}
	jM = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, o, f0)
	a = m.M
	F = jM
a2:
	if F != 0 {
		goto a3
	}
	cV = 56
	cW = o
	cX = h
	cY = 0
U:
	cZ = 0
	H = cV
	I = e
	J = b
	K = cW
	L = d
	N = g
	O = cX
	P = p
	Q = cY
	R = cZ
	S = cZ
	T = cZ
	goto c
V:
	if 1073741823 < cv {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	en = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bH = bE
	aQ = bF
	p = bG
	goto h
a4:
	ip = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	if el != 0 {
		goto a5
	}
	em = 0
	c0 = ec
	c1 = v
	c2 = ed
	c3 = em
	c4 = bD
	c5 = em
	goto z
a6:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
	if aO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto W
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dS
	if dS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	dT = 0
	d = m.Env.PySet_New(m, dT)
	a = m.M
	if d != 0 {
		goto a7
	}
	g3 = 45
	g4 = j
	g5 = f
	g6 = e
	g7 = b
	g8 = dT
	goto aO
aR:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
	if aM == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	al = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[354])))
	aN = Fn2521(m, hN, al, al, al, al)
	a = m.M
	if aN == al {
		goto Q
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[355])))
	e = Fn2522(m, aN, hP)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dL {
		goto Y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	if e == 0 {
		goto Q
	}
	cr = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[357])))
	dN = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[358])))
	at = Fn2521(m, hR, c+20, dN, hS, dN)
	a = m.M
	if at == 0 {
		dj = 41
		dk = j
		dl = f
		dm = e
		dn = al
		goto M
	}
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[356])))
	b = Fn2522(m, at, hU)
	a = m.M
	if b != 0 {
		goto a6
	}
	dO = 41
	dP = at
	dQ = e
	goto aS
a7:
	dU = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[359])))
	hX = m.Env.PySet_Add(m, d, hW)
	a = m.M
	if hX < dU {
		aq = dU
		goto b
	}
	dV = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[360])))
	h0 = m.Env.PySet_Add(m, d, hZ)
	a = m.M
	if h0 < dV {
		aq = dV
		goto b
	}
	dW = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[361])))
	h3 = m.Env.PySet_Add(m, d, h2)
	a = m.M
	if h3 < dW {
		aq = dW
		goto b
	}
	dX = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[362])))
	h6 = m.Env.PySet_Add(m, d, h5)
	a = m.M
	if h6 < dX {
		aq = dX
		goto b
	}
	dY = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[363])))
	h9 = m.Env.PySet_Add(m, d, h8)
	a = m.M
	if h9 < dY {
		aq = dY
		goto b
	}
	dZ = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[364])))
	ic = m.Env.PySet_Add(m, d, ib)
	a = m.M
	if ic < dZ {
		aq = dZ
		goto b
	}
	d0 = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[365])))
	ig = m.Env.PySet_Add(m, d, ie)
	a = m.M
	if ig < d0 {
		aq = d0
		goto b
	}
	cs = 0
	g = m.Env.PyList_New(m, cs)
	a = m.M
	if g == 0 {
		do = 53
		dp = j
		dq = f
		dr = e
		ds = b
		dt = cs
		du = d
		dv = 0
		goto N
	}
	ih = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[353])))
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d2 == 0 {
		goto a8
	}
	ij = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, r, d1)
	a = m.M
	w = ij
a9:
	if w == 0 {
		gE = cs
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d3 + 1
ba:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ct
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	v = m.Env.PyObject_VectorcallMethod(m, im, c+20, int32(-2147483647), ct)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto D
	}
	cu = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		d6 = cu
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		goto D
	}
	d6 = d5
bb:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if v == 0 {
		gE = ct
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	in = m.G12
	if d8 == in {
		goto bc
	}
	io = m.G29
	if d8 != io {
		goto bd
	}
bc:
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d9 <= 1073741823 {
		goto be
	}
	bH = 0
	aQ = 0
	p = v
	goto h
a8:
	ik = m.Env.PyObject_GetAttr(m, r, d1)
	a = m.M
	w = ik
	goto a9
bd:
	ec = 55
	ed = 0
	bD = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bD != 0 {
		goto a4
	}
	ee = ec
	ef = v
	eg = e
	eh = b
	ei = ed
	ej = d
	ek = g
	goto aT
be:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ea
	eb = 0
	cv = ea
	bE = eb
	bF = eb
	bG = v
	goto V
a5:
	iq = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = iq
	bE = -1
	bF = el
	bG = bD
	goto V
bf:
	cV = gB
	cW = o
	cX = k
	cY = gC
	goto U
j:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ey + 1
bg:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[367])))
	aR = Fn2600(m, iy)
	a = m.M
	if aR == 0 {
		bK = f
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G28
	if iz == iA {
		goto bh
	}
	am = f
	bI = -2147483647
	bJ = c + eo
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	aj = Fn2547(m, am, bJ, bI)
	a = m.M
	Fn2513(m, aU)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eD {
		goto ab
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	if aj == 0 {
		goto ad
	}
	iB = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[368])))
	iC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eI == 0 {
		goto bi
	}
	iD = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, aj, eH)
	a = m.M
	an = iD
bj:
	if an != 0 {
		goto bk
	}
	cC = 0
	b7 = c
	b8 = t
	b9 = r
	ca = 60
	cb = j
	cc = f
	cd = e
	ce = b
	cf = i
	cg = d
	ch = g
	ci = h
	cj = cC
	ck = cC
	cl = cC
	cm = aj
	goto aW
aY:
	eu = m.T0[aQ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eu != 0 {
		aZ = y
		o = eu
		goto a0
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto j
	}
	iu = m.G30
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn2544(m, ev, iv)
	a = m.M
	if iw != 0 {
		goto bl
	}
	cV = 55
	cW = i
	cX = h
	cY = 0
	goto U
S:
	*(*int32)(unsafe.Add(a, uint32(cy))) = et + 1
	cz = cy
	goto T
aZ:
	if eq <= y {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+eo+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < es {
		cz = cx
		goto T
	}
	et = es
	cy = cx
	goto S
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
F:
	dw = cQ
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = cR
	goto O
ad:
	cQ = 60
	cR = 0
	goto F
bm:
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ + 1
bn:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = m.Env.PyObject_VectorcallMethod(m, iG, c+12, int32(-2147483647), cD)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eR {
		goto G
	}
	cE = eR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		eT = cE
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS
bo:
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if n != 0 {
		goto bp
	}
	cQ = 60
	cR = cD
	goto F
aa:
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eL {
		goto ad
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM
	aV = 0
	eN = 60
	if eM == aV {
		gN = c
		gO = t
		gP = r
		gQ = eN
		gR = j
		gS = f
		gT = e
		gU = b
		gV = i
		gW = d
		gX = g
		gY = h
		gZ = aV
		g0 = aV
		g1 = aV
		g2 = bK
		goto aX
	}
	cQ = eN
	cR = aV
	goto F
bh:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
br:
	cA = 2
	cB = c + 12
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eC
	if eC != 0 {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = aS
	bI = cA
	bJ = cB
	aU = aT
	goto E
bi:
	iE = m.Env.PyObject_GetAttr(m, aj, eH)
	a = m.M
	an = iE
	goto bj
bk:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	z = Fn2602(m, an, 1)
	a = m.M
	if z != 0 {
		goto bm
	}
	bK = an
	goto aa
bp:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	cF = 0
	A = m.Env.PyObject_VectorcallMethod(m, iI, c+12, int32(-2147483646), cF)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cG = 62
	if A == 0 {
		U = c
		V = t
		W = r
		X = cG
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = 0
		ai = cF
		goto a
	}
	iJ = m.G23
	if A == iJ {
		goto ah
	}
	iK = m.G24
	if A == iK {
		goto ah
	}
	iL = m.G5
	if A != iL {
		goto bt
	}
ah:
	iM = m.G23
	e0 = base.B2i32(A == iM)
bu:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e1 {
		goto ai
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	if e0 == 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e3 + 1
bv:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cH
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	B = m.Env.PyObject_VectorcallMethod(m, iO, c+12, int32(-2147483647), cH)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e4 {
		goto ak
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	if e5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if B != 0 {
		goto bw
	}
	U = c
	V = t
	W = r
	X = cG
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = cH
	ai = 0
	goto a
al:
	aA = 62
	aB = e
	aC = b
	aD = i
	aE = d
	aF = g
	aG = h
	aH = n
	aI = fW
	aJ = 0
	aK = fX
	goto g
bt:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eZ < eY {
		fW = eY
		fX = A
		goto al
	}
	e0 = eZ
	goto bu
H:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto bx
	}
	U = c
	V = t
	W = r
	X = 66
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = u
	ai = cF
	goto a
aj:
	iV = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[372])))
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		u = cI
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ff + 1
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[372])))
	u = iX
	goto H
bw:
	iP = m.G23
	if B == iP {
		goto am
	}
	iQ = m.G24
	if B == iQ {
		goto am
	}
	iR = m.G5
	if B != iR {
		goto by
	}
am:
	iS = m.G23
	e8 = base.B2i32(B == iS)
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if e8 == 0 {
		goto aj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fc = m.Env.PyObject_VectorcallMethod(m, iU, c+12, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	if fc != 0 {
		u = fc
		goto H
	}
	dw = cG
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = n
	goto O
by:
	e6 = 0
	e7 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if e7 < e6 {
		fW = e6
		fX = B
		goto al
	}
	e8 = e7
	goto bz
bx:
	bL = 66
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[374])))
	au = Fn2600(m, iZ)
	a = m.M
	if au != 0 {
		goto bB
	}
	aX = bL
	aY = 0
k:
	fU = aX
	fV = aY
bC:
	H = fU
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = 0
	T = fV
	goto c
bB:
	fg = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[375])))
	i2 = m.Env.PyDict_SetItem(m, l, i1, au)
	a = m.M
	if i2 < fg {
		cN = bL
		cO = fg
		cP = au
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[376])))
	av = Fn2600(m, i4)
	a = m.M
	if av != 0 {
		goto bD
	}
	aX = 67
	aY = 0
	goto k
I:
	H = cN
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = cO
	T = cP
	goto c
bD:
	fj = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[377])))
	i7 = m.Env.PyDict_SetItem(m, l, i6, av)
	a = m.M
	if i7 < fj {
		cN = bL
		cO = fj
		cP = av
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	fm = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[378])))
	ja = m.G5
	q = Fn2603(m, e, i9, ja)
	a = m.M
	if q == fm {
		goto ar
	}
	jb = m.G23
	if q == jb {
		goto as
	}
	jc = m.G24
	if q == jc {
		goto as
	}
	jd = m.G5
	if q != jd {
		goto bE
	}
as:
	je = m.G23
	fp = base.B2i32(q == je)
bF:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if fp != 0 {
		goto bG
	}
	if 1073741823 < ao {
		goto at
	}
	fq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fq
	if fq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	jf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[379])))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if fs == 0 {
		goto bH
	}
	jh = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, e, fr)
	a = m.M
	E = jh
bI:
	if E == 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	if aW == 1073741823 {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW == 0 {
		cJ = E
		goto au
	}
	x = E
d:
	ft = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[380])))
	jl = m.Env.PyDict_SetItem(m, l, jk, x)
	a = m.M
	if ft <= jl {
		goto bJ
	}
	H = bL
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = ft
	T = x
	goto c
ar:
	fU = 68
	fV = fm
	goto bC
l:
	a2 = bM
	a3 = bN
	a4 = e
	a5 = b
	a6 = i
	a7 = d
	a8 = g
	a9 = h
	ba = l
	bb = n
	bc = u
	bd = bO
	goto f
bE:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fn <= fo {
		fp = fo
		goto bF
	}
	bM = 68
	bN = q
	bO = fn
	goto l
au:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	x = cJ
	goto d
bG:
	if 1073741823 < ao {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	if ao == 1073741823 {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		x = q
		goto d
	}
	cJ = q
	goto au
bH:
	ji = m.Env.PyObject_GetAttr(m, e, fr)
	a = m.M
	E = ji
	goto bI
bJ:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	fw = 0
	fx = 69
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[381])))
	ak = Fn2600(m, jn)
	a = m.M
	if ak == 0 {
		H = fx
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = l
		Q = n
		R = u
		S = fw
		T = 0
		goto c
	}
	jo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[382])))
	jp = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fz == 0 {
		goto bK
	}
	jq = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, ak, fy)
	a = m.M
	ap = jq
bL:
	if ap == 0 {
		cN = fx
		cO = fw
		cP = ak
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto aw
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	fC = 0
	cK = 66
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[383])))
	ju = m.Env.PyDict_SetItem(m, l, jt, ap)
	a = m.M
	if ju < fC {
		bM = cK
		bN = ap
		bO = fC
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto ax
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	fF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fF + 1
bM:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aw = m.Env.PyObject_VectorcallMethod(m, jw, c+12, int32(-2147483647), cL)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fG {
		goto ay
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fH
	if fH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	if aw != 0 {
		goto bN
	}
	aX = 70
	aY = cL
	goto k
bK:
	jr = m.Env.PyObject_GetAttr(m, ak, fy)
	a = m.M
	ap = jr
	goto bL
bN:
	fI = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[351])))
	jz = m.Env.PyDict_SetItem(m, l, jy, aw)
	a = m.M
	if jz < fI {
		bM = cK
		bN = aw
		bO = fI
		goto l
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[384])))
	ax = m.Env.PyUnicode_Join(m, jB, g)
	a = m.M
	if ax == 0 {
		aX = 71
		aY = 0
		goto k
	}
	fL = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[385])))
	jE = m.Env.PyDict_SetItem(m, l, jD, ax)
	a = m.M
	if jE < fL {
		bM = cK
		bN = ax
		bO = fL
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fM {
		goto aA
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fN
	if fN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	cM = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[386])))
	jH = m.Env.PyDict_SetItem(m, l, jG, u)
	a = m.M
	if !(cM <= jH) {
		aX = 66
		aY = cM
		goto k
	}
	ay = Fn2604(m, l)
	a = m.M
	if ay == 0 {
		U = c
		V = t
		W = r
		X = 74
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = u
		ai = l
		goto a
	}
	az = Fn2605(m, ay)
	a = m.M
	if az == 0 {
		H = 74
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = ay
		Q = n
		R = u
		S = l
		T = cM
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fO {
		goto aB
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fP
	if fP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[387])))
	fQ = m.Env.PyUnicode_Join(m, jJ, az)
	a = m.M
	if fQ == 0 {
		fR = 0
		c6 = 74
		bT = az
		c7 = e
		c8 = b
		c9 = i
		da = d
		db = g
		dc = h
		dd = fR
		de = n
		df = u
		dg = fR
		dh = l
		goto aU
	}
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	hd = c
	he = fQ
	bq = r
	br = j
	bs = f
	bt = e
	bu = b
	bv = i
	bw = d
	bx = g
	by = h
	bz = n
	bA = u
	bB = l
	goto aP
a1:
	jN = m.Env.PyObject_GetAttr(m, o, f0)
	a = m.M
	F = jN
	goto a2
a3:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jO = m.G9
	jP = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[388])))
	if f2 == jO {
		goto bO
	}
	jQ = m.G33
	if f2 != jQ {
		goto bP
	}
bO:
	jR = m.Env.PyDict_GetItemRef(m, F, a0, c+12)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+87)))
	if jT&4 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = m.Env.PyTuple_Pack(m, int32(1), c)
	a = m.M
	if a1 == 0 {
		goto e
	}
	jU = m.G31
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	m.Env.PyErr_SetObject(m, jV, a1)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jW
aD:
	if k != 0 {
		goto bR
	}
	c0 = 56
	c1 = F
	c2 = o
	c3 = h
	c4 = p
	c5 = 0
	goto z
bP:
	j0 = m.Env.PyObject_GetItem(m, F, a0)
	a = m.M
	k = j0
	goto aD
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jZ
	goto aD
bQ:
	jX = m.G31
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetObject(m, jY, a0)
	a = m.M
	goto e
bR:
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	if h == 0 {
		goto J
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f7 {
		goto J
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f8
	if f8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	f9 = m.Env.PySet_Contains(m, d, k)
	a = m.M
	if -1 < f9 {
		gc = f9
		goto aF
	}
	ga = 0
	gb = Fn2606(m, d, k)
	a = m.M
	if ga <= gb {
		gc = gb
		goto aF
	}
	gB = 57
	gC = ga
bS:
	goto bf
aF:
	if gc != 1 {
		i = o
		y = aZ
		h = k
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j1 = m.G11
	if cS != j1 {
		goto bT
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		C = k
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
	C = k
aG:
	kd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[382])))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if gf == 0 {
		goto bU
	}
	kf = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, o, ge)
	a = m.M
	s = kf
bV:
	if s != 0 {
		goto bW
	}
	gr = 0
bX:
	gs = 0
	bU = 58
	bV = e
	bW = b
	bX = o
	bY = d
	bZ = g
	b0 = k
	b1 = p
	b2 = gs
	b3 = gs
	b4 = C
	b5 = 0
	b6 = gr
	goto aV
bT:
	j2 = m.G25
	if cS != j2 {
		goto bY
	}
	j3 = m.G25
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
	j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bP = j5
aH:
	if bP != 0 {
		C = bP
		goto aG
	}
	gB = 58
	gC = 0
	goto bS
bY:
	j6 = m.G22
	if cS == j6 {
		j7 = m.G22
		j8 = *(*int32)(unsafe.Add(a, uint32(j7)+44))
		j9 = m.T0[j8].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bP = j9
		goto aH
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[389])))
	kc = m.Env.PyObject_Format(m, k, kb)
	a = m.M
	bP = kc
	goto aH
bU:
	kg = m.Env.PyObject_GetAttr(m, o, ge)
	a = m.M
	s = kg
	goto bV
bZ:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto aI
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto aJ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gx <= bS {
		goto aK
	}
	if bS <= gx>>1 {
		goto aK
	}
	gy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gy + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bS + 1
	ky = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ky+bS<<2))) = G
b1:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		i = o
		y = aZ
		h = k
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		i = o
		y = aZ
		h = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = o
	y = aZ
	h = k
	goto i
bW:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = m.G11
	if cT != kh {
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(s)))
	if gg <= 1073741823 {
		goto b3
	}
	D = s
K:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kv
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	gk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	kw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gm = 25
	gn = 31
	gp = 2
	gq = 7
	G = Fn2607(m, c+20, 3, kw+kx+1, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
	a = m.M
	if G != 0 {
		goto bZ
	}
	gr = D
	goto bX
aL:
	if 1073741823 < cU {
		D = bR
		goto K
	}
	gj = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		D = bR
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = bR
	goto K
b2:
	ki = m.G25
	if cT != ki {
		goto b4
	}
	kj = m.G25
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+44))
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bQ = kl
aM:
	if bQ != 0 {
		goto b5
	}
	gi = 0
	a2 = 58
	a3 = s
	a4 = e
	a5 = b
	a6 = o
	a7 = d
	a8 = g
	a9 = k
	ba = p
	bb = gi
	bc = gi
	bd = C
	goto f
b3:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gh
	cU = gh
	bR = s
	goto aL
b4:
	km = m.G22
	if cT == km {
		kn = m.G22
		ko = *(*int32)(unsafe.Add(a, uint32(kn)+44))
		kp = m.T0[ko].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bQ = kp
		goto aM
	}
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[389])))
	ks = m.Env.PyObject_Format(m, s, kr)
	a = m.M
	bQ = ks
	goto aM
b5:
	kt = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = kt
	bR = bQ
	goto aL
aK:
	kz = m.Env.PyList_Append(m, g, G)
	a = m.M
	if kz != -1 {
		goto b1
	}
	c0 = 58
	c1 = G
	c2 = o
	c3 = k
	c4 = p
	c5 = 0
	goto z
}
func Fn3906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, ho, b, dv, bi, dw, cs, dx, ct, dy, cu, dz, hp, dA, hq, cv int32
	var dB, cw, dC, cx, dD, bj, hr, hs, ht, hu, dE, hv, dF, dG, cy, cz int32
	var hw, cA, cB, aL, aM, hx, hy, hz, hA, dH, cC, Q, aN, G, hB, hC int32
	var hD, R, dI, dJ, hE, dK, hF, g, aR, d, aS, dL, dM, dN, hG, hH int32
	var aO, hI, hJ, c, dO, aT, dP, dQ, dR, hK, hL, aU, aV, dS, dT, cD int32
	var cE, dU, dV, K, S, bk, bl, dW, f, dX, dY, dZ, d0, d1, e, d2 int32
	var d3, hM, cF, hN, aW, d4, d5, hO, hP, hQ, d6, H, hR, hS, cG, cH int32
	var d7, d8, d9, ea, eb, aX, aP, ec, hT, s, ed, ee, ef, eg, cI, I int32
	var eh, ei, hU, hV, ej, ek, el, bm, hW, em, hX, bn, bo, cJ, bp, en int32
	var bq, h, aY, cK, T, w, hY, hZ, eo, h0, cL, ep, cM, eq, er, cN int32
	var cO, es, et, h1, h2, h3, eu, ev, ew, ex, ey, h4, h5, aZ, a0, ez int32
	var eA, cP, cQ, eB, eC, L, U, br, bs, eD, n, eE, eF, eG, eH, a1 int32
	var eI, h6, h7, a2, a3, eJ, eK, cR, cS, eL, eM, N, V, bt, bu, j int32
	var eN, eO, eP, eQ, bv, eR, h8, h9, a4, a5, eS, eT, cT, cU, eU, eV int32
	var W, a6, bw, bx, l, eW, eX, eY, ia, ib, eZ, i, e0, ic, id, k int32
	var aQ, ie, ig, p, e1, e2, e3, cV, ih, e4, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, by, cW, cX, q, it, e5, iu, e6, iv, iw, o int32
	var cY, a7, cZ, ix, e7, e8, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, bz, iJ, bA, c0, e9, t, iK, bB, iL, iM, iN, fa, O, fb, iO int32
	var iP, fc, iQ, iR, iS, iT, fd, bC, bD, bE, bF, fe, ff, a8, fg, fh int32
	var fi, fj, fk, fl, fm, fn, iU, iV, bG, fo, fp, fq, fr, F, fs, ft int32
	var fu, fv, iW, iX, a9, fw, fx, fy, iY, iZ, bH, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, bI, bJ, bK, fI, fJ, X, fK, fL, i0, i1, fM, fN int32
	var u, i2, fO, i3, i4, fP, i5, i6, i7, i8, fQ, fR, fS, Y, fT, fU int32
	var i9, c1, ja, c2, fV, fW, bL, fX, fY, fZ, f0, ba, bb, bc, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, v, x, y, z, A, B, C int32
	var D, gs, gt, r, gu, gv, gw, gx, bM, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, be int32
	var Z, J, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, gI, gJ int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, gK, gL, b0, am, b1, an int32
	var b2, b3, b4, b5, b6, b7, b8, b9, gM, gN, gO, gP, ca, cb, cc, cd int32
	var ds, ce, cf, cg, ch, ci, cj, ck, gQ, dt, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, gR, gS, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, E, P, cl, hb, hc, cm, hd, he, cn, hf, hg int32
	var bf, co, jb, jc, jd, cp, hh, hi, cq, hj, hk, cr, hl, hm, hn, bg int32
	var bh int32
	var je, jf int64
	_, _ = ht, jd
	du = 0
	ho = m.G0
	b = ho - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dv = m.G1
	je = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jf
	if l3 == du {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto d
	}
	if bi == 0 {
		goto T
	}
	dw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 26560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 21592
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, bj+102398, b)
	a = m.M
e:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cq == 0 {
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hj {
		goto m
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hk
	if hk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
m:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cr == 0 {
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hl {
		goto n
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hm
	if hm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
n:
	hn = m.G1
	Fn3701(m, hn+26553, 971, hn+2189)
	a = m.M
	bg = b
	bh = 0
f:
	m.G0 = bg + 112
	return bh
d:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cp == 0 {
		goto e
	}
	hh = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hh {
		goto e
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hi
	if hi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 26560
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 21592
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, co+102398, b+32)
	a = m.M
	goto d
aU:
	bf = aM + 2
	goto c
aV:
	bf = aM + 3
	goto c
aW:
	bf = l2 + cz
	goto c
g:
	cC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[395])))
	R = Fn3683(m, hD, b+80, 2)
	a = m.M
	if R != 0 {
		goto aX
	}
	dI = m.G1
	Fn3701(m, dI+26553, 972, dI+2189)
	a = m.M
	E = b
	P = 0
h:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if cl == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hb {
		goto o
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hc
	if hc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if cm == 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hd {
		goto p
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = he
	if he != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
p:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cn == 0 {
		bg = E
		bh = P
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hf {
		bg = E
		bh = P
		goto f
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hg
	if hg != 0 {
		bg = E
		bh = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bg = E
	bh = P
	goto f
W:
	dF = 3
	dG = l2 & dF
	if dG == dF {
		cB = l2
		goto aY
	}
	cy = b + 56 + l2<<2
	cz = 0
aZ:
	hw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if hw == 0 {
		goto aW
	}
	cA = cz + 1
	if dG^cA != 3 {
		cy = cy + 4
		cz = cA
		goto aZ
	}
	cB = l2 + cA
aY:
	if uint32(l2) < 3 {
		goto g
	}
	aL = b + 56 + cB<<2
	aM = cB
a0:
	hx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hx == 0 {
		bf = aM
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if hy != 0 {
		goto a1
	}
	bf = aM + 1
	goto c
aR:
	hu = m.G1
	dE = 0
	hv = Fn3786(m, l3, dw, b+80, b+56, l2, bi, hu+26560, dE)
	a = m.M
	if hv < dE {
		goto d
	}
	goto W
T:
	if l2 != 3 {
		goto aT
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dD {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dD + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cx
	goto g
U:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dz {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dz + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	hp = m.G1
	dA = 0
	hq = Fn3786(m, l3, dw, b+80, b+56, l2, bi, hp+26560, dA)
	a = m.M
	if hq < dA {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto W
V:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dy + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	goto U
aS:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dx + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	goto V
a1:
	hz = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if hz == 0 {
		goto aU
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if hA == 0 {
		goto aV
	}
	dH = aM + 4
	if dH != 3 {
		aL = aL + 16
		aM = dH
		goto a0
	}
	goto g
aX:
	dJ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[394])))
	dK = 0
	hF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[393])))
	g = Fn3684(m, R, hF)
	a = m.M
	if g == dK {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
	if aR == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	d = Fn3684(m, R, hE)
	a = m.M
	if d == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
	if aS == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto Y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	dN = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[397])))
	aO = Fn3683(m, hH, b+80, 1)
	a = m.M
	if aO != 0 {
		goto a8
	}
	f6 = 973
	f7 = 0
a9:
	f8 = m.G1
	Fn3701(m, f8+26553, f6, f8+2189)
	a = m.M
	f9 = 0
	ga = 0
	gb = f9
	gc = f7
	gd = f9
ba:
	bd = 0
	ao = ga
	ap = bd
	aq = b
	ar = bd
	as = gb
	at = gc
	au = g
	av = d
	aw = gd
	ax = bd
	ay = bd
	az = bd
i:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		aA = ao
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = av
		aH = aw
		aI = ax
		aJ = ay
		aK = az
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		aA = ao
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = av
		aH = aw
		aI = ax
		aJ = ay
		aK = az
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	aF = at
	aG = av
	aH = aw
	aI = ax
	aJ = ay
	aK = az
s:
	if aG == 0 {
		goto t
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gT {
		goto t
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gU
	if gU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	if aF == 0 {
		goto u
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gV {
		goto u
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gW
	if gW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gX {
		goto v
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gY
	if gY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aA == 0 {
		goto w
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto w
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g0
	if g0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if aE == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g1 {
		goto x
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g2
	if g2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	if aI == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g3 {
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g4
	if g4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g5 {
		goto z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g6
	if g6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	if aK == 0 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g7 {
		goto A
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = g8
	if g8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
A:
	if aB == 0 {
		E = aC
		P = aD
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g9 {
		E = aC
		P = aD
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ha
	if ha != 0 {
		E = aC
		P = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	E = aC
	P = aD
	goto h
B:
	gQ = m.G1
	Fn3701(m, gQ+26553, ds, gQ+2189)
	a = m.M
	dt = 0
	if cf == dt {
		aA = ca
		aB = cb
		aC = cc
		aD = dt
		aE = cd
		aF = ce
		aG = cg
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto s
	}
	ao = ca
	ap = cb
	aq = cc
	ar = dt
	as = cd
	at = ce
	au = cf
	av = cg
	aw = ch
	ax = ci
	ay = cj
	az = ck
	goto i
j:
	if am == 0 {
		goto C
	}
	gM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gM {
		goto C
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gN
	if gN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if an == 0 {
		goto D
	}
	gO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gO {
		goto D
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gP
	if gP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	ca = b0
	cb = b9
	cc = b
	cd = b1
	ds = b2
	ce = b3
	cf = g
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	goto B
Z:
	gK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gK {
		b0 = bN
		am = bO
		b1 = bQ
		an = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		b8 = bY
		b9 = bZ
		goto j
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gL
	if gL != 0 {
		b0 = bN
		am = bO
		b1 = bQ
		an = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		b8 = bY
		b9 = bZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	b0 = bN
	am = bO
	b1 = bQ
	an = bR
	b2 = bS
	b3 = bT
	b4 = bU
	b5 = bV
	b6 = bW
	b7 = bX
	b8 = bY
	b9 = bZ
	goto j
aa:
	if dh == 0 {
		b0 = df
		am = dg
		b1 = di
		an = dj
		b2 = dk
		b3 = dl
		b4 = dm
		b5 = dn
		b6 = do
		b7 = dp
		b8 = dq
		b9 = dr
		goto j
	}
	bN = df
	bO = dg
	bP = dh
	bQ = di
	bR = dj
	bS = dk
	bT = dl
	bU = dm
	bV = dn
	bW = do
	bX = dp
	bY = dq
	bZ = dr
	goto Z
b:
	gI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gI {
		goto ab
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gJ
	if gJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	df = Z
	dg = ad
	dh = aa
	di = ab
	dj = ac
	dk = ae
	dl = af
	dm = ag
	dn = ah
	do = ai
	dp = aj
	dq = ak
	dr = al
	goto aa
ac:
	be = 0
	if c4 == be {
		df = c3
		dg = be
		dh = c5
		di = c6
		dj = be
		dk = c7
		dl = c8
		dm = c9
		dn = da
		do = db
		dp = dc
		dq = dd
		dr = de
		goto aa
	}
	Z = c3
	J = c4
	aa = c5
	ab = c6
	ac = be
	ad = be
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	aj = dc
	ak = dd
	al = de
	goto b
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	c3 = gF
	c4 = gv
	c5 = gx
	c6 = gz
	c7 = gA
	c8 = gB
	c9 = gC
	da = gD
	db = gy
	dc = gw
	dd = gu
	de = gE
	goto ac
a:
	gs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gs {
		goto af
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gt
	if gt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	r = 0
	if z == r {
		c3 = r
		c4 = x
		c5 = y
		c6 = r
		c7 = A
		c8 = B
		c9 = C
		da = D
		db = r
		dc = r
		dd = r
		de = r
		goto ac
	}
	gu = r
	gv = x
	gw = r
	gx = y
	bM = z
	gy = r
	gz = r
	gA = A
	gB = B
	gC = C
	gD = D
	gE = r
	gF = r
	goto ad
ag:
	gr = 0
	v = gk
	x = gr
	y = gl
	z = gr
	A = gm
	B = gn
	C = gp
	D = gq
	goto a
ah:
	gk = gf
	gl = 0
	gm = gg
	gn = gh
	gp = gi
	gq = gj
	goto ag
X:
	ge = 0
	gf = R
	gg = 972
	gh = dK
	gi = ge
	gj = ge
	goto ah
a8:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[396])))
	c = Fn3684(m, aO, hJ)
	a = m.M
	if c == 0 {
		dO = 0
		gf = aO
		gg = 973
		gh = dO
		gi = d
		gj = dO
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
	if aT == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bb:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G28
	if hK == hL {
		goto bc
	}
	K = 0
	S = c
	bk = b + 84
	bl = -2147483648
F:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	f = Fn3687(m, S, bk, bl)
	a = m.M
	if K == dW {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto aj
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	if f != 0 {
		goto bd
	}
	f6 = 975
	f7 = c
	goto a9
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dS + 1
be:
	dT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dT + 1
bf:
	cD = 1
	cE = b + 80
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		K = aV
		S = aU
		bk = cE
		bl = cD
		goto F
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		K = aV
		S = aU
		bk = cE
		bl = cD
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aV
	S = aU
	bk = cE
	bl = cD
	goto F
bd:
	d1 = 0
	e = m.Env.PyList_New(m, d1)
	a = m.M
	if e == 0 {
		d2 = m.G1
		Fn3701(m, d2+26553, 976, d2+2189)
		a = m.M
		ga = 0
		gb = d1
		gc = c
		gd = f
		goto ba
	}
	d3 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[398])))
	cF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[399])))
	hN = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hM, cF, hN)
	a = m.M
	if aW == 0 {
		goto bg
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d4 {
		H = aW
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d4 + 1
	H = aW
ak:
	hR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hS = m.G28
	if hR == hS {
		goto bh
	}
	eb = b + 84
	aX = H
	aP = 0
	ec = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	s = Fn3687(m, aX, eb, ec)
	a = m.M
	if aP == 0 {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	ef = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ef {
		goto al
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eg
	if eg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	cI = 0
	I = 976
	if s != 0 {
		goto bj
	}
	eh = 0
	v = e
	x = eh
	y = eh
	z = cI
	A = I
	B = c
	C = d
	D = f
	goto a
am:
	gk = e
	gl = 0
	gm = 976
	gn = c
	gp = d
	gq = f
	goto ag
bg:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bk
	}
	hO = m.G17
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, d5, hP)
	a = m.M
	if hQ == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn3704(m, cF)
	a = m.M
	if d6 == 0 {
		goto am
	}
	H = d6
	goto ak
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < d7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = d7 + 1
bl:
	d8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d8 + 1
bm:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto an
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	eb = b + 80
	aX = cG
	aP = cH
	ec = 3
	goto bi
bj:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G12
	if ei == hU {
		goto bn
	}
	hV = m.G29
	if ei != hV {
		goto bo
	}
bn:
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if ej <= 1073741823 {
		goto bp
	}
	bq = 0
	h = s
	aY = 0
I:
	cK = b + 84
	T = bq
	w = 0
bq:
	if aY != 0 {
		goto br
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hZ = m.G12
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hY != hZ {
		goto bs
	}
	if eo <= T {
		goto k
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(h0+T<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ep < 1073741824 {
		er = ep
		cN = cL
		goto ao
	}
	cO = cL
ap:
	fJ = T + 1
	X = cO
bt:
	if w == 0 {
		goto J
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fK {
		goto J
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fL
	if fL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	i0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i1 = m.G29
	if i0 != i1 {
		goto bu
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		u = Q
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM + 1
	u = Q
aq:
	i2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(i2)+64))
	if fO == 0 {
		goto bv
	}
	i3 = m.G1
	i4 = m.Env.Py_EnterRecursiveCall(m, i3+10679)
	a = m.M
	if i4 == 0 {
		goto bw
	}
	fZ = u
	f0 = 0
bx:
	ba = fZ
	bb = X
	bc = f0
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f1 {
		v = e
		x = ba
		y = h
		z = bc
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f2
	if f2 != 0 {
		v = e
		x = ba
		y = h
		z = bc
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f3 = ba
	f4 = bb
	f5 = bc
by:
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	v = e
	x = f3
	y = h
	z = f5
	A = I
	B = c
	C = d
	D = f
	goto a
as:
	if 1073741823 < cJ {
		bq = bn
		h = bo
		aY = bp
		goto I
	}
	en = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		bq = bn
		h = bo
		aY = bp
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bq = bn
	h = bo
	aY = bp
	goto I
bo:
	bm = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bm != 0 {
		goto bz
	}
	v = e
	x = s
	y = 0
	z = cI
	A = I
	B = c
	C = d
	D = f
	goto a
bp:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	el = 0
	bn = el
	bo = s
	cJ = ek
	bp = el
	goto as
bz:
	hW = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hW)+112))
	if em == 0 {
		v = e
		x = s
		y = bm
		z = cI
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = -1
	bo = bm
	cJ = hX
	bp = em
	goto as
bA:
	fX = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fX
	fY = 0
	if fX != 0 {
		v = e
		x = u
		y = h
		z = fY
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f3 = u
	f4 = X
	f5 = fY
	goto by
bB:
	fZ = 0
	f0 = Y
	goto bx
l:
	fI = m.G1
	Fn3701(m, fI+26553, bJ, fI+2189)
	a = m.M
	ao = e
	ap = bI
	aq = b
	ar = 0
	as = n
	at = c
	au = g
	av = d
	aw = f
	ax = j
	ay = l
	az = bK
	goto i
at:
	bI = fG
	bJ = fH
	bK = 0
	goto l
au:
	bI = k
	bJ = 984
	bK = i
	goto l
K:
	it = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[400])))
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if e6 == 0 {
		goto bC
	}
	iv = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aN, e5)
	a = m.M
	o = iv
bD:
	cY = 0
	a7 = 984
	if o != 0 {
		goto bE
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = 0
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bF:
	cX = 0
	if w != 0 {
		ba = cX
		bb = w
		bc = cX
		goto ar
	}
	v = e
	x = cX
	y = h
	z = 0
	A = I
	B = c
	C = d
	D = f
	goto a
k:
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if w == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h5 = m.G28
	if h4 != h5 {
		L = 0
		U = c
		br = -2147483648
		bs = cK
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ez {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ez + 1
bH:
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eA + 1
bI:
	cP = 1
	cQ = b + 80
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		L = a0
		U = aZ
		br = cP
		bs = cQ
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		L = a0
		U = aZ
		br = cP
		bs = cQ
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = a0
	U = aZ
	br = cP
	bs = cQ
M:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	n = Fn3687(m, U, bs, br)
	a = m.M
	if L == eD {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eG {
		goto aw
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eH
	if eH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	if n != 0 {
		goto bJ
	}
	a1 = 0
	ca = e
	cb = a1
	cc = b
	cd = a1
	ds = 977
	ce = c
	cf = g
	cg = d
	ch = f
	ci = a1
	cj = a1
	ck = a1
	goto B
br:
	es = m.T0[aY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if es != 0 {
		fJ = T
		X = es
		goto bt
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto k
	}
	h1 = m.G30
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = Fn3723(m, et, h2)
	a = m.M
	if h3 == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(cN))) = er + 1
	cO = cN
	goto ap
bs:
	if eo <= T {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h+16+T<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eq {
		cO = cM
		goto ap
	}
	er = eq
	cN = cM
	goto ao
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eI + 1
bK:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = m.G28
	if h6 == h7 {
		goto bL
	}
	N = 0
	V = d
	bt = -2147483647
	bu = cK
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	j = Fn3687(m, V, bu, bt)
	a = m.M
	if N == 0 {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	if j != 0 {
		goto bM
	}
	bv = 0
	ca = e
	cb = bv
	cc = b
	cd = n
	ds = 979
	ce = c
	cf = g
	cg = d
	ch = f
	ci = bv
	cj = bv
	ck = bv
	goto B
bL:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eJ + 1
bN:
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eK + 1
bO:
	cR = 2
	cS = b + 80
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		N = a3
		V = a2
		bt = cR
		bu = cS
		goto O
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		N = a3
		V = a2
		bt = cR
		bu = cS
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = a3
	V = a2
	bt = cR
	bu = cS
	goto O
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
bP:
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h9 = m.G28
	if h8 == h9 {
		goto bQ
	}
	W = g
	a6 = 0
	bw = -2147483646
	bx = cK
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	l = Fn3687(m, W, bx, bw)
	a = m.M
	Fn3674(m, a6)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto ay
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if l != 0 {
		goto bR
	}
	fG = 0
	fH = 980
	goto at
bQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS + 1
bS:
	eT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eT + 1
bT:
	cT = 3
	cU = b + 80
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eU {
		W = a4
		a6 = a5
		bw = cT
		bx = cU
		goto Q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		W = a4
		a6 = a5
		bw = cT
		bx = cU
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	W = a4
	a6 = a5
	bw = cT
	bx = cU
	goto Q
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[401])))
	eZ = b + 84
	i = Fn3687(m, ib, eZ, -2147483647)
	a = m.M
	if i == 0 {
		fG = eY
		fH = 981
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[402])))
	k = Fn3687(m, id, eZ, -2147483647)
	a = m.M
	if k == 0 {
		bI = e0
		bJ = 982
		bK = i
		goto l
	}
	aQ = Fn3828(m, n, f)
	a = m.M
	if aQ == 0 {
		goto au
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[403])))
	p = m.Env.PyObject_Format(m, aQ, ig)
	a = m.M
	if p == 0 {
		e1 = 0
		bN = e
		bO = e1
		bP = aQ
		bQ = n
		bR = e1
		bS = 984
		bT = c
		bU = d
		bV = f
		bW = j
		bX = l
		bY = i
		bZ = k
		goto Z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto az
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
az:
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ih = m.G11
	if cV != ih {
		goto bU
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		q = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = e4 + 1
	q = G
	goto K
bU:
	ii = m.G25
	if cV != ii {
		goto bV
	}
	ij = m.G25
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+44))
	il = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	by = il
aA:
	if by != 0 {
		q = by
		goto K
	}
	cW = 0
	Z = e
	J = p
	aa = cW
	ab = n
	ac = cW
	ad = cW
	ae = 984
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bV:
	im = m.G22
	if cV == im {
		in = m.G22
		io = *(*int32)(unsafe.Add(a, uint32(in)+44))
		ip = m.T0[io].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		by = ip
		goto aA
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[404])))
	is = m.Env.PyObject_Format(m, G, ir)
	a = m.M
	by = is
	goto aA
bC:
	iw = m.Env.PyObject_GetAttr(m, aN, e5)
	a = m.M
	o = iw
	goto bD
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ix = m.G11
	if cZ != ix {
		goto bW
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if e7 <= 1073741823 {
		goto bX
	}
	t = o
R:
	iK = m.G1
	bB = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if bB != 0 {
		goto bY
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = t
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
aB:
	if 1073741823 < c0 {
		t = bA
		goto R
	}
	e9 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	if e9 != 0 {
		t = bA
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	t = bA
	goto R
bW:
	iy = m.G25
	if cZ != iy {
		goto bZ
	}
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bz = iB
aC:
	if bz != 0 {
		goto b0
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = 0
	ad = o
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bX:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	bA = o
	c0 = e8
	goto aB
bZ:
	iC = m.G22
	if cZ == iC {
		iD = m.G22
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bz = iF
		goto aC
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[404])))
	iI = m.Env.PyObject_Format(m, o, iH)
	a = m.M
	bz = iI
	goto aC
b0:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = bz
	c0 = iJ
	goto aB
bY:
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[404])))
	iM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	iN = m.G11
	if iM == iN {
		O = bB
		goto aD
	}
	fa = Fn3809(m, bB, iL)
	a = m.M
	if fa != 0 {
		O = fa
		goto aD
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = t
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
aD:
	fb = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	fc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	fe = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(O)+16))
	a8 = Fn3810(m, b+80, 6, iQ+iR+iS+iT+13, fd<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fd)>>(uint(bE)%32))&bF|(fc<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fc)>>(uint(bE)%32))&bF)|(fe<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fe)>>(uint(bE)%32))&bF)|(ff<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(ff)>>(uint(bE)%32))&bF))
	a = m.M
	if a8 == 0 {
		Z = e
		J = p
		aa = q
		ab = n
		ac = t
		ad = O
		ae = a7
		af = c
		ag = d
		ah = f
		ai = j
		aj = l
		ak = i
		al = k
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	bG = Fn3687(m, iV, b+76, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aI:
	if bG == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fq {
		goto aJ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fr
	if fr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aJ:
	F = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if F == 0 {
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fs + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	ft = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ft {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ft + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fu + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[408])))
	a9 = m.Env.PyUnicode_Format(m, iX, F)
	a = m.M
	if a9 != 0 {
		goto b5
	}
	fw = 0
	gu = i
	gv = fw
	gw = l
	gx = fw
	bM = F
	gy = j
	gz = n
	gA = 985
	gB = c
	gC = d
	gD = f
	gE = k
	gF = e
	goto ad
aK:
	bI = k
	bJ = 985
	bK = i
	goto l
b5:
	fx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fx {
		goto aL
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fy
	if fy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	bH = Fn3687(m, iZ, b+76, -2147483647)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto aM
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aM:
	if bH == 0 {
		goto aK
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fB {
		goto aN
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fC
	if fC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aN:
	fD = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if !(fE <= 1073741823) {
		ao = e
		ap = k
		aq = b
		ar = fD
		as = n
		at = c
		au = g
		av = d
		aw = f
		ax = j
		ay = l
		az = i
		goto i
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = fE + 1
	ao = e
	ap = k
	aq = b
	ar = fF
	as = n
	at = c
	au = g
	av = d
	aw = f
	ax = j
	ay = l
	az = i
	goto i
aO:
	fT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fT {
		goto aP
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fU
	if fU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 <= c1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c1 + 1
	ja = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ja+c1<<2))) = Y
	bL = 0
S:
	if bL == 0 {
		T = fJ
		w = X
		goto bq
	}
	goto bB
aQ:
	ba = fS
	bb = X
	bc = 0
	goto ar
bu:
	fN = m.Env.PySequence_Tuple(m, Q)
	a = m.M
	if fN != 0 {
		u = fN
		goto aq
	}
	fS = 0
	goto aQ
bv:
	fR = m.Env.PyObject_Call(m, aN, u, int32(0))
	a = m.M
	if fR != 0 {
		Y = fR
		goto aO
	}
	fS = u
	goto aQ
bw:
	fP = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, aN, u, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fP != 0 {
		Y = fP
		goto aO
	}
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto b7
	}
	i6 = m.G1
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+42561)
	a = m.M
b7:
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if fQ <= 1073741823 {
		goto bA
	}
	v = e
	x = u
	y = h
	z = 0
	A = I
	B = c
	C = d
	D = f
	goto a
b6:
	c2 = m.Env.PyList_Append(m, e, Y)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		bL = c2
		goto S
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		bL = c2
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bL = c2
	goto S
}
func Fn4046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fH, b, b1, aA, b2, bc, b3, bd, b4, be, b5, fI, fJ, bf, b6 int32
	var bg, b7, bh, b8, aB, fK, fL, fM, fN, fO, b9, ca, bi, bj, fP, bk int32
	var bl, O, P, fQ, fR, fS, fT, cb, ad, n, cc, ae, fU, bm, I, fV int32
	var cd, bn, ce, bo, cf, fW, i, J, j, cg, ch, fX, bp, fY, af, ci int32
	var cj, fZ, f0, f1, ck, y, f2, cl, f3, cm, f4, f5, p, cn, co, f6 int32
	var f7, aC, aD, cp, cq, cr, cs, Q, ag, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, aE, bq, cH, ah, aF, cI, cJ, q int32
	var cK, aG, cL, cM, cN, cO, cP, aH, cQ, cR, B, cS, f8, aI, K, C int32
	var f9, cT, ga, gb, gc, gd, ge, br, cU, bs, cV, gf, cW, bt, cX, gg int32
	var gh, bu, bv, cY, gi, cZ, gj, gk, z, ai, gl, c0, gm, c1, gn, gp int32
	var aj, c2, c3, c4, gq, gr, bw, D, gs, gt, ak, R, S, c5, al, am int32
	var an, ao, c6, aJ, c7, c8, c9, da, db, dc, dd, bx, de, df, by, dg int32
	var dh, bz, di, dj, dk, aK, dl, dm, dn, do, dp, dq, dr, ds, T, gu int32
	var dt, gv, du, gw, gx, L, dv, dw, dx, dy, dz, dA, dB, gy, dC, gz int32
	var dD, gA, gB, f, U, aL, dE, gC, gD, dF, bA, gE, dG, dH, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, dI, dJ, gN, c, dK, dL, gO, gP, gQ, dM int32
	var bB, bC, dN, dO, dP, dQ, gR, gS, gT, gU, gV, gW, dR, bD, dS, gX int32
	var V, gY, bE, dT, dU, aM, bF, dV, dW, bG, dX, dY, bH, ap, bI, dZ int32
	var d0, d1, aN, d2, gZ, bJ, bK, r, d3, aq, d4, g0, d5, g1, d6, g2 int32
	var g3, g, aO, d7, g4, g5, d8, bL, g6, d9, ea, g7, g8, g9, ha, hb int32
	var hc, hd, he, eb, ec, hf, o, ed, ee, s, ef, eg, aP, W, eh, ei int32
	var ej, ek, bM, bN, el, em, en, aQ, hg, bO, h, eo, ar, ep, eq, bP int32
	var hh, er, as, hi, X, es, et, A, aR, hj, eu, hk, ev, hl, hm, hn int32
	var ho, hp, hq, ew, hr, N, Y, ex, ey, Z, ez, eA, eB, d, hs, ht int32
	var hu, eC, eD, hv, eE, eF, hw, hx, hy, eG, hz, eH, eI, hA, hB, hC int32
	var hD, k, eJ, eK, eL, bQ, hE, eM, at, hF, aa, eN, eO, eP, eQ, bR int32
	var eR, eS, eT, eU, eV, eW, bS, bT, ab, eX, hG, hH, hI, hJ, hK, eY int32
	var eZ, t, u, e0, ac, e1, v, w, bU, aS, aT, aU, aV, aW, aX, au int32
	var bV, bW, av, aY, aw, e2, aZ, e3, e4, a0, e5, e6, e7, e8, a1, e9 int32
	var fa, fb, fc, fd, fe, ff, hL, a2, a3, a4, bX, bY, fg, E, F, G int32
	var H, fh, fi, fj, fk, fl, fm, fn, x, l, a5, fo, fp, a6, fq, fr int32
	var a7, fs, ft, ax, a8, hM, hN, hO, a9, fu, fv, ba, fw, fx, bb, fy int32
	var fz, fA, ay, az int32
	var hP, hQ, hR, hS, fB, fC, hT, hU, fD, bZ, fE, hV, hW, fF, fG int64
	var hX, hY float64
	_, _, _, _ = fM, hq, hK, hO
	b0 = 0
	fH = m.G0
	b = fH - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hQ
	if l3 == b0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto k
	}
	if aA == 0 {
		goto U
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aI
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 61931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21592
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aB+102398, b+32)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ba == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	fA = m.G1
	Fn3936(m, fA+61918, 206, fA+2554)
	a = m.M
	ay = 0
	az = b
m:
	m.G0 = az + 144
	return ay
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fu {
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fv
	if fv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8 + 61931
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8 + 21592
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a8+102398, b+64)
	a = m.M
	goto k
aL:
	ax = P + 2
	goto h
aM:
	ax = P + 3
	goto h
aN:
	ax = l2 + bj
	goto h
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bm = fU
aO:
	I = *(*int32)(unsafe.Add(a, uint32(bm)))
	if I == 0 {
		goto aP
	}
	fV = m.G5
	if I != fV {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cd != 0 {
		bm = cd
		goto aO
	}
	bn = 0
	i = bn
	J = bn
	j = bn
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[411])))
	bp = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[412])))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bp, fY)
	a = m.M
	if af == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		y = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ci + 1
	y = af
X:
	f2 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[413])))
	f3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cm == 0 {
		goto aT
	}
	f4 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, y, cl)
	a = m.M
	p = f4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	if p == 0 {
		q = y
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = m.G28
	if f6 == f7 {
		goto aV
	}
	Q = 0
	ag = p
	ct = b + 100
	cu = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	e = Fn3935(m, ag, ct, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	if Q == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if e == cz {
		goto aX
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	if j == cA {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aE = 213
	bq = 0
	cH = m.Env.PyObject_Size(m, e)
	a = m.M
	if cH != -1 {
		goto aY
	}
	v = bq
	w = aE
b:
	bU = 0
	aS = v
	aT = bU
	aU = bU
	aV = e
	aW = bU
	aX = w
x:
	au = aS
	bV = 0
	bW = aT
	av = aU
	aY = aV
	aw = aW
	e2 = aX
aZ:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fb {
		goto C
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fc
	if fc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ff = m.G1
	Fn3936(m, ff+61918, e2, ff+2554)
	a = m.M
	if aY != 0 {
		goto a0
	}
	E = 0
	F = bV
	G = bW
	H = b
o:
	if G == 0 {
		goto E
	}
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if F == 0 {
		x = E
		l = H
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		x = E
		l = H
		goto e
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		x = E
		l = H
		goto e
	}
	fl = E
	fm = F
	fn = H
a1:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	x = fl
	l = fn
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+120))
	if a5 == 0 {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+124))
	if a6 == 0 {
		goto G
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fq {
		goto G
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr
	if fr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if a7 == 0 {
		ay = x
		az = l
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		ay = x
		az = l
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		ay = x
		az = l
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = x
	az = l
	goto m
aa:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bl = l2
		goto a2
	}
	bi = b + 120 + l2<<2
	bj = 0
a3:
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fP == 0 {
		goto aN
	}
	bk = bj + 1
	if ca^bk != 3 {
		bi = bi + 4
		bj = bk
		goto a3
	}
	bl = l2 + bk
a2:
	if uint32(l2) < 3 {
		goto n
	}
	O = b + 120 + bl<<2
	P = bl
a4:
	fQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if fQ == 0 {
		ax = P
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fR != 0 {
		goto a5
	}
	ax = P + 1
	goto h
aI:
	fN = m.G1
	fO = Fn3991(m, l3, b2, b+96, b+120, l2, aA, fN+61931)
	a = m.M
	if fO < 0 {
		goto k
	}
	goto aa
U:
	if l2 != 3 {
		goto aK
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b6 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b6 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	goto n
V:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	fI = m.G1
	fJ = Fn3991(m, l3, b2, b+96, b+120, l2, aA, fI+61931)
	a = m.M
	if fJ < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto aa
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b4 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	goto V
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	goto W
a5:
	fS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fS == 0 {
		goto aL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fT == 0 {
		goto aM
	}
	cb = P + 4
	if cb != 3 {
		O = O + 16
		P = cb
		goto a4
	}
	goto n
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ce + 1
bc:
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
bd:
	fW = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	i = fW
	J = I
	j = bo
	goto aR
ab:
	if 1073741823 < bY {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	fg = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fg
	if fg != 0 {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	E = a2
	F = a3
	G = a4
	H = b
	goto o
H:
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
aY:
	T = m.Env.PyLong_FromSsize_t(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	if T == 0 {
		v = bq
		w = aE
		goto b
	}
	gu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[414])))
	gv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if du == 0 {
		goto be
	}
	gw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	L = gw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L == 0 {
		v = bq
		w = aE
		goto b
	}
	dv = 0
	dw = Fn4031(m, T, L)
	a = m.M
	if dw < dv {
		v = dv
		w = aE
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto ac
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto ad
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if dw != 0 {
		goto bg
	}
	bS = 0
	bT = dz
	ab = e
bh:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eX <= 1073741823 {
		goto bi
	}
	E = ab
	F = bS
	G = bT
	H = b
	goto o
c:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cN
	if q == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH == 0 {
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cQ {
		goto K
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR
	if cR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	f8 = m.G17
	aI = 208
	if cS == B {
		R = B
		S = aI
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f8)))
	if K == C {
		goto L
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+84))
	if cT&67108864 == 0 {
		goto bj
	}
	ga = Fn4025(m, K, C)
	a = m.M
	bu = ga
ae:
	if bu == 0 {
		R = B
		S = aI
		goto f
	}
L:
	bv = m.G1
	Fn3936(m, bv+61918, 208, bv+2554)
	a = m.M
	Fn4000(m, ae, b+140, b+132, b+136)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[415])))
	gi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cZ == 0 {
		goto bk
	}
	gj = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, ad, cY)
	a = m.M
	z = gj
bl:
	ai = 212
	if z == 0 {
		R = B
		S = ai
		goto f
	}
	gl = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[416])))
	gm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c1 == 0 {
		goto bm
	}
	gn = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, z, c0)
	a = m.M
	aj = gn
bn:
	if aj != 0 {
		goto bo
	}
	al = z
	am = 0
	an = B
	ao = ai
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aJ == 0 {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	db = 0
	if i != 0 {
		goto bp
	}
	goto H
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fZ = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, cj, f0)
	a = m.M
	if f1 != 0 {
		goto bq
	}
	q = 0
	goto c
af:
	ck = Fn3943(m, bp)
	a = m.M
	if ck != 0 {
		y = ck
		goto X
	}
	q = 0
	goto c
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aT:
	f5 = m.Env.PyObject_GetAttr(m, y, cl)
	a = m.M
	p = f5
	goto aU
aV:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cp {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cp + 1
br:
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	Q = aC
	ag = aD
	ct = b + 96
	cu = 2
	goto aW
aX:
	ah = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aF == ah {
		q = ah
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cI {
		q = ah
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cJ
	if cJ != 0 {
		q = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = ah
	goto c
bp:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < di {
		goto ak
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dj
	if dj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = J
	if aK == 0 {
		goto P
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto Q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if i == 0 {
		x = ak
		l = b
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		x = ak
		l = b
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		fl = ak
		fm = i
		fn = b
		goto a1
	}
	x = ak
	l = b
	goto e
f:
	c5 = 0
	al = c5
	am = c5
	an = R
	ao = S
	goto M
bj:
	gb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+84))
	if -1 < gc {
		goto p
	}
	if -1 < cT {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if gd&1073741824 == 0 {
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if ge&64 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if br == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cU < 1 {
		R = B
		S = aI
		goto f
	}
	bs = br + 16
	cV = cU
bv:
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gf == C {
		goto L
	}
	cW = cV + -1
	if cW == 0 {
		R = B
		S = aI
		goto f
	}
	bs = bs + 4
	cV = cW
	goto bv
p:
	gh = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	bu = gh
	goto ae
bu:
	bt = K
bw:
	if bt == 0 {
		goto bx
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if cX != C {
		bt = cX
		goto bw
	}
	goto L
bx:
	gg = m.G20
	bu = base.B2i32(C == gg)
	goto ae
bk:
	gk = m.Env.PyObject_GetAttr(m, ad, cY)
	a = m.M
	z = gk
	goto bl
bm:
	gp = m.Env.PyObject_GetAttr(m, z, c0)
	a = m.M
	aj = gp
	goto bn
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[417])))
	bw = Fn3935(m, gr, b+100, -2147483647)
	a = m.M
	if bw == 0 {
		al = c4
		am = aj
		an = 0
		ao = ai
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		al = bw
		am = aj
		an = 0
		ao = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aj
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[418])))
	ak = m.Env.PyUnicode_Format(m, gt, D)
	a = m.M
	if ak != 0 {
		goto bt
	}
	R = D
	S = ai
	goto f
be:
	gx = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	L = gx
	goto bf
g:
	e1 = 0
	aS = ac
	aT = r
	aU = e1
	aV = e
	aW = e1
	aX = 215
	goto x
a:
	e0 = 0
	au = t
	bV = h
	bW = r
	av = e0
	aY = e
	aw = e0
	e2 = u
	goto aZ
bi:
	eZ = eX + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eZ
	a2 = ab
	a3 = bS
	a4 = bT
	bX = ab
	bY = eZ
	goto ab
am:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eY
	t = eY
	u = A
	goto a
an:
	hG = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hG
	hH = m.G1
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+60018, b+16)
	a = m.M
	goto am
bg:
	gy = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[414])))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dD == 0 {
		goto by
	}
	gA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, n, dC)
	a = m.M
	f = gA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	U = 214
	aL = 0
	if f == aL {
		v = aL
		w = U
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G25
	gD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[419])))
	if dE != gC {
		goto bA
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bA&1 == 0 {
		goto bB
	}
	gE = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = gE
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if c == 0 {
		v = aL
		w = U
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G25
	gQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[420])))
	if gO != gP {
		goto bC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB&1 == 0 {
		goto bD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		dO = bC
		goto bE
	}
	dN = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	dO = dN
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bE = dO
	dT = c
bF:
	if 1073741823 < bE {
		goto ap
	}
	dU = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	bF = m.Env.PyLong_FromLong(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	if bF == aM {
		v = aM
		w = U
		goto b
	}
	dV = 0
	dW = Fn4043(m, dT, bF)
	a = m.M
	if dW < dV {
		v = dV
		w = U
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if dW == bH {
		goto bG
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		d0 = bI
		goto bH
	}
	dZ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dZ
	d0 = dZ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	bJ = d0
	bK = ap
	r = ap
bI:
	if 1073741823 < bJ {
		goto ar
	}
	d3 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	g0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[414])))
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d6 == d4 {
		goto bJ
	}
	g2 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, n, d5)
	a = m.M
	g = g2
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	aO = 0
	if g == aO {
		ac = aO
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g4 = m.G25
	g5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[419])))
	if d7 != g4 {
		goto bL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL&1 == 0 {
		goto bM
	}
	g6 = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	o = g6
j:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	if o == 0 {
		ac = aO
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	s = Fn4021(m, o, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s == 0 {
		ac = aO
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	W = m.Env.PyLong_FromLong(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	if W == aP {
		ac = aP
		goto g
	}
	eh = 0
	ei = Fn4043(m, s, W)
	a = m.M
	if ei < eh {
		ac = eh
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	if ei == bM {
		goto bN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		em = bN
		goto bO
	}
	el = bN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	em = el
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	bO = em
	h = s
bP:
	if 1073741823 < bO {
		goto av
	}
	eo = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	if ar == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if bP == ep {
		goto aw
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if hh == 0 {
		goto aw
	}
	er = m.G5
	as = m.Env.PySlice_New(m, er, r, er)
	a = m.M
	if as == 0 {
		goto ax
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	X = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	A = 216
	aR = 0
	if X == aR {
		t = aR
		u = A
		goto a
	}
	hj = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[421])))
	hk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if ev == 0 {
		goto bQ
	}
	hl = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, n, eu)
	a = m.M
	N = hl
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	if N == 0 {
		t = aR
		u = A
		goto a
	}
	Y = Fn4032(m, X, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	if Y == 0 {
		t = aR
		u = A
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eB = m.Env.PyObject_Size(m, e)
	a = m.M
	if eB == -1 {
		t = Z
		u = A
		goto a
	}
	d = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	if d == 0 {
		t = Z
		u = A
		goto a
	}
	hs = m.G5
	if d == hs {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hu = m.G25
	if ht != hu {
		goto T
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(eC) {
		goto bT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eD) {
		goto aB
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eE = hv * (1 - eD&3)
	if eE != 0 {
		goto bU
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k == 0 {
		t = Z
		u = A
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	if bQ == 0 {
		goto an
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if hE == 0 {
		goto an
	}
	eM = m.G5
	at = m.Env.PySlice_New(m, k, eM, eM)
	a = m.M
	if at == 0 {
		goto am
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aa = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto aD
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	if aa == 0 {
		t = Z
		u = A
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	bR = Fn4032(m, Y, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	if bR == 0 {
		t = Z
		u = A
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto aF
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eS
	if eS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bS = h
	bT = r
	ab = bR
	goto bh
by:
	gB = m.Env.PyObject_GetAttr(m, n, dC)
	a = m.M
	f = gB
	goto bz
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dG != 0 {
		goto bW
	}
	dJ = dI
bX:
	gN = m.Env.PyLong_FromLong(m, dJ+-3)
	a = m.M
	c = gN
	goto i
bA:
	gK = m.G22
	if dE != gK {
		goto bY
	}
	hX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gL = m.Env.PyFloat_FromDouble(m, base.F64_add(hX, float64(-3)))
	a = m.M
	c = gL
	goto i
bB:
	dG = bA & 2
	dH = int32(uint32(bA) >> 3)
	if dH == 1 {
		goto bV
	}
	if dH != 2 {
		goto bZ
	}
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fB = hR<<30 | hS
	if dG != 0 {
		goto b0
	}
	fC = fB
b1:
	gF = m.Env.PyLong_FromLongLong(m, fC+-3)
	a = m.M
	c = gF
	goto i
bZ:
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+48))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	gJ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, f, dF)
	a = m.M
	c = gJ
	goto i
b0:
	fC = 0 - fB
	goto b1
bY:
	gM = m.Env.PyNumber_Subtract(m, f, dF)
	a = m.M
	c = gM
	goto i
bW:
	dJ = 0 - dI
	goto bX
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		v = aL
		w = U
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = gY
	dT = V
	goto bF
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dP != 0 {
		goto b3
	}
	bD = dR
b4:
	dS = base.I32_div_s(bD, int32(2))
	gX = m.Env.PyLong_FromLong(m, dS-base.B2i32(bD < dS<<1))
	a = m.M
	V = gX
	goto q
bC:
	gW = m.Env.PyNumber_FloorDivide(m, c, dM)
	a = m.M
	V = gW
	goto q
bD:
	dP = bB & 2
	dQ = int32(uint32(bB) >> 3)
	if dQ == 1 {
		goto b2
	}
	if dQ != 2 {
		goto b5
	}
	hT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fD = hT<<30 | hU
	if dP != 0 {
		goto b6
	}
	bZ = fD
b7:
	fE = base.I64_div_s(bZ, int64(2))
	gR = m.Env.PyLong_FromLongLong(m, fE-base.I64_extend_i32_u(base.B2i32(bZ < fE<<1)))
	a = m.M
	V = gR
	goto q
b5:
	gS = m.G25
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+116))
	gV = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = gV
	goto q
b6:
	bZ = 0 - fD
	goto b7
b3:
	bD = 0 - dR
	goto b4
bG:
	d1 = 0
	aN = m.Env.PyLong_FromLong(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	if aN == d1 {
		v = bH
		w = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	bJ = gZ
	bK = d2
	r = aN
	goto bI
bJ:
	g3 = m.Env.PyObject_GetAttr(m, n, d5)
	a = m.M
	g = g3
	goto bK
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d9 != 0 {
		goto b9
	}
	ec = eb
ca:
	hf = m.Env.PyLong_FromLong(m, ec+-3)
	a = m.M
	o = hf
	goto j
bL:
	hc = m.G22
	if d7 != hc {
		goto cb
	}
	hY = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hd = m.Env.PyFloat_FromDouble(m, base.F64_add(hY, float64(-3)))
	a = m.M
	o = hd
	goto j
bM:
	d9 = bL & 2
	ea = int32(uint32(bL) >> 3)
	if ea == 1 {
		goto b8
	}
	if ea != 2 {
		goto cc
	}
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fF = hV<<30 | hW
	if d9 != 0 {
		goto cd
	}
	fG = fF
ce:
	g7 = m.Env.PyLong_FromLongLong(m, fG+-3)
	a = m.M
	o = g7
	goto j
cc:
	g8 = m.G25
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	hb = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, g, d8)
	a = m.M
	o = hb
	goto j
cd:
	fG = 0 - fF
	goto ce
cb:
	he = m.Env.PyNumber_Subtract(m, g, d8)
	a = m.M
	o = he
	goto j
b9:
	ec = 0 - eb
	goto ca
bN:
	en = 0
	aQ = m.Env.PyLong_FromLong(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	if aQ == en {
		ac = bM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = hg
	h = aQ
	goto bP
bQ:
	hr = m.Env.PyObject_GetAttr(m, n, eu)
	a = m.M
	N = hr
	goto bR
ax:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	t = ew
	u = 216
	goto a
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = m.G1
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+60018, b)
	a = m.M
	goto ax
bS:
	hC = m.G5
	hD = m.Env.PyNumber_Subtract(m, hC, h)
	a = m.M
	k = hD
	goto d
T:
	hB = Fn4024(m, d, h)
	a = m.M
	k = hB
	goto d
aB:
	hz = m.G25
	eH = *(*int32)(unsafe.Add(a, uint32(hz)+48))
	if eH == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto T
	}
	hA = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	k = hA
	goto d
bT:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hy&1 == 0 {
		goto aB
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	k = d
	goto d
bU:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hx = m.Env.PyLong_FromSsize_t(m, hw*(1-eC&3)-eE)
	a = m.M
	k = hx
	goto d
a0:
	hL = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = 0
	a3 = bV
	a4 = bW
	bX = aY
	bY = hL
	goto ab
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, bh, g7, cj, ck, dt, cl, du, cm, dv, cn, dw, co, dx, cp int32
	var dy, g8, g9, dz, ha, bi, dA, bj, dB, hb, bk, dC, bl, dD, hc, bm int32
	var dE, bn, dF, hd, bo, dG, bp, he, cq, hf, v, bq, dH, dI, br, dJ int32
	var dK, dL, bs, dM, dN, dO, dP, bt, dQ, cr, cs, ct, cu, cv, dR, cw int32
	var dS, hg, bu, dT, cx, hh, bv, dU, cy, hi, bw, dV, cz, hj, bx, dW int32
	var aN, hk, dX, dY, hl, hm, hn, aO, aP, aQ, t, ho, hp, dZ, d0, r int32
	var d1, d2, hq, cA, hr, aR, d3, d4, hs, ht, hu, d5, z, hv, d6, hw int32
	var d7, hx, hy, A, B, d8, d9, hz, hA, cB, cC, ea, eb, ec, ed, aS int32
	var U, ee, ef, u, eg, eh, ei, ej, ek, hB, hC, el, em, en, by, aT int32
	var hD, eo, bz, ep, eq, er, es, et, aU, hE, cD, bA, bB, bC, eu, bD int32
	var d, aV, ev, aW, w, s, C, i, j, k, l, hF, hG, ew, hH, cE int32
	var ex, cF, ey, ez, cG, cH, eA, eB, hI, hJ, hK, cI, eC, eD, eE, eF int32
	var c, bE, eG, eH, eI, hL, hM, eJ, eK, bF, eL, hN, cJ, bG, eM, hO int32
	var cK, bH, eN, hP, cL, bI, eO, hQ, eP, bJ, eQ, eR, aX, hR, hS, hT int32
	var hU, cM, eS, eT, eU, hV, hW, hX, bK, eV, bL, eW, bM, eX, bN, eY int32
	var bO, eZ, h, hY, hZ, V, F, bP, h0, cN, D, e0, h1, G, h2, W int32
	var h3, aY, h4, h5, e1, e2, e, f, g, n, o, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, h6, cO, h7, aZ, fe, ff, h8, h9, ia, fg int32
	var x, fh, ib, cP, ic, a0, fi, fj, id, ie, ig, fk, X, ih, ii, cQ int32
	var cR, fl, fm, fn, fo, a1, Y, fp, fq, Z, fr, fs, ft, fu, fv, fw int32
	var cS, fx, fy, ij, cT, ik, a2, fz, fA, il, im, in, fB, y, fC, io int32
	var cU, ip, a3, fD, fE, iq, ir, is, fF, aa, it, iu, cV, cW, fG, fH int32
	var fI, fJ, a4, ab, fK, fL, cX, fM, fN, fO, fP, fQ, fR, fS, p, fT int32
	var fU, fV, fW, fX, bQ, fY, iv, iw, fZ, f0, f1, cY, cZ, a5, a6, a7 int32
	var a8, ac, ad, a9, ba, ae, f2, f3, ix, iy, iz, iA, iB, f4, bb, c0 int32
	var c1, c2, c3, c4, bc, c5, c6, c7, c8, c9, da, db, dc, f5, f6, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bd, f7, f8, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, f9, ga, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, dp, dq, gb, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, gc, gd, H, bR, bS, bT, bU, bV, bW, bX, I int32
	var J, ge, gf, gg, gh, gi, gj, be, gk, gl, gm, gn, gp, gq, gr, gs int32
	var iC, bY, bZ, b0, dr, b1, b2, b3, b4, b5, gt, K, L, N, O, P int32
	var Q, R, S, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, E, q, T int32
	var gE, gF, b6, gG, gH, b7, gI, gJ, b8, gK, gL, b9, gM, gN, ca, gO int32
	var gP, cb, gQ, gR, gS, cc, iD, iE, iF, cd, gT, gU, ce, gV, gW, cf int32
	var gX, gY, cg, gZ, g0, ch, g1, g2, ci, g3, g4, g5, bf, bg int32
	var ds, iG, iH, iI int64
	_, _, _, _, _, _ = hk, hn, hU, hX, iB, iF
	g6 = m.G0
	b = g6 - 176
	m.G0 = b
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	bh = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g7
	iG = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	if l3 == 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto j
	}
	if cj == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 35934
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 21592
	hk = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	dX = aN + 4913
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	if l2 < 2 {
		goto aN
	}
	dY = 6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aN+102398, b)
	a = m.M
d:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gV {
		goto k
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gW
	if gW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
k:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cf == 0 {
		goto l
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gX {
		goto l
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gY
	if gY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cg == 0 {
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gZ {
		goto m
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = g0
	if g0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
m:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ch == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
n:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g4
	if g4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
o:
	g5 = m.G1
	Fn4841(m, g5+35927, 981, g5+890)
	a = m.M
	bf = 0
	bg = b
e:
	m.G0 = bg + 176
	return bf
j:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd == 0 {
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gT {
		goto d
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gU
	if gU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc + 35934
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc + 21592
	iD = m.G15
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, cc+102398, b+80)
	a = m.M
	goto j
b:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ + 1
aP:
	d0 = 0
	r = m.Env.PyList_New(m, d0)
	a = m.M
	if r != 0 {
		goto aQ
	}
	d1 = m.G1
	Fn4841(m, d1+35927, 997, d1+890)
	a = m.M
	E = d0
	q = b
	T = t
f:
	gE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if b6 == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+116))
	if b7 == 0 {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gI {
		goto q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gJ
	if gJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+120))
	if b8 == 0 {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+124))
	if b9 == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if ca == 0 {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gO {
		goto t
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gP
	if gP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if cb == 0 {
		bf = E
		bg = q
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gQ {
		bf = E
		bg = q
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gR
	if gR != 0 {
		bf = E
		bg = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bf = E
	bg = q
	goto e
T:
	v = 0
	switch l2 + -2 {
	case 0:
		cr = v
		cs = v
		ct = v
		cu = v
		goto ac
	case 1:
		dN = v
		dO = v
		dP = v
		goto ad
	case 2:
		dK = v
		dL = v
		goto ae
	case 3:
		dI = v
		goto af
	case 4:
		goto aR
	default:
		goto aK
	}
U:
	g8 = m.G1
	g9 = Fn4920(m, l3, l1+l2<<2, b+144, b+112, l2, cj, g8+35934)
	a = m.M
	if g9 < 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dz != 0 {
		bj = dz
		goto aS
	}
	ha = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[426])))
	dA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = bi
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dB != 0 {
		bl = dB
		goto aU
	}
	hb = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[426])))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	bl = bk
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != 0 {
		bn = dD
		goto aW
	}
	hc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[426])))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = bm
aW:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dF != 0 {
		bp = dF
		goto aY
	}
	hd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[426])))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = bo
aY:
	if 1 < uint32(l2) {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if he == 0 {
		gS = l2
		goto aa
	}
	cq = l2 + 1
	if cq == 2 {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+112+cq<<2)))
	if hf == 0 {
		gS = cq
		goto aa
	}
	aO = bl
	aP = bj
	aQ = bp
	t = bn
	goto b
V:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dy {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dy + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto U
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto V
X:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto W
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto X
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < du {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = du + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	goto Y
aJ:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dt + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	goto Z
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dR + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cs != 0 {
		cx = cs
		goto a8
	}
	hg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[426])))
	dT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	cx = bu
a8:
	if cr != 0 {
		cy = cr
		goto ba
	}
	hh = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[426])))
	dU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dU + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	cy = bv
ba:
	if cu != 0 {
		cz = cu
		goto bc
	}
	hi = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[426])))
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	cz = bw
bc:
	if ct != 0 {
		aO = cy
		aP = cx
		aQ = ct
		t = cz
		goto b
	}
	hj = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[426])))
	dW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dW + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	aO = cy
	aP = cx
	aQ = bx
	t = cz
	goto b
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	cr = dO
	cs = bt
	ct = dN
	cu = dP
	goto ac
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dM + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	dN = dK
	dO = bs
	dP = dL
	goto ad
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	dK = dI
	dL = br
	goto ae
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dI = bq
	goto af
aL:
	dX = aN + 5666
	goto aM
aN:
	dY = 2
	goto aO
aQ:
	d2 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[427])))
	cA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[428])))
	hr = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hq, cA, hr)
	a = m.M
	if aR == 0 {
		goto bj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d3 {
		z = aR
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3 + 1
	z = aR
ag:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[429])))
	hw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bk
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, z, d6)
	a = m.M
	A = hx
bl:
	if A != 0 {
		goto bm
	}
	B = 0
	af = B
	ag = z
	ah = B
	ai = t
	aj = 998
	ak = B
	al = B
	am = B
	an = B
	ao = B
	ap = B
	aq = B
u:
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f9 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ga
	if ga != 0 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ar = af
	as = ah
	at = ai
	au = aj
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
	aA = ap
	aB = aq
g:
	if az == 0 {
		H = ar
		bR = as
		bS = at
		bT = au
		bU = av
		bV = aw
		bW = ax
		bX = ay
		I = aA
		J = aB
		goto v
	}
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
	aI = ax
	aJ = ay
	aK = az
	aL = aA
	aM = aB
w:
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	H = aC
	bR = aD
	bS = aE
	bT = aF
	bU = aG
	bV = aH
	bW = aI
	bX = aJ
	I = aL
	J = aM
v:
	if H == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	gk = bR
	gl = bS
	gm = bT
	gn = bU
	gp = bV
	gq = bW
	gr = bX
bn:
	gs = m.G1
	Fn4841(m, gs+35927, gm, gs+890)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = 0
	bZ = gk
	b0 = b
	dr = iC
	b1 = gl
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
bo:
	if 1073741823 < dr {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	gt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	K = bY
	L = bZ
	N = b0
	O = b1
	P = b2
	Q = b3
	R = b4
	S = b5
A:
	if L == 0 {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gw {
		goto C
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gx
	if gx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gy {
		goto D
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gz
	if gz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		goto E
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		E = K
		q = N
		T = O
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gC {
		E = K
		q = N
		T = O
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gD
	if gD != 0 {
		E = K
		q = N
		T = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = K
	q = N
	T = O
	goto f
F:
	be = 0
	gk = be
	gl = t
	gm = 998
	gn = be
	gp = be
	gq = be
	gr = be
	goto bn
bj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bp
	}
	hs = m.G17
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, d4, ht)
	a = m.M
	if hu == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	d5 = Fn4865(m, cA)
	a = m.M
	if d5 == 0 {
		goto F
	}
	z = d5
	goto ag
bk:
	hy = m.Env.PyObject_GetAttr(m, z, d6)
	a = m.M
	A = hy
	goto bl
G:
	gb = 0
	aC = dp
	aD = c
	aE = s
	aF = dq
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = gb
	aM = gb
	goto w
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hA = m.G28
	if hz == hA {
		goto bq
	}
	aS = A
	U = 0
	ee = b + 144 | 4
	ef = -2147483642
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	u = Fn4847(m, aS, ee, ef)
	a = m.M
	if U == 0 {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto ai
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ai:
	if u == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G12
	if ek == hB {
		goto bs
	}
	hC = m.G29
	if ek != hC {
		goto bt
	}
bs:
	el = *(*int32)(unsafe.Add(a, uint32(u)))
	if el <= 1073741823 {
		goto bu
	}
	bD = 0
	d = u
	aV = 0
I:
	ev = b + 148
	aW = 0
	w = aW
	s = t
	C = bD
	i = aW
	j = aW
	k = aW
	l = aW
J:
	if aV != 0 {
		goto bv
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = m.G12
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hF != hG {
		goto bw
	}
	if ew <= C {
		goto h
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(hH+C<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ex < 1073741824 {
		ez = ex
		cG = cE
		goto aj
	}
	cH = cE
ak:
	c = cH
	bE = C + 1
bx:
	if w == 0 {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G29
	if eI == hL {
		goto by
	}
	hM = m.G12
	if eI != hM {
		goto bz
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eJ != 5 {
		aX = eJ
		goto al
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eL {
		cJ = eK
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL + 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = hN
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		cK = cJ
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = hO
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		cL = cK
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
	hP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = hP
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eO {
		eP = cL
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eO + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = hQ
bD:
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eQ {
		e = bH
		f = bJ
		g = bI
		n = bF
		o = bG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ + 1
	e = bH
	f = bJ
	g = bI
	n = bF
	o = bG
a:
	if i == 0 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	if k == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	fd = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[427])))
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[430])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, h6, cO, h7)
	a = m.M
	if aZ == 0 {
		goto bE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fe {
		x = aZ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe + 1
	x = aZ
an:
	fh = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[427])))
	cP = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[431])))
	ic = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, ib, cP, ic)
	a = m.M
	if a0 == 0 {
		goto bF
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		X = a0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi + 1
	X = a0
ao:
	ih = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ii = m.G28
	if ih == ii {
		goto bG
	}
	a1 = x
	Y = 0
	fp = ev
	fq = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = Fn4847(m, a1, fp, fq)
	a = m.M
	if Y == 0 {
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fv {
		goto aq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw
	if fw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	cS = 0
	if Z != 0 {
		goto bI
	}
	fx = 0
	a5 = fx
	a6 = 1000
	a7 = cS
	a8 = fx
i:
	aC = a5
	aD = c
	aE = e
	aF = a6
	aG = n
	aH = o
	aI = g
	aJ = f
	aK = d
	aL = a7
	aM = a8
	goto w
bq:
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eb {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eb + 1
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	aS = cB
	U = cC
	ee = b + 144
	ef = 7
	goto br
as:
	if bd == 0 {
		goto Q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	if de == 0 {
		ar = dd
		as = df
		at = dg
		au = dh
		av = di
		aw = dj
		ax = dk
		ay = dl
		az = dm
		aA = dn
		aB = do
		goto g
	}
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	ak = di
	al = dj
	am = dk
	an = dl
	ao = dm
	ap = dn
	aq = do
	goto u
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto at
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	dd = c0
	de = c1
	df = c2
	dg = c4
	dh = c5
	di = c6
	dj = c7
	dk = c8
	dl = c9
	dm = da
	dn = db
	do = c3
	bd = dc
	goto as
au:
	if 1073741823 < cD {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	eu = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eu
	if eu != 0 {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bD = bA
	d = bB
	aV = bC
	goto I
bt:
	by = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if by != 0 {
		goto bL
	}
	aT = 0
	ep = aT
	eq = aT
	er = aT
	es = aT
	et = aT
bM:
	aU = 0
	c0 = aU
	c1 = aU
	c2 = 0
	c3 = aU
	c4 = t
	bc = u
	c5 = 998
	c6 = ep
	c7 = eq
	c8 = er
	c9 = es
	da = et
	db = aU
	dc = aU
	goto R
bu:
	em = el + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = em
	en = 0
	cD = em
	bA = en
	bB = u
	bC = en
	goto au
bN:
	hE = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = hE
	bA = -1
	bB = by
	bC = eo
	goto au
bL:
	hD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hD)+112))
	if eo != 0 {
		goto bN
	}
	bz = 0
	ep = bz
	eq = bz
	er = bz
	es = bz
	et = by
	goto bM
c:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	ix = Fn4944(m)
	a = m.M
	if ix != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	iy = m.G1
	iz = m.G35
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+44210, b+64)
	a = m.M
bO:
	f4 = 999
	bb = 0
	if F == bb {
		dd = ac
		de = ad
		df = c
		dg = s
		dh = f4
		di = i
		dj = j
		dk = k
		dl = l
		dm = d
		dn = bb
		do = bb
		bd = ae
		goto as
	}
	c0 = ac
	c1 = ad
	c2 = c
	c3 = bb
	c4 = s
	bc = F
	c5 = f4
	c6 = i
	c7 = j
	c8 = k
	c9 = l
	da = d
	db = bb
	dc = ae
	goto R
aw:
	cZ = 0
	a5 = cZ
	a6 = 1000
	a7 = cZ
	a8 = cZ
	goto i
ax:
	cY = 0
	af = cY
	ag = x
	ah = c
	ai = e
	aj = 1000
	ak = n
	al = o
	am = g
	an = f
	ao = d
	ap = cY
	aq = cY
	goto u
ay:
	a5 = 0
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
bP:
	a5 = y
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
h:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if eE <= 1073741823 {
		goto bQ
	}
	K = r
	L = w
	N = b
	O = s
	P = i
	Q = j
	R = k
	S = l
	goto A
bv:
	eA = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if eA != 0 {
		c = eA
		bE = C
		goto bx
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto h
	}
	hI = m.G30
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn4917(m, eB, hJ)
	a = m.M
	if hK != 0 {
		goto bR
	}
	cI = 0
	aC = cI
	aD = w
	aE = s
	aF = 998
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = cI
	aM = cI
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ez + 1
	cH = cG
	goto ak
bw:
	if ew <= C {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ey {
		cH = cF
		goto ak
	}
	ez = ey
	cG = cF
	goto aj
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bQ:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	bY = r
	bZ = w
	b0 = b
	dr = eF
	b1 = s
	b2 = i
	b3 = j
	b4 = k
	b5 = l
	goto bo
bS:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	F = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if F != 0 {
		goto bT
	}
	bP = 0
	ac = bP
	ad = bP
	a9 = hY + 21592
	ba = bP
	ae = bP
	goto c
aA:
	dp = 0
	dq = 999
	goto G
bz:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto bS
	}
	goto aA
bU:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eV + 1
bV:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eW {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eW + 1
bW:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX + 1
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
bY:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		e = bM
		f = bO
		g = bN
		n = bK
		o = bL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eZ + 1
	e = bM
	f = bO
	g = bN
	n = bK
	o = bL
	goto a
al:
	if aX < 6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	hR = m.G1
	hS = m.G35
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+102482, b+32)
	a = m.M
	goto aA
by:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 5 {
		goto bU
	}
	aX = eR
	goto al
bZ:
	cM = 0
	eS = 999
	if aX < cM {
		dp = cM
		dq = eS
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	eT = m.G1
	if aX == 1 {
		goto b0
	}
	eU = 21592
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	hV = m.G35
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, eT+44210, b+48)
	a = m.M
	dp = cM
	dq = eS
	goto G
b0:
	eU = 102944
	goto b1
bT:
	h0 = m.G1
	cN = 0
	D = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		e0 = 0
		ac = cN
		ad = e0
		a9 = h0 + 102944
		ba = 1
		ae = e0
		goto c
	}
	h1 = m.G1
	G = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if G == 0 {
		ac = cN
		ad = 0
		a9 = h1 + 21592
		ba = 2
		ae = D
		goto c
	}
	h2 = m.G1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		ac = cN
		ad = G
		a9 = h2 + 21592
		ba = 3
		ae = D
		goto c
	}
	h3 = m.G1
	aY = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aY == 0 {
		ac = W
		ad = G
		a9 = h3 + 21592
		ba = 4
		ae = D
		goto c
	}
	h4 = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	h5 = Fn4943(m, h4, 5)
	a = m.M
	if !(0 <= h5) {
		c0 = W
		c1 = G
		c2 = c
		c3 = aY
		c4 = s
		bc = F
		c5 = 999
		c6 = i
		c7 = j
		c8 = k
		c9 = l
		da = d
		db = h
		dc = D
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	if e2 != 0 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = G
	f = aY
	g = W
	n = F
	o = D
	goto a
bE:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto b2
	}
	h8 = m.G17
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, ff, h9)
	a = m.M
	if ia == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	fg = Fn4865(m, cO)
	a = m.M
	if fg == 0 {
		goto aw
	}
	x = fg
	goto an
bF:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b3
	}
	id = m.G17
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, fj, ie)
	a = m.M
	if ig == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fk = Fn4865(m, cP)
	a = m.M
	if fk == 0 {
		goto ax
	}
	X = fk
	goto ao
bG:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm + 1
b5:
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fn {
		goto aB
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fo
	if fo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	a1 = cQ
	Y = cR
	fp = b + 144
	fq = 3
	goto bH
bI:
	fy = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[427])))
	cT = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[430])))
	ik = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cT, ik)
	a = m.M
	if a2 == 0 {
		goto b6
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fz {
		y = a2
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fz + 1
	y = a2
aC:
	fC = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[427])))
	cU = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[432])))
	ip = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, io, cU, ip)
	a = m.M
	if a3 == 0 {
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fD {
		aa = a3
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD + 1
	aa = a3
aD:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G28
	if it == iu {
		goto b8
	}
	a4 = y
	ab = 0
	fK = ev
	fL = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	cX = Fn4847(m, a4, fK, fL)
	a = m.M
	if ab == 0 {
		goto S
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto S
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fO {
		goto aE
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fP
	if fP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto aF
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fR
	if fR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if cX != 0 {
		goto ca
	}
	fS = 0
	a5 = fS
	a6 = 1001
	a7 = fS
	a8 = Z
	goto i
b6:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cb
	}
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, fA, im)
	a = m.M
	if in == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fB = Fn4865(m, cT)
	a = m.M
	if fB == 0 {
		goto ay
	}
	y = fB
	goto aC
aG:
	goto bP
b7:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cc
	}
	iq = m.G17
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, fE, ir)
	a = m.M
	if is == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fF = Fn4865(m, cU)
	a = m.M
	if fF == 0 {
		goto aG
	}
	aa = fF
	goto aD
b8:
	cV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto aH
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	a4 = cV
	ab = cW
	fK = b + 144
	fL = 3
	goto b9
ca:
	p = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if p == 0 {
		fT = 0
		af = fT
		ag = cX
		ah = c
		ai = e
		aj = 1000
		ak = n
		al = o
		am = g
		an = f
		ao = d
		ap = fT
		aq = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = e
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = g
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fW + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = f
	fX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fX <= bQ {
		goto aI
	}
	if bQ <= fX>>1 {
		goto aI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fY {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fY + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bQ + 1
	iv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bQ<<2))) = p
cj:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f1
	if f1 != 0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = c
	s = e
	C = bE
	i = n
	j = o
	k = g
	l = f
	goto J
aI:
	iw = m.Env.PyList_Append(m, r, p)
	a = m.M
	if iw != -1 {
		goto cj
	}
	fZ = 0
	ar = p
	as = c
	at = e
	au = 1000
	av = n
	aw = o
	ax = g
	ay = f
	az = d
	aA = fZ
	aB = fZ
	goto g
}
func Fn9186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gb, e, cd, gc, bs, gd, aC, ce, cf, ge, gf, gg, cg, w, gh, ch int32
	var gi, ci, gj, gk, x, cj, ck, gl, cl, gm, cm, gn, gp, k, a5, cn int32
	var co, gq, cp, gr, cq, bt, gs, gt, bu, cr, gu, gv, gw, gx, cs, ct int32
	var c, cu, cv, gy, gz, gA, gB, cw, cx, cy, cz, cA, cB, bv, cC, gC int32
	var bw, gD, aD, cD, cE, gE, gF, gG, cF, y, gH, cG, gI, cH, gJ, gK int32
	var g, cI, cJ, cK, cL, gL, bx, gM, aE, cM, cN, gN, gO, gP, cO, z int32
	var gQ, cP, gR, cQ, gS, gT, am, cR, cS, cT, gU, gV, p, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, gW, gX, c3, an, c4, by, c5, c6, c7, bz int32
	var bA, b, c8, c9, da, db, gY, aF, gZ, g0, bB, g1, g2, g3, g4, dc int32
	var A, g5, g6, g7, g8, g9, bC, dd, de, df, dg, ha, aG, hb, hc, bD int32
	var hd, he, hf, hg, dh, B, hh, hi, hj, hk, hl, bE, di, dj, dk, dl int32
	var hm, aH, hn, ho, bF, hp, hq, hr, hs, dm, C, ht, hu, hv, hw, hx int32
	var bG, dn, do, dp, dq, dr, bH, hy, hz, ds, dt, hA, hB, du, dv, hC int32
	var hD, dw, dx, dy, dz, aI, hE, hF, hG, hH, d, hI, hJ, E, hK, dA int32
	var hL, dB, hM, hN, S, dC, dD, dE, dF, hO, hP, dG, dH, dI, hQ, hR int32
	var F, hS, dJ, hT, dK, hU, hV, n, dL, dM, dN, dO, hW, hX, dP, f int32
	var dQ, bI, dR, dS, dT, hY, hZ, h0, h1, dU, dV, h2, h3, G, h4, dW int32
	var h5, dX, h6, h7, T, dY, dZ, d0, h8, h9, d1, d2, d3, ia, ib, H int32
	var ic, d4, id, d5, ie, ig, o, d6, d7, ih, ii, ij, ik, d8, d9, ea int32
	var eb, ec, il, im, I, in, ed, io, ee, ip, iq, D, ef, eg, eh, ir int32
	var is, J, it, ei, iu, ej, iv, iw, U, ek, el, a6, h, em, en, bJ int32
	var ix, eo, ep, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, a7, iJ int32
	var bK, a8, eq, i, iK, iL, K, iM, er, iN, es, iO, iP, V, et, eu int32
	var j, ev, ew, bL, iQ, ex, ey, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, a9, i2, ba, bM, ez, q, i3, i4, eA, i5, i6, eB, eC, eD int32
	var eE, eF, bN, eG, eH, eI, eJ, r, i7, bO, eK, i8, i9, eL, ja, bP int32
	var eM, jb, jc, eN, eO, bb, bQ, bR, bS, bT, bU, eP, eQ, bV, jd, je int32
	var eR, bc, bd, eS, eT, eU, eV, eW, eX, eY, eZ, W, e0, jf, bW, e1 int32
	var jg, jh, l, ji, jj, L, jk, jl, bX, bY, e2, e3, e4, e5, e6, e7 int32
	var aJ, bZ, b0, e8, e9, N, fa, fb, fc, fd, fe, ff, fg, fh, jm, be int32
	var bf, bg, b1, b2, b3, b4, b5, b6, fi, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, fj, fk, b7, X, Y, fl, fm, fn, fo, fp, fq, fr, jn, b8, fs int32
	var ft, bh, fu, fv, fw, fx, fy, fz, bi, fA, fB, fC, fD, fE, fF, fG int32
	var fH, jo, b9, ca, fI, s, t, u, v, fJ, jp, aS, aT, aU, bj, bk int32
	var bl, bm, bn, bo, bp, bq, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, Z, aa, ab, ac, ad, ae, af, ao, ap, aq, ar, as, at, au, fV int32
	var fW, aV, aW, aX, aY, aZ, a0, av, aw, ax, ay, az, aA, fX, fY, a1 int32
	var br, a2, a3, a4, fZ, cb, f0, cc, f1, f2, f3, jq, O, ag, ah, P int32
	var Q, R, f4, ai, aj, ak, al, f5, f6, f7, f8, f9, ga, aB int32
	gb = m.G0
	e = gb - 16
	m.G0 = e
	cd = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[433])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[434])))
	gd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bs, gd)
	a = m.M
	if aC == 0 {
		goto aU
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		w = aC
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
	w = aC
D:
	gh = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[435])))
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if ci == 0 {
		goto aV
	}
	gj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, ch)
	a = m.M
	x = gj
aW:
	if x != 0 {
		goto aX
	}
	aS = w
	aT = 115
	aU = 0
h:
	bj = 0
	bk = aS
	bl = bj
	bm = aT
	bn = aU
	bo = bj
	bp = bj
	bq = bj
aY:
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fK <= 1073741823 {
		goto aZ
	}
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = 0
	af = bq
d:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		a0 = ae
		goto l
	}
	ao = Z
	ap = aa
	aq = ab
	ar = ac
	as = ad
	at = ae
	au = af
m:
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fV {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fW
	if fW != 0 {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aV = ao
	aW = ap
	aX = aq
	aY = ar
	aZ = as
	a0 = at
l:
	if aX == 0 {
		a1 = aV
		br = aW
		a2 = aY
		a3 = aZ
		a4 = a0
		goto n
	}
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	aA = a0
o:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a1 = av
	br = aw
	a2 = ay
	a3 = az
	a4 = aA
n:
	fZ = m.G1
	Fn9135(m, fZ+54199, br, fZ+2760)
	a = m.M
	cb = 0
	if a1 == cb {
		ai = cb
		aj = a2
		ak = a3
		al = a4
		goto p
	}
	f0 = cb
	cc = a1
	f1 = a2
	f2 = a3
	f3 = a4
a0:
	jq = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = f0
	ag = cc
	ah = jq
	P = f1
	Q = f2
	R = f3
e:
	if 1073741823 < ah {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	f4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = O
	aj = P
	ak = Q
	al = R
p:
	if aj == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if al == 0 {
		aB = ai
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f9 {
		aB = ai
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	if ga != 0 {
		aB = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aB = ai
f:
	m.G0 = e + 16
	return aB
E:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	Z = fO
	aa = fP
	ab = fQ
	ac = fR
	ad = fS
	ae = fT
	af = fU
	goto d
b:
	fJ = m.G1
	Fn9135(m, fJ+54199, s, fJ+2760)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	O = 0
	ag = c
	ah = jp
	P = t
	Q = u
	R = v
	goto e
s:
	fI = 0
	s = b9
	t = ca
	u = fI
	v = fI
	goto b
F:
	b9 = 121
	ca = 0
	goto s
G:
	fH = 0
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fH
	ag = c
	ah = jo
	P = fF
	Q = fG
	R = fH
	goto e
H:
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fE = m.G1
	Fn9135(m, fE+54199, fz, fE+2760)
	a = m.M
	fF = fA
	fG = fB
	goto G
J:
	fy = 0
	fz = 121
	bi = g
	fA = fy
	fB = fy
	goto H
K:
	fu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
L:
	if g != 0 {
		goto J
	}
	fw = m.G1
	Fn9135(m, fw+54199, 121, fw+2760)
	a = m.M
	fx = 0
	fF = fx
	fG = fx
	goto G
M:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto N
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if b8 == 0 {
		goto J
	}
	bh = b8
	goto K
O:
	b8 = 0
	goto M
i:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		fr = fo
		goto a1
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	fr = fq
a1:
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fr
	ag = c
	ah = jn
	P = b
	Q = 0
	R = 0
	goto e
a:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto i
c:
	fl = 0
	ao = c
	ap = X
	aq = fl
	ar = b
	as = Y
	at = fl
	au = b
	goto m
t:
	X = b7
	Y = 0
	goto c
u:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		Z = aL
		aa = aM
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aR
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk == 0 {
		fN = aK
		fO = aL
		fP = aM
		fQ = aN
		fR = aO
		fS = aP
		fT = aQ
		fU = aR
		goto E
	}
	Z = aL
	aa = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	goto d
v:
	fi = 0
	aK = b1
	aL = b2
	aM = b3
	aN = fi
	aO = b4
	aP = b5
	aQ = b6
	aR = fi
	goto u
P:
	if cz == 0 {
		goto a2
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA <= 1073741823 {
		goto a3
	}
	aB = c
	goto f
Q:
	cy = m.G1
	Fn9135(m, cy+54199, 115, cy+2760)
	a = m.M
	aB = 0
	goto f
aU:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a4
	}
	ge = m.G17
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cf, gf)
	a = m.M
	if gg == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cg = Fn9137(m, bs)
	a = m.M
	if cg == 0 {
		goto Q
	}
	w = cg
	goto D
aV:
	gk = m.Env.PyObject_GetAttr(m, w, ch)
	a = m.M
	x = gk
	goto aW
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	gl = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[436])))
	gm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cm == 0 {
		goto a5
	}
	gn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, x, cl)
	a = m.M
	k = gn
a6:
	if k != 0 {
		goto a7
	}
	a5 = 0
	b1 = x
	b2 = a5
	b3 = 115
	b4 = a5
	b5 = a5
	b6 = a5
	goto v
a5:
	gp = m.Env.PyObject_GetAttr(m, x, cl)
	a = m.M
	k = gp
	goto a6
a7:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	gq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[437])))
	gr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+64))
	if cq == 0 {
		goto a8
	}
	bt = 115
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+10679)
	a = m.M
	if gt == 0 {
		goto a9
	}
	aS = k
	aT = bt
	aU = 0
	goto h
T:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	gy = m.G23
	if c == gy {
		goto V
	}
	gz = m.G24
	if c == gz {
		goto V
	}
	gA = m.G5
	if c != gA {
		goto ba
	}
V:
	gB = m.G23
	cz = base.B2i32(c == gB)
	goto P
a8:
	cs = 0
	ct = m.Env.PyObject_Call(m, k, cp, cs)
	a = m.M
	if ct != 0 {
		c = ct
		goto T
	}
	aS = k
	aT = 115
	aU = cs
	goto h
a9:
	bu = 0
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, k, cp, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		c = cr
		goto T
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		aS = k
		aT = bt
		aU = bu
		goto h
	}
	gv = m.G1
	gw = m.G16
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+42561)
	a = m.M
	aS = k
	aT = bt
	aU = bu
	goto h
ba:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cw <= cx {
		cz = cx
		goto P
	}
	b9 = 116
	ca = cw
	goto s
a2:
	cC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[433])))
	bw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[434])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if aD == 0 {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cD {
		y = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cD + 1
	y = aD
W:
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[435])))
	gI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto bc
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, y, cG)
	a = m.M
	g = gJ
bd:
	if g == 0 {
		bh = y
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
be:
	cL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[433])))
	bx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[438])))
	gM = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bx, gM)
	a = m.M
	if aE == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		z = aE
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
	z = aE
Y:
	gQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[439])))
	gR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cQ == 0 {
		goto bg
	}
	gS = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	am = gS
bh:
	if am == 0 {
		b8 = z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	cT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	p = m.Env.PyObject_VectorcallMethod(m, gV, e+4, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c0 = 121
	if p != 0 {
		goto bi
	}
	b9 = c0
	ca = 0
	goto s
a3:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bv = 0
	O = c
	ag = c
	ah = cB
	P = bv
	Q = bv
	R = bv
	goto e
bb:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bj
	}
	gE = m.G17
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cE, gF)
	a = m.M
	if gG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cF = Fn9137(m, bw)
	a = m.M
	if cF == 0 {
		goto F
	}
	y = cF
	goto W
bc:
	gK = m.Env.PyObject_GetAttr(m, y, cG)
	a = m.M
	g = gK
	goto bd
bf:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bk
	}
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, cN, gO)
	a = m.M
	if gP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cO = Fn9137(m, bx)
	a = m.M
	if cO == 0 {
		goto O
	}
	z = cO
	goto Y
bg:
	gT = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	am = gT
	goto bh
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bl:
	c2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c3 = 0
	an = m.Env.PyObject_VectorcallMethod(m, gX, e+4, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto w
	}
	by = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		c6 = by
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5
bm:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bz = 0
	if an == bz {
		s = c0
		t = c3
		u = bz
		v = bz
		goto b
	}
	bA = 0
	b = Fn9128(m, an, bA, bA)
	a = m.M
	if b == 0 {
		c8 = 0
		b1 = an
		b2 = c
		b3 = 121
		b4 = bA
		b5 = c8
		b6 = c8
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 1
bn:
	gY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[443])))
	gZ = m.G5
	if aF != gZ {
		goto bo
	}
	g0 = m.G5
	if b != g0 {
		goto j
	}
	goto a
ae:
	if dg != 0 {
		goto a
	}
	ha = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[444])))
	hb = m.G5
	if aG != hb {
		goto bp
	}
	hc = m.G5
	if b == hc {
		goto a
	}
x:
	dh = 122
	B = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if B == 0 {
		b7 = dh
		goto t
	}
	hh = m.G23
	if B == hh {
		goto af
	}
	hi = m.G24
	if B == hi {
		goto af
	}
	hj = m.G5
	if B != hj {
		goto bq
	}
af:
	hk = m.G23
	bE = base.B2i32(B == hk)
br:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dk = 0
	if bE < dk {
		X = dh
		Y = dk
		goto c
	}
	dl = bE
bs:
	if dl != 0 {
		goto a
	}
	hm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[445])))
	hn = m.G5
	if aH != hn {
		goto bt
	}
	ho = m.G5
	if b == ho {
		goto a
	}
y:
	dm = 122
	C = m.Env.PyObject_RichCompare(m, b, aH, int32(2))
	a = m.M
	if C == 0 {
		b7 = dm
		goto t
	}
	ht = m.G23
	if C == ht {
		goto ah
	}
	hu = m.G24
	if C == hu {
		goto ah
	}
	hv = m.G5
	if C != hv {
		goto bu
	}
ah:
	hw = m.G23
	bG = base.B2i32(C == hw)
bv:
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dp = 0
	if bG < dp {
		X = dm
		Y = dp
		goto c
	}
	dq = bG
bw:
	if dq != 0 {
		goto a
	}
	dr = 0
	bH = 122
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[446])))
	ds = Fn9124(m, b, hz)
	a = m.M
	if ds < dr {
		X = bH
		Y = dr
		goto c
	}
	if ds != 0 {
		goto a
	}
	dt = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[447])))
	du = Fn9124(m, b, hB)
	a = m.M
	if du < dt {
		X = bH
		Y = dt
		goto c
	}
	if du != 0 {
		goto a
	}
	dv = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[448])))
	dw = Fn9124(m, b, hD)
	a = m.M
	if dw < dv {
		X = bH
		Y = dv
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if dw != 0 {
		goto i
	}
	dz = 0
	aI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[449])))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[450])))
	hG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[433])))
	hH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[451])))
	d = Fn9126(m, aI+814956, hE, hF, hG, hH)
	a = m.M
	if d != 0 {
		goto bx
	}
	s = 125
	t = b
	u = 0
	v = dz
	goto b
j:
	dc = 122
	A = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if A == 0 {
		b7 = dc
		goto t
	}
	g5 = m.G23
	if A == g5 {
		goto ak
	}
	g6 = m.G24
	if A == g6 {
		goto ak
	}
	g7 = m.G5
	if A != g7 {
		goto by
	}
ak:
	g8 = m.G23
	bC = base.B2i32(A == g8)
bz:
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	df = 0
	if bC < df {
		X = dc
		Y = df
		goto c
	}
	dg = bC
	goto ae
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g1 = m.G22
	if bB == g1 {
		goto j
	}
	g2 = m.G25
	if bB != g2 {
		goto bA
	}
	if b == aF {
		goto a
	}
	goto j
bA:
	g3 = m.G11
	if bB != g3 {
		goto j
	}
	if b == aF {
		goto a
	}
	g4 = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	dg = base.B2i32(g4 != 0)
	goto ae
by:
	g9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bC = g9
	goto bz
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = m.G22
	if bD == hd {
		goto x
	}
	he = m.G25
	if bD != he {
		goto bB
	}
	if b == aG {
		goto a
	}
	goto x
bB:
	hf = m.G11
	if bD != hf {
		goto x
	}
	if b == aG {
		goto a
	}
	hg = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	dl = base.B2i32(hg != 0)
	goto bs
bq:
	hl = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hl
	goto br
bt:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hp = m.G22
	if bF == hp {
		goto y
	}
	hq = m.G25
	if bF != hq {
		goto bC
	}
	if b == aH {
		goto a
	}
	goto y
bC:
	hr = m.G11
	if bF != hr {
		goto y
	}
	if b == aH {
		goto a
	}
	hs = m.Env.PyUnicode_Equal(m, b, aH)
	a = m.M
	dq = base.B2i32(hs != 0)
	goto bw
bu:
	hx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = hx
	goto bv
bx:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[434])))
	E = Fn9123(m, hJ)
	a = m.M
	if E == 0 {
		s = 128
		t = b
		u = d
		v = dz
		goto b
	}
	hK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[452])))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dB == 0 {
		goto bD
	}
	hM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, E, dA)
	a = m.M
	S = hM
bE:
	if S != 0 {
		goto bF
	}
	dC = 0
	ao = c
	ap = 128
	aq = dC
	ar = b
	as = d
	at = dC
	au = E
	goto m
bD:
	hN = m.Env.PyObject_GetAttr(m, E, dA)
	a = m.M
	S = hN
	goto bE
bF:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dF = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[453])))
	dG = Fn9124(m, S, hP)
	a = m.M
	if dF <= dG {
		goto bG
	}
	be = S
	bf = 128
	bg = dF
z:
	b1 = be
	b2 = c
	b3 = bf
	b4 = b
	b5 = d
	b6 = bg
	goto v
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	if dG == 0 {
		goto bH
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[434])))
	F = Fn9123(m, hR)
	a = m.M
	if F != 0 {
		goto bI
	}
	s = 129
	t = b
	u = d
	v = 0
	goto b
ao:
	s = 130
	t = b
	u = d
	v = l
	goto b
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	ff = Fn9187(m, d, N, 0)
	a = m.M
	if ff != 0 {
		goto bL
	}
	av = c
	aw = 130
	ax = N
	ay = b
	az = d
	aA = l
	goto o
ap:
	aK = fa
	aL = c
	aM = fb
	aN = fc
	aO = b
	aP = d
	aQ = fd
	aR = 0
	goto u
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if eZ != 0 {
		goto bM
	}
	if 1073741823 < W {
		goto ar
	}
	e0 = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	jf = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[454])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e1 {
		l = bW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e1 + 1
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[454])))
	l = jh
g:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[455])))
	L = Fn9123(m, jj)
	a = m.M
	if L == 0 {
		goto ao
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G28
	if jk == jl {
		goto bN
	}
	e6 = e + 8
	e7 = -2147483648
	aJ = L
	bZ = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	b0 = Fn9127(m, aJ, e6, e7)
	a = m.M
	Fn9112(m, bZ)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto as
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	if b0 == 0 {
		goto ao
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto bJ
	}
	fa = b0
	fb = 130
	fc = 0
	fd = l
	goto ap
bH:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[438])))
	G = Fn9123(m, h3)
	a = m.M
	if G == 0 {
		goto at
	}
	h4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[439])))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if dX == 0 {
		goto bP
	}
	h6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, G, dW)
	a = m.M
	T = h6
bQ:
	if T != 0 {
		goto bR
	}
	be = G
	bf = 132
	bg = 0
	goto z
bI:
	hS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[435])))
	hT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dK == 0 {
		goto bS
	}
	hU = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, F, dJ)
	a = m.M
	n = hU
bT:
	if n != 0 {
		goto bU
	}
	fz = 129
	bi = F
	fA = b
	fB = d
	goto H
bS:
	hV = m.Env.PyObject_GetAttr(m, F, dJ)
	a = m.M
	n = hV
	goto bT
bU:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto au
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dN + 1
bV:
	dO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	dP = 0
	f = m.Env.PyObject_VectorcallMethod(m, hX, e+4, int32(-2147483646), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto A
	}
	bI = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		dS = bI
		goto bW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bW:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if f == 0 {
		s = 129
		t = b
		u = d
		v = dP
		goto b
	}
	hY = m.G23
	if f == hY {
		goto av
	}
	hZ = m.G24
	if f == hZ {
		goto av
	}
	h0 = m.G5
	if f != h0 {
		goto bX
	}
av:
	h1 = m.G23
	eZ = base.B2i32(f == h1)
	goto aq
bX:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dU <= dV {
		eZ = dV
		goto aq
	}
	Z = c
	aa = 129
	ab = dU
	ac = b
	ad = d
	ae = 0
	af = f
	goto d
at:
	s = 132
	t = b
	u = d
	v = 0
	goto b
bP:
	h7 = m.Env.PyObject_GetAttr(m, G, dW)
	a = m.M
	T = h7
	goto bQ
bR:
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	d0 = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[457])))
	d1 = Fn9124(m, T, h9)
	a = m.M
	if !(d0 <= d1) {
		av = c
		aw = 132
		ax = T
		ay = b
		az = d
		aA = d0
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if d1 == 0 {
		goto ay
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[438])))
	H = Fn9123(m, ib)
	a = m.M
	if H == 0 {
		goto at
	}
	ic = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[458])))
	id = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d5 == 0 {
		goto bY
	}
	ie = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, d4)
	a = m.M
	o = ie
bZ:
	if o != 0 {
		goto b0
	}
	eX = 132
	eY = H
b1:
	av = c
	aw = eX
	ax = eY
	ay = b
	az = d
	aA = 0
	goto o
az:
	fa = eV
	fb = eW
	fc = D
	fd = 0
	goto ap
aA:
	eV = eU
	eW = 134
	goto az
aB:
	ao = c
	ap = 134
	aq = D
	ar = b
	as = d
	at = a6
	au = eT
	goto m
aC:
	aK = eS
	aL = c
	aM = 134
	aN = D
	aO = b
	aP = d
	aQ = 0
	aR = i
	goto u
k:
	f0 = bc
	cc = c
	f1 = b
	f2 = d
	f3 = bd
	goto a0
ay:
	bV = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[459])))
	eR = Fn9187(m, d, je, bV)
	a = m.M
	if eR != 0 {
		bc = eR
		bd = bV
		goto k
	}
	s = 136
	t = b
	u = d
	v = bV
	goto b
bY:
	ig = m.Env.PyObject_GetAttr(m, H, d4)
	a = m.M
	o = ig
	goto bZ
b0:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ih = m.G23
	if o == ih {
		goto aE
	}
	ii = m.G24
	if o == ii {
		goto aE
	}
	ij = m.G5
	if o != ij {
		goto b2
	}
aE:
	ik = m.G23
	ea = base.B2i32(o == ik)
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto aF
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if ea == 0 {
		goto ay
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[438])))
	I = Fn9123(m, im)
	a = m.M
	if I != 0 {
		goto b4
	}
	s = 133
	t = b
	u = d
	v = 0
	goto b
b2:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto b3
	}
	be = o
	bf = 132
	bg = d8
	goto z
b4:
	in = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[458])))
	io = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if ee == 0 {
		goto b5
	}
	ip = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, I, ed)
	a = m.M
	D = ip
b6:
	ef = 133
	if D != 0 {
		goto b7
	}
	be = I
	bf = ef
	bg = 0
	goto z
b5:
	iq = m.Env.PyObject_GetAttr(m, I, ed)
	a = m.M
	D = iq
	goto b6
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[438])))
	J = Fn9123(m, is)
	a = m.M
	if J == 0 {
		eX = 134
		eY = D
		goto b1
	}
	it = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[460])))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if ej == 0 {
		goto b8
	}
	iv = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, J, ei)
	a = m.M
	U = iv
b9:
	if U == 0 {
		eU = J
		goto aA
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	a6 = 0
	h = Fn9128(m, U, a6, a6)
	a = m.M
	if h == a6 {
		eT = U
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G11
	if bJ != ix {
		goto ca
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo <= 1073741823 {
		goto cb
	}
	i = h
B:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[438])))
	K = Fn9123(m, iL)
	a = m.M
	if K == 0 {
		eT = i
		goto aB
	}
	iM = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[460])))
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if es == 0 {
		goto cc
	}
	iO = m.T0[es].(func(*base.Module, int32, int32) int32)(m, K, er)
	a = m.M
	V = iO
cd:
	if V == 0 {
		eS = K
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	j = Fn9128(m, V, 1, 0)
	a = m.M
	if j != 0 {
		goto ce
	}
	bQ = V
	bR = 134
	bS = D
	bT = i
aK:
	bk = bQ
	bl = c
	bm = bR
	bn = bS
	bo = b
	bp = d
	bq = bT
	goto aY
b8:
	iw = m.Env.PyObject_GetAttr(m, J, ei)
	a = m.M
	U = iw
	goto b9
aL:
	if 1073741823 < bK {
		i = a8
		goto B
	}
	eq = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		i = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a8
	goto B
ca:
	iy = m.G25
	if bJ != iy {
		goto cf
	}
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a7 = iB
aM:
	if a7 == 0 {
		eU = h
		goto aA
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = iJ
	a8 = a7
	goto aL
cb:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	bK = ep
	a8 = h
	goto aL
cf:
	iC = m.G22
	if bJ == iC {
		iD = m.G22
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a7 = iF
		goto aM
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[461])))
	iI = m.Env.PyObject_Format(m, h, iH)
	a = m.M
	a7 = iI
	goto aM
cc:
	iP = m.Env.PyObject_GetAttr(m, K, er)
	a = m.M
	V = iP
	goto cd
cg:
	bU = 0
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		bc = bb
		bd = bU
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		bc = bb
		bd = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bc = bb
	bd = bU
	goto k
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G11
	if bL != iQ {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if ex <= 1073741823 {
		goto ci
	}
	q = j
C:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eC = 25
	eD = 31
	eE = 2
	eF = 7
	bN = Fn9129(m, e+4, 3, i5+i6+1, eB<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eB)>>(uint(eE)%32))&eF|(eA<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eA)>>(uint(eE)%32))&eF))
	a = m.M
	if bN != 0 {
		goto cj
	}
	bQ = q
	bR = 134
	bS = D
	bT = i
	goto aK
aO:
	if 1073741823 < bM {
		q = ba
		goto C
	}
	ez = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		q = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = ba
	goto C
ch:
	iR = m.G25
	if bL != iR {
		goto ck
	}
	iS = m.G25
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	a9 = iU
aP:
	if a9 == 0 {
		eS = j
		goto aC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = a9
	bM = i2
	goto aO
ci:
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	ba = j
	bM = ey
	goto aO
ck:
	iV = m.G22
	if bL == iV {
		iW = m.G22
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		a9 = iY
		goto aP
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[461])))
	i1 = m.Env.PyObject_Format(m, j, i0)
	a = m.M
	a9 = i1
	goto aP
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto aQ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto aR
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if r == 0 {
		eV = bN
		eW = ef
		goto az
	}
	i7 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[454])))
	eK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eK {
		eL = bO
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK + 1
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[454])))
	eL = i9
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eL
	ja = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[463])))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		eN = bP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[463])))
	eN = jc
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = eN
	eO = 0
	bb = Fn9187(m, d, r, eO)
	a = m.M
	if bb != 0 {
		goto cg
	}
	bQ = r
	bR = 133
	bS = eO
	bT = 0
	goto aK
bM:
	if 1073741823 < W {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	if W == 1073741823 {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = f
	goto g
bN:
	bX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2 + 1
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e3 + 1
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	e6 = e + 4
	e7 = 1
	aJ = bX
	bZ = bY
	goto bO
bL:
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ff
	ag = c
	ah = jm
	P = b
	Q = d
	R = l
	goto e
aZ:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fL
	fM = 0
	if fL != 0 {
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = fM
		af = bq
		goto d
	}
	fN = bk
	fO = bl
	fP = bm
	fQ = bn
	fR = bo
	fS = bp
	fT = fM
	fU = bq
	goto E
}
func Fn10569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, fx, b, fy, bs, bt, ch, bu, fz, fA, X, aO, fB, fC, fD, aP int32
	var ci, d, bv, cj, fE, fF, fG, fH, aQ, fI, fJ, fK, ck, cl, cm, cn int32
	var co, cp, fL, cq, fM, cr, fN, fO, am, cs, ct, fP, bw, cu, fQ, fR int32
	var fS, fT, cv, cw, fU, fV, cx, bx, cy, cz, cA, cB, e, cC, cD, fW int32
	var fX, cE, f, cF, cG, Y, fY, cH, aR, ar, D, fZ, c, cI, cJ, f0 int32
	var cK, f1, cL, f2, f3, o, aS, cM, f4, by, f5, as, cN, f6, cO, cP int32
	var f7, f8, f9, bz, aT, ga, bA, at, cQ, gb, gc, cR, cS, gd, bB, ge int32
	var au, cT, cU, gf, gg, gh, cV, p, cW, gi, gj, cX, cY, cZ, c0, aU int32
	var gk, c1, gl, bC, aV, aW, aX, c2, j, aY, av, c3, Z, H, K, gm int32
	var gn, c4, gp, bD, c5, bE, c6, c7, bF, bG, c8, c9, gq, gr, gs, da int32
	var db, dc, dd, gt, gu, aZ, gv, de, aw, df, dg, dh, y, di, dj, dk int32
	var gw, bH, gx, ax, dl, dm, gy, gz, gA, dn, n, do, gB, gC, dp, dq int32
	var dr, a0, ds, dt, gD, du, gE, a1, bI, a2, a3, dv, a4, a5, ay, I int32
	var aa, ab, gF, gG, dw, gH, bJ, dx, bK, dy, dz, bL, bM, dA, dB, gI int32
	var gJ, gK, dC, dD, L, dE, dF, dG, z, a6, dH, dI, dJ, gL, gM, ac int32
	var dK, bN, dL, dM, dN, bO, gN, dO, gO, gP, az, gQ, gR, dP, an, dQ int32
	var gS, dR, gT, dS, dT, gU, gV, dU, dV, dW, dX, gW, dY, dZ, d0, gX int32
	var gY, gZ, g0, g1, bP, g2, g3, A, bQ, d1, g4, g5, d2, d3, d4, a7 int32
	var g6, d5, d6, g7, bR, a8, a9, ba, d7, q, aA, bb, d8, B, C, g8 int32
	var g9, d9, ha, bS, ea, bT, eb, ec, bU, bc, bV, ed, hb, hc, hd, ee int32
	var ef, eg, eh, k, ao, ei, ej, aB, he, bW, ad, hf, ek, bX, el, bY int32
	var em, hg, ae, af, ag, en, hh, bZ, hi, aC, eo, ep, hj, hk, hl, b0 int32
	var N, eq, er, es, hm, hn, ho, hp, hq, hr, hs, O, ap, et, eu, ev int32
	var ew, ht, hu, hv, hw, x, ex, ey, ez, eA, hx, hy, hz, hA, hB, hC int32
	var hD, aD, b1, hE, b2, hF, eB, hG, hH, hI, eC, bd, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, hJ, hK, hL, hM, hN, hO, hP, E, aE, hQ, hR, hS int32
	var hT, hU, hV, hW, aF, b3, hX, b4, hY, eL, hZ, h0, h1, eM, be, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, l, h2, b5, h3, h4, h5 int32
	var h6, h7, b6, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, eY, b7, eZ int32
	var ij, b8, ik, il, b9, e0, P, Q, R, F, S, e1, e2, aG, aH, aI int32
	var aJ, aK, e3, e4, T, U, V, e5, e6, aL, e7, bf, bg, bh, aq, r int32
	var g, s, h, t, u, v, i, w, bi, e8, e9, fa, fb, fc, fd, bj int32
	var fe, ff, fg, fh, bk, fi, fj, fk, ca, cb, cc, cd, ce, cf, bl, bm int32
	var bn, bo, bp, bq, fl, fm, ah, ai, aj, ak, al, fn, fo, fp, fq, fr int32
	var fs, W, J, G, ft, fu, br, fv, fw, aM, aN int32
	var im int64
	_, _, _, _, _ = fD, fK, g1, hq, hN
	cg = 0
	fx = m.G0
	b = fx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	fy = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = im
	if l3 == cg {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto e
	}
	if bs == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 41977
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 102944
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aQ+102398, b+48)
	a = m.M
e:
	co = m.G1
	Fn10340(m, co+41964, 795, co+2409)
	a = m.M
	aM = 0
	aN = b
k:
	m.G0 = aN + 128
	return aM
f:
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto M
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if br == 0 {
		aM = J
		aN = G
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fv {
		aM = J
		aN = G
		goto k
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fw
	if fw != 0 {
		aM = J
		aN = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = J
	aN = G
	goto k
l:
	if ak == 0 {
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fn {
		goto q
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fo
	if fo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	fp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fp {
		goto r
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fq
	if fq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if aj == 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		W = ah
		J = ai
		G = b
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = ah
	J = ai
	G = b
	goto f
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fm
	if fm != 0 {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ah = bl
	ai = bm
	aj = bn
	ak = bo
	al = bq
	goto l
O:
	if ce == 0 {
		ah = ca
		ai = cb
		aj = cc
		ak = cd
		al = cf
		goto l
	}
	bl = ca
	bm = cb
	bn = cc
	bo = cd
	bp = ce
	bq = cf
	goto N
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e8 {
		goto s
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e9
	if e9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto u
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj == 0 {
		goto v
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto v
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
x:
	fk = m.G1
	Fn10340(m, fk+41964, u, fk+2409)
	a = m.M
	ca = r
	cb = 0
	cc = s
	cd = t
	ce = v
	cf = w
	goto O
m:
	aq = 0
	r = bf
	g = aq
	s = aq
	h = bg
	t = aq
	u = bh
	v = aq
	i = aq
	w = aq
	goto a
P:
	if cp != 0 {
		goto aJ
	}
	fL = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[465])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cr == 0 {
		goto aK
	}
	fN = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, d, cq)
	a = m.M
	am = fN
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	if am != 0 {
		goto aM
	}
	bf = d
	bg = 0
	bh = 800
	goto m
aN:
	cm = 0
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cm <= cn {
		cp = cn
		goto P
	}
	bf = d
	bg = cm
	bh = 798
	goto m
aO:
	if X == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	fE = m.G23
	if d == fE {
		goto Q
	}
	fF = m.G24
	if d == fF {
		goto Q
	}
	fG = m.G5
	if d != fG {
		goto aN
	}
Q:
	fH = m.G23
	cp = base.B2i32(d == fH)
	goto P
K:
	if l2 != 1 {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	d = aP
	goto y
L:
	bu = 0
	fz = m.G1
	fA = Fn10470(m, l3, l1+l2<<2, b+120, bu, b+100, l2, bs, fz+41977, bu)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fA < bu {
		goto aO
	}
	if l2 != 0 {
		d = X
		goto y
	}
	if X != 0 {
		d = X
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO + 41977
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO + 102944
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aO+102398, b+80)
	a = m.M
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ch + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	goto L
aJ:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+87)))
	if fT&16 == 0 {
		e = d
		goto R
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cv + 1
aS:
	cw = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	cx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, fV, b+120, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if bx != 0 {
		goto aT
	}
	bf = d
	bg = cx
	bh = 803
	goto m
aK:
	fO = m.Env.PyObject_GetAttr(m, d, cq)
	a = m.M
	am = fO
	goto aL
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ct
	if ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[468])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cu {
		W = d
		J = bw
		G = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cu + 1
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[468])))
	W = d
	J = fR
	G = b
	goto f
R:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
aU:
	cD = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cE = 0
	f = m.Env.PyObject_VectorcallMethod(m, fX, b+120, int32(-2147483646), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f != 0 {
		goto aV
	}
	bf = e
	bg = cE
	bh = 804
	goto m
aT:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	e = bx
	goto R
aV:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	fY = m.Env.PyObject_Size(m, f)
	a = m.M
	switch fY + 1 {
	case 0:
		r = e
		g = Y
		s = Y
		h = Y
		t = Y
		u = 805
		v = f
		i = Y
		w = Y
		goto a
	default:
	case 2:
		goto aW
	}
	aR = 0
	ar = Fn10494(m, f, aR, aR)
	a = m.M
	if ar == aR {
		e6 = aR
		goto W
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	fZ = m.G26
	c = Fn10330(m, fZ, b+124, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if c == 0 {
		e6 = D
		goto W
	}
	f0 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[470])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cL == 0 {
		goto aX
	}
	f2 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	o = f2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	if o != 0 {
		goto aZ
	}
	aS = 0
	r = e
	g = aS
	s = aS
	h = D
	t = c
	u = 808
	v = f
	i = aS
	w = aS
	goto a
Y:
	e7 = 0
	bl = e
	bm = e
	bn = e7
	bo = 0
	bp = f
	bq = e7
	goto N
aW:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cH + 1
	goto Y
W:
	aL = 0
	r = e
	g = aL
	s = aL
	h = e6
	t = aL
	u = 807
	v = f
	i = aL
	w = aL
	goto a
aX:
	f3 = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	o = f3
	goto aY
aZ:
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[471])))
	by = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[472])))
	f5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f4, by, f5)
	a = m.M
	if as == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if cN < 1073741824 {
		goto a1
	}
	f6 = m.G5
	if as == f6 {
		goto z
	}
i:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if dZ == 0 {
		goto a2
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 != 0 {
		goto a3
	}
a2:
	gX = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+60018, b)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	T = bP
	U = bP
	V = 815
d:
	e5 = 0
	r = e
	g = T
	s = e5
	h = U
	t = c
	u = V
	v = f
	i = e5
	w = o
	goto a
Z:
	T = 0
	U = D
	V = 814
	goto d
aa:
	aK = 0
	if aJ == aK {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	r = e
	g = aG
	s = aK
	h = aH
	t = c
	u = aI
	v = f
	i = j
	w = o
	goto a
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto ab
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	aG = P
	aH = S
	aI = Q
	aJ = R
	goto aa
A:
	e0 = 0
	P = e0
	Q = 814
	R = b9
	F = y
	S = e0
	goto c
ac:
	P = ac
	Q = a6
	R = L
	F = y
	S = bO
	goto c
z:
	cR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if cR != 0 {
		goto a4
	}
	T = 0
	U = D
	V = 813
	goto d
ad:
	if 1073741823 < bA {
		goto ae
	}
	cQ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	gb = m.G5
	if at == gb {
		goto z
	}
	goto i
a0:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto af
	}
	f7 = m.G17
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cP, f8)
	a = m.M
	if f9 != 0 {
		goto a5
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	T = bz
	U = bz
	V = 812
	goto d
a1:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	bA = cO
	at = as
	goto ad
af:
	aT = Fn10347(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	if aT != 0 {
		goto a6
	}
	T = 0
	U = D
	V = 812
	goto d
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a6:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	bA = ga
	at = aT
	goto ad
ae:
	gc = m.G5
	if at != gc {
		goto i
	}
	goto z
a4:
	cS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[471])))
	bB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[473])))
	ge = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bB, ge)
	a = m.M
	if au == 0 {
		goto a7
	}
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cT {
		p = au
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cT + 1
	p = au
ag:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gi = m.G12
	if cW == gi {
		goto a8
	}
	gj = m.G29
	if cW != gj {
		goto a9
	}
a8:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX <= 1073741823 {
		goto ba
	}
	j = p
	aY = 0
	av = 0
B:
	c3 = 0
	Z = aY
	H = c3
	K = c3
bb:
	if av != 0 {
		goto bc
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gn = m.G12
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gm != gn {
		goto bd
	}
	if c4 <= Z {
		goto n
	}
	gp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gp+Z<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c5 < 1073741824 {
		c7 = c5
		bF = bD
		goto ah
	}
	bG = bD
ai:
	dh = Z + 1
	y = bG
be:
	if K == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	dk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[471])))
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[473])))
	gx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bH, gx)
	a = m.M
	if ax == 0 {
		goto bf
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dl {
		n = ax
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl + 1
	n = ax
aj:
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gB = m.G12
	if do == gB {
		goto bg
	}
	gC = m.G29
	if do != gC {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if dp <= 1073741823 {
		goto bi
	}
	a4 = n
	a5 = 0
	ay = 0
D:
	I = a4
	aa = H
	ab = a5
bj:
	if ay != 0 {
		goto bk
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gG = m.G12
	dw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gF != gG {
		goto bl
	}
	if dw <= ab {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gH+ab<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dx < 1073741824 {
		dz = dx
		bL = bJ
		goto ak
	}
	bM = bJ
al:
	L = bM
	dE = ab + 1
bm:
	if aa == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	z = Fn10501(m, y, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	a6 = 813
	if z != 0 {
		goto bn
	}
	dH = 0
	P = dH
	Q = a6
	R = L
	F = y
	S = dH
	goto c
a7:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bo
	}
	gf = m.G17
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cU, gg)
	a = m.M
	if gh == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cV = Fn10347(m, bB)
	a = m.M
	if cV == 0 {
		goto Z
	}
	p = cV
	goto ag
am:
	if 1073741823 < bC {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	c2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = aV
	aY = aW
	av = aX
	goto B
a9:
	c0 = 814
	aU = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aU == 0 {
		T = p
		U = D
		V = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	if c1 != 0 {
		goto bp
	}
	r = e
	g = p
	s = 0
	h = D
	t = c
	u = c0
	v = f
	i = aU
	w = o
	goto a
ba:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cY
	cZ = 0
	bC = cY
	aV = p
	aW = cZ
	aX = cZ
	goto am
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = gl
	aV = aU
	aW = -1
	aX = c1
	goto am
bq:
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
br:
	de = 814
	aw = 0
	if K == aw {
		aG = aw
		aH = aw
		aI = de
		aJ = H
		goto aa
	}
	P = aw
	Q = de
	R = H
	F = K
	S = aw
	goto c
n:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	Fn10302(m, K)
	a = m.M
	Fn10302(m, H)
	a = m.M
	dc = 0
	dd = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[471])))
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[472])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gv = m.Env.PyDict_SetItem(m, gt, gu, aZ)
	a = m.M
	if dc <= gv {
		goto bq
	}
	T = dc
	U = 0
	V = 813
	goto d
bc:
	c8 = m.T0[av].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if c8 != 0 {
		dh = Z
		y = c8
		goto be
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto n
	}
	gq = m.G30
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn10362(m, c9, gr)
	a = m.M
	if gs == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c7 + 1
	bG = bF
	goto ai
bd:
	if c4 <= Z {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c6 {
		bG = bE
		goto ai
	}
	c7 = c6
	bF = bE
	goto ah
bf:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bs
	}
	gy = m.G17
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dm, gz)
	a = m.M
	if gA == 0 {
		b9 = H
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dn = Fn10347(m, bH)
	a = m.M
	if dn == 0 {
		b9 = H
		goto A
	}
	n = dn
	goto aj
ao:
	if 1073741823 < bI {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	dv = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a4 = a1
	a5 = a2
	ay = a3
	goto D
bh:
	a0 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	ds = 814
	dt = 0
	if a0 != 0 {
		goto bt
	}
	P = n
	Q = ds
	R = H
	F = y
	S = dt
	goto c
bi:
	dq = dp + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	dr = 0
	a1 = n
	bI = dq
	a2 = dr
	a3 = dr
	goto ao
bt:
	gD = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if du == 0 {
		P = n
		Q = ds
		R = H
		F = y
		S = dt
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = a0
	bI = gE
	a2 = -1
	a3 = du
	goto ao
o:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Z = dh
	H = aa
	K = y
	goto bb
bk:
	dA = m.T0[ay].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if dA != 0 {
		L = dA
		dE = ab
		goto bm
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto o
	}
	gI = m.G30
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn10362(m, dB, gJ)
	a = m.M
	if gK == 0 {
		b9 = aa
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dz + 1
	bM = bL
	goto al
bl:
	if dw <= ab {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I+ab<<2+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dy {
		bM = bK
		goto al
	}
	dz = dy
	bL = bK
	goto ak
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bu:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ac = m.Env.PyObject_VectorcallMethod(m, gM, b+120, int32(-2147483647), dJ)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	bN = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		dM = bN
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
bv:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if ac == 0 {
		P = 0
		Q = a6
		R = L
		F = y
		S = bO
		goto c
	}
	gN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dO {
		goto bw
	}
	gO = m.G10
	*(*int32)(unsafe.Add(a, uint32(gO))) = dO + 1
bw:
	gP = m.G10
	az = Fn10501(m, y, L)
	a = m.M
	if az == 0 {
		P = ac
		Q = a6
		R = L
		F = y
		S = gP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[474])))
	dP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dP
	an = m.Env.PyObject_VectorcallMethod(m, gR, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		goto aq
	}
	gS = m.G10
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = dR
	if dR != 0 {
		goto aq
	}
	gT = m.G10
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	if an == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gV = m.Env.PyDict_SetItem(m, gU, ac, an)
	a = m.M
	if gV != 0 {
		goto ac
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = gW
	aa = L
	ab = dE
	goto bj
a3:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[475])))
	A = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, f, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bQ = 815
	if A == 0 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g4 = m.G12
	if d1 == g4 {
		goto bx
	}
	g5 = m.G29
	if d1 != g5 {
		goto by
	}
bx:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d2 <= 1073741823 {
		goto bz
	}
	q = A
	aA = 0
	bb = 0
G:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	B = d8
	C = bb
j:
	if aA != 0 {
		goto bA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G12
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if g8 != g9 {
		goto bB
	}
	if d9 <= C {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ha+C<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ea < 1073741824 {
		ec = ea
		bU = bS
		goto av
	}
	bc = bS
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	k = bc
	ao = C + 1
bC:
	if B == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bW = he
bD:
	ad = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ad == 0 {
		goto bE
	}
	hf = m.G5
	if ad != hf {
		goto bF
	}
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if ek != 0 {
		bW = ek
		goto bD
	}
	bX = 0
	ae = bX
	af = bX
	ag = bX
bG:
	en = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[471])))
	bZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[472])))
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bZ, hi)
	a = m.M
	if aC == 0 {
		goto bH
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	N = aC
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if er == 0 {
		goto bK
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		goto bL
	}
bK:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hm
	hn = m.G1
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+60018, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
bM:
	l = 817
b:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10302(m, h2)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10302(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10302(m, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h5 = m.G31
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = Fn10489(m, aB, h6)
	a = m.M
	if h7 != 0 {
		goto bN
	}
	b7 = l
ax:
	Fn10490(m, aB, af, ae, ag)
	a = m.M
	eZ = 0
	r = e
	g = eZ
	s = k
	h = eZ
	t = c
	u = b7
	v = f
	i = q
	w = o
	goto a
au:
	T = 0
	U = D
	V = bQ
	goto d
ay:
	if 1073741823 < bR {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	d7 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = a8
	aA = a9
	bb = ba
	goto G
by:
	a7 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if a7 == 0 {
		goto au
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	if d5 != 0 {
		goto bO
	}
	d6 = 0
	r = e
	g = d6
	s = d6
	h = D
	t = c
	u = bQ
	v = f
	i = a7
	w = o
	goto a
bz:
	d3 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	d4 = 0
	bR = d3
	a8 = A
	a9 = d4
	ba = d4
	goto ay
bO:
	g7 = *(*int32)(unsafe.Add(a, uint32(A)))
	bR = g7
	a8 = a7
	a9 = d5
	ba = -1
	goto ay
p:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
bP:
	ca = e
	cb = c
	cc = B
	cd = c
	ce = f
	cf = o
	goto O
bA:
	bV = m.T0[aA].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	if bV != 0 {
		k = bV
		ao = C
		goto bC
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto p
	}
	hb = m.G30
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn10362(m, ed, hc)
	a = m.M
	if hd != 0 {
		goto bQ
	}
	ee = 0
	r = e
	g = ee
	s = B
	h = ee
	t = c
	u = bQ
	v = f
	i = q
	w = o
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(bU))) = ec + 1
	bc = bU
	goto aw
bB:
	if d9 <= C {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+16+C<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eb {
		bc = bT
		goto aw
	}
	ec = eb
	bU = bT
	goto av
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bF:
	el = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < el {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = el + 1
bR:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = em + 1
bS:
	hg = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	ae = ad
	af = bY
	ag = hg
	goto bG
bH:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aA
	}
	hj = m.G17
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ep, hk)
	a = m.M
	if hl != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto bM
aA:
	b0 = Fn10347(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	if b0 == 0 {
		l = 817
		goto b
	}
	N = b0
	goto bJ
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bL:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[476])))
	O = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	ap = 817
	if O == 0 {
		l = ap
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(et)+56))
	if ev == 0 {
		goto aB
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ew == 0 {
		goto aB
	}
	ht = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	x = ht
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		l = ap
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hx = m.G5
	if x != hx {
		goto bU
	}
	hy = m.G1
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+55529)
	a = m.M
	l = ap
	goto b
aB:
	if eu == 0 {
		goto bV
	}
	hu = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	if hu != 0 {
		hv = Fn10570(m, N, O)
		a = m.M
		x = hv
		goto aC
	}
bV:
	hw = Fn10571(m, N, O)
	a = m.M
	x = hw
	goto aC
bU:
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G10
	if hB != hC {
		goto bW
	}
	hD = m.Env.PyBytes_AsStringAndSize(m, x, b+120, b+116)
	a = m.M
	if hD == -1 {
		l = ap
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD^2147483647 <= b1 {
		goto bX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b2 = m.Env.PyByteArray_Resize(m, c, b1+aD)
	a = m.M
	if b2 == 0 {
		goto bY
	}
	if b2 != 1 {
		eB = b2
		goto bZ
	}
bX:
	hF = Fn10572(m, c, x)
	a = m.M
	eB = hF
bZ:
	if eB == -1 {
		l = ap
		goto b
	}
g:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aF
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eJ == eH {
		goto b0
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK != 0 {
		goto b1
	}
b0:
	hJ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = m.G1
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+60018, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = 818
	goto b
bW:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eC = 0
	bd = m.Env.PyObject_VectorcallMethod(m, hI, b+120, int32(-2147483646), eC)
	a = m.M
	if bd == eC {
		l = ap
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto g
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eE
	if eE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
bY:
	if aD == 0 {
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hG+b1, hE, aD)
	goto g
b1:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[477])))
	E = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	aE = 818
	if E == 0 {
		l = aE
		goto b
	}
	hQ = m.G5
	if E == hQ {
		hR = m.G1
		hS = m.G15
		hT = *(*int32)(unsafe.Add(a, uint32(hS)))
		m.Env.PyErr_SetString(m, hT, hR+55529)
		a = m.M
		l = aE
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hV = m.G10
	if hU != hV {
		goto b2
	}
	hW = m.Env.PyBytes_AsStringAndSize(m, E, b+120, b+116)
	a = m.M
	if hW == -1 {
		l = aE
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF^2147483647 <= b3 {
		goto b3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b4 = m.Env.PyByteArray_Resize(m, c, b3+aF)
	a = m.M
	if b4 == 0 {
		goto b4
	}
	if b4 != 1 {
		eL = b4
		goto b5
	}
b3:
	hY = Fn10572(m, c, E)
	a = m.M
	eL = hY
b5:
	if eL == -1 {
		l = aE
		goto b
	}
h:
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto aG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eQ
	if eQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	if af == eR {
		goto I
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto I
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eT
	if eT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto J
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if ag == 0 {
		B = k
		C = ao
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		B = k
		C = ao
		goto j
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		B = k
		C = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	B = k
	C = ao
	goto j
b2:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eM = 0
	be = m.Env.PyObject_VectorcallMethod(m, h1, b+120, int32(-2147483646), eM)
	a = m.M
	if be == eM {
		l = aE
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
b4:
	if aF == 0 {
		goto h
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hZ+b3, hX, aF)
	goto h
b6:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10302(m, ij)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	ik = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10302(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	il = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10302(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	Fn10490(m, aB, af, ae, ag)
	a = m.M
	B = k
	C = ao
	goto j
bN:
	b6 = m.G1
	Fn10340(m, b6+41964, l, b6+2409)
	a = m.M
	Fn10481(m, aB, b+104, b+108, b+112)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[469])))
	h9 = Fn10573(m, c, h8)
	a = m.M
	if h9 == -1 {
		b7 = 820
		goto ax
	}
	ia = m.G5
	if k != ia {
		goto b7
	}
	ib = m.G1
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	m.Env.PyErr_SetString(m, id, ib+55529)
	a = m.M
b8:
	b7 = 821
	goto ax
b7:
	ie = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ig = m.G10
	if ie != ig {
		goto b9
	}
	ih = Fn10573(m, c, k)
	a = m.M
	eY = ih
ca:
	if eY != -1 {
		goto b6
	}
	goto b8
b9:
	ii = Fn10572(m, c, k)
	a = m.M
	eY = ii
	goto ca
}
func Fn11997(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, cV, b, cW, aP, cX, cY, cZ, aQ, aR, ab, p, aS, aT, aU, aV int32
	var aW, aX, ao, c0, c1, c2, c3, ap, aY, aq, aZ, c4, ar, c5, as, c6 int32
	var a0, at, a1, a2, au, a3, a4, av, ac, aw, ax, a5, c7, a6, a7, ad int32
	var c8, ae, c9, a8, a9, ba, bb, bc, ay, da, bd, az, af, db, dc, dd int32
	var be, de, bf, Q, bg, bh, bi, bj, df, dg, bk, dh, di, dj, dk, bl int32
	var aA, dl, dm, dn, do, bm, aB, dp, dq, bn, bo, dr, ds, h, aC, bp int32
	var dt, aD, du, H, dv, dw, dx, dy, dz, dA, q, bq, br, dB, dC, dD int32
	var bs, bt, bu, aE, dE, bv, dF, dG, i, dH, bw, I, bx, by, dI, dJ int32
	var dK, bz, bA, bB, bC, bD, aF, dL, ag, dM, dN, j, dO, bE, J, bF int32
	var bG, dP, dQ, dR, bH, bI, aG, bJ, bK, R, bL, dS, dT, aH, K, dU int32
	var bM, L, dV, dW, dX, aI, N, bN, dY, bO, dZ, d0, d1, d2, d3, bP int32
	var bQ, bR, bS, ah, d4, d5, d6, S, d7, aJ, d8, d9, r, ea, bT, O int32
	var eb, ec, ed, bU, bV, bW, bX, ee, bY, ef, eg, eh, ei, ej, ek, el int32
	var k, em, bZ, en, b0, eo, ep, s, b1, b2, aK, b3, eq, er, es, b4 int32
	var b5, et, eu, l, ev, b6, ew, b7, ex, ey, t, b8, b9, aL, ca, ez int32
	var eA, eB, cb, cc, eC, eD, n, eE, cd, eF, ce, eG, eH, u, cf, cg int32
	var aM, ch, eI, eJ, eK, ci, cj, ck, T, eL, eM, eN, eO, v, eP, cl int32
	var cm, eQ, eR, eS, cn, co, U, eT, eU, eV, eW, w, eX, cp, cq, eY int32
	var eZ, e0, cr, cs, P, ct, cu, cv, cw, e1, e2, e3, cx, cy, V, W int32
	var cz, cA, ai, aj, ak, e4, e5, e6, cB, cC, cD, cE, X, Y, Z, x int32
	var cF, cG, y, cH, aa, z, A, c, d, e, B, C, D, E, al, cI int32
	var cJ, F, f, g, G, am, cK, cL, cM, cN, cO, cP, e7, cQ, e8, e9 int32
	var aN, cR, an, fa, cS, cT, fb, fc, fd, fe, ff, fg, cU, aO int32
	_, _, _ = c4, eP, eX
	o = 0
	cV = m.G0
	b = cV - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	cW = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[478])))
	if aP == o {
		goto N
	}
	if aP == l0 {
		aO = o
		goto m
	}
	cX = m.G1
	cY = m.G6
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetString(m, cZ, cX+99590)
	a = m.M
	aO = -1
m:
	m.G0 = b + 272
	return aO
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
O:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[478]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[479]))) = ab
	p = 1
	if ab == 0 {
		aa = p
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
P:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[480]))) = aU
	if aU == 0 {
		aa = p
		goto f
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[481]))) = aW
	if aW == 0 {
		aa = p
		goto f
	}
	aX = 0
	ao = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[478])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[480])))
	c2 = m.Env.PyObject_SetAttrString(m, c0, ao+82552, c1)
	a = m.M
	if c2 < aX {
		z = aX
		A = p
		goto d
	}
	c3 = m.G7
	ap = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ap&-65536 == 51314688 {
		goto n
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ap) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ap)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq + 35951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 45249
	aZ = b + 64
	c4 = m.Env.PyOS_snprintf(m, aZ, int32(200), aq+66868, b+aY)
	a = m.M
	ar = 0
	c5 = m.Env.PyErr_WarnEx(m, ar, aZ, int32(1))
	a = m.M
	if ar <= c5 {
		goto n
	}
	z = ar
	A = 1
d:
	c = z
	d = 0
	e = A
a:
	B = c
	C = d
	D = 0
	E = e
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	F = B
	f = C
	g = D
	G = E
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	e7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[478])))
	if cQ == 0 {
		goto Q
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[479])))
	if F^1|base.B2i32(e9 == 0) != 0 {
		an = cQ
		goto R
	}
	aN = m.G1
	Fn12006(m, aN+35946, G, aN+2673)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[478])))
	if cR == 0 {
		goto b
	}
	an = cR
R:
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[478]))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[478])))
	if fg != 0 {
		goto S
	}
	cU = -1
T:
	aO = cU
	goto m
f:
	z = 0
	A = aa
	goto d
n:
	as = 0
	c6 = m.G1
	a0 = m.Env.PyTuple_New(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[482]))) = a0
	if a0 == as {
		z = as
		A = p
		goto d
	}
	at = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+102944, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[483]))) = a2
	if a2 == at {
		z = at
		A = p
		goto d
	}
	au = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+102944, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[484]))) = a4
	if a4 == au {
		z = au
		A = p
		goto d
	}
	av = 0
	ac = av
	aw = av
	ax = av
U:
	a5 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+665824+ac))))
	a6 = c7 & 31
	a7 = 0
	ad = m.Env.PyUnicode_DecodeUTF8(m, a5+665984+aw, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ad == a7 {
		ae = ad
		goto o
	}
	if uint32(ax) < 7 {
		ae = ad
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = c8
o:
	if ae != 0 {
		goto V
	}
	z = 0
	A = 1
	goto d
W:
	ba = m.G1
	bb = ba + 665984 + a8
	bc = m.Env.PyBytes_FromStringAndSize(m, bb, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[485]))) = bc
	ay = 1
	if bc == 0 {
		aa = ay
		goto f
	}
	da = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, bb+36, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[486]))) = bd
	if bd == 0 {
		aa = ay
		goto f
	}
	az = 92
X:
	af = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db+969076+az)))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		goto Y
	}
	be = az + 4
	if be == 248 {
		goto Z
	}
	az = be
	goto X
V:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9+969076+ac+92))) = ae
	a8 = aw + a6
	a9 = ax + 1
	if a9 != 37 {
		ac = ac + 4
		aw = a8
		ax = a9
		goto U
	}
	goto W
Z:
	de = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	bf = 1
	Q = m.Env.PyTuple_Pack(m, bf, b)
	a = m.M
	if Q == 0 {
		goto aa
	}
	bg = m.G1
	bh = Fn11998(m, 0, bg+855472, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[487]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		bk = bh
		goto ab
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj
	if bj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[487])))
	bk = dg
ab:
	if bk != 0 {
		goto p
	}
aa:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto p
	}
	c = bf
	d = af
	e = 1
	goto a
Y:
	c = 0
	d = af
	e = ay
	goto a
p:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		y = af
		goto c
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[488])))
	if dk == 0 {
		goto q
	}
	bl = 0
	aA = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[478])))
	dm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[489])))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[490])))
	do = m.Env.PyObject_SetAttr(m, dl, dm, dn)
	a = m.M
	if bl <= do {
		goto q
	}
	bm = 1
	B = bm
	C = 0
	D = bl
	E = bm
	goto i
c:
	cH = 1
	c = cH
	d = y
	e = cH
	goto a
q:
	aB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aB == 0 {
		y = af
		goto c
	}
	dp = m.G1
	dq = m.Env.PyDict_GetItemString(m, aB, dp+35951)
	a = m.M
	if dq != 0 {
		goto ad
	}
	bn = 0
	bo = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[478])))
	ds = m.Env.PyDict_SetItemString(m, aB, bo+35951, dr)
	a = m.M
	if ds < bn {
		y = bn
		goto c
	}
ad:
	h = m.G1
	aC = m.G9
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[491]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[492]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[493]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[494]))) = h + 969308
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[495]))) = h + 969296
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[496]))) = h + 969288
	bp = 0
	dt = Fn11999(m)
	a = m.M
	if dt < bp {
		y = bp
		goto c
	}
	aD = 0
	du = Fn12000(m)
	a = m.M
	if du < aD {
		y = aD
		goto c
	}
	H = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	q = Fn12001(m, b+64, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		y = aD
		goto c
	}
	bq = 0
	br = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[479])))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[503])))
	dD = m.Env.PyDict_SetItem(m, dB, dC, q)
	a = m.M
	if bq <= dD {
		goto ae
	}
	X = bq
	Y = 0
	Z = 1
	x = q
g:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	B = 1
	C = X
	D = Y
	E = Z
	goto i
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	aE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	bv = 1
	dF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[505])))
	dG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[506])))
	i = Fn12002(m, dF, b+64, dG, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		c = bv
		d = bu
		e = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	dH = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[504])))
	I = Fn12003(m, i, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	bx = 10
	if I == 0 {
		cC = bx
		cD = i
		goto t
	}
	by = 0
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[479])))
	dK = m.Env.PyDict_SetItem(m, dJ, bw, I)
	a = m.M
	if by <= dK {
		goto af
	}
	X = by
	Y = 0
	Z = bx
	x = i
	goto g
t:
	cE = 0
	X = cE
	Y = cE
	Z = cC
	x = cD
	goto g
af:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	ag = 1
	dM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[507])))
	dN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[508])))
	j = Fn12002(m, dM, b+64, dN, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j == 0 {
		c = ag
		d = bB
		e = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	dO = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[501])))
	J = Fn12003(m, j, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	bF = 11
	if J == 0 {
		cC = bF
		cD = j
		goto t
	}
	bG = 0
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[479])))
	dR = m.Env.PyDict_SetItem(m, dQ, bE, J)
	a = m.M
	if !(bG <= dR) {
		X = bG
		Y = 0
		Z = bF
		x = j
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12004(m, R, b+60, b+48, b+44)
	a = m.M
	bL = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[509])))
	aH = 0
	K = Fn12002(m, dT, b+64, aH, aH)
	a = m.M
	if K == aH {
		aI = aG
		goto y
	}
	dU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[497])))
	L = Fn12003(m, K, bM)
	a = m.M
	if L == 0 {
		aI = aG
		goto y
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[479])))
	dX = m.Env.PyDict_SetItem(m, dW, bM, L)
	a = m.M
	if 0 <= dX {
		goto ag
	}
	aI = L
y:
	Fn11996(m, K)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	Fn11996(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	bN = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if bN == N {
		bO = N
		goto ah
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = dY
ah:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.G3
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = Fn12005(m, bO, d2, d0)
	a = m.M
	if d3 != 0 {
		goto ai
	}
	cA = 14
aj:
	ai = N
	aj = 0
	ak = cA
z:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12008(m, R, e4, e5, e6)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cB == 0 {
		B = ag
		C = ai
		D = aj
		E = ak
		goto i
	}
	X = ai
	Y = aj
	Z = ak
	x = cB
	goto g
A:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[504])))
	k = Fn12009(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k != 0 {
		goto ak
	}
	c = ag
	d = 0
	e = 21
	goto a
ai:
	S = m.G1
	Fn12006(m, S+35951, 14, S+2673)
	a = m.M
	Fn12007(m, R, b+56, b+52, b+40)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	aJ = 19
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[509])))
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[510])))
	r = Fn12002(m, d8, b+64, d9, 1)
	a = m.M
	if r == 0 {
		cA = aJ
		goto aj
	}
	ea = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[497])))
	O = Fn12003(m, r, bT)
	a = m.M
	if O == 0 {
		ai = N
		aj = r
		ak = aJ
		goto z
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[479])))
	ed = m.Env.PyDict_SetItem(m, ec, bT, O)
	a = m.M
	if 0 <= ed {
		goto al
	}
	ai = O
	aj = r
	ak = aJ
	goto z
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11996(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11996(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11996(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	goto A
al:
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11996(m, ee)
	a = m.M
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11996(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11996(m, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12008(m, R, eh, ei, ej)
	a = m.M
	goto A
ak:
	em = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[498])))
	en = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b0 == 0 {
		goto am
	}
	eo = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, k, bZ)
	a = m.M
	s = eo
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s != 0 {
		goto ao
	}
	V = 1
	W = 21
h:
	cz = 0
	F = V
	f = cz
	g = cz
	G = W
	goto e
am:
	ep = m.Env.PyObject_GetAttr(m, k, bZ)
	a = m.M
	s = ep
	goto an
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	b3 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[479])))
	er = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[498])))
	es = m.Env.PyDict_SetItem(m, eq, er, s)
	a = m.M
	if !(aK <= es) {
		c = 1
		d = aK
		e = 21
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[504])))
	l = Fn12009(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	if l == 0 {
		V = 1
		W = 22
		goto h
	}
	ev = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[499])))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b7 == 0 {
		goto ap
	}
	ex = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	t = ex
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t != 0 {
		goto ar
	}
	c = 1
	d = 0
	e = 22
	goto a
ap:
	ey = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	t = ey
	goto aq
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	ca = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[479])))
	eA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[499])))
	eB = m.Env.PyDict_SetItem(m, ez, eA, t)
	a = m.M
	if !(aL <= eB) {
		F = 1
		f = 0
		g = aL
		G = 22
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[504])))
	n = Fn12009(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n != 0 {
		goto as
	}
	ci = 0
at:
	c = 1
	d = ci
	e = 23
	goto a
au:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	T = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[511])))
	eM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[512])))
	eN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[479])))
	eO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[513])))
	v = Fn12010(m, T+855440, eL, eM, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v != 0 {
		goto av
	}
	V = 1
	W = 26
	goto h
as:
	eE = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[502])))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ce == 0 {
		goto aw
	}
	eG = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, n, cd)
	a = m.M
	u = eG
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u != 0 {
		goto ay
	}
	V = 1
	W = 23
	goto h
aw:
	eH = m.Env.PyObject_GetAttr(m, n, cd)
	a = m.M
	u = eH
	goto ax
ay:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	ch = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[479])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[502])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, u)
	a = m.M
	if aM <= eK {
		goto au
	}
	ci = aM
	goto at
av:
	eP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cl = 0
	cm = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[479])))
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[511])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, v)
	a = m.M
	if !(cl <= eS) {
		c = 1
		d = cl
		e = 26
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	U = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[514])))
	eU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	eV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[479])))
	eW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[515])))
	w = Fn12010(m, U+855456, eT, eU, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	if w == 0 {
		V = 1
		W = 33
		goto h
	}
	eX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cp = 0
	cq = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[479])))
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[514])))
	e0 = m.Env.PyDict_SetItem(m, eY, eZ, w)
	a = m.M
	if !(cp <= e0) {
		c = 1
		d = cp
		e = 33
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	if P == 0 {
		ct = 1
		cu = 0
		F = ct
		f = cu
		g = cu
		G = ct
		goto e
	}
	cv = 0
	cw = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[479])))
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[516])))
	e3 = m.Env.PyDict_SetItem(m, e1, e2, P)
	a = m.M
	if e3 < cv {
		y = cv
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
Q:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb != 0 {
		goto b
	}
	fc = m.G1
	fd = m.G3
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+35946)
	a = m.M
	goto b
S:
	cU = 0
	goto T
}
