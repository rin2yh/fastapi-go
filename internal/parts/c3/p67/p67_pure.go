//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p66"
	"unsafe"
)

func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br + 73096
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br + 104833
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+104287, b+48)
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
	Fn868(m, dA+73053, 109, dA+2649)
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
	hi = m.G32
	if dB == hi {
		goto aW
	}
	hj = m.G31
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
	hm = m.G32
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
	iG = m.G21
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
	N = Fn878(m, aK, fV, fU)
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
	Fn868(m, dp+73053, 137, dp+2649)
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
	g6 = m.G9
	dk = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dk {
		goto a7
	}
	g7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(g7))) = dk + 1
a7:
	g8 = m.G9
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
	he = m.G9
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
	gT = Fn1009(m, l3, l1+l2<<2, b+112, b+144, l2, b1, gS+73096)
	a = m.M
	if gT < 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c3 != 0 {
		b3 = c3
		goto bb
	}
	gU = m.G9
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c4 {
		goto bc
	}
	gV = m.G9
	*(*int32)(unsafe.Add(a, uint32(gV))) = c4 + 1
bc:
	c5 = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 73096
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 104833
	g3 = m.G12
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bo+104287, b+80)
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
	Fn868(m, gi+73053, cY, gi+2649)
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
	Fn868(m, fJ+73053, ai, fJ+2649)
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
	hE = m.G21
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
	d = Fn878(m, aB, eg, ef)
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
	hx = m.G21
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
	h = Fn878(m, az, d1, d0)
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
	ho = m.G23
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = Fn893(m, dM, hp)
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
	ht = m.G16
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dT, hu)
	a = m.M
	if hv == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dU = Fn871(m, cj)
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
	hA = m.G16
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
	ea = Fn871(m, cn)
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
	hF = m.G9
	if z == hF {
		goto av
	}
	hG = m.G10
	if z == hG {
		goto av
	}
	hH = m.G5
	if z != hH {
		goto bE
	}
av:
	hI = m.G9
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
	hM = m.G9
	if A == hM {
		goto ax
	}
	hN = m.G10
	if A == hN {
		goto ax
	}
	hO = m.G5
	if A != hO {
		goto bG
	}
ax:
	hP = m.G9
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
	h1 = m.G21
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
	iv = Fn1018(m)
	a = m.M
	if iv != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	iw = m.G1
	ix = m.G22
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, iw+45284, b+32)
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
	hX = m.G16
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, eB, hY)
	a = m.M
	if hZ == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	eC = Fn871(m, cr)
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
	h3 = m.G31
	if eU == h3 {
		goto bX
	}
	h4 = m.G32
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
	bF = Fn1017(m, il+878576, g, E)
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
	cB = ie + 21920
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
	h8 = m.G22
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, h7+104371, b)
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
	e4 = 21920
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + e4
	ib = m.G22
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, e3+45284, b+16)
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
	e4 = 104833
	goto b9
b3:
	ih = m.G1
	ag = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		cA = 1
		cB = ih + 104833
		cC = 0
		goto X
	}
	ii = m.G1
	aI = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aI == 0 {
		cA = 2
		cB = ii + 21920
		cC = ag
		goto X
	}
	fh = 0
	ij = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ik = Fn1016(m, ij, 3)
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
		io = Fn872(m, d, i)
		a = m.M
		ah = io
		goto aQ
	}
cb:
	ip = Fn873(m, d, i)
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
	iC = m.G16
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
	fP = Fn871(m, cF)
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
func Fn1792(m *base.Module) int32 {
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
	av = Fn1818(m, b+252, b+256, bK, bL, bM, c)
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
	aw = Fn1818(m, b+248, b+256, bP, bQ, bR, c)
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
	ax = Fn1818(m, b+244, b+256, bV, bW, bX, c)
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
	ay = Fn1818(m, b+240, b+256, b4, b5, b6, c)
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
	az = Fn1818(m, b+236, b+256, cb, cc, cd, c)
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
	aA = Fn1818(m, b+232, b+256, ch, ci, cj, c)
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
	aB = Fn1818(m, b+228, b+256, cn, co, cp, c)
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
	aC = Fn1818(m, b+224, b+256, cs, ct, cu, c)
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
	aD = Fn1818(m, b+220, b+256, cy, cz, cA, c)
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
	aE = Fn1818(m, b+216, b+256, cI, cJ, cK, c)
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
	aF = Fn1818(m, b+212, b+256, cO, cP, cQ, c)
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
	aG = Fn1818(m, b+208, b+256, cT, cU, cV, c)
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
	aH = Fn1818(m, b+204, b+256, c0, c1, c2, c)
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
	aI = Fn1818(m, b+200, b+256, c6, c7, c8, c)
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
	aJ = Fn1818(m, b+196, b+256, dc, dd, de, c)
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
	aL = Fn1818(m, b+192, b+256, dg, dh, di, c)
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
	aM = Fn1818(m, b+188, b+256, dl, dm, dn, c)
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
	aN = Fn1818(m, b+184, b+256, dt, du, dv, c)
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
	aO = Fn1818(m, b+180, b+256, dB, dC, dD, c)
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
	aP = Fn1818(m, b+176, b+256, dG, dH, dI, c)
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
	aQ = Fn1818(m, b+172, b+256, d5, d4, d3, c)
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
	aR = Fn1818(m, b+168, b+256, eb, ec, ed, c)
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
	aT = Fn1818(m, b+164, b+256, eg, eh, ei, c)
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
	aU = Fn1818(m, b+160, b+256, em, en, eo, c)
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
	aV = Fn1818(m, b+156, b+256, eu, ev, ew, c)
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
	aW = Fn1818(m, b+152, b+256, ez, eA, eB, c)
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
	aY = Fn1818(m, b+148, b+256, eH, eI, eJ, c)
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
	aZ = Fn1818(m, b+144, b+256, eM, eN, eO, c)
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
	a1 = Fn1818(m, b+140, b+256, eS, eT, eU, c)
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
	a2 = Fn1818(m, b+136, b+256, eX, eY, eZ, c)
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
	a3 = Fn1818(m, b+132, b+256, e2, e3, e4, c)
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
	a4 = Fn1818(m, b+128, b+256, e8, e9, fa, c)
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
	a5 = Fn1818(m, b+124, b+256, ff, fg, fh, c)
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
	a6 = Fn1818(m, b+120, b+256, fm, fn, fo, c)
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
	a7 = Fn1818(m, b+116, b+256, fr, fs, ft, c)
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
	a8 = Fn1818(m, b+112, b+256, fw, fx, fy, c)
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
	a9 = Fn1818(m, b+108, b+256, fC, fD, fE, c)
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
	bb = Fn1818(m, b+104, b+256, fH, fI, fJ, c)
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
	bc = Fn1818(m, b+100, b+256, fN, fO, fP, c)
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
	bd = Fn1818(m, b+96, b+256, fT, fU, fV, c)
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
	be = Fn1818(m, b+92, b+256, fY, fZ, f0, c)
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
	bf = Fn1818(m, b+88, b+256, f3, f4, f5, c)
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
	bg = Fn1818(m, b+84, b+256, ga, gb, gc, c)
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
	bh = Fn1818(m, b+80, b+256, gg, gh, gi, c)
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
	bi = Fn1818(m, b+76, b+256, gm, gn, gp, c)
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
	bj = Fn1818(m, b+72, b+256, gu, gv, gw, c)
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
	bk = Fn1818(m, b+68, b+256, gG, gF, gE, c)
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
	bl = Fn1818(m, b+64, b+256, gO, gP, gQ, c)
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
	bm = Fn1818(m, b+60, b+256, gU, gV, gW, c)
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
	bn = Fn1818(m, b+56, b+256, g0, g1, g2, c)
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
	bo = Fn1818(m, b+52, b+256, g5, g6, g7, c)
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
	bp = Fn1818(m, b+48, b+256, ha, hb, hc, c)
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
	bq = Fn1818(m, b+44, b+256, hh, hi, hj, c)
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
	br = Fn1818(m, b+40, b+256, ho, hp, hq, c)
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
	bs = Fn1818(m, b+36, b+256, hv, hw, hx, c)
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
	bt = Fn1818(m, b+32, b+256, hz, hA, hB, c)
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
	bu = Fn1818(m, b+28, b+256, hE, hF, hG, c)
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
	bv = Fn1818(m, b+24, b+256, hJ, hK, hL, c)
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
	bw = Fn1818(m, b+20, b+256, hR, hS, hT, c)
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
	bx = Fn1818(m, b+16, b+256, hX, hY, hZ, c)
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
	by = Fn1818(m, b+12, b+256, h4, h5, h6, c)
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
	bA = Fn1818(m, b+8, b+256, ih, ii, ij, c)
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
	bB = Fn1818(m, b+4, b+256, ir, is, it, c)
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
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	je = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[350])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 26888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 21920
	hr = m.G12
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, bj+104287, b)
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
	Fn3622(m, hn+26881, 971, hn+2194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 26888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 21920
	jb = m.G12
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, co+104287, b+32)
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
	hB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[353])))
	R = Fn3604(m, hD, b+80, 2)
	a = m.M
	if R != 0 {
		goto aX
	}
	dI = m.G1
	Fn3622(m, dI+26881, 972, dI+2194)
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
	hv = Fn3708(m, l3, dw, b+80, b+56, l2, bi, hu+26888, dE)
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
	hq = Fn3708(m, l3, dw, b+80, b+56, l2, bi, hp+26888, dA)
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
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[352])))
	dK = 0
	hF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[351])))
	g = Fn3605(m, R, hF)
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
	d = Fn3605(m, R, hE)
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
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[355])))
	aO = Fn3604(m, hH, b+80, 1)
	a = m.M
	if aO != 0 {
		goto a8
	}
	f6 = 973
	f7 = 0
a9:
	f8 = m.G1
	Fn3622(m, f8+26881, f6, f8+2194)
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
	Fn3622(m, gQ+26881, ds, gQ+2194)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[354])))
	c = Fn3605(m, aO, hJ)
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
	hL = m.G21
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
	f = Fn3608(m, S, bk, bl)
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
		Fn3622(m, d2+26881, 976, d2+2194)
		a = m.M
		ga = 0
		gb = d1
		gc = c
		gd = f
		goto ba
	}
	d3 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[356])))
	cF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[357])))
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
	hS = m.G21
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
	s = Fn3608(m, aX, eb, ec)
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
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, d5, hP)
	a = m.M
	if hQ == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn3625(m, cF)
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
	hU = m.G32
	if ei == hU {
		goto bn
	}
	hV = m.G31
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
	hZ = m.G32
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
	i1 = m.G31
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
	i4 = m.Env.Py_EnterRecursiveCall(m, i3+11065)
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
	Fn3622(m, fI+26881, bJ, fI+2194)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[358])))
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
	h5 = m.G21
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
	n = Fn3608(m, U, bs, br)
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
	h1 = m.G23
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = Fn3644(m, et, h2)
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
	h7 = m.G21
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
	j = Fn3608(m, V, bu, bt)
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
	h9 = m.G21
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
	l = Fn3608(m, W, bx, bw)
	a = m.M
	Fn3595(m, a6)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[359])))
	eZ = b + 84
	i = Fn3608(m, ib, eZ, -2147483647)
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
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[360])))
	k = Fn3608(m, id, eZ, -2147483647)
	a = m.M
	if k == 0 {
		bI = e0
		bJ = 982
		bK = i
		goto l
	}
	aQ = Fn3750(m, n, f)
	a = m.M
	if aQ == 0 {
		goto au
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[361])))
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
	ih = m.G27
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
	ii = m.G28
	if cV != ii {
		goto bV
	}
	ij = m.G28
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
	im = m.G29
	if cV == im {
		in = m.G29
		io = *(*int32)(unsafe.Add(a, uint32(in)+44))
		ip = m.T0[io].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		by = ip
		goto aA
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[362])))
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
	ix = m.G27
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
	iy = m.G28
	if cZ != iy {
		goto bZ
	}
	iz = m.G28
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
	iC = m.G29
	if cZ == iC {
		iD = m.G29
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bz = iF
		goto aC
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[362])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[362])))
	iM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	iN = m.G27
	if iM == iN {
		O = bB
		goto aD
	}
	fa = Fn3731(m, bB, iL)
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
	iO = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[364])))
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
	a8 = Fn3732(m, b+80, 6, iQ+iR+iS+iT+13, fd<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fd)>>(uint(bE)%32))&bF|(fc<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fc)>>(uint(bE)%32))&bF)|(fe<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fe)>>(uint(bE)%32))&bF)|(ff<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(ff)>>(uint(bE)%32))&bF))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	bG = Fn3608(m, iV, b+76, -2147483647)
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[366])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	bH = Fn3608(m, iZ, b+76, -2147483647)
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
	i7 = m.G19
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+43629)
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
func Fn3964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, gz, b, cE, bj, cF, bN, cG, bO, cH, bP, cI, gA, gB, bQ, cJ int32
	var bR, cK, bS, cL, bk, gC, gD, gE, gF, gG, cM, cN, bT, bU, gH, bV int32
	var bW, ah, ai, gI, gJ, gK, gL, cO, cP, O, k, gM, bX, gN, az, cQ int32
	var cR, gO, gP, gQ, cS, D, gR, cT, gS, cU, gT, gU, t, aj, cV, cW int32
	var gV, cX, gW, cY, gX, gY, P, aA, cZ, bY, gZ, c0, bZ, c1, aB, g0 int32
	var aC, c2, c3, c4, c5, g1, g2, b0, b1, c6, c7, c8, c9, ak, da, aD int32
	var db, f, dc, dd, de, df, dg, dh, di, dj, dk, Q, g3, dl, g4, dm int32
	var g5, g6, R, dn, do, dp, dq, dr, ds, dt, du, g7, dv, g8, dw, g9 int32
	var ha, n, dx, hb, hc, dy, b2, hd, dz, dA, he, hf, hg, hh, hi, hj int32
	var hk, hl, dB, hm, hn, ho, hp, hq, dC, dD, hr, e, bl, dE, dF, dG int32
	var hs, ht, hu, dH, b3, dI, dJ, dK, dL, hv, hw, hx, hy, hz, hA, dM int32
	var b4, dN, hB, aE, hC, bm, b5, dO, o, dP, al, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, hD, b6, E, dZ, aF, d, hE, d0, hF, d1, hG, hH int32
	var p, d2, hI, hJ, d3, b7, hK, d4, d5, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, d6, d7, hT, u, d8, d9, s, b8, b9, ca, bn, bo, bp, bq, ea int32
	var eb, ec, ed, cb, cc, am, ee, ef, eg, eh, ei, ej, cd, ek, hU, ce int32
	var F, el, aG, c, em, hV, cf, hW, aH, en, eo, hX, hY, hZ, ep, G int32
	var h0, eq, h1, er, h2, h3, q, es, et, cg, ch, eu, ci, h4, cj, ev int32
	var ew, aI, h5, r, ex, ey, ez, h, h6, h7, h8, eA, eB, h9, eC, eD int32
	var ia, ib, ic, eE, id, eF, eG, ie, ig, ih, ii, j, eH, eI, eJ, ck int32
	var cl, ij, eK, aJ, ik, an, eL, eM, eN, eO, aK, eP, eQ, eR, eS, eT int32
	var il, im, cm, cn, eU, eV, eW, eX, eY, ao, eZ, aL, g, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, co, in, e9, fa, aM, io, S, fb, fc, ip int32
	var fd, iq, fe, ir, is, T, ff, v, cp, fg, fh, fi, fj, fk, fl, i int32
	var it, iu, iv, fm, fn, iw, fo, fp, ix, iy, iz, fq, iA, fr, fs, iB int32
	var iC, iD, iE, l, ft, fu, fv, cq, iF, fw, fx, fy, aN, iG, ap, fz int32
	var fA, fB, fC, br, fD, fE, fF, fG, fH, fI, H, aO, aP, fJ, fK, fL int32
	var aq, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, fM, cr, cs, ct, cu int32
	var bs, bt, bu, iR, iS, iT, iU, iV, U, V, W, X, Y, Z, I, fN int32
	var fO, ar, as, at, au, fP, cv, cw, av, aw, ax, ay, fQ, cx, cy, bv int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, aa, ab, ac, ad, ae, af, ag, w, x, y, z, A, B, C int32
	var f1, f2, aY, aZ, a0, a1, a2, a3, bw, bx, by, bz, bA, bB, f3, f4 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, f5, f6, be, bf, bg, bC int32
	var f7, cz, f8, f9, iW, cA, bD, cB, bE, bF, ga, J, K, L, gb, gc int32
	var gd, ge, N, bG, gf, gg, bH, gh, gi, bI, gj, gk, bh, bJ, iX, iY int32
	var iZ, bK, gl, gm, bL, gn, gp, bM, gq, gr, gs, bi int32
	var i0, i1, i2, i3, gt, gu, i4, i5, gv, cC, gw, i6, i7, gx, gy int64
	var i8, i9 float64
	_, _, _, _, _, _ = gE, hq, iL, iQ, iV, iZ
	cD = 0
	gz = m.G0
	b = gz - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	cE = m.G1
	i0 = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i1
	if l3 == cD {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto k
	}
	if bj == 0 {
		goto P
	}
	cF = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk + 22058
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk + 21920
	gC = m.G12
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bk+104287, b+64)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bL == 0 {
		goto v
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gn {
		goto v
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM == 0 {
		goto w
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gq {
		goto w
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gr
	if gr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
w:
	gs = m.G1
	Fn3858(m, gs+22045, 174, gs+2595)
	a = m.M
	bi = 0
m:
	m.G0 = b + 160
	return bi
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK == 0 {
		goto l
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gl {
		goto l
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gm
	if gm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ + 22058
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ + 21920
	iX = m.G12
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bJ+104287, b+96)
	a = m.M
	goto k
aU:
	bh = ai + 2
	goto h
aV:
	bh = ai + 3
	goto h
aW:
	bh = l2 + bU
	goto h
n:
	cP = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+148))
	k = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[369])))
	bX = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[370])))
	gN = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bX, gN)
	a = m.M
	if az == 0 {
		goto aX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cQ {
		D = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ + 1
	D = az
S:
	gR = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[371])))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cU == 0 {
		goto aY
	}
	gT = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, D, cT)
	a = m.M
	t = gT
aZ:
	if t != 0 {
		goto a0
	}
	aj = 0
	aQ = D
	aR = aj
	aS = aj
	aT = aj
	aU = aj
	aV = aj
	aW = 175
	aX = aj
