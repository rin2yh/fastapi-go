//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58"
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
	Fn4734(m, 16797950, 17037819)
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
	fK = Fn89(m, l0, fG, fH, bi, fI, bk, 17050549, C)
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
	Fn4116(m, fu, 16915269)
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
	Fn3722(m, q)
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
	f2 = Fn89(m, l0, fY, fZ, bz, f0, bB, 17050878, D)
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
	gk = Fn89(m, l0, gg, gh, bQ, gi, bS, 17050688, E)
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
	gD = Fn89(m, l0, gz, gA, b7, gB, b9, 17042204, F)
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
	gM = Fn67(m, ch, 25, l0)
	a = m.M
	if gM == ch {
		goto A
	}
	r = 0
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = 17042298
	gN = m.G0
	G = gN - 16
	m.G0 = G
	gO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gO == r {
		goto bj
	}
	gP = Fn4117(m)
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
	g9 = Fn4805(m)
	a = m.M
	ha = Fn3721(m, g9, 1)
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
	he = Fn66(m, cE, 26, l0)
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
	cI = 17041893
	hh = m.G0
	I = hh - 16
	m.G0 = I
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi == k {
		goto bu
	}
	hj = Fn4117(m)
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
	hD = Fn4805(m)
	a = m.M
	hE = Fn3721(m, hD, 1)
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
	hN = Fn66(m, c8, 27, l0)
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
	dc = 17041989
	hQ = m.G0
	K = hQ - 16
	m.G0 = K
	hR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hR == l {
		goto bO
	}
	hS = Fn4117(m)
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
	ic = Fn4805(m)
	a = m.M
	id = Fn3721(m, ic, 1)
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
	iJ = Fn4805(m)
	a = m.M
	iK = Fn3721(m, iJ, 1)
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
	iW = Fn4805(m)
	a = m.M
	iX = Fn3721(m, iW, 1)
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
	i3 = Fn66(m, d2, 28, l0)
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
	d6 = 17042069
	i6 = m.G0
	O = i6 - 16
	m.G0 = O
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i7 == n {
		goto co
	}
	i8 = Fn4117(m)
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
	io = Fn4805(m)
	a = m.M
	ip = Fn3721(m, io, 1)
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
	is = Fn66(m, 1, 28, l0)
	a = m.M
	if is == 0 {
		goto T
	}
	dF = 0
	it = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = Fn88(m, l0, it, 1, 16866825, dF)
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
	iv = Fn4117(m)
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
	b = 20244784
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
	iy = Fn67(m, dG, 29, l0)
	a = m.M
	if iy == dG {
		goto U
	}
	dH = 0
	iz = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn88(m, l0, iz, 1, 16866903, dH)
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
	iB = Fn4117(m)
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
	js = Fn4805(m)
	a = m.M
	jt = Fn3721(m, js, 1)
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
	jF = Fn4805(m)
	a = m.M
	jG = Fn3721(m, jF, 1)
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
	jS = Fn68(m, eE, 6, l0, 26)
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
	eI = 16846951
	jV = m.G0
	Q = jV - 16
	m.G0 = Q
	jW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jW == o {
		goto cL
	}
	jX = Fn4117(m)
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
	kh = Fn4805(m)
	a = m.M
	ki = Fn3721(m, kh, 1)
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
	ku = Fn4805(m)
	a = m.M
	kv = Fn3721(m, ku, 1)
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
	kB = Fn68(m, fc, 6, l0, 26)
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
	fg = 17042131
	kE = m.G0
	S = kE - 16
	m.G0 = S
	kF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kF == p {
		goto c5
	}
	kG = Fn4117(m)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, cZ, 16915269)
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
	Fn3722(m, l)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dd, 16915269)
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
	Fn3722(m, p)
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
	eG = Fn89(m, l0, eD, eE, cc, ao, -5, 17042476, b9)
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
	Fn4116(m, dl, 16915269)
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
	Fn3722(m, q)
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
	Fn4734(m, 16797950, 17037819)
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
	G = Fn2362(m, 4)
	a = m.M
	if G != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = Fn1132(m, dr)
	a = m.M
d:
	er = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	al = er + -1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dp, 16915269)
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
	Fn3722(m, r)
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
	Fn2365(m, s)
	a = m.M
	goto d
aA:
	Fn2365(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = Fn1132(m, ep)
	a = m.M
	goto d
aB:
	Fn2365(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	eo = Fn1132(m, en)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto aC
	}
	dI = Fn4137(m)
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
	Fn2365(m, f)
	a = m.M
	N = l0 + 88
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dV + -1
	if e != 0 {
		goto aG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ae = Fn3603(m, 1, dW)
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
	ek = Fn89(m, l0, eh, ei, bY, aj, -5, 16995019, bV)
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
	bs = Fn2364(m, s, u<<3)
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
		dJ = Fn4137(m)
		a = m.M
		e = 0
		goto g
	}
	ac = ab + 12
	h = Fn4698(m, dH, ac)
	a = m.M
	if h != 0 {
		goto aX
	}
	dK = Fn4137(m)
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
	i = Fn3603(m, dY+1, dZ)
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
	Fn4734(m, 16797950, 17037819)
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
	cv = Fn759(m, eZ)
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
	b = Fn4698(m, fb, 48)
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
	k = Fn4698(m, fk, 16)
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
	Fn4116(m, eM, 16915269)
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
	Fn3722(m, w)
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
	e0 = Fn12679(m, cv, 16781332)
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, a9, ap, o, p, ba, aq, j, D, E, F, G, bb, bc, bd int32
	var H, I, q, J, K, g, ar, L, be, as, bf, c, bg, bh, bi, at int32
	var N, bj, au, O, bk, av, P, bl, aw, Q, bm, ax, R, bn, ay, S int32
	var bo, az, T, bp, aA, U, bq, aB, V, br, aC, W, bs, aD, X, bt int32
	var aE, Y, bu, aF, e, aG, aH, bv, bw, bx, by, k, aI, d, bz, r int32
	var bA, s, bB, aJ, t, bC, Z, i, aK, aL, aM, aN, aa, aO, aP, aQ int32
	var ab, aR, aS, bD, l, n, u, bE, bF, bG, f, ac, ad, v, ae, af int32
	var ag, w, aT, x, y, bH, bI, bJ, bK, aU, ah, z, aV, ai, aj, ak int32
	var A, aW, B, C, bL, aX, al, bM, bN, aY, aZ, a0, am, a1, a2, an int32
	var a3, bO, ao, a4, a5, h int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, a6, a7 int64
	_, _ = bh, bF
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+2704)))
	if a9 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
f:
	h = 1
c:
	m.G0 = b + 32
	return h
r:
	ap = 0
	o = l1 + -6
	if o < 1 {
		j = ap
		goto j
	}
	p = ap
s:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	switch ba + -9 {
	case 0, 3, 23:
		goto t
	default:
	case 26:
		j = p
		goto j
	}
g:
	a2 = 1
	if l1 < a2 {
		h = a2
		goto c
	}
	an = l0
	a3 = l1
u:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = bO + -9
	if 26 < uint32(ao) {
		goto v
	}
	if int32(1)<<(uint(ao)%32)&8388617 != 0 {
		goto w
	}
	if int32(1)<<(uint(ao)%32)&67108882 != 0 {
		goto f
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
	goto f
j:
	if o <= j {
		goto g
	}
	D = j
	E = j + 7
	F = 0
x:
	G = l0 + D
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(G+4))))
	if bb^1768189795|(bc^26478) != 0 {
		goto k
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	switch bd + -58 {
	case 0, 3:
		goto y
	default:
	}
k:
	am = 1
	a1 = D + am
	if a1 != o {
		D = a1
		E = E + am
		F = F + am
		goto x
	}
	goto g
t:
	aq = p + 1
	if o != aq {
		p = aq
		goto s
	}
	goto g
y:
	H = F
	I = E
z:
	q = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == 9 {
		goto l
	}
	if J == 32 {
		goto l
	}
	K = H
	g = 0
	ar = J
A:
	L = ar & 255
	be = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[3])))
	if be&7 != 0 {
		goto m
	}
	if uint32(L+-45) < 2 {
		goto m
	}
	if L != 95 {
		goto B
	}
m:
	as = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j+l0+8+K))))
	K = K + as
	g = g + as
	ar = bf
	goto A
l:
	a0 = 1
	H = H + a0
	I = I + a0
	goto z
B:
	if uint32(q+g) <= uint32(q) {
		goto k
	}
	c = Fn2362(m, g+1)
	a = m.M
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+32))) = 15
		bg = *(*int32)(unsafe.Add(a, _consts[1]))
		bh = Fn1132(m, bg)
		a = m.M
		h = 0
		goto c
	}
	if g == 0 {
		goto C
	}
	base.MemoryCopy(m, c, q, g)
C:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(bi)
	at = b + 23
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 0 {
		goto D
	}
	e = b + 19
a:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	aH = 16999566
	bv = *(*int32)(unsafe.Add(a, uint32(b)+19))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bv^761689205|(bw^56) == aG {
		d = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+19))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+23))))
	if bx^761689205|(by^11576) == 0 {
		d = aH
		goto b
	}
	k = 17002253
	bP = *(*int64)(unsafe.Add(a, uint32(b)+19))
	if bP == 13842226097709420 {
		d = k
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bR = *(*int64)(unsafe.Add(a, uint32(b+22)))
	if bQ^4122262847859159913|(bR^13841997588084781) == 0 {
		d = k
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(b+27))))
	if bS^7598805588527510377|(bT^3222894) == 0 {
		d = k
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+19))
	if bU == 3256433957804466540 {
		d = k
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bW = *(*int64)(unsafe.Add(a, uint32(b+22)))
	if bV^4122262847859159913|(bW^3256433729294841901) == 0 {
		d = k
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b+27))))
	if bX^7598805588527510377|(bY^758197614) == 0 {
		goto E
	}
	aI = c
F:
	d = aI
b:
	if c == d {
		f = c
		goto n
	}
	Fn2365(m, c)
	a = m.M
	if d&3 == 0 {
		i = d
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bz != 0 {
		goto G
	}
	n = d - d
H:
	u = Fn2362(m, n+1)
	a = m.M
	if u != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 15
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = Fn1132(m, bE)
	a = m.M
	h = 0
	goto c
D:
	if N == 95 {
		au = 45
		goto J
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))))
	au = bj
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(au)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if O == 0 {
		e = b + 20
		goto a
	}
	if O == 95 {
		av = 45
		goto K
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))))
	av = bk
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(av)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if P == 0 {
		e = b + 21
		goto a
	}
	if P == 95 {
		aw = 45
		goto L
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))))
	aw = bl
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aw)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if Q == 0 {
		e = b + 22
		goto a
	}
	if Q == 95 {
		ax = 45
		goto M
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	ax = bm
M:
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(ax)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if R == 0 {
		e = at
		goto a
	}
	if R == 95 {
		ay = 45
		goto N
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	ay = bn
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ay)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if S == 0 {
		e = b + 24
		goto a
	}
	if S == 95 {
		az = 45
		goto O
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	az = bo
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if T == 0 {
		e = b + 25
		goto a
	}
	if T == 95 {
		aA = 45
		goto P
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	aA = bp
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aA)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if U == 0 {
		e = b + 26
		goto a
	}
	if U == 95 {
		aB = 45
		goto Q
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))))
	aB = bq
Q:
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(aB)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if V == 0 {
		e = b + 27
		goto a
	}
	if V == 95 {
		aC = 45
		goto R
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))))
	aC = br
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aC)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if W == 0 {
		e = b + 28
		goto a
	}
	if W == 95 {
		aD = 45
		goto S
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))))
	aD = bs
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aD)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	if X == 0 {
		e = b + 29
		goto a
	}
	if X == 95 {
		aE = 45
		goto T
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))))
	aE = bt
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aE)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if Y == 0 {
		e = b + 30
		goto a
	}
	if Y == 95 {
		aF = 45
		goto U
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))))
	aF = bu
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aF)
	e = b + 31
	goto a
E:
	aI = 17002253
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l2+2700)))
	if ac != 0 {
		goto V
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v == 0 {
		x = ad
		y = v
		goto h
	}
	if v != ad&255 {
		x = ad
		y = v
		goto h
	}
	ae = f + 1
	af = 16999567
W:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if w == 0 {
		x = ag
		y = w
		goto h
	}
	aT = 1
	if w == ag&255 {
		ae = ae + aT
		af = af + aT
		goto W
	}
	x = ag
	y = w
h:
	if y-x&255 == 0 {
		goto o
	}
	bH = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, f)
	a = m.M
	if bH != 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2+2284)))
	Fn490(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+2696))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if bJ != 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2+2724)))
	if bK == 0 {
		goto p
	}
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto p
	}
	Fn2365(m, aU)
	a = m.M
p:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = a6
	Fn2365(m, f)
	a = m.M
	h = 0
	goto c
I:
	if n == 0 {
		goto Y
	}
	base.MemoryCopy(m, u, d, n)
Y:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(u+n))) = uint8(bG)
	f = u
	goto n
e:
	n = l - d
	goto H
d:
	aK = i + -5
	aL = i + -4
Z:
	aM = 4
	aN = aK + aM
	aa = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = aa
		goto Z
	}
	aQ = aN
	ab = aa
aa:
	aR = 1
	aS = aQ + aR
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bD != 0 {
		aQ = aS
		ab = ab + aR
		goto aa
	}
	l = aS
	goto e
G:
	r = d + 1
	if r&3 == 0 {
		i = r
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bA == 0 {
		l = r
		goto e
	}
	s = d + 2
	if s&3 == 0 {
		i = s
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bB == 0 {
		l = s
		goto e
	}
	aJ = 3
	t = d + aJ
	if t&aJ == 0 {
		i = t
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bC == 0 {
		l = t
		goto e
	}
	Z = d + 4
	if Z&3 != 0 {
		l = Z
		goto e
	}
	i = Z
	goto d
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if z == 0 {
		B = ah
		C = z
		goto i
	}
	if z != ah&255 {
		B = ah
		C = z
		goto i
	}
	aV = 1
	ai = ac + aV
	aj = f + aV
ab:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if A == 0 {
		B = ak
		C = A
		goto i
	}
	aW = 1
	if A == ak&255 {
		ai = ai + aW
		aj = aj + aW
		goto ab
	}
	B = ak
	C = A
i:
	if C-B&255 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+2708))) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bL = m.G0
	aX = 16
	al = bL - aX
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b
	Fn485(m, l2, 16986009, 0, l1, b)
	a = m.M
	m.G0 = al + aX
	Fn2365(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+2696))) = 1
	bM = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if bM != 0 {
		goto ad
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2+2724)))
	if bN == 0 {
		goto q
	}
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY == 0 {
		goto q
	}
	Fn2365(m, aY)
	a = m.M
q:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = a7
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = a7
	h = aZ
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l2+2700))) = f
	goto f
ac:
	Fn2365(m, f)
	a = m.M
	goto f
w:
	a4 = 1
	a5 = a3 + -1
	if a5 != 0 {
		an = an + a4
		a3 = a5
		goto u
	}
	h = a4
	goto c
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		dK = Fn1132(m, dJ)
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
	a7 = Fn2362(m, int32(int64(a6)+int64(int32(1)<<(uint(u)%32)))+20)
	a = m.M
	if a7 != 0 {
		al = u
		am = a6
		d = a7
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = Fn1132(m, dM)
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
	Fn2144(m, V)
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
	Fn2144(m, W)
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	if 79 < uint32(ce) {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))) = ce + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))) = c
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
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7]))) = dP + -1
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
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
	if c == 20193444 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	dG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	if 79 < uint32(dG) {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7]))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))) = c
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
	Fn2144(m, Y)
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
	Fn2144(m, Z)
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
	Fn2365(m, c)
	a = m.M
	goto e
Q:
	Fn2365(m, l)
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
	Fn2365(m, c)
	a = m.M
	goto b
}
func Fn2705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, d, Y, bL, bM, bN, bO, bP, Z, r, bQ, aa, bR, ab, bS, A int32
	var bT, ac, B, ad, bU, ae, bV, C, af, bW, n, ag, ah, ai, D, aj int32
	var c, k, bX, bY, bZ, ak, E, al, am, b0, an, ao, F, G, H, I int32
	var b1, i, J, b2, b3, b4, ap, aq, l, b5, ar, as, b6, at, b7, au int32
	var av, b8, aw, ax, ay, b9, o, az, aA, aB, s, t, K, u, aC, aD int32
	var ca, aE, cb, cc, cd, ce, L, aF, aG, aH, aI, cf, aJ, cg, aK, aL int32
	var p, aM, aN, aO, ch, q, aP, ci, cj, ck, N, aQ, aR, aS, aT, aU int32
	var b, aV, v, cl, cm, O, cn, P, co, aW, cp, aX, aY, aZ, a0, cq int32
	var cr, cs, ct, cu, cv, cw, w, x, cx, cy, a1, h, a2, a3, a4, a5 int32
	var a6, Q, a7, cz, a8, cA, e, a9, ba, R, bb, bc, bd, S, T, be int32
	var cB, g, bf, cC, bg, bh, y, bi, bj, U, cD, cE, cF, bk, bl, cG int32
	var V, bm, bn, W, bo, bp, cH, cI, cJ, cK, bq, br, bs, bt, bu, bv int32
	var bw, cL, bx, by, bz, bA, bB, bC, bD, X, bE, bF, z, bG, bH, j int32
	var bI, bJ, f int32
	_, _, _, _, _ = bP, b8, ce, cu, cK
	bK = m.G0
	d = bK - 48
	m.G0 = d
	if l1 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	if bL == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	bP = Fn4103(m, bO, 16808505, d+32)
	a = m.M
	f = bN
a:
	m.G0 = d + 48
	return f
m:
	Z = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(r+144)))
	if bQ == 0 {
		n = Z
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if aa&4 == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ab = l0 + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	if bS == 0 {
		goto F
	}
	A = 1
	bT = *(*int32)(unsafe.Add(a, uint32(r+444)))
	ac = *(*int32)(unsafe.Add(a, uint32(bT+16)))
	if ac < A {
		n = A
		goto c
	}
	B = ab + 4
	ad = ac
G:
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if bU != 0 {
		goto H
	}
	ae = ad + -1
	if ae == 0 {
		n = A
		goto c
	}
	B = B + 4
	ad = ae
	goto G
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if bX&2 == 0 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = *(*int32)(unsafe.Add(a, uint32(k+180)))
	ak = bZ + -1
	E = bY + ak*28
	al = E + 91548
	if 10 < uint32(ak) {
		goto J
	}
	am = E + 97240
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	if b0 == k {
		goto L
	}
	an = am
M:
	ao = an + 16
N:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = 20281488
	I = d + 36
	b1 = m.G0
	i = b1 - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if J == 20193232 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if b2&536870912 != 0 {
		goto h
	}
	b3 = Fn2627(m, J, 20193232)
	a = m.M
	if b3 != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
n:
	m.G0 = i + 16
	if K < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if u == 0 {
		goto O
	}
	aC = 20198636
	if u == aC {
		b = aC
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if ca&2 != 0 {
		b = u
		goto d
	}
	aE = 12
	cb = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	cc = *(*int32)(unsafe.Add(a, uint32(k+aE)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = Fn4103(m, cd, 16850421, d+16)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG == 0 {
		aS = L
		goto o
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		f = F
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = F
	goto a
P:
	D = 0
	aj = Fn1899(m, l0, D)
	a = m.M
	if aj == D {
		f = D
		goto a
	}
	c = aj
	goto g
p:
	if ag == 0 {
		goto P
	}
	ah = 20198636
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ai {
		c = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ai + 1
	c = ah
	goto g
c:
	ag = n
	goto p
i:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if af == 0 {
		n = Z
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af+8)))
	n = base.B2i32(bW == 0)
	goto c
E:
	if aa&16 == 0 {
		goto Q
	}
	C = l0 + -12
	goto i
F:
	C = l0 + -12
	goto i
H:
	ag = 0
	goto p
Q:
	bV = Fn2176(m, l0)
	a = m.M
	C = bV
	goto i
I:
	ao = k + 132
	goto N
J:
	am = al
	goto K
L:
	an = al
	goto M
d:
	if l1 == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(v+144)))
	if cl == 0 {
		O = aV
		goto R
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v+84)))
	O = int32(uint32(cm^-1)>>2)&4 + aV
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v+104)))
	if 0 < cn {
		goto S
	}
	P = O
T:
	if b == 20198636 {
		aW = P
		goto U
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = co<<2 + P
U:
	cp = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if cp <= aW {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	cu = Fn4103(m, ct, 16801473, d)
	a = m.M
	f = cs
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b4 != 20225472 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	if ap != -1 {
		ay = ap
		goto t
	}
V:
	aq = Fn2165(m, H)
	a = m.M
	if aq != -1 {
		ay = aq
		goto t
	}
	l = Fn4125(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	if b5 == ar {
		goto W
	}
	Fn4105(m, l)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
	goto n
t:
	b9 = Fn1781(m, G, H, ay, i+12)
	a = m.M
	if b9 != -3 {
		goto X
	}
	s = 0
	t = -1
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	K = t
	goto n
W:
	as = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if as != 20193232 {
		goto Y
	}
	au = 17036955
	av = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	b8 = Fn4103(m, av, au, i)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
	goto j
Y:
	b6 = Fn2627(m, as, 20193232)
	a = m.M
	if b6 != 0 {
		goto aa
	}
	at = 17036996
ab:
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	au = at
	av = b7
	goto Z
aa:
	at = 17036955
	goto ab
X:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		az = 0
		s = az
		t = az
		goto k
	}
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		s = o
		t = aA
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	s = o
	t = aA
	goto k
o:
	Fn2144(m, aS)
	a = m.M
	goto b
O:
	aH = Fn4353(m, 20287356)
	a = m.M
	if aH != 0 {
		p = aH
		goto ac
	}
	aI = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if aJ == aI {
		aK = aI
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cg
ad:
	if aK != 0 {
		goto b
	}
	aL = Fn4396(m, 20287356)
	a = m.M
	if aL == 0 {
		goto b
	}
	p = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	aM = Fn873(m, 20283460, d+40, -2147483646, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		q = aM
		goto ae
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto af
	}
	Fn2144(m, p)
	a = m.M
af:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	q = ch
ae:
	if q == 0 {
		goto b
	}
	aP = 20198636
	if q == aP {
		b = aP
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&2 != 0 {
		b = q
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ck, 16919098)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if aR != 0 {
		goto b
	}
	aS = N
	goto o
q:
	if b != 20198636 {
		goto ag
	}
	j = c
e:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		f = j
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		f = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = j
	goto a
S:
	P = O + 4
	goto T
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(1 <= cv) {
		j = c
		goto e
	}
	cw = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	if x == cw {
		goto ah
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = cy + -1
	Fn2197(m, x)
	a = m.M
	h = x
ai:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Q = h + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q
	a7 = h + -4
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | cz&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = a2
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a2
	a8 = a3 + 3824
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cA + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	e = h
aj:
	if e != 0 {
		goto ak
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto u
	}
	Fn2144(m, b)
	a = m.M
u:
	R = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		f = R
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		f = R
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = R
	goto a
ak:
	bd = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(bd)))
	if S < 1 {
		goto v
	}
	T = 0
	be = S
al:
	cB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = *(*int32)(unsafe.Add(a, uint32(cB+T)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
am:
	cC = Fn2158(m, l0, g, d+40)
	a = m.M
	if -1 < cC {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto w
	}
	Fn2144(m, b)
	a = m.M
w:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	f = 0
	goto a
ah:
	a1 = Fn4220(m, 20190240)
	a = m.M
	if a1 != 0 {
		h = a1
		goto ai
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto aj
v:
	cL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 1 <= cL {
		goto ao
	}
	z = c
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		j = z
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		j = z
		goto e
	}
	Fn2144(m, e)
	a = m.M
	j = z
	goto e
aq:
	bw = be + -1
	if bw != 0 {
		T = T + 4
		be = bw
		goto al
	}
	goto v
an:
	y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if y != 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if S == cH {
		goto aq
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[17]))
	cK = Fn4103(m, cJ, 16881701, cI)
	a = m.M
	goto f
ar:
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if cD&32 != 0 {
		goto as
	}
	if U == 20193232 {
		goto at
	}
	cE = Fn2627(m, U, 20193232)
	a = m.M
	if cE == 0 {
		goto au
	}
at:
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cF, 16792923)
	a = m.M
	V = -1
z:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto A
	}
	Fn2144(m, g)
	a = m.M
A:
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	if bp != 0 {
		goto B
	}
	Fn2144(m, W)
	a = m.M
B:
	if V != 0 {
		goto f
	}
	goto l
as:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
av:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bl + 1
aw:
	cG = Fn1792(m, e, g, y)
	a = m.M
	V = cG
	goto z
au:
	Fn4147(m, 16960634, 2799)
	a = m.M
	V = -1
	goto z
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
ax:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by + 1
ay:
	bz = Fn2574(m, c, e)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto C
	}
	Fn2144(m, c)
	a = m.M
C:
	if bz != 0 {
		z = bz
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		goto D
	}
	Fn2144(m, b)
	a = m.M
D:
	X = 0
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		f = X
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		f = X
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = X
	goto a
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, K)
	a = m.M
h:
	z = Fn3064(m, 16809403, y)
	a = m.M
	if z == 0 {
		goto i
	}
	Fn4107(m, l0, cZ, z)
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
	Fn2144(m, z)
	a = m.M
i:
	m.G0 = aa + 16
	h = y
a:
	m.G0 = c + 80
	return h
T:
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = Fn586(m, c1, l1, l2)
	a = m.M
	if c2 < 1 {
		h = Z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	f = A + l3
	if f == 0 {
		h = 20309452
		goto a
	}
	if l3 < 1 {
		goto A
	}
	if f < 2 {
		goto A
	}
	n = 0
	j = Fn2624(m, 20213584, n)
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
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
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
	C = 20309452
j:
	if C == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	d = C
	b = l
X:
	dl = Fn2158(m, l2, 20279808, c+72)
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
	if a9 == 20216096 {
		bj = ah
		goto B
	}
	ba = 12
	dm = *(*int32)(unsafe.Add(a, uint32(a9+ba)))
	dn = *(*int32)(unsafe.Add(a, uint32(l2+ba)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dm
	bb = 0
	do = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, Q)
	a = m.M
k:
	E = Fn3064(m, 17027620, bc)
	a = m.M
	if E == 0 {
		goto l
	}
	Fn4107(m, l0, do, E)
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
	Fn2144(m, E)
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
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	if cN == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, _consts[19]))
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
	cQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if cQ == 0 {
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, _consts[19]))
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
	cV = *(*int32)(unsafe.Add(a, _consts[18]))
	if cV == cU {
		goto ab
	}
	eA = *(*int32)(unsafe.Add(a, _consts[19]))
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
	eq = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, X)
	a = m.M
o:
	J = Fn3064(m, 17030010, c)
	a = m.M
	if J == 0 {
		goto p
	}
	Fn4107(m, l0, eq, J)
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
	Fn2144(m, J)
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
	en = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, W)
	a = m.M
q:
	I = Fn3064(m, 17027571, cx)
	a = m.M
	if I == 0 {
		goto r
	}
	Fn4107(m, l0, en, I)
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
	Fn2144(m, I)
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
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	if cu == 0 {
		aC = H
		Y = w
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ej = Fn2158(m, l1, ei, c+76)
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
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	if bU == 0 {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, _consts[19]))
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
	if ar == 20213584 {
		goto f
	}
	if ar == 20214160 {
		goto f
	}
	dW = Fn2627(m, ar, 20213584)
	a = m.M
	if dW != 0 {
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dY = Fn2627(m, dX, 20214160)
	a = m.M
	if dY != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	v = -1
c:
	m.G0 = t + 16
	if v != 0 {
		goto ag
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b3 == 20213584 {
		goto ah
	}
	d3 = Fn2627(m, b3, 20213584)
	a = m.M
	if d3 == 0 {
		goto ai
	}
ah:
	d4 = Fn2470(m, b, k)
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
	ef = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, U)
	a = m.M
t:
	G = Fn3064(m, 16982845, ce)
	a = m.M
	if G == 0 {
		goto u
	}
	Fn4107(m, l0, ef, G)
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
	Fn2144(m, G)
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
	if bP != 20225472 {
		cv = bP
		goto E
	}
	dQ = Fn2158(m, l1, bO, c+76)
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
		cE = 17063712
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
	o = 20309452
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
	aZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if aZ == 0 {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, _consts[19]))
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
		Fn4147(m, 16960884, 40)
		a = m.M
		C = 0
		goto j
	}
	if 20 < uint32(f) {
		goto at
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	L = c6 + f<<3
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	if N == c5 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21]))) = c8 + -1
	Fn2197(m, N)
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
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aP = Fn4137(m)
	a = m.M
	if aP != 0 {
		B = aP
		goto av
	}
	goto K
J:
	aO = Fn4222(m, 20216096, f)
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
		Fn4147(m, 16960884, 40)
		a = m.M
		o = 0
		goto v
	}
	if 20 < uint32(f) {
		goto ay
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	O = dg + f<<3
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	if P == df {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21]))) = di + -1
	Fn2197(m, P)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	a1 = Fn4137(m)
	a = m.M
	if a1 != 0 {
		D = a1
		goto aA
	}
	goto M
L:
	a0 = Fn4222(m, 20216096, f)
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
	bk = 16859381
aF:
	cD = aj
	cE = bk
	goto D
Y:
	bi = 20309452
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
	if bm != 20225472 {
		cv = bm
		goto E
	}
	ds = m.G0
	p = ds - 16
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ak == 20213584 {
		goto g
	}
	if ak == 20214160 {
		goto g
	}
	dt = Fn2627(m, ak, 20213584)
	a = m.M
	if dt != 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dv = Fn2627(m, du, 20214160)
	a = m.M
	if dv != 0 {
		goto g
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	r = -1
d:
	m.G0 = p + 16
	if r != 0 {
		goto aH
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bt == 20213584 {
		goto aI
	}
	dA = Fn2627(m, bt, 20213584)
	a = m.M
	if dA == 0 {
		goto aJ
	}
aI:
	dB = Fn2470(m, b, i)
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
	dM = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, S)
	a = m.M
w:
	F = Fn3064(m, 16982845, bD)
	a = m.M
	if F == 0 {
		goto x
	}
	Fn4107(m, l0, dM, F)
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
	Fn2144(m, F)
	a = m.M
x:
	m.G0 = ao + 16
	g = d
	e = b
	goto b
aE:
	bk = 17063712
	goto aF
aK:
	dO = Fn2158(m, l1, i, c+76)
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
	if dw != 20225472 {
		goto aM
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bn != -1 {
		bs = bn
		goto O
	}
aM:
	bo = Fn2165(m, i)
	a = m.M
	if bo != -1 {
		bs = bo
		goto O
	}
	q = Fn4125(m)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	if dx == bp {
		goto aN
	}
	Fn4105(m, q)
	a = m.M
	r = -1
	goto d
O:
	dz = Fn2442(m, b, i, bs, p+12)
	a = m.M
	r = dz
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	dy = Fn4103(m, bp, 17037031, p)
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
	Fn2144(m, q)
	a = m.M
	r = al
	goto d
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bu == 20214160 {
		goto aO
	}
	dC = Fn2627(m, bu, 20214160)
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
	if dE != 20214160 {
		goto y
	}
	dF = Fn4225(m, b)
	a = m.M
	if dF != 0 {
		goto y
	}
	dG = Fn4225(m, i)
	a = m.M
	if dG == 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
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
	dJ = Fn2470(m, b, i)
	a = m.M
	an = dJ
	goto N
P:
	Fn4147(m, 16960608, 3121)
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
	eh = Fn2158(m, l1, k, c+76)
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
	if dZ != 20225472 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bX != -1 {
		b2 = bX
		goto Q
	}
aQ:
	bY = Fn2165(m, k)
	a = m.M
	if bY != -1 {
		b2 = bY
		goto Q
	}
	u = Fn4125(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	if d0 == bZ {
		goto aR
	}
	Fn4105(m, u)
	a = m.M
	v = -1
	goto c
Q:
	d2 = Fn2442(m, b, k, b2, t+12)
	a = m.M
	v = d2
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	d1 = Fn4103(m, bZ, 17037031, t)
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
	Fn2144(m, u)
	a = m.M
	v = as
	goto c
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b4 == 20214160 {
		goto aS
	}
	d5 = Fn2627(m, b4, 20214160)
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
	if d7 != 20214160 {
		goto z
	}
	d8 = Fn4225(m, b)
	a = m.M
	if d8 != 0 {
		goto z
	}
	d9 = Fn4225(m, k)
	a = m.M
	if d9 == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ec = Fn2470(m, b, k)
	a = m.M
	au = ec
	goto I
R:
	Fn4147(m, 16960608, 3121)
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
func Fn3811(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16801820
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = Fn4103(m, ce, 16797031, l)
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
	i = 20275416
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
	Fn2144(m, Y)
	a = m.M
	y = X
c:
	m.G0 = b + 32
	return y
l:
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+84)))
	if ch&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16902900
		ci = *(*int32)(unsafe.Add(a, _consts[9]))
		cj = Fn4103(m, ci, 16859100, l+16)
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
	Fn2144(m, h)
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
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(j)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, _consts[22]))
	w = 15
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(j)>>24)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, _consts[22]))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(j)>>20)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(j)>>16)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(j)>>12)&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	b3 = 8
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(j)>>(uint(b3)%32))&w))))
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(cY)
	F = j
	x = d + b3
i:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	b4 = 4
	b5 = 15
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(F)>>(uint(b4)%32))&b5))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c8)
	b6 = 1
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn2144(m, ad)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	cb = 17030149
	ae = 0
	dd = m.G0
	g = dd - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	G = Fn4648(m, cb, ae)
	a = m.M
	if G < ae {
		H = ae
		goto e
	}
	if G != 0 {
		goto a2
	}
	H = 20198636
e:
	m.G0 = g + 16
	y = H
	goto c
H:
	bO = 1
	if !(-1 < e) {
		cw = 0
		cx = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, cx, 16786371)
		a = m.M
		i = cw
		goto d
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bO))%32)))) {
		cy = Fn4137(m)
		a = m.M
		i = cy
		goto d
	}
	k = Fn2372(m, 20+bO*(e+1))
	a = m.M
	if k == 0 {
		cz = Fn4137(m)
		a = m.M
		i = cz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20225472
	bP = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = bP + 1
a3:
	Fn2197(m, k)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[22]))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(t)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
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
		df = Fn4649(m, g+8, g+4)
		a = m.M
		H = df
		goto e
	}
	dg = Fn4650(m, g+8, g+4, 0, G)
	a = m.M
	H = dg
	goto e
}
func Fn4485(m *base.Module, l0 int32) {
	a := m.M
	var dQ, b, aJ, dR, aK, dS, aL, C, dT, c, aM, dU, aN, D, dV, aO int32
	var dW, i, d, o, aP, aQ, dX, aR, E, dY, aS, dZ, aT, F, d0, aU int32
	var d1, j, e, p, aV, aW, d2, aX, G, d3, aY, d4, aZ, H, d5, a0 int32
	var d6, k, f, q, a1, a2, d7, a3, I, d8, d9, a4, ea, a5, J, eb int32
	var ec, a6, ed, a7, K, ee, ef, a8, eg, a9, L, eh, ei, ba, ej, bb int32
	var N, ek, el, bc, em, bd, O, en, eo, be, ep, bf, P, eq, bg, er int32
	var bh, Q, es, bi, et, l, g, r, bj, bk, eu, bl, R, ev, bm, ew int32
	var bn, S, ex, bo, ey, n, h, s, bp, bq, ez, br, T, eA, bs, eB int32
	var bt, U, eC, bu, eD, eE, bv, bw, eF, bx, by, eG, bz, t, bA, bB int32
	var bC, bD, eH, bE, V, eI, W, bF, bG, bH, eJ, bI, X, eK, bJ, eL int32
	var bK, Y, eM, bL, eN, bM, Z, eO, bN, eP, eQ, bO, bP, eR, bQ, bR int32
	var eS, bS, u, bT, bU, bV, bW, eT, bX, aa, eU, ab, bY, bZ, b0, eV int32
	var b1, ac, eW, b2, eX, b3, ad, eY, b4, eZ, b5, ae, e0, b6, e1, e2 int32
	var b7, b8, e3, b9, ca, e4, cb, v, cc, cd, ce, cf, e5, cg, af, e6 int32
	var ag, ch, ci, cj, e7, ck, ah, e8, cl, e9, cm, ai, fa, cn, fb, co int32
	var aj, fc, cp, fd, fe, cq, cr, ff, cs, ct, fg, cu, w, cv, cw, cx int32
	var cy, fh, cz, ak, fi, al, cA, cB, cC, fj, cD, am, fk, cE, fl, cF int32
	var an, fm, cG, fn, cH, ao, fo, cI, fp, fq, cJ, cK, fr, cL, cM, fs int32
	var cN, x, cO, cP, cQ, cR, ft, cS, ap, fu, aq, cT, cU, cV, fv, cW int32
	var ar, fw, cX, fx, cY, as, fy, cZ, fz, c0, at, fA, c1, fB, fC, c2 int32
	var c3, fD, c4, c5, fE, c6, y, c7, c8, c9, da, fF, db, au, fG, av int32
	var dc, dd, de, fH, df, aw, fI, dg, fJ, dh, ax, fK, di, fL, dj, ay int32
	var fM, dk, fN, fO, dl, dm, fP, dn, do, fQ, dp, z, dq, dr, ds, az int32
	var dt, fR, aA, fS, aB, du, dv, dw, fT, dx, aC, fU, dy, fV, dz, aD int32
	var fW, dA, fX, fY, dB, fZ, aE, f0, f1, dC, f2, dD, aF, f3, f4, dE int32
	var aG, dF, f5, f6, f7, f8, dG, aH, f9, dH, dI, ga, dJ, aI, gb, dK int32
	var A, dL, dM, dN, B, dO, dP int32
	_ = fZ
	dQ = m.G0
	b = dQ - 336
	m.G0 = b
	aJ = l0 + 88
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = 0
	dS = m.G0
	aL = 16
	C = dS - aL
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	dT = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, dT, 17056491, aK)
	a = m.M
	m.G0 = C + aL
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = 0
	dU = m.G0
	aN = 16
	D = dU - aN
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aM
	dV = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, dV, 17052626, aM)
	a = m.M
	m.G0 = D + aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	dW = m.G0
	i = dW - 64
	m.G0 = i
	if aO != 0 {
		goto v
	}
	aP = 17024695
w:
	Fn5015(m, aP, 0)
	a = m.M
	m.G0 = i + 64
	aQ = 0
	dX = m.G0
	aR = 16
	E = dX - aR
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aQ
	dY = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, dY, 17063705, aQ)
	a = m.M
	m.G0 = E + aR
	aS = 0
	dZ = m.G0
	aT = 16
	F = dZ - aT
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aS
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, d0, 17052610, aS)
	a = m.M
	m.G0 = F + aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	d1 = m.G0
	j = d1 - 64
	m.G0 = j
	if aU != 0 {
		goto x
	}
	aV = 17024695
y:
	Fn5015(m, aV, 0)
	a = m.M
	m.G0 = j + 64
	aW = 0
	d2 = m.G0
	aX = 16
	G = d2 - aX
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aW
	d3 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, d3, 17063705, aW)
	a = m.M
	m.G0 = G + aX
	aY = 0
	d4 = m.G0
	aZ = 16
	H = d4 - aZ
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	d5 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, d5, 17052575, aY)
	a = m.M
	m.G0 = H + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	d6 = m.G0
	k = d6 - 64
	m.G0 = k
	if a0 != 0 {
		goto z
	}
	a1 = 17024695
