//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p16"
	"unsafe"
)

func Fn159(m *base.Module, l0 int32) int32 {
	a := m.M
	var bS, bT, bU, z, ad, bV, bW, gT, bX, bY, bZ, b0, gU, b1, b2, gV int32
	var b3, gW, gX, gY, b4, gZ, g0, g1, aC, g2, b5, g3, b6, b7, aD, aE int32
	var g4, aF, A, b8, b9, aG, ae, g5, ca, g6, cb, o, g7, g8, cc, cd int32
	var g9, ha, hb, ce, cf, cg, hc, hd, B, C, he, ch, hf, ci, hg, cj int32
	var D, ck, hh, cl, cm, E, af, cn, co, hi, cp, cq, cr, cs, hj, hk int32
	var hl, ct, cu, hm, F, ag, cv, cw, hn, cx, cy, cz, cA, ho, hp, G int32
	var hq, hr, hs, cB, cC, ht, cD, hu, hv, H, ah, cE, cF, hw, cG, cH int32
	var cI, cJ, hx, hy, cK, hz, g, hA, hB, cL, cM, hC, aH, cN, hD, hE int32
	var cO, hF, cP, hG, cQ, hH, cR, cS, hI, cT, hJ, cU, hK, hL, hM, aI int32
	var hN, cV, hO, cW, cX, hP, cY, hQ, cZ, hR, c0, c1, c2, I, ai, c3 int32
	var c4, hS, c5, c6, c7, c8, hT, c9, hU, da, hV, aJ, hW, db, hX, hY int32
	var hZ, aK, h0, dc, h1, dd, de, h2, h3, h4, aj, J, h5, df, h6, dg int32
	var h7, dh, K, di, h8, dj, dk, L, ak, dl, dm, h9, dn, do, dp, dq int32
	var ia, dr, ib, ds, aL, ic, id, ie, aM, ig, dt, ih, du, dv, dw, dx int32
	var N, al, dy, dz, ii, dA, dB, dC, dD, ij, ik, dE, k, O, dF, dG int32
	var il, im, in, aN, io, dH, ip, dI, dJ, dK, iq, ir, is, aO, it, dL int32
	var iu, dM, dN, aP, dO, dP, iv, iw, ix, aQ, iy, dQ, iz, dR, dS, dT int32
	var iA, iB, iC, aR, iD, dU, iE, dV, dW, aS, iF, aT, iG, iH, p, am int32
	var dX, dY, dZ, d0, b, aU, P, an, iI, ao, iJ, iK, iL, iM, iN, iO int32
	var d1, iP, iQ, iR, d2, iS, iT, aV, d3, d4, aW, aX, d5, aY, d6, aZ int32
	var d7, iU, d8, iV, iW, d9, iX, iY, h, iZ, a0, i0, i1, q, ap, ea int32
	var eb, ec, ed, c, a1, Q, aq, i2, ar, i3, i4, i5, i6, i7, i8, ee int32
	var i9, ja, jb, ef, jc, jd, a2, eg, eh, a3, a4, ei, a5, ej, a6, ek int32
	var je, el, jf, jg, em, jh, ji, r, jj, en, jk, eo, jl, ep, jm, R int32
	var eq, er, jn, jo, jp, a7, jq, es, jr, et, eu, ev, js, jt, ju, a8 int32
	var jv, ew, jw, ex, ey, a9, jx, ba, jy, jz, s, as, ez, eA, eB, eC int32
	var d, bb, S, at, jA, au, jB, jC, jD, jE, jF, jG, eD, jH, jI, jJ int32
	var eE, jK, jL, bc, eF, eG, bd, be, eH, bf, eI, bg, eJ, jM, eK, jN int32
	var jO, eL, jP, jQ, t, jR, eM, jS, eN, jT, eO, jU, T, eP, eQ, jV int32
	var jW, jX, bh, jY, eR, jZ, eS, eT, eU, j0, j1, j2, bi, j3, eV, j4 int32
	var eW, eX, bj, j5, bk, j6, j7, u, av, eY, eZ, e0, e1, e, bl, U int32
	var aw, j8, ax, j9, ka, kb, kc, kd, ke, e2, kf, kg, kh, e3, ki, kj int32
	var bm, e4, e5, bn, bo, e6, bp, e7, bq, e8, kk, e9, kl, km, fa, kn int32
	var ko, v, kp, fb, kq, fc, kr, fd, ks, fe, kt, ku, kv, br, kw, ff int32
	var kx, fg, fh, fi, fj, fk, ky, kz, kA, bs, kB, fl, kC, fm, fn, fo int32
	var kD, kE, kF, bt, kG, fp, kH, fq, fr, bu, kI, l, kJ, kK, bv, kL int32
	var kM, w, ay, fs, ft, fu, fv, f, bw, V, az, kN, aA, kO, kP, kQ int32
	var kR, kS, kT, fw, kU, kV, kW, fx, kX, kY, bx, fy, fz, by, bz, fA int32
	var bA, fB, bB, fC, kZ, fD, k0, k1, fE, k2, k3, x, k4, fF, k5, fG int32
	var k6, fH, k7, fI, k8, k9, la, bC, lb, fJ, lc, fK, fL, fM, ld, W int32
	var le, lf, fN, lg, fO, lh, fP, li, fQ, lj, lk, ll, bD, lm, fR, ln int32
	var fS, fT, fU, lo, X, lp, lq, fV, lr, fW, ls, fX, lt, bE, lu, fY int32
	var lv, fZ, lw, f0, f1, lx, n, f2, ly, i, f3, lz, lA, f4, f5, f6 int32
	var lB, lC, lD, bF, lE, f7, lF, f8, f9, ga, lG, lH, lI, bG, lJ, gb int32
	var lK, gc, gd, bH, lL, ge, lM, lN, lO, bI, lP, gf, lQ, gg, gh, lR int32
	var lS, lT, Y, gi, Z, lU, gj, lV, gk, lW, gl, aa, gm, lX, gn, lY int32
	var gp, lZ, gq, l1, l2, l3, bJ, l4, gr, l5, gs, gt, gu, bK, l6, bL int32
	var gv, bM, gw, gx, ab, gy, l7, l8, l9, j, ma, ac, mb, mc, gz, md int32
	var gA, me, gB, mf, gC, mg, mh, mi, bN, mj, gD, mk, gE, gF, gG, gH int32
	var ml, gI, mm, gJ, mn, aB, gK, mo, bO, gL, mp, gM, gN, gO, mq, y int32
	var mr, ms, gP, mt, gQ, mu, gR, gS, bP, bQ, bR int32
	var mv int64
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 9
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 19571184
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 19571232
	bS = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	switch bS + -256 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	if bS != 345 {
		gn = 0
		goto B
	}
	dj = l0 + 88
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk + 1
	if dk == 4000 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 0 {
		goto ak
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bR + -1
	return bQ
s:
	bQ = 0
	bR = bP
	goto r
D:
	mq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn5197(m, mq, 12)
	a = m.M
	if y == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	*(*int32)(unsafe.Add(a, uint32(y+4))) = gO
al:
	if y == 0 {
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mr != 0 {
		goto E
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bQ = y
	bR = ms
	goto r
F:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = hm
	bP = gN
	goto s
G:
	gL = l0 + 88
	mp = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = mp + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	if bO != 0 {
		gO = bO
		goto D
	}
	gN = gM
	goto F
j:
	gK = l0 + 88
	mo = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = mo + -1
	gO = aB
	goto D
a:
	mn = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	gN = mn + -1
	goto F
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	lY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lY != 0 {
		goto a
	}
	gp = Fn166(m, l0)
	a = m.M
	if gp != 0 {
		aB = gp
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lZ != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gq != l1 {
		bJ = gq
		goto am
	}
	l2 = Fn64(m, l0)
	a = m.M
	if l2 < 0 {
		goto an
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = l3
am:
	l4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gr = *(*int32)(unsafe.Add(a, uint32(l4+bJ<<2)))
	l5 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if l5 != 4 {
		gs = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bJ + 1
	gs = gr
ao:
	gt = gs
ap:
	if gt == 0 {
		goto aq
	}
	gu = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bK+-1 < gu {
		ab = gu
		goto H
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = bK<<2 + l6 + -4
	gv = bK
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	gw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(gw+-4) < 3 {
		goto as
	}
	if gw != 0 {
		ab = bM
		goto H
	}
as:
	gx = gv + -1
	if 0 < gx {
		bL = bL + -4
		gv = gx
		goto ar
	}
	ab = bM
H:
	if ab == 0 {
		goto a
	}
	gy = 20
	l7 = *(*int32)(unsafe.Add(a, uint32(ab+gy)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l0+gy)))
	j = Fn5197(m, l9, 48)
	a = m.M
	if j == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 26
	*(*int32)(unsafe.Add(a, uint32(j+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(j+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(j+36))) = hu
	*(*int32)(unsafe.Add(a, uint32(j+32))) = hv
at:
	if j != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
au:
	ma = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = Fn3888(m, 1, ma)
	a = m.M
	if ac == 0 {
		goto av
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = j
av:
	if ac == 0 {
		goto aw
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mc == 0 {
		aB = ac
		goto j
	}
aw:
	gz = 0
	md = *(*int32)(unsafe.Add(a, _consts[0]))
	gA = *(*int32)(unsafe.Add(a, uint32(md+88)))
	if gA == gz {
		gB = gz
		goto ax
	}
	me = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	gB = me
ax:
	if gB != 0 {
		goto k
	}
	bO = ac
	goto G
aj:
	c1 = l0 + 88
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2 + 1
	if c2 == 4000 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I != 0 {
		goto ay
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cl = l0 + 88
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm + 1
	if cm == 4000 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto az
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bT = l0 + 88
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU + 1
	if bU == 4000 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto aA
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b1 = 0
	b2 = l0 + 60
	gV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gV != 0 {
		D = b1
		goto l
	}
	b3 = l0 + 8
	gW = *(*int32)(unsafe.Add(a, uint32(b3)))
	gX = Fn160(m, l0)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gY != 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b4 != gZ {
		aC = b4
		goto aB
	}
	g0 = Fn64(m, l0)
	a = m.M
	if g0 < 0 {
		goto aC
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = g1
aB:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g2+aC<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if g3 != 0 {
		b6 = 0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC + 1
	b6 = b5
aD:
	b7 = b6
aE:
	if b7 == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if 1 <= aD {
		goto aF
	}
	cg = 0
aG:
	hc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hd = Fn3738(m, gX, cg, hc)
	a = m.M
	B = hd
m:
	C = B
N:
	if C == 0 {
		goto aH
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if he == 0 {
		D = C
		goto l
	}
aH:
	ch = 0
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*int32)(unsafe.Add(a, uint32(hf+88)))
	if ci == ch {
		cj = ch
		goto aI
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = hg
aI:
	if cj == 0 {
		D = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = 0
l:
	ck = l0 + 88
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = hh + -1
	return D
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gU, 16891482)
	a = m.M
	goto L
aA:
	ad = m.G0
	bV = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bW = 8192
	if uint32(bV+bW) < uint32(ad) {
		b0 = 0
		goto aJ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if gT != 0 {
		bY = 1
		bZ = bV
		goto aK
	}
	Fn4007(m, z)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bY = base.B2i32(uint32(ad) <= uint32(bX+bW))
	bZ = bX
aK:
	b0 = bY & base.B2i32(uint32(bZ+-16384) <= uint32(ad))
aJ:
	m.G0 = ad
	if b0 == 0 {
		goto L
	}
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b3))) = gW
	D = b1
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b7 = 0
	goto aE
aF:
	aE = l0 + 20
	g4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = Fn3736(m, aD, g4)
	a = m.M
	if aF == 0 {
		C = 0
		goto N
	}
	A = 0
	b8 = l0 + 72
	b9 = aD
	aG = aF + 8
	ae = A
aL:
	g5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(g5+ae+4)))
	g6 = Fn9540(m, ca)
	a = m.M
	cb = 0
	o = Fn3391(m, ca, g6, cb)
	a = m.M
	if o == cb {
		B = A
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	g8 = Fn5198(m, g7, o)
	a = m.M
	if -1 < g8 {
		goto aM
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		B = A
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		B = A
		goto m
	}
	Fn2323(m, o)
	a = m.M
	C = 0
	goto N
aN:
	cg = aF
	goto aG
aM:
	g9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+ae)))
	hb = *(*int32)(unsafe.Add(a, uint32(aE)))
	ce = Fn3815(m, ha, o, hb)
	a = m.M
	if ce == 0 {
		B = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce
	cf = b9 + -1
	if cf != 0 {
		b9 = cf
		aG = aG + 4
		ae = ae + 8
		goto aL
	}
	goto aN
O:
	hk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hk == 0 {
		goto aO
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bP = hl
	goto s
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hj, 16891482)
	a = m.M
	goto O
az:
	af = m.G0
	cn = *(*int32)(unsafe.Add(a, uint32(E+788)))
	co = 8192
	if uint32(cn+co) < uint32(af) {
		cs = 0
		goto aP
	}
	hi = *(*int32)(unsafe.Add(a, uint32(E+792)))
	if hi != 0 {
		cq = 1
		cr = cn
		goto aQ
	}
	Fn4007(m, E)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(E+788)))
	cq = base.B2i32(uint32(af) <= uint32(cp+co))
	cr = cp
aQ:
	cs = cq & base.B2i32(uint32(cr+-16384) <= uint32(af))
aP:
	m.G0 = af
	if cs == 0 {
		goto O
	}
	goto J
aO:
	ct = l0 + 88
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu + 1
	hm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cu == 4000 {
		goto P
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if F != 0 {
		goto aR
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hp != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != hq {
		goto aS
	}
	hr = Fn64(m, l0)
	a = m.M
	if hr < 0 {
		goto k
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hs != 0 {
		goto a
	}
aS:
	cB = l0 + 88
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC + 1
	ht = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ht+G<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	hv = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	if cC == 4000 {
		goto R
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto aT
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ho = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ho, 16891482)
	a = m.M
	goto Q
aR:
	ag = m.G0
	cv = *(*int32)(unsafe.Add(a, uint32(F+788)))
	cw = 8192
	if uint32(cv+cw) < uint32(ag) {
		cA = 0
		goto aU
	}
	hn = *(*int32)(unsafe.Add(a, uint32(F+792)))
	if hn != 0 {
		cy = 1
		cz = cv
		goto aV
	}
	Fn4007(m, F)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(F+788)))
	cy = base.B2i32(uint32(ag) <= uint32(cx+cw))
	cz = cx
aV:
	cA = cy & base.B2i32(uint32(cz+-16384) <= uint32(ag))
aU:
	m.G0 = ag
	if cA == 0 {
		goto Q
	}
	goto P
S:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hy != 0 {
		goto u
	}
	cK = Fn161(m, l0)
	a = m.M
	if cK == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, 1, hz)
	a = m.M
	if g == 0 {
		goto aW
	}
	hA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = cK
aW:
	if g == 0 {
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if hB == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL == 0 {
		goto n
	}
	cM = l0 + 100
	hC = *(*int32)(unsafe.Add(a, uint32(cM)))
	aH = *(*int32)(unsafe.Add(a, uint32(g+cL<<2+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(aH+32)))
	if cN < hC {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	hD = *(*int32)(unsafe.Add(a, uint32(aH+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = hD
	mv = *(*int64)(unsafe.Add(a, uint32(aH+40)))
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = mv
n:
	if g == 0 {
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hE != 0 {
		goto T
	}
	cO = l0 + 88
	hF = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = hF + -1
aX:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cU != hK {
		aI = cU
		goto aY
	}
	hL = Fn64(m, l0)
	a = m.M
	if hL < 0 {
		goto aZ
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = hM
aY:
	hN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(hN+aI<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if hO != 4 {
		cW = 0
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI + 1
	cW = cV
a0:
	cX = cW
a1:
	if cX == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hP == 0 {
		aB = g
		goto j
	}
	cY = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*int32)(unsafe.Add(a, uint32(hQ+88)))
	if cZ == cY {
		c0 = cY
		goto a2
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	c0 = hR
a2:
	if c0 != 0 {
		goto k
	}
	aB = g
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hx, 16891482)
	a = m.M
	goto S
aT:
	ah = m.G0
	cE = *(*int32)(unsafe.Add(a, uint32(H+788)))
	cF = 8192
	if uint32(cE+cF) < uint32(ah) {
		cJ = 0
		goto a3
	}
	hw = *(*int32)(unsafe.Add(a, uint32(H+792)))
	if hw != 0 {
		cH = 1
		cI = cE
		goto a4
	}
	Fn4007(m, H)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(H+788)))
	cH = base.B2i32(uint32(ah) <= uint32(cG+cF))
	cI = cG
a4:
	cJ = cH & base.B2i32(uint32(cI+-16384) <= uint32(ah))
a3:
	m.G0 = ah
	if cJ == 0 {
		goto S
	}
	goto R
a5:
	cT = l0 + 88
	hJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = hJ + -1
	if g == 0 {
		goto t
	}
	goto aX
u:
	cS = l0 + 88
	hI = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = hI + -1
	goto t
T:
	cP = 0
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(hG+88)))
	if cQ == cP {
		cR = cP
		goto a6
	}
	hH = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cR = hH
a6:
	if cR == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto u
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cX = 0
	goto a1
U:
	c9 = 0
	hU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hU != 0 {
		K = c9
		goto o
	}
	da = l0 + 8
	hV = *(*int32)(unsafe.Add(a, uint32(da)))
	aJ = Fn162(m, l0)
	a = m.M
	if aJ == 0 {
		goto v
	}
	hW = Fn163(m, l0)
	a = m.M
	if hW == 0 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if db != hX {
		aK = db
		goto a7
	}
	hY = Fn64(m, l0)
	a = m.M
	if hY < 0 {
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = hZ
a7:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(h0+aK<<2)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if h1 != 0 {
		dd = 0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aK + 1
	dd = dc
a9:
	de = dd
ba:
	if de == 0 {
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aJ != 0 {
		goto bb
	}
	h3 = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, h4, 16862781)
	a = m.M
	J = h3
V:
	if J == 0 {
		goto bc
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h5 == 0 {
		K = J
		goto o
	}
bc:
	df = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*int32)(unsafe.Add(a, uint32(h6+88)))
	if dg == df {
		dh = df
		goto bd
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	dh = h7
bd:
	if dh == 0 {
		K = J
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
o:
	di = l0 + 88
	h8 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = h8 + -1
	return K
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hT, 16891482)
	a = m.M
	goto U
ay:
	ai = m.G0
	c3 = *(*int32)(unsafe.Add(a, uint32(I+788)))
	c4 = 8192
	if uint32(c3+c4) < uint32(ai) {
		c8 = 0
		goto be
	}
	hS = *(*int32)(unsafe.Add(a, uint32(I+792)))
	if hS != 0 {
		c6 = 1
		c7 = c3
		goto bf
	}
	Fn4007(m, I)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(I+788)))
	c6 = base.B2i32(uint32(ai) <= uint32(c5+c4))
	c7 = c5
bf:
	c8 = c6 & base.B2i32(uint32(c7+-16384) <= uint32(ai))
be:
	m.G0 = ai
	if c8 == 0 {
		goto U
	}
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(da))) = hV
	K = c9
	goto o
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	de = 0
	goto ba
bb:
	aj = Fn5197(m, h2, 12)
	a = m.M
	if aj == 0 {
		J = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 3
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = aJ
	J = aj
	goto V
B:
	return gn
W:
	dr = 0
	ib = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ib != 0 {
		aa = dr
		goto h
	}
	ds = l0 + 8
	aL = *(*int32)(unsafe.Add(a, uint32(ds)))
	ic = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != ic {
		aM = aL
		goto bg
	}
	id = Fn64(m, l0)
	a = m.M
	if id < 0 {
		goto bh
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = ie
bg:
	ig = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(ig+aM<<2)))
	ih = *(*int32)(unsafe.Add(a, uint32(dt)))
	if ih != 7 {
		du = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aM + 1
	du = dt
bi:
	dv = du
bj:
	if dv == 0 {
		goto b
	}
	dw = l0 + 88
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx + 1
	if dx == 4000 {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto bk
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ia, 16891482)
	a = m.M
	goto W
ak:
	ak = m.G0
	dl = *(*int32)(unsafe.Add(a, uint32(L+788)))
	dm = 8192
	if uint32(dl+dm) < uint32(ak) {
		dq = 0
		goto bl
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(L+792)))
	if h9 != 0 {
		do = 1
		dp = dl
		goto bm
	}
	Fn4007(m, L)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(L+788)))
	do = base.B2i32(uint32(ak) <= uint32(dn+dm))
	dp = dn
bm:
	dq = do & base.B2i32(uint32(dp+-16384) <= uint32(ak))
bl:
	m.G0 = ak
	if dq == 0 {
		goto W
	}
	goto C
h:
	gm = l0 + 88
	lX = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = lX + -1
	gn = aa
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(ds))) = aL
	aa = dr
	goto h
bh:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dv = 0
	goto bj
Y:
	ik = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ik != 0 {
		goto c
	}
	dE = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(dE)))
	O = Fn164(m, l0)
	a = m.M
	if O == 0 {
		goto d
	}
	dF = 12
	dG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	il = *(*int32)(unsafe.Add(a, uint32(l0+dF)))
	if dG != il {
		aN = dG
		goto bn
	}
	im = Fn64(m, l0)
	a = m.M
	if im < 0 {
		goto bo
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = in
bn:
	io = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dH = *(*int32)(unsafe.Add(a, uint32(io+aN<<2)))
	ip = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ip != dF {
		dI = 0
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aN + 1
	dI = dH
bp:
	dJ = dI
bq:
	if dJ == 0 {
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dK != iq {
		aO = dK
		goto br
	}
	ir = Fn64(m, l0)
	a = m.M
	if ir < 0 {
		goto bs
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = is
br:
	it = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(it+aO<<2)))
	iu = *(*int32)(unsafe.Add(a, uint32(dL)))
	if iu != 16 {
		dM = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aO + 1
	dM = dL
bt:
	dN = dM
bu:
	if dN == 0 {
		goto d
	}
	aP = Fn165(m, l0)
	a = m.M
	if aP == 0 {
		goto d
	}
	dO = 12
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iv = *(*int32)(unsafe.Add(a, uint32(l0+dO)))
	if dP != iv {
		aQ = dP
		goto bv
	}
	iw = Fn64(m, l0)
	a = m.M
	if iw < 0 {
		goto bw
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = ix
bv:
	iy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(iy+aQ<<2)))
	iz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if iz != dO {
		dR = 0
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aQ + 1
	dR = dQ
bx:
	dS = dR
by:
	if dS == 0 {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dT != iA {
		aR = dT
		goto bz
	}
	iB = Fn64(m, l0)
	a = m.M
	if iB < 0 {
		goto bA
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = iC
bz:
	iD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(iD+aR<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(dU)))
	if iE != 35 {
		dV = 0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aR + 1
	dV = dU
bB:
	dW = dV
bC:
	if dW == 0 {
		goto d
	}
	aS = Fn165(m, l0)
	a = m.M
	if aS == 0 {
		goto d
	}
	if O != 0 {
		goto bD
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aT = Fn3888(m, 1, iF)
	a = m.M
	if aT != 0 {
		goto bE
	}
	h = 0
w:
	if h != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bF:
	if h != 0 {
		goto bG
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a0 = Fn3888(m, 1, iZ)
	a = m.M
	if a0 != 0 {
		goto bH
	}
	r = 0
x:
	if r == 0 {
		goto bI
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jj == 0 {
		n = r
		goto e
	}
bI:
	en = 0
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*int32)(unsafe.Add(a, uint32(jk+88)))
	if eo == en {
		ep = en
		goto bJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(eo+4)))
	ep = jl
bJ:
	if ep != 0 {
		goto f
	}
	i = r
g:
	f3 = l0 + 88
	lz = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = lz + -1
	lA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lA != 0 {
		goto b
	}
	f4 = i
bK:
	f5 = 8
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+f5)))
	lB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f6 != lB {
		bF = f6
		goto bL
	}
	lC = Fn64(m, l0)
	a = m.M
	if lC < 0 {
		goto bM
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bF = lD
bL:
	lE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f7 = *(*int32)(unsafe.Add(a, uint32(lE+bF<<2)))
	lF = *(*int32)(unsafe.Add(a, uint32(f7)))
	if lF != f5 {
		f8 = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bF + 1
	f8 = f7
bN:
	f9 = f8
bO:
	if f9 == 0 {
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ga != lG {
		bG = ga
		goto bP
	}
	lH = Fn64(m, l0)
	a = m.M
	if lH < 0 {
		goto bQ
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = lI
bP:
	lJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(lJ+bG<<2)))
	lK = *(*int32)(unsafe.Add(a, uint32(gb)))
	if lK != 51 {
		gc = 0
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bG + 1
	gc = gb
bR:
	gd = gc
bS:
	if gd == 0 {
		goto b
	}
	bH = Fn165(m, l0)
	a = m.M
	if bH == 0 {
		goto b
	}
	lL = Fn163(m, l0)
	a = m.M
	if lL == 0 {
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ge != lM {
		bI = ge
		goto bT
	}
	lN = Fn64(m, l0)
	a = m.M
	if lN < 0 {
		goto bU
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bI = lO
bT:
	lP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(lP+bI<<2)))
	lQ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if lQ != 0 {
		gg = 0
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bI + 1
	gg = gf
bV:
	gh = gg
bW:
	if gh == 0 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bH != 0 {
		goto bX
	}
	lS = 0
	lT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, lT, 16894478)
	a = m.M
	Z = lS
Z:
	if Z == 0 {
		goto bY
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lU == 0 {
		aa = Z
		goto h
	}
bY:
	gj = 0
	lV = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = *(*int32)(unsafe.Add(a, uint32(lV+88)))
	if gk == gj {
		gl = gj
		goto bZ
	}
	lW = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	gl = lW
bZ:
	if gl == 0 {
		aa = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ij = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ij, 16891482)
	a = m.M
	goto Y
bk:
	al = m.G0
	dy = *(*int32)(unsafe.Add(a, uint32(N+788)))
	dz = 8192
	if uint32(dy+dz) < uint32(al) {
		dD = 0
		goto b0
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N+792)))
	if ii != 0 {
		dB = 1
		dC = dy
		goto b1
	}
	Fn4007(m, N)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(N+788)))
	dB = base.B2i32(uint32(al) <= uint32(dA+dz))
	dC = dA
b1:
	dD = dB & base.B2i32(uint32(dC+-16384) <= uint32(al))
b0:
	m.G0 = al
	if dD == 0 {
		goto Y
	}
	goto X
b2:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	i = 0
	goto g
e:
	f2 = l0 + 88
	ly = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = ly + -1
	f4 = n
	goto bK
c:
	f1 = l0 + 88
	lx = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = lx + -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(dE))) = k
	jm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jm != 0 {
		goto c
	}
	R = Fn164(m, l0)
	a = m.M
	if R == 0 {
		goto p
	}
	eq = 12
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jn = *(*int32)(unsafe.Add(a, uint32(l0+eq)))
	if er != jn {
		a7 = er
		goto b3
	}
	jo = Fn64(m, l0)
	a = m.M
	if jo < 0 {
		goto b4
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = jp
b3:
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	es = *(*int32)(unsafe.Add(a, uint32(jq+a7<<2)))
	jr = *(*int32)(unsafe.Add(a, uint32(es)))
	if jr != eq {
		et = 0
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7 + 1
	et = es
b5:
	eu = et
b6:
	if eu == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	js = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ev != js {
		a8 = ev
		goto b7
	}
	jt = Fn64(m, l0)
	a = m.M
	if jt < 0 {
		goto b8
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = ju
b7:
	jv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(jv+a8<<2)))
	jw = *(*int32)(unsafe.Add(a, uint32(ew)))
	if jw != 16 {
		ex = 0
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a8 + 1
	ex = ew
b9:
	ey = ex
ca:
	if ey == 0 {
		goto p
	}
	a9 = Fn165(m, l0)
	a = m.M
	if a9 == 0 {
		goto p
	}
	if R != 0 {
		goto cb
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ba = Fn3888(m, 1, jx)
	a = m.M
	if ba != 0 {
		goto cc
	}
	t = 0
y:
	if t == 0 {
		goto cd
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jR == 0 {
		n = t
		goto e
	}
cd:
	eM = 0
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = *(*int32)(unsafe.Add(a, uint32(jS+88)))
	if eN == eM {
		eO = eM
		goto ce
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	eO = jT
ce:
	if eO != 0 {
		goto f
	}
	i = t
	goto g
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dJ = 0
	goto bq
bs:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dN = 0
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dS = 0
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dW = 0
	goto bC
bE:
	iY = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = aP
	h = aT
	goto w
bD:
	iG = *(*int32)(unsafe.Add(a, uint32(O)))
	iH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn3888(m, iG+1, iH)
	a = m.M
	if p == 0 {
		h = 0
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if am < 2 {
		goto aa
	}
	dX = am + -1
	dY = 3
	dZ = dX & dY
	if uint32(am+-2) < uint32(dY) {
		d3 = 1
		d4 = 0
		goto cf
	}
	d0 = 0
	b = d0
	aU = d0
cg:
	P = 4
	an = p + P
	iI = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = O + P
	iJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+b)))
	*(*int32)(unsafe.Add(a, uint32(iI+b))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(an)))
	iM = *(*int32)(unsafe.Add(a, uint32(ao)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+b+P)))
	*(*int32)(unsafe.Add(a, uint32(iL+b+P))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(an)))
	d1 = 8
	iP = *(*int32)(unsafe.Add(a, uint32(ao)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+b+d1)))
	*(*int32)(unsafe.Add(a, uint32(iO+b+d1))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(an)))
	d2 = 12
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS+b+d2)))
	*(*int32)(unsafe.Add(a, uint32(iR+b+d2))) = iT
	aV = aU + P
	if dX&-4 != aV {
		b = b + 16
		aU = aV
		goto cg
	}
	if dZ == 0 {
		goto aa
	}
	d3 = aU + 5
	d4 = aV
cf:
	aX = d3
	aY = dZ
	aZ = d4
	aW = aX
	d5 = aY
	d6 = aZ
ch:
	d7 = 4
	iU = *(*int32)(unsafe.Add(a, uint32(p+d7)))
	d8 = d6 << 2
	iV = *(*int32)(unsafe.Add(a, uint32(O+d7)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+d8)))
	*(*int32)(unsafe.Add(a, uint32(iU+d8))) = iW
	d9 = d5 + -1
	if d9 != 0 {
		aX = aW + 1
		aY = d9
		aZ = aW
		aW = aX
		d5 = aY
		d6 = aZ
		goto ch
	}
aa:
	iX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(iX+am<<2+-4))) = aP
	h = p
	goto w
bH:
	ji = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aS
	r = a0
	goto x
bG:
	i0 = *(*int32)(unsafe.Add(a, uint32(h)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn3888(m, i0+1, i1)
	a = m.M
	if q == 0 {
		r = 0
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap < 2 {
		goto ab
	}
	ea = ap + -1
	eb = 3
	ec = ea & eb
	if uint32(ap+-2) < uint32(eb) {
		eg = 1
		eh = 0
		goto ci
	}
	ed = 0
	c = ed
	a1 = ed
cj:
	Q = 4
	aq = q + Q
	i2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = h + Q
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3+c)))
	*(*int32)(unsafe.Add(a, uint32(i2+c))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+c+Q)))
	*(*int32)(unsafe.Add(a, uint32(i5+c+Q))) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ee = 8
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+c+ee)))
	*(*int32)(unsafe.Add(a, uint32(i8+c+ee))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aq)))
	ef = 12
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+c+ef)))
	*(*int32)(unsafe.Add(a, uint32(jb+c+ef))) = jd
	a2 = a1 + Q
	if ea&-4 != a2 {
		c = c + 16
		a1 = a2
		goto cj
	}
	if ec == 0 {
		goto ab
	}
	eg = a1 + 5
	eh = a2
ci:
	a4 = eg
	a5 = ec
	a6 = eh
	a3 = a4
	ei = a5
	ej = a6
ck:
	ek = 4
	je = *(*int32)(unsafe.Add(a, uint32(q+ek)))
	el = ej << 2
	jf = *(*int32)(unsafe.Add(a, uint32(h+ek)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+el)))
	*(*int32)(unsafe.Add(a, uint32(je+el))) = jg
	em = ei + -1
	if em != 0 {
		a4 = a3 + 1
		a5 = em
		a6 = a3
		a3 = a4
		ei = a5
		ej = a6
		goto ck
	}
ab:
	jh = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(jh+ap<<2+-4))) = aS
	r = q
	goto x
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	jU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jU != 0 {
		goto c
	}
	T = Fn164(m, l0)
	a = m.M
	if T == 0 {
		goto q
	}
	eP = 12
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jV = *(*int32)(unsafe.Add(a, uint32(l0+eP)))
	if eQ != jV {
		bh = eQ
		goto cl
	}
	jW = Fn64(m, l0)
	a = m.M
	if jW < 0 {
		goto cm
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = jX
cl:
	jY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eR = *(*int32)(unsafe.Add(a, uint32(jY+bh<<2)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if jZ != eP {
		eS = 0
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bh + 1
	eS = eR
cn:
	eT = eS
co:
	if eT == 0 {
		goto q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eU != j0 {
		bi = eU
		goto cp
	}
	j1 = Fn64(m, l0)
	a = m.M
	if j1 < 0 {
		goto cq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bi = j2
cp:
	j3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(j3+bi<<2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if j4 != 35 {
		eW = 0
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bi + 1
	eW = eV
cr:
	eX = eW
cs:
	if eX == 0 {
		goto q
	}
	bj = Fn165(m, l0)
	a = m.M
	if bj == 0 {
		goto q
	}
	if T != 0 {
		goto ct
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bk = Fn3888(m, 1, j5)
	a = m.M
	if bk != 0 {
		goto cu
	}
	v = 0
z:
	if v == 0 {
		goto cv
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kp == 0 {
		n = v
		goto e
	}
cv:
	fb = 0
	kq = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*int32)(unsafe.Add(a, uint32(kq+88)))
	if fc == fb {
		fd = fb
		goto cw
	}
	kr = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	fd = kr
cw:
	if fd != 0 {
		goto f
	}
	i = v
	goto g
b4:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eu = 0
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ey = 0
	goto ca
cc:
	jQ = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = a9
	t = ba
	goto y
cb:
	jy = *(*int32)(unsafe.Add(a, uint32(R)))
	jz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn3888(m, jy+1, jz)
	a = m.M
	if s == 0 {
		t = 0
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as < 2 {
		goto ac
	}
	ez = as + -1
	eA = 3
	eB = ez & eA
	if uint32(as+-2) < uint32(eA) {
		eF = 1
		eG = 0
		goto cx
	}
	eC = 0
	d = eC
	bb = eC
cy:
	S = 4
	at = s + S
	jA = *(*int32)(unsafe.Add(a, uint32(at)))
	au = R + S
	jB = *(*int32)(unsafe.Add(a, uint32(au)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB+d)))
	*(*int32)(unsafe.Add(a, uint32(jA+d))) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(at)))
	jE = *(*int32)(unsafe.Add(a, uint32(au)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE+d+S)))
	*(*int32)(unsafe.Add(a, uint32(jD+d+S))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(at)))
	eD = 8
	jH = *(*int32)(unsafe.Add(a, uint32(au)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH+d+eD)))
	*(*int32)(unsafe.Add(a, uint32(jG+d+eD))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(at)))
	eE = 12
	jK = *(*int32)(unsafe.Add(a, uint32(au)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK+d+eE)))
	*(*int32)(unsafe.Add(a, uint32(jJ+d+eE))) = jL
	bc = bb + S
	if ez&-4 != bc {
		d = d + 16
		bb = bc
		goto cy
	}
	if eB == 0 {
		goto ac
	}
	eF = bb + 5
	eG = bc
cx:
	be = eF
	bf = eB
	bg = eG
	bd = be
	eH = bf
	eI = bg
cz:
	eJ = 4
	jM = *(*int32)(unsafe.Add(a, uint32(s+eJ)))
	eK = eI << 2
	jN = *(*int32)(unsafe.Add(a, uint32(R+eJ)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+eK)))
	*(*int32)(unsafe.Add(a, uint32(jM+eK))) = jO
	eL = eH + -1
	if eL != 0 {
		be = bd + 1
		bf = eL
		bg = bd
		bd = be
		eH = bf
		eI = bg
		goto cz
	}
ac:
	jP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	*(*int32)(unsafe.Add(a, uint32(jP+as<<2+-4))) = a9
	t = s
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	ks = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ks != 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fe != kt {
		br = fe
		goto cA
	}
	ku = Fn64(m, l0)
	a = m.M
	if ku < 0 {
		goto cB
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	br = kv
cA:
	kw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ff = *(*int32)(unsafe.Add(a, uint32(kw+br<<2)))
	kx = *(*int32)(unsafe.Add(a, uint32(ff)))
	if kx != 16 {
		fg = 0
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = br + 1
	fg = ff
cC:
	fh = fg
cD:
	if fh == 0 {
		goto i
	}
	fi = Fn165(m, l0)
	a = m.M
	if fi == 0 {
		goto i
	}
	fj = 12
	fk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ky = *(*int32)(unsafe.Add(a, uint32(l0+fj)))
	if fk != ky {
		bs = fk
		goto cE
	}
	kz = Fn64(m, l0)
	a = m.M
	if kz < 0 {
		goto cF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bs = kA
cE:
	kB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fl = *(*int32)(unsafe.Add(a, uint32(kB+bs<<2)))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if kC != fj {
		fm = 0
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bs + 1
	fm = fl
cG:
	fn = fm
cH:
	if fn == 0 {
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fo != kD {
		bt = fo
		goto cI
	}
	kE = Fn64(m, l0)
	a = m.M
	if kE < 0 {
		goto cJ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = kF
cI:
	kG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fp = *(*int32)(unsafe.Add(a, uint32(kG+bt<<2)))
	kH = *(*int32)(unsafe.Add(a, uint32(fp)))
	if kH != 35 {
		fq = 0
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bt + 1
	fq = fp
cK:
	fr = fq
cL:
	if fr == 0 {
		goto i
	}
	bu = Fn165(m, l0)
	a = m.M
	if bu == 0 {
		goto i
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn3888(m, 1, kI)
	a = m.M
	if l == 0 {
		goto cM
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = fi
cM:
	if l != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
cN:
	if l != 0 {
		goto cO
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bv = Fn3888(m, 1, kK)
	a = m.M
	if bv != 0 {
		goto cP
	}
	x = 0
A:
	if x == 0 {
		goto cQ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if k4 == 0 {
		n = x
		goto e
	}
cQ:
	fF = 0
	k5 = *(*int32)(unsafe.Add(a, _consts[0]))
	fG = *(*int32)(unsafe.Add(a, uint32(k5+88)))
	if fG == fF {
		fH = fF
		goto cR
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	fH = k6
cR:
	if fH != 0 {
		goto f
	}
	i = x
	goto g
cm:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eT = 0
	goto co
cq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eX = 0
	goto cs
cu:
	ko = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = bj
	v = bk
	goto z
ct:
	j6 = *(*int32)(unsafe.Add(a, uint32(T)))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = Fn3888(m, j6+1, j7)
	a = m.M
	if u == 0 {
		v = 0
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if av < 2 {
		goto ad
	}
	eY = av + -1
	eZ = 3
	e0 = eY & eZ
	if uint32(av+-2) < uint32(eZ) {
		e4 = 1
		e5 = 0
		goto cS
	}
	e1 = 0
	e = e1
	bl = e1
cT:
	U = 4
	aw = u + U
	j8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = T + U
	j9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+e)))
	*(*int32)(unsafe.Add(a, uint32(j8+e))) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(aw)))
	kc = *(*int32)(unsafe.Add(a, uint32(ax)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc+e+U)))
	*(*int32)(unsafe.Add(a, uint32(kb+e+U))) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aw)))
	e2 = 8
	kf = *(*int32)(unsafe.Add(a, uint32(ax)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+e+e2)))
	*(*int32)(unsafe.Add(a, uint32(ke+e+e2))) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(aw)))
	e3 = 12
	ki = *(*int32)(unsafe.Add(a, uint32(ax)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki+e+e3)))
	*(*int32)(unsafe.Add(a, uint32(kh+e+e3))) = kj
	bm = bl + U
	if eY&-4 != bm {
		e = e + 16
		bl = bm
		goto cT
	}
	if e0 == 0 {
		goto ad
	}
	e4 = bl + 5
	e5 = bm
cS:
	bo = e4
	bp = e0
	bq = e5
	bn = bo
	e6 = bp
	e7 = bq
cU:
	e8 = 4
	kk = *(*int32)(unsafe.Add(a, uint32(u+e8)))
	e9 = e7 << 2
	kl = *(*int32)(unsafe.Add(a, uint32(T+e8)))
	km = *(*int32)(unsafe.Add(a, uint32(kl+e9)))
	*(*int32)(unsafe.Add(a, uint32(kk+e9))) = km
	fa = e6 + -1
	if fa != 0 {
		bo = bn + 1
		bp = fa
		bq = bn
		bn = bo
		e6 = bp
		e7 = bq
		goto cU
	}
ad:
	kn = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(kn+av<<2+-4))) = bj
	v = u
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	k7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if k7 != 0 {
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fI != k8 {
		bC = fI
		goto cV
	}
	k9 = Fn64(m, l0)
	a = m.M
	if k9 < 0 {
		goto cW
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bC = la
cV:
	lb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(lb+bC<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if lc != 16 {
		fK = 0
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bC + 1
	fK = fJ
cX:
	fL = fK
cY:
	if fL == 0 {
		goto ae
	}
	fM = Fn165(m, l0)
	a = m.M
	if fM == 0 {
		goto ae
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = Fn3888(m, 1, ld)
	a = m.M
	if W == 0 {
		goto cZ
	}
	le = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(le))) = fM
cZ:
	if W == 0 {
		goto c0
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lf == 0 {
		n = W
		goto e
	}
c0:
	fN = 0
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	fO = *(*int32)(unsafe.Add(a, uint32(lg+88)))
	if fO == fN {
		fP = fN
		goto c1
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	fP = lh
c1:
	if fP != 0 {
		goto f
	}
	i = W
	goto g
cB:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fh = 0
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fn = 0
	goto cH
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fr = 0
	goto cL
cP:
	k3 = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bu
	x = bv
	goto A
cO:
	kL = *(*int32)(unsafe.Add(a, uint32(l)))
	kM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn3888(m, kL+1, kM)
	a = m.M
	if w == 0 {
		x = 0
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay < 2 {
		goto af
	}
	fs = ay + -1
	ft = 3
	fu = fs & ft
	if uint32(ay+-2) < uint32(ft) {
		fy = 1
		fz = 0
		goto c2
	}
	fv = 0
	f = fv
	bw = fv
c3:
	V = 4
	az = w + V
	kN = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = l + V
	kO = *(*int32)(unsafe.Add(a, uint32(aA)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+f)))
	*(*int32)(unsafe.Add(a, uint32(kN+f))) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(az)))
	kR = *(*int32)(unsafe.Add(a, uint32(aA)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+f+V)))
	*(*int32)(unsafe.Add(a, uint32(kQ+f+V))) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(az)))
	fw = 8
	kU = *(*int32)(unsafe.Add(a, uint32(aA)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU+f+fw)))
	*(*int32)(unsafe.Add(a, uint32(kT+f+fw))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	fx = 12
	kX = *(*int32)(unsafe.Add(a, uint32(aA)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX+f+fx)))
	*(*int32)(unsafe.Add(a, uint32(kW+f+fx))) = kY
	bx = bw + V
	if fs&-4 != bx {
		f = f + 16
		bw = bx
		goto c3
	}
	if fu == 0 {
		goto af
	}
	fy = bw + 5
	fz = bx
c2:
	bz = fy
	bA = fu
	bB = fz
	by = bz
	fA = bA
	fB = bB
c4:
	fC = 4
	kZ = *(*int32)(unsafe.Add(a, uint32(w+fC)))
	fD = fB << 2
	k0 = *(*int32)(unsafe.Add(a, uint32(l+fC)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0+fD)))
	*(*int32)(unsafe.Add(a, uint32(kZ+fD))) = k1
	fE = fA + -1
	if fE != 0 {
		bz = by + 1
		bA = fE
		bB = by
		by = bz
		fA = bA
		fB = bB
		goto c4
	}
af:
	k2 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(k2+ay<<2+-4))) = bu
	x = w
	goto A
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	li = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if li != 0 {
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fQ != lj {
		bD = fQ
		goto c5
	}
	lk = Fn64(m, l0)
	a = m.M
	if lk < 0 {
		goto c6
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = ll
c5:
	lm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(lm+bD<<2)))
	ln = *(*int32)(unsafe.Add(a, uint32(fR)))
	if ln != 35 {
		fS = 0
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bD + 1
	fS = fR
c7:
	fT = fS
c8:
	if fT == 0 {
		goto ag
	}
	fU = Fn165(m, l0)
	a = m.M
	if fU == 0 {
		goto ag
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn3888(m, 1, lo)
	a = m.M
	if X == 0 {
		goto c9
	}
	lp = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = fU
c9:
	if X == 0 {
		goto da
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lq == 0 {
		n = X
		goto e
	}
da:
	fV = 0
	lr = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = *(*int32)(unsafe.Add(a, uint32(lr+88)))
	if fW == fV {
		fX = fV
		goto db
	}
	ls = *(*int32)(unsafe.Add(a, uint32(fW+4)))
	fX = ls
db:
	if fX != 0 {
		goto f
	}
	i = X
	goto g
cW:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fL = 0
	goto cY
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	lt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lt != 0 {
		goto c
	}
	bE = Fn164(m, l0)
	a = m.M
	if bE == 0 {
		goto b2
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lu == 0 {
		n = bE
		goto e
	}
	fY = 0
	lv = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = *(*int32)(unsafe.Add(a, uint32(lv+88)))
	if fZ == fY {
		f0 = fY
		goto dc
	}
	lw = *(*int32)(unsafe.Add(a, uint32(fZ+4)))
	f0 = lw
dc:
	if f0 == 0 {
		i = bE
		goto g
	}
	goto f
c6:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fT = 0
	goto c8
bM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f9 = 0
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gd = 0
	goto bS
bU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gh = 0
	goto bW
bX:
	Y = Fn5197(m, lR, 12)
	a = m.M
	if Y == 0 {
		Z = 0
		goto Z
	}
	gi = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = gi
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(Y+gi))) = f4
	Z = Y
	goto Z
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	mf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mf != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	mg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gC != mg {
		bN = gC
		goto dd
	}
	mh = Fn64(m, l0)
	a = m.M
	if mh < 0 {
		goto de
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bN = mi
dd:
	mj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(mj+bN<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(gD)))
	if mk != 0 {
		gE = 0
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bN + 1
	gE = gD
df:
	gF = gE
dg:
	if gF == 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if gG == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = 11
dh:
	gH = 0
	ml = *(*int32)(unsafe.Add(a, _consts[0]))
	gI = *(*int32)(unsafe.Add(a, uint32(ml+88)))
	if gI == gH {
		gJ = gH
		goto di
	}
	mm = *(*int32)(unsafe.Add(a, uint32(gI+4)))
	gJ = mm
di:
	if gJ == 0 {
		bO = 0
		goto G
	}
	goto k
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gt = 0
	goto ap
de:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gF = 0
	goto dg
E:
	gP = 0
	mt = *(*int32)(unsafe.Add(a, _consts[0]))
	gQ = *(*int32)(unsafe.Add(a, uint32(mt+88)))
	if gQ == gP {
		gR = gP
		goto dj
	}
	mu = *(*int32)(unsafe.Add(a, uint32(gQ+4)))
	gR = mu
dj:
	gS = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if gR == 0 {
		bQ = y
		bR = gS
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = gS
	goto s
}
func Fn165(m *base.Module, l0 int32) int32 {
	a := m.M
	var fg, p, aK, aL, u, D, aM, aN, fh, aO, aP, aQ, aR, fi, fj, aS int32
	var fk, aT, aU, fl, fm, fn, aV, fo, fp, aW, v, fq, aX, fr, fs, aY int32
	var P, aZ, ft, a0, h, fu, Q, R, w, E, a1, a2, fv, a3, a4, a5 int32
	var a6, fw, a7, a8, fx, a9, ba, fy, fz, bb, fA, fB, fC, S, fD, bc int32
	var fE, bd, be, fF, bf, fG, fH, fI, T, fJ, bg, fK, bh, bi, bj, fL int32
	var fM, fN, U, fO, bk, fP, bl, q, bm, fQ, fR, bn, bo, fS, bp, fT int32
	var V, bq, br, bs, bt, fU, bu, fV, bv, fW, bw, bx, by, fX, bz, bA int32
	var bB, fY, bC, fZ, bD, f0, f1, f2, W, f3, bE, f4, bF, bG, f5, bH int32
	var f6, f7, f8, X, f9, bI, ga, bJ, bK, bL, gb, gc, gd, Y, ge, bM int32
	var gf, bN, r, bO, gg, gh, bP, bQ, gi, bR, gj, Z, bS, bT, bU, bV int32
	var gk, bW, gl, bX, gm, bY, bZ, b0, gn, b1, b2, gp, b3, gq, s, i int32
	var gr, x, F, b4, b5, gs, b6, b7, b8, b9, gt, gu, ca, b, gv, gw int32
	var gx, aa, gy, cb, gz, cc, cd, c, ce, gA, gB, gC, ab, gD, cf, gE int32
	var cg, ch, gF, gG, gH, gI, gJ, gK, ci, gL, cj, gM, gN, gO, gP, ck int32
	var gQ, gR, cl, cm, gS, ac, cn, co, cp, cq, gT, cr, gU, cs, gV, ct int32
	var cu, cv, gW, cw, gX, cx, gY, j, cy, gZ, cz, cA, g0, g1, g2, y int32
	var g3, g4, g5, g6, cB, g7, g8, cC, g9, cD, ha, cE, ad, cF, hb, hc int32
	var hd, ae, he, hf, hg, cG, hh, cH, k, cI, hi, hj, cJ, hk, hl, hm int32
	var hn, ho, cK, hp, hq, hr, cL, cM, af, cN, hs, cO, ht, hu, G, hv int32
	var cP, hw, cQ, hx, cR, cS, cT, hy, cU, hz, ag, cV, hA, hB, hC, ah int32
	var hD, cW, hE, cX, cY, ai, cZ, hF, c0, hG, hH, c1, hI, c2, hJ, aj int32
	var c3, c4, c5, c6, hK, c7, hL, c8, hM, c9, da, db, hN, dc, hO, hP int32
	var dd, hQ, hR, hS, ak, hT, de, hU, df, dg, hV, dh, hW, hX, hY, al int32
	var hZ, di, h0, dj, dk, dl, h1, z, dm, dn, h2, H, h3, h4, do, am int32
	var h5, h6, h7, dp, h8, h9, ia, A, dq, an, ao, dr, ib, I, ic, id int32
	var ie, ds, dt, ig, du, ih, dv, ii, dw, dx, dy, ij, dz, ik, dA, dB int32
	var il, im, in, dC, ap, dD, io, dE, ip, dF, e, dG, iq, dH, ir, is int32
	var it, aq, iu, dI, iv, dJ, dK, iw, dL, ix, iy, iz, ar, iA, dM, iB int32
	var dN, dO, iC, dP, iD, iE, dQ, iF, dR, iG, as, dS, dT, dU, dV, iH int32
	var dW, iI, dX, iJ, dY, dZ, d0, iK, d1, iL, d2, iM, iN, iO, at, iP int32
	var d3, iQ, d4, J, iR, iS, d5, iT, iU, iV, au, iW, d6, iX, d7, K int32
	var iY, d8, iZ, i0, d9, ea, i1, eb, i2, av, ec, ed, ee, ef, i3, eg int32
	var i4, eh, i5, ei, ej, ek, i6, el, i7, em, i8, i9, ja, aw, jb, en int32
	var jc, eo, L, jd, je, ep, jf, jg, jh, ax, ji, eq, jj, er, N, jk int32
	var es, jl, jm, et, eu, jn, ev, jo, ay, ew, ex, ey, ez, jp, eA, jq int32
	var eB, jr, eC, eD, eE, js, eF, eG, jt, az, eH, ju, eI, eJ, jv, eK int32
	var eL, jw, d, f, jx, jy, B, eM, eN, jz, jA, jB, eO, jC, C, eP int32
	var jD, aA, jE, jF, jG, jH, jI, eQ, jJ, jK, eR, jL, jM, O, eS, jN int32
	var eT, eU, jO, jP, aB, jQ, aC, jR, jS, jT, jU, eV, jV, jW, eW, jX int32
	var eX, jY, eY, aD, eZ, jZ, j0, j1, aE, j2, j3, l, e0, j4, j5, e1 int32
	var j6, e2, j7, e3, j8, e4, e5, j9, ka, aF, kb, aG, kc, kd, ke, kf int32
	var e6, kg, kh, ki, e7, kj, kk, e8, aH, kl, km, e9, aI, kn, aJ, ko int32
	var kp, n, fa, kq, o, kr, t, fb, ks, fc, kt, fd, ku, fe, kv, kw int32
	var ff, kx, ky, g int32
	_, _, _, _, _, _, _, _, _, _, _ = fU, gk, gT, hK, h5, ig, iH, iR, i3, jd, jp
	fg = m.G0
	p = fg - 16
	m.G0 = p
	aK = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + 1
	if aL == 4000 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto V
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fj == 0 {
		goto W
	}
	aS = l0 + 88
	fk = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk + -1
	g = 0
b:
	m.G0 = p + 16
	return g
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fi, 16891482)
	a = m.M
	goto E
V:
	D = m.G0
	aM = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aN = 8192
	if uint32(aM+aN) < uint32(D) {
		aR = 0
		goto X
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if fh != 0 {
		aP = 1
		aQ = aM
		goto Y
	}
	Fn4007(m, u)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aP = base.B2i32(uint32(D) <= uint32(aO+aN))
	aQ = aO
Y:
	aR = aP & base.B2i32(uint32(aQ+-16384) <= uint32(D))
X:
	m.G0 = D
	if aR == 0 {
		goto E
	}
	goto D
W:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aT = 12
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fl = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	if aU != fl {
		aV = aU
		goto Z
	}
	fm = Fn64(m, l0)
	a = m.M
	if fm < 0 {
		goto aa
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = fn
Z:
	fo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+aV<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(fp+28)))
	if aW == 0 {
		goto F
	}
	v = aW
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if fq != 1109 {
		goto ac
	}
	aX = 8
	fr = *(*int32)(unsafe.Add(a, uint32(v+aX)))
	*(*int32)(unsafe.Add(a, uint32(l0+aX))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(p+aT))) = fs
	P = 1
G:
	if P == 0 {
		goto ad
	}
	aZ = l0 + 88
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ft + -1
ae:
	ky = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g = ky
	goto b
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if fu == 0 {
		O = a0
		goto o
	}
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a0 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + -1
	g = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = -1
	goto G
F:
	P = 0
	goto G
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aY != 0 {
		v = aY
		goto ab
	}
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	kr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn5197(m, kr, 16)
	a = m.M
	if t != 0 {
		goto ag
	}
ah:
	ff = l0 + 88
	kx = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = kx + -1
	goto ae
o:
	if O == 0 {
		goto ai
	}
	eS = l0 + 88
	jN = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = jN + -1
	g = 0
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 0 {
		goto aj
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto ak
	}
	a8 = l0 + 88
	fx = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	s = a7
	i = a9
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	gr = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if gr == 0 {
		O = s
		goto o
	}
	if s == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = i + -1
	g = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fw, 16891482)
	a = m.M
	goto I
aj:
	E = m.G0
	a1 = *(*int32)(unsafe.Add(a, uint32(w+788)))
	a2 = 8192
	if uint32(a1+a2) < uint32(E) {
		a6 = 0
		goto am
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w+792)))
	if fv != 0 {
		a4 = 1
		a5 = a1
		goto an
	}
	Fn4007(m, w)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(w+788)))
	a4 = base.B2i32(uint32(E) <= uint32(a3+a2))
	a5 = a3
an:
	a6 = a4 & base.B2i32(uint32(a5+-16384) <= uint32(E))
am:
	m.G0 = E
	if a6 == 0 {
		goto I
	}
	goto H
ak:
	ba = l0 + 8
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	fz = Fn213(m, l0)
	a = m.M
	if fz == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != fA {
		S = bb
		goto ao
	}
	fB = Fn64(m, l0)
	a = m.M
	if fB < 0 {
		goto ap
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = fC
ao:
	fD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(fD+S<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fE != 700 {
		bd = 0
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	bd = bc
aq:
	be = bd
ar:
	if be == 0 {
		goto g
	}
	fF = Fn213(m, l0)
	a = m.M
	if fF == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bf != fG {
		T = bf
		goto as
	}
	fH = Fn64(m, l0)
	a = m.M
	if fH < 0 {
		goto at
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = fI
as:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(fJ+T<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fK != 704 {
		bh = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T + 1
	bh = bg
au:
	bi = bh
av:
	if bi == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != fL {
		U = bj
		goto aw
	}
	fM = Fn64(m, l0)
	a = m.M
	if fM < 0 {
		goto ax
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = fN
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(fO+U<<2)))
	fP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fP != 16 {
		bl = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bl = bk
ay:
	q = bl
az:
	if q == 0 {
		goto g
	}
	bm = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[3]))
	fR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bn = 16
	bo = *(*int32)(unsafe.Add(a, uint32(q+bn)))
	fS = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(q+24)))
	fT = m.G0
	V = fT - bn
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	bq = -5
	if bo == bq {
		goto aA
	}
	br = bo + 1
aB:
	bs = -5
	if bp == bs {
		goto aC
	}
	bt = bp + 1
aD:
	fU = Fn89(m, l0, fQ, fR, br, fS, bt, 16862450, bm)
	a = m.M
	m.G0 = V + 16
	bu = 0
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*int32)(unsafe.Add(a, uint32(fV+88)))
	if bv == bu {
		bw = bu
		goto aE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = fW
aE:
	if bw != 0 {
		bx = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = bx
		by = l0 + 88
		fX = *(*int32)(unsafe.Add(a, uint32(by)))
		bz = fX + -1
		*(*int32)(unsafe.Add(a, uint32(by))) = bz
		s = bx
		i = bz
		goto p
	}
f:
	b2 = l0 + 88
	gp = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	gq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = gq
	i = b3
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA == 0 {
		goto aF
	}
	bB = l0 + 88
	fY = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	s = bA
	i = bC
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = 0
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = 0
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto az
aA:
	br = bq
	goto aB
aC:
	bt = bs
	goto aD
aF:
	fZ = Fn213(m, l0)
	a = m.M
	if fZ == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bD != f0 {
		W = bD
		goto aG
	}
	f1 = Fn64(m, l0)
	a = m.M
	if f1 < 0 {
		goto aH
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = f2
aG:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(f3+W<<2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if f4 != 700 {
		bF = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bF = bE
aI:
	bG = bF
aJ:
	if bG == 0 {
		goto f
	}
	f5 = Fn213(m, l0)
	a = m.M
	if f5 == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bH != f6 {
		X = bH
		goto aK
	}
	f7 = Fn64(m, l0)
	a = m.M
	if f7 < 0 {
		goto aL
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = f8
aK:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(f9+X<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ga != 704 {
		bJ = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	bJ = bI
aM:
	bK = bJ
aN:
	if bK == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bL != gb {
		Y = bL
		goto aO
	}
	gc = Fn64(m, l0)
	a = m.M
	if gc < 0 {
		goto aP
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = gd
aO:
	ge = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(ge+Y<<2)))
	gf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gf != 35 {
		bN = 0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bN = bM
aQ:
	r = bN
aR:
	if r == 0 {
		goto f
	}
	bO = 0
	gg = *(*int32)(unsafe.Add(a, _consts[3]))
	gh = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bP = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(r+bP)))
	gi = *(*int32)(unsafe.Add(a, uint32(r+20)))
	bR = *(*int32)(unsafe.Add(a, uint32(r+24)))
	gj = m.G0
	Z = gj - bP
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bO
	bS = -5
	if bQ == bS {
		goto aS
	}
	bT = bQ + 1
aT:
	bU = -5
	if bR == bU {
		goto aU
	}
	bV = bR + 1
aV:
	gk = Fn89(m, l0, gg, gh, bT, gi, bV, 16862383, bO)
	a = m.M
	m.G0 = Z + 16
	bW = 0
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(gl+88)))
	if bX == bW {
		bY = bW
		goto aW
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	bY = gm
aW:
	if bY == 0 {
		goto f
	}
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bZ
	b0 = l0 + 88
	gn = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = gn + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	s = bZ
	i = b1
	goto p
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bG = 0
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = 0
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto aR
aS:
	bT = bS
	goto aT
aU:
	bV = bU
	goto aV
al:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = i + 1
	if i == 4000 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto aX
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gu != 0 {
		goto a
	}
	ca = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(ca)))
	gv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != gv {
		aa = b
		goto aY
	}
	gw = Fn64(m, l0)
	a = m.M
	if gw < 0 {
		goto aZ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = gx
aY:
	gy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(gy+aa<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gz != 3 {
		cc = 0
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	cc = cb
a0:
	cd = cc
a1:
	if cd == 0 {
		goto u
	}
	c = Fn214(m, l0)
	a = m.M
	if c == 0 {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ce != gA {
		ab = ce
		goto a2
	}
	gB = Fn64(m, l0)
	a = m.M
	if gB < 0 {
		goto a3
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = gC
a2:
	gD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(gD+ab<<2)))
	gE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if gE != 3 {
		cg = 0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	cg = cf
a4:
	ch = cg
a5:
	if ch == 0 {
		goto u
	}
	gF = *(*int32)(unsafe.Add(a, _consts[3]))
	gG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+20)))
	gJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ci = *(*int32)(unsafe.Add(a, uint32(gK+24)))
	if c != 0 {
		goto a6
	}
	cj = -1
a7:
	gM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+cj<<2)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	if c != 0 {
		goto a8
	}
	ck = -1
a9:
	gQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+ck<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(gR+32)))
	cm = 0
	gS = m.G0
	ac = gS - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cm
	cn = -5
	if ci == cn {
		goto ba
	}
	co = ci + 1
bb:
	cp = -5
	if cl == cp {
		goto bc
	}
	cq = cl + 1
bd:
	gT = Fn89(m, l0, gF, gI, co, gO, cq, 16975745, cm)
	a = m.M
	m.G0 = ac + 16
	cr = 0
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = *(*int32)(unsafe.Add(a, uint32(gU+88)))
	if cs == cr {
		ct = cr
		goto be
	}
	gV = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ct = gV
be:
	if ct == 0 {
		goto a
	}
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = cu
	cv = l0 + 88
	gW = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	d = cu
	f = cw
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	jx = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if jx == 0 {
		O = d
		goto o
	}
	if d == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = f + -1
	g = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gt, 16891482)
	a = m.M
	goto K
aX:
	F = m.G0
	b4 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	b5 = 8192
	if uint32(b4+b5) < uint32(F) {
		b9 = 0
		goto bg
	}
	gs = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if gs != 0 {
		b7 = 1
		b8 = b4
		goto bh
	}
	Fn4007(m, x)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	b7 = base.B2i32(uint32(F) <= uint32(b6+b5))
	b8 = b6
bh:
	b9 = b7 & base.B2i32(uint32(b8+-16384) <= uint32(F))
bg:
	m.G0 = F
	if b9 == 0 {
		goto K
	}
	goto J
L:
	jw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	d = jw
	f = eL
	goto c
a:
	eJ = l0 + 88
	jv = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = jv + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	eL = eK
	goto L
u:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b
	gX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gX != 0 {
		goto a
	}
	cx = 0
	gY = Fn66(m, cx, 9, l0)
	a = m.M
	if gY == cx {
		goto v
	}
	j = Fn213(m, l0)
	a = m.M
	if j == 0 {
		goto v
	}
	cy = l0 + 92
	gZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA + 1
	if cA == 4000 {
		goto bi
	}
	g0 = Fn5331(m)
	a = m.M
	g1 = Fn4006(m, g0, 1)
	a = m.M
	if g1 == 0 {
		goto bj
	}
bi:
	Fn95(m, l0)
	a = m.M
bj:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g2 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y != g3 {
		goto M
	}
	g4 = Fn64(m, l0)
	a = m.M
	if -1 < g4 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	k = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = gZ
	cI = l0 + 88
	hi = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = hi + -1
	if k == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if hj != 26 {
		goto bl
	}
	cJ = j + 4
	hk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	hl = Fn3444(m, hk, 16787782)
	a = m.M
	if hl == 0 {
		goto r
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	hn = Fn3444(m, hm, 16936750)
	a = m.M
	if hn == 0 {
		goto r
	}
bl:
	ho = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cK = 8
	hp = *(*int32)(unsafe.Add(a, uint32(l0+cK)))
	hq = *(*int32)(unsafe.Add(a, uint32(ho+hp<<2+-4)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq+cK)))
	if hr == 0 {
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j+24)))
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if af <= cN {
		goto bm
	}
	hs = *(*int32)(unsafe.Add(a, uint32(j+32)))
	cO = 0
	Fn131(m, l0, cM, af, cL, af, hs, 16975941, cO)
	a = m.M
	G = cO
bn:
	if G == 0 {
		goto bo
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hv == 0 {
		goto bp
	}
bo:
	cP = 0
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(hw+88)))
	if cQ == cP {
		cR = cP
		goto bq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cR = hx
bq:
	if cR == 0 {
		az = G
		goto N
	}
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = cS
	cT = l0 + 88
	hy = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	d = cS
	f = cU
	goto c
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cd = 0
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ch = 0
	goto a5
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = gL + -1
	goto a7
a8:
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = gP + -1
	goto a9
ba:
	co = cn
	goto bb
bc:
	cq = cp
	goto bd
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
N:
	eH = l0 + 88
	ju = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	if az == 0 {
		eL = eI
		goto L
	}
	o = az
	goto e
bp:
	eG = l0 + 88
	jt = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = jt + -1
	o = G
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	hz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hz != 0 {
		goto a
	}
	ag = Fn213(m, l0)
	a = m.M
	if ag == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cV != hA {
		ah = cV
		goto br
	}
	hB = Fn64(m, l0)
	a = m.M
	if hB < 0 {
		goto bs
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = hC
br:
	hD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(hD+ah<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(cW)))
	if hE != 700 {
		cX = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah + 1
	cX = cW
bt:
	cY = cX
bu:
	if cY == 0 {
		goto s
	}
	ai = Fn213(m, l0)
	a = m.M
	if ai == 0 {
		goto s
	}
	cZ = 0
	hF = Fn66(m, cZ, 10, l0)
	a = m.M
	if hF == cZ {
		goto s
	}
	c0 = 0
	hG = *(*int32)(unsafe.Add(a, _consts[3]))
	hH = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	hI = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	hJ = m.G0
	aj = hJ - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = c0
	c3 = -5
	if c1 == c3 {
		goto bv
	}
	c4 = c1 + 1
bw:
	c5 = -5
	if c2 == c5 {
		goto bx
	}
	c6 = c2 + 1
by:
	hK = Fn89(m, l0, hG, hH, c4, hI, c6, 16862743, c0)
	a = m.M
	m.G0 = aj + 16
	c7 = 0
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*int32)(unsafe.Add(a, uint32(hL+88)))
	if c8 == c7 {
		c9 = c7
		goto bz
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	c9 = hM
bz:
	if c9 == 0 {
		goto a
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = da
	db = l0 + 88
	hN = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = hN + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	d = da
	f = dc
	goto c
M:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(g6+y<<2)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cB+16)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	cC = Fn213(m, l0)
	a = m.M
	if cC == 0 {
		goto i
	}
	g9 = Fn70(m, l0, 700)
	a = m.M
	if g9 == 0 {
		goto i
	}
	cD = Fn213(m, l0)
	a = m.M
	if cD == 0 {
		goto i
	}
	ha = Fn70(m, l0, 704)
	a = m.M
	if ha == 0 {
		goto i
	}
	cE = Fn165(m, l0)
	a = m.M
	if cE == 0 {
		goto i
	}
	ad = Fn76(m, l0)
	a = m.M
	if ad == 0 {
		goto d
	}
	cF = 20
	hb = *(*int32)(unsafe.Add(a, uint32(ad+cF)))
	hc = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	hd = *(*int32)(unsafe.Add(a, uint32(l0+cF)))
	ae = Fn3775(m, cD, cC, cE, g8, g7, hb, hc, hd)
	a = m.M
	if ae == 0 {
		goto bA
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if he == 0 {
		k = ae
		goto q
	}
bA:
	hf = Fn4469(m)
	a = m.M
	if hf == 0 {
		k = ae
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
bk:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g5 != 0 {
		goto d
	}
	goto M
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	hg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hg != 0 {
		goto d
	}
	cG = Fn213(m, l0)
	a = m.M
	if cG != 0 {
		k = cG
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	hh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hh != 0 {
		goto d
	}
	cH = Fn222(m, l0)
	a = m.M
	if cH != 0 {
		k = cH
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto d
r:
	G = 0
	goto bn
bm:
	ht = *(*int32)(unsafe.Add(a, uint32(k+28)))
	hu = *(*int32)(unsafe.Add(a, uint32(k+32)))
	Fn131(m, l0, cM, cN, cL, ht, hu, 16975941, 0)
	a = m.M
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	hO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hO != 0 {
		goto a
	}
	hP = Fn213(m, l0)
	a = m.M
	if hP == 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dd != hQ {
		ak = dd
		goto bB
	}
	hR = Fn64(m, l0)
	a = m.M
	if hR < 0 {
		goto bC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = hS
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	de = *(*int32)(unsafe.Add(a, uint32(hT+ak<<2)))
	hU = *(*int32)(unsafe.Add(a, uint32(de)))
	if hU != 700 {
		df = 0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	df = de
bD:
	dg = df
bE:
	if dg == 0 {
		goto j
	}
	hV = Fn213(m, l0)
	a = m.M
	if hV == 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dh != hW {
		al = dh
		goto bF
	}
	hX = Fn64(m, l0)
	a = m.M
	if hX < 0 {
		goto bG
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = hY
bF:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	di = *(*int32)(unsafe.Add(a, uint32(hZ+al<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if h0 != 704 {
		dj = 0
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	dj = di
bH:
	dk = dj
bI:
	if dk == 0 {
		goto j
	}
	dl = 0
	h1 = Fn67(m, dl, 11, l0)
	a = m.M
	if h1 == dl {
		goto j
	}
	z = 0
	dm = *(*int32)(unsafe.Add(a, _consts[3]))
	dn = 16865027
	h2 = m.G0
	H = h2 - 16
	m.G0 = H
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h3 == z {
		goto bJ
	}
	h4 = Fn4469(m)
	a = m.M
	if h4 != 0 {
		goto w
	}
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if do != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z
	am = 0
	h5 = Fn89(m, l0, dm, am, am, am, -1, dn, z)
	a = m.M
w:
	m.G0 = H + 16
	du = 0
	ih = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*int32)(unsafe.Add(a, uint32(ih+88)))
	if dv == du {
		dw = du
		goto bL
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	dw = ii
bL:
	if dw == 0 {
		az = 0
		goto N
	}
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = dx
	dy = l0 + 88
	ij = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	d = dx
	f = dz
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cY = 0
	goto bu
bv:
	c4 = c3
	goto bw
bx:
	c6 = c5
	goto by
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	ik = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ik != 0 {
		goto a
	}
	dA = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB + 1
	if dB == 4000 {
		goto bM
	}
	il = Fn5331(m)
	a = m.M
	im = Fn4006(m, il, 1)
	a = m.M
	if im == 0 {
		goto bN
	}
bM:
	Fn95(m, l0)
	a = m.M
bN:
	in = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if in != 0 {
		goto x
	}
	dC = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = Fn312(m, l0)
	a = m.M
	if dD != 0 {
		e = dD
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ap
	io = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if io != 0 {
		goto x
	}
	dE = Fn313(m, l0)
	a = m.M
	if dE != 0 {
		e = dE
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ap
	ip = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ip != 0 {
		goto x
	}
	dF = Fn314(m, l0)
	a = m.M
	if dF != 0 {
		e = dF
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ap
x:
	e = 0
y:
	dG = l0 + 88
	iq = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = iq + -1
	if e == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ir = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dH != ir {
		aq = dH
		goto bO
	}
	is = Fn64(m, l0)
	a = m.M
	if is < 0 {
		goto bP
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = it
bO:
	iu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(iu+aq<<2)))
	iv = *(*int32)(unsafe.Add(a, uint32(dI)))
	if iv != 700 {
		dJ = 0
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq + 1
	dJ = dI
bQ:
	dK = dJ
bR:
	if dK == 0 {
		goto k
	}
	iw = Fn213(m, l0)
	a = m.M
	if iw == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ix = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dL != ix {
		ar = dL
		goto bS
	}
	iy = Fn64(m, l0)
	a = m.M
	if iy < 0 {
		goto bT
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = iz
bS:
	iA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(iA+ar<<2)))
	iB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if iB != 704 {
		dN = 0
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	dN = dM
bU:
	dO = dN
bV:
	if dO == 0 {
		goto k
	}
	iC = Fn184(m, l0)
	a = m.M
	if iC == 0 {
		goto k
	}
	dP = 0
	iD = *(*int32)(unsafe.Add(a, _consts[3]))
	iE = *(*int32)(unsafe.Add(a, uint32(e+32)))
	dQ = *(*int32)(unsafe.Add(a, uint32(e+36)))
	iF = *(*int32)(unsafe.Add(a, uint32(e+40)))
	dR = *(*int32)(unsafe.Add(a, uint32(e+44)))
	iG = m.G0
	as = iG - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dP
	dS = -5
	if dQ == dS {
		goto bW
	}
	dT = dQ + 1
bX:
	dU = -5
	if dR == dU {
		goto bY
	}
	dV = dR + 1
bZ:
	iH = Fn89(m, l0, iD, iE, dT, iF, dV, 16864971, dP)
	a = m.M
	m.G0 = as + 16
	dW = 0
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(iI+88)))
	if dX == dW {
		dY = dW
		goto b0
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	dY = iJ
b0:
	if dY == 0 {
		goto a
	}
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = dZ
	d0 = l0 + 88
	iK = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = iK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	d = dZ
	f = d1
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dg = 0
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dk = 0
	goto bI
bK:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h6 != do {
		goto O
	}
	h7 = Fn64(m, l0)
	a = m.M
	if -1 < h7 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto w
P:
	dq = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if dq != -1 {
		goto b1
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != dr {
		goto b2
	}
	I = 0
z:
	ic = *(*int32)(unsafe.Add(a, uint32(A+24)))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = z
	id = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ie = *(*int32)(unsafe.Add(a, uint32(A+20)))
	ds = ic + 1
	if ds != 0 {
		goto b3
	}
	dt = -1
b4:
	ig = Fn89(m, l0, dm, id, I, ie, dt, dn, z)
	a = m.M
	goto w
b5:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+h8<<2)))
	A = ia
	goto P
O:
	dp = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if dp != 0 {
		A = dp
		goto P
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto b5
b1:
	I = dq + 1
	goto z
b2:
	if dr == 0 {
		I = ao - 0
		goto z
	}
	ib = *(*int32)(unsafe.Add(a, uint32(an+2708)))
	I = ao - ib
	goto z
b3:
	dt = ds
	goto b4
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	iL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iL != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d2 != iM {
		at = d2
		goto b6
	}
	iN = Fn64(m, l0)
	a = m.M
	if iN < 0 {
		goto b7
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = iO
b6:
	iP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(iP+at<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iQ != 622 {
		d4 = 0
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at + 1
	d4 = d3
b8:
	J = d4
b9:
	if J == 0 {
		goto A
	}
	iR = Fn219(m, l0)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iS != 0 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d5 != iT {
		au = d5
		goto ca
	}
	iU = Fn64(m, l0)
	a = m.M
	if iU < 0 {
		goto cb
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = iV
ca:
	iW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(iW+au<<2)))
	iX = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iX != 11 {
		d7 = 0
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au + 1
	d7 = d6
cc:
	K = d7
cd:
	if K == 0 {
		goto A
	}
	iY = Fn68(m, 1, 5, l0, 60)
	a = m.M
	if iY == 0 {
		goto A
	}
	d8 = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[3]))
	i0 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	d9 = 16
	ea = *(*int32)(unsafe.Add(a, uint32(J+d9)))
	i1 = *(*int32)(unsafe.Add(a, uint32(K+20)))
	eb = *(*int32)(unsafe.Add(a, uint32(K+24)))
	i2 = m.G0
	av = i2 - d9
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = d8
	ec = -5
	if ea == ec {
		goto ce
	}
	ed = ea + 1
cf:
	ee = -5
	if eb == ee {
		goto cg
	}
	ef = eb + 1
ch:
	i3 = Fn89(m, l0, iZ, i0, ed, i1, ef, 16817895, d8)
	a = m.M
	m.G0 = av + 16
	eg = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*int32)(unsafe.Add(a, uint32(i4+88)))
	if eh == eg {
		ei = eg
		goto ci
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eh+4)))
	ei = i5
ci:
	if ei == 0 {
		goto a
	}
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = ej
	ek = l0 + 88
	i6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	d = ej
	f = el
	goto c
bP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dK = 0
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = 0
	goto bV
bW:
	dT = dS
	goto bX
bY:
	dV = dU
	goto bZ
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i7 != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if em != i8 {
		aw = em
		goto cj
	}
	i9 = Fn64(m, l0)
	a = m.M
	if i9 < 0 {
		goto ck
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = ja
cj:
	jb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	en = *(*int32)(unsafe.Add(a, uint32(jb+aw<<2)))
	jc = *(*int32)(unsafe.Add(a, uint32(en)))
	if jc != 622 {
		eo = 0
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aw + 1
	eo = en
cl:
	L = eo
cm:
	if L == 0 {
		goto h
	}
	jd = Fn219(m, l0)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if je != 0 {
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ep != jf {
		ax = ep
		goto cn
	}
	jg = Fn64(m, l0)
	a = m.M
	if jg < 0 {
		goto co
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = jh
cn:
	ji = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(ji+ax<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(eq)))
	if jj != 11 {
		er = 0
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	er = eq
cp:
	N = er
cq:
	if N == 0 {
		goto h
	}
	jk = Fn68(m, 1, 5, l0, 63)
	a = m.M
	if jk == 0 {
		goto h
	}
	es = 0
	jl = *(*int32)(unsafe.Add(a, _consts[3]))
	jm = *(*int32)(unsafe.Add(a, uint32(L+12)))
	et = 16
	eu = *(*int32)(unsafe.Add(a, uint32(L+et)))
	jn = *(*int32)(unsafe.Add(a, uint32(N+20)))
	ev = *(*int32)(unsafe.Add(a, uint32(N+24)))
	jo = m.G0
	ay = jo - et
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = es
	ew = -5
	if eu == ew {
		goto cr
	}
	ex = eu + 1
cs:
	ey = -5
	if ev == ey {
		goto ct
	}
	ez = ev + 1
cu:
	jp = Fn89(m, l0, jl, jm, ex, jn, ez, 16817830, es)
	a = m.M
	m.G0 = ay + 16
	eA = 0
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*int32)(unsafe.Add(a, uint32(jq+88)))
	if eB == eA {
		eC = eA
		goto cv
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	eC = jr
cv:
	if eC == 0 {
		goto a
	}
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = eD
	eE = l0 + 88
	js = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = js + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	d = eD
	f = eF
	goto c
b7:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto b9
cb:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto cd
ce:
	ed = ec
	goto cf
cg:
	ef = ee
	goto ch
ck:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto cq
cr:
	ex = ew
	goto cs
ct:
	ez = ey
	goto cu
bf:
	jy = m.G0
	B = jy - 16
	m.G0 = B
	eM = l0 + 88
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN + 1
	if eN == 4000 {
		goto cw
	}
	jz = Fn5331(m)
	a = m.M
	jA = Fn4006(m, jz, 1)
	a = m.M
	if jA == 0 {
		goto cx
	}
cw:
	Fn95(m, l0)
	a = m.M
cx:
	jB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jB != 0 {
		goto B
	}
	eO = l0 + 8
	jC = *(*int32)(unsafe.Add(a, uint32(eO)))
	C = Fn74(m, l0)
	a = m.M
	if C == 0 {
		goto C
	}
	eP = 0
	jD = Fn68(m, eP, 5, l0, 7)
	a = m.M
	if jD == eP {
		goto C
	}
	aA = Fn192(m, l0)
	a = m.M
	if aA == 0 {
		goto C
	}
	jE = Fn136(m, l0, C)
	a = m.M
	if jE == 0 {
		goto cy
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	jG = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	jH = *(*int32)(unsafe.Add(a, uint32(C+24)))
	jI = *(*int32)(unsafe.Add(a, uint32(C+20)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eQ
	jJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn198(m, l0, jJ, jI, jH, jG, jF, 16976308, B)
	a = m.M
cy:
	jK = Fn4469(m)
	a = m.M
	if jK == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
B:
	eR = l0 + 88
	jL = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = jL + -1
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	jM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	O = jM
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(eO))) = jC
	goto B
ai:
	eT = l0 + 88
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU + 1
	if eU == 4000 {
		goto cz
	}
	jO = Fn5331(m)
	a = m.M
	jP = Fn4006(m, jO, 1)
	a = m.M
	if jP == 0 {
		goto cA
	}
cz:
	Fn95(m, l0)
	a = m.M
cA:
	aB = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jQ != 0 {
		l = aB
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != jR {
		goto Q
	}
	jS = Fn64(m, l0)
	a = m.M
	if -1 < jS {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
R:
	l = 0
l:
	e0 = l0 + 88
	j4 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = j4 + -1
	if l != 0 {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	j5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j5 == 0 {
		goto cC
	}
	e1 = l0 + 88
	j6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = j6 + -1
	g = 0
	goto b
Q:
	jU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(jU+aC<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(eV+16)))
	jW = *(*int32)(unsafe.Add(a, uint32(eV+12)))
	eW = Fn213(m, l0)
	a = m.M
	if eW == 0 {
		goto m
	}
	jX = Fn70(m, l0, 700)
	a = m.M
	if jX == 0 {
		goto m
	}
	eX = Fn213(m, l0)
	a = m.M
	if eX == 0 {
		goto m
	}
	jY = Fn70(m, l0, 704)
	a = m.M
	if jY == 0 {
		goto m
	}
	eY = Fn165(m, l0)
	a = m.M
	if eY == 0 {
		goto m
	}
	aD = Fn76(m, l0)
	a = m.M
	if aD == 0 {
		l = aB
		goto l
	}
	eZ = 20
	jZ = *(*int32)(unsafe.Add(a, uint32(aD+eZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aD+24)))
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+eZ)))
	aE = Fn3775(m, eX, eW, eY, jW, jV, jZ, j0, j1)
	a = m.M
	if aE == 0 {
		goto cD
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j2 == 0 {
		l = aE
		goto l
	}
cD:
	j3 = Fn4469(m)
	a = m.M
	if j3 == 0 {
		l = aE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto R
cB:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jT != 0 {
		l = aB
		goto l
	}
	goto Q
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	goto R
cC:
	e2 = Fn213(m, l0)
	a = m.M
	if e2 != 0 {
		o = e2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j7 != 0 {
		e3 = l0 + 88
		j8 = *(*int32)(unsafe.Add(a, uint32(e3)))
		*(*int32)(unsafe.Add(a, uint32(e3))) = j8 + -1
		g = 0
		goto b
	}
	e4 = l0 + 88
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5 + 1
	if e5 == 4000 {
		goto cE
	}
	j9 = Fn5331(m)
	a = m.M
	ka = Fn4006(m, j9, 1)
	a = m.M
	if ka == 0 {
		goto cF
	}
cE:
	Fn95(m, l0)
	a = m.M
cF:
	aF = 0
	kb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kb != 0 {
		n = aF
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aG != kc {
		goto S
	}
	kd = Fn64(m, l0)
	a = m.M
	if -1 < kd {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
T:
	n = 0
n:
	fa = l0 + 88
	kq = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = kq + -1
	if n != 0 {
		o = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	o = 0
	goto e
S:
	kf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(kf+aG<<2)))
	kg = *(*int32)(unsafe.Add(a, uint32(e6+16)))
	kh = *(*int32)(unsafe.Add(a, uint32(e6+12)))
	ki = Fn70(m, l0, 622)
	a = m.M
	if ki == 0 {
		goto t
	}
	e7 = Fn219(m, l0)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kj != 0 {
		goto t
	}
	kk = Fn70(m, l0, 11)
	a = m.M
	if kk == 0 {
		goto t
	}
	e8 = Fn165(m, l0)
	a = m.M
	if e8 == 0 {
		goto t
	}
	aH = Fn76(m, l0)
	a = m.M
	if aH == 0 {
		n = aF
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	km = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	if e7 != 0 {
		aI = e7
		goto U
	}
	e9 = Fn123(m, l0)
	a = m.M
	if e9 != 0 {
		aI = e9
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = 0
U:
	kn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aJ = Fn3774(m, aI, e8, kh, kg, km, kl, kn)
	a = m.M
	if aJ == 0 {
		goto cH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ko == 0 {
		n = aJ
		goto n
	}
cH:
	kp = Fn4469(m)
	a = m.M
	if kp == 0 {
		n = aJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto T
cG:
	ke = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ke != 0 {
		n = aF
		goto n
	}
	goto S
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aG
	goto T
ag:
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(t+fb))) = o
	ks = *(*int32)(unsafe.Add(a, uint32(l0+fb)))
	fc = ks + h<<2
	kt = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = 28
	ku = *(*int32)(unsafe.Add(a, uint32(kt+fd)))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ku
	*(*int32)(unsafe.Add(a, uint32(t))) = 1109
	fe = 8
	kv = *(*int32)(unsafe.Add(a, uint32(l0+fe)))
	*(*int32)(unsafe.Add(a, uint32(t+fe))) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(kw+fd))) = t
	goto ah
}
func Fn184(m *base.Module, l0 int32) int32 {
	a := m.M
	var et, n, bg, bh, z, U, bi, bj, eu, bk, bl, bm, bn, ev, ew, bo int32
	var ex, bp, bq, ey, ez, eA, br, eB, eC, bs, A, eD, bt, eE, eF, bu int32
	var af, bv, eG, c, eH, eI, bw, eJ, ag, ah, eK, eL, bx, eM, eN, B int32
	var V, by, bz, eO, bA, bB, bC, bD, eP, eQ, q, eR, eS, eT, eU, bE int32
	var W, bF, X, bG, eV, eW, eX, ai, eY, w, eZ, e0, bH, bI, e1, e2 int32
	var bJ, e3, e4, e5, e6, bK, C, bL, e7, e8, e9, aj, fa, bM, fb, bN int32
	var bO, ak, bP, bQ, fc, fd, fe, bR, ff, fg, al, fh, fi, Y, bS, fj int32
	var fk, bT, am, fl, an, bU, ao, bV, bW, D, fm, fn, ap, bX, fo, fp int32
	var fq, fr, fs, e, E, ft, F, fu, fv, fw, fx, G, fy, bY, fz, bZ int32
	var fA, b0, fB, b1, b2, fC, fD, fE, b3, b4, fF, aq, fG, fH, fI, fJ int32
	var b5, x, b6, fK, b7, fL, fM, fN, ar, fO, b8, fP, b9, ca, as, cb int32
	var cc, fQ, fR, fS, cd, fT, fU, at, fV, fW, Z, ce, fX, fY, cf, au int32
	var fZ, av, cg, aw, ch, ci, H, cj, ck, f0, f1, f2, f3, f4, f5, f6 int32
	var f, I, f7, J, f8, f9, ga, gb, K, gc, cl, gd, cm, ge, cn, gf int32
	var co, cp, cq, gg, gh, gi, cr, cs, ct, gj, cu, L, cv, gk, cw, gl int32
	var cx, gm, gn, gp, ax, gq, cy, gr, cz, ay, gs, cA, az, gt, aA, cB int32
	var aB, cC, cD, N, gu, gv, cE, gw, cF, cG, aC, gx, gy, gz, g, O int32
	var gA, cH, gB, cI, gC, cJ, gD, cK, cL, gE, gF, gG, cM, aD, cN, gH int32
	var cO, aE, gI, gJ, gK, gL, aF, gM, gN, gO, o, cP, gP, cQ, cR, cS int32
	var gQ, gR, gS, cT, cU, cV, gT, cW, P, cX, gU, cY, aG, gV, aH, cZ int32
	var aI, c0, c1, Q, c2, c3, gW, gX, gY, gZ, g0, g1, g2, g3, g4, h int32
	var c4, r, g5, c5, g6, c6, g7, c7, g8, g9, c8, ha, c9, aa, da, hb int32
	var hc, R, db, hd, dc, dd, he, de, hf, df, dg, hg, hh, aJ, hi, aK int32
	var hj, hk, hl, hm, dh, hn, ho, hp, di, hq, hr, hs, dj, aL, ht, hu int32
	var dk, hv, hw, aM, hx, hy, s, dl, hz, hA, dm, hB, hC, dn, hD, do int32
	var hE, aN, dp, aO, hF, aP, dq, aQ, dr, ds, S, dt, hG, du, hH, hI int32
	var hJ, hK, hL, p, T, hM, dv, hN, dw, hO, dx, hP, dy, hQ, hR, dz int32
	var hS, hT, dA, dB, hU, hV, aR, hW, aS, hX, hY, hZ, h0, dC, h1, h2 int32
	var h3, h4, h5, aT, dD, h6, h7, h8, aU, h9, ia, t, dE, ib, ic, dF int32
	var id, ie, dG, ig, dH, ih, ii, dI, dJ, ij, ik, ab, il, aV, im, in int32
	var io, ip, dK, iq, ir, is, aW, dL, it, iu, iv, aX, iw, ix, i, dM int32
	var iy, iz, dN, iA, iB, dO, iC, dP, iD, iE, dQ, dR, iF, iG, ac, iH int32
	var aY, iI, iJ, iK, iL, dS, iM, iN, dT, aZ, dU, iO, iP, iQ, a0, iR int32
	var iS, j, dV, iT, iU, dW, iV, iW, dX, iX, dY, iY, iZ, dZ, d0, i0 int32
	var i1, ad, i2, a1, i3, i4, i5, i6, d1, i7, i8, i9, a2, d2, ja, jb int32
	var jc, a3, jd, je, k, d3, jf, jg, d4, jh, ji, d5, d6, jj, jk, ae int32
	var jl, a4, jm, jn, jo, jp, d7, jq, jr, js, a5, d8, jt, ju, jv, a6 int32
	var jw, jx, l, d9, jy, jz, ea, jA, jB, eb, ec, jC, jD, a7, jE, a8 int32
	var jF, jG, jH, jI, ed, jJ, jK, jL, ee, a9, jM, jN, ef, jO, ba, jP int32
	var jQ, u, eg, jR, jS, eh, jT, jU, ei, ej, jV, jW, bb, jX, bc, jY int32
	var jZ, j0, j1, ek, j2, j3, j4, el, bd, j5, j6, em, j7, be, j8, j9 int32
	var v, en, ka, d, bf, kb, y, eo, kc, ep, kd, eq, ke, er, kf, kg int32
	var es, kh, ki, b int32
	et = m.G0
	n = et - 16
	m.G0 = n
	bg = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + 1
	if bh == 4000 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto au
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ew = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ew == 0 {
		goto av
	}
	bo = l0 + 88
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex + -1
	b = 0
a:
	m.G0 = n + 16
	return b
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ev, 16891482)
	a = m.M
	goto H
au:
	U = m.G0
	bi = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bj = 8192
	if uint32(bi+bj) < uint32(U) {
		bn = 0
		goto aw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if eu != 0 {
		bl = 1
		bm = bi
		goto ax
	}
	Fn4007(m, z)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bl = base.B2i32(uint32(U) <= uint32(bk+bj))
	bm = bk
ax:
	bn = bl & base.B2i32(uint32(bm+-16384) <= uint32(U))
aw:
	m.G0 = U
	if bn == 0 {
		goto H
	}
	goto G
av:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	if bq != ey {
		br = bq
		goto ay
	}
	ez = Fn64(m, l0)
	a = m.M
	if ez < 0 {
		goto az
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	br = eA
ay:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+br<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(eC+28)))
	if bs == 0 {
		goto I
	}
	A = bs
aA:
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if eD != 1009 {
		goto aB
	}
	bt = 8
	eE = *(*int32)(unsafe.Add(a, uint32(A+bt)))
	*(*int32)(unsafe.Add(a, uint32(l0+bt))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	*(*int32)(unsafe.Add(a, uint32(n+bp))) = eF
	af = 1
J:
	if af == 0 {
		goto aC
	}
	bv = l0 + 88
	eG = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = eG + -1
aD:
	ki = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = ki
	goto a
aC:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != eH {
		goto K
	}
	eI = Fn64(m, l0)
	a = m.M
	if -1 < eI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = l0 + 88
	eJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = eJ + -1
	b = 0
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	af = -1
	goto J
I:
	af = 0
	goto J
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if bu != 0 {
		A = bu
		goto aA
	}
	goto I
K:
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	eK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eK != 0 {
		*(*int32)(unsafe.Add(a, uint32(ag))) = ah + -1
		b = 0
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(eL+c<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	eN = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto L
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto aE
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eQ != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != eR {
		goto aF
	}
	eS = Fn64(m, l0)
	a = m.M
	if eS < 0 {
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eT != 0 {
		goto c
	}
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(eU+q<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	bF = 12
	X = *(*int32)(unsafe.Add(a, uint32(bE+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	if bG != eV {
		ai = bG
		goto aG
	}
	eW = Fn64(m, l0)
	a = m.M
	if eW < 0 {
		goto aH
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = eX
aG:
	eY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(eY+ai<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if eZ != 1 {
		bK = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bH = Fn793(m, e0)
	a = m.M
	if bH != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
s:
	if C == 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bL != e7 {
		aj = bL
		goto aJ
	}
	e8 = Fn64(m, l0)
	a = m.M
	if e8 < 0 {
		goto aK
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = e9
aJ:
	fa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(fa+aj<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fb != 11 {
		bN = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	bN = bM
aL:
	bO = bN
aM:
	if bO == 0 {
		goto t
	}
	ak = Fn165(m, l0)
	a = m.M
	if ak == 0 {
		goto t
	}
	bP = l0 + 88
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ + 1
	if bQ == 4000 {
		goto aN
	}
	fc = Fn5331(m)
	a = m.M
	fd = Fn4006(m, fc, 1)
	a = m.M
	if fd == 0 {
		goto aO
	}
aN:
	Fn95(m, l0)
	a = m.M
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fe != 0 {
		Y = 0
		goto u
	}
	bR = l0 + 8
	ff = *(*int32)(unsafe.Add(a, uint32(bR)))
	fg = Fn70(m, l0, 22)
	a = m.M
	if fg == 0 {
		goto O
	}
	al = Fn292(m, l0)
	a = m.M
	if al == 0 {
		goto O
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fh == 0 {
		Y = al
		goto u
	}
	fi = Fn4469(m)
	a = m.M
	if fi == 0 {
		Y = al
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aP:
	Y = 0
u:
	bS = l0 + 88
	fj = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fj + -1
	fk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fk != 0 {
		goto p
	}
	bT = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am+-1 < bT {
		D = bT
		goto P
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = am<<2 + fl + -4
	bU = am
aQ:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bV+-4) < 3 {
		goto aR
	}
	if bV != 0 {
		D = ao
		goto P
	}
aR:
	bW = bU + -1
	if 0 < bW {
		an = an + -4
		bU = bW
		goto aQ
	}
	D = ao
P:
	if D == 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(D+24)))
	fn = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ap = Fn110(m, l0, C, 2)
	a = m.M
	if ap != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aS:
	bX = 6
	fo = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ap != 0 {
		goto aT
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, fq, 16864310)
	a = m.M
	E = fp
v:
	ft = m.G0
	F = ft - 16
	m.G0 = F
	if E != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
Q:
	m.G0 = F + 16
	if G == 0 {
		goto aV
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fy == 0 {
		aa = G
		goto q
	}
aV:
	bY = 0
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*int32)(unsafe.Add(a, uint32(fz+88)))
	if bZ == bY {
		b0 = bY
		goto aW
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	b0 = fA
aW:
	if b0 != 0 {
		goto h
	}
	R = G
w:
	db = l0 + 88
	hd = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = hd + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if R != 0 {
		d = R
		goto b
	}
	dd = dc
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	he = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if he == 0 {
		goto aY
	}
	de = dd
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = de + -1
	b = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eP, 16891482)
	a = m.M
	goto M
aE:
	V = m.G0
	by = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bz = 8192
	if uint32(by+bz) < uint32(V) {
		bD = 0
		goto a0
	}
	eO = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if eO != 0 {
		bB = 1
		bC = by
		goto a1
	}
	Fn4007(m, B)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bB = base.B2i32(uint32(V) <= uint32(bA+bz))
	bC = bA
a1:
	bD = bB & base.B2i32(uint32(bC+-16384) <= uint32(V))
a0:
	m.G0 = V
	if bD == 0 {
		goto M
	}
	goto L
x:
	kb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn5197(m, kb, 16)
	a = m.M
	if y != 0 {
		goto a2
	}
a3:
	es = l0 + 88
	kh = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = kh + -1
	goto aD
b:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	bf = d
	goto x
aY:
	hf = Fn69(m, 1, 15, l0, 16894119)
	a = m.M
	if hf == 0 {
		goto a4
	}
	df = l0 + 88
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg + 1
	if dg == 4000 {
		goto a5
	}
	hg = Fn5331(m)
	a = m.M
	hh = Fn4006(m, hg, 1)
	a = m.M
	if hh == 0 {
		goto a6
	}
a5:
	Fn95(m, l0)
	a = m.M
a6:
	aJ = 0
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi != 0 {
		s = aJ
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != hj {
		goto R
	}
	hk = Fn64(m, l0)
	a = m.M
	if -1 < hk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
S:
	s = 0
i:
	dl = l0 + 88
	hz = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = hz + -1
	if s != 0 {
		d = s
		goto b
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	hA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hA == 0 {
		goto a8
	}
	dm = l0 + 88
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + -1
	b = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	hc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	de = hc + -1
	goto aZ
q:
	da = l0 + 88
	hb = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = hb + -1
	d = aa
	goto b
c:
	c8 = l0 + 88
	ha = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	dd = c9
	goto aX
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	fB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fB != 0 {
		goto c
	}
	b1 = l0 + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2 + 1
	if b2 == 4000 {
		goto a9
	}
	fC = Fn5331(m)
	a = m.M
	fD = Fn4006(m, fC, 1)
	a = m.M
	if fD == 0 {
		goto ba
	}
a9:
	Fn95(m, l0)
	a = m.M
ba:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fE != 0 {
		goto y
	}
	b3 = l0 + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	fF = Fn70(m, l0, 7)
	a = m.M
	if fF == 0 {
		goto z
	}
	aq = Fn318(m, l0)
	a = m.M
	if aq == 0 {
		goto z
	}
	fG = Fn70(m, l0, 8)
	a = m.M
	if fG == 0 {
		goto z
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fH == 0 {
		x = aq
		goto A
	}
	fI = Fn4469(m)
	a = m.M
	if fI == 0 {
		x = aq
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
y:
	x = 0
A:
	b6 = l0 + 88
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = fK + -1
	if x == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 != fL {
		ar = b7
		goto bb
	}
	fM = Fn64(m, l0)
	a = m.M
	if fM < 0 {
		goto bc
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = fN
bb:
	fO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(fO+ar<<2)))
	fP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if fP != 11 {
		b9 = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	b9 = b8
bd:
	ca = b9
be:
	if ca == 0 {
		goto B
	}
	as = Fn165(m, l0)
	a = m.M
	if as == 0 {
		goto B
	}
	cb = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + 1
	if cc == 4000 {
		goto bf
	}
	fQ = Fn5331(m)
	a = m.M
	fR = Fn4006(m, fQ, 1)
	a = m.M
	if fR == 0 {
		goto bg
	}
bf:
	Fn95(m, l0)
	a = m.M
bg:
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS != 0 {
		Z = 0
		goto C
	}
	cd = l0 + 8
	fT = *(*int32)(unsafe.Add(a, uint32(cd)))
	fU = Fn70(m, l0, 22)
	a = m.M
	if fU == 0 {
		goto T
	}
	at = Fn292(m, l0)
	a = m.M
	if at == 0 {
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fV == 0 {
		Z = at
		goto C
	}
	fW = Fn4469(m)
	a = m.M
	if fW == 0 {
		Z = at
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bh:
	Z = 0
C:
	ce = l0 + 88
	fX = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = fX + -1
	fY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fY != 0 {
		goto p
	}
	cf = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au+-1 < cf {
		H = cf
		goto U
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = au<<2 + fZ + -4
	cg = au
bi:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(ch+-4) < 3 {
		goto bj
	}
	if ch != 0 {
		H = aw
		goto U
	}
bj:
	ci = cg + -1
	if 0 < ci {
		av = av + -4
		cg = ci
		goto bi
	}
	H = aw
U:
	if H == 0 {
		goto c
	}
	cj = 6
	ck = 20
	f0 = *(*int32)(unsafe.Add(a, uint32(H+ck)))
	f1 = *(*int32)(unsafe.Add(a, uint32(H+24)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	if x != 0 {
		goto bk
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, f4, 16864310)
	a = m.M
	I = f3
D:
	f7 = m.G0
	J = f7 - 16
	m.G0 = J
	if I != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
V:
	m.G0 = J + 16
	if K == 0 {
		goto bm
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		aa = K
		goto q
	}
bm:
	cl = 0
	gd = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = *(*int32)(unsafe.Add(a, uint32(gd+88)))
	if cm == cl {
		cn = cl
		goto bn
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	cn = ge
bn:
	if cn == 0 {
		R = K
		goto w
	}
	goto h
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto s
N:
	C = bK
	goto s
aI:
	bI = Fn75(m, l0, bH)
	a = m.M
	if bI == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		C = 0
		goto s
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bJ = 20
	e3 = *(*int32)(unsafe.Add(a, uint32(w+bJ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+bJ)))
	e6 = Fn3795(m, bI, 1, e1, e2, e3, e4, e5)
	a = m.M
	bK = e6
	goto N
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bO = 0
	goto aM
O:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff
	goto aP
aT:
	if ak == 0 {
		fr = 0
		fs = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, fs, 16864351)
		a = m.M
		E = fr
		goto v
	}
	e = Fn5197(m, fo, 48)
	a = m.M
	if e == 0 {
		E = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	*(*int32)(unsafe.Add(a, uint32(e+44))) = fm
	*(*int32)(unsafe.Add(a, uint32(e+40))) = fn
	*(*int32)(unsafe.Add(a, uint32(e+36))) = W
	*(*int32)(unsafe.Add(a, uint32(e+32))) = X
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = Y
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ap
	E = e
	goto v
aU:
	fu = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if bX <= fu {
		G = E
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = 16813648
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bX
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[3]))
	fx = Fn88(m, l0, fw, fv, 16842889, F)
	a = m.M
	G = fx
	goto Q
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	gf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gf != 0 {
		goto c
	}
	co = Fn317(m, l0)
	a = m.M
	if co == 0 {
		goto E
	}
	cp = l0 + 88
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq + 1
	if cq == 4000 {
		goto bo
	}
	gg = Fn5331(m)
	a = m.M
	gh = Fn4006(m, gg, 1)
	a = m.M
	if gh == 0 {
		goto bp
	}
bo:
	Fn95(m, l0)
	a = m.M
bp:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gi != 0 {
		goto W
	}
	cr = l0 + 8
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = Fn297(m, l0)
	a = m.M
	if ct != 0 {
		L = ct
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	gj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gj != 0 {
		goto W
	}
	cu = Fn192(m, l0)
	a = m.M
	if cu != 0 {
		L = cu
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cs
W:
	L = 0
X:
	cv = l0 + 88
	gk = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = gk + -1
	if L == 0 {
		goto E
	}
	cw = 0
	gl = Fn68(m, cw, 5, l0, 22)
	a = m.M
	if gl == cw {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cx != gm {
		ax = cx
		goto bq
	}
	gn = Fn64(m, l0)
	a = m.M
	if gn < 0 {
		goto br
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = gp
bq:
	gq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(gq+ax<<2)))
	gr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if gr != 57 {
		cz = 0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	cz = cy
bs:
	ay = cz
bt:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gs != 0 {
		goto p
	}
	cA = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az+-1 < cA {
		N = cA
		goto Y
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = az<<2 + gt + -4
	cB = az
bu:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(cC+-4) < 3 {
		goto bv
	}
	if cC != 0 {
		N = aB
		goto Y
	}
bv:
	cD = cB + -1
	if 0 < cD {
		aA = aA + -4
		cB = cD
		goto bu
	}
	N = aB
Y:
	if N == 0 {
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(N+24)))
	gv = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cE = 0
	if ay == cE {
		aC = cE
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	cF = Fn793(m, gw)
	a = m.M
	if cF == 0 {
		goto bw
	}
	cG = Fn134(m, l0, cF)
	a = m.M
	if cG != 0 {
		aC = cG
		goto Z
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = 0
Z:
	gx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if L != 0 {
		goto bx
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, gz, 16864795)
	a = m.M
	O = gy
aa:
	if O == 0 {
		goto by
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gA == 0 {
		aa = O
		goto q
	}
by:
	cH = 0
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(gB+88)))
	if cI == cH {
		cJ = cH
		goto bz
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	cJ = gC
bz:
	if cJ == 0 {
		R = O
		goto w
	}
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fJ != 0 {
		goto y
	}
	b5 = Fn352(m, l0)
	a = m.M
	if b5 != 0 {
		x = b5
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b4
	goto y
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = 0
	goto be
T:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fT
	goto bh
bk:
	if as == 0 {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, f6, 16864351)
		a = m.M
		I = f5
		goto D
	}
	f = Fn5197(m, f2, 48)
	a = m.M
	if f == 0 {
		I = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f+44))) = f1
	*(*int32)(unsafe.Add(a, uint32(f+40))) = f0
	*(*int32)(unsafe.Add(a, uint32(f+36))) = W
	*(*int32)(unsafe.Add(a, uint32(f+32))) = X
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(f+8))) = as
	*(*int32)(unsafe.Add(a, uint32(f+4))) = x
	I = f
	goto D
bl:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if cj <= f8 {
		K = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 16813617
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cj
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[3]))
	gb = Fn88(m, l0, ga, f9, 16842889, J)
	a = m.M
	K = gb
	goto V
E:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	gD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gD != 0 {
		goto c
	}
	cK = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL + 1
	if cL == 4000 {
		goto bA
	}
	gE = Fn5331(m)
	a = m.M
	gF = Fn4006(m, gE, 1)
	a = m.M
	if gF == 0 {
		goto bB
	}
bA:
	Fn95(m, l0)
	a = m.M
bB:
	gG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gG != 0 {
		goto j
	}
	cM = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = Fn352(m, l0)
	a = m.M
	if cN != 0 {
		o = cN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = aD
	gH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gH != 0 {
		goto j
	}
	cO = Fn74(m, l0)
	a = m.M
	if cO == 0 {
		goto bC
	}
	aE = Fn110(m, l0, cO, 2)
	a = m.M
	if aE == 0 {
		goto bD
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gI == 0 {
		o = aE
		goto k
	}
bD:
	gJ = Fn4469(m)
	a = m.M
	if gJ == 0 {
		o = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	o = 0
k:
	cP = l0 + 88
	gP = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = gP + -1
	if o == 0 {
		goto ab
	}
	cQ = Fn319(m, l0)
	a = m.M
	if cQ == 0 {
		goto ab
	}
	cR = l0 + 88
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS + 1
	if cS == 4000 {
		goto bE
	}
	gQ = Fn5331(m)
	a = m.M
	gR = Fn4006(m, gQ, 1)
	a = m.M
	if gR == 0 {
		goto bF
	}
bE:
	Fn95(m, l0)
	a = m.M
bF:
	gS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gS != 0 {
		goto ac
	}
	cT = l0 + 8
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = Fn297(m, l0)
	a = m.M
	if cV != 0 {
		P = cV
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	gT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gT != 0 {
		goto ac
	}
	cW = Fn192(m, l0)
	a = m.M
	if cW != 0 {
		P = cW
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cU
ac:
	P = 0
ad:
	cX = l0 + 88
	gU = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gU + -1
	if P == 0 {
		goto c
	}
	cY = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aG+-1 < cY {
		Q = cY
		goto ae
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = aG<<2 + gV + -4
	cZ = aG
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(c0+-4) < 3 {
		goto bH
	}
	if c0 != 0 {
		Q = aI
		goto ae
	}
bH:
	c1 = cZ + -1
	if 0 < c1 {
		aH = aH + -4
		cZ = c1
		goto bG
	}
	Q = aI
ae:
	if Q == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	c3 = 20
	gW = *(*int32)(unsafe.Add(a, uint32(Q+c3)))
	gX = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	gY = *(*int32)(unsafe.Add(a, uint32(l0+c3)))
	if o != 0 {
		goto bI
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, g0, 16864541)
	a = m.M
	r = gZ
r:
	if r == 0 {
		goto bJ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g5 == 0 {
		aa = r
		goto q
	}
bJ:
	c5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*int32)(unsafe.Add(a, uint32(g6+88)))
	if c6 == c5 {
		c7 = c5
		goto bK
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	c7 = g7
bK:
	if c7 == 0 {
		R = r
		goto w
	}
	goto h
br:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto bt
bx:
	g = Fn5197(m, gx, 48)
	a = m.M
	if g == 0 {
		O = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 6
	*(*int32)(unsafe.Add(a, uint32(g+44))) = gu
	*(*int32)(unsafe.Add(a, uint32(g+40))) = gv
	*(*int32)(unsafe.Add(a, uint32(g+36))) = W
	*(*int32)(unsafe.Add(a, uint32(g+32))) = X
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(g+8))) = L
	*(*int32)(unsafe.Add(a, uint32(g+4))) = co
	O = g
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if g8 == 0 {
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g9 != 0 {
		goto c
	}
	Fn320(m, l0)
	a = m.M
	goto p
bC:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	gK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gK != 0 {
		goto j
	}
	gL = Fn70(m, l0, 7)
	a = m.M
	if gL == 0 {
		goto F
	}
	aF = Fn318(m, l0)
	a = m.M
	if aF == 0 {
		goto F
	}
	gM = Fn70(m, l0, 8)
	a = m.M
	if gM == 0 {
		goto F
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gN == 0 {
		o = aF
		goto k
	}
	gO = Fn4469(m)
	a = m.M
	if gO == 0 {
		o = aF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
F:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	goto j
bI:
	if c2 == 0 {
		g1 = 0
		g2 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, g2, 16864582)
		a = m.M
		r = g1
		goto r
	}
	if P == 0 {
		g3 = 0
		g4 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, g4, 16864619)
		a = m.M
		r = g3
		goto r
	}
	h = Fn5197(m, gY, 48)
	a = m.M
	if h == 0 {
		r = 0
		goto r
	}
	c4 = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	*(*int32)(unsafe.Add(a, uint32(h+44))) = gX
	*(*int32)(unsafe.Add(a, uint32(h+40))) = gW
	*(*int32)(unsafe.Add(a, uint32(h+36))) = W
	*(*int32)(unsafe.Add(a, uint32(h+32))) = X
	*(*int32)(unsafe.Add(a, uint32(h+12))) = P
	*(*int32)(unsafe.Add(a, uint32(h+c4))) = c2
	*(*int32)(unsafe.Add(a, uint32(h+4))) = o
	r = h
	goto r
R:
	hm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dh = *(*int32)(unsafe.Add(a, uint32(hm+aK<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	ho = *(*int32)(unsafe.Add(a, uint32(dh+12)))
	hp = Fn73(m, l0, 16894119)
	a = m.M
	if hp == 0 {
		goto l
	}
	di = Fn74(m, l0)
	a = m.M
	if di == 0 {
		goto l
	}
	hq = Fn205(m, l0)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hr != 0 {
		goto l
	}
	hs = Fn70(m, l0, 22)
	a = m.M
	if hs == 0 {
		goto l
	}
	dj = Fn165(m, l0)
	a = m.M
	if dj == 0 {
		goto l
	}
	aL = Fn76(m, l0)
	a = m.M
	if aL == 0 {
		s = aJ
		goto i
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	hu = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	dk = Fn110(m, l0, di, 2)
	a = m.M
	if dk != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bL:
	hv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hw = Fn3748(m, dk, hq, dj, ho, hn, hu, ht, hv)
	a = m.M
	aM = Fn189(m, l0, 12, 16813678, hw)
	a = m.M
	if aM == 0 {
		goto bM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hx == 0 {
		s = aM
		goto i
	}
bM:
	hy = Fn4469(m)
	a = m.M
	if hy == 0 {
		s = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto S
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hl != 0 {
		s = aJ
		goto i
	}
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aK
	goto S
a8:
	hC = Fn66(m, 1, 16, l0)
	a = m.M
	if hC == 0 {
		goto bN
	}
	dn = Fn323(m, l0)
	a = m.M
	if dn != 0 {
		d = dn
		goto b
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	hD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hD != 0 {
		do = l0 + 88
		hE = *(*int32)(unsafe.Add(a, uint32(do)))
		*(*int32)(unsafe.Add(a, uint32(do))) = hE + -1
		b = 0
		goto a
	}
	aN = Fn192(m, l0)
	a = m.M
	if aN == 0 {
		goto bO
	}
	dp = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aO+-1 < dp {
		S = dp
		goto af
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = aO<<2 + hF + -4
	dq = aO
bP:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	dr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(dr+-4) < 3 {
		goto bQ
	}
	if dr != 0 {
		S = aQ
		goto af
	}
bQ:
	ds = dq + -1
	if 0 < ds {
		aP = aP + -4
		dq = ds
		goto bP
	}
	S = aQ
af:
	if S != 0 {
		goto bR
	}
	dt = l0 + 88
	hG = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = hG + -1
	b = 0
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	hR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hR == 0 {
		goto bS
	}
	dz = l0 + 88
	hS = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hS + -1
	b = 0
	goto a
bR:
	du = 20
	hH = *(*int32)(unsafe.Add(a, uint32(S+du)))
	hI = *(*int32)(unsafe.Add(a, uint32(S+24)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l0+du)))
	if aN != 0 {
		goto bT
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, hL, 16835916)
	a = m.M
	T = hK
ag:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	if T == 0 {
		goto bU
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hM == 0 {
		bf = T
		goto x
	}
bU:
	dv = 0
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*int32)(unsafe.Add(a, uint32(hN+88)))
	if dw == dv {
		dx = dv
		goto bV
	}
	hO = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = hO
bV:
	if dx != 0 {
		goto bW
	}
	hP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = hP
	goto x
bT:
	p = Fn5197(m, hJ, 48)
	a = m.M
	if p == 0 {
		T = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 25
	*(*int32)(unsafe.Add(a, uint32(p+44))) = hI
	*(*int32)(unsafe.Add(a, uint32(p+40))) = hH
	*(*int32)(unsafe.Add(a, uint32(p+36))) = eM
	*(*int32)(unsafe.Add(a, uint32(p+32))) = eN
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aN
	T = p
	goto ag
bW:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dy = l0 + 88
	hQ = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hQ + -1
	b = 0
	goto a
bS:
	hT = Fn68(m, 1, 5, l0, 522)
	a = m.M
	if hT == 0 {
		goto bX
	}
	dA = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB + 1
	if dB == 4000 {
		goto bY
	}
	hU = Fn5331(m)
	a = m.M
	hV = Fn4006(m, hU, 1)
	a = m.M
	if hV == 0 {
		goto bZ
	}
bY:
	Fn95(m, l0)
	a = m.M
bZ:
	aR = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hW != 0 {
		t = aR
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS != hX {
		goto ah
	}
	hY = Fn64(m, l0)
	a = m.M
	if -1 < hY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ai:
	t = 0
m:
	dE = l0 + 88
	ib = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ib + -1
	if t != 0 {
		d = t
		goto b
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	ic = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ic == 0 {
		goto b1
	}
	dF = l0 + 88
	id = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = id + -1
	b = 0
	goto a
ah:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(h0+aS<<2)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dC+16)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	h3 = Fn70(m, l0, 522)
	a = m.M
	if h3 == 0 {
		goto aj
	}
	h4 = Fn192(m, l0)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h5 != 0 {
		goto aj
	}
	aT = Fn76(m, l0)
	a = m.M
	if aT == 0 {
		t = aR
		goto m
	}
	dD = 20
	h6 = *(*int32)(unsafe.Add(a, uint32(aT+dD)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+dD)))
	aU = Fn3745(m, h4, h2, h1, h6, h7, h8)
	a = m.M
	if aU == 0 {
		goto b2
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h9 == 0 {
		t = aU
		goto m
	}
b2:
	ia = Fn4469(m)
	a = m.M
	if ia == 0 {
		t = aU
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto ai
b0:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hZ != 0 {
		t = aR
		goto m
	}
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS
	goto ai
b1:
	ie = Fn68(m, 1, 5, l0, 632)
	a = m.M
	if ie == 0 {
		goto b3
	}
	dG = Fn325(m, l0)
	a = m.M
	if dG != 0 {
		d = dG
		goto b
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	ig = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ig != 0 {
		dH = l0 + 88
		ih = *(*int32)(unsafe.Add(a, uint32(dH)))
		*(*int32)(unsafe.Add(a, uint32(dH))) = ih + -1
		b = 0
		goto a
	}
	ii = Fn68(m, 1, 5, l0, 527)
	a = m.M
	if ii == 0 {
		goto b4
	}
	dI = l0 + 88
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ + 1
	if dJ == 4000 {
		goto b5
	}
	ij = Fn5331(m)
	a = m.M
	ik = Fn4006(m, ij, 1)
	a = m.M
	if ik == 0 {
		goto b6
	}
b5:
	Fn95(m, l0)
	a = m.M
b6:
	ab = 0
	il = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if il != 0 {
		i = ab
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	im = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aV != im {
		goto ak
	}
	in = Fn64(m, l0)
	a = m.M
	if -1 < in {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
d:
	dM = l0 + 88
	iy = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = iy + -1
	if i != 0 {
		d = i
		goto b
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	iz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iz == 0 {
		goto b8
	}
	dN = l0 + 88
	iA = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = iA + -1
	b = 0
	goto a
ak:
	ip = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(ip+aV<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	ir = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	is = Fn70(m, l0, 527)
	a = m.M
	if is == 0 {
		goto b9
	}
	aW = Fn76(m, l0)
	a = m.M
	if aW == 0 {
		i = ab
		goto d
	}
	dL = 20
	it = *(*int32)(unsafe.Add(a, uint32(aW+dL)))
	iu = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	iv = *(*int32)(unsafe.Add(a, uint32(l0+dL)))
	aX = Fn3767(m, ir, iq, it, iu, iv)
	a = m.M
	if aX == 0 {
		goto ca
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iw == 0 {
		i = aX
		goto d
	}
ca:
	ix = Fn4469(m)
	a = m.M
	if ix == 0 {
		i = aX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto d
b7:
	io = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if io != 0 {
		i = ab
		goto d
	}
	goto ak
b9:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aV
	i = ab
	goto d
b8:
	iB = Fn68(m, 1, 5, l0, 634)
	a = m.M
	if iB == 0 {
		goto cb
	}
	dO = Fn326(m, l0)
	a = m.M
	if dO != 0 {
		d = dO
		goto b
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	iC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iC != 0 {
		dP = l0 + 88
		iD = *(*int32)(unsafe.Add(a, uint32(dP)))
		*(*int32)(unsafe.Add(a, uint32(dP))) = iD + -1
		b = 0
		goto a
	}
	iE = Fn68(m, 1, 5, l0, 588)
	a = m.M
	if iE == 0 {
		goto cc
	}
	dQ = l0 + 88
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR + 1
	if dR == 4000 {
		goto cd
	}
	iF = Fn5331(m)
	a = m.M
	iG = Fn4006(m, iF, 1)
	a = m.M
	if iG == 0 {
		goto ce
	}
cd:
	Fn95(m, l0)
	a = m.M
ce:
	ac = 0
	iH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iH != 0 {
		j = ac
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aY != iI {
		goto al
	}
	iJ = Fn64(m, l0)
	a = m.M
	if -1 < iJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
e:
	dV = l0 + 88
	iT = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = iT + -1
	if j != 0 {
		d = j
		goto b
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	iU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iU == 0 {
		goto cg
	}
	dW = l0 + 88
	iV = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = iV + -1
	b = 0
	goto a
al:
	iL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(iL+aY<<2)))
	iM = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	iN = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	dT = Fn297(m, l0)
	a = m.M
	if dT == 0 {
		goto ch
	}
	aZ = Fn76(m, l0)
	a = m.M
	if aZ == 0 {
		j = ac
		goto e
	}
	dU = 20
	iO = *(*int32)(unsafe.Add(a, uint32(aZ+dU)))
	iP = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+dU)))
	a0 = Fn3766(m, dT, iN, iM, iO, iP, iQ)
	a = m.M
	if a0 == 0 {
		goto ci
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iR == 0 {
		j = a0
		goto e
	}
ci:
	iS = Fn4469(m)
	a = m.M
	if iS == 0 {
		j = a0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto e
cf:
	iK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iK != 0 {
		j = ac
		goto e
	}
	goto al
ch:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aY
	j = ac
	goto e
cg:
	iW = Fn68(m, 1, 5, l0, 638)
	a = m.M
	if iW == 0 {
		goto cj
	}
	dX = Fn328(m, l0)
	a = m.M
	if dX != 0 {
		d = dX
		goto b
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	iX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iX != 0 {
		dY = l0 + 88
		iY = *(*int32)(unsafe.Add(a, uint32(dY)))
		*(*int32)(unsafe.Add(a, uint32(dY))) = iY + -1
		b = 0
		goto a
	}
	iZ = Fn68(m, 1, 5, l0, 528)
	a = m.M
	if iZ == 0 {
		goto ck
	}
	dZ = l0 + 88
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
	if d0 == 4000 {
		goto cl
	}
	i0 = Fn5331(m)
	a = m.M
	i1 = Fn4006(m, i0, 1)
	a = m.M
	if i1 == 0 {
		goto cm
	}
cl:
	Fn95(m, l0)
	a = m.M
cm:
	ad = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i2 != 0 {
		k = ad
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a1 != i3 {
		goto am
	}
	i4 = Fn64(m, l0)
	a = m.M
	if -1 < i4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
f:
	d3 = l0 + 88
	jf = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = jf + -1
	if k != 0 {
		d = k
		goto b
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	jg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jg == 0 {
		goto co
	}
	d4 = l0 + 88
	jh = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = jh + -1
	b = 0
	goto a
am:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(i6+a1<<2)))
	i7 = *(*int32)(unsafe.Add(a, uint32(d1+16)))
	i8 = *(*int32)(unsafe.Add(a, uint32(d1+12)))
	i9 = Fn70(m, l0, 528)
	a = m.M
	if i9 == 0 {
		goto cp
	}
	a2 = Fn76(m, l0)
	a = m.M
	if a2 == 0 {
		k = ad
		goto f
	}
	d2 = 20
	ja = *(*int32)(unsafe.Add(a, uint32(a2+d2)))
	jb = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	jc = *(*int32)(unsafe.Add(a, uint32(l0+d2)))
	a3 = Fn3768(m, i8, i7, ja, jb, jc)
	a = m.M
	if a3 == 0 {
		goto cq
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jd == 0 {
		k = a3
		goto f
	}
cq:
	je = Fn4469(m)
	a = m.M
	if je == 0 {
		k = a3
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto f
cn:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i5 != 0 {
		k = ad
		goto f
	}
	goto am
cp:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a1
	k = ad
	goto f
co:
	ji = Fn68(m, 1, 5, l0, 529)
	a = m.M
	if ji == 0 {
		goto cr
	}
	d5 = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
	if d6 == 4000 {
		goto cs
	}
	jj = Fn5331(m)
	a = m.M
	jk = Fn4006(m, jj, 1)
	a = m.M
	if jk == 0 {
		goto ct
	}
cs:
	Fn95(m, l0)
	a = m.M
ct:
	ae = 0
	jl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jl != 0 {
		l = ae
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a4 != jm {
		goto an
	}
	jn = Fn64(m, l0)
	a = m.M
	if -1 < jn {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
g:
	d9 = l0 + 88
	jy = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = jy + -1
	if l != 0 {
		d = l
		goto b
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	jz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jz == 0 {
		goto cv
	}
	ea = l0 + 88
	jA = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = jA + -1
	b = 0
	goto a
an:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(jp+a4<<2)))
	jq = *(*int32)(unsafe.Add(a, uint32(d7+16)))
	jr = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	js = Fn70(m, l0, 529)
	a = m.M
	if js == 0 {
		goto cw
	}
	a5 = Fn76(m, l0)
	a = m.M
	if a5 == 0 {
		l = ae
		goto g
	}
	d8 = 20
	jt = *(*int32)(unsafe.Add(a, uint32(a5+d8)))
	ju = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	jv = *(*int32)(unsafe.Add(a, uint32(l0+d8)))
	a6 = Fn3769(m, jr, jq, jt, ju, jv)
	a = m.M
	if a6 == 0 {
		goto cx
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jw == 0 {
		l = a6
		goto g
	}
cx:
	jx = Fn4469(m)
	a = m.M
	if jx == 0 {
		l = a6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto g
cu:
	jo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jo != 0 {
		l = ae
		goto g
	}
	goto an
cw:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a4
	l = ae
	goto g
cv:
	jB = Fn68(m, 1, 5, l0, 530)
	a = m.M
	if jB == 0 {
		goto cy
	}
	eb = l0 + 88
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec + 1
	if ec == 4000 {
		goto cz
	}
	jC = Fn5331(m)
	a = m.M
	jD = Fn4006(m, jC, 1)
	a = m.M
	if jD == 0 {
		goto cA
	}
cz:
	Fn95(m, l0)
	a = m.M
cA:
	a7 = 0
	jE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jE != 0 {
		u = a7
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a8 != jF {
		goto ao
	}
	jG = Fn64(m, l0)
	a = m.M
	if -1 < jG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ap:
	u = 0
n:
	eg = l0 + 88
	jR = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = jR + -1
	if u != 0 {
		d = u
		goto b
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	jS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jS == 0 {
		goto cC
	}
	eh = l0 + 88
	jT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = jT + -1
	b = 0
	goto a
ao:
	jI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(jI+a8<<2)))
	jJ = *(*int32)(unsafe.Add(a, uint32(ed+16)))
	jK = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	jL = Fn70(m, l0, 530)
	a = m.M
	if jL == 0 {
		goto aq
	}
	ee = Fn351(m, l0)
	a = m.M
	if ee == 0 {
		goto aq
	}
	a9 = Fn76(m, l0)
	a = m.M
	if a9 == 0 {
		u = a7
		goto n
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	jN = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	ef = Fn106(m, l0, ee)
	a = m.M
	if ef != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
cD:
	jO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ba = Fn3764(m, ef, jK, jJ, jN, jM, jO)
	a = m.M
	if ba == 0 {
		goto cE
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jP == 0 {
		u = ba
		goto n
	}
cE:
	jQ = Fn4469(m)
	a = m.M
	if jQ == 0 {
		u = ba
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto ap
cB:
	jH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jH != 0 {
		u = a7
		goto n
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a8
	goto ap
cC:
	jU = Fn68(m, 1, 5, l0, 531)
	a = m.M
	if jU == 0 {
		goto cF
	}
	ei = l0 + 88
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej + 1
	if ej == 4000 {
		goto cG
	}
	jV = Fn5331(m)
	a = m.M
	jW = Fn4006(m, jV, 1)
	a = m.M
	if jW == 0 {
		goto cH
	}
cG:
	Fn95(m, l0)
	a = m.M
cH:
	bb = 0
	jX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jX != 0 {
		v = bb
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != jY {
		goto ar
	}
	jZ = Fn64(m, l0)
	a = m.M
	if -1 < jZ {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
as:
	v = 0
o:
	en = l0 + 88
	ka = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ka + -1
	if v != 0 {
		d = v
		goto b
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	d = 0
	goto b
ar:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(j1+bc<<2)))
	j2 = *(*int32)(unsafe.Add(a, uint32(ek+16)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	j4 = Fn70(m, l0, 531)
	a = m.M
	if j4 == 0 {
		goto at
	}
	el = Fn351(m, l0)
	a = m.M
	if el == 0 {
		goto at
	}
	bd = Fn76(m, l0)
	a = m.M
	if bd == 0 {
		v = bb
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bd+24)))
	j6 = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	em = Fn106(m, l0, el)
	a = m.M
	if em != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
cJ:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	be = Fn3765(m, em, j3, j2, j6, j5, j7)
	a = m.M
	if be == 0 {
		goto cK
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j8 == 0 {
		v = be
		goto o
	}
cK:
	j9 = Fn4469(m)
	a = m.M
	if j9 == 0 {
		v = be
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto as
cI:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j0 != 0 {
		v = bb
		goto o
	}
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	goto as
a2:
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(y+eo))) = bf
	kc = *(*int32)(unsafe.Add(a, uint32(l0+eo)))
	ep = kc + c<<2
	kd = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = 28
	ke = *(*int32)(unsafe.Add(a, uint32(kd+eq)))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ke
	*(*int32)(unsafe.Add(a, uint32(y))) = 1009
	er = 8
	kf = *(*int32)(unsafe.Add(a, uint32(l0+er)))
	*(*int32)(unsafe.Add(a, uint32(y+er))) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(kg+eq))) = y
	goto a3
}
func Fn242(m *base.Module, l0 int32) int32 {
	a := m.M
	var dw, c, aZ, a0, y, K, a1, a2, dx, a3, a4, a5, a6, dy, dz, dA int32
	var a7, a8, dB, z, L, a9, ba, dC, bb, bc, bd, be, dD, dE, dF, bf int32
	var dG, dH, d, dI, b, l, ag, bg, bh, g, ah, A, e, bi, B, N int32
	var bj, bk, dJ, bl, bm, bn, bo, dK, dL, ai, bp, dM, dN, dO, aj, dP int32
	var bq, dQ, br, bs, bt, dR, dS, dT, ak, dU, bu, dV, bv, bw, al, bx int32
	var dW, dX, dY, am, dZ, by, d0, bz, bA, an, bB, d1, d2, d3, d4, d5 int32
	var q, r, d6, bC, bD, bE, O, d7, P, d8, d9, bF, ao, ea, bG, eb int32
	var ec, C, bH, ap, aq, bI, ed, Q, ee, ef, eg, bJ, bK, eh, ei, ar int32
	var bL, ej, bM, ek, bN, el, bO, em, en, eo, as, ep, bP, eq, bQ, bR int32
	var at, bS, er, es, et, au, eu, bT, ev, bU, bV, av, bW, ew, ex, ey int32
	var ez, eA, s, t, eB, bX, eC, bY, eD, bZ, eE, eF, b0, D, R, b1 int32
	var b2, eG, b3, b4, b5, b6, eH, eI, b7, eJ, eK, eL, aw, eM, eN, eO int32
	var eP, b8, eQ, eR, eS, ax, eT, b9, eU, ca, cb, cc, E, S, cd, ce int32
	var eV, cf, cg, ch, ci, eW, eX, eY, cj, ay, F, T, ck, cl, eZ, cm int32
	var cn, co, cp, e0, e1, e2, e3, cq, e4, e5, e6, e7, az, f, h, aA int32
	var cr, G, aB, cs, H, U, ct, cu, e8, cv, cw, cx, cy, e9, fa, cz int32
	var cA, fb, fc, fd, aC, fe, cB, ff, cC, aD, cD, fg, cE, aE, cF, cG int32
	var fh, fi, fj, fk, fl, fm, fn, aF, fo, aG, u, fp, n, cH, o, cI int32
	var V, W, fq, X, fr, fs, ft, fu, cJ, fv, fw, cK, fx, aH, cL, Y int32
	var cM, cN, fy, fz, cO, fA, cP, cQ, fB, fC, fD, aI, fE, cR, fF, cS int32
	var cT, fG, fH, fI, cU, fJ, I, cV, cW, fK, Z, fL, fM, cX, aJ, fN int32
	var cY, fO, fP, J, cZ, aK, aL, c0, fQ, aa, fR, fS, fT, c1, c2, fU int32
	var c3, fV, c4, fW, c5, fX, fY, aM, fZ, f0, f1, f2, i, c6, f3, f4 int32
	var f5, f6, ab, c7, c8, f7, f8, c9, f9, da, ga, gb, gc, gd, db, v int32
	var ge, gf, gg, gh, gi, gj, gk, gl, dc, gm, dd, gn, de, df, aN, dg int32
	var dh, gp, gq, gr, di, gs, gt, gu, gv, aO, gw, aP, w, gx, j, dj int32
	var p, dk, ac, ad, gy, ae, gz, gA, gB, gC, dl, gD, gE, dm, gF, aQ int32
	var dn, af, do, dp, gG, gH, dq, aR, gI, dr, gJ, ds, gK, dt, gL, du int32
	var dv, gM, gN, k, x, gO, aS, aT, aU, aV, aW, aX, aY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dH, ea, eh, e5, fj, fn, fo, fp, fN, fU, f1, gb, gr, gv, gw, gx
	_ = gN
	dw = m.G0
	c = dw - 48
	m.G0 = c
	aZ = l0 + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 + 1
	if a0 == 4000 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		goto S
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dz == 0 {
		goto T
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aS = l0
	aT = c
	aU = dA
r:
	aV = aS
	aW = aT
	aX = 0
	aY = aU
s:
	*(*int32)(unsafe.Add(a, uint32(aV+88))) = aY + -1
	m.G0 = aW + 48
	return aX
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dy, 16891482)
	a = m.M
	goto q
S:
	K = m.G0
	a1 = *(*int32)(unsafe.Add(a, uint32(y+788)))
	a2 = 8192
	if uint32(a1+a2) < uint32(K) {
		a6 = 0
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y+792)))
	if dx != 0 {
		a4 = 1
		a5 = a1
		goto V
	}
	Fn4007(m, y)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(y+788)))
	a4 = base.B2i32(uint32(K) <= uint32(a3+a2))
	a5 = a3
V:
	a6 = a4 & base.B2i32(uint32(a5+-16384) <= uint32(K))
U:
	m.G0 = K
	if a6 == 0 {
		goto q
	}
	goto p
T:
	a7 = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8 + 1
	dB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a8 == 4000 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto W
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dE != 0 {
		k = l0
		x = c
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = Fn2579(m, 4)
	a = m.M
	if bf != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = Fn1228(m, dG)
	a = m.M
	k = l0
	x = c
d:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = dB
	gO = *(*int32)(unsafe.Add(a, uint32(k+88)))
	aS = k
	aT = x
	aU = gO + -1
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dD, 16891482)
	a = m.M
	goto u
W:
	L = m.G0
	a9 = *(*int32)(unsafe.Add(a, uint32(z+788)))
	ba = 8192
	if uint32(a9+ba) < uint32(L) {
		be = 0
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if dC != 0 {
		bc = 1
		bd = a9
		goto Z
	}
	Fn4007(m, z)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bc = base.B2i32(uint32(L) <= uint32(bb+ba))
	bd = bb
Z:
	be = bc & base.B2i32(uint32(bd+-16384) <= uint32(L))
Y:
	m.G0 = L
	if be == 0 {
		goto u
	}
	goto t
X:
	d = l0 + 60
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI != 0 {
		k = l0
		x = c
		goto d
	}
	b = l0 + 88
	l = l0 + 8
	ag = l0 + 20
	bg = 0
	bh = dF
	g = bf
	ah = bg
	A = 1
	e = bg
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 1
	if bi == 4000 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto ab
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bh
	if e == 0 {
		goto ac
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gt == 0 {
		goto ad
	}
ac:
	Fn2582(m, g)
	a = m.M
	k = l0
	x = c
	goto d
a:
	di = l0 + 88
	gs = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = gs + -1
	goto w
ae:
	Fn2582(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	gr = Fn1228(m, gq)
	a = m.M
	k = l0
	x = c
	goto d
x:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if dL != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bp != dM {
		aj = bp
		goto af
	}
	dN = Fn64(m, l0)
	a = m.M
	if dN < 0 {
		goto ag
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = dO
af:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(dP+aj<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dQ != 716 {
		br = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	br = bq
ah:
	bs = br
ai:
	if bs == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bt != dR {
		ak = bt
		goto aj
	}
	dS = Fn64(m, l0)
	a = m.M
	if dS < 0 {
		goto ak
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = dT
aj:
	dU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(dU+ak<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dV != 712 {
		bv = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bv = bu
al:
	bw = bv
am:
	if bw == 0 {
		goto e
	}
	al = Fn191(m, l0)
	a = m.M
	if al == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bx != dW {
		am = bx
		goto an
	}
	dX = Fn64(m, l0)
	a = m.M
	if dX < 0 {
		goto ao
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = dY
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	by = *(*int32)(unsafe.Add(a, uint32(dZ+am<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if d0 != 713 {
		bz = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am + 1
	bz = by
ap:
	bA = bz
aq:
	if bA == 0 {
		goto e
	}
	an = Fn213(m, l0)
	a = m.M
	if an == 0 {
		goto a
	}
	bB = Fn253(m, l0)
	a = m.M
	if bB == 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if al != 0 {
		goto ar
	}
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d3, 16863310)
	a = m.M
	r = d2
f:
	if r != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	ar = 0
y:
	bL = 0
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*int32)(unsafe.Add(a, uint32(ej+88)))
	if bM == bL {
		bN = bL
		goto at
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	bN = ek
at:
	if bN == 0 {
		aM = ar
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dK, 16891482)
	a = m.M
	goto x
ab:
	N = m.G0
	bj = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bk = 8192
	if uint32(bj+bk) < uint32(N) {
		bo = 0
		goto au
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if dJ != 0 {
		bm = 1
		bn = bj
		goto av
	}
	Fn4007(m, B)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bm = base.B2i32(uint32(N) <= uint32(bl+bk))
	bn = bl
av:
	bo = bm & base.B2i32(uint32(bn+-16384) <= uint32(N))
au:
	m.G0 = N
	if bo == 0 {
		goto x
	}
	goto v
A:
	if e != A {
		aN = g
		dg = A
		goto aw
	}
	df = Fn2581(m, g, A<<3)
	a = m.M
	if df == 0 {
		goto ae
	}
	aN = df
	dg = A << 1
aw:
	*(*int32)(unsafe.Add(a, uint32(aN+e<<2))) = de
	dh = 1
	gp = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = gp
	g = aN
	ah = ah + dh
	A = dg
	e = e + dh
	goto aa
B:
	gn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn + -1
	de = dd
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if f4 == 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f5 != 0 {
		goto a
	}
	f6 = m.G0
	ab = f6 - 16
	m.G0 = ab
	c7 = l0 + 88
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8 + 1
	if c8 == 4000 {
		goto ax
	}
	f7 = Fn5331(m)
	a = m.M
	f8 = Fn4006(m, f7, 1)
	a = m.M
	if f8 == 0 {
		goto ay
	}
ax:
	Fn95(m, l0)
	a = m.M
ay:
	c9 = l0 + 60
	f9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if f9 != 0 {
		goto g
	}
	da = l0 + 8
	ga = *(*int32)(unsafe.Add(a, uint32(da)))
	gb = Fn70(m, l0, 716)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gc != 0 {
		goto h
	}
	gd = Fn70(m, l0, 712)
	a = m.M
	if gd == 0 {
		goto h
	}
	db = Fn192(m, l0)
	a = m.M
	if db == 0 {
		goto h
	}
	v = Fn145(m, db, 2)
	a = m.M
	if v != 0 {
		goto az
	}
	ge = Fn4469(m)
	a = m.M
	if ge == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	gl = Fn4469(m)
	a = m.M
	if gl == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	dc = l0 + 88
	gm = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gm + -1
	m.G0 = ab + 16
	goto a
c:
	c6 = l0 + 88
	f3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = f3 + -1
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = i + -1
	goto c
aA:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	f1 = Fn1228(m, f0)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = f2 + -1
	goto b
z:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ + -1
	if aM == 0 {
		goto w
	}
	de = aM
	goto A
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if el != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	em = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bO != em {
		as = bO
		goto aB
	}
	en = Fn64(m, l0)
	a = m.M
	if en < 0 {
		goto aC
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = eo
aB:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(ep+as<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if eq != 712 {
		bQ = 0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = as + 1
	bQ = bP
aD:
	bR = bQ
aE:
	if bR == 0 {
		goto i
	}
	at = Fn191(m, l0)
	a = m.M
	if at == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	er = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bS != er {
		au = bS
		goto aF
	}
	es = Fn64(m, l0)
	a = m.M
	if es < 0 {
		goto aG
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = et
aF:
	eu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(eu+au<<2)))
	ev = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ev != 713 {
		bU = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au + 1
	bU = bT
aH:
	bV = bU
aI:
	if bV == 0 {
		goto i
	}
	av = Fn213(m, l0)
	a = m.M
	if av == 0 {
		goto a
	}
	bW = Fn253(m, l0)
	a = m.M
	if bW == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if at != 0 {
		goto aJ
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ey, 16863310)
	a = m.M
	t = ex
j:
	if t == 0 {
		goto E
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if eB != 0 {
		goto E
	}
	dd = t
	goto B
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = 0
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = 0
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bA = 0
	goto aq
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 5 < d6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16893209
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 6
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	bE = 16842889
	O = c + 32
	d7 = m.G0
	P = d7 - 16
	m.G0 = P
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d8 == bC {
		goto aL
	}
	d9 = Fn4469(m)
	a = m.M
	if d9 != 0 {
		goto F
	}
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = O
	ao = 0
	ea = Fn89(m, l0, bD, ao, ao, ao, -1, bE, O)
	a = m.M
F:
	m.G0 = P + 16
	ar = bC
	goto y
ar:
	if an == 0 {
		d4 = 0
		d5 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, d5, 16863355)
		a = m.M
		r = d4
		goto f
	}
	q = Fn5197(m, d1, 16)
	a = m.M
	if q == 0 {
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(q+4))) = an
	r = q
	goto f
aK:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if ei == 0 {
		dd = r
		goto B
	}
	ar = r
	goto y
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bG != 0 {
		C = bG
		goto aN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+(bF+-1)<<2)))
	C = ec
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if bH != -1 {
		goto aO
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != bI {
		goto aP
	}
	Q = 0
k:
	ee = *(*int32)(unsafe.Add(a, uint32(C+24)))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	ef = *(*int32)(unsafe.Add(a, uint32(C+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(C+20)))
	bJ = ee + 1
	if bJ != 0 {
		goto aQ
	}
	bK = -1
aR:
	eh = Fn89(m, l0, bD, ef, Q, eg, bK, bE, O)
	a = m.M
	goto F
aO:
	Q = bH + 1
	goto k
aP:
	if bI == 0 {
		Q = aq - 0
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ap+2708)))
	Q = aq - ed
	goto k
aQ:
	bK = bJ
	goto aR
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	eE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if eE == 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if eF != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 1
	if b0 == 4000 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D != 0 {
		goto aS
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bR = 0
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bV = 0
	goto aI
E:
	bX = 0
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, uint32(eC+88)))
	if bY == bX {
		bZ = bX
		goto aT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	bZ = eD
aT:
	if bZ == 0 {
		aM = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aJ:
	if av == 0 {
		ez = 0
		eA = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, eA, 16863355)
		a = m.M
		t = ez
		goto j
	}
	s = Fn5197(m, ew, 16)
	a = m.M
	if s == 0 {
		t = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(s+4))) = av
	t = s
	goto j
H:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if eI != 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 != eJ {
		aw = b7
		goto aU
	}
	eK = Fn64(m, l0)
	a = m.M
	if eK < 0 {
		goto aV
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = eL
aU:
	eM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+aw<<2)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO != 716 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aw + 1
I:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if eP != 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b8 != eQ {
		ax = b8
		goto aW
	}
	eR = Fn64(m, l0)
	a = m.M
	if eR < 0 {
		goto aX
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = eS
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(eT+ax<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if eU != 712 {
		ca = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	ca = b9
aY:
	cb = ca
aZ:
	if cb == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 1
	if cc == 4000 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto a0
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eH, 16891482)
	a = m.M
	goto H
aS:
	R = m.G0
	b1 = *(*int32)(unsafe.Add(a, uint32(D+788)))
	b2 = 8192
	if uint32(b1+b2) < uint32(R) {
		b6 = 0
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D+792)))
	if eG != 0 {
		b4 = 1
		b5 = b1
		goto a2
	}
	Fn4007(m, D)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(D+788)))
	b4 = base.B2i32(uint32(R) <= uint32(b3+b2))
	b5 = b3
a2:
	b6 = b4 & base.B2i32(uint32(b5+-16384) <= uint32(R))
a1:
	m.G0 = R
	if b6 == 0 {
		goto H
	}
	goto G
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto I
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = 0
	goto aZ
K:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if eX == 0 {
		goto a3
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = eY
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eW, 16891482)
	a = m.M
	goto K
a0:
	S = m.G0
	cd = *(*int32)(unsafe.Add(a, uint32(E+788)))
	ce = 8192
	if uint32(cd+ce) < uint32(S) {
		ci = 0
		goto a4
	}
	eV = *(*int32)(unsafe.Add(a, uint32(E+792)))
	if eV != 0 {
		cg = 1
		ch = cd
		goto a5
	}
	Fn4007(m, E)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(E+788)))
	cg = base.B2i32(uint32(S) <= uint32(cf+ce))
	ch = cf
a5:
	ci = cg & base.B2i32(uint32(ch+-16384) <= uint32(S))
a4:
	m.G0 = S
	if ci == 0 {
		goto K
	}
	goto J
a3:
	cj = Fn210(m, l0)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if cj == 0 {
		i = ay
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 1
	if ay == 4000 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if F != 0 {
		goto a6
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e1 == 0 {
		goto a7
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = e2 + -1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, e0, 16891482)
	a = m.M
	goto M
a6:
	T = m.G0
	ck = *(*int32)(unsafe.Add(a, uint32(F+788)))
	cl = 8192
	if uint32(ck+cl) < uint32(T) {
		cp = 0
		goto a8
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F+792)))
	if eZ != 0 {
		cn = 1
		co = ck
		goto a9
	}
	Fn4007(m, F)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(F+788)))
	cn = base.B2i32(uint32(T) <= uint32(cm+cl))
	co = cm
a9:
	cp = cn & base.B2i32(uint32(co+-16384) <= uint32(T))
a8:
	m.G0 = T
	if cp == 0 {
		goto M
	}
	goto L
a7:
	e3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = Fn2579(m, 4)
	a = m.M
	if cq == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		e4 = *(*int32)(unsafe.Add(a, _consts[0]))
		e5 = Fn1228(m, e4)
		a = m.M
		e6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		i = e6 + -1
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e7 != 0 {
		goto ba
	}
	az = 0
	f = az
	h = cq
	aA = az
	cr = e3
	G = 1
	aB = az
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + 1
	if cs == 4000 {
		goto N
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto bc
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	fY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY + -1
	goto C
ba:
	fX = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = fX + -1
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	fm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(f) < 1073741825 {
		goto bf
	}
	fn = Fn4493(m)
	a = m.M
	n = 0
l:
	if n == 0 {
		goto aA
	}
	if f < 1 {
		goto O
	}
	if uint32(f) < 4 {
		cL = 0
		goto bg
	}
	cH = 0
	o = cH
	cI = cH
bh:
	V = 4
	W = n + V
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	X = h + o
	fr = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(fq+o))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	ft = *(*int32)(unsafe.Add(a, uint32(X+V)))
	*(*int32)(unsafe.Add(a, uint32(fs+o+V))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	cJ = 8
	fv = *(*int32)(unsafe.Add(a, uint32(X+cJ)))
	*(*int32)(unsafe.Add(a, uint32(fu+o+cJ))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	cK = 12
	fx = *(*int32)(unsafe.Add(a, uint32(X+cK)))
	*(*int32)(unsafe.Add(a, uint32(fw+o+cK))) = fx
	aH = cI + V
	if f&2147483644 != aH {
		o = o + 16
		cI = aH
		goto bh
	}
	if f&3 == 0 {
		goto O
	}
	cL = aH
bg:
	Y = cL << 2
	cM = aB & 3
bi:
	cN = 4
	fy = *(*int32)(unsafe.Add(a, uint32(n+cN)))
	fz = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	*(*int32)(unsafe.Add(a, uint32(fy+Y))) = fz
	cO = cM + -1
	if cO != 0 {
		Y = Y + cN
		cM = cO
		goto bi
	}
O:
	Fn2582(m, h)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA + -1
	cP = 12
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(l0+cP)))
	if cQ != fB {
		aI = cQ
		goto bj
	}
	fC = Fn64(m, l0)
	a = m.M
	if fC < 0 {
		goto bk
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = fD
bj:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(fE+aI<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if fF != cP {
		cS = 0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI + 1
	cS = cR
bl:
	cT = cS
bm:
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	if fG == 0 {
		goto bn
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = fH
	goto b
m:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl + -1
	goto be
bo:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = Fn1228(m, fi)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	i = fk + -1
	goto b
P:
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if fa != 0 {
		goto m
	}
	cz = 12
	cA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+cz)))
	if cA != fb {
		aC = cA
		goto bp
	}
	fc = Fn64(m, l0)
	a = m.M
	if fc < 0 {
		goto bq
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = fd
bp:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(fe+aC<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(cB)))
	if ff != cz {
		cC = 0
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC + 1
	cC = cB
br:
	aD = cC
bs:
	if aD == 0 {
		goto m
	}
	cD = Fn210(m, l0)
	a = m.M
	if cD == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg + -1
	if f != G {
		aE = h
		cF = G
		goto bt
	}
	cE = Fn2581(m, h, G<<3)
	a = m.M
	if cE == 0 {
		goto bo
	}
	aE = cE
	cF = G << 1
bt:
	*(*int32)(unsafe.Add(a, uint32(aE+aA))) = 19666912
	cG = 1
	fh = *(*int32)(unsafe.Add(a, uint32(l)))
	f = f + cG
	h = aE
	aA = aA + 4
	cr = fh
	G = cF
	aB = aB + cG
	goto bb
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, e9, 16891482)
	a = m.M
	goto P
bc:
	U = m.G0
	ct = *(*int32)(unsafe.Add(a, uint32(H+788)))
	cu = 8192
	if uint32(ct+cu) < uint32(U) {
		cy = 0
		goto bu
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H+792)))
	if e8 != 0 {
		cw = 1
		cx = ct
		goto bv
	}
	Fn4007(m, H)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(H+788)))
	cw = base.B2i32(uint32(U) <= uint32(cv+cu))
	cx = cv
bv:
	cy = cw & base.B2i32(uint32(cx+-16384) <= uint32(U))
bu:
	m.G0 = U
	if cy == 0 {
		goto P
	}
	goto N
bq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto bs
bf:
	if f != 0 {
		goto bw
	}
	aF = 0
bx:
	if !(uint32(aF) < 4294967284) {
		fo = Fn4493(m)
		a = m.M
		n = 0
		goto l
	}
	aG = aF + 12
	u = Fn5197(m, fm, aG)
	a = m.M
	if u != 0 {
		goto by
	}
	fp = Fn4493(m)
	a = m.M
	n = 0
	goto l
bw:
	aF = f<<2 + -4
	goto bx
by:
	if aG == 0 {
		goto bz
	}
	base.MemoryFill(m, u, int32(0), aG)
bz:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = u + 8
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	n = u
	goto l
bk:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cT = 0
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + -1
	cU = 0
	fJ = Fn68(m, cU, 5, l0, 713)
	a = m.M
	if fJ == cU {
		goto c
	}
	I = 0
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	cW = 16820717
	fK = m.G0
	Z = fK - 16
	m.G0 = Z
	fL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fL == I {
		goto bA
	}
	fM = Fn4469(m)
	a = m.M
	if fM != 0 {
		goto Q
	}
bA:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cX != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = I
	aJ = 0
	fN = Fn89(m, l0, cV, aJ, aJ, aJ, -1, cW, I)
	a = m.M
Q:
	m.G0 = Z + 16
	c3 = 0
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = *(*int32)(unsafe.Add(a, uint32(fV+88)))
	if c4 == c3 {
		c5 = c3
		goto bC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	c5 = fW
bC:
	if c5 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
bB:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if cY != 0 {
		J = cY
		goto bD
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+(cX+-1)<<2)))
	J = fP
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if cZ != -1 {
		goto bE
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != c0 {
		goto bF
	}
	aa = 0
n:
	fR = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = I
	fS = *(*int32)(unsafe.Add(a, uint32(J+12)))
	fT = *(*int32)(unsafe.Add(a, uint32(J+20)))
	c1 = fR + 1
	if c1 != 0 {
		goto bG
	}
	c2 = -1
bH:
	fU = Fn89(m, l0, cV, fS, aa, fT, c2, cW, I)
	a = m.M
	goto Q
bE:
	aa = cZ + 1
	goto n
bF:
	if c0 == 0 {
		aa = aL - 0
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aK+2708)))
	aa = aL - fQ
	goto n
bG:
	c2 = c1
	goto bH
h:
	*(*int32)(unsafe.Add(a, uint32(da))) = ga
	goto g
az:
	gf = *(*int32)(unsafe.Add(a, uint32(v+32)))
	gg = *(*int32)(unsafe.Add(a, uint32(v+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(v+24)))
	gi = *(*int32)(unsafe.Add(a, uint32(v+20)))
	gj = *(*int32)(unsafe.Add(a, _consts[3]))
	gk = Fn142(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	Fn198(m, l0, gj, gi, gh, gg, gf, 16834110, ab)
	a = m.M
	goto D
ad:
	gu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto bI
	}
	gv = Fn4493(m)
	a = m.M
	j = 0
o:
	if j == 0 {
		goto bJ
	}
	if e < 1 {
		goto R
	}
	if uint32(e) < 4 {
		dn = 0
		goto bK
	}
	dj = 0
	p = dj
	dk = dj
bL:
	ac = 4
	ad = j + ac
	gy = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = g + p
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(gy+p))) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	gB = *(*int32)(unsafe.Add(a, uint32(ae+ac)))
	*(*int32)(unsafe.Add(a, uint32(gA+p+ac))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	dl = 8
	gD = *(*int32)(unsafe.Add(a, uint32(ae+dl)))
	*(*int32)(unsafe.Add(a, uint32(gC+p+dl))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ad)))
	dm = 12
	gF = *(*int32)(unsafe.Add(a, uint32(ae+dm)))
	*(*int32)(unsafe.Add(a, uint32(gE+p+dm))) = gF
	aQ = dk + ac
	if e&2147483644 != aQ {
		p = p + 16
		dk = aQ
		goto bL
	}
	if e&3 == 0 {
		goto R
	}
	dn = aQ
bK:
	af = dn << 2
	do = ah & 3
bM:
	dp = 4
	gG = *(*int32)(unsafe.Add(a, uint32(j+dp)))
	gH = *(*int32)(unsafe.Add(a, uint32(g+af)))
	*(*int32)(unsafe.Add(a, uint32(gG+af))) = gH
	dq = do + -1
	if dq != 0 {
		af = af + dp
		do = dq
		goto bM
	}
R:
	Fn2582(m, g)
	a = m.M
	aR = l0 + 88
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	dr = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gJ == 0 {
		aV = l0
		aW = c
		aX = j
		aY = dr
		goto s
	}
	ds = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*int32)(unsafe.Add(a, uint32(gK+88)))
	if dt == ds {
		du = ds
		goto bN
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	du = gL
bN:
	dv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if du == 0 {
		aV = l0
		aW = c
		aX = j
		aY = dv
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = l0
	aT = c
	aU = dv
	goto r
bJ:
	Fn2582(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gM = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = Fn1228(m, gM)
	a = m.M
	k = l0
	x = c
	goto d
bI:
	if e != 0 {
		goto bO
	}
	aO = 0
bP:
	if !(uint32(aO) < 4294967284) {
		gw = Fn4493(m)
		a = m.M
		j = 0
		goto o
	}
	aP = aO + 12
	w = Fn5197(m, gu, aP)
	a = m.M
	if w != 0 {
		goto bQ
	}
	gx = Fn4493(m)
	a = m.M
	j = 0
	goto o
bO:
	aO = e<<2 + -4
	goto bP
bQ:
	if aP == 0 {
		goto bR
	}
	base.MemoryFill(m, w, int32(0), aP)
bR:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	j = w
	goto o
}
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var et, o, eu, ev, bI, bJ, S, p, bK, ew, ex, bL, T, bM, bN, bO int32
	var ey, bP, ez, bQ, bR, U, bS, bT, e, q, bU, eA, eB, bV, V, bW int32
	var bX, bY, eC, bZ, eD, b0, b1, W, b2, b3, f, b4, b5, b6, u, v int32
	var b7, eE, b8, eF, X, b9, Y, ca, cb, cc, aE, aF, cd, eG, eH, ce int32
	var cf, cg, Z, ch, aG, aH, ci, aa, ab, cj, eI, ck, cl, cm, cn, co int32
	var cp, cq, k, i, d, aI, c, aJ, ac, aK, w, aL, cr, aM, ad, aN int32
	var x, cs, b, C, eJ, eK, eL, eM, ae, af, eN, eO, ct, D, eP, cu int32
	var aO, y, cv, cw, cx, cy, cz, cA, cB, cC, cD, eQ, cE, cF, cG, cH int32
	var aP, cI, cJ, aQ, cK, eR, cL, eS, aR, aS, cM, aT, eT, cN, cO, aU int32
	var cP, cQ, cR, eU, eV, eW, eX, eY, ag, ah, eZ, e0, cS, E, e1, cT int32
	var aV, ai, aW, j, e2, e3, e4, e5, e6, aj, ak, e7, e8, cU, F, e9 int32
	var cV, aX, al, z, A, cW, cX, cY, cZ, c0, c1, G, c2, c3, c4, c5 int32
	var n, aY, c6, c7, aZ, c8, a0, a1, a2, a3, c9, am, da, db, dc, dd int32
	var a4, de, df, dg, a5, a6, a7, dh, a8, di, dj, dk, dl, dm, dn, do int32
	var an, ao, a9, dp, dq, ba, ap, fa, dr, bb, aq, bc, ar, bd, ds, dt int32
	var be, as, fb, du, bf, fc, at, bg, H, I, J, K, dv, dw, dx, dy int32
	var g, h, fd, L, fe, ff, dz, dA, s, dB, fg, dC, bh, fh, dD, dE int32
	var dF, fi, N, fj, fk, dG, dH, t, dI, fl, dJ, bi, fm, dK, dL, dM int32
	var dN, dO, dP, dQ, fn, au, av, fo, fp, O, fq, dR, aw, bj, dS, dT int32
	var bk, ax, bl, P, l int32
	var bm, dU, fr, bn, dV, fs, bo, ft, dW, dX, ay, bp, B, bq, br, bs int64
	var Q, bt, bu, bv, az, bw, bx, aA, by, dY, bz, bA, bB, bC, aB, bD int64
	var dZ, d0, bE, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, fu, ej, aC, ek, fv, el, R, em, en, aD, bF int64
	var eo, bG, ep, r, eq, er, bH, es int64
	_, _, _, _, _, _, _ = eL, eP, eX, e1, e5, e9, fq
	et = m.G0
	o = et - 16
	m.G0 = o
	eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 23 < uint32(eu) {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 23 < uint32(ev) {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bI + 1
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bJ {
		g = l0
		h = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bJ + 1
	g = l0
	h = l1
d:
	fd = m.G0
	L = fd - 16
	m.G0 = L
	if g != 0 {
		goto S
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	aC = -1
o:
	m.G0 = L + 16
	ek = aC >> 63
	fi = m.G0
	N = fi - 16
	m.G0 = N
	if h != 0 {
		goto T
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	R = -1
p:
	m.G0 = N + 16
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dN {
		goto q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto r
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	if dQ != 0 {
		goto r
	}
	Fn2323(m, h)
	a = m.M
r:
	em = aC ^ ek - ek
	if base.B2i32(R == 0) == 0 {
		goto U
	}
	r = em
V:
	if 1029 < uint64(r+5) {
		goto W
	}
	P = base.I32_wrap_i64(r)<<4 + 19674560
e:
	l = P
a:
	m.G0 = o + 16
	return l
n:
	S = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = p & 3
	if bK != 2 {
		goto X
	}
	if 15 < uint32(p) {
		goto Y
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ex = Fn1835(m, 0-base.I64_extend_i32_s(0-ew))
	a = m.M
	e = ex
b:
	if e == 0 {
		l = S
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bU = q & 3
	if bU != 2 {
		goto Z
	}
	if 15 < uint32(q) {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	eB = Fn1835(m, 0-base.I64_extend_i32_s(0-eA))
	a = m.M
	f = eB
c:
	if f != 0 {
		goto ab
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		l = S
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		l = S
		goto a
	}
	Fn2323(m, e)
	a = m.M
	l = S
	goto a
X:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ey != 19610276 {
		goto ac
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP <= 1073741823 {
		goto ad
	}
	e = l0
	goto b
Y:
	bL = int32(uint32(p) >> 3)
	T = Fn1781(m, bL)
	a = m.M
	if T == 0 {
		e = 0
		goto b
	}
	bM = T + 8
	*(*int32)(unsafe.Add(a, uint32(bM))) = p & -6
	bN = bL << 2
	if bN == 0 {
		goto ae
	}
	bO = 12
	base.MemoryCopy(m, T+bO, l0+bO, bN)
ae:
	*(*int32)(unsafe.Add(a, uint32(bM))) = p & -8
	e = T
	goto b
ac:
	if 15 < uint32(p) {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bQ = ez * (1 - bK)
	if uint32(bQ+-1025) < 4294966266 {
		goto s
	}
	e = bQ<<4 + 19674560
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP + 1
	e = l0
	goto b
s:
	bR = int32(uint32(p) >> 3)
	U = Fn1781(m, bR)
	a = m.M
	if U == 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U+8))) = p & -5
	bS = bR << 2
	if bS == 0 {
		goto af
	}
	bT = 12
	base.MemoryCopy(m, U+bT, l0+bT, bS)
af:
	e = U
	goto b
ab:
	b6 = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+b6)))
	v = *(*int32)(unsafe.Add(a, uint32(e+b6)))
	if 15 < uint32(u|v) {
		goto ag
	}
	b7 = 12
	eE = *(*int32)(unsafe.Add(a, uint32(f+b7)))
	b8 = 3
	eF = *(*int32)(unsafe.Add(a, uint32(e+b7)))
	aG = eE*(u&b8+-1) + eF*(1-v&b8)
t:
	if aG <= -1 {
		goto ah
	}
	aH = e
	ci = u
	aa = f
	ab = v
ai:
	if 24 <= uint32(ab) {
		goto aj
	}
	g = aH
	h = aa
	goto d
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if eC != 19610276 {
		goto ak
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bZ <= 1073741823 {
		goto al
	}
	f = l1
	goto c
aa:
	bV = int32(uint32(q) >> 3)
	V = Fn1781(m, bV)
	a = m.M
	if V == 0 {
		f = 0
		goto c
	}
	bW = V + 8
	*(*int32)(unsafe.Add(a, uint32(bW))) = q & -6
	bX = bV << 2
	if bX == 0 {
		goto am
	}
	bY = 12
	base.MemoryCopy(m, V+bY, l1+bY, bX)
am:
	*(*int32)(unsafe.Add(a, uint32(bW))) = q & -8
	f = V
	goto c
ak:
	if 15 < uint32(q) {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b0 = eD * (1 - bU)
	if uint32(b0+-1025) < 4294966266 {
		goto u
	}
	f = b0<<4 + 19674560
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bZ + 1
	f = l1
	goto c
u:
	b1 = int32(uint32(q) >> 3)
	W = Fn1781(m, b1)
	a = m.M
	if W == 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W+8))) = q & -5
	b2 = b1 << 2
	if b2 == 0 {
		goto an
	}
	b3 = 12
	base.MemoryCopy(m, W+b3, l1+b3, b2)
an:
	f = W
	goto c
ag:
	X = 3
	b9 = v & X
	Y = int32(uint32(v) >> (uint(X) % 32))
	ca = (u&X+-1)*int32(uint32(u)>>(uint(X)%32)) + (1-b9)*Y
	if ca != 0 {
		aG = ca
		goto t
	}
	cb = 0
	if Y == cb {
		Z = cb
		goto v
	}
	cc = Y<<2 + 8
	aE = f + cc
	aF = e + cc
	cd = Y + 1
ao:
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	eH = *(*int32)(unsafe.Add(a, uint32(aE)))
	ce = eG - eH
	if ce != 0 {
		Z = ce
		goto v
	}
	cf = -4
	cg = cd + -1
	if 2 <= cg {
		aE = aE + cf
		aF = aF + cf
		cd = cg
		goto ao
	}
	Z = 0
v:
	if b9 == 2 {
		goto ap
	}
	ch = Z
aq:
	aG = ch
	goto t
ap:
	ch = 0 - Z
	goto aq
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aH = f
	ci = v
	aa = e
	ab = u
	goto ai
aj:
	cj = 3
	eI = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	ck = 0
	cl = aH
	cm = int32(uint32(ci) >> (uint(cj) % 32))
	cn = aa
	co = ab
	cp = eI
	cq = int32(uint32(ab) >> (uint(cj) % 32))
	k = ck
	i = ck
ar:
	aI = cl
	aJ = cn
	aK = cm
	aL = co
	aM = cp
	aN = cq
	d = aI
	c = aJ
	ac = aK
	w = aL
	cr = aM
	ad = aN
as:
	x = d + 12
	cs = 3
	b = int32(uint32(w) >> (uint(cs) % 32))
	C = int32(uint32(cr) >> (uint(cs) % 32))
	if C != 0 {
		goto at
	}
	if ad <= b {
		goto au
	}
	if b < 536870909 {
		goto av
	}
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eK, 16845704)
	a = m.M
	y = eJ
w:
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y+8))) = w & -5
	cv = b << 2
	if cv == 0 {
		goto x
	}
	base.MemoryCopy(m, y+12, x, cv)
x:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto y
	}
	Fn2323(m, c)
	a = m.M
y:
	if k == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	l = eQ
	goto a
aw:
	if K == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dw
	if dw != 0 {
		goto i
	}
	Fn2323(m, K)
	a = m.M
i:
	if J == 0 {
		g = H
		h = I
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		g = H
		h = I
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		g = H
		h = I
		goto d
	}
	Fn2323(m, J)
	a = m.M
	g = H
	h = I
	goto d
z:
	goto aw
A:
	aY = 12
	c6 = n + aY
	c7 = j + aY
	aZ = c + aY
	c8 = aZ + C<<2
	if uint32(aZ) < uint32(c8) {
		goto ax
	}
	a4 = x
	de = c6
	df = c7
	eb = 0
	ec = 0
ay:
	dg = x + aQ
	if uint32(dg) <= uint32(a4) {
		goto az
	}
	a5 = a4
	a6 = de
	a7 = df
	ed = eb
	ee = ec
aA:
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	eg = bD*ef + ee
	dh = 1073741823
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.I32_wrap_i64(eg) & dh
	eh = ed - bE*ef
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_wrap_i64(eh) & dh
	a8 = 4
	ei = 30
	di = a5 + a8
	if uint32(di) < uint32(dg) {
		a5 = di
		a6 = a6 + a8
		a7 = a7 + a8
		ed = eh >> (uint(ei) % 64)
		ee = eg >> (uint(ei) % 64)
		goto aA
	}
az:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dj + 1
aB:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dk + 1
aC:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto B
	}
	Fn2323(m, d)
	a = m.M
B:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto C
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto C
	}
	Fn2323(m, c)
	a = m.M
C:
	an = j + 8
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	a9 = int32(uint32(ao) >> 3)
	if a9 == 0 {
		aq = ao
		goto D
	}
	dp = 3
	dq = a9 << 2
	ba = a9<<(uint(dp)%32) | ao&dp
	ap = 0
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(an+dq+ap)))
	if fa != 0 {
		goto aE
	}
	dr = ap + -4
	if dq+dr != 0 {
		ba = ba + -8
		ap = dr
		goto aD
	}
	bb = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(an))) = bb
	aq = bb
D:
	bc = n + 8
	ar = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = int32(uint32(ar) >> 3)
	if bd == 0 {
		at = aq
		bg = ar
		goto E
	}
	ds = 3
	dt = bd << 2
	be = bd<<(uint(ds)%32) | ar&ds
	as = 0
aG:
	fb = *(*int32)(unsafe.Add(a, uint32(bc+dt+as)))
	if fb != 0 {
		goto aH
	}
	du = as + -4
	if dt+du != 0 {
		be = be + -8
		as = du
		goto aG
	}
	bf = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	at = fc
	bg = bf
E:
	if 23 < uint32(at) {
		cl = j
		cm = c5
		cn = n
		co = at
		cp = bg
		cq = aW
		k = j
		i = n
		goto ar
	}
	H = j
	I = n
	J = n
	K = j
	goto z
F:
	c5 = ac
	n = c4
	goto A
j:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		goto G
	}
	Fn2323(m, d)
	a = m.M
G:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto H
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto H
	}
	Fn2323(m, c)
	a = m.M
H:
	if z == 0 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c1
	if c1 != 0 {
		goto k
	}
	Fn2323(m, z)
	a = m.M
k:
	G = 0
	if A == G {
		l = G
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c2 {
		l = G
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c3
	if c3 != 0 {
		l = G
		goto a
	}
	Fn2323(m, A)
	a = m.M
	l = G
	goto a
aJ:
	if aT&1 != 0 {
		goto aK
	}
	bD = bC
	dZ = bA
	d0 = bB
	bE = bz
aL:
	if k == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = w & -8
	aW = ad
	j = k
I:
	if i == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = w & -8
	c4 = i
	goto F
aO:
	H = c
	I = aU
	J = i
	K = k
	goto z
at:
	cE = b + -1
	cF = 2
	cG = cE << (uint(cF) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(x+cG)))
	aP = base.I32_clz(cH)
	cI = 32 - aP
	cJ = -2
	aQ = b << (uint(cF) % 32)
	cK = b + cJ
	if uint32(C) < uint32(cK) {
		bm = 0
		goto aP
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	bm = base.I64_extend_i32_u(int32(uint32(eR) >> (uint(cI) % 32)))
aP:
	cL = cK << 2
	dU = base.I64_extend_i32_u(aP + cJ)
	if uint32(C) < uint32(cE) {
		bn = bm
		goto aQ
	}
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(c+cL+12))))
	bn = fr<<(uint(dU)%64) | bm
aQ:
	dV = base.I64_extend_i32_u(aP + 28)
	if uint32(C) < uint32(b) {
		bo = bn
		goto aR
	}
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(c+cG+12))))
	bo = fs<<(uint(dV)%64) | bn
aR:
	if bo == 0 {
		goto aS
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(x+cL))))
	eS = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	dW = 0
	dX = 1
	aS = 0
	bp = bo
	bq = dW
	bs = ft<<(uint(dU)%64) | base.I64_extend_i32_u(cH)<<(uint(dV)%64) | base.I64_extend_i32_u(int32(uint32(eS)>>(uint(cI)%32)))
	bt = dX
	bv = dW
	bw = dX
	aR = aS
	ay = bp
	B = bq
	br = bs
	Q = bt
	bu = bv
	az = bw
aT:
	bx = base.I64_div_s(az+br+-1, ay-B)
	aA = bx*Q + bu
	by = br - bx*ay
	if aA <= by {
		goto aU
	}
	aT = aR
	bz = B
	bA = Q
	bB = bu
	bC = az
aV:
	if aT != 0 {
		goto aJ
	}
aS:
	eT = Fn1851(m, d, c, o+12)
	a = m.M
	if eT < 0 {
		z = k
		A = i
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto J
	}
	Fn2323(m, d)
	a = m.M
J:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cP = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aU+cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(c+cP)))
	if 23 < uint32(cR) {
		aI = c
		aJ = aU
		aK = int32(uint32(cQ) >> 3)
		aL = cR
		aM = cQ
		aN = ac
		d = aI
		c = aJ
		ac = aK
		w = aL
		cr = aM
		ad = aN
		goto as
	}
	goto aO
au:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	goto f
av:
	eL = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto K
	}
	eM = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	if af == eM {
		goto K
	}
	eN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6]))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7]))) = eO + -1
	Fn2386(m, af)
	a = m.M
	aO = af
aW:
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = b<<3 | base.B2i32(b == 0)
	y = aO
	goto w
K:
	if 1 < uint32(b) {
		goto aX
	}
	ct = 1
aY:
	D = Fn2589(m, ct<<2+12)
	a = m.M
	if D == 0 {
		eP = Fn4493(m)
		a = m.M
		y = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19610276
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cu + 1
aZ:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 1
	aO = D
	goto aW
aX:
	ct = b
	goto aY
a0:
	aT = cM
	bz = aA
	bA = dY
	bB = B
	bC = Q
	goto aV
aU:
	cM = aR + 1
	dY = bx*B + az
	if by != aA {
		aS = cM
		bp = by
		bq = aA
		bs = ay
		bt = dY
		bv = B
		bw = Q
		aR = aS
		ay = bp
		B = bq
		br = bs
		Q = bt
		bu = bv
		az = bw
		goto aT
	}
	goto a0
aK:
	aB = 0
	bD = aB - bB
	dZ = aB - bz
	d0 = aB - bC
	bE = aB - bA
	goto aL
aM:
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	if eU == 1 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		aW = ad
		j = d
		goto I
	}
	if b < 536870909 {
		goto a1
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eW, 16845704)
	a = m.M
	ai = eV
L:
	if ai != 0 {
		aW = b
		j = ai
		goto I
	}
	z = 0
	A = i
	goto j
a1:
	eX = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto M
	}
	eY = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	if ah == eY {
		goto M
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6]))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7]))) = e0 + -1
	Fn2386(m, ah)
	a = m.M
	aV = ah
a2:
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = b<<3 | base.B2i32(b == 0)
	ai = aV
	goto L
M:
	if 1 < uint32(b) {
		goto a3
	}
	cS = 1
a4:
	E = Fn2589(m, cS<<2+12)
	a = m.M
	if E == 0 {
		e1 = Fn4493(m)
		a = m.M
		ai = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19610276
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cT + 1
a5:
	Fn2386(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	aV = E
	goto a2
a3:
	cS = b
	goto a4
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e2 != 1 {
		goto a6
	}
	if !(ac < b) {
		*(*int32)(unsafe.Add(a, uint32(c))) = 2
		*(*int32)(unsafe.Add(a, uint32(c+8))) = w & -8
		c4 = c
		goto F
	}
a6:
	if b < 536870909 {
		goto a7
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, e4, 16845704)
	a = m.M
	al = e3
N:
	if al != 0 {
		c5 = b
		n = al
		goto A
	}
	z = j
	A = 0
	goto j
a7:
	e5 = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto O
	}
	e6 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	if ak == e6 {
		goto O
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6]))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7]))) = e8 + -1
	Fn2386(m, ak)
	a = m.M
	aX = ak
a8:
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = b<<3 | base.B2i32(b == 0)
	al = aX
	goto N
O:
	if 1 < uint32(b) {
		goto a9
	}
	cU = 1
ba:
	F = Fn2589(m, cU<<2+12)
	a = m.M
	if F == 0 {
		e9 = Fn4493(m)
		a = m.M
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19610276
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cV + 1
bb:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 1
	aX = F
	goto a8
a9:
	cU = b
	goto ba
ax:
	d1 = 0
	a0 = x
	a1 = c6
	a2 = c7
	d2 = d1
	a3 = aZ
	d3 = d1
bc:
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(a0))))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	d6 = bD*d4 - d0*d5 + d3
	c9 = 1073741823
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.I32_wrap_i64(d6) & c9
	d7 = dZ*d5 - bE*d4 + d2
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.I32_wrap_i64(d7) & c9
	d8 = 30
	d9 = d7 >> (uint(d8) % 64)
	ea = d6 >> (uint(d8) % 64)
	am = 4
	da = a1 + am
	db = a2 + am
	dc = a0 + am
	dd = a3 + am
	if uint32(dd) < uint32(c8) {
		a0 = dc
		a1 = da
		a2 = db
		d2 = d9
		a3 = dd
		d3 = ea
		goto bc
	}
	a4 = dc
	de = da
	df = db
	eb = d9
	ec = ea
	goto ay
aE:
	if ap == 0 {
		aq = ao
		goto D
	}
	bb = ba
	goto aF
aH:
	if as == 0 {
		at = aq
		bg = ar
		goto E
	}
	bf = be
	goto aI
S:
	fe = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+84)))
	dz = ff & 16777216
	if dz != 0 {
		s = g
		goto P
	}
	dA = Fn509(m, g)
	a = m.M
	if dA != 0 {
		s = dA
		goto P
	}
	aC = -1
	goto o
P:
	dB = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if 15 < uint32(dB) {
		goto bd
	}
	fg = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_s(fg * (1 - dB&3))
	dD = 0
be:
	if dz != 0 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		goto l
	}
	Fn2323(m, s)
	a = m.M
l:
	fu = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if dD != 0 {
		goto bf
	}
	ej = fu
bg:
	aC = ej
	goto o
bd:
	dC = 8
	bh = 1
	fh = Fn1805(m, s, L+dC, dC, bh, bh, bh)
	a = m.M
	dD = int32(uint32(fh) >> 31)
	goto be
bf:
	ej = -1
	goto bg
T:
	fj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+84)))
	dG = fk & 16777216
	if dG != 0 {
		t = h
		goto Q
	}
	dH = Fn509(m, h)
	a = m.M
	if dH != 0 {
		t = dH
		goto Q
	}
	R = -1
	goto p
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if 15 < uint32(dI) {
		goto bh
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_s(fl * (1 - dI&3))
	dK = 0
bi:
	if dG != 0 {
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dM
	if dM != 0 {
		goto m
	}
	Fn2323(m, t)
	a = m.M
m:
	fv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if dK != 0 {
		goto bj
	}
	el = fv
bk:
	R = el
	goto p
bh:
	dJ = 8
	bi = 1
	fm = Fn1805(m, t, N+dJ, dJ, bi, bi, bi)
	a = m.M
	dK = int32(uint32(fm) >> 31)
	goto bi
bj:
	el = -1
	goto bk
U:
	en = R >> 63
	bF = R ^ en - en
	bG = em
	aD = bF
	eo = bG
bl:
	ep = base.I64_rem_s(eo, aD)
	if ep != 0 {
		bF = ep
		bG = aD
		aD = bF
		eo = bG
		goto bl
	}
	r = aD
	goto V
W:
	if 2147483646 < uint64(r+1073741823) {
		goto bm
	}
	fn = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if av == fn {
		goto bn
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7]))) = fp + -1
	Fn2386(m, av)
	a = m.M
	aw = av
bo:
	bj = base.I32_wrap_i64(r)
	dS = bj >> 31
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = bj ^ dS - dS
	dT = 8
	*(*int32)(unsafe.Add(a, uint32(aw+dT))) = int32(uint32(bj)>>30)&2 | dT
	P = aw
	goto e
bm:
	eq = r >> 63
	er = r ^ eq - eq
	if uint64(er) < 1152921504606846976 {
		goto bp
	}
	bk = 3
bq:
	ax = Fn1781(m, bk)
	a = m.M
	if ax != 0 {
		goto br
	}
	P = 0
	goto e
bn:
	O = Fn2589(m, 16)
	a = m.M
	if O == 0 {
		fq = Fn4493(m)
		a = m.M
		P = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 19610276
	dR = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dR + 1
bs:
	Fn2386(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 1
	aw = O
	goto bo
br:
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = bk<<3 | base.I32_wrap_i64(int64(uint64(r)>>62))&2
	bl = ax + 12
	bH = er
bt:
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.I32_wrap_i64(bH) & 1073741823
	es = int64(uint64(bH) >> 30)
	if es != 0 {
		bl = bl + 4
		bH = es
		goto bt
	}
	P = ax
	goto e
bp:
	bk = 2
	goto bq
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, dh, y, di, dj, f, Z, dk, dl, dm, aa, q, ab, dn, ac, a5 int32
	var a6, ad, r, ae, a7, af, a8, a9, ba, ag, bb, l, bc, bd, be, z int32
	var do, ah, ai, bf, dp, dq, aj, bg, s, ak, bh, al, bi, am, bj, an int32
	var ao, A, B, bk, bl, C, bm, bn, dr, ap, bo, bp, bq, br, aq, ar int32
	var bs, bt, h, bu, ds, dt, du, bv, dv, bw, bx, by, D, E, bz, bA int32
	var bB, bC, F, bD, bE, as, dw, c, G, dx, dy, t, bF, bG, H, bH int32
	var at, bI, bJ, bK, au, av, g, bL, bM, bN, I, bO, aw, bP, bQ, bR int32
	var ax, ay, az, bS, e, J, i, u, bT, aA, dz, bU, aB, aC, bV, aD int32
	var bW, bX, bY, bZ, b0, b1, b2, dA, b3, b4, b5, b6, aE, aF, aG, b7 int32
	var n, b8, b9, ca, dB, cb, dC, cc, dD, cd, dE, ce, cf, cg, ch, ci int32
	var aH, v, K, dF, aI, cj, L, aJ, ck, cl, dG, dH, dI, aK, aL, dJ int32
	var aM, cm, cn, aN, w, aO, co, cp, aP, cq, cr, aQ, cs, o, ct, cu int32
	var cv, N, dK, aR, aS, cw, dL, aT, aU, cx, b, x, j, p, aV, cy int32
	var aW, cz, aX, aY, cA, cB, O, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, aZ, a0, a1, cO, k, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, P, Q, R, c6, c7, c8, dM int32
	var c9, da, db, a2, dc, dN, dO, dP, d int32
	var dQ, S, dd, dR, a3, dS, T, U, de, V, dT, dU, df, a4, dV, W int64
	var X, dg, dW int64
	_, _, _, _, _ = dG, dH, dN, dO, dP
	Y = 0
	dh = m.G0
	y = dh - 16
	m.G0 = y
	di = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dj = Fn2482(m, l0+104, di, Y, l1, y+12)
	a = m.M
	if dj == Y {
		d = Y
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Z = int32(uint32(f) >> 5)
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = Z
	dk = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*uint8)(unsafe.Add(a, uint32(l3+12))) = uint8(dm)
	aa = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aa == 0 {
		goto b
	}
	q = f & 31
	if 32 < uint32(q+l1) {
		goto r
	}
	if uint32(l1) <= 31 {
		goto s
	}
	ai = 0
c:
	bf = aa + Z<<2
	dp = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dp & ai
b:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if dq != 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aj == 0 {
		goto d
	}
	bg = int32(uint32(f) >> 5)
	s = f & 31
	if 32 < uint32(s+l1) {
		goto t
	}
	if uint32(l1) <= 31 {
		goto u
	}
	F = -1
e:
	bD = aj + bg<<2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE | F
	as = base.B2i32(bE&F == 0)
f:
	dw = as & 1
	*(*uint8)(unsafe.Add(a, uint32(l3+14))) = uint8(dw)
d:
	c = dk + f<<22
	G = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if G != 0 {
		goto v
	}
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(l3+13))) = uint8(dx)
	d = c
a:
	m.G0 = y + 16
	return d
w:
	ah = -1
	ai = int32(int64(int32(int64(ah<<(uint(l1)%32))^int64(ah))<<(uint(q)%32)) ^ int64(ah))
	goto c
r:
	ab = aa + Z<<2
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = -1
	a5 = 32 - q
	if q != 0 {
		goto x
	}
	a6 = 0
y:
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn & a6
	ad = ab + 4
	r = l1 - a5
	ae = int32(uint32(r) >> 5)
	if ae == 0 {
		z = ad
		goto g
	}
	a7 = ae & 7
	if a7 == 0 {
		ag = ad
		bb = ae
		goto z
	}
	af = ad
	a8 = a7
A:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	a9 = af + 4
	ba = a8 + -1
	if ba != 0 {
		af = a9
		a8 = ba
		goto A
	}
	ag = a9
	bb = int32(uint32(r)>>5) & 134217720
z:
	if uint32(r) < 256 {
		z = ag
		goto g
	}
	l = ag
	bc = bb
B:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = S
	*(*int64)(unsafe.Add(a, uint32(l+8))) = S
	*(*int64)(unsafe.Add(a, uint32(l+16))) = S
	*(*int64)(unsafe.Add(a, uint32(l+24))) = S
	bd = l + 32
	be = bc + -8
	if be != 0 {
		l = bd
		bc = be
		goto B
	}
	z = bd
g:
	if r&31 == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = do & (int32(-1) << (uint(r) % 32))
	goto b
s:
	if l1 != 0 {
		goto w
	}
	ai = -1
	goto c
x:
	a6 = int32(int64(int32(int64(ac<<(uint(a5)%32))^int64(ac))<<(uint(q)%32)) ^ int64(ac))
	goto y
C:
	bC = -1
	F = int32(int64(bC<<(uint(l1)%32))^int64(bC)) << (uint(s) % 32)
	goto e
t:
	ak = aj + bg<<2
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = -1
	bi = 32 - s
	if s != 0 {
		goto D
	}
	am = al
E:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh | am
	bj = 0
	an = base.B2i32(bh&am == bj)
	ao = ak + 4
	A = l1 - bi
	B = int32(uint32(A) >> 5)
	if B == bj {
		D = an
		E = ao
		goto h
	}
	bk = B & 3
	if bk == 0 {
		aq = an
		ar = ao
		bs = B
		goto F
	}
	bl = an
	C = ao
	bm = B
	bn = bk
G:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	bo = C + 4
	bp = bm + ap
	bq = base.B2i32(dr == 0) & bl
	br = bn + ap
	if br != 0 {
		bl = bq
		C = bo
		bm = bp
		bn = br
		goto G
	}
	aq = bq
	ar = bo
	bs = bp
F:
	if uint32(A) < 128 {
		D = aq
		E = ar
		goto h
	}
	bt = aq
	h = ar
	bu = bs
H:
	ds = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	dd = -1
	*(*int64)(unsafe.Add(a, uint32(h))) = dd
	du = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bv = h + 8
	dv = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = dd
	bw = base.B2i32(dt|(ds|(du|dv)) == 0) & bt
	bx = h + 16
	by = bu + -4
	if by != 0 {
		bt = bw
		h = bx
		bu = by
		goto H
	}
	D = bw
	E = bx
h:
	if A&31 == 0 {
		as = D
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = -1
	bB = int32(int64(bA<<(uint(A)%32)) ^ int64(bA))
	*(*int32)(unsafe.Add(a, uint32(E))) = bz | bB
	as = base.B2i32(bz&bB == 0) & D
	goto f
u:
	if l1 != 0 {
		goto C
	}
	F = 0
	goto e
D:
	am = int32(int64(al<<(uint(bi)%32))^int64(al)) << (uint(s) % 32)
	goto E
v:
	if l2 == 0 {
		goto I
	}
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(l3+13))) = uint8(dy)
	t = f & 31
	if 32 < uint32(t+l1) {
		goto J
	}
	if uint32(l1) <= 31 {
		goto K
	}
	aT = 0
	aU = -1
i:
	cx = 0
	b = aT
	x = aU
	j = cx
	p = cx
j:
	aV = G + int32(uint32(f)>>5)<<2
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy | x
	aW = aV + 4
	cz = cy & x
	aX = base.B2i32(cz != x)
	aY = base.I32_popcnt(cz)
	if j == 0 {
		P = aW
		Q = aY
		R = aX
		goto k
	}
	cA = j & 3
	if cA != 0 {
		goto L
	}
	cN = j
	aZ = aW
	a0 = aY
	a1 = aX
M:
	if uint32(j) < 4 {
		P = aZ
		Q = a0
		R = a1
		goto k
	}
	cO = cN
	k = aZ
	cP = a0
	cQ = a1
N:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cR | b
	cS = k + 12
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT | b
	cU = k + 4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV | b
	cW = k + 8
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX | b
	cY = cT & b
	cZ = cX & b
	c0 = cV & b
	c1 = cR & b
	c2 = base.I32_popcnt(cY) + (base.I32_popcnt(cZ) + (base.I32_popcnt(c0) + (base.I32_popcnt(c1) + cP)))
	c3 = base.B2i32(cY != b) | base.B2i32(cZ != b) | base.B2i32(c0 != b) | base.B2i32(c1 != b) | cQ
	c4 = k + 16
	c5 = cO + -4
	if c5 != 0 {
		cO = c5
		k = c4
		cP = c2
		cQ = c3
		goto N
	}
	P = c4
	Q = c2
	R = c3
k:
	if p == 0 {
		goto O
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c6 | p
	c7 = c6 & p
	if (base.B2i32(c7 != p)|R)&1 == 0 {
		d = c
		goto a
	}
	c8 = base.I32_popcnt(c7) + Q
P:
	dM = 0
	dT = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, _consts[9])) = dT + 1
	c9 = l1 << 22
	if c9 == dM {
		d = c
		goto a
	}
	if c == 0 {
		d = c
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if da != 0 {
		goto Q
	}
	db = 4096
R:
	if da != 0 {
		goto S
	}
	a2 = -4096
T:
	if (c+c9+db+-1)&a2-a2&c < 1 {
		d = c
		goto a
	}
	dc = (l1 - c8) << 22
	if dc == 0 {
		d = c
		goto a
	}
	dN = 0
	dU = *(*int64)(unsafe.Add(a, _consts[11]))
	df = base.I64_extend_i32_u(dc)
	a4 = dU + df
	*(*int64)(unsafe.Add(a, _consts[11])) = a4
	dV = *(*int64)(unsafe.Add(a, _consts[12]))
	W = dV
U:
	if a4 <= W {
		goto V
	}
	dO = 0
	X = *(*int64)(unsafe.Add(a, _consts[12]))
	if X == W {
		goto W
	}
	dg = X
X:
	*(*int64)(unsafe.Add(a, _consts[12])) = dg
	if X != W {
		W = X
		goto U
	}
V:
	dP = 0
	dW = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, _consts[13])) = dW + df
	d = c
	goto a
I:
	av = int32(uint32(f) >> 5)
	g = f & 31
	bL = g + l1
	if 32 < uint32(bL) {
		goto Y
	}
	if uint32(l1) <= 31 {
		goto Z
	}
	ay = 0
	az = -1
l:
	bS = 0
	e = ay
	J = az
	i = bS
	u = bS
m:
	bT = G + av<<2
	aA = bT + 4
	dz = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = dz & J
	aB = base.B2i32(bU == J)
	aC = base.I32_popcnt(bU)
	if i == 0 {
		aH = aA
		v = aC
		K = aB
		goto n
	}
	bV = i & 3
	if bV != 0 {
		goto aa
	}
	aE = aA
	aF = aC
	aG = aB
	b7 = i
ab:
	if uint32(i) < 4 {
		aH = aE
		v = aF
		K = aG
		goto n
	}
	n = aE
	b8 = aF
	b9 = aG
	ca = b7
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cb = dB & e
	dC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cc = dC & e
	dD = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cd = dD & e
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = dE & e
	cf = base.I32_popcnt(cb) + (base.I32_popcnt(cc) + (base.I32_popcnt(cd) + (base.I32_popcnt(ce) + b8)))
	cg = base.B2i32(cb == e) & base.B2i32(cc == e) & base.B2i32(cd == e) & base.B2i32(ce == e) & b9
	ch = n + 16
	ci = ca + -4
	if ci != 0 {
		n = ch
		b8 = cf
		b9 = cg
		ca = ci
		goto ac
	}
	aH = ch
	v = cf
	K = cg
n:
	if u == 0 {
		L = v
		aJ = K
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = dF & u
	cj = base.B2i32(aI == u) & K
	if aI == 0 {
		L = v
		aJ = cj
		goto o
	}
	L = base.I32_popcnt(aI) + v
	aJ = cj
o:
	ck = aJ & 1
	*(*uint8)(unsafe.Add(a, uint32(l3+13))) = uint8(ck)
	if ck != 0 {
		d = c
		goto a
	}
	if L == 0 {
		d = c
		goto a
	}
	cl = L << 22
	if cl == 0 {
		aK = G
		goto ad
	}
	dG = 0
	dR = *(*int64)(unsafe.Add(a, _consts[11]))
	a3 = dR - base.I64_extend_i32_u(cl)
	*(*int64)(unsafe.Add(a, _consts[11])) = a3
	dS = *(*int64)(unsafe.Add(a, _consts[12]))
	T = dS
ae:
	if a3 <= T {
		goto af
	}
	dH = 0
	U = *(*int64)(unsafe.Add(a, _consts[12]))
	if U == T {
		goto ag
	}
	de = U
ah:
	*(*int64)(unsafe.Add(a, _consts[12])) = de
	if U != T {
		T = U
		goto ae
	}
af:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	aK = dI
ad:
	if 32 < uint32(bL) {
		goto ai
	}
	if uint32(l1) <= 31 {
		goto aj
	}
	aS = 0
p:
	cw = aK + av<<2
	dL = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = dL & aS
	d = c
	goto a
J:
	H = -1
	bH = 32 - t
	if t != 0 {
		goto ak
	}
	at = H
al:
	bI = l1 - bH
	bJ = int32(uint32(bI) >> 5)
	bK = bI & 31
	if bK != 0 {
		goto am
	}
	b = H
	x = at
	j = bJ
	p = 0
	goto j
K:
	bF = 0
	if l1 == 0 {
		aT = bF
		aU = 0
		goto i
	}
	bG = -1
	aT = bF
	aU = int32(int64(bG<<(uint(l1)%32))^int64(bG)) << (uint(t) % 32)
	goto i
ak:
	at = int32(int64(H<<(uint(bH)%32))^int64(H)) << (uint(t) % 32)
	goto al
am:
	au = -1
	b = au
	x = at
	j = bJ
	p = int32(int64(au<<(uint(bK)%32)) ^ int64(au))
	goto j
Y:
	I = -1
	bO = 32 - g
	if g != 0 {
		goto an
	}
	aw = I
ao:
	bP = l1 - bO
	bQ = int32(uint32(bP) >> 5)
	bR = bP & 31
	if bR != 0 {
		goto ap
	}
	e = I
	J = aw
	i = bQ
	u = 0
	goto m
Z:
	bM = 0
	if l1 == 0 {
		ay = bM
		az = 0
		goto l
	}
	bN = -1
	ay = bM
	az = int32(int64(bN<<(uint(l1)%32))^int64(bN)) << (uint(g) % 32)
	goto l
an:
	aw = int32(int64(I<<(uint(bO)%32))^int64(I)) << (uint(g) % 32)
	goto ao
ap:
	ax = -1
	e = ax
	J = aw
	i = bQ
	u = int32(int64(ax<<(uint(bR)%32)) ^ int64(ax))
	goto m
aa:
	aD = aA
	bW = aC
	bX = aB
	bY = i
	bZ = bV
aq:
	b0 = aD + 4
	b1 = -1
	b2 = bY + b1
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = dA & e
	b4 = base.I32_popcnt(b3) + bW
	b5 = base.B2i32(b3 == e) & bX
	b6 = bZ + b1
	if b6 != 0 {
		aD = b0
		bW = b4
		bX = b5
		bY = b2
		bZ = b6
		goto aq
	}
	aE = b0
	aF = b4
	aG = b5
	b7 = b2
	goto ab
ag:
	de = a3
	goto ah
ar:
	aR = -1
	aS = int32(int64(int32(int64(aR<<(uint(l1)%32))^int64(aR))<<(uint(g)%32)) ^ int64(aR))
	goto p
ai:
	aL = aK + av<<2
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = -1
	cm = 32 - g
	if g != 0 {
		goto as
	}
	cn = 0
at:
	*(*int32)(unsafe.Add(a, uint32(aL))) = dJ & cn
	aN = aL + 4
	w = l1 - cm
	aO = int32(uint32(w) >> 5)
	if aO == 0 {
		N = aN
		goto q
	}
	co = aO & 7
	if co == 0 {
		aQ = aN
		cs = aO
		goto au
	}
	cp = co
	aP = aN
av:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	cq = aP + 4
	cr = cp + -1
	if cr != 0 {
		cp = cr
		aP = cq
		goto av
	}
	aQ = cq
	cs = int32(uint32(w)>>5) & 134217720
au:
	if uint32(w) < 256 {
		N = aQ
		goto q
	}
	o = aQ
	ct = cs
aw:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = V
	*(*int64)(unsafe.Add(a, uint32(o+8))) = V
	*(*int64)(unsafe.Add(a, uint32(o+16))) = V
	*(*int64)(unsafe.Add(a, uint32(o+24))) = V
	cu = o + 32
	cv = ct + -8
	if cv != 0 {
		o = cu
		ct = cv
		goto aw
	}
	N = cu
q:
	if w&31 == 0 {
		d = c
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dK & (int32(-1) << (uint(w) % 32))
	d = c
	goto a
aj:
	if l1 != 0 {
		goto ar
	}
	aS = -1
	goto p
as:
	cn = int32(int64(int32(int64(aM<<(uint(cm)%32))^int64(aM))<<(uint(g)%32)) ^ int64(aM))
	goto at
L:
	cB = j
	O = aW
	cC = aY
	cD = aX
	cE = cA
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cF | b
	cG = O + 4
	cH = -1
	cI = cB + cH
	cJ = cF & b
	cK = base.B2i32(cJ != b) | cD
	cL = base.I32_popcnt(cJ) + cC
	cM = cE + cH
	if cM != 0 {
		cB = cI
		O = cG
		cC = cL
		cD = cK
		cE = cM
		goto ax
	}
	cN = cI
	aZ = cG
	a0 = cL
	a1 = cK
	goto M
O:
	if R&1 == 0 {
		d = c
		goto a
	}
	c8 = Q
	goto P
Q:
	db = 65536
	goto R
S:
	a2 = -65536
	goto T
W:
	dg = a4
	goto X
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b6, l, c, b7, aZ, A, n, b, aa, a0, au, av, ab, a1, a2 int32
	var ac, p, B, a3, ad, aw, a4, ae, af, k, a5, ax, ag, C, a6, a7 int32
	var a8, t, i, D, a9, ba, ay, bb, bc, E, ah, x, y, az, aA, bd int32
	var ai, be, bf, bg, bh, bi, bj, bk, b8, b9, bl, ca, bm, bn, bo, aj int32
	var f, q, bp, bq, br, r, s, F, G, aB, bs, bt, H, bu, z, bv int32
	var I, aC, cb, aD, aE, aF, bw, J, u, cc, K, cd, L, bx, ce, N int32
	var cf, aG, by, bz, bA, v, ak, cg, bB, aH, aI, O, aJ, ch, P, bC int32
	var Q, bD, R, aK, ci, aL, aM, aN, bE, S, w, cj, T, ck, U, bF int32
	var cl, V, cm, aO, bG, aP, bH, bI, bJ, bK, cn, d, g, e, h, j int32
	var W, aQ, bL, bM, bN, bO, aR, al, bP, bQ, bR, bS, am, an, bT, ao int32
	var co, bU, cp, bV, cq, cr, aS, aT, aU, aV, bW, cs, aW, bX, aX, bY int32
	var bZ, ap, o, ct, aq int32
	var cu, cv, X, b0, b1, ar, as, b2, b3, cw, cx, Y, b4, at, aY, b5 int64
	Z = 0
	b6 = m.G0
	l = b6 - 160
	m.G0 = l
	if l0 == Z {
		aq = Z
		goto d
	}
	if l1 == 0 {
		aq = Z
		goto d
	}
	if l2 == 0 {
		aq = Z
		goto d
	}
	c = l0 + l1 + -1
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b7)
	if uint32(c) <= uint32(l0) {
		o = l0
		goto b
	}
	aZ = l + -1
	A = l2
	n = l3
	b = l0
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa == 0 {
		o = b
		goto b
	}
	a0 = A + 1
	au = aa & 255
	if au == 37 {
		goto p
	}
	if uint32((aa+-32)&255) < 95 {
		goto q
	}
	if 13 < uint32(au) {
		av = b
		goto g
	}
	if int32(1)<<(uint(au)%32)&9728 == 0 {
		av = b
		goto g
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	av = b + 1
g:
	bY = a0
	bZ = n
	ap = av
r:
	if uint32(ap) < uint32(c) {
		A = bY
		n = bZ
		b = ap
		goto o
	}
	o = ap
b:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ct)
	aq = o - l0
d:
	m.G0 = l + 160
	return aq
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ab == 0 {
		o = b
		goto b
	}
	a1 = A + 2
	switch ab + -32 {
	case 0, 11:
		goto s
	default:
		ac = a1
		p = 0
		B = ab
	}
t:
	if B == 45 {
		goto u
	}
	ad = ac
	aw = B
v:
	if aw != 48 {
		ae = ad
		af = aw
		k = 32
		goto w
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a4 == 0 {
		o = b
		goto b
	}
	ae = ad + 1
	af = a4
	k = 48
w:
	if uint32((af+-49)&255) <= 8 {
		goto x
	}
	t = ae
	i = 0
	D = af
y:
	a9 = D + -76
	switch (a9<<7 | int32(uint32(a9&254)>>1)) & 255 {
	case 0, 20, 23:
		goto z
	default:
		E = 100
		ah = t
		x = D
	case 16:
		goto A
	}
e:
	y = x & 255
	if y != 115 {
		goto B
	}
	az = n + 4
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA != 0 {
		goto C
	}
	d = b
	g = i
	e = b
	h = k
	j = az
a:
	W = d - e
	if uint32(W) < uint32(g) {
		goto D
	}
	aX = d
h:
	bY = ah
	bZ = j
	ap = aX
	goto r
s:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if a2 == 0 {
		o = b
		goto b
	}
	ac = A + 3
	p = ab
	B = a2
	goto t
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a3 == 0 {
		o = b
		goto b
	}
	ad = ac + 1
	aw = a3
	goto v
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a5 == 0 {
		o = b
		goto b
	}
	ax = a5
	ag = ae + 1
	C = (af + -48) & 255
E:
	a6 = (ax + -48) & 255
	if !(uint32(a6) <= 9) {
		t = ag
		i = C
		D = ax
		goto y
	}
	if uint32(C) < 4194303 {
		goto F
	}
	a7 = C
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a8 != 0 {
		ax = a8
		ag = ag + 1
		C = a7
		goto E
	}
	o = b
	goto b
F:
	a7 = C*10 + a6
	goto G
A:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay == 0 {
		o = b
		goto b
	}
	bb = t + 1
	if ay == 108 {
		goto H
	}
	E = D
	ah = bb
	x = ay
	goto e
z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ba == 0 {
		o = b
		goto b
	}
	E = D
	ah = t + 1
	x = ba
	goto e
H:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc == 0 {
		o = b
		goto b
	}
	E = 76
	ah = t + 2
	x = bc
	goto e
B:
	switch y + -100 {
	case 0, 5:
		goto I
	default:
	case 12:
		goto J
	case 17, 20:
		goto K
	}
	if uint32((x+-32)&255) <= 94 {
		goto L
	}
	aH = b
i:
	d = aH
	g = i
	e = b
	h = k
	j = n
	goto a
C:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bd == 0 {
		d = b
		g = i
		e = b
		h = k
		j = az
		goto a
	}
	ai = 0
	be = bd
M:
	bf = b + ai
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(be)
	bg = 1
	bh = ai + bg
	if uint32(c) <= uint32(bf+bg) {
		goto N
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1+ai))))
	if bi&255 != 0 {
		ai = bh
		be = bi
		goto M
	}
N:
	d = b + bh
	g = i
	e = b
	h = k
	j = az
	goto a
j:
	cn = 48
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cn)
	d = aP + 1
	g = bH
	e = bI
	h = bJ
	j = bK
	goto a
k:
	O = 0
	aJ = 1
	at = b4
O:
	aY = 10
	b5 = base.I64_div_u_s(at, aY)
	ch = base.I32_wrap_i64(at-b5*aY) | 48
	*(*uint8)(unsafe.Add(a, uint32(l+O))) = uint8(ch)
	P = O + 1
	if uint64(at) < uint64(aY) {
		goto P
	}
	if uint32(O) < 159 {
		O = P
		aJ = aJ + 1
		at = b5
		goto O
	}
P:
	bC = O + 0
	if 158 < uint32(bC) {
		d = b
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if aI == 0 {
		Q = b
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	Q = b + 1
Q:
	if uint32(c) <= uint32(Q) {
		d = Q
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if P&3 == 0 {
		aN = Q
		bE = P
		goto R
	}
	bD = 0
	R = Q
	aK = bD
S:
	if uint32(c) <= uint32(R) {
		aL = R
		goto T
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+P+aK))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ci)
	aL = R + 1
T:
	aM = aK + -1
	if bD-aJ&3 != aM {
		R = aL
		aK = aM
		goto S
	}
	aN = aL
	bE = P + aM
R:
	if uint32(bC) < 3 {
		d = aN
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	S = aN
	w = bE + -4
U:
	if uint32(c) <= uint32(S) {
		T = S
		goto V
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+3))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cj)
	T = S + 1
V:
	if uint32(c) <= uint32(T) {
		U = T
		goto W
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+2))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ck)
	U = T + 1
W:
	if uint32(c) <= uint32(U) {
		V = U
		goto X
	}
	bF = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+bF))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cl)
	V = U + bF
X:
	if uint32(c) <= uint32(V) {
		aO = V
		goto Y
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cm)
	aO = V + 1
Y:
	bG = 4
	if bG < w+bG {
		S = aO
		w = w + -4
		goto U
	}
	d = aO
	g = i
	e = b
	h = k
	j = v
	goto a
I:
	bz = E + -76
	switch (bz<<7 | int32(uint32(bz&254)>>1)) & 255 {
	case 0:
		goto Z
	default:
	}
	cx = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	v = n + 4
	Y = cx
aa:
	if -1 < Y {
		goto ab
	}
	aI = 45
	b4 = 0 - Y
	goto k
f:
	if aj != 0 {
		r = aj
		s = k
		goto l
	}
	switch y + -112 {
	case 0, 8:
		goto ac
	default:
		r = 0
		s = k
	}
l:
	if X != 0 {
		goto ad
	}
	if p == 0 {
		F = f
		goto m
	}
	if uint32(c) <= uint32(f) {
		F = f
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	F = f + 1
m:
	if uint32(c) <= uint32(F) {
		d = F
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	aP = F
	bH = r
	bI = f
	bJ = s
	bK = q
	goto j
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b9)
	bl = b + 1
	if uint32(c) <= uint32(bl) {
		bm = bl
		goto ae
	}
	ca = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ca)
	bm = b + 2
ae:
	bn = i + -2
	if uint32(i) < uint32(bn) {
		goto af
	}
	bo = bn
ag:
	aj = bo
	f = bm
	q = n + 4
	X = base.I64_extend_i32_u(b8)
	goto f
K:
	bj = E + -76
	switch (bj<<7 | int32(uint32(bj&254)>>1)) & 255 {
	case 0:
		goto ah
	default:
	}
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	aj = i
	f = b
	q = n + 4
	X = cv
	goto f
ah:
	bk = (n + 7) & -8
	cu = *(*int64)(unsafe.Add(a, uint32(bk)))
	aj = i
	f = b
	q = bk + 8
	X = cu
	goto f
af:
	bo = 0
	goto ag
ac:
	if uint64(X+-281474976710656) < 18446462603027808256 {
		goto ai
	}
	bp = 12
aj:
	if y == 112 {
		goto ak
	}
	bq = 2
al:
	if B == 45 {
		goto am
	}
	br = 48
an:
	r = bq
	s = br
	goto l
ai:
	bp = 8
	goto aj
ak:
	bq = bp
	goto al
am:
	br = k
	goto an
ad:
	b0 = 16
	if y == 112 {
		goto ao
	}
	b1 = 10
ap:
	if y == 120 {
		goto aq
	}
	ar = b1
ar:
	G = 0
	aB = 1
	as = X
as:
	b2 = base.I64_div_u_s(as, ar)
	b3 = as - b2*ar
	bs = base.I32_wrap_i64(b3)
	if uint64(b3) < 10 {
		goto at
	}
	bt = bs + 55
au:
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(bt)
	H = G + 1
	if uint64(as) < uint64(ar) {
		goto av
	}
	if uint32(G) < 159 {
		G = H
		aB = aB + 1
		as = b2
		goto as
	}
av:
	bu = G + 0
	if 158 < uint32(bu) {
		d = f
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if p == 0 {
		z = f
		goto n
	}
	if uint32(c) <= uint32(f) {
		z = f
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	z = f + 1
n:
	if uint32(c) <= uint32(z) {
		d = z
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if H&3 == 0 {
		aF = z
		bw = H
		goto aw
	}
	bv = 0
	I = z
	aC = bv
ax:
	if uint32(c) <= uint32(I) {
		aD = I
		goto ay
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+H+aC))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cb)
	aD = I + 1
ay:
	aE = aC + -1
	if bv-aB&3 != aE {
		I = aD
		aC = aE
		goto ax
	}
	aF = aD
	bw = H + aE
aw:
	if uint32(bu) < 3 {
		d = aF
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	J = aF
	u = bw + -4
az:
	if uint32(c) <= uint32(J) {
		K = J
		goto aA
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+3))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cc)
	K = J + 1
aA:
	if uint32(c) <= uint32(K) {
		L = K
		goto aB
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+2))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cd)
	L = K + 1
aB:
	if uint32(c) <= uint32(L) {
		N = L
		goto aC
	}
	bx = 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+bx))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ce)
	N = L + bx
aC:
	if uint32(c) <= uint32(N) {
		aG = N
		goto aD
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cf)
	aG = N + 1
aD:
	by = 4
	if by < u+by {
		J = aG
		u = u + -4
		goto az
	}
	d = aG
	g = r
	e = f
	h = s
	j = q
	goto a
ao:
	b1 = b0
	goto ap
aq:
	ar = b0
	goto ar
at:
	bt = bs | 48
	goto au
Z:
	bA = (n + 7) & -8
	cw = *(*int64)(unsafe.Add(a, uint32(bA)))
	v = bA + 8
	Y = cw
	goto aa
ab:
	if Y != 0 {
		aI = p
		b4 = Y
		goto k
	}
	if p == 0 {
		ak = b
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	ak = b + 1
aE:
	if uint32(ak) < uint32(c) {
		aP = ak
		bH = i
		bI = b
		bJ = k
		bK = v
		goto j
	}
	d = ak
	g = i
	e = b
	h = k
	j = v
	goto a
L:
	cg = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cg)
	bB = b + 1
	if uint32(c) <= uint32(bB) {
		aH = bB
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(x)
	aH = b + 2
	goto i
D:
	aQ = g - W
	if uint32(c) <= uint32(d) {
		al = d
		goto aF
	}
	bL = -1
	bM = d ^ bL + c
	bN = aQ + bL
	if uint32(bM) < uint32(bN) {
		goto aG
	}
	bO = bN
aH:
	aR = bO + 1
	if aR == 0 {
		goto aI
	}
	base.MemoryFill(m, d, h, aR)
aI:
	al = d + aR
aF:
	if B == 45 {
		goto c
	}
	if uint32(c) < uint32(al) {
		goto c
	}
	if uint32(c) <= uint32(e+g) {
		goto c
	}
	if d == e {
		goto c
	}
	bP = W & 3
	if 4294967292 < uint32(e-d) {
		aT = 1
		goto aJ
	}
	bQ = 0
	bR = -4
	bS = e + bR
	am = bQ
aK:
	an = bS + g + am
	bT = 3
	ao = bS + W + am
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bT))))
	*(*uint8)(unsafe.Add(a, uint32(an+bT))) = uint8(co)
	bU = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bU))))
	*(*uint8)(unsafe.Add(a, uint32(an+bU))) = uint8(cp)
	bV = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bV))))
	*(*uint8)(unsafe.Add(a, uint32(an+bV))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cr)
	aS = am + -4
	if bQ-W&bR != aS {
		am = aS
		goto aK
	}
	if bP == 0 {
		goto aL
	}
	aT = 1 - aS
aJ:
	aU = d - aT
	aV = e + (g - aT)
	bW = bP
aM:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cs)
	aW = -1
	bX = bW + aW
	if bX != 0 {
		aU = aU + aW
		aV = aV + aW
		bW = bX
		goto aM
	}
aL:
	if aQ == 0 {
		goto c
	}
	base.MemoryFill(m, e, h, aQ)
	aX = al
	goto h
aG:
	bO = bM
	goto aH
c:
	aX = al
	goto h
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b3, c, ad, a5, b4, b, d, a6, h, s, b5, b6, b7, ae, b8, b9 int32
	var a7, ca, cb, a8, cc, cd, af, ag, ce, cf, cg, ah, a9, ch, ci, cj int32
	var ai, ba, bb, bc, bd, aj, f, ak, ck, cl, cm, al, be, cn, co, cp int32
	var am, bf, F, p, cq, cr, cs, an, ao, G, t, ct, cu, cv, ap, bg int32
	var bh, j, bi, bj, cw, cx, cy, aq, H, ar, k, as, bk, cz, I, J int32
	var bl, K, z, cA, at, cB, bm, bn, bo, L, au, N, cC, av, cD, bp int32
	var bq, br, O, aw, P, cE, ax, cF, bs, bt, ay, Q, az, cG, cH, cI int32
	var aA, aB, aC, aD, bu, u, cJ, cK, cL, aE, q, cM, cN, cO, aF, bv int32
	var cP, bw, cQ, cR, i, cS, cT, cU, aG, cV, bx, cW, cX, cY, cZ, c0 int32
	var aH, aI, aJ, l, aK, by, c1, R, S, bz, T, A, c2, aL, c3, bA int32
	var bB, bC, U, aM, V, c4, aN, c5, bD, bE, bF, W, aO, X, c6, aP int32
	var c7, bG, bH, aQ, Y, aR, c8, c9, da, aS, aT, aU, aV, v, w, db int32
	var dc, dd, aW, bI, B, r, de, df, dg, aX, dh, bJ, di, dj, bK, Z int32
	var n, dk, dl, dm, aY, dn, bL, do, dp, bM, aa, ab, bN, dq, dr, o int32
	var bO, x, ds, dt, bP, bQ, bR, aZ, C, bS, D, bT, du, a0, dv, a1 int32
	var y, bU, bV, dw, bW, dx, dy, dz, dA, a2, g, dB, dC, a3, dD, dE int32
	var bX, bY, dF, dG, dH, dI, ac, E, a4, bZ, b0, dJ, dK, dL, dM, dN int32
	var b1, dO, e int32
	var b2 int64
	_, _, _, _, _, _, _, _, _, _ = cI, cR, cX, da, dj, dp, dr, dE, dL, dO
	b3 = m.G0
	c = b3 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	ad = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ad&32 == 0 {
		goto P
	}
	if ad&64 != 0 {
		goto Q
	}
	a5 = 28
R:
	b = l1 + a5
S:
	d = int32(uint32(ad)>>2) & 7
	a6 = 32
	*(*int32)(unsafe.Add(a, uint32(l4))) = a6
	*(*int32)(unsafe.Add(a, uint32(l4+a6))) = 0
	b2 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l4+16))) = b2
	*(*int64)(unsafe.Add(a, uint32(l4+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = l6
	*(*int32)(unsafe.Add(a, uint32(l4+36))) = l5
	*(*int64)(unsafe.Add(a, uint32(l4+24))) = b2
	h = l3 - l2
	if h < 2 {
		goto T
	}
	s = l2 + 1
	switch d + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	ae = b7
l:
	switch ae + -60 {
	case 0, 1, 2, 34:
		goto W
	default:
	}
X:
	switch d + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+l2<<2)))
	ah = cg
m:
	a9 = 1
	switch ah + -60 {
	case 0, 1, 2, 34:
		goto aa
	default:
		aj = a9
		f = l2
		ak = a9
	}
n:
	if l3-f < 1 {
		j = f
		goto d
	}
	switch d + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+f<<2)))
	al = cm
o:
	be = al + -32
	if 13 < uint32(be) {
		p = f
		goto p
	}
	if int32(1)<<(uint(be)%32)&10241 == 0 {
		p = f
		goto p
	}
	switch d + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+f<<2)))
	am = cp
q:
	*(*int32)(unsafe.Add(a, uint32(l4+16))) = am
	bf = 1
	F = f + bf
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	if l3-F < bf {
		j = F
		goto d
	}
	p = F
p:
	switch d + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	an = cs
r:
	if an != 122 {
		t = p
		goto ah
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = ao
	G = p + ao
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	if l3-G < ao {
		j = G
		goto d
	}
	t = G
ah:
	switch d + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	ap = cv
s:
	if ap != 35 {
		j = t
		goto d
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = bg
	bh = t + bg
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bh
	j = bh
d:
	bi = l4 + 20
	bj = 1
	if aj^bj|base.B2i32(l3-j < bj) != 0 {
		goto t
	}
	switch d + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	aq = cy
u:
	if aq != 48 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 48
	if base.B2i32(l6 != 62)|(ak^1) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = 61
am:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j + 1
t:
	H = 0
	ar = c + 44
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if as&32 == H {
		goto an
	}
	if as&64 != 0 {
		goto ao
	}
	bk = 28
ap:
	I = l1 + bk
aq:
	if k < l3 {
		goto ar
	}
	aB = 0
	aC = k
	aD = 0
v:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aC
	*(*int32)(unsafe.Add(a, uint32(bi))) = aB
	bu = aD
as:
	switch bu + 1 {
	case 0:
		e = H
		goto a
	case 1:
		goto at
	default:
	}
au:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l3 == u {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	aE = cL
w:
	if aE != 44 {
		q = u
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l4+24))) = 44
	q = u + 1
ax:
	if l3 == q {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	aF = cO
x:
	if aF != 95 {
		i = q
		goto y
	}
	bv = l4 + 24
	cP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cP == 0 {
		goto aA
	}
	bw = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	cR = Fn4454(m, cQ, 17002796, bw)
	a = m.M
	e = bw
a:
	m.G0 = c + 48
	return e
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b = b4
	goto S
Q:
	a5 = 20
	goto R
z:
	bd = l2 + bc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bd
	aj = bb
	f = bd
	ak = 0
	goto n
T:
	ag = 1
	if h != ag {
		aj = ag
		f = l2
		ak = ag
		goto n
	}
	goto X
V:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+s<<1))))
	ae = b6
	goto l
U:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	ae = b5
	goto l
W:
	switch d + -1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	a8 = 2
	cc = *(*int32)(unsafe.Add(a, uint32(b+s<<(uint(a8)%32))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b+l2<<(uint(a8)%32))))
	af = cd
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	bb = 0
	bc = 2
	goto z
aC:
	a7 = 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b+s<<(uint(a7)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = ca
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<(uint(a7)%32)))))
	af = cb
	goto A
aB:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	af = b9
	goto A
Z:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<1))))
	ah = cf
	goto m
Y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	ah = ce
	goto m
aa:
	switch d + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+l2<<2)))
	ai = cj
B:
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = ai
	ba = 1
	bb = ba
	bc = ba
	goto z
aE:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<1))))
	ai = ci
	goto B
aD:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	ai = ch
	goto B
ac:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b+f<<1))))
	al = cl
	goto o
ab:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	al = ck
	goto o
ae:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b+f<<1))))
	am = co
	goto q
ad:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	am = cn
	goto q
ag:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b+p<<1))))
	an = cr
	goto r
af:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	an = cq
	goto r
aj:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b+t<<1))))
	ap = cu
	goto s
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	ap = ct
	goto s
al:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<1))))
	aq = cx
	goto u
ak:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aq = cw
	goto u
at:
	*(*int32)(unsafe.Add(a, uint32(bi))) = -1
	goto au
an:
	cz = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = cz
	goto aq
ao:
	bk = 20
	goto ap
ar:
	J = l3 - k
	switch int32(uint32(as)>>2)&7 + -1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	br = 0
	O = br
	aw = I + k<<2
	P = br
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = Fn3273(m, cE)
	a = m.M
	if ax < 0 {
		ay = O
		Q = P
		goto f
	}
	cF = base.I32_div_u_s(ax^2147483647, int32(10))
	if cF < O {
		az = P
		goto g
	}
	bs = ax + O*10
	bt = P + 1
	if J == bt {
		aA = bs
		goto h
	}
	O = bs
	aw = aw + 4
	P = bt
	goto aH
h:
	aB = aA
	aC = l3
	aD = J
	goto v
g:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	cI = Fn4454(m, cH, 16877573, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = k + az
	bu = -1
	goto as
f:
	aB = ay
	aC = k + Q
	aD = Q
	goto v
aG:
	bo = 0
	L = bo
	au = I + k<<1
	N = bo
aI:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	av = Fn3273(m, cC)
	a = m.M
	if av < 0 {
		ay = L
		Q = N
		goto f
	}
	cD = base.I32_div_u_s(av^2147483647, int32(10))
	if cD < L {
		az = N
		goto g
	}
	bp = av + L*10
	bq = N + 1
	if J != bq {
		L = bp
		au = au + 2
		N = bq
		goto aI
	}
	aA = bp
	goto h
aF:
	bl = 0
	K = bl
	z = bl
aJ:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I+k+z))))
	at = Fn3273(m, cA)
	a = m.M
	if at < 0 {
		ay = K
		Q = z
		goto f
	}
	cB = base.I32_div_u_s(at^2147483647, int32(10))
	if cB < K {
		az = z
		goto g
	}
	bm = at + K*10
	bn = z + 1
	if J != bn {
		K = bm
		z = bn
		goto aJ
	}
	aA = bm
	goto h
c:
	bO = l3 - o
	if bO < 2 {
		goto aK
	}
	x = b + d*l2
	if -1 < h {
		goto aL
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dt, 16884468)
	a = m.M
	g = ds
b:
	if g == 0 {
		e = H
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	a3 = 0
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = Fn4454(m, dD, 17024975, c)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		e = a3
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		e = a3
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = a3
	goto a
aw:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b+u<<1))))
	aE = cK
	goto w
av:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	aE = cJ
	goto w
az:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<1))))
	aF = cN
	goto x
ay:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	aF = cM
	goto x
y:
	if l3 == i {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	aG = cU
C:
	if aG != 44 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	if cV != 95 {
		goto D
	}
	bx = 0
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	cX = Fn4454(m, cW, 17002796, bx)
	a = m.M
	e = bx
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(bv))) = 95
	i = q + 1
	goto y
aN:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	aG = cT
	goto C
aM:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	aG = cS
	goto C
D:
	switch d + -1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	aH = c0
E:
	if aH == 46 {
		goto aQ
	}
	o = i
	goto c
aP:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	aH = cZ
	goto E
aO:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	aH = cY
	goto E
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 1
	aI = c + 44
	aJ = l4 + 28
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aK&32 == 0 {
		goto aR
	}
	if aK&64 != 0 {
		goto aS
	}
	by = 28
aT:
	R = l1 + by
aU:
	if l < l3 {
		goto aV
	}
	aT = 0
	aU = l
	aV = 0
F:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aU
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aT
	v = aV
aW:
	if v == -1 {
		e = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l3 == w {
		bM = v
		goto G
	}
	switch d + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	aW = dd
H:
	if aW != 44 {
		B = v
		r = w
		goto aZ
	}
	if v != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(l4+32))) = 44
	bI = 1
	B = v + bI
	r = w + bI
aZ:
	if l3 == r {
		bM = B
		goto G
	}
	switch d + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	aX = dg
I:
	if aX != 95 {
		Z = B
		n = r
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if dh == 0 {
		goto a3
	}
	bJ = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	dj = Fn4454(m, di, 17002796, bJ)
	a = m.M
	e = bJ
	goto a
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	R = c1
	goto aU
aS:
	by = 20
	goto aT
aV:
	S = l3 - l
	switch int32(uint32(aK)>>2)&7 + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	bF = 0
	W = bF
	aO = R + l<<2
	X = bF
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn3273(m, c6)
	a = m.M
	if aP < 0 {
		aQ = W
		Y = X
		goto i
	}
	c7 = base.I32_div_u_s(aP^2147483647, int32(10))
	if c7 < W {
		aR = X
		goto j
	}
	bG = aP + W*10
	bH = X + 1
	if S == bH {
		aS = bG
		goto k
	}
	W = bG
	aO = aO + 4
	X = bH
	goto a6
k:
	aT = aS
	aU = l3
	aV = S
	goto F
j:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = Fn4454(m, c9, 16877573, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = l + aR
	v = -1
	goto aW
i:
	aT = aQ
	aU = l + Y
	aV = Y
	goto F
a5:
	bC = 0
	U = bC
	aM = R + l<<1
	V = bC
a7:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = Fn3273(m, c4)
	a = m.M
	if aN < 0 {
		aQ = U
		Y = V
		goto i
	}
	c5 = base.I32_div_u_s(aN^2147483647, int32(10))
	if c5 < U {
		aR = V
		goto j
	}
	bD = aN + U*10
	bE = V + 1
	if S != bE {
		U = bD
		aM = aM + 2
		V = bE
		goto a7
	}
	aS = bD
	goto k
a4:
	bz = 0
	T = bz
	A = bz
a8:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(R+l+A))))
	aL = Fn3273(m, c2)
	a = m.M
	if aL < 0 {
		aQ = T
		Y = A
		goto i
	}
	c3 = base.I32_div_u_s(aL^2147483647, int32(10))
	if c3 < T {
		aR = A
		goto j
	}
	bA = aL + T*10
	bB = A + 1
	if S != bB {
		T = bA
		A = bB
		goto a8
	}
	aS = bA
	goto k
e:
	if aa != 0 {
		o = ab
		goto c
	}
	bN = 0
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	dr = Fn4454(m, dq, 16863585, bN)
	a = m.M
	e = bN
	goto a
G:
	aa = bM
	ab = l3
	goto e
aY:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	aW = dc
	goto H
aX:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
	aW = db
	goto H
a2:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
	aX = df
	goto I
a1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	aX = de
	goto I
J:
	if l3 == n {
		aa = Z
		ab = n
		goto e
	}
	switch d + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+n<<2)))
	aY = dm
K:
	if aY != 44 {
		aa = Z
		ab = n
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if dn != 95 {
		aa = Z
		ab = n
		goto e
	}
	bL = 0
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	dp = Fn4454(m, do, 17002796, bL)
	a = m.M
	e = bL
	goto a
a3:
	if B != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(l4+32))) = 95
	bK = 1
	Z = B + bK
	n = r + bK
	goto J
ba:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b+n<<1))))
	aY = dl
	goto K
a9:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	aY = dk
	goto K
aK:
	if bO == 1 {
		goto bc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	E = dF
bd:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	if a4 == 0 {
		goto L
	}
	switch E {
	case 0, 37, 69, 70, 71, 100, 101, 102, 103:
		e = 1
		goto a
	default:
	case 88, 98, 111, 120:
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E+-33) < 95 {
		goto bg
	}
	b1 = 17002664
bh:
	dO = Fn4454(m, dN, b1, c+32)
	a = m.M
	e = dM
	goto a
aL:
	switch d + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, dA, 16921526)
	a = m.M
	a2 = dz
M:
	g = a2
	goto b
bk:
	dy = Fn3318(m, x, h)
	a = m.M
	g = dy
	goto b
bj:
	dx = Fn3317(m, x, h)
	a = m.M
	g = dx
	goto b
bi:
	switch h {
	case 0:
		a2 = 19697544
		goto M
	case 1:
		goto bl
	default:
	}
	aZ = x + h
	C = x
bm:
	bS = 127
	if uint32(aZ) <= uint32(C) {
		a1 = bS
		goto N
	}
	if C&3 == 0 {
		goto bn
	}
	a0 = C
bo:
	dv = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if -1 < dv {
		C = a0 + 1
		goto bm
	}
bp:
	a1 = 255
N:
	y = Fn3297(m, h, a1)
	a = m.M
	if y != 0 {
		goto bq
	}
	g = 0
	goto b
bl:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bQ = bP & 255
	if bP < 0 {
		goto br
	}
	bR = bQ*24 + 19724404
bs:
	g = bR
	goto b
br:
	bR = bQ<<5 + 19723380
	goto bs
bn:
	D = C
bt:
	bT = D + 4
	if uint32(aZ) < uint32(bT) {
		goto bu
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if du&-2139062144 == 0 {
		D = bT
		goto bt
	}
	goto bp
bu:
	if D == aZ {
		a1 = bS
		goto N
	}
	a0 = D
	goto bo
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if bU&32 == 0 {
		goto bv
	}
	if bU&64 != 0 {
		goto bw
	}
	bV = 28
bx:
	bW = y + bV
by:
	if h == 0 {
		a2 = y
		goto M
	}
	base.MemoryCopy(m, bW, x, h)
	g = y
	goto b
bv:
	dw = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bW = dw
	goto by
bw:
	bV = 20
	goto bx
bc:
	switch d + -1 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+o<<2)))
	ac = dI
O:
	*(*int32)(unsafe.Add(a, uint32(l4+36))) = ac
	E = ac
	goto bd
bA:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b+o<<1))))
	ac = dH
	goto O
bz:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	ac = dG
	goto O
L:
	bZ = 1
	if E != 110 {
		e = bZ
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if b0 == 0 {
		e = bZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 110
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_extend8_s(b0)
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[2]))
	dL = Fn4454(m, dK, 17002741, c+16)
	a = m.M
	e = dJ
	goto a
be:
	if a4 != 95 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l4+24))) = 96
	goto L
bg:
	b1 = 17002741
	goto bh
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, l, aA, cg, n, aB, d, e, k, o, aC, ch, E, O, F int32
	var G, aD, ci, P, aE, cj, aF, ck, aG, cl, aH, aI, cm, Q, aJ, H int32
	var aK, aL, p, q, cn, aM, co, aN, cp, cq, aO, R, S, r, aP, aQ int32
	var T, U, aR, cr, aS, aT, aU, aV, aW, g, h, cs, aX, ct, aY, cu int32
	var aZ, cv, a0, cw, cx, cy, cz, a1, a2, cA, a3, a4, cB, V, a5, I int32
	var a6, a7, s, t, cC, a8, cD, cE, cF, a9, W, X, u, ba, bb, Y int32
	var Z, bc, cG, bd, be, bf, bg, bh, i, j, cH, bi, cI, bj, cJ, cK int32
	var cL, cM, cN, cO, bk, bl, cP, bm, bn, cQ, bo, bp, aa, J, bq, br int32
	var v, w, cR, bs, cS, bt, cT, cU, bu, ab, bv, ac, ad, ae, cV, bw int32
	var bx, cW, by, bz, cX, bA, bB, af, K, bC, bD, x, y, cY, bE, cZ int32
	var bF, c0, c1, bG, ag, bH, ah, ai, aj, c2, bI, bJ, c3, bK, bL, c4 int32
	var bM, bN, ak, L, bO, bP, z, A, c5, bQ, c6, c7, c8, bR, al, bS int32
	var am, an, ao, c9, bT, bU, da, bV, bW, db, bX, bY, ap, N, bZ, b0 int32
	var B, C, dc, b1, dd, b2, de, df, b3, aq, b4, ar, as, at, dg, b5 int32
	var b6, b7, b8, b9, ca, au, av, aw, cb, ax, ay, az, dh, di, dj, D int32
	var cc, cd, ce, cf, c int32
	_ = ck
	b = 0
	if l4 == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	l = f & 32
	if l == 0 {
		goto j
	}
	if f&64 != 0 {
		goto k
	}
	aA = 28
l:
	n = l2 + aA
m:
	aB = 7
	d = int32(uint32(f)>>2) & aB
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = int32(uint32(e)>>2) & aB
	o = e & 32
	if o == 0 {
		goto n
	}
	if e&64 != 0 {
		goto o
	}
	aC = 28
p:
	E = l0 + aC
q:
	if d != k {
		goto r
	}
	if l5 == 0 {
		goto b
	}
	if f&64 != 0 {
		goto b
	}
	if e&64 == 0 {
		goto b
	}
	O = n + l4
	F = n
s:
	if uint32(O) <= uint32(F) {
		goto b
	}
	if F&3 == 0 {
		goto t
	}
	P = F
u:
	aE = -1
	cj = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if aE < cj {
		F = P + 1
		goto s
	}
	c = aE
a:
	return c
j:
	cg = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	n = cg
	goto m
k:
	aA = 20
	goto l
n:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = ch
	goto q
o:
	aC = 20
	goto p
r:
	ck = base.B2i32(d != 1)
	if d != 1 {
		goto c
	}
	if k != 2 {
		goto c
	}
	if o == 0 {
		goto v
	}
	if e&64 != 0 {
		goto w
	}
	aG = 28
x:
	aH = l0 + aG
y:
	if l == 0 {
		goto z
	}
	if f&64 != 0 {
		goto A
	}
	aI = 28
B:
	Q = l2 + aI
C:
	aJ = aH + l1<<1
	H = Q + l3
	aK = H + l4
	aL = H + l4&-4
	if uint32(aL) <= uint32(H) {
		S = aJ
		r = H
		goto D
	}
	p = aJ
	q = H
E:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cn)
	aM = 2
	co = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+aM))) = uint16(co)
	aN = 4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q+aM))))
	*(*uint16)(unsafe.Add(a, uint32(p+aN))) = uint16(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+6))) = uint16(cq)
	aO = p + 8
	R = q + aN
	if uint32(R) < uint32(aL) {
		p = aO
		q = R
		goto E
	}
	S = aO
	r = R
D:
	if uint32(aK) <= uint32(r) {
		c = b
		goto a
	}
	aP = l4 + l3 + Q
	aQ = (aP - r) & 7
	if aQ != 0 {
		goto F
	}
	aV = r
	aW = S
G:
	if 4294967288 < uint32(r-aP) {
		c = b
		goto a
	}
	g = aV
	h = aW
H:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cs)
	aX = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+aX))) = uint16(ct)
	aY = 4
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX))))
	*(*uint16)(unsafe.Add(a, uint32(h+aY))) = uint16(cu)
	aZ = 6
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+aZ))) = uint16(cv)
	a0 = 8
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g+aY))))
	*(*uint16)(unsafe.Add(a, uint32(h+a0))) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g+aZ))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(cz)
	a1 = g + a0
	if uint32(a1) < uint32(aK) {
		g = a1
		h = h + 16
		goto H
	}
	c = b
	goto a
b:
	aF = d * l4
	if aF == 0 {
		goto I
	}
	base.MemoryCopy(m, E+d*l1, n+d*l3, aF)
I:
	return 0
t:
	G = F
J:
	aD = G + 4
	if uint32(O) < uint32(aD) {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if ci&-2139062144 == 0 {
		G = aD
		goto J
	}
	return -1
K:
	if G == O {
		goto b
	}
	P = G
	goto u
c:
	if d != 1 {
		goto d
	}
	if k != 4 {
		goto d
	}
	if o == 0 {
		goto L
	}
	if e&64 != 0 {
		goto M
	}
	a2 = 28
N:
	a3 = l0 + a2
O:
	if l == 0 {
		goto P
	}
	if f&64 != 0 {
		goto Q
	}
	a4 = 28
R:
	V = l2 + a4
S:
	a5 = a3 + l1<<2
	I = V + l3
	a6 = I + l4
	a7 = I + l4&-4
	if uint32(a7) <= uint32(I) {
		X = a5
		u = I
		goto T
	}
	s = a5
	t = I
U:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	a8 = 4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*int32)(unsafe.Add(a, uint32(s+a8))) = cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cF
	a9 = s + 16
	W = t + a8
	if uint32(W) < uint32(a7) {
		s = a9
		t = W
		goto U
	}
	X = a9
	u = W
T:
	if uint32(a6) <= uint32(u) {
		c = b
		goto a
	}
	ba = l4 + l3 + V
	bb = (ba - u) & 7
	if bb != 0 {
		goto V
	}
	bg = u
	bh = X
W:
	if 4294967288 < uint32(u-ba) {
		c = b
		goto a
	}
	i = bg
	j = bh
X:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	bi = 4
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	*(*int32)(unsafe.Add(a, uint32(j+bi))) = cI
	bj = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	*(*int32)(unsafe.Add(a, uint32(j+bj))) = cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i+bi))))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cL
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	*(*int32)(unsafe.Add(a, uint32(j+24))) = cN
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*int32)(unsafe.Add(a, uint32(j+28))) = cO
	bk = i + bj
	if uint32(bk) < uint32(a6) {
		i = bk
		j = j + 32
		goto X
	}
	c = b
	goto a
v:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aH = cl
	goto y
w:
	aG = 20
	goto x
z:
	cm = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	Q = cm
	goto C
A:
	aI = 20
	goto B
F:
	T = r
	U = S
	aR = aQ
Y:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(cr)
	aS = U + 2
	aT = T + 1
	aU = aR + -1
	if aU != 0 {
		T = aT
		U = aS
		aR = aU
		goto Y
	}
	aV = aT
	aW = aS
	goto G
d:
	if d != 2 {
		goto e
	}
	if k != 4 {
		goto e
	}
	if o == 0 {
		goto Z
	}
	if e&64 != 0 {
		goto aa
	}
	bl = 28
ab:
	bm = l0 + bl
ac:
	if l == 0 {
		goto ad
	}
	if f&64 != 0 {
		goto ae
	}
	bn = 28
af:
	bo = l2 + bn
ag:
	bp = bm + l1<<2
	aa = 1
	J = bo + l3<<(uint(aa)%32)
	bq = J + l4<<(uint(aa)%32)
	br = J + l4&2147483644<<(uint(aa)%32)
	if uint32(br) <= uint32(J) {
		bv = bp
		ac = J
		goto ah
	}
	v = bp
	w = J
ai:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	bs = 4
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+bs))) = cS
	bt = 8
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(w+bs))))
	*(*int32)(unsafe.Add(a, uint32(v+bt))) = cT
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = cU
	bu = v + 16
	ab = w + bt
	if uint32(ab) < uint32(br) {
		v = bu
		w = ab
		goto ai
	}
	bv = bu
	ac = ab
ah:
	if uint32(bq) <= uint32(ac) {
		c = b
		goto a
	}
	ad = bv
	ae = ac
aj:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV
	bw = ae + 2
	if uint32(bw) < uint32(bq) {
		ad = ad + 4
		ae = bw
		goto aj
	}
	c = b
	goto a
L:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a3 = cA
	goto O
M:
	a2 = 20
	goto N
P:
	cB = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	V = cB
	goto S
Q:
	a4 = 20
	goto R
V:
	Y = u
	Z = X
	bc = bb
ak:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG
	bd = Z + 4
	be = Y + 1
	bf = bc + -1
	if bf != 0 {
		Y = be
		Z = bd
		bc = bf
		goto ak
	}
	bg = be
	bh = bd
	goto W
e:
	if l5 != 0 {
		goto al
	}
	if d != 2 {
		goto f
	}
	if k != 1 {
		goto f
	}
	if o == 0 {
		goto am
	}
	if e&64 != 0 {
		goto an
	}
	bx = 28
ao:
	by = l0 + bx
ap:
	if l == 0 {
		goto aq
	}
	if f&64 != 0 {
		goto ar
	}
	bz = 28
as:
	bA = l2 + bz
at:
	bB = by + l1
	af = 1
	K = bA + l3<<(uint(af)%32)
	bC = K + l4<<(uint(af)%32)
	bD = K + l4&2147483644<<(uint(af)%32)
	if uint32(bD) <= uint32(K) {
		bH = bB
		ah = K
		goto au
	}
	x = bB
	y = K
av:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cY)
	bE = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+bE))))
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(cZ)
	bF = 4
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+bF))))
	*(*uint8)(unsafe.Add(a, uint32(x+bE))) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	*(*uint8)(unsafe.Add(a, uint32(x+3))) = uint8(c1)
	bG = x + bF
	ag = y + 8
	if uint32(ag) < uint32(bD) {
		x = bG
		y = ag
		goto av
	}
	bH = bG
	ah = ag
au:
	if uint32(bC) <= uint32(ah) {
		c = b
		goto a
	}
	ai = bH
	aj = ah
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(c2)
	bI = aj + 2
	if uint32(bI) < uint32(bC) {
		ai = ai + 1
		aj = bI
		goto aw
	}
	c = b
	goto a
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bm = cP
	goto ac
aa:
	bl = 20
	goto ab
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bo = cQ
	goto ag
ae:
	bn = 20
	goto af
al:
	if l4 < 1 {
		c = b
		goto a
	}
	if k == 2 {
		goto ax
	}
	b6 = 1114111
ay:
	if k == 1 {
		goto az
	}
	b7 = b6
aA:
	if e&64 != 0 {
		goto aB
	}
	b8 = b7
aC:
	b9 = 1
	ca = 2
	au = n + l3
	av = E + l1<<(uint(ca)%32)
	aw = E + l1<<(uint(b9)%32)
	cb = l4
	ax = n + l3<<(uint(ca)%32)
	ay = n + l3<<(uint(b9)%32)
	az = E + l1
aD:
	switch d + -1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = dj
g:
	if uint32(D) <= uint32(b8) {
		goto aG
	}
	return -1
f:
	if d != 4 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if o == 0 {
		goto aH
	}
	if e&64 != 0 {
		goto aI
	}
	bJ = 28
aJ:
	bK = l0 + bJ
aK:
	if l == 0 {
		goto aL
	}
	if f&64 != 0 {
		goto aM
	}
	bL = 28
aN:
	bM = l2 + bL
aO:
	bN = bK + l1
	ak = 2
	L = bM + l3<<(uint(ak)%32)
	bO = L + l4<<(uint(ak)%32)
	bP = L + l4&1073741820<<(uint(ak)%32)
	if uint32(bP) <= uint32(L) {
		bS = bN
		am = L
		goto aP
	}
	z = bN
	A = L
aQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c5)
	bQ = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(A+bQ)))
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(c8)
	bR = z + bQ
	al = A + 16
	if uint32(al) < uint32(bP) {
		z = bR
		A = al
		goto aQ
	}
	bS = bR
	am = al
aP:
	if uint32(bO) <= uint32(am) {
		c = b
		goto a
	}
	an = bS
	ao = am
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(c9)
	bT = ao + 4
	if uint32(bT) < uint32(bO) {
		an = an + 1
		ao = bT
		goto aR
	}
	c = b
	goto a
am:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	by = cW
	goto ap
an:
	bx = 20
	goto ao
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bA = cX
	goto at
ar:
	bz = 20
	goto as
h:
	if o == 0 {
		goto aS
	}
	if e&64 != 0 {
		goto aT
	}
	bU = 28
aU:
	bV = l0 + bU
aV:
	if l == 0 {
		goto aW
	}
	if f&64 != 0 {
		goto aX
	}
	bW = 28
aY:
	bX = l2 + bW
aZ:
	bY = bV + l1<<1
	ap = 2
	N = bX + l3<<(uint(ap)%32)
	bZ = N + l4<<(uint(ap)%32)
	b0 = N + l4&1073741820<<(uint(ap)%32)
	if uint32(b0) <= uint32(N) {
		b4 = bY
		ar = N
		goto a0
	}
	B = bY
	C = N
a1:
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(dc)
	b1 = 4
	dd = *(*int32)(unsafe.Add(a, uint32(C+b1)))
	*(*uint16)(unsafe.Add(a, uint32(B+2))) = uint16(dd)
	b2 = 8
	de = *(*int32)(unsafe.Add(a, uint32(C+b2)))
	*(*uint16)(unsafe.Add(a, uint32(B+b1))) = uint16(de)
	df = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*uint16)(unsafe.Add(a, uint32(B+6))) = uint16(df)
	b3 = B + b2
	aq = C + 16
	if uint32(aq) < uint32(b0) {
		B = b3
		C = aq
		goto a1
	}
	b4 = b3
	ar = aq
a0:
	if uint32(bZ) <= uint32(ar) {
		c = b
		goto a
	}
	as = b4
	at = ar
a2:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(dg)
	b5 = at + 4
	if uint32(b5) < uint32(bZ) {
		as = as + 2
		at = b5
		goto a2
	}
	c = b
	goto a
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bK = c3
	goto aK
aI:
	bJ = 20
	goto aJ
aL:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bM = c4
	goto aO
aM:
	bL = 20
	goto aN
aS:
	da = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bV = da
	goto aV
aT:
	bU = 20
	goto aU
aW:
	db = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bX = db
	goto aZ
aX:
	bW = 20
	goto aY
ax:
	b6 = 65535
	goto ay
az:
	b7 = 255
	goto aA
aB:
	b8 = 127
	goto aC
a3:
	c = b
	goto a
aF:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	D = di
	goto g
aE:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	D = dh
	goto g
aG:
	switch k + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = D
i:
	cc = 2
	cd = 1
	ce = 4
	cf = cb + -1
	if cf != 0 {
		au = au + cd
		av = av + ce
		aw = aw + cc
		cb = cf
		ax = ax + ce
		ay = ay + cc
		az = az + cd
		goto aD
	}
	goto a3
a5:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(D)
	goto i
a4:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(D)
	goto i
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b7, b, aZ, E, Q, d, e, c, g, f, s, o, R, i, a0 int32
	var S, b8, a1, at, a2, a3, T, U, t, au, a4, u, F, a5, v, a6 int32
	var V, b9, ca, a7, cb, cc, w, av, cd, ce, aw, ax, ay, az, W, cf int32
	var aA, a8, cg, l, G, H, I, a9, n, ch, X, aB, Y, ci, cj, ba int32
	var ck, cl, x, aC, cm, j, bb, bc, bd, J, p, K, k, aD, aE, be int32
	var bf, bg, Z, aa, bh, aF, ab, bi, bj, bk, aG, bl, cn, co, bm, cp int32
	var cq, y, aH, cr, cs, aI, aJ, aK, q, bn, ct, cu, bo, cv, cw, z int32
	var aL, cx, cy, aM, bp, aN, cz, cA, bq, cB, cC, A, aO, cD, cE, aP int32
	var br, cF, cG, cH, aQ, bs, ac, cI, cJ, cK, bt, cL, cM, B, aR, cN int32
	var cO, aS, bu, cP, bv, bw, bx, by, bz, L, ad, ae, af, ag, ah, cQ int32
	var cR, ai, bA, bB, aj, bC, bD, bE, ak, bF, bG, cS, cT, cU, C, cV int32
	var cW, bH, bI, bJ, aT, N, bK, O, bL, cX, aU, cY, aV, D, bM, bN int32
	var cZ, bO, c0, c1, c2, c3, aW, r, al, bP, bQ, am, bR, bS, bT, an int32
	var bU, bV, c4, ao, bW, bX, ap, bY, bZ, aX, h, aY, b0, b1, c5, b2 int32
	var c6, c7, b3, b4, b5, b6, c8, aq, P int32
	var ar int64
	_ = b8
	as = 0
	b7 = m.G0
	b = b7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if l1 != 0 {
		goto P
	}
	aZ = 19697544
	if l3 == 0 {
		P = aZ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	P = aZ
e:
	m.G0 = b + 64
	return P
P:
	E = b + 8
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(E))) = ar
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + l1
	Q = 0
	d = Q
	e = Q
	c = Q
	g = Q
	f = 1
	s = as
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(o) < uint32(R) {
		goto Q
	}
	ax = e
	ay = c
	az = o
	W = d
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	if (base.B2i32(l3 != 0)|f)&1 != 0 {
		goto S
	}
	if ay != 0 {
		goto t
	}
	if 5 < uint32(W) {
		goto t
	}
	if W == 0 {
		goto c
	}
	if ax == 0 {
		goto c
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	cf = Fn3347(m, l2, b+4, 16980598, 16912056, b+56, b+44, b+52, b+48, b, b+60, b+8)
	a = m.M
	if cf != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(a8) <= uint32(aA) {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	l = aA
	G = W
	H = ax
	I = ay
	a9 = a8
	n = cg
T:
	if n != 43 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = l - ch
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	aB = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	if uint32(a9) <= uint32(aB) {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if Y != 45 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 2
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ci) < 43 {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < cj-ba {
		x = ba
		goto X
	}
W:
	ck = Fn3247(m, b+8, 1, 43)
	a = m.M
	if ck < 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = cl
X:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cm + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aC+x<<2))) = 43
	aQ = x
u:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ + bs
	d = G
	e = H
	c = I
	f = bs
	s = X
	goto a
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX
	if bX != 0 {
		goto i
	}
	Fn2323(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bZ
	if bZ != 0 {
		goto j
	}
	Fn2323(m, ap)
	a = m.M
j:
	aX = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aY != 0 {
		goto aa
	}
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	c5 = Fn3290(m)
	a = m.M
	aq = c5
l:
	P = aq
	goto e
S:
	if l3 == 0 {
		goto c
	}
	if f&1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cS == g {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cT) < 128 {
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < g {
		goto ac
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cW, 16884468)
	a = m.M
	r = cV
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bQ
	if bQ != 0 {
		goto m
	}
	Fn2323(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bS
	if bS != 0 {
		goto n
	}
	Fn2323(m, am)
	a = m.M
n:
	bT = b + 8
	an = *(*int32)(unsafe.Add(a, uint32(bT)))
	if an == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bV
	if bV != 0 {
		goto o
	}
	Fn2323(m, an)
	a = m.M
o:
	P = r
	goto e
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB
	if bB != 0 {
		goto p
	}
	Fn2323(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD
	if bD != 0 {
		goto q
	}
	Fn2323(m, aj)
	a = m.M
q:
	bE = b + 8
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if ak == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG
	if bG != 0 {
		goto r
	}
	Fn2323(m, ak)
	a = m.M
r:
	P = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L - cQ
	cR = Fn3347(m, l2, b+4, 16980598, ag, b+56, b+44, b+52, b+48, b, b+60, b+8)
	a = m.M
	if cR == 0 {
		d = ad
		e = ae
		c = af
		f = 1
		s = ah
		goto a
	}
	goto b
ad:
	L = J + 1
	ad = p
	ae = K
	af = k
	ag = 16911980
	ah = s
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	d = bw
	e = bx
	c = by
	f = 0
	goto a
ae:
	bw = d + -4
	bx = aF
	by = 0
	bz = bh
	goto w
U:
	if base.I32_extend8_s(n) < 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cJ) < uint32(n) {
		goto ag
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < cK-bt {
		B = bt
		goto ah
	}
ag:
	cL = Fn3247(m, b+8, 1, n)
	a = m.M
	if cL < 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = cM
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cN + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aR+B<<2))) = n
	aS = B
x:
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS + bu
	d = G
	e = H
	c = I
	f = bu
	goto a
f:
	ac = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = ac
	e = ac
	c = ac
	g = cI
	f = ac
	s = X
	goto a
V:
	if uint32((Y+-48)&255) < 10 {
		goto f
	}
	if uint32((Y&223+-65)&255) < 26 {
		goto f
	}
	switch Y + -43 {
	case 0, 4:
		goto f
	default:
	}
	L = l + 2
	ad = G
	ae = H
	af = I
	ag = 16912297
	ah = X
	goto g
Z:
	cH = 43
	*(*uint16)(unsafe.Add(a, uint32(aC+x<<1))) = uint16(cH)
	aQ = x
	goto u
Y:
	cF = 43
	*(*uint8)(unsafe.Add(a, uint32(aC+x))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = cG
	goto u
y:
	if k == 0 {
		goto z
	}
	if base.I32_extend8_s(aD) < 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cz) < uint32(k) {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < cA-bq {
		A = bq
		goto al
	}
ak:
	cB = Fn3247(m, b+8, 1, k)
	a = m.M
	if cB < 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = cC
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cD + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aO+A<<2))) = k
	aP = A
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 1
z:
	if aD != 45 {
		d = p
		e = aN
		c = 0
		f = 1
		goto a
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + br
	d = p
	e = aN
	c = 0
	f = br
	goto a
ao:
	if K != 0 {
		goto ad
	}
	aN = 0
	goto y
B:
	if bn == 55296 {
		d = aK
		e = aJ
		c = q
		f = 0
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ct) < uint32(q) {
		goto ap
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < cu-bo {
		z = bo
		goto aq
	}
ap:
	cv = Fn3247(m, b+8, 1, q)
	a = m.M
	if cv < 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = cw
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cx + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aL+z<<2))) = q
	aM = z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM + 1
	bp = 0
	d = aK
	e = aJ
	c = bp
	f = bp
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cn) < uint32(c) {
		goto au
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < co-bm {
		y = bm
		goto av
	}
au:
	cp = Fn3247(m, b+8, 1, c)
	a = m.M
	if cp < 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = cq
av:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cr + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aH+y<<2))) = c
	aI = y
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 1
	aJ = v
	aK = u
	q = F
	bn = a6
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	aJ = bj
	aK = bk
	q = aG
	bn = aG & -1024
	goto B
h:
	bh = o + 2
	aF = Z | aa
	ab = d + -20
	if 4294967280 <= uint32(ab) {
		goto ae
	}
	bi = -1
	bj = aF & int32(int64(bi<<(uint(ab)%32))^int64(bi))
	bk = ab
	aG = int32(uint32(aF) >> (uint(ab) % 32))
	bl = bh
	goto E
F:
	if j == 43 {
		goto ay
	}
	bg = 63
az:
	Z = bg
	aa = bf
	goto h
G:
	be = v << 6
	if 9 < uint32((j+-48)&255) {
		bf = be
		goto F
	}
	Z = (j + 4) & 255
	aa = be
	goto h
H:
	aE = v << 6
	if uint32(bd) <= 25 {
		Z = bc
		aa = aE
		goto h
	}
	if 25 < uint32(bb&255) {
		bf = aE
		goto F
	}
	Z = j + -71
	aa = aE
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	if p == 0 {
		aN = K
		goto y
	}
	if uint32(p) < 6 {
		goto ao
	}
	L = J + 1
	ad = p
	ae = K
	af = k
	ag = 16912020
	ah = s
	goto g
aA:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bb = j + -97
	bc = j + -65
	bd = bc & 255
	if uint32(bd) < 26 {
		goto H
	}
	if uint32(bb&255) < 26 {
		goto H
	}
	if j == 43 {
		goto G
	}
	if uint32((j+-47)&255) < 11 {
		goto G
	}
	J = t
	p = u
	K = v
	k = 0
	aD = j
	goto I
Q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f&1 != 0 {
		l = o
		G = d
		H = e
		I = c
		a9 = R
		n = i
		goto T
	}
	a0 = i + -97
	S = i + -65
	b8 = base.B2i32(uint32(S&255) < 26)
	if uint32(S&255) < 26 {
		goto J
	}
	if uint32(a0&255) < 26 {
		goto J
	}
	if i == 43 {
		goto aB
	}
	if 10 < uint32((i+-47)&255) {
		J = o
		p = d
		K = e
		k = c
		aD = i
		goto I
	}
aB:
	a1 = e << 6
	if 9 < uint32((i+-48)&255) {
		a2 = a1
		goto K
	}
	T = a1
	U = i + 4
s:
	t = o + 1
	au = U | T
	a4 = d + 6
	if 16 <= uint32(a4) {
		goto aC
	}
	bw = a4
	bx = au
	by = c
	bz = t
	goto w
aD:
	T = at
	U = i + -71
	goto s
K:
	if i == 43 {
		goto aE
	}
	a3 = 63
aF:
	T = a2
	U = a3
	goto s
J:
	at = e << 6
	if uint32(S&255) < 26 {
		T = at
		U = S
		goto s
	}
	if uint32(a0&255) < 26 {
		goto aD
	}
	a2 = at
	goto K
aE:
	a3 = 62
	goto aF
aC:
	u = d + -10
	F = int32(uint32(au) >> (uint(u) % 32))
	a5 = -1
	v = au & int32(int64(a5<<(uint(u)%32))^int64(a5))
	if c == 0 {
		bj = v
		bk = u
		aG = F
		bl = t
		goto E
	}
	a6 = F & -1024
	if a6 != 56320 {
		goto at
	}
	V = c<<10&1047552 | F&1023 + 65536
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(b9) < uint32(V) {
		goto aG
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < ca-a7 {
		w = a7
		goto aH
	}
aG:
	cb = Fn3247(m, b+8, 1, V)
	a = m.M
	if cb < 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = cc
aH:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cd + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(av+w<<2))) = V
	aw = w
L:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw + 1
	if t != R {
		goto aA
	}
	ax = v
	ay = 0
	az = R
	W = u
	goto R
aI:
	*(*uint8)(unsafe.Add(a, uint32(av+w))) = uint8(F)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = ce
	goto L
aJ:
	*(*uint16)(unsafe.Add(a, uint32(av+w<<1))) = uint16(V)
	aw = w
	goto L
ay:
	bg = 62
	goto az
ax:
	*(*uint16)(unsafe.Add(a, uint32(aH+y<<1))) = uint16(c)
	aI = y
	goto D
aw:
	*(*uint8)(unsafe.Add(a, uint32(aH+y))) = uint8(c)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = cs
	goto D
as:
	*(*uint16)(unsafe.Add(a, uint32(aL+z<<1))) = uint16(q)
	aM = z
	goto C
ar:
	*(*uint8)(unsafe.Add(a, uint32(aL+z))) = uint8(q)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = cy
	goto C
an:
	*(*uint16)(unsafe.Add(a, uint32(aO+A<<1))) = uint16(k)
	aP = A
	goto A
am:
	*(*uint8)(unsafe.Add(a, uint32(aO+A))) = uint8(k)
	cE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = cE
	goto A
af:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = l - cP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	L = l + 1
	ad = G
	ae = H
	af = I
	ag = 16842704
	ah = bv
	goto g
aj:
	*(*uint16)(unsafe.Add(a, uint32(aR+B<<1))) = uint16(n)
	aS = B
	goto x
ai:
	*(*uint8)(unsafe.Add(a, uint32(aR+B))) = uint8(n)
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = cO
	goto x
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3))) = az - c4
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	goto c
ac:
	switch cU + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	case 3:
		goto aM
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, c3, 16921526)
	a = m.M
	aW = c2
M:
	r = aW
	goto d
aM:
	c1 = Fn3318(m, C, g)
	a = m.M
	r = c1
	goto d
aL:
	c0 = Fn3317(m, C, g)
	a = m.M
	r = c0
	goto d
aK:
	switch g {
	case 0:
		aW = 19697544
		goto M
	case 1:
		goto aN
	default:
	}
	aT = C + g
	N = C
aO:
	bK = 127
	if uint32(aT) <= uint32(N) {
		aV = bK
		goto N
	}
	if N&3 == 0 {
		goto aP
	}
	aU = N
aQ:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -1 < cY {
		N = aU + 1
		goto aO
	}
aR:
	aV = 255
N:
	D = Fn3297(m, g, aV)
	a = m.M
	if D != 0 {
		goto aS
	}
	r = 0
	goto d
aN:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	bI = bH & 255
	if bH < 0 {
		goto aT
	}
	bJ = bI*24 + 19724404
aU:
	r = bJ
	goto d
aT:
	bJ = bI<<5 + 19723380
	goto aU
aP:
	O = N
aV:
	bL = O + 4
	if uint32(aT) < uint32(bL) {
		goto aW
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if cX&-2139062144 == 0 {
		O = bL
		goto aV
	}
	goto aR
aW:
	if O == aT {
		aV = bK
		goto N
	}
	aU = O
	goto aQ
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if bM&32 == 0 {
		goto aX
	}
	if bM&64 != 0 {
		goto aY
	}
	bN = 28
aZ:
	bO = D + bN
a0:
	if g == 0 {
		aW = D
		goto M
	}
	base.MemoryCopy(m, bO, C, g)
	r = D
	goto d
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bO = cZ
	goto a0
aY:
	bN = 20
	goto aZ
aa:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = b2
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+41))))
	if c6 != b2 {
		aq = h
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if c7 != aY {
		goto a1
	}
	b6 = h
a2:
	c8 = Fn3295(m, b6)
	a = m.M
	aq = c8
	goto l
a1:
	b3 = Fn3296(m, h, aY)
	a = m.M
	if b3 != 0 {
		b6 = b3
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto O
	}
	Fn2323(m, h)
	a = m.M
O:
	aq = 0
	goto l
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b7, b, b8, b9, W, ca, l, aC, aD, cb, d, cc, w, cd, ce int32
	var cf, cg, ch, aE, ci, aF, cj, ck, aG, cl, cm, t, cn, co, cp, cq int32
	var cr, x, cs, ct, cu, u, aH, cv, aI, cw, aJ, y, aK, aL, n, cx int32
	var cy, X, cz, o, aM, aN, cA, e, cB, z, cC, cD, cE, cF, cG, aO int32
	var cH, aP, cI, cJ, aQ, cK, cL, v, cM, A, cN, cO, cP, cQ, aR, aS int32
	var cR, Y, B, aT, aU, cS, cT, cU, cV, aV, Z, aW, aX, cW, aa, ab int32
	var cX, C, cY, cZ, c0, c1, aY, aZ, c2, ac, D, a0, a1, c3, c4, c5 int32
	var c6, a2, ad, a3, a4, c7, ae, af, c8, E, c9, da, db, dc, a5, a6 int32
	var dd, ag, F, a7, a8, de, df, a9, G, dg, dh, di, dj, ba, ah, bb int32
	var bc, dk, ai, i, aj, dl, dm, dn, bd, do, be, H, I, bf, bg, dp int32
	var dq, p, bh, bi, bj, ak, bk, bl, dr, al, ds, dt, J, bm, bn, du int32
	var dv, q, bo, bp, bq, am, br, bs, dw, an, dx, dy, K, bt, bu, bv int32
	var dz, dA, dB, dC, dD, dE, dF, f, L, bw, dG, dH, bx, ao, dI, dJ int32
	var dK, dL, by, ap, bz, bA, dM, aq, j, ar, dN, dO, dP, bB, dQ, bC int32
	var N, O, bD, bE, dR, dS, r, bF, bG, bH, as, bI, bJ, dT, at, dU int32
	var dV, P, bK, bL, bM, dW, dX, dY, dZ, d0, d1, g, Q, bN, d2, d3 int32
	var bO, au, d4, d5, d6, d7, bP, av, bQ, bR, d8, aw, k, ax, d9, ea int32
	var eb, bS, ec, bT, R, S, bU, bV, ed, ee, s, bW, bX, bY, ay, bZ int32
	var b0, ef, az, eg, eh, T, b1, b2, b3, ei, ej, ek, el, em, en, h int32
	var U, b4, eo, ep, V, b5, aA, b6, c int32
	_, _, _, _, _, _, _, _, _ = ch, cl, cq, cG, cK, cQ, c1, dc, ep
	aB = 0
	b7 = m.G0
	b = b7 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if l1 != 19619644 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = aB
a:
	m.G0 = b + 48
	return c
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	b9 = Fn2340(m, l1, b8, b+44)
	a = m.M
	if !(0 <= b9) {
		c = -1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W == 0 {
		ca = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, ca, 16867871)
		a = m.M
		c = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(aC) <= uint32(b) {
		t = W
		goto u
	}
	if uint32(b) < uint32(aC+-16384) {
		t = W
		goto u
	}
	aD = 16909265
	cb = m.G0
	d = cb - 112
	m.G0 = d
	cc = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(d) < uint32(cc) {
		goto P
	}
	w = l + 44
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd != 0 {
		aF = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	ce = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	cf = base.I32_div_s(ce-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	ch = Fn4459(m, l, cg, 16832682, d+16)
	a = m.M
	aE = -1
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + aE
	aF = aE
Q:
	m.G0 = d + 112
	if aF != 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = cm
u:
	cn = *(*int32)(unsafe.Add(a, uint32(t+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&1 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	cq = Fn4454(m, cp, 16962100, b)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if V != 0 {
		goto S
	}
	c = -1
	goto a
P:
	cj = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	ck = base.I32_div_s(cj-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	aG = d + 32
	cl = Fn9512(m, aG, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cr = m.G0
	x = cr - 16
	m.G0 = x
	cs = Fn1789(m, t, x+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ct == 0 {
		u = cs
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cu, 16788227)
	a = m.M
	u = -1
T:
	m.G0 = x + 16
	if u != -1 {
		goto U
	}
	aH = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if aI == aH {
		aJ = aH
		goto V
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = cw
V:
	if aJ != 0 {
		goto b
	}
U:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto g
	}
	Fn2323(m, y)
	a = m.M
g:
	n = -1
	cx = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	cy = Fn2340(m, l1, cx, b+44)
	a = m.M
	if cy < 0 {
		c = n
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X == 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, cz, 16867767)
		a = m.M
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(o+788)))
	if uint32(aM) <= uint32(b) {
		v = X
		goto v
	}
	if uint32(b) < uint32(aM+-16384) {
		v = X
		goto v
	}
	aN = 16909265
	cA = m.G0
	e = cA - 112
	m.G0 = e
	cB = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if uint32(e) < uint32(cB) {
		goto W
	}
	z = o + 44
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if cC != 0 {
		aP = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	cD = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	cE = base.I32_div_s(cD-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	cG = Fn4459(m, o, cF, 16832682, e+16)
	a = m.M
	aO = -1
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cH + aO
	aP = aO
X:
	m.G0 = e + 112
	if aP != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cL
v:
	cM = m.G0
	A = cM - 16
	m.G0 = A
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&1 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = Fn4454(m, cP, 16962100, A)
	a = m.M
	Y = -1
w:
	m.G0 = A + 16
	if Y != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	Fn2323(m, B)
	a = m.M
h:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	cT = Fn2340(m, l1, cS, b+44)
	a = m.M
	if cT < 0 {
		c = n
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cU != 0 {
		goto Z
	}
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, cV, 16867819)
	a = m.M
	c = n
	goto a
W:
	cI = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	cJ = base.I32_div_s(cI-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	aQ = e + 32
	cK = Fn9512(m, aQ, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aR = -1
	aS = Fn1791(m, v)
	a = m.M
	if aS != aR {
		goto aa
	}
	cR = Fn4469(m)
	a = m.M
	if cR != 0 {
		Y = aR
		goto w
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aS
	Y = 0
	goto w
Z:
	aV = 0
	Z = m.G0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+788)))
	if uint32(aX) <= uint32(Z) {
		aa = aV
		goto x
	}
	if uint32(Z) < uint32(aX+-16384) {
		aa = aV
		goto x
	}
	cW = Fn4010(m, aW, 16909265)
	a = m.M
	aa = base.B2i32(cW != 0)
x:
	m.G0 = Z
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cX = m.G0
	C = cX - 16
	m.G0 = C
	cY = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if cZ&1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	c0 = *(*int32)(unsafe.Add(a, _consts[2]))
	c1 = Fn4454(m, c0, 16962100, C)
	a = m.M
	ac = -1
y:
	m.G0 = C + 16
	if ac != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto i
	}
	Fn2323(m, D)
	a = m.M
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	c4 = Fn2340(m, l1, c3, b+44)
	a = m.M
	if c4 < 0 {
		c = n
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c5 != 0 {
		goto ac
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, c6, 16867711)
	a = m.M
	c = n
	goto a
ab:
	aY = -1
	aZ = Fn1791(m, ab)
	a = m.M
	if aZ != aY {
		goto ad
	}
	c2 = Fn4469(m)
	a = m.M
	if c2 != 0 {
		ac = aY
		goto y
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aZ
	ac = 0
	goto y
ac:
	a2 = 0
	ad = m.G0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+788)))
	if uint32(a4) <= uint32(ad) {
		ae = a2
		goto z
	}
	if uint32(ad) < uint32(a4+-16384) {
		ae = a2
		goto z
	}
	c7 = Fn4010(m, a3, 16909265)
	a = m.M
	ae = base.B2i32(c7 != 0)
z:
	m.G0 = ad
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c8 = m.G0
	E = c8 - 16
	m.G0 = E
	c9 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+87))))
	if da&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	dc = Fn4454(m, db, 16962100, E)
	a = m.M
	ag = -1
A:
	m.G0 = E + 16
	if ag != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto j
	}
	Fn2323(m, F)
	a = m.M
j:
	de = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = Fn614(m, df, l1, de)
	a = m.M
	switch a9 + 1 {
	case 0:
		c = a9
		goto a
	case 1:
		goto af
	default:
	}
	G = -1
	dg = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	dh = Fn2340(m, l1, dg, b+44)
	a = m.M
	if dh < 0 {
		c = G
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if di != 0 {
		goto ag
	}
	dj = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, dj, 16848408)
	a = m.M
	c = G
	goto a
ae:
	a5 = -1
	a6 = Fn1791(m, af)
	a = m.M
	if a6 != a5 {
		goto ah
	}
	dd = Fn4469(m)
	a = m.M
	if dd != 0 {
		ag = a5
		goto A
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a6
	ag = 0
	goto A
af:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+428)))
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn614(m, dH, l1, dG)
	a = m.M
	switch bx + 1 {
	case 0:
		c = bx
		goto a
	case 1:
		goto ai
	default:
	}
	ao = -1
	dI = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	dJ = Fn2340(m, l1, dI, b+44)
	a = m.M
	if dJ < 0 {
		c = ao
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dK != 0 {
		goto aj
	}
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, dL, 16936878)
	a = m.M
	c = ao
	goto a
ag:
	ba = 0
	ah = m.G0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+788)))
	if uint32(bc) <= uint32(ah) {
		ai = ba
		goto B
	}
	if uint32(ah) < uint32(bc+-16384) {
		ai = ba
		goto B
	}
	dk = Fn4010(m, bb, 16908507)
	a = m.M
	ai = base.B2i32(dk != 0)
B:
	m.G0 = ah
	if ai != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = b + 28
	dl = base.B2i32(i == 19619644)
	if i == 19619644 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if dm == 19646544 {
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, dn, 16835296)
	a = m.M
	H = -1
k:
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto l
	}
	Fn2323(m, I)
	a = m.M
l:
	dp = *(*int32)(unsafe.Add(a, uint32(l0+644)))
	dq = Fn2340(m, l1, dp, b+44)
	a = m.M
	if dq < 0 {
		c = G
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == 0 {
		goto ak
	}
	if p != 19619644 {
		goto al
	}
ak:
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
c:
	du = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	dv = Fn2340(m, l1, du, b+44)
	a = m.M
	if dv < 0 {
		c = G
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto am
	}
	if q != 19619644 {
		goto an
	}
am:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
d:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bv != 0 {
		goto ao
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dF, 16848371)
	a = m.M
	L = dE
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	bw = 0
	if L == bw {
		goto b
	}
	c = bw
	goto a
C:
	if dl != 0 {
		bd = 0
		*(*int32)(unsafe.Add(a, uint32(aj))) = bd
		H = bd
		goto k
	}
	do = Fn5198(m, l3, i)
	a = m.M
	if !(0 <= do) {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		H = -1
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = be + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(aj))) = i
	H = 0
	goto k
al:
	bj = 0
	ak = m.G0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+788)))
	if uint32(bl) <= uint32(ak) {
		al = bj
		goto E
	}
	if uint32(ak) < uint32(bl+-16384) {
		al = bj
		goto E
	}
	dr = Fn4010(m, bk, 16908507)
	a = m.M
	al = base.B2i32(dr != 0)
E:
	m.G0 = ak
	if al != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dt = Fn3831(m, l0, ds, b+24, l3)
	a = m.M
	if dt != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto c
	}
	Fn2323(m, J)
	a = m.M
	goto c
an:
	bq = 0
	am = m.G0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+788)))
	if uint32(bs) <= uint32(am) {
		an = bq
		goto F
	}
	if uint32(am) < uint32(bs+-16384) {
		an = bq
		goto F
	}
	dw = Fn4010(m, br, 16908507)
	a = m.M
	an = base.B2i32(dw != 0)
F:
	m.G0 = am
	if an != 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dy = Fn3831(m, l0, dx, b+20, l3)
	a = m.M
	if dy != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto d
	}
	Fn2323(m, K)
	a = m.M
	goto d
ao:
	f = Fn5197(m, l3, 32)
	a = m.M
	if f == 0 {
		L = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dD
	*(*int32)(unsafe.Add(a, uint32(f+24))) = dC
	*(*int32)(unsafe.Add(a, uint32(f+20))) = dB
	*(*int32)(unsafe.Add(a, uint32(f+16))) = u
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dA
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dz
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bv
	L = f
	goto D
ai:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn614(m, d3, l1, d2)
	a = m.M
	switch bO + 1 {
	case 0:
		c = bO
		goto a
	case 1:
		goto aq
	default:
	}
	au = -1
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	d5 = Fn2340(m, l1, d4, b+44)
	a = m.M
	if d5 < 0 {
		c = au
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d6 != 0 {
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, d7, 16901395)
	a = m.M
	c = au
	goto a
aj:
	by = 0
	ap = m.G0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+788)))
	if uint32(bA) <= uint32(ap) {
		aq = by
		goto G
	}
	if uint32(ap) < uint32(bA+-16384) {
		aq = by
		goto G
	}
	dM = Fn4010(m, bz, 16910384)
	a = m.M
	aq = base.B2i32(dM != 0)
G:
	m.G0 = ap
	if aq != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = b + 28
	dN = base.B2i32(j == 19619644)
	if j == 19619644 {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dO == 19646544 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, dP, 16835296)
	a = m.M
	N = -1
o:
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto p
	}
	Fn2323(m, O)
	a = m.M
p:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	dS = Fn2340(m, l1, dR, b+44)
	a = m.M
	if dS < 0 {
		c = ao
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto as
	}
	if r != 19619644 {
		goto at
	}
as:
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto q
	}
	Fn2323(m, r)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
e:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bM != 0 {
		goto au
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d1, 16936839)
	a = m.M
	Q = d0
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	bN = 0
	if Q == bN {
		goto b
	}
	c = bN
	goto a
H:
	if dN != 0 {
		bB = 0
		*(*int32)(unsafe.Add(a, uint32(ar))) = bB
		N = bB
		goto o
	}
	dQ = Fn5198(m, l3, j)
	a = m.M
	if !(0 <= dQ) {
		*(*int32)(unsafe.Add(a, uint32(ar))) = 0
		N = -1
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	N = 0
	goto o
at:
	bH = 0
	as = m.G0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+788)))
	if uint32(bJ) <= uint32(as) {
		at = bH
		goto J
	}
	if uint32(as) < uint32(bJ+-16384) {
		at = bH
		goto J
	}
	dT = Fn4010(m, bI, 16910384)
	a = m.M
	at = base.B2i32(dT != 0)
J:
	m.G0 = as
	if at != 0 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dV = Fn3831(m, l0, dU, b+24, l3)
	a = m.M
	if dV != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto e
	}
	Fn2323(m, P)
	a = m.M
	goto e
au:
	g = Fn5197(m, l3, 32)
	a = m.M
	if g == 0 {
		Q = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dZ
	*(*int32)(unsafe.Add(a, uint32(g+24))) = dY
	*(*int32)(unsafe.Add(a, uint32(g+20))) = dX
	*(*int32)(unsafe.Add(a, uint32(g+16))) = u
	*(*int32)(unsafe.Add(a, uint32(g+8))) = dW
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bM
	Q = g
	goto I
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	eo = *(*int32)(unsafe.Add(a, _consts[15]))
	ep = Fn4454(m, eo, 16959201, b+16)
	a = m.M
	goto b
ar:
	bP = 0
	av = m.G0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+788)))
	if uint32(bR) <= uint32(av) {
		aw = bP
		goto K
	}
	if uint32(av) < uint32(bR+-16384) {
		aw = bP
		goto K
	}
	d8 = Fn4010(m, bQ, 16910117)
	a = m.M
	aw = base.B2i32(d8 != 0)
K:
	m.G0 = av
	if aw != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ax = b + 28
	d9 = base.B2i32(k == 19619644)
	if k == 19619644 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ea == 19646544 {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, eb, 16835296)
	a = m.M
	R = -1
r:
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto s
	}
	Fn2323(m, S)
	a = m.M
s:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	ee = Fn2340(m, l1, ed, b+44)
	a = m.M
	if ee < 0 {
		c = au
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto aw
	}
	if s != 19619644 {
		goto ax
	}
aw:
	if s == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto t
	}
	Fn2323(m, s)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+36))
	el = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b3 != 0 {
		goto ay
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, en, 16901353)
	a = m.M
	U = em
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	b4 = 0
	if U == b4 {
		goto b
	}
	c = b4
	goto a
L:
	if d9 != 0 {
		bS = 0
		*(*int32)(unsafe.Add(a, uint32(ax))) = bS
		R = bS
		goto r
	}
	ec = Fn5198(m, l3, k)
	a = m.M
	if !(0 <= ec) {
		*(*int32)(unsafe.Add(a, uint32(ax))) = 0
		R = -1
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(ax))) = k
	R = 0
	goto r
ax:
	bY = 0
	ay = m.G0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+788)))
	if uint32(b0) <= uint32(ay) {
		az = bY
		goto N
	}
	if uint32(ay) < uint32(b0+-16384) {
		az = bY
		goto N
	}
	ef = Fn4010(m, bZ, 16910117)
	a = m.M
	az = base.B2i32(ef != 0)
N:
	m.G0 = ay
	if az != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = Fn3831(m, l0, eg, b+24, l3)
	a = m.M
	if eh != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto f
	}
	Fn2323(m, T)
	a = m.M
	goto f
ay:
	h = Fn5197(m, l3, 32)
	a = m.M
	if h == 0 {
		U = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = el
	*(*int32)(unsafe.Add(a, uint32(h+24))) = ek
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ej
	*(*int32)(unsafe.Add(a, uint32(h+16))) = u
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ei
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b3
	U = h
	goto M
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		c = -1
		goto a
	}
	aA = -1
	b6 = b5 + aA
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		c = aA
		goto a
	}
	Fn2323(m, V)
	a = m.M
	c = aA
	goto a
}
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ai, bB, b, o, g, y, h, v, aj, ak, bC, bD, al, bE, am, f int32
	var s, Q, bF, bG, an, p, ao, ap, aq, bH, bI, z, ar, as, i, at int32
	var A, bJ, au, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, R, av int32
	var B, aw, bV, bW, bX, ax, bY, bZ, ay, az, aA, b0, b1, C, aB, aC int32
	var j, aD, D, b2, aE, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var S, aF, E, aG, ce, cf, cg, aH, ch, ci, T, aI, cj, ck, aJ, cl int32
	var d, cm, U, cn, co, q, aK, aL, cp, cq, V, t, aM, aN, cr, cs int32
	var aO, aP, ct, cu, w, cv, aQ, cw, aR, cx, F, aS, aT, k, aU, G int32
	var cy, aV, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, W, aW, H int32
	var aX, cK, cL, cM, aY, X, cN, cO, aZ, cP, cQ, Y, Z, a0, cR, cS int32
	var aa, a1, cT, e, cU, ab, cV, cW, r, a2, a3, cX, cY, ac, u, a4 int32
	var a5, cZ, c0, a6, a7, c1, c2, x, c3, a8, c4, a9, c5, I, ba, bb int32
	var l, bc, J, c6, bd, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var ad, be, K, bf, di, dj, dk, bg, ae, dl, dm, bh, dn, bi, L, do int32
	var bj, dp, dq, dr, ds, bk, dt, du, dv, bl, dw, dx, bm, af, bn, bo int32
	var bp, bq, br, dy, N, bs, bt, n, bu, O, dz, bv, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, ag, bw, P, bx, dL, dM, dN, by, ah int32
	var dO, dP, c, bz, bA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bI, bL, bO, bR, bU, bX, b1, b4, b7, ca, cd, cg, cn, cp, cr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ct, cv, cA, cD, cG, cJ, cM, cQ, cV, cX, cZ, c1, c3, c8, db, de
	_, _, _, _, _, _, _, _, _, _ = dh, dk, du, dv, dy, dB, dE, dH, dK, dN
	ai = 0
	bB = m.G0
	b = bB - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 96
	o = ai
	g = ai
	y = -1
	h = l3
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v + -40 {
	case 0:
		goto t
	case 1:
		goto u
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto f
	case 18:
		goto v
	case 19:
		goto w
	default:
	}
	if v == 0 {
		goto x
	}
	if v != 124 {
		goto f
	}
	if o != 0 {
		goto y
	}
	aj = g
z:
	y = aj
	h = h + 1
	goto b
g:
	o = bz
	g = g + bA
	h = h + 1
	goto b
a:
	m.G0 = b + 560
	return c
h:
	bm = *(*int32)(unsafe.Add(a, _consts[15]))
	if s != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	if l2 < p {
		goto B
	}
	af = g
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	if af == 1 {
		goto D
	}
	bn = 16835006
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bn
	if f != 0 {
		goto F
	}
	bo = 17038680
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	if f != 0 {
		goto H
	}
	bp = 16855972
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if l2 < p {
		goto J
	}
	bq = 16784529
K:
	if p == g {
		goto L
	}
	br = bq
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	dy = Fn4454(m, bm, 17010491, b)
	a = m.M
N:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N < 1 {
		goto i
	}
	bs = N & 3
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(N) < 4 {
		bw = 0
		goto O
	}
	n = bt
	bu = 0
P:
	O = 0
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = 4
	dA = *(*int32)(unsafe.Add(a, uint32(n+bv)))
	dB = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, O, dz)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dE = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, O, dC)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(n+20)))
	dH = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, O, dF)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(n+24)))
	dJ = *(*int32)(unsafe.Add(a, uint32(n+28)))
	dK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	ag = bu + bv
	if N&2147483644 != ag {
		n = n + 32
		bu = ag
		goto P
	}
	if bs == 0 {
		goto i
	}
	bw = ag
O:
	P = bt + bw<<3
	bx = bs
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(P)))
	dM = *(*int32)(unsafe.Add(a, uint32(P+4)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, 0, dL)
	a = m.M
	by = bx + -1
	if by != 0 {
		P = P + 8
		bx = by
		goto Q
	}
i:
	ah = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dO == ah {
		c = ah
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, dP)
	a = m.M
	c = ah
	goto a
c:
	bl = 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dw == 0 {
		c = bl
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, dx)
	a = m.M
	c = bl
	goto a
j:
	if L == 124 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	bk = 0
	dt = *(*int32)(unsafe.Add(a, _consts[14]))
	du = Fn4454(m, dt, 16830575, b+32)
	a = m.M
	dv = Fn4607(m, bk, b+84)
	a = m.M
	c = bk
	goto a
R:
	dr = *(*int32)(unsafe.Add(a, _consts[17]))
	ds = Fn9480(m, dr)
	a = m.M
	Fn5228(m, ds, 1, 16868174, 16800311, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dp = *(*int32)(unsafe.Add(a, _consts[17]))
	dq = Fn9480(m, dp)
	a = m.M
	Fn5228(m, dq, 1, 16868174, 16800282, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if o != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l3
	if g < 9 {
		an = b + 96
		goto l
	}
	if 268435455 < uint32(g) {
		goto T
	}
	Q = Fn2579(m, g<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	if Q != 0 {
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1228(m, bF)
	a = m.M
	c = 0
	goto a
m:
	f = 0
	s = am
	goto k
x:
	am = 0
	goto m
w:
	am = h + 1
	goto m
v:
	f = h + 1
	s = 0
	goto k
f:
	if o != 0 {
		h = h + 1
		goto b
	}
	al = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[18]))))
	bz = al
	bA = base.B2i32(v != 101) & base.B2i32(bE&3 != al)
	goto g
u:
	if o == 0 {
		goto S
	}
	o = o + -1
	h = h + 1
	goto b
t:
	ak = o + 1
	if 29 < ak {
		goto V
	}
	bz = ak
	bA = base.B2i32(o == 0)
	goto g
y:
	aj = y
	goto z
V:
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	bD = Fn9480(m, bC)
	a = m.M
	Fn5228(m, bD, 1, 16868174, 16877496, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if y < 0 {
		goto W
	}
	p = y
X:
	if l5 == 0 {
		goto Y
	}
	if g != 0 {
		goto Z
	}
	if l0 != 0 {
		goto aa
	}
	c = 1
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	an = Q
	goto l
W:
	p = g
	goto X
Y:
	cQ = base.B2i32(l2 < p)
	if l2 < p {
		goto h
	}
	if g < l2 {
		goto h
	}
	if l2 < 1 {
		bi = l3
		goto n
	}
	Y = l1
	Z = 0
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+556))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cR != 124 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = a0 + 1
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn4605(m, cS, b+556, l4, b+160, b+288, 256, b+84)
	a = m.M
	if aa == 0 {
		goto ad
	}
	a1 = Z + 1
	cT = m.G0
	e = cT - 576
	m.G0 = e
	cU = Fn4469(m)
	a = m.M
	if cU != 0 {
		goto ae
	}
	if s != 0 {
		a8 = s
		goto af
	}
	if f != 0 {
		goto ag
	}
	r = e + 64
ah:
	a2 = e + 576
	a3 = a2 - r
	if a1 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a1
	cX = Fn5146(m, r, a3, 16914678, e+32)
	a = m.M
	cY = Fn9540(m, r)
	a = m.M
	ac = 0
	u = r + cY
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+160+ac)))
	if a4 < 1 {
		x = u
		goto d
	}
	a5 = u - (e + 64)
	if 219 < a5 {
		x = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4 + -1
	cZ = Fn5146(m, u, 512-a5, 16933700, e+16)
	a = m.M
	c0 = Fn9540(m, u)
	a = m.M
	a6 = u + c0
	a7 = ac + 4
	if a7 != 128 {
		ac = a7
		u = a6
		goto aj
	}
	x = a6
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	c3 = Fn5146(m, x, a2-x, 16823234, e)
	a = m.M
	a8 = e + 64
af:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c4 == 40 {
		goto ak
	}
	a9 = 19583208
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn4467(m, c5, a8)
	a = m.M
ae:
	m.G0 = e + 576
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I < 1 {
		goto o
	}
	ba = I & 3
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(I) < 4 {
		be = 0
		goto am
	}
	l = bb
	bc = 0
an:
	J = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(l+bd)))
	c8 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, J, c6)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	da = *(*int32)(unsafe.Add(a, uint32(l+12)))
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, J, c9)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(l+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(l+20)))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, J, dc)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l+24)))
	dg = *(*int32)(unsafe.Add(a, uint32(l+28)))
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, J, df)
	a = m.M
	ad = bc + bd
	if I&2147483644 != ad {
		l = l + 32
		bc = ad
		goto an
	}
	if ba == 0 {
		goto o
	}
	be = ad
am:
	K = bb + be<<3
	bf = ba
ao:
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	dj = *(*int32)(unsafe.Add(a, uint32(K+4)))
	dk = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, 0, di)
	a = m.M
	bg = bf + -1
	if bg != 0 {
		K = K + 8
		bf = bg
		goto ao
	}
o:
	ae = 0
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl == ae {
		c = ae
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, dm)
	a = m.M
	c = ae
	goto a
Z:
	if p != 1 {
		goto p
	}
	if g != 1 {
		goto p
	}
	if l0 != 0 {
		goto ap
	}
	if f != 0 {
		goto aq
	}
	ay = 16855972
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	if f != 0 {
		goto as
	}
	az = 17038680
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	b1 = Fn4454(m, b0, 16789051, b+64)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C < 1 {
		goto q
	}
	aB = C & 3
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(C) < 4 {
		aF = 0
		goto au
	}
	j = aC
	aD = 0
av:
	D = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(j+aE)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, D, b2)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	b7 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, D, b5)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, D, b8)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(j+24)))
	cc = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, D, cb)
	a = m.M
	S = aD + aE
	if C&2147483644 != S {
		j = j + 32
		aD = S
		goto av
	}
	if aB == 0 {
		goto q
	}
	aF = S
au:
	E = aC + aF<<3
	aG = aB
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, 0, ce)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		E = E + 8
		aG = aH
		goto aw
	}
q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ch == 0 {
		c = aA
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, ci)
	a = m.M
	c = aA
	goto a
aa:
	if f != 0 {
		goto ax
	}
	ao = 16855972
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	if f != 0 {
		goto az
	}
	ap = 17038680
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = 0
	bH = *(*int32)(unsafe.Add(a, _consts[15]))
	bI = Fn4454(m, bH, 16803122, b+48)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z < 1 {
		goto r
	}
	ar = z & 3
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(z) < 4 {
		av = 0
		goto aB
	}
	i = as
	at = 0
aC:
	A = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	au = 4
	bK = *(*int32)(unsafe.Add(a, uint32(i+au)))
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, A, bJ)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, A, bM)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, A, bP)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, A, bS)
	a = m.M
	R = at + au
	if z&2147483644 != R {
		i = i + 32
		at = R
		goto aC
	}
	if ar == 0 {
		goto r
	}
	av = R
aB:
	B = as + av<<3
	aw = ar
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	bW = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bX = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, 0, bV)
	a = m.M
	ax = aw + -1
	if ax != 0 {
		B = B + 8
		aw = ax
		goto aD
	}
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bY == 0 {
		c = aq
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, bZ)
	a = m.M
	c = aq
	goto a
ax:
	ao = f
	goto ay
az:
	ap = 17021373
	goto aA
p:
	aZ = 0
	cP = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, cP, 16818358)
	a = m.M
	if g < 9 {
		c = aZ
		goto a
	}
	Fn2582(m, an)
	a = m.M
	c = aZ
	goto a
ap:
	T = Fn4605(m, l0, b+556, l4, b+160, b+288, 256, b+84)
	a = m.M
	if T != 0 {
		goto aE
	}
	aI = 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cj == 0 {
		c = aI
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, ck)
	a = m.M
	c = aI
	goto a
aq:
	ay = f
	goto ar
as:
	az = 17021373
	goto at
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cl = m.G0
	d = cl - 576
	m.G0 = d
	cm = Fn4469(m)
	a = m.M
	if cm != 0 {
		goto aF
	}
	if s != 0 {
		aQ = s
		goto aG
	}
	if f != 0 {
		goto aH
	}
	q = d + 64
aI:
	aK = d + 576
	aL = aK - q
	if aJ == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aJ
	cp = Fn5146(m, q, aL, 16914678, d+32)
	a = m.M
	cq = Fn9540(m, q)
	a = m.M
	V = 0
	t = q + cq
aK:
	aM = *(*int32)(unsafe.Add(a, uint32(b+160|4+V)))
	if aM < 1 {
		w = t
		goto e
	}
	aN = t - (d + 64)
	if 219 < aN {
		w = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM + -1
	cr = Fn5146(m, t, 512-aN, 16933700, d+16)
	a = m.M
	cs = Fn9540(m, t)
	a = m.M
	aO = t + cs
	aP = V + 4
	if aP != 128 {
		V = aP
		t = aO
		goto aK
	}
	w = aO
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	cv = Fn5146(m, w, aK-w, 16823234, d)
	a = m.M
	aQ = d + 64
aG:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cw == 40 {
		goto aL
	}
	aR = 19583208
aM:
	cx = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn4467(m, cx, aQ)
	a = m.M
aF:
	m.G0 = d + 576
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F < 1 {
		goto s
	}
	aS = F & 3
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(F) < 4 {
		aW = 0
		goto aN
	}
	k = aT
	aU = 0
aO:
	G = 0
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = 4
	cz = *(*int32)(unsafe.Add(a, uint32(k+aV)))
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, G, cy)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cD = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, G, cB)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cF = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cG = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, G, cE)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(k+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(k+28)))
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, G, cH)
	a = m.M
	W = aU + aV
	if F&2147483644 != W {
		k = k + 32
		aU = W
		goto aO
	}
	if aS == 0 {
		goto s
	}
	aW = W
aN:
	H = aT + aW<<3
	aX = aS
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	cL = *(*int32)(unsafe.Add(a, uint32(H+4)))
	cM = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, 0, cK)
	a = m.M
	aY = aX + -1
	if aY != 0 {
		H = H + 8
		aX = aY
		goto aP
	}
s:
	X = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cN == X {
		c = X
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2582(m, cO)
	a = m.M
	c = X
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	U = d + 64
	cn = Fn5146(m, U, 512, 17032480, d+48)
	a = m.M
	co = Fn9540(m, U)
	a = m.M
	q = U + co
	goto aI
aJ:
	ct = Fn5146(m, q, aL, 16789738, 0)
	a = m.M
	cu = Fn9540(m, q)
	a = m.M
	w = q + cu
	goto e
aL:
	aR = 19583628
	goto aM
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if L == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[18])))
	if do&3 != 0 {
		goto c
	}
	bj = L + -40
	if 19 < uint32(bj) {
		goto j
	}
	if int32(1)<<(uint(bj)%32)&786433 == 0 {
		goto j
	}
	goto c
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+556))
	bi = dn
	goto n
ad:
	bh = Z + 1
	if l2 != bh {
		Y = Y + 4
		Z = bh
		goto ab
	}
	goto aQ
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	ab = e + 64
	cV = Fn5146(m, ab, 512, 17032480, e+48)
	a = m.M
	cW = Fn9540(m, ab)
	a = m.M
	r = ab + cW
	goto ah
ai:
	c1 = Fn5146(m, r, a3, 16789738, 0)
	a = m.M
	c2 = Fn9540(m, r)
	a = m.M
	x = r + c2
	goto d
ak:
	a9 = 19583628
	goto al
A:
	Fn4467(m, bm, s)
	a = m.M
	goto N
B:
	af = p
	goto C
D:
	bn = 17038680
	goto E
F:
	bo = 17021373
	goto G
H:
	bp = f
	goto I
J:
	bq = 16785802
	goto K
L:
	br = 16779807
	goto M
}
func Fn5516(m *base.Module, l0 int32) int32 {
	a := m.M
	var aR, b, c, aS, L, o, y, p, e, z, N, O, aT, aU, P, Q int32
	var q, aV, aW, R, r, aX, aY, A, S, aZ, a0, a1, B, T, a2, a3 int32
	var a4, a5, f, g, U, V, C, D, W, s, X, t, Y, Z, a6, aa int32
	var a7, a8, a9, ab, ac, k, ba, bb, bc, ad, bd, be, bf, bg, bh, bi int32
	var ae, bj, bk, bl, bm, bn, bo, af, ag, ah, bp, bq, br, h, bs, bt int32
	var ai, aj, bu, bv, ak, d, bw, bx, by, bz, bA, bB, bC, al, am, bD int32
	var an, bE, bF, bG, bH, ao, bI, bJ, ap, bK, aq, ar, bL, E, l, F int32
	var bM, as, at, u, au, av, i, aw, ax, v, ay, bN, G, az, aA, bO int32
	var bP, bQ, bR, aB, bS, bT, bU, H, aC, aD, bV, bW, aE, bX, aF, bY int32
	var aG, bZ, I, n, J, b0, aH, aI, w, aJ, aK, j, aL, aM, x, aN int32
	var b1, b2, aO, b3, b4, K int32
	var aP, aQ, b5, b6, b7, b8 int64
	_, _, _, _, _, _, _, _, _ = bc, bd, bf, bn, br, bC, bI, bT, b3
	aR = m.G0
	b = aR - 192
	m.G0 = b
	c = l0 + 72
	aS = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aS)
	L = l0 + 4
	o = l0 + 64
	y = l0 + 74
	p = l0 + 80
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto v
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		goto w
	}
	O = l0 + 65
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aU = aT | 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aU)
	K = 0
n:
	m.G0 = b + 192
	return K
a:
	b4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b4)
	K = 1
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	b3 = Fn4454(m, ad, 16783658, b+32)
	a = m.M
	goto a
d:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bv == 3 {
		goto y
	}
	ak = 8
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + ak
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+65))))
	if bw&2 == 0 {
		aO = d
		goto o
	}
	switch d + -64 {
	case 0, 8, 9, 39:
		goto A
	default:
	}
p:
	switch d {
	case 0, 56, 83, 86, 87, 92, 93, 94, 96, 97, 98, 99, 102:
		goto c
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 84, 88, 89, 90, 91:
		al = 0
		goto B
	}
	al = 1
B:
	am = (d + -5) & 65535
	if 105 < uint32(am) {
		an = 0
		goto C
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[19]))))
	an = bD
C:
	switch an + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
c:
	switch d + -5 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 83, 84, 85, 86:
		ay = 0
		goto F
	default:
	case 80, 104:
		goto e
	}
	ay = 1
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(d)>>3)&8188+44)))
	if int32(uint32(bN)>>(uint(d)%32))&1 == 0 {
		goto e
	}
	if ay == 0 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if G != 0 {
		goto H
	}
	az = 17038680
I:
	if G != 0 {
		goto J
	}
	aA = 17038680
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[20])))
	bQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 110 < uint32(d) {
		aB = 16977978
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[21])))
	aB = bR
L:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	bT = Fn4454(m, bQ, 16802518, b+48)
	a = m.M
	goto a
M:
	aj = l0 + 80
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(aj))))
	*(*int64)(unsafe.Add(a, uint32(aj))) = b8
	goto d
N:
	ai = l0 + 80
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(ai))))
	*(*int64)(unsafe.Add(a, uint32(ai))) = b7
	goto d
v:
	r = e + 4
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	switch aX {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(A)
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(S)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+A)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	f = S
	g = A
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		goto R
	}
	V = f & 65535
	if uint32(V+-5) < 79 {
		goto g
	}
	switch V {
	case 0, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 107, 108:
		goto g
	case 1:
		W = 88
		goto r
	case 2:
		s = 89
		goto h
	case 3:
		C = 90
		goto s
	case 4:
		D = 91
		goto t
	default:
	}
S:
	a7 = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a7)
	if g&1 == 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 == 3 {
		goto U
	}
	ab = 8
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + ab
	goto b
w:
	P = N + -1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(P)
	Q = 3
	q = L + P&255<<(uint(Q)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aW == Q {
		goto W
	}
	R = 8
X:
	*(*int32)(unsafe.Add(a, uint32(q))) = aV + R
	goto b
W:
	R = 16
	goto X
Q:
	b5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	f = a4
	g = a5
	goto q
P:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	B = 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(B)
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(T)
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+B)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	f = T
	g = B
	goto q
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if bg != 0 {
		goto Z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if bi == 3 {
		goto aa
	}
	ae = 8
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + ae
	goto b
ac:
	if g&1 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g & 65535
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	bf = Fn4454(m, be, 16782385, b+176)
	a = m.M
	goto a
f:
	if g&4 == 0 {
		goto d
	}
	Y = 65535
	Z = (t&Y + -5) & Y
	if 105 < uint32(Z) {
		aa = 0
		goto ae
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[19]))))
	aa = a6
ae:
	switch aa + -3 {
	default:
		goto d
	case 1:
		goto N
	case 2:
		goto M
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	X = f & 65535
	if uint32(X+-92) < 3 {
		goto Y
	}
	if X == 0 {
		goto ac
	}
	t = f
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	t = s
	goto f
r:
	s = W
	goto h
t:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	t = D
	goto f
s:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	t = C
	goto f
R:
	switch f & 65535 {
	case 0, 84, 85, 86, 87, 92, 94, 100, 101, 102, 103, 104, 105, 106, 109, 110:
		goto g
	case 1:
		W = 84
		goto r
	case 2:
		s = 85
		goto h
	case 3:
		C = 86
		goto s
	case 4:
		D = 87
		goto t
	default:
		goto S
	}
T:
	ac = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[20])))
	k = f & 65535
	if 110 < uint32(k) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	ba = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	bc = Fn4454(m, bb, 17008072, b)
	a = m.M
	goto a
U:
	ab = 16
	goto V
af:
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if k != 65535 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
	bd = Fn4454(m, ad, 17004149, b+16)
	a = m.M
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bj != 1 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if bk != 3 {
		goto i
	}
	if g&2 != 0 {
		goto i
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	bn = Fn4454(m, bm, 16936140, bl)
	a = m.M
	goto a
aa:
	ae = 16
	goto ab
i:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	af = bo + 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(af)
	ag = af & 255
	if !(uint32(ag) < 5) {
		ah = f & 65535
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
		bp = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[21])))
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
		bq = *(*int32)(unsafe.Add(a, _consts[14]))
		br = Fn4454(m, bq, 16802382, b+160)
		a = m.M
		goto a
	}
	h = L + ag<<3
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch bt + -92 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
	default:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 1
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 3
	goto b
y:
	ak = 16
	goto z
o:
	K = base.B2i32(aO&65535 != 0)
	goto n
A:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+74))))
	if bx&2 != 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if bz != 3 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	bC = Fn4454(m, bB, 16974035, b+144)
	a = m.M
	goto a
u:
	if al == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, _consts[14]))
	if 110 < uint32(d) {
		ao = 16977978
		goto aj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[21])))
	ao = bH
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	bI = Fn4454(m, bG, 16833618, b+112)
	a = m.M
	goto a
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if bF != 0 {
		goto c
	}
	goto u
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if bE == 0 {
		goto u
	}
	goto c
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bJ != 3 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if 110 < uint32(d) {
		aq = 16977978
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[21])))
	aq = bK
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = b + 128
	bL = m.G0
	E = bL - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ar
	l = Fn3324(m, 16927271, ar)
	a = m.M
	if l != 0 {
		goto al
	}
	v = -1
j:
	m.G0 = E + 16
	if v < 0 {
		goto a
	}
	goto c
al:
	F = 0
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
	if ap != 0 {
		goto am
	}
	as = bM
an:
	at = 0
	u = Fn3700(m, l, as, 1, at, at)
	a = m.M
	if u != 0 {
		goto ao
	}
	i = -1
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		v = i
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		v = i
		goto j
	}
	Fn2323(m, l)
	a = m.M
	v = i
	goto j
ao:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		i = F
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		i = F
		goto k
	}
	Fn2323(m, u)
	a = m.M
	i = F
	goto k
am:
	as = ap
	goto an
e:
	aN = l0 + int32(uint32(d)>>3)&8188 + 44
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = int32(int64(b1) | int64(int32(1)<<(uint(d)%32)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
	aO = b2
	goto o
G:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bU != 3 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if H != 0 {
		goto ap
	}
	aC = 17038680
aq:
	if H != 0 {
		goto ar
	}
	aD = 17038680
as:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV<<2)+uint32(_consts[20])))
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	if 110 < uint32(d) {
		aF = 16977978
		goto at
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[21])))
	aF = bX
at:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	aG = b + 80
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	n = Fn3324(m, 16998486, aG)
	a = m.M
	if n != 0 {
		goto au
	}
	x = -1
l:
	m.G0 = I + 16
	if x < 0 {
		goto a
	}
	goto e
H:
	az = 17032561
	goto I
J:
	aA = G
	goto K
ap:
	aC = 17032561
	goto aq
ar:
	aD = H
	goto as
au:
	J = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	if aE != 0 {
		goto av
	}
	aH = b0
aw:
	aI = 0
	w = Fn3700(m, n, aH, 0, aI, aI)
	a = m.M
	if w != 0 {
		goto ax
	}
	j = -1
m:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		x = j
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		x = j
		goto l
	}
	Fn2323(m, n)
	a = m.M
	x = j
	goto l
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		j = J
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		j = J
		goto m
	}
	Fn2323(m, w)
	a = m.M
	j = J
	goto m
av:
	aH = aE
	goto aw
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dh, q, aa, P, di, aC, aD, u, dj, aE, aF, Q, dk, aG, aH, v int32
	var dl, aI, aJ, R, dm, aK, aL, w, dn, aM, aN, S, do, aO, aP, x int32
	var dp, aQ, aR, dq, y, dr, ds, dt, du, dv, aS, aT, dw, dx, aU, dy int32
	var z, dz, aV, aW, T, dA, aX, aY, aZ, an, dB, d, ab, dC, dD, dE int32
	var k, dF, a0, a1, a2, a3, dG, dH, a4, dI, A, dJ, a5, a6, U, dK int32
	var a7, a8, a9, ba, dL, dM, bb, dN, B, dO, bc, bd, be, bf, dP, dQ int32
	var bg, dR, C, dS, bh, bi, D, dT, bj, ao, ap, bk, E, dU, bl, bm int32
	var V, dV, bn, bo, i, bp, ac, ad, dW, dX, W, dY, bq, aq, br, dZ int32
	var bs, bt, r, d0, bu, bv, bw, d1, X, d2, bx, by, Y, d3, bz, bA int32
	var ar, l, d4, as, bB, bC, bD, bE, bF, bG, f, d5, bH, bI, at, d6 int32
	var ae, n, af, d7, bJ, bK, bL, au, bM, av, bN, bO, bP, g, d8, bQ int32
	var bR, d9, bS, bT, bU, bV, ea, eb, bW, ec, F, ed, bX, bY, ee, e int32
	var bZ, b0, ef, eg, b1, eh, ei, ej, b2, ek, b3, b4, j, el, b5, b6 int32
	var Z, em, b7, b8, en, eo, G, ep, b9, ca, H, eq, cb, cc, er, cd int32
	var ce, cf, es, ag, et, eu, h, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, aw, b, ev, cq, cr, c, I, ew, cs, ct, cu, ex, cv, ey, cw int32
	var ez, ax, cx, cy, o, cz, cA, ay, cB, cC, cD, cE, cF, J, K, eA int32
	var cG, cH, cI, eB, cJ, cK, ah, ai, eC, eD, cL, s, cM, cN, cO, cP int32
	var az, cQ, eE, cR, eF, L, eG, cS, cT, eH, aj, ak, eI, eJ, cU, p int32
	var cV, cW, cX, cY, cZ, aA, c0, eK, c1, eL, N, eM, c2, c3, c4, c5 int32
	var al, am, eN, eO, c6, t, c7, c8, c9, da, aB, db, eP, dc, eQ, O int32
	var eR, dd, de, df, eS int32
	var dg int64
	_, _, _ = dv, dT, dY
	dh = m.G0
	q = dh - 16
	m.G0 = q
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = Fn3310(m, 16871160)
	a = m.M
	if P != 0 {
		goto ab
	}
	u = 0
ac:
	if u == 0 {
		goto a
	}
	dj = Fn2031(m, l2, 16942427, u)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	if dj < 0 {
		goto a
	}
	Q = Fn3310(m, 16871199)
	a = m.M
	if Q != 0 {
		goto ad
	}
	v = 0
ae:
	if v == 0 {
		goto a
	}
	dl = Fn2031(m, l2, 16942443, v)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto p
	}
	Fn2323(m, v)
	a = m.M
p:
	if dl < 0 {
		goto a
	}
	R = Fn3310(m, 16871210)
	a = m.M
	if R != 0 {
		goto af
	}
	w = 0
ag:
	if w == 0 {
		goto a
	}
	dn = Fn2031(m, l2, 16942458, w)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto q
	}
	Fn2323(m, w)
	a = m.M
q:
	if dn < 0 {
		goto a
	}
	S = Fn3310(m, 16871295)
	a = m.M
	if S != 0 {
		goto ah
	}
	x = 0
ai:
	if x == 0 {
		goto a
	}
	dp = Fn2031(m, l2, 16942514, x)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto r
	}
	Fn2323(m, x)
	a = m.M
r:
	if dp < 0 {
		goto a
	}
	dq = m.G0
	y = dq - 16
	m.G0 = y
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dr != 0 {
		goto aj
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(ds)
	dt = Fn51(m)
	a = m.M
	du = Fn4637(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(y))) = 16982795
	dv = Fn5146(m, 19947808, 300, 16823383, y)
	a = m.M
aj:
	m.G0 = y + 16
	aS = 19947808
	aT = Fn9540(m, aS)
	a = m.M
	if -1 < aT {
		goto ak
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dx, 16876201)
	a = m.M
	z = dw
al:
	if z == 0 {
		goto a
	}
	dz = Fn2031(m, l2, 16863041, z)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto s
	}
	Fn2323(m, z)
	a = m.M
s:
	if dz < 0 {
		goto a
	}
	T = Fn1784(m, 51315440)
	a = m.M
	if T == 0 {
		goto a
	}
	dA = Fn2031(m, l2, 16862925, T)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	if aY != 0 {
		goto t
	}
	Fn2323(m, T)
	a = m.M
t:
	if dA < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16939955
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16982789
	*(*int32)(unsafe.Add(a, uint32(q))) = 16863807
	aZ = 17003261
	an = 0
	dB = m.G0
	d = dB - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	ab = Fn5126(m, aZ, an)
	a = m.M
	if ab < an {
		k = an
		goto i
	}
	if ab != 0 {
		goto am
	}
	k = 19619644
i:
	m.G0 = d + 16
	if k == 0 {
		goto a
	}
	dF = Fn2031(m, l2, 16793180, k)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto u
	}
	Fn2323(m, k)
	a = m.M
u:
	if dF < 0 {
		goto a
	}
	a2 = 17038680
	a3 = Fn9540(m, a2)
	a = m.M
	if -1 < a3 {
		goto an
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dH, 16876201)
	a = m.M
	A = dG
ao:
	if A == 0 {
		goto a
	}
	dJ = Fn2031(m, l2, 16871056, A)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto v
	}
	Fn2323(m, A)
	a = m.M
v:
	if dJ < 0 {
		goto a
	}
	U = Fn1784(m, 1013)
	a = m.M
	if U == 0 {
		goto a
	}
	dK = Fn2031(m, l2, 16862958, U)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto w
	}
	Fn2323(m, U)
	a = m.M
w:
	if dK < 0 {
		goto a
	}
	a9 = 17252848
	ba = Fn9540(m, a9)
	a = m.M
	if -1 < ba {
		goto ap
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dM, 16876201)
	a = m.M
	B = dL
aq:
	if B == 0 {
		goto a
	}
	dO = Fn2031(m, l2, 16793350, B)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto x
	}
	Fn2323(m, B)
	a = m.M
x:
	if dO < 0 {
		goto a
	}
	be = 16873405
	bf = Fn9540(m, be)
	a = m.M
	if -1 < bf {
		goto ar
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dQ, 16876201)
	a = m.M
	C = dP
as:
	if C == 0 {
		goto a
	}
	dS = Fn2031(m, l2, 16866845, C)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto y
	}
	Fn2323(m, C)
	a = m.M
y:
	if dS < 0 {
		goto a
	}
	D = Fn2589(m, 20)
	a = m.M
	if D != 0 {
		goto at
	}
	dT = Fn4493(m)
	a = m.M
	E = 0
au:
	if E == 0 {
		goto a
	}
	dU = Fn2031(m, l2, 16883141, E)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto z
	}
	Fn2323(m, E)
	a = m.M
z:
	if dU < 0 {
		goto a
	}
	V = Fn1444(m)
	a = m.M
	if V == 0 {
		goto a
	}
	dV = Fn2031(m, l2, 16851839, V)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bo
	if bo != 0 {
		goto A
	}
	Fn2323(m, V)
	a = m.M
A:
	if dV < 0 {
		goto a
	}
	i = Fn2762(m, 19926824)
	a = m.M
	if i != 0 {
		goto av
	}
	r = 0
B:
	if r == 0 {
		goto a
	}
	d0 = Fn2031(m, l2, 16851826, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto C
	}
	Fn2323(m, r)
	a = m.M
C:
	if d0 < 0 {
		goto a
	}
	bw = 0
	d1 = Fn2765(m, aa, 19948792, 19850612, bw)
	a = m.M
	if d1 < bw {
		goto f
	}
	X = Fn5607(m)
	a = m.M
	if X == 0 {
		goto a
	}
	d2 = Fn2031(m, l2, 16851909, X)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto D
	}
	Fn2323(m, X)
	a = m.M
D:
	if d2 < 0 {
		goto a
	}
	Y = Fn1784(m, 1114111)
	a = m.M
	if Y == 0 {
		goto a
	}
	d3 = Fn2031(m, l2, 16910996, Y)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto E
	}
	Fn2323(m, Y)
	a = m.M
E:
	if d3 < 0 {
		goto a
	}
	ar = 0
	l = Fn4776(m)
	a = m.M
	if l == ar {
		f = ar
		goto c
	}
	d4 = Fn1719(m, l)
	a = m.M
	if d4 != 0 {
		goto aw
	}
	as = Fn1729(m, l)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		f = as
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC == 0 {
		bG = as
		goto F
	}
	f = as
c:
	if f == 0 {
		goto a
	}
	d5 = Fn2031(m, l2, 16820047, f)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto G
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto G
	}
	Fn2323(m, f)
	a = m.M
G:
	if d5 < 0 {
		goto a
	}
	at = 0
	d6 = m.G0
	ae = d6 - 16
	m.G0 = ae
	n = Fn2792(m, 296)
	a = m.M
	if n == at {
		g = at
		goto d
	}
	af = 16
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	bJ = Fn3310(m, d7)
	a = m.M
	if bJ != 0 {
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		g = at
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	au = 0
	if bL == au {
		bP = au
		goto H
	}
	g = au
d:
	m.G0 = ae + 16
	if g == 0 {
		goto a
	}
	d8 = Fn2031(m, l2, 16820089, g)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto I
	}
	Fn2323(m, g)
	a = m.M
I:
	if d8 < 0 {
		goto a
	}
	d9 = Fn2031(m, l2, 16847024, 19715700)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = bT
	if bT != 0 {
		goto J
	}
	Fn2323(m, 19715700)
	a = m.M
J:
	if d9 < 0 {
		goto a
	}
	bU = 17038680
	bV = Fn9540(m, bU)
	a = m.M
	if -1 < bV {
		goto az
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eb, 16876201)
	a = m.M
	F = ea
aA:
	if F == 0 {
		goto a
	}
	ed = Fn2031(m, l2, 16815028, F)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto K
	}
	Fn2323(m, F)
	a = m.M
K:
	if ed < 0 {
		goto a
	}
	ee = Fn2765(m, aa, 19948580, 19850628, 128)
	a = m.M
	if ee < 0 {
		goto f
	}
	e = Fn2762(m, 19948580)
	a = m.M
	if e != 0 {
		goto aB
	}
	j = 0
j:
	if j == 0 {
		goto a
	}
	el = Fn2031(m, l2, 16851866, j)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto L
	}
	Fn2323(m, j)
	a = m.M
L:
	if el < 0 {
		goto a
	}
	Z = Fn5611(m, j)
	a = m.M
	if Z == 0 {
		goto a
	}
	em = Fn2031(m, l2, 16856700, Z)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto M
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto M
	}
	Fn2323(m, Z)
	a = m.M
M:
	if em < 0 {
		goto a
	}
	en = Fn2765(m, aa, 19948368, 19850644, 128)
	a = m.M
	if en < 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn2762(m, 19948368)
	a = m.M
	if G == 0 {
		goto g
	}
	ep = Fn5604(m, eo, G)
	a = m.M
	if ep <= -1 {
		goto aC
	}
	H = G
aD:
	if H == 0 {
		goto a
	}
	eq = Fn2031(m, l2, 16815132, H)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto N
	}
	Fn2323(m, H)
	a = m.M
N:
	if eq < 0 {
		goto a
	}
	er = Fn2031(m, l2, 16899042, 19721204)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = ce
	if ce != 0 {
		goto O
	}
	Fn2323(m, 19721204)
	a = m.M
O:
	if er < 0 {
		goto a
	}
	cf = 0
	es = m.G0
	ag = es - 256
	m.G0 = ag
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	eu = Fn2765(m, et, 19949216, 19851104, cf)
	a = m.M
	if cf <= eu {
		goto aE
	}
	b = 0
b:
	m.G0 = ag + 256
	if b == 0 {
		goto a
	}
	ev = Fn2031(m, l2, 16851934, b)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	if cr != 0 {
		goto P
	}
	Fn2323(m, b)
	a = m.M
P:
	if ev < 0 {
		goto a
	}
	c = Fn1927(m)
	a = m.M
	if c != 0 {
		goto aF
	}
	K = 0
aG:
	if K == 0 {
		goto a
	}
	eA = Fn2031(m, l2, 16851896, K)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto Q
	}
	Fn2323(m, K)
	a = m.M
Q:
	if eA < 0 {
		goto a
	}
	cI = 0
	eB = Fn2765(m, aa, 19949004, 19850660, cI)
	a = m.M
	if eB < cI {
		goto f
	}
	cJ = 0
	cK = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	if ai == cK {
		goto aH
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28]))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[29]))) = eD + -1
	Fn2386(m, ai)
	a = m.M
	s = ai
aI:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+3836)))
	cO = cN + 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	az = s + -8
	*(*int32)(unsafe.Add(a, uint32(cP))) = az
	cQ = s + -4
	eE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP | eE&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cJ
	cR = cM + 3824
	eF = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = eF + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cN
	*(*int32)(unsafe.Add(a, uint32(cO))) = az
	L = s
aJ:
	if L == 0 {
		goto a
	}
	eG = Fn2031(m, l2, 16874983, L)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cS {
		goto R
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cT
	if cT != 0 {
		goto R
	}
	Fn2323(m, L)
	a = m.M
R:
	if eG < 0 {
		goto a
	}
	eH = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	if ak == eH {
		goto aK
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30]))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31]))) = eJ + -1
	Fn2386(m, ak)
	a = m.M
	p = ak
aL:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[5]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+3836)))
	cY = cX + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aA = p + -8
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aA
	c0 = p + -4
	eK = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ | eK&3
	*(*int32)(unsafe.Add(a, uint32(p+28))) = cV
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cV
	c1 = cW + 3824
	eL = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eL + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	*(*int32)(unsafe.Add(a, uint32(cY))) = aA
	N = p
aM:
	if N == 0 {
		goto a
	}
	eM = Fn2031(m, l2, 16905413, N)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto S
	}
	Fn2323(m, N)
	a = m.M
S:
	if eM < 0 {
		goto a
	}
	c4 = 0
	c5 = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	if am == c5 {
		goto aN
	}
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28]))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29]))) = eO + -1
	Fn2386(m, am)
	a = m.M
	t = am
aO:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+3836)))
	c9 = c8 + 4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aB = t + -8
	*(*int32)(unsafe.Add(a, uint32(da))) = aB
	db = t + -4
	eP = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = da | eP&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = c4
	*(*int32)(unsafe.Add(a, uint32(t+8))) = c4
	dc = c7 + 3824
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8
	*(*int32)(unsafe.Add(a, uint32(c9))) = aB
	O = t
aP:
	if O == 0 {
		goto a
	}
	eR = Fn2031(m, l2, 16813124, O)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dd {
		goto T
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = de
	if de != 0 {
		goto T
	}
	Fn2323(m, O)
	a = m.M
T:
	if eR < 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if df == 0 {
		goto aQ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if eS != 0 {
		goto a
	}
aQ:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
U:
	m.G0 = q + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899193
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16892575
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto U
k:
	u = di
	goto ac
ab:
	di = Fn506(m, l2, P)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	if aD != 0 {
		goto k
	}
	Fn2323(m, P)
	a = m.M
	goto k
l:
	v = dk
	goto ae
ad:
	dk = Fn506(m, l2, Q)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH
	if aH != 0 {
		goto l
	}
	Fn2323(m, Q)
	a = m.M
	goto l
m:
	w = dm
	goto ag
af:
	dm = Fn506(m, l2, R)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	if aL != 0 {
		goto m
	}
	Fn2323(m, R)
	a = m.M
	goto m
n:
	x = do
	goto ai
ah:
	do = Fn506(m, l2, S)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aP
	if aP != 0 {
		goto n
	}
	Fn2323(m, S)
	a = m.M
	goto n
ak:
	aU = 0
	dy = Fn3308(m, aS, aT, 1, aU, aU)
	a = m.M
	z = dy
	goto al
am:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dC
	if ab == 1 {
		dD = Fn5127(m, d+8, d+4)
		a = m.M
		k = dD
		goto i
	}
	dE = Fn5128(m, d+8, d+4, 0, ab)
	a = m.M
	k = dE
	goto i
an:
	a4 = 0
	dI = Fn3308(m, a2, a3, 1, a4, a4)
	a = m.M
	A = dI
	goto ao
ap:
	bb = 0
	dN = Fn3308(m, a9, ba, 1, bb, bb)
	a = m.M
	B = dN
	goto aq
ar:
	bg = 0
	dR = Fn3308(m, be, bf, 1, bg, bg)
	a = m.M
	C = dR
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19610276
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bj + 1
aR:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 16
	ao = D + 12
	ap = 2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap & 1073741823
	bk = int32(uint32(ap) >> 30)
	if bk != 0 {
		ao = ao + 4
		ap = bk
		goto aS
	}
	E = D
	goto au
av:
	bp = 0
	Fn2763(m, i, bp, 19675040)
	a = m.M
	Fn2763(m, i, 1, 19674624)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	if ad == bp {
		goto aT
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6]))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = dX + -1
	Fn2386(m, ad)
	a = m.M
	aq = ad
aU:
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = 18468359372808
	br = aq
aV:
	Fn2763(m, i, 2, br)
	a = m.M
	Fn2763(m, i, 3, 19684800)
	a = m.M
	dZ = Fn4469(m)
	a = m.M
	if dZ != 0 {
		goto aW
	}
	r = i
	goto B
aT:
	W = Fn2589(m, 16)
	a = m.M
	if W == 0 {
		dY = Fn4493(m)
		a = m.M
		br = 0
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 19610276
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bq + 1
aX:
	Fn2386(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 1
	aq = W
	goto aU
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto V
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto V
	}
	Fn2323(m, i)
	a = m.M
V:
	r = 0
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16894052
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16892575
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto U
F:
	Fn2323(m, l)
	a = m.M
	f = bG
	goto c
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		f = ar
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	bF = 0
	if bE != 0 {
		f = bF
		goto c
	}
	bG = bF
	goto F
H:
	Fn2323(m, n)
	a = m.M
	g = bP
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(ae))) = n
	av = Fn909(m, 19635216, 17018037, ae)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		g = av
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		g = av
		goto d
	}
	bP = av
	goto H
ay:
	*(*int32)(unsafe.Add(a, uint32(n+af))) = bJ
	bM = af + 4
	if bM != 1200 {
		af = bM
		goto ax
	}
	goto aY
az:
	bW = 0
	ec = Fn3308(m, bU, bV, 1, bW, bW)
	a = m.M
	F = ec
	goto aA
aB:
	bZ = 0
	b0 = 3
	ef = Fn1784(m, b0)
	a = m.M
	Fn2763(m, e, bZ, ef)
	a = m.M
	eg = Fn1784(m, 15)
	a = m.M
	Fn2763(m, e, 1, eg)
	a = m.M
	b1 = 2
	eh = Fn1784(m, b1)
	a = m.M
	Fn2763(m, e, b1, eh)
	a = m.M
	ei = Fn3310(m, 16870290)
	a = m.M
	Fn2763(m, e, b0, ei)
	a = m.M
	ej = Fn1784(m, bZ)
	a = m.M
	Fn2763(m, e, 4, ej)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if b2 == 0 {
		j = e
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	if ek == 0 {
		j = e
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto W
	}
	Fn2323(m, e)
	a = m.M
W:
	j = 0
	goto j
g:
	H = 0
	goto aD
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		goto g
	}
	Fn2323(m, G)
	a = m.M
	goto g
aE:
	h = Fn2762(m, 19949216)
	a = m.M
	if h == 0 {
		b = 0
		goto b
	}
	cg = Fn3310(m, 16932085)
	a = m.M
	if cg != 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto a0
	}
	b = 0
	goto b
a1:
	Fn2763(m, h, 1, cj)
	a = m.M
	cm = Fn9389(m, 3, ag, 255)
	a = m.M
	if 252 < uint32(cm+-2) {
		goto a2
	}
	cn = Fn3374(m, ag, cm+-1)
	a = m.M
	if cn != 0 {
		aw = cn
		goto X
	}
	Fn4479(m)
	a = m.M
a2:
	co = 19619644
	cp = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < cp {
		aw = co
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = cp + 1
	aw = co
X:
	Fn2763(m, h, 2, aw)
	a = m.M
	b = h
	goto b
Y:
	Fn2323(m, h)
	a = m.M
	b = 0
	goto b
aZ:
	Fn2763(m, h, 0, cg)
	a = m.M
	cj = Fn3310(m, 16781681)
	a = m.M
	if cj != 0 {
		goto a1
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if ck <= 1073741823 {
		goto a3
	}
	b = 0
	goto b
a0:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci == 0 {
		goto Y
	}
	b = 0
	goto b
a3:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl == 0 {
		goto Y
	}
	b = 0
	goto b
aF:
	I = Fn1784(m, 32)
	a = m.M
	if I != 0 {
		goto a4
	}
	o = 0
h:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto Z
	}
	Fn2323(m, c)
	a = m.M
Z:
	ay = 0
	if o == ay {
		J = ay
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		J = ay
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	cD = 0
	if cC != 0 {
		J = cD
		goto e
	}
	cE = o
	cF = cD
a5:
	Fn2323(m, cE)
	a = m.M
	J = cF
e:
	K = J
	goto aG
a4:
	ew = Fn1964(m, c, 19718820, I)
	a = m.M
	if ew < 0 {
		o = I
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ct
	if ct != 0 {
		goto aa
	}
	Fn2323(m, I)
	a = m.M
aa:
	cu = 19571624
	ex = Fn1964(m, c, 19712472, cu)
	a = m.M
	if ex < 0 {
		o = cu
		goto h
	}
	cv = 19571624
	ey = Fn1964(m, c, 19709828, cv)
	a = m.M
	if ey < 0 {
		o = cv
		goto h
	}
	cw = 19715700
	ez = Fn1964(m, c, 19707360, cw)
	a = m.M
	if ez < 0 {
		o = cw
		goto h
	}
	ax = Fn2315(m, c)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		J = ax
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		J = ax
		goto e
	}
	cE = c
	cF = ax
	goto a5
a6:
	L = cK
	goto aJ
aH:
	cL = Fn4588(m, 19608672)
	a = m.M
	if cL == 0 {
		goto a6
	}
	s = cL
	goto aI
aK:
	cU = Fn4588(m, 19611248)
	a = m.M
	if cU != 0 {
		p = cU
		goto aL
	}
	Fn1928(m, 19614452)
	a = m.M
	N = 0
	goto aM
a7:
	O = c5
	goto aP
aN:
	c6 = Fn4588(m, 19608672)
	a = m.M
	if c6 == 0 {
		goto a7
	}
	t = c6
	goto aO
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fJ, b, dp, fK, y, fL, bj, fM, dq, dr, bk, ds, dt, fN, bl, fO int32
	var du, fP, fQ, fR, fS, bm, n, dv, dw, fT, fU, fV, z, dx, fW, fX int32
	var fY, fZ, f0, A, f1, B, dy, f2, f3, f4, f5, f6, f7, dz, f8, dA int32
	var dB, f9, dC, ga, dD, bn, gb, gc, C, dE, gd, ge, dF, q, bo, gf int32
	var dG, dH, D, dI, dJ, E, dK, dL, dM, bp, dN, bq, gg, F, dO, gh int32
	var br, r, s, G, gi, gj, gk, gl, H, bs, bt, dP, dQ, dR, bu, dS int32
	var gm, dT, bv, bw, dU, t, bx, by, gn, gp, gq, u, I, gr, J, K int32
	var o, L, gs, dV, bz, bA, dW, dX, dY, bB, dZ, gt, d0, bC, bD, d1 int32
	var N, d2, O, bE, bF, d3, d4, d5, bG, d6, gu, d7, bH, bI, d8, bJ int32
	var d9, ea, bK, P, eb, bL, bM, bN, Q, ec, R, S, ed, ee, e, gv int32
	var d, bO, T, bP, bQ, bR, U, ef, V, W, gw, bS, X, bT, bU, bV int32
	var Y, eg, Z, aa, gx, bW, ab, bX, bY, bZ, ac, eh, ad, ae, gy, b0 int32
	var af, b1, b2, b3, ag, ei, ah, ai, gz, b4, aj, b5, b6, b7, ak, ej int32
	var al, am, gA, b8, an, b9, ca, cb, ao, ek, ap, aq, gB, cc, ar, cd int32
	var ce, cf, as, el, at, au, gC, cg, av, ch, ci, cj, aw, em, ax, ay int32
	var gD, ck, az, cl, cm, cn, aA, en, aB, aC, gE, co, aD, cp, cq, cr int32
	var aE, eo, aF, aG, gF, cs, aH, ct, cu, cv, aI, ep, aJ, aK, gG, cw int32
	var aL, cx, cy, cz, aM, eq, aN, aO, gH, cA, aP, cB, cC, cD, aQ, er int32
	var aR, aS, gI, cE, aT, cF, cG, cH, aU, es, aV, aW, gJ, cI, aX, cJ int32
	var cK, cL, aY, et, aZ, a0, gK, cM, a1, cN, cO, cP, a2, eu, a3, a4 int32
	var gL, cQ, a5, cR, cS, cT, a6, ev, a7, a8, ew, ex, gM, gN, g, cU int32
	var a9, ba, gO, bb, cV, cW, ey, ez, eA, cX, eB, gP, eC, cY, cZ, gQ int32
	var c0, gR, i, eD, gS, c1, j, eE, eF, eG, eH, gT, eI, c, v, eJ int32
	var eK, eL, c2, bc, c3, c4, eM, eN, eO, c5, eP, gU, eQ, c6, c7, w int32
	var gV, l, eR, eS, gW, gX, gY, gZ, g0, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, c8, c9, e1, da, db, e2, e3, e4, dc, e5, g1, e6, dd, de, p int32
	var bd, e7, df, be, g2, f, g3, g4, g5, g6, e8, g7, bf, bg, dg, g8 int32
	var g9, dh, e9, ha, hb, hc, hd, he, k, hf, fa, fb, fc, fd, fe, hg int32
	var hh, di, ff, fg, hi, fh, hj, fi, fj, fk, fl, fm, fn, fo, hk, bh int32
	var dj, dk, fp, fq, fr, dl, fs, hl, ft, dm, dn, fu, hm, hn, fv, fw int32
	var ho, hp, hq, bi, fx, fy, fz, fA, fB, fC, fD, fE, do, fF, hr, fG int32
	var hs, fH, fI, ht, hu, hv, hw, h int32
	var x int64
	_, _, _, _ = fS, f0, gl, hw
	fJ = m.G0
	b = fJ - 80
	m.G0 = b
	dp = 19857096
	fK = m.G0
	y = fK - 16
	m.G0 = y
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if fL&2 == 0 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if bj == 0 {
		goto as
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bj+44)))
	if fM == dp {
		bm = bj
		goto R
	}
as:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+8)))
	if dr < 2 {
		goto Q
	}
	bk = dq + 20
	ds = dr + -1
at:
	dt = *(*int32)(unsafe.Add(a, uint32(bk)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dt+85))))
	if fN&2 == 0 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(dt+448)))
	if bl == 0 {
		goto S
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if fO == dp {
		bm = bl
		goto R
	}
S:
	du = ds + -1
	if du != 0 {
		bk = bk + 4
		ds = du
		goto at
	}
Q:
	fP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[15]))
	fS = Fn4454(m, fR, 16899538, y)
	a = m.M
	bm = fQ
R:
	m.G0 = y + 16
	n = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 == dv {
		goto au
	}
	if l2 == 0 {
		goto l
	}
	dw = 148
	fT = *(*int32)(unsafe.Add(a, uint32(l0+dw)))
	fU = *(*int32)(unsafe.Add(a, uint32(dv+dw)))
	if fT == fU {
		goto T
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	f1 = m.G0
	B = f1 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b + 48
	dy = 4
	f2 = *(*int32)(unsafe.Add(a, uint32(l1+dy)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2+87))))
	if f3&dy != 0 {
		goto av
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, f5, 16900702)
	a = m.M
	dz = f4
aw:
	m.G0 = B + 16
	if dz != 0 {
		goto ax
	}
	h = 0
b:
	m.G0 = b + 80
	return h
T:
	fV = m.G0
	z = fV - 16
	m.G0 = z
	dx = 1
	if l2 == 0 {
		A = dx
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if fW == 19611248 {
		goto ay
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	A = 0
m:
	m.G0 = z + 16
	if A != 0 {
		goto l
	}
	h = 0
	goto b
au:
	if l2 == 0 {
		goto l
	}
	goto T
ay:
	fX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if fX == 0 {
		A = dx
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 16781018
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[15]))
	f0 = Fn4454(m, fZ, 16804505, z)
	a = m.M
	A = fY
	goto m
ax:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f8
	dA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dA != 0 {
		goto az
	}
	dB = 19619644
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dB
	f9 = 0
	dC = b + 32
	ga = m.G0
	dD = 16
	bn = ga - dD
	m.G0 = bn
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = dC
	gc = Fn5582(m, gb, 16940100, 16963159, dC)
	a = m.M
	m.G0 = bn + dD
	if gc < 0 {
		h = f9
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dE != 117 {
		F = C
		dO = dE
		goto U
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if gd != 0 {
		bq = C
		goto aB
	}
	ge = 0
	dF = *(*int32)(unsafe.Add(a, _consts[22]))
	q = Fn3310(m, 16980982)
	a = m.M
	if q != 0 {
		goto aC
	}
	dM = -1
aD:
	if dM != 0 {
		h = ge
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dN != 117 {
		F = bp
		dO = dN
		goto U
	}
	bq = bp
aB:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if gg == 0 {
		goto aE
	}
	br = bq
	r = 0
V:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		u = s
		I = r
		goto g
	}
	if r != 0 {
		u = s
		I = r
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+4)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if gi&16 == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[15]))
	gl = Fn4454(m, gk, 17027372, b+16)
	a = m.M
	h = gj
	goto b
av:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f7 = Fn4600(m, l1, l1+16, f6, 16781008, B+12, 0)
	a = m.M
	dz = f7
	goto aw
az:
	dB = dA
	goto aA
W:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[15]))
	hw = Fn4454(m, hv, 17027303, b)
	a = m.M
	h = hu
	goto b
e:
	gv = 17497984
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if T == 0 {
		V = bO
		W = T
		goto n
	}
	if T != bO&255 {
		V = bO
		W = T
		goto n
	}
	bP = 17497985
	bQ = d + 1
aG:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if U == 0 {
		V = bR
		W = U
		goto n
	}
	ef = 1
	if U == bR&255 {
		bP = bP + ef
		bQ = bQ + ef
		goto aG
	}
	V = bR
	W = U
n:
	if W-V&255 == 0 {
		g = gv
		goto a
	}
	gw = 17498012
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if X == 0 {
		Z = bS
		aa = X
		goto o
	}
	if X != bS&255 {
		Z = bS
		aa = X
		goto o
	}
	bT = 17498013
	bU = d + 1
aH:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if Y == 0 {
		Z = bV
		aa = Y
		goto o
	}
	eg = 1
	if Y == bV&255 {
		bT = bT + eg
		bU = bU + eg
		goto aH
	}
	Z = bV
	aa = Y
o:
	if aa-Z&255 == 0 {
		g = gw
		goto a
	}
	gx = 17498040
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ab == 0 {
		ad = bW
		ae = ab
		goto p
	}
	if ab != bW&255 {
		ad = bW
		ae = ab
		goto p
	}
	bX = 17498041
	bY = d + 1
aI:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ac == 0 {
		ad = bZ
		ae = ac
		goto p
	}
	eh = 1
	if ac == bZ&255 {
		bX = bX + eh
		bY = bY + eh
		goto aI
	}
	ad = bZ
	ae = ac
p:
	if ae-ad&255 == 0 {
		g = gx
		goto a
	}
	gy = 17498068
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if af == 0 {
		ah = b0
		ai = af
		goto q
	}
	if af != b0&255 {
		ah = b0
		ai = af
		goto q
	}
	b1 = 17498069
	b2 = d + 1
aJ:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if ag == 0 {
		ah = b3
		ai = ag
		goto q
	}
	ei = 1
	if ag == b3&255 {
		b1 = b1 + ei
		b2 = b2 + ei
		goto aJ
	}
	ah = b3
	ai = ag
q:
	if ai-ah&255 == 0 {
		g = gy
		goto a
	}
	gz = 17498096
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aj == 0 {
		al = b4
		am = aj
		goto r
	}
	if aj != b4&255 {
		al = b4
		am = aj
		goto r
	}
	b5 = 17498097
	b6 = d + 1
aK:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if ak == 0 {
		al = b7
		am = ak
		goto r
	}
	ej = 1
	if ak == b7&255 {
		b5 = b5 + ej
		b6 = b6 + ej
		goto aK
	}
	al = b7
	am = ak
r:
	if am-al&255 == 0 {
		g = gz
		goto a
	}
	gA = 17498124
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if an == 0 {
		ap = b8
		aq = an
		goto s
	}
	if an != b8&255 {
		ap = b8
		aq = an
		goto s
	}
	b9 = 17498125
	ca = d + 1
aL:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ao == 0 {
		ap = cb
		aq = ao
		goto s
	}
	ek = 1
	if ao == cb&255 {
		b9 = b9 + ek
		ca = ca + ek
		goto aL
	}
	ap = cb
	aq = ao
s:
	if aq-ap&255 == 0 {
		g = gA
		goto a
	}
	gB = 17498152
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ar == 0 {
		at = cc
		au = ar
		goto t
	}
	if ar != cc&255 {
		at = cc
		au = ar
		goto t
	}
	cd = 17498153
	ce = d + 1
aM:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if as == 0 {
		at = cf
		au = as
		goto t
	}
	el = 1
	if as == cf&255 {
		cd = cd + el
		ce = ce + el
		goto aM
	}
	at = cf
	au = as
t:
	if au-at&255 == 0 {
		g = gB
		goto a
	}
	gC = 17498180
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if av == 0 {
		ax = cg
		ay = av
		goto u
	}
	if av != cg&255 {
		ax = cg
		ay = av
		goto u
	}
	ch = 17498181
	ci = d + 1
aN:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if aw == 0 {
		ax = cj
		ay = aw
		goto u
	}
	em = 1
	if aw == cj&255 {
		ch = ch + em
		ci = ci + em
		goto aN
	}
	ax = cj
	ay = aw
u:
	if ay-ax&255 == 0 {
		g = gC
		goto a
	}
	gD = 17498208
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if az == 0 {
		aB = ck
		aC = az
		goto v
	}
	if az != ck&255 {
		aB = ck
		aC = az
		goto v
	}
	cl = 17498209
	cm = d + 1
aO:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if aA == 0 {
		aB = cn
		aC = aA
		goto v
	}
	en = 1
	if aA == cn&255 {
		cl = cl + en
		cm = cm + en
		goto aO
	}
	aB = cn
	aC = aA
v:
	if aC-aB&255 == 0 {
		g = gD
		goto a
	}
	gE = 17498236
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aD == 0 {
		aF = co
		aG = aD
		goto w
	}
	if aD != co&255 {
		aF = co
		aG = aD
		goto w
	}
	cp = 17498237
	cq = d + 1
aP:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if aE == 0 {
		aF = cr
		aG = aE
		goto w
	}
	eo = 1
	if aE == cr&255 {
		cp = cp + eo
		cq = cq + eo
		goto aP
	}
	aF = cr
	aG = aE
w:
	if aG-aF&255 == 0 {
		g = gE
		goto a
	}
	gF = 17498264
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aH == 0 {
		aJ = cs
		aK = aH
		goto x
	}
	if aH != cs&255 {
		aJ = cs
		aK = aH
		goto x
	}
	ct = 17498265
	cu = d + 1
aQ:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if aI == 0 {
		aJ = cv
		aK = aI
		goto x
	}
	ep = 1
	if aI == cv&255 {
		ct = ct + ep
		cu = cu + ep
		goto aQ
	}
	aJ = cv
	aK = aI
x:
	if aK-aJ&255 == 0 {
		g = gF
		goto a
	}
	gG = 17498292
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if aL == 0 {
		aN = cw
		aO = aL
		goto y
	}
	if aL != cw&255 {
		aN = cw
		aO = aL
		goto y
	}
	cx = 17498293
	cy = d + 1
aR:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if aM == 0 {
		aN = cz
		aO = aM
		goto y
	}
	eq = 1
	if aM == cz&255 {
		cx = cx + eq
		cy = cy + eq
		goto aR
	}
	aN = cz
	aO = aM
y:
	if aO-aN&255 == 0 {
		g = gG
		goto a
	}
	gH = 17498320
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aP == 0 {
		aR = cA
		aS = aP
		goto z
	}
	if aP != cA&255 {
		aR = cA
		aS = aP
		goto z
	}
	cB = 17498321
	cC = d + 1
aS:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if aQ == 0 {
		aR = cD
		aS = aQ
		goto z
	}
	er = 1
	if aQ == cD&255 {
		cB = cB + er
		cC = cC + er
		goto aS
	}
	aR = cD
	aS = aQ
z:
	if aS-aR&255 == 0 {
		g = gH
		goto a
	}
	gI = 17498348
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aT == 0 {
		aV = cE
		aW = aT
		goto A
	}
	if aT != cE&255 {
		aV = cE
		aW = aT
		goto A
	}
	cF = 17498349
	cG = d + 1
aT:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if aU == 0 {
		aV = cH
		aW = aU
		goto A
	}
	es = 1
	if aU == cH&255 {
		cF = cF + es
		cG = cG + es
		goto aT
	}
	aV = cH
	aW = aU
A:
	if aW-aV&255 == 0 {
		g = gI
		goto a
	}
	gJ = 17498376
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aX == 0 {
		aZ = cI
		a0 = aX
		goto B
	}
	if aX != cI&255 {
		aZ = cI
		a0 = aX
		goto B
	}
	cJ = 17498377
	cK = d + 1
aU:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if aY == 0 {
		aZ = cL
		a0 = aY
		goto B
	}
	et = 1
	if aY == cL&255 {
		cJ = cJ + et
		cK = cK + et
		goto aU
	}
	aZ = cL
	a0 = aY
B:
	if a0-aZ&255 == 0 {
		g = gJ
		goto a
	}
	gK = 17498404
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if a1 == 0 {
		a3 = cM
		a4 = a1
		goto C
	}
	if a1 != cM&255 {
		a3 = cM
		a4 = a1
		goto C
	}
	cN = 17498405
	cO = d + 1
aV:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if a2 == 0 {
		a3 = cP
		a4 = a2
		goto C
	}
	eu = 1
	if a2 == cP&255 {
		cN = cN + eu
		cO = cO + eu
		goto aV
	}
	a3 = cP
	a4 = a2
C:
	if a4-a3&255 == 0 {
		g = gK
		goto a
	}
	gL = 17498432
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if a5 == 0 {
		a7 = cQ
		a8 = a5
		goto D
	}
	if a5 != cQ&255 {
		a7 = cQ
		a8 = a5
		goto D
	}
	cR = 17498433
	cS = d + 1
aW:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if a6 == 0 {
		a7 = cT
		a8 = a6
		goto D
	}
	ev = 1
	if a6 == cT&255 {
		cR = cR + ev
		cS = cS + ev
		goto aW
	}
	a7 = cT
	a8 = a6
D:
	if a8-a7&255 == 0 {
		g = gL
		goto a
	}
	if e == 0 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto E
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto E
	}
	Fn2323(m, e)
	a = m.M
E:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, gN, 17015569)
	a = m.M
	h = gM
	goto b
h:
	o = 0
	L = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if L == 19573120 {
		e = o
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if gs&33554432 != 0 {
		e = o
		goto e
	}
	dV = 19573120
	bz = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if bz != 0 {
		goto aX
	}
	bA = L
aY:
	if bA != dV {
		goto aZ
	}
	bD = 1
X:
	if bD != 0 {
		e = o
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(d1+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if d2&201326592 != 0 {
		e = o
		goto e
	}
	if int32(uint32(d2)>>28)&K != 0 {
		e = o
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if N == O {
		bJ = d1
		goto a0
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if bE != 0 {
		goto a1
	}
	bF = N
a2:
	if bF != O {
		goto a3
	}
	bI = 1
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		ed = d8
		goto a4
	}
	bJ = d8
a0:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ea = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if P == 0 {
		R = bK
		S = P
		goto F
	}
	if P != bK&255 {
		R = bK
		S = P
		goto F
	}
	eb = 1
	bL = d9 + eb
	bM = ea + eb
a5:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if Q == 0 {
		R = bN
		S = Q
		goto F
	}
	ec = 1
	if Q == bN&255 {
		bL = bL + ec
		bM = bM + ec
		goto a5
	}
	R = bN
	S = Q
F:
	if S-R&255 == 0 {
		e = o
		goto e
	}
	ed = bJ
a4:
	ee = Fn591(m, ed)
	a = m.M
	if ee != 0 {
		goto a6
	}
	h = 0
	goto b
a7:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	if gr == 0 {
		goto W
	}
	J = t
	K = bx
	goto h
g:
	if u != 0 {
		J = u
		K = I
		goto h
	}
	e = 0
	goto e
aE:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = gq
	I = 1
	goto g
U:
	if dO == 119 {
		goto a8
	}
	br = F
	r = 0
	goto V
aC:
	bo = 0
	gf = *(*int32)(unsafe.Add(a, _consts[23]))
	if dF != 0 {
		goto a9
	}
	dG = gf
ba:
	dH = 0
	D = Fn3700(m, q, dG, 1, dH, dH)
	a = m.M
	if D != 0 {
		goto bb
	}
	E = -1
G:
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		goto Z
	}
	Fn2323(m, q)
	a = m.M
Z:
	dM = E
	goto aD
bb:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		E = bo
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		E = bo
		goto G
	}
	Fn2323(m, D)
	a = m.M
	E = bo
	goto G
a9:
	dG = dF
	goto ba
a8:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	br = F
	r = base.B2i32(gh == 0)
	goto V
aF:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if G == H {
		t = s
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if bs != 0 {
		goto bc
	}
	bt = G
bd:
	if bt != H {
		goto be
	}
	bw = 1
ab:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bw != 0 {
		t = dU
		goto aa
	}
	u = dU
	I = 0
	goto g
aa:
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(t+20)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	switch gn + -117 {
	case 0:
		goto a7
	default:
		J = t
		K = bx
		goto h
	case 2:
		goto bf
	}
H:
	bw = bv
	goto ab
bc:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	if dR < 1 {
		bv = dQ
		goto H
	}
	bu = bs + 16
	dS = dR
bg:
	gm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gm == H {
		goto bh
	}
	dT = dS + -1
	if dT == 0 {
		bv = dQ
		goto H
	}
	bu = bu + 4
	dS = dT
	goto bg
bi:
	bv = base.B2i32(H == 19638760)
	goto H
be:
	dP = *(*int32)(unsafe.Add(a, uint32(bt+128)))
	if dP != 0 {
		bt = dP
		goto bd
	}
	goto bi
bh:
	bw = 1
	goto ab
bf:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	if gp != 0 {
		J = t
		K = bx
		goto h
	}
	goto W
I:
	bD = bC
	goto X
aX:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if dY < 1 {
		bC = dX
		goto I
	}
	bB = bz + 16
	dZ = dY
bj:
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gt == dV {
		goto bk
	}
	d0 = dZ + -1
	if d0 == 0 {
		bC = dX
		goto I
	}
	bB = bB + 4
	dZ = d0
	goto bj
bl:
	bC = 0
	goto I
aZ:
	dW = *(*int32)(unsafe.Add(a, uint32(bA+128)))
	if dW != 0 {
		bA = dW
		goto aY
	}
	goto bl
bk:
	bD = 1
	goto X
J:
	bI = bH
	goto Y
a1:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	if d5 < 1 {
		bH = d4
		goto J
	}
	bG = bE + 16
	d6 = d5
bm:
	gu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gu == O {
		goto bn
	}
	d7 = d6 + -1
	if d7 == 0 {
		bH = d4
		goto J
	}
	bG = bG + 4
	d6 = d7
	goto bm
bo:
	bH = base.B2i32(O == 19638760)
	goto J
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(bF+128)))
	if d3 != 0 {
		bF = d3
		goto a2
	}
	goto bo
bn:
	bI = 1
	goto Y
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e = ee
	goto e
a:
	cU = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == cU {
		i = cU
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if gO&6 != 0 {
		c0 = a9
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba == bb {
		c0 = a9
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ba+172)))
	if cV != 0 {
		goto bp
	}
	cW = ba
bq:
	if cW != bb {
		goto br
	}
	cZ = 1
ae:
	if cZ == 0 {
		i = cU
		goto ac
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c0 = gQ
ad:
	gR = *(*int32)(unsafe.Add(a, uint32(c0+8)))
	i = gR
ac:
	if -1 < i {
		goto bs
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	c = 0
af:
	if c != 0 {
		goto bt
	}
	v = 0
	if e == v {
		h = v
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		h = v
		goto b
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		h = v
		goto b
	}
	Fn2323(m, e)
	a = m.M
	h = v
	goto b
K:
	cZ = cY
	goto ae
bp:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	if eA < 1 {
		cY = ez
		goto K
	}
	cX = cV + 16
	eB = eA
bu:
	gP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if gP == bb {
		goto bv
	}
	eC = eB + -1
	if eC == 0 {
		cY = ez
		goto K
	}
	cX = cX + 4
	eB = eC
	goto bu
bw:
	cY = base.B2i32(bb == 19638760)
	goto K
br:
	ey = *(*int32)(unsafe.Add(a, uint32(cW+128)))
	if ey != 0 {
		cW = ey
		goto bq
	}
	goto bw
bv:
	cZ = 1
	goto ae
bt:
	if i < 1 {
		goto ag
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c2 = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if c2 == bc {
		c8 = eL
		goto ah
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if c3 != 0 {
		goto bx
	}
	c4 = c2
by:
	if c4 != bc {
		goto bz
	}
	c7 = 1
ai:
	if c7 != 0 {
		goto ag
	}
	w = 0
bA:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = Fn508(m, gV, w)
	a = m.M
	if l != 0 {
		goto bB
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eS
	if eS != 0 {
		goto d
	}
i:
	Fn2323(m, c)
	a = m.M
d:
	if e == 0 {
		goto L
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fH {
		goto L
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fI
	if fI != 0 {
		goto L
	}
	Fn2323(m, e)
	a = m.M
L:
	h = 0
	goto b
bs:
	eD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	gS = base.I32_div_s(int32(2147483647), eD)
	if gS < i {
		goto j
	}
	c1 = 0
	j = Fn2863(m, l0, c1)
	a = m.M
	if j == c1 {
		eI = c1
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+16))) = i
	*(*int32)(unsafe.Add(a, uint32(j+20))) = g
	*(*int32)(unsafe.Add(a, uint32(j+8))) = i
	if i != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = 0
	c = j
	goto af
aj:
	c = eI
	goto af
j:
	gT = Fn4493(m)
	a = m.M
	eI = gT
	goto aj
bC:
	eE = eD * i
	if -1 < eE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
bF:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
	goto j
bE:
	eF = Fn2579(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = eF
	if eF != 0 {
		goto bD
	}
	goto bF
c:
	if e == 0 {
		goto k
	}
	hq = Fn6056(m, c, e)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if hq != -1 {
		goto bG
	}
	if 1073741823 < bi {
		goto ak
	}
	fx = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto ak
	}
	Fn2323(m, e)
	a = m.M
ak:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if fy <= 1073741823 {
		goto bH
	}
	h = 0
	goto b
ah:
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	if c9 == 19573120 {
		df = c8
		goto al
	}
	e1 = 19573120
	da = *(*int32)(unsafe.Add(a, uint32(c9+172)))
	if da != 0 {
		goto bI
	}
	db = c9
bJ:
	if db != e1 {
		goto bK
	}
	de = 1
am:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if de != 0 {
		df = p
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if e7&134217728 == 0 {
		goto bL
	}
	df = p
al:
	be = 0
	g2 = m.G0
	f = g2 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = be
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	g3 = Fn524(m, df, f, be)
	a = m.M
	if g3 != 0 {
		k = be
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g4 == 1 {
		goto bM
	}
	Fn519(m, f)
	a = m.M
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, g6, 16928068)
	a = m.M
	k = g5
f:
	hf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hf == 0 {
		goto bN
	}
	Fn519(m, f)
	a = m.M
bN:
	m.G0 = f + 48
	if k != 0 {
		goto bO
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	if fb == 0 {
		goto i
	}
	goto d
ag:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e0 == 0 {
		goto c
	}
	c8 = e0
	goto ah
M:
	c7 = c6
	goto ai
bx:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, uint32(c3+8)))
	if eO < 1 {
		c6 = eN
		goto M
	}
	c5 = c3 + 16
	eP = eO
bP:
	gU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gU == bc {
		goto bQ
	}
	eQ = eP + -1
	if eQ == 0 {
		c6 = eN
		goto M
	}
	c5 = c5 + 4
	eP = eQ
	goto bP
bR:
	c6 = base.B2i32(bc == 19638760)
	goto M
bz:
	eM = *(*int32)(unsafe.Add(a, uint32(c4+128)))
	if eM != 0 {
		c4 = eM
		goto by
	}
	goto bR
bQ:
	c7 = 1
	goto ai
bB:
	gW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w < gW {
		goto bS
	}
	gX = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, gX, 16906078)
	a = m.M
bT:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto an
	}
	Fn2323(m, l)
	a = m.M
an:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW == 0 {
		goto i
	}
	goto d
bU:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto ao
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto ao
	}
	Fn2323(m, l)
	a = m.M
ao:
	eZ = w + 1
	if i != eZ {
		w = eZ
		goto bA
	}
	goto c
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+12)))
	g0 = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, c, w, l)
	a = m.M
	if g0 == 0 {
		goto bU
	}
	goto bT
bL:
	if e7&268435456 == 0 {
		goto bV
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if hg != 117 {
		goto ap
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+1)))
	if hh != 0 {
		goto ap
	}
	di = Fn3334(m, p, b+68)
	a = m.M
	if di != 0 {
		goto bW
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto d
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg == 0 {
		goto i
	}
	goto d
N:
	de = dd
	goto am
bI:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if e4 < 1 {
		dd = e3
		goto N
	}
	dc = da + 16
	e5 = e4
bX:
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if g1 == e1 {
		goto bY
	}
	e6 = e5 + -1
	if e6 == 0 {
		dd = e3
		goto N
	}
	dc = dc + 4
	e5 = e6
	goto bX
bZ:
	dd = 0
	goto N
bK:
	e2 = *(*int32)(unsafe.Add(a, uint32(db+128)))
	if e2 != 0 {
		db = e2
		goto bJ
	}
	goto bZ
bY:
	de = 1
	goto am
bO:
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fc {
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fd
	if fd != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
	goto c
bM:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(g7+4)))
	bg = base.I32_div_s(e8, bf)
	dg = bg * bf
	if e8-dg != 0 {
		Fn519(m, f)
		a = m.M
		g8 = 0
		g9 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, g9, 16883683)
		a = m.M
		k = g8
		goto f
	}
	if bg < 1 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dh^2147483647 < bg {
		goto b0
	}
	e9 = dh + bg
	ha = base.I32_div_s(int32(2147483647), bf)
	if e9 <= ha {
		goto b1
	}
b0:
	Fn519(m, f)
	a = m.M
	hb = Fn4493(m)
	a = m.M
	k = hb
	goto f
O:
	Fn519(m, f)
	a = m.M
	k = 19619644
	goto f
b1:
	hc = Fn6058(m, c, e9)
	a = m.M
	if hc == -1 {
		Fn519(m, f)
		a = m.M
		k = be
		goto f
	}
	if dg == 0 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	he = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, hd+dh*bf, he, dg)
	goto O
bV:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if bd == bh {
		goto b2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	if dj != 0 {
		goto b3
	}
	dk = bd
b4:
	if dk != bh {
		goto b5
	}
	dn = 1
aq:
	if i < 1 {
		goto c
	}
	if dn != 0 {
		goto ar
	}
	goto c
ap:
	fj = *(*int32)(unsafe.Add(a, uint32(p+8)))
	fk = 0
	fl = Fn3322(m, p, fk, fk, 1)
	a = m.M
	if fl != 0 {
		goto b6
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto d
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	if fn == 0 {
		goto i
	}
	goto d
bW:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if !(hi < 1) {
		fh = c + 12
		hj = *(*int32)(unsafe.Add(a, uint32(fh)))
		Fn2582(m, hj)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(fh))) = di
		fi = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*int32)(unsafe.Add(a, uint32(c+8))) = fi
		*(*int32)(unsafe.Add(a, uint32(c+16))) = fi
		goto c
	}
	Fn2582(m, di)
	a = m.M
	goto c
b6:
	fo = c + 12
	hk = *(*int32)(unsafe.Add(a, uint32(fo)))
	Fn2582(m, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fj
	*(*int32)(unsafe.Add(a, uint32(fo))) = fl
	goto c
ar:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hm = *(*int32)(unsafe.Add(a, uint32(fu+20)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+4)))
	fv = hn * i
	if fv == 0 {
		goto c
	}
	fw = 12
	ho = *(*int32)(unsafe.Add(a, uint32(c+fw)))
	hp = *(*int32)(unsafe.Add(a, uint32(fu+fw)))
	base.MemoryCopy(m, ho, hp, fv)
	goto c
b2:
	if i < 1 {
		goto c
	}
	goto ar
P:
	dn = dm
	goto aq
b3:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(dj+8)))
	if fr < 1 {
		dm = fq
		goto P
	}
	dl = dj + 16
	fs = fr
b7:
	hl = *(*int32)(unsafe.Add(a, uint32(dl)))
	if hl == bh {
		goto b8
	}
	ft = fs + -1
	if ft == 0 {
		dm = fq
		goto P
	}
	dl = dl + 4
	fs = ft
	goto b7
b9:
	dm = base.B2i32(bh == 19638760)
	goto P
b5:
	fp = *(*int32)(unsafe.Add(a, uint32(dk+128)))
	if fp != 0 {
		dk = fp
		goto b4
	}
	goto b9
b8:
	dn = 1
	goto aq
k:
	fB = *(*int32)(unsafe.Add(a, _consts[5]))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+3836)))
	fD = fC + 4
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	do = c + -8
	*(*int32)(unsafe.Add(a, uint32(fE))) = do
	fF = c + -4
	hr = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fE | hr&3
	fG = fB + 3824
	hs = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = hs + 1
	*(*int32)(unsafe.Add(a, uint32(do))) = fC
	*(*int32)(unsafe.Add(a, uint32(fD))) = do
	h = c
	goto b
bG:
	if 1073741823 < bi {
		goto k
	}
	fA = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
	goto k
bH:
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		h = 0
		goto b
	}
	Fn2323(m, c)
	a = m.M
	h = 0
	goto b
}
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aQ, u, d, P, ah, aR, b, g, e, aS, aT, ai, aj, v, Q int32
	var R, S, k, c, h, ak, H, aU, al, aV, am, I, aW, aX, aY, i int32
	var w, aZ, a0, an, a1, ao, a2, a3, ap, a4, T, x, a5, aq, a6, ar int32
	var a7, a8, a9, U, as, V, l, J, y, o, ba, bb, W, z, bc, bd int32
	var A, at, K, X, B, be, au, bf, Y, av, bg, p, L, Z, C, bh int32
	var aw, bi, ax, N, aa, ab, ay, q, bj, az, aA, O, j, bk, bl, aB int32
	var aC, bm, bn, aD, bo, bp, aE, D, E, ac, aF, f, aG, aH, bq, br int32
	var aI, aJ, aK, ad, F, aL, G, aM, bs, ae, bt, af, r, aN, aO, bu int32
	var aP, bv, bw, bx, by, ag, n, s int32
	_, _ = aT, a1
	t = 0
	aQ = m.G0
	u = aQ - 80
	m.G0 = u
	d = Fn7204(m, l0, l1, l2)
	a = m.M
	if d == t {
		s = t
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if P&32 == 0 {
		goto t
	}
	if P&64 != 0 {
		goto u
	}
	ah = 28
v:
	b = d + ah
w:
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 536870911 < uint32(g) {
		goto i
	}
	e = Fn2579(m, g<<2)
	a = m.M
	if e == 0 {
		goto i
	}
	if g != 0 {
		goto x
	}
	f = 0
f:
	if f != g {
		goto y
	}
	Fn2582(m, e)
	a = m.M
	s = d
c:
	m.G0 = u + 80
	return s
t:
	aR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	b = aR
	goto w
u:
	ah = 20
	goto v
x:
	v = int32(uint32(P)>>2) & 7
	Q = 0
	R = Q
	S = Q
	k = Q
j:
	c = R
	h = S
z:
	if k < 1 {
		goto k
	}
	ak = k
	H = u
A:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == c {
		goto B
	}
	al = ak + -1
	if al == 0 {
		goto k
	}
	ak = al
	H = H + 4
	goto A
i:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn1228(m, aS)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		s = t
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		s = t
		goto c
	}
	Fn2323(m, d)
	a = m.M
	s = t
	goto c
C:
	f = aF
	goto f
k:
	I = v + -1
	switch I {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	i = aY
l:
	if 18 < uint32(i+-4352) {
		goto a
	}
	w = c + 1
	if g <= w {
		goto a
	}
	switch I {
	case 0:
		goto a
	case 1:
		goto F
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	an = a0
G:
	if uint32(an) < 4449 {
		goto a
	}
	a1 = base.B2i32(v != 2)
	if v != 2 {
		goto H
	}
	ao = b + w<<1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if 4470 <= uint32(a2) {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	az = a3
I:
	aA = (az + i*21) * 28
	O = aA + -2639516
	j = c + 2
	if g <= j {
		D = O
		E = j
		goto e
	}
	if v != 2 {
		goto J
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<1))))
	aB = bk
K:
	if uint32(aB) < 4520 {
		D = O
		E = j
		goto e
	}
	if v != 2 {
		goto L
	}
	aC = b + j<<1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if 4547 <= uint32(bm) {
		D = O
		E = j
		goto e
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aE = bn
M:
	D = aA + aE + -2644035
	E = c + 3
e:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = D
	ac = E
N:
	aF = h + 1
	if ac < g {
		c = ac
		h = aF
		goto z
	}
	goto C
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u+k<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	am = c + 1
	if am < g {
		R = am
		S = h
		k = k + -1
		goto j
	}
	f = h
	goto f
E:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	i = aX
	goto l
D:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	i = aW
	goto l
O:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	az = bj
	goto I
a:
	if uint32(i) < 60 {
		goto g
	}
	T = 60
	x = 18837784
P:
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(x+-4))))
	if uint32(i) <= uint32(T+a5) {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) <= uint32(aq+-1) {
		goto g
	}
	T = aq
	x = x + 8
	goto P
F:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	an = aZ
	goto G
H:
	ap = b + w<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(a4) < 4470 {
		goto O
	}
	goto a
R:
	switch I {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	U = a9
m:
	as = e + h<<2
	*(*int32)(unsafe.Add(a, uint32(as))) = U
	V = c + 1
	if g <= V {
		goto U
	}
	l = k
	J = ar
	y = 0
	o = V
V:
	switch I {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+o<<2)))
	if 1114111 < uint32(W) {
		A = W
		at = 0
		goto Y
	}
	z = W
n:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(z)>>6)&67108862)+uint32(_consts[51]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<8|z&127<<1)+uint32(_consts[52]))))
	A = z
	at = bd
Y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(at*9)+uint32(_consts[53]))))
	if y == 0 {
		goto o
	}
	if K == 0 {
		q = l
		goto d
	}
	if y < K {
		goto o
	}
	N = l
	aa = y
	ab = J
p:
	ay = o + 1
	if ay != g {
		l = N
		J = ab
		y = aa
		o = ay
		goto V
	}
	q = N
d:
	R = V
	S = h + 1
	k = q
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = i
	ac = c + 1
	goto N
Q:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(x+-2))))
	ar = i - T + a6
	if ar != -1 {
		goto R
	}
	goto g
T:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	U = a8
	goto m
S:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	U = a7
	goto m
U:
	f = h + 1
	goto f
X:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+o<<1))))
	z = bb
	goto n
W:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	z = ba
	goto n
o:
	if uint32(A) < 768 {
		goto h
	}
	X = 768
	B = 18839592
Z:
	be = int32(*(*int16)(unsafe.Add(a, uint32(B+-4))))
	if uint32(A) <= uint32(X+be) {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(uint32(A) <= uint32(au+-1)) {
		X = au
		B = B + 8
		goto Z
	}
h:
	if K == 0 {
		q = l
		goto d
	}
	N = l
	aa = K
	ab = J
	goto p
aa:
	bf = int32(*(*int16)(unsafe.Add(a, uint32(B+-2))))
	Y = A - X + bf
	if Y == -1 {
		goto h
	}
	av = 2
	bg = int32(*(*uint16)(unsafe.Add(a, uint32((Y+J*72)>>(uint(av)%32)<<1)+uint32(_consts[54]))))
	p = *(*int32)(unsafe.Add(a, uint32(bg<<4|Y&3<<(uint(av)%32))+uint32(_consts[55])))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = p
	*(*int32)(unsafe.Add(a, uint32(u+l<<2))) = o
	L = l + 1
	if uint32(p) < 60 {
		q = L
		goto d
	}
	Z = 60
	C = 18837784
ab:
	bh = int32(*(*int16)(unsafe.Add(a, uint32(C+-4))))
	if uint32(p) <= uint32(Z+bh) {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(p) <= uint32(aw+-1) {
		q = L
		goto d
	}
	Z = aw
	C = C + 8
	goto ab
ac:
	bi = int32(*(*int16)(unsafe.Add(a, uint32(C+-2))))
	ax = p - Z + bi
	if ax == -1 {
		q = L
		goto d
	}
	N = L
	aa = y
	ab = ax
	goto p
J:
	bl = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	aB = bl
	goto K
L:
	aD = b + j<<2
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 4547 <= uint32(bo) {
		D = O
		E = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bp
	goto M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	if -1 < f {
		goto ad
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, br, 16884468)
	a = m.M
	n = bq
b:
	Fn2582(m, e)
	a = m.M
	s = n
	goto c
ad:
	switch int32(3) {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	case 3:
		goto ag
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, by, 16921526)
	a = m.M
	ag = bx
r:
	n = ag
	goto b
ag:
	bw = Fn3318(m, e, f)
	a = m.M
	n = bw
	goto b
af:
	bv = Fn3317(m, e, f)
	a = m.M
	n = bv
	goto b
ae:
	switch f {
	case 0:
		ag = 19697544
		goto r
	case 1:
		goto ah
	default:
	}
	ad = e + f
	F = e
ai:
	aL = 127
	if uint32(ad) <= uint32(F) {
		af = aL
		goto s
	}
	if F&3 == 0 {
		goto aj
	}
	ae = F
ak:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if -1 < bt {
		F = ae + 1
		goto ai
	}
al:
	af = 255
s:
	r = Fn3297(m, f, af)
	a = m.M
	if r != 0 {
		goto am
	}
	n = 0
	goto b
ah:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aJ = aI & 255
	if aI < 0 {
		goto an
	}
	aK = aJ*24 + 19724404
ao:
	n = aK
	goto b
an:
	aK = aJ<<5 + 19723380
	goto ao
aj:
	G = F
ap:
	aM = G + 4
	if uint32(ad) < uint32(aM) {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if bs&-2139062144 == 0 {
		G = aM
		goto ap
	}
	goto al
aq:
	if G == ad {
		af = aL
		goto s
	}
	ae = G
	goto ak
am:
	aN = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aN&32 == 0 {
		goto ar
	}
	if aN&64 != 0 {
		goto as
	}
	aO = 28
at:
	aP = r + aO
au:
	if f == 0 {
		ag = r
		goto r
	}
	base.MemoryCopy(m, aP, e, f)
	n = r
	goto b
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aP = bu
	goto au
as:
	aO = 20
	goto at
}
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, ev, c, K, U, bE, bF, aY, V, aZ, bG, bH, O, bI, bJ, bK int32
	var bL, bM, v, q, ew, ae, a0, ex, ey, bN, ez, z, eA, b, y, P int32
	var af, bO, W, d, g, e, f, a1, A, w, ag, bP, bQ, bR, a2, bS int32
	var bT, bU, ah, bV, a3, bW, bX, eB, bY, bZ, b0, b1, x, ai, D, Q int32
	var b2, b3, eC, b4, eD, b5, eE, b6, eF, b7, eG, b8, eH, E, h, eI int32
	var aj, b9, eJ, eK, ca, eL, eM, cb, a4, cc, eN, cd, eO, eP, X, ce int32
	var eQ, cf, eR, cg, eS, ch, eT, ci, eU, cj, eV, a5, eW, ak, ck, eX int32
	var eY, cl, eZ, e0, cm, a6, cn, e1, co, e2, e3, al, cp, am, cq, cr int32
	var an, e4, e5, a7, cs, a8, a9, ct, cu, cv, ba, cw, e6, cx, bb, bc int32
	var e7, bd, cy, be, bf, cz, cA, cB, bg, cC, e8, cD, bh, bi, e9, cE int32
	var fa, cF, cG, cH, bj, cI, bk, bl, cJ, cK, cL, bm, cM, fb, cN, bn int32
	var bo, cO, cP, cQ, bp, cR, bq, br, cS, cT, cU, bs, cV, fc, cW, bt int32
	var bu, ao, ap, aq, fd, fe, ff, cX, cY, fg, cZ, bv, fh, c0, c1, fi int32
	var fj, c2, fk, ar, c3, as, c4, c5, at, fl, fm, c6, c7, c8, c9, fn int32
	var fo, fp, bw, da, db, dc, Y, fq, au, bx, fr, fs, dd, de, df, ft int32
	var dg, fu, dh, di, fv, dj, by, fw, Z, aa, dk, dl, fx, av, dm, fy int32
	var fz, dn, do, dp, fA, dq, fB, dr, bz, ds, dt, fC, aw, fD, du, fE int32
	var fF, dv, ax, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, ay int32
	var dw, bA, fS, dx, dy, fT, dz, dA, az, dB, dC, aA, fU, fV, dD, fW int32
	var dE, aB, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, aC, dF int32
	var aD, f9, ga, R, dG, gb, dH, bB, gc, bC, dI, dJ, ab, o, dK, aE int32
	var dL, dM, aF, gd, ge, dN, p, dO, gf, gg, gh, gi, dP, dQ, dR, dS int32
	var dT, dU, dV, gj, gk, ac, aG, dW, gl, gm, gn, L, gp, gq, gr, gs int32
	var gt, gu, gv, aH, dX, dY, B, dZ, d0, d1, aI, d2, d3, aJ, gw, gx int32
	var gy, gz, gA, N, d4, d5, aK, d6, d7, aL, gB, gC, d8, d9, aM, ea int32
	var eb, aN, gD, gE, ec, aO, ed, ee, aP, gF, gG, F, bD, G, H, I int32
	var J, S, C, gH, ef, aQ, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, aR, eg, gU, gV, ad, gW, eh, ei, aS, r, s, t, u, aT int32
	var ej, ek, aU, gX, gY, n, i, j, k, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aV int32
	var aW, T int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fh, fJ, fM, fQ, f0, f3, f7, gi, gu, gL, gO, gS
	aX = 0
	ev = m.G0
	c = ev - 176
	m.G0 = c
	K = Fn3310(m, 16897411)
	a = m.M
	if K == aX {
		v = aX
		goto e
	}
	U = Fn3310(m, 16897126)
	a = m.M
	if U != 0 {
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		v = aX
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	aY = 0
	if bF == aY {
		bM = aY
		goto L
	}
	v = aY
e:
	if v != 0 {
		goto ay
	}
	aV = 0
j:
	m.G0 = c + 176
	return aV
ay:
	q = 0
	ew = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	if a0 == ew {
		goto az
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56]))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57]))) = ey + -1
	z = a0
aA:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(z))) = aW
	*(*int32)(unsafe.Add(a, uint32(z+28))) = 127
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(z+32))) = uint8(eA)
	b = z
aB:
	if b == 0 {
		r = q
		s = q
		t = q
		u = q
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = l1 + 28
	af = l0 + 4
	bO = l0 + 12
	W = 0
	d = W
	g = W
	e = W
	f = W
	a1 = W
aC:
	A = a1
	w = a1
f:
	if A == y {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag < y {
		a2 = ag
		goto M
	}
	if y <= -1 {
		goto aD
	}
	a2 = y
M:
	bS = ag + A
	bT = 0
	if bT < bS {
		goto aE
	}
	bU = bT
aF:
	if A < 0 {
		goto aG
	}
	ah = A
aH:
	bV = a2 - ah
	if 1 <= bV {
		goto aI
	}
	x = -1
aJ:
	if x < 0 {
		goto k
	}
	ai = x + 1
	if ai == y {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = D & 32
	b2 = int32(uint32(D)>>2)&7 + -1
	switch b2 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	if Q == 0 {
		goto aM
	}
	if D&64 != 0 {
		goto aN
	}
	b7 = 28
aO:
	b8 = l1 + b7
aP:
	eH = *(*int32)(unsafe.Add(a, uint32(b8+ai<<2)))
	E = eH
N:
	h = x + 2
	switch base.I32_rotl(E+-58, int32(30)) {
	case 0:
		goto aQ
	default:
	case 8:
		goto O
	case 11:
		goto P
	case 16:
		goto aR
	}
aS:
	c6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if -1 < c6 {
		da = c6
		goto aT
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1801
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	c7 = *(*int32)(unsafe.Add(a, _consts[59]))
	if c7 != 0 {
		c9 = c7
		goto aU
	}
	c8 = 19950300
	*(*int32)(unsafe.Add(a, _consts[59])) = c8
	c9 = c8
aU:
	fn = Fn9384(m, c+171, 5, 16944977, c+96, c9)
	a = m.M
	if fn != 0 {
		goto aV
	}
	bw = 0
aW:
	*(*int32)(unsafe.Add(a, _consts[58])) = bw
	da = bw
aT:
	if da == 0 {
		A = h
		goto f
	}
	db = E + -67
	if 22 < uint32(db) {
		A = h
		goto f
	}
	if int32(1)<<(uint(db)%32)&4194329 == 0 {
		A = h
		goto f
	}
	dc = 0
	Y = Fn508(m, l2, dc)
	a = m.M
	if Y == dc {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	fq = m.G0
	au = fq - 16
	m.G0 = au
	bx = Fn1789(m, Y, au+12)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fr == 0 {
		goto aX
	}
	fs = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fs, 16876685)
	a = m.M
aX:
	m.G0 = au + 16
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	if de != 0 {
		goto Q
	}
	Fn2323(m, Y)
	a = m.M
Q:
	if bx != -1 {
		goto aY
	}
	df = 0
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*int32)(unsafe.Add(a, uint32(ft+88)))
	if dg == df {
		dh = df
		goto aZ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	dh = fu
aZ:
	if dh == 0 {
		goto R
	}
	r = d
	s = g
	t = e
	u = f
a:
	if b == 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ej {
		goto l
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek
	if ek != 0 {
		goto l
	}
	Fn2323(m, aT)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[57])))
	if gX != 0 {
		goto a0
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56]))) = b
a1:
	n = q
	i = r
	j = s
	k = t
	l = u
b:
	if i == 0 {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto m
	}
	Fn2323(m, i)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eo
	if eo != 0 {
		goto n
	}
	Fn2323(m, l)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto o
	}
	Fn2323(m, k)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = es
	if es != 0 {
		goto p
	}
	Fn2323(m, j)
	a = m.M
p:
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		aV = n
		goto j
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		aV = n
		goto j
	}
	Fn2323(m, v)
	a = m.M
	aV = n
	goto j
L:
	Fn2323(m, K)
	a = m.M
	v = bM
	goto e
ax:
	V = Fn4799(m, K)
	a = m.M
	if V != 0 {
		goto a2
	}
	O = 0
q:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto T
	}
	Fn2323(m, U)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		v = O
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		v = O
		goto e
	}
	bM = O
	goto L
a2:
	aZ = Fn2349(m, V, U)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		O = aZ
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		O = aZ
		goto q
	}
	Fn2323(m, V)
	a = m.M
	O = aZ
	goto q
az:
	bN = Fn2579(m, 36)
	a = m.M
	if bN != 0 {
		z = bN
		goto aA
	}
	ez = Fn4493(m)
	a = m.M
	b = ez
	goto aB
a3:
	r = G
	s = H
	t = I
	u = J
	goto a
d:
	gH = m.G0
	ef = 16
	aQ = gH - ef
	m.G0 = aQ
	gI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+87))))
	if gJ&ef != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l1
	gK = *(*int32)(unsafe.Add(a, _consts[15]))
	gL = Fn4454(m, gK, 16951253, aQ)
	a = m.M
	aR = -1
r:
	m.G0 = aQ + 16
	if aR < 0 {
		r = G
		s = H
		t = I
		u = J
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eg != 19646544 {
		goto a5
	}
	gU = Fn3254(m, b, C)
	a = m.M
	aS = gU
s:
	if 0 <= aS {
		d = G
		g = H
		e = I
		f = J
		a1 = S
		goto aC
	}
	goto a3
U:
	G = d
	H = g
	I = bD
	J = f
	S = x + 3
	C = bD
	goto d
c:
	G = d
	H = F
	I = e
	J = f
	S = h
	C = F
	goto d
t:
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if o != 0 {
		goto a6
	}
	dK = 0
	if b == dK {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto u
	}
	Fn2323(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	gd = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57])))
	if gd != 0 {
		goto a7
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56]))) = b
a8:
	n = q
	i = d
	j = dK
	k = e
	l = f
	goto b
v:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gb = m.G0
	dH = 16
	bB = gb - dH
	m.G0 = bB
	gc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	bC = Fn922(m, gc, dG, v, c)
	a = m.M
	m.G0 = bB + dH
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dI {
		n = bC
		i = d
		j = g
		k = e
		l = f
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dJ
	if dJ != 0 {
		n = bC
		i = d
		j = g
		k = e
		l = f
		goto b
	}
	Fn2323(m, R)
	a = m.M
	n = bC
	i = d
	j = g
	k = e
	l = f
	goto b
a9:
	ab = 0
	goto t
ba:
	r = d
	s = g
	t = e
	u = 0
	goto a
k:
	if w != 0 {
		goto bb
	}
	if b == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto w
	}
	Fn2323(m, az)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	fU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	if fU != 0 {
		goto bc
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56]))) = b
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dD {
		R = l1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dD + 1
	R = l1
	goto v
aD:
	bP = ag + y
	bQ = 0
	if bQ < bP {
		goto be
	}
	bR = bQ
bf:
	a2 = bR
	goto M
be:
	bR = bP
	goto bf
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bW = int32(uint32(a3)>>2) & 7
	if a3&32 == 0 {
		goto bg
	}
	if a3&64 != 0 {
		goto bh
	}
	bX = 28
bi:
	bY = l1 + bX
bj:
	bZ = -1
	b0 = Fn3378(m, bY+bW*ah, bW, bV, 37, 1)
	a = m.M
	if b0 == bZ {
		goto bk
	}
	b1 = b0 + ah
bl:
	x = b1
	goto aJ
aE:
	bU = bS
	goto aF
aG:
	ah = bU
	goto aH
bg:
	eB = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bY = eB
	goto bj
bh:
	bX = 20
	goto bi
bk:
	b1 = bZ
	goto bl
aL:
	if Q == 0 {
		goto bm
	}
	if D&64 != 0 {
		goto bn
	}
	b5 = 28
bo:
	b6 = l1 + b5
bp:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b6+ai<<1))))
	E = eF
	goto N
aK:
	if Q == 0 {
		goto bq
	}
	if D&64 != 0 {
		goto br
	}
	b3 = 28
bs:
	b4 = l1 + b3
bt:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b4+ai))))
	E = eD
	goto N
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(P)))
	b4 = eC
	goto bt
br:
	b3 = 20
	goto bs
bm:
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = eE
	goto bp
bn:
	b5 = 20
	goto bo
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	b8 = eG
	goto aP
aN:
	b7 = 20
	goto aO
P:
	if d == 0 {
		goto bu
	}
	G = d
	H = g
	I = e
	J = f
	S = h
	C = d
	goto d
O:
	if g != 0 {
		F = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 == 19900044 {
		goto bv
	}
	cs = 19900044
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+172)))
	if a8 != 0 {
		goto bw
	}
	a9 = a7
bx:
	if a9 != cs {
		goto by
	}
	bc = 1
X:
	if bc == 0 {
		goto Y
	}
bv:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e7 == 0 {
		goto Y
	}
	cE = 24
bz:
	fa = *(*int32)(unsafe.Add(a, uint32(l0+cE)))
	ab = fa
	goto t
aQ:
	if y <= h {
		goto Z
	}
	switch b2 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	if Q == 0 {
		goto bC
	}
	if D&64 != 0 {
		goto bD
	}
	ci = 28
bE:
	cj = l1 + ci
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(cj+h<<2)))
	a5 = eV
aa:
	if a5 != 122 {
		goto Z
	}
	if e != 0 {
		bD = e
		goto U
	}
	eW = m.G0
	ak = eW - 112
	m.G0 = ak
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ck == 19900044 {
		goto bG
	}
	eX = Fn2866(m, ck, 19900044)
	a = m.M
	if eX == 0 {
		goto ab
	}
bG:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eY == 0 {
		goto ab
	}
	cm = 24
bH:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+cm)))
	if a6 == 19619644 {
		goto x
	}
	if a6 != 0 {
		goto bI
	}
x:
	cn = 0
	e1 = Fn3307(m, cn, cn)
	a = m.M
	al = e1
ac:
	m.G0 = ak + 112
	if al != 0 {
		bD = al
		goto U
	}
	cp = 0
	if b == cp {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto y
	}
	Fn2323(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	e4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	if e4 != 0 {
		goto bJ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[56]))) = b
bK:
	n = q
	i = d
	j = g
	k = cp
	l = f
	goto b
aR:
	if f != 0 {
		G = d
		H = g
		I = e
		J = f
		S = h
		C = f
		goto d
	}
	eI = m.G0
	aj = eI - 112
	m.G0 = aj
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b9 == 19900044 {
		goto bL
	}
	eJ = Fn2866(m, b9, 19900044)
	a = m.M
	if eJ == 0 {
		goto ae
	}
bL:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eK == 0 {
		goto ae
	}
	cb = 24
bM:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+cb)))
	if a4 == 19619644 {
		goto z
	}
	if a4 != 0 {
		goto bN
	}
z:
	cc = 0
	eN = Fn3307(m, cc, cc)
	a = m.M
	X = eN
af:
	m.G0 = aj + 112
	if X == 0 {
		goto ba
	}
	G = d
	H = g
	I = e
	J = X
	S = h
	C = X
	goto d
bN:
	cd = 0
	eO = Fn7657(m, aj, 17038680, a4, l3)
	a = m.M
	if eO < cd {
		X = cd
		goto af
	}
	eP = Fn3310(m, aj)
	a = m.M
	X = eP
	goto af
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ca == 19898828 {
		goto bO
	}
	eL = Fn2866(m, ca, 19898828)
	a = m.M
	if eL == 0 {
		goto z
	}
bO:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eM == 0 {
		goto z
	}
	cb = 20
	goto bM
Z:
	switch E + -90 {
	case 0:
		goto O
	default:
		goto aS
	case 12:
		goto P
	}
bB:
	if Q == 0 {
		goto bP
	}
	if D&64 != 0 {
		goto bQ
	}
	cg = 28
bR:
	ch = l1 + cg
bS:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(ch+h<<1))))
	a5 = eT
	goto aa
bA:
	if Q == 0 {
		goto bT
	}
	if D&64 != 0 {
		goto bU
	}
	ce = 28
bV:
	cf = l1 + ce
bW:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cf+h))))
	a5 = eR
	goto aa
bT:
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	cf = eQ
	goto bW
bU:
	ce = 20
	goto bV
bP:
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	ch = eS
	goto bS
bQ:
	cg = 20
	goto bR
bC:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = eU
	goto bF
bD:
	ci = 20
	goto bE
bI:
	co = 0
	e2 = Fn7657(m, ak, 16980213, a6, l3)
	a = m.M
	if e2 < co {
		al = co
		goto ac
	}
	e3 = Fn3310(m, ak)
	a = m.M
	al = e3
	goto ac
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cl == 19898828 {
		goto bX
	}
	eZ = Fn2866(m, cl, 19898828)
	a = m.M
	if eZ == 0 {
		goto x
	}
bX:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if e0 == 0 {
		goto x
	}
	cm = 20
	goto bH
ad:
	goto bK
bJ:
	Fn2582(m, b)
	a = m.M
	goto ad
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if bd == 19898828 {
		goto ag
	}
	cy = 19898828
	be = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	if be != 0 {
		goto bY
	}
	bf = bd
bZ:
	if bf != cy {
		goto b0
	}
	bi = 1
ah:
	if bi != 0 {
		goto ag
	}
	ab = 0
	goto t
A:
	bc = bb
	goto X
bw:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if cv < 1 {
		bb = cu
		goto A
	}
	ba = a8 + 16
	cw = cv
b1:
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if e6 == cs {
		goto b2
	}
	cx = cw + -1
	if cx == 0 {
		bb = cu
		goto A
	}
	ba = ba + 4
	cw = cx
	goto b1
b3:
	bb = 0
	goto A
by:
	ct = *(*int32)(unsafe.Add(a, uint32(a9+128)))
	if ct != 0 {
		a9 = ct
		goto bx
	}
	goto b3
b2:
	bc = 1
	goto X
ag:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e9 == 0 {
		goto a9
	}
	cE = 20
	goto bz
B:
	bi = bh
	goto ah
bY:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if cB < 1 {
		bh = cA
		goto B
	}
	bg = be + 16
	cC = cB
b4:
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if e8 == cy {
		goto b5
	}
	cD = cC + -1
	if cD == 0 {
		bh = cA
		goto B
	}
	bg = bg + 4
	cC = cD
	goto b4
b6:
	bh = 0
	goto B
b0:
	cz = *(*int32)(unsafe.Add(a, uint32(bf+128)))
	if cz != 0 {
		bf = cz
		goto bZ
	}
	goto b6
b5:
	bi = 1
	goto ah
bu:
	cF = 18
	cG = 17
	cH = 16
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if bj == 19898828 {
		ao = cF
		ap = cG
		aq = cH
		goto h
	}
	cI = 19898828
	bk = *(*int32)(unsafe.Add(a, uint32(bj+172)))
	if bk != 0 {
		goto b7
	}
	bl = bj
b8:
	if bl != cI {
		goto b9
	}
	bo = 1
ai:
	if bo != 0 {
		ao = cF
		ap = cG
		aq = cH
		goto h
	}
	cO = 22
	cP = 21
	cQ = 20
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if bp == 19900044 {
		ao = cO
		ap = cP
		aq = cQ
		goto h
	}
	cR = 19900044
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	if bq != 0 {
		goto ca
	}
	br = bp
cb:
	if br != cR {
		goto cc
	}
	bu = 1
aj:
	if bu != 0 {
		ao = cO
		ap = cP
		aq = cQ
		goto h
	}
	cX = 0
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cX
	cY = c + 80
	fg = m.G0
	cZ = 16
	bv = fg - cZ
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cY
	fh = Fn9518(m, c+96, 16932939, cY)
	a = m.M
	m.G0 = bv + cZ
	c0 = c + 96
	c1 = Fn9540(m, c0)
	a = m.M
	if -1 < c1 {
		goto ce
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fj, 16876201)
	a = m.M
	ar = fi
cf:
	if ar == 0 {
		goto cg
	}
	G = ar
	H = g
	I = e
	J = f
	S = h
	C = ar
	goto d
h:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aq))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ao))))
	cX = fd<<8 | fe<<16 | ff
	goto cd
C:
	bo = bn
	goto ai
b7:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if cL < 1 {
		bn = cK
		goto C
	}
	bm = bk + 16
	cM = cL
ch:
	fb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fb == cI {
		goto ci
	}
	cN = cM + -1
	if cN == 0 {
		bn = cK
		goto C
	}
	bm = bm + 4
	cM = cN
	goto ch
cj:
	bn = 0
	goto C
b9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bl+128)))
	if cJ != 0 {
		bl = cJ
		goto b8
	}
	goto cj
ci:
	bo = 1
	goto ai
D:
	bu = bt
	goto aj
ca:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if cU < 1 {
		bt = cT
		goto D
	}
	bs = bq + 16
	cV = cU
ck:
	fc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fc == cR {
		goto cl
	}
	cW = cV + -1
	if cW == 0 {
		bt = cT
		goto D
	}
	bs = bs + 4
	cV = cW
	goto ck
cm:
	bt = 0
	goto D
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(br+128)))
	if cS != 0 {
		br = cS
		goto cb
	}
	goto cm
cl:
	bu = 1
	goto aj
cg:
	c3 = 0
	if b == c3 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c5
	if c5 != 0 {
		goto E
	}
	Fn2323(m, as)
	a = m.M
E:
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	fl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	if fl != 0 {
		goto cn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[56]))) = b
co:
	n = q
	i = c3
	j = g
	k = e
	l = f
	goto b
ce:
	c2 = 0
	fk = Fn3308(m, c0, c1, 1, c2, c2)
	a = m.M
	ar = fk
	goto cf
ak:
	goto co
cn:
	Fn2582(m, b)
	a = m.M
	goto ak
aV:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+171))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c+175))))
	bw = base.B2i32(fo^960049200|fp != 0)
	goto aW
R:
	if E != 71 {
		bz = bx
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16968501
	di = c + 32
	fv = m.G0
	dj = 16
	by = fv - dj
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = di
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Fn910(m, fw, v, 16963159, di)
	a = m.M
	m.G0 = by + dj
	if Z == 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	aa = Fn577(m, Z)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dl
	if dl != 0 {
		goto am
	}
	Fn2323(m, Z)
	a = m.M
am:
	if aa == 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	fx = m.G0
	av = fx - 16
	m.G0 = av
	dm = Fn1789(m, aa, av+12)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fy == 0 {
		goto cp
	}
	fz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fz, 16876685)
	a = m.M
cp:
	m.G0 = av + 16
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto an
	}
	Fn2323(m, aa)
	a = m.M
an:
	if dm != -1 {
		bz = dm
		goto al
	}
	dp = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*int32)(unsafe.Add(a, uint32(fA+88)))
	if dq == dp {
		dr = dp
		goto cq
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	dr = fB
cq:
	if dr != 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	bz = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if E == 70 {
		goto cr
	}
	ds = 16922495
cs:
	dt = 16
	fC = m.G0
	aw = fC - dt
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c + dt
	fD = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	du = Fn9516(m, c+96, 18, ds, fD)
	a = m.M
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+113))) = uint8(fE)
	m.G0 = aw + 16
	fF = m.G0
	dv = 16
	ax = fF - dv
	m.G0 = ax
	fG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if fH&dv != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = l1
	fI = *(*int32)(unsafe.Add(a, _consts[15]))
	fJ = Fn4454(m, fI, 16951253, ax)
	a = m.M
	ay = -1
F:
	m.G0 = ax + 16
	if ay <= -1 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	dw = c + 96
	if E == 67 {
		goto cu
	}
	bA = du
cv:
	if -1 < bA {
		dx = bA
		goto cw
	}
	fS = Fn9540(m, dw)
	a = m.M
	dx = fS
cw:
	dy = b + 20
	fT = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = 0
	dA = Fn3392(m, b, dw, dx, 1, dz, dz)
	a = m.M
	if -1 < dA {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fT
cx:
	if 0 <= dA {
		A = h
		w = h
		goto f
	}
	r = d
	s = g
	t = e
	u = f
	goto a
aY:
	if 999 < bx {
		A = h
		goto f
	}
	goto R
cr:
	ds = 16933370
	goto cs
ct:
	if w < 0 {
		goto cy
	}
	if w <= x {
		goto cz
	}
cy:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[2]))
	fM = Fn4454(m, fL, 16788629, fK)
	a = m.M
	ay = -1
	goto F
cz:
	fN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(x <= fN) {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[2]))
		fQ = Fn4454(m, fP, 16789592, fO)
		a = m.M
		ay = -1
		goto F
	}
	fR = Fn3258(m, b, l1, w, x)
	a = m.M
	ay = fR
	goto F
cu:
	bA = du + -2
	goto cv
bb:
	fW = m.G0
	dE = 16
	aB = fW - dE
	m.G0 = aB
	fX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+87))))
	if fY&dE != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	fZ = *(*int32)(unsafe.Add(a, _consts[15]))
	f0 = Fn4454(m, fZ, 16951253, aB)
	a = m.M
	aC = -1
G:
	m.G0 = aB + 16
	if aC < 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	dF = Fn3264(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57])))
	if f9 != 0 {
		goto cB
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56]))) = b
cC:
	if dF != 0 {
		R = dF
		goto v
	}
	n = 0
	i = d
	j = g
	k = e
	l = f
	goto b
W:
	goto bd
bc:
	Fn2582(m, b)
	a = m.M
	goto W
cA:
	if w < 0 {
		goto cD
	}
	if w <= y {
		goto cE
	}
cD:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[2]))
	f3 = Fn4454(m, f2, 16788629, f1)
	a = m.M
	aC = -1
	goto G
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(y <= f4) {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[2]))
		f7 = Fn4454(m, f6, 16789592, f5)
		a = m.M
		aC = -1
		goto G
	}
	f8 = Fn3258(m, b, l1, w, y)
	a = m.M
	aC = f8
	goto G
cB:
	Fn2582(m, b)
	a = m.M
	goto cC
a6:
	if ab == 19619644 {
		F = o
		goto c
	}
	if ab == 0 {
		F = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	dN = 0
	p = Fn920(m, 19723512, c+96, -2147483646, dN)
	a = m.M
	if p == dN {
		goto ao
	}
	if p == 19619644 {
		goto ao
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if gf&16 != 0 {
		goto ap
	}
	gg = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gg
	gh = *(*int32)(unsafe.Add(a, _consts[15]))
	gi = Fn4454(m, gh, 17026225, c+64)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		N = o
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		N = o
		goto i
	}
	Fn2323(m, p)
	a = m.M
	N = o
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if d4 <= 1073741823 {
		goto cF
	}
	d5 = 0
	if b == d5 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d6 {
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d7
	if d7 != 0 {
		goto H
	}
	Fn2323(m, aK)
	a = m.M
H:
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[57])))
	if gB != 0 {
		goto cG
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gC
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56]))) = b
cH:
	n = q
	i = d
	j = d5
	k = e
	l = f
	goto b
V:
	goto a8
a7:
	Fn2582(m, b)
	a = m.M
	goto V
ap:
	if p != 19619644 {
		goto cI
	}
	dR = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < dR {
		F = o
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, _consts[32])) = dS
	if dS != 0 {
		F = o
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	F = o
	goto c
ao:
	if p == 0 {
		N = o
		goto i
	}
	goto ap
cI:
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto ar
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto ar
	}
	Fn2323(m, o)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 17031055
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 17031056
	dV = c + 48
	gj = 0
	gk = m.G0
	ac = gk - 16
	m.G0 = ac
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if p == gj {
		goto cJ
	}
	L = Fn2348(m, p, 16913575)
	a = m.M
	if L != 0 {
		goto cK
	}
	B = 0
g:
	m.G0 = ac + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto as
	}
	Fn2323(m, p)
	a = m.M
as:
	if B != 0 {
		goto cL
	}
	d1 = 0
	if b == d1 {
		goto at
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto I
	}
	Fn2323(m, aI)
	a = m.M
I:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57])))
	if gw != 0 {
		goto cM
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56]))) = b
cN:
	n = q
	i = d
	j = d1
	k = e
	l = f
	goto b
cJ:
	dW = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if dW == 0 {
		goto cO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	if gl != 0 {
		B = 0
		goto g
	}
cO:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, aG, gn, 16896653)
	a = m.M
	B = gm
	goto g
cK:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dV
	gp = Fn2373(m, L)
	a = m.M
	if gp != 0 {
		goto cP
	}
	gq = *(*int32)(unsafe.Add(a, uint32(L+4)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = gr
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[15]))
	gu = Fn4459(m, aG, gt, 16904163, ac)
	a = m.M
	aH = gs
cQ:
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		B = aH
		goto g
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		B = aH
		goto g
	}
	Fn2323(m, L)
	a = m.M
	B = aH
	goto g
cP:
	gv = Fn910(m, aG, L, 16807334, dV)
	a = m.M
	aH = gv
	goto cQ
cL:
	gy = *(*int32)(unsafe.Add(a, uint32(B+4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy+87))))
	if gz&16 != 0 {
		F = B
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, gA, 16878456)
	a = m.M
	N = B
	goto i
at:
	goto cN
cM:
	Fn2582(m, b)
	a = m.M
	goto at
cF:
	d8 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 == 0 {
		goto cR
	}
	d9 = 0
	if b == d9 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto J
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto J
	}
	Fn2323(m, aM)
	a = m.M
J:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57])))
	if gD != 0 {
		goto cS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[56]))) = b
cT:
	n = q
	i = d
	j = d9
	k = e
	l = f
	goto b
aq:
	goto cH
cG:
	Fn2582(m, b)
	a = m.M
	goto aq
cR:
	Fn2323(m, N)
	a = m.M
	ec = 0
	if b == ec {
		goto av
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto K
	}
	Fn2323(m, aO)
	a = m.M
K:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	gF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[57])))
	if gF != 0 {
		goto cU
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[57]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[56]))) = b
cV:
	n = q
	i = d
	j = ec
	k = e
	l = f
	goto b
au:
	goto cT
cS:
	Fn2582(m, b)
	a = m.M
	goto au
av:
	goto cV
cU:
	Fn2582(m, b)
	a = m.M
	goto av
a4:
	if w < 0 {
		goto cW
	}
	if w <= x {
		goto cX
	}
cW:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[2]))
	gO = Fn4454(m, gN, 16788629, gM)
	a = m.M
	aR = -1
	goto r
cX:
	gP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(x <= gP) {
		gQ = 0
		gR = *(*int32)(unsafe.Add(a, _consts[2]))
		gS = Fn4454(m, gR, 16789592, gQ)
		a = m.M
		aR = -1
		goto r
	}
	gT = Fn3258(m, b, l1, w, x)
	a = m.M
	aR = gT
	goto r
a5:
	if eg == 19610276 {
		gV = Fn1829(m, b, C, 10, 0)
		a = m.M
		aS = gV
		goto s
	}
	ad = Fn2333(m, C)
	a = m.M
	if ad == 0 {
		aS = -1
		goto s
	}
	gW = Fn3254(m, b, ad)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei
	if ei != 0 {
		goto aw
	}
	Fn2323(m, ad)
	a = m.M
aw:
	aS = gW
	goto s
S:
	goto a1
a0:
	Fn2582(m, b)
	a = m.M
	goto S
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dS, d, dT, bw, aJ, k, aK, W, bx, o, p, by, bz, bA, aL, w int32
	var bB, bC, dU, dV, f, dW, X, dX, Y, dY, bD, Z, dZ, aM, x, bE int32
	var bF, bG, bH, aN, bI, bJ, bK, aO, bL, bM, d0, E, bN, d1, d2, d3 int32
	var q, d4, d5, d6, bO, d7, aP, bP, F, aQ, aR, bQ, bR, bS, bT, bU int32
	var aa, aS, y, bV, d8, d9, g, ea, ab, eb, ac, ec, bW, ad, ed, aT int32
	var z, bX, bY, bZ, b0, aU, b1, b2, b3, aV, b4, b5, ee, G, b6, ef int32
	var eg, eh, r, ei, ej, ek, b7, el, aW, b8, b9, aX, ca, cb, aY, cc int32
	var em, cd, H, I, J, K, L, aZ, a0, a1, a2, a3, a4, en, eo, ep int32
	var eq, ce, cf, N, a5, er, cg, ch, ae, ci, cj, af, ck, cl, cm, ag int32
	var j, s, a6, a7, a8, h, cn, es, et, eu, ev, co, ew, ex, cp, ey int32
	var ah, a9, ez, eA, eB, eC, O, eD, eE, A, eF, eG, ba, eH, cq, eI int32
	var eJ, eK, B, cr, cs, l, e, eL, ai, bb, eM, eN, eO, eP, P, eQ int32
	var eR, eS, eT, ct, aj, cu, cv, cw, ak, cx, cy, cz, al, cA, cB, cC int32
	var am, cD, cE, cF, an, cG, cH, cI, ao, cJ, cK, cL, ap, cM, cN, cO int32
	var aq, cP, cQ, cR, ar, cS, cT, cU, as, cV, cW, at, eU, cX, bc, au int32
	var bd, be, bf, av, cY, aw, ax, eV, ay, bg, eW, eX, bh, eY, eZ, az int32
	var e0, e1, aA, cZ, c0, bi, c1, c2, e2, e3, c3, e4, bj, bk, Q, e5 int32
	var t, i, e6, e7, c4, c5, c6, c7, bl, c8, c9, da, db, e8, e9, fa int32
	var c, dc, aB, dd, bm, de, df, bn, R, fb, fc, S, dg, aC, fd, fe int32
	var dh, di, ff, C, dj, fg, fh, dk, dl, dm, dn, do, dp, aD, dq, fi int32
	var aE, fj, bo, fk, dr, ds, bp, dt, du, fl, bq, fm, dv, fn, fo, fp int32
	var fq, br, T, fr, fs, dw, dx, bs, ft, fu, fv, fw, D, fx, fy, dy int32
	var dz, dA, U, bt, dB, dC, fz, aF, dD, aG, dE, dF, aH, fA, u, fB int32
	var fC, fD, v, fE, dG, fF, dH, V, dI, dJ, dK, dL, dM, dN, bu, fG int32
	var aI, dO, dP, n, dQ, bv, dR, fH, fI, b int32
	_, _, _, _, _, _, _, _ = d7, el, ev, eK, e0, fa, fq, fI
	dS = m.G0
	d = dS - 64
	m.G0 = d
	if l2 != 0 {
		goto X
	}
	bw = 0
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	k = -1
	aK = l1 + 16
	if aK == 0 {
		goto B
	}
	if l2 != 0 {
		goto B
	}
	if uint32(aJ+-1) < 6 {
		o = aK
		goto Z
	}
B:
	W = 0
	bx = Fn4625(m, aK, aJ, l2, W, 19911364, 1, 6, W, W, d+32)
	a = m.M
	if bx == W {
		b = k
		goto a
	}
	o = bx
Z:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	by = bw + aJ
	bz = by + -1
	if bz != 0 {
		goto aa
	}
	bA = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
	aL = 0
	a0 = 19619644
	a1 = bA
	a2 = aL
	a3 = aL
	a4 = aL
ab:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	if ep != 0 {
		goto ac
	}
	ag = 1
	j = a0
	s = en
	a6 = a1
	a7 = a2
	a8 = a3
	h = a4
C:
	if j != 19619644 {
		goto ad
	}
	l = 19722160
d:
	e = -1
	eL = m.G0
	ai = eL - 16
	m.G0 = ai
	bb = Fn3380(m, l, ai+12)
	a = m.M
	if bb != 0 {
		goto ae
	}
	P = 0
D:
	m.G0 = ai + 16
	if P == 0 {
		b = e
		goto a
	}
	if h == 0 {
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch eQ {
	case 0:
		goto e
	default:
	case 10:
		goto af
	case 13:
		goto ag
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	fH = *(*int32)(unsafe.Add(a, _consts[2]))
	fI = Fn4454(m, fH, 16834924, d)
	a = m.M
	b = e
a:
	m.G0 = d + 64
	return b
X:
	dT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bw = dT
	goto Y
aa:
	w = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if w != 0 {
		goto ah
	}
	F = 0
	aQ = bz
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aR != 0 {
		goto aj
	}
	aa = 19619644
	aS = aQ
ak:
	y = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if y != 0 {
		goto al
	}
	b9 = aS
	aX = 0
am:
	ca = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ca == 0 {
		cc = 0
		goto an
	}
	cb = 0
	aY = Fn2345(m, ca)
	a = m.M
	if aY < cb {
		b = k
		goto a
	}
	if uint32(b9) < 2 {
		H = aa
		I = F
		J = cb
		K = aY
		L = aX
		goto l
	}
	cc = aY
an:
	em = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cd = Fn2345(m, em)
	a = m.M
	if cd < 0 {
		b = k
		goto a
	}
	H = aa
	I = F
	J = cd
	K = cc
	L = aX
l:
	aZ = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	if I == 0 {
		a0 = H
		a1 = aZ
		a2 = J
		a3 = K
		a4 = L
		goto ab
	}
	ag = 0
	j = H
	s = I
	a6 = aZ
	a7 = J
	a8 = K
	h = L
	goto C
E:
	bU = 0
	H = bR
	I = bS
	J = bU
	K = bU
	L = bT
	goto l
ah:
	bB = 19619644
	bC = 0
	if w == bB {
		aP = bC
		goto F
	}
	dU = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+87))))
	if dV&16 == 0 {
		goto ao
	}
	f = Fn3380(m, w, d+60)
	a = m.M
	if f == 0 {
		b = k
		goto a
	}
	if f&3 == 0 {
		x = f
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dW != 0 {
		goto ap
	}
	bN = f - f
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bN == d1 {
		aP = f
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d2, 16842662)
	a = m.M
	b = k
	goto a
F:
	bP = by + -2
	if bP == 0 {
		bR = bB
		bS = aP
		bT = bC
		goto E
	}
	F = aP
	aQ = bP
	goto ai
ao:
	d3 = m.G0
	q = d3 - 16
	m.G0 = q
	d4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if w != 19619644 {
		goto ar
	}
	bO = 16896318
as:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(q))) = 16843404
	d7 = Fn4454(m, d4, 16823403, q)
	a = m.M
	m.G0 = q + 16
	b = k
	goto a
g:
	bN = E - f
	goto aq
f:
	bE = x + -5
	bF = x + -4
at:
	bG = 4
	bH = bE + bG
	aN = bF + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aN)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aN
		goto at
	}
	bK = bH
	aO = aN
au:
	bL = 1
	bM = bK + bL
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if d0 != 0 {
		bK = bM
		aO = aO + bL
		goto au
	}
	E = bM
	goto g
ap:
	X = f + 1
	if X&3 == 0 {
		x = X
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dX == 0 {
		E = X
		goto g
	}
	Y = f + 2
	if Y&3 == 0 {
		x = Y
		goto f
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dY == 0 {
		E = Y
		goto g
	}
	bD = 3
	Z = f + bD
	if Z&bD == 0 {
		x = Z
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dZ == 0 {
		E = Z
		goto g
	}
	aM = f + 4
	if aM&3 != 0 {
		E = aM
		goto g
	}
	x = aM
	goto f
ar:
	d5 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	bO = d6
	goto as
aj:
	bQ = aQ + -1
	if bQ != 0 {
		aa = aR
		aS = bQ
		goto ak
	}
	bR = aR
	bS = F
	bT = 0
	goto E
al:
	bV = 0
	if y == 19619644 {
		aW = bV
		goto G
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+87))))
	if d9&16 == 0 {
		goto av
	}
	g = Fn3380(m, y, d+60)
	a = m.M
	if g == 0 {
		b = k
		goto a
	}
	if g&3 == 0 {
		z = g
		goto h
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ea != 0 {
		goto aw
	}
	b6 = g - g
ax:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if b6 == ef {
		aW = g
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eg, 16842662)
	a = m.M
	b = k
	goto a
G:
	b8 = aS + -1
	if b8 != 0 {
		b9 = b8
		aX = aW
		goto am
	}
	H = aa
	I = F
	J = bV
	K = 0
	L = aW
	goto l
av:
	eh = m.G0
	r = eh - 16
	m.G0 = r
	ei = *(*int32)(unsafe.Add(a, _consts[15]))
	if y != 19619644 {
		goto ay
	}
	b7 = 16896318
az:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17028286
	*(*int32)(unsafe.Add(a, uint32(r))) = 16843404
	el = Fn4454(m, ei, 16823403, r)
	a = m.M
	m.G0 = r + 16
	b = k
	goto a
i:
	b6 = G - g
	goto ax
h:
	bX = z + -5
	bY = z + -4
aA:
	bZ = 4
	b0 = bX + bZ
	aU = bY + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = -2139062144
	if (16843008-b1|b1)&b2 == b2 {
		bX = b0
		bY = aU
		goto aA
	}
	b3 = b0
	aV = aU
aB:
	b4 = 1
	b5 = b3 + b4
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ee != 0 {
		b3 = b5
		aV = aV + b4
		goto aB
	}
	G = b5
	goto i
aw:
	ab = g + 1
	if ab&3 == 0 {
		z = ab
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eb == 0 {
		G = ab
		goto i
	}
	ac = g + 2
	if ac&3 == 0 {
		z = ac
		goto h
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ec == 0 {
		G = ac
		goto i
	}
	bW = 3
	ad = g + bW
	if ad&bW == 0 {
		z = ad
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ed == 0 {
		G = ad
		goto i
	}
	aT = g + 4
	if aT&3 != 0 {
		G = aT
		goto i
	}
	z = aT
	goto h
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	b7 = ek
	goto az
ac:
	eq = 0
	ce = 1
	cf = *(*int32)(unsafe.Add(a, _consts[62]))
	N = Fn3310(m, 16930621)
	a = m.M
	if N != 0 {
		goto aC
	}
	cm = -1
aD:
	if cm != 0 {
		b = -1
		goto a
	}
	ag = ce
	j = a0
	s = eq
	a6 = a1
	a7 = a2
	a8 = a3
	h = a4
	goto C
aC:
	a5 = 0
	er = *(*int32)(unsafe.Add(a, _consts[23]))
	if cf != 0 {
		goto aE
	}
	cg = er
aF:
	ch = 0
	ae = Fn3700(m, N, cg, ce, ch, ch)
	a = m.M
	if ae != 0 {
		goto aG
	}
	af = -1
m:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto H
	}
	Fn2323(m, N)
	a = m.M
H:
	cm = af
	goto aD
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		af = a5
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		af = a5
		goto m
	}
	Fn2323(m, ae)
	a = m.M
	af = a5
	goto m
aE:
	cg = cf
	goto aF
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(j+4)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if es&16 == 0 {
		et = *(*int32)(unsafe.Add(a, uint32(cn+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = et
		eu = *(*int32)(unsafe.Add(a, _consts[15]))
		ev = Fn4454(m, eu, 16823475, d+16)
		a = m.M
		b = -1
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	ew = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
	if ew == 0 {
		l = j
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[64])))
	if ex == 0 {
		l = j
		goto d
	}
	cp = -1
	ey = m.G0
	ah = ey - 16
	m.G0 = ah
	a9 = Fn3380(m, j, ah+12)
	a = m.M
	if a9 != 0 {
		goto aH
	}
	O = 0
I:
	m.G0 = ah + 16
	if O == 0 {
		b = cp
		goto a
	}
	eD = 0
	eE = m.G0
	A = eE - 16
	m.G0 = A
	eF = *(*int32)(unsafe.Add(a, _consts[5]))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[65])))
	if O != 0 {
		goto aI
	}
	ba = 16795051
aJ:
	eH = Fn2030(m, eG, ba, A+12)
	a = m.M
	if eH < 0 {
		B = eD
		goto J
	}
	cq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cq != 0 {
		B = cq
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[66]))
	eK = Fn4454(m, eJ, 17023042, A)
	a = m.M
	B = eI
J:
	m.G0 = A + 16
	if B == 0 {
		b = cp
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		l = j
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		l = j
		goto d
	}
	Fn2323(m, B)
	a = m.M
	l = j
	goto d
aH:
	ez = Fn9540(m, a9)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ez == eA {
		O = a9
		goto I
	}
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eC, 16842662)
	a = m.M
	O = eB
	goto I
aI:
	ba = O
	goto aJ
ae:
	eM = Fn9540(m, bb)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if eM == eN {
		P = bb
		goto D
	}
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eP, 16842662)
	a = m.M
	P = eO
	goto D
e:
	ct = l0 + 20
	aj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aj == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto n
	}
	Fn2323(m, aj)
	a = m.M
n:
	cw = l0 + 24
	ak = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ak == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto o
	}
	Fn2323(m, ak)
	a = m.M
o:
	cz = l0 + 28
	al = *(*int32)(unsafe.Add(a, uint32(cz)))
	if al == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto p
	}
	Fn2323(m, al)
	a = m.M
p:
	cC = l0 + 32
	am = *(*int32)(unsafe.Add(a, uint32(cC)))
	if am == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	if cE != 0 {
		goto q
	}
	Fn2323(m, am)
	a = m.M
q:
	cF = l0 + 36
	an = *(*int32)(unsafe.Add(a, uint32(cF)))
	if an == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto r
	}
	Fn2323(m, an)
	a = m.M
r:
	cI = l0 + 68
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ao == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto s
	}
	Fn2323(m, ao)
	a = m.M
s:
	cL = l0 + 76
	ap = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ap == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto t
	}
	Fn2323(m, ap)
	a = m.M
t:
	cO = l0 + 84
	aq = *(*int32)(unsafe.Add(a, uint32(cO)))
	if aq == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto u
	}
	Fn2323(m, aq)
	a = m.M
u:
	cR = l0 + 40
	ar = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ar == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto v
	}
	Fn2323(m, ar)
	a = m.M
v:
	cU = l0 + 96
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	if as == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		goto w
	}
	Fn2323(m, as)
	a = m.M
w:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = at
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = at
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = at
	eU = *(*int32)(unsafe.Add(a, _consts[67]))
	if ag&base.B2i32(eU != at) != 1 {
		goto aK
	}
	cX = 19697868
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = cX
	bi = cX
K:
	c1 = Fn3380(m, bi, 0)
	a = m.M
	if c1 != 0 {
		bk = c1
		goto L
	}
	b = e
	goto a
af:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if eT != 0 {
		goto k
	}
	goto e
ag:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch eR {
	case 0:
		goto e
	default:
		goto k
	case 10:
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if eS == 0 {
		goto e
	}
	goto k
L:
	Q = 0
	e5 = m.G0
	t = e5 - 32
	m.G0 = t
	i = Fn4105(m, bk)
	a = m.M
	if i == Q {
		c = Q
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if e6 != 19637168 {
		goto aL
	}
	c = i
b:
	m.G0 = t + 32
	if c != 0 {
		goto aM
	}
	dc = l0 + 24
	aB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aB == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dd {
		b = e
		goto a
	}
	bm = -1
	de = dd + bm
	*(*int32)(unsafe.Add(a, uint32(aB))) = de
	if de != 0 {
		b = bm
		goto a
	}
	Fn2323(m, aB)
	a = m.M
	b = bm
	goto a
aN:
	c2 = Fn9540(m, s)
	a = m.M
	if -1 < c2 {
		goto aO
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, e3, 16876201)
	a = m.M
	bj = e2
aP:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bj
	if bj == 0 {
		b = e
		goto a
	}
	bk = s
	goto L
aK:
	if ag != 0 {
		goto aQ
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au == 0 {
		aw = bc
		ax = au
		goto x
	}
	if au != bc&255 {
		aw = bc
		ax = au
		goto x
	}
	bd = s + 1
	be = 16905259
aR:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if av == 0 {
		aw = bf
		ax = av
		goto x
	}
	cY = 1
	if av == bf&255 {
		bd = bd + cY
		be = be + cY
		goto aR
	}
	aw = bf
	ax = av
x:
	if ax-aw&255 != 0 {
		goto aS
	}
aQ:
	eV = m.G0
	ay = eV - 16
	m.G0 = ay
	bg = Fn9399(m, 14)
	a = m.M
	if bg == 0 {
		goto aT
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if eW != 0 {
		goto aU
	}
aT:
	eX = Fn2583(m, 17480116)
	a = m.M
	az = eX
aV:
	if az != 0 {
		goto aW
	}
aX:
	e0 = Fn4493(m)
	a = m.M
	aA = 0
aY:
	m.G0 = ay + 16
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aA
	if aA != 0 {
		bi = aA
		goto K
	}
	b = e
	goto a
aS:
	cZ = l0 + 24
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 0 {
		goto aN
	}
	bi = c0
	goto K
aW:
	e1 = Fn3305(m, az, -1)
	a = m.M
	Fn2578(m, az)
	a = m.M
	aA = e1
	goto aY
aU:
	bh = 0
	eY = Fn5818(m, bg, ay+12, bh, bh, 2)
	a = m.M
	if eY < bh {
		goto aX
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = eZ
	goto aV
aO:
	c3 = 0
	e4 = Fn3308(m, s, c2, 1, c3, c3)
	a = m.M
	bj = e4
	goto aP
aM:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = df + 1
aZ:
	*(*uint8)(unsafe.Add(a, uint32(l0+49))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(l0+48))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 8192
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l
	bn = l0 + 36
	R = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h != 0 {
		goto a0
	}
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(fb)
	fc = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+50))) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 0
a2:
	if R == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto y
	}
	Fn2323(m, R)
	a = m.M
y:
	do = 0
a3:
	if do < 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dp + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = p
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dq = 19904408
	fi = m.G0
	aE = fi - 16
	m.G0 = aE
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+85))))
	if fj&2 == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aD+448)))
	if bo == 0 {
		goto a5
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bo+44)))
	if fk == dq {
		br = bo
		goto N
	}
a5:
	dr = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+8)))
	if ds < 2 {
		goto M
	}
	bp = dr + 20
	dt = ds + -1
a6:
	du = *(*int32)(unsafe.Add(a, uint32(bp)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(du+85))))
	if fl&2 == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(du+448)))
	if bq == 0 {
		goto O
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bq+44)))
	if fm == dq {
		br = bq
		goto N
	}
O:
	dv = dt + -1
	if dv != 0 {
		bp = bp + 4
		dt = dv
		goto a6
	}
M:
	fn = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = fn
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[15]))
	fq = Fn4454(m, fp, 16899538, aE)
	a = m.M
	br = fo
N:
	m.G0 = aE + 16
	T = *(*int32)(unsafe.Add(a, uint32(br+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = T
	fr = Fn8089(m, l0, c, P)
	a = m.M
	if fr != 0 {
		goto z
	}
	fs = Fn8090(m, l0, c, P)
	a = m.M
	if fs != 0 {
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto P
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto P
	}
	Fn2323(m, c)
	a = m.M
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(T+32)))
	if bs == ft {
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(T+36)))
	if bs == fu {
		goto Q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if bs != fv {
		goto j
	}
Q:
	fw = Fn2340(m, p, 19719496, d+56)
	a = m.M
	if fw < 0 {
		b = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if D == 0 {
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(D+4)))
	fy = *(*int32)(unsafe.Add(a, uint32(T+48)))
	if fx != fy {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = D
j:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = p
	dA = 0
	U = Fn920(m, 19720720, d+60, -2147483647, dA)
	a = m.M
	if U == dA {
		b = e
		goto a
	}
	bt = Fn2345(m, U)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		goto R
	}
	Fn2323(m, U)
	a = m.M
R:
	if bt < 0 {
		b = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+53))) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(bt)
	fz = m.G0
	aF = fz - 16
	m.G0 = aF
	dD = Fn2340(m, p, 19719548, aF+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dE {
		goto A
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dF
	if dF != 0 {
		goto A
	}
	Fn2323(m, aG)
	a = m.M
A:
	m.G0 = aF + 16
	if dD < 0 {
		b = e
		goto a
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0+54))) = uint8(dD)
	fA = m.G0
	u = fA - 16
	m.G0 = u
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if fB == aH {
		n = aH
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if fC == 0 {
		n = aH
		goto c
	}
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(fD)
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if v != 0 {
		goto a8
	}
	fE = 0
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	fF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if fE < fF {
		goto a9
	}
	Fn4467(m, dG, 16798682)
	a = m.M
	n = -1
c:
	m.G0 = u + 16
	if n < 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 1
	b = 0
	goto a
aL:
	e7 = Fn2340(m, i, 19705204, t+28)
	a = m.M
	if -1 < e7 {
		goto ba
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		c = Q
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		c = Q
		goto b
	}
	Fn2323(m, i)
	a = m.M
	c = Q
	goto b
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if c6 == 0 {
		c = i
		goto b
	}
	c7 = Fn2345(m, c6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(t)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c8 {
		goto S
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = c9
	if c9 != 0 {
		goto S
	}
	Fn2323(m, bl)
	a = m.M
S:
	if !(c7 <= 0) {
		c = i
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db != 0 {
		goto T
	}
	Fn2323(m, i)
	a = m.M
T:
	if c7 != 0 {
		c = 0
		goto b
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	fa = Fn4454(m, e9, 16880572, t)
	a = m.M
	c = e8
	goto b
z:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		b = e
		goto a
	}
	bv = -1
	dR = dQ + bv
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		b = bv
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = bv
	goto a
a0:
	S = Fn3310(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn))) = S
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = R
		do = -1
		goto a3
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+51))) = uint8(aC)
	fd = base.B2i32(dg == aC)
	*(*uint8)(unsafe.Add(a, uint32(l0+50))) = uint8(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(base.B2i32(fe != aC))
	if dg == aC {
		goto a1
	}
	dh = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if dh&32 == 0 {
		goto bb
	}
	if dh&64 != 0 {
		goto bc
	}
	di = 28
bd:
	C = S + di
be:
	dj = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(dj))) = C
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if fg != 10 {
		dl = C
		goto bf
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if fh != 0 {
		goto bg
	}
	dk = 0
bh:
	dl = dk
bf:
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl
	goto a2
bb:
	ff = *(*int32)(unsafe.Add(a, uint32(S+28)))
	C = ff
	goto be
bc:
	di = 20
	goto bd
bg:
	dk = C
	goto bh
a7:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto j
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
	goto j
a8:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dH + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v
	V = Fn920(m, 19722660, u+4, -2147483647, 0)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto U
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto U
	}
	Fn2323(m, v)
	a = m.M
U:
	if V != 0 {
		goto bj
	}
	n = -1
	goto c
a9:
	Fn4467(m, dG, 16930704)
	a = m.M
	n = -1
	goto c
bj:
	dK = Fn2344(m, V, 19674560, 2)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto V
	}
	Fn2323(m, V)
	a = m.M
V:
	dN = 0
	if !(dN <= dK) {
		n = -1
		goto c
	}
	if dK != 0 {
		n = dN
		goto c
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(bu)
	fG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19674560
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fG
	aI = Fn920(m, 19721116, u+8, -2147483646, bu)
	a = m.M
	if aI == bu {
		n = -1
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto W
	}
	Fn2323(m, aI)
	a = m.M
W:
	n = 0
	goto c
}
func Fn8530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, dq, c, U, V, dr, ds, a9, j, ba, bb, bc, bd, be, aJ, bf int32
	var dt, bg, du, b, dv, f, dw, W, dx, X, dy, bh, Y, dz, aK, x int32
	var bi, bj, bk, bl, aL, bm, bn, bo, aM, bp, bq, dA, E, br, dB, g int32
	var dC, Z, dD, aa, dE, bs, ab, dF, aN, y, bt, bu, bv, bw, aO, bx int32
	var by, bz, aP, bA, bB, dG, F, bC, dH, h, dI, ac, dJ, ad, dK, bD int32
	var ae, dL, aQ, z, bE, bF, bG, bH, aR, bI, bJ, bK, aS, bL, bM, dM int32
	var G, bN, dN, i, dO, af, dP, ag, dQ, bO, ah, dR, aT, A, bP, bQ int32
	var bR, bS, aU, bT, bU, bV, aV, bW, bX, dS, H, bY, dT, bZ, b0, dU int32
	var B, dV, dW, b1, b2, ai, aW, aj, b3, aX, aY, aZ, ak, b4, al, am int32
	var b5, dX, I, an, l, b6, dY, dZ, J, d0, b7, b8, b9, d1, d2, K int32
	var d3, ca, cb, cc, d4, d5, L, d6, cd, ce, cf, d7, d8, N, d9, cg int32
	var ch, k, ea, a0, ci, cj, ao, ck, eb, C, ap, a1, ec, cl, cm, cn int32
	var ed, co, ee, d, ef, aq, cp, cq, cr, eg, eh, n, ei, ar, cs, ct int32
	var cu, ej, ek, o, el, as, cv, cw, em, p, en, at, cx, cy, eo, q int32
	var ep, au, cz, cA, eq, r, er, av, cB, cC, es, s, et, aw, cD, cE int32
	var eu, t, ev, ax, cF, cG, ew, u, ex, ay, cH, cI, ey, v, ez, az int32
	var cJ, cK, eA, w, eB, aA, cL, cM, cN, cO, cP, eC, eD, cQ, cR, cS int32
	var eE, eF, cT, cU, eG, O, eH, a2, cV, a3, eI, cW, eJ, P, aB, eK int32
	var cX, eL, cY, cZ, c0, c1, eM, a4, Q, c2, c3, aC, c4, c5, eN, R int32
	var aD, c6, a5, c7, c8, c9, eO, eP, S, aE, da, db, a6, dc, dd, aF int32
	var de, eQ, D, aG, a7, eR, df, dg, dh, eS, di, eT, e, eU, aH, dj int32
	var dk, dl, a8, dm, dn, do, dp, T int32
	_, _, _, _, _, _, _ = dv, dW, dX, ea, eH, eJ, eM
	aI = 0
	dq = m.G0
	c = dq - 16
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
	if V == aI {
		goto Q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30]))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31]))) = ds + -1
	Fn2386(m, V)
	a = m.M
	j = V
R:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+3836)))
	bd = bc + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	aJ = j + -8
	*(*int32)(unsafe.Add(a, uint32(be))) = aJ
	bf = j + -4
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = be | dt&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = ba
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ba
	bg = bb + 3824
	du = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = aJ
	b = j
S:
	if b == 0 {
		T = aI
		goto n
	}
	dv = 19554004
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	if f&3 == 0 {
		x = f
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dw != 0 {
		goto T
	}
	br = f - f
U:
	if br != 1 {
		goto b
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if dB < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g&3 == 0 {
		y = g
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dC != 0 {
		goto V
	}
	bC = g - g
W:
	if bC != 1 {
		goto b
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if dH < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	if h&3 == 0 {
		z = h
		goto h
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dI != 0 {
		goto X
	}
	bN = h - h
Y:
	if bN != 1 {
		goto b
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if dN < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	if i&3 == 0 {
		A = i
		goto i
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dO != 0 {
		goto Z
	}
	bY = i - i
aa:
	if bY != 1 {
		goto b
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -1 < dT {
		I = 0
		an = 1
		goto o
	}
b:
	bZ = 0
	b0 = Fn9404(m, bZ, bZ)
	a = m.M
	if b0 != 0 {
		goto ab
	}
	dU = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4467(m, dU, 16905209)
	a = m.M
a:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dk {
		T = aI
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	a8 = 0
	if dl == a8 {
		dn = a8
		do = b
		goto t
	}
	T = a8
n:
	m.G0 = c + 16
	return T
Q:
	a9 = Fn4588(m, 19611248)
	a = m.M
	if a9 != 0 {
		j = a9
		goto R
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto S
u:
	T = dp
	goto n
t:
	Fn2323(m, do)
	a = m.M
	dp = dn
	goto u
ac:
	if 1073741823 < aH {
		dp = b
		goto u
	}
	dm = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		T = b
		goto n
	}
	dn = b
	do = e
	goto t
o:
	l = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[69]))
	dY = Fn9540(m, b6)
	a = m.M
	dZ = Fn3293(m, 0)
	a = m.M
	J = Fn3371(m, b6, dY, dZ, l)
	a = m.M
	if J == 0 {
		k = l
		goto c
	}
	d0 = Fn2031(m, b, 16868377, J)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto v
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto v
	}
	Fn2323(m, J)
	a = m.M
v:
	if d0 < 0 {
		k = l
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	d1 = Fn9540(m, b9)
	a = m.M
	d2 = Fn3293(m, 0)
	a = m.M
	K = Fn3371(m, b9, d1, d2, 1)
	a = m.M
	if K == 0 {
		k = l
		goto c
	}
	d3 = Fn2031(m, b, 16868361, K)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto w
	}
	Fn2323(m, K)
	a = m.M
w:
	if d3 < 0 {
		k = l
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, _consts[71]))
	d4 = Fn9540(m, cc)
	a = m.M
	d5 = Fn3293(m, 0)
	a = m.M
	L = Fn3371(m, cc, d4, d5, 1)
	a = m.M
	if L == 0 {
		k = l
		goto c
	}
	d6 = Fn2031(m, b, 16787808, L)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto x
	}
	Fn2323(m, L)
	a = m.M
x:
	if d6 < 0 {
		k = l
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, _consts[72]))
	d7 = Fn9540(m, cf)
	a = m.M
	d8 = Fn3293(m, 0)
	a = m.M
	N = Fn3371(m, cf, d7, d8, 1)
	a = m.M
	if N == 0 {
		goto ad
	}
	d9 = Fn2031(m, b, 16850182, N)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto y
	}
	Fn2323(m, N)
	a = m.M
y:
	if -1 < d9 {
		k = 0
		goto c
	}
ad:
	k = 1
c:
	if an != 0 {
		goto ae
	}
	ea = Fn9404(m, 0, I)
	a = m.M
ae:
	Fn2582(m, I)
	a = m.M
	if k != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[73]))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ci == 0 {
		goto af
	}
	cj = ci
	ao = 1
ag:
	ck = cj & 255
	if ck == 0 {
		goto z
	}
	if ck == 127 {
		goto z
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(a0+ao))))
	cj = eb
	ao = ao + 1
	goto ag
j:
	br = E - f
	goto U
f:
	bi = x + -5
	bj = x + -4
ah:
	bk = 4
	bl = bi + bk
	aL = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = aL
		goto ah
	}
	bo = bl
	aM = aL
ai:
	bp = 1
	bq = bo + bp
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dA != 0 {
		bo = bq
		aM = aM + bp
		goto ai
	}
	E = bq
	goto j
T:
	W = f + 1
	if W&3 == 0 {
		x = W
		goto f
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dx == 0 {
		E = W
		goto j
	}
	X = f + 2
	if X&3 == 0 {
		x = X
		goto f
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dy == 0 {
		E = X
		goto j
	}
	bh = 3
	Y = f + bh
	if Y&bh == 0 {
		x = Y
		goto f
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dz == 0 {
		E = Y
		goto j
	}
	aK = f + 4
	if aK&3 != 0 {
		E = aK
		goto j
	}
	x = aK
	goto f
k:
	bC = F - g
	goto W
g:
	bt = y + -5
	bu = y + -4
aj:
	bv = 4
	bw = bt + bv
	aO = bu + bv
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	by = -2139062144
	if (16843008-bx|bx)&by == by {
		bt = bw
		bu = aO
		goto aj
	}
	bz = bw
	aP = aO
ak:
	bA = 1
	bB = bz + bA
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dG != 0 {
		bz = bB
		aP = aP + bA
		goto ak
	}
	F = bB
	goto k
V:
	Z = g + 1
	if Z&3 == 0 {
		y = Z
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dD == 0 {
		F = Z
		goto k
	}
	aa = g + 2
	if aa&3 == 0 {
		y = aa
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dE == 0 {
		F = aa
		goto k
	}
	bs = 3
	ab = g + bs
	if ab&bs == 0 {
		y = ab
		goto g
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dF == 0 {
		F = ab
		goto k
	}
	aN = g + 4
	if aN&3 != 0 {
		F = aN
		goto k
	}
	y = aN
	goto g
l:
	bN = G - h
	goto Y
h:
	bE = z + -5
	bF = z + -4
al:
	bG = 4
	bH = bE + bG
	aR = bF + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aR
		goto al
	}
	bK = bH
	aS = aR
am:
	bL = 1
	bM = bK + bL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dM != 0 {
		bK = bM
		aS = aS + bL
		goto am
	}
	G = bM
	goto l
X:
	ac = h + 1
	if ac&3 == 0 {
		z = ac
		goto h
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dJ == 0 {
		G = ac
		goto l
	}
	ad = h + 2
	if ad&3 == 0 {
		z = ad
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dK == 0 {
		G = ad
		goto l
	}
	bD = 3
	ae = h + bD
	if ae&bD == 0 {
		z = ae
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dL == 0 {
		G = ae
		goto l
	}
	aQ = h + 4
	if aQ&3 != 0 {
		G = aQ
		goto l
	}
	z = aQ
	goto h
m:
	bY = H - i
	goto aa
i:
	bP = A + -5
	bQ = A + -4
an:
	bR = 4
	bS = bP + bR
	aU = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aU
		goto an
	}
	bV = bS
	aV = aU
ao:
	bW = 1
	bX = bV + bW
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dS != 0 {
		bV = bX
		aV = aV + bW
		goto ao
	}
	H = bX
	goto m
Z:
	af = i + 1
	if af&3 == 0 {
		A = af
		goto i
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dP == 0 {
		H = af
		goto m
	}
	ag = i + 2
	if ag&3 == 0 {
		A = ag
		goto i
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dQ == 0 {
		H = ag
		goto m
	}
	bO = 3
	ah = i + bO
	if ah&bO == 0 {
		A = ah
		goto i
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dR == 0 {
		H = ah
		goto m
	}
	aT = i + 4
	if aT&3 != 0 {
		H = aT
		goto m
	}
	A = aT
	goto i
ab:
	B = Fn2585(m, b0)
	a = m.M
	if B == 0 {
		dV = *(*int32)(unsafe.Add(a, _consts[0]))
		dW = Fn1228(m, dV)
		a = m.M
		goto a
	}
	b1 = 1
	b2 = 0
	ai = Fn9404(m, 4, b2)
	a = m.M
	if ai == b2 {
		I = B
		an = b1
		goto o
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == 0 {
		al = aW
		am = aj
		goto q
	}
	if aj != aW&255 {
		al = aW
		am = aj
		goto q
	}
	b3 = 1
	aX = ai + b3
	aY = B + b3
ap:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ak == 0 {
		al = aZ
		am = ak
		goto q
	}
	b4 = 1
	if ak == aZ&255 {
		aX = aX + b4
		aY = aY + b4
		goto ap
	}
	al = aZ
	am = ak
q:
	if am-al&255 == 0 {
		I = B
		an = b1
		goto o
	}
	b5 = 0
	dX = Fn9404(m, b5, ai)
	a = m.M
	I = B
	an = b5
	goto o
d:
	if d == 0 {
		goto a
	}
	ef = Fn2031(m, b, 16879340, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < ef {
		goto aq
	}
	if 1073741823 < aq {
		goto a
	}
	cp = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
af:
	ee = Fn1692(m, 0)
	a = m.M
	d = ee
	goto d
z:
	C = Fn1692(m, ao)
	a = m.M
	if C == 0 {
		d = 0
		goto d
	}
	ap = a0
	a1 = 0
ar:
	ec = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	cl = Fn1784(m, ec)
	a = m.M
	if cl != 0 {
		goto as
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if cm <= 1073741823 {
		goto at
	}
	d = 0
	goto d
au:
	d = C
	goto d
as:
	ed = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(ed+a1))) = cl
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if co == 127 {
		goto av
	}
	if co != 0 {
		ap = ap + 1
		a1 = a1 + 4
		goto ar
	}
av:
	goto au
at:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		d = 0
		goto d
	}
	Fn2323(m, C)
	a = m.M
	d = 0
	goto d
aq:
	if 1073741823 < aq {
		goto A
	}
	cq = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto A
	}
	Fn2323(m, d)
	a = m.M
A:
	cr = *(*int32)(unsafe.Add(a, _consts[74]))
	eg = Fn9540(m, cr)
	a = m.M
	eh = Fn3293(m, 0)
	a = m.M
	n = Fn3371(m, cr, eg, eh, 1)
	a = m.M
	if n == 0 {
		goto a
	}
	ei = Fn2031(m, b, 16864875, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < ei {
		goto aw
	}
	if 1073741823 < ar {
		goto a
	}
	cs = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
aw:
	if 1073741823 < ar {
		goto B
	}
	ct = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto B
	}
	Fn2323(m, n)
	a = m.M
B:
	cu = *(*int32)(unsafe.Add(a, _consts[75]))
	ej = Fn9540(m, cu)
	a = m.M
	ek = Fn3293(m, 0)
	a = m.M
	o = Fn3371(m, cu, ej, ek, 1)
	a = m.M
	if o == 0 {
		goto a
	}
	el = Fn2031(m, b, 16864889, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < el {
		goto ax
	}
	if 1073741823 < as {
		goto a
	}
	cv = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
	goto a
ax:
	if 1073741823 < as {
		goto C
	}
	cw = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto C
	}
	Fn2323(m, o)
	a = m.M
C:
	em = int32(*(*int8)(unsafe.Add(a, _consts[76])))
	p = Fn1784(m, em)
	a = m.M
	if p == 0 {
		goto a
	}
	en = Fn2031(m, b, 16805556, p)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < en {
		goto ay
	}
	if 1073741823 < at {
		goto a
	}
	cx = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
	goto a
ay:
	if 1073741823 < at {
		goto D
	}
	cy = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto D
	}
	Fn2323(m, p)
	a = m.M
D:
	eo = int32(*(*int8)(unsafe.Add(a, _consts[77])))
	q = Fn1784(m, eo)
	a = m.M
	if q == 0 {
		goto a
	}
	ep = Fn2031(m, b, 16805560, q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < ep {
		goto az
	}
	if 1073741823 < au {
		goto a
	}
	cz = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto a
	}
	Fn2323(m, q)
	a = m.M
	goto a
az:
	if 1073741823 < au {
		goto E
	}
	cA = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto E
	}
	Fn2323(m, q)
	a = m.M
E:
	eq = int32(*(*int8)(unsafe.Add(a, _consts[78])))
	r = Fn1784(m, eq)
	a = m.M
	if r == 0 {
		goto a
	}
	er = Fn2031(m, b, 16821151, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < er {
		goto aA
	}
	if 1073741823 < av {
		goto a
	}
	cB = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	goto a
aA:
	if 1073741823 < av {
		goto F
	}
	cC = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto F
	}
	Fn2323(m, r)
	a = m.M
F:
	es = int32(*(*int8)(unsafe.Add(a, _consts[79])))
	s = Fn1784(m, es)
	a = m.M
	if s == 0 {
		goto a
	}
	et = Fn2031(m, b, 16913486, s)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < et {
		goto aB
	}
	if 1073741823 < aw {
		goto a
	}
	cD = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto a
	}
	Fn2323(m, s)
	a = m.M
	goto a
aB:
	if 1073741823 < aw {
		goto G
	}
	cE = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto G
	}
	Fn2323(m, s)
	a = m.M
G:
	eu = int32(*(*int8)(unsafe.Add(a, _consts[80])))
	t = Fn1784(m, eu)
	a = m.M
	if t == 0 {
		goto a
	}
	ev = Fn2031(m, b, 16821165, t)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < ev {
		goto aC
	}
	if 1073741823 < ax {
		goto a
	}
	cF = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto a
	}
	Fn2323(m, t)
	a = m.M
	goto a
aC:
	if 1073741823 < ax {
		goto H
	}
	cG = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto H
	}
	Fn2323(m, t)
	a = m.M
H:
	ew = int32(*(*int8)(unsafe.Add(a, _consts[81])))
	u = Fn1784(m, ew)
	a = m.M
	if u == 0 {
		goto a
	}
	ex = Fn2031(m, b, 16913501, u)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if -1 < ex {
		goto aD
	}
	if 1073741823 < ay {
		goto a
	}
	cH = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto a
	}
	Fn2323(m, u)
	a = m.M
	goto a
aD:
	if 1073741823 < ay {
		goto I
	}
	cI = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		goto I
	}
	Fn2323(m, u)
	a = m.M
I:
	ey = int32(*(*int8)(unsafe.Add(a, _consts[82])))
	v = Fn1784(m, ey)
	a = m.M
	if v == 0 {
		goto a
	}
	ez = Fn2031(m, b, 16852378, v)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < ez {
		goto aE
	}
	if 1073741823 < az {
		goto a
	}
	cJ = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto a
	}
	Fn2323(m, v)
	a = m.M
	goto a
aE:
	if 1073741823 < az {
		goto J
	}
	cK = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto J
	}
	Fn2323(m, v)
	a = m.M
J:
	eA = int32(*(*int8)(unsafe.Add(a, _consts[83])))
	w = Fn1784(m, eA)
	a = m.M
	if w == 0 {
		goto a
	}
	eB = Fn2031(m, b, 16852390, w)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < eB {
		goto aF
	}
	if 1073741823 < aA {
		goto a
	}
	cL = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto a
	}
	Fn2323(m, w)
	a = m.M
	goto a
aF:
	if 1073741823 < aA {
		goto K
	}
	cM = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto K
	}
	Fn2323(m, w)
	a = m.M
K:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	cO = 1
	cP = *(*int32)(unsafe.Add(a, _consts[84]))
	eC = Fn9540(m, cP)
	a = m.M
	if uint32(cO) < uint32(eC) {
		goto aG
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	if -1 < eD {
		cQ = cO
		goto aH
	}
aG:
	cQ = 0
aH:
	cR = 1
	cS = *(*int32)(unsafe.Add(a, _consts[85]))
	eE = Fn9540(m, cS)
	a = m.M
	if uint32(cR) < uint32(eE) {
		goto aI
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cQ&base.B2i32(-1 < eF<<24) != 0 {
		P = 0
		aB = cR
		goto p
	}
aI:
	cT = 0
	cU = Fn9404(m, cT, cT)
	a = m.M
	if cU != 0 {
		goto aJ
	}
	eG = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4467(m, eG, 16905209)
	a = m.M
	a4 = -1
L:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < a4 {
		goto aK
	}
	if Q == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto r
	}
	Fn2323(m, Q)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC == 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c4 {
		goto s
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5
	if c5 != 0 {
		goto s
	}
	Fn2323(m, aC)
	a = m.M
s:
	goto a
p:
	eK = *(*int32)(unsafe.Add(a, _consts[84]))
	cX = Fn3372(m, eK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cX
	if cX != 0 {
		goto aL
	}
	c1 = -1
aM:
	if aB != 0 {
		goto aN
	}
	eM = Fn9404(m, 0, P)
	a = m.M
aN:
	Fn2582(m, P)
	a = m.M
	a4 = c1
	goto L
aJ:
	O = Fn2585(m, cU)
	a = m.M
	if O == 0 {
		eH = Fn4493(m)
		a = m.M
		a4 = -1
		goto L
	}
	a2 = 1
	cV = 0
	a3 = Fn9404(m, a2, cV)
	a = m.M
	if a3 == cV {
		P = O
		aB = a2
		goto p
	}
	eI = Fn9534(m, a3, O)
	a = m.M
	if eI == 0 {
		P = O
		aB = a2
		goto p
	}
	cW = 0
	eJ = Fn9404(m, cW, a3)
	a = m.M
	P = O
	aB = cW
	goto p
aL:
	eL = *(*int32)(unsafe.Add(a, _consts[85]))
	cY = 0
	cZ = Fn3372(m, eL, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = cZ
	if cZ != 0 {
		goto aO
	}
	c0 = -1
aP:
	c1 = c0
	goto aM
aO:
	c0 = cY
	goto aP
aK:
	eN = Fn2031(m, b, 16787812, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if -1 < eN {
		goto aQ
	}
	if 1073741823 < aD {
		goto M
	}
	c6 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c6
	if c6 != 0 {
		goto M
	}
	Fn2323(m, R)
	a = m.M
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c7 {
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c8
	if c8 != 0 {
		goto a
	}
	Fn2323(m, a5)
	a = m.M
	goto a
aQ:
	if 1073741823 < aD {
		goto N
	}
	c9 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto N
	}
	Fn2323(m, R)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eP = Fn2031(m, b, 16850186, eO)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < eP {
		goto aR
	}
	if 1073741823 < aE {
		goto a
	}
	da = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		goto a
	}
	Fn2323(m, S)
	a = m.M
	goto a
aR:
	if 1073741823 < aE {
		goto O
	}
	db = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = db
	if db != 0 {
		goto O
	}
	Fn2323(m, S)
	a = m.M
O:
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if dc == 0 {
		goto aS
	}
	dd = dc
	aF = 1
aT:
	de = dd & 255
	if de == 0 {
		goto P
	}
	if de == 127 {
		goto P
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+aF))))
	dd = eQ
	aF = aF + 1
	goto aT
e:
	if e == 0 {
		goto a
	}
	eU = Fn2031(m, b, 16879344, e)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < eU {
		goto ac
	}
	if 1073741823 < aH {
		goto a
	}
	dj = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
aS:
	eT = Fn1692(m, 0)
	a = m.M
	e = eT
	goto e
P:
	D = Fn1692(m, aF)
	a = m.M
	if D == 0 {
		e = 0
		goto e
	}
	aG = a6
	a7 = 0
aU:
	eR = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	df = Fn1784(m, eR)
	a = m.M
	if df != 0 {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if dg <= 1073741823 {
		goto aW
	}
	e = 0
	goto e
aX:
	e = D
	goto e
aV:
	eS = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(eS+a7))) = df
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if di == 127 {
		goto aY
	}
	if di != 0 {
		aG = aG + 1
		a7 = a7 + 4
		goto aU
	}
aY:
	goto aX
aW:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		e = 0
		goto e
	}
	Fn2323(m, D)
	a = m.M
	e = 0
	goto e
}
func Fn8719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, N, a9, c, f, z, ap, aa, ba, bb, ab, bc, bd, dv, be, ac int32
	var dw, dx, bf, bg, bh, dy, dz, dA, aq, b, O, J, dB, dC, ar, A int32
	var bi, bj, bk, v, i, P, as, dD, ad, bl, Q, dE, at, bm, bn, bo int32
	var K, au, R, h, dF, dG, bp, av, D, ae, bq, br, bs, aw, af, ax int32
	var bt, ay, dH, bu, bv, ag, bw, bx, by, az, dI, bz, bA, bB, bC, aA int32
	var L, bD, bE, E, S, dJ, bF, aB, dK, ah, w, aC, bG, F, G, H int32
	var T, bH, g, dL, aD, aE, aF, aG, bI, bJ, bK, bL, bM, bN, aH, aI int32
	var bO, dM, bP, aJ, bQ, bR, aK, bS, bT, j, k, bU, dN, bV, dO, bW int32
	var dP, bX, dQ, bY, dR, bZ, dS, b0, dT, b1, dU, b2, b3, b4, b5, ai int32
	var b6, aL, aM, b7, dV, b8, aN, b9, ca, aO, cb, cc, l, n, cd, dW int32
	var ce, dX, cf, dY, cg, dZ, ch, d0, ci, d1, cj, d2, ck, d3, cl, cm int32
	var cn, aj, aP, aQ, aR, co, d4, cp, cq, cr, cs, aS, ct, cu, o, p int32
	var cv, d5, cw, d6, cx, d7, cy, d8, cz, d9, cA, ea, cB, eb, cC, ec int32
	var cD, cE, cF, aT, cG, cH, aU, aV, cI, ed, cJ, aW, cK, cL, aX, cM int32
	var cN, q, r, cO, ee, cP, ef, cQ, eg, cR, eh, cS, ei, cT, ej, cU int32
	var ek, cV, el, cW, cX, cY, U, B, C, s, cZ, c0, em, aY, V, W int32
	var c1, en, c2, eo, c3, ep, c4, c5, c6, c7, aZ, a0, a1, d, e, c8 int32
	var eq, c9, er, a2, es, da, et, db, eu, dc, ev, dd, ew, de, ex, df int32
	var ey, dg, ez, dh, eA, di, eB, dj, dk, dl, a3, I, ak, al, eC, dm int32
	var am, dn, a4, a5, eD, do, eE, a6, eF, X, dp, Y, dq, eG, dr, eH int32
	var eI, x, t, u, y, a7, an, a8, ao, ds, dt, du int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = l1 - Z - N
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = z + ap
	ba = z + f
	bb = f & 7
	ab = N + Z
	bc = ab + -257
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = bd + dv + -5
	ac = -1
	dw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bf = f + l1
	bg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = dz
	b = N
	O = bd
	J = dy
k:
	if 14 < uint32(J) {
		ar = aq
		A = O
		bi = J
		goto l
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	ar = int32(int64(int32(int64(dB<<(uint(J)%32))+int64(aq))) + int64(dC<<(uint(J+8)%32)))
	A = O + 2
	bi = J | 16
l:
	bj = bh + ar&int32(int64(ac<<(uint(dx)%32))^int64(ac))<<2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	v = int32(uint32(ar) >> (uint(bk) % 32))
	i = bi - bk
	P = bj
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if as != 0 {
		goto n
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dD)
	x = v
	t = b + 1
	u = A
	y = i
a:
	if uint32(be) <= uint32(u) {
		a7 = x
		an = t
		a8 = u
		ao = y
		goto e
	}
	if uint32(t) < uint32(bc) {
		aq = x
		b = t
		O = u
		J = y
		goto k
	}
	a7 = x
	an = t
	a8 = u
	ao = y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	ds = ao & 7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ds
	dt = a8 - int32(uint32(ao)>>3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bc - an + 257
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be - dt + 5
	du = -1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7 & int32(int64(du<<(uint(ds)%32))^int64(du))
	return
o:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(eI)
	x = H
	t = I + 2
	u = w
	y = G
	goto a
p:
	dm = b - T
	am = 0
	dn = h
q:
	a4 = b + am
	a5 = dm + am
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(eD)
	do = 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a5+do))))
	*(*uint8)(unsafe.Add(a, uint32(a4+do))) = uint8(eE)
	a6 = 2
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a5+a6))))
	*(*uint8)(unsafe.Add(a, uint32(a4+a6))) = uint8(eF)
	X = am + 3
	dp = dn + -3
	if uint32(a6) < uint32(dp) {
		am = X
		dn = dp
		goto q
	}
	Y = b + X
	if h == X {
		x = H
		t = Y
		u = w
		y = G
		goto a
	}
	dq = dm + X
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(eG)
	if h+-2 == X {
		goto r
	}
	x = H
	t = Y + 1
	u = w
	y = G
	goto a
f:
	if f != 0 {
		goto s
	}
	bM = z + (ap - g)
	if uint32(g) < uint32(h) {
		goto t
	}
	B = b
	C = bM
	s = h
b:
	if uint32(s) < 3 {
		I = B
		ak = C
		al = s
		goto g
	}
	cZ = s + -3
	c0 = 3
	em = base.I32_div_u_s(cZ, c0)
	aY = (em + 1) & c0
	if aY == 0 {
		aZ = B
		a0 = C
		a1 = s
		goto u
	}
	V = B
	W = C
	c1 = aY
v:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(en)
	c2 = 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(W+c2))))
	*(*uint8)(unsafe.Add(a, uint32(V+c2))) = uint8(eo)
	c3 = 2
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(W+c3))))
	*(*uint8)(unsafe.Add(a, uint32(V+c3))) = uint8(ep)
	c4 = 3
	c5 = V + c4
	c6 = W + c4
	c7 = c1 + -1
	if c7 != 0 {
		V = c5
		W = c6
		c1 = c7
		goto v
	}
	aZ = c5
	a0 = c6
	a1 = s - aY*3
u:
	if uint32(cZ) < 9 {
		I = aZ
		ak = a0
		al = a1
		goto g
	}
	d = aZ
	e = a0
	c8 = a1
w:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eq)
	c9 = 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(e+c9))))
	*(*uint8)(unsafe.Add(a, uint32(d+c9))) = uint8(er)
	a2 = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	*(*uint8)(unsafe.Add(a, uint32(d+a2))) = uint8(es)
	da = 3
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e+da))))
	*(*uint8)(unsafe.Add(a, uint32(d+da))) = uint8(et)
	db = 4
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(e+db))))
	*(*uint8)(unsafe.Add(a, uint32(d+db))) = uint8(eu)
	dc = 5
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(e+dc))))
	*(*uint8)(unsafe.Add(a, uint32(d+dc))) = uint8(ev)
	dd = 6
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e+dd))))
	*(*uint8)(unsafe.Add(a, uint32(d+dd))) = uint8(ew)
	de = 7
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e+de))))
	*(*uint8)(unsafe.Add(a, uint32(d+de))) = uint8(ex)
	df = 8
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e+df))))
	*(*uint8)(unsafe.Add(a, uint32(d+df))) = uint8(ey)
	dg = 9
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e+dg))))
	*(*uint8)(unsafe.Add(a, uint32(d+dg))) = uint8(ez)
	dh = 10
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e+dh))))
	*(*uint8)(unsafe.Add(a, uint32(d+dh))) = uint8(eA)
	di = 11
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e+di))))
	*(*uint8)(unsafe.Add(a, uint32(d+di))) = uint8(eB)
	dj = 12
	dk = d + dj
	dl = e + dj
	a3 = c8 + -12
	if uint32(a2) < uint32(a3) {
		d = dk
		e = dl
		c8 = a3
		goto w
	}
	I = dk
	ak = dl
	al = a3
g:
	if al != 0 {
		goto x
	}
	x = H
	t = I
	u = w
	y = G
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	a7 = bI
	an = b
	a8 = bJ
	ao = bK
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG
	bI = aD
	bJ = aE
	bK = aF
	bL = 16209
	goto h
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+2)))
	S = bE & 15
	if uint32(L) < uint32(S) {
		goto y
	}
	ah = aA
	w = D
	aC = L
j:
	bG = -1
	F = ah & int32(int64(bG<<(uint(S)%32))^int64(bG))
	G = aC - S
	H = int32(uint32(ah) >> (uint(S) % 32))
	T = F + E
	bH = b - (N + (Z - l1))
	if uint32(T) <= uint32(bH) {
		goto p
	}
	g = T - bH
	if uint32(g) <= uint32(dA) {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if dL == 0 {
		goto f
	}
	aD = H
	aE = w
	aF = G
	aG = 16873164
	goto d
z:
	if ad&32 != 0 {
		bI = v
		bJ = A
		bK = i
		bL = 16191
		goto h
	}
	aD = v
	aE = A
	aF = i
	aG = 16911428
	goto d
n:
	ad = as & 255
	if as&16 == 0 {
		goto A
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	Q = ad & 15
	if Q != 0 {
		goto B
	}
	K = i
	au = v
	R = A
	h = bl
C:
	if 14 < uint32(K) {
		bp = K
		av = au
		D = R
		goto D
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	bp = K | 16
	av = int32(int64(int32(int64(dF<<(uint(K)%32))+int64(au))) + int64(dG<<(uint(K+8)%32)))
	D = R + 2
D:
	ae = bg + av&int32(int64(ac<<(uint(dw)%32))^int64(ac))<<2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	br = bp - bq
	bs = int32(uint32(av) >> (uint(bq) % 32))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aw&16 != 0 {
		aA = bs
		L = br
		bD = ae
		bE = aw
		goto i
	}
	af = bs
	ax = br
	bt = ae
	ay = aw
E:
	if ay&64 != 0 {
		goto F
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+2)))
	bu = 2
	bv = -1
	ag = bg + dH<<(uint(bu)%32) + af&int32(int64(bv<<(uint(ay)%32))^int64(bv))<<(uint(bu)%32)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	bx = ax - bw
	by = int32(uint32(af) >> (uint(bw) % 32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if az&16 != 0 {
		aA = by
		L = bx
		bD = ag
		bE = az
		goto i
	}
	af = by
	ax = bx
	bt = ag
	ay = az
	goto E
A:
	if ad&64 != 0 {
		goto z
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	bz = 2
	bA = -1
	bB = bh + dI<<(uint(bz)%32) + v&int32(int64(bA<<(uint(ad)%32))^int64(bA))<<(uint(bz)%32)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	v = int32(uint32(v) >> (uint(bC) % 32))
	i = i - bC
	P = bB
	goto m
B:
	if uint32(i) < uint32(Q) {
		goto G
	}
	at = v
	bm = i
	bn = A
H:
	bo = -1
	K = bm - Q
	au = int32(uint32(at) >> (uint(Q) % 32))
	R = bn
	h = at&int32(int64(bo<<(uint(Q)%32))^int64(bo)) + bl
	goto C
G:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	at = int32(int64(dE<<(uint(i)%32)) + int64(v))
	bm = i + 8
	bn = A + 1
	goto H
F:
	aD = af
	aE = D
	aF = ax
	aG = 16911531
	goto d
y:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bF = int32(int64(dJ<<(uint(L)%32)) + int64(aA))
	aB = L + 8
	if !(uint32(aB) < uint32(S)) {
		ah = bF
		w = D + 1
		aC = aB
		goto j
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	ah = int32(int64(dK<<(uint(aB)%32)) + int64(bF))
	w = D + 2
	aC = L + 16
	goto j
c:
	B = U
	C = U - T
	s = h - g
	goto b
s:
	if uint32(g) <= uint32(f) {
		goto I
	}
	b5 = z + (f + ap - g)
	ai = g - f
	if uint32(ai) < uint32(h) {
		goto J
	}
	B = b
	C = b5
	s = h
	goto b
t:
	bN = g & 7
	if bN == 0 {
		aK = b
		bS = bM
		bT = g
		goto K
	}
	aH = b
	aI = a9 + b - F - E
	bO = bN
L:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dM)
	bP = 1
	aJ = aI + bP
	bQ = aH + bP
	bR = bO + -1
	if bR != 0 {
		aH = bQ
		aI = aJ
		bO = bR
		goto L
	}
	aK = bQ
	bS = aa + aJ
	bT = 0 - aJ
K:
	if 4294967288 < uint32(l1-(ab+F+E)+b) {
		U = aK
		goto c
	}
	j = aK
	k = bS
	bU = bT
M:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(dN)
	bV = 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(k+bV))))
	*(*uint8)(unsafe.Add(a, uint32(j+bV))) = uint8(dO)
	bW = 2
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k+bW))))
	*(*uint8)(unsafe.Add(a, uint32(j+bW))) = uint8(dP)
	bX = 3
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bX))))
	*(*uint8)(unsafe.Add(a, uint32(j+bX))) = uint8(dQ)
	bY = 4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(k+bY))))
	*(*uint8)(unsafe.Add(a, uint32(j+bY))) = uint8(dR)
	bZ = 5
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(k+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(j+bZ))) = uint8(dS)
	b0 = 6
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(k+b0))))
	*(*uint8)(unsafe.Add(a, uint32(j+b0))) = uint8(dT)
	b1 = 7
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(k+b1))))
	*(*uint8)(unsafe.Add(a, uint32(j+b1))) = uint8(dU)
	b2 = 8
	b3 = j + b2
	b4 = bU + -8
	if b4 != 0 {
		j = b3
		k = k + b2
		bU = b4
		goto M
	}
	U = b3
	goto c
I:
	cG = z + (f - g)
	if uint32(g) < uint32(h) {
		goto N
	}
	B = b
	C = cG
	s = h
	goto b
J:
	b6 = ai & 7
	if b6 == 0 {
		aO = b
		cb = b5
		cc = ai
		goto O
	}
	aL = b
	aM = bf - Z - N + b - F - E
	b7 = b6
P:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dV)
	b8 = 1
	aN = aM + b8
	b9 = aL + b8
	ca = b7 + -1
	if ca != 0 {
		aL = b9
		aM = aN
		b7 = ca
		goto P
	}
	aO = b9
	cb = aa + aN
	cc = 0 - aN
O:
	if 4294967288 < uint32(bf-(ab+F+E)+b) {
		aj = aO
		goto Q
	}
	l = aO
	n = cb
	cd = cc
R:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dW)
	ce = 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(n+ce))))
	*(*uint8)(unsafe.Add(a, uint32(l+ce))) = uint8(dX)
	cf = 2
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n+cf))))
	*(*uint8)(unsafe.Add(a, uint32(l+cf))) = uint8(dY)
	cg = 3
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+cg))))
	*(*uint8)(unsafe.Add(a, uint32(l+cg))) = uint8(dZ)
	ch = 4
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+ch))))
	*(*uint8)(unsafe.Add(a, uint32(l+ch))) = uint8(d0)
	ci = 5
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(n+ci))))
	*(*uint8)(unsafe.Add(a, uint32(l+ci))) = uint8(d1)
	cj = 6
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+cj))))
	*(*uint8)(unsafe.Add(a, uint32(l+cj))) = uint8(d2)
	ck = 7
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+ck))))
	*(*uint8)(unsafe.Add(a, uint32(l+ck))) = uint8(d3)
	cl = 8
	cm = l + cl
	cn = cd + -8
	if cn != 0 {
		l = cm
		n = n + cl
		cd = cn
		goto R
	}
	aj = cm
Q:
	aP = h - ai
	if !(uint32(f) < uint32(aP)) {
		B = aj
		C = z
		s = aP
		goto b
	}
	if bb != 0 {
		goto S
	}
	aS = aj
	ct = z
	cu = f
T:
	if uint32(f) < 8 {
		aT = aS
		goto U
	}
	o = aS
	p = ct
	cv = cu
V:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d5)
	cw = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+cw))))
	*(*uint8)(unsafe.Add(a, uint32(o+cw))) = uint8(d6)
	cx = 2
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+cx))))
	*(*uint8)(unsafe.Add(a, uint32(o+cx))) = uint8(d7)
	cy = 3
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+cy))))
	*(*uint8)(unsafe.Add(a, uint32(o+cy))) = uint8(d8)
	cz = 4
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+cz))))
	*(*uint8)(unsafe.Add(a, uint32(o+cz))) = uint8(d9)
	cA = 5
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(p+cA))))
	*(*uint8)(unsafe.Add(a, uint32(o+cA))) = uint8(ea)
	cB = 6
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(p+cB))))
	*(*uint8)(unsafe.Add(a, uint32(o+cB))) = uint8(eb)
	cC = 7
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(p+cC))))
	*(*uint8)(unsafe.Add(a, uint32(o+cC))) = uint8(ec)
	cD = 8
	cE = o + cD
	cF = cv + -8
	if cF != 0 {
		o = cE
		p = p + cD
		cv = cF
		goto V
	}
	aT = cE
U:
	B = aT
	C = aT - T
	s = aP - f
	goto b
S:
	aQ = aj
	aR = z
	co = bb
W:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(d4)
	cp = 1
	cq = aQ + cp
	cr = aR + cp
	cs = co + -1
	if cs != 0 {
		aQ = cq
		aR = cr
		co = cs
		goto W
	}
	aS = cq
	ct = cr
	cu = f & -8
	goto T
N:
	cH = g & 7
	if cH == 0 {
		aX = b
		cM = cG
		cN = g
		goto X
	}
	aU = b
	aV = a9 + b - F - E
	cI = cH
Y:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aV))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ed)
	cJ = 1
	aW = aV + cJ
	cK = aU + cJ
	cL = cI + -1
	if cL != 0 {
		aU = cK
		aV = aW
		cI = cL
		goto Y
	}
	aX = cK
	cM = ba + aW
	cN = 0 - aW
X:
	if 4294967288 < uint32(l1-(ab+F+E)+b) {
		U = aX
		goto c
	}
	q = aX
	r = cM
	cO = cN
Z:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ee)
	cP = 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(r+cP))))
	*(*uint8)(unsafe.Add(a, uint32(q+cP))) = uint8(ef)
	cQ = 2
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(r+cQ))))
	*(*uint8)(unsafe.Add(a, uint32(q+cQ))) = uint8(eg)
	cR = 3
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(r+cR))))
	*(*uint8)(unsafe.Add(a, uint32(q+cR))) = uint8(eh)
	cS = 4
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(r+cS))))
	*(*uint8)(unsafe.Add(a, uint32(q+cS))) = uint8(ei)
	cT = 5
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(r+cT))))
	*(*uint8)(unsafe.Add(a, uint32(q+cT))) = uint8(ej)
	cU = 6
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(r+cU))))
	*(*uint8)(unsafe.Add(a, uint32(q+cU))) = uint8(ek)
	cV = 7
	el = int32(*(*uint8)(unsafe.Add(a, uint32(r+cV))))
	*(*uint8)(unsafe.Add(a, uint32(q+cV))) = uint8(el)
	cW = 8
	cX = q + cW
	cY = cO + -8
	if cY != 0 {
		q = cX
		r = r + cW
		cO = cY
		goto Z
	}
	U = cX
	goto c
x:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(eC)
	if al == 2 {
		goto o
	}
	x = H
	t = I + 1
	u = w
	y = G
	goto a
r:
	dr = 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(dq+dr))))
	*(*uint8)(unsafe.Add(a, uint32(Y+dr))) = uint8(eH)
	x = H
	t = Y + 2
	u = w
	y = G
	goto a
}
func Fn8732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, qU, fP, qV, a4, a5, qW, qX, fQ, qY, qZ, q0, cE, a6, q1, q2 int32
	var q3, q4, fR, a7, ae, q5, g, d, fS, fT, cF, a8, fU, aQ, q6, q7 int32
	var fV, q8, q9, a9, fW, cG, fX, fY, af, fZ, f0, f1, ba, f2, ra, bb int32
	var f3, rb, f4, rc, rd, re, cH, cI, bc, f5, bd, ag, D, cJ, f6, f7 int32
	var E, f8, be, f9, bf, ga, gb, gc, gd, rf, rg, F, ge, gf, cK, gg int32
	var rh, ri, gh, gi, bg, r, j, rj, A, bh, gj, cL, bi, gk, gl, bj int32
	var G, gm, bk, gn, gp, gq, gr, rk, rl, H, gs, gt, cM, gu, rm, rn int32
	var gv, gw, bl, ah, ro, gx, gy, cN, rp, gz, gA, gB, rq, gC, rr, rs int32
	var gD, gE, gF, gG, gH, rt, gI, gJ, bm, I, gK, bn, gL, gM, gN, gO int32
	var ru, rv, J, gP, gQ, cO, gR, rw, rx, gS, gT, bo, gU, gV, ry, gW int32
	var cP, rz, bp, gX, rA, ai, gY, gZ, bq, rB, rC, rD, cQ, cR, cS, g0 int32
	var g1, br, g2, g3, cT, rE, cU, rF, bs, g4, g5, rG, rH, rI, cV, g6 int32
	var rJ, rK, rL, cW, g7, g8, g9, cX, bt, cY, ha, hb, rM, rN, hc, rO int32
	var rP, rQ, cZ, aj, hd, c0, he, hf, c1, c2, hg, c3, hh, rR, rS, hi int32
	var hj, hk, rT, rU, k, hl, hm, rV, hn, rW, ho, rX, hp, rY, hq, rZ int32
	var hr, r0, hs, r1, ht, r2, hu, r3, hv, r4, hw, r5, hx, r6, hy, r7 int32
	var r8, bu, hz, aR, hA, hB, c4, r9, hC, hD, hE, ak, aS, c5, hF, hG int32
	var hH, hI, hJ, hK, hL, c6, hM, c7, hN, hO, hP, al, sa, h, e, hQ int32
	var hR, c8, bv, hS, aT, sb, sc, hT, sd, se, bw, hU, c9, hV, hW, am int32
	var hX, hY, hZ, bx, h0, sf, by, h1, sg, h2, sh, si, sj, da, db, bz int32
	var h3, bA, an, K, dc, h4, h5, L, h6, bB, h7, bC, h8, h9, ia, ib int32
	var sk, sl, N, ic, id, dd, ie, sm, sn, ig, ih, bD, s, l, so, B int32
	var bE, ii, de, bF, ij, ik, bG, O, il, bH, im, in, io, ip, sp, sq int32
	var P, iq, ir, df, is, sr, ss, it, iu, bI, ao, st, iv, iw, dg, su int32
	var ix, iy, iz, sv, iA, sw, sx, iB, iC, iD, iE, iF, sy, iG, iH, bJ int32
	var Q, iI, bK, iJ, iK, iL, iM, sz, sA, R, iN, iO, dh, iP, sB, sC int32
	var iQ, iR, bL, iS, iT, sD, iU, di, sE, bM, iV, sF, ap, iW, iX, bN int32
	var sG, sH, sI, dj, dk, dl, iY, iZ, bO, i0, i1, dm, sJ, dn, sK, bP int32
	var i2, i3, sL, sM, sN, do, i4, sO, sP, sQ, dp, i5, i6, i7, dq, bQ int32
	var dr, i8, i9, sR, sS, ja, sT, sU, sV, ds, aq, jb, dt, jc, jd, du int32
	var dv, je, dw, jf, sW, sX, jg, jh, ji, sY, sZ, n, jj, jk, s0, jl int32
	var s1, jm, s2, jn, s3, jo, s4, jp, s5, jq, s6, jr, s7, js, s8, jt int32
	var s9, ju, ta, jv, tb, jw, tc, td, bR, jx, aU, jy, jz, dx, te, jA int32
	var jB, jC, ar, aV, dy, jD, jE, jF, jG, jH, jI, jJ, dz, jK, dA, jL int32
	var jM, jN, dB, S, dC, tf, jO, jP, jQ, jR, dD, t, dE, dF, dG, jS int32
	var dH, as, bS, jT, tg, th, jU, ti, tj, tk, tl, tm, tn, to, tp, tq int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, dI, bT, dJ, tr, j4, j5, j6 int32
	var j7, dK, u, dL, dM, dN, j8, dO, at, bU, j9, ts, tt, ka, tu, tv int32
	var tw, tx, ty, tz, tA, tB, tC, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var au, tD, i, f, kk, kl, dP, bV, km, aW, tE, tF, kn, tG, tH, bW int32
	var ko, dQ, kp, kq, av, kr, ks, kt, bX, ku, tI, bY, kv, tJ, kw, tK int32
	var tL, tM, dR, dS, bZ, kx, b0, aw, T, dT, ky, kz, U, kA, b1, kB int32
	var b2, kC, kD, kE, kF, tN, tO, V, kG, kH, dU, kI, tP, tQ, kJ, kK int32
	var b3, v, o, tR, C, b4, kL, dV, b5, kM, kN, b6, W, kO, b7, kP int32
	var kQ, kR, kS, tS, tT, X, kT, kU, dW, kV, tU, tV, kW, kX, b8, ax int32
	var tW, kY, kZ, dX, tX, k0, k1, k2, tY, k3, tZ, t0, k4, k5, k6, k7 int32
	var k8, t1, k9, la, b9, Y, lb, ca, lc, ld, le, lf, t2, t3, Z, lg int32
	var lh, dY, li, t4, t5, lj, lk, cb, ll, lm, t6, ln, dZ, t7, cc, lo int32
	var t8, ay, lp, lq, cd, t9, ua, ub, d0, d1, d2, lr, ls, ce, lt, lu int32
	var d3, uc, d4, ud, cf, lv, lw, ue, uf, ug, d5, lx, uh, ui, uj, d6 int32
	var ly, lz, lA, d7, cg, d8, lB, lC, uk, ul, lD, um, un, uo, d9, az int32
	var lE, ea, lF, lG, eb, ec, lH, ed, lI, up, uq, lJ, lK, lL, ur, us int32
	var p, lM, lN, ut, lO, uu, lP, uv, lQ, uw, lR, ux, lS, uy, lT, uz int32
	var lU, uA, lV, uB, lW, uC, lX, uD, lY, uE, lZ, uF, uG, ch, l4, aX int32
	var l5, l6, ee, uH, l7, l8, l9, aA, aY, ef, ma, mb, mc, md, me, mf int32
	var mg, eg, mh, eh, mi, mj, mk, uI, uJ, uK, uL, uM, uN, uO, uP, uQ int32
	var uR, uS, uT, uU, uV, uW, uX, ml, c, ei, uY, mm, uZ, ej, mn, u0 int32
	var ek, ci, u1, mo, mp, mq, u2, mr, u3, u4, ms, el, cj, u5, mt, mu int32
	var mv, u6, mw, u7, u8, mx, my, u9, mz, em, en, mA, mB, va, mC, vb int32
	var vc, mD, vd, eo, mE, ck, ve, mF, vf, mG, vg, mH, vh, mI, mJ, vi int32
	var vj, vk, vl, vm, ep, cl, vn, mK, mL, mM, vo, mN, vp, vq, mO, vr int32
	var vs, vt, mP, vu, vv, vw, eq, vx, mQ, er, cm, mR, es, vy, mS, et int32
	var mT, mU, mV, vz, mW, vA, vB, mX, vC, mY, cn, eu, vD, mZ, ev, ew int32
	var m0, m1, vE, m2, vF, vG, m3, m4, aa, co, vH, ex, ey, m5, m6, m7 int32
	var vI, m8, vJ, vK, m9, na, nb, ez, nc, cp, nd, ne, nf, ng, cq, eA int32
	var nh, eB, ni, nj, vL, nk, vM, vN, nl, nm, ab, eC, vO, eD, eE, nn int32
	var no, np, vP, nq, vQ, vR, nr, vS, vT, aZ, ns, nt, vU, cr, eF, vV int32
	var nu, nv, nw, nx, vW, ny, vX, vY, nz, vZ, v0, aB, eG, eH, eI, a0 int32
	var nA, nB, nC, v1, nD, v2, v3, nE, eJ, aC, nF, nG, nH, v4, nI, v5 int32
	var v6, nJ, aD, eK, eL, nK, nL, nM, v7, nN, v8, v9, nO, eM, nP, eN int32
	var cs, nQ, wa, nR, eO, nS, nT, wb, nU, wc, wd, nV, nW, eP, nX, nY int32
	var nZ, eQ, n0, n1, n2, eR, w, eS, eT, eU, aE, n3, n4, aF, a1, n5 int32
	var we, ct, n6, wf, n7, n8, eV, n9, oa, wg, ob, wh, wi, oc, wj, eW int32
	var od, x, wk, oe, of, og, eX, oh, oi, wl, oj, wm, wn, ok, wo, eY int32
	var cu, ol, wp, om, eZ, e0, on, oo, wq, op, wr, ws, oq, e1, aG, e2 int32
	var or, os, ot, wt, ou, wu, wv, ov, ww, wx, ow, ox, e3, e4, oy, oz int32
	var wy, oA, wz, wA, oB, e5, aH, e6, oC, oD, oE, wB, oF, wC, wD, oG int32
	var wE, wF, oH, e7, e8, oI, oJ, wG, oK, wH, wI, oL, e9, aI, fa, oM int32
	var oN, oO, wJ, oP, wK, wL, oQ, wM, wN, aJ, wO, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, fb, o0, o1, o2, fc, y, fd, fe, ff, aK, o3, o4 int32
	var aL, a2, o5, wP, cv, o6, wQ, o7, o8, fg, o9, pa, wR, pb, wS, wT int32
	var pc, wU, fh, pd, z, wV, pe, pf, pg, fi, ph, pi, wW, pj, wX, wY int32
	var pk, wZ, fj, cw, pl, w0, pm, fk, fl, pn, po, w1, pp, w2, w3, pq int32
	var fm, aM, fn, pr, ps, pt, w4, pu, w5, w6, pv, w7, w8, pw, px, fo int32
	var fp, py, pz, w9, pA, xa, xb, pB, fq, aN, fr, pC, pD, pE, xc, pF int32
	var xd, xe, pG, xf, xg, pH, fs, ft, pI, pJ, xh, pK, xi, xj, pL, fu int32
	var aO, fv, pM, pN, pO, xk, pP, xl, xm, pQ, xn, xo, aP, xp, pR, pS int32
	var pT, pU, pV, pW, pX, pY, xq, xr, fw, xs, pZ, fx, cx, p0, fy, xt int32
	var p1, fz, p2, p3, p4, xu, p5, xv, xw, p6, xx, p7, fA, p8, fB, xy int32
	var p9, fC, fD, qa, qb, xz, qc, xA, xB, qd, qe, ac, cy, xC, fE, fF int32
	var qf, qg, qh, xD, qi, xE, xF, qj, qk, ql, fG, qm, cz, qn, qo, qp int32
	var qq, fH, qr, fI, qs, fJ, qt, qu, xG, qv, xH, xI, qw, qx, ad, fK int32
	var xJ, fL, fM, qy, qz, qA, xK, qB, xL, xM, qC, xN, xO, a3, qD, qE int32
	var xP, cA, fN, xQ, qF, qG, qH, qI, xR, qJ, xS, xT, qK, xU, fO, qL int32
	var qM, qN, b, xV, qO, qP, qQ, xW, xX, qR, xY, xZ, qS, x0, x1, qT int32
	var cB, cC, cD int64
	_, _, _, _, _, _, _, _ = ra, sf, tq, tC, tI, vu, wO, xp
	q = l2
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if qU < 1 {
		goto ac
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	qV = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	if qV != 2 {
		goto ad
	}
	a4 = -201342849
	a5 = 0
ae:
	if a4&1 == 0 {
		goto G
	}
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a5+148))))
	if qW == 0 {
		goto G
	}
	a7 = 0
e:
	*(*int32)(unsafe.Add(a, uint32(fP)+44)) = a7
ad:
	ae = l0 + 2840
	q5 = m.G0
	g = q5 - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 2461016260608
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if cF < 1 {
		fX = -1
		fY = 0
		goto af
	}
	a8 = d
	fU = -1
	aQ = 0
ag:
	q6 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if q6 == 0 {
		goto ah
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	fV = q7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = fV
	*(*int32)(unsafe.Add(a, uint32(l0+2908+fV<<2))) = aQ
	q8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+aQ))) = uint8(q8)
	a9 = aQ
ai:
	fW = aQ + 1
	if cF != fW {
		a8 = a8 + 4
		fU = a9
		aQ = fW
		goto ag
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if 1 < cG {
		bc = a9
		f5 = cG
		goto aj
	}
	fX = a9
	fY = cG
af:
	af = fX
	fZ = fY
ak:
	f0 = 1
	f1 = fZ + f0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = f1
	ba = 2
	f2 = af + f0
	ra = base.B2i32(af < ba)
	if af < ba {
		goto al
	}
	bb = 0
am:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f1<<(uint(ba)%32)))) = bb
	f3 = bb << 2
	rb = 1
	*(*uint16)(unsafe.Add(a, uint32(d+f3))) = uint16(rb)
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+bb))) = uint8(f4)
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = rc + -1
	if fT == f4 {
		goto an
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	re = int32(*(*uint16)(unsafe.Add(a, uint32(fT+f3)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = rd - re
an:
	if af < ba {
		goto ao
	}
	cH = af
ap:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if cI < 2 {
		af = cH
		fZ = cI
		goto ak
	}
	bc = cH
	f5 = cI
aj:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bc
	bd = l0 + 5208
	ag = l0 + 2908
	D = int32(uint32(f5) >> 1)
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag+D<<2)))
	f6 = D << 1
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if f7 < f6 {
		bg = D
		goto f
	}
	E = f6
	f8 = f7
	be = D
ar:
	if E < f8 {
		goto as
	}
	F = E
g:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(d+cJ<<2))))
	gf = 2
	cK = *(*int32)(unsafe.Add(a, uint32(ag+F<<(uint(gf)%32))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(d+cK<<(uint(gf)%32)))))
	if uint32(gg) <= uint32(ge) {
		goto at
	}
	bg = be
f:
	*(*int32)(unsafe.Add(a, uint32(ag+bg<<2))) = cJ
	if 1 < D {
		D = D + -1
		goto aq
	}
	r = l0 + 5208
	j = l0 + 2908
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	A = cF
	bh = rj
au:
	gj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = gj
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bi = *(*int32)(unsafe.Add(a, uint32(j+bh<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bi
	if bh < 3 {
		bl = 1
		goto h
	}
	gk = 2
	gl = gj
	bj = 1
	G = gk
av:
	if G < gl {
		goto aw
	}
	H = G
i:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(d+bi<<(uint(gk)%32)))))
	gt = 2
	cM = *(*int32)(unsafe.Add(a, uint32(j+H<<(uint(gt)%32))))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(d+cM<<(uint(gt)%32)))))
	if uint32(gu) <= uint32(gs) {
		goto ax
	}
	bl = bj
h:
	ah = 2
	*(*int32)(unsafe.Add(a, uint32(j+bl<<(uint(ah)%32)))) = bi
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	gx = -1
	gy = ro + gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = gy
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(j+gy<<(uint(ah)%32)))) = cL
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	gz = rp + gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = gz
	*(*int32)(unsafe.Add(a, uint32(j+gz<<(uint(ah)%32)))) = cN
	gA = d + A<<(uint(ah)%32)
	gB = d + cN<<(uint(ah)%32)
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	gC = d + cL<<(uint(ah)%32)
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	rs = rq + rr
	*(*uint16)(unsafe.Add(a, uint32(gA))) = uint16(rs)
	gD = r + A
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(r+cL))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(r+cN))))
	if uint32(gF) < uint32(gE) {
		goto ay
	}
	gG = gF
az:
	gH = 1
	rt = gG + gH
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(rt)
	*(*uint16)(unsafe.Add(a, uint32(gB)+2)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(gC)+2)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = A
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if gI < 2 {
		bo = gH
		goto j
	}
	gJ = gI
	bm = 1
	I = 2
aA:
	if I < gJ {
		goto aB
	}
	J = I
k:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(gA))))
	gQ = 2
	cO = *(*int32)(unsafe.Add(a, uint32(j+J<<(uint(gQ)%32))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(d+cO<<(uint(gQ)%32)))))
	if uint32(gR) <= uint32(gP) {
		goto aC
	}
	bo = bm
j:
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(j+bo<<2))) = A
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if gU < gV {
		A = A + gU
		bh = gV
		goto au
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	gW = ry + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = gW
	cP = 2
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(j+gW<<(uint(cP)%32)))) = rz
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(bp)))
	rA = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cB
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	rC = *(*int32)(unsafe.Add(a, uint32(j+rB<<(uint(cP)%32))))
	rD = 0
	*(*uint16)(unsafe.Add(a, uint32(bq+rC<<(uint(cP)%32))+2)) = uint16(rD)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if 571 < cQ {
		goto l
	}
	cR = l0 + 2876
	cS = cQ<<2 + l0 + 2912
	g0 = 0
	g1 = cQ + -572
aD:
	br = *(*int32)(unsafe.Add(a, uint32(cS)))
	g2 = 2
	g3 = br << (uint(g2) % 32)
	cT = bq + g3
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+2)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bq+rE<<(uint(g2)%32))+2)))
	rF = base.B2i32(ai <= cU)
	if ai <= cU {
		goto aE
	}
	bs = cU + 1
aF:
	*(*uint16)(unsafe.Add(a, uint32(cT)+2)) = uint16(bs)
	if gZ < br {
		goto H
	}
	g4 = 1
	g5 = cR + bs<<(uint(g4)%32)
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(g5))))
	rH = rG + g4
	*(*uint16)(unsafe.Add(a, uint32(g5))) = uint16(rH)
	if br < gY {
		cV = 0
		goto aG
	}
	rI = *(*int32)(unsafe.Add(a, uint32(rA+(br-gY)<<2)))
	cV = rI
aG:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (cV+bs)*g6 + rJ
	if gX == 0 {
		goto H
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(gX+g3)+2)))
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = (cV+rK)*g6 + rL
H:
	cW = g0 + rF
	g7 = g1 + 1
	if g7 != 0 {
		cS = cS + 4
		g0 = cW
		g1 = g7
		goto aD
	}
	if cW == 0 {
		goto l
	}
	g8 = ai << 1
	g9 = cR + g8
	cX = cW
aH:
	bt = g8 + l0 + 2878
aI:
	cY = bt + -2
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(bt+-4))))
	if ha == 0 {
		bt = cY
		goto aI
	}
	hb = -1
	rM = ha + hb
	*(*uint16)(unsafe.Add(a, uint32(bt+-4))) = uint16(rM)
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	hc = 2
	rO = rN + hc
	*(*uint16)(unsafe.Add(a, uint32(cY))) = uint16(rO)
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	rQ = rP + hb
	*(*uint16)(unsafe.Add(a, uint32(g9))) = uint16(rQ)
	if hc < cX {
		cX = cX + -2
		goto aH
	}
	if ai == 0 {
		goto l
	}
	cZ = 573
	aj = ai
aJ:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(cR+aj<<1))))
	if hd == 0 {
		hj = cZ
		goto aK
	}
	c0 = cZ
	he = hd
aL:
	hf = c0
	c1 = l0 + 2904 + c0<<2
aM:
	c2 = hf + -1
	hg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gZ < hg {
		hf = c2
		c1 = c1 + -4
		goto aM
	}
	c3 = bq + hg<<2
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+2)))
	if aj == hh {
		goto aN
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (aj-hh)*rR + rS
	*(*uint16)(unsafe.Add(a, uint32(c3)+2)) = uint16(aj)
aN:
	hi = he + -1
	if hi != 0 {
		c0 = c2
		he = hi
		goto aL
	}
	hj = c2
aK:
	hk = aj + -1
	if hk != 0 {
		cZ = hj
		aj = hk
		goto aJ
	}
l:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	k = 1
	hl = rU << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hl)
	hm = (hl + rT) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hm)
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hn = (hm + rV) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hn)
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	ho = (hn + rW) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(ho)
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hp = (ho + rX) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hp)
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hq = (hp + rY) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hq)
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hr = (hq + rZ) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(hr)
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hs = (hr + r0) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(hs)
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ht = (hs + r1) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(ht)
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hu = (ht + r2) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(hu)
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hv = (hu + r3) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+22)) = uint16(hv)
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hw = (hv + r4) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(hw)
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hx = (r5 + hw) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(hx)
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hy = (r6 + hx) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(hy)
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	r8 = (hy + r7) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(r8)
	if bc < 0 {
		goto aO
	}
	bu = 0
aP:
	hz = d + bu<<2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(hz)+2)))
	if aR == 0 {
		goto aQ
	}
	hA = 1
	hB = g + aR<<(uint(hA)%32)
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(hB))))
	r9 = c4 + hA
	*(*uint16)(unsafe.Add(a, uint32(hB))) = uint16(r9)
	hC = aR & 3
	if uint32(aR) < 4 {
		hJ = 0
		hK = c4
		goto aR
	}
	hD = aR & 65532
	hE = 0
	ak = c4
aS:
	aS = 1
	c5 = 2
	hF = ((hE|ak&aS)<<(uint(c5)%32)|ak&c5|int32(uint32(ak)>>(uint(c5)%32))&aS)<<(uint(aS)%32) | int32(uint32(ak)>>3)&aS
	hG = hF << (uint(aS) % 32)
	hH = int32(uint32(ak) >> 4)
	hI = hD + -4
	if hI != 0 {
		hD = hI
		hE = hG
		ak = hH
		goto aS
	}
	if hC == 0 {
		hP = hF
		goto aT
	}
	hJ = hG
	hK = hH
aR:
	hL = hJ
	c6 = hK
	hM = hC
aU:
	c7 = 1
	hN = hL | c6&c7
	hO = hM + -1
	if hO != 0 {
		hL = hN << (uint(c7) % 32)
		c6 = int32(uint32(c6) >> (uint(c7) % 32))
		hM = hO
		goto aU
	}
	hP = hN
aT:
	*(*uint16)(unsafe.Add(a, uint32(hz))) = uint16(hP)
aQ:
	if bu != bc {
		bu = bu + 1
		goto aP
	}
aO:
	al = l0 + 2852
	sa = m.G0
	h = sa - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 2461016260608
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	c8 = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	if c8 < 1 {
		hV = -1
		hW = 0
		goto aV
	}
	bv = e
	hS = -1
	aT = 0
aW:
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if sb == 0 {
		goto aX
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	hT = sc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = hT
	*(*int32)(unsafe.Add(a, uint32(l0+2908+hT<<2))) = aT
	sd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+aT))) = uint8(sd)
	bw = aT
aY:
	hU = aT + 1
	if c8 != hU {
		bv = bv + 4
		hS = bw
		aT = hU
		goto aW
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if 1 < c9 {
		bz = bw
		h3 = c9
		goto aZ
	}
	hV = bw
	hW = c9
aV:
	am = hV
	hX = hW
a0:
	hY = 1
	hZ = hX + hY
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = hZ
	bx = 2
	h0 = am + hY
	sf = base.B2i32(am < bx)
	if am < bx {
		goto a1
	}
	by = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+hZ<<(uint(bx)%32)))) = by
	h1 = by << 2
	sg = 1
	*(*uint16)(unsafe.Add(a, uint32(e+h1))) = uint16(sg)
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+by))) = uint8(h2)
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = sh + -1
	if hR == h2 {
		goto a3
	}
	si = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(hR+h1)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = si - sj
a3:
	if am < bx {
		goto a4
	}
	da = am
a5:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if db < 2 {
		am = da
		hX = db
		goto a0
	}
	bz = da
	h3 = db
aZ:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bz
	bA = l0 + 5208
	an = l0 + 2908
	K = int32(uint32(h3) >> 1)
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(an+K<<2)))
	h4 = K << 1
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if h5 < h4 {
		bD = K
		goto m
	}
	L = h4
	h6 = h5
	bB = K
a7:
	if L < h6 {
		goto a8
	}
	N = L
n:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(e+dc<<2))))
	id = 2
	dd = *(*int32)(unsafe.Add(a, uint32(an+N<<(uint(id)%32))))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(e+dd<<(uint(id)%32)))))
	if uint32(ie) <= uint32(ic) {
		goto a9
	}
	bD = bB
m:
	*(*int32)(unsafe.Add(a, uint32(an+bD<<2))) = dc
	if 1 < K {
		K = K + -1
		goto a6
	}
	s = l0 + 5208
	l = l0 + 2908
	so = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	B = c8
	bE = so
ba:
	ii = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = ii
	de = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bF = *(*int32)(unsafe.Add(a, uint32(l+bE<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bF
	if bE < 3 {
		bI = 1
		goto o
	}
	ij = 2
	ik = ii
	bG = 1
	O = ij
bb:
	if O < ik {
		goto bc
	}
	P = O
p:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(e+bF<<(uint(ij)%32)))))
	ir = 2
	df = *(*int32)(unsafe.Add(a, uint32(l+P<<(uint(ir)%32))))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(e+df<<(uint(ir)%32)))))
	if uint32(is) <= uint32(iq) {
		goto bd
	}
	bI = bG
o:
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(l+bI<<(uint(ao)%32)))) = bF
	st = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	iv = -1
	iw = st + iv
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = iw
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(l+iw<<(uint(ao)%32)))) = de
	su = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	ix = su + iv
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = ix
	*(*int32)(unsafe.Add(a, uint32(l+ix<<(uint(ao)%32)))) = dg
	iy = e + B<<(uint(ao)%32)
	iz = e + dg<<(uint(ao)%32)
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(iz))))
	iA = e + de<<(uint(ao)%32)
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	sx = sv + sw
	*(*uint16)(unsafe.Add(a, uint32(iy))) = uint16(sx)
	iB = s + B
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(s+de))))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(s+dg))))
	if uint32(iD) < uint32(iC) {
		goto be
	}
	iE = iD
bf:
	iF = 1
	sy = iE + iF
	*(*uint8)(unsafe.Add(a, uint32(iB))) = uint8(sy)
	*(*uint16)(unsafe.Add(a, uint32(iz)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(iA)+2)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = B
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if iG < 2 {
		bL = iF
		goto q
	}
	iH = iG
	bJ = 1
	Q = 2
bg:
	if Q < iH {
		goto bh
	}
	R = Q
r:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	iO = 2
	dh = *(*int32)(unsafe.Add(a, uint32(l+R<<(uint(iO)%32))))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(e+dh<<(uint(iO)%32)))))
	if uint32(iP) <= uint32(iN) {
		goto bi
	}
	bL = bJ
q:
	iS = 1
	*(*int32)(unsafe.Add(a, uint32(l+bL<<2))) = B
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if iS < iT {
		B = B + iS
		bE = iT
		goto ba
	}
	sD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	iU = sD + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = iU
	di = 2
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(l+iU<<(uint(di)%32)))) = sE
	bM = *(*int32)(unsafe.Add(a, uint32(al)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(bM)))
	sF = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cC
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	sH = *(*int32)(unsafe.Add(a, uint32(l+sG<<(uint(di)%32))))
	sI = 0
	*(*uint16)(unsafe.Add(a, uint32(bN+sH<<(uint(di)%32))+2)) = uint16(sI)
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if 571 < dj {
		goto s
	}
	dk = l0 + 2876
	dl = dj<<2 + l0 + 2912
	iY = 0
	iZ = dj + -572
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(dl)))
	i0 = 2
	i1 = bO << (uint(i0) % 32)
	dm = bN + i1
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+2)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bN+sJ<<(uint(i0)%32))+2)))
	sK = base.B2i32(ap <= dn)
	if ap <= dn {
		goto bk
	}
	bP = dn + 1
bl:
	*(*uint16)(unsafe.Add(a, uint32(dm)+2)) = uint16(bP)
	if iX < bO {
		goto I
	}
	i2 = 1
	i3 = dk + bP<<(uint(i2)%32)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	sM = sL + i2
	*(*uint16)(unsafe.Add(a, uint32(i3))) = uint16(sM)
	if bO < iW {
		do = 0
		goto bm
	}
	sN = *(*int32)(unsafe.Add(a, uint32(sF+(bO-iW)<<2)))
	do = sN
bm:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (do+bP)*i4 + sO
	if iV == 0 {
		goto I
	}
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(iV+i1)+2)))
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = (do+sP)*i4 + sQ
I:
	dp = iY + sK
	i5 = iZ + 1
	if i5 != 0 {
		dl = dl + 4
		iY = dp
		iZ = i5
		goto bj
	}
	if dp == 0 {
		goto s
	}
	i6 = ap << 1
	i7 = dk + i6
	dq = dp
bn:
	bQ = i6 + l0 + 2878
bo:
	dr = bQ + -2
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+-4))))
	if i8 == 0 {
		bQ = dr
		goto bo
	}
	i9 = -1
	sR = i8 + i9
	*(*uint16)(unsafe.Add(a, uint32(bQ+-4))) = uint16(sR)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	ja = 2
	sT = sS + ja
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(sT)
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	sV = sU + i9
	*(*uint16)(unsafe.Add(a, uint32(i7))) = uint16(sV)
	if ja < dq {
		dq = dq + -2
		goto bn
	}
	if ap == 0 {
		goto s
	}
	ds = 573
	aq = ap
bp:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(dk+aq<<1))))
	if jb == 0 {
		jh = ds
		goto bq
	}
	dt = ds
	jc = jb
br:
	jd = dt
	du = l0 + 2904 + dt<<2
bs:
	dv = jd + -1
	je = *(*int32)(unsafe.Add(a, uint32(du)))
	if iX < je {
		jd = dv
		du = du + -4
		goto bs
	}
	dw = bN + je<<2
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+2)))
	if aq == jf {
		goto bt
	}
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (aq-jf)*sW + sX
	*(*uint16)(unsafe.Add(a, uint32(dw)+2)) = uint16(aq)
bt:
	jg = jc + -1
	if jg != 0 {
		dt = dv
		jc = jg
		goto br
	}
	jh = dv
bq:
	ji = aq + -1
	if ji != 0 {
		ds = jh
		aq = ji
		goto bp
	}
s:
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	n = 1
	jj = sZ << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(jj)
	jk = (jj + sY) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(jk)
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jl = (jk + s0) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(jl)
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jm = (jl + s1) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(jm)
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jn = (jm + s2) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(jn)
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jo = (jn + s3) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(jo)
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jp = (jo + s4) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(jp)
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jq = (jp + s5) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jq)
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jr = (jq + s6) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(jr)
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	js = (jr + s7) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(js)
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jt = (js + s8) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(jt)
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	ju = (jt + s9) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(ju)
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jv = (ta + ju) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(jv)
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jw = (tb + jv) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(jw)
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	td = (jw + tc) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(td)
	if bz < 0 {
		goto bu
	}
	bR = 0
bv:
	jx = e + bR<<2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(jx)+2)))
	if aU == 0 {
		goto bw
	}
	jy = 1
	jz = h + aU<<(uint(jy)%32)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	te = dx + jy
	*(*uint16)(unsafe.Add(a, uint32(jz))) = uint16(te)
	jA = aU & 3
	if uint32(aU) < 4 {
		jH = 0
		jI = dx
		goto bx
	}
	jB = aU & 65532
	jC = 0
	ar = dx
by:
	aV = 1
	dy = 2
	jD = ((jC|ar&aV)<<(uint(dy)%32)|ar&dy|int32(uint32(ar)>>(uint(dy)%32))&aV)<<(uint(aV)%32) | int32(uint32(ar)>>3)&aV
	jE = jD << (uint(aV) % 32)
	jF = int32(uint32(ar) >> 4)
	jG = jB + -4
	if jG != 0 {
		jB = jG
		jC = jE
		ar = jF
		goto by
	}
	if jA == 0 {
		jN = jD
		goto bz
	}
	jH = jE
	jI = jF
bx:
	jJ = jH
	dz = jI
	jK = jA
bA:
	dA = 1
	jL = jJ | dz&dA
	jM = jK + -1
	if jM != 0 {
		jJ = jL << (uint(dA) % 32)
		dz = int32(uint32(dz) >> (uint(dA) % 32))
		jK = jM
		goto bA
	}
	jN = jL
bz:
	*(*uint16)(unsafe.Add(a, uint32(jx))) = uint16(jN)
bw:
	if bR != bz {
		bR = bR + 1
		goto bv
	}
bu:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	S = l0 + 148
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	tf = 65535
	*(*uint16)(unsafe.Add(a, uint32(S+dC<<2+6))) = uint16(tf)
	jO = 0
	if dC < jO {
		goto bB
	}
	if dB != 0 {
		goto bC
	}
	jP = 138
bD:
	if dB != 0 {
		goto bE
	}
	jQ = 3
bF:
	jR = l0 + 2684
	dD = l0 + 154
	t = dB
	dE = jO
	dF = jP
	dG = jQ
	jS = dC + 1
	dH = -1
bG:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	bS = dE + 1
	if dF <= bS {
		goto J
	}
	if t != as {
		goto J
	}
	jZ = bS
	j0 = dF
	j1 = dG
	j2 = dH
bH:
	j3 = jS + -1
	if j3 != 0 {
		dD = dD + 4
		t = as
		dE = jZ
		dF = j0
		dG = j1
		jS = j3
		dH = j2
		goto bG
	}
bB:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	bT = l0 + 2440
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	tr = 65535
	*(*uint16)(unsafe.Add(a, uint32(bT+dJ<<2+6))) = uint16(tr)
	j4 = 0
	if dJ < j4 {
		goto bI
	}
	if dI != 0 {
		goto bJ
	}
	j5 = 138
bK:
	if dI != 0 {
		goto bL
	}
	j6 = 3
bM:
	j7 = l0 + 2684
	dK = l0 + 2446
	u = dI
	dL = j4
	dM = j5
	dN = j6
	j8 = dJ + 1
	dO = -1
bN:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	bU = dL + 1
	if dM <= bU {
		goto K
	}
	if u != at {
		goto K
	}
	kf = bU
	kg = dM
	kh = dN
	ki = dO
bO:
	kj = j8 + -1
	if kj != 0 {
		dK = dK + 4
		u = at
		dL = kf
		dM = kg
		dN = kh
		j8 = kj
		dO = ki
		goto bN
	}
bI:
	au = l0 + 2864
	tD = m.G0
	i = tD - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 2461016260608
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	kk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	dP = *(*int32)(unsafe.Add(a, uint32(kk)+12))
	if dP < 1 {
		kp = -1
		kq = 0
		goto bP
	}
	bV = f
	km = -1
	aW = 0
bQ:
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if tE == 0 {
		goto bR
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	kn = tF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = kn
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kn<<2))) = aW
	tG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+aW))) = uint8(tG)
	bW = aW
bS:
	ko = aW + 1
	if dP != ko {
		bV = bV + 4
		km = bW
		aW = ko
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if 1 < dQ {
		bZ = bW
		kx = dQ
		goto bT
	}
	kp = bW
	kq = dQ
bP:
	av = kp
	kr = kq
bU:
	ks = 1
	kt = kr + ks
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = kt
	bX = 2
	ku = av + ks
	tI = base.B2i32(av < bX)
	if av < bX {
		goto bV
	}
	bY = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kt<<(uint(bX)%32)))) = bY
	kv = bY << 2
	tJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f+kv))) = uint16(tJ)
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+bY))) = uint8(kw)
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = tK + -1
	if kl == kw {
		goto bX
	}
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(kl+kv)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = tL - tM
bX:
	if av < bX {
		goto bY
	}
	dR = av
bZ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if dS < 2 {
		av = dR
		kr = dS
		goto bU
	}
	bZ = dR
	kx = dS
bT:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bZ
	b0 = l0 + 5208
	aw = l0 + 2908
	T = int32(uint32(kx) >> 1)
b0:
	dT = *(*int32)(unsafe.Add(a, uint32(aw+T<<2)))
	ky = T << 1
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if kz < ky {
		b3 = T
		goto t
	}
	U = ky
	kA = kz
	b1 = T
b1:
	if U < kA {
		goto b2
	}
	V = U
u:
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(f+dT<<2))))
	kH = 2
	dU = *(*int32)(unsafe.Add(a, uint32(aw+V<<(uint(kH)%32))))
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(f+dU<<(uint(kH)%32)))))
	if uint32(kI) <= uint32(kG) {
		goto b3
	}
	b3 = b1
t:
	*(*int32)(unsafe.Add(a, uint32(aw+b3<<2))) = dT
	if 1 < T {
		T = T + -1
		goto b0
	}
	v = l0 + 5208
	o = l0 + 2908
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	C = dP
	b4 = tR
b4:
	kL = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = kL
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	b5 = *(*int32)(unsafe.Add(a, uint32(o+b4<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = b5
	if b4 < 3 {
		b8 = 1
		goto v
	}
	kM = 2
	kN = kL
	b6 = 1
	W = kM
b5:
	if W < kN {
		goto b6
	}
	X = W
w:
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(f+b5<<(uint(kM)%32)))))
	kU = 2
	dW = *(*int32)(unsafe.Add(a, uint32(o+X<<(uint(kU)%32))))
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(f+dW<<(uint(kU)%32)))))
	if uint32(kV) <= uint32(kT) {
		goto b7
	}
	b8 = b6
v:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(o+b8<<(uint(ax)%32)))) = b5
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	kY = -1
	kZ = tW + kY
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = kZ
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(o+kZ<<(uint(ax)%32)))) = dV
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	k0 = tX + kY
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = k0
	*(*int32)(unsafe.Add(a, uint32(o+k0<<(uint(ax)%32)))) = dX
	k1 = f + C<<(uint(ax)%32)
	k2 = f + dX<<(uint(ax)%32)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(k2))))
	k3 = f + dV<<(uint(ax)%32)
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(k3))))
	t0 = tY + tZ
	*(*uint16)(unsafe.Add(a, uint32(k1))) = uint16(t0)
	k4 = v + C
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dV))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dX))))
	if uint32(k6) < uint32(k5) {
		goto b8
	}
	k7 = k6
b9:
	k8 = 1
	t1 = k7 + k8
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(t1)
	*(*uint16)(unsafe.Add(a, uint32(k2)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(k3)+2)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = C
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if k9 < 2 {
		cb = k8
		goto x
	}
	la = k9
	b9 = 1
	Y = 2
ca:
	if Y < la {
		goto cb
	}
	Z = Y
y:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(k1))))
	lh = 2
	dY = *(*int32)(unsafe.Add(a, uint32(o+Z<<(uint(lh)%32))))
	li = int32(*(*uint16)(unsafe.Add(a, uint32(f+dY<<(uint(lh)%32)))))
	if uint32(li) <= uint32(lg) {
		goto cc
	}
	cb = b9
x:
	ll = 1
	*(*int32)(unsafe.Add(a, uint32(o+cb<<2))) = C
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if ll < lm {
		C = C + ll
		b4 = lm
		goto b4
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	ln = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = ln
	dZ = 2
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(o+ln<<(uint(dZ)%32)))) = t7
	cc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(cc)))
	t8 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cD
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	ua = *(*int32)(unsafe.Add(a, uint32(o+t9<<(uint(dZ)%32))))
	ub = 0
	*(*uint16)(unsafe.Add(a, uint32(cd+ua<<(uint(dZ)%32))+2)) = uint16(ub)
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if 571 < d0 {
		goto z
	}
	d1 = l0 + 2876
	d2 = d0<<2 + l0 + 2912
	lr = 0
	ls = d0 + -572
cd:
	ce = *(*int32)(unsafe.Add(a, uint32(d2)))
	lt = 2
	lu = ce << (uint(lt) % 32)
	d3 = cd + lu
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(d3)+2)))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(cd+uc<<(uint(lt)%32))+2)))
	ud = base.B2i32(ay <= d4)
	if ay <= d4 {
		goto ce
	}
	cf = d4 + 1
cf:
	*(*uint16)(unsafe.Add(a, uint32(d3)+2)) = uint16(cf)
	if lq < ce {
		goto L
	}
	lv = 1
	lw = d1 + cf<<(uint(lv)%32)
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(lw))))
	uf = ue + lv
	*(*uint16)(unsafe.Add(a, uint32(lw))) = uint16(uf)
	if ce < lp {
		d5 = 0
		goto cg
	}
	ug = *(*int32)(unsafe.Add(a, uint32(t8+(ce-lp)<<2)))
	d5 = ug
cg:
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (d5+cf)*lx + uh
	if lo == 0 {
		goto L
	}
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(lo+lu)+2)))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = (d5+ui)*lx + uj
L:
	d6 = lr + ud
	ly = ls + 1
	if ly != 0 {
		d2 = d2 + 4
		lr = d6
		ls = ly
		goto cd
	}
	if d6 == 0 {
		goto z
	}
	lz = ay << 1
	lA = d1 + lz
	d7 = d6
ch:
	cg = lz + l0 + 2878
ci:
	d8 = cg + -2
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(cg+-4))))
	if lB == 0 {
		cg = d8
		goto ci
	}
	lC = -1
	uk = lB + lC
	*(*uint16)(unsafe.Add(a, uint32(cg+-4))) = uint16(uk)
	ul = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	lD = 2
	um = ul + lD
	*(*uint16)(unsafe.Add(a, uint32(d8))) = uint16(um)
	un = int32(*(*uint16)(unsafe.Add(a, uint32(lA))))
	uo = un + lC
	*(*uint16)(unsafe.Add(a, uint32(lA))) = uint16(uo)
	if lD < d7 {
		d7 = d7 + -2
		goto ch
	}
	if ay == 0 {
		goto z
	}
	d9 = 573
	az = ay
cj:
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(d1+az<<1))))
	if lE == 0 {
		lK = d9
		goto ck
	}
	ea = d9
	lF = lE
cl:
	lG = ea
	eb = l0 + 2904 + ea<<2
cm:
	ec = lG + -1
	lH = *(*int32)(unsafe.Add(a, uint32(eb)))
	if lq < lH {
		lG = ec
		eb = eb + -4
		goto cm
	}
	ed = cd + lH<<2
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+2)))
	if az == lI {
		goto cn
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (az-lI)*up + uq
	*(*uint16)(unsafe.Add(a, uint32(ed)+2)) = uint16(az)
cn:
	lJ = lF + -1
	if lJ != 0 {
		ea = ec
		lF = lJ
		goto cl
	}
	lK = ec
ck:
	lL = az + -1
	if lL != 0 {
		d9 = lK
		az = lL
		goto cj
	}
z:
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	us = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	p = 1
	lM = us << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(lM)
	lN = (lM + ur) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(lN)
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	lO = (lN + ut) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(lO)
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	lP = (lO + uu) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(lP)
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	lQ = (lP + uv) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(lQ)
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	lR = (lQ + uw) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(lR)
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	lS = (lR + ux) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(lS)
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	lT = (lS + uy) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(lT)
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	lU = (lT + uz) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(lU)
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	lV = (lU + uA) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(lV)
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	lW = (lV + uB) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(lW)
	uC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	lX = (lW + uC) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(lX)
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	lY = (uD + lX) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+26)) = uint16(lY)
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	lZ = (uE + lY) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(lZ)
	uF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	uG = (lZ + uF) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(uG)
	if bZ < 0 {
		goto co
	}
	ch = 0
cp:
	l4 = f + ch<<2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+2)))
	if aX == 0 {
		goto cq
	}
	l5 = 1
	l6 = i + aX<<(uint(l5)%32)
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(l6))))
	uH = ee + l5
	*(*uint16)(unsafe.Add(a, uint32(l6))) = uint16(uH)
	l7 = aX & 3
	if uint32(aX) < 4 {
		me = 0
		mf = ee
		goto cr
	}
	l8 = aX & 65532
	l9 = 0
	aA = ee
cs:
	aY = 1
	ef = 2
	ma = ((l9|aA&aY)<<(uint(ef)%32)|aA&ef|int32(uint32(aA)>>(uint(ef)%32))&aY)<<(uint(aY)%32) | int32(uint32(aA)>>3)&aY
	mb = ma << (uint(aY) % 32)
	mc = int32(uint32(aA) >> 4)
	md = l8 + -4
	if md != 0 {
		l8 = md
		l9 = mb
		aA = mc
		goto cs
	}
	if l7 == 0 {
		mk = ma
		goto ct
	}
	me = mb
	mf = mc
cr:
	mg = me
	eg = mf
	mh = l7
cu:
	eh = 1
	mi = mg | eg&eh
	mj = mh + -1
	if mj != 0 {
		mg = mi << (uint(eh) % 32)
		eg = int32(uint32(eg) >> (uint(eh) % 32))
		mh = mj
		goto cu
	}
	mk = mi
ct:
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(mk)
cq:
	if ch != bZ {
		ch = ch + 1
		goto cp
	}
co:
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2746)))
	if uI == 0 {
		goto cv
	}
	c = 18
a:
	ei = 3
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	mm = c*ei + uY
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = mm + 17
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	ej = int32(uint32(uZ+10) >> (uint(ei) % 32))
	mn = int32(uint32(mm+27) >> (uint(ei) % 32))
	if uint32(ej) <= uint32(mn) {
		el = ej
		goto A
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if u0 == 4 {
		el = ej
		goto A
	}
	if l1 == 0 {
		goto cw
	}
	if uint32(q+4) <= uint32(mn) {
		goto M
	}
cw:
	ek = l3 + 4
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if ci < 14 {
		goto cx
	}
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mo = int32(int64(u1) | int64(ek<<(uint(ci)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(mo)
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mp + mq
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mp+u2))) = uint8(mo)
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mr + mq
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(mr+u3))) = uint8(u4)
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	aB = ms + -13
	eG = int32(uint32(ek&65535) >> (uint(16-ms) % 32))
cy:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aB
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eI = eH + 65280
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if aB < 12 {
		goto cz
	}
	nA = int32(int64(eG) | int64(eI<<(uint(aB)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nA)
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nB + nC
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nB+v1))) = uint8(nA)
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nD + nC
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nD+v2))) = uint8(v3)
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	eJ = int32(uint32(eI&65535) >> (uint(16-nE) % 32))
	aC = nE + -11
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aC
	if aC < 12 {
		goto cB
	}
	nF = int32(int64(eJ) | int64(a0<<(uint(aC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nF)
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nG + nH
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nG+v4))) = uint8(nF)
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nI + nH
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nI+v5))) = uint8(v6)
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	aD = nJ + -11
	eK = int32(uint32(a0&65535) >> (uint(16-nJ) % 32))
cC:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aD
	eL = c + 65533
	if aD < 13 {
		goto cD
	}
	nK = int32(int64(eK) | int64(eL<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nL + nM
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nL+v7))) = uint8(nK)
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nN + nM
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nN+v8))) = uint8(v9)
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	eM = nO + -12
	nP = int32(uint32(eL&65535) >> (uint(16-nO) % 32))
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eM
	eN = -1
	cs = eM
	nQ = nP
cF:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[95]))))
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wa<<2)+2686)))
	eO = int32(int64(nQ) | int64(nR<<(uint(cs)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(eO)
	if cs < 14 {
		goto cG
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nS + nT
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nS+wb))) = uint8(eO)
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nU + nT
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nU+wc))) = uint8(wd)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	nW = int32(uint32(nR) >> (uint(16-nV) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nW)
	eP = nV + -13
	nX = nW
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eP
	nY = eN + 1
	if c != nY {
		eN = nY
		cs = eP
		nQ = nX
		goto cF
	}
	nZ = 0
	if eH < nZ {
		goto cI
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if eQ != 0 {
		goto cJ
	}
	n0 = 3
cK:
	if eQ != 0 {
		goto cL
	}
	n1 = 138
cM:
	n2 = l0 + 2684
	eR = nZ
	w = eQ
	eS = n0
	eT = n1
	eU = -1
	aE = 0
cN:
	n3 = 1
	n4 = eR + n3
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(S+n4<<2)+2)))
	a1 = aE + n3
	if eT <= a1 {
		goto N
	}
	if w != aF {
		goto N
	}
	oV = eS
	oW = eT
	oX = eU
	oY = a1
cO:
	if eR != eH {
		eR = n4
		w = aF
		eS = oV
		eT = oW
		eU = oX
		aE = oY
		goto cN
	}
cI:
	oZ = 0
	if a0 < oZ {
		goto cP
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+2)))
	if fb != 0 {
		goto cQ
	}
	o0 = 3
cR:
	if fb != 0 {
		goto cS
	}
	o1 = 138
cT:
	o2 = l0 + 2684
	fc = oZ
	y = fb
	fd = o0
	fe = o1
	ff = -1
	aK = 0
cU:
	o3 = 1
	o4 = fc + o3
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(bT+o4<<2)+2)))
	a2 = aK + o3
	if fe <= a2 {
		goto O
	}
	if y != aL {
		goto O
	}
	pV = fd
	pW = fe
	pX = ff
	pY = a2
cV:
	if fc != a0 {
		fc = o4
		y = aL
		fd = pV
		fe = pW
		ff = pX
		aK = pY
		goto cU
	}
cP:
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if xq != 0 {
		goto cW
	}
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	cA = xr
cX:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1026)))
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1024)))
	qG = int32(int64(xQ) | int64(qF<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qG)
	if cA <= 16-fN {
		goto cY
	}
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qH + qI
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qH+xR))) = uint8(qG)
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qJ + qI
	xS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qJ+xS))) = uint8(xT)
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	xU = int32(uint32(qF) >> (uint(16-qK) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xU)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = fN + qK + -16
B:
	fO = 0
cZ:
	qL = l0 + fO
	qM = 0
	*(*uint16)(unsafe.Add(a, uint32(qL+152))) = uint16(qM)
	*(*uint16)(unsafe.Add(a, uint32(qL+148))) = uint16(qM)
	qN = fO + 8
	if qN != 1144 {
		fO = qN
		goto cZ
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = 0
	xV = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(xV)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = b
	if l3 == 0 {
		goto c0
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if qO < 9 {
		goto c1
	}
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qP + qQ
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(qP+xW))) = uint8(xX)
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qR + qQ
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qR+xY))) = uint8(xZ)
P:
	qT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = qT
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qT)
c0:
	return
cx:
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	aB = ci + 3
	eG = int32(int64(v0) | int64(ek<<(uint(ci)%32)))
	goto cy
Q:
	ep = l3 + 2
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if cl < 14 {
		goto c2
	}
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mK = int32(int64(vn) | int64(ep<<(uint(cl)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(mK)
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mL + mM
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mL+vo))) = uint8(mK)
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mN + mM
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(mN+vp))) = uint8(vq)
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	vr = int32(uint32(ep&65535) >> (uint(16-mO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vr)
	mP = mO + -13
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = mP
	vu = 19540704
	vv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if vv != 0 {
		goto c4
	}
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	cr = vw
c5:
	eF = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	nu = int32(*(*uint16)(unsafe.Add(a, _consts[98])))
	nv = int32(int64(vV) | int64(nu<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nv)
	if cr <= 16-eF {
		goto c6
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nw + nx
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nw+vW))) = uint8(nv)
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ny + nx
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(ny+vX))) = uint8(vY)
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	vZ = int32(uint32(nu) >> (uint(16-nz) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eF + nz + -16
c7:
	goto B
M:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if cj < 14 {
		goto c8
	}
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mt = int32(int64(u5) | int64(l3<<(uint(cj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mu + mv
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mu+u6))) = uint8(mt)
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mw + mv
	u7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(mw+u7))) = uint8(u8)
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	my = int32(uint32(l3&65535) >> (uint(16-mx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(my)
	em = mx + -13
	en = my
c9:
	if em < 9 {
		goto da
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mA + mB
	va = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mA+va))) = uint8(en)
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mC + mB
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(mC+vb))) = uint8(vc)
R:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eo
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(eo)
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mE + ck
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mE+ve))) = uint8(q)
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mF + ck
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mG = 8
	vg = int32(uint32(q) >> (uint(mG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mF+vf))) = uint8(vg)
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mH + ck
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mI = q ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(mH+vh))) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mJ + ck
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vj = int32(uint32(mI) >> (uint(mG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mJ+vi))) = uint8(vj)
	if q == eo {
		goto S
	}
	if q == 0 {
		goto S
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, vk+vl, l1, q)
S:
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vm + q
	goto B
A:
	if l1 == 0 {
		goto Q
	}
	if uint32(el) < uint32(q+4) {
		goto Q
	}
	goto M
ac:
	el = q + 5
	goto A
db:
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if qY != 0 {
		goto b
	}
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if qZ != 0 {
		goto b
	}
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if q0 != 0 {
		goto b
	}
	cE = 0
dc:
	a6 = l0 + cE
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+276))))
	if q1 != 0 {
		goto b
	}
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+280))))
	if q2 != 0 {
		goto b
	}
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+284))))
	if q3 != 0 {
		goto b
	}
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+288))))
	if q4 != 0 {
		goto b
	}
	fR = cE + 16
	if fR == 896 {
		a7 = 0
		goto e
	}
	cE = fR
	goto dc
G:
	if a4&2 == 0 {
		goto dd
	}
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a5+152))))
	if qX != 0 {
		a7 = 0
		goto e
	}
dd:
	fQ = a5 + 8
	if fQ != 128 {
		a4 = int32(uint32(a4) >> 2)
		a5 = fQ
		goto ae
	}
	goto db
b:
	a7 = 1
	goto e
ah:
	q9 = 0
	*(*uint16)(unsafe.Add(a, uint32(a8+2))) = uint16(q9)
	a9 = fU
	goto ai
al:
	bb = f2
	goto am
ao:
	cH = f2
	goto ap
de:
	bg = F
	goto f
as:
	f9 = E | 1
	bf = 2
	ga = *(*int32)(unsafe.Add(a, uint32(ag+f9<<(uint(bf)%32))))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(d+ga<<(uint(bf)%32)))))
	gc = *(*int32)(unsafe.Add(a, uint32(ag+E<<(uint(bf)%32))))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(d+gc<<(uint(bf)%32)))))
	if uint32(gb) < uint32(gd) {
		goto T
	}
	if gb == gd {
		goto df
	}
	F = E
	goto g
T:
	F = f9
	goto g
df:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bd+ga))))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(bd+gc))))
	if uint32(rg) < uint32(rf) {
		F = E
		goto g
	}
	goto T
at:
	if ge != gg {
		goto dg
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(bd+cJ))))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(bd+cK))))
	if !(uint32(ri) < uint32(rh)) {
		bg = be
		goto f
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(ag+be<<2))) = cK
	gh = F << 1
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if gh <= gi {
		E = gh
		f8 = gi
		be = F
		goto ar
	}
	goto de
dh:
	bl = H
	goto h
aw:
	gm = G | 1
	bk = 2
	gn = *(*int32)(unsafe.Add(a, uint32(j+gm<<(uint(bk)%32))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(d+gn<<(uint(bk)%32)))))
	gq = *(*int32)(unsafe.Add(a, uint32(j+G<<(uint(bk)%32))))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(d+gq<<(uint(bk)%32)))))
	if uint32(gp) < uint32(gr) {
		goto U
	}
	if gp == gr {
		goto di
	}
	H = G
	goto i
U:
	H = gm
	goto i
di:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(r+gn))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(r+gq))))
	if uint32(rl) < uint32(rk) {
		H = G
		goto i
	}
	goto U
ax:
	if gs != gu {
		goto dj
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(r+bi))))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(r+cM))))
	if !(uint32(rn) < uint32(rm)) {
		bl = bj
		goto h
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(j+bj<<2))) = cM
	gv = H << 1
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if gv <= gw {
		gl = gw
		bj = H
		G = gv
		goto av
	}
	goto dh
ay:
	gG = gE
	goto az
dk:
	bo = J
	goto j
aB:
	gK = I | 1
	bn = 2
	gL = *(*int32)(unsafe.Add(a, uint32(j+gK<<(uint(bn)%32))))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(d+gL<<(uint(bn)%32)))))
	gN = *(*int32)(unsafe.Add(a, uint32(j+I<<(uint(bn)%32))))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(d+gN<<(uint(bn)%32)))))
	if uint32(gM) < uint32(gO) {
		goto V
	}
	if gM == gO {
		goto dl
	}
	J = I
	goto k
V:
	J = gK
	goto k
dl:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(r+gL))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(r+gN))))
	if uint32(rv) < uint32(ru) {
		J = I
		goto k
	}
	goto V
aC:
	if gP != gR {
		goto dm
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(r+cO))))
	if !(uint32(rx) < uint32(rw)) {
		bo = bm
		goto j
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(j+bm<<2))) = cO
	gS = J << 1
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if gS <= gT {
		gJ = gT
		bm = J
		I = gS
		goto aA
	}
	goto dk
aE:
	bs = ai
	goto aF
aX:
	se = 0
	*(*uint16)(unsafe.Add(a, uint32(bv+2))) = uint16(se)
	bw = hS
	goto aY
a1:
	by = h0
	goto a2
a4:
	da = h0
	goto a5
dn:
	bD = N
	goto m
a8:
	h7 = L | 1
	bC = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(an+h7<<(uint(bC)%32))))
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(e+h8<<(uint(bC)%32)))))
	ia = *(*int32)(unsafe.Add(a, uint32(an+L<<(uint(bC)%32))))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(e+ia<<(uint(bC)%32)))))
	if uint32(h9) < uint32(ib) {
		goto W
	}
	if h9 == ib {
		goto do
	}
	N = L
	goto n
W:
	N = h7
	goto n
do:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(bA+h8))))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ia))))
	if uint32(sl) < uint32(sk) {
		N = L
		goto n
	}
	goto W
a9:
	if ic != ie {
		goto dp
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(bA+dc))))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(bA+dd))))
	if !(uint32(sn) < uint32(sm)) {
		bD = bB
		goto m
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(an+bB<<2))) = dd
	ig = N << 1
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if ig <= ih {
		L = ig
		h6 = ih
		bB = N
		goto a7
	}
	goto dn
dq:
	bI = P
	goto o
bc:
	il = O | 1
	bH = 2
	im = *(*int32)(unsafe.Add(a, uint32(l+il<<(uint(bH)%32))))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(e+im<<(uint(bH)%32)))))
	io = *(*int32)(unsafe.Add(a, uint32(l+O<<(uint(bH)%32))))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(e+io<<(uint(bH)%32)))))
	if uint32(in) < uint32(ip) {
		goto X
	}
	if in == ip {
		goto dr
	}
	P = O
	goto p
X:
	P = il
	goto p
dr:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(s+im))))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(s+io))))
	if uint32(sq) < uint32(sp) {
		P = O
		goto p
	}
	goto X
bd:
	if iq != is {
		goto ds
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(s+bF))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(s+df))))
	if !(uint32(ss) < uint32(sr)) {
		bI = bG
		goto o
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(l+bG<<2))) = df
	it = P << 1
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if it <= iu {
		ik = iu
		bG = P
		O = it
		goto bb
	}
	goto dq
be:
	iE = iC
	goto bf
dt:
	bL = R
	goto q
bh:
	iI = Q | 1
	bK = 2
	iJ = *(*int32)(unsafe.Add(a, uint32(l+iI<<(uint(bK)%32))))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(e+iJ<<(uint(bK)%32)))))
	iL = *(*int32)(unsafe.Add(a, uint32(l+Q<<(uint(bK)%32))))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(e+iL<<(uint(bK)%32)))))
	if uint32(iK) < uint32(iM) {
		goto Y
	}
	if iK == iM {
		goto du
	}
	R = Q
	goto r
Y:
	R = iI
	goto r
du:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(s+iJ))))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(s+iL))))
	if uint32(sA) < uint32(sz) {
		R = Q
		goto r
	}
	goto Y
bi:
	if iN != iP {
		goto dv
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(s+dh))))
	if !(uint32(sC) < uint32(sB)) {
		bL = bJ
		goto q
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(l+bJ<<2))) = dh
	iQ = R << 1
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if iQ <= iR {
		iH = iR
		bJ = R
		Q = iQ
		goto bg
	}
	goto dt
bk:
	bP = ap
	goto bl
bC:
	jP = 7
	goto bD
bE:
	jQ = 4
	goto bF
J:
	if dG <= bS {
		goto dw
	}
	jT = jR + t<<2
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(jT))))
	th = tg + bS
	*(*uint16)(unsafe.Add(a, uint32(jT))) = uint16(th)
C:
	if as != 0 {
		goto dx
	}
	jX = 138
	jY = 3
dy:
	jZ = 0
	j0 = jX
	j1 = jY
	j2 = t
	goto bH
dw:
	if t == 0 {
		goto dz
	}
	if t == dH {
		goto dA
	}
	jU = jR + t<<2
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	tj = ti + 1
	*(*uint16)(unsafe.Add(a, uint32(jU))) = uint16(tj)
dA:
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	tl = tk + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(tl)
	goto C
dz:
	if !(9 < dE) {
		tm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
		tn = tm + 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(tn)
		goto C
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	tp = to + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(tp)
	goto C
dx:
	tq = base.B2i32(t == as)
	if t == as {
		goto dB
	}
	jV = 4
dC:
	if t == as {
		goto dD
	}
	jW = 7
dE:
	jX = jW
	jY = jV
	goto dy
dB:
	jV = 3
	goto dC
dD:
	jW = 6
	goto dE
bJ:
	j5 = 7
	goto bK
bL:
	j6 = 4
	goto bM
K:
	if dN <= bU {
		goto dF
	}
	j9 = j7 + u<<2
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(j9))))
	tt = ts + bU
	*(*uint16)(unsafe.Add(a, uint32(j9))) = uint16(tt)
D:
	if at != 0 {
		goto dG
	}
	kd = 138
	ke = 3
dH:
	kf = 0
	kg = kd
	kh = ke
	ki = u
	goto bO
dF:
	if u == 0 {
		goto dI
	}
	if u == dO {
		goto dJ
	}
	ka = j7 + u<<2
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(ka))))
	tv = tu + 1
	*(*uint16)(unsafe.Add(a, uint32(ka))) = uint16(tv)
dJ:
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	tx = tw + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(tx)
	goto D
dI:
	if !(9 < dL) {
		ty = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
		tz = ty + 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(tz)
		goto D
	}
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	tB = tA + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(tB)
	goto D
dG:
	tC = base.B2i32(u == at)
	if u == at {
		goto dK
	}
	kb = 4
dL:
	if u == at {
		goto dM
	}
	kc = 7
dN:
	kd = kc
	ke = kb
	goto dH
dK:
	kb = 3
	goto dL
dM:
	kc = 6
	goto dN
bR:
	tH = 0
	*(*uint16)(unsafe.Add(a, uint32(bV+2))) = uint16(tH)
	bW = km
	goto bS
bV:
	bY = ku
	goto bW
bY:
	dR = ku
	goto bZ
dO:
	b3 = V
	goto t
b2:
	kB = U | 1
	b2 = 2
	kC = *(*int32)(unsafe.Add(a, uint32(aw+kB<<(uint(b2)%32))))
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(f+kC<<(uint(b2)%32)))))
	kE = *(*int32)(unsafe.Add(a, uint32(aw+U<<(uint(b2)%32))))
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(f+kE<<(uint(b2)%32)))))
	if uint32(kD) < uint32(kF) {
		goto Z
	}
	if kD == kF {
		goto dP
	}
	V = U
	goto u
Z:
	V = kB
	goto u
dP:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(b0+kC))))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(b0+kE))))
	if uint32(tO) < uint32(tN) {
		V = U
		goto u
	}
	goto Z
b3:
	if kG != kI {
		goto dQ
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(b0+dT))))
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0+dU))))
	if !(uint32(tQ) < uint32(tP)) {
		b3 = b1
		goto t
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(aw+b1<<2))) = dU
	kJ = V << 1
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if kJ <= kK {
		U = kJ
		kA = kK
		b1 = V
		goto b1
	}
	goto dO
dR:
	b8 = X
	goto v
b6:
	kO = W | 1
	b7 = 2
	kP = *(*int32)(unsafe.Add(a, uint32(o+kO<<(uint(b7)%32))))
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+kP<<(uint(b7)%32)))))
	kR = *(*int32)(unsafe.Add(a, uint32(o+W<<(uint(b7)%32))))
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(f+kR<<(uint(b7)%32)))))
	if uint32(kQ) < uint32(kS) {
		goto aa
	}
	if kQ == kS {
		goto dS
	}
	X = W
	goto w
aa:
	X = kO
	goto w
dS:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(v+kP))))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(v+kR))))
	if uint32(tT) < uint32(tS) {
		X = W
		goto w
	}
	goto aa
b7:
	if kT != kV {
		goto dT
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(v+b5))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(v+dW))))
	if !(uint32(tV) < uint32(tU)) {
		b8 = b6
		goto v
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(o+b6<<2))) = dW
	kW = X << 1
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if kW <= kX {
		kN = kX
		b6 = X
		W = kW
		goto b5
	}
	goto dR
b8:
	k7 = k5
	goto b9
dU:
	cb = Z
	goto x
cb:
	lb = Y | 1
	ca = 2
	lc = *(*int32)(unsafe.Add(a, uint32(o+lb<<(uint(ca)%32))))
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(f+lc<<(uint(ca)%32)))))
	le = *(*int32)(unsafe.Add(a, uint32(o+Y<<(uint(ca)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(f+le<<(uint(ca)%32)))))
	if uint32(ld) < uint32(lf) {
		goto ab
	}
	if ld == lf {
		goto dV
	}
	Z = Y
	goto y
ab:
	Z = lb
	goto y
dV:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+lc))))
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+le))))
	if uint32(t3) < uint32(t2) {
		Z = Y
		goto y
	}
	goto ab
cc:
	if lg != li {
		goto dW
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dY))))
	if !(uint32(t5) < uint32(t4)) {
		cb = b9
		goto x
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(o+b9<<2))) = dY
	lj = Z << 1
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if lj <= lk {
		la = lk
		b9 = Z
		Y = lj
		goto ca
	}
	goto dU
ce:
	cf = ay
	goto cf
cv:
	uJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2690)))
	if uJ != 0 {
		c = 17
		goto a
	}
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2742)))
	if uK != 0 {
		c = 16
		goto a
	}
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2694)))
	if uL != 0 {
		c = 15
		goto a
	}
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2738)))
	if uM != 0 {
		c = 14
		goto a
	}
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2698)))
	if uN != 0 {
		c = 13
		goto a
	}
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2734)))
	if uO != 0 {
		c = 12
		goto a
	}
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2702)))
	if uP != 0 {
		c = 11
		goto a
	}
	uQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2730)))
	if uQ != 0 {
		c = 10
		goto a
	}
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2706)))
	if uR != 0 {
		c = 9
		goto a
	}
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2726)))
	if uS != 0 {
		c = 8
		goto a
	}
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2710)))
	if uT != 0 {
		c = 7
		goto a
	}
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2722)))
	if uU != 0 {
		c = 6
		goto a
	}
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2714)))
	if uV != 0 {
		c = 5
		goto a
	}
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2718)))
	if uW != 0 {
		c = 4
		goto a
	}
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2686)))
	if uX != 0 {
		goto dX
	}
	ml = 2
dY:
	c = ml
	goto a
dX:
	ml = 3
	goto dY
c8:
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mz = int32(int64(u9) | int64(l3<<(uint(cj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(mz)
	em = cj + 3
	en = mz
	goto c9
da:
	if em < 1 {
		goto R
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mD + 1
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mD+vd))) = uint8(en)
	goto R
c2:
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	vt = int32(int64(vs) | int64(ep<<(uint(cl)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vt)
	mP = cl + 3
	goto c3
c4:
	eq = 0
dZ:
	vx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	mQ = vx + eq
	er = int32(*(*uint8)(unsafe.Add(a, uint32(mQ+2))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	if cm != 0 {
		goto d0
	}
	mR = er << 2
	es = int32(*(*uint16)(unsafe.Add(a, uint32(mR)+uint32(_consts[100]))))
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(mR)+uint32(_consts[101]))))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	mT = int32(int64(vy) | int64(mS<<(uint(et)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(mT)
	if et <= 16-es {
		goto d1
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mU + mV
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mU+vz))) = uint8(mT)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mW + mV
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(mW+vA))) = uint8(vB)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	vC = int32(uint32(mS) >> (uint(16-mX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vC)
	aZ = es + mX + -16
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aZ
	ns = aZ
d2:
	nt = eq + 3
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if uint32(nt) < uint32(vU) {
		eq = nt
		goto dZ
	}
	cr = ns
	goto c5
d0:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[102]))))
	cn = mY << 2
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+uint32(_consts[103]))))
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+uint32(_consts[104]))))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	ew = int32(int64(vD) | int64(mZ<<(uint(ev)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(ew)
	if ev <= 16-eu {
		goto d3
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m0 + m1
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m0+vE))) = uint8(ew)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + m1
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(m2+vF))) = uint8(vG)
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	m4 = int32(uint32(mZ) >> (uint(16-m3) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(m4)
	aa = eu + m3 + -16
	co = m4
d4:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aa
	if uint32((mY+-28)&255) < 236 {
		cp = aa
		nd = co
		goto d5
	}
	vH = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	ex = er - vH
	ey = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	if aa <= 16-ey {
		goto d6
	}
	m5 = int32(int64(co) | int64(ex<<(uint(aa)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(m5)
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m6 + m7
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m6+vI))) = uint8(m5)
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m8 + m7
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(m8+vJ))) = uint8(vK)
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	na = int32(uint32(ex&65535) >> (uint(16-m9) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(na)
	ez = ey + m9 + -16
	nc = na
d7:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = ez
	cp = ez
	nd = nc
d5:
	ne = cm + -1
	if uint32(cm) < 257 {
		goto d8
	}
	nf = int32(uint32(ne)>>7) + 19540128
d9:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf))))
	cq = ng << 2
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+uint32(_consts[107]))))
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+uint32(_consts[108]))))
	eB = int32(int64(nd) | int64(nh<<(uint(cp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(eB)
	if cp <= 16-eA {
		goto ea
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ni + nj
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ni+vL))) = uint8(eB)
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nk + nj
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nk+vM))) = uint8(vN)
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	nm = int32(uint32(nh) >> (uint(16-nl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nm)
	ab = eA + nl + -16
	eC = nm
eb:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = ab
	if uint32(ng) < 4 {
		ns = ab
		goto d2
	}
	vO = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[109])))
	eD = ne - vO
	eE = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[110])))
	if ab <= 16-eE {
		goto ec
	}
	nn = int32(int64(eC) | int64(eD<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nn)
	no = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	np = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = no + np
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(no+vP))) = uint8(nn)
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nq + np
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(nq+vQ))) = uint8(vR)
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	vS = int32(uint32(eD&65535) >> (uint(16-nr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vS)
	aZ = eE + nr + -16
	goto E
d1:
	aZ = et + es
	goto E
d3:
	aa = ev + eu
	co = ew
	goto d4
d6:
	nb = int32(int64(co) | int64(ex<<(uint(aa)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(nb)
	ez = ey + aa
	nc = nb
	goto d7
d8:
	nf = cm + 19539871
	goto d9
ea:
	ab = cp + eA
	eC = eB
	goto eb
ec:
	vT = int32(int64(eC) | int64(eD<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(vT)
	aZ = eE + ab
	goto E
c6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = cr + eF
	goto c7
cz:
	eJ = int32(int64(eG) | int64(eI<<(uint(aB)%32)))
	aC = aB + 5
	goto cA
cB:
	aD = aC + 5
	eK = int32(int64(eJ) | int64(a0<<(uint(aC)%32)))
	goto cC
cD:
	eM = aD + 4
	nP = int32(int64(eK) | int64(eL<<(uint(aD)%32)))
	goto cE
cG:
	eP = cs + 3
	nX = eO
	goto cH
cJ:
	n0 = 4
	goto cK
cL:
	n1 = 7
	goto cM
N:
	if eS <= a1 {
		goto ed
	}
	n5 = n2 + w<<2
	we = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	ct = we
	n6 = a1
ee:
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(n5))))
	n8 = int32(int64(wf) | int64(n7<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(n8)
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(n5)+2)))
	if ct <= 16-eV {
		goto ef
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n9 + oa
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n9+wg))) = uint8(n8)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ob + oa
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(ob+wh))) = uint8(wi)
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wj = int32(uint32(n7) >> (uint(16-oc) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wj)
	eW = eV + oc + -16
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eW
	od = n6 + -1
	if od != 0 {
		ct = eW
		n6 = od
		goto ee
	}
eh:
	if aF != 0 {
		goto ei
	}
	oT = 3
	oU = 138
ej:
	oV = oT
	oW = oU
	oX = w
	oY = 0
	goto cO
ed:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if w == 0 {
		goto ek
	}
	if w != eU {
		goto el
	}
	cu = x
	ol = a1
em:
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	om = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	eZ = int32(int64(wp) | int64(om<<(uint(cu)%32)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if cu <= 16-e0 {
		goto en
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(eZ)
	on = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = on + oo
	wq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(on+wq))) = uint8(eZ)
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = op + oo
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(op+wr))) = uint8(ws)
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	e1 = int32(uint32(om) >> (uint(16-oq) % 32))
	aG = e0 + oq + -16
eo:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aG
	e2 = ol + 65533
	if aG < 15 {
		goto ep
	}
	or = int32(int64(e1) | int64(e2<<(uint(aG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(or)
	os = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ot = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = os + ot
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(os+wt))) = uint8(or)
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ou + ot
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(ou+wu))) = uint8(wv)
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	ww = int32(uint32(e2&65535) >> (uint(16-ov) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(ww)
	aJ = ov + -14
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aJ
	goto eh
ef:
	eW = ct + eV
	goto eg
ek:
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	if 9 < aE {
		goto eq
	}
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	e3 = int32(int64(ow) | int64(ox<<(uint(x)%32)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if x <= 16-e4 {
		goto er
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(e3)
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oy + oz
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oy+wy))) = uint8(e3)
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oA + oz
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(oA+wz))) = uint8(wA)
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	e5 = int32(uint32(ox) >> (uint(16-oB) % 32))
	aH = e4 + oB + -16
es:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aH
	e6 = aE + 65534
	if aH < 14 {
		goto et
	}
	oC = int32(int64(e5) | int64(e6<<(uint(aH)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD + oE
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oD+wB))) = uint8(oC)
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oE
	wC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(oF+wC))) = uint8(wD)
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wE = int32(uint32(e6&65535) >> (uint(16-oG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wE)
	aJ = oG + -13
	goto c
el:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	oe = n2 + w<<2
	of = int32(*(*uint16)(unsafe.Add(a, uint32(oe))))
	og = int32(int64(wk) | int64(of<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(og)
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(oe)+2)))
	if x <= 16-eX {
		goto eu
	}
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oh + oi
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oh+wl))) = uint8(og)
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oj + oi
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(oj+wm))) = uint8(wn)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wo = int32(uint32(of) >> (uint(16-ok) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wo)
	eY = eX + ok + -16
ev:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = eY
	cu = eY
	ol = aE
	goto em
eu:
	eY = x + eX
	goto ev
en:
	e1 = eZ
	aG = cu + e0
	goto eo
ep:
	wx = int32(int64(e1) | int64(e2<<(uint(aG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wx)
	aJ = aG + 2
	goto c
eq:
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	e7 = int32(int64(ow) | int64(oH<<(uint(x)%32)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if x <= 16-e8 {
		goto ew
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(e7)
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oI + oJ
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oI+wG))) = uint8(e7)
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oK + oJ
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(oK+wH))) = uint8(wI)
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	e9 = int32(uint32(oH) >> (uint(16-oL) % 32))
	aI = e8 + oL + -16
ex:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aI
	fa = aE + 65526
	if aI < 10 {
		goto ey
	}
	oM = int32(int64(e9) | int64(fa<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(oM)
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oN + oO
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oN+wJ))) = uint8(oM)
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oP + oO
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(oP+wK))) = uint8(wL)
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wM = int32(uint32(fa&65535) >> (uint(16-oQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wM)
	aJ = oQ + -9
	goto c
er:
	e5 = e3
	aH = x + e4
	goto es
et:
	wF = int32(int64(e5) | int64(e6<<(uint(aH)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wF)
	aJ = aH + 3
	goto c
ew:
	e9 = e7
	aI = x + e8
	goto ex
ey:
	wN = int32(int64(e9) | int64(fa<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wN)
	aJ = aI + 7
	goto c
ei:
	wO = base.B2i32(w == aF)
	if w == aF {
		goto ez
	}
	oR = 7
eA:
	if w == aF {
		goto eB
	}
	oS = 4
eC:
	oT = oS
	oU = oR
	goto ej
ez:
	oR = 6
	goto eA
eB:
	oS = 3
	goto eC
cQ:
	o0 = 4
	goto cR
cS:
	o1 = 7
	goto cT
O:
	if fd <= a2 {
		goto eD
	}
	o5 = o2 + y<<2
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	cv = wP
	o6 = a2
eE:
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(o5))))
	o8 = int32(int64(wQ) | int64(o7<<(uint(cv)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(o8)
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(o5)+2)))
	if cv <= 16-fg {
		goto eF
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o9 + pa
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o9+wR))) = uint8(o8)
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pb + pa
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pb+wS))) = uint8(wT)
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wU = int32(uint32(o7) >> (uint(16-pc) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wU)
	fh = fg + pc + -16
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = fh
	pd = o6 + -1
	if pd != 0 {
		cv = fh
		o6 = pd
		goto eE
	}
eH:
	if aL != 0 {
		goto eI
	}
	pT = 3
	pU = 138
eJ:
	pV = pT
	pW = pU
	pX = y
	pY = 0
	goto cV
eD:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if y == 0 {
		goto eK
	}
	if y != ff {
		goto eL
	}
	cw = z
	pl = a2
eM:
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fk = int32(int64(w0) | int64(pm<<(uint(cw)%32)))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if cw <= 16-fl {
		goto eN
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(fk)
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	po = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pn + po
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pn+w1))) = uint8(fk)
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pp + po
	w2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pp+w2))) = uint8(w3)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	fm = int32(uint32(pm) >> (uint(16-pq) % 32))
	aM = fl + pq + -16
eO:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aM
	fn = pl + 65533
	if aM < 15 {
		goto eP
	}
	pr = int32(int64(fm) | int64(fn<<(uint(aM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(pr)
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ps + pt
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ps+w4))) = uint8(pr)
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pu + pt
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pu+w5))) = uint8(w6)
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	w7 = int32(uint32(fn&65535) >> (uint(16-pv) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(w7)
	aP = pv + -14
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aP
	goto eH
eF:
	fh = cv + fg
	goto eG
eK:
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	if 9 < aK {
		goto eQ
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fo = int32(int64(pw) | int64(px<<(uint(z)%32)))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if z <= 16-fp {
		goto eR
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(fo)
	py = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = py + pz
	w9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(py+w9))) = uint8(fo)
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pA + pz
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pA+xa))) = uint8(xb)
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	fq = int32(uint32(px) >> (uint(16-pB) % 32))
	aN = fp + pB + -16
eS:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aN
	fr = aK + 65534
	if aN < 14 {
		goto eT
	}
	pC = int32(int64(fq) | int64(fr<<(uint(aN)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(pC)
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pD + pE
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pD+xc))) = uint8(pC)
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pF + pE
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pF+xd))) = uint8(xe)
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	xf = int32(uint32(fr&65535) >> (uint(16-pG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xf)
	aP = pG + -13
	goto d
eL:
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	pe = o2 + y<<2
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(pe))))
	pg = int32(int64(wV) | int64(pf<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(pg)
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(pe)+2)))
	if z <= 16-fi {
		goto eU
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ph + pi
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ph+wW))) = uint8(pg)
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pj + pi
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pj+wX))) = uint8(wY)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	wZ = int32(uint32(pf) >> (uint(16-pk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(wZ)
	fj = fi + pk + -16
eV:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = fj
	cw = fj
	pl = aK
	goto eM
eU:
	fj = z + fi
	goto eV
eN:
	fm = fk
	aM = cw + fl
	goto eO
eP:
	w8 = int32(int64(fm) | int64(fn<<(uint(aM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(w8)
	aP = aM + 2
	goto d
eQ:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fs = int32(int64(pw) | int64(pH<<(uint(z)%32)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if z <= 16-ft {
		goto eW
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(fs)
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pI + pJ
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pI+xh))) = uint8(fs)
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pK + pJ
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pK+xi))) = uint8(xj)
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	fu = int32(uint32(pH) >> (uint(16-pL) % 32))
	aO = ft + pL + -16
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = aO
	fv = aK + 65526
	if aO < 10 {
		goto eY
	}
	pM = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(pM)
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pN + pO
	xk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pN+xk))) = uint8(pM)
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pP + pO
	xl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(pP+xl))) = uint8(xm)
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	xn = int32(uint32(fv&65535) >> (uint(16-pQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xn)
	aP = pQ + -9
	goto d
eR:
	fq = fo
	aN = z + fp
	goto eS
eT:
	xg = int32(int64(fq) | int64(fr<<(uint(aN)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xg)
	aP = aN + 3
	goto d
eW:
	fu = fs
	aO = z + ft
	goto eX
eY:
	xo = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xo)
	aP = aO + 7
	goto d
eI:
	xp = base.B2i32(y == aL)
	if y == aL {
		goto eZ
	}
	pR = 7
e0:
	if y == aL {
		goto e1
	}
	pS = 4
e2:
	pT = pS
	pU = pR
	goto eJ
eZ:
	pR = 6
	goto e0
e1:
	pS = 3
	goto e2
cW:
	fw = 0
e3:
	xs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	pZ = xs + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(pZ+2))))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(pZ))))
	if cx != 0 {
		goto e4
	}
	p0 = S + fx<<2
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(p0)+2)))
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(p0))))
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	p2 = int32(int64(xt) | int64(p1<<(uint(fz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(p2)
	if fz <= 16-fy {
		goto e5
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p3 + p4
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p3+xu))) = uint8(p2)
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p5 + p4
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(p5+xv))) = uint8(xw)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	xx = int32(uint32(p1) >> (uint(16-p6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xx)
	a3 = fy + p6 + -16
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = a3
	qD = a3
e6:
	qE = fw + 3
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if uint32(qE) < uint32(xP) {
		fw = qE
		goto e3
	}
	cA = qD
	goto cX
e4:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[102]))))
	fA = p7 << 2
	p8 = S + fA
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(p8)+1030)))
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(p8)+1028)))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	fD = int32(int64(xy) | int64(p9<<(uint(fC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(fD)
	if fC <= 16-fB {
		goto e7
	}
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qa + qb
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qa+xz))) = uint8(fD)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qb
	xA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qc+xA))) = uint8(xB)
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	qe = int32(uint32(p9) >> (uint(16-qd) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qe)
	ac = fB + qd + -16
	cy = qe
e8:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = ac
	if uint32((p7+-28)&255) < 236 {
		cz = ac
		qn = cy
		goto e9
	}
	xC = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[105])))
	fE = fx - xC
	fF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
	if ac <= 16-fF {
		goto fa
	}
	qf = int32(int64(cy) | int64(fE<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qf)
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qg + qh
	xD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qg+xD))) = uint8(qf)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qh
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qi+xE))) = uint8(xF)
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	qk = int32(uint32(fE&65535) >> (uint(16-qj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qk)
	fG = fF + qj + -16
	qm = qk
fb:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = fG
	cz = fG
	qn = qm
e9:
	qo = cx + -1
	if uint32(cx) < 257 {
		goto fc
	}
	qp = int32(uint32(qo)>>7) + 19540128
fd:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp))))
	fH = qq << 2
	qr = bT + fH
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(qr)+2)))
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(qr))))
	fJ = int32(int64(qn) | int64(qs<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(fJ)
	if cz <= 16-fI {
		goto fe
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qu
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qt+xG))) = uint8(fJ)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + qu
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+xH))) = uint8(xI)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	qx = int32(uint32(qs) >> (uint(16-qw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qx)
	ad = fI + qw + -16
	fK = qx
ff:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = ad
	if uint32(qq) < 4 {
		qD = ad
		goto e6
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[109])))
	fL = qo - xJ
	fM = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[110])))
	if ad <= 16-fM {
		goto fg
	}
	qy = int32(int64(fK) | int64(fL<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(qy)
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qz + qA
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qz+xK))) = uint8(qy)
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qB + qA
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(qB+xL))) = uint8(xM)
	qC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	xN = int32(uint32(fL&65535) >> (uint(16-qC) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xN)
	a3 = fM + qC + -16
	goto F
e5:
	a3 = fz + fy
	goto F
e7:
	ac = fC + fB
	cy = fD
	goto e8
fa:
	ql = int32(int64(cy) | int64(fE<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(ql)
	fG = fF + ac
	qm = ql
	goto fb
fc:
	qp = cx + 19539871
	goto fd
fe:
	ad = cz + fI
	fK = fJ
	goto ff
fg:
	xO = int32(int64(fK) | int64(fL<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = uint16(xO)
	a3 = fM + ad
	goto F
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = cA + fN
	goto B
c1:
	if qO < 1 {
		goto P
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qS + 1
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(qS+x0))) = uint8(x1)
	goto P
}
func Fn8733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cx, c, b, aA, aB, X, y, aC, v, cy, cz, aD, cA, cB, z, aE int32
	var Y, aF, aG, p, aH, aI, aJ, A, aK, cC, B, aL, cD, aM, cE, cF int32
	var cG, Z, aa, C, aN, D, q, h, ab, aO, aP, i, aQ, E, aR, F int32
	var aS, aT, aU, aV, cH, cI, j, aW, aX, ac, aY, cJ, cK, aZ, a0, G int32
	var f, d, cL, g, H, a1, ad, I, a2, a3, J, k, a4, K, a5, a6 int32
	var a7, a8, cM, cN, l, a9, ba, ae, bb, cO, cP, bc, bd, L, r, cQ int32
	var be, bf, af, cR, bg, bh, bi, cS, bj, cT, cU, bk, bl, bm, bn, bo int32
	var cV, bp, bq, N, n, br, O, bs, bt, bu, bv, cW, cX, o, bw, bx int32
	var ag, by, cY, cZ, bz, bA, P, bB, bC, c0, bD, ah, c1, Q, bE, c2 int32
	var s, bF, bG, R, c3, c4, c5, ai, aj, ak, bH, bI, S, bJ, bK, al int32
	var c6, am, c7, T, bL, bM, c8, c9, da, an, bN, db, dc, dd, ao, bO int32
	var bP, bQ, ap, U, aq, bR, bS, de, df, bT, dg, dh, di, ar, t, bU int32
	var as, bV, bW, at, au, bX, av, bY, dj, dk, bZ, b0, b1, dl, dm, e int32
	var b2, b3, dn, b4, do, b5, dp, b6, dq, b7, dr, b8, ds, b9, dt, ca int32
	var du, cb, dv, cc, dw, cd, dx, ce, dy, cf, dz, dA, V, cg, w, ch int32
	var ci, aw, dB, cj, ck, cl, u, x, ax, cm, cn, co, cp, cq, cr, cs int32
	var ay, ct, az, cu, cv, cw int32
	var W int64
	_ = cC
	cx = m.G0
	c = cx - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 2461016260608
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if X < 1 {
		aF = -1
		aG = 0
		goto l
	}
	y = b
	aC = -1
	v = 0
m:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cy == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	aD = cz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = aD
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aD<<2))) = v
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+v))) = uint8(cA)
	z = v
o:
	aE = v + 1
	if X != aE {
		y = y + 4
		aC = z
		v = aE
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if 1 < Y {
		C = z
		aN = Y
		goto p
	}
	aF = z
	aG = Y
l:
	p = aF
	aH = aG
q:
	aI = 1
	aJ = aH + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = aJ
	A = 2
	aK = p + aI
	cC = base.B2i32(p < A)
	if p < A {
		goto r
	}
	B = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aJ<<(uint(A)%32)))) = B
	aL = B << 2
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(b+aL))) = uint16(cD)
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+B))) = uint8(aM)
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = cE + -1
	if aB == aM {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aL)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = cF - cG
t:
	if p < A {
		goto u
	}
	Z = p
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if aa < 2 {
		p = Z
		aH = aa
		goto q
	}
	C = Z
	aN = aa
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	D = l0 + 5208
	q = l0 + 2908
	h = int32(uint32(aN) >> 1)
w:
	ab = *(*int32)(unsafe.Add(a, uint32(q+h<<2)))
	aO = h << 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if aP < aO {
		G = h
		goto a
	}
	i = aO
	aQ = aP
	E = h
x:
	if i < aQ {
		goto y
	}
	j = i
b:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+ab<<2))))
	aX = 2
	ac = *(*int32)(unsafe.Add(a, uint32(q+j<<(uint(aX)%32))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b+ac<<(uint(aX)%32)))))
	if uint32(aY) <= uint32(aW) {
		goto z
	}
	G = E
a:
	*(*int32)(unsafe.Add(a, uint32(q+G<<2))) = ab
	if 1 < h {
		h = h + -1
		goto w
	}
	f = l0 + 5208
	d = l0 + 2908
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	g = X
	H = cL
A:
	a1 = H + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = a1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	I = *(*int32)(unsafe.Add(a, uint32(d+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = I
	if H < 3 {
		L = 1
		goto c
	}
	a2 = 2
	a3 = a1
	J = 1
	k = a2
B:
	if k < a3 {
		goto C
	}
	l = k
d:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+I<<(uint(a2)%32)))))
	ba = 2
	ae = *(*int32)(unsafe.Add(a, uint32(d+l<<(uint(ba)%32))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+ae<<(uint(ba)%32)))))
	if uint32(bb) <= uint32(a9) {
		goto D
	}
	L = J
c:
	r = 2
	*(*int32)(unsafe.Add(a, uint32(d+L<<(uint(r)%32)))) = I
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	be = -1
	bf = cQ + be
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = bf
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bf<<(uint(r)%32)))) = ad
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	bg = cR + be
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = bg
	*(*int32)(unsafe.Add(a, uint32(d+bg<<(uint(r)%32)))) = af
	bh = b + g<<(uint(r)%32)
	bi = b + af<<(uint(r)%32)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = b + ad<<(uint(r)%32)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	cU = cS + cT
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cU)
	bk = f + g
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+af))))
	if uint32(bm) < uint32(bl) {
		goto E
	}
	bn = bm
F:
	bo = 1
	cV = bn + bo
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cV)
	*(*uint16)(unsafe.Add(a, uint32(bi)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(bj)+2)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = g
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if bp < 2 {
		P = bo
		goto e
	}
	bq = bp
	N = 1
	n = 2
G:
	if n < bq {
		goto H
	}
	o = n
f:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	bx = 2
	ag = *(*int32)(unsafe.Add(a, uint32(d+o<<(uint(bx)%32))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+ag<<(uint(bx)%32)))))
	if uint32(by) <= uint32(bw) {
		goto I
	}
	P = N
e:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(d+P<<2))) = g
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if bB < bC {
		g = g + bB
		H = bC
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	bD = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = bD
	ah = 2
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bD<<(uint(ah)%32)))) = c1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = W
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+c3<<(uint(ah)%32))))
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(R+c4<<(uint(ah)%32))+2)) = uint16(c5)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if 571 < ai {
		goto g
	}
	aj = l0 + 2876
	ak = ai<<2 + l0 + 2912
	bH = 0
	bI = ai + -572
J:
	S = *(*int32)(unsafe.Add(a, uint32(ak)))
	bJ = 2
	bK = S << (uint(bJ) % 32)
	al = R + bK
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(R+c6<<(uint(bJ)%32))+2)))
	c7 = base.B2i32(s <= am)
	if s <= am {
		goto K
	}
	T = am + 1
L:
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(T)
	if bG < S {
		goto h
	}
	bL = 1
	bM = aj + T<<(uint(bL)%32)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	c9 = c8 + bL
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(c9)
	if S < bF {
		an = 0
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(c2+(S-bF)<<2)))
	an = da
M:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (an+T)*bN + db
	if bE == 0 {
		goto h
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bE+bK)+2)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = (an+dc)*bN + dd
h:
	ao = bH + c7
	bO = bI + 1
	if bO != 0 {
		ak = ak + 4
		bH = ao
		bI = bO
		goto J
	}
	if ao == 0 {
		goto g
	}
	bP = s << 1
	bQ = aj + bP
	ap = ao
N:
	U = bP + l0 + 2878
O:
	aq = U + -2
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(U+-4))))
	if bR == 0 {
		U = aq
		goto O
	}
	bS = -1
	de = bR + bS
	*(*uint16)(unsafe.Add(a, uint32(U+-4))) = uint16(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bT = 2
	dg = df + bT
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dg)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	di = dh + bS
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(di)
	if bT < ap {
		ap = ap + -2
		goto N
	}
	if s == 0 {
		goto g
	}
	ar = 573
	t = s
P:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aj+t<<1))))
	if bU == 0 {
		b0 = ar
		goto Q
	}
	as = ar
	bV = bU
R:
	bW = as
	at = l0 + 2904 + as<<2
S:
	au = bW + -1
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if bG < bX {
		bW = au
		at = at + -4
		goto S
	}
	av = R + bX<<2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	if t == bY {
		goto T
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (t-bY)*dj + dk
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(t)
T:
	bZ = bV + -1
	if bZ != 0 {
		as = au
		bV = bZ
		goto R
	}
	b0 = au
Q:
	b1 = t + -1
	if b1 != 0 {
		ar = b0
		t = b1
		goto P
	}
g:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	e = 1
	b2 = dm << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b2)
	b3 = (b2 + dl) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b3)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	b4 = (b3 + dn) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b4)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	b5 = (b4 + do) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(b5)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	b6 = (b5 + dp) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(b6)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	b7 = (b6 + dq) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b7)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	b8 = (b7 + dr) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b8)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	b9 = (b8 + ds) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b9)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ca = (b9 + dt) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ca)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	cb = (ca + du) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cb)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	cc = (cb + dv) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(cc)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	cd = (cc + dw) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cd)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	ce = (dx + cd) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ce)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	cf = (dy + ce) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cf)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	dA = (cf + dz) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dA)
	if C < 0 {
		goto U
	}
	V = 0
V:
	cg = b + V<<2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	if w == 0 {
		goto W
	}
	ch = 1
	ci = c + w<<(uint(ch)%32)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	dB = aw + ch
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(dB)
	cj = w & 3
	if uint32(w) < 4 {
		cq = 0
		cr = aw
		goto X
	}
	ck = w & 65532
	cl = 0
	u = aw
Y:
	x = 1
	ax = 2
	cm = ((cl|u&x)<<(uint(ax)%32)|u&ax|int32(uint32(u)>>(uint(ax)%32))&x)<<(uint(x)%32) | int32(uint32(u)>>3)&x
	cn = cm << (uint(x) % 32)
	co = int32(uint32(u) >> 4)
	cp = ck + -4
	if cp != 0 {
		ck = cp
		cl = cn
		u = co
		goto Y
	}
	if cj == 0 {
		cw = cm
		goto Z
	}
	cq = cn
	cr = co
X:
	cs = cq
	ay = cr
	ct = cj
aa:
	az = 1
	cu = cs | ay&az
	cv = ct + -1
	if cv != 0 {
		cs = cu << (uint(az) % 32)
		ay = int32(uint32(ay) >> (uint(az) % 32))
		ct = cv
		goto aa
	}
	cw = cu
Z:
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(cw)
W:
	if V != C {
		V = V + 1
		goto V
	}
U:
	return
n:
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(cB)
	z = aC
	goto o
r:
	B = aK
	goto s
u:
	Z = aK
	goto v
ab:
	G = j
	goto a
y:
	aR = i | 1
	F = 2
	aS = *(*int32)(unsafe.Add(a, uint32(q+aR<<(uint(F)%32))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<(uint(F)%32)))))
	aU = *(*int32)(unsafe.Add(a, uint32(q+i<<(uint(F)%32))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b+aU<<(uint(F)%32)))))
	if uint32(aT) < uint32(aV) {
		goto i
	}
	if aT == aV {
		goto ac
	}
	j = i
	goto b
i:
	j = aR
	goto b
ac:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(D+aS))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D+aU))))
	if uint32(cI) < uint32(cH) {
		j = i
		goto b
	}
	goto i
z:
	if aW != aY {
		goto ad
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+ab))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(D+ac))))
	if !(uint32(cK) < uint32(cJ)) {
		G = E
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(q+E<<2))) = ac
	aZ = j << 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if aZ <= a0 {
		i = aZ
		aQ = a0
		E = j
		goto x
	}
	goto ab
ae:
	L = l
	goto c
C:
	a4 = k | 1
	K = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(d+a4<<(uint(K)%32))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a5<<(uint(K)%32)))))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+k<<(uint(K)%32))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a7<<(uint(K)%32)))))
	if uint32(a6) < uint32(a8) {
		goto j
	}
	if a6 == a8 {
		goto af
	}
	l = k
	goto d
j:
	l = a4
	goto d
af:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f+a5))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f+a7))))
	if uint32(cN) < uint32(cM) {
		l = k
		goto d
	}
	goto j
D:
	if a9 != bb {
		goto ag
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f+ae))))
	if !(uint32(cP) < uint32(cO)) {
		L = J
		goto c
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d+J<<2))) = ae
	bc = l << 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if bc <= bd {
		a3 = bd
		J = l
		k = bc
		goto B
	}
	goto ae
E:
	bn = bl
	goto F
ah:
	P = o
	goto e
H:
	br = n | 1
	O = 2
	bs = *(*int32)(unsafe.Add(a, uint32(d+br<<(uint(O)%32))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b+bs<<(uint(O)%32)))))
	bu = *(*int32)(unsafe.Add(a, uint32(d+n<<(uint(O)%32))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+bu<<(uint(O)%32)))))
	if uint32(bt) < uint32(bv) {
		goto k
	}
	if bt == bv {
		goto ai
	}
	o = n
	goto f
k:
	o = br
	goto f
ai:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f+bs))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f+bu))))
	if uint32(cX) < uint32(cW) {
		o = n
		goto f
	}
	goto k
I:
	if bw != by {
		goto aj
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+ag))))
	if !(uint32(cZ) < uint32(cY)) {
		P = N
		goto e
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(d+N<<2))) = ag
	bz = o << 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if bz <= bA {
		bq = bA
		N = o
		n = bz
		goto G
	}
	goto ah
K:
	T = s
	goto L
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, bc, e, bd, f, be, bf, b, a2, ap, J, g, a1, bg, az, h int32
	var aq, aA, bh, ar, i, aB, bi, aC, j, aD, bj, aE, k, as, aF, bk int32
	var l, at, aG, bl, n, aH, bm, o, aI, bn, p, aJ, bo, q, aK, bp int32
	var r, aL, bq, s, aM, br, K, aN, bs, L, aO, bt, t, aP, bu, c int32
	var a3, u, aQ, bv, a4, N, bw, aR, v, bx, aS, w, by, aT, x, bz int32
	var y, bA, z, bB, A, bC, B, bD, C, bE, D, bF, E, bG, F, bH int32
	var G, bI, H, bJ, I, bK, au, bL, av, bM, a5, aw, bN, aU, ax, bO int32
	var a6, O, bP, aV, P, bQ, Q, bR, R, bS, S, bT, T, bU, U, bV int32
	var V, bW, W, bX, X, bY, Y, bZ, Z, b0, aa, b1, ab, b2, aW, ac int32
	var b3, aX, ad, b4, aY, ae, b5, aZ, af, b6, ag, b7, ah, b8, ai, b9 int32
	var aj, ca, ak, cb, al, cc, am, cd, an, ce, ao, cf, ay, cg, a0, ch int32
	var a7, a8, a9, ba, bb int32
	if l2 == 0 {
	} else {
		d = l0 + 12
		bc = *(*int32)(unsafe.Add(a, uint32(d)))
		e = l0 + 8
		bd = *(*int32)(unsafe.Add(a, uint32(e)))
		f = l0 + 4
		be = *(*int32)(unsafe.Add(a, uint32(f)))
		bf = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = l1
		a2 = l2
		ap = bc
		J = bd
		g = be
		a1 = bf
		for {
			bg = *(*int32)(unsafe.Add(a, uint32(b)))
			az = 7
			h = base.I32_rotl(a1+bg+((J^ap)&g^ap)+-680876936, az) + g
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			aq = 4
			aA = b + aq
			bh = *(*int32)(unsafe.Add(a, uint32(aA)))
			ar = 12
			i = base.I32_rotl(ap+bh+((g^J)&h^J)+-389564586, ar) + h
			*(*int32)(unsafe.Add(a, uint32(d))) = i
			aB = b + 8
			bi = *(*int32)(unsafe.Add(a, uint32(aB)))
			aC = 17
			j = base.I32_rotl(J+bi+((h^g)&i^g)+606105819, aC) + i
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			aD = b + ar
			bj = *(*int32)(unsafe.Add(a, uint32(aD)))
			aE = 22
			k = base.I32_rotl(g+bj+((i^h)&j^h)+-1044525330, aE) + j
			*(*int32)(unsafe.Add(a, uint32(f))) = k
			as = 16
			aF = b + as
			bk = *(*int32)(unsafe.Add(a, uint32(aF)))
			l = base.I32_rotl(h+bk+((j^i)&k^i)+-176418897, az) + k
			*(*int32)(unsafe.Add(a, uint32(l0))) = l
			at = 20
			aG = b + at
			bl = *(*int32)(unsafe.Add(a, uint32(aG)))
			n = base.I32_rotl(i+bl+((k^j)&l^j)+1200080426, ar) + l
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			aH = b + 24
			bm = *(*int32)(unsafe.Add(a, uint32(aH)))
			o = base.I32_rotl(bm+j+((l^k)&n^k)+-1473231341, aC) + n
			*(*int32)(unsafe.Add(a, uint32(e))) = o
			aI = b + 28
			bn = *(*int32)(unsafe.Add(a, uint32(aI)))
			p = base.I32_rotl(bn+k+((n^l)&o^l)+-45705983, aE) + o
			*(*int32)(unsafe.Add(a, uint32(f))) = p
			aJ = b + 32
			bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
			q = base.I32_rotl(bo+l+((o^n)&p^n)+1770035416, az) + p
			*(*int32)(unsafe.Add(a, uint32(l0))) = q
			aK = b + 36
			bp = *(*int32)(unsafe.Add(a, uint32(aK)))
			r = base.I32_rotl(bp+n+((p^o)&q^o)+-1958414417, ar) + q
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			aL = b + 40
			bq = *(*int32)(unsafe.Add(a, uint32(aL)))
			s = base.I32_rotl(bq+o+((q^p)&r^p)+-42063, aC) + r
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			aM = b + 44
			br = *(*int32)(unsafe.Add(a, uint32(aM)))
			K = base.I32_rotl(br+p+((r^q)&s^q)+-1990404162, aE) + s
			*(*int32)(unsafe.Add(a, uint32(f))) = K
			aN = b + 48
			bs = *(*int32)(unsafe.Add(a, uint32(aN)))
			L = base.I32_rotl(bs+q+((s^r)&K^r)+1804603682, az) + K
			*(*int32)(unsafe.Add(a, uint32(l0))) = L
			aO = b + 52
			bt = *(*int32)(unsafe.Add(a, uint32(aO)))
			t = base.I32_rotl(bt+r+((K^s)&L^s)+-40341101, ar) + L
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			aP = b + 56
			bu = *(*int32)(unsafe.Add(a, uint32(aP)))
			c = -1
			a3 = t ^ c
			u = base.I32_rotl(bu+s+(t&L|K&a3)+-1502002290, aC) + t
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			aQ = b + 60
			bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
			a4 = u ^ c
			N = base.I32_rotl(bv+K+(u&t|L&a4)+1236535329, aE) + u
			*(*int32)(unsafe.Add(a, uint32(f))) = N
			bw = *(*int32)(unsafe.Add(a, uint32(aA)))
			aR = 5
			v = base.I32_rotl(bw+L+(N&t|u&a3)+-165796510, aR) + N
			*(*int32)(unsafe.Add(a, uint32(l0))) = v
			bx = *(*int32)(unsafe.Add(a, uint32(aH)))
			aS = 9
			w = base.I32_rotl(bx+t+(v&u|N&a4)+-1069501632, aS) + v
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			by = *(*int32)(unsafe.Add(a, uint32(aM)))
			aT = 14
			x = base.I32_rotl(by+u+((w^v)&N^v)+643717713, aT) + w
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			bz = *(*int32)(unsafe.Add(a, uint32(b)))
			y = base.I32_rotl(bz+N+((x^w)&v^w)+-373897302, at) + x
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			bA = *(*int32)(unsafe.Add(a, uint32(aG)))
			z = base.I32_rotl(bA+v+((y^x)&w^x)+-701558691, aR) + y
			*(*int32)(unsafe.Add(a, uint32(l0))) = z
			bB = *(*int32)(unsafe.Add(a, uint32(aL)))
			A = base.I32_rotl(bB+w+((z^y)&x^y)+38016083, aS) + z
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			bC = *(*int32)(unsafe.Add(a, uint32(aQ)))
			B = base.I32_rotl(bC+x+((A^z)&y^z)+-660478335, aT) + A
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			bD = *(*int32)(unsafe.Add(a, uint32(aF)))
			C = base.I32_rotl(bD+y+((B^A)&z^A)+-405537848, at) + B
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			bE = *(*int32)(unsafe.Add(a, uint32(aK)))
			D = base.I32_rotl(bE+z+((C^B)&A^B)+568446438, aR) + C
			*(*int32)(unsafe.Add(a, uint32(l0))) = D
			bF = *(*int32)(unsafe.Add(a, uint32(aP)))
			E = base.I32_rotl(bF+A+((D^C)&B^C)+-1019803690, aS) + D
			*(*int32)(unsafe.Add(a, uint32(d))) = E
			bG = *(*int32)(unsafe.Add(a, uint32(aD)))
			F = base.I32_rotl(bG+B+((E^D)&C^D)+-187363961, aT) + E
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
			G = base.I32_rotl(bH+C+((F^E)&D^E)+1163531501, at) + F
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			bI = *(*int32)(unsafe.Add(a, uint32(aO)))
			H = base.I32_rotl(bI+D+((G^F)&E^F)+-1444681467, aR) + G
			*(*int32)(unsafe.Add(a, uint32(l0))) = H
			bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
			I = base.I32_rotl(bJ+E+((H^G)&F^G)+-51403784, aS) + H
			*(*int32)(unsafe.Add(a, uint32(d))) = I
			bK = *(*int32)(unsafe.Add(a, uint32(aI)))
			au = base.I32_rotl(bK+F+((I^H)&G^H)+1735328473, aT) + I
			*(*int32)(unsafe.Add(a, uint32(e))) = au
			bL = *(*int32)(unsafe.Add(a, uint32(aN)))
			av = base.I32_rotl(bL+G+((au^I)&H^I)+-1926607734, at) + au
			*(*int32)(unsafe.Add(a, uint32(f))) = av
			bM = *(*int32)(unsafe.Add(a, uint32(aG)))
			a5 = av ^ au
			aw = base.I32_rotl(bM+H+(a5^I)+-378558, aq) + av
			*(*int32)(unsafe.Add(a, uint32(l0))) = aw
			bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
			aU = 11
			ax = base.I32_rotl(bN+I+(aw^a5)+-2022574463, aU) + aw
			*(*int32)(unsafe.Add(a, uint32(d))) = ax
			bO = *(*int32)(unsafe.Add(a, uint32(aM)))
			a6 = ax ^ aw
			O = base.I32_rotl(bO+au+(a6^av)+1839030562, as) + ax
			*(*int32)(unsafe.Add(a, uint32(e))) = O
			bP = *(*int32)(unsafe.Add(a, uint32(aP)))
			aV = 23
			P = base.I32_rotl(bP+av+(a6^O)+-35309556, aV) + O
			*(*int32)(unsafe.Add(a, uint32(f))) = P
			bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
			Q = base.I32_rotl(bQ+aw+(O^ax^P)+-1530992060, aq) + P
			*(*int32)(unsafe.Add(a, uint32(l0))) = Q
			bR = *(*int32)(unsafe.Add(a, uint32(aF)))
			R = base.I32_rotl(bR+ax+(P^O^Q)+1272893353, aU) + Q
			*(*int32)(unsafe.Add(a, uint32(d))) = R
			bS = *(*int32)(unsafe.Add(a, uint32(aI)))
			S = base.I32_rotl(bS+O+(Q^P^R)+-155497632, as) + R
			*(*int32)(unsafe.Add(a, uint32(e))) = S
			bT = *(*int32)(unsafe.Add(a, uint32(aL)))
			T = base.I32_rotl(bT+P+(R^Q^S)+-1094730640, aV) + S
			*(*int32)(unsafe.Add(a, uint32(f))) = T
			bU = *(*int32)(unsafe.Add(a, uint32(aO)))
			U = base.I32_rotl(bU+Q+(S^R^T)+681279174, aq) + T
			*(*int32)(unsafe.Add(a, uint32(l0))) = U
			bV = *(*int32)(unsafe.Add(a, uint32(b)))
			V = base.I32_rotl(bV+R+(T^S^U)+-358537222, aU) + U
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			bW = *(*int32)(unsafe.Add(a, uint32(aD)))
			W = base.I32_rotl(bW+S+(U^T^V)+-722521979, as) + V
			*(*int32)(unsafe.Add(a, uint32(e))) = W
			bX = *(*int32)(unsafe.Add(a, uint32(aH)))
			X = base.I32_rotl(bX+T+(V^U^W)+76029189, aV) + W
			*(*int32)(unsafe.Add(a, uint32(f))) = X
			bY = *(*int32)(unsafe.Add(a, uint32(aK)))
			Y = base.I32_rotl(bY+U+(W^V^X)+-640364487, aq) + X
			*(*int32)(unsafe.Add(a, uint32(l0))) = Y
			bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
			Z = base.I32_rotl(bZ+V+(X^W^Y)+-421815835, aU) + Y
			*(*int32)(unsafe.Add(a, uint32(d))) = Z
			b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
			aa = base.I32_rotl(b0+W+(Y^X^Z)+530742520, as) + Z
			*(*int32)(unsafe.Add(a, uint32(e))) = aa
			b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
			ab = base.I32_rotl(b1+X+(Z^Y^aa)+-995338651, aV) + aa
			*(*int32)(unsafe.Add(a, uint32(f))) = ab
			b2 = *(*int32)(unsafe.Add(a, uint32(b)))
			aW = 6
			ac = base.I32_rotl(b2+Y+(ab|(Z^c)^aa)+-198630844, aW) + ab
			*(*int32)(unsafe.Add(a, uint32(l0))) = ac
			b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
			aX = 10
			ad = base.I32_rotl(b3+Z+(ac|(aa^c)^ab)+1126891415, aX) + ac
			*(*int32)(unsafe.Add(a, uint32(d))) = ad
			b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
			aY = 15
			ae = base.I32_rotl(b4+aa+(ad|(ab^c)^ac)+-1416354905, aY) + ad
			*(*int32)(unsafe.Add(a, uint32(e))) = ae
			b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
			aZ = 21
			af = base.I32_rotl(b5+ab+(ae|(ac^c)^ad)+-57434055, aZ) + ae
			*(*int32)(unsafe.Add(a, uint32(f))) = af
			b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
			ag = base.I32_rotl(b6+ac+(af|(ad^c)^ae)+1700485571, aW) + af
			*(*int32)(unsafe.Add(a, uint32(l0))) = ag
			b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
			ah = base.I32_rotl(b7+ad+(ag|(ae^c)^af)+-1894986606, aX) + ag
			*(*int32)(unsafe.Add(a, uint32(d))) = ah
			b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
			ai = base.I32_rotl(b8+ae+(ah|(af^c)^ag)+-1051523, aY) + ah
			*(*int32)(unsafe.Add(a, uint32(e))) = ai
			b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
			aj = base.I32_rotl(b9+af+(ai|(ag^c)^ah)+-2054922799, aZ) + ai
			*(*int32)(unsafe.Add(a, uint32(f))) = aj
			ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
			ak = base.I32_rotl(ca+ag+(aj|(ah^c)^ai)+1873313359, aW) + aj
			*(*int32)(unsafe.Add(a, uint32(l0))) = ak
			cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
			al = base.I32_rotl(cb+ah+(ak|(ai^c)^aj)+-30611744, aX) + ak
			*(*int32)(unsafe.Add(a, uint32(d))) = al
			cc = *(*int32)(unsafe.Add(a, uint32(aH)))
			am = base.I32_rotl(cc+ai+(al|(aj^c)^ak)+-1560198380, aY) + al
			*(*int32)(unsafe.Add(a, uint32(e))) = am
			cd = *(*int32)(unsafe.Add(a, uint32(aO)))
			an = base.I32_rotl(cd+aj+(am|(ak^c)^al)+1309151649, aZ) + am
			*(*int32)(unsafe.Add(a, uint32(f))) = an
			ce = *(*int32)(unsafe.Add(a, uint32(aF)))
			ao = base.I32_rotl(ce+ak+(an|(al^c)^am)+-145523070, aW) + an
			*(*int32)(unsafe.Add(a, uint32(l0))) = ao
			cf = *(*int32)(unsafe.Add(a, uint32(aM)))
			ay = base.I32_rotl(cf+al+(ao|(am^c)^an)+-1120210379, aX) + ao
			*(*int32)(unsafe.Add(a, uint32(d))) = ay
			cg = *(*int32)(unsafe.Add(a, uint32(aB)))
			a0 = base.I32_rotl(cg+am+(ay|(an^c)^ao)+718787259, aY) + ay
			*(*int32)(unsafe.Add(a, uint32(e))) = a0
			ch = *(*int32)(unsafe.Add(a, uint32(aK)))
			a7 = ay + ap
			*(*int32)(unsafe.Add(a, uint32(d))) = a7
			a8 = a0 + J
			*(*int32)(unsafe.Add(a, uint32(e))) = a8
			a9 = ao + a1
			*(*int32)(unsafe.Add(a, uint32(l0))) = a9
			ba = a0 + g + base.I32_rotl(ch+an+(a0|(ao^c)^ay)+-343485551, aZ)
			*(*int32)(unsafe.Add(a, uint32(f))) = ba
			bb = a2 + c
			if bb != 0 {
				b = b + 64
				a2 = bb
				ap = a7
				J = a8
				g = ba
				a1 = a9
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, c, U, b, ba, ah, ai, aj, ak, al, X, V, p, J, bb, am int32
	var bc, an, bd, s, be, bf, f, v, bg, i, bh, bi, bj, bk, ao, bl int32
	var bm, bn, bo, bp, bq, Y, K, ap, aq, ar, as, br, at, au, bs, av int32
	var aw, bt, ax, ay, bu, az, O, w, x, bv, y, n, bw, j, bx, by int32
	var bz, bA, aA, bB, bC, aB, bD, aC, bE, bF, bG, bH, aD, bI, bJ, aE int32
	var bK, bL, aF, bM, aG, bN, L, P, Q, bO, bP, aH, Z, bQ, aa, bR int32
	var q, e, h, bS, aI, aJ, W, g, bT, z, bU, k, bV, bW, bX, bY int32
	var aK, bZ, b0, D, b1, b2, b3, b4, ab, N, aL, aM, aN, aO, b5, aP int32
	var aQ, b6, aR, aS, b7, aT, aU, b8, aV, R, A, B, b9, C, o, ca int32
	var l, cb, cc, cd, ce, aW, cf, cg, aX, ac, aY int32
	var aZ, d, ad, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var a0, ae, S, a1, t, F, a2, G, a3, cu, cv, cw, cx, cy, cz, cA int64
	var E, cB, cC, cD, a4, r, cE, cF, cG, a5, af, T, a6, u, H, a7 int64
	var I, a8, ag int64
	_, _, _, _, _, _ = ba, bm, bC, bQ, b0, cg
	a9 = m.G0
	c = a9 - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 14 <= uint32(b) {
		goto M
	}
	if uint32(b) < 4 {
		goto N
	}
	aZ = -1
O:
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ad = base.I64_extend_i32_u(l2)
	if uint64(aZ-d) < uint64(ad) {
		aY = 3
		goto P
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	ci = base.I64_rem_u_s(d, ch)
	ba = base.B2i32(d == 0)
	if d == 0 {
		goto l
	}
	if ci != 0 {
		goto l
	}
	ah = 144
	switch b {
	default:
	case 4, 5:
		goto Q
	case 6:
		p = ah
		J = ah
		goto j
	case 7:
		goto R
	case 8:
		goto S
	case 9:
		goto T
	case 12, 13:
		X = 128
		goto m
	}
	X = 64
m:
	switch b {
	default:
	case 4, 5, 12, 13:
		p = X
		J = 128
		goto j
	case 6:
		goto U
	case 7:
		goto V
	case 8:
		goto W
	case 9:
		goto X
	}
	V = 64
k:
	p = X
	J = V
j:
	if uint32(J-p) < uint32(l2) {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bb
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	cn = base.I64_rem_u_s(d, cm)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto Z
	}
	if cn == 0 {
		goto aa
	}
Z:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	cp = base.I64_rem_u_s(d, co)
	an = base.I32_wrap_i64(cp)
ab:
	if l2 == 0 {
		goto ac
	}
	base.MemoryCopy(m, am+an, l1, l2)
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	ac = am
	ag = d + ad
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	aY = 0
P:
	m.G0 = c + 48
	return aY
e:
	cB = base.I64_rem_u_s(d, E)
	if d == 0 {
		goto ad
	}
	if cB == 0 {
		goto ae
	}
ad:
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	cD = base.I64_rem_u_s(d, cC)
	aI = base.I32_wrap_i64(cD)
af:
	if q == 0 {
		goto ag
	}
	base.MemoryCopy(m, e+aI, l1, q)
ag:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	r = d + base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	cF = base.I64_rem_u_s(r, cE)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto o
	}
	if cF != 0 {
		goto o
	}
	switch b {
	default:
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 9:
		goto am
	case 12, 13:
		af = 128
		goto p
	}
	af = 64
p:
	T = r - af
	switch b {
	default:
	case 4, 5, 12, 13:
		goto an
	case 6:
		g = 144
		u = T
		goto h
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		a6 = T
		goto q
	}
	g = 64
	u = T
h:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	z = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bU = m.G0
	k = bU - 176
	m.G0 = k
	switch bT & 255 {
	case 0:
		goto aq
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
	case 6:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	case 9:
		goto az
	case 10:
		goto aA
	case 11, 13:
		goto a
	case 12:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(k))) = 16938287
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	b0 = Fn9489(m, bZ, 17033876, k)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = aa
	e = bR
	E = 128
	h = l1 + aa
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 175
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938287
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	bP = m.G0
	aH = 16
	Z = bP - aH
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c
	bQ = Fn9572(m, bO, 17033876, c)
	a = m.M
	m.G0 = Z + aH
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aZ = 2305843009213693951
	goto O
l:
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	ck = base.I64_rem_u_s(d, cj)
	X = base.I32_wrap_i64(ck)
	goto m
T:
	al = 72
	p = al
	J = al
	goto j
S:
	ak = 104
	p = ak
	J = ak
	goto j
R:
	aj = 136
	p = aj
	J = aj
	goto j
Q:
	ai = 128
	p = ai
	J = ai
	goto j
X:
	V = 72
	goto k
W:
	V = 104
	goto k
V:
	V = 136
	goto k
U:
	V = 144
	goto k
Y:
	if p != 0 {
		goto aC
	}
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	cs = base.I64_rem_u_s(d, cr)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto s
	}
	if cs != 0 {
		goto s
	}
	switch b {
	default:
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 12, 13:
		ae = 128
		goto t
	}
	ae = 64
t:
	S = d - ae
	switch b {
	default:
	case 4, 5, 12, 13:
		goto aJ
	case 6:
		t = S
		f = 144
		goto i
	case 7:
		goto aK
	case 8:
		goto aL
	case 9:
		a1 = S
		goto u
	}
	t = S
	f = 64
i:
	v = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bg = m.G0
	i = bg - 176
	m.G0 = i
	switch b & 255 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	case 3:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 6:
		goto aS
	case 7:
		goto aT
	case 8:
		goto aU
	case 9:
		goto aV
	case 10:
		goto aW
	case 11, 13:
		goto b
	case 12:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(i))) = 16938287
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	bm = Fn9489(m, bl, 17033876, i)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	an = bc
	goto ab
aC:
	switch b {
	default:
	case 4:
		goto aY
	case 5:
		goto aZ
	case 6:
		goto a0
	case 7:
		goto a1
	case 8:
		goto a2
	case 9:
		goto a3
	case 12, 13:
		aG = 128
		goto a4
	}
	aG = 64
a4:
	cA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cA
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bN
	L = aG - p
	P = l1 + L
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch b {
	default:
	case 4, 5, 12, 13:
		q = L
		e = Q
		E = 128
		h = P
		goto e
	case 6:
		goto a5
	case 7:
		goto a6
	case 8:
		goto a7
	case 9:
		goto a8
	}
	q = L
	e = Q
	E = 64
	h = P
	goto e
v:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	bo = base.I32_rem_u_s(l2, bn)
	if bo != 0 {
		goto a9
	}
	switch b {
	default:
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	case 8:
		goto be
	case 9:
		goto bf
	case 12, 13:
		Y = 128
		goto w
	}
	Y = 64
w:
	K = l2 - Y
	switch b {
	default:
	case 4:
		ap = K
		goto x
	case 5:
		aq = K
		goto y
	case 6:
		ar = K
		goto z
	case 7:
		at = K
		goto A
	case 8:
		av = K
		goto B
	case 9:
		ax = K
		goto C
	case 12, 13:
		az = 7
		goto bg
	}
	az = 6
bg:
	O = int32(uint32(K) >> (uint(az) % 32))
	switch b {
	default:
	case 4, 5, 12, 13:
		w = O
		x = 128
		goto f
	case 6:
		goto bh
	case 7:
		goto bi
	case 8:
		goto bj
	case 9:
		goto bk
	}
	w = O
	x = 64
f:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	y = *(*int32)(unsafe.Add(a, uint32(U+4)))
	n = x * w
	bw = m.G0
	j = bw - 176
	m.G0 = j
	switch bv & 255 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	case 4:
		goto bp
	case 5:
		goto bq
	case 6:
		goto br
	case 7:
		goto bs
	case 8:
		goto bt
	case 9:
		goto bu
	case 10:
		goto bv
	case 11, 13:
		goto c
	case 12:
		goto bw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(j))) = 16938287
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	bC = Fn9489(m, bB, 17033876, j)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = a1
	f = 72
	goto i
aI:
	a1 = d + -72
	goto u
s:
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	a0 = base.I64_rem_u_s(d, ct)
	if a0 == 0 {
		goto v
	}
	ae = a0
	goto t
aH:
	t = d + -104
	f = 104
	goto i
aG:
	t = d + -136
	f = 136
	goto i
aE:
	t = d + -128
	f = 128
	goto i
aD:
	t = d + -128
	f = 128
	goto i
aF:
	t = d + -144
	f = 144
	goto i
aL:
	t = S
	f = 104
	goto i
aK:
	t = S
	f = 136
	goto i
aJ:
	t = S
	f = 128
	goto i
b:
	m.G0 = i + 176
	goto v
aM:
	Fn8741(m, v, s, int32(uint32(f)>>6))
	a = m.M
	goto b
aX:
	ao = i + 48
	base.MemoryFill(m, ao, int32(0), int32(128))
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a2
	Fn8829(m, f&-128, ao, v, i+16, s, int32(uint32(f)>>7))
	a = m.M
	goto b
aW:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = F
	Fn8816(m, f&-64, i+48, v, t, s, int32(uint32(f)>>6))
	a = m.M
	goto b
aV:
	bk = base.I32_div_u_s(f, int32(72))
	Fn8796(m, 11, v, s, bk)
	a = m.M
	goto b
aU:
	bj = base.I32_div_u_s(f, int32(104))
	Fn8796(m, 10, v, s, bj)
	a = m.M
	goto b
aT:
	bi = base.I32_div_u_s(f, int32(136))
	Fn8796(m, 8, v, s, bi)
	a = m.M
	goto b
aS:
	bh = base.I32_div_u_s(f, int32(144))
	Fn8796(m, 9, v, s, bh)
	a = m.M
	goto b
aR:
	Fn8769(m, f&-128, s, v)
	a = m.M
	goto b
aQ:
	Fn8774(m, f&-128, s, v)
	a = m.M
	goto b
aP:
	Fn8760(m, f&-64, s, v)
	a = m.M
	goto b
aO:
	Fn8765(m, f&-64, s, v)
	a = m.M
	goto b
aN:
	Fn8751(m, v, s, int32(uint32(f)>>6))
	a = m.M
	goto b
C:
	ay = 72
	bu = base.I32_div_u_s(ax, ay)
	w = bu
	x = ay
	goto f
bf:
	ax = l2 + -72
	goto C
B:
	aw = 104
	bt = base.I32_div_u_s(av, aw)
	w = bt
	x = aw
	goto f
be:
	av = l2 + -104
	goto B
A:
	au = 136
	bs = base.I32_div_u_s(at, au)
	w = bs
	x = au
	goto f
bd:
	at = l2 + -136
	goto A
z:
	as = 144
	br = base.I32_div_u_s(ar, as)
	w = br
	x = as
	goto f
bc:
	ar = l2 + -144
	goto z
y:
	w = int32(uint32(aq) >> 7)
	x = 128
	goto f
bb:
	aq = l2 + -128
	goto y
x:
	w = int32(uint32(ap) >> 7)
	x = 128
	goto f
ba:
	ap = l2 + -128
	goto x
a9:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	bq = base.I32_rem_u_s(l2, bp)
	Y = bq
	goto w
bk:
	w = O
	x = 72
	goto f
bj:
	w = O
	x = 104
	goto f
bi:
	w = O
	x = 136
	goto f
bh:
	w = O
	x = 144
	goto f
bx:
	aB = l2 - n
	if aB == 0 {
		goto by
	}
	base.MemoryCopy(m, s, l1+n, aB)
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf
	ac = s
	ag = d + ad
	goto n
c:
	m.G0 = j + 176
	goto bx
bl:
	Fn8741(m, y, l1, int32(uint32(n)>>6))
	a = m.M
	goto c
bw:
	aA = j + 48
	base.MemoryFill(m, aA, int32(0), int32(128))
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a3
	Fn8829(m, n&-128, aA, y, j+16, l1, int32(uint32(n)>>7))
	a = m.M
	goto c
bv:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = G
	Fn8816(m, n&-64, j+48, y, d, l1, int32(uint32(n)>>6))
	a = m.M
	goto c
bu:
	bA = base.I32_div_u_s(n, int32(72))
	Fn8796(m, 11, y, l1, bA)
	a = m.M
	goto c
bt:
	bz = base.I32_div_u_s(n, int32(104))
	Fn8796(m, 10, y, l1, bz)
	a = m.M
	goto c
bs:
	by = base.I32_div_u_s(n, int32(136))
	Fn8796(m, 8, y, l1, by)
	a = m.M
	goto c
br:
	bx = base.I32_div_u_s(n, int32(144))
	Fn8796(m, 9, y, l1, bx)
	a = m.M
	goto c
bq:
	Fn8769(m, n&-128, l1, y)
	a = m.M
	goto c
bp:
	Fn8774(m, n&-128, l1, y)
	a = m.M
	goto c
bo:
	Fn8760(m, n&-64, l1, y)
	a = m.M
	goto c
bn:
	Fn8765(m, n&-64, l1, y)
	a = m.M
	goto c
bm:
	Fn8751(m, y, l1, int32(uint32(n)>>6))
	a = m.M
	goto c
a3:
	cz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cz
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bL
	aF = 72 - p
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = aF
	e = bM
	E = 72
	h = l1 + aF
	goto e
a2:
	cy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cy
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ
	aE = 104 - p
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = aE
	e = bK
	E = 104
	h = l1 + aE
	goto e
a1:
	cx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cx
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bH
	aD = 136 - p
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = aD
	e = bI
	E = 136
	h = l1 + aD
	goto e
aZ:
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	aa = 128 - p
	goto r
aY:
	cv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cv
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	aa = 128 - p
	goto r
a0:
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cu
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bD
	aC = 144 - p
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = aC
	e = bE
	E = 144
	h = l1 + aC
	goto e
a8:
	q = L
	e = Q
	E = 72
	h = P
	goto e
a7:
	q = L
	e = Q
	E = 104
	h = P
	goto e
a6:
	q = L
	e = Q
	E = 136
	h = P
	goto e
a5:
	q = L
	e = Q
	E = 144
	h = P
	goto e
ae:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	aI = bS
	goto af
D:
	D = l2 - q
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	b2 = base.I32_rem_u_s(D, b1)
	if b2 != 0 {
		goto E
	}
	if l2 == q {
		goto E
	}
	switch b {
	default:
	case 4:
		goto bz
	case 5:
		goto bA
	case 6:
		goto bB
	case 7:
		goto bC
	case 8:
		goto bD
	case 9:
		goto bE
	case 12, 13:
		ab = 128
		goto F
	}
	ab = 64
F:
	N = D - ab
	switch b {
	default:
	case 4:
		aL = N
		goto G
	case 5:
		aM = N
		goto H
	case 6:
		aN = N
		goto I
	case 7:
		aP = N
		goto J
	case 8:
		aR = N
		goto K
	case 9:
		aT = N
		goto L
	case 12, 13:
		aV = 7
		goto bF
	}
	aV = 6
bF:
	R = int32(uint32(N) >> (uint(aV) % 32))
	switch b {
	default:
	case 4, 5, 12, 13:
		A = 128
		B = R
		goto g
	case 6:
		goto bG
	case 7:
		goto bH
	case 8:
		goto bI
	case 9:
		goto bJ
	}
	A = 64
	B = R
g:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	C = *(*int32)(unsafe.Add(a, uint32(W+4)))
	o = A * B
	ca = m.G0
	l = ca - 176
	m.G0 = l
	switch b9 & 255 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	case 3:
		goto bN
	case 4:
		goto bO
	case 5:
		goto bP
	case 6:
		goto bQ
	case 7:
		goto bR
	case 8:
		goto bS
	case 9:
		goto bT
	case 10:
		goto bU
	case 11, 13:
		goto d
	case 12:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(l))) = 16938287
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	cg = Fn9489(m, cf, 17033876, l)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = 72
	u = a6
	goto h
am:
	a6 = r + -72
	goto q
o:
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	a5 = base.I64_rem_u_s(r, cG)
	if a5 == 0 {
		goto D
	}
	af = a5
	goto p
al:
	g = 104
	u = r + -104
	goto h
ak:
	g = 136
	u = r + -136
	goto h
ai:
	g = 128
	u = r + -128
	goto h
ah:
	g = 128
	u = r + -128
	goto h
aj:
	g = 144
	u = r + -144
	goto h
ap:
	g = 104
	u = T
	goto h
ao:
	g = 136
	u = T
	goto h
an:
	g = 128
	u = T
	goto h
a:
	m.G0 = k + 176
	goto D
aq:
	Fn8741(m, z, e, int32(uint32(g)>>6))
	a = m.M
	goto a
aB:
	aK = k + 48
	base.MemoryFill(m, aK, int32(0), int32(128))
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a7
	Fn8829(m, g&-128, aK, z, k+16, e, int32(uint32(g)>>7))
	a = m.M
	goto a
aA:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(k)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = H
	Fn8816(m, g&-64, k+48, z, u, e, int32(uint32(g)>>6))
	a = m.M
	goto a
az:
	bY = base.I32_div_u_s(g, int32(72))
	Fn8796(m, 11, z, e, bY)
	a = m.M
	goto a
ay:
	bX = base.I32_div_u_s(g, int32(104))
	Fn8796(m, 10, z, e, bX)
	a = m.M
	goto a
ax:
	bW = base.I32_div_u_s(g, int32(136))
	Fn8796(m, 8, z, e, bW)
	a = m.M
	goto a
aw:
	bV = base.I32_div_u_s(g, int32(144))
	Fn8796(m, 9, z, e, bV)
	a = m.M
	goto a
av:
	Fn8769(m, g&-128, e, z)
	a = m.M
	goto a
au:
	Fn8774(m, g&-128, e, z)
	a = m.M
	goto a
at:
	Fn8760(m, g&-64, e, z)
	a = m.M
	goto a
as:
	Fn8765(m, g&-64, e, z)
	a = m.M
	goto a
ar:
	Fn8751(m, z, e, int32(uint32(g)>>6))
	a = m.M
	goto a
L:
	aU = 72
	b8 = base.I32_div_u_s(aT, aU)
	A = aU
	B = b8
	goto g
bE:
	aT = D + -72
	goto L
K:
	aS = 104
	b7 = base.I32_div_u_s(aR, aS)
	A = aS
	B = b7
	goto g
bD:
	aR = D + -104
	goto K
J:
	aQ = 136
	b6 = base.I32_div_u_s(aP, aQ)
	A = aQ
	B = b6
	goto g
bC:
	aP = D + -136
	goto J
I:
	aO = 144
	b5 = base.I32_div_u_s(aN, aO)
	A = aO
	B = b5
	goto g
bB:
	aN = D + -144
	goto I
H:
	A = 128
	B = int32(uint32(aM) >> 7)
	goto g
bA:
	aM = D + -128
	goto H
G:
	A = 128
	B = int32(uint32(aL) >> 7)
	goto g
bz:
	aL = D + -128
	goto G
E:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	b4 = base.I32_rem_u_s(D, b3)
	ab = b4
	goto F
bJ:
	A = 72
	B = R
	goto g
bI:
	A = 104
	B = R
	goto g
bH:
	A = 136
	B = R
	goto g
bG:
	A = 144
	B = R
	goto g
bW:
	aX = D - o
	if aX == 0 {
		goto bX
	}
	base.MemoryCopy(m, e, h+o, aX)
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_wrap_i64(a4)
	ac = e
	ag = r + base.I64_extend_i32_u(D)
	goto n
d:
	m.G0 = l + 176
	goto bW
bK:
	Fn8741(m, C, h, int32(uint32(o)>>6))
	a = m.M
	goto d
bV:
	aW = l + 48
	base.MemoryFill(m, aW, int32(0), int32(128))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a8
	Fn8829(m, o&-128, aW, C, l+16, h, int32(uint32(o)>>7))
	a = m.M
	goto d
bU:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = I
	Fn8816(m, o&-64, l+48, C, r, h, int32(uint32(o)>>6))
	a = m.M
	goto d
bT:
	ce = base.I32_div_u_s(o, int32(72))
	Fn8796(m, 11, C, h, ce)
	a = m.M
	goto d
bS:
	cd = base.I32_div_u_s(o, int32(104))
	Fn8796(m, 10, C, h, cd)
	a = m.M
	goto d
bR:
	cc = base.I32_div_u_s(o, int32(136))
	Fn8796(m, 8, C, h, cc)
	a = m.M
	goto d
bQ:
	cb = base.I32_div_u_s(o, int32(144))
	Fn8796(m, 9, C, h, cb)
	a = m.M
	goto d
bP:
	Fn8769(m, o&-128, h, C)
	a = m.M
	goto d
bO:
	Fn8774(m, o&-128, h, C)
	a = m.M
	goto d
bN:
	Fn8760(m, o&-64, h, C)
	a = m.M
	goto d
bM:
	Fn8765(m, o&-64, h, C)
	a = m.M
	goto d
bL:
	Fn8751(m, C, h, int32(uint32(o)>>6))
	a = m.M
	goto d
}
func Fn8877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, f, aZ, a0, a1, R, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, d, y int32
	var z, bq, br, bs, bt, bu, bv, bw, b, S, c, A, bx, T, B, g int32
	var C, U, n, V, W, X, by, r, bz, Y, bA, bB, Z, aa, bC, ab int32
	var D, bD, ac, ad, E, ae, h, af, i, o, F, ag, bE, bF, bG, G int32
	var bH, ah, bI, s, bJ, ai, bK, bL, aj, ak, t, al, bM, H, am, bN int32
	var bO, bP, an, ao, I, bQ, ap, j, aq, u, k, l, J, ar, bR, v int32
	var bS, as, bT, bU, at, au, e, av, aw, bV, ax, ay, K, az, aA, bW int32
	var bX, L, N, aB, bY, bZ, b0, aC, p, aD, aE, b1, w, b2, aF, aG int32
	var b3, aH, b4, O, aI, b5, aJ, b6, P, b7, x, b8, aK, b9, ca, cb int32
	var aL, aM, cc, Q, aN, cd, ce, aO, cf, cg, aP, ch, aQ, ci, aR, aS int32
	var cj, aT, ck, aU, cl, aV, cm, aW, cn, aX, co, cp, cq, q int32
	var cr, cs, ct, cu, cv int64
	aY = m.G0
	f = aY - 32
	m.G0 = f
	if l0 != 0 {
		goto g
	}
	q = 0
b:
	m.G0 = f + 32
	return q
g:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+253))))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+532)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+336))))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+372)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int64)(unsafe.Add(a, uint32(l0+544)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l0+536)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cs
	if l1 != 0 {
		goto h
	}
	z = d
i:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+552))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if bs == 0 {
		goto j
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bu)
	bv = Fn8867(m, l2, l0+12, f+14, z, l0)
	a = m.M
	b = bv
k:
	if b != 0 {
		goto l
	}
	q = 0
	goto b
h:
	z = 0
	goto i
j:
	bw = Fn8867(m, l2, l0+12, 0, z, l0)
	a = m.M
	b = bw
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b+264))) = a9
	*(*int32)(unsafe.Add(a, uint32(b+144))) = ba
	*(*int32)(unsafe.Add(a, uint32(b+140))) = bb
	*(*int32)(unsafe.Add(a, uint32(b+132))) = bc
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bd
	*(*int32)(unsafe.Add(a, uint32(b+124))) = be
	*(*int32)(unsafe.Add(a, uint32(b+120))) = bf
	*(*int32)(unsafe.Add(a, uint32(b+116))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+100))) = bi
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bj
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bk
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bl
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bm
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bn
	*(*int32)(unsafe.Add(a, uint32(b+76))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bp
	*(*int32)(unsafe.Add(a, uint32(b+372))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+160))) = a5
	*(*int32)(unsafe.Add(a, uint32(b+156))) = a6
	*(*int32)(unsafe.Add(a, uint32(b+152))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+148))) = a8
	if y == a3 {
		goto m
	}
	S = b
n:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if R == l0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+136))) = R
o:
	*(*uint8)(unsafe.Add(a, uint32(b+253))) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b+336))) = uint8(a2)
	ct = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b+536))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b+544))) = cu
	*(*uint8)(unsafe.Add(a, uint32(b+552))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b+532))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+516))) = l0
	*(*uint8)(unsafe.Add(a, uint32(b+56))) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(b+296))) = a0
	if l1 == 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+384)))
	A = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if A != 0 {
		goto q
	}
	T = 0
r:
	B = c + 60
	g = c + 80
	C = c + 92
	U = c + 96
	n = A
e:
	if n == T {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = n + 4
	if V == 0 {
		n = W
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	by = Fn9540(m, X)
	a = m.M
	r = by + 1
t:
	bz = *(*int32)(unsafe.Add(a, uint32(c+88)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(r) <= uint32(bz-Y) {
		goto u
	}
	bA = Fn8878(m, g)
	a = m.M
	if bA != 0 {
		goto t
	}
a:
	Fn8872(m, b)
	a = m.M
	q = 0
	goto b
m:
	S = y
	goto n
p:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(b+528))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(b+276))) = 4483
	*(*int64)(unsafe.Add(a, uint32(b+288))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+300))) = 4460
	q = b
	goto b
q:
	bx = *(*int32)(unsafe.Add(a, uint32(d+68)))
	T = A + bx<<2
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = 4459
	q = b
	goto b
s:
	ab = 0
	D = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if D == ab {
		ac = ab
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ac = D + bD<<2
w:
	ad = 152
	E = c + 40
	ae = c + 88
	h = c + 92
	af = c + 96
	i = D
c:
	if i == ac {
		goto x
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	F = i + 4
	if o == 0 {
		i = F
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ag != bE {
		G = ag
		goto y
	}
	bF = Fn8878(m, g)
	a = m.M
	if bF == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	G = bG
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bH)
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = Fn9540(m, ah)
	a = m.M
	s = bI + 1
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(s) <= uint32(bJ-ai) {
		goto A
	}
	bK = Fn8878(m, g)
	a = m.M
	if bK != 0 {
		goto z
	}
	goto a
u:
	if r == 0 {
		goto B
	}
	base.MemoryCopy(m, Y, X, r)
B:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = bB + r
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	if aa == 0 {
		goto a
	}
	bC = Fn8879(m, l0, B, aa, 8)
	a = m.M
	if bC != 0 {
		n = W
		goto e
	}
	goto a
x:
	ao = 0
	I = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if I == ao {
		ap = ao
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = I + bQ<<2
C:
	j = c + 92
	aq = c + 88
	u = c + 96
	k = I
d:
	if k == ap {
		goto D
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = k + 4
	if l == 0 {
		k = J
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = Fn9540(m, ar)
	a = m.M
	v = bR + 1
E:
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) <= uint32(bS-as) {
		goto F
	}
	bT = Fn8878(m, g)
	a = m.M
	if bT != 0 {
		goto E
	}
	goto a
A:
	if s == 0 {
		goto G
	}
	base.MemoryCopy(m, ai, ah, s)
G:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = bL + s
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aj
	if ak == 0 {
		goto a
	}
	t = Fn8879(m, l0, E, ak+1, 12)
	a = m.M
	if t == 0 {
		goto a
	}
	al = 8
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o+al))))
	*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(bM)
	H = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if H == 0 {
		i = F
		goto c
	}
	am = 9
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	*(*uint8)(unsafe.Add(a, uint32(t+am))) = uint8(bN)
	if H == d+ad {
		an = c + ad
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	bP = Fn8879(m, l0, B, bO, 0)
	a = m.M
	an = bP
H:
	*(*int32)(unsafe.Add(a, uint32(t+4))) = an
	i = F
	goto c
D:
	cg = Fn8880(m, l0, c, g, d)
	a = m.M
	if cg == 0 {
		goto a
	}
	aP = 132
	ch = Fn8880(m, l0, c+aP, g, d+aP)
	a = m.M
	if ch == 0 {
		goto a
	}
	aQ = 130
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d+aQ))))
	*(*uint16)(unsafe.Add(a, uint32(c+aQ))) = uint16(ci)
	aR = 168
	cv = *(*int64)(unsafe.Add(a, uint32(d+aR)))
	*(*int64)(unsafe.Add(a, uint32(c+aR))) = cv
	aS = 160
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d+aS))))
	*(*uint8)(unsafe.Add(a, uint32(c+aS))) = uint8(cj)
	aT = 164
	ck = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	*(*int32)(unsafe.Add(a, uint32(c+aT))) = ck
	aU = 180
	cl = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = cl
	aV = 184
	cm = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = cm
	aW = 128
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d+aW))))
	*(*uint16)(unsafe.Add(a, uint32(c+aW))) = uint16(cn)
	aX = 188
	co = *(*int32)(unsafe.Add(a, uint32(d+aX)))
	*(*int32)(unsafe.Add(a, uint32(c+aX))) = co
	cp = Fn8881(m, b, l1)
	a = m.M
	if cp != 0 {
		goto v
	}
	goto a
F:
	if v == 0 {
		goto I
	}
	base.MemoryCopy(m, as, ar, v)
I:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	at = bU + v
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if au == 0 {
		goto a
	}
	e = Fn8879(m, l0, c+20, au, 44)
	a = m.M
	if e == 0 {
		goto a
	}
	av = e + 24
	aw = e + 40
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bV != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(e+28))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(aw))) = b
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
J:
	ay = l + 12
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	if K == 0 {
		goto K
	}
	if 357913941 < uint32(K) {
		goto a
	}
	az = Fn8870(m, b, K*12, 8048)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+20))) = az
	if az == 0 {
		goto a
	}
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aA == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	bX = Fn8879(m, l0, E, bW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bX
L:
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = L
	N = e + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	aB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aB == 0 {
		aC = L
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	bZ = Fn8879(m, l0, B, bY, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = b0
M:
	if aC == 0 {
		k = J
		goto d
	}
	p = 0
N:
	aD = 20
	aE = l + aD
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	w = p * 12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+w)))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)))
	aG = 0
	b3 = Fn8879(m, l0, E, aF, aG)
	a = m.M
	aH = e + aD
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = b4 + w
	*(*int32)(unsafe.Add(a, uint32(O))) = b3
	aI = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aJ = b5 + w
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+aI))))
	*(*uint8)(unsafe.Add(a, uint32(O+aI))) = uint8(b6)
	P = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if P == aG {
		goto O
	}
	b7 = Fn9540(m, P)
	a = m.M
	x = b7 + 1
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(x) <= uint32(b8-aK) {
		goto Q
	}
	b9 = Fn8878(m, g)
	a = m.M
	if b9 != 0 {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(ca+p*12+8))) = 0
	goto a
R:
	k = J
	goto d
f:
	Q = Fn8879(m, b, av, aF, 12)
	a = m.M
	if Q == 0 {
		goto a
	}
	aN = Q + 8
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cd != 0 {
		goto S
	}
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = p
S:
	aO = p + 1
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aO) < uint32(cf) {
		p = aO
		goto N
	}
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 0
	goto f
Q:
	if x == 0 {
		goto T
	}
	base.MemoryCopy(m, aK, P, x)
T:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = cb + x
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(cc+w+8))) = aM
	if aM != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn9577(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn9578(m, l0)
	return a
}