T:
	fR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fR {
		aa = aR
		ab = aS
		ac = aT
		ad = aU
		ae = aV
		af = aW
		ag = aX
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fS
	if fS != 0 {
		aa = aR
		ab = aS
		ac = aT
		ad = aU
		ae = aV
		af = aW
		ag = aX
		goto i
	}
	fT = aQ
	fU = aR
	fV = aS
	fW = aU
	fX = aV
	fY = aT
	fZ = aW
	f0 = aX
a1:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	aa = fU
	ab = fV
	ac = fY
	ad = fW
	ae = fX
	af = fZ
	ag = f0
i:
	if ab == 0 {
		aY = aa
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		goto x
	}
	w = aa
	x = ab
	y = ac
	z = ad
	A = ae
	B = af
	C = ag
a:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		aY = w
		aZ = y
		a0 = z
		a1 = A
		a2 = B
		a3 = C
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		aY = w
		aZ = y
		a0 = z
		a1 = A
		a2 = B
		a3 = C
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aY = w
	aZ = y
	a0 = z
	a1 = A
	a2 = B
	a3 = C
x:
	if aZ == 0 {
		a4 = aY
		a5 = a0
		a6 = a1
		a7 = a2
		a8 = a3
		goto y
	}
	bw = aY
	bx = aZ
	by = a0
	bz = a1
	bA = a2
	bB = a3
a2:
	f3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f3 {
		a4 = bw
		a5 = by
		a6 = bz
		a7 = bA
		a8 = bB
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4
	if f4 != 0 {
		a4 = bw
		a5 = by
		a6 = bz
		a7 = bA
		a8 = bB
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	a4 = bw
	a5 = by
	a6 = bz
	a7 = bA
	a8 = bB
y:
	if a8 == 0 {
		be = a4
		bf = a5
		bg = a6
		bC = a7
		goto z
	}
	a9 = a4
	ba = a5
	bb = a6
	bc = a7
	bd = a8
U:
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f5 {
		be = a9
		bf = ba
		bg = bb
		bC = bc
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f6
	if f6 != 0 {
		be = a9
		bf = ba
		bg = bb
		bC = bc
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	be = a9
	bf = ba
	bg = bb
	bC = bc
z:
	f7 = m.G1
	Fn3858(m, f7+22045, bC, f7+2595)
	a = m.M
	if be == 0 {
		goto a3
	}
	cz = be
	f8 = bf
	f9 = bg
a4:
	iW = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	bD = 0
	cB = iW
	bE = f8
	bF = f9
a5:
	if 1073741823 < cB {
		J = bD
		K = bE
		L = bF
		goto o
	}
	ga = cB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga
	if ga != 0 {
		J = bD
		K = bE
		L = bF
		goto o
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	J = bD
	K = bE
	L = bF
o:
	if K == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	if L == 0 {
		N = J
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		N = J
		goto p
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		N = J
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	N = J
p:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG == 0 {
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto B
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
B:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bH == 0 {
		goto C
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		goto C
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
C:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == 0 {
		bi = N
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gj {
		bi = N
		goto m
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk
	if gk != 0 {
		bi = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bi = N
	goto m
V:
	cM = 3
	cN = l2 & cM
	if cN == cM {
		bW = l2
		goto a6
	}
	bT = b + 144 + l2<<2
	bU = 0
a7:
	gH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gH == 0 {
		goto aW
	}
	bV = bU + 1
	if cN^bV != 3 {
		bT = bT + 4
		bU = bV
		goto a7
	}
	bW = l2 + bV
a6:
	if uint32(l2) < 3 {
		goto n
	}
	ah = b + 144 + bW<<2
	ai = bW
a8:
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gI == 0 {
		bh = ai
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gJ != 0 {
		goto a9
	}
	bh = ai + 1
	goto h
aR:
	gF = m.G1
	gG = Fn3913(m, l3, cF, b+128, b+144, l2, bj, gF+22058)
	a = m.M
	if gG < 0 {
		goto k
	}
	goto V
P:
	if l2 != 3 {
		goto aT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cL + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	goto n
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cI + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	gA = m.G1
	gB = Fn3913(m, l3, cF, b+128, b+144, l2, bj, gA+22058)
	a = m.M
	if gB < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto V
R:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cH + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bO
	goto Q
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cG {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cG + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	goto R
a9:
	gK = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if gK == 0 {
		goto aU
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if gL == 0 {
		goto aV
	}
	cO = ai + 4
	if cO != 3 {
		ah = ah + 16
		ai = cO
		goto a8
	}
	goto n
a3:
	J = 0
	K = bf
	L = bg
	goto o
D:
	bv = 0
	aQ = P
	aR = cx
	aS = t
	aT = bv
	aU = bv
	aV = bv
	aW = cy
	aX = bv
	goto T
d:
	fQ = m.G1
	Fn3858(m, fQ+22045, aw, fQ+2595)
	a = m.M
	cz = av
	f8 = ax
	f9 = ay
	goto a4
E:
	av = f
	aw = cv
	ax = cw
	ay = 0
	goto d
e:
	fP = 0
	w = f
	x = ar
	y = fP
	z = as
	A = fP
	B = at
	C = au
	goto a
F:
	av = f
	aw = 179
	ax = d
	ay = c
	goto d
f:
	fN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fN {
		goto W
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fO
	if fO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if U == 0 {
		aa = V
		ab = W
		ac = X
		ad = d
		ae = c
		af = Y
		ag = Z
		goto i
	}
	aQ = U
	aR = V
	aS = W
	aT = X
	aU = d
	aV = c
	aW = Y
	aX = Z
	goto T
q:
	iR = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iR
	iS = m.G1
	iT = m.G12
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+61493, b+16)
	a = m.M
	U = 0
	V = f
	W = 0
	X = bs
	Y = 179
	Z = bt
	I = q
	goto f
G:
	U = ev
	V = f
	W = 0
	X = ct
	Y = cj
	Z = cu
	I = q
	goto f
H:
	ct = cs
	cu = 0
	goto G
X:
	cs = 0
	goto H
Y:
	cr = 0
	U = cr
	V = g
	W = cr
	X = cr
	Y = 180
	Z = v
	I = fM
	goto f
Z:
	iM = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = m.G1
	iO = m.G12
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, iN+61493, b+48)
	a = m.M
	w = g
	x = l
	y = 0
	z = d
	A = c
	B = 180
	C = v
	goto a
aa:
	iH = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iH
	iI = m.G1
	iJ = m.G12
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, iI+61493, b+32)
	a = m.M
	av = g
	aw = 180
	ax = d
	ay = c
	goto d
bg:
	fL = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fL
	aq = 0
	if fL != 0 {
		aa = f
		ab = bo
		ac = aq
		ad = bp
		ae = aq
		af = bq
		ag = aq
		goto i
	}
	fT = bn
	fU = f
	fV = bo
	fW = bp
	fX = aq
	fY = aq
	fZ = bq
	f0 = aq
	goto a1
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fJ {
		J = H
		K = aO
		L = aP
		goto o
	}
	fK = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = fK
	cA = H
	bD = H
	cB = fK
	bE = aO
	bF = aP
	goto a5
bh:
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ec {
		goto ab
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	if ed != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cb = 178
	cc = 0
	am = m.Env.PyLong_FromLong(m, cc)
	a = m.M
	if am == cc {
		ar = s
		as = d
		at = cb
		au = cc
		goto e
	}
	ee = 0
	ef = Fn3965(m, s, am)
	a = m.M
	if ee <= ef {
		goto bi
	}
	w = f
	x = s
	y = am
	z = d
	A = 0
	B = cb
	C = ee
	goto a
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ea <= 1073741823 {
		goto bg
	}
	eb = 0
	aa = f
	ab = bo
	ac = eb
	ad = bp
	ae = 0
	af = bq
	ag = eb
	goto i
I:
	bn = b8
	bo = 0
	bp = b9
	bq = ca
	goto ac
g:
	bl = 177
	if e != 0 {
		goto bj
	}
	dE = 0
	ar = n
	as = dE
	at = bl
	au = dE
	goto e
bk:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dz != 0 {
		goto bl
	}
	dD = dC
bm:
	hr = m.Env.PyLong_FromLong(m, dD+-3)
	a = m.M
	e = hr
	goto g
ad:
	hm = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = m.G1
	ho = m.G12
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+61493, b)
	a = m.M
	cx = 0
	cy = 175
	goto D
J:
	dB = m.G1
	Fn3858(m, dB+22045, 175, dB+2595)
	a = m.M
	N = 0
	goto p
aX:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bn
	}
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, cR, gP)
	a = m.M
	if gQ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cS = Fn3865(m, bX)
	a = m.M
	if cS == 0 {
		goto J
	}
	D = cS
	goto S
aY:
	gU = m.Env.PyObject_GetAttr(m, D, cT)
	a = m.M
	t = gU
	goto aZ
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	gV = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[372])))
	gW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cY == 0 {
		goto bo
	}
	gX = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, k, cX)
	a = m.M
	P = gX
bp:
	if P != 0 {
		goto bq
	}
	aA = 0
	w = aA
	x = t
	y = aA
	z = aA
	A = aA
	B = 175
	C = aA
	goto a
bo:
	gY = m.Env.PyObject_GetAttr(m, k, cX)
	a = m.M
	P = gY
	goto bp
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	if bY == 0 {
		goto ad
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gZ == 0 {
		goto ad
	}
	c0 = 175
	bZ = 0
	c1 = m.G5
	aB = m.Env.PySlice_New(m, c1, P, c1)
	a = m.M
	if aB == bZ {
		cx = bZ
		cy = c0
		goto D
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aC = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, O, aB)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	if aC == 0 {
		cx = bZ
		cy = c0
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	g1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g2 = m.G21
	if g1 == g2 {
		goto br
	}
	ak = 0
	da = b + 132
	aD = t
	db = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	f = Fn3857(m, aD, da, db)
	a = m.M
	if ak == 0 {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	if f == 0 {
		goto J
	}
	di = 176
	dj = 0
	dk = m.Env.PyObject_Size(m, f)
	a = m.M
	if dk == -1 {
		cv = di
		cw = dj
		goto E
	}
	Q = m.Env.PyLong_FromSsize_t(m, dk)
	a = m.M
	if Q == 0 {
		cv = di
		cw = dj
		goto E
	}
	g3 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[372])))
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dm == 0 {
		goto bt
	}
	g5 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, k, dl)
	a = m.M
	R = g5
bu:
	dn = 176
	if R != 0 {
		goto bv
	}
	b8 = Q
	b9 = 0
	ca = dn
	goto I
br:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c7 + 1
bx:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	ak = b1
	da = b + 128
	aD = b0
	db = 2
	goto bs
bt:
	g6 = m.Env.PyObject_GetAttr(m, k, dl)
	a = m.M
	R = g6
	goto bu
bv:
	do = 0
	dp = Fn3953(m, Q, R)
	a = m.M
	if dp < do {
		bn = Q
		bo = R
		bp = do
		bq = dn
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	if dp == 0 {
		du = 0
		H = f
		aO = du
		aP = du
		goto r
	}
	g7 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[372])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dw == 0 {
		goto by
	}
	g9 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, k, dv)
	a = m.M
	n = g9
bz:
	if n != 0 {
		goto bA
	}
	cv = 177
	cw = 0
	goto E
by:
	ha = m.Env.PyObject_GetAttr(m, k, dv)
	a = m.M
	n = ha
	goto bz
bA:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hb = m.G28
	hc = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[373])))
	if dx != hb {
		goto bB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if b2&1 == 0 {
		goto bC
	}
	hd = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	e = hd
	goto g
bB:
	hj = m.G29
	if dx != hj {
		goto bD
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_add(i8, float64(-3)))
	a = m.M
	e = hk
	goto g
bC:
	dz = b2 & 2
	dA = int32(uint32(b2) >> 3)
	if dA == 1 {
		goto bk
	}
	if dA != 2 {
		goto bE
	}
	i2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	gt = i2<<30 | i3
	if dz != 0 {
		goto bF
	}
	gu = gt
bG:
	he = m.Env.PyLong_FromLongLong(m, gu+-3)
	a = m.M
	e = he
	goto g
bE:
	hf = m.G28
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, n, dy)
	a = m.M
	e = hi
	goto g
bF:
	gu = 0 - gt
	goto bG
bD:
	hl = m.Env.PyNumber_Subtract(m, n, dy)
	a = m.M
	e = hl
	goto g
bl:
	dD = 0 - dC
	goto bm
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	hs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ht = m.G28
	hu = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[374])))
	if hs != ht {
		goto bH
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b3&1 == 0 {
		goto bI
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	if dI <= 1073741823 {
		goto bJ
	}
	o = e
L:
	dP = 0
	al = m.Env.PyLong_FromLong(m, dP)
	a = m.M
	if al != 0 {
		goto bK
	}
	ar = o
	as = dP
	at = bl
	au = 0
	goto e
an:
	if 1073741823 < b5 {
		o = bm
		goto L
	}
	dO = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		o = bm
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = bm
	goto L
s:
	if aE != 0 {
		goto bL
	}
	b8 = e
	b9 = 0
	ca = 177
	goto I
bM:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dK != 0 {
		goto bN
	}
	b4 = dM
bO:
	dN = base.I32_div_s(b4, int32(2))
	hB = m.Env.PyLong_FromLong(m, dN-base.B2i32(b4 < dN<<1))
	a = m.M
	aE = hB
	goto s
bH:
	hA = m.Env.PyNumber_FloorDivide(m, e, dH)
	a = m.M
	aE = hA
	goto s
bI:
	dK = b3 & 2
	dL = int32(uint32(b3) >> 3)
	if dL == 1 {
		goto bM
	}
	if dL != 2 {
		goto bP
	}
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	i5 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gv = i4<<30 | i5
	if dK != 0 {
		goto bQ
	}
	cC = gv
bR:
	gw = base.I64_div_s(cC, int64(2))
	hv = m.Env.PyLong_FromLongLong(m, gw-base.I64_extend_i32_u(base.B2i32(cC < gw<<1)))
	a = m.M
	aE = hv
	goto s
bJ:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	bm = e
	b5 = dJ
	goto an
bP:
	hw = m.G28
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+48))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+116))
	hz = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, dH)
	a = m.M
	aE = hz
	goto s
bQ:
	cC = 0 - gv
	goto bR
bN:
	b4 = 0 - dM
	goto bO
bL:
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = aE
	b5 = hC
	goto an
bK:
	dQ = 0
	dR = Fn3965(m, o, al)
	a = m.M
	if !(dQ <= dR) {
		dS = 0
		w = f
		x = o
		y = al
		z = dQ
		A = dS
		B = bl
		C = dS
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dT {
		goto ao
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dU
	if dU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	if dR == 0 {
		goto bS
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if dV <= 1073741823 {
		goto bT
	}
	d = o
t:
	hE = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[372])))
	hF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if d1 == 0 {
		goto bU
	}
	hG = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, k, d0)
	a = m.M
	p = hG
bV:
	if p != 0 {
		goto bW
	}
	av = f
	aw = 178
	ax = d
	ay = 0
	goto d
ap:
	if 1073741823 < b6 {
		goto aq
	}
	dZ = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		d = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
	if aF == 1073741823 {
		d = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	if aF != 0 {
		d = E
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = E
	goto t
bS:
	dX = 0
	dY = m.Env.PyLong_FromLong(m, dX)
	a = m.M
	if dY != 0 {
		goto bX
	}
	ar = o
	as = 0
	at = bl
	au = dX
	goto e
bT:
	dW = dV + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	b6 = dW
	E = o
	goto ap
bX:
	hD = *(*int32)(unsafe.Add(a, uint32(o)))
	b6 = hD
	E = dY
	goto ap
bU:
	hH = m.Env.PyObject_GetAttr(m, k, d0)
	a = m.M
	p = hH
	goto bV
bW:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hI = m.G28
	hJ = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[373])))
	if d2 != hI {
		goto bY
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b7&1 == 0 {
		goto bZ
	}
	hK = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	u = hK
j:
	if u != 0 {
		goto b0
	}
	ar = p
	as = d
	at = 178
	au = 0
	goto e
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d4 != 0 {
		goto b2
	}
	d7 = d6
b3:
	hT = m.Env.PyLong_FromLong(m, d7+-3)
	a = m.M
	u = hT
	goto j
bY:
	hQ = m.G29
	if d2 != hQ {
		goto b4
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	hR = m.Env.PyFloat_FromDouble(m, base.F64_add(i9, float64(-3)))
	a = m.M
	u = hR
	goto j
bZ:
	d4 = b7 & 2
	d5 = int32(uint32(b7) >> 3)
	if d5 == 1 {
		goto b1
	}
	if d5 != 2 {
		goto b5
	}
	i6 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	gx = i6<<30 | i7
	if d4 != 0 {
		goto b6
	}
	gy = gx
b7:
	hL = m.Env.PyLong_FromLongLong(m, gy+-3)
	a = m.M
	u = hL
	goto j
b5:
	hM = m.G28
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	hP = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, p, d3)
	a = m.M
	u = hP
	goto j
b6:
	gy = 0 - gx
	goto b7
b4:
	hS = m.Env.PyNumber_Subtract(m, p, d3)
	a = m.M
	u = hS
	goto j
b2:
	d7 = 0 - d6
	goto b3
b0:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d8 {
		goto ar
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d9
	if d9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	s = Fn3943(m, u, d)
	a = m.M
	if s != 0 {
		goto bh
	}
	b8 = u
	b9 = d
	ca = 178
	goto I
bi:
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto as
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eh
	if eh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	if ef == 0 {
		goto b8
	}
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if ei <= 1073741823 {
		goto b9
	}
	c = s
u:
	em = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[369])))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[370])))
	hW = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hV, cf, hW)
	a = m.M
	if aH == 0 {
		goto ca
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		G = aH
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	G = aH
at:
	h0 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[371])))
	h1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	er = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if er == 0 {
		goto cb
	}
	h2 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, G, eq)
	a = m.M
	q = h2
cc:
	if q != 0 {
		goto cd
	}
	bw = f
	bx = G
	by = d
	bz = c
	bA = 179
	bB = 0
	goto a2
au:
	if 1073741823 < ce {
		goto av
	}
	el = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		c = F
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	if aG == 1073741823 {
		c = F
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		c = F
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = F
	goto u
b8:
	cd = 0
	ek = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	if ek == cd {
		ar = s
		as = d
		at = cb
		au = cd
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(s)))
	ce = hU
	F = ek
	goto au
b9:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	ce = ej
	F = s
	goto au
ca:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto ce
	}
	hX = m.G16
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, eo, hY)
	a = m.M
	if hZ == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ep = Fn3865(m, cf)
	a = m.M
	if ep == 0 {
		goto F
	}
	G = ep
	goto at
cb:
	h3 = m.Env.PyObject_GetAttr(m, G, eq)
	a = m.M
	q = h3
	goto cc