A:
	Fn5015(m, a1, 0)
	a = m.M
	m.G0 = k + 64
	a2 = 0
	d7 = m.G0
	a3 = 16
	I = d7 - a3
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a2
	d8 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, d8, 17063705, a2)
	a = m.M
	m.G0 = I + a3
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d9
	a4 = b + 320
	ea = m.G0
	a5 = 16
	J = ea - a5
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a4
	eb = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eb, 17055256, a4)
	a = m.M
	m.G0 = J + a5
	ec = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ec
	a6 = b + 304
	ed = m.G0
	a7 = 16
	K = ed - a7
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a6
	ee = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, ee, 17055155, a6)
	a = m.M
	m.G0 = K + a7
	ef = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ef
	a8 = b + 288
	eg = m.G0
	a9 = 16
	L = eg - a9
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a8
	eh = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eh, 17055213, a8)
	a = m.M
	m.G0 = L + a9
	ei = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ei
	ba = b + 272
	ej = m.G0
	bb = 16
	N = ej - bb
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ba
	ek = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, ek, 17055175, ba)
	a = m.M
	m.G0 = N + bb
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	bc = b + 256
	em = m.G0
	bd = 16
	O = em - bd
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bc
	en = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, en, 17055193, bc)
	a = m.M
	m.G0 = O + bd
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	be = b + 240
	ep = m.G0
	bf = 16
	P = ep - bf
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = be
	eq = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eq, 17055231, be)
	a = m.M
	m.G0 = P + bf
	bg = 0
	er = m.G0
	bh = 16
	Q = er - bh
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	es = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, es, 17052559, bg)
	a = m.M
	m.G0 = Q + bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	et = m.G0
	l = et - 64
	m.G0 = l
	if bi != 0 {
		goto B
	}
	bj = 17024695
C:
	Fn5015(m, bj, 0)
	a = m.M
	m.G0 = l + 64
	bk = 0
	eu = m.G0
	bl = 16
	R = eu - bl
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bk
	ev = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, ev, 17063705, bk)
	a = m.M
	m.G0 = R + bl
	bm = 0
	ew = m.G0
	bn = 16
	S = ew - bn
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bm
	ex = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, ex, 17052593, bm)
	a = m.M
	m.G0 = S + bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	ey = m.G0
	n = ey - 64
	m.G0 = n
	if bo != 0 {
		goto D
	}
	bp = 17024695
E:
	Fn5015(m, bp, 0)
	a = m.M
	m.G0 = n + 64
	bq = 0
	ez = m.G0
	br = 16
	T = ez - br
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bq
	eA = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eA, 17063705, bq)
	a = m.M
	m.G0 = T + br
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16926700
	bs = b + 224
	eB = m.G0
	bt = 16
	U = eB - bt
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bs
	eC = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eC, 17052547, bs)
	a = m.M
	m.G0 = U + bt
	bu = b + 332
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(eE+3840)))
	if bv != 0 {
		goto F
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw
	bx = bw
G:
	if -1 < bx {
		goto f
	}
	by = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eG + 88
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if t == by {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = b + 208
	eH = m.G0
	bE = 16
	V = eH - bE
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bD
	eI = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eI, 16994435, bD)
	a = m.M
	m.G0 = V + bE
	W = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto n
	}
	Fn2144(m, W)
	a = m.M
n:
	bJ = 0
	eL = m.G0
	bK = 16
	Y = eL - bK
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bJ
	eM = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eM, 17063705, bJ)
	a = m.M
	m.G0 = Y + bK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16785069
	bL = b + 192
	eN = m.G0
	bM = 16
	Z = eN - bM
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bL
	eO = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eO, 17052547, bL)
	a = m.M
	m.G0 = Z + bM
	bN = b + 332
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(eQ+3840)))
	if bO != 0 {
		goto I
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	bQ = bP
J:
	if -1 < bQ {
		goto g
	}
	bR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = eS + 88
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	if u == bR {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bV == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = b + 176
	eT = m.G0
	bX = 16
	aa = eT - bX
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bW
	eU = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eU, 16994435, bW)
	a = m.M
	m.G0 = aa + bX
	ab = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto o
	}
	Fn2144(m, ab)
	a = m.M
o:
	b2 = 0
	eX = m.G0
	b3 = 16
	ad = eX - b3
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b2
	eY = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, eY, 17063705, b2)
	a = m.M
	m.G0 = ad + b3
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16785108
	b4 = b + 160
	eZ = m.G0
	b5 = 16
	ae = eZ - b5
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b4
	e0 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, e0, 17052547, b4)
	a = m.M
	m.G0 = ae + b5
	b6 = b + 332
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e2+3840)))
	if b7 != 0 {
		goto L
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	b9 = b8
M:
	if -1 < b9 {
		goto h
	}
	ca = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = e4 + 88
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	if v == ca {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ce == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = b + 144
	e5 = m.G0
	cg = 16
	af = e5 - cg
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cf
	e6 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, e6, 16994435, cf)
	a = m.M
	m.G0 = af + cg
	ag = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto p
	}
	Fn2144(m, ag)
	a = m.M
p:
	cl = 0
	e9 = m.G0
	cm = 16
	ai = e9 - cm
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cl
	fa = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fa, 17063705, cl)
	a = m.M
	m.G0 = ai + cm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16864676
	cn = b + 128
	fb = m.G0
	co = 16
	aj = fb - co
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cn
	fc = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fc, 17052547, cn)
	a = m.M
	m.G0 = aj + co
	cp = b + 332
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(fe+3840)))
	if cq != 0 {
		goto O
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr
	cs = cr
P:
	if -1 < cs {
		goto i
	}
	ct = 0
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = fg + 88
	w = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	if w == ct {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cx == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = b + 112
	fh = m.G0
	cz = 16
	ak = fh - cz
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cy
	fi = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fi, 16994435, cy)
	a = m.M
	m.G0 = ak + cz
	al = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto q
	}
	Fn2144(m, al)
	a = m.M
q:
	cE = 0
	fl = m.G0
	cF = 16
	an = fl - cF
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cE
	fm = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fm, 17063705, cE)
	a = m.M
	m.G0 = an + cF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16926706
	cG = b + 96
	fn = m.G0
	cH = 16
	ao = fn - cH
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cG
	fo = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fo, 17052547, cG)
	a = m.M
	m.G0 = ao + cH
	cI = b + 332
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(fq+3840)))
	if cJ != 0 {
		goto R
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK
	cL = cK
S:
	if -1 < cL {
		goto j
	}
	cM = 0
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = fs + 88
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	if x == cM {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto j
	}
	Fn2144(m, x)
	a = m.M
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cQ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = b + 80
	ft = m.G0
	cS = 16
	ap = ft - cS
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cR
	fu = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fu, 16994435, cR)
	a = m.M
	m.G0 = ap + cS
	aq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto r
	}
	Fn2144(m, aq)
	a = m.M
r:
	cX = 0
	fx = m.G0
	cY = 16
	as = fx - cY
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cX
	fy = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fy, 17063705, cX)
	a = m.M
	m.G0 = as + cY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16785159
	cZ = b + 64
	fz = m.G0
	c0 = 16
	at = fz - c0
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cZ
	fA = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fA, 17052547, cZ)
	a = m.M
	m.G0 = at + c0
	c1 = b + 332
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC+3840)))
	if c2 != 0 {
		goto U
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3
	c4 = c3
V:
	if -1 < c4 {
		goto k
	}
	c5 = 0
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = fE + 88
	y = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	if y == c5 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c9 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	da = b + 48
	fF = m.G0
	db = 16
	au = fF - db
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = da
	fG = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fG, 16994435, da)
	a = m.M
	m.G0 = au + db
	av = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto s
	}
	Fn2144(m, av)
	a = m.M
s:
	dg = 0
	fJ = m.G0
	dh = 16
	ax = fJ - dh
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dg
	fK = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fK, 17063705, dg)
	a = m.M
	m.G0 = ax + dh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16785113
	di = b + 32
	fL = m.G0
	dj = 16
	ay = fL - dj
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = di
	fM = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fM, 17052547, di)
	a = m.M
	m.G0 = ay + dj
	dk = b + 332
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(fO+3840)))
	if dl != 0 {
		goto X
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm
	dn = dm
Y:
	if -1 < dn {
		goto l
	}
	do = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = fQ + 88
	z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = do
	if z == do {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
l:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ds == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	az = 16
	dt = b + az
	fR = m.G0
	aA = fR - az
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dt
	fS = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fS, 16994435, dt)
	a = m.M
	m.G0 = aA + az
	aB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto t
	}
	Fn2144(m, aB)
	a = m.M
t:
	dy = 0
	fV = m.G0
	dz = 16
	aD = fV - dz
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dy
	fW = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, fW, 17063705, dy)
	a = m.M
	m.G0 = aD + dz
	dA = b + 328
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(fY+3840)))
	if dB != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aE == 0 {
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+87))))
	if f1&2 == 0 {
		A = aE
		goto ac
	}
	dC = 0
	f2 = m.G0
	dD = 16
	aF = f2 - dD
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dC
	f3 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, f3, 17056131, dC)
	a = m.M
	m.G0 = aF + dD
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dE = *(*int32)(unsafe.Add(a, uint32(f4+8)))
	if dE < 1 {
		goto ad
	}
	aG = 0
	dF = dE
ae:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+aG)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = m.G0
	dG = 16
	aH = f8 - dG
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b
	f9 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5038(m, 20299796, f9, 17057851, b)
	a = m.M
	m.G0 = aH + dG
	dH = dF + -1
	if dH != 0 {
		aG = aG + 4
		dF = dH
		goto ae
	}
ad:
	dI = 0
	ga = m.G0
	dJ = 16
	aI = ga - dJ
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dI
	gb = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, gb, 17056126, dI)
	a = m.M
	m.G0 = aI + dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dK == 0 {
		goto m
	}
	A = dK
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto m
	}
	Fn2144(m, A)
	a = m.M
m:
	dN = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dR
	if B == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	if dP != 0 {
		goto u
	}
	Fn2144(m, B)
	a = m.M
u:
	m.G0 = b + 336
	return
v:
	Fn5015(m, 17051445, 0)
	a = m.M
	d = aO
a:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 39 {
		goto af
	}
	if o == 0 {
		goto ag
	}
	if 94 < uint32(o+-32) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	Fn5015(m, 16961546, i)
	a = m.M
	d = d + 4
	goto a
af:
	Fn5015(m, 17049338, 0)
	a = m.M
	d = d + 4
	goto a
ag:
	aP = 17051445
	goto w
ah:
	if !(255 < uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
		Fn5015(m, 16785517, i+16)
		a = m.M
		d = d + 4
		goto a
	}
	if !(uint32(o) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = o
		Fn5015(m, 16785503, i+32)
		a = m.M
		d = d + 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = o
	Fn5015(m, 16785510, i+48)
	a = m.M
	d = d + 4
	goto a
x:
	Fn5015(m, 17051445, 0)
	a = m.M
	e = aU
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 39 {
		goto ai
	}
	if p == 0 {
		goto aj
	}
	if 94 < uint32(p+-32) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	Fn5015(m, 16961546, j)
	a = m.M
	e = e + 4
	goto b
ai:
	Fn5015(m, 17049338, 0)
	a = m.M
	e = e + 4
	goto b
aj:
	aV = 17051445
	goto y
ak:
	if !(255 < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
		Fn5015(m, 16785517, j+16)
		a = m.M
		e = e + 4
		goto b
	}
	if !(uint32(p) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = p
		Fn5015(m, 16785503, j+32)
		a = m.M
		e = e + 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = p
	Fn5015(m, 16785510, j+48)
	a = m.M
	e = e + 4
	goto b
z:
	Fn5015(m, 17051445, 0)
	a = m.M
	f = a0
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 39 {
		goto al
	}
	if q == 0 {
		goto am
	}
	if 94 < uint32(q+-32) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	Fn5015(m, 16961546, k)
	a = m.M
	f = f + 4
	goto c
al:
	Fn5015(m, 17049338, 0)
	a = m.M
	f = f + 4
	goto c
am:
	a1 = 17051445
	goto A
an:
	if !(255 < uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
		Fn5015(m, 16785517, k+16)
		a = m.M
		f = f + 4
		goto c
	}
	if !(uint32(q) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(k)+32)) = q
		Fn5015(m, 16785503, k+32)
		a = m.M
		f = f + 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = q
	Fn5015(m, 16785510, k+48)
	a = m.M
	f = f + 4
	goto c
B:
	Fn5015(m, 17051445, 0)
	a = m.M
	g = bi
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 39 {
		goto ao
	}
	if r == 0 {
		goto ap
	}
	if 94 < uint32(r+-32) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	Fn5015(m, 16961546, l)
	a = m.M
	g = g + 4
	goto d
ao:
	Fn5015(m, 17049338, 0)
	a = m.M
	g = g + 4
	goto d
ap:
	bj = 17051445
	goto C
aq:
	if !(255 < uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
		Fn5015(m, 16785517, l+16)
		a = m.M
		g = g + 4
		goto d
	}
	if !(uint32(r) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(l)+32)) = r
		Fn5015(m, 16785503, l+32)
		a = m.M
		g = g + 4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = r
	Fn5015(m, 16785510, l+48)
	a = m.M
	g = g + 4
	goto d
D:
	Fn5015(m, 17051445, 0)
	a = m.M
	h = bo
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 39 {
		goto ar
	}
	if s == 0 {
		goto as
	}
	if 94 < uint32(s+-32) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	Fn5015(m, 16961546, n)
	a = m.M
	h = h + 4
	goto e
ar:
	Fn5015(m, 17049338, 0)
	a = m.M
	h = h + 4
	goto e
as:
	bp = 17051445
	goto E
at:
	if !(255 < uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
		Fn5015(m, 16785517, n+16)
		a = m.M
		h = h + 4
		goto e
	}
	if !(uint32(s) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(n)+32)) = s
		Fn5015(m, 16785503, n+32)
		a = m.M
		h = h + 4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = s
	Fn5015(m, 16785510, n+48)
	a = m.M
	h = h + 4
	goto e
F:
	eF = Fn1869(m, bv, 16926700, bu)
	a = m.M
	bx = eF
	goto G
H:
	bH = 0
	eJ = m.G0
	bI = 16
	X = eJ - bI
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bH
	eK = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eK, 17024695, bH)
	a = m.M
	m.G0 = X + bI
	goto n
I:
	eR = Fn1869(m, bO, 16785069, bN)
	a = m.M
	bQ = eR
	goto J
K:
	b0 = 0
	eV = m.G0
	b1 = 16
	ac = eV - b1
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b0
	eW = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, eW, 17024695, b0)
	a = m.M
	m.G0 = ac + b1
	goto o
L:
	e3 = Fn1869(m, b7, 16785108, b6)
	a = m.M
	b9 = e3
	goto M
N:
	cj = 0
	e7 = m.G0
	ck = 16
	ah = e7 - ck
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cj
	e8 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, e8, 17024695, cj)
	a = m.M
	m.G0 = ah + ck
	goto p
O:
	ff = Fn1869(m, cq, 16864676, cp)
	a = m.M
	cs = ff
	goto P
Q:
	cC = 0
	fj = m.G0
	cD = 16
	am = fj - cD
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cC
	fk = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, fk, 17024695, cC)
	a = m.M
	m.G0 = am + cD
	goto q
R:
	fr = Fn1869(m, cJ, 16926706, cI)
	a = m.M
	cL = fr
	goto S
T:
	cV = 0
	fv = m.G0
	cW = 16
	ar = fv - cW
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cV
	fw = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, fw, 17024695, cV)
	a = m.M
	m.G0 = ar + cW
	goto r
U:
	fD = Fn1869(m, c2, 16785159, c1)
	a = m.M
	c4 = fD
	goto V
W:
	de = 0
	fH = m.G0
	df = 16
	aw = fH - df
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = de
	fI = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, fI, 17024695, de)
	a = m.M
	m.G0 = aw + df
	goto s
X:
	fP = Fn1869(m, dl, 16785113, dk)
	a = m.M
	dn = fP
	goto Y
Z:
	dw = 0
	fT = m.G0
	dx = 16
	aC = fT - dx
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dw
	fU = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn5016(m, 20299796, fU, 17024695, dw)
	a = m.M
	m.G0 = aC + dx
	goto t
aa:
	fZ = Fn1869(m, dB, 16899350, dA)
	a = m.M
	goto ab
}
func Fn5320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = Fn4244(m, l1, l2, v, l3, 20432156, 1, 2, v, v, b+84)
	a = m.M
	if av == v {
		B = v
		goto d
	}
	S = av
E:
	T = 0
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = Fn516(m, bA, b+40, T)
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
	h = Fn507(m, bC)
	a = m.M
	if h == 0 {
		goto F
	}
	if h != 0 {
		goto G
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, h)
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
		bM = Fn4595(m, f, -1, 1)
		a = m.M
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+89))))
	if bN == 0 {
		goto L
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, bP, 16954165)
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
	Fn4674(m, f, 1904, f)
	a = m.M
Q:
	B = d
d:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cM == 0 {
		goto R
	}
	Fn515(m, b+40)
	a = m.M
R:
	m.G0 = b + 96
	return B
G:
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bF, 16951298)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, bJ, 16803312)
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
	Y = Fn2364(m, G, aM)
	a = m.M
	if Y != 0 {
		goto W
	}
	aN = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, bR, bQ, aN)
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
	aV = 16917258
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = Fn4103(m, b0, aV, I)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, b5, 16907759)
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
	Fn4116(m, cs, 16886371)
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
	Fn2144(m, N)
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
	aV = 16923433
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
	cw = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, cw, 16907759)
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
	Fn2144(m, P)
	a = m.M
	d = e
	goto a
ar:
	be = 32
	cm = *(*int32)(unsafe.Add(a, uint32(l0+be)))
	bf = 16962445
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
		L = 16892430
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
	cp = Fn4103(m, co, 16859088, j)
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
		K = 16892430
		goto f
	default:
	case 2:
		goto aA
	case 3:
		goto aB
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16887322
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	cj = Fn4103(m, ci, 16859088, b)
	a = m.M
	goto b
A:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = ce + ba
	al = b + 92
	cf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bb = Fn779(m, al, cf-cg+-16)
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
	Fn2144(m, am)
	a = m.M
j:
	if bb != 0 {
		goto b
	}
	goto w
aC:
	cc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0+88))) = uint16(cc)
	y = Fn8097(m, n)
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
	Fn4764(m, ai)
	a = m.M
	aj = Fn8095(m, n, 2)
	a = m.M
	if ai != 0 {
		goto aF
	}
	Fn4734(m, 16956018, 17037819)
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
		t = 20268832
		goto h
	}
	if !(uint32(c) < 2147483631) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, b7, 16928966)
		a = m.M
		t = b6
		goto h
	}
	o = Fn2372(m, c+17)
	a = m.M
	if o == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20154224
	a1 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < a1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = a1 + 1
aI:
	Fn2197(m, o)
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
	a2 = Fn4137(m)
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
	a6 = Fn779(m, ae, af)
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
	Fn2144(m, ag)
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
	Fn4781(m, ai)
	a = m.M
	goto aN
f:
	ck = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16887322
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	cl = Fn4103(m, ck, 16855065, b+16)
	a = m.M
	goto b
ay:
	an = 16899531
	goto az
aB:
	K = 16914299
	goto f
aA:
	K = 16962193
	goto f
e:
	cq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	cr = Fn4103(m, cq, 16855065, j+16)
	a = m.M
	goto aw
as:
	ao = 16899531
	goto at
av:
	L = 16914299
	goto e
au:
	L = 16962193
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
	Fn2144(m, e)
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
		r = cx*24 + 20268852
		goto c
	}
aR:
	if g == 0 {
		r = 20268832
		goto c
	}
	if !(uint32(g) < 2147483631) {
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, cz, 16928966)
		a = m.M
		r = cy
		goto c
	}
	q = Fn2372(m, g+17)
	a = m.M
	if q == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = bj + 1
aT:
	Fn2197(m, q)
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
	bk = Fn4137(m)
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
	Fn2365(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bp = cE
aV:
	ar = Fn2362(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo))) = ar
	if ar != 0 {
		goto aP
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, cH, cG, cF)
	a = m.M
	goto z
M:
	bv = 0
	goto N
s:
	Fn4734(m, 16895877, 16953874)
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
func Fn5761(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l1 != 20198636 {
		goto q
	}
p:
	cf = Fn4901(m, b, 2496, 1)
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
	if by != 20189268 {
		goto u
	}
	cB = Fn558(m, l1)
	a = m.M
	c = cB
e:
	if c != 0 {
		goto v
	}
	t = -1
	u = 0
b:
	Fn2365(m, u)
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
	Fn2144(m, z)
	a = m.M
d:
	ad = b + 2504
	cm = m.G0
	n = cm - 16
	m.G0 = n
	cn = Fn12324(m, 20130276, n)
	a = m.M
	if cn == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, _consts[40]))
	cp = Fn4141(m, co)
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
	cs = Fn12324(m, 20130272, o)
	a = m.M
	if cs == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, _consts[40]))
	cu = Fn4141(m, ct)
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
	cq = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, cq, 16803517)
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
	cv = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, cv, 16803517)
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
	bz = 20442228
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
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	cL = Fn4103(m, cK, 16923199, E)
	a = m.M
	az = cJ
m:
	m.G0 = E + 16
	cM = *(*int32)(unsafe.Add(a, uint32(az+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	cO = Fn862(m, cN, l1)
	a = m.M
	c = cO
	goto e
X:
	bF = -1
	i = Fn2165(m, l1)
	a = m.M
	if i == bF {
		t = bF
		u = 0
		goto b
	}
	if 1024 < uint32(i) {
		goto aa
	}
	q = i<<4 + 20252432
c:
	c = q
	goto e
aa:
	if 1073741823 < uint32(i) {
		goto ab
	}
	cP = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	if G == cP {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21]))) = cR + -1
	Fn2197(m, G)
	a = m.M
	H = G
ad:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = i
	bH = 8
	*(*int32)(unsafe.Add(a, uint32(H+bH))) = bH
	q = H
	goto c
ab:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto ae
	}
	cT = Fn4137(m)
	a = m.M
	q = 0
	goto c
ac:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		cS = Fn4137(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	bG = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < bG {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = bG + 1
af:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	H = p
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	bI = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < bI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = bI + 1
ag:
	Fn2197(m, j)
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
	k = Fn2362(m, bM)
	a = m.M
	if k != 0 {
		goto am
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = Fn1132(m, cW)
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
	Fn2144(m, c)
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
	cY = Fn1664(m, c, k, bM, aC, 0, aC)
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
func Fn5793(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ah != 20225472 {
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
	dC = *(*int32)(unsafe.Add(a, _consts[9]))
	dD = Fn4103(m, dC, 16973595, F)
	a = m.M
	E = -1
	goto k
w:
	if aR&134217728 == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cR = Fn3082(m, l1+16, cQ, 16918738)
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
	o = Fn3042(m, aT, aZ)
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
	cO = *(*int32)(unsafe.Add(a, _consts[9]))
	cP = Fn4103(m, cO, 16783295, G)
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
	a6 = 20442512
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
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	c0 = Fn4103(m, cZ, 16923199, I)
	a = m.M
	am = cY
p:
	m.G0 = I + 16
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if bc&64 != 0 {
		goto T
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn4116(m, c1, 16802770)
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
	Fn2144(m, g)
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
	Fn4116(m, c9, 16867040)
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
		r = 20443328
		goto r
	case 31:
		bo = aq
		goto aa
	}
	bo = c
aa:
	N = bo
	r = 17562832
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
	db = int32(*(*uint8)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[3]))))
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
	r = 20443792
	goto r
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn4116(m, dB, 16900602)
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
	de = Fn1132(m, dd)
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
	Fn4116(m, dc, 16869206)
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
	aA = Fn2362(m, bA<<4)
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
	df = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[3]))))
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
	dq = Fn1132(m, dp)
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
	Fn2365(m, b9)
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
	Fn2144(m, Z)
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
	Fn4116(m, do, 16802807)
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
	Fn4116(m, ds, 16802807)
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
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cg = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	dD = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, _consts[48]))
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
	a2 = Fn4244(m, l1, l2, D, l3, 20448056, a1, a1, D, D, b+128)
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
	Fn515(m, ak)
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
	Fn515(m, b+80)
	a = m.M
N:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dC == 0 {
		goto O
	}
	Fn515(m, b+32)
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
	an = Fn2163(m, a8)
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
	ap = Fn2163(m, bb)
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
	if bB == 20198044 {
		goto q
	}
	cK = Fn2627(m, bB, 20198044)
	a = m.M
	if cK != 0 {
		goto q
	}
	cL = Fn4136(m)
	a = m.M
	aE = 0
S:
	if aE == 0 {
		f = bA
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn4116(m, cN, 16962545)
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
	cl = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn4116(m, cl, 16810890)
	a = m.M
	E = ck
	goto f
T:
	a5 = 0
	co = Fn516(m, k, ak, a5)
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
	cr = *(*int32)(unsafe.Add(a, _consts[9]))
	cs = Fn4103(m, cr, 17045398, U)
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
	ct = Fn516(m, bf, b+32, bg)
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
	bi = Fn2163(m, cu)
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
	if bk == 20198044 {
		goto u
	}
	cx = Fn2627(m, bk, 20198044)
	a = m.M
	if cx != 0 {
		goto u
	}
	cy = Fn4136(m)
	a = m.M
	at = 0
ab:
	if at == 0 {
		f = bj
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn4116(m, cA, 17050498)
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
	e = Fn743(m, (bz+L)<<2, 0)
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
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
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
	dy = Fn744(m, e, cb-aX)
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
	Fn2144(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50])))
	if dz != 0 {
		goto aq
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51]))) = e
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
	if bF == 20198044 {
		goto B
	}
	cX = Fn2627(m, bF, 20198044)
	a = m.M
	if cX != 0 {
		goto B
	}
	cY = Fn4136(m)
	a = m.M
	aK = 0
av:
	if aK == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	c1 = Fn4103(m, c0, 16923680, b)
	a = m.M
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bE == 20198044 {
		goto C
	}
	cR = Fn2627(m, bE, 20198044)
	a = m.M
	if cR != 0 {
		goto C
	}
	cS = Fn4136(m)
	a = m.M
	aJ = 0
aw:
	if aJ == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn4116(m, cU, 16785978)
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
	if bY == 20198044 {
		goto E
	}
	da = Fn2627(m, bY, 20198044)
	a = m.M
	if da != 0 {
		goto E
	}
	db = Fn4136(m)
	a = m.M
	aO = 0
aE:
	if aO == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	de = Fn4103(m, dd, 16961521, b+16)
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
	if b2 == 20198044 {
		goto G
	}
	df = Fn2627(m, b2, 20198044)
	a = m.M
	if df != 0 {
		goto G
	}
	dg = Fn4136(m)
	a = m.M
	aR = 0
aH:
	if aR == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn4116(m, di, 16873533)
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
	if b4 == 20198044 {
		goto H
	}
	dm = Fn2627(m, b4, 20198044)
	a = m.M
	if dm != 0 {
		goto H
	}
	dn = Fn4136(m)
	a = m.M
	aS = 0
aJ:
	if aS == 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn4116(m, dp, 16834320)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[52])))
	dq = base.I32_div_u_s(q&(int32(-1)<<(uint(b5<<3)%32)), b6)
	dr = base.I32_div_u_s(q, b6)
	if dq == dr {
		j = 0
		u = aT
		r = t
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b7 == 20198044 {
		goto I
	}
	ds = Fn2627(m, b7, 20198044)
	a = m.M
	if ds != 0 {
		goto I
	}
	dt = Fn4136(m)
	a = m.M
	aU = 0
aL:
	if aU == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn4116(m, dv, 16808290)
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
	Fn2365(m, e)
	a = m.M
	goto A
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = Fn4244(m, l1, l2, B, l3, 20448844, 1, 4, B, B, f+48)
	a = m.M
	if aA == B {
		r = B
		goto a
	}
	C = aA
E:
	aB = 0
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = Fn516(m, bF, f, aB)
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
	Fn515(m, f)
	a = m.M
ab:
	m.G0 = f + 64
	return r
x:
	aN = 0
	bH = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aO = Fn2163(m, bH)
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
	ag = Fn2163(m, aE)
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
	ai = Fn2163(m, aI)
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
	ch = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, ch, 16907759)
	a = m.M
	A = cg
f:
	Fn2365(m, z)
	a = m.M
	r = A
	goto a
A:
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = Fn1132(m, ce)
	a = m.M
	r = 0
	goto a
M:
	bz = 0
	bA = Fn2363(m, 1, bz)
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
	h = Fn2363(m, 1, bm)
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>4))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(at+br))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs&15)+uint32(_consts[53]))))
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
	bU = Fn1132(m, bT)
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
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad&15)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(au+1))) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[53]))))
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
		A = ci*24 + 20268852
		goto f
	}
aM:
	if l == 0 {
		A = 20268832
		goto f
	}
	if !(uint32(l) < 2147483631) {
		cj = 0
		ck = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, ck, 16928966)
		a = m.M
		A = cj
		goto f
	}
	t = Fn2372(m, l+17)
	a = m.M
	if t == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20154224
	bB = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = bB + 1
aO:
	Fn2197(m, t)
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
	bC = Fn4137(m)
	a = m.M
	if bC != 0 {
		T = bC
		goto aP
	}
	ax = 0
	goto s
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = 17052487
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
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[4]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[4]))))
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
	ai = 17052502
l:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[4]))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[4]))))
	if ew-ey == 0 {
		goto D
	}
	bY = 22
	p = l0
	q = 17022534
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
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[4]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[4]))))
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
	ak = 17022555
m:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[4]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[4]))))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[54]))))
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
	c = 18543388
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
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[4]))))
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[4]))))
	cZ = fe - fg
	c0 = 2
	C = e
	D = 16988859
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
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[4]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[4]))))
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
	ax = 16988860
p:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[4]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[4]))))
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
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[4]))))
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+uint32(_consts[4]))))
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
	F = 16992760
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
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[4]))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[4]))))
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
	aC = 16992761
q:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[4]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[4]))))
	if fy-fA != 0 {
		goto U
	}
	g = db
	h = 4
c:
	aK = e + g
	bw = 0
	bx = -1
	by = 18445988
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
	bI = 18445992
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
	s = 17022516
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
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[4]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[4]))))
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
	am = 17022532
r:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[4]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[4]))))
	if eI-eK == 0 {
		l = b3
		V = 2
		goto e
	}
	b8 = 28
	t = l0
	u = 17022487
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
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[4]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[4]))))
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
	ao = 17022514
s:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[4]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[4]))))
	if eO-eQ == 0 {
		l = b8
		V = 3
		goto e
	}
	cd = 20
	v = l0
	w = 17022466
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
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[4]))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[4]))))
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
	aq = 17022485
t:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[4]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[4]))))
	if eU-eW == 0 {
		l = cd
		V = 4
		goto e
	}
	ci = 30
	x = l0
	y = 17022435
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
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[4]))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[4]))))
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
	as = 17022464
u:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[4]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[4]))))
	if e0-e2 == 0 {
		l = ci
		V = 5
		goto e
	}
	cn = 16
	z = l0
	A = 17022418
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
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[4]))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[4]))))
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
	au = 17022433
v:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[4]))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[4]))))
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
	cw = int32(*(*int8)(unsafe.Add(a, uint32(a8)+uint32(_consts[57]))))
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
	cE = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[57]))))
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
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+Y)+uint32(_consts[57]))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+av+Y))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[54]))))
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
	bo = cU + 18543632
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
	fc = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[58])))
	bT = fc
	goto o
B:
	cQ = 0
	bk = cQ
	bl = cG + bb + 18543632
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[59]))))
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
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[4]))))
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[4]))))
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
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[4]))))
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[4]))))
	if fC-fE != 0 {
		goto aQ
	}
	Z = 5
	aa = dg
w:
	dk = 2
	G = e
	H = 16993664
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
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[4]))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[4]))))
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
	aE = 16993665
x:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[4]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[4]))))
	if fQ-fS != 0 {
		goto aS
	}
	g = dk
	h = 8
	goto c
aQ:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[4]))))
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[4]))))
	if fG-fI == 0 {
		Z = 6
		aa = 1
		goto w
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[4]))))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[4]))))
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
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[4]))))
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[4]))))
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
	J = 16977873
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
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[4]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[4]))))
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
	aG = 16977874
y:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[4]))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[4]))))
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
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[4]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[4]))))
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
	L = 16987497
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
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[4]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[4]))))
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
	aJ = 16987498
z:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[4]))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[4]))))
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
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[4]))))
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[4]))))
	if ge-gg == 0 {
		g = dH
		h = 14
		goto c
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[4]))))
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[4]))))
	if gi-gk == 0 {
		g = 1
		h = 15
		goto c
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[4]))))
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[4]))))
	if gm-gp == 0 {
		g = 1
		h = 16
		goto c
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[4]))))
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[4]))))
	if gr-gt == 0 {
		g = 1
		h = 17
		goto c
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+uint32(_consts[4]))))
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[4]))))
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
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[4]))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[4]))))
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
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[4]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[4]))))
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
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[4]))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[4]))))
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
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[4]))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[4]))))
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
	c = 18543376
	goto a
M:
	if uint32(b) < 44032 {
		d = f
		goto b
	}
	if !(55204 <= uint32(b)) {
		c = 18543400
		goto a
	}
	if uint32(b) < 63744 {
		d = f
		goto b
	}
	if !(64110 <= uint32(b)) {
		c = 18543412
		goto a
	}
	if uint32(b) < 64112 {
		d = f
		goto b
	}
	if !(64218 <= uint32(b)) {
		c = 18543424
		goto a
	}
	if uint32(b) < 78944 {
		d = f
		goto b
	}
	if !(82939 <= uint32(b)) {
		c = 18543436
		goto a
	}
	if uint32(b) < 94208 {
		d = f
		goto b
	}
	if !(100352 <= uint32(b)) {
		c = 18543448
		goto a
	}
	if uint32(b) < 101120 {
		d = f
		goto b
	}
	if !(101590 <= uint32(b)) {
		c = 18543460
		goto a
	}
	if uint32(b) < 101631 {
		d = f
		goto b
	}
	if b == 101631 {
		c = 18543472
		goto a
	}
	if !(101663 <= uint32(b)) {
		c = 18543484
		goto a
	}
	if uint32(b) < 110960 {
		d = f
		goto b
	}
	if !(111356 <= uint32(b)) {
		c = 18543496
		goto a
	}
	if uint32(b) < 131072 {
		d = f
		goto b
	}
	if !(173792 <= uint32(b)) {
		c = 18543508
		goto a
	}
	if uint32(b) < 173824 {
		d = f
		goto b
	}
	if !(177984 <= uint32(b)) {
		c = 18543520
		goto a
	}
	if !(178206 <= uint32(b)) {
		c = 18543532
		goto a
	}
	if uint32(b) < 178208 {
		d = f
		goto b
	}
	if !(183982 <= uint32(b)) {
		c = 18543544
		goto a
	}
	if uint32(b) < 183984 {
		d = f
		goto b
	}
	if !(191457 <= uint32(b)) {
		c = 18543556
		goto a
	}
	if uint32(b) < 191472 {
		d = f
		goto b
	}
	if !(192094 <= uint32(b)) {
		c = 18543568
		goto a
	}
	if uint32(b) < 194560 {
		d = f
		goto b
	}
	if !(195102 <= uint32(b)) {
		c = 18543580
		goto a
	}
	if uint32(b) < 196608 {
		d = f
		goto b
	}
	if !(201547 <= uint32(b)) {
		c = 18543592
		goto a
	}
	if uint32(b) < 201552 {
		d = f
		goto b
	}
	if !(205744 <= uint32(b)) {
		c = 18543604
		goto a
	}
	if 210041 < uint32(b) {
		d = f
		goto b
	}
	c = 18543616
	goto a
}
func Fn6952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bg int32
	var aq, bh, bi, dO, bj, dP, dQ, k, bk, dR, c, bl, dS, v, bm, dT int32
	var ar, dU, dV, dW, as, bn, bo, dX, L, at, bp, bq, ab, br, bs, bt int32
	var dY, d, bu, dZ, w, bv, d0, au, d1, d2, d3, av, bw, bx, d4, N int32
	var aw, by, bz, ac, bA, bB, bC, d5, e, bD, d6, x, bE, d7, ax, d8 int32
	var d9, ea, ay, bF, bG, eb, O, az, bH, bI, ad, bJ, bK, ec, ed, ee int32
	var bL, aA, bM, bN, ef, bO, eg, eh, l, bP, ei, f, ej, y, bQ, ek int32
	var aB, el, em, en, aC, bR, bS, eo, P, aD, bT, bU, ae, bV, bW, n int32
	var ep, z, bX, eq, aE, er, es, et, aF, bY, bZ, eu, Q, aG, b0, b1 int32
	var af, b2, b3, b4, ev, g, b5, ew, A, b6, ex, aH, ey, ez, eA, aI int32
	var b7, b8, eB, R, aJ, b9, ca, ag, cb, cc, eC, eD, eE, cd, aK, ce int32
	var cf, eF, cg, eG, eH, o, ch, eI, b, aL, ci, eJ, B, cj, eK, aM int32
	var eL, eM, eN, aN, ck, cl, eO, S, aO, cm, cn, ah, co, cp, cq, eP int32
	var h, eQ, C, cr, eR, aP, eS, eT, eU, aQ, cs, ct, eV, T, aR, cu int32
	var cv, ai, cw, cx, cy, eW, i, cz, eX, D, cA, eY, aS, eZ, e0, e1 int32
	var aT, cB, cC, e2, U, aU, cD, cE, aj, cF, cG, e3, e4, e5, cH, aV int32
	var cI, cJ, e6, cK, e7, e8, p, aW, E, q, e9, F, cL, fa, aX, fb int32
	var fc, fd, aY, cM, cN, fe, V, aZ, cO, cP, ak, cQ, cR, cS, cT, r int32
	var ff, G, cU, fg, a0, fh, fi, fj, a1, cV, cW, fk, W, a2, cX, cY int32
	var al, cZ, c0, c1, fl, j, c2, fm, H, c3, fn, a3, fo, fp, fq, a4 int32
	var c4, c5, fr, X, a5, c6, c7, am, c8, c9, fs, ft, fu, da, a6, db int32
	var dc, fv, dd, fw, fx, s, fy, fz, I, de, fA, a7, fB, fC, fD, a8 int32
	var df, dg, fE, Y, a9, dh, di, an, t, fF, J, dj, fG, ba, fH, fI int32
	var fJ, bb, dk, dl, fK, Z, bc, dm, dn, ao, do, dp, dq, u, fL, K int32
	var dr, fM, bd, fN, fO, fP, be, ds, dt, fQ, aa, bf, du, dv, ap, dw int32
	var dx int32
	var dy int64
	dz = *(*int32)(unsafe.Add(a, _consts[71]))
	dA = Fn2717(m, l1, 20475824, 0, int32(uint32(dz^-1)>>12)&1)
	a = m.M
	if dA < 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, _consts[72]))
	dC = Fn2717(m, l1, 20477916, 0, int32(uint32(dB^-1)>>12)&1)
	a = m.M
	if dC < 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, _consts[73]))
	dE = Fn2717(m, l1, 20476700, 0, int32(uint32(dD^-1)>>12)&1)
	a = m.M
	if dE < 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, _consts[74]))
	dG = Fn2717(m, l1, 20474960, 0, int32(uint32(dF^-1)>>12)&1)
	a = m.M
	if dG < 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, _consts[75]))
	dI = Fn2717(m, l1, 20474464, 0, int32(uint32(dH^-1)>>12)&1)
	a = m.M
	if dI < 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[76]))
	dK = Fn2717(m, l1, 20478816, 0, int32(uint32(dJ^-1)>>12)&1)
	a = m.M
	if dK < 0 {
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if dL&2 == 0 {
		goto U
	}
	dM = *(*int32)(unsafe.Add(a, _consts[6]))
	dN = *(*int32)(unsafe.Add(a, _consts[77]))
	bg = dN + -1
	aq = dM + bg*28
	bh = aq + 91548
	if 10 < uint32(bg) {
		goto V
	}
	bi = aq + 97240
W:
	dO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	if dO == 20474960 {
		goto X
	}
	bj = bi
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	k = dP
Z:
	bk = 0
	dR = *(*int32)(unsafe.Add(a, _consts[78]))
	c = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, 20474960, bk)
	a = m.M
	if c == bk {
		goto a
	}
	bl = 16
	*(*int64)(unsafe.Add(a, uint32(c+bl))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 4294967295
	dS = m.G0
	v = dS - bl
	m.G0 = v
	bm = Fn3052(m, 16878058)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bm
	if bm != 0 {
		goto aa
	}
	ab = -1
c:
	m.G0 = v + 16
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	if ab < 0 {
		goto a
	}
	bt = 0
	dY = *(*int32)(unsafe.Add(a, _consts[78]))
	d = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, 20474960, bt)
	a = m.M
	if d == bt {
		goto a
	}
	bu = 16
	*(*int64)(unsafe.Add(a, uint32(d+bu))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -4294967287410065409
	dZ = m.G0
	w = dZ - bu
	m.G0 = w
	bv = Fn3052(m, 16888538)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bv
	if bv != 0 {
		goto ab
	}
	ac = -1
d:
	m.G0 = w + 16
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	if ac < 0 {
		goto a
	}
	bC = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[78]))
	e = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, 20474960, bC)
	a = m.M
	if e == bC {
		goto a
	}
	bD = 16
	*(*int64)(unsafe.Add(a, uint32(e+bD))) = 4294963001119103
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 4294967295999999999
	d6 = m.G0
	x = d6 - bD
	m.G0 = x
	bE = Fn3052(m, 16785496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bE
	if bE != 0 {
		goto ac
	}
	ad = -1
e:
	m.G0 = x + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	if ad < 0 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if ec&2 == 0 {
		goto ad
	}
	ed = *(*int32)(unsafe.Add(a, _consts[6]))
	ee = *(*int32)(unsafe.Add(a, _consts[79]))
	bL = ee + -1
	aA = ed + bL*28
	bM = aA + 91548
	if 10 < uint32(bL) {
		goto ae
	}
	bN = aA + 97240
af:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	if ef == 20475824 {
		goto ag
	}
	bO = bN
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	l = eg
ai:
	bP = 0
	ei = *(*int32)(unsafe.Add(a, _consts[80]))
	f = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, 20475824, bP)
	a = m.M
	if f == bP {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+13))) = 16843008
	*(*int32)(unsafe.Add(a, uint32(f+8))) = -1
	ej = m.G0
	y = ej - 16
	m.G0 = y
	bQ = Fn3052(m, 16888538)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bQ
	if bQ != 0 {
		goto aj
	}
	ae = -1
