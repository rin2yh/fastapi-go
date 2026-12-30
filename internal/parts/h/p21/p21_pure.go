//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p20"
	"math"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32) int32 {
	a := m.M
	var fs, f, aZ, a0, q, B, a1, a2, ft, a3, a4, a5, a6, fu, d, fv int32
	var a7, c, fw, fx, fy, U, fz, a8, fA, a9, ba, bb, fB, fC, fD, V int32
	var fE, bc, fF, bd, g, C, fG, fH, be, bf, fI, bg, fJ, W, bh, bi int32
	var bj, bk, fK, bl, fL, bm, fM, bn, fN, bo, fO, fP, fQ, X, fR, bp int32
	var fS, bq, br, bs, fT, fU, fV, Y, fW, bt, fX, bu, h, D, fY, fZ int32
	var bv, bw, f0, bx, f1, Z, by, bz, bA, bB, f2, bC, f3, bD, f4, bE int32
	var f5, bF, f6, f7, f8, aa, f9, bG, ga, bH, bI, bJ, gb, gc, gd, ab int32
	var ge, bK, gf, bL, i, E, gg, gh, bM, bN, gi, bO, gj, ac, bP, bQ int32
	var bR, bS, gk, bT, gl, bU, gm, bV, gn, bW, gp, gq, gr, ad, gs, bX int32
	var gt, bY, bZ, b0, gu, gv, gw, ae, gx, b1, gy, b2, j, F, gz, gA int32
	var b3, b4, gB, b5, gC, af, b6, b7, b8, b9, gD, ca, gE, cb, gF, cc int32
	var gG, cd, gH, gI, gJ, ag, gK, ce, gL, cf, cg, ch, gM, r, ci, cj int32
	var gN, G, gO, gP, ck, ah, gQ, gR, gS, cl, gT, gU, gV, s, cm, ai int32
	var aj, cn, gW, H, gX, gY, gZ, co, cp, g0, cq, g1, cr, g2, cs, g3 int32
	var ct, g4, g5, g6, ak, g7, cu, g8, cv, cw, cx, cy, g9, ha, hb, cz int32
	var cA, cB, hc, cC, al, cD, hd, cE, he, am, hf, cF, hg, cG, k, cH int32
	var cI, hh, I, hi, hj, cJ, an, hk, hl, hm, cK, hn, ho, hp, t, cL int32
	var ao, ap, cM, hq, J, hr, hs, ht, cN, cO, hu, cP, cQ, hv, cR, hw int32
	var cS, hx, cT, hy, hz, hA, aq, hB, cU, hC, cV, cW, cX, cY, hD, hE int32
	var hF, cZ, c0, c1, hG, c2, ar, c3, hH, c4, hI, hJ, hK, as, hL, c5 int32
	var hM, c6, c7, c8, hN, at, hO, c9, hP, da, l, db, dc, hQ, K, hR int32
	var hS, dd, au, hT, hU, hV, de, hW, hX, hY, u, df, av, aw, dg, hZ int32
	var L, h0, h1, h2, dh, di, h3, dj, dk, h4, dl, h5, dm, h6, dn, h7 int32
	var h8, h9, ax, ia, do, ib, dp, ay, dq, dr, ic, id, ie, ds, dt, du int32
	var ig, dv, N, dw, ih, dx, ii, ij, ik, az, il, dy, im, dz, dA, in int32
	var dB, dC, io, ip, aA, iq, dD, dE, ir, is, dF, it, aB, iu, iv, iw int32
	var ix, dG, iy, dH, iz, aC, iA, iB, e, dI, iC, iD, dJ, iE, iF, iG int32
	var aD, iH, dK, iI, dL, dM, dN, dO, iJ, iK, iL, dP, dQ, dR, iM, dS int32
	var aE, dT, iN, dU, iO, iP, iQ, aF, iR, iS, iT, dV, iU, iV, v, dW int32
	var dX, iW, iX, iY, dY, iZ, dZ, d0, i0, d1, i1, i2, d2, i3, aG, i4 int32
	var d3, i5, d4, n, d5, d6, i6, O, i7, i8, d7, aH, i9, ja, jb, d8 int32
	var jc, jd, je, w, d9, aI, aJ, ea, jf, P, jg, jh, ji, eb, ec, jj int32
	var ed, ee, jk, ef, jl, eg, jm, eh, jn, jo, jp, aK, jq, ei, jr, ej int32
	var ek, el, em, js, jt, ju, en, eo, ep, jv, eq, aL, er, jw, es, jx int32
	var jy, jz, aM, jA, jB, jC, et, jD, jE, x, eu, ev, jF, jG, jH, ew int32
	var jI, ex, ey, jJ, ez, jK, jL, eA, jM, jN, jO, aN, jP, eB, jQ, eC int32
	var eD, jR, eE, jS, aO, jT, eF, jU, eG, o, eH, eI, jV, Q, jW, jX int32
	var eJ, aP, jY, jZ, j0, eK, j1, j2, j3, y, eL, aQ, aR, eM, j4, R int32
	var j5, j6, j7, eN, eO, j8, eP, eQ, j9, eR, ka, eS, kb, eT, kc, kd int32
	var ke, aS, kf, eU, kg, eV, eW, eX, eY, kh, ki, kj, eZ, e0, e1, kk int32
	var e2, aT, e3, kl, e4, km, kn, ko, aU, kp, kq, kr, e5, ks, kt, z int32
	var e6, e7, ku, kv, kw, e8, kx, e9, fa, ky, fb, kz, kA, fc, kB, aV int32
	var kC, fd, kD, fe, p, ff, fg, kE, S, kF, kG, fh, aW, kH, kI, kJ int32
	var fi, kK, kL, kM, A, fj, aX, aY, fk, kN, T, kO, kP, kQ, fl, fm int32
	var kR, fn, fo, kS, fp, kT, fq, b, fr, kU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fK, f2, gk, gD, gQ, g0, hk, hu, hT, h3, i0, i9, jj, jJ, jY, j8
	_, _, _ = ky, kH, kR
	fs = m.G0
	f = fs - 16
	m.G0 = f
	aZ = l0 + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 + 1
	if a0 == 4000 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto am
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	d = 0
	fv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fv != 0 {
		b = d
		goto a
	}
	a7 = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(a7)))
	fw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != fw {
		U = c
		goto an
	}
	fx = Fn64(m, l0)
	a = m.M
	if fx < 0 {
		goto ao
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = fy
an:
	fz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(fz+U<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fA != 25 {
		a9 = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	a9 = a8
ap:
	ba = a9
aq:
	if ba == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != fB {
		V = bb
		goto ar
	}
	fC = Fn64(m, l0)
	a = m.M
	if fC < 0 {
		goto as
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = fD
ar:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(fE+V<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fF != 22 {
		bd = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	bd = bc
at:
	g = bd
au:
	if g == 0 {
		goto w
	}
	C = 0
	fG = *(*int32)(unsafe.Add(a, _consts[2]))
	fH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	be = 16
	bf = *(*int32)(unsafe.Add(a, uint32(g+be)))
	fI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bg = *(*int32)(unsafe.Add(a, uint32(g+24)))
	fJ = m.G0
	W = fJ - be
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = C
	bh = -5
	if bf == bh {
		goto av
	}
	bi = bf + 1
aw:
	bj = -5
	if bg == bj {
		goto ax
	}
	bk = bg + 1
ay:
	fK = Fn89(m, l0, fG, fH, bi, fI, bk, 17030585, C)
	a = m.M
	m.G0 = W + 16
	bl = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*int32)(unsafe.Add(a, uint32(fL+88)))
	if bm == bl {
		bn = bl
		goto az
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = fM
az:
	if bn == 0 {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = C
a:
	fr = l0 + 88
	kU = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = kU + -1
	m.G0 = f + 16
	return b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fu, 16891482)
	a = m.M
	goto v
am:
	B = m.G0
	a1 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	a2 = 8192
	if uint32(a1+a2) < uint32(B) {
		a6 = 0
		goto aA
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if ft != 0 {
		a4 = 1
		a5 = a1
		goto aB
	}
	Fn4007(m, q)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	a4 = base.B2i32(uint32(B) <= uint32(a3+a2))
	a5 = a3
aB:
	a6 = a4 & base.B2i32(uint32(a5+-16384) <= uint32(B))
aA:
	m.G0 = B
	if a6 == 0 {
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	fN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fN != 0 {
		b = d
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bo != fO {
		X = bo
		goto aC
	}
	fP = Fn64(m, l0)
	a = m.M
	if fP < 0 {
		goto aD
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = fQ
aC:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(fR+X<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fS != 25 {
		bq = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	bq = bp
aE:
	br = bq
aF:
	if br == 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bs != fT {
		Y = bs
		goto aG
	}
	fU = Fn64(m, l0)
	a = m.M
	if fU < 0 {
		goto aH
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = fV
aG:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(fW+Y<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if fX != 54 {
		bu = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bu = bt
aI:
	h = bu
aJ:
	if h == 0 {
		goto x
	}
	D = 0
	fY = *(*int32)(unsafe.Add(a, _consts[2]))
	fZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bv = 16
	bw = *(*int32)(unsafe.Add(a, uint32(h+bv)))
	f0 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bx = *(*int32)(unsafe.Add(a, uint32(h+24)))
	f1 = m.G0
	Z = f1 - bv
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = D
	by = -5
	if bw == by {
		goto aK
	}
	bz = bw + 1
aL:
	bA = -5
	if bx == bA {
		goto aM
	}
	bB = bx + 1
aN:
	f2 = Fn89(m, l0, fY, fZ, bz, f0, bB, 17030914, D)
	a = m.M
	m.G0 = Z + 16
	bC = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*int32)(unsafe.Add(a, uint32(f3+88)))
	if bD == bC {
		bE = bC
		goto aO
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = f4
aO:
	if bE == 0 {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = D
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ba = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto au
av:
	bi = bh
	goto aw
ax:
	bk = bj
	goto ay
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f5 != 0 {
		b = d
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != f6 {
		aa = bF
		goto aP
	}
	f7 = Fn64(m, l0)
	a = m.M
	if f7 < 0 {
		goto aQ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = f8
aP:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(f9+aa<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ga != 25 {
		bH = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bH = bG
aR:
	bI = bH
aS:
	if bI == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != gb {
		ab = bJ
		goto aT
	}
	gc = Fn64(m, l0)
	a = m.M
	if gc < 0 {
		goto aU
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = gd
aT:
	ge = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(ge+ab<<2)))
	gf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if gf != 11 {
		bL = 0
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	bL = bK
aV:
	i = bL
aW:
	if i == 0 {
		goto y
	}
	E = 0
	gg = *(*int32)(unsafe.Add(a, _consts[2]))
	gh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bM = 16
	bN = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	gi = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	gj = m.G0
	ac = gj - bM
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = E
	bP = -5
	if bN == bP {
		goto aX
	}
	bQ = bN + 1
aY:
	bR = -5
	if bO == bR {
		goto aZ
	}
	bS = bO + 1
a0:
	gk = Fn89(m, l0, gg, gh, bQ, gi, bS, 17030724, E)
	a = m.M
	m.G0 = ac + 16
	bT = 0
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(gl+88)))
	if bU == bT {
		bV = bT
		goto a1
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = gm
a1:
	if bV == 0 {
		b = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = E
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = 0
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto aJ
aK:
	bz = by
	goto aL
aM:
	bB = bA
	goto aN
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gn != 0 {
		b = d
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bW != gp {
		ad = bW
		goto a2
	}
	gq = Fn64(m, l0)
	a = m.M
	if gq < 0 {
		goto a3
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = gr
a2:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(gs+ad<<2)))
	gt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gt != 25 {
		bY = 0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad + 1
	bY = bX
a4:
	bZ = bY
a5:
	if bZ == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b0 != gu {
		ae = b0
		goto a6
	}
	gv = Fn64(m, l0)
	a = m.M
	if gv < 0 {
		goto a7
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = gw
a6:
	gx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(gx+ae<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(b1)))
	if gy != 26 {
		b2 = 0
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	b2 = b1
a8:
	j = b2
a9:
	if j == 0 {
		goto z
	}
	F = 0
	gz = *(*int32)(unsafe.Add(a, _consts[2]))
	gA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	b3 = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(j+b3)))
	gB = *(*int32)(unsafe.Add(a, uint32(j+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	gC = m.G0
	af = gC - b3
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = F
	b6 = -5
	if b4 == b6 {
		goto ba
	}
	b7 = b4 + 1
bb:
	b8 = -5
	if b5 == b8 {
		goto bc
	}
	b9 = b5 + 1
bd:
	gD = Fn89(m, l0, gz, gA, b7, gB, b9, 17022199, F)
	a = m.M
	m.G0 = af + 16
	ca = 0
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, uint32(gE+88)))
	if cb == ca {
		cc = ca
		goto be
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	cc = gF
be:
	if cc == 0 {
		b = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = F
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto aW
aX:
	bQ = bP
	goto aY
aZ:
	bS = bR
	goto a0
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gG != 0 {
		b = d
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cd != gH {
		ag = cd
		goto bf
	}
	gI = Fn64(m, l0)
	a = m.M
	if gI < 0 {
		goto bg
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = gJ
bf:
	gK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(gK+ag<<2)))
	gL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if gL != 25 {
		cf = 0
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	cf = ce
bh:
	cg = cf
bi:
	if cg == 0 {
		goto A
	}
	ch = 0
	gM = Fn67(m, ch, 24, l0)
	a = m.M
	if gM == ch {
		goto A
	}
	r = 0
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = 17022293
	gN = m.G0
	G = gN - 16
	m.G0 = G
	gO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gO == r {
		goto bj
	}
	gP = Fn4469(m)
	a = m.M
	if gP != 0 {
		goto f
	}
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ck != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = r
	ah = 0
	gQ = Fn89(m, l0, ci, ah, ah, ah, -1, cj, r)
	a = m.M
f:
	m.G0 = G + 16
	cq = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(g1+88)))
	if cr == cq {
		cs = cq
		goto bl
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = g2
bl:
	if cs == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bZ = 0
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto a9
ba:
	b7 = b6
	goto bb
bc:
	b9 = b8
	goto bd
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g3 != 0 {
		b = d
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ct != g4 {
		ak = ct
		goto bm
	}
	g5 = Fn64(m, l0)
	a = m.M
	if g5 < 0 {
		goto bn
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = g6
bm:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(g7+ak<<2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if g8 != 25 {
		cv = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	cv = cu
bo:
	cw = cv
bp:
	if cw == 0 {
		goto g
	}
	cx = l0 + 88
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy + 1
	if cy == 4000 {
		goto bq
	}
	g9 = Fn5331(m)
	a = m.M
	ha = Fn4006(m, g9, 1)
	a = m.M
	if ha == 0 {
		goto br
	}
bq:
	Fn95(m, l0)
	a = m.M
br:
	hb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hb != 0 {
		goto B
	}
	cz = l0 + 8
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn297(m, l0)
	a = m.M
	if cB != 0 {
		al = cB
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	hc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hc != 0 {
		goto B
	}
	cC = Fn192(m, l0)
	a = m.M
	if cC != 0 {
		al = cC
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cA
B:
	al = 0
C:
	cD = l0 + 88
	hd = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = hd + -1
	if al == 0 {
		goto g
	}
	cE = 0
	he = Fn66(m, cE, 25, l0)
	a = m.M
	if he == cE {
		goto g
	}
	am = 0
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*int32)(unsafe.Add(a, uint32(hf+88)))
	if cF == am {
		cG = am
		goto bs
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	cG = hg
bs:
	if cG != 0 {
		cP = am
		goto bt
	}
	k = 0
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	cI = 17021888
	hh = m.G0
	I = hh - 16
	m.G0 = I
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi == k {
		goto bu
	}
	hj = Fn4469(m)
	a = m.M
	if hj != 0 {
		goto h
	}
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cJ != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	an = 0
	hk = Fn89(m, l0, cH, an, an, an, -1, cI, k)
	a = m.M
h:
	m.G0 = I + 16
	cP = k
bt:
	cQ = 0
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*int32)(unsafe.Add(a, uint32(hv+88)))
	if cR == cQ {
		cS = cQ
		goto bw
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	cS = hw
bw:
	if cS == 0 {
		b = cP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cg = 0
	goto bi
bk:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if gR != ck {
		goto D
	}
	gS = Fn64(m, l0)
	a = m.M
	if -1 < gS {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
E:
	cm = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if cm != -1 {
		goto bx
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != cn {
		goto by
	}
	H = 0
i:
	gX = *(*int32)(unsafe.Add(a, uint32(s+24)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	gY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	gZ = *(*int32)(unsafe.Add(a, uint32(s+20)))
	co = gX + 1
	if co != 0 {
		goto bz
	}
	cp = -1
bA:
	g0 = Fn89(m, l0, ci, gY, H, gZ, cp, cj, r)
	a = m.M
	goto f
bB:
	gU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU+gT<<2)))
	s = gV
	goto E
D:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if cl != 0 {
		s = cl
		goto E
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto bB
bx:
	H = cm + 1
	goto i
by:
	if cn == 0 {
		H = aj - 0
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ai+2708)))
	H = aj - gW
	goto i
bz:
	cp = co
	goto bA
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	hx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hx != 0 {
		b = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cT != hy {
		aq = cT
		goto bC
	}
	hz = Fn64(m, l0)
	a = m.M
	if hz < 0 {
		goto bD
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = hA
bC:
	hB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(hB+aq<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if hC != 25 {
		cV = 0
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq + 1
	cV = cU
bE:
	cW = cV
bF:
	if cW == 0 {
		goto e
	}
	cX = l0 + 88
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY + 1
	if cY == 4000 {
		goto bG
	}
	hD = Fn5331(m)
	a = m.M
	hE = Fn4006(m, hD, 1)
	a = m.M
	if hE == 0 {
		goto bH
	}
bG:
	Fn95(m, l0)
	a = m.M
bH:
	hF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hF != 0 {
		goto F
	}
	cZ = l0 + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = Fn297(m, l0)
	a = m.M
	if c1 != 0 {
		ar = c1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	hG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hG != 0 {
		goto F
	}
	c2 = Fn192(m, l0)
	a = m.M
	if c2 != 0 {
		ar = c2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c0
F:
	ar = 0
G:
	c3 = l0 + 88
	hH = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = hH + -1
	if ar == 0 {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c4 != hI {
		as = c4
		goto bI
	}
	hJ = Fn64(m, l0)
	a = m.M
	if hJ < 0 {
		goto bJ
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = hK
bI:
	hL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hL+as<<2)))
	hM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hM != 22 {
		c6 = 0
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = as + 1
	c6 = c5
bK:
	c7 = c6
bL:
	if c7 == 0 {
		goto e
	}
	c8 = 0
	hN = Fn66(m, c8, 26, l0)
	a = m.M
	if hN == c8 {
		goto e
	}
	at = 0
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*int32)(unsafe.Add(a, uint32(hO+88)))
	if c9 == at {
		da = at
		goto bM
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = hP
bM:
	if da != 0 {
		dj = at
		goto bN
	}
	l = 0
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	dc = 17021984
	hQ = m.G0
	K = hQ - 16
	m.G0 = K
	hR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hR == l {
		goto bO
	}
	hS = Fn4469(m)
	a = m.M
	if hS != 0 {
		goto j
	}
bO:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dd != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	au = 0
	hT = Fn89(m, l0, db, au, au, au, -1, dc, l)
	a = m.M
j:
	m.G0 = K + 16
	dj = l
bN:
	dk = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = *(*int32)(unsafe.Add(a, uint32(h4+88)))
	if dl == dk {
		dm = dk
		goto bQ
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	dm = h5
bQ:
	if dm == 0 {
		b = dj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cw = 0
	goto bp
bv:
	hl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if hl != cJ {
		goto H
	}
	hm = Fn64(m, l0)
	a = m.M
	if -1 < hm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
I:
	cL = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if cL != -1 {
		goto bR
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != cM {
		goto bS
	}
	J = 0
k:
	hr = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	hs = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(t+20)))
	cN = hr + 1
	if cN != 0 {
		goto bT
	}
	cO = -1
bU:
	hu = Fn89(m, l0, cH, hs, J, ht, cO, cI, k)
	a = m.M
	goto h
bV:
	ho = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+hn<<2)))
	t = hp
	goto I
H:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if cK != 0 {
		t = cK
		goto I
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto bV
bR:
	J = cL + 1
	goto k
bS:
	if cM == 0 {
		J = ap - 0
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ao+2708)))
	J = ap - hq
	goto k
bT:
	cO = cN
	goto bU
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	h6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h6 != 0 {
		b = d
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dn != h7 {
		ax = dn
		goto bW
	}
	h8 = Fn64(m, l0)
	a = m.M
	if h8 < 0 {
		goto bX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = h9
bW:
	ia = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	do = *(*int32)(unsafe.Add(a, uint32(ia+ax<<2)))
	ib = *(*int32)(unsafe.Add(a, uint32(do)))
	if ib != 25 {
		dp = 0
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	dp = do
bY:
	ay = dp
bZ:
	if ay == 0 {
		goto l
	}
	dq = l0 + 88
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr + 1
	if dr == 4000 {
		goto b0
	}
	ic = Fn5331(m)
	a = m.M
	id = Fn4006(m, ic, 1)
	a = m.M
	if id == 0 {
		goto b1
	}
b0:
	Fn95(m, l0)
	a = m.M
b1:
	ie = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ie != 0 {
		goto J
	}
	ds = l0 + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = Fn297(m, l0)
	a = m.M
	if du != 0 {
		N = du
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	ig = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ig != 0 {
		goto J
	}
	dv = Fn192(m, l0)
	a = m.M
	if dv != 0 {
		N = dv
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dt
J:
	N = 0
K:
	dw = l0 + 88
	ih = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ih + -1
	if N == 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ii = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dx != ii {
		az = dx
		goto b2
	}
	ij = Fn64(m, l0)
	a = m.M
	if ij < 0 {
		goto b3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = ik
b2:
	il = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(il+az<<2)))
	im = *(*int32)(unsafe.Add(a, uint32(dy)))
	if im != 22 {
		dz = 0
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az + 1
	dz = dy
b4:
	dA = dz
b5:
	in = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if in == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cW = 0
	goto bF
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c7 = 0
	goto bL
bP:
	hU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if hU != dd {
		goto L
	}
	hV = Fn64(m, l0)
	a = m.M
	if -1 < hV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
M:
	df = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if df != -1 {
		goto b7
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != dg {
		goto b8
	}
	L = 0
m:
	h0 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	h1 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	h2 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	dh = h0 + 1
	if dh != 0 {
		goto b9
	}
	di = -1
ca:
	h3 = Fn89(m, l0, db, h1, L, h2, di, dc, l)
	a = m.M
	goto j
cb:
	hX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+hW<<2)))
	u = hY
	goto M
L:
	de = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if de != 0 {
		u = de
		goto M
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto cb
b7:
	L = df + 1
	goto m
b8:
	if dg == 0 {
		L = aw - 0
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(av+2708)))
	L = aw - hZ
	goto m
b9:
	di = dh
	goto ca
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	iD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iD != 0 {
		b = d
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dJ != iE {
		aD = dJ
		goto cc
	}
	iF = Fn64(m, l0)
	a = m.M
	if iF < 0 {
		goto cd
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = iG
cc:
	iH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(iH+aD<<2)))
	iI = *(*int32)(unsafe.Add(a, uint32(dK)))
	if iI != 25 {
		dL = 0
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD + 1
	dL = dK
ce:
	dM = dL
cf:
	if dM == 0 {
		goto n
	}
	dN = l0 + 88
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO + 1
	if dO == 4000 {
		goto cg
	}
	iJ = Fn5331(m)
	a = m.M
	iK = Fn4006(m, iJ, 1)
	a = m.M
	if iK == 0 {
		goto ch
	}
cg:
	Fn95(m, l0)
	a = m.M
ch:
	iL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iL != 0 {
		goto N
	}
	dP = l0 + 8
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = Fn297(m, l0)
	a = m.M
	if dR != 0 {
		aE = dR
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	iM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iM != 0 {
		goto N
	}
	dS = Fn192(m, l0)
	a = m.M
	if dS != 0 {
		aE = dS
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dQ
N:
	aE = 0
O:
	dT = l0 + 88
	iN = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = iN + -1
	if aE == 0 {
		goto n
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dU != iO {
		aF = dU
		goto ci
	}
	iP = Fn64(m, l0)
	a = m.M
	if iP < 0 {
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = iQ
ci:
	iR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+aF<<2)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if iT != 22 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aF + 1
P:
	dV = l0 + 60
	iU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if iU != 0 {
		goto Q
	}
	iV = m.G0
	v = iV - 16
	m.G0 = v
	dW = l0 + 88
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX + 1
	if dX == 4000 {
		goto ck
	}
	iW = Fn5331(m)
	a = m.M
	iX = Fn4006(m, iW, 1)
	a = m.M
	if iX == 0 {
		goto cl
	}
ck:
	Fn95(m, l0)
	a = m.M
cl:
	iY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iY != 0 {
		goto R
	}
	dY = l0 + 8
	iZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = Fn70(m, l0, 54)
	a = m.M
	if dZ == 0 {
		goto S
	}
	d0 = Fn74(m, l0)
	a = m.M
	if d0 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	i0 = Fn96(m, l0, v)
	a = m.M
R:
	d1 = l0 + 88
	i1 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = i1 + -1
	m.G0 = v + 16
	i2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if i2 != 0 {
		goto Q
	}
	d2 = 0
	i3 = Fn66(m, d2, 27, l0)
	a = m.M
	if i3 == d2 {
		goto n
	}
	aG = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = *(*int32)(unsafe.Add(a, uint32(i4+88)))
	if d3 == aG {
		d4 = aG
		goto cm
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	d4 = i5
cm:
	if d4 != 0 {
		ed = aG
		goto cn
	}
	n = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	d6 = 17022064
	i6 = m.G0
	O = i6 - 16
	m.G0 = O
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i7 == n {
		goto co
	}
	i8 = Fn4469(m)
	a = m.M
	if i8 != 0 {
		goto o
	}
co:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d7 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = n
	aH = 0
	i9 = Fn89(m, l0, d5, aH, aH, aH, -1, d6, n)
	a = m.M
o:
	m.G0 = O + 16
	ed = n
cn:
	ee = 0
	jk = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(jk+88)))
	if ef == ee {
		eg = ee
		goto cq
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	eg = jl
cq:
	if eg == 0 {
		b = ed
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto bZ
b3:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dA = 0
	goto b5
b6:
	dB = l0 + 88
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC + 1
	if dC == 4000 {
		goto cr
	}
	io = Fn5331(m)
	a = m.M
	ip = Fn4006(m, io, 1)
	a = m.M
	if ip == 0 {
		goto cs
	}
cr:
	Fn95(m, l0)
	a = m.M
cs:
	aA = 0
	iq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iq != 0 {
		e = aA
		goto b
	}
	dD = l0 + 8
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ir = Fn70(m, l0, 54)
	a = m.M
	if ir == 0 {
		goto T
	}
	is = Fn66(m, 1, 27, l0)
	a = m.M
	if is == 0 {
		goto T
	}
	dF = 0
	it = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = Fn88(m, l0, it, 1, 16842447, dF)
	a = m.M
	if aB == dF {
		goto ct
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iu == 0 {
		e = aB
		goto b
	}
ct:
	iv = Fn4469(m)
	a = m.M
	if iv == 0 {
		e = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
b:
	dI = l0 + 88
	iC = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = iC + -1
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	b = 19666912
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	iw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iw != 0 {
		e = aA
		goto b
	}
	ix = Fn70(m, l0, 54)
	a = m.M
	if ix == 0 {
		goto U
	}
	dG = 0
	iy = Fn67(m, dG, 28, l0)
	a = m.M
	if iy == dG {
		goto U
	}
	dH = 0
	iz = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn88(m, l0, iz, 1, 16842525, dH)
	a = m.M
	if aC == dH {
		goto cu
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iA == 0 {
		e = aC
		goto b
	}
cu:
	iB = Fn4469(m)
	a = m.M
	if iB == 0 {
		e = aC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dE
	e = aA
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	jm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jm != 0 {
		b = d
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eh != jn {
		aK = eh
		goto cv
	}
	jo = Fn64(m, l0)
	a = m.M
	if jo < 0 {
		goto cw
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = jp
cv:
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ei = *(*int32)(unsafe.Add(a, uint32(jq+aK<<2)))
	jr = *(*int32)(unsafe.Add(a, uint32(ei)))
	if jr != 25 {
		ej = 0
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aK + 1
	ej = ei
cx:
	ek = ej
cy:
	if ek == 0 {
		goto c
	}
	el = l0 + 88
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = em + 1
	if em == 4000 {
		goto cz
	}
	js = Fn5331(m)
	a = m.M
	jt = Fn4006(m, js, 1)
	a = m.M
	if jt == 0 {
		goto cA
	}
cz:
	Fn95(m, l0)
	a = m.M
cA:
	ju = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ju != 0 {
		goto V
	}
	en = l0 + 8
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = Fn297(m, l0)
	a = m.M
	if ep != 0 {
		aL = ep
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	jv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jv != 0 {
		goto V
	}
	eq = Fn192(m, l0)
	a = m.M
	if eq != 0 {
		aL = eq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = eo
V:
	aL = 0
W:
	er = l0 + 88
	jw = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = jw + -1
	if aL == 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if es != jx {
		aM = es
		goto cB
	}
	jy = Fn64(m, l0)
	a = m.M
	if jy < 0 {
		goto cC
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = jz
cB:
	jA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+aM<<2)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	if jC != 22 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aM + 1
X:
	et = l0 + 60
	jD = *(*int32)(unsafe.Add(a, uint32(et)))
	if jD != 0 {
		goto Y
	}
	jE = m.G0
	x = jE - 16
	m.G0 = x
	eu = l0 + 88
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev + 1
	if ev == 4000 {
		goto cD
	}
	jF = Fn5331(m)
	a = m.M
	jG = Fn4006(m, jF, 1)
	a = m.M
	if jG == 0 {
		goto cE
	}
cD:
	Fn95(m, l0)
	a = m.M
cE:
	jH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jH != 0 {
		goto Z
	}
	ew = l0 + 8
	jI = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = Fn70(m, l0, 54)
	a = m.M
	if ex == 0 {
		goto aa
	}
	ey = Fn74(m, l0)
	a = m.M
	if ey == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(x))) = ex
	jJ = Fn96(m, l0, x)
	a = m.M
Z:
	ez = l0 + 88
	jK = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = jK + -1
	m.G0 = x + 16
	jL = *(*int32)(unsafe.Add(a, uint32(et)))
	if jL != 0 {
		goto Y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eA != jM {
		aN = eA
		goto cF
	}
	jN = Fn64(m, l0)
	a = m.M
	if jN < 0 {
		goto cG
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = jO
cF:
	jP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(jP+aN<<2)))
	jQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if jQ != 11 {
		eC = 0
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aN + 1
	eC = eB
cH:
	eD = eC
cI:
	if eD == 0 {
		goto c
	}
	jR = Fn303(m, l0)
	a = m.M
	if jR == 0 {
		goto c
	}
	eE = 0
	jS = Fn68(m, eE, 5, l0, 26)
	a = m.M
	if jS == eE {
		goto c
	}
	aO = 0
	jT = *(*int32)(unsafe.Add(a, _consts[1]))
	eF = *(*int32)(unsafe.Add(a, uint32(jT+88)))
	if eF == aO {
		eG = aO
		goto cJ
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	eG = jU
cJ:
	if eG != 0 {
		eP = aO
		goto cK
	}
	o = 0
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	eI = 16822477
	jV = m.G0
	Q = jV - 16
	m.G0 = Q
	jW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jW == o {
		goto cL
	}
	jX = Fn4469(m)
	a = m.M
	if jX != 0 {
		goto p
	}
cL:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eJ != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	aP = 0
	jY = Fn89(m, l0, eH, aP, aP, aP, -1, eI, o)
	a = m.M
p:
	m.G0 = Q + 16
	eP = o
cK:
	eQ = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = *(*int32)(unsafe.Add(a, uint32(j9+88)))
	if eR == eQ {
		eS = eQ
		goto cN
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	eS = ka
cN:
	if eS == 0 {
		b = eP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dM = 0
	goto cf
cj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(dY))) = iZ
	goto R
cp:
	ja = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ja != d7 {
		goto ab
	}
	jb = Fn64(m, l0)
	a = m.M
	if -1 < jb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto o
ac:
	d9 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if d9 != -1 {
		goto cO
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != ea {
		goto cP
	}
	P = 0
q:
	jg = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	jh = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ji = *(*int32)(unsafe.Add(a, uint32(w+20)))
	eb = jg + 1
	if eb != 0 {
		goto cQ
	}
	ec = -1
cR:
	jj = Fn89(m, l0, d5, jh, P, ji, ec, d6, n)
	a = m.M
	goto o
cS:
	jd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	je = *(*int32)(unsafe.Add(a, uint32(jd+jc<<2)))
	w = je
	goto ac
ab:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if d8 != 0 {
		w = d8
		goto ac
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto cS
cO:
	P = d9 + 1
	goto q
cP:
	if ea == 0 {
		P = aJ - 0
		goto q
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aI+2708)))
	P = aJ - jf
	goto q
cQ:
	ec = eb
	goto cR
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	kb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kb != 0 {
		b = d
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eT != kc {
		aS = eT
		goto cT
	}
	kd = Fn64(m, l0)
	a = m.M
	if kd < 0 {
		goto cU
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = ke
cT:
	kf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(kf+aS<<2)))
	kg = *(*int32)(unsafe.Add(a, uint32(eU)))
	if kg != 25 {
		eV = 0
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS + 1
	eV = eU
cV:
	eW = eV
cW:
	if eW == 0 {
		goto d
	}
	eX = l0 + 88
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY + 1
	if eY == 4000 {
		goto cX
	}
	kh = Fn5331(m)
	a = m.M
	ki = Fn4006(m, kh, 1)
	a = m.M
	if ki == 0 {
		goto cY
	}
cX:
	Fn95(m, l0)
	a = m.M
cY:
	kj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kj != 0 {
		goto ad
	}
	eZ = l0 + 8
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn297(m, l0)
	a = m.M
	if e1 != 0 {
		aT = e1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	kk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kk != 0 {
		goto ad
	}
	e2 = Fn192(m, l0)
	a = m.M
	if e2 != 0 {
		aT = e2
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e0
ad:
	aT = 0
ae:
	e3 = l0 + 88
	kl = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = kl + -1
	if aT == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	km = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e4 != km {
		aU = e4
		goto cZ
	}
	kn = Fn64(m, l0)
	a = m.M
	if kn < 0 {
		goto c0
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = ko
cZ:
	kp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp+aU<<2)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	if kr != 22 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aU + 1
af:
	e5 = l0 + 60
	ks = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ks != 0 {
		goto d
	}
	kt = m.G0
	z = kt - 16
	m.G0 = z
	e6 = l0 + 88
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7 + 1
	if e7 == 4000 {
		goto c1
	}
	ku = Fn5331(m)
	a = m.M
	kv = Fn4006(m, ku, 1)
	a = m.M
	if kv == 0 {
		goto c2
	}
c1:
	Fn95(m, l0)
	a = m.M
c2:
	kw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kw != 0 {
		goto ag
	}
	e8 = l0 + 8
	kx = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = Fn70(m, l0, 54)
	a = m.M
	if e9 == 0 {
		goto ah
	}
	fa = Fn74(m, l0)
	a = m.M
	if fa == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(z))) = e9
	ky = Fn96(m, l0, z)
	a = m.M
ag:
	fb = l0 + 88
	kz = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = kz + -1
	m.G0 = z + 16
	kA = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kA != 0 {
		goto d
	}
	fc = 0
	kB = Fn68(m, fc, 5, l0, 26)
	a = m.M
	if kB == fc {
		goto d
	}
	aV = 0
	kC = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = *(*int32)(unsafe.Add(a, uint32(kC+88)))
	if fd == aV {
		fe = aV
		goto c3
	}
	kD = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	fe = kD
c3:
	if fe != 0 {
		fn = aV
		goto c4
	}
	p = 0
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	fg = 17022126
	kE = m.G0
	S = kE - 16
	m.G0 = S
	kF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kF == p {
		goto c5
	}
	kG = Fn4469(m)
	a = m.M
	if kG != 0 {
		goto r
	}
c5:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fh != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	aW = 0
	kH = Fn89(m, l0, ff, aW, aW, aW, -1, fg, p)
	a = m.M
r:
	m.G0 = S + 16
	fn = p
c4:
	fo = 0
	kS = *(*int32)(unsafe.Add(a, _consts[1]))
	fp = *(*int32)(unsafe.Add(a, uint32(kS+88)))
	if fp == fo {
		fq = fo
		goto c7
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	fq = kT
c7:
	if fq == 0 {
		b = fn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ek = 0
	goto cy
cC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(ew))) = jI
	goto Z
cG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eD = 0
	goto cI
cM:
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if jZ != eJ {
		goto ai
	}
	j0 = Fn64(m, l0)
	a = m.M
	if -1 < j0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto p
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if eL != -1 {
		goto c8
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != eM {
		goto c9
	}
	R = 0
s:
	j5 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	j6 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	j7 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	eN = j5 + 1
	if eN != 0 {
		goto da
	}
	eO = -1
db:
	j8 = Fn89(m, l0, eH, j6, R, j7, eO, eI, o)
	a = m.M
	goto p
dc:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+j1<<2)))
	y = j3
	goto aj
ai:
	eK = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if eK != 0 {
		y = eK
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto dc
c8:
	R = eL + 1
	goto s
c9:
	if eM == 0 {
		R = aR - 0
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ+2708)))
	R = aR - j4
	goto s
da:
	eO = eN
	goto db
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eW = 0
	goto cW
c0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(e8))) = kx
	goto ag
c6:
	kI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if kI != fh {
		goto ak
	}
	kJ = Fn64(m, l0)
	a = m.M
	if -1 < kJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto r
al:
	fj = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if fj != -1 {
		goto dd
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != fk {
		goto de
	}
	T = 0
t:
	kO = *(*int32)(unsafe.Add(a, uint32(A+24)))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = p
	kP = *(*int32)(unsafe.Add(a, uint32(A+12)))
	kQ = *(*int32)(unsafe.Add(a, uint32(A+20)))
	fl = kO + 1
	if fl != 0 {
		goto df
	}
	fm = -1
dg:
	kR = Fn89(m, l0, ff, kP, T, kQ, fm, fg, p)
	a = m.M
	goto r
dh:
	kL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL+kK<<2)))
	A = kM
	goto al
ak:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if fi != 0 {
		A = fi
		goto al
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto dh
dd:
	T = fj + 1
	goto t
de:
	if fk == 0 {
		T = aY - 0
		goto t
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aX+2708)))
	T = aY - kN
	goto t
df:
	fm = fl
	goto dg
}
func Fn323(m *base.Module, l0 int32) int32 {
	a := m.M
	var cX, d, az, aA, l, B, aB, aC, cY, aD, aE, aF, aG, cZ, c0, aH int32
	var c1, aI, aJ, c2, c3, c4, aK, c5, c6, aL, n, c7, aM, c8, c9, aN int32
	var R, aO, da, aP, o, db, S, T, p, C, aQ, aR, dc, aS, aT, aU int32
	var aV, dd, aW, de, aX, U, df, dg, dh, V, di, aY, dj, aZ, D, a0 int32
	var a1, q, E, a2, a3, dk, a4, a5, a6, a7, dl, dm, dn, W, a8, X int32
	var r, F, a9, ba, do, bb, bc, bd, be, dp, dq, bf, G, dr, ds, dt int32
	var bg, bh, bi, du, dv, dw, Y, dx, bj, dy, bk, bl, bm, bn, s, bo int32
	var Z, t, u, dz, bp, dA, bq, dB, br, bs, v, bt, bu, bv, bw, dC int32
	var dD, dE, aa, dF, bx, dG, by, bz, bA, c, f, H, dH, dI, ab, dJ int32
	var ac, h, dK, e, bB, bC, g, bD, I, J, dL, K, dM, dN, dO, dP int32
	var bE, dQ, dR, bF, dS, ad, bG, L, bH, bI, dT, dU, bJ, N, dV, dW int32
	var ae, dX, dY, dZ, i, d0, af, bK, j, ag, ah, bL, d1, bM, d2, d3 int32
	var d4, d5, d6, bN, bO, bP, d7, bQ, d8, d9, O, ea, bR, eb, ec, ed int32
	var ai, ee, bS, ef, bT, bU, eg, bV, eh, ei, bW, bX, aj, ej, ak, bY int32
	var ek, bZ, el, b0, em, b1, en, eo, ep, eq, er, al, es, b2, et, eu int32
	var ev, am, ew, b3, ex, b4, b5, b6, ey, ez, eA, an, eB, b7, eC, b8 int32
	var P, b9, eD, eE, ca, cb, ao, eF, ap, cc, eG, cd, eH, ce, eI, cf int32
	var cg, eJ, eK, ch, aq, ar, w, Q, ci, cj, eL, ck, cl, cm, cn, eM int32
	var eN, co, eO, eP, eQ, eR, cp, eS, cq, eT, cr, eU, eV, eW, cs, ct int32
	var eX, cu, eY, eZ, cv, e0, e1, as, at, e2, cw, e3, e4, e5, au, e6 int32
	var cx, e7, cy, cz, cA, cB, av, e8, aw, cC, ax, cD, cE, x, cF, cG int32
	var e9, fa, fb, b, fc, cH, fd, cI, fe, cJ, ff, cK, cL, fg, cM, fh int32
	var cN, fi, cO, cP, fj, cQ, cR, y, fk, k, cS, fl, cT, fm, cU, fn int32
	var cV, fo, fp, cW, fq, ay, fr, z, A int32
	_, _, _, _, _, _, _, _ = ds, dI, dJ, dK, ek, eo, eq, eG
	cX = m.G0
	d = cX - 16
	m.G0 = d
	az = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	if aA == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c0 == 0 {
		goto J
	}
	aH = l0 + 88
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1 + -1
	z = 0
	A = d
e:
	m.G0 = A + 16
	return z
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, cZ, 16891482)
	a = m.M
	goto l
I:
	B = m.G0
	aB = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aC = 8192
	if uint32(aB+aC) < uint32(B) {
		aG = 0
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if cY != 0 {
		aE = 1
		aF = aB
		goto L
	}
	Fn4007(m, l)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aE = base.B2i32(uint32(B) <= uint32(aD+aC))
	aF = aD
L:
	aG = aE & base.B2i32(uint32(aF+-16384) <= uint32(B))
K:
	m.G0 = B
	if aG == 0 {
		goto l
	}
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aI = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+aI)))
	if aJ != c2 {
		aK = aJ
		goto M
	}
	c3 = Fn64(m, l0)
	a = m.M
	if c3 < 0 {
		goto N
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = c4
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+aK<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	if aL == 0 {
		goto m
	}
	n = aL
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c7 != 1024 {
		goto P
	}
	aM = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(n+aM)))
	*(*int32)(unsafe.Add(a, uint32(l0+aM))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(d+aI))) = c9
	R = 1
n:
	if R == 0 {
		goto Q
	}
	aO = l0 + 88
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = da + -1
	ay = d
R:
	fr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	z = fr
	A = ay
	goto e
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	db = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if db == 0 {
		ch = aP
		goto o
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	z = 0
	A = d
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = -1
	goto n
m:
	R = 0
	goto n
P:
	aN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aN != 0 {
		n = aN
		goto O
	}
	goto m
o:
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ch == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + -1
	z = 0
	A = d
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto U
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aW = l0 + 60
	de = *(*int32)(unsafe.Add(a, uint32(aW)))
	if de != 0 {
		goto a
	}
	aX = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(aX)))
	df = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != df {
		V = U
		goto V
	}
	dg = Fn64(m, l0)
	a = m.M
	if dg < 0 {
		goto W
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = dh
V:
	di = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(di+V<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dj != 651 {
		aZ = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	aZ = aY
X:
	D = aZ
Y:
	if D == 0 {
		goto c
	}
	a0 = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + 1
	if a1 == 4000 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto Z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dd, 16891482)
	a = m.M
	goto q
U:
	C = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(C) {
		aV = 0
		goto aa
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if dc != 0 {
		aT = 1
		aU = aQ
		goto ab
	}
	Fn4007(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aT = base.B2i32(uint32(C) <= uint32(aS+aR))
	aU = aS
ab:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(C))
aa:
	m.G0 = C
	if aV == 0 {
		goto q
	}
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	cg = l0 + 88
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eJ + -1
	eK = *(*int32)(unsafe.Add(a, uint32(aW)))
	ch = eK
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	es = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if es != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	et = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b2 != et {
		am = b2
		goto ac
	}
	eu = Fn64(m, l0)
	a = m.M
	if eu < 0 {
		goto ad
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = ev
ac:
	ew = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ew+am<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ex != 651 {
		b4 = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am + 1
	b4 = b3
ae:
	b5 = b4
af:
	if b5 == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b6 != ey {
		an = b6
		goto ag
	}
	ez = Fn64(m, l0)
	a = m.M
	if ez < 0 {
		goto ah
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = eA
ag:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(eB+an<<2)))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eC != 4 {
		b8 = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an + 1
	b8 = b7
ai:
	P = b8
aj:
	if P == 0 {
		goto a
	}
	b9 = 0
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ca = 16
	cb = *(*int32)(unsafe.Add(a, uint32(P+ca)))
	ao = -5
	eF = m.G0
	ap = eF - ca
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b9
	if cb == ao {
		goto ak
	}
	cc = cb + 1
al:
	eG = Fn89(m, l0, eD, eE, cc, ao, -5, 17022471, b9)
	a = m.M
	m.G0 = ap + 16
	cd = 0
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*int32)(unsafe.Add(a, uint32(eH+88)))
	if ce == cd {
		cf = cd
		goto am
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	cf = eI
am:
	if cf == 0 {
		goto a
	}
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = 0
	goto Y
t:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dm == 0 {
		goto an
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	al = dn
u:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = al + -1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dl, 16891482)
	a = m.M
	goto t
Z:
	E = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	a3 = 8192
	if uint32(a2+a3) < uint32(E) {
		a7 = 0
		goto ao
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if dk != 0 {
		a5 = 1
		a6 = a2
		goto ap
	}
	Fn4007(m, q)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	a5 = base.B2i32(uint32(E) <= uint32(a4+a3))
	a6 = a4
ap:
	a7 = a5 & base.B2i32(uint32(a6+-16384) <= uint32(E))
ao:
	m.G0 = E
	if a7 == 0 {
		goto t
	}
	goto r
an:
	W = Fn345(m, l0)
	a = m.M
	a8 = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if W == 0 {
		al = X
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = X + 1
	if X == 4000 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto aq
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dq != 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = Fn2579(m, 4)
	a = m.M
	if G != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = Fn1228(m, dr)
	a = m.M
d:
	er = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	al = er + -1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dp, 16891482)
	a = m.M
	goto w
aq:
	F = m.G0
	a9 = *(*int32)(unsafe.Add(a, uint32(r+788)))
	ba = 8192
	if uint32(a9+ba) < uint32(F) {
		be = 0
		goto as
	}
	do = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if do != 0 {
		bc = 1
		bd = a9
		goto at
	}
	Fn4007(m, r)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(r+788)))
	bc = base.B2i32(uint32(F) <= uint32(bb+ba))
	bd = bb
at:
	be = bc & base.B2i32(uint32(bd+-16384) <= uint32(F))
as:
	m.G0 = F
	if be == 0 {
		goto w
	}
	goto v
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dt != 0 {
		goto d
	}
	bg = 0
	bh = 12
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	du = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	if bi != du {
		Y = bi
		goto au
	}
	dv = Fn64(m, l0)
	a = m.M
	if dv < 0 {
		goto av
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = dw
au:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(dx+Y<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dy != bh {
		bk = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bk = bj
aw:
	bl = bk
ax:
	if bl == 0 {
		c = bg
		f = G
		H = bf
		goto f
	}
	bm = Fn345(m, l0)
	a = m.M
	if bm == 0 {
		c = bg
		f = G
		H = bf
		goto f
	}
	bn = 1
	s = G
	bo = bm
	Z = 0
	t = bn
	u = bn
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dz == 0 {
		goto x
	}
	bp = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(dA+88)))
	if bq == bp {
		br = bp
		goto az
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = dB
az:
	if br == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, s)
	a = m.M
	goto d
aA:
	Fn2582(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = Fn1228(m, ep)
	a = m.M
	goto d
aB:
	Fn2582(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	eo = Fn1228(m, en)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto aC
	}
	dI = Fn4493(m)
	a = m.M
	e = 0
g:
	if e == 0 {
		goto aA
	}
	if c < 1 {
		goto y
	}
	bB = c & 3
	if uint32(c) < 4 {
		bG = 0
		goto aD
	}
	bC = 0
	g = bC
	bD = bC
aE:
	I = 4
	J = e + I
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	K = f + g
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(dL+g))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(K+I)))
	*(*int32)(unsafe.Add(a, uint32(dN+g+I))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(J)))
	bE = 8
	dQ = *(*int32)(unsafe.Add(a, uint32(K+bE)))
	*(*int32)(unsafe.Add(a, uint32(dP+g+bE))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(J)))
	bF = 12
	dS = *(*int32)(unsafe.Add(a, uint32(K+bF)))
	*(*int32)(unsafe.Add(a, uint32(dR+g+bF))) = dS
	ad = bD + I
	if c&2147483644 != ad {
		g = g + 16
		bD = ad
		goto aE
	}
	if bB == 0 {
		goto y
	}
	bG = ad
aD:
	L = bG << 2
	bH = bB
aF:
	bI = 4
	dT = *(*int32)(unsafe.Add(a, uint32(e+bI)))
	dU = *(*int32)(unsafe.Add(a, uint32(f+L)))
	*(*int32)(unsafe.Add(a, uint32(dT+L))) = dU
	bJ = bH + -1
	if bJ != 0 {
		L = L + bI
		bH = bJ
		goto aF
	}
y:
	Fn2582(m, f)
	a = m.M
	N = l0 + 88
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dV + -1
	if e != 0 {
		goto aG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ae = Fn3888(m, 1, dW)
	a = m.M
	if ae != 0 {
		goto aH
	}
	O = 0
h:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ea + -1
	if O == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != eb {
		ai = bR
		goto aI
	}
	ec = Fn64(m, l0)
	a = m.M
	if ec < 0 {
		goto aJ
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = ed
aI:
	ee = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(ee+ai<<2)))
	ef = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ef != 650 {
		bT = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai + 1
	bT = bS
aK:
	bU = bT
aL:
	if bU == 0 {
		goto c
	}
	eg = Fn345(m, l0)
	a = m.M
	if eg == 0 {
		goto c
	}
	bV = 0
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	ei = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bW = 16
	bX = *(*int32)(unsafe.Add(a, uint32(D+bW)))
	aj = -5
	ej = m.G0
	ak = ej - bW
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bV
	if bX == aj {
		goto aM
	}
	bY = bX + 1
aN:
	ek = Fn89(m, l0, eh, ei, bY, aj, -5, 16975890, bV)
	a = m.M
	m.G0 = ak + 16
	bZ = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(el+88)))
	if b0 == bZ {
		b1 = bZ
		goto aO
	}
	em = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = em
aO:
	if b1 != 0 {
		goto s
	}
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = 0
	goto ax
aP:
	c = t
	f = v
	H = bu
	goto f
x:
	if t+-1 != u {
		v = s
		bt = u
		goto aQ
	}
	bs = Fn2581(m, s, u<<3)
	a = m.M
	if bs == 0 {
		goto aB
	}
	v = bs
	bt = u << 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(v+Z))) = bo
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	if bw != dC {
		aa = bw
		goto aR
	}
	dD = Fn64(m, l0)
	a = m.M
	if dD < 0 {
		goto aS
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = dE
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(dF+aa<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dG != bv {
		by = 0
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	by = bx
aT:
	bz = by
aU:
	if bz == 0 {
		c = t
		f = v
		H = bu
		goto f
	}
	bA = Fn345(m, l0)
	a = m.M
	if bA != 0 {
		s = v
		bo = bA
		Z = Z + 4
		t = t + 1
		u = bt
		goto ay
	}
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto aU
aC:
	if c != 0 {
		goto aV
	}
	ab = 0
aW:
	if !(uint32(ab) < 4294967284) {
		dJ = Fn4493(m)
		a = m.M
		e = 0
		goto g
	}
	ac = ab + 12
	h = Fn5197(m, dH, ac)
	a = m.M
	if h != 0 {
		goto aX
	}
	dK = Fn4493(m)
	a = m.M
	e = 0
	goto g
aV:
	ab = c<<2 + -4
	goto aW
aX:
	if ac == 0 {
		goto aY
	}
	base.MemoryFill(m, h, int32(0), ac)
aY:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	e = h
	goto g
aG:
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3888(m, dY+1, dZ)
	a = m.M
	if i != 0 {
		goto aZ
	}
	O = 0
	goto h
aH:
	dX = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = W
	O = ae
	goto h
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = W
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af < 2 {
		goto z
	}
	if af == 2 {
		bO = 1
		goto a0
	}
	bK = af + -1
	j = 4
	ag = 0
a1:
	ah = 4
	bL = i + ah
	d1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = e + ah
	d2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(d1+j))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+j)))
	*(*int32)(unsafe.Add(a, uint32(d4+j+ah))) = d6
	bN = ag + 2
	if bK&-2 != bN {
		j = j + 8
		ag = bN
		goto a1
	}
	if bK&1 == 0 {
		goto z
	}
	bO = ag + 3
a0:
	bP = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(i+bP)))
	bQ = bO << 2
	d8 = *(*int32)(unsafe.Add(a, uint32(e+bP)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+bQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(d7+bQ))) = d9
z:
	O = i
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bU = 0
	goto aL
aM:
	bY = aj
	goto aN
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = 0
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto aj
ak:
	cc = ao
	goto al
T:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w != 0 {
		goto a2
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eN != 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if co != eO {
		goto a3
	}
	eP = Fn64(m, l0)
	a = m.M
	if eP < 0 {
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eQ != 0 {
		goto b
	}
a3:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(eR+co<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	cq = 12
	eT = *(*int32)(unsafe.Add(a, uint32(cp+cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eU = *(*int32)(unsafe.Add(a, uint32(l0+cq)))
	if cr != eU {
		cs = cr
		goto a4
	}
	eV = Fn64(m, l0)
	a = m.M
	if eV < 0 {
		goto a5
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = eW
a4:
	ct = 0
	eX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(eX+cs<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eY != 1 {
		as = ct
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	cv = Fn793(m, eZ)
	a = m.M
	if cv != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = 0
D:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e2 != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cw != e3 {
		au = cw
		goto a7
	}
	e4 = Fn64(m, l0)
	a = m.M
	if e4 < 0 {
		goto a8
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = e5
a7:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(e6+au<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if e7 != 651 {
		cy = 0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au + 1
	cy = cx
a9:
	cz = cy
ba:
	if cz == 0 {
		goto b
	}
	cA = Fn346(m, l0)
	a = m.M
	if cA == 0 {
		goto b
	}
	cB = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if av+-1 < cB {
		x = cB
		goto E
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = av<<2 + e8 + -4
	cC = av
bb:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	cD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(cD+-4) < 3 {
		goto bc
	}
	if cD != 0 {
		x = ax
		goto E
	}
bc:
	cE = cC + -1
	if 0 < cE {
		aw = aw + -4
		cC = cE
		goto bb
	}
	x = ax
E:
	if x == 0 {
		goto b
	}
	cF = 0
	cG = 20
	e9 = *(*int32)(unsafe.Add(a, uint32(x+cG)))
	fa = *(*int32)(unsafe.Add(a, uint32(x+24)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+cG)))
	b = Fn5197(m, fb, 48)
	a = m.M
	if b == cF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 21
	*(*int32)(unsafe.Add(a, uint32(b+44))) = fa
	*(*int32)(unsafe.Add(a, uint32(b+40))) = e9
	*(*int32)(unsafe.Add(a, uint32(b+36))) = eS
	*(*int32)(unsafe.Add(a, uint32(b+32))) = eT
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.B2i32(at != cF)
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cA
bd:
	if b == 0 {
		goto F
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fc != 0 {
		goto F
	}
	cH = l0 + 88
	fd = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = fd + -1
	y = b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	fk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, fk, 16)
	a = m.M
	if k != 0 {
		goto be
	}
bf:
	cW = l0 + 88
	fq = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fq + -1
	ay = d
	goto R
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, eM, 16891482)
	a = m.M
	goto B
a2:
	Q = m.G0
	ci = *(*int32)(unsafe.Add(a, uint32(w+788)))
	cj = 8192
	if uint32(ci+cj) < uint32(Q) {
		cn = 0
		goto bg
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w+792)))
	if eL != 0 {
		cl = 1
		cm = ci
		goto bh
	}
	Fn4007(m, w)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(w+788)))
	cl = base.B2i32(uint32(Q) <= uint32(ck+cj))
	cm = ck
bh:
	cn = cl & base.B2i32(uint32(cm+-16384) <= uint32(Q))
bg:
	m.G0 = Q
	if cn == 0 {
		goto B
	}
	goto A
bi:
	cR = Fn347(m, l0)
	a = m.M
	if cR != 0 {
		y = cR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	y = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cQ + -1
	z = 0
	A = d
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	fj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fj == 0 {
		goto bi
	}
	cQ = cP
	goto G
b:
	cN = l0 + 88
	fi = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = cO
	goto H
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	fh = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	cQ = fh + -1
	goto G
a5:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = 0
	goto D
i:
	at = as
	goto D
a6:
	e0 = Fn9534(m, cv, 16777762)
	a = m.M
	if e0 != 0 {
		as = ct
		goto i
	}
	e1 = Fn74(m, l0)
	a = m.M
	as = e1
	goto i
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cz = 0
	goto ba
F:
	cI = 0
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(fe+88)))
	if cJ == cI {
		cK = cI
		goto bj
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	cK = ff
bj:
	if cK != 0 {
		goto C
	}
	cL = l0 + 88
	fg = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if b == 0 {
		cP = cM
		goto H
	}
	y = b
	goto j
be:
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(k+cS))) = y
	fl = *(*int32)(unsafe.Add(a, uint32(l0+cS)))
	cT = fl + o<<2
	fm = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = 28
	fn = *(*int32)(unsafe.Add(a, uint32(fm+cU)))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fn
	*(*int32)(unsafe.Add(a, uint32(k))) = 1024
	cV = 8
	fo = *(*int32)(unsafe.Add(a, uint32(l0+cV)))
	*(*int32)(unsafe.Add(a, uint32(k+cV))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(fp+cU))) = k
	goto bf
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eX, b, a0, b4, a1, a2, b5, b6, b7, a3, b8, eY, b9, a4, a5, a6 int32
	var ca, a7, a8, cb, cc, cd, a9, ce, eZ, cf, ba, bb, cg, ch, e0, e1 int32
	var bc, e2, ci, cj, bd, be, e3, aq, bf, ck, bg, bh, cl, cm, cn, bi int32
	var co, e4, cp, bj, bk, bl, bm, bn, cq, bo, bp, cr, cs, ct, bq, cu int32
	var e5, cv, br, bs, cw, cx, e6, e7, bt, e8, cy, cz, bu, bv, e9, fa int32
	var fb, fc, fd, ar, fe, bw, as, cA, cB, cC, at, cD, cE, cF, cG, bx int32
	var ff, by, bz, au, cH, cI, cJ, av, cK, cL, cM, cN, bA, fg, f, v int32
	var cO, fh, aa, bB, aw, bC, cP, cQ, ax, ab, ay, fi, ac, cR, fj, cS int32
	var fk, ad, bD, fl, fm, ae, bE, fn, fo, fp, fq, az, bF, fr, fs, aA int32
	var ft, fu, cT, S, fv, fw, B int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, cU, cV int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, cW, cX, fX, fY int64
	var fZ, f0, f1, f2, cY, cZ, c0, bG, bH, c1, c2, c3, bI, bJ, f3, c4 int64
	var f4, c5, f5, c6, w, af, T, C, c7, ag, D, c8, bK, c9, da, bL float64
	var db, dc, dd, de, i, x, j, r, df, dg, dh, di, dj, dk, dl, dm float64
	var aB, aC, aD, aE, dn, U, E, do, ah, F, dp, bM, dq, dr, bN, ds float64
	var dt, du, dv, k, y, l, s, dw, dx, dy, dz, dA, dB, dC, dD, aF float64
	var aG, aH, aI, dE, V, G, dF, ai, H, dG, bO, dH, dI, bP, dJ, dK float64
	var dL, dM, n, z, o, t, dN, dO, dP, dQ, dR, dS, dT, dU, aJ, aK float64
	var aL, aM, dV, W, I, dW, aj, J, dX, bQ, dY, dZ, bR, d0, d1, d2 float64
	var d3, p, A, q, u, d4, d5, d6, d7, d8, d9, ea, eb, aN, aO, aP float64
	var aQ, ec, c, bS, g, ed, bT, ee, bU, ef, eg, eh, ei, bV, ej, ek float64
	var el, aR, bW, ak, em, en, f6, aS, eo, ep, bX, eq, er, es, et, eu float64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, K, eE, eF, f7, f8, f9 float64
	var al, ga, bY, d, eG, X, Y, Z, L, eH, eI, N, O, bZ, eJ, eK float64
	var eL, eM, am, b0, eN, an, b1, eO, ao, eP, gb, aT, gc, gd, ge, eQ float64
	var eR, eS, gf, gg, ap, b2, gh, gi, gj, gk, gl, eT, gm, eU, P, b3 float64
	var e, gn, aU, aV, gp, gq, gr, gs, Q, gt, aW, aX, gu, gv, gw, gx float64
	var R, eV, eW, aY, aZ float64
	_, _, _, _ = fe, fg, fi, fj
	eX = m.G0
	b = eX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a0 == 19579228 {
		goto Y
	}
	b4 = 19579228
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if a1 != 0 {
		goto Z
	}
	a2 = a0
aa:
	if a2 != b4 {
		goto ab
	}
	a5 = 1
w:
	if a5 == 0 {
		goto ac
	}
Y:
	fx = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fy
	aq = l1
x:
	bf = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bf == 19579228 {
		bm = aq
		goto ad
	}
	ck = 19579228
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if bg != 0 {
		goto ae
	}
	bh = bf
af:
	if bh != ck {
		goto ag
	}
	bk = 1
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bk == 0 {
		goto ah
	}
	bm = bl
ad:
	fz = *(*int64)(unsafe.Add(a, uint32(bm+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(bm+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fA
z:
	if l2 == 19619644 {
		goto ai
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fc, 16851583)
	a = m.M
	B = fb
b:
	m.G0 = b + 272
	return B
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+220))
	B = fa
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a6 == 19603868 {
		goto ak
	}
	ca = 19603868
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a7 != 0 {
		goto al
	}
	a8 = a6
am:
	if a8 != ca {
		goto an
	}
	bb = 1
A:
	if bb == 0 {
		goto ao
	}
ak:
	f4 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = f4
	aq = l1
	goto x
h:
	a5 = a4
	goto w
Z:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if b7 < 1 {
		a4 = b6
		goto h
	}
	a3 = a1 + 16
	b8 = b7
ap:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY == b4 {
		goto aq
	}
	b9 = b8 + -1
	if b9 == 0 {
		a4 = b6
		goto h
	}
	a3 = a3 + 4
	b8 = b9
	goto ap
ar:
	a4 = 0
	goto h
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(a2+128)))
	if b5 != 0 {
		a2 = b5
		goto aa
	}
	goto ar
aq:
	a5 = 1
	goto w
ao:
	cg = b + 220
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&1 == 0 {
		goto as
	}
	c5 = Fn1841(m, ch)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+200))) = c5
	bc = 0
	if base.F64_ne(c5, float64(-1)) != 0 {
		be = bc
		goto B
	}
	e2 = Fn4469(m)
	a = m.M
	if e2 != 0 {
		bd = bc
		goto i
	}
	be = bc
B:
	if be < 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aq = e3
	goto x
j:
	bb = ba
	goto A
al:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if cd < 1 {
		ba = cc
		goto j
	}
	a9 = a7 + 16
	ce = cd
at:
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if eZ == ca {
		goto au
	}
	cf = ce + -1
	if cf == 0 {
		ba = cc
		goto j
	}
	a9 = a9 + 4
	ce = cf
	goto at
av:
	ba = 0
	goto j
an:
	cb = *(*int32)(unsafe.Add(a, uint32(a8+128)))
	if cb != 0 {
		a8 = cb
		goto am
	}
	goto av
au:
	bb = 1
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(cg))) = bd
	be = -1
	goto B
as:
	ci = 19620436
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < cj {
		bd = ci
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cj + 1
	bd = ci
	goto i
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if bn == 19603868 {
		goto aw
	}
	cq = 19603868
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bo != 0 {
		goto ax
	}
	bp = bn
ay:
	if bp != cq {
		goto az
	}
	bs = 1
C:
	if bs == 0 {
		goto aA
	}
aw:
	f5 = *(*float64)(unsafe.Add(a, uint32(bl+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = f5
	goto z
k:
	bk = bj
	goto y
ae:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if cn < 1 {
		bj = cm
		goto k
	}
	bi = bg + 16
	co = cn
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if e4 == ck {
		goto aC
	}
	cp = co + -1
	if cp == 0 {
		bj = cm
		goto k
	}
	bi = bi + 4
	co = cp
	goto aB
aD:
	bj = 0
	goto k
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if cl != 0 {
		bh = cl
		goto af
	}
	goto aD
aC:
	bk = 1
	goto y
aA:
	cw = b + 216
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+87))))
	if e7&1 == 0 {
		goto aE
	}
	c6 = Fn1841(m, cx)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+184))) = c6
	bt = 0
	if base.F64_ne(c6, float64(-1)) != 0 {
		bv = bt
		goto D
	}
	e8 = Fn4469(m)
	a = m.M
	if e8 != 0 {
		bu = bt
		goto l
	}
	bv = bt
D:
	if -1 < bv {
		goto z
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	B = e9
	goto b
m:
	bs = br
	goto C
ax:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	if ct < 1 {
		br = cs
		goto m
	}
	bq = bo + 16
	cu = ct
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if e5 == cq {
		goto aG
	}
	cv = cu + -1
	if cv == 0 {
		br = cs
		goto m
	}
	bq = bq + 4
	cu = cv
	goto aF
aH:
	br = 0
	goto m
az:
	cr = *(*int32)(unsafe.Add(a, uint32(bp+128)))
	if cr != 0 {
		bp = cr
		goto ay
	}
	goto aH
aG:
	bs = 1
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(cw))) = bu
	bv = -1
	goto D
aE:
	cy = 19620436
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < cz {
		bu = cy
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cz + 1
	bu = cy
	goto l
ai:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = fd
	w = *(*float64)(unsafe.Add(a, uint32(b)+184))
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(af, float64(0)) != 0 {
		goto E
	}
	if base.F64_ne(base.F64_trunc(w), w) != 0 {
		goto F
	}
	if base.F64_le(base.F64_abs(w), float64(100)) == 0 {
		goto F
	}
	ar = base.I32_trunc_sat_f64_s(w)
	if ar < 1 {
		goto aI
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fC
	fe = 0
	fD = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fD
	fE = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	bw = 1
aJ:
	if bw&ar == 0 {
		goto aK
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fI
	as = b + 240
	cA = b + 56
	cB = b + 40
	T = *(*float64)(unsafe.Add(a, uint32(cA)+8))
	C = *(*float64)(unsafe.Add(a, uint32(cB)))
	c7 = base.F64_mul(T, C)
	ag = *(*float64)(unsafe.Add(a, uint32(cA)))
	D = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	c8 = base.F64_mul(ag, D)
	bK = base.F64_add(c7, c8)
	*(*float64)(unsafe.Add(a, uint32(as)+8)) = bK
	c9 = base.F64_mul(ag, C)
	da = base.F64_mul(T, D)
	bL = base.F64_sub(c9, da)
	*(*float64)(unsafe.Add(a, uint32(as))) = bL
	if base.F64_eq(bL, bL) != 0 {
		goto n
	}
	if base.F64_eq(bK, bK) != 0 {
		goto n
	}
	if base.F64_eq(base.F64_abs(ag), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		db = float64(1)
		goto aL
	}
	if base.F64_ne(base.F64_abs(T), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cC = 1
		i = T
		x = C
		j = ag
		r = D
		goto aM
	}
	db = float64(0)
aL:
	if base.F64_ne(D, D) != 0 {
		goto aN
	}
	dc = D
aO:
	if base.F64_ne(C, C) != 0 {
		goto aP
	}
	dd = C
aQ:
	if base.F64_eq(base.F64_abs(T), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aR
	}
	de = float64(0)
aS:
	cC = 0
	i = base.F64_copysign(de, T)
	x = dd
	j = base.F64_copysign(db, ag)
	r = dc
aM:
	if base.F64_eq(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		df = float64(1)
		goto aT
	}
	if base.F64_ne(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
	df = float64(0)
aT:
	if base.F64_ne(i, i) != 0 {
		goto aV
	}
	dg = i
aW:
	if base.F64_ne(j, j) != 0 {
		goto aX
	}
	dh = j
aY:
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aZ
	}
	di = float64(0)
a0:
	aB = dg
	aC = base.F64_copysign(df, x)
	aD = dh
	aE = base.F64_copysign(di, r)
G:
	dn = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(as)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aD, aE), base.F64_mul(aC, aB)), dn)
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_mul(base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aE)), dn)
n:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fK
aK:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	at = b + 240
	cD = b + 24
	cE = b + 8
	U = *(*float64)(unsafe.Add(a, uint32(cD)+8))
	E = *(*float64)(unsafe.Add(a, uint32(cE)))
	do = base.F64_mul(U, E)
	ah = *(*float64)(unsafe.Add(a, uint32(cD)))
	F = *(*float64)(unsafe.Add(a, uint32(cE)+8))
	dp = base.F64_mul(ah, F)
	bM = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = bM
	dq = base.F64_mul(ah, E)
	dr = base.F64_mul(U, F)
	bN = base.F64_sub(dq, dr)
	*(*float64)(unsafe.Add(a, uint32(at))) = bN
	if base.F64_eq(bN, bN) != 0 {
		goto o
	}
	if base.F64_eq(bM, bM) != 0 {
		goto o
	}
	if base.F64_eq(base.F64_abs(ah), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ds = float64(1)
		goto a1
	}
	if base.F64_ne(base.F64_abs(U), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cF = 1
		k = U
		y = E
		l = ah
		s = F
		goto a2
	}
	ds = float64(0)
a1:
	if base.F64_ne(F, F) != 0 {
		goto a3
	}
	dt = F
a4:
	if base.F64_ne(E, E) != 0 {
		goto a5
	}
	du = E
a6:
	if base.F64_eq(base.F64_abs(U), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a7
	}
	dv = float64(0)
a8:
	cF = 0
	k = base.F64_copysign(dv, U)
	y = du
	l = base.F64_copysign(ds, ah)
	s = dt
a2:
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dw = float64(1)
		goto a9
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ba
	}
	dw = float64(0)
a9:
	if base.F64_ne(k, k) != 0 {
		goto bb
	}
	dx = k
bc:
	if base.F64_ne(l, l) != 0 {
		goto bd
	}
	dy = l
be:
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bf
	}
	dz = float64(0)
bg:
	aF = dx
	aG = base.F64_copysign(dw, y)
	aH = dy
	aI = base.F64_copysign(dz, s)
H:
	dE = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aH, aI), base.F64_mul(aG, aF)), dE)
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_mul(base.F64_sub(base.F64_mul(aH, aG), base.F64_mul(aF, aI)), dE)
o:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fM
	cG = 1
	bx = bw << (uint(cG) % 32)
	if bx < cG {
		goto bh
	}
	if bx <= ar {
		bw = bx
		goto aJ
	}
bh:
	aa = 0
bi:
	eB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+168))
	if base.F64_eq(base.F64_abs(eC), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bj
	}
	if base.F64_ne(base.F64_abs(eB), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bk
	}
bj:
	if aa != 0 {
		aw = aa
		goto I
	}
	bB = 68
bl:
	*(*int32)(unsafe.Add(a, _consts[5])) = bB
	aw = bB
I:
	if aw == 68 {
		goto J
	}
	if aw != 18 {
		aY = eB
		aZ = eC
		goto g
	}
bm:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, fw, 16840479)
	a = m.M
	B = fv
	goto b
g:
	fq = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	if bF == fq {
		goto bn
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10]))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11]))) = fs + -1
	S = bF
K:
	Fn2386(m, S)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S+16))) = aY
	*(*float64)(unsafe.Add(a, uint32(S+8))) = aZ
	B = S
	goto b
J:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, fp, 16861864)
	a = m.M
	B = fo
	goto b
E:
	h = *(*float64)(unsafe.Add(a, uint32(b)+208))
	K = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ne(K, float64(0)) != 0 {
		goto L
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto L
	}
	eE = float64(0)
	if base.F64_ne(af, eE) != 0 {
		goto bo
	}
	eF = float64(0)
	if base.F64_lt(w, eF) == 0 {
		aY = eF
		aZ = eE
		goto g
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[5])) = 18
	goto bm
F:
	eD = float64(0)
	if base.F64_eq(w, eD) != 0 {
		aY = eD
		aZ = float64(1)
		goto g
	}
	goto E
aI:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	ff = 0
	fP = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fP
	fQ = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fQ
	by = ff - ar
	if by < 1 {
		goto M
	}
	bz = 1
bp:
	if bz&by == 0 {
		goto bq
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	au = b + 240
	cH = b + 152
	cI = b + 136
	V = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	G = *(*float64)(unsafe.Add(a, uint32(cI)))
	dF = base.F64_mul(V, G)
	ai = *(*float64)(unsafe.Add(a, uint32(cH)))
	H = *(*float64)(unsafe.Add(a, uint32(cI)+8))
	dG = base.F64_mul(ai, H)
	bO = base.F64_add(dF, dG)
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = bO
	dH = base.F64_mul(ai, G)
	dI = base.F64_mul(V, H)
	bP = base.F64_sub(dH, dI)
	*(*float64)(unsafe.Add(a, uint32(au))) = bP
	if base.F64_eq(bP, bP) != 0 {
		goto p
	}
	if base.F64_eq(bO, bO) != 0 {
		goto p
	}
	if base.F64_eq(base.F64_abs(ai), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dJ = float64(1)
		goto br
	}
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cJ = 1
		n = V
		z = G
		o = ai
		t = H
		goto bs
	}
	dJ = float64(0)
br:
	if base.F64_ne(H, H) != 0 {
		goto bt
	}
	dK = H
bu:
	if base.F64_ne(G, G) != 0 {
		goto bv
	}
	dL = G
bw:
	if base.F64_eq(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bx
	}
	dM = float64(0)
by:
	cJ = 0
	n = base.F64_copysign(dM, V)
	z = dL
	o = base.F64_copysign(dJ, ai)
	t = dK
bs:
	if base.F64_eq(base.F64_abs(z), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dN = float64(1)
		goto bz
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bA
	}
	dN = float64(0)
bz:
	if base.F64_ne(n, n) != 0 {
		goto bB
	}
	dO = n
bC:
	if base.F64_ne(o, o) != 0 {
		goto bD
	}
	dP = o
bE:
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bF
	}
	dQ = float64(0)
bG:
	aJ = dO
	aK = base.F64_copysign(dN, z)
	aL = dP
	aM = base.F64_copysign(dQ, t)
N:
	dV = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aL, aM), base.F64_mul(aK, aJ)), dV)
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_mul(base.F64_sub(base.F64_mul(aL, aK), base.F64_mul(aJ, aM)), dV)
p:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fW
bq:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	av = b + 240
	cK = b + 120
	cL = b + 104
	W = *(*float64)(unsafe.Add(a, uint32(cK)+8))
	I = *(*float64)(unsafe.Add(a, uint32(cL)))
	dW = base.F64_mul(W, I)
	aj = *(*float64)(unsafe.Add(a, uint32(cK)))
	J = *(*float64)(unsafe.Add(a, uint32(cL)+8))
	dX = base.F64_mul(aj, J)
	bQ = base.F64_add(dW, dX)
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = bQ
	dY = base.F64_mul(aj, I)
	dZ = base.F64_mul(W, J)
	bR = base.F64_sub(dY, dZ)
	*(*float64)(unsafe.Add(a, uint32(av))) = bR
	if base.F64_eq(bR, bR) != 0 {
		goto q
	}
	if base.F64_eq(bQ, bQ) != 0 {
		goto q
	}
	if base.F64_eq(base.F64_abs(aj), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d0 = float64(1)
		goto bH
	}
	if base.F64_ne(base.F64_abs(W), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cM = 1
		p = W
		A = I
		q = aj
		u = J
		goto bI
	}
	d0 = float64(0)
bH:
	if base.F64_ne(J, J) != 0 {
		goto bJ
	}
	d1 = J
bK:
	if base.F64_ne(I, I) != 0 {
		goto bL
	}
	d2 = I
bM:
	if base.F64_eq(base.F64_abs(W), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bN
	}
	d3 = float64(0)
bO:
	cM = 0
	p = base.F64_copysign(d3, W)
	A = d2
	q = base.F64_copysign(d0, aj)
	u = d1
bI:
	if base.F64_eq(base.F64_abs(A), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d4 = float64(1)
		goto bP
	}
	if base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bQ
	}
	d4 = float64(0)
bP:
	if base.F64_ne(p, p) != 0 {
		goto bR
	}
	d5 = p
bS:
	if base.F64_ne(q, q) != 0 {
		goto bT
	}
	d6 = q
bU:
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bV
	}
	d7 = float64(0)
bW:
	aN = d5
	aO = base.F64_copysign(d4, A)
	aP = d6
	aQ = base.F64_copysign(d7, u)
O:
	ec = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aP, aQ), base.F64_mul(aO, aN)), ec)
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_mul(base.F64_sub(base.F64_mul(aP, aO), base.F64_mul(aN, aQ)), ec)
q:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fY
	cN = 1
	bA = bz << (uint(cN) % 32)
	if bA < cN {
		goto M
	}
	if bA <= by {
		bz = bA
		goto bp
	}
M:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f0
	fg = 0
	f1 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f1
	f2 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f2
	f = b + 168
	v = b + 88
	cO = b + 72
	c = *(*float64)(unsafe.Add(a, uint32(cO)))
	if base.F64_lt(c, float64(0)) != 0 {
		goto bX
	}
	bS = c
bY:
	g = *(*float64)(unsafe.Add(a, uint32(cO)+8))
	ed = base.F64_neg(g)
	if base.F64_lt(g, float64(0)) != 0 {
		goto bZ
	}
	bT = g
b0:
	if base.F64_ge(bS, bT) == 0 {
		goto b1
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b2
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	*(*int32)(unsafe.Add(a, _consts[5])) = 18
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
P:
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = fh
	goto bi
aN:
	dc = base.F64_copysign(float64(0), D)
	goto aO
aP:
	dd = base.F64_copysign(float64(0), C)
	goto aQ
aR:
	de = float64(1)
	goto aS
aU:
	if cC == 0 {
		aB = i
		aC = x
		aD = j
		aE = r
		goto G
	}
	if base.F64_eq(base.F64_abs(c7), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_abs(c8), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_abs(c9), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_ne(base.F64_abs(da), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
r:
	if base.F64_ne(r, r) != 0 {
		goto b3
	}
	dj = r
b4:
	if base.F64_ne(x, x) != 0 {
		goto b5
	}
	dk = x
b6:
	if base.F64_ne(i, i) != 0 {
		goto b7
	}
	dl = i
b8:
	if base.F64_ne(j, j) != 0 {
		goto b9
	}
	dm = j
ca:
	aB = dl
	aC = dk
	aD = dm
	aE = dj
	goto G
aV:
	dg = base.F64_copysign(float64(0), i)
	goto aW
aX:
	dh = base.F64_copysign(float64(0), j)
	goto aY
aZ:
	di = float64(1)
	goto a0
b3:
	dj = base.F64_copysign(float64(0), r)
	goto b4
b5:
	dk = base.F64_copysign(float64(0), x)
	goto b6
b7:
	dl = base.F64_copysign(float64(0), i)
	goto b8
b9:
	dm = base.F64_copysign(float64(0), j)
	goto ca
a3:
	dt = base.F64_copysign(float64(0), F)
	goto a4
a5:
	du = base.F64_copysign(float64(0), E)
	goto a6
a7:
	dv = float64(1)
	goto a8
ba:
	if cF == 0 {
		aF = k
		aG = y
		aH = l
		aI = s
		goto H
	}
	if base.F64_eq(base.F64_abs(do), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_eq(base.F64_abs(dp), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_eq(base.F64_abs(dq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_ne(base.F64_abs(dr), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
s:
	if base.F64_ne(s, s) != 0 {
		goto cb
	}
	dA = s
cc:
	if base.F64_ne(y, y) != 0 {
		goto cd
	}
	dB = y
ce:
	if base.F64_ne(k, k) != 0 {
		goto cf
	}
	dC = k
cg:
	if base.F64_ne(l, l) != 0 {
		goto ch
	}
	dD = l
ci:
	aF = dC
	aG = dB
	aH = dD
	aI = dA
	goto H
bb:
	dx = base.F64_copysign(float64(0), k)
	goto bc
bd:
	dy = base.F64_copysign(float64(0), l)
	goto be
bf:
	dz = float64(1)
	goto bg
cb:
	dA = base.F64_copysign(float64(0), s)
	goto cc
cd:
	dB = base.F64_copysign(float64(0), y)
	goto ce
cf:
	dC = base.F64_copysign(float64(0), k)
	goto cg
ch:
	dD = base.F64_copysign(float64(0), l)
	goto ci
bt:
	dK = base.F64_copysign(float64(0), H)
	goto bu
bv:
	dL = base.F64_copysign(float64(0), G)
	goto bw
bx:
	dM = float64(1)
	goto by
bA:
	if cJ == 0 {
		aJ = n
		aK = z
		aL = o
		aM = t
		goto N
	}
	if base.F64_eq(base.F64_abs(dF), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_eq(base.F64_abs(dG), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_eq(base.F64_abs(dH), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_ne(base.F64_abs(dI), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
t:
	if base.F64_ne(t, t) != 0 {
		goto cj
	}
	dR = t
ck:
	if base.F64_ne(z, z) != 0 {
		goto cl
	}
	dS = z
cm:
	if base.F64_ne(n, n) != 0 {
		goto cn
	}
	dT = n
co:
	if base.F64_ne(o, o) != 0 {
		goto cp
	}
	dU = o
cq:
	aJ = dT
	aK = dS
	aL = dU
	aM = dR
	goto N
bB:
	dO = base.F64_copysign(float64(0), n)
	goto bC
bD:
	dP = base.F64_copysign(float64(0), o)
	goto bE
bF:
	dQ = float64(1)
	goto bG
cj:
	dR = base.F64_copysign(float64(0), t)
	goto ck
cl:
	dS = base.F64_copysign(float64(0), z)
	goto cm
cn:
	dT = base.F64_copysign(float64(0), n)
	goto co
cp:
	dU = base.F64_copysign(float64(0), o)
	goto cq
bJ:
	d1 = base.F64_copysign(float64(0), J)
	goto bK
bL:
	d2 = base.F64_copysign(float64(0), I)
	goto bM
bN:
	d3 = float64(1)
	goto bO
bQ:
	if cM == 0 {
		aN = p
		aO = A
		aP = q
		aQ = u
		goto O
	}
	if base.F64_eq(base.F64_abs(dW), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(dX), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(dY), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_ne(base.F64_abs(dZ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
u:
	if base.F64_ne(u, u) != 0 {
		goto cr
	}
	d8 = u
cs:
	if base.F64_ne(A, A) != 0 {
		goto ct
	}
	d9 = A
cu:
	if base.F64_ne(p, p) != 0 {
		goto cv
	}
	ea = p
cw:
	if base.F64_ne(q, q) != 0 {
		goto cx
	}
	eb = q
cy:
	aN = ea
	aO = d9
	aP = eb
	aQ = d8
	goto O
bR:
	d5 = base.F64_copysign(float64(0), p)
	goto bS
bT:
	d6 = base.F64_copysign(float64(0), q)
	goto bU
bV:
	d7 = float64(1)
	goto bW
cr:
	d8 = base.F64_copysign(float64(0), u)
	goto cs
ct:
	d9 = base.F64_copysign(float64(0), A)
	goto cu
cv:
	ea = base.F64_copysign(float64(0), p)
	goto cw
cx:
	eb = base.F64_copysign(float64(0), q)
	goto cy
cz:
	ev = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if base.F64_eq(base.F64_abs(ev), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cA
	}
	ew = float64(0)
cB:
	ex = base.F64_copysign(ew, ev)
	if base.F64_eq(em, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cC
	}
	ey = float64(0)
cD:
	ez = base.F64_copysign(ey, ak)
	eA = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_mul(base.F64_add(base.F64_mul(ex, c), base.F64_mul(ez, ed)), eA)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_mul(base.F64_add(base.F64_mul(ez, c), base.F64_mul(g, ex)), eA)
	goto P
c:
	goto P
Q:
	ak = *(*float64)(unsafe.Add(a, uint32(v)))
	em = base.F64_abs(ak)
	if base.F64_eq(em, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cE
	}
	en = base.F64_abs(c)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		aS = en
		goto R
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if base.F64_eq(base.F64_abs(f6), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto S
	}
	aS = en
R:
	eo = math.Float64frombits(uint64(0x7ff0000000000000))
	ep = base.F64_abs(g)
	if base.F64_ne(aS, eo)&base.F64_ne(ep, eo) != 0 {
		goto c
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ak)<<1) {
		goto c
	}
	bX = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bX)<<1) {
		goto c
	}
	if base.F64_ne(aS, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cF
	}
	eq = float64(1)
cG:
	er = base.F64_copysign(eq, c)
	if base.F64_ne(ep, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cH
	}
	es = float64(1)
cI:
	et = base.F64_copysign(es, g)
	eu = float64(0)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_mul(base.F64_sub(base.F64_mul(bX, er), base.F64_mul(ak, et)), eu)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_mul(base.F64_add(base.F64_mul(ak, er), base.F64_mul(et, bX)), eu)
	goto c
T:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aR
	if base.F64_eq(bW, bW) != 0 {
		goto c
	}
	if base.F64_eq(aR, aR) != 0 {
		goto c
	}
	goto Q
b2:
	ei = *(*float64)(unsafe.Add(a, uint32(v)+8))
	bV = base.F64_div(g, c)
	ej = *(*float64)(unsafe.Add(a, uint32(v)))
	ek = base.F64_add(base.F64_mul(g, bV), c)
	el = base.F64_div(base.F64_add(base.F64_mul(ei, bV), ej), ek)
	*(*float64)(unsafe.Add(a, uint32(f))) = el
	aR = base.F64_div(base.F64_sub(ei, base.F64_mul(ej, bV)), ek)
	bW = el
	goto T
b1:
	if base.F64_ge(bT, bS) == 0 {
		goto cJ
	}
	ee = *(*float64)(unsafe.Add(a, uint32(v)))
	bU = base.F64_div(c, g)
	ef = *(*float64)(unsafe.Add(a, uint32(v)+8))
	eg = base.F64_add(base.F64_mul(c, bU), g)
	eh = base.F64_div(base.F64_add(base.F64_mul(ee, bU), ef), eg)
	*(*float64)(unsafe.Add(a, uint32(f))) = eh
	aR = base.F64_div(base.F64_sub(base.F64_mul(ef, bU), ee), eg)
	bW = eh
	goto T
bX:
	bS = base.F64_neg(c)
	goto bY
bZ:
	bT = ed
	goto b0
cJ:
	cZ = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	goto Q
U:
	aS = base.F64_abs(c)
	goto R
S:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto cz
	}
	goto U
cE:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto U
	}
	goto S
cF:
	eq = float64(0)
	goto cG
cH:
	es = float64(0)
	goto cI
cA:
	ew = float64(1)
	goto cB
cC:
	ey = float64(1)
	goto cD
bk:
	if aa != 68 {
		aw = aa
		goto I
	}
	bB = 0
	goto bl
L:
	if base.F64_eq(K, K)&base.F64_eq(h, h) != 0 {
		goto cK
	}
	d = base.F64_add(h, K)
a:
	eG = base.F64_mul(w, d)
	X = base.F64_abs(K)
	Y = base.F64_abs(h)
	fi = base.B2i32(uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)))
	if uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)) {
		goto cL
	}
	Z = Y
cM:
	bH = base.I64_reinterpret_f64(Z)
	c1 = int64(uint64(bH) >> 52)
	if c1 == 2047 {
		eO = Z
		goto V
	}
	if uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)) {
		goto cN
	}
	L = X
cO:
	if base.B2i32(bH == 0) == 0 {
		goto cP
	}
	ao = L
v:
	eP = Fn9446(m, ao, w)
	a = m.M
	if base.F64_eq(af, float64(0)) != 0 {
		b3 = eP
		e = eG
		goto cQ
	}
	gb = Fn9440(m, ao)
	a = m.M
	aT = base.F64_mul(af, base.F64_neg(d))
	bI = base.I64_reinterpret_f64(aT)
	ac = base.I32_wrap_i64(int64(uint64(bI)>>52)) & 2047
	if 63 <= uint32(ac+-969) {
		goto cR
	}
	cR = ac
cS:
	fj = 0
	ge = *(*float64)(unsafe.Add(a, _consts[13]))
	eQ = *(*float64)(unsafe.Add(a, _consts[14]))
	eR = base.F64_add(base.F64_mul(aT, ge), eQ)
	eS = base.F64_sub(eR, eQ)
	gf = *(*float64)(unsafe.Add(a, _consts[15]))
	gg = *(*float64)(unsafe.Add(a, _consts[16]))
	ap = base.F64_add(base.F64_mul(eS, gf), base.F64_add(base.F64_mul(eS, gg), aT))
	b2 = base.F64_mul(ap, ap)
	gh = *(*float64)(unsafe.Add(a, _consts[17]))
	gi = *(*float64)(unsafe.Add(a, _consts[18]))
	gj = *(*float64)(unsafe.Add(a, _consts[19]))
	gk = *(*float64)(unsafe.Add(a, _consts[20]))
	bJ = base.I64_reinterpret_f64(eR)
	cS = base.I32_wrap_i64(bJ) << 4 & 2032
	gl = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[21])))
	eT = base.F64_add(base.F64_mul(base.F64_mul(b2, b2), base.F64_add(base.F64_mul(ap, gh), gi)), base.F64_add(base.F64_mul(b2, base.F64_add(base.F64_mul(ap, gj), gk)), base.F64_add(gl, ap)))
	f3 = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[22])))
	c4 = f3 + bJ<<45
	if cR != 0 {
		goto cT
	}
	gm = Fn9429(m, eT, c4, bJ)
	a = m.M
	P = gm
d:
	b3 = base.F64_mul(P, eP)
	e = base.F64_add(base.F64_mul(af, gb), eG)
cQ:
	fk = m.G0
	ad = fk - 16
	m.G0 = ad
	bD = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(bD) {
		goto cU
	}
	if uint32(bD) < 1045430272 {
		Q = e
		goto e
	}
	gn = Fn9418(m, e, float64(0), 0)
	a = m.M
	Q = gn
e:
	m.G0 = ad + 16
	fm = m.G0
	ae = fm - 16
	m.G0 = ae
	bE = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(bE) {
		goto cV
	}
	if uint32(bE) < 1044816030 {
		R = float64(1)
		goto f
	}
	gt = Fn9415(m, e, float64(0))
	a = m.M
	R = gt
f:
	m.G0 = ae + 16
	eV = base.F64_mul(b3, R)
	if base.F64_eq(base.F64_abs(eV), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cW
	}
	eW = base.F64_mul(b3, Q)
	if base.F64_ne(base.F64_abs(eW), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aY = eW
		aZ = eV
		goto g
	}
cW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
	goto J
cK:
	c0 = base.I64_reinterpret_f64(K)
	bC = base.I32_wrap_i64(int64(uint64(c0) >> 32))
	cP = base.I32_wrap_i64(c0)
	if bC+-1072693248|cP == 0 {
		f7 = Fn9411(m, h)
		a = m.M
		d = f7
		goto a
	}
	cQ = int32(uint32(bC)>>30) & 2
	bG = base.I64_reinterpret_f64(h)
	ax = cQ | base.I32_wrap_i64(int64(uint64(bG)>>63))
	ab = base.I32_wrap_i64(int64(uint64(bG)>>32)) & 2147483647
	if ab|base.I32_wrap_i64(bG) != 0 {
		goto cX
	}
	switch ax {
	default:
		bY = h
	case 2:
		goto cY
	case 3:
		goto cZ
	}
W:
	d = bY
	goto a
c0:
	ga = *(*float64)(unsafe.Add(a, uint32(ax<<3)+uint32(_consts[23])))
	bY = ga
	goto W
c1:
	if ab == 2146435072 {
		goto c2
	}
	if uint32(ab) <= uint32(ay+67108864) {
		goto c3
	}
c2:
	d = base.F64_copysign(float64(1.5707963267948966), h)
	goto a
cZ:
	d = float64(-3.141592653589793)
	goto a
cY:
	d = float64(3.141592653589793)
	goto a
cX:
	ay = bC & 2147483647
	if ay|cP == 0 {
		d = base.F64_copysign(float64(1.5707963267948966), h)
		goto a
	}
	if ay != 2146435072 {
		goto c1
	}
	if ab != 2146435072 {
		goto c0
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(ax<<3)+uint32(_consts[24])))
	d = f8
	goto a
c3:
	if cQ == 0 {
		goto c4
	}
	if uint32(ab+67108864) < uint32(ay) {
		al = float64(0)
		goto c5
	}
c4:
	f9 = Fn9411(m, base.F64_abs(base.F64_div(h, K)))
	a = m.M
	al = f9
c5:
	switch ax {
	default:
		bY = al
		goto W
	case 1:
		goto c6
	case 2:
		goto c7
	case 3:
	}
	d = base.F64_add(base.F64_add(al, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
c7:
	d = base.F64_sub(float64(3.141592653589793), base.F64_add(al, float64(-1.2246467991473532e-16)))
	goto a
c6:
	d = base.F64_neg(al)
	goto a
V:
	ao = eO
	goto v
cL:
	Z = X
	goto cM
cN:
	L = Y
	goto cO
cP:
	c2 = base.I64_reinterpret_f64(L)
	c3 = int64(uint64(c2) >> 52)
	if c3 == 2047 {
		ao = L
		goto v
	}
	if !(base.I32_wrap_i64(c3)-base.I32_wrap_i64(c1) < 65) {
		ao = base.F64_add(X, Y)
		goto v
	}
	if uint64(c2) < 6908521828386340864 {
		goto c8
	}
	eH = float64(1.90109156629516e-211)
	N = base.F64_mul(Z, eH)
	O = base.F64_mul(L, eH)
	bZ = float64(5.260135901548374e+210)
X:
	eJ = base.F64_mul(O, O)
	eK = base.F64_mul(N, N)
	eL = float64(1.34217729e+08)
	eM = base.F64_mul(N, eL)
	am = base.F64_add(eM, base.F64_sub(N, eM))
	b0 = base.F64_sub(N, am)
	eN = base.F64_mul(O, eL)
	an = base.F64_add(eN, base.F64_sub(O, eN))
	b1 = base.F64_sub(O, an)
	eO = base.F64_mul(bZ, base.F64_sqrt(base.F64_add(eJ, base.F64_add(eK, base.F64_add(base.F64_add(base.F64_mul(b0, b0), base.F64_add(base.F64_mul(base.F64_add(am, am), b0), base.F64_sub(base.F64_mul(am, am), eK))), base.F64_add(base.F64_mul(b1, b1), base.F64_add(base.F64_mul(base.F64_add(an, an), b1), base.F64_sub(base.F64_mul(an, an), eJ))))))))
	goto V
c8:
	if 2580562586483294207 < uint64(bH) {
		N = Z
		O = L
		bZ = float64(1)
		goto X
	}
	eI = float64(5.260135901548374e+210)
	N = base.F64_mul(Z, eI)
	O = base.F64_mul(L, eI)
	bZ = float64(1.90109156629516e-211)
	goto X
cR:
	if !(969 <= uint32(ac)) {
		P = float64(1)
		goto d
	}
	if uint32(ac) < 1033 {
		cR = 0
		goto cS
	}
	if bI == -4503599627370496 {
		P = float64(0)
		goto d
	}
	if ac == 2047 {
		P = base.F64_add(aT, float64(1))
		goto d
	}
	if !(-1 < bI) {
		gc = Fn9426(m, 0)
		a = m.M
		P = gc
		goto d
	}
	gd = Fn9427(m, 0)
	a = m.M
	P = gd
	goto d
cT:
	eU = base.F64_reinterpret_i64(c4)
	P = base.F64_add(base.F64_mul(eU, eT), eU)
	goto d
cU:
	if !(uint32(bD) < 2146435072) {
		Q = base.F64_sub(e, e)
		goto e
	}
	fl = Fn9417(m, e, ad)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	aV = *(*float64)(unsafe.Add(a, uint32(ad)))
	switch fl & 3 {
	default:
	case 1:
		goto c9
	case 2:
		goto da
	case 3:
		goto db
	}
	gp = Fn9418(m, aV, aU, 1)
	a = m.M
	Q = gp
	goto e
db:
	gs = Fn9415(m, aV, aU)
	a = m.M
	Q = base.F64_neg(gs)
	goto e
da:
	gr = Fn9418(m, aV, aU, 1)
	a = m.M
	Q = base.F64_neg(gr)
	goto e
c9:
	gq = Fn9415(m, aV, aU)
	a = m.M
	Q = gq
	goto e
cV:
	if !(uint32(bE) < 2146435072) {
		R = base.F64_sub(e, e)
		goto f
	}
	fn = Fn9417(m, e, ae)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(ae)))
	switch fn & 3 {
	default:
	case 1:
		goto dc
	case 2:
		goto dd
	case 3:
		goto de
	}
	gu = Fn9415(m, aX, aW)
	a = m.M
	R = gu
	goto f
de:
	gx = Fn9418(m, aX, aW, 1)
	a = m.M
	R = gx
	goto f
dd:
	gw = Fn9415(m, aX, aW)
	a = m.M
	R = base.F64_neg(gw)
	goto f
dc:
	gv = Fn9418(m, aX, aW, 1)
	a = m.M
	R = base.F64_neg(gv)
	goto f
bn:
	aA = Fn2589(m, 24)
	a = m.M
	if aA == 0 {
		ft = *(*int32)(unsafe.Add(a, _consts[1]))
		fu = Fn1228(m, ft)
		a = m.M
		B = fu
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 19579228
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < cT {
		S = aA
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = cT + 1
	S = aA
	goto K
}
func Fn1488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bh, f, V, bi, W, b, bj, bk, as, I, c, bl, bm, bn, bo, bp int32
	var bq, r, br, bs, bt, bu, bv, bw, bx, by, bz, bA, at, x, bB, bC int32
	var bD, bE, s, au, av, aw, ax, bF, y, ay, j, bG, z, az, aA, aB int32
	var aC, aD, A, aE, bH, X, Y, bI, bJ, B, C, D, bK, J, aF, aG int32
	var bL, aH, aI, aJ, Z, bM, bN, p, k, K, e, bO, aa, E, bP, aK int32
	var g, q, aL, t, aM, u, ab, aN, bQ, ac, aO, aP, aQ, aR, bR, v int32
	var aS, aT, aU, bS, bT, ad, L, N, bU, ae, bV, bW, bX, aV, af, O int32
	var d, aW, bY, bZ, ag, P, Q, b0, ah, b1, b2, b3, aX, b4, aY, ai int32
	var aZ, a0, b5, b6, R, aj, b7, l, n, a1, ak, b8, b9, ca, S, al int32
	var cb, cc, T, cd, ce, a2, F, o, am, a3, a4, cf, cg, ch, ci, cj int32
	var ck, h int32
	var G, a5, a6, w, a7, an, cl, ao, a8, a9, ba, bb, cm, ap, bc, bd float64
	var be, aq, U, bf, ar, cn, H, co, i, bg float64
	var cp int64
	bh = m.G0
	f = bh - 16
	m.G0 = f
	V = Fn3380(m, l1, f+8)
	a = m.M
	if V != 0 {
		goto o
	}
	h = 0
a:
	m.G0 = f + 16
	return h
o:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = V + -1
p:
	b = W + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[26]))))
	if bk&8 != 0 {
		W = b
		goto p
	}
	as = f + 12
	G = float64(-1)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = b + (base.B2i32(I == 45) | base.B2i32(I == 43))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[27]))))
	switch bm + -105 {
	case 0:
		goto q
	default:
		s = b
		w = G
	case 5:
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(as))) = s
	a7 = w
s:
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == au {
		goto t
	}
	i = a7
	l = au
	n = 0
b:
	a1 = l + -1
u:
	ak = a1 + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[26]))))
	if b9&8 != 0 {
		a1 = ak
		goto u
	}
	if ak != V+bi {
		goto f
	}
	ca = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	al = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	if al == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))) = cc + -1
	F = al
i:
	Fn2386(m, F)
	a = m.M
	if n != 0 {
		goto w
	}
	bg = i
x:
	*(*float64)(unsafe.Add(a, uint32(F+8))) = bg
	o = F
y:
	if l0 != 19603868 {
		goto z
	}
	h = o
	goto a
r:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[27]))))
	if bC != 97 {
		s = b
		w = G
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[27]))))
	if bE != 110 {
		s = b
		w = G
		goto c
	}
	if I == 45 {
		goto A
	}
	a6 = math.Float64frombits(uint64(0x7ff8000000000000))
B:
	s = c + 3
	w = a6
	goto c
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[27]))))
	if bo != 110 {
		s = b
		w = G
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[27]))))
	if bq != 102 {
		s = b
		w = G
		goto c
	}
	r = c + 3
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[27]))))
	if bs != 105 {
		x = r
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[27]))))
	if bu != 110 {
		x = r
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[27]))))
	if bw != 105 {
		x = r
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[27]))))
	if by != 116 {
		x = r
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[27]))))
	if bA == 121 {
		goto C
	}
	at = r
D:
	x = at
e:
	*(*int32)(unsafe.Add(a, uint32(as))) = x
	if I == 45 {
		goto E
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
F:
	a7 = a5
	goto s
C:
	at = c + 8
	goto D
E:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto F
A:
	a6 = math.Float64frombits(uint64(0xfff8000000000000))
	goto B
G:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ck, 16786384)
	a = m.M
	h = cj
	goto a
f:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ci, 16877454)
	a = m.M
	h = ch
	goto a
g:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, cg, 16800001)
	a = m.M
	h = cf
	goto a
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch av + -43 {
	case 0:
		goto H
	default:
	case 2:
		aw = 1
		goto j
	}
	y = b
	ay = av
	j = 0
I:
	if ay&255 != 48 {
		z = y
		goto k
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if bG|32 != 120 {
		z = y
		goto k
	}
	z = y + 2
k:
	az = z + -1
	aA = az
	aB = az
J:
	aC = 1
	aD = aB + aC
	A = aA + aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bH = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[30])))
	if -1 < bH {
		aA = A
		aB = aD
		goto J
	}
	if aE == 46 {
		goto K
	}
	B = A
	C = A
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	D = C - z
	if D == 0 {
		goto f
	}
	if 268435187 < D {
		goto G
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bK|32 == 112 {
		goto M
	}
	k = B
	K = 0
N:
	e = C - aD
	if D < 1 {
		g = D
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = z - C + bO + 1
	E = D
O:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aa-base.B2i32(e < E)))))
	if bP != 48 {
		g = E
		goto l
	}
	aK = 1
	if aK < E {
		aa = aa + aK
		E = E + -1
		goto O
	}
	i = float64(0)
	l = k
	n = j
	goto b
j:
	ax = W + 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	y = ax
	ay = bF
	j = aw
	goto I
H:
	aw = 0
	goto j
K:
	X = A
P:
	Y = X + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[30])))
	if -1 < bJ {
		X = Y
		goto P
	}
	B = Y
	C = X + 0
	goto L
M:
	J = B + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch aF + -43 {
	case 0, 2:
		goto Q
	default:
		aH = aF
		aI = J
	}
R:
	if 9 < uint32((aH+-48)&255) {
		goto f
	}
	aJ = aI
S:
	Z = aJ + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((bM+-48)&255) < 10 {
		aJ = Z
		goto S
	}
	bN = m.G0
	p = bN - 128
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn9520(m, p, 0)
	a = m.M
	cp = Fn9522(m, p, 10, 1, 2147483648)
	a = m.M
	m.G0 = p + 128
	k = Z
	K = base.I32_wrap_i64(cp)
	goto N
Q:
	aG = B + 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = bL
	aI = aG
	goto R
l:
	an = float64(0)
	if g == 0 {
		i = an
		l = k
		n = j
		goto b
	}
	if K < -1073741824 {
		i = an
		l = k
		n = j
		goto b
	}
	if 1073741823 < K {
		goto g
	}
	q = g + -1
	aL = 2
	t = K - e<<(uint(aL)%32)
	aM = q<<(uint(aL)%32) + t
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = u - base.B2i32(e <= q) - g
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	if aN == 48 {
		v = aM
		goto T
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[30])))
	ac = bQ
	aO = aM
U:
	aP = 1
	aQ = aO + aP
	aR = 2
	bR = base.I32_div_s(ac, aR)
	if uint32(aR) < uint32(ac+aP) {
		ac = bR
		aO = aQ
		goto U
	}
	v = aQ
T:
	if v < -1074 {
		i = an
		l = k
		n = j
		goto b
	}
	if 1024 < v {
		goto g
	}
	aS = -1021
	if aS < v {
		goto V
	}
	aT = aS
W:
	aU = aT + -53
	if t < aU {
		goto X
	}
	if 0 <= q {
		goto Y
	}
	cl = Fn9450(m, float64(0), t)
	a = m.M
	i = cl
	l = k
	n = j
	goto b
X:
	af = aU + (t ^ -1)
	O = af & 3
	d = base.I32_div_s(af, int32(4))
	if q <= d {
		aq = float64(0)
		goto m
	}
	aW = g + -2
	if (d-g)&1 == 0 {
		goto Z
	}
	ap = float64(0)
	ag = q
aa:
	if aW == d {
		aq = ap
		goto m
	}
	P = u - ag
	bc = ap
	Q = ag
ab:
	bd = float64(16)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(P-base.B2i32(e <= Q)))))
	ah = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(ah)%32))+uint32(_consts[30])))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P-base.B2i32(e < Q)+1))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(ah)%32))+uint32(_consts[30])))
	be = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(bc, bd), base.F64_convert_i32_s(b1)), bd), base.F64_convert_i32_s(b3))
	aX = Q + -2
	if d < aX {
		P = P + ah
		bc = be
		Q = aX
		goto ab
	}
	aq = be
m:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u-base.B2i32(e <= d)-d))))
	aY = 2
	ai = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(aY)%32))+uint32(_consts[30])))
	aZ = aY << (uint(O) % 32)
	U = base.F64_add(base.F64_mul(aq, float64(16)), base.F64_convert_i32_u(ai&(16-aZ)))
	if ai&(int32(1)<<(uint(O)%32)) == 0 {
		H = U
		goto d
	}
	if ai&int32(int64(int32(3)<<(uint(O)%32))+int64(int32(-1))) != 0 {
		goto h
	}
	if O != 3 {
		goto n
	}
	a0 = d + 1
	if g <= a0 {
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(u-base.B2i32(e <= a0)+(d^-1)))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[30]))))
	if b6&1 != 0 {
		goto h
	}
n:
	if af < 4 {
		H = U
		goto d
	}
	R = d
	aj = u - d + 1
ac:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj-base.B2i32(e < R)))))
	if b7 != 48 {
		goto h
	}
	if R < 2 {
		H = U
		goto d
	}
	R = R + -1
	aj = aj + 1
	goto ac
V:
	aT = v
	goto W
Y:
	if g&1 != 0 {
		goto ad
	}
	ad = q
	ao = float64(0)
ae:
	if q == 0 {
		bb = ao
		goto af
	}
	L = ad
	a8 = ao
	N = u - ad
ag:
	a9 = float64(16)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N-base.B2i32(e <= L)))))
	ae = 2
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(ae)%32))+uint32(_consts[30])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(N-base.B2i32(e < L)+1))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(ae)%32))+uint32(_consts[30])))
	ba = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(a8, a9), base.F64_convert_i32_s(bV)), a9), base.F64_convert_i32_s(bX))
	aV = L + -2
	if aV != -1 {
		L = aV
		a8 = ba
		N = N + ae
		goto ag
	}
	bb = ba
af:
	cm = Fn9450(m, bb, t)
	a = m.M
	i = cm
	l = k
	n = j
	goto b
ad:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[30])))
	ad = g + -2
	ao = base.F64_convert_i32_s(bT)
	goto ae
Z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[30])))
	ap = base.F64_convert_i32_s(bZ)
	ag = aW
	goto aa
d:
	co = Fn9450(m, H, d<<2+t)
	a = m.M
	i = co
	l = k
	n = j
	goto b
h:
	bf = base.F64_convert_i32_u(aZ)
	ar = base.F64_add(U, bf)
	if v != 1024 {
		H = ar
		goto d
	}
	cn = Fn9450(m, bf, 53)
	a = m.M
	if base.F64_eq(ar, cn) != 0 {
		goto g
	}
	H = ar
	goto d
v:
	T = Fn2589(m, 16)
	a = m.M
	if T == 0 {
		cd = *(*int32)(unsafe.Add(a, _consts[1]))
		ce = Fn1228(m, cd)
		a = m.M
		o = ce
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 19603868
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < a2 {
		F = T
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = a2 + 1
	F = T
	goto i
w:
	bg = base.F64_neg(i)
	goto x
z:
	if o == 0 {
		h = o
		goto a
	}
	am = Fn903(m, l0, o)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		h = am
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		h = am
		goto a
	}
	Fn2323(m, o)
	a = m.M
	h = am
	goto a
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, dJ, dK, a4, c, dL, P, aj, l, Q, ak, u, a5, a6, a7, dM int32
	var dN, dO, dP, a8, al, am, d, a9, an, ba, ao, ap, dQ, aq, e, b int32
	var dR, bb, dS, v, ar, bc, dT, bd, be, R, bf, dU, bg, bh, dV, dW int32
	var bi, bj, bk, dX, w, g, as, x, y, bl, at, dY, bm, bn, bo, bp int32
	var au, dZ, bq, o, d0, br, bs, bt, bu, bv, av, d1, bw, d2, bx, by int32
	var bz, bA, aw, d3, bB, bC, S, ax, bD, d4, bE, ay, bF, d5, bG, bH int32
	var bI, d6, z, h, az, A, d7, B, bJ, aA, d8, bK, bL, bM, bN, aB int32
	var d9, bO, p, ea, bP, bQ, bR, bS, bT, aC, eb, bU, ec, bV, bW, bX int32
	var bY, aD, ed, bZ, b0, aE, ee, b1, T, ef, U, b2, V, b3, b4, W int32
	var b5, b6, b7, X, b8, Y, b9, ca, Z, cb, cc, cd, eg, eh, aa, ce int32
	var ei, cf, ej, cg, ch, ci, ek, n, el, em, C, aF, cj, en, ab, ck int32
	var eo, ac, aG, ep, cl, eq, aH, cm, cn, ad, er, co, cp, es, cq, et int32
	var eu, ev, cr, cs, ct, ew, D, i, aI, E, ex, F, cu, aJ, ey, cv int32
	var cw, cx, cy, aK, ez, cz, q, eA, cA, cB, cC, cD, cE, aL, eB, cF int32
	var eC, cG, cH, cI, cJ, aM, eD, cK, cL, G, aN, cM, eE, cN, ae, aO int32
	var eF, aP, cO, cP, af, eG, cQ, cR, eH, H, j, aQ, I, eI, J, cS int32
	var aR, eJ, cT, cU, cV, cW, aS, eK, cX, r, eL, cY, cZ, c0, c1, c2 int32
	var aT, eM, c3, eN, c4, c5, c6, c7, aU, eO, c8, c9, K, aV, da, db int32
	var dc, s, dd, eP, ag, aW, de, df, dg, eQ, aX, dh, di, ah, dj, dk int32
	var aY, dl, eR, dm, dn, eS, L, k, aZ, N, O, do, a0, eT, dp, dq int32
	var dr, ds, a1, eU, dt, t, eV, du, dv, dw, dx, dy, a2, eW, dz, eX int32
	var dA, dB, dC, dD, a3, eY, dE, dF, eZ, e0, ai, dG, e1, dH, dI, e2 int32
	var e3, e4, e5, e6, e7, e8 int64
	_, _ = dK, dN
	f = l1
	if !(uint32(f) < 32) {
		dJ = *(*int32)(unsafe.Add(a, _consts[1]))
		dK = Fn1228(m, dJ)
		a = m.M
		return -1
	}
	a4 = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	P = base.B2i32(l2 != a4) & base.B2i32(dL != a4)
	aj = base.I32_div_u_s(int32(2)<<(uint(f)%32), int32(3))
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(f) < 8 {
		goto y
	}
	if 15 < uint32(f) {
		goto z
	}
	u = f + 1
d:
	if P != 0 {
		goto A
	}
	a5 = 12
B:
	a6 = a5 * aj
	a7 = Fn2579(m, int32(int64(a6)+int64(int32(1)<<(uint(u)%32)))+20)
	a = m.M
	if a7 != 0 {
		al = u
		am = a6
		d = a7
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = Fn1228(m, dM)
	a = m.M
	return -1
n:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(P)
	ba = d + 5
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+8))) = an
	ao = d + 20
	ap = a9 << (uint(al) % 32)
	if ap == an {
		goto C
	}
	base.MemoryFill(m, ao, int32(255), ap)
C:
	if am == 0 {
		goto D
	}
	base.MemoryFill(m, int32(int64(ao)+int64(ap)), int32(0), am)
D:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	aq = int32(1) << (uint(dQ) % 32)
	e = int32(int64(ao) + int64(aq))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == 0 {
		goto E
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bb = int32(int64(c)+int64(int32(1)<<(uint(dR)%32))) + 20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if dS != 0 {
		goto F
	}
	if b < 1 {
		goto G
	}
	v = int32(int64(aq)+int64(d)) + 28
	ar = 0
H:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+dT<<2+ar+4))))
	be = bb + bd<<3
	R = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bf {
		bg = R
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bf + 1
	dU = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = dU
I:
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = R
	bh = 12
	dV = *(*int32)(unsafe.Add(a, uint32(bg+bh)))
	*(*int32)(unsafe.Add(a, uint32(v+-8))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l+4+bd<<2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	bi = ar + 1
	if b != bi {
		v = v + bh
		ar = bi
		goto H
	}
G:
	if b == 0 {
		goto o
	}
	bj = -1
	bk = d + 4
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	w = int32(int64(bj<<(uint(dX)%32)) ^ int64(bj))
	g = d + 20
	as = e
	x = 0
J:
	y = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if 7 < uint32(bl) {
		goto K
	}
	at = y & w
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g+at))))
	if dY == 255 {
		bq = at
		goto L
	}
	bm = y
	bn = at
M:
	bo = 5
	bp = int32(uint32(bm) >> (uint(bo) % 32))
	au = (bp + bn*bo + 1) & w
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+au))))
	if dZ != 255 {
		bm = bp
		bn = au
		goto M
	}
	bq = au
L:
	*(*uint8)(unsafe.Add(a, uint32(g+bq))) = uint8(x)
p:
	bC = x + 1
	if bC != b {
		as = as + 12
		x = bC
		goto J
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + -1
	if aE != 1 {
		goto e
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	b1 = int32(1) << (uint(ee) % 32)
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ef == 0 {
		goto N
	}
	if T < 1 {
		goto f
	}
	U = int32(int64(b1)+int64(c)) + 24
	b2 = T
O:
	V = *(*int32)(unsafe.Add(a, uint32(U+-4)))
	if V == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto g
	}
	Fn2323(m, V)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	if W == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto h
	}
	Fn2323(m, W)
	a = m.M
h:
	b7 = b2 + -1
	if b7 != 0 {
		U = U + 8
		b2 = b7
		goto O
	}
f:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if eg != 3 {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if eh != 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	if 79 < uint32(ce) {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32]))) = ce + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33]))) = c
P:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = cf
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if ej == cf {
		goto Q
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ch == cg {
		goto b
	}
	ci = ch << 2
	if ci == 0 {
		goto b
	}
	base.MemoryFill(m, l+4, int32(0), ci)
b:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(dH+16))) = b
	dI = dH + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = e2 - b
	return 0
R:
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33]))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32]))) = dP + -1
	a8 = 3
	al = a8
	am = aj << (uint(a8) % 32)
	d = ak
	goto n
z:
	u = f + 2
	goto d
y:
	if base.B2i32(f != 3)|(P^1) != 0 {
		u = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if ak != 0 {
		goto R
	}
	u = 3
	goto d
A:
	a5 = 8
	goto B
E:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	n = int32(int64(c)+int64(int32(1)<<(uint(ek)%32))) + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if el != 0 {
		goto S
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if em == b {
		goto T
	}
	if b < 1 {
		goto a
	}
	if b == 1 {
		cm = n
		cn = 0
		goto U
	}
	C = n
	aF = 0
q:
	cj = C + 12
	en = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if en == 0 {
		C = cj
		goto q
	}
	ab = e + aF*12
	ck = C + 0
	eo = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = eo
	e3 = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = e3
	ac = cj
V:
	aG = ac + 12
	ep = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if ep == 0 {
		ac = aG
		goto V
	}
	cl = ac + 0
	eq = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = eq
	e4 = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = e4
	aH = aF + 2
	if aH != b&2147483646 {
		C = aG
		aF = aH
		goto q
	}
	if b&1 == 0 {
		goto a
	}
	cm = aG
	cn = aH
U:
	ad = cm + 8
W:
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if er == 0 {
		ad = ad + 12
		goto W
	}
	co = e + cn*12
	cp = ad + -8
	es = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = es
	e5 = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(co))) = e5
a:
	if b == 0 {
		goto j
	}
	dm = -1
	dn = d + 4
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	L = int32(int64(dm<<(uint(eS)%32)) ^ int64(dm))
	k = d + 20
	aZ = e
	N = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if 7 < uint32(do) {
		goto Y
	}
	a0 = O & L
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k+a0))))
	if eT == 255 {
		dt = a0
		goto Z
	}
	dp = O
	dq = a0
aa:
	dr = 5
	ds = int32(uint32(dp) >> (uint(dr) % 32))
	a1 = (ds + dq*dr + 1) & L
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(k+a1))))
	if eU != 255 {
		dp = ds
		dq = a1
		goto aa
	}
	dt = a1
Z:
	*(*uint8)(unsafe.Add(a, uint32(k+dt))) = uint8(N)
r:
	dF = N + 1
	if dF != b {
		aZ = aZ + 12
		N = dF
		goto X
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
	if c == 19614452 {
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if eZ != 3 {
		goto k
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if e0 != 1 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	dG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	if 79 < uint32(dG) {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32]))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33]))) = c
	goto b
F:
	if b < 1 {
		goto ab
	}
	S = int32(int64(aq)+int64(d)) + 24
	ax = 0
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+d4<<2+ax+4))))
	ay = *(*int32)(unsafe.Add(a, uint32(bb+bE<<3)))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(S+-4))) = ay
	d5 = *(*int32)(unsafe.Add(a, uint32(l+4+bE<<2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	bG = ax + 1
	if b != bG {
		S = S + 8
		ax = bG
		goto ac
	}
ab:
	if b == 0 {
		goto ae
	}
	bH = -1
	bI = d + 4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	z = int32(int64(bH<<(uint(d6)%32)) ^ int64(bH))
	h = d + 20
	az = e
	A = 0
af:
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	B = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if 7 < uint32(bJ) {
		goto ag
	}
	aA = B & z
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aA))))
	if d8 == 255 {
		bO = aA
		goto ah
	}
	bK = B
	bL = aA
ai:
	bM = 5
	bN = int32(uint32(bK) >> (uint(bM) % 32))
	aB = (bN + bL*bM + 1) & z
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aB))))
	if d9 != 255 {
		bK = bN
		bL = aB
		goto ai
	}
	bO = aB
ah:
	*(*uint8)(unsafe.Add(a, uint32(h+bO))) = uint8(A)
s:
	b0 = A + 1
	if b0 != b {
		az = az + 8
		A = b0
		goto af
	}
ae:
	goto o
K:
	o = y & w
	if 15 < uint32(bl) {
		goto aj
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(g+o<<1))))
	if d0 == 65535 {
		bw = o
		goto ak
	}
	br = y
	bs = o
al:
	bt = 5
	bu = int32(uint32(br) >> (uint(bt) % 32))
	bv = 1
	av = (bu + bs*bt + bv) & w
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(g+av<<(uint(bv)%32)))))
	if d1 != 65535 {
		br = bu
		bs = av
		goto al
	}
	bw = av
ak:
	*(*uint16)(unsafe.Add(a, uint32(g+bw<<1))) = uint16(x)
	goto p
aj:
	d2 = *(*int32)(unsafe.Add(a, uint32(g+o<<2)))
	if d2 == -1 {
		bB = o
		goto am
	}
	bx = y
	by = o
an:
	bz = 5
	bA = int32(uint32(bx) >> (uint(bz) % 32))
	aw = (bA + by*bz + 1) & w
	d3 = *(*int32)(unsafe.Add(a, uint32(g+aw<<2)))
	if d3 != -1 {
		bx = bA
		by = aw
		goto an
	}
	bB = aw
am:
	*(*int32)(unsafe.Add(a, uint32(g+bB<<2))) = x
	goto p
ag:
	p = B & z
	if 15 < uint32(bJ) {
		goto ao
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(h+p<<1))))
	if ea == 65535 {
		bU = p
		goto ap
	}
	bP = B
	bQ = p
aq:
	bR = 5
	bS = int32(uint32(bP) >> (uint(bR) % 32))
	bT = 1
	aC = (bS + bQ*bR + bT) & z
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(h+aC<<(uint(bT)%32)))))
	if eb != 65535 {
		bP = bS
		bQ = aC
		goto aq
	}
	bU = aC
ap:
	*(*uint16)(unsafe.Add(a, uint32(h+bU<<1))) = uint16(A)
	goto s
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	if ec == -1 {
		bZ = p
		goto ar
	}
	bV = B
	bW = p
as:
	bX = 5
	bY = int32(uint32(bV) >> (uint(bX) % 32))
	aD = (bY + bW*bX + 1) & z
	ed = *(*int32)(unsafe.Add(a, uint32(h+aD<<2)))
	if ed != -1 {
		bV = bY
		bW = aD
		goto as
	}
	bZ = aD
ar:
	*(*int32)(unsafe.Add(a, uint32(h+bZ<<2))) = A
	goto s
e:
	goto P
N:
	if T < 1 {
		goto f
	}
	X = int32(int64(b1)+int64(c)) + 28
	b8 = T
at:
	Y = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	if Y == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto l
	}
	Fn2323(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	if Z == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto m
	}
	Fn2323(m, Z)
	a = m.M
m:
	cd = b8 + -1
	if cd != 0 {
		X = X + 12
		b8 = cd
		goto at
	}
	goto f
i:
	Fn2582(m, c)
	a = m.M
	goto e
Q:
	Fn2582(m, l)
	a = m.M
	goto b
S:
	if P == 0 {
		goto au
	}
	et = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if et != b {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+6))))
	if ev != 1 {
		goto t
	}
	cr = b << 3
	if cr == 0 {
		goto c
	}
	base.MemoryCopy(m, e, n, cr)
	if b == 0 {
		goto av
	}
	cs = -1
	ct = d + 4
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	D = int32(int64(cs<<(uint(ew)%32)) ^ int64(cs))
	i = d + 20
	aI = e
	E = 0
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if 7 < uint32(cu) {
		goto ax
	}
	aJ = F & D
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(i+aJ))))
	if ey == 255 {
		cz = aJ
		goto ay
	}
	cv = F
	cw = aJ
az:
	cx = 5
	cy = int32(uint32(cv) >> (uint(cx) % 32))
	aK = (cy + cw*cx + 1) & D
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(i+aK))))
	if ez != 255 {
		cv = cy
		cw = aK
		goto az
	}
	cz = aK
ay:
	*(*uint8)(unsafe.Add(a, uint32(i+cz))) = uint8(E)
u:
	cL = E + 1
	if cL != b {
		aI = aI + 8
		E = cL
		goto aw
	}
av:
	goto j
T:
	cq = b * 12
	if cq == 0 {
		goto a
	}
	base.MemoryCopy(m, e, n, cq)
	goto a
au:
	if b < 1 {
		goto a
	}
	if b == 1 {
		dh = n
		di = 0
		goto aA
	}
	K = n
	aV = 0
v:
	da = K + 8
	db = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if db == 0 {
		K = da
		goto v
	}
	dc = 12
	s = e + aV*dc
	dd = *(*int32)(unsafe.Add(a, uint32(K+0)))
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dd
	*(*int32)(unsafe.Add(a, uint32(s+8))) = db
	eP = *(*int32)(unsafe.Add(a, uint32(dd+dc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	ag = da
aB:
	aW = ag + 8
	de = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if de == 0 {
		ag = aW
		goto aB
	}
	df = *(*int32)(unsafe.Add(a, uint32(ag+0)))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = df
	*(*int32)(unsafe.Add(a, uint32(s+20))) = de
	dg = 12
	eQ = *(*int32)(unsafe.Add(a, uint32(df+dg)))
	*(*int32)(unsafe.Add(a, uint32(s+dg))) = eQ
	aX = aV + 2
	if aX != b&2147483646 {
		K = aW
		aV = aX
		goto v
	}
	if b&1 == 0 {
		goto a
	}
	dh = aW
	di = aX
aA:
	ah = dh + 4
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dj == 0 {
		ah = ah + 8
		goto aC
	}
	dk = 12
	aY = e + di*dk
	dl = *(*int32)(unsafe.Add(a, uint32(ah+-4)))
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = dl
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = dj
	eR = *(*int32)(unsafe.Add(a, uint32(dl+dk)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = eR
	goto a
c:
	if b == 0 {
		goto aD
	}
	cQ = -1
	cR = d + 4
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	H = int32(int64(cQ<<(uint(eH)%32)) ^ int64(cQ))
	j = d + 20
	aQ = e
	I = 0
aE:
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = *(*int32)(unsafe.Add(a, uint32(eI+12)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if 7 < uint32(cS) {
		goto aF
	}
	aR = J & H
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aR))))
	if eJ == 255 {
		cX = aR
		goto aG
	}
	cT = J
	cU = aR
aH:
	cV = 5
	cW = int32(uint32(cT) >> (uint(cV) % 32))
	aS = (cW + cU*cV + 1) & H
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(j+aS))))
	if eK != 255 {
		cT = cW
		cU = aS
		goto aH
	}
	cX = aS
aG:
	*(*uint8)(unsafe.Add(a, uint32(j+cX))) = uint8(I)
w:
	c9 = I + 1
	if c9 != b {
		aQ = aQ + 8
		I = c9
		goto aE
	}
aD:
	goto j
t:
	if b < 1 {
		goto c
	}
	if b == 1 {
		cO = n
		cP = 0
		goto aI
	}
	G = n
	aN = 0
x:
	cM = G + 8
	eE = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eE == 0 {
		G = cM
		goto x
	}
	cN = e + aN<<3
	e6 = *(*int64)(unsafe.Add(a, uint32(G+0)))
	*(*int64)(unsafe.Add(a, uint32(cN))) = e6
	ae = cM
aJ:
	aO = ae + 8
	eF = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if eF == 0 {
		ae = aO
		goto aJ
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(ae+0)))
	*(*int64)(unsafe.Add(a, uint32(cN+8))) = e7
	aP = aN + 2
	if aP != b&2147483646 {
		G = aO
		aN = aP
		goto x
	}
	if b&1 == 0 {
		goto c
	}
	cO = aO
	cP = aP
aI:
	af = cO + 4
aK:
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if eG == 0 {
		af = af + 8
		goto aK
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(af+-4)))
	*(*int64)(unsafe.Add(a, uint32(e+cP<<3))) = e8
	goto c
ax:
	q = F & D
	if 15 < uint32(cu) {
		goto aL
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(i+q<<1))))
	if eA == 65535 {
		cF = q
		goto aM
	}
	cA = F
	cB = q
aN:
	cC = 5
	cD = int32(uint32(cA) >> (uint(cC) % 32))
	cE = 1
	aL = (cD + cB*cC + cE) & D
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(i+aL<<(uint(cE)%32)))))
	if eB != 65535 {
		cA = cD
		cB = aL
		goto aN
	}
	cF = aL
aM:
	*(*uint16)(unsafe.Add(a, uint32(i+cF<<1))) = uint16(E)
	goto u
aL:
	eC = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	if eC == -1 {
		cK = q
		goto aO
	}
	cG = F
	cH = q
aP:
	cI = 5
	cJ = int32(uint32(cG) >> (uint(cI) % 32))
	aM = (cJ + cH*cI + 1) & D
	eD = *(*int32)(unsafe.Add(a, uint32(i+aM<<2)))
	if eD != -1 {
		cG = cJ
		cH = aM
		goto aP
	}
	cK = aM
aO:
	*(*int32)(unsafe.Add(a, uint32(i+cK<<2))) = E
	goto u
aF:
	r = J & H
	if 15 < uint32(cS) {
		goto aQ
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(j+r<<1))))
	if eL == 65535 {
		c3 = r
		goto aR
	}
	cY = J
	cZ = r
aS:
	c0 = 5
	c1 = int32(uint32(cY) >> (uint(c0) % 32))
	c2 = 1
	aT = (c1 + cZ*c0 + c2) & H
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(j+aT<<(uint(c2)%32)))))
	if eM != 65535 {
		cY = c1
		cZ = aT
		goto aS
	}
	c3 = aT
aR:
	*(*uint16)(unsafe.Add(a, uint32(j+c3<<1))) = uint16(I)
	goto w
aQ:
	eN = *(*int32)(unsafe.Add(a, uint32(j+r<<2)))
	if eN == -1 {
		c8 = r
		goto aT
	}
	c4 = J
	c5 = r
aU:
	c6 = 5
	c7 = int32(uint32(c4) >> (uint(c6) % 32))
	aU = (c7 + c5*c6 + 1) & H
	eO = *(*int32)(unsafe.Add(a, uint32(j+aU<<2)))
	if eO != -1 {
		c4 = c7
		c5 = aU
		goto aU
	}
	c8 = aU
aT:
	*(*int32)(unsafe.Add(a, uint32(j+c8<<2))) = I
	goto w
Y:
	t = O & L
	if 15 < uint32(do) {
		goto aV
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(k+t<<1))))
	if eV == 65535 {
		dz = t
		goto aW
	}
	du = O
	dv = t
aX:
	dw = 5
	dx = int32(uint32(du) >> (uint(dw) % 32))
	dy = 1
	a2 = (dx + dv*dw + dy) & L
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(k+a2<<(uint(dy)%32)))))
	if eW != 65535 {
		du = dx
		dv = a2
		goto aX
	}
	dz = a2
aW:
	*(*uint16)(unsafe.Add(a, uint32(k+dz<<1))) = uint16(N)
	goto r
aV:
	eX = *(*int32)(unsafe.Add(a, uint32(k+t<<2)))
	if eX == -1 {
		dE = t
		goto aY
	}
	dA = O
	dB = t
aZ:
	dC = 5
	dD = int32(uint32(dA) >> (uint(dC) % 32))
	a3 = (dD + dB*dC + 1) & L
	eY = *(*int32)(unsafe.Add(a, uint32(k+a3<<2)))
	if eY != -1 {
		dA = dD
		dB = a3
		goto aZ
	}
	dE = a3
aY:
	*(*int32)(unsafe.Add(a, uint32(k+dE<<2))) = N
	goto r
k:
	Fn2582(m, c)
	a = m.M
	goto b
}
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cG, o, cH, a5, a6, a7, a8, cI, h, k, a9, cJ, ba, bb, ab, bc int32
	var bd, be, ac, bf, cK, bg, bh, bi, l, bj, cL, ad, bk, cM, bl, cN int32
	var ae, bm, cO, p, bn, bo, af, cP, bp, bq, ag, cQ, br, bs, cR, bt int32
	var bu, b, ah, cS, q, bv, bw, ai, cT, bx, by, cU, bz, bA, aj, cV int32
	var bB, B, cW, bC, e, cX, f, r, ak, C, al, cY, am, D, an, cZ int32
	var ao, E, ap, c0, aq, F, ar, c1, as, G, H, bD, I, at, c2, bE int32
	var au, av, c3, bF, aw, ax, c4, bG, ay, az, c5, bH, aA, aB, bI, c int32
	var aC, bJ, bK, aD, c6, bL, s, c7, bM, d, J, bN, K, aE, c8, bO int32
	var bP, L, aF, c9, bQ, bR, N, aG, da, bS, bT, O, aH, db, bU, aI int32
	var bV, dc, aJ, dd, t, P, bW, u, aK, bX, bY, Q, aL, aM, bZ, n int32
	var R, aN, de, b0, df, dg, dh, b1, b2, di, b3, dj, dk, b4, dl, dm int32
	var dn, v, aO, b5, b6, b7, b8, b9, aP, w, ca, cb, cc, aQ, cd, do int32
	var ce, dp, dq, cf, cg, dr, ds, ch, dt, ci, aR, x, cj, du, i, ck int32
	var cl, cm, cn, S, dv, y, z, co, cp, cq, cr, cs, aS, aT, A, ct int32
	var aU, aV, cu, cv, aW, g, cw, cx, cy, dw, dx, dy, dz, dA, cz, dB int32
	var dC, j, dD, cA, dE, cB int32
	var dF, aX, dG, T, U, cC, dH, dI, aY, dJ, dK, dL, aZ, dM, V, W int64
	var cD, dN, a0, dO, dP, a1, dQ, X, Y, cE, dR, a2, dS, dT, a3, dU int64
	var Z, aa, cF, dV, a4, dW int64
	_, _, _, _, _ = cY, cZ, c0, c1, c7
	cG = m.G0
	o = cG - 16
	m.G0 = o
	if l3 == 0 {
		goto v
	}
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cH)
v:
	a5 = 19624704
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = a5
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = a6
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(a7)
	a8 = l4 + 448
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cI + a7
	h = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	k = h + 352
	a9 = base.B2i32(19620544 <= uint32(k)) & base.B2i32(uint32(k) < uint32(a5))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ba = cJ << 15
	if ba < a6 {
		goto w
	}
	if a9 == 0 {
		goto x
	}
	bb = h + 368
	dF = *(*int64)(unsafe.Add(a, uint32(bb)))
	aX = dF + 1
	*(*int64)(unsafe.Add(a, uint32(bb))) = aX
	ab = h + 360
	dG = *(*int64)(unsafe.Add(a, uint32(ab)))
	T = dG
y:
	if aX <= T {
		goto z
	}
	U = *(*int64)(unsafe.Add(a, uint32(ab)))
	if U == T {
		goto A
	}
	cC = U
B:
	*(*int64)(unsafe.Add(a, uint32(ab))) = cC
	if U != T {
		T = U
		goto y
	}
z:
	dH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dH + 1
	l = 1
d:
	bj = l4 + 432
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	ad = cL + l
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	bk = l4 + 436
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(ad) <= uint32(cM) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
C:
	bl = l4 + 440
	cN = *(*int32)(unsafe.Add(a, uint32(bl)))
	ae = cN + ba
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = l4 + 444
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(ae) <= uint32(cO) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ae
D:
	p = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	bn = p + 376
	if uint32(bn) < 19620544 {
		goto j
	}
	if 19624704 <= uint32(bn) {
		goto j
	}
	bo = p + 392
	dP = *(*int64)(unsafe.Add(a, uint32(bo)))
	a1 = dP + -1
	*(*int64)(unsafe.Add(a, uint32(bo))) = a1
	af = p + 384
	dQ = *(*int64)(unsafe.Add(a, uint32(af)))
	X = dQ
E:
	if a1 <= X {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(af)))
	cP = base.B2i32(Y == X)
	if Y == X {
		goto F
	}
	cE = Y
G:
	*(*int64)(unsafe.Add(a, uint32(af))) = cE
	if cP == 0 {
		X = Y
		goto E
	}
g:
	ag = l0 + 124
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	br = 60
	bs = ag + cQ*br
	cR = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	bt = ag + cR*br
	if uint32(bt) <= uint32(bs) {
		goto H
	}
	bu = l0 + 80
	b = bs
I:
	ah = b + 32
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cS == 0 {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	bv = q + 120
	if uint32(bv) < 19620544 {
		goto k
	}
	if 19624704 <= uint32(bv) {
		goto k
	}
	bw = q + 136
	dT = *(*int64)(unsafe.Add(a, uint32(bw)))
	a3 = dT + -1
	*(*int64)(unsafe.Add(a, uint32(bw))) = a3
	ai = q + 128
	dU = *(*int64)(unsafe.Add(a, uint32(ai)))
	Z = dU
K:
	if a3 <= Z {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(ai)))
	cT = base.B2i32(aa == Z)
	if aa == Z {
		goto L
	}
	cF = aa
M:
	*(*int64)(unsafe.Add(a, uint32(ai))) = cF
	if cT == 0 {
		Z = aa
		goto K
	}
h:
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+193))))
	bA = b + 27
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bz == aj {
		e = l1
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	if bB == 0 {
		goto N
	}
	B = bB
O:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B+193))))
	if cW == aj {
		e = B
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B+188)))
	if bC != 0 {
		B = bC
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	Fn2427(m, 21, 17037795, o)
	a = m.M
	e = l1
l:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = e
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e+193))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(cX)
	f = 0
	r = 1
	ak = b + 40
P:
	C = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = C & 3
	if al != 1 {
		goto Q
	}
	cY = Fn9168(m)
	a = m.M
	am = b + 40
R:
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	an = D & 3
	if an != 1 {
		goto S
	}
	cZ = Fn9168(m)
	a = m.M
	ao = b + 40
T:
	E = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = E & 3
	if ap != 1 {
		goto U
	}
	c0 = Fn9168(m)
	a = m.M
	aq = b + 40
V:
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = F & 3
	if ar != 1 {
		goto W
	}
	c1 = Fn9168(m)
	a = m.M
	as = b + 40
X:
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	H = G & 3
	bD = 1
	I = base.B2i32(H != bD)
	if H == bD {
		c = I
		goto a
	}
	if f == H {
		c = I
		goto a
	}
	if r|base.B2i32(H != 3) == 0 {
		c = I
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	c2 = base.B2i32(at == G)
	if at == G {
		goto Y
	}
	bE = at
Z:
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	if c2 == 0 {
		goto X
	}
	c = I
a:
	if c != 0 {
		goto b
	}
	aC = 0
aa:
	bJ = aC + -1
	if uint32(aC) < 2 {
		goto ab
	}
	bK = Fn9226(m)
	a = m.M
	if bK != 0 {
		goto ac
	}
m:
	if uint32(bJ) < 10 {
		goto ad
	}
	bM = 10
n:
	d = b + 40
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	switch J & 3 {
	case 0:
		goto b
	case 1:
		goto ae
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == J {
		goto af
	}
	bV = aI
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if aI != J {
		goto n
	}
b:
	dc = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(dc) < 4 {
		goto e
	}
	aJ = b + 40
	dd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	t = dd
ah:
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if P == t {
		goto ai
	}
	bW = P
aj:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bW
	if P != t {
		t = P
		goto ah
	}
	u = t & -4
	if u == 0 {
		goto e
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY != 0 {
		goto ak
	}
	n = bX
	R = u
i:
	if uint32(n) <= uint32(aK) {
		goto al
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if b1 == 0 {
		goto o
	}
	b2 = b + 16
	di = *(*int32)(unsafe.Add(a, uint32(b2)))
	if di == 0 {
		goto am
	}
o:
	b4 = b + 24
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if dl != 0 {
		goto an
	}
	dm = Fn2486(m, b, l4)
	a = m.M
	j = dm
c:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	cA = j + dD*60
	if uint32(cA) < uint32(bt) {
		b = cA
		goto I
	}
H:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if dE != 0 {
		cB = l0
		goto ao
	}
	Fn2487(m, l0, l4)
	a = m.M
	cB = 0
ao:
	m.G0 = o + 16
	return cB
w:
	if a9 == 0 {
		goto ap
	}
	be = h + 368
	dL = *(*int64)(unsafe.Add(a, uint32(be)))
	aZ = dL + -1
	*(*int64)(unsafe.Add(a, uint32(be))) = aZ
	ac = h + 360
	dM = *(*int64)(unsafe.Add(a, uint32(ac)))
	V = dM
aq:
	bf = -1
	if aZ <= V {
		l = bf
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(ac)))
	cK = base.B2i32(W == V)
	if W == V {
		goto ar
	}
	cD = W
as:
	*(*int64)(unsafe.Add(a, uint32(ac))) = cD
	if cK == 0 {
		V = W
		goto aq
	}
	l = bf
	goto d
x:
	bc = h + 368
	dI = *(*int64)(unsafe.Add(a, uint32(bc)))
	aY = dI + 1
	*(*int64)(unsafe.Add(a, uint32(bc))) = aY
	bd = h + 360
	dJ = *(*int64)(unsafe.Add(a, uint32(bd)))
	if aY <= dJ {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(bd))) = aY
at:
	dK = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dK + 1
	l = 1
	goto d
A:
	cC = aX
	goto B
ap:
	bg = h + 368
	dN = *(*int64)(unsafe.Add(a, uint32(bg)))
	a0 = dN + -1
	*(*int64)(unsafe.Add(a, uint32(bg))) = a0
	bh = -1
	bi = h + 360
	dO = *(*int64)(unsafe.Add(a, uint32(bi)))
	if a0 <= dO {
		l = bh
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = a0
	l = bh
	goto d
ar:
	cD = aZ
	goto as
j:
	bp = p + 392
	dR = *(*int64)(unsafe.Add(a, uint32(bp)))
	a2 = dR + -1
	*(*int64)(unsafe.Add(a, uint32(bp))) = a2
	bq = p + 384
	dS = *(*int64)(unsafe.Add(a, uint32(bq)))
	if a2 <= dS {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = a2
	goto g
F:
	cE = a1
	goto G
J:
	dC = Fn2518(m, b, l4)
	a = m.M
	j = dC
	goto c
k:
	bx = q + 136
	dV = *(*int64)(unsafe.Add(a, uint32(bx)))
	a4 = dV + -1
	*(*int64)(unsafe.Add(a, uint32(bx))) = a4
	by = q + 128
	dW = *(*int64)(unsafe.Add(a, uint32(by)))
	if a4 <= dW {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(by))) = a4
	goto h
L:
	cF = a3
	goto M
au:
	c = aA
	goto a
Q:
	aA = 1
	if f == al {
		c = aA
		goto a
	}
	if r|base.B2i32(al != 3) == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aB == C {
		goto av
	}
	bI = aB
aw:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI
	if aB != C {
		goto P
	}
	goto au
S:
	ay = 1
	if f == an {
		c = ay
		goto a
	}
	if r|base.B2i32(an != 3) == 0 {
		c = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(am)))
	c5 = base.B2i32(az == D)
	if az == D {
		goto ax
	}
	bH = az
ay:
	*(*int32)(unsafe.Add(a, uint32(am))) = bH
	if c5 == 0 {
		goto R
	}
	c = ay
	goto a
U:
	aw = 1
	if f == ap {
		c = aw
		goto a
	}
	if r|base.B2i32(ap != 3) == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ao)))
	c4 = base.B2i32(ax == E)
	if ax == E {
		goto az
	}
	bG = ax
aA:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG
	if c4 == 0 {
		goto T
	}
	c = aw
	goto a
W:
	au = 1
	if f == ar {
		c = au
		goto a
	}
	if r|base.B2i32(ar != 3) == 0 {
		c = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(aq)))
	c3 = base.B2i32(av == F)
	if av == F {
		goto aB
	}
	bF = av
aC:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF
	if c3 == 0 {
		goto V
	}
	c = au
	goto a
Y:
	bE = G&-4 | f
	goto Z
aB:
	bF = F&-4 | f
	goto aC
az:
	bG = E&-4 | f
	goto aA
ax:
	bH = D&-4 | f
	goto ay
av:
	bI = C&-4 | f
	goto aw
ab:
	aD = 0
	c6 = m.G0
	bL = 16
	s = c6 - bL
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aD)
	c7 = Fn9178(m, 19551288, aD, s, aD)
	a = m.M
	m.G0 = s + bL
	goto m
ac:
	*(*int32)(unsafe.Add(a, _consts[5])) = bK
	goto m
ad:
	bM = bJ
	goto n
ae:
	bN = Fn9226(m)
	a = m.M
	if bN != 0 {
		goto aD
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	switch K & 3 {
	case 0:
		goto b
	case 1:
		goto aE
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	c8 = base.B2i32(aE == K)
	if aE == K {
		goto aF
	}
	bO = aE
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if c8 == 0 {
		goto p
	}
	goto b
aD:
	*(*int32)(unsafe.Add(a, _consts[5])) = bN
	goto p
aE:
	bP = Fn9226(m)
	a = m.M
	if bP != 0 {
		goto aH
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	switch L & 3 {
	case 0:
		goto b
	case 1:
		goto aI
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = base.B2i32(aF == L)
	if aF == L {
		goto aJ
	}
	bQ = aF
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if c9 == 0 {
		goto q
	}
	goto b
aF:
	bO = K & -4
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[5])) = bP
	goto q
aI:
	bR = Fn9226(m)
	a = m.M
	if bR != 0 {
		goto aL
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	switch N & 3 {
	case 0:
		goto b
	case 1:
		goto aM
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	da = base.B2i32(aG == N)
	if aG == N {
		goto aN
	}
	bS = aG
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if da == 0 {
		goto r
	}
	goto b
aJ:
	bQ = L & -4
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[5])) = bR
	goto r
aM:
	bT = Fn9226(m)
	a = m.M
	if bT != 0 {
		goto aP
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	switch O & 3 {
	case 0:
		goto b
	case 1:
		aC = bM
		goto aa
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	db = base.B2i32(aH == O)
	if aH == O {
		goto aQ
	}
	bU = aH
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if db == 0 {
		goto s
	}
	goto b
aN:
	bS = N & -4
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[5])) = bT
	goto s
aQ:
	bU = O & -4
	goto aR
af:
	bV = J & -4
	goto ag
ai:
	bW = t & 3
	goto aj
ak:
	if aK == 0 {
		n = bX
		R = u
		goto i
	}
	Q = bY
	aL = 1
aS:
	aM = aL + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bZ == 0 {
		n = aM
		R = Q
		goto i
	}
	if uint32(aL) < uint32(aK) {
		Q = bZ
		aL = aM
		goto aS
	}
	n = aM
	R = Q
	goto i
al:
	aN = b + 24
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if !(uint32(n) <= uint32(de)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto e
	}
	b0 = b + 20
	df = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	*(*int32)(unsafe.Add(a, uint32(b0))) = u
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	dh = dg - n
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(dh)
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1
	b3 = b + 15
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	dk = dj & 254
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(dk)
	goto o
an:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = dn + 3
	aO = int32(uint32(v) >> 2)
	if 19 < uint32(v) {
		goto aT
	}
	b5 = 1
	if 7 < uint32(v) {
		goto aU
	}
	b6 = b5
aV:
	aP = b6
t:
	w = e + aP*12
	ca = w + 712
	cb = *(*int32)(unsafe.Add(a, uint32(w+720)))
	cc = base.B2i32(cb == 32776)
	aQ = b + 14
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cc == cd&1 {
		ch = cd
		goto aW
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ce = do + 176
	dp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	cf = dp * dq
	if cb == 32776 {
		goto aX
	}
	cg = 0 - cf
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	ch = ds
aW:
	dt = ch&254 | cc
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dt)
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ci
	aR = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	if aR == ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR+52))) = b
a0:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b
	x = *(*int32)(unsafe.Add(a, uint32(w+720)))
	if 512 < uint32(x) {
		goto f
	}
	cj = x + 3
	du = *(*int32)(unsafe.Add(a, uint32(e+cj&-4+196)))
	if du == b {
		goto f
	}
	i = int32(uint32(cj) >> 2)
	if uint32(x) < 5 {
		A = 0
		goto a1
	}
	if 16 < uint32(x) {
		goto a2
	}
	cn = (i + 1) & 14
a3:
	S = w + 700
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(S+8)))
	y = dv + 3
	z = int32(uint32(y) >> 2)
	if 19 < uint32(y) {
		goto a5
	}
	co = 1
	if 7 < uint32(y) {
		goto a6
	}
	cp = co
a7:
	aS = cp
u:
	if uint32(S) <= uint32(e+712) {
		goto a8
	}
	if cn == aS {
		S = S + -12
		goto a4
	}
a8:
	if uint32(z) < uint32(i) {
		goto a9
	}
	aT = i
ba:
	if uint32(i) < uint32(aT) {
		goto f
	}
	A = aT
a1:
	ct = i - A
	aU = (ct + 1) & 7
	if aU == 0 {
		aW = A
		goto bb
	}
	aV = A<<2 + e + 196
	cu = aU
bc:
	*(*int32)(unsafe.Add(a, uint32(aV))) = b
	cv = cu + -1
	if cv != 0 {
		aV = aV + 4
		cu = cv
		goto bc
	}
	aW = A + aU
bb:
	if uint32(ct) < 7 {
		goto f
	}
	g = e + aW<<2
	cw = i - aW + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(g+224))) = b
	*(*int32)(unsafe.Add(a, uint32(g+220))) = b
	*(*int32)(unsafe.Add(a, uint32(g+216))) = b
	*(*int32)(unsafe.Add(a, uint32(g+212))) = b
	*(*int32)(unsafe.Add(a, uint32(g+208))) = b
	*(*int32)(unsafe.Add(a, uint32(g+204))) = b
	*(*int32)(unsafe.Add(a, uint32(g+200))) = b
	*(*int32)(unsafe.Add(a, uint32(g+196))) = b
	cx = cw + -8
	if cx != 0 {
		g = g + 32
		cw = cx
		goto bd
	}
f:
	cy = e + 164
	dw = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = dw + 1
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if l2 != dx {
		j = b
		goto c
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if uint32(dy) < uint32(dz) {
		cz = base.B2i32(uint32(l2) < 32769)
		goto be
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cz = base.B2i32(3 < uint32(dA)) & base.B2i32(uint32(l2) < 32769)
be:
	if l3 == 0 {
		j = b
		goto c
	}
	if l1 != e {
		j = b
		goto c
	}
	if cz == 0 {
		j = b
		goto c
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dB)
	j = b
	goto c
aT:
	if uint32(v) <= 32771 {
		goto bf
	}
	aP = 73
	goto t
aU:
	b6 = (aO + b5) & 14
	goto aV
bf:
	if uint32(v) < 68 {
		goto bg
	}
	b7 = aO
bh:
	b8 = b7 + -1
	b9 = base.I32_clz(b8)
	aP = int32(uint32(b8)>>(uint(29-b9)%32))&3 - b9<<2 + 121
	goto t
bg:
	b7 = (aO + 3) & 60
	goto bh
aX:
	cg = cf
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(w+716))) = b
	goto a0
a2:
	if uint32(x) < 65 {
		goto bi
	}
	ck = i
bj:
	cl = ck + -1
	cm = base.I32_clz(cl)
	cn = int32(uint32(cl)>>(uint(29-cm)%32))&3 - cm<<2 + 121
	goto a3
bi:
	ck = (i + 3) & 60
	goto bj
a5:
	if uint32(y) <= 32771 {
		goto bk
	}
	aS = 73
	goto u
a6:
	cp = (z + co) & 14
	goto a7
bk:
	if uint32(y) < 68 {
		goto bl
	}
	cq = z
bm:
	cr = cq + -1
	cs = base.I32_clz(cr)
	aS = int32(uint32(cr)>>(uint(29-cs)%32))&3 - cs<<2 + 121
	goto u
bl:
	cq = (z + 3) & 60
	goto bm
a9:
	aT = z + 1
	goto ba
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aN, cY, b, H, aO, cZ, aP, al, aQ, c0, aR, c1, aS, c2, c3, c4 int32
	var c5, am, aT, l, aU, c6, c7, aV, c8, aW, aX, aY, I, aZ, S, d int32
	var c9, da, w, a0, T, a1, a2, db, dc, dd, de, an, a3, n, a4, U int32
	var df, a5, o, a6, dg, dh, a7, di, a8, a9, ba, J, bb, h, bc, bd int32
	var dj, dk, x, be, p, bf, bg, ao, dl, dm, dn, do, dp, dq, bh, ap int32
	var bi, bj, aq, dr, y, ds, dt, du, dv, dw, dx, dy, dz, dA, V, bk int32
	var bl, bm, bn, bo, z, ar, bp, W, dB, bq, q, br, dC, dD, bs, dE int32
	var bt, bu, bv, K, bw, r, bx, by, A, as, bz, B, bA, X, dF, bB int32
	var s, bC, dG, dH, bD, dI, bE, bF, bG, L, bH, j, bI, bJ, dJ, dK int32
	var C, bK, Y, bL, bM, dL, dM, dN, dO, e, bN, bO, at, dP, N, bP int32
	var bQ, bR, dQ, au, av, dR, dS, bS, Z, bT, bU, dT, bV, bW, bX, dU int32
	var dV, bY, dW, aw, aa, f, c, ax, ay, dX, t, az, dY, dZ, d0, bZ int32
	var b0, D, d1, b1, b2, d2, b3, d3, b4, b5, d4, b6, b7, b8, d5, O int32
	var b9, ca, cb, ab, ac, aA, d6, d7, ad, ae, d8, d9, cc, k, cd, ce int32
	var cf, cg, ch, aB, ci, ea, cj, eb, E, ec, aC, ed, ee, ef, ck, cl int32
	var eg, aD, aE, aF, eh, u, aG, ei, ej, ek, cm, cn, F, el, co, cp int32
	var em, cq, en, cr, cs, eo, ct, cu, cv, ep, P, cw, cx, cy, af, ag int32
	var ah, Q, eq, er, cz, cA, cB, cC, es, et, cD, eu, aH, ai, cE, cF int32
	var aj, cG, cH, aI, cI, cJ, cK, v, ev, aJ, cL, ew, ex, ey, aK, g int32
	var cM, cN, ak, ez, cO, cP, R, G, eA, cQ, cR, cS, aL, cT, cU, aM int32
	var cV, cW, i int32
	var cX, eB, eC, eD int64
	_, _, _, _, _, _, _, _ = c5, dv, dz, d4, eo, ew, ez, eA
	aN = 0
	cY = m.G0
	b = cY - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == aN {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aO != 0 {
		goto aa
	}
Z:
	cZ = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, cZ, 16841522)
	a = m.M
	i = aN
a:
	m.G0 = b + 16
	return i
aa:
	if l4 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aP < 1 {
		goto B
	}
	al = l4 + 16
	aQ = aP
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	aR = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if c1&16 == 0 {
		goto ac
	}
	aS = aQ + -1
	if aS != 0 {
		al = al + 4
		aQ = aS
		goto ab
	}
B:
	am = 0
	aT = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if aT == am {
		S = am
		goto h
	}
	l = aT
ad:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l+38))))
	if 2 < aU {
		goto ae
	}
	if aU == 1 {
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = c7 & -2
	c8 = *(*int32)(unsafe.Add(a, uint32(aV+120)))
	if uint32(aV+c8<<1+128) <= uint32(c6) {
		goto C
	}
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aW != 0 {
		l = aW
		goto ad
	}
	S = am
h:
	d = S
af:
	if l2 < 1 {
		goto D
	}
	if d == 0 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	w = da & -2
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
ag:
	T = *(*int32)(unsafe.Add(a, uint32(w+80)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto E
	}
	Fn2323(m, w)
	a = m.M
E:
	if T == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(T+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+87))))
	if dc&16 == 0 {
		goto i
	}
	dd = Fn3449(m, T, 19713636)
	a = m.M
	if dd < 1 {
		goto i
	}
	de = Fn3449(m, T, 19704604)
	a = m.M
	if 0 < de {
		goto D
	}
i:
	if l2 == 1 {
		e = d
		goto j
	}
	if l4 == 0 {
		goto ah
	}
	an = l2
	a3 = d
ai:
	n = a3
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a4 != 0 {
		J = a4
		goto k
	}
	U = 0
	df = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if a5 == U {
		h = U
		goto l
	}
	o = a5
aj:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < a6 {
		goto ak
	}
	if a6 == 1 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = dh & -2
	di = *(*int32)(unsafe.Add(a, uint32(a7+120)))
	if uint32(a7+di<<1+128) <= uint32(dg) {
		goto G
	}
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a8 != 0 {
		o = a8
		goto aj
	}
	h = U
l:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto H
	}
	Fn2323(m, n)
	a = m.M
H:
	if h == 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	x = dk & -2
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
al:
	p = *(*int32)(unsafe.Add(a, uint32(x+80)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto I
	}
	Fn2323(m, x)
	a = m.M
I:
	if p == 0 {
		goto b
	}
	ao = p + 4
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if dm&16 == 0 {
		goto J
	}
	dn = Fn3449(m, p, 19713636)
	a = m.M
	if dn < 1 {
		goto J
	}
	do = Fn3449(m, p, 19704604)
	a = m.M
	if 0 < do {
		n = h
		goto F
	}
J:
	dp = *(*int32)(unsafe.Add(a, uint32(ao)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+87))))
	if dq&16 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if bh < 1 {
		goto b
	}
	ap = l4 + 16
	bi = ao
	bj = bh
am:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	dr = m.G0
	y = dr - 32
	m.G0 = y
	ds = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+87))))
	if dt&16 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	dv = Fn4454(m, du, 16951421, y)
	a = m.M
	V = -1
K:
	m.G0 = y + 32
	bk = base.B2i32(V == 1)
	bl = base.B2i32(-1 < V)
	bm = bk | bl&bi
	if bk^bl == 0 {
		goto ao
	}
	bn = bj + -1
	if bn == 0 {
		goto b
	}
	ap = ap + 4
	bi = bm
	bj = bn
	goto am
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[35]))
	c5 = Fn4454(m, c4, 16987904, b)
	a = m.M
	i = c3
	goto a
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if aX != 0 {
		I = aX
		goto ap
	}
	aY = Fn4552(m, l)
	a = m.M
	if aY == 0 {
		goto aq
	}
	I = aY
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		S = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ + 1
	d = I
	goto af
aq:
	Fn4479(m)
	a = m.M
	S = 0
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ax = 19704192
	ay = b + 8
	dX = m.G0
	t = dX - 16
	m.G0 = t
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az == 19614240 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if dY&536870912 != 0 {
		goto m
	}
	dZ = Fn2866(m, az, 19614240)
	a = m.M
	if dZ != 0 {
		goto m
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	aA = -1
L:
	m.G0 = t + 16
	if aA < 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d6 != 0 {
		goto ar
	}
	d7 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[36])))
	if ae == d7 {
		goto as
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[36]))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37]))) = d9 + -1
	Fn2386(m, ae)
	a = m.M
	k = ae
at:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3836)))
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aB = k + -8
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = k + -4
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch | ea&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = cd
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = cd
	cj = ce + 3824
	eb = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eb + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg))) = aB
	E = k
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if E == 0 {
		goto f
	}
	ec = 19704192
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if ed&32 != 0 {
		goto av
	}
	if aC == 19614240 {
		goto aw
	}
	ee = Fn2866(m, aC, 19614240)
	a = m.M
	if ee == 0 {
		goto ax
	}
aw:
	ef = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, ef, 16789825)
	a = m.M
	aD = -1
M:
	if aD < 0 {
		goto n
	}
ar:
	aE = 19702160
	aF = b + 12
	eh = m.G0
	u = eh - 16
	m.G0 = u
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aG == 19614240 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if ei&536870912 != 0 {
		goto o
	}
	ej = Fn2866(m, aG, 19614240)
	a = m.M
	if ej != 0 {
		goto o
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ah = -1
N:
	m.G0 = u + 16
	if ah < 0 {
		goto n
	}
	if ah == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 19619644 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+87))))
	if er&16 != 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		goto p
	}
	Fn2323(m, Q)
	a = m.M
p:
	cB = 16979106
	cC = Fn9540(m, cB)
	a = m.M
	if -1 < cC {
		goto ay
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, et, 16876201)
	a = m.M
	aH = es
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	if aH != 0 {
		goto q
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF
	if cF != 0 {
		goto f
	}
	Fn2323(m, ai)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto r
	}
	Fn2323(m, aj)
	a = m.M
r:
	aI = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		i = aI
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		i = aI
		goto a
	}
	Fn2323(m, f)
	a = m.M
	i = aI
	goto a
d:
	dT = *(*int32)(unsafe.Add(a, uint32(aO+3840)))
	bV = 0
	bW = 16978027
	bX = Fn9540(m, bW)
	a = m.M
	if -1 < bX {
		goto aA
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, dV, 16876201)
	a = m.M
	aw = dU
aB:
	if aw == 0 {
		i = bV
		goto a
	}
	aa = bV
	f = aw
	c = dT
	goto e
j:
	bN = 12
	bO = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	at = *(*int32)(unsafe.Add(a, uint32(bO+bN)))
	dP = *(*int32)(unsafe.Add(a, uint32(bO)))
	N = *(*int32)(unsafe.Add(a, uint32(dP&-2+80)))
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
aC:
	bQ = e + 20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != -1 {
		av = bR
		goto O
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = Fn4557(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au
	if -1 < au {
		av = au
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	Z = -1
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		aa = Z
		f = N
		c = at
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		aa = Z
		f = N
		c = at
		goto e
	}
	Fn2323(m, e)
	a = m.M
	aa = Z
	f = N
	c = at
	goto e
ah:
	as = l2
	bz = d
aE:
	B = bz
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bA != 0 {
		L = bA
		goto s
	}
	X = 0
	dF = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if bB == X {
		j = X
		goto t
	}
	s = bB
aG:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(s+38))))
	if 2 < bC {
		goto aH
	}
	if bC == 1 {
		goto P
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s+28)))
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = dH & -2
	dI = *(*int32)(unsafe.Add(a, uint32(bD+120)))
	if uint32(bD+dI<<1+128) <= uint32(dG) {
		goto P
	}
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bE != 0 {
		s = bE
		goto aG
	}
	j = X
t:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto Q
	}
	Fn2323(m, B)
	a = m.M
Q:
	if j == 0 {
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	C = dK & -2
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bK + 1
aI:
	Y = *(*int32)(unsafe.Add(a, uint32(C+80)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto R
	}
	Fn2323(m, C)
	a = m.M
R:
	if Y == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+87))))
	if dM&16 == 0 {
		goto u
	}
	dN = Fn3449(m, Y, 19713636)
	a = m.M
	if dN < 1 {
		goto u
	}
	dO = Fn3449(m, Y, 19704604)
	a = m.M
	if 0 < dO {
		B = j
		goto aF
	}
u:
	if 2 < as {
		as = as + -1
		bz = j
		goto aE
	}
	e = j
	goto j
c:
	if A != 0 {
		e = A
		goto j
	}
	goto d
D:
	bo = l2 + -1
	if bo < 1 {
		A = d
		goto c
	}
	if d == 0 {
		A = d
		goto c
	}
	z = d
	ar = bo
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bp != 0 {
		K = bp
		goto v
	}
	W = 0
	dB = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	if bq == W {
		r = W
		goto w
	}
	q = bq
aK:
	br = int32(*(*int8)(unsafe.Add(a, uint32(q+38))))
	if 2 < br {
		goto aL
	}
	if br == 1 {
		goto S
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = dD & -2
	dE = *(*int32)(unsafe.Add(a, uint32(bs+120)))
	if uint32(bs+dE<<1+128) <= uint32(dC) {
		goto S
	}
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bt != 0 {
		q = bt
		goto aK
	}
	r = W
w:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto T
	}
	Fn2323(m, z)
	a = m.M
T:
	if ar < 2 {
		A = r
		goto c
	}
	if r != 0 {
		z = r
		ar = ar + -1
		goto aJ
	}
	A = r
	goto c
aM:
	if 2 < an {
		an = an + -1
		a3 = h
		goto ai
	}
	A = h
	goto c
k:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
aN:
	h = J
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if a9 != 0 {
		J = a9
		goto k
	}
	ba = Fn4552(m, o)
	a = m.M
	if ba == 0 {
		h = U
		goto l
	}
	J = ba
	goto k
b:
	goto aM
ao:
	if bm != 0 {
		n = h
		goto F
	}
	goto b
an:
	dw = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+87))))
	if dx&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(y)+16)) = aq
		dy = *(*int32)(unsafe.Add(a, _consts[35]))
		dz = Fn4454(m, dy, 16951421, y+16)
		a = m.M
		V = -1
		goto K
	}
	dA = Fn3435(m, p, aq, 0, 2147483647, -1)
	a = m.M
	V = dA
	goto K
v:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bw + 1
aO:
	r = K
	goto w
S:
	bu = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if bu != 0 {
		K = bu
		goto v
	}
	bv = Fn4552(m, q)
	a = m.M
	if bv == 0 {
		r = W
		goto w
	}
	K = bv
	goto v
s:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH + 1
aP:
	j = L
	goto t
P:
	bF = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if bF != 0 {
		L = bF
		goto s
	}
	bG = Fn4552(m, s)
	a = m.M
	if bG == 0 {
		j = X
		goto t
	}
	L = bG
	goto s
O:
	if 0 < av {
		bS = av
		goto aQ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dS = Fn4557(m, dR)
	a = m.M
	bS = dS
aQ:
	Z = bS
	goto aD
aA:
	bY = 0
	dW = Fn3308(m, bW, bX, 1, bY, bY)
	a = m.M
	aw = dW
	goto aB
q:
	cK = H + 8
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	cX = Fn5697(m)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	if cX != eB {
		goto aR
	}
	ev = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))) = ev + 1
aS:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = Fn3704(m, H, l1, l0, f, aa, ex, ey, 0, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = g + 5576
	eC = Fn5697(m)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if eC != eD {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if cN == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = cN + -1
g:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto U
	}
	Fn2323(m, f)
	a = m.M
U:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cT {
		goto V
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cU
	if cU != 0 {
		goto V
	}
	Fn2323(m, aL)
	a = m.M
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cV {
		i = aK
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW
	if cW != 0 {
		i = aK
		goto a
	}
	Fn2323(m, aM)
	a = m.M
	i = aK
	goto a
m:
	d0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if d0 != 19646544 {
		goto aU
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if bZ != -1 {
		b8 = bZ
		goto W
	}
aU:
	b0 = Fn2347(m, ax)
	a = m.M
	if b0 != -1 {
		b8 = b0
		goto W
	}
	D = Fn4477(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	b1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if d1 == b1 {
		goto aV
	}
	Fn4456(m, D)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	aA = -1
	goto L
W:
	d5 = Fn1934(m, c, ax, b8, t+12)
	a = m.M
	if d5 != -3 {
		goto aW
	}
	ab = 0
	ac = -1
y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ab
	aA = ac
	goto L
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b2 != 19614240 {
		goto aX
	}
	b4 = 17017318
	b5 = b1
aY:
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	d4 = Fn4454(m, b5, b4, t)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		goto x
	}
	Fn2323(m, D)
	a = m.M
	goto x
aX:
	d2 = Fn2866(m, b2, 19614240)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	b3 = 17017359
a0:
	d3 = *(*int32)(unsafe.Add(a, _consts[35]))
	b4 = b3
	b5 = d3
	goto aY
aZ:
	b3 = 17017318
	goto a0
aW:
	O = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if O == 0 {
		b9 = 0
		ab = b9
		ac = b9
		goto y
	}
	ca = 1
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		ab = O
		ac = ca
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
	ab = O
	ac = ca
	goto y
as:
	cc = Fn4588(m, 19611248)
	a = m.M
	if cc != 0 {
		k = cc
		goto at
	}
	Fn1928(m, 19614452)
	a = m.M
	E = 0
	goto au
av:
	ck = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = ck + 1
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cl + 1
a2:
	eg = Fn1946(m, c, ec, E)
	a = m.M
	aD = eg
	goto M
ax:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aD = -1
	goto M
o:
	ek = *(*int32)(unsafe.Add(a, _consts[43]))
	if ek != 19646544 {
		goto a3
	}
	cm = *(*int32)(unsafe.Add(a, _consts[44]))
	if cm != -1 {
		cv = cm
		goto X
	}
a3:
	cn = Fn2347(m, aE)
	a = m.M
	if cn != -1 {
		cv = cn
		goto X
	}
	F = Fn4477(m)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(F+4)))
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	if el == co {
		goto a4
	}
	Fn4456(m, F)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ah = -1
	goto N
X:
	ep = Fn1934(m, c, aE, cv, u+12)
	a = m.M
	if ep != -3 {
		goto a5
	}
	af = 0
	ag = -1
A:
	*(*int32)(unsafe.Add(a, uint32(aF))) = af
	ah = ag
	goto N
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cp != 19614240 {
		goto a6
	}
	cr = 17017318
	cs = co
a7:
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	eo = Fn4454(m, cs, cr, u)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto z
	}
	Fn2323(m, F)
	a = m.M
	goto z
a6:
	em = Fn2866(m, cp, 19614240)
	a = m.M
	if em != 0 {
		goto a8
	}
	cq = 17017359
a9:
	en = *(*int32)(unsafe.Add(a, _consts[35]))
	cr = cq
	cs = en
	goto a7
a8:
	cq = 17017318
	goto a9
a5:
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if P == 0 {
		cw = 0
		af = cw
		ag = cw
		goto A
	}
	cx = 1
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		af = P
		ag = cx
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cy + 1
	af = P
	ag = cx
	goto A
ay:
	cD = 0
	eu = Fn3308(m, cB, cC, 1, cD, cD)
	a = m.M
	aH = eu
	goto az
aR:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))))
	if aJ != 0 {
		goto ba
	}
	cL = 1
bb:
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))) = uint8(cL)
	if aJ == 0 {
		goto bc
	}
	ew = Fn5057(m, v+5576, -1, 1)
	a = m.M
bc:
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = cX
	goto aS
ba:
	cL = aJ
	goto bb
aT:
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	ez = base.B2i32(ak == 1)
	if ak == 1 {
		goto bd
	}
	cO = ak
be:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = uint8(cO)
	if ak == 1 {
		goto g
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	if cP&1 == 0 {
		goto Y
	}
	R = cP
bf:
	if R&2 == 0 {
		goto bg
	}
	Fn5157(m, cM, 1905, cM)
	a = m.M
	goto g
bd:
	cO = 0
	goto be
Y:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	goto Y
bg:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	eA = base.B2i32(G == R&255)
	if G == R&255 {
		goto bi
	}
	cQ = G
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = uint8(cQ)
	if G == R&255 {
		goto g
	}
	if G&1 != 0 {
		R = G
		goto bf
	}
	goto bh
bi:
	cQ = 0
	goto bj
}
func Fn3843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cu, b, p, aG, cv, cw, ag, aH, H, cx, y, ah, cy, cz, cA, cB int32
	var aI, aJ, z, cC, aK, cD, aL, ai, aM, aN, cE, q, aO, aP, cF, aj int32
	var I, ak, cG, aQ, aR, S, aS, aT, A, aU, aV, T, cH, cI, j, J int32
	var U, al, e, aW, cJ, aX, aY, aZ, a0, a1, a2, a3, am, a4, cK, a5 int32
	var cL, V, c, a6, an, ao, n, cM, ap, a7, cN, cO, a8, W, aq, a9 int32
	var ba, cP, ar, cQ, as, at, cR, r, cS, bb, cT, bc, cU, cV, au, cW int32
	var cX, cY, cZ, c0, bd, K, c1, be, X, c2, c3, av, c4, c5, c6, c7 int32
	var l, L, aw, c8, c9, da, db, ax, bf, dc, dd, de, bg, bh, bi, df int32
	var dg, dh, N, B, Y, bj, bk, bl, bm, O, h, Z, k, bn, bo, bp int32
	var bq, ay, br, di, bs, dj, d, az, bt, bu, aA, dk, i, dl, s, aB int32
	var dm, dn, do, bv, bw, aa, C, dp, bx, by, dq, bz, dr, bA, bB, ds int32
	var bC, bD, bE, dt, du, o, bF, dv, bG, dw, bH, dx, dy, bI, bJ, bK int32
	var ab, ac, dz, dA, bL, t, bM, bN, bO, bP, aC, bQ, dB, bR, dC, D int32
	var bS, bT, bU, dD, dE, bV, bW, dF, dG, bX, dH, dI, dJ, dK, dL, bY int32
	var bZ, b0, b1, aD, b2, dM, b3, dN, dO, ad, u, b4, aE, P, b5, dP int32
	var dQ, b6, b7, b8, b9, ca, cb, aF, cc, cd, E, F, dR, dS, ce, cf int32
	var cg, ch, dT, v, ci, cj, ck, cl, ae, cm, cn, w, x, Q, R, co int32
	var cp, af, f, g, cq, cr, cs, ct, G int32
	_, _, _, _, _, _, _, _ = cD, cY, c7, ds, dt, dy, dQ, dT
	cu = m.G0
	b = cu - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = p + 41388
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[46]))))
	if cv == 4 {
		goto N
	}
	cw = Fn5066(m, aG, 1589, aG)
	a = m.M
	if cw < 0 {
		goto n
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	aH = 4
	H = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	cx = m.G0
	y = cx - 16
	m.G0 = y
	ah = *(*int32)(unsafe.Add(a, uint32(ag+aH)))
	if ah == 19634640 {
		goto i
	}
	if ah == 19635216 {
		goto i
	}
	cy = Fn2866(m, ah, 19634640)
	a = m.M
	if cy != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	cA = Fn2866(m, cz, 19635216)
	a = m.M
	if cA != 0 {
		goto i
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	q = -1
e:
	m.G0 = y + 16
	switch q + 1 {
	case 0:
		G = q
		goto f
	default:
	case 2:
		goto O
	}
P:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	j = Fn2349(m, cH, cI)
	a = m.M
	if j == 0 {
		goto n
	}
	J = -1
	U = Fn581(m, j)
	a = m.M
	if U != J {
		goto Q
	}
	f = J
	g = 0
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto y
	}
	Fn2323(m, j)
	a = m.M
y:
	if g == 0 {
		G = f
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		G = f
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		G = f
		goto f
	}
	Fn2323(m, g)
	a = m.M
	G = f
f:
	m.G0 = b + 112
	return G
n:
	G = -1
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	aP = b + 80
	cF = m.G0
	aj = cF - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	I = Fn3324(m, 16983708, aP)
	a = m.M
	if I != 0 {
		goto R
	}
	T = -1
o:
	m.G0 = aj + 16
	if T < 0 {
		goto n
	}
	goto P
i:
	cB = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cB != 19646544 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if aI != -1 {
		aN = aI
		goto z
	}
S:
	aJ = Fn2347(m, H)
	a = m.M
	if aJ != -1 {
		aN = aJ
		goto z
	}
	z = Fn4477(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	if cC == aK {
		goto T
	}
	Fn4456(m, z)
	a = m.M
	q = -1
	goto e
z:
	cE = Fn2663(m, ag, H, aN, y+12)
	a = m.M
	q = cE
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(y))) = H
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	cD = Fn4454(m, aK, 17017394, y)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		q = -1
		goto e
	}
	ai = -1
	aM = aL + ai
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		q = ai
		goto e
	}
	Fn2323(m, z)
	a = m.M
	q = ai
	goto e
R:
	ak = 0
	cG = *(*int32)(unsafe.Add(a, _consts[50]))
	if aO != 0 {
		goto U
	}
	aQ = cG
V:
	aR = 0
	S = Fn3700(m, I, aQ, 1, aR, aR)
	a = m.M
	if S != 0 {
		goto W
	}
	A = -1
p:
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		T = A
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		T = A
		goto o
	}
	Fn2323(m, I)
	a = m.M
	T = A
	goto o
W:
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		A = ak
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	if aT != 0 {
		A = ak
		goto p
	}
	Fn2323(m, S)
	a = m.M
	A = ak
	goto p
U:
	aQ = aO
	goto V
Q:
	al = 0
	e = Fn2863(m, 19634640, al)
	a = m.M
	if e == al {
		V = al
		goto j
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(e+96))) = aW
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	if j == aW {
		goto A
	}
	cJ = Fn2673(m, e, j)
	a = m.M
	if cJ == 0 {
		goto A
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		V = aX
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		V = aX
		goto j
	}
	Fn2323(m, e)
	a = m.M
	c = 0
X:
	if c == 0 {
		f = J
		g = 0
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U < a6 {
		goto Y
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if a6 < 1 {
		as = an
		goto B
	}
	ao = 0
Z:
	n = Fn508(m, j, ao)
	a = m.M
	if n != 0 {
		goto aa
	}
	f = -1
	g = c
	goto a
j:
	c = V
	goto X
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	am = e + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = am
	a4 = e + -4
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | cK&3
	a5 = a0 + 3824
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = am
	V = e
	goto j
k:
	f = af
	g = c
	goto a
q:
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < co {
		af = Q
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	if cp != 0 {
		af = Q
		goto k
	}
	Fn2323(m, R)
	a = m.M
	af = Q
	goto k
c:
	if x == 0 {
		af = w
		goto k
	}
	Q = w
	R = x
	goto q
l:
	if v == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj != 0 {
		goto r
	}
	Fn2323(m, v)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto s
	}
	Fn2323(m, h)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto t
	}
	Fn2323(m, ae)
	a = m.M
t:
	w = bf
	x = l
	goto c
b:
	v = d
	goto l
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[35]))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	cf = Fn9547(m, ce, 46)
	a = m.M
	if cf != 0 {
		goto ab
	}
	cg = ce
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if U == 1 {
		goto ad
	}
	ch = 16835006
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	dT = Fn4454(m, dR, 16831990, b)
	a = m.M
	f = J
	g = c
	goto a
B:
	if l2 == 0 {
		l = an
		L = as
		goto u
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	cR = Fn1938(m, l2, b+108, b+104, b+100, at)
	a = m.M
	if cR == 0 {
		l = at
		L = as
		goto u
	}
	r = 0
af:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = Fn597(m, j, cS)
	a = m.M
	switch bb + 1 {
	case 0:
		w = bb
		x = r
		goto c
	default:
	case 2:
		goto ag
	}
	if r != 0 {
		K = r
		goto ah
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	bd = Fn2349(m, cZ, c0)
	a = m.M
	if bd == 0 {
		f = J
		g = c
		goto a
	}
	K = bd
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = Fn597(m, K, c1)
	a = m.M
	switch be + 1 {
	case 0:
		Q = be
		R = K
		goto q
	case 1:
		goto ai
	default:
		X = K
	}
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = Fn2355(m, l0, c2, c3)
	a = m.M
	if av < 0 {
		E = X
		F = av
		goto d
	}
	c4 = Fn1938(m, l2, b+108, b+104, b+100, 0)
	a = m.M
	if c4 == 0 {
		l = X
		L = av
		goto u
	}
	r = X
	goto af
ak:
	as = ap
	goto B
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(l1+16+ao<<2)))
	ap = Fn2355(m, l0, n, cM)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a7 == 19634640 {
		goto C
	}
	cN = Fn2866(m, a7, 19634640)
	a = m.M
	if cN != 0 {
		goto C
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	a8 = -1
al:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < a8 {
		goto am
	}
	if W <= 1073741823 {
		goto an
	}
	f = -1
	g = c
	goto a
C:
	cO = Fn2689(m, c, n)
	a = m.M
	a8 = cO
	goto al
am:
	if 1073741823 < W {
		goto D
	}
	ba = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto D
	}
	Fn2323(m, n)
	a = m.M
D:
	if 0 <= ap {
		goto ao
	}
	f = ap
	g = c
	goto a
an:
	aq = -1
	a9 = W + aq
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		f = aq
		g = c
		goto a
	}
	Fn2323(m, n)
	a = m.M
	f = aq
	g = c
	goto a
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = cP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar < cQ {
		ao = ar
		goto Z
	}
	goto ak
d:
	w = F
	x = E
	goto c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aw == 19634640 {
		goto m
	}
	if aw == 19635216 {
		goto m
	}
	c8 = Fn2866(m, aw, 19634640)
	a = m.M
	if c8 != 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	da = Fn2866(m, c9, 19635216)
	a = m.M
	if da != 0 {
		goto m
	}
	Fn4503(m, 16937459, 3042)
	a = m.M
	ax = -1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if ax < 1 {
		E = l
		F = L
		goto d
	}
	bf = -1
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dd = Fn2340(m, dc, 19704748, b+96)
	a = m.M
	if dd < 0 {
		w = bf
		x = l
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if de == 0 {
		E = l
		F = L
		goto d
	}
	if c != 0 {
		goto aq
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if bi == bg {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if df != 0 {
		O = bg
		goto g
	}
ar:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4466(m, bh, dh, 16896653)
	a = m.M
	h = dg
E:
	if h != 0 {
		goto as
	}
	v = 0
	goto l
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	c7 = Fn4454(m, c6, 16959827, b+48)
	a = m.M
	Q = -1
	R = K
	goto q
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bc == 19634640 {
		goto F
	}
	cU = Fn2866(m, bc, 19634640)
	a = m.M
	if cU != 0 {
		goto F
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	au = -1
at:
	switch au + 1 {
	case 0:
		w = au
		x = r
		goto c
	case 1:
	default:
		X = r
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	cY = Fn4454(m, cX, 16959788, b+64)
	a = m.M
	w = -1
	x = r
	goto c
F:
	cV = Fn2689(m, c, cT)
	a = m.M
	au = cV
	goto at
m:
	db = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = db
	goto ap
as:
	Z = 0
	k = Fn2863(m, 19634640, Z)
	a = m.M
	if k == Z {
		d = Z
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k+20))) = k + 32
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3836)))
	bp = bo + 4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ay = k + -8
	*(*int32)(unsafe.Add(a, uint32(bq))) = ay
	br = k + -4
	di = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq | di&3
	bs = bn + 3824
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dj + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp))) = ay
	d = k
au:
	if d == 0 {
		v = Z
		goto l
	}
	az = 0
	bt = ax
	bu = L
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = *(*int32)(unsafe.Add(a, uint32(dk+az)))
	dl = m.G0
	s = dl - 16
	m.G0 = s
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aB == 19614240 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if dm&536870912 != 0 {
		goto v
	}
	dn = Fn2866(m, aB, 19614240)
	a = m.M
	if dn != 0 {
		goto v
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	o = 0
h:
	m.G0 = s + 16
	if o != 0 {
		goto aw
	}
	bF = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bG == bF {
		bH = bF
		goto ax
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	bH = dw
ax:
	if bH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	dx = *(*int32)(unsafe.Add(a, _consts[35]))
	dy = Fn4454(m, dx, 16818495, b+16)
	a = m.M
	goto b
g:
	h = O
	goto E
aq:
	N = 0
	B = Fn1692(m, N)
	a = m.M
	if B == N {
		O = N
		goto g
	}
	Y = Fn1709(m, B, c)
	a = m.M
	if Y != 0 {
		goto ay
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		O = N
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		O = N
		goto g
	}
	Fn2323(m, B)
	a = m.M
	h = 0
	goto E
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm
	if bm != 0 {
		goto G
	}
	Fn2323(m, Y)
	a = m.M
G:
	O = B
	goto g
az:
	aE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aE < 1 {
		goto aA
	}
	P = Fn3844(m, d, j)
	a = m.M
	if P == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	if aE == 1 {
		goto aB
	}
	b5 = 16835006
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	dP = *(*int32)(unsafe.Add(a, _consts[35]))
	dQ = Fn4454(m, dP, 16946529, b+32)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto b
	}
	Fn2323(m, P)
	a = m.M
	v = d
	goto l
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bI == 19648964 {
		u = bu
		goto w
	}
	if bI != 19600108 {
		goto aD
	}
	bJ = 0
	bK = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	if ac == bK {
		goto aE
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54]))) = dA + -1
	Fn2386(m, ac)
	a = m.M
	t = ac
aF:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+3836)))
	bO = bN + 4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aC = t + -8
	*(*int32)(unsafe.Add(a, uint32(bP))) = aC
	bQ = t + -4
	dB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP | dB&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bJ
	bR = bM + 3824
	dC = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dC + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	D = t
aG:
	if D == 0 {
		goto b
	}
	bS = Fn2355(m, l0, i, D)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto H
	}
	Fn2323(m, D)
	a = m.M
H:
	if bS <= -1 {
		goto b
	}
	u = bS
w:
	b4 = bt + -1
	if b4 != 0 {
		az = az + 4
		bt = b4
		bu = u
		goto av
	}
	goto az
v:
	do = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if do != 19646544 {
		goto aH
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bv != -1 {
		bE = bv
		goto I
	}
aH:
	bw = Fn2347(m, i)
	a = m.M
	if bw != -1 {
		bE = bw
		goto I
	}
	aa = 0
	C = Fn4477(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	if dp == bx {
		goto aI
	}
	Fn4456(m, C)
	a = m.M
	o = aa
	goto h
I:
	dt = Fn1934(m, aA, i, bE, s+12)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = du
	goto h
aI:
	by = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if by != 19614240 {
		goto aJ
	}
	bA = 17017318
	bB = bx
aK:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	ds = Fn4454(m, bB, bA, s)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		o = aa
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		o = aa
		goto h
	}
	Fn2323(m, C)
	a = m.M
	o = aa
	goto h
aJ:
	dq = Fn2866(m, by, 19614240)
	a = m.M
	if dq != 0 {
		goto aL
	}
	bz = 17017359
aM:
	dr = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = bz
	bB = dr
	goto aK
aL:
	bz = 17017318
	goto aM
aD:
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	if o != dD {
		goto aN
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	bV = Fn2355(m, l0, i, dE)
	a = m.M
	if bV < 0 {
		goto b
	}
	u = bV
	goto w
aO:
	D = bK
	goto aG
aE:
	bL = Fn4588(m, 19608672)
	a = m.M
	if bL == 0 {
		goto aO
	}
	t = bL
	goto aF
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bW == 19634640 {
		goto aP
	}
	dF = Fn2866(m, bW, 19634640)
	a = m.M
	if dF == 0 {
		goto aQ
	}
aP:
	dG = Fn2691(m, d, i)
	a = m.M
	ad = dG
J:
	if ad < 0 {
		goto b
	}
	u = ad
	goto w
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bX == 19635216 {
		goto aR
	}
	dH = Fn2866(m, bX, 19635216)
	a = m.M
	if dH == 0 {
		goto K
	}
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI != 1 {
		goto K
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dJ != 19635216 {
		goto x
	}
	dK = Fn4594(m, d)
	a = m.M
	if dK != 0 {
		goto x
	}
	dL = Fn4594(m, i)
	a = m.M
	if dL == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+3836)))
	b0 = bZ + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aD = d + -8
	*(*int32)(unsafe.Add(a, uint32(b1))) = aD
	b2 = d + -4
	dM = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 | dM&3
	b3 = bY + 3824
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dN + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
x:
	dO = Fn2691(m, d, i)
	a = m.M
	ad = dO
	goto J
K:
	Fn4503(m, 16937459, 3121)
	a = m.M
	ad = -1
	goto J
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto L
	}
	Fn2323(m, d)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto M
	}
	Fn2323(m, h)
	a = m.M
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		E = l
		F = u
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cd
	if cd != 0 {
		E = l
		F = u
		goto d
	}
	Fn2323(m, aF)
	a = m.M
	E = l
	F = u
	goto d
aB:
	b5 = 17038680
	goto aC
ab:
	cg = cf + 1
	goto ac
ad:
	ch = 17038680
	goto ae
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, cW, c, cX, cY, y, cZ, c0, aa, aD, K, aE, aF, z, aG, aH int32
	var c1, c2, A, f, n, j, aI, aJ, aK, aL, ab, aM, c3, aN, c4, l int32
	var c5, c6, L, N, c7, c8, aO, aP, ac, B, aQ, aR, aS, aT, aU, ad int32
	var aV, c9, aW, da, C, aX, aY, aZ, db, dc, dd, de, df, dg, O, P int32
	var dh, di, a0, a1, ae, D, a2, a3, a4, a5, a6, af, a7, dj, a8, dk int32
	var o, ag, d, b, dl, ah, a9, ba, dm, dn, bb, do, bc, dp, ai, bd int32
	var Q, be, bf, E, bg, bh, bi, dq, bj, aj, bk, R, bl, dr, i, bm int32
	var ds, p, ak, dt, du, dv, dw, bn, bo, q, dx, bp, dy, bq, al, br int32
	var bs, dz, r, bt, dA, dB, bu, dC, dD, dE, dF, dG, bv, bw, bx, by int32
	var am, bz, dH, bA, dI, dJ, an, bB, dK, dL, bC, dM, bD, dN, ao, bE int32
	var S, bF, bG, F, bH, bI, dO, bJ, bK, bL, bM, T, bN, dP, bO, bP int32
	var dQ, bQ, bR, s, bS, bT, bU, dR, dS, dT, dU, bV, ap, aq, bW, k int32
	var dV, t, ar, dW, dX, dY, dZ, bX, bY, u, d0, bZ, d1, b0, as, b1 int32
	var b2, d2, v, b3, d3, d4, b4, d5, d6, d7, d8, d9, b5, b6, b7, b8 int32
	var at, b9, ea, ca, eb, ec, au, cb, ed, ee, cc, ef, cd, ce, eg, av int32
	var cf, U, cg, ch, G, ci, cj, eh, ck, cl, cm, V, cn, aw, ax, co int32
	var ei, ej, cp, cq, cr, ay, az, H, w, cs, ct, cu, ek, el, cv, em int32
	var cw, en, cx, eo, aA, cy, W, cz, cA, I, cB, cC, cD, cE, ep, cF int32
	var eq, er, aB, cG, X, cH, cI, J, cJ, cK, g, e, x, cL, cM, cN int32
	var es, et, eu, ev, cO, cP, cQ, ew, ex, ey, ez, cR, cS, cT, cU, cV int32
	var eA, eB, aC, Y, eC, eD, h int32
	_, _, _, _, _, _, _, _, _, _, _, _ = dc, dy, dO, dQ, dS, d1, eh, ej, el, et, ex, eB
	Z = 0
	cW = m.G0
	c = cW - 80
	m.G0 = c
	cX = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+84)))
	if cY < Z {
		goto T
	}
	y = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[35]))
	c0 = m.G0
	aa = c0 - 16
	m.G0 = aa
	aD = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = y
	if K == y {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	if aF != 0 {
		goto h
	}
	Fn2323(m, K)
	a = m.M
h:
	z = Fn3324(m, 16807072, y)
	a = m.M
	if z == 0 {
		goto i
	}
	Fn4458(m, l0, cZ, z)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto i
	}
	Fn2323(m, z)
	a = m.M
i:
	m.G0 = aa + 16
	h = y
a:
	m.G0 = c + 80
	return h
T:
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = Fn614(m, c1, l1, l2)
	a = m.M
	if c2 < 1 {
		h = Z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	f = A + l3
	if f == 0 {
		h = 19731580
		goto a
	}
	if l3 < 1 {
		goto A
	}
	if f < 2 {
		goto A
	}
	n = 0
	j = Fn2863(m, 19634640, n)
	a = m.M
	if j == n {
		l = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(j+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j+20))) = j + 32
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	ab = j + -8
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab
	aM = j + -4
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | c3&3
	aN = aI + 3824
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = ab
	l = j
U:
	if l == 0 {
		h = n
		goto a
	}
	if f != 0 {
		goto V
	}
	C = 19731580
j:
	if C == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	d = C
	b = l
X:
	dl = Fn2340(m, l2, 19701936, c+72)
	a = m.M
	if dl < 0 {
		g = d
		e = b
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ah == 0 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if a9 == 19637168 {
		bj = ah
		goto B
	}
	ba = 12
	dm = *(*int32)(unsafe.Add(a, uint32(a9+ba)))
	dn = *(*int32)(unsafe.Add(a, uint32(l2+ba)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dm
	bb = 0
	do = *(*int32)(unsafe.Add(a, _consts[35]))
	bc = c + 64
	dp = m.G0
	ai = dp - 16
	m.G0 = ai
	bd = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bb
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bc
	if Q == bb {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf
	if bf != 0 {
		goto k
	}
	Fn2323(m, Q)
	a = m.M
k:
	E = Fn3324(m, 17008145, bc)
	a = m.M
	if E == 0 {
		goto l
	}
	Fn4458(m, l0, do, E)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto l
	}
	Fn2323(m, E)
	a = m.M
l:
	m.G0 = ai + 16
	g = d
	e = b
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if x == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cM
	if cM != 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, _consts[57]))
	if cN == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, _consts[58]))
	et = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, x, 1, es)
	a = m.M
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+24)))
	m.T0[ev].(func(*base.Module, int32))(m, x)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[57]))
	if cQ == 0 {
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, _consts[58]))
	ex = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, ew)
	a = m.M
aa:
	ey = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+24)))
	m.T0[ez].(func(*base.Module, int32))(m, e)
	a = m.M
n:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		h = cR
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		h = cR
		goto a
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[57]))
	if cV == cU {
		goto ab
	}
	eA = *(*int32)(unsafe.Add(a, _consts[58]))
	eB = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, eA)
	a = m.M
ab:
	aC = cU
	Y = g
C:
	eC = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+24)))
	m.T0[eD].(func(*base.Module, int32))(m, Y)
	a = m.M
	h = aC
	goto a
D:
	ep = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	cF = 0
	eq = *(*int32)(unsafe.Add(a, _consts[35]))
	er = m.G0
	aB = er - 16
	m.G0 = aB
	cG = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = c
	if X == cF {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto o
	}
	Fn2323(m, X)
	a = m.M
o:
	J = Fn3324(m, 17010535, c)
	a = m.M
	if J == 0 {
		goto p
	}
	Fn4458(m, l0, eq, J)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cK
	if cK != 0 {
		goto p
	}
	Fn2323(m, J)
	a = m.M
p:
	m.G0 = aB + 16
	g = d
	e = b
	goto b
E:
	em = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = em
	cw = 0
	en = *(*int32)(unsafe.Add(a, _consts[35]))
	cx = c + 32
	eo = m.G0
	aA = eo - 16
	m.G0 = aA
	cy = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cw
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cx
	if W == cw {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto q
	}
	Fn2323(m, W)
	a = m.M
q:
	I = Fn3324(m, 17008096, cx)
	a = m.M
	if I == 0 {
		goto r
	}
	Fn4458(m, l0, en, I)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto r
	}
	Fn2323(m, I)
	a = m.M
r:
	m.G0 = aA + 16
	g = d
	e = b
	goto b
F:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		h = H
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		h = H
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[57]))
	if cu == 0 {
		aC = H
		Y = w
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, _consts[58]))
	el = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, w, 1, ek)
	a = m.M
	aC = H
	Y = w
	goto C
G:
	if az == 0 {
		h = ay
		goto a
	}
	H = ay
	w = az
	goto F
H:
	cn = 16
	aw = V + l3<<2 + cn
	ax = l4 + cn
	co = A
ac:
	ei = *(*int32)(unsafe.Add(a, uint32(ax)))
	ej = Fn2340(m, l1, ei, c+76)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cp != 0 {
		goto ad
	}
	g = V
	e = 0
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, _consts[57]))
	if bU == 0 {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, _consts[58]))
	dS = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, s, 1, dR)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	m.T0[dU].(func(*base.Module, int32))(m, s)
	a = m.M
s:
	if A <= 0 {
		ay = d
		az = b
		goto G
	}
	if b == 0 {
		V = d
		goto H
	}
	bV = 16
	ap = d + l3<<2 + bV
	aq = l4 + bV
	bW = A
af:
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	dV = m.G0
	t = dV - 16
	m.G0 = t
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ar == 19634640 {
		goto f
	}
	if ar == 19635216 {
		goto f
	}
	dW = Fn2866(m, ar, 19634640)
	a = m.M
	if dW != 0 {
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dY = Fn2866(m, dX, 19635216)
	a = m.M
	if dY != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	v = -1
c:
	m.G0 = t + 16
	if v != 0 {
		goto ag
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b3 == 19634640 {
		goto ah
	}
	d3 = Fn2866(m, b3, 19634640)
	a = m.M
	if d3 == 0 {
		goto ai
	}
ah:
	d4 = Fn2691(m, b, k)
	a = m.M
	au = d4
I:
	if au == 0 {
		goto aj
	}
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if cb == 0 {
		goto ak
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if ed != 0 {
		g = d
		e = b
		goto b
	}
ak:
	ee = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	cc = 0
	ef = *(*int32)(unsafe.Add(a, _consts[35]))
	cd = 16
	ce = c + cd
	eg = m.G0
	av = eg - cd
	m.G0 = av
	cf = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cc
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ce
	if U == cc {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto t
	}
	Fn2323(m, U)
	a = m.M
t:
	G = Fn3324(m, 16961303, ce)
	a = m.M
	if G == 0 {
		goto u
	}
	Fn4458(m, l0, ef, G)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto u
	}
	Fn2323(m, G)
	a = m.M
u:
	m.G0 = av + 16
	g = d
	e = b
	goto b
al:
	T = 16
	bN = l3
am:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(dP+T)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if bP != 19646544 {
		cv = bP
		goto E
	}
	dQ = Fn2340(m, l1, bO, c+76)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bQ != 0 {
		goto an
	}
	g = d
	e = 0
	goto b
ao:
	bL = 1
	if bL < l3 {
		cD = bL
		cE = 17038680
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l1
	goto e
aq:
	if A <= 0 {
		h = o
		goto a
	}
	V = o
	goto H
A:
	if f != 0 {
		goto ar
	}
	o = 19731580
v:
	if o == 0 {
		h = Z
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ag
	if l3 == ag {
		goto aq
	}
	d = o
	b = ag
	goto X
W:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		h = n
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		h = n
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[57]))
	if aZ == 0 {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, _consts[58]))
	dc = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, db)
	a = m.M
as:
	dd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+24)))
	m.T0[de].(func(*base.Module, int32))(m, l)
	a = m.M
	h = n
	goto a
V:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		C = 0
		goto j
	}
	if 20 < uint32(f) {
		goto at
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
	L = c6 + f<<3
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	if N == c5 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60]))) = c8 + -1
	Fn2386(m, N)
	a = m.M
	ac = N
au:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = -1
	B = ac
av:
	aQ = f << 2
	if aQ == 0 {
		goto aw
	}
	base.MemoryFill(m, B+16, int32(0), aQ)
aw:
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+3836)))
	aT = aS + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ad = B + -8
	*(*int32)(unsafe.Add(a, uint32(aU))) = ad
	aV = B + -4
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU | c9&3
	aW = aR + 3824
	da = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = da + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT))) = ad
	C = B
	goto j
K:
	C = 0
	goto j
ax:
	aP = Fn4493(m)
	a = m.M
	if aP != 0 {
		B = aP
		goto av
	}
	goto K
J:
	aO = Fn4590(m, 19637168, f)
	a = m.M
	if aO != 0 {
		ac = aO
		goto au
	}
	goto K
at:
	if 536870907 < uint32(f) {
		goto ax
	}
	goto J
ar:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		o = 0
		goto v
	}
	if 20 < uint32(f) {
		goto ay
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[9]))
	O = dg + f<<3
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	if P == df {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59]))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60]))) = di + -1
	Fn2386(m, P)
	a = m.M
	ae = P
az:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = -1
	D = ae
aA:
	a2 = f << 2
	if a2 == 0 {
		goto aB
	}
	base.MemoryFill(m, D+16, int32(0), a2)
aB:
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	af = D + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = af
	a7 = D + -4
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | dj&3
	a8 = a3 + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = af
	o = D
	goto v
M:
	o = 0
	goto v
aC:
	a1 = Fn4493(m)
	a = m.M
	if a1 != 0 {
		D = a1
		goto aA
	}
	goto M
L:
	a0 = Fn4590(m, 19637168, f)
	a = m.M
	if a0 != 0 {
		ae = a0
		goto az
	}
	goto M
ay:
	if 536870907 < uint32(f) {
		goto aC
	}
	goto L
B:
	aj = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if l3 <= aj {
		goto aD
	}
	if aj == 1 {
		goto aE
	}
	bk = 16835006
aF:
	cD = aj
	cE = bk
	goto D
Y:
	bi = 19731580
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bi
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l2+86))))
	if dq&64 != 0 {
		goto ao
	}
	bj = bi
	goto B
aD:
	if l3 < 1 {
		goto e
	}
	if b == 0 {
		goto al
	}
	R = 16
	bl = l3
aG:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	i = *(*int32)(unsafe.Add(a, uint32(dr+R)))
	bm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bm != 19646544 {
		cv = bm
		goto E
	}
	ds = m.G0
	p = ds - 16
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ak == 19634640 {
		goto g
	}
	if ak == 19635216 {
		goto g
	}
	dt = Fn2866(m, ak, 19634640)
	a = m.M
	if dt != 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dv = Fn2866(m, du, 19635216)
	a = m.M
	if dv != 0 {
		goto g
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	r = -1
d:
	m.G0 = p + 16
	if r != 0 {
		goto aH
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bt == 19634640 {
		goto aI
	}
	dA = Fn2866(m, bt, 19634640)
	a = m.M
	if dA == 0 {
		goto aJ
	}
aI:
	dB = Fn2691(m, b, i)
	a = m.M
	an = dB
N:
	if an == 0 {
		goto aK
	}
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bB == 0 {
		goto aL
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if dK != 0 {
		g = d
		e = b
		goto b
	}
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	bC = 0
	dM = *(*int32)(unsafe.Add(a, _consts[35]))
	bD = c + 48
	dN = m.G0
	ao = dN - 16
	m.G0 = ao
	bE = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bC
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bD
	if S == bC {
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto w
	}
	Fn2323(m, S)
	a = m.M
w:
	F = Fn3324(m, 16961303, bD)
	a = m.M
	if F == 0 {
		goto x
	}
	Fn4458(m, l0, dM, F)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto x
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto x
	}
	Fn2323(m, F)
	a = m.M
x:
	m.G0 = ao + 16
	g = d
	e = b
	goto b
aE:
	bk = 17038680
	goto aF
aK:
	dO = Fn2340(m, l1, i, c+76)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bJ == 0 {
		g = d
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+R))) = bJ
	bK = bl + -1
	if bK != 0 {
		R = R + 4
		bl = bK
		goto aG
	}
	goto e
g:
	dw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if dw != 19646544 {
		goto aM
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bn != -1 {
		bs = bn
		goto O
	}
aM:
	bo = Fn2347(m, i)
	a = m.M
	if bo != -1 {
		bs = bo
		goto O
	}
	q = Fn4477(m)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bp = *(*int32)(unsafe.Add(a, _consts[35]))
	if dx == bp {
		goto aN
	}
	Fn4456(m, q)
	a = m.M
	r = -1
	goto d
O:
	dz = Fn2663(m, b, i, bs, p+12)
	a = m.M
	r = dz
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	dy = Fn4454(m, bp, 17017394, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		r = -1
		goto d
	}
	al = -1
	br = bq + al
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		r = al
		goto d
	}
	Fn2323(m, q)
	a = m.M
	r = al
	goto d
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bu == 19635216 {
		goto aO
	}
	dC = Fn2866(m, bu, 19635216)
	a = m.M
	if dC == 0 {
		goto P
	}
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	if dD != 1 {
		goto P
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dE != 19635216 {
		goto y
	}
	dF = Fn4594(m, b)
	a = m.M
	if dF != 0 {
		goto y
	}
	dG = Fn4594(m, i)
	a = m.M
	if dG == 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+3836)))
	bx = bw + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	am = b + -8
	*(*int32)(unsafe.Add(a, uint32(by))) = am
	bz = b + -4
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | dH&3
	bA = bv + 3824
	dI = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dI + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bw
	*(*int32)(unsafe.Add(a, uint32(bx))) = am
y:
	dJ = Fn2691(m, b, i)
	a = m.M
	an = dJ
	goto N
P:
	Fn4503(m, 16937459, 3121)
	a = m.M
	an = -1
	goto N
an:
	*(*int32)(unsafe.Add(a, uint32(d+T))) = bQ
	bR = bN + -1
	if bR != 0 {
		T = T + 4
		bN = bR
		goto am
	}
	goto e
aP:
	H = d
	w = b
	goto F
aj:
	eh = Fn2340(m, l1, k, c+76)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ck == 0 {
		g = d
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	cl = 4
	cm = bW + -1
	if cm != 0 {
		ap = ap + cl
		aq = aq + cl
		bW = cm
		goto af
	}
	goto aP
f:
	dZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if dZ != 19646544 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bX != -1 {
		b2 = bX
		goto Q
	}
aQ:
	bY = Fn2347(m, k)
	a = m.M
	if bY != -1 {
		b2 = bY
		goto Q
	}
	u = Fn4477(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bZ = *(*int32)(unsafe.Add(a, _consts[35]))
	if d0 == bZ {
		goto aR
	}
	Fn4456(m, u)
	a = m.M
	v = -1
	goto c
Q:
	d2 = Fn2663(m, b, k, b2, t+12)
	a = m.M
	v = d2
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	d1 = Fn4454(m, bZ, 17017394, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		v = -1
		goto c
	}
	as = -1
	b1 = b0 + as
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		v = as
		goto c
	}
	Fn2323(m, u)
	a = m.M
	v = as
	goto c
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b4 == 19635216 {
		goto aS
	}
	d5 = Fn2866(m, b4, 19635216)
	a = m.M
	if d5 == 0 {
		goto R
	}
aS:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d6 != 1 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if d7 != 19635216 {
		goto z
	}
	d8 = Fn4594(m, b)
	a = m.M
	if d8 != 0 {
		goto z
	}
	d9 = Fn4594(m, k)
	a = m.M
	if d9 == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+3836)))
	b7 = b6 + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	at = b + -8
	*(*int32)(unsafe.Add(a, uint32(b8))) = at
	b9 = b + -4
	ea = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 | ea&3
	ca = b5 + 3824
	eb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = eb + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
z:
	ec = Fn2691(m, b, k)
	a = m.M
	au = ec
	goto I
R:
	Fn4503(m, 16937459, 3121)
	a = m.M
	au = -1
	goto I
S:
	ay = V
	az = 0
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cp
	cq = 4
	cr = co + -1
	if cr != 0 {
		aw = aw + cq
		ax = ax + cq
		co = cr
		goto ac
	}
	goto S
	goto S
}
func Fn4131(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, af, b, ag, ah, I, J, z, cd, l, h, ce, cf, cg, ch, ci int32
	var cj, ai, p, aj, ak, K, A, L, al, am, N, O, an, ao, ap, P int32
	var aq, ar, q, c, ck, cl, as, at, B, au, av, aw, f, n, Q, ax int32
	var u, ay, az, aA, aB, r, aC, aD, cm, aE, aF, cn, aG, co, aH, cp int32
	var aI, R, aJ, aK, aL, aM, S, aN, aO, cq, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, s, aX, aY, cr, aZ, a0, cs, a1, ct, a2, cu, a3, T, a4 int32
	var a5, a6, a7, U, a8, a9, cv, ba, bb, bc, bd, be, bf, C, bg, bh int32
	var bi, bj, bk, bl, bm, bn, V, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, D, bz, bA, bB, bC, bD, bE, bF, bG, W, bH, bI, bJ, bK int32
	var bL, bM, bN, e, bO, cw, cx, cy, k, cz, bP, bQ, cA, cB, i, X int32
	var Y, bR, bS, bT, bU, cC, bV, E, cD, d, Z, aa, ab, o, v, ac int32
	var bW, cE, bX, cF, bY, cG, bZ, cH, b0, cI, b1, cJ, b2, j, cK, cL int32
	var cM, cN, cO, cP, w, cQ, cR, cS, cT, cU, cV, cW, cX, b3, cY, t int32
	var cZ, c0, c1, c2, c3, c4, c5, F, x, c6, c7, b4, b5, c8, b6, c9 int32
	var da, b7, b8, db, ad, b9, ca, dc, cb, ae, dd, g, G, de, df, dg int32
	var H, y int32
	_, _, _, _, _ = cf, cj, cM, c0, c6
	cc = m.G0
	af = 32
	b = cc - af
	m.G0 = b
	ag = b + 28
	ah = b + 24
	I = b + 20
	J = b + 16
	z = b + 12
	cd = m.G0
	l = cd - af
	m.G0 = l
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if h != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16799253
	ce = *(*int32)(unsafe.Add(a, _consts[35]))
	cf = Fn4454(m, ce, 16793923, l)
	a = m.M
	q = -1
b:
	m.G0 = l + 32
	if q < 0 {
		y = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 214748364 < ck {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = cl
n:
	if f <= c {
		e = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ax = Q & 32
	if Q&64 != 0 {
		goto o
	}
	u = 28
p:
	switch int32(uint32(Q)>>2)&7 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if ax == 0 {
		goto s
	}
	if f == c+1 {
		bq = c
		br = 0
		goto t
	}
	bd = f - c
	be = c
	bf = 0
	C = n + (u + c<<2)
	bg = bd & -2
u:
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(C+bh)))
	if 255 < uint32(bi) {
		goto v
	}
	bj = bh
w:
	if 65535 < uint32(bi) {
		goto x
	}
	bk = bj
y:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 255 < uint32(bl) {
		goto z
	}
	bm = 4
A:
	if 65535 < uint32(bl) {
		goto B
	}
	bn = bm
C:
	V = bk + (bn + bf)
	bo = be + 2
	bp = bg + -2
	if bp != 0 {
		be = bo
		bf = V
		C = C + 8
		bg = bp
		goto u
	}
	if bd&1 == 0 {
		e = V
		goto a
	}
	bq = bo
	br = V
t:
	bs = *(*int32)(unsafe.Add(a, uint32(n+u+bq<<2)))
	if 255 < uint32(bs) {
		goto D
	}
	bt = 4
E:
	if 65535 < uint32(bs) {
		goto F
	}
	bu = bt
G:
	e = bu + br
a:
	if e != 0 {
		goto H
	}
	i = 19697544
d:
	if i != 0 {
		goto I
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		y = X
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		y = X
		goto c
	}
	Fn2323(m, Y)
	a = m.M
	y = X
c:
	m.G0 = b + 32
	return y
l:
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+84)))
	if ch&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16878777
		ci = *(*int32)(unsafe.Add(a, _consts[35]))
		cj = Fn4454(m, ci, 16834694, l+16)
		a = m.M
		q = -1
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
J:
	p = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ah == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
K:
	if I|z == 0 {
		L = -1
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ak = 0
	if ak < aj {
		goto L
	}
	K = ak
M:
	if K < p {
		goto N
	}
	A = p - base.B2i32(p != 0)
O:
	if I == 0 {
		L = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = A
	L = A
f:
	if J|z == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	am = 1
	if am < al {
		goto P
	}
	N = am
Q:
	if N < p {
		goto R
	}
	O = p
S:
	if J == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O
T:
	if z == 0 {
		goto g
	}
	an = O - L
	ao = 0
	if ao < an {
		goto U
	}
	ap = ao
V:
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
g:
	if ag == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	q = 0
	goto b
L:
	K = aj
	goto M
N:
	A = K
	goto O
P:
	N = al
	goto Q
R:
	O = N
	goto S
U:
	ap = an
	goto V
W:
	P = 0
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		q = P
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		q = P
		goto b
	}
	Fn2323(m, h)
	a = m.M
	q = P
	goto b
m:
	as = c + 214748364
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as < at {
		goto X
	}
	B = at
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	au = B - c
	av = 0
	if av < au {
		goto Z
	}
	aw = av
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	f = B
	goto n
X:
	B = as
	goto Y
Z:
	aw = au
	goto aa
o:
	u = 20
	goto p
r:
	if ax == 0 {
		goto ab
	}
	ay = f - c
	az = ay & 3
	if 4294967292 < uint32(c-f) {
		aL = c
		aM = 0
		goto ac
	}
	aA = c
	aB = 0
	r = n + (u + c<<1)
	aC = ay & -4
ad:
	aD = 6
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(r+aD))))
	if 255 < uint32(cm) {
		goto ae
	}
	aE = 4
af:
	aF = 4
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(r+aF))))
	if 255 < uint32(cn) {
		goto ag
	}
	aG = aF
ah:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if 255 < uint32(co) {
		goto ai
	}
	aH = 4
aj:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 255 < uint32(cp) {
		goto ak
	}
	aI = 4
al:
	R = aE + (aG + (aH + (aI + aB)))
	aJ = aA + 4
	aK = aC + -4
	if aK != 0 {
		aA = aJ
		aB = R
		r = r + 8
		aC = aK
		goto ad
	}
	if az == 0 {
		e = R
		goto a
	}
	aL = aJ
	aM = R
ac:
	S = n + (u + aL<<1)
	aN = aM
	aO = az
am:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if 255 < uint32(cq) {
		goto an
	}
	aP = 4
ao:
	aQ = aP + aN
	aR = aO + -1
	if aR != 0 {
		S = S + 2
		aN = aQ
		aO = aR
		goto am
	}
	e = aQ
	goto a
q:
	e = (f - c) << 2
	goto a
ab:
	aS = f - c
	aT = aS & 3
	aU = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if 4294967292 < uint32(c-f) {
		a6 = c
		a7 = 0
		goto ap
	}
	aV = c
	aW = 0
	s = aU + c<<1
	aX = aS & -4
aq:
	aY = 6
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(s+aY))))
	if 255 < uint32(cr) {
		goto ar
	}
	aZ = 4
as:
	a0 = 4
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(s+a0))))
	if 255 < uint32(cs) {
		goto at
	}
	a1 = a0
au:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if 255 < uint32(ct) {
		goto av
	}
	a2 = 4
aw:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 255 < uint32(cu) {
		goto ax
	}
	a3 = 4
ay:
	T = aZ + (a1 + (a2 + (a3 + aW)))
	a4 = aV + 4
	a5 = aX + -4
	if a5 != 0 {
		aV = a4
		aW = T
		s = s + 8
		aX = a5
		goto aq
	}
	if aT == 0 {
		e = T
		goto a
	}
	a6 = a4
	a7 = T
ap:
	U = aU + a6<<1
	a8 = a7
	a9 = aT
az:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if 255 < uint32(cv) {
		goto aA
	}
	ba = 4
aB:
	bb = ba + a8
	bc = a9 + -1
	if bc != 0 {
		U = U + 2
		a8 = bb
		a9 = bc
		goto az
	}
	e = bb
	goto a
ae:
	aE = aD
	goto af
ag:
	aG = 6
	goto ah
ai:
	aH = 6
	goto aj
ak:
	aI = 6
	goto al
an:
	aP = 6
	goto ao
ar:
	aZ = aY
	goto as
at:
	a1 = 6
	goto au
av:
	a2 = 6
	goto aw
ax:
	a3 = 6
	goto ay
aA:
	ba = 6
	goto aB
s:
	bv = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if f == c+1 {
		bJ = c
		bK = 0
		goto aC
	}
	bw = f - c
	bx = c
	by = 0
	D = bv + c<<2
	bz = bw & -2
aD:
	bA = 4
	bB = *(*int32)(unsafe.Add(a, uint32(D+bA)))
	if 255 < uint32(bB) {
		goto aE
	}
	bC = bA
aF:
	if 65535 < uint32(bB) {
		goto aG
	}
	bD = bC
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 255 < uint32(bE) {
		goto aI
	}
	bF = 4
aJ:
	if 65535 < uint32(bE) {
		goto aK
	}
	bG = bF
aL:
	W = bD + (bG + by)
	bH = bx + 2
	bI = bz + -2
	if bI != 0 {
		bx = bH
		by = W
		D = D + 8
		bz = bI
		goto aD
	}
	if bw&1 == 0 {
		e = W
		goto a
	}
	bJ = bH
	bK = W
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(bv+bJ<<2)))
	if 255 < uint32(bL) {
		goto aM
	}
	bM = 4
aN:
	if 65535 < uint32(bL) {
		goto aO
	}
	bN = bM
aP:
	e = bN + bK
	goto a
v:
	bj = 6
	goto w
x:
	bk = 10
	goto y
z:
	bm = 6
	goto A
B:
	bn = 10
	goto C
D:
	bt = 6
	goto E
F:
	bu = 10
	goto G
aE:
	bC = 6
	goto aF
aG:
	bD = 10
	goto aH
aI:
	bF = 6
	goto aJ
aK:
	bG = 10
	goto aL
aM:
	bM = 6
	goto aN
aO:
	bN = 10
	goto aP
I:
	bT = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if bT&32 == 0 {
		goto aQ
	}
	if bT&64 != 0 {
		goto aR
	}
	bU = 28
aS:
	bV = i + bU
aT:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cD <= E {
		goto aU
	}
	d = bV
	Z = E << 2
	aa = E
	ab = E << 1
aV:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ac = v & 32
	switch int32(uint32(v)>>2)&7 + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	if ac == 0 {
		goto aY
	}
	if v&64 != 0 {
		goto aZ
	}
	b1 = 28
a0:
	b2 = o + b1
a1:
	j = *(*int32)(unsafe.Add(a, uint32(b2+Z)))
	cK = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cK)
	if uint32(j) < 65536 {
		t = j
		goto h
	}
	cL = 85
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(cL)
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[61]))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(j)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, _consts[61]))
	w = 15
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(j)>>24)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, _consts[61]))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(j)>>20)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, _consts[61]))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(j)>>16)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, _consts[61]))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(j)>>12)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, _consts[61]))
	b3 = 8
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(j)>>(uint(b3)%32))&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(cY)
	F = j
	x = d + b3
i:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[61]))
	b4 = 4
	b5 = 15
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(F)>>(uint(b4)%32))&b5))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c8)
	b6 = 1
	c9 = *(*int32)(unsafe.Add(a, _consts[61]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+F&b5))))
	*(*uint8)(unsafe.Add(a, uint32(x+b6))) = uint8(da)
	b7 = 2
	b8 = aa + b6
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b8 < db {
		d = x + b7
		Z = Z + b4
		aa = b8
		ab = ab + b7
		goto aV
	}
aU:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca
	if ca != 0 {
		goto j
	}
	Fn2323(m, ad)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	cb = 17010674
	ae = 0
	dd = m.G0
	g = dd - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	G = Fn5126(m, cb, ae)
	a = m.M
	if G < ae {
		H = ae
		goto e
	}
	if G != 0 {
		goto a2
	}
	H = 19619644
e:
	m.G0 = g + 16
	y = H
	goto c
H:
	bO = 1
	if !(-1 < e) {
		cw = 0
		cx = *(*int32)(unsafe.Add(a, _consts[52]))
		Fn4467(m, cx, 16782917)
		a = m.M
		i = cw
		goto d
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bO))%32)))) {
		cy = Fn4493(m)
		a = m.M
		i = cy
		goto d
	}
	k = Fn2589(m, 20+bO*(e+1))
	a = m.M
	if k == 0 {
		cz = Fn4493(m)
		a = m.M
		i = cz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19646544
	bP = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = bP + 1
a3:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = e
	bQ = k + 16
	cA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cA&-256 | 4 | 64 | 32
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(k+20+e))) = uint8(cB)
	i = k
	goto d
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bV = cC
	goto aT
aR:
	bU = 20
	goto aS
h:
	if uint32(t) < 256 {
		goto a4
	}
	cZ = 117
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(cZ)
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[61]))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(t)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, _consts[61]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(t)>>8)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(c4)
	F = t
	x = d + 4
	goto i
k:
	cI = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cI)
	t = b0
	goto h
aX:
	if ac == 0 {
		goto a5
	}
	if v&64 != 0 {
		goto a6
	}
	bY = 28
a7:
	bZ = o + bY
a8:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ab))))
	b0 = cH
	goto k
aW:
	if ac == 0 {
		goto a9
	}
	if v&64 != 0 {
		goto ba
	}
	bW = 28
bb:
	bX = o + bW
bc:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bX+aa))))
	b0 = cF
	goto k
a9:
	cE = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bX = cE
	goto bc
ba:
	bW = 20
	goto bb
a5:
	cG = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bZ = cG
	goto a8
a6:
	bY = 20
	goto a7
aY:
	cJ = *(*int32)(unsafe.Add(a, uint32(o+28)))
	b2 = cJ
	goto a1
aZ:
	b1 = 20
	goto a0
a4:
	c5 = 120
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(c5)
	F = t
	x = d + 2
	goto i
a2:
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = de
	if G == 1 {
		df = Fn5127(m, g+8, g+4)
		a = m.M
		H = df
		goto e
	}
	dg = Fn5128(m, g+8, g+4, 0, G)
	a = m.M
	H = dg
	goto e
}
func Fn4386(m *base.Module, l0 int32) int32 {
	a := m.M
	var dM, dN, b, c, at, dO, dP, j, au, a1, a2, a3, a4, av, a5, dQ int32
	var a6, dR, dS, dT, a7, a8, q, a9, ba, aw, bb, bc, ax, r, E, bd int32
	var be, ay, F, az, bf, bg, w, bh, bi, bj, bk, bl, l, aA, bm, aB int32
	var bn, h, aC, s, dU, bo, aD, aE, dV, W, dW, bp, dX, G, bq, br int32
	var H, X, bs, bt, bu, aF, bv, dY, dZ, bw, bx, d0, I, d1, d2, d3 int32
	var d4, d5, n, Y, g, by, d6, d7, d8, bz, bA, bB, bC, bD, bE, d9 int32
	var bF, Z, bG, bH, o, aG, bI, ea, bJ, aa, bK, bL, bM, bN, bO, bP int32
	var aH, x, aI, J, bQ, bR, bS, bT, ab, ac, bU, bV, eb, bW, bX, ec int32
	var ed, K, bY, bZ, ee, y, b0, ef, L, eg, b1, b2, b3, eh, ei, b4 int32
	var d, ej, ek, el, b5, N, em, b6, aJ, b7, O, aK, b8, b9, aL, ca int32
	var aM, en, t, cb, cc, eo, ep, cd, eq, e, ce, cf, er, u, aN, es int32
	var et, eu, cg, ch, z, ev, ci, cj, ew, ck, ex, cl, cm, ey, cn, co int32
	var cp, ez, P, cq, cr, cs, ad, ae, aO, ct, cu, cv, cw, eA, A, f int32
	var aP, cx, cy, af, eB, cz, eC, eD, eE, cA, cB, cC, B, ag, aQ, aR int32
	var eF, C, p, Q, cD, cE, aS, aT, cF, cG, cH, cI, cJ, cK, i, aU int32
	var eG, eH, eI, eJ, aV, cL, cM, aW, aX, eK, eL, eM, cN, cO, eN, aY int32
	var cP, cQ, eO, cR, cS, eP, eQ, cT, eR, cU, ah, cV, cW, ai, cX, cY int32
	var cZ, R, c0, aj, c1, c2, c3, c4, c5, c6, c7, c8, eS, eT, eU, c9 int32
	var eV, aZ, eW, da, a0, db, ak, dc, dd, de, df, dg, eX, dh, di, S int32
	var dj, dk, al, dl, dm, dn, am, do, dp, dq, an, dr, ds, k, dt, du int32
	var ao, dv, dw, ap, dx, dy, aq, dz, dA, dB, v, dC, dD, eY, eZ, dE int32
	var e0, D, ar, dF, T, e1, e2, as, dG, dH, dI, dJ, dK, dL, U int32
	var V int64
	_, _, _, _, _, _ = dS, eg, ek, em, ey, eE
	dM = 0
	dN = m.G0
	b = dN - 4128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	dP = *(*int32)(unsafe.Add(a, uint32(at+4)))
	j = Fn4588(m, 19616524)
	a = m.M
	if j != 0 {
		goto ah
	}
	q = 0
ai:
	if q == 0 {
		U = dM
		goto g
	}
	a9 = 0
	ba = 8
	base.MemoryFill(m, b+12, a9, int32(4112))
	aw = *(*int32)(unsafe.Add(a, uint32(at+ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bb = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[63])))
	if bc != 0 {
		aA = bc
		goto aj
	}
	ax = 0
	r = Fn3310(m, 16901728)
	a = m.M
	if r == ax {
		l = ax
		goto c
	}
	E = Fn3310(m, 16821997)
	a = m.M
	if E != 0 {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		l = ax
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	ay = 0
	if be == ay {
		bl = ay
		goto G
	}
	l = ay
c:
	if l == 0 {
		k = a9
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[63]))) = l
	aA = l
aj:
	bm = Fn903(m, aA, q)
	a = m.M
	if bm != 0 {
		k = bm
		goto h
	}
	aB = 0
	bn = c + 88
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aB
	aC = 0
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if h == aC {
		n = aC
		goto b
	}
	if s == 0 {
		n = aC
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(dU+84)))
	if bo&67108864 == 0 {
		goto al
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	dV = Fn4006(m, aE, 2)
	a = m.M
	if dV == aD {
		goto am
	}
	W = aE + 88
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	dX = *(*int32)(unsafe.Add(a, _consts[65]))
	G = Fn3310(m, 16900528)
	a = m.M
	if G == bp {
		goto l
	}
	Fn4458(m, aE, dX, G)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto l
	}
	Fn2323(m, G)
	a = m.M
l:
	H = 0
	Fn4471(m, 16900479, H)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if X == H {
		n = H
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		n = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		n = H
		goto b
	}
	Fn2323(m, X)
	a = m.M
	Y = 0
m:
	if Y == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h+12)))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by + 1
an:
	if g == 0 {
		goto H
	}
	if g == 19619644 {
		goto H
	}
	d6 = Fn501(m, g)
	a = m.M
	if d6 < 1 {
		goto I
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&16 == 0 {
		goto ao
	}
	o = g
ap:
	aG = Fn3380(m, o, 0)
	a = m.M
	if aG != 0 {
		goto aq
	}
	bI = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = ea + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if aa == bI {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto n
	}
	Fn2323(m, aa)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
a:
	if h == 0 {
		k = aB
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if dg == 0 {
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if eX == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	di = c + 88
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dj + 1
ar:
	dk = c + 88
	al = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = S
	if al == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		goto o
	}
	Fn2323(m, al)
	a = m.M
o:
	if dh == 0 {
		goto i
	}
	dn = S + 24
	am = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dh
	if am == 0 {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto i
	}
	Fn2323(m, am)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = S
J:
	dq = c + 88
	an = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = h
	if an == 0 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		goto p
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		goto p
	}
	Fn2323(m, an)
	a = m.M
p:
	k = aB
h:
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = du
	if du != 0 {
		goto K
	}
	Fn2323(m, q)
	a = m.M
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if ao == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw
	if dw != 0 {
		goto q
	}
	Fn2323(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if ap == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto r
	}
	Fn2323(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if aq == 0 {
		goto s
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto s
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto s
	}
	Fn2323(m, aq)
	a = m.M
s:
	if k != 0 {
		U = k
		goto g
	}
	dB = c + 88
	v = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = 16929252
	dD = Fn9540(m, dC)
	a = m.M
	if -1 < dD {
		goto as
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, eZ, 16876201)
	a = m.M
	D = eY
at:
	if D == 0 {
		goto t
	}
	ar = Fn4461(m, c)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dF != -5524 {
		goto au
	}
	Fn4479(m)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, _consts[35]))
	as = e2
u:
	Fn4458(m, c, as, D)
	a = m.M
	Fn4486(m, c, ar)
	a = m.M
	if v == 0 {
		goto aw
	}
	dG = Fn4461(m, c)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dH + 1
ax:
	Fn1185(m, dG, v)
	a = m.M
	Fn4451(m, c, dG)
	a = m.M
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto t
	}
	Fn2323(m, D)
	a = m.M
t:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		U = k
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		U = k
		goto g
	}
	Fn2323(m, v)
	a = m.M
	U = k
g:
	m.G0 = b + 4128
	return U
ah:
	au = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+3836)))
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	av = j + -8
	*(*int32)(unsafe.Add(a, uint32(a4))) = av
	a5 = j + -4
	dQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 | dQ&3
	*(*int32)(unsafe.Add(a, uint32(j+20))) = au
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 0
	a6 = a1 + 3824
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = av
	dS = Fn533(m, j+16, au, dO, dP, 1, 284)
	a = m.M
	dT = Fn2162(m, j, au)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto L
	}
	Fn2323(m, j)
	a = m.M
L:
	q = dT
	goto ai
G:
	Fn2323(m, r)
	a = m.M
	l = bl
	goto c
ak:
	F = Fn4799(m, r)
	a = m.M
	if F != 0 {
		goto ay
	}
	w = 0
v:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto M
	}
	Fn2323(m, E)
	a = m.M
M:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		l = w
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		l = w
		goto c
	}
	bl = w
	goto G
ay:
	az = Fn2349(m, F, E)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		w = az
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		w = az
		goto v
	}
	Fn2323(m, F)
	a = m.M
	w = az
	goto v
b:
	Y = n
	goto m
al:
	bx = *(*int32)(unsafe.Add(a, uint32(h+4)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if d0&64 != 0 {
		goto az
	}
	I = h
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+84)))
	if -1 < d2 {
		goto j
	}
	if -1 < bo {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if d3&1073741824 == 0 {
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if d4&64 == 0 {
		goto j
	}
	d5 = Fn2866(m, I, s)
	a = m.M
	Y = d5
	goto m
am:
	bu = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bu < 1 {
		n = aD
		goto b
	}
	aF = s + 16
	bv = bu
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	dZ = Fn4470(m, h, dY)
	a = m.M
	if dZ != 0 {
		goto aC
	}
	bw = bv + -1
	if bw == 0 {
		n = aD
		goto b
	}
	aF = aF + 4
	bv = bw
	goto aB
aC:
	Y = 1
	goto m
j:
	n = base.B2i32(I == s)
	goto b
az:
	I = bx
	goto aA
ao:
	bB = Fn508(m, g, 0)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto N
	}
	Fn2323(m, g)
	a = m.M
N:
	if bB != 0 {
		o = bB
		goto ap
	}
	bE = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = d9 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	if Z == bE {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto w
	}
	Fn2323(m, Z)
	a = m.M
w:
	goto a
I:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto a
H:
	if g == 0 {
		goto a
	}
	goto I
aq:
	bO = 17031008
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bP != 0 {
		goto aD
	}
	bU = bO
	bV = 0
aE:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto O
	}
	Fn2323(m, o)
	a = m.M
O:
	if bV-eb != 0 {
		goto a
	}
	if aw != 0 {
		goto aF
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[69]))
	K = Fn3310(m, 17038680)
	a = m.M
	if K == ec {
		goto x
	}
	Fn4458(m, c, ed, K)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto x
	}
	Fn2323(m, K)
	a = m.M
x:
	goto a
aD:
	aH = aG + 1
	x = bO
	aI = 35
	J = bP
aG:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if J&255 != bQ {
		ab = x
		ac = J
		goto y
	}
	if bQ == 0 {
		ab = x
		ac = J
		goto y
	}
	if aI == 0 {
		ab = x
		ac = J
		goto y
	}
	bR = 1
	bS = x + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bT != 0 {
		aH = aH + bR
		x = bS
		aI = aI + -1
		J = bT
		goto aG
	}
	ab = bS
	ac = 0
y:
	bU = ab
	bV = ac & 255
	goto aE
aF:
	ee = m.G0
	y = ee - 16
	m.G0 = y
	b0 = 19619644
	ef = *(*int32)(unsafe.Add(a, uint32(c+8)))
	L = Fn4733(m, ef)
	a = m.M
	if L == b0 {
		d = b0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	eg = Fn510(m, L, 19701904, y+12)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto Q
	}
	Fn2323(m, L)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if b3 != 0 {
		d = b3
		goto P
	}
	eh = Fn4469(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eh != 0 {
		goto aH
	}
	b4 = 19619644
aI:
	d = b4
P:
	m.G0 = y + 16
	if d == 0 {
		goto aJ
	}
	if d != 19619644 {
		goto aK
	}
aJ:
	ej = Fn4469(m)
	a = m.M
	if ej != 0 {
		O = -1
		goto d
	}
	ek = Fn4502(m, 19701904)
	a = m.M
	aK = -1
R:
	if -1 < aK {
		goto aL
	}
	if d == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	if ca != 0 {
		t = ca
		goto S
	}
	aM = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71]))) = aM
	if aM != 0 {
		t = aM
		goto S
	}
	Fn4479(m)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	t = en
S:
	cb = 16942093
	cc = Fn9540(m, cb)
	a = m.M
	if -1 < cc {
		goto aM
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ep, 16876201)
	a = m.M
	e = eo
aN:
	if e != 0 {
		goto aO
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
aH:
	b4 = ei
	goto aI
d:
	aK = O
	goto R
aK:
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if el == 19619052 {
		aK = 0
		goto R
	}
	b5 = -1
	N = Fn3310(m, 16899910)
	a = m.M
	if N == 0 {
		O = b5
		goto d
	}
	em = Fn4501(m, N, 19701904, 0)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		O = b5
		goto d
	}
	aJ = -1
	b7 = b6 + aJ
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		O = aJ
		goto d
	}
	Fn2323(m, N)
	a = m.M
	O = aJ
	goto d
aO:
	er = m.G0
	u = er - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aN == 19614240 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN+84)))
	if es&536870912 != 0 {
		goto z
	}
	et = Fn2866(m, aN, 19614240)
	a = m.M
	if et != 0 {
		goto z
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 0
	aO = -1
T:
	m.G0 = u + 16
	if -1 < aO {
		goto aP
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto U
	}
	Fn2323(m, d)
	a = m.M
U:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw == 0 {
		goto V
	}
	goto a
aM:
	cd = 0
	eq = Fn3308(m, cb, cc, 1, cd, cd)
	a = m.M
	e = eq
	goto aN
aQ:
	c7 = Fn903(m, aA, q)
	a = m.M
	c8 = c + 88
	eS = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(eU+3848)))
	if c9 != 0 {
		goto aR
	}
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2323(m, e)
	a = m.M
	goto a
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if eA != 0 {
		goto aS
	}
	A = 0
	f = Fn2863(m, 19619052, A)
	a = m.M
	if f == A {
		B = A
		goto e
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f+17))) = V
	*(*int64)(unsafe.Add(a, uint32(f+12))) = V
	*(*int64)(unsafe.Add(a, uint32(f+28))) = V
	*(*int64)(unsafe.Add(a, uint32(f+36))) = V
	*(*int64)(unsafe.Add(a, uint32(f+44))) = V
	aP = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aP
	if aP != 0 {
		goto aT
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		B = A
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy == 0 {
		cC = A
		goto W
	}
	B = A
e:
	ag = B
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ag
	if ag == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	aR = 0
	eF = m.G0
	C = eF - 16
	m.G0 = C
	p = Fn4821(m, 16779563, 16874927)
	a = m.M
	if p == aR {
		i = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16979598
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	Q = Fn5125(m, 17007387, C)
	a = m.M
	if Q != 0 {
		goto aV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		i = aR
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	aS = 0
	if cE == aS {
		cJ = aS
		cK = p
		goto X
	}
	i = aS
f:
	m.G0 = C + 16
	if i == 0 {
		goto k
	}
	if aQ == 0 {
		goto Y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if i == 0 {
		goto aW
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if eG&536870912 != 0 {
		goto aX
	}
aW:
	if aU == 19614240 {
		goto aY
	}
	eH = Fn2866(m, aU, 19614240)
	a = m.M
	if eH == 0 {
		goto Y
	}
aY:
	eI = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, eI, 16789825)
	a = m.M
	aV = -1
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto aa
	}
	Fn2323(m, i)
	a = m.M
aa:
	if aV < 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aX = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if eK&32 != 0 {
		goto aZ
	}
	if aX == 19614240 {
		goto a0
	}
	eL = Fn2866(m, aX, 19614240)
	a = m.M
	if eL == 0 {
		goto a1
	}
a0:
	eM = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, eM, 16789825)
	a = m.M
	aY = -1
ab:
	if aY < 0 {
		goto k
	}
aS:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ac
	}
	Fn2323(m, e)
	a = m.M
ac:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = eO
	cR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d
	cS = 19701904
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(eQ+3848)))
	if cT != 0 {
		goto a2
	}
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eu = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eu != 19646544 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cg != -1 {
		cp = cg
		goto ad
	}
a3:
	ch = Fn2347(m, e)
	a = m.M
	if ch != -1 {
		cp = ch
		goto ad
	}
	z = Fn4477(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ev == ci {
		goto a4
	}
	Fn4456(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 0
	aO = -1
	goto T
ad:
	ez = Fn1934(m, t, e, cp, u+12)
	a = m.M
	if ez != -3 {
		goto a5
	}
	ad = 0
	ae = -1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ad
	aO = ae
	goto T
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cj != 19614240 {
		goto a6
	}
	cl = 17017318
	cm = ci
a7:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	ey = Fn4454(m, cm, cl, u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto A
	}
	Fn2323(m, z)
	a = m.M
	goto A
a6:
	ew = Fn2866(m, cj, 19614240)
	a = m.M
	if ew != 0 {
		goto a8
	}
	ck = 17017359
a9:
	ex = *(*int32)(unsafe.Add(a, _consts[35]))
	cl = ck
	cm = ex
	goto a7
a8:
	ck = 17017318
	goto a9
a5:
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if P == 0 {
		cq = 0
		ad = cq
		ae = cq
		goto B
	}
	cr = 1
	cs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cs {
		ad = P
		ae = cr
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cs + 1
	ad = P
	ae = cr
	goto B
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	R = Fn4461(m, c)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 + 1
ba:
	Fn4451(m, c, R)
	a = m.M
	if cZ == 0 {
		goto bb
	}
	Fn1187(m, R, cZ)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = R
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if aj == 0 {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto C
	}
	Fn2323(m, aj)
	a = m.M
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto ae
	}
	Fn2323(m, d)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		goto a
	}
	goto V
W:
	Fn2323(m, f)
	a = m.M
	B = cC
	goto e
aT:
	af = 0
	eB = Fn2263(m, f, aP, 19701904, af)
	a = m.M
	if eB == 0 {
		cz = f + 8
		eC = *(*int32)(unsafe.Add(a, uint32(cz)))
		Fn1940(m, eC)
		a = m.M
		Fn2390(m, f)
		a = m.M
		eD = *(*int32)(unsafe.Add(a, uint32(cz)))
		eE = Fn2072(m, 2, eD)
		a = m.M
		Fn4583(m, f)
		a = m.M
		ag = f
		goto aU
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		B = af
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		B = af
		goto e
	}
	cC = af
	goto W
X:
	Fn2323(m, cK)
	a = m.M
	i = cJ
	goto f
aV:
	aT = Fn901(m, p, Q, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto af
	}
	Fn2323(m, p)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		i = aT
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		i = aT
		goto f
	}
	cJ = aT
	cK = Q
	goto X
aX:
	eJ = Fn1983(m, aQ, i, 1, 0)
	a = m.M
	aV = eJ
	goto Z
Y:
	Fn4503(m, 16937485, 4369)
	a = m.M
	aV = -1
	goto Z
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cN + 1
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
bd:
	eN = Fn1946(m, t, e, aW)
	a = m.M
	aY = eN
	goto ab
a1:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aY = -1
	goto ab
be:
	if -1 < eR {
		goto aQ
	}
	cU = c + 88
	ah = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV + 1
bf:
	cW = c + 88
	ai = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ah
	if ai == 0 {
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto D
	}
	Fn2323(m, ai)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ah
	goto a
a2:
	eR = Fn512(m, cT, cS, cR)
	a = m.M
	goto be
ag:
	db = c + 88
	ak = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = eS
	if ak == 0 {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto E
	}
	Fn2323(m, ak)
	a = m.M
E:
	if c7 == 0 {
		goto a
	}
	if h == 0 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto F
	}
	Fn2323(m, h)
	a = m.M
F:
	k = c7
	goto h
bg:
	if -1 < eV {
		goto ag
	}
	aZ = 0
	eW = m.G0
	da = 16
	a0 = eW - da
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aZ
	Fn4472(m, 16942157, aZ, aZ)
	a = m.M
	m.G0 = a0 + da
	goto ag
aR:
	eV = Fn512(m, c9, cS, d)
	a = m.M
	goto bg
as:
	dE = 0
	e0 = Fn3308(m, dC, dD, 1, dE, dE)
	a = m.M
	D = e0
	goto at
au:
	T = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[72])))
	if T == 0 {
		goto av
	}
	if ar == 0 {
		as = T
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if e1 != T {
		as = T
		goto u
	}
	Fn4451(m, c, ar)
	a = m.M
	as = T
	goto u
}
func Fn4518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, b, n, c, j, o, K, L, N, bs, O, p, P, Q, R, S int32
	var T, U, V, W, X, q, g, Y, Z, d, aa, bt, ab, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, s, h, ak, al, e, am, bu, an, t, ao int32
	var ap, aq, ar, as, at, au, av, u, i, aw, ax, f, ay, bv, az, v int32
	var aA, aB, aC, aD, aE, bw, aF, w, aG, aH, aI, aJ, k, bx, aK, x int32
	var aL, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, by, bz, bA, z, aV int32
	var A, aW, aX, aY, B, aZ, a0, a1, l, bB, a2, C, a3, a4, a5, a6 int32
	var a7, a8, D, a9, ba, bb, J, bC, E, bc, F, bd, be, bf, G, bg int32
	var bh, bi, bD, bj, H, bk, bl, bm, bn, bo, I, bp, bq int32
	br = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	n = b + 88
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	j = Fn1784(m, l1)
	a = m.M
	if j != 0 {
		goto z
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if o == K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N == 0 {
		U = o
		goto w
	}
c:
	V = 0
	if l2 < V {
		d = V
		goto d
	}
	W = Fn1784(m, l2)
	a = m.M
	if W != 0 {
		d = W
		goto d
	}
	X = b + 88
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	if q == g {
		d = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		d = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		d = g
		goto d
	}
	Fn2323(m, q)
	a = m.M
	d = g
d:
	if d != 0 {
		goto A
	}
	aa = 19619644
B:
	bt = Fn2355(m, c, 19717708, aa)
	a = m.M
	if bt == 0 {
		goto h
	}
	ab = b + 88
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if r == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	if d == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	ah = 0
	if l3 < ah {
		e = ah
		goto e
	}
	ai = Fn1784(m, l3)
	a = m.M
	if ai != 0 {
		e = ai
		goto e
	}
	aj = b + 88
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	if s == h {
		e = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		e = h
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		e = h
		goto e
	}
	Fn2323(m, s)
	a = m.M
	e = h
e:
	if e != 0 {
		goto C
	}
	am = 19619644
D:
	bu = Fn2355(m, c, 19710916, am)
	a = m.M
	if bu == 0 {
		goto i
	}
	an = b + 88
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if t == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	if e == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	at = 0
	if l4 < at {
		f = at
		goto f
	}
	au = Fn1784(m, l4)
	a = m.M
	if au != 0 {
		f = au
		goto f
	}
	av = b + 88
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = i
	if u == i {
		f = i
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		f = i
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		f = i
		goto f
	}
	Fn2323(m, u)
	a = m.M
	f = i
f:
	if f != 0 {
		goto E
	}
	ay = 19619644
F:
	bv = Fn2355(m, c, 19710948, ay)
	a = m.M
	if bv == 0 {
		goto j
	}
	az = b + 88
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if v == aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto j
	}
	Fn2323(m, v)
	a = m.M
j:
	if f == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto r
	}
	Fn2323(m, f)
	a = m.M
r:
	if l0 == 0 {
		goto b
	}
	bw = Fn2355(m, c, 19711952, l0)
	a = m.M
	if bw == 0 {
		goto k
	}
	aF = b + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if w == aG {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto k
	}
	Fn2323(m, w)
	a = m.M
k:
	aJ = 0
	k = Fn4520(m, l0, l1, aJ)
	a = m.M
	if k == aJ {
		goto G
	}
	bx = Fn2355(m, c, 19722748, k)
	a = m.M
	if bx == 0 {
		goto l
	}
	aK = b + 88
	x = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if x == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto l
	}
	Fn2323(m, x)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		aU = k
		goto x
	}
b:
	by = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	if by == bz {
		goto g
	}
	bA = m.G0
	z = bA - 16
	m.G0 = z
	aV = Fn2340(m, c, 19716868, z+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto s
	}
	Fn2323(m, A)
	a = m.M
s:
	m.G0 = z + 16
	if -1 < aV {
		goto H
	}
	aY = b + 88
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if B == aZ {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 == 0 {
		J = B
		goto t
	}
a:
	bC = m.G0
	E = bC - 16
	m.G0 = E
	bc = Fn2340(m, c, 19719056, E+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto u
	}
	Fn2323(m, F)
	a = m.M
u:
	m.G0 = E + 16
	if -1 < bc {
		goto I
	}
	bf = b + 88
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if G == bg {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi == 0 {
		bn = G
		goto y
	}
g:
	bo = b + 88
	I = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c
	if I == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto v
	}
	Fn2323(m, I)
	a = m.M
v:
	return
w:
	Fn2323(m, U)
	a = m.M
	goto c
z:
	bs = Fn2355(m, c, 19715672, j)
	a = m.M
	if bs == 0 {
		goto n
	}
	O = b + 88
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if p == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto c
	}
	U = j
	goto w
A:
	aa = d
	goto B
C:
	am = e
	goto D
E:
	ay = f
	goto F
x:
	Fn2323(m, aU)
	a = m.M
	goto b
G:
	aQ = b + 88
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if y == aR {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto b
	}
	aU = y
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	return
t:
	Fn2323(m, J)
	a = m.M
	goto a
H:
	if aV != 0 {
		goto a
	}
	l = Fn2333(m, c)
	a = m.M
	if l == 0 {
		goto J
	}
	bB = Fn2355(m, c, 19716868, l)
	a = m.M
	if bB == 0 {
		goto o
	}
	a2 = b + 88
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if C == a3 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto o
	}
	Fn2323(m, C)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 == 0 {
		J = l
		goto t
	}
	goto a
J:
	a8 = b + 88
	D = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if D == a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto a
	}
	J = D
	goto t
y:
	Fn2323(m, bn)
	a = m.M
	goto g
I:
	if bc != 0 {
		goto g
	}
	bD = Fn2355(m, c, 19719056, 19619644)
	a = m.M
	if bD == 0 {
		goto g
	}
	bj = b + 88
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if H == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto g
	}
	bn = H
	goto y
}
func Fn5225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, Q, i, j, c, be, bf, bg, R, bh, S, J, bi, bj, bk int32
	var k, bl, bm, bn, bo, t, bp, bq, br, bs, bt, bu, bv, T, U, bw int32
	var bx, by, bz, bA, e, V, W, bB, bC, K, bD, bE, y, X, Y, g int32
	var u, bF, Z, aa, ab, ac, ad, ae, af, bG, ag, bH, bI, p, bJ, v int32
	var z, ah, ai, aj, ak, bK, al, bL, bM, am, bN, bO, bP, an, bQ, bR int32
	var ao, bS, f, l, n, bT, A, ap, aq, ar, as, at, au, bU, av, bV int32
	var bW, aw, bX, ax, bY, bZ, ay, az, b0, aA, B, b1, b2, b3, b4, b5 int32
	var aB, w, b6, aC, aD, x, aE, aF, aG, b7, b8, C, aH, aI, b9, q int32
	var D, aJ, aK, ca, aL, cb, cc, cd, ce, cf, cg, E, L, F, ch, ci int32
	var cj, aM, d, G, aN, aO, N, ck, o, O, cl, cm, cn, aP, aQ, H int32
	var r, co, aR, aS, cp, aT, cq, aU, aV, cr, aW, aX, aY, cs, ct, h int32
	var aZ, a0, cu, cv, cw, a1, a2, a3, a4, a5, cx, I, cy, cz, cA, cB int32
	var cC, cD, cE, cF, a6, P, cG int32
	var a7, cH, cI, cJ, cK, a8, cL, cM, s, a9, cN, cO, cP, cQ, cR, cS int64
	var ba, cT, cU, cV, cW, bb, cX, cY, cZ, bc int64
	_, _, _, _, _, _, _, _, _, _ = bo, bs, bu, bw, bx, bI, b8, cr, cs, cF
	bd = m.G0
	b = bd - 48
	m.G0 = b
	Q = l1 + 8
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if be != 0 {
		goto E
	}
	if i != j {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+3720)))
	*(*int32)(unsafe.Add(a, uint32(bf+904))) = 1
F:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
a:
	m.G0 = b + 48
	return
E:
	Fn4891(m, b+32, c+4136, 1)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = R
		cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cI
		bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
		goto a
	}
	S = l1 + 8
	J = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = *(*int32)(unsafe.Add(a, _consts[73]))
	if J != bi {
		goto n
	}
	Fn5163(m, b+32, J+4136)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bj == 0 {
		goto n
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	bk = m.G0
	k = bk - 32
	m.G0 = k
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl == 1 {
		goto G
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[52]))
	bo = Fn4454(m, bn, 16838194, bm)
	a = m.M
e:
	m.G0 = k + 32
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16881153
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
I:
	e = b + 32
	V = 0
	W = l1 + 8
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	bC = Fn5310(m, bB)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(bC+152)))
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3856)))
	y = Fn913(m, bE, 16807827, 17038680, V)
	a = m.M
	if y == V {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto o
	}
	Fn2323(m, y)
	a = m.M
o:
	g = Fn5571(m, 16813124)
	a = m.M
	if g == 0 {
		goto f
	}
	if K == 0 {
		goto K
	}
	Fn5579(m, 17034385, 0)
	a = m.M
K:
	u = Fn4821(m, 16785951, 16840910)
	a = m.M
	if u != 0 {
		goto L
	}
	Fn4460(m, l1)
	a = m.M
	if K == 0 {
		goto p
	}
	ad = 17034000
M:
	Fn5579(m, ad, 0)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(e))) = a8
r:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	cM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cM
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bH
	goto a
n:
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[76]))) = bz
	bA = Fn5603(m, l1)
	a = m.M
	if -1 < bA {
		goto I
	}
	goto H
G:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto O
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bp != 0 {
		goto P
	}
O:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[52]))
	bs = Fn4454(m, br, 16906996, bq)
	a = m.M
	goto e
P:
	bt = Fn9534(m, t, 16929571)
	a = m.M
	if bt == 0 {
		bu = Fn4493(m)
		a = m.M
		goto e
	}
	bv = 0
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != bv {
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
		bw = Fn4454(m, T, 16834845, k+16)
		a = m.M
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	bx = Fn4454(m, T, 16835002, k)
	a = m.M
	goto e
J:
	Fn5393(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16929454
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16870216
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
Q:
	if K == 0 {
		goto p
	}
	ad = 17034414
	goto M
f:
	Fn5384(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16929330
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16870216
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
L:
	bF = Fn1698(m, g, 0, u)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto s
	}
	Fn2323(m, u)
	a = m.M
s:
	if -1 < bF {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
	goto f
N:
	bI = base.B2i32(i != j)
	if i != j {
		goto R
	}
	p = b + 32
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	s = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = s
	*(*int64)(unsafe.Add(a, _consts[79])) = s
	*(*int64)(unsafe.Add(a, _consts[80])) = s
	*(*int64)(unsafe.Add(a, _consts[81])) = s
	*(*int64)(unsafe.Add(a, _consts[82])) = s
	*(*int64)(unsafe.Add(a, _consts[83])) = s
	if bJ == 0 {
		goto h
	}
	v = Fn4821(m, 16843958, 16904047)
	a = m.M
	if v == 0 {
		goto t
	}
	z = Fn888(m, v)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto u
	}
	Fn2323(m, v)
	a = m.M
u:
	if z == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, z)
	a = m.M
h:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(p))) = a9
S:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = al
		cO = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cO
		bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bL
		goto a
	}
R:
	Fn3496(m, b+32, l1)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bM
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if am == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cQ
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16843941
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16792483
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto S
T:
	if i != j {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	bP = Fn7551(m, bO)
	a = m.M
	if -1 < bP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16812753
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	Fn5261(m, b+32, l1)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ao == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	cS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cS
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	goto a
U:
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if an == 0 {
		goto i
	}
	bQ = Fn5758(m, an)
	a = m.M
	if -1 < bQ {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16935627
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
V:
	f = b + 32
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(f))) = ba
	l = Fn4798(m, 16811200)
	a = m.M
	if l == 0 {
		goto W
	}
	n = Fn4821(m, 16851753, 16865454)
	a = m.M
	if n == 0 {
		goto j
	}
	bT = Fn2354(m, l, 16865454, n)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT != -1 {
		goto X
	}
	if 1073741823 < A {
		goto j
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto j
	}
	Fn2323(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16865434
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16865411
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto c
	}
Y:
	Fn2323(m, l)
	a = m.M
Z:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	cU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV
	goto a
c:
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16865434
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16865411
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
X:
	if 1073741823 < A {
		goto v
	}
	as = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto v
	}
	Fn2323(m, n)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au == 0 {
		goto Y
	}
	goto c
aa:
	Fn5263(m, b+32, c)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aw != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = aw
		cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cW
		bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bX
		goto a
	}
	if i != j {
		goto g
	}
	ax = b + 32
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ+3840)))
	if ay != 0 {
		goto ab
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = az
	aA = az
ac:
	if aA < 0 {
		goto ad
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&2 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+87))))
	if b4&2 != 0 {
		goto ae
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	aB = -1
af:
	if aB < 1 {
		goto b
	}
	w = Fn3310(m, 16814954)
	a = m.M
	if w != 0 {
		goto ag
	}
	x = 0
ah:
	if x == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	Fn2323(m, x)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if b9 == 0 {
		goto w
	}
	q = b + 32
	D = Fn4798(m, 16889859)
	a = m.M
	if D != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16899630
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16889826
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
ak:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cb
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = 1913
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c+3844)))
	cx = m.G0
	I = cx - 16
	m.G0 = I
	cy = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if cz&32 != 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cA, 16779191)
	a = m.M
	P = -1
x:
	m.G0 = I + 16
	if P == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16845475
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16814937
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ab:
	b0 = Fn2030(m, ay, 16810257, ax)
	a = m.M
	aA = b0
	goto ac
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aB = b5
	goto af
ai:
	aG = 1
	b7 = *(*int32)(unsafe.Add(a, _consts[88]))
	b8 = Fn9501(m, 17036045, 37, aG, b7)
	a = m.M
	Fn5378(m, l1, aG)
	a = m.M
	goto b
ag:
	b6 = Fn4799(m, w)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto y
	}
	Fn2323(m, w)
	a = m.M
y:
	x = b6
	goto ah
w:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	switch cc {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
ap:
	if i != j {
		goto aq
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+3720)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[90])))
	cg = m.G0
	E = cg - 16
	m.G0 = E
	if cf == 0 {
		goto l
	}
	L = 0
	F = Fn9404(m, L, L)
	a = m.M
	if F == L {
		goto l
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ch != 67 {
		goto ar
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ci == 0 {
		goto as
	}
ar:
	cj = Fn9534(m, F, 16945009)
	a = m.M
	if cj != 0 {
		goto l
	}
as:
	*(*int32)(unsafe.Add(a, uint32(E))) = 17036749
	Fn5621(m, 16835002, E)
	a = m.M
l:
	m.G0 = E + 16
	goto k
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto z
	}
	Fn2323(m, D)
	a = m.M
z:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(q))) = bb
	goto ak
ao:
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cd+3880))) = 1
	goto ap
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16924988
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if aM == 0 {
		goto k
	}
	d = Fn3305(m, aM, -1)
	a = m.M
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16944252
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	if G != 0 {
		goto at
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto A
	}
	Fn2323(m, d)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16944252
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
at:
	N = 19718580
	ck = m.G0
	o = ck - 16
	m.G0 = o
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if O == 19614240 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if cl&536870912 != 0 {
		goto m
	}
	cm = Fn2866(m, O, 19614240)
	a = m.M
	if cm != 0 {
		goto m
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	h = 0
d:
	m.G0 = o + 16
	if h != 0 {
		goto au
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	Fn2323(m, d)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16944252
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
au:
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&2 != 0 {
		goto av
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	a1 = -1
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	if a1 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16944252
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864157
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	cn = *(*int32)(unsafe.Add(a, _consts[92]))
	if cn != 19646544 {
		goto ax
	}
	aP = *(*int32)(unsafe.Add(a, _consts[93]))
	if aP != -1 {
		aY = aP
		goto D
	}
ax:
	aQ = Fn2347(m, N)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	H = 0
	r = Fn4477(m)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	if co == aR {
		goto ay
	}
	Fn4456(m, r)
	a = m.M
	h = H
	goto d
D:
	cs = Fn1934(m, G, N, aY, o+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = ct
	goto d
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aS != 19614240 {
		goto az
	}
	aU = 17017318
	aV = aR
aA:
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	cr = Fn4454(m, aV, aU, o)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		h = H
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		h = H
		goto d
	}
	Fn2323(m, r)
	a = m.M
	h = H
	goto d
az:
	cp = Fn2866(m, aS, 19614240)
	a = m.M
	if cp != 0 {
		goto aB
	}
	aT = 17017359
aC:
	cq = *(*int32)(unsafe.Add(a, _consts[35]))
	aU = aT
	aV = cq
	goto aA
aB:
	aT = 17017318
	goto aC
av:
	cw = Fn1699(m, h, 0, d)
	a = m.M
	a1 = cw
	goto aw
am:
	if i != j {
		goto aD
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+3720)))
	*(*int32)(unsafe.Add(a, uint32(cG+904))) = 1
aD:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto a
al:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[87])))
	if cD == 0 {
		*(*int32)(unsafe.Add(a, uint32(I))) = a4
		cE = *(*int32)(unsafe.Add(a, _consts[3]))
		cF = Fn4454(m, cE, 16935095, I)
		a = m.M
		P = -1
		goto x
	}
	a6 = a5 + 16
	cZ = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = cZ | int64(1)<<(uint(base.I64_extend_i32_u(a4))%64)
	P = cB
	goto x
}
func Fn5767(m *base.Module) int32 {
	a := m.M
	var R, bs, q, S, E, ar, F, T, as, at, bt, au, U, av, bu, aw int32
	var f, ax, ay, r, az, bv, bw, aA, bx, aB, aC, aD, G, l, V, by int32
	var aE, W, s, b, h, bz, bA, j, u, i, bB, aF, bC, v, bD, k int32
	var bE, aG, aH, bF, bG, bH, aI, aJ, aK, bI, bJ, w, aL, aM, g, n int32
	var bK, bL, H, aN, aO, aP, aQ, bM, I, J, bN, bO, x, c, X, aR int32
	var Y, Z, bP, bQ, bR, d, bS, bT, aS, aT, bU, bV, bW, aa, ab, bX int32
	var bY, bZ, b0, y, aU, b1, b2, e, aV, aW, b3, aX, b4, ac, b5, b6 int32
	var K, b7, L, b8, aY, N, b9, ad, t, aZ, a0, a1, a2, ae, a3, a4 int32
	var a5, af, a6, a7, ca, z, a8, ag, cb, A, cc, cd, ce, cf, B, cg int32
	var ch, a9, ci, ba, cj, C, ah, ai, bb, aj, bc, o, bd, ck, cl, be int32
	var cm, bf, O, ak, bg, cn, bh, bi, co, al, am, bj, an, P, ao, Q int32
	var ap, cp, bk, bl, bm, cq, bn, bo, cr, bp, cs, bq, ct, cu, cv, aq int32
	var cw, D, br, cx, cy, cz, cA, p int32
	R = 0
	bs = m.G0
	q = bs - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if S != 0 {
		aw = S
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[73]))
p:
	ar = -1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	if F == ar {
		at = ar
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	if T == F {
		goto r
	}
	as = T
s:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94]))) = as
	if T != F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = E
	at = 0
q:
	if -1 < at {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, _consts[95]))
	p = bt
c:
	m.G0 = q + 16
	return p
k:
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	if ay == ax {
		O = R
		goto g
	}
	r = ay
u:
	az = int32(*(*int8)(unsafe.Add(a, uint32(r+38))))
	if 2 < az {
		goto v
	}
	if az == 1 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = bw & -2
	bx = *(*int32)(unsafe.Add(a, uint32(aA+120)))
	if uint32(aA+bx<<1+128) <= uint32(bv) {
		goto l
	}
v:
	aB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aB != 0 {
		r = aB
		goto u
	}
	O = R
g:
	if S != 0 {
		bh = O
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))) = bg + -1
	if bg != 1 {
		goto x
	}
	Fn5158(m, ak+114852)
	a = m.M
x:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	bh = cn
w:
	bi = bh & 65535
	if bi != 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, _consts[95]))
	p = co
	goto c
t:
	au = *(*int32)(unsafe.Add(a, _consts[97]))
	if au != 0 {
		aw = au
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(q+12)))
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94]))) = av + -1
	if av != 1 {
		goto z
	}
	Fn5158(m, U+114852)
	a = m.M
z:
	bu = *(*int32)(unsafe.Add(a, _consts[95]))
	p = bu
	goto c
r:
	as = F + 1
	goto s
l:
	aC = f + 6
	aD = 0
	G = aD
	l = r
	V = aD
m:
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	aE = G & 65535
	if by <= aE {
		C = G
		ah = V
		goto A
	}
	W = f + 8 + aE<<3
	*(*int32)(unsafe.Add(a, uint32(W))) = 17479300
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	b = s & -2
	h = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bz == h {
		g = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bA == 0 {
		g = h
		goto a
	}
	if uint32(s) < 256 {
		g = h
		goto a
	}
	if s == -842150451 {
		g = h
		goto a
	}
	if s == -572662307 {
		g = h
		goto a
	}
	if s == -33686019 {
		g = h
		goto a
	}
	if 4294967039 < uint32(s) {
		g = h
		goto a
	}
	j = 1
	if uint32(b) < 256 {
		i = j
		goto b
	}
	if b == -842150451 {
		i = j
		goto b
	}
	if b == -572662307 {
		i = j
		goto b
	}
	if b == -33686019 {
		i = j
		goto b
	}
	if 4294967039 < uint32(b) {
		i = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(u) < 256 {
		i = j
		goto b
	}
	if u == -842150451 {
		i = j
		goto b
	}
	if u == -572662307 {
		i = j
		goto b
	}
	if u == -33686019 {
		i = j
		goto b
	}
	i = base.B2i32(4294967039 < uint32(u))
b:
	if i != 0 {
		g = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bB != 19578504 {
		g = h
		goto a
	}
	aF = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l+28)))
	v = bC - b + -128
	if v < aF {
		g = aF
		goto a
	}
	bD = m.G0
	k = bD - 32
	m.G0 = k
	if -1 < v {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	w = bE
h:
	m.G0 = k + 32
	aL = 0
	if aL < w {
		goto C
	}
	aM = aL
D:
	g = aM
a:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+87))))
	if bL&16 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aN = H & 64
	aO = 96
	if H&aO != aO {
		goto E
	}
	if aN != 0 {
		goto F
	}
	aP = 28
G:
	e = n + aP
	aV = 0
H:
	aW = *(*int32)(unsafe.Add(a, _consts[99]))
	b3 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aX = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aW, e)
	a = m.M
	if aX == 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	B = b4
i:
	cg = *(*int32)(unsafe.Add(a, _consts[100]))
	ch = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[ch].(func(*base.Module, int32, int32))(m, cg, aV)
	a = m.M
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = B
d:
	a9 = f + 4
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ci + 1
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(ba)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	C = ba
	ah = cj
A:
	ai = 65535
	if ah&ai == ai {
		aj = ai
		goto J
	}
	bb = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(bb)
	aj = bb
J:
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc == 0 {
		O = C
		goto g
	}
	o = bc
K:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < bd {
		goto n
	}
	if bd != 1 {
		goto L
	}
	G = C
	l = o
	V = aj
	goto m
M:
	O = C
	goto g
B:
	aG = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if aG == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	if aH != 0 {
		bF = Fn4947(m, b, aH, int32(uint32(v)>>1))
		a = m.M
		w = bF
		goto h
	}
N:
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bG<<1 <= v {
		w = -1
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	bH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bH
	aI = *(*int32)(unsafe.Add(a, uint32(b+92)))
	aJ = aI + 16
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aJ
	aK = 8
	bI = *(*int32)(unsafe.Add(a, uint32(aI+aK)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aJ + bI
	bJ = Fn990(m, v, k+aK)
	a = m.M
	w = bJ
	goto h
C:
	aM = w
	goto D
E:
	if H&32 == 0 {
		goto O
	}
	if aN != 0 {
		goto P
	}
	aQ = 28
Q:
	I = n + aQ
R:
	J = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 1073741823 < uint32(J) {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, _consts[100]))
	bO = *(*int32)(unsafe.Add(a, _consts[102]))
	x = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, bN, J<<2|1)
	a = m.M
	if x == 0 {
		goto d
	}
	if J == 0 {
		goto S
	}
	c = x
	X = I
	aR = J
	Y = I
	Z = I
T:
	switch int32(uint32(H)>>2)&7 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = bR
o:
	if 127 < uint32(d) {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	y = c + 1
j:
	aU = aR + -1
	if aU != 0 {
		c = y
		X = X + 2
		aR = aU
		Y = Y + 1
		Z = Z + 4
		goto T
	}
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b1)
X:
	e = x
	aV = x
	goto H
F:
	aP = 20
	goto G
O:
	bM = *(*int32)(unsafe.Add(a, uint32(n+28)))
	I = bM
	goto R
P:
	aQ = 20
	goto Q
S:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(b2)
	goto X
V:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	d = bQ
	goto o
U:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	d = bP
	goto o
W:
	if !(2047 < uint32(d)) {
		bS = d&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bS)
		bT = int32(uint32(d)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
		y = c + 2
		goto j
	}
	if !(65535 < uint32(d)) {
		aS = 63
		aT = 128
		bU = d&aS | aT
		*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bU)
		bV = int32(uint32(d)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bV)
		bW = int32(uint32(d)>>6)&aS | aT
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bW)
		y = c + 3
		goto j
	}
	aa = 63
	ab = 128
	bX = d&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(bX)
	bY = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bY)
	bZ = int32(uint32(d)>>6)&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bZ)
	b0 = int32(uint32(d)>>12)&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(b0)
	y = c + 4
	goto j
I:
	ac = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[100]))
	if e&3 == ac {
		t = e
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b6 != 0 {
		goto Y
	}
	a8 = e - e
Z:
	ag = a8 + 1
	cb = *(*int32)(unsafe.Add(a, _consts[102]))
	A = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b5, ag)
	a = m.M
	if A == 0 {
		B = ac
		goto i
	}
	if ag == 0 {
		goto aa
	}
	base.MemoryCopy(m, A, e, ag)
aa:
	cc = *(*int32)(unsafe.Add(a, _consts[99]))
	cd = Fn4723(m, cc, A, 0)
	a = m.M
	if cd <= -1 {
		goto ab
	}
	B = A
	goto i
f:
	a8 = z - e
	goto Z
e:
	aZ = t + -5
	a0 = t + -4
ac:
	a1 = 4
	a2 = aZ + a1
	ae = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ae
		goto ac
	}
	a5 = a2
	af = ae
ad:
	a6 = 1
	a7 = a5 + a6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ca != 0 {
		a5 = a7
		af = af + a6
		goto ad
	}
	z = a7
	goto f
Y:
	K = e + 1
	if K&3 == 0 {
		t = K
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b7 == 0 {
		z = K
		goto f
	}
	L = e + 2
	if L&3 == 0 {
		t = L
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b8 == 0 {
		z = L
		goto f
	}
	aY = 3
	N = e + aY
	if N&aY == 0 {
		t = N
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b9 == 0 {
		z = N
		goto f
	}
	ad = e + 4
	if ad&3 != 0 {
		z = ad
		goto f
	}
	t = ad
	goto e
ab:
	ce = *(*int32)(unsafe.Add(a, _consts[100]))
	cf = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cf].(func(*base.Module, int32, int32))(m, ce, A)
	a = m.M
	B = ac
	goto i
n:
	bf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bf != 0 {
		o = bf
		goto K
	}
	goto M
L:
	ck = *(*int32)(unsafe.Add(a, uint32(o+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	be = cl & -2
	cm = *(*int32)(unsafe.Add(a, uint32(be+120)))
	if uint32(ck) < uint32(be+cm<<1+128) {
		goto n
	}
	G = C
	l = o
	V = aj
	goto m
y:
	am = 1000003
	an = 3430008
	ao = bi
	ap = f + 12
	al = am
	bj = an
	P = ao
	Q = ap
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	bk = base.I32_rotl(cp, int32(28))
	bl = -2
	if uint32(bk) < uint32(bl) {
		goto af
	}
	bm = bl
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	bn = (bm ^ bj ^ cq) * al
	bo = P + -1
	if 1 < uint32(P) {
		am = al + P + bo + 82519
		an = bn
		ao = bo
		ap = Q + 8
		al = am
		bj = an
		P = ao
		Q = ap
		goto ae
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn ^ cr + 97531
	bp = *(*int32)(unsafe.Add(a, _consts[103]))
	cs = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, bp, f)
	a = m.M
	if bq == 0 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	p = ct
	goto c
af:
	bm = bk
	goto ag
ah:
	cu = *(*int32)(unsafe.Add(a, _consts[100]))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	aq = cv<<3 + 8
	cw = *(*int32)(unsafe.Add(a, _consts[102]))
	D = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, cu, aq)
	a = m.M
	if D == 0 {
		p = 0
		goto c
	}
	if aq == 0 {
		goto ai
	}
	base.MemoryCopy(m, D, f, aq)
ai:
	br = 0
	cx = *(*int32)(unsafe.Add(a, _consts[103]))
	cy = Fn4723(m, cx, D, br)
	a = m.M
	if !(cy <= -1) {
		p = D
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, _consts[100]))
	cA = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cA].(func(*base.Module, int32, int32))(m, cz, D)
	a = m.M
	p = br
	goto c
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ct, cu, o, I, cv, cw, aE, aF, aG, u, v, R, cx, S, aH, T int32
	var e, aI, cy, U, aJ, cz, cA, aK, cB, cC, cD, cE, w, aL, aM, cF int32
	var V, aN, aO, W, aP, aQ, cG, cH, aR, J, cI, c, aS, cJ, cK, p int32
	var cL, x, X, cM, Y, aT, Z, aU, cN, aV, cO, g, aW, aX, cP, aY int32
	var aZ, aa, a0, cQ, ab, k, ac, cR, a1, a2, cS, a3, cT, K, a4, a5 int32
	var cU, a6, cV, a7, a8, a9, cW, ba, bb, ad, bc, cX, ae, af, l, cY int32
	var bd, be, cZ, bf, c0, ag, bg, i, q, bh, bi, c1, y, c2, ah, r int32
	var c3, ai, s, c4, aj, t, c5, ak, al, bj, bk, z, A, c6, L, bl int32
	var bm, bn, bo, bp, bq, f, br, bs, bt, c7, bu, c8, bv, c9, bw, da int32
	var bx, db, by, dc, b, bz, bA, bB, am, N, bC, bD, bE, bF, bG, bH int32
	var B, bI, h, an, bJ, dd, bK, de, ao, bL, df, bM, bN, bO, bP, j int32
	var C, bQ, ap, bR, aq, ar, dg, bS, O, P, as, bT, bU, dh, di, bV int32
	var at, au, dj, bW, bX, D, E, F, bY, bZ, b0, av, aw, b1, b2, Q int32
	var ax, b3, b4, b5, b6, dk, b7, ay, az, dl, b8, b9, aA, G, ca, dm int32
	var dn, aB, n, H, cb, do, cc, dp, cd, dq, ce, dr, aC, cf, ds, cg int32
	var dt, ch, aD, d int32
	var ci, cj, ck, du, dv, cl, cm, cn, co, dw, dx, cp int64
	var dy, cq, cr, cs float64
	_, _, _, _, _ = c2, c3, c4, c5, c6
	ct = 0
	cu = m.G0
	o = cu - 16
	m.G0 = o
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aE = -1
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l2+aF)))
	u = o + aF
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	if R == ct {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104]))) = cx
	e = R
u:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 8589934592
	aI = 20
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e+aI))) = cy
	U = e + 24
	aJ = l0 + 4
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cz & 1048575
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = int32(uint32(cA)>>(uint(aI)%32)) & 2047
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + -1075
	if aK != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -1074
w:
	if aG == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cC != 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cD == 0 {
		goto y
	}
x:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	w = cE - aG
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	if -1075 < w {
		goto d
	}
	aL = -1074
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if 4294966190 < uint32(w) {
		V = aL
		goto z
	}
	aM = e + 24
	cF = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = cF
	V = -1106
z:
	if V == w {
		goto d
	}
	aN = e + 24
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	W = V - w
	aP = int32(uint32(aO) >> (uint(W) % 32))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	aQ = e + 20
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = int32(int64(aO<<(uint(32-W)%32)) | int64(int32(uint32(cG)>>(uint(W)%32))))
	aR = aP
A:
	if aR != 0 {
		goto B
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 1
B:
	J = e
C:
	if J == 0 {
		d = aE
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J+20)))
	c = Fn5804(m, J, 1)
	a = m.M
	if c == 0 {
		d = aE
		goto a
	}
	aS = c + 20
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cJ | 1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = cv + I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cK + (p ^ -1)
	cL = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	if X == cL {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104]))) = cM
	g = X
E:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(g+20))) = aW
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 4294967296
	if p < aW {
		goto F
	}
	aX = p & 3
	if aX == 0 {
		aa = g
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX<<2)+uint32(_consts[105])))
	aY = 0
	aZ = Fn5801(m, g, cP, aY)
	a = m.M
	if aZ == aY {
		goto e
	}
	aa = aZ
G:
	a0 = int32(uint32(p) >> 2)
	if a0 == 0 {
		i = aa
		q = c
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = a0
	k = aa
	ac = cQ + 6160
H:
	if ab&1 != 0 {
		goto I
	}
	K = k
J:
	a4 = int32(uint32(ab) >> 1)
	if a4 != 0 {
		ab = a4
		k = K
		ac = ac + 4
		goto H
	}
	if K == 0 {
		goto e
	}
	i = K
	q = c
b:
	bh = 16
	bi = i + bh
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	y = *(*int32)(unsafe.Add(a, uint32(bi+c1<<2)))
	c2 = base.B2i32(uint32(y) < 65536)
	if uint32(y) < 65536 {
		goto K
	}
	ah = 0
L:
	if uint32(y) < 65536 {
		goto M
	}
	r = y
N:
	c3 = base.B2i32(uint32(r) < 16777216)
	if uint32(r) < 16777216 {
		goto O
	}
	ai = ah
P:
	if uint32(r) < 16777216 {
		goto Q
	}
	s = r
R:
	c4 = base.B2i32(uint32(s) < 268435456)
	if uint32(s) < 268435456 {
		goto S
	}
	aj = ai
T:
	if uint32(s) < 268435456 {
		goto U
	}
	t = s
V:
	c5 = base.B2i32(uint32(t) < 1073741824)
	if uint32(t) < 1073741824 {
		goto W
	}
	ak = aj
X:
	if uint32(t) < 1073741824 {
		goto Y
	}
	al = t
Z:
	if uint32(al) < 1073741824 {
		goto aa
	}
	bj = ak + 1
ab:
	if al < 0 {
		goto ac
	}
	bk = bj
ad:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c6 = base.B2i32(z < A)
	if z < A {
		goto ae
	}
	L = z - A
af:
	bl = 0
	if bl < L {
		goto ag
	}
	bm = bl
ah:
	bn = (bk - bm + 28) & 31
	if z < A {
		goto ai
	}
	bo = 0
aj:
	bp = bn + bo
	if bp < 1 {
		f = q
		goto ak
	}
	bq = Fn5804(m, q, bp)
	a = m.M
	if bq == 0 {
		goto al
	}
	f = bq
ak:
	br = bn + L
	if br < 1 {
		b = i
		goto i
	}
	bs = Fn5804(m, i, br)
	a = m.M
	if bs != 0 {
		b = bs
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 8 <= bt {
		aD = f
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	bu = c7 + bt<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[106]))) = f
	d = -1
a:
	m.G0 = o + 16
	return d
t:
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	if 288 < uint32((S-v+-6224)>>3+4) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = S + 32
	T = S
an:
	*(*int64)(unsafe.Add(a, uint32(T+4))) = 8589934593
	e = T
	goto u
am:
	aH = Fn2579(m, 32)
	a = m.M
	if aH != 0 {
		T = aH
		goto an
	}
	J = 0
	goto C
v:
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cB | 1048576
	goto w
d:
	cH = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aR = cH
	goto A
f:
	Fn2582(m, aD)
	a = m.M
	d = -1
	goto a
D:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	if 288 < uint32((Y-x+-6224)>>3+4) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))) = Y + 32
	Z = Y
ap:
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = 8589934593
	g = Z
	goto E
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 8 <= aU {
		aD = c
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = cN + aU<<2
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106]))) = c
	d = -1
	goto a
ao:
	aT = Fn2579(m, 32)
	a = m.M
	if aT == 0 {
		goto aq
	}
	Z = aT
	goto ap
j:
	Fn2582(m, ch)
	a = m.M
	d = -1
	goto a
i:
	bz = 16
	bA = *(*int32)(unsafe.Add(a, uint32(f+bz)))
	bB = b + bz
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bA != am {
		goto ar
	}
	N = am << 2
as:
	bC = *(*int32)(unsafe.Add(a, uint32(f+N+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(bB+N)))
	if bC == bD {
		goto at
	}
	if uint32(bC) < uint32(bD) {
		goto k
	}
	aB = f
l:
	n = aB
	H = -1
g:
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb < 8 {
		goto au
	}
	Fn2582(m, n)
	a = m.M
av:
	if b == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cd < 8 {
		goto aw
	}
	Fn2582(m, b)
	a = m.M
m:
	aC = 0
	if aC < H {
		goto ax
	}
	cf = 0
	if base.B2i32(H == cf)&cI == cf {
		d = aC
		goto a
	}
ax:
	dy = *(*float64)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = ds & 2146435072
	cq = base.F64_reinterpret_i64(base.I64_extend_i32_u(cg+-54525952) << 32)
	if uint32(cg) < 112197632 {
		goto ay
	}
	cr = cq
az:
	dt = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if dt != 0 {
		goto aA
	}
	cs = cq
aB:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dy, cs)
	d = aC
	goto a
al:
	bx = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 8 <= bx {
		ch = i
		goto j
	}
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	by = db + bx<<2
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[106]))) = i
	d = -1
	goto a
n:
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 8 <= bv {
		ch = g
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = c9 + bv<<2
	da = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106]))) = g
	d = -1
	goto a
F:
	if -1 < p {
		i = g
		q = c
		goto b
	}
	a7 = 0
	a8 = a7 - p
	a9 = a8 & 3
	if a9 == a7 {
		ad = c
		goto aC
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[105])))
	ba = 0
	bb = Fn5801(m, c, cW, ba)
	a = m.M
	if bb == ba {
		goto n
	}
	ad = bb
aC:
	bc = a8 >> 2
	if bc == 0 {
		i = g
		q = ad
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = cX + 6160
	af = bc
	l = ad
aD:
	if af&1 != 0 {
		goto aE
	}
	ag = l
aF:
	bg = af >> 1
	if bg != 0 {
		ae = ae + 4
		af = bg
		l = ag
		goto aD
	}
	i = g
	q = ag
	goto b
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 8 <= a5 {
		aD = c
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = cU + a5<<2
	cV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[106]))) = c
	d = -1
	goto a
I:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = Fn5803(m, k, cR)
	a = m.M
	if k == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 < 8 {
		goto aG
	}
	Fn2582(m, k)
	a = m.M
o:
	if a1 == 0 {
		goto e
	}
	K = a1
	goto J
aG:
	cS = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = cS + a2<<2
	cT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[106]))) = k
	goto o
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	bd = Fn5803(m, l, cY)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be < 8 {
		goto aH
	}
	Fn2582(m, l)
	a = m.M
aI:
	if bd == 0 {
		goto n
	}
	ag = bd
	goto aF
aH:
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = cZ + be<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106]))) = l
	goto aI
K:
	ah = bh
	goto L
M:
	r = y << 16
	goto N
O:
	ai = ah | 8
	goto P
Q:
	s = r << 8
	goto R
S:
	aj = ai | 4
	goto T
U:
	t = s << 4
	goto V
W:
	ak = aj | 2
	goto X
Y:
	al = t << 2
	goto Z
aa:
	bj = 1073741824
	goto ab
ac:
	bk = ak
	goto ad
ae:
	L = z
	goto af
ag:
	bm = L
	goto ah
ai:
	bo = A
	goto aj
k:
	bG = 1
	if bG < I {
		goto aJ
	}
	bH = bG
aK:
	B = 0
	bI = f
aL:
	h = Fn5801(m, bI, 10, 0)
	a = m.M
	if h != 0 {
		goto aM
	}
	an = -1
	if b == 0 {
		d = an
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bJ < 8 {
		goto aN
	}
	Fn2582(m, b)
	a = m.M
	d = an
	goto a
ar:
	bF = -1
	if bF < bA-am {
		n = f
		H = bF
		goto g
	}
	goto k
at:
	bE = N + -4
	if uint32(f+20) < uint32(f+bE+20) {
		N = bE
		goto as
	}
	aB = f
	goto l
aJ:
	bH = I
	goto aK
aO:
	aB = h
	goto l
aM:
	ao = B + 1
	if B < cw {
		goto aP
	}
	bL = ao
aQ:
	df = int32(*(*int8)(unsafe.Add(a, uint32(l1+bL))))
	bM = 16
	bN = *(*int32)(unsafe.Add(a, uint32(h+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+bM)))
	if bN < bO {
		G = 0
		goto c
	}
	bP = 20
	j = h + bP
	C = bO + -1
	bQ = C << 2
	ap = j + bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b + bP
	ar = aq + bQ
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	bS = dg + 1
	O = base.I32_div_u_s(bR, bS)
	if uint32(bR) < uint32(bS) {
		E = bN
		F = C
		goto p
	}
	ci = 0
	P = j
	as = aq
	cj = ci
	ck = ci
aR:
	du = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	cl = dv*base.I64_extend_i32_u(O) + ck
	cm = du - (cj + cl&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(cm)
	bT = 4
	cn = 32
	bU = as + bT
	if uint32(bU) <= uint32(ar) {
		P = P + bT
		as = bU
		cj = int64(uint64(cm)>>(uint(cn)%64)) & 1
		ck = int64(uint64(cl) >> (uint(cn) % 64))
		goto aR
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dh == 0 {
		goto aS
	}
	di = *(*int32)(unsafe.Add(a, uint32(h+16)))
	E = di
	F = C
p:
	bY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if E != bY {
		goto aT
	}
	bZ = E << 2
	b0 = j + bZ
	av = bZ + b + 16
aU:
	aw = b0 + -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b1 == b2 {
		goto aV
	}
	if uint32(b2) <= uint32(b1) {
		goto h
	}
	G = O
c:
	ca = df - G + -48
	if ca != 0 {
		n = h
		H = ca
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if dm != 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dn != 1 {
		goto q
	}
	n = h
	H = base.B2i32(B+1 < I)
	goto g
aN:
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = dd + bJ<<2
	de = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[106]))) = b
	d = an
	goto a
aP:
	bL = B
	goto aQ
aS:
	bV = ap + -4
	if uint32(j) < uint32(bV) {
		goto aW
	}
	D = C
r:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = D
	E = D
	F = D
	goto p
aW:
	at = C
	au = bV
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if dj != 0 {
		D = at
		goto r
	}
	bW = at + -1
	bX = au + -4
	if uint32(j) < uint32(bX) {
		at = bW
		au = bX
		goto aX
	}
	D = bW
	goto r
h:
	Q = j
	ax = aq
	co = 0
aY:
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	cp = dw - (co + dx)
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(cp)
	b3 = 4
	b4 = ax + b3
	if uint32(b4) <= uint32(ar) {
		Q = Q + b3
		ax = b4
		co = int64(uint64(cp)>>32) & 1
		goto aY
	}
	b5 = O + 1
	b6 = j + F<<2
	dk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dk != 0 {
		G = b5
		goto c
	}
	b7 = b6 + -4
	if uint32(b7) <= uint32(j) {
		aA = F
		goto s
	}
	ay = b7
	az = F
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dl != 0 {
		aA = az
		goto s
	}
	b8 = az + -1
	b9 = ay + -4
	if uint32(j) < uint32(b9) {
		ay = b9
		az = b8
		goto aZ
	}
	aA = b8
s:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aA
	G = b5
	goto c
aT:
	if E-bY < 0 {
		G = O
		goto c
	}
	goto h
aV:
	if uint32(j) < uint32(aw) {
		b0 = aw
		av = av + -4
		goto aU
	}
	goto h
q:
	if bH != ao {
		B = ao
		bI = h
		goto aL
	}
	goto aO
au:
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = do + cb<<2
	dp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106]))) = n
	goto av
aw:
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = dq + cd<<2
	dr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[106]))) = b
	goto m
ay:
	cr = float64(4.008336720017946e-292)
	goto az
aA:
	cs = cr
	goto aB
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, by, b, bz, au, v, av, S, T, bA, bB, bC, h, bD, bE, bF int32
	var D, bG, aw, ax, ay, az, bH, U, V, aA, bI, E, aB, aC, bJ, aD int32
	var F, aE, aF, aG, bK, aH, bL, aI, k, f, W, aJ, bM, bN, bO, bP int32
	var l, aK, n, s, G, X, w, aL, aM, Y, aN, bQ, bR, bS, Z, bT int32
	var aO, aP, aQ, bU, aR, aS, bV, aT, H, aa, bW, I, bX, aU, aV, bY int32
	var bZ, b0, b1, b2, x, ab, b3, aW, aX, aY, aZ, a0, c, ac, ad, b4 int32
	var b5, b6, b7, o, a1, b8, a2, a3, a4, t, b9, a5, ae, af, a6, ag int32
	var a7, a8, ca, ah, J, p, ai, aj, cb, ak, i, a9, cc, y, cd, ba int32
	var ce, al, cf, cg, bb, am, bc, bd, ch, an, ci, cj, K, ck, cl, be int32
	var cm, bf, cn, j, ao, co, cp, L, cq, cr, cs, N, bg, bh, e, bi int32
	var ct, cu, g, O, cv, cw, cx, cy, cz, q, bj, cA, bk, z, ap, r int32
	var bl, P, bm, bn, Q, cB, cC, bo, aq, cD, cE, bp, ar, cF, cG, cH int32
	var bq, br, bs, as, bt, bu, cI, cJ, d, R, cK, bv, bw, A, u, cL int32
	var bx, B, cM int32
	var C int64
	_, _, _, _, _, _, _, _, _ = bM, bV, b1, cj, cl, cp, cr, cK, cL
	at = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	if l3 == at {
		au = at
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	au = bz
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(l2+-1) < 2 {
		S = l1
		goto E
	}
n:
	v = 0
	av = Fn4625(m, l1, l2, v, l3, 19854284, 1, 2, v, v, b+84)
	a = m.M
	if av == v {
		B = v
		goto d
	}
	S = av
E:
	T = 0
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = Fn524(m, bA, b+40, T)
	a = m.M
	if bB != 0 {
		B = T
		goto d
	}
	if au+l2 == 1 {
		k = -1
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S+4)))
	h = Fn509(m, bC)
	a = m.M
	if h == 0 {
		goto F
	}
	if h != 0 {
		goto G
	}
	Fn4503(m, 16937622, 714)
	a = m.M
p:
	aD = -1
H:
	F = aD
q:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto r
	}
	Fn2323(m, h)
	a = m.M
r:
	if F != -1 {
		k = F
		goto o
	}
F:
	aG = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aH == aG {
		aI = aG
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = bL
I:
	if aI != 0 {
		B = T
		goto d
	}
	k = -1
o:
	f = l0 + 68
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if W != 0 {
		goto J
	}
	aJ = 1
K:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aJ)
	if W != 0 {
		bM = Fn5057(m, f, -1, 1)
		a = m.M
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+89))))
	if bN == 0 {
		goto L
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn4467(m, bP, 16930838)
	a = m.M
	d = bO
a:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cK = base.B2i32(R == 1)
	if R == 1 {
		goto M
	}
	bv = R
N:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bv)
	if R == 1 {
		B = d
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bw&1 == 0 {
		goto s
	}
	A = bw
O:
	if A&2 == 0 {
		goto P
	}
	Fn5157(m, f, 1905, f)
	a = m.M
Q:
	B = d
d:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cM == 0 {
		goto R
	}
	Fn519(m, b+40)
	a = m.M
R:
	m.G0 = b + 96
	return B
G:
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4467(m, bF, 16928100)
		a = m.M
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if !(15 < uint32(D)) {
		bG = *(*int32)(unsafe.Add(a, uint32(h+12)))
		F = bG * (1 - D&3)
		goto q
	}
	aw = 3
	ax = int32(uint32(D) >> (uint(aw) % 32))
	ay = D & aw
	az = ax<<2 + h
	bH = *(*int32)(unsafe.Add(a, uint32(az+8)))
	U = bH
	V = az + 4
	aA = ax + -1
S:
	if 3 < uint32(U) {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	E = bI | U<<30
	aB = aA + -1
	if 0 < aB {
		U = E
		V = V + -4
		aA = aB
		goto S
	}
	if E < 0 {
		goto T
	}
	F = E * (1 - ay)
	goto q
g:
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bJ, 16800745)
	a = m.M
	goto p
T:
	if uint32(ay) < 2 {
		goto g
	}
	aC = -2147483648
	if E == aC {
		aD = aC
		goto H
	}
	goto g
J:
	aJ = W
	goto K
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	aL = G + X - (s + w)
	if uint32(l) <= uint32(X-w) {
		goto V
	}
	aM = X + l - aL
	Y = Fn2581(m, G, aM)
	a = m.M
	if Y != 0 {
		goto W
	}
	aN = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, bR, bQ, aN)
	a = m.M
	d = aN
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aR = 16777216
	if uint32(k) < uint32(aR) {
		goto X
	}
	aS = aR
Y:
	bV = base.B2i32(2147483646 < uint32(k))
	if 2147483646 < uint32(k) {
		goto Z
	}
	aT = aS
aa:
	if 2147483646 < uint32(k) {
		goto ab
	}
	H = k
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = m.G0
	I = bW - 16
	m.G0 = I
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if bX&2 != 0 {
		goto ad
	}
	aV = 16893528
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[35]))
	b1 = Fn4454(m, b0, aV, I)
	a = m.M
	x = bZ
af:
	m.G0 = I + 16
	ab = l0 + 84
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	aW = l0 + 24
	aX = l0 + 20
	aY = aT
	aZ = b3
	a0 = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aZ
	c = aY
	ac = a0
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad != 0 {
		goto ai
	}
	if -1 < c {
		goto aj
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, b5, 16883995)
	a = m.M
	t = b4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		ah = t
		J = 0
		p = c
		goto i
	}
u:
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, cs, 16861916)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	if bh != 0 {
		goto w
	}
	Fn2323(m, N)
	a = m.M
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e != 0 {
		goto ak
	}
v:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	d = bi
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	goto t
x:
	if l == 0 {
		goto al
	}
	base.MemoryCopy(m, aO+aP, aK, l)
al:
	aQ = l0 + 84
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + l
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z
	bT = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	aO = Z
	aP = bT
	goto x
V:
	if uint32(aL) < uint32(l) {
		goto am
	}
	aO = s
	aP = w
	goto x
W:
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = aM
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = Y
	Z = Y + (s - G)
	goto y
am:
	if w == 0 {
		goto an
	}
	base.MemoryCopy(m, G, s, w)
an:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Z = bS
	goto y
X:
	aS = k
	goto Y
Z:
	aT = 16384
	goto aa
ab:
	H = 2147483647
	goto ac
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	x = b2
	goto af
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(aa+448)))
	if aU != 0 {
		goto ao
	}
	aV = 16899772
	goto ae
ak:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0+89))))
	if ct == 0 {
		goto ap
	}
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+90))) = uint8(cu)
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if g < 1 {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < g {
		goto aq
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, cw, 16883995)
	a = m.M
	r = cv
c:
	if r == 0 {
		goto z
	}
	bl = l0 + 72
	P = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = r
	if P == 0 {
		d = e
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		d = e
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		d = e
		goto a
	}
	Fn2323(m, P)
	a = m.M
	d = e
	goto a
ar:
	be = 32
	cm = *(*int32)(unsafe.Add(a, uint32(l0+be)))
	bf = 16939325
	cn = m.G0
	j = cn - be
	m.G0 = j
	if i == -6 {
		goto as
	}
	ao = cm
at:
	if ao != 0 {
		L = ao
		goto e
	}
	switch i + 5 {
	case 0:
		L = 16868017
		goto e
	default:
	case 2:
		goto au
	case 3:
		goto av
	}
	co = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	cp = Fn4454(m, co, 16834682, j)
	a = m.M
aw:
	m.G0 = j + 32
	goto b
ax:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if y == -6 {
		goto ay
	}
	an = ch
az:
	if an != 0 {
		K = an
		goto f
	}
	switch y + 5 {
	case 0:
		K = 16868017
		goto f
	default:
	case 2:
		goto aA
	case 3:
		goto aB
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16862867
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	cj = Fn4454(m, ci, 16834682, b)
	a = m.M
	goto b
A:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = ce + ba
	al = b + 92
	cf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bb = Fn816(m, al, cf-cg+-16)
	a = m.M
	if -1 < bb {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bd
	if bd != 0 {
		goto j
	}
	Fn2323(m, am)
	a = m.M
j:
	if bb != 0 {
		goto b
	}
	goto w
aC:
	cc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0+88))) = uint16(cc)
	y = Fn8724(m, n)
	a = m.M
	if y != 0 {
		goto ax
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	ba = cd
	goto A
aD:
	switch i + 5 {
	case 0, 5:
		ba = 0
		goto A
	default:
		goto ar
	}
k:
	if i == 1 {
		goto aC
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a9 != 0 {
		aY = ak
		aZ = a9
		a0 = i
		goto ag
	}
	goto aD
aE:
	ak = p
	i = aj
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(aW))) = p - J
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah + J + 16
	switch p + 2 {
	case 0:
		ak = p
		i = ac
		goto k
	case 1:
		goto u
	default:
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, ai)
	a = m.M
	aj = Fn8722(m, n, 2)
	a = m.M
	if ai != 0 {
		goto aF
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	a5 = b9 - ad + -16
	if c == a5 {
		goto aG
	}
	ah = ad
	J = a5
	p = c
	goto i
aj:
	if c == 0 {
		t = 19690960
		goto h
	}
	if !(uint32(c) < 2147483631) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, b7, 16905618)
		a = m.M
		t = b6
		goto h
	}
	o = Fn2589(m, c+17)
	a = m.M
	if o == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19575216
	a1 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < a1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = a1 + 1
aI:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = c
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c+16))) = uint8(b8)
	a3 = o
aJ:
	a4 = a3
aK:
	t = a4
	goto h
aH:
	a2 = Fn4493(m)
	a = m.M
	if a2 != 0 {
		a3 = a2
		goto aJ
	}
	a4 = 0
	goto aK
aG:
	if c == H {
		ak = -2
		i = ac
		goto k
	}
	ae = b + 92
	if int32(uint32(H)>>1) < c {
		goto aL
	}
	af = c << 1
aM:
	a6 = Fn816(m, ae, af)
	a = m.M
	if -1 < a6 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	if a8 != 0 {
		goto l
	}
	Fn2323(m, ag)
	a = m.M
l:
	if a6 < 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ah = ca
	J = c
	p = af
	goto i
aL:
	af = H
	goto aM
aN:
	if aj == 2 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cb == 0 {
		c = p
		ac = aj
		goto ah
	}
	goto aE
aF:
	Fn5299(m, ai)
	a = m.M
	goto aN
f:
	ck = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16862867
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	cl = Fn4454(m, ck, 16830555, b+16)
	a = m.M
	goto b
ay:
	an = 16875404
	goto az
aB:
	K = 16890529
	goto f
aA:
	K = 16939073
	goto f
e:
	cq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	cr = Fn4454(m, cq, 16830555, j+16)
	a = m.M
	goto aw
as:
	ao = 16875404
	goto at
av:
	L = 16890529
	goto e
au:
	L = 16939073
	goto e
B:
	bu = l0 + 8
	if as == 0 {
		goto aO
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	base.MemoryCopy(m, bt, cI, as)
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cJ
	d = e
	goto a
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = bs
	as = bs
	bt = ar
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto C
	}
	Fn2323(m, e)
	a = m.M
C:
	d = 0
	goto a
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if Q != 0 {
		goto aQ
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+90))) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	d = e
	goto a
aq:
	if O == 0 {
		goto aR
	}
	if g == 1 {
		cx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		r = cx*24 + 19690980
		goto c
	}
aR:
	if g == 0 {
		r = 19690960
		goto c
	}
	if !(uint32(g) < 2147483631) {
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, cz, 16905618)
		a = m.M
		r = cy
		goto c
	}
	q = Fn2589(m, g+17)
	a = m.M
	if q == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	bj = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bj + 1
aT:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = g
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(q+g+16))) = uint8(cA)
	z = q
aU:
	if O == 0 {
		ap = z
		goto m
	}
	if g == 0 {
		ap = z
		goto m
	}
	base.MemoryCopy(m, z+16, O, g)
	r = z
	goto c
m:
	r = ap
	goto c
aS:
	bk = Fn4493(m)
	a = m.M
	if bk != 0 {
		z = bk
		goto aU
	}
	ap = 0
	goto m
aQ:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+90))) = uint8(cC)
	if s != 0 {
		d = e
		goto a
	}
	bo = l0 + 76
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aq == 0 {
		bp = Q
		goto aV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if Q <= cD {
		as = Q
		bt = aq
		goto B
	}
	Fn2582(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bp = cE
aV:
	ar = Fn2579(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo))) = ar
	if ar != 0 {
		goto aP
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, cH, cG, cF)
	a = m.M
	goto z
M:
	bv = 0
	goto N
s:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	goto s
P:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cL = base.B2i32(u == A&255)
	if u == A&255 {
		goto aX
	}
	bx = u
aY:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bx)
	if u == A&255 {
		goto Q
	}
	if u&1 != 0 {
		A = u
		goto O
	}
	goto aW
aX:
	bx = 0
	goto aY
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cS, b, D, aN, cT, E, cU, U, cV, aO, aP, V, aQ, aR, cW, W int32
	var cX, aS, cY, cZ, c0, c1, X, c2, c3, aT, c4, aU, aV, c5, F, r int32
	var aW, c6, Y, aX, aY, c7, c8, c9, da, aZ, db, dc, dd, v, a0, a1 int32
	var n, a2, de, a3, df, a4, dg, dh, G, a5, a6, H, a7, di, Z, dj int32
	var aa, a8, a9, dk, ba, dl, dm, bb, ab, s, I, ac, o, ad, bc, bd int32
	var J, ae, af, t, K, dn, do, p, ag, L, ah, ai, be, bf, bg, aj int32
	var bh, dp, bi, ak, al, bj, am, N, bk, dq, O, dr, an, ds, bl, bm int32
	var ao, bn, bo, dt, ap, du, bp, dv, dw, dx, dy, aq, dz, dA, bq, ar int32
	var P, as, br, q, bs, bt, dB, at, g, bu, bv, bw, bx, dC, by, h int32
	var dD, bz, bA, bB, dE, dF, bC, bD, bE, bF, au, bG, dG, bH, dH, av int32
	var bI, bJ, bK, dI, dJ, dK, dL, dM, w, bL, bM, dN, dO, dP, dQ, x int32
	var dR, Q, y, dS, bN, dT, bO, bP, z, bQ, dU, dV, dW, dX, R, dY int32
	var dZ, aw, ax, ay, az, d0, bR, bS, bT, bU, bV, bW, c, f, d, i int32
	var d1, d2, bX, d3, bY, bZ, b0, d4, d5, j, d6, d7, d8, d9, ea, eb int32
	var ec, b1, ed, b2, b3, b4, ee, b5, aA, b6, ef, b7, eg, A, b8, eh int32
	var k, ei, ej, ek, el, em, en, eo, b9, ep, ca, cb, cc, eq, cd, aB int32
	var ce, er, cf, es, B, et, eu, cg, ch, ci, ev, aC, cj, ck, ew, ex int32
	var ey, aD, cl, cm, aE, aF, cn, u, aG, aH, co, cp, cq, cr, cs, aI int32
	var ct, ez, cu, cv, aJ, S, cw, cx, eA, cy, l, eB, eC, eD, eE, eF int32
	var eG, eH, cz, eI, cA, cB, cC, eJ, cD, aK, cE, eK, cF, eL, C, eM int32
	var eN, cG, cH, cI, T, aL, cJ, cK, cL, cM, eO, eP, eQ, eR, cN, eS int32
	var eT, eU, cO, aM, cP, cQ, cR, eV, eW, e int32
	_, _, _, _, _, _, _, _, _ = c1, dd, dy, dQ, eg, es, eL, eN, eO
	cS = m.G0
	b = cS - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = 19857096
	cT = m.G0
	E = cT - 16
	m.G0 = E
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if cU&2 == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if U == 0 {
		goto Q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if cV == aN {
		X = U
		goto o
	}
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(D+172)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if aP < 2 {
		goto n
	}
	V = aO + 20
	aQ = aP + -1
R:
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aR+85))))
	if cW&2 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(aR+448)))
	if W == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if cX == aN {
		X = W
		goto o
	}
p:
	aS = aQ + -1
	if aS != 0 {
		V = V + 4
		aQ = aS
		goto R
	}
n:
	cY = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[35]))
	c1 = Fn4454(m, c0, 16899538, E)
	a = m.M
	X = cZ
o:
	m.G0 = E + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(c3+48)))
	if aT != 0 {
		goto S
	}
	aU = 0
T:
	if aU == 0 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, _consts[110]))
	c5 = m.G0
	F = c5 - 16
	m.G0 = F
	r = Fn509(m, l1)
	a = m.M
	if r != 0 {
		goto V
	}
	n = -1
i:
	m.G0 = F + 16
	if n != -1 {
		goto W
	}
	a2 = 0
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if a3 == a2 {
		a4 = a2
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = df
X:
	if a4 != 0 {
		e = -1
		goto a
	}
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bP = bO + n
	if bP < 0 {
		goto Z
	}
	z = bP
	bQ = bO
aa:
	if z < bQ {
		goto ab
	}
Z:
	dU = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, dU, 16906078)
	a = m.M
	e = -1
a:
	m.G0 = b + 32
	return e
b:
	if f == 0 {
		goto ac
	}
	if f == d {
		goto q
	}
ac:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d1 < 1 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4467(m, d2, 16809213)
	a = m.M
	e = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	c = bT
	f = bU
	d = bV
	i = bW
	goto b
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR <= d0 {
		c = aw
		f = ax
		d = ay
		i = az
		goto b
	}
	bS = bR
	bT = aw
	bU = ax
	bV = ay
	bW = az
	goto r
ab:
	if l2 == 0 {
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, l2)
	a = m.M
	e = dX
	goto a
U:
	dh = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dh != 19636064 {
		goto ae
	}
	G = -1
	a5 = b + 28
	a6 = b + 24
	H = b + 20
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if a7 != 19619644 {
		goto af
	}
	aa = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	a8 = aa
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a9 != 19619644 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a8 >> 31 & 2147483647
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ba != 19619644 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dl>>31 ^ 2147483647
al:
	ab = 0
t:
	if ab < 0 {
		e = G
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = b + 28
	ac = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < ad {
		goto am
	}
	bc = ad + s
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if -1 < bc {
		goto u
	}
	bd = o >> 31
an:
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
u:
	J = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < J {
		goto ao
	}
	ae = J + s
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if -1 < ae {
		t = ae
		goto v
	}
	af = o >> 31
ap:
	*(*int32)(unsafe.Add(a, uint32(ac))) = af
	t = af
v:
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < o {
		goto aq
	}
	if t < K {
		goto ar
	}
	p = 0
j:
	if l2 == 0 {
		x = 0
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ag == L {
		goto as
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if ah != 0 {
		goto at
	}
	ai = ag
au:
	if ai != L {
		goto av
	}
	al = 1
x:
	if al == 0 {
		goto aw
	}
as:
	bj = l2 + 8
	am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if l0 != l2 {
		goto ax
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bk = 19857096
	dq = m.G0
	O = dq - 16
	m.G0 = O
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	if dr&2 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(N+448)))
	if an == 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if ds == bk {
		aq = an
		goto z
	}
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(N+172)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if bm < 2 {
		goto y
	}
	ao = bl + 20
	bn = bm + -1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bo+85))))
	if dt&2 == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bo+448)))
	if ap == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap+44)))
	if du == bk {
		aq = ap
		goto z
	}
A:
	bp = bn + -1
	if bp != 0 {
		ao = ao + 4
		bn = bp
		goto az
	}
y:
	dv = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[35]))
	dy = Fn4454(m, dx, 16899538, O)
	a = m.M
	aq = dw
z:
	m.G0 = O + 16
	dz = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bq = 0
	if bq < am {
		goto aA
	}
	ar = bq
aB:
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ar < P {
		goto aC
	}
	as = P
aD:
	br = P & (P >> 31)
	q = as - br
	bs = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if -1 < q {
		goto aE
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	h = 0
B:
	if h == 0 {
		e = G
		goto a
	}
	if as < 1 {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bz = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	bA = bz * q
	if bA == 0 {
		goto C
	}
	bB = 12
	dE = *(*int32)(unsafe.Add(a, uint32(h+bB)))
	dF = *(*int32)(unsafe.Add(a, uint32(l2+bB)))
	base.MemoryCopy(m, dE, dF+bz*br, bA)
C:
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+3836)))
	bE = bD + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = h + -8
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = h + -4
	dG = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | dG&3
	bH = bC + 3824
	dH = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dH + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE))) = au
	av = Fn6074(m, l0, l1, h)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		e = av
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		e = av
		goto a
	}
	Fn2323(m, h)
	a = m.M
	e = av
	goto a
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(aT+132)))
	aU = base.B2i32(c4 != 0)
	goto T
W:
	if n < 0 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = n
	bQ = dg
	goto aa
V:
	aW = Fn1792(m, r)
	a = m.M
	if aW != -1 {
		v = aW
		goto D
	}
	c6 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if aX == c6 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if aY == 0 {
		goto c
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	c9 = Fn4470(m, aY, c8)
	a = m.M
	if c9 == c7 {
		goto c
	}
	Fn4460(m, Y)
	a = m.M
	if aV != 0 {
		goto aF
	}
	da = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if da&3 == 2 {
		goto aG
	}
	aZ = 2147483647
aH:
	v = aZ
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		n = v
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		n = v
		goto i
	}
	Fn2323(m, r)
	a = m.M
	n = v
	goto i
c:
	v = -1
	goto D
aF:
	db = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	dd = Fn4459(m, Y, aV, 16846570, F)
	a = m.M
	goto c
aG:
	aZ = -2147483648
	goto aH
ae:
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, dT, 16809095)
	a = m.M
	e = -1
	goto a
E:
	ab = bb
	goto t
af:
	di = Fn4095(m, a7, H)
	a = m.M
	if di == 0 {
		bb = -1
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z == -2147483648 {
		aa = -2147483647
		goto ag
	}
	if Z != 0 {
		a8 = Z
		goto ah
	}
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dj, 16851345)
	a = m.M
	ab = -1
	goto t
F:
	bb = -1
	goto E
ai:
	dk = Fn4095(m, a9, a5)
	a = m.M
	if dk == 0 {
		goto F
	}
	goto aj
ak:
	dm = Fn4095(m, ba, a6)
	a = m.M
	if dm != 0 {
		goto al
	}
	goto F
am:
	if ad < s {
		goto u
	}
	bd = o>>31 + s
	goto an
ao:
	if J < s {
		t = J
		goto v
	}
	af = o>>31 + s
	goto ap
aq:
	if K < t {
		goto aI
	}
	p = 0
	goto j
ar:
	dn = base.I32_div_s(K+(t^-1), 0-o)
	p = dn + 1
	goto j
aI:
	do = base.I32_div_s(t+(K^-1), o)
	p = do + 1
	goto j
w:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 1 <= y {
		aw = Q
		ax = x
		ay = p
		az = y
		goto s
	}
	if y <= -1 {
		goto aJ
	}
	c = Q
	f = x
	d = p
	i = 0
	goto b
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int32)(unsafe.Add(a, _consts[35]))
	dQ = Fn4454(m, dP, 16913179, b+16)
	a = m.M
	e = G
	goto a
k:
	al = ak
	goto x
at:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if bg < 1 {
		ak = bf
		goto k
	}
	aj = ah + 16
	bh = bg
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dp == L {
		goto aL
	}
	bi = bh + -1
	if bi == 0 {
		ak = bf
		goto k
	}
	aj = aj + 4
	bh = bi
	goto aK
aM:
	ak = base.B2i32(L == 19638760)
	goto k
av:
	be = *(*int32)(unsafe.Add(a, uint32(ai+128)))
	if be != 0 {
		ai = be
		goto au
	}
	goto aM
aL:
	al = 1
	goto x
ax:
	bK = 20
	dI = *(*int32)(unsafe.Add(a, uint32(l2+bK)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+bK)))
	if dI == dJ {
		x = am
		goto w
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[35]))
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn3310(m, 16861263)
	a = m.M
	if w == dK {
		goto l
	}
	Fn4458(m, dM, dL, w)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	e = G
	goto a
aA:
	ar = am
	goto aB
aC:
	as = ar
	goto aD
aE:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	dB = base.I32_div_s(int32(2147483647), bt)
	if dB < q {
		goto d
	}
	at = 0
	g = Fn2863(m, dA, at)
	a = m.M
	if g == at {
		by = at
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = q
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bs
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	if q != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	h = g
	goto B
G:
	h = by
	goto B
d:
	dC = Fn4493(m)
	a = m.M
	by = dC
	goto G
aN:
	bu = bt * q
	if -1 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
	goto d
aP:
	bv = Fn2579(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bv
	if bv != 0 {
		goto aO
	}
	goto aQ
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dS <= bN {
		c = Q
		f = x
		d = p
		i = y
		goto b
	}
	bS = bN
	bT = Q
	bU = x
	bV = p
	bW = y
	goto r
ad:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z + R
	dY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	aw = dZ
	ax = 0
	ay = R
	az = R
	goto s
q:
	if i != 1 {
		goto aR
	}
	if d <= f {
		goto aS
	}
	bX = l0 + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = (d3 - bY) * c
	if bZ == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, b0+(d4+f)*c, b0+bY*c, bZ)
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	j = f - d + d5
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d6 < 1 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == d7 {
		goto H
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4467(m, d8, 16809213)
	a = m.M
	A = -1
e:
	if 0 <= A {
		goto f
	}
	e = -1
	goto a
aR:
	if f != 0 {
		goto aU
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i <= -1 {
		goto aV
	}
	aE = aD
	aF = i
aW:
	if d < 1 {
		cu = aE
		cv = aF
		goto aX
	}
	cn = 0
	u = aE
	aG = cn
	aH = aF
aY:
	co = -1
	cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aH+u) < uint32(cp) {
		goto aZ
	}
	cq = cp + (u ^ co)
a0:
	cr = cq * c
	if cr == 0 {
		goto a1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, cs+(u+aG)*c, cs+(u+1)*c, cr)
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = aG + -1
	if cn-d != ct {
		u = aI + u
		aG = ct
		aH = aI
		goto aY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = ez
	cv = aI
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cv*d + cu
	if uint32(aJ) <= uint32(S) {
		cy = aJ
		goto a2
	}
	cw = (aJ - S) * c
	if cw == 0 {
		goto a3
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, cx+(S-d)*c, cx+S*c, cw)
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cy = eA
a2:
	l = cy - d
	eB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if eB < 1 {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == eC {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4467(m, eD, 16809213)
	a = m.M
	C = -1
g:
	e = C
	goto a
f:
	aC = 0
	if f < 1 {
		e = aC
		goto a
	}
	cj = c * f
	if cj == 0 {
		e = aC
		goto a
	}
	ck = 12
	ew = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(l2+ck)))
	base.MemoryCopy(m, ew+ex*c, ey, cj)
	e = aC
	goto a
aS:
	if f <= d {
		goto f
	}
	b8 = l0 + 8
	eh = *(*int32)(unsafe.Add(a, uint32(b8)))
	k = f - d + eh
	ei = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ei < 1 {
		goto J
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == ej {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4467(m, ek, 16809213)
	a = m.M
	B = -1
h:
	if 0 <= B {
		goto a4
	}
	e = -1
	goto a
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d9 < j {
		goto K
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+16 <= ea {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eb != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = j
		A = 0
		goto e
	}
K:
	if j == 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, ec)
		a = m.M
		b1 = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = b1
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		A = b1
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b2 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(ed+b2)))
	b4 = 7
	ee = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 < ee {
		goto a5
	}
	b5 = 3
a6:
	aA = j>>(uint(b2)%32) + j + b5
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b3)*base.I64_extend_i32_u(aA))>>32)) != 0 {
		goto L
	}
	b6 = aA * b3
	if b6 < 0 {
		goto L
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b7 = Fn2581(m, ef, b6)
	a = m.M
	if b7 != 0 {
		goto a7
	}
L:
	eg = Fn4493(m)
	a = m.M
	A = -1
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b7
	A = 0
	goto e
a5:
	b5 = b4
	goto a6
a4:
	et = *(*int32)(unsafe.Add(a, uint32(b8)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = eu + f
	ch = (et - cg) * c
	if ch == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ci+cg*c, ci+ev*c, ch)
	goto f
J:
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if el < k {
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+16 <= em {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if en != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
		B = 0
		goto h
	}
M:
	if k == 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, eo)
		a = m.M
		b9 = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = b9
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		B = b9
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ca = 4
	cb = *(*int32)(unsafe.Add(a, uint32(ep+ca)))
	cc = 7
	eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cc < eq {
		goto a8
	}
	cd = 3
a9:
	aB = k>>(uint(ca)%32) + k + cd
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cb)*base.I64_extend_i32_u(aB))>>32)) != 0 {
		goto N
	}
	ce = aB * cb
	if ce < 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cf = Fn2581(m, er, ce)
	a = m.M
	if cf != 0 {
		goto ba
	}
N:
	es = Fn4493(m)
	a = m.M
	B = -1
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cf
	B = 0
	goto h
a8:
	cd = cc
	goto a9
aU:
	if f == d {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	eM = *(*int32)(unsafe.Add(a, _consts[3]))
	eN = Fn4454(m, eM, 16919075, b)
	a = m.M
	e = -1
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD + 1
	cl = 0 - i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	cm = aD + i*(d+-1)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	aE = cm
	aF = cl
	goto aW
aZ:
	cq = aH + co
	goto a0
I:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if eE < l {
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+16 <= eF {
		goto O
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eG != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
		C = 0
		goto g
	}
O:
	if l == 0 {
		eH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, eH)
		a = m.M
		cz = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = cz
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		C = cz
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(eI+cA)))
	cC = 7
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cC < eJ {
		goto bc
	}
	cD = 3
bd:
	aK = l>>(uint(cA)%32) + l + cD
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cB)*base.I64_extend_i32_u(aK))>>32)) != 0 {
		goto P
	}
	cE = aK * cB
	if cE < 0 {
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cF = Fn2581(m, eK, cE)
	a = m.M
	if cF != 0 {
		goto be
	}
P:
	eL = Fn4493(m)
	a = m.M
	C = -1
	goto g
be:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aK
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cF
	C = 0
	goto g
bc:
	cD = cC
	goto bd
bb:
	if d < 1 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 1 {
		cP = cG
		cQ = 0
		goto bf
	}
	cH = 1
	cI = 0
	T = cI
	aL = cG
	cJ = cI
bg:
	cK = 12
	cL = l0 + cK
	cM = l2 + cK
	eO = base.B2i32(c == 0)
	if c == 0 {
		goto bh
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cL)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	base.MemoryCopy(m, eP+aL*c, eQ+T, c)
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cN = eR + aL
	if c == 0 {
		goto bi
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	base.MemoryCopy(m, eS+cN*c, eT+c+T, c)
bi:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = eU + cN
	aM = cJ + 2
	if d&2147483646 != aM {
		T = T + c<<(uint(cH)%32)
		aL = cO
		cJ = aM
		goto bg
	}
	if d&cH == 0 {
		goto m
	}
	cP = cO
	cQ = aM
bf:
	if c == 0 {
		goto m
	}
	cR = 12
	eV = *(*int32)(unsafe.Add(a, uint32(l0+cR)))
	eW = *(*int32)(unsafe.Add(a, uint32(l2+cR)))
	base.MemoryCopy(m, eV+cP*c, eW+cQ*c, c)
m:
	e = 0
	goto a
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b6, e, d, b7, b8, at, au, av, b9, aw, ca, ax, ay, az, cb, f int32
	var cc, cd, aA, aB, aC, A, l, ce, cf, aD, aE, T, cg, ch, ci, cj int32
	var ck, cl, aF, aG, cm, aH, cn, aI, aJ, aK, co, g, cp, cq, aL, aM int32
	var aN, B, n, cr, cs, aO, aP, U, ct, C, s, aQ, cu, cv, cw, cx int32
	var D, aR, cy, V, cz, cA, aS, W, X, t, aT, cB, cC, cD, cE, E int32
	var aU, cF, Y, cG, cH, cI, aV, Z, u, aW, cJ, cK, cL, cM, F, aX int32
	var cN, aa, cO, cP, cQ, aY, ab, aZ, a0, a1, a2, a3, cR, a4, cS, a5 int32
	var a6, a7, cT, h, cU, cV, a8, a9, ba, G, o, cW, cX, bb, bc, ac int32
	var bd, cY, cZ, be, bf, c0, bg, c1, bh, bi, bj, c2, i, c3, c4, bk int32
	var bl, bm, H, p, c5, c6, bn, bo, ad, c7, I, v, bp, c8, c9, da int32
	var db, J, bq, dc, ae, dd, de, br, af, ag, df, dg, dh, di, bs, dj int32
	var K, w, bt, dk, dl, dm, dn, L, bu, do, ah, dp, dq, bv, ai, aj int32
	var x, bw, dr, ds, dt, du, N, bx, dv, ak, dw, dx, dy, by, al, bz int32
	var dz, dA, y, bA, dB, dC, dD, dE, O, bB, dF, am, dG, dH, dI, bC int32
	var an, bD, bE, bF, dJ, bG, dK, bH, bI, bJ, dL, j, dM, dN, bK, bL int32
	var bM, P, q, dO, dP, bN, bO, ao, bP, bQ, bR, dQ, bS, dR, bT, bU int32
	var bV, dS, k, dT, dU, bW, bX, bY, Q, r, dV, dW, bZ, b0, ap, b1 int32
	var dX, dY, R, z, b2, dZ, d0, d1, d2, S, b3, d3, aq, d4, d5, b4 int32
	var ar, as, d6, d7, d8, d9, ea, b5, c, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cv, cz, cC, cH, cK, cP, c9, dd, dl, dp, ds, dx, dC, dH, d0, d4
	_, _ = d8, ea
	b6 = m.G0
	e = b6 - 80
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch b7 {
	case 0:
		goto Z
	case 1:
		goto p
	case 2:
		goto aa
	case 3:
		goto q
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	default:
	}
c:
	b = 0
a:
	m.G0 = e + 80
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	goto c
ag:
	if l2 == -2 {
		goto ah
	}
	b5 = 7
ai:
	c = b5
	goto b
ae:
	switch l2 + 2 {
	case 0:
		c = 0
		goto b
	default:
	case 12, 15:
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = Fn4454(m, d9, 16977632, 0)
	a = m.M
	b = -1
	goto a
ad:
	dz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if dz == 3 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != dA {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if y < bA {
		goto aj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bA
	dC = Fn4454(m, dB, 17013651, e+64)
	a = m.M
	b = -1
	goto a
ac:
	x = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if x < bw {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bw
	ds = Fn4454(m, dr, 17013651, e+32)
	a = m.M
	b = -1
	goto a
ab:
	if l2 == -2 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 != df {
		goto al
	}
	c = 5
	goto b
q:
	a0 = 2
	a1 = l2 + a0
	if 15 < uint32(a1) {
		goto s
	}
	if int32(1)<<(uint(a1)%32)&36865 == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a3 = 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cR+a3)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cS != 1 {
		goto d
	}
	if a2 != 0 {
		goto d
	}
	if a4&-2 != 4 {
		goto d
	}
	a5 = 19619644
	a6 = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < a6 {
		o = a5
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = a6 + 1
	o = a5
t:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cX = Fn1701(m, cW, o)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto u
	}
	Fn2323(m, o)
	a = m.M
u:
	ac = cX >> 31
v:
	if 0 <= ac {
		goto am
	}
	b = -1
	goto a
af:
	if l2 == -2 {
		goto c
	}
	goto q
aa:
	switch l2 + -10 {
	case 0, 3:
		goto an
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if u < aW {
		goto ao
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	cK = Fn4454(m, cJ, 17013651, e)
	a = m.M
	b = -1
	goto a
p:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(b8)
	at = l2 + 2
	if 15 < uint32(at) {
		goto w
	}
	if int32(1)<<(uint(at)%32)&36865 == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b9+av)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if ca != 1 {
		goto e
	}
	if au != 0 {
		goto e
	}
	if aw&-2 != 4 {
		goto e
	}
	ax = 19619644
	ay = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < ay {
		l = ax
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = ay + 1
	l = ax
x:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cf = Fn1701(m, ce, l)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto y
	}
	Fn2323(m, l)
	a = m.M
y:
	T = cf >> 31
z:
	if 0 <= T {
		goto ag
	}
	b = -1
	goto a
Z:
	switch l2 + 2 {
	case 0:
		goto c
	default:
	case 12, 15:
		c = 7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	goto p
w:
	cg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != cg {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ch == 3 {
		goto A
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(ci)
	c = 4
	goto b
e:
	az = -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	f = Fn3316(m, 4, cb, au)
	a = m.M
	if f == 0 {
		T = az
		goto z
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cc == 1 {
		goto ap
	}
	A = f
f:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	l = A
	goto x
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cd == 0 {
		A = f
		goto f
	}
	switch aw + -2 {
	case 0, 2:
	default:
		A = f
		goto f
	}
	aA = Fn578(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto B
	}
	Fn2323(m, f)
	a = m.M
B:
	if aA == 0 {
		T = az
		goto z
	}
	A = aA
	goto f
A:
	cj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 == cj {
		c = 2
		goto b
	}
	if l2 != 32 {
		goto aq
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ck != 0 {
		goto c
	}
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != cl {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aG = 12
	cm = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(cm+aG)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cn != 1 {
		goto g
	}
	if aF != 0 {
		goto g
	}
	if aH&-2 != 4 {
		goto g
	}
	aI = 19619644
	aJ = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < aJ {
		n = aI
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = aJ + 1
	n = aI
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cs = Fn1701(m, cr, n)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto D
	}
	Fn2323(m, n)
	a = m.M
D:
	U = cs >> 31
E:
	if 0 <= U {
		goto c
	}
	b = -1
	goto a
ar:
	ct = m.G0
	C = ct - 16
	m.G0 = C
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if s < aQ {
		goto as
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	cv = Fn4454(m, cu, 17013651, C)
	a = m.M
	X = -1
F:
	m.G0 = C + 16
	if X < 0 {
		goto at
	}
	c = 3
	goto b
g:
	aK = -1
	co = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = Fn3316(m, 4, co, aF)
	a = m.M
	if g == 0 {
		U = aK
		goto E
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cp == 1 {
		goto au
	}
	B = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	n = B
	goto C
au:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cq == 0 {
		B = g
		goto h
	}
	switch aH + -2 {
	case 0, 2:
	default:
		B = g
		goto h
	}
	aL = Fn578(m, g)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto G
	}
	Fn2323(m, g)
	a = m.M
G:
	if aL == 0 {
		U = aK
		goto E
	}
	B = aL
	goto h
at:
	b = -1
	goto a
as:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if s == cw {
		goto av
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aS = cx
	W = s
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(aS+W<<2))) = l2
	X = 0
	goto F
av:
	if s != 0 {
		goto ax
	}
	D = 4096
ay:
	if 536870911 < uint32(D) {
		goto az
	}
	aR = l0 + 24
	cy = *(*int32)(unsafe.Add(a, uint32(aR)))
	V = Fn2581(m, cy, D<<2)
	a = m.M
	if V != 0 {
		goto aA
	}
az:
	cz = Fn4493(m)
	a = m.M
	X = -1
	goto F
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = D
	*(*int32)(unsafe.Add(a, uint32(aR))) = V
	cA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aS = V
	W = cA
	goto aw
ax:
	D = s << 1
	goto ay
an:
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if !(t < aT) {
		cB = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = aT
		cC = Fn4454(m, cB, 17013651, e+16)
		a = m.M
		b = -1
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == cD {
		goto aB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aV = cE
	Z = t
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(aV+Z<<2))) = l2
	c = 8
	goto b
aB:
	if t != 0 {
		goto aD
	}
	E = 4096
aE:
	if 536870911 < uint32(E) {
		goto aF
	}
	aU = l0 + 24
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	Y = Fn2581(m, cF, E<<2)
	a = m.M
	if Y != 0 {
		goto aG
	}
aF:
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = Fn1228(m, cG)
	a = m.M
	b = -1
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	cI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aV = Y
	Z = cI
	goto aC
aD:
	E = t << 1
	goto aE
ao:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if u == cL {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aY = cM
	ab = u
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ab + 1
	if l2 == -2 {
		goto aJ
	}
	aZ = l2
aK:
	*(*int32)(unsafe.Add(a, uint32(aY+ab<<2))) = aZ
	c = 3
	goto b
aH:
	if u != 0 {
		goto aL
	}
	F = 4096
aM:
	if 536870911 < uint32(F) {
		goto aN
	}
	aX = l0 + 24
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aa = Fn2581(m, cN, F<<2)
	a = m.M
	if aa != 0 {
		goto aO
	}
aN:
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = Fn1228(m, cO)
	a = m.M
	b = -1
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = F
	*(*int32)(unsafe.Add(a, uint32(aX))) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aY = aa
	ab = cQ
	goto aI
aL:
	F = u << 1
	goto aM
aJ:
	aZ = 10
	goto aK
s:
	cY = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 == cY {
		c = a0
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != cZ {
		goto aP
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c0+bf)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if c1 != 1 {
		goto i
	}
	if be != 0 {
		goto i
	}
	if bg&-2 != 4 {
		goto i
	}
	bh = 19619644
	bi = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < bi {
		p = bh
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = bi + 1
	p = bh
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c6 = Fn1701(m, c5, p)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto I
	}
	Fn2323(m, p)
	a = m.M
I:
	ad = c6 >> 31
J:
	if ad < 0 {
		goto aQ
	}
	c = 1
	goto b
am:
	if l2 == -2 {
		goto aR
	}
	bd = 7
aS:
	c = bd
	goto b
d:
	a7 = -1
	cT = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn3316(m, 4, cT, a2)
	a = m.M
	if h == 0 {
		ac = a7
		goto v
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cU == 1 {
		goto aT
	}
	G = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	o = G
	goto t
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cV == 0 {
		G = h
		goto j
	}
	switch a4 + -2 {
	case 0, 2:
	default:
		G = h
		goto j
	}
	a8 = Fn578(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto K
	}
	Fn2323(m, h)
	a = m.M
K:
	if a8 == 0 {
		ac = a7
		goto v
	}
	G = a8
	goto j
aR:
	bd = 0
	goto aS
aP:
	c7 = m.G0
	I = c7 - 16
	m.G0 = I
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if v < bp {
		goto aU
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	c9 = Fn4454(m, c8, 17013651, I)
	a = m.M
	ag = -1
L:
	m.G0 = I + 16
	if 0 <= ag {
		goto c
	}
	b = -1
	goto a
aQ:
	b = -1
	goto a
i:
	bj = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = Fn3316(m, 4, c2, be)
	a = m.M
	if i == 0 {
		ad = bj
		goto J
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if c3 == 1 {
		goto aV
	}
	H = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	p = H
	goto H
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if c4 == 0 {
		H = i
		goto k
	}
	switch bg + -2 {
	case 0, 2:
	default:
		H = i
		goto k
	}
	bk = Fn578(m, i)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto M
	}
	Fn2323(m, i)
	a = m.M
M:
	if bk == 0 {
		ad = bj
		goto J
	}
	H = bk
	goto k
aU:
	da = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if v == da {
		goto aW
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	br = db
	af = v
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(br+af<<2))) = l2
	ag = 0
	goto L
aW:
	if v != 0 {
		goto aY
	}
	J = 4096
aZ:
	if 536870911 < uint32(J) {
		goto a0
	}
	bq = l0 + 24
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	ae = Fn2581(m, dc, J<<2)
	a = m.M
	if ae != 0 {
		goto a1
	}
a0:
	dd = Fn4493(m)
	a = m.M
	ag = -1
	goto L
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = J
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae
	de = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	br = ae
	af = de
	goto aX
aY:
	J = v << 1
	goto aZ
al:
	dg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != dg {
		goto N
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if dh == 3 {
		goto N
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if di != 0 {
		goto a2
	}
	bs = 3
a3:
	c = bs
	goto b
N:
	dj = m.G0
	K = dj - 16
	m.G0 = K
	w = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if w < bt {
		goto a4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	dl = Fn4454(m, dk, 17013651, K)
	a = m.M
	aj = -1
O:
	m.G0 = K + 16
	if 0 <= aj {
		goto c
	}
	b = -1
	goto a
a2:
	bs = 6
	goto a3
a4:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w == dm {
		goto a5
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bv = dn
	ai = w
a6:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(bv+ai<<2))) = l2
	aj = 0
	goto O
a5:
	if w != 0 {
		goto a7
	}
	L = 4096
a8:
	if 536870911 < uint32(L) {
		goto a9
	}
	bu = l0 + 24
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	ah = Fn2581(m, do, L<<2)
	a = m.M
	if ah != 0 {
		goto ba
	}
a9:
	dp = Fn4493(m)
	a = m.M
	aj = -1
	goto O
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = L
	*(*int32)(unsafe.Add(a, uint32(bu))) = ah
	dq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bv = ah
	ai = dq
	goto a6
a7:
	L = w << 1
	goto a8
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if x == dt {
		goto bb
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	by = du
	al = x
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = al + 1
	if l2 == -2 {
		goto bd
	}
	bz = l2
be:
	*(*int32)(unsafe.Add(a, uint32(by+al<<2))) = bz
	c = 4
	goto b
bb:
	if x != 0 {
		goto bf
	}
	N = 4096
bg:
	if 536870911 < uint32(N) {
		goto bh
	}
	bx = l0 + 24
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	ak = Fn2581(m, dv, N<<2)
	a = m.M
	if ak != 0 {
		goto bi
	}
bh:
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = Fn1228(m, dw)
	a = m.M
	b = -1
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = N
	*(*int32)(unsafe.Add(a, uint32(bx))) = ak
	dy = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	by = ak
	al = dy
	goto bc
bf:
	N = x << 1
	goto bg
bd:
	bz = 10
	goto be
r:
	bD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != bD {
		goto bj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bF = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(dJ+bF)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dK != 1 {
		goto l
	}
	if bE != 0 {
		goto l
	}
	if bG&-2 != 4 {
		goto l
	}
	bH = 19619644
	bI = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < bI {
		q = bH
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = bI + 1
	q = bH
P:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dP = Fn1701(m, dO, q)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto Q
	}
	Fn2323(m, q)
	a = m.M
Q:
	ao = dP >> 31
R:
	if ao < 0 {
		goto bk
	}
	c = 1
	goto b
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y == dD {
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bC = dE
	an = y
bm:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(bC+an<<2))) = l2
	c = 4
	goto b
bl:
	if y != 0 {
		goto bn
	}
	O = 4096
bo:
	if 536870911 < uint32(O) {
		goto bp
	}
	bB = l0 + 24
	dF = *(*int32)(unsafe.Add(a, uint32(bB)))
	am = Fn2581(m, dF, O<<2)
	a = m.M
	if am != 0 {
		goto bq
	}
bp:
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = Fn1228(m, dG)
	a = m.M
	b = -1
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = O
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	dI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bC = am
	an = dI
	goto bm
bn:
	O = y << 1
	goto bo
bj:
	bP = l2 + 2
	if 15 < uint32(bP) {
		goto S
	}
	if int32(1)<<(uint(bP)%32)&36865 == 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bR = 12
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(dQ+bR)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dR != 1 {
		goto m
	}
	if bQ != 0 {
		goto m
	}
	if bS&-2 != 4 {
		goto m
	}
	bT = 19619644
	bU = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < bU {
		r = bT
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = bU + 1
	r = bT
T:
	dV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dW = Fn1701(m, dV, r)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto U
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto U
	}
	Fn2323(m, r)
	a = m.M
U:
	ap = dW >> 31
V:
	if 0 <= ap {
		goto br
	}
	b = -1
	goto a
bk:
	b = -1
	goto a
l:
	bJ = -1
	dL = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = Fn3316(m, 4, dL, bE)
	a = m.M
	if j == 0 {
		ao = bJ
		goto R
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dM == 1 {
		goto bs
	}
	P = j
n:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	q = P
	goto P
bs:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dN == 0 {
		P = j
		goto n
	}
	switch bG + -2 {
	case 0, 2:
	default:
		P = j
		goto n
	}
	bK = Fn578(m, j)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto W
	}
	Fn2323(m, j)
	a = m.M
W:
	if bK == 0 {
		ao = bJ
		goto R
	}
	P = bK
	goto n
S:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	if dX != 0 {
		goto bt
	}
	dY = m.G0
	R = dY - 16
	m.G0 = R
	z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if z < b2 {
		goto bu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	d0 = Fn4454(m, dZ, 17013651, R)
	a = m.M
	as = -1
X:
	m.G0 = R + 16
	if as < 0 {
		goto bv
	}
	c = 3
	goto b
br:
	if l2 == -2 {
		goto bw
	}
	b1 = 7
bx:
	c = b1
	goto b
m:
	bV = -1
	dS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = Fn3316(m, 4, dS, bQ)
	a = m.M
	if k == 0 {
		ap = bV
		goto V
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dT == 1 {
		goto by
	}
	Q = k
o:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	r = Q
	goto T
by:
	dU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dU == 0 {
		Q = k
		goto o
	}
	switch bS + -2 {
	case 0, 2:
	default:
		Q = k
		goto o
	}
	bW = Fn578(m, k)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto Y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto Y
	}
	Fn2323(m, k)
	a = m.M
Y:
	if bW == 0 {
		ap = bV
		goto V
	}
	Q = bW
	goto o
bw:
	b1 = 0
	goto bx
bt:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bD
	d8 = Fn4454(m, d6, 17029048, e+48)
	a = m.M
	b = -1
	goto a
bv:
	b = -1
	goto a
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if z == d1 {
		goto bz
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b4 = d2
	ar = z
bA:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b4+ar<<2))) = l2
	as = 0
	goto X
bz:
	if z != 0 {
		goto bB
	}
	S = 4096
bC:
	if 536870911 < uint32(S) {
		goto bD
	}
	b3 = l0 + 24
	d3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = Fn2581(m, d3, S<<2)
	a = m.M
	if aq != 0 {
		goto bE
	}
bD:
	d4 = Fn4493(m)
	a = m.M
	as = -1
	goto X
bE:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = S
	*(*int32)(unsafe.Add(a, uint32(b3))) = aq
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b4 = aq
	ar = d5
	goto bA
bB:
	S = z << 1
	goto bC
ah:
	b5 = 0
	goto ai
}
func Fn6379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ce, b, cf, aY, w, d, O, P, Q, g, R, S, T, U, V, W int32
	var X, Y, aZ, a0, Z, x, a1, a2, aa, cg, a3, ch, a4, ci, ab, a5 int32
	var a6, a7, y, a8, ac, a9, cj, ba, ck, bb, bc, bd, cl, be, z, bf int32
	var bg, ad, cm, n, cn, co, cp, ae, cq, bh, af, cr, o, cs, ct, cu int32
	var ag, cv, bi, bj, A, e, ah, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, bk, bl, as, B, bm, bn, at, cw, bo, cx, bp, cy, au, bq int32
	var br, bs, C, bt, av, bu, cz, bv, cA, bw, bx, by, cB, cC, D, bz int32
	var cD, E, cE, aw, cF, bA, bB, ax, bC, bD, cG, ay, cH, bE, cI, cJ int32
	var cK, cL, az, cM, cN, cO, bF, i, cP, F, G, cQ, cR, p, cS, bG int32
	var H, bH, j, cT, bI, aA, aB, bJ, q, c, cU, bK, bL, cV, r, bM int32
	var k, cW, cX, bN, aC, cY, bO, I, f, aD, aE, aF, l, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, bP, bQ, aO, bR, aP, J, bS, bT, aQ, cZ, bU int32
	var c0, bV, c1, aR, bW, bX, bY, K, bZ, aS, b0, c2, b1, c3, b2, b3 int32
	var s, b4, b5, t, u, v int32
	var b6, aT, b7, L, aU, b8, b9, c4, ca, aV, cb, N, aW, cc, cd, c5 int64
	var aX, c6 int64
	_, _, _, _, _, _ = cp, cu, cL, cS, cT, cX
	ce = m.G0
	b = ce - 2512
	m.G0 = b
	if l1 == 0 {
		goto p
	}
	if l1 != 19619644 {
		goto q
	}
p:
	cf = Fn5464(m, b, 2496, 1)
	a = m.M
	if cf < 0 {
		goto r
	}
	aY = 19650218
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	O = 4
	Q = aY
	R = l0 + 28
	T = 1
	d = O
	P = Q
	g = R
	S = T
s:
	U = 30
	V = 1812433253
	W = d + (int32(uint32(P)>>(uint(U)%32))^P)*V + -3
	*(*int32)(unsafe.Add(a, uint32(g+-12))) = W
	X = d + (int32(uint32(W)>>(uint(U)%32))^W)*V + -2
	*(*int32)(unsafe.Add(a, uint32(g+-8))) = X
	Y = d + (int32(uint32(X)>>(uint(U)%32))^X)*V + -1
	*(*int32)(unsafe.Add(a, uint32(g+-4))) = Y
	if d == 624 {
		goto t
	}
	aZ = (int32(uint32(Y)>>30) ^ Y) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(g))) = d + aZ
	a0 = 4
	O = d + a0
	Q = aZ + (S + 3)
	R = g + 16
	T = S + a0
	d = O
	P = Q
	g = R
	S = T
	goto s
a:
	m.G0 = b + 2512
	return v
q:
	by = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if by != 19610276 {
		goto u
	}
	cB = Fn574(m, l1)
	a = m.M
	c = cB
e:
	if c != 0 {
		goto v
	}
	t = -1
	u = 0
b:
	Fn2582(m, u)
	a = m.M
	v = t
	goto a
r:
	bd = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	be = cl + 88
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	if z == bd {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto d
	}
	Fn2323(m, z)
	a = m.M
d:
	ad = b + 2504
	cm = m.G0
	n = cm - 16
	m.G0 = n
	cn = Fn9177(m, 19551288, n)
	a = m.M
	if cn == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, _consts[113]))
	cp = Fn4497(m, co)
	a = m.M
x:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	bh = -1
y:
	m.G0 = n + 16
	if bh <= -1 {
		v = -1
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 42
	af = b + 2504
	cr = m.G0
	o = cr - 16
	m.G0 = o
	cs = Fn9177(m, 19551284, o)
	a = m.M
	if cs == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, _consts[113]))
	cu = Fn4497(m, ct)
	a = m.M
A:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	bi = -1
B:
	m.G0 = o + 16
	if -1 < bi {
		goto C
	}
	v = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 624
	Z = 1
	x = 0
	a1 = -624
D:
	a2 = 2
	aa = w + Z<<(uint(a2)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(b+x<<(uint(a2)%32))))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+-4)))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg + x + ((int32(uint32(a3)>>30)^a3)*1664525 ^ ch)
	a4 = Z + 1
	if uint32(a4) < 624 {
		ab = a4
		goto E
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ci
	ab = 1
E:
	a5 = x + 1
	if uint32(a5) < 624 {
		goto F
	}
	a6 = 0
G:
	a7 = a1 + 1
	if a7 != 0 {
		Z = ab
		x = a6
		a1 = a7
		goto D
	}
	y = ab
	a8 = -623
H:
	ac = w + y<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+-4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = (int32(uint32(a9)>>30)^a9)*1566083941 ^ cj - y
	ba = y + 1
	if uint32(ba) < 624 {
		bb = ba
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ck
	bb = 1
I:
	bc = a8 + 1
	if bc != 0 {
		y = bb
		a8 = bc
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = -2147483648
	v = 0
	goto a
F:
	a6 = a5
	goto G
w:
	b6 = 9223372036854775807
	aT = *(*int64)(unsafe.Add(a, uint32(n)))
	b7 = aT + 9223372036
	if uint64(b7) < 18446744073 {
		goto J
	}
	L = aT>>63 ^ b6
K:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aU = base.I64_extend_i32_s(ae)
	if ae < 1 {
		goto L
	}
	if aU^9223372036854775807 < L {
		b9 = b6
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(ad))) = L + aU
	if 18446744073 <= uint64(b7) {
		goto h
	}
	bh = 0
	goto y
J:
	L = aT * 1000000000
	goto K
h:
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, cq, 16800950)
	a = m.M
	goto x
f:
	*(*int64)(unsafe.Add(a, uint32(ad))) = b9
	goto h
L:
	if ae == 0 {
		goto g
	}
	b8 = int64(-9223372036854775807 - 1)
	if b8-aU <= L {
		goto g
	}
	b9 = b8
	goto f
C:
	bj = 19650218
	A = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c5
	ah = 4
	aj = bj
	ak = l0 + 28
	am = 1
	e = ah
	ai = aj
	h = ak
	al = am
M:
	an = 30
	ao = 1812433253
	ap = e + (int32(uint32(ai)>>(uint(an)%32))^ai)*ao + -3
	*(*int32)(unsafe.Add(a, uint32(h+-12))) = ap
	aq = e + (int32(uint32(ap)>>(uint(an)%32))^ap)*ao + -2
	*(*int32)(unsafe.Add(a, uint32(h+-8))) = aq
	ar = e + (int32(uint32(aq)>>(uint(an)%32))^aq)*ao + -1
	*(*int32)(unsafe.Add(a, uint32(h+-4))) = ar
	if e == 624 {
		goto N
	}
	bk = (int32(uint32(ar)>>30) ^ ar) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(h))) = e + bk
	bl = 4
	ah = e + bl
	aj = bk + (al + 3)
	ak = h + 16
	am = al + bl
	e = ah
	ai = aj
	h = ak
	al = am
	goto M
z:
	ca = 9223372036854775807
	aV = *(*int64)(unsafe.Add(a, uint32(o)))
	cb = aV + 9223372036
	if uint64(cb) < 18446744073 {
		goto O
	}
	N = aV>>63 ^ ca
P:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = base.I64_extend_i32_s(ag)
	if ag < 1 {
		goto Q
	}
	if aW^9223372036854775807 < N {
		cd = ca
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(af))) = N + aW
	if 18446744073 <= uint64(cb) {
		goto k
	}
	bi = 0
	goto B
O:
	N = aV * 1000000000
	goto P
k:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, cv, 16800950)
	a = m.M
	goto A
i:
	*(*int64)(unsafe.Add(a, uint32(af))) = cd
	goto k
Q:
	if ag == 0 {
		goto j
	}
	cc = int64(-9223372036854775807 - 1)
	if cc-aW <= N {
		goto j
	}
	cd = cc
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 624
	as = 1
	B = 0
	bm = -624
R:
	bn = 2
	at = A + as<<(uint(bn)%32)
	cw = *(*int32)(unsafe.Add(a, uint32(b+B<<(uint(bn)%32))))
	bo = *(*int32)(unsafe.Add(a, uint32(at+-4)))
	cx = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cw + B + ((int32(uint32(bo)>>30)^bo)*1664525 ^ cx)
	bp = as + 1
	if uint32(bp) < 624 {
		au = bp
		goto S
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cy
	au = 1
S:
	bq = B + 1
	if uint32(bq) < 5 {
		goto T
	}
	br = 0
U:
	bs = bm + 1
	if bs != 0 {
		as = au
		B = br
		bm = bs
		goto R
	}
	C = au
	bt = -623
V:
	av = A + C<<2
	bu = *(*int32)(unsafe.Add(a, uint32(av+-4)))
	cz = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = (int32(uint32(bu)>>30)^bu)*1566083941 ^ cz - C
	bv = C + 1
	if uint32(bv) < 624 {
		bw = bv
		goto W
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cA
	bw = 1
W:
	bx = bt + 1
	if bx != 0 {
		C = bw
		bt = bx
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -2147483648
	v = 0
	goto a
T:
	br = bq
	goto U
u:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(by+87))))
	if cC&1 == 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bz = 19864356
	cD = m.G0
	E = cD - 16
	m.G0 = E
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if cE&2 == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if aw == 0 {
		goto Y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	if cF == bz {
		az = aw
		goto m
	}
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(D+172)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	if bB < 2 {
		goto l
	}
	ax = bA + 20
	bC = bB + -1
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+85))))
	if cG&2 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bD+448)))
	if ay == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay+44)))
	if cH == bz {
		az = ay
		goto m
	}
n:
	bE = bC + -1
	if bE != 0 {
		ax = ax + 4
		bC = bE
		goto Z
	}
l:
	cI = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	cL = Fn4454(m, cK, 16899538, E)
	a = m.M
	az = cJ
m:
	m.G0 = E + 16
	cM = *(*int32)(unsafe.Add(a, uint32(az+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	cO = Fn903(m, cN, l1)
	a = m.M
	c = cO
	goto e
X:
	bF = -1
	i = Fn2347(m, l1)
	a = m.M
	if i == bF {
		t = bF
		u = 0
		goto b
	}
	if 1024 < uint32(i) {
		goto aa
	}
	q = i<<4 + 19674560
c:
	c = q
	goto e
aa:
	if 1073741823 < uint32(i) {
		goto ab
	}
	cP = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	if G == cP {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60]))) = cR + -1
	Fn2386(m, G)
	a = m.M
	H = G
ad:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = i
	bH = 8
	*(*int32)(unsafe.Add(a, uint32(H+bH))) = bH
	q = H
	goto c
ab:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto ae
	}
	cT = Fn4493(m)
	a = m.M
	q = 0
	goto c
ac:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		cS = Fn4493(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	bG = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < bG {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bG + 1
af:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	H = p
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	bI = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < bI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bI + 1
ag:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	aA = i
	aB = j + 12
ah:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA & 1073741823
	bJ = int32(uint32(aA) >> 30)
	if bJ != 0 {
		aA = bJ
		aB = aB + 4
		goto ah
	}
	q = j
	goto c
v:
	cU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bK = int32(uint32(cU) >> 3)
	if bK != 0 {
		goto ai
	}
	aX = 0
aj:
	if base.B2i32(aX == 0) == 0 {
		goto ak
	}
	r = 1
al:
	bM = r << 2
	k = Fn2579(m, bM)
	a = m.M
	if k != 0 {
		goto am
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = Fn1228(m, cW)
	a = m.M
	s = -1
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		t = s
		u = k
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		t = s
		u = k
		goto b
	}
	Fn2323(m, c)
	a = m.M
	t = s
	u = k
	goto b
ak:
	c6 = base.I64_div_s(aX+-1, int64(32))
	r = base.I32_wrap_i64(c6) + 1
	goto al
ai:
	bL = bK + -1
	cV = *(*int32)(unsafe.Add(a, uint32(c+bL<<2+12)))
	aX = base.I64_extend_i32_u(bL)*30 + base.I64_extend_i32_u(32-base.I32_clz(cV))
	goto aj
am:
	bN = -1
	aC = 1
	cY = Fn1805(m, c, k, bM, aC, 0, aC)
	a = m.M
	if cY == bN {
		s = bN
		goto o
	}
	bO = 19650218
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	aD = 4
	aF = bO
	aG = l0 + 28
	aI = aC
	f = aD
	aE = aF
	l = aG
	aH = aI
an:
	aJ = 30
	aK = 1812433253
	aL = f + (int32(uint32(aE)>>(uint(aJ)%32))^aE)*aK + -3
	*(*int32)(unsafe.Add(a, uint32(l+-12))) = aL
	aM = f + (int32(uint32(aL)>>(uint(aJ)%32))^aL)*aK + -2
	*(*int32)(unsafe.Add(a, uint32(l+-8))) = aM
	aN = f + (int32(uint32(aM)>>(uint(aJ)%32))^aM)*aK + -1
	*(*int32)(unsafe.Add(a, uint32(l+-4))) = aN
	if f != 624 {
		bP = (int32(uint32(aN)>>30) ^ aN) * 1812433253
		*(*int32)(unsafe.Add(a, uint32(l))) = f + bP
		bQ = 4
		aD = f + bQ
		aF = bP + (aH + 3)
		aG = l + 16
		aI = aH + bQ
		f = aD
		aE = aF
		l = aG
		aH = aI
		goto an
	}
	aO = 624
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aO
	if uint32(aO) < uint32(r) {
		goto ao
	}
	bR = aO
ap:
	aP = 1
	J = 0
	bS = bR
aq:
	bT = 2
	aQ = I + aP<<(uint(bT)%32)
	cZ = *(*int32)(unsafe.Add(a, uint32(k+J<<(uint(bT)%32))))
	bU = *(*int32)(unsafe.Add(a, uint32(aQ+-4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cZ + J + ((int32(uint32(bU)>>30)^bU)*1664525 ^ c0)
	bV = aP + 1
	if uint32(bV) < 624 {
		aR = bV
		goto ar
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c1
	aR = 1
ar:
	bW = J + 1
	if uint32(bW) < uint32(r) {
		goto as
	}
	bX = 0
at:
	bY = bS + -1
	if bY != 0 {
		aP = aR
		J = bX
		bS = bY
		goto aq
	}
	K = aR
	bZ = -623
au:
	aS = I + K<<2
	b0 = *(*int32)(unsafe.Add(a, uint32(aS+-4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = (int32(uint32(b0)>>30)^b0)*1566083941 ^ c2 - K
	b1 = K + 1
	if uint32(b1) < 624 {
		b2 = b1
		goto av
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+2504)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c3
	b2 = 1
av:
	b3 = bZ + 1
	if b3 != 0 {
		K = b2
		bZ = b3
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = -2147483648
	s = 0
	goto o
ao:
	bR = r
	goto ap
as:
	bX = bW
	goto at
}
func Fn6411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cG, F, cH, aR, cI, G, ah, aS, cJ, aT, aU, aV, aW, aX, aY, aZ int32
	var o, a0, a1, cK, a2, ai, a3, cL, a4, a5, cM, cN, cO, cP, p, cQ int32
	var cR, g, H, a6, cS, I, cT, aj, cU, a7, a8, ak, a9, ba, cV, al int32
	var cW, bb, cX, cY, cZ, c0, am, bc, c1, c2, c, x, c3, J, c4, K int32
	var c5, bd, L, c6, an, q, be, bf, bg, bh, ao, bi, bj, bk, ap, bl int32
	var bm, c7, y, bn, c8, c9, aq, da, bo, N, r, ar, as, i, l, z int32
	var O, at, P, bp, au, db, av, aw, bq, br, bs, bt, Q, bu, bv, bw int32
	var ax, ay, bx, by, az, bz, dc, bA, dd, de, aA, j, b, f, R, S int32
	var df, aB, aC, bB, bC, bD, bE, bF, bG, bH, aD, aE, aF, A, k, bI int32
	var s, d, bJ, T, bK, dg, bL, bM, U, bN, dh, bO, bP, aG, aH, di int32
	var bQ, bR, h, dj, V, dk, W, dl, bS, X, dm, aI, t, bT, bU, bV int32
	var bW, aJ, bX, bY, bZ, aK, b0, b1, dn, B, b2, Y, b3, b4, do, b5 int32
	var b6, b7, b8, b9, ca, Z, cb, C, cc, cd, dp, dq, aa, ce, u, cf int32
	var ab, e, cg, ac, ch, dr, ci, cj, ck, cl, ds, cm, aL, aM, cn, ad int32
	var co, dt, cp, cq, aN, cr, du, cs, v, dv, dw, ae, dx, af, dy, ct int32
	var ag, dz, aO, w, cu, cv, cw, cx, aP, cy, cz, cA, aQ, cB, cC, dA int32
	var D, cD, dB, n, cE, cF, dC, dD, E int32
	_, _, _, _, _ = cP, c0, de, dq, dD
	cG = m.G0
	F = cG - 16
	m.G0 = F
	cH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cH+84)))
	if aR&268435456 == 0 {
		goto w
	}
	cI = m.G0
	G = cI - 16
	m.G0 = G
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ah != 19646544 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aS {
		p = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS + 1
	p = l1
c:
	m.G0 = G + 16
	g = p
y:
	if g != 0 {
		goto z
	}
	E = -1
k:
	m.G0 = F + 16
	return E
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	dC = *(*int32)(unsafe.Add(a, _consts[35]))
	dD = Fn4454(m, dC, 16950863, F)
	a = m.M
	E = -1
	goto k
w:
	if aR&134217728 == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cR = Fn3342(m, l1+16, cQ, 16895008)
	a = m.M
	g = cR
	goto y
x:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if cJ&16 == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aU&64 != 0 {
		aZ = 127
		goto C
	}
	aV = 2
	aW = int32(uint32(aU)>>(uint(aV)%32)) & 7
	if aW == aV {
		goto D
	}
	aX = 1114111
E:
	if aW == 1 {
		goto F
	}
	aY = aX
G:
	aZ = aY
C:
	o = Fn3297(m, aT, aZ)
	a = m.M
	if o != 0 {
		goto H
	}
	p = 0
	goto c
B:
	cM = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	cP = Fn4454(m, cO, 16779759, G)
	a = m.M
	p = cN
	goto c
D:
	aX = 65535
	goto E
F:
	aY = 255
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a0&32 == 0 {
		goto I
	}
	if a0&64 != 0 {
		goto J
	}
	a1 = 28
K:
	a2 = o + a1
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ai&32 == 0 {
		goto M
	}
	if ai&64 != 0 {
		goto N
	}
	a3 = 28
O:
	a4 = l1 + a3
P:
	a5 = int32(uint32(ai)>>2) & 7 * aT
	if a5 != 0 {
		goto Q
	}
	p = o
	goto c
I:
	cK = *(*int32)(unsafe.Add(a, uint32(o+28)))
	a2 = cK
	goto L
J:
	a1 = 20
	goto K
M:
	cL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a4 = cL
	goto P
N:
	a3 = 20
	goto O
Q:
	base.MemoryCopy(m, a2, a4, a5)
	p = o
	goto c
z:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = 19864640
	cS = m.G0
	I = cS - 16
	m.G0 = I
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(H+85))))
	if cT&2 == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+448)))
	if aj == 0 {
		goto R
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	if cU == a6 {
		am = aj
		goto p
	}
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(H+172)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if a8 < 2 {
		goto o
	}
	ak = a7 + 20
	a9 = a8 + -1
S:
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba+85))))
	if cV&2 == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(ba+448)))
	if al == 0 {
		goto q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al+44)))
	if cW == a6 {
		am = al
		goto p
	}
q:
	bb = a9 + -1
	if bb != 0 {
		ak = ak + 4
		a9 = bb
		goto S
	}
o:
	cX = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[35]))
	c0 = Fn4454(m, cZ, 16899538, I)
	a = m.M
	am = cY
p:
	m.G0 = I + 16
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if bc&64 != 0 {
		goto T
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c1, 16800203)
	a = m.M
b:
	n = -1
l:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		E = n
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		E = n
		goto k
	}
	Fn2323(m, g)
	a = m.M
	E = n
	goto k
T:
	if bc&32 == 0 {
		goto U
	}
	c = g + 20
V:
	x = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if c&3 == 0 {
		q = c
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c3 != 0 {
		goto W
	}
	bn = c - c
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bn == c8 {
		goto Y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4467(m, c9, 16842662)
	a = m.M
	goto b
U:
	c2 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	c = c2
	goto V
Y:
	aq = c + 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch da + -33 {
	case 0, 29:
		goto Z
	default:
	case 27, 28:
		N = aq
		r = 19865456
		goto r
	case 31:
		bo = aq
		goto aa
	}
	bo = c
aa:
	N = bo
	r = 17538640
r:
	ar = 0
	as = N
	i = ar
	l = ar
	z = ar
ab:
	O = as
	at = as + 1
ac:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == 0 {
		goto ad
	}
	bp = 1
	au = O + bp
	db = int32(*(*uint8)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[26]))))
	if db&8 != 0 {
		O = au
		at = at + bp
		goto ac
	}
	av = (P + -48) & 255
	if uint32(av) <= 9 {
		goto ae
	}
	aa = O + 0
	ce = P
	u = 1
af:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if cf == 0 {
		goto s
	}
	ab = r
	e = cf
ag:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = 0
	ch = cg
ah:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ac))))
	if ch&255 != dr {
		goto ai
	}
	ci = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e+ac+ci))))
	if cj != 0 {
		ac = ac + ci
		ch = cj
		goto ah
	}
	switch ce&255 + -112 {
	case 0, 3:
		goto aj
	default:
	case 8:
		aL = l
		aM = z
		goto t
	}
	if l^2147483647 < u {
		goto a
	}
	aL = u + l
	aM = z + base.B2i32(u != 0)
t:
	cn = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ad = 0
	co = cg
ak:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ad))))
	if co&255 != dt {
		v = i
		goto m
	}
	cp = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e+ad+cp))))
	if cq != 0 {
		ad = ad + cp
		co = cq
		goto ak
	}
	if i < 1 {
		v = i
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if aN == 0 {
		v = i
		goto m
	}
	cr = -1
	du = base.I32_rem_s(i+cr, aN)
	cs = aN + (du ^ cr)
	if i^2147483647 < cs {
		goto a
	}
	v = cs + i
m:
	if v == -1 {
		goto a
	}
	dv = base.I32_div_s(v^2147483647, cn)
	if dv < u {
		goto a
	}
	if e&3 == 0 {
		w = e
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dw != 0 {
		goto al
	}
	cD = e - e
am:
	as = aa + cD
	i = v + cn*u
	l = aL
	z = aM
	goto ab
f:
	bn = y - c
	goto X
d:
	be = q + -5
	bf = q + -4
an:
	bg = 4
	bh = be + bg
	ao = bf + bg
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	bj = -2139062144
	if (16843008-bi|bi)&bj == bj {
		be = bh
		bf = ao
		goto an
	}
	bk = bh
	ap = ao
ao:
	bl = 1
	bm = bk + bl
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c7 != 0 {
		bk = bm
		ap = ap + bl
		goto ao
	}
	y = bm
	goto f
W:
	J = c + 1
	if J&3 == 0 {
		q = J
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c4 == 0 {
		y = J
		goto f
	}
	K = c + 2
	if K&3 == 0 {
		q = K
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c5 == 0 {
		y = K
		goto f
	}
	bd = 3
	L = c + bd
	if L&bd == 0 {
		q = L
		goto d
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c6 == 0 {
		y = L
		goto f
	}
	an = c + 4
	if an&3 != 0 {
		y = an
		goto f
	}
	q = an
	goto d
Z:
	N = aq
	r = 19865920
	goto r
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4467(m, dB, 16876440)
	a = m.M
	goto b
a:
	goto ap
ad:
	bA = z + 1
	if uint32(bA) < 134217728 {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	de = Fn1228(m, dd)
	a = m.M
	goto b
ae:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bq = aw + -48
	if uint32(bq&255) <= 9 {
		goto ar
	}
	by = au
	az = aw
	bz = av
as:
	if az&255 != 0 {
		aa = by
		ce = az
		u = bz
		goto af
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4467(m, dc, 16844828)
	a = m.M
	goto b
ar:
	br = at
	bs = aw
	bt = bq
	Q = av
at:
	if Q < 214748364 {
		goto au
	}
	if 55 < uint32(bs&255) {
		goto a
	}
	if Q != 214748364 {
		goto a
	}
au:
	bu = 10
	bv = 255
	bw = Q*bu + bt&bv
	ax = br + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bx = ay + -48
	if uint32(bx&bv) < uint32(bu) {
		br = ax
		bs = ay
		bt = bx
		Q = bw
		goto at
	}
	by = ax
	az = ay
	bz = bw
	goto as
aq:
	aA = Fn2579(m, bA<<4)
	a = m.M
	if aA == 0 {
		goto av
	}
	j = N
	b = aA
	f = 0
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		goto aw
	}
	S = j + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[26]))))
	if df&8 != 0 {
		j = S
		goto g
	}
	aB = (R + -48) & 255
	if uint32(aB) <= 9 {
		goto ax
	}
	aF = R
	A = j + 0
	k = 1
u:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if bI == 0 {
		goto v
	}
	s = r
	d = bI
ay:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = 0
	bK = bJ
az:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(A+T))))
	if bK&255 != dg {
		goto aA
	}
	bL = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+T+bL))))
	if bM != 0 {
		T = T + bL
		bK = bM
		goto az
	}
	U = 0
	bN = bJ
aB:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(A+U))))
	if bN&255 != dh {
		h = f
		goto n
	}
	bO = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+U+bO))))
	if bP != 0 {
		U = U + bO
		bN = bP
		goto aB
	}
	if f < 1 {
		h = f
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aG == 0 {
		h = f
		goto n
	}
	aH = -1
	di = base.I32_rem_s(f+aH, aG)
	bQ = aG + (di ^ aH)
	if f^2147483647 < bQ {
		goto aC
	}
	bR = bQ + f
aD:
	h = bR
n:
	if d&3 == 0 {
		t = d
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dj != 0 {
		goto aE
	}
	b2 = d - d
aF:
	Y = A + b2
	switch aF&255 + -112 {
	case 0, 3:
		goto aG
	default:
	case 8:
		goto aH
	}
	if k == 0 {
		j = Y
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(b+b5))) = h
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	b6 = *(*int32)(unsafe.Add(a, uint32(s+b5)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = b6
	j = Y
	b = b + 16
	f = b6*k + h
	goto g
av:
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = Fn1228(m, dp)
	a = m.M
	goto b
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	b8 = l0 + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == b7 {
		goto aI
	}
	Fn2582(m, b9)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = aA
	ca = l0 + 20
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(ca))) = g
	C = 0
	if Z == C {
		n = C
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		n = C
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		n = C
		goto l
	}
	Fn2323(m, Z)
	a = m.M
	n = C
	goto l
ax:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 9 < uint32((aC+-48)&255) {
		aF = aC
		A = S
		k = aB
		goto u
	}
	bB = aC
	bC = S
	bD = aB
aK:
	bE = 255
	bF = 10
	bG = -48
	bH = bB&bE + bD*bF + bG
	aD = bC + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if uint32((aE+bG)&bE) < uint32(bF) {
		bB = aE
		bC = aD
		bD = bH
		goto aK
	}
	aF = aE
	A = aD
	k = bH
	goto u
aH:
	j = Y
	f = h + k
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
	j = Y
	b = b + 16
	f = h + k
	goto g
v:
	do = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4467(m, do, 16800240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	goto v
aA:
	b3 = s + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 != 0 {
		s = b3
		d = b4
		goto ay
	}
	goto aL
aC:
	bR = aH
	goto aD
i:
	b2 = B - d
	goto aF
h:
	bT = t + -5
	bU = t + -4
aM:
	bV = 4
	bW = bT + bV
	aJ = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aJ
		goto aM
	}
	bZ = bW
	aK = aJ
aN:
	b0 = 1
	b1 = bZ + b0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dn != 0 {
		bZ = b1
		aK = aK + b0
		goto aN
	}
	B = b1
	goto i
aE:
	V = d + 1
	if V&3 == 0 {
		t = V
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dk == 0 {
		B = V
		goto i
	}
	W = d + 2
	if W&3 == 0 {
		t = W
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dl == 0 {
		B = W
		goto i
	}
	bS = 3
	X = d + bS
	if X&bS == 0 {
		t = X
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dm == 0 {
		B = X
		goto i
	}
	aI = d + 4
	if aI&3 != 0 {
		B = aI
		goto i
	}
	t = aI
	goto h
aj:
	if l == 2147483647 {
		goto a
	}
	cm = 1
	aL = l + cm
	aM = z + cm
	goto t
s:
	ds = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4467(m, ds, 16800240)
	a = m.M
	goto b
ai:
	ck = ab + 20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl != 0 {
		ab = ck
		e = cl
		goto ag
	}
	goto s
j:
	cD = D - e
	goto am
e:
	cu = w + -5
	cv = w + -4
aO:
	cw = 4
	cx = cu + cw
	aP = cv + cw
	cy = *(*int32)(unsafe.Add(a, uint32(aP)))
	cz = -2139062144
	if (16843008-cy|cy)&cz == cz {
		cu = cx
		cv = aP
		goto aO
	}
	cA = cx
	aQ = aP
aP:
	cB = 1
	cC = cA + cB
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if dA != 0 {
		cA = cC
		aQ = aQ + cB
		goto aP
	}
	D = cC
	goto j
al:
	ae = e + 1
	if ae&3 == 0 {
		w = ae
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dx == 0 {
		D = ae
		goto j
	}
	af = e + 2
	if af&3 == 0 {
		w = af
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dy == 0 {
		D = af
		goto j
	}
	ct = 3
	ag = e + ct
	if ag&ct == 0 {
		w = ag
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dz == 0 {
		D = ag
		goto j
	}
	aO = e + 4
	if aO&3 != 0 {
		D = aO
		goto j
	}
	w = aO
	goto e
}
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, ce, b, cf, aZ, a0, cg, D, a1, a2, v, k, ak, ch, U, ci int32
	var cj, a3, ck, cl, cm, a4, cn, a5, co, cp, cq, cr, cs, E, al, a6 int32
	var a7, am, a8, a9, an, ba, ao, F, bb, bc, ap, bd, be, aq, bf, bg int32
	var ct, bh, cu, bi, w, ar, x, l, as, cv, cw, bj, bk, cx, cy, cz int32
	var at, cA, cB, cC, bl, cD, cE, G, H, I, y, bm, J, au, av, z int32
	var bn, bo, bp, bq, br, aw, V, cF, W, X, K, cG, cH, cI, ax, ay int32
	var bs, bt, bu, bv, az, bw, cJ, bx, by, L, aA, aB, aC, aD, Y, bz int32
	var bA, bB, cK, cL, cM, aE, cN, e, aF, cO, cP, bC, aG, Z, A, aH int32
	var aa, s, aI, i, d, c, cQ, ab, bD, bE, cR, cS, cT, aJ, cU, cV int32
	var cW, bF, cX, cY, cZ, aK, c0, c1, bG, bH, bI, n, o, bJ, c2, N int32
	var bK, bL, O, c3, P, bM, bN, Q, c4, R, bO, bP, bQ, S, c5, bR int32
	var p, g, h, c6, ac, aL, c7, bS, bT, bU, aM, aN, ad, B, C, ae int32
	var bV, c8, bW, bX, c9, bY, da, db, dc, aO, dd, de, bZ, b0, q, b1 int32
	var aP, aQ, b2, df, dg, dh, aR, di, dj, dk, dl, t, b3, b4, dm, dn int32
	var do, aS, dp, aT, b5, b6, dq, dr, b7, ds, dt, du, aU, dv, j, u int32
	var r, aV, b8, b9, af, ca, cb, aW, dw, dx, aX, dy, ag, cc, cd, ah int32
	var dz, dA, f, dB, dC int32
	var T, dD, dE, dF, dG, dH, ai, aj int64
	_, _, _, _, _, _, _, _, _, _, _ = cs, cy, cL, cS, cY, c1, db, de, dg, dn, dt
	aY = 0
	ce = m.G0
	b = ce - 192
	m.G0 = b
	if l3 == aY {
		aZ = aY
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aZ = cf
J:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	cg = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	dD = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	if l1 == a0 {
		goto k
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		v = l1
		goto K
	}
k:
	D = 0
	a1 = 1
	a2 = Fn4625(m, l1, l2, D, l3, 19870184, a1, a1, D, D, b+128)
	a = m.M
	if a2 == D {
		f = D
		goto b
	}
	v = a2
K:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = b + 80
	ch = m.G0
	U = ch - 16
	m.G0 = U
	if k != 0 {
		goto L
	}
	Fn519(m, ak)
	a = m.M
	E = 1
f:
	m.G0 = U + 16
	if E != 0 {
		goto M
	}
	f = 0
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dB == 0 {
		goto N
	}
	Fn519(m, b+80)
	a = m.M
N:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dC == 0 {
		goto O
	}
	Fn519(m, b+32)
	a = m.M
O:
	m.G0 = b + 192
	return f
M:
	al = 0
	a6 = aZ + l2
	a7 = a6 + -1
	if a7 == al {
		bl = al
		goto l
	}
	am = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if a8 == am {
		ao = a7
		F = am
		goto P
	}
	a9 = 0
	an = Fn2345(m, a8)
	a = m.M
	if an < a9 {
		f = a9
		goto b
	}
	ba = a6 + -2
	if ba == 0 {
		bl = an
		goto l
	}
	ao = ba
	F = an
P:
	bb = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bb == 0 {
		be = ao
		aq = am
		goto m
	}
	bc = 0
	ap = Fn2345(m, bb)
	a = m.M
	if ap < bc {
		f = bc
		goto b
	}
	bd = ao + -1
	if bd != 0 {
		be = bd
		aq = ap
		goto m
	}
	w = 0
	ar = ap
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar != 0 {
		goto Q
	}
	G = l
	H = w
	I = F
	y = x
h:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	if 1 <= y {
		J = G
		au = H
		av = I
		z = y
		goto o
	}
	bm = 0
	L = bm
	aA = G
	aB = bm
	aC = H
	aD = I
	Y = y
p:
	bz = base.I32_div_u_s(Y-L+4, int32(5))
	if uint32(L) <= uint32(bz^536870911) {
		goto R
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bB == 19619052 {
		goto q
	}
	cK = Fn2866(m, bB, 19619052)
	a = m.M
	if cK != 0 {
		goto q
	}
	cL = Fn4492(m)
	a = m.M
	aE = 0
S:
	if aE == 0 {
		f = bA
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn4467(m, cN, 16939481)
	a = m.M
	f = bA
	goto b
L:
	ci = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&16 == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if a3&64 != 0 {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cl, 16808561)
	a = m.M
	E = ck
	goto f
T:
	a5 = 0
	co = Fn524(m, k, ak, a5)
	a = m.M
	if co != 0 {
		goto V
	}
	E = 131072
	goto f
U:
	if a3&32 == 0 {
		goto W
	}
	a4 = k + 20
X:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = cn
	E = 1
	goto f
W:
	cm = *(*int32)(unsafe.Add(a, uint32(k+28)))
	a4 = cm
	goto X
V:
	cp = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cq
	cr = *(*int32)(unsafe.Add(a, _consts[35]))
	cs = Fn4454(m, cr, 17025393, U)
	a = m.M
	E = a5
	goto f
o:
	bn = 3
	bo = z & bn
	bp = 0
	if uint32(z+-1) < uint32(bn) {
		bs = bp
		bt = bp
		goto r
	}
	bq = 0
	br = bq
	aw = bq
Y:
	V = J + aw
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = -121
	X = 255
	K = 2
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(V+K))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	ax = br + base.B2i32(uint32((cF+W)&X) < uint32(K)) + base.B2i32(uint32((cG+W)&X) < uint32(K)) + base.B2i32(uint32((cH+W)&X) < uint32(K)) + base.B2i32(uint32((cI+W)&X) < uint32(K))
	ay = aw + 4
	if z&-4 != ay {
		br = ax
		aw = ay
		goto Y
	}
	if bo != 0 {
		bs = ax
		bt = ay
		goto r
	}
	L = ax
	aA = J
	aB = 1
	aC = au
	aD = av
	Y = z
	goto p
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	J = l
	au = w
	av = F
	z = as
	goto o
l:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = cE
	H = al
	I = bl
	y = cD
	goto h
m:
	bf = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bf == 0 {
		goto Z
	}
	bg = 0
	ct = Fn524(m, bf, b+32, bg)
	a = m.M
	if ct != 0 {
		f = bg
		goto b
	}
	if !(2 <= uint32(be)) {
		w = 0
		ar = aq
		goto n
	}
Z:
	bh = 0
	cu = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bi = Fn2345(m, cu)
	a = m.M
	if bi < bh {
		f = bh
		goto b
	}
	w = bi
	ar = aq
	goto n
Q:
	if x < 2 {
		goto t
	}
	as = x + -2
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l+as))))
	if cv != 126 {
		goto t
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l+x+-1))))
	if cw == 62 {
		goto aa
	}
t:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bk == 19619052 {
		goto u
	}
	cx = Fn2866(m, bk, 19619052)
	a = m.M
	if cx != 0 {
		goto u
	}
	cy = Fn4492(m)
	a = m.M
	at = 0
ab:
	if at == 0 {
		f = bj
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn4467(m, cA, 17030534)
	a = m.M
	f = bj
	goto b
aa:
	if uint32(x) < 4 {
		G = l
		H = w
		I = F
		y = as
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cB != 60 {
		goto s
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if cC != 126 {
		goto s
	}
	G = l + 2
	H = w
	I = F
	y = x + -4
	goto h
u:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	at = cz
	goto ab
r:
	bu = bs
	bv = bo
	az = J + bt
ac:
	bw = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bx = bu + base.B2i32(uint32((cJ+-121)&255) < 2)
	by = bv + -1
	if by != 0 {
		bu = bx
		bv = by
		az = az + bw
		goto ac
	}
	L = bx
	aA = J
	aB = bw
	aC = au
	aD = av
	Y = z
	goto p
R:
	e = Fn774(m, (bz+L)<<2, 0)
	a = m.M
	if e == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if aF == 0 {
		bC = e
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if cO == 0 {
		goto ad
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	aG = cP
ae:
	if aB == 0 {
		cb = aG
		goto af
	}
	Z = 0
	A = Z
	aH = 1
	aa = aA
	s = Z
	aI = Z
	i = Y
	d = aG
x:
	if aH&1 == 0 {
		ab = 84
		goto ag
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 84 < uint32((c+-33)&255) {
		goto ah
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	ab = cQ
ag:
	if A != 4 {
		goto ai
	}
	if 50529027 < uint32(s) {
		goto y
	}
	bD = s * 85
	if uint32(ab^-1) < uint32(bD) {
		goto y
	}
	b0 = 0
	q = ab + bD
aj:
	b1 = 1
	if i < b1 {
		goto ak
	}
	aP = b1
al:
	aQ = aP + 3
	if aQ == 0 {
		goto am
	}
	if -3 < i {
		goto an
	}
	t = d
g:
	if aC != 0 {
		goto ao
	}
	b3 = 0
	j = b3
	u = b3
	r = t
d:
	aV = 0
	b8 = base.B2i32(j != aV)
	b9 = aa + 1
	af = i + -1
	ca = base.B2i32(aV < af)
	if aV < af {
		A = j
		aH = ca
		aa = b9
		s = u
		aI = b8
		i = af
		d = r
		goto x
	}
	if j != 0 {
		A = j
		aH = ca
		aa = b9
		s = u
		aI = b8
		i = af
		d = r
		goto x
	}
	cb = r
af:
	aW = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if aW == 0 {
		aX = e
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if dw == 0 {
		goto ap
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aW+20)))
	aX = dx
z:
	dy = Fn776(m, e, cb-aX)
	a = m.M
	f = dy
	goto b
q:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aE = cM
	goto S
v:
	f = 0
	goto b
w:
	aG = bC
	goto ae
ad:
	bC = aF + 16
	goto w
a:
	if e == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if ag == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto i
	}
	Fn2323(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	if dz != 0 {
		goto aq
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123]))) = e
ar:
	goto v
ai:
	j = A + 1
	u = ab + s*85
	r = d
	goto d
ah:
	cV = base.B2i32(c == 121)
	cW = base.B2i32(c == 122)
	if c == 122 {
		goto as
	}
	if base.B2i32(aD != Z)&cV == 0 {
		goto at
	}
as:
	if aI&1 == 0 {
		goto au
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bF == 19619052 {
		goto B
	}
	cX = Fn2866(m, bF, 19619052)
	a = m.M
	if cX != 0 {
		goto B
	}
	cY = Fn4492(m)
	a = m.M
	aK = 0
av:
	if aK == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	c1 = Fn4454(m, c0, 16900053, b)
	a = m.M
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bE == 19619052 {
		goto C
	}
	cR = Fn2866(m, bE, 19619052)
	a = m.M
	if cR != 0 {
		goto C
	}
	cS = Fn4492(m)
	a = m.M
	aJ = 0
aw:
	if aJ == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn4467(m, cU, 16782524)
	a = m.M
	goto a
C:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aJ = cT
	goto aw
au:
	if c == 121 {
		goto ax
	}
	bZ = 0
ay:
	b0 = cW
	q = bZ
	goto aj
at:
	bG = int32(1) << (uint(c&7) % 32)
	bH = b + 160 + int32(uint32(c)>>3)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if bG&bI != 0 {
		j = A
		u = s
		r = d
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = 0
	if n&3 == bJ {
		goto D
	}
	if o == 0 {
		goto D
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c2 != c&255 {
		goto az
	}
	B = n
	C = o
e:
	ae = B
	bV = C
aA:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c8 != c&255 {
		goto aB
	}
	bX = ae
aC:
	if bX == 0 {
		goto aD
	}
	c9 = int32(int64(bI) | int64(bG))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(c9)
	j = A
	u = s
	r = d
	goto d
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aK = cZ
	goto av
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bY == 19619052 {
		goto E
	}
	da = Fn2866(m, bY, 19619052)
	a = m.M
	if da != 0 {
		goto E
	}
	db = Fn4492(m)
	a = m.M
	aO = 0
aE:
	if aO == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	de = Fn4454(m, dd, 16938398, b+16)
	a = m.M
	goto a
j:
	bX = 0
	goto aC
c:
	if p == 0 {
		goto j
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c6 == c&255 {
		aN = g
		ad = h
		goto F
	}
	if uint32(h) < 4 {
		aN = g
		ad = h
		goto F
	}
	ac = g
	aL = h
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bS = c7 ^ c&255*16843009
	bT = -2139062144
	if (16843008-bS|bS)&bT != bT {
		B = ac
		C = aL
		goto e
	}
	bU = ac + 4
	aM = aL + -4
	if 3 < uint32(aM) {
		ac = bU
		aL = aM
		goto aF
	}
	aN = bU
	ad = aM
F:
	if ad == 0 {
		goto j
	}
	B = aN
	C = ad
	goto e
D:
	p = base.B2i32(o != bJ)
	g = n
	h = o
	goto c
az:
	N = o + -1
	bK = 0
	bL = base.B2i32(N != bK)
	O = n + 1
	if O&3 == bK {
		p = bL
		g = O
		h = N
		goto c
	}
	if N == 0 {
		p = bL
		g = O
		h = N
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c3 == c&255 {
		B = O
		C = N
		goto e
	}
	P = o + -2
	bM = 0
	bN = base.B2i32(P != bM)
	Q = n + 2
	if Q&3 == bM {
		p = bN
		g = Q
		h = P
		goto c
	}
	if P == 0 {
		p = bN
		g = Q
		h = P
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c4 == c&255 {
		B = Q
		C = P
		goto e
	}
	R = o + -3
	bO = 0
	bP = base.B2i32(R != bO)
	bQ = 3
	S = n + bQ
	if S&bQ == bO {
		p = bP
		g = S
		h = R
		goto c
	}
	if R == 0 {
		p = bP
		g = S
		h = R
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c5 == c&255 {
		B = S
		C = R
		goto e
	}
	bR = o + -4
	p = base.B2i32(bR != 0)
	g = n + 4
	h = bR
	goto c
aB:
	bW = bV + -1
	if bW != 0 {
		ae = ae + 1
		bV = bW
		goto aA
	}
	goto j
E:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aO = dc
	goto aE
ax:
	bZ = 538976288
	goto ay
an:
	dj = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dj)
	if i != -2 {
		goto aG
	}
	t = d + 1
	goto g
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b2 == 19619052 {
		goto G
	}
	df = Fn2866(m, b2, 19619052)
	a = m.M
	if df != 0 {
		goto G
	}
	dg = Fn4492(m)
	a = m.M
	aR = 0
aH:
	if aR == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn4467(m, di, 16849027)
	a = m.M
	goto a
ak:
	aP = i
	goto al
G:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aR = dh
	goto aH
aG:
	dk = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(dk)
	if aQ == 2 {
		t = d + 2
		goto g
	}
	dl = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(dl)
	if i == 0 {
		t = d + 3
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(q)
	t = d + 4
	goto g
ao:
	if b0|(base.B2i32(aQ != 4)|base.B2i32(q != 0)) != 0 {
		goto aI
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b4 == 19619052 {
		goto H
	}
	dm = Fn2866(m, b4, 19619052)
	a = m.M
	if dm != 0 {
		goto H
	}
	dn = Fn4492(m)
	a = m.M
	aS = 0
aJ:
	if aS == 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn4467(m, dp, 16809698)
	a = m.M
	goto a
aI:
	aT = 0
	if i <= aT {
		goto aK
	}
	j = 0
	u = aT
	r = t
	goto d
H:
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aS = do
	goto aJ
aK:
	b5 = 1 - aP
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[124])))
	dq = base.I32_div_u_s(q&(int32(-1)<<(uint(b5<<3)%32)), b6)
	dr = base.I32_div_u_s(q, b6)
	if dq == dr {
		j = 0
		u = aT
		r = t
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b7 == 19619052 {
		goto I
	}
	ds = Fn2866(m, b7, 19619052)
	a = m.M
	if ds != 0 {
		goto I
	}
	dt = Fn4492(m)
	a = m.M
	aU = 0
aL:
	if aU == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn4467(m, dv, 16805849)
	a = m.M
	goto a
I:
	du = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aU = du
	goto aL
ap:
	aX = aW + 16
	goto z
A:
	goto ar
aq:
	Fn2582(m, e)
	a = m.M
	goto A
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bD, f, bE, az, B, aA, C, aB, bF, bG, aC, aD, aE, aF, ag int32
	var aG, aH, ah, aI, aJ, ai, aK, aL, aM, aN, bH, aO, V, u, D, c int32
	var b, aP, bI, E, aQ, aR, F, bJ, G, aS, aT, H, bK, I, aU, aV int32
	var aW, J, bL, aX, p, i, j, bM, W, aj, bN, aY, aZ, a0, ak, al int32
	var X, v, w, Y, a1, bO, a2, am, bP, s, a3, a4, an, ao, k, n int32
	var a5, g, a6, a7, a8, bQ, a9, ba, K, bR, bb, bc, bd, be, ap, bf int32
	var bg, x, bS, bh, bi, bj, bk, bl, Z, aa, aq, bm, bT, bU, h, ar int32
	var o, q, d, ab, e, bn, bo, bp, bV, bq, bW, as, bX, L, ac, at int32
	var bY, br, bs, bZ, b0, bt, N, b1, au, bu, ad, b2, b3, b4, O, b5 int32
	var av, b6, bv, b7, y, b8, b9, bw, ca, aw, cb, cc, ae, P, Q, bx int32
	var by, cd, R, af, S, bz, bA, ce, cf, l, z, cg, ch, ci, cj, ck int32
	var t, bB, cl, bC, T, ax, A, r, cm int32
	var U int64
	_, _, _ = bQ, bU, cf
	ay = 0
	bD = m.G0
	f = bD - 64
	m.G0 = f
	if l3 == ay {
		az = ay
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	az = bE
D:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	if l3 != 0 {
		goto t
	}
	if l1 == 0 {
		goto t
	}
	if uint32(l2+-1) < 4 {
		C = l1
		goto E
	}
t:
	B = 0
	aA = Fn4625(m, l1, l2, B, l3, 19870972, 1, 4, B, B, f+48)
	a = m.M
	if aA == B {
		r = B
		goto a
	}
	C = aA
E:
	aB = 0
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = Fn524(m, bF, f, aB)
	a = m.M
	if bG != 0 {
		r = aB
		goto a
	}
	aC = az + l2
	aD = aC + -1
	if aD != 0 {
		goto F
	}
	aK = 0
	aL = 1
G:
	V = aK
	u = aL
	D = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = 0
	if c&3 == aP {
		goto v
	}
	if b == 0 {
		goto v
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 10 {
		goto H
	}
	v = c
	w = b
e:
	Y = v
	a1 = w
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bO != 10 {
		goto J
	}
	am = Y
K:
	if uint32(am) <= uint32(c) {
		s = 1
		goto L
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	s = base.B2i32(bP != 13)
L:
	if b < 1 {
		goto M
	}
	if s != 0 {
		goto N
	}
	a3 = 6
O:
	if s != 0 {
		goto P
	}
	a4 = 4
Q:
	an = 0
	ao = an
	k = an
	n = an
R:
	a5 = c + k
	g = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if 126 < uint32(g) {
		goto b
	}
	if g == 61 {
		goto b
	}
	if base.B2i32(D != 0)&base.B2i32(g == 95) != 0 {
		goto b
	}
	if g != 46 {
		goto i
	}
	if n != 0 {
		goto i
	}
	a6 = k + 1
	if a6 == b {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+a6))))
	if 13 < uint32(a7) {
		goto i
	}
	if int32(1)<<(uint(a7)%32)&9217 != 0 {
		goto b
	}
i:
	if u != 0 {
		goto S
	}
	switch g + -9 {
	case 0, 23:
		goto j
	case 1, 4:
		goto b
	default:
	}
T:
	if 32 < uint32(g) {
		goto g
	}
U:
	switch g + -10 {
	case 0, 3:
		goto g
	default:
	}
	if V != 0 {
		goto b
	}
	if g == 9 {
		goto g
	}
	if g == 32 {
		goto g
	}
b:
	a8 = 3
	bQ = base.B2i32(uint32(n+-73) < 4294967220)
	if uint32(n+-73) < 4294967220 {
		goto V
	}
	a9 = n + a8
W:
	if uint32(n+-73) < 4294967220 {
		goto X
	}
	ba = 3
Y:
	Z = k + 1
	aa = ba
	aq = a9
w:
	if aa^2147483647 < ao {
		goto Z
	}
	bm = aa + ao
	if b <= Z {
		goto aa
	}
	ao = bm
	k = Z
	n = aq
	goto R
a:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cm == 0 {
		goto ab
	}
	Fn519(m, f)
	a = m.M
ab:
	m.G0 = f + 64
	return r
x:
	aN = 0
	bH = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aO = Fn2345(m, bH)
	a = m.M
	if aO < aN {
		r = aN
		goto a
	}
	V = ah
	u = aM
	D = aO
	goto u
F:
	aE = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if aE != 0 {
		goto ac
	}
	aH = aD
	ah = 0
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aI != 0 {
		goto ae
	}
	aM = 1
	goto x
ac:
	aF = 0
	ag = Fn2345(m, aE)
	a = m.M
	if ag < aF {
		r = aF
		goto a
	}
	aG = aC + -2
	if aG != 0 {
		aH = aG
		ah = ag
		goto ad
	}
	V = ag
	u = 1
	D = 0
	goto u
ae:
	aJ = 0
	ai = Fn2345(m, aI)
	a = m.M
	if ai < aJ {
		r = aJ
		goto a
	}
	if 2 <= uint32(aH) {
		aM = ai
		goto x
	}
	aK = ah
	aL = ai
	goto G
k:
	am = 0
	goto K
c:
	if p == 0 {
		goto k
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bM == 10 {
		al = i
		X = j
		goto y
	}
	if uint32(j) < 4 {
		al = i
		X = j
		goto y
	}
	W = i
	aj = j
af:
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	aY = bN ^ 168430090
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		v = W
		w = aj
		goto e
	}
	a0 = W + 4
	ak = aj + -4
	if 3 < uint32(ak) {
		W = a0
		aj = ak
		goto af
	}
	al = a0
	X = ak
y:
	if X == 0 {
		goto k
	}
	v = al
	w = X
	goto e
v:
	p = base.B2i32(b != aP)
	i = c
	j = b
	goto c
H:
	E = b + -1
	aQ = 0
	aR = base.B2i32(E != aQ)
	F = c + 1
	if F&3 == aQ {
		p = aR
		i = F
		j = E
		goto c
	}
	if E == 0 {
		p = aR
		i = F
		j = E
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bJ == 10 {
		v = F
		w = E
		goto e
	}
	G = b + -2
	aS = 0
	aT = base.B2i32(G != aS)
	H = c + 2
	if H&3 == aS {
		p = aT
		i = H
		j = G
		goto c
	}
	if G == 0 {
		p = aT
		i = H
		j = G
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bK == 10 {
		v = H
		w = G
		goto e
	}
	I = b + -3
	aU = 0
	aV = base.B2i32(I != aU)
	aW = 3
	J = c + aW
	if J&aW == aU {
		p = aV
		i = J
		j = I
		goto c
	}
	if I == 0 {
		p = aV
		i = J
		j = I
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bL == 10 {
		v = J
		w = I
		goto e
	}
	aX = b + -4
	p = base.B2i32(aX != 0)
	i = c + 4
	j = aX
	goto c
J:
	a2 = a1 + -1
	if a2 != 0 {
		Y = Y + 1
		a1 = a2
		goto I
	}
	goto k
z:
	if -1 < l {
		goto ag
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, ch, 16883995)
	a = m.M
	A = cg
f:
	Fn2582(m, z)
	a = m.M
	r = A
	goto a
A:
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = Fn1228(m, ce)
	a = m.M
	r = 0
	goto a
M:
	bz = 0
	bA = Fn2580(m, 1, bz)
	a = m.M
	if bA != 0 {
		l = bz
		z = bA
		goto z
	}
	goto A
N:
	a3 = 5
	goto O
P:
	a4 = 3
	goto Q
aa:
	h = Fn2580(m, 1, bm)
	a = m.M
	if h == 0 {
		goto A
	}
	ar = 0
	o = ar
	q = ar
	d = ar
ah:
	ab = c + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 126 < uint32(e) {
		goto d
	}
	if e == 61 {
		goto d
	}
	if base.B2i32(D != 0)&base.B2i32(e == 95) != 0 {
		goto d
	}
	if e != 46 {
		goto l
	}
	if q != 0 {
		goto l
	}
	bn = 0
	bo = o + 1
	if bo == b {
		L = d
		ac = bn
		goto m
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+bo))))
	if 13 < uint32(bp) {
		goto l
	}
	if int32(1)<<(uint(bp)%32)&9217 != 0 {
		L = d
		ac = bn
		goto m
	}
l:
	if u != 0 {
		goto ai
	}
	switch e + -9 {
	case 0, 23:
		goto n
	case 1, 4:
		goto d
	default:
	}
aj:
	if 32 < uint32(e) {
		goto h
	}
ak:
	switch e + -10 {
	case 0, 3:
		goto h
	default:
	}
	if V != 0 {
		goto d
	}
	if e == 9 {
		goto h
	}
	if e == 32 {
		goto h
	}
d:
	if uint32(q+-73) <= 4294967219 {
		goto al
	}
	L = d
	ac = q
m:
	at = h + L
	bY = 61
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bY)
	br = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(at+br))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(at+2))) = uint8(b0)
	bt = 3
	R = o + br
	af = ac + bt
	S = L + bt
o:
	if R < b {
		o = R
		q = af
		d = S
		goto ah
	}
	l = S
	z = h
	goto z
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = Fn1228(m, bT)
	a = m.M
	r = 0
	goto a
g:
	if u != 0 {
		goto am
	}
	x = k + 1
p:
	if x == b {
		bk = 1
		bl = n
		goto an
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	bh = base.B2i32(bS != 10) & base.B2i32(uint32(n+-75) < 4294967220)
	if bh != 0 {
		goto ao
	}
	bi = 1
ap:
	if bh != 0 {
		goto aq
	}
	bj = n
ar:
	bk = bi
	bl = bj
an:
	Z = x
	aa = bk
	aq = bl + 1
	goto w
j:
	if k+1 != b {
		goto U
	}
	goto b
S:
	if g == 32 {
		goto j
	}
	if g != 9 {
		goto T
	}
	goto j
V:
	a9 = a8
	goto W
X:
	ba = a3
	goto Y
am:
	if g == 10 {
		goto as
	}
	K = k + 1
	if b <= K {
		x = K
		goto p
	}
	if g != 13 {
		x = K
		goto p
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	if bR != 10 {
		x = K
		goto p
	}
as:
	if k != 0 {
		goto at
	}
	ap = 0
au:
	if s != 0 {
		goto av
	}
	bf = ap + 2
aw:
	if g != 13 {
		goto ax
	}
	bg = k + 2
ay:
	Z = bg
	aa = bf
	aq = 0
	goto w
at:
	bb = 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(a5+-1))))
	if bc == 9 {
		goto az
	}
	bd = 0
aA:
	if bc == 32 {
		goto aB
	}
	be = bd
aC:
	ap = be
	goto au
az:
	bd = bb
	goto aA
aB:
	be = bb
	goto aC
av:
	bf = ap | 1
	goto aw
ax:
	bg = k + 1
	goto ay
ao:
	bi = a4
	goto ap
aq:
	bj = 0
	goto ar
h:
	if u != 0 {
		goto aD
	}
	y = o + 1
q:
	if y == b {
		ae = q
		P = d
		Q = e
		goto r
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
	if b8 == 10 {
		ae = q
		P = d
		Q = e
		goto r
	}
	if 4294967219 < uint32(q+-75) {
		ae = q
		P = d
		Q = e
		goto r
	}
	b9 = 61
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(b9)
	bw = d + 1
	if s != 0 {
		aw = bw
		goto aE
	}
	ca = 13
	*(*uint8)(unsafe.Add(a, uint32(h+bw))) = uint8(ca)
	aw = d + 2
aE:
	cb = 10
	*(*uint8)(unsafe.Add(a, uint32(h+aw))) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ae = 0
	P = aw + 1
	Q = cc
r:
	bx = h + P
	by = 1
	if D == 0 {
		goto B
	}
	if Q&255 != 32 {
		goto B
	}
	cd = 95
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(cd)
aF:
	R = y
	af = ae + by
	S = P + by
	goto o
n:
	if o+1 != b {
		goto ak
	}
	goto d
ai:
	if e == 32 {
		goto n
	}
	if e != 9 {
		goto aj
	}
	goto n
al:
	bV = 61
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(bV)
	bq = d + 1
	if s != 0 {
		as = bq
		goto aG
	}
	bW = 13
	*(*uint8)(unsafe.Add(a, uint32(h+bq))) = uint8(bW)
	as = d + 2
aG:
	bX = 10
	*(*uint8)(unsafe.Add(a, uint32(h+as))) = uint8(bX)
	L = as + 1
	ac = 0
	goto m
aD:
	if e == 10 {
		goto aH
	}
	N = o + 1
	if b <= N {
		y = N
		goto q
	}
	if e != 13 {
		y = N
		goto q
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	if b1 != 10 {
		y = N
		goto q
	}
aH:
	if d != 0 {
		goto aI
	}
	O = 0
C:
	if s != 0 {
		av = O
		goto aJ
	}
	b5 = 13
	*(*uint8)(unsafe.Add(a, uint32(h+O))) = uint8(b5)
	av = O + 1
aJ:
	b6 = 10
	*(*uint8)(unsafe.Add(a, uint32(h+av))) = uint8(b6)
	bv = av + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b7 != 13 {
		goto aK
	}
	R = o + 2
	af = 0
	S = bv
	goto o
aI:
	au = h + d
	bu = au + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if ad == 32 {
		goto aL
	}
	if ad != 9 {
		O = d
		goto C
	}
aL:
	b2 = 61
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(au+1))) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(b4)
	O = d + 2
	goto C
aK:
	R = o + 1
	af = 0
	S = bv
	goto o
B:
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(Q)
	goto aF
ag:
	if z == 0 {
		goto aM
	}
	if l == 1 {
		ci = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		A = ci*24 + 19690980
		goto f
	}
aM:
	if l == 0 {
		A = 19690960
		goto f
	}
	if !(uint32(l) < 2147483631) {
		cj = 0
		ck = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ck, 16905618)
		a = m.M
		A = cj
		goto f
	}
	t = Fn2589(m, l+17)
	a = m.M
	if t == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19575216
	bB = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bB + 1
aO:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = l
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(t+l+16))) = uint8(cl)
	T = t
aP:
	if z == 0 {
		ax = T
		goto s
	}
	if l == 0 {
		ax = T
		goto s
	}
	base.MemoryCopy(m, T+16, z, l)
	A = T
	goto f
s:
	A = ax
	goto f
aN:
	bC = Fn4493(m)
	a = m.M
	if bC != 0 {
		T = bC
		goto aP
	}
	ax = 0
	goto s
}
func Fn6921(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, az, aA, aB, b, c, w, x, y, d, z, A, B, e, C, D int32
	var E, f, F, G, H, g, I, J, K, h, L, N, O, i, P, Q int32
	var R, j, S, T, U, k, V, W, X, l, Y, Z, aa, n, ab, ac int32
	var ad, o, ae, af, ag, p, ah, ai, aj, q, ak, al, am, r, an, ao int32
	var ap, s, aq, ar, as, t, at, au, av, u, aw, ax, ay int32
	_ = aA
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 19619052 {
		goto s
	}
	az = Fn2866(m, v, 19619052)
	a = m.M
	if az != 0 {
		goto s
	}
	aA = Fn4492(m)
	a = m.M
	b = 0
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	y = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	B = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	E = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	H = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	K = b + 28
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	O = b + 32
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	R = b + 40
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	U = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	X = b + 44
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	aa = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	ad = b + 20
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	ag = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	aj = b + 52
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	am = b + 56
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	ap = b + 60
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto p
	}
	Fn2323(m, s)
	a = m.M
p:
	as = b + 64
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto q
	}
	Fn2323(m, t)
	a = m.M
q:
	av = b + 68
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto r
	}
	Fn2323(m, u)
	a = m.M
r:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b+72))) = ay
	return ay
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = aB
	goto t
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, bU, bV, bW, et, eu, aZ, bX, ah, ai, ev, ew, ex, ey, bY int32
	var p, q, bZ, b0, b1, ez, eA, a0, b2, aj, ak, eB, eC, eD, eE, b3 int32
	var r, s, b4, b5, b6, eF, eG, a1, b7, al, am, eH, eI, eJ, eK, b8 int32
	var t, u, b9, ca, cb, eL, eM, a2, cc, an, ao, eN, eO, eP, eQ, cd int32
	var v, w, ce, cf, cg, eR, eS, a3, ch, ap, aq, eT, eU, eV, eW, ci int32
	var x, y, cj, ck, cl, eX, eY, a4, cm, ar, as, eZ, e0, e1, e2, cn int32
	var z, A, co, cp, cq, e3, e4, a5, cr, at, au, e5, e6, e7, e8, a6 int32
	var a7, av, cs, ct, cu, cv, a8, a9, ba, cw, cx, cy, bb, bc, cz, cA int32
	var cB, cC, bd, W, cD, cE, B, be, cF, cG, bf, cH, cI, cJ, X, bg int32
	var cK, bh, cL, bi, Y, e9, fa, fb, cM, bj, cN, cO, cP, cQ, bk, bl int32
	var cR, cS, cT, cU, bm, cV, bn, bo, cW, cX, cY, bp, fc, e, fd, fe int32
	var ff, fg, cZ, c0, C, D, c1, c2, c3, fh, fi, bq, c4, aw, ax, fj int32
	var fk, fl, fm, ay, c5, fn, fo, fp, fq, c6, c7, fr, fs, ft, fu, c8 int32
	var c9, da, az, aA, db, E, F, dc, dd, de, fv, fw, br, df, aB, aC int32
	var fx, fy, fz, fA, dg, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, dh, di, dj, Z, aa, dk, G, H, dl, dm, dn, fN, fO, bs, do int32
	var aD, aE, fP, fQ, fR, fS, fT, fU, fV, fW, dp, dq, dr, ds, dt, du int32
	var I, J, dv, dw, dx, fX, fY, bt, dy, aF, aG, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, dz, dA, dB, bu, aH, dC, K, L, dD, dE, dF, f7, f8 int32
	var bv, dG, aI, aJ, f9, ga, gb, gc, dH, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, dI, g, h int32
	var aK, bw, bx, by, aL, i, gy, aM, gz, aN, gA, dJ, aO, gB, bz, N int32
	var dK, dL, dM, dN, bA, dO, dP, dQ, bB, dR, dS, gC, ab, O, bC, P int32
	var Q, dT, dU, dV, gD, gE, bD, dW, ac, ad, gF, gG, gH, gI, bE, dX int32
	var dY, aP, aQ, dZ, d0, d1, bF, bG, bH, bI, bJ, aR, j, gJ, aS, gK int32
	var aT, gL, d2, aU, gM, bK, R, d3, d4, d5, d6, bL, d7, d8, d9, bM int32
	var ea, eb, gN, ae, S, bN, T, U, ec, ed, ee, gO, gP, bO, ef, af int32
	var ag, gQ, gR, gS, gT, bP, eg, eh, aV, aW, ei, bQ, ej, ek, l, V int32
	var bR, el, gU, em, bS, en, eo, gV, aX, aY, ep, eq, er, b, f, c int32
	var gW, d, bT, k, es int32
	n = l0
	o = 17031719
	bU = 16
C:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bV == 0 {
		ah = n
		ai = o
		goto l
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bW == 0 {
		ah = n
		ai = o
		goto l
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[27]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[27]))))
	if et != eu {
		ah = n
		ai = o
		goto l
	}
	aZ = 1
	bX = bU + -1
	if aZ < bX {
		n = n + aZ
		o = o + aZ
		bU = bX
		goto C
	}
	ah = l0 + 15
	ai = 17031734
l:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[27]))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[27]))))
	if ew-ey == 0 {
		goto D
	}
	bY = 22
	p = l0
	q = 17003059
	bZ = bY
E:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b0 == 0 {
		aj = p
		ak = q
		goto m
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if b1 == 0 {
		aj = p
		ak = q
		goto m
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[27]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[27]))))
	if ez != eA {
		aj = p
		ak = q
		goto m
	}
	a0 = 1
	b2 = bZ + -1
	if a0 < b2 {
		p = p + a0
		q = q + a0
		bZ = b2
		goto E
	}
	aj = l0 + 21
	ak = 17003080
m:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[27]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[27]))))
	if eC-eE != 0 {
		goto F
	}
	l = bY
	V = 1
e:
	bR = -1
	if uint32(l1-l+-7) < 4294967293 {
		b = bR
		goto n
	}
	el = l0 + l
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if gU == 48 {
		b = bR
		goto n
	}
	em = 0
	bS = el
	en = l - l1
G:
	eo = em << 4
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[126]))))
	if 9 < uint32((aX+-48)&255) {
		goto H
	}
	aY = aX + eo + -48
I:
	ep = 1
	eq = en + ep
	if eq != 0 {
		em = aY
		bS = bS + ep
		en = eq
		goto G
	}
	if 1114111 < aY {
		goto J
	}
	er = aY
K:
	b = er
n:
	f = -1
	if uint32(b) < 13312 {
		d = f
		goto b
	}
	if uint32(b) <= 19903 {
		goto L
	}
	if uint32(b) < 19968 {
		d = f
		goto b
	}
	if 40960 <= uint32(b) {
		goto M
	}
	c = 18519196
a:
	gW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = gW
b:
	if d == V {
		bT = b
		goto o
	}
	return 0
d:
	return k
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bT
	k = 1
	goto d
D:
	e = l0 + 16
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[27]))))
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[27]))))
	cZ = fe - fg
	c0 = 2
	C = e
	D = 16968424
	c1 = c0
N:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if c2 == 0 {
		aw = C
		ax = D
		goto p
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if c3 == 0 {
		aw = C
		ax = D
		goto p
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[27]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[27]))))
	if fh != fi {
		aw = C
		ax = D
		goto p
	}
	bq = 1
	c4 = c1 + -1
	if bq < c4 {
		C = C + bq
		D = D + bq
		c1 = c4
		goto N
	}
	aw = l0 + 17
	ax = 16968425
p:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[27]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[27]))))
	if fk-fm == 0 {
		g = c0
		h = 1
		goto c
	}
	if cZ != 0 {
		goto O
	}
	ay = 0
P:
	c5 = 1
	if cZ == 0 {
		az = c5
		aA = ay
		goto A
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[27]))))
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+uint32(_consts[27]))))
	c6 = fo - fq
	if c6 != 0 {
		goto Q
	}
	if c6 != 0 {
		goto R
	}
	c7 = 2
S:
	az = c5
	aA = c7
A:
	db = 2
	E = e
	F = 16973607
	dc = db
T:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dd == 0 {
		aB = E
		aC = F
		goto q
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if de == 0 {
		aB = E
		aC = F
		goto q
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[27]))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[27]))))
	if fv != fw {
		aB = E
		aC = F
		goto q
	}
	br = 1
	df = dc + -1
	if br < df {
		E = E + br
		F = F + br
		dc = df
		goto T
	}
	aB = l0 + 17
	aC = 16973608
q:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[27]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[27]))))
	if fy-fA != 0 {
		goto U
	}
	g = db
	h = 4
c:
	aK = e + g
	bw = 0
	bx = -1
	by = 18421796
	aL = -1
V:
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	if i&3 == 0 {
		N = i
		goto f
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gy != 0 {
		goto W
	}
	O = i - i
X:
	if O <= aL {
		aP = bx
		aQ = aL
		goto Y
	}
	if O != 0 {
		goto Z
	}
	bE = 0
aa:
	if bE != 0 {
		goto ab
	}
	dX = bw
ac:
	if bE != 0 {
		goto ad
	}
	dY = O
ae:
	aP = dX
	aQ = dY
Y:
	dZ = bw + 1
	if dZ != 21 {
		bw = dZ
		bx = aP
		by = by + 12
		aL = aQ
		goto V
	}
	d0 = -1
	d1 = 0
	if aQ == d0 {
		goto af
	}
	bF = aQ
ag:
	bG = aK + bF
	bH = d1
	bI = 18421800
	bJ = -1
	aR = d0
ah:
	j = *(*int32)(unsafe.Add(a, uint32(bI)))
	if j&3 == 0 {
		R = j
		goto g
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gJ != 0 {
		goto ai
	}
	S = j - j
aj:
	if S <= aR {
		aV = bJ
		aW = aR
		goto ak
	}
	if S != 0 {
		goto al
	}
	bP = 0
am:
	if bP != 0 {
		goto an
	}
	eg = bH
ao:
	if bP != 0 {
		goto ap
	}
	eh = S
aq:
	aV = eg
	aW = eh
ak:
	ei = bH + 1
	if ei != 28 {
		bH = ei
		bI = bI + 12
		bJ = aV
		aR = aW
		goto ah
	}
	bQ = 0
	if h == -1 {
		k = bQ
		goto d
	}
	if aP == -1 {
		k = bQ
		goto d
	}
	if aV == -1 {
		k = bQ
		goto d
	}
	ej = 0
	if aW == -1 {
		goto ar
	}
	ek = aW
as:
	if g+bF+ek+16 != l1 {
		k = ej
		goto d
	}
	bT = (aP+h*21)*28 + aV + 44032
	goto o
F:
	b3 = 17
	r = l0
	s = 17003041
	b4 = b3
at:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if b5 == 0 {
		al = r
		am = s
		goto r
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if b6 == 0 {
		al = r
		am = s
		goto r
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[27]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[27]))))
	if eF != eG {
		al = r
		am = s
		goto r
	}
	a1 = 1
	b7 = b4 + -1
	if a1 < b7 {
		r = r + a1
		s = s + a1
		b4 = b7
		goto at
	}
	al = l0 + 16
	am = 17003057
r:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[27]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[27]))))
	if eI-eK == 0 {
		l = b3
		V = 2
		goto e
	}
	b8 = 28
	t = l0
	u = 17003012
	b9 = b8
au:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ca == 0 {
		an = t
		ao = u
		goto s
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cb == 0 {
		an = t
		ao = u
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[27]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[27]))))
	if eL != eM {
		an = t
		ao = u
		goto s
	}
	a2 = 1
	cc = b9 + -1
	if a2 < cc {
		t = t + a2
		u = u + a2
		b9 = cc
		goto au
	}
	an = l0 + 27
	ao = 17003039
s:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[27]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[27]))))
	if eO-eQ == 0 {
		l = b8
		V = 3
		goto e
	}
	cd = 20
	v = l0
	w = 17002991
	ce = cd
av:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cf == 0 {
		ap = v
		aq = w
		goto t
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cg == 0 {
		ap = v
		aq = w
		goto t
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[27]))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[27]))))
	if eR != eS {
		ap = v
		aq = w
		goto t
	}
	a3 = 1
	ch = ce + -1
	if a3 < ch {
		v = v + a3
		w = w + a3
		ce = ch
		goto av
	}
	ap = l0 + 19
	aq = 17003010
t:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[27]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[27]))))
	if eU-eW == 0 {
		l = cd
		V = 4
		goto e
	}
	ci = 30
	x = l0
	y = 17002960
	cj = ci
aw:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ck == 0 {
		ar = x
		as = y
		goto u
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cl == 0 {
		ar = x
		as = y
		goto u
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[27]))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[27]))))
	if eX != eY {
		ar = x
		as = y
		goto u
	}
	a4 = 1
	cm = cj + -1
	if a4 < cm {
		x = x + a4
		y = y + a4
		cj = cm
		goto aw
	}
	ar = l0 + 29
	as = 17002989
u:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[27]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[27]))))
	if e0-e2 == 0 {
		l = ci
		V = 5
		goto e
	}
	cn = 16
	z = l0
	A = 17002943
	co = cn
ax:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cp == 0 {
		at = z
		au = A
		goto v
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cq == 0 {
		at = z
		au = A
		goto v
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[27]))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[27]))))
	if e3 != e4 {
		at = z
		au = A
		goto v
	}
	a5 = 1
	cr = co + -1
	if a5 < cr {
		z = z + a5
		A = A + a5
		co = cr
		goto ax
	}
	at = l0 + 15
	au = 17002958
v:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[27]))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[27]))))
	if e6-e8 == 0 {
		l = cn
		V = 6
		goto e
	}
	a6 = 0
	if l1 == a6 {
		cU = a6
		bm = a6
		goto ay
	}
	a7 = 0
	av = a7
	cs = a7
	ct = a7
az:
	cu = 0
	cv = cu
	a8 = cs
	a9 = cu
aA:
	ba = a8 + 1
	cw = int32(*(*int8)(unsafe.Add(a, uint32(a8)+uint32(_consts[129]))))
	cx = int32(int64(cw&255<<(uint(a9)%32)) | int64(cv))
	if cw < 0 {
		cv = cx
		a8 = ba
		a9 = a9 + 7
		goto aA
	}
	cy = 1
	bb = ba
	bc = ct
	cz = cy
	cA = ba
aB:
	cB = 0
	cC = cB
	bd = cB
	W = cA
aC:
	cD = W + 1
	cE = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[129]))))
	B = int32(int64(cE&127<<(uint(bd)%32)) | int64(cC))
	if cE < 0 {
		cC = B
		bd = bd + 7
		W = cD
		goto aC
	}
	be = 0
	if cz&base.B2i32(B == be) != 0 {
		k = be
		goto d
	}
	cF = 2
	cG = int32(uint32(B) >> (uint(cF) % 32))
	bf = cG + bb
	if B&cF == 0 {
		goto aD
	}
	cH = 1
	cK = av + cy
	bh = cH
	cL = B & cH
	bi = cD
aE:
	Y = 0
aF:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+Y)+uint32(_consts[129]))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+av+Y))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[126]))))
	if e9 != fb {
		goto aG
	}
	cM = Y + 1
	if bh != cM {
		Y = cM
		goto aF
	}
	bj = cK
aH:
	cN = bc + cx&1
	if uint32(bj) < uint32(l1) {
		av = bj
		cs = bf
		ct = cN
		goto az
	}
	cU = bf
	bm = cN
ay:
	cV = 0
	bn = cV
	bo = cU + 18519440
	cW = cV
aI:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	cY = int32(int64(cX&255<<(uint(bn)%32)) | int64(cW))
	if cX < 0 {
		bn = bn + 7
		bo = bo + 1
		cW = cY
		goto aI
	}
	bp = 0
	if cY&1 == bp {
		k = bp
		goto d
	}
	if bm < 0 {
		k = bp
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[130])))
	bT = fc
	goto o
B:
	cQ = 0
	bk = cQ
	bl = cG + bb + 18519440
	cR = cQ
aJ:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	cT = int32(int64(cS&127<<(uint(bk)%32)) | int64(cR))
	if cS < 0 {
		bk = bk + 7
		bl = bl + 1
		cR = cT
		goto aJ
	}
	bb = bf
	bc = int32(uint32(cT)>>1) + bc
	cz = 0
	cA = cO + cP
	goto aB
aK:
	if cI != 0 {
		k = be
		goto d
	}
	cO = X
	cP = cJ
	goto B
aG:
	if Y|cL == 0 {
		cO = bh
		cP = bi
		goto B
	}
	return 0
aD:
	cI = B & 1
	es = 2
	cJ = W + es
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[131]))))
	bg = av + X
	if uint32(X) < uint32(es) {
		goto aL
	}
	if uint32(l1) < uint32(bg) {
		goto aK
	}
aL:
	if X == 0 {
		bj = bg
		goto aH
	}
	cK = bg
	bh = X
	cL = cI
	bi = cJ
	goto aE
O:
	ay = -1
	goto P
Q:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[27]))))
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[27]))))
	c8 = fs - fu
	if c8 != 0 {
		goto aM
	}
	c9 = 3
aN:
	if c8 != 0 {
		goto aO
	}
	da = 1
aP:
	az = da
	aA = c9
	goto A
R:
	c7 = ay
	goto S
aM:
	c9 = ay
	goto aN
aO:
	da = -1
	goto aP
U:
	dg = 1
	if 0 < az {
		Z = aA
		aa = dg
		goto w
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[27]))))
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[27]))))
	if fC-fE != 0 {
		goto aQ
	}
	Z = 5
	aa = dg
w:
	dk = 2
	G = e
	H = 16974534
	dl = dk
aR:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dm == 0 {
		aD = G
		aE = H
		goto x
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dn == 0 {
		aD = G
		aE = H
		goto x
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[27]))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[27]))))
	if fN != fO {
		aD = G
		aE = H
		goto x
	}
	bs = 1
	do = dl + -1
	if bs < do {
		G = G + bs
		H = H + bs
		dl = do
		goto aR
	}
	aD = l0 + 17
	aE = 16974535
x:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[27]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[27]))))
	if fQ-fS != 0 {
		goto aS
	}
	g = dk
	h = 8
	goto c
aQ:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[27]))))
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[27]))))
	if fG-fI == 0 {
		Z = 6
		aa = 1
		goto w
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[27]))))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[27]))))
	dh = fK - fM
	if dh != 0 {
		goto aT
	}
	di = 7
aU:
	if dh != 0 {
		goto aV
	}
	dj = 1
aW:
	Z = di
	aa = dj
	goto w
aT:
	di = aA
	goto aU
aV:
	dj = az
	goto aW
aS:
	if 0 < aa {
		ds = 1
		dt = Z
		goto aX
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[27]))))
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[27]))))
	dp = fU - fW
	if dp != 0 {
		goto aY
	}
	dq = 9
aZ:
	if dp != 0 {
		goto a0
	}
	dr = 1
a1:
	ds = dr
	dt = dq
aX:
	du = 2
	I = e
	J = 16955639
	dv = du
a2:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dw == 0 {
		aF = I
		aG = J
		goto y
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dx == 0 {
		aF = I
		aG = J
		goto y
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[27]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[27]))))
	if fX != fY {
		aF = I
		aG = J
		goto y
	}
	bt = 1
	dy = dv + -1
	if bt < dy {
		I = I + bt
		J = J + bt
		dv = dy
		goto a2
	}
	aF = l0 + 17
	aG = 16955640
y:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[27]))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[27]))))
	if f0-f2 != 0 {
		goto a3
	}
	g = du
	h = 10
	goto c
aY:
	dq = Z
	goto aZ
a0:
	dr = aa
	goto a1
a3:
	if -1 < ds {
		bu = dt
		aH = 1
		goto a4
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[27]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[27]))))
	dz = f4 - f6
	if dz != 0 {
		goto a5
	}
	dA = 12
a6:
	if dz != 0 {
		goto a7
	}
	dB = 1
a8:
	bu = dA
	aH = dB
a4:
	dC = 2
	K = e
	L = 16966967
	dD = dC
a9:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dE == 0 {
		aI = K
		aJ = L
		goto z
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dF == 0 {
		aI = K
		aJ = L
		goto z
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[27]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[27]))))
	if f7 != f8 {
		aI = K
		aJ = L
		goto z
	}
	bv = 1
	dG = dD + -1
	if bv < dG {
		K = K + bv
		L = L + bv
		dD = dG
		goto a9
	}
	aI = l0 + 17
	aJ = 16966968
z:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[27]))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[27]))))
	if ga-gc != 0 {
		goto ba
	}
	g = dC
	h = 13
	goto c
a5:
	dA = 11
	goto a6
a7:
	dB = 0
	goto a8
ba:
	dH = 1
	if 0 < aH {
		g = dH
		h = bu
		goto c
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[27]))))
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[27]))))
	if ge-gg == 0 {
		g = dH
		h = 14
		goto c
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[27]))))
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[27]))))
	if gi-gk == 0 {
		g = 1
		h = 15
		goto c
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[27]))))
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[27]))))
	if gm-gp == 0 {
		g = 1
		h = 16
		goto c
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[27]))))
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[27]))))
	if gr-gt == 0 {
		g = 1
		h = 17
		goto c
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+uint32(_consts[27]))))
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[27]))))
	if gv-gx == 0 {
		g = 1
		h = 18
		goto c
	}
	if aH == -1 {
		goto bb
	}
	dI = aH
bc:
	g = dI
	h = bu
	goto c
bb:
	dI = 0
	goto bc
h:
	O = ab - i
	goto X
f:
	dK = N + -5
	dL = N + -4
bd:
	dM = 4
	dN = dK + dM
	bA = dL + dM
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	dP = -2139062144
	if (16843008-dO|dO)&dP == dP {
		dK = dN
		dL = bA
		goto bd
	}
	dQ = dN
	bB = bA
be:
	dR = 1
	dS = dQ + dR
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if gC != 0 {
		dQ = dS
		bB = bB + dR
		goto be
	}
	ab = dS
	goto h
W:
	aM = i + 1
	if aM&3 == 0 {
		N = aM
		goto f
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gz == 0 {
		ab = aM
		goto h
	}
	aN = i + 2
	if aN&3 == 0 {
		N = aN
		goto f
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gA == 0 {
		ab = aN
		goto h
	}
	dJ = 3
	aO = i + dJ
	if aO&dJ == 0 {
		N = aO
		goto f
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if gB == 0 {
		ab = aO
		goto h
	}
	bz = i + 4
	if bz&3 != 0 {
		ab = bz
		goto h
	}
	N = bz
	goto f
Z:
	bC = O + -1
	if bC < 1 {
		ac = aK
		ad = i
		goto j
	}
	P = aK
	Q = i
	dT = O
bf:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dU == 0 {
		ac = P
		ad = Q
		goto j
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dV == 0 {
		ac = P
		ad = Q
		goto j
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[27]))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[27]))))
	if gD != gE {
		ac = P
		ad = Q
		goto j
	}
	bD = 1
	dW = dT + -1
	if bD < dW {
		P = P + bD
		Q = Q + bD
		dT = dW
		goto bf
	}
	ac = aK + bC
	ad = i + bC
j:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[27]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[27]))))
	bE = gG - gI
	goto aa
ab:
	dX = bx
	goto ac
ad:
	dY = aL
	goto ae
af:
	bF = d1
	goto ag
i:
	S = ae - j
	goto aj
g:
	d3 = R + -5
	d4 = R + -4
bg:
	d5 = 4
	d6 = d3 + d5
	bL = d4 + d5
	d7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	d8 = -2139062144
	if (16843008-d7|d7)&d8 == d8 {
		d3 = d6
		d4 = bL
		goto bg
	}
	d9 = d6
	bM = bL
bh:
	ea = 1
	eb = d9 + ea
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if gN != 0 {
		d9 = eb
		bM = bM + ea
		goto bh
	}
	ae = eb
	goto i
ai:
	aS = j + 1
	if aS&3 == 0 {
		R = aS
		goto g
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gK == 0 {
		ae = aS
		goto i
	}
	aT = j + 2
	if aT&3 == 0 {
		R = aT
		goto g
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gL == 0 {
		ae = aT
		goto i
	}
	d2 = 3
	aU = j + d2
	if aU&d2 == 0 {
		R = aU
		goto g
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gM == 0 {
		ae = aU
		goto i
	}
	bK = j + 4
	if bK&3 != 0 {
		ae = bK
		goto i
	}
	R = bK
	goto g
al:
	bN = S + -1
	if bN < 1 {
		af = bG
		ag = j
		goto k
	}
	T = bG
	U = j
	ec = S
bi:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ed == 0 {
		af = T
		ag = U
		goto k
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ee == 0 {
		af = T
		ag = U
		goto k
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[27]))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[27]))))
	if gO != gP {
		af = T
		ag = U
		goto k
	}
	bO = 1
	ef = ec + -1
	if bO < ef {
		T = T + bO
		U = U + bO
		ec = ef
		goto bi
	}
	af = bG + bN
	ag = j + bN
k:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[27]))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[27]))))
	bP = gR - gT
	goto am
an:
	eg = bJ
	goto ao
ap:
	eh = aR
	goto aq
ar:
	ek = ej
	goto as
H:
	if 5 < uint32((aX+-65)&255) {
		b = bR
		goto n
	}
	aY = eo + aX + -55
	goto I
J:
	er = -1
	goto K
L:
	c = 18519184
	goto a
M:
	if uint32(b) < 44032 {
		d = f
		goto b
	}
	if !(55204 <= uint32(b)) {
		c = 18519208
		goto a
	}
	if uint32(b) < 63744 {
		d = f
		goto b
	}
	if !(64110 <= uint32(b)) {
		c = 18519220
		goto a
	}
	if uint32(b) < 64112 {
		d = f
		goto b
	}
	if !(64218 <= uint32(b)) {
		c = 18519232
		goto a
	}
	if uint32(b) < 78944 {
		d = f
		goto b
	}
	if !(82939 <= uint32(b)) {
		c = 18519244
		goto a
	}
	if uint32(b) < 94208 {
		d = f
		goto b
	}
	if !(100352 <= uint32(b)) {
		c = 18519256
		goto a
	}
	if uint32(b) < 101120 {
		d = f
		goto b
	}
	if !(101590 <= uint32(b)) {
		c = 18519268
		goto a
	}
	if uint32(b) < 101631 {
		d = f
		goto b
	}
	if b == 101631 {
		c = 18519280
		goto a
	}
	if !(101663 <= uint32(b)) {
		c = 18519292
		goto a
	}
	if uint32(b) < 110960 {
		d = f
		goto b
	}
	if !(111356 <= uint32(b)) {
		c = 18519304
		goto a
	}
	if uint32(b) < 131072 {
		d = f
		goto b
	}
	if !(173792 <= uint32(b)) {
		c = 18519316
		goto a
	}
	if uint32(b) < 173824 {
		d = f
		goto b
	}
	if !(177984 <= uint32(b)) {
		c = 18519328
		goto a
	}
	if !(178206 <= uint32(b)) {
		c = 18519340
		goto a
	}
	if uint32(b) < 178208 {
		d = f
		goto b
	}
	if !(183982 <= uint32(b)) {
		c = 18519352
		goto a
	}
	if uint32(b) < 183984 {
		d = f
		goto b
	}
	if !(191457 <= uint32(b)) {
		c = 18519364
		goto a
	}
	if uint32(b) < 191472 {
		d = f
		goto b
	}
	if !(192094 <= uint32(b)) {
		c = 18519376
		goto a
	}
	if uint32(b) < 194560 {
		d = f
		goto b
	}
	if !(195102 <= uint32(b)) {
		c = 18519388
		goto a
	}
	if uint32(b) < 196608 {
		d = f
		goto b
	}
	if !(201547 <= uint32(b)) {
		c = 18519400
		goto a
	}
	if uint32(b) < 201552 {
		d = f
		goto b
	}
	if !(205744 <= uint32(b)) {
		c = 18519412
		goto a
	}
	if 210041 < uint32(b) {
		d = f
		goto b
	}
	c = 18519424
	goto a
}
func Fn7510(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, q, eD, bl, bm, bn, r, eE, bo, bp, s, eF, bq, br, t int32
	var eG, bs, bt, u, eH, bu, bv, v, eI, bw, bx, w, eJ, by, bz, x int32
	var eK, bA, bB, y, eL, bC, bD, z, eM, bE, bF, A, eN, bG, bH, B int32
	var eO, bI, bJ, C, eP, bK, bL, D, eQ, bM, bN, bO, E, eR, bP, bQ int32
	var F, eS, bR, bS, G, eT, bT, bU, H, eU, bV, bW, I, eV, bX, bY int32
	var J, eW, bZ, b0, b1, K, eX, b2, b3, b4, L, eY, b5, b6, N, eZ int32
	var b7, b8, O, e0, b9, ca, P, e1, cb, cc, cd, Q, e2, ce, cf, R int32
	var e3, cg, ch, S, e4, ci, cj, T, e5, ck, cl, U, e6, cm, cn, V int32
	var e7, co, cp, W, e8, cq, cr, X, e9, cs, ct, Y, fa, cu, cv, Z int32
	var fb, cw, cx, aa, fc, cy, cz, ab, fd, cA, cB, ac, fe, cC, cD, ad int32
	var ff, cE, cF, ae, fg, cG, cH, af, fh, cI, cJ, cK, ag, fi, cL, cM int32
	var ah, fj, cN, cO, ai, fk, cP, cQ, aj, fl, cR, cS, ak, fm, cT, cU int32
	var al, fn, cV, cW, am, fo, cX, cY, an, fp, cZ, c0, c1, ao, fq, c2 int32
	var c3, ap, fr, c4, c5, aq, fs, c6, c7, ar, ft, c8, c9, as, fu, da int32
	var db, at, fv, dc, dd, au, fw, de, df, av, fx, dg, dh, l, aE, di int32
	var fy, h, fz, fA, aF, dj, dk, dl, dm, dn, do, fB, aY, aZ, n, aG int32
	var dp, fC, i, fD, fE, aH, dq, dr, ds, dt, du, dv, fF, a0, a1, o int32
	var aI, dw, fG, j, fH, fI, aJ, dx, dy, dz, dA, dB, dC, fJ, a2, a3 int32
	var dD, fK, aK, dE, fL, fM, dF, fN, fO, dG, fP, fQ, fR, fS, aw, fT int32
	var a4, a5, dH, a6, fU, aL, dI, fV, fW, dJ, fX, fY, dK, fZ, f0, f1 int32
	var f2, ax, f3, dL, f4, a7, f5, aM, dM, f6, f7, dN, f8, f9, dO, ga int32
	var gb, gc, gd, ay, a8, ge, aN, dP, gf, gg, dQ, gh, gi, dR, gj, gk int32
	var gl, gm, az, a9, dS, ba, bb, gn, aO, dT, gp, gq, dU, gr, gs, dV int32
	var gt, gu, gv, gw, aA, bc, gx, aP, dW, gy, gz, dX, gA, gB, dY, gC int32
	var gD, gE, gF, aB, bd, gG, aQ, dZ, gH, gI, d0, gJ, gK, d1, gL, gM int32
	var gN, gO, aC, d2, d3, d4, gP, gQ, aR, d5, gR, gS, gT, d6, be, d7 int32
	var d8, aS, aT, gU, gV, d9, k, ea, eb, ec, ed, bf, ee, gW, ef, gX int32
	var d, aU, e, eg, gY, eh, gZ, aV, g0, aW, g1, ei, aX, g2, bg, p int32
	var ej, ek, el, em, bh, en, eo, ep, bi, eq, er, g3, aD, es, et, g int32
	var g4, g5, eu, g6, ev, bj, g7, g8, bk, ew, ex, ey, ez, eA, g9, ha int32
	var eB, eC, b int32
	_, _, _, _, _, _, _ = fR, f1, gc, gl, gv, gE, gN
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = -1
	q = Fn7508(m)
	a = m.M
	eD = Fn5134(m, l0, 16853394, q)
	a = m.M
	if q == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto k
	}
	Fn2323(m, q)
	a = m.M
k:
	if eD != 0 {
		b = c
		goto a
	}
	bn = 0
	r = Fn1784(m, bn)
	a = m.M
	eE = Fn5134(m, l0, 16966565, r)
	a = m.M
	if r == bn {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto l
	}
	Fn2323(m, r)
	a = m.M
l:
	if eE != 0 {
		b = c
		goto a
	}
	s = Fn1784(m, 4)
	a = m.M
	eF = Fn5134(m, l0, 16966560, s)
	a = m.M
	if s == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto m
	}
	Fn2323(m, s)
	a = m.M
m:
	if eF != 0 {
		b = c
		goto a
	}
	t = Fn1784(m, 2)
	a = m.M
	eG = Fn5134(m, l0, 16966555, t)
	a = m.M
	if t == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto n
	}
	Fn2323(m, t)
	a = m.M
n:
	if eG != 0 {
		b = c
		goto a
	}
	u = Fn1784(m, 1)
	a = m.M
	eH = Fn5134(m, l0, 16966550, u)
	a = m.M
	if u == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	if eH != 0 {
		b = c
		goto a
	}
	v = Fn1784(m, 32)
	a = m.M
	eI = Fn5134(m, l0, 16945326, v)
	a = m.M
	if v == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto p
	}
	Fn2323(m, v)
	a = m.M
p:
	if eI != 0 {
		b = c
		goto a
	}
	w = Fn1784(m, 67108864)
	a = m.M
	eJ = Fn5134(m, l0, 16944830, w)
	a = m.M
	if w == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto q
	}
	Fn2323(m, w)
	a = m.M
q:
	if eJ != 0 {
		b = c
		goto a
	}
	x = Fn1784(m, 268435456)
	a = m.M
	eK = Fn5134(m, l0, 16944821, x)
	a = m.M
	if x == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto r
	}
	Fn2323(m, x)
	a = m.M
r:
	if eK != 0 {
		b = c
		goto a
	}
	y = Fn1784(m, 335544320)
	a = m.M
	eL = Fn5134(m, l0, 16957074, y)
	a = m.M
	if y == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto s
	}
	Fn2323(m, y)
	a = m.M
s:
	if eL != 0 {
		b = c
		goto a
	}
	z = Fn1784(m, 4)
	a = m.M
	eM = Fn5134(m, l0, 16966774, z)
	a = m.M
	if z == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto t
	}
	Fn2323(m, z)
	a = m.M
t:
	if eM != 0 {
		b = c
		goto a
	}
	A = Fn1784(m, 1)
	a = m.M
	eN = Fn5134(m, l0, 16972714, A)
	a = m.M
	if A == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto u
	}
	Fn2323(m, A)
	a = m.M
u:
	if eN != 0 {
		b = c
		goto a
	}
	B = Fn1784(m, 2)
	a = m.M
	eO = Fn5134(m, l0, 16974000, B)
	a = m.M
	if B == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto v
	}
	Fn2323(m, B)
	a = m.M
v:
	if eO != 0 {
		b = c
		goto a
	}
	C = Fn1784(m, 8)
	a = m.M
	eP = Fn5134(m, l0, 16973983, C)
	a = m.M
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	Fn2323(m, C)
	a = m.M
w:
	if eP != 0 {
		b = c
		goto a
	}
	D = Fn1784(m, 16)
	a = m.M
	eQ = Fn5134(m, l0, 16973976, D)
	a = m.M
	if D == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto x
	}
	Fn2323(m, D)
	a = m.M
x:
	if eQ != 0 {
		b = c
		goto a
	}
	bO = 0
	E = Fn1784(m, bO)
	a = m.M
	eR = Fn5134(m, l0, 16944441, E)
	a = m.M
	if E == bO {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto y
	}
	Fn2323(m, E)
	a = m.M
y:
	if eR != 0 {
		b = c
		goto a
	}
	F = Fn1784(m, 4096)
	a = m.M
	eS = Fn5134(m, l0, 16950031, F)
	a = m.M
	if F == 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto z
	}
	Fn2323(m, F)
	a = m.M
z:
	if eS != 0 {
		b = c
		goto a
	}
	G = Fn1784(m, 16384)
	a = m.M
	eT = Fn5134(m, l0, 16965870, G)
	a = m.M
	if G == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto A
	}
	Fn2323(m, G)
	a = m.M
A:
	if eT != 0 {
		b = c
		goto a
	}
	H = Fn1784(m, 32768)
	a = m.M
	eU = Fn5134(m, l0, 16974012, H)
	a = m.M
	if H == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto B
	}
	Fn2323(m, H)
	a = m.M
B:
	if eU != 0 {
		b = c
		goto a
	}
	I = Fn1784(m, 33554432)
	a = m.M
	eV = Fn5134(m, l0, 16974207, I)
	a = m.M
	if I == 0 {
		goto C
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto C
	}
	Fn2323(m, I)
	a = m.M
C:
	if eV != 0 {
		b = c
		goto a
	}
	J = Fn1784(m, 134217728)
	a = m.M
	eW = Fn5134(m, l0, 16967576, J)
	a = m.M
	if J == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto D
	}
	Fn2323(m, J)
	a = m.M
D:
	if eW != 0 {
		b = c
		goto a
	}
	b1 = 0
	K = Fn1784(m, b1)
	a = m.M
	eX = Fn5134(m, l0, 16948821, K)
	a = m.M
	if K == b1 {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto E
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto E
	}
	Fn2323(m, K)
	a = m.M
E:
	if eX != 0 {
		b = c
		goto a
	}
	b4 = 0
	L = Fn1784(m, b4)
	a = m.M
	eY = Fn5134(m, l0, 16974222, L)
	a = m.M
	if L == b4 {
		goto F
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto F
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto F
	}
	Fn2323(m, L)
	a = m.M
F:
	if eY != 0 {
		b = c
		goto a
	}
	N = Fn1784(m, 503316480)
	a = m.M
	eZ = Fn5134(m, l0, 16971689, N)
	a = m.M
	if N == 0 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto G
	}
	Fn2323(m, N)
	a = m.M
G:
	if eZ != 0 {
		b = c
		goto a
	}
	O = Fn1784(m, 8192)
	a = m.M
	e0 = Fn5134(m, l0, 16944559, O)
	a = m.M
	if O == 0 {
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto H
	}
	Fn2323(m, O)
	a = m.M
H:
	if e0 != 0 {
		b = c
		goto a
	}
	P = Fn1784(m, 16777216)
	a = m.M
	e1 = Fn5134(m, l0, 16946035, P)
	a = m.M
	if P == 0 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto I
	}
	Fn2323(m, P)
	a = m.M
I:
	if e1 != 0 {
		b = c
		goto a
	}
	cd = 0
	Q = Fn1784(m, cd)
	a = m.M
	e2 = Fn5134(m, l0, 16966549, Q)
	a = m.M
	if Q == cd {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto J
	}
	Fn2323(m, Q)
	a = m.M
J:
	if e2 != 0 {
		b = c
		goto a
	}
	R = Fn1784(m, 64)
	a = m.M
	e3 = Fn5134(m, l0, 16971630, R)
	a = m.M
	if R == 0 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto K
	}
	Fn2323(m, R)
	a = m.M
K:
	if e3 != 0 {
		b = c
		goto a
	}
	S = Fn1784(m, 65)
	a = m.M
	e4 = Fn5134(m, l0, 16957294, S)
	a = m.M
	if S == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto L
	}
	Fn2323(m, S)
	a = m.M
L:
	if e4 != 0 {
		b = c
		goto a
	}
	T = Fn1784(m, 66)
	a = m.M
	e5 = Fn5134(m, l0, 16947327, T)
	a = m.M
	if T == 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto M
	}
	Fn2323(m, T)
	a = m.M
M:
	if e5 != 0 {
		b = c
		goto a
	}
	U = Fn1784(m, 67)
	a = m.M
	e6 = Fn5134(m, l0, 16957779, U)
	a = m.M
	if U == 0 {
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto N
	}
	Fn2323(m, U)
	a = m.M
N:
	if e6 != 0 {
		b = c
		goto a
	}
	V = Fn1784(m, 68)
	a = m.M
	e7 = Fn5134(m, l0, 16947384, V)
	a = m.M
	if V == 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto O
	}
	Fn2323(m, V)
	a = m.M
O:
	if e7 != 0 {
		b = c
		goto a
	}
	W = Fn1784(m, 69)
	a = m.M
	e8 = Fn5134(m, l0, 16971464, W)
	a = m.M
	if W == 0 {
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto P
	}
	Fn2323(m, W)
	a = m.M
P:
	if e8 != 0 {
		b = c
		goto a
	}
	X = Fn1784(m, 70)
	a = m.M
	e9 = Fn5134(m, l0, 16970349, X)
	a = m.M
	if X == 0 {
		goto Q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto Q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto Q
	}
	Fn2323(m, X)
	a = m.M
Q:
	if e9 != 0 {
		b = c
		goto a
	}
	Y = Fn1784(m, 71)
	a = m.M
	fa = Fn5134(m, l0, 16957268, Y)
	a = m.M
	if Y == 0 {
		goto R
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv
	if cv != 0 {
		goto R
	}
	Fn2323(m, Y)
	a = m.M
R:
	if fa != 0 {
		b = c
		goto a
	}
	Z = Fn1784(m, 72)
	a = m.M
	fb = Fn5134(m, l0, 16971201, Z)
	a = m.M
	if Z == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto S
	}
	Fn2323(m, Z)
	a = m.M
S:
	if fb != 0 {
		b = c
		goto a
	}
	aa = Fn1784(m, 73)
	a = m.M
	fc = Fn5134(m, l0, 16950039, aa)
	a = m.M
	if aa == 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto T
	}
	Fn2323(m, aa)
	a = m.M
T:
	if fc != 0 {
		b = c
		goto a
	}
	ab = Fn1784(m, 74)
	a = m.M
	fd = Fn5134(m, l0, 16957277, ab)
	a = m.M
	if ab == 0 {
		goto U
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto U
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto U
	}
	Fn2323(m, ab)
	a = m.M
U:
	if fd != 0 {
		b = c
		goto a
	}
	ac = Fn1784(m, 75)
	a = m.M
	fe = Fn5134(m, l0, 16965821, ac)
	a = m.M
	if ac == 0 {
		goto V
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto V
	}
	Fn2323(m, ac)
	a = m.M
V:
	if fe != 0 {
		b = c
		goto a
	}
	ad = Fn1784(m, 76)
	a = m.M
	ff = Fn5134(m, l0, 16965111, ad)
	a = m.M
	if ad == 0 {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto W
	}
	Fn2323(m, ad)
	a = m.M
W:
	if ff != 0 {
		b = c
		goto a
	}
	ae = Fn1784(m, 77)
	a = m.M
	fg = Fn5134(m, l0, 16964763, ae)
	a = m.M
	if ae == 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		goto X
	}
	Fn2323(m, ae)
	a = m.M
X:
	if fg != 0 {
		b = c
		goto a
	}
	af = Fn1784(m, 78)
	a = m.M
	fh = Fn5134(m, l0, 16968346, af)
	a = m.M
	if af == 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto Y
	}
	Fn2323(m, af)
	a = m.M
Y:
	if fh != 0 {
		b = c
		goto a
	}
	cK = 0
	ag = Fn1784(m, cK)
	a = m.M
	fi = Fn5134(m, l0, 16966285, ag)
	a = m.M
	if ag == cK {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto Z
	}
	Fn2323(m, ag)
	a = m.M
Z:
	if fi != 0 {
		b = c
		goto a
	}
	ah = Fn1784(m, 1)
	a = m.M
	fj = Fn5134(m, l0, 16966317, ah)
	a = m.M
	if ah == 0 {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto aa
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto aa
	}
	Fn2323(m, ah)
	a = m.M
aa:
	if fj != 0 {
		b = c
		goto a
	}
	ai = Fn1784(m, 2)
	a = m.M
	fk = Fn5134(m, l0, 16964808, ai)
	a = m.M
	if ai == 0 {
		goto ab
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto ab
	}
	Fn2323(m, ai)
	a = m.M
ab:
	if fk != 0 {
		b = c
		goto a
	}
	aj = Fn1784(m, 5)
	a = m.M
	fl = Fn5134(m, l0, 16970209, aj)
	a = m.M
	if aj == 0 {
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ac
	}
	Fn2323(m, aj)
	a = m.M
ac:
	if fl != 0 {
		b = c
		goto a
	}
	ak = Fn1784(m, 3)
	a = m.M
	fm = Fn5134(m, l0, 16973484, ak)
	a = m.M
	if ak == 0 {
		goto ad
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto ad
	}
	Fn2323(m, ak)
	a = m.M
ad:
	if fm != 0 {
		b = c
		goto a
	}
	al = Fn1784(m, 4)
	a = m.M
	fn = Fn5134(m, l0, 16973464, al)
	a = m.M
	if al == 0 {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto ae
	}
	Fn2323(m, al)
	a = m.M
ae:
	if fn != 0 {
		b = c
		goto a
	}
	am = Fn1784(m, 1)
	a = m.M
	fo = Fn5134(m, l0, 16966722, am)
	a = m.M
	if am == 0 {
		goto af
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto af
	}
	Fn2323(m, am)
	a = m.M
af:
	if fo != 0 {
		b = c
		goto a
	}
	an = Fn1784(m, 2)
	a = m.M
	fp = Fn5134(m, l0, 16966737, an)
	a = m.M
	if an == 0 {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto ag
	}
	Fn2323(m, an)
	a = m.M
ag:
	if fp != 0 {
		b = c
		goto a
	}
	c1 = 0
	ao = Fn1784(m, c1)
	a = m.M
	fq = Fn5134(m, l0, 16966729, ao)
	a = m.M
	if ao == c1 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto ah
	}
	Fn2323(m, ao)
	a = m.M
ah:
	if fq != 0 {
		b = c
		goto a
	}
	ap = Fn1784(m, 3)
	a = m.M
	fr = Fn5134(m, l0, 16947501, ap)
	a = m.M
	if ap == 0 {
		goto ai
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto ai
	}
	Fn2323(m, ap)
	a = m.M
ai:
	if fr != 0 {
		b = c
		goto a
	}
	aq = Fn1784(m, 1)
	a = m.M
	fs = Fn5134(m, l0, 16944424, aq)
	a = m.M
	if aq == 0 {
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto aj
	}
	Fn2323(m, aq)
	a = m.M
aj:
	if fs != 0 {
		b = c
		goto a
	}
	ar = Fn1784(m, 2)
	a = m.M
	ft = Fn5134(m, l0, 16946026, ar)
	a = m.M
	if ar == 0 {
		goto ak
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c9
	if c9 != 0 {
		goto ak
	}
	Fn2323(m, ar)
	a = m.M
ak:
	if ft != 0 {
		b = c
		goto a
	}
	as = Fn1784(m, 256)
	a = m.M
	fu = Fn5134(m, l0, 16966451, as)
	a = m.M
	if as == 0 {
		goto al
	}
	da = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = db
	if db != 0 {
		goto al
	}
	Fn2323(m, as)
	a = m.M
al:
	if fu != 0 {
		b = c
		goto a
	}
	at = Fn1784(m, 8)
	a = m.M
	fv = Fn5134(m, l0, 16966389, at)
	a = m.M
	if at == 0 {
		goto am
	}
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dd
	if dd != 0 {
		goto am
	}
	Fn2323(m, at)
	a = m.M
am:
	if fv != 0 {
		b = c
		goto a
	}
	au = Fn1784(m, 4096)
	a = m.M
	fw = Fn5134(m, l0, 16970048, au)
	a = m.M
	if au == 0 {
		goto an
	}
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = df
	if df != 0 {
		goto an
	}
	Fn2323(m, au)
	a = m.M
an:
	if fw != 0 {
		b = c
		goto a
	}
	av = Fn1784(m, 4)
	a = m.M
	fx = Fn5134(m, l0, 16973641, av)
	a = m.M
	if av == 0 {
		goto ao
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto ao
	}
	Fn2323(m, av)
	a = m.M
ao:
	if fx != 0 {
		b = c
		goto a
	}
	l = Fn1927(m)
	a = m.M
	if l != 0 {
		goto aM
	}
	aZ = -1
ax:
	if aZ != 0 {
		b = c
		goto a
	}
	n = Fn1927(m)
	a = m.M
	if n != 0 {
		goto aN
	}
	a1 = -1
ay:
	if a1 != 0 {
		b = c
		goto a
	}
	o = Fn1927(m)
	a = m.M
	if o != 0 {
		goto aO
	}
	a3 = -1
az:
	if a3 != 0 {
		b = c
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[113]))
	fK = m.G0
	aK = fK - 16
	m.G0 = aK
	dE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dE == 19619052 {
		goto aA
	}
	fL = Fn2866(m, dE, 19619052)
	a = m.M
	if fL != 0 {
		goto aA
	}
	fM = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, fM, 16899825)
	a = m.M
	aw = -1
d:
	m.G0 = aK + 16
	if aw < 0 {
		b = c
		goto a
	}
	fT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[143]))
	a5 = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(a4+72))) = a5
	*(*int32)(unsafe.Add(a, uint32(a4+64))) = a5
	*(*int32)(unsafe.Add(a, uint32(a4+56))) = a5
	dH = f + 16
	a6 = Fn2774(m, 19893680, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH))) = a6
	fU = m.G0
	aL = fU - 16
	m.G0 = aL
	dI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dI == 19619052 {
		goto aB
	}
	fV = Fn2866(m, dI, 19619052)
	a = m.M
	if fV != 0 {
		goto aB
	}
	fW = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, fW, 16899825)
	a = m.M
	ax = -1
e:
	m.G0 = aL + 16
	if ax < 0 {
		b = c
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	dL = f3 + 156
	f4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f4
	*(*int32)(unsafe.Add(a, uint32(dL))) = 3403
	a7 = Fn2774(m, 19893696, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+20))) = a7
	f5 = m.G0
	aM = f5 - 16
	m.G0 = aM
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dM == 19619052 {
		goto aC
	}
	f6 = Fn2866(m, dM, 19619052)
	a = m.M
	if f6 != 0 {
		goto aC
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, f7, 16899825)
	a = m.M
	ay = -1
f:
	m.G0 = aM + 16
	if ay < 0 {
		b = c
		goto a
	}
	a8 = Fn2774(m, 19893712, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+24))) = a8
	ge = m.G0
	aN = ge - 16
	m.G0 = aN
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dP == 19619052 {
		goto aD
	}
	gf = Fn2866(m, dP, 19619052)
	a = m.M
	if gf != 0 {
		goto aD
	}
	gg = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, gg, 16899825)
	a = m.M
	az = -1
g:
	m.G0 = aN + 16
	if az < 0 {
		b = c
		goto a
	}
	a9 = 0
	dS = Fn2882(m, a9, 19893728, a9, l0, a9)
	a = m.M
	if dS == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dS
	ba = 0
	bb = Fn2882(m, ba, 19893748, ba, l0, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bb
	gn = m.G0
	aO = gn - 16
	m.G0 = aO
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dT == 19619052 {
		goto aE
	}
	gp = Fn2866(m, dT, 19619052)
	a = m.M
	if gp != 0 {
		goto aE
	}
	gq = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, gq, 16899825)
	a = m.M
	aA = -1
h:
	m.G0 = aO + 16
	if aA < 0 {
		b = c
		goto a
	}
	bc = Fn2774(m, 19893768, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+28))) = bc
	gx = m.G0
	aP = gx - 16
	m.G0 = aP
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dW == 19619052 {
		goto aF
	}
	gy = Fn2866(m, dW, 19619052)
	a = m.M
	if gy != 0 {
		goto aF
	}
	gz = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, gz, 16899825)
	a = m.M
	aB = -1
i:
	m.G0 = aP + 16
	if aB < 0 {
		b = c
		goto a
	}
	bd = Fn2774(m, 19893784, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bd
	gG = m.G0
	aQ = gG - 16
	m.G0 = aQ
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dZ == 19619052 {
		goto aG
	}
	gH = Fn2866(m, dZ, 19619052)
	a = m.M
	if gH != 0 {
		goto aG
	}
	gI = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, gI, 16899825)
	a = m.M
	aC = -1
j:
	m.G0 = aQ + 16
	if aC < 0 {
		b = c
		goto a
	}
	d2 = Fn1784(m, 1000000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = d2
	if d2 == 0 {
		b = c
		goto a
	}
	d3 = 16910469
	d4 = Fn9540(m, d3)
	a = m.M
	if -1 < d4 {
		goto aP
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, gQ, 16876201)
	a = m.M
	be = gP
aQ:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = be
	if be == 0 {
		b = c
		goto a
	}
	d7 = 0
	d8 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[53])))
	if aT == d8 {
		goto aR
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[53]))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54]))) = gV + -1
	Fn2386(m, aT)
	a = m.M
	k = aT
aS:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+3836)))
	ec = eb + 4
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bf = k + -8
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf
	ee = k + -4
	gW = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed | gW&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = d7
	*(*int32)(unsafe.Add(a, uint32(k+8))) = d7
	ef = ea + 3824
	gX = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = gX + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eb
	*(*int32)(unsafe.Add(a, uint32(ec))) = bf
	d = k
aT:
	if d == 0 {
		b = c
		goto a
	}
	aU = 18958372
	e = 16949817
aU:
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eg == 0 {
		goto aV
	}
	gY = m.T0[eg].(func(*base.Module) int32)(m)
	a = m.M
	if gY == 0 {
		goto ap
	}
aV:
	eh = -1
	if e&3 == 0 {
		p = e
		goto b
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gZ != 0 {
		goto aW
	}
	es = e - e
aX:
	et = 0
	g = Fn3342(m, e, es, et)
	a = m.M
	if g == et {
		b = eh
		goto a
	}
	if g == 0 {
		goto aH
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+84)))
	if g5&33554432 == 0 {
		goto aH
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eu + 1
aY:
	g6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ev = d + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if g6 <= bj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = bj + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(g7+bj<<2))) = g
	bk = 0
aI:
	if bk != 0 {
		b = eh
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto ap
	}
	Fn2323(m, g)
	a = m.M
ap:
	ey = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ey != 0 {
		aU = aU + 8
		e = ey
		goto aU
	}
	ez = Fn9392(m, 2)
	a = m.M
	if 1 <= ez {
		goto a0
	}
	eA = -1
a1:
	if -1 < eA {
		goto a2
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, g9, 16921374)
	a = m.M
	return -1
a:
	return b
aM:
	aE = 19893808
	di = 20
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	h = Fn1784(m, fy)
	a = m.M
	if h == 0 {
		goto aq
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	fA = Fn2031(m, l, fz, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if fA != -1 {
		goto a4
	}
	if 1073741823 < aF {
		goto aq
	}
	dj = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto aq
	}
	Fn2323(m, h)
	a = m.M
aq:
	dk = -1
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		aY = dk
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		aY = dk
		goto ar
	}
	Fn2323(m, l)
	a = m.M
	aZ = -1
	goto ax
ar:
	aZ = aY
	goto ax
a5:
	fB = Fn5135(m, l0, 16820032, l)
	a = m.M
	aY = fB
	goto ar
a4:
	if 1073741823 < aF {
		goto aJ
	}
	dn = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	if dn != 0 {
		goto aJ
	}
	Fn2323(m, h)
	a = m.M
aJ:
	do = di + -1
	if do != 0 {
		aE = aE + 8
		di = do
		goto a3
	}
	goto a5
aN:
	aG = 19893968
	dp = 3
a6:
	fC = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	i = Fn1784(m, fC)
	a = m.M
	if i == 0 {
		goto as
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)))
	fE = Fn2031(m, n, fD, i)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if fE != -1 {
		goto a7
	}
	if 1073741823 < aH {
		goto as
	}
	dq = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto as
	}
	Fn2323(m, i)
	a = m.M
as:
	dr = -1
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		a0 = dr
		goto at
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		a0 = dr
		goto at
	}
	Fn2323(m, n)
	a = m.M
	a1 = -1
	goto ay
at:
	a1 = a0
	goto ay
a8:
	fF = Fn5135(m, l0, 16819995, n)
	a = m.M
	a0 = fF
	goto at
a7:
	if 1073741823 < aH {
		goto aK
	}
	du = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto aK
	}
	Fn2323(m, i)
	a = m.M
aK:
	dv = dp + -1
	if dv != 0 {
		aG = aG + 8
		dp = dv
		goto a6
	}
	goto a8
aO:
	aI = 19894000
	dw = 96
a9:
	fG = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	j = Fn1784(m, fG)
	a = m.M
	if j == 0 {
		goto au
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	fI = Fn2031(m, o, fH, j)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if fI != -1 {
		goto ba
	}
	if 1073741823 < aJ {
		goto au
	}
	dx = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto au
	}
	Fn2323(m, j)
	a = m.M
au:
	dy = -1
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		a2 = dy
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		a2 = dy
		goto av
	}
	Fn2323(m, o)
	a = m.M
	a3 = -1
	goto az
av:
	a3 = a2
	goto az
bb:
	fJ = Fn5135(m, l0, 16820018, o)
	a = m.M
	a2 = fJ
	goto av
ba:
	if 1073741823 < aJ {
		goto aL
	}
	dB = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto aL
	}
	Fn2323(m, j)
	a = m.M
aL:
	dC = dw + -1
	if dC != 0 {
		aI = aI + 8
		dw = dC
		goto a9
	}
	goto bb
aA:
	if dD != 0 {
		goto bc
	}
	dF = -1
	fN = Fn4469(m)
	a = m.M
	if fN != 0 {
		aw = dF
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, fO, 16965334)
	a = m.M
	aw = dF
	goto d
bc:
	dG = Fn2277(m, l0)
	a = m.M
	if dG == 0 {
		fP = *(*int32)(unsafe.Add(a, _consts[52]))
		fQ = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
		fR = Fn4454(m, fP, 16940840, aK)
		a = m.M
		aw = -1
		goto d
	}
	fS = Fn2031(m, dG, 16838532, dD)
	a = m.M
	aw = fS
	goto d
aB:
	if a6 != 0 {
		goto bd
	}
	dJ = -1
	fX = Fn4469(m)
	a = m.M
	if fX != 0 {
		ax = dJ
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, fY, 16965334)
	a = m.M
	ax = dJ
	goto e
bd:
	dK = Fn2277(m, l0)
	a = m.M
	if dK == 0 {
		fZ = *(*int32)(unsafe.Add(a, _consts[52]))
		f0 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aL))) = f0
		f1 = Fn4454(m, fZ, 16940840, aL)
		a = m.M
		ax = -1
		goto e
	}
	f2 = Fn2031(m, dK, 16791862, a6)
	a = m.M
	ax = f2
	goto e
aC:
	if a7 != 0 {
		goto be
	}
	dN = -1
	f8 = Fn4469(m)
	a = m.M
	if f8 != 0 {
		ay = dN
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, f9, 16965334)
	a = m.M
	ay = dN
	goto f
be:
	dO = Fn2277(m, l0)
	a = m.M
	if dO == 0 {
		ga = *(*int32)(unsafe.Add(a, _consts[52]))
		gb = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aM))) = gb
		gc = Fn4454(m, ga, 16940840, aM)
		a = m.M
		ay = -1
		goto f
	}
	gd = Fn2031(m, dO, 16791877, a7)
	a = m.M
	ay = gd
	goto f
aD:
	if a8 != 0 {
		goto bf
	}
	dQ = -1
	gh = Fn4469(m)
	a = m.M
	if gh != 0 {
		az = dQ
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, gi, 16965334)
	a = m.M
	az = dQ
	goto g
bf:
	dR = Fn2277(m, l0)
	a = m.M
	if dR == 0 {
		gj = *(*int32)(unsafe.Add(a, _consts[52]))
		gk = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aN))) = gk
		gl = Fn4454(m, gj, 16940840, aN)
		a = m.M
		az = -1
		goto g
	}
	gm = Fn2031(m, dR, 16883451, a8)
	a = m.M
	az = gm
	goto g
aE:
	if bb != 0 {
		goto bg
	}
	dU = -1
	gr = Fn4469(m)
	a = m.M
	if gr != 0 {
		aA = dU
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, gs, 16965334)
	a = m.M
	aA = dU
	goto h
bg:
	dV = Fn2277(m, l0)
	a = m.M
	if dV == 0 {
		gt = *(*int32)(unsafe.Add(a, _consts[52]))
		gu = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aO))) = gu
		gv = Fn4454(m, gt, 16940840, aO)
		a = m.M
		aA = -1
		goto h
	}
	gw = Fn2031(m, dV, 16778767, bb)
	a = m.M
	aA = gw
	goto h
aF:
	if bc != 0 {
		goto bh
	}
	dX = -1
	gA = Fn4469(m)
	a = m.M
	if gA != 0 {
		aB = dX
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, gB, 16965334)
	a = m.M
	aB = dX
	goto i
bh:
	dY = Fn2277(m, l0)
	a = m.M
	if dY == 0 {
		gC = *(*int32)(unsafe.Add(a, _consts[52]))
		gD = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aP))) = gD
		gE = Fn4454(m, gC, 16940840, aP)
		a = m.M
		aB = -1
		goto i
	}
	gF = Fn2031(m, dY, 16791898, bc)
	a = m.M
	aB = gF
	goto i
aG:
	if bd != 0 {
		goto bi
	}
	d0 = -1
	gJ = Fn4469(m)
	a = m.M
	if gJ != 0 {
		aC = d0
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4467(m, gK, 16965334)
	a = m.M
	aC = d0
	goto j
bi:
	d1 = Fn2277(m, l0)
	a = m.M
	if d1 == 0 {
		gL = *(*int32)(unsafe.Add(a, _consts[52]))
		gM = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aQ))) = gM
		gN = Fn4454(m, gL, 16940840, aQ)
		a = m.M
		aC = -1
		goto j
	}
	gO = Fn2031(m, d1, 16791917, bd)
	a = m.M
	aC = gO
	goto j
aP:
	aR = 0
	d5 = Fn3308(m, d3, d4, 1, aR, aR)
	a = m.M
	if d5 == aR {
		d6 = aR
		goto bj
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[9]))
	gT = Fn3312(m, gS, d5, gR)
	a = m.M
	d6 = gT
bj:
	be = d6
	goto aQ
bk:
	d = d8
	goto aT
aR:
	d9 = Fn4588(m, 19608672)
	a = m.M
	if d9 == 0 {
		goto bk
	}
	k = d9
	goto aS
c:
	es = aD - e
	goto aX
b:
	ej = p + -5
	ek = p + -4
bl:
	el = 4
	em = ej + el
	bh = ek + el
	en = *(*int32)(unsafe.Add(a, uint32(bh)))
	eo = -2139062144
	if (16843008-en|en)&eo == eo {
		ej = em
		ek = bh
		goto bl
	}
	ep = em
	bi = bh
bm:
	eq = 1
	er = ep + eq
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if g3 != 0 {
		ep = er
		bi = bi + eq
		goto bm
	}
	aD = er
	goto c
aW:
	aV = e + 1
	if aV&3 == 0 {
		p = aV
		goto b
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if g0 == 0 {
		aD = aV
		goto c
	}
	aW = e + 2
	if aW&3 == 0 {
		p = aW
		goto b
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if g1 == 0 {
		aD = aW
		goto c
	}
	ei = 3
	aX = e + ei
	if aX&ei == 0 {
		p = aX
		goto b
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if g2 == 0 {
		aD = aX
		goto c
	}
	bg = e + 4
	if bg&3 != 0 {
		aD = bg
		goto c
	}
	p = bg
	goto b
aH:
	Fn4503(m, 16937432, 569)
	a = m.M
	bk = -1
	goto aI
aZ:
	g8 = Fn1700(m, d, g)
	a = m.M
	bk = g8
	goto aI
a2:
	ha = Fn5134(m, l0, 16810498, d)
	a = m.M
	if d == 0 {
		goto aw
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aw
	}
	Fn2323(m, d)
	a = m.M
aw:
	b = ha
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(f+40))) = ez
	eA = 0
	goto a1
}
func Fn7578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, D int32
	var w, E, F, a2, G, a3, a4, r, H, a5, c, a6, I, J, K, a7 int32
	var d, a8, L, N, O, a9, e, ba, P, Q, bb, bc, bd, R, x, S int32
	var T, be, U, bf, bg, s, V, bh, f, bi, W, X, l, bj, Y, Z int32
	var aa, bk, g, bl, ab, ac, bm, bn, bo, ad, y, ae, af, bp, ag, bq int32
	var br, t, ah, bs, b, z, bt, ai, aj, ak, bu, h, bv, al, am, an int32
	var bw, i, bx, ao, ap, by, bz, bA, aq, A, ar, as, bB, at, bC, bD int32
	var u, B, k, n, bE, au, av, aw, ax, o, bF, ay, az, aA, bG, j int32
	var bH, aB, aC, bI, bJ, bK, aD, C, aE, aF, bL, aG, bM, bN, v, bO int32
	var p, bP, aH, aI, aJ, q, bQ, aK, aL int32
	var aM int64
	aN = *(*int32)(unsafe.Add(a, _consts[145]))
	aO = Fn2967(m, l1, 19897952, 0, int32(uint32(aN^-1)>>12)&1)
	a = m.M
	if aO < 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[146]))
	aQ = Fn2967(m, l1, 19900044, 0, int32(uint32(aP^-1)>>12)&1)
	a = m.M
	if aQ < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[147]))
	aS = Fn2967(m, l1, 19898828, 0, int32(uint32(aR^-1)>>12)&1)
	a = m.M
	if aS < 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[148]))
	aU = Fn2967(m, l1, 19897088, 0, int32(uint32(aT^-1)>>12)&1)
	a = m.M
	if aU < 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[149]))
	aW = Fn2967(m, l1, 19896592, 0, int32(uint32(aV^-1)>>12)&1)
	a = m.M
	if aW < 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[150]))
	aY = Fn2967(m, l1, 19900944, 0, int32(uint32(aX^-1)>>12)&1)
	a = m.M
	if aY < 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if aZ&2 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = *(*int32)(unsafe.Add(a, _consts[151]))
	D = a1 + -1
	w = a0 + D*28
	E = w + 91548
	if 10 < uint32(D) {
		goto r
	}
	F = w + 97240
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	if a2 == 19897088 {
		goto t
	}
	G = F
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	r = a3
v:
	H = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[153]))
	c = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 19897088, H)
	a = m.M
	if c == H {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 4294967295
	a6 = Fn2031(m, r, 16853541, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	if a6 < 0 {
		goto a
	}
	K = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[153]))
	d = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, 19897088, K)
	a = m.M
	if d == K {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -4294967287410065409
	a8 = Fn2031(m, r, 16864029, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if a8 < 0 {
		goto a
	}
	O = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[153]))
	e = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, 19897088, O)
	a = m.M
	if e == O {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4294963001119103
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 4294967295999999999
	ba = Fn2031(m, r, 16782026, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if ba < 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if bb&2 == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = *(*int32)(unsafe.Add(a, _consts[154]))
	R = bd + -1
	x = bc + R*28
	S = x + 91548
	if 10 < uint32(R) {
		goto x
	}
	T = x + 97240
y:
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152])))
	if be == 19897952 {
		goto z
	}
	U = T
A:
	bf = *(*int32)(unsafe.Add(a, uint32(U+16)))
	s = bf
B:
	V = 0
	bh = *(*int32)(unsafe.Add(a, _consts[155]))
	f = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, 19897952, V)
	a = m.M
	if f == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+13))) = 16843008
	*(*int32)(unsafe.Add(a, uint32(f+8))) = -1
	bi = Fn2031(m, s, 16864029, f)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if bi < 0 {
		goto a
	}
	l = Fn7579(m, 9999, 12, 31, 19897952)
	a = m.M
	if l == 0 {
		goto a
	}
	bj = Fn2031(m, s, 16782026, l)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto g
	}
	Fn2323(m, l)
	a = m.M
g:
	if bj < 0 {
		goto a
	}
	aa = 0
	bk = *(*int32)(unsafe.Add(a, _consts[153]))
	g = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, 19897088, aa)
	a = m.M
	if g == aa {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 8589934591
	bl = Fn2031(m, s, 16853541, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	if bl < 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if bm&2 == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = *(*int32)(unsafe.Add(a, _consts[156]))
	ad = bo + -1
	y = bn + ad*28
	ae = y + 91548
	if 10 < uint32(ad) {
		goto D
	}
	af = y + 97240
E:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	if bp == 19898828 {
		goto F
	}
	ag = af
G:
	bq = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	t = bq
H:
	ah = 0
	bs = *(*int32)(unsafe.Add(a, _consts[157]))
	b = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, 19898828, ah)
	a = m.M
	if b == ah {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+13))) = z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	bt = Fn2031(m, t, 16864029, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	if bt < 0 {
		goto a
	}
	ak = 0
	bu = *(*int32)(unsafe.Add(a, _consts[157]))
	h = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, 19898828, ak)
	a = m.M
	if h == ak {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = -1
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 17805556718442240
	bv = Fn2031(m, t, 16782026, h)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	if bv < 0 {
		goto a
	}
	an = 0
	bw = *(*int32)(unsafe.Add(a, _consts[153]))
	i = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, 19897088, an)
	a = m.M
	if i == an {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 4294967295
	bx = Fn2031(m, t, 16853541, i)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	if bx < 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if by&2 == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	bA = *(*int32)(unsafe.Add(a, _consts[158]))
	aq = bA + -1
	A = bz + aq*28
	ar = A + 91548
	if 10 < uint32(aq) {
		goto J
	}
	as = A + 97240
K:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	if bB == 19900044 {
		goto L
	}
	at = as
M:
	bC = *(*int32)(unsafe.Add(a, uint32(at+16)))
	u = bC
N:
	B = 1
	k = 0
	n = Fn7580(m, B, B, B, k, k, k, k, 19619644, k, 19900044)
	a = m.M
	if n == k {
		goto a
	}
	bE = Fn2031(m, u, 16864029, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if bE < 0 {
		goto a
	}
	aw = 59
	ax = 0
	o = Fn7580(m, 9999, 12, 31, 23, aw, aw, 999999, 19619644, ax, 19900044)
	a = m.M
	if o == ax {
		goto a
	}
	bF = Fn2031(m, u, 16782026, o)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto m
	}
	Fn2323(m, o)
	a = m.M
m:
	if bF < 0 {
		goto a
	}
	aA = 0
	bG = *(*int32)(unsafe.Add(a, _consts[153]))
	j = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, 19897088, aA)
	a = m.M
	if j == aA {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 4294967295
	bH = Fn2031(m, u, 16853541, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto n
	}
	Fn2323(m, j)
	a = m.M
n:
	if bH < 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if bI&2 == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = *(*int32)(unsafe.Add(a, _consts[159]))
	aD = bK + -1
	C = bJ + aD*28
	aE = C + 91548
	if 10 < uint32(aD) {
		goto P
	}
	aF = C + 97240
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	if bL == 19900944 {
		goto R
	}
	aG = aF
S:
	bM = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	v = bM
T:
	bO = Fn2031(m, v, 16935559, 19896428)
	a = m.M
	if bO < 0 {
		goto a
	}
	p = Fn7581(m, -1, 60)
	a = m.M
	if p == 0 {
		goto a
	}
	bP = Fn2031(m, v, 16864029, p)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto o
	}
	Fn2323(m, p)
	a = m.M
o:
	if bP < 0 {
		goto a
	}
	aJ = 0
	q = Fn7581(m, aJ, 86340)
	a = m.M
	if q == aJ {
		goto a
	}
	bQ = Fn2031(m, v, 16782026, q)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto p
	}
	Fn2323(m, q)
	a = m.M
p:
	if bQ < 0 {
		goto a
	}
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16819172
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16819337
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
q:
	a4 = *(*int32)(unsafe.Add(a, _consts[160]))
	r = a4
	goto v
r:
	F = E
	goto s
t:
	G = E
	goto u
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16819337
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
w:
	bg = *(*int32)(unsafe.Add(a, _consts[161]))
	s = bg
	goto B
x:
	T = S
	goto y
z:
	U = S
	goto A
C:
	br = *(*int32)(unsafe.Add(a, _consts[162]))
	t = br
	goto H
D:
	af = ae
	goto E
F:
	ag = ae
	goto G
I:
	bD = *(*int32)(unsafe.Add(a, _consts[163]))
	u = bD
	goto N
J:
	as = ar
	goto K
L:
	at = ar
	goto M
O:
	bN = *(*int32)(unsafe.Add(a, _consts[164]))
	v = bN
	goto T
P:
	aF = aE
	goto Q
R:
	aG = aE
	goto S
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, ap, V, W, aq, ar, as, X, at, co, au, Y, Z, av, aw, cp int32
	var ax, cq, cr, ay, az, aA, aB, B, aC, cs, aa, aD, ct, i, aE, e int32
	var aF, cu, aG, cv, cw, aH, cx, cy, aI, aJ, cz, cA, aK, cB, cC, aL int32
	var aM, c, cD, cE, ab, ac, aN, cF, j, aO, f, aP, cG, aQ, cH, cI int32
	var aR, cJ, cK, aS, aT, cL, cM, aU, cN, cO, aV, aW, b, ad, aX, ae int32
	var af, aY, aZ, a0, ag, a1, cP, a2, ah, ai, aj, a3, ak, al, a4, a5 int32
	var a6, am, a7, cQ, a8, an, ao, a9, cR, cS, ba, cT, cU, bb, cV, cW int32
	var bc, bd, be, C, bf, x, bg, cX, cY, D, bh, bi, bj, bk, g, bl int32
	var cZ, c0, bm, c1, c2, bn, c3, c4, bo, bp, k, bq, br, c5, c6, bs int32
	var c7, c8, bt, c9, da, l, n, bu, bv, z, s, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, db, dc, bG, E, bH, h, bI, dd, de, bJ, df int32
	var dg, bK, dh, di, bL, bM, o, bN, bO, dj, dk, bP, dl, dm, bQ, dn int32
	var do, p, q, bR, bS, A, r, bT, bU, bV, bW, bX, bY, d, bZ, b0 int32
	var b1, b2, b3, y, b4, b5, b6, b7, b8, b9 int32
	var t, F, G, H, I, J, K, L, ca, u, cb, cc, cd, ce, v, N int64
	var O, P, Q, R, S, T, cf, w, cg, ch, ci, cj, ck, cl, cm, cn int64
	_, _, _, _ = cy, cC, cK, cO
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U == 19900044 {
		goto E
	}
	ap = 19900044
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if V != 0 {
		goto F
	}
	W = U
G:
	if W != ap {
		goto H
	}
	Z = 1
n:
	if Z == 0 {
		return 19620436
	}
E:
	av = 19619644
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aw == 0 {
		ax = av
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ax = cp
I:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if cq == 0 {
		ay = av
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ay = cr
J:
	if ax != ay {
		goto K
	}
	az = 13
	t = *(*int64)(unsafe.Add(a, uint32(l0+az)))
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	ca = t<<(uint(F)%64) | t&G<<(uint(H)%64) | (t&I<<(uint(J)%64) | t&K<<(uint(L)%64)) | (int64(uint64(t)>>(uint(L)%64))&K | int64(uint64(t)>>(uint(J)%64))&I | (int64(uint64(t)>>(uint(H)%64))&G | int64(uint64(t)>>(uint(F)%64))))
	u = *(*int64)(unsafe.Add(a, uint32(l1+az)))
	cb = u<<(uint(F)%64) | u&G<<(uint(H)%64) | (u&I<<(uint(J)%64) | u&K<<(uint(L)%64)) | (int64(uint64(u)>>(uint(L)%64))&K | int64(uint64(u)>>(uint(J)%64))&I | (int64(uint64(u)>>(uint(H)%64))&G | int64(uint64(u)>>(uint(F)%64))))
	if ca != cb {
		cm = cb
		cn = ca
		goto o
	}
	aA = 21
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+aA))))
	B = 8
	cc = 65535
	cd = base.I64_extend_i32_u(aB<<(uint(B)%32)|int32(uint32(aB)>>(uint(B)%32))) & cc
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aA))))
	ce = base.I64_extend_i32_u(aC<<(uint(B)%32)|int32(uint32(aC)>>(uint(B)%32))) & cc
	if cd != ce {
		cm = ce
		cn = cd
		goto o
	}
	y = 0
L:
	switch l2 {
	default:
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
	}
	if y < 0 {
		goto R
	}
	b6 = 19571624
S:
	return b6
i:
	Z = Y
	goto n
F:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if as < 1 {
		Y = ar
		goto i
	}
	X = V + 16
	at = as
T:
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if co == ap {
		goto U
	}
	au = at + -1
	if au == 0 {
		Y = ar
		goto i
	}
	X = X + 4
	at = au
	goto T
V:
	Y = 0
	goto i
H:
	aq = *(*int32)(unsafe.Add(a, uint32(W+128)))
	if aq != 0 {
		W = aq
		goto G
	}
	goto V
U:
	Z = 1
	goto n
o:
	if uint64(cn) < uint64(cm) {
		goto W
	}
	b3 = 1
X:
	y = b3
	goto L
K:
	if aw != 0 {
		goto Y
	}
	aa = 19619644
Z:
	aD = 16793667
	ct = m.G0
	i = ct - 48
	m.G0 = i
	aE = 19619644
	if aa == aE {
		c = aE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l0
	e = Fn913(m, aa, aD, 16963679, i+32)
	a = m.M
	if e != 19619644 {
		goto aa
	}
	c = e
b:
	m.G0 = i + 48
	if c != 0 {
		goto ab
	}
	return 0
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aa = cs
	goto Z
ab:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if cD != 0 {
		goto ac
	}
	ab = 19619644
ad:
	ac = 0
	aN = 16793667
	cF = m.G0
	j = cF - 48
	m.G0 = j
	aO = 19619644
	if ab == aO {
		b = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l1
	f = Fn913(m, ab, aN, 16963679, j+32)
	a = m.M
	if f != 19619644 {
		goto ae
	}
	b = f
c:
	m.G0 = j + 48
	if b == 0 {
		d = ac
		goto a
	}
	if c == b {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ad == 19897088 {
		goto ag
	}
	aX = 19897088
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ae != 0 {
		goto ah
	}
	af = ad
ai:
	if af != aX {
		goto aj
	}
	ai = 1
p:
	if ai == 0 {
		goto f
	}
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aj == 19897088 {
		goto ak
	}
	a3 = 19897088
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ak != 0 {
		goto al
	}
	al = aj
am:
	if al != a3 {
		goto an
	}
	ao = 1
q:
	if ao == 0 {
		goto f
	}
ak:
	a9 = 12
	cR = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	cS = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	if cR != cS {
		goto f
	}
	ba = 16
	cT = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cU = *(*int32)(unsafe.Add(a, uint32(b+ba)))
	if cT != cU {
		goto f
	}
	bb = 20
	cV = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+bb)))
	if cV != cW {
		goto f
	}
af:
	bc = 13
	v = *(*int64)(unsafe.Add(a, uint32(l0+bc)))
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	cf = v<<(uint(N)%64) | v&O<<(uint(P)%64) | (v&Q<<(uint(R)%64) | v&S<<(uint(T)%64)) | (int64(uint64(v)>>(uint(T)%64))&S | int64(uint64(v)>>(uint(R)%64))&Q | (int64(uint64(v)>>(uint(P)%64))&O | int64(uint64(v)>>(uint(N)%64))))
	w = *(*int64)(unsafe.Add(a, uint32(l1+bc)))
	cg = w<<(uint(N)%64) | w&O<<(uint(P)%64) | (w&Q<<(uint(R)%64) | w&S<<(uint(T)%64)) | (int64(uint64(w)>>(uint(T)%64))&S | int64(uint64(w)>>(uint(R)%64))&Q | (int64(uint64(w)>>(uint(P)%64))&O | int64(uint64(w)>>(uint(N)%64))))
	if cf != cg {
		ck = cg
		cl = cf
		goto r
	}
	bd = 21
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l0+bd))))
	C = 8
	ch = 65535
	ci = base.I64_extend_i32_u(be<<(uint(C)%32)|int32(uint32(be)>>(uint(C)%32))) & ch
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l1+bd))))
	cj = base.I64_extend_i32_u(bf<<(uint(C)%32)|int32(uint32(bf)>>(uint(C)%32))) & ch
	if ci != cj {
		ck = cj
		cl = ci
		goto r
	}
	E = 0
ao:
	if l2&-2 != 2 {
		r = E
		goto j
	}
	if E != 0 {
		r = E
		goto j
	}
	bH = -1
	h = Fn7702(m, l0)
	a = m.M
	if h == 0 {
		A = bH
		goto g
	}
	if h == c {
		goto s
	}
	bI = 12
	dd = *(*int32)(unsafe.Add(a, uint32(h+bI)))
	de = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	if dd == de {
		goto ap
	}
	p = h
	q = 1
d:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		A = q
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		A = q
		goto g
	}
	Fn2323(m, p)
	a = m.M
	A = q
g:
	switch A + 1 {
	case 0:
		d = ac
		goto a
	case 1:
		goto aq
	default:
		r = 1
	}
j:
	switch l2 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	}
	if r < 0 {
		goto aw
	}
	bV = 19571624
ax:
	d = bV
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto t
	}
	Fn2323(m, c)
	a = m.M
t:
	if b == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	return d
aa:
	if e == 0 {
		c = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aF == 19897088 {
		goto ay
	}
	cu = Fn2866(m, aF, 19897088)
	a = m.M
	if cu == 0 {
		goto az
	}
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aG != -1 {
		goto aA
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cv == 0 {
		goto aB
	}
	c = e
	goto b
u:
	Fn2323(m, e)
	a = m.M
	c = 0
	goto b
az:
	cz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cA
	aK = 0
	cB = *(*int32)(unsafe.Add(a, _consts[35]))
	cC = Fn4454(m, cB, 17024634, i+16)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		c = aK
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		c = aK
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aH = 0
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	cy = Fn4454(m, cx, 16958723, i)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		c = aH
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		goto u
	}
	c = aH
	goto b
aA:
	if uint32(aG+-1) <= 4294967293 {
		goto v
	}
	c = e
	goto b
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cw < 1 {
		goto v
	}
	c = e
	goto b
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ab = cE
	goto ad
ae:
	if f == 0 {
		b = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP == 19897088 {
		goto aC
	}
	cG = Fn2866(m, aP, 19897088)
	a = m.M
	if cG == 0 {
		goto aD
	}
aC:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ != -1 {
		goto aE
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cH == 0 {
		goto aF
	}
	b = f
	goto c
w:
	Fn2323(m, f)
	a = m.M
	b = 0
	goto c
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cM
	aU = 0
	cN = *(*int32)(unsafe.Add(a, _consts[35]))
	cO = Fn4454(m, cN, 17024634, j+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		b = aU
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		b = aU
		goto c
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	aR = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = Fn4454(m, cJ, 16958723, j)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		b = aR
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT == 0 {
		goto w
	}
	b = aR
	goto c
aE:
	if uint32(aQ+-1) <= 4294967293 {
		goto x
	}
	b = f
	goto c
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if cI < 1 {
		goto x
	}
	b = f
	goto c
r:
	if uint64(cl) < uint64(ck) {
		goto aG
	}
	bG = 1
aH:
	E = bG
	goto ao
f:
	if c == 19619644 {
		goto y
	}
	if b == 19619644 {
		goto y
	}
	x = Fn7696(m, l0, l1)
	a = m.M
	if x == 0 {
		d = ac
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bg != 0 {
		D = bg
		goto aI
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(x+16)))
	D = cX | cY
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto z
	}
	Fn2323(m, x)
	a = m.M
z:
	if l2&-2 != 2 {
		s = D
		goto A
	}
	if D != 0 {
		s = D
		goto A
	}
	bj = 0
	bk = -1
	g = Fn7702(m, l0)
	a = m.M
	if g == bj {
		z = bk
		goto h
	}
	if g == c {
		goto B
	}
	bl = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(g+bl)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+bl)))
	if cZ == c0 {
		goto aJ
	}
	l = g
	n = 1
e:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		z = n
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		z = n
		goto h
	}
	Fn2323(m, l)
	a = m.M
	z = n
h:
	if z == -1 {
		d = bj
		goto a
	}
	s = base.B2i32(z != 0)
A:
	switch l2 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	case 4:
		goto aN
	case 5:
		goto aO
	}
	if s < 0 {
		goto aP
	}
	by = 19571624
aQ:
	d = by
	goto a
l:
	ai = ah
	goto p
ah:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if a0 < 1 {
		ah = aZ
		goto l
	}
	ag = ae + 16
	a1 = a0
aR:
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cP == aX {
		goto aS
	}
	a2 = a1 + -1
	if a2 == 0 {
		ah = aZ
		goto l
	}
	ag = ag + 4
	a1 = a2
	goto aR
aT:
	ah = 0
	goto l
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(af+128)))
	if aY != 0 {
		af = aY
		goto ai
	}
	goto aT
aS:
	ai = 1
	goto p
m:
	ao = an
	goto q
al:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if a6 < 1 {
		an = a5
		goto m
	}
	am = ak + 16
	a7 = a6
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == a3 {
		goto aV
	}
	a8 = a7 + -1
	if a8 == 0 {
		an = a5
		goto m
	}
	am = am + 4
	a7 = a8
	goto aU
aW:
	an = 0
	goto m
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if a4 != 0 {
		al = a4
		goto am
	}
	goto aW
aV:
	ao = 1
	goto q
y:
	switch l2 + -2 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, dc, 16819689)
	a = m.M
	d = db
	goto a
B:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto C
	}
	Fn2323(m, g)
	a = m.M
C:
	k = Fn7702(m, l1)
	a = m.M
	if k == 0 {
		z = bk
		goto h
	}
	if k != b {
		goto aZ
	}
	l = k
	n = 0
	goto e
aJ:
	bm = 16
	c1 = *(*int32)(unsafe.Add(a, uint32(g+bm)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+bm)))
	if c1 != c2 {
		l = g
		n = 1
		goto e
	}
	bn = 20
	c3 = *(*int32)(unsafe.Add(a, uint32(g+bn)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	if c3 == c4 {
		goto B
	}
	l = g
	n = 1
	goto e
aZ:
	bq = 1
	br = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(k+br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b+br)))
	if c5 != c6 {
		l = k
		n = bq
		goto e
	}
	bs = 16
	c7 = *(*int32)(unsafe.Add(a, uint32(k+bs)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b+bs)))
	if c7 != c8 {
		l = k
		n = bq
		goto e
	}
	bt = 20
	c9 = *(*int32)(unsafe.Add(a, uint32(k+bt)))
	da = *(*int32)(unsafe.Add(a, uint32(b+bt)))
	l = k
	n = base.B2i32(c9 != da)
	goto e
aO:
	if -1 < s {
		goto a0
	}
	bB = 19571624
a1:
	d = bB
	goto a
aK:
	if s < 1 {
		goto a2
	}
	bA = 19571624
a3:
	d = bA
	goto a
aN:
	if 0 < s {
		goto a4
	}
	bz = 19571624
a5:
	d = bz
	goto a
aM:
	if s != 0 {
		goto a6
	}
	bx = 19571624
a7:
	d = bx
	goto a
aL:
	if s != 0 {
		goto a8
	}
	bw = 19571608
a9:
	d = bw
	goto a
a8:
	bw = 19571624
	goto a9
a6:
	bx = 19571608
	goto a7
aP:
	by = 19571608
	goto aQ
a4:
	bz = 19571608
	goto a5
a2:
	bA = 19571608
	goto a3
a0:
	bB = 19571608
	goto a1
aY:
	bE = 19571608
	bF = *(*int32)(unsafe.Add(a, _consts[165]))
	if 1073741823 < bF {
		d = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = bF + 1
	d = bE
	goto a
aX:
	bC = 19571624
	bD = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < bD {
		d = bC
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = bD + 1
	d = bC
	goto a
aG:
	bG = -1
	goto aH
aq:
	r = 0
	goto j
s:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto D
	}
	Fn2323(m, h)
	a = m.M
D:
	o = Fn7702(m, l1)
	a = m.M
	if o == 0 {
		A = bH
		goto g
	}
	if o != b {
		goto ba
	}
	p = o
	q = 0
	goto d
ap:
	bJ = 16
	df = *(*int32)(unsafe.Add(a, uint32(h+bJ)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if df != dg {
		p = h
		q = 1
		goto d
	}
	bK = 20
	dh = *(*int32)(unsafe.Add(a, uint32(h+bK)))
	di = *(*int32)(unsafe.Add(a, uint32(c+bK)))
	if dh == di {
		goto s
	}
	p = h
	q = 1
	goto d
ba:
	bN = 1
	bO = 12
	dj = *(*int32)(unsafe.Add(a, uint32(o+bO)))
	dk = *(*int32)(unsafe.Add(a, uint32(b+bO)))
	if dj != dk {
		p = o
		q = bN
		goto d
	}
	bP = 16
	dl = *(*int32)(unsafe.Add(a, uint32(o+bP)))
	dm = *(*int32)(unsafe.Add(a, uint32(b+bP)))
	if dl != dm {
		p = o
		q = bN
		goto d
	}
	bQ = 20
	dn = *(*int32)(unsafe.Add(a, uint32(o+bQ)))
	do = *(*int32)(unsafe.Add(a, uint32(b+bQ)))
	p = o
	q = base.B2i32(dn != do)
	goto d
av:
	if -1 < r {
		goto bb
	}
	bY = 19571624
bc:
	d = bY
	goto a
ar:
	if r < 1 {
		goto bd
	}
	bX = 19571624
be:
	d = bX
	goto a
au:
	if 0 < r {
		goto bf
	}
	bW = 19571624
bg:
	d = bW
	goto a
at:
	if r != 0 {
		goto bh
	}
	bU = 19571624
bi:
	d = bU
	goto a
as:
	if r != 0 {
		goto bj
	}
	bT = 19571608
bk:
	d = bT
	goto a
bj:
	bT = 19571624
	goto bk
bh:
	bU = 19571608
	goto bi
aw:
	bV = 19571608
	goto ax
bf:
	bW = 19571608
	goto bg
bd:
	bX = 19571608
	goto be
bb:
	bY = 19571608
	goto bc
W:
	b3 = -1
	goto X
Q:
	if -1 < y {
		goto bl
	}
	b9 = 19571624
bm:
	return b9
M:
	if y < 1 {
		goto bn
	}
	b8 = 19571624
bo:
	return b8
P:
	if 0 < y {
		goto bp
	}
	b7 = 19571624
bq:
	return b7
O:
	if y != 0 {
		goto br
	}
	b5 = 19571624
bs:
	return b5
N:
	if y != 0 {
		goto bt
	}
	b4 = 19571608
bu:
	return b4
bt:
	b4 = 19571624
	goto bu
br:
	b5 = 19571608
	goto bs
R:
	b6 = 19571608
	goto S
bp:
	b7 = 19571608
	goto bq
bn:
	b8 = 19571608
	goto bo
bl:
	b9 = 19571608
	goto bm
}
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dj, K, dk, dl, dm, aX, dn, do, t, dp, dq, aY, aZ, a0, a1, dr int32
	var L, a2, ds, a3, av, a4, a5, dt, du, a6, a7, a8, N, a9, ba, bb int32
	var bc, bd, dv, dw, be, dx, aw, bf, ax, c, d, u, j, dy, bg, ay int32
	var dz, az, dA, dB, O, bh, dC, bi, bj, aA, bk, Y, bl, bm, bn, bo int32
	var bp, Z, bq, br, aB, bs, aa, ab, dD, dE, bt, v, bu, bv, bw, bx int32
	var aC, by, dF, bz, dG, aD, n, bA, dH, dI, bB, dJ, bC, aE, dK, dL int32
	var aF, bD, bE, bF, dM, dN, A, dO, dP, dQ, dR, dS, bG, dT, dU, dV int32
	var dW, dX, bH, dY, dZ, bI, ac, aG, d0, d1, bJ, bK, bL, bM, bN, ad int32
	var bO, bP, bQ, bR, aH, bS, bT, ae, P, d2, d3, o, d4, bU, bV, aI int32
	var b, e, bW, aJ, bX, d5, aK, d6, d7, d8, aL, B, af, bY, bZ, b0 int32
	var b1, C, d9, g, b2, b3, ag, ah, ea, eb, b4, w, b5, b6, b7, b8 int32
	var aM, b9, ec, ca, ed, aN, cb, h, ai, ee, aO, ef, eg, cc, Q, aj int32
	var eh, cd, ce, cf, cg, ch, D, ci, cj, ei, ck, cl, cm, ej, cn, ek int32
	var ak, f, el, em, co, en, cp, aP, eo, ep, aQ, cq, cr, eq, aR, cs int32
	var ct, R, al, am, er, aS, es, et, cu, S, an, eu, cv, cw, cx, cy int32
	var cz, E, cA, cB, ev, cC, cD, cE, ew, cF, ex, ao, x, cG, cH, cI int32
	var ap, cJ, cK, cL, aq, ey, aT, ez, eA, cM, T, ar, eB, cN, cO, cP int32
	var cQ, cR, F, cS, cT, eC, cU, cV, cW, eD, cX, eE, as, y, cY, cZ int32
	var aU, p, q, r, i, eF, eG, c0, eH, c1, aV, eI, eJ, aW, c2, c3 int32
	var c4, c5, k, s, eK, eL, eM, c6, eN, eO, c7, c8, U, c9, da, db int32
	var G, dc, H, I, J, dd, de, V, W, at, au, df, dg, z, X, dh int32
	var di, l int32
	_, _, _, _ = dS, dX, d2, d3
	dj = m.G0
	K = dj - 16
	m.G0 = K
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+60)))
	if dk != dm {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aX == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	bd = int32(uint32(dn) >> 31)
Y:
	if bd < 1 {
		goto s
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dw, 16996673)
	a = m.M
	l = dv
a:
	m.G0 = K + 16
	return l
s:
	be = 0
	dx = Fn8092(m, l0)
	a = m.M
	if dx < be {
		l = be
		goto a
	}
	aw = l0 + 68
	bf = l0 + 72
	ax = 0
	c = ax
	d = ax
	u = ax
Z:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
t:
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	if j == 0 {
		goto aa
	}
	dy = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if dy != 0 {
		goto ab
	}
aa:
	bg = Fn8093(m, l0, 0)
	a = m.M
	if -1 < bg {
		goto ac
	}
	ay = 0
	dz = m.G0
	az = dz - 16
	m.G0 = az
	dA = *(*int32)(unsafe.Add(a, _consts[113]))
	dB = Fn4474(m, dA)
	a = m.M
	if dB == ay {
		aA = ay
		goto u
	}
	O = Fn4477(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if bh == 0 {
		goto v
	}
	dC = Fn1789(m, bh, az+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if dC != 27 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto w
	}
	Fn2323(m, O)
	a = m.M
w:
	aA = 1
u:
	m.G0 = az + 16
	if aA != 0 {
		goto t
	}
	aU = c
x:
	p = 0
	q = aU
	r = d
c:
	if r == 0 {
		V = p
		W = q
		goto m
	}
	H = p
	I = q
	J = r
n:
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		V = H
		W = I
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		V = H
		W = I
		goto m
	}
	Fn2323(m, J)
	a = m.M
	V = H
	W = I
m:
	if W == 0 {
		z = V
		goto o
	}
	at = V
	au = W
ad:
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		z = at
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		z = at
		goto o
	}
	Fn2323(m, au)
	a = m.M
	z = at
o:
	X = 0
	if z == X {
		l = X
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		l = X
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		l = X
		goto a
	}
	Fn2323(m, z)
	a = m.M
	l = X
	goto a
y:
	a9 = Fn2345(m, N)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto z
	}
	Fn2323(m, N)
	a = m.M
z:
	bc = 0
	if a9 < bc {
		l = bc
		goto a
	}
	bd = a9
	goto Y
W:
	dr = m.G0
	L = dr - 16
	m.G0 = L
	a2 = Fn2340(m, l0, 19708364, L+12)
	a = m.M
	if a2 < 1 {
		a6 = a2
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a3 = Fn2345(m, ds)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = a5
	if a5 != 0 {
		goto B
	}
	Fn2323(m, av)
	a = m.M
B:
	if a3 < 1 {
		a6 = a3
		goto A
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, du, 16996673)
	a = m.M
	a8 = dt
ae:
	m.G0 = L + 16
	if a8 != 0 {
		goto s
	}
	l = 0
	goto a
X:
	do = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(1 <= do) {
		N = 19571608
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		dp = 0
		dq = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dq, 16930704)
		a = m.M
		l = dp
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
af:
	aZ = Fn2349(m, t, 19708364)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto C
	}
	Fn2323(m, t)
	a = m.M
C:
	if aZ != 0 {
		N = aZ
		goto y
	}
	l = 0
	goto a
A:
	if a6 != 0 {
		goto ag
	}
	a7 = 19619644
ah:
	a8 = a7
	goto ae
ag:
	a7 = 0
	goto ah
e:
	if G != 0 {
		goto ai
	}
	dc = 19697544
aj:
	l = dc
	goto a
b:
	s = Fn594(m, k, 16903895)
	a = m.M
	if s != 0 {
		goto ak
	}
	U = 0
al:
	if U != 0 {
		goto am
	}
	c9 = 0
	H = c9
	I = c9
	J = k
	goto n
D:
	Fn2323(m, c4)
	a = m.M
	k = c5
	goto b
E:
	if d == 0 {
		G = i
		goto e
	}
	if i == 0 {
		k = d
		goto b
	}
	if i == 0 {
		goto F
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+84)))
	if eG&33554432 == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c0 + 1
an:
	eH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	c1 = d + 8
	aV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if eH <= aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = aV + 1
	eI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eI+aV<<2))) = i
	aW = 0
G:
	if 0 <= aW {
		goto ap
	}
	H = i
	I = 0
	J = d
	goto n
aq:
	if d != 0 {
		k = d
		goto b
	}
	G = 0
	goto e
H:
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e != 0 {
		goto I
	}
	if C < aq {
		goto I
	}
	ey = Fn3457(m, b)
	a = m.M
	y = ey
f:
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cY {
		goto J
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	if cZ != 0 {
		goto J
	}
	Fn2323(m, b)
	a = m.M
J:
	if y != 0 {
		i = y
		goto E
	}
	aU = 0
	goto x
ar:
	Fn2323(m, f)
	a = m.M
	p = b
	q = 0
	r = h
	goto c
ab:
	if c != 0 {
		goto as
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
at:
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	b = j
	e = dM
	bW = 0
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aJ&32 == 0 {
		goto av
	}
	if aJ&64 != 0 {
		goto aw
	}
	bX = 28
ax:
	aK = b + bX
ay:
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(l0+51))))
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(l0+50))))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aL = int32(uint32(aJ)>>2) & 7
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	af = Fn8063(m, d6, d7, d8, aL, aK+aL*e, aK+aL*B, K+12)
	a = m.M
	if af < 0 {
		goto az
	}
	if af+u < l1 {
		goto aA
	}
	bY = l1 - u
aB:
	if l1 < 0 {
		goto aC
	}
	bZ = bY
aD:
	b1 = bZ
aE:
	C = b1 + e
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = C - bW
	if 0 < e {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if C < d9 {
		goto H
	}
	i = b
	goto E
aF:
	bk = l0 + 68
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if Y == bl {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	if bn != 0 {
		goto p
	}
	Fn2323(m, Y)
	a = m.M
p:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = bo
	bp = l0 + 84
	Z = *(*int32)(unsafe.Add(a, uint32(bp)))
	if Z == bo {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto q
	}
	Fn2323(m, Z)
	a = m.M
q:
	if c == 0 {
		goto aq
	}
	if d != 0 {
		n = d
		goto aG
	}
	aB = 0
	bs = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	if ab == bs {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53]))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54]))) = dE + -1
	Fn2386(m, ab)
	a = m.M
	v = ab
aI:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = 0
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+3836)))
	bw = bv + 4
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aC = v + -8
	*(*int32)(unsafe.Add(a, uint32(bx))) = aC
	by = v + -4
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx | dF&3
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(v+8))) = aB
	bz = bu + 3824
	dG = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC
	aD = v
aJ:
	if aD == 0 {
		at = aB
		au = c
		goto ad
	}
	n = aD
aG:
	bA = 0
	if c == bA {
		goto K
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+84)))
	if dI&33554432 == 0 {
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bC = n + 8
	aE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dJ <= aE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = aE + 1
	dK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(dK+aE<<2))) = c
	aF = 0
L:
	if aF < 0 {
		H = bA
		I = c
		J = n
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		k = n
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE == 0 {
		c4 = c
		c5 = n
		goto D
	}
	k = n
	goto b
ac:
	if bg != 0 {
		goto t
	}
	goto aF
v:
	Fn4456(m, O)
	a = m.M
	aA = ay
	goto u
aM:
	aD = bs
	goto aJ
aH:
	bt = Fn4588(m, 19608672)
	a = m.M
	if bt == 0 {
		goto aM
	}
	v = bt
	goto aI
K:
	Fn4503(m, 16937432, 569)
	a = m.M
	aF = -1
	goto L
aL:
	dL = Fn1700(m, n, c)
	a = m.M
	aF = dL
	goto L
as:
	dN = m.G0
	A = dN - 32
	m.G0 = A
	dO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if dP&16 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[35]))
	dS = Fn4454(m, dR, 16951421, A)
	a = m.M
	o = dQ
d:
	m.G0 = A + 32
	d4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto M
	}
	Fn2323(m, c)
	a = m.M
M:
	aI = 0
	if o == aI {
		aU = aI
		goto x
	}
	b = o
	e = aI
	bW = d4
	goto au
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if dT&16 == 0 {
		dU = *(*int32)(unsafe.Add(a, uint32(bG+12)))
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = dU
		dV = 0
		dW = *(*int32)(unsafe.Add(a, _consts[35]))
		dX = Fn4454(m, dW, 16835249, A+16)
		a = m.M
		o = dV
		goto d
	}
	bH = 19697544
	if c == bH {
		dY = Fn3336(m, j)
		a = m.M
		o = dY
		goto d
	}
	if j == bH {
		dZ = Fn3336(m, c)
		a = m.M
		o = dZ
		goto d
	}
	bI = 8
	ac = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	aG = *(*int32)(unsafe.Add(a, uint32(j+bI)))
	if !(ac <= aG^2147483647) {
		d0 = 0
		d1 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, d1, 16800623)
		a = m.M
		o = d0
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bJ&64 != 0 {
		ad = 127
		goto aO
	}
	bK = 2
	bL = int32(uint32(bJ)>>(uint(bK)%32)) & 7
	if bL == bK {
		goto aP
	}
	bM = 1114111
aQ:
	if bL == 1 {
		goto aR
	}
	bN = bM
aS:
	ad = bN
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bO&64 != 0 {
		bT = ad
		goto aT
	}
	bP = 2
	bQ = int32(uint32(bO)>>(uint(bP)%32)) & 7
	if bQ == bP {
		goto aU
	}
	bR = 1114111
aV:
	if bQ == 1 {
		goto aW
	}
	aH = bR
aX:
	if uint32(aH) < uint32(ad) {
		goto aY
	}
	bS = aH
aZ:
	bT = bS
aT:
	ae = Fn3297(m, aG+ac, bT)
	a = m.M
	if ae != 0 {
		goto a0
	}
	o = 0
	goto d
aP:
	bM = 65535
	goto aQ
aR:
	bN = 255
	goto aS
aU:
	bR = 65535
	goto aV
aW:
	aH = 255
	goto aX
aY:
	bS = ad
	goto aZ
a0:
	P = 0
	d2 = Fn3298(m, ae, P, c, P, ac, P)
	a = m.M
	d3 = Fn3298(m, ae, ac, j, P, aG, P)
	a = m.M
	o = ae
	goto d
av:
	d5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aK = d5
	goto ay
aw:
	bX = 20
	goto ax
N:
	g = b0 + e
	if g <= e {
		R = d
		al = u
		goto i
	}
	if d != 0 {
		h = d
		goto O
	}
	b2 = 0
	b3 = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	if ah == b3 {
		goto a1
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53]))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54]))) = eb + -1
	Fn2386(m, ah)
	a = m.M
	w = ah
a2:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+3836)))
	b7 = b6 + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aM = w + -8
	*(*int32)(unsafe.Add(a, uint32(b8))) = aM
	b9 = w + -4
	ec = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 | ec&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(w+8))) = b2
	ca = b5 + 3824
	ed = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ed + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7))) = aM
	aN = w
a3:
	if aN != 0 {
		h = aN
		goto O
	}
	cb = 0
	p = b
	q = cb
	r = cb
	goto c
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if l1 < 0 {
		goto N
	}
	if b0+u < l1 {
		goto N
	}
	b1 = l1 - u
	goto aE
aA:
	bY = af
	goto aB
aC:
	bZ = af
	goto aD
i:
	if B <= g {
		cG = 0
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g != 0 {
		goto Q
	}
	if B < am {
		goto Q
	}
	er = Fn3457(m, b)
	a = m.M
	x = er
g:
	if x != 0 {
		cG = x
		goto P
	}
	p = b
	q = 0
	r = R
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e != 0 {
		goto R
	}
	if g < ai {
		goto R
	}
	ee = Fn3457(m, b)
	a = m.M
	f = ee
h:
	if f != 0 {
		goto a4
	}
	p = b
	q = 0
	r = h
	goto c
a5:
	aN = b3
	goto a3
a1:
	b4 = Fn4588(m, 19608672)
	a = m.M
	if b4 == 0 {
		goto a5
	}
	w = b4
	goto a2
a4:
	if f == 0 {
		goto S
	}
	el = *(*int32)(unsafe.Add(a, uint32(h+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if em&33554432 == 0 {
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = co + 1
a6:
	en = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cp = h + 8
	aP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if en <= aP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = aP + 1
	eo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(eo+aP<<2))) = f
	aQ = 0
T:
	if -1 < aQ {
		goto a8
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if cq <= 1073741823 {
		goto a9
	}
	p = b
	q = 0
	r = h
	goto c
R:
	if e < 0 {
		goto ba
	}
	if g < ai {
		goto bb
	}
	aO = ai
bc:
	if -1 < aO {
		goto bd
	}
ba:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, eg, 16906276)
	a = m.M
	f = ef
	goto h
bd:
	cc = 19697544
	if g < e {
		ak = cc
		goto j
	}
	if ai <= e {
		ak = cc
		goto j
	}
	Q = aO - e
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aj&64 == 0 {
		goto be
	}
	if aj&32 == 0 {
		goto bf
	}
	cd = b + 20
bg:
	ce = cd + e
	if Q != 1 {
		goto bh
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	cg = cf & 255
	if cf < 0 {
		goto bi
	}
	ch = cg*24 + 19724404
bj:
	f = ch
	goto h
bb:
	aO = g
	goto bc
j:
	f = ak
	goto h
be:
	cl = b + 28
	cm = int32(uint32(aj)>>2) & 7
	if aj&32 != 0 {
		cn = cl
		goto bk
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = ej
bk:
	ek = Fn3316(m, cm, cn+cm*e, Q)
	a = m.M
	ak = ek
	goto j
bf:
	eh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = eh
	goto bg
bh:
	D = Fn3297(m, Q, 127)
	a = m.M
	if D != 0 {
		goto bl
	}
	f = 0
	goto h
bi:
	ch = cg<<5 + 19723380
	goto bj
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if ci&32 == 0 {
		goto bm
	}
	if ci&64 != 0 {
		goto bn
	}
	cj = 28
bo:
	ck = D + cj
bp:
	if Q == 0 {
		ak = D
		goto j
	}
	base.MemoryCopy(m, ck, ce, Q)
	f = D
	goto h
bm:
	ei = *(*int32)(unsafe.Add(a, uint32(D+28)))
	ck = ei
	goto bp
bn:
	cj = 20
	goto bo
a8:
	eq = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aR = eq + u
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		R = h
		al = aR
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		R = h
		al = aR
		goto i
	}
	Fn2323(m, f)
	a = m.M
	R = h
	al = aR
	goto i
S:
	Fn4503(m, 16937432, 569)
	a = m.M
	aQ = -1
	goto T
a7:
	ep = Fn1700(m, h, f)
	a = m.M
	aQ = ep
	goto T
a9:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr == 0 {
		goto ar
	}
	p = b
	q = 0
	r = h
	goto c
P:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI != 0 {
		goto U
	}
	Fn2323(m, b)
	a = m.M
U:
	ap = *(*int32)(unsafe.Add(a, uint32(aw)))
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ
	if ap == cJ {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		goto r
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		goto r
	}
	Fn2323(m, ap)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	c = cG
	d = R
	u = al
	goto Z
Q:
	if g < 0 {
		goto bq
	}
	if B < am {
		goto br
	}
	aS = am
bs:
	if -1 < aS {
		goto bt
	}
bq:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, et, 16906276)
	a = m.M
	x = es
	goto g
bt:
	cu = 19697544
	if B < g {
		ao = cu
		goto k
	}
	if am <= g {
		ao = cu
		goto k
	}
	S = aS - g
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if an&64 == 0 {
		goto bu
	}
	if an&32 == 0 {
		goto bv
	}
	cv = b + 20
bw:
	cw = cv + g
	if S != 1 {
		goto bx
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	cy = cx & 255
	if cx < 0 {
		goto by
	}
	cz = cy*24 + 19724404
bz:
	x = cz
	goto g
br:
	aS = B
	goto bs
k:
	x = ao
	goto g
bu:
	cD = b + 28
	cE = int32(uint32(an)>>2) & 7
	if an&32 != 0 {
		cF = cD
		goto bA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = ew
bA:
	ex = Fn3316(m, cE, cF+cE*g, S)
	a = m.M
	ao = ex
	goto k
bv:
	eu = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cv = eu
	goto bw
bx:
	E = Fn3297(m, S, 127)
	a = m.M
	if E != 0 {
		goto bB
	}
	x = 0
	goto g
by:
	cz = cy<<5 + 19723380
	goto bz
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cA&32 == 0 {
		goto bC
	}
	if cA&64 != 0 {
		goto bD
	}
	cB = 28
bE:
	cC = E + cB
bF:
	if S == 0 {
		ao = E
		goto k
	}
	base.MemoryCopy(m, cC, cw, S)
	x = E
	goto g
bC:
	ev = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cC = ev
	goto bF
bD:
	cB = 20
	goto bE
I:
	if e < 0 {
		goto bG
	}
	if C < aq {
		goto bH
	}
	aT = aq
bI:
	if -1 < aT {
		goto bJ
	}
bG:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, eA, 16906276)
	a = m.M
	y = ez
	goto f
bJ:
	cM = 19697544
	if C < e {
		as = cM
		goto l
	}
	if aq <= e {
		as = cM
		goto l
	}
	T = aT - e
	ar = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ar&64 == 0 {
		goto bK
	}
	if ar&32 == 0 {
		goto bL
	}
	cN = b + 20
bM:
	cO = cN + e
	if T != 1 {
		goto bN
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	cQ = cP & 255
	if cP < 0 {
		goto bO
	}
	cR = cQ*24 + 19724404
bP:
	y = cR
	goto f
bH:
	aT = C
	goto bI
l:
	y = as
	goto f
bK:
	cV = b + 28
	cW = int32(uint32(ar)>>2) & 7
	if ar&32 != 0 {
		cX = cV
		goto bQ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = eD
bQ:
	eE = Fn3316(m, cW, cX+cW*e, T)
	a = m.M
	as = eE
	goto l
bL:
	eB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cN = eB
	goto bM
bN:
	F = Fn3297(m, T, 127)
	a = m.M
	if F != 0 {
		goto bR
	}
	y = 0
	goto f
bO:
	cR = cQ<<5 + 19723380
	goto bP
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if cS&32 == 0 {
		goto bS
	}
	if cS&64 != 0 {
		goto bT
	}
	cT = 28
bU:
	cU = F + cT
bV:
	if T == 0 {
		as = F
		goto l
	}
	base.MemoryCopy(m, cU, cO, T)
	y = F
	goto f
bS:
	eC = *(*int32)(unsafe.Add(a, uint32(F+28)))
	cU = eC
	goto bV
bT:
	cT = 20
	goto bU
ap:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		k = d
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		k = d
		goto b
	}
	c4 = i
	c5 = d
	goto D
F:
	Fn4503(m, 16937432, 569)
	a = m.M
	aW = -1
	goto G
ao:
	eJ = Fn1700(m, d, i)
	a = m.M
	aW = eJ
	goto G
am:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		G = U
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		G = U
		goto e
	}
	Fn2323(m, k)
	a = m.M
	G = U
	goto e
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+87))))
	if eL&2 == 0 {
		goto bW
	}
	eM = *(*int32)(unsafe.Add(a, uint32(s+12)))
	c6 = eM
bX:
	eN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eO = Fn3437(m, 19697544, c6, eN)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto V
	}
	Fn2323(m, s)
	a = m.M
V:
	U = eO
	goto al
bW:
	c6 = s + 16
	goto bX
ai:
	dc = G
	goto aj
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cO, b, aU, am, cP, an, cQ, L, aV, aW, cR, cS, cT, aX, cU, cV int32
	var cW, cX, cY, N, cZ, z, c0, ao, c1, c2, c3, c4, c5, c6, c7, aY int32
	var c8, t, c9, da, aZ, E, a0, a1, a2, a3, a4, a5, a6, db, dc, dd int32
	var F, a7, de, a8, ap, a9, ba, df, dg, bb, bc, bd, dh, di, dj, aq int32
	var dk, dl, O, u, ar, be, dm, bf, as, bg, bh, l, dn, bi, bj, do int32
	var P, dp, dq, dr, ds, bk, dt, h, Q, bl, du, dv, dw, bm, dx, G int32
	var dy, bn, at, R, dz, bo, dA, bp, au, S, dB, bq, T, dC, br, r int32
	var d, bs, bt, av, dD, U, bu, dE, dF, dG, dH, bv, aw, bw, H, v int32
	var dI, dJ, V, W, bx, by, ax, bz, dK, bA, ay, az, bB, bC, bD, bE int32
	var bF, dL, bG, dM, bH, bI, X, bJ, bK, Y, bL, bM, i, dN, o, aA int32
	var aB, bN, Z, aa, dO, aC, dP, dQ, bO, I, ab, dR, bP, bQ, bR, bS int32
	var bT, A, bU, bV, dS, bW, bX, bY, dT, bZ, dU, ac, w, b0, ad, b1 int32
	var dV, aD, aE, dW, b2, aF, B, e, C, b3, aG, dX, aH, dY, dZ, J int32
	var b4, d0, b5, b6, aI, b7, b8, ae, af, d1, d2, b9, x, ca, cb, cc int32
	var cd, aJ, ce, d3, cf, d4, aK, n, d5, d6, d7, cg, d8, ch, aL, d9 int32
	var ea, aM, ci, cj, j, eb, p, aN, aO, ag, ah, ec, aP, ed, ee, ck int32
	var K, ai, ef, cl, cm, cn, co, cp, D, cq, cr, eg, cs, ct, cu, eh int32
	var cv, ei, aj, y, cw, ak, ej, aQ, al, ek, cx, q, k, el, em, cy int32
	var en, cz, aR, eo, ep, aS, s, eq, er, es, cA, et, eu, cB, cC, aT int32
	var cD, cE, cF, cG, ev, cH, cI, cJ, f, g, cK, cL, cM, cN, c int32
	_, _ = cY, dH
	cO = m.G0
	b = cO - 32
	m.G0 = b
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	if uint32(l2) < 2 {
		goto V
	}
	am = 0
	cP = Fn4626(m, 16932780, l2, am, 1)
	a = m.M
	if cP == am {
		c = am
		goto a
	}
V:
	if l2 < 1 {
		z = aU
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = m.G0
	L = cQ - 16
	m.G0 = L
	if an == 19619644 {
		N = 1
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+48)))
	if aW == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aW+132)))
	if cR == 0 {
		goto s
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = Fn507(m, an, cT)
	a = m.M
	if aX != -1 {
		goto W
	}
	cU = Fn4469(m)
	a = m.M
	if cU != 0 {
		N = cS
		goto k
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aX
	N = 1
k:
	m.G0 = L + 16
	if N != 0 {
		goto X
	}
	c = 0
a:
	m.G0 = b + 32
	return c
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	if ao < c0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c1, 16798682)
	a = m.M
	c = ao
	goto a
X:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = cZ
	goto r
s:
	cV = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	cY = Fn4454(m, cX, 17024217, L)
	a = m.M
	N = cW
	goto k
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c2 != 0 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, c4, 16930704)
		a = m.M
		c = c3
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+60)))
	if c5 != c7 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aY == 0 {
		goto aa
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	a6 = int32(uint32(c8) >> 31)
ab:
	if !(a6 < 1) {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dc, 16996673)
		a = m.M
		c = db
		goto a
	}
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dh != 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+4)))
	Fn4467(m, dj, 16905138)
	a = m.M
	c = 0
	goto a
Z:
	dd = m.G0
	F = dd - 16
	m.G0 = F
	a7 = Fn2340(m, l0, 19708364, F+12)
	a = m.M
	if a7 < 1 {
		bb = a7
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a8 = Fn2345(m, de)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba
	if ba != 0 {
		goto u
	}
	Fn2323(m, ap)
	a = m.M
u:
	if a8 < 1 {
		bb = a8
		goto t
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dg, 16996673)
	a = m.M
	bd = df
ae:
	m.G0 = F + 16
	if bd != 0 {
		goto ac
	}
	c = 0
	goto a
aa:
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		c9 = 0
		da = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, da, 16930704)
		a = m.M
		c = c9
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
af:
	E = Fn2349(m, t, 19708364)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto v
	}
	Fn2323(m, t)
	a = m.M
v:
	if E == 0 {
		c = 0
		goto a
	}
	a2 = Fn2345(m, E)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2323(m, E)
	a = m.M
w:
	a5 = 0
	if a2 < a5 {
		c = a5
		goto a
	}
	a6 = a2
	goto ab
t:
	if bb != 0 {
		goto ag
	}
	bc = 19619644
ah:
	bd = bc
	goto ae
ag:
	bc = 0
	goto ah
ad:
	aq = 0
	dk = Fn8092(m, l0)
	a = m.M
	if dk < aq {
		c = aq
		goto a
	}
	if -1 < z {
		goto ai
	}
	dl = m.G0
	O = dl - 16
	m.G0 = O
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if u != 0 {
		goto aj
	}
	ar = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar < dm {
		goto ak
	}
	Fn4467(m, be, 16798682)
	a = m.M
	l = ar
g:
	m.G0 = O + 16
	if l == 0 {
		goto x
	}
	if l != 19619644 {
		goto al
	}
	dn = 0
	bi = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[112])) = bj
	if bj != 0 {
		goto y
	}
	Fn2323(m, 19619644)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn4467(m, do, 16996199)
	a = m.M
	c = dn
	goto a
b:
	if f == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	c = aq
	goto a
x:
	cJ = 0
	f = cJ
	g = cJ
	goto b
z:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	f = cI
	g = cH
	goto b
c:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = ev
	goto a
ai:
	i = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if i == 0 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	aA = dN - o
	if z < aA {
		goto an
	}
	aB = aA
ao:
	bN = 0
	if bN < o {
		goto ap
	}
	if aA <= z {
		goto aq
	}
ap:
	Z = aB + o
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if o != 0 {
		goto A
	}
	if Z < aa {
		goto A
	}
	dO = Fn3457(m, i)
	a = m.M
	w = dO
e:
	if w != 0 {
		ad = w
		goto n
	}
	cH = bN
	goto z
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = u
	as = Fn920(m, 19719520, O+12, -2147483647, 0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		l = as
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		l = as
		goto g
	}
	Fn2323(m, u)
	a = m.M
	l = as
	goto g
ak:
	Fn4467(m, be, 16930704)
	a = m.M
	l = ar
	goto g
al:
	P = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dp = *(*int32)(unsafe.Add(a, uint32(P+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	if dp != dr {
		goto as
	}
	ds = Fn8061(m, P, l, 1)
	a = m.M
	d = ds
at:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto B
	}
	Fn2323(m, l)
	a = m.M
B:
	av = 0
	dD = m.G0
	U = dD - 16
	m.G0 = U
	if d == av {
		H = -1
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if dE&16 != 0 {
		H = 0
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	dG = *(*int32)(unsafe.Add(a, _consts[35]))
	dH = Fn4454(m, dG, 17023138, U)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		H = -1
		goto h
	}
	aw = -1
	bw = bv + aw
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		H = aw
		goto h
	}
	Fn2323(m, d)
	a = m.M
	H = aw
h:
	m.G0 = U + 16
	if 0 <= H {
		goto au
	}
	f = av
	g = 0
	goto b
as:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19571608
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	dt = m.G0
	h = dt - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if P == bk {
		goto av
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P | bm
	dx = Fn2368(m, Q, h+12, 19709856, h+8)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if -1 < dx {
		goto aw
	}
	if G&1 != 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	bn = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto C
	}
	Fn2323(m, G)
	a = m.M
C:
	at = 0
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R&1 != 0 {
		r = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		r = at
		goto d
	}
	Fn2323(m, R)
	a = m.M
	r = at
d:
	m.G0 = h + 16
	d = r
	goto at
av:
	bl = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if bl == 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if du != 0 {
		r = 0
		goto d
	}
ax:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4466(m, Q, dw, 16896653)
	a = m.M
	r = dv
	goto d
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	bp = -2
	au = Fn922(m, Q, dA&bp, G&bp, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S&1 != 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	bq = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto D
	}
	Fn2323(m, S)
	a = m.M
D:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T&1 != 0 {
		r = au
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	br = dC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = br
	if br != 0 {
		r = au
		goto d
	}
	Fn2323(m, T)
	a = m.M
	r = au
	goto d
au:
	v = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if v != 0 {
		goto ay
	}
	dI = Fn2414(m, 7)
	a = m.M
	ay = dI
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	if ay != 0 {
		goto aA
	}
	az = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		c = az
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		c = az
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = az
	goto a
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	W = dJ - V
	if 0 < V {
		goto aB
	}
	if W <= W {
		goto aC
	}
aB:
	bx = Fn3456(m, v, V, W+V)
	a = m.M
	if bx != 0 {
		ax = bx
		goto o
	}
	bA = 0
aD:
	ay = bA
	goto az
o:
	bz = l0 + 72
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dK + W
	bA = ax
	goto aD
aC:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		ax = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	ax = v
	goto o
aA:
	Fn3451(m, b+28, d)
	a = m.M
	if d == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	bF = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dL == bF {
		f = av
		g = bF
		goto b
	}
	bG = l0 + 84
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dM == 0 {
		goto c
	}
	bH = 0
	bI = l0 + 68
	X = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	if X == bH {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto q
	}
	Fn2323(m, X)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(bG)))
	if Y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto c
	}
	Fn2323(m, Y)
	a = m.M
	goto c
E:
	dW = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	b2 = z - dW
	if b2 < 1 {
		goto c
	}
	aF = l0 + 72
	B = b2
	e = aE
	C = 0
F:
	b3 = Fn8093(m, l0, B)
	a = m.M
	if -1 < b3 {
		goto aE
	}
	aG = 0
	dX = m.G0
	aH = dX - 16
	m.G0 = aH
	dY = *(*int32)(unsafe.Add(a, _consts[113]))
	dZ = Fn4474(m, dY)
	a = m.M
	if dZ == aG {
		aI = aG
		goto G
	}
	J = Fn4477(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	if b4 == 0 {
		goto H
	}
	d0 = Fn1789(m, b4, aH+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if d0 != 27 {
		goto H
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto I
	}
	Fn2323(m, J)
	a = m.M
I:
	aI = 1
G:
	m.G0 = aH + 16
	if aI == 0 {
		f = e
		g = C
		goto b
	}
	goto F
am:
	aD = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if aD == 0 {
		goto x
	}
	aE = aD
	goto E
an:
	aB = z
	goto ao
n:
	b1 = l0 + 72
	dV = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	aE = ad
	goto E
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		ad = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
	ad = i
	goto n
A:
	if o < 0 {
		goto aF
	}
	if Z < aa {
		goto aG
	}
	aC = aa
aH:
	if -1 < aC {
		goto aI
	}
aF:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, dQ, 16906276)
	a = m.M
	w = dP
	goto e
aI:
	bO = 19697544
	if Z < o {
		ac = bO
		goto i
	}
	if aa <= o {
		ac = bO
		goto i
	}
	I = aC - o
	ab = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ab&64 == 0 {
		goto aJ
	}
	if ab&32 == 0 {
		goto aK
	}
	bP = i + 20
aL:
	bQ = bP + o
	if I != 1 {
		goto aM
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	bS = bR & 255
	if bR < 0 {
		goto aN
	}
	bT = bS*24 + 19724404
aO:
	w = bT
	goto e
aG:
	aC = Z
	goto aH
i:
	w = ac
	goto e
aJ:
	bX = i + 28
	bY = int32(uint32(ab)>>2) & 7
	if ab&32 != 0 {
		bZ = bX
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = dT
aP:
	dU = Fn3316(m, bY, bZ+bY*o, I)
	a = m.M
	ac = dU
	goto i
aK:
	dR = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bP = dR
	goto aL
aM:
	A = Fn3297(m, I, 127)
	a = m.M
	if A != 0 {
		goto aQ
	}
	w = 0
	goto e
aN:
	bT = bS<<5 + 19723380
	goto aO
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bU&32 == 0 {
		goto aR
	}
	if bU&64 != 0 {
		goto aS
	}
	bV = 28
aT:
	bW = A + bV
aU:
	if I == 0 {
		ac = A
		goto i
	}
	base.MemoryCopy(m, bW, bQ, I)
	w = A
	goto e
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bW = dS
	goto aU
aS:
	bV = 20
	goto aT
aV:
	if q == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(k+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if em&33554432 == 0 {
		goto J
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
aW:
	en = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cz = k + 8
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if en <= aR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = aR + 1
	eo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(eo+aR<<2))) = q
	aS = 0
K:
	if aS < 0 {
		f = q
		g = k
		goto b
	}
	s = Fn594(m, k, 16903895)
	a = m.M
	if s != 0 {
		goto aY
	}
	aT = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto L
	}
	Fn2323(m, q)
	a = m.M
L:
	if aT != 0 {
		goto a0
	}
	f = 0
	g = k
	goto b
aE:
	if b3 == 0 {
		goto a1
	}
	if C != 0 {
		n = C
		goto M
	}
	b7 = 0
	b8 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	if af == b8 {
		goto a2
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53]))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54]))) = d2 + -1
	Fn2386(m, af)
	a = m.M
	x = af
a3:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+3836)))
	cc = cb + 4
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aJ = x + -8
	*(*int32)(unsafe.Add(a, uint32(cd))) = aJ
	ce = x + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd | d3&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(x+8))) = b7
	cf = ca + 3824
	d4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cb
	*(*int32)(unsafe.Add(a, uint32(cc))) = aJ
	aK = x
a4:
	if aK != 0 {
		n = aK
		goto M
	}
	f = e
	g = 0
	goto b
H:
	Fn4456(m, J)
	a = m.M
	aI = aG
	goto G
N:
	goto aV
O:
	ek = *(*int32)(unsafe.Add(a, uint32(al+8)))
	cx = B - ek
	if 0 < cx {
		B = cx
		e = al
		C = n
		goto F
	}
	q = al
	k = n
	goto N
a1:
	if C == 0 {
		goto c
	}
	q = e
	k = C
	goto N
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if d5 < 1 {
		goto a5
	}
	if e == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+84)))
	if d7&33554432 == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cg + 1
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ch = n + 8
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d8 <= aL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = aL + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+aL<<2))) = e
	aM = 0
Q:
	if aM < 0 {
		f = e
		g = n
		goto b
	}
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto R
	}
	Fn2323(m, e)
	a = m.M
R:
	j = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if j == 0 {
		goto a8
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aN = eb - p
	if B < aN {
		goto a9
	}
	aO = aN
ba:
	if 0 < p {
		goto bb
	}
	if aN <= B {
		goto bc
	}
bb:
	ag = aO + p
	ah = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if p != 0 {
		goto S
	}
	if ag < ah {
		goto S
	}
	ec = Fn3457(m, j)
	a = m.M
	y = ec
f:
	if y == 0 {
		cH = n
		goto z
	}
	ak = y
T:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej + aO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = ak
	goto O
bd:
	aK = b8
	goto a4
a2:
	b9 = Fn4588(m, 19608672)
	a = m.M
	if b9 == 0 {
		goto bd
	}
	x = b9
	goto a3
P:
	Fn4503(m, 16937432, 569)
	a = m.M
	aM = -1
	goto Q
a7:
	ea = Fn1700(m, n, e)
	a = m.M
	aM = ea
	goto Q
a8:
	aQ = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	if aQ != 0 {
		al = aQ
		goto O
	}
	f = 0
	g = n
	goto b
a9:
	aO = B
	goto ba
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		ak = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
	ak = j
	goto T
S:
	if p < 0 {
		goto be
	}
	if ag < ah {
		goto bf
	}
	aP = ah
bg:
	if -1 < aP {
		goto bh
	}
be:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn4467(m, ee, 16906276)
	a = m.M
	y = ed
	goto f
bh:
	ck = 19697544
	if ag < p {
		aj = ck
		goto j
	}
	if ah <= p {
		aj = ck
		goto j
	}
	K = aP - p
	ai = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ai&64 == 0 {
		goto bi
	}
	if ai&32 == 0 {
		goto bj
	}
	cl = j + 20
bk:
	cm = cl + p
	if K != 1 {
		goto bl
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	co = cn & 255
	if cn < 0 {
		goto bm
	}
	cp = co*24 + 19724404
bn:
	y = cp
	goto f
bf:
	aP = ag
	goto bg
j:
	y = aj
	goto f
bi:
	ct = j + 28
	cu = int32(uint32(ai)>>2) & 7
	if ai&32 != 0 {
		cv = ct
		goto bo
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = eh
bo:
	ei = Fn3316(m, cu, cv+cu*p, K)
	a = m.M
	aj = ei
	goto j
bj:
	ef = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cl = ef
	goto bk
bl:
	D = Fn3297(m, K, 127)
	a = m.M
	if D != 0 {
		goto bp
	}
	y = 0
	goto f
bm:
	cp = co<<5 + 19723380
	goto bn
bp:
	cq = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if cq&32 == 0 {
		goto bq
	}
	if cq&64 != 0 {
		goto br
	}
	cr = 28
bs:
	cs = D + cr
bt:
	if K == 0 {
		aj = D
		goto j
	}
	base.MemoryCopy(m, cs, cm, K)
	y = D
	goto f
bq:
	eg = *(*int32)(unsafe.Add(a, uint32(D+28)))
	cs = eg
	goto bt
br:
	cr = 20
	goto bs
J:
	Fn4503(m, 16937432, 569)
	a = m.M
	aS = -1
	goto K
aX:
	ep = Fn1700(m, k, q)
	a = m.M
	aS = ep
	goto K
aY:
	eq = *(*int32)(unsafe.Add(a, uint32(s+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+87))))
	if er&2 == 0 {
		goto bu
	}
	es = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cA = es
bv:
	et = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eu = Fn3437(m, 19697544, cA, et)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto U
	}
	Fn2323(m, s)
	a = m.M
U:
	aT = eu
	goto aZ
bu:
	cA = s + 16
	goto bv
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
	goto c
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, Z, aW, aX, aa, F, ab, ac, l, i, n, f, aY, u, G int32
	var z, aZ, a0, a1, a2, ad, ae, af, a3, o, d, a4, ag, H, p, ah int32
	var ai, q, aj, ak, I, al, A, v, J, B, K, L, a5, N, a6, am int32
	var an, O, ao, ap, aq, ar, as, at, a7, P, a8, w, a9, x, Q, au int32
	var av, C, R, S, ba, aw, ax, ay, bb, az, aA, aB, bc, T, bd, aC int32
	var aD, aE, be, aF, aG, aH, U, bf, aI, aJ, aK, aL, aM, bg, aN, aO int32
	var aP, bh, V, bi, aQ, W, bj, aR, D, aS, X, k, j, r, g, bk int32
	var y, Y, E, bl, bm, bn, bo, aT, aU, aV, bp, s, e, bq, h, t int32
	if !(uint32(l0) <= uint32(l1)) {
		return -1
	}
	if uint32(l1) <= uint32(l0) {
		goto h
	}
	b = l0
p:
	c = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch Z {
	case 0, 1, 2, 3:
		h = c
		goto c
	case 4, 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	default:
		t = -1
	case 11, 30, 34, 38:
		goto t
	case 12:
		goto u
	case 13, 31, 35, 39:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16, 20, 32, 33, 36, 37, 40, 41:
		goto y
	case 17:
		goto z
	case 23, 28:
		goto A
	case 24, 26, 29:
		goto B
	case 27:
		goto C
	}
d:
	return t
h:
	t = 0
	goto d
c:
	if uint32(h) < uint32(l1) {
		b = h
		goto p
	}
	goto h
i:
	aS = H + ah
	X = aS + -4
	if uint32(p) < 4 {
		goto D
	}
	k = aS + -8
	if uint32(k) <= uint32(D) {
		goto j
	}
	j = D
E:
	r = j + 4
	g = -1
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bk + -8 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		e = g
	case 8:
		goto I
	case 13:
		s = r
		goto e
	case 14, 34:
		goto J
	}
a:
	if e == 0 {
		goto K
	}
	return -1
k:
	D = al + I
	goto i
L:
	aQ = q
	W = al
M:
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(q) <= uint32(bj) {
		goto N
	}
	aR = aQ + -1
	if aR == 0 {
		goto k
	}
	aQ = aR
	W = W + 4
	goto M
B:
	if uint32(c) < uint32(l1) {
		goto O
	}
	return -1
A:
	if uint32(c) < uint32(l1) {
		goto P
	}
	return -1
C:
	if uint32(c) < uint32(l1) {
		goto Q
	}
	return -1
g:
	h = b + 8
	goto c
t:
	if uint32(c) < uint32(l1) {
		goto R
	}
	return -1
u:
	if uint32(c) < uint32(l1) {
		goto S
	}
	return -1
q:
	if uint32(c) < uint32(l1) {
		goto T
	}
	return -1
x:
	if b+8 == l1 {
		goto U
	}
	aq = -1
V:
	return aq
W:
	A = c
	v = 0
X:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(J) <= uint32((l1-A)>>2) {
		goto Y
	}
	return -1
w:
	if uint32(c) < uint32(l1) {
		goto Z
	}
	return -1
v:
	if uint32(c) < uint32(l1) {
		goto aa
	}
	return -1
r:
	if uint32(c) < uint32(l1) {
		goto ab
	}
	return -1
y:
	if uint32(c) < uint32(l1) {
		goto g
	}
	return -1
z:
	if uint32(c) < uint32(l1) {
		goto ac
	}
	return -1
s:
	if uint32(c) < uint32(l1) {
		goto W
	}
	return -1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(aW) < uint32(l2<<1) {
		goto g
	}
	return -1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(aX) < 12 {
		goto g
	}
	return -1
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aa) <= uint32((l1-c)>>2)) {
		return -1
	}
	F = b + 8
	ab = aa << 2
	ac = F + ab
	l = ac + -8
	if uint32(l) <= uint32(F) {
		goto l
	}
	i = F
ad:
	n = i + 4
	f = -1
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	switch aY + -8 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
		d = f
	case 8:
		goto ah
	case 13:
		o = n
		goto f
	case 14, 34:
		goto ai
	}
b:
	if d != 0 {
		return -1
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+ab)))
	if a4 == 0 {
		goto aj
	}
	return -1
l:
	d = 0
	goto b
f:
	if uint32(o) < uint32(l) {
		i = o
		goto ad
	}
	goto l
m:
	o = i + 8
	goto f
ae:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 17 < uint32(a3) {
		d = f
		goto b
	}
	goto m
ag:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	if uint32(l-i+-8) < 256 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = 0
ak:
	z = i + G
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32(u) <= uint32(aZ) {
		d = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32(u) <= uint32(a0) {
		d = f
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+10))))
	if uint32(u) <= uint32(a1) {
		d = f
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32(u) <= uint32(a2) {
		d = f
		goto b
	}
	ad = G + 4
	if ad != 256 {
		G = ad
		goto ak
	}
	ae = u << 3
	af = i + 264
	if uint32((l-af)>>2) < uint32(ae) {
		d = f
		goto b
	}
	o = af + ae<<2
	goto f
af:
	if uint32(l-n) < 32 {
		d = f
		goto b
	}
	o = i + 36
	goto f
ai:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	if uint32(l) <= uint32(i+8) {
		d = f
		goto b
	}
	o = i + 12
	goto f
ah:
	if uint32(n) < uint32(l) {
		goto m
	}
	d = f
	goto b
aj:
	h = ac + -4
	goto c
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(ag) <= uint32((l1-c)>>2)) {
		return -1
	}
	H = b + 8
	if !(uint32(H) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+12) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+16) < uint32(l1)) {
		return -1
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(uint32(p) <= 7) {
		return -1
	}
	if base.B2i32(3 < uint32(p))&p != 0 {
		return -1
	}
	if p&3 == 2 {
		return -1
	}
	ah = ag << 2
	ai = b + 20
	if p&1 == 0 {
		D = ai
		goto i
	}
	if !(uint32(ai) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+24) < uint32(l1)) {
		return -1
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aj = ah + -24
	if !(uint32(q) <= uint32(aj>>2)) {
		return -1
	}
	ak = 2
	I = q << (uint(ak) % 32)
	if !(uint32(q) <= uint32((aj-I)>>(uint(ak)%32))) {
		return -1
	}
	al = b + I + 28
	if q != 0 {
		goto L
	}
	goto k
al:
	return -1
Y:
	B = A + 4
	if J == 0 {
		goto am
	}
	K = B + J<<2
	L = K + -12
	a5 = Fn8272(m, B, L, l2)
	a = m.M
	if uint32(L) < uint32(l1) {
		goto an
	}
	return -1
n:
	if uint32(O) < uint32(l1) {
		A = O
		v = ap
		goto X
	}
	goto al
am:
	if B == v {
		h = B
		goto c
	}
	return -1
an:
	if a5 != 0 {
		return -1
	}
	N = K + -8
	if !(uint32(N) < uint32(l1)) {
		return -1
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a6 != 15 {
		return -1
	}
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(uint32(am) <= uint32((l1-N)>>2)) {
		return -1
	}
	an = -4
	O = K + an
	ao = O + am<<2 + an
	if v == 0 {
		ap = ao
		goto n
	}
	if ao == v {
		ap = v
		goto n
	}
	return -1
U:
	aq = 1
	goto V
T:
	ar = b + 8
	if !(uint32(ar) < uint32(l1)) {
		return -1
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(as) <= uint32((l1-c)>>2)) {
		return -1
	}
	at = as << 2
	a7 = Fn8272(m, b+12, ar+at+-8, l2)
	a = m.M
	if a7 != 0 {
		return -1
	}
	P = b + at
	if !(uint32(P) < uint32(l1)) {
		return -1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a8 != 1 {
		return -1
	}
	h = P + 4
	goto c
S:
	w = b + 8
	if !(uint32(w) < uint32(l1)) {
		return -1
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if !(uint32(a9) < uint32(l2)) {
		return -1
	}
	x = -1
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32((l1-w)>>2) < uint32(Q+x) {
		t = x
		goto d
	}
	au = Q << 2
	av = Fn8272(m, b+12, w+au+-4, l2)
	a = m.M
	if av != 1 {
		aw = w
		ax = Q
		ay = av
		goto ao
	}
	C = b + au
	if uint32(l1) <= uint32(C) {
		t = x
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32((l1-C)>>2) < uint32(R) {
		t = x
		goto d
	}
	S = C + 4
	ba = Fn8272(m, S, S+R<<2+-4, l2)
	a = m.M
	aw = S
	ax = R
	ay = ba
ao:
	if ay != 0 {
		t = x
		goto d
	}
	h = aw + ax<<2 + -4
	goto c
R:
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(bb) < uint32(l2) {
		goto g
	}
	return -1
Q:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(az) <= uint32((l1-c)>>2)) {
		return -1
	}
	aA = b + 8
	aB = az << 2
	bc = Fn8272(m, aA, aA+aB+-8, l2)
	a = m.M
	if bc != 0 {
		return -1
	}
	T = b + aB
	if !(uint32(T) < uint32(l1)) {
		return -1
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if bd != 1 {
		return -1
	}
	h = T + 4
	goto c
P:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aC) <= uint32((l1-c)>>2)) {
		return -1
	}
	aD = b + 8
	if !(uint32(aD) < uint32(l1)) {
		return -1
	}
	aE = b + 12
	if !(uint32(aE) < uint32(l1)) {
		return -1
	}
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(uint32(be) <= uint32(aF)) {
		return -1
	}
	if !(0 <= aF) {
		return -1
	}
	aG = b + 16
	aH = aG + aC<<2
	U = aH + -12
	bf = Fn8272(m, aG, U, l2)
	a = m.M
	if !(uint32(U) < uint32(l1)) {
		return -1
	}
	if bf != 0 {
		return -1
	}
	aI = aH + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if Z != 28 {
		goto ap
	}
	if aJ == 1 {
		h = aI
		goto c
	}
	return -1
ap:
	if 4294967294 <= uint32(aJ+-20) {
		h = aI
		goto c
	}
	return -1
O:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aK) <= uint32((l1-c)>>2)) {
		return -1
	}
	aL = b + 8
	if !(uint32(aL) < uint32(l1)) {
		return -1
	}
	aM = b + 12
	if !(uint32(aM) < uint32(l1)) {
		return -1
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(uint32(bg) <= uint32(aN)) {
		return -1
	}
	if !(0 <= aN) {
		return -1
	}
	aO = b + 16
	aP = aK << 2
	bh = Fn8272(m, aO, aO+aP+-16, l2)
	a = m.M
	if bh != 0 {
		return -1
	}
	V = b + aP
	if !(uint32(V) < uint32(l1)) {
		return -1
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if bi != 1 {
		return -1
	}
	h = V + 4
	goto c
N:
	return -1
D:
	if D == X {
		h = X
		goto c
	}
	return -1
K:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if bq == 0 {
		h = X
		goto c
	}
	return -1
j:
	e = 0
	goto a
e:
	if uint32(s) < uint32(k) {
		j = s
		goto E
	}
	goto j
o:
	s = j + 8
	goto e
F:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if 17 < uint32(bp) {
		e = g
		goto a
	}
	goto o
H:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	if uint32(k-j+-8) < 256 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Y = 0
aq:
	E = j + Y
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if uint32(y) <= uint32(bl) {
		e = g
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if uint32(y) <= uint32(bm) {
		e = g
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(E+10))))
	if uint32(y) <= uint32(bn) {
		e = g
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E+11))))
	if uint32(y) <= uint32(bo) {
		e = g
		goto a
	}
	aT = Y + 4
	if aT != 256 {
		Y = aT
		goto aq
	}
	aU = y << 3
	aV = j + 264
	if uint32((k-aV)>>2) < uint32(aU) {
		e = g
		goto a
	}
	s = aV + aU<<2
	goto e
G:
	if uint32(k-r) < 32 {
		e = g
		goto a
	}
	s = j + 36
	goto e
J:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	if uint32(k) <= uint32(j+8) {
		e = g
		goto a
	}
	s = j + 12
	goto e
I:
	if uint32(r) < uint32(k) {
		goto o
	}
	e = g
	goto a
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bH, g, bI, bJ, b, i, Y, Z, bK, bL, w, bM, r, aa, ab, ac int32
	var s, x, ad, y, ae, z, af, ag, ah, A, ai, bN, aj, t, ak, bO int32
	var B, al, am, an, ao, ap, aq, ar, bP, bQ, bR, d, I, as, at, bS int32
	var au, bT, C, bU, u, av, aw, ax, v, D, J, ay, az, aA, aB, aC int32
	var aD, K, aE, aF, l, bV, bW, e, bX, f, aG, aH, L, aI, aJ, aK int32
	var N, E, bY, aL, bZ, aM, b0, aN, O, aO, aP, aQ, aR, aS, aT, aU int32
	var F, aV, aW, aX, aY, aZ, a0, a1, j, b1, G, b2, P, Q, a2, k int32
	var R, a3, a4, S, a5, a6, h, a7, a8, a9, ba, bb, bc, bd, T, be int32
	var bf, bg, bh, bi, bj, n, bk, o, U, H, b3, bl, b4, bm, b5, bn int32
	var V, bo, bp, bq, br, bs, bt, bu, bv, W, bw, bx, by, bz, bA, X int32
	var bB, bC, bD, bE, bF, bG, p, q, c int32
	bH = m.G0
	g = bH - 16
	m.G0 = g
	bI = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = Fn8517(m, bI, l1, l2, bJ)
	a = m.M
	if b == 0 {
		goto d
	}
	i = Fn2347(m, b)
	a = m.M
	if i != -1 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z == 0 {
		goto g
	}
d:
	c = 0
a:
	m.G0 = g + 16
	return c
c:
	Fn2323(m, q)
	a = m.M
	c = p
	goto a
t:
	ar = l0 + 52
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn900(m, bR, bQ, l1, l2)
	a = m.M
	if d != 0 {
		goto u
	}
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = I
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at == 0 {
		p = I
		q = b
		goto c
	}
	c = I
	goto a
g:
	Fn2323(m, b)
	a = m.M
	goto d
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bL = m.G0
	w = bL - 16
	m.G0 = w
	bM = Fn1934(m, bK, b, i, w+12)
	a = m.M
	if bM != -3 {
		goto v
	}
	s = -1
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = x
	m.G0 = w + 16
	if s < 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad+y)))
	z = 8
	af = *(*int32)(unsafe.Add(a, uint32(ad+z)))
	*(*int32)(unsafe.Add(a, uint32(ae+z))) = af
	*(*int32)(unsafe.Add(a, uint32(af+y))) = ae
	ag = l0 + z
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	*(*int32)(unsafe.Add(a, uint32(ah+y))) = A
	*(*int32)(unsafe.Add(a, uint32(A+z))) = ah
	*(*int32)(unsafe.Add(a, uint32(A+y))) = l0
	ai = l0 + 40
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		B = aj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = bO
x:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	if am != 0 {
		goto h
	}
	Fn2323(m, B)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		p = t
		q = b
		goto c
	}
	c = t
	goto a
w:
	if -1 < s {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto d
	}
	goto g
v:
	r = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if r == 0 {
		aa = 0
		s = aa
		x = aa
		goto e
	}
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		s = ab
		x = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	s = ab
	x = r
	goto e
u:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	au = 12
	bT = m.G0
	C = bT - 16
	m.G0 = C
	bU = Fn1934(m, bS, b, i, C+au)
	a = m.M
	if bU != -3 {
		goto y
	}
	v = -1
	D = 0
f:
	*(*int32)(unsafe.Add(a, uint32(g+au))) = D
	m.G0 = C + 16
	if v < 1 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto i
	}
	Fn2323(m, J)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA <= 1073741823 {
		goto A
	}
	c = d
	goto a
z:
	if -1 < v {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		c = K
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		c = K
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = K
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if u == 0 {
		av = 0
		v = av
		D = av
		goto f
	}
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		v = aw
		D = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	v = aw
	D = u
	goto f
A:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = d
	goto a
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bV < bW {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != l0 {
		goto D
	}
C:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	f = Fn2328(m, bX)
	a = m.M
	if f != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	L = 0
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		c = L
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		c = L
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = L
	goto a
D:
	F = 8
	aV = e + F
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(e+aX)))
	*(*int32)(unsafe.Add(a, uint32(aW+aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(aY+F))) = aW
	aZ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a0 = 16
	a1 = *(*int32)(unsafe.Add(a, uint32(e+a0)))
	j = g + F
	b1 = m.G0
	G = b1 - a0
	m.G0 = G
	b2 = *(*int32)(unsafe.Add(a, uint32(l+F)))
	if b2 != 0 {
		goto F
	}
	P = 0
	if j == P {
		h = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = P
b:
	m.G0 = G + 16
	if -1 < h {
		goto G
	}
	a7 = 12
	a8 = l0 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = e
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = e
	*(*int32)(unsafe.Add(a, uint32(e+a7))) = a9
	*(*int32)(unsafe.Add(a, uint32(aV))) = l0
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto H
	}
	c = 0
	goto a
E:
	aK = 24
	*(*int32)(unsafe.Add(a, uint32(f+aK))) = d
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = *(*int32)(unsafe.Add(a, uint32(N+aK)))
	if bY != 19614452 {
		goto I
	}
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
J:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
K:
	bZ = Fn1961(m, N, b, i, f)
	a = m.M
	aN = bZ
L:
	if -1 < aN {
		goto M
	}
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		c = O
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		c = O
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = O
	goto a
M:
	aQ = 8
	aR = l0 + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = f
	aT = 12
	*(*int32)(unsafe.Add(a, uint32(aS+aT))) = f
	*(*int32)(unsafe.Add(a, uint32(f+aQ))) = aS
	*(*int32)(unsafe.Add(a, uint32(f+aT))) = l0
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU <= 1073741823 {
		goto N
	}
	c = d
	goto a
I:
	if 1073741823 < E {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
O:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
P:
	b0 = Fn1962(m, N, b, i, f)
	a = m.M
	aN = b0
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	c = d
	goto a
G:
	if h != 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bg <= 1073741823 {
		goto R
	}
	c = d
	goto a
F:
	Q = Fn1934(m, l, aZ, a1, G+12)
	a = m.M
	if Q != -3 {
		goto S
	}
	a2 = -1
	if j == 0 {
		h = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = a2
	goto b
S:
	if Q == -1 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if k != 0 {
		goto U
	}
T:
	R = 0
	if j == R {
		h = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = R
	goto b
U:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if a3 == 0 {
		goto V
	}
	Fn1942(m, a3, 2, l, aZ, 0)
	a = m.M
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a4 + 1
W:
	Fn1972(m, l, a1, Q, k)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = k
		h = 1
		goto b
	}
	S = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		h = S
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		h = S
		goto b
	}
	Fn2323(m, k)
	a = m.M
	h = S
	goto b
H:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	T = 0
	if bd == T {
		p = T
		q = d
		goto c
	}
	c = T
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	bi = 24
	bj = e + bi
	n = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d
	bk = e + 20
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = b
	U = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(U+bi)))
	if b3 != 19614452 {
		goto X
	}
	if 1073741823 < H {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
Z:
	b4 = Fn1961(m, U, b, i, e)
	a = m.M
	bn = b4
aa:
	if -1 < bn {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		goto n
	}
	Fn2323(m, V)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto p
	}
	Fn2323(m, o)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu <= 1073741823 {
		goto ac
	}
	c = 0
	goto a
R:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh == 0 {
		p = d
		q = b
		goto c
	}
	c = d
	goto a
ab:
	bw = 8
	bx = l0 + bw
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = e
	bz = 12
	*(*int32)(unsafe.Add(a, uint32(by+bz))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bw))) = by
	*(*int32)(unsafe.Add(a, uint32(e+bz))) = l0
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
ad:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		goto q
	}
	Fn2323(m, X)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto r
	}
	Fn2323(m, o)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if bF <= 1073741823 {
		goto ae
	}
	c = d
	goto a
X:
	if 1073741823 < H {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
af:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
ag:
	b5 = Fn1962(m, U, b, i, e)
	a = m.M
	bn = b5
	goto aa
ac:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	W = 0
	if bv == W {
		p = W
		q = n
		goto c
	}
	c = W
	goto a
ae:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		c = d
		goto a
	}
	p = d
	q = n
	goto c
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, a1, a2, H, W, X, a3, Y, a4, I, Z, aa, a5, a6, J, ab int32
	var ac, a7, a8, q, n, r, K, ad, y, z, ae, o, af, ag, ah, ai int32
	var aj, a9, A, s, e, ba, t, bb, u, bc, v, w, bd, ak, be, B int32
	var bf, bg, bh, bi, al, bj, C, bk, bl, bm, bn, am, bo, D, bp, bq int32
	var br, bs, an, bt, E, bu, bv, bw, bx, ao, ap, aq, p, ar, as, at int32
	var au, by, av, b, c, d, bz, aw, bA, ax, bB, ay, bC, bD, az, bE int32
	var aA, bF, aB, bG, aC, bH, bI, aD, bJ, aE, bK, aF, bL, aG, bM, bN int32
	var aH, bO, aI, bP, aJ, bQ, aK, bR, bS, aL, bT, aM, bU, aN, bV, aO int32
	var bW, L, N, F, O, f, aP, bX, i, g, bY, h, aQ, bZ, b0, aR int32
	var b1, b2, aS, b3, b4, aT, b5, b6, aU, b7, b8, aV, b9, ca, aW, aX int32
	var cb, cc, aY, aZ, P, G, j, k, cd, ce, Q, cf, a0, cg, R, ch int32
	var ci, S, cj, ck, T, cl, cm, U, cn, co, V, cp, cq, l int32
	if l1 == 0 {
		return 0
	}
	x = l0 ^ -1
	if uint32(l2) < 23 {
		L = x
		N = l1
		F = l2
		goto f
	}
	if l1&3 == 0 {
		q = x
		n = l1
		r = l2
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a2 = *(*int32)(unsafe.Add(a, uint32((a1^x)&255<<2)+uint32(_consts[169])))
	H = a2 ^ int32(uint32(x)>>8)
	W = l1 + 1
	X = l2 + -1
	if X == 0 {
		goto c
	}
	if W&3 == 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Y = 2
	a4 = *(*int32)(unsafe.Add(a, uint32((a3^H)&255<<(uint(Y)%32))+uint32(_consts[169])))
	I = a4 ^ int32(uint32(H)>>8)
	Z = l1 + Y
	aa = l2 + -2
	if aa == 0 {
		goto d
	}
	if Z&3 == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^I)&255<<2)+uint32(_consts[169])))
	J = a6 ^ int32(uint32(I)>>8)
	ab = l1 + 3
	ac = l2 + -3
	if ac == 0 {
		goto e
	}
	if ab&3 == 0 {
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^J)&255<<2)+uint32(_consts[169])))
	q = a8 ^ int32(uint32(J)>>8)
	n = l1 + 4
	r = l2 + -4
b:
	K = base.I32_div_u_s(r, int32(20))
	ad = K + -1
	if ad != 0 {
		goto g
	}
	y = 0
	aq = q
	p = n
	ar = y
	as = y
	at = y
	au = y
h:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	av = by ^ aq
	b = 8
	c = 255
	d = 2
	bz = *(*int32)(unsafe.Add(a, uint32(av&c<<(uint(d)%32))+uint32(_consts[169])))
	aw = int32(uint32(av)>>(uint(b)%32)) ^ bz
	bA = *(*int32)(unsafe.Add(a, uint32(aw&c<<(uint(d)%32))+uint32(_consts[169])))
	ax = int32(uint32(aw)>>(uint(b)%32)) ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(ax&c<<(uint(d)%32))+uint32(_consts[169])))
	ay = int32(uint32(ax)>>(uint(b)%32)) ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(ay&c<<(uint(d)%32))+uint32(_consts[169])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = bC ^ as ^ bD ^ int32(uint32(ay)>>(uint(b)%32))
	bE = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[169])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[169])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[169])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[169])))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = bH ^ ar ^ bI ^ int32(uint32(aC)>>(uint(b)%32))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[169])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[169])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[169])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[169])))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = bM ^ at ^ bN ^ int32(uint32(aG)>>(uint(b)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[169])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[169])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[169])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[169])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = bR ^ au ^ bS ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[169])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[169])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[169])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[169])))
	L = int32(uint32(aO)>>(uint(b)%32)) ^ bW
	N = p + 20
	F = K*-20 + r
f:
	if uint32(F) < 8 {
		G = L
		j = N
		k = F
		goto i
	}
	O = L
	f = N
	aP = F
j:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	i = 255
	g = 2
	bY = *(*int32)(unsafe.Add(a, uint32((bX^O)&i<<(uint(g)%32))+uint32(_consts[169])))
	h = 8
	aQ = bY ^ int32(uint32(O)>>(uint(h)%32))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b0 = *(*int32)(unsafe.Add(a, uint32((bZ^aQ)&i<<(uint(g)%32))+uint32(_consts[169])))
	aR = int32(uint32(aQ)>>(uint(h)%32)) ^ b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^aR)&i<<(uint(g)%32))+uint32(_consts[169])))
	aS = int32(uint32(aR)>>(uint(h)%32)) ^ b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aS)&i<<(uint(g)%32))+uint32(_consts[169])))
	aT = int32(uint32(aS)>>(uint(h)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aT)&i<<(uint(g)%32))+uint32(_consts[169])))
	aU = int32(uint32(aT)>>(uint(h)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aU)&i<<(uint(g)%32))+uint32(_consts[169])))
	aV = int32(uint32(aU)>>(uint(h)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aV)&i<<(uint(g)%32))+uint32(_consts[169])))
	aW = int32(uint32(aV)>>(uint(h)%32)) ^ ca
	aX = 7
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+aX))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aW)&i<<(uint(g)%32))+uint32(_consts[169])))
	aY = int32(uint32(aW)>>(uint(h)%32)) ^ cc
	aZ = f + h
	P = aP + -8
	if uint32(aX) < uint32(P) {
		O = aY
		f = aZ
		aP = P
		goto j
	}
	G = aY
	j = aZ
	k = P
i:
	if k == 0 {
		l = G
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^G)&255<<2)+uint32(_consts[169])))
	Q = ce ^ int32(uint32(G)>>8)
	if k == 1 {
		l = Q
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	a0 = 2
	cg = *(*int32)(unsafe.Add(a, uint32((cf^Q)&255<<(uint(a0)%32))+uint32(_consts[169])))
	R = cg ^ int32(uint32(Q)>>8)
	if k == a0 {
		l = R
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ci = *(*int32)(unsafe.Add(a, uint32((ch^R)&255<<2)+uint32(_consts[169])))
	S = ci ^ int32(uint32(R)>>8)
	if k == 3 {
		l = S
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ck = *(*int32)(unsafe.Add(a, uint32((cj^S)&255<<2)+uint32(_consts[169])))
	T = ck ^ int32(uint32(S)>>8)
	if k == 4 {
		l = T
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^T)&255<<2)+uint32(_consts[169])))
	U = cm ^ int32(uint32(T)>>8)
	if k == 5 {
		l = U
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^U)&255<<2)+uint32(_consts[169])))
	V = co ^ int32(uint32(U)>>8)
	if k == 6 {
		l = V
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^V)&255<<2)+uint32(_consts[169])))
	l = cq ^ int32(uint32(V)>>8)
a:
	return l ^ -1
c:
	q = H
	n = W
	r = X
	goto b
d:
	q = I
	n = Z
	r = aa
	goto b
e:
	q = J
	n = ab
	r = ac
	goto b
g:
	z = 0
	ae = q
	o = n
	af = ad
	ag = z
	ah = z
	ai = z
	aj = z
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	A = a9 ^ ae
	s = 22
	e = 1020
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(s)%32))&e)+uint32(_consts[170])))
	t = 14
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[171])))
	u = 6
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[172])))
	v = 255
	w = 2
	bd = *(*int32)(unsafe.Add(a, uint32(A&v<<(uint(w)%32))+uint32(_consts[173])))
	ak = ba ^ (bb ^ (bc ^ bd))
	be = *(*int32)(unsafe.Add(a, uint32(o+16)))
	B = be ^ aj
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(s)%32))&e)+uint32(_consts[170])))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[171])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[172])))
	bi = *(*int32)(unsafe.Add(a, uint32(B&v<<(uint(w)%32))+uint32(_consts[173])))
	al = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = bj ^ ai
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(s)%32))&e)+uint32(_consts[170])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[171])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[172])))
	bn = *(*int32)(unsafe.Add(a, uint32(C&v<<(uint(w)%32))+uint32(_consts[173])))
	am = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(o+8)))
	D = bo ^ ag
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(s)%32))&e)+uint32(_consts[170])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[171])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[172])))
	bs = *(*int32)(unsafe.Add(a, uint32(D&v<<(uint(w)%32))+uint32(_consts[173])))
	an = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(o+4)))
	E = bt ^ ah
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(s)%32))&e)+uint32(_consts[170])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(t)%32))&e)+uint32(_consts[171])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[172])))
	bx = *(*int32)(unsafe.Add(a, uint32(E&v<<(uint(w)%32))+uint32(_consts[173])))
	ao = bu ^ (bv ^ (bw ^ bx))
	ap = af + -1
	if ap != 0 {
		ae = ak
		o = o + 20
		af = ap
		ag = an
		ah = ao
		ai = am
		aj = al
		goto k
	}
	aq = ak
	p = n + K*20 + -20
	ar = an
	as = ao
	at = am
	au = al
	goto h
}
func Fn8713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, al, am, an, bN, ao, D, s, ap, bO, aq, ar, as, V, bP, E int32
	var at, F, au, g, av, G, H, bQ, aw, ax, ay, bR, az, bS, bT, aA int32
	var aB, bU, aC, W, X, aD, aE, bV, aF, bW, bX, aG, bY, Y, aH, I int32
	var bZ, aI, b0, aJ, b1, b2, aK, b3, b4, b5, b6, b7, b8, b9, aL, ca int32
	var cb, cc, aM, aN, cd, ce, cf, j, b, aO, aP, aQ, cg, ch, aR, ci int32
	var cj, aS, aT, ck, cl, cm, cn, aU, aV, aW, h, co, cp, cq, cr, cs int32
	var ct, aX, cu, n, cv, cw, cx, cy, cz, t, cA, cB, cC, r, d, J int32
	var K, o, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aY, cM, u, aZ, cN int32
	var cO, cP, z, v, a0, cQ, p, w, cR, cS, Z, cT, aa, ab, a1, a2 int32
	var cU, L, ac, cV, cW, cX, cY, a3, cZ, a4, a5, a6, ad, q, c0, c1 int32
	var c2, c3, c4, c5, c6, N, a7, O, ae, a8, a9, c7, ba, c8, P, A int32
	var B, e, af, f, c9, ag, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var bb, dk, bc, bd, be, C, dl, ah, Q, dm, dn, bf, bg, x, bh, bi int32
	var R, do, dp, k, bj, dq, dr, y, ds, S, dt, bk, bl, bm, du, bn int32
	var dv, dw, bo, bp, dx, bq, ai, aj, br, bs, dy, bt, dz, dA, bu, dB int32
	var ak, bv, T, dC, bw, dD, bx, dE, by, dF, bz, bA, dG, dH, dI, dJ int32
	var dK, dL, l, c, bB, bC, bD, dM, dN, bE, dO, dP, bF, bG, dQ, dR int32
	var dS, dT, bH, bI, bJ, i, dU, dV, dW, dX, dY, dZ, bK, d0, bL, U int32
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = bM + -5
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(al) < uint32(am) {
		goto n
	}
	an = am
o:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(bN)+4))
p:
	D = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	aq = (bO + 42) >> 3
	if uint32(ap) < uint32(aq) {
		z = D
		v = s
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	V = ar - as
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = V + bP
	at = ap - aq
	if uint32(E) < uint32(at) {
		goto q
	}
	F = at
r:
	au = 65535
	if uint32(F) < uint32(au) {
		goto s
	}
	g = au
t:
	if uint32(an) <= uint32(g) {
		goto u
	}
	if base.B2i32(l1 != 4)&base.B2i32(F == 0) != 0 {
		z = D
		v = s
		goto a
	}
	if g != E {
		z = D
		v = s
		goto a
	}
	if l1 == 0 {
		z = D
		v = s
		goto a
	}
u:
	av = 0
	G = base.B2i32(l1 == 4) & base.B2i32(g == E)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	if H < 14 {
		goto v
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
	aw = int32(int64(bQ) | int64(G<<(uint(H)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + ay
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ax+bR))) = uint8(aw)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + ay
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bS))) = uint8(bT)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	aB = int32(uint32(G&65535) >> (uint(16-aA) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(aB)
	W = aA + -13
	X = aB
w:
	if W < 9 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aE
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aD+bV))) = uint8(X)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF + aE
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(aF+bW))) = uint8(bX)
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174]))) = Y
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(Y)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + I
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bZ))) = uint8(av)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + I
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aI+b0))) = uint8(Y)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + I
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = 65535
	*(*uint8)(unsafe.Add(a, uint32(aJ+b1))) = uint8(b2)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK + I
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = 255
	*(*uint8)(unsafe.Add(a, uint32(aK+b3))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b5 + av
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(b6+b7+-4))) = uint8(g)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = 8
	ca = int32(uint32(g) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b8+b9+-3))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = -1
	aN = g ^ aM
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+-2))) = uint8(aN)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = int32(uint32(aN) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cd+ce+aM))) = uint8(cf)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	if aO != 16 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+cg))) = uint8(ch)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aQ
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(aR+ci))) = uint8(cj)
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = uint16(aS)
	aU = aS
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aU
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aV) < uint32(aW) {
		goto B
	}
	h = aW
C:
	if h == 0 {
		goto e
	}
	if h == 0 {
		goto D
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, co, cp, h)
D:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cq + h
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr + h
	cs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cs + h
	ct = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ct - h
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX - h
	if aX != h {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
e:
	if ar == as {
		r = g
		goto E
	}
	if uint32(V) < uint32(g) {
		goto F
	}
	n = g
G:
	if n == 0 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, cw, cx+cy, n)
H:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cz + n
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cA + n
	cB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cB - n
	cC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cC + n
	r = g - n
E:
	if r == 0 {
		goto I
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		u = d
		aZ = J
		goto J
	}
	if uint32(K) < uint32(r) {
		goto K
	}
	o = r
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K - o
	if o == 0 {
		goto M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, J, cD, o)
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+24))
	switch cF + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
f:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cK + o
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cL + o
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	u = aY
	aZ = cM
J:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ + r
	cN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cN - r
	cO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cO + r
I:
	if G == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	v = cP
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ao != a0 {
		goto P
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = cQ
Q:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	if uint32(q) <= uint32(c0) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = q
R:
	if z != 0 {
		goto S
	}
	return 3
n:
	an = al
	goto o
q:
	F = E
	goto r
s:
	g = F
	goto t
v:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
	aC = int32(int64(bU) | int64(G<<(uint(H)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(aC)
	W = H + 3
	X = aC
	goto w
x:
	if W < 1 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aG+bY))) = uint8(X)
	goto d
y:
	if aO < 8 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(aT+ck))) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	aU = cn + -8
	goto z
B:
	h = aV
	goto C
F:
	n = V
	goto G
K:
	o = K
	goto L
O:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = Fn8702(m, cI, J, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	goto f
N:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cH = Fn8699(m, cG, J, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	goto f
P:
	p = ao - a0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(p) < uint32(w) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 2
	if w == 0 {
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, cR, cS-w, w)
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Z
	ad = Z
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ad
	q = ad
	goto Q
T:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(p) < uint32(cT-aa) {
		ac = aa
		goto g
	}
	ab = aa - w
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ab
	if ab == 0 {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a1, a1+w, ab)
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if 1 < uint32(a2) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = a2 + 1
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(cU) <= uint32(L) {
		ac = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = L
	ac = L
g:
	if p == 0 {
		goto Y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	base.MemoryCopy(m, cV+ac, cX-p, p)
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a3 = cY + p
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a3
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	a5 = cZ - a4
	if uint32(p) < uint32(a5) {
		goto Z
	}
	a6 = a5
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = a6 + a4
	ad = a3
	goto V
Z:
	a6 = p
	goto aa
S:
	switch l1 {
	case 0, 4:
		goto h
	default:
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q == c3 {
		return 1
	}
h:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = c6 - q
	if uint32(c5) <= uint32(N) {
		A = q
		B = N
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a7 < O {
		A = q
		B = N
		goto b
	}
	ae = q - O
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a7 - O
	if ae == 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a8, a8+O, ae)
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if 1 < uint32(a9) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = a9 + 1
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ba = c7 + N
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(c8) <= uint32(P) {
		A = P
		B = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = P
	A = P
	B = ba
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(B) < uint32(af) {
		goto ad
	}
	f = af
ae:
	if f == 0 {
		C = A
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af - f
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = c9 + A
	if f == 0 {
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, ag, da, f)
ag:
	db = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	switch dc + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
i:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dh + f
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di + f
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bb = dj + f
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bb
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	bd = dk - bc
	if uint32(f) < uint32(bd) {
		goto aj
	}
	be = bd
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = be + bc
	C = bb
af:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	if uint32(C) <= uint32(dl) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = C
al:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Q = C - ah
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	bf = dm - (dn+42)>>3
	bg = 65535
	if uint32(bf) < uint32(bg) {
		goto am
	}
	x = bg
an:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(x) < uint32(bh) {
		goto ao
	}
	bi = bh
ap:
	if uint32(bi) <= uint32(Q) {
		goto aq
	}
	R = 0
	if l1 == R {
		U = R
		goto c
	}
	if base.B2i32(l1 == 4)|base.B2i32(C != ah) == 0 {
		U = R
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if dp != 0 {
		U = R
		goto c
	}
aq:
	if uint32(Q) < uint32(x) {
		goto ar
	}
	k = x
as:
	bj = 0
	if l1 != 4 {
		y = bj
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr != 0 {
		y = bj
		goto j
	}
	y = base.B2i32(uint32(Q) <= uint32(x))
j:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	if S < 14 {
		goto at
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
	bk = int32(int64(dt) | int64(y<<(uint(S)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bl + bm
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bl+du))) = uint8(bk)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bn + bm
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dv))) = uint8(dw)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	bp = int32(uint32(y&65535) >> (uint(16-bo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(bp)
	ai = bo + -13
	aj = bp
au:
	if ai < 9 {
		goto av
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br + bs
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(br+dy))) = uint8(aj)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + bs
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(bt+dz))) = uint8(dA)
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174]))) = ak
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(ak)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv + T
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bv+dC))) = uint8(k)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bw + T
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = 8
	dE = int32(uint32(k) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = by + T
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = k ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bA + T
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dH = int32(uint32(bz) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bA+dG))) = uint8(dH)
	if k == ak {
		goto l
	}
	if k == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, dI+dJ, ds+ah, k)
l:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dK + k
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL + k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	if bB != 16 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC + bD
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(bC+dM))) = uint8(dN)
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bE + bD
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(bE+dO))) = uint8(dP)
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = uint16(bF)
	bH = bF
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = bH
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(bI) < uint32(bJ) {
		goto az
	}
	i = bJ
aA:
	if i == 0 {
		goto m
	}
	if i == 0 {
		goto aB
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dU, dV, i)
aB:
	dW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dW + i
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dX + i
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dY + i
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dZ - i
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bK - i
	if bK != i {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d0
m:
	if y != 0 {
		goto aC
	}
	bL = 0
aD:
	U = bL
c:
	return U
ad:
	f = B
	goto ae
ai:
	df = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dg = Fn8702(m, df, ag, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dg
	goto i
ah:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	de = Fn8699(m, dd, ag, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	goto i
aj:
	be = f
	goto ak
am:
	x = bf
	goto an
ao:
	bi = x
	goto ap
ar:
	k = Q
	goto as
at:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))))
	bq = int32(int64(dx) | int64(y<<(uint(S)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = uint16(bq)
	ai = S + 3
	aj = bq
	goto au
av:
	if ai < 1 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 1
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bu+dB))) = uint8(aj)
	goto k
aw:
	if bB < 8 {
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(bG+dQ))) = uint8(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = uint16(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	bH = dT + -8
	goto ax
az:
	i = bI
	goto aA
aC:
	bL = 2
	goto aD
}
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, h, N, o, v, w, x, O, P, Q, b, y, q, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, R, f, z, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, S, T, U, r int32
	var V, a1, a2, W, X, t, Y, Z, a3, E, A, aa, F, ab, ac, a4 int32
	var G, p, ad, ae, H, af, d, B, a5, ag, a6, a7, a8, a9, ba, bb int32
	var ah, I, bc, bd, u, J, ai, aj, s, be, bf, ak, C, n, e, bg int32
	var bh, al, bi, bj, bk, bl, am, an, bm, bn, bo, bp, ao, ap, bq, br int32
	var bs, bt, aq, ar, as, at, K, au, D, L, bu, av, aw, g, k, ax int32
	var l, i, j, c int32
	_ = bu
	ay = m.G0
	h = ay - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	N = l2 - l1
	if 1 <= N {
		goto l
	}
	c = -1
a:
	m.G0 = h + 16
	return c
l:
	o = l0 + 72
	v = l0 + 352
	w = l0 + 356
	x = l0 + 360
	O = l0 + 340
	P = l0 + 344
	Q = l0 + 348
	b = l1
	y = N
	q = 0
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o+az))))
	switch aA + -5 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		i = 0
		j = b
	case 4, 5, 16:
		goto q
	case 9:
		t = b
		goto h
	case 17, 19, 20, 21, 22:
		goto r
	case 18:
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = i
	goto a
d:
	i = 0
	j = l
	goto b
t:
	c = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	ax = l2 - g
	if 0 < ax {
		b = g
		y = ax
		q = k
		goto m
	}
	goto t
i:
	H = ae + 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	af = l2 - H
	if 1 <= af {
		goto u
	}
	c = -1
	goto a
e:
	l = p
	goto d
j:
	l = A + 1
	goto d
r:
	g = b + 1
	k = q
	goto c
h:
	Y = 1
	Z = t + Y
	if Y <= l2-Z {
		goto v
	}
	c = -1
	goto a
q:
	S = 1
	T = b + S
	U = l2 - T
	if S <= U {
		goto w
	}
	c = -1
	goto a
s:
	if q != 0 {
		p = b
		goto e
	}
	R = 1
	f = b + R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	z = l2 - f
	if R <= z {
		goto x
	}
	c = -1
	goto a
p:
	if 4 <= uint32(y) {
		goto y
	}
	c = -2
	goto a
o:
	if 3 <= uint32(y) {
		goto z
	}
	c = -2
	goto a
n:
	if y == 1 {
		c = -2
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aC != 0 {
		p = b
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aE == 0 {
		p = b
		goto e
	}
	g = b + 2
	k = q
	goto c
z:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aG != 0 {
		p = b
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aI == 0 {
		p = b
		goto e
	}
	g = b + 3
	k = q
	goto c
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aK != 0 {
		p = b
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aM == 0 {
		p = b
		goto e
	}
	g = b + 4
	k = q
	goto c
x:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	switch aO + -5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
	default:
		i = 0
		j = f
		goto b
	case 17, 19:
		goto C
	}
	if 4 <= uint32(z) {
		goto D
	}
	c = -2
	goto a
B:
	if 3 <= uint32(z) {
		goto E
	}
	c = -2
	goto a
A:
	if z != 1 {
		goto F
	}
	c = -2
	goto a
C:
	g = b + 2
	k = 1
	goto c
F:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aQ != 0 {
		l = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aS == 0 {
		l = f
		goto d
	}
	g = b + 3
	k = 1
	goto c
E:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aU != 0 {
		l = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aW == 0 {
		l = f
		goto d
	}
	g = b + 4
	k = 1
	goto c
D:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aY != 0 {
		l = f
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if a0 == 0 {
		l = f
		goto d
	}
	g = b + 5
	k = 1
	goto c
w:
	r = T
	V = U
G:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	switch a2 + -9 {
	case 0, 1, 12:
		goto H
	default:
		p = r
		goto e
	case 5:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	t = r
	goto h
H:
	W = -1
	X = V + W
	if X <= 0 {
		c = W
		goto a
	}
	r = r + 1
	V = X
	goto G
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o+a3))))
	if E&254 == 12 {
		ad = E
		ae = t
		goto i
	}
	A = t
	aa = E
	F = l2 + -2 - t
I:
	ab = aa & 255
	if 21 < uint32(ab) {
		goto j
	}
	if int32(1)<<(uint(ab)%32)&2098688 == 0 {
		goto j
	}
	if F <= 0 {
		goto J
	}
	ac = A + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o+a4))))
	if G&254 == 12 {
		ad = G
		ae = ac
		goto i
	}
	A = ac
	aa = G
	F = F + -1
	goto I
J:
	c = -1
	goto a
u:
	d = H
	B = af
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o+a5))))
	if ag == ad {
		goto L
	}
	switch ag {
	case 0, 1, 2, 8:
		i = 0
		j = d
		goto b
	case 3:
		goto M
	default:
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	}
	u = d + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	J = u
Q:
	ai = l2 - J
	if 0 < ai {
		d = J
		B = ai
		goto K
	}
	c = -1
	goto a
L:
	aj = 1
	s = d + aj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	if aj <= l2-s {
		goto R
	}
	c = -1
	goto a
M:
	ah = 1
	I = Fn9079(m, l0, d+ah, l2, h+12)
	a = m.M
	if I < ah {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = bc
	goto Q
T:
	u = d + 4
	goto f
g:
	l = d
	goto d
P:
	if 4 <= uint32(B) {
		goto U
	}
	c = -2
	goto a
O:
	if 3 <= uint32(B) {
		goto V
	}
	c = -2
	goto a
N:
	if B == 1 {
		c = -2
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if a7 != 0 {
		goto g
	}
	u = d + 2
	goto f
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if a9 != 0 {
		goto g
	}
	u = d + 3
	goto f
U:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bb == 0 {
		goto T
	}
	goto g
S:
	if I != 0 {
		c = I
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = bd
	goto d
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o+be))))
	switch bf + -9 {
	case 0, 1, 12:
		goto W
	case 2:
		as = s
		goto k
	default:
		i = 0
		j = s
		goto b
	case 8:
		K = s
	}
X:
	au = 1
	D = K + au
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	if l2-D < au {
		c = -1
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bu = base.B2i32(L == 62)
	if L == 62 {
		goto Y
	}
	av = D
Z:
	if L == 62 {
		goto aa
	}
	aw = 0
ab:
	i = aw
	j = av
	goto b
k:
	at = 1
	i = at
	j = as + at
	goto b
W:
	ak = d + 2
	if !(1 <= l2-ak) {
		c = -1
		goto a
	}
	C = l2 - d
	n = 0
	e = ak
ac:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o+bg))))
	switch bh + -5 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		l = e
		goto d
	case 4, 5, 16:
	case 6:
		as = e
		goto k
	case 12:
		K = e
		goto X
	case 17, 19:
		goto ag
	}
	aq = -1
	ar = n + aq
	if 0 < C+ar+-2 {
		n = ar
		e = e + 1
		goto ac
	}
	c = aq
	goto a
af:
	ao = -2
	if uint32(C+n+ao) < 4 {
		c = ao
		goto a
	}
	ap = 0
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if br != 0 {
		i = ap
		j = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bt == 0 {
		i = ap
		j = e
		goto b
	}
	g = d - n + 6
	k = 0
	goto c
ae:
	am = -2
	if uint32(C+n+am) < 3 {
		c = am
		goto a
	}
	an = 0
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bn != 0 {
		i = an
		j = e
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bp == 0 {
		i = an
		j = e
		goto b
	}
	g = d - n + 5
	k = 0
	goto c
ad:
	if C+n != 3 {
		goto ah
	}
	c = -2
	goto a
ag:
	g = d - n + 3
	k = 0
	goto c
ah:
	al = 0
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bj != 0 {
		i = al
		j = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bl == 0 {
		i = al
		j = e
		goto b
	}
	g = d - n + 4
	k = 0
	goto c
Y:
	av = K + 2
	goto Z
aa:
	aw = 3
	goto ab
}
func Fn9323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, g, d, an, P, ao, b5, ap, u, k, aq, b6, Q, ar, as, at int32
	var v, b7, au, av, R, aw, b8, ax, w, l, ay, b9, S, az, aA, aB int32
	var x, ca, aC, aD, T, aE, cb, aF, y, n, aG, cc, U, aH, aI, aJ int32
	var z, cd, aK, aL, V, aM, ce, aN, A, o, aO, cf, W, aP, aQ, aR int32
	var cg, aS, ch, aT, f, h, X, i, aU, aV, aW, Y, aX, aY, aZ, Z int32
	var ci, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, B int32
	var C, aa, D, ab, be, bf, cj, ac, bg, bh, p, E, F, ad, bi, ae int32
	var bj, bk, bl, bm, bn, j, G, bo, c, ck, bp, cl, bq, cm, br, cn int32
	var bs, co, bt, cp, bu, cq, bv, cr, cs, bw, bx, by, e, bz, af, bA int32
	var ct, bB, H, q, bC, cu, ag, bD, bE, bF, I, cv, bG, bH, ah, bI int32
	var cw, bJ, J, r, bK, cx, ai, bL, bM, bN, K, cy, bO, bP, aj, bQ int32
	var cz, bR, L, s, bS, cA, ak, bT, bU, bV, N, cB, bW, bX, al, bY int32
	var cC, bZ, O, t, b0, cD, am, b1, b2, b3, cE, b int32
	_, _, _, _, _, _, _, _ = b6, b9, cc, cf, cu, cx, cA, cD
	b4 = m.G0
	g = b4 - 16
	switch l0 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	return -1
a:
	return b
k:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aS != 58 {
		aT = l1
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ch == 58 {
		goto l
	}
	return 0
j:
	d = 0
	an = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	P = an + -48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(ao+-48) <= 9 {
		goto m
	}
	as = P
	at = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(as)
	v = l1 + at
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b7 != 46 {
		b = d
		goto a
	}
	au = v + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	R = av + -48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if uint32(aw+-48) <= 9 {
		goto o
	}
	aA = 1
	aB = R
p:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(aB)
	x = au + aA
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ca != 46 {
		b = d
		goto a
	}
	aC = x + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	T = aD + -48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if uint32(aE+-48) <= 9 {
		goto q
	}
	aI = 1
	aJ = T
r:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aJ)
	z = aC + aI
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cd != 46 {
		b = d
		goto a
	}
	aK = z + 1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	V = aL + -48
	if 9 < uint32(V) {
		b = d
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 9 < uint32(aM+-48) {
		aQ = V
		aR = 1
		goto s
	}
	if aL == 48 {
		b = d
		goto a
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aN = -48
	A = ce + aN
	o = 10
	aO = V*o + aM + aN
	cf = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto t
	}
	W = aO
u:
	if 255 < uint32(W) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto v
	}
	aP = 2
w:
	aQ = W
	aR = aP
s:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aQ)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aR))))
	return base.B2i32(cg == 0)
m:
	if an == 48 {
		b = d
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	ap = -48
	u = b5 + ap
	k = 10
	aq = P*k + ao + ap
	b6 = base.B2i32(uint32(u) < uint32(k))
	if uint32(u) < uint32(k) {
		goto x
	}
	Q = aq
y:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(u) < uint32(k) {
		goto z
	}
	ar = 2
A:
	as = Q
	at = ar
	goto n
x:
	Q = u + aq*k
	goto y
z:
	ar = 3
	goto A
o:
	if av == 48 {
		b = d
		goto a
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	ax = -48
	w = b8 + ax
	l = 10
	ay = R*l + aw + ax
	b9 = base.B2i32(uint32(w) < uint32(l))
	if uint32(w) < uint32(l) {
		goto B
	}
	S = ay
C:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(w) < uint32(l) {
		goto D
	}
	az = 2
E:
	aA = az
	aB = S
	goto p
B:
	S = w + ay*l
	goto C
D:
	az = 3
	goto E
q:
	if aD == 48 {
		b = d
		goto a
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	aF = -48
	y = cb + aF
	n = 10
	aG = T*n + aE + aF
	cc = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		goto F
	}
	U = aG
G:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(y) < uint32(n) {
		goto H
	}
	aH = 2
I:
	aI = aH
	aJ = U
	goto r
F:
	U = y + aG*n
	goto G
H:
	aH = 3
	goto I
t:
	W = A + aO*o
	goto u
v:
	aP = 3
	goto w
e:
	f = 0
	h = aT
	X = aS
	i = -1
J:
	if X&255 != 58 {
		goto K
	}
	if i < 0 {
		goto L
	}
K:
	aU = base.I32_extend8_s(X)
	aV = aU + -48
	if uint32(aV) < 10 {
		Y = aV
		goto M
	}
	aW = aU | 32
	if 5 < uint32(aW+-97) {
		goto f
	}
	Y = aW + -87
M:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aY = aX + -48
	if uint32(aY) < 10 {
		a2 = aY
		goto g
	}
	aZ = aX | 32
	if uint32(aZ+-97) <= 5 {
		goto N
	}
	B = Y
	C = 1
c:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(B)
	aa = h + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D != 0 {
		goto O
	}
	if -1 < i {
		ac = f
		goto d
	}
	if f == 7 {
		ac = f
		goto d
	}
	return 0
l:
	aT = l1 + 1
	goto e
P:
	e = 0
	bz = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = bz + -48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if uint32(bA+-48) <= 9 {
		goto Q
	}
	bE = af
	bF = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bE)
	I = j + bF
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cv != 46 {
		b = e
		goto a
	}
	bG = I + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	ah = bH + -48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if uint32(bI+-48) <= 9 {
		goto S
	}
	bM = 1
	bN = ah
T:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bN)
	K = bG + bM
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cy != 46 {
		b = e
		goto a
	}
	bO = K + 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	aj = bP + -48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if uint32(bQ+-48) <= 9 {
		goto U
	}
	bU = 1
	bV = aj
V:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bV)
	N = bO + bU
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cB != 46 {
		b = e
		goto a
	}
	bW = N + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	al = bX + -48
	if 9 < uint32(al) {
		b = e
		goto a
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(bY+-48) {
		b2 = al
		b3 = 1
		goto W
	}
	if bX == 48 {
		b = e
		goto a
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	bZ = -48
	O = cC + bZ
	t = 10
	b0 = al*t + bY + bZ
	cD = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto X
	}
	am = b0
Y:
	if 255 < uint32(am) {
		b = e
		goto a
	}
	if uint32(O) < uint32(t) {
		goto Z
	}
	b1 = 2
aa:
	b2 = am
	b3 = b1
W:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b2)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bW+b3))))
	b = base.B2i32(cE == 0)
	goto a
h:
	f = f + 1
	h = bx
	X = bw
	i = by
	goto J
ab:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	bw = cs
	bx = aa + 1
	by = i
	goto h
b:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	ck = bo<<(uint(c)%32) | int32(uint32(bo)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ck)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	cl = bp<<(uint(c)%32) | int32(uint32(bp)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(cl)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cm = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cm)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	cn = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(cn)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	co = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(co)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cp = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cp)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cq = bu<<(uint(c)%32) | int32(uint32(bu)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cq)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	cr = bv<<(uint(c)%32) | int32(uint32(bv)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cr)
	if G == 0 {
		goto P
	}
	return 1
i:
	bi = 1
	ae = g + ad<<(uint(bi)%32)
	bj = (p-ad)<<(uint(bi)%32) + 2
	if bj == 0 {
		goto ac
	}
	base.MemoryCopy(m, ae-p<<1+14, ae, bj)
ac:
	if 6 < p {
		j = E
		G = F
		goto b
	}
	bk = 7 - p
	bl = 1
	if bl < bk {
		goto ad
	}
	bm = bl
ae:
	bn = bm << 1
	if bn == 0 {
		j = E
		G = F
		goto b
	}
	base.MemoryFill(m, ae, int32(0), bn)
	j = E
	G = F
	goto b
g:
	a3 = a2 + Y<<4
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a5 = a4 + -48
	if uint32(a5) < 10 {
		a7 = a5
		goto af
	}
	a6 = a4 | 32
	if 5 < uint32(a6+-97) {
		goto ag
	}
	a7 = a6 + -87
af:
	a8 = a7 + a3<<4
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	ba = a9 + -48
	if uint32(ba) < 10 {
		bc = ba
		goto ah
	}
	bb = a9 | 32
	if 5 < uint32(bb+-97) {
		goto ai
	}
	bc = bb + -87
ah:
	bd = 4
	B = bc + a8<<(uint(bd)%32)
	C = bd
	goto c
N:
	a2 = aZ + -87
	goto g
f:
	return 0
L:
	Z = 1
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(Z)%32)))) = uint16(ci)
	a0 = h + Z
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a1 == 0 {
		p = f
		E = a0
		F = Z
		ad = f
		goto i
	}
	if f != 7 {
		bw = a1
		bx = a0
		by = f
		goto h
	}
	goto f
ai:
	B = a8
	C = 3
	goto c
ag:
	B = a3
	C = 2
	goto c
d:
	bg = 0
	bh = base.B2i32(D == bg)
	if i < bg {
		j = h
		G = bh
		goto b
	}
	p = ac
	E = h
	F = bh
	ad = i
	goto i
O:
	ab = 0
	if f == 7 {
		b = ab
		goto a
	}
	if D == 58 {
		goto ab
	}
	if D != 46 {
		b = ab
		goto a
	}
	if 5 < uint32(f) {
		goto aj
	}
	if i < 0 {
		b = ab
		goto a
	}
aj:
	be = 1
	bf = f + be
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bf&7<<(uint(be)%32)))) = uint16(cj)
	ac = bf
	goto d
ad:
	bm = bk
	goto ae
Q:
	if bz == 48 {
		b = e
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bB = -48
	H = ct + bB
	q = 10
	bC = af*q + bA + bB
	cu = base.B2i32(uint32(H) < uint32(q))
	if uint32(H) < uint32(q) {
		goto ak
	}
	ag = bC
al:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(q) {
		goto am
	}
	bD = 2
an:
	bE = ag
	bF = bD
	goto R
ak:
	ag = H + bC*q
	goto al
am:
	bD = 3
	goto an
S:
	if bH == 48 {
		b = e
		goto a
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bJ = -48
	J = cw + bJ
	r = 10
	bK = ah*r + bI + bJ
	cx = base.B2i32(uint32(J) < uint32(r))
	if uint32(J) < uint32(r) {
		goto ao
	}
	ai = bK
ap:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(r) {
		goto aq
	}
	bL = 2
ar:
	bM = bL
	bN = ai
	goto T
ao:
	ai = J + bK*r
	goto ap
aq:
	bL = 3
	goto ar
U:
	if bP == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bR = -48
	L = cz + bR
	s = 10
	bS = aj*s + bQ + bR
	cA = base.B2i32(uint32(L) < uint32(s))
	if uint32(L) < uint32(s) {
		goto as
	}
	ak = bS
at:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(s) {
		goto au
	}
	bT = 2
av:
	bU = bT
	bV = ak
	goto V
as:
	ak = L + bS*s
	goto at
au:
	bT = 3
	goto av
X:
	am = O + b0*t
	goto Y
Z:
	b1 = 3
	goto aa
}