cd:
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto aw
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ch == 0 {
		eu = 0
		bs = eu
		bt = eu
		bu = cg
		goto q
	}
	ci = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if h4 == ci {
		bs = ci
		bt = ci
		bu = cg
		goto q
	}
	cj = 179
	ev = 0
	ew = m.G5
	aI = m.Env.PySlice_New(m, ew, d, ew)
	a = m.M
	if aI == ev {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	r = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, O, aI)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	if r == 0 {
		goto X
	}
	ez = m.Env.PyObject_Size(m, O)
	a = m.M
	if ez == -1 {
		cs = r
		goto H
	}
	h = m.Env.PyLong_FromSsize_t(m, ez)
	a = m.M
	if h == 0 {
		cs = r
		goto H
	}
	h6 = m.G5
	if h == h6 {
		goto cf
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = m.G28
	if h7 != h8 {
		goto M
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eA) {
		goto cg
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eB) {
		goto ay
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = h9 * (1 - eB&3)
	if eC != 0 {
		goto ch
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	j = h
b:
	if j != 0 {
		goto ci
	}
	eH = 0
	U = h
	V = f
	W = eH
	X = r
	Y = cj
	Z = eH
	I = q
	goto f
cf:
	ih = m.G5
	ii = m.Env.PyNumber_Subtract(m, ih, c)
	a = m.M
	j = ii
	goto b
M:
	ig = Fn3946(m, h, c)
	a = m.M
	j = ig
	goto b
ay:
	id = m.G28
	eF = *(*int32)(unsafe.Add(a, uint32(id)+48))
	if eF == 0 {
		goto M
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if eG == 0 {
		goto M
	}
	ie = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	j = ie
	goto b
cg:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ic&1 == 0 {
		goto ay
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
	j = h
	goto b
ch:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ib = m.Env.PyLong_FromSsize_t(m, ia*(1-eA&3)-eC)
	a = m.M
	j = ib
	goto b
ci:
	eI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eI {
		goto az
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	if eJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	ck = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	if cl == 0 {
		bs = r
		bt = j
		bu = ck
		goto q
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if ij == 0 {
		bs = r
		bt = j
		bu = ck
		goto q
	}
	eK = m.G5
	aJ = m.Env.PySlice_New(m, j, eK, eK)
	a = m.M
	if aJ == 0 {
		ct = r
		cu = j
		goto G
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	an = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, O, aJ)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	if an == 0 {
		ct = r
		cu = j
		goto G
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aB
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	aK = Fn3954(m, r, an)
	a = m.M
	if aK == 0 {
		eP = 0
		U = an
		V = f
		W = eP
		X = r
		Y = cj
		Z = eP
		I = q
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto aC
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	eS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eS {
		goto aD
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eT
	if eT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	il = *(*int32)(unsafe.Add(a, uint32(q)+4))
	im = m.G21
	if il == im {
		goto cj
	}
	eY = b + 132
	ao = 0
	eZ = -2147483647
	aL = q
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	g = Fn3857(m, aL, eY, eZ)
	a = m.M
	if ao == 0 {
		goto N
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e0 {
		goto N
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e1
	if e1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
N:
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e2 {
		goto aE
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e3
	if e3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e4 {
		goto aF
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e5
	if e5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	if g == 0 {
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if co == 0 {
		goto aa
	}
	in = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if in == 0 {
		goto aa
	}
	e9 = 180
	fa = m.G5
	aM = m.Env.PySlice_New(m, fa, d, fa)
	a = m.M
	if aM == 0 {
		av = g
		aw = e9
		ax = d
		ay = c
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(co)+4))
	S = m.T0[io].(func(*base.Module, int32, int32) int32)(m, g, aM)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	if S == 0 {
		av = g
		aw = e9
		ax = d
		ay = c
		goto d
	}
	ip = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[375])))
	iq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if fe == 0 {
		goto cl
	}
	ir = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, k, fd)
	a = m.M
	T = ir
cm:
	if T != 0 {
		goto cn
	}
	ff = 0
	w = g
	x = S
	y = ff
	z = d
	A = c
	B = 180
	C = ff
	goto a
cj:
	cm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eU {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eU + 1
co:
	eV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eV {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eV + 1
cp:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	eY = b + 128
	ao = cn
	eZ = 2
	aL = cm
	goto ck
cl:
	is = m.Env.PyObject_GetAttr(m, k, fd)
	a = m.M
	T = is
	goto cm
cn:
	v = Fn3954(m, S, T)
	a = m.M
	if v == 0 {
		cp = 0
		U = cp
		V = g
		W = S
		X = cp
		Y = 180
		Z = cp
		I = T
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	fk = 180
	fl = m.Env.PyObject_Size(m, g)
	a = m.M
	if fl == -1 {
		a9 = g
		ba = d
		bb = c
		bc = fk
		bd = v
		goto U
	}
	i = m.Env.PyLong_FromSsize_t(m, fl)
	a = m.M
	if i == 0 {
		a9 = g
		ba = d
		bb = c
		bc = fk
		bd = v
		goto U
	}
	it = m.G5
	if i == it {
		goto cq
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = m.G28
	if iu != iv {
		goto O
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(fm) {
		goto cr
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fn) {
		goto aL
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fo = iw * (1 - fn&3)
	if fo != 0 {
		goto cs
	}
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fp {
		l = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fp + 1
	l = i
c:
	if l == 0 {
		fM = i
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fv)+56))
	if cq == 0 {
		goto Z
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if iF == 0 {
		goto Z
	}
	fw = 0
	fx = 180
	fy = m.G5
	aN = m.Env.PySlice_New(m, l, fy, fy)
	a = m.M
	if aN != 0 {
		goto ct
	}
	w = g
	x = l
	y = fw
	z = d
	A = c
	B = fx
	C = v
	goto a
cq:
	iD = m.G5
	iE = m.Env.PyNumber_Subtract(m, iD, c)
	a = m.M
	l = iE
	goto c
O:
	iC = Fn3946(m, i, c)
	a = m.M
	l = iC
	goto c
aL:
	iA = m.G28
	fr = *(*int32)(unsafe.Add(a, uint32(iA)+48))
	if fr == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if fs == 0 {
		goto O
	}
	iB = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, i, c)
	a = m.M
	l = iB
	goto c
cr:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if iz&1 == 0 {
		goto aL
	}
	fq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fq {
		l = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fq + 1
	l = i
	goto c
cs:
	ix = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iy = m.Env.PyLong_FromSsize_t(m, ix*(1-fm&3)-fo)
	a = m.M
	l = iy
	goto c
ct:
	iG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ap = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fz {
		goto aN
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fA
	if fA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aN:
	if ap == 0 {
		w = g
		x = l
		y = fw
		z = d
		A = c
		B = fx
		C = v
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aO:
	br = Fn3954(m, v, ap)
	a = m.M
	if br == 0 {
		fM = ap
		goto Y
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto aP
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	fF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aQ:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		H = br
		aO = d
		aP = c
		goto r
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		H = br
		aO = d
		aP = c
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = br
	aO = d
	aP = c
	goto r
}
func Fn4527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, fU, b, bR, ba, bb, bS, bc, bT, fV, bU, fW, bV, fX, bW, fY int32
	var bX, aB, fZ, bd, f0, be, bY, bf, bZ, f1, b0, f2, b1, aC, f3, f4 int32
	var f5, A, b2, aD, bg, f6, bh, f7, V, b3, b4, f8, f9, ga, b5, r int32
	var gb, b6, gc, b7, gd, ge, s, b8, b9, ca, gf, gg, bi, bj, cb, cc int32
	var cd, ce, Q, W, cf, cg, gh, gi, ch, aE, ci, cj, ck, cl, cm, cn int32
	var gj, gk, gl, gm, co, cp, cq, gn, bk, gp, X, cr, cs, gq, gr, gs int32
	var ct, t, gt, gu, bl, bm, cu, cv, cw, cx, R, Y, cy, cz, cA, j int32
	var cB, cC, cD, cE, E, gv, gw, gx, gy, cF, cG, cH, cI, cJ, cK, gz int32
	var bn, gA, Z, cL, cM, gB, gC, gD, cN, k, gE, cO, gF, cP, gG, gH int32
	var h, aF, cQ, cR, gI, gJ, l, cS, bo, cT, cU, cV, gK, gL, gM, gN int32
	var cW, cX, cY, cZ, c0, c1, gO, bp, gP, aa, c2, c3, gQ, gR, gS, c4 int32
	var c5, gT, bq, gU, ab, c6, c7, gV, gW, gX, c8, c9, f, da, gY, br int32
	var gZ, ac, db, dc, g0, g1, g2, dd, n, g3, de, g4, df, g5, g6, g int32
	var aG, dg, g7, ad, g8, g9, bs, ha, hb, hc, dh, u, hd, he, hf, hg int32
	var hh, bt, di, dj, dk, hi, ae, dl, dm, dn, hj, bu, hk, af, do, dp int32
	var hl, hm, hn, dq, v, ho, dr, hp, ds, hq, hr, i, dt, du, dv, hs int32
	var ht, dw, o, dx, bv, dy, dz, dA, hu, hv, hw, hx, dB, dC, dD, dE int32
	var dF, dG, dH, bw, ag, hy, hz, hA, hB, dI, dJ, hC, bx, hD, ah, dK int32
	var dL, hE, hF, hG, dM, w, hH, dN, hI, dO, hJ, hK, ai, dP, dQ, dR int32
	var aH, aI, F, by, hL, hM, dS, dT, dU, dV, hN, bz, hO, aj, dW, dX int32
	var hP, hQ, hR, dY, dZ, d0, d1, d, d2, x, hS, d3, hT, d4, hU, hV int32
	var G, d5, d6, d7, d8, hW, bA, hX, ak, d9, ea, hY, hZ, h0, eb, y int32
	var h1, ec, h2, ed, h3, h4, al, ee, ef, eg, eh, ei, e, c, ej, h5 int32
	var h6, am, an, ek, el, bB, bC, em, en, H, B, aJ, aK, eo, C, ep int32
	var eq, er, es, et, eu, h7, bD, h8, ao, ev, ew, h9, ia, ib, ex, z int32
	var ic, ey, id, ez, ie, ig, p, eA, eB, eC, ih, eD, ii, eE, ij, ik int32
	var S, il, im, bE, bF, eF, eG, eH, eI, T, ap, eJ, eK, eL, aq, eM int32
	var eN, eO, eP, eQ, eR, in, io, ar, as, eS, eT, bG, bH, eU, eV, I int32
	var D, aL, aM, eW, aN, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var bI, bJ, bK, bL, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aO, aP int32
	var aQ, aR, fi, fj, fk, fl, fm, fn, fo, fp, aS, aT, aU, aV, aW, aX int32
	var aY, fq, fr, at, au, av, J, aZ, U, K, a0, L, a1, a2, fs, ft int32
	var fu, fv, fw, fx, bM, bN, fy, bO, fz, bP, aw, ax, ay, az, fA, fB int32
	var N, O, P, fC, fD, fE, fF, q, a3, fG, fH, a4, fI, fJ, a5, fK int32
	var fL, fM, a6, ip, iq, ir, a7, fN, fO, a8, fP, fQ, a9, fR, fS, fT int32
	var aA int32
	var is, it int64
	_, _ = f5, ir
	bQ = 0
	fU = m.G0
	b = fU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	is = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = is
	it = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	if l3 == bQ {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto m
	}
	if ba == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 62795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 21920
	f3 = m.G12
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aC+104287, b)
	a = m.M
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a8 == 0 {
		goto n
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fP {
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fQ
	if fQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fR {
		goto o
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fS
	if fS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	fT = m.G1
	Fn4346(m, fT+62788, 355, fT+2225)
	a = m.M
	aA = 0
e:
	m.G0 = b + 96
	return aA
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a7 == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 62795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 21920
	ip = m.G12
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a6+104287, b+32)
	a = m.M
	goto m
f:
	b2 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[378])))
	bh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[379])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bh, f7)
	a = m.M
	if V == 0 {
		goto aW
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		r = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b3 + 1
	r = V
O:
	gb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[380])))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if b7 == 0 {
		goto aX
	}
	gd = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, r, b6)
	a = m.M
	s = gd
aY:
	if s != 0 {
		goto aZ
	}
	b8 = 0
	aO = b8
	aP = r
	aQ = b8
	aR = 363
p:
	fi = aO
	fj = aP
	fk = aQ
	fl = aR
	fm = 0
a0:
	fn = 0
	aZ = fi
	U = fj
	K = fn
	a0 = fk
	L = fn
	a1 = fl
	a2 = fm
q:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if K == 0 {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fu {
		goto r
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fv
	if fv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fw {
		goto s
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fx
	if fx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bM = aZ
	bN = a0
	fy = a1
	bO = a2
a1:
	fz = m.G1
	Fn4346(m, fz+62788, fy, fz+2225)
	a = m.M
	bP = 0
	if bM == bP {
		N = bP
		O = bN
		P = bO
		goto t
	}
	aw = bM
	ax = bP
	ay = bN
	az = bO
Q:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		N = ax
		O = ay
		P = az
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		N = ax
		O = ay
		P = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	N = ax
	O = ay
	P = az
t:
	if O == 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fC {
		goto u
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fD
	if fD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	if P == 0 {
		q = N
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fE {
		q = N
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fF
	if fF != 0 {
		q = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = N
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 == 0 {
		goto v
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fG {
		goto v
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fH
	if fH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		aA = q
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fK {
		aA = q
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fL
	if fL != 0 {
		aA = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aA = q
	goto e
K:
	if l2 != 2 {
		goto aV
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bY + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bZ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	f1 = m.G9
	b0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < b0 {
		goto a4
	}
	f2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(f2))) = b0 + 1
a4:
	b1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	A = b1
	goto f
L:
	fV = m.G1
	bU = 0
	fW = Fn4490(m, l3, l1+l2<<2, b+80, b+64, l2, ba, fV+62795, bU)
	a = m.M
	if fW < bU {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV != 0 {
		aB = bV
		goto a5
	}
	fX = m.G9
	bW = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bW {
		goto a6
	}
	fY = m.G9
	*(*int32)(unsafe.Add(a, uint32(fY))) = bW + 1
a6:
	bX = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	aB = bX
a5:
	if 1 < uint32(l2) {
		A = aB
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fZ == 0 {
		fM = l2
		goto N
	}
	bd = l2 + 1
	if bd == 2 {
		A = aB
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+64+bd<<2)))
	if f0 == 0 {
		fM = bd
		goto N
	}
	A = aB
	goto f
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	goto L
aU:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	goto M
g:
	J = 0
	if au == J {
		bM = at
		bN = J
		fy = av
		bO = J
		goto a1
	}
	aZ = at
	U = au
	K = J
	a0 = J
	L = J
	a1 = av
	a2 = J
	goto q
R:
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		at = aV
		au = aW
		av = aY
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		at = aV
		au = aW
		av = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	at = aV
	au = aW
	av = aY
	goto g
h:
	aV = aS
	aW = 0
	aX = aT
	aY = aU
	goto R
S:
	aS = fo
	aT = fp
	aU = 365
	goto h
T:
	fh = 0
	aO = fh
	aP = G
	aQ = fh
	aR = 367
	goto p
U:
	aZ = e
	U = c
	K = 0
	a0 = c
	L = ff
	a1 = fg
	a2 = C
	goto q
V:
	ff = 0
	fg = 379
	goto U
W:
	aZ = e
	U = c
	K = fd
	a0 = c
	L = fe
	a1 = eA
	a2 = C
	goto q
X:
	aw = e
	ax = fc
	ay = c
	az = C
	goto Q
Y:
	aw = e9
	ax = 0
	ay = fa
	az = fb
	goto Q
x:
	e8 = m.G1
	Fn4346(m, e8+62788, bJ, e8+2225)
	a = m.M
	e9 = bI
	fa = bK
	fb = bL
	goto Y
c:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 1
a9:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G21
	if h5 == h6 {
		goto ba
	}
	H = e
	B = 0
	aJ = b + 84
	aK = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	eo = 0
	C = Fn4371(m, H, aJ, aK, eo)
	a = m.M
	if B == eo {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if C != 0 {
		goto bb
	}
	bI = e
	bJ = 378
	bK = c
	bL = 0
	goto x
aa:
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	e = eg
	c = ei
	goto c
A:
	hS = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[385])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if d4 == 0 {
		goto bc
	}
	hU = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, x, d3)
	a = m.M
	G = hU
bd:
	d5 = 367
	if G == 0 {
		aS = by
		aT = x
		aU = d5
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto ab
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	d8 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[378])))
	bA = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[383])))
	hX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bA, hX)
	a = m.M
	if ak == 0 {
		goto be
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d9 {
		y = ak
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = d9 + 1
	y = ak
ac:
	h1 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[386])))
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if ed == 0 {
		goto bf
	}
	h3 = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, y, ec)
	a = m.M
	al = h3
bg:
	if al == 0 {
		aV = by
		aW = G
		aX = y
		aY = d5
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		e = G
		c = al
		goto c
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		e = G
		c = al
		goto c
	}
	eg = G
	eh = y
	ei = al
	goto aa
a:
	d2 = m.G1
	Fn4346(m, d2+62788, d, d2+2225)
	a = m.M
	q = 0
	goto b
aW:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ad
	}
	f8 = m.G16
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, b4, f9)
	a = m.M
	if ga != 0 {
		goto bh
	}
	d = 363
	goto a
ad:
	b5 = Fn4370(m, bh)
	a = m.M
	if b5 != 0 {
		r = b5
		goto O
	}
	d = 363
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aX:
	ge = m.Env.PyObject_GetAttr(m, r, b6)
	a = m.M
	s = ge
	goto aY
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto ae
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gg = m.G21
	if gf == gg {
		goto bi
	}
	Q = 0
	W = s
	cf = b + 80 | 4
	cg = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gi
	ch = 0
	aE = Fn4371(m, W, cf, cg, ch)
	a = m.M
	if Q == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	if aE != 0 {
		goto bk
	}
	d = 363
	goto a
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cb + 1
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cc + 1
bm:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto ag
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	Q = bj
	W = bi
	cf = b + 80
	cg = 4
	goto bj
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ah:
	gj = m.G9
	if A == gj {
		goto ai
	}
	gk = m.G10
	if A == gk {
		goto ai
	}
	gl = m.G5
	if A != gl {
		goto bn
	}
ai:
	gm = m.G9
	cp = base.B2i32(A == gm)
bo:
	if cp != 0 {
		goto C
	}
	cq = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[378])))
	bk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[387])))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bk, gp)
	a = m.M
	if X == 0 {
		goto bp
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		t = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
	t = X
aj:
	gt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gu = m.G21
	if gt == gu {
		goto bq
	}
	R = 0
	Y = t
	cy = b + 84
	cz = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	cA = 0
	j = Fn4371(m, Y, cy, cz, cA)
	a = m.M
	if R == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	E = 365
	if j == 0 {
		d = E
		goto a
	}
	gv = m.G9
	if j == gv {
		goto al
	}
	gw = m.G10
	if j == gw {
		goto al
	}
	gx = m.G5
	if j != gx {
		goto bs
	}
al:
	gy = m.G9
	cH = base.B2i32(j == gy)
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if cH == 0 {
		goto C
	}
	cK = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[378])))
	bn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[383])))
	gA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bn, gA)
	a = m.M
	if Z == 0 {
		goto bu
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		k = Z
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL + 1
	k = Z
an:
	gE = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[388])))
	gF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cP == 0 {
		goto bv
	}
	gG = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, k, cO)
	a = m.M
	h = gG
bw:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto bx
	}
	if 1073741823 < aF {
		goto ao
	}
	cQ = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	l = m.Env.PyObject_VectorcallMethod(m, gJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto E
	}
	bo = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		cU = bo
		goto bz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT
bz:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if l == 0 {
		d = E
		goto a
	}
	gK = m.G9
	if l == gK {
		goto ap
	}
	gL = m.G10
	if l == gL {
		goto ap
	}
	gM = m.G5
	if l != gM {
		goto bA
	}
ap:
	gN = m.G9
	cY = base.B2i32(l == gN)
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto aq
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if cY == 0 {
		goto C
	}
	c1 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[378])))
	bp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[383])))
	gP = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bp, gP)
	a = m.M
	if aa == 0 {
		goto bC
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		F = aa
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2 + 1
	F = aa
ar:
	by = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[386])))
	dS = m.Env.PyObject_HasAttrWithError(m, F, hM)
	a = m.M
	if dS != -1 {
		goto bD
	}
	aS = by
	aT = F
	aU = 366
	goto h
bn:
	co = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= co {
		cp = co
		goto bo
	}
	d = 365
	goto a
F:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[378])))
	br = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[383])))
	gZ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gY, br, gZ)
	a = m.M
	if ac == 0 {
		goto bE
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		n = ac
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = db + 1
	n = ac
as:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[384])))
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto bF
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, n, de)
	a = m.M
	g = g5
bG:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto bH
	}
	if 1073741823 < aG {
		goto at
	}
	dg = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	g7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[390])))
	g8 = m.G5
	if ad != g8 {
		goto bI
	}
	g9 = m.G5
	if g != g9 {
		goto i
	}
	ae = 1
j:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	if ae == 0 {
		goto av
	}
	dn = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[378])))
	bu = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[383])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if af == 0 {
		goto bJ
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		v = af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = do + 1
	v = af
aw:
	ho = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[388])))
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ds == 0 {
		goto bK
	}
	hq = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, v, dr)
	a = m.M
	i = hq
bL:
	if i != 0 {
		goto bM
	}
	aS = f
	aT = v
	aU = 372
	goto h
bx:
	if 1073741823 < aF {
		d = E
		goto a
	}
	c9 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	if c9 != 0 {
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = E
	goto a
C:
	c5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[378])))
	bq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[382])))
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bq, gU)
	a = m.M
	if ab == 0 {
		goto bN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		f = ab
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6 + 1
	f = ab
	goto F
bp:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ax
	}
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, cs, gr)
	a = m.M
	if gs != 0 {
		goto bO
	}
	d = 365
	goto a
ax:
	ct = Fn4370(m, bk)
	a = m.M
	if ct != 0 {
		t = ct
		goto aj
	}
	d = 365
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bq:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cu + 1
bP:
	cv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
bQ:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto ay
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	R = bm
	Y = bl
	cy = b + 80
	cz = 2
	goto br
bs:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < cF {
		fo = cF
		fp = j
		goto S
	}
	cH = cG
	goto bt
bu:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bR
	}
	gB = m.G16
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, cM, gC)
	a = m.M
	if gD == 0 {
		d = E
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cN = Fn4370(m, bn)
	a = m.M
	if cN == 0 {
		d = E
		goto a
	}
	k = cN
	goto an
bv:
	gH = m.Env.PyObject_GetAttr(m, k, cO)
	a = m.M
	h = gH
	goto bw
bA:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cX < cW {
		fo = cW
		fp = l
		goto S
	}
	cY = cX
	goto bB
bC:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto az
	}
	gQ = m.G16
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, c3, gR)
	a = m.M
	if gS != 0 {
		goto bS
	}
	d = 366
	goto a
az:
	c4 = Fn4370(m, bp)
	a = m.M
	if c4 != 0 {
		F = c4
		goto ar
	}
	d = 366
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bN:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto aA
	}
	gV = m.G16
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, c7, gW)
	a = m.M
	if gX != 0 {
		goto bT
	}
	d = 371
	goto a
aA:
	c8 = Fn4370(m, bq)
	a = m.M
	if c8 != 0 {
		f = c8
		goto F
	}
	d = 371
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
k:
	bI = f
	bJ = aH
	bK = 0
	bL = aI
	goto x
l:
	aH = 372
	aI = 0
	goto k
bE:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bU
	}
	g0 = m.G16
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dd = Fn4370(m, br)
	a = m.M
	if dd == 0 {
		goto l
	}
	n = dd
	goto as
bF:
	g6 = m.Env.PyObject_GetAttr(m, n, de)
	a = m.M
	g = g6
	goto bG
aB:
	aH = 376
	aI = 0
	goto k
bV:
	aH = 373
	aI = bw
	goto k
av:
	dJ = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[378])))
	bx = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[383])))
	hD = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bx, hD)
	a = m.M
	if ah == 0 {
		goto bW
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dK {
		w = ah
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK + 1
	w = ah
aC:
	hH = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[391])))
	hI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dO == 0 {
		goto bX
	}
	hJ = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, w, dN)
	a = m.M
	ai = hJ
bY:
	if ai != 0 {
		goto bZ
	}
	dP = 0
	fi = f
	fj = w
	fk = dP
	fl = 376
	fm = dP
	goto a0
aD:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto aE
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dH
	if dH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	if dF == 0 {
		goto av
	}
	bw = 0
	ag = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[392])))
	hz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[393])))
	hA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[378])))
	hB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[394])))
	dI = Fn4358(m, ag+743192, hy, bw, hz, hA, hB)
	a = m.M
	if dI == bw {
		goto bV
	}
	e = f
	c = dI
	goto c
bH:
	if 1073741823 < aG {
		goto aF
	}
	dC = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aF:
	dD = m.G1
	Fn4346(m, dD+62788, 372, dD+2225)
	a = m.M
	dE = 0
	e9 = f
	fa = dE
	fb = dE
	goto Y
b0:
	hi = m.Env.PyUnicode_Equal(m, g, ad)
	a = m.M
	ae = base.B2i32(hi != 0)
	goto j
i:
	dh = 372
	u = m.Env.PyObject_RichCompare(m, g, ad, int32(2))
	a = m.M
	if u != 0 {
		goto b1
	}
	aO = f
	aP = g
	aQ = 0
	aR = dh
	goto p
bI:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ha = m.G29
	if bs == ha {
		goto i
	}
	hb = m.G28
	if bs != hb {
		goto b2
	}
	if g != ad {
		goto i
	}
	ae = 1
	goto j
b2:
	hc = m.G27
	if bs != hc {
		goto i
	}
	if g != ad {
		goto b0
	}
	ae = 1
	goto j
b1:
	hd = m.G9
	if u == hd {
		goto aG
	}
	he = m.G10
	if u == he {
		goto aG
	}
	hf = m.G5
	if u != hf {
		goto b3
	}
aG:
	hg = m.G9
	bt = base.B2i32(u == hg)
b4:
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		goto aH
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	dk = 0
	if dk <= bt {
		ae = bt
		goto j
	}
	aO = f
	aP = g
	aQ = dk
	aR = dh
	goto p
b3:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bt = hh
	goto b4
bJ:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b5
	}
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, dp, hm)
	a = m.M
	if hn == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dq = Fn4370(m, bu)
	a = m.M
	if dq == 0 {
		goto l
	}
	v = dq
	goto aw
bK:
	hr = m.Env.PyObject_GetAttr(m, v, dr)
	a = m.M
	i = hr
	goto bL
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dt {
		goto aI
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = du
	if du != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dv + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	dw = 0
	o = m.Env.PyObject_VectorcallMethod(m, ht, b+80, int32(-2147483646), dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto G
	}
	bv = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		dz = bv
		goto b7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy
b7:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if o == 0 {
		aH = 372
		aI = dw
		goto k
	}
	hu = m.G9
	if o == hu {
		goto aJ
	}
	hv = m.G10
	if o == hv {
		goto aJ
	}
	hw = m.G5
	if o != hw {
		goto b8
	}
aJ:
	hx = m.G9
	dF = base.B2i32(o == hx)
	goto aD
b8:
	dB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= dB {
		dF = dB
		goto aD
	}
	at = f
	au = o
	av = 372
	goto g
bW:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto b9
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dL, hF)
	a = m.M
	if hG == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dM = Fn4370(m, bx)
	a = m.M
	if dM == 0 {
		goto aB
	}
	w = dM
	goto aC
bX:
	hK = m.Env.PyObject_GetAttr(m, w, dN)
	a = m.M
	ai = hK
	goto bY
bZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(dQ <= 1073741823) {
		e = f
		c = ai
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		e = f
		c = ai
		goto c
	}
	eg = f
	eh = w
	ei = ai
	goto aa
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto aK
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if dS == 0 {
		goto ca
	}
	dV = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[378])))
	bz = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[383])))
	hO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bz, hO)
	a = m.M
	if aj == 0 {
		goto cb
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		x = aj
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dW + 1
	x = aj
	goto A
ca:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		q = dZ
		goto b
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	q = d1
	goto b
cb:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aL
	}
	hP = m.G16
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dX, hQ)
	a = m.M
	if hR != 0 {
		goto cc
	}
	d = 367
	goto a
aL:
	dY = Fn4370(m, bz)
	a = m.M
	if dY != 0 {
		x = dY
		goto A
	}
	d = 367
	goto a
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
bc:
	hV = m.Env.PyObject_GetAttr(m, x, d3)
	a = m.M
	G = hV
	goto bd
be:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cd
	}
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, ea, hZ)
	a = m.M
	if h0 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	eb = Fn4370(m, bA)
	a = m.M
	if eb == 0 {
		goto T
	}
	y = eb
	goto ac
bf:
	h4 = m.Env.PyObject_GetAttr(m, y, ec)
	a = m.M
	al = h4
	goto bg
ba:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ek + 1
ce:
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = el + 1
cf:
	bB = 2
	bC = b + 80
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		H = am
		B = an
		aJ = bC
		aK = bB
		goto y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		H = am
		B = an
		aJ = bC
		aK = bB
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = am
	B = an
	aJ = bC
	aK = bB
	goto y
bb:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	eu = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[378])))
	bD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[395])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bD, h8)
	a = m.M
	if ao == 0 {
		goto ch
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ev {
		z = ao
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev + 1
	z = ao
aM:
	ic = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[396])))
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if ez == 0 {
		goto ci
	}
	ie = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, z, ey)
	a = m.M
	p = ie
cj:
	eA = 379
	if p != 0 {
		goto ck
	}
	fd = z
	fe = 0
	goto W
ch:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cl
	}
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ew, ia)
	a = m.M
	if ib == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ex = Fn4370(m, bD)
	a = m.M
	if ex == 0 {
		goto V
	}
	z = ex
	goto aM
ci:
	ig = m.Env.PyObject_GetAttr(m, z, ey)
	a = m.M
	p = ig
	goto cj
ck:
	eB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eB {
		goto aN
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	ih = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[397])))
	ii = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eE == 0 {
		goto cm
	}
	ij = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, C, eD)
	a = m.M
	S = ij
cn:
	if S != 0 {
		goto co
	}
	fd = 0
	fe = p
	goto W
cm:
	ik = m.Env.PyObject_GetAttr(m, C, eD)
	a = m.M
	S = ik
	goto cn
co:
	il = *(*int32)(unsafe.Add(a, uint32(p)+4))
	im = m.G21
	if il == im {
		goto cp
	}
	T = 0
	ap = p
	eJ = b + 84
	eK = -2147483647
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eL = 0
	aq = Fn4371(m, ap, eJ, eK, eL)
	a = m.M
	if T == eL {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	if aq != 0 {
		goto cr
	}
	ff = 0
	fg = eA
	goto U
cp:
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eF {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eF + 1
cs:
	eG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eG {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eG + 1
ct:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto aQ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	T = bF
	ap = bE
	eJ = b + 80
	eK = 2
	goto cq
cr:
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = m.G21
	if in == io {
		goto cu
	}
	I = c
	D = 0
	aL = b + 84
	aM = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eW = 0
	aN = Fn4371(m, I, aL, aM, eW)
	a = m.M
	if D == eW {
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto J
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eZ {
		goto aR
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e0
	if e0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aR:
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto aS
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	if e2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	if aN != 0 {
		goto cv
	}
	bI = e
	bJ = 379
	bK = c
	bL = C
	goto x
cu:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eS {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eS + 1
cw:
	eT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eT {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eT + 1
cx:
	bG = 3
	bH = b + 80
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		I = ar
		D = as
		aL = bH
		aM = bG
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		I = ar
		D = as
		aL = bH
		aM = bG
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = ar
	D = as
	aL = bH
	aM = bG
	goto I
cv:
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aT:
	e5 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		fc = e5
		goto X
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6 + 1
	fc = e7
	goto X
}
func Fn8768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fK, b, cl, fL, aO, cm, bC, cn, bD, co, bE, fM, fN, bF, cp, bG int32
	var cq, aP, fO, fP, fQ, bH, fR, fS, cr, bI, bJ, cs, fT, ct, cu, bK int32
	var aj, ak, fU, fV, fW, fX, cv, H, D, cw, fY, fZ, cx, f0, f1, f2 int32
	var f, bL, f3, at, f4, f5, bM, f6, f7, f8, f9, I, ga, gb, gc, gd int32
	var ge, bN, cy, cz, cA, cB, gf, au, gg, gh, bO, gi, gj, gk, gl, J int32
	var gm, gn, gp, gq, gr, bP, cC, cD, w, av, cE, cF, al, cG, cH, cI int32
	var gs, bQ, gt, aw, cJ, cK, gu, gv, gw, cL, K, gx, gy, bR, bS, cM int32
	var cN, cO, cP, am, cQ, U, cR, gz, ax, cS, gA, cT, cU, bT, cV, cW int32
	var cX, cY, cZ, d, c0, c1, c2, c3, gB, bU, gC, ay, c4, c5, gD, gE int32
	var gF, c6, bV, Q, c7, c8, gG, gH, c9, az, da, db, dc, gI, gJ, aQ int32
	var bW, dd, de, df, dg, aA, an, dh, di, dj, e, dk, dl, dm, dn, do int32
	var dp, bX, gK, dq, gL, bY, gM, aB, dr, ds, gN, gO, gP, dt, gQ, bZ int32
	var gR, gS, du, gT, dv, gU, gV, z, dw, dx, dy, gW, gX, j, dz, b0 int32
	var dA, dB, dC, aR, gY, dD, gZ, dE, g0, g1, A, dF, g2, g3, c, dG int32
	var b1, dH, dI, dJ, b2, g4, g5, g6, g7, dK, dL, dM, dN, b3, g8, g9 int32
	var k, dO, dP, dQ, ha, dR, hb, hc, hd, he, hf, hg, R, dS, dT, dU int32
	var ao, ap, hh, hi, x, y, b4, hj, aq, dV, dW, dX, b5, dY, dZ, d0 int32
	var hk, d1, hl, d2, hm, hn, E, d3, d4, d5, d6, ho, hp, hq, hr, B int32
	var d7, d8, d9, hs, ht, ar, ea, b6, eb, ec, ed, ee, hu, ef, eg, eh int32
	var ei, ej, ek, aC, el, hv, hw, aD, em, en, eo, ep, aE, b7, hx, L int32
	var eq, er, b8, aS, aT, es, et, b9, C, eu, hy, hz, hA, hB, ev, hC int32
	var ew, hD, hE, V, ex, hF, hG, hH, ey, ez, ca, cb, hI, hJ, S, eA int32
	var hK, eB, hL, eC, hM, hN, aU, eD, eE, aV, eF, aF, aG, aH, aI, eG int32
	var hO, cc, hP, aJ, eH, eI, hQ, hR, hS, eJ, N, hT, eK, hU, eL, hV int32
	var hW, aW, eM, eN, eO, cd, aK, eP, as, aX, aY, aZ, a0, a1, a2, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, aL, ce, cf, cg, eZ, ch, ci, e0 int32
	var e1, T, W, hX, e2, hY, e3, hZ, h0, a3, h1, cj, a4, e4, e5, ck int32
	var h2, h3, a5, O, h4, X, Y, Z, P, a6, a7, F, e6, e7, a8, a9 int32
	var ba, G, g, l, h, n, o, p, i, q, r, s, t, u, v, bb int32
	var e8, e9, fa, fb, fc, fd, bc, fe, ff, fg, fh, fi, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var fj, fk, aa, ab, ac, ad, ae, af, ag, ah, ai, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bx, fB, fC, by, fD int32
	var fE, aM, bz, h5, h6, h7, bA, fF, fG, bB, fH, fI, fJ, aN int32
	var h8 int64
	_, _, _ = fQ, hd, h7
	fK = m.G0
	b = fK - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fL
	h8 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h8
	if l3 == 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto d
	}
	if aO == 0 {
		goto O
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aI
	case 1:
		goto P
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 21920
	fO = m.G12
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aP+104287, b+16)
	a = m.M
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bB == 0 {
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fH {
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fI
	if fI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
m:
	fJ = m.G1
	Fn8478(m, fJ+20438, 501, fJ+2303)
	a = m.M
	aN = 0
f:
	m.G0 = b + 112
	return aN
d:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fF {
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fG
	if fG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 21920
	h5 = m.G12
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bz+104287, b+48)
	a = m.M
	goto d
aL:
	aM = aj + 2
	goto c
aM:
	aM = aj + 3
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fY = m.G11
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[400])))
	if cw == fY {
		goto aN
	}
	f0 = m.G33
	if cw != f0 {
		goto aO
	}
aN:
	f1 = Fn8720(m, D, cx)
	a = m.M
	f = f1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bL = 502
	if f == 0 {
		goto n
	}
	f3 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[401])))
	f4 = m.G5
	if at != f4 {
		goto aQ
	}
	f5 = m.G5
	if f != f5 {
		goto h
	}
o:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aR:
	cI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[402])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[403])))
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bQ, gt)
	a = m.M
	if aw == 0 {
		goto aS
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cJ {
		K = aw
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ + 1
	K = aw
R:
	gx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gy = m.G21
	if gx == gy {
		goto aT
	}
	am = K
	cQ = b + 84
	U = 0
	cR = -2147483648
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	gz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ax == 0 {
		c0 = am
		c1 = U
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cS {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS + 1
aW:
	gA = m.Env.PyObject_Vectorcall(m, am, cQ, cR, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	if U == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cV {
		goto S
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = cW
	if cW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
S:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d != 0 {
		goto aX
	}
	c0 = 0
	c1 = cX
aV:
	a8 = c0
	a9 = c1
	ba = 503
q:
	G = 0
	g = a8
	l = G
	h = a9
	n = G
	o = G
	p = ba
	i = G
	q = G
	r = G
	s = G
	t = G
	u = G
	v = G
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e8 {
		goto r
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9
	if e9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto t
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fe {
		goto u
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ff
	if ff != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fg {
		goto v
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fh
	if fh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	fi = m.G1
	Fn8478(m, fi+20438, p, fi+2303)
	a = m.M
	bd = l
	be = 0
	bf = n
	bg = o
	bh = q
	bi = r
	bj = s
	bk = t
	bl = u
	bm = v
U:
	if bd == 0 {
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		af = bj
		ag = bk
		ah = bl
		ai = bm
		goto w
	}
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
	bt = bj
	bu = bk
	bv = bl
	bw = bm
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fj {
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk
	if fk != 0 {
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto w
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aa = bo
	ab = bp
	ac = bq
	ad = br
	ae = bs
	af = bt
	ag = bu
	ah = bv
	ai = bw
w:
	if ab == 0 {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fm
	if fm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fn {
		goto y
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fo
	if fo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fp {
		goto z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq
	if fq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto A
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto B
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fu
	if fu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fv {
		goto C
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fw
	if fw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	if ae == 0 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto D
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto E
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if by == 0 {
		aN = aa
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fD {
		aN = aa
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fE
	if fE != 0 {
		aN = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aN = aa
	goto f
V:
	cr = (2 - l2) & 3
	if cr == 0 {
		bK = l2
		goto aZ
	}
	bI = l2
	bJ = b + 72 + l2<<2
	cs = cr
a0:
	fT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fT == 0 {
		aM = bI
		goto c
	}
	ct = bI + 1
	cu = cs + -1
	if cu != 0 {
		bI = ct
		bJ = bJ + 4
		cs = cu
		goto a0
	}
	bK = ct
aZ:
	if uint32(l2+1) < 3 {
		goto g
	}
	aj = bK
	ak = b + 72 + bK<<2
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fU == 0 {
		aM = aj
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if fV != 0 {
		goto a2
	}
	aM = aj + 1
	goto c
aI:
	bH = 0
	fR = m.G1
	fS = Fn8676(m, l3, cm, b+80, bH, b+72, l2, aO, fR+20602, bH)
	a = m.M
	if fS < bH {
		goto d
	}
	goto V
O:
	if l2 != 2 {
		goto aK
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto g
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = 0
	fM = m.G1
	fN = Fn8676(m, l3, cm, b+80, bE, b+72, l2, aO, fM+20602, bE)
	a = m.M
	if fN < bE {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto V
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cn + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	goto P
a2:
	fW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if fW == 0 {
		goto aL
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if fX == 0 {
		goto aM
	}
	cv = aj + 4
	if cv != 2 {
		aj = cv
		ak = ak + 16
		goto a1
	}
	goto g
aO:
	f2 = m.Env.PyObject_GetItem(m, D, cx)
	a = m.M
	f = f2
	goto aP
n:
	e7 = 0
	a8 = e7
	a9 = e7
	ba = bL
	goto q
W:
	e6 = 0
	a8 = e6
	a9 = e6
	ba = 503
	goto q
i:
	F = 0
	g = F
	l = d
	h = a6
	n = F
	o = F
	p = a7
	i = F
	q = F
	r = F
	s = F
	t = F
	u = F
	v = F
	goto a
b:
	P = 0
	g = P
	l = d
	h = X
	n = Y
	o = P
	p = Z
	i = P
	q = P
	r = P
	s = P
	t = P
	u = P
	v = P
	goto a
X:
	hX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[405])))
	hY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if e3 == 0 {
		goto a7
	}
	hZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, W, e2)
	a = m.M
	a3 = hZ
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	h1 = m.G5
	cj = 506
	a4 = 0
	if a3 == a4 {
		X = a4
		Y = h1
		Z = cj
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e4 {
		goto Y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e5
	if e5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ck = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ck
	h2 = m.G5
	if ck == 0 {
		X = a4
		Y = h2
		Z = cj
		goto b
	}
	h3 = m.G5
	a5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a5 == 0 {
		X = a4
		Y = h3
		Z = cj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = a3
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	h4 = m.G5
	bn = d
	bo = a5
	bp = h4
	bq = O
	br = O
	bs = O
	bt = O
	bu = O
	bv = O
	bw = O
	goto aY
Z:
	T = 0
	g = T
	l = d
	h = e1
	n = e
	o = T
	p = 509
	i = T
	q = T
	r = T
	s = T
	t = T
	u = T
	v = j
	goto a
G:
	e0 = 0
	g = ch
	l = d
	h = R
	n = e
	o = c
	p = 513
	i = ci
	q = e0
	r = e0
	s = b5
	t = aq
	u = k
	v = j
	goto a
aa:
	ch = 0
	ci = ap
	goto G
H:
	eZ = 0
	g = ce
	l = d
	h = cf
	n = e
	o = c
	p = cg
	i = eZ
	q = eZ
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
ab:
	ce = eu
	cf = C
	cg = b9
	goto H
ac:
	aL = 0
	g = eR
	l = eS
	h = eT
	n = eU
	o = eV
	p = eW
	i = eX
	q = aL
	r = aL
	s = aL
	t = aL
	u = aL
	v = eY
	goto a
j:
	eQ = 0
	eR = eQ
	eS = aX
	eT = aY
	eU = aZ
	eV = a0
	eW = a1
	eX = eQ
	eY = a2
	goto ac
ad:
	eG = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[402])))
	cc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[406])))
	hP = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hO, cc, hP)
	a = m.M
	if aJ == 0 {
		goto a9
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		N = aJ
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eH + 1
	N = aJ
ae:
	hT = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[405])))
	hU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eL == 0 {
		goto ba
	}
	hV = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, N, eK)
	a = m.M
	aW = hV
bb:
	eM = 518
	if aW == 0 {
		aX = aF
		aY = N
		aZ = aG
		a0 = aH
		a1 = eM
		a2 = aI
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd != 0 {
		goto bc
	}
	eP = 0
bd:
	eR = 0
	eS = aF
	eT = eP
	eU = aG
	eV = aH
	eW = eM
	eX = aW
	eY = aI
	goto ac
ag:
	if cB != 0 {
		goto o
	}
	gf = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[407])))
	gg = m.G5
	if au != gg {
		goto be
	}
	gh = m.G5
	if f != gh {
		goto k
	}
	av = 1
l:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if av == al {
		aF = al
		aG = al
		aH = al
		aI = al
		goto ad
	}
	goto aR
h:
	I = m.Env.PyObject_RichCompare(m, f, at, int32(2))
	a = m.M
	if I == 0 {
		goto n
	}
	ga = m.G9
	if I == ga {
		goto ai
	}
	gb = m.G10
	if I == gb {
		goto ai
	}
	gc = m.G5
	if I != gc {
		goto bf
	}
ai:
	gd = m.G9
	bN = base.B2i32(I == gd)
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto aj
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	cA = 0
	if cA <= bN {
		cB = bN
		goto ag
	}
	a8 = 0
	a9 = cA
	ba = bL
	goto q
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = m.G29
	if bM == f6 {
		goto h
	}
	f7 = m.G28
	if bM != f7 {
		goto bh
	}
	if f == at {
		goto o
	}
	goto h
bh:
	f8 = m.G27
	if bM != f8 {
		goto h
	}
	if f == at {
		goto o
	}
	f9 = m.Env.PyUnicode_Equal(m, f, at)
	a = m.M
	cB = base.B2i32(f9 != 0)
	goto ag
bf:
	ge = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bN = ge
	goto bg
k:
	J = m.Env.PyObject_RichCompare(m, f, au, int32(2))
	a = m.M
	if J == 0 {
		goto n
	}
	gm = m.G9
	if J == gm {
		goto ak
	}
	gn = m.G10
	if J == gn {
		goto ak
	}
	gp = m.G5
	if J != gp {
		goto bi
	}
ak:
	gq = m.G9
	bP = base.B2i32(J == gq)
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	w = 0
	if bP < w {
		g = w
		l = w
		h = w
		n = w
		o = w
		p = bL
		i = w
		q = w
		r = w
		s = w
		t = w
		u = w
		v = w
		goto a
	}
	av = bP
	goto l
be:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gi = m.G29
	if bO == gi {
		goto k
	}
	gj = m.G28
	if bO != gj {
		goto bk
	}
	if f != au {
		goto k
	}
	av = 1
	goto l
bk:
	gk = m.G27
	if bO != gk {
		goto k
	}
	if f == au {
		av = 1
		goto l
	}
	gl = m.Env.PyUnicode_Equal(m, f, au)
	a = m.M
	av = base.B2i32(gl != 0)
	goto l
bi:
	gr = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bP = gr
	goto bj
aS:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bl
	}
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cK, gv)
	a = m.M
	if gw == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cL = Fn8485(m, bQ)
	a = m.M
	if cL == 0 {
		goto W
	}
	K = cL
	goto R
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cM + 1
bm:
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	am = bR
	cQ = b + 80
	U = bS
	cR = 1
	goto aU
aX:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	c3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[402])))
	bU = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[408])))
	gC = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bU, gC)
	a = m.M
	if ay == c2 {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	Q = ay
bq:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
br:
	c8 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	c9 = 0
	az = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483646), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	dc = 504
	if az == 0 {
		a6 = c9
		a7 = dc
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gJ = m.G21
	if gI == gJ {
		goto bs
	}
	aA = Q
	an = 0
	dh = b + 84
	di = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dj = 0
	e = Fn8476(m, aA, dh, di, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if an == dj {
		goto I
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if e == bX {
		a6 = bX
		a7 = dc
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gK = m.G5
	if e != gK {
		goto bu
	}
	dq = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[402])))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[406])))
	gM = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bY, gM)
	a = m.M
	if aB == 0 {
		goto bv
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dr + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	W = aB
	goto X
bo:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aq
	}
	gD = m.G16
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c5, gE)
	a = m.M
	if gF != 0 {
		goto bx
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	a6 = c6
	a7 = 504
	goto i
aq:
	bV = Fn8485(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	if bV != 0 {
		Q = bV
		goto bq
	}
	a6 = 0
	a7 = 504
	goto i
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bs:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dd + 1
by:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < de {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	aA = aQ
	an = bW
	dh = b + 80
	di = 2
	goto bt
bu:
	gS = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[409])))
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dv == 0 {
		goto bA
	}
	gU = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, e, du)
	a = m.M
	z = gU
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	dw = 507
	if z != 0 {
		goto bC
	}
	X = 0
	Y = e
	Z = dw
	goto b