f:
	m.G0 = y + 16
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto u
	}
	Fn2144(m, f)
	a = m.M
u:
	if ae < 0 {
		goto a
	}
	n = Fn6953(m, 9999, 12, 31, 20475824)
	a = m.M
	if n == 0 {
		goto a
	}
	ep = m.G0
	z = ep - 16
	m.G0 = z
	bX = Fn3052(m, 16785496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bX
	if bX != 0 {
		goto ak
	}
	af = -1
g:
	m.G0 = z + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto v
	}
	Fn2144(m, n)
	a = m.M
v:
	if af < 0 {
		goto a
	}
	b4 = 0
	ev = *(*int32)(unsafe.Add(a, _consts[78]))
	g = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, 20474960, b4)
	a = m.M
	if g == b4 {
		goto a
	}
	b5 = 16
	*(*int64)(unsafe.Add(a, uint32(g+b5))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 8589934591
	ew = m.G0
	A = ew - b5
	m.G0 = A
	b6 = Fn3052(m, 16878058)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b6
	if b6 != 0 {
		goto al
	}
	ag = -1
h:
	m.G0 = A + 16
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto w
	}
	Fn2144(m, g)
	a = m.M
w:
	if ag < 0 {
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if eC&2 == 0 {
		goto am
	}
	eD = *(*int32)(unsafe.Add(a, _consts[6]))
	eE = *(*int32)(unsafe.Add(a, _consts[81]))
	cd = eE + -1
	aK = eD + cd*28
	ce = aK + 91548
	if 10 < uint32(cd) {
		goto an
	}
	cf = aK + 97240
ao:
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	if eF == 20476700 {
		goto ap
	}
	cg = cf
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(cg+16)))
	o = eG
ar:
	ch = 0
	eI = *(*int32)(unsafe.Add(a, _consts[82]))
	b = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, 20476700, ch)
	a = m.M
	if b == ch {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b+13))) = aL
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(aL)
	ci = 16
	*(*int32)(unsafe.Add(a, uint32(b+ci))) = aL
	eJ = m.G0
	B = eJ - ci
	m.G0 = B
	cj = Fn3052(m, 16888538)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cj
	if cj != 0 {
		goto as
	}
	ah = -1
i:
	m.G0 = B + 16
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	if cp != 0 {
		goto x
	}
	Fn2144(m, b)
	a = m.M
x:
	if ah < 0 {
		goto a
	}
	cq = 0
	eP = *(*int32)(unsafe.Add(a, _consts[82]))
	h = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, 20476700, cq)
	a = m.M
	if h == cq {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = -1
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 17805556718442240
	eQ = m.G0
	C = eQ - 16
	m.G0 = C
	cr = Fn3052(m, 16785496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cr
	if cr != 0 {
		goto at
	}
	ai = -1
j:
	m.G0 = C + 16
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto y
	}
	Fn2144(m, h)
	a = m.M
y:
	if ai < 0 {
		goto a
	}
	cy = 0
	eW = *(*int32)(unsafe.Add(a, _consts[78]))
	i = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, 20474960, cy)
	a = m.M
	if i == cy {
		goto a
	}
	cz = 16
	*(*int64)(unsafe.Add(a, uint32(i+cz))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 4294967295
	eX = m.G0
	D = eX - cz
	m.G0 = D
	cA = Fn3052(m, 16878058)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cA
	if cA != 0 {
		goto au
	}
	aj = -1
k:
	m.G0 = D + 16
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto z
	}
	Fn2144(m, i)
	a = m.M
z:
	if aj < 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if e3&2 == 0 {
		goto av
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[6]))
	e5 = *(*int32)(unsafe.Add(a, _consts[83]))
	cH = e5 + -1
	aV = e4 + cH*28
	cI = aV + 91548
	if 10 < uint32(cH) {
		goto aw
	}
	cJ = aV + 97240
ax:
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	if e6 == 20477916 {
		goto ay
	}
	cK = cJ
az:
	e7 = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	p = e7
aA:
	aW = 1
	E = 0
	q = Fn6954(m, aW, aW, aW, E, E, E, E, 20198636, E, 20477916)
	a = m.M
	if q == E {
		goto a
	}
	e9 = m.G0
	F = e9 - 16
	m.G0 = F
	cL = Fn3052(m, 16888538)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cL
	if cL != 0 {
		goto aB
	}
	ak = -1
l:
	m.G0 = F + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto A
	}
	Fn2144(m, q)
	a = m.M
A:
	if ak < 0 {
		goto a
	}
	cS = 59
	cT = 0
	r = Fn6954(m, 9999, 12, 31, 23, cS, cS, 999999, 20198636, cT, 20477916)
	a = m.M
	if r == cT {
		goto a
	}
	ff = m.G0
	G = ff - 16
	m.G0 = G
	cU = Fn3052(m, 16785496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cU
	if cU != 0 {
		goto aC
	}
	al = -1
m:
	m.G0 = G + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto B
	}
	Fn2144(m, r)
	a = m.M
B:
	if al < 0 {
		goto a
	}
	c1 = 0
	fl = *(*int32)(unsafe.Add(a, _consts[78]))
	j = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, 20474960, c1)
	a = m.M
	if j == c1 {
		goto a
	}
	c2 = 16
	*(*int64)(unsafe.Add(a, uint32(j+c2))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 4294967295
	fm = m.G0
	H = fm - c2
	m.G0 = H
	c3 = Fn3052(m, 16878058)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c3
	if c3 != 0 {
		goto aD
	}
	am = -1
n:
	m.G0 = H + 16
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto C
	}
	Fn2144(m, j)
	a = m.M
C:
	if am < 0 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if fs&2 == 0 {
		goto aE
	}
	ft = *(*int32)(unsafe.Add(a, _consts[6]))
	fu = *(*int32)(unsafe.Add(a, _consts[84]))
	da = fu + -1
	a6 = ft + da*28
	db = a6 + 91548
	if 10 < uint32(da) {
		goto aF
	}
	dc = a6 + 97240
aG:
	fv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
	if fv == 20478816 {
		goto aH
	}
	dd = dc
aI:
	fw = *(*int32)(unsafe.Add(a, uint32(dd+16)))
	s = fw
aJ:
	fy = 20474300
	fz = m.G0
	I = fz - 16
	m.G0 = I
	de = Fn3052(m, 16958708)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = de
	if de != 0 {
		goto aK
	}
	an = -1
o:
	m.G0 = I + 16
	if an < 0 {
		goto a
	}
	t = Fn6955(m, -1, 60)
	a = m.M
	if t == 0 {
		goto a
	}
	fF = m.G0
	J = fF - 16
	m.G0 = J
	dj = Fn3052(m, 16888538)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dj
	if dj != 0 {
		goto aL
	}
	ao = -1
p:
	m.G0 = J + 16
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto D
	}
	Fn2144(m, t)
	a = m.M
D:
	if ao < 0 {
		goto a
	}
	dq = 0
	u = Fn6955(m, dq, 86340)
	a = m.M
	if u == dq {
		goto a
	}
	fL = m.G0
	K = fL - 16
	m.G0 = K
	dr = Fn3052(m, 16785496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dr
	if dr != 0 {
		goto aM
	}
	ap = -1
q:
	m.G0 = K + 16
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto E
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto E
	}
	Fn2144(m, u)
	a = m.M
E:
	if ap < 0 {
		goto a
	}
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843605
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843770
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
U:
	dQ = *(*int32)(unsafe.Add(a, _consts[85]))
	k = dQ
	goto Z
V:
	bi = bh
	goto W
X:
	bj = bh
	goto Y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843770
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aa:
	dT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, dT, v+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if dU&32 != 0 {
		goto aN
	}
	if ar == 20193232 {
		goto aO
	}
	dV = Fn2627(m, ar, 20193232)
	a = m.M
	if dV == 0 {
		goto aP
	}
aO:
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dW, 16792923)
	a = m.M
	L = -1
F:
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bp {
		ab = L
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bq
	if bq != 0 {
		ab = L
		goto c
	}
	Fn2144(m, at)
	a = m.M
	ab = L
	goto c
aN:
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bn + 1
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
aR:
	dX = Fn1792(m, k, as, c)
	a = m.M
	L = dX
	goto F
aP:
	Fn4147(m, 16960634, 2799)
	a = m.M
	L = -1
	goto F
ab:
	d0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, d0, w+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if d1&32 != 0 {
		goto aS
	}
	if au == 20193232 {
		goto aT
	}
	d2 = Fn2627(m, au, 20193232)
	a = m.M
	if d2 == 0 {
		goto aU
	}
aT:
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, d3, 16792923)
	a = m.M
	N = -1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		ac = N
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz
	if bz != 0 {
		ac = N
		goto d
	}
	Fn2144(m, aw)
	a = m.M
	ac = N
	goto d
aS:
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bw + 1
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aW:
	d4 = Fn1792(m, k, av, d)
	a = m.M
	N = d4
	goto G
aU:
	Fn4147(m, 16960634, 2799)
	a = m.M
	N = -1
	goto G
ac:
	d7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, d7, x+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if d8&32 != 0 {
		goto aX
	}
	if ax == 20193232 {
		goto aY
	}
	d9 = Fn2627(m, ax, 20193232)
	a = m.M
	if d9 == 0 {
		goto aZ
	}
aY:
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ea, 16792923)
	a = m.M
	O = -1
H:
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bH {
		ad = O
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bI
	if bI != 0 {
		ad = O
		goto e
	}
	Fn2144(m, az)
	a = m.M
	ad = O
	goto e
aX:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
a0:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
a1:
	eb = Fn1792(m, k, ay, e)
	a = m.M
	O = eb
	goto H
aZ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	O = -1
	goto H
ad:
	eh = *(*int32)(unsafe.Add(a, _consts[86]))
	l = eh
	goto ai
ae:
	bN = bM
	goto af
ag:
	bO = bM
	goto ah
aj:
	ek = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, ek, y+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if el&32 != 0 {
		goto a2
	}
	if aB == 20193232 {
		goto a3
	}
	em = Fn2627(m, aB, 20193232)
	a = m.M
	if em == 0 {
		goto a4
	}
a3:
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, en, 16792923)
	a = m.M
	P = -1
I:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		ae = P
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU
	if bU != 0 {
		ae = P
		goto f
	}
	Fn2144(m, aD)
	a = m.M
	ae = P
	goto f
a2:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bR + 1
a5:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
a6:
	eo = Fn1792(m, l, aC, f)
	a = m.M
	P = eo
	goto I
a4:
	Fn4147(m, 16960634, 2799)
	a = m.M
	P = -1
	goto I
ak:
	eq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, eq, z+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if er&32 != 0 {
		goto a7
	}
	if aE == 20193232 {
		goto a8
	}
	es = Fn2627(m, aE, 20193232)
	a = m.M
	if es == 0 {
		goto a9
	}
a8:
	et = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, et, 16792923)
	a = m.M
	Q = -1
J:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b0 {
		af = Q
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1
	if b1 != 0 {
		af = Q
		goto g
	}
	Fn2144(m, aG)
	a = m.M
	af = Q
	goto g
a7:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + 1
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ + 1
bb:
	eu = Fn1792(m, l, aF, n)
	a = m.M
	Q = eu
	goto J
a9:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto J
al:
	ex = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, ex, A+12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if ey&32 != 0 {
		goto bc
	}
	if aH == 20193232 {
		goto bd
	}
	ez = Fn2627(m, aH, 20193232)
	a = m.M
	if ez == 0 {
		goto be
	}
bd:
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eA, 16792923)
	a = m.M
	R = -1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b9 {
		ag = R
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ca
	if ca != 0 {
		ag = R
		goto h
	}
	Fn2144(m, aJ)
	a = m.M
	ag = R
	goto h
bc:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b8 + 1
bg:
	eB = Fn1792(m, l, aI, g)
	a = m.M
	R = eB
	goto K
be:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto K
am:
	eH = *(*int32)(unsafe.Add(a, _consts[87]))
	o = eH
	goto ar
an:
	cf = ce
	goto ao
ap:
	cg = ce
	goto aq
as:
	eK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, eK, B+12)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if eL&32 != 0 {
		goto bh
	}
	if aM == 20193232 {
		goto bi
	}
	eM = Fn2627(m, aM, 20193232)
	a = m.M
	if eM == 0 {
		goto bj
	}
bi:
	eN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eN, 16792923)
	a = m.M
	S = -1
L:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cm {
		ah = S
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn
	if cn != 0 {
		ah = S
		goto i
	}
	Fn2144(m, aO)
	a = m.M
	ah = S
	goto i
bh:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ck {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ck + 1
bk:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 1
bl:
	eO = Fn1792(m, o, aN, b)
	a = m.M
	S = eO
	goto L
bj:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto L
at:
	eR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, eR, C+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if eS&32 != 0 {
		goto bm
	}
	if aP == 20193232 {
		goto bn
	}
	eT = Fn2627(m, aP, 20193232)
	a = m.M
	if eT == 0 {
		goto bo
	}
bn:
	eU = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eU, 16792923)
	a = m.M
	T = -1
M:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cu {
		ai = T
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cv
	if cv != 0 {
		ai = T
		goto j
	}
	Fn2144(m, aR)
	a = m.M
	ai = T
	goto j
bm:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs + 1
bp:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + 1
bq:
	eV = Fn1792(m, o, aQ, h)
	a = m.M
	T = eV
	goto M
bo:
	Fn4147(m, 16960634, 2799)
	a = m.M
	T = -1
	goto M
au:
	eY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, eY, D+12)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if eZ&32 != 0 {
		goto br
	}
	if aS == 20193232 {
		goto bs
	}
	e0 = Fn2627(m, aS, 20193232)
	a = m.M
	if e0 == 0 {
		goto bt
	}
bs:
	e1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, e1, 16792923)
	a = m.M
	U = -1
N:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cD {
		aj = U
		goto k
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cE
	if cE != 0 {
		aj = U
		goto k
	}
	Fn2144(m, aU)
	a = m.M
	aj = U
	goto k
br:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cB {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cB + 1
bu:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cC + 1
bv:
	e2 = Fn1792(m, o, aT, i)
	a = m.M
	U = e2
	goto N
bt:
	Fn4147(m, 16960634, 2799)
	a = m.M
	U = -1
	goto N
av:
	e8 = *(*int32)(unsafe.Add(a, _consts[88]))
	p = e8
	goto aA
aw:
	cJ = cI
	goto ax
ay:
	cK = cI
	goto az
aB:
	fa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fa, F+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if fb&32 != 0 {
		goto bw
	}
	if aX == 20193232 {
		goto bx
	}
	fc = Fn2627(m, aX, 20193232)
	a = m.M
	if fc == 0 {
		goto by
	}
bx:
	fd = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fd, 16792923)
	a = m.M
	V = -1
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cO {
		ak = V
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cP
	if cP != 0 {
		ak = V
		goto l
	}
	Fn2144(m, aZ)
	a = m.M
	ak = V
	goto l
bw:
	aY = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cM + 1
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cN + 1
bA:
	fe = Fn1792(m, p, aY, q)
	a = m.M
	V = fe
	goto O
by:
	Fn4147(m, 16960634, 2799)
	a = m.M
	V = -1
	goto O
aC:
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fg, G+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if fh&32 != 0 {
		goto bB
	}
	if a0 == 20193232 {
		goto bC
	}
	fi = Fn2627(m, a0, 20193232)
	a = m.M
	if fi == 0 {
		goto bD
	}
bC:
	fj = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fj, 16792923)
	a = m.M
	W = -1
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cX {
		al = W
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cY
	if cY != 0 {
		al = W
		goto m
	}
	Fn2144(m, a2)
	a = m.M
	al = W
	goto m
bB:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cV + 1
bE:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cW + 1
bF:
	fk = Fn1792(m, p, a1, r)
	a = m.M
	W = fk
	goto P
bD:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto P
aD:
	fn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fn, H+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if fo&32 != 0 {
		goto bG
	}
	if a3 == 20193232 {
		goto bH
	}
	fp = Fn2627(m, a3, 20193232)
	a = m.M
	if fp == 0 {
		goto bI
	}
bH:
	fq = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fq, 16792923)
	a = m.M
	X = -1
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c6 {
		am = X
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c7
	if c7 != 0 {
		am = X
		goto n
	}
	Fn2144(m, a5)
	a = m.M
	am = X
	goto n
bG:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c4 + 1
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c5 + 1
bK:
	fr = Fn1792(m, p, a4, j)
	a = m.M
	X = fr
	goto Q
bI:
	Fn4147(m, 16960634, 2799)
	a = m.M
	X = -1
	goto Q
aE:
	fx = *(*int32)(unsafe.Add(a, _consts[89]))
	s = fx
	goto aJ
aF:
	dc = db
	goto aG
aH:
	dd = db
	goto aI
aK:
	fA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fA, I+12)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if fB&32 != 0 {
		goto bL
	}
	if a7 == 20193232 {
		goto bM
	}
	fC = Fn2627(m, a7, 20193232)
	a = m.M
	if fC == 0 {
		goto bN
	}
bM:
	fD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fD, 16792923)
	a = m.M
	Y = -1
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dh {
		an = Y
		goto o
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = di
	if di != 0 {
		an = Y
		goto o
	}
	Fn2144(m, a9)
	a = m.M
	an = Y
	goto o
bL:
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = df + 1
bO:
	dg = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < dg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = dg + 1
bP:
	fE = Fn1792(m, s, a8, fy)
	a = m.M
	Y = fE
	goto R
bN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Y = -1
	goto R
aL:
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fG, J+12)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if fH&32 != 0 {
		goto bQ
	}
	if ba == 20193232 {
		goto bR
	}
	fI = Fn2627(m, ba, 20193232)
	a = m.M
	if fI == 0 {
		goto bS
	}
bR:
	fJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fJ, 16792923)
	a = m.M
	Z = -1
S:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dm {
		ao = Z
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dn
	if dn != 0 {
		ao = Z
		goto p
	}
	Fn2144(m, bc)
	a = m.M
	ao = Z
	goto p
bQ:
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dk + 1
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dl + 1
bU:
	fK = Fn1792(m, s, bb, t)
	a = m.M
	Z = fK
	goto S
bS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto S
aM:
	fM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, fM, K+12)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if fN&32 != 0 {
		goto bV
	}
	if bd == 20193232 {
		goto bW
	}
	fO = Fn2627(m, bd, 20193232)
	a = m.M
	if fO == 0 {
		goto bX
	}
bW:
	fP = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fP, 16792923)
	a = m.M
	aa = -1
T:
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < du {
		ap = aa
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dv
	if dv != 0 {
		ap = aa
		goto q
	}
	Fn2144(m, bf)
	a = m.M
	ap = aa
	goto q
bV:
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ds {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ds + 1
bY:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dt + 1
bZ:
	fQ = Fn1792(m, s, be, u)
	a = m.M
	aa = fQ
	goto T
bX:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aa = -1
	goto T
}
func Fn7460(m *base.Module, l0 int32, l1 int32) int32 {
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
	dw = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn4116(m, dw, 17015398)
	a = m.M
	l = dv
a:
	m.G0 = K + 16
	return l
s:
	be = 0
	dx = Fn7466(m, l0)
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
	bg = Fn7467(m, l0, 0)
	a = m.M
	if -1 < bg {
		goto ac
	}
	ay = 0
	dz = m.G0
	az = dz - 16
	m.G0 = az
	dA = *(*int32)(unsafe.Add(a, _consts[40]))
	dB = Fn4122(m, dA)
	a = m.M
	if dB == ay {
		aA = ay
		goto u
	}
	O = Fn4125(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if bh == 0 {
		goto v
	}
	dC = Fn1653(m, bh, az+12)
	a = m.M
	Fn4127(m)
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
	Fn2144(m, O)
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
	Fn2144(m, J)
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
	Fn2144(m, au)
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
	Fn2144(m, z)
	a = m.M
	l = X
	goto a
y:
	a9 = Fn2163(m, N)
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
	Fn2144(m, N)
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
	a2 = Fn2158(m, l0, 20286236, L+12)
	a = m.M
	if a2 < 1 {
		a6 = a2
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a3 = Fn2163(m, ds)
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
	Fn2144(m, av)
	a = m.M
B:
	if a3 < 1 {
		a6 = a3
		goto A
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn4116(m, du, 17015398)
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
		N = 20150616
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		dp = 0
		dq = *(*int32)(unsafe.Add(a, _consts[42]))
		Fn4116(m, dq, 16954031)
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
	aZ = Fn2167(m, t, 20286236)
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
	Fn2144(m, t)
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
	a7 = 20198636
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
	dc = 20275416
aj:
	l = dc
	goto a
b:
	s = Fn574(m, k, 16927446)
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
	Fn2144(m, c4)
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
	ey = Fn3182(m, b)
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
	Fn2144(m, b)
	a = m.M
J:
	if y != 0 {
		i = y
		goto E
	}
	aU = 0
	goto x
ar:
	Fn2144(m, f)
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
	af = Fn7437(m, d6, d7, d8, aL, aK+aL*e, aK+aL*B, K+12)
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
	Fn2144(m, Y)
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
	Fn2144(m, Z)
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	if ab == bs {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91]))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92]))) = dE + -1
	Fn2197(m, ab)
	a = m.M
	v = ab
aI:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = 0
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn4105(m, O)
	a = m.M
	aA = ay
	goto u
aM:
	aD = bs
	goto aJ
aH:
	bt = Fn4220(m, 20187664)
	a = m.M
	if bt == 0 {
		goto aM
	}
	v = bt
	goto aI
K:
	Fn4147(m, 16960581, 569)
	a = m.M
	aF = -1
	goto L
aL:
	dL = Fn1566(m, n, c)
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
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	dS = Fn4103(m, dR, 16974082, A)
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
	Fn2144(m, c)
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
		dW = *(*int32)(unsafe.Add(a, _consts[9]))
		dX = Fn4103(m, dW, 16859611, A+16)
		a = m.M
		o = dV
		goto d
	}
	bH = 20275416
	if c == bH {
		dY = Fn3076(m, j)
		a = m.M
		o = dY
		goto d
	}
	if j == bH {
		dZ = Fn3076(m, c)
		a = m.M
		o = dZ
		goto d
	}
	bI = 8
	ac = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	aG = *(*int32)(unsafe.Add(a, uint32(j+bI)))
	if !(ac <= aG^2147483647) {
		d0 = 0
		d1 = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, d1, 16803190)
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
	ae = Fn3042(m, aG+ac, bT)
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
	d2 = Fn3043(m, ae, P, c, P, ac, P)
	a = m.M
	d3 = Fn3043(m, ae, ac, j, P, aG, P)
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
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[91])))
	if ah == b3 {
		goto a1
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[91]))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92]))) = eb + -1
	Fn2197(m, ah)
	a = m.M
	w = ah
a2:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	er = Fn3182(m, b)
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
	ee = Fn3182(m, b)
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
	b4 = Fn4220(m, 20187664)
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
	eg = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn4116(m, eg, 16929449)
	a = m.M
	f = ef
	goto h
bd:
	cc = 20275416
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
	ch = cg*24 + 20302276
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
	ek = Fn3056(m, cm, cn+cm*e, Q)
	a = m.M
	ak = ek
	goto j
bf:
	eh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = eh
	goto bg
bh:
	D = Fn3042(m, Q, 127)
	a = m.M
	if D != 0 {
		goto bl
	}
	f = 0
	goto h
bi:
	ch = cg<<5 + 20301252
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
	Fn2144(m, f)
	a = m.M
	R = h
	al = aR
	goto i
S:
	Fn4147(m, 16960581, 569)
	a = m.M
	aQ = -1
	goto T
a7:
	ep = Fn1566(m, h, f)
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
	Fn2144(m, b)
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
	Fn2144(m, ap)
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
	et = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn4116(m, et, 16929449)
	a = m.M
	x = es
	goto g
bt:
	cu = 20275416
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
	cz = cy*24 + 20302276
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
	ex = Fn3056(m, cE, cF+cE*g, S)
	a = m.M
	ao = ex
	goto k
bv:
	eu = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cv = eu
	goto bw
bx:
	E = Fn3042(m, S, 127)
	a = m.M
	if E != 0 {
		goto bB
	}
	x = 0
	goto g
by:
	cz = cy<<5 + 20301252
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
	eA = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn4116(m, eA, 16929449)
	a = m.M
	y = ez
	goto f
bJ:
	cM = 20275416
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
	cR = cQ*24 + 20302276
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
	eE = Fn3056(m, cW, cX+cW*e, T)
	a = m.M
	as = eE
	goto l
bL:
	eB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cN = eB
	goto bM
bN:
	F = Fn3042(m, T, 127)
	a = m.M
	if F != 0 {
		goto bR
	}
	y = 0
	goto f
bO:
	cR = cQ<<5 + 20301252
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
	Fn4147(m, 16960581, 569)
	a = m.M
	aW = -1
	goto G
ao:
	eJ = Fn1566(m, d, i)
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
	Fn2144(m, k)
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
	eO = Fn3163(m, 20275416, c6, eN)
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
	Fn2144(m, s)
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
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, x, h, y, Z, i, aa, ab, j, ac, z, ad, A, k int32
	var ae, af, f, B, ag, C, l, ah, ai, g, D, aj, E, n, ak, al int32
	var c, F, am, G, o, an, ao, d, H, ap, I, p, aq, ar, as, J int32
	var at, K, q, au, av, aw, L, ax, N, r, ay, az, aA, O, aB, P int32
	var s, aC, aD, aE, Q, aF, R, t, aG, aH, e, S, aI, T, u, aJ int32
	var aK, aL, U, aM, V, v, aN, aO, aP, W, w, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aa, ae, ah, ak, an, aq, au, ay, aC, aG, aJ, aN, aQ
	X = m.G0
	b = X - 208
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11, 13:
		goto a
	case 12:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1402
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = m.G0
	W = 16
	w = aP - W
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	aQ = Fn12717(m, aO, 17054609, b)
	a = m.M
	m.G0 = w + W
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1372
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16961410
	U = b + 192
	aM = m.G0
	V = 16
	v = aM - V
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aN = Fn12717(m, 20515544, 17054609, U)
	a = m.M
	m.G0 = v + V
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 208
	return
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aK != 12 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aL, l1, int32(128))
	goto a
l:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH != 10 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bq
	goto a
k:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aD != 9 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aE, l1, int32(200))
	goto a
j:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if az != 8 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aA, l1, int32(200))
	goto a
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if av != 7 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aw, l1, int32(200))
	goto a
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ar != 6 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, as, l1, int32(200))
	goto a
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ao != 5 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	goto a
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al != 4 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	goto a
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ai != 3 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = a2
	goto a
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if af != 2 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aY
	goto a
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ab != 1 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ac
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aU
	goto a
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(x))) = aS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1173
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961410
	h = 16
	y = b + h
	Z = m.G0
	i = Z - h
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	aa = Fn12717(m, 20515544, 17054609, y)
	a = m.M
	m.G0 = i + h
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1189
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16961410
	z = b + 32
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	ae = Fn12717(m, 20515544, 17054609, z)
	a = m.M
	m.G0 = k + A
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1205
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16961410
	B = b + 48
	ag = m.G0
	C = 16
	l = ag - C
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	ah = Fn12717(m, 20515544, 17054609, B)
	a = m.M
	m.G0 = l + C
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1221
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16961410
	D = b + 64
	aj = m.G0
	E = 16
	n = aj - E
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	ak = Fn12717(m, 20515544, 17054609, D)
	a = m.M
	m.G0 = n + E
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1237
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16961410
	F = b + 80
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	an = Fn12717(m, 20515544, 17054609, F)
	a = m.M
	m.G0 = o + G
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1253
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16961410
	H = b + 96
	ap = m.G0
	I = 16
	p = ap - I
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	aq = Fn12717(m, 20515544, 17054609, H)
	a = m.M
	m.G0 = p + I
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1269
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16961410
	J = b + 112
	at = m.G0
	K = 16
	q = at - K
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	au = Fn12717(m, 20515544, 17054609, J)
	a = m.M
	m.G0 = q + K
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1285
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16961410
	L = b + 128
	ax = m.G0
	N = 16
	r = ax - N
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	ay = Fn12717(m, 20515544, 17054609, L)
	a = m.M
	m.G0 = r + N
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 1301
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16961410
	O = b + 144
	aB = m.G0
	P = 16
	s = aB - P
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	aC = Fn12717(m, 20515544, 17054609, O)
	a = m.M
	m.G0 = s + P
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1317
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16961410
	Q = b + 160
	aF = m.G0
	R = 16
	t = aF - R
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	aG = Fn12717(m, 20515544, 17054609, Q)
	a = m.M
	m.G0 = t + R
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1333
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16961410
	S = b + 176
	aI = m.G0
	T = 16
	u = aI - T
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	aJ = Fn12717(m, 20515544, 17054609, S)
	a = m.M
	m.G0 = u + T
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, bX, b, bY, bZ, aD, b0, b1, w, aE, aF, b2, b3, b4, b5, aq int32
	var T, U, aG, b6, n, b7, b8, aH, V, b9, ca, cb, cc, E, aI, aJ int32
	var cd, ce, cf, cg, W, aK, ch, aL, d, ci, F, X, aM, Y, i, aN int32
	var cj, j, ck, k, cl, aO, cm, cn, co, aP, aQ, cp, cq, ar, cr, as int32
	var aR, P, aS, aT, cs, ct, cu, cv, cw, cx, cy, cz, cA, aU, cB, o int32
	var aV, at, cC, aW, au, av, cD, Z, cE, aX, cF, Q, aY, aZ, R, aa int32
	var a0, a1, a2, aw, a3, cG, cH, a4, a5, cI, S, cJ, cK, cL, cM, cN int32
	var v, ab, a6, a7, a8, a9, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, ba, bb, ac, bc, bd, be, bf, ad, ae, cZ, c0, bg, x, bh, bi int32
	var bj, bk, ax, bl, c1, bm, c2, h, c3, c4, c5, c6, bn, af, c7, c8 int32
	var c9, da, G, bo, bp, db, dc, dd, de, ag, bq, df, br, e, dg, H int32
	var ah, bs, y, z, A, B, C, bt, bu, dh, I, ay, bv, di, dj, dk int32
	var bw, bx, dl, J, az, by, dm, dn, do, bz, bA, c, dp, dq, bB, dr int32
	var bC, aA, ds, dt, aB, du, dv, bD, ai, dw, dx, dy, dz, K, bE, bF int32
	var dA, dB, dC, dD, aj, bG, dE, bH, f, dF, bI, L, ak, bJ, bK, al int32
	var dG, l, bL, bM, dH, dI, dJ, dK, bN, am, dL, dM, dN, dO, N, bO int32
	var bP, dP, dQ, dR, dS, an, bQ, dT, bR, g, dU, O, ao, bS, ap, p int32
	var q, r, s, t, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aC, bT, d9, ea, eb, ec int64
	var ed, D, ee, ef, eg, eh, ei, ej, ek, el, bU, em, en, eo, ep, eq int64
	var er, es, et, bV, u int64
	_ = bW
	bW = 0
	bX = m.G0
	b = bX - 160
	m.G0 = b
	dZ = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dZ
	bY = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 159
	if bY == 2 {
		aq = 20515140
		goto w
	}
	bZ = 20515136
	aD = b + 72
	b0 = 0
	b1 = m.G0
	w = b1 - 32
	m.G0 = w
	aE = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = b0
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b2
	d0 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = d0
	b3 = *(*int32)(unsafe.Add(a, _consts[95]))
	if b3 != 2 {
		goto x
	}
	Fn4273(m, aF)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aE
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if b5 == b4 {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = w + 32
	aq = 20515140
w:
	T = b + 149
	U = b + 121
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = Fn2167(m, aG, b6)
	a = m.M
	if n != 0 {
		goto y
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = b8 + 88
	V = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b7
	if V == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[98]))
	if ca == 2 {
		goto A
	}
	cb = 0
	cc = m.G0
	E = cc - 16
	m.G0 = E
	aI = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cb
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 159
	cd = *(*int32)(unsafe.Add(a, _consts[98]))
	if cd != 2 {
		goto B
	}
	Fn4273(m, aJ)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aI
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cf == ce {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = E + 16
A:
	cg = *(*int32)(unsafe.Add(a, _consts[99]))
	if b9 == cg {
		goto C
	}
	W = b + 80
	aK = 0
	ch = m.G0
	aL = 48
	d = ch - aL
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aK)
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ci)
	Fn11411(m, d+36, d+47)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = d4
	m.G0 = d + aL
D:
	Y = b + 80
	d5 = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d8
	i = *(*int32)(unsafe.Add(a, _consts[100]))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
E:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cj == 3 {
		goto F
	}
	j = b + 40
	ck = m.G0
	k = ck - 16
	m.G0 = k
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aO)
	if cl != aO {
		goto i
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cm
	co = Fn4272(m)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aP)
	if aP == aQ {
		goto G
	}
	Fn4273(m, co)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cn
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cq == cp {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	aC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if aC == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = aC
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if 2 < uint32(ar) {
		goto I
	}
	cr = Fn11390(m, ar)
	a = m.M
	P = cr
J:
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + -1
	bT = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aS != 1 {
		goto K
	}
	Fn11391(m, P)
	a = m.M
K:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bT
	if aC == bT {
		goto L
	}
H:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	cs = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aT
	ct = Fn4272(m)
	a = m.M
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if cu == 3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	Fn11404(m, b+68, k+8)
	a = m.M
M:
	Fn4273(m, ct)
	a = m.M
	cv = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cs
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cw == cv {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cx != 1 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cy != 0 {
		goto j
	}
	m.G0 = k + 16
	aU = b + 64
O:
	cB = *(*int32)(unsafe.Add(a, uint32(aU)))
	o = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aV + 1
P:
	at = 0
	if o == at {
		v = at
		goto a
	}
	if i == 0 {
		v = at
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(cC+84)))
	if aW&67108864 == 0 {
		goto Q
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = Fn3721(m, av, 2)
	a = m.M
	if cD == au {
		goto R
	}
	Z = av + 88
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	cF = *(*int32)(unsafe.Add(a, _consts[102]))
	Q = Fn3052(m, 16924155)
	a = m.M
	if Q == aX {
		goto e
	}
	Fn4107(m, av, cF, Q)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto e
	}
	Fn2144(m, Q)
	a = m.M
e:
	R = 0
	Fn4119(m, 16924106, R)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if aa == R {
		v = R
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		v = R
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	if a1 != 0 {
		v = R
		goto a
	}
	Fn2144(m, aa)
	a = m.M
	ab = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
l:
	if ab != 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+41))
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(U)+3)) = cP
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	p = cU
	q = cT
	r = cV
	s = cS
	t = cW
	u = d9
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(U)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dW
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(dY)
T:
	m.G0 = b + 160
	return
x:
	Fn11419(m, bZ, w+8)
	a = m.M
	goto g
U:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l2 == 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+84)))
	if dq&33554432 == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB + 1
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bC = c + 8
	aA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dr <= aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = aA + 1
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ds+aA<<2))) = l2
	aB = 0
o:
	if -1 < aB {
		goto ab
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = dv + 88
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = du
	if ai == 0 {
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dx = *(*int32)(unsafe.Add(a, _consts[98]))
	if dx == 2 {
		goto ad
	}
	dy = 0
	dz = m.G0
	K = dz - 16
	m.G0 = K
	bE = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dy
	bF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b + 159
	dA = *(*int32)(unsafe.Add(a, _consts[98]))
	if dA != 2 {
		goto ae
	}
	Fn4273(m, bF)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = bE
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dC == dB {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = K + 16
ad:
	dD = *(*int32)(unsafe.Add(a, _consts[99]))
	if dw == dD {
		goto V
	}
	aj = b + 8
	bG = 0
	dE = m.G0
	bH = 48
	f = dE - bH
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bG)
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dF)
	Fn11411(m, f+36, f+47)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(aj))) = eh
	m.G0 = f + bH
af:
	bK = 8
	al = b + bK
	ei = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	dG = m.G0
	l = dG - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765884
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 72
	bU = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bU)%64) | base.I64_extend_i32_u(l+bK)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bU)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 19765920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	be = 0
	bf = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	if ae == bf {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91]))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92]))) = c0 + -1
	Fn2197(m, ae)
	a = m.M
	x = ae
