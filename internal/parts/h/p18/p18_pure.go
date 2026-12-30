//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p17"
	"math"
	"unsafe"
)

func Fn296(m *base.Module, l0 int32) int32 {
	a := m.M
	var g3, j, bu, bv, u, K, bw, bx, g4, by, bz, bA, bB, g5, v, g6 int32
	var L, g7, g8, g9, ha, bC, ah, bD, ai, bE, hb, hc, hd, aj, he, bF int32
	var hf, bG, bH, bI, bJ, hg, hh, hi, bK, bL, bM, hj, bN, N, bO, hk int32
	var bP, hl, hm, hn, ak, ho, bQ, hp, bR, al, bS, hq, bT, bU, hr, hs int32
	var ht, bV, hu, bW, bX, am, hv, hw, f, bY, hx, hy, bZ, b0, hz, hA int32
	var an, hB, ao, hC, hD, hE, hF, b1, hG, hH, b2, b3, ap, b4, hI, hJ int32
	var hK, aq, hL, hM, c, b5, hN, hO, b6, hP, hQ, hR, ar, hS, b7, hT int32
	var b8, as, b9, at, hU, au, ca, av, cb, cc, w, cd, ce, cf, cg, hV int32
	var h, x, aw, ch, hW, hX, hY, ci, hZ, h0, h1, cj, h2, h3, h4, ck int32
	var cl, i, h5, cm, O, cn, h6, h7, co, h8, h9, ax, P, Q, R, ia int32
	var ib, cp, S, ic, id, ay, y, ie, cq, ig, cr, ih, cs, ii, ij, ct int32
	var cu, z, T, cv, cw, ik, cx, cy, cz, cA, il, im, cB, b, in, io int32
	var ip, az, iq, cC, ir, cD, cE, cF, is, it, iu, aA, iv, cG, iw, cH int32
	var k, cI, ix, iy, cJ, cK, iz, cL, iA, aB, cM, cN, cO, cP, iB, cQ int32
	var iC, cR, iD, cS, iE, cT, iF, iG, iH, aC, iI, cU, iJ, cV, cW, cX int32
	var iK, iL, iM, aD, iN, cY, iO, cZ, l, c0, iP, iQ, c1, c2, iR, c3 int32
	var iS, aE, c4, c5, c6, c7, iT, c8, iU, c9, iV, da, iW, db, iX, iY int32
	var iZ, aF, i0, dc, i1, dd, de, df, i2, i3, i4, aG, i5, dg, i6, dh int32
	var n, di, i7, i8, dj, dk, i9, dl, ja, aH, dm, dn, do, dp, jb, dq int32
	var jc, dr, jd, ds, je, dt, jf, jg, jh, aI, ji, du, jj, dv, dw, dx int32
	var jk, jl, jm, aJ, jn, dy, jo, dz, o, dA, jp, jq, dB, dC, jr, dD int32
	var js, aK, dE, dF, dG, dH, jt, dI, ju, dJ, jv, dK, jw, dL, jx, jy int32
	var jz, aL, jA, dM, jB, dN, dO, dP, jC, A, dQ, dR, jD, U, jE, jF int32
	var dS, aM, jG, jH, jI, dT, jJ, jK, jL, B, dU, aN, aO, dV, jM, V int32
	var jN, jO, jP, dW, dX, jQ, dY, jR, dZ, jS, d0, jT, d1, jU, jV, jW int32
	var aP, jX, d2, jY, d3, d4, d5, d6, jZ, j0, j1, d7, d8, d9, j2, ea int32
	var aQ, eb, j3, aR, j4, ec, j5, ed, j6, ee, p, ef, eg, j7, W, j8 int32
	var j9, eh, aS, ka, kb, kc, ei, kd, ke, kf, C, ej, aT, aU, ek, kg int32
	var X, kh, ki, kj, el, em, kk, en, eo, kl, ep, km, eq, kn, er, ko int32
	var kp, kq, aV, kr, es, ks, et, eu, ev, ew, kt, ku, kv, ex, ey, ez int32
	var kw, eA, aW, eB, kx, eC, ky, kz, kA, aX, kB, eD, kC, eE, eF, aY int32
	var kD, eG, kE, eH, kF, eI, q, eJ, eK, kG, Y, kH, kI, eL, aZ, kJ int32
	var kK, kL, eM, kM, kN, kO, D, eN, a0, a1, eO, kP, Z, kQ, kR, kS int32
	var eP, eQ, kT, eR, eS, kU, eT, kV, eU, kW, eV, kX, kY, kZ, a2, k0 int32
	var eW, k1, eX, a3, eY, eZ, k2, k3, k4, e0, e1, e2, k5, e3, aa, e4 int32
	var k6, e5, k7, k8, k9, a4, la, e6, lb, e7, e8, lc, e9, fa, ld, le int32
	var a5, lf, fb, fc, lg, lh, fd, li, a6, lj, lk, ll, lm, fe, ln, ff int32
	var lo, a7, lp, lq, e, fg, lr, ls, fh, lt, lu, lv, a8, lw, fi, lx int32
	var fj, fk, fl, fm, ly, lz, lA, fn, fo, fp, lB, fq, a9, fr, lC, fs int32
	var lD, lE, lF, ba, lG, lH, lI, ft, lJ, lK, E, fu, fv, lL, lM, lN int32
	var fw, lO, fx, fy, lP, fz, lQ, lR, bb, lS, fA, lT, fB, lU, fC, r int32
	var fD, fE, lV, ab, lW, lX, fF, bc, lY, lZ, l1, fG, l2, l3, l4, F int32
	var fH, bd, be, fI, l5, ac, l6, l7, l8, fJ, fK, l9, fL, fM, ma, fN int32
	var mb, fO, mc, fP, md, me, mf, bf, mg, fQ, mh, fR, fS, fT, fU, mi int32
	var mj, mk, fV, fW, fX, ml, fY, bg, fZ, mm, f0, mn, mo, mp, bh, mq int32
	var mr, ms, f1, mt, mu, G, f2, f3, mv, mw, mx, f4, my, f5, f6, mz int32
	var f7, mA, mB, f8, mC, mD, mE, bi, mF, f9, mG, ga, gb, mH, bj, mI int32
	var gc, mJ, gd, mK, ge, s, gf, gg, mL, ad, mM, mN, gh, bk, mO, mP int32
	var mQ, gi, mR, mS, mT, H, gj, bl, bm, gk, mU, ae, mV, mW, mX, gl int32
	var gm, mY, gn, gp, mZ, gq, m0, gr, m1, gs, m2, m3, m4, bn, m5, gt int32
	var m6, gu, gv, gw, gx, m7, m8, m9, gy, gz, gA, na, gB, bo, gC, nb int32
	var gD, nc, nd, ne, bp, nf, ng, nh, gE, ni, nj, I, gF, gG, nk, nl int32
	var nm, gH, nn, gI, gJ, no, gK, np, nq, bq, nr, gL, ns, gM, nt, gN int32
	var t, gO, gP, nu, af, nv, nw, gQ, br, nx, ny, nz, gR, nA, nB, nC int32
	var J, gS, bs, bt, gT, nD, ag, nE, nF, nG, gU, gV, nH, gW, gX, nI int32
	var gY, nJ, gZ, g0, nK, g, g1, nL, d, g2, nM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iB, iT, jb, jt, jG, jQ, ka, kk, kJ, kT, lP, lY, l9, mz, mO, mY
	_, _, _ = no, nx, nH
	g3 = m.G0
	j = g3 - 16
	m.G0 = j
	bu = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv + 1
	if bv == 4000 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto aF
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	v = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g6 != 0 {
		d = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != g7 {
		goto C
	}
	g8 = Fn64(m, l0)
	a = m.M
	if -1 < g8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	g2 = l0 + 88
	nM = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = nM + -1
	m.G0 = j + 16
	return d
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g5, 16891482)
	a = m.M
	goto B
aF:
	K = m.G0
	bw = *(*int32)(unsafe.Add(a, uint32(u+788)))
	bx = 8192
	if uint32(bw+bx) < uint32(K) {
		bB = 0
		goto aH
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if g4 != 0 {
		bz = 1
		bA = bw
		goto aI
	}
	Fn4007(m, u)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(u+788)))
	bz = base.B2i32(uint32(K) <= uint32(by+bx))
	bA = by
aI:
	bB = bz & base.B2i32(uint32(bA+-16384) <= uint32(K))
aH:
	m.G0 = K
	if bB == 0 {
		goto B
	}
	goto A
C:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(ha+L<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	bD = 12
	ai = *(*int32)(unsafe.Add(a, uint32(bC+bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(l0+bD)))
	if bE != hb {
		aj = bE
		goto aJ
	}
	hc = Fn64(m, l0)
	a = m.M
	if hc < 0 {
		goto aK
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = hd
aJ:
	he = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(he+aj<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hf != 25 {
		bG = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	bG = bF
aL:
	bH = bG
aM:
	if bH == 0 {
		goto e
	}
	bI = l0 + 88
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ + 1
	if bJ == 4000 {
		goto aN
	}
	hg = Fn5331(m)
	a = m.M
	hh = Fn4006(m, hg, 1)
	a = m.M
	if hh == 0 {
		goto aO
	}
aN:
	Fn95(m, l0)
	a = m.M
aO:
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi != 0 {
		goto D
	}
	bK = l0 + 8
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn297(m, l0)
	a = m.M
	if bM != 0 {
		N = bM
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	hj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hj != 0 {
		goto D
	}
	bN = Fn192(m, l0)
	a = m.M
	if bN != 0 {
		N = bN
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bL
D:
	N = 0
E:
	bO = l0 + 88
	hk = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = hk + -1
	if N == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hl = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bP != hl {
		ak = bP
		goto aP
	}
	hm = Fn64(m, l0)
	a = m.M
	if hm < 0 {
		goto aQ
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = hn
aP:
	ho = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ho+ak<<2)))
	hp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hp != 22 {
		bR = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bR = bQ
aR:
	al = bR
aS:
	bS = l0 + 60
	hq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hq != 0 {
		goto e
	}
	bT = l0 + 88
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU + 1
	if bU == 4000 {
		goto aT
	}
	hr = Fn5331(m)
	a = m.M
	hs = Fn4006(m, hr, 1)
	a = m.M
	if hs == 0 {
		goto aU
	}
aT:
	Fn95(m, l0)
	a = m.M
aU:
	ht = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ht != 0 {
		f = 0
		goto k
	}
	bV = l0 + 8
	hu = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = Fn70(m, l0, 54)
	a = m.M
	if bW == 0 {
		goto F
	}
	bX = Fn74(m, l0)
	a = m.M
	if bX == 0 {
		goto F
	}
	am = Fn138(m, l0, bW, bX)
	a = m.M
	if am == 0 {
		goto aV
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hv == 0 {
		f = am
		goto k
	}
aV:
	hw = Fn4469(m)
	a = m.M
	if hw == 0 {
		f = am
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aW:
	f = 0
k:
	bY = l0 + 88
	hx = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = hx + -1
	hy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hy != 0 {
		goto e
	}
	bZ = l0 + 88
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 + 1
	if b0 == 4000 {
		goto aX
	}
	hz = Fn5331(m)
	a = m.M
	hA = Fn4006(m, hz, 1)
	a = m.M
	if hA == 0 {
		goto aY
	}
aX:
	Fn95(m, l0)
	a = m.M
aY:
	an = 0
	hB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hB != 0 {
		c = an
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != hC {
		goto G
	}
	hD = Fn64(m, l0)
	a = m.M
	if -1 < hD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
H:
	c = 0
g:
	b5 = l0 + 88
	hN = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = hN + -1
	hO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hO != 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b6 != hP {
		ar = b6
		goto a0
	}
	hQ = Fn64(m, l0)
	a = m.M
	if hQ < 0 {
		goto a1
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = hR
a0:
	hS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(hS+ar<<2)))
	hT = *(*int32)(unsafe.Add(a, uint32(b7)))
	if hT != 26 {
		b8 = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	b8 = b7
a2:
	as = b8
a3:
	if as == 0 {
		goto e
	}
	b9 = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if at+-1 < b9 {
		w = b9
		goto I
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = at<<2 + hU + -4
	ca = at
a4:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(cb+-4) < 3 {
		goto a5
	}
	if cb != 0 {
		w = av
		goto I
	}
a5:
	cc = ca + -1
	if 0 < cc {
		au = au + -4
		ca = cc
		goto a4
	}
	w = av
I:
	if w == 0 {
		d = v
		goto b
	}
	cd = 20
	ce = *(*int32)(unsafe.Add(a, uint32(w+cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(w+24)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+cd)))
	if f == 0 {
		goto a6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(hV+4)))
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aw = x & 32
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	if aw == 0 {
		goto a9
	}
	if x&64 != 0 {
		goto ba
	}
	cj = 28
bb:
	h2 = *(*int32)(unsafe.Add(a, uint32(h+cj)))
	i = h2
f:
	if c != 0 {
		goto bc
	}
	cm = 0
bd:
	O = Fn3787(m, N, i, cm, ai, ah, ce, cf, cg)
	a = m.M
	if al != 0 {
		goto be
	}
	y = O
J:
	if y == 0 {
		goto bf
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ie == 0 {
		d = y
		goto b
	}
bf:
	cq = 0
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(ig+88)))
	if cr == cq {
		cs = cq
		goto bg
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = ih
bg:
	if cs == 0 {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
aG:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g9 != 0 {
		d = v
		goto b
	}
	goto C
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	ii = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ii == 0 {
		d = v
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ij != 0 {
		d = v
		goto b
	}
	ct = l0 + 88
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu + 1
	if cu == 4000 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto bh
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = 0
	goto aM
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	goto aS
F:
	*(*int32)(unsafe.Add(a, uint32(bV))) = hu
	goto aW
G:
	hF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(hF+ao<<2)))
	hG = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	hH = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	b2 = Fn70(m, l0, 11)
	a = m.M
	if b2 == 0 {
		goto L
	}
	b3 = Fn303(m, l0)
	a = m.M
	if b3 == 0 {
		goto L
	}
	ap = Fn76(m, l0)
	a = m.M
	if ap == 0 {
		c = an
		goto g
	}
	b4 = 20
	hI = *(*int32)(unsafe.Add(a, uint32(ap+b4)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ap+24)))
	hK = *(*int32)(unsafe.Add(a, uint32(l0+b4)))
	aq = Fn139(m, l0, b2, b3, hH, hG, hI, hJ, hK)
	a = m.M
	if aq == 0 {
		goto bi
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hL == 0 {
		c = aq
		goto g
	}
bi:
	hM = Fn4469(m)
	a = m.M
	if hM == 0 {
		c = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto H
aZ:
	hE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hE != 0 {
		c = an
		goto g
	}
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao
	goto H
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = 0
	goto a3
a6:
	if c != 0 {
		goto bj
	}
	ck = 114
bk:
	if al != 0 {
		goto bl
	}
	cl = -1
bm:
	i = cl
	goto f
a8:
	if aw == 0 {
		goto bn
	}
	if x&64 != 0 {
		goto bo
	}
	ci = 28
bp:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(h+ci))))
	i = hZ
	goto f
a7:
	if aw == 0 {
		goto bq
	}
	if x&64 != 0 {
		goto br
	}
	ch = 28
bs:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h+ch))))
	i = hW
	goto f
bq:
	hX = *(*int32)(unsafe.Add(a, uint32(h+28)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	i = hY
	goto f
br:
	ch = 20
	goto bs
bn:
	h0 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	i = h1
	goto f
bo:
	ci = 20
	goto bp
a9:
	h3 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	i = h4
	goto f
ba:
	cj = 20
	goto bb
bj:
	ck = -1
	goto bk
bl:
	cl = ck
	goto bm
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = h5
	goto bd
be:
	if O == 0 {
		y = O
		goto J
	}
	if f == 0 {
		goto bt
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cn+24)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	ax = f + 4
	P = h7
	Q = h6
M:
	R = 0
	ia = *(*int32)(unsafe.Add(a, uint32(ax)))
	ib = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cp = Fn3791(m, ia, R, ai, ah+1, P, Q+-1, ib)
	a = m.M
	if cp == R {
		ay = R
		goto N
	}
	S = Fn3727(m, 2, cg)
	a = m.M
	if S == 0 {
		ay = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S+12))) = O
	*(*int32)(unsafe.Add(a, uint32(S+8))) = cp
	ic = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	id = Fn3789(m, S, ai, ah, P, Q, ic)
	a = m.M
	ay = id
N:
	y = ay
	goto J
bt:
	if c != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(c)))
		h8 = *(*int32)(unsafe.Add(a, uint32(co+24)))
		h9 = *(*int32)(unsafe.Add(a, uint32(co+20)))
		ax = c + 4
		P = h9
		Q = h8 + 1
		goto M
	}
	ax = as + 32
	P = ce
	Q = cf
	goto M
O:
	im = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if im != 0 {
		goto a
	}
	cB = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(cB)))
	in = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != in {
		az = b
		goto bu
	}
	io = Fn64(m, l0)
	a = m.M
	if io < 0 {
		goto bv
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = ip
bu:
	iq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(iq+az<<2)))
	ir = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ir != 25 {
		cD = 0
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az + 1
	cD = cC
bw:
	cE = cD
bx:
	if cE == 0 {
		goto P
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	is = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cF != is {
		aA = cF
		goto by
	}
	it = Fn64(m, l0)
	a = m.M
	if it < 0 {
		goto bz
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = iu
by:
	iv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(iv+aA<<2)))
	iw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if iw != 22 {
		cH = 0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aA + 1
	cH = cG
bA:
	k = cH
bB:
	if k == 0 {
		goto P
	}
	cI = 0
	ix = *(*int32)(unsafe.Add(a, _consts[2]))
	iy = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cJ = 16
	cK = *(*int32)(unsafe.Add(a, uint32(k+cJ)))
	iz = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cL = *(*int32)(unsafe.Add(a, uint32(k+24)))
	iA = m.G0
	aB = iA - cJ
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cI
	cM = -5
	if cK == cM {
		goto bC
	}
	cN = cK + 1
bD:
	cO = -5
	if cL == cO {
		goto bE
	}
	cP = cL + 1
bF:
	iB = Fn89(m, l0, ix, iy, cN, iz, cP, 17030632, cI)
	a = m.M
	m.G0 = aB + 16
	cQ = 0
	iC = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*int32)(unsafe.Add(a, uint32(iC+88)))
	if cR == cQ {
		cS = cQ
		goto bG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	cS = iD
bG:
	if cS == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	g0 = l0 + 88
	nK = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = nK + -1
bH:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	d = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	il = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, il, 16891482)
	a = m.M
	goto O
bh:
	T = m.G0
	cv = *(*int32)(unsafe.Add(a, uint32(z+788)))
	cw = 8192
	if uint32(cv+cw) < uint32(T) {
		cA = 0
		goto bI
	}
	ik = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if ik != 0 {
		cy = 1
		cz = cv
		goto bJ
	}
	Fn4007(m, z)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(z+788)))
	cy = base.B2i32(uint32(T) <= uint32(cx+cw))
	cz = cx
bJ:
	cA = cy & base.B2i32(uint32(cz+-16384) <= uint32(T))
bI:
	m.G0 = T
	if cA == 0 {
		goto O
	}
	goto K
d:
	g1 = l0 + 88
	nL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = nL + -1
	if g != 0 {
		d = g
		goto b
	}
	goto bH
P:
	*(*int32)(unsafe.Add(a, uint32(cB))) = b
	iE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iE != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cT != iF {
		aC = cT
		goto bK
	}
	iG = Fn64(m, l0)
	a = m.M
	if iG < 0 {
		goto bL
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = iH
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(iI+aC<<2)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if iJ != 25 {
		cV = 0
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC + 1
	cV = cU
bM:
	cW = cV
bN:
	if cW == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cX != iK {
		aD = cX
		goto bO
	}
	iL = Fn64(m, l0)
	a = m.M
	if iL < 0 {
		goto bP
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = iM
bO:
	iN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(iN+aD<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(cY)))
	if iO != 54 {
		cZ = 0
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD + 1
	cZ = cY
bQ:
	l = cZ
bR:
	if l == 0 {
		goto Q
	}
	c0 = 0
	iP = *(*int32)(unsafe.Add(a, _consts[2]))
	iQ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	c1 = 16
	c2 = *(*int32)(unsafe.Add(a, uint32(l+c1)))
	iR = *(*int32)(unsafe.Add(a, uint32(l+20)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	iS = m.G0
	aE = iS - c1
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c0
	c4 = -5
	if c2 == c4 {
		goto bS
	}
	c5 = c2 + 1
bT:
	c6 = -5
	if c3 == c6 {
		goto bU
	}
	c7 = c3 + 1
bV:
	iT = Fn89(m, l0, iP, iQ, c5, iR, c7, 17030961, c0)
	a = m.M
	m.G0 = aE + 16
	c8 = 0
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = *(*int32)(unsafe.Add(a, uint32(iU+88)))
	if c9 == c8 {
		da = c8
		goto bW
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = iV
bW:
	if da == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cE = 0
	goto bx
bz:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto bB
bC:
	cN = cM
	goto bD
bE:
	cP = cO
	goto bF
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	iW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iW != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if db != iX {
		aF = db
		goto bX
	}
	iY = Fn64(m, l0)
	a = m.M
	if iY < 0 {
		goto bY
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = iZ
bX:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(i0+aF<<2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if i1 != 25 {
		dd = 0
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aF + 1
	dd = dc
bZ:
	de = dd
b0:
	if de == 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if df != i2 {
		aG = df
		goto b1
	}
	i3 = Fn64(m, l0)
	a = m.M
	if i3 < 0 {
		goto b2
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aG = i4
b1:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(i5+aG<<2)))
	i6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if i6 != 11 {
		dh = 0
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aG + 1
	dh = dg
b3:
	n = dh
b4:
	if n == 0 {
		goto R
	}
	di = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[2]))
	i8 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dj = 16
	dk = *(*int32)(unsafe.Add(a, uint32(n+dj)))
	i9 = *(*int32)(unsafe.Add(a, uint32(n+20)))
	dl = *(*int32)(unsafe.Add(a, uint32(n+24)))
	ja = m.G0
	aH = ja - dj
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = di
	dm = -5
	if dk == dm {
		goto b5
	}
	dn = dk + 1
b6:
	do = -5
	if dl == do {
		goto b7
	}
	dp = dl + 1
b8:
	jb = Fn89(m, l0, i7, i8, dn, i9, dp, 17030771, di)
	a = m.M
	m.G0 = aH + 16
	dq = 0
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*int32)(unsafe.Add(a, uint32(jc+88)))
	if dr == dq {
		ds = dq
		goto b9
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	ds = jd
b9:
	if ds == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cW = 0
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto bR
bS:
	c5 = c4
	goto bT
bU:
	c7 = c6
	goto bV
R:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	je = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if je != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dt != jf {
		aI = dt
		goto ca
	}
	jg = Fn64(m, l0)
	a = m.M
	if jg < 0 {
		goto cb
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = jh
ca:
	ji = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	du = *(*int32)(unsafe.Add(a, uint32(ji+aI<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(du)))
	if jj != 25 {
		dv = 0
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI + 1
	dv = du
cc:
	dw = dv
cd:
	if dw == 0 {
		goto S
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dx != jk {
		aJ = dx
		goto ce
	}
	jl = Fn64(m, l0)
	a = m.M
	if jl < 0 {
		goto cf
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = jm
ce:
	jn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(jn+aJ<<2)))
	jo = *(*int32)(unsafe.Add(a, uint32(dy)))
	if jo != 26 {
		dz = 0
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ + 1
	dz = dy
cg:
	o = dz
ch:
	if o == 0 {
		goto S
	}
	dA = 0
	jp = *(*int32)(unsafe.Add(a, _consts[2]))
	jq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dB = 16
	dC = *(*int32)(unsafe.Add(a, uint32(o+dB)))
	jr = *(*int32)(unsafe.Add(a, uint32(o+20)))
	dD = *(*int32)(unsafe.Add(a, uint32(o+24)))
	js = m.G0
	aK = js - dB
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dA
	dE = -5
	if dC == dE {
		goto ci
	}
	dF = dC + 1
cj:
	dG = -5
	if dD == dG {
		goto ck
	}
	dH = dD + 1
cl:
	jt = Fn89(m, l0, jp, jq, dF, jr, dH, 17022246, dA)
	a = m.M
	m.G0 = aK + 16
	dI = 0
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, uint32(ju+88)))
	if dJ == dI {
		dK = dI
		goto cm
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	dK = jv
cm:
	if dK == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	de = 0
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	n = 0
	goto b4
b5:
	dn = dm
	goto b6
b7:
	dp = do
	goto b8
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	jw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jw != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dL != jx {
		aL = dL
		goto cn
	}
	jy = Fn64(m, l0)
	a = m.M
	if jy < 0 {
		goto co
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = jz
cn:
	jA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(jA+aL<<2)))
	jB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if jB != 25 {
		dN = 0
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL + 1
	dN = dM
cp:
	dO = dN
cq:
	if dO == 0 {
		goto T
	}
	dP = 0
	jC = Fn67(m, dP, 24, l0)
	a = m.M
	if jC == dP {
		goto T
	}
	A = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = 17022342
	jD = m.G0
	U = jD - 16
	m.G0 = U
	jE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jE == A {
		goto cr
	}
	jF = Fn4469(m)
	a = m.M
	if jF != 0 {
		goto l
	}
cr:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dS != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = A
	aM = 0
	jG = Fn89(m, l0, dQ, aM, aM, aM, -1, dR, A)
	a = m.M
l:
	m.G0 = U + 16
	dY = 0
	jR = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*int32)(unsafe.Add(a, uint32(jR+88)))
	if dZ == dY {
		d0 = dY
		goto ct
	}
	jS = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	d0 = jS
ct:
	if d0 == 0 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dw = 0
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto ch
ci:
	dF = dE
	goto cj
ck:
	dH = dG
	goto cl
T:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	jT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jT != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d1 != jU {
		aP = d1
		goto cu
	}
	jV = Fn64(m, l0)
	a = m.M
	if jV < 0 {
		goto cv
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = jW
cu:
	jX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(jX+aP<<2)))
	jY = *(*int32)(unsafe.Add(a, uint32(d2)))
	if jY != 25 {
		d3 = 0
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aP + 1
	d3 = d2
cw:
	d4 = d3
cx:
	if d4 == 0 {
		goto m
	}
	d5 = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
	if d6 == 4000 {
		goto cy
	}
	jZ = Fn5331(m)
	a = m.M
	j0 = Fn4006(m, jZ, 1)
	a = m.M
	if j0 == 0 {
		goto cz
	}
cy:
	Fn95(m, l0)
	a = m.M
cz:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j1 != 0 {
		goto U
	}
	d7 = l0 + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn297(m, l0)
	a = m.M
	if d9 != 0 {
		aQ = d9
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j2 != 0 {
		goto U
	}
	ea = Fn192(m, l0)
	a = m.M
	if ea != 0 {
		aQ = ea
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d8
U:
	aQ = 0
V:
	eb = l0 + 88
	j3 = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = j3 + -1
	if aQ == 0 {
		goto m
	}
	aR = 0
	j4 = Fn66(m, aR, 25, l0)
	a = m.M
	if j4 == aR {
		goto m
	}
	ec = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*int32)(unsafe.Add(a, uint32(j5+88)))
	if ed == ec {
		ee = ec
		goto cA
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	ee = j6
cA:
	if ee != 0 {
		en = aR
		goto cB
	}
	p = 0
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	eg = 17021936
	j7 = m.G0
	W = j7 - 16
	m.G0 = W
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j8 == p {
		goto cC
	}
	j9 = Fn4469(m)
	a = m.M
	if j9 != 0 {
		goto n
	}
cC:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eh != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	aS = 0
	ka = Fn89(m, l0, ef, aS, aS, aS, -1, eg, p)
	a = m.M
n:
	m.G0 = W + 16
	en = p
cB:
	eo = 0
	kl = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*int32)(unsafe.Add(a, uint32(kl+88)))
	if ep == eo {
		eq = eo
		goto cE
	}
	km = *(*int32)(unsafe.Add(a, uint32(ep+4)))
	eq = km
cE:
	if eq == 0 {
		g = en
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = 0
	goto cq
cs:
	jH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if jH != dS {
		goto W
	}
	jI = Fn64(m, l0)
	a = m.M
	if -1 < jI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
X:
	dU = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if dU != -1 {
		goto cF
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	dV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != dV {
		goto cG
	}
	V = 0
o:
	jN = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	jO = *(*int32)(unsafe.Add(a, uint32(B+12)))
	jP = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dW = jN + 1
	if dW != 0 {
		goto cH
	}
	dX = -1
cI:
	jQ = Fn89(m, l0, dQ, jO, V, jP, dX, dR, A)
	a = m.M
	goto l
cJ:
	jK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK+jJ<<2)))
	B = jL
	goto X
W:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if dT != 0 {
		B = dT
		goto X
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto cJ
cF:
	V = dU + 1
	goto o
cG:
	if dV == 0 {
		V = aO - 0
		goto o
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aN+2708)))
	V = aO - jM
	goto o
cH:
	dX = dW
	goto cI
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	kn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kn != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ko = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if er != ko {
		aV = er
		goto cK
	}
	kp = Fn64(m, l0)
	a = m.M
	if kp < 0 {
		goto cL
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = kq
cK:
	kr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	es = *(*int32)(unsafe.Add(a, uint32(kr+aV<<2)))
	ks = *(*int32)(unsafe.Add(a, uint32(es)))
	if ks != 25 {
		et = 0
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aV + 1
	et = es
cM:
	eu = et
cN:
	if eu == 0 {
		goto j
	}
	ev = l0 + 88
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew + 1
	if ew == 4000 {
		goto cO
	}
	kt = Fn5331(m)
	a = m.M
	ku = Fn4006(m, kt, 1)
	a = m.M
	if ku == 0 {
		goto cP
	}
cO:
	Fn95(m, l0)
	a = m.M
cP:
	kv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kv != 0 {
		goto Y
	}
	ex = l0 + 8
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = Fn297(m, l0)
	a = m.M
	if ez != 0 {
		aW = ez
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	kw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kw != 0 {
		goto Y
	}
	eA = Fn192(m, l0)
	a = m.M
	if eA != 0 {
		aW = eA
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ey
Y:
	aW = 0
Z:
	eB = l0 + 88
	kx = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = kx + -1
	if aW == 0 {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ky = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eC != ky {
		aX = eC
		goto cQ
	}
	kz = Fn64(m, l0)
	a = m.M
	if kz < 0 {
		goto cR
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = kA
cQ:
	kB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(kB+aX<<2)))
	kC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if kC != 22 {
		eE = 0
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aX + 1
	eE = eD
cS:
	eF = eE
cT:
	if eF == 0 {
		goto j
	}
	aY = 0
	kD = Fn66(m, aY, 26, l0)
	a = m.M
	if kD == aY {
		goto j
	}
	eG = 0
	kE = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*int32)(unsafe.Add(a, uint32(kE+88)))
	if eH == eG {
		eI = eG
		goto cU
	}
	kF = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	eI = kF
cU:
	if eI != 0 {
		eR = aY
		goto cV
	}
	q = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[2]))
	eK = 17022024
	kG = m.G0
	Y = kG - 16
	m.G0 = Y
	kH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kH == q {
		goto cW
	}
	kI = Fn4469(m)
	a = m.M
	if kI != 0 {
		goto p
	}
cW:
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eL != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = q
	aZ = 0
	kJ = Fn89(m, l0, eJ, aZ, aZ, aZ, -1, eK, q)
	a = m.M
p:
	m.G0 = Y + 16
	eR = q
cV:
	eS = 0
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	eT = *(*int32)(unsafe.Add(a, uint32(kU+88)))
	if eT == eS {
		eU = eS
		goto cY
	}
	kV = *(*int32)(unsafe.Add(a, uint32(eT+4)))
	eU = kV
cY:
	if eU == 0 {
		g = eR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d4 = 0
	goto cx
cD:
	kb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if kb != eh {
		goto aa
	}
	kc = Fn64(m, l0)
	a = m.M
	if -1 < kc {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
ab:
	ej = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if ej != -1 {
		goto cZ
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != ek {
		goto c0
	}
	X = 0
q:
	kh = *(*int32)(unsafe.Add(a, uint32(C+24)))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = p
	ki = *(*int32)(unsafe.Add(a, uint32(C+12)))
	kj = *(*int32)(unsafe.Add(a, uint32(C+20)))
	el = kh + 1
	if el != 0 {
		goto c1
	}
	em = -1
c2:
	kk = Fn89(m, l0, ef, ki, X, kj, em, eg, p)
	a = m.M
	goto n
c3:
	ke = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke+kd<<2)))
	C = kf
	goto ab
aa:
	ei = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ei != 0 {
		C = ei
		goto ab
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto c3
cZ:
	X = ej + 1
	goto q
c0:
	if ek == 0 {
		X = aU - 0
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aT+2708)))
	X = aU - kg
	goto q
c1:
	em = el
	goto c2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	kW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kW != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eV != kX {
		a2 = eV
		goto c4
	}
	kY = Fn64(m, l0)
	a = m.M
	if kY < 0 {
		goto c5
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = kZ
c4:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eW = *(*int32)(unsafe.Add(a, uint32(k0+a2<<2)))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if k1 != 25 {
		eX = 0
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a2 + 1
	eX = eW
c6:
	a3 = eX
c7:
	if a3 == 0 {
		goto r
	}
	eY = l0 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ + 1
	if eZ == 4000 {
		goto c8
	}
	k2 = Fn5331(m)
	a = m.M
	k3 = Fn4006(m, k2, 1)
	a = m.M
	if k3 == 0 {
		goto c9
	}
c8:
	Fn95(m, l0)
	a = m.M
c9:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if k4 != 0 {
		goto ac
	}
	e0 = l0 + 8
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = Fn297(m, l0)
	a = m.M
	if e2 != 0 {
		aa = e2
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	k5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if k5 != 0 {
		goto ac
	}
	e3 = Fn192(m, l0)
	a = m.M
	if e3 != 0 {
		aa = e3
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e1
ac:
	aa = 0
ad:
	e4 = l0 + 88
	k6 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = k6 + -1
	if aa == 0 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e5 != k7 {
		a4 = e5
		goto da
	}
	k8 = Fn64(m, l0)
	a = m.M
	if k8 < 0 {
		goto db
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = k9
da:
	la = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(la+a4<<2)))
	lb = *(*int32)(unsafe.Add(a, uint32(e6)))
	if lb != 22 {
		e7 = 0
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a4 + 1
	e7 = e6
dc:
	e8 = e7
dd:
	lc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lc == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
cL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eu = 0
	goto cN
cR:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eF = 0
	goto cT
cX:
	kK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if kK != eL {
		goto ae
	}
	kL = Fn64(m, l0)
	a = m.M
	if -1 < kL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto p
af:
	eN = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if eN != -1 {
		goto df
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != eO {
		goto dg
	}
	Z = 0
s:
	kQ = *(*int32)(unsafe.Add(a, uint32(D+24)))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = q
	kR = *(*int32)(unsafe.Add(a, uint32(D+12)))
	kS = *(*int32)(unsafe.Add(a, uint32(D+20)))
	eP = kQ + 1
	if eP != 0 {
		goto dh
	}
	eQ = -1
di:
	kT = Fn89(m, l0, eJ, kR, Z, kS, eQ, eK, q)
	a = m.M
	goto p
dj:
	kN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+kM<<2)))
	D = kO
	goto af
ae:
	eM = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if eM != 0 {
		D = eM
		goto af
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto dj
df:
	Z = eN + 1
	goto s
dg:
	if eO == 0 {
		Z = a1 - 0
		goto s
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a0+2708)))
	Z = a1 - kP
	goto s
dh:
	eQ = eP
	goto di
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	ls = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ls != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fh != lt {
		a8 = fh
		goto dk
	}
	lu = Fn64(m, l0)
	a = m.M
	if lu < 0 {
		goto dl
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = lv
dk:
	lw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fi = *(*int32)(unsafe.Add(a, uint32(lw+a8<<2)))
	lx = *(*int32)(unsafe.Add(a, uint32(fi)))
	if lx != 25 {
		fj = 0
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a8 + 1
	fj = fi
dm:
	fk = fj
dn:
	if fk == 0 {
		goto t
	}
	fl = l0 + 88
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm + 1
	if fm == 4000 {
		goto do
	}
	ly = Fn5331(m)
	a = m.M
	lz = Fn4006(m, ly, 1)
	a = m.M
	if lz == 0 {
		goto dp
	}
do:
	Fn95(m, l0)
	a = m.M
dp:
	lA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lA != 0 {
		goto ag
	}
	fn = l0 + 8
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn297(m, l0)
	a = m.M
	if fp != 0 {
		a9 = fp
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	lB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lB != 0 {
		goto ag
	}
	fq = Fn192(m, l0)
	a = m.M
	if fq != 0 {
		a9 = fq
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = fo
ag:
	a9 = 0
ah:
	fr = l0 + 88
	lC = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = lC + -1
	if a9 == 0 {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fs != lD {
		ba = fs
		goto dq
	}
	lE = Fn64(m, l0)
	a = m.M
	if lE < 0 {
		goto dr
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = lF
dq:
	lG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG+ba<<2)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	if lI != 22 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ba + 1
ai:
	ft = l0 + 60
	lJ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if lJ != 0 {
		goto aj
	}
	lK = m.G0
	E = lK - 16
	m.G0 = E
	fu = l0 + 88
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv + 1
	if fv == 4000 {
		goto ds
	}
	lL = Fn5331(m)
	a = m.M
	lM = Fn4006(m, lL, 1)
	a = m.M
	if lM == 0 {
		goto dt
	}
ds:
	Fn95(m, l0)
	a = m.M
dt:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lN != 0 {
		goto ak
	}
	fw = l0 + 8
	lO = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = Fn70(m, l0, 54)
	a = m.M
	if fx == 0 {
		goto al
	}
	fy = Fn74(m, l0)
	a = m.M
	if fy == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	lP = Fn96(m, l0, E)
	a = m.M
ak:
	fz = l0 + 88
	lQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = lQ + -1
	m.G0 = E + 16
	lR = *(*int32)(unsafe.Add(a, uint32(ft)))
	if lR != 0 {
		goto aj
	}
	bb = 0
	lS = Fn66(m, bb, 27, l0)
	a = m.M
	if lS == bb {
		goto t
	}
	fA = 0
	lT = *(*int32)(unsafe.Add(a, _consts[0]))
	fB = *(*int32)(unsafe.Add(a, uint32(lT+88)))
	if fB == fA {
		fC = fA
		goto du
	}
	lU = *(*int32)(unsafe.Add(a, uint32(fB+4)))
	fC = lU
du:
	if fC != 0 {
		fL = bb
		goto dv
	}
	r = 0
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	fE = 17022095
	lV = m.G0
	ab = lV - 16
	m.G0 = ab
	lW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lW == r {
		goto dw
	}
	lX = Fn4469(m)
	a = m.M
	if lX != 0 {
		goto u
	}
dw:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fF != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	bc = 0
	lY = Fn89(m, l0, fD, bc, bc, bc, -1, fE, r)
	a = m.M
u:
	m.G0 = ab + 16
	fL = r
dv:
	fM = 0
	ma = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(ma+88)))
	if fN == fM {
		fO = fM
		goto dy
	}
	mb = *(*int32)(unsafe.Add(a, uint32(fN+4)))
	fO = mb
dy:
	if fO == 0 {
		g = fL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = 0
	goto c7
db:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e8 = 0
	goto dd
de:
	e9 = l0 + 88
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa + 1
	if fa == 4000 {
		goto dz
	}
	ld = Fn5331(m)
	a = m.M
	le = Fn4006(m, ld, 1)
	a = m.M
	if le == 0 {
		goto dA
	}
dz:
	Fn95(m, l0)
	a = m.M
dA:
	a5 = 0
	lf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lf != 0 {
		e = a5
		goto c
	}
	fb = l0 + 8
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	lg = Fn70(m, l0, 54)
	a = m.M
	if lg == 0 {
		goto am
	}
	lh = Fn66(m, 1, 27, l0)
	a = m.M
	if lh == 0 {
		goto am
	}
	fd = 0
	li = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn88(m, l0, li, 1, 16842486, fd)
	a = m.M
	if a6 == fd {
		goto dB
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lj == 0 {
		e = a6
		goto c
	}
dB:
	lk = Fn4469(m)
	a = m.M
	if lk == 0 {
		e = a6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
c:
	fg = l0 + 88
	lr = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = lr + -1
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	g = 19666912
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	ll = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ll != 0 {
		e = a5
		goto c
	}
	lm = Fn70(m, l0, 54)
	a = m.M
	if lm == 0 {
		goto an
	}
	fe = 0
	ln = Fn67(m, fe, 28, l0)
	a = m.M
	if ln == fe {
		goto an
	}
	ff = 0
	lo = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = Fn88(m, l0, lo, 1, 16842564, ff)
	a = m.M
	if a7 == ff {
		goto dC
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lp == 0 {
		e = a7
		goto c
	}
dC:
	lq = Fn4469(m)
	a = m.M
	if lq == 0 {
		e = a7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = fc
	e = a5
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	mc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mc != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	md = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if fP != md {
		bf = fP
		goto dD
	}
	me = Fn64(m, l0)
	a = m.M
	if me < 0 {
		goto dE
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = mf
dD:
	mg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fQ = *(*int32)(unsafe.Add(a, uint32(mg+bf<<2)))
	mh = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if mh != 25 {
		fR = 0
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bf + 1
	fR = fQ
dF:
	fS = fR
dG:
	if fS == 0 {
		goto h
	}
	fT = l0 + 88
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU + 1
	if fU == 4000 {
		goto dH
	}
	mi = Fn5331(m)
	a = m.M
	mj = Fn4006(m, mi, 1)
	a = m.M
	if mj == 0 {
		goto dI
	}
dH:
	Fn95(m, l0)
	a = m.M
dI:
	mk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mk != 0 {
		goto ao
	}
	fV = l0 + 8
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = Fn297(m, l0)
	a = m.M
	if fX != 0 {
		bg = fX
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	ml = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ml != 0 {
		goto ao
	}
	fY = Fn192(m, l0)
	a = m.M
	if fY != 0 {
		bg = fY
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = fW
ao:
	bg = 0
ap:
	fZ = l0 + 88
	mm = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = mm + -1
	if bg == 0 {
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	mn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f0 != mn {
		bh = f0
		goto dJ
	}
	mo = Fn64(m, l0)
	a = m.M
	if mo < 0 {
		goto dK
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = mp
dJ:
	mq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq+bh<<2)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	if ms != 22 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bh + 1
aq:
	f1 = l0 + 60
	mt = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mt != 0 {
		goto ar
	}
	mu = m.G0
	G = mu - 16
	m.G0 = G
	f2 = l0 + 88
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3 + 1
	if f3 == 4000 {
		goto dL
	}
	mv = Fn5331(m)
	a = m.M
	mw = Fn4006(m, mv, 1)
	a = m.M
	if mw == 0 {
		goto dM
	}
dL:
	Fn95(m, l0)
	a = m.M
dM:
	mx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mx != 0 {
		goto as
	}
	f4 = l0 + 8
	my = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = Fn70(m, l0, 54)
	a = m.M
	if f5 == 0 {
		goto at
	}
	f6 = Fn74(m, l0)
	a = m.M
	if f6 == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	mz = Fn96(m, l0, G)
	a = m.M
as:
	f7 = l0 + 88
	mA = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = mA + -1
	m.G0 = G + 16
	mB = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mB != 0 {
		goto ar
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	mC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f8 != mC {
		bi = f8
		goto dN
	}
	mD = Fn64(m, l0)
	a = m.M
	if mD < 0 {
		goto dO
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bi = mE
dN:
	mF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(mF+bi<<2)))
	mG = *(*int32)(unsafe.Add(a, uint32(f9)))
	if mG != 11 {
		ga = 0
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bi + 1
	ga = f9
dP:
	gb = ga
dQ:
	if gb == 0 {
		goto h
	}
	mH = Fn303(m, l0)
	a = m.M
	if mH == 0 {
		goto h
	}
	bj = 0
	mI = Fn68(m, bj, 5, l0, 26)
	a = m.M
	if mI == bj {
		goto h
	}
	gc = 0
	mJ = *(*int32)(unsafe.Add(a, _consts[0]))
	gd = *(*int32)(unsafe.Add(a, uint32(mJ+88)))
	if gd == gc {
		ge = gc
		goto dR
	}
	mK = *(*int32)(unsafe.Add(a, uint32(gd+4)))
	ge = mK
dR:
	if ge != 0 {
		gn = bj
		goto dS
	}
	s = 0
	gf = *(*int32)(unsafe.Add(a, _consts[2]))
	gg = 16822518
	mL = m.G0
	ad = mL - 16
	m.G0 = ad
	mM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mM == s {
		goto dT
	}
	mN = Fn4469(m)
	a = m.M
	if mN != 0 {
		goto v
	}
dT:
	gh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gh != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = s
	bk = 0
	mO = Fn89(m, l0, gf, bk, bk, bk, -1, gg, s)
	a = m.M
v:
	m.G0 = ad + 16
	gn = s
dS:
	gp = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[0]))
	gq = *(*int32)(unsafe.Add(a, uint32(mZ+88)))
	if gq == gp {
		gr = gp
		goto dV
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(gq+4)))
	gr = m0
dV:
	if gr == 0 {
		g = gn
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
dl:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fk = 0
	goto dn
dr:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(fw))) = lO
	goto ak
dx:
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if lZ != fF {
		goto au
	}
	l1 = Fn64(m, l0)
	a = m.M
	if -1 < l1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto u
av:
	fH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if fH != -1 {
		goto dW
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != fI {
		goto dX
	}
	ac = 0
w:
	l6 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = r
	l7 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	l8 = *(*int32)(unsafe.Add(a, uint32(F+20)))
	fJ = l6 + 1
	if fJ != 0 {
		goto dY
	}
	fK = -1
dZ:
	l9 = Fn89(m, l0, fD, l7, ac, l8, fK, fE, r)
	a = m.M
	goto u
d0:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3+l2<<2)))
	F = l4
	goto av
au:
	fG = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if fG != 0 {
		F = fG
		goto av
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto d0
dW:
	ac = fH + 1
	goto w
dX:
	if fI == 0 {
		ac = be - 0
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bd+2708)))
	ac = be - l5
	goto w
dY:
	fK = fJ
	goto dZ
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if m1 != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gs != m2 {
		bn = gs
		goto d1
	}
	m3 = Fn64(m, l0)
	a = m.M
	if m3 < 0 {
		goto d2
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = m4
d1:
	m5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(m5+bn<<2)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if m6 != 25 {
		gu = 0
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bn + 1
	gu = gt
d3:
	gv = gu
d4:
	if gv == 0 {
		goto i
	}
	gw = l0 + 88
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx + 1
	if gx == 4000 {
		goto d5
	}
	m7 = Fn5331(m)
	a = m.M
	m8 = Fn4006(m, m7, 1)
	a = m.M
	if m8 == 0 {
		goto d6
	}
d5:
	Fn95(m, l0)
	a = m.M
d6:
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if m9 != 0 {
		goto aw
	}
	gy = l0 + 8
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = Fn297(m, l0)
	a = m.M
	if gA != 0 {
		bo = gA
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	na = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if na != 0 {
		goto aw
	}
	gB = Fn192(m, l0)
	a = m.M
	if gB != 0 {
		bo = gB
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = gz
aw:
	bo = 0
ax:
	gC = l0 + 88
	nb = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = nb + -1
	if bo == 0 {
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	nc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gD != nc {
		bp = gD
		goto d7
	}
	nd = Fn64(m, l0)
	a = m.M
	if nd < 0 {
		goto d8
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = ne
d7:
	nf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf+bp<<2)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	if nh != 22 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bp + 1
ay:
	gE = l0 + 60
	ni = *(*int32)(unsafe.Add(a, uint32(gE)))
	if ni != 0 {
		goto i
	}
	nj = m.G0
	I = nj - 16
	m.G0 = I
	gF = l0 + 88
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG + 1
	if gG == 4000 {
		goto d9
	}
	nk = Fn5331(m)
	a = m.M
	nl = Fn4006(m, nk, 1)
	a = m.M
	if nl == 0 {
		goto ea
	}
d9:
	Fn95(m, l0)
	a = m.M
ea:
	nm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if nm != 0 {
		goto az
	}
	gH = l0 + 8
	nn = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = Fn70(m, l0, 54)
	a = m.M
	if gI == 0 {
		goto aA
	}
	gJ = Fn74(m, l0)
	a = m.M
	if gJ == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(I))) = gI
	no = Fn96(m, l0, I)
	a = m.M
az:
	gK = l0 + 88
	np = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = np + -1
	m.G0 = I + 16
	nq = *(*int32)(unsafe.Add(a, uint32(gE)))
	if nq != 0 {
		goto i
	}
	bq = 0
	nr = Fn68(m, bq, 5, l0, 26)
	a = m.M
	if nr == bq {
		goto i
	}
	gL = 0
	ns = *(*int32)(unsafe.Add(a, _consts[0]))
	gM = *(*int32)(unsafe.Add(a, uint32(ns+88)))
	if gM == gL {
		gN = gL
		goto eb
	}
	nt = *(*int32)(unsafe.Add(a, uint32(gM+4)))
	gN = nt
eb:
	if gN != 0 {
		gW = bq
		goto ec
	}
	t = 0
	gO = *(*int32)(unsafe.Add(a, _consts[2]))
	gP = 17022150
	nu = m.G0
	af = nu - 16
	m.G0 = af
	nv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if nv == t {
		goto ed
	}
	nw = Fn4469(m)
	a = m.M
	if nw != 0 {
		goto x
	}
ed:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if gQ != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = t
	br = 0
	nx = Fn89(m, l0, gO, br, br, br, -1, gP, t)
	a = m.M
x:
	m.G0 = af + 16
	gW = t
ec:
	gX = 0
	nI = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = *(*int32)(unsafe.Add(a, uint32(nI+88)))
	if gY == gX {
		gZ = gX
		goto ef
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(gY+4)))
	gZ = nJ
ef:
	if gZ == 0 {
		g = gW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
dE:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fS = 0
	goto dG
dK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(f4))) = my
	goto as
dO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gb = 0
	goto dQ
dU:
	mP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if mP != gh {
		goto aB
	}
	mQ = Fn64(m, l0)
	a = m.M
	if -1 < mQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto v
aC:
	gj = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if gj != -1 {
		goto eg
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != gk {
		goto eh
	}
	ae = 0
y:
	mV = *(*int32)(unsafe.Add(a, uint32(H+24)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	mW = *(*int32)(unsafe.Add(a, uint32(H+12)))
	mX = *(*int32)(unsafe.Add(a, uint32(H+20)))
	gl = mV + 1
	if gl != 0 {
		goto ei
	}
	gm = -1
ej:
	mY = Fn89(m, l0, gf, mW, ae, mX, gm, gg, s)
	a = m.M
	goto v
ek:
	mS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS+mR<<2)))
	H = mT
	goto aC
aB:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if gi != 0 {
		H = gi
		goto aC
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto ek
eg:
	ae = gj + 1
	goto y
eh:
	if gk == 0 {
		ae = bm - 0
		goto y
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bl+2708)))
	ae = bm - mU
	goto y
ei:
	gm = gl
	goto ej
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
d2:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gv = 0
	goto d4
d8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(gH))) = nn
	goto az
ee:
	ny = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ny != gQ {
		goto aD
	}
	nz = Fn64(m, l0)
	a = m.M
	if -1 < nz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto x
aE:
	gS = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if gS != -1 {
		goto el
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != gT {
		goto em
	}
	ag = 0
z:
	nE = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = t
	nF = *(*int32)(unsafe.Add(a, uint32(J+12)))
	nG = *(*int32)(unsafe.Add(a, uint32(J+20)))
	gU = nE + 1
	if gU != 0 {
		goto en
	}
	gV = -1
eo:
	nH = Fn89(m, l0, gO, nF, ag, nG, gV, gP, t)
	a = m.M
	goto x
ep:
	nB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB+nA<<2)))
	J = nC
	goto aE
aD:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if gR != 0 {
		J = gR
		goto aE
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto ep
el:
	ag = gS + 1
	goto z
em:
	if gT == 0 {
		ag = bt - 0
		goto z
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bs+2708)))
	ag = bt - nD
	goto z
en:
	gV = gU
	goto eo
}
func Fn531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e2, b, e3, bI, bJ, e4, bK, e5, e6, n, e7, bL, bM, bN, e8, e9 int32
	var fa, fb, o, fc, bO, bP, bQ, ah, bR, bS, ai, fd, fe, p, ff, bT int32
	var bU, bV, bW, q, fg, bX, bY, bZ, aj, b0, fh, b1, ak, fi, b2, fj int32
	var al, am, an, b3, b4, fk, b5, b6, ao, fl, H, fm, b7, ap, fn, b8 int32
	var fo, aq, ar, as, b9, ca, fp, cb, cc, fq, r, cd, ce, cf, cg, ch int32
	var s, ci, cj, fr, I, ck, fs, ft, fu, at, au, cl, cm, av, cn, co int32
	var fv, cp, cq, cr, fw, fx, aw, ax, ay, cs, ct, fy, cu, cv, J, fz int32
	var az, A, cw, cx, cy, aA, aB, aC, cz, cA, fA, cB, cC, aD, aE, cD int32
	var aF, aG, cE, fB, cF, cG, c, i, aH, fC, K, fD, cH, aI, fE, cI int32
	var fF, aJ, aK, aL, cJ, cK, fG, cL, cM, fH, t, cN, cO, cP, cQ, cR int32
	var u, cS, cT, fI, L, cU, fJ, fK, fL, aM, aN, cV, cW, aO, cX, cY int32
	var fM, cZ, c0, c1, fN, fO, aP, aQ, aR, c2, c3, fP, c4, c5, N, fQ int32
	var aS, B, c6, c7, c8, aT, aU, aV, c9, da, fR, db, dc, aW, aX, dd int32
	var aY, aZ, de, fS, df, dg, d, j, a0, fT, O, fU, dh, a1, fV, di int32
	var fW, a2, a3, a4, dj, dk, fX, dl, dm, fY, v, dn, do, dp, dq, dr int32
	var w, ds, dt, fZ, P, du, f0, f1, f2, a5, a6, dv, dw, a7, dx, dy int32
	var f3, dz, dA, dB, f4, f5, a8, a9, ba, dC, dD, f6, dE, dF, Q, f7 int32
	var bb, C, dG, dH, dI, bc, bd, be, dJ, dK, f8, dL, dM, bf, bg, dN int32
	var bh, bi, dO, f9, dP, dQ, e, k, ga, gb, gc, f, D, dR, dS, dT int32
	var x, dU, dV, gd, ge, dW, gf, gg, bj, bk, dX, dY, bl, dZ, d0, gh int32
	var d1, d2, bm, d3, d4, h, d5, d6, gi, E, d7, bn, d8, gj, d9, ea int32
	var eb, F, l, R, bo, S, T, ec, U, ed, gk, gl, ee, ef, gm, eg int32
	var bp, gn, gp, eh, ei, gq, V, bq, br, ej, ek, bs, gr, gs, el, em int32
	var gt, en, eo, W, ep, eq, X, gu, Y, gv, bt, gw, gx, er, gy, gz int32
	var es, gA, gB, bu, bv, et, eu, ev, bw, bx, ew, ex, gC, gD, ey, ez int32
	var eA, y, G, Z, by, eB, eC, eD, aa, eE, ab, gE, ac, gF, bz, gG int32
	var gH, eF, gI, gJ, eG, gK, gL, bA, bB, eH, eI, eJ, eK, bC, bD, eL int32
	var gM, gN, eM, eN, eO, eP, ad, ae, af, eQ, gO, gP, eR, eS, gQ, eT int32
	var bE, gR, gS, eU, eV, gT, ag, bF, bG, eW, eX, bH, gU, gV, eY, eZ int32
	var gW, z, e0, e1, gX, gY, g int32
	_, _ = fa, gY
	e2 = m.G0
	b = e2 - 96
	m.G0 = b
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(e3+80)))
	if bI == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(e4+80)))
	if bK == 0 {
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if e5 != 0 {
		goto v
	}
j:
	e6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e6, 16806093)
	a = m.M
	g = -1
d:
	m.G0 = b + 96
	return g
v:
	n = -1
	e7 = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+52, 285)
	a = m.M
	if e7 != 0 {
		g = n
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+80)))
	if bM == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN != 0 {
		goto x
	}
w:
	e8 = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	fa = Fn4454(m, e9, 17025456, b)
	a = m.M
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		g = n
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(fc+80)))
	if bO == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if bP == 0 {
		goto m
	}
	m.T0[bP].(func(*base.Module, int32, int32))(m, o, b+52)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		g = n
		goto d
	}
	ah = -1
	bR = bQ + ah
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		g = ah
		goto d
	}
	Fn2323(m, o)
	a = m.M
	g = ah
	goto d
z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai <= bS {
		goto A
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fe, 16911703)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == fd {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(ff+80)))
	if bT == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if bU == 0 {
		goto n
	}
	m.T0[bU].(func(*base.Module, int32, int32))(m, p, b+52)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		g = n
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(fg+80)))
	if bX == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if bY == 0 {
		goto o
	}
	m.T0[bY].(func(*base.Module, int32, int32))(m, q, b+8)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		g = n
		goto d
	}
	aj = -1
	b0 = bZ + aj
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		g = aj
		goto d
	}
	Fn2323(m, q)
	a = m.M
	g = aj
	goto d
x:
	fb = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, 284)
	a = m.M
	if fb == 0 {
		goto z
	}
	goto y
A:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fh != 0 {
		goto p
	}
	if bS == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b1 == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak+-1 < 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = ak<<2 + -4
	fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	al = fi + b2
	am = fj
	an = b1 + b2
	b3 = ak
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if b4 < 2 {
		goto C
	}
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if fk != am {
		goto p
	}
C:
	b5 = -4
	b6 = b3 + -1
	if 0 < b6 {
		al = al + b5
		am = b4 * am
		an = an + b5
		b3 = b6
		goto B
	}
l:
	ao = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if fl != 0 {
		c = ao
		goto a
	}
	switch int32(2) {
	case 0:
		goto D
	default:
		c = ao
	case 2:
		goto E
	case 5:
		goto F
	}
a:
	i = c
e:
	if i != 0 {
		goto G
	}
p:
	aH = 0
	fC = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if fC != 0 {
		d = aH
		goto b
	}
	switch int32(5) {
	case 0:
		goto H
	default:
		d = aH
	case 2:
		goto I
	case 5:
		goto J
	}
b:
	j = d
f:
	if j == 0 {
		goto q
	}
	a0 = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if fT != 0 {
		e = a0
		goto c
	}
	switch int32(5) {
	case 0:
		goto K
	default:
		e = a0
	case 2:
		goto L
	case 5:
		goto M
	}
c:
	k = e
g:
	if k == 0 {
		goto q
	}
G:
	if ai == 0 {
		goto N
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, ga, gb, ai)
N:
	Fn519(m, b+52)
	a = m.M
	Fn519(m, b+8)
	a = m.M
O:
	g = 0
	goto d
P:
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = Fn1228(m, gX)
	a = m.M
	Fn519(m, b+52)
	a = m.M
	Fn519(m, b+8)
	a = m.M
	g = n
	goto d
q:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn2579(m, gc<<2)
	a = m.M
	if f == 0 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D <= 0 {
		d3 = 1
		goto Q
	}
	dR = D << 2
	if dR == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), dR)
R:
	dS = D & 3
	dT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(D) < 4 {
		dX = 0
		dY = 1
		goto S
	}
	x = dT
	dU = 0
	dV = 1
T:
	gd = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ge = *(*int32)(unsafe.Add(a, uint32(x+8)))
	dW = 4
	gf = *(*int32)(unsafe.Add(a, uint32(x+dW)))
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = gd * (ge * (gf * (gg * dV)))
	bk = dU + dW
	if D&2147483644 != bk {
		x = x + 16
		dU = bk
		dV = bj
		goto T
	}
	if dS == 0 {
		bm = bj
		goto U
	}
	dX = bk
	dY = bj
S:
	bl = dT + dX<<2
	dZ = dS
	d0 = dY
V:
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	d1 = gh * d0
	d2 = dZ + -1
	if d2 != 0 {
		bl = bl + 4
		dZ = d2
		d0 = d1
		goto V
	}
	bm = d1
U:
	if bm == 0 {
		goto W
	}
	d3 = bm
Q:
	d4 = d3
X:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d5 = h + -1
	if d5 < 0 {
		goto r
	}
	d6 = h << 2
	gi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = f + -4 + d6
	d7 = h
	bn = gi + d6 + -4
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	gj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gj+-1 <= d8 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d8 + 1
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l < 1 {
		y = F
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		goto aa
	}
	if l == 1 {
		ej = F
		ek = 0
		goto ab
	}
	S = bo
	T = f
	ec = F
	U = R
	ed = 0
ac:
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	gl = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = ec + gk*gl
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if ef < 0 {
		eg = ee
		goto ad
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = gm + ef
ad:
	bp = 4
	gn = *(*int32)(unsafe.Add(a, uint32(T+bp)))
	gp = *(*int32)(unsafe.Add(a, uint32(U+bp)))
	eh = eg + gn*gp
	ei = *(*int32)(unsafe.Add(a, uint32(S+bp)))
	if ei < 0 {
		V = eh
		goto ae
	}
	gq = *(*int32)(unsafe.Add(a, uint32(eh)))
	V = gq + ei
ae:
	bq = 8
	br = ed + 2
	if l&2147483646 != br {
		S = S + bq
		T = T + bq
		ec = V
		U = U + bq
		ed = br
		goto ac
	}
	if l&1 == 0 {
		y = V
		goto h
	}
	ej = V
	ek = br
ab:
	bs = ek << 2
	gr = *(*int32)(unsafe.Add(a, uint32(f+bs)))
	gs = *(*int32)(unsafe.Add(a, uint32(R+bs)))
	el = ej + gr*gs
	em = *(*int32)(unsafe.Add(a, uint32(bo+bs)))
	if em < 0 {
		y = el
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(el)))
	y = gt + em
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h < 1 {
		z = G
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if by == 0 {
		goto af
	}
	if d5 != 0 {
		goto ag
	}
	eW = G
	eX = 0
ah:
	bH = eX << 2
	gU = *(*int32)(unsafe.Add(a, uint32(f+bH)))
	gV = *(*int32)(unsafe.Add(a, uint32(Z+bH)))
	eY = eW + gU*gV
	eZ = *(*int32)(unsafe.Add(a, uint32(by+bH)))
	if eZ < 0 {
		z = eY
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(eY)))
	z = gW + eZ
i:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e0 == 0 {
		goto ai
	}
	base.MemoryCopy(m, y, z, e0)
ai:
	e1 = d4 + -1
	if e1 != 0 {
		d4 = e1
		goto X
	}
W:
	Fn2582(m, f)
	a = m.M
	Fn519(m, b+52)
	a = m.M
	Fn519(m, b+8)
	a = m.M
	goto O
D:
	J = 1
	fz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fz == 0 {
		c = J
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if az == 0 {
		c = J
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if A+-1 < 0 {
		c = J
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+36)))
	cx = A<<2 + -4
	cy = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aA = cy
	aB = cw + cx
	aC = az + cx
	cz = A
aj:
	cA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cA < 2 {
		goto ak
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fA != aA {
		goto al
	}
ak:
	cB = -4
	cC = cz + -1
	if 0 < cC {
		aA = cA * aA
		aB = aB + cB
		aC = aC + cB
		cz = cC
		goto aj
	}
	c = J
	goto a
F:
	fq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fq != 0 {
		goto am
	}
	i = 1
	goto e
E:
	H = 1
	fm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fm == 0 {
		c = H
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if b7 == 0 {
		c = H
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ap+-1 < 0 {
		c = H
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+36)))
	b8 = ap<<2 + -4
	fo = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aq = fo
	ar = fn + b8
	as = b7 + b8
	b9 = ap
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ca < 2 {
		goto ao
	}
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	if fp != aq {
		i = 0
		goto e
	}
ao:
	cb = -4
	cc = b9 + -1
	if 0 < cc {
		aq = ca * aq
		ar = ar + cb
		as = as + cb
		b9 = cc
		goto an
	}
	c = H
	goto a
am:
	r = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if cd != 0 {
		goto ap
	}
	if r < 2 {
		c = 1
		goto a
	}
	ce = r & 3
	cf = *(*int32)(unsafe.Add(a, uint32(b+36)))
	cg = 0
	if uint32(r) < 4 {
		cl = cg
		cm = cg
		goto aq
	}
	ch = 0
	s = cf
	ci = ch
	cj = ch
ar:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	I = 1
	ck = 4
	fs = *(*int32)(unsafe.Add(a, uint32(s+ck)))
	ft = *(*int32)(unsafe.Add(a, uint32(s+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(s+12)))
	at = ci + base.B2i32(I < fr) + base.B2i32(I < fs) + base.B2i32(I < ft) + base.B2i32(I < fu)
	au = cj + ck
	if r&2147483644 != au {
		s = s + 16
		ci = at
		cj = au
		goto ar
	}
	if ce == 0 {
		cr = at
		goto as
	}
	cl = at
	cm = au
aq:
	av = cf + cm<<2
	cn = ce
	co = cl
at:
	fv = *(*int32)(unsafe.Add(a, uint32(av)))
	cp = co + base.B2i32(1 < fv)
	cq = cn + -1
	if cq != 0 {
		av = av + 4
		cn = cq
		co = cp
		goto at
	}
	cr = cp
as:
	i = base.B2i32(cr < 2)
	goto e
ap:
	if !(1 <= r) {
		i = 1
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+36)))
	fx = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aw = fx
	ax = fw
	ay = cd
	cs = r
au:
	ct = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ct < 2 {
		goto av
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fy != aw {
		c = ao
		goto a
	}
av:
	cu = 4
	cv = cs + -1
	if cv != 0 {
		aw = ct * aw
		ax = ax + cu
		ay = ay + cu
		cs = cv
		goto au
	}
	i = 1
	goto e
al:
	aD = 1
	if A < aD {
		c = aD
		goto a
	}
	aE = az
	cD = A
	aF = cw
	aG = cy
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cE < 2 {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fB == aG {
		goto s
	}
	i = 0
	goto e
ax:
	c = aD
	goto a
s:
	cF = 4
	cG = cD + -1
	if cG != 0 {
		aE = aE + cF
		cD = cG
		aF = aF + cF
		aG = cE * aG
		goto aw
	}
	goto ax
H:
	N = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if fQ == 0 {
		d = N
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if aS == 0 {
		d = N
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if B+-1 < 0 {
		d = N
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	c7 = B<<2 + -4
	c8 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	aT = c8
	aU = c6 + c7
	aV = aS + c7
	c9 = B
ay:
	da = *(*int32)(unsafe.Add(a, uint32(aU)))
	if da < 2 {
		goto az
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fR != aT {
		goto aA
	}
az:
	db = -4
	dc = c9 + -1
	if 0 < dc {
		aT = da * aT
		aU = aU + db
		aV = aV + db
		c9 = dc
		goto ay
	}
	d = N
	goto b
J:
	fH = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if fH != 0 {
		goto aB
	}
	j = 1
	goto f
I:
	K = 1
	fD = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if fD == 0 {
		d = K
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if cH == 0 {
		d = K
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if aI+-1 < 0 {
		d = K
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+80)))
	cI = aI<<2 + -4
	fF = *(*int32)(unsafe.Add(a, uint32(b+64)))
	aJ = fF
	aK = fE + cI
	aL = cH + cI
	cJ = aI
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cK < 2 {
		goto aD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fG != aJ {
		j = 0
		goto f
	}
aD:
	cL = -4
	cM = cJ + -1
	if 0 < cM {
		aJ = cK * aJ
		aK = aK + cL
		aL = aL + cL
		cJ = cM
		goto aC
	}
	d = K
	goto b
aB:
	t = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cN = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if cN != 0 {
		goto aE
	}
	if t < 2 {
		d = 1
		goto b
	}
	cO = t & 3
	cP = *(*int32)(unsafe.Add(a, uint32(b+80)))
	cQ = 0
	if uint32(t) < 4 {
		cV = cQ
		cW = cQ
		goto aF
	}
	cR = 0
	u = cP
	cS = cR
	cT = cR
aG:
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	L = 1
	cU = 4
	fJ = *(*int32)(unsafe.Add(a, uint32(u+cU)))
	fK = *(*int32)(unsafe.Add(a, uint32(u+8)))
	fL = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aM = cS + base.B2i32(L < fI) + base.B2i32(L < fJ) + base.B2i32(L < fK) + base.B2i32(L < fL)
	aN = cT + cU
	if t&2147483644 != aN {
		u = u + 16
		cS = aM
		cT = aN
		goto aG
	}
	if cO == 0 {
		c1 = aM
		goto aH
	}
	cV = aM
	cW = aN
aF:
	aO = cP + cW<<2
	cX = cO
	cY = cV
aI:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)))
	cZ = cY + base.B2i32(1 < fM)
	c0 = cX + -1
	if c0 != 0 {
		aO = aO + 4
		cX = c0
		cY = cZ
		goto aI
	}
	c1 = cZ
aH:
	j = base.B2i32(c1 < 2)
	goto f
aE:
	if !(1 <= t) {
		j = 1
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+80)))
	fO = *(*int32)(unsafe.Add(a, uint32(b+64)))
	aP = fO
	aQ = fN
	aR = cN
	c2 = t
aJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c3 < 2 {
		goto aK
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fP != aP {
		d = aH
		goto b
	}
aK:
	c4 = 4
	c5 = c2 + -1
	if c5 != 0 {
		aP = c3 * aP
		aQ = aQ + c4
		aR = aR + c4
		c2 = c5
		goto aJ
	}
	j = 1
	goto f
aA:
	aW = 1
	if B < aW {
		d = aW
		goto b
	}
	aX = aS
	dd = B
	aY = c6
	aZ = c8
aL:
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if de < 2 {
		goto t
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fS == aZ {
		goto t
	}
	j = 0
	goto f
aM:
	d = aW
	goto b
t:
	df = 4
	dg = dd + -1
	if dg != 0 {
		aX = aX + df
		dd = dg
		aY = aY + df
		aZ = de * aZ
		goto aL
	}
	goto aM
K:
	Q = 1
	f7 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if f7 == 0 {
		e = Q
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if bb == 0 {
		e = Q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if C+-1 < 0 {
		e = Q
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dH = C<<2 + -4
	dI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bc = dI
	bd = dG + dH
	be = bb + dH
	dJ = C
aN:
	dK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dK < 2 {
		goto aO
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if f8 != bc {
		goto aP
	}
aO:
	dL = -4
	dM = dJ + -1
	if 0 < dM {
		bc = dK * bc
		bd = bd + dL
		be = be + dL
		dJ = dM
		goto aN
	}
	e = Q
	goto c
M:
	fY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fY != 0 {
		goto aQ
	}
	k = 1
	goto g
L:
	O = 1
	fU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fU == 0 {
		e = O
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if dh == 0 {
		e = O
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if a1+-1 < 0 {
		e = O
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	di = a1<<2 + -4
	fW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a2 = fW
	a3 = fV + di
	a4 = dh + di
	dj = a1
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(a3)))
	if dk < 2 {
		goto aS
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fX != a2 {
		k = 0
		goto g
	}
aS:
	dl = -4
	dm = dj + -1
	if 0 < dm {
		a2 = dk * a2
		a3 = a3 + dl
		a4 = a4 + dl
		dj = dm
		goto aR
	}
	e = O
	goto c
aQ:
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dn = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if dn != 0 {
		goto aT
	}
	if v < 2 {
		e = 1
		goto c
	}
	do = v & 3
	dp = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dq = 0
	if uint32(v) < 4 {
		dv = dq
		dw = dq
		goto aU
	}
	dr = 0
	w = dp
	ds = dr
	dt = dr
aV:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	P = 1
	du = 4
	f0 = *(*int32)(unsafe.Add(a, uint32(w+du)))
	f1 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f2 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	a5 = ds + base.B2i32(P < fZ) + base.B2i32(P < f0) + base.B2i32(P < f1) + base.B2i32(P < f2)
	a6 = dt + du
	if v&2147483644 != a6 {
		w = w + 16
		ds = a5
		dt = a6
		goto aV
	}
	if do == 0 {
		dB = a5
		goto aW
	}
	dv = a5
	dw = a6
aU:
	a7 = dp + dw<<2
	dx = do
	dy = dv
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	dz = dy + base.B2i32(1 < f3)
	dA = dx + -1
	if dA != 0 {
		a7 = a7 + 4
		dx = dA
		dy = dz
		goto aX
	}
	dB = dz
aW:
	k = base.B2i32(dB < 2)
	goto g
aT:
	if !(1 <= v) {
		k = 1
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	f5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a8 = f5
	a9 = f4
	ba = dn
	dC = v
aY:
	dD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dD < 2 {
		goto aZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if f6 != a8 {
		e = a0
		goto c
	}
aZ:
	dE = 4
	dF = dC + -1
	if dF != 0 {
		a8 = dD * a8
		a9 = a9 + dE
		ba = ba + dE
		dC = dF
		goto aY
	}
	k = 1
	goto g
aP:
	bf = 1
	if C < bf {
		e = bf
		goto c
	}
	bg = bb
	dN = C
	bh = dG
	bi = dI
a0:
	dO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dO < 2 {
		goto u
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if f9 == bi {
		goto u
	}
	k = 0
	goto g
a1:
	e = bf
	goto c
u:
	dP = 4
	dQ = dN + -1
	if dQ != 0 {
		bg = bg + dP
		dN = dQ
		bh = bh + dP
		bi = dO * bi
		goto a0
	}
	goto a1
Z:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	ea = -4
	eb = d7 + -1
	if d9 < eb {
		E = E + ea
		d7 = eb
		bn = bn + ea
		goto Y
	}
	goto r
aa:
	en = l & 3
	if uint32(l) < 4 {
		et = F
		eu = 0
		goto a2
	}
	eo = 0
	W = eo
	ep = F
	eq = eo
a3:
	X = f + W
	gu = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = R + W
	gv = *(*int32)(unsafe.Add(a, uint32(Y)))
	bt = 4
	gw = *(*int32)(unsafe.Add(a, uint32(X+bt)))
	gx = *(*int32)(unsafe.Add(a, uint32(Y+bt)))
	er = 8
	gy = *(*int32)(unsafe.Add(a, uint32(X+er)))
	gz = *(*int32)(unsafe.Add(a, uint32(Y+er)))
	es = 12
	gA = *(*int32)(unsafe.Add(a, uint32(X+es)))
	gB = *(*int32)(unsafe.Add(a, uint32(Y+es)))
	bu = ep + gu*gv + gw*gx + gy*gz + gA*gB
	bv = eq + bt
	if l&2147483644 != bv {
		W = W + 16
		ep = bu
		eq = bv
		goto a3
	}
	if en == 0 {
		y = bu
		goto h
	}
	et = bu
	eu = bv
a2:
	ev = eu << 2
	bw = R + ev
	bx = f + ev
	ew = et
	ex = en
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(bx)))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)))
	ey = ew + gC*gD
	ez = 4
	eA = ex + -1
	if eA != 0 {
		bw = bw + ez
		bx = bx + ez
		ew = ey
		ex = eA
		goto a4
	}
	y = ey
	goto h
ag:
	eP = G
	ad = by
	ae = f
	af = Z
	eQ = 0
a5:
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	gP = *(*int32)(unsafe.Add(a, uint32(af)))
	eR = eP + gO*gP
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eS < 0 {
		eT = eR
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = gQ + eS
a6:
	bE = 4
	gR = *(*int32)(unsafe.Add(a, uint32(ae+bE)))
	gS = *(*int32)(unsafe.Add(a, uint32(af+bE)))
	eU = eT + gR*gS
	eV = *(*int32)(unsafe.Add(a, uint32(ad+bE)))
	if eV < 0 {
		ag = eU
		goto a7
	}
	gT = *(*int32)(unsafe.Add(a, uint32(eU)))
	ag = gT + eV
a7:
	bF = 8
	bG = eQ + 2
	if h&2147483646 != bG {
		eP = ag
		ad = ad + bF
		ae = ae + bF
		af = af + bF
		eQ = bG
		goto a5
	}
	if h&1 == 0 {
		z = ag
		goto i
	}
	eW = ag
	eX = bG
	goto ah
af:
	eB = h & 3
	if uint32(h) < 4 {
		eH = G
		eI = 0
		goto a8
	}
	eC = 0
	eD = G
	aa = eC
	eE = eC
a9:
	ab = f + aa
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = Z + aa
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = 4
	gG = *(*int32)(unsafe.Add(a, uint32(ab+bz)))
	gH = *(*int32)(unsafe.Add(a, uint32(ac+bz)))
	eF = 8
	gI = *(*int32)(unsafe.Add(a, uint32(ab+eF)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ac+eF)))
	eG = 12
	gK = *(*int32)(unsafe.Add(a, uint32(ab+eG)))
	gL = *(*int32)(unsafe.Add(a, uint32(ac+eG)))
	bA = eD + gE*gF + gG*gH + gI*gJ + gK*gL
	bB = eE + bz
	if h&2147483644 != bB {
		eD = bA
		aa = aa + 16
		eE = bB
		goto a9
	}
	if eB == 0 {
		z = bA
		goto i
	}
	eH = bA
	eI = bB
a8:
	eJ = eI << 2
	eK = eH
	bC = Z + eJ
	bD = f + eJ
	eL = eB
ba:
	gM = *(*int32)(unsafe.Add(a, uint32(bD)))
	gN = *(*int32)(unsafe.Add(a, uint32(bC)))
	eM = eK + gM*gN
	eN = 4
	eO = eL + -1
	if eO != 0 {
		eK = eM
		bC = bC + eN
		bD = bD + eN
		eL = eO
		goto ba
	}
	z = eM
	goto i
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, g, a4, fe, ff, a5, h, c, e, d, a6, am, an, a7, fg int32
	var cK, a8, fh, cL, cM, cN, cO, a9, ba, fi, bb, bc, W, bd, s, ao int32
	var fj, fk, cP, cQ, cR, be, j, ap, aq, cS, cT, cU, fl, cV, cW, fm int32
	var cX, bf, fn, H, fo, ar, fp, as, fq, at, fr, bg, I, cY, cZ, c0 int32
	var c1, bh, c2, c3, c4, bi, c5, c6, fs, X, l, bj, ft, fu, bk, bl int32
	var bm, fv, c7, fw, t, c8, au, av, fx, c9, fy, da, db, Y, dc, fz int32
	var fA, bn, fB, bo, dd, u, bp, fC, fD, bq, br, fE, de, df, bs, dg int32
	var fF, bt, fG, J, fH, aw, fI, ax, fJ, ay, fK, bu, K, dh, di, dj int32
	var dk, bv, dl, dm, dn, bw, do, dp, fL, Z, n, bx, fM, fN, by, bz int32
	var bA, fO, dq, fP, v, dr, az, aA, fQ, ds, fR, dt, du, aa, dv, fS int32
	var fT, bB, fU, bC, dw, w, bD, fV, fW, bE, bF, fX, dx, fY, dy, bG int32
	var fZ, L, f0, aB, f1, aC, f2, aD, f3, bH, N, dz, dA, dB, dC, bI int32
	var dD, dE, dF, bJ, dG, dH, f4, ab, o, bK, f5, f6, bL, bM, bN, f7 int32
	var dI, f8, x, dJ, aE, aF, f9, dK, ga, dL, dM, ac, dN, gb, gc, bO int32
	var gd, bP, dO, y, bQ, ge, gf, bR, bS, gg, dP, gh, dQ, bT, gi, O int32
	var gj, aG, gk, aH, gl, aI, gm, bU, P, dR, dS, dT, dU, bV, dV, dW int32
	var dX, bW, dY, dZ, gn, ad, p, bX, gp, gq, bY, bZ, b0, gr, d0, gs int32
	var z, d1, aJ, aK, gt, d2, gu, d3, d4, ae, d5, gv, gw, b1, gx, b2 int32
	var d6, A, b3, gy, gz, b4, b5, i, aL, gA, d7, gB, d8, gC, d9, b6 int32
	var gD, ea, Q, gE, aM, gF, aN, gG, aO, gH, b7, R, eb, ec, ed, ee int32
	var b8, ef, eg, eh, b9, ei, ej, gI, af, ek, el, gJ, gK, S, gL, aP int32
	var gM, aQ, gN, aR, gO, ca, T, em, en, eo, ep, cb, eq, er, es, cc int32
	var et, eu, gP, ag, q, cd, gQ, gR, ce, cf, cg, gS, ev, gT, B, ew int32
	var aS, aT, gU, ex, gV, ey, ez, ah, eA, gW, gX, ch, gY, ci, eB, C int32
	var cj, gZ, g0, ck, cl, g1, aU, g2, aV, g3, eC, aW, g4, cm, U, eD int32
	var eE, eF, eG, cn, eH, eI, eJ, co, eK, eL, g5, ai, r, cp, g6, g7 int32
	var cq, cr, cs, g8, eM, g9, D, eN, aX, aY, ha, eO, hb, eP, eQ, aj int32
	var eR, hc, hd, ct, he, cu, eS, E, cv, hf, hg, cw, cx, eT, hh, hi int32
	var hj, aZ, hk, a0, hl, eU, a1, hm, cy, V, eV, eW, eX, eY, cz, eZ int32
	var e0, e1, cA, e2, e3, hn, ak, e4, ho, e5, k, cB, hp, hq, cC, cD int32
	var cE, hr, e6, hs, F, e7, a2, a3, ht, e8, hu, e9, fa, al, fb, hv int32
	var hw, cF, hx, cG, fc, G, cH, hy, hz, cI, cJ, f int32
	_, _, _, _, _, _, _, _, _, _, _, _ = fn, fv, fG, fO, fZ, f7, gi, gr, gD, gS, g8, hr
	fd = m.G0
	b = fd - 112
	m.G0 = b
	g = l0 + 256
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 == 0 {
		a5 = l0
		goto K
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if fe == 0 {
		goto ao
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	a5 = ff
K:
	h = l0 + 264
	c = l2
	e = l3
	d = a5 + l1
b:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a6 == 37 {
		goto ap
	}
	if a6 != 0 {
		goto aq
	}
	f = d
a:
	m.G0 = b + 112
	return f
ao:
	a5 = a4 + 16
	goto K
H:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if cB == 0 {
		cC = l0
		goto L
	}
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	if hp == 0 {
		goto ar
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cB+20)))
	cC = hq
L:
	cD = 0
	if k == cD {
		goto M
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if k < 0 {
		goto as
	}
	if cE^2147483647 < k {
		goto at
	}
	F = cE + k
au:
	e7 = 256
	a2 = l0 + e7
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		e8 = e7
		goto av
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	e8 = ht
av:
	if F <= e8 {
		goto z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if hu == 0 {
		al = F
		goto aw
	}
	e9 = base.I32_div_s(F, int32(4))
	if e9^2147483647 < F {
		goto ax
	}
	fa = e9
ay:
	al = fa + F
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if a3 == 0 {
		goto az
	}
	if fb == 0 {
		goto aA
	}
	hv = Fn673(m, a3, al)
	a = m.M
	if hv == 0 {
		goto z
	}
	G = -1
c:
	if G < 0 {
		f = cD
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH == 0 {
		cI = l0
		goto N
	}
	hy = *(*int32)(unsafe.Add(a, uint32(h)))
	if hy == 0 {
		goto aB
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cH+20)))
	cI = hz
N:
	cJ = cI + (d - cC)
	if cJ == 0 {
		f = cD
		goto a
	}
	if k == 0 {
		goto aC
	}
	base.MemoryCopy(m, cJ, i, k)
aC:
	c = j + 1
	e = e + 4
	d = cJ + k
	goto b
aD:
	ho = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ho)
	e5 = 1
	c = j + e5
	d = d + e5
	goto b
aE:
	if i&3 == 0 {
		V = i
		goto j
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if hj != 0 {
		goto aF
	}
	e4 = i - i
aG:
	k = e4
	goto H
aH:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hi, 16944056)
	a = m.M
	f = hh
	goto a
aq:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a6)
	eT = 1
	c = c + eT
	d = d + eT
	goto b
ap:
	am = c + 1
aI:
	an = am + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[6]))))
	if fg&4 != 0 {
		am = an
		goto aI
	}
	cK = 0
	if a7 == 46 {
		goto aJ
	}
	bb = a7
	bc = am + 0
	W = cK
O:
	bd = bb
	s = bc + 1
aK:
	ao = bd & 255
	if ao == 0 {
		goto I
	}
	if ao == 37 {
		goto I
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[6]))))
	if fj&3 != 0 {
		goto aL
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bd = fk
	s = s + 1
	goto aK
aJ:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[6]))))
	if fh&4 == 0 {
		bb = a8
		bc = an
		W = cK
		goto O
	}
	cL = a8
	cM = an
	cN = 0
aM:
	cO = cN*10 + base.I32_extend8_s(cL) + -48
	a9 = cM + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[6]))))
	if fi&4 != 0 {
		cL = ba
		cM = a9
		cN = cO
		goto aM
	}
	bb = ba
	bc = a9
	W = cO
	goto O
A:
	if c&3 == 0 {
		U = c
		goto k
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g1 != 0 {
		goto aN
	}
	r = c - c
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if cp == 0 {
		cq = l0
		goto P
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if g6 == 0 {
		goto aP
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	cq = g7
P:
	cr = 0
	if r == cr {
		goto Q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if r < 0 {
		goto aQ
	}
	if cs^2147483647 < r {
		goto aR
	}
	D = cs + r
aS:
	eN = 256
	aX = l0 + eN
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		eO = eN
		goto aT
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	eO = ha
aT:
	if D <= eO {
		goto B
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if hb == 0 {
		aj = D
		goto aU
	}
	eP = base.I32_div_s(D, int32(4))
	if eP^2147483647 < D {
		goto aV
	}
	eQ = eP
aW:
	aj = eQ + D
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aY == 0 {
		goto aX
	}
	if eR == 0 {
		goto aY
	}
	hc = Fn673(m, aY, aj)
	a = m.M
	if hc == 0 {
		goto B
	}
	E = -1
d:
	if E < 0 {
		f = cr
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if cv == 0 {
		cw = l0
		goto R
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if hf == 0 {
		goto aZ
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	cw = hg
R:
	cx = cw + (d - cq)
	if cx == 0 {
		f = cr
		goto a
	}
	if r == 0 {
		goto a0
	}
	base.MemoryCopy(m, cx, c, r)
a0:
	f = cx + r
	goto a
J:
	cS = be & 255
	switch cS + -99 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 14, 15, 17, 19, 20:
		goto A
	case 6:
		goto a3
	case 13:
		goto a4
	case 16:
		goto a5
	case 18:
		goto a6
	case 21:
		goto a7
	default:
	}
	if cS == 37 {
		goto aD
	}
	goto A
I:
	cR = 1
	be = bd
	j = s + -1
	ap = cR
	aq = cR
	goto J
a8:
	switch ao + -108 {
	case 0:
		goto a9
	default:
		goto I
	case 14:
		goto ba
	}
aL:
	goto a8
ba:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch cQ + -100 {
	case 0, 17:
		be = cQ
		j = s
		ap = 0
		aq = 1
		goto J
	default:
		goto A
	}
a9:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch cP + -100 {
	case 0, 17:
		be = cP
		j = s
		ap = 1
		aq = 0
		goto J
	default:
		goto A
	}
a4:
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gB
	d8 = b + 64
	gC = m.G0
	d9 = 16
	b6 = gC - d9
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = d8
	gD = Fn9518(m, b+80, 16850983, d8)
	a = m.M
	m.G0 = b6 + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ea == 88 {
		goto bb
	}
	if ea == 120 {
		goto bc
	}
	Q = b + 80
	if Q&3 == 0 {
		R = Q
		goto l
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if gE != 0 {
		goto bd
	}
	ek = Q - Q
be:
	el = ek + 1
	if el == 0 {
		goto bf
	}
	base.MemoryCopy(m, b+80|2, b+80, el)
bf:
	gJ = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(gJ)
bb:
	gK = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(gK)
bc:
	S = b + 80
	if S&3 == 0 {
		T = S
		goto m
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gL != 0 {
		goto bg
	}
	q = S - S
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd == 0 {
		ce = l0
		goto S
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gQ == 0 {
		goto bi
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	ce = gR
S:
	cf = 0
	if q == cf {
		goto T
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if q < 0 {
		goto bj
	}
	if cg^2147483647 < q {
		goto bk
	}
	B = cg + q
bl:
	ew = 256
	aS = l0 + ew
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		ex = ew
		goto bm
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	ex = gU
bm:
	if B <= ex {
		goto C
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if gV == 0 {
		ah = B
		goto bn
	}
	ey = base.I32_div_s(B, int32(4))
	if ey^2147483647 < B {
		goto bo
	}
	ez = ey
bp:
	ah = ez + B
bn:
	eA = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aT == 0 {
		goto bq
	}
	if eA == 0 {
		goto br
	}
	gW = Fn673(m, aT, ah)
	a = m.M
	if gW == 0 {
		goto C
	}
	C = -1
e:
	if C < 0 {
		f = cf
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if cj == 0 {
		ck = l0
		goto U
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gZ == 0 {
		goto bs
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cj+20)))
	ck = g0
U:
	cl = ck + (d - ce)
	if cl == 0 {
		f = cf
		goto a
	}
	if q == 0 {
		goto bt
	}
	base.MemoryCopy(m, cl, b+80, q)
bt:
	c = j + 1
	e = e + 4
	d = cl + q
	goto b
a5:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if W < 1 {
		goto aE
	}
	aL = 0
bu:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	if gA == 0 {
		k = aL
		goto H
	}
	d7 = aL + 1
	if W != d7 {
		aL = d7
		goto bu
	}
	k = W
	goto H
a7:
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gg
	dP = b + 48
	gh = m.G0
	dQ = 16
	bT = gh - dQ
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = dP
	gi = Fn9518(m, b+80, 16782442, dP)
	a = m.M
	m.G0 = bT + dQ
	O = b + 80
	if O&3 == 0 {
		P = O
		goto n
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if gj != 0 {
		goto bv
	}
	p = O - O
bw:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if bX == 0 {
		bY = l0
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if gp == 0 {
		goto bx
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bX+20)))
	bY = gq
V:
	bZ = 0
	if p == bZ {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if p < 0 {
		goto by
	}
	if b0^2147483647 < p {
		goto bz
	}
	z = b0 + p
bA:
	d1 = 256
	aJ = l0 + d1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		d2 = d1
		goto bB
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	d2 = gt
bB:
	if z <= d2 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if gu == 0 {
		ae = z
		goto bC
	}
	d3 = base.I32_div_s(z, int32(4))
	if d3^2147483647 < z {
		goto bD
	}
	d4 = d3
bE:
	ae = d4 + z
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aK == 0 {
		goto bF
	}
	if d5 == 0 {
		goto bG
	}
	gv = Fn673(m, aK, ae)
	a = m.M
	if gv == 0 {
		goto D
	}
	A = -1
f:
	if A < 0 {
		f = bZ
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 == 0 {
		b4 = l0
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)))
	if gy == 0 {
		goto bH
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b3+20)))
	b4 = gz
X:
	b5 = b4 + (d - bY)
	if b5 == 0 {
		f = bZ
		goto a
	}
	if p == 0 {
		goto bI
	}
	base.MemoryCopy(m, b5, b+80, p)
bI:
	c = j + 1
	e = e + 4
	d = b5 + p
	goto b
a3:
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX
	dx = b + 32
	fY = m.G0
	dy = 16
	bG = fY - dy
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dx
	fZ = Fn9518(m, b+80, 16874213, dx)
	a = m.M
	m.G0 = bG + dy
	L = b + 80
	if L&3 == 0 {
		N = L
		goto o
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f0 != 0 {
		goto bJ
	}
	o = L - L
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK == 0 {
		bL = l0
		goto Y
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5 == 0 {
		goto bL
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	bL = f6
Y:
	bM = 0
	if o == bM {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if o < 0 {
		goto bM
	}
	if bN^2147483647 < o {
		goto bN
	}
	x = bN + o
bO:
	dJ = 256
	aE = l0 + dJ
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		dK = dJ
		goto bP
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	dK = f9
bP:
	if x <= dK {
		goto E
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if ga == 0 {
		ac = x
		goto bQ
	}
	dL = base.I32_div_s(x, int32(4))
	if dL^2147483647 < x {
		goto bR
	}
	dM = dL
bS:
	ac = dM + x
bQ:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aF == 0 {
		goto bT
	}
	if dN == 0 {
		goto bU
	}
	gb = Fn673(m, aF, ac)
	a = m.M
	if gb == 0 {
		goto E
	}
	y = -1
g:
	if y < 0 {
		f = bM
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bQ == 0 {
		bR = l0
		goto aa
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	if ge == 0 {
		goto bV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bQ+20)))
	bR = gf
aa:
	bS = bR + (d - bL)
	if bS == 0 {
		f = bM
		goto a
	}
	if o == 0 {
		goto bW
	}
	base.MemoryCopy(m, bS, b+80, o)
bW:
	c = j + 1
	e = e + 4
	d = bS + o
	goto b
a6:
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	if ap != 0 {
		goto bX
	}
	de = 16783498
bY:
	if aq != 0 {
		goto bZ
	}
	df = 16783605
b0:
	bs = 16
	dg = b + bs
	fF = m.G0
	bt = fF - bs
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = dg
	fG = Fn9518(m, b+80, df, dg)
	a = m.M
	m.G0 = bt + bs
	J = b + 80
	if J&3 == 0 {
		K = J
		goto p
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fH != 0 {
		goto b1
	}
	n = J - J
b2:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx == 0 {
		by = l0
		goto ab
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if fM == 0 {
		goto b3
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	by = fN
ab:
	bz = 0
	if n == bz {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if n < 0 {
		goto b4
	}
	if bA^2147483647 < n {
		goto b5
	}
	v = bA + n
b6:
	dr = 256
	az = l0 + dr
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		ds = dr
		goto b7
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	ds = fQ
b7:
	if v <= ds {
		goto F
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if fR == 0 {
		aa = v
		goto b8
	}
	dt = base.I32_div_s(v, int32(4))
	if dt^2147483647 < v {
		goto b9
	}
	du = dt
ca:
	aa = du + v
b8:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aA == 0 {
		goto cb
	}
	if dv == 0 {
		goto cc
	}
	fS = Fn673(m, aA, aa)
	a = m.M
	if fS == 0 {
		goto F
	}
	w = -1
h:
	if w < 0 {
		f = bz
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD == 0 {
		bE = l0
		goto ad
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if fV == 0 {
		goto cd
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bD+20)))
	bE = fW
ad:
	bF = bE + (d - by)
	if bF == 0 {
		f = bz
		goto a
	}
	if n == 0 {
		goto ce
	}
	base.MemoryCopy(m, bF, b+80, n)
ce:
	c = j + 1
	e = e + 4
	d = bF + n
	goto b
a2:
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl
	if ap != 0 {
		goto cf
	}
	cV = 16919573
cg:
	if aq != 0 {
		goto ch
	}
	cW = 16922572
ci:
	fm = m.G0
	cX = 16
	bf = fm - cX
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = b
	fn = Fn9518(m, b+80, cW, b)
	a = m.M
	m.G0 = bf + cX
	H = b + 80
	if H&3 == 0 {
		I = H
		goto q
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if fo != 0 {
		goto cj
	}
	l = H - H
ck:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj == 0 {
		bk = l0
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if ft == 0 {
		goto cl
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	bk = fu
ae:
	bl = 0
	if l == bl {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l < 0 {
		goto cm
	}
	if bm^2147483647 < l {
		goto cn
	}
	t = bm + l
co:
	c8 = 256
	au = l0 + c8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		c9 = c8
		goto cp
	}
	fx = *(*int32)(unsafe.Add(a, uint32(av+8)))
	c9 = fx
cp:
	if t <= c9 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if fy == 0 {
		Y = t
		goto cq
	}
	da = base.I32_div_s(t, int32(4))
	if da^2147483647 < t {
		goto cr
	}
	db = da
cs:
	Y = db + t
cq:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if av == 0 {
		goto ct
	}
	if dc == 0 {
		goto cu
	}
	fz = Fn673(m, av, Y)
	a = m.M
	if fz == 0 {
		goto G
	}
	u = -1
i:
	if u < 0 {
		f = bl
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp == 0 {
		bq = l0
		goto ag
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if fC == 0 {
		goto cv
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	bq = fD
ag:
	br = bq + (d - bk)
	if br == 0 {
		f = bl
		goto a
	}
	if l == 0 {
		goto cw
	}
	base.MemoryCopy(m, br, b+80, l)
cw:
	c = j + 1
	e = e + 4
	d = br + l
	goto b
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 255 < uint32(cT) {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cT)
	cU = 1
	c = j + cU
	e = e + 4
	d = d + cU
	goto b
cf:
	cV = 16935498
	goto cg
ch:
	cW = cV
	goto ci
r:
	l = X - H
	goto ck
q:
	cY = I + -5
	cZ = I + -4
cx:
	c0 = 4
	c1 = cY + c0
	bh = cZ + c0
	c2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c3 = -2139062144
	if (16843008-c2|c2)&c3 == c3 {
		cY = c1
		cZ = bh
		goto cx
	}
	c4 = c1
	bi = bh
cy:
	c5 = 1
	c6 = c4 + c5
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fs != 0 {
		c4 = c6
		bi = bi + c5
		goto cy
	}
	X = c6
	goto r
cj:
	ar = b + 81
	if ar&3 == 0 {
		I = ar
		goto q
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fp == 0 {
		X = ar
		goto r
	}
	as = b + 82
	if as&3 == 0 {
		I = as
		goto q
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fq == 0 {
		X = as
		goto r
	}
	at = b + 83
	if at&3 == 0 {
		I = at
		goto q
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fr == 0 {
		X = at
		goto r
	}
	bg = b + 84
	if bg&3 != 0 {
		X = bg
		goto r
	}
	I = bg
	goto q
cl:
	bk = bj + 16
	goto ae
af:
	u = 0
	goto i
cm:
	c7 = bm + l
	if -1 < c7 {
		t = c7
		goto co
	}
	fw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, fw, 16883831)
	a = m.M
	u = -1
	goto i
cn:
	fv = Fn4493(m)
	a = m.M
	u = -1
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = t
	goto af
cr:
	db = 0
	goto cs
ct:
	if dc == 0 {
		goto cz
	}
	bn = Fn670(m, 0, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bn
	if bn != 0 {
		goto cA
	}
	u = -1
	goto i
cu:
	fA = Fn816(m, au, Y)
	a = m.M
	if fA == 0 {
		goto G
	}
	u = -1
	goto i
ah:
	base.MemoryCopy(m, dd, l0, int32(256))
	goto G
cz:
	bo = Fn770(m, 0, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bo
	if bo != 0 {
		goto cB
	}
	u = -1
	goto i
cA:
	fB = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	dd = fB
	goto ah
cB:
	dd = bo + 16
	goto ah
cv:
	bq = bp + 16
	goto ag
bX:
	de = 16783727
	goto bY
bZ:
	df = de
	goto b0
s:
	n = Z - J
	goto b2
p:
	dh = K + -5
	di = K + -4
cC:
	dj = 4
	dk = dh + dj
	bv = di + dj
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	dm = -2139062144
	if (16843008-dl|dl)&dm == dm {
		dh = dk
		di = bv
		goto cC
	}
	dn = dk
	bw = bv
cD:
	do = 1
	dp = dn + do
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fL != 0 {
		dn = dp
		bw = bw + do
		goto cD
	}
	Z = dp
	goto s
b1:
	aw = b + 81
	if aw&3 == 0 {
		K = aw
		goto p
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if fI == 0 {
		Z = aw
		goto s
	}
	ax = b + 82
	if ax&3 == 0 {
		K = ax
		goto p
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if fJ == 0 {
		Z = ax
		goto s
	}
	ay = b + 83
	if ay&3 == 0 {
		K = ay
		goto p
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if fK == 0 {
		Z = ay
		goto s
	}
	bu = b + 84
	if bu&3 != 0 {
		Z = bu
		goto s
	}
	K = bu
	goto p
b3:
	by = bx + 16
	goto ab
ac:
	w = 0
	goto h
b4:
	dq = bA + n
	if -1 < dq {
		v = dq
		goto b6
	}
	fP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, fP, 16883831)
	a = m.M
	w = -1
	goto h
b5:
	fO = Fn4493(m)
	a = m.M
	w = -1
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = v
	goto ac
b9:
	du = 0
	goto ca
cb:
	if dv == 0 {
		goto cE
	}
	bB = Fn670(m, 0, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = bB
	if bB != 0 {
		goto cF
	}
	w = -1
	goto h
cc:
	fT = Fn816(m, az, aa)
	a = m.M
	if fT == 0 {
		goto F
	}
	w = -1
	goto h
ai:
	base.MemoryCopy(m, dw, l0, int32(256))
	goto F
cE:
	bC = Fn770(m, 0, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = bC
	if bC != 0 {
		goto cG
	}
	w = -1
	goto h
cF:
	fU = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dw = fU
	goto ai
cG:
	dw = bC + 16
	goto ai
cd:
	bE = bD + 16
	goto ad
t:
	o = ab - L
	goto bK
o:
	dz = N + -5
	dA = N + -4
cH:
	dB = 4
	dC = dz + dB
	bI = dA + dB
	dD = *(*int32)(unsafe.Add(a, uint32(bI)))
	dE = -2139062144
	if (16843008-dD|dD)&dE == dE {
		dz = dC
		dA = bI
		goto cH
	}
	dF = dC
	bJ = bI
cI:
	dG = 1
	dH = dF + dG
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if f4 != 0 {
		dF = dH
		bJ = bJ + dG
		goto cI
	}
	ab = dH
	goto t
bJ:
	aB = b + 81
	if aB&3 == 0 {
		N = aB
		goto o
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if f1 == 0 {
		ab = aB
		goto t
	}
	aC = b + 82
	if aC&3 == 0 {
		N = aC
		goto o
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if f2 == 0 {
		ab = aC
		goto t
	}
	aD = b + 83
	if aD&3 == 0 {
		N = aD
		goto o
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if f3 == 0 {
		ab = aD
		goto t
	}
	bH = b + 84
	if bH&3 != 0 {
		ab = bH
		goto t
	}
	N = bH
	goto o
bL:
	bL = bK + 16
	goto Y
Z:
	y = 0
	goto g
bM:
	dI = bN + o
	if -1 < dI {
		x = dI
		goto bO
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, f8, 16883831)
	a = m.M
	y = -1
	goto g
bN:
	f7 = Fn4493(m)
	a = m.M
	y = -1
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = x
	goto Z
bR:
	dM = 0
	goto bS
bT:
	if dN == 0 {
		goto cJ
	}
	bO = Fn670(m, 0, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO
	if bO != 0 {
		goto cK
	}
	y = -1
	goto g
bU:
	gc = Fn816(m, aE, ac)
	a = m.M
	if gc == 0 {
		goto E
	}
	y = -1
	goto g
aj:
	base.MemoryCopy(m, dO, l0, int32(256))
	goto E
cJ:
	bP = Fn770(m, 0, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP
	if bP != 0 {
		goto cL
	}
	y = -1
	goto g
cK:
	gd = *(*int32)(unsafe.Add(a, uint32(bO+20)))
	dO = gd
	goto aj
cL:
	dO = bP + 16
	goto aj
bV:
	bR = bQ + 16
	goto aa
u:
	p = ad - O
	goto bw
n:
	dR = P + -5
	dS = P + -4
cM:
	dT = 4
	dU = dR + dT
	bV = dS + dT
	dV = *(*int32)(unsafe.Add(a, uint32(bV)))
	dW = -2139062144
	if (16843008-dV|dV)&dW == dW {
		dR = dU
		dS = bV
		goto cM
	}
	dX = dU
	bW = bV
cN:
	dY = 1
	dZ = dX + dY
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gn != 0 {
		dX = dZ
		bW = bW + dY
		goto cN
	}
	ad = dZ
	goto u
bv:
	aG = b + 81
	if aG&3 == 0 {
		P = aG
		goto n
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if gk == 0 {
		ad = aG
		goto u
	}
	aH = b + 82
	if aH&3 == 0 {
		P = aH
		goto n
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if gl == 0 {
		ad = aH
		goto u
	}
	aI = b + 83
	if aI&3 == 0 {
		P = aI
		goto n
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gm == 0 {
		ad = aI
		goto u
	}
	bU = b + 84
	if bU&3 != 0 {
		ad = bU
		goto u
	}
	P = bU
	goto n
bx:
	bY = bX + 16
	goto V
W:
	A = 0
	goto f
by:
	d0 = b0 + p
	if -1 < d0 {
		z = d0
		goto bA
	}
	gs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gs, 16883831)
	a = m.M
	A = -1
	goto f
bz:
	gr = Fn4493(m)
	a = m.M
	A = -1
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = z
	goto W
bD:
	d4 = 0
	goto bE
bF:
	if d5 == 0 {
		goto cO
	}
	b1 = Fn670(m, 0, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1
	if b1 != 0 {
		goto cP
	}
	A = -1
	goto f
bG:
	gw = Fn816(m, aJ, ae)
	a = m.M
	if gw == 0 {
		goto D
	}
	A = -1
	goto f
ak:
	base.MemoryCopy(m, d6, l0, int32(256))
	goto D
cO:
	b2 = Fn770(m, 0, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b2
	if b2 != 0 {
		goto cQ
	}
	A = -1
	goto f
cP:
	gx = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	d6 = gx
	goto ak
cQ:
	d6 = b2 + 16
	goto ak
bH:
	b4 = b3 + 16
	goto X
v:
	ek = af - Q
	goto be
l:
	eb = R + -5
	ec = R + -4
cR:
	ed = 4
	ee = eb + ed
	b8 = ec + ed
	ef = *(*int32)(unsafe.Add(a, uint32(b8)))
	eg = -2139062144
	if (16843008-ef|ef)&eg == eg {
		eb = ee
		ec = b8
		goto cR
	}
	eh = ee
	b9 = b8
cS:
	ei = 1
	ej = eh + ei
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gI != 0 {
		eh = ej
		b9 = b9 + ei
		goto cS
	}
	af = ej
	goto v
bd:
	aM = b + 81
	if aM&3 == 0 {
		R = aM
		goto l
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gF == 0 {
		af = aM
		goto v
	}
	aN = b + 82
	if aN&3 == 0 {
		R = aN
		goto l
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gG == 0 {
		af = aN
		goto v
	}
	aO = b + 83
	if aO&3 == 0 {
		R = aO
		goto l
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if gH == 0 {
		af = aO
		goto v
	}
	b7 = b + 84
	if b7&3 != 0 {
		af = b7
		goto v
	}
	R = b7
	goto l
w:
	q = ag - S
	goto bh
m:
	em = T + -5
	en = T + -4
cT:
	eo = 4
	ep = em + eo
	cb = en + eo
	eq = *(*int32)(unsafe.Add(a, uint32(cb)))
	er = -2139062144
	if (16843008-eq|eq)&er == er {
		em = ep
		en = cb
		goto cT
	}
	es = ep
	cc = cb
cU:
	et = 1
	eu = es + et
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gP != 0 {
		es = eu
		cc = cc + et
		goto cU
	}
	ag = eu
	goto w
bg:
	aP = b + 81
	if aP&3 == 0 {
		T = aP
		goto m
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gM == 0 {
		ag = aP
		goto w
	}
	aQ = b + 82
	if aQ&3 == 0 {
		T = aQ
		goto m
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if gN == 0 {
		ag = aQ
		goto w
	}
	aR = b + 83
	if aR&3 == 0 {
		T = aR
		goto m
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gO == 0 {
		ag = aR
		goto w
	}
	ca = b + 84
	if ca&3 != 0 {
		ag = ca
		goto w
	}
	T = ca
	goto m
bi:
	ce = cd + 16
	goto S
T:
	C = 0
	goto e
bj:
	ev = cg + q
	if -1 < ev {
		B = ev
		goto bl
	}
	gT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gT, 16883831)
	a = m.M
	C = -1
	goto e
bk:
	gS = Fn4493(m)
	a = m.M
	C = -1
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = B
	goto T
bo:
	ez = 0
	goto bp
bq:
	if eA == 0 {
		goto cV
	}
	ch = Fn670(m, 0, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS))) = ch
	if ch != 0 {
		goto cW
	}
	C = -1
	goto e
br:
	gX = Fn816(m, aS, ah)
	a = m.M
	if gX == 0 {
		goto C
	}
	C = -1
	goto e
al:
	base.MemoryCopy(m, eB, l0, int32(256))
	goto C
cV:
	ci = Fn770(m, 0, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS))) = ci
	if ci != 0 {
		goto cX
	}
	C = -1
	goto e
cW:
	gY = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	eB = gY
	goto al
cX:
	eB = ci + 16
	goto al
bs:
	ck = cj + 16
	goto U
x:
	r = ai - c
	goto aO
k:
	eD = U + -5
	eE = U + -4
cY:
	eF = 4
	eG = eD + eF
	cn = eE + eF
	eH = *(*int32)(unsafe.Add(a, uint32(cn)))
	eI = -2139062144
	if (16843008-eH|eH)&eI == eI {
		eD = eG
		eE = cn
		goto cY
	}
	eJ = eG
	co = cn
cZ:
	eK = 1
	eL = eJ + eK
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if g5 != 0 {
		eJ = eL
		co = co + eK
		goto cZ
	}
	ai = eL
	goto x
aN:
	aU = c + 1
	if aU&3 == 0 {
		U = aU
		goto k
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if g2 == 0 {
		ai = aU
		goto x
	}
	aV = c + 2
	if aV&3 == 0 {
		U = aV
		goto k
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if g3 == 0 {
		ai = aV
		goto x
	}
	eC = 3
	aW = c + eC
	if aW&eC == 0 {
		U = aW
		goto k
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if g4 == 0 {
		ai = aW
		goto x
	}
	cm = c + 4
	if cm&3 != 0 {
		ai = cm
		goto x
	}
	U = cm
	goto k
aP:
	cq = cp + 16
	goto P
Q:
	E = 0
	goto d
aQ:
	eM = cs + r
	if -1 < eM {
		D = eM
		goto aS
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, g9, 16883831)
	a = m.M
	E = -1
	goto d
aR:
	g8 = Fn4493(m)
	a = m.M
	E = -1
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = D
	goto Q
aV:
	eQ = 0
	goto aW
aX:
	if eR == 0 {
		goto c0
	}
	ct = Fn670(m, 0, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = ct
	if ct != 0 {
		goto c1
	}
	E = -1
	goto d
aY:
	hd = Fn816(m, aX, aj)
	a = m.M
	if hd == 0 {
		goto B
	}
	E = -1
	goto d
am:
	base.MemoryCopy(m, eS, l0, int32(256))
	goto B
c0:
	cu = Fn770(m, 0, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = cu
	if cu != 0 {
		goto c2
	}
	E = -1
	goto d
c1:
	he = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	eS = he
	goto am
c2:
	eS = cu + 16
	goto am
aZ:
	cw = cv + 16
	goto R
y:
	e4 = ak - i
	goto aG
j:
	eV = V + -5
	eW = V + -4
c3:
	eX = 4
	eY = eV + eX
	cz = eW + eX
	eZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	e0 = -2139062144
	if (16843008-eZ|eZ)&e0 == e0 {
		eV = eY
		eW = cz
		goto c3
	}
	e1 = eY
	cA = cz
c4:
	e2 = 1
	e3 = e1 + e2
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if hn != 0 {
		e1 = e3
		cA = cA + e2
		goto c4
	}
	ak = e3
	goto y
aF:
	aZ = i + 1
	if aZ&3 == 0 {
		V = aZ
		goto j
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if hk == 0 {
		ak = aZ
		goto y
	}
	a0 = i + 2
	if a0&3 == 0 {
		V = a0
		goto j
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hl == 0 {
		ak = a0
		goto y
	}
	eU = 3
	a1 = i + eU
	if a1&eU == 0 {
		V = a1
		goto j
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if hm == 0 {
		ak = a1
		goto y
	}
	cy = i + 4
	if cy&3 != 0 {
		ak = cy
		goto y
	}
	V = cy
	goto j
ar:
	cC = cB + 16
	goto L
M:
	G = 0
	goto c
as:
	e6 = cE + k
	if -1 < e6 {
		F = e6
		goto au
	}
	hs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, hs, 16883831)
	a = m.M
	G = -1
	goto c
at:
	hr = Fn4493(m)
	a = m.M
	G = -1
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = F
	goto M
ax:
	fa = 0
	goto ay
az:
	if fb == 0 {
		goto c5
	}
	cF = Fn670(m, 0, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2))) = cF
	if cF != 0 {
		goto c6
	}
	G = -1
	goto c
aA:
	hw = Fn816(m, a2, al)
	a = m.M
	if hw == 0 {
		goto z
	}
	G = -1
	goto c
an:
	base.MemoryCopy(m, fc, l0, int32(256))
	goto z
c5:
	cG = Fn770(m, 0, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2))) = cG
	if cG != 0 {
		goto c7
	}
	G = -1
	goto c
c6:
	hx = *(*int32)(unsafe.Add(a, uint32(cF+20)))
	fc = hx
	goto an
c7:
	fc = cG + 16
	goto an
aB:
	cI = cH + 16
	goto N
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dT, B, dU, aV, N, bF, aW, aX, dV, aY, aZ, dW, t, dX, dY, dZ int32
	var al, d0, bG, bH, bI, bJ, d1, a0, a1, bK, d2, am, bL, bM, d3, bN int32
	var an, bO, bP, a2, d4, bQ, d5, bR, bS, a3, q, bT, C, k, ao, bU int32
	var T, U, O, ap, bV, bW, V, bX, aq, ar, d6, d7, bY, l, bZ, b0 int32
	var b1, d8, b2, b3, b4, b5, b6, a4, b7, d9, b8, ea, b, a5, b9, a6 int32
	var D, u, eb, ec, W, ed, ee, a7, a8, ca, ef, cb, eg, as, at, au int32
	var cc, y, eh, ei, ej, ek, el, E, cd, em, ce, X, a9, e, en, eo int32
	var ep, cf, eq, cg, ba, er, es, bb, av, ch, ci, cj, bc, P, et, eu int32
	var z, ev, ew, ex, ey, ez, F, ck, eA, cl, Y, bd, f, eB, eC, eD int32
	var cm, eE, cn, be, eF, eG, bf, aw, co, cp, Q, eH, eI, cq, bg, cr int32
	var ax, ay, eJ, eK, cs, ct, cu, cv, eL, cw, bh, eM, eN, eO, cx, cy int32
	var Z, cz, az, aA, eP, eQ, cA, n, cB, cC, cD, eR, cE, cF, cG, cH int32
	var cI, bi, cJ, eS, cK, eT, c, aB, aa, ab, bj, aC, cL, eU, aD, v int32
	var eV, eW, eX, eY, eZ, G, cM, e0, cN, ac, bk, g, e1, e2, e3, cO int32
	var e4, cP, bl, e5, e6, bm, aE, cQ, cR, bn, aF, cS, cT, aG, aH, cU int32
	var e7, cV, e8, aI, cW, cX, ad, cY, aJ, aK, e9, fa, cZ, o, c0, c1 int32
	var c2, fb, c3, c4, c5, c6, c7, bo, c8, fc, c9, fd, d, da, ae, af int32
	var bp, aL, db, aM, w, fe, ff, fg, fh, fi, H, dc, fj, dd, ag, bq int32
	var h, fk, fl, fm, de, fn, df, br, fo, fp, bs, aN, dg, dh, di, r int32
	var fq, dj, fr, fs, ft, fu, fv, fw, I, dk, fx, dl, ah, bt, J, R int32
	var s, fy, fz, fA, fB, fC, K, dm, fD, dn, ai, bu, i, fE, fF, do int32
	var fG, dp, bv, fH, fI, bw, aO, dq, bx, dr, fJ, ds, aP, dt, fK, fL int32
	var du, by, dv, aQ, aR, fM, fN, dw, dx, dy, dz, dA, dB, aj, S, A int32
	var fO, fP, fQ, fR, fS, L, dC, fT, dD, ak, bz, j, fU, fV, fW, dE int32
	var fX, dF, bA, fY, fZ, bB, aS, dG, dH, bC, f0, f1, dI, bD, dJ, aT int32
	var aU, f2, f3, dK, dL, dM, dN, bE, dO, dP, p, dQ, dR, dS, x int32
	dT = m.G0
	B = dT - 64
	m.G0 = B
	if l3 == 0 {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aV = dU + l2
F:
	N = 0
	bF = Fn4625(m, l1, l2, N, l3, 19576044, N, 2, N, N, B+12)
	a = m.M
	if bF == N {
		x = N
		goto c
	}
	aW = bF
	aX = aV
ao:
	if aX != 0 {
		goto ap
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bU = dV
	T = l0 + 16
	U = -1
	O = 2147483647
aq:
	ap = 0
	bV = 11
	if uint32(U) < uint32(bV) {
		goto ar
	}
	bW = bV
as:
	V = bW + 1
	if -1 < V {
		goto at
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	b = 0
G:
	if b == 0 {
		x = ap
		goto c
	}
	a5 = bU + -1
	if U != 0 {
		goto au
	}
	bc = a5
av:
	if 0 <= bc {
		goto aw
	}
	Q = O
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Q
	if b == 0 {
		goto ax
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+87))))
	if eI&2 != 0 {
		goto ay
	}
ax:
	Fn4503(m, 16937432, 3269)
	a = m.M
	cu = -1
az:
	if cu < 0 {
		goto d
	}
	x = b
c:
	m.G0 = B + 64
	return x
an:
	if l1 == 0 {
		aV = l2
		goto F
	}
	if 3 <= uint32(l2) {
		aV = l2
		goto F
	}
	aW = l1
	aX = l2
	goto ao
d:
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dR {
		x = ap
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	if dS != 0 {
		x = ap
		goto c
	}
	Fn2323(m, b)
	a = m.M
	x = ap
	goto c
H:
	Fn2323(m, dQ)
	a = m.M
	goto d
aA:
	cv = 0
	eL = Fn524(m, a3, B+20, cv)
	a = m.M
	if eL != 0 {
		x = cv
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+28))
	switch bh {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aI = 0
	cW = 11
	if uint32(q) < uint32(cW) {
		goto aD
	}
	cX = cW
aE:
	ad = cX + 1
	if -1 < ad {
		goto aF
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
I:
	if d == 0 {
		p = aI
		goto a
	}
	if q != 0 {
		goto aG
	}
	r = ao
aH:
	fq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fq != 19575216 {
		goto aI
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj + 1
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = l0
	dt = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = dt
	if d == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+87))))
	if fL&2 != 0 {
		goto aM
	}
aL:
	Fn4503(m, 16937432, 3269)
	a = m.M
	dy = -1
aN:
	if dy < 0 {
		goto b
	}
	p = d
a:
	Fn519(m, B+20)
	a = m.M
	x = p
	goto c
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aY != 0 {
		goto aO
	}
	aZ = 19619644
aP:
	dW = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	t = Fn509(m, dW)
	a = m.M
	if t == 0 {
		goto aQ
	}
	if t != 0 {
		goto aR
	}
	Fn4503(m, 16937622, 714)
	a = m.M
J:
	bN = -1
aS:
	an = bN
K:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto L
	}
	Fn2323(m, t)
	a = m.M
L:
	if an != -1 {
		a3 = aZ
		q = an
		goto aT
	}
aQ:
	a2 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bQ == a2 {
		bR = a2
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = d5
aU:
	if bR != 0 {
		x = a2
		goto c
	}
	bS = aZ
aV:
	a3 = bS
	q = -1
aT:
	bT = 2147483647
	if uint32(q) < uint32(bT) {
		goto aW
	}
	C = bT
aX:
	k = l0 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a3 != 19619644 {
		goto aA
	}
	bU = ao
	T = k
	U = q
	O = C
	goto aq
aO:
	if aX == 1 {
		bS = aY
		goto aV
	}
	aZ = aY
	goto aP
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+87))))
	if dY&1 == 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dZ, 16928100)
		a = m.M
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(al)) {
		d0 = *(*int32)(unsafe.Add(a, uint32(t+12)))
		an = d0 * (1 - al&3)
		goto K
	}
	bG = 3
	bH = int32(uint32(al) >> (uint(bG) % 32))
	bI = al & bG
	bJ = bH<<2 + t
	d1 = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	a0 = d1
	a1 = bJ + 4
	bK = bH + -1
aY:
	if 3 < uint32(a0) {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	am = d2 | a0<<30
	bL = bK + -1
	if 0 < bL {
		a0 = am
		a1 = a1 + -4
		bK = bL
		goto aY
	}
	if am < 0 {
		goto aZ
	}
	an = am * (1 - bI)
	goto K
o:
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d3, 16800745)
	a = m.M
	goto J
aZ:
	if uint32(bI) < 2 {
		goto o
	}
	bM = -2147483648
	if am == bM {
		bN = bM
		goto aS
	}
	goto o
aW:
	C = q
	goto aX
ar:
	bW = U
	goto as
at:
	bX = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	if ar == bX {
		goto a0
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9]))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10]))) = d7 + -1
	Fn2386(m, ar)
	a = m.M
	l = ar
a1:
	if V != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
a3:
	b3 = *(*int32)(unsafe.Add(a, _consts[8]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+3836)))
	b5 = b4 + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	a4 = l + -8
	*(*int32)(unsafe.Add(a, uint32(b6))) = a4
	b7 = l + -4
	d9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 | d9&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = V
	*(*int32)(unsafe.Add(a, uint32(l+8))) = V
	b8 = b3 + 3824
	ea = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ea + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = b4
	*(*int32)(unsafe.Add(a, uint32(b5))) = a4
	b = l
	goto G
M:
	b = b2
	goto G
a0:
	bY = Fn4588(m, 19608672)
	a = m.M
	if bY == 0 {
		b2 = bX
		goto M
	}
	l = bY
	goto a1
a2:
	bZ = Fn2580(m, V, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bZ
	if bZ != 0 {
		goto a3
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto N
	}
	Fn2323(m, l)
	a = m.M
N:
	d8 = Fn4493(m)
	a = m.M
	b2 = d8
	goto M
au:
	b9 = l0 + 16
	a6 = a5
	D = 0
a4:
	if a6 < 0 {
		Q = D
		goto f
	}
	u = a6
a5:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b9+u))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[6]))))
	if ec&8 != 0 {
		goto a6
	}
	if u != 0 {
		goto a7
	}
	a8 = u
a8:
	ca = -1
	if a5 != u {
		as = ca
		at = a8
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ef != 19575216 {
		as = ca
		at = a8
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
a9:
	eg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = l0
	Q = D + 1
	goto f
ba:
	bc = as
	goto av
p:
	au = b9 + at
	cc = u - at
	y = cc + 1
	if -1 < y {
		goto bb
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ei, 16883995)
	a = m.M
	e = eh
g:
	if e == 0 {
		goto d
	}
	if 11 < uint32(D) {
		goto bc
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(en+D<<2))) = e
q:
	cj = D + 1
	if cj != O {
		a6 = as
		D = cj
		goto a4
	}
	goto ba
a7:
	W = u
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+W))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed<<2)+uint32(_consts[6]))))
	if ee&8 != 0 {
		goto be
	}
	a7 = W + -1
	if a7 == 0 {
		a8 = a7
		goto a8
	}
	W = a7
	goto bd
a6:
	if 0 < u {
		u = u + -1
		goto a5
	}
	Q = D
	goto f
be:
	as = W + -1
	at = W
	goto p
bb:
	if au == 0 {
		goto bf
	}
	if y == 1 {
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
		e = ej*24 + 19690980
		goto g
	}
bf:
	if y == 0 {
		e = 19690960
		goto g
	}
	if !(uint32(y) < 2147483631) {
		ek = 0
		el = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, el, 16905618)
		a = m.M
		e = ek
		goto g
	}
	E = Fn2589(m, cc+18)
	a = m.M
	if E == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19575216
	cd = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < cd {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = cd + 1
bh:
	Fn2386(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+8))) = y
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(E+y+16))) = uint8(em)
	X = E
bi:
	if au == 0 {
		a9 = X
		goto r
	}
	if y == 0 {
		a9 = X
		goto r
	}
	base.MemoryCopy(m, X+16, au, y)
	e = X
	goto g
r:
	e = a9
	goto g
bg:
	ce = Fn4493(m)
	a = m.M
	if ce != 0 {
		X = ce
		goto bi
	}
	a9 = 0
	goto r
bc:
	if e == 0 {
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+84)))
	if ep&33554432 == 0 {
		goto O
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cf + 1
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cg = b + 8
	ba = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eq <= ba {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ba + 1
	er = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(er+ba<<2))) = e
	bb = 0
P:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb == 0 {
		goto bl
	}
	if 1073741823 < av {
		goto d
	}
	ch = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto d
	}
	dQ = e
	goto H
O:
	Fn4503(m, 16937432, 569)
	a = m.M
	bb = -1
	goto P
bk:
	es = Fn1700(m, b, e)
	a = m.M
	bb = es
	goto P
bl:
	if 1073741823 < av {
		goto q
	}
	ci = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
	goto q
aw:
	P = bc
bm:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16+P))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[6]))))
	if eu&8 == 0 {
		goto bn
	}
	if 0 < P {
		P = P + -1
		goto bm
	}
	Q = O
	goto f
bn:
	z = P + 1
	if -1 < z {
		goto bo
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ew, 16883995)
	a = m.M
	f = ev
h:
	if f == 0 {
		goto d
	}
	if 11 < uint32(U) {
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eB+O<<2))) = f
s:
	Q = O + 1
	goto f
bo:
	if T == 0 {
		goto bq
	}
	if z == 1 {
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		f = ex*24 + 19690980
		goto h
	}
bq:
	if z == 0 {
		f = 19690960
		goto h
	}
	if !(uint32(z) < 2147483631) {
		ey = 0
		ez = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, ez, 16905618)
		a = m.M
		f = ey
		goto h
	}
	F = Fn2589(m, P+18)
	a = m.M
	if F == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19575216
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ck {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ck + 1
bs:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = z
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(F+z+16))) = uint8(eA)
	Y = F
bt:
	if T == 0 {
		bd = Y
		goto t
	}
	if z == 0 {
		bd = Y
		goto t
	}
	base.MemoryCopy(m, Y+16, T, z)
	f = Y
	goto h
t:
	f = bd
	goto h
br:
	cl = Fn4493(m)
	a = m.M
	if cl != 0 {
		Y = cl
		goto bt
	}
	bd = 0
	goto t
bp:
	if f == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+84)))
	if eD&33554432 == 0 {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
bu:
	eE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cn = b + 8
	be = *(*int32)(unsafe.Add(a, uint32(cn)))
	if eE <= be {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = be + 1
	eF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eF+be<<2))) = f
	bf = 0
R:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		goto bw
	}
	if 1073741823 < aw {
		goto d
	}
	co = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co == 0 {
		dQ = f
		goto H
	}
	goto d
Q:
	Fn4503(m, 16937432, 569)
	a = m.M
	bf = -1
	goto R
bv:
	eG = Fn1700(m, b, f)
	a = m.M
	bf = eG
	goto R
bw:
	if 1073741823 < aw {
		goto s
	}
	cp = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
	goto s
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cq < 2 {
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cr = bg + cq<<2 + -4
	if uint32(cr) <= uint32(bg) {
		goto S
	}
	ax = bg
	ay = cr
bx:
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = eK
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	cs = ax + 4
	ct = ay + -4
	if uint32(cs) < uint32(ct) {
		ax = cs
		ay = ct
		goto bx
	}
S:
	cu = 0
	goto az
e:
	bE = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		p = bE
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		p = bE
		goto a
	}
	Fn2323(m, c)
	a = m.M
	p = bE
	goto a
T:
	Fn2323(m, dN)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bC
	if c == 0 {
		goto by
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+87))))
	if f1&2 != 0 {
		goto bz
	}
by:
	Fn4503(m, 16937432, 3269)
	a = m.M
	dM = -1
bA:
	if dM < 0 {
		goto e
	}
	p = c
	goto a
v:
	if aj < -1 {
		bC = S
		goto u
	}
	A = aj + 1
	if -1 < A {
		goto bB
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, fP, 16883995)
	a = m.M
	j = fO
i:
	if j == 0 {
		goto e
	}
	if 11 < S {
		goto bC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fU+S<<2))) = j
w:
	bC = S + 1
	goto u
aC:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = 11
	if uint32(q) < uint32(cx) {
		goto bD
	}
	cy = cx
bE:
	Z = cy + 1
	if -1 < Z {
		goto bF
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
U:
	if c != 0 {
		goto bG
	}
	p = 0
	goto a
aB:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, eN, 16837753)
	a = m.M
	p = eM
	goto a
bG:
	aB = ao + -1
	if aB < 0 {
		cU = aB
		goto V
	}
	if q == 0 {
		aG = aB
		aH = C
		goto x
	}
	aa = aB
	ab = 0
bH:
	bj = l0
	aC = 0
bI:
	cL = bj + aa
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cL+16))))
	if eU != eO&255 {
		goto bJ
	}
	aD = cL + 17
	v = 0 - aC
	if -1 < v {
		goto bK
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eW, 16883995)
	a = m.M
	g = eV
j:
	if g == 0 {
		goto e
	}
	if 11 < uint32(ab) {
		goto bL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e1+ab<<2))) = g
y:
	bn = ab + 1
	aF = aa + aC
	if aF <= 0 {
		goto bM
	}
	if bn == C {
		goto bN
	}
	aa = aF + -1
	ab = bn
	goto bH
bD:
	cy = q
	goto bE
bF:
	cz = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	if aA == cz {
		goto bO
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10]))) = eQ + -1
	Fn2386(m, aA)
	a = m.M
	n = aA
bP:
	if Z != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
bR:
	cF = *(*int32)(unsafe.Add(a, _consts[8]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+3836)))
	cH = cG + 4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bi = n + -8
	*(*int32)(unsafe.Add(a, uint32(cI))) = bi
	cJ = n + -4
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI | eS&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(n+8))) = Z
	cK = cF + 3824
	eT = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG
	*(*int32)(unsafe.Add(a, uint32(cH))) = bi
	c = n
	goto U
W:
	c = cE
	goto U
bO:
	cA = Fn4588(m, 19608672)
	a = m.M
	if cA == 0 {
		cE = cz
		goto W
	}
	n = cA
	goto bP
bQ:
	cB = Fn2580(m, Z, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cB
	if cB != 0 {
		goto bR
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto X
	}
	Fn2323(m, n)
	a = m.M
X:
	eR = Fn4493(m)
	a = m.M
	cE = eR
	goto W
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e7 != 19575216 {
		aj = cU
		S = 0
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
bS:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = l0
	bC = 1
	goto u
x:
	if aH != 0 {
		aj = aG
		S = aH
		goto v
	}
	cU = aG
	goto V
bN:
	aG = aF + -1
	aH = C
	goto x
bT:
	aG = aa
	aH = ab
	goto x
bJ:
	cS = -1
	cT = aC + cS
	if 0 < aa+cT+1 {
		bj = bj + cS
		aC = cT
		goto bI
	}
	goto bT
bK:
	if aD == 0 {
		goto bU
	}
	if v == 1 {
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
		g = eX*24 + 19690980
		goto j
	}
bU:
	if v == 0 {
		g = 19690960
		goto j
	}
	if !(uint32(v) < 2147483631) {
		eY = 0
		eZ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, eZ, 16905618)
		a = m.M
		g = eY
		goto j
	}
	G = Fn2589(m, v+17)
	a = m.M
	if G == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19575216
	cM = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < cM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = cM + 1
bW:
	Fn2386(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = v
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+v+16))) = uint8(e0)
	ac = G
bX:
	if aD == 0 {
		bk = ac
		goto z
	}
	if v == 0 {
		bk = ac
		goto z
	}
	base.MemoryCopy(m, ac+16, aD, v)
	g = ac
	goto j
z:
	g = bk
	goto j
bV:
	cN = Fn4493(m)
	a = m.M
	if cN != 0 {
		ac = cN
		goto bX
	}
	bk = 0
	goto z
bL:
	if g == 0 {
		goto Y
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+84)))
	if e3&33554432 == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cO + 1
bY:
	e4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cP = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(cP)))
	if e4 <= bl {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = bl + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e5+bl<<2))) = g
	bm = 0
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bm == 0 {
		goto b0
	}
	if 1073741823 < aE {
		goto e
	}
	cQ = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		goto e
	}
	dN = g
	goto T
Y:
	Fn4503(m, 16937432, 569)
	a = m.M
	bm = -1
	goto Z
bZ:
	e6 = Fn1700(m, c, g)
	a = m.M
	bm = e6
	goto Z
b0:
	if 1073741823 < aE {
		goto y
	}
	cR = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
	goto y
bM:
	aj = aF + -1
	S = bn
	goto v
aD:
	cX = q
	goto aE
aF:
	cY = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	if aK == cY {
		goto b1
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9]))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10]))) = fa + -1
	Fn2386(m, aK)
	a = m.M
	o = aK
b2:
	if ad != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
b4:
	c4 = *(*int32)(unsafe.Add(a, _consts[8]))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+3836)))
	c6 = c5 + 4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bo = o + -8
	*(*int32)(unsafe.Add(a, uint32(c7))) = bo
	c8 = o + -4
	fc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 | fc&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ad
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ad
	c9 = c4 + 3824
	fd = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = c5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bo
	d = o
	goto I
aa:
	d = c3
	goto I
b1:
	cZ = Fn4588(m, 19608672)
	a = m.M
	if cZ == 0 {
		c3 = cY
		goto aa
	}
	o = cZ
	goto b2
b3:
	c0 = Fn2580(m, ad, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c0
	if c0 != 0 {
		goto b4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto ab
	}
	Fn2323(m, o)
	a = m.M
ab:
	fb = Fn4493(m)
	a = m.M
	c3 = fb
	goto aa
b:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		p = aI
		goto a
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		p = aI
		goto a
	}
	Fn2323(m, d)
	a = m.M
	p = aI
	goto a
ac:
	Fn2323(m, dz)
	a = m.M
	goto b
n:
	dt = aP + 1
	goto aK
b5:
	if 1073741823 < aO {
		aP = R
		goto n
	}
	ds = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		aP = R
		goto n
	}
	Fn2323(m, i)
	a = m.M
	aP = R
	goto n
ad:
	fJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fJ+bx<<2))) = dr
	aP = bx
	goto n
ae:
	if -1 < s {
		goto b6
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, fz, 16883995)
	a = m.M
	i = fy
k:
	if i == 0 {
		goto b
	}
	if uint32(R) <= 11 {
		bx = R
		dr = i
		goto ad
	}
	if i == 0 {
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+84)))
	if fF&33554432 == 0 {
		goto af
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = do + 1
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dp = d + 8
	bv = *(*int32)(unsafe.Add(a, uint32(dp)))
	if fG <= bv {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = bv + 1
	fH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fH+bv<<2))) = i
	bw = 0
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw == 0 {
		goto b5
	}
	if 1073741823 < aO {
		goto b
	}
	dq = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		dz = i
		goto ac
	}
	goto b
aG:
	da = 0
	ae = ao
	af = da
	bp = da
b9:
	aL = Fn796(m, k, ae, cw, bh, -1, 2)
	a = m.M
	if aL < 0 {
		goto ca
	}
	db = aL + bh
	aM = k + db
	w = ae - db
	if -1 < w {
		goto cb
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ff, 16883995)
	a = m.M
	h = fe
l:
	if h == 0 {
		goto b
	}
	if 11 < uint32(af) {
		goto cc
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fk+bp))) = h
A:
	di = af + 1
	if C != di {
		ae = aL
		af = di
		bp = bp + 4
		goto b9
	}
	R = C
	s = aL
	goto ae
ca:
	if af != 0 {
		R = af
		s = ae
		goto ae
	}
	r = ae
	goto aH
cb:
	if aM == 0 {
		goto cd
	}
	if w == 1 {
		fg = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
		h = fg*24 + 19690980
		goto l
	}
cd:
	if w == 0 {
		h = 19690960
		goto l
	}
	if !(uint32(w) < 2147483631) {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, fi, 16905618)
		a = m.M
		h = fh
		goto l
	}
	H = Fn2589(m, w+17)
	a = m.M
	if H == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19575216
	dc = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < dc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = dc + 1
cf:
	Fn2386(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = w
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(H+w+16))) = uint8(fj)
	ag = H
cg:
	if aM == 0 {
		bq = ag
		goto B
	}
	if w == 0 {
		bq = ag
		goto B
	}
	base.MemoryCopy(m, ag+16, aM, w)
	h = ag
	goto l
B:
	h = bq
	goto l
ce:
	dd = Fn4493(m)
	a = m.M
	if dd != 0 {
		ag = dd
		goto cg
	}
	bq = 0
	goto B
cc:
	if h == 0 {
		goto ah
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+84)))
	if fm&33554432 == 0 {
		goto ah
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = de + 1
ch:
	fn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	df = d + 8
	br = *(*int32)(unsafe.Add(a, uint32(df)))
	if fn <= br {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = br + 1
	fo = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fo+br<<2))) = h
	bs = 0
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bs == 0 {
		goto cj
	}
	if 1073741823 < aN {
		goto b
	}
	dg = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto b
	}
	dz = h
	goto ac
ah:
	Fn4503(m, 16937432, 569)
	a = m.M
	bs = -1
	goto ai
ci:
	fp = Fn1700(m, d, h)
	a = m.M
	bs = fp
	goto ai
cj:
	if 1073741823 < aN {
		goto A
	}
	dh = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto A
	}
	Fn2323(m, h)
	a = m.M
	goto A
aI:
	if -1 < r {
		goto ck
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ft, 16883995)
	a = m.M
	J = fs
m:
	if J == 0 {
		goto b
	}
	bx = 0
	dr = J
	goto ad
ck:
	if k == 0 {
		goto cl
	}
	if r == 1 {
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		J = fu*24 + 19690980
		goto m
	}
cl:
	if r == 0 {
		J = 19690960
		goto m
	}
	if !(uint32(r) < 2147483631) {
		fv = 0
		fw = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, fw, 16905618)
		a = m.M
		J = fv
		goto m
	}
	I = Fn2589(m, r+17)
	a = m.M
	if I == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19575216
	dk = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < dk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = dk + 1
cn:
	Fn2386(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = r
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(I+r+16))) = uint8(fx)
	ah = I
co:
	if k == 0 {
		bt = ah
		goto C
	}
	if r == 0 {
		bt = ah
		goto C
	}
	base.MemoryCopy(m, ah+16, k, r)
	J = ah
	goto m
C:
	J = bt
	goto m
cm:
	dl = Fn4493(m)
	a = m.M
	if dl != 0 {
		ah = dl
		goto co
	}
	bt = 0
	goto C
b6:
	if k == 0 {
		goto cp
	}
	if s == 1 {
		fA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		i = fA*24 + 19690980
		goto k
	}
cp:
	if s == 0 {
		i = 19690960
		goto k
	}
	if !(uint32(s) < 2147483631) {
		fB = 0
		fC = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, fC, 16905618)
		a = m.M
		i = fB
		goto k
	}
	K = Fn2589(m, s+17)
	a = m.M
	if K == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 19575216
	dm = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < dm {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = dm + 1
cr:
	Fn2386(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(K+8))) = s
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(K+s+16))) = uint8(fD)
	ai = K
cs:
	if k == 0 {
		bu = ai
		goto D
	}
	if s == 0 {
		bu = ai
		goto D
	}
	base.MemoryCopy(m, ai+16, k, s)
	i = ai
	goto k
D:
	i = bu
	goto k
cq:
	dn = Fn4493(m)
	a = m.M
	if dn != 0 {
		ai = dn
		goto cs
	}
	bu = 0
	goto D
af:
	Fn4503(m, 16937432, 569)
	a = m.M
	bw = -1
	goto ag
b8:
	fI = Fn1700(m, d, i)
	a = m.M
	bw = fI
	goto ag
aM:
	du = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if du < 2 {
		goto aj
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dv = by + du<<2 + -4
	if uint32(dv) <= uint32(by) {
		goto aj
	}
	aQ = by
	aR = dv
ct:
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fN
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	dw = aQ + 4
	dx = aR + -4
	if uint32(dw) < uint32(dx) {
		aQ = dw
		aR = dx
		goto ct
	}
aj:
	dy = 0
	goto aN
bB:
	if k == 0 {
		goto cu
	}
	if A == 1 {
		fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		j = fQ*24 + 19690980
		goto i
	}
cu:
	if A == 0 {
		j = 19690960
		goto i
	}
	if !(uint32(A) < 2147483631) {
		fR = 0
		fS = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, fS, 16905618)
		a = m.M
		j = fR
		goto i
	}
	L = Fn2589(m, aj+18)
	a = m.M
	if L == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 19575216
	dC = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < dC {
		goto cw
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = dC + 1
cw:
	Fn2386(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = A
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(L+A+16))) = uint8(fT)
	ak = L
cx:
	if k == 0 {
		bz = ak
		goto E
	}
	if A == 0 {
		bz = ak
		goto E
	}
	base.MemoryCopy(m, ak+16, k, A)
	j = ak
	goto i
E:
	j = bz
	goto i
cv:
	dD = Fn4493(m)
	a = m.M
	if dD != 0 {
		ak = dD
		goto cx
	}
	bz = 0
	goto E
bC:
	if j == 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+84)))
	if fW&33554432 == 0 {
		goto ak
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dE + 1
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dF = c + 8
	bA = *(*int32)(unsafe.Add(a, uint32(dF)))
	if fX <= bA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = bA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fY+bA<<2))) = j
	bB = 0
al:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		goto cA
	}
	if 1073741823 < aS {
		goto e
	}
	dG = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dN = j
		goto T
	}
	goto e
ak:
	Fn4503(m, 16937432, 569)
	a = m.M
	bB = -1
	goto al
cz:
	fZ = Fn1700(m, c, j)
	a = m.M
	bB = fZ
	goto al
cA:
	if 1073741823 < aS {
		goto w
	}
	dH = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto w
	}
	Fn2323(m, j)
	a = m.M
	goto w
bz:
	dI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dI < 2 {
		goto am
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dJ = bD + dI<<2 + -4
	if uint32(dJ) <= uint32(bD) {
		goto am
	}
	aT = bD
	aU = dJ
cB:
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	*(*int32)(unsafe.Add(a, uint32(aU))) = f2
	dK = aT + 4
	dL = aU + -4
	if uint32(dK) < uint32(dL) {
		aT = dK
		aU = dL
		goto cB
	}
am:
	dM = 0
	goto bA
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, ds, aN, O, bo, aO, aP, dt, aQ, aR, du, t, dv, dw, dx int32
	var am, dy, bp, bq, br, bs, dz, aS, aT, bt, dA, an, bu, bv, dB, bw int32
	var ao, bx, by, aU, dC, bz, dD, bA, bB, aV, s, bC, R, A, u, S int32
	var C, bD, bE, T, bF, ap, aq, dE, dF, bG, o, bH, bI, bJ, dG, bK int32
	var bL, bM, bN, bO, aW, bP, dH, bQ, dI, c, bR, bS, ar, D, as, dJ int32
	var dK, bT, B, bU, at, bV, au, dL, dM, bW, P, dN, bX, dO, av, v int32
	var dP, dQ, dR, dS, dT, E, bY, dU, bZ, U, aX, f, dV, dW, dX, b0 int32
	var dY, b1, aY, dZ, d0, aZ, aw, b2, b3, b4, ax, F, n, d1, d2, b5 int32
	var d3, d4, d5, d6, d7, G, b6, d8, b7, V, a0, g, d9, ea, eb, b8 int32
	var ec, b9, a1, ed, ee, a2, ay, ca, cb, H, cc, ef, az, cd, a3, eg int32
	var eh, ei, ce, cf, W, cg, aA, aB, ej, ek, ch, p, ci, cj, ck, el int32
	var cl, cm, cn, co, cp, a4, cq, em, cr, en, d, cs, ct, X, a5, Y int32
	var Z, l, eo, ep, eq, er, es, et, I, cu, eu, cv, aa, a6, h, ev int32
	var ew, ex, cw, ey, cx, a7, ez, eA, a8, aC, cy, cz, cA, a9, ba, cB int32
	var cC, ab, ac, cD, eB, cE, eC, ad, aD, aE, w, eD, eE, eF, eG, eH int32
	var J, cF, eI, cG, ae, bb, i, eJ, eK, eL, cH, eM, cI, bc, eN, eO int32
	var bd, aF, cJ, cK, be, cL, cM, af, cN, aG, aH, eP, eQ, cO, q, cP int32
	var cQ, cR, eR, cS, cT, cU, cV, cW, bf, cX, eS, cY, eT, e, cZ, bg int32
	var Q, ag, bh, ah, r, eU, eV, eW, eX, eY, K, c0, eZ, c1, ai, bi int32
	var j, e0, e1, e2, c2, e3, c3, bj, e4, e5, bk, aI, c4, c5, c6, c7 int32
	var c8, e6, c9, e7, aJ, aj, aK, x, e8, e9, fa, fb, fc, L, da, fd int32
	var db, ak, bl, k, fe, ff, fg, dc, fh, dd, bm, fi, fj, bn, aL, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, N, al, aM, do, dp, dq, y int32
	var z int32
	dr = m.G0
	b = dr - 64
	m.G0 = b
	if l3 == 0 {
		goto al
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aN = ds + l2
D:
	O = 0
	bo = Fn4625(m, l1, l2, O, l3, 19576120, O, 2, O, O, b+12)
	a = m.M
	if bo == O {
		y = b
		z = O
		goto a
	}
	aO = bo
	aP = aN
am:
	if aP != 0 {
		goto an
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = dt
	S = -1
	C = 2147483647
ao:
	bD = 11
	if uint32(S) < uint32(bD) {
		goto ap
	}
	bE = bD
aq:
	T = bE + 1
	if -1 < T {
		goto ar
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
E:
	if c != 0 {
		goto as
	}
	y = b
	z = 0
a:
	m.G0 = y + 64
	return z
al:
	if l1 == 0 {
		aN = l2
		goto D
	}
	if 3 <= uint32(l2) {
		aN = l2
		goto D
	}
	aO = l1
	aP = l2
	goto am
b:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp <= 1073741823 {
		goto at
	}
	y = b
	z = 0
	goto a
F:
	Fn2323(m, do)
	a = m.M
	goto b
au:
	cc = 0
	ef = Fn524(m, aV, b+20, cc)
	a = m.M
	if ef != 0 {
		y = b
		z = cc
		goto a
	}
	az = l0 + 16
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch a3 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	cL = 11
	if uint32(s) < uint32(cL) {
		goto ax
	}
	cM = cL
ay:
	af = cM + 1
	if -1 < af {
		goto az
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
G:
	if e == 0 {
		N = b
		goto c
	}
	cZ = 0
	if s == cZ {
		c8 = cZ
		goto H
	}
	bg = 0
	Q = bg
	ag = bg
	bh = bg
aA:
	ah = az + Q
	r = Fn796(m, ah, A-Q, cd, a3, -1, 1)
	a = m.M
	if r < 0 {
		goto aB
	}
	if -1 < r {
		goto aC
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eV, 16883995)
	a = m.M
	j = eU
g:
	if j == 0 {
		goto d
	}
	if 11 < uint32(ag) {
		goto aD
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e0+bh))) = j
m:
	c6 = Q + a3 + r
	c7 = ag + 1
	if R != c7 {
		Q = c6
		ag = c7
		bh = bh + 4
		goto aA
	}
	aJ = c6
	aj = R
I:
	aK = az + aJ
	x = A - aJ
	if -1 < x {
		goto aE
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, e9, 16883995)
	a = m.M
	k = e8
h:
	if k == 0 {
		goto d
	}
	if 11 < uint32(aj) {
		goto aF
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(fe+aj<<2))) = k
n:
	dg = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = dg
	al = b
	aM = e
o:
	Fn519(m, al+20)
	a = m.M
	y = al
	z = aM
	goto a
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aQ != 0 {
		goto aH
	}
	aR = 19619644
aI:
	du = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	t = Fn509(m, du)
	a = m.M
	if t == 0 {
		goto aJ
	}
	if t != 0 {
		goto aK
	}
	Fn4503(m, 16937622, 714)
	a = m.M
J:
	bw = -1
aL:
	ao = bw
K:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto L
	}
	Fn2323(m, t)
	a = m.M
L:
	if ao != -1 {
		aV = aR
		s = ao
		goto aM
	}
aJ:
	aU = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(dC+88)))
	if bz == aU {
		bA = aU
		goto aN
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = dD
aN:
	if bA != 0 {
		y = b
		z = aU
		goto a
	}
	bB = aR
aO:
	aV = bB
	s = -1
aM:
	bC = 2147483647
	if uint32(s) < uint32(bC) {
		goto aP
	}
	R = bC
aQ:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV != 19619644 {
		goto au
	}
	u = A
	S = s
	C = R
	goto ao
aH:
	if aP == 1 {
		bB = aQ
		goto aO
	}
	aR = aQ
	goto aI
aK:
	dv = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+87))))
	if dw&1 == 0 {
		dx = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dx, 16928100)
		a = m.M
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(am)) {
		dy = *(*int32)(unsafe.Add(a, uint32(t+12)))
		ao = dy * (1 - am&3)
		goto K
	}
	bp = 3
	bq = int32(uint32(am) >> (uint(bp) % 32))
	br = am & bp
	bs = bq<<2 + t
	dz = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	aS = dz
	aT = bs + 4
	bt = bq + -1
aR:
	if 3 < uint32(aS) {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	an = dA | aS<<30
	bu = bt + -1
	if 0 < bu {
		aS = an
		aT = aT + -4
		bt = bu
		goto aR
	}
	if an < 0 {
		goto aS
	}
	ao = an * (1 - br)
	goto K
p:
	dB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dB, 16800745)
	a = m.M
	goto J
aS:
	if uint32(br) < 2 {
		goto p
	}
	bv = -2147483648
	if an == bv {
		bw = bv
		goto aL
	}
	goto p
aP:
	R = s
	goto aQ
as:
	if S != 0 {
		goto aT
	}
	ax = 0
aU:
	if ax < u {
		goto aV
	}
	H = C
f:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	y = b
	z = c
	goto a
ap:
	bE = S
	goto aq
ar:
	bF = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	if aq == bF {
		goto aW
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10]))) = dF + -1
	Fn2386(m, aq)
	a = m.M
	o = aq
aX:
	if T != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
aZ:
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+3836)))
	bN = bM + 4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aW = o + -8
	*(*int32)(unsafe.Add(a, uint32(bO))) = aW
	bP = o + -4
	dH = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO | dH&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = T
	*(*int32)(unsafe.Add(a, uint32(o+8))) = T
	bQ = bL + 3824
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dI + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = aW
	c = o
	goto E
M:
	c = bK
	goto E
aW:
	bG = Fn4588(m, 19608672)
	a = m.M
	if bG == 0 {
		bK = bF
		goto M
	}
	o = bG
	goto aX
aY:
	bH = Fn2580(m, T, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bH
	if bH != 0 {
		goto aZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	Fn2323(m, o)
	a = m.M
N:
	dG = Fn4493(m)
	a = m.M
	bK = dG
	goto M
aT:
	bR = l0 + 16
	bS = 0
	ar = bS
	D = bS
a0:
	if u <= ar {
		B = ar
		goto O
	}
	as = ar
a1:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR+as))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ<<2)+uint32(_consts[6]))))
	if dK&8 == 0 {
		B = as
		goto O
	}
	bT = as + 1
	if u != bT {
		as = bT
		goto a1
	}
	H = D
	goto f
a2:
	ax = P
	goto aU
O:
	if B == u {
		H = D
		goto f
	}
	bU = B + 1
	if bU < u {
		goto a3
	}
	at = bU
a4:
	bV = at + -1
	if B == bV {
		P = at
		goto q
	}
	au = B
a5:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17+au))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL<<2)+uint32(_consts[6]))))
	if dM&8 != 0 {
		goto a6
	}
	bW = au + 1
	if bV == bW {
		P = at
		goto q
	}
	au = bW
	goto a5
q:
	if B != 0 {
		goto r
	}
	if P != u {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dN != 19575216 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX + 1
a7:
	dO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = l0
	H = D + 1
	goto f
a3:
	at = u
	goto a4
a6:
	P = au + 1
	goto q
r:
	av = bR + B
	v = P - B
	if -1 < v {
		goto a8
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, dQ, 16883995)
	a = m.M
	f = dP
i:
	if f == 0 {
		goto b
	}
	if 11 < uint32(D) {
		goto a9
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dV+D<<2))) = f
s:
	b4 = D + 1
	if b4 != C {
		ar = P
		D = b4
		goto a0
	}
	goto a2
a8:
	if av == 0 {
		goto ba
	}
	if v == 1 {
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
		f = dR*24 + 19690980
		goto i
	}
ba:
	if v == 0 {
		f = 19690960
		goto i
	}
	if !(uint32(v) < 2147483631) {
		dS = 0
		dT = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, dT, 16905618)
		a = m.M
		f = dS
		goto i
	}
	E = Fn2589(m, v+17)
	a = m.M
	if E == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19575216
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bY + 1
bc:
	Fn2386(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+8))) = v
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(E+v+16))) = uint8(dU)
	U = E
bd:
	if av == 0 {
		aX = U
		goto t
	}
	if v == 0 {
		aX = U
		goto t
	}
	base.MemoryCopy(m, U+16, av, v)
	f = U
	goto i
t:
	f = aX
	goto i
bb:
	bZ = Fn4493(m)
	a = m.M
	if bZ != 0 {
		U = bZ
		goto bd
	}
	aX = 0
	goto t
a9:
	if f == 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+84)))
	if dX&33554432 == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 + 1
be:
	dY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b1 = c + 8
	aY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dY <= aY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = aY + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dZ+aY<<2))) = f
	aZ = 0
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ == 0 {
		goto bg
	}
	if 1073741823 < aw {
		goto b
	}
	b2 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto b
	}
	do = f
	goto F
P:
	Fn4503(m, 16937432, 569)
	a = m.M
	aZ = -1
	goto Q
bf:
	d0 = Fn1700(m, c, f)
	a = m.M
	aZ = d0
	goto Q
bg:
	if 1073741823 < aw {
		goto s
	}
	b3 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
	goto s
aV:
	F = ax + l0 + 16
	n = u - ax
bh:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1<<2)+uint32(_consts[6]))))
	if d2&8 == 0 {
		goto bi
	}
	b5 = n + -1
	if b5 != 0 {
		F = F + 1
		n = b5
		goto bh
	}
	H = C
	goto f
bi:
	if n == 0 {
		H = C
		goto f
	}
	if -1 < n {
		goto bj
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, d4, 16883995)
	a = m.M
	g = d3
j:
	if g == 0 {
		goto b
	}
	if 11 < uint32(S) {
		goto bk
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+C<<2))) = g
u:
	H = C + 1
	goto f
bj:
	if F == 0 {
		goto bl
	}
	if n == 1 {
		d5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		g = d5*24 + 19690980
		goto j
	}
bl:
	if n == 0 {
		g = 19690960
		goto j
	}
	if !(uint32(n) < 2147483631) {
		d6 = 0
		d7 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, d7, 16905618)
		a = m.M
		g = d6
		goto j
	}
	G = Fn2589(m, n+17)
	a = m.M
	if G == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19575216
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < b6 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = b6 + 1
bn:
	Fn2386(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = n
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+n+16))) = uint8(d8)
	V = G
bo:
	if F == 0 {
		a0 = V
		goto v
	}
	if n == 0 {
		a0 = V
		goto v
	}
	base.MemoryCopy(m, V+16, F, n)
	g = V
	goto j
v:
	g = a0
	goto j
bm:
	b7 = Fn4493(m)
	a = m.M
	if b7 != 0 {
		V = b7
		goto bo
	}
	a0 = 0
	goto v
bk:
	if g == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+84)))
	if eb&33554432 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b8 + 1
bp:
	ec = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b9 = c + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ec <= a1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = a1 + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ed+a1<<2))) = g
	a2 = 0
S:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 == 0 {
		goto br
	}
	if 1073741823 < ay {
		goto b
	}
	ca = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		do = g
		goto F
	}
	goto b
R:
	Fn4503(m, 16937432, 569)
	a = m.M
	a2 = -1
	goto S
bq:
	ee = Fn1700(m, c, g)
	a = m.M
	a2 = ee
	goto S
br:
	if 1073741823 < ay {
		goto u
	}
	cb = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto u
	}
	Fn2323(m, g)
	a = m.M
	goto u
c:
	al = N
	aM = 0
	goto o
T:
	Fn2323(m, dn)
	a = m.M
	N = b
	goto c
e:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		N = b
		goto c
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		N = b
		goto c
	}
	dn = d
	goto T
U:
	Fn2323(m, dk)
	a = m.M
	goto e
aw:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = 11
	if uint32(s) < uint32(ce) {
		goto bs
	}
	cf = ce
bt:
	W = cf + 1
	if -1 < W {
		goto bu
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
V:
	if d == 0 {
		N = b
		goto c
	}
	if A < 1 {
		cD = 0
		goto bv
	}
	cs = 0
	if s != 0 {
		goto bw
	}
	ab = 0
	ac = cs
w:
	if ab != 0 {
		ad = ab
		aD = ac
		goto W
	}
	cD = ac
bv:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eB != 19575216 {
		ad = 0
		aD = cD
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
bx:
	eC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = l0
	be = 1
X:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = be
	al = b
	aM = d
	goto o
av:
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, eh, 16837753)
	a = m.M
	al = b
	aM = eg
	goto o
bs:
	cf = s
	goto bt
bu:
	cg = 0
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	if aB == cg {
		goto by
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10]))) = ek + -1
	Fn2386(m, aB)
	a = m.M
	p = aB
bz:
	if W != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
bB:
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+3836)))
	co = cn + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a4 = p + -8
	*(*int32)(unsafe.Add(a, uint32(cp))) = a4
	cq = p + -4
	em = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp | em&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = W
	*(*int32)(unsafe.Add(a, uint32(p+8))) = W
	cr = cm + 3824
	en = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = en + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cn
	*(*int32)(unsafe.Add(a, uint32(co))) = a4
	d = p
	goto V
Y:
	d = cl
	goto V
by:
	ch = Fn4588(m, 19608672)
	a = m.M
	if ch == 0 {
		cl = cg
		goto Y
	}
	p = ch
	goto bz
bA:
	ci = Fn2580(m, W, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ci
	if ci != 0 {
		goto bB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto Z
	}
	Fn2323(m, p)
	a = m.M
Z:
	el = Fn4493(m)
	a = m.M
	cl = el
	goto Y
W:
	if A < aD {
		be = ad
		goto X
	}
	aE = az + aD
	w = A - aD
	if -1 < w {
		goto bC
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eE, 16883995)
	a = m.M
	i = eD
k:
	if i == 0 {
		goto e
	}
	if 11 < ad {
		goto bD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eJ+ad<<2))) = i
x:
	be = ad + 1
	goto X
bw:
	ct = 0
	X = ct
	a5 = R
	Y = cs
bE:
	Z = az + Y
	l = 0
bF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if eo != ei&255 {
		goto bG
	}
	if -1 < l {
		goto bH
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eq, 16883995)
	a = m.M
	h = ep
l:
	if h == 0 {
		goto e
	}
	if 11 < X {
		goto bI
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ev+X<<2))) = h
y:
	cA = 1
	a9 = X + cA
	ba = Y + l
	cB = ba + cA
	if A <= cB {
		goto bJ
	}
	if !(a5 < 2) {
		X = a9
		a5 = a5 + -1
		Y = cB
		goto bE
	}
	ab = a9
	ac = ba + 1
	goto w
bG:
	cC = l + 1
	if ct-A+Y+cC != 0 {
		l = cC
		goto bF
	}
	ab = X
	ac = Y
	goto w
bH:
	if Z == 0 {
		goto bK
	}
	if l == 1 {
		er = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
		h = er*24 + 19690980
		goto l
	}
bK:
	if l == 0 {
		h = 19690960
		goto l
	}
	if !(uint32(l) < 2147483631) {
		es = 0
		et = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, et, 16905618)
		a = m.M
		h = es
		goto l
	}
	I = Fn2589(m, l+17)
	a = m.M
	if I == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19575216
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < cu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = cu + 1
bM:
	Fn2386(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = l
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(I+l+16))) = uint8(eu)
	aa = I
bN:
	if Z == 0 {
		a6 = aa
		goto z
	}
	if l == 0 {
		a6 = aa
		goto z
	}
	base.MemoryCopy(m, aa+16, Z, l)
	h = aa
	goto l
z:
	h = a6
	goto l
bL:
	cv = Fn4493(m)
	a = m.M
	if cv != 0 {
		aa = cv
		goto bN
	}
	a6 = 0
	goto z
bI:
	if h == 0 {
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+84)))
	if ex&33554432 == 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
bO:
	ey = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cx = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ey <= a7 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = a7 + 1
	ez = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ez+a7<<2))) = h
	a8 = 0
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 == 0 {
		goto bQ
	}
	if 1073741823 < aC {
		goto e
	}
	cy = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto e
	}
	dk = h
	goto U
aa:
	Fn4503(m, 16937432, 569)
	a = m.M
	a8 = -1
	goto ab
bP:
	eA = Fn1700(m, d, h)
	a = m.M
	a8 = eA
	goto ab
bQ:
	if 1073741823 < aC {
		goto y
	}
	cz = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto y
	}
	Fn2323(m, h)
	a = m.M
	goto y
bJ:
	ab = a9
	ac = ba + 1
	goto w
bC:
	if aE == 0 {
		goto bR
	}
	if w == 1 {
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
		i = eF*24 + 19690980
		goto k
	}
bR:
	if w == 0 {
		i = 19690960
		goto k
	}
	if !(uint32(w) < 2147483631) {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, eH, 16905618)
		a = m.M
		i = eG
		goto k
	}
	J = Fn2589(m, w+17)
	a = m.M
	if J == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19575216
	cF = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < cF {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = cF + 1
bT:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = w
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(J+w+16))) = uint8(eI)
	ae = J
bU:
	if aE == 0 {
		bb = ae
		goto A
	}
	if w == 0 {
		bb = ae
		goto A
	}
	base.MemoryCopy(m, ae+16, aE, w)
	i = ae
	goto k
A:
	i = bb
	goto k
bS:
	cG = Fn4493(m)
	a = m.M
	if cG != 0 {
		ae = cG
		goto bU
	}
	bb = 0
	goto A
bD:
	if i == 0 {
		goto ac
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+84)))
	if eL&33554432 == 0 {
		goto ac
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cH + 1
bV:
	eM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cI = d + 8
	bc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if eM <= bc {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = bc + 1
	eN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eN+bc<<2))) = i
	bd = 0
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		goto bX
	}
	if 1073741823 < aF {
		goto e
	}
	cJ = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ == 0 {
		dk = i
		goto U
	}
	goto e
ac:
	Fn4503(m, 16937432, 569)
	a = m.M
	bd = -1
	goto ad
bW:
	eO = Fn1700(m, d, i)
	a = m.M
	bd = eO
	goto ad
bX:
	if 1073741823 < aF {
		goto x
	}
	cK = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto x
	}
	Fn2323(m, i)
	a = m.M
	goto x
ax:
	cM = s
	goto ay
az:
	cN = 0
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
	if aH == cN {
		goto bY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10]))) = eQ + -1
	Fn2386(m, aH)
	a = m.M
	q = aH
bZ:
	if af != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
b1:
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+3836)))
	cV = cU + 4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bf = q + -8
	*(*int32)(unsafe.Add(a, uint32(cW))) = bf
	cX = q + -4
	eS = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW | eS&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = af
	*(*int32)(unsafe.Add(a, uint32(q+8))) = af
	cY = cT + 3824
	eT = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cU
	*(*int32)(unsafe.Add(a, uint32(cV))) = bf
	e = q
	goto G
ae:
	e = cS
	goto G
bY:
	cO = Fn4588(m, 19608672)
	a = m.M
	if cO == 0 {
		cS = cN
		goto ae
	}
	q = cO
	goto bZ
b0:
	cP = Fn2580(m, af, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cP
	if cP != 0 {
		goto b1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto af
	}
	Fn2323(m, q)
	a = m.M
af:
	eR = Fn4493(m)
	a = m.M
	cS = eR
	goto ae
d:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		N = b
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		N = b
		goto c
	}
	dn = e
	goto T
ag:
	Fn2323(m, dh)
	a = m.M
	goto d
H:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e6 != 19575216 {
		aJ = c8
		aj = 0
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c9 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
b2:
	e7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = l0
	dg = 1
	goto aG
aB:
	if ag != 0 {
		aJ = Q
		aj = ag
		goto I
	}
	c8 = Q
	goto H
aC:
	if ah == 0 {
		goto b3
	}
	if r == 1 {
		eW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		j = eW*24 + 19690980
		goto g
	}
b3:
	if r == 0 {
		j = 19690960
		goto g
	}
	if !(uint32(r) < 2147483631) {
		eX = 0
		eY = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, eY, 16905618)
		a = m.M
		j = eX
		goto g
	}
	K = Fn2589(m, r+17)
	a = m.M
	if K == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 19575216
	c0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < c0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c0 + 1
b5:
	Fn2386(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(K+8))) = r
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(K+r+16))) = uint8(eZ)
	ai = K
b6:
	if ah == 0 {
		bi = ai
		goto B
	}
	if r == 0 {
		bi = ai
		goto B
	}
	base.MemoryCopy(m, ai+16, ah, r)
	j = ai
	goto g
B:
	j = bi
	goto g
b4:
	c1 = Fn4493(m)
	a = m.M
	if c1 != 0 {
		ai = c1
		goto b6
	}
	bi = 0
	goto B
aD:
	if j == 0 {
		goto ah
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+84)))
	if e2&33554432 == 0 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c2 + 1
b7:
	e3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	c3 = e + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c3)))
	if e3 <= bj {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = bj + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e4+bj<<2))) = j
	bk = 0
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		goto b9
	}
	if 1073741823 < aI {
		goto d
	}
	c4 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto d
	}
	dh = j
	goto ag
ah:
	Fn4503(m, 16937432, 569)
	a = m.M
	bk = -1
	goto ai
b8:
	e5 = Fn1700(m, e, j)
	a = m.M
	bk = e5
	goto ai
b9:
	if 1073741823 < aI {
		goto m
	}
	c5 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
	goto m
aE:
	if aK == 0 {
		goto ca
	}
	if x == 1 {
		fa = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
		k = fa*24 + 19690980
		goto h
	}
ca:
	if x == 0 {
		k = 19690960
		goto h
	}
	if !(uint32(x) < 2147483631) {
		fb = 0
		fc = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, fc, 16905618)
		a = m.M
		k = fb
		goto h
	}
	L = Fn2589(m, x+17)
	a = m.M
	if L == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 19575216
	da = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < da {
		goto cc
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = da + 1
cc:
	Fn2386(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = x
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(L+x+16))) = uint8(fd)
	ak = L
cd:
	if aK == 0 {
		bl = ak
		goto C
	}
	if x == 0 {
		bl = ak
		goto C
	}
	base.MemoryCopy(m, ak+16, aK, x)
	k = ak
	goto h
C:
	k = bl
	goto h
cb:
	db = Fn4493(m)
	a = m.M
	if db != 0 {
		ak = db
		goto cd
	}
	bl = 0
	goto C
aF:
	if k == 0 {
		goto aj
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+84)))
	if fg&33554432 == 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dd = e + 8
	bm = *(*int32)(unsafe.Add(a, uint32(dd)))
	if fh <= bm {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = bm + 1
	fi = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(fi+bm<<2))) = k
	bn = 0
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if bn == 0 {
		goto cg
	}
	if 1073741823 < aL {
		goto d
	}
	de = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de == 0 {
		dh = k
		goto ag
	}
	goto d
aj:
	Fn4503(m, 16937432, 569)
	a = m.M
	bn = -1
	goto ak
cf:
	fj = Fn1700(m, e, k)
	a = m.M
	bn = fj
	goto ak
cg:
	if 1073741823 < aL {
		goto n
	}
	df = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto n
	}
	Fn2323(m, k)
	a = m.M
	goto n
at:
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		y = b
		z = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	y = b
	z = 0
	goto a
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dS, f, dT, bT, Q, R, al, ax, aF, aG, be, x, S, am, ay, aH int32
	var bf, bU, T, bV, c, aI, bg, bW, dU, aJ, dV, dW, dX, aK, bX, dY int32
	var bY, dZ, bZ, b0, bh, d, b1, d0, aL, d1, d2, d3, aM, b2, d4, b3 int32
	var d5, b4, b5, bi, e, b6, d6, aN, d7, d8, d9, aO, b7, ea, b8, eb int32
	var b9, ca, bj, g, cb, ec, aP, ed, ee, ef, aQ, cc, eg, cd, eh, ce int32
	var cf, bk, h, cg, ei, aR, ej, ek, el, aS, ch, em, ci, en, cj, ck int32
	var bl, j, cl, eo, aT, ep, eq, er, aU, cm, es, cn, et, co, cp, bm int32
	var k, cq, eu, aV, ev, ew, ex, aW, cr, ey, cs, ez, ct, cu, bn, l int32
	var i, eA, eB, eC, U, eD, eE, eF, cv, eG, cw, bo, an, cx, eH, eI int32
	var eJ, V, eK, eL, eM, cy, eN, cz, bp, y, ao, cA, eO, eP, eQ, W int32
	var eR, eS, eT, cB, eU, cC, bq, X, n, cD, eV, eW, eX, Y, eY, eZ int32
	var e0, cE, e1, cF, br, o, cG, e2, e3, e4, Z, e5, e6, e7, cH, e8 int32
	var cI, bs, p, cJ, e9, fa, fb, aa, fc, fd, fe, cK, ff, cL, bt, ap int32
	var fg, fh, fi, ab, fj, fk, fl, cM, fm, cN, bu, aX, aq, fn, fo, fp int32
	var ac, fq, fr, fs, cO, ft, cP, bv, bw, ar, fu, fv, fw, ad, fx, fy int32
	var fz, cQ, fA, cR, cS, bx, as, fB, fC, fD, ae, fE, fF, fG, cT, fH int32
	var cU, aY, fI, fJ, fK, af, fL, fM, fN, cV, fO, cW, cX, cY, cZ, z int32
	var A, B, C, D, E, F, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c0, G, H, ag, ah, ai, I, J, aj, ak, K, q, r, s, t, u int32
	var v, L, N, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, az, by, aA, f4, aB, c1, c2, c3, f5, O, c4, a9, f6, c5 int32
	var f7, bz, c6, c7, c8, P, w, bA, bB, f8, bC, f9, ga, c9, da, db int32
	var gb, aC, dc, dd, de, df, bD, bE, bF, ba, gc, gd, ge, bG, dg, gf int32
	var dh, bH, di, dj, dk, dl, bb, gg, aD, dm, dn, do, dp, bI, bJ, bK int32
	var bc, gh, gi, gj, bL, dq, gk, dr, bM, ds, dt, du, dv, dw, bN, dx int32
	var gl, aE, dy, dz, dA, dB, bO, bP, bQ, bd, gm, gn, gp, bR, dC, gq int32
	var dD, bS, dE, dF, dG, dH, dI, gr, at, au, av, aw, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, b int32
	var dR int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eG, eN, eU, e1, e8, ff, fm, ft, fA, fH, fO, f4
	dS = m.G0
	f = dS - 128
	m.G0 = f
	if l3 != 0 {
		goto O
	}
	bT = 0
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l1 == 0 {
		goto j
	}
	if l2 != 0 {
		goto j
	}
	if l3 == 0 {
		c = l1
		goto Q
	}
j:
	T = 0
	bV = Fn4625(m, l1, l2, T, l3, 19578812, T, T, T, T, f+48)
	a = m.M
	if bV == T {
		b = T
		goto a
	}
	c = bV
Q:
	aI = 0
	bg = bT + l2
	if bg == aI {
		z = x
		A = S
		B = am
		C = ay
		D = aH
		E = bf
		F = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW == 0 {
		bh = bg
		d = bU
		goto k
	}
	dU = m.G0
	aJ = dU - 16
	m.G0 = aJ
	dV = Fn1789(m, bW, aJ+12)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if dW == 0 {
		aK = dV
		goto R
	}
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dX, 16788227)
	a = m.M
	aK = -1
R:
	m.G0 = aJ + 16
	if aK != -1 {
		goto l
	}
	bX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, uint32(dY+88)))
	if bY == bX {
		bZ = bX
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	bZ = dZ
S:
	if bZ == 0 {
		goto l
	}
	b = 0
a:
	m.G0 = f + 128
	return b
O:
	dT = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bT = dT
	goto P
c:
	if -1 < v {
		goto T
	}
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, fQ, 16846127)
	a = m.M
	b = fP
	goto a
e:
	c0 = 0
	G = aZ
	H = c0
	ag = Q
	ah = R
	ai = al
	I = ax
	J = aF
	aj = a0
	ak = a1
	K = a2
	q = a3
	r = a4
	s = a5
	t = a6
	u = a7
	v = a8
	L = aI
	N = c0
	goto c
b:
	aZ = 0
	a0 = aG
	a1 = be
	a2 = z
	a3 = A
	a4 = B
	a5 = C
	a6 = D
	a7 = E
	a8 = F
	goto e
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b1 == 0 {
		bi = bh
		e = bf
		goto m
	}
	d0 = m.G0
	aL = d0 - 16
	m.G0 = aL
	d1 = Fn1789(m, b1, aL+12)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if d2 == 0 {
		aM = d1
		goto U
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d3, 16788227)
	a = m.M
	aM = -1
U:
	m.G0 = aL + 16
	if aM != -1 {
		goto n
	}
	b2 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if b3 == b2 {
		b4 = b2
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = d5
V:
	if b4 == 0 {
		goto n
	}
	b = 0
	goto a
l:
	b0 = bg + -1
	if b0 == 0 {
		z = x
		A = S
		B = am
		C = ay
		D = aH
		E = bf
		F = aK
		goto b
	}
	bh = b0
	d = aK
	goto k
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b6 == 0 {
		bj = bi
		g = aH
		goto o
	}
	d6 = m.G0
	aN = d6 - 16
	m.G0 = aN
	d7 = Fn1789(m, b6, aN+12)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if d8 == 0 {
		aO = d7
		goto W
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d9, 16788227)
	a = m.M
	aO = -1
W:
	m.G0 = aN + 16
	if aO != -1 {
		goto p
	}
	b7 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(ea+88)))
	if b8 == b7 {
		b9 = b7
		goto X
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	b9 = eb
X:
	if b9 == 0 {
		goto p
	}
	b = 0
	goto a
n:
	b5 = bh + -1
	if b5 == 0 {
		z = x
		A = S
		B = am
		C = ay
		D = aH
		E = aM
		F = d
		goto b
	}
	bi = b5
	e = aM
	goto m
o:
	cb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cb == 0 {
		bk = bj
		h = ay
		goto q
	}
	ec = m.G0
	aP = ec - 16
	m.G0 = aP
	ed = Fn1789(m, cb, aP+12)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ee == 0 {
		aQ = ed
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ef, 16788227)
	a = m.M
	aQ = -1
Y:
	m.G0 = aP + 16
	if aQ != -1 {
		goto r
	}
	cc = 0
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*int32)(unsafe.Add(a, uint32(eg+88)))
	if cd == cc {
		ce = cc
		goto Z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ce = eh
Z:
	if ce == 0 {
		goto r
	}
	b = 0
	goto a
p:
	ca = bi + -1
	if ca == 0 {
		z = x
		A = S
		B = am
		C = ay
		D = aO
		E = e
		F = d
		goto b
	}
	bj = ca
	g = aO
	goto o
q:
	cg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cg == 0 {
		bl = bk
		j = am
		goto s
	}
	ei = m.G0
	aR = ei - 16
	m.G0 = aR
	ej = Fn1789(m, cg, aR+12)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if ek == 0 {
		aS = ej
		goto aa
	}
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, el, 16788227)
	a = m.M
	aS = -1
aa:
	m.G0 = aR + 16
	if aS != -1 {
		goto t
	}
	ch = 0
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*int32)(unsafe.Add(a, uint32(em+88)))
	if ci == ch {
		cj = ch
		goto ab
	}
	en = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = en
ab:
	if cj == 0 {
		goto t
	}
	b = 0
	goto a
r:
	cf = bj + -1
	if cf == 0 {
		z = x
		A = S
		B = am
		C = aQ
		D = g
		E = e
		F = d
		goto b
	}
	bk = cf
	h = aQ
	goto q
s:
	cl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if cl == 0 {
		bm = bl
		k = S
		goto u
	}
	eo = m.G0
	aT = eo - 16
	m.G0 = aT
	ep = Fn1789(m, cl, aT+12)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if eq == 0 {
		aU = ep
		goto ac
	}
	er = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, er, 16788227)
	a = m.M
	aU = -1
ac:
	m.G0 = aT + 16
	if aU != -1 {
		goto v
	}
	cm = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(es+88)))
	if cn == cm {
		co = cm
		goto ad
	}
	et = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	co = et
ad:
	if co == 0 {
		goto v
	}
	b = 0
	goto a
t:
	ck = bk + -1
	if ck == 0 {
		z = x
		A = S
		B = aS
		C = h
		D = g
		E = e
		F = d
		goto b
	}
	bl = ck
	j = aS
	goto s
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if cq == 0 {
		bn = bm
		l = x
		goto w
	}
	eu = m.G0
	aV = eu - 16
	m.G0 = aV
	ev = Fn1789(m, cq, aV+12)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if ew == 0 {
		aW = ev
		goto ae
	}
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ex, 16788227)
	a = m.M
	aW = -1
ae:
	m.G0 = aV + 16
	if aW != -1 {
		goto x
	}
	cr = 0
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = *(*int32)(unsafe.Add(a, uint32(ey+88)))
	if cs == cr {
		ct = cr
		goto af
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ct = ez
af:
	if ct == 0 {
		goto x
	}
	b = 0
	goto a
v:
	cp = bl + -1
	if cp == 0 {
		z = x
		A = aU
		B = j
		C = h
		D = g
		E = e
		F = d
		goto b
	}
	bm = cp
	k = aU
	goto u
w:
	i = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if i == 0 {
		bo = bn
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA+87))))
	if eB&8 != 0 {
		goto ag
	}
	eC = m.G0
	U = eC - 16
	m.G0 = U
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	if i != 19619644 {
		goto ah
	}
	cv = 16896318
ai:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 17028664
	*(*int32)(unsafe.Add(a, uint32(U))) = 16913575
	eG = Fn4454(m, eD, 16823403, U)
	a = m.M
	m.G0 = U + 16
	b = 0
	goto a
x:
	cu = bm + -1
	if cu == 0 {
		z = aW
		A = k
		B = j
		C = h
		D = g
		E = e
		F = d
		goto b
	}
	bn = cu
	l = aW
	goto w
y:
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if an != 0 {
		goto aj
	}
	bp = bo
	y = be
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if ao != 0 {
		goto al
	}
	bq = bp
	X = aG
am:
	n = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if n == 0 {
		br = bq
		goto z
	}
	cD = 4
	eV = *(*int32)(unsafe.Add(a, uint32(n+cD)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV+87))))
	if eW&cD != 0 {
		goto an
	}
	eX = m.G0
	Y = eX - 16
	m.G0 = Y
	eY = *(*int32)(unsafe.Add(a, _consts[3]))
	if n != 19619644 {
		goto ao
	}
	cE = 16896318
ap:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 17022884
	*(*int32)(unsafe.Add(a, uint32(Y))) = 16913575
	e1 = Fn4454(m, eY, 16823403, Y)
	a = m.M
	m.G0 = Y + 16
	b = 0
	goto a
ag:
	cw = bn + -1
	if cw == 0 {
		aZ = i
		a0 = aG
		a1 = be
		a2 = l
		a3 = k
		a4 = j
		a5 = h
		a6 = g
		a7 = e
		a8 = d
		goto e
	}
	bo = cw
	goto y
ah:
	eE = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+12)))
	cv = eF
	goto ai
aj:
	cx = 4
	eH = *(*int32)(unsafe.Add(a, uint32(an+cx)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+87))))
	if eI&cx != 0 {
		goto aq
	}
	eJ = m.G0
	V = eJ - 16
	m.G0 = V
	eK = *(*int32)(unsafe.Add(a, _consts[3]))
	if an != 19619644 {
		goto ar
	}
	cy = 16896318
as:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 17022697
	*(*int32)(unsafe.Add(a, uint32(V))) = 16913575
	eN = Fn4454(m, eK, 16823403, V)
	a = m.M
	m.G0 = V + 16
	b = 0
	goto a
aq:
	cz = bo + -1
	if cz != 0 {
		bp = cz
		y = an
		goto ak
	}
	aZ = i
	a0 = aG
	a1 = an
	a2 = l
	a3 = k
	a4 = j
	a5 = h
	a6 = g
	a7 = e
	a8 = d
	goto e
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(an+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+12)))
	cy = eM
	goto as
al:
	cA = 4
	eO = *(*int32)(unsafe.Add(a, uint32(ao+cA)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+87))))
	if eP&cA != 0 {
		goto at
	}
	eQ = m.G0
	W = eQ - 16
	m.G0 = W
	eR = *(*int32)(unsafe.Add(a, _consts[3]))
	if ao != 19619644 {
		goto au
	}
	cB = 16896318
av:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 17022907
	*(*int32)(unsafe.Add(a, uint32(W))) = 16913575
	eU = Fn4454(m, eR, 16823403, W)
	a = m.M
	m.G0 = W + 16
	b = 0
	goto a
at:
	cC = bp + -1
	if cC != 0 {
		bq = cC
		X = ao
		goto am
	}
	aZ = i
	a0 = ao
	a1 = y
	a2 = l
	a3 = k
	a4 = j
	a5 = h
	a6 = g
	a7 = e
	a8 = d
	goto e
au:
	eS = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+12)))
	cB = eT
	goto av
z:
	o = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if o == 0 {
		bs = br
		goto A
	}
	cG = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(o+cG)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+87))))
	if e3&cG != 0 {
		goto aw
	}
	e4 = m.G0
	Z = e4 - 16
	m.G0 = Z
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if o != 19619644 {
		goto ax
	}
	cH = 16896318
ay:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 17022759
	*(*int32)(unsafe.Add(a, uint32(Z))) = 16913575
	e8 = Fn4454(m, e5, 16823403, Z)
	a = m.M
	m.G0 = Z + 16
	b = 0
	goto a
an:
	cF = bq + -1
	if cF != 0 {
		br = cF
		goto z
	}
	G = i
	H = n
	ag = Q
	ah = R
	ai = al
	I = ax
	J = aF
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = aI
	N = 0
	goto c
ao:
	eZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	cE = e0
	goto ap
B:
	G = i
	H = n
	ag = Q
	ah = R
	ai = al
	I = ax
	J = aF
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = cZ
	N = o
	goto c
A:
	p = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if p == 0 {
		bt = bs
		goto C
	}
	cJ = 4
	e9 = *(*int32)(unsafe.Add(a, uint32(p+cJ)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+87))))
	if fa&cJ != 0 {
		goto az
	}
	fb = m.G0
	aa = fb - 16
	m.G0 = aa
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 19619644 {
		goto aA
	}
	cK = 16896318
aB:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 17022736
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16913575
	ff = Fn4454(m, fc, 16823403, aa)
	a = m.M
	m.G0 = aa + 16
	b = 0
	goto a
aw:
	cI = br + -1
	if cI == 0 {
		cZ = aI
		goto B
	}
	bs = cI
	goto A
ax:
	e6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+12)))
	cH = e7
	goto ay
C:
	ap = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if ap != 0 {
		goto aC
	}
	bu = bt
	aX = aF
aD:
	aq = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aq != 0 {
		goto aE
	}
	bv = bu
	bw = ax
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if ar != 0 {
		goto aG
	}
	cS = bv
	bx = al
aH:
	as = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if as == 0 {
		cU = R
		goto D
	}
	fB = *(*int32)(unsafe.Add(a, uint32(as+4)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+87))))
	if fC&8 != 0 {
		goto aI
	}
	fD = m.G0
	ae = fD - 16
	m.G0 = ae
	fE = *(*int32)(unsafe.Add(a, _consts[3]))
	if as != 19619644 {
		goto aJ
	}
	cT = 16896318
aK:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 17028575
	*(*int32)(unsafe.Add(a, uint32(ae))) = 16913575
	fH = Fn4454(m, fE, 16823403, ae)
	a = m.M
	m.G0 = ae + 16
	b = 0
	goto a
az:
	cL = bs + -1
	if cL == 0 {
		cZ = p
		goto B
	}
	bt = cL
	goto C
aA:
	fd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	cK = fe
	goto aB
aC:
	fg = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg+87))))
	if fh&16 != 0 {
		goto aL
	}
	fi = m.G0
	ab = fi - 16
	m.G0 = ab
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	if ap != 19619644 {
		goto aM
	}
	cM = 16896318
aN:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 17028364
	*(*int32)(unsafe.Add(a, uint32(ab))) = 16913575
	fm = Fn4454(m, fj, 16823403, ab)
	a = m.M
	m.G0 = ab + 16
	b = 0
	goto a
aL:
	cN = bt + -1
	if cN != 0 {
		bu = cN
		aX = ap
		goto aD
	}
	G = i
	H = n
	ag = Q
	ah = R
	ai = al
	I = ax
	J = ap
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = p
	N = o
	goto c
aM:
	fk = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+12)))
	cM = fl
	goto aN
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+87))))
	if fo&16 != 0 {
		goto aO
	}
	fp = m.G0
	ac = fp - 16
	m.G0 = ac
	fq = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq != 19619644 {
		goto aP
	}
	cO = 16896318
aQ:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 17028407
	*(*int32)(unsafe.Add(a, uint32(ac))) = 16913575
	ft = Fn4454(m, fq, 16823403, ac)
	a = m.M
	m.G0 = ac + 16
	b = 0
	goto a
aO:
	cP = bu + -1
	if cP != 0 {
		bv = cP
		bw = aq
		goto aF
	}
	G = i
	H = n
	ag = Q
	ah = R
	ai = al
	I = aq
	J = aX
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = p
	N = o
	goto c
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+12)))
	cO = fs
	goto aQ
E:
	G = i
	H = n
	ag = cW
	ah = cX
	ai = cY
	I = bw
	J = aX
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = p
	N = o
	goto c
aG:
	fu = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+87))))
	if fv&16 != 0 {
		goto aR
	}
	fw = m.G0
	ad = fw - 16
	m.G0 = ad
	fx = *(*int32)(unsafe.Add(a, _consts[3]))
	if ar != 19619644 {
		goto aS
	}
	cQ = 16896318
aT:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 17028341
	*(*int32)(unsafe.Add(a, uint32(ad))) = 16913575
	fA = Fn4454(m, fx, 16823403, ad)
	a = m.M
	m.G0 = ad + 16
	b = 0
	goto a
aR:
	cR = bv + -1
	if cR == 0 {
		cW = Q
		cX = R
		cY = ar
		goto E
	}
	cS = cR
	bx = ar
	goto aH
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	cQ = fz
	goto aT
D:
	aY = *(*int32)(unsafe.Add(a, uint32(c+68)))
	fI = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+87))))
	if fJ&8 != 0 {
		cW = aY
		cX = cU
		cY = bx
		goto E
	}
	fK = m.G0
	af = fK - 16
	m.G0 = af
	fL = *(*int32)(unsafe.Add(a, _consts[3]))
	if aY != 19619644 {
		goto aU
	}
	cV = 16896318
aV:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 17028546
	*(*int32)(unsafe.Add(a, uint32(af))) = 16913575
	fO = Fn4454(m, fL, 16823403, af)
	a = m.M
	m.G0 = af + 16
	b = 0
	goto a
aI:
	if 2 <= uint32(cS) {
		cU = as
		goto D
	}
	G = i
	H = n
	ag = Q
	ah = as
	ai = bx
	I = bw
	J = aX
	aj = X
	ak = y
	K = l
	q = k
	r = j
	s = h
	t = g
	u = e
	v = d
	L = p
	N = o
	goto c
aJ:
	fF = *(*int32)(unsafe.Add(a, uint32(as+4)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+12)))
	cT = fG
	goto aK
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+12)))
	cV = fN
	goto aV
T:
	if !(-1 < u) {
		fR = 0
		fS = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fS, 16846081)
		a = m.M
		b = fR
		goto a
	}
	if !(-1 < t) {
		fT = 0
		fU = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fU, 16846036)
		a = m.M
		b = fT
		goto a
	}
	if !(-1 < s) {
		fV = 0
		fW = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fW, 16846166)
		a = m.M
		b = fV
		goto a
	}
	if !(-1 < r) {
		fX = 0
		fY = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fY, 16846282)
		a = m.M
		b = fX
		goto a
	}
	if !(-1 < q) {
		fZ = 0
		f0 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, f0, 16846204)
		a = m.M
		b = fZ
		goto a
	}
	if !(-1 < K) {
		f1 = 0
		f2 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, f2, 16846240)
		a = m.M
		b = f1
		goto a
	}
	if G != 0 {
		w = 0
		bA = G
		goto F
	}
	f3 = m.G0
	az = f3 - 16
	m.G0 = az
	by = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if by != 0 {
		goto aW
	}
	aA = Fn2579(m, 16)
	a = m.M
	if aA == 0 {
		goto aX
	}
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(aA))) = dR
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = aA
	c2 = aA
aY:
	c3 = l0 + 8
	f5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	O = Fn770(m, l0+128, f5<<1)
	a = m.M
	if O != 0 {
		goto aZ
	}
	P = 0
d:
	m.G0 = az + 16
	if P != 0 {
		w = P
		bA = P
		goto F
	}
	b = 0
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(f+32))) = q
	*(*int32)(unsafe.Add(a, uint32(f+28))) = r
	*(*int32)(unsafe.Add(a, uint32(f+24))) = s
	*(*int32)(unsafe.Add(a, uint32(f+20))) = t
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(f+bB))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	f8 = m.G0
	bC = f8 - bB
	m.G0 = bC
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = f
	ga = Fn5582(m, f9, 16940194, 16873606, f)
	a = m.M
	m.G0 = bC + bB
	if -1 < ga {
		goto a0
	}
	if w == 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto f
	}
	Fn2323(m, w)
	a = m.M
f:
	b = 0
	goto a
aW:
	aB = *(*int32)(unsafe.Add(a, uint32(by)))
	if aB == 0 {
		c2 = by
		goto aY
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c1 {
		P = aB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1 + 1
	P = aB
	goto d
aX:
	f4 = Fn4493(m)
	a = m.M
	P = 0
	goto d
aZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 < 1 {
		goto a1
	}
	a9 = 0
a2:
	Fn4939(m, az+14, l0, a9)
	a = m.M
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+14)))
	c5 = a9 << 1
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(az)+14)))
	*(*uint16)(unsafe.Add(a, uint32(O+16+c5))) = uint16(f7)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+uint32(_consts[13]))))
	if bz == 0 {
		goto G
	}
	c6 = bz << 1
	if c6 == 0 {
		goto G
	}
	base.MemoryFill(m, O+18+c5, int32(0), c6)
G:
	c7 = a9 + bz + 1
	if c7 < c4 {
		a9 = c7
		goto a2
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c2))) = O
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		P = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c8 + 1
	P = O
	goto d
a0:
	db = 0
	if H != 0 {
		dl = H
		bb = db
		goto H
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aC = Fn2792(m, gb)
	a = m.M
	if aC == 0 {
		goto I
	}
	dc = l0 + 48
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd < 1 {
		goto I
	}
	de = 16
	df = 0
	bD = de
	bE = df
	bF = dd
	ba = df
a3:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+bE+16))))
	if gd&32 == 0 {
		bH = bF
		di = ba
		goto a4
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bG = *(*int32)(unsafe.Add(a, uint32(ge+bD)))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dg {
		dh = bF
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dg + 1
	gf = *(*int32)(unsafe.Add(a, uint32(dc)))
	dh = gf
a5:
	*(*int32)(unsafe.Add(a, uint32(aC+de+ba<<2))) = bG
	bH = dh
	di = ba + 1
a4:
	dj = bE + 1
	if dj < bH {
		bD = bD + 4
		bE = dj
		bF = bH
		ba = di
		goto a3
	}
I:
	if aC != 0 {
		dl = aC
		bb = aC
		goto H
	}
	dk = 0
	du = dk
	dv = dk
a6:
	dw = 0
	at = dw
	au = du
	av = dv
	aw = dw
J:
	if w == 0 {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto g
	}
	Fn2323(m, w)
	a = m.M
g:
	if av == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto h
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto h
	}
	Fn2323(m, av)
	a = m.M
h:
	if at == 0 {
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dN {
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dO
	if dO != 0 {
		goto i
	}
	Fn2323(m, at)
	a = m.M
i:
	if aw == 0 {
		b = au
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		b = au
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		b = au
		goto a
	}
	Fn2323(m, aw)
	a = m.M
	b = au
	goto a
K:
	if N != 0 {
		dH = 0
		dI = N
		goto L
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	aE = Fn2792(m, gl)
	a = m.M
	if aE == 0 {
		goto M
	}
	dy = l0 + 48
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz < 1 {
		goto M
	}
	dA = 16
	dB = 0
	bO = dA
	bP = dB
	bQ = dz
	bd = dB
a7:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+bP+16))))
	if gn&128 == 0 {
		bS = bQ
		dE = bd
		goto a8
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bR = *(*int32)(unsafe.Add(a, uint32(gp+bO)))
	dC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dC {
		dD = bQ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dC + 1
	gq = *(*int32)(unsafe.Add(a, uint32(dy)))
	dD = gq
a9:
	*(*int32)(unsafe.Add(a, uint32(aE+dA+bd<<2))) = bR
	bS = dD
	dE = bd + 1
a8:
	dF = bP + 1
	if dF < bS {
		bO = bO + 4
		bP = dF
		bQ = bS
		bd = dE
		goto a7
	}
M:
	if aE != 0 {
		dH = aE
		dI = aE
		goto L
	}
	dG = 0
	at = bN
	au = dG
	av = bb
	aw = dG
	goto J
H:
	if L != 0 {
		bN = db
		dx = L
		goto K
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aD = Fn2792(m, gg)
	a = m.M
	if aD == 0 {
		goto N
	}
	dm = l0 + 48
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn < 1 {
		goto N
	}
	do = 16
	dp = 0
	bI = do
	bJ = dp
	bK = dn
	bc = dp
ba:
	gh = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh+bJ+16))))
	if gi&64 == 0 {
		bM = bK
		ds = bc
		goto bb
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bL = *(*int32)(unsafe.Add(a, uint32(gj+bI)))
	dq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dq {
		dr = bK
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq + 1
	gk = *(*int32)(unsafe.Add(a, uint32(dm)))
	dr = gk
bc:
	*(*int32)(unsafe.Add(a, uint32(aD+do+bc<<2))) = bL
	bM = dr
	ds = bc + 1
bb:
	dt = bJ + 1
	if dt < bM {
		bI = bI + 4
		bJ = dt
		bK = bM
		bc = ds
		goto ba
	}
N:
	if aD != 0 {
		bN = aD
		dx = aD
		goto K
	}
	du = 0
	dv = bb
	goto a6
L:
	gr = Fn986(m, v, u, t, s, r, q, bA, ak, aj, dl, dI, dx, J, I, ai, K, ah, ag)
	a = m.M
	at = bN
	au = gr
	av = bb
	aw = dH
	goto J
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, aC, aD, T, aE, U, y, b, aF, p, e, aG, cu, cv, cw, cx int32
	var z, A, cy, cz, aH, q, cA, aI, V, l, aJ, aK, aL, B, aM, aN int32
	var aO, aP, aQ, cB, C, aR, aS, cC, aT, aU, aV, W, aW, aX, aY, aZ int32
	var cD, h, c, cE, r, cF, cG, cH, cI, D, E, cJ, cK, a0, s, cL int32
	var a1, X, n, F, a2, a3, a4, a5, a6, G, a7, a8, a9, ba, bb, cM int32
	var H, bc, bd, cN, be, bf, bg, Y, bh, bi, bj, bk, cO, o, f, bl int32
	var Z, aa, bm, bn, g, I, k, bo, bp, bq, br, bs, bt, cP, cQ, cR int32
	var cS, J, K, cT, cU, bu, t, cV, bv, ab, d, bw, bx, L, by, bz int32
	var bA, u, bB, bC, ac, bD, cW, bE, cX, ad, cY, cZ, ae, bF, af, ag int32
	var c0, c1, ah, bG, bH, ai, aj, bI, c2, bJ, bK, ak, bL, al, am, bM int32
	var N, bN, O, c3, P, Q, c4, bO, c5, bP, c6, bQ, bR, v, bS, bT int32
	var an, bU, c7, bV, c8, ao, c9, da, ap, bW, aq, ar, db, dc, bX, w int32
	var bY, bZ, as, b0, dd, b1, de, at, df, dg, au, b2, av, aw, dh, di int32
	var j, b3, b4, b5, b6, b7, b8, b9, ca, x, cb, cc, cd, dj, R, ce int32
	var dk, cf, cg, ch, ax, ci, cj, ck, dl, cl, cm, cn, co, ay, cp, az int32
	var cq, cr, S, aA, dm, cs, ct, dn, i int32
	_, _, _, _, _, _ = cw, cA, cH, cL, cR, cV
	aB = 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	aD = 3
	T = int32(uint32(aC) >> (uint(aD) % 32))
	aE = *(*int32)(unsafe.Add(a, uint32(l2+aB)))
	U = int32(uint32(aE) >> (uint(aD) % 32))
	if uint32(T) < uint32(U) {
		goto t
	}
	y = l0
	b = U
	aF = aC
	p = l2
	e = T
u:
	aG = aF & 3
	if aG == 2 {
		goto v
	}
	h = y
	c = 0
w:
	cE = *(*int32)(unsafe.Add(a, uint32(p+8)))
	r = cE & 3
	if r == 2 {
		goto x
	}
	o = p
	f = 0
y:
	bl = 2
	Z = base.B2i32(aG == bl)
	aa = base.B2i32(r == bl)
	if l1 == 38 {
		goto z
	}
	if l1 == 124 {
		goto A
	}
	g = e
	I = aa ^ Z
h:
	k = g + I
	if k != 0 {
		goto B
	}
	if c == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	bq = 19674560
	if f == 0 {
		i = bq
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		i = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	bt = 19674560
	if bs != 0 {
		i = bt
		goto a
	}
	Fn2323(m, f)
	a = m.M
	return bt
t:
	y = l2
	b = T
	aF = aE
	p = l0
	e = U
	goto u
v:
	if e < 536870909 {
		goto C
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cv, 16845704)
	a = m.M
	l = cu
i:
	if l == 0 {
		return 0
	}
	if e == 0 {
		goto j
	}
	aJ = 1
	if e == aJ {
		aW = 0
		aX = aJ
		goto D
	}
	aK = 1
	aL = 0
	B = aL
	aM = aL
	aN = aK
E:
	aO = l + B
	aP = 12
	aQ = y + B
	cB = *(*int32)(unsafe.Add(a, uint32(aQ+aP)))
	C = 1073741823
	aR = cB ^ C + aN
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = aR & C
	aS = 16
	cC = *(*int32)(unsafe.Add(a, uint32(aQ+aS)))
	aT = 30
	aU = cC ^ C + int32(uint32(aR)>>(uint(aT)%32))
	*(*int32)(unsafe.Add(a, uint32(aO+aS))) = aU & C
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	W = aM + 2
	if e&536870910 != W {
		B = B + 8
		aM = W
		aN = aV
		goto E
	}
	if e&aK == 0 {
		goto j
	}
	aW = W
	aX = aV
D:
	aY = 12
	aZ = aW << 2
	cD = *(*int32)(unsafe.Add(a, uint32(y+aY+aZ)))
	*(*int32)(unsafe.Add(a, uint32(l+aY+aZ))) = (aX + (cD ^ -1)) & 1073741823
j:
	h = l
	c = l
	goto w
C:
	cw = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto k
	}
	cx = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	if A == cx {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))) = cz + -1
	Fn2386(m, A)
	a = m.M
	V = A
F:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = e<<3 | base.B2i32(e == 0)
	l = V
	goto i
k:
	if 1 < uint32(e) {
		goto G
	}
	aH = 1
H:
	q = Fn2589(m, aH<<2+12)
	a = m.M
	if q == 0 {
		cA = Fn4493(m)
		a = m.M
		l = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19610276
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aI {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = aI + 1
I:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	V = q
	goto F
G:
	aH = e
	goto H
a:
	return i
x:
	if b < 536870909 {
		goto J
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cG, 16845704)
	a = m.M
	n = cF
l:
	if n != 0 {
		goto K
	}
	F = 0
	if c == F {
		i = F
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		i = F
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		i = F
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
K:
	if b == 0 {
		goto m
	}
	a4 = 1
	if b == a4 {
		bh = 0
		bi = a4
		goto L
	}
	a5 = 1
	a6 = 0
	G = a6
	a7 = a6
	a8 = a5
M:
	a9 = n + G
	ba = 12
	bb = p + G
	cM = *(*int32)(unsafe.Add(a, uint32(bb+ba)))
	H = 1073741823
	bc = cM ^ H + a8
	*(*int32)(unsafe.Add(a, uint32(a9+ba))) = bc & H
	bd = 16
	cN = *(*int32)(unsafe.Add(a, uint32(bb+bd)))
	be = 30
	bf = cN ^ H + int32(uint32(bc)>>(uint(be)%32))
	*(*int32)(unsafe.Add(a, uint32(a9+bd))) = bf & H
	bg = int32(uint32(bf) >> (uint(be) % 32))
	Y = a7 + 2
	if b&536870910 != Y {
		G = G + 8
		a7 = Y
		a8 = bg
		goto M
	}
	if b&a5 == 0 {
		goto m
	}
	bh = Y
	bi = bg
L:
	bj = 12
	bk = bh << 2
	cO = *(*int32)(unsafe.Add(a, uint32(p+bj+bk)))
	*(*int32)(unsafe.Add(a, uint32(n+bj+bk))) = (bi + (cO ^ -1)) & 1073741823
m:
	o = n
	f = n
	goto y
J:
	cH = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto n
	}
	cI = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	if E == cI {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15]))) = cK + -1
	Fn2386(m, E)
	a = m.M
	X = E
N:
	*(*int32)(unsafe.Add(a, uint32(X+8))) = b<<3 | base.B2i32(b == 0)
	n = X
	goto l
n:
	if 1 < uint32(b) {
		goto O
	}
	a0 = 1
P:
	s = Fn2589(m, a0<<2+12)
	a = m.M
	if s == 0 {
		cL = Fn4493(m)
		a = m.M
		n = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19610276
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < a1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = a1 + 1
Q:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 1
	X = s
	goto N
O:
	a0 = b
	goto P
A:
	if r == 2 {
		goto R
	}
	bn = e
S:
	g = bn
	I = aa | Z
	goto h
z:
	if r == 2 {
		goto T
	}
	bm = b
U:
	g = bm
	I = aa & Z
	goto h
T:
	bm = e
	goto U
R:
	bn = b
	goto S
B:
	if k < 536870909 {
		goto V
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cQ, 16845704)
	a = m.M
	d = cP
o:
	if d != 0 {
		goto W
	}
	if c == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	L = 0
	if f == L {
		i = L
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		i = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		i = L
		goto a
	}
	Fn2323(m, f)
	a = m.M
	return 0
W:
	if l1 == 38 {
		goto X
	}
	if l1 == 124 {
		goto Y
	}
	if b == 0 {
		goto p
	}
	if b == 1 {
		bF = 0
		goto Z
	}
	bA = 0
	u = bA
	bB = bA
aa:
	bC = d + u
	ac = 12
	bD = o + u
	cW = *(*int32)(unsafe.Add(a, uint32(bD+ac)))
	bE = h + u
	cX = *(*int32)(unsafe.Add(a, uint32(bE+ac)))
	*(*int32)(unsafe.Add(a, uint32(bC+ac))) = cW ^ cX
	ad = 16
	cY = *(*int32)(unsafe.Add(a, uint32(bD+ad)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bE+ad)))
	*(*int32)(unsafe.Add(a, uint32(bC+ad))) = cY ^ cZ
	ae = bB + 2
	if b&536870910 != ae {
		u = u + 8
		bB = ae
		goto aa
	}
	if b&1 == 0 {
		goto p
	}
	bF = ae
Z:
	af = 12
	ag = bF << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(o+af+ag)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h+af+ag)))
	*(*int32)(unsafe.Add(a, uint32(d+af+ag))) = c0 ^ c1
p:
	if r != 2 {
		j = b
		goto b
	}
	if uint32(g) <= uint32(b) {
		goto c
	}
	ah = (g - b) & 3
	if ah == 0 {
		ak = b
		goto ab
	}
	bG = 2
	bH = b<<(uint(bG)%32) + 12
	ai = h + bH
	aj = d + bH
	bI = ah << (uint(bG) % 32)
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2 ^ 1073741823
	bJ = 4
	bK = bI + -4
	if bK != 0 {
		ai = ai + bJ
		aj = aj + bJ
		bI = bK
		goto ac
	}
	ak = b + ah
ab:
	if 4294967292 < uint32(b-g) {
		goto c
	}
	bL = ak << 2
	al = h
	am = d
	bM = g - ak
ad:
	N = am + bL
	bN = 12
	O = al + bL
	c3 = *(*int32)(unsafe.Add(a, uint32(O+bN)))
	P = 1073741823
	*(*int32)(unsafe.Add(a, uint32(N+bN))) = c3 ^ P
	Q = 16
	c4 = *(*int32)(unsafe.Add(a, uint32(O+Q)))
	*(*int32)(unsafe.Add(a, uint32(N+Q))) = c4 ^ P
	bO = 20
	c5 = *(*int32)(unsafe.Add(a, uint32(O+bO)))
	*(*int32)(unsafe.Add(a, uint32(N+bO))) = c5 ^ P
	bP = 24
	c6 = *(*int32)(unsafe.Add(a, uint32(O+bP)))
	*(*int32)(unsafe.Add(a, uint32(N+bP))) = c6 ^ P
	bQ = bM + -4
	if bQ != 0 {
		al = al + Q
		am = am + Q
		bM = bQ
		goto ad
	}
c:
	if I == 0 {
		goto q
	}
	b6 = d + 12
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(b6+g<<(uint(b7)%32)))) = 1073741823
	b8 = d + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 - b9&3 | b9&-8
	if g != 0 {
		goto ae
	}
	ci = 0
	cj = 1
af:
	ck = b6 + ci<<2
	dl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = (cj + (dl ^ -1)) & 1073741823
q:
	if c == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	ay = d + 8
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = int32(uint32(cp) >> 3)
	if az == 0 {
		goto r
	}
	cq = 3
	cr = az << 2
	S = 0
	aA = az<<(uint(cq)%32) | cp&cq
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(ay+cr+S)))
	if dm != 0 {
		goto ah
	}
	cs = S + -4
	if cr+cs != 0 {
		S = cs
		aA = aA + -8
		goto ag
	}
	ct = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ct
r:
	dn = Fn1803(m, d)
	a = m.M
	i = dn
	goto a
V:
	cR = base.B2i32(1 < uint32(k))
	if 1 < uint32(k) {
		goto s
	}
	cS = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	if K == cS {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15]))) = cU + -1
	Fn2386(m, K)
	a = m.M
	ab = K
aj:
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = k<<3 | base.B2i32(k == 0)
	d = ab
	goto o
s:
	if 1 < uint32(k) {
		goto ak
	}
	bu = 1
al:
	t = Fn2589(m, bu<<2+12)
	a = m.M
	if t == 0 {
		cV = Fn4493(m)
		a = m.M
		d = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19610276
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bv {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bv + 1
am:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 1
	ab = t
	goto aj
ak:
	bu = k
	goto al
b:
	if uint32(g) <= uint32(j) {
		goto c
	}
	b3 = (g - j) << 2
	if b3 == 0 {
		goto c
	}
	b4 = j << 2
	b5 = 12
	base.MemoryCopy(m, d+b4+b5, h+b4+b5, b3)
	goto c
X:
	if b != 0 {
		goto an
	}
	j = 0
	goto b
Y:
	if b == 0 {
		j = 0
		goto b
	}
	if b == 1 {
		bW = 0
		goto ao
	}
	bR = 0
	v = bR
	bS = bR
ap:
	bT = d + v
	an = 12
	bU = o + v
	c7 = *(*int32)(unsafe.Add(a, uint32(bU+an)))
	bV = h + v
	c8 = *(*int32)(unsafe.Add(a, uint32(bV+an)))
	*(*int32)(unsafe.Add(a, uint32(bT+an))) = c7 | c8
	ao = 16
	c9 = *(*int32)(unsafe.Add(a, uint32(bU+ao)))
	da = *(*int32)(unsafe.Add(a, uint32(bV+ao)))
	*(*int32)(unsafe.Add(a, uint32(bT+ao))) = c9 | da
	ap = bS + 2
	if b&536870910 != ap {
		v = v + 8
		bS = ap
		goto ap
	}
	if b&1 == 0 {
		j = b
		goto b
	}
	bW = ap
ao:
	aq = 12
	ar = bW << 2
	db = *(*int32)(unsafe.Add(a, uint32(o+aq+ar)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+aq+ar)))
	*(*int32)(unsafe.Add(a, uint32(d+aq+ar))) = db | dc
	j = b
	goto b
an:
	if b == 1 {
		b2 = 0
		goto aq
	}
	bX = 0
	w = bX
	bY = bX
ar:
	bZ = d + w
	as = 12
	b0 = o + w
	dd = *(*int32)(unsafe.Add(a, uint32(b0+as)))
	b1 = h + w
	de = *(*int32)(unsafe.Add(a, uint32(b1+as)))
	*(*int32)(unsafe.Add(a, uint32(bZ+as))) = dd & de
	at = 16
	df = *(*int32)(unsafe.Add(a, uint32(b0+at)))
	dg = *(*int32)(unsafe.Add(a, uint32(b1+at)))
	*(*int32)(unsafe.Add(a, uint32(bZ+at))) = df & dg
	au = bY + 2
	if b&536870910 != au {
		w = w + 8
		bY = au
		goto ar
	}
	if b&1 == 0 {
		j = b
		goto b
	}
	b2 = au
aq:
	av = 12
	aw = b2 << 2
	dh = *(*int32)(unsafe.Add(a, uint32(o+av+aw)))
	di = *(*int32)(unsafe.Add(a, uint32(h+av+aw)))
	*(*int32)(unsafe.Add(a, uint32(d+av+aw))) = dh & di
	j = b
	goto b
ae:
	ca = 1
	x = d + 16
	cb = 0
	cc = ca
as:
	cd = x + -4
	dj = *(*int32)(unsafe.Add(a, uint32(cd)))
	R = 1073741823
	ce = dj ^ R + cc
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce & R
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	cf = 30
	cg = dk ^ R + int32(uint32(ce)>>(uint(cf)%32))
	*(*int32)(unsafe.Add(a, uint32(x))) = cg & R
	ch = int32(uint32(cg) >> (uint(cf) % 32))
	ax = cb + 2
	if (g+ca)&1073741822 != ax {
		x = x + 8
		cb = ax
		cc = ch
		goto as
	}
	if g&1 != 0 {
		goto q
	}
	ci = ax
	cj = ch
	goto af
ah:
	if S == 0 {
		goto r
	}
	ct = aA
	goto ai
}
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var df, A, aQ, dg, dh, di, dj, aR, h, dk, dl, B, Z, aS, aT, aU int32
	var c, dm, aa, dn, aV, C, do, aW, aX, aY, ab, aZ, a0, a1, a2, dp int32
	var a3, ac, n, a4, dq, dr, a5, ds, dt, a6, a7, du, dv, ad, a8, a9 int32
	var ba, bb, dw, ae, dx, r, bc, D, s, af, t, bd, i, dy, dz, dA int32
	var dB, E, F, dC, dD, be, u, dE, bf, ag, j, bg, bh, bi, bj, bk int32
	var bl, G, H, bm, bn, bo, bp, ah, bq, br, k, d, dF, dG, dH, dI int32
	var I, J, dJ, dK, bs, v, dL, bt, ai, g, bu, bv, aj, bw, bx, ak int32
	var al, by, bz, bA, bB, bC, bD, bE, am, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, an, ao, bO, w, b, ap, bP, aq, bQ, bR, ar, K, dM, bS int32
	var bT, bU, bV, l, as, bW, at, bX, bY, au, L, dN, bZ, b0, x, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, av, b9, aw, ca, cb, ax, N, dO, cc int32
	var cd, ce, cf, cg, O, dP, ch, ci, cj, ay, e, ck, P, o, az, cl int32
	var dQ, Q, cm, cn, aA, co, dR, R, cp, cq, dS, cr, aB, cs, aC, ct int32
	var cu, cv, cw, dT, cx, aD, p, cy, dU, dV, cz, dW, dX, cA, cB, cC int32
	var cD, dY, S, aE, dZ, d0, T, d1, cE, y, cF, d2, U, aF, d3, d4 int32
	var V, d5, cG, z, cH, d6, d7, f int32
	var aG, cI, cJ, aH, cK, W, cL, aI, cM, cN, aJ, cO, cP, aK, cQ, X float64
	var cR, Y, d8, d9, aL, cS, cT float64
	var aM, cU, ea, cV, eb, cW, cX, aN, cY, ec, cZ, c0, aO, c1, ed, c2 int64
	var ee, ef, c3, eg, eh, c4, ei, q, c5, c6, ej, c7, c8, ek, c9, da int64
	var aP, db, el, dc, dd, de int64
	_, _, _, _ = dA, dE, dH, dL
	df = m.G0
	A = df - 16
	m.G0 = A
	aQ = 19620436
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+87))))
	if dh&1 == 0 {
		f = aQ
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if dj&1 == 0 {
		f = aQ
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = int32(uint32(aR) >> 3)
	if h != 0 {
		goto y
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, dl, 16851257)
	a = m.M
	f = dk
a:
	m.G0 = A + 16
	return f
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = 3
	aS = 2
	aT = base.B2i32(B&Z == aS) ^ base.B2i32(aR&Z == aS)
	aU = 1
	c = int32(uint32(B) >> (uint(Z) % 32))
	switch c {
	case 0:
		goto d
	case 1:
		aa = aU
		goto f
	case 2:
		goto z
	default:
	}
	aa = 0
f:
	switch h + -1 {
	case 0:
		aV = aU
		goto g
	case 1:
		goto A
	default:
	}
B:
	ad = c - h
	if 71582787 < ad {
		goto b
	}
	if ad < -71582787 {
		goto d
	}
	a8 = 12
	a9 = l1 + a8
	ba = 2
	bb = -4
	dw = *(*int32)(unsafe.Add(a, uint32(a9+h<<(uint(ba)%32)+bb)))
	ae = l0 + a8
	dx = *(*int32)(unsafe.Add(a, uint32(ae+c<<(uint(ba)%32)+bb)))
	r = base.I32_clz(dw) + (ad*30 - base.I32_clz(dx))
	if 1024 < r {
		goto b
	}
	if r < -1075 {
		goto d
	}
	bc = -1021
	if bc < r {
		goto C
	}
	D = bc
D:
	s = D + -55
	if 55 < r {
		goto E
	}
	af = 55 - D
	t = base.I32_div_u_s(af, int32(30))
	bd = t + c
	i = bd + 1
	if i < 536870909 {
		goto F
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dz, 16845704)
	a = m.M
	j = dy
h:
	if j != 0 {
		goto G
	}
	f = 0
	goto a
H:
	f = 0
	goto a
b:
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d7, 16800053)
	a = m.M
	f = d6
	goto a
d:
	if aT != 0 {
		goto I
	}
	cT = float64(0)
J:
	d2 = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	if aF == d2 {
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18]))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19]))) = d4 + -1
	z = aF
i:
	Fn2386(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = cT
	cH = z
L:
	f = cH
	goto a
z:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aa = base.B2i32(uint32(dm) < 8388608)
	goto f
j:
	if aT != 0 {
		goto M
	}
	cS = aL
N:
	dY = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	if aE == dY {
		goto O
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))) = d0 + -1
	y = aE
k:
	Fn2386(m, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y+8))) = cS
	cF = y
P:
	f = cF
	goto a
g:
	if aa&aV != 1 {
		goto B
	}
	C = c + -1
	do = *(*int32)(unsafe.Add(a, uint32(l0+C<<2+12)))
	aG = base.F64_convert_i32_u(do)
	if uint32(B) < 16 {
		aI = aG
		goto l
	}
	aW = 0
	aX = base.B2i32(C != aW)
	aY = (c - aX) & 3
	if aY == aW {
		ac = C
		aH = aG
		goto Q
	}
	ab = c<<2 + l0 + 4
	aZ = aY
	a0 = C
	cI = aG
R:
	a1 = -1
	a2 = a0 + a1
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	cJ = base.F64_add(base.F64_mul(cI, float64(1.073741824e+09)), base.F64_convert_i32_u(dp))
	a3 = aZ + a1
	if a3 != 0 {
		ab = ab + -4
		aZ = a3
		a0 = a2
		cI = cJ
		goto R
	}
	ac = a2
	aH = cJ
Q:
	if 4294967292 < uint32(aX-c) {
		aI = aH
		goto l
	}
	n = ac<<2 + l0 + -4
	a4 = ac + 4
	cK = aH
S:
	W = float64(1.073741824e+09)
	dq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dr = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a5 = 4
	ds = *(*int32)(unsafe.Add(a, uint32(n+a5)))
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	cL = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(cK, W), base.F64_convert_i32_u(dq)), W), base.F64_convert_i32_u(dr)), W), base.F64_convert_i32_u(ds)), W), base.F64_convert_i32_u(dt))
	a6 = a4 + -4
	if a5 < a6 {
		n = n + -16
		a4 = a6
		cK = cL
		goto S
	}
	aI = cL
l:
	a7 = l1 + 12
	du = *(*int32)(unsafe.Add(a, uint32(a7+h<<2+-4)))
	cM = base.F64_convert_i32_u(du)
	if h == 1 {
		cN = cM
		goto T
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	cN = base.F64_add(base.F64_mul(cM, float64(1.073741824e+09)), base.F64_convert_i32_u(dv))
T:
	aL = base.F64_div(aI, cN)
	goto j
A:
	dn = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aV = base.B2i32(uint32(dn) < 8388608)
	goto g
C:
	D = r
	goto D
c:
	ap = b + 8
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = int32(uint32(bP) >> 3)
	if aq == 0 {
		goto m
	}
	bQ = 3
	bR = aq << 2
	ar = aq<<(uint(bQ)%32) | bP&bQ
	K = 0
U:
	dM = *(*int32)(unsafe.Add(a, uint32(ap+bR+K)))
	if dM != 0 {
		goto V
	}
	bS = K + -4
	if bR+bS != 0 {
		ar = ar + -8
		K = bS
		goto U
	}
	bT = 1
W:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
m:
	if h != 1 {
		goto X
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bV = 3
	l = (1 - bU&bV) * int32(uint32(bU)>>(uint(bV)%32))
	if 0 < l {
		goto Y
	}
	as = b + 8
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = int32(uint32(bW) >> 3)
	if at == 0 {
		goto e
	}
	bX = 3
	bY = at << 2
	au = at<<(uint(bX)%32) | bW&bX
	L = 0
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(as+bY+L)))
	if dN != 0 {
		goto aa
	}
	bZ = L + -4
	if bY+bZ != 0 {
		au = au + -8
		L = bZ
		goto Z
	}
	b0 = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(as))) = b0
e:
	ay = w
	e = b
n:
	ck = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = int32(uint32(ck) >> 3)
	o = P + -1
	az = e + 12
	cl = az + o<<2
	dQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	Q = o*30 - base.I32_clz(dQ) + 32
	cm = -966 - D
	if cm < Q {
		goto ac
	}
	cn = cm
ad:
	aA = cn + -54
	co = int32(1) << (uint(aA) % 32)
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	R = dR | ay
	if co&R == 0 {
		cq = R
		goto ae
	}
	if int32(int64(int32(3)<<(uint(aA)%32))+int64(int32(-1)))&R != 0 {
		goto af
	}
	cp = 0
ag:
	cq = cp + R
ae:
	*(*int32)(unsafe.Add(a, uint32(az))) = cq & (int32(-2) << (uint(aA) % 32))
	dS = *(*int32)(unsafe.Add(a, uint32(cl)))
	aJ = base.F64_convert_i32_u(dS)
	if uint32(ck) < 16 {
		Y = aJ
		goto o
	}
	cr = 1
	if o < cr {
		goto ah
	}
	aB = cr
ai:
	cs = (P - aB) & 3
	if cs == 0 {
		aD = o
		aK = aJ
		goto aj
	}
	aC = P<<2 + e + 4
	ct = cs
	cu = o
	cO = aJ
ak:
	cv = -1
	cw = cu + cv
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	cP = base.F64_add(base.F64_mul(cO, float64(1.073741824e+09)), base.F64_convert_i32_u(dT))
	cx = ct + cv
	if cx != 0 {
		aC = aC + -4
		ct = cx
		cu = cw
		cO = cP
		goto ak
	}
	aD = cw
	aK = cP
aj:
	if 4294967292 < uint32(aB-P) {
		Y = aK
		goto o
	}
	p = aD<<2 + e + -4
	cy = aD + 4
	cQ = aK
al:
	X = float64(1.073741824e+09)
	dU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	dV = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cz = 4
	dW = *(*int32)(unsafe.Add(a, uint32(p+cz)))
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	cR = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(cQ, X), base.F64_convert_i32_u(dU)), X), base.F64_convert_i32_u(dV)), X), base.F64_convert_i32_u(dW)), X), base.F64_convert_i32_u(dX))
	cA = cy + -4
	if cz < cA {
		p = p + -16
		cy = cA
		cQ = cR
		goto al
	}
	Y = cR
o:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	cD = Q + s
	if cD < 1024 {
		goto am
	}
	if cD != 1024 {
		goto b
	}
	d8 = Fn9450(m, float64(1), Q)
	a = m.M
	if base.F64_eq(Y, d8) != 0 {
		goto b
	}
am:
	d9 = Fn9450(m, Y, s)
	a = m.M
	aL = d9
	goto j
E:
	k = base.I32_div_u_s(s, int32(30))
	d = c - k
	if d < 536870909 {
		goto an
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dG, 16845704)
	a = m.M
	g = dF
q:
	if g != 0 {
		goto ao
	}
	f = 0
	goto a
G:
	if uint32(af) < 30 {
		goto r
	}
	bg = 1
	if uint32(bg) < uint32(t) {
		goto ap
	}
	bh = bg
aq:
	bi = bh << 2
	if bi == 0 {
		goto r
	}
	base.MemoryFill(m, j+12, int32(0), bi)
r:
	bj = t << 2
	bk = j + 12
	aM = base.I64_extend_i32_u(af - t*30)
	if c != 1 {
		goto ar
	}
	bq = 0
	cY = 0
as:
	br = bq << 2
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(ae+br))))
	cZ = ec<<(uint(aM)%64) | cY
	*(*int32)(unsafe.Add(a, uint32(bk+bj+br))) = base.I32_wrap_i64(cZ) & 1073741823
	c0 = int64(uint64(cZ) >> 30)
at:
	*(*uint32)(unsafe.Add(a, uint32(bk+bd<<2))) = uint32(c0)
	w = 0
	b = j
	goto c
F:
	dA = base.B2i32(1 < uint32(i))
	if 1 < uint32(i) {
		goto s
	}
	dB = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if F == dB {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))) = dD + -1
	Fn2386(m, F)
	a = m.M
	ag = F
au:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = i<<3 | base.B2i32(i == 0)
	j = ag
	goto h
s:
	if 1 < uint32(i) {
		goto av
	}
	be = 1
aw:
	u = Fn2589(m, be<<2+12)
	a = m.M
	if u == 0 {
		dE = Fn4493(m)
		a = m.M
		j = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bf + 1
ax:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	ag = u
	goto au
av:
	be = i
	goto aw
ap:
	bh = t
	goto aq
ar:
	bl = 16
	G = l0 + bl
	H = bj + j + bl
	bm = 0
	cU = 0
ay:
	bn = -4
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(G+bn))))
	cV = ea<<(uint(aM)%64) | cU
	bo = 1073741823
	*(*int32)(unsafe.Add(a, uint32(H+bn))) = base.I32_wrap_i64(cV) & bo
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	cW = 30
	cX = eb<<(uint(aM)%64) | int64(uint64(cV)>>(uint(cW)%64))
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(cX) & bo
	aN = int64(uint64(cX) >> (uint(cW) % 64))
	bp = 8
	ah = bm + 2
	if c&536870910 != ah {
		G = G + bp
		H = H + bp
		bm = ah
		cU = aN
		goto ay
	}
	if B&8 == 0 {
		c0 = aN
		goto at
	}
	bq = ah
	cY = aN
	goto as
ao:
	if d < 1 {
		goto t
	}
	bu = -1
	bv = s - k*30
	aj = int32(int64(bu<<(uint(bv)%32)) ^ int64(bu))
	aO = base.I64_extend_i32_u(bv)
	if c == k+1 {
		bJ = d
		bK = 0
		goto az
	}
	bw = 2
	bx = c << (uint(bw) % 32)
	ak = l0
	al = g - k<<(uint(bw)%32)
	by = d
	bz = 0
	bA = d & 2147483646
aA:
	bB = al + bx
	bC = 8
	c1 = 30
	bD = ak + bx
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(bD+bC))))
	c2 = base.I64_extend_i32_u(bz)<<(uint(c1)%64) | ed
	ee = int64(uint64(c2) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bB+bC))) = uint32(ee)
	bE = 4
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(bD+bE))))
	c3 = base.I64_extend_i32_u(base.I32_wrap_i64(c2)&aj)<<(uint(c1)%64) | ef
	eg = int64(uint64(c3) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bB+bE))) = uint32(eg)
	am = base.I32_wrap_i64(c3) & aj
	bF = -8
	bG = -2
	bH = by + bG
	bI = bA + bG
	if bI != 0 {
		ak = ak + bF
		al = al + bF
		by = bH
		bz = am
		bA = bI
		goto aA
	}
	if d&1 == 0 {
		bN = am
		goto aB
	}
	bJ = bH
	bK = am
az:
	bL = 2
	bM = bJ<<(uint(bL)%32) + -4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(ae+k<<(uint(bL)%32)+bM))))
	c4 = base.I64_extend_i32_u(bK)<<30 | eh
	ei = int64(uint64(c4) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(g+12+bM))) = uint32(ei)
	bN = base.I32_wrap_i64(c4) & aj
aB:
	if bN == 0 {
		goto t
	}
	w = 1
	b = g
	goto c
an:
	dH = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto u
	}
	dI = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if J == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = dK + -1
	Fn2386(m, J)
	a = m.M
	ai = J
aC:
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = d<<3 | base.B2i32(d == 0)
	g = ai
	goto q
u:
	if 1 < uint32(d) {
		goto aD
	}
	bs = 1
aE:
	v = Fn2589(m, bs<<2+12)
	a = m.M
	if v == 0 {
		dL = Fn4493(m)
		a = m.M
		g = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19610276
	bt = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bt + 1
aF:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	ai = v
	goto aC
aD:
	bs = d
	goto aE
t:
	if !(30 <= uint32(s)) {
		w = 0
		b = g
		goto c
	}
	an = k<<2 + l0 + 8
	ao = k
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(ao) < 2 {
		goto aH
	}
	if bO == 0 {
		an = an + -4
		ao = ao + -1
		goto aG
	}
aH:
	w = base.B2i32(bO != 0)
	b = g
	goto c
V:
	if K == 0 {
		goto m
	}
	bT = ar
	goto W
X:
	ce = Fn1852(m, b, l1, A+12)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		goto v
	}
	Fn2323(m, b)
	a = m.M
v:
	if ce == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(O+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto w
	}
	Fn2323(m, O)
	a = m.M
w:
	if dP&3 == 1 {
		goto aI
	}
	cj = 1
aJ:
	ay = cj
	e = ce
	goto n
Y:
	q = int64(*(*uint32)(unsafe.Add(a, uint32(a9))))
	if l == 1 {
		b7 = l
		db = 0
		goto aK
	}
	x = l<<2 + b + 8
	b1 = l & 2147483646
	b2 = l
	c5 = 0
aL:
	c6 = 30
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	c7 = c5<<(uint(c6)%64) | ej
	c8 = base.I64_div_u_s(c7, q)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(c8)
	b3 = x + -4
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	c9 = (c7-c8*q)<<(uint(c6)%64) | ek
	da = base.I64_div_u_s(c9, q)
	*(*uint32)(unsafe.Add(a, uint32(b3))) = uint32(da)
	aP = c9 - da*q
	b4 = -2
	b5 = b2 + b4
	b6 = b1 + b4
	if b6 != 0 {
		x = x + -8
		b1 = b6
		b2 = b5
		c5 = aP
		goto aL
	}
	if l&1 == 0 {
		de = aP
		goto aM
	}
	b7 = b5
	db = aP
aK:
	b8 = b + 12 + b7<<2 + -4
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	dc = db<<30 | el
	dd = base.I64_div_u_s(dc, q)
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(dd)
	de = dc - dd*q
aM:
	av = b + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = int32(uint32(b9) >> 3)
	if aw == 0 {
		goto x
	}
	ca = 3
	cb = aw << 2
	ax = aw<<(uint(ca)%32) | b9&ca
	N = 0
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(av+cb+N)))
	if dO != 0 {
		goto aO
	}
	cc = N + -4
	if cb+cc != 0 {
		ax = ax + -8
		N = cc
		goto aN
	}
	cd = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(av))) = cd
x:
	if de != 0 {
		ay = 1
		e = b
		goto n
	}
	goto e
aa:
	if L == 0 {
		goto e
	}
	b0 = au
	goto ab
aO:
	if N == 0 {
		goto x
	}
	cd = ax
	goto aP
aI:
	cj = w
	goto aJ
ac:
	cn = Q
	goto ad
af:
	cp = co
	goto ag
ah:
	aB = o
	goto ai
M:
	cS = base.F64_neg(aL)
	goto N
O:
	T = Fn2589(m, 16)
	a = m.M
	if T == 0 {
		d1 = Fn4493(m)
		a = m.M
		cF = d1
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 19603868
	cE = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cE {
		y = T
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cE + 1
	y = T
	goto k
I:
	cT = math.Float64frombits(uint64(0x8000000000000000))
	goto J
K:
	V = Fn2589(m, 16)
	a = m.M
	if V == 0 {
		d5 = Fn4493(m)
		a = m.M
		cH = d5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 19603868
	cG = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cG {
		z = V
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cG + 1
	z = V
	goto i
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, bS, b, T, r, c, bT, aB, aC, bU, U, A, V, bV, aD, aE int32
	var F, aF, aG, u, aH, aI, G, aJ, aK, aL, aM, aN, aO, aP, s, W int32
	var aQ, aR, bW, bX, bY, aS, X, aT, aU, bZ, b0, B, H, I, J, Y int32
	var Z, aV, b1, aa, ab, f, o, l, aW, b2, b3, b4, b5, b6, ac, b7 int32
	var b8, b9, aX, ca, cb, cc, cd, ce, aY, cf, cg, ch, ci, cj, aZ, ck int32
	var cl, cm, cn, co, a0, cp, cq, cr, cs, ct, a1, cu, cv, cw, cx, cy int32
	var a2, cz, cA, cB, cC, cD, a3, cE, cF, cG, cH, cI, C, cJ, p, a4 int32
	var ad, a5, ae, q, a6, af, g, h, i, cK, a7, ag, ah, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, K, cU, L, a8, a9, cV, cW, cX, ai, cY int32
	var cZ, N, c0, O, ba, bb, c1, c2, c3, aj, ak, bc, c4, bd, c5, al int32
	var c6, c7, c8, c9, da, be, db, bf, am, dc, v, j, an, bg, bh, P int32
	var dd, bi, de, df, dg, bj, bk, bl, w, ao, e, ap, bm, aq, ar, bn int32
	var bo, bp, as, bq, dh, br, at, au, bs, di, dj, dk, dl, dm, bt, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, av, dy, D, dz, dA, bu int32
	var bv, t, dB, dC, Q, bw, bx, by, bz, dD, R, aw, bA, bB, x, dE int32
	var S, ax, bC, bD, bE, bF, y, bG, bH, d, bI, bJ, ay, bK, bL, bM int32
	var bN, bO, bP, z int32
	var bQ, bR, n, dF, k, az, E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b5, b9, ce, cj, co, ct, cy, cD, cI, cO, cS, cX, c3, c8, c9, dg
	_, _, _ = ds, dv, dx
	aA = 0
	bS = m.G0
	b = bS - 400
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn2348(m, l1, 16898845)
	a = m.M
	if r == aA {
		z = aA
		goto d
	}
	c = Fn3380(m, r, 0)
	a = m.M
	if c != 0 {
		goto K
	}
	d = 0
a:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto n
	}
	Fn2323(m, r)
	a = m.M
n:
	ay = 0
	if d == ay {
		z = ay
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		z = ay
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	bM = 0
	if bL != 0 {
		z = bM
		goto d
	}
	bN = bM
	bO = d
L:
	Fn2323(m, bO)
	a = m.M
	bP = bN
M:
	z = bP
d:
	m.G0 = b + 400
	return z
K:
	if l2 == 3 {
		goto o
	}
	if l2 == 1013 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 1013
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l2
	bT = 0
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	aC = b + 256
	bU = m.G0
	U = bU - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aC
	A = Fn3324(m, 16999962, aC)
	a = m.M
	if A != 0 {
		goto N
	}
	G = -1
i:
	m.G0 = U + 16
	if G != 0 {
		d = bT
		goto a
	}
o:
	aJ = l3 + 48
	aK = l3 + 44
	aL = l3 + 40
	aM = l3 + 32
	aN = l3 + 28
	aO = l3 + 24
	aP = l3 + 20
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = s
	if l0 == s {
		goto O
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b+380))) = W
	*(*int32)(unsafe.Add(a, uint32(b+372))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = 3
	aQ = b + 316
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+312))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b+376))) = uint8(W)
	*(*uint16)(unsafe.Add(a, uint32(b+384))) = uint16(W)
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b+356))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b+364))) = bQ
	aR = b + 377
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bX = bW&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bX)
	B = b + 300
	H = b + 284
	I = b + 288
	J = b + 292
	Y = b + 304
	Z = b + 296
	aV = b + 308
P:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	b1 = Fn5516(m, b+312)
	a = m.M
	if b1 != 0 {
		goto Q
	}
	aa = 0
	az = 1
	a7 = aa
	ag = aa
	ah = aa
R:
	if l3 != 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if int32(uint32(cL)>>13)&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = Fn4454(m, cN, 16984882, b+96)
	a = m.M
	d = cM
	goto a
N:
	V = 0
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	if aB != 0 {
		goto S
	}
	aD = bV
T:
	aE = 0
	F = Fn3700(m, A, aD, 1, aE, aE)
	a = m.M
	if F != 0 {
		goto U
	}
	u = -1
j:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		G = u
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		G = u
		goto i
	}
	Fn2323(m, A)
	a = m.M
	G = u
	goto i
U:
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		u = V
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		u = V
		goto j
	}
	Fn2323(m, F)
	a = m.M
	u = V
	goto j
S:
	aD = aB
	goto T
O:
	bY = *(*int32)(unsafe.Add(a, uint32(l3+36)))
	aS = 1
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b+380))) = X
	*(*int32)(unsafe.Add(a, uint32(b+372))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+320))) = aS
	aT = b + 316
	*(*int32)(unsafe.Add(a, uint32(aT))) = bY
	*(*int32)(unsafe.Add(a, uint32(b+312))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b+376))) = uint8(X)
	*(*uint16)(unsafe.Add(a, uint32(b+384))) = uint16(X)
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b+356))) = bR
	*(*int64)(unsafe.Add(a, uint32(b+364))) = bR
	aU = b + 377
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	b0 = bZ&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(b0)
	B = aN
	H = aJ
	I = aK
	J = aL
	Y = aO
	Z = aM
	aV = aP
	goto P
Q:
	ab = 0
	n = 1
	f = ab
	o = ab
	l = ab
V:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	switch aW + -84 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 23, 24:
		k = n
		g = f
		h = o
		i = l
		goto b
	case 16:
		goto Z
	case 17:
		goto aa
	case 18:
		goto ab
	case 19:
		goto ac
	case 20:
		goto ad
	case 21:
		goto ae
	case 22:
		goto af
	case 25:
		goto ag
	case 26:
		goto ah
	default:
	}
	if aW != 65535 {
		k = n
		g = f
		h = o
		i = l
		goto b
	}
	d = 0
	goto a
ai:
	az = k
	a7 = g
	ag = h
	ah = i
	goto R
b:
	cK = Fn5516(m, b+312)
	a = m.M
	if cK != 0 {
		n = k
		f = g
		o = h
		l = i
		goto V
	}
	goto ai
ag:
	C = *(*int32)(unsafe.Add(a, uint32(b)+392))
	cJ = m.G0
	p = cJ - 64
	m.G0 = p
	if C != 0 {
		goto aj
	}
	Fn5142(m, c, 16851973, 0)
	a = m.M
c:
	af = -1
q:
	m.G0 = p + 64
	if af < 0 {
		d = 0
		goto a
	}
	k = n
	g = f
	h = o
	i = l
	goto b
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cE == a3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[11]))
	cI = Fn4454(m, cH, 16907445, b+128)
	a = m.M
	d = cG
	goto a
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cz == a2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	cA = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	cD = Fn4454(m, cC, 16848146, b+240)
	a = m.M
	d = cB
	goto a
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cu == a1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	cv = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[11]))
	cy = Fn4454(m, cx, 16891363, b+224)
	a = m.M
	d = cw
	goto a
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cp == a0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	cq = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[11]))
	ct = Fn4454(m, cs, 16821503, b+208)
	a = m.M
	d = cr
	goto a
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ck == aZ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cl
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[11]))
	co = Fn4454(m, cn, 16883400, b+192)
	a = m.M
	d = cm
	goto a
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cf == aY {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	cg = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	cj = Fn4454(m, ci, 16935914, b+176)
	a = m.M
	d = ch
	goto a
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ca == aX {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	cb = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	ce = Fn4454(m, cd, 16898111, b+160)
	a = m.M
	d = cc
	goto a
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l3 == 0 {
		k = n
		g = f
		h = ac
		i = l
		goto b
	}
	if l3 == ac {
		k = n
		g = f
		h = ac
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	b9 = Fn4454(m, b8, 16882895, b+144)
	a = m.M
	d = b7
	goto a
Y:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	k = dF
	g = f
	h = o
	i = l
	goto b
X:
	if l3 != 0 {
		k = n
		g = f
		h = o
		i = l
		goto b
	}
	if f == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[11]))
	b5 = Fn4454(m, b4, 16802428, b+112)
	a = m.M
	d = b3
	goto a
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	k = n
	g = f
	h = o
	i = b2
	goto b
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	k = n
	g = b6
	h = o
	i = l
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	k = n
	g = f
	h = o
	i = l
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY
	k = n
	g = f
	h = o
	i = l
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	k = n
	g = f
	h = o
	i = l
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	k = n
	g = f
	h = o
	i = l
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	k = n
	g = f
	h = o
	i = l
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	k = n
	g = f
	h = o
	i = l
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	k = n
	g = f
	h = o
	i = l
	goto b
aj:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch a4 {
	case 0:
		af = a4
		goto q
	case 1:
		goto al
	default:
	}
	Fn5142(m, c, 16875356, 0)
	a = m.M
	goto c
al:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(C+2))))
	a5 = ad & 8
	if a5 == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ae == 0 {
		goto y
	}
	if ae != 51315440 {
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = 51315440
		*(*int32)(unsafe.Add(a, uint32(p)+48)) = ae
		Fn5142(m, c, 17004108, p+48)
		a = m.M
		goto c
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ad&1 == 0 {
		goto am
	}
	if q == 0 {
		goto z
	}
	if uint32(q&-65536) < 51314689 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = int32(uint32(q) >> 24)
	a6 = 16
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = int32(uint32(q)>>(uint(a6)%32)) & 255
	Fn5142(m, c, 17015740, p+a6)
	a = m.M
	goto c
k:
	if ad&6 != 4 {
		af = 0
		goto q
	}
	Fn5142(m, c, 16863772, 0)
	a = m.M
	goto c
am:
	if q == 0 {
		goto k
	}
	if q&-65536 == 51314688 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(uint32(q) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = int32(uint32(q)>>16) & 255
	Fn5142(m, c, 17015707, p)
	a = m.M
	goto c
z:
	if a5 == 0 {
		goto k
	}
	Fn5142(m, c, 16967247, 0)
	a = m.M
	goto c
an:
	if 50462719 < uint32(q) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = int32(uint32(q) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = int32(uint32(q)>>16) & 255
	Fn5142(m, c, 17015787, p+32)
	a = m.M
	goto c
p:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(-1 < cP) {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		cQ = 0
		cR = *(*int32)(unsafe.Add(a, _consts[11]))
		cS = Fn4454(m, cR, 16856260, b)
		a = m.M
		d = cQ
		goto a
	}
	if 2 < uint64(az) {
		goto A
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1:
		goto A
	case 2:
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, _consts[29]))
	if T == cT {
		goto e
	}
	K = 0
	cU = m.G0
	L = cU - 16
	m.G0 = L
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+3864)))
	if a9 < K {
		ai = K
		goto B
	}
	if a9 != 0 {
		goto ao
	}
	cV = Fn5357(m, a8, 256)
	a = m.M
	if cV == 0 {
		ai = K
		goto B
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	cW = *(*int32)(unsafe.Add(a, _consts[30]))
	cX = Fn4454(m, cW, 16807907, L)
	a = m.M
	ai = -1
B:
	m.G0 = L + 16
	if !(0 <= ai) {
		d = K
		goto a
	}
e:
	if ah == 0 {
		goto ap
	}
	ak = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	bc = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(c4+88)))
	if bd == bc {
		al = bc
		goto aq
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	al = c5
aq:
	if ak != 0 {
		goto ar
	}
	if al == 0 {
		goto as
	}
	d = 0
	goto a
A:
	cY = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if cY == 0 {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if T == cZ {
		goto e
	}
	N = 0
	c0 = m.G0
	O = c0 - 16
	m.G0 = O
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3864)))
	if bb < N {
		aj = N
		goto C
	}
	if bb != 0 {
		goto at
	}
	c1 = Fn5357(m, ba, 256)
	a = m.M
	if c1 == 0 {
		aj = N
		goto C
	}
at:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	c2 = *(*int32)(unsafe.Add(a, _consts[30]))
	c3 = Fn4454(m, c2, 16807907, O)
	a = m.M
	aj = -1
C:
	m.G0 = O + 16
	if aj < 0 {
		d = N
		goto a
	}
	goto e
D:
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap == 19619052 {
		goto au
	}
	bm = 19619052
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	if aq != 0 {
		goto av
	}
	ar = ap
aw:
	if ar != bm {
		goto ax
	}
	au = 1
E:
	if au == 0 {
		goto ay
	}
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bs
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e+32))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(e+36))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = dl
	if l3 == bs {
		bt = ag
		goto az
	}
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(dm)
	bt = l3
az:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(e+44))) = bt
aA:
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if av == 0 {
		goto aB
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == 0 {
		goto F
	}
	D = av
aC:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if dz&48 == 0 {
		goto aD
	}
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, dA, 16974061)
	a = m.M
	aw = -1
G:
	if aw != 0 {
		d = e
		goto a
	}
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA == 0 {
		goto aE
	}
	bB = -1
	x = Fn3310(m, bA)
	a = m.M
	if x == 0 {
		y = bB
		goto f
	}
	dE = Fn2355(m, e, 19700160, x)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if dE == 0 {
		goto aF
	}
	if 1073741823 < S {
		y = bB
		goto f
	}
	ax = -1
	bC = S + ax
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC == 0 {
		bF = ax
		goto H
	}
	y = ax
f:
	if y != 0 {
		d = e
		goto a
	}
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		bP = e
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH == 0 {
		bN = e
		bO = r
		goto L
	}
	z = e
	goto d
ap:
	v = 0
	j = Fn2863(m, 19619052, v)
	a = m.M
	if j == v {
		w = v
		goto g
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(j+17))) = E
	*(*int64)(unsafe.Add(a, uint32(j+12))) = E
	*(*int64)(unsafe.Add(a, uint32(j+28))) = E
	*(*int64)(unsafe.Add(a, uint32(j+36))) = E
	*(*int64)(unsafe.Add(a, uint32(j+44))) = E
	an = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = an
	if an != 0 {
		goto aG
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		w = v
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh == 0 {
		bl = v
		goto I
	}
	w = v
g:
	ao = w
aH:
	if ao != 0 {
		e = ao
		goto D
	}
	d = 0
	goto a
ar:
	if al == 0 {
		e = ak
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[11]))
	be = b + 80
	db = m.G0
	bf = 16
	am = db - bf
	m.G0 = am
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = be
	Fn4490(m, dc, da, 16854436, be)
	a = m.M
	m.G0 = am + bf
	d = ak
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[11]))
	c8 = Fn4454(m, c7, 16853997, b+64)
	a = m.M
	d = c6
	goto a
I:
	Fn2323(m, j)
	a = m.M
	w = bl
	goto g
aG:
	P = 0
	dd = Fn2263(m, j, an, r, P)
	a = m.M
	if dd == 0 {
		bi = j + 8
		de = *(*int32)(unsafe.Add(a, uint32(bi)))
		Fn1940(m, de)
		a = m.M
		Fn2390(m, j)
		a = m.M
		df = *(*int32)(unsafe.Add(a, uint32(bi)))
		dg = Fn2072(m, 2, df)
		a = m.M
		Fn4583(m, j)
		a = m.M
		ao = j
		goto aH
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		w = P
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		w = P
		goto g
	}
	bl = P
	goto I
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < dn {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if do != 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if dp != 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if dq == 0 {
		goto aI
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	dr = *(*int32)(unsafe.Add(a, _consts[11]))
	ds = Fn4454(m, dr, 16890577, b+16)
	a = m.M
	d = e
	goto a
m:
	au = at
	goto E
av:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if bp < 1 {
		at = bo
		goto m
	}
	as = aq + 16
	bq = bp
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if dh == bm {
		goto aK
	}
	br = bq + -1
	if br == 0 {
		at = bo
		goto m
	}
	as = as + 4
	bq = br
	goto aJ
aL:
	at = 0
	goto m
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(ar+128)))
	if bn != 0 {
		ar = bn
		goto aw
	}
	goto aL
aK:
	au = 1
	goto E
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(b+364)))
	if int32(uint32(dt)>>21)&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		du = *(*int32)(unsafe.Add(a, _consts[11]))
		dv = Fn4454(m, du, 16912904, b+32)
		a = m.M
		d = e
		goto a
	}
	if ag == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	dx = Fn4454(m, dw, 16912982, b+48)
	a = m.M
	d = e
	goto a
h:
	aw = R
	goto G
F:
	R = 0
	goto h
aD:
	bu = -1
	bv = 0
	t = Fn2236(m, D, e, r, bv)
	a = m.M
	if t == bv {
		R = bu
		goto h
	}
	Fn2390(m, t)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	dC = Fn2354(m, e, dB, t)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if dC == 0 {
		goto aM
	}
	if 1073741823 < Q {
		R = bu
		goto h
	}
	bw = -1
	bx = Q + bw
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		R = bw
		goto h
	}
	Fn2323(m, t)
	a = m.M
	aw = -1
	goto G
aM:
	if 1073741823 < Q {
		goto J
	}
	by = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto J
	}
	Fn2323(m, t)
	a = m.M
J:
	bz = D + 16
	dD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if dD != 0 {
		D = bz
		goto aC
	}
	goto F
H:
	Fn2323(m, x)
	a = m.M
	y = bF
	goto f
aF:
	if 1073741823 < S {
		y = 0
		goto f
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	bE = 0
	if bD != 0 {
		y = bE
		goto f
	}
	bF = bE
	goto H
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, b, bT, W, bU, bV, bW, aJ, bX, bY, bZ, b0, aK, aL, X, aM int32
	var aN, b1, Y, aO, aP, aQ, aR, aS, q, k, r, c, e, b2, b3, aT int32
	var b4, Z, aU, aa, b5, aV, aW, ab, b6, b7, b8, b9, aX, ca, cb, cc int32
	var aY, cd, ce, f, l, aZ, a0, ac, a1, a2, a3, ad, a4, cf, a5, a6 int32
	var a7, n, a8, cg, ae, a9, ch, ba, ci, af, bb, cj, ck, bc, ag, i int32
	var cl, h, cm, w, ah, ai, bd, s, be, cn, d, co, cp, x, bf, aj int32
	var bg, ak, cq, y, o, al, bh, bi, z, am, t, an, ao, cr, cs, ct int32
	var cu, bj, cv, cw, cx, cy, ap, aq, cz, A, B, bk, bl, ar, cA, bm int32
	var as, cB, bn, u, p, bo, at, bp, bq, br, cC, bs, cD, bt, j, cE int32
	var bu, bv, bw, au, v, bx, g, by, av, bz, bA, bB, bC, C, bD, bE int32
	var aw, cF, D int32
	var bF, cG, cH, bG, cI, bH, cJ, cK, bI, ax, cL, E, F, bJ, cM, cN int64
	var cO, ay, cP, cQ, cR, az, cS, G, H, bK, cT, cU, aA, cV, cW, cX int64
	var aB, cY, I, J, bL, cZ, aC, c0, bM, c1, c2, c3, c4, c5, c6, aD int64
	var c7, K, L, bN, c8, aE, c9, N, O, bO, da, aF, db, P, Q, bP int64
	var dc, aG, dd, R, S, bQ, T, de, aH, df, U, V, bR, dg, dh, aI int64
	var di, dj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, b5, b6, b7, b8, cp, cr, cs, ct, cu, cv, cw, cx, cy
	bS = m.G0
	b = bS - 112
	m.G0 = b
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bT != 0 {
		goto p
	}
	W = 8192
q:
	bU = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bU) < 2 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3+436)))
	bW = *(*int32)(unsafe.Add(a, _consts[33]))
	if bW != 0 {
		goto s
	}
	Fn2428(m, 19626680)
	a = m.M
s:
	aJ = 0
	bX = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(bV) < uint32(bX) {
		aK = aJ
		aL = aJ
		goto t
	}
r:
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	if bY != 0 {
		goto u
	}
	Fn2428(m, 19626460)
	a = m.M
u:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	aK = 1
	aL = base.B2i32(b0 != bZ)
t:
	X = W + 32767
	aM = 0
	if l1 != 0 {
		goto v
	}
	if l0 != 0 {
		goto w
	}
	aN = 128
x:
	aR = 4194304
	aS = aM
	q = X
	k = aN
y:
	r = k << 15
	c = Fn2456(m, r, aR, aS, base.B2i32(l0 != aM)|aL, aK, l2, b+68)
	a = m.M
	if c != 0 {
		goto z
	}
	D = 0
c:
	m.G0 = b + 112
	return D
p:
	W = 65536
	goto q
v:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if b1 != 0 {
		goto A
	}
	Y = 40959
B:
	aO = (W + 4186112) & 4194304
	aP = aO - X&98304 + l0
	if aP != 0 {
		goto C
	}
	aQ = 128
D:
	aR = l1
	aS = aO
	q = Y
	k = aQ
	goto y
w:
	aN = int32(uint32(X|32767+l0) >> 15)
	goto x
A:
	Y = 98303
	goto B
C:
	aQ = int32(uint32(Y|32767+aP) >> 15)
	goto D
z:
	e = int32(uint32(q) >> 15)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if b2 != 1 {
		goto E
	}
	bF = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	cN = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c))) = cO
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	ca = aX ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(ca)
	if aX != 0 {
		aY = 0
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[37]))
	if cb != 0 {
		goto G
	}
	Fn2428(m, 19626700)
	a = m.M
G:
	cc = *(*int32)(unsafe.Add(a, _consts[38]))
	aY = base.B2i32(-1 < cc)
F:
	cd = *(*int32)(unsafe.Add(a, uint32(l3+452)))
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c+40))) = ay
	cP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c+64))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = cQ
	*(*int64)(unsafe.Add(a, uint32(c+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = ay
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*uint8)(unsafe.Add(a, uint32(c+78))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	f = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	l = f + 352
	aZ = base.B2i32(19620544 <= uint32(l)) & base.B2i32(uint32(l) < 19624704)
	if r < 0 {
		goto H
	}
	if aZ == 0 {
		goto I
	}
	a0 = f + 368
	cR = *(*int64)(unsafe.Add(a, uint32(a0)))
	az = cR + 1
	*(*int64)(unsafe.Add(a, uint32(a0))) = az
	ac = f + 360
	cS = *(*int64)(unsafe.Add(a, uint32(ac)))
	G = cS
J:
	if az <= G {
		goto K
	}
	H = *(*int64)(unsafe.Add(a, uint32(ac)))
	if H == G {
		goto L
	}
	bK = H
M:
	*(*int64)(unsafe.Add(a, uint32(ac))) = bK
	if H != G {
		G = H
		goto J
	}
K:
	cT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT + 1
	n = 1
b:
	a8 = l3 + 432
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = cg + n
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	a9 = l3 + 436
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(ae) <= uint32(ch) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
N:
	ba = l3 + 440
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	af = ci + r
	*(*int32)(unsafe.Add(a, uint32(ba))) = af
	bb = l3 + 444
	cj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(af) <= uint32(cj) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = af
O:
	ck = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ck == 6 {
		goto e
	}
	if c == -1 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	if bc != 0 {
		ap = bc
		goto f
	}
	ag = 3988
	i = b + 88
	cl = m.G0
	h = cl - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(i))) = bM
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cm != 0 {
		goto P
	}
	w = 4096
Q:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(ah)
	if uint32(ag) < uint32(w^-1) {
		goto R
	}
	ai = ag
S:
	bd = 0
	s = Fn2453(m, ai, bd, 1, bd, h+15, h+14)
	a = m.M
	if s != 0 {
		goto T
	}
	d = 0
g:
	m.G0 = h + 16
	if d == 0 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d))) = c2
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c3
	cp = 0
	x = *(*int32)(unsafe.Add(a, _consts[39]))
	if x != 0 {
		goto U
	}
	bf = d
V:
	*(*int32)(unsafe.Add(a, _consts[39])) = bf
	if x != 0 {
		goto W
	}
	ap = d
f:
	aq = ap + int32(uint32(c)>>25)&124 + 20
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = cz
X:
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B == A {
		goto Y
	}
	bk = B
Z:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	if B != A {
		A = B
		goto X
	}
e:
	bl = 128
	if uint32(k) < uint32(bl) {
		goto aa
	}
	ar = bl
ab:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	if cA != 0 {
		goto h
	}
	bm = ar*60 + 112
	if bm == 0 {
		goto h
	}
	base.MemoryFill(m, c+72, int32(0), bm)
h:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 19624704
	*(*int32)(unsafe.Add(a, uint32(c+108))) = e
	*(*int32)(unsafe.Add(a, uint32(c+104))) = k
	*(*int32)(unsafe.Add(a, uint32(c+116))) = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c+112))) = base.B2i32(l0 != as)
	cB = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c+92))) = cB ^ c
	bn = q & 98304
	if bn == as {
		goto i
	}
	T = base.I64_extend_i32_u(bn)
	u = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	p = u + 96
	if uint32(p) < 19620544 {
		goto j
	}
	if 19624704 <= uint32(p) {
		goto j
	}
	bo = u + 112
	de = *(*int64)(unsafe.Add(a, uint32(bo)))
	aH = de + T
	*(*int64)(unsafe.Add(a, uint32(bo))) = aH
	at = u + 104
	df = *(*int64)(unsafe.Add(a, uint32(at)))
	U = df
ac:
	if aH <= U {
		goto ad
	}
	V = *(*int64)(unsafe.Add(a, uint32(at)))
	if V == U {
		goto ae
	}
	bR = V
af:
	*(*int64)(unsafe.Add(a, uint32(at))) = bR
	if V != U {
		U = V
		goto ac
	}
ad:
	dg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dg + T
i:
	br = 0
	cC = Fn2527(m, c, br, e)
	a = m.M
	if cC == br {
		D = as
		goto c
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c+88))) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if cD != 0 {
		goto ag
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+116)))
	j = bt - e
	cE = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if cE == 0 {
		v = bs
		goto ah
	}
	if uint32(j) < 2 {
		au = j
		goto k
	}
	bu = j + -1
	bv = base.I32_clz(bu)
	bw = bv ^ 31
	if uint32(bw) < 3 {
		au = j
		goto k
	}
	au = int32(uint32(bu)>>(uint(29-bv)%32)) | -4 + bw<<2
k:
	v = l3 + au*12
ah:
	bx = c + 124
	g = bx + e*60
	by = 1
	if uint32(by) < uint32(j) {
		goto ai
	}
	av = by
aj:
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	if uint32(j) < 2 {
		goto ak
	}
	bz = 60
	bA = bx + bt*bz
	bB = av*bz + -60
	bC = bB + g
	if uint32(bA) < uint32(bC) {
		goto al
	}
	C = bC
am:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	*(*int32)(unsafe.Add(a, uint32(C+32))) = bD
	*(*int32)(unsafe.Add(a, uint32(C+4))) = bB
ak:
	if v == 0 {
		goto l
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(g+52))) = bE
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(g+48))) = aw
	if aw == bE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw+52))) = g
l:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
ao:
	D = c
	goto c
E:
	if l0 != 0 {
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
		cG = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
		aT = 0
		Fn2468(m, c, r, aT, b+24)
		a = m.M
		D = aT
		goto c
	}
	if e == 0 {
		goto ap
	}
	if e != 128 {
		goto aq
	}
	bG = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	aa = 4194304
ar:
	b5 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = cJ + 1
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aV != 0 {
		goto as
	}
	aW = 4095
at:
	if aV != 0 {
		goto au
	}
	ab = -4096
av:
	if (aW+(c+aa))&ab-ab&c < 1 {
		goto d
	}
	b6 = 0
	cK = *(*int64)(unsafe.Add(a, _consts[42]))
	bI = base.I64_extend_i32_u(aa)
	ax = cK + bI
	*(*int64)(unsafe.Add(a, _consts[42])) = ax
	cL = *(*int64)(unsafe.Add(a, _consts[43]))
	E = cL
aw:
	if ax <= E {
		goto ax
	}
	b7 = 0
	F = *(*int64)(unsafe.Add(a, _consts[43]))
	if F == E {
		goto ay
	}
	bJ = F
az:
	*(*int64)(unsafe.Add(a, _consts[43])) = bJ
	if F != E {
		E = F
		goto aw
	}
ax:
	b8 = 0
	cM = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[44])) = cM + bI
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	Z = -1
	if 1048575 < uint32(q) {
		goto aA
	}
	aU = int32(int64(Z<<(uint(e)%32)) ^ int64(Z))
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aa = q & 98304
	goto ar
ap:
	b4 = 0
	cI = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = cI + 1
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	goto d
aA:
	aU = Z
	goto aB
as:
	aW = 65535
	goto at
au:
	ab = -65536
	goto av
ay:
	bJ = ax
	goto az
H:
	if aZ == 0 {
		goto aC
	}
	a3 = f + 368
	cX = *(*int64)(unsafe.Add(a, uint32(a3)))
	aB = cX + -1
	*(*int64)(unsafe.Add(a, uint32(a3))) = aB
	ad = f + 360
	cY = *(*int64)(unsafe.Add(a, uint32(ad)))
	I = cY
aD:
	a4 = -1
	if aB <= I {
		n = a4
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(ad)))
	cf = base.B2i32(J == I)
	if J == I {
		goto aE
	}
	bL = J
aF:
	*(*int64)(unsafe.Add(a, uint32(ad))) = bL
	if cf == 0 {
		I = J
		goto aD
	}
	n = a4
	goto b
I:
	a1 = f + 368
	cU = *(*int64)(unsafe.Add(a, uint32(a1)))
	aA = cU + 1
	*(*int64)(unsafe.Add(a, uint32(a1))) = aA
	a2 = f + 360
	cV = *(*int64)(unsafe.Add(a, uint32(a2)))
	if aA <= cV {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = aA
aG:
	cW = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cW + 1
	n = 1
	goto b
L:
	bK = az
	goto M
aC:
	a5 = f + 368
	cZ = *(*int64)(unsafe.Add(a, uint32(a5)))
	aC = cZ + -1
	*(*int64)(unsafe.Add(a, uint32(a5))) = aC
	a6 = -1
	a7 = f + 360
	c0 = *(*int64)(unsafe.Add(a, uint32(a7)))
	if aC <= c0 {
		n = a6
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(a7))) = aC
	n = a6
	goto b
aE:
	bL = aB
	goto aF
P:
	w = 65536
	goto Q
T:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(be)<<48 | c1<<32 | 1099511627776
	if be != 0 {
		d = s
		goto g
	}
	base.MemoryFill(m, s, int32(0), ag)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+102))) = uint8(cn)
	d = s
	goto g
R:
	ai = (w + 3987) & (ah - w)
	goto S
U:
	bf = x
	goto V
W:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = c5
	bg = 3988
	if 2 < uint32(aj+-3) {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		o = ak
		goto m
	}
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cq != 0 {
		goto aH
	}
	y = 4096
aI:
	if uint32(bg) < uint32(y^-1) {
		goto aJ
	}
	o = bg
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al != d {
		goto aK
	}
	z = d
	am = o
	t = o
aL:
	if aj != 4 {
		goto aM
	}
	if z == 0 {
		goto a
	}
	if uint32(t) < 1073741824 {
		goto a
	}
	an = z
	ao = t
aN:
	if an == 0 {
		goto n
	}
	cr = 0
	c6 = *(*int64)(unsafe.Add(a, _consts[42]))
	aD = c6 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[42])) = aD
	c7 = *(*int64)(unsafe.Add(a, _consts[43]))
	K = c7
aO:
	if aD <= K {
		goto aP
	}
	cs = 0
	L = *(*int64)(unsafe.Add(a, _consts[43]))
	if L == K {
		goto aQ
	}
	bN = L
aR:
	*(*int64)(unsafe.Add(a, _consts[43])) = bN
	if L != K {
		K = L
		goto aO
	}
aP:
	ct = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[45]))
	aE = c8 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[45])) = aE
	c9 = *(*int64)(unsafe.Add(a, _consts[46]))
	N = c9
aS:
	if aE <= N {
		goto n
	}
	cu = 0
	O = *(*int64)(unsafe.Add(a, _consts[46]))
	if O == N {
		goto aT
	}
	bO = O
aU:
	*(*int64)(unsafe.Add(a, _consts[46])) = bO
	if O != N {
		N = O
		goto aS
	}
n:
	bj = 1073741824
	if ao < bj {
		an = an + bj
		ao = ao + -1073741824
		goto aN
	}
a:
	ap = x
	goto f
aH:
	y = 65536
	goto aI
aJ:
	o = (y + 3987) & (0 - y)
	goto m
aK:
	bh = d - al
	if ak != 0 {
		goto aV
	}
	bi = bh
aW:
	z = al
	am = o - bh
	t = bi + o
	goto aL
aV:
	bi = 0
	goto aW
aM:
	if z == 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	cv = 0
	da = *(*int64)(unsafe.Add(a, _consts[42]))
	aF = da - base.I64_extend_i32_u(am)
	*(*int64)(unsafe.Add(a, _consts[42])) = aF
	db = *(*int64)(unsafe.Add(a, _consts[43]))
	P = db
aX:
	if aF <= P {
		goto o
	}
	cw = 0
	Q = *(*int64)(unsafe.Add(a, _consts[43]))
	if Q == P {
		goto aY
	}
	bP = Q
aZ:
	*(*int64)(unsafe.Add(a, _consts[43])) = bP
	if Q != P {
		P = Q
		goto aX
	}
o:
	if t == 0 {
		goto a
	}
	cx = 0
	dc = *(*int64)(unsafe.Add(a, _consts[45]))
	aG = dc - base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, _consts[45])) = aG
	dd = *(*int64)(unsafe.Add(a, _consts[46]))
	R = dd
a0:
	if aG <= R {
		goto a
	}
	cy = 0
	S = *(*int64)(unsafe.Add(a, _consts[46]))
	if S == R {
		goto a1
	}
	bQ = S
a2:
	*(*int64)(unsafe.Add(a, _consts[46])) = bQ
	if S != R {
		R = S
		goto a0
	}
	goto a
aQ:
	bN = aD
	goto aR
aT:
	bO = aE
	goto aU
aY:
	bP = aF
	goto aZ
a1:
	bQ = aG
	goto a2
Y:
	bk = int32(int64(A) | int64(int32(1)<<(uint(int32(uint32(c)>>22))%32)))
	goto Z
aa:
	ar = k
	goto ab
j:
	bp = u + 112
	dh = *(*int64)(unsafe.Add(a, uint32(bp)))
	aI = dh + T
	*(*int64)(unsafe.Add(a, uint32(bp))) = aI
	bq = u + 104
	di = *(*int64)(unsafe.Add(a, uint32(bq)))
	if aI <= di {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = aI
a3:
	dj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dj + T
	goto i
ae:
	bR = aH
	goto af
ag:
	cF = Fn2527(m, c, e, k-e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = cF
	goto ao
ai:
	av = j
	goto aj
al:
	C = bA
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = g
	goto l
}
func Fn2997(m *base.Module, l0 int32) int32 {
	a := m.M
	var cv, b, s, cw, cx, aC, R, aD, aE, cy, aF, aG, cz, aH, cA, cB int32
	var aI, aJ, aK, cC, n, c, S, aL, aM, cD, aN, cE, cF, cG, cH, aO int32
	var cI, T, t, o, cJ, cK, v, w, cL, cM, aP, aQ, U, u, aR, aS int32
	var aT, aU, aV, V, aW, cN, aX, cO, j, aY, aZ, a0, x, a1, a2, W int32
	var a3, a4, a5, X, a6, Y, a7, a8, Z, a9, aa, ab, ac, ad, ae, af int32
	var ba, cP, bb, cQ, cR, cS, p, cT, bc, cU, cV, cW, ag, bd, be, r int32
	var y, g, bf, bg, z, bh, A, B, bi, cX, C, cY, bj, cZ, c0, c1 int32
	var c2, c3, c4, ah, bk, bl, ai, aj, bm, c5, c6, bn, bo, ak, bp, D int32
	var E, c7, c8, bq, h, br, bs, bt, c9, bu, bv, bw, bx, by, al, bz int32
	var da, bA, db, e, bB, dc, k, bC, bD, F, am, bE, bF, bG, dd, q int32
	var G, bH, bI, bJ, bK, bL, an, bM, de, bN, df, dg, bO, dh, bP, ao int32
	var di, dj, ap, H, bQ, aq, ar, bR, dk, dl, bS, bT, as, dm, I, J int32
	var dn, do, bU, l, bV, bW, bX, bY, bZ, at, b0, dp, b1, dq, d, au int32
	var av, b2, b3, b4, dr, aw, ds, ax, dt, du, dv, b5, b6, dw, ay, b7 int32
	var b8, b9, ca, dx, dy, K, dz, cb, dA, cc, dB, L, az, cd, dC, dD int32
	var dE, i, dF, dG, ce, cf, cg, ch, ci, cj, ck, N, dH, O, dI, cl int32
	var cm, dJ, cn, co, cp, P, aA, cq, dK, dL, Q, dM, dN, cr, cs, dO int32
	var dP, dQ, dR, ct, cu, aB, f int32
	_, _, _, _ = cH, cW, dP, dR
	cv = m.G0
	b = cv - 1056
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if s&2 == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	aC = cx + -1
	R = cw + aC*28
	aD = R + 91548
	if 10 < uint32(aC) {
		goto A
	}
	aE = R + 97240
B:
	cy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	if cy == l0 {
		goto C
	}
	aF = aE
D:
	aG = aF + 16
E:
	if s&4096 != 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cz != 0 {
		goto d
	}
	if s&512 != 0 {
		aI = s
		goto F
	}
	aH = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(aH))) = s | 256
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
G:
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cB
F:
	if aI&4096 != 0 {
		goto d
	}
	aJ = 0
	aK = 1
	cC = Fn2917(m, l0, aK, aK)
	a = m.M
	if cC < aJ {
		f = aJ
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	c = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if c < 1 {
		goto i
	}
	S = n + 16
	aL = c
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	cD = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if cD == 0 {
		goto I
	}
	aN = aL + -1
	if aN == 0 {
		goto J
	}
	S = S + 4
	aL = aN
	goto H
z:
	aG = l0 + 132
	goto E
A:
	aE = aD
	goto B
C:
	aF = aD
	goto D
a:
	m.G0 = b + 1056
	return f
i:
	r = c + 1
	if 536870911 < uint32(r) {
		goto j
	}
	y = r << 2
	g = Fn2579(m, y)
	a = m.M
	if g == 0 {
		goto j
	}
	if c < 1 {
		goto k
	}
	bf = c & 3
	if uint32(c) < 4 {
		bk = 0
		goto K
	}
	bg = 0
	z = bg
	bh = bg
L:
	A = g + z
	B = n + z
	bi = 16
	cX = *(*int32)(unsafe.Add(a, uint32(B+bi)))
	C = 172
	cY = *(*int32)(unsafe.Add(a, uint32(cX+C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cY
	bj = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(B+20)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+C)))
	*(*int32)(unsafe.Add(a, uint32(A+bj))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+C)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+C)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = c4
	ah = bh + bj
	if c&2147483644 != ah {
		z = z + bi
		bh = ah
		goto L
	}
	if bf == 0 {
		goto k
	}
	bk = ah
K:
	bl = bk << 2
	ai = g + bl
	aj = bl + n + 16
	bm = bf
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+172)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	bn = 4
	bo = bm + -1
	if bo != 0 {
		ai = ai + bn
		aj = aj + bn
		bm = bo
		goto M
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = n
	ak = 1
	bp = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	if E == bp {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = c8 + -1
	Fn2386(m, E)
	a = m.M
	h = E
O:
	br = Fn2580(m, ak, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = br
	if br != 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	c9 = Fn4493(m)
	a = m.M
	bu = c9
Q:
	e = bu
R:
	if e != 0 {
		goto S
	}
	Fn2582(m, g)
	a = m.M
	f = 0
	goto a
J:
	aO = n + 16
	if c == 1 {
		goto T
	}
	aa = n + 20
	ab = c + -1
	ac = 0
U:
	ad = ac + 1
	if c <= ad {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aO+ac<<2)))
	af = aa
	ba = ab
V:
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if cP == ae {
		goto W
	}
	bb = ba + -1
	if bb == 0 {
		goto m
	}
	af = af + 4
	ba = bb
	goto V
I:
	cE = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	cH = Fn4454(m, cG, 17025655, b)
	a = m.M
	f = cF
	goto a
T:
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	T = *(*int32)(unsafe.Add(a, uint32(cI+172)))
	t = *(*int32)(unsafe.Add(a, uint32(T+8)))
	o = t + 1
	if o != 0 {
		goto X
	}
	j = 19731580
e:
	if j == 0 {
		f = 0
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY + 1
Y:
	aZ = j + 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l0
	if t < 1 {
		f = j
		goto a
	}
	if t == 1 {
		a7 = 0
		goto Z
	}
	a0 = 0
	x = a0
	a1 = a0
aa:
	a2 = T + x
	W = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ab:
	a4 = j + x
	a5 = 20
	*(*int32)(unsafe.Add(a, uint32(a4+a5))) = W
	X = *(*int32)(unsafe.Add(a, uint32(a2+a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(a4+24))) = X
	Y = a1 + 2
	if t&2147483646 != Y {
		x = x + 8
		a1 = Y
		goto aa
	}
	if t&1 == 0 {
		f = j
		goto a
	}
	a7 = Y
Z:
	a8 = a7 << 2
	Z = *(*int32)(unsafe.Add(a, uint32(T+16+a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(aZ+a8+4))) = Z
	f = j
	goto a
X:
	if !(-1 < o) {
		Fn4503(m, 16937735, 40)
		a = m.M
		j = 0
		goto e
	}
	if 20 < uint32(o) {
		goto ae
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	v = cK + o<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if w == cJ {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = cM + -1
	Fn2386(m, w)
	a = m.M
	U = w
af:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = -1
	u = U
ag:
	aR = o << 2
	if aR == 0 {
		goto ah
	}
	base.MemoryFill(m, u+16, int32(0), aR)
ah:
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+3836)))
	aU = aT + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = u + -8
	*(*int32)(unsafe.Add(a, uint32(aV))) = V
	aW = u + -4
	cN = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV | cN&3
	aX = aS + 3824
	cO = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cO + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = V
	j = u
	goto e
o:
	j = 0
	goto e
ai:
	aQ = Fn4493(m)
	a = m.M
	if aQ != 0 {
		u = aQ
		goto ag
	}
	goto o
n:
	aP = Fn4590(m, 19637168, o)
	a = m.M
	if aP != 0 {
		U = aP
		goto af
	}
	goto o
ae:
	if 536870907 < uint32(o) {
		goto ai
	}
	goto n
m:
	if ad != c {
		aa = aa + 4
		ab = ab + -1
		ac = ad
		goto U
	}
	goto i
W:
	cQ = Fn2340(m, ae, 19702160, b+48)
	a = m.M
	if cQ == 0 {
		goto aj
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = cR
ak:
	if p != 0 {
		goto al
	}
	f = 0
	goto a
aj:
	cS = Fn2334(m, ae)
	a = m.M
	p = cS
	goto ak
al:
	cT = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	cU = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+87))))
	if cV&16 == cT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	cW = Fn4454(m, bc, 16946438, b+16)
	a = m.M
an:
	ag = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		f = ag
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		f = ag
		goto a
	}
	Fn2323(m, p)
	a = m.M
	f = ag
	goto a
am:
	Fn4467(m, bc, 16807025)
	a = m.M
	goto an
f:
	Fn2582(m, g)
	a = m.M
	f = aB
	goto a
p:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	aB = 0
	goto f
ao:
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = Fn1228(m, dQ)
	a = m.M
	goto p
j:
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = Fn1228(m, dO)
	a = m.M
	f = 0
	goto a
S:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB + 1
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = l0
	k = Fn2579(m, y)
	a = m.M
	if k == 0 {
		goto ao
	}
	if r != 0 {
		goto aq
	}
	Fn2582(m, k)
	a = m.M
	aB = e
	goto f
P:
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+3836)))
	bx = bw + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	al = h + -8
	*(*int32)(unsafe.Add(a, uint32(by))) = al
	bz = h + -4
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | da&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ak
	bA = bv + 3824
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = db + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	*(*int32)(unsafe.Add(a, uint32(bx))) = al
	e = h
	goto R
N:
	bq = Fn4588(m, 19608672)
	a = m.M
	if bq == 0 {
		bu = bp
		goto Q
	}
	h = bq
	goto O
aq:
	bC = 0
	if y == bC {
		goto ar
	}
	base.MemoryFill(m, k, int32(0), y)
ar:
	bD = bC
as:
	F = bD
	am = 0
at:
	bE = F << 2
	bF = *(*int32)(unsafe.Add(a, uint32(k+bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(g+bE)))
	dd = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	if bF < dd {
		goto au
	}
	as = am + 1
av:
	if base.B2i32(F == c) == 0 {
		F = F + 1
		am = as
		goto at
	}
	if as == r {
		goto aw
	}
	dm = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	if J == dm {
		goto ax
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48]))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))) = do + -1
	Fn2386(m, J)
	a = m.M
	l = J
ay:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+3836)))
	bY = bX + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	at = l + -8
	*(*int32)(unsafe.Add(a, uint32(bZ))) = at
	b0 = l + -4
	dp = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ | dp&3
	*(*int32)(unsafe.Add(a, uint32(l+28))) = bV
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(l+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bV
	b1 = bW + 3824
	dq = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY))) = at
	d = l
az:
	if d == 0 {
		goto b
	}
	au = g
	av = k
	b2 = r
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	dr = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	if dr <= b3 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b4+b3<<2+16)))
	ds = 19619644
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if dt&32 != 0 {
		goto aB
	}
	if ax == 19614240 {
		goto aC
	}
	du = Fn2866(m, ax, 19614240)
	a = m.M
	if du == 0 {
		goto aD
	}
aC:
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dv, 16789825)
	a = m.M
	ay = -1
s:
	if -1 < ay {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 == 0 {
		goto g
	}
b:
	Fn2582(m, k)
	a = m.M
	goto p
aw:
	Fn2582(m, k)
	a = m.M
	aB = e
	goto f
au:
	q = *(*int32)(unsafe.Add(a, uint32(bG+bF<<2+16)))
	G = 0
aE:
	bH = G << 2
	bI = *(*int32)(unsafe.Add(a, uint32(k+bH)))
	bJ = bI + 1
	bK = *(*int32)(unsafe.Add(a, uint32(g+bH)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	if bL <= bJ {
		goto aF
	}
	an = bK + bI<<2 + 20
	bM = bJ
aG:
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if de == q {
		as = am
		goto av
	}
	bN = bM + 1
	if bN < bL {
		an = an + 4
		bM = bN
		goto aG
	}
aF:
	if base.B2i32(G == c) == 0 {
		G = G + 1
		goto aE
	}
	if q == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+84)))
	if dg&33554432 == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bO + 1
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bP = e + 8
	ao = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dh <= ao {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ao + 1
	di = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(di+ao<<2))) = q
	ap = 0
u:
	if ap < 0 {
		goto b
	}
	H = k
	bQ = r
	aq = g
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	dk = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	if dk <= ar {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bR+ar<<2+16)))
	if dl != q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar + 1
v:
	bS = 4
	bT = bQ + -1
	if bT != 0 {
		H = H + bS
		bQ = bT
		aq = aq + bS
		goto aJ
	}
	bD = 0
	goto as
t:
	Fn4503(m, 16937432, 569)
	a = m.M
	ap = -1
	goto u
aI:
	dj = Fn1700(m, e, q)
	a = m.M
	ap = dj
	goto u
ax:
	bU = Fn4588(m, 19611248)
	a = m.M
	if bU != 0 {
		l = bU
		goto ay
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto az
g:
	Fn2323(m, d)
	a = m.M
	goto b
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dy = m.G0
	K = dy - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cb = Fn9516(m, b+48, 1000, 16818186, dz)
	a = m.M
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1047))) = uint8(dA)
	m.G0 = K + 16
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = cc
	dB = Fn1938(m, d, b+1048, b+44, b+40, cc)
	a = m.M
	if dB == 0 {
		goto c
	}
	if 999 < uint32(cb) {
		goto c
	}
	L = cb
	az = dx + -1
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dC = Fn2340(m, cd, 19702160, b+1052)
	a = m.M
	if dC == 0 {
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	i = dD
aN:
	if i == 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+87))))
	if dG&16 == 0 {
		cj = 16977880
		goto w
	}
	ce = Fn3380(m, i, 0)
	a = m.M
	if ce != 0 {
		cj = ce
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci == 0 {
		goto g
	}
	goto b
r:
	b9 = 4
	ca = b2 + -1
	if ca != 0 {
		au = au + b9
		av = av + b9
		b2 = ca
		goto aA
	}
	goto aK
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b5 + 1
aO:
	b6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = b6 + 1
aP:
	dw = Fn1946(m, d, aw, ds)
	a = m.M
	ay = dw
	goto s
aD:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ay = -1
	goto s
c:
	dN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dN, b+48)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto b
	}
	goto g
aM:
	dE = Fn2334(m, cd)
	a = m.M
	i = dE
	goto aN
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = b + 48 + L
	N = 1000 - L
	dH = m.G0
	O = dH - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b + 32
	if 2147483646 < uint32(N) {
		cm = -666
		goto aQ
	}
	dI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cl = Fn9516(m, ck, N, 16835001, dI)
	a = m.M
	if N == 0 {
		cn = cl
		goto aR
	}
	cm = cl
aQ:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ck+N+-1))) = uint8(dJ)
	cn = cm
aR:
	m.G0 = O + 16
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		goto x
	}
	Fn2323(m, i)
	a = m.M
x:
	P = cn + L
	if az != 0 {
		goto aS
	}
	Q = P
y:
	dM = Fn1938(m, d, b+1048, b+44, b+40, 0)
	a = m.M
	if dM == 0 {
		goto c
	}
	if uint32(Q) < 1000 {
		L = Q
		az = az + -1
		goto aL
	}
	goto c
aS:
	aA = P + 1
	if !(uint32(aA) <= 999) {
		Q = P
		goto y
	}
	cq = b + 48
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(cq+aA))) = uint8(dK)
	dL = 44
	*(*uint8)(unsafe.Add(a, uint32(cq+P))) = uint8(dL)
	Q = aA
	goto y
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, a7, b, aA, u, a8, a9, ba, bb, aB, B, aC, aD, X, c, d int32
	var v, h, bc, C, Y, bd, be, Z, w, bf, bg, aa, aE, aF, l, aG int32
	var g, ab, aH, aI, D, ac, bh, bi, bj, bk, E, ad, bl, bm, ae, x int32
	var bn, bo, af, y, aJ, ag, F, ah, n, ai, G, aj, o, ak, H, al int32
	var p, I, J, am, q, an, K, ao, r, ap, L, aq, s, ar, N, as int32
	var t, e, aK, bp, O, at, bq, br, au, z, bs, bt, av, i, j, aL int32
	var aM, aw, P, bu, bv, Q, aN, R, aO, aP, aQ, aR, aS, aT, S, aU int32
	var aV, T, aW, aX, ax, f, ay, aY, aZ, bw, a0, bx, by, a1, a2, a3 int32
	var a4, bz, U, A, V, a5, a6, k int32
	var W int64
	az = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l1 != 0 {
		goto C
	}
	aA = 19697544
	if l3 == 0 {
		k = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = aA
e:
	m.G0 = b + 64
	return k
C:
	u = b + 20
	W = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(a8) < 127 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l1 <= a9-ba {
		goto n
	}
D:
	bb = Fn3247(m, b+20, l1, 127)
	a = m.M
	if -1 < bb {
		goto n
	}
	aB = b + 20
	B = *(*int32)(unsafe.Add(a, uint32(aB)))
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto d
	}
	Fn2323(m, B)
	a = m.M
d:
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == A {
		k = A
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		k = A
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	if a6 != 0 {
		k = A
		goto e
	}
	Fn2323(m, V)
	a = m.M
	k = A
	goto e
n:
	X = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	if uint32(X) <= uint32(l0) {
		goto f
	}
	c = l0
	d = X
E:
	v = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 92 {
		goto F
	}
	if l3 != 0 {
		goto o
	}
	if uint32(v) < uint32(d) {
		goto o
	}
F:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bc) < uint32(h) {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+C<<2))) = h
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(aS) < uint32(aT) {
		c = aS
		d = aT
		goto E
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	if aV != 0 {
		goto f
	}
	Fn2323(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aX
	if aX != 0 {
		goto h
	}
	Fn2323(m, T)
	a = m.M
h:
	ax = b + 20
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ay != 0 {
		goto K
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	bw = Fn3290(m)
	a = m.M
	U = bw
j:
	k = U
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aF
	goto J
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = b + 20
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aP
	if aP != 0 {
		goto k
	}
	Fn2323(m, R)
	a = m.M
k:
	if Q == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR
	if aR != 0 {
		goto d
	}
	Fn2323(m, Q)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = P - aE
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d - P + bu
	bv = Fn3347(m, l2, b+12, 16895024, aw, b+56, b+16, b+4, b, b+8, b+60, b+20)
	a = m.M
	if bv == 0 {
		goto a
	}
	goto g
p:
	if l3 != 0 {
		goto L
	}
	aw = aL
	P = aM
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aL = ab
	aM = j
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aw = ab
	P = i
	goto l
H:
	*(*uint8)(unsafe.Add(a, uint32(Y+C))) = uint8(h)
	goto a
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = aE ^ -1 + v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if uint32(d) <= uint32(v) {
		aL = 16878098
		aM = v
		goto p
	}
	l = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aG = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+aG))))
	if g != 117 {
		goto M
	}
	ab = 16895160
	aH = aG
	aI = 4
N:
	if uint32(l) < uint32(d) {
		goto O
	}
	j = l
	goto b
G:
	be = Fn3247(m, b+20, 1, h)
	a = m.M
	if be < 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bf + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Z+w<<2))) = h
	aa = w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa + 1
	goto a
I:
	*(*uint16)(unsafe.Add(a, uint32(Y+C<<1))) = uint16(h)
	goto a
Q:
	*(*uint16)(unsafe.Add(a, uint32(Z+w<<1))) = uint16(h)
	aa = w
	goto q
P:
	*(*uint8)(unsafe.Add(a, uint32(Z+w))) = uint8(h)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = bg
	goto q
O:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aJ = y + -48
	if uint32(aJ&255) <= 9 {
		ag = aJ
		goto r
	}
	if 5 < uint32((y+-97)&255) {
		goto R
	}
	ag = y + -87
r:
	F = c + 3
	if uint32(d) <= uint32(F) {
		j = F
		goto b
	}
	ah = ag << 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((n+-48)&255) < 10 {
		goto S
	}
	if uint32((n+-97)&255) < 6 {
		goto T
	}
	if 5 < uint32((n+-65)&255) {
		i = F
		goto c
	}
	ai = ah + n + -55
s:
	G = c + 4
	if uint32(d) <= uint32(G) {
		j = G
		goto b
	}
	aj = ai << 4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((o+-48)&255) < 10 {
		goto U
	}
	if uint32((o+-97)&255) < 6 {
		goto V
	}
	if 5 < uint32((o+-65)&255) {
		i = G
		goto c
	}
	ak = aj + o + -55
t:
	H = c + 5
	if uint32(d) <= uint32(H) {
		j = H
		goto b
	}
	al = ak << 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((p+-48)&255) < 10 {
		goto W
	}
	if uint32((p+-97)&255) < 6 {
		goto X
	}
	if 5 < uint32((p+-65)&255) {
		i = H
		goto c
	}
	I = al + p + -55
u:
	if aH != 0 {
		e = I
		goto m
	}
	J = c + 6
	if uint32(d) <= uint32(J) {
		j = J
		goto b
	}
	am = I << 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32((q+-48)&255) < 10 {
		goto Y
	}
	if uint32((q+-97)&255) < 6 {
		goto Z
	}
	if 5 < uint32((q+-65)&255) {
		i = J
		goto c
	}
	an = am + q + -55
v:
	K = c + 7
	if uint32(d) <= uint32(K) {
		j = K
		goto b
	}
	ao = an << 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((r+-48)&255) < 10 {
		goto aa
	}
	if uint32((r+-97)&255) < 6 {
		goto ab
	}
	if 5 < uint32((r+-65)&255) {
		i = K
		goto c
	}
	ap = ao + r + -55
w:
	L = c + 8
	if uint32(d) <= uint32(L) {
		j = L
		goto b
	}
	aq = ap << 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((s+-48)&255) < 10 {
		goto ac
	}
	if uint32((s+-97)&255) < 6 {
		goto ad
	}
	if 5 < uint32((s+-65)&255) {
		i = L
		goto c
	}
	ar = aq + s + -55
x:
	N = c + 9
	if uint32(d) <= uint32(N) {
		j = N
		goto b
	}
	as = ar << 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32((t+-48)&255) < 10 {
		goto ae
	}
	if uint32((t+-97)&255) < 6 {
		goto af
	}
	if 5 < uint32((t+-65)&255) {
		i = N
		goto c
	}
	e = as + t + -55
m:
	aK = l + aI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	if 1114111 < uint32(e) {
		aw = 16906025
		P = aK
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bp) < uint32(e) {
		goto ag
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bq + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(at+O<<2))) = e
	goto a
aj:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bh + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ac+D<<2))) = 92
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bk) < uint32(g) {
		goto am
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bl + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ad+E<<2))) = g
	goto a
M:
	if g != 85 {
		goto aj
	}
	ab = 16895184
	aH = 0
	aI = 8
	goto N
al:
	bj = 92
	*(*uint16)(unsafe.Add(a, uint32(ac+D<<1))) = uint16(bj)
	goto y
ak:
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(ac+D))) = uint8(bi)
	goto y
am:
	bm = Fn3247(m, b+20, 1, g)
	a = m.M
	if bm < 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bn + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ae+x<<2))) = g
	af = x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af + 1
	goto a
ao:
	*(*uint16)(unsafe.Add(a, uint32(ad+E<<1))) = uint16(g)
	goto a
an:
	*(*uint8)(unsafe.Add(a, uint32(ad+E))) = uint8(g)
	goto a
aq:
	*(*uint16)(unsafe.Add(a, uint32(ae+x<<1))) = uint16(g)
	af = x
	goto z
ap:
	*(*uint8)(unsafe.Add(a, uint32(ae+x))) = uint8(g)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = bo
	goto z
R:
	if !(uint32((y+-65)&255) <= 5) {
		i = l
		goto c
	}
	ag = y + -55
	goto r
S:
	ai = n + ah + -48
	goto s
T:
	ai = ah + n + -87
	goto s
U:
	ak = o + aj + -48
	goto t
V:
	ak = aj + o + -87
	goto t
W:
	I = p + al + -48
	goto u
X:
	I = al + p + -87
	goto u
Y:
	an = q + am + -48
	goto v
Z:
	an = am + q + -87
	goto v
aa:
	ap = r + ao + -48
	goto w
ab:
	ap = ao + r + -87
	goto w
ac:
	ar = s + aq + -48
	goto x
ad:
	ar = aq + s + -87
	goto x
ae:
	e = t + as + -48
	goto m
af:
	e = as + t + -87
	goto m
ag:
	br = Fn3247(m, b+20, 1, e)
	a = m.M
	if br < 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bs + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(au+z<<2))) = e
	av = z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av + 1
	goto a
ai:
	*(*uint16)(unsafe.Add(a, uint32(at+O<<1))) = uint16(e)
	goto a
ah:
	*(*uint8)(unsafe.Add(a, uint32(at+O))) = uint8(e)
	goto a
as:
	*(*uint16)(unsafe.Add(a, uint32(au+z<<1))) = uint16(e)
	av = z
	goto A
ar:
	*(*uint8)(unsafe.Add(a, uint32(au+z))) = uint8(e)
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	av = bt
	goto A
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if bx != a0 {
		U = f
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if by != ay {
		goto at
	}
	a4 = f
au:
	bz = Fn3295(m, a4)
	a = m.M
	U = bz
	goto j
at:
	a1 = Fn3296(m, f, ay)
	a = m.M
	if a1 != 0 {
		a4 = a1
		goto au
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto B
	}
	Fn2323(m, f)
	a = m.M
B:
	U = 0
	goto j
}
func Fn3439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dk, bc, Q, dl, dm, dn, do, dp, v, bd, dq, am, F, an, be, R int32
	var S, dr, ds, bf, w, bg, bh, bi, bj, ao, bk, dt, bl, du, c, bm int32
	var q, ap, aq, ar, x, bn, dv, dw, bo, bp, dx, bq, as, T, dy, br int32
	var U, bs, bt, bu, at, bv, dz, dA, dB, bw, dC, bx, au, dD, dE, av int32
	var by, n, bz, bA, bB, bC, dF, dG, dH, r, dI, bD, bE, dJ, dK, k int32
	var bF, bG, dL, bH, l, dM, dN, bI, dO, bJ, aw, dP, dQ, ax, bK, bL int32
	var ay, bM, bN, bO, dR, az, G, aA, bP, V, W, dS, dT, bQ, y, bR int32
	var bS, bT, bU, aB, bV, dU, bW, dV, d, bX, z, bY, K, aC, s, dW int32
	var dX, bZ, b0, dY, b1, aD, X, dZ, b2, Y, b3, b4, aE, b5, d0, d1 int32
	var d2, b6, d3, b7, aF, d4, d5, aG, o, d6, d7, b8, d8, b9, aH, d9 int32
	var ea, aI, ca, cb, aJ, cc, cd, ce, eb, aK, H, aL, cf, Z, aa, ec int32
	var ed, cg, A, ch, ci, cj, ck, aM, cl, ee, cm, ef, e, cn, B, co int32
	var L, aN, t, eg, eh, cp, cq, ei, cr, aO, ab, cs, ej, ct, ac, cu int32
	var cv, aP, cw, ek, el, em, cx, en, cy, aQ, eo, ep, aR, p, eq, er int32
	var cz, es, cA, aS, et, eu, aT, cB, cC, aU, cD, cE, cF, ev, ad, I int32
	var aV, cG, ae, af, ew, ex, cH, C, cI, cJ, cK, cL, aW, cM, ey, cN int32
	var ez, f, cO, u, aX, aY, aZ, D, cP, eA, eB, cQ, cR, eC, cS, a0 int32
	var ag, eD, cT, ah, cU, cV, cW, ai, cX, eE, eF, eG, cY, eH, cZ, a1 int32
	var eI, eJ, a2, a3, i, c0, c1, c2, a4, N, c3, O, c4, eK, a5, eL int32
	var E, c5, a6, c6, c7, c8, a7, P, aj, ak, al, J, eM, eN, eO, g int32
	var eP, c9, da, eQ, eR, a8, eS, eT, eU, eV, h, db, dc, eW, dd, j int32
	var eX, eY, de, eZ, df, a9, e0, e1, ba, dg, dh, bb, di, dj, b int32
	_ = dp
	dk = m.G0
	bc = 16
	Q = dk - bc
	m.G0 = Q
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if dm&bc != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = l0
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[3]))
	dp = Fn4454(m, do, 16951421, Q)
	a = m.M
	b = dn
a:
	m.G0 = Q + 16
	return b
Z:
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	switch int32(uint32(v)>>2)&7 + -1 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	bd = v & 32
	if v&64 == 0 {
		goto ad
	}
	if bd == 0 {
		goto ae
	}
	am = l0 + 20
af:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = 0
	be = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	if S == be {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))) = ds + -1
	Fn2386(m, S)
	a = m.M
	w = S
ah:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = w + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao
	bk = w + -4
	dt = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | dt&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = an
	*(*int32)(unsafe.Add(a, uint32(w+8))) = an
	bl = bg + 3824
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao
	c = w
ai:
	if c == 0 {
		b = an
		goto a
	}
	bm = 0
	q = bm
aj:
	if q < F {
		goto ak
	}
	b = c
	goto a
ad:
	cF = l0 + 28
	if bd != 0 {
		ad = cF
		goto al
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cF)))
	ad = ev
al:
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = 0
	cG = 0
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	if af == cG {
		goto am
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9]))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10]))) = ex + -1
	Fn2386(m, af)
	a = m.M
	C = af
an:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = 0
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+3836)))
	cK = cJ + 4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = C + -8
	*(*int32)(unsafe.Add(a, uint32(cL))) = aW
	cM = C + -4
	ey = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL | ey&3
	*(*int32)(unsafe.Add(a, uint32(C+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aV
	cN = cI + 3824
	ez = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ez + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	f = C
ao:
	if f == 0 {
		b = aV
		goto a
	}
	cO = 0
	u = cO
ap:
	if u < I {
		goto aq
	}
	b = f
	goto a
aa:
	if v&32 == 0 {
		goto ar
	}
	if v&64 != 0 {
		goto as
	}
	ce = 28
at:
	aK = l0 + ce
au:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = 0
	cf = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	if aa == cf {
		goto av
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10]))) = ed + -1
	Fn2386(m, aa)
	a = m.M
	A = aa
aw:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 0
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+3836)))
	cj = ci + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = A + -8
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = A + -4
	ee = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck | ee&3
	*(*int32)(unsafe.Add(a, uint32(A+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(A+8))) = aL
	cm = ch + 3824
	ef = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ef + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci
	*(*int32)(unsafe.Add(a, uint32(cj))) = aM
	e = A
ax:
	if e == 0 {
		b = aL
		goto a
	}
	cn = 0
	B = cn
ay:
	if B < H {
		goto az
	}
	b = e
	goto a
ac:
	if v&32 == 0 {
		goto aA
	}
	if v&64 != 0 {
		goto aB
	}
	bO = 28
aC:
	az = l0 + bO
aD:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = 0
	bP = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	if W == bP {
		goto aE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9]))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10]))) = dT + -1
	Fn2386(m, W)
	a = m.M
	y = W
aF:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+3836)))
	bT = bS + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aB = y + -8
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = y + -4
	dU = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU | dU&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aA
	bW = bR + 3824
	dV = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dV + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = aB
	d = y
aG:
	if d == 0 {
		b = aA
		goto a
	}
	bX = 0
	z = bX
aH:
	if z < G {
		goto aI
	}
	b = d
	goto a
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	am = dq
	goto af
aJ:
	c = be
	goto ai
ag:
	bf = Fn4588(m, 19608672)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	w = bf
	goto ah
aK:
	ay = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		b = ay
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		b = ay
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = ay
	goto a
ak:
	ap = am
	aq = 0
aL:
	ar = ap + q
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bn = base.I32_extend8_s(x)
	if bn < 0 {
		goto aM
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[51]))))
	if dv != 0 {
		bq = bn
		goto r
	}
s:
	bt = 1
	bu = aq + bt
	if bm-F+q+bu != 0 {
		ap = ap + bt
		aq = bu
		goto aL
	}
	at = F
	bv = F
aN:
	if q != 0 {
		goto d
	}
	if at != F {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dz != 19646544 {
		goto d
	}
	if l0 == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+84)))
	if dB&33554432 == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw + 1
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = c + 8
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dC <= au {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = au + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dD+au<<2))) = l0
	av = 0
u:
	if av != 0 {
		goto e
	}
	b = c
	goto a
r:
	as = q + aq
	T = as + 1
	if bq&255 != 13 {
		U = T
		goto v
	}
	if F <= T {
		U = T
		goto v
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	if dy == 10 {
		goto aQ
	}
	br = T
aR:
	U = br
v:
	if l1 != 0 {
		goto aS
	}
	bs = as
aT:
	at = bs
	bv = U
	goto aN
aM:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dw != 0 {
		goto aU
	}
	bo = -1
aV:
	if int32(uint32(bo)>>(uint(x)%32))&1 == 0 {
		goto s
	}
	if 30 < uint32(x) {
		goto aW
	}
	if int32(1)<<(uint(x)%32)&1879063552 != 0 {
		goto f
	}
aW:
	if uint32(x+-8232) < 2 {
		goto f
	}
	if x == 133 {
		goto f
	}
	bp = 0
aX:
	if bp == 0 {
		goto s
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bq = dx
	goto r
aU:
	bo = 1879058208
	goto aV
f:
	bp = 1
	goto aX
aQ:
	br = as + 2
	goto aR
aS:
	bs = U
	goto aT
e:
	goto aK
d:
	by = am + q
	n = at - q
	if n != 1 {
		goto aY
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	bA = bz & 255
	if bz < 0 {
		goto aZ
	}
	bB = bA*24 + 19724404
a0:
	l = bB
w:
	if l == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+84)))
	if dN&33554432 == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bI + 1
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bJ = c + 8
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dO <= aw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dP+aw<<2))) = l
	ax = 0
y:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto z
	}
	Fn2323(m, l)
	a = m.M
z:
	if ax == 0 {
		q = bv
		goto aj
	}
	goto e
t:
	Fn4503(m, 16937432, 569)
	a = m.M
	av = -1
	goto u
aP:
	dE = Fn1700(m, c, l0)
	a = m.M
	av = dE
	goto u
aY:
	if n != 0 {
		goto a3
	}
	k = 19697544
c:
	if k == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bF&32 == 0 {
		goto a4
	}
	if bF&64 != 0 {
		goto a5
	}
	bG = 28
a6:
	bH = k + bG
a7:
	if n == 0 {
		l = k
		goto w
	}
	base.MemoryCopy(m, bH, by, n)
	l = k
	goto w
aZ:
	bB = bA<<5 + 19723380
	goto a0
a3:
	bC = 1
	if !(-1 < n) {
		dF = 0
		dG = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, dG, 16782917)
		a = m.M
		k = dF
		goto c
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bC))%32)))) {
		dH = Fn4493(m)
		a = m.M
		k = dH
		goto c
	}
	r = Fn2589(m, 20+bC*(n+1))
	a = m.M
	if r == 0 {
		dI = Fn4493(m)
		a = m.M
		k = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19646544
	bD = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < bD {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = bD + 1
a8:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = n
	bE = r + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dJ&-256 | 4 | 64 | 32
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(r+20+n))) = uint8(dK)
	k = r
	goto c
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bH = dL
	goto a7
a5:
	bG = 20
	goto a6
x:
	Fn4503(m, 16937432, 569)
	a = m.M
	ax = -1
	goto y
a2:
	dQ = Fn1700(m, c, l)
	a = m.M
	ax = dQ
	goto y
aA:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	az = dR
	goto aD
aB:
	bO = 20
	goto aC
a9:
	d = bP
	goto aG
aE:
	bQ = Fn4588(m, 19608672)
	a = m.M
	if bQ == 0 {
		goto a9
	}
	y = bQ
	goto aF
ba:
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		b = aJ
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		b = aJ
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = aJ
	goto a
aI:
	bY = z << 2
	K = az + bY
	aC = 0
bb:
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	if 127 < uint32(s) {
		goto bc
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))))
	if dW != 0 {
		b1 = s
		goto A
	}
B:
	b4 = aC + 1
	if bX-G+z+b4 != 0 {
		K = K + 4
		aC = b4
		goto bb
	}
	aE = G
	b5 = G
bd:
	if z != 0 {
		goto g
	}
	if aE != G {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d0 != 19646544 {
		goto g
	}
	if l0 == 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+84)))
	if d2&33554432 == 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b6 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6 + 1
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b7 = d + 8
	aF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if d3 <= aF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(d4+aF<<2))) = l0
	aG = 0
D:
	if aG != 0 {
		goto h
	}
	b = d
	goto a
A:
	aD = z + aC
	X = aD + 1
	if b1 != 13 {
		Y = X
		goto E
	}
	if G <= X {
		Y = X
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dZ == 10 {
		goto bg
	}
	b2 = X
bh:
	Y = b2
E:
	if l1 != 0 {
		goto bi
	}
	b3 = aD
bj:
	aE = b3
	b5 = Y
	goto bd
bc:
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dX != 0 {
		goto bk
	}
	bZ = -1
bl:
	if int32(uint32(bZ)>>(uint(s)%32))&1 == 0 {
		goto B
	}
	if 30 < uint32(s) {
		goto bm
	}
	if int32(1)<<(uint(s)%32)&1879063552 != 0 {
		goto i
	}
bm:
	if uint32(s+-8232) < 2 {
		goto i
	}
	if s == 133 {
		goto i
	}
	b0 = 0
bn:
	if b0 == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = dY
	goto A
bk:
	bZ = 1879058208
	goto bl
i:
	b0 = 1
	goto bn
bg:
	b2 = aD + 2
	goto bh
bi:
	b3 = Y
	goto bj
h:
	goto ba
g:
	o = Fn3318(m, az+bY, aE-z)
	a = m.M
	if o == 0 {
		goto h
	}
	if o == 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+84)))
	if d7&33554432 == 0 {
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b8 + 1
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b9 = d + 8
	aH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if d8 <= aH {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+aH<<2))) = o
	aI = 0
G:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto H
	}
	Fn2323(m, o)
	a = m.M
H:
	if aI == 0 {
		z = b5
		goto aH
	}
	goto h
C:
	Fn4503(m, 16937432, 569)
	a = m.M
	aG = -1
	goto D
bf:
	d5 = Fn1700(m, d, l0)
	a = m.M
	aG = d5
	goto D
F:
	Fn4503(m, 16937432, 569)
	a = m.M
	aI = -1
	goto G
bp:
	ea = Fn1700(m, d, o)
	a = m.M
	aI = ea
	goto G
ar:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aK = eb
	goto au
as:
	ce = 20
	goto at
bq:
	e = cf
	goto ax
av:
	cg = Fn4588(m, 19608672)
	a = m.M
	if cg == 0 {
		goto bq
	}
	A = cg
	goto aw
br:
	aU = 0
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		b = aU
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		b = aU
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = aU
	goto a
az:
	co = B << 1
	L = aK + co
	aN = 0
bs:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if 127 < uint32(t) {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))))
	if eg != 0 {
		cr = t
		goto I
	}
J:
	cv = aN + 1
	if cn-H+B+cv != 0 {
		L = L + 2
		aN = cv
		goto bs
	}
	aP = H
	cw = H
bu:
	if B != 0 {
		goto j
	}
	if aP != H {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ek != 19646544 {
		goto j
	}
	if l0 == 0 {
		goto K
	}
	el = *(*int32)(unsafe.Add(a, uint32(e+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if em&33554432 == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cx + 1
bv:
	en = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cy = e + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if en <= aQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ + 1
	eo = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(eo+aQ<<2))) = l0
	aR = 0
L:
	if aR != 0 {
		goto k
	}
	b = e
	goto a
I:
	aO = B + aN
	ab = aO + 1
	if cr&65535 != 13 {
		ac = ab
		goto M
	}
	if H <= ab {
		ac = ab
		goto M
	}
	cs = 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(L+cs))))
	if ej == 10 {
		goto bx
	}
	ct = ab
by:
	ac = ct
M:
	if l1 != 0 {
		goto bz
	}
	cu = aO
bA:
	aP = cu
	cw = ac
	goto bu
bt:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if eh != 0 {
		goto bB
	}
	cp = -1
bC:
	if int32(uint32(cp)>>(uint(t)%32))&1 == 0 {
		goto J
	}
	if 30 < uint32(t) {
		goto bD
	}
	if int32(1)<<(uint(t)%32)&1879063552 != 0 {
		goto l
	}
bD:
	if uint32(t+-8232) < 2 {
		goto l
	}
	if t == 133 {
		goto l
	}
	cq = 0
bE:
	if cq == 0 {
		goto J
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	cr = ei
	goto I
bB:
	cp = 1879058208
	goto bC
l:
	cq = 1
	goto bE
bx:
	ct = aO + cs
	goto by
bz:
	cu = ac
	goto bA
k:
	goto br
j:
	p = Fn3317(m, aK+co, aP-B)
	a = m.M
	if p == 0 {
		goto k
	}
	if p == 0 {
		goto N
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+84)))
	if er&33554432 == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cz + 1
bF:
	es = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cA = e + 8
	aS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if es <= aS {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
	et = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(et+aS<<2))) = p
	aT = 0
O:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto P
	}
	Fn2323(m, p)
	a = m.M
P:
	if aT == 0 {
		B = cw
		goto ay
	}
	goto k
K:
	Fn4503(m, 16937432, 569)
	a = m.M
	aR = -1
	goto L
bw:
	ep = Fn1700(m, e, l0)
	a = m.M
	aR = ep
	goto L
N:
	Fn4503(m, 16937432, 569)
	a = m.M
	aT = -1
	goto O
bG:
	eu = Fn1700(m, e, p)
	a = m.M
	aT = eu
	goto O
bH:
	f = cG
	goto ao
am:
	cH = Fn4588(m, 19608672)
	a = m.M
	if cH == 0 {
		goto bH
	}
	C = cH
	goto an
bI:
	bb = 0
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		b = bb
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		b = bb
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = bb
	goto a
aq:
	aX = ad
	aY = 0
bJ:
	aZ = aX + u
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cP = base.I32_extend8_s(D)
	if cP < 0 {
		goto bK
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))))
	if eA != 0 {
		cS = cP
		goto Q
	}
R:
	cV = 1
	cW = aY + cV
	if cO-I+u+cW != 0 {
		aX = aX + cV
		aY = cW
		goto bJ
	}
	ai = I
	cX = I
bL:
	if u != 0 {
		goto m
	}
	if ai != I {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eE != 19646544 {
		goto m
	}
	if l0 == 0 {
		goto S
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+84)))
	if eG&33554432 == 0 {
		goto S
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY + 1
bM:
	eH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cZ = f + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if eH <= a1 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a1 + 1
	eI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(eI+a1<<2))) = l0
	a2 = 0
T:
	if a2 != 0 {
		goto n
	}
	b = f
	goto a
Q:
	a0 = u + aY
	ag = a0 + 1
	if cS&255 != 13 {
		ah = ag
		goto U
	}
	if I <= ag {
		ah = ag
		goto U
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if eD == 10 {
		goto bO
	}
	cT = ag
bP:
	ah = cT
U:
	if l1 != 0 {
		goto bQ
	}
	cU = a0
bR:
	ai = cU
	cX = ah
	goto bL
bK:
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if eB != 0 {
		goto bS
	}
	cQ = -1
bT:
	if int32(uint32(cQ)>>(uint(D)%32))&1 == 0 {
		goto R
	}
	if 30 < uint32(D) {
		goto bU
	}
	if int32(1)<<(uint(D)%32)&1879063552 != 0 {
		goto o
	}
bU:
	if uint32(D+-8232) < 2 {
		goto o
	}
	if D == 133 {
		goto o
	}
	cR = 0
bV:
	if cR == 0 {
		goto R
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cS = eC
	goto Q
bS:
	cQ = 1879058208
	goto bT
o:
	cR = 1
	goto bV
bO:
	cT = a0 + 2
	goto bP
bQ:
	cU = ah
	goto bR
n:
	goto bI
m:
	a3 = ad + u
	i = ai - u
	switch i {
	case 0:
		j = 19697544
		goto p
	case 1:
		goto bW
	default:
	}
	a4 = ad + ai
	N = a3
bX:
	c3 = 127
	if uint32(a4) <= uint32(N) {
		E = c3
		goto V
	}
	if N&3 == 0 {
		goto bY
	}
	a5 = N
bZ:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -1 < eL {
		N = a5 + 1
		goto bX
	}
b0:
	E = 255
V:
	if i != 0 {
		goto b1
	}
	h = 19697544
b:
	if h == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if db&32 == 0 {
		goto b2
	}
	if db&64 != 0 {
		goto b3
	}
	dc = 28
b4:
	dd = h + dc
b5:
	if i == 0 {
		j = h
		goto p
	}
	base.MemoryCopy(m, dd, a3, i)
	j = h
p:
	if j == 0 {
		goto W
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+84)))
	if eY&33554432 == 0 {
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = de + 1
b6:
	eZ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	df = f + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if eZ <= a9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = a9 + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e0+a9<<2))) = j
	ba = 0
X:
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto Y
	}
	Fn2323(m, j)
	a = m.M
Y:
	if ba == 0 {
		u = cX
		goto ap
	}
	goto n
S:
	Fn4503(m, 16937432, 569)
	a = m.M
	a2 = -1
	goto T
bN:
	eJ = Fn1700(m, f, l0)
	a = m.M
	a2 = eJ
	goto T
bW:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	c1 = c0 & 255
	if c0 < 0 {
		goto b8
	}
	c2 = c1*24 + 19724404
b9:
	j = c2
	goto p
b8:
	c2 = c1<<5 + 19723380
	goto b9
bY:
	O = N
ca:
	c4 = O + 4
	if uint32(a4) < uint32(c4) {
		goto cb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if eK&-2139062144 == 0 {
		O = c4
		goto ca
	}
	goto b0
cb:
	if O == a4 {
		E = c3
		goto V
	}
	a5 = O
	goto bZ
b1:
	if 128 <= uint32(E) {
		goto cc
	}
	c5 = 1
	P = 20
	aj = c5
	ak = 0
	al = 64
	J = c5
q:
	if -1 < i {
		goto cd
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eN, 16782917)
	a = m.M
	h = eM
	goto b
ce:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, eV, 16782867)
	a = m.M
	h = eU
	goto b
cc:
	a6 = 28
	if !(256 <= uint32(E)) {
		c6 = 1
		c7 = 0
		P = a6
		aj = c6
		ak = c7
		al = c7
		J = c6
		goto q
	}
	if !(65536 <= uint32(E)) {
		c8 = 0
		P = a6
		aj = c8
		ak = 1
		al = c8
		J = 2
		goto q
	}
	if 1114112 <= uint32(E) {
		goto ce
	}
	a7 = 0
	P = a6
	aj = a7
	ak = a7
	al = a7
	J = 4
	goto q
cd:
	if !(uint32(i) < uint32(int32(uint32(P^2147483647)>>(uint(base.I32_ctz(J))%32)))) {
		eO = Fn4493(m)
		a = m.M
		h = eO
		goto b
	}
	g = Fn2589(m, P+J*(i+1))
	a = m.M
	if g == 0 {
		eP = Fn4493(m)
		a = m.M
		h = eP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19646544
	c9 = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < c9 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = c9 + 1
cf:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = i
	da = g + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = eQ&-256 | J<<2 | al | 32
	if !(127 < uint32(E)) {
		eR = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+i))) = uint8(eR)
		h = g
		goto b
	}
	a8 = g + 28
	if aj != 0 {
		eS = 0
		*(*uint8)(unsafe.Add(a, uint32(a8+i))) = uint8(eS)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ak != 0 {
		eT = 0
		*(*uint16)(unsafe.Add(a, uint32(a8+i<<1))) = uint16(eT)
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8+i<<2))) = 0
	h = g
	goto b
b2:
	eW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	dd = eW
	goto b5
b3:
	dc = 20
	goto b4
W:
	Fn4503(m, 16937432, 569)
	a = m.M
	ba = -1
	goto X
b7:
	e1 = Fn1700(m, f, j)
	a = m.M
	ba = e1
	goto X
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gV, cy, af, bd, cz, gW, i, be, cA, gX, S, bf, cB, gY, u, cC int32
	var b, c, x, v, cD, f, cE, cF, aJ, cG, y, cH, cI, bg, cJ, l int32
	var cK, cL, bh, j, gZ, g0, g1, bi, cM, g2, g3, g4, bE, cN, bF, cO int32
	var cP, cQ, bG, aK, bj, bk, bl, al, g5, g6, g7, o, g8, cR, cS, g9 int32
	var ha, bH, hb, hc, hd, he, d, T, U, ag, cT, hf, cU, cV, V, W int32
	var am, ah, cW, hg, cX, cY, cZ, hh, c0, hi, c1, c2, c3, hj, bI, c4 int32
	var aL, c5, c6, an, ao, hk, c7, hl, c8, hm, hn, c9, bJ, bK, ap, da int32
	var db, bL, bM, dc, ho, dd, de, df, dg, dh, I, J, hp, di, hq, dj int32
	var hr, dk, hs, dl, ht, hu, hv, hw, dm, dn, hx, do, dp, dq, hy, bN int32
	var dr, aM, ds, dt, aq, ar, hz, du, hA, hB, hC, dv, bO, bP, as, dw int32
	var dx, bQ, bR, dy, hD, dz, dA, dB, dC, dD, K, L, hE, dE, hF, dF int32
	var hG, hH, hI, hJ, hK, hL, dG, dH, hM, dI, dJ, dK, hN, dL, dM, dN int32
	var aN, dO, dP, at, au, hO, dQ, hP, dR, hQ, hR, dS, bS, dT, bT, bU int32
	var bV, hS, dU, dV, hT, dW, dX, hU, dY, dZ, d0, aO, d1, d2, av, aw int32
	var hV, d3, hW, d4, hX, hY, d5, bW, d6, bX, bY, bZ, hZ, d7, d8, h0 int32
	var d9, ea, h1, eb, ec, ed, aP, ee, ef, ax, ay, h2, eg, h3, h4, h5 int32
	var eh, b0, ei, b1, b2, b3, h6, ej, ek, h7, el, em, en, h8, eo, ep int32
	var eq, aQ, er, es, az, aA, h9, et, ia, eu, ib, ic, ev, b4, ew, b5 int32
	var b6, b7, id, ex, ey, ie, ez, ig, eA, p, X, eB, eC, ih, eD, ii int32
	var ij, aR, eE, eF, z, eG, eH, eI, b8, eJ, eK, ik, b9, ca, eL, eM int32
	var n, g, w, e, N, O, P, eN, il, A, im, eO, cb, eP, eQ, eR int32
	var cc, aS, bm, bn, bo, aB, in, io, ip, q, iq, eS, eT, ir, is, cd int32
	var it, iu, iv, iw, h, eU, eV, ix, Z, eW, aC, iy, eX, eY, r, aT int32
	var eZ, aU, bp, iz, iA, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, aV, ai, fc, fd, ce, fe, ff, fg, fh, s, aW, fi, aX, bq, iB int32
	var iC, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, aY, aj, fv int32
	var fw, cf, fx, fy, fz, ak, aZ, fA, cg, ch, fB, fC, fD, fE, fF, ci int32
	var fG, fH, fI, cj, fJ, iD, B, a0, aa, iE, iF, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, a1, aD, a2, a3, fW, fX, iG, fY, fZ int32
	var f0, f1, f2, f3, f4, a4, f5, f6, iH, f7, ck, f8, iI, f9, ga, a5 int32
	var gb, gc, gd, ge, gf, iJ, cl, cm, cn, gg, gh, ab, Q, ac, ad, aE int32
	var aF, aG, gi, co, gj, gk, gl, cp, a6, br, bs, bt, aH, iK, iL, iM int32
	var t, iN, gm, gn, iO, iP, cq, iQ, iR, iS, iT, k, gp, gq, iU, bu int32
	var gr, a7, iV, gs, gt, R, bv, bw, iW, iX, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, a8, aI, gG, gH, gI, gJ, Y, C, D, E int32
	var F, G, H, gK, bx, cr, cs, ct, cu, cv, cw, by, a9, ba, bb, bc int32
	var bz, gL, gM, gN, gO, gP, gQ, gR, gS, bA, bB, bC, bD, cx, gT, gU int32
	var ae int32
	_, _, _ = hh, iy, iV
	gV = m.G0
	cy = 16
	af = gV - cy
	m.G0 = af
	bd = *(*int32)(unsafe.Add(a, uint32(l0+cy)))
	if bd&32 == 0 {
		goto V
	}
	if bd&64 != 0 {
		goto W
	}
	cz = 28
X:
	i = l0 + cz
Y:
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be&32 == 0 {
		goto Z
	}
	if be&64 != 0 {
		goto aa
	}
	cA = 28
ab:
	S = l1 + cA
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if bf&32 == 0 {
		goto ad
	}
	if bf&64 != 0 {
		goto ae
	}
	cB = 28
af:
	u = l2 + cB
ag:
	cC = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+cC)))
	if b < c {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 0 <= l3 {
		goto ah
	}
	v = 2147483647
ai:
	if l1 == l2 {
		goto f
	}
	cD = 2
	f = int32(uint32(bd)>>(uint(cD)%32)) & 7
	if f == cD {
		goto aj
	}
	cE = 1114111
ak:
	if f == 1 {
		goto al
	}
	cF = cE
am:
	if bd&64 != 0 {
		goto an
	}
	aJ = cF
ao:
	cG = 2
	y = int32(uint32(be)>>(uint(cG)%32)) & 7
	if y == cG {
		goto ap
	}
	cH = 1114111
aq:
	if y == 1 {
		goto ar
	}
	cI = cH
as:
	if be&64 != 0 {
		goto at
	}
	bg = cI
au:
	if uint32(aJ) < uint32(bg) {
		goto f
	}
	cJ = 2
	l = int32(uint32(bf)>>(uint(cJ)%32)) & 7
	if l == cJ {
		goto av
	}
	cK = 1114111
aw:
	if l == 1 {
		goto ax
	}
	cL = cK
ay:
	if bf&64 != 0 {
		goto az
	}
	bh = cL
aA:
	if uint32(bh) < uint32(aJ) {
		goto aB
	}
	j = bh
aC:
	if x != c {
		goto aD
	}
	switch c {
	case 0:
		goto f
	case 1:
		goto aE
	default:
	}
	ie = base.B2i32(uint32(f) <= uint32(y))
	if ie == 0 {
		goto aF
	}
	B = S
	a0 = 0
aG:
	aa = 0
	switch f + -1 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iE&64 == 0 {
		goto A
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iF&64 == 0 {
		goto A
	}
	if c == 0 {
		a1 = aa
		goto h
	}
	fK = 0
	fL = Fn3432(m, i, b, B, c, 1)
	a = m.M
	if fL < fK {
		goto aK
	}
	fM = aa
aL:
	aD = fM + fL
q:
	if 0 <= aD {
		goto aM
	}
	a2 = B
	a3 = a0
l:
	if a3 == 0 {
		goto f
	}
	Fn2582(m, a2)
	a = m.M
f:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fW != 19646544 {
		goto aN
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fX <= 1073741823 {
		goto aO
	}
	a5 = l0
m:
	ae = a5
g:
	m.G0 = af + 16
	return ae
V:
	gW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = gW
	goto Y
W:
	cz = 20
	goto X
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	S = gX
	goto ac
aa:
	cA = 20
	goto ab
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	u = gY
	goto ag
ae:
	cB = 20
	goto af
B:
	Fn2582(m, gU)
	a = m.M
	ae = gT
	goto g
n:
	if bD == 0 {
		goto aP
	}
	Fn2582(m, bA)
	a = m.M
aP:
	cx = 0
	if bC == cx {
		ae = cx
		goto g
	}
	gT = cx
	gU = bB
	goto B
C:
	Fn2582(m, gO)
	a = m.M
	bA = gP
	bB = gQ
	bC = gR
	bD = gS
	goto n
D:
	gN = 0
	gO = gL
	gP = gN
	gQ = u
	gR = gM
	gS = gN
	goto C
o:
	if bz == 0 {
		bA = a9
		bB = ba
		bC = bb
		bD = bc
		goto n
	}
	gO = by
	gP = a9
	gQ = ba
	gR = bb
	gS = bc
	goto C
r:
	if cw == 0 {
		goto aQ
	}
	Fn2582(m, cr)
	a = m.M
aQ:
	if cv == 0 {
		goto aR
	}
	Fn2582(m, cs)
	a = m.M
aR:
	if cu != 0 {
		gT = bx
		gU = ct
		goto B
	}
	ae = bx
	goto g
b:
	if base.B2i32(aJ == bg)&base.B2i32(uint32(bh) < uint32(bg)) == 0 {
		bx = Y
		cr = C
		cs = D
		ct = E
		cu = F
		cv = G
		cw = H
		goto r
	}
	Fn3463(m, af+12)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if gK == 0 {
		by = C
		a9 = D
		ba = E
		bb = F
		bc = G
		bz = H
		goto o
	}
	bx = gK
	cr = C
	cs = D
	ct = E
	cu = F
	cv = G
	cw = H
	goto r
E:
	gJ = 0
	bA = gH
	bB = gJ
	bC = gJ
	bD = gI
	goto n
aM:
	if uint32(f) <= uint32(l) {
		goto aS
	}
	gb = 0
	gc = Fn3426(m, l, u, c, f)
	a = m.M
	if gc == gb {
		gH = B
		gI = a0
		goto E
	}
	ab = i
	Q = B
	ac = gc
	ad = f
	aE = 1
	aF = a0
	aG = gb
F:
	if b != 0 {
		goto aT
	}
	k = 19697544
c:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = k
	if k == 0 {
		by = ab
		a9 = Q
		ba = ac
		bb = aE
		bc = aF
		bz = aG
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if gp&32 == 0 {
		goto aU
	}
	if gp&64 != 0 {
		goto aV
	}
	gq = 28
aW:
	bu = k + gq
aX:
	gr = ad * b
	if gr == 0 {
		goto aY
	}
	base.MemoryCopy(m, bu, ab, gr)
aY:
	a7 = ad * c
	iV = base.B2i32(a7 == 0)
	if a7 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, bu+ad*aD, ac, a7)
aZ:
	if uint32(v) < 2 {
		Y = k
		C = ab
		D = Q
		E = ac
		F = aE
		G = aF
		H = aG
		goto b
	}
	gs = v + 1
	gt = aD
a0:
	R = gt + c
	bv = ab + R*ad
	bw = b - R
	switch ad + -1 {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iW&64 == 0 {
		goto G
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iX&64 == 0 {
		goto G
	}
	if c == 0 {
		a8 = R
		goto i
	}
	gu = 0
	gv = Fn3432(m, bv, bw, Q, c, 1)
	a = m.M
	if gv < gu {
		goto a4
	}
	gw = R
a5:
	aI = gw + gv
s:
	if aI == -1 {
		Y = k
		C = ab
		D = Q
		E = ac
		F = aE
		G = aF
		H = aG
		goto b
	}
	if a7 == 0 {
		goto a6
	}
	base.MemoryCopy(m, bu+aI*ad, ac, a7)
a6:
	gG = gs + -1
	if 2 < gG {
		gs = gG
		gt = aI
		goto a0
	}
	Y = k
	C = ab
	D = Q
	E = ac
	F = aE
	G = aF
	H = aG
	goto b
ah:
	if l3 == 0 {
		goto f
	}
	v = l3
	goto ai
aj:
	cE = 65535
	goto ak
al:
	cF = 255
	goto am
an:
	aJ = 127
	goto ao
ap:
	cH = 65535
	goto aq
ar:
	cI = 255
	goto as
at:
	bg = 127
	goto au
av:
	cK = 65535
	goto aw
ax:
	cL = 255
	goto ay
az:
	bh = 127
	goto aA
aB:
	j = aJ
	goto aC
aD:
	ig = base.B2i32(uint32(f) <= uint32(y))
	if ig == 0 {
		goto a7
	}
	p = S
	X = 0
a8:
	switch f + -1 {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	}
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto bc
	}
	if uint32(b) < uint32(v) {
		goto bd
	}
	eB = v
be:
	z = eB
t:
	if uint32(f) <= uint32(l) {
		goto bf
	}
	eG = 0
	eH = Fn3426(m, l, u, x, f)
	a = m.M
	if eH == eG {
		gH = p
		gI = X
		goto E
	}
	n = i
	g = p
	w = eH
	e = f
	N = 1
	O = X
	P = eG
H:
	eN = x - c
	if x <= c {
		goto bg
	}
	il = base.I32_div_s(b^2147483647, z)
	if il < eN {
		goto I
	}
bg:
	A = z*eN + b
	if A != 0 {
		goto bh
	}
	bx = 19697544
	cr = n
	cs = g
	ct = w
	cu = N
	cv = O
	cw = P
	goto r
aE:
	switch y + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = g1
J:
	cM = Fn3378(m, i, f, b, bi, 1)
	a = m.M
	if cM < 0 {
		goto f
	}
	switch l + -1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = g4
K:
	if b != 0 {
		goto bm
	}
	d = 19697544
d:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = d
	if d != 0 {
		goto bn
	}
	ae = 0
	goto g
bj:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	bi = g0
	goto J
bi:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bi = gZ
	goto J
bl:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bE = g3
	goto K
bk:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bE = g2
	goto K
bm:
	if 128 <= uint32(j) {
		goto bo
	}
	cN = 1
	aK = 20
	bj = cN
	bk = 0
	bl = 64
	al = cN
u:
	if -1 < b {
		goto bp
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, g6, 16782917)
	a = m.M
	d = g5
	goto d
bq:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, he, 16782867)
	a = m.M
	d = hd
	goto d
bo:
	bF = 28
	if !(256 <= uint32(j)) {
		cO = 1
		cP = 0
		aK = bF
		bj = cO
		bk = cP
		bl = cP
		al = cO
		goto u
	}
	if !(65536 <= uint32(j)) {
		cQ = 0
		aK = bF
		bj = cQ
		bk = 1
		bl = cQ
		al = 2
		goto u
	}
	if 1114112 <= uint32(j) {
		goto bq
	}
	bG = 0
	aK = bF
	bj = bG
	bk = bG
	bl = bG
	al = 4
	goto u
bp:
	if !(uint32(b) < uint32(int32(uint32(aK^2147483647)>>(uint(base.I32_ctz(al))%32)))) {
		g7 = Fn4493(m)
		a = m.M
		d = g7
		goto d
	}
	o = Fn2589(m, aK+al*(b+1))
	a = m.M
	if o == 0 {
		g8 = Fn4493(m)
		a = m.M
		d = g8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19646544
	cR = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = cR + 1
br:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b
	cS = o + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = g9&-256 | al<<2 | bl | 32
	if !(127 < uint32(j)) {
		ha = 0
		*(*uint8)(unsafe.Add(a, uint32(o+20+b))) = uint8(ha)
		d = o
		goto d
	}
	bH = o + 28
	if bj != 0 {
		hb = 0
		*(*uint8)(unsafe.Add(a, uint32(bH+b))) = uint8(hb)
		*(*int64)(unsafe.Add(a, uint32(o+20))) = 0
		d = o
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(o+20))) = 0
	if bk != 0 {
		hc = 0
		*(*uint16)(unsafe.Add(a, uint32(bH+b<<1))) = uint16(hc)
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bH+b<<2))) = 0
	d = o
	goto d
bn:
	T = 0
	if b == T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ag = U & 32
	if ag == 0 {
		goto bs
	}
	if U&64 != 0 {
		goto bt
	}
	cT = 28
bu:
	cU = l0 + cT
bv:
	cV = 7
	V = int32(uint32(U)>>2) & cV
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	am = int32(uint32(W)>>2) & cV
	ah = W & 32
	if ah == 0 {
		goto bw
	}
	if W&64 != 0 {
		goto bx
	}
	cW = 28
by:
	cX = d + cW
bz:
	if V != am {
		goto bA
	}
	cY = V * b
	if cY == 0 {
		goto L
	}
	cZ = V * T
	base.MemoryCopy(m, cX+cZ, cU+cZ, cY)
L:
	Fn3461(m, d, cM, bi, bE, v)
	a = m.M
	ey = 0
	Y = d
	C = i
	D = S
	E = u
	F = T
	G = ey
	H = ey
	goto b
a:
	goto L
bs:
	hf = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cU = hf
	goto bv
bt:
	cT = 20
	goto bu
bw:
	hg = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cX = hg
	goto bz
bx:
	cW = 20
	goto by
bA:
	hh = base.B2i32(V != 1)
	if V != 1 {
		goto M
	}
	if am != 2 {
		goto M
	}
	if ah == 0 {
		goto bB
	}
	if W&64 != 0 {
		goto bC
	}
	c0 = 28
bD:
	c1 = d + c0
bE:
	c2 = 0
	if ag == c2 {
		goto bF
	}
	if U&64 != 0 {
		goto bG
	}
	c3 = 28
bH:
	bI = l0 + c3
bI:
	c4 = c1 + c2
	aL = bI + T
	c5 = aL + b
	c6 = aL + b&-4
	if uint32(c6) <= uint32(aL) {
		bK = c4
		ap = aL
		goto bJ
	}
	an = c4
	ao = aL
bK:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(hk)
	c7 = 2
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	*(*uint16)(unsafe.Add(a, uint32(an+c7))) = uint16(hl)
	c8 = 4
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c7))))
	*(*uint16)(unsafe.Add(a, uint32(an+c8))) = uint16(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	*(*uint16)(unsafe.Add(a, uint32(an+6))) = uint16(hn)
	c9 = an + 8
	bJ = ao + c8
	if uint32(bJ) < uint32(c6) {
		an = c9
		ao = bJ
		goto bK
	}
	bK = c9
	ap = bJ
bJ:
	if uint32(c5) <= uint32(ap) {
		goto a
	}
	da = b + T + bI
	db = (da - ap) & 7
	if db != 0 {
		goto bL
	}
	dg = ap
	dh = bK
bM:
	if 4294967288 < uint32(ap-da) {
		goto a
	}
	I = dg
	J = dh
bN:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(hp)
	di = 2
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*uint16)(unsafe.Add(a, uint32(J+di))) = uint16(hq)
	dj = 4
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(I+di))))
	*(*uint16)(unsafe.Add(a, uint32(J+dj))) = uint16(hr)
	dk = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*uint16)(unsafe.Add(a, uint32(J+dk))) = uint16(hs)
	dl = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(I+dj))))
	*(*uint16)(unsafe.Add(a, uint32(J+dl))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(I+dk))))
	*(*uint16)(unsafe.Add(a, uint32(J+12))) = uint16(hv)
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(I+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+14))) = uint16(hw)
	dm = I + dl
	if uint32(dm) < uint32(c5) {
		I = dm
		J = J + 16
		goto bN
	}
	goto a
M:
	if V != 1 {
		goto N
	}
	if am != 4 {
		goto N
	}
	if ah == 0 {
		goto bO
	}
	if W&64 != 0 {
		goto bP
	}
	dn = 28
bQ:
	do = d + dn
bR:
	dp = 0
	if ag == dp {
		goto bS
	}
	if U&64 != 0 {
		goto bT
	}
	dq = 28
bU:
	bN = l0 + dq
bV:
	dr = do + dp
	aM = bN + T
	ds = aM + b
	dt = aM + b&-4
	if uint32(dt) <= uint32(aM) {
		bP = dr
		as = aM
		goto bW
	}
	aq = dr
	ar = aM
bX:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*int32)(unsafe.Add(a, uint32(aq))) = hz
	du = 4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	*(*int32)(unsafe.Add(a, uint32(aq+du))) = hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = hC
	dv = aq + 16
	bO = ar + du
	if uint32(bO) < uint32(dt) {
		aq = dv
		ar = bO
		goto bX
	}
	bP = dv
	as = bO
bW:
	if uint32(ds) <= uint32(as) {
		goto a
	}
	dw = b + T + bN
	dx = (dw - as) & 7
	if dx != 0 {
		goto bY
	}
	dC = as
	dD = bP
bZ:
	if 4294967288 < uint32(as-dw) {
		goto a
	}
	K = dC
	L = dD
b0:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(L))) = hE
	dE = 4
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	*(*int32)(unsafe.Add(a, uint32(L+dE))) = hF
	dF = 8
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	*(*int32)(unsafe.Add(a, uint32(L+dF))) = hG
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = hH
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(K+dE))))
	*(*int32)(unsafe.Add(a, uint32(L+16))) = hI
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	*(*int32)(unsafe.Add(a, uint32(L+20))) = hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(K+6))))
	*(*int32)(unsafe.Add(a, uint32(L+24))) = hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(K+7))))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = hL
	dG = K + dF
	if uint32(dG) < uint32(ds) {
		K = dG
		L = L + 32
		goto b0
	}
	goto a
bB:
	hi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c1 = hi
	goto bE
bC:
	c0 = 20
	goto bD
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bI = hj
	goto bI
bG:
	c3 = 20
	goto bH
bL:
	bL = ap
	bM = bK
	dc = db
b1:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(ho)
	dd = bM + 2
	de = bL + 1
	df = dc + -1
	if df != 0 {
		bL = de
		bM = dd
		dc = df
		goto b1
	}
	dg = de
	dh = dd
	goto bM
N:
	if V != 2 {
		goto O
	}
	if am != 4 {
		goto O
	}
	if ah == 0 {
		goto b2
	}
	if W&64 != 0 {
		goto b3
	}
	dH = 28
b4:
	dI = d + dH
b5:
	dJ = 0
	if ag == dJ {
		goto b6
	}
	if U&64 != 0 {
		goto b7
	}
	dK = 28
b8:
	dL = l0 + dK
b9:
	dM = dI + dJ
	dN = 1
	aN = dL + 0
	dO = aN + b<<(uint(dN)%32)
	dP = aN + b&2147483644<<(uint(dN)%32)
	if uint32(dP) <= uint32(aN) {
		dT = dM
		bT = aN
		goto ca
	}
	at = dM
	au = aN
cb:
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	dQ = 4
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(au+2))))
	*(*int32)(unsafe.Add(a, uint32(at+dQ))) = hP
	dR = 8
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(au+dQ))))
	*(*int32)(unsafe.Add(a, uint32(at+dR))) = hQ
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(au+6))))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = hR
	dS = at + 16
	bS = au + dR
	if uint32(bS) < uint32(dP) {
		at = dS
		au = bS
		goto cb
	}
	dT = dS
	bT = bS
ca:
	if uint32(dO) <= uint32(bT) {
		goto a
	}
	bU = dT
	bV = bT
cc:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	*(*int32)(unsafe.Add(a, uint32(bU))) = hS
	dU = bV + 2
	if uint32(dU) < uint32(dO) {
		bU = bU + 4
		bV = dU
		goto cc
	}
	goto a
bO:
	hx = *(*int32)(unsafe.Add(a, uint32(d+28)))
	do = hx
	goto bR
bP:
	dn = 20
	goto bQ
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bN = hy
	goto bV
bT:
	dq = 20
	goto bU
bY:
	bQ = as
	bR = bP
	dy = dx
cd:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*int32)(unsafe.Add(a, uint32(bR))) = hD
	dz = bR + 4
	dA = bQ + 1
	dB = dy + -1
	if dB != 0 {
		bQ = dA
		bR = dz
		dy = dB
		goto cd
	}
	dC = dA
	dD = dz
	goto bZ
O:
	if V != 2 {
		goto P
	}
	if am != 1 {
		goto P
	}
	if ah == 0 {
		goto ce
	}
	if W&64 != 0 {
		goto cf
	}
	dV = 28
cg:
	dW = d + dV
ch:
	if ag == 0 {
		goto ci
	}
	if U&64 != 0 {
		goto cj
	}
	dX = 28
ck:
	dY = l0 + dX
cl:
	dZ = dW + T
	d0 = 1
	aO = dY + 0
	d1 = aO + b<<(uint(d0)%32)
	d2 = aO + b&2147483644<<(uint(d0)%32)
	if uint32(d2) <= uint32(aO) {
		d6 = dZ
		bX = aO
		goto cm
	}
	av = dZ
	aw = aO
cn:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(hV)
	d3 = 2
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+d3))))
	*(*uint8)(unsafe.Add(a, uint32(av+1))) = uint8(hW)
	d4 = 4
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw+d4))))
	*(*uint8)(unsafe.Add(a, uint32(av+d3))) = uint8(hX)
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	*(*uint8)(unsafe.Add(a, uint32(av+3))) = uint8(hY)
	d5 = av + d4
	bW = aw + 8
	if uint32(bW) < uint32(d2) {
		av = d5
		aw = bW
		goto cn
	}
	d6 = d5
	bX = bW
cm:
	if uint32(d1) <= uint32(bX) {
		goto a
	}
	bY = d6
	bZ = bX
co:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(hZ)
	d7 = bZ + 2
	if uint32(d7) < uint32(d1) {
		bY = bY + 1
		bZ = d7
		goto co
	}
	goto a
b2:
	hM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dI = hM
	goto b5
b3:
	dH = 20
	goto b4
b6:
	hN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dL = hN
	goto b9
b7:
	dK = 20
	goto b8
P:
	if V != 4 {
		goto Q
	}
	if am != 1 {
		goto Q
	}
	if ah == 0 {
		goto cp
	}
	if W&64 != 0 {
		goto cq
	}
	d8 = 28
cr:
	d9 = d + d8
cs:
	if ag == 0 {
		goto ct
	}
	if U&64 != 0 {
		goto cu
	}
	ea = 28
cv:
	eb = l0 + ea
cw:
	ec = d9 + T
	ed = 2
	aP = eb + 0
	ee = aP + b<<(uint(ed)%32)
	ef = aP + b&1073741820<<(uint(ed)%32)
	if uint32(ef) <= uint32(aP) {
		ei = ec
		b1 = aP
		goto cx
	}
	ax = ec
	ay = aP
cy:
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(h2)
	eg = 4
	h3 = *(*int32)(unsafe.Add(a, uint32(ay+eg)))
	*(*uint8)(unsafe.Add(a, uint32(ax+1))) = uint8(h3)
	h4 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	*(*uint8)(unsafe.Add(a, uint32(ax+2))) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*uint8)(unsafe.Add(a, uint32(ax+3))) = uint8(h5)
	eh = ax + eg
	b0 = ay + 16
	if uint32(b0) < uint32(ef) {
		ax = eh
		ay = b0
		goto cy
	}
	ei = eh
	b1 = b0
cx:
	if uint32(ee) <= uint32(b1) {
		goto a
	}
	b2 = ei
	b3 = b1
cz:
	h6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(h6)
	ej = b3 + 4
	if uint32(ej) < uint32(ee) {
		b2 = b2 + 1
		b3 = ej
		goto cz
	}
	goto a
ce:
	hT = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dW = hT
	goto ch
cf:
	dV = 20
	goto cg
ci:
	hU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dY = hU
	goto cl
cj:
	dX = 20
	goto ck
Q:
	if ah == 0 {
		goto cA
	}
	if W&64 != 0 {
		goto cB
	}
	ek = 28
cC:
	el = d + ek
cD:
	em = 0
	if ag == em {
		goto cE
	}
	if U&64 != 0 {
		goto cF
	}
	en = 28
cG:
	eo = l0 + en
cH:
	ep = el + em
	eq = 2
	aQ = eo + 0
	er = aQ + b<<(uint(eq)%32)
	es = aQ + b&1073741820<<(uint(eq)%32)
	if uint32(es) <= uint32(aQ) {
		ew = ep
		b5 = aQ
		goto cI
	}
	az = ep
	aA = aQ
cJ:
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(h9)
	et = 4
	ia = *(*int32)(unsafe.Add(a, uint32(aA+et)))
	*(*uint16)(unsafe.Add(a, uint32(az+2))) = uint16(ia)
	eu = 8
	ib = *(*int32)(unsafe.Add(a, uint32(aA+eu)))
	*(*uint16)(unsafe.Add(a, uint32(az+et))) = uint16(ib)
	ic = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*uint16)(unsafe.Add(a, uint32(az+6))) = uint16(ic)
	ev = az + eu
	b4 = aA + 16
	if uint32(b4) < uint32(es) {
		az = ev
		aA = b4
		goto cJ
	}
	ew = ev
	b5 = b4
cI:
	if uint32(er) <= uint32(b5) {
		goto a
	}
	b6 = ew
	b7 = b5
cK:
	id = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(id)
	ex = b7 + 4
	if uint32(ex) < uint32(er) {
		b6 = b6 + 2
		b7 = ex
		goto cK
	}
	goto a
cp:
	h0 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	d9 = h0
	goto cs
cq:
	d8 = 20
	goto cr
ct:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eb = h1
	goto cw
cu:
	ea = 20
	goto cv
cA:
	h7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	el = h7
	goto cD
cB:
	ek = 20
	goto cC
cE:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eo = h8
	goto cH
cF:
	en = 20
	goto cG
aF:
	ez = Fn3426(m, y, S, c, f)
	a = m.M
	if ez != 0 {
		B = ez
		a0 = 1
		goto aG
	}
	ae = 0
	goto g
cL:
	ae = 0
	goto g
a7:
	eA = Fn3426(m, y, S, c, f)
	a = m.M
	if eA == 0 {
		goto cL
	}
	p = eA
	X = 1
	goto a8
v:
	if aR < 1 {
		a2 = p
		a3 = X
		goto l
	}
	eE = 0
	if eE < aR {
		goto cM
	}
	eF = eE
cN:
	z = eF
	goto t
bc:
	ij = Fn3429(m, i, b, p, c, v, 0)
	a = m.M
	aR = ij
	goto v
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto cO
	}
	if uint32(b) < uint32(v) {
		goto cP
	}
	eD = v
cQ:
	z = eD
	goto t
a9:
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto cR
	}
	if uint32(b) < uint32(v) {
		goto cS
	}
	eC = v
cT:
	z = eC
	goto t
bd:
	eB = b + 1
	goto be
cR:
	ih = Fn3427(m, i, b, p, c, v, 0)
	a = m.M
	aR = ih
	goto v
cS:
	eC = b + 1
	goto cT
cO:
	ii = Fn3428(m, i, b, p, c, v, 0)
	a = m.M
	aR = ii
	goto v
cP:
	eD = b + 1
	goto cQ
cM:
	eF = aR
	goto cN
bf:
	if !(uint32(f) < uint32(l)) {
		eI = 0
		n = i
		g = p
		w = u
		e = f
		N = eI
		O = X
		P = eI
		goto H
	}
	b8 = Fn3426(m, f, i, b, l)
	a = m.M
	if b8 == 0 {
		bA = p
		bB = u
		bC = 0
		bD = X
		goto n
	}
	if uint32(f) <= uint32(y) {
		b9 = p
		goto R
	}
	Fn2582(m, p)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if eJ&32 == 0 {
		goto cU
	}
	if eJ&64 != 0 {
		goto cV
	}
	eK = 28
cW:
	b9 = l1 + eK
R:
	ca = 0
	eL = Fn3426(m, y, b9, c, l)
	a = m.M
	if eL == ca {
		gL = b8
		gM = ca
		goto D
	}
	eM = 1
	n = b8
	g = eL
	w = u
	e = l
	N = ca
	O = eM
	P = eM
	goto H
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b9 = ik
	goto R
cV:
	eK = 20
	goto cW
I:
	iD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iD, 16876331)
	a = m.M
	by = n
	a9 = g
	ba = w
	bb = N
	bc = O
	bz = P
	goto o
bh:
	im = base.I32_div_u_s(int32(2147483647), e)
	if im < A {
		goto I
	}
	if A != 0 {
		goto cX
	}
	h = 19697544
e:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	if h == 0 {
		by = n
		a9 = g
		ba = w
		bb = N
		bc = O
		bz = P
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if eU&32 == 0 {
		goto cY
	}
	if eU&64 != 0 {
		goto cZ
	}
	eV = 28
c0:
	Z = h + eV
c1:
	eW = 0
	if eW < c {
		goto c2
	}
	if z < 1 {
		fI = 0
		cj = eW
		goto c3
	}
	aC = e * x
	iy = base.B2i32(aC == 0)
	if aC == 0 {
		goto c4
	}
	base.MemoryCopy(m, Z, w, aC)
c4:
	if z != 1 {
		goto c5
	}
	fG = 0
	fH = x
c6:
	fI = fH * e
	cj = fG
c3:
	fJ = (b - cj) * e
	if fJ == 0 {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	base.MemoryCopy(m, Z+fI, n+cj*e, fJ)
	Y = h
	C = n
	D = g
	E = w
	F = N
	G = O
	H = P
	goto b
cX:
	if 128 <= uint32(j) {
		goto c7
	}
	eO = 1
	aS = 20
	bm = eO
	bn = 0
	bo = 64
	aB = eO
w:
	if -1 < A {
		goto c8
	}
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, io, 16782917)
	a = m.M
	h = in
	goto e
c9:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, iw, 16782867)
	a = m.M
	h = iv
	goto e
c7:
	cb = 28
	if !(256 <= uint32(j)) {
		eP = 1
		eQ = 0
		aS = cb
		bm = eP
		bn = eQ
		bo = eQ
		aB = eP
		goto w
	}
	if !(65536 <= uint32(j)) {
		eR = 0
		aS = cb
		bm = eR
		bn = 1
		bo = eR
		aB = 2
		goto w
	}
	if 1114112 <= uint32(j) {
		goto c9
	}
	cc = 0
	aS = cb
	bm = cc
	bn = cc
	bo = cc
	aB = 4
	goto w
c8:
	if !(uint32(A) < uint32(int32(uint32(aS^2147483647)>>(uint(base.I32_ctz(aB))%32)))) {
		ip = Fn4493(m)
		a = m.M
		h = ip
		goto e
	}
	q = Fn2589(m, aS+aB*(A+1))
	a = m.M
	if q == 0 {
		iq = Fn4493(m)
		a = m.M
		h = iq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19646544
	eS = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < eS {
		goto da
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = eS + 1
da:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = A
	eT = q + 16
	ir = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ir&-256 | aB<<2 | bo | 32
	if !(127 < uint32(j)) {
		is = 0
		*(*uint8)(unsafe.Add(a, uint32(q+20+A))) = uint8(is)
		h = q
		goto e
	}
	cd = q + 28
	if bm != 0 {
		it = 0
		*(*uint8)(unsafe.Add(a, uint32(cd+A))) = uint8(it)
		*(*int64)(unsafe.Add(a, uint32(q+20))) = 0
		h = q
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(q+20))) = 0
	if bn != 0 {
		iu = 0
		*(*uint16)(unsafe.Add(a, uint32(cd+A<<1))) = uint16(iu)
		h = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cd+A<<2))) = 0
	h = q
	goto e
cY:
	ix = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Z = ix
	goto c1
cZ:
	eV = 20
	goto c0
c5:
	cg = Z
	ch = n
	fB = 0
	fC = x
db:
	if e == 0 {
		goto dc
	}
	base.MemoryCopy(m, cg+aC, ch, e)
dc:
	fD = cg + e*(x+1)
	if aC == 0 {
		goto dd
	}
	base.MemoryCopy(m, fD, w, aC)
dd:
	fE = 1
	fF = fC + x + fE
	ci = fB + fE
	if z+-1 != ci {
		cg = fD
		ch = ch + e
		fB = ci
		fC = fF
		goto db
	}
	fG = ci
	fH = fF
	goto c6
c2:
	if 1 <= z {
		goto de
	}
	eX = 0
	ak = eX
	aZ = eX
p:
	if b <= ak {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	fA = (b - ak) * e
	if fA == 0 {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	base.MemoryCopy(m, Z+aZ*e, n+ak*e, fA)
	Y = h
	C = n
	D = g
	E = w
	F = N
	G = O
	H = P
	goto b
de:
	if 0 < x {
		goto df
	}
	eY = 0
	r = eY
	aT = eY
	eZ = z
dg:
	aU = n + r*e
	bp = b - r
	switch e + -1 {
	default:
	case 1:
		goto dh
	case 2:
		goto di
	case 3:
		goto dj
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iz&64 == 0 {
		goto S
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iA&64 == 0 {
		goto S
	}
	if c == 0 {
		aV = r
		goto j
	}
	e0 = 0
	e1 = Fn3432(m, aU, bp, g, c, 1)
	a = m.M
	if e1 < e0 {
		goto dk
	}
	e2 = r
dl:
	ai = e2 + e1
x:
	if ai == -1 {
		ak = r
		aZ = aT
		goto p
	}
	if ai <= r {
		ce = aT
		goto dm
	}
	fc = ai - r
	fd = fc * e
	if fd == 0 {
		goto dn
	}
	base.MemoryCopy(m, Z+aT*e, aU, fd)
dn:
	ce = fc + aT
dm:
	fe = ai + c
	ff = eZ + -1
	if 0 < ff {
		r = fe
		aT = ce
		eZ = ff
		goto dg
	}
	ak = fe
	aZ = ce
	goto p
df:
	fg = e * x
	fh = 0
	s = fh
	aW = fh
	fi = z
do:
	aX = n + s*e
	bq = b - s
	switch e + -1 {
	default:
	case 1:
		goto dp
	case 2:
		goto dq
	case 3:
		goto dr
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iB&64 == 0 {
		goto T
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iC&64 == 0 {
		goto T
	}
	if c == 0 {
		aY = s
		goto k
	}
	fj = 0
	fk = Fn3432(m, aX, bq, g, c, 1)
	a = m.M
	if fk < fj {
		goto ds
	}
	fl = s
dt:
	aj = fl + fk
y:
	if aj == -1 {
		ak = s
		aZ = aW
		goto p
	}
	if aj <= s {
		cf = aW
		goto du
	}
	fv = aj - s
	fw = fv * e
	if fw == 0 {
		goto dv
	}
	base.MemoryCopy(m, Z+aW*e, aX, fw)
dv:
	cf = fv + aW
du:
	if fg == 0 {
		goto dw
	}
	base.MemoryCopy(m, Z+cf*e, w, fg)
dw:
	fx = aj + c
	fy = cf + x
	fz = fi + -1
	if 0 < fz {
		s = fx
		aW = fy
		fi = fz
		goto do
	}
	ak = fx
	aZ = fy
	goto p
di:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = aV
	goto x
dj:
	if c == 0 {
		aV = r
		goto j
	}
	e9 = 0
	fa = Fn3428(m, aU, bp, g, c, -1, 1)
	a = m.M
	if fa < e9 {
		goto dx
	}
	fb = r
dy:
	aV = fb + fa
	goto j
dh:
	if c == 0 {
		aV = r
		goto j
	}
	e6 = 0
	e7 = Fn3427(m, aU, bp, g, c, -1, 1)
	a = m.M
	if e7 < e6 {
		goto dz
	}
	e8 = r
dA:
	ai = e8 + e7
	goto x
S:
	if c == 0 {
		aV = r
		goto j
	}
	e3 = 0
	e4 = Fn3429(m, aU, bp, g, c, -1, 1)
	a = m.M
	if e4 < e3 {
		goto dB
	}
	e5 = r
dC:
	ai = e5 + e4
	goto x
dk:
	e2 = e0
	goto dl
dB:
	e5 = e3
	goto dC
dz:
	e8 = e6
	goto dA
dx:
	fb = e9
	goto dy
dq:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aj = aY
	goto y
dr:
	if c == 0 {
		aY = s
		goto k
	}
	fs = 0
	ft = Fn3428(m, aX, bq, g, c, -1, 1)
	a = m.M
	if ft < fs {
		goto dD
	}
	fu = s
dE:
	aY = fu + ft
	goto k
dp:
	if c == 0 {
		aY = s
		goto k
	}
	fp = 0
	fq = Fn3427(m, aX, bq, g, c, -1, 1)
	a = m.M
	if fq < fp {
		goto dF
	}
	fr = s
dG:
	aj = fr + fq
	goto y
T:
	if c == 0 {
		aY = s
		goto k
	}
	fm = 0
	fn = Fn3429(m, aX, bq, g, c, -1, 1)
	a = m.M
	if fn < fm {
		goto dH
	}
	fo = s
dI:
	aj = fo + fn
	goto y
ds:
	fl = fj
	goto dt
dH:
	fo = fm
	goto dI
dF:
	fr = fp
	goto dG
dD:
	fu = fs
	goto dE
aI:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = a1
	goto q
aJ:
	if c == 0 {
		a1 = aa
		goto h
	}
	fT = 0
	fU = Fn3428(m, i, b, B, c, -1, 1)
	a = m.M
	if fU < fT {
		goto dJ
	}
	fV = aa
dK:
	a1 = fV + fU
	goto h
aH:
	if c == 0 {
		a1 = aa
		goto h
	}
	fQ = 0
	fR = Fn3427(m, i, b, B, c, -1, 1)
	a = m.M
	if fR < fQ {
		goto dL
	}
	fS = aa
dM:
	aD = fS + fR
	goto q
A:
	if c == 0 {
		a1 = aa
		goto h
	}
	fN = 0
	fO = Fn3429(m, i, b, B, c, -1, 1)
	a = m.M
	if fO < fN {
		goto dN
	}
	fP = aa
dO:
	aD = fP + fO
	goto q
aK:
	fM = fK
	goto aL
dN:
	fP = fN
	goto dO
dL:
	fS = fQ
	goto dM
dJ:
	fV = fT
	goto dK
aN:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if iG&16 != 0 {
		goto dP
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	a5 = 0
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
	a5 = l0
	goto m
dP:
	fY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if fZ&64 != 0 {
		f4 = 127
		goto dQ
	}
	f0 = 2
	f1 = int32(uint32(fZ)>>(uint(f0)%32)) & 7
	if f1 == f0 {
		goto dR
	}
	f2 = 1114111
dS:
	if f1 == 1 {
		goto dT
	}
	f3 = f2
dU:
	f4 = f3
dQ:
	a4 = Fn3297(m, fY, f4)
	a = m.M
	if a4 != 0 {
		goto dV
	}
	a5 = 0
	goto m
dR:
	f2 = 65535
	goto dS
dT:
	f3 = 255
	goto dU
dV:
	f5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	if f5&32 == 0 {
		goto dW
	}
	if f5&64 != 0 {
		goto dX
	}
	f6 = 28
dY:
	f7 = a4 + f6
dZ:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ck&32 == 0 {
		goto d0
	}
	if ck&64 != 0 {
		goto d1
	}
	f8 = 28
d2:
	f9 = l0 + f8
d3:
	ga = int32(uint32(ck)>>2) & 7 * fY
	if ga == 0 {
		goto d4
	}
	base.MemoryCopy(m, f7, f9, ga)
d4:
	a5 = a4
	goto m
dW:
	iH = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	f7 = iH
	goto dZ
dX:
	f6 = 20
	goto dY
d0:
	iI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f9 = iI
	goto d3
d1:
	f8 = 20
	goto d2
aS:
	if !(uint32(f) < uint32(l)) {
		gd = 0
		ab = i
		Q = B
		ac = u
		ad = f
		aE = gd
		aF = a0
		aG = gd
		goto F
	}
	if uint32(f) <= uint32(y) {
		cl = B
		goto U
	}
	Fn2582(m, B)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ge&32 == 0 {
		goto d5
	}
	if ge&64 != 0 {
		goto d6
	}
	gf = 28
d7:
	cl = l1 + gf
U:
	cm = Fn3426(m, f, i, b, l)
	a = m.M
	if cm != 0 {
		goto d8
	}
	ae = 0
	goto g
d5:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cl = iJ
	goto U
d6:
	gf = 20
	goto d7
d8:
	cn = 0
	gg = Fn3426(m, y, cl, c, l)
	a = m.M
	if gg == cn {
		gL = cm
		gM = cn
		goto D
	}
	gh = 1
	ab = cm
	Q = gg
	ac = u
	ad = l
	aE = cn
	aF = gh
	aG = gh
	goto F
aT:
	if 128 <= uint32(j) {
		goto d9
	}
	gi = 1
	a6 = 20
	br = gi
	bs = 0
	bt = 64
	aH = gi
z:
	if -1 < b {
		goto ea
	}
	iK = 0
	iL = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, iL, 16782917)
	a = m.M
	k = iK
	goto c
eb:
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, iT, 16782867)
	a = m.M
	k = iS
	goto c
d9:
	co = 28
	if !(256 <= uint32(j)) {
		gj = 1
		gk = 0
		a6 = co
		br = gj
		bs = gk
		bt = gk
		aH = gj
		goto z
	}
	if !(65536 <= uint32(j)) {
		gl = 0
		a6 = co
		br = gl
		bs = 1
		bt = gl
		aH = 2
		goto z
	}
	if 1114112 <= uint32(j) {
		goto eb
	}
	cp = 0
	a6 = co
	br = cp
	bs = cp
	bt = cp
	aH = 4
	goto z
ea:
	if !(uint32(b) < uint32(int32(uint32(a6^2147483647)>>(uint(base.I32_ctz(aH))%32)))) {
		iM = Fn4493(m)
		a = m.M
		k = iM
		goto c
	}
	t = Fn2589(m, a6+aH*(b+1))
	a = m.M
	if t == 0 {
		iN = Fn4493(m)
		a = m.M
		k = iN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19646544
	gm = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < gm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = gm + 1
ec:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = b
	gn = t + 16
	iO = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = iO&-256 | aH<<2 | bt | 32
	if !(127 < uint32(j)) {
		iP = 0
		*(*uint8)(unsafe.Add(a, uint32(t+20+b))) = uint8(iP)
		k = t
		goto c
	}
	cq = t + 28
	if br != 0 {
		iQ = 0
		*(*uint8)(unsafe.Add(a, uint32(cq+b))) = uint8(iQ)
		*(*int64)(unsafe.Add(a, uint32(t+20))) = 0
		k = t
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(t+20))) = 0
	if bs != 0 {
		iR = 0
		*(*uint16)(unsafe.Add(a, uint32(cq+b<<1))) = uint16(iR)
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cq+b<<2))) = 0
	k = t
	goto c
aU:
	iU = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bu = iU
	goto aX
aV:
	gq = 20
	goto aW
a2:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = a8
	goto s
a3:
	if c == 0 {
		a8 = R
		goto i
	}
	gD = 0
	gE = Fn3428(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gE < gD {
		goto ed
	}
	gF = R
ee:
	a8 = gF + gE
	goto i
a1:
	if c == 0 {
		a8 = R
		goto i
	}
	gA = 0
	gB = Fn3427(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gB < gA {
		goto ef
	}
	gC = R
eg:
	aI = gC + gB
	goto s
G:
	if c == 0 {
		a8 = R
		goto i
	}
	gx = 0
	gy = Fn3429(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gy < gx {
		goto eh
	}
	gz = R
ei:
	aI = gz + gy
	goto s
a4:
	gw = gu
	goto a5
eh:
	gz = gx
	goto ei
ef:
	gC = gA
	goto eg
ed:
	gF = gD
	goto ee
}
func Fn3958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, c4, b, c5, aY, c6, c7, c8, aZ, L, c9, da, db, dc, ak, u int32
	var dd, de, W, X, df, dg, a0, a1, al, G, a2, a3, Y, a4, a5, Z int32
	var dh, di, am, a6, a7, a8, a9, ba, bb, an, bc, dj, bd, dk, be, f int32
	var bf, c, j, k, dl, dm, dn, do, bg, dp, bh, ao, dq, dr, ap, ds int32
	var bi, dt, du, bj, dv, bk, aq, dw, dx, ar, e, as, bl, bm, bn, dy int32
	var dz, dA, bo, bp, bq, aa, ab, dB, dC, br, n, bs, bt, bu, dD, bv int32
	var bw, bx, by, bz, at, bA, dE, bB, dF, x, bC, N, bD, bE, au, bF int32
	var bG, bH, dG, av, bI, dH, aw, bJ, bK, ax, bL, dI, d, H, dJ, dK int32
	var dL, O, ay, bM, bN, dM, dN, az, P, ac, bO, bP, bQ, bR, g, bS int32
	var dO, dP, dQ, dR, dS, ad, bT, bU, y, bV, bW, aA, aB, Q, aC, bX int32
	var bY, l, bZ, b0, dT, v, b1, aD, A, dU, R, aE, dV, dW, dX, dY int32
	var aF, dZ, b2, b3, I, d0, b4, b5, d1, b6, d2, b7, b8, d3, b9, ca int32
	var cb, cc, d4, B, aG, aH, d5, d6, d7, S, cd, d8, d9, ea, C, ae int32
	var ce, w, aI, eb, D, aJ, cf, aK, cg, ec, ch, aL, ci, aM, cj, aN int32
	var ck, ed, cl, aO, cm, ee, ef, J, cn, E, af, ag, co, cp, cq, o int32
	var T, aP, eg, eh, cr, ei, ah, ai, ej, ek, cs, z, ct, cu, cv, cw int32
	var cx, aQ, cy, el, cz, em, cA, en, aR, aS, cB, cC, h, aT, eo, cD int32
	var ep, aU, eq, er, es, et, cE, eu, ev, ew, U, ex, K, V, ey, cF int32
	var cG, cH, cI, ez, eA, i, eB, eC, eD, r, aV, cJ, aW, eE, eF, cK int32
	var cL, cM, eG, eH, cN, cO, cP, cQ, cR, p, cS, cT, F, cU, cV, q int32
	var s, aj, cW, cX, cY, cZ, c0, c1, c2, c3, t int32
	_, _, _, _ = d3, ew, eF, eH
	aX = 0
	c4 = m.G0
	b = c4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if 1 < l2 {
		goto S
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c5, 16804257)
	a = m.M
	t = aX
a:
	m.G0 = b + 64
	return t
S:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if c6 != 19605664 {
		c7 = 0
		c8 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, c8, 16855940)
		a = m.M
		t = c7
		goto a
	}
	aZ = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	c9 = *(*int32)(unsafe.Add(a, uint32(L+aZ)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+87))))
	if da&16 == 0 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dc, 16878418)
		a = m.M
		t = db
		goto a
	}
	ak = l1 + 8
	u = l2 + -2
	if u != 0 {
		goto T
	}
	f = 19731580
y:
	if f == 0 {
		t = 0
		goto a
	}
	if u == 0 {
		goto U
	}
	bf = 0
	c = bf
	j = bf
V:
	k = *(*int32)(unsafe.Add(a, uint32(ak+j<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+84)))
	if -1 < dm {
		goto W
	}
	if c != 0 {
		goto X
	}
	g = 0
d:
	bS = j + 1
	if bS != u {
		c = g
		j = bS
		goto V
	}
	if g == 0 {
		Q = f
		goto m
	}
	if g == 0 {
		goto Y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if dP&2 != 0 {
		goto Z
	}
Y:
	Fn4503(m, 16937432, 3284)
	a = m.M
	ad = 0
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		Q = ad
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		Q = ad
		goto m
	}
	aA = g
	aB = ad
z:
	Fn2323(m, aA)
	a = m.M
	Q = aB
m:
	if Q != 0 {
		l = Q
		goto A
	}
g:
	aC = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		t = aC
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		t = aC
		goto a
	}
	Fn2323(m, f)
	a = m.M
	t = aC
	goto a
T:
	if -1 < u {
		goto ab
	}
	Fn4503(m, 16937735, 40)
	a = m.M
B:
	be = 0
ac:
	f = be
	goto y
C:
	a2 = 0
	a3 = u
	Y = a2
	a4 = a2
ad:
	a5 = 1
	Z = *(*int32)(unsafe.Add(a, uint32(ak+Y)))
	if a4&a5 != 0 {
		am = a5
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	am = int32(uint32(di&64) >> 6)
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(G+Y+16))) = Z
	a7 = a3 + -1
	if a7 != 0 {
		a3 = a7
		Y = Y + 4
		a4 = am
		goto ad
	}
	if am == 0 {
		be = G
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+3836)))
	ba = a9 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	an = G + -8
	*(*int32)(unsafe.Add(a, uint32(bb))) = an
	bc = G + -4
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb | dj&3
	bd = a8 + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba))) = an
	f = G
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(al+12))) = -1
	G = al
	goto C
ab:
	if 20 < uint32(u) {
		goto ag
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[8]))
	W = de + u<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	if X == dd {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))) = dg + -1
	Fn2386(m, X)
	a = m.M
	al = X
	goto D
ah:
	a1 = Fn4493(m)
	a = m.M
	if a1 != 0 {
		G = a1
		goto C
	}
	goto B
E:
	a0 = Fn4590(m, 19637168, u)
	a = m.M
	if a0 != 0 {
		al = a0
		goto D
	}
	goto B
ag:
	if 536870907 < uint32(u) {
		goto ah
	}
	goto E
A:
	if l3 != 0 {
		goto ai
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	aH = bZ
aj:
	d5 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if d5 != 0 {
		goto ak
	}
	S = 19638356
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		C = aH
		ae = S
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cd + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = aH
	ae = d8
F:
	ce = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ce < 1 {
		E = ae
		goto n
	}
	w = ae
	aI = 0
am:
	eb = *(*int32)(unsafe.Add(a, uint32(l+16+aI<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(eb+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if aJ == 0 {
		goto an
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if cf < 1 {
		goto o
	}
	aK = aJ + 16
	cg = cf
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ec == D {
		J = w
		goto h
	}
	ch = cg + -1
	if ch == 0 {
		goto o
	}
	aK = aK + 4
	cg = ch
	goto ao
e:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto g
	}
	aA = y
	aB = 0
	goto z
U:
	l = f
	goto A
W:
	ds = Fn2340(m, k, 19702096, b+44)
	a = m.M
	if ds < 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bi != 0 {
		goto ap
	}
	if c != 0 {
		goto aq
	}
	g = 0
	goto d
X:
	if k == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+84)))
	if do&33554432 == 0 {
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bh = c + 8
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dp <= ao {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dq+ao<<2))) = k
	ap = 0
H:
	if 0 <= ap {
		g = c
		goto d
	}
	y = c
	goto e
G:
	Fn4503(m, 16937432, 569)
	a = m.M
	ap = -1
	goto H
as:
	dr = Fn1700(m, c, k)
	a = m.M
	ap = dr
	goto H
at:
	if c != 0 {
		d = c
		goto p
	}
	if -1 < j {
		goto au
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	x = 0
I:
	if x == 0 {
		goto av
	}
	if j == 0 {
		d = x
		goto p
	}
	if j == 1 {
		bJ = 0
		goto aw
	}
	bC = 0
	N = bC
	bD = bC
ax:
	bE = l1 + N
	au = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
ay:
	bG = 12
	bH = x + bG
	dG = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dG+N))) = au
	av = *(*int32)(unsafe.Add(a, uint32(bE+bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bI + 1
az:
	dH = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dH+N+4))) = av
	aw = bD + 2
	if j&-2 != aw {
		N = N + 8
		bD = aw
		goto ax
	}
	if j&1 == 0 {
		d = x
		goto p
	}
	bJ = aw
aw:
	bK = bJ << 2
	ax = *(*int32)(unsafe.Add(a, uint32(ak+bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL + 1
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(dI+bK))) = ax
	d = x
p:
	H = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+87))))
	if dK&2 != 0 {
		goto aB
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	P = -1
k:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < P {
		goto aC
	}
	if 1073741823 < ac {
		y = d
		goto e
	}
	bO = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		y = d
		goto e
	}
	Fn2323(m, e)
	a = m.M
	y = d
	goto e
i:
	if c != 0 {
		y = c
		goto e
	}
	goto g
ap:
	e = Fn903(m, bi, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bm
	if bm != 0 {
		goto J
	}
	Fn2323(m, as)
	a = m.M
J:
	if e == 0 {
		goto i
	}
	bn = 4
	dy = *(*int32)(unsafe.Add(a, uint32(e+bn)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+87))))
	if dz&bn != 0 {
		goto at
	}
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dA, 16900883)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
	goto i
aq:
	if k == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+84)))
	if du&33554432 == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bk = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dv <= aq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
	dw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dw+aq<<2))) = k
	ar = 0
L:
	if ar < 0 {
		y = c
		goto e
	}
	g = c
	goto d
K:
	Fn4503(m, 16937432, 569)
	a = m.M
	ar = -1
	goto L
aE:
	dx = Fn1700(m, c, k)
	a = m.M
	ar = dx
	goto L
aC:
	if 1073741823 < ac {
		g = d
		goto d
	}
	bR = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		g = d
		goto d
	}
	Fn2323(m, e)
	a = m.M
	g = d
	goto d
av:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto g
	}
	aA = e
	aB = 0
	goto z
au:
	bq = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	if ab == bq {
		goto aF
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10]))) = dC + -1
	Fn2386(m, ab)
	a = m.M
	n = ab
aG:
	if j != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
aI:
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	at = n + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = at
	bA = n + -4
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | dE&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = j
	*(*int32)(unsafe.Add(a, uint32(n+8))) = j
	bB = bw + 3824
	dF = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dF + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = at
	x = n
	goto I
M:
	x = bv
	goto I
aF:
	br = Fn4588(m, 19608672)
	a = m.M
	if br == 0 {
		bv = bq
		goto M
	}
	n = br
	goto aG
aH:
	bs = Fn2580(m, j, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bs
	if bs != 0 {
		goto aI
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto N
	}
	Fn2323(m, n)
	a = m.M
N:
	dD = Fn4493(m)
	a = m.M
	bv = dD
	goto M
aB:
	if d != e {
		goto aJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = Fn1703(m, d, 0, dL)
	a = m.M
	if O != 0 {
		goto aK
	}
	P = -1
	goto k
q:
	P = az
	goto k
aJ:
	if e != 0 {
		goto aL
	}
	dM = Fn1708(m, d, H, H, 0)
	a = m.M
	P = dM
	goto k
aK:
	ay = Fn1708(m, d, H, H, O)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		az = ay
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		az = ay
		goto q
	}
	Fn2323(m, O)
	a = m.M
	P = ay
	goto k
aL:
	dN = Fn1708(m, d, H, H, e)
	a = m.M
	az = dN
	goto q
Z:
	dQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dS = Fn2802(m, dQ, dR)
	a = m.M
	ad = dS
	goto aa
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto r
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto r
	}
	Fn2323(m, aj)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto s
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto s
	}
	Fn2323(m, q)
	a = m.M
s:
	if l == f {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto t
	}
	Fn2323(m, f)
	a = m.M
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		t = s
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		t = s
		goto a
	}
	Fn2323(m, l)
	a = m.M
	t = s
	goto a
j:
	aP = 0
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eh = Fn2340(m, eg, 19702660, b+60)
	a = m.M
	if eh < aP {
		q = o
		s = aP
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cr != 0 {
		goto aM
	}
	ei = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	if ai == ei {
		goto aN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49]))) = ek + -1
	Fn2386(m, ai)
	a = m.M
	z = ai
aO:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+3836)))
	cw = cv + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aQ = z + -8
	*(*int32)(unsafe.Add(a, uint32(cx))) = aQ
	cy = z + -4
	el = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx | el&3
	*(*int32)(unsafe.Add(a, uint32(z+28))) = ct
	*(*int32)(unsafe.Add(a, uint32(z+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(z+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ct
	cz = cu + 3824
	em = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw))) = aQ
	cA = z
aP:
	h = cA
u:
	if h == 0 {
		q = o
		s = aP
		goto b
	}
	aT = 0
	if h == aT {
		aU = aT
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(eo+56)))
	if cD == 0 {
		aU = aT
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	aU = base.B2i32(ep != 0)
O:
	if aU != 0 {
		goto aQ
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[3]))
	if T != 0 {
		cE = 16978059
		goto aR
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+56))
	et = *(*int32)(unsafe.Add(a, uint32(es+12)))
	cE = et
aR:
	eu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	ew = Fn4454(m, er, 16825724, b)
	a = m.M
	F = eq
l:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		q = o
		s = F
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		q = o
		s = F
		goto b
	}
	Fn2323(m, h)
	a = m.M
	q = o
	s = F
	goto b
aS:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+84)))
	if -1 < ea {
		o = v
		T = 1
		goto j
	}
	C = v
	ae = aG
	goto F
ai:
	b0 = 1
	dT = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = Fn1945(m, l3+16, b0, l1+l2<<2, b0, dT)
	a = m.M
	if v == 0 {
		b1 = 0
		q = b1
		s = b1
		goto b
	}
	aD = 19716356
	A = b + 56
	dU = m.G0
	R = dU - 16
	m.G0 = R
	aE = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if dV&32 != 0 {
		goto aT
	}
	if A == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
aU:
	if aE == 19614240 {
		goto aV
	}
	dW = Fn2866(m, aE, 19614240)
	a = m.M
	if dW == 0 {
		goto aW
	}
aV:
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dX, 16855102)
	a = m.M
	B = -1
f:
	m.G0 = R + 16
	if B < 0 {
		q = v
		s = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG != 0 {
		goto aS
	}
	aH = v
	goto aj
aT:
	dY = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dY != 0 {
		goto aX
	}
	aF = 0
	if A == aF {
		B = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = aF
	goto f
aW:
	Fn4503(m, 16937485, 3288)
	a = m.M
	B = -1
	goto f
aX:
	dZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if dZ != 19646544 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b2 != -1 {
		cc = b2
		goto P
	}
aY:
	b3 = Fn2347(m, aD)
	a = m.M
	if b3 != -1 {
		cc = b3
		goto P
	}
	I = Fn4477(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if d0 == b4 {
		goto aZ
	}
	Fn4456(m, I)
	a = m.M
v:
	cb = -1
	if A == 0 {
		B = cb
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = cb
	goto f
P:
	d4 = Fn1978(m, v, aD, cc, A)
	a = m.M
	B = d4
	goto f
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b5 != 19614240 {
		goto a0
	}
	b7 = 17017318
	b8 = b4
a1:
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = I
	d3 = Fn4454(m, b8, b7, R)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto v
	}
	Fn2323(m, I)
	a = m.M
	goto v
a0:
	d1 = Fn2866(m, b5, 19614240)
	a = m.M
	if d1 != 0 {
		goto a2
	}
	b6 = 17017359
a3:
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = b6
	b8 = d2
	goto a1
a2:
	b6 = 17017318
	goto a3
ak:
	d6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	S = d7
	goto al
a4:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == ag {
		o = C
		T = af
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		o = C
		T = af
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		o = C
		T = af
		goto j
	}
	Fn2323(m, ag)
	a = m.M
	o = C
	T = af
	goto j
a6:
	if E != 0 {
		goto a4
	}
	q = C
	s = 0
	goto b
n:
	goto a6
a7:
	E = J
	goto n
h:
	cn = aI + 1
	if cn != ce {
		w = J
		aI = cn
		goto am
	}
	goto a7
o:
	aM = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if aM == 0 {
		goto a8
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if cj < 1 {
		goto w
	}
	aN = aM + 16
	ck = cj
a9:
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ed == w {
		goto Q
	}
	cl = ck + -1
	if cl == 0 {
		goto w
	}
	aN = aN + 4
	ck = cl
	goto a9
an:
	aL = w
ba:
	if aL == D {
		J = w
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL+128)))
	if ci != 0 {
		aL = ci
		goto ba
	}
	if D == 19638760 {
		J = w
		goto h
	}
	goto o
Q:
	J = D
	goto h
w:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ef, 16818065)
	a = m.M
	E = ee
	goto n
a8:
	aO = D
bb:
	if aO == w {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aO+128)))
	if cm != 0 {
		aO = cm
		goto bb
	}
	if w == 19638760 {
		J = D
		goto h
	}
	goto w
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = Fn890(m, en, cr, b+44, 2, o)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cB {
		h = aR
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cC
	if cC != 0 {
		h = aR
		goto u
	}
	Fn2323(m, aS)
	a = m.M
	h = aR
	goto u
aN:
	cs = Fn4588(m, 19611248)
	a = m.M
	if cs != 0 {
		z = cs
		goto aO
	}
	Fn1928(m, 19614452)
	a = m.M
	cA = 0
	goto aP
aQ:
	U = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn4016(m, ex, aY, h, U, U, U)
	a = m.M
	if K == U {
		F = U
		goto l
	}
	if l == f {
		goto bc
	}
	V = Fn3310(m, 16941516)
	a = m.M
	if V != 0 {
		goto bd
	}
	cH = -1
be:
	if cH < 0 {
		p = 0
		goto c
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	cI = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn890(m, eA, ez, b+44, 3, o)
	a = m.M
	if i == 0 {
		p = cI
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+84)))
	if eC <= -1 {
		goto bf
	}
	p = i
c:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		F = p
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		F = p
		goto l
	}
	Fn2323(m, K)
	a = m.M
	F = p
	goto l
bd:
	ey = Fn512(m, h, V, f)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto R
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto R
	}
	Fn2323(m, V)
	a = m.M
R:
	cH = ey
	goto be
bf:
	eD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eD != 19576648 {
		p = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if r == 0 {
		goto bg
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		aW = aV
		goto bh
	}
	cJ = aV + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	aW = cJ
bh:
	if r == i {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	eF = Fn4454(m, eE, 16958283, b+32)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto x
	}
	Fn2323(m, r)
	a = m.M
x:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		p = cI
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	cP = 0
	if cO != 0 {
		p = cP
		goto c
	}
	cQ = i
	cR = cP
bj:
	Fn2323(m, cQ)
	a = m.M
	p = cR
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	eH = Fn4454(m, eG, 16976195, b+16)
	a = m.M
	goto x
bi:
	if !(aW <= 1073741823) {
		p = i
		goto c
	}
	cM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		p = i
		goto c
	}
	cQ = r
	cR = i
	goto bj
}
func Fn4625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var cT, b, cU, cV, aP, u, cW, cX, cY, aQ, cZ, c0, c1, c2, aR, v int32
	var c3, c4, c5, aS, c6, aT, c7, n, c, w, c8, c9, aU, da, h, o int32
	var p, aV, Y, aW, aX, aY, aZ, db, dc, dd, Z, x, aa, a0, a1, a2 int32
	var a3, a4, a5, de, df, dg, ab, ac, ad, a6, a7, dh, a8, a9, di, ba int32
	var e, bb, bc, J, bd, K, L, dj, ae, dk, be, dl, bf, dm, af, bg int32
	var bh, ag, bi, ah, dn, bj, bk, y, z, bl, bm, bn, ai, g, N, A int32
	var B, aj, do, i, ak, dp, dq, dr, bo, bp, q, ds, bq, br, dt, bs int32
	var du, bt, bu, dv, bv, bw, bx, dw, C, by, bz, bA, O, P, al, D int32
	var bB, bC, bD, Q, bE, bF, bG, d, E, am, r, bH, an, ao, dx, bI int32
	var bJ, ap, aq, bK, F, bL, bM, dy, bN, bO, ar, bP, bQ, as, bR, bS int32
	var dz, bT, bU, dA, bV, dB, at, bW, au, bX, bY, bZ, av, b0, b1, aw int32
	var j, b2, b3, b4, R, b5, ax, b6, ay, az, s, aA, dC, k, aB, dD int32
	var dE, dF, b7, b8, t, dG, b9, ca, dH, cb, dI, cc, cd, dJ, ce, cf int32
	var cg, dK, G, ch, ci, cj, S, T, aC, ck, cl, cm, cn, co, U, V int32
	var l, aD, aE, cp, dL, cq, cr, aF, aG, cs, H, ct, cu, dM, cv, cw int32
	var aH, cx, cy, aI, cz, cA, dN, cB, cC, dO, cD, dP, aJ, cE, aK, cF int32
	var cG, cH, cI, dQ, dR, aL, cJ, aM, cK, W, X, cL, cM, cN, cO, aN int32
	var cP, cQ, dS, dT, I, dU, aO, cR, cS, dV, dW, f int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cU, cY, c1, c5, dd, dg, dh, di, dv, dJ, dT, dW
	cT = m.G0
	b = cT - 160
	m.G0 = b
	if l4 != 0 {
		goto I
	}
	cU = 0
	cV = m.G0
	aP = 16
	u = cV - aP
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2536
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*int32)(unsafe.Add(a, _consts[11]))
	cY = Fn4459(m, cW, cX, 16855515, u)
	a = m.M
	m.G0 = u + aP
b:
	f = 0
a:
	m.G0 = b + 160
	return f
I:
	if l3 == 0 {
		goto J
	}
	aQ = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(l3+aQ)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&aQ == 0 {
		c1 = 0
		c2 = m.G0
		aR = 16
		v = c2 - aR
		m.G0 = v
		*(*int32)(unsafe.Add(a, uint32(v))) = 16938006
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2541
		c3 = *(*int32)(unsafe.Add(a, _consts[0]))
		c4 = *(*int32)(unsafe.Add(a, _consts[11]))
		c5 = Fn4459(m, c3, c4, 16855515, v)
		a = m.M
		m.G0 = v + aR
		goto b
	}
J:
	aS = l4 + 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if c6 == 4 {
		goto K
	}
	aT = 0
	c7 = Fn5066(m, aS, 1785, l4)
	a = m.M
	if c7 < aT {
		f = aT
		goto a
	}
K:
	if l0|l1 != 0 {
		goto L
	}
	n = l9
M:
	c = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	c8 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if l2 == 0 {
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	h = c9
	o = 0
m:
	p = c8 + c
	if l1 < l5 {
		goto n
	}
	if h|l7 != 0 {
		goto n
	}
	if l1 <= l6 {
		f = n
		goto a
	}
	if l8 != 0 {
		f = n
		goto a
	}
O:
	aV = h + l1
	if aV <= p {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if p == 1 {
		goto Q
	}
	aW = 16835006
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aW
	if l1 != 0 {
		goto S
	}
	aX = 17031635
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	if Y != 0 {
		goto U
	}
	aY = 16855972
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if Y != 0 {
		goto W
	}
	aZ = 17038680
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	dd = Fn4454(m, dc, 17010385, b)
	a = m.M
	f = db
	goto a
L:
	n = l0
	goto M
N:
	if l3 == 0 {
		aU = 0
		h = aU
		o = aU
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = da
	o = n + l1<<2
	goto m
Y:
	if l6 < l1 {
		goto Z
	}
	ba = l1
aa:
	if Z != 0 {
		goto ab
	}
	e = l1
ac:
	if e < 1 {
		goto o
	}
	bb = e & 3
	if uint32(e) < 4 {
		bg = 0
		goto ad
	}
	bc = 0
	J = bc
	bd = bc
ae:
	K = l9 + J
	L = n + J
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	ae = 4
	dk = *(*int32)(unsafe.Add(a, uint32(L+ae)))
	*(*int32)(unsafe.Add(a, uint32(K+ae))) = dk
	be = 8
	dl = *(*int32)(unsafe.Add(a, uint32(L+be)))
	*(*int32)(unsafe.Add(a, uint32(K+be))) = dl
	bf = 12
	dm = *(*int32)(unsafe.Add(a, uint32(L+bf)))
	*(*int32)(unsafe.Add(a, uint32(K+bf))) = dm
	af = bd + ae
	if e&2147483644 != af {
		J = J + 16
		bd = af
		goto ae
	}
	if bb == 0 {
		goto o
	}
	bg = af
ad:
	bh = bg << 2
	ag = l9 + bh
	bi = bb
	ah = n + bh
af:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	bj = 4
	bk = bi + -1
	if bk != 0 {
		ag = ag + bj
		bi = bk
		ah = ah + bj
		goto af
	}
o:
	if c < e {
		goto ag
	}
	y = c
ah:
	if p <= y {
		ax = h
		goto p
	}
	if l7 != 0 {
		goto ai
	}
	z = l5
aj:
	bl = w + 16
	if l2 == 0 {
		goto ak
	}
	bm = 2
	bn = y << (uint(bm) % 32)
	ai = bn - c<<(uint(bm)%32) + w + 16
	g = y
	N = l9 + bn
	A = h
al:
	if A == 0 {
		goto am
	}
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = b + 156
	do = m.G0
	i = do - 16
	m.G0 = i
	ak = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ak == 19614240 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dp&536870912 != 0 {
		goto e
	}
	dq = Fn2866(m, ak, 19614240)
	a = m.M
	if dq != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
q:
	m.G0 = i + 16
	if al < 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(N))) = D
	if D == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto s
	}
	Fn2323(m, D)
	a = m.M
s:
	Q = A + -1
t:
	bE = 4
	bF = g + 1
	if p != bF {
		ai = ai + bE
		g = bF
		N = N + bE
		A = Q
		goto al
	}
	ax = Q
p:
	if ax < 1 {
		f = l9
		goto a
	}
	if e <= c {
		goto c
	}
	b6 = w + 16
	if l2 == 0 {
		goto an
	}
	ay = b6
	az = c
ao:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 156
	dC = m.G0
	k = dC - 16
	m.G0 = k
	aB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aB == 19614240 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if dD&536870912 != 0 {
		goto f
	}
	dE = Fn2866(m, aB, 19614240)
	a = m.M
	if dE != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aC = -1
u:
	m.G0 = k + 16
	if aC < 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ck == 0 {
		goto ap
	}
	X = ck
	cL = s
	cM = az
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto v
	}
	Fn2323(m, X)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM + 1
	if aN != 0 {
		goto ar
	}
	cP = 16855972
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	if aN != 0 {
		goto at
	}
	cQ = 17038680
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	dT = Fn4454(m, dS, 17015942, b+128)
	a = m.M
	goto b
av:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ab != 0 {
		goto aw
	}
	ac = 17038680
ax:
	if ab != 0 {
		goto ay
	}
	ad = 16855972
az:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if l6 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	dh = Fn4454(m, a7, 16804009, b+32)
	a = m.M
	f = a6
	goto a
w:
	if c < l5 {
		goto aB
	}
	x = l5
aC:
	if x <= l1 {
		goto Y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x == 1 {
		goto aD
	}
	a0 = 16835006
aE:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a0
	if aa != 0 {
		goto aF
	}
	a1 = 16855972
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if aa != 0 {
		goto aH
	}
	a2 = 17038680
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = 16785802
	if x < l6 {
		goto aJ
	}
	a4 = 16779807
aK:
	if Z != 0 {
		goto aL
	}
	a5 = a4
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = Fn4454(m, df, 17010436, b+80)
	a = m.M
	f = de
	goto a
n:
	if l8 == 0 {
		goto O
	}
	Z = 1
	goto w
P:
	if l6 < l1 {
		goto av
	}
	Z = 0
	goto w
Q:
	aW = 17038680
	goto R
S:
	aX = 17038680
	goto T
U:
	aY = Y
	goto V
W:
	aZ = 17021373
	goto X
aB:
	x = c
	goto aC
aD:
	a0 = 17038680
	goto aE
aF:
	a1 = aa
	goto aG
aH:
	a2 = 17021373
	goto aI
aJ:
	a4 = a3
	goto aK
aL:
	a5 = a3
	goto aM
aw:
	ac = 17021373
	goto ax
ay:
	ad = ab
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l6
	if l6 == 1 {
		goto aN
	}
	a8 = 16835006
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	if l5 < l6 {
		goto aP
	}
	a9 = 16779807
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	di = Fn4454(m, a7, 17010436, b+48)
	a = m.M
	f = a6
	goto a
aN:
	a8 = 17038680
	goto aO
aP:
	a9 = 16784529
	goto aQ
Z:
	ba = l6
	goto aa
ab:
	e = ba
	goto ac
d:
	dU = *(*int32)(unsafe.Add(a, uint32(bl+(I-c)<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aO != 0 {
		goto aR
	}
	cR = 16855972
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if aO != 0 {
		goto aT
	}
	cS = 17038680
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I + 1
	dV = *(*int32)(unsafe.Add(a, _consts[3]))
	dW = Fn4454(m, dV, 17016161, b+112)
	a = m.M
	goto b
x:
	f = l9
	goto a
ag:
	y = e
	goto ah
ai:
	z = l7 + l6
	goto aj
ak:
	bG = l3 + 16
	d = y
	E = h
aV:
	if E == 0 {
		goto aW
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if am < 1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(bl+(d-c)<<2)))
	bH = am
	an = o
	ao = bG
aX:
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dx == r {
		goto aY
	}
	bI = 4
	bJ = bH + -1
	if bJ != 0 {
		bH = bJ
		an = an + bI
		ao = ao + bI
		goto aX
	}
	ap = o
	aq = bG
	bK = am
aZ:
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	if F != r {
		goto a0
	}
	bW = 1
a1:
	if bW == 0 {
		goto a2
	}
	au = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	if bX < 1073741824 {
		b1 = bX
		aw = au
		goto y
	}
	j = au
z:
	*(*int32)(unsafe.Add(a, uint32(l9+d<<2))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto A
	}
	Fn2323(m, j)
	a = m.M
A:
	R = E + -1
B:
	b5 = d + 1
	if b5 != p {
		d = b5
		E = R
		goto aV
	}
	ax = R
	goto p
r:
	if g < l5 {
		I = g
		goto d
	}
	if g < l6 {
		Q = A
		goto t
	}
	if g < z {
		I = g
		goto d
	}
	Q = A
	goto t
am:
	if z <= g {
		goto x
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	goto r
e:
	dr = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dr != 19646544 {
		goto a3
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bo != -1 {
		bx = bo
		goto C
	}
a3:
	bp = Fn2347(m, B)
	a = m.M
	if bp != -1 {
		bx = bp
		goto C
	}
	q = Fn4477(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	if ds == bq {
		goto a4
	}
	Fn4456(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto q
C:
	dw = Fn1934(m, l2, B, bx, i+12)
	a = m.M
	if dw != -3 {
		goto a5
	}
	O = 0
	P = -1
i:
	*(*int32)(unsafe.Add(a, uint32(aj))) = O
	al = P
	goto q
a4:
	br = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if br != 19614240 {
		goto a6
	}
	bt = 17017318
	bu = bq
a7:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	dv = Fn4454(m, bu, bt, i)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
	goto h
a6:
	dt = Fn2866(m, br, 19614240)
	a = m.M
	if dt != 0 {
		goto a8
	}
	bs = 17017359
a9:
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = bs
	bu = du
	goto a7
a8:
	bs = 17017318
	goto a9
a5:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == 0 {
		by = 0
		O = by
		P = by
		goto i
	}
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		O = C
		P = bz
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
	O = C
	P = bz
	goto i
g:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(l9+d<<2))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	if d < l5 {
		I = d
		goto d
	}
	if d < l6 {
		R = E
		goto B
	}
	if d < z {
		I = d
		goto d
	}
	R = E
	goto B
aW:
	if z <= d {
		goto x
	}
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 + 1
	j = aw
	goto z
aY:
	av = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		j = av
		goto z
	}
	b1 = b0
	aw = av
	goto y
a2:
	bY = 4
	bZ = bK + -1
	if bZ != 0 {
		ap = ap + bY
		aq = aq + bY
		bK = bZ
		goto aZ
	}
	goto g
a0:
	bL = 0
	bM = 8
	dy = *(*int32)(unsafe.Add(a, uint32(r+bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(F+bM)))
	if dy != bN {
		at = bL
		goto D
	}
	bO = 16
	ar = *(*int32)(unsafe.Add(a, uint32(r+bO)))
	bP = 2
	bQ = 7
	as = *(*int32)(unsafe.Add(a, uint32(F+bO)))
	bR = int32(uint32(as)>>(uint(bP)%32)) & bQ
	if int32(uint32(ar)>>(uint(bP)%32))&bQ != bR {
		at = bL
		goto D
	}
	if as&32 == 0 {
		goto ba
	}
	if as&64 != 0 {
		goto bb
	}
	bS = 28
bc:
	bT = F + bS
bd:
	if ar&32 == 0 {
		goto be
	}
	if ar&64 != 0 {
		goto bf
	}
	bU = 28
bg:
	bV = r + bU
bh:
	dB = Fn9530(m, bT, bV, bR*bN)
	a = m.M
	at = base.B2i32(dB == 0)
D:
	bW = at
	goto a1
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(F+28)))
	bT = dz
	goto bd
bb:
	bS = 20
	goto bc
be:
	dA = *(*int32)(unsafe.Add(a, uint32(r+28)))
	bV = dA
	goto bh
bf:
	bU = 20
	goto bg
j:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = W
	cL = l
	cM = U
	goto aq
E:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
	W = aM
	goto j
bi:
	aL = *(*int32)(unsafe.Add(a, uint32(aE)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cJ {
		W = aL
		goto j
	}
	aM = aL
	cK = cJ
	goto E
c:
	dR = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	Fn4623(m, l2, l3, w, dR)
	a = m.M
	goto b
an:
	cm = l3 + 8
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn < 1 {
		goto c
	}
	co = l3 + 16
	U = c
	V = cn
bj:
	if V < 1 {
		goto F
	}
	l = *(*int32)(unsafe.Add(a, uint32(b6+(U-c)<<2)))
	aD = co
	aE = o
	cp = V
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dL == l {
		goto bi
	}
	cq = 4
	cr = cp + -1
	if cr != 0 {
		aD = aD + cq
		aE = aE + cq
		cp = cr
		goto bk
	}
	aF = co
	aG = o
	cs = V
bl:
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if H != l {
		goto bm
	}
	cE = 1
bn:
	if cE == 0 {
		goto bo
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aG)))
	cF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cF < 1073741824 {
		aM = aK
		cK = cF
		goto E
	}
	W = aK
	goto j
f:
	dF = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if dF != 19646544 {
		goto bp
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if b7 != -1 {
		cg = b7
		goto G
	}
bp:
	b8 = Fn2347(m, s)
	a = m.M
	if b8 != -1 {
		cg = b8
		goto G
	}
	t = Fn4477(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	if dG == b9 {
		goto bq
	}
	Fn4456(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aC = -1
	goto u
G:
	dK = Fn1934(m, l2, s, cg, k+12)
	a = m.M
	if dK != -3 {
		goto br
	}
	S = 0
	T = -1
l:
	*(*int32)(unsafe.Add(a, uint32(aA))) = S
	aC = T
	goto u
bq:
	ca = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ca != 19614240 {
		goto bs
	}
	cc = 17017318
	cd = b9
bt:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	dJ = Fn4454(m, cd, cc, k)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
	goto k
bs:
	dH = Fn2866(m, ca, 19614240)
	a = m.M
	if dH != 0 {
		goto bu
	}
	cb = 17017359
bv:
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = cb
	cd = dI
	goto bt
bu:
	cb = 17017318
	goto bv
br:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if G == 0 {
		ch = 0
		S = ch
		T = ch
		goto l
	}
	ci = 1
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		S = G
		T = ci
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cj + 1
	S = G
	T = ci
	goto l
ap:
	cl = az + 1
	if e != cl {
		ay = ay + 4
		az = cl
		goto ao
	}
	goto c
F:
	cI = U + 1
	if cI == e {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	U = cI
	V = dQ
	goto bj
bo:
	cG = 4
	cH = cs + -1
	if cH != 0 {
		aF = aF + cG
		aG = aG + cG
		cs = cH
		goto bl
	}
	goto F
bm:
	ct = 0
	cu = 8
	dM = *(*int32)(unsafe.Add(a, uint32(l+cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(H+cu)))
	if dM != cv {
		aJ = ct
		goto H
	}
	cw = 16
	aH = *(*int32)(unsafe.Add(a, uint32(l+cw)))
	cx = 2
	cy = 7
	aI = *(*int32)(unsafe.Add(a, uint32(H+cw)))
	cz = int32(uint32(aI)>>(uint(cx)%32)) & cy
	if int32(uint32(aH)>>(uint(cx)%32))&cy != cz {
		aJ = ct
		goto H
	}
	if aI&32 == 0 {
		goto bw
	}
	if aI&64 != 0 {
		goto bx
	}
	cA = 28
by:
	cB = H + cA
bz:
	if aH&32 == 0 {
		goto bA
	}
	if aH&64 != 0 {
		goto bB
	}
	cC = 28
bC:
	cD = l + cC
bD:
	dP = Fn9530(m, cB, cD, cz*cv)
	a = m.M
	aJ = base.B2i32(dP == 0)
H:
	cE = aJ
	goto bn
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(H+28)))
	cB = dN
	goto bz
bx:
	cA = 20
	goto by
bA:
	dO = *(*int32)(unsafe.Add(a, uint32(l+28)))
	cD = dO
	goto bD
bB:
	cC = 20
	goto bC
ar:
	cP = aN
	goto as
at:
	cQ = 17021373
	goto au
aR:
	cR = aO
	goto aS
aT:
	cS = 17021373
	goto aU
}
func Fn4640(m *base.Module) {
	a := m.M
	var e, c, f, g, h, i, b, j, k, l, n, d, o, p, q int32
	_, _, _ = g, l, p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if f != 0 {
	} else {
		g = 0
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(h)
		i = m.G0
		b = i - 32
		m.G0 = b
		j = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 16983200
			*(*int32)(unsafe.Add(a, uint32(b))) = 16982789
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16980213
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16939955
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16980965
			l = Fn5146(m, 19926480, 73, 16823214, b)
			a = m.M
		}
		m.G0 = b + 32
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16944292
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19926480
		*(*int32)(unsafe.Add(a, uint32(c))) = 16982795
		n = m.G0
		d = n - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		o = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = Fn9516(m, 19947808, 300, 16823383, o)
		a = m.M
		q = 0
		*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(q)
		m.G0 = d + 16
	}
	m.G0 = c + 16
	return
}
func Fn4902(m *base.Module) int32 {
	a := m.M
	var bz, H, I, bA, bB, V, e, W, X, Y, Z, aa, L, ab, bC, ac int32
	var bD, d, bE, J, K, bF, bG, ad, f, ae, af, ag, ah, ai, N, aj int32
	var bH, ak, bI, b, O, al, am, an, bJ, bK, ao, bL, P, i, bM, ap int32
	var aq, bN, bO, n, bP, ar, as, Q, at, au, av, bQ, bR, aw, bS, R int32
	var j, bT, ax, ay, bU, bV, o, bW, az, aA, bX, bY, p, bZ, aB, aC int32
	var b0, b1, q, b2, aD, aE, b3, b4, r, b5, aF, aG, b6, b7, s, b8 int32
	var aH, aI, b9, ca, t, cb, aJ, aK, cc, cd, u, ce, aL, aM, cf, cg int32
	var v, ch, aN, aO, ci, cj, w, ck, aP, aQ, cl, cm, x, cn, aR, aS int32
	var co, cp, y, cq, aT, aU, cr, cs, z, ct, aV, aW, cu, cv, A, cw int32
	var aX, aY, cx, cy, B, cz, aZ, a0, cA, cB, C, cC, a1, a2, cD, cE int32
	var D, cF, a3, a4, cG, cH, E, cI, a5, a6, S, a7, a8, cJ, a9, ba int32
	var bb, bc, cK, k, cL, bd, be, g, T, bf, F, bg, bh, bi, cM, bj int32
	var bk, bl, bm, bn, bo, bp, G, h, cN, bq, br, c, bs, bt, U, bu int32
	var bv, bw, bx, by, l int32
	bz = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	if I == bz {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49]))) = bB + -1
	Fn2386(m, I)
	a = m.M
	e = I
H:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	L = e + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	ab = e + -4
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | bC&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = W
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = W
	ac = X + 3824
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	d = e
I:
	if d == 0 {
		return 0
	}
	bE = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	if K == bE {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = bG + -1
	Fn2386(m, K)
	a = m.M
	f = K
K:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	N = f + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	aj = f + -4
	bH = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | bH&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = ae
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ae
	ak = af + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	b = f
L:
	if b != 0 {
		goto M
	}
	c = 0
b:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	U = 0
	if c == U {
		l = U
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		l = U
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	bw = 0
	if bv != 0 {
		l = bw
		goto c
	}
	bx = bw
	by = c
N:
	Fn2323(m, by)
	a = m.M
	l = bx
c:
	return l
G:
	V = Fn4588(m, 19611248)
	a = m.M
	if V != 0 {
		e = V
		goto H
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto I
M:
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	if O != 0 {
		goto O
	}
	al = 19619644
	am = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < am {
		i = al
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = am + 1
	i = al
g:
	bM = Fn2031(m, b, 16880899, i)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if bM < 0 {
		goto a
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	n = Fn1784(m, bO)
	a = m.M
	if n == bN {
		goto a
	}
	bP = Fn2031(m, b, 16880867, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	if bP < 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	if Q != 0 {
		goto P
	}
	at = 19619644
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < au {
		j = at
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = au + 1
	j = at
j:
	bT = Fn2031(m, b, 16807747, j)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	if bT < 0 {
		goto a
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[63]))
	o = Fn1784(m, bV)
	a = m.M
	if o == bU {
		goto a
	}
	bW = Fn2031(m, b, 16807710, o)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if bW < 0 {
		goto a
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[64]))
	p = Fn1784(m, bY)
	a = m.M
	if p == bX {
		goto a
	}
	bZ = Fn2031(m, b, 16911570, p)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	if bZ < 0 {
		goto a
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[65]))
	q = Fn1784(m, b1)
	a = m.M
	if q == b0 {
		goto a
	}
	b2 = Fn2031(m, b, 16881831, q)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	if b2 < 0 {
		goto a
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[66]))
	r = Fn1784(m, b4)
	a = m.M
	if r == b3 {
		goto a
	}
	b5 = Fn2031(m, b, 16881913, r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	if b5 < 0 {
		goto a
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[67]))
	s = Fn1784(m, b7)
	a = m.M
	if s == b6 {
		goto a
	}
	b8 = Fn2031(m, b, 16881741, s)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto p
	}
	Fn2323(m, s)
	a = m.M
p:
	if b8 < 0 {
		goto a
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[68]))
	t = Fn1784(m, ca)
	a = m.M
	if t == b9 {
		goto a
	}
	cb = Fn2031(m, b, 16881880, t)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto q
	}
	Fn2323(m, t)
	a = m.M
q:
	if cb < 0 {
		goto a
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[69]))
	u = Fn1784(m, cd)
	a = m.M
	if u == cc {
		goto a
	}
	ce = Fn2031(m, b, 16881754, u)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto r
	}
	Fn2323(m, u)
	a = m.M
r:
	if ce < 0 {
		goto a
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[70]))
	v = Fn1784(m, cg)
	a = m.M
	if v == cf {
		goto a
	}
	ch = Fn2031(m, b, 16881864, v)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto s
	}
	Fn2323(m, v)
	a = m.M
s:
	if ch < 0 {
		goto a
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[71]))
	w = Fn1784(m, cj)
	a = m.M
	if w == ci {
		goto a
	}
	ck = Fn2031(m, b, 16881899, w)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2323(m, w)
	a = m.M
t:
	if ck < 0 {
		goto a
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[72]))
	x = Fn1784(m, cm)
	a = m.M
	if x == cl {
		goto a
	}
	cn = Fn2031(m, b, 16881844, x)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto u
	}
	Fn2323(m, x)
	a = m.M
u:
	if cn < 0 {
		goto a
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[73]))
	y = Fn1784(m, cp)
	a = m.M
	if y == co {
		goto a
	}
	cq = Fn2031(m, b, 16881817, y)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto v
	}
	Fn2323(m, y)
	a = m.M
v:
	if cq < 0 {
		goto a
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[74]))
	z = Fn1784(m, cs)
	a = m.M
	if z == cr {
		goto a
	}
	ct = Fn2031(m, b, 16881716, z)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto w
	}
	Fn2323(m, z)
	a = m.M
w:
	if ct < 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[75]))
	A = Fn1784(m, cv)
	a = m.M
	if A == cu {
		goto a
	}
	cw = Fn2031(m, b, 16881928, A)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto x
	}
	Fn2323(m, A)
	a = m.M
x:
	if cw < 0 {
		goto a
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[76]))
	B = Fn1784(m, cy)
	a = m.M
	if B == cx {
		goto a
	}
	cz = Fn2031(m, b, 16778816, B)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto y
	}
	Fn2323(m, B)
	a = m.M
y:
	if cz < 0 {
		goto a
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[77]))
	C = Fn1784(m, cB)
	a = m.M
	if C == cA {
		goto a
	}
	cC = Fn2031(m, b, 16881769, C)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto z
	}
	Fn2323(m, C)
	a = m.M
z:
	if cC < 0 {
		goto a
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[78]))
	D = Fn1784(m, cE)
	a = m.M
	if D == cD {
		goto a
	}
	cF = Fn2031(m, b, 16881792, D)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto A
	}
	Fn2323(m, D)
	a = m.M
A:
	if cF < 0 {
		goto a
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[79]))
	E = Fn1784(m, cH)
	a = m.M
	if E == cG {
		goto a
	}
	cI = Fn2031(m, b, 16881953, E)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto B
	}
	Fn2323(m, E)
	a = m.M
B:
	if -1 < cI {
		goto Q
	}
a:
	S = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		c = S
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		c = S
		goto b
	}
	Fn2323(m, b)
	a = m.M
	c = S
	goto b
J:
	ad = Fn4588(m, 19611248)
	a = m.M
	if ad != 0 {
		f = ad
		goto K
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto L
Q:
	cJ = Fn2031(m, d, 16881128, b)
	a = m.M
	if 0 <= cJ {
		goto R
	}
	c = b
	goto b
O:
	an = Fn9540(m, O)
	a = m.M
	if -1 < an {
		goto S
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bK, 16876201)
	a = m.M
	P = bJ
T:
	if P == 0 {
		goto a
	}
	i = P
	goto g
S:
	ao = 0
	bL = Fn3308(m, O, an, 1, ao, ao)
	a = m.M
	P = bL
	goto T
P:
	av = Fn9540(m, Q)
	a = m.M
	if -1 < av {
		goto U
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bR, 16876201)
	a = m.M
	R = bQ
V:
	if R == 0 {
		goto a
	}
	j = R
	goto j
U:
	aw = 0
	bS = Fn3308(m, Q, av, 1, aw, aw)
	a = m.M
	R = bS
	goto V
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto C
	}
	Fn2323(m, b)
	a = m.M
C:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	cK = *(*int32)(unsafe.Add(a, uint32(bc+3720)))
	k = Fn5190(m, cK+5816)
	a = m.M
	if k == bb {
		c = bb
		goto b
	}
	cL = Fn2031(m, d, 16881142, k)
	a = m.M
	if !(0 <= cL) {
		c = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto D
	}
	Fn2323(m, k)
	a = m.M
D:
	g = Fn1927(m)
	a = m.M
	if g == 0 {
		goto E
	}
	T = 17256016
	bf = 16783275
W:
	F = Fn4886(m, bc+4136, T, 0)
	a = m.M
	if F != 0 {
		goto X
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		G = bg
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi == 0 {
		goto e
	}
	G = bg
d:
	h = G
Y:
	if h == 0 {
		c = 0
		goto b
	}
	cN = Fn2031(m, d, 16881181, h)
	a = m.M
	if cN < 0 {
		c = h
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		l = d
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		l = d
		goto c
	}
	bx = d
	by = h
	goto N
E:
	G = 0
	goto d
Z:
	h = g
	goto Y
aa:
	bo = T + 36
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		T = bo
		bf = bp
		goto W
	}
	goto Z
e:
	Fn2323(m, g)
	a = m.M
	goto E
X:
	cM = Fn2031(m, g, bf, F)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto F
	}
	Fn2323(m, F)
	a = m.M
F:
	if -1 < cM {
		goto aa
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		G = bl
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		G = bl
		goto d
	}
	goto e
	goto e
}
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cd, c, ce, g, A, X, Y, Z, aa, ab, cf, h, B, ac, ad, ae int32
	var af, ag, cg, i, C, ah, ai, aj, ak, al, ch, j, D, am, an, ao int32
	var ap, aq, ci, ar, k, E, as, at, au, av, aw, cj, ax, l, F, ay int32
	var az, aA, aB, aC, ck, aD, n, G, aE, aF, aG, aH, aI, cl, aJ, o int32
	var H, aK, aL, aM, aN, aO, cm, p, aP, I, aQ, aR, aS, aT, aU, cn int32
	var q, aV, J, aW, aX, aY, aZ, a0, co, r, a1, K, a2, a3, a4, a5 int32
	var a6, cp, cq, a7, s, a8, L, a9, ba, bb, bc, bd, cr, t, be, N int32
	var bf, bg, bh, bi, bj, cs, d, bk, O, bl, bm, bn, bo, bp, ct, u int32
	var bq, P, br, bs, bt, bu, bv, cu, v, bw, Q, bx, by, bz, bA, bB int32
	var cv, e, bC, R, bD, bE, bF, bG, bH, cw, w, bI, S, bJ, bK, bL int32
	var bM, bN, x, bO, T, bP, bQ, bR, bS, bT, cx, y, bU, U, bV, bW int32
	var bX, bY, bZ, cy, z, b0, V, b1, b2, b3, b4, b5, cz, f, b6, W int32
	var b7, b8, b9, ca, cb, cc, b int32
	cd = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	c = -1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	g = Fn1784(m, ce)
	a = m.M
	if g == 0 {
		b = c
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		X = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < X {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1+16))) = g
		if A == 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(A)))
			if 1073741823 < Y {
			} else {
				Z = Y + -1
				*(*int32)(unsafe.Add(a, uint32(A))) = Z
				if Z != 0 {
				} else {
					Fn2323(m, A)
					a = m.M
				}
			}
		}
		aa = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ab
			if ab != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
		cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
		h = Fn1784(m, cf)
		a = m.M
		if h == 0 {
			b = c
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
			ac = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < ac {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l1+20))) = h
			if B == 0 {
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(B)))
				if 1073741823 < ad {
				} else {
					ae = ad + -1
					*(*int32)(unsafe.Add(a, uint32(B))) = ae
					if ae != 0 {
					} else {
						Fn2323(m, B)
						a = m.M
					}
				}
			}
			af = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < af {
			} else {
				ag = af + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = ag
				if ag != 0 {
				} else {
					Fn2323(m, h)
					a = m.M
				}
			}
			cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
			i = Fn1784(m, cg)
			a = m.M
			if i == 0 {
				b = c
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(l1+24)))
				ah = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < ah {
				} else {
					*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
				}
				*(*int32)(unsafe.Add(a, uint32(l1+24))) = i
				if C == 0 {
				} else {
					ai = *(*int32)(unsafe.Add(a, uint32(C)))
					if 1073741823 < ai {
					} else {
						aj = ai + -1
						*(*int32)(unsafe.Add(a, uint32(C))) = aj
						if aj != 0 {
						} else {
							Fn2323(m, C)
							a = m.M
						}
					}
				}
				ak = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < ak {
				} else {
					al = ak + -1
					*(*int32)(unsafe.Add(a, uint32(i))) = al
					if al != 0 {
					} else {
						Fn2323(m, i)
						a = m.M
					}
				}
				ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
				j = Fn1784(m, ch)
				a = m.M
				if j == 0 {
					b = c
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					am = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < am {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
					}
					*(*int32)(unsafe.Add(a, uint32(l1+28))) = j
					if D == 0 {
					} else {
						an = *(*int32)(unsafe.Add(a, uint32(D)))
						if 1073741823 < an {
						} else {
							ao = an + -1
							*(*int32)(unsafe.Add(a, uint32(D))) = ao
							if ao != 0 {
							} else {
								Fn2323(m, D)
								a = m.M
							}
						}
					}
					ap = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < ap {
					} else {
						aq = ap + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = aq
						if aq != 0 {
						} else {
							Fn2323(m, j)
							a = m.M
						}
					}
					ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
					ar = 0
					k = Fn1784(m, base.B2i32(ci == ar))
					a = m.M
					if k == ar {
						b = c
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(l1+32)))
						as = *(*int32)(unsafe.Add(a, uint32(k)))
						if 1073741823 < as {
						} else {
							*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
						}
						*(*int32)(unsafe.Add(a, uint32(l1+32))) = k
						if E == 0 {
						} else {
							at = *(*int32)(unsafe.Add(a, uint32(E)))
							if 1073741823 < at {
							} else {
								au = at + -1
								*(*int32)(unsafe.Add(a, uint32(E))) = au
								if au != 0 {
								} else {
									Fn2323(m, E)
									a = m.M
								}
							}
						}
						av = *(*int32)(unsafe.Add(a, uint32(k)))
						if 1073741823 < av {
						} else {
							aw = av + -1
							*(*int32)(unsafe.Add(a, uint32(k))) = aw
							if aw != 0 {
							} else {
								Fn2323(m, k)
								a = m.M
							}
						}
						cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
						ax = 0
						l = Fn1784(m, base.B2i32(cj == ax))
						a = m.M
						if l == ax {
							b = c
						} else {
							F = *(*int32)(unsafe.Add(a, uint32(l1+36)))
							ay = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < ay {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
							}
							*(*int32)(unsafe.Add(a, uint32(l1+36))) = l
							if F == 0 {
							} else {
								az = *(*int32)(unsafe.Add(a, uint32(F)))
								if 1073741823 < az {
								} else {
									aA = az + -1
									*(*int32)(unsafe.Add(a, uint32(F))) = aA
									if aA != 0 {
									} else {
										Fn2323(m, F)
										a = m.M
									}
								}
							}
							aB = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < aB {
							} else {
								aC = aB + -1
								*(*int32)(unsafe.Add(a, uint32(l))) = aC
								if aC != 0 {
								} else {
									Fn2323(m, l)
									a = m.M
								}
							}
							ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86])))
							aD = 0
							n = Fn1784(m, base.B2i32(ck == aD))
							a = m.M
							if n == aD {
								b = c
							} else {
								G = *(*int32)(unsafe.Add(a, uint32(l1+40)))
								aE = *(*int32)(unsafe.Add(a, uint32(n)))
								if 1073741823 < aE {
								} else {
									*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
								}
								*(*int32)(unsafe.Add(a, uint32(l1+40))) = n
								if G == 0 {
								} else {
									aF = *(*int32)(unsafe.Add(a, uint32(G)))
									if 1073741823 < aF {
									} else {
										aG = aF + -1
										*(*int32)(unsafe.Add(a, uint32(G))) = aG
										if aG != 0 {
										} else {
											Fn2323(m, G)
											a = m.M
										}
									}
								}
								aH = *(*int32)(unsafe.Add(a, uint32(n)))
								if 1073741823 < aH {
								} else {
									aI = aH + -1
									*(*int32)(unsafe.Add(a, uint32(n))) = aI
									if aI != 0 {
									} else {
										Fn2323(m, n)
										a = m.M
									}
								}
								cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
								aJ = 0
								o = Fn1784(m, base.B2i32(cl == aJ))
								a = m.M
								if o == aJ {
									b = c
								} else {
									H = *(*int32)(unsafe.Add(a, uint32(l1+44)))
									aK = *(*int32)(unsafe.Add(a, uint32(o)))
									if 1073741823 < aK {
									} else {
										*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
									}
									*(*int32)(unsafe.Add(a, uint32(l1+44))) = o
									if H == 0 {
									} else {
										aL = *(*int32)(unsafe.Add(a, uint32(H)))
										if 1073741823 < aL {
										} else {
											aM = aL + -1
											*(*int32)(unsafe.Add(a, uint32(H))) = aM
											if aM != 0 {
											} else {
												Fn2323(m, H)
												a = m.M
											}
										}
									}
									aN = *(*int32)(unsafe.Add(a, uint32(o)))
									if 1073741823 < aN {
									} else {
										aO = aN + -1
										*(*int32)(unsafe.Add(a, uint32(o))) = aO
										if aO != 0 {
										} else {
											Fn2323(m, o)
											a = m.M
										}
									}
									cm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
									p = Fn1784(m, cm)
									a = m.M
									if p == 0 {
										b = c
									} else {
										aP = 8
										I = Fn2764(m, l1, aP)
										a = m.M
										aQ = *(*int32)(unsafe.Add(a, uint32(p)))
										if 1073741823 < aQ {
										} else {
											*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
										}
										Fn2763(m, l1, aP, p)
										a = m.M
										if I == 0 {
										} else {
											aR = *(*int32)(unsafe.Add(a, uint32(I)))
											if 1073741823 < aR {
											} else {
												aS = aR + -1
												*(*int32)(unsafe.Add(a, uint32(I))) = aS
												if aS != 0 {
												} else {
													Fn2323(m, I)
													a = m.M
												}
											}
										}
										aT = *(*int32)(unsafe.Add(a, uint32(p)))
										if 1073741823 < aT {
										} else {
											aU = aT + -1
											*(*int32)(unsafe.Add(a, uint32(p))) = aU
											if aU != 0 {
											} else {
												Fn2323(m, p)
												a = m.M
											}
										}
										cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
										q = Fn1784(m, cn)
										a = m.M
										if q == 0 {
											b = c
										} else {
											aV = 9
											J = Fn2764(m, l1, aV)
											a = m.M
											aW = *(*int32)(unsafe.Add(a, uint32(q)))
											if 1073741823 < aW {
											} else {
												*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
											}
											Fn2763(m, l1, aV, q)
											a = m.M
											if J == 0 {
											} else {
												aX = *(*int32)(unsafe.Add(a, uint32(J)))
												if 1073741823 < aX {
												} else {
													aY = aX + -1
													*(*int32)(unsafe.Add(a, uint32(J))) = aY
													if aY != 0 {
													} else {
														Fn2323(m, J)
														a = m.M
													}
												}
											}
											aZ = *(*int32)(unsafe.Add(a, uint32(q)))
											if 1073741823 < aZ {
											} else {
												a0 = aZ + -1
												*(*int32)(unsafe.Add(a, uint32(q))) = a0
												if a0 != 0 {
												} else {
													Fn2323(m, q)
													a = m.M
												}
											}
											co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
											r = Fn1784(m, co)
											a = m.M
											if r == 0 {
												b = c
											} else {
												a1 = 10
												K = Fn2764(m, l1, a1)
												a = m.M
												a2 = *(*int32)(unsafe.Add(a, uint32(r)))
												if 1073741823 < a2 {
												} else {
													*(*int32)(unsafe.Add(a, uint32(r))) = a2 + 1
												}
												Fn2763(m, l1, a1, r)
												a = m.M
												if K == 0 {
												} else {
													a3 = *(*int32)(unsafe.Add(a, uint32(K)))
													if 1073741823 < a3 {
													} else {
														a4 = a3 + -1
														*(*int32)(unsafe.Add(a, uint32(K))) = a4
														if a4 != 0 {
														} else {
															Fn2323(m, K)
															a = m.M
														}
													}
												}
												a5 = *(*int32)(unsafe.Add(a, uint32(r)))
												if 1073741823 < a5 {
												} else {
													a6 = a5 + -1
													*(*int32)(unsafe.Add(a, uint32(r))) = a6
													if a6 != 0 {
													} else {
														Fn2323(m, r)
														a = m.M
													}
												}
												cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
												if cp != 0 {
													cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
													a7 = base.B2i32(cq != 0)
												} else {
													a7 = 1
												}
												s = Fn1784(m, a7)
												a = m.M
												if s == 0 {
													b = c
												} else {
													a8 = 11
													L = Fn2764(m, l1, a8)
													a = m.M
													a9 = *(*int32)(unsafe.Add(a, uint32(s)))
													if 1073741823 < a9 {
													} else {
														*(*int32)(unsafe.Add(a, uint32(s))) = a9 + 1
													}
													Fn2763(m, l1, a8, s)
													a = m.M
													if L == 0 {
													} else {
														ba = *(*int32)(unsafe.Add(a, uint32(L)))
														if 1073741823 < ba {
														} else {
															bb = ba + -1
															*(*int32)(unsafe.Add(a, uint32(L))) = bb
															if bb != 0 {
															} else {
																Fn2323(m, L)
																a = m.M
															}
														}
													}
													bc = *(*int32)(unsafe.Add(a, uint32(s)))
													if 1073741823 < bc {
													} else {
														bd = bc + -1
														*(*int32)(unsafe.Add(a, uint32(s))) = bd
														if bd != 0 {
														} else {
															Fn2323(m, s)
															a = m.M
														}
													}
													cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
													t = Fn1784(m, cr)
													a = m.M
													if t == 0 {
														b = c
													} else {
														be = 12
														N = Fn2764(m, l1, be)
														a = m.M
														bf = *(*int32)(unsafe.Add(a, uint32(t)))
														if 1073741823 < bf {
														} else {
															*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
														}
														Fn2763(m, l1, be, t)
														a = m.M
														if N == 0 {
														} else {
															bg = *(*int32)(unsafe.Add(a, uint32(N)))
															if 1073741823 < bg {
															} else {
																bh = bg + -1
																*(*int32)(unsafe.Add(a, uint32(N))) = bh
																if bh != 0 {
																} else {
																	Fn2323(m, N)
																	a = m.M
																}
															}
														}
														bi = *(*int32)(unsafe.Add(a, uint32(t)))
														if 1073741823 < bi {
														} else {
															bj = bi + -1
															*(*int32)(unsafe.Add(a, uint32(t))) = bj
															if bj != 0 {
															} else {
																Fn2323(m, t)
																a = m.M
															}
														}
														cs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
														if cs != 0 {
															d = 19571608
														} else {
															d = 19571624
														}
														if d == 0 {
															b = c
														} else {
															bk = 13
															O = Fn2764(m, l1, bk)
															a = m.M
															bl = *(*int32)(unsafe.Add(a, uint32(d)))
															if 1073741823 < bl {
															} else {
																*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
															}
															Fn2763(m, l1, bk, d)
															a = m.M
															if O == 0 {
															} else {
																bm = *(*int32)(unsafe.Add(a, uint32(O)))
																if 1073741823 < bm {
																} else {
																	bn = bm + -1
																	*(*int32)(unsafe.Add(a, uint32(O))) = bn
																	if bn != 0 {
																	} else {
																		Fn2323(m, O)
																		a = m.M
																	}
																}
															}
															bo = *(*int32)(unsafe.Add(a, uint32(d)))
															if 1073741823 < bo {
															} else {
																bp = bo + -1
																*(*int32)(unsafe.Add(a, uint32(d))) = bp
																if bp != 0 {
																} else {
																	Fn2323(m, d)
																	a = m.M
																}
															}
															ct = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[95])))
															u = Fn1784(m, ct)
															a = m.M
															if u == 0 {
																b = c
															} else {
																bq = 14
																P = Fn2764(m, l1, bq)
																a = m.M
																br = *(*int32)(unsafe.Add(a, uint32(u)))
																if 1073741823 < br {
																} else {
																	*(*int32)(unsafe.Add(a, uint32(u))) = br + 1
																}
																Fn2763(m, l1, bq, u)
																a = m.M
																if P == 0 {
																} else {
																	bs = *(*int32)(unsafe.Add(a, uint32(P)))
																	if 1073741823 < bs {
																	} else {
																		bt = bs + -1
																		*(*int32)(unsafe.Add(a, uint32(P))) = bt
																		if bt != 0 {
																		} else {
																			Fn2323(m, P)
																			a = m.M
																		}
																	}
																}
																bu = *(*int32)(unsafe.Add(a, uint32(u)))
																if 1073741823 < bu {
																} else {
																	bv = bu + -1
																	*(*int32)(unsafe.Add(a, uint32(u))) = bv
																	if bv != 0 {
																	} else {
																		Fn2323(m, u)
																		a = m.M
																	}
																}
																cu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
																v = Fn1784(m, cu)
																a = m.M
																if v == 0 {
																	b = c
																} else {
																	bw = 15
																	Q = Fn2764(m, l1, bw)
																	a = m.M
																	bx = *(*int32)(unsafe.Add(a, uint32(v)))
																	if 1073741823 < bx {
																	} else {
																		*(*int32)(unsafe.Add(a, uint32(v))) = bx + 1
																	}
																	Fn2763(m, l1, bw, v)
																	a = m.M
																	if Q == 0 {
																	} else {
																		by = *(*int32)(unsafe.Add(a, uint32(Q)))
																		if 1073741823 < by {
																		} else {
																			bz = by + -1
																			*(*int32)(unsafe.Add(a, uint32(Q))) = bz
																			if bz != 0 {
																			} else {
																				Fn2323(m, Q)
																				a = m.M
																			}
																		}
																	}
																	bA = *(*int32)(unsafe.Add(a, uint32(v)))
																	if 1073741823 < bA {
																	} else {
																		bB = bA + -1
																		*(*int32)(unsafe.Add(a, uint32(v))) = bB
																		if bB != 0 {
																		} else {
																			Fn2323(m, v)
																			a = m.M
																		}
																	}
																	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
																	if cv != 0 {
																		e = 19571608
																	} else {
																		e = 19571624
																	}
																	if e == 0 {
																		b = c
																	} else {
																		bC = 16
																		R = Fn2764(m, l1, bC)
																		a = m.M
																		bD = *(*int32)(unsafe.Add(a, uint32(e)))
																		if 1073741823 < bD {
																		} else {
																			*(*int32)(unsafe.Add(a, uint32(e))) = bD + 1
																		}
																		Fn2763(m, l1, bC, e)
																		a = m.M
																		if R == 0 {
																		} else {
																			bE = *(*int32)(unsafe.Add(a, uint32(R)))
																			if 1073741823 < bE {
																			} else {
																				bF = bE + -1
																				*(*int32)(unsafe.Add(a, uint32(R))) = bF
																				if bF != 0 {
																				} else {
																					Fn2323(m, R)
																					a = m.M
																				}
																			}
																		}
																		bG = *(*int32)(unsafe.Add(a, uint32(e)))
																		if 1073741823 < bG {
																		} else {
																			bH = bG + -1
																			*(*int32)(unsafe.Add(a, uint32(e))) = bH
																			if bH != 0 {
																			} else {
																				Fn2323(m, e)
																				a = m.M
																			}
																		}
																		cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
																		w = Fn1784(m, cw)
																		a = m.M
																		if w == 0 {
																			b = c
																		} else {
																			bI = 17
																			S = Fn2764(m, l1, bI)
																			a = m.M
																			bJ = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < bJ {
																			} else {
																				*(*int32)(unsafe.Add(a, uint32(w))) = bJ + 1
																			}
																			Fn2763(m, l1, bI, w)
																			a = m.M
																			if S == 0 {
																			} else {
																				bK = *(*int32)(unsafe.Add(a, uint32(S)))
																				if 1073741823 < bK {
																				} else {
																					bL = bK + -1
																					*(*int32)(unsafe.Add(a, uint32(S))) = bL
																					if bL != 0 {
																					} else {
																						Fn2323(m, S)
																						a = m.M
																					}
																				}
																			}
																			bM = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < bM {
																			} else {
																				bN = bM + -1
																				*(*int32)(unsafe.Add(a, uint32(w))) = bN
																				if bN != 0 {
																				} else {
																					Fn2323(m, w)
																					a = m.M
																				}
																			}
																			x = Fn1784(m, 1)
																			a = m.M
																			if x == 0 {
																				b = c
																			} else {
																				bO = 18
																				T = Fn2764(m, l1, bO)
																				a = m.M
																				bP = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < bP {
																				} else {
																					*(*int32)(unsafe.Add(a, uint32(x))) = bP + 1
																				}
																				Fn2763(m, l1, bO, x)
																				a = m.M
																				if T == 0 {
																				} else {
																					bQ = *(*int32)(unsafe.Add(a, uint32(T)))
																					if 1073741823 < bQ {
																					} else {
																						bR = bQ + -1
																						*(*int32)(unsafe.Add(a, uint32(T))) = bR
																						if bR != 0 {
																						} else {
																							Fn2323(m, T)
																							a = m.M
																						}
																					}
																				}
																				bS = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < bS {
																				} else {
																					bT = bS + -1
																					*(*int32)(unsafe.Add(a, uint32(x))) = bT
																					if bT != 0 {
																					} else {
																						Fn2323(m, x)
																						a = m.M
																					}
																				}
																				cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
																				y = Fn1784(m, cx)
																				a = m.M
																				if y == 0 {
																					b = c
																				} else {
																					bU = 19
																					U = Fn2764(m, l1, bU)
																					a = m.M
																					bV = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < bV {
																					} else {
																						*(*int32)(unsafe.Add(a, uint32(y))) = bV + 1
																					}
																					Fn2763(m, l1, bU, y)
																					a = m.M
																					if U == 0 {
																					} else {
																						bW = *(*int32)(unsafe.Add(a, uint32(U)))
																						if 1073741823 < bW {
																						} else {
																							bX = bW + -1
																							*(*int32)(unsafe.Add(a, uint32(U))) = bX
																							if bX != 0 {
																							} else {
																								Fn2323(m, U)
																								a = m.M
																							}
																						}
																					}
																					bY = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < bY {
																					} else {
																						bZ = bY + -1
																						*(*int32)(unsafe.Add(a, uint32(y))) = bZ
																						if bZ != 0 {
																						} else {
																							Fn2323(m, y)
																							a = m.M
																						}
																					}
																					cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
																					z = Fn1784(m, cy)
																					a = m.M
																					if z == 0 {
																						b = c
																					} else {
																						b0 = 20
																						V = Fn2764(m, l1, b0)
																						a = m.M
																						b1 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < b1 {
																						} else {
																							*(*int32)(unsafe.Add(a, uint32(z))) = b1 + 1
																						}
																						Fn2763(m, l1, b0, z)
																						a = m.M
																						if V == 0 {
																						} else {
																							b2 = *(*int32)(unsafe.Add(a, uint32(V)))
																							if 1073741823 < b2 {
																							} else {
																								b3 = b2 + -1
																								*(*int32)(unsafe.Add(a, uint32(V))) = b3
																								if b3 != 0 {
																								} else {
																									Fn2323(m, V)
																									a = m.M
																								}
																							}
																						}
																						b4 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < b4 {
																						} else {
																							b5 = b4 + -1
																							*(*int32)(unsafe.Add(a, uint32(z))) = b5
																							if b5 != 0 {
																							} else {
																								Fn2323(m, z)
																								a = m.M
																							}
																						}
																						cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
																						f = Fn1784(m, cz)
																						a = m.M
																						if f == 0 {
																						} else {
																							b6 = 21
																							W = Fn2764(m, l1, b6)
																							a = m.M
																							b7 = *(*int32)(unsafe.Add(a, uint32(f)))
																							if 1073741823 < b7 {
																							} else {
																								*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
																							}
																							Fn2763(m, l1, b6, f)
																							a = m.M
																							if W == 0 {
																							} else {
																								b8 = *(*int32)(unsafe.Add(a, uint32(W)))
																								if 1073741823 < b8 {
																								} else {
																									b9 = b8 + -1
																									*(*int32)(unsafe.Add(a, uint32(W))) = b9
																									if b9 != 0 {
																									} else {
																										Fn2323(m, W)
																										a = m.M
																									}
																								}
																							}
																							ca = *(*int32)(unsafe.Add(a, uint32(f)))
																							if 1073741823 < ca {
																							} else {
																								cb = ca + -1
																								*(*int32)(unsafe.Add(a, uint32(f))) = cb
																								if cb != 0 {
																								} else {
																									Fn2323(m, f)
																									a = m.M
																								}
																							}
																						}
																						if f != 0 {
																							cc = 0
																						} else {
																							cc = -1
																						}
																						b = cc
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5872(m *base.Module) int32 {
	a := m.M
	var ae, cZ, b, c, Q, c0, af, c1, o, c2, c3, c4, c5, y, c6, c7 int32
	var c8, c9, da, db, dc, aJ, aK, dd, de, aL, aM, f, z, aN, aO, ag int32
	var df, aP, ah, dg, dh, di, aQ, aR, dj, aS, aT, aU, aV, aW, d, ai int32
	var r, dk, dl, dm, dn, aX, do, dp, aY, dq, dr, ds, dt, du, aZ, dv int32
	var dw, aj, a0, dx, dy, dz, dA, dB, A, dC, dD, dE, a1, R, a2, dF int32
	var B, a3, a4, dG, dH, ak, dI, a5, C, dJ, a6, a7, D, a8, dK, a9 int32
	var S, ba, bb, bc, bd, E, dL, be, bf, F, bg, dM, bh, T, bi, bj int32
	var bk, bl, bm, bn, dN, dO, e, dP, dQ, j, dR, dS, bo, dT, al, dU int32
	var bp, am, dV, dW, dX, bq, dY, br, dZ, s, bs, d0, G, bt, bu, U int32
	var V, bv, H, W, bw, bx, by, bz, an, ao, bA, bB, d1, X, d2, bC int32
	var bD, Y, ap, d3, p, aq, d4, d5, d6, bE, bF, Z, t, d7, bG, bH int32
	var d8, bI, d9, bJ, bK, ea, bL, bM, bN, eb, ec, k, bO, ed, bP, ee int32
	var bQ, ef, eg, eh, ei, bR, ar, as, bS, bT, ej, ek, el, em, en, I int32
	var eo, ep, eq, bU, aa, bV, er, J, bW, bX, es, et, at, eu, bY, ev int32
	var ew, u, ex, ey, ez, eA, eB, bZ, b0, eC, b1, au, eD, eE, av, b2 int32
	var eF, aw, eG, eH, eI, eJ, ax, eK, eL, ay, v, eM, eN, eO, eP, b3 int32
	var eQ, eR, b4, eS, eT, eU, eV, eW, b5, eX, eY, az, b6, b7, g, eZ int32
	var b8, aA, e0, e1, b9, ca, e2, e3, K, cb, cc, cd, h, ce, cf, cg int32
	var ch, e4, e5, ci, e6, w, e7, ab, cj, e8, e9, fa, fb, fc, ck, L int32
	var cl, fd, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, fe, ff, cw, fg int32
	var cx, aB, fh, fi, fj, fk, cy, fl, fm, fn, fo, fp, i, aC, x, fq int32
	var fr, fs, ft, cz, fu, fv, cA, fw, fx, fy, fz, fA, cB, fB, fC, aD int32
	var cC, fD, fE, cD, aE, fF, aF, l, fG, cE, cF, fH, fI, cG, cH, fJ int32
	var fK, fL, N, fM, fN, fO, cI, ac, cJ, fP, O, cK, cL, fQ, fR, aG int32
	var fS, cM, fT, fU, fV, fW, cN, n, fX, cO, cP, fY, fZ, cQ, cR, f0 int32
	var f1, f2, f3, f4, f5, f6, aH, f7, ad, f8, f9, ga, cS, P, cT, cU int32
	var gb, gc, gd, q, ge, gf, gg, gh, gi, gj, gk, gl, gm, cV, aI, cW int32
	var gn, gp, cX, gq, gr, gs, gt, gu, cY int32
	var gv, gw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, c9, db, dd, de, dY, dZ, ea, eb, eB, eD, eG, fc, fI, fK, fZ
	_ = f1
	ae = 0
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[102])) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = c + 4136
	Fn5163(m, b+64, Q)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c0 == 0 {
		goto ad
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	af = b + 40
	c1 = m.G0
	o = c1 - 32
	m.G0 = o
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c2 == 1 {
		goto ae
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	c5 = Fn4454(m, c4, 16838194, c3)
	a = m.M
m:
	m.G0 = o + 32
	ad = ae
s:
	f8 = Fn5392(m, b+80)
	a = m.M
	if f8 == 0 {
		goto af
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cS = f9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	P = ad
ah:
	if P == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cU
	if cU != 0 {
		goto n
	}
	Fn2323(m, P)
	a = m.M
n:
	gb = Fn5233(m)
	a = m.M
	if -1 < gb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 120
ai:
	gc = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = 19851664
	gd = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn2553(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[105])) = gc
	q = 0
	ge = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn2553(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[106])) = q
	gf = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn2553(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[107])) = q
	gg = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn2553(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[108])) = q
	gh = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn2553(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[109])) = q
	gi = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn2553(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[110])) = q
	gj = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn2553(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[111])) = q
	gk = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn2553(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[112])) = q
	gl = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn2553(m, gl)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	gm = *(*int32)(unsafe.Add(a, _consts[114]))
	if gm < 1 {
		goto aj
	}
	cV = 0
	aI = cV
	cW = cV
ak:
	gn = *(*int32)(unsafe.Add(a, _consts[115]))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+aI)))
	Fn2553(m, gp)
	a = m.M
	cX = cW + 1
	gq = *(*int32)(unsafe.Add(a, _consts[114]))
	if cX < gq {
		aI = aI + 4
		cW = cX
		goto ak
	}
aj:
	gr = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn2553(m, gr)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn5270(m, 19665168)
	a = m.M
	gs = 0
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[102]))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.G0 = b + 96
	if gt != 0 {
		goto al
	}
	cY = gu
am:
	return cY
ad:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if aM == aL {
		d = aL
		goto c
	}
	f = Fn3305(m, aM, -1)
	a = m.M
	if f == 0 {
		goto t
	}
	z = Fn4794(m, f)
	a = m.M
	if z != 0 {
		goto an
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto t
	}
	Fn2323(m, f)
	a = m.M
t:
	ag = 0
	df = m.G0
	aP = 16
	ah = df - aP
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	dg = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5580(m, 19721924, dg, 17032565, ag)
	a = m.M
	m.G0 = ah + aP
	dh = Fn5392(m, b+80)
	a = m.M
	if dh != 0 {
		goto ao
	}
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, di, 1)
	a = m.M
	d = ag
c:
	ai = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = Fn5362(m)
	a = m.M
	if dk == ai {
		aj = ai
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r+8)))
	dm = Fn5336(m)
	a = m.M
	if dl != dm {
		aj = ai
		goto u
	}
	dn = Fn5362(m)
	a = m.M
	if dn == 0 {
		goto f
	}
	aX = r + 8
	do = *(*int32)(unsafe.Add(a, uint32(aX)))
	dp = Fn5336(m)
	a = m.M
	if do != dp {
		goto f
	}
	aY = r + 12
	dq = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = dq & -3
	dr = *(*int32)(unsafe.Add(a, uint32(aX)))
	ds = Fn5362(m)
	a = m.M
	if ds == 0 {
		goto f
	}
	dt = Fn5336(m)
	a = m.M
	if dr != dt {
		goto f
	}
	du = Fn7546(m, r)
	a = m.M
	if -1 < du {
		goto f
	}
	aZ = r + 12
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dv | 2
	a0 = -1
ap:
	if a0 < 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if dy != 0 {
		goto aq
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	if dB != 0 {
		goto a
	}
aq:
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if -1 < dC {
		goto ar
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)+56))
	R = dD
H:
	if -1 < R {
		a2 = R
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	a2 = -1
as:
	dF = m.G0
	B = dF - 32
	m.G0 = B
	a3 = Fn9199(m, a2, B+8)
	a = m.M
	if a3 != 0 {
		ak = a3
		goto v
	}
	a4 = 59
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if dG != 2 {
		ak = a4
		goto v
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if dH&36 != 0 {
		ak = a4
		goto v
	}
	a5 = 1
at:
	m.G0 = B + 32
	if a5 == 0 {
		goto a
	}
	C = Fn3310(m, 16896780)
	a = m.M
	if C != 0 {
		goto au
	}
	D = 0
av:
	if D != 0 {
		goto aw
	}
	a8 = 0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = dK + 88
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	if S == a8 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	Fn2323(m, S)
	a = m.M
e:
	E = Fn3310(m, 16842219)
	a = m.M
	if E != 0 {
		goto ax
	}
	F = 0
ay:
	if F != 0 {
		goto az
	}
	bg = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = dM + 88
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if T == bg {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto a
	}
	Fn2323(m, T)
	a = m.M
a:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if d == bm {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bz = d
aC:
	an = Fn3334(m, bz, 0)
	a = m.M
	if an != 0 {
		goto aD
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB
	if bB != 0 {
		goto d
	}
	Fn2323(m, ao)
	a = m.M
d:
	ad = d
	goto s
ae:
	y = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if y == 0 {
		goto aE
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if c6 != 0 {
		goto aF
	}
aE:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	c9 = Fn4454(m, c8, 16906996, c7)
	a = m.M
	goto m
aF:
	da = Fn9534(m, y, 16929571)
	a = m.M
	if da == 0 {
		db = Fn4493(m)
		a = m.M
		goto m
	}
	dc = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	aK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aK != dc {
		*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
		*(*int32)(unsafe.Add(a, uint32(o)+16)) = aK
		dd = Fn4454(m, aJ, 16834845, o+16)
		a = m.M
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	de = Fn4454(m, aJ, 16835002, o)
	a = m.M
	goto m
ao:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f7
	goto n
an:
	if z != 19619644 {
		goto aG
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto I
	}
	Fn2323(m, f)
	a = m.M
I:
	dj = 0
	aS = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < aS {
		d = dj
		goto c
	}
	aT = 0
	aU = aS + -1
	*(*int32)(unsafe.Add(a, _consts[50])) = aU
	if aU != 0 {
		d = aT
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	d = aT
	goto c
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		d = f
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		d = f
		goto c
	}
	Fn2323(m, z)
	a = m.M
	d = f
	goto c
u:
	a0 = aj
	goto ap
f:
	dw = Fn4663(m, r)
	a = m.M
	aj = dw
	goto u
ar:
	dE = Fn9469(m, A)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if dE == 0 {
		R = a1
		goto H
	}
	Fn9470(m, A)
	a = m.M
	R = a1
	goto H
v:
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ak
	a5 = dI
	goto at
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto e
	}
	Fn2323(m, D)
	a = m.M
	goto e
au:
	dJ = Fn4799(m, C)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto J
	}
	Fn2323(m, C)
	a = m.M
J:
	D = dJ
	goto av
az:
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto a
	}
	Fn2323(m, F)
	a = m.M
	goto a
ax:
	dL = Fn4799(m, E)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto K
	}
	Fn2323(m, E)
	a = m.M
K:
	F = dL
	goto ay
o:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	if ej != 0 {
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if ek != 0 {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if el != 0 {
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if em != 0 {
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	if en != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	eo = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if -1 < eo {
		goto aH
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)+56))
	aa = ep
M:
	if -1 < aa {
		bV = aa
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	bV = -1
aI:
	er = m.G0
	J = er - 32
	m.G0 = J
	bW = Fn9199(m, bV, J+8)
	a = m.M
	if bW != 0 {
		at = bW
		goto w
	}
	bX = 59
	es = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if es != 2 {
		at = bX
		goto w
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if et&36 != 0 {
		at = bX
		goto w
	}
	bY = 1
aJ:
	m.G0 = J + 32
	if bY != 0 {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	if ev == 0 {
		goto g
	}
L:
	ew = m.G0
	u = ew - 16
	m.G0 = u
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ex != 0 {
		goto aK
	}
	ey = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(ey)
	ez = Fn51(m)
	a = m.M
	eA = Fn4637(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(u))) = 16982795
	eB = Fn5146(m, 19947808, 300, 16823383, u)
	a = m.M
aK:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16873405
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19947808
	bZ = *(*int32)(unsafe.Add(a, _consts[117]))
	b0 = b + 32
	eC = m.G0
	b1 = 16
	au = eC - b1
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b0
	eD = Fn9572(m, bZ, 17033581, b0)
	a = m.M
	m.G0 = au + b1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if eE != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16990962
		av = 16
		b2 = b + av
		eF = m.G0
		aw = eF - av
		m.G0 = aw
		*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b2
		eG = Fn9572(m, bZ, 17033899, b2)
		a = m.M
		m.G0 = aw + av
	}
g:
	eH = *(*int32)(unsafe.Add(a, uint32(c+3704)))
	if eH == 0 {
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4467(m, eI, 16879812)
	a = m.M
N:
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = Fn5362(m)
	a = m.M
	if eM == ay {
		az = ay
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eO = Fn5336(m)
	a = m.M
	if eN != eO {
		az = ay
		goto x
	}
	eP = Fn5362(m)
	a = m.M
	if eP == 0 {
		goto h
	}
	b3 = v + 8
	eQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	eR = Fn5336(m)
	a = m.M
	if eQ != eR {
		goto h
	}
	b4 = v + 12
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = eS & -3
	eT = *(*int32)(unsafe.Add(a, uint32(b3)))
	eU = Fn5362(m)
	a = m.M
	if eU == 0 {
		goto h
	}
	eV = Fn5336(m)
	a = m.M
	if eT != eV {
		goto h
	}
	eW = Fn7546(m, v)
	a = m.M
	if -1 < eW {
		goto h
	}
	b5 = v + 12
	eX = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eX | 2
	b6 = -1
aM:
	if b6 < 0 {
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if b7 == 0 {
		goto aN
	}
	g = Fn3305(m, b7, -1)
	a = m.M
	if g == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	eZ = m.G0
	b8 = 16
	aA = eZ - b8
	m.G0 = aA
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b
	e1 = Fn5582(m, e0, 16921713, 16963679, b)
	a = m.M
	m.G0 = aA + b8
	if -1 < e1 {
		goto aO
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto P
	}
	Fn2323(m, g)
	a = m.M
P:
	e2 = Fn5392(m, b+80)
	a = m.M
	if e2 == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = e3
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aC = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	fq = Fn5362(m)
	a = m.M
	if fq == aC {
		aD = aC
		goto A
	}
	fr = *(*int32)(unsafe.Add(a, uint32(x+8)))
	fs = Fn5336(m)
	a = m.M
	if fr != fs {
		aD = aC
		goto A
	}
	ft = Fn5362(m)
	a = m.M
	if ft == 0 {
		goto i
	}
	cz = x + 8
	fu = *(*int32)(unsafe.Add(a, uint32(cz)))
	fv = Fn5336(m)
	a = m.M
	if fu != fv {
		goto i
	}
	cA = x + 12
	fw = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fw & -3
	fx = *(*int32)(unsafe.Add(a, uint32(cz)))
	fy = Fn5362(m)
	a = m.M
	if fy == 0 {
		goto i
	}
	fz = Fn5336(m)
	a = m.M
	if fx != fz {
		goto i
	}
	fA = Fn7546(m, x)
	a = m.M
	if -1 < fA {
		goto i
	}
	cB = x + 12
	fB = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = fB | 2
	cC = -1
aP:
	if cC < 0 {
		goto O
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if fD != 0 {
		goto aQ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	cD = 0
	if fE == cD {
		aF = cD
		goto Q
	}
	aE = Fn9306(m, 16949708)
	a = m.M
	if aE == 0 {
		goto aR
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if fF != 0 {
		aF = aE
		goto Q
	}
aR:
	aF = 0
Q:
	if aF == 0 {
		goto B
	}
	l = Fn1784(m, 1)
	a = m.M
	if l == 0 {
		goto aS
	}
	fG = Fn4925(m, 16795742, l)
	a = m.M
	if fG < 0 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
B:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if fL == 0 {
		goto p
	}
aQ:
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	fM = *(*int32)(unsafe.Add(a, uint32(N)+68))
	if -1 < fM {
		goto aU
	}
	fN = *(*int32)(unsafe.Add(a, uint32(N)+56))
	ac = fN
R:
	if -1 < ac {
		cJ = ac
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	cJ = -1
aV:
	fP = m.G0
	O = fP - 32
	m.G0 = O
	cK = Fn9199(m, cJ, O+8)
	a = m.M
	if cK != 0 {
		aG = cK
		goto C
	}
	cL = 59
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if fQ != 2 {
		aG = cL
		goto C
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if fR&36 != 0 {
		aG = cL
		goto C
	}
	cM = 1
aW:
	m.G0 = O + 32
	if cM != 0 {
		goto aX
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	if fT == 0 {
		goto p
	}
aX:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if fU != 0 {
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if fV != 0 {
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	if fW == 0 {
		goto p
	}
S:
	cN = 0
	n = Fn1784(m, cN)
	a = m.M
	if n == cN {
		goto aY
	}
	fX = Fn4925(m, 16795742, n)
	a = m.M
	if fX < 0 {
		goto aZ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
T:
	f2 = Fn5877(m, b+56)
	a = m.M
	if f2 != 0 {
		goto p
	}
	f3 = Fn5878(m, Q, 1)
	a = m.M
	aH = f3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
p:
	*(*int32)(unsafe.Add(a, uint32(c+3704))) = 0
	P = d
	goto ah
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if dN != 0 {
		goto D
	}
	dO = m.G0
	e = dO - 65568
	m.G0 = e
	dP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	if dP != 0 {
		goto a0
	}
	H = 0
E:
	m.G0 = e + 65568
	if H < 0 {
		ad = 0
		goto s
	}
	if H != 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto D
	}
	Fn2323(m, W)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by == 0 {
		goto o
	}
	bz = by
	goto aC
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	j = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = Fn9553(m, j, 17276504)
	a = m.M
	if dR != 0 {
		goto a1
	}
	dS = Fn5849(m, e+49184, 4096)
	a = m.M
	if dS != 0 {
		goto a2
	}
	H = 0
	goto E
q:
	bv = Fn3305(m, U, V)
	a = m.M
	if bv != 0 {
		goto a3
	}
	H = -1
	goto E
a1:
	al = 0
	dU = Fn9553(m, j, 17276516)
	a = m.M
	if dU == al {
		U = j
		V = al
		goto q
	}
	bp = Fn5845(m, j, e+32784, 4097)
	a = m.M
	if 1 <= bp {
		goto a4
	}
	s = j
r:
	bs = e + 49184
	d0 = Fn5846(m, s, bs, 4096)
	a = m.M
	if d0 != 0 {
		goto a5
	}
	G = s
a6:
	bt = Fn9558(m, G, 47)
	a = m.M
	if bt == 0 {
		U = G
		V = al
		goto q
	}
	bu = (bt - G + 4) >> 2
	U = G
	V = bu - base.B2i32(1 < bu)
	goto q
a2:
	bo = e + 49184
	dT = Fn9555(m, bo)
	a = m.M
	U = bo
	V = dT
	goto q
a4:
	am = e + 32784
	*(*int32)(unsafe.Add(a, uint32(am+bp<<2))) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	if dV == 47 {
		s = am
		goto r
	}
	dW = Fn9552(m, e+32784, 47)
	a = m.M
	if dW == 0 {
		s = j
		goto r
	}
	dX = Fn9558(m, j, 47)
	a = m.M
	if dX == 0 {
		s = am
		goto r
	}
	bq = 4096
	dY = Fn9557(m, e, j, bq)
	a = m.M
	br = Fn9558(m, e, 47)
	a = m.M
	dZ = Fn9557(m, br+4, e+32784, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[126]))) = 0
	s = e
	goto r
a5:
	G = bs
	goto a6
a3:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bv
	H = 1
	goto E
aD:
	d1 = Fn2583(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d1
	Fn2582(m, an)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if d2 != 0 {
		goto a7
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto d
	}
	Fn2323(m, X)
	a = m.M
	ad = d
	goto s
a7:
	Y = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	if Y == 0 {
		goto a8
	}
	ap = 19718580
	d3 = m.G0
	p = d3 - 16
	m.G0 = p
	aq = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if aq == 19614240 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	if d4&536870912 != 0 {
		goto F
	}
	d5 = Fn2866(m, aq, 19614240)
	a = m.M
	if d5 != 0 {
		goto F
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	k = 0
l:
	m.G0 = p + 16
	if k != 0 {
		goto a9
	}
	bO = 0
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	if bP == bO {
		bQ = bO
		goto ba
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = ee
ba:
	if bQ != 0 {
		ar = 1
		goto V
	}
a8:
	ef = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, ef, 16875023)
	a = m.M
	ar = 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bT
	if bT != 0 {
		goto W
	}
	Fn2323(m, as)
	a = m.M
W:
	if ar != 0 {
		goto d
	}
	goto o
a9:
	eg = *(*int32)(unsafe.Add(a, uint32(k+4)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+87))))
	if eh&2 != 0 {
		goto bb
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	bR = -1
bc:
	ar = base.B2i32(bR != 0)
	goto V
F:
	d6 = *(*int32)(unsafe.Add(a, _consts[128]))
	if d6 != 19646544 {
		goto bd
	}
	bE = *(*int32)(unsafe.Add(a, _consts[129]))
	if bE != -1 {
		bN = bE
		goto X
	}
bd:
	bF = Fn2347(m, ap)
	a = m.M
	if bF != -1 {
		bN = bF
		goto X
	}
	Z = 0
	t = Fn4477(m)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	if d7 == bG {
		goto be
	}
	Fn4456(m, t)
	a = m.M
	k = Z
	goto l
X:
	eb = Fn1934(m, Y, ap, bN, p+12)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = ec
	goto l
be:
	bH = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if bH != 19614240 {
		goto bf
	}
	bJ = 17017318
	bK = bG
bg:
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	ea = Fn4454(m, bK, bJ, p)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		k = Z
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		k = Z
		goto l
	}
	Fn2323(m, t)
	a = m.M
	k = Z
	goto l
bf:
	d8 = Fn2866(m, bH, 19614240)
	a = m.M
	if d8 != 0 {
		goto bh
	}
	bI = 17017359
bi:
	d9 = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = bI
	bK = d9
	goto bg
bh:
	bI = 17017318
	goto bi
bb:
	ei = Fn1699(m, k, 0, X)
	a = m.M
	bR = ei
	goto bc
aH:
	eq = Fn9469(m, I)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if eq == 0 {
		aa = bU
		goto M
	}
	Fn9470(m, I)
	a = m.M
	aa = bU
	goto M
w:
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = at
	bY = eu
	goto aJ
aL:
	eJ = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if ax == eJ {
		goto bj
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if eK == c {
		goto bk
	}
	eL = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, eL, 16841921)
	a = m.M
	goto N
bj:
	Fn5245(m, 16864217, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c+3704))) = ax
	goto N
O:
	f4 = Fn5392(m, b+80)
	a = m.M
	if f4 == 0 {
		goto bl
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = f5
	goto U
x:
	b6 = az
	goto aM
h:
	eY = Fn4663(m, v)
	a = m.M
	az = eY
	goto x
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	if cy == 0 {
		goto bm
	}
	fl = Fn5873(m, cy, 1)
	a = m.M
	i = fl
	goto b
z:
	fk = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, fk, 1)
	a = m.M
	i = 1
	goto b
y:
	cw = 0
	fg = m.G0
	cx = 16
	aB = fg - cx
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cw
	fh = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5580(m, 19721924, fh, 17036083, cw)
	a = m.M
	m.G0 = aB + cx
	fi = Fn5392(m, b+80)
	a = m.M
	if fi == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = fj
	goto b
aO:
	K = Fn3470(m, g)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto Y
	}
	Fn2323(m, g)
	a = m.M
Y:
	if K == 0 {
		goto y
	}
	cd = 0
	h = Fn3356(m, K, cd, cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto Z
	}
	Fn2323(m, K)
	a = m.M
Z:
	if h == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 64424511488
	cg = 16979106
	ch = Fn9540(m, cg)
	a = m.M
	if -1 < ch {
		goto bn
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, e5, 16876201)
	a = m.M
	w = e4
bo:
	if w == 0 {
		goto bp
	}
	e7 = m.G0
	ab = e7 - 16
	m.G0 = ab
	cj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if e8&8 != 0 {
		goto bq
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[3]))
	fc = Fn4454(m, fb, 16920993, ab)
	a = m.M
	ck = fa
br:
	m.G0 = ab + 16
	L = Fn4746(m, 16942191)
	a = m.M
	if L != 0 {
		goto bs
	}
	co = 0
bt:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto aa
	}
	Fn2323(m, w)
	a = m.M
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ab
	}
	Fn2323(m, h)
	a = m.M
ab:
	ct = 0
	if co != ct {
		i = ct
		goto b
	}
G:
	fe = Fn5392(m, b+92)
	a = m.M
	if fe == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = ff
	goto b
bp:
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto G
	}
	Fn2323(m, h)
	a = m.M
	goto G
bn:
	ci = 0
	e6 = Fn3308(m, cg, ch, 1, ci, ci)
	a = m.M
	w = e6
	goto bo
bq:
	ck = h + 16
	goto br
bs:
	cl = Fn2277(m, L)
	a = m.M
	fd = Fn5390(m, ck, w, 257, cl, cl, b+80)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto ac
	}
	Fn2323(m, L)
	a = m.M
ac:
	co = fd
	goto bt
bm:
	if d != 0 {
		fm = Fn5873(m, 17480148, 0)
		a = m.M
		i = fm
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if fn != 0 {
		fo = Fn5874(m, Q)
		a = m.M
		i = fo
		goto b
	}
	fp = Fn5875(m, Q)
	a = m.M
	i = fp
	goto b
A:
	cC = aD
	goto aP
i:
	fC = Fn4663(m, x)
	a = m.M
	aD = fC
	goto A
j:
	goto B
aS:
	fJ = *(*int32)(unsafe.Add(a, _consts[117]))
	fK = Fn9501(m, 17034648, 31, 1, fJ)
	a = m.M
	Fn5384(m)
	a = m.M
	goto j
aT:
	fH = *(*int32)(unsafe.Add(a, _consts[117]))
	fI = Fn9501(m, 17034648, 31, 1, fH)
	a = m.M
	Fn5384(m)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto j
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
	goto B
aU:
	fO = Fn9469(m, N)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if fO == 0 {
		ac = cI
		goto R
	}
	Fn9470(m, N)
	a = m.M
	ac = cI
	goto R
C:
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aG
	cM = fS
	goto aW
k:
	goto T
aY:
	f0 = *(*int32)(unsafe.Add(a, _consts[117]))
	f1 = Fn9501(m, 17034648, 31, 1, f0)
	a = m.M
	Fn5384(m)
	a = m.M
	goto k
aZ:
	fY = *(*int32)(unsafe.Add(a, _consts[117]))
	fZ = Fn9501(m, 17034648, 31, 1, fY)
	a = m.M
	Fn5384(m)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto k
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
	goto T
bl:
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, f6, 1)
	a = m.M
	aH = 1
	goto U
af:
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, ga, 1)
	a = m.M
	cS = 1
	goto ag
al:
	cY = 130
	goto am
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, dE, p, Y, ba, bb, bc, Z, bd, dF, P, aa, be, dG, dH, dI int32
	var w, dJ, dK, dL, dM, dN, dO, dP, ab, bf, bg, b, dQ, dR, dS, dT int32
	var bh, bi, dU, dV, dW, dX, dY, dZ, C, bj, d0, d1, d2, d3, d4, d5 int32
	var q, bk, d6, d7, d8, d9, ea, eb, r, bl, ec, ed, ee, ef, eg, eh int32
	var D, aB, ei, ej, ek, el, em, en, E, bm, eo, ep, eq, er, es, et int32
	var Q, bn, eu, ev, ew, ac, bo, ex, ey, ez, aC, bp, bq, eA, eB, eC int32
	var d, br, eD, aD, eE, eF, s, aE, aF, bs, eG, eH, eI, eJ, eK, eL int32
	var x, eM, R, eN, eO, bt, bu, y, bv, eP, bw, aG, eQ, bx, by, bz int32
	var eR, bA, eS, bB, eT, bC, bD, eU, eV, eW, eX, eY, eZ, t, e0, e1 int32
	var e2, ad, e3, bE, bF, bG, bH, e4, aH, aI, bI, e5, ae, bJ, bK, e6 int32
	var bL, F, bM, e7, bN, e8, bO, bP, bQ, e9, fa, fb, fc, fd, bR, c int32
	var fe, e, bS, ff, fg, fh, bT, n, aJ, bU, fi, fj, fk, fl, fm, fn int32
	var af, fo, ag, bV, fp, fq, bW, fr, bX, fs, bY, bZ, ft, fu, fv, fw int32
	var fx, fy, ah, b0, b1, b2, b3, f, fz, fA, b4, aK, aL, z, ai, u int32
	var aj, b5, aM, fB, b6, b7, fC, b8, b9, fD, fE, ca, cb, fF, fG, cc int32
	var cd, o, aN, S, ce, fH, fI, fJ, cf, fK, aO, aP, fL, cg, fM, aQ int32
	var ch, fN, ak, A, aR, fO, aS, T, fP, al, ci, cj, aT, aU, ck, aV int32
	var cl, am, an, fQ, cm, fR, cn, ao, ap, co, cp, cq, cr, fS, cs, fT int32
	var ct, cu, fU, aW, fV, fW, B, aq, aX, cv, fX, fY, fZ, f0, f1, f2 int32
	var G, cw, f3, f4, H, cx, cy, cz, cA, cB, aY, aZ, f5, I, cC, f6 int32
	var cD, ar, cE, cF, cG, U, cH, f7, f8, cI, f9, as, ga, gb, gc, a0 int32
	var cJ, gd, cK, ge, gf, cL, a1, cM, a2, gg, gh, cN, cO, gi, gj, cP int32
	var gk, cQ, gl, gm, gn, cR, gp, cS, gq, a3, a4, at, cT, g, V, cU int32
	var J, cV, gr, au, cW, cX, cY, cZ, c0, c1, gs, gt, c2, a5, a6, c3 int32
	var c4, c5, c6, gu, c7, gv, a7, gw, gx, c8, gy, gz, c9, gA, gB, gC int32
	var av, gD, gE, da, a8, v, db, dc, dd, de, df, h, i, j, k, l int32
	var dg, dh, di, dj, dk, a9, dl, gF, aw, ax, dm, dn, ay, do, dp, az int32
	var dq, dr, ds, gG, dt, du, dv, dw, W, K, L, N, O, dx, dy int32
	var dz, gH, dA, aA, dB, dC, dD, gI, gJ, gK, gL int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dO, dT, eB, eF, fc, fh, fA, fO, fS, fW, gn, gE
	X = 0
	dz = 0
	dE = m.G0
	p = dE - 48
	m.G0 = p
	Y = l1 + 28
	*(*int64)(unsafe.Add(a, uint32(Y))) = dz
	*(*int64)(unsafe.Add(a, uint32(l1+36))) = dz
	ba = 12
	*(*int32)(unsafe.Add(a, uint32(l1+ba))) = X
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = X
	bb = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l2
	bc = 32
	Z = l1 + bc
	bd = p + bc
	dF = m.G0
	P = dF - 16
	m.G0 = P
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if bb == X {
		goto T
	}
	w = Fn2348(m, bb, 16939023)
	a = m.M
	if w != 0 {
		goto U
	}
	b = 0
d:
	m.G0 = P + 16
	if b == 0 {
		v = X
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dQ == 19637168 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	dT = Fn4454(m, dS, 16962152, p+16)
	a = m.M
	v = dR
b:
	db = 0
	dc = v
	dd = db
	de = db
W:
	df = 0
	h = dc
	i = df
	j = dd
	k = de
	l = df
a:
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dg == 0 {
		goto X
	}
	Fn2582(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
X:
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dh == 0 {
		goto Y
	}
	Fn2582(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
Y:
	di = l1 + 36
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto Z
	}
	Fn2582(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
Z:
	dk = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	if dk == 0 {
		goto aa
	}
	if h == 0 {
		dt = dk
		goto ab
	}
	a9 = 0
	dl = h
ac:
	gF = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	aw = gF + a9
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dn
	if dn != 0 {
		goto k
	}
	Fn2323(m, ax)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if ay == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto l
	}
	Fn2323(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if az == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto g
	}
	Fn2323(m, az)
	a = m.M
g:
	ds = dl + -1
	if ds != 0 {
		a9 = a9 + 16
		dl = ds
		goto ac
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	dt = gG
ab:
	Fn2582(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = 0
aa:
	du = -1
	dv = l1 + 40
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw == 0 {
		W = du
		K = i
		L = j
		N = k
		O = l
		goto h
	}
	Fn2582(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	W = du
	K = i
	L = j
	N = k
	O = l
h:
	if b == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	if O == 0 {
		goto ad
	}
	Fn2582(m, O)
	a = m.M
ad:
	if K == 0 {
		goto ae
	}
	Fn2582(m, K)
	a = m.M
ae:
	if L == 0 {
		goto af
	}
	Fn2582(m, L)
	a = m.M
af:
	if N == 0 {
		goto ag
	}
	Fn2582(m, N)
	a = m.M
ag:
	m.G0 = p + 48
	return W
T:
	be = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if be == 0 {
		goto ah
	}
	dG = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if dG != 0 {
		b = 0
		goto d
	}
ah:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, aa, dI, 16896653)
	a = m.M
	b = dH
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	dJ = Fn2373(m, w)
	a = m.M
	if dJ != 0 {
		goto ai
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[3]))
	dO = Fn4459(m, aa, dN, 16904163, P)
	a = m.M
	ab = dM
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		b = ab
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		b = ab
		goto d
	}
	Fn2323(m, w)
	a = m.M
	b = ab
	goto d
ai:
	dP = Fn910(m, aa, w, 16963679, bd)
	a = m.M
	ab = dP
	goto aj
V:
	bh = 0
	bi = 4
	dU = *(*int32)(unsafe.Add(a, uint32(b+bi)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+87))))
	if dV&bi != 0 {
		goto ak
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	C = 0
s:
	if C == 0 {
		v = bh
		goto b
	}
	bj = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+87))))
	if d1&bj != 0 {
		goto al
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	q = 0
t:
	if q == 0 {
		goto e
	}
	bk = 4
	d6 = *(*int32)(unsafe.Add(a, uint32(b+bk)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+87))))
	if d7&bk != 0 {
		goto am
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	r = 0
u:
	if r == 0 {
		goto e
	}
	bl = 4
	ec = *(*int32)(unsafe.Add(a, uint32(b+bl)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+87))))
	if ed&bl != 0 {
		goto an
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	D = 0
v:
	if D == 0 {
		goto e
	}
	aB = 4
	ei = *(*int32)(unsafe.Add(a, uint32(b+aB)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+87))))
	if ej&aB != 0 {
		goto ao
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	E = 0
w:
	if E == 0 {
		goto e
	}
	bm = 4
	eo = *(*int32)(unsafe.Add(a, uint32(b+bm)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+87))))
	if ep&bm != 0 {
		goto ap
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	Q = 0
x:
	if Q == 0 {
		goto e
	}
	bn = 4
	eu = *(*int32)(unsafe.Add(a, uint32(q+bn)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+87))))
	if ev&bn != 0 {
		goto aq
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	ac = -1
ar:
	if ac < 0 {
		v = 0
		goto b
	}
	bo = 4
	ex = *(*int32)(unsafe.Add(a, uint32(r+bo)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+87))))
	if ey&bo != 0 {
		goto as
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	aC = -1
at:
	if aC < 0 {
		v = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aC
	bp = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	bq = Fn2579(m, ac<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = bq
	if bq != 0 {
		goto au
	}
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = Fn1228(m, eA)
	a = m.M
	v = 0
	goto b
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(bh < dW) {
		dX = 0
		dY = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, dY, 16906327)
		a = m.M
		C = dX
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	C = dZ
	goto s
e:
	v = 0
	goto b
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(1 < d2) {
		d3 = 0
		d4 = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, d4, 16906327)
		a = m.M
		q = d3
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = d5
	goto t
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(2 < d8) {
		d9 = 0
		ea = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, ea, 16906327)
		a = m.M
		r = d9
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	r = eb
	goto u
an:
	ee = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(3 < ee) {
		ef = 0
		eg = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, eg, 16906327)
		a = m.M
		D = ef
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	D = eh
	goto v
ao:
	ek = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(aB < ek) {
		el = 0
		em = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, em, 16906327)
		a = m.M
		E = el
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+32)))
	E = en
	goto w
ap:
	eq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(5 < eq) {
		er = 0
		es = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4467(m, es, 16906327)
		a = m.M
		Q = er
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Q = et
	goto x
aq:
	ew = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ac = ew
	goto ar
as:
	ez = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aC = ez
	goto at
au:
	eC = *(*int32)(unsafe.Add(a, uint32(bp)))
	d = Fn2579(m, eC<<2)
	a = m.M
	if d == 0 {
		goto av
	}
	br = l1 + 20
	eD = *(*int32)(unsafe.Add(a, uint32(br)))
	if eD == 0 {
		goto aw
	}
	aD = 0
	s = aD
	aE = aD
	aF = d
ax:
	bs = 4
	eG = *(*int32)(unsafe.Add(a, uint32(q+bs)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+87))))
	if eH&bs != 0 {
		goto ay
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	x = 0
y:
	if x == 0 {
		a8 = aD
		goto n
	}
	eM = m.G0
	R = eM - 16
	m.G0 = R
	if x != 0 {
		goto az
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	aA = -1
z:
	m.G0 = R + 16
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(eR+aE))) = aA
	if aA != -1 {
		goto aA
	}
	bA = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(eS+88)))
	if bB == bA {
		bC = bA
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = eT
aB:
	if bC != 0 {
		goto o
	}
aA:
	bD = 4
	eU = *(*int32)(unsafe.Add(a, uint32(C+bD)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+87))))
	if eV&bD != 0 {
		goto aC
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	t = 0
A:
	if t == 0 {
		goto o
	}
	if t != 0 {
		goto aD
	}
	Fn4503(m, 16937622, 714)
	a = m.M
B:
	bL = -1
aE:
	F = bL
C:
	if F != -1 {
		goto aF
	}
	bM = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, uint32(e7+88)))
	if bN == bM {
		bO = bM
		goto aG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = e8
aG:
	if bO != 0 {
		goto o
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(aF))) = F
	bP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if uint32(bP) <= uint32(F) {
		goto aH
	}
	bQ = s + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(e9) <= uint32(bQ) {
		bR = bP
		goto D
	}
	s = bQ
	aE = aE + 8
	aF = aF + 4
	goto ax
n:
	dc = a8
	dd = 0
	de = d
	goto W
o:
	a8 = 0
	goto n
D:
	c = Fn2579(m, bR<<2)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e = Fn2579(m, fe)
	a = m.M
	if c == 0 {
		goto E
	}
	if e == 0 {
		goto E
	}
	bS = l1 + 24
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ff != 0 {
		goto aI
	}
	b3 = 0
aJ:
	f = Fn2580(m, b3, 4)
	a = m.M
	if f != 0 {
		goto aK
	}
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = Fn1228(m, fz)
	a = m.M
i:
	da = 0
	h = da
	i = da
	j = e
	k = d
	l = c
	goto a
aw:
	fd = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bR = fd
	goto D
av:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = Fn1228(m, eE)
	a = m.M
	v = 0
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[7]))
	fc = Fn4454(m, fb, 16919522, p)
	a = m.M
	a8 = fa
	goto n
ay:
	if s < 0 {
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if s < eI {
		goto aM
	}
aL:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, eK, 16906327)
	a = m.M
	x = eJ
	goto y
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(q+s<<2+16)))
	x = eL
	goto y
az:
	eN = *(*int32)(unsafe.Add(a, uint32(x+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+84)))
	bt = eO & 16777216
	if bt != 0 {
		y = x
		goto F
	}
	bu = Fn509(m, x)
	a = m.M
	if bu != 0 {
		y = bu
		goto F
	}
	aA = -1
	goto z
F:
	bv = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 15 < uint32(bv) {
		goto aN
	}
	eP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(eP * (1 - bv&3))
	bx = 0
aO:
	if bt != 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto p
	}
	Fn2323(m, y)
	a = m.M
p:
	gH = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bx != 0 {
		goto aP
	}
	dA = gH
aQ:
	aA = dA
	goto z
aN:
	bw = 8
	aG = 1
	eQ = Fn1805(m, y, R+bw, bw, aG, aG, aG)
	a = m.M
	bx = int32(uint32(eQ) >> 31)
	goto aO
aP:
	dA = -1
	goto aQ
aC:
	if s < 0 {
		goto aR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if s < eW {
		goto aS
	}
aR:
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, eY, 16906327)
	a = m.M
	t = eX
	goto A
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(C+s<<2+16)))
	t = eZ
	goto A
aD:
	e0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&1 == 0 {
		e2 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, e2, 16928100)
		a = m.M
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(ad)) {
		e3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
		F = e3 * (1 - ad&3)
		goto C
	}
	bE = 3
	bF = int32(uint32(ad) >> (uint(bE) % 32))
	bG = ad & bE
	bH = bF<<2 + t
	e4 = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	aH = e4
	aI = bH + 4
	bI = bF + -1
aT:
	if 3 < uint32(aH) {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	ae = e5 | aH<<30
	bJ = bI + -1
	if 0 < bJ {
		aH = ae
		aI = aI + -4
		bI = bJ
		goto aT
	}
	if ae < 0 {
		goto aU
	}
	F = ae * (1 - bG)
	goto C
q:
	e6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, e6, 16800745)
	a = m.M
	goto B
aU:
	if uint32(bG) < 2 {
		goto q
	}
	bK = -2147483648
	if ae == bK {
		bL = bK
		goto aE
	}
	goto q
aI:
	bT = 0
	n = bT
	aJ = c
aV:
	bU = 4
	fi = *(*int32)(unsafe.Add(a, uint32(r+bU)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+87))))
	if fj&bU != 0 {
		goto aW
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	af = 0
G:
	if af != 0 {
		goto aX
	}
	h = bT
	i = 0
	j = e
	k = d
	l = c
	goto a
E:
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = Fn1228(m, fg)
	a = m.M
	goto i
aY:
	b3 = b2
	goto aJ
aX:
	fo = m.G0
	ag = fo - 16
	m.G0 = ag
	bV = Fn1789(m, af, ag+12)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if fp == 0 {
		goto aZ
	}
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fq, 16876685)
	a = m.M
aZ:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV
	if bV != -1 {
		goto a0
	}
	bW = 0
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(fr+88)))
	if bX == bW {
		bY = bW
		goto a1
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	bY = fs
a1:
	if bY != 0 {
		goto i
	}
a0:
	bZ = 4
	ft = *(*int32)(unsafe.Add(a, uint32(D+bZ)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+87))))
	if fu&bZ != 0 {
		goto a2
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	ah = 0
H:
	if ah == 0 {
		goto i
	}
	b0 = Fn2345(m, ah)
	a = m.M
	if b0 == -1 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(b0)
	b1 = n + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(b1) < uint32(b2) {
		n = b1
		aJ = aJ + 4
		goto aV
	}
	goto aY
aW:
	if n < 0 {
		goto a3
	}
	fk = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if n < fk {
		goto a4
	}
a3:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, fm, 16906327)
	a = m.M
	af = fl
	goto G
a4:
	fn = *(*int32)(unsafe.Add(a, uint32(r+n<<2+16)))
	af = fn
	goto G
a2:
	if n < 0 {
		goto a5
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if n < fv {
		goto a6
	}
a5:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, fx, 16906327)
	a = m.M
	ah = fw
	goto H
a6:
	fy = *(*int32)(unsafe.Add(a, uint32(D+n<<2+16)))
	ah = fy
	goto H
aK:
	b4 = l1 + 20
	aK = *(*int32)(unsafe.Add(a, uint32(b4)))
	aL = l1 + 24
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	if z == 0 {
		goto f
	}
	if uint32(aK) < 2 {
		goto a7
	}
	ai = d
	u = 0
	aj = 2
a8:
	b5 = ai + 4
	aM = *(*int32)(unsafe.Add(a, uint32(b5)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e+aM))))
	if fB == 0 {
		o = u
		goto c
	}
	b6 = aM << 2
	b7 = f + b6
	fC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fC != 0 {
		o = u
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+b6)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e+b9))))
	if fD != 0 {
		goto a9
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+b9<<2)))
	ca = b8 - fE
	if ca != 0 {
		cd = ca
		goto ba
	}
a9:
	if uint32(z+-1) <= uint32(aM) {
		o = u
		goto c
	}
	if uint32(aK) <= uint32(aj) {
		o = u
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e+cb))))
	if fF != 0 {
		o = u
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+cb<<2)))
	cc = b8 - fG
	if cc == 0 {
		o = u
		goto c
	}
	cd = cc
ba:
	*(*int32)(unsafe.Add(a, uint32(b7))) = cd
	o = u + 1
c:
	if uint32(aK) <= uint32(aj) {
		goto bb
	}
	if z != o {
		ai = b5
		u = o
		aj = aj + 1
		goto a8
	}
bb:
	if uint32(z) <= uint32(o) {
		goto f
	}
a7:
	if z == 1 {
		aP = 0
		goto bc
	}
	aN = 0
	S = f
bd:
	ce = e + aN
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fH == 0 {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(S)))
	if fI != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 3600
I:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ce+1))))
	if fJ == 0 {
		goto J
	}
	cf = S + 4
	fK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fK != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 3600
J:
	aO = aN + 2
	if z&-2 != aO {
		aN = aO
		S = S + 8
		goto bd
	}
	if z&1 == 0 {
		goto f
	}
	aP = aO
bc:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(e+aP))))
	if fL == 0 {
		goto f
	}
	cg = f + aP<<2
	fM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fM != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = 3600
f:
	aQ = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ak == aQ {
		goto K
	}
	A = ak << 3
	aR = Fn2579(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR
	if aR == 0 {
		goto L
	}
	fO = base.B2i32(A == 0)
	if A == 0 {
		goto be
	}
	base.MemoryCopy(m, aR, ch, A)
be:
	aS = Fn2579(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = aS
	if aS == 0 {
		goto L
	}
	if A == 0 {
		goto bf
	}
	base.MemoryCopy(m, aS, ch, A)
bf:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(fN) <= 1 {
		goto bg
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(c+fP<<2)))
	if al < T {
		goto bh
	}
	ci = T
bi:
	if T < al {
		goto bj
	}
	cj = T
bk:
	dC = base.I64_extend_i32_s(ci)
	dD = base.I64_extend_i32_s(cj)
bl:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	gI = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = gI + dD
	aU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gJ = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = gJ + dC
	if ak == 1 {
		goto K
	}
	ck = 8
	aV = d
	cl = ak + -1
	am = aT + ck
	an = aU + ck
bm:
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	gK = *(*int64)(unsafe.Add(a, uint32(am)))
	cm = aV + 4
	fR = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = 2
	ao = *(*int32)(unsafe.Add(a, uint32(c+fR<<(uint(cn)%32))))
	ap = *(*int32)(unsafe.Add(a, uint32(c+fQ<<(uint(cn)%32))))
	if ap < ao {
		goto bn
	}
	co = ap
bo:
	*(*int64)(unsafe.Add(a, uint32(am))) = gK + base.I64_extend_i32_s(co)
	gL = *(*int64)(unsafe.Add(a, uint32(an)))
	if ao < ap {
		goto bp
	}
	cp = ap
bq:
	*(*int64)(unsafe.Add(a, uint32(an))) = gL + base.I64_extend_i32_s(cp)
	cq = 8
	cr = cl + -1
	if cr != 0 {
		aV = cm
		cl = cr
		am = am + cq
		an = an + cq
		goto bm
	}
K:
	cs = 0
br:
	if cs != 0 {
		h = aQ
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aL)))
	ct = Fn2579(m, fT<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = ct
	if ct == 0 {
		goto bs
	}
	cu = l1 + 24
	fU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fU != 0 {
		goto bt
	}
	I = 0
bu:
	cC = l1 + 20
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = Fn2580(m, f6, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cD
	if cD == 0 {
		goto bv
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ar == 0 {
		goto M
	}
	if ar == 1 {
		cJ = 0
		goto bw
	}
	cE = 0
	cF = l1 + 96
	cG = l1 + 40
	U = cE
	cH = cE
bx:
	f7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cI = d + U
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(f7+U))) = f8 + f9<<(uint(as)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(cG)))
	gb = *(*int32)(unsafe.Add(a, uint32(cF)))
	gc = *(*int32)(unsafe.Add(a, uint32(cI+as)))
	*(*int32)(unsafe.Add(a, uint32(ga+U+as))) = gb + gc<<(uint(as)%32)
	a0 = cH + 2
	if ar&-2 != a0 {
		U = U + 8
		cH = a0
		goto bx
	}
	if ar&1 == 0 {
		goto M
	}
	cJ = a0
bw:
	gd = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	cK = cJ << 2
	ge = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+cK)))
	*(*int32)(unsafe.Add(a, uint32(gd+cK))) = ge + gf<<4
M:
	cL = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cL == 0 {
		goto N
	}
	a1 = e
	cM = cL
	a2 = 0
by:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gg != 0 {
		goto bz
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = gh - a2
bA:
	cO = l1 + 44
	gi = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gi != 0 {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = gj
N:
	cP = Fn2345(m, Q)
	a = m.M
	if cP < 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	if cP == 0 {
		goto bB
	}
	gk = Fn6537(m, l0, Q, l1+48)
	a = m.M
	if gk != 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if 1 < uint32(c6) {
		goto bC
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+92))))
	if gu != 0 {
		goto bD
	}
bC:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(c7)
	W = c7
	K = f
	L = e
	N = d
	O = c
	goto h
L:
	fS = Fn4493(m)
	a = m.M
	cs = -1
	goto br
bg:
	dB = base.I64_extend_i32_s(T)
	dC = dB
	dD = dB
	goto bl
bh:
	ci = al
	goto bi
bj:
	cj = al
	goto bk
bn:
	co = ao
	goto bo
bp:
	cp = ao
	goto bq
bE:
	B = aW
	aq = aW
	aX = aW
bF:
	cv = 4
	fX = *(*int32)(unsafe.Add(a, uint32(E+cv)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+87))))
	if fY&cv != 0 {
		goto bG
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	G = 0
O:
	if G == 0 {
		h = B
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	H = f4 + aX
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cw
	*(*int32)(unsafe.Add(a, uint32(H+8))) = cx
	cy = Fn6540(m, l0, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = cy
	cz = -1
	if cy == cx {
		aY = cz
		goto P
	}
	cA = Fn6540(m, l0, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+4))) = cA
	if cA == 0 {
		aY = cz
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cB + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = G
	aY = 0
P:
	if aY != 0 {
		goto bI
	}
	aZ = B + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(f5) <= uint32(aZ) {
		I = aZ
		goto bu
	}
	B = aZ
	aq = aq + 4
	aX = aX + 16
	goto bF
bs:
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = Fn1228(m, fV)
	a = m.M
	h = aQ
	i = f
	j = e
	k = d
	l = c
	goto a
bt:
	aW = 0
	goto bE
bI:
	h = B + 1
	i = f
	j = e
	k = d
	l = c
	goto a
bG:
	if B < 0 {
		goto bJ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if B < fZ {
		goto bK
	}
bJ:
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, f1, 16906327)
	a = m.M
	G = f0
	goto O
bK:
	f2 = *(*int32)(unsafe.Add(a, uint32(E+B<<2+16)))
	G = f2
	goto O
bv:
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	gE = Fn1228(m, gD)
	a = m.M
	h = I
	i = f
	j = e
	k = d
	l = c
	goto a
bz:
	cN = cM + -1
	if cN != 0 {
		a1 = a1 + 1
		cM = cN
		a2 = a2 + -16
		goto by
	}
	goto bA
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cQ == 0 {
		gl = 0
		gm = *(*int32)(unsafe.Add(a, _consts[7]))
		gn = Fn4454(m, gm, 16997760, gl)
		a = m.M
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if cR != 0 {
		goto bL
	}
	cS = cQ + -1
bM:
	gq = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	a3 = gq + cS<<4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	at = 0
	cT = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	g = l1 + 48
	V = Fn6540(m, l0, cT)
	a = m.M
	if V == at {
		goto Q
	}
	cU = 0
	J = Fn6540(m, l0, cU)
	a = m.M
	if J == cU {
		goto bN
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cV + 1
bO:
	gr = 1
	au = 0
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+45)) = uint16(cW)
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cW)
Q:
	c1 = a3 + 4
	gs = *(*int32)(unsafe.Add(a, uint32(c1)))
	gt = Fn2345(m, gs)
	a = m.M
	if gt == 0 {
		goto j
	}
	c2 = l1 + 52
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c3 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = a6
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c5
	if c5 != 0 {
		goto j
	}
	Fn2323(m, a5)
	a = m.M
	goto j
bL:
	gp = *(*int32)(unsafe.Add(a, uint32(d+cR<<2+-4)))
	cS = gp
	goto bM
bN:
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto R
	}
	Fn2323(m, V)
	a = m.M
R:
	if J == 0 {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto r
	}
	Fn2323(m, J)
	a = m.M
r:
	goto Q
bD:
	if c6 == 0 {
		gv = 1
		*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(gv)
		W = 0
		K = f
		L = e
		N = d
		O = c
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	gw = *(*int32)(unsafe.Add(a, uint32(a7)))
	gx = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	c8 = Fn2344(m, gw, gx, 2)
	a = m.M
	if c8 < 1 {
		av = c8
		goto S
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	gz = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	c9 = Fn2344(m, gy, gz, 2)
	a = m.M
	if c9 < 1 {
		av = c9
		goto S
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	gB = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	gC = Fn2344(m, gA, gB, 2)
	a = m.M
	av = gC
S:
	if av < 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(av)
	W = 0
	K = f
	L = e
	N = d
	O = c
	goto h
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e0, b, e1, cE, bD, ac, cF, cG, K, u, bE, e2, aI, e3, e4 int32
	var cH, e5, e6, e7, cI, e8, cJ, e9, fa, fb, fc, fd, ad, cK, cL, cM int32
	var fe, ff, cN, cO, bF, cP, cQ, fg, fh, bG, bH, cR, cS, bI, cT, cU int32
	var bJ, aJ, L, fi, fj, fk, N, fl, fm, fn, cV, fo, cW, cX, cY, cZ int32
	var fp, c0, fq, c1, ae, af, ag, c2, c3, c4, c5, c6, c7, c8, fr, aK int32
	var aL, bK, v, bL, Q, ah, fs, ft, aM, O, c9, fu, fv, fw, da, bM int32
	var q, e, db, c, ai, dc, dd, bN, fx, fy, de, df, w, R, S, dg int32
	var dh, di, dj, bO, bP, dk, bQ, dl, aj, aN, bR, aO, fz, bS, fA, dm int32
	var fB, bT, fC, dn, bU, fD, do, bV, fE, fF, dp, dq, aP, aQ, bW, aR int32
	var dr, aS, ds, aT, dt, du, dv, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var i, ak, aU, al, f, g, x, y, z, A, aV, am, dw, B, C, dx int32
	var fG, an, dy, dz, ao, fH, ap, dA, dB, aq, fI, ar, dC, dD, dE, as int32
	var fJ, dF, D, j, k, fK, aW, b6, fL, dG, dH, dI, b7, b8, aX, T int32
	var U, aY, dJ, fM, dK, dL, fN, dM, fO, fP, fQ, b9, ca, fR, fS, dN int32
	var dO, fT, dP, dQ, dR, aZ, cb, at, dS, cc, dT, dU, dV, E, F, dW int32
	var fU, au, dX, dY, av, fV, aw, dZ, d0, ax, fW, ay, d1, d2, d3, az int32
	var fX, d4, G, l, n, fY, a0, cd, fZ, d5, d6, d7, ce, cf, a1, V int32
	var W, a2, d8, f0, d9, ea, f1, d, P, s, X, a3, eb, f2, f3, f4 int32
	var cg, ch, f5, f6, ec, ed, f7, f8, f9, Y, ee, ga, gb, gc, ci, gd int32
	var ef, eg, H, I, eh, ge, aA, ei, ej, aB, gf, aC, ek, el, aD, gg int32
	var aE, em, en, eo, aF, gh, ep, J, o, p, gi, a4, cj, gj, eq, er int32
	var es, ck, cl, a5, Z, aa, a6, et, gk, eu, ev, gl, ew, ex, ey, ez int32
	var a7, cm, eA, gm, a8, a9, ba, bb, aG, eB, cn, eC, co, eD, eE, bc int32
	var ab, gn, cp, bd, be, bf, cq, aH, cr, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, cs, eF, eG, ct, eH, cu, eI, cv, eJ, eK, gp, eL, eM int32
	var eN, cw, cx, eO, eP, eQ, gq, gr, gs, cy, gt, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, eR, gu, gv, gw, cz, gx, eS, eT, gy, gz, gA int32
	var cA, gB, cB, eU, eV, cC, gC, gD, cD, gE, eW, eX, bA, eY, eZ, bB int32
	var gF, gG, h, gH, gI int32
	var r, bC int64
	_, _, _, _, _, _, _, _, _, _ = fd, fo, fv, fP, f3, f9, gb, gr, gv, gz
	t = 0
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	if l3 == t {
		cE = t
		goto aj
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	cE = e1
aj:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	if l1 == bD {
		goto y
	}
	if l2 != 1 {
		goto y
	}
	if l3 == 0 {
		K = l1
		goto ak
	}
y:
	ac = 0
	cF = 1
	cG = Fn4625(m, l1, l2, ac, l3, 19869932, cF, cF, ac, ac, b+112)
	a = m.M
	if cG == ac {
		h = ac
		goto a
	}
	K = cG
ak:
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = b + 64
	e2 = m.G0
	aI = e2 - 16
	m.G0 = aI
	if u != 0 {
		goto al
	}
	Fn519(m, bE)
	a = m.M
	ad = 1
j:
	m.G0 = aI + 16
	if ad == 0 {
		h = 0
		goto a
	}
	cK = cE + l2
	cL = cK + -1
	if cL != 0 {
		goto am
	}
	cM = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c4 = cM
	c5 = fe
	c6 = ff
	c7 = 1
	c8 = cM
an:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = c4
	aL = c5
	bK = c6
	v = c7
	bL = c8
	Q = base.B2i32(fr != 0)
z:
	ah = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = base.B2i32(Q == ah) | base.B2i32(fs == ah) | base.B2i32(ft == ah)
	if aM != 0 {
		O = ah
		goto ao
	}
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	O = b + 16
ao:
	if aK != 0 {
		goto ap
	}
	q = 17564352
	e = ah
aq:
	db = 3
	c = Fn774(m, int32(uint32(aL+db)>>2)*db, 0)
	a = m.M
	if c != 0 {
		goto ar
	}
	ai = 0
	if e == ai {
		h = ai
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		h = ai
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		h = ai
		goto a
	}
	Fn2323(m, e)
	a = m.M
	h = ai
a:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gH == 0 {
		goto as
	}
	Fn519(m, b+64)
	a = m.M
as:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gI == 0 {
		goto at
	}
	Fn519(m, b+16)
	a = m.M
at:
	m.G0 = b + 176
	return h
al:
	e3 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+87))))
	if e4&16 == 0 {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if cH&64 != 0 {
		goto av
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, e6, 16808561)
	a = m.M
	ad = e5
	goto j
au:
	cJ = 0
	e9 = Fn524(m, u, bE, cJ)
	a = m.M
	if e9 != 0 {
		goto aw
	}
	ad = 131072
	goto j
av:
	if cH&32 == 0 {
		goto ax
	}
	cI = u + 20
ay:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cI
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = e8
	ad = 1
	goto j
ax:
	e7 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	cI = e7
	goto ay
aw:
	fa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	fd = Fn4454(m, fc, 17025393, aI)
	a = m.M
	ad = cJ
	goto j
am:
	cN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if cN != 0 {
		goto az
	}
	bG = cL
	bH = -1
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if cR != 0 {
		goto aB
	}
	bJ = bG
	aJ = 1
aC:
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if L == 0 {
		cX = bJ
		goto A
	}
	fi = *(*int32)(unsafe.Add(a, uint32(L+4)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+87))))
	if fj&8 != 0 {
		goto aD
	}
	fk = m.G0
	N = fk - 16
	m.G0 = N
	fl = *(*int32)(unsafe.Add(a, _consts[3]))
	if L != 19619644 {
		goto aE
	}
	cV = 16896318
aF:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 17022604
	*(*int32)(unsafe.Add(a, uint32(N))) = 16981692
	fo = Fn4454(m, fl, 16823403, N)
	a = m.M
	m.G0 = N + 16
	h = 0
	goto a
az:
	cO = 0
	bF = Fn2345(m, cN)
	a = m.M
	if bF < cO {
		h = cO
		goto a
	}
	cP = cK + -2
	if cP != 0 {
		bG = cP
		bH = bF
		goto aA
	}
	cQ = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = cQ
	aL = fg
	bK = fh
	v = 1
	bL = cQ
	Q = bF
	goto z
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bH != -1 {
		aK = ae
		aL = c2
		bK = c3
		v = af
		bL = ag
		Q = bH
		goto z
	}
	c4 = ae
	c5 = c2
	c6 = c3
	c7 = af
	c8 = ag
	goto an
aB:
	cS = 0
	bI = Fn2345(m, cR)
	a = m.M
	if bI < cS {
		h = cS
		goto a
	}
	cT = bG + -1
	if cT != 0 {
		bJ = cT
		aJ = bI
		goto aC
	}
	cU = 0
	ae = cU
	af = bI
	ag = cU
	goto k
A:
	cY = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if cY == 0 {
		goto B
	}
	cZ = 0
	fp = Fn524(m, cY, b+16, cZ)
	a = m.M
	if fp != 0 {
		h = cZ
		goto a
	}
	if 2 <= uint32(cX) {
		goto B
	}
	ae = L
	af = aJ
	ag = 0
	goto k
aD:
	cW = bJ + -1
	if cW != 0 {
		cX = cW
		goto A
	}
	ae = L
	af = aJ
	ag = 0
	goto k
aE:
	fm = *(*int32)(unsafe.Add(a, uint32(L+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+12)))
	cV = fn
	goto aF
B:
	c0 = 0
	fq = *(*int32)(unsafe.Add(a, uint32(K+20)))
	c1 = Fn2345(m, fq)
	a = m.M
	if c1 < c0 {
		h = c0
		goto a
	}
	ae = L
	af = aJ
	ag = c1
	goto k
C:
	h = 0
	goto a
ap:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c9 == 19619052 {
		goto D
	}
	fu = Fn2866(m, c9, 19619052)
	a = m.M
	if fu != 0 {
		goto D
	}
	fv = Fn4492(m)
	a = m.M
	da = 0
aG:
	bM = Fn6658(m, da, aK, 64, 61)
	a = m.M
	if bM == 0 {
		goto C
	}
	q = bM + 16
	e = bM
	goto aq
D:
	fw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	da = fw
	goto aG
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if bN == 0 {
		de = c
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fx == 0 {
		goto aH
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bN+20)))
	df = fy
aI:
	w = aL
	R = bK
	S = df
	dg = t
	dh = t
	di = t
	dj = t
	bO = t
	bP = t
aJ:
	if uint32(w) < 4 {
		aQ = w
		bW = R
		aR = S
		goto F
	}
	dk = 4
	bQ = base.I32_div_s(w, dk)
	if w < dk {
		dr = w
		aS = R
		ds = S
		goto aK
	}
	dl = 0
	aj = S
	aN = dl
	bR = dl
aL:
	aO = R + aN
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q+fz))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(q+fA))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+2))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q+fB))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aO+3))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(q+fC))))
	if uint32((bS|dm|bT|dn)&255) <= 63 {
		goto aM
	}
	dq = bR
	aP = aN
aN:
	if aP < 1 {
		aQ = w
		bW = R
		aR = S
		goto F
	}
	aQ = w - aP
	bW = R + aP
	aR = S + dq&1073741823*3
F:
	if aQ == 0 {
		cB = aR
		goto m
	}
	dr = aQ
	aS = bW
	ds = aR
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if v == 0 {
		dv = dg
		goto G
	}
	dt = 0
	if aT != 61 {
		dv = dt
		goto G
	}
	du = 0
	bZ = 0
	b0 = dt
	b1 = du
	b2 = du
	b3 = dj
	b4 = bO
	b5 = bP
H:
	i = aT
	ak = dr
	aU = bZ
	al = aS
	f = ds
	g = b0
	x = b1
	y = b2
	z = b3
	A = b4
	aV = b5
n:
	switch aU {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	if Q == 0 {
		d = y
		goto f
	}
	if aM != 0 {
		goto I
	}
	dT = int32(1) << (uint(i&7) % 32)
	dU = b + 144 + int32(uint32(i)>>3)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if dT&dV != 0 {
		d = y
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(O)))
	F = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dW = 0
	if E&3 == dW {
		goto J
	}
	if F == 0 {
		goto J
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if fU != i&255 {
		goto aQ
	}
	V = E
	W = F
g:
	a2 = V
	d8 = W
aR:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if f0 != i&255 {
		goto aS
	}
	ea = a2
aT:
	if ea == 0 {
		goto I
	}
	f1 = int32(int64(dV) | int64(dT))
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(f1)
	d = y
f:
	P = ak + -1
	if P == 0 {
		goto aU
	}
	s = al + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	a3 = base.B2i32(X == 61)
	if v == 0 {
		goto K
	}
	if X != 61 {
		goto K
	}
	bg = X
	bh = P
	bi = s
	bj = f
	bk = g
	bl = x
	bm = d
	bn = z
	bo = s
	bp = a3
o:
	i = bg
	ak = bh
	aU = 0
	al = bi
	f = bj
	g = bk
	x = bl
	y = bm
	z = bn
	A = bo
	aV = bp
	goto n
E:
	df = de
	goto aI
aH:
	de = bN + 16
	goto E
b:
	if e == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto p
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	if c == 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if bA == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eZ
	if eZ != 0 {
		goto q
	}
	Fn2323(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	gF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	if gF != 0 {
		goto aV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[132]))) = c
aW:
	goto C
m:
	if e == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto r
	}
	Fn2323(m, e)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if cC == 0 {
		cD = c
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if gC == 0 {
		goto aX
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cC+20)))
	cD = gD
M:
	gE = Fn776(m, c, cB-cD)
	a = m.M
	h = gE
	goto a
aY:
	dq = bQ
	aP = bQ << 2
	goto aN
aM:
	bU = 2
	fD = dn | bT<<6
	*(*uint8)(unsafe.Add(a, uint32(aj+bU))) = uint8(fD)
	do = 1
	bV = 4
	fE = int32(uint32(bT&252)>>(uint(bU)%32)) | bS<<(uint(bV)%32)
	*(*uint8)(unsafe.Add(a, uint32(aj+do))) = uint8(fE)
	fF = int32(uint32(bS&240)>>(uint(bV)%32)) | dm<<(uint(bU)%32)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fF)
	dp = bR + do
	if bQ != dp {
		aj = aj + 3
		aN = aN + bV
		bR = dp
		goto aL
	}
	goto aY
aZ:
	bZ = 2
	b0 = bY
	b1 = bY
	b2 = bY
	b3 = bX
	b4 = bO
	b5 = base.B2i32(aT == 61)
	goto H
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q+aT))))
	if !(63 < uint32(bX)) {
		bZ = 1
		b0 = dv
		b1 = dh
		b2 = di
		b3 = bX
		b4 = aS
		b5 = bP
		goto H
	}
	bY = 0
	goto aZ
a0:
	i = X
	ak = P
	aU = 1
	y = d
	z = Y
	A = s
	aV = a3
	goto n
s:
	if bL == 0 {
		cB = cw
		goto m
	}
	if eO&255 == 0 {
		cB = cw
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eT == 19619052 {
		goto N
	}
	gy = Fn2866(m, eT, 19619052)
	a = m.M
	if gy != 0 {
		goto N
	}
	gz = Fn4492(m)
	a = m.M
	cA = 0
a1:
	if cA == 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	Fn4467(m, gB, 16805849)
	a = m.M
	goto b
O:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eR == 19619052 {
		goto P
	}
	gu = Fn2866(m, eR, 19619052)
	a = m.M
	if gu != 0 {
		goto P
	}
	gv = Fn4492(m)
	a = m.M
	cz = 0
a2:
	if cz == 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cz)))
	if d+g == 4 {
		goto a3
	}
	eS = 16924384
a4:
	Fn4467(m, gx, eS)
	a = m.M
	goto b
l:
	i = bq
	ak = br
	aU = 2
	al = bs
	f = bt
	g = bu
	x = bv
	y = bw
	z = bx
	A = by
	aV = bz
	goto n
a5:
	bq = aG
	br = ba
	bs = bb
	bt = a9
	bu = 2
	bv = a8
	bw = 0
	bx = cn
	by = cm
	bz = eB
	goto l
Q:
	if v == 0 {
		goto s
	}
	if cx == 0 {
		goto s
	}
	if 3 < cx+eP {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eQ == 19619052 {
		goto R
	}
	gq = Fn2866(m, eQ, 19619052)
	a = m.M
	if gq != 0 {
		goto R
	}
	gr = Fn4492(m)
	a = m.M
	cy = 0
a6:
	if cy == 0 {
		goto b
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cy)))
	Fn4467(m, gt, 16880958)
	a = m.M
	goto b
S:
	cw = eL
	cx = eM
	eO = eN
	eP = 0
	goto Q
a7:
	bq = aH
	br = bf
	bs = cq
	bt = be
	bu = 3
	bv = bd
	bw = 0
	bx = cs
	by = ab
	bz = cr
	goto l
T:
	gp = cu<<6 | cv
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(gp)
	w = eF + -1
	R = eG + 2
	S = ct + 1
	dg = eH
	dh = cu
	di = eI
	dj = cv
	bO = eJ
	bP = eK
	goto aJ
U:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(q+aH))))
	if 63 < uint32(cs) {
		goto a7
	}
	eF = bf
	eG = ab
	ct = be
	eH = cp
	cu = bd
	eI = eE
	cv = cs
	eJ = ab
	eK = cr
	goto T
V:
	gn = eD<<4 | int32(uint32(bc)>>2)
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(gn)
	cp = 3
	bd = bc & cp
	be = co + 1
	bf = eC + -1
	if bf == 0 {
		eL = be
		eM = cp
		eN = bd
		goto S
	}
	cq = ab + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = base.B2i32(aH == 61)
	if v == 0 {
		goto U
	}
	if aH != 61 {
		goto U
	}
	bg = aH
	bh = bf
	bi = cq
	bj = be
	bk = 3
	bl = bd
	bm = 0
	bn = bc
	bo = ab
	bp = cr
	goto o
W:
	eA = 2
	gm = ey<<(uint(eA)%32) | int32(uint32(a7)>>4)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(gm)
	a8 = a7 & 15
	a9 = f + 1
	ba = ew + -1
	if ba == 0 {
		eL = a9
		eM = eA
		eN = a8
		goto S
	}
	bb = ex + 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	eB = base.B2i32(aG == 61)
	if v == 0 {
		goto X
	}
	if aG != 61 {
		goto X
	}
	bg = aG
	bh = ba
	bi = bb
	bj = a9
	bk = 2
	bl = a8
	bm = 0
	bn = a7
	bo = cm
	bp = eB
	goto o
a8:
	if Q == 0 {
		goto t
	}
	if d == 0 {
		goto t
	}
	if aM != 0 {
		goto O
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if eg&32 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(O)))
	I = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eh = 0
	if H&3 == eh {
		goto Y
	}
	if I == 0 {
		goto Y
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ge != 61 {
		goto a9
	}
	Z = H
	aa = I
h:
	a6 = Z
	et = aa
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gk != 61 {
		goto bb
	}
	ev = a6
bc:
	if ev == 0 {
		goto O
	}
	gl = eg | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(gl)
t:
	switch g {
	default:
		goto a0
	case 1:
		ew = P
		ex = al
		ey = x
		ez = d
		a7 = Y
		cm = s
		goto W
	case 2:
		eC = P
		co = f
		eD = x
		eE = d
		bc = Y
		ab = s
		goto V
	case 3:
		eF = P
		eG = al
		ct = f
		eH = g
		cu = x
		eI = d
		cv = Y
		eJ = s
		eK = a3
		goto T
	}
I:
	ee = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ee == 19619052 {
		goto Z
	}
	ga = Fn2866(m, ee, 19619052)
	a = m.M
	if ga != 0 {
		goto Z
	}
	gb = Fn4492(m)
	a = m.M
	ci = 0
bd:
	if ci == 0 {
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if aV != 0 {
		goto be
	}
	ef = 16924531
bf:
	Fn4467(m, gd, ef)
	a = m.M
	goto b
K:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q+X))))
	if uint32(Y) <= 63 {
		goto a8
	}
	bq = X
	br = P
	bs = s
	bt = f
	bu = g
	bv = x
	bw = d
	bx = Y
	by = s
	bz = a3
	goto l
u:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eb == 19619052 {
		goto aa
	}
	f2 = Fn2866(m, eb, 19619052)
	a = m.M
	if f2 != 0 {
		goto aa
	}
	f3 = Fn4492(m)
	a = m.M
	cg = 0
bg:
	if cg == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ch == 0 {
		ec = c
		goto ab
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if f5 == 0 {
		goto bh
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	ed = f6
bi:
	f7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	f8 = base.I32_div_s(f-ed, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b))) = f8<<2 | 1
	f9 = Fn4454(m, f7, 16982002, b)
	a = m.M
	goto b
aP:
	aZ = ak + -1
	if aZ == 0 {
		goto u
	}
	cb = A + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = base.B2i32(at == 61)
	if v == 0 {
		goto ac
	}
	if at != 61 {
		goto ac
	}
	bg = at
	bh = aZ
	bi = cb
	bj = f
	bk = 1
	bl = z
	bm = 0
	bn = z
	bo = A
	bp = dS
	goto o
aO:
	am = y + 1
	if g < 2 {
		goto bj
	}
	if am+g < 5 {
		d = am
		goto f
	}
bj:
	if Q == 0 {
		d = am
		goto f
	}
	if aM != 0 {
		goto bk
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if dw&32 != 0 {
		d = am
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(O)))
	C = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dx = 0
	if B&3 == dx {
		goto ad
	}
	if C == 0 {
		goto ad
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if fG != 61 {
		goto bl
	}
	T = B
	U = C
i:
	aY = T
	dJ = U
bm:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fM != 61 {
		goto bn
	}
	dL = aY
bo:
	if dL != 0 {
		fN = dw | 32
		*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(fN)
		d = am
		goto f
	}
bk:
	if g == 1 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dM == 19619052 {
		goto ae
	}
	fO = Fn2866(m, dM, 19619052)
	a = m.M
	if fO != 0 {
		goto ae
	}
	fP = Fn4492(m)
	a = m.M
	b9 = 0
bp:
	if b9 == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ca == 0 {
		dN = c
		goto af
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fR == 0 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ca+20)))
	dO = fS
br:
	fT = *(*int32)(unsafe.Add(a, uint32(b9)))
	dP = 16924418
	if f == dO {
		goto bs
	}
	dQ = dP
bt:
	if g != 0 {
		goto bu
	}
	dR = dQ
bv:
	Fn4467(m, fT, dR)
	a = m.M
	goto b
v:
	dL = 0
	goto bo
c:
	if D == 0 {
		goto v
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fK == 61 {
		b8 = j
		aX = k
		goto ag
	}
	if uint32(k) < 4 {
		b8 = j
		aX = k
		goto ag
	}
	aW = j
	b6 = k
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(aW)))
	dG = fL ^ 1027423549
	dH = -2139062144
	if (16843008-dG|dG)&dH != dH {
		T = aW
		U = b6
		goto i
	}
	dI = aW + 4
	b7 = b6 + -4
	if 3 < uint32(b7) {
		aW = dI
		b6 = b7
		goto bw
	}
	b8 = dI
	aX = b7
ag:
	if aX == 0 {
		goto v
	}
	T = b8
	U = aX
	goto i
ad:
	D = base.B2i32(C != dx)
	j = B
	k = C
	goto c
bl:
	an = C + -1
	dy = 0
	dz = base.B2i32(an != dy)
	ao = B + 1
	if ao&3 == dy {
		D = dz
		j = ao
		k = an
		goto c
	}
	if an == 0 {
		D = dz
		j = ao
		k = an
		goto c
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fH == 61 {
		T = ao
		U = an
		goto i
	}
	ap = C + -2
	dA = 0
	dB = base.B2i32(ap != dA)
	aq = B + 2
	if aq&3 == dA {
		D = dB
		j = aq
		k = ap
		goto c
	}
	if ap == 0 {
		D = dB
		j = aq
		k = ap
		goto c
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fI == 61 {
		T = aq
		U = ap
		goto i
	}
	ar = C + -3
	dC = 0
	dD = base.B2i32(ar != dC)
	dE = 3
	as = B + dE
	if as&dE == dC {
		D = dD
		j = as
		k = ar
		goto c
	}
	if ar == 0 {
		D = dD
		j = as
		k = ar
		goto c
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fJ == 61 {
		T = as
		U = ar
		goto i
	}
	dF = C + -4
	D = base.B2i32(dF != 0)
	j = B + 4
	k = dF
	goto c
bn:
	dK = dJ + -1
	if dK != 0 {
		aY = aY + 1
		dJ = dK
		goto bm
	}
	goto v
ae:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b9 = fQ
	goto bp
af:
	dO = dN
	goto br
bq:
	dN = ca + 16
	goto af
bs:
	dQ = 16924445
	goto bt
bu:
	dR = dP
	goto bv
ac:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(q+at))))
	if !(63 < uint32(cc)) {
		ew = aZ
		ex = A
		ey = z
		ez = y
		a7 = cc
		cm = A
		goto W
	}
	bq = at
	br = aZ
	bs = cb
	bt = f
	bu = 1
	bv = z
	bw = 0
	bx = cc
	by = A
	bz = dS
	goto l
w:
	ea = 0
	goto aT
d:
	if G == 0 {
		goto w
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if fY == i&255 {
		cf = l
		a1 = n
		goto ah
	}
	if uint32(n) < 4 {
		cf = l
		a1 = n
		goto ah
	}
	a0 = l
	cd = n
bx:
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	d5 = fZ ^ i&255*16843009
	d6 = -2139062144
	if (16843008-d5|d5)&d6 != d6 {
		V = a0
		W = cd
		goto g
	}
	d7 = a0 + 4
	ce = cd + -4
	if 3 < uint32(ce) {
		a0 = d7
		cd = ce
		goto bx
	}
	cf = d7
	a1 = ce
ah:
	if a1 == 0 {
		goto w
	}
	V = cf
	W = a1
	goto g
J:
	G = base.B2i32(F != dW)
	l = E
	n = F
	goto d
aQ:
	au = F + -1
	dX = 0
	dY = base.B2i32(au != dX)
	av = E + 1
	if av&3 == dX {
		G = dY
		l = av
		n = au
		goto d
	}
	if au == 0 {
		G = dY
		l = av
		n = au
		goto d
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if fV == i&255 {
		V = av
		W = au
		goto g
	}
	aw = F + -2
	dZ = 0
	d0 = base.B2i32(aw != dZ)
	ax = E + 2
	if ax&3 == dZ {
		G = d0
		l = ax
		n = aw
		goto d
	}
	if aw == 0 {
		G = d0
		l = ax
		n = aw
		goto d
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if fW == i&255 {
		V = ax
		W = aw
		goto g
	}
	ay = F + -3
	d1 = 0
	d2 = base.B2i32(ay != d1)
	d3 = 3
	az = E + d3
	if az&d3 == d1 {
		G = d2
		l = az
		n = ay
		goto d
	}
	if ay == 0 {
		G = d2
		l = az
		n = ay
		goto d
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if fX == i&255 {
		V = az
		W = ay
		goto g
	}
	d4 = F + -4
	G = base.B2i32(d4 != 0)
	l = E + 4
	n = d4
	goto d
aS:
	d9 = d8 + -1
	if d9 != 0 {
		a2 = a2 + 1
		d8 = d9
		goto aR
	}
	goto w
aU:
	if g != 1 {
		cw = f
		cx = g
		eO = x
		eP = d
		goto Q
	}
	goto u
aa:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cg = f4
	goto bg
ab:
	ed = ec
	goto bi
bh:
	ec = ch + 16
	goto ab
Z:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ci = gc
	goto bd
be:
	ef = 16924473
	goto bf
x:
	ev = 0
	goto bc
e:
	if J == 0 {
		goto x
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gi == 61 {
		cl = o
		a5 = p
		goto ai
	}
	if uint32(p) < 4 {
		cl = o
		a5 = p
		goto ai
	}
	a4 = o
	cj = p
by:
	gj = *(*int32)(unsafe.Add(a, uint32(a4)))
	eq = gj ^ 1027423549
	er = -2139062144
	if (16843008-eq|eq)&er != er {
		Z = a4
		aa = cj
		goto h
	}
	es = a4 + 4
	ck = cj + -4
	if 3 < uint32(ck) {
		a4 = es
		cj = ck
		goto by
	}
	cl = es
	a5 = ck
ai:
	if a5 == 0 {
		goto x
	}
	Z = cl
	aa = a5
	goto h
Y:
	J = base.B2i32(I != eh)
	o = H
	p = I
	goto e
a9:
	aA = I + -1
	ei = 0
	ej = base.B2i32(aA != ei)
	aB = H + 1
	if aB&3 == ei {
		J = ej
		o = aB
		p = aA
		goto e
	}
	if aA == 0 {
		J = ej
		o = aB
		p = aA
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if gf == 61 {
		Z = aB
		aa = aA
		goto h
	}
	aC = I + -2
	ek = 0
	el = base.B2i32(aC != ek)
	aD = H + 2
	if aD&3 == ek {
		J = el
		o = aD
		p = aC
		goto e
	}
	if aC == 0 {
		J = el
		o = aD
		p = aC
		goto e
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gg == 61 {
		Z = aD
		aa = aC
		goto h
	}
	aE = I + -3
	em = 0
	en = base.B2i32(aE != em)
	eo = 3
	aF = H + eo
	if aF&eo == em {
		J = en
		o = aF
		p = aE
		goto e
	}
	if aE == 0 {
		J = en
		o = aF
		p = aE
		goto e
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gh == 61 {
		Z = aF
		aa = aE
		goto h
	}
	ep = I + -4
	J = base.B2i32(ep != 0)
	o = H + 4
	p = ep
	goto e
bb:
	eu = et + -1
	if eu != 0 {
		a6 = a6 + 1
		et = eu
		goto ba
	}
	goto x
X:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(q+aG))))
	if 64 <= uint32(cn) {
		goto a5
	}
	eC = ba
	co = a9
	eD = a8
	eE = ez
	bc = cn
	ab = bb
	goto V
R:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cy = gs
	goto a6
P:
	gw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cz = gw
	goto a2
a3:
	eS = 16880976
	goto a4
N:
	gA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cA = gA
	goto a1
aX:
	cD = cC + 16
	goto M
L:
	goto aW
aV:
	Fn2582(m, c)
	a = m.M
	goto L
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dZ, bi, b, d0, bj, d1, bk, bl, d2, J, t, bm, d3, ak, bn, bo int32
	var d4, d5, d6, d7, bp, d8, d9, ea, E, bq, br, j, bs, eb, bt, ec int32
	var bu, bv, ed, al, ee, ef, F, bw, bx, K, by, eg, am, eh, an, bz int32
	var bA, ei, bB, ej, ek, bC, ao, bD, u, L, ap, n, aq, bE, bF, N int32
	var ar, as, v, O, el, em, g, bG, at, bH, bI, P, Q, en, eo, bJ int32
	var h, bK, bL, bM, ep, bN, bO, bP, bQ, bR, au, bS, eq, bT, er, o int32
	var bU, av, es, bV, G, aw, ax, ay, bW, et, bX, eu, az, ev, bY, bZ int32
	var b0, b1, aA, b2, ew, ex, b3, b4, aB, aC, aD, b5, ey, b6, b7, b8 int32
	var ez, b9, ca, cb, cc, cd, ce, cf, eA, eB, eC, cg, ch, H, ci, cj int32
	var eD, eE, eF, eG, R, k, S, ck, cl, aE, cm, cn, co, cp, l, cq int32
	var cr, w, c, f, cs, ct, eH, x, eI, eJ, cu, aF, cv, eK, p, T int32
	var aG, q, aH, cw, cx, U, aI, aJ, y, V, eL, eM, d, eN, cy, cz int32
	var eO, eP, eQ, cA, W, eR, eS, r, eT, cB, cC, aK, cD, X, cE, cF int32
	var aL, cG, aM, cH, cI, cJ, Y, cK, eU, cL, eV, aN, cM, eW, aO, cN int32
	var aP, cO, Z, cP, eX, aa, eY, aQ, eZ, cQ, cR, aR, cS, cT, e0, aS int32
	var e1, cU, e2, e3, e4, e5, ab, cV, e6, e7, e8, cW, aT, cX, e9, fa int32
	var fb, cY, cZ, aU, ac, aV, aW, c0, c1, c2, aX, c3, fc, c4, aY, aZ int32
	var fd, fe, ff, fg, c5, a0, c6, c7, c8, ad, ae, fh, fi, c9, i, da int32
	var db, dc, fj, dd, de, df, dg, dh, a1, di, fk, dj, fl, z, dk, a2 int32
	var dl, dm, dn, do, fm, a3, A, af, a4, dp, B, I, dq, a5, dr, fn int32
	var ds, fo, fp, fq, dt, a6, du, dv, a7, a8, dw, a9, fr, dx, C, D int32
	var dy, ag, dz, ba, bb, ah, dA, fs, dB, bc, bd, s, dC, ai, ft, dD int32
	var fu, dE, fv, dF, fw, dG, dH, dI, dJ, dK, be, fx, aj, dL, fy, dM int32
	var dN, fz, fA, bf, dO, bg, fB, fC, fD, dP, bh, dQ, dR, fE, fF, dS int32
	var dT, dU, fG, dV, dW, dX, dY, e int32
	_, _, _, _, _, _, _, _, _ = ea, eJ, eP, eQ, eT, eW, e5, e7, fg
	dZ = m.G0
	bi = 48
	b = dZ - bi
	m.G0 = b
	d0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(d0+bi)))
	if bj != 0 {
		goto U
	}
	bk = 0
V:
	if bk == 0 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, _consts[130]))
	d2 = m.G0
	J = d2 - 16
	m.G0 = J
	t = Fn509(m, l1)
	a = m.M
	if t != 0 {
		goto X
	}
	j = -1
g:
	m.G0 = J + 16
	if j != -1 {
		goto Y
	}
	bs = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(eb+88)))
	if bt == bs {
		bu = bs
		goto Z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = ec
Z:
	if bu == 0 {
		goto o
	}
	e = -1
a:
	m.G0 = b + 48
	return e
W:
	ef = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ef != 19636064 {
		goto aa
	}
	F = -1
	bw = b + 44
	bx = b + 40
	K = b + 36
	by = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if by != 19619644 {
		goto ab
	}
	an = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	bz = an
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bA != 19619644 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bz >> 31 & 2147483647
af:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bB != 19619644 {
		goto ag
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ej>>31 ^ 2147483647
ah:
	ao = 0
p:
	if ao < 0 {
		e = F
		goto a
	}
	if l2 != 0 {
		goto ai
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bD == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	L = b + 44
	ap = b + 40
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if -1 < aq {
		goto aj
	}
	bE = aq + u
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if -1 < bE {
		goto q
	}
	bF = n >> 31
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
q:
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	if -1 < N {
		goto al
	}
	ar = N + u
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	if -1 < ar {
		v = ar
		goto r
	}
	as = n >> 31
am:
	*(*int32)(unsafe.Add(a, uint32(ap))) = as
	v = as
r:
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	if -1 < n {
		goto an
	}
	if v < O {
		goto ao
	}
	g = 0
h:
	if g < 1 {
		goto c
	}
	bG = -1
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bG < at {
		goto ap
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0 - at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH + at*(g+-1)
ap:
	if -1 < g {
		goto aq
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	o = 0
s:
	if o == 0 {
		e = bG
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(es) <= uint32(av) {
		b3 = av
		b4 = bU
		goto ar
	}
	bV = 0
	G = av
	aw = bV
	ax = bU
	ay = bV
as:
	bW = 12
	et = *(*int32)(unsafe.Add(a, uint32(o+bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eu = *(*int32)(unsafe.Add(a, uint32(bX+bW)))
	az = eu + G<<2
	ev = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(et+aw))) = ev
	bY = -1
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if uint32(ax+G) < uint32(bZ) {
		goto at
	}
	b0 = bZ + (G ^ bY)
au:
	b1 = b0 << 2
	if b1 == 0 {
		goto av
	}
	base.MemoryCopy(m, az+ay, az+4, b1)
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b2 = aA + G
	ew = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(b2) < uint32(ew) {
		G = b2
		aw = aw + 4
		ax = aA
		ay = ay + -4
		goto as
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b3 = ex
	b4 = aA
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aD = b4*g + b3
	if uint32(aC) <= uint32(aD) {
		b9 = aC
		ca = aB
		goto aw
	}
	b5 = (aC - aD) << 2
	if b5 == 0 {
		goto ax
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	b6 = 2
	b7 = ey + aD<<(uint(b6)%32)
	base.MemoryCopy(m, b7-g<<(uint(b6)%32), b7, b5)
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ez = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	b9 = ez
	ca = b8
aw:
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = b9 - g
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
	e = 0
	goto a
U:
	d1 = *(*int32)(unsafe.Add(a, uint32(bj+132)))
	bk = base.B2i32(d1 != 0)
	goto V
i:
	ee = Fn6962(m, l0, al, l2)
	a = m.M
	e = ee
	goto a
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bv == 0 {
		al = j
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	al = ed + j
	goto i
Y:
	if -1 < j {
		al = j
		goto i
	}
	goto o
X:
	bm = Fn1792(m, t)
	a = m.M
	if bm != -1 {
		E = bm
		goto t
	}
	d3 = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if bn == d3 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if bo == 0 {
		goto f
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	d6 = Fn4470(m, bo, d5)
	a = m.M
	if d6 == d4 {
		goto f
	}
	Fn4460(m, ak)
	a = m.M
	if bl != 0 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if d7&3 == 2 {
		goto az
	}
	bp = 2147483647
aA:
	E = bp
t:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		j = E
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		j = E
		goto g
	}
	Fn2323(m, t)
	a = m.M
	j = E
	goto g
f:
	E = -1
	goto t
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	ea = Fn4459(m, ak, bl, 16846570, J)
	a = m.M
	goto f
az:
	bp = -2147483648
	goto aA
c:
	e = 0
	goto a
u:
	T = b + 44
	aG = b + 40
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if -1 < aH {
		goto aB
	}
	cw = aH + p
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if -1 < cw {
		goto v
	}
	cx = q >> 31
aC:
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
v:
	U = *(*int32)(unsafe.Add(a, uint32(aG)))
	if -1 < U {
		goto aD
	}
	aI = U + p
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI
	if -1 < aI {
		y = aI
		goto w
	}
	aJ = q >> 31
aE:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ
	y = aJ
w:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	if -1 < q {
		goto aF
	}
	if y < V {
		goto aG
	}
	d = 0
j:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eN == 1 {
		goto x
	}
	if f == d {
		goto x
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	eP = Fn4454(m, eO, 16919207, b+16)
	a = m.M
	e = F
	goto a
aa:
	eK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eK, 16809126)
	a = m.M
	e = -1
	goto a
z:
	ao = bC
	goto p
ab:
	eg = Fn4095(m, by, K)
	a = m.M
	if eg == 0 {
		bC = -1
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if am == -2147483648 {
		an = -2147483647
		goto ac
	}
	if am != 0 {
		bz = am
		goto ad
	}
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, eh, 16851345)
	a = m.M
	ao = -1
	goto p
A:
	bC = -1
	goto z
ae:
	ei = Fn4095(m, bA, bw)
	a = m.M
	if ei == 0 {
		goto A
	}
	goto af
ag:
	ek = Fn4095(m, bB, bx)
	a = m.M
	if ek != 0 {
		goto ah
	}
	goto A
ai:
	if l2 != 0 {
		goto aH
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+88)))
	if cf == cd {
		goto aI
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if eA != 0 {
		w = cd
		goto b
	}
aI:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, ce, eC, 16896653)
	a = m.M
	c = eB
k:
	if c == 0 {
		e = F
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cs = l0 + 20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == 0 {
		goto aJ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	p = eH
	goto u
aj:
	if aq < u {
		goto q
	}
	bF = n>>31 + u
	goto ak
al:
	if N < u {
		v = N
		goto r
	}
	as = n>>31 + u
	goto am
an:
	if O < v {
		goto aK
	}
	g = 0
	goto h
ao:
	el = base.I32_div_s(O+(v^-1), 0-n)
	g = el + 1
	goto h
aK:
	em = base.I32_div_s(v+(O^-1), n)
	g = em + 1
	goto h
aq:
	bI = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	if Q == bI {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))) = eo + -1
	Fn2386(m, Q)
	a = m.M
	h = Q
aM:
	if g != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
aO:
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+3836)))
	bQ = bP + 4
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	au = h + -8
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	bS = h + -4
	eq = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR | eq&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = g
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	bT = bO + 3824
	er = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = er + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au
	o = h
	goto s
B:
	o = bN
	goto s
aL:
	bJ = Fn4588(m, 19608672)
	a = m.M
	if bJ == 0 {
		bN = bI
		goto B
	}
	h = bJ
	goto aM
aN:
	bK = Fn2580(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bK
	if bK != 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto C
	}
	Fn2323(m, h)
	a = m.M
C:
	ep = Fn4493(m)
	a = m.M
	bN = ep
	goto B
at:
	b0 = ax + bY
	goto au
b:
	c = w
	goto k
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cg == 19608672 {
		goto aP
	}
	if cg != 19637168 {
		goto aQ
	}
aP:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		w = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch + 1
	c = l2
	goto k
aQ:
	H = Fn591(m, l2)
	a = m.M
	if H != 0 {
		goto aR
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	eE = Fn4473(m, cj, eD)
	a = m.M
	if eE == ci {
		w = ci
		goto b
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, cj, eG, 16903864)
	a = m.M
	c = eF
	goto k
aR:
	R = 0
	k = Fn1692(m, R)
	a = m.M
	if k == R {
		l = R
		goto d
	}
	S = Fn1709(m, k, H)
	a = m.M
	if S != 0 {
		goto aS
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		l = R
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	aE = 0
	if cl == aE {
		co = aE
		cp = k
		goto D
	}
	l = aE
d:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		w = l
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		w = l
		goto b
	}
	Fn2323(m, H)
	a = m.M
	w = l
	goto b
D:
	Fn2323(m, cp)
	a = m.M
	l = co
	goto d
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if !(cm <= 1073741823) {
		l = k
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		l = k
		goto d
	}
	co = k
	cp = S
	goto D
aJ:
	x = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs))) = x
	if x != 0 {
		*(*int64)(unsafe.Add(a, uint32(x))) = 0
		*(*int32)(unsafe.Add(a, uint32(x+12))) = x + 16
		*(*int32)(unsafe.Add(a, uint32(x+8))) = 4
		p = 0
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = Fn1228(m, eI)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		e = F
		goto a
	}
	aF = -1
	cv = cu + aF
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		e = aF
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = aF
	goto a
aB:
	if aH < p {
		goto v
	}
	cx = q>>31 + p
	goto aC
aD:
	if U < p {
		y = U
		goto w
	}
	aJ = q>>31 + p
	goto aE
aF:
	if V < y {
		goto aT
	}
	d = 0
	goto j
aG:
	eL = base.I32_div_s(V+(y^-1), 0-q)
	d = eL + 1
	goto j
aT:
	eM = base.I32_div_s(y+(V^-1), q)
	d = eM + 1
	goto j
x:
	eQ = base.B2i32(f <= d)
	if f <= d {
		goto E
	}
	cA = l0 + 20
	W = *(*int32)(unsafe.Add(a, uint32(cA)))
	if W == 0 {
		goto aU
	}
	eR = *(*int32)(unsafe.Add(a, uint32(W+8)))
	eS = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cC = eR
	aK = W
	cD = eS
aV:
	X = cD + (f - d)
	if X <= cC {
		goto F
	}
	cE = 3
	if X < 9 {
		goto aW
	}
	cF = 6
aX:
	aL = X>>(uint(cE)%32) + X + cF
	if 536870911 < uint32(aL) {
		goto G
	}
	cG = 1
	if uint32(cG) < uint32(aL) {
		goto aY
	}
	aM = cG
aZ:
	cH = aM << 2
	cI = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if cI == aK+16 {
		goto a0
	}
	cJ = Fn2581(m, cI, cH)
	a = m.M
	if cJ != 0 {
		aN = cJ
		goto l
	}
G:
	eW = Fn4493(m)
	a = m.M
	aO = -1
H:
	if -1 < aO {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		e = -1
		goto a
	}
	aP = -1
	cO = cN + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		e = aP
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = aP
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cP = 19879096
	eX = m.G0
	aa = eX - 16
	m.G0 = aa
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if eY&2 == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+448)))
	if aQ == 0 {
		goto a1
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	if eZ == cP {
		ab = aQ
		goto J
	}
a1:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if cR < 2 {
		goto I
	}
	aR = cQ + 20
	cS = cR + -1
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+85))))
	if e0&2 == 0 {
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(cT+448)))
	if aS == 0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	if e1 == cP {
		ab = aS
		goto J
	}
K:
	cU = cS + -1
	if cU != 0 {
		aR = aR + 4
		cS = cU
		goto a2
	}
I:
	e2 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e2
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	e5 = Fn4454(m, e4, 16899538, aa)
	a = m.M
	ab = e3
J:
	m.G0 = aa + 16
	cV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if cV == 19619052 {
		goto L
	}
	e6 = Fn2866(m, cV, 19619052)
	a = m.M
	if e6 != 0 {
		goto L
	}
	e7 = Fn4492(m)
	a = m.M
	cW = 0
a3:
	if f < 1 {
		goto M
	}
	aT = 0
	cX = f
a4:
	e9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+87))))
	if fa&2 == 0 {
		cY = c + 16
		goto a5
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cY = fb
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(cW+52)))
	if aU == ac {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU+172)))
	if aV != 0 {
		goto a6
	}
	aW = aU
a7:
	if aW != ac {
		goto a8
	}
	aZ = 1
O:
	if aZ != 0 {
		goto N
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int32)(unsafe.Add(a, _consts[3]))
	fg = Fn4454(m, ff, 17031177, b)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		e = -1
		goto a
	}
	a0 = -1
	c6 = c5 + a0
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		e = a0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = a0
	goto a
aU:
	r = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA))) = r
	if r == 0 {
		eT = Fn4493(m)
		a = m.M
		aO = -1
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+12))) = r + 16
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(r+8))) = cB
	cC = cB
	aK = r
	cD = 0
	goto aV
F:
	aO = 0
	goto H
aW:
	cF = cE
	goto aX
aY:
	aM = aL
	goto aZ
l:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(cM+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(cM+8))) = aM
	goto F
a0:
	Y = Fn2579(m, cH)
	a = m.M
	if Y == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eU = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = eU << 2
	if cL == 0 {
		aN = Y
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	base.MemoryCopy(m, Y, eV, cL)
	aN = Y
	goto l
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cW = e8
	goto a3
M:
	if 1 <= d {
		goto a9
	}
	C = 0
P:
	if d <= f {
		goto ba
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	if ag <= D {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	ba = (ag - D) & 3
	if ba == 0 {
		bc = D
		goto bb
	}
	bb = 2
	ah = dz + D<<(uint(bb)%32)
	dA = ba
bc:
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah+(f<<(uint(bb)%32)-d<<(uint(bb)%32))))) = fs
	dB = dA + -1
	if dB != 0 {
		ah = ah + 4
		dA = dB
		goto bc
	}
	bc = D + ba
bb:
	if 4294967292 < uint32(D-ag) {
		goto e
	}
	bd = 2
	s = dz + bc<<(uint(bd)%32)
	dC = ag - bc
bd:
	ai = s + (f<<(uint(bd)%32) - d<<(uint(bd)%32))
	ft = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ft
	dD = 4
	fu = *(*int32)(unsafe.Add(a, uint32(s+dD)))
	*(*int32)(unsafe.Add(a, uint32(ai+dD))) = fu
	dE = 8
	fv = *(*int32)(unsafe.Add(a, uint32(s+dE)))
	*(*int32)(unsafe.Add(a, uint32(ai+dE))) = fv
	dF = 12
	fw = *(*int32)(unsafe.Add(a, uint32(s+dF)))
	*(*int32)(unsafe.Add(a, uint32(ai+dF))) = fw
	dG = dC + -4
	if dG != 0 {
		s = s + 16
		dC = dG
		goto bd
	}
e:
	dN = 0
	if dN < f {
		goto be
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dT = fz
bf:
	dU = dT + 4
	fG = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = f - d + fG
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto Q
	}
	Fn2323(m, c)
	a = m.M
Q:
	if C == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto m
	}
	Fn2323(m, C)
	a = m.M
m:
	goto c
N:
	c7 = cX + -1
	if c7 != 0 {
		aT = aT + 4
		cX = c7
		goto a4
	}
	goto M
n:
	aZ = aY
	goto O
a6:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if c2 < 1 {
		aY = c1
		goto n
	}
	aX = aV + 16
	c3 = c2
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fc == ac {
		goto bh
	}
	c4 = c3 + -1
	if c4 == 0 {
		aY = c1
		goto n
	}
	aX = aX + 4
	c3 = c4
	goto bg
bi:
	aY = base.B2i32(ac == 19638760)
	goto n
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(aW+128)))
	if c0 != 0 {
		aW = c0
		goto a7
	}
	goto bi
bh:
	aZ = 1
	goto O
a9:
	if -1 < d {
		goto bj
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	z = 0
R:
	if z != 0 {
		goto bk
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		e = F
		goto a
	}
	a2 = -1
	dl = dk + a2
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		e = a2
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = a2
	goto a
bk:
	dm = d & 3
	dn = 12
	do = *(*int32)(unsafe.Add(a, uint32(z+dn)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(fm+dn)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d) < 4 {
		du = 0
		dv = af
		goto bl
	}
	a4 = 2
	dp = A << 4
	B = do
	I = a3 + af<<(uint(a4)%32)
	dq = 0
	a5 = a3 + (af+A)<<(uint(a4)%32)
	dr = af
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	ds = 4
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(B+ds))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(I+A<<3)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(I+A*12)))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = fq
	dt = dr + A<<(uint(a4)%32)
	a6 = dq + ds
	if d&2147483644 != a6 {
		B = B + 16
		I = I + dp
		dq = a6
		a5 = a5 + dp
		dr = dt
		goto bm
	}
	if dm == 0 {
		C = z
		goto P
	}
	du = a6
	dv = dt
bl:
	a7 = 2
	a8 = a3 + dv<<(uint(a7)%32)
	dw = dm
	a9 = do + du<<(uint(a7)%32)
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr
	dx = dw + -1
	if dx != 0 {
		a8 = a8 + A<<(uint(a7)%32)
		dw = dx
		a9 = a9 + 4
		goto bn
	}
	C = z
	goto P
bj:
	c8 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	if ae == c8 {
		goto bo
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9]))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10]))) = fi + -1
	Fn2386(m, ae)
	a = m.M
	i = ae
bp:
	if d != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
br:
	de = *(*int32)(unsafe.Add(a, _consts[8]))
	df = *(*int32)(unsafe.Add(a, uint32(de+3836)))
	dg = df + 4
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a1 = i + -8
	*(*int32)(unsafe.Add(a, uint32(dh))) = a1
	di = i + -4
	fk = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh | fk&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = d
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d
	dj = de + 3824
	fl = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = fl + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = df
	*(*int32)(unsafe.Add(a, uint32(dg))) = a1
	z = i
	goto R
S:
	z = dd
	goto R
bo:
	c9 = Fn4588(m, 19608672)
	a = m.M
	if c9 == 0 {
		dd = c8
		goto S
	}
	i = c9
	goto bp
bq:
	da = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = da
	if da != 0 {
		goto br
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto T
	}
	Fn2323(m, i)
	a = m.M
T:
	fj = Fn4493(m)
	a = m.M
	dd = fj
	goto S
ba:
	if f <= d {
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	dJ = dI + -1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dJ < dK {
		goto e
	}
	be = 2
	fx = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	aj = dI<<(uint(be)%32) + fx + -4
	dL = dJ
bs:
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj+(f<<(uint(be)%32)-d<<(uint(be)%32))))) = fy
	dM = dL + -1
	if dK <= dM {
		aj = aj + -4
		dL = dM
		goto bs
	}
	goto e
be:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = dN
	dO = f
	bg = fA
bt:
	fB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+87))))
	if fC&2 == 0 {
		dP = c + 16
		goto bu
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dP = fD
bu:
	bh = *(*int32)(unsafe.Add(a, uint32(dP+bf)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dQ + 1
bv:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	fE = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	*(*int32)(unsafe.Add(a, uint32(fE+bg<<2))) = bh
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dS = dO + -1
	if dS != 0 {
		bf = bf + 4
		dO = dS
		bg = fF + bg
		goto bt
	}
	dT = dR
	goto bf
}
func Fn7137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, b, h, s, l, t, V, n, W, X, u, f, Y, Z, aa, ab int32
	var c, v, ac, w, x, y, d, z, A, B, C, D, ad, o, ae, E int32
	var af, ag, ah, p, ai, aj, F, ak, al, am, G, an, ao, ap, aq, ar int32
	var H, as, at, I, J, au, q, K, r, L, N, av, i, O, P, aw int32
	var j, Q, R, g, k, S, T, e int32
	_ = X
	U = m.G0
	b = U - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h != 0 {
		goto i
	}
	if 1 < uint32(l5) {
		goto i
	}
	e = 19690960
a:
	m.G0 = b + 32
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if l&32 == s {
		goto k
	}
	if l&64 != 0 {
		goto l
	}
	t = 28
m:
	n = l2 + t
n:
	if h < 1073741816 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn1228(m, W)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == g {
		e = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = g
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = g
		goto a
	}
	Fn2323(m, k)
	a = m.M
	e = g
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	n = V
	goto n
l:
	t = 20
	goto m
o:
	u = h << 1
	f = u + 16
	if -1 < f {
		goto p
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Z, 16883995)
	a = m.M
	d = Y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = int32(uint32(l)>>2) & 7
	A = 8
	B = b + A
	C = 16
	D = d + C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + ad
	o = b + C
	if l5&1 == 0 {
		goto j
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E <= ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l0, z, n, B, E, o, af-ag, l5)
	a = m.M
	if p == 0 {
		goto c
	}
	ai = Fn7140(m, l0, l1, b+4, l4, p)
	a = m.M
	if ai != 0 {
		goto b
	}
	if p != -2 {
		goto q
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ao == 0 {
		goto f
	}
	if uint32(l5) < 2 {
		goto f
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l0, o, ap-aq)
	a = m.M
	if H == 0 {
		goto f
	}
	as = Fn7140(m, l0, l1, b+4, l4, H)
	a = m.M
	if as == 0 {
		goto r
	}
	goto b
p:
	if f == 0 {
		d = 19690960
		goto e
	}
	if !(uint32(f) < 2147483631) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, ab, 16905618)
		a = m.M
		d = aa
		goto e
	}
	c = Fn2589(m, u+33)
	a = m.M
	if c == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = v + 1
t:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f+16))) = uint8(ac)
	x = c
u:
	y = x
v:
	d = y
	goto e
s:
	w = Fn4493(m)
	a = m.M
	if w != 0 {
		x = w
		goto u
	}
	y = 0
	goto v
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F <= aj {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l0, z, n, B, F, o, ak-al, l5)
	a = m.M
	switch G + 2 {
	case 0, 2:
		goto c
	default:
	}
	an = Fn7140(m, l0, l1, b+4, l4, G)
	a = m.M
	if an == 0 {
		goto j
	}
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = at - I + -16
	au = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if J == au {
		goto w
	}
	q = b + 28
	K = Fn816(m, q, J)
	a = m.M
	if -1 < K {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	if K == -1 {
		goto b
	}
w:
	if l3 == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
x:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = aw
	goto a
}
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b1, c, v, ag, w, ah, ai, b2, b3, b4, aj, ak, F, al, am, an int32
	var ao, ap, b5, b6, b7, b8, aq, G, ar, H, as, at, b9, I, au, av int32
	var f, aw, ca, cb, ax, cc, ay, o, az, x, aA, aB, cd, ce, cf, aC int32
	var J, aD, aE, aF, aG, aH, aI, cg, aJ, aK, aL, aM, ch, aN, y, aO int32
	var aP, K, aQ, L, ci, cj, aR, ck, aS, aT, aU, cl, aV, aW, cm, N int32
	var cn, aX, O, P, aY, z, co, cp, cq, cr, Q, aZ, cs, R, ct, a0 int32
	var S, cu, cv, p, a1, a2, cw, cx, cy, a3, a4, T, cz, cA, q, a5 int32
	var a6, cB, cC, cD, a7, U, cE, r, a8, a9, cF, cG, cH, ba, bb, A int32
	var s, bc, bd, j, V, be, cI, cJ, t, W, cK, cL, k, cM, cN, X int32
	var cO, bf, cP, cQ, cR, g, d, bg, bh, bi, cS, cT, cU, l, cV, bj int32
	var cW, cX, cY, cZ, c0, bk, bl, bm, e, h, c1, bn, bo, bp, Y, bq int32
	var br, Z, c2, c3, bs, c4, bt, bu, bv, c5, bw, bx, c6, by, bz, c7 int32
	var u, c8, c9, da, B, db, bA, bB, bC, bD, dc, aa, ab, bE, dd, C int32
	var bF, bG, de, bH, n, df, bI, dg, bJ, dh, bK, bL, ac, bM, D, ad int32
	var bN, di, bO, E, bP, bQ, dj, dk, i, bR, bS, bT, ae, bU, bV, bW int32
	var af, bX, bY, bZ, b0, b int32
	_, _, _, _, _, _, _, _, _, _ = b3, ce, ci, cq, cy, cD, cH, cR, c2, dk
	b1 = m.G0
	c = b1 - 48
	m.G0 = c
	if 0 < l4 {
		aq = l4
		G = 16912240
		goto k
	}
	switch l4 + 3 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, b7, 16838346)
	a = m.M
	b = -1
a:
	m.G0 = c + 48
	return b
k:
	if l3 != 3 {
		goto d
	}
	ar = 19725916
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	as = int32(uint32(H)>>2) & 7
	if H&32 == 0 {
		goto C
	}
	if H&64 != 0 {
		goto D
	}
	at = 28
E:
	I = ar + at
F:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	av = 12
	f = l2 + av
	aw = l2 + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = l0 + av
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l0, as, I, c+44, 1, f, ca-cb, au)
	a = m.M
	if ay != -1 {
		aK = ay
		goto l
	}
	o = l2 + 24
G:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(az+8)))
	aA = 1
	aB = x>>(uint(aA)%32) | x>>31 | aA
	if x <= aB^2147483647 {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = Fn1228(m, cd)
	a = m.M
m:
	b = -1
	goto a
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aq = b8
	G = 16912267
	goto k
z:
	b6 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, b6, 16838483)
	a = m.M
	b = -1
	goto a
B:
	v = l2 + 24
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	ah = 1
	ai = w>>(uint(ah)%32) | w>>31 | ah
	if !(w <= ai^2147483647) {
		b2 = *(*int32)(unsafe.Add(a, _consts[0]))
		b3 = Fn1228(m, b2)
		a = m.M
		b = -1
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aj = -1
	ak = Fn816(m, v, ai+w)
	a = m.M
	if aj < ak {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	if am != 0 {
		goto e
	}
	Fn2323(m, F)
	a = m.M
e:
	if ak == -1 {
		b = aj
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ao = 16
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ap + (b4 - ag + -16)
	b5 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	*(*int32)(unsafe.Add(a, uint32(l2+ao))) = ap + b5
	b = 0
	goto a
d:
	aX = l2 + 4
	O = *(*int32)(unsafe.Add(a, uint32(aX)))
	P = O + aq
	if l3&-2 != 2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	b = 0
	goto a
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[134]))
	I = b9
	goto F
D:
	at = 20
	goto E
l:
	aL = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, _consts[135])) = aM
	if aM != 0 {
		goto n
	}
	Fn2323(m, ar)
	a = m.M
n:
	if aK == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if 0 < ch-aN {
		N = aN
		goto J
	}
	y = 1
	aO = l2 + 24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	K = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	aQ = K >> (uint(y) % 32)
	if y < aQ {
		goto K
	}
	L = y
L:
	if K <= L^2147483647 {
		goto M
	}
	ci = Fn4493(m)
	a = m.M
	aW = -1
N:
	if aW == -1 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	N = cm
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	cn = 63
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cn)
	goto d
O:
	aK = aJ
	goto l
H:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = Fn816(m, o, aB+x)
	a = m.M
	if -1 < aC {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	if aE != 0 {
		goto f
	}
	Fn2323(m, J)
	a = m.M
f:
	if aC == -1 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = aF + 16
	aH = cf - az + -16
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + aH
	aI = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = aG + aI
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	aJ = m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l0, as, I, c+44, 1, f, aI-aH, 0)
	a = m.M
	if aJ == -1 {
		goto G
	}
	goto O
M:
	cj = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aR = -1
	ck = Fn817(m, aO, L+K)
	a = m.M
	if ck == aR {
		aV = aR
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	aT = 16
	aU = aS + aT
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = aU + (cj - aP + -16)
	cl = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	*(*int32)(unsafe.Add(a, uint32(l2+aT))) = aU + cl
	aV = 0
P:
	aW = aV
	goto N
K:
	L = aQ | y
	goto L
I:
	aY = l2 + 20
	z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if z != 0 {
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[136]))
	Q = 16
	aZ = c + Q
	cs = m.G0
	R = cs - Q
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn910(m, ct, cr, 16811062, aZ)
	a = m.M
	m.G0 = R + Q
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0
	if a0 == 0 {
		b = -1
		goto a
	}
R:
	V = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if l3 != 1 {
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if cI&64 == 0 {
		goto T
	}
	Fn4462(m, be, V)
	a = m.M
U:
	b = -1
	goto a
Q:
	S = -1
	cu = 0
	cv = m.G0
	p = cv - 16
	m.G0 = p
	a1 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	a2 = *(*int32)(unsafe.Add(a, _consts[137]))
	if a1 == a2 {
		goto o
	}
	cw = Fn2866(m, a1, a2)
	a = m.M
	if cw != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	cy = Fn4454(m, cx, 16954339, p)
	a = m.M
	a3 = -1
V:
	m.G0 = p + 16
	if a3 != 0 {
		b = S
		goto a
	}
	a4 = l2 + 20
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	cz = 0
	cA = m.G0
	q = cA - 16
	m.G0 = q
	a5 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	a6 = *(*int32)(unsafe.Add(a, _consts[137]))
	if a5 == a6 {
		goto p
	}
	cB = Fn2866(m, a5, a6)
	a = m.M
	if cB != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	cD = Fn4454(m, cC, 16954339, q)
	a = m.M
	a7 = -1
W:
	m.G0 = q + 16
	if a7 != 0 {
		b = S
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	cE = m.G0
	r = cE - 16
	m.G0 = r
	a8 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	a9 = *(*int32)(unsafe.Add(a, _consts[137]))
	if a8 == a9 {
		goto q
	}
	cF = Fn2866(m, a8, a9)
	a = m.M
	if cF != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = U
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	cH = Fn4454(m, cG, 16954339, r)
	a = m.M
	j = -1
b:
	m.G0 = r + 16
	if j != 0 {
		b = S
		goto a
	}
	goto R
o:
	*(*int32)(unsafe.Add(a, uint32(z+44))) = O
	a3 = cu
	goto V
p:
	*(*int32)(unsafe.Add(a, uint32(T+48))) = P
	a7 = cz
	goto W
q:
	ba = Fn3310(m, G)
	a = m.M
	if ba == 0 {
		j = -1
		goto b
	}
	bb = U + 52
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	s = 0
	if A == s {
		j = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		j = s
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		j = s
		goto b
	}
	Fn2323(m, A)
	a = m.M
	j = s
	goto b
S:
	t = -1
	W = Fn3380(m, l3, 0)
	a = m.M
	if W == 0 {
		b = t
		goto a
	}
	cK = 0
	cL = m.G0
	k = cL - 16
	m.G0 = k
	cM = *(*int32)(unsafe.Add(a, _consts[8]))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[138])))
	if W != 0 {
		goto X
	}
	X = 16795051
Y:
	cO = Fn2030(m, cN, X, k+12)
	a = m.M
	if cO < 0 {
		g = cK
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bf != 0 {
		g = bf
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[139]))
	cR = Fn4454(m, cQ, 17023042, k)
	a = m.M
	g = cP
r:
	m.G0 = k + 16
	if g == 0 {
		b = t
		goto a
	}
	d = Fn903(m, g, V)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto s
	}
	Fn2323(m, g)
	a = m.M
s:
	if d == 0 {
		b = t
		goto a
	}
	bi = 4
	cS = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+87))))
	if cT&bi == 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cU != 2 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(cV+84)))
	if bj&402653184 == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+87))))
	if cY&1 != 0 {
		goto Z
	}
g:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c0, 16901226)
	a = m.M
	i = cZ
h:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto t
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	if i == 0 {
		b = t
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		b = t
		goto a
	}
	ae = -1
	bU = bT + ae
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		bZ = ae
		b0 = i
		goto u
	}
	b = ae
	goto a
T:
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cJ, 16912834)
	a = m.M
	goto U
X:
	X = W
	goto Y
u:
	Fn2323(m, b0)
	a = m.M
	b = bZ
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = D
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto v
	}
	Fn2323(m, d)
	a = m.M
v:
	af = 0
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		b = af
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		b = af
		goto a
	}
	bZ = af
	b0 = e
	goto u
Z:
	if bj&268435456 == 0 {
		goto ab
	}
	bk = 1
	bl = Fn7137(m, l0, l1, l, c+44, bk, bk)
	a = m.M
	if bl != 0 {
		e = bl
		goto i
	}
	i = 0
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if h < 1 {
		goto ac
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if h <= c1-bn {
		by = bn
		goto ad
	}
	bo = l2 + 24
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Y = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	bq = 1
	br = Y >> (uint(bq) % 32)
	if h < br {
		goto ae
	}
	Z = h
af:
	if Y <= Z^2147483647 {
		goto ag
	}
	c2 = Fn4493(m)
	a = m.M
	bx = -1
ah:
	if bx == -1 {
		i = e
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	by = c6
ad:
	if h == 0 {
		goto ai
	}
	base.MemoryCopy(m, by, e+16, h)
ai:
	bz = l2 + 12
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c7 + h
ac:
	u = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if u != 0 {
		goto aj
	}
	Fn4503(m, 16937622, 714)
	a = m.M
w:
	bH = -1
ak:
	n = bH
x:
	if n < 0 {
		goto al
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bM = df
	D = n
am:
	if D <= bM {
		goto aa
	}
	ad = D
y:
	bN = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = di + 88
	E = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	if E == bN {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto j
	}
	Fn2323(m, E)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	dj = *(*int32)(unsafe.Add(a, _consts[130]))
	dk = Fn4454(m, dj, 16821597, c)
	a = m.M
	i = e
	goto h
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		e = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + 1
	e = l
	goto i
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bs = -1
	c4 = Fn817(m, bo, Z+Y)
	a = m.M
	if c4 == bs {
		bw = bs
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	bu = 16
	bv = bt + bu
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = bv + (c3 - bp + -16)
	c5 = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	*(*int32)(unsafe.Add(a, uint32(l2+bu))) = bv + c5
	bw = 0
an:
	bx = bw
	goto ah
ae:
	Z = br | bq
	goto af
al:
	bI = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dg+88)))
	if bJ == bI {
		bK = bI
		goto ao
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	bK = dh
ao:
	if bK != 0 {
		ad = n
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ac = bL + n
	if ac < 0 {
		ad = ac
		goto y
	}
	bM = bL
	D = ac
	goto am
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&1 == 0 {
		da = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, da, 16928100)
		a = m.M
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if !(15 < uint32(B)) {
		db = *(*int32)(unsafe.Add(a, uint32(u+12)))
		n = db * (1 - B&3)
		goto x
	}
	bA = 3
	bB = int32(uint32(B) >> (uint(bA) % 32))
	bC = B & bA
	bD = bB<<2 + u
	dc = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	aa = dc
	ab = bD + 4
	bE = bB + -1
ap:
	if 3 < uint32(aa) {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = dd | aa<<30
	bF = bE + -1
	if 0 < bF {
		aa = C
		ab = ab + -4
		bE = bF
		goto ap
	}
	if C < 0 {
		goto aq
	}
	n = C * (1 - bC)
	goto x
c:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, de, 16800745)
	a = m.M
	goto w
aq:
	if uint32(bC) < 2 {
		goto c
	}
	bG = -2147483648
	if C == bG {
		bH = bG
		goto ak
	}
	goto c
	goto c
}
func Fn7884(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, dO, gQ, gR, e, gS, aS, aT, gT, gU, dP, s, dQ, dR, dS, dT int32
	var dU, b9, dV, gV, dW, gW, d, c, gX, dX, dY, gY, gZ, dZ, g0, f int32
	var l, d0, d1, ca, g1, g2, g3, d2, d3, g4, cb, cc, g5, g6, g7, d4 int32
	var d5, g8, cd, d6, d7, d8, d9, ea, eb, g9, ha, ec, hb, g, n, ed int32
	var ee, ef, eg, eh, ei, ce, hc, hd, he, ej, ek, hf, cf, cg, hg, hh int32
	var hi, el, em, hj, ch, en, eo, ep, eq, er, es, hk, hl, et, hm, h int32
	var o, eu, ev, ew, ex, ey, ez, ci, hn, ho, hp, eA, eB, hq, cj, ck int32
	var hr, hs, ht, eC, eD, hu, cl, eE, eF, eG, eH, eI, eJ, hv, hw, eK int32
	var hx, i, p, eL, eM, eN, eO, eP, eQ, cm, hy, hz, hA, eR, eS, hB int32
	var cn, co, hC, hD, hE, eT, eU, hF, cp, eV, eW, eX, eY, eZ, e0, hG int32
	var hH, e1, hI, j, q, e2, e3, e4, e5, e6, e7, cq, hJ, hK, hL, e8 int32
	var e9, hM, cr, cs, hN, hO, hP, fa, fb, hQ, ct, fc, fd, fe, ff, fg int32
	var fh, hR, hS, fi, hT, k, r, fj, fk, fl, fm, cu, hU, hV, hW, fn int32
	var fo, hX, cv, cw, hY, hZ, h0, fp, fq, h1, cx, fr, fs, ft, fu, t int32
	var aU, h2, h3, fv, cy, u, aV, h4, h5, fw, cz, v, aW, h6, h7, fx int32
	var cA, w, aX, h8, h9, fy, cB, x, aY, ia, ib, fz, cC, y, aZ, ic int32
	var id, fA, cD, z, a0, ie, ig, fB, cE, A, a1, ih, ii, fC, cF, B int32
	var a2, ij, ik, fD, cG, C, a3, il, im, fE, cH, D, a4, in, io, fF int32
	var cI, E, a5, ip, iq, fG, cJ, F, a6, ir, is, fH, cK, G, a7, it int32
	var iu, fI, cL, H, a8, iv, iw, fJ, cM, I, a9, ix, iy, fK, cN, J int32
	var ba, iz, iA, fL, cO, K, bb, iB, iC, fM, cP, L, bc, iD, iE, fN int32
	var cQ, N, bd, iF, iG, fO, cR, O, be, iH, iI, fP, cS, P, bf, iJ int32
	var iK, fQ, cT, Q, bg, iL, iM, fR, cU, R, bh, iN, iO, fS, cV, S int32
	var bi, iP, iQ, fT, cW, T, bj, iR, iS, fU, cX, U, bk, iT, iU, fV int32
	var cY, V, bl, iV, iW, fW, cZ, W, bm, iX, iY, fX, c0, X, bn, iZ int32
	var i0, fY, c1, Y, bo, i1, i2, fZ, c2, Z, bp, i3, i4, f0, c3, aa int32
	var bq, i5, i6, f1, c4, ab, br, i7, i8, f2, c5, ac, bs, i9, ja, f3 int32
	var c6, ad, bt, jb, jc, f4, c7, ae, bu, jd, je, f5, c8, af, bv, jf int32
	var jg, f6, c9, ag, bw, jh, ji, f7, da, ah, bx, jj, jk, f8, db, ai int32
	var by, jl, jm, f9, dc, aj, bz, jn, jo, ga, dd, ak, bA, jp, jq, gb int32
	var de, al, bB, jr, js, gc, df, am, bC, jt, ju, gd, dg, an, bD, jv int32
	var jw, ge, dh, ao, bE, jx, jy, gf, di, ap, bF, jz, jA, gg, dj, aq int32
	var bG, jB, jC, gh, dk, ar, bH, jD, jE, gi, dl, as, bI, jF, jG, gj int32
	var dm, at, bJ, jH, jI, gk, dn, au, bK, jJ, jK, gl, do, av, bL, jL int32
	var jM, gm, dp, aw, bM, jN, jO, gn, dq, ax, bN, jP, jQ, gp, dr, ay int32
	var bO, jR, jS, gq, ds, az, bP, jT, jU, gr, dt, aA, bQ, jV, jW, gs int32
	var du, aB, bR, jX, jY, gt, dv, aC, bS, jZ, j0, gu, dw, aD, bT, j1 int32
	var j2, gv, dx, aE, bU, j3, j4, gw, dy, aF, bV, j5, j6, gx, dz, aG int32
	var bW, j7, j8, gy, dA, aH, bX, j9, ka, gz, dB, aI, bY, kb, kc, gA int32
	var dC, aJ, bZ, kd, ke, gB, dD, aK, b0, kf, kg, gC, dE, aL, b1, kh int32
	var ki, gD, dF, aM, b2, kj, kk, gE, dG, aN, b3, kl, km, gF, dH, aO int32
	var b4, kn, ko, gG, dI, aP, b5, kp, kq, gH, dJ, aQ, b6, kr, ks, gI int32
	var dK, aR, b7, kt, ku, gJ, dL, gK, gL, b8, gM, gN, b, gO, gP, dM int32
	dN = -1
	dO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dO == 19619052 {
		goto b
	}
	gQ = Fn2866(m, dO, 19619052)
	a = m.M
	if gQ != 0 {
		goto b
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	e = 0
bh:
	if e == 0 {
		dM = dN
		goto c
	}
	gS = 0
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	if aT == gS {
		goto bi
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48]))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[49]))) = gU + -1
	Fn2386(m, aT)
	a = m.M
	s = aT
bj:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[8]))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+3836)))
	dT = dS + 4
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	b9 = s + -8
	*(*int32)(unsafe.Add(a, uint32(dU))) = b9
	dV = s + -4
	gV = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU | gV&3
	*(*int32)(unsafe.Add(a, uint32(s+28))) = dQ
	*(*int32)(unsafe.Add(a, uint32(s+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(s+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = dQ
	dW = dR + 3824
	gW = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = gW + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = dS
	*(*int32)(unsafe.Add(a, uint32(dT))) = b9
	d = s
bk:
	if d == 0 {
		dM = dN
		goto c
	}
	c = -1
	gX = Fn2031(m, e, 16910724, d)
	a = m.M
	if gX < 0 {
		b = c
		goto a
	}
	dX = 16946256
	dY = Fn9540(m, dX)
	a = m.M
	if -1 < dY {
		goto bl
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, gZ, 16876201)
	a = m.M
	f = gY
bm:
	if f == 0 {
		b = c
		goto a
	}
	l = Fn1784(m, 43)
	a = m.M
	if l != 0 {
		goto bn
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	b = c
a:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto e
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	dM = b
c:
	return dM
b:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = gR
	goto bh
bi:
	dP = Fn4588(m, 19611248)
	a = m.M
	if dP != 0 {
		s = dP
		goto bj
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto bk
bl:
	dZ = 0
	g0 = Fn3308(m, dX, dY, 1, dZ, dZ)
	a = m.M
	f = g0
	goto bm
bn:
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if g1&32 != 0 {
		goto bo
	}
	if ca == 19614240 {
		goto bp
	}
	g2 = Fn2866(m, ca, 19614240)
	a = m.M
	if g2 == 0 {
		goto bq
	}
bp:
	g3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, g3, 16789825)
	a = m.M
	cb = -1
f:
	if cb < 0 {
		goto br
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cc+87))))
	if g5&32 != 0 {
		goto bs
	}
	if cc == 19614240 {
		goto bt
	}
	g6 = Fn2866(m, cc, 19614240)
	a = m.M
	if g6 == 0 {
		goto bu
	}
bt:
	g7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, g7, 16789825)
	a = m.M
	cd = -1
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	if cd < 0 {
		b = c
		goto a
	}
	ea = 16967601
	eb = Fn9540(m, ea)
	a = m.M
	if -1 < eb {
		goto bv
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ha, 16876201)
	a = m.M
	g = g9
bw:
	if g == 0 {
		b = c
		goto a
	}
	n = Fn1784(m, 23)
	a = m.M
	if n != 0 {
		goto bx
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	b = c
	goto a
bx:
	ce = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ce+87))))
	if hc&32 != 0 {
		goto by
	}
	if ce == 19614240 {
		goto bz
	}
	hd = Fn2866(m, ce, 19614240)
	a = m.M
	if hd == 0 {
		goto bA
	}
bz:
	he = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, he, 16789825)
	a = m.M
	cf = -1
k:
	if cf < 0 {
		goto bB
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(cg+87))))
	if hg&32 != 0 {
		goto bC
	}
	if cg == 19614240 {
		goto bD
	}
	hh = Fn2866(m, cg, 19614240)
	a = m.M
	if hh == 0 {
		goto bE
	}
bD:
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hi, 16789825)
	a = m.M
	ch = -1
l:
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	if eo != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	ep = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eq
	if eq != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	if ch < 0 {
		b = c
		goto a
	}
	er = 16967848
	es = Fn9540(m, er)
	a = m.M
	if -1 < es {
		goto bF
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hl, 16876201)
	a = m.M
	h = hk
bG:
	if h == 0 {
		b = c
		goto a
	}
	o = Fn1784(m, 49)
	a = m.M
	if o != 0 {
		goto bH
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eu {
		goto o
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	if ev != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	b = c
	goto a
br:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto q
	}
	Fn2323(m, l)
	a = m.M
q:
	b = c
	goto a
bo:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d3 + 1
bJ:
	g4 = Fn1946(m, e, f, l)
	a = m.M
	cb = g4
	goto f
bq:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cb = -1
	goto f
bs:
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d4 + 1
bK:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d5 + 1
bL:
	g8 = Fn1946(m, d, l, f)
	a = m.M
	cd = g8
	goto g
bu:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cd = -1
	goto g
bv:
	ec = 0
	hb = Fn3308(m, ea, eb, 1, ec, ec)
	a = m.M
	g = hb
	goto bw
bH:
	ci = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if hn&32 != 0 {
		goto bM
	}
	if ci == 19614240 {
		goto bN
	}
	ho = Fn2866(m, ci, 19614240)
	a = m.M
	if ho == 0 {
		goto bO
	}
bN:
	hp = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hp, 16789825)
	a = m.M
	cj = -1
r:
	if cj < 0 {
		goto bP
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if hr&32 != 0 {
		goto bQ
	}
	if ck == 19614240 {
		goto bR
	}
	hs = Fn2866(m, ck, 19614240)
	a = m.M
	if hs == 0 {
		goto bS
	}
bR:
	ht = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ht, 16789825)
	a = m.M
	cl = -1
s:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto t
	}
	Fn2323(m, h)
	a = m.M
t:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto u
	}
	Fn2323(m, o)
	a = m.M
u:
	if cl < 0 {
		b = c
		goto a
	}
	eI = 16954951
	eJ = Fn9540(m, eI)
	a = m.M
	if -1 < eJ {
		goto bT
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hw, 16876201)
	a = m.M
	i = hv
bU:
	if i == 0 {
		b = c
		goto a
	}
	p = Fn1784(m, 52)
	a = m.M
	if p != 0 {
		goto bV
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto v
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eM
	if eM != 0 {
		goto v
	}
	Fn2323(m, i)
	a = m.M
v:
	b = c
	goto a
bB:
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto w
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto w
	}
	Fn2323(m, g)
	a = m.M
w:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ez
	if ez != 0 {
		goto x
	}
	Fn2323(m, n)
	a = m.M
x:
	b = c
	goto a
by:
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ej + 1
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ek + 1
bX:
	hf = Fn1946(m, e, g, n)
	a = m.M
	cf = hf
	goto k
bA:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cf = -1
	goto k
bC:
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = el + 1
bY:
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < em {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = em + 1
bZ:
	hj = Fn1946(m, d, n, g)
	a = m.M
	ch = hj
	goto l
bE:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ch = -1
	goto l
bF:
	et = 0
	hm = Fn3308(m, er, es, 1, et, et)
	a = m.M
	h = hm
	goto bG
bV:
	cm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cm+87))))
	if hy&32 != 0 {
		goto b0
	}
	if cm == 19614240 {
		goto b1
	}
	hz = Fn2866(m, cm, 19614240)
	a = m.M
	if hz == 0 {
		goto b2
	}
b1:
	hA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hA, 16789825)
	a = m.M
	cn = -1
y:
	if cn < 0 {
		goto b3
	}
	co = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if hC&32 != 0 {
		goto b4
	}
	if co == 19614240 {
		goto b5
	}
	hD = Fn2866(m, co, 19614240)
	a = m.M
	if hD == 0 {
		goto b6
	}
b5:
	hE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hE, 16789825)
	a = m.M
	cp = -1
z:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto A
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto A
	}
	Fn2323(m, i)
	a = m.M
A:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto B
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto B
	}
	Fn2323(m, p)
	a = m.M
B:
	if cp < 0 {
		b = c
		goto a
	}
	eZ = 16970503
	e0 = Fn9540(m, eZ)
	a = m.M
	if -1 < e0 {
		goto b7
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hH, 16876201)
	a = m.M
	j = hG
b8:
	if j == 0 {
		b = c
		goto a
	}
	q = Fn1784(m, 64)
	a = m.M
	if q != 0 {
		goto b9
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		goto C
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e3
	if e3 != 0 {
		goto C
	}
	Fn2323(m, j)
	a = m.M
C:
	b = c
	goto a
bP:
	eN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eO
	if eO != 0 {
		goto D
	}
	Fn2323(m, h)
	a = m.M
D:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto E
	}
	Fn2323(m, o)
	a = m.M
E:
	b = c
	goto a
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eA + 1
ca:
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eB + 1
cb:
	hq = Fn1946(m, e, h, o)
	a = m.M
	cj = hq
	goto r
bO:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cj = -1
	goto r
bQ:
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eC + 1
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
cd:
	hu = Fn1946(m, d, o, h)
	a = m.M
	cl = hu
	goto s
bS:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cl = -1
	goto s
bT:
	eK = 0
	hx = Fn3308(m, eI, eJ, 1, eK, eK)
	a = m.M
	i = hx
	goto bU
b9:
	cq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if hJ&32 != 0 {
		goto ce
	}
	if cq == 19614240 {
		goto cf
	}
	hK = Fn2866(m, cq, 19614240)
	a = m.M
	if hK == 0 {
		goto cg
	}
cf:
	hL = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hL, 16789825)
	a = m.M
	cr = -1
F:
	if cr < 0 {
		goto ch
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(cs+87))))
	if hN&32 != 0 {
		goto ci
	}
	if cs == 19614240 {
		goto cj
	}
	hO = Fn2866(m, cs, 19614240)
	a = m.M
	if hO == 0 {
		goto ck
	}
cj:
	hP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hP, 16789825)
	a = m.M
	ct = -1
G:
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto H
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fd
	if fd != 0 {
		goto H
	}
	Fn2323(m, j)
	a = m.M
H:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto I
	}
	Fn2323(m, q)
	a = m.M
I:
	if ct < 0 {
		b = c
		goto a
	}
	fg = 16965954
	fh = Fn9540(m, fg)
	a = m.M
	if -1 < fh {
		goto cl
	}
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hS, 16876201)
	a = m.M
	k = hR
cm:
	if k == 0 {
		b = c
		goto a
	}
	r = Fn1784(m, 28)
	a = m.M
	if r != 0 {
		goto cn
	}
	b8 = k
co:
	gM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gM {
		goto J
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gN
	if gN != 0 {
		goto J
	}
	Fn2323(m, b8)
	a = m.M
J:
	b = c
	goto a
b3:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto K
	}
	Fn2323(m, i)
	a = m.M
K:
	e6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e6 {
		goto L
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e7
	if e7 != 0 {
		goto L
	}
	Fn2323(m, p)
	a = m.M
L:
	b = c
	goto a
b0:
	eR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eR {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eR + 1
cp:
	eS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eS {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eS + 1
cq:
	hB = Fn1946(m, e, i, p)
	a = m.M
	cn = hB
	goto y
b2:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cn = -1
	goto y
b4:
	eT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eT {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eT + 1
cr:
	eU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eU {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eU + 1
cs:
	hF = Fn1946(m, d, p, i)
	a = m.M
	cp = hF
	goto z
b6:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cp = -1
	goto z
b7:
	e1 = 0
	hI = Fn3308(m, eZ, e0, 1, e1, e1)
	a = m.M
	j = hI
	goto b8
cn:
	cu = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if hU&32 != 0 {
		goto ct
	}
	if cu == 19614240 {
		goto cu
	}
	hV = Fn2866(m, cu, 19614240)
	a = m.M
	if hV == 0 {
		goto cv
	}
cu:
	hW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hW, 16789825)
	a = m.M
	cv = -1
M:
	if cv < 0 {
		goto cw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cw+87))))
	if hY&32 != 0 {
		goto cx
	}
	if cw == 19614240 {
		goto cy
	}
	hZ = Fn2866(m, cw, 19614240)
	a = m.M
	if hZ == 0 {
		goto cz
	}
cy:
	h0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, h0, 16789825)
	a = m.M
	cx = -1
N:
	fr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fr {
		goto O
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fs
	if fs != 0 {
		goto O
	}
	Fn2323(m, k)
	a = m.M
O:
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		goto P
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		goto P
	}
	Fn2323(m, r)
	a = m.M
P:
	if cx < 0 {
		b = c
		goto a
	}
	t = Fn3310(m, 16946046)
	a = m.M
	if t != 0 {
		goto cA
	}
	cy = -1
Q:
	if cy < 0 {
		b = c
		goto a
	}
	u = Fn3310(m, 16957214)
	a = m.M
	if u != 0 {
		goto cB
	}
	cz = -1
R:
	if cz < 0 {
		b = c
		goto a
	}
	v = Fn3310(m, 16944485)
	a = m.M
	if v != 0 {
		goto cC
	}
	cA = -1
S:
	if cA < 0 {
		b = c
		goto a
	}
	w = Fn3310(m, 16956302)
	a = m.M
	if w != 0 {
		goto cD
	}
	cB = -1
T:
	if cB < 0 {
		b = c
		goto a
	}
	x = Fn3310(m, 16963229)
	a = m.M
	if x != 0 {
		goto cE
	}
	cC = -1
U:
	if cC < 0 {
		b = c
		goto a
	}
	y = Fn3310(m, 16972765)
	a = m.M
	if y != 0 {
		goto cF
	}
	cD = -1
V:
	if cD < 0 {
		b = c
		goto a
	}
	z = Fn3310(m, 16962786)
	a = m.M
	if z != 0 {
		goto cG
	}
	cE = -1
W:
	if cE < 0 {
		b = c
		goto a
	}
	A = Fn3310(m, 16946250)
	a = m.M
	if A != 0 {
		goto cH
	}
	cF = -1
X:
	if cF < 0 {
		b = c
		goto a
	}
	B = Fn3310(m, 16968418)
	a = m.M
	if B != 0 {
		goto cI
	}
	cG = -1
Y:
	if cG < 0 {
		b = c
		goto a
	}
	C = Fn3310(m, 16967570)
	a = m.M
	if C != 0 {
		goto cJ
	}
	cH = -1
Z:
	if cH < 0 {
		b = c
		goto a
	}
	D = Fn3310(m, 16969526)
	a = m.M
	if D != 0 {
		goto cK
	}
	cI = -1
aa:
	if cI < 0 {
		b = c
		goto a
	}
	E = Fn3310(m, 16947838)
	a = m.M
	if E != 0 {
		goto cL
	}
	cJ = -1
ab:
	if cJ < 0 {
		b = c
		goto a
	}
	F = Fn3310(m, 16948040)
	a = m.M
	if F != 0 {
		goto cM
	}
	cK = -1
ac:
	if cK < 0 {
		b = c
		goto a
	}
	G = Fn3310(m, 16944545)
	a = m.M
	if G != 0 {
		goto cN
	}
	cL = -1
ad:
	if cL < 0 {
		b = c
		goto a
	}
	H = Fn3310(m, 16966799)
	a = m.M
	if H != 0 {
		goto cO
	}
	cM = -1
ae:
	if cM < 0 {
		b = c
		goto a
	}
	I = Fn3310(m, 16964241)
	a = m.M
	if I != 0 {
		goto cP
	}
	cN = -1
af:
	if cN < 0 {
		b = c
		goto a
	}
	J = Fn3310(m, 16963730)
	a = m.M
	if J != 0 {
		goto cQ
	}
	cO = -1
ag:
	if cO < 0 {
		b = c
		goto a
	}
	K = Fn3310(m, 16969095)
	a = m.M
	if K != 0 {
		goto cR
	}
	cP = -1
ah:
	if cP < 0 {
		b = c
		goto a
	}
	L = Fn3310(m, 16962809)
	a = m.M
	if L != 0 {
		goto cS
	}
	cQ = -1
ai:
	if cQ < 0 {
		b = c
		goto a
	}
	N = Fn3310(m, 16963494)
	a = m.M
	if N != 0 {
		goto cT
	}
	cR = -1
aj:
	if cR < 0 {
		b = c
		goto a
	}
	O = Fn3310(m, 16970446)
	a = m.M
	if O != 0 {
		goto cU
	}
	cS = -1
ak:
	if cS < 0 {
		b = c
		goto a
	}
	P = Fn3310(m, 16973938)
	a = m.M
	if P != 0 {
		goto cV
	}
	cT = -1
al:
	if cT < 0 {
		b = c
		goto a
	}
	Q = Fn3310(m, 16974214)
	a = m.M
	if Q != 0 {
		goto cW
	}
	cU = -1
am:
	if cU < 0 {
		b = c
		goto a
	}
	R = Fn3310(m, 16944927)
	a = m.M
	if R != 0 {
		goto cX
	}
	cV = -1
an:
	if cV < 0 {
		b = c
		goto a
	}
	S = Fn3310(m, 16963740)
	a = m.M
	if S != 0 {
		goto cY
	}
	cW = -1
ao:
	if cW < 0 {
		b = c
		goto a
	}
	T = Fn3310(m, 16956602)
	a = m.M
	if T != 0 {
		goto cZ
	}
	cX = -1
ap:
	if cX < 0 {
		b = c
		goto a
	}
	U = Fn3310(m, 16962448)
	a = m.M
	if U != 0 {
		goto c0
	}
	cY = -1
aq:
	if cY < 0 {
		b = c
		goto a
	}
	V = Fn3310(m, 16957539)
	a = m.M
	if V != 0 {
		goto c1
	}
	cZ = -1
ar:
	if cZ < 0 {
		b = c
		goto a
	}
	W = Fn3310(m, 16964773)
	a = m.M
	if W != 0 {
		goto c2
	}
	c0 = -1
as:
	if c0 < 0 {
		b = c
		goto a
	}
	X = Fn3310(m, 16964826)
	a = m.M
	if X != 0 {
		goto c3
	}
	c1 = -1
at:
	if c1 < 0 {
		b = c
		goto a
	}
	Y = Fn3310(m, 16973187)
	a = m.M
	if Y != 0 {
		goto c4
	}
	c2 = -1
au:
	if c2 < 0 {
		b = c
		goto a
	}
	Z = Fn3310(m, 16957555)
	a = m.M
	if Z != 0 {
		goto c5
	}
	c3 = -1
av:
	if c3 < 0 {
		b = c
		goto a
	}
	aa = Fn3310(m, 16947822)
	a = m.M
	if aa != 0 {
		goto c6
	}
	c4 = -1
aw:
	if c4 < 0 {
		b = c
		goto a
	}
	ab = Fn3310(m, 16956310)
	a = m.M
	if ab != 0 {
		goto c7
	}
	c5 = -1
ax:
	if c5 < 0 {
		b = c
		goto a
	}
	ac = Fn3310(m, 16965798)
	a = m.M
	if ac != 0 {
		goto c8
	}
	c6 = -1
ay:
	if c6 < 0 {
		b = c
		goto a
	}
	ad = Fn3310(m, 16964779)
	a = m.M
	if ad != 0 {
		goto c9
	}
	c7 = -1
az:
	if c7 < 0 {
		b = c
		goto a
	}
	ae = Fn3310(m, 16967855)
	a = m.M
	if ae != 0 {
		goto da
	}
	c8 = -1
aA:
	if c8 < 0 {
		b = c
		goto a
	}
	af = Fn3310(m, 16971244)
	a = m.M
	if af != 0 {
		goto db
	}
	c9 = -1
aB:
	if c9 < 0 {
		b = c
		goto a
	}
	ag = Fn3310(m, 16970488)
	a = m.M
	if ag != 0 {
		goto dc
	}
	da = -1
aC:
	if da < 0 {
		b = c
		goto a
	}
	ah = Fn3310(m, 16966591)
	a = m.M
	if ah != 0 {
		goto dd
	}
	db = -1
aD:
	if db < 0 {
		b = c
		goto a
	}
	ai = Fn3310(m, 16949319)
	a = m.M
	if ai != 0 {
		goto de
	}
	dc = -1
aE:
	if dc < 0 {
		b = c
		goto a
	}
	aj = Fn3310(m, 16947363)
	a = m.M
	if aj != 0 {
		goto df
	}
	dd = -1
aF:
	if dd < 0 {
		b = c
		goto a
	}
	ak = Fn3310(m, 16948514)
	a = m.M
	if ak != 0 {
		goto dg
	}
	de = -1
aG:
	if de < 0 {
		b = c
		goto a
	}
	al = Fn3310(m, 16947435)
	a = m.M
	if al != 0 {
		goto dh
	}
	df = -1
aH:
	if df < 0 {
		b = c
		goto a
	}
	am = Fn3310(m, 16948080)
	a = m.M
	if am != 0 {
		goto di
	}
	dg = -1
aI:
	if dg < 0 {
		b = c
		goto a
	}
	an = Fn3310(m, 16948756)
	a = m.M
	if an != 0 {
		goto dj
	}
	dh = -1
aJ:
	if dh < 0 {
		b = c
		goto a
	}
	ao = Fn3310(m, 16968412)
	a = m.M
	if ao != 0 {
		goto dk
	}
	di = -1
aK:
	if di < 0 {
		b = c
		goto a
	}
	ap = Fn3310(m, 16966651)
	a = m.M
	if ap != 0 {
		goto dl
	}
	dj = -1
aL:
	if dj < 0 {
		b = c
		goto a
	}
	aq = Fn3310(m, 16964232)
	a = m.M
	if aq != 0 {
		goto dm
	}
	dk = -1
aM:
	if dk < 0 {
		b = c
		goto a
	}
	ar = Fn3310(m, 16962455)
	a = m.M
	if ar != 0 {
		goto dn
	}
	dl = -1
aN:
	if dl < 0 {
		b = c
		goto a
	}
	as = Fn3310(m, 16966811)
	a = m.M
	if as != 0 {
		goto do
	}
	dm = -1
aO:
	if dm < 0 {
		b = c
		goto a
	}
	at = Fn3310(m, 16973077)
	a = m.M
	if at != 0 {
		goto dp
	}
	dn = -1
aP:
	if dn < 0 {
		b = c
		goto a
	}
	au = Fn3310(m, 16967614)
	a = m.M
	if au != 0 {
		goto dq
	}
	do = -1
aQ:
	if do < 0 {
		b = c
		goto a
	}
	av = Fn3310(m, 16971498)
	a = m.M
	if av != 0 {
		goto dr
	}
	dp = -1
aR:
	if dp < 0 {
		b = c
		goto a
	}
	aw = Fn3310(m, 16964913)
	a = m.M
	if aw != 0 {
		goto ds
	}
	dq = -1
aS:
	if dq < 0 {
		b = c
		goto a
	}
	ax = Fn3310(m, 16966695)
	a = m.M
	if ax != 0 {
		goto dt
	}
	dr = -1
aT:
	if dr < 0 {
		b = c
		goto a
	}
	ay = Fn3310(m, 16966644)
	a = m.M
	if ay != 0 {
		goto du
	}
	ds = -1
aU:
	if ds < 0 {
		b = c
		goto a
	}
	az = Fn3310(m, 16971623)
	a = m.M
	if az != 0 {
		goto dv
	}
	dt = -1
aV:
	if dt < 0 {
		b = c
		goto a
	}
	aA = Fn3310(m, 16949329)
	a = m.M
	if aA != 0 {
		goto dw
	}
	du = -1
aW:
	if du < 0 {
		b = c
		goto a
	}
	aB = Fn3310(m, 16970198)
	a = m.M
	if aB != 0 {
		goto dx
	}
	dv = -1
aX:
	if dv < 0 {
		b = c
		goto a
	}
	aC = Fn3310(m, 16962656)
	a = m.M
	if aC != 0 {
		goto dy
	}
	dw = -1
aY:
	if dw < 0 {
		b = c
		goto a
	}
	aD = Fn3310(m, 16964375)
	a = m.M
	if aD != 0 {
		goto dz
	}
	dx = -1
aZ:
	if dx < 0 {
		b = c
		goto a
	}
	aE = Fn3310(m, 16967883)
	a = m.M
	if aE != 0 {
		goto dA
	}
	dy = -1
a0:
	if dy < 0 {
		b = c
		goto a
	}
	aF = Fn3310(m, 16944434)
	a = m.M
	if aF != 0 {
		goto dB
	}
	dz = -1
a1:
	if dz < 0 {
		b = c
		goto a
	}
	aG = Fn3310(m, 16971251)
	a = m.M
	if aG != 0 {
		goto dC
	}
	dA = -1
a2:
	if dA < 0 {
		b = c
		goto a
	}
	aH = Fn3310(m, 16944551)
	a = m.M
	if aH != 0 {
		goto dD
	}
	dB = -1
a3:
	if dB < 0 {
		b = c
		goto a
	}
	aI = Fn3310(m, 16955500)
	a = m.M
	if aI != 0 {
		goto dE
	}
	dC = -1
a4:
	if dC < 0 {
		b = c
		goto a
	}
	aJ = Fn3310(m, 16963482)
	a = m.M
	if aJ != 0 {
		goto dF
	}
	dD = -1
a5:
	if dD < 0 {
		b = c
		goto a
	}
	aK = Fn3310(m, 16973320)
	a = m.M
	if aK != 0 {
		goto dG
	}
	dE = -1
a6:
	if dE < 0 {
		b = c
		goto a
	}
	aL = Fn3310(m, 16973672)
	a = m.M
	if aL != 0 {
		goto dH
	}
	dF = -1
a7:
	if dF < 0 {
		b = c
		goto a
	}
	aM = Fn3310(m, 16971436)
	a = m.M
	if aM != 0 {
		goto dI
	}
	dG = -1
a8:
	if dG < 0 {
		b = c
		goto a
	}
	aN = Fn3310(m, 16973320)
	a = m.M
	if aN != 0 {
		goto dJ
	}
	dH = -1
a9:
	if dH < 0 {
		b = c
		goto a
	}
	aO = Fn3310(m, 16962489)
	a = m.M
	if aO != 0 {
		goto dK
	}
	dI = -1
ba:
	if dI < 0 {
		b = c
		goto a
	}
	aP = Fn3310(m, 16973672)
	a = m.M
	if aP != 0 {
		goto dL
	}
	dJ = -1
bb:
	if dJ < 0 {
		b = c
		goto a
	}
	aQ = Fn3310(m, 16971436)
	a = m.M
	if aQ != 0 {
		goto dM
	}
	dK = -1
bc:
	if dK < 0 {
		b = c
		goto a
	}
	aR = Fn3310(m, 16971452)
	a = m.M
	if aR != 0 {
		goto dN
	}
	dL = -1
bd:
	b = dL
	goto a
ch:
	fj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fj {
		goto be
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fk
	if fk != 0 {
		goto be
	}
	Fn2323(m, j)
	a = m.M
be:
	fl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fl {
		goto bf
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fm
	if fm != 0 {
		goto bf
	}
	Fn2323(m, q)
	a = m.M
bf:
	b = c
	goto a
ce:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e8 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e8 + 1
dO:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e9 + 1
dP:
	hM = Fn1946(m, e, j, q)
	a = m.M
	cr = hM
	goto F
cg:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cr = -1
	goto F
ci:
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fa {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fa + 1
dQ:
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fb + 1
dR:
	hQ = Fn1946(m, d, q, j)
	a = m.M
	ct = hQ
	goto G
ck:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ct = -1
	goto G
cl:
	fi = 0
	hT = Fn3308(m, fg, fh, 1, fi, fi)
	a = m.M
	k = hT
	goto cm
cw:
	gK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gK {
		goto bg
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gL
	if gL != 0 {
		goto bg
	}
	Fn2323(m, k)
	a = m.M
bg:
	b8 = r
	goto co
ct:
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
dS:
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fo + 1
dT:
	hX = Fn1946(m, e, k, r)
	a = m.M
	cv = hX
	goto M
cv:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cv = -1
	goto M
cx:
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fp {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fp + 1
dU:
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fq + 1
dV:
	h1 = Fn1946(m, d, r, k)
	a = m.M
	cx = h1
	goto N
cz:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cx = -1
	goto N
cA:
	aU = Fn1784(m, 61)
	a = m.M
	if aU == 0 {
		Fn2325(m, t)
		a = m.M
		cy = -1
		goto Q
	}
	h2 = Fn1964(m, e, t, aU)
	a = m.M
	if 0 <= h2 {
		goto dW
	}
	fv = -1
dX:
	Fn2325(m, t)
	a = m.M
	Fn2325(m, aU)
	a = m.M
	cy = fv
	goto Q
dW:
	h3 = Fn1964(m, d, aU, t)
	a = m.M
	fv = h3 >> 31
	goto dX
cB:
	aV = Fn1784(m, 27)
	a = m.M
	if aV == 0 {
		Fn2325(m, u)
		a = m.M
		cz = -1
		goto R
	}
	h4 = Fn1964(m, e, u, aV)
	a = m.M
	if 0 <= h4 {
		goto dY
	}
	fw = -1
dZ:
	Fn2325(m, u)
	a = m.M
	Fn2325(m, aV)
	a = m.M
	cz = fw
	goto R
dY:
	h5 = Fn1964(m, d, aV, u)
	a = m.M
	fw = h5 >> 31
	goto dZ
cC:
	aW = Fn1784(m, 55)
	a = m.M
	if aW == 0 {
		Fn2325(m, v)
		a = m.M
		cA = -1
		goto S
	}
	h6 = Fn1964(m, e, v, aW)
	a = m.M
	if 0 <= h6 {
		goto d0
	}
	fx = -1
d1:
	Fn2325(m, v)
	a = m.M
	Fn2325(m, aW)
	a = m.M
	cA = fx
	goto S
d0:
	h7 = Fn1964(m, d, aW, v)
	a = m.M
	fx = h7 >> 31
	goto d1
cD:
	aX = Fn1784(m, 42)
	a = m.M
	if aX == 0 {
		Fn2325(m, w)
		a = m.M
		cB = -1
		goto T
	}
	h8 = Fn1964(m, e, w, aX)
	a = m.M
	if 0 <= h8 {
		goto d2
	}
	fy = -1
d3:
	Fn2325(m, w)
	a = m.M
	Fn2325(m, aX)
	a = m.M
	cB = fy
	goto T
d2:
	h9 = Fn1964(m, d, aX, w)
	a = m.M
	fy = h9 >> 31
	goto d3
cE:
	aY = Fn1784(m, 65)
	a = m.M
	if aY == 0 {
		Fn2325(m, x)
		a = m.M
		cC = -1
		goto U
	}
	ia = Fn1964(m, e, x, aY)
	a = m.M
	if 0 <= ia {
		goto d4
	}
	fz = -1
d5:
	Fn2325(m, x)
	a = m.M
	Fn2325(m, aY)
	a = m.M
	cC = fz
	goto U
d4:
	ib = Fn1964(m, d, aY, x)
	a = m.M
	fz = ib >> 31
	goto d5
cF:
	aZ = Fn1784(m, 12)
	a = m.M
	if aZ == 0 {
		Fn2325(m, y)
		a = m.M
		cD = -1
		goto V
	}
	ic = Fn1964(m, e, y, aZ)
	a = m.M
	if 0 <= ic {
		goto d6
	}
	fA = -1
d7:
	Fn2325(m, y)
	a = m.M
	Fn2325(m, aZ)
	a = m.M
	cD = fA
	goto V
d6:
	id = Fn1964(m, d, aZ, y)
	a = m.M
	fA = id >> 31
	goto d7
cG:
	a0 = Fn1784(m, 32)
	a = m.M
	if a0 == 0 {
		Fn2325(m, z)
		a = m.M
		cE = -1
		goto W
	}
	ie = Fn1964(m, e, z, a0)
	a = m.M
	if 0 <= ie {
		goto d8
	}
	fB = -1
d9:
	Fn2325(m, z)
	a = m.M
	Fn2325(m, a0)
	a = m.M
	cE = fB
	goto W
d8:
	ig = Fn1964(m, d, a0, z)
	a = m.M
	fB = ig >> 31
	goto d9
cH:
	a1 = Fn1784(m, 75)
	a = m.M
	if a1 == 0 {
		Fn2325(m, A)
		a = m.M
		cF = -1
		goto X
	}
	ih = Fn1964(m, e, A, a1)
	a = m.M
	if 0 <= ih {
		goto ea
	}
	fC = -1
eb:
	Fn2325(m, A)
	a = m.M
	Fn2325(m, a1)
	a = m.M
	cF = fC
	goto X
ea:
	ii = Fn1964(m, d, a1, A)
	a = m.M
	fC = ii >> 31
	goto eb
cI:
	a2 = Fn1784(m, 1)
	a = m.M
	if a2 == 0 {
		Fn2325(m, B)
		a = m.M
		cG = -1
		goto Y
	}
	ij = Fn1964(m, e, B, a2)
	a = m.M
	if 0 <= ij {
		goto ec
	}
	fD = -1
ed:
	Fn2325(m, B)
	a = m.M
	Fn2325(m, a2)
	a = m.M
	cG = fD
	goto Y
ec:
	ik = Fn1964(m, d, a2, B)
	a = m.M
	fD = ik >> 31
	goto ed
cJ:
	a3 = Fn1784(m, 71)
	a = m.M
	if a3 == 0 {
		Fn2325(m, C)
		a = m.M
		cH = -1
		goto Z
	}
	il = Fn1964(m, e, C, a3)
	a = m.M
	if 0 <= il {
		goto ee
	}
	fE = -1
ef:
	Fn2325(m, C)
	a = m.M
	Fn2325(m, a3)
	a = m.M
	cH = fE
	goto Z
ee:
	im = Fn1964(m, d, a3, C)
	a = m.M
	fE = im >> 31
	goto ef
cK:
	a4 = Fn1784(m, 35)
	a = m.M
	if a4 == 0 {
		Fn2325(m, D)
		a = m.M
		cI = -1
		goto aa
	}
	in = Fn1964(m, e, D, a4)
	a = m.M
	if 0 <= in {
		goto eg
	}
	fF = -1
eh:
	Fn2325(m, D)
	a = m.M
	Fn2325(m, a4)
	a = m.M
	cI = fF
	goto aa
eg:
	io = Fn1964(m, d, a4, D)
	a = m.M
	fF = io >> 31
	goto eh
cL:
	a5 = Fn1784(m, 5)
	a = m.M
	if a5 == 0 {
		Fn2325(m, E)
		a = m.M
		cJ = -1
		goto ab
	}
	ip = Fn1964(m, e, E, a5)
	a = m.M
	if 0 <= ip {
		goto ei
	}
	fG = -1
ej:
	Fn2325(m, E)
	a = m.M
	Fn2325(m, a5)
	a = m.M
	cJ = fG
	goto ab
ei:
	iq = Fn1964(m, d, a5, E)
	a = m.M
	fG = iq >> 31
	goto ej
cM:
	a6 = Fn1784(m, 50)
	a = m.M
	if a6 == 0 {
		Fn2325(m, F)
		a = m.M
		cK = -1
		goto ac
	}
	ir = Fn1964(m, e, F, a6)
	a = m.M
	if 0 <= ir {
		goto ek
	}
	fH = -1
el:
	Fn2325(m, F)
	a = m.M
	Fn2325(m, a6)
	a = m.M
	cK = fH
	goto ac
ek:
	is = Fn1964(m, d, a6, F)
	a = m.M
	fH = is >> 31
	goto el
cN:
	a7 = Fn1784(m, 10)
	a = m.M
	if a7 == 0 {
		Fn2325(m, G)
		a = m.M
		cL = -1
		goto ad
	}
	it = Fn1964(m, e, G, a7)
	a = m.M
	if 0 <= it {
		goto em
	}
	fI = -1
en:
	Fn2325(m, G)
	a = m.M
	Fn2325(m, a7)
	a = m.M
	cL = fI
	goto ad
em:
	iu = Fn1964(m, d, a7, G)
	a = m.M
	fI = iu >> 31
	goto en
cO:
	a8 = Fn1784(m, 6)
	a = m.M
	if a8 == 0 {
		Fn2325(m, H)
		a = m.M
		cM = -1
		goto ae
	}
	iv = Fn1964(m, e, H, a8)
	a = m.M
	if 0 <= iv {
		goto eo
	}
	fJ = -1
ep:
	Fn2325(m, H)
	a = m.M
	Fn2325(m, a8)
	a = m.M
	cM = fJ
	goto ae
eo:
	iw = Fn1964(m, d, a8, H)
	a = m.M
	fJ = iw >> 31
	goto ep
cP:
	a9 = Fn1784(m, 30)
	a = m.M
	if a9 == 0 {
		Fn2325(m, I)
		a = m.M
		cN = -1
		goto af
	}
	ix = Fn1964(m, e, I, a9)
	a = m.M
	if 0 <= ix {
		goto eq
	}
	fK = -1
er:
	Fn2325(m, I)
	a = m.M
	Fn2325(m, a9)
	a = m.M
	cN = fK
	goto af
eq:
	iy = Fn1964(m, d, a9, I)
	a = m.M
	fK = iy >> 31
	goto er
cQ:
	ba = Fn1784(m, 64)
	a = m.M
	if ba == 0 {
		Fn2325(m, J)
		a = m.M
		cO = -1
		goto ag
	}
	iz = Fn1964(m, e, J, ba)
	a = m.M
	if 0 <= iz {
		goto es
	}
	fL = -1
et:
	Fn2325(m, J)
	a = m.M
	Fn2325(m, ba)
	a = m.M
	cO = fL
	goto ag
es:
	iA = Fn1964(m, d, ba, J)
	a = m.M
	fL = iA >> 31
	goto et
cR:
	bb = Fn1784(m, 8)
	a = m.M
	if bb == 0 {
		Fn2325(m, K)
		a = m.M
		cP = -1
		goto ah
	}
	iB = Fn1964(m, e, K, bb)
	a = m.M
	if 0 <= iB {
		goto eu
	}
	fM = -1
ev:
	Fn2325(m, K)
	a = m.M
	Fn2325(m, bb)
	a = m.M
	cP = fM
	goto ah
eu:
	iC = Fn1964(m, d, bb, K)
	a = m.M
	fM = iC >> 31
	goto ev
cS:
	bc = Fn1784(m, 36)
	a = m.M
	if bc == 0 {
		Fn2325(m, L)
		a = m.M
		cQ = -1
		goto ai
	}
	iD = Fn1964(m, e, L, bc)
	a = m.M
	if 0 <= iD {
		goto ew
	}
	fN = -1
ex:
	Fn2325(m, L)
	a = m.M
	Fn2325(m, bc)
	a = m.M
	cQ = fN
	goto ai
ew:
	iE = Fn1964(m, d, bc, L)
	a = m.M
	fN = iE >> 31
	goto ex
cT:
	bd = Fn1784(m, 29)
	a = m.M
	if bd == 0 {
		Fn2325(m, N)
		a = m.M
		cR = -1
		goto aj
	}
	iF = Fn1964(m, e, N, bd)
	a = m.M
	if 0 <= iF {
		goto ey
	}
	fO = -1
ez:
	Fn2325(m, N)
	a = m.M
	Fn2325(m, bd)
	a = m.M
	cR = fO
	goto aj
ey:
	iG = Fn1964(m, d, bd, N)
	a = m.M
	fO = iG >> 31
	goto ez
cU:
	be = Fn1784(m, 67)
	a = m.M
	if be == 0 {
		Fn2325(m, O)
		a = m.M
		cS = -1
		goto ak
	}
	iH = Fn1964(m, e, O, be)
	a = m.M
	if 0 <= iH {
		goto eA
	}
	fP = -1
eB:
	Fn2325(m, O)
	a = m.M
	Fn2325(m, be)
	a = m.M
	cS = fP
	goto ak
eA:
	iI = Fn1964(m, d, be, O)
	a = m.M
	fP = iI >> 31
	goto eB
cV:
	bf = Fn1784(m, 51)
	a = m.M
	if bf == 0 {
		Fn2325(m, P)
		a = m.M
		cT = -1
		goto al
	}
	iJ = Fn1964(m, e, P, bf)
	a = m.M
	if 0 <= iJ {
		goto eC
	}
	fQ = -1
eD:
	Fn2325(m, P)
	a = m.M
	Fn2325(m, bf)
	a = m.M
	cT = fQ
	goto al
eC:
	iK = Fn1964(m, d, bf, P)
	a = m.M
	fQ = iK >> 31
	goto eD
cW:
	bg = Fn1784(m, 45)
	a = m.M
	if bg == 0 {
		Fn2325(m, Q)
		a = m.M
		cU = -1
		goto am
	}
	iL = Fn1964(m, e, Q, bg)
	a = m.M
	if 0 <= iL {
		goto eE
	}
	fR = -1
eF:
	Fn2325(m, Q)
	a = m.M
	Fn2325(m, bg)
	a = m.M
	cU = fR
	goto am
eE:
	iM = Fn1964(m, d, bg, Q)
	a = m.M
	fR = iM >> 31
	goto eF
cX:
	bh = Fn1784(m, 7)
	a = m.M
	if bh == 0 {
		Fn2325(m, R)
		a = m.M
		cV = -1
		goto an
	}
	iN = Fn1964(m, e, R, bh)
	a = m.M
	if 0 <= iN {
		goto eG
	}
	fS = -1
eH:
	Fn2325(m, R)
	a = m.M
	Fn2325(m, bh)
	a = m.M
	cV = fS
	goto an
eG:
	iO = Fn1964(m, d, bh, R)
	a = m.M
	fS = iO >> 31
	goto eH
cY:
	bi = Fn1784(m, 38)
	a = m.M
	if bi == 0 {
		Fn2325(m, S)
		a = m.M
		cW = -1
		goto ao
	}
	iP = Fn1964(m, e, S, bi)
	a = m.M
	if 0 <= iP {
		goto eI
	}
	fT = -1
eJ:
	Fn2325(m, S)
	a = m.M
	Fn2325(m, bi)
	a = m.M
	cW = fT
	goto ao
eI:
	iQ = Fn1964(m, d, bi, S)
	a = m.M
	fT = iQ >> 31
	goto eJ
cZ:
	bj = Fn1784(m, 2)
	a = m.M
	if bj == 0 {
		Fn2325(m, T)
		a = m.M
		cX = -1
		goto ap
	}
	iR = Fn1964(m, e, T, bj)
	a = m.M
	if 0 <= iR {
		goto eK
	}
	fU = -1
eL:
	Fn2325(m, T)
	a = m.M
	Fn2325(m, bj)
	a = m.M
	cX = fU
	goto ap
eK:
	iS = Fn1964(m, d, bj, T)
	a = m.M
	fU = iS >> 31
	goto eL
c0:
	bk = Fn1784(m, 25)
	a = m.M
	if bk == 0 {
		Fn2325(m, U)
		a = m.M
		cY = -1
		goto aq
	}
	iT = Fn1964(m, e, U, bk)
	a = m.M
	if 0 <= iT {
		goto eM
	}
	fV = -1
eN:
	Fn2325(m, U)
	a = m.M
	Fn2325(m, bk)
	a = m.M
	cY = fV
	goto aq
eM:
	iU = Fn1964(m, d, bk, U)
	a = m.M
	fV = iU >> 31
	goto eN
c1:
	bl = Fn1784(m, 54)
	a = m.M
	if bl == 0 {
		Fn2325(m, V)
		a = m.M
		cZ = -1
		goto ar
	}
	iV = Fn1964(m, e, V, bl)
	a = m.M
	if 0 <= iV {
		goto eO
	}
	fW = -1
eP:
	Fn2325(m, V)
	a = m.M
	Fn2325(m, bl)
	a = m.M
	cZ = fW
	goto ar
eO:
	iW = Fn1964(m, d, bl, V)
	a = m.M
	fW = iW >> 31
	goto eP
c2:
	bm = Fn1784(m, 63)
	a = m.M
	if bm == 0 {
		Fn2325(m, W)
		a = m.M
		c0 = -1
		goto as
	}
	iX = Fn1964(m, e, W, bm)
	a = m.M
	if 0 <= iX {
		goto eQ
	}
	fX = -1
eR:
	Fn2325(m, W)
	a = m.M
	Fn2325(m, bm)
	a = m.M
	c0 = fX
	goto as
eQ:
	iY = Fn1964(m, d, bm, W)
	a = m.M
	fX = iY >> 31
	goto eR
c3:
	bn = Fn1784(m, 18)
	a = m.M
	if bn == 0 {
		Fn2325(m, X)
		a = m.M
		c1 = -1
		goto at
	}
	iZ = Fn1964(m, e, X, bn)
	a = m.M
	if 0 <= iZ {
		goto eS
	}
	fY = -1
eT:
	Fn2325(m, X)
	a = m.M
	Fn2325(m, bn)
	a = m.M
	c1 = fY
	goto at
eS:
	i0 = Fn1964(m, d, bn, X)
	a = m.M
	fY = i0 >> 31
	goto eT
c4:
	bo = Fn1784(m, 14)
	a = m.M
	if bo == 0 {
		Fn2325(m, Y)
		a = m.M
		c2 = -1
		goto au
	}
	i1 = Fn1964(m, e, Y, bo)
	a = m.M
	if 0 <= i1 {
		goto eU
	}
	fZ = -1
eV:
	Fn2325(m, Y)
	a = m.M
	Fn2325(m, bo)
	a = m.M
	c2 = fZ
	goto au
eU:
	i2 = Fn1964(m, d, bo, Y)
	a = m.M
	fZ = i2 >> 31
	goto eV
c5:
	bp = Fn1784(m, 31)
	a = m.M
	if bp == 0 {
		Fn2325(m, Z)
		a = m.M
		c3 = -1
		goto av
	}
	i3 = Fn1964(m, e, Z, bp)
	a = m.M
	if 0 <= i3 {
		goto eW
	}
	f0 = -1
eX:
	Fn2325(m, Z)
	a = m.M
	Fn2325(m, bp)
	a = m.M
	c3 = f0
	goto av
eW:
	i4 = Fn1964(m, d, bp, Z)
	a = m.M
	f0 = i4 >> 31
	goto eX
c6:
	bq = Fn1784(m, 66)
	a = m.M
	if bq == 0 {
		Fn2325(m, aa)
		a = m.M
		c4 = -1
		goto aw
	}
	i5 = Fn1964(m, e, aa, bq)
	a = m.M
	if 0 <= i5 {
		goto eY
	}
	f1 = -1
eZ:
	Fn2325(m, aa)
	a = m.M
	Fn2325(m, bq)
	a = m.M
	c4 = f1
	goto aw
eY:
	i6 = Fn1964(m, d, bq, aa)
	a = m.M
	f1 = i6 >> 31
	goto eZ
c7:
	br = Fn1784(m, 69)
	a = m.M
	if br == 0 {
		Fn2325(m, ab)
		a = m.M
		c5 = -1
		goto ax
	}
	i7 = Fn1964(m, e, ab, br)
	a = m.M
	if 0 <= i7 {
		goto e0
	}
	f2 = -1
e1:
	Fn2325(m, ab)
	a = m.M
	Fn2325(m, br)
	a = m.M
	c5 = f2
	goto ax
e0:
	i8 = Fn1964(m, d, br, ab)
	a = m.M
	f2 = i8 >> 31
	goto e1
c8:
	bs = Fn1784(m, 4)
	a = m.M
	if bs == 0 {
		Fn2325(m, ac)
		a = m.M
		c6 = -1
		goto ay
	}
	i9 = Fn1964(m, e, ac, bs)
	a = m.M
	if 0 <= i9 {
		goto e2
	}
	f3 = -1
e3:
	Fn2325(m, ac)
	a = m.M
	Fn2325(m, bs)
	a = m.M
	c6 = f3
	goto ay
e2:
	ja = Fn1964(m, d, bs, ac)
	a = m.M
	f3 = ja >> 31
	goto e3
c9:
	bt = Fn1784(m, 24)
	a = m.M
	if bt == 0 {
		Fn2325(m, ad)
		a = m.M
		c7 = -1
		goto az
	}
	jb = Fn1964(m, e, ad, bt)
	a = m.M
	if 0 <= jb {
		goto e4
	}
	f4 = -1
e5:
	Fn2325(m, ad)
	a = m.M
	Fn2325(m, bt)
	a = m.M
	c7 = f4
	goto az
e4:
	jc = Fn1964(m, d, bt, ad)
	a = m.M
	f4 = jc >> 31
	goto e5
da:
	bu = Fn1784(m, 9)
	a = m.M
	if bu == 0 {
		Fn2325(m, ae)
		a = m.M
		c8 = -1
		goto aA
	}
	jd = Fn1964(m, e, ae, bu)
	a = m.M
	if 0 <= jd {
		goto e6
	}
	f5 = -1
e7:
	Fn2325(m, ae)
	a = m.M
	Fn2325(m, bu)
	a = m.M
	c8 = f5
	goto aA
e6:
	je = Fn1964(m, d, bu, ae)
	a = m.M
	f5 = je >> 31
	goto e7
db:
	bv = Fn1784(m, 41)
	a = m.M
	if bv == 0 {
		Fn2325(m, af)
		a = m.M
		c9 = -1
		goto aB
	}
	jf = Fn1964(m, e, af, bv)
	a = m.M
	if 0 <= jf {
		goto e8
	}
	f6 = -1
e9:
	Fn2325(m, af)
	a = m.M
	Fn2325(m, bv)
	a = m.M
	c9 = f6
	goto aB
e8:
	jg = Fn1964(m, d, bv, af)
	a = m.M
	f6 = jg >> 31
	goto e9
dc:
	bw = Fn1784(m, 70)
	a = m.M
	if bw == 0 {
		Fn2325(m, ag)
		a = m.M
		da = -1
		goto aC
	}
	jh = Fn1964(m, e, ag, bw)
	a = m.M
	if 0 <= jh {
		goto fa
	}
	f7 = -1
fb:
	Fn2325(m, ag)
	a = m.M
	Fn2325(m, bw)
	a = m.M
	da = f7
	goto aC
fa:
	ji = Fn1964(m, d, bw, ag)
	a = m.M
	f7 = ji >> 31
	goto fb
dd:
	bx = Fn1784(m, 47)
	a = m.M
	if bx == 0 {
		Fn2325(m, ah)
		a = m.M
		db = -1
		goto aD
	}
	jj = Fn1964(m, e, ah, bx)
	a = m.M
	if 0 <= jj {
		goto fc
	}
	f8 = -1
fd:
	Fn2325(m, ah)
	a = m.M
	Fn2325(m, bx)
	a = m.M
	db = f8
	goto aD
fc:
	jk = Fn1964(m, d, bx, ah)
	a = m.M
	f8 = jk >> 31
	goto fd
de:
	by = Fn1784(m, 39)
	a = m.M
	if by == 0 {
		Fn2325(m, ai)
		a = m.M
		dc = -1
		goto aE
	}
	jl = Fn1964(m, e, ai, by)
	a = m.M
	if 0 <= jl {
		goto fe
	}
	f9 = -1
ff:
	Fn2325(m, ai)
	a = m.M
	Fn2325(m, by)
	a = m.M
	dc = f9
	goto aE
fe:
	jm = Fn1964(m, d, by, ai)
	a = m.M
	f9 = jm >> 31
	goto ff
df:
	bz = Fn1784(m, 73)
	a = m.M
	if bz == 0 {
		Fn2325(m, aj)
		a = m.M
		dd = -1
		goto aF
	}
	jn = Fn1964(m, e, aj, bz)
	a = m.M
	if 0 <= jn {
		goto fg
	}
	ga = -1
fh:
	Fn2325(m, aj)
	a = m.M
	Fn2325(m, bz)
	a = m.M
	dd = ga
	goto aF
fg:
	jo = Fn1964(m, d, bz, aj)
	a = m.M
	ga = jo >> 31
	goto fh
dg:
	bA = Fn1784(m, 44)
	a = m.M
	if bA == 0 {
		Fn2325(m, ak)
		a = m.M
		de = -1
		goto aG
	}
	jp = Fn1964(m, e, ak, bA)
	a = m.M
	if 0 <= jp {
		goto fi
	}
	gb = -1
fj:
	Fn2325(m, ak)
	a = m.M
	Fn2325(m, bA)
	a = m.M
	de = gb
	goto aG
fi:
	jq = Fn1964(m, d, bA, ak)
	a = m.M
	gb = jq >> 31
	goto fj
dh:
	bB = Fn1784(m, 20)
	a = m.M
	if bB == 0 {
		Fn2325(m, al)
		a = m.M
		df = -1
		goto aH
	}
	jr = Fn1964(m, e, al, bB)
	a = m.M
	if 0 <= jr {
		goto fk
	}
	gc = -1
fl:
	Fn2325(m, al)
	a = m.M
	Fn2325(m, bB)
	a = m.M
	df = gc
	goto aH
fk:
	js = Fn1964(m, d, bB, al)
	a = m.M
	gc = js >> 31
	goto fl
di:
	bC = Fn1784(m, 19)
	a = m.M
	if bC == 0 {
		Fn2325(m, am)
		a = m.M
		dg = -1
		goto aI
	}
	jt = Fn1964(m, e, am, bC)
	a = m.M
	if 0 <= jt {
		goto fm
	}
	gd = -1
fn:
	Fn2325(m, am)
	a = m.M
	Fn2325(m, bC)
	a = m.M
	dg = gd
	goto aI
fm:
	ju = Fn1964(m, d, bC, am)
	a = m.M
	gd = ju >> 31
	goto fn
dj:
	bD = Fn1784(m, 21)
	a = m.M
	if bD == 0 {
		Fn2325(m, an)
		a = m.M
		dh = -1
		goto aJ
	}
	jv = Fn1964(m, e, an, bD)
	a = m.M
	if 0 <= jv {
		goto fo
	}
	ge = -1
fp:
	Fn2325(m, an)
	a = m.M
	Fn2325(m, bD)
	a = m.M
	dh = ge
	goto aJ
fo:
	jw = Fn1964(m, d, bD, an)
	a = m.M
	ge = jw >> 31
	goto fp
dk:
	bE = Fn1784(m, 22)
	a = m.M
	if bE == 0 {
		Fn2325(m, ao)
		a = m.M
		di = -1
		goto aK
	}
	jx = Fn1964(m, e, ao, bE)
	a = m.M
	if 0 <= jx {
		goto fq
	}
	gf = -1
fr:
	Fn2325(m, ao)
	a = m.M
	Fn2325(m, bE)
	a = m.M
	di = gf
	goto aK
fq:
	jy = Fn1964(m, d, bE, ao)
	a = m.M
	gf = jy >> 31
	goto fr
dl:
	bF = Fn1784(m, 16)
	a = m.M
	if bF == 0 {
		Fn2325(m, ap)
		a = m.M
		dj = -1
		goto aL
	}
	jz = Fn1964(m, e, ap, bF)
	a = m.M
	if 0 <= jz {
		goto fs
	}
	gg = -1
ft:
	Fn2325(m, ap)
	a = m.M
	Fn2325(m, bF)
	a = m.M
	dj = gg
	goto aL
fs:
	jA = Fn1964(m, d, bF, ap)
	a = m.M
	gg = jA >> 31
	goto ft
dm:
	bG = Fn1784(m, 53)
	a = m.M
	if bG == 0 {
		Fn2325(m, aq)
		a = m.M
		dk = -1
		goto aM
	}
	jB = Fn1964(m, e, aq, bG)
	a = m.M
	if 0 <= jB {
		goto fu
	}
	gh = -1
fv:
	Fn2325(m, aq)
	a = m.M
	Fn2325(m, bG)
	a = m.M
	dk = gh
	goto aM
fu:
	jC = Fn1964(m, d, bG, aq)
	a = m.M
	gh = jC >> 31
	goto fv
dn:
	bH = Fn1784(m, 17)
	a = m.M
	if bH == 0 {
		Fn2325(m, ar)
		a = m.M
		dl = -1
		goto aN
	}
	jD = Fn1964(m, e, ar, bH)
	a = m.M
	if 0 <= jD {
		goto fw
	}
	gi = -1
fx:
	Fn2325(m, ar)
	a = m.M
	Fn2325(m, bH)
	a = m.M
	dl = gi
	goto aN
fw:
	jE = Fn1964(m, d, bH, ar)
	a = m.M
	gi = jE >> 31
	goto fx
do:
	bI = Fn1784(m, 46)
	a = m.M
	if bI == 0 {
		Fn2325(m, as)
		a = m.M
		dm = -1
		goto aO
	}
	jF = Fn1964(m, e, as, bI)
	a = m.M
	if 0 <= jF {
		goto fy
	}
	gj = -1
fz:
	Fn2325(m, as)
	a = m.M
	Fn2325(m, bI)
	a = m.M
	dm = gj
	goto aO
fy:
	jG = Fn1964(m, d, bI, as)
	a = m.M
	gj = jG >> 31
	goto fz
dp:
	bJ = Fn1784(m, 13)
	a = m.M
	if bJ == 0 {
		Fn2325(m, at)
		a = m.M
		dn = -1
		goto aP
	}
	jH = Fn1964(m, e, at, bJ)
	a = m.M
	if 0 <= jH {
		goto fA
	}
	gk = -1
fB:
	Fn2325(m, at)
	a = m.M
	Fn2325(m, bJ)
	a = m.M
	dn = gk
	goto aP
fA:
	jI = Fn1964(m, d, bJ, at)
	a = m.M
	gk = jI >> 31
	goto fB
dq:
	bK = Fn1784(m, 40)
	a = m.M
	if bK == 0 {
		Fn2325(m, au)
		a = m.M
		do = -1
		goto aQ
	}
	jJ = Fn1964(m, e, au, bK)
	a = m.M
	if 0 <= jJ {
		goto fC
	}
	gl = -1
fD:
	Fn2325(m, au)
	a = m.M
	Fn2325(m, bK)
	a = m.M
	do = gl
	goto aQ
fC:
	jK = Fn1964(m, d, bK, au)
	a = m.M
	gl = jK >> 31
	goto fD
dr:
	bL = Fn1784(m, 72)
	a = m.M
	if bL == 0 {
		Fn2325(m, av)
		a = m.M
		dp = -1
		goto aR
	}
	jL = Fn1964(m, e, av, bL)
	a = m.M
	if 0 <= jL {
		goto fE
	}
	gm = -1
fF:
	Fn2325(m, av)
	a = m.M
	Fn2325(m, bL)
	a = m.M
	dp = gm
	goto aR
fE:
	jM = Fn1964(m, d, bL, av)
	a = m.M
	gm = jM >> 31
	goto fF
ds:
	bM = Fn1784(m, 48)
	a = m.M
	if bM == 0 {
		Fn2325(m, aw)
		a = m.M
		dq = -1
		goto aS
	}
	jN = Fn1964(m, e, aw, bM)
	a = m.M
	if 0 <= jN {
		goto fG
	}
	gn = -1
fH:
	Fn2325(m, aw)
	a = m.M
	Fn2325(m, bM)
	a = m.M
	dq = gn
	goto aS
fG:
	jO = Fn1964(m, d, bM, aw)
	a = m.M
	gn = jO >> 31
	goto fH
dt:
	bN = Fn1784(m, 57)
	a = m.M
	if bN == 0 {
		Fn2325(m, ax)
		a = m.M
		dr = -1
		goto aT
	}
	jP = Fn1964(m, e, ax, bN)
	a = m.M
	if 0 <= jP {
		goto fI
	}
	gp = -1
fJ:
	Fn2325(m, ax)
	a = m.M
	Fn2325(m, bN)
	a = m.M
	dr = gp
	goto aT
fI:
	jQ = Fn1964(m, d, bN, ax)
	a = m.M
	gp = jQ >> 31
	goto fJ
du:
	bO = Fn1784(m, 34)
	a = m.M
	if bO == 0 {
		Fn2325(m, ay)
		a = m.M
		ds = -1
		goto aU
	}
	jR = Fn1964(m, e, ay, bO)
	a = m.M
	if 0 <= jR {
		goto fK
	}
	gq = -1
fL:
	Fn2325(m, ay)
	a = m.M
	Fn2325(m, bO)
	a = m.M
	ds = gq
	goto aU
fK:
	jS = Fn1964(m, d, bO, ay)
	a = m.M
	gq = jS >> 31
	goto fL
dv:
	bP = Fn1784(m, 68)
	a = m.M
	if bP == 0 {
		Fn2325(m, az)
		a = m.M
		dt = -1
		goto aV
	}
	jT = Fn1964(m, e, az, bP)
	a = m.M
	if 0 <= jT {
		goto fM
	}
	gr = -1
fN:
	Fn2325(m, az)
	a = m.M
	Fn2325(m, bP)
	a = m.M
	dt = gr
	goto aV
fM:
	jU = Fn1964(m, d, bP, az)
	a = m.M
	gr = jU >> 31
	goto fN
dw:
	bQ = Fn1784(m, 15)
	a = m.M
	if bQ == 0 {
		Fn2325(m, aA)
		a = m.M
		du = -1
		goto aW
	}
	jV = Fn1964(m, e, aA, bQ)
	a = m.M
	if 0 <= jV {
		goto fO
	}
	gs = -1
fP:
	Fn2325(m, aA)
	a = m.M
	Fn2325(m, bQ)
	a = m.M
	du = gs
	goto aW
fO:
	jW = Fn1964(m, d, bQ, aA)
	a = m.M
	gs = jW >> 31
	goto fP
dx:
	bR = Fn1784(m, 3)
	a = m.M
	if bR == 0 {
		Fn2325(m, aB)
		a = m.M
		dv = -1
		goto aX
	}
	jX = Fn1964(m, e, aB, bR)
	a = m.M
	if 0 <= jX {
		goto fQ
	}
	gt = -1
fR:
	Fn2325(m, aB)
	a = m.M
	Fn2325(m, bR)
	a = m.M
	dv = gt
	goto aX
fQ:
	jY = Fn1964(m, d, bR, aB)
	a = m.M
	gt = jY >> 31
	goto fR
dy:
	bS = Fn1784(m, 58)
	a = m.M
	if bS == 0 {
		Fn2325(m, aC)
		a = m.M
		dw = -1
		goto aY
	}
	jZ = Fn1964(m, e, aC, bS)
	a = m.M
	if 0 <= jZ {
		goto fS
	}
	gu = -1
fT:
	Fn2325(m, aC)
	a = m.M
	Fn2325(m, bS)
	a = m.M
	dw = gu
	goto aY
fS:
	j0 = Fn1964(m, d, bS, aC)
	a = m.M
	gu = j0 >> 31
	goto fT
dz:
	bT = Fn1784(m, 6)
	a = m.M
	if bT == 0 {
		Fn2325(m, aD)
		a = m.M
		dx = -1
		goto aZ
	}
	j1 = Fn1964(m, e, aD, bT)
	a = m.M
	if 0 <= j1 {
		goto fU
	}
	gv = -1
fV:
	Fn2325(m, aD)
	a = m.M
	Fn2325(m, bT)
	a = m.M
	dx = gv
	goto aZ
fU:
	j2 = Fn1964(m, d, bT, aD)
	a = m.M
	gv = j2 >> 31
	goto fV
dA:
	bU = Fn1784(m, 37)
	a = m.M
	if bU == 0 {
		Fn2325(m, aE)
		a = m.M
		dy = -1
		goto a0
	}
	j3 = Fn1964(m, e, aE, bU)
	a = m.M
	if 0 <= j3 {
		goto fW
	}
	gw = -1
fX:
	Fn2325(m, aE)
	a = m.M
	Fn2325(m, bU)
	a = m.M
	dy = gw
	goto a0
fW:
	j4 = Fn1964(m, d, bU, aE)
	a = m.M
	gw = j4 >> 31
	goto fX
dB:
	bV = Fn1784(m, 59)
	a = m.M
	if bV == 0 {
		Fn2325(m, aF)
		a = m.M
		dz = -1
		goto a1
	}
	j5 = Fn1964(m, e, aF, bV)
	a = m.M
	if 0 <= j5 {
		goto fY
	}
	gx = -1
fZ:
	Fn2325(m, aF)
	a = m.M
	Fn2325(m, bV)
	a = m.M
	dz = gx
	goto a1
fY:
	j6 = Fn1964(m, d, bV, aF)
	a = m.M
	gx = j6 >> 31
	goto fZ
dC:
	bW = Fn1784(m, 33)
	a = m.M
	if bW == 0 {
		Fn2325(m, aG)
		a = m.M
		dA = -1
		goto a2
	}
	j7 = Fn1964(m, e, aG, bW)
	a = m.M
	if 0 <= j7 {
		goto f0
	}
	gy = -1
f1:
	Fn2325(m, aG)
	a = m.M
	Fn2325(m, bW)
	a = m.M
	dA = gy
	goto a2
f0:
	j8 = Fn1964(m, d, bW, aG)
	a = m.M
	gy = j8 >> 31
	goto f1
dD:
	bX = Fn1784(m, 74)
	a = m.M
	if bX == 0 {
		Fn2325(m, aH)
		a = m.M
		dB = -1
		goto a3
	}
	j9 = Fn1964(m, e, aH, bX)
	a = m.M
	if 0 <= j9 {
		goto f2
	}
	gz = -1
f3:
	Fn2325(m, aH)
	a = m.M
	Fn2325(m, bX)
	a = m.M
	dB = gz
	goto a3
f2:
	ka = Fn1964(m, d, bX, aH)
	a = m.M
	gz = ka >> 31
	goto f3
dE:
	bY = Fn1784(m, 26)
	a = m.M
	if bY == 0 {
		Fn2325(m, aI)
		a = m.M
		dC = -1
		goto a4
	}
	kb = Fn1964(m, e, aI, bY)
	a = m.M
	if 0 <= kb {
		goto f4
	}
	gA = -1
f5:
	Fn2325(m, aI)
	a = m.M
	Fn2325(m, bY)
	a = m.M
	dC = gA
	goto a4
f4:
	kc = Fn1964(m, d, bY, aI)
	a = m.M
	gA = kc >> 31
	goto f5
dF:
	bZ = Fn1784(m, 60)
	a = m.M
	if bZ == 0 {
		Fn2325(m, aJ)
		a = m.M
		dD = -1
		goto a5
	}
	kd = Fn1964(m, e, aJ, bZ)
	a = m.M
	if 0 <= kd {
		goto f6
	}
	gB = -1
f7:
	Fn2325(m, aJ)
	a = m.M
	Fn2325(m, bZ)
	a = m.M
	dD = gB
	goto a5
f6:
	ke = Fn1964(m, d, bZ, aJ)
	a = m.M
	gB = ke >> 31
	goto f7
dG:
	b0 = Fn1784(m, 11)
	a = m.M
	if b0 == 0 {
		Fn2325(m, aK)
		a = m.M
		dE = -1
		goto a6
	}
	kf = Fn1964(m, e, aK, b0)
	a = m.M
	if 0 <= kf {
		goto f8
	}
	gC = -1
f9:
	Fn2325(m, aK)
	a = m.M
	Fn2325(m, b0)
	a = m.M
	dE = gC
	goto a6
f8:
	kg = Fn1964(m, d, b0, aK)
	a = m.M
	gC = kg >> 31
	goto f9
dH:
	b1 = Fn1784(m, 62)
	a = m.M
	if b1 == 0 {
		Fn2325(m, aL)
		a = m.M
		dF = -1
		goto a7
	}
	kh = Fn1964(m, e, aL, b1)
	a = m.M
	if 0 <= kh {
		goto ga
	}
	gD = -1
gb:
	Fn2325(m, aL)
	a = m.M
	Fn2325(m, b1)
	a = m.M
	dF = gD
	goto a7
ga:
	ki = Fn1964(m, d, b1, aL)
	a = m.M
	gD = ki >> 31
	goto gb
dI:
	b2 = Fn1784(m, 56)
	a = m.M
	if b2 == 0 {
		Fn2325(m, aM)
		a = m.M
		dG = -1
		goto a8
	}
	kj = Fn1964(m, e, aM, b2)
	a = m.M
	if 0 <= kj {
		goto gc
	}
	gE = -1
gd:
	Fn2325(m, aM)
	a = m.M
	Fn2325(m, b2)
	a = m.M
	dG = gE
	goto a8
gc:
	kk = Fn1964(m, d, b2, aM)
	a = m.M
	gE = kk >> 31
	goto gd
dJ:
	b3 = Fn1784(m, 11)
	a = m.M
	if b3 == 0 {
		Fn2325(m, aN)
		a = m.M
		dH = -1
		goto a9
	}
	kl = Fn1964(m, e, aN, b3)
	a = m.M
	if 0 <= kl {
		goto ge
	}
	gF = -1
gf:
	Fn2325(m, aN)
	a = m.M
	Fn2325(m, b3)
	a = m.M
	dH = gF
	goto a9
ge:
	km = Fn1964(m, d, b3, aN)
	a = m.M
	gF = km >> 31
	goto gf
dK:
	b4 = Fn1784(m, 58)
	a = m.M
	if b4 == 0 {
		Fn2325(m, aO)
		a = m.M
		dI = -1
		goto ba
	}
	kn = Fn1964(m, e, aO, b4)
	a = m.M
	if 0 <= kn {
		goto gg
	}
	gG = -1
gh:
	Fn2325(m, aO)
	a = m.M
	Fn2325(m, b4)
	a = m.M
	dI = gG
	goto ba
gg:
	ko = Fn1964(m, d, b4, aO)
	a = m.M
	gG = ko >> 31
	goto gh
dL:
	b5 = Fn1784(m, 62)
	a = m.M
	if b5 == 0 {
		Fn2325(m, aP)
		a = m.M
		dJ = -1
		goto bb
	}
	kp = Fn1964(m, e, aP, b5)
	a = m.M
	if 0 <= kp {
		goto gi
	}
	gH = -1
gj:
	Fn2325(m, aP)
	a = m.M
	Fn2325(m, b5)
	a = m.M
	dJ = gH
	goto bb
gi:
	kq = Fn1964(m, d, b5, aP)
	a = m.M
	gH = kq >> 31
	goto gj
dM:
	b6 = Fn1784(m, 56)
	a = m.M
	if b6 == 0 {
		Fn2325(m, aQ)
		a = m.M
		dK = -1
		goto bc
	}
	kr = Fn1964(m, e, aQ, b6)
	a = m.M
	if 0 <= kr {
		goto gk
	}
	gI = -1
gl:
	Fn2325(m, aQ)
	a = m.M
	Fn2325(m, b6)
	a = m.M
	dK = gI
	goto bc
gk:
	ks = Fn1964(m, d, b6, aQ)
	a = m.M
	gI = ks >> 31
	goto gl
dN:
	b7 = Fn1784(m, 76)
	a = m.M
	if b7 == 0 {
		Fn2325(m, aR)
		a = m.M
		dL = -1
		goto bd
	}
	kt = Fn1964(m, e, aR, b7)
	a = m.M
	if 0 <= kt {
		goto gm
	}
	gJ = -1
gn:
	Fn2325(m, aR)
	a = m.M
	Fn2325(m, b7)
	a = m.M
	dL = gJ
	goto bd
gm:
	ku = Fn1964(m, d, b7, aR)
	a = m.M
	gJ = ku >> 31
	goto gn
}
func Fn8114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var da, b, db, f, dc, dd, Q, de, df, dg, aA, aW, dh, aX, di, aY int32
	var R, dj, dk, dl, dm, dn, do, dp, dq, dr, aZ, ds, r, dt, du, a0 int32
	var A, a1, a2, a3, a4, a5, a6, a7, dv, dw, dx, B, a8, dy, a9, aB int32
	var ba, bb, dz, dA, bc, bd, be, bf, dB, dC, dD, bg, dE, dF, bh, bi int32
	var aC, bj, d, bk, bl, dG, dH, bm, dI, dJ, S, dK, T, U, bn, bo int32
	var V, bp, bq, W, br, bs, bt, X, bu, bv, bw, bx, Y, by, bz, n int32
	var dL, bA, dM, bB, bC, dN, dO, C, Z, bD, dP, dQ, dR, s, dS, dT int32
	var dU, dV, dW, dX, dY, aa, bE, bF, h, bG, bH, bI, bJ, dZ, ab, bK int32
	var d0, t, bL, d1, bM, d2, D, bN, aD, bO, bP, ac, bQ, bR, d3, d4 int32
	var d5, ad, d6, ae, af, bS, bT, ag, d7, u, v, bU, bV, d8, ah, aE int32
	var bW, bX, d9, ea, E, eb, ai, aj, ec, ed, F, ee, bY, ak, aF, bZ int32
	var b0, aG, al, aH, o, ef, G, w, aI, b1, eg, b2, aJ, b3, b4, q int32
	var b5, b6, b7, b8, b9, ca, am, cb, cc, cd, an, ce, cf, eh, cg, ei int32
	var x, ch, ej, ek, H, aK, ci, cj, ao, aL, el, I, em, J, y, aM int32
	var ck, en, cl, aN, cm, cn, j, co, cp, cq, eo, ep, eq, er, cr, cs int32
	var ct, cu, cv, aO, es, k, ap, et, eu, ev, K, cw, aq, cx, cy, cz int32
	var ew, cA, cB, cC, ex, i, ar, cD, ey, ez, eA, cE, eB, L, eC, cF int32
	var aP, as, eD, cG, eE, cH, aQ, at, eF, cI, au, eG, cJ, g, eH, av int32
	var cK, eI, eJ, eK, eL, cL, aR, cM, N, cN, aw, cO, cP, cQ, eM, eN int32
	var eO, eP, cR, eQ, cS, cT, cU, aS, eR, l, ax, eS, eT, eU, O, cV int32
	var ay, cW, cX, cY, eV, eW, z, eX, cZ, eY, c0, c1, eZ, c2, P, aT int32
	var c3, c4, az, c, aU, c5, c6, e int32
	var e0, e1, p, c7, c8, aV, c9 int64
	_, _, _, _, _, _, _ = dH, dX, d5, ee, er, eL, eO
	da = m.G0
	b = da - 128
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto z
	}
	db = Fn4626(m, 16871537, l2, 1, 2)
	a = m.M
	if db != 0 {
		goto z
	}
	e = 0
b:
	m.G0 = b + 128
	return e
z:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		R = 0
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dd = m.G0
	Q = dd - 16
	m.G0 = Q
	de = Fn1789(m, dc, Q+12)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if df == 0 {
		aA = de
		goto R
	}
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dg, 16788227)
	a = m.M
	aA = -1
R:
	m.G0 = Q + 16
	if aA != -1 {
		R = aA
		goto j
	}
	aW = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(dh+88)))
	if aX == aW {
		aY = aW
		goto S
	}
	di = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = di
S:
	if aY == 0 {
		R = -1
		goto j
	}
	e = 0
	goto b
j:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < dj) {
		dk = 0
		dl = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, dl, 16798682)
		a = m.M
		e = dk
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dm != 0 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, do, 16930704)
		a = m.M
		e = dn
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+60)))
	if dp != dr {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aZ == 0 {
		goto U
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	a7 = int32(uint32(ds) >> 31)
V:
	if !(a7 < 1) {
		dv = 0
		dw = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, dw, 16996673)
		a = m.M
		e = dv
		goto b
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
X:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if dB != 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	Fn4467(m, dD, 16904675)
	a = m.M
	c = f
a:
	aU = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		e = aU
		goto b
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		e = aU
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = aU
	goto b
T:
	dx = m.G0
	B = dx - 16
	m.G0 = B
	a8 = Fn2340(m, l0, 19708364, B+12)
	a = m.M
	if a8 < 1 {
		bc = a8
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a9 = Fn2345(m, dy)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb
	if bb != 0 {
		goto B
	}
	Fn2323(m, aB)
	a = m.M
B:
	if a9 < 1 {
		bc = a9
		goto A
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, dA, 16996673)
	a = m.M
	be = dz
Z:
	m.G0 = B + 16
	if be != 0 {
		goto W
	}
	e = 0
	goto b
U:
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r == 0 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, du, 16930704)
		a = m.M
		e = dt
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
aa:
	A = Fn2349(m, r, 19708364)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto C
	}
	Fn2323(m, r)
	a = m.M
C:
	if A == 0 {
		e = 0
		goto b
	}
	a3 = Fn2345(m, A)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto D
	}
	Fn2323(m, A)
	a = m.M
D:
	a6 = 0
	if a3 < a6 {
		e = a6
		goto b
	}
	a7 = a3
	goto V
A:
	if bc != 0 {
		goto ab
	}
	bd = 19619644
ac:
	be = bd
	goto Z
ab:
	bd = 0
	goto ac
Y:
	switch R {
	case 0:
		d = f
		goto E
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 8589934593
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[7]))
	d5 = Fn4454(m, d4, 17016210, b)
	a = m.M
	c = f
	goto a
af:
	ad = 0
	d6 = m.G0
	ae = d6 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l0
	af = Fn920(m, 19712252, ae+12, -2147483647, ad)
	a = m.M
	if af != 0 {
		goto ag
	}
	ag = -1
k:
	m.G0 = ae + 16
	if ag < 0 {
		c = d
		goto a
	}
	d7 = m.G0
	u = d7 - 32
	m.G0 = u
	v = Fn577(m, d)
	a = m.M
	if v != 0 {
		goto ah
	}
	E = -1
e:
	m.G0 = u + 32
	if E < 0 {
		c = d
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1029 < uint64(p+5) {
		goto ai
	}
	o = base.I32_wrap_i64(p)<<4 + 19674560
f:
	if o == 0 {
		c = d
		goto a
	}
	ef = m.G0
	G = ef - 16
	m.G0 = G
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if w != 0 {
		goto aj
	}
	aI = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	eg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aI < eg {
		goto ak
	}
	Fn4467(m, b1, 16798682)
	a = m.M
	q = aI
g:
	m.G0 = G + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto F
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto F
	}
	Fn2323(m, o)
	a = m.M
F:
	if q == 0 {
		c = d
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto G
	}
	Fn2323(m, q)
	a = m.M
G:
	b9 = 0
	ca = l0 + 68
	am = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	if am == b9 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cc
	if cc != 0 {
		goto l
	}
	Fn2323(m, am)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	cd = l0 + 84
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cf
	if cf != 0 {
		goto m
	}
	Fn2323(m, an)
	a = m.M
m:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if eh == 0 {
		goto al
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ei = m.G0
	x = ei - 16
	m.G0 = x
	ch = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if p != 0 {
		goto H
	}
	if cg != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ch
	ej = Fn920(m, 19720188, x+12, -2147483647, 0)
	a = m.M
	H = ej
am:
	if H != 0 {
		goto an
	}
	ao = -1
n:
	m.G0 = x + 16
	if ao < 0 {
		c = d
		goto a
	}
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto ao
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = Fn1784(m, el)
	a = m.M
	if I == 0 {
		c = d
		goto a
	}
	em = m.G0
	J = em - 16
	m.G0 = J
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y != 0 {
		goto ap
	}
	aM = 0
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	en = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aM < en {
		goto aq
	}
	Fn4467(m, ck, 16798682)
	a = m.M
	j = aM
h:
	m.G0 = J + 16
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto I
	}
	Fn2323(m, I)
	a = m.M
I:
	if j == 0 {
		c = d
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if eo&8 != 0 {
		goto ar
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	eq = *(*int32)(unsafe.Add(a, _consts[3]))
	er = Fn4454(m, eq, 17023572, b+48)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		c = d
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		c = d
		goto a
	}
	Fn2323(m, j)
	a = m.M
	c = d
	goto a
ae:
	bm = Fn2344(m, f, 19674560, 2)
	a = m.M
	if bm < 0 {
		c = f
		goto a
	}
	if bm != 0 {
		goto as
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	Fn4467(m, dJ, 16813281)
	a = m.M
	c = f
	goto a
E:
	bk = 0
	bl = Fn2344(m, d, 19674560, bk)
	a = m.M
	if bl < bk {
		c = d
		goto a
	}
	if bl != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	dG = *(*int32)(unsafe.Add(a, _consts[7]))
	dH = Fn4454(m, dG, 16960484, b+16)
	a = m.M
	c = d
	goto a
ad:
	bg = Fn2344(m, f, 19674560, 2)
	a = m.M
	if bg < 0 {
		c = f
		goto a
	}
	if bg == 0 {
		dE = *(*int32)(unsafe.Add(a, uint32(l0+108)))
		dF = *(*int32)(unsafe.Add(a, uint32(dE+4)))
		Fn4467(m, dF, 16813209)
		a = m.M
		c = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto J
	}
	Fn2323(m, f)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	aC = 0
	bj = Fn920(m, 19722660, b+104, -2147483647, aC)
	a = m.M
	if bj == aC {
		e = aC
		goto b
	}
	d = bj
	goto E
as:
	S = 0
	dK = m.G0
	T = dK - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l0
	U = Fn920(m, 19712252, T+12, -2147483647, S)
	a = m.M
	if U != 0 {
		goto at
	}
	V = -1
o:
	m.G0 = T + 16
	if V < 0 {
		c = f
		goto a
	}
	bp = 0
	bq = l0 + 68
	W = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	if W == bp {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		goto p
	}
	Fn2323(m, W)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	bt = l0 + 84
	X = *(*int32)(unsafe.Add(a, uint32(bt)))
	if X == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto q
	}
	Fn2323(m, X)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bw == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = 0
	Y = Fn920(m, 19720188, b+104, -2147483647, bx)
	a = m.M
	if Y == bx {
		c = f
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto r
	}
	Fn2323(m, Y)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n != 0 {
		goto au
	}
	dL = 0
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dL < dM {
		goto av
	}
	Fn4467(m, bA, 16798682)
	a = m.M
K:
	if n == 0 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 8589934592
	bC = b + 96
	dN = 0
	dO = m.G0
	C = dO - 16
	m.G0 = C
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == dN {
		goto aw
	}
	s = Fn2349(m, n, 19720692)
	a = m.M
	if s != 0 {
		goto ax
	}
	h = 0
d:
	m.G0 = C + 16
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto L
	}
	Fn2323(m, n)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto M
	}
	Fn2323(m, f)
	a = m.M
M:
	if h != 0 {
		goto ay
	}
	e = 0
	goto b
at:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		V = S
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		V = S
		goto o
	}
	Fn2323(m, U)
	a = m.M
	V = S
	goto o
au:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bB + 1
az:
	goto K
av:
	Fn4467(m, bA, 16930704)
	a = m.M
	goto K
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if bD == 0 {
		goto aA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if dP != 0 {
		h = 0
		goto d
	}
aA:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, Z, dR, 16896653)
	a = m.M
	h = dQ
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bC
	dS = Fn2373(m, s)
	a = m.M
	if dS != 0 {
		goto aB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[3]))
	dX = Fn4459(m, Z, dW, 16904163, C)
	a = m.M
	aa = dV
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		h = aa
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		h = aa
		goto d
	}
	Fn2323(m, s)
	a = m.M
	h = aa
	goto d
aB:
	dY = Fn910(m, Z, s, 16873681, bC)
	a = m.M
	aa = dY
	goto aC
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if dZ == 0 {
		e = h
		goto b
	}
	ab = 0
	bK = Fn2344(m, h, 19674560, 2)
	a = m.M
	if bK < ab {
		goto aD
	}
	d0 = m.G0
	t = d0 - 16
	m.G0 = t
	bL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bK == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bL
	d1 = Fn920(m, 19720188, t+4, -2147483647, 0)
	a = m.M
	D = d1
	bN = 1
aF:
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(bN)
	if D != 0 {
		goto aG
	}
	ac = -1
s:
	m.G0 = t + 16
	if ac == 0 {
		e = h
		goto b
	}
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		e = ab
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		e = ab
		goto b
	}
	Fn2323(m, h)
	a = m.M
	e = ab
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 19674560
	bM = 0
	d2 = Fn920(m, 19721116, t+8, -2147483646, bM)
	a = m.M
	D = d2
	bN = bM
	goto aF
aG:
	aD = 0
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		ac = aD
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		ac = aD
		goto s
	}
	Fn2323(m, D)
	a = m.M
	ac = aD
	goto s
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bS {
		ag = ad
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bT
	if bT != 0 {
		ag = ad
		goto k
	}
	Fn2323(m, af)
	a = m.M
	ag = ad
	goto k
ah:
	bU = -1
	bV = 1
	d8 = Fn1805(m, v, u, 21, bV, 0, bV)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if bU < d8 {
		goto aH
	}
	if 1073741823 < ah {
		E = bU
		goto e
	}
	aE = -1
	bW = ah + aE
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		E = aE
		goto e
	}
	Fn2323(m, v)
	a = m.M
	E = aE
	goto e
aH:
	if 1073741823 < ah {
		goto N
	}
	bX = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto N
	}
	Fn2323(m, v)
	a = m.M
N:
	e0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b+104))) = e0
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b+112))) = d9
	e1 = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(b+116))) = e1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	*(*uint8)(unsafe.Add(a, uint32(b+124))) = uint8(ea)
	E = 0
	goto e
ai:
	if 2147483646 < uint64(p+1073741823) {
		goto aI
	}
	eb = 0
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	if aj == eb {
		goto aJ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14]))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[15]))) = ed + -1
	Fn2386(m, aj)
	a = m.M
	ak = aj
aK:
	aF = base.I32_wrap_i64(p)
	bZ = aF >> 31
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = aF ^ bZ - bZ
	b0 = 8
	*(*int32)(unsafe.Add(a, uint32(ak+b0))) = int32(uint32(aF)>>30)&2 | b0
	o = ak
	goto f
aI:
	c7 = p >> 63
	c8 = p ^ c7 - c7
	if uint64(c8) < 1152921504606846976 {
		goto aL
	}
	aG = 3
aM:
	al = Fn1781(m, aG)
	a = m.M
	if al != 0 {
		goto aN
	}
	o = 0
	goto f
aJ:
	F = Fn2589(m, 16)
	a = m.M
	if F == 0 {
		ee = Fn4493(m)
		a = m.M
		o = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19610276
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bY + 1
aO:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 1
	ak = F
	goto aK
aN:
	*(*int32)(unsafe.Add(a, uint32(al+8))) = aG<<3 | base.I32_wrap_i64(int64(uint64(p)>>62))&2
	aH = al + 12
	aV = c8
aP:
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.I32_wrap_i64(aV) & 1073741823
	c9 = int64(uint64(aV) >> 30)
	if c9 != 0 {
		aH = aH + 4
		aV = c9
		goto aP
	}
	o = al
	goto f
aL:
	aG = 2
	goto aM
aj:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	aJ = Fn920(m, 19720692, G+8, -2147483646, 0)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		q = aJ
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		q = aJ
		goto g
	}
	Fn2323(m, w)
	a = m.M
	q = aJ
	goto g
ak:
	Fn4467(m, b1, 16930704)
	a = m.M
	q = aI
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(x))) = 17038680
	ek = Fn915(m, ch, 19721116, 17019319, x)
	a = m.M
	H = ek
	goto am
an:
	aK = 0
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		ao = aK
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		ao = aK
		goto n
	}
	Fn2323(m, H)
	a = m.M
	ao = aK
	goto n
O:
	eV = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if eV != 0 {
		goto aR
	}
	e = d
	goto b
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 17038680
	cT = 16780273
	cU = b + 32
	aS = 0
	eR = m.G0
	l = eR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cT
	ax = Fn5126(m, cT, aS)
	a = m.M
	if ax < aS {
		O = aS
		goto t
	}
	if ax != 0 {
		goto aS
	}
	O = 19619644
t:
	m.G0 = l + 16
	if O == 0 {
		c = d
		goto a
	}
	cV = l0 + 84
	ay = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = O
	if ay == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cX
	if cX != 0 {
		goto u
	}
	Fn2323(m, ay)
	a = m.M
u:
	cY = cS
	goto O
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cl + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = y
	aN = Fn920(m, 19719520, J+8, -2147483646, 0)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		j = aN
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		j = aN
		goto h
	}
	Fn2323(m, y)
	a = m.M
	j = aN
	goto h
aq:
	Fn4467(m, ck, 16930704)
	a = m.M
	j = aM
	goto h
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cu = 16963681
	cv = b + 80
	aO = 0
	es = m.G0
	k = es - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cu
	ap = Fn5126(m, cu, aO)
	a = m.M
	if ap < aO {
		K = aO
		goto v
	}
	if ap != 0 {
		goto aU
	}
	K = 19619644
v:
	m.G0 = k + 16
	if K == 0 {
		c = d
		goto a
	}
	cw = l0 + 84
	aq = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = K
	if aq == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cy
	if cy != 0 {
		goto w
	}
	Fn2323(m, aq)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if ew != 0 {
		goto aV
	}
	cA = 19571624
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = b + 64
	ex = m.G0
	i = ex - 16
	m.G0 = i
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if cz == cB {
		goto aX
	}
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cz | cE
	eB = Fn2368(m, ar, i+12, 19709856, i+8)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if -1 < eB {
		goto aY
	}
	if L&1 != 0 {
		goto P
	}
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	cF = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cF
	if cF != 0 {
		goto P
	}
	Fn2323(m, L)
	a = m.M
P:
	aP = 0
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if as&1 != 0 {
		g = aP
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(as)))
	cG = eD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cG
	if cG != 0 {
		g = aP
		goto c
	}
	Fn2323(m, as)
	a = m.M
	g = aP
c:
	m.G0 = i + 16
	eH = m.G0
	av = eH - 16
	m.G0 = av
	if g == 0 {
		N = -1
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if eI&16 != 0 {
		N = 0
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eJ
	eK = *(*int32)(unsafe.Add(a, _consts[3]))
	eL = Fn4454(m, eK, 17023138, av)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		N = -1
		goto i
	}
	aR = -1
	cM = cL + aR
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		N = aR
		goto i
	}
	Fn2323(m, g)
	a = m.M
	N = aR
i:
	m.G0 = av + 16
	if N < 0 {
		c = d
		goto a
	}
	cN = l0 + 68
	aw = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = g
	if aw == 0 {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cP
	if cP != 0 {
		goto x
	}
	Fn2323(m, aw)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	eM = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+87))))
	if eN&16 != 0 {
		goto aZ
	}
	eO = Fn4492(m)
	a = m.M
	cR = -1
a0:
	if aL <= cR {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn4467(m, eQ, 16854948)
	a = m.M
	c = d
	goto a
aU:
	et = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = et
	if ap == 1 {
		eu = Fn5127(m, k+8, k+4)
		a = m.M
		K = eu
		goto v
	}
	ev = Fn5128(m, k+8, k+4, 0, ap)
	a = m.M
	K = ev
	goto v
aV:
	cA = 19571608
	goto aW
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if cD == 0 {
		goto a2
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if ey != 0 {
		g = 0
		goto c
	}
a2:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4466(m, ar, eA, 16896653)
	a = m.M
	g = ez
	goto c
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cC
	cH = -2
	aQ = Fn922(m, ar, eE&cH, L&cH, cC)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&1 != 0 {
		goto Q
	}
	eF = *(*int32)(unsafe.Add(a, uint32(at)))
	cI = eF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	if cI != 0 {
		goto Q
	}
	Fn2323(m, at)
	a = m.M
Q:
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if au&1 != 0 {
		g = aQ
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(au)))
	cJ = eG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cJ
	if cJ != 0 {
		g = aQ
		goto c
	}
	Fn2323(m, au)
	a = m.M
	g = aQ
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = aL
	cY = ct
	goto O
aZ:
	eP = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	cR = eP
	goto a0
aS:
	eS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eS
	if ax == 1 {
		eT = Fn5127(m, l+8, l+4)
		a = m.M
		O = eT
		goto t
	}
	eU = Fn5128(m, l+8, l+4, 0, ax)
	a = m.M
	O = eU
	goto t
aR:
	eW = m.G0
	z = eW - 16
	m.G0 = z
	if p == 0 {
		goto a3
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c0 = eX
a4:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 19674560
	c1 = 0
	eZ = Fn920(m, 19721116, z+8, -2147483646, c1)
	a = m.M
	c2 = c1
	P = eZ
a5:
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(c2)
	if P != 0 {
		goto a6
	}
	az = -1
y:
	m.G0 = z + 16
	if -1 < az {
		e = d
		goto b
	}
	c = d
	goto a
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if cY != 0 {
		c0 = cZ
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cZ
	eY = Fn920(m, 19720188, z+4, -2147483647, 0)
	a = m.M
	c2 = 1
	P = eY
	goto a5
a6:
	aT = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		az = aT
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		az = aT
		goto y
	}
	Fn2323(m, P)
	a = m.M
	az = aT
	goto y
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, c, q, G, cw, cx, d, b, aR, r, aS, f, aT, aU, y, cy int32
	var h, H, i, al, aV, cz, cA, aW, cB, am, z, cC, j, O, cD, an int32
	var aX, cE, cF, cG, aY, aZ, ao, a0, cH, cI, s, A, a1, cJ, a2, a3 int32
	var cK, cL, a4, cM, B, a5, cN, k, P, cO, ap, a6, cP, cQ, cR, a7 int32
	var a8, aq, a9, cS, cT, t, ar, ba, C, Q, as, bb, cU, cV, g, bc int32
	var bd, be, R, bf, bg, at, au, S, T, I, J, av, cW, cX, cY, aw int32
	var cZ, c0, ax, U, bh, bi, bj, bk, ay, bl, c1, bm, c2, bn, az, u int32
	var aA, c3, c4, c5, bo, bp, c6, aB, bq, br, bs, c7, aC, aD, bt, bu int32
	var v, l, aE, w, c8, c9, V, W, da, db, bv, bw, aF, K, bx, by int32
	var bz, bA, bB, aG, bC, dc, bD, dd, e, bE, bF, bG, bH, X, Y, bI int32
	var Z, bJ, aa, bK, bL, aH, aI, ab, bM, aJ, de, aK, aL, aM, bN, df int32
	var bO, dg, bP, bQ, dh, bR, bS, bT, bU, di, dj, bV, bW, bX, D, E int32
	var o, bY, bZ, b0, ac, ad, ae, b1, b2, dk, dl, af, b3, b4, dm, dn int32
	var ag, b5, b6, aN, aO, b7, ah, b8, b9, ca, do, dp, cb, cc, ai, cd int32
	var ce, cf, dq, dr, cg, ds, F, ch, dt, n, aj, du, aP, ci, dv, dw int32
	var dx, cj, ck, aQ, cl, dy, dz, x, cm, cn, co, L, N, p, cp, cq int32
	var cr, cs, ct, cu, ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cx, cE, cF, cH, cI, cP, cQ, cS, cT, cV, dj, dv, dw, dy, dz
	cv = m.G0
	c = cv - 80
	m.G0 = c
	q = l2 & 2147483647
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G <= q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = Fn4454(m, cw, 16914599, c)
	a = m.M
	ak = 0
h:
	m.G0 = c + 80
	return ak
D:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 1
E:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
G:
	aU = 8
	y = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	if l3 != 0 {
		goto H
	}
	h = 0
I:
	H = r + 16
	i = *(*int32)(unsafe.Add(a, uint32(r+aU)))
	if y != 0 {
		ar = h
		goto i
	}
	al = 0
	if q != al-h {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aV+85))))
	if cz&8 == 0 {
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+cA)))
	if aW != 0 {
		goto L
	}
K:
	cB = Fn889(m, d, b, H, i&2147483647, 0)
	a = m.M
	p = cB
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if cq != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto p
	}
	Fn2323(m, r)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		ak = p
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		ak = p
		goto h
	}
	Fn2323(m, f)
	a = m.M
	ak = p
	goto h
H:
	cy = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = cy
	goto I
i:
	ba = h + y
	C = q - G + i
	Q = ba + C
	as = ar + Q
	if as < 11 {
		g = c + 32
		goto q
	}
	bb = Fn2579(m, as<<2)
	a = m.M
	if bb != 0 {
		g = bb
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = Fn1228(m, cU)
	a = m.M
	p = 0
	goto b
J:
	if -1 < l2 {
		ar = al
		goto i
	}
	if i != 1 {
		ar = al
		goto i
	}
	A = l1 + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	a2 = q + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a3+85))))
	if cK&8 == 0 {
		goto M
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+cL)))
	if a4 != 0 {
		goto N
	}
M:
	cM = Fn889(m, d, b, A, a2&2147483647, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	p = cM
	goto b
L:
	am = 0
	z = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, H, i, am)
	a = m.M
	cC = m.G0
	j = cC - 64
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if z != 0 {
		goto O
	}
	if O == 0 {
		goto P
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cD != 0 {
		s = 0
		goto c
	}
P:
	an = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	cE = Fn4459(m, d, aX, 16854222, j+16)
	a = m.M
	s = an
c:
	m.G0 = j + 64
	p = s
	goto b
O:
	if O == 0 {
		s = z
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cG == 0 {
		s = z
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto r
	}
	Fn2323(m, z)
	a = m.M
r:
	ao = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = b
	cH = Fn4489(m, d, a0, 16794399, j+48)
	a = m.M
	s = ao
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	cF = Fn4459(m, d, aX, 16854176, j)
	a = m.M
	s = an
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = am
	cI = Fn4489(m, d, a0, 16794356, j+32)
	a = m.M
	s = ao
	goto c
N:
	B = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, A, a2, l3)
	a = m.M
	a5 = 0
	cN = m.G0
	k = cN - 64
	m.G0 = k
	P = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if B != 0 {
		goto S
	}
	if P == 0 {
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if cO != 0 {
		t = 0
		goto d
	}
T:
	ap = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	cP = Fn4459(m, d, a6, 16854222, k+16)
	a = m.M
	t = ap
d:
	m.G0 = k + 64
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	p = t
	goto b
S:
	if P == 0 {
		t = B
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if cR == 0 {
		t = B
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto s
	}
	Fn2323(m, B)
	a = m.M
s:
	aq = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = b
	cS = Fn4489(m, d, a9, 16794399, k+48)
	a = m.M
	t = aq
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	cQ = Fn4459(m, d, a6, 16854176, k)
	a = m.M
	t = ap
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = a5
	cT = Fn4489(m, d, a9, 16794356, k+32)
	a = m.M
	t = aq
	goto d
q:
	if y != 0 {
		goto W
	}
	if h == 0 {
		D = l3
		goto f
	}
	bc = h << 2
	if bc == 0 {
		D = l3
		goto f
	}
	bd = 2
	base.MemoryCopy(m, g+C<<(uint(bd)%32), l1+q<<(uint(bd)%32), bc)
	D = l3
f:
	E = D
	o = g
X:
	if G == 0 {
		goto Y
	}
	if 1 <= i {
		goto Z
	}
	ai = 0
t:
	if q <= G {
		goto g
	}
	cd = (l2 - ai) << 2
	if cd == 0 {
		goto g
	}
	ce = 2
	base.MemoryCopy(m, o+i<<(uint(ce)%32), l1+ai<<(uint(ce)%32), cd)
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(cf+85))))
	if dq&8 == 0 {
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+dr)))
	if cg != 0 {
		goto ab
	}
aa:
	ds = Fn889(m, d, b, o, C&2147483647, E)
	a = m.M
	cm = ds
ac:
	if y == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		goto j
	}
	Fn2323(m, E)
	a = m.M
j:
	L = cm
	N = o
k:
	if N == c+32 {
		p = L
		goto b
	}
	Fn2582(m, N)
	a = m.M
	p = L
	goto b
W:
	if 1 <= h {
		goto ad
	}
	be = 0
	v = be
	l = be
ae:
	aE = h - v
	w = ba - aE
	if w != 0 {
		goto af
	}
	e = 19731580
l:
	if e == 0 {
		goto ag
	}
	if v < 1 {
		goto u
	}
	bE = 2
	bF = g + Q<<(uint(bE)%32)
	bG = e + y<<(uint(bE)%32)
	if v == 1 {
		aI = 0
		goto ah
	}
	bH = 0
	X = bG + 20
	Y = bF
	bI = bH
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(X+-4))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	bL = 8
	aH = bI + -2
	if bH-v&2147483646 != aH {
		X = X + bL
		Y = Y + bL
		bI = aH
		goto ai
	}
	if v&1 == 0 {
		goto u
	}
	aI = 0 - aH
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(bF+aI<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(bG+16+aI<<2))) = ab
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if h == v {
		goto am
	}
	aJ = l
an:
	de = Fn1938(m, aJ, c+20, c+28, c+24, 0)
	a = m.M
	if de == 0 {
		goto ao
	}
	aK = e + 16
	aL = g + C<<2
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aL))) = df
	bO = 4
	dg = Fn1938(m, aJ, c+20, c+28, c+24, 0)
	a = m.M
	if dg != 0 {
		aK = aK + bO
		aL = aL + bO
		goto ap
	}
ao:
	if l == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto m
	}
	Fn2323(m, l)
	a = m.M
m:
	dh = base.I32_div_s(as, int32(10))
	if g == c+32 {
		D = e
		goto f
	}
	bR = aE + h
	if bR < 7 {
		D = e
		goto f
	}
	if bR <= dh {
		D = e
		goto f
	}
	bS = Fn2581(m, g, (Q-aE)<<2)
	a = m.M
	if bS != 0 {
		E = e
		o = bS
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto v
	}
	Fn2323(m, e)
	a = m.M
v:
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = Fn1228(m, di)
	a = m.M
	L = 0
	N = g
	goto k
a:
	L = 0
	N = g
	goto k
w:
	Fn2323(m, bX)
	a = m.M
	L = 0
	N = g
	goto k
ad:
	R = 2
	bf = 0
	bg = h
	at = l3 + 16
	au = l1 + q<<(uint(R)%32)
	S = bf
	T = bf
ar:
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av == 19614240 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if cW&536870912 != 0 {
		goto n
	}
	cX = Fn2866(m, av, 19614240)
	a = m.M
	if cX != 0 {
		goto n
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	aw = -1
as:
	if aw < 0 {
		goto a
	}
	if aw != 1 {
		goto at
	}
	if T != 0 {
		u = T
		goto au
	}
	if f == 0 {
		goto av
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&32 != 0 {
		goto aw
	}
av:
	Fn4503(m, 16937485, 4552)
	a = m.M
	az = 0
ax:
	if az == 0 {
		goto a
	}
	u = az
au:
	aA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if c3&32 != 0 {
		goto ay
	}
	if aA == 19614240 {
		goto az
	}
	c4 = Fn2866(m, aA, 19614240)
	a = m.M
	if c4 == 0 {
		goto aA
	}
az:
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c5, 16789825)
	a = m.M
	aB = -1
x:
	if -1 < aB {
		aC = S
		aD = u
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br == 0 {
		bX = u
		goto w
	}
	goto a
aB:
	v = aC
	l = aD
	goto ae
n:
	cY = Fn1989(m, f, I)
	a = m.M
	aw = cY
	goto as
y:
	bt = 4
	bu = bg + -1
	if bu != 0 {
		bg = bu
		at = at + bt
		au = au + bt
		S = aC
		T = aD
		goto ar
	}
	goto aB
at:
	bs = S << 2
	*(*int32)(unsafe.Add(a, uint32(g+C<<(uint(R)%32)+y<<(uint(R)%32)+bs))) = J
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(g+Q<<(uint(R)%32)+bs))) = c7
	aC = S + 1
	aD = T
	goto y
aw:
	ax = 0
	U = Fn2003(m, f, ax)
	a = m.M
	if U == ax {
		bn = ax
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+3836)))
	bj = bi + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ay = U + -8
	*(*int32)(unsafe.Add(a, uint32(bk))) = ay
	bl = U + -4
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | c1&3
	bm = bh + 3824
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	bn = U
aC:
	az = bn
	goto ax
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bo + 1
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bp + 1
aE:
	c6 = Fn1946(m, u, I, J)
	a = m.M
	aB = c6
	goto x
aA:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aB = -1
	goto x
ag:
	if l == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto a
	}
	bX = l
	goto w
af:
	if !(-1 < w) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto l
	}
	if 20 < uint32(w) {
		goto aF
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	V = c9 + w<<3
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	if W == c8 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))) = da
	db = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15]))) = db + -1
	Fn2386(m, W)
	a = m.M
	aF = W
aG:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = -1
	K = aF
aH:
	bx = w << 2
	if bx == 0 {
		goto aI
	}
	base.MemoryFill(m, K+16, int32(0), bx)
aI:
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+3836)))
	bA = bz + 4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = K + -8
	*(*int32)(unsafe.Add(a, uint32(bB))) = aG
	bC = K + -4
	dc = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB | dc&3
	bD = by + 3824
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dd + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA))) = aG
	e = K
	goto l
A:
	e = 0
	goto l
aJ:
	bw = Fn4493(m)
	a = m.M
	if bw != 0 {
		K = bw
		goto aH
	}
	goto A
z:
	bv = Fn4590(m, 19637168, w)
	a = m.M
	if bv != 0 {
		aF = bv
		goto aG
	}
	goto A
aF:
	if 536870907 < uint32(w) {
		goto aJ
	}
	goto z
am:
	aJ = f
	goto an
B:
	b9 = b8 << 2
	ca = *(*int32)(unsafe.Add(a, uint32(H+b9)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ca != do {
		cb = ca
		cc = ah
		goto aK
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+ah<<2)))
	cb = dp
	cc = ah + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(o+b9))) = cb
	ai = cc
	goto t
aL:
	if i&1 == 0 {
		ai = ag
		goto t
	}
	ah = ag
	b8 = aN
	goto B
Y:
	aO = i << 2
	if aO == 0 {
		goto aM
	}
	base.MemoryCopy(m, o, H, aO)
aM:
	b7 = l2 << 2
	if b7 == 0 {
		goto g
	}
	base.MemoryCopy(m, o+aO, l1, b7)
	goto g
Z:
	bY = 0
	if i == 1 {
		ah = bY
		b8 = bY
		goto B
	}
	bZ = 0
	b0 = l0 + 28
	ac = r + 20
	ad = o
	ae = bZ
	b1 = bZ
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac+-4)))
	dk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b2 == dk {
		goto aO
	}
	af = ae
	b3 = b2
aP:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b4 == dm {
		goto aQ
	}
	ag = af
	b5 = b4
aR:
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = b5
	b6 = 8
	aN = b1 + 2
	if i&2147483646 == aN {
		goto aL
	}
	ac = ac + b6
	ad = ad + b6
	ae = ag
	b1 = aN
	goto aN
aO:
	dl = *(*int32)(unsafe.Add(a, uint32(l1+ae<<2)))
	af = ae + 1
	b3 = dl
	goto aP
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(l1+af<<2)))
	ag = af + 1
	b5 = dn
	goto aR
ab:
	F = m.T0[cg].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, o, C, E)
	a = m.M
	ch = 0
	dt = m.G0
	n = dt - 64
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if F != 0 {
		goto aS
	}
	if aj == 0 {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if du != 0 {
		x = 0
		goto e
	}
aT:
	aP = 0
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == aP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b
	dv = Fn4459(m, d, ci, 16854222, n+16)
	a = m.M
	x = aP
e:
	m.G0 = n + 64
	cm = x
	goto ac
aS:
	if aj == 0 {
		x = F
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if dx == 0 {
		x = F
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto C
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto C
	}
	Fn2323(m, F)
	a = m.M
C:
	aQ = 0
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == aQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b
	dy = Fn4489(m, d, cl, 16794399, n+48)
	a = m.M
	x = aQ
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	dw = Fn4459(m, d, ci, 16854176, n)
	a = m.M
	x = aP
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ch
	dz = Fn4489(m, d, cl, 16794356, n+32)
	a = m.M
	x = aQ
	goto e
}
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ba, D, s, ab, K, ac, L, G, bb, bc, ad, g, bd, be, bf, H int32
	var bg, E, ae, b, d, I, af, J, N, bh, bi, O, ag, P, Q, bj int32
	var ah, bk, ai, F, A, R, aj, bl, r, bm, bn, bo, bp, ak, bq, al int32
	var S, t, am, an, br, B, bs, ao, ap, aq, bt, ar, h, bu, bv, as int32
	var at, au, u, av, aw, bw, bx, ax, T, by, bz, bA, ay, i, bB, bC int32
	var bD, U, az, v, aA, aB, bE, aC, bF, aD, V, bG, bH, bI, aE, j int32
	var bJ, bK, bL, w, aF, aG, bM, bN, aH, W, bO, bP, bQ, aI, k, bR int32
	var bS, bT, c, e, aJ, l, bU, aK, bV, aL, aM, x, aN, aO, bW, aP int32
	var bX, aQ, X, bY, bZ, b0, aR, n, b1, b2, b3, aS, y, aT, aU, b4 int32
	var aV, b5, aW, Y, b6, b7, b8, aX, o, b9, ca, cb, z, aY, aZ, cc int32
	var cd, a0, Z, ce, cf, cg, a1, p, ch, ci, cj, ck, cl, q int32
	var cm, cn, a2, co, aa, cp, a3, a4, a5, a6, f, C, a7, a8, a9 int64
	var cq float32
	_, _, _, _, _, _, _, _ = be, bv, bC, bK, bS, b2, ca, ci
	ba = m.G0
	D = ba - 16
	m.G0 = D
	if l4 == 0 {
		goto c
	}
	s = l4
h:
	ab = *(*int32)(unsafe.Add(a, uint32(s+516)))
	if ab != 0 {
		s = ab
		goto h
	}
	K = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s+592)))
	if 4294966647 < uint32(ac) {
		G = K
		goto i
	}
	cm = *(*int64)(unsafe.Add(a, uint32(s+608)))
	L = ac + 648
	if uint64(base.I64_extend_i32_u(L)) < uint64(cm) {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(s+560)))
	cq = *(*float32)(unsafe.Add(a, uint32(s+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(L), base.F32_convert_i64_u(cn)), cq) == 0 {
		goto c
	}
	G = L
i:
	bb = *(*int32)(unsafe.Add(a, uint32(s+600)))
	if bb == 0 {
		q = K
		goto a
	}
	bc = m.G0
	ad = 48
	g = bc - ad
	m.G0 = g
	a2 = *(*int64)(unsafe.Add(a, uint32(s+560)))
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 1310
	*(*int32)(unsafe.Add(a, uint32(g+28))) = G
	*(*int32)(unsafe.Add(a, uint32(g+24))) = G
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 648
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(g+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(G), base.F32_convert_i64_u(a2)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	bd = *(*int32)(unsafe.Add(a, _consts[117]))
	be = Fn9489(m, bd, 17037889, g)
	a = m.M
	m.G0 = g + ad
	q = K
a:
	m.G0 = D + 16
	return q
c:
	if l1 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = m.T0[bf].(func(*base.Module, int32) int32)(m, 648)
	a = m.M
	if H != 0 {
		goto k
	}
	q = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ae
	d = b + 8
	if d != 0 {
		goto l
	}
	q = 0
	goto a
j:
	E = Fn9578(m, 648)
	a = m.M
	if E != 0 {
		goto m
	}
	q = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(H))) = 640
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(H+20))) = co
	bg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = bg
	b = H
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 640
	*(*int32)(unsafe.Add(a, uint32(E+24))) = 4454
	*(*int32)(unsafe.Add(a, uint32(E+20))) = 2035
	ae = 2036
	b = E
	goto d
l:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b+616))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+608))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+600))) = aa
	if l4 != 0 {
		goto n
	}
	I = 16967808
	Fn9261(m)
	a = m.M
	af = Fn9533(m, I, 61)
	a = m.M
	if af != I {
		goto o
	}
	A = 0
p:
	if A == 0 {
		S = 0
		goto e
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = R
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aj = D + 12
	bl = m.G0
	r = bl - 128
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	Fn9520(m, r, 0)
	a = m.M
	cp = Fn9522(m, r, 10, 1, 4294967295)
	a = m.M
	if aj == R {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+104))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + (bm - bn) + bo
q:
	m.G0 = r + 128
	bp = *(*int32)(unsafe.Add(a, _consts[121]))
	if bp != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ak == A {
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bq == 0 {
		S = base.I32_wrap_i64(cp)
		goto e
	}
f:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = al
	S = al
e:
	*(*int64)(unsafe.Add(a, uint32(b+616))) = 67108864
	*(*int32)(unsafe.Add(a, uint32(b+612))) = 1120403456
	*(*int32)(unsafe.Add(a, uint32(b+608))) = S
	*(*int64)(unsafe.Add(a, uint32(b+568))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+524))) = 0
r:
	t = d
s:
	am = *(*int32)(unsafe.Add(a, uint32(t+516)))
	if am != 0 {
		t = am
		goto s
	}
	an = t + 592
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	B = br + 648
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	bs = *(*int32)(unsafe.Add(a, uint32(t+600)))
	if uint32(bs) < 2 {
		goto t
	}
	ao = t + 596
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(B) <= uint32(ap) {
		aq = ap
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	aq = B
u:
	bt = m.G0
	ar = 48
	h = bt - ar
	m.G0 = h
	a3 = *(*int64)(unsafe.Add(a, uint32(t+560)))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = 1395
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aq
	*(*int32)(unsafe.Add(a, uint32(h+24))) = B
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 648
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(h+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(B), base.F32_convert_i64_u(a3)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	bu = *(*int32)(unsafe.Add(a, _consts[117]))
	bv = Fn9489(m, bu, 17037889, h)
	a = m.M
	m.G0 = h + ar
t:
	as = 16
	*(*int32)(unsafe.Add(a, uint32(b+416))) = as
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = at
	*(*int32)(unsafe.Add(a, uint32(b+as))) = at
	au = Fn8870(m, d, 256, 1405)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+428))) = au
	if au != 0 {
		goto v
	}
	u = d
w:
	av = *(*int32)(unsafe.Add(a, uint32(u+516)))
	if av != 0 {
		u = av
		goto w
	}
	aw = u + 592
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = bx + 8
	T = bw - ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = T
	by = *(*int32)(unsafe.Add(a, uint32(u+600)))
	if !(uint32(by) < 2) {
		bz = *(*int32)(unsafe.Add(a, uint32(u+596)))
		bA = m.G0
		ay = 48
		i = bA - ay
		m.G0 = i
		a4 = *(*int64)(unsafe.Add(a, uint32(u+560)))
		*(*int32)(unsafe.Add(a, uint32(i+40))) = 1407
		*(*int32)(unsafe.Add(a, uint32(i+28))) = bz
		*(*int32)(unsafe.Add(a, uint32(i+24))) = T
		*(*int32)(unsafe.Add(a, uint32(i+20))) = ax
		*(*int32)(unsafe.Add(a, uint32(i+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(i+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(T), base.F32_convert_i64_u(a4)))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = a4
		*(*int32)(unsafe.Add(a, uint32(i))) = u
		bB = *(*int32)(unsafe.Add(a, _consts[117]))
		bC = Fn9489(m, bB, 17037889, i)
		a = m.M
		m.G0 = i + ay
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bD].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+524))) = l4
	goto r
o:
	J = 0
	N = af - I
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[141]))))
	if bh != 0 {
		F = J
		goto b
	}
	bi = 0
	O = *(*int32)(unsafe.Add(a, _consts[142]))
	if O == bi {
		F = J
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag == 0 {
		F = J
		goto b
	}
	P = ag
	Q = O + 4
x:
	bj = Fn9542(m, I, P, N)
	a = m.M
	if bj != 0 {
		goto y
	}
	ah = P + N
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bk == 61 {
		goto z
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ai != 0 {
		P = ai
		Q = Q + 4
		goto x
	}
	F = J
b:
	A = F
	goto p
z:
	F = ah + 1
	goto b
v:
	U = Fn8870(m, d, 1024, 1410)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = U
	if U != 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+428)))
	if az == 0 {
		goto B
	}
	v = d
C:
	aA = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if aA != 0 {
		v = aA
		goto C
	}
	aB = v + 592
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = az + -8
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bF + 8
	V = bE - aD
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	bG = *(*int32)(unsafe.Add(a, uint32(v+600)))
	if !(uint32(bG) < 2) {
		bH = *(*int32)(unsafe.Add(a, uint32(v+596)))
		bI = m.G0
		aE = 48
		j = bI - aE
		m.G0 = j
		a5 = *(*int64)(unsafe.Add(a, uint32(v+560)))
		*(*int32)(unsafe.Add(a, uint32(j+40))) = 1412
		*(*int32)(unsafe.Add(a, uint32(j+28))) = bH
		*(*int32)(unsafe.Add(a, uint32(j+24))) = V
		*(*int32)(unsafe.Add(a, uint32(j+20))) = aD
		*(*int32)(unsafe.Add(a, uint32(j+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(j+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(V), base.F32_convert_i64_u(a5)))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = a5
		*(*int32)(unsafe.Add(a, uint32(j))) = v
		bJ = *(*int32)(unsafe.Add(a, _consts[117]))
		bK = Fn9489(m, bJ, 17037889, j)
		a = m.M
		m.G0 = j + aE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bL].(func(*base.Module, int32))(m, aC)
	a = m.M
B:
	w = d
D:
	aF = *(*int32)(unsafe.Add(a, uint32(w+516)))
	if aF != 0 {
		w = aF
		goto D
	}
	aG = w + 592
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bN + 8
	W = bM - aH
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	bO = *(*int32)(unsafe.Add(a, uint32(w+600)))
	if !(uint32(bO) < 2) {
		bP = *(*int32)(unsafe.Add(a, uint32(w+596)))
		bQ = m.G0
		aI = 48
		k = bQ - aI
		m.G0 = k
		a6 = *(*int64)(unsafe.Add(a, uint32(w+560)))
		*(*int32)(unsafe.Add(a, uint32(k+40))) = 1413
		*(*int32)(unsafe.Add(a, uint32(k+28))) = bP
		*(*int32)(unsafe.Add(a, uint32(k+24))) = W
		*(*int32)(unsafe.Add(a, uint32(k+20))) = aH
		*(*int32)(unsafe.Add(a, uint32(k+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(k+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(W), base.F32_convert_i64_u(a6)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = a6
		*(*int32)(unsafe.Add(a, uint32(k))) = w
		bR = *(*int32)(unsafe.Add(a, _consts[117]))
		bS = Fn9489(m, bR, 17037889, k)
		a = m.M
		m.G0 = k + aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bT].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = U + 1024
	if l3 != 0 {
		aJ = l3
		goto E
	}
	c = Fn8870(m, d, 192, 7865)
	a = m.M
	if c == 0 {
		goto F
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c+96))) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c+88))) = f
	*(*int64)(unsafe.Add(a, uint32(c+80))) = f
	*(*int64)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = f
	*(*int32)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(c+124))) = d
	*(*int64)(unsafe.Add(a, uint32(c+8))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c+28))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = d
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int64)(unsafe.Add(a, uint32(c+68))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(c+60))) = e
	*(*int32)(unsafe.Add(a, uint32(c+76))) = d
	*(*int64)(unsafe.Add(a, uint32(c+140))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+136))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+148))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+160))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c+164))) = f
	*(*int64)(unsafe.Add(a, uint32(c+172))) = f
	*(*int64)(unsafe.Add(a, uint32(c+180))) = f
	*(*int32)(unsafe.Add(a, uint32(c+188))) = e
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 1
	aJ = c
E:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b+412))) = l
	*(*int32)(unsafe.Add(a, uint32(b+392))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+404))) = l
	*(*int32)(unsafe.Add(a, uint32(b+340))) = l
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+512))) = C
	bU = 33
	*(*uint8)(unsafe.Add(a, uint32(b+520))) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l
	*(*int32)(unsafe.Add(a, uint32(b+152))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b+464))) = C
	aK = b + 256
	*(*int32)(unsafe.Add(a, uint32(aK))) = l
	*(*int64)(unsafe.Add(a, uint32(b+472))) = C
	*(*int32)(unsafe.Add(a, uint32(b+480))) = l
	*(*int64)(unsafe.Add(a, uint32(b+432))) = C
	*(*uint8)(unsafe.Add(a, uint32(b+440))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b+484))) = d
	*(*int32)(unsafe.Add(a, uint32(b+504))) = l
	*(*int64)(unsafe.Add(a, uint32(b+496))) = C
	*(*int64)(unsafe.Add(a, uint32(b+488))) = C
	*(*int32)(unsafe.Add(a, uint32(b+508))) = d
	Fn8871(m, d, l0)
	a = m.M
	if l0 == l {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bV != 0 {
		goto g
	}
	if l3 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+392))) = 0
G:
	Fn8872(m, d)
	a = m.M
	q = 0
	goto a
g:
	if l2 == 0 {
		goto H
	}
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b+260))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 19548980
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b+520))) = uint8(cl)
	q = d
	goto a
F:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b+392))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if aM == aL {
		goto I
	}
	x = d
J:
	aN = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if aN != 0 {
		x = aN
		goto J
	}
	aO = x + 592
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aM + -8
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bX + 8
	X = bW - aQ
	*(*int32)(unsafe.Add(a, uint32(aO))) = X
	bY = *(*int32)(unsafe.Add(a, uint32(x+600)))
	if !(uint32(bY) < 2) {
		bZ = *(*int32)(unsafe.Add(a, uint32(x+596)))
		b0 = m.G0
		aR = 48
		n = b0 - aR
		m.G0 = n
		a7 = *(*int64)(unsafe.Add(a, uint32(x+560)))
		*(*int32)(unsafe.Add(a, uint32(n+40))) = 1423
		*(*int32)(unsafe.Add(a, uint32(n+28))) = bZ
		*(*int32)(unsafe.Add(a, uint32(n+24))) = X
		*(*int32)(unsafe.Add(a, uint32(n+20))) = aQ
		*(*int32)(unsafe.Add(a, uint32(n+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(n+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(X), base.F32_convert_i64_u(a7)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = a7
		*(*int32)(unsafe.Add(a, uint32(n))) = x
		b1 = *(*int32)(unsafe.Add(a, _consts[117]))
		b2 = Fn9489(m, b1, 17037889, n)
		a = m.M
		m.G0 = n + aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[b3].(func(*base.Module, int32))(m, aP)
	a = m.M
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b+428)))
	if aS == 0 {
		goto K
	}
	y = d
L:
	aT = *(*int32)(unsafe.Add(a, uint32(y+516)))
	if aT != 0 {
		y = aT
		goto L
	}
	aU = y + 592
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aS + -8
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b5 + 8
	Y = b4 - aW
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	b6 = *(*int32)(unsafe.Add(a, uint32(y+600)))
	if !(uint32(b6) < 2) {
		b7 = *(*int32)(unsafe.Add(a, uint32(y+596)))
		b8 = m.G0
		aX = 48
		o = b8 - aX
		m.G0 = o
		a8 = *(*int64)(unsafe.Add(a, uint32(y+560)))
		*(*int32)(unsafe.Add(a, uint32(o+40))) = 1424
		*(*int32)(unsafe.Add(a, uint32(o+28))) = b7
		*(*int32)(unsafe.Add(a, uint32(o+24))) = Y
		*(*int32)(unsafe.Add(a, uint32(o+20))) = aW
		*(*int32)(unsafe.Add(a, uint32(o+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(o+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Y), base.F32_convert_i64_u(a8)))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
		*(*int32)(unsafe.Add(a, uint32(o))) = y
		b9 = *(*int32)(unsafe.Add(a, _consts[117]))
		ca = Fn9489(m, b9, 17037889, o)
		a = m.M
		m.G0 = o + aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[cb].(func(*base.Module, int32))(m, aV)
	a = m.M
K:
	z = d
M:
	aY = *(*int32)(unsafe.Add(a, uint32(z+516)))
	if aY != 0 {
		z = aY
		goto M
	}
	aZ = z + 592
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = cd + 8
	Z = cc - a0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z
	ce = *(*int32)(unsafe.Add(a, uint32(z+600)))
	if !(uint32(ce) < 2) {
		cf = *(*int32)(unsafe.Add(a, uint32(z+596)))
		cg = m.G0
		a1 = 48
		p = cg - a1
		m.G0 = p
		a9 = *(*int64)(unsafe.Add(a, uint32(z+560)))
		*(*int32)(unsafe.Add(a, uint32(p+40))) = 1425
		*(*int32)(unsafe.Add(a, uint32(p+28))) = cf
		*(*int32)(unsafe.Add(a, uint32(p+24))) = Z
		*(*int32)(unsafe.Add(a, uint32(p+20))) = a0
		*(*int32)(unsafe.Add(a, uint32(p+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(p+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Z), base.F32_convert_i64_u(a9)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = a9
		*(*int32)(unsafe.Add(a, uint32(p))) = z
		ch = *(*int32)(unsafe.Add(a, _consts[117]))
		ci = Fn9489(m, ch, 17037889, p)
		a = m.M
		m.G0 = p + a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[cj].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 19547088
	q = d
	goto a
}