bv:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto as
	}
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, ds, gO)
	a = m.M
	if gP != 0 {
		goto bD
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	gQ = m.G5
	X = dt
	Y = gQ
	Z = 506
	goto b
as:
	bZ = Fn8485(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	gR = m.G5
	if bZ != 0 {
		W = bZ
		goto X
	}
	X = 0
	Y = gR
	Z = 506
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	gV = m.Env.PyObject_GetAttr(m, e, du)
	a = m.M
	z = gV
	goto bB
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dx + 1
bE:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	j = m.Env.PyObject_VectorcallMethod(m, gX, b+80, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if dz < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
J:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	if j == aR {
		X = aR
		Y = e
		Z = dw
		goto b
	}
	gY = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[412])))
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dE == 0 {
		goto bG
	}
	g0 = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, H, dD)
	a = m.M
	A = g0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		e1 = aR
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = m.Env.PyObject_VectorcallMethod(m, g3, b+80, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if dG < 1073741824 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	if c == b2 {
		e1 = b2
		goto Z
	}
	g4 = m.G9
	if c == g4 {
		goto at
	}
	g5 = m.G10
	if c == g5 {
		goto at
	}
	g6 = m.G5
	if c != g6 {
		goto bK
	}
at:
	g7 = m.G9
	dM = base.B2i32(c == g7)
bL:
	if dM == 0 {
		aF = d
		aG = e
		aH = c
		aI = j
		goto ad
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bM:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, g9, b+80, int32(-2147483647), b3)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if k != 0 {
		goto bN
	}
	aX = d
	aY = b3
	aZ = e
	a0 = c
	a1 = 511
	a2 = j
	goto j
bF:
	b0 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dB = b0
bP:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto J
bO:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dA {
		goto J
	}
	dB = dA
	goto bP
bG:
	g1 = m.Env.PyObject_GetAttr(m, H, dD)
	a = m.M
	A = g1
	goto bH
bJ:
	b1 = dG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dI = b1
bR:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto K
bQ:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH
	goto bR
bK:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bL
	}
	aX = d
	aY = dK
	aZ = e
	a0 = c
	a1 = 510
	a2 = j
	goto j
bN:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	ha = m.G5
	if k != ha {
		goto bS
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR + 16426
	hb = m.G4
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dR+104538, b)
	a = m.M
	he = m.G5
	dT = 512
	dU = he
bT:
	ao = 0
	g = dQ
	l = d
	h = ao
	n = e
	o = c
	p = dT
	i = ao
	q = ao
	r = ao
	s = ao
	t = ao
	u = dU
	v = j
	goto a
bU:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = ap
	y = ap
bV:
	b4 = 0
	hj = Fn8723(m, R, hi, b+100, b+108, b+104, hh)
	a = m.M
	switch hj + 1 {
	case 0:
		g = b4
		l = d
		h = R
		n = e
		o = c
		p = dS
		i = ap
		q = b4
		r = b4
		s = x
		t = y
		u = k
		v = j
		goto a
	case 1:
		goto bW
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto L
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto L
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == dX {
		goto M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto M
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	hk = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[415])))
	hl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if d2 == d0 {
		goto bX
	}
	hm = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, H, d1)
	a = m.M
	E = hm
bY:
	if E == 0 {
		goto aa
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d5 == 0 {
		goto av
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto av
	}
	ho = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, aq)
	a = m.M
	B = ho
aw:
	if B == 0 {
		ch = E
		ci = ap
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d9 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ar = m.Env.PyObject_VectorcallMethod(m, ht, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if ea < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
N:
	if ar == 0 {
		goto aa
	}
	ee = 0
	hu = m.Env.PyObject_SetItem(m, k, aq, ar)
	a = m.M
	if ee <= hu {
		goto b1
	}
	ch = ee
	ci = 0
	goto G
bS:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[417])))
	R = Fn8724(m, k, hg, b+96, b+92)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	dS = 512
	if R != 0 {
		goto bU
	}
	dT = dS
	dU = k
	goto bT
bW:
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ek + 1
b2:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		b8 = ej
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	el = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aD = m.Env.PyObject_VectorcallMethod(m, hw, b+80, int32(-2147483645), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	aE = 0
	if aD == aE {
		b8 = aE
		goto az
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	hx = m.G11
	L = Fn8476(m, hx, b+84, -2147483647, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto aC
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	if L != 0 {
		goto b3
	}
	b8 = aE
az:
	aS = 0
	g = aS
	l = d
	h = b8
	n = e
	o = c
	p = 514
	i = aS
	q = aS
	r = aS
	s = x
	t = y
	u = k
	v = j
	goto a
bX:
	hn = m.Env.PyObject_GetAttr(m, H, d1)
	a = m.M
	E = hn
	goto bY
av:
	if d4 == 0 {
		goto b4
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if hp != 0 {
		hq = Fn8486(m, E, aq)
		a = m.M
		B = hq
		goto aw
	}
b4:
	hr = Fn8487(m, E, aq)
	a = m.M
	B = hr
	goto aw
b0:
	b6 = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ec = b6
b6:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto N
b5:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb
	goto b6
b1:
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	x = b5
	y = aq
	goto bV
b3:
	aT = Fn8769(m, L, k)
	a = m.M
	if aT == 0 {
		ce = 0
		cf = aE
		cg = 515
		goto H
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	b9 = 516
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		ce = 0
		cf = aE
		cg = b9
		goto H
	}
	eu = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[418])))
	hA = m.Env.PyDict_SetItem(m, C, hz, L)
	a = m.M
	if hA < eu {
		goto ab
	}
	hB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[419])))
	hC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if ew == 0 {
		goto b7
	}
	hD = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, H, ev)
	a = m.M
	V = hD
b8:
	if V == 0 {
		goto ab
	}
	ex = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[420])))
	hH = m.Env.PyDict_SetItem(m, C, hG, V)
	a = m.M
	if ex <= hH {
		goto b9
	}
	g = ex
	l = d
	h = C
	n = e
	o = c
	p = b9
	i = V
	q = 0
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
b7:
	hE = m.Env.PyObject_GetAttr(m, H, ev)
	a = m.M
	V = hE
	goto b8
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	ca = 517
	cb = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[406])))
	S = Fn8475(m, hJ)
	a = m.M
	if S == 0 {
		eA = 0
		g = cb
		l = d
		h = eA
		n = e
		o = c
		p = ca
		i = eA
		q = C
		r = L
		s = x
		t = y
		u = k
		v = j
		goto a
	}
	hK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[421])))
	hL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eC == 0 {
		goto ca
	}
	hM = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, S, eB)
	a = m.M
	aU = hM
cb:
	if aU != 0 {
		goto cc
	}
	g = cb
	l = d
	h = S
	n = e
	o = c
	p = ca
	i = 0
	q = C
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
ca:
	hN = m.Env.PyObject_GetAttr(m, S, eB)
	a = m.M
	aU = hN
	goto cb
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto aG
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	aV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aV == 0 {
		g = cb
		l = d
		h = 0
		n = e
		o = c
		p = ca
		i = aU
		q = C
		r = L
		s = x
		t = y
		u = k
		v = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = aU
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eF + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = C
	bd = d
	be = aV
	bf = e
	bg = c
	bh = C
	bi = L
	bj = x
	bk = y
	bl = k
	bm = j
	goto U
aH:
	aX = aF
	aY = 0
	aZ = aG
	a0 = aH
	a1 = 518
	a2 = aI
	goto j
a9:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto ce
	}
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eI, hR)
	a = m.M
	if hS == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eJ = Fn8485(m, cc)
	a = m.M
	if eJ == 0 {
		goto aH
	}
	N = eJ
	goto ae
ba:
	hW = m.Env.PyObject_GetAttr(m, N, eK)
	a = m.M
	aW = hW
	goto bb
cf:
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aW
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	bd = aF
	be = aK
	bf = aG
	bg = aH
	bh = as
	bi = as
	bj = as
	bk = as
	bl = as
	bm = aI
	goto U
bc:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK != 0 {
		goto cf
	}
	eP = cd
	goto bd
a7:
	h0 = m.Env.PyObject_GetAttr(m, W, e2)
	a = m.M
	a3 = h0
	goto a8
}
func Fn8946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, gL, b, cA, bG, bH, cB, bI, cC, bJ, cD, gM, gN, cE, gO, cF int32
	var gP, cG, bK, cH, gQ, cI, gR, cJ, bL, gS, aT, gT, gU, gV, aU, cK int32
	var cL, aV, cM, cN, aW, cO, bM, bN, bO, cP, gW, cQ, gX, cR, bP, gY int32
	var cS, gZ, cT, F, o, bQ, e, g0, cU, aX, cV, g1, Z, g2, cW, cX int32
	var cY, g3, g4, g5, aY, cZ, c0, aZ, c1, c2, c3, g6, c4, g7, g8, g9 int32
	var ha, c5, c6, c7, c8, bR, y, ac, k, c9, hb, hc, da, db, dc, a0 int32
	var a1, hd, dd, bS, de, df, dg, dh, di, he, bT, a2, a3, a4, dj, a5 int32
	var c, ad, a6, z, G, h, i, f, hf, hg, dk, hh, bU, dl, bV, dm int32
	var bW, dn, bX, do, dp, hi, hj, hk, ae, dq, dr, ds, dt, d, bY, du int32
	var dv, bZ, hl, hm, hn, dw, dx, a7, dy, ho, dz, a8, dA, dB, af, hp int32
	var hq, hr, hs, b0, dC, dD, dE, ht, hu, hv, a9, dF, ba, dG, p, hw int32
	var b1, H, ag, hx, hy, dH, dI, v, w, dJ, dK, dL, dM, hz, b2, dN int32
	var hA, hB, ah, dO, dP, dQ, dR, j, l, dS, hC, b3, hD, ai, dT, dU int32
	var hE, hF, hG, dV, A, hH, dW, hI, dX, hJ, hK, s, dY, dZ, d0, d1 int32
	var hL, hM, n, d2, b4, d3, d4, d5, P, d6, d7, hN, hO, hP, hQ, bb int32
	var hR, hS, aj, hT, hU, hV, d8, I, d9, hW, hX, ea, hY, hZ, ak, eb int32
	var ec, b5, h0, h1, ed, h2, ee, h3, h4, h5, ef, h6, eg, h7, h8, aa int32
	var Q, eh, ei, h9, ia, bc, ib, ic, id, ej, J, ek, ie, ig, ih, el int32
	var al, em, en, bd, ii, ij, eo, ep, eq, ik, b6, il, am, er, es, im int32
	var in, io, et, B, ip, eu, iq, ev, ir, is, g, ew, ex, ey, ez, eA int32
	var it, b7, iu, an, eB, eC, iv, iw, ix, eD, C, iy, eE, iz, eF, iA int32
	var iB, q, be, eG, eH, eI, iC, eJ, iD, eK, iE, iF, ab, eL, eM, iG int32
	var iH, ao, eN, eO, eP, eQ, eR, eS, iI, iJ, r, eT, eU, eV, eW, eX int32
	var eY, b8, eZ, e0, iK, iL, iM, iN, K, iO, e1, iP, e2, iQ, iR, t int32
	var e3, e4, e5, e6, iS, iT, x, e7, b9, e8, e9, fa, bf, fb, iU, iV int32
	var iW, iX, fc, fd, fe, ff, fg, iY, bg, iZ, i0, i1, fh, D, i2, bh int32
	var i3, i4, i5, fi, L, ca, i6, i7, i8, fj, i9, ja, fk, fl, fm, fn int32
	var fo, ap, fp, fq, fr, fs, cb, jb, jc, ft, fu, fv, bi, fw, jd, je int32
	var fx, fy, cc, cd, fz, bj, bk, bl, fA, fB, fC, fD, fE, fF, ce, cf int32
	var bm, cg, ch, ci, cj, ck, cl, cm, fG, fH, fI, fJ, fK, bn, bo, bp int32
	var bq, br, bs, bt, fL, bu, bv, bw, fM, aq, ar, as, at, cn, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, jf, fY, fZ, jg, jh, ji, f0 int32
	var N, au, R, av, aw, ax, ay, az, aA, aB, f1, f2, co, cp, cq, cr int32
	var cs, ct, cu, cv, S, cw, cx, bx, aC, aD, aE, aF, aG, T, aH, aI int32
	var aJ, aK, aL, f3, f4, f5, aM, E, aN, f6, f7, f8, f9, aO, aP, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, cy, gq int32
	var gr, gs, gt, gu, gv, jj, by, cz, bz, bA, bB, bC, gw, U, V, W int32
	var X, Y, gx, gy, gz, gA, gB, gC, gD, gE, O, u, bD, gF, gG, bE int32
	var gH, gI, bF, gJ, gK, aQ, aR int32
	var jk, jl int64
	_, _, _, _, _, _ = gV, g2, g5, hs, hv, ji
	aS = 0
	gL = m.G0
	b = gL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cA = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jl
	if l3 == aS {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto q
	}
	if bG == 0 {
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
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 20380
	g2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aZ
	}
	cW = Z + 5130
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	if l2 < 1 {
		goto a1
	}
	cX = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if l2 < 1 {
		goto a3
	}
	cY = Z + 21920
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	g3 = m.G12
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, Z+104287, b)
	a = m.M
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	c3 = m.G1
	Fn8828(m, c3+20346, 59, c3+1834)
	a = m.M
	aQ = 0
	aR = b