ah:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+3836)))
	bj = bi + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ax = x + -8
	*(*int32)(unsafe.Add(a, uint32(bk))) = ax
	bl = x + -4
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | c1&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = be
	*(*int32)(unsafe.Add(a, uint32(x+8))) = be
	bm = bh + 3824
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj))) = ax
	h = x
ai:
	if h == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c4 = Fn2171(m, aG, c3, h)
	a = m.M
	if -1 < c4 {
		goto aj
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = c6 + 88
	af = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = c5
	if af == 0 {
		goto ak
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c8 = *(*int32)(unsafe.Add(a, _consts[98]))
	if c8 == 2 {
		goto al
	}
	c9 = 0
	da = m.G0
	G = da - 16
	m.G0 = G
	bo = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = c9
	bp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 159
	db = *(*int32)(unsafe.Add(a, _consts[98]))
	if db != 2 {
		goto am
	}
	Fn4273(m, bp)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = bo
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dd == dc {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = G + 16
al:
	de = *(*int32)(unsafe.Add(a, _consts[99]))
	if c7 == de {
		goto W
	}
	ag = b + 120
	bq = 0
	df = m.G0
	br = 48
	e = df - br
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bq)
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dg)
	Fn11411(m, e+36, e+47)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ag))) = ed
	m.G0 = e + br
an:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto r
	}
	Fn2144(m, h)
	a = m.M
r:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dh == 0 {
		p = A
		q = B
		r = z
		s = C
		t = y
		u = D
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		goto ao
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if bv == 0 {
		goto ap
	}
	m.T0[bv].(func(*base.Module, int32))(m, ay)
	a = m.M
ap:
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if di == 0 {
		p = A
		q = B
		r = z
		s = C
		t = y
		u = D
		goto b
	}
	Fn12726(m, ay)
	a = m.M
	p = A
	q = B
	r = z
	s = C
	t = y
	u = D
	goto b
y:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+87)))
	if cY&2 != 0 {
		c = n
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
ar:
	ac = Fn12723(m, 8)
	a = m.M
	if ac == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto s
	}
	Fn2144(m, n)
	a = m.M
s:
	p = ac
	q = 1
	r = 19765972
	s = 0
	t = 0
	u = 0
	goto b
z:
	F = b + 80
	X = Fn12722(m, 8)
	a = m.M
	if X != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11406(m, E+4)
	a = m.M
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(X))) = 19765396
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aM)
	goto D
F:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cz != 1 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA != 0 {
		goto m
	}
	aU = b + 64
	goto O
j:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11405(m, k, k+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10203(m, k+8, 17063712, 20103702, 20103736)
	a = m.M
	goto t
I:
	as = ar + -8
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
	if aR <= -1 {
		goto t
	}
	P = as
	goto J
a:
	ab = v
	goto f
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if cI&64 != 0 {
		goto at
	}
	S = o
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+84)))
	if -1 < cK {
		goto d
	}
	if -1 < aW {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if cL&1073741824 == 0 {
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if cM&64 == 0 {
		goto d
	}
	cN = Fn2627(m, S, i)
	a = m.M
	ab = cN
	goto f
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 < 1 {
		v = au
		goto a
	}
	aw = i + 16
	a3 = a2
av:
	cG = *(*int32)(unsafe.Add(a, uint32(aw)))
	cH = Fn4118(m, o, cG)
	a = m.M
	if cH != 0 {
		goto aw
	}
	a4 = a3 + -1
	if a4 == 0 {
		v = au
		goto a
	}
	aw = aw + 4
	a3 = a4
	goto av
aw:
	ab = 1
	goto f
d:
	v = base.B2i32(S == i)
	goto a
at:
	S = a5
	goto au
ax:
	h = bf
	goto ai
ag:
	bg = Fn4220(m, 20187664)
	a = m.M
	if bg == 0 {
		goto ax
	}
	x = bg
	goto ah
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dl == 0 {
		c = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if by == 0 {
		goto az
	}
	m.T0[by].(func(*base.Module, int32))(m, az)
	a = m.M
az:
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if dm == 0 {
		c = h
		goto c
	}
	Fn12726(m, az)
	a = m.M
	c = h
	goto c
ak:
	H = b + 120
	ah = Fn12722(m, 8)
	a = m.M
	if ah != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn11406(m, G+4)
	a = m.M
	goto q
aA:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19765396
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bs)
	goto an
ao:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(dj < dk) {
		Fn8601(m, I)
		a = m.M
		p = A
		q = B
		r = z
		s = C
		t = y
		u = D
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		p = A
		q = B
		r = z
		s = C
		t = y
		u = D
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		p = A
		q = B
		r = z
		s = C
		t = y
		u = D
		goto b
	}
	Fn2144(m, I)
	a = m.M
	p = A
	q = B
	r = z
	s = C
	t = y
	u = D
	goto b
ay:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(dn < do) {
		Fn8601(m, J)
		a = m.M
		c = h
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		c = h
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		c = h
		goto c
	}
	Fn2144(m, J)
	a = m.M
	c = h
	goto c
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = Fn2171(m, dH, l2, l3)
	a = m.M
	if -1 < dI {
		bV = 0
		goto aB
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = dK + 88
	am = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dJ
	if am == 0 {
		goto aC
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dM = *(*int32)(unsafe.Add(a, _consts[98]))
	if dM == 2 {
		goto aD
	}
	dN = 0
	dO = m.G0
	N = dO - 16
	m.G0 = N
	bO = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dN
	bP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b + 159
	dP = *(*int32)(unsafe.Add(a, _consts[98]))
	if dP != 2 {
		goto aE
	}
	Fn4273(m, bP)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = bO
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dR == dQ {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = N + 16
aD:
	dS = *(*int32)(unsafe.Add(a, _consts[99]))
	if dL == dS {
		goto U
	}
	an = b + 80
	bQ = 0
	dT = m.G0
	bR = 48
	g = dT - bR
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bQ)
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dU)
	Fn11411(m, g+36, g+47)
	a = m.M
	em = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = ep
	m.G0 = g + bR
aF:
	ap = b + 80
	eq = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	bV = 1
aB:
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto T
n:
	Fn4147(m, 16960581, 569)
	a = m.M
	aB = -1
	goto o
aa:
	dt = Fn1566(m, c, l2)
	a = m.M
	aB = dt
	goto o
ac:
	bI = 8
	L = b + bI
	ak = Fn12722(m, bI)
	a = m.M
	if ak != 0 {
		goto aG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11406(m, K+4)
	a = m.M
	goto p
aG:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bJ)
	goto af
aC:
	O = b + 80
	ao = Fn12722(m, 8)
	a = m.M
	if ao != 0 {
		goto aH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn11406(m, N+4)
	a = m.M
	goto v
aH:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ao))) = 19765396
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+28)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bS)
	goto aF
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cT, b, s, l, cU, cV, cW, cX, cY, t, bd, n, cZ, aE, be, o int32
	var c0, c1, c2, aF, bf, B, aG, c3, c4, bg, S, bh, C, r, ab, bi int32
	var aH, c5, c6, aI, aJ, aK, bj, bk, bl, bm, bn, aL, bo, ac, bp, D int32
	var c7, c8, aM, aN, aO, bq, br, bs, bt, bu, aP, bv, E, c9, e, bw int32
	var da, db, dc, ad, dd, bx, by, F, de, df, k, bz, dg, dh, di, bA int32
	var ae, dj, bB, aQ, dk, u, bC, dl, bD, dm, G, dn, i, bE, do, dp int32
	var dq, af, dr, bF, bG, ds, aR, ag, dt, du, dv, H, dw, f, bH, dx int32
	var dy, dz, ah, dA, bI, dB, I, aS, bJ, dC, dD, dE, bK, bL, J, dF int32
	var g, bM, dG, dH, dI, ai, dJ, bN, dK, K, aT, bO, dL, dM, dN, bP int32
	var bQ, dO, aj, dP, z, aU, bR, dQ, bS, aV, dR, dS, dT, dU, dV, aW int32
	var bT, bU, dW, L, dX, h, bV, dY, dZ, d0, ak, d1, bW, d2, d3, d4 int32
	var v, d5, d6, d7, w, x, bX, al, d8, c, aX, d9, bY, bZ, ea, p int32
	var b0, b1, eb, b2, ec, am, an, ao, T, ap, b3, b4, aY, aZ, ed, a0 int32
	var b5, ee, U, b6, V, A, N, O, b7, a1, a2, ef, a3, b8, eg, eh int32
	var b9, ei, a4, ca, cb, ej, cc, cd, aq, W, ar, ce, as, cf, at, ek int32
	var el, em, en, a5, a6, eo, ep, a7, eq, q, cg, au, ch, av, X, aw int32
	var ci, cj, ck, a8, er, es, cl, et, eu, Y, cm, P, cn, Q, co, ax int32
	var ay, Z, cp, cq, cr, a9, ev, ew, cs, ex, ey, ez, ct, eA, ba, cu int32
	var cv, eB, cw, az, eC, d, R, eD, j, cx, eE, eF, eG, aA, eH, cy int32
	var eI, eJ, y int32
	var cz, cA, cB, eK, eL, eM, eN, eO, cC, eP, cD, bb, cE, cF, eQ, cG int64
	var cH, eR, eS, eT, eU, eV, cI, cJ, eW, cK, cL, eX, eY, eZ, e0, e1 int64
	var cM, aB, cN, cO, aC, aD, cP, cQ, bc, cR, cS, e2, e3, e4, e5, e6 int64
	var aa int64
	cT = m.G0
	b = cT - 304
	m.G0 = b
	if l2 == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	if l5 == 0 {
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cU
	if l == 1 {
		goto b
	}
	if s == 1 {
		goto b
	}
	if l5 == 1 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cV
	if l == 2 {
		goto b
	}
	if s == 2 {
		goto b
	}
	if l5 == 2 {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cW
	if l == 3 {
		goto b
	}
	if s == 3 {
		goto b
	}
	if l5 == 3 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cX
	if l == 4 {
		goto b
	}
	if s == 4 {
		goto b
	}
d:
	cY = m.G0
	t = cY - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l5
	cz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cz | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cz | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19577828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(s) <= uint32(l) {
		goto x
	}
	bd = b + 8
	Fn8612(m, bd, l1, s)
	a = m.M
	y = bd
e:
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	aa = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 304
	return
w:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if l3 == 0 {
		w = s
		goto g
	}
	n = b + 48
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = b + 272
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = l3
	bf = 4
	B = aE
l:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	c3 = Fn1785(m, aF, b+176, b+184, b+224, aG)
	a = m.M
	if c3 == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4 + -1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bh
	C = Fn3114(m, S, b+224)
	a = m.M
	if C == bh {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if be == 0 {
		goto A
	}
	ab = c2
	bi = be * 12
	aH = 0
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if c5 != r {
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	aI = 0
	if r == aI {
		aL = aI
		goto m
	}
	aJ = c6
	aK = C
	bj = r
D:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bk != bl {
		goto E
	}
	bm = 1
	bn = bj + -1
	if bn != 0 {
		aJ = aJ + bm
		aK = aK + bm
		bj = bn
		goto D
	}
	aL = aI
m:
	if aL == 0 {
		goto F
	}
C:
	bo = bi + -12
	if bo != 0 {
		ab = ab + 12
		bi = bo
		aH = aH + 1
		goto B
	}
A:
	if l == 0 {
		goto G
	}
	ac = c1
	bp = l << 3
	D = 0
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if c7 != r {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	aM = 0
	if r == aM {
		aP = aM
		goto n
	}
	aN = c8
	aO = C
	bq = r
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if br != bs {
		goto K
	}
	bt = 1
	bu = bq + -1
	if bu != 0 {
		aN = aN + bt
		aO = aO + bt
		bq = bu
		goto J
	}
	aP = aM
n:
	if aP == 0 {
		goto L
	}
I:
	bv = bp + -8
	if bv != 0 {
		ac = ac + 8
		bp = bv
		D = D + 1
		goto H
	}
	E = b + 272
	c9 = m.G0
	e = c9 - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bw == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bw
	da = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = da
	cA = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cA | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cA | base.I64_extend_i32_u(e+40)
	Fn8591(m, e+16, 17040216, e+48)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 12
	cB = 32
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(cB)%64) | base.I64_extend_i32_u(e+40)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(cB)%64) | base.I64_extend_i32_u(e+16)
	Fn8591(m, e+28, 17051159, e+48)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if db == 0 {
		goto O
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, dc)
	a = m.M
O:
	ad = Fn12722(m, 12)
	a = m.M
	if ad != 0 {
		goto P
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eI == 0 {
		y = n
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn12726(m, eJ)
	a = m.M
	y = n
	goto e
Q:
	R = b + 48
	eD = m.G0
	j = eD - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cx == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = cx
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = eE
	bc = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = bc | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bc | base.I64_extend_i32_u(j+40)
	Fn8591(m, j+16, 17040216, j+48)
	a = m.M
	cS = bc
S:
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = cS | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(j+16)
	Fn8591(m, j+28, 17051118, j+48)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if eF == 0 {
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, eG)
	a = m.M
T:
	aA = Fn12722(m, 12)
	a = m.M
	if aA != 0 {
		goto U
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(x) <= uint32(w) {
		goto o
	}
	if uint32(l5) < uint32(x) {
		goto V
	}
	bX = 2
	aX = w << (uint(bX) % 32)
W:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4+aX)))
	if d9 == 0 {
		goto X
	}
	bY = aX + 4
	if x<<(uint(bX)%32) == bY {
		goto o
	}
	aX = bY
	goto W
p:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aF = d7
	goto l
Y:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn12726(m, d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = d6
	goto g
Z:
	d4 = m.G0
	v = d4 - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = D
	cM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cM | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cM | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19577796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d2 != 0 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = d3
	goto g
G:
	L = b + 272
	dX = m.G0
	h = dX - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bV == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = bV
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = dY
	cK = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = cK | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cK | base.I64_extend_i32_u(h+40)
	Fn8591(m, h+16, 17040216, h+48)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 12
	cL = 32
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(cL)%64) | base.I64_extend_i32_u(h+40)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(cL)%64) | base.I64_extend_i32_u(h+16)
	Fn8591(m, h+28, 17051159, h+48)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dZ == 0 {
		goto ad
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, d0)
	a = m.M
ad:
	ak = Fn12722(m, 12)
	a = m.M
	if ak != 0 {
		goto ae
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	J = b + 232
	dF = m.G0
	g = dF - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bM == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bM
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = dG
	cI = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = cI | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cI | base.I64_extend_i32_u(g+40)
	Fn8591(m, g+16, 17040216, g+48)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 12
	cJ = 32
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(cJ)%64) | base.I64_extend_i32_u(g+40)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(cJ)%64) | base.I64_extend_i32_u(g+16)
	Fn8591(m, g+28, 17051159, g+48)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dH == 0 {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, dI)
	a = m.M
ai:
	ai = Fn12722(m, 12)
	a = m.M
	if ai != 0 {
		goto aj
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bG = b + 192
	ds = m.G0
	aR = ds - 16
	m.G0 = aR
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto ak
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	du = *(*int32)(unsafe.Add(a, _consts[98]))
	if du == 2 {
		goto al
	}
	Fn8564(m, aR+15)
	a = m.M
al:
	dv = *(*int32)(unsafe.Add(a, _consts[99]))
	if dt == dv {
		goto am
	}
	Fn8565(m, bG, ag)
	a = m.M
an:
	m.G0 = aR + 16
	H = b + 272
	dw = m.G0
	f = dw - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bH == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bH
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dx
	cG = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cG | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cG | base.I64_extend_i32_u(f+40)
	Fn8591(m, f+16, 17040216, f+48)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 12
	cH = 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(cH)%64) | base.I64_extend_i32_u(f+40)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(cH)%64) | base.I64_extend_i32_u(f+16)
	Fn8591(m, f+28, 17051159, f+48)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dy == 0 {
		goto aq
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, dz)
	a = m.M
aq:
	ah = Fn12722(m, 12)
	a = m.M
	if ah != 0 {
		goto ar
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if uint32(D) < uint32(c0) {
		goto af
	}
	if uint32(l5) <= uint32(D) {
		goto Z
	}
	bD = l4 + D<<2
	dm = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bg
	if dm == 0 {
		goto p
	}
	G = b + 48
	dn = m.G0
	i = dn - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bE == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bE
	do = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = do
	bb = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bb | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bb | base.I64_extend_i32_u(i+40)
	Fn8591(m, i+16, 17040216, i+48)
	a = m.M
	cF = bb
at:
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = cF | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(i+16)
	Fn8591(m, i+28, 17051118, i+48)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dp == 0 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, dq)
	a = m.M
au:
	af = Fn12722(m, 12)
	a = m.M
	if af != 0 {
		goto av
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aQ = aH + l
	if uint32(aQ) < uint32(l5) {
		goto aw
	}
	dk = m.G0
	u = dk - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aQ
	cD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cD | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cD | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19577780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if B == 0 {
		goto aa
	}
	by = 48
	F = b + by
	de = *(*int32)(unsafe.Add(a, uint32(b)+164))
	df = m.G0
	k = df - by
	m.G0 = k
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bz == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bz
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = dg
	cC = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = cC | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cC | base.I64_extend_i32_u(k+24)
	Fn8591(m, k, 17040216, k+32)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(k)
	Fn8591(m, k+12, 17052684, k+32)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if dh == 0 {
		goto az
	}
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn12725(m, di)
	a = m.M
az:
	bA = 12
	Fn11451(m, k+bA, de, B)
	a = m.M
	ae = Fn12722(m, bA)
	a = m.M
	if ae != 0 {
		goto aA
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aL = bk - bl
	goto m
K:
	aP = br - bs
	goto n
aB:
	eL = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = eO
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, e+16, 17040219, e+48)
	a = m.M
	goto N
P:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dd
	eK = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(ad))) = eK
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bx)
	m.G0 = e + 64
	goto aB
ax:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, k, 17040219, k+32)
	a = m.M
	goto ay
aA:
	dj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dj
	eP = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eP
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bB)
	m.G0 = k + 48
	goto a
aw:
	bC = l4 + aQ<<2
	dl = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bg
	if dl != 0 {
		goto Q
	}
	goto p
as:
	cE = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = cE | base.I64_extend_i32_u(l1)
	Fn8591(m, i+16, 17040219, i+48)
	a = m.M
	cF = cE
	goto at
av:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dr
	eQ = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(af))) = eQ
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bF)
	m.G0 = i + 64
	goto a
am:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8566(m, bG)
	a = m.M
	goto an
aC:
	eS = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = eV
	dB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dB == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aS == 0 {
		goto aD
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if bJ == 0 {
		goto aE
	}
	m.T0[bJ].(func(*base.Module, int32))(m, aS)
	a = m.M
aE:
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dC == 0 {
		goto a
	}
	Fn12726(m, aS)
	a = m.M
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, f+16, 17040219, f+48)
	a = m.M
	goto ap
ar:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dA
	eR = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(ah))) = eR
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bI)
	m.G0 = f + 64
	goto aC
aD:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(dD < dE) {
		Fn8601(m, I)
		a = m.M
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto a
	}
	Fn2144(m, I)
	a = m.M
	goto a
aF:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dK == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aT == 0 {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if bO == 0 {
		goto aH
	}
	m.T0[bO].(func(*base.Module, int32))(m, aT)
	a = m.M
aH:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if dL != 0 {
		Fn12726(m, aT)
		a = m.M
	}
c:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if B != dO {
		aW = bf
		goto q
	}
	aj = b + 160
	dP = m.G0
	z = dP - 16
	m.G0 = z
	aU = 4
	bR = *(*int32)(unsafe.Add(a, uint32(aj)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bS = bR << 1
	if uint32(aU) < uint32(bS) {
		goto aI
	}
	aV = aU
aJ:
	Fn11339(m, z+aU, bR, dQ, aV, 4, 8)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dR != 1 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, dS, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, g+16, 17040219, g+48)
	a = m.M
	goto ah
aj:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dJ
	eW = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(ai))) = eW
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bN)
	m.G0 = g + 64
	goto aF
aG:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(dM < dN) {
		Fn8601(m, K)
		a = m.M
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto c
	}
	Fn2144(m, K)
	a = m.M
	goto c
q:
	bT = aW + B<<3
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bT))) = C
	bU = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	dW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aF = dW
	bf = aW
	B = bU
	goto l
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aW = dV
	goto q
aI:
	aV = bS
	goto aJ
aK:
	dU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dU
	m.G0 = z + 16
	goto aL
aM:
	eY = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = e1
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, h+16, 17040219, h+48)
	a = m.M
	goto ac
ae:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = d1
	eX = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(ak))) = eX
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bW)
	m.G0 = h + 64
	goto aM
o:
	if uint32(l5) < uint32(l) {
		goto aN
	}
	aC = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = l5 - l
	if uint32(cd) < uint32(aq) {
		goto aO
	}
	W = aq
aP:
	if W == 0 {
		aa = aC
		goto f
	}
	ar = l4 + l<<2
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 1 {
		a6 = 0
		goto aQ
	}
	as = ce + 20
	cf = 0
	at = ar
aR:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(as+-12))))
	if ek == 0 {
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(at)))
	if el == 0 {
		goto r
	}
aS:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if em != 1 {
		goto aT
	}
	en = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if en == 0 {
		goto r
	}
aT:
	a5 = cf + 2
	if W&6 != a5 {
		as = as + 24
		cf = a5
		at = at + 8
		goto aR
	}
	if W&1 == 0 {
		aa = aC
		goto f
	}
	a6 = a5
aQ:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ce+a6*12)+8)))
	if eo != 1 {
		aa = aC
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ar+a6<<2)))
	if ep != 0 {
		aa = aC
		goto f
	}
r:
	a7 = b + 128
	eq = m.G0
	q = eq - 16
	m.G0 = q
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cg) < uint32(aq) {
		goto aU
	}
	au = aq
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = 0
	X = ch + 8
	aw = ar
s:
	if au != av {
		goto aW
	}
	Fn11452(m, a7, l1, 19764908, 7, 4, 0)
	a = m.M
t:
	m.G0 = q + 16
	y = a7
	goto e
V:
	al = 19592268
	d8 = m.G0
	c = d8 - 32
	m.G0 = c
	if uint32(l5) < uint32(w) {
		goto aX
	}
	if uint32(l5) < uint32(x) {
		goto aY
	}
	aB = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(w) <= uint32(x) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	cO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	cN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cN | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bZ = b + 88
	ea = m.G0
	p = ea - 16
	m.G0 = p
	b0 = l5 << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b2 = eb << 3
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	am = l4
	an = ec
	ao = b0
	T = b1
	ap = b2
u:
	if an == 0 {
		goto h
	}
	if ap == 0 {
		goto h
	}
	if ao == 0 {
		goto h
	}
	b3 = ap + -8
	b4 = ao + -4
	aY = T + 8
	aZ = an + -1
	ed = *(*int32)(unsafe.Add(a, uint32(am)))
	a0 = am + 4
	if ed != 0 {
		am = a0
		an = aZ
		ao = b4
		T = aY
		ap = b3
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b5 == 0 {
		am = a0
		an = aZ
		ao = b4
		T = aY
		ap = b3
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = Fn12722(m, 32)
	a = m.M
	if U == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4
	V = aZ
	A = aY
	N = b6
	O = a0
	b7 = U
i:
	if V == 0 {
		goto j
	}
	if A == b1+b2 {
		goto j
	}
	if O == l4+b0 {
		goto j
	}
	a1 = A + 8
	a2 = V + -1
	ef = *(*int32)(unsafe.Add(a, uint32(O)))
	a3 = O + 4
	if ef != 0 {
		V = a2
		A = a1
		O = a3
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b8 == 0 {
		V = a2
		A = a1
		O = a3
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if N != eh {
		a4 = b7
		goto a1
	}
	b9 = 4
	Fn11437(m, p+b9, N, 1, b9, 8)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = ei
a1:
	ca = a4 + N<<3
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ca))) = b8
	cb = N + 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cb
	V = a2
	A = a1
	N = cb
	O = a3
	b7 = a4
	goto i
a2:
	y = b + 88
	goto e
a0:
	Fn8633(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = p + 16
	goto a2
j:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn11452(m, bZ, l1, 19764915, 10, cc, N)
	a = m.M
	if ej == 0 {
		goto k
	}
	Fn12725(m, cc)
	a = m.M
	goto k
h:
	Fn11452(m, bZ, l1, 19764915, 10, 4, 0)
	a = m.M
	goto k
aN:
	az = 19592252
	eC = m.G0
	d = eC - 32
	m.G0 = d
	if uint32(l5) < uint32(l) {
		goto a3
	}
	if uint32(l5) < uint32(l5) {
		goto a4
	}
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l) <= uint32(l5) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	W = cd
	goto aP
aU:
	au = cg
	goto aV
a6:
	Fn8633(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	cl = X + -8
	et = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(cl)))
	Y = Fn12722(m, 32)
	a = m.M
	if Y == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(Y))) = eu
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4
	P = a8
	cn = Y
	Q = cm
a8:
	if uint32(au) < uint32(P) {
		goto a9
	}
	co = au
ba:
	ax = P
	ay = ar + P<<2
	Z = ch + 8 + P*12
v:
	if co == ax {
		goto bb
	}
	cp = ay + 4
	cq = Z + 12
	cr = 1
	a9 = ax + cr
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ev != cr {
		ax = a9
		ay = cp
		Z = cq
		goto v
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ew != 0 {
		ax = a9
		ay = cp
		Z = cq
		goto v
	}
	cs = Z + -8
	ex = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cs)))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q != ez {
		ba = cn
		goto bc
	}
	ct = 4
	Fn11437(m, q+ct, Q, 1, ct, 8)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ba = eA
bc:
	cu = ba + Q<<3
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(cu))) = ey
	cv = Q + 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cv
	P = a9
	cn = ba
	Q = cv
	goto a8
aW:
	ci = aw + 4
	cj = X + 12
	ck = 1
	a8 = av + ck
	er = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if er != ck {
		av = a8
		X = cj
		aw = ci
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(aw)))
	if es != 0 {
		av = a8
		X = cj
		aw = ci
		goto s
	}
	goto a7
bb:
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn11452(m, a7, l1, 19764908, 7, cw, Q)
	a = m.M
	if eB == 0 {
		goto t
	}
	Fn12725(m, cw)
	a = m.M
	goto t
a9:
	co = P
	goto ba
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	cQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cQ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	cP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cP | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cP | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	goto a
R:
	cR = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = cR | base.I64_extend_i32_u(l1)
	Fn8591(m, j+16, 17040219, j+48)
	a = m.M
	cS = cR
	goto S
U:
	eH = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eH
	e2 = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(aA))) = e2
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cy)
	m.G0 = j + 64
	goto bd
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aO, b, aP, aQ, G, aR, aS, aT, aU, aV, i, aW, e, D, H, E int32
	var I, aX, f, aY, aZ, k, J, g, h, F, a0, a1, K, s, a2, a3 int32
	var a4, a5, l, L, N, a6, a7, a8, a9, O, ba, P, d, bb, n, t int32
	var Q, c, R, S, bc, T, bd, U, be, V, W, X, Y, Z, aa, ab int32
	var ac, bf, ad, ae, af, bg, ag, bh, bi, r, ah, ai, o, u, bj, p int32
	var aj, bk, v, bl, bm, bn, w, ak, al, am, an, x, y, ao, ap, aq int32
	var ar, z, as, at, au, av, aw, ax, ay, az, aA, aB, j, aC, aD, A int32
	var B, aE, aF, aG, aH, C, aI, aJ, aK, aL, q, aM int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, aN, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY int64
	aO = m.G0
	b = aO - 160
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aP != 0 {
		goto t
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if aQ&1 == 0 {
		goto u
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 160
	return
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l6)))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = b + 120
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = aR
	D = l2
	H = G * 36
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= I {
		f = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aX
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn8921(m, b+112, aU, aT, b, l5)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 1 {
		goto x
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
d:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	aM = H + -36
	if aM != 0 {
		e = e + 36
		D = q
		H = aM
		goto v
	}
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = af
	B = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ae
	if B == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	if A == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto f
	}
	Fn2144(m, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ad
	if C == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		q = c
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		q = c
		goto b
	}
	Fn2144(m, c)
	a = m.M
	q = c
	goto b
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		q = j
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		q = j
		goto b
	}
	Fn2144(m, f)
	a = m.M
	q = j
	goto b
z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bf != 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	af = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8828(m, b+112, bh+8, b+4, l5)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi != 1 {
		goto B
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
C:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ae
	y = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = af
	if x == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
h:
	if y == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ad
	if z == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ != 1 {
		j = D
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
D:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	F = Fn2167(m, aW, k)
	a = m.M
	if F != 0 {
		c = F
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a1 + 88
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if s == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a3 == 2 {
		goto G
	}
	a4 = 0
	a5 = m.G0
	l = a5 - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = a4
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 159
	a6 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a6 != 2 {
		goto H
	}
	Fn4273(m, N)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = L
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if a8 == a7 {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = l + 16
G:
	a9 = *(*int32)(unsafe.Add(a, _consts[99]))
	if a2 == a9 {
		goto I
	}
	O = 0
	ba = m.G0
	P = 48
	d = ba - P
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(O)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bb)
	Fn11411(m, d+36, d+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bv
	m.G0 = d + P
	bw = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
J:
	c = D
E:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto p
	}
	Fn2144(m, k)
	a = m.M
p:
	if F != 0 {
		goto K
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
k:
	if h == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if g == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
I:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	n = b + 80
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto L
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, l+4)
	a = m.M
	goto o
L:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	T = e + 28
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if bd != 0 {
		goto M
	}
	U = 0
N:
	Fn9152(m, b+8, c, bc, aS, U)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if be != 1 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
	goto k
M:
	U = T
	goto N
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	if h == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	if g == 0 {
		j = c
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		j = c
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		j = c
		goto c
	}
	Fn2144(m, g)
	a = m.M
	j = c
	goto c
B:
	r = b + 112
	if ag&255 == 2 {
		goto O
	}
	ah = ag
P:
	if ah&255 == 1 {
		goto Q
	}
	ai = 0
R:
	o = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = m.G0
	p = bj - 48
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
S:
	bk = Fn1807(m, aV, o, u)
	a = m.M
	if -1 < bk {
		aN = 0
		goto T
	}
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, _consts[98]))
	if bm == 2 {
		goto V
	}
	Fn8564(m, p+47)
	a = m.M
V:
	bn = *(*int32)(unsafe.Add(a, _consts[99]))
	if bl == bn {
		goto W
	}
	Fn8565(m, p+8, v)
	a = m.M
X:
	w = p + 8
	bM = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bP
	aN = 1
T:
	*(*int64)(unsafe.Add(a, uint32(r))) = aN
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto r
	}
	Fn2144(m, u)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto s
	}
	Fn2144(m, o)
	a = m.M
s:
	m.G0 = p + 48
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if bQ != 1 {
		goto y
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	goto C
O:
	ah = bg
	goto P
Q:
	ai = 16
	goto R
W:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8566(m, p+8)
	a = m.M
	goto X
}
func Fn9090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b3, b, c, r, b4, aq, p, q, b5, g, ar, as, b6, b7, at, D int32
	var au, b8, l, b9, ad, av, E, ca, cb, aw, cc, i, cd, ax, d, ay int32
	var ce, cf, az, aA, ae, aB, F, cg, ch, aC, aD, aE, ci, aF, s, cj int32
	var ck, aG, aH, cl, cm, t, cn, co, aI, aJ, aK, G, H, aL, aM, af int32
	var aN, cp, aO, I, J, j, cq, cr, e, aP, cs, ct, aQ, aR, ag, aS int32
	var K, cu, cv, aT, aU, aV, cw, aW, u, cx, cy, aX, aY, cz, cA, v int32
	var cB, cC, aZ, a0, ah, cD, L, cE, n, ai, a1, cF, a2, aj, cG, cH int32
	var cI, cJ, cK, w, cL, h, a3, cM, a4, a5, cN, cO, a6, cP, a7, cQ int32
	var a8, cR, cS, cT, cU, cV, N, cW, cX, cY, cZ, a9, ak, ba, bb, c0 int32
	var c1, bc, O, P, bd, be, bf, bg, bh, bi, bj, Q, R, bk, bl, bm int32
	var bn, bo, bp, bq, al, S, x, k, c2, c3, f, br, c4, c5, bs, bt int32
	var am, bu, T, c6, c7, bv, bw, bx, c8, by, y, c9, da, bz, bA, db int32
	var dc, z, dd, de, bB, bC, an, df, U, dg, o, ao, bD, dh, bE, ap int32
	var di, dj, dk, dl, dm, A, dn, B, V, bF, bG, W, bH, bI, do, X int32
	var Y, bJ, bK, bL, bM, bN, bO, C, Z, bP, bQ, aa, bR, bS, dp, ab int32
	var ac, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	_, _, _ = cq, cX, c2
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if b4 == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ | base.I64_extend_i32_u(b+100)
	Fn8591(m, b+52, 16777635, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	p = l0 + 8
	q = b + 48
	b5 = m.G0
	g = b5 - 32
	m.G0 = g
	ar = Fn8818(m)
	a = m.M
	Fn8799(m, g+4, q)
	a = m.M
	if ar == 2 {
		goto N
	}
	Fn4821(m, ar)
	a = m.M
N:
	as = -1
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	at = b7 + as
	*(*int32)(unsafe.Add(a, _consts[96])) = at
	D = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if D == b6 {
		goto m
	}
	if 0 < at {
		goto O
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
P:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if H == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= aL {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
E:
	if G == 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + 28
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == af {
		al = af
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = 0
	I = aO
	J = aO
Q:
	if r != I {
		goto R
	}
	j = Fn12723(m, 47)
	a = m.M
	if j == 0 {
		goto S
	}
	cq = 0
	ds = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(j)+39)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j))) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967249
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if cr != 0 {
		goto T
	}
	e = b + 48
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP == 2 {
		goto n
	}
	if aP != 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cs == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = ct
V:
	Fn12725(m, aW)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u == 0 {
		goto e
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[96]))
	if cx < cy {
		goto W
	}
	Fn8601(m, u)
	a = m.M
e:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cz < 1 {
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, cA)
	a = m.M
X:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if v == 0 {
		goto f
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[96]))
	if cB < cC {
		goto Y
	}
	Fn8601(m, v)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	B = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if V == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG != 0 {
		goto o
	}
	Fn2144(m, V)
	a = m.M
o:
	W = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if W == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto p
	}
	Fn2144(m, W)
	a = m.M
p:
	do = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if do == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if Y == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto q
	}
	Fn2144(m, Y)
	a = m.M
q:
	if X == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	if bM != 0 {
		goto g
	}
	Fn2144(m, X)
	a = m.M
g:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto a
	}
Z:
	Fn2144(m, c)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = b + 48
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 2 {
		goto r
	}
	if ay != 0 {
		goto ab
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ce == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = cf
ac:
	Fn12725(m, aF)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto h
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[96]))
	if cj < ck {
		goto ad
	}
	Fn8601(m, s)
	a = m.M
h:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cl < 1 {
		goto ae
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, cm)
	a = m.M
ae:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if t == 0 {
		goto i
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[96]))
	if cn < co {
		goto af
	}
	Fn8601(m, t)
	a = m.M
ag:
	goto a
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if b8 != -1 {
		goto ah
	}
	av = as
	b2 = b0
ai:
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if E == 0 {
		goto s
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[96]))
	if ca < cb {
		goto aj
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
	goto m
s:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cc
	dq = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dq
	i = Fn12722(m, 32)
	a = m.M
	if i == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cd
	dr = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = dr
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ax)
	m.G0 = g + 32
	goto aa
al:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	l = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if l != 0 {
		goto am
	}
	b1 = 1
an:
	av = l
	b2 = base.I64_extend_i32_u(l)<<32 | b1
	goto ai
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ad = Fn12722(m, l)
	a = m.M
	if ad == 0 {
		goto al
	}
	if l == 0 {
		goto ao
	}
	base.MemoryCopy(m, ad, b9, l)
ao:
	b1 = base.I64_extend_i32_u(ad)
	goto an
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
	goto s
ak:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA == 0 {
		goto ap
	}
	ae = az
	aB = aA
aq:
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[96]))
	if cg < ch {
		goto ar
	}
	Fn8601(m, F)
	a = m.M
t:
	aE = aB + -1
	if aE != 0 {
		ae = ae + 4
		aB = aE
		goto aq
	}
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ci == 0 {
		goto r
	}
	aF = az
	goto ac
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto t
	}
	Fn2144(m, F)
	a = m.M
	goto t
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
	goto h
i:
	goto ag
af:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
	goto i
b:
	C = b + 16
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if Z == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		goto u
	}
	Fn2144(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aa == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS
	if bS != 0 {
		goto v
	}
	Fn2144(m, aa)
	a = m.M
v:
	dp = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if dp == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ac == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto w
	}
	Fn2144(m, ac)
	a = m.M
w:
	if ab == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
j:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto a
	}
	goto Z
as:
	Fn8571(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if uint32(r) <= uint32(al) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+al<<2+16)))
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = x + 1
	if x == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	if x != 0 {
		goto x
	}
	Fn2144(m, S)
	a = m.M
x:
	k = Fn12723(m, 45)
	a = m.M
	if k == 0 {
		goto as
	}
	c2 = 0
	dH = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(k)+37)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(k))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967251
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if c3 != 0 {
		goto at
	}
	f = b + 48
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 2 {
		goto y
	}
	if br != 0 {
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = c5
av:
	Fn12725(m, by)
	a = m.M
y:
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if y == 0 {
		goto k
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[96]))
	if c9 < da {
		goto aw
	}
	Fn8601(m, y)
	a = m.M
k:
	db = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if db < 1 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, dc)
	a = m.M
ax:
	z = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if z == 0 {
		goto l
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[96]))
	if dd < de {
		goto ay
	}
	Fn8601(m, z)
	a = m.M
az:
	goto d
aA:
	al = bp
	goto G
R:
	h = *(*int32)(unsafe.Add(a, uint32(c+J+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
aB:
	Fn8896(m, b+48, b+16, I)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cM == 0 {
		goto aC
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 == 0 {
		bh = h
		goto H
	}
	goto b
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if ah != cD {
		goto I
	}
	L = l3 + 144
	cE = m.G0
	n = cE - 16
	m.G0 = n
	ai = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a2 = a1 << 1
	if uint32(ai) < uint32(a2) {
		goto aD
	}
	aj = ai
aE:
	Fn8635(m, n+ai, a1, cF, aj, 4, 36)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cG != 1 {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, cH, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto aG
	}
	ag = aQ
	aS = aR
aH:
	K = *(*int32)(unsafe.Add(a, uint32(ag)))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[96]))
	if cu < cv {
		goto aI
	}
	Fn8601(m, K)
	a = m.M
z:
	aV = aS + -1
	if aV != 0 {
		ag = ag + 4
		aS = aV
		goto aH
	}
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 0 {
		goto n
	}
	aW = aQ
	goto V
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	if aU != 0 {
		goto z
	}
	Fn2144(m, K)
	a = m.M
	goto z
W:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
	goto e
f:
	goto d
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = ah + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	w = cK + ah*36
	dy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(w))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dB
	cL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = cL
	goto d
aD:
	aj = a2
	goto aE
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cJ
	m.G0 = n + 16
	goto I
c:
	bp = I + 1
	bq = J + 4
	if aN<<2 != bq {
		I = bp
		J = bq
		goto Q
	}
	goto aA
J:
	Fn2144(m, bo)
	a = m.M
	goto c
aJ:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = a6
	R = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a7
	if R == 0 {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto A
	}
	Fn2144(m, R)
	a = m.M
A:
	if Q == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto c
	}
	bo = Q
	goto J
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj == 0 {
		bo = h
		goto J
	}
	goto c