g:
	m.G0 = aR + 160
	return aQ
c:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+112))
	if bD == 0 {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gF {
		goto t
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gG
	if gG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
t:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+116))
	if bE == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gH {
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gI
	if gI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if bF == 0 {
		aQ = O
		aR = u
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gJ {
		aQ = O
		aR = u
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gK
	if gK != 0 {
		aQ = O
		aR = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aQ = O
	aR = u
	goto g
h:
	if V == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if Y == 0 {
		O = U
		u = b
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gD {
		O = U
		u = b
		goto c
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gE
	if gE != 0 {
		O = U
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = U
	u = b
	goto c
U:
	if 1073741823 < cz {
		U = by
		V = bz
		W = bA
		X = bB
		Y = bC
		goto h
	}
	gw = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		U = by
		V = bz
		W = bA
		X = bB
		Y = bC
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = by
	V = bz
	W = bA
	X = bB
	Y = bC
	goto h
V:
	gv = m.G1
	Fn8828(m, gv+20346, gr, gv+1834)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 0
	cz = jj
	bz = gq
	bA = gs
	bB = gt
	bC = gu
	goto U
W:
	cy = 0
	gq = gn
	gr = gp
	gs = cy
	gt = cy
	gu = cy
	goto V
y:
	g7 = m.G9
	if o == g7 {
		goto X
	}
	g8 = m.G10
	if o == g8 {
		goto X
	}
	g9 = m.G5
	if o != g9 {
		goto a5
	}
X:
	ha = m.G9
	c7 = base.B2i32(o == ha)
a6:
	if c7 == 0 {
		goto a7
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c8 + 1
	k = o
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hb = m.G32
	if c9 == hb {
		goto a8
	}
	hc = m.G31
	if c9 != hc {
		goto a9
	}
a8:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if da <= 1073741823 {
		goto ba
	}
	a5 = 0
	c = k
	ad = 0
z:
	a6 = 0
	z = a6
	G = a5
	h = a6
	i = a6
	f = a6
Y:
	if ad != 0 {
		goto bb
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hg = m.G32
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hf != hg {
		goto bc
	}
	if dk <= G {
		goto i
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(hh+G<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dl < 1073741824 {
		bW = bU
		dn = dl
		goto Z
	}
	bX = bU
aa:
	d = bX
	bY = G + 1
bd:
	if z == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if hl&4 == 0 {
		goto be
	}
	hm = m.G31
	if bZ == hm {
		goto bf
	}
	hn = m.G32
	if bZ != hn {
		goto bg
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw != 2 {
		af = dw
		goto ab
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dy {
		dz = dx
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dy + 1
	ho = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = ho
bh:
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		v = a7
		w = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	v = a7
	w = a8
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto ac
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if h == 0 {
		j = v
		l = w
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		j = v
		l = w
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM == 0 {
		dQ = v
		dR = w
		goto ad
	}
	j = v
	l = w
b:
	dS = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[424])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[425])))
	hD = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hC, b3, hD)
	a = m.M
	if ai == 0 {
		goto bi
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dT {
		A = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT + 1
	A = ai
ae:
	hH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[426])))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dX == 0 {
		goto bj
	}
	hJ = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, A, dW)
	a = m.M
	s = hJ
bk:
	dY = 77
	if s == 0 {
		bu = A
		bv = dY
		bw = i
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	n = m.Env.PyObject_VectorcallMethod(m, hM, b+128, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto B
	}
	b4 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		d4 = b4
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d3 {
		goto B
	}
	d4 = d3
bm:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	P = 0
	if n == P {
		bu = P
		bv = dY
		bw = i
		goto j
	}
	if i == 0 {
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto C
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[428])))
	if hO == 0 {
		goto ag
	}
	hP = m.G5
	if n != hP {
		goto bn
	}
	hQ = m.G1
	bb = m.Env.PyObject_Repr(m, j)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[429])))
	hS = m.G5
	aj = 78
	if bb == 0 {
		bu = P
		bv = aj
		bw = hS
		goto j
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hU = m.G27
	if hT == hU {
		I = bb
		goto bo
	}
	hV = m.G5
	d8 = Fn8947(m, bb, hR)
	a = m.M
	if d8 == 0 {
		bu = P
		bv = aj
		bw = hV
		goto j
	}
	I = d8
bo:
	d9 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	ea = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hZ = m.G5
	ak = Fn8945(m, b+128, 3, hY+28, ea<<25>>31+int32(uint32(ea)>>2)&7)
	a = m.M
	if ak == 0 {
		aq = P
		ar = aj
		as = hZ
		at = I
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	b5 = 0
	h0 = m.G40
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	Fn8864(m, h1, ak, b5)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	h2 = m.G5
	if 1073741823 < ed {
		fL = h2
		goto ai
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	h3 = m.G5
	if ee != 0 {
		fL = h3
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h4 = m.G5
	aq = 0
	ar = aj
	as = h4
	at = b5
k:
	cn = 0
	fN = cn
	fO = cn
	fP = aq
	fQ = ar
	fR = as
	fS = f
	fT = at
	fU = cn
bp:
	aC = j
	aD = fN
	aE = fO
	aF = fP
	aG = fQ
	T = c
	aH = l
	aI = fR
	aJ = fS
	aK = fT
	aL = fU
l:
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f3 {
		goto aj
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	f5 = aC
	aM = aF
	E = aE
	aN = aD
	f6 = aG
	f7 = aH
	f8 = aI
	f9 = aJ
	aO = aK
	aP = aL
bq:
	if aO == 0 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto D
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aM == 0 {
		goto E
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gc {
		goto E
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gd
	if gd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aP == 0 {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		goto F
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if E == 0 {
		goto G
	}
	gg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gg {
		goto G
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gh
	if gh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gk {
		goto I
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gl
	if gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	gq = f5
	gr = f6
	gs = f7
	gt = f8
	gu = f9
	goto V
br:
	c4 = m.G1
	Fn8828(m, c4+20346, 68, c4+1834)
	a = m.M
	O = bQ
	u = b
	goto c
ak:
	g6 = m.Env.PyList_Append(m, e, F)
	a = m.M
	if g6 != -1 {
		goto y
	}
	gn = 0
	gp = 70
	goto W
m:
	bQ = 0
	e = m.Env.PyList_New(m, bQ)
	a = m.M
	if e == bQ {
		goto br
	}
	g0 = m.G5
	if F == g0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU <= aX {
		goto ak
	}
	if aX <= cU>>1 {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g1+aX<<2))) = F
	goto y
Q:
	switch l2 + -1 {
	case 0:
		bM = 0
		bN = aS
		goto al
	case 1:
		cN = aS
		goto am
	case 2:
		goto bt
	default:
		goto aY
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto f
R:
	gM = m.G1
	gN = Fn8936(m, l3, l1+l2<<2, b+128, b+112, l2, bG, gM+20380)
	a = m.M
	if gN < 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE != 0 {
		bK = cE
		goto bu
	}
	gO = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cF {
		goto bv
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = cF + 1
bv:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	bK = cG
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cH != 0 {
		bL = cH
		goto bw
	}
	gQ = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cI {
		goto bx
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = cI + 1
bx:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	bL = cJ
bw:
	if l2 != 0 {
		F = bK
		o = bL
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gS != 0 {
		F = bK
		o = bL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT + 20380
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT + 104833
	gT = m.G12
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aT+104287, b+80)
	a = m.M
	goto q
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cD {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cD + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	goto R
T:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cC + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	goto S
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	goto T
al:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cP {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cP + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if bM != 0 {
		bP = bM
		goto bC
	}
	gW = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < cQ {
		goto bD
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = cQ + 1
bD:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	bP = cR
bC:
	if bN != 0 {
		F = bP
		o = bN
		goto m
	}
	gY = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cS {
		goto bE
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cS + 1
bE:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	F = bP
	o = cT
	goto m
am:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	bM = aW
	bN = cN
	goto al
bt:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	cN = aV
	goto am
aZ:
	cW = Z + 5883
	goto a0
a1:
	cX = 1
	goto a2
a3:
	cY = Z + 104833
	goto a4
an:
	gn = gm
	gp = 72
	goto W
a5:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if c6 < c5 {
		gm = c5
		goto an
	}
	c7 = c6
	goto a6
a7:
	bR = 0
	y = m.Env.PyList_New(m, bR)
	a = m.M
	if y == bR {
		gm = bR
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		k = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	if ac == 1073741823 {
		k = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = y
	goto d
J:
	bx = 0
	aC = d
	aD = bx
	aE = bx
	aF = bx
	aG = cw
	T = c
	aH = h
	aI = i
	aJ = f
	aK = cx
	aL = bx
	goto l
ao:
	S = 0
	if cr == S {
		f5 = co
		aM = cp
		E = S
		aN = S
		f6 = cq
		f7 = cs
		f8 = ct
		f9 = cu
		aO = cv
		aP = S
		goto bq
	}
	aC = co
	aD = S
	aE = S
	aF = cp
	aG = cq
	T = cr
	aH = cs
	aI = ct
	aJ = cu
	aK = cv
	aL = S
	goto l
e:
	f1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f1 {
		goto ap
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f2
	if f2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	co = au
	cp = aA
	cq = av
	cr = aw
	cs = ax
	ct = ay
	cu = az
	cv = aB
	goto ao
aq:
	if 1073741823 < bT {
		a5 = a2
		c = a3
		ad = a4
		goto z
	}
	dj = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		a5 = a2
		c = a3
		ad = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a5 = a2
	c = a3
	ad = a4
	goto z
a9:
	a0 = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if a0 != 0 {
		goto bH
	}
	a1 = 0
	de = a1
	df = a1
	dg = a1
	dh = a1
bI:
	di = 0
	au = 0
	R = k
	av = 72
	aw = de
	ax = df
	ay = dg
	az = dh
	aA = di
	aB = di
	goto e
ba:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	dc = 0
	bT = db
	a2 = dc
	a3 = k
	a4 = dc
	goto aq
bJ:
	he = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = he
	a2 = -1
	a3 = a0
	a4 = dd
	goto aq
bH:
	hd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hd)+112))
	if dd != 0 {
		goto bJ
	}
	bS = 0
	de = a0
	df = bS
	dg = bS
	dh = bS
	goto bI
ar:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto as
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	jf = Fn8937(m)
	a = m.M
	if jf != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fV
	fY = m.G1
	if H != 0 {
		goto bL
	}
	fZ = 21920
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	jg = m.G22
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, fY+45284, b+64)
	a = m.M
bK:
	f0 = 74
	N = 0
	if H == N {
		aC = d
		aD = N
		aE = N
		aF = N
		aG = f0
		T = c
		aH = h
		aI = i
		aJ = f
		aK = N
		aL = N
		goto l
	}
	au = d
	R = H
	av = f0
	aw = c
	ax = h
	ay = i
	az = f
	aA = N
	aB = N
	goto e
at:
	fM = 0
	aq = fM
	ar = 77
	as = i
	at = fM
	goto k
j:
	aq = bu
	ar = bv
	as = bw
	at = 0
	goto k
ai:
	aq = 0
	ar = aj
	as = fL
	at = b5
	goto k
n:
	fN = bn
	fO = bo
	fP = bp
	fQ = bq
	fR = n
	fS = br
	fT = bs
	fU = bt
	goto bp
au:
	bn = fG
	bo = 0
	bp = fH
	bq = fI
	br = f
	bs = fJ
	bt = fK
	goto n
K:
	fG = 0
	fH = cj
	fI = ck
	fJ = cl
	fK = cm
	goto au
L:
	cj = cg
	ck = ch
	cl = ci
	cm = 0
	goto K
o:
	cg = P
	ch = bm
	ci = 0
	goto L
M:
	cg = 0
	ch = ce
	ci = cf
	goto L
av:
	bm = 80
	goto o
aw:
	cj = g
	ck = fF
	cl = 0
	cm = g
	goto K
ax:
	fF = 80
	goto aw
ay:
	fE = 0
	bn = fE
	bo = fE
	bp = fA
	bq = fB
	br = r
	bs = fC
	bt = fD
	goto n
p:
	fA = bj
	fB = bk
	fC = bl
	fD = 0
	goto ay
N:
	fz = 0
	bn = fz
	bo = fz
	bp = fb
	bq = 82
	br = r
	bs = cc
	bt = cd
	goto n
az:
	fy = 0
	cc = fy
	cd = fy
	goto N
aA:
	cc = D
	cd = 0
	goto N
aB:
	bj = 0
	bk = bf
	bl = cb
	goto p
bN:
	fx = 0
	co = j
	cp = fx
	cq = 84
	cr = c
	cs = l
	ct = n
	cu = r
	cv = fx
	goto ao
i:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if ds <= 1073741823 {
		goto bO
	}
	U = e
	V = z
	W = h
	X = i
	Y = f
	goto h
bb:
	do = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if do != 0 {
		d = do
		bY = G
		goto bd
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto i
	}
	hi = m.G23
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn8865(m, dp, hj)
	a = m.M
	if hk != 0 {
		goto bP
	}
	ae = 0
	aC = z
	aD = ae
	aE = ae
	aF = ae
	aG = 72
	T = c
	aH = h
	aI = i
	aJ = f
	aK = ae
	aL = ae
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dn + 1
	bX = bW
	goto aa
bc:
	if dk <= G {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16+G<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		bX = bV
		goto aa
	}
	bW = bV
	dn = dm
	goto Z
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bO:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	by = e
	cz = dt
	bz = z
	bA = h
	bB = i
	bC = f
	goto U
ad:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = dQ
	l = dR
	goto b
be:
	hz = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[432])))
	dN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dN {
		ah = b2
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dN + 1
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[432])))
	ah = hB
bQ:
	if h != 0 {
		goto bR
	}
	j = d
	l = ah
	goto b
bS:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	H = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H != 0 {
		goto bT
	}
	fV = 0
	goto ar
aD:
	cw = 74
	cx = 0
	goto J
bg:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p != 0 {
		goto bS
	}
	goto aD
bU:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dF + 1
bV:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dG {
		v = a9
		w = ba
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dG + 1
	v = a9
	w = ba
	goto a
ab:
	if af < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+104371, b+32)
	a = m.M
	goto aD
bf:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dB == 2 {
		goto bU
	}
	af = dB
	goto ab
bW:
	b0 = 0
	dC = 74
	if af < b0 {
		cw = dC
		cx = b0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	dD = m.G1
	if af == 1 {
		goto bX
	}
	dE = 21920
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD + dE
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dD+45284, b+48)
	a = m.M
	cw = dC
	cx = b0
	goto J
bX:
	dE = 104833
	goto bY
bT:
	ag = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		fV = 1
		goto ar
	}
	hx = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	hy = Fn8939(m, hx)
	a = m.M
	if !(0 <= hy) {
		au = d
		R = H
		av = 74
		aw = c
		ax = h
		ay = i
		az = f
		aA = p
		aB = ag
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		v = H
		w = ag
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI != 0 {
		v = H
		w = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = H
	w = ag
	goto a
bR:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(dO <= 1073741823) {
		j = d
		l = ah
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		j = d
		l = ah
		goto b
	}
	dQ = d
	dR = ah
	goto ad
bi:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bZ
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dU, hF)
	a = m.M
	if hG == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dV = Fn8831(m, b3)
	a = m.M
	if dV == 0 {
		goto at
	}
	A = dV
	goto ae
bj:
	hK = m.Env.PyObject_GetAttr(m, A, dW)
	a = m.M
	s = hK
	goto bk
ag:
	eq = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[424])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[433])))
	il = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ik, b6, il)
	a = m.M
	if am == 0 {
		goto b0
	}
	er = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < er {
		B = am
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = er + 1
	B = am
aE:
	ip = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[434])))
	iq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if ev == 0 {
		goto b1
	}
	ir = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, B, eu)
	a = m.M
	g = ir
b2:
	if g != 0 {
		goto b3
	}
	ew = 0
	au = j
	R = B
	av = 80
	aw = c
	ax = l
	ay = n
	az = f
	aA = ew
	aB = ew
	goto e
bn:
	h5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[435])))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if eg == 0 {
		goto b4
	}
	h7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, n, ef)
	a = m.M
	aa = h7
b5:
	Q = 79
	if aa == 0 {
		bm = Q
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	h9 = m.G5
	if aa != h9 {
		goto ag
	}
	ia = m.G1
	bc = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bc == 0 {
		bm = Q
		goto o
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[429])))
	ic = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	id = m.G27
	if ic == id {
		J = bc
		goto b6
	}
	ej = Fn8947(m, bc, ib)
	a = m.M
	if ej == 0 {
		bm = Q
		goto o
	}
	J = ej
b6:
	ek = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	ih = *(*int32)(unsafe.Add(a, uint32(J)+8))
	el = *(*int32)(unsafe.Add(a, uint32(J)+16))
	al = Fn8945(m, b+128, 3, ih+28, el<<25>>31+int32(uint32(el)>>2)&7)
	a = m.M
	if al != 0 {
		goto b7
	}
	cj = P
	ck = Q
	cl = 0
	cm = J
	goto K
b4:
	h8 = m.Env.PyObject_GetAttr(m, n, ef)
	a = m.M
	aa = h8
	goto b5
b7:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	bd = 0
	ii = m.G40
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	Fn8864(m, ij, al, bd)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eo {
		ce = Q
		cf = bd
		goto M
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ep
	if ep != 0 {
		ce = Q
		cf = bd
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	cg = 0
	ch = Q
	ci = bd
	goto L
b0:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b8
	}
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, es, in)
	a = m.M
	if io == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	et = Fn8831(m, b6)
	a = m.M
	if et == 0 {
		goto av
	}
	B = et
	goto aE
b1:
	is = m.Env.PyObject_GetAttr(m, B, eu)
	a = m.M
	g = is
	goto b2
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ex {
		goto aH
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ey
	if ey != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ez + 1
b9:
	eA = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[424])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[433])))
	iu = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, it, b7, iu)
	a = m.M
	if an == 0 {
		goto ca
	}
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		C = an
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eB + 1
	C = an