H:
	Fn2144(m, bh)
	a = m.M
	goto b
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cN != 1 {
		goto aK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cP
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cO
	cQ = *(*int32)(unsafe.Add(a, uint32(cp+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = cQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cR != 1 {
		a9 = a8
		goto aL
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if cS == 3 {
		goto K
	}
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	switch cT {
	default:
	case 2:
		goto aM
	case 3:
		goto K
	}
	cU = 0
	cV = 2
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(cV)
	N = Fn12722(m, 112)
	a = m.M
	if N == cU {
		goto aN
	}
	cW = 32
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	cX = 0
	cY = 3
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(cY)
	*(*int32)(unsafe.Add(a, _consts[117])) = N
K:
	cZ = *(*int32)(unsafe.Add(a, _consts[117]))
	a9 = cZ + 8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	Fn9078(m, b+88, l4, b+48)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb
	if bb != 0 {
		goto L
	}
	Fn2144(m, ak)
	a = m.M
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 == -1 {
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1
	dG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dG
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	O = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = a6
	P = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a7
	if P == bc {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto B
	}
	Fn2144(m, P)
	a = m.M
B:
	if O == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto b
	}
	bh = O
	goto H
aM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	df = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if an != df {
		goto M
	}
	U = l3 + 144
	dg = m.G0
	o = dg - 16
	m.G0 = o
	ao = 4
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bE = bD << 1
	if uint32(ao) < uint32(bE) {
		goto aO
	}
	ap = ao
aP:
	Fn8635(m, o+ao, bD, dh, ap, 4, 36)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if di != 1 {
		goto aQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bt == 0 {
		goto aR
	}
	am = bs
	bu = bt
aS:
	T = *(*int32)(unsafe.Add(a, uint32(am)))
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[96]))
	if c6 < c7 {
		goto aT
	}
	Fn8601(m, T)
	a = m.M
C:
	bx = bu + -1
	if bx != 0 {
		am = am + 4
		bu = bx
		goto aS
	}
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c8 == 0 {
		goto y
	}
	by = bs
	goto av
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bw
	if bw != 0 {
		goto C
	}
	Fn2144(m, T)
	a = m.M
	goto C
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
	goto k
l:
	goto az
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = an + 1
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	A = dm + an*36
	dN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(A))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dQ
	dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dn
	goto d
aO:
	ap = bE
	goto aP
aQ:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dl
	m.G0 = o + 16
	goto M
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aU, b, aV, aW, I, J, aX, aY, aZ, i, a0, r, A, l, B, K int32
	var a1, f, a2, a3, n, L, g, h, C, a4, a5, N, s, a6, a7, a8 int32
	var a9, o, O, P, ba, bb, bc, bd, Q, be, R, d, bf, p, t, S int32
	var c, T, U, bg, V, bh, W, bi, X, Y, Z, aa, ab, ac, ad, ae int32
	var bj, af, ag, ah, bk, bl, ai, aj, ak, al, bm, bn, am, bo, e, bp int32
	var D, an, ao, bq, j, E, ap, aq, br, ar, as, F, G, bs, bt, bu int32
	var bv, bw, H, bx, by, at, au, u, v, av, aw, ax, ay, w, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, bz, x, y, aL, aM int32
	var aN, aO, z, aP, aQ, aR, aS, q, aT int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU int64
	aU = m.G0
	b = aU - 160
	m.G0 = b
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aV != 0 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if aW&1 == 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
v:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 0
	A = 0
w:
	l = J + r
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= K {
		f = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	f = a1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn8921(m, b+112, aZ, aY, b+4, l5)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 1 {
		goto y
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn9002(m, l0, b+8)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aT = r + 36
	if I*36 != aT {
		r = aT
		A = q
		goto w
	}
	goto n
z:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bz)
	x = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ah
	y = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ag
	if y == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	if x == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = af
	if z == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		q = c
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		q = c
		goto b
	}
	Fn2144(m, c)
	a = m.M
	q = c
	goto b
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = k
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = k
		goto b
	}
	Fn2144(m, f)
	a = m.M
	q = k
	goto b
A:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bj != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if ai == 2 {
		goto C
	}
	aj = ai
D:
	if aj&3 == 1 {
		goto E
	}
	ak = 0
F:
	al = J + (ak + r)
	bm = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(al+8)))
	Fn9084(m, b+112, l3, bm, bn)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != -1 {
		au = am
		goto o
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bo == 1 {
		goto v
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(bp-D) {
		H = D
		goto p
	}
	an = 2
	ao = 1
	bq = m.G0
	j = bq - 16
	m.G0 = j
	E = an + D
	if uint32(an) <= uint32(E) {
		goto G
	}
	ap = 0
	Fn8633(m, ap, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a3 != 1 {
		k = A
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	C = Fn2167(m, a0, n)
	a = m.M
	if C != 0 {
		c = C
		goto I
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	N = a5 + 88
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if s == 0 {
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a7 == 2 {
		goto K
	}
	a8 = 0
	a9 = m.G0
	o = a9 - 16
	m.G0 = o
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = a8
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 159
	ba = *(*int32)(unsafe.Add(a, _consts[98]))
	if ba != 2 {
		goto L
	}
	Fn4273(m, P)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bc == bb {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = o + 16
K:
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	if a6 == bd {
		goto M
	}
	Q = 0
	be = m.G0
	R = 48
	d = be - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Q)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bf)
	Fn11411(m, d+36, d+47)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	m.G0 = d + R
	bI = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
N:
	c = A
I:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn9002(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
M:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	p = b + 80
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11406(m, o+4)
	a = m.M
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	V = l + 28
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if bh != 0 {
		goto Q
	}
	W = 0
R:
	Fn9152(m, b+40, c, bg, aX, W)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bi != 1 {
		goto A
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	Fn9002(m, l0, b+112)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
Q:
	W = V
	goto R
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g == 0 {
		k = c
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		k = c
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		k = c
		goto c
	}
	Fn2144(m, g)
	a = m.M
	k = c
	goto c
C:
	aj = bl
	goto D
E:
	ak = 16
	goto F
o:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	u = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ag
	v = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ah
	if u == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto k
	}
	Fn2144(m, u)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto l
	}
	Fn2144(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = af
	if w == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto m
	}
	Fn2144(m, w)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H + 2
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = 8250
	*(*uint16)(unsafe.Add(a, uint32(bx+H))) = uint16(by)
	Fn8997(m, b+112, bk+8, b+8, e, l5)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == -1 {
		goto z
	}
	au = at
	goto o
S:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = bw
	goto p
G:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = 8
	as = aq << 1
	if uint32(E) < uint32(as) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(ar) {
		goto V
	}
	G = F
W:
	Fn8635(m, j+4, aq, br, G, ao, ao)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != 1 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	F = as
	goto U
V:
	G = ar
	goto W
X:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	m.G0 = j + 16
	goto S
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b3, b, c, r, b4, aq, p, q, b5, g, ar, as, b6, b7, at, D int32
	var au, b8, l, b9, ad, av, E, ca, cb, aw, cc, i, cd, ax, d, ay int32
	var ce, cf, az, aA, ae, aB, F, cg, ch, aC, aD, aE, ci, aF, s, cj int32
	var ck, aG, aH, cl, cm, t, cn, co, aI, aJ, aK, G, H, aL, aM, af int32
	var aN, cp, aO, I, J, j, cq, cr, e, aP, cs, ct, aQ, aR, ag, aS int32
	var K, cu, cv, aT, aU, aV, cw, aW, u, cx, cy, aX, aY, cz, cA, v int32
	var cB, cC, aZ, a0, ah, cD, L, cE, n, ai, a1, cF, a2, aj, cG, cH int32
	var cI, cJ, cK, w, cL, h, a3, cM, a4, a5, cN, cO, a6, cP, a7, cQ int32
	var a8, cR, cS, cT, cU, cV, N, cW, cX, cY, cZ, a9, ak, ba, bb, c0 int32
	var c1, bc, O, P, bd, be, bf, bg, bh, bi, bj, Q, R, bk, bl, bm int32
	var bn, bo, bp, bq, al, S, x, k, c2, c3, f, br, c4, c5, bs, bt int32
	var am, bu, T, c6, c7, bv, bw, bx, c8, by, y, c9, da, bz, bA, db int32
	var dc, z, dd, de, bB, bC, an, df, U, dg, o, ao, bD, dh, bE, ap int32
	var di, dj, dk, dl, dm, A, dn, B, V, bF, bG, W, bH, bI, do, X int32
	var Y, bJ, bK, bL, bM, bN, bO, C, Z, bP, bQ, aa, bR, bS, dp, ab int32
	var ac, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	_, _, _ = cq, cX, c2
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if b4 == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ | base.I64_extend_i32_u(b+100)
	Fn8591(m, b+52, 16777635, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	p = l0 + 8
	q = b + 48
	b5 = m.G0
	g = b5 - 32
	m.G0 = g
	ar = Fn8818(m)
	a = m.M
	Fn8799(m, g+4, q)
	a = m.M
	if ar == 2 {
		goto N
	}
	Fn4821(m, ar)
	a = m.M
N:
	as = -1
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	at = b7 + as
	*(*int32)(unsafe.Add(a, _consts[96])) = at
	D = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if D == b6 {
		goto m
	}
	if 0 < at {
		goto O
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
P:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if H == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= aL {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
E:
	if G == 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + 28
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == af {
		al = af
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = 0
	I = aO
	J = aO
Q:
	if r != I {
		goto R
	}
	j = Fn12723(m, 47)
	a = m.M
	if j == 0 {
		goto S
	}
	cq = 0
	ds = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(j)+39)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j))) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967249
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if cr != 0 {
		goto T
	}
	e = b + 48
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP == 2 {
		goto n
	}
	if aP != 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cs == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = ct
V:
	Fn12725(m, aW)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u == 0 {
		goto e
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[96]))
	if cx < cy {
		goto W
	}
	Fn8601(m, u)
	a = m.M
e:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cz < 1 {
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, cA)
	a = m.M
X:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if v == 0 {
		goto f
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[96]))
	if cB < cC {
		goto Y
	}
	Fn8601(m, v)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	B = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if V == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG != 0 {
		goto o
	}
	Fn2144(m, V)
	a = m.M
o:
	W = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if W == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto p
	}
	Fn2144(m, W)
	a = m.M
p:
	do = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if do == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if Y == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto q
	}
	Fn2144(m, Y)
	a = m.M
q:
	if X == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	if bM != 0 {
		goto g
	}
	Fn2144(m, X)
	a = m.M
g:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto a
	}
Z:
	Fn2144(m, c)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = b + 48
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 2 {
		goto r
	}
	if ay != 0 {
		goto ab
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ce == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = cf
ac:
	Fn12725(m, aF)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto h
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[96]))
	if cj < ck {
		goto ad
	}
	Fn8601(m, s)
	a = m.M
h:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cl < 1 {
		goto ae
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, cm)
	a = m.M
ae:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if t == 0 {
		goto i
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[96]))
	if cn < co {
		goto af
	}
	Fn8601(m, t)
	a = m.M
ag:
	goto a
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if b8 != -1 {
		goto ah
	}
	av = as
	b2 = b0
ai:
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if E == 0 {
		goto s
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[96]))
	if ca < cb {
		goto aj
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
	goto m
s:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cc
	dq = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dq
	i = Fn12722(m, 32)
	a = m.M
	if i == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cd
	dr = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = dr
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ax)
	m.G0 = g + 32
	goto aa
al:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	l = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if l != 0 {
		goto am
	}
	b1 = 1
an:
	av = l
	b2 = base.I64_extend_i32_u(l)<<32 | b1
	goto ai
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ad = Fn12722(m, l)
	a = m.M
	if ad == 0 {
		goto al
	}
	if l == 0 {
		goto ao
	}
	base.MemoryCopy(m, ad, b9, l)
ao:
	b1 = base.I64_extend_i32_u(ad)
	goto an
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
	goto s
ak:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA == 0 {
		goto ap
	}
	ae = az
	aB = aA
aq:
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[96]))
	if cg < ch {
		goto ar
	}
	Fn8601(m, F)
	a = m.M
t:
	aE = aB + -1
	if aE != 0 {
		ae = ae + 4
		aB = aE
		goto aq
	}
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ci == 0 {
		goto r
	}
	aF = az
	goto ac
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto t
	}
	Fn2144(m, F)
	a = m.M
	goto t
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
	goto h
i:
	goto ag
af:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
	goto i
b:
	C = b + 16
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if Z == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		goto u
	}
	Fn2144(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aa == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS
	if bS != 0 {
		goto v
	}
	Fn2144(m, aa)
	a = m.M
v:
	dp = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if dp == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ac == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto w
	}
	Fn2144(m, ac)
	a = m.M
w:
	if ab == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
j:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto a
	}
	goto Z
as:
	Fn8571(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if uint32(r) <= uint32(al) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+al<<2+16)))
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = x + 1
	if x == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	if x != 0 {
		goto x
	}
	Fn2144(m, S)
	a = m.M
x:
	k = Fn12723(m, 45)
	a = m.M
	if k == 0 {
		goto as
	}
	c2 = 0
	dH = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(k)+37)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(k))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967251
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if c3 != 0 {
		goto at
	}
	f = b + 48
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 2 {
		goto y
	}
	if br != 0 {
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = c5
av:
	Fn12725(m, by)
	a = m.M
y:
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if y == 0 {
		goto k
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[96]))
	if c9 < da {
		goto aw
	}
	Fn8601(m, y)
	a = m.M
k:
	db = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if db < 1 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, dc)
	a = m.M
ax:
	z = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if z == 0 {
		goto l
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[96]))
	if dd < de {
		goto ay
	}
	Fn8601(m, z)
	a = m.M
az:
	goto d
aA:
	al = bp
	goto G
R:
	h = *(*int32)(unsafe.Add(a, uint32(c+J+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
aB:
	Fn8896(m, b+48, b+16, I)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cM == 0 {
		goto aC
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 == 0 {
		bh = h
		goto H
	}
	goto b
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if ah != cD {
		goto I
	}
	L = l3 + 144
	cE = m.G0
	n = cE - 16
	m.G0 = n
	ai = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a2 = a1 << 1
	if uint32(ai) < uint32(a2) {
		goto aD
	}
	aj = ai
aE:
	Fn8635(m, n+ai, a1, cF, aj, 4, 36)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cG != 1 {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, cH, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto aG
	}
	ag = aQ
	aS = aR
aH:
	K = *(*int32)(unsafe.Add(a, uint32(ag)))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[96]))
	if cu < cv {
		goto aI
	}
	Fn8601(m, K)
	a = m.M
z:
	aV = aS + -1
	if aV != 0 {
		ag = ag + 4
		aS = aV
		goto aH
	}
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 0 {
		goto n
	}
	aW = aQ
	goto V
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	if aU != 0 {
		goto z
	}
	Fn2144(m, K)
	a = m.M
	goto z
W:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
	goto e
f:
	goto d
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = ah + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	w = cK + ah*36
	dy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(w))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dB
	cL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = cL
	goto d
aD:
	aj = a2
	goto aE
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cJ
	m.G0 = n + 16
	goto I
c:
	bp = I + 1
	bq = J + 4
	if aN<<2 != bq {
		I = bp
		J = bq
		goto Q
	}
	goto aA
J:
	Fn2144(m, bo)
	a = m.M
	goto c
aJ:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = a6
	R = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a7
	if R == 0 {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto A
	}
	Fn2144(m, R)
	a = m.M
A:
	if Q == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto c
	}
	bo = Q
	goto J
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj == 0 {
		bo = h
		goto J
	}
	goto c
H:
	Fn2144(m, bh)
	a = m.M
	goto b
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cN != 1 {
		goto aK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cP
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cO
	cQ = *(*int32)(unsafe.Add(a, uint32(cp+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = cQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cR != 1 {
		a9 = a8
		goto aL
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if cS == 3 {
		goto K
	}
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	switch cT {
	default:
	case 2:
		goto aM
	case 3:
		goto K
	}
	cU = 0
	cV = 2
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(cV)
	N = Fn12722(m, 112)
	a = m.M
	if N == cU {
		goto aN
	}
	cW = 32
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	cX = 0
	cY = 3
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(cY)
	*(*int32)(unsafe.Add(a, _consts[117])) = N
K:
	cZ = *(*int32)(unsafe.Add(a, _consts[117]))
	a9 = cZ + 8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	Fn9106(m, b+88, l4, b+48)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb
	if bb != 0 {
		goto L
	}
	Fn2144(m, ak)
	a = m.M
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 == -1 {
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1
	dG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dG
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	O = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = a6
	P = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a7
	if P == bc {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto B
	}
	Fn2144(m, P)
	a = m.M
B:
	if O == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto b
	}
	bh = O
	goto H
aM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	df = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if an != df {
		goto M
	}
	U = l3 + 144
	dg = m.G0
	o = dg - 16
	m.G0 = o
	ao = 4
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bE = bD << 1
	if uint32(ao) < uint32(bE) {
		goto aO
	}
	ap = ao
aP:
	Fn8635(m, o+ao, bD, dh, ap, 4, 36)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if di != 1 {
		goto aQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bt == 0 {
		goto aR
	}
	am = bs
	bu = bt
aS:
	T = *(*int32)(unsafe.Add(a, uint32(am)))
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[96]))
	if c6 < c7 {
		goto aT
	}
	Fn8601(m, T)
	a = m.M
C:
	bx = bu + -1
	if bx != 0 {
		am = am + 4
		bu = bx
		goto aS
	}
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c8 == 0 {
		goto y
	}
	by = bs
	goto av
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bw
	if bw != 0 {
		goto C
	}
	Fn2144(m, T)
	a = m.M
	goto C
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
	goto k
l:
	goto az
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = an + 1
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	A = dm + an*36
	dN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(A))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dQ
	dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dn
	goto d
aO:
	ap = bE
	goto aP
aQ:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dl
	m.G0 = o + 16
	goto M
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aU, b, aV, aW, I, J, aX, aY, aZ, i, a0, r, A, l, B, K int32
	var a1, f, a2, a3, n, L, g, h, C, a4, a5, N, s, a6, a7, a8 int32
	var a9, o, O, P, ba, bb, bc, bd, Q, be, R, d, bf, p, t, S int32
	var c, T, U, bg, V, bh, W, bi, X, Y, Z, aa, ab, ac, ad, ae int32
	var bj, af, ag, ah, bk, bl, ai, aj, ak, al, bm, bn, am, bo, e, bp int32
	var D, an, ao, bq, j, E, ap, aq, br, ar, as, F, G, bs, bt, bu int32
	var bv, bw, H, bx, by, at, au, u, v, av, aw, ax, ay, w, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, bz, x, y, aL, aM int32
	var aN, aO, z, aP, aQ, aR, aS, q, aT int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU int64
	aU = m.G0
	b = aU - 160
	m.G0 = b
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aV != 0 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if aW&1 == 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
v:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 0
	A = 0
w:
	l = J + r
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= K {
		f = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	f = a1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn8921(m, b+112, aZ, aY, b+4, l5)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 1 {
		goto y
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn9002(m, l0, b+8)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aT = r + 36
	if I*36 != aT {
		r = aT
		A = q
		goto w
	}
	goto n
z:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bz)
	x = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ah
	y = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ag
	if y == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	if x == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = af
	if z == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		q = c
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		q = c
		goto b
	}
	Fn2144(m, c)
	a = m.M
	q = c
	goto b
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = k
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = k
		goto b
	}
	Fn2144(m, f)
	a = m.M
	q = k
	goto b
A:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bj != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if ai == 2 {
		goto C
	}
	aj = ai
D:
	if aj&3 == 1 {
		goto E
	}
	ak = 0
F:
	al = J + (ak + r)
	bm = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(al+8)))
	Fn9112(m, b+112, l3, bm, bn)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != -1 {
		au = am
		goto o
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bo == 1 {
		goto v
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(bp-D) {
		H = D
		goto p
	}
	an = 2
	ao = 1
	bq = m.G0
	j = bq - 16
	m.G0 = j
	E = an + D
	if uint32(an) <= uint32(E) {
		goto G
	}
	ap = 0
	Fn8633(m, ap, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a3 != 1 {
		k = A
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	C = Fn2167(m, a0, n)
	a = m.M
	if C != 0 {
		c = C
		goto I
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	N = a5 + 88
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if s == 0 {
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a7 == 2 {
		goto K
	}
	a8 = 0
	a9 = m.G0
	o = a9 - 16
	m.G0 = o
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = a8
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 159
	ba = *(*int32)(unsafe.Add(a, _consts[98]))
	if ba != 2 {
		goto L
	}
	Fn4273(m, P)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bc == bb {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = o + 16
K:
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	if a6 == bd {
		goto M
	}
	Q = 0
	be = m.G0
	R = 48
	d = be - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Q)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bf)
	Fn11411(m, d+36, d+47)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	m.G0 = d + R
	bI = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
N:
	c = A
I:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn9002(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
M:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	p = b + 80
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11406(m, o+4)
	a = m.M
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	V = l + 28
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if bh != 0 {
		goto Q
	}
	W = 0
R:
	Fn9152(m, b+40, c, bg, aX, W)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bi != 1 {
		goto A
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	Fn9002(m, l0, b+112)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
Q:
	W = V
	goto R
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g == 0 {
		k = c
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		k = c
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		k = c
		goto c
	}
	Fn2144(m, g)
	a = m.M
	k = c
	goto c
C:
	aj = bl
	goto D
E:
	ak = 16
	goto F
o:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	u = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ag
	v = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ah
	if u == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto k
	}
	Fn2144(m, u)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto l
	}
	Fn2144(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = af
	if w == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto m
	}
	Fn2144(m, w)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H + 2
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = 8250
	*(*uint16)(unsafe.Add(a, uint32(bx+H))) = uint16(by)
	Fn8998(m, b+112, bk+8, b+8, e, l5)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == -1 {
		goto z
	}
	au = at
	goto o
S:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = bw
	goto p
G:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = 8
	as = aq << 1
	if uint32(E) < uint32(as) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(ar) {
		goto V
	}
	G = F
W:
	Fn8635(m, j+4, aq, br, G, ao, ao)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != 1 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	F = as
	goto U
V:
	G = ar
	goto W
X:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	m.G0 = j + 16
	goto S
}
func Fn10016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bM, bN, b, bO, bP, ak, bQ, bR, q, al, am, bS, bT, bU, bV, an int32
	var B, r, ah, bW, s, ai, bX, bY, bZ, ao, ap, y, b0, aq, ar, b1 int32
	var as, b2, at, au, b3, av, aw, ax, b4, C, ay, az, aA, G, H, I int32
	var t, b5, aB, aC, b6, b7, aD, J, b8, b9, ca, cb, z, aE, aF, cc int32
	var cd, ce, cf, K, aG, cg, aH, h, ch, A, L, aI, N, ci, aJ, aK int32
	var aL, O, aM, aN, l, cj, ck, cl, aO, cm, cn, u, aP, aQ, co, cp int32
	var cq, cr, aR, j, cs, aS, ct, c, aT, P, cu, cv, cw, Q, cx, cy int32
	var cz, R, cA, aU, aV, aW, aX, cB, cC, cD, cE, cF, S, T, cG, cH int32
	var cI, cJ, aY, cK, cL, v, aZ, a0, cM, cN, cO, cP, a1, n, a2, a3 int32
	var cQ, e, a4, U, cR, V, cS, cT, cU, cV, W, cW, cX, a5, a6, a7 int32
	var cY, aj, o, cZ, a8, c0, f, a9, X, c1, Y, c2, c3, c4, c5, Z int32
	var c6, c7, ba, bb, bc, c8, c9, aa, da, db, dc, bd, dd, de, w, be int32
	var bf, df, dg, dh, di, bg, k, dj, bh, dk, d, bi, ab, dl, dm, dn int32
	var ac, do, dp, dq, ad, dr, bj, bk, bl, bm, ds, dt, du, bn, bo, D int32
	var bp, dv, dw, dx, dy, dz, bq, dA, dB, x, br, bs, dC, dD, dE, dF int32
	var bt, p, dG, bu, dH, g, bv, ae, dI, af, dJ, dK, dL, dM, ag, dN int32
	var dO, bw, bx, by, dP, bz, E, bA, bB, i, bC, bD, bE, bF, F, bG int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bH, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bI, bJ, bK, bL int64
	_, _, _, _, _, _ = bM, b3, cj, cH, da, dx
	bM = 0
	bN = m.G0
	b = bN - 272
	m.G0 = b
	dQ = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dQ
	bO = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if bO == 2 {
		an = 20509156
		goto y
	}
	bP = 20509152
	ak = b + 224
	bQ = 0
	bR = m.G0
	q = bR - 32
	m.G0 = q
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bQ
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = al
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bS
	dR = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dR
	bT = *(*int32)(unsafe.Add(a, _consts[119]))
	if bT != 2 {
		goto z
	}
	Fn4273(m, am)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = al
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bV == bU {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = q + 32
	an = 20509156
y:
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ah = b + 224
	bW = m.G0
	s = bW - 16
	m.G0 = s
	ai = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ai == 20193232 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if bX&536870912 != 0 {
		goto h
	}
	bY = Fn2627(m, ai, 20193232)
	a = m.M
	if bY != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	I = -1
m:
	m.G0 = s + 16
	if I < 0 {
		goto A
	}
	if I == 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	Fn9804(m, b+224, b+184, l2, l3)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b5 == 0 {
		goto C
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
a:
	m.G0 = b + 272
	return
z:
	Fn8670(m, bP, q+8)
	a = m.M
	goto l
b:
	Fn9805(m, b, l+8)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	cj = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = d5
	ck = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if ck == 2 {
		aR = 20509204
		goto D
	}
	cl = 20509200
	aO = b + 184
	cm = 0
	cn = m.G0
	u = cn - 32
	m.G0 = u
	aP = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cm
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aP
	co = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = co
	d6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = d6
	cp = *(*int32)(unsafe.Add(a, _consts[121]))
	if cp != 2 {
		goto E
	}
	Fn4273(m, aQ)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aP
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cr == cq {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = u + 32
	aR = 20509204
D:
	j = b + 224
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 0
	ct = m.G0
	c = ct - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	aT = Fn1799(m, r, cs, c+8)
	a = m.M
	if aT < aS {
		goto F
	}
	if aT == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, P)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu == 0 {
		goto H
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = d9
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = cw
	aV = 1
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aU
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto c
	}
	Fn2144(m, P)
	a = m.M
c:
	m.G0 = c + 96
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB == 0 {
		goto J
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eg
	cC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cD
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + -1
	if bF != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, F+8)
	a = m.M
	if F == -1 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bG + -1
	if bG != 1 {
		goto p
	}
	Fn12725(m, F)
	a = m.M
p:
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, J)
	a = m.M
	goto q
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		l = O
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		l = O
		goto b
	}
	Fn2144(m, t)
	a = m.M
	l = O
	goto b
B:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ci == 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 20504176
	Fn9434(m, 20504180, b+224)
	a = m.M
L:
	aJ = *(*int32)(unsafe.Add(a, _consts[123]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK <= -1 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	l = aL
	goto b
A:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = b7 + 88
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6
	if J == 0 {
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b9 == 2 {
		goto N
	}
	ca = 0
	cb = m.G0
	z = cb - 16
	m.G0 = z
	aE = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ca
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 271
	cc = *(*int32)(unsafe.Add(a, _consts[98]))
	if cc != 2 {
		goto O
	}
	Fn4273(m, aF)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aE
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if ce == cd {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = z + 16
N:
	cf = *(*int32)(unsafe.Add(a, _consts[99]))
	if b8 == cf {
		goto K
	}
	K = b + 152
	aG = 0
	cg = m.G0
	aH = 48
	h = cg - aH
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aG)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(ch)
	Fn11411(m, h+36, h+47)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = dZ
	m.G0 = h + aH
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = b + 152
	d0 = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	goto a
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bZ != 20225472 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ao != -1 {
		ax = ao
		goto s
	}
Q:
	ap = Fn2165(m, B)
	a = m.M
	if ap != -1 {
		ax = ap
		goto s
	}
	y = Fn4125(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	if b0 == aq {
		goto R
	}
	Fn4105(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	I = -1
	goto m
s:
	b4 = Fn1781(m, r, B, ax, s+12)
	a = m.M
	if b4 != -3 {
		goto S
	}
	G = 0
	H = -1
j:
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	I = H
	goto m
R:
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ar != 20193232 {
		goto T
	}
	at = 17036955
	au = aq
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	b3 = Fn4103(m, au, at, s)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
	goto i
T:
	b1 = Fn2627(m, ar, 20193232)
	a = m.M
	if b1 != 0 {
		goto V
	}
	as = 17036996
W:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	at = as
	au = b2
	goto U
V:
	as = 17036955
	goto W
S:
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if C == 0 {
		ay = 0
		G = ay
		H = ay
		goto j
	}
	az = 1
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		G = C
		H = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
	G = C
	H = az
	goto j
M:
	A = b + 152
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11406(m, z+4)
	a = m.M
	goto r
X:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aI)
	goto P
E:
	Fn8670(m, cl, u+8)
	a = m.M
	goto n
Y:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	aU = cA
	aV = 0
	goto I
G:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto c
F:
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[98]))
	if cy == 2 {
		goto aa
	}
	Fn8564(m, c+95)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[99]))
	if cx == cz {
		goto Y
	}
	Fn8565(m, c+56, Q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	R = c + 56
	ea = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ed
	goto c
Z:
	Fn8566(m, c+56)
	a = m.M
	goto ab
J:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bH = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH | base.I64_extend_i32_u(int32(19607884))
	Fn8591(m, b+184, 16968084, b+224)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	T = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cH = 0
	eh = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = eh
	cI = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if cI == 2 {
		a1 = 20506260
		goto ac
	}
	cJ = 20506256
	aY = b + 224
	cK = 0
	cL = m.G0
	v = cL - 32
	m.G0 = v
	aZ = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cK
	a0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aZ
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cM
	ei = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ei
	cN = *(*int32)(unsafe.Add(a, _consts[125]))
	if cN != 2 {
		goto ad
	}
	Fn4273(m, a0)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aZ
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cP == cO {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = v + 32
	a1 = 20506260
ac:
	n = b + 224
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = 0
	cQ = m.G0
	e = cQ - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a3
	a4 = Fn1799(m, r, a2, e+44)
	a = m.M
	if a4 < a3 {
		goto ae
	}
	if a4 == 0 {
		goto af
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, U)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cR == 0 {
		goto ag
	}
	ej = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = em
	a5 = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	if a7 != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
d:
	m.G0 = e + 96
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if cY != 1 {
		goto ai
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
aj:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if S == 0 {
		goto o
	}
	Fn12726(m, T)
	a = m.M
	goto o
ad:
	Fn8670(m, cJ, v+8)
	a = m.M
	goto t
ak:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cX)
	a5 = 0
	goto ah
af:
	cW = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cW)
	goto d
ae:
	V = Fn4125(m)
	a = m.M
	if V == 0 {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cT = *(*int32)(unsafe.Add(a, _consts[98]))
	if cT == 2 {
		goto am
	}
	Fn8564(m, e+95)
	a = m.M
am:
	cU = *(*int32)(unsafe.Add(a, _consts[99]))
	if cS == cU {
		goto ak
	}
	Fn8565(m, e+56, V)
	a = m.M
an:
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cV)
	W = e + 56
	en = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eq
	goto d
al:
	Fn8566(m, e+56)
	a = m.M
	goto an
ai:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if l2 == 0 {
		aa = aj
		goto u
	}
	if aj&255 != 2 {
		aa = aj
		goto u
	}
	o = b + 184
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = 0
	c0 = m.G0
	f = c0 - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a8
	a9 = Fn1799(m, cZ, a2, f+44)
	a = m.M
	if a9 < a8 {
		goto ao
	}
	if a9 == 0 {
		goto ap
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, X)
	a = m.M
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c1 == 0 {
		goto aq
	}
	ev = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ey
	ba = 1
ar:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bc
	if bc != 0 {
		goto e
	}
	Fn2144(m, X)
	a = m.M
e:
	m.G0 = f + 96
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if c8 != 0 {
		goto aj
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	aa = c9
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	da = 0
	eD = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eD
	db = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if db == 2 {
		bg = 20509172
		goto as
	}
	dc = 20509168
	bd = b + 184
	dd = 0
	de = m.G0
	w = de - 32
	m.G0 = w
	be = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dd
	bf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = be
	df = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = df
	eE = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eE
	dg = *(*int32)(unsafe.Add(a, _consts[127]))
	if dg != 2 {
		goto at
	}
	Fn4273(m, bf)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = be
	di = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if di == dh {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = w + 32
	bg = 20509172
as:
	k = b + 224
	dj = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = 0
	dk = m.G0
	d = dk - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = Fn1799(m, r, dj, d+8)
	a = m.M
	if bi < bh {
		goto au
	}
	if bi == 0 {
		goto av
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, ab)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl == 0 {
		goto aw
	}
	eF = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = eH
	dm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = dn
	bk = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bj
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm
	if bm != 0 {
		goto f
	}
	Fn2144(m, ab)
	a = m.M
f:
	m.G0 = d + 96
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 1 {
		goto ay
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eO
	dt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = du
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + -1
	if bo != bn {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn9752(m, D+8)
	a = m.M
	if D == -1 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bp + -1
	if bp != 1 {
		goto k
	}
	Fn12725(m, D)
	a = m.M
k:
	if S == 0 {
		goto a
	}
	Fn12726(m, T)
	a = m.M
	goto a
az:
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(c7)
	ba = 0
	goto ar
ap:
	c6 = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(c6)
	goto e
ao:
	Y = Fn4125(m)
	a = m.M
	if Y == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if c3 == 2 {
		goto aB
	}
	Fn8564(m, f+95)
	a = m.M
aB:
	c4 = *(*int32)(unsafe.Add(a, _consts[99]))
	if c2 == c4 {
		goto az
	}
	Fn8565(m, f+56, Y)
	a = m.M
aC:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c5)
	Z = f + 56
	ez = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eC
	goto e
aA:
	Fn8566(m, f+56)
	a = m.M
	goto aC
at:
	Fn8670(m, dc, w+8)
	a = m.M
	goto v
aD:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	bj = dr
	bk = 0
	goto ax
av:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
au:
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto aE
	}
	do = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dp = *(*int32)(unsafe.Add(a, _consts[98]))
	if dp == 2 {
		goto aF
	}
	Fn8564(m, d+95)
	a = m.M
aF:
	dq = *(*int32)(unsafe.Add(a, _consts[99]))
	if do == dq {
		goto aD
	}
	Fn8565(m, d+56, ac)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ad = d + 56
	eI = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eL
	goto f
aE:
	Fn8566(m, d+56)
	a = m.M
	goto aG
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dx = 0
	eP = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = eP
	dy = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if dy == 2 {
		bt = 20509188
		goto aH
	}
	dz = 20509184
	bq = b + 224
	dA = 0
	dB = m.G0
	x = dB - 32
	m.G0 = x
	br = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dA
	bs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = br
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dC
	eQ = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eQ
	dD = *(*int32)(unsafe.Add(a, _consts[129]))
	if dD != 2 {
		goto aI
	}
	Fn4273(m, bs)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = br
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dF == dE {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = x + 32
	bt = 20509188
aH:
	p = b + 104
	dG = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	dH = m.G0
	g = dH - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bu
	bv = Fn1799(m, r, dG, g+44)
	a = m.M
	if bv < bu {
		goto aJ
	}
	if bv == 0 {
		goto aK
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, ae)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dI == 0 {
		goto aL
	}
	eR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eU
	bw = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = by
	if by != 0 {
		goto g
	}
	Fn2144(m, ae)
	a = m.M
g:
	m.G0 = g + 96
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if dP != 1 {
		goto aN
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if S != 0 {
		Fn12726(m, T)
		a = m.M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bz + -1
	if bz != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn9752(m, E+8)
	a = m.M
	if E == -1 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bA + -1
	if bA != 1 {
		goto x
	}
	Fn12725(m, E)
	a = m.M
x:
	goto a
aI:
	Fn8670(m, dz, x+8)
	a = m.M
	goto w
aO:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(dO)
	bw = 0
	goto aM
aK:
	dN = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dN)
	goto g
aJ:
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto aP
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dK = *(*int32)(unsafe.Add(a, _consts[98]))
	if dK == 2 {
		goto aQ
	}
	Fn8564(m, g+95)
	a = m.M
aQ:
	dL = *(*int32)(unsafe.Add(a, _consts[99]))
	if dJ == dL {
		goto aO
	}
	Fn8565(m, g+56, af)
	a = m.M
aR:
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dM)
	ag = g + 56
	eV = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eY
	goto g
aP:
	Fn8566(m, g+56)
	a = m.M
	goto aR
aN:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	i = Fn12723(m, 112)
	a = m.M
	if i == 0 {
		goto aS
	}
	if aa&255 == 2 {
		goto aT
	}
	bC = aa
aU:
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cG
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	if bB&255 == 2 {
		goto aV
	}
	bE = bB
aW:
	*(*uint8)(unsafe.Add(a, uint32(i)+45)) = uint8(bE)
	goto a
aS:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bC = 0
	goto aU
aV:
	bE = bD
	goto aW
}
func Fn10036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bM, bN, b, bO, bP, ak, bQ, bR, q, al, am, bS, bT, bU, bV, an int32
	var B, r, ah, bW, s, ai, bX, bY, bZ, ao, ap, y, b0, aq, ar, b1 int32
	var as, b2, at, au, b3, av, aw, ax, b4, C, ay, az, aA, G, H, I int32
	var t, b5, aB, aC, b6, b7, aD, J, b8, b9, ca, cb, z, aE, aF, cc int32
	var cd, ce, cf, K, aG, cg, aH, h, ch, A, L, aI, N, ci, aJ, aK int32
	var aL, O, aM, aN, l, cj, ck, cl, aO, cm, cn, u, aP, aQ, co, cp int32
	var cq, cr, aR, j, cs, aS, ct, c, aT, P, cu, cv, cw, Q, cx, cy int32
	var cz, R, cA, aU, aV, aW, aX, cB, cC, cD, cE, cF, S, T, cG, cH int32
	var cI, cJ, aY, cK, cL, v, aZ, a0, cM, cN, cO, cP, a1, n, a2, a3 int32
	var cQ, e, a4, U, cR, V, cS, cT, cU, cV, W, cW, cX, a5, a6, a7 int32
	var cY, aj, o, cZ, a8, c0, f, a9, X, c1, Y, c2, c3, c4, c5, Z int32
	var c6, c7, ba, bb, bc, c8, c9, aa, da, db, dc, bd, dd, de, w, be int32
	var bf, df, dg, dh, di, bg, k, dj, bh, dk, d, bi, ab, dl, dm, dn int32
	var ac, do, dp, dq, ad, dr, bj, bk, bl, bm, ds, dt, du, bn, bo, D int32
	var bp, dv, dw, dx, dy, dz, bq, dA, dB, x, br, bs, dC, dD, dE, dF int32
	var bt, p, dG, bu, dH, g, bv, ae, dI, af, dJ, dK, dL, dM, ag, dN int32
	var dO, bw, bx, by, dP, bz, E, bA, bB, i, bC, bD, bE, bF, F, bG int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bH, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bI, bJ, bK, bL int64
	_, _, _, _, _, _ = bM, b3, cj, cH, da, dx
	bM = 0
	bN = m.G0
	b = bN - 272
	m.G0 = b
	dQ = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dQ
	bO = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if bO == 2 {
		an = 20510452
		goto y
	}
	bP = 20510448
	ak = b + 224
	bQ = 0
	bR = m.G0
	q = bR - 32
	m.G0 = q
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bQ
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = al
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bS
	dR = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dR
	bT = *(*int32)(unsafe.Add(a, _consts[131]))
	if bT != 2 {
		goto z
	}
	Fn4273(m, am)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = al
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bV == bU {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = q + 32
	an = 20510452
y:
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ah = b + 224
	bW = m.G0
	s = bW - 16
	m.G0 = s
	ai = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ai == 20193232 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if bX&536870912 != 0 {
		goto h
	}
	bY = Fn2627(m, ai, 20193232)
	a = m.M
	if bY != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	I = -1
m:
	m.G0 = s + 16
	if I < 0 {
		goto A
	}
	if I == 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	Fn9804(m, b+224, b+184, l2, l3)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b5 == 0 {
		goto C
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
a:
	m.G0 = b + 272
	return
z:
	Fn8670(m, bP, q+8)
	a = m.M
	goto l
b:
	Fn9805(m, b, l+8)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	cj = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = d5
	ck = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if ck == 2 {
		aR = 20510500
		goto D
	}
	cl = 20510496
	aO = b + 184
	cm = 0
	cn = m.G0
	u = cn - 32
	m.G0 = u
	aP = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cm
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aP
	co = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = co
	d6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = d6
	cp = *(*int32)(unsafe.Add(a, _consts[133]))
	if cp != 2 {
		goto E
	}
	Fn4273(m, aQ)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aP
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cr == cq {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = u + 32
	aR = 20510500
D:
	j = b + 224
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 0
	ct = m.G0
	c = ct - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	aT = Fn1799(m, r, cs, c+8)
	a = m.M
	if aT < aS {
		goto F
	}
	if aT == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, P)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu == 0 {
		goto H
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = d9
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = cw
	aV = 1
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aU
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto c
	}
	Fn2144(m, P)
	a = m.M
c:
	m.G0 = c + 96
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB == 0 {
		goto J
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eg
	cC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cD
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + -1
	if bF != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, F+8)
	a = m.M
	if F == -1 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bG + -1
	if bG != 1 {
		goto p
	}
	Fn12725(m, F)
	a = m.M
p:
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, J)
	a = m.M
	goto q
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		l = O
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		l = O
		goto b
	}
	Fn2144(m, t)
	a = m.M
	l = O
	goto b
B:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ci == 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 20504176
	Fn9434(m, 20504180, b+224)
	a = m.M
L:
	aJ = *(*int32)(unsafe.Add(a, _consts[123]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK <= -1 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	l = aL
	goto b
A:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = b7 + 88
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6
	if J == 0 {
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b9 == 2 {
		goto N
	}
	ca = 0
	cb = m.G0
	z = cb - 16
	m.G0 = z
	aE = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ca
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 271
	cc = *(*int32)(unsafe.Add(a, _consts[98]))
	if cc != 2 {
		goto O
	}
	Fn4273(m, aF)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aE
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if ce == cd {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = z + 16
N:
	cf = *(*int32)(unsafe.Add(a, _consts[99]))
	if b8 == cf {
		goto K
	}
	K = b + 152
	aG = 0
	cg = m.G0
	aH = 48
	h = cg - aH
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aG)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(ch)
	Fn11411(m, h+36, h+47)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = dZ
	m.G0 = h + aH
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = b + 152
	d0 = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	goto a
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bZ != 20225472 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ao != -1 {
		ax = ao
		goto s
	}
Q:
	ap = Fn2165(m, B)
	a = m.M
	if ap != -1 {
		ax = ap
		goto s
	}
	y = Fn4125(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	if b0 == aq {
		goto R
	}
	Fn4105(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	I = -1
	goto m
s:
	b4 = Fn1781(m, r, B, ax, s+12)
	a = m.M
	if b4 != -3 {
		goto S
	}
	G = 0
	H = -1
j:
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	I = H
	goto m
R:
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ar != 20193232 {
		goto T
	}
	at = 17036955
	au = aq
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	b3 = Fn4103(m, au, at, s)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
	goto i
T:
	b1 = Fn2627(m, ar, 20193232)
	a = m.M
	if b1 != 0 {
		goto V
	}
	as = 17036996
W:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	at = as
	au = b2
	goto U
V:
	as = 17036955
	goto W
S:
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if C == 0 {
		ay = 0
		G = ay
		H = ay
		goto j
	}
	az = 1
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		G = C
		H = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
	G = C
	H = az
	goto j
M:
	A = b + 152
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11406(m, z+4)
	a = m.M
	goto r
X:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aI)
	goto P
E:
	Fn8670(m, cl, u+8)
	a = m.M
	goto n
Y:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	aU = cA
	aV = 0
	goto I
G:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto c
F:
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[98]))
	if cy == 2 {
		goto aa
	}
	Fn8564(m, c+95)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[99]))
	if cx == cz {
		goto Y
	}
	Fn8565(m, c+56, Q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	R = c + 56
	ea = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ed
	goto c
Z:
	Fn8566(m, c+56)
	a = m.M
	goto ab
J:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bH = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH | base.I64_extend_i32_u(int32(19608200))
	Fn8591(m, b+184, 16968084, b+224)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	T = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cH = 0
	eh = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = eh
	cI = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if cI == 2 {
		a1 = 20506260
		goto ac
	}
	cJ = 20506256
	aY = b + 224
	cK = 0
	cL = m.G0
	v = cL - 32
	m.G0 = v
	aZ = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cK
	a0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aZ
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cM
	ei = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ei
	cN = *(*int32)(unsafe.Add(a, _consts[125]))
	if cN != 2 {
		goto ad
	}
	Fn4273(m, a0)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aZ
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cP == cO {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = v + 32
	a1 = 20506260
ac:
	n = b + 224
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = 0
	cQ = m.G0
	e = cQ - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a3
	a4 = Fn1799(m, r, a2, e+44)
	a = m.M
	if a4 < a3 {
		goto ae
	}
	if a4 == 0 {
		goto af
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, U)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cR == 0 {
		goto ag
	}
	ej = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = em
	a5 = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	if a7 != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
d:
	m.G0 = e + 96
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if cY != 1 {
		goto ai
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
aj:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if S == 0 {
		goto o
	}
	Fn12726(m, T)
	a = m.M
	goto o
ad:
	Fn8670(m, cJ, v+8)
	a = m.M
	goto t
ak:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cX)
	a5 = 0
	goto ah
af:
	cW = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cW)
	goto d
ae:
	V = Fn4125(m)
	a = m.M
	if V == 0 {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cT = *(*int32)(unsafe.Add(a, _consts[98]))
	if cT == 2 {
		goto am
	}
	Fn8564(m, e+95)
	a = m.M
am:
	cU = *(*int32)(unsafe.Add(a, _consts[99]))
	if cS == cU {
		goto ak
	}
	Fn8565(m, e+56, V)
	a = m.M
an:
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cV)
	W = e + 56
	en = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eq
	goto d
al:
	Fn8566(m, e+56)
	a = m.M
	goto an
ai:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if l2 == 0 {
		aa = aj
		goto u
	}
	if aj&255 != 2 {
		aa = aj
		goto u
	}
	o = b + 184
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = 0
	c0 = m.G0
	f = c0 - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a8
	a9 = Fn1799(m, cZ, a2, f+44)
	a = m.M
	if a9 < a8 {
		goto ao
	}
	if a9 == 0 {
		goto ap
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, X)
	a = m.M
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c1 == 0 {
		goto aq
	}
	ev = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ey
	ba = 1
ar:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bc
	if bc != 0 {
		goto e
	}
	Fn2144(m, X)
	a = m.M
e:
	m.G0 = f + 96
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if c8 != 0 {
		goto aj
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	aa = c9
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	da = 0
	eD = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eD
	db = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if db == 2 {
		bg = 20510468
		goto as
	}
	dc = 20510464
	bd = b + 184
	dd = 0
	de = m.G0
	w = de - 32
	m.G0 = w
	be = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dd
	bf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = be
	df = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = df
	eE = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eE
	dg = *(*int32)(unsafe.Add(a, _consts[135]))
	if dg != 2 {
		goto at
	}
	Fn4273(m, bf)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = be
	di = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if di == dh {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = w + 32
	bg = 20510468
as:
	k = b + 224
	dj = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = 0
	dk = m.G0
	d = dk - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = Fn1799(m, r, dj, d+8)
	a = m.M
	if bi < bh {
		goto au
	}
	if bi == 0 {
		goto av
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, ab)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl == 0 {
		goto aw
	}
	eF = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = eH
	dm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = dn
	bk = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bj
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm
	if bm != 0 {
		goto f
	}
	Fn2144(m, ab)
	a = m.M
f:
	m.G0 = d + 96
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 1 {
		goto ay
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eO
	dt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = du
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + -1
	if bo != bn {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn9752(m, D+8)
	a = m.M
	if D == -1 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bp + -1
	if bp != 1 {
		goto k
	}
	Fn12725(m, D)
	a = m.M
k:
	if S == 0 {
		goto a
	}
	Fn12726(m, T)
	a = m.M
	goto a
az:
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(c7)
	ba = 0
	goto ar
ap:
	c6 = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(c6)
	goto e
ao:
	Y = Fn4125(m)
	a = m.M
	if Y == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if c3 == 2 {
		goto aB
	}
	Fn8564(m, f+95)
	a = m.M
aB:
	c4 = *(*int32)(unsafe.Add(a, _consts[99]))
	if c2 == c4 {
		goto az
	}
	Fn8565(m, f+56, Y)
	a = m.M
aC:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c5)
	Z = f + 56
	ez = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eC
	goto e
aA:
	Fn8566(m, f+56)
	a = m.M
	goto aC
at:
	Fn8670(m, dc, w+8)
	a = m.M
	goto v
aD:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	bj = dr
	bk = 0
	goto ax
av:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
au:
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto aE
	}
	do = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dp = *(*int32)(unsafe.Add(a, _consts[98]))
	if dp == 2 {
		goto aF
	}
	Fn8564(m, d+95)
	a = m.M
aF:
	dq = *(*int32)(unsafe.Add(a, _consts[99]))
	if do == dq {
		goto aD
	}
	Fn8565(m, d+56, ac)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ad = d + 56
	eI = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eL
	goto f
aE:
	Fn8566(m, d+56)
	a = m.M
	goto aG
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dx = 0
	eP = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = eP
	dy = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if dy == 2 {
		bt = 20510484
		goto aH
	}
	dz = 20510480
	bq = b + 224
	dA = 0
	dB = m.G0
	x = dB - 32
	m.G0 = x
	br = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dA
	bs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = br
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dC
	eQ = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eQ
	dD = *(*int32)(unsafe.Add(a, _consts[137]))
	if dD != 2 {
		goto aI
	}
	Fn4273(m, bs)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = br
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dF == dE {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = x + 32
	bt = 20510484
aH:
	p = b + 104
	dG = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	dH = m.G0
	g = dH - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bu
	bv = Fn1799(m, r, dG, g+44)
	a = m.M
	if bv < bu {
		goto aJ
	}
	if bv == 0 {
		goto aK
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, ae)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dI == 0 {
		goto aL
	}
	eR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eU
	bw = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = by
	if by != 0 {
		goto g
	}
	Fn2144(m, ae)
	a = m.M
g:
	m.G0 = g + 96
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if dP != 1 {
		goto aN
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if S != 0 {
		Fn12726(m, T)
		a = m.M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bz + -1
	if bz != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn9752(m, E+8)
	a = m.M
	if E == -1 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bA + -1
	if bA != 1 {
		goto x
	}
	Fn12725(m, E)
	a = m.M
x:
	goto a
aI:
	Fn8670(m, dz, x+8)
	a = m.M
	goto w
aO:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(dO)
	bw = 0
	goto aM
aK:
	dN = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dN)
	goto g
aJ:
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto aP
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dK = *(*int32)(unsafe.Add(a, _consts[98]))
	if dK == 2 {
		goto aQ
	}
	Fn8564(m, g+95)
	a = m.M
aQ:
	dL = *(*int32)(unsafe.Add(a, _consts[99]))
	if dJ == dL {
		goto aO
	}
	Fn8565(m, g+56, af)
	a = m.M
aR:
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dM)
	ag = g + 56
	eV = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eY
	goto g
aP:
	Fn8566(m, g+56)
	a = m.M
	goto aR
aN:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	i = Fn12723(m, 112)
	a = m.M
	if i == 0 {
		goto aS
	}
	if aa&255 == 2 {
		goto aT
	}
	bC = aa
aU:
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cG
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 48
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	if bB&255 == 2 {
		goto aV
	}
	bE = bB
aW:
	*(*uint8)(unsafe.Add(a, uint32(i)+45)) = uint8(bE)
	goto a
aS:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bC = 0
	goto aU
aV:
	bE = bD
	goto aW
}
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, bI, b, af, j, r, I, bJ, aL, ag, bK, aM, bL, g, i, t int32
	var aN, bM, bN, aO, k, l, n, z, aP, aQ, ah, aR, aS, aT, aU, aV int32
	var aW, aX, bO, aY, aZ, a0, a1, ai, s, a2, bP, bQ, S, J, K, L int32
	var A, T, aj, ak, a3, a4, a5, al, e, am, B, U, c, bR, a6, an int32
	var a7, bS, a8, bT, C, D, a9, o, ao, p, ap, N, bU, ba, aq, bV int32
	var bb, bW, E, F, u, bX, bY, V, bZ, d, h, G, v, O, W, b0 int32
	var bc, bd, X, Y, b1, be, bf, bg, bh, Z, bi, bj, bk, bl, bm, bn int32
	var ar, H, aa, b2, bo, as, P, b3, Q, b4, q, R, b5, bp, at, b6 int32
	var bq, b7, ab, ac, br, f, au, w, av, bs, aw, b8, bt, ad, ax, b9 int32
	var x, ay, bu, bv, ca, bw, bx, az, aA, cb, cc, cd, ce, aB, cf, aC int32
	var by, bz, aD, cg, bA, ae, aE, ch, y, aF, bB, bC, ci, bD, bE, aG int32
	var aH, cj, ck, cl, cm, aI, cn, aJ, bF, bG, bH int32
	var co, cp int64
	aK = 0
	bI = m.G0
	b = bI - 48
	m.G0 = b
	af = l1 + l2
	if l2 != 0 {
		goto y
	}
	k = l1
	l = aK
	n = 0
b:
	if k == af {
		S = l
		J = n
		goto i
	}
	z = af
z:
	aP = -1
	aQ = z + aP
	ah = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if aP < ah {
		ai = aQ
		s = ah
		goto A
	}
	aR = z + -2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = base.I32_extend8_s(aS)
	if aT < -64 {
		goto B
	}
	a0 = aR
	a1 = aS & 31
C:
	ai = a0
	s = a1<<6 | ah&63
A:
	if uint32(s+-9) < 5 {
		goto e
	}
	if s == 32 {
		goto e
	}
	if uint32(s) < 133 {
		goto c
	}
	a2 = int32(uint32(s) >> 8)
	switch a2 + -22 {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto E
	case 26:
		goto F
	default:
	}
	if a2 != 0 {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[138]))))
	if bQ&1 == 0 {
		goto c
	}
e:
	if k != ai {
		z = ai
		goto z
	}
	S = l
	J = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S - J
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + J
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K == 0 {
		goto f
	}
	L = K + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T != 43 {
		goto G
	}
	if L == 0 {
		goto f
	}
	aj = A + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 45 {
		goto H
	}
	al = L
	e = L
	am = aj
	B = ak
	U = base.B2i32(ak&255 == 45)
	c = aj
s:
	if -1 < base.I32_extend8_s(B) {
		goto I
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a6 = bR & 63
	an = B & 31
	a7 = B & 255
	if 223 < uint32(a7) {
		goto J
	}
	C = c + 2
	D = an<<6 | a6
j:
	if D != 48 {
		goto K
	}
	a9 = am + al
	if C == a9 {
		goto L
	}
	ao = C
	ap = C - c
	o = ao
	p = ap
M:
	N = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if N <= -1 {
		goto N
	}
	E = o + 1
	F = N & 255
k:
	switch F + -45 {
	case 0:
		goto t
	case 1:
		goto O
	case 2:
		goto u
	case 3:
		goto P
	default:
	}
	if F != 95 {
		goto u
	}
P:
	if E != a9 {
		ao = E
		ap = p - o + E
		o = ao
		p = ap
		goto M
	}
L:
	V = e + -1
	if V == 0 {
		goto Q
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(c+V))))
	if bZ < -64 {
		goto R
	}
Q:
	d = 1
	h = c + V
h:
	G = 0
S:
	v = h + G
	O = d - G
	if 7 < uint32(O) {
		goto T
	}
	if d == G {
		f = d
		goto d
	}
	W = 0
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+W))))
	if b0 == 46 {
		as = W
		goto l
	}
	bc = W + 1
	if O != bc {
		W = bc
		goto U
	}
	f = d
d:
	Fn10201(m, b+12, h, f)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == -1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
a:
	m.G0 = b + 48
	return
y:
	j = l1
	r = aK
X:
	I = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if I <= -1 {
		goto Y
	}
	g = j + 1
	i = I & 255
m:
	t = g - j + r
	if uint32(i+-9) < 5 {
		goto g
	}
	if i == 32 {
		goto g
	}
	if uint32(i) < 133 {
		k = g
		l = t
		n = r
		goto b
	}
	aN = int32(uint32(i) >> 8)
	switch aN + -22 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		k = g
		l = t
		n = r
		goto b
	case 10:
		goto aa
	case 26:
		goto ab
	default:
	}
	if aN != 0 {
		k = g
		l = t
		n = r
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[138]))))
	if bM&1 == 0 {
		k = g
		l = t
		n = r
		goto b
	}
g:
	if g != af {
		j = g
		r = t
		goto X
	}
	aO = 0
	S = aO
	J = aO
	goto i
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aL = bJ & 63
	ag = I & 31
	if !(4294967263 < uint32(I)) {
		g = j + 2
		i = ag<<6 | aL
		goto m
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aM = aL<<6 | bK&63
	if !(4294967280 <= uint32(I)) {
		g = j + 3
		i = aM | ag<<12
		goto m
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	g = j + 4
	i = aM<<6 | bL&63 | ag<<18&1835008
	goto m
aa:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[138]))))
	if bN&2 == 0 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
ab:
	if i != 12288 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
Z:
	if i != 5760 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
ac:
	S = l - k + z
	J = n
	goto i
B:
	aU = z + -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aW = base.I32_extend8_s(aV)
	if aW < -64 {
		goto ad
	}
	aY = aU
	aZ = aV & 15
ae:
	a0 = aY
	a1 = aZ<<6 | aT&63
	goto C
ad:
	aX = z + -4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = aX
	aZ = bO&7<<6 | aW&63
	goto ae
c:
	goto ac
E:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[138]))))
	if bP&2 != 0 {
		goto e
	}
	goto c
F:
	if s == 12288 {
		goto e
	}
	goto c
D:
	if s == 5760 {
		goto e
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
G:
	a3 = base.B2i32(T&255 == 45)
	if T&255 == 45 {
		goto af
	}
	al = K
	e = K
	am = A
	B = T
	U = a3
	c = A
	goto s
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
af:
	if L == 0 {
		goto f
	}
	a4 = A + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	switch a5 + -43 {
	case 0, 2:
	default:
		al = K
		e = L
		am = A
		B = a5
		U = a3
		c = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
J:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a8 = a6<<6 | bS&63
	if 240 <= uint32(a7) {
		goto ag
	}
	C = c + 3
	D = a8 | an<<12
	goto j
I:
	C = c + 1
	D = B & 255
	goto j
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	C = c + 4
	D = a8<<6 | bT&63 | an<<18&1835008
	goto j
K:
	if D == 45 {
		d = e
		h = c
		goto h
	}
	if 9 <= uint32(D+-49) {
		goto f
	}
	d = e
	h = c
	goto h
t:
	if p == 0 {
		goto n
	}
	if uint32(p) < uint32(e) {
		goto ah
	}
	if e == p {
		goto n
	}
ai:
	Fn11158(m, c, e, p, e, 19599404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11158(m, c, e, u, e, 19599388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(F+-49) < 9 {
		goto t
	}
	goto f
O:
	u = p + -1
	if u == 0 {
		goto o
	}
	if uint32(u) < uint32(e) {
		goto aj
	}
	if e == u {
		goto o
	}
	goto v
N:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	ba = bU & 63
	aq = N & 31
	if !(4294967263 < uint32(N)) {
		E = o + 2
		F = aq<<6 | ba
		goto k
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bb = ba<<6 | bV&63
	if !(4294967280 <= uint32(N)) {
		E = o + 3
		F = bb | aq<<12
		goto k
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	E = o + 4
	F = bb<<6 | bW&63 | aq<<18&1835008
	goto k
o:
	d = e - u
	h = c + u
	goto h
aj:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(c+u))))
	if bX < -64 {
		goto v
	}
	goto o
n:
	d = e - p
	h = c + p
	goto h
ah:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(c+p))))
	if bY < -64 {
		goto ai
	}
	goto n
R:
	Fn11158(m, c, e, V, e, 19599372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	f = d
	goto d
l:
	P = as + G
	if uint32(d) <= uint32(P) {
		goto w
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
	if b3 != 46 {
		goto w
	}
	Q = P + 1
	if uint32(d) <= uint32(Q) {
		goto al
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(h+Q))))
	if b4 < -64 {
		goto am
	}
al:
	if d != Q {
		goto an
	}
	f = d
	goto d
T:
	bd = (v + 3) & -4
	if bd == v {
		goto ao
	}
	X = bd - v
	Y = 0
ap:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+Y))))
	if b1 == 46 {
		as = Y
		goto l
	}
	be = Y + 1
	if X != be {
		Y = be
		goto ap
	}
	bf = O + -8
	if uint32(bf) < uint32(X) {
		H = X
		goto x
	}
	bg = X
	bh = bf
aq:
	Z = bg
ar:
	bi = 16843008
	bj = v + Z
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = 774778414
	bm = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	bn = -2139062144
	if (bi-(bk^bl)|bk)&(bi-(bm^bl)|bm)&bn != bn {
		H = Z
		goto x
	}
	ar = Z + 8
	if uint32(ar) <= uint32(bh) {
		Z = ar
		goto ar
	}
	H = ar
x:
	if O == H {
		f = d
		goto d
	}
	aa = 0
as:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+H+aa))))
	if b2 == 46 {
		goto at
	}
	bo = aa + 1
	if d-H-G != bo {
		aa = bo
		goto as
	}
	f = d
	goto d
ao:
	bg = 0
	bh = O + -8
	goto aq
at:
	as = aa + H
	goto l
w:
	br = P + 1
	if uint32(br) <= uint32(d) {
		G = br
		goto S
	}
	goto ak
an:
	q = h + Q
au:
	if q != h+d {
		goto av
	}
	f = P
	goto d
am:
	Fn11158(m, h, d, Q, d, 19599352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	R = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if R <= -1 {
		goto aw
	}
	ab = q + 1
	ac = R & 255
p:
	if ac != 48 {
		f = d
		goto d
	}
	q = ab
	goto au
aw:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bp = b5 & 63
	at = R & 31
	if !(4294967263 < uint32(R)) {
		ab = q + 2
		ac = at<<6 | bp
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bq = bp<<6 | b6&63
	if !(4294967280 <= uint32(R)) {
		ab = q + 3
		ac = bq | at<<12
		goto p
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ab = q + 4
	ac = bq<<6 | b7&63 | at<<18&1835008
	goto p
ax:
	bH = 1
	Fn8571(m, bH, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
az:
	bG = 1
	Fn8571(m, bG, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l2 == f {
		goto ay
	}
	if U != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
W:
	bs = 1
	aw = Fn12723(m, bs)
	a = m.M
	if aw == 0 {
		goto az
	}
	b8 = 45
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(b8)
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	if w == 0 {
		aC = bs
		goto q
	}
	ad = b + 24
	ax = 1
	b9 = m.G0
	x = b9 - 16
	m.G0 = x
	ay = w + ax
	if uint32(w) <= uint32(ay) {
		goto aB
	}
	bu = 0
	Fn8633(m, bu, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	co = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	by = aC + w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by
	if au == 0 {
		goto a
	}
	Fn12726(m, av)
	a = m.M
	goto a
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		aC = aB
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, cf+aB, av, w)
	aC = aB
	goto q
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bw = 8
	bx = bv << 1
	if uint32(ay) < uint32(bx) {
		goto aD
	}
	az = ay
aE:
	if uint32(az) < uint32(bw) {
		goto aF
	}
	aA = az
aG:
	Fn8635(m, x+4, bv, ca, aA, ax, ax)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cb != 1 {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	az = bx
	goto aE
aF:
	aA = bw
	goto aG
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ce
	m.G0 = x + 16
	goto aC
aA:
	bz = 1
	aD = Fn12723(m, bz)
	a = m.M
	if aD == 0 {
		goto ax
	}
	cg = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cg)
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	if f == 0 {
		aJ = bz
		goto r
	}
	ae = b + 36
	aE = 1
	ch = m.G0
	y = ch - 16
	m.G0 = y
	aF = f + aE
	if uint32(f) <= uint32(aF) {
		goto aI
	}
	bB = 0
	Fn8633(m, bB, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
	bF = aJ + f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	goto a
aJ:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f == 0 {
		aJ = aI
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, cn+aI, h, f)
	aJ = aI
	goto r
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bD = 8
	bE = bC << 1
	if uint32(aF) < uint32(bE) {
		goto aK
	}
	aG = aF
aL:
	if uint32(aG) < uint32(bD) {
		goto aM
	}
	aH = aG
aN:
	Fn8635(m, y+4, bC, ci, aH, aE, aE)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cj != 1 {
		goto aO
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aG = bE
	goto aL
aM:
	aH = bD
	goto aN
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cm
	m.G0 = y + 16
	goto aJ
}
func Fn10205(m *base.Module, l0 int64) int32 {
	a := m.M
	var he, hf, q, W, aj, i, B, a8, ak, a9, H, hg, X, hh, hi, ba int32
	var bb, bc, I, bd, al, be, J, hj, hk, hl, aD, bf, bg, bh, K, x int32
	var hm, hn, Y, aE, aF, bi, bj, bk, bl, bm, aG, aH, bn, bo, bp, bq int32
	var e, r, ho, f, br, bs, aI, bt, bu, s, bv, bw, aJ, t, Z, C int32
	var bx, aK, by, aL, aM, bz, bA, hp, am, bB, aN, bC, bD, hq, bE, hr int32
	var D, hs, bF, b, aO, aP, bG, aQ, bH, bI, bJ, bK, bL, y, aR, ht int32
	var bM, aS, bN, g, u, hu, h, bO, bP, aT, bQ, bR, v, bS, bT, aU int32
	var w, aa, E, aV, ab, aW, bU, aX, bV, bW, hv, ac, bX, hw, bY, aY int32
	var bZ, b0, an int32
	var hx, hy, b1, hz, aZ, hA, b2, b3, ao, j, hB, a0, hC, hD, b4, hE int64
	var b5, hF, hG, L, b6, b7, b8, b9, ca, cb, hH, cc, c, cd, hI, ce int64
	var cf, k, cg, ch, ci, hJ, cj, ck, hK, cl, cm, cn, co, cp, hL, cq int64
	var cr, hM, cs, ct, cu, cv, cw, hN, cx, cy, hO, cz, cA, cB, cC, cD int64
	var hP, cE, cF, hQ, cG, cH, cI, cJ, cK, hR, cL, cM, hS, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, ad, cW, cX, cY, cZ, hT, c0, l, c1, hU int64
	var c2, c3, F, c4, c5, c6, hV, c7, c8, hW, c9, da, db, dc, dd, hX int64
	var de, df, hY, dg, dh, di, dj, dk, hZ, dl, dm, h0, dn, do, dp, dq int64
	var dr, ds, dt, z, h1, du, N, dv, h2, dw, dx, ap, dy, dz, dA, h3 int64
	var dB, dC, h4, dD, dE, dF, dG, dH, h5, dI, O, dJ, h6, dK, dL, aq int64
	var dM, dN, dO, h7, dP, dQ, h8, dR, dS, dT, dU, dV, h9, dW, P, dX int64
	var ia, dY, dZ, ar, d0, d1, d2, ib, d3, d4, ic, d5, d6, d7, d8, d9 int64
	var id, ea, Q, eb, ie, ec, ed, as, ee, ef, ig, eg, eh, ih, ei, ej int64
	var ek, el, at, au, av, ii, ij, ik, il, im, in, io, ae, af, a1, em int64
	var en, eo, ep, eq, a2, er, a3, es, et, eu, ev, ew, ip, ex, iq, ey int64
	var ez, ir, is, eA, eB, eC, eD, eE, eF, eG, it, n, iu, a4, iv, iw int64
	var eH, ix, eI, iy, iz, R, eJ, eK, eL, eM, eN, eO, iA, eP, d, eQ int64
	var iB, eR, eS, o, eT, eU, eV, iC, eW, eX, iD, eY, eZ, e0, e1, e2 int64
	var iE, e3, e4, iF, e5, e6, e7, e8, e9, iG, fa, fb, iH, fc, fd, fe int64
	var ff, fg, iI, fh, fi, iJ, fj, fk, fl, fm, fn, iK, fo, fp, iL, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, ag, fz, fA, fB, fC, iM, fD, p int64
	var fE, iN, fF, fG, G, fH, fI, fJ, iO, fK, fL, iP, fM, fN, fO, fP int64
	var fQ, iQ, fR, fS, iR, fT, fU, fV, fW, fX, iS, fY, fZ, iT, f0, f1 int64
	var f2, f3, f4, f5, f6, A, iU, f7, S, f8, iV, f9, ga, aw, gb, gc int64
	var gd, iW, ge, gf, iX, gg, gh, gi, gj, gk, iY, gl, T, gm, iZ, gn int64
	var gp, ax, gq, gr, gs, i0, gt, gu, i1, gv, gw, gx, gy, gz, i2, gA int64
	var U, gB, i3, gC, gD, ay, gE, gF, gG, i4, gH, gI, i5, gJ, gK, gL int64
	var gM, gN, i6, gO, V, gP, i7, gQ, gR, az, gS, gT, i8, gU, gV, i9 int64
	var gW, gX, gY, gZ, aA, aB, aC, ja, jb, jc, jd, je, jf, jg, ah, ai int64
	var a5, g0, g1, g2, g3, g4, a6, g5, a7, g6, g7, g8, g9, ha, jh, hb int64
	var ji, hc, hd, jj, jk, jl, jm int64
	_, _, _ = hh, ho, hu
	he = 0
	hf = m.G0
	q = hf - 16
	m.G0 = q
	W = *(*int32)(unsafe.Add(a, _consts[139]))
	aj = W + 1
	if aj == he {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[140]))
	B = i + 1
	a8 = int32(uint32(B) >> 3)
	if uint32(i) < 8 {
		goto l
	}
	ak = a8 * 7
m:
	if uint32(aj) <= uint32(int32(uint32(ak)>>1)) {
		goto n
	}
	a9 = ak + 1
	if uint32(a9) < uint32(aj) {
		goto o
	}
	H = a9
p:
	hg = m.G0
	X = hg - 16
	m.G0 = X
	if H != 0 {
		goto q
	}
	hh = 0
	hx = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(q))) = hy
r:
	m.G0 = X + 16
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x == 0 {
		an = K
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hn = 0
	Y = *(*int32)(unsafe.Add(a, _consts[143]))
	if W == hn {
		goto s
	}
	hz = *(*int64)(unsafe.Add(a, uint32(Y)))
	aE = 0
	aF = Y
	aZ = (hz ^ -1) & -9187201950435737472
	bi = W
t:
	if aZ != 0 {
		aH = aE
		bn = aF
		ao = aZ
		goto u
	}
	bj = aE
	bk = aF
v:
	bl = 8
	bm = bj + bl
	aG = bk + bl
	hA = *(*int64)(unsafe.Add(a, uint32(aG)))
	b2 = -9187201950435737472
	b3 = hA & b2
	if b3 == b2 {
		bj = bm
		bk = aG
		goto v
	}
	aH = bm
	bn = aG
	ao = b3 ^ -9187201950435737472
u:
	bo = 3
	bp = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ao)))>>(uint(bo)%32)) + aH
	bq = *(*int32)(unsafe.Add(a, uint32(Y-bp<<(uint(bo)%32)+-8)))
	e = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	j = base.I64_rotr(l0, base.I64_extend_i32_u(e))
	r = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if uint32(e) < 17 {
		goto w
	}
	ho = 20539552
	hB = *(*int64)(unsafe.Add(a, _consts[144]))
	a0 = hB + j
	if 128 < uint32(e) {
		goto x
	}
	hC = *(*int64)(unsafe.Add(a, _consts[145]))
	t = r
	Z = e
	ds = j
	dt = a0
	z = hC
y:
	C = t + Z
	h1 = *(*int64)(unsafe.Add(a, uint32(C+-8)))
	du = h1 ^ z
	N = 32
	dv = int64(uint64(du) >> (uint(N) % 64))
	h2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dw = h2 ^ dt
	dx = int64(uint64(dw) >> (uint(N) % 64))
	ap = 4294967295
	dy = du & ap
	dz = dw & ap
	dA = dv*dx ^ dy*dz ^ base.I64_rotl(dy*dx^dv*dz, N)
	h3 = *(*int64)(unsafe.Add(a, uint32(C+-16)))
	dB = z ^ h3
	dC = int64(uint64(dB) >> (uint(N) % 64))
	h4 = *(*int64)(unsafe.Add(a, uint32(t)))
	dD = h4 ^ ds
	dE = int64(uint64(dD) >> (uint(N) % 64))
	dF = dB & ap
	dG = dD & ap
	dH = dC*dE ^ dF*dG ^ base.I64_rotl(dF*dE^dC*dG, N)
	if uint32(Z) <= 31 {
		at = dH
		au = dA
		goto c
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(C+-24)))
	dI = h5 ^ z
	O = 32
	dJ = int64(uint64(dI) >> (uint(O) % 64))
	h6 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	dK = h6 ^ dA
	dL = int64(uint64(dK) >> (uint(O) % 64))
	aq = 4294967295
	dM = dI & aq
	dN = dK & aq
	dO = dJ*dL ^ dM*dN ^ base.I64_rotl(dM*dL^dJ*dN, O)
	h7 = *(*int64)(unsafe.Add(a, uint32(C+-32)))
	dP = h7 ^ z
	dQ = int64(uint64(dP) >> (uint(O) % 64))
	h8 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	dR = h8 ^ dH
	dS = int64(uint64(dR) >> (uint(O) % 64))
	dT = dP & aq
	dU = dR & aq
	dV = dQ*dS ^ dT*dU ^ base.I64_rotl(dT*dS^dQ*dU, O)
	if uint32(Z) < 64 {
		at = dV
		au = dO
		goto c
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(C+-40)))
	dW = h9 ^ z
	P = 32
	dX = int64(uint64(dW) >> (uint(P) % 64))
	ia = *(*int64)(unsafe.Add(a, uint32(t)+40))
	dY = ia ^ dO
	dZ = int64(uint64(dY) >> (uint(P) % 64))
	ar = 4294967295
	d0 = dW & ar
	d1 = dY & ar
	d2 = dX*dZ ^ d0*d1 ^ base.I64_rotl(d0*dZ^dX*d1, P)
	ib = *(*int64)(unsafe.Add(a, uint32(C+-48)))
	d3 = ib ^ z
	d4 = int64(uint64(d3) >> (uint(P) % 64))
	ic = *(*int64)(unsafe.Add(a, uint32(t)+32))
	d5 = ic ^ dV
	d6 = int64(uint64(d5) >> (uint(P) % 64))
	d7 = d3 & ar
	d8 = d5 & ar
	d9 = d4*d6 ^ d7*d8 ^ base.I64_rotl(d7*d6^d4*d8, P)
	if uint32(Z) < 96 {
		at = d9
		au = d2
		goto c
	}
	id = *(*int64)(unsafe.Add(a, uint32(C+-56)))
	ea = id ^ z
	Q = 32
	eb = int64(uint64(ea) >> (uint(Q) % 64))
	ie = *(*int64)(unsafe.Add(a, uint32(t)+56))
	ec = ie ^ d2
	ed = int64(uint64(ec) >> (uint(Q) % 64))
	as = 4294967295
	ee = ea & as
	ef = ec & as
	ig = *(*int64)(unsafe.Add(a, uint32(C+-64)))
	eg = ig ^ z
	eh = int64(uint64(eg) >> (uint(Q) % 64))
	ih = *(*int64)(unsafe.Add(a, uint32(t)+48))
	ei = ih ^ d9
	ej = int64(uint64(ei) >> (uint(Q) % 64))
	ek = eg & as
	el = ei & as
	at = eh*ej ^ ek*el ^ base.I64_rotl(ek*ej^eh*el, Q)
	au = eb*ed ^ ee*ef ^ base.I64_rotl(ee*ed^eb*ef, Q)
c:
	a2 = at ^ au
z:
	er = *(*int64)(unsafe.Add(a, _consts[145]))
	a3 = 32
	es = int64(uint64(er) >> (uint(a3) % 64))
	et = int64(uint64(a2) >> (uint(a3) % 64))
	eu = 4294967295
	ev = er & eu
	ew = a2&eu ^ 255
	bx = base.I32_wrap_i64(es*et ^ ev*ew ^ int64(uint64(ev*et^es*ew)>>(uint(a3)%64)))
	aK = K & bx
	ip = *(*int64)(unsafe.Add(a, uint32(x+aK)))
	ex = ip & -9187201950435737472
	if ex != 0 {
		bz = aK
		ez = ex
		goto A
	}
	by = aK
	aL = 8
B:
	aM = (by + aL) & K
	iq = *(*int64)(unsafe.Add(a, uint32(x+aM)))
	ey = iq & -9187201950435737472
	if ey == 0 {
		by = aM
		aL = aL + 8
		goto B
	}
	bz = aM
	ez = ey
A:
	bA = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ez)))>>3) + bz) & K
	hp = int32(*(*int8)(unsafe.Add(a, uint32(x+bA))))
	if hp < 0 {
		am = bA
		goto C
	}
	ir = *(*int64)(unsafe.Add(a, uint32(x)))
	am = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ir&-9187201950435737472))) >> 3)
C:
	bB = int32(uint32(bx) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(x+am))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(x+(am+-8)&K+8))) = uint8(bB)
	aN = -1
	bC = 3
	is = *(*int64)(unsafe.Add(a, uint32(Y+(bp^aN)<<(uint(bC)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+(am^aN)<<(uint(bC)%32)))) = is
	bD = bi + aN
	if bD != 0 {
		aE = aH
		aF = bn
		aZ = (ao + -1) & ao
		bi = bD
		goto t
	}
s:
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = K
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	*(*int32)(unsafe.Add(a, _consts[146])) = hm - W
	bE = -1
	if i == hq {
		an = bE
		goto b
	}
	Fn12726(m, Y-B<<3)
	a = m.M
	an = bE
b:
	m.G0 = q + 16
	return an
n:
	if B == 0 {
		goto h
	}
	bF = 0
	b = *(*int32)(unsafe.Add(a, _consts[143]))
	aO = a8 + base.B2i32(B&7 != bF)
	if aO == 1 {
		bK = bF
		goto D
	}
	aP = 0
	bG = aO & 1073741822
E:
	aQ = b + aP
	eA = *(*int64)(unsafe.Add(a, uint32(aQ)))
	eB = -1
	eC = 7
	eD = 72340172838076673
	eE = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aQ))) = int64(uint64(eA^eB)>>(uint(eC)%64))&eD + (eA | eE)
	bH = aQ + 8
	eF = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = int64(uint64(eF^eB)>>(uint(eC)%64))&eD + (eF | eE)
	bI = aP + 16
	bJ = bG + -2
	if bJ != 0 {
		aP = bI
		bG = bJ
		goto E
	}
	if aO&1 == 0 {
		goto F
	}
	bK = bI