aI:
	iy = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[434])))
	iz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eF == 0 {
		goto cb
	}
	iA = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, C, eE)
	a = m.M
	q = iA
cc:
	be = 80
	if q != 0 {
		goto cd
	}
	fG = C
	fH = g
	fI = be
	fJ = 0
	fK = g
	goto au
ca:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ce
	}
	iv = m.G16
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, eC, iw)
	a = m.M
	if ix == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eD = Fn8831(m, b7)
	a = m.M
	if eD == 0 {
		goto ax
	}
	C = eD
	goto aI
cb:
	iB = m.Env.PyObject_GetAttr(m, C, eE)
	a = m.M
	q = iB
	goto cc
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto aJ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eI + 1
cf:
	iC = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[435])))
	iD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eK == 0 {
		goto cg
	}
	iE = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, n, eJ)
	a = m.M
	ab = iE
ch:
	if ab != 0 {
		goto ci
	}
	eL = 0
	bn = eL
	bo = q
	bp = g
	bq = be
	br = f
	bs = eL
	bt = g
	goto n
cg:
	iF = m.Env.PyObject_GetAttr(m, n, eJ)
	a = m.M
	ab = iF
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	eM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	ao = m.Env.PyObject_VectorcallMethod(m, iH, b+128, int32(-2147483644), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto aK
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eR {
		goto aM
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eS
	if eS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if ao == 0 {
		fF = be
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	r = m.Env.PyObject_VectorcallMethod(m, iJ, b+128, int32(-2147483646), int32(0))
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto aN
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto aO
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto aP
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	b8 = 0
	if r == b8 {
		ce = be
		cf = b8
		goto M
	}
	if f == 0 {
		goto O
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[428])))
	if iL == 0 {
		goto aQ
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[433])))
	K = Fn8820(m, iN)
	a = m.M
	if K != 0 {
		goto cj
	}
	bj = 0
	bk = 81
	bl = b8
	goto p
aQ:
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fv <= bi {
		goto aR
	}
	if bi <= fv>>1 {
		goto aR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fw {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fw + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi + 1
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jd+bi<<2))) = r
	z = j
	G = bY
	h = l
	i = n
	f = r
	goto Y
cj:
	iO = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[434])))
	iP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if e2 == 0 {
		goto cl
	}
	iQ = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, K, e1)
	a = m.M
	t = iQ
cm:
	if t != 0 {
		goto cn
	}
	e3 = 0
	au = j
	R = K
	av = 81
	aw = c
	ax = l
	ay = n
	az = r
	aA = e3
	aB = e3
	goto e
cl:
	iR = m.Env.PyObject_GetAttr(m, K, e1)
	a = m.M
	t = iR
	goto cm
cn:
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e6 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e6 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	x = m.Env.PyObject_VectorcallMethod(m, iT, b+128, int32(-2147483646), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e7 {
		goto P
	}
	b9 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		e9 = b9
		goto cp
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e8 {
		goto P
	}
	e9 = e8
cp:
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	bf = 81
	fb = 0
	if x == 0 {
		bj = fb
		bk = bf
		bl = 0
		goto p
	}
	iU = m.G9
	if x == iU {
		goto aT
	}
	iV = m.G10
	if x == iV {
		goto aT
	}
	iW = m.G5
	if x != iW {
		goto cq
	}
aT:
	iX = m.G9
	fe = base.B2i32(x == iX)
cr:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	if fe != 0 {
		goto aQ
	}
	iY = m.G1
	bg = m.Env.PyObject_Repr(m, l)
	a = m.M
	if bg == 0 {
		goto az
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[429])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	i1 = m.G27
	if i0 == i1 {
		D = bg
		goto cs
	}
	fh = Fn8947(m, bg, iZ)
	a = m.M
	if fh == 0 {
		goto az
	}
	D = fh
cs:
	i2 = m.G1
	bh = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bh == 0 {
		goto aA
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[429])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	i5 = m.G27
	if i4 == i5 {
		L = bh
		goto ct
	}
	fi = Fn8947(m, bh, i3)
	a = m.M
	if fi == 0 {
		goto aA
	}
	L = fi
ct:
	ca = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	fj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	i9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fl = 25
	fm = 31
	fn = 2
	fo = 7
	ap = Fn8945(m, b+128, 5, i9+ja+44, fk<<(uint(fl)%32)>>(uint(fm)%32)+int32(uint32(fk)>>(uint(fn)%32))&fo|(fj<<(uint(fl)%32)>>(uint(fm)%32)+int32(uint32(fj)>>(uint(fn)%32))&fo))
	a = m.M
	if ap == 0 {
		cc = D
		cd = L
		goto N
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto aV
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fq
	if fq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aV:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aW
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	cb = 0
	jb = m.G40
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	Fn8864(m, jc, ap, cb)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bj = 0
	bk = bf
	bl = cb
	goto p
cq:
	fc = 0
	fd = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fc <= fd {
		fe = fd
		goto cr
	}
	fA = 0
	fB = bf
	fC = x
	fD = fc
	goto ay
aR:
	je = m.Env.PyList_Append(m, e, r)
	a = m.M
	if je != -1 {
		z = j
		G = bY
		h = l
		i = n
		f = r
		goto Y
	}
	goto bN
bL:
	fZ = 104833
	goto bM
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, cw, b, cx, ak, al, av, cy, cz, s, V, cA, cB, cC, W, aw int32
	var e, cD, ax, cE, ay, cF, X, cG, cH, cI, az, aA, cJ, k, cK, cL int32
	var cM, cN, aB, aC, aD, aE, aF, aG, aH, aI, cO, aJ, cP, aK, cQ, cR int32
	var d, aL, cS, am, cT, H, aM, aN, cU, cV, cW, aO, h, cX, aP, cY int32
	var aQ, cZ, c0, f, x, aR, aS, aT, an, c1, aU, c2, c3, c4, c5, Y int32
	var aV, aW, aX, aY, c6, Z, aZ, a0, a1, a2, i, c7, a3, c8, a4, c9 int32
	var da, a5, db, ao, dc, dd, a6, c, a7, a8, a9, ba, bb, de, bc, df int32
	var bd, dg, dh, be, bf, bg, bh, di, bi, dj, bj, dk, dl, bk, bl, bm int32
	var bn, dm, dn, j, bo, bp, do, dp, dq, dr, bq, ds, br, dt, du, g int32
	var bs, bt, ap, dv, dw, l, bu, bv, bw, bx, aq, dx, dy, I, by, ar int32
	var bz, bA, bB, dz, dA, aa, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var as, dB, dC, J, bM, bN, dD, dE, ab, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, dF, dG, ac, bX, bY, bZ, b0, dH, b1, dI, b2, dJ, dK, dL int32
	var dM, b3, b4, b5, b6, b7, b8, b9, ca, dN, cb, K, L, N, O, P int32
	var Q, y, t, z, A, B, C, r, cc, cd, ce, cf, ad, ae, af, ag int32
	var ah, cg, ch, R, S, T, ai, ci, at, cj, o, p, q, ck, D, E int32
	var F, G, cl, cm, u, v, w, cn, co, cp, cq, cr, cs, n, aj, ct int32
	var cu, cv, U int32
	var dO int64
	_, _ = cC, cI
	au = 0
	cw = m.G0
	b = cw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	cx = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	if l3 == au {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 31193
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 104833
	cG = m.G12
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, X+104287, b)
	a = m.M
b:
	cv = m.G1
	Fn9652(m, cv+31163, 792, cv+2501)
	a = m.M
	U = 0
h:
	m.G0 = b + 80
	return U
r:
	if k != 0 {
		goto S
	}
	cr = 793
T:
	cs = m.G1
	Fn9652(m, cs+31163, cr, cs+2501)
	a = m.M
	n = 0
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		U = n
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		U = n
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		U = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	U = n
	goto h
U:
	cJ = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	k = cJ
	goto r
V:
	if s == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
l:
	cD = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[443])))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if ay == 0 {
		goto U
	}
	cF = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	k = cF
	goto r
p:
	if l2 != 1 {
		goto R
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	e = W
	goto l
q:
	cy = m.G1
	cz = Fn9778(m, l3, l1+l2<<2, b+64, b+60, l2, ak, cy+31193)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz < 0 {
		goto V
	}
	if l2 != 0 {
		e = s
		goto l
	}
	if s != 0 {
		e = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 31193
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104833
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+104287, b+32)
	a = m.M
	goto b
Q:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto q
S:
	cK = m.G9
	if k == cK {
		goto s
	}
	cL = m.G10
	if k == cL {
		goto s
	}
	cM = m.G5
	if k != cM {
		goto Y
	}
s:
	cN = m.G9
	aD = base.B2i32(k == cN)
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if aD == 0 {
		goto aa
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		n = aG
		goto c
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	n = aI
	goto c
i:
	if u == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		n = v
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		n = v
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		n = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = v
	goto c
j:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		u = D
		v = E
		w = G
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		u = D
		v = E
		w = G
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = D
	v = E
	w = G
	goto i
a:
	ck = m.G1
	Fn9652(m, ck+31163, p, ck+2501)
	a = m.M
	D = o
	E = 0
	F = d
	G = q
	goto j
u:
	cj = 0
	o = cj
	p = 795
	q = cj
	goto a
k:
	ci = m.G1
	Fn9652(m, ci+31163, ai, ci+2501)
	a = m.M
	at = 0
	if S == at {
		u = R
		v = at
		w = T
		goto i
	}
	D = R
	E = at
	F = S
	G = T
	goto j
v:
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cg {
		R = ad
		S = ae
		T = af
		ai = ag
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	if ch != 0 {
		R = ad
		S = ae
		T = af
		ai = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = ad
	S = ae
	T = af
	ai = ag
	goto k
d:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if r == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if C == 0 {
		R = y
		S = z
		T = A
		ai = B
		goto k
	}
	ad = y
	ae = z
	af = A
	ag = B
	ah = C
	goto v
e:
	y = 0
	t = K
	z = L
	A = N
	B = O
	C = P
	r = Q
	goto d
ab:
	c1 = m.G1
	aU = m.G5
	c2 = m.G12
	if f != aU {
		goto ac
	}
	b7 = c1 + 56954
	b8 = c2
	b9 = aU
	ca = 0
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, dN, b7)
	a = m.M
	K = h
	L = d
	N = 0
	O = x
	P = b9
	Q = ca
	goto e
x:
	an = 0
	K = aR
	L = aS
	N = an
	O = aT
	P = an
	Q = an
	goto e
Y:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aB <= aC {
		aD = aC
		goto Z
	}
	aR = k
	aS = aB
	aT = 793
	goto x
aa:
	cO = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[444])))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aK == 0 {
		goto ae
	}
	cQ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	d = cQ
af:
	if d != 0 {
		goto ag
	}
	cr = 794
	goto T
ae:
	cR = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	d = cR
	goto af
ag:
	aL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[445])))
	am = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[446])))
	cT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cS, am, cT)
	a = m.M
	if H == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		h = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
	h = H
y:
	cX = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[447])))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aQ == 0 {
		goto ai
	}
	cZ = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, e, aP)
	a = m.M
	f = cZ
aj:
	x = 795
	if f != 0 {
		goto ab
	}
	aR = h
	aS = d
	aT = x
	goto x
ah:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ak
	}
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aN, cV)
	a = m.M
	if cW == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aO = Fn9665(m, am)
	a = m.M
	if aO == 0 {
		goto u
	}
	h = aO
	goto y
ai:
	c0 = m.Env.PyObject_GetAttr(m, e, aP)
	a = m.M
	f = c0
	goto aj
z:
	cb = 0
	K = h
	L = d
	N = cb
	O = x
	P = cb
	Q = i
	goto e
ac:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G11
	if c3 != c4 {
		goto al
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c5 != 1 {
		goto am
	}
	i = f
f:
	c7 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[448])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+64))
	if a4 == 0 {
		goto an
	}
	c9 = m.G1
	da = m.Env.Py_EnterRecursiveCall(m, c9+11065)
	a = m.M
	if da != 0 {
		goto z
	}
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, h, a3, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		c = a5
		goto A
	}
	db = m.G1
	ao = 0
	dc = m.G19
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == ao {
		goto ao
	}
	K = h
	L = d
	N = 0
	O = x
	P = ao
	Q = i
	goto e
B:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = a2
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	c6 = m.G11
	Z = Fn9646(m, c6, b+68, -2147483647)
	a = m.M
	if Z != 0 {
		goto ap
	}
	aZ = 0
	y = aY
	t = h
	z = d
	A = aZ
	B = x
	C = f
	r = aZ
	goto d
am:
	Y = m.Env.PyDict_Copy(m, f)
	a = m.M
	if Y == 0 {
		aV = 0
		K = h
		L = d
		N = aV
		O = x
		P = f
		Q = aV
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		i = Y
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX == 0 {
		a2 = Y
		goto B
	}
	i = Y
	goto f
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		i = Z
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		i = Z
		goto f
	}
	a2 = Z
	goto B
ao:
	b7 = db + 43629
	b8 = dc
	b9 = ao
	ca = i
	goto ad
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aq:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[444])))
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bd == 0 {
		goto ar
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, e, bc, c)
	a = m.M
	be = dg
as:
	bf = 0
	if bf <= be {
		goto at
	}
	ad = c
	ae = d
	af = bf
	ag = 795
	ah = c
	goto v
an:
	a6 = m.Env.PyObject_Call(m, h, a3, i)
	a = m.M
	if a6 == 0 {
		goto z
	}
	c = a6
	goto A
ar:
	dh = m.Env.PyObject_SetAttr(m, e, bc, c)
	a = m.M
	be = dh
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	di = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[447])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bj == 0 {
		goto au
	}
	dk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, e, bi, 0)
	a = m.M
	bk = dk
av:
	bl = 0
	if bl <= bk {
		goto aw
	}
	o = c
	p = 796
	q = bl
	goto a
au:
	dl = m.Env.PyObject_SetAttr(m, e, bi, int32(0))
	a = m.M
	bk = dl
	goto av
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
ax:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if j == 0 {
		o = c
		p = 798
		q = 0
		goto a
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[450])))
	dq = m.Env.PyObject_HasAttrWithError(m, c, dp)
	a = m.M
	switch dq + 1 {
	case 0:
		o = c
		p = 799
		q = j
		goto a
	case 1:
		goto ay
	default:
	}
	dr = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[450])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if br == 0 {
		goto az
	}
	dt = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	g = dt
aA:
	if g != 0 {
		goto aB
	}
	o = c
	p = 800
	q = j
	goto a
g:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bW = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483645), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if ac != 0 {
		goto aD
	}
	o = c
	p = 803
	q = j
	goto a
H:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto g
ay:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
aF:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	J = m.Env.PyObject_VectorcallMethod(m, dC, b+64, int32(-2147483647), as)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if J != 0 {
		goto aG
	}
	y = c
	t = c
	z = d
	A = j
	B = 802
	C = as
	r = 0
	goto d
az:
	du = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	g = du
	goto aA
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
aI:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, dw, b+64, int32(-2147483647), ap)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bw = 800
	if l == 0 {
		y = c
		t = g
		z = d
		A = j
		B = bw
		C = ap
		r = g
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
aJ:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	I = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483647), aq)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto o
	}
	ar = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		bA = ar
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz
aK:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if I == 0 {
		y = c
		t = g
		z = d
		A = j
		B = bw
		C = aq
		r = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aa = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	if aa == 0 {
		o = c
		p = 800
		q = j
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	if bJ == 0 {
		bU = aa
		goto H
	}
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, dE, b+64, int32(-2147483646), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if ab == 0 {
		o = c
		p = 802
		q = j
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto g
	}
	bU = ab
	goto H
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	dH = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[443])))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if b2 == 0 {
		goto aL
	}
	dJ = m.G9
	dK = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, e, b1, dJ)
	a = m.M
	b3 = dK
aM:
	if 0 <= b3 {
		goto aN
	}
	o = c
	p = 805
	q = j
	goto a
aL:
	dL = m.G9
	dM = m.Env.PyObject_SetAttr(m, e, b1, dL)
	a = m.M
	b3 = dM
	goto aM
aN:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		D = c
		E = b4
		F = d
		G = j
		goto j
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	D = c
	E = b6
	F = d
	G = j
	goto j
}
func Fn11221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, fU, b, cc, aI, cd, bn, ce, bo, cf, bp, cg, fV, fW, bq, ch int32
	var br, ci, bs, cj, aJ, fX, fY, fZ, f0, f1, ck, cl, bt, bu, f2, bv int32
	var bw, ae, af, f3, f4, f5, f6, cm, f7, f8, f9, bx, cn, ga, by, gb int32
	var an, co, cp, gc, gd, ge, cq, gf, bz, gg, cr, cs, ct, x, gh, gi int32
	var aK, aL, cu, cv, cw, cx, ao, ag, cy, cz, c, cA, cB, cC, cD, cE int32
	var gj, gk, cF, cG, bA, cH, C, cI, bB, gl, gm, n, cJ, cK, gn, bC int32
	var cL, bD, gp, gq, o, cM, bE, cN, cO, cP, gr, cQ, cR, gs, gt, j int32
	var cS, bF, cT, cU, cV, cW, gu, cX, D, gv, bG, E, gw, cY, bH, cZ int32
	var bI, c0, gx, F, r, s, c1, gy, gz, t, c2, c3, c4, gA, c5, c6 int32
	var c7, c8, c9, da, gB, db, gC, dc, gD, gE, dd, de, df, ap, aq, gF int32
	var G, y, gG, dg, gH, gI, gJ, gK, gL, bJ, dh, bK, di, gM, dj, bL int32
	var dk, gN, gO, bM, gP, aM, dl, aN, dm, dn, gQ, do, gR, dp, aO, dq int32
	var dr, ds, dt, du, gS, dv, gT, dw, gU, gV, dx, dy, gW, gX, aP, gY int32
	var dz, gZ, aQ, aR, ar, bN, d, aS, g0, aT, k, ah, ai, h, aj, i int32
	var H, v, I, g1, g2, dA, g3, bO, dB, bP, dC, dD, bQ, aU, bR, dE int32
	var g4, g5, g6, dF, dG, dH, e, J, dI, dJ, dK, dL, g7, g8, p, dM int32
	var dN, dO, dP, dQ, g9, ha, g, dR, bS, dS, dT, dU, dV, dW, as, hb int32
	var bT, K, hc, dX, bU, dY, bV, dZ, hd, L, N, O, d0, d1, d2, d3 int32
	var he, hf, hg, hh, l, aV, hi, hj, hk, d4, bW, d5, d6, bX, d7, d8 int32
	var d9, hl, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, hm, bY, hn int32
	var at, el, em, ho, hp, hq, bZ, z, hr, hs, aW, aX, en, eo, ep, eq int32
	var er, ak, au, es, f, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ht int32
	var b0, hu, av, eD, eE, hv, hw, hx, b1, A, hy, hz, aY, aZ, eF, eG int32
	var eH, eI, aw, al, eJ, eK, u, eL, eM, eN, eO, eP, eQ, hA, hB, hC int32
	var hD, eR, eS, eT, eU, eV, eW, eX, eY, hE, eZ, hF, e0, hG, e1, hH int32
	var a0, P, Q, R, S, w, T, U, hI, e2, e3, hJ, hK, b2, a1, a2 int32
	var a3, a4, b3, b4, b5, b6, b7, e4, e5, e6, e7, e8, e9, fa, fb, b8 int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, a5, fm, fn, a6, fo, fp int32
	var a7, fq, fr, hL, ax, am, ay, az, aA, aB, aC, aD, aE, hM, a8, b9 int32
	var a9, ba, bb, bc, bd, ca, be, bf, fs, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var B, q, bg, fH, fI, bh, fJ, fK, bi, fL, fM, aF, bj, hN, hO, hP int32
	var bk, fN, fO, bl, fP, fQ, bm, fR, fS, fT, aG, aH int32
	var hQ, hR int64
	_, _ = fZ, hP
	cb = 0
	fU = m.G0
	b = fU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cc = m.G1
	hQ = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	if l3 == cb {
		goto X
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto d
	}
	if aI == 0 {
		goto X
	}
	cd = l1 + l2<<2
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 47539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 21920
	fX = m.G12
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, aJ+104287, b)
	a = m.M
e:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto n
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fP {
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fQ
	if fQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fR {
		goto o
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fS
	if fS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
o:
	fT = m.G1
	Fn11017(m, fT+47534, 537, fT+2551)
	a = m.M
	aG = 0
	aH = b
f:
	m.G0 = aH + 112
	return aG
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fN {
		goto e
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fO
	if fO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + 47539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj + 21920
	hN = m.G12
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, bj+104287, b+32)
	a = m.M
	goto d
aG:
	aF = af + 2
	goto b
aH:
	aF = af + 3
	goto b
aI:
	aF = l2 + bu
	goto b
g:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	cn = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[458])))
	by = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[459])))
	gb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ga, by, gb)
	a = m.M
	if an == bx {
		goto aJ
	}
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = co + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = an
aL:
	gh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gi = m.G21
	if gh == gi {
		goto aM
	}
	ao = x
	ag = 0
	cy = b + 68
	cz = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	c = Fn11007(m, ao, cy, cz)
	a = m.M
	if ag == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gj = m.G1
	if c != 0 {
		goto aO
	}
	a1 = 0
	a2 = cC
	a3 = gj + 2551
	a4 = 544
q:
	b3 = a1
	b4 = a2
	b5 = a3
	b6 = a4
	b7 = 0
ab:
	e4 = 0
	e5 = b3
	e6 = e4
	e7 = b4
	e8 = b5
	e9 = b6
	fa = e4
	fb = b7
aP:
	b8 = 0
	fc = b8
	fd = e5
	fe = e6
	ff = b8
	fg = e7
	fh = b8
	fi = e8
	fj = e9
	fk = fa
	fl = fb
aQ:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a7 == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	hL = m.G1
	Fn11017(m, hL+47534, fj, fi)
	a = m.M
	ax = fc
	am = fd
	ay = 0
	az = fe
	aA = ff
	aB = fg
	aC = fh
	aD = fk
	aE = fl
u:
	if am == 0 {
		V = ax
		W = ay
		X = b
		Y = az
		Z = aA
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		goto v
	}
	hM = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = ax
	b9 = am
	a9 = ay
	ba = az
	bb = aA
	bc = aB
	bd = aC
	ca = hM
	be = aD
	bf = aE
aR:
	if 1073741823 < ca {
		V = a8
		W = a9
		X = b
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		ad = bf
		goto v
	}
	fs = ca + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fs
	if fs != 0 {
		V = a8
		W = a9
		X = b
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		ad = bf
		goto v
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	V = a8
	W = a9
	X = b
	Y = ba
	Z = bb
	aa = bc
	ab = bd
	ac = be
	ad = bf
v:
	if aa == 0 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto w
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fu
	if fu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if Y == 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fz {
		goto z
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fA
	if fA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fB {
		goto A
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fC
	if fC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if V == 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fD {
		goto B
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fE
	if fE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if ab == 0 {
		B = W
		q = X
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fF {
		B = W
		q = X
		goto h
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fG
	if fG != 0 {
		B = W
		q = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	B = W
	q = X
h:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if bg == 0 {
		goto C
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto C
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if bh == 0 {
		goto D
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fJ {
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fK
	if fK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if bi == 0 {
		aG = B
		aH = q
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fL {
		aG = B
		aH = q
		goto f
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fM
	if fM != 0 {
		aG = B
		aH = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aG = B
	aH = q
	goto f
ac:
	ck = 3
	cl = l2 & ck
	if cl == ck {
		bw = l2
		goto aS
	}
	bt = b + 88 + l2<<2
	bu = 0
aT:
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if f2 == 0 {
		goto aI
	}
	bv = bu + 1
	if cl^bv != 3 {
		bt = bt + 4
		bu = bv
		goto aT
	}
	bw = l2 + bv
aS:
	if uint32(l2) < 3 {
		goto g
	}
	ae = b + 88 + bw<<2
	af = bw
aU:
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if f3 == 0 {
		aF = af
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if f4 != 0 {
		goto aV
	}
	aF = af + 1
	goto b
aD:
	f0 = m.G1
	f1 = Fn11118(m, l3, cd, b+64, b+88, l2, aI, f0+47539)
	a = m.M
	if f1 < 0 {
		goto d
	}
	goto ac
X:
	if l2 != 3 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	goto g
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	fV = m.G1
	fW = Fn11118(m, l3, cd, b+64, b+88, l2, aI, fV+47539)
	a = m.M
	if fW < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto ac
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	goto Y
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ce {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ce + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	goto Z
aV:
	f5 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if f5 == 0 {
		goto aG
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if f6 == 0 {
		goto aH
	}
	cm = af + 4
	if cm != 3 {
		ae = ae + 16
		af = cm
		goto aU
	}
	goto g
aJ:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ad
	}
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cp, gd)
	a = m.M
	if ge != 0 {
		goto a2
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	gf = m.G1
	cr = cq
	cs = gf + 2551
	ct = 544
a3:
	a1 = cr
	a2 = 0
	a3 = cs
	a4 = ct
	goto q
ad:
	bz = Fn11023(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	gg = m.G1
	if bz != 0 {
		x = bz
		goto aL
	}
	cr = 0
	cs = gg + 2551
	ct = 544
	goto a3
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cu + 1
a4:
	cv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cv + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	ao = aL
	ag = aK
	cy = b + 64
	cz = 3
	goto aN
aO:
	gk = m.G5
	if c != gk {
		goto a6
	}
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		B = cF
		q = b
		goto h
	}
	bA = m.G5
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cH
	C = 0
	a8 = C
	b9 = bA
	a9 = bA
	ba = C
	bb = C
	bc = C
	bd = C
	ca = cH
	be = C
	bf = C
	goto aR
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a7:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto af
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	gn = m.G1
	bC = 548
	if n == 0 {
		a1 = c
		a2 = bB
		a3 = gn + 2551
		a4 = bC
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cL + 1
a8:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto E
	}
	bE = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		cO = bE
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN
a9:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gr = m.G1
	if o == 0 {
		a1 = c
		a2 = bD
		a3 = gr + 2551
		a4 = bC
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
ba:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	j = m.Env.PyObject_VectorcallMethod(m, gt, b+64, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if cS < 1073741824 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
F:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	gu = m.G1
	if j != 0 {
		goto bc
	}
	b3 = c
	b4 = 0
	b5 = gu + 2551
	b6 = bC
	b7 = cW
	goto ab
bb:
	bF = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cU = bF
be:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
bd:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT
	goto be
bc:
	cX = b + 68
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bG = gv
bf:
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	if E == 0 {
		goto bg
	}
	gw = m.G5
	if E != gw {
		goto bh
	}
bg:
	cY = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if cY != 0 {
		bG = cY
		goto bf
	}
	bH = 0
	F = bH
	r = bH
	s = bH
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c1 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	t = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	gA = m.G1
	if t == c4 {
		goto bk
	}
	if r == 0 {
		goto G
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if F == 0 {
		goto H
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	gB = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < db {
		goto bl
	}
	gC = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC))) = db + 1
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = m.G32
	if dc == gD {
		goto bm
	}
	gE = m.G31
	if dc != gE {
		goto bn
	}
bm:
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		bN = dd
		d = c
		aS = dd
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
	df = 0
	bN = df
	d = c
	aS = df
ah:
	g0 = m.G5
	aT = 0
	k = aT
	ah = aT
	ai = aT
	h = aT
	aj = bN
	i = g0
c:
	H = ah
	v = ai
	I = aj
bo:
	if aS != 0 {
		goto bp
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = m.G32
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g1 != g2 {
		goto bq
	}
	if dA <= I {
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g3+I<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dB < 1073741824 {
		dD = dB
		bQ = bO
		goto ai
	}
	aU = bO
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	e = aU
	J = I + 1
br:
	if H == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dK + 1
bs:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	p = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483647), dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		goto ak
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dO = 556
	if p != 0 {
		goto bt
	}
	P = h
	Q = dO
	R = i
	S = e
	w = d
	T = v
	U = k
a:
	hI = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if e2 <= 1073741823 {
		goto bu
	}
	b2 = hI + 2551
al:
	fc = U
	fd = c
	fe = S
	ff = T
	fg = j
	fh = P
	fi = b2
	fj = Q
	fk = R
	fl = t
	goto aQ
bh:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ + 1
bv:
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c0 + 1
bw:
	gx = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	r = bI
	s = gx
	goto bi
j:
	ar = 0
	ax = ar
	am = c
	ay = aR
	az = ar
	aA = ar
	aB = j
	aC = du
	aD = ar
	aE = ar
	goto u
bn:
	gW = m.G1
	gX = m.G5
	aP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aP != 0 {
		goto bx
	}
	e5 = c
	e6 = 0
	e7 = j
	e8 = gW + 2551
	e9 = 555
	fa = gX
	fb = t
	goto aP
bk:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(D)+88))
	gF = m.G22
	if aq == ap {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gF)))
	if G != y {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = 0
	aN = aq
bz:
	dm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
K:
	gQ = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < do {
		goto bA
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = do + 1
bA:
	dp = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = F
	if aO == 0 {
		goto L
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	if r == 0 {
		goto M
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	du = 0
	gS = m.G5
	if s == du {
		aR = gS
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	gT = m.G5
	if 1073741823 < dv {
		aR = gT
		goto j
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	gU = m.G5
	if dw != 0 {
		aR = gU
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	gV = m.G5
	aR = gV
	goto j
k:
	if t != 0 {
		goto bB
	}
	dx = 550
bC:
	if t != 0 {
		goto bD
	}
	dy = gA + 2551
bE:
	Fn11019(m, D, r, F, s)
	a = m.M
	b3 = c
	b4 = j
	b5 = dy
	b6 = dx
	b7 = ap
	goto ab
by:
	gG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gG)+84))
	if dg&67108864 == 0 {
		goto bF
	}
	gH = Fn11028(m, G, y)
	a = m.M
	bM = gH
am:
	if bM == 0 {
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(D)+88))
	aM = gP
an:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = dl
	if aM == dl {
		goto K
	}
	aN = aM
	goto bz
bF:
	gI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+84))
	if -1 < gJ {
		goto l
	}
	if -1 < dg {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if gK&1073741824 == 0 {
		goto l
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if gL&64 == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if bJ == 0 {
		goto bG
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if dh < 1 {
		goto k
	}
	bK = bJ + 16
	di = dh
bH:
	gM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if gM == y {
		aM = aq
		goto an
	}
	dj = di + -1
	if dj == 0 {
		goto k
	}
	bK = bK + 4
	di = dj
	goto bH
l:
	gO = m.Env.PyErr_GivenExceptionMatches(m, G, y)
	a = m.M
	bM = gO
	goto am
bG:
	bL = G
bI:
	if bL == 0 {
		goto bJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dk != y {
		bL = dk
		goto bI
	}
	aM = aq
	goto an
bJ:
	gN = m.G18
	bM = base.B2i32(y == gN)
	goto am
bB:
	dx = 0
	goto bC
bD:
	dy = 0
	goto bE
bx:
	gY = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	gZ = m.G5
	if dz != 0 {
		bN = -1
		d = aP
		aS = dz
		goto ah
	}
	aQ = 0
	P = aQ
	Q = 555
	R = gZ
	S = aQ
	w = aP
	T = aQ
	U = aQ
	goto a
N:
	P = h
	Q = 562
	R = i
	S = e
	w = d
	T = g
	U = l
	goto a
m:
	P = f
	Q = a0
	R = i
	S = e
	w = d
	T = g
	U = l
	goto a
bK:
	ax = l
	am = c
	ay = f
	az = e
	aA = g
	aB = j
	aC = f
	aD = i
	aE = t
	goto u
ao:
	hr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hs = m.G21
	if hr == hs {
		goto bL
	}
	er = -2147483647
	ak = 0
	au = z
	es = cX
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	f = Fn11007(m, au, es, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if ak == 0 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ev {
		goto ap
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ew
	if ew != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ex
	if f == ex {
		goto N
	}
	if h == 0 {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eA = m.G5
	if f == eA {
		k = l
		ah = e
		ai = g
		h = eA
		aj = J
		goto c
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	eC = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[458])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[464])))
	hu = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ht, b0, hu)
	a = m.M
	if av == eB {
		goto bN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eD {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eD + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	A = av
bP:
	hy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hz = m.G21
	if hy == hz {
		goto bQ
	}
	aw = A
	al = 0
	eJ = -2147483647
	eK = cX
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	u = Fn11007(m, aw, eK, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if al == 0 {
		goto Q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		goto Q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eM
	if eM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	eQ = 565
	if u == eP {
		a0 = eQ
		goto m
	}
	hA = m.G9
	if u == hA {
		goto ar
	}
	hB = m.G10
	if u == hB {
		goto ar
	}
	hC = m.G5
	if u != hC {
		goto bS
	}
ar:
	hD = m.G9
	eS = base.B2i32(u == hD)
bT:
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eV
	if eS == eV {
		goto bU
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eW + 1
bV:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eX {
		goto at
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	if eY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	goto bK
bW:
	Fn11019(m, as, O, L, N)
	a = m.M
	P = h
	Q = 558
	R = i
	S = e
	w = d
	T = g
	U = k
	goto a
bX:
	if k == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ec
	if O == ec {
		goto S
	}
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ed {
		goto S
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ee
	if ee != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if L == 0 {
		goto T
	}
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if N == 0 {
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ej
	ek = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[458])))
	bY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[465])))
	hn = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bY, hn)
	a = m.M
	if at == ej {
		goto bY
	}
	el = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < el {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = el + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	z = at
	goto ao
i:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dH + 1
b0:
	ax = k
	am = c
	ay = i
	az = H
	aA = v
	aB = j
	aC = h
	aD = i
	aE = t
	goto u
bp:
	bR = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if bR != 0 {
		e = bR
		J = I
		goto br
	}
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto i
	}
	g4 = m.G23
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = Fn11044(m, dE, g5)
	a = m.M
	if g6 != 0 {
		goto b1
	}
	P = h
	Q = 555
	R = i
	S = H
	w = d
	T = v
	U = k
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dD + 1
	aU = bQ
	goto aj
bq:
	if dA <= I {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+16+I<<2)))
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dC {
		aU = bP
		goto aj
	}
	dD = dC
	bQ = bP
	goto ai
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dP + 1
b2:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	g = m.Env.PyObject_VectorcallMethod(m, ha, b+64, int32(-2147483647), dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if dR < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if g != 0 {
		goto b4
	}
	P = h
	Q = dO
	R = i
	S = e
	w = d
	T = v
	U = k
	goto a
b3:
	bS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dT = bS
b6:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto V
b5:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto V
	}
	dT = dS
	goto b6
b4:
	if v == 0 {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(as)+92))
	bT = hb
b7:
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	if K == 0 {
		goto b8
	}
	hc = m.G5
	if K != hc {
		goto b9
	}
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if dX != 0 {
		bT = dX
		goto b7
	}
	bU = 0
	L = bU
	N = bU
	O = bU
ca:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+52))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+56))
	if d2 == 0 {
		goto av
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if d3 == 0 {
		goto av
	}
	he = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, g, t)
	a = m.M
	l = he
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l != 0 {
		goto bX
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	hi = m.G41
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn11016(m, as, hj)
	a = m.M
	if hk == aV {
		goto bW
	}
	d4 = m.G1
	Fn11017(m, d4+47534, 558, d4+2551)
	a = m.M
	Fn11018(m, as, b+108, b+100, b+104)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d7 {
		goto ay
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = d8
	if d8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ay:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
	hl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10992(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	Fn11019(m, as, O, L, N)
	a = m.M
	H = e
	v = g
	I = J
	goto bo
b9:
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dY + 1
cb:
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dZ + 1
cc:
	hd = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	N = hd
	O = bV
	goto ca
av:
	if d1 == 0 {
		goto cd
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	if hf != 0 {
		hg = Fn11123(m, g, t)
		a = m.M
		l = hg
		goto aw
	}
cd:
	hh = Fn11124(m, g, t)
	a = m.M
	l = hh
	goto aw
bY:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto az
	}
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, em, hp)
	a = m.M
	if hq != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto N
az:
	bZ = Fn11023(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if bZ != 0 {
		z = bZ
		goto ao
	}
	goto N
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bL:
	aW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < en {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = en + 1
cf:
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eo + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	er = 2
	ak = aW
	au = aX
	es = b + 64
	goto bM
bN:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aB
	}
	hv = m.G16
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, eE, hw)
	a = m.M
	if hx != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a0 = 565
	goto m
aB:
	b1 = Fn11023(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	if b1 != 0 {
		A = b1
		goto bP
	}
	a0 = 565
	goto m
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bQ:
	aY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF + 1
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eG + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	eH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	aw = aZ
	al = aY
	eJ = 2
	eK = b + 64
	goto bR
bS:
	eR = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eR < 0 {
		a0 = eQ
		goto m
	}
	eS = eR
	goto bT
bU:
	hE = m.G5
	if i != hE {
		k = l
		ah = e
		ai = g
		h = f
		aj = J
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eZ {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ + 1
ck:
	hF = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < e0 {
		k = l
		ah = e
		ai = g
		h = f
		aj = J
		i = f
		goto c
	}
	hG = m.G5
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = e1
	if e1 != 0 {
		k = l
		ah = e
		ai = g
		h = f
		aj = J
		i = f
		goto c
	}
	hH = m.G5
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	k = l
	ah = e
	ai = g
	h = f
	aj = J
	i = f
	goto c
bu:
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	hJ = m.G1
	if e3 != 0 {
		b2 = hJ + 2551
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	hK = m.G1
	b2 = hK + 2551
	goto al
}