D:
	bL = b + bK
	eG = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = int64(uint64(eG^-1)>>7)&72340172838076673 + (eG | 9187201950435737471)
F:
	if uint32(B) < 8 {
		goto G
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+B))) = it
i:
	y = 0
H:
	aR = b + y
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ht != 128 {
		goto d
	}
	bM = 3
	aS = b + (y^-1)<<(uint(bM)%32)
I:
	bN = *(*int32)(unsafe.Add(a, uint32(b-y<<(uint(bM)%32)+-8)))
	g = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	n = base.I64_rotr(l0, base.I64_extend_i32_u(g))
	u = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if uint32(g) < 17 {
		goto J
	}
	hu = 20539552
	iu = *(*int64)(unsafe.Add(a, _consts[144]))
	a4 = iu + n
	if 128 < uint32(g) {
		goto K
	}
	iv = *(*int64)(unsafe.Add(a, _consts[145]))
	w = u
	aa = g
	f5 = n
	f6 = a4
	A = iv
L:
	E = w + aa
	iU = *(*int64)(unsafe.Add(a, uint32(E+-8)))
	f7 = iU ^ A
	S = 32
	f8 = int64(uint64(f7) >> (uint(S) % 64))
	iV = *(*int64)(unsafe.Add(a, uint32(w)+8))
	f9 = iV ^ f6
	ga = int64(uint64(f9) >> (uint(S) % 64))
	aw = 4294967295
	gb = f7 & aw
	gc = f9 & aw
	gd = f8*ga ^ gb*gc ^ base.I64_rotl(gb*ga^f8*gc, S)
	iW = *(*int64)(unsafe.Add(a, uint32(E+-16)))
	ge = A ^ iW
	gf = int64(uint64(ge) >> (uint(S) % 64))
	iX = *(*int64)(unsafe.Add(a, uint32(w)))
	gg = iX ^ f5
	gh = int64(uint64(gg) >> (uint(S) % 64))
	gi = ge & aw
	gj = gg & aw
	gk = gf*gh ^ gi*gj ^ base.I64_rotl(gi*gh^gf*gj, S)
	if uint32(aa) <= 31 {
		aA = gk
		aB = gd
		goto e
	}
	iY = *(*int64)(unsafe.Add(a, uint32(E+-24)))
	gl = iY ^ A
	T = 32
	gm = int64(uint64(gl) >> (uint(T) % 64))
	iZ = *(*int64)(unsafe.Add(a, uint32(w)+24))
	gn = iZ ^ gd
	gp = int64(uint64(gn) >> (uint(T) % 64))
	ax = 4294967295
	gq = gl & ax
	gr = gn & ax
	gs = gm*gp ^ gq*gr ^ base.I64_rotl(gq*gp^gm*gr, T)
	i0 = *(*int64)(unsafe.Add(a, uint32(E+-32)))
	gt = i0 ^ A
	gu = int64(uint64(gt) >> (uint(T) % 64))
	i1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	gv = i1 ^ gk
	gw = int64(uint64(gv) >> (uint(T) % 64))
	gx = gt & ax
	gy = gv & ax
	gz = gu*gw ^ gx*gy ^ base.I64_rotl(gx*gw^gu*gy, T)
	if uint32(aa) < 64 {
		aA = gz
		aB = gs
		goto e
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(E+-40)))
	gA = i2 ^ A
	U = 32
	gB = int64(uint64(gA) >> (uint(U) % 64))
	i3 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	gC = i3 ^ gs
	gD = int64(uint64(gC) >> (uint(U) % 64))
	ay = 4294967295
	gE = gA & ay
	gF = gC & ay
	gG = gB*gD ^ gE*gF ^ base.I64_rotl(gE*gD^gB*gF, U)
	i4 = *(*int64)(unsafe.Add(a, uint32(E+-48)))
	gH = i4 ^ A
	gI = int64(uint64(gH) >> (uint(U) % 64))
	i5 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	gJ = i5 ^ gz
	gK = int64(uint64(gJ) >> (uint(U) % 64))
	gL = gH & ay
	gM = gJ & ay
	gN = gI*gK ^ gL*gM ^ base.I64_rotl(gL*gK^gI*gM, U)
	if uint32(aa) < 96 {
		aA = gN
		aB = gG
		goto e
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(E+-56)))
	gO = i6 ^ A
	V = 32
	gP = int64(uint64(gO) >> (uint(V) % 64))
	i7 = *(*int64)(unsafe.Add(a, uint32(w)+56))
	gQ = i7 ^ gG
	gR = int64(uint64(gQ) >> (uint(V) % 64))
	az = 4294967295
	gS = gO & az
	gT = gQ & az
	i8 = *(*int64)(unsafe.Add(a, uint32(E+-64)))
	gU = i8 ^ A
	gV = int64(uint64(gU) >> (uint(V) % 64))
	i9 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	gW = i9 ^ gN
	gX = int64(uint64(gW) >> (uint(V) % 64))
	gY = gU & az
	gZ = gW & az
	aA = gV*gX ^ gY*gZ ^ base.I64_rotl(gY*gX^gV*gZ, V)
	aB = gP*gR ^ gS*gT ^ base.I64_rotl(gS*gR^gP*gT, V)
e:
	a6 = aA ^ aB
M:
	g5 = *(*int64)(unsafe.Add(a, _consts[145]))
	a7 = 32
	g6 = int64(uint64(g5) >> (uint(a7) % 64))
	g7 = int64(uint64(a6) >> (uint(a7) % 64))
	g8 = 4294967295
	g9 = g5 & g8
	ha = a6&g8 ^ 255
	aV = base.I32_wrap_i64(g6*g7 ^ g9*ha ^ int64(uint64(g9*g7^g6*ha)>>(uint(a7)%64)))
	ab = i & aV
	jh = *(*int64)(unsafe.Add(a, uint32(b+ab)))
	hb = jh & -9187201950435737472
	if hb != 0 {
		bV = ab
		hd = hb
		goto N
	}
	aW = 8
	bU = ab
O:
	aX = (bU + aW) & i
	ji = *(*int64)(unsafe.Add(a, uint32(b+aX)))
	hc = ji & -9187201950435737472
	if hc == 0 {
		aW = aW + 8
		bU = aX
		goto O
	}
	bV = aX
	hd = hc
N:
	bW = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(hd)))>>3) + bV) & i
	hv = int32(*(*int8)(unsafe.Add(a, uint32(b+bW))))
	if hv < 0 {
		ac = bW
		goto P
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = int32(uint32(base.I32_wrap_i64(base.I64_ctz(jj&-9187201950435737472))) >> 3)
P:
	if uint32((ac-ab^(y-ab))&i) < 8 {
		goto j
	}
	bX = b + ac
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bY = int32(uint32(aV) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(b+(ac+-8)&i+8))) = uint8(bY)
	aY = b + (ac^-1)<<3
	if hw == 255 {
		goto Q
	}
	jk = *(*int64)(unsafe.Add(a, uint32(aS)))
	jl = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = jl
	*(*int64)(unsafe.Add(a, uint32(aY))) = jk
	goto I
k:
	hr = m.G0
	D = hr - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	hs = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = i
	goto m
o:
	H = aj
	goto p
q:
	if uint32(H) < 15 {
		goto R
	}
	if 536870911 < uint32(H) {
		goto S
	}
	hi = base.I32_div_u_s(H<<3, int32(7))
	I = int32(1) << (uint(32-base.I32_clz(hi+-1)) % 32)
T:
	b1 = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(I)
	if base.I32_wrap_i64(int64(uint64(b1)>>32)) != 0 {
		goto a
	}
	bd = base.I32_wrap_i64(b1)
	if 4294967288 < uint32(bd) {
		goto a
	}
	al = I + 8
	be = (bd + 7) & -8
	J = al + be
	if uint32(J) < uint32(al) {
		goto a
	}
	if 2147483640 < uint32(J) {
		goto a
	}
	if 7 < uint32(J) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	hj = Fn12730(m, X+12, 8, J)
	a = m.M
	if hj != 0 {
		goto V
	}
	hk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aD = hk
W:
	if aD != 0 {
		goto X
	}
V:
	Fn8571(m, 8, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bf = aD + be
	if al == 0 {
		goto Y
	}
	base.MemoryFill(m, bf, int32(255), al)
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	bg = I + -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if uint32(I) < 9 {
		goto Z
	}
	bh = int32(uint32(I)>>3) * 7
aa:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bh
	goto r
S:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ba = 4
	bb = 8
	if uint32(H) < uint32(ba) {
		goto ab
	}
	bc = H&bb + bb
ac:
	I = bc
	goto T
ab:
	bc = ba
	goto ac
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	hl = Fn12722(m, J)
	a = m.M
	aD = hl
	goto W
Z:
	bh = bg
	goto aa
w:
	av = *(*int64)(unsafe.Add(a, _consts[144]))
	if 7 < uint32(e) {
		goto ad
	}
	if 3 < uint32(e) {
		goto ae
	}
	if e == 0 {
		ae = j
		af = av
		goto f
	}
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(r+e+-1))))
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(e)>>1)))))
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	ae = j ^ ik
	af = ii<<8 | ij ^ av
f:
	a1 = 32
	em = int64(uint64(ae) >> (uint(a1) % 64))
	en = int64(uint64(af) >> (uint(a1) % 64))
	eo = 4294967295
	ep = ae & eo
	eq = af & eo
	a2 = em*en ^ ep*eq ^ base.I64_rotl(em*eq^ep*en, a1)
	goto z
x:
	hD = *(*int64)(unsafe.Add(a, _consts[147]))
	b4 = hD + j
	hE = *(*int64)(unsafe.Add(a, _consts[148]))
	b5 = hE + j
	if uint32(e) <= 256 {
		bt = r
		bu = e
		cS = j
		cT = a0
		cU = b4
		cV = b5
		goto af
	}
	hF = *(*int64)(unsafe.Add(a, _consts[149]))
	hG = *(*int64)(unsafe.Add(a, _consts[150]))
	L = *(*int64)(unsafe.Add(a, _consts[145]))
	f = r
	br = e
	b6 = j
	b7 = a0
	b8 = b4
	b9 = b5
	ca = hF + j
	cb = hG + j
ag:
	hH = *(*int64)(unsafe.Add(a, uint32(f+88)))
	cc = hH ^ L
	c = 32
	cd = int64(uint64(cc) >> (uint(c) % 64))
	hI = *(*int64)(unsafe.Add(a, uint32(f+40)))
	ce = hI ^ ca
	cf = int64(uint64(ce) >> (uint(c) % 64))
	k = 4294967295
	cg = cc & k
	ch = ce & k
	ci = cd*cf ^ cg*ch ^ base.I64_rotl(cg*cf^cd*ch, c)
	hJ = *(*int64)(unsafe.Add(a, uint32(f+80)))
	cj = hJ ^ L
	ck = int64(uint64(cj) >> (uint(c) % 64))
	hK = *(*int64)(unsafe.Add(a, uint32(f+32)))
	cl = hK ^ cb
	cm = int64(uint64(cl) >> (uint(c) % 64))
	cn = cj & k
	co = cl & k
	cp = ck*cm ^ cn*co ^ base.I64_rotl(cn*cm^ck*co, c)
	hL = *(*int64)(unsafe.Add(a, uint32(f+72)))
	cq = hL ^ L
	cr = int64(uint64(cq) >> (uint(c) % 64))
	hM = *(*int64)(unsafe.Add(a, uint32(f+24)))
	cs = hM ^ b8
	ct = int64(uint64(cs) >> (uint(c) % 64))
	cu = cq & k
	cv = cs & k
	cw = cr*ct ^ cu*cv ^ base.I64_rotl(cu*ct^cr*cv, c)
	hN = *(*int64)(unsafe.Add(a, uint32(f+64)))
	cx = hN ^ L
	cy = int64(uint64(cx) >> (uint(c) % 64))
	hO = *(*int64)(unsafe.Add(a, uint32(f+16)))
	cz = hO ^ b9
	cA = int64(uint64(cz) >> (uint(c) % 64))
	cB = cx & k
	cC = cz & k
	cD = cy*cA ^ cB*cC ^ base.I64_rotl(cB*cA^cy*cC, c)
	hP = *(*int64)(unsafe.Add(a, uint32(f+56)))
	cE = hP ^ L
	cF = int64(uint64(cE) >> (uint(c) % 64))
	hQ = *(*int64)(unsafe.Add(a, uint32(f+8)))
	cG = hQ ^ b7
	cH = int64(uint64(cG) >> (uint(c) % 64))
	cI = cE & k
	cJ = cG & k
	cK = cF*cH ^ cI*cJ ^ base.I64_rotl(cI*cH^cF*cJ, c)
	hR = *(*int64)(unsafe.Add(a, uint32(f+48)))
	cL = L ^ hR
	cM = int64(uint64(cL) >> (uint(c) % 64))
	hS = *(*int64)(unsafe.Add(a, uint32(f)))
	cN = hS ^ b6
	cO = int64(uint64(cN) >> (uint(c) % 64))
	cP = cL & k
	cQ = cN & k
	cR = cM*cO ^ cP*cQ ^ base.I64_rotl(cP*cO^cM*cQ, c)
	bs = f + 96
	aI = br + -96
	if 256 < uint32(aI) {
		f = bs
		br = aI
		b6 = cR
		b7 = cK
		b8 = cw
		b9 = cD
		ca = ci
		cb = cp
		goto ag
	}
	bt = bs
	bu = aI
	cS = cp ^ cR
	cT = ci ^ cK
	cU = cw
	cV = cD
af:
	ad = *(*int64)(unsafe.Add(a, _consts[145]))
	s = bt
	bv = bu
	cW = cS
	cX = cT
	cY = cU
	cZ = cV
ah:
	hT = *(*int64)(unsafe.Add(a, uint32(s+56)))
	c0 = hT ^ ad
	l = 32
	c1 = int64(uint64(c0) >> (uint(l) % 64))
	hU = *(*int64)(unsafe.Add(a, uint32(s+24)))
	c2 = hU ^ cY
	c3 = int64(uint64(c2) >> (uint(l) % 64))
	F = 4294967295
	c4 = c0 & F
	c5 = c2 & F
	c6 = c1*c3 ^ c4*c5 ^ base.I64_rotl(c4*c3^c1*c5, l)
	hV = *(*int64)(unsafe.Add(a, uint32(s+48)))
	c7 = hV ^ ad
	c8 = int64(uint64(c7) >> (uint(l) % 64))
	hW = *(*int64)(unsafe.Add(a, uint32(s+16)))
	c9 = hW ^ cZ
	da = int64(uint64(c9) >> (uint(l) % 64))
	db = c7 & F
	dc = c9 & F
	dd = c8*da ^ db*dc ^ base.I64_rotl(db*da^c8*dc, l)
	hX = *(*int64)(unsafe.Add(a, uint32(s+40)))
	de = hX ^ ad
	df = int64(uint64(de) >> (uint(l) % 64))
	hY = *(*int64)(unsafe.Add(a, uint32(s+8)))
	dg = hY ^ cX
	dh = int64(uint64(dg) >> (uint(l) % 64))
	di = de & F
	dj = dg & F
	dk = df*dh ^ di*dj ^ base.I64_rotl(di*dh^df*dj, l)
	hZ = *(*int64)(unsafe.Add(a, uint32(s+32)))
	dl = ad ^ hZ
	dm = int64(uint64(dl) >> (uint(l) % 64))
	h0 = *(*int64)(unsafe.Add(a, uint32(s)))
	dn = h0 ^ cW
	do = int64(uint64(dn) >> (uint(l) % 64))
	dp = dl & F
	dq = dn & F
	dr = dm*do ^ dp*dq ^ base.I64_rotl(dp*do^dm*dq, l)
	bw = s + 64
	aJ = bv + -64
	if 128 < uint32(aJ) {
		s = bw
		bv = aJ
		cW = dr
		cX = dk
		cY = c6
		cZ = dd
		goto ah
	}
	t = bw
	Z = aJ
	ds = dd ^ dr
	dt = c6 ^ dk
	z = ad
	goto y
ae:
	in = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	io = int64(*(*uint32)(unsafe.Add(a, uint32(r+e+-4))))
	ae = j ^ in
	af = av ^ io
	goto f
ad:
	il = *(*int64)(unsafe.Add(a, uint32(r)))
	im = *(*int64)(unsafe.Add(a, uint32(r+e+-8)))
	ae = il ^ j
	af = im ^ av
	goto f
h:
	*(*int32)(unsafe.Add(a, _consts[146])) = ak - W
	an = -1
	goto b
G:
	if B == 0 {
		goto i
	}
	base.MemoryCopy(m, b+8, b, B)
	goto i
d:
	if y != i {
		y = y + 1
		goto H
	}
	goto h
Q:
	b0 = 255
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(b+(y+-8)&i+8))) = uint8(b0)
	jm = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = jm
	goto d
j:
	bZ = int32(uint32(aV) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(b+(y+-8)&i+8))) = uint8(bZ)
	goto d
J:
	aC = *(*int64)(unsafe.Add(a, _consts[144]))
	if 7 < uint32(g) {
		goto ai
	}
	if 3 < uint32(g) {
		goto aj
	}
	if g == 0 {
		ah = n
		ai = aC
		goto g
	}
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(u+g+-1))))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(g)>>1)))))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	ah = n ^ jc
	ai = ja<<8 | jb ^ aC
g:
	a5 = 32
	g0 = int64(uint64(ah) >> (uint(a5) % 64))
	g1 = int64(uint64(ai) >> (uint(a5) % 64))
	g2 = 4294967295
	g3 = ah & g2
	g4 = ai & g2
	a6 = g0*g1 ^ g3*g4 ^ base.I64_rotl(g0*g4^g3*g1, a5)
	goto M
K:
	iw = *(*int64)(unsafe.Add(a, _consts[147]))
	eH = iw + n
	ix = *(*int64)(unsafe.Add(a, _consts[148]))
	eI = ix + n
	if uint32(g) <= 256 {
		bQ = u
		bR = g
		fv = n
		fw = a4
		fx = eH
		fy = eI
		goto ak
	}
	iy = *(*int64)(unsafe.Add(a, _consts[149]))
	iz = *(*int64)(unsafe.Add(a, _consts[150]))
	R = *(*int64)(unsafe.Add(a, _consts[145]))
	h = u
	bO = g
	eJ = n
	eK = a4
	eL = eH
	eM = eI
	eN = iy + n
	eO = iz + n
al:
	iA = *(*int64)(unsafe.Add(a, uint32(h+88)))
	eP = iA ^ R
	d = 32
	eQ = int64(uint64(eP) >> (uint(d) % 64))
	iB = *(*int64)(unsafe.Add(a, uint32(h+40)))
	eR = iB ^ eN
	eS = int64(uint64(eR) >> (uint(d) % 64))
	o = 4294967295
	eT = eP & o
	eU = eR & o
	eV = eQ*eS ^ eT*eU ^ base.I64_rotl(eT*eS^eQ*eU, d)
	iC = *(*int64)(unsafe.Add(a, uint32(h+80)))
	eW = iC ^ R
	eX = int64(uint64(eW) >> (uint(d) % 64))
	iD = *(*int64)(unsafe.Add(a, uint32(h+32)))
	eY = iD ^ eO
	eZ = int64(uint64(eY) >> (uint(d) % 64))
	e0 = eW & o
	e1 = eY & o
	e2 = eX*eZ ^ e0*e1 ^ base.I64_rotl(e0*eZ^eX*e1, d)
	iE = *(*int64)(unsafe.Add(a, uint32(h+72)))
	e3 = iE ^ R
	e4 = int64(uint64(e3) >> (uint(d) % 64))
	iF = *(*int64)(unsafe.Add(a, uint32(h+24)))
	e5 = iF ^ eL
	e6 = int64(uint64(e5) >> (uint(d) % 64))
	e7 = e3 & o
	e8 = e5 & o
	e9 = e4*e6 ^ e7*e8 ^ base.I64_rotl(e7*e6^e4*e8, d)
	iG = *(*int64)(unsafe.Add(a, uint32(h+64)))
	fa = iG ^ R
	fb = int64(uint64(fa) >> (uint(d) % 64))
	iH = *(*int64)(unsafe.Add(a, uint32(h+16)))
	fc = iH ^ eM
	fd = int64(uint64(fc) >> (uint(d) % 64))
	fe = fa & o
	ff = fc & o
	fg = fb*fd ^ fe*ff ^ base.I64_rotl(fe*fd^fb*ff, d)
	iI = *(*int64)(unsafe.Add(a, uint32(h+56)))
	fh = iI ^ R
	fi = int64(uint64(fh) >> (uint(d) % 64))
	iJ = *(*int64)(unsafe.Add(a, uint32(h+8)))
	fj = iJ ^ eK
	fk = int64(uint64(fj) >> (uint(d) % 64))
	fl = fh & o
	fm = fj & o
	fn = fi*fk ^ fl*fm ^ base.I64_rotl(fl*fk^fi*fm, d)
	iK = *(*int64)(unsafe.Add(a, uint32(h+48)))
	fo = R ^ iK
	fp = int64(uint64(fo) >> (uint(d) % 64))
	iL = *(*int64)(unsafe.Add(a, uint32(h)))
	fq = iL ^ eJ
	fr = int64(uint64(fq) >> (uint(d) % 64))
	fs = fo & o
	ft = fq & o
	fu = fp*fr ^ fs*ft ^ base.I64_rotl(fs*fr^fp*ft, d)
	bP = h + 96
	aT = bO + -96
	if 256 < uint32(aT) {
		h = bP
		bO = aT
		eJ = fu
		eK = fn
		eL = e9
		eM = fg
		eN = eV
		eO = e2
		goto al
	}
	bQ = bP
	bR = aT
	fv = e2 ^ fu
	fw = eV ^ fn
	fx = e9
	fy = fg
ak:
	ag = *(*int64)(unsafe.Add(a, _consts[145]))
	v = bQ
	bS = bR
	fz = fv
	fA = fw
	fB = fx
	fC = fy
am:
	iM = *(*int64)(unsafe.Add(a, uint32(v+56)))
	fD = iM ^ ag
	p = 32
	fE = int64(uint64(fD) >> (uint(p) % 64))
	iN = *(*int64)(unsafe.Add(a, uint32(v+24)))
	fF = iN ^ fB
	fG = int64(uint64(fF) >> (uint(p) % 64))
	G = 4294967295
	fH = fD & G
	fI = fF & G
	fJ = fE*fG ^ fH*fI ^ base.I64_rotl(fH*fG^fE*fI, p)
	iO = *(*int64)(unsafe.Add(a, uint32(v+48)))
	fK = iO ^ ag
	fL = int64(uint64(fK) >> (uint(p) % 64))
	iP = *(*int64)(unsafe.Add(a, uint32(v+16)))
	fM = iP ^ fC
	fN = int64(uint64(fM) >> (uint(p) % 64))
	fO = fK & G
	fP = fM & G
	fQ = fL*fN ^ fO*fP ^ base.I64_rotl(fO*fN^fL*fP, p)
	iQ = *(*int64)(unsafe.Add(a, uint32(v+40)))
	fR = iQ ^ ag
	fS = int64(uint64(fR) >> (uint(p) % 64))
	iR = *(*int64)(unsafe.Add(a, uint32(v+8)))
	fT = iR ^ fA
	fU = int64(uint64(fT) >> (uint(p) % 64))
	fV = fR & G
	fW = fT & G
	fX = fS*fU ^ fV*fW ^ base.I64_rotl(fV*fU^fS*fW, p)
	iS = *(*int64)(unsafe.Add(a, uint32(v+32)))
	fY = ag ^ iS
	fZ = int64(uint64(fY) >> (uint(p) % 64))
	iT = *(*int64)(unsafe.Add(a, uint32(v)))
	f0 = iT ^ fz
	f1 = int64(uint64(f0) >> (uint(p) % 64))
	f2 = fY & G
	f3 = f0 & G
	f4 = fZ*f1 ^ f2*f3 ^ base.I64_rotl(f2*f1^fZ*f3, p)
	bT = v + 64
	aU = bS + -64
	if 128 < uint32(aU) {
		v = bT
		bS = aU
		fz = f4
		fA = fX
		fB = fJ
		fC = fQ
		goto am
	}
	w = bT
	aa = aU
	f5 = fQ ^ f4
	f6 = fJ ^ fX
	A = ag
	goto L
aj:
	jf = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	jg = int64(*(*uint32)(unsafe.Add(a, uint32(u+g+-4))))
	ah = n ^ jf
	ai = aC ^ jg
	goto g
ai:
	jd = *(*int64)(unsafe.Add(a, uint32(u)))
	je = *(*int64)(unsafe.Add(a, uint32(u+g+-8)))
	ah = jd ^ n
	ai = je ^ aC
	goto g
	goto j
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aP, b, c, aQ, aR, L, aS, N, O, n, aT, aU, aV, P, o int32
	var j, aW, d, Q, R, S, aX, T, U, V, W, X, aY, aZ, u, a0 int32
	var a1, a2, v, w, Y, a3, x, a4, a5, Z, y, aa, z, p, A, ab int32
	var q, a6, h, e, ac, ad, B, g, ae, af, a7, C, a8, a9, ba, D int32
	var bb, bc, ag, ah, bd, be, k, E, F, ai, r, bf, i, f, aj, ak int32
	var G, al, am, an, H, s, bg, bh, ao, ap, aq, bi, bj, bk, l, ar int32
	var I, bl, bm, as, t, at, au, av, bn, J int32
	var bo, aw, ax, ay, az, aA, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var aB, aC, aD, aE, aF, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, aG, aH, aI, aJ, bN, bO, bP, bQ, bR, aK, aL, aM, aN int64
	var aO, bS, bT, bU, bV int64
	K = 0
	aP = m.G0
	b = aP - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	L = aR & 33554432
	if L == K {
		goto k
	}
	P = 2
	o = K
	j = l2
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aW {
	default:
	case 1:
		goto m
	case 2:
		T = P
		goto e
	}
f:
	Fn10372(m, b, o, j)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	X = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19580944
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aY)
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn10397(m, b+144, o, j, b+X)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	br = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a0 == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
a:
	m.G0 = b + 192
	return
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 0
	I = 2147483647
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&2 != 0 {
		goto q
	}
	Fn4147(m, 16960581, 768)
	a = m.M
	J = 0
r:
	if J == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto a
s:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk
	bS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto a
g:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bM = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bc == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ag) < uint32(ah) {
		goto u
	}
t:
	Fn8744(m, b+144, b+128, 19581292)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bd == 0 {
		goto v
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aJ
	bN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aI
	bO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aH
	bP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aG
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bQ
	be = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = be
	goto a
w:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto a
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(T)
	goto f
m:
	if L != 0 {
		goto f
	}
	T = 0
	goto e
h:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	R = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bo = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	S = 0
	aw = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(S)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
B:
	Fn9637(m, b+144)
	a = m.M
	goto h
k:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if N == 2 {
		goto C
	}
	O = N
D:
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < n {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = n + 1
	if n == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, 20187664)
	a = m.M
c:
	if O&1 != 0 {
		goto h
	}
	Fn10396(m, b+144, l2)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aT != -1 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	P = 0
	o = aV
	j = aU
	goto l
C:
	O = aS
	goto D
o:
	if u != -1 {
		goto E
	}
	D = b + 72
	goto g
n:
	if o != 0 {
		goto i
	}
	if j == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 == 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(w) < uint32(Y) {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 0 {
		Z = v
		y = w
		goto j
	}
	l = v
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19580944
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	Fn10398(m, b+144, o, j, b+8)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	bB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a8 != 0 {
		goto s
	}
	if C != -1 {
		goto w
	}
	D = b + 112
	goto g
G:
	B = Fn12723(m, 4)
	a = m.M
	if B == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1953720652
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
H:
	af = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 19327352857
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(y) <= uint32(aa) {
		l = Z
		goto b
	}
	z = b + 156
	p = 4
	A = Fn12722(m, p)
	a = m.M
	if A == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	base.MemoryCopy(m, A, int32(19580944), p)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 6442450970
	q = b + 144
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	e = Fn12722(m, 72)
	a = m.M
	if e == ab {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	by = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = by
	aB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = h + 48
	goto a
F:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		l = x
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = x
	y = a5
	goto j
I:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bH
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	goto a
v:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	goto a
u:
	k = 4
	E = b + 144 | k
	F = Fn12722(m, k)
	a = m.M
	if F == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	base.MemoryCopy(m, F, int32(19580944), k)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483623
	r = b + 144
	bf = m.G0
	i = bf - 48
	m.G0 = i
	f = Fn12722(m, 72)
	a = m.M
	if f == ai {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	bR = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bR
	aK = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	G = b + 128
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	am = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if am == 0 {
		goto O
	}
	an = am
	H = al
P:
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[96]))
	if bg < bh {
		goto Q
	}
	Fn8601(m, s)
	a = m.M
d:
	aq = an + -1
	if aq != 0 {
		an = aq
		H = H + 4
		goto P
	}
O:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if bi == 0 {
		goto R
	}
	Fn12725(m, al)
	a = m.M
R:
	goto a
L:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
	goto d
q:
	as = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ar < as {
		goto S
	}
	t = as
T:
	if I < t {
		av = t
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if I < at {
		goto V
	}
	au = at
W:
	av = au
U:
	bn = Fn1569(m, l, t, av)
	a = m.M
	J = bn
	goto r
S:
	t = ar
	goto T
V:
	au = I
	goto W
}
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, A, ar, as, B, C, s, at, au, av, aw, g, t, D, E int32
	var F, G, H, I, ax, J, ay, az, K, aA, aB, o, l, u, aC, aD int32
	var aE, aF, L, aG, aH, aI, N, aJ, aK, aL, aM, j, aN, p, v, e int32
	var q, w, O, f, r, x, aO, y, P, Q, aP, aQ, R, aR, h, aS int32
	var aT, aU, k, i, aV, d, z, aW, S, T, U, V, aX, aY, aZ, W int32
	var a0, a1, c, n, X, a2, a3, a4, Y, a5, a6 int32
	var a7, a8, a9, Z, aa, ab, ac, ad, ae, af, ba, bb, bc, bd, be, bf int64
	var bg, ag, ah, ai, aj, ak, al, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, am, an, ao, ap, by, bz, bA, bB int64
	aq = m.G0
	b = aq - 336
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as != 1 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) < uint32(l3) {
		goto k
	}
j:
	if A == 2 {
		goto l
	}
	C = A
m:
	Fn10735(m, b+208, l2, l3, l2, l3, C&1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if s != 2 {
		goto n
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	at = *(*int32)(unsafe.Add(a, uint32(b)+228))
	au = *(*int32)(unsafe.Add(a, uint32(b)+224))
	av = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = au
	F = av
	G = at
	H = aw
o:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
a:
	m.G0 = b + 336
	return
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ap
	by = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = an
	bA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = am
	bB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bB
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	goto a
q:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	goto a
v:
	k = b + 152
	i = b + 208
	aV = m.G0
	d = aV - 48
	m.G0 = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+80))
	S = *(*int32)(unsafe.Add(a, uint32(i)+76))
	T = *(*int32)(unsafe.Add(a, uint32(i)+72))
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if aX == 3 {
		W = 20514352
		goto w
	}
	Fn8547(m, d+8)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY != 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = aZ
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn8599(m, d+8, 20217688, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1 != 1 {
		goto y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	if V == 0 {
		goto z
	}
	Fn12725(m, U)
	a = m.M
z:
	if uint32(z) < 2 {
		goto b
	}
	switch z + -2 {
	default:
	case 1:
		goto A
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto r
	}
	if l3 == 0 {
		x = 1
		goto e
	}
	r = Fn12723(m, l3)
	a = m.M
	if r == 0 {
		goto q
	}
	if l3 == 0 {
		x = r
		goto e
	}
	base.MemoryCopy(m, r, l2, l3)
	x = r
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aO != 2 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
D:
	j = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if j != 0 {
		goto E
	}
	v = 1
f:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto t
	}
	if l3 == 0 {
		w = 1
		goto g
	}
	q = Fn12723(m, l3)
	a = m.M
	if q == 0 {
		goto s
	}
	if l3 == 0 {
		w = q
		goto g
	}
	base.MemoryCopy(m, q, l2, l3)
	w = q
g:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if J == O {
		goto a
	}
	Fn12726(m, o)
	a = m.M
	goto a
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == -1 {
		goto F
	}
	L = l1 + 84
G:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aI == -1 {
		goto H
	}
	N = l1 + 96
I:
	Fn10465(m, b+96, b+4, aE, L, aG, aH, N)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ != -1 {
		goto B
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((aK+-1)&255) {
		goto J
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aL)
J:
	base.MemoryCopy(m, b+208, b+4, int32(92))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aM != 2 {
		goto v
	}
	Y = b + 212
	goto d
c:
	aD = Fn8985(m, l1+8, o, l)
	a = m.M
	if aD == 0 {
		goto D
	}
	goto h
K:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	I = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	ax = *(*int32)(unsafe.Add(a, uint32(b)+220))
	J = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bd
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	az = Fn10464(m, b+4, l2, l3, ay)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bg
	ag = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	K = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(az)
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aB == -1 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(l) < uint32(u) {
		goto M
	}
	if l != u {
		goto i
	}
	goto c
k:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto L
	}
	t = Fn12723(m, l3)
	a = m.M
	if t == 0 {
		goto K
	}
	if l3 == 0 {
		goto N
	}
	base.MemoryCopy(m, t, l2, l3)
N:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	D = 1
	E = g
	F = D
	G = D
	H = 0
	goto o
l:
	C = ar
	goto m
i:
	Fn11158(m, o, u, 0, l, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o+l))))
	if -65 < aC {
		goto c
	}
	goto i
F:
	L = 0
	goto G
H:
	N = 0
	goto I
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	p = Fn12723(m, j)
	a = m.M
	if p == 0 {
		goto u
	}
	if j == 0 {
		v = p
		goto f
	}
	base.MemoryCopy(m, p, aN, j)
	v = p
	goto f
C:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12726(m, aQ)
		a = m.M
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if uint32(R) < 2 {
		goto a
	}
	switch R + -2 {
	default:
	case 1:
		goto O
	}
	aR = m.G0
	h = aR - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20103324
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12726(m, aU)
	a = m.M
	goto a
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a4 == 1 {
		goto p
	}
	Y = b + 152 | 4
	goto d
x:
	Fn8602(m, d+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	goto P
y:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	bq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = br
	n = b + 232
	bs = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bx
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	X = b + 293
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c)+93)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+3))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a3
	goto b
A:
	if T == 0 {
		goto b
	}
	Fn12725(m, S)
	a = m.M
	goto b
}
func Fn10712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, X, aR, j, aS, Y, aT, aU, e, Z, aa, aV, ab, aW, ac int32
	var aX, ad, aY, ae, aZ, a0, z, af, a1, ag, ah, a2, a3, K, a4, a5 int32
	var a6, a7, g, a8, L, a9, A, ai, aj, ak, al, ba, am, h, bb, bc int32
	var an, B, bd, be, bf, bg, u, ao, ap, bh, bi, bj, bk, C, aq, bl int32
	var ar, c, bm, D, N, bn, as, O, at, P, au, av, v, E, aw, F int32
	var ax, d, bo, o, bp, bq, ay, az, G, aA, aB, aC, Q, t, H, R int32
	var S, aD, aE, br, w, T, bs, p, k, aF, bt, bu, bv, aG, aH, bw int32
	var bx, by, q, r, s, f, I, U, bz, i, l, J, V, aI, aJ, bA int32
	var n, bB, x, bC, bD, aK, bE, y, W int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, aL, aM, aN, aO, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aP int64
	aQ = m.G0
	b = aQ - 160
	m.G0 = b
	X = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = 19580540
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19581915
	aR = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 159
	if aR != 2 {
		goto p
	}
	z = 20539196
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if ag == 2 {
		goto r
	}
	ah = ag
s:
	if ah&1 == 0 {
		goto t
	}
	if af&255 == 0 {
		goto u
	}
t:
	if af&255 != 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((a2+-1)&255) {
		goto d
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(a3)
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10474(m, b+48, l2, l3)
	a = m.M
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if a5 != 1 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 4294967296
	a6 = Fn10475(m, b+16, b+100)
	a = m.M
	if a6 != 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	bN = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto x
	}
	if l3 != 0 {
		goto y
	}
	N = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bW
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	aI = g
z:
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(aJ)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(aJ)
b:
	m.G0 = b + 160
	return
A:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if O&192 != 128 {
		goto F
	}
	Fn10476(m, l0, z, b)
	a = m.M
	goto b
G:
	if K == int32(uint32(P&240)>>4) {
		goto E
	}
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto D
	}
	if l3 != 0 {
		goto H
	}
	V = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483643
	aI = l
	goto z
I:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bz = m.G0
	i = bz - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 159
	aP = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aP)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aP)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto J
	}
	if l3 == 0 {
		U = 1
		goto g
	}
	I = Fn12723(m, l3)
	a = m.M
	if I == 0 {
		goto I
	}
	if l3 == 0 {
		U = I
		goto g
	}
	base.MemoryCopy(m, I, l2, l3)
	U = I
g:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
N:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = bx
	r = bw
	s = by
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 4
	k = Fn12723(m, p)
	a = m.M
	if k == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1145656661
	if bs != 0 {
		goto O
	}
	q = k
	r = 4
	s = p
	goto a
P:
	ax = 48
	d = b + ax
	bo = m.G0
	o = bo - ax
	m.G0 = o
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if bq&16 != 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ay + 1
R:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
S:
	G = Fn12722(m, 8)
	a = m.M
	if G == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	S = aB
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	m.G0 = o + 48
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if br != 1 {
		goto N
	}
	goto h
k:
	F = b + 120
	bX = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	goto h
U:
	v = b + 120
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+61))
	O = *(*int32)(unsafe.Add(a, uint32(b)+57))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+49))
	if a4&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn10476(m, l0, z, b)
	a = m.M
	goto b
y:
	D = Fn12723(m, l3)
	a = m.M
	if D == 0 {
		goto L
	}
	if l3 == 0 {
		N = D
		goto e
	}
	base.MemoryCopy(m, D, l2, l3)
	N = D
	goto e
u:
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L+85))))
	if a9&2 == 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(L+440)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		am = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
	h = A
X:
	if h != 0 {
		goto P
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	an = bc + 88
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bb
	if B == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, _consts[98]))
	if be == 2 {
		goto Y
	}
	bf = 0
	bg = m.G0
	u = bg - 16
	m.G0 = u
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bf
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 159
	bh = *(*int32)(unsafe.Add(a, _consts[98]))
	if bh != 2 {
		goto Z
	}
	Fn4273(m, ap)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = ao
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bj == bi {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = u + 16
Y:
	bk = *(*int32)(unsafe.Add(a, _consts[99]))
	if bd == bk {
		goto M
	}
	C = b + 120
	aq = 0
	bl = m.G0
	ar = 48
	c = bl - ar
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aq)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bm)
	Fn11411(m, c+36, c+47)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = bV
	m.G0 = c + ar
	goto k
aa:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aO
	bO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aN
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aM
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aL
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	goto b
p:
	j = b + 48
	aS = 20539192
	Y = b + 16
	aT = 0
	aU = m.G0
	e = aU - 64
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aT
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	bF = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bF
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	ab = 20539196
	aW = *(*int32)(unsafe.Add(a, _consts[157]))
	if aW != 2 {
		goto ab
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	Fn4273(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[96])) = Z
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if aX == ac {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 64
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aZ != 0 {
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = a0
	goto q
ab:
	Fn9145(m, e+24, aS, e)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if bG == 1 {
		bH = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = bK
		*(*int32)(unsafe.Add(a, uint32(j))) = 1
		goto c
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	aY = *(*int32)(unsafe.Add(a, _consts[158]))
	if aY != 0 {
		goto ac
	}
	ae = ad
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ae
	goto c
ac:
	ae = ab
	goto ad
r:
	ah = a1
	goto s
l:
	h = am
	goto X
W:
	aj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ak = Fn12692(m, aj, 46)
	a = m.M
	if ak != 0 {
		goto ae
	}
	al = aj
af:
	ba = Fn3052(m, al)
	a = m.M
	am = ba
	goto l
ae:
	al = ak + 1
	goto af
Z:
	Fn11406(m, u+4)
	a = m.M
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aw)
	goto k
ag:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	aC = Fn3114(m, h, o+44)
	a = m.M
	if aC == 0 {
		Fn8616(m, o+8)
		a = m.M
		b1 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = b1
		Q = o + 16
		b2 = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = b4
		S = 1
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if t != 0 {
		goto ah
	}
	R = 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	S = 0
	goto i
ah:
	H = Fn12722(m, t)
	a = m.M
	if H == 0 {
		goto ag
	}
	if t == 0 {
		R = H
		goto n
	}
	base.MemoryCopy(m, H, aC, t)
	R = H
	goto n
O:
	if T == 0 {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if aF == 0 {
		goto aj
	}
	m.T0[aF].(func(*base.Module, int32))(m, T)
	a = m.M
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bt != 0 {
		goto ak
	}
	q = k
	r = 4
	s = p
	goto a
ai:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[96]))
	if bu < bv {
		goto al
	}
	Fn8601(m, w)
	a = m.M
	q = k
	r = 4
	s = p
	goto a
ak:
	Fn12726(m, T)
	a = m.M
	q = k
	r = 4
	s = p
	goto a
al:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(aG <= 1073741823) {
		q = k
		r = 4
		s = p
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		q = k
		r = 4
		s = p
		goto a
	}
	Fn2144(m, w)
	a = m.M
	q = k
	r = 4
	s = p
	goto a
H:
	J = Fn12723(m, l3)
	a = m.M
	if J == 0 {
		goto C
	}
	if l3 == 0 {
		V = J
		goto f
	}
	base.MemoryCopy(m, J, l2, l3)
	V = J
	goto f
F:
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto B
	}
	if l3 == 0 {
		W = 1
		goto o
	}
	bB = m.G0
	x = bB - 16
	m.G0 = x
	if 1 <= uint32(l3) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	bC = Fn12730(m, x+12, 4, l3)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bC != 0 {
		goto an
	}
	aK = bD
ao:
	y = aK
ap:
	m.G0 = x + 16
	if y == 0 {
		goto A
	}
	if l3 == 0 {
		W = y
		goto o
	}
	base.MemoryCopy(m, y, l2, l3)
	W = y
o:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
am:
	bE = Fn12722(m, l3)
	a = m.M
	y = bE
	goto ap
an:
	aK = 0
	goto ao
}
func Fn10870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bk, b, bl, ag, ah, bm, bn, bo, U, E, bp, n, V, o, bq, F int32
	var W, g, ai, aj, br, G, X, bs, bt, H, bu, ak, A, h, Y, bv int32
	var p, Z, bw, bx, by, al, am, s, bz, an, ao, bA, ap, bB, aq, ar int32
	var bC, as, at, au, bD, B, av, aw, ax, I, J, C, bE, bF, ay, D int32
	var bG, bH, bI, bJ, t, az, aA, bK, bL, bM, bN, aB, K, aC, bO, aD int32
	var d, bP, u, L, aE, q, aF, aG, f, bQ, c, bR, bS, N, bT, aH int32
	var aI, aa, bU, ab, aJ, bV, aK, aL, aM, aN, aO, ac, aP, aQ, aR, aS int32
	var aT, aU, bW, O, bX, bY, aV, P, bZ, b0, b1, b2, v, aW, aX, b3 int32
	var b4, b5, b6, Q, aY, b7, aZ, e, b8, w, R, a0, S, b9, i, ca int32
	var k, a1, a2, a3, l, x, a4, cb, cc, cd, ce, a5, cf, y, a6, cg int32
	var a7, a8, a9, ba, ch, z, ad, ci, r, cj, T, ae, j, bb, bc, bd int32
	var be, ck, cl, cm, bf, bg int32
	var cn, co, bh float64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, af, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bi int64
	var bj, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	_ = bC
	bk = m.G0
	b = bk - 208
	m.G0 = b
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if ag == 2 {
		goto y
	}
	ah = ag
z:
	if ah&1 == 0 {
		goto A
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if bm&255 == 0 {
		goto B
	}
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((bn+-1)&255) {
		goto C
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bo)
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if E == 0 {
		goto b
	}
	Fn10906(m, b, l2, l3)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp != -1 {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 1 {
		goto E
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bh = cn
F:
	br = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	X = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	if X == br {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160]))) = bt + -1
	A = X
g:
	Fn2197(m, A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A+8))) = bh
	h = A
H:
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Y = b + 84
	bv = m.G0
	p = bv - 16
	m.G0 = p
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Z == 20193232 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if bw&536870912 != 0 {
		goto c
	}
	bx = Fn2627(m, Z, 20193232)
	a = m.M
	if bx != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	C = -1
h:
	m.G0 = p + 16
	if C < 0 {
		goto J
	}
	if C != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	q = 0
i:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if C < 0 {
		goto L
	}
	if q == 0 {
		goto k
	}
	f = b + 120
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	Fn9706(m, c+8, q)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cB != 1 {
		goto M
	}
	cC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = af
	aa = 1
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	m.G0 = c + 80
	bU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bU == 1 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+120))
	if uint32(aJ) <= uint32(ab) {
		goto O
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)+116))
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
m:
	aM = bV + ab<<2
	if V == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		aR = ac
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aQ == 0 {
		goto b
	}
	aR = aQ
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
a:
	m.G0 = b + 208
	return
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = a3
	if a3 != 0 {
		goto o
	}
	Fn2144(m, l3)
	a = m.M
o:
	if O != 0 {
		goto S
	}
	l = b + 128
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
T:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if cb == 3 {
		goto U
	}
	cc = Fn8991(m, l)
	a = m.M
	a5 = cc
V:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
W:
	cg = Fn4118(m, y, x)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto p
	}
	Fn2144(m, y)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto q
	}
	Fn2144(m, x)
	a = m.M
q:
	if cg != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ch
	goto a
Y:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ca = m.G0
	k = ca - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bj | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bj | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19575972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	b9 = m.G0
	i = b9 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bi)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bi)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19575988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aU {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU + 1
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = Fn862(m, bW, l3)
	a = m.M
	if O == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	a1 = 0
	goto n
I:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8571(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn9637(m, b)
	a = m.M
	goto b
E:
	co = *(*float64)(unsafe.Add(a, uint32(n)+8))
	bh = co
	goto F
B:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o != 0 {
		goto ad
	}
	W = 1
r:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai + 1
ae:
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
y:
	ah = bl
	goto z
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = Fn12723(m, o)
	a = m.M
	if F == 0 {
		goto ac
	}
	if o == 0 {
		W = F
		goto r
	}
	base.MemoryCopy(m, F, bq, o)
	W = F
	goto r
G:
	H = Fn2372(m, 16)
	a = m.M
	if H == 0 {
		bu = Fn4137(m)
		a = m.M
		h = bu
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20182860
	ak = *(*int32)(unsafe.Add(a, _consts[161]))
	if 1073741823 < ak {
		A = H
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = ak + 1
	A = H
	goto g
s:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = D
	goto i
af:
	u = b + 88
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto ag
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	K = b + 128
	aC = 0
	bO = m.G0
	aD = 48
	d = bO - aD
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aC)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bP)
	Fn11411(m, d+36, d+47)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cs
	m.G0 = d + aD
	ct = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	goto s
K:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = aB
	goto i
J:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bF + 88
	D = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bE
	if D == 0 {
		goto af
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[98]))
	if bH == 2 {
		goto ai
	}
	bI = 0
	bJ = m.G0
	t = bJ - 16
	m.G0 = t
	az = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bI
	aA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 207
	bK = *(*int32)(unsafe.Add(a, _consts[98]))
	if bK != 2 {
		goto aj
	}
	Fn4273(m, aA)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = az
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bM == bL {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = t + 16
ai:
	bN = *(*int32)(unsafe.Add(a, _consts[99]))
	if bG != bN {
		goto ah
	}
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if by != 20225472 {
		goto ak
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if al != -1 {
		au = al
		goto u
	}
ak:
	am = Fn2165(m, h)
	a = m.M
	if am != -1 {
		au = am
		goto u
	}
	s = Fn4125(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(s+4)))
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	if bz == an {
		goto al
	}
	Fn4105(m, s)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	C = -1
	goto h
u:
	bD = Fn1781(m, E, h, au, p+12)
	a = m.M
	if bD != -3 {
		goto am
	}
	I = 0
	J = -1
f:
	*(*int32)(unsafe.Add(a, uint32(Y))) = I
	C = J
	goto h
al:
	ao = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ao != 20193232 {
		goto an
	}
	aq = 17036955
	ar = an
ao:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	bC = Fn4103(m, ar, aq, p)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
	goto e
an:
	bA = Fn2627(m, ao, 20193232)
	a = m.M
	if bA != 0 {
		goto ap
	}
	ap = 17036996
aq:
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = ap
	ar = bB
	goto ao
ap:
	ap = 17036955
	goto aq
am:
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if B == 0 {
		av = 0
		I = av
		J = av
		goto f
	}
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ax {
		I = B
		J = aw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ax + 1
	I = B
	J = aw
	goto f
aj:
	Fn11406(m, t+4)
	a = m.M
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aE)
	goto s
k:
	if V == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
L:
	Fn8988(m, b+40)
	a = m.M
	goto k
ar:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if !(4294967295 < uint64(af)) {
		*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(af)
		aa = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	bR = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if bR != 0 {
		goto as
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bS
	cF = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cF
	N = Fn12722(m, 12)
	a = m.M
	if N == 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bT
	cG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(N))) = cG
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aH)
	aa = aI
	goto l
aa:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = bY + 88
	P = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX
	if P == 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b0 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b0 == 2 {
		goto au
	}
	b1 = 0
	b2 = m.G0
	v = b2 - 16
	m.G0 = v
	aW = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = b1
	aX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 207
	b3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b3 != 2 {
		goto av
	}
	Fn4273(m, aX)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aW
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if b5 == b4 {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = v + 16
au:
	b6 = *(*int32)(unsafe.Add(a, _consts[99]))
	if bZ == b6 {
		goto Y
	}
	Q = b + 168
	aY = 0
	b7 = m.G0
	aZ = 48
	e = b7 - aZ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aY)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b8)
	Fn11411(m, e+36, e+47)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cK
	m.G0 = e + aZ
aw:
	S = b + 168
	cL = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	a1 = 1
	goto n
at:
	w = b + 168
	R = Fn12722(m, 8)
	a = m.M
	if R != 0 {
		goto ax
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn11406(m, v+4)
	a = m.M
	goto v
ax:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(R))) = 19765396
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a0)
	goto aw
X:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto ay
	}
	ae = 1
w:
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bb + 1
az:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bc
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if ci == bd {
		goto a
	}
	if ad == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if be == 0 {
		goto aB
	}
	m.T0[be].(func(*base.Module, int32))(m, ad)
	a = m.M
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ck == 0 {
		goto a
	}
	Fn12726(m, ad)
	a = m.M
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto a
x:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cd != 1 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ce != 0 {
		goto x
	}
	a5 = b + 152
	goto V
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = Fn12723(m, r)
	a = m.M
	if T == 0 {
		goto R
	}
	if r == 0 {
		ae = T
		goto w
	}
	base.MemoryCopy(m, T, cj, r)
	ae = T
	goto w
aA:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(cl < cm) {
		Fn8601(m, z)
		a = m.M
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
}
func Fn11106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bF, d, bG, u, Q, E, i, F, k, an, R, S, ao, ap, aq, f int32
	var v, ar, as, at, bH, au, av, T, G, bI, l, aw, U, V, bJ, b int32
	var ax, W, w, bK, n, x, H, I, X, ay, az, aA, aB, aC, aD, aE int32
	var Y, aF, aG, bL, aH, aI, J, K, L, bM, aJ, Z, aa, aK, ab, aL int32
	var e, h, o, aM, aN, aO, aP, aQ, y, bN, aR, aS, z, bO, aT, aU int32
	var aV, aW, aX, ac, ad, aY, aZ, a0, a1, ae, p, q, a2, a3, bP, a4 int32
	var bQ, a5, bR, a6, a7, bS, a8, a9, bT, g, r, ba, af, bb, bc, A int32
	var B, bU, bd, be, C, bV, bf, bg, bh, bi, bj, ag, ah, bk, bl, bm int32
	var bn, ai, s, t, bo, bp, bW, bq, bX, br, bY, bs, aj, bt, bu, bv int32
	var bZ, bw, bx, N, by, j, ak, bz, b0, bA, D, bB, b1, b2, bC, al int32
	var am, b3, c int32
	var O, bD, P, bE int64
	_, _ = bO, bV
	bF = m.G0
	d = bF - 32
	m.G0 = d
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bG != 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = Q
	i = u
p:
	F = i + 4
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	if k == 0 {
		goto q
	}
	an = k << 2
	R = 0
	S = F
r:
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	ap = (base.B2i32(uint32(ao) < uint32(l1)) - base.B2i32(uint32(l1) < uint32(ao))) & 255
	if ap == 1 {
		goto s
	}
	if ap != 0 {
		f = R
		goto d
	}
c:
	m.G0 = d + 32
	return
t:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8594(m, 19623176, 97, 19623224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8672(m, 19631636, 43, 19620356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8594(m, 19620372, 107, 19620428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bC = 0
	al = 11
	am = 19622632
	b3 = m.G0
	c = b3 - 32
	m.G0 = c
	if uint32(al) < uint32(n) {
		goto z
	}
	P = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bC) <= uint32(n) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b2 + 1
	goto c
o:
	D = Fn12723(m, 52)
	a = m.M
	if D == 0 {
		goto t
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+50)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l1
	goto a
e:
	j = Fn12723(m, 100)
	a = m.M
	if j == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = u
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	bz = Q + 1
	if bz == ak {
		goto v
	}
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+48)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	if by != Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bx
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(N)+48)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	goto a
D:
	aJ = 0
	Z = aJ
	aa = aB
	aK = i
	ab = H
	aL = aJ
	e = aH
E:
	if aL != Z {
		goto x
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+48)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if uint32(o) < 11 {
		goto F
	}
	aM = Z + 1
	if uint32(h) < 5 {
		a7 = 4
		goto f
	}
	switch h + -5 {
	case 0:
		a7 = h
		goto f
	case 1:
		a8 = 0
		a9 = 5
		goto G
	default:
	}
	a8 = h + -7
	a9 = 6
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn11109(m, d+12, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = bT
	r = a8
H:
	ba = g + 4
	af = r << 2
	bb = ba + af
	bc = 1
	A = r + bc
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	bU = B + bc
	if uint32(B) <= uint32(r) {
		goto g
	}
	bd = 2
	be = A << (uint(bd) % 32)
	C = (B - r) << (uint(bd) % 32)
	bV = base.B2i32(C == 0)
	if C == 0 {
		goto I
	}
	base.MemoryCopy(m, ba+be, bb, C)
I:
	if C == 0 {
		goto g
	}
	bf = g + 52
	base.MemoryCopy(m, bf+af+8, bf+be, C)
g:
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(bU)
	bg = 2
	*(*int32)(unsafe.Add(a, uint32(g+A<<(uint(bg)%32))+52)) = ab
	bh = B + bg
	if uint32(bh) <= uint32(A) {
		goto h
	}
	bi = B - r
	bj = (bi + 1) & 3
	if bj == 0 {
		ai = A
		goto J
	}
	ag = g + af + 56
	ah = A
	bk = bj
K:
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*uint16)(unsafe.Add(a, uint32(bl)+48)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(bl))) = g
	bm = ah + 1
	bn = bk + -1
	if bn != 0 {
		ag = ag + 4
		ah = bm
		bk = bn
		goto K
	}
	ai = bm
J:
	if uint32(bi) < 3 {
		goto h
	}
	s = g + ai<<2 + 64
	t = ai
L:
	bo = *(*int32)(unsafe.Add(a, uint32(s+-12)))
	*(*uint16)(unsafe.Add(a, uint32(bo)+48)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(bo))) = g
	bp = *(*int32)(unsafe.Add(a, uint32(s+-8)))
	bW = t + 1
	*(*uint16)(unsafe.Add(a, uint32(bp)+48)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(bp))) = g
	bq = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	bX = t + 2
	*(*uint16)(unsafe.Add(a, uint32(bq)+48)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(bq))) = g
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	bY = t + 3
	*(*uint16)(unsafe.Add(a, uint32(br)+48)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(br))) = g
	bs = t + 4
	if bh != bs {
		s = s + 16
		t = bs
		goto L
	}
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bw != 0 {
		Z = bZ
		aa = bt
		aK = aj
		ab = bv
		aL = bu
		e = bw
		goto E
	}
	bx = bt
	N = bv
	by = bu
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(F+K<<2))) = l1
	bM = J + 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(bM)
	goto a
M:
	aI = 0
	J = aI
	K = aI
	L = i + 50
	goto b
i:
	az = 2
	aA = F + X<<(uint(az)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = ay << (uint(az) % 32)
	if aC == 0 {
		goto N
	}
	aD = 4
	base.MemoryCopy(m, H+aD, aA+aD, aC)
N:
	*(*uint16)(unsafe.Add(a, uint32(i)+50)) = uint16(X)
	aE = I + 4
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if uint32(Y) <= uint32(x) {
		goto j
	}
	aF = (Y - x) << 2
	if aF == 0 {
		goto j
	}
	aG = aE + x<<2
	base.MemoryCopy(m, aG+4, aG, aF)
j:
	*(*int32)(unsafe.Add(a, uint32(aE+x<<2))) = l1
	bL = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(I)+50)) = uint16(bL)
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH != 0 {
		goto D
	}
	bx = aB
	N = H
	by = 0
	goto e
k:
	w = Fn12723(m, 52)
	a = m.M
	if w == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	n = bK + (W ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(w)+50)) = uint16(n)
	if 12 <= uint32(n) {
		goto y
	}
	x = ax
	H = w
	I = w
	X = W
	ay = n
	goto i
O:
	ax = f + -7
	W = 6
	goto k
l:
	G = Fn12723(m, 52)
	a = m.M
	if G == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	l = bI + (T ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(G)+50)) = uint16(l)
	if 12 <= uint32(l) {
		goto P
	}
	x = f
	H = G
	I = i
	X = T
	ay = l
	goto i
Q:
	if uint32(k) <= uint32(f) {
		J = k
		K = f
		L = v
		goto b
	}
	au = (k - f) << 2
	if au == 0 {
		J = k
		K = f
		L = v
		goto b
	}
	av = F + f<<2
	base.MemoryCopy(m, av+4, av, au)
	J = k
	K = f
	L = v
	goto b
m:
	bH = *(*int32)(unsafe.Add(a, uint32(i+at<<2)+52))
	E = E + -1
	i = bH
	goto p
q:
	as = 0
	if E == as {
		goto M
	}
	at = as
	goto m
d:
	if E != 0 {
		at = f
		goto m
	}
	v = i + 50
	if uint32(k) < 11 {
		goto Q
	}
	ar = 5
	if uint32(f) < uint32(ar) {
		T = 4
		goto l
	}
	switch f + -5 {
	case 0:
		T = f
		goto l
	case 1:
		ax = 0
		W = ar
		goto k
	default:
		goto O
	}
R:
	f = k
	goto d
s:
	aq = an + -4
	if aq != 0 {
		an = aq
		R = R + 1
		S = S + 4
		goto r
	}
	goto R
P:
	aw = 0
	U = 11
	V = 19622632
	bJ = m.G0
	b = bJ - 32
	m.G0 = b
	if uint32(U) < uint32(l) {
		goto S
	}
	O = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aw) <= uint32(l) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn11109(m, d+12, d)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bS
	r = h
	goto H
F:
	aN = e + 4
	aO = h << 2
	aP = aN + aO
	aQ = 1
	y = h + aQ
	bN = o + aQ
	if uint32(o) <= uint32(h) {
		goto n
	}
	aR = 2
	aS = y << (uint(aR) % 32)
	z = (o - h) << (uint(aR) % 32)
	bO = base.B2i32(z == 0)
	if z == 0 {
		goto U
	}
	base.MemoryCopy(m, aN+aS, aP, z)
U:
	if z == 0 {
		goto n
	}
	aT = e + 52
	base.MemoryCopy(m, aT+aO+8, aT+aS, z)
n:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(bN)
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(e+y<<(uint(aU)%32))+52)) = ab
	aV = o + aU
	if uint32(aV) <= uint32(y) {
		goto a
	}
	aW = o - h
	aX = (aW + 1) & 3
	if aX == 0 {
		ae = y
		goto V
	}
	ac = y
	ad = e + h<<2 + 56
	aY = aX
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+48)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	a0 = ac + 1
	a1 = aY + -1
	if a1 != 0 {
		ac = a0
		ad = ad + 4
		aY = a1
		goto W
	}
	ae = a0
V:
	if uint32(aW) < 3 {
		goto a
	}
	p = ae
	q = ae<<2 + e + 64
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(q+-12)))
	*(*uint16)(unsafe.Add(a, uint32(a2)+48)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(a2))) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	bP = p + 1
	*(*uint16)(unsafe.Add(a, uint32(a3)+48)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(a3))) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	bQ = p + 2
	*(*uint16)(unsafe.Add(a, uint32(a4)+48)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(a4))) = e
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bR = p + 3
	*(*uint16)(unsafe.Add(a, uint32(a5)+48)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(a5))) = e
	a6 = p + 4
	if aV != a6 {
		p = a6
		q = q + 16
		goto X
	}
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	bE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bv, d, aB, C, x, D, bw, bx, by, O, bz, X, Y, b, aC, aD int32
	var P, y, E, bA, F, Z, bB, G, s, bC, aa, bD, ab, bE, ac, bF int32
	var ad, bG, ae, bH, af, bI, ag, bJ, ah, ai, aE, H, bK, bL, aF, I int32
	var bM, bN, c, aj, z, J, bO, t, aG, bP, aH, bQ, aI, bR, aJ, bS int32
	var aK, bT, aL, bU, aM, bV, aN, bW, ak, Q, bX, bY, aO, g, bZ, l int32
	var al, aP, b0, b1, n, K, aQ, e, b2, u, aR, b3, aS, b4, aT, b5 int32
	var aU, b6, aV, b7, aW, b8, aX, b9, aY, ca, am, R, cb, cc, aZ, i int32
	var an, a0, cd, ce, j, cf, S, cg, A, L, ch, v, a1, ci, a2, cj int32
	var a3, ck, a4, cl, a5, cm, a6, cn, a7, co, a8, cp, ao, T, cq, cr int32
	var a9, h, cs, o, ap, ba, ct, cu, p, N, bb, f, cv, w, bc, cw int32
	var bd, cx, be, cy, bf, cz, bg, cA, bh, cB, bi, cC, bj, cD, aq, U int32
	var cE, cF, bk, k, ar, bl, cG, cH, as, B, cI, at, cJ, au, cK, av int32
	var cL, aw, cM, ax, cN, ay, cO, bm, bn, q, r, az, cP, aA, cQ, bo int32
	var bp, V, W, bq, br, bs, bt int32
	var cR, cS, cT, cU, cV, cW, cX, bu int64
	_, _, _, _ = bw, bA, cO, cQ
	bv = m.G0
	d = bv - 32
	m.G0 = d
	aB = l4 & 255
	if aB == 45 {
		goto B
	}
	if aB != 78 {
		X = l4
		Y = 1
		b = l3
		goto u
	}
	if l5 != 0 {
		goto C
	}
	bq = l3
	br = 11
	bu = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
a:
	m.G0 = d + 32
	return
p:
	if uint32(x) < uint32(l2) {
		goto E
	}
	az = x
F:
	if uint32(x) < uint32(l2) {
		goto G
	}
	V = az
	W = 6
q:
	bq = V
	br = W
	bu = base.I64_extend_i32_u(C)
	goto D
u:
	aC = X & 255
	if aC == 48 {
		goto H
	}
	if aC == 73 {
		goto I
	}
	if uint32((X+-49)&255) < 9 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
B:
	O = l3 + 1
	if uint32(O) < uint32(l2) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto a
C:
	C = l3 + 3
	x = l3 + 1
	D = l3 + 2
	bw = base.B2i32(uint32(l2) <= uint32(D))
	if uint32(l2) <= uint32(D) {
		goto p
	}
	if uint32(C) < uint32(x) {
		goto p
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if bx != 20065 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	X = bz
	Y = 0
	b = O
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
r:
	if uint32(y) < uint32(l2) {
		goto L
	}
	as = y
M:
	if uint32(l2) <= uint32(y) {
		goto m
	}
	B = 10
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if cI == 110 {
		goto N
	}
	q = B
	r = y
	goto c
v:
	p = d + 12
	N = b + 2
	if uint32(N) < uint32(l2) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bl == -1 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cG
	cX = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = bl
	goto a
Q:
	A = d + 12
	L = b + 2
	if uint32(L) < uint32(l2) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(A))) = 6
s:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba == -1 {
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ct
	cW = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
T:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	if S == 46 {
		goto Q
	}
	if S == 69 {
		goto v
	}
	if S == 101 {
		goto v
	}
	if 10 <= uint32((S+-48)&255) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
J:
	G = b + 1
	if uint32(G) < uint32(l2) {
		goto U
	}
	s = G
V:
	if uint32(l2) <= uint32(G) {
		j = s
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if 9 < uint32((bC+-48)&255) {
		c = G
		goto b
	}
	aa = b + 2
	if uint32(l2) <= uint32(aa) {
		j = s
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if 9 < uint32((bD+-48)&255) {
		c = aa
		goto b
	}
	ab = b + 3
	if uint32(l2) <= uint32(ab) {
		j = s
		goto h
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	if 9 < uint32((bE+-48)&255) {
		c = ab
		goto b
	}
	ac = b + 4
	if uint32(l2) <= uint32(ac) {
		j = s
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ac))))
	if 9 < uint32((bF+-48)&255) {
		c = ac
		goto b
	}
	ad = b + 5
	if uint32(l2) <= uint32(ad) {
		j = s
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ad))))
	if 9 < uint32((bG+-48)&255) {
		c = ad
		goto b
	}
	ae = b + 6
	if uint32(l2) <= uint32(ae) {
		j = s
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	if 9 < uint32((bH+-48)&255) {
		c = ae
		goto b
	}
	af = b + 7
	if uint32(l2) <= uint32(af) {
		j = s
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	if 9 < uint32((bI+-48)&255) {
		c = af
		goto b
	}
	ag = b + 8
	if uint32(l2) <= uint32(ag) {
		j = s
		goto h
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	if 10 <= uint32((bJ+-48)&255) {
		c = ag
		goto b
	}
	ah = b + 9
	ai = l3 + (Y ^ 1)
	aE = ai + 4300
	if uint32(aE) <= uint32(ah) {
		I = ah
		goto x
	}
	H = ah
W:
	if l2 != H {
		goto X
	}
	j = l2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Y:
	Z = l1 + y
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	cT = int64(*(*uint16)(unsafe.Add(a, uint32(Z+4))))
	if cR|(cS<<48|cT<<32) != 34186468354778734 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
H:
	F = b + 1
	if uint32(F) < uint32(l2) {
		goto T
	}
	goto w
I:
	if l5 != 0 {
		goto Z
	}
	if Y != 0 {
		goto aa
	}
	aD = 13
ab:
	q = aD
	r = b
	goto c
Z:
	P = b + 8
	y = b + 1
	E = b + 7
	bA = base.B2i32(uint32(l2) <= uint32(E))
	if uint32(l2) <= uint32(E) {
		goto r
	}
	if uint32(y) <= uint32(P) {
		goto Y
	}
	goto r
aa:
	aD = 11
	goto ab
U:
	s = l2
	goto V
y:
	n = d + 12
	K = c + 1
	if uint32(K) < uint32(l2) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = 6
o:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 == -1 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cd
	cV = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto a
ae:
	z = d + 12
	J = c + 1
	if uint32(J) < uint32(l2) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(z))) = 6
t:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP == -1 {
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b0
	cU = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai + 4301
	goto a
b:
	if uint32(l2) <= uint32(c) {
		goto ai
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if aj == 46 {
		goto ae
	}
	if aj == 69 {
		goto y
	}
	if aj == 101 {
		goto y
	}
ai:
	j = c
	goto h
x:
	if uint32(l2) <= uint32(I) {
		c = I
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[162]))))
	if bN != 0 {
		goto ah
	}
	c = I
	goto b
aj:
	I = aE
	goto x
X:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[162]))))
	if bL != 1 {
		c = H
		goto b
	}
	aF = H + 1
	if -4291-ai+aF != 9 {
		H = aF
		goto W
	}
	goto aj
af:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 9 < uint32((bO+-48)&255) {
		goto ak
	}
	t = l2 + (J ^ -1)
	if t == 0 {
		l = l2
		goto i
	}
	aG = c + 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aG))))
	if 9 < uint32((bP+-48)&255) {
		g = aG
		goto d
	}
	if t == 1 {
		l = l2
		goto i
	}
	aH = c + 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aH))))
	if 9 < uint32((bQ+-48)&255) {
		g = aH
		goto d
	}
	if t == 2 {
		l = l2
		goto i
	}
	aI = c + 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if 9 < uint32((bR+-48)&255) {
		g = aI
		goto d
	}
	if t == 3 {
		l = l2
		goto i
	}
	aJ = c + 5
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	if 9 < uint32((bS+-48)&255) {
		g = aJ
		goto d
	}
	if t == 4 {
		l = l2
		goto i
	}
	aK = c + 6
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aK))))
	if 9 < uint32((bT+-48)&255) {
		g = aK
		goto d
	}
	if t == 5 {
		l = l2
		goto i
	}
	aL = c + 7
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	if 9 < uint32((bU+-48)&255) {
		g = aL
		goto d
	}
	if t == 6 {
		l = l2
		goto i
	}
	aM = c + 8
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	if 9 < uint32((bV+-48)&255) {
		g = aM
		goto d
	}
	if t == 7 {
		l = l2
		goto i
	}
	aN = c + 9
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if 10 <= uint32((bW+-48)&255) {
		g = aN
		goto d
	}
	ak = c + 10
	if uint32(l2) <= uint32(ak) {
		g = ak
		goto d
	}
	Q = ak
al:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[162]))))
	if bY != 1 {
		g = Q
		goto d
	}
	aO = Q + 1
	if l2 != aO {
		Q = aO
		goto al
	}
	l = l2
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	goto t
am:
	Fn11272(m, z, l1, l2, g+1)
	a = m.M
	goto t
d:
	if uint32(l2) <= uint32(g) {
		goto an
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if bZ|32 == 101 {
		goto am
	}
an:
	l = g
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(z))) = 13
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ac:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	switch aQ + -43 {
	case 0, 2:
		goto ao
	default:
	}
	if uint32((aQ+-48)&255) < 10 {
		e = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	goto o
z:
	if uint32(e) < uint32(l2) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 6
	goto o
ao:
	e = c + 2
	goto z
ap:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	if 9 < uint32((b2+-48)&255) {
		goto aq
	}
	u = l2 + (e ^ -1)
	if u == 0 {
		goto k
	}
	aR = e + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	if 9 < uint32((b3+-48)&255) {
		i = aR
		goto e
	}
	if u == 1 {
		goto k
	}
	aS = e + 2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	if 9 < uint32((b4+-48)&255) {
		i = aS
		goto e
	}
	if u == 2 {
		goto k
	}
	aT = e + 3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aT))))
	if 9 < uint32((b5+-48)&255) {
		i = aT
		goto e
	}
	if u == 3 {
		goto k
	}
	aU = e + 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aU))))
	if 9 < uint32((b6+-48)&255) {
		i = aU
		goto e
	}
	if u == 4 {
		goto k
	}
	aV = e + 5
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	if 9 < uint32((b7+-48)&255) {
		i = aV
		goto e
	}
	if u == 5 {
		goto k
	}
	aW = e + 6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aW))))
	if 9 < uint32((b8+-48)&255) {
		i = aW
		goto e
	}
	if u == 6 {
		goto k
	}
	aX = e + 7
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aX))))
	if 9 < uint32((b9+-48)&255) {
		i = aX
		goto e
	}
	if u == 7 {
		goto k
	}
	aY = e + 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aY))))
	if 10 <= uint32((ca+-48)&255) {
		i = aY
		goto e
	}
	am = e + 9
	if uint32(l2) <= uint32(am) {
		i = am
		goto e
	}
	R = am
ar:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[162]))))
	if cc != 1 {
		i = R
		goto e
	}
	aZ = R + 1
	if l2 != aZ {
		R = aZ
		goto ar
	}
k:
	i = l2
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	goto o
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	goto o
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
R:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	if 9 < uint32((ch+-48)&255) {
		goto as
	}
	v = l2 + (L ^ -1)
	if v == 0 {
		o = l2
		goto j
	}
	a1 = b + 3
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1))))
	if 9 < uint32((ci+-48)&255) {
		h = a1
		goto f
	}
	if v == 1 {
		o = l2
		goto j
	}
	a2 = b + 4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a2))))
	if 9 < uint32((cj+-48)&255) {
		h = a2
		goto f
	}
	if v == 2 {
		o = l2
		goto j
	}
	a3 = b + 5
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3))))
	if 9 < uint32((ck+-48)&255) {
		h = a3
		goto f
	}
	if v == 3 {
		o = l2
		goto j
	}
	a4 = b + 6
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a4))))
	if 9 < uint32((cl+-48)&255) {
		h = a4
		goto f
	}
	if v == 4 {
		o = l2
		goto j
	}
	a5 = b + 7
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a5))))
	if 9 < uint32((cm+-48)&255) {
		h = a5
		goto f
	}
	if v == 5 {
		o = l2
		goto j
	}
	a6 = b + 8
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a6))))
	if 9 < uint32((cn+-48)&255) {
		h = a6
		goto f
	}
	if v == 6 {
		o = l2
		goto j
	}
	bs = 9
	a7 = b + bs
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	if uint32(bs) < uint32((co+-48)&255) {
		h = a7
		goto f
	}
	if v == 7 {
		o = l2
		goto j
	}
	bt = 10
	a8 = b + bt
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a8))))
	if uint32(bt) <= uint32((cp+-48)&255) {
		h = a8
		goto f
	}
	ao = b + 11
	if uint32(l2) <= uint32(ao) {
		h = ao
		goto f
	}
	T = ao
at:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[162]))))
	if cr != 1 {
		h = T
		goto f
	}
	a9 = T + 1
	if l2 != a9 {
		T = a9
		goto at
	}
	o = l2
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	goto s
au:
	Fn11272(m, A, l1, l2, h+1)
	a = m.M
	goto s
f:
	if uint32(l2) <= uint32(h) {
		goto av
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if cs|32 == 101 {
		goto au
	}
av:
	o = h
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(A))) = 13
	goto s
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	switch bb + -43 {
	case 0, 2:
		goto aw
	default:
	}
	if uint32((bb+-48)&255) < 10 {
		f = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
	goto n
A:
	if uint32(f) < uint32(l2) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
	goto n
aw:
	f = b + 3
	goto A
ax:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	if 9 < uint32((cv+-48)&255) {
		goto ay
	}
	w = l2 + (f ^ -1)
	if w == 0 {
		goto l
	}
	bc = f + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bc))))
	if 9 < uint32((cw+-48)&255) {
		k = bc
		goto g
	}
	if w == 1 {
		goto l
	}
	bd = f + 2
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bd))))
	if 9 < uint32((cx+-48)&255) {
		k = bd
		goto g
	}
	if w == 2 {
		goto l
	}
	be = f + 3
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+be))))
	if 9 < uint32((cy+-48)&255) {
		k = be
		goto g
	}
	if w == 3 {
		goto l
	}
	bf = f + 4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bf))))
	if 9 < uint32((cz+-48)&255) {
		k = bf
		goto g
	}
	if w == 4 {
		goto l
	}
	bg = f + 5
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	if 9 < uint32((cA+-48)&255) {
		k = bg
		goto g
	}
	if w == 5 {
		goto l
	}
	bh = f + 6
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	if 9 < uint32((cB+-48)&255) {
		k = bh
		goto g
	}
	if w == 6 {
		goto l
	}
	bi = f + 7
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bi))))
	if 9 < uint32((cC+-48)&255) {
		k = bi
		goto g
	}
	if w == 7 {
		goto l
	}
	bj = f + 8
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bj))))
	if 10 <= uint32((cD+-48)&255) {
		k = bj
		goto g
	}
	aq = f + 9
	if uint32(l2) <= uint32(aq) {
		k = aq
		goto g
	}
	U = aq
az:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[162]))))
	if cF != 1 {
		k = U
		goto g
	}
	bk = U + 1
	if l2 != bk {
		U = bk
		goto az
	}
l:
	k = l2
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	goto n
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
L:
	as = l2
	goto M
m:
	q = 6
	r = as
	goto c
N:
	at = b + 2
	if uint32(l2) <= uint32(at) {
		goto m
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	if cJ != 102 {
		q = B
		r = at
		goto c
	}
	au = b + 3
	if uint32(l2) <= uint32(au) {
		goto m
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+au))))
	if cK != 105 {
		q = B
		r = au
		goto c
	}
	av = b + 4
	if uint32(l2) <= uint32(av) {
		goto m
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+av))))
	if cL != 110 {
		q = B
		r = av
		goto c
	}
	aw = b + 5
	if uint32(l2) <= uint32(aw) {
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aw))))
	if cM != 105 {
		q = B
		r = aw
		goto c
	}
	ax = b + 6
	if uint32(l2) <= uint32(ax) {
		goto m
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	if cN != 116 {
		q = B
		r = ax
		goto c
	}
	if uint32(l2) <= uint32(E) {
		q = 6
		r = as
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	cO = base.B2i32(ay == 121)
	if ay == 121 {
		goto aA
	}
	bm = E
aB:
	if ay == 121 {
		goto aC
	}
	bn = 10
aD:
	q = bn
	r = bm
	goto c
aA:
	bm = P
	goto aB
aC:
	bn = 6
	goto aD
E:
	az = l2
	goto F
G:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if cP != 97 {
		V = x
		W = 10
		goto q
	}
	if uint32(l2) <= uint32(D) {
		V = az
		W = 6
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	cQ = base.B2i32(aA == 78)
	if aA == 78 {
		goto aE
	}
	bo = 10
aF:
	if aA == 78 {
		goto aG
	}
	bp = D
aH:
	V = bp
	W = bo
	goto q
aE:
	bo = 6
	goto aF
aG:
	bp = C
	goto aH
}
