//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, g5, 16915269)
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
	Fn3722(m, u)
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
	hg = Fn4805(m)
	a = m.M
	hh = Fn3721(m, hg, 1)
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
	hr = Fn4805(m)
	a = m.M
	hs = Fn3721(m, hr, 1)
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
	hw = Fn4117(m)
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
	hz = Fn4805(m)
	a = m.M
	hA = Fn3721(m, hz, 1)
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
	O = Fn3502(m, N, i, cm, ai, ah, ce, cf, cg)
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
	Fn4734(m, 16797950, 17037819)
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
	hM = Fn4117(m)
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
	cp = Fn3506(m, ia, R, ai, ah+1, P, Q+-1, ib)
	a = m.M
	if cp == R {
		ay = R
		goto N
	}
	S = Fn3442(m, 2, cg)
	a = m.M
	if S == 0 {
		ay = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S+12))) = O
	*(*int32)(unsafe.Add(a, uint32(S+8))) = cp
	ic = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	id = Fn3504(m, S, ai, ah, P, Q, ic)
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
	iB = Fn89(m, l0, ix, iy, cN, iz, cP, 17050596, cI)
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
	Fn4116(m, il, 16915269)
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
	Fn3722(m, z)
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
	iT = Fn89(m, l0, iP, iQ, c5, iR, c7, 17050925, c0)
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
	jb = Fn89(m, l0, i7, i8, dn, i9, dp, 17050735, di)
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
	jt = Fn89(m, l0, jp, jq, dF, jr, dH, 17042251, dA)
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
	jC = Fn67(m, dP, 25, l0)
	a = m.M
	if jC == dP {
		goto T
	}
	A = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = 17042347
	jD = m.G0
	U = jD - 16
	m.G0 = U
	jE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jE == A {
		goto cr
	}
	jF = Fn4117(m)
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
	jZ = Fn4805(m)
	a = m.M
	j0 = Fn3721(m, jZ, 1)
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
	j4 = Fn66(m, aR, 26, l0)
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
	eg = 17041941
	j7 = m.G0
	W = j7 - 16
	m.G0 = W
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if j8 == p {
		goto cC
	}
	j9 = Fn4117(m)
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
	kt = Fn4805(m)
	a = m.M
	ku = Fn3721(m, kt, 1)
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
	kD = Fn66(m, aY, 27, l0)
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
	eK = 17042029
	kG = m.G0
	Y = kG - 16
	m.G0 = Y
	kH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kH == q {
		goto cW
	}
	kI = Fn4117(m)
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
	k2 = Fn4805(m)
	a = m.M
	k3 = Fn3721(m, k2, 1)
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
	ly = Fn4805(m)
	a = m.M
	lz = Fn3721(m, ly, 1)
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
	lL = Fn4805(m)
	a = m.M
	lM = Fn3721(m, lL, 1)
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
	lS = Fn66(m, bb, 28, l0)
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
	fE = 17042100
	lV = m.G0
	ab = lV - 16
	m.G0 = ab
	lW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if lW == r {
		goto dw
	}
	lX = Fn4117(m)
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
	ld = Fn4805(m)
	a = m.M
	le = Fn3721(m, ld, 1)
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
	lh = Fn66(m, 1, 28, l0)
	a = m.M
	if lh == 0 {
		goto am
	}
	fd = 0
	li = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn88(m, l0, li, 1, 16866864, fd)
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
	lk = Fn4117(m)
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
	g = 20244784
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
	ln = Fn67(m, fe, 29, l0)
	a = m.M
	if ln == fe {
		goto an
	}
	ff = 0
	lo = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = Fn88(m, l0, lo, 1, 16866942, ff)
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
	lq = Fn4117(m)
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
	mi = Fn4805(m)
	a = m.M
	mj = Fn3721(m, mi, 1)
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
	mv = Fn4805(m)
	a = m.M
	mw = Fn3721(m, mv, 1)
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
	mI = Fn68(m, bj, 6, l0, 26)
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
	gg = 16846992
	mL = m.G0
	ad = mL - 16
	m.G0 = ad
	mM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mM == s {
		goto dT
	}
	mN = Fn4117(m)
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
	m7 = Fn4805(m)
	a = m.M
	m8 = Fn3721(m, m7, 1)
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
	nk = Fn4805(m)
	a = m.M
	nl = Fn3721(m, nk, 1)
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
	nr = Fn68(m, bq, 6, l0, 26)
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
	gP = 17042155
	nu = m.G0
	af = nu - 16
	m.G0 = af
	nv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if nv == t {
		goto ed
	}
	nw = Fn4117(m)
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
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, c)
	a = m.M
d:
	bq = 20252432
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
	bt = 20252432
	if bs != 0 {
		i = bt
		goto a
	}
	Fn2144(m, f)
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
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cv, 16870112)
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if A == cx {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = cz + -1
	Fn2197(m, A)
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
	q = Fn2372(m, aH<<2+12)
	a = m.M
	if q == 0 {
		cA = Fn4137(m)
		a = m.M
		l = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aI {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aI + 1
I:
	Fn2197(m, q)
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
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cG, 16870112)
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
	Fn2144(m, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if E == cI {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = cK + -1
	Fn2197(m, E)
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
	s = Fn2372(m, a0<<2+12)
	a = m.M
	if s == 0 {
		cL = Fn4137(m)
		a = m.M
		n = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20189268
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < a1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = a1 + 1
Q:
	Fn2197(m, s)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cQ, 16870112)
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
	Fn2144(m, c)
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
	Fn2144(m, f)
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
	Fn2144(m, c)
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
	Fn2144(m, f)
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
	dn = Fn1662(m, d)
	a = m.M
	i = dn
	goto a
V:
	cR = base.B2i32(1 < uint32(k))
	if 1 < uint32(k) {
		goto s
	}
	cS = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if K == cS {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = cU + -1
	Fn2197(m, K)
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
	t = Fn2372(m, bu<<2+12)
	a = m.M
	if t == 0 {
		cV = Fn4137(m)
		a = m.M
		d = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < bv {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = bv + 1
am:
	Fn2197(m, t)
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
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	r = Fn2166(m, l1, 16922543)
	a = m.M
	if r == aA {
		z = aA
		goto d
	}
	c = Fn3114(m, r, 0)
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
	Fn2144(m, r)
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
	Fn2144(m, bO)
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
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = b + 256
	bU = m.G0
	U = bU - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aC
	A = Fn3064(m, 17018486, aC)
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
	b1 = Fn4953(m, b+312)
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
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	cO = Fn4103(m, cN, 17003724, b+96)
	a = m.M
	d = cM
	goto a
N:
	V = 0
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	if aB != 0 {
		goto S
	}
	aD = bV
T:
	aE = 0
	F = Fn3416(m, A, aD, 1, aE, aE)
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
	Fn2144(m, A)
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
	Fn2144(m, F)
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
	cK = Fn4953(m, b+312)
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
	Fn4661(m, c, 16876472, 0)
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
	cF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[9]))
	cI = Fn4103(m, cH, 16930618, b+128)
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
	cA = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	cD = Fn4103(m, cC, 16872686, b+240)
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
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = Fn4103(m, cx, 16915150, b+224)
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
	cq = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	ct = Fn4103(m, cs, 16845856, b+208)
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
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cl
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = Fn4103(m, cn, 16907164, b+192)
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
	cg = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	cj = Fn4103(m, ci, 16959063, b+176)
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
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = Fn4103(m, cd, 16921825, b+160)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	b9 = Fn4103(m, b8, 16906659, b+144)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = Fn4103(m, b4, 16804734, b+112)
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
	Fn4661(m, c, 16899483, 0)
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
		Fn4661(m, c, 17023583, p+48)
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
	Fn4661(m, c, 17035377, p+a6)
	a = m.M
	goto c
k:
	if ad&6 != 4 {
		af = 0
		goto q
	}
	Fn4661(m, c, 16888281, 0)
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
	Fn4661(m, c, 17035344, p)
	a = m.M
	goto c
z:
	if a5 == 0 {
		goto k
	}
	Fn4661(m, c, 16987772, 0)
	a = m.M
	goto c
an:
	if 50462719 < uint32(q) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = int32(uint32(q) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = int32(uint32(q)>>16) & 255
	Fn4661(m, c, 17035424, p+32)
	a = m.M
	goto c
p:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(-1 < cP) {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		cQ = 0
		cR = *(*int32)(unsafe.Add(a, _consts[9]))
		cS = Fn4103(m, cR, 16880689, b)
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
	cT = *(*int32)(unsafe.Add(a, _consts[17]))
	if T == cT {
		goto e
	}
	K = 0
	cU = m.G0
	L = cU - 16
	m.G0 = L
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+3864)))
	if a9 < K {
		ai = K
		goto B
	}
	if a9 != 0 {
		goto ao
	}
	cV = Fn4824(m, a8, 256)
	a = m.M
	if cV == 0 {
		ai = K
		goto B
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	cW = *(*int32)(unsafe.Add(a, _consts[18]))
	cX = Fn4103(m, cW, 16810184, L)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if T == cZ {
		goto e
	}
	N = 0
	c0 = m.G0
	O = c0 - 16
	m.G0 = O
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3864)))
	if bb < N {
		aj = N
		goto C
	}
	if bb != 0 {
		goto at
	}
	c1 = Fn4824(m, ba, 256)
	a = m.M
	if c1 == 0 {
		aj = N
		goto C
	}
at:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	c2 = *(*int32)(unsafe.Add(a, _consts[18]))
	c3 = Fn4103(m, c2, 16810184, O)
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
	if ap == 20198044 {
		goto au
	}
	bm = 20198044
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
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, dA, 16993218)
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
	x = Fn3052(m, bA)
	a = m.M
	if x == 0 {
		y = bB
		goto f
	}
	dE = Fn2171(m, e, 20278032, x)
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
	j = Fn2624(m, 20198044, v)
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
	an = Fn1776(m)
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
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	be = b + 80
	db = m.G0
	bf = 16
	am = db - bf
	m.G0 = am
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = be
	Fn4134(m, dc, da, 16878916, be)
	a = m.M
	m.G0 = am + bf
	d = ak
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	c8 = Fn4103(m, c7, 16878477, b+64)
	a = m.M
	d = c6
	goto a
I:
	Fn2144(m, j)
	a = m.M
	w = bl
	goto g
aG:
	P = 0
	dd = Fn2092(m, j, an, r, P)
	a = m.M
	if dd == 0 {
		bi = j + 8
		de = *(*int32)(unsafe.Add(a, uint32(bi)))
		Fn1787(m, de)
		a = m.M
		Fn2201(m, j)
		a = m.M
		df = *(*int32)(unsafe.Add(a, uint32(bi)))
		dg = Fn1911(m, 2, df)
		a = m.M
		Fn4215(m, j)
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
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	ds = Fn4103(m, dr, 16914347, b+16)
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
		du = *(*int32)(unsafe.Add(a, _consts[9]))
		dv = Fn4103(m, du, 16936086, b+32)
		a = m.M
		d = e
		goto a
	}
	if ag == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	dx = Fn4103(m, dw, 16936164, b+48)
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
	t = Fn2068(m, D, e, r, bv)
	a = m.M
	if t == bv {
		R = bu
		goto h
	}
	Fn2201(m, t)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	dC = Fn2170(m, e, dB, t)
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
	Fn2144(m, t)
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
	Fn2144(m, t)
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
	Fn2144(m, x)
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
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = 20275416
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
	bb = Fn2996(m, b+20, l1, 127)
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
	Fn2144(m, B)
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
	Fn2144(m, V)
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
	Fn2144(m, S)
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
	Fn2144(m, T)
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
	Fn2144(m, f)
	a = m.M
i:
	bw = Fn3036(m)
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
	Fn2144(m, R)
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
	Fn2144(m, Q)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = P - aE
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d - P + bu
	bv = Fn3087(m, l2, b+12, 16918754, aw, b+56, b+16, b+4, b, b+8, b+60, b+20)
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
		aL = 16902242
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
	ab = 16918890
	aH = aG
	aI = 4
N:
	if uint32(l) < uint32(d) {
		goto O
	}
	j = l
	goto b
G:
	be = Fn2996(m, b+20, 1, h)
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
		aw = 16929234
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
	ab = 16918914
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
	bm = Fn2996(m, b+20, 1, g)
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
	br = Fn2996(m, b+20, 1, e)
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
	bz = Fn3040(m, a4)
	a = m.M
	U = bz
	goto j
at:
	a1 = Fn3041(m, f, ay)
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
	Fn2144(m, f)
	a = m.M
B:
	U = 0
	goto j
}
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(u))) = 16961155
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2536
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	cY = Fn4108(m, cW, cX, 16879944, u)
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
		*(*int32)(unsafe.Add(a, uint32(v))) = 16961155
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2541
		c3 = *(*int32)(unsafe.Add(a, _consts[0]))
		c4 = *(*int32)(unsafe.Add(a, _consts[9]))
		c5 = Fn4108(m, c3, c4, 16879944, v)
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
	c7 = Fn4604(m, aS, 1784, l4)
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
	aW = 16859381
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aW
	if l1 != 0 {
		goto S
	}
	aX = 17052403
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	if Y != 0 {
		goto U
	}
	aY = 16880401
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if Y != 0 {
		goto W
	}
	aZ = 17063712
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	dd = Fn4103(m, dc, 17029860, b)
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
	if ak == 20193232 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dp&536870912 != 0 {
		goto e
	}
	dq = Fn2627(m, ak, 20193232)
	a = m.M
	if dq != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, D)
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
	if aB == 20193232 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if dD&536870912 != 0 {
		goto f
	}
	dE = Fn2627(m, aB, 20193232)
	a = m.M
	if dE != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, X)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM + 1
	if aN != 0 {
		goto ar
	}
	cP = 16880401
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	if aN != 0 {
		goto at
	}
	cQ = 17063712
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	dS = *(*int32)(unsafe.Add(a, _consts[20]))
	dT = Fn4103(m, dS, 17035579, b+128)
	a = m.M
	goto b
av:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ab != 0 {
		goto aw
	}
	ac = 17063712
ax:
	if ab != 0 {
		goto ay
	}
	ad = 16880401
az:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[20]))
	if l6 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	dh = Fn4103(m, a7, 16806315, b+32)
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
	a0 = 16859381
aE:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a0
	if aa != 0 {
		goto aF
	}
	a1 = 16880401
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if aa != 0 {
		goto aH
	}
	a2 = 17063712
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = 16788966
	if x < l6 {
		goto aJ
	}
	a4 = 16783343
aK:
	if Z != 0 {
		goto aL
	}
	a5 = a4
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[20]))
	dg = Fn4103(m, df, 17029911, b+80)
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
	aW = 17063712
	goto R
S:
	aX = 17063712
	goto T
U:
	aY = Y
	goto V
W:
	aZ = 17040221
	goto X
aB:
	x = c
	goto aC
aD:
	a0 = 17063712
	goto aE
aF:
	a1 = aa
	goto aG
aH:
	a2 = 17040221
	goto aI
aJ:
	a4 = a3
	goto aK
aL:
	a5 = a3
	goto aM
aw:
	ac = 17040221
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
	a8 = 16859381
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	if l5 < l6 {
		goto aP
	}
	a9 = 16783343
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	di = Fn4103(m, a7, 17029911, b+48)
	a = m.M
	f = a6
	goto a
aN:
	a8 = 17063712
	goto aO
aP:
	a9 = 16787910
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
	cR = 16880401
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if aO != 0 {
		goto aT
	}
	cS = 17063712
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I + 1
	dV = *(*int32)(unsafe.Add(a, _consts[20]))
	dW = Fn4103(m, dV, 17035798, b+112)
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
	Fn2144(m, j)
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
	if dr != 20225472 {
		goto a3
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bo != -1 {
		bx = bo
		goto C
	}
a3:
	bp = Fn2165(m, B)
	a = m.M
	if bp != -1 {
		bx = bp
		goto C
	}
	q = Fn4125(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
	if ds == bq {
		goto a4
	}
	Fn4105(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto q
C:
	dw = Fn1781(m, l2, B, bx, i+12)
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
	if br != 20193232 {
		goto a6
	}
	bt = 17036955
	bu = bq
a7:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	dv = Fn4103(m, bu, bt, i)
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
	Fn2144(m, q)
	a = m.M
	goto h
a6:
	dt = Fn2627(m, br, 20193232)
	a = m.M
	if dt != 0 {
		goto a8
	}
	bs = 17036996
a9:
	du = *(*int32)(unsafe.Add(a, _consts[20]))
	bt = bs
	bu = du
	goto a7
a8:
	bs = 17036955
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
	dB = Fn12675(m, bT, bV, bR*bN)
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
	Fn4242(m, l2, l3, w, dR)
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
	if dF != 20225472 {
		goto bp
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if b7 != -1 {
		cg = b7
		goto G
	}
bp:
	b8 = Fn2165(m, s)
	a = m.M
	if b8 != -1 {
		cg = b8
		goto G
	}
	t = Fn4125(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if dG == b9 {
		goto bq
	}
	Fn4105(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aC = -1
	goto u
G:
	dK = Fn1781(m, l2, s, cg, k+12)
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
	if ca != 20193232 {
		goto bs
	}
	cc = 17036955
	cd = b9
bt:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	dJ = Fn4103(m, cd, cc, k)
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
	Fn2144(m, t)
	a = m.M
	goto k
bs:
	dH = Fn2627(m, ca, 20193232)
	a = m.M
	if dH != 0 {
		goto bu
	}
	cb = 17036996
bv:
	dI = *(*int32)(unsafe.Add(a, _consts[20]))
	cc = cb
	cd = dI
	goto bt
bu:
	cb = 17036955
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
	dP = Fn12675(m, cB, cD, cz*cv)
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
	cQ = 17040221
	goto au
aR:
	cR = aO
	goto aS
aT:
	cS = 17040221
	goto aU
}
func Fn4722(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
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
	Fn4478(m, b+32, c+4136, 1)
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
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	if J != bi {
		goto n
	}
	Fn4678(m, b+32, J+4136)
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
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = Fn4103(m, bn, 16862535, bm)
	a = m.M
e:
	m.G0 = k + 32
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16905218
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
I:
	e = b + 32
	V = 0
	W = l1 + 8
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	bC = Fn4789(m, bB)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(bC+152)))
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3856)))
	y = Fn869(m, bE, 16810104, 17063712, V)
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
	Fn2144(m, y)
	a = m.M
o:
	g = Fn5008(m, 16837738)
	a = m.M
	if g == 0 {
		goto f
	}
	if K == 0 {
		goto K
	}
	Fn5015(m, 17055081, 0)
	a = m.M
K:
	u = Fn4415(m, 16789115, 16865259)
	a = m.M
	if u != 0 {
		goto L
	}
	Fn4109(m, l1)
	a = m.M
	if K == 0 {
		goto p
	}
	ad = 17054733
M:
	Fn5015(m, ad, 0)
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
	Fn2144(m, g)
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
	bz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[23]))) = bz
	bA = Fn5026(m, l1)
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
	br = *(*int32)(unsafe.Add(a, _consts[9]))
	bs = Fn4103(m, br, 16930169, bq)
	a = m.M
	goto e
P:
	bt = Fn12679(m, t, 16952822)
	a = m.M
	if bt == 0 {
		bu = Fn4137(m)
		a = m.M
		goto e
	}
	bv = 0
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != bv {
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
		bw = Fn4103(m, T, 16859251, k+16)
		a = m.M
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	bx = Fn4103(m, T, 16859377, k)
	a = m.M
	goto e
J:
	Fn4846(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16952705
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16894629
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
Q:
	if K == 0 {
		goto p
	}
	ad = 17055110
	goto M
f:
	Fn4842(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16952581
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16894629
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
L:
	bF = Fn1564(m, g, 0, u)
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
	Fn2144(m, u)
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
	Fn2144(m, g)
	a = m.M
	goto f
N:
	bI = base.B2i32(i != j)
	if i != j {
		goto R
	}
	p = b + 32
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	s = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = s
	*(*int64)(unsafe.Add(a, _consts[27])) = s
	*(*int64)(unsafe.Add(a, _consts[28])) = s
	*(*int64)(unsafe.Add(a, _consts[29])) = s
	*(*int64)(unsafe.Add(a, _consts[30])) = s
	*(*int64)(unsafe.Add(a, _consts[31])) = s
	if bJ == 0 {
		goto h
	}
	v = Fn4415(m, 16868336, 16927598)
	a = m.M
	if v == 0 {
		goto t
	}
	z = Fn849(m, v)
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
	Fn2144(m, v)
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
	Fn2144(m, z)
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
	Fn3217(m, b+32, l1)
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
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16868319
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16795597
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto S
T:
	if i != j {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	bP = Fn6927(m, bO)
	a = m.M
	if -1 < bP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16837367
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	Fn4747(m, b+32, l1)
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
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if an == 0 {
		goto i
	}
	bQ = Fn5163(m, an)
	a = m.M
	if -1 < bQ {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16958776
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
V:
	f = b + 32
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(f))) = ba
	l = Fn4395(m, 16835801)
	a = m.M
	if l == 0 {
		goto W
	}
	n = Fn4415(m, 16876252, 16889973)
	a = m.M
	if n == 0 {
		goto j
	}
	bT = Fn2170(m, l, 16889973, n)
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
	Fn2144(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16889953
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16889930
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
	Fn2144(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16889953
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16889930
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
	Fn2144(m, n)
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
	Fn4749(m, b+32, c)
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
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4147(m, 16960581, 333)
	a = m.M
	aB = -1
af:
	if aB < 1 {
		goto b
	}
	w = Fn3052(m, 16839527)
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
	Fn2144(m, x)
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
	Fn2144(m, C)
	a = m.M
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if b9 == 0 {
		goto w
	}
	q = b + 32
	D = Fn4395(m, 16913629)
	a = m.M
	if D != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16923291
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16913596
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 1912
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
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, cA, 16782744)
	a = m.M
	P = -1
x:
	m.G0 = I + 16
	if P == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16869883
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16839510
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ab:
	b0 = Fn1869(m, ay, 16834879, ax)
	a = m.M
	aA = b0
	goto ac
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aB = b5
	goto af
ai:
	aG = 1
	b7 = *(*int32)(unsafe.Add(a, _consts[36]))
	b8 = Fn12646(m, 17056545, 37, aG, b7)
	a = m.M
	Fn4836(m, l1, aG)
	a = m.M
	goto b
ag:
	b6 = Fn4396(m, w)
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
	Fn2144(m, w)
	a = m.M
y:
	x = b6
	goto ah
w:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38])))
	cg = m.G0
	E = cg - 16
	m.G0 = E
	if cf == 0 {
		goto l
	}
	L = 0
	F = Fn12550(m, L, L)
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
	cj = Fn12679(m, F, 16968948)
	a = m.M
	if cj != 0 {
		goto l
	}
as:
	*(*int32)(unsafe.Add(a, uint32(E))) = 17057503
	Fn5039(m, 16859377, E)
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
	Fn2144(m, D)
	a = m.M
z:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(q))) = bb
	goto ak
ao:
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cd+3880))) = 1
	goto ap
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16948211
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if aM == 0 {
		goto k
	}
	d = Fn3047(m, aM, -1)
	a = m.M
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16967760
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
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
	Fn2144(m, d)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16967760
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
at:
	N = 20296452
	ck = m.G0
	o = ck - 16
	m.G0 = o
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if O == 20193232 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if cl&536870912 != 0 {
		goto m
	}
	cm = Fn2627(m, O, 20193232)
	a = m.M
	if cm != 0 {
		goto m
	}
	Fn4147(m, 16960634, 2624)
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
	Fn2144(m, d)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16967760
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
au:
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&2 != 0 {
		goto av
	}
	Fn4147(m, 16960581, 534)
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
	Fn2144(m, d)
	a = m.M
C:
	if a1 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16967760
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16888628
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	cn = *(*int32)(unsafe.Add(a, _consts[40]))
	if cn != 20225472 {
		goto ax
	}
	aP = *(*int32)(unsafe.Add(a, _consts[41]))
	if aP != -1 {
		aY = aP
		goto D
	}
ax:
	aQ = Fn2165(m, N)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	H = 0
	r = Fn4125(m)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[20]))
	if co == aR {
		goto ay
	}
	Fn4105(m, r)
	a = m.M
	h = H
	goto d
D:
	cs = Fn1781(m, G, N, aY, o+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = ct
	goto d
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aS != 20193232 {
		goto az
	}
	aU = 17036955
	aV = aR
aA:
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	cr = Fn4103(m, aV, aU, o)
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
	Fn2144(m, r)
	a = m.M
	h = H
	goto d
az:
	cp = Fn2627(m, aS, 20193232)
	a = m.M
	if cp != 0 {
		goto aB
	}
	aT = 17036996
aC:
	cq = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = aT
	aV = cq
	goto aA
aB:
	aT = 17036955
	goto aC
av:
	cw = Fn1565(m, h, 0, d)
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
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
	if cD == 0 {
		*(*int32)(unsafe.Add(a, uint32(I))) = a4
		cE = *(*int32)(unsafe.Add(a, _consts[19]))
		cF = Fn4103(m, cE, 16958445, I)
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
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bl = *(*int32)(unsafe.Add(a, _consts[42]))
	d2 = m.G0
	J = d2 - 16
	m.G0 = J
	t = Fn507(m, l1)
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
	if ef != 20214992 {
		goto aa
	}
	F = -1
	bw = b + 44
	bx = b + 40
	K = b + 36
	by = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if by != 20198636 {
		goto ab
	}
	an = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	bz = an
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bA != 20198636 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bz >> 31 & 2147483647
af:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bB != 20198636 {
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
	Fn4147(m, 16960581, 265)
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
	Fn2144(m, o)
	a = m.M
	e = 0
	goto a
U:
	d1 = *(*int32)(unsafe.Add(a, uint32(bj+132)))
	bk = base.B2i32(d1 != 0)
	goto V
i:
	ee = Fn6344(m, l0, al, l2)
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
	bm = Fn1656(m, t)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[3]))
	d6 = Fn4118(m, bo, d5)
	a = m.M
	if d6 == d4 {
		goto f
	}
	Fn4109(m, ak)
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
	Fn2144(m, t)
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
	ea = Fn4108(m, ak, bl, 16871016, J)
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
	Fn2144(m, c)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	eO = *(*int32)(unsafe.Add(a, _consts[19]))
	eP = Fn4103(m, eO, 16942490, b+16)
	a = m.M
	e = F
	goto a
aa:
	eK = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, eK, 16811455)
	a = m.M
	e = -1
	goto a
z:
	ao = bC
	goto p
ab:
	eg = Fn3784(m, by, K)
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
	eh = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, eh, 16875844)
	a = m.M
	ao = -1
	goto p
A:
	bC = -1
	goto z
ae:
	ei = Fn3784(m, bA, bw)
	a = m.M
	if ei == 0 {
		goto A
	}
	goto af
ag:
	ek = Fn3784(m, bB, bx)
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
	eC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ce, eC, 16920368)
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
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	if Q == bI {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44]))) = eo + -1
	Fn2197(m, Q)
	a = m.M
	h = Q
aM:
	if g != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
aO:
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bJ = Fn4220(m, 20187664)
	a = m.M
	if bJ == 0 {
		bN = bI
		goto B
	}
	h = bJ
	goto aM
aN:
	bK = Fn2363(m, g, 4)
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
	Fn2144(m, h)
	a = m.M
C:
	ep = Fn4137(m)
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
	if cg == 20187664 {
		goto aP
	}
	if cg != 20216096 {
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
	H = Fn571(m, l2)
	a = m.M
	if H != 0 {
		goto aR
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, _consts[20]))
	eE = Fn4121(m, cj, eD)
	a = m.M
	if eE == ci {
		w = ci
		goto b
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, cj, eG, 16927415)
	a = m.M
	c = eF
	goto k
aR:
	R = 0
	k = Fn1558(m, R)
	a = m.M
	if k == R {
		l = R
		goto d
	}
	S = Fn1575(m, k, H)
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
	Fn2144(m, H)
	a = m.M
	w = l
	goto b
D:
	Fn2144(m, cp)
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
	x = Fn2362(m, 32)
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
	eJ = Fn1132(m, eI)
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
	Fn2144(m, c)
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
	cJ = Fn2364(m, cI, cH)
	a = m.M
	if cJ != 0 {
		aN = cJ
		goto l
	}
G:
	eW = Fn4137(m)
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
	Fn2144(m, c)
	a = m.M
	e = aP
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cP = 20456968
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
	e4 = *(*int32)(unsafe.Add(a, _consts[20]))
	e5 = Fn4103(m, e4, 16923199, aa)
	a = m.M
	ab = e3
J:
	m.G0 = aa + 16
	cV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if cV == 20198044 {
		goto L
	}
	e6 = Fn2627(m, cV, 20198044)
	a = m.M
	if e6 != 0 {
		goto L
	}
	e7 = Fn4136(m)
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
	ff = *(*int32)(unsafe.Add(a, _consts[20]))
	fg = Fn4103(m, ff, 17051574, b)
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
	Fn2144(m, c)
	a = m.M
	e = a0
	goto a
aU:
	r = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA))) = r
	if r == 0 {
		eT = Fn4137(m)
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
	Y = Fn2362(m, cH)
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
	Fn2144(m, c)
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
	Fn2144(m, C)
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
	aY = base.B2i32(ac == 20217688)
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
	Fn4147(m, 16960581, 265)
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
	Fn2144(m, c)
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
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	if ae == c8 {
		goto bo
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43]))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44]))) = fi + -1
	Fn2197(m, ae)
	a = m.M
	i = ae
bp:
	if d != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
br:
	de = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c9 = Fn4220(m, 20187664)
	a = m.M
	if c9 == 0 {
		dd = c8
		goto S
	}
	i = c9
	goto bp
bq:
	da = Fn2363(m, d, 4)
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
	Fn2144(m, i)
	a = m.M
T:
	fj = Fn4137(m)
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
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	db = Fn4245(m, 16895867, l2, 1, 2)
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
	de = Fn1653(m, dc, Q+12)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if df == 0 {
		aA = de
		goto R
	}
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dg, 16791302)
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
		dl = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, dl, 16801249)
		a = m.M
		e = dk
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dm != 0 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, do, 16954031)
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
		dw = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, dw, 17015398)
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
	Fn4116(m, dD, 16928048)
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
	Fn2144(m, c)
	a = m.M
	e = aU
	goto b
T:
	dx = m.G0
	B = dx - 16
	m.G0 = B
	a8 = Fn2158(m, l0, 20286236, B+12)
	a = m.M
	if a8 < 1 {
		bc = a8
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a9 = Fn2163(m, dy)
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
	Fn2144(m, aB)
	a = m.M
B:
	if a9 < 1 {
		bc = a9
		goto A
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, dA, 17015398)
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
		du = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, du, 16954031)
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
	A = Fn2167(m, r, 20286236)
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
	Fn2144(m, r)
	a = m.M
C:
	if A == 0 {
		e = 0
		goto b
	}
	a3 = Fn2163(m, A)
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
	Fn2144(m, A)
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
	bd = 20198636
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
	d4 = *(*int32)(unsafe.Add(a, _consts[19]))
	d5 = Fn4103(m, d4, 17035847, b)
	a = m.M
	c = f
	goto a
af:
	ad = 0
	d6 = m.G0
	ae = d6 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l0
	af = Fn873(m, 20290124, ae+12, -2147483647, ad)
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
	v = Fn561(m, d)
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
	o = base.I32_wrap_i64(p)<<4 + 20252432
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
	b1 = *(*int32)(unsafe.Add(a, _consts[19]))
	eg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aI < eg {
		goto ak
	}
	Fn4116(m, b1, 16801249)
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
	Fn2144(m, o)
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
	Fn2144(m, q)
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
	Fn2144(m, am)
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
	Fn2144(m, an)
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
	ej = Fn873(m, 20298060, x+12, -2147483647, 0)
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
	I = Fn1648(m, el)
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
	ck = *(*int32)(unsafe.Add(a, _consts[19]))
	en = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aM < en {
		goto aq
	}
	Fn4116(m, ck, 16801249)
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
	Fn2144(m, I)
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
	eq = *(*int32)(unsafe.Add(a, _consts[20]))
	er = Fn4103(m, eq, 17043577, b+48)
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
	Fn2144(m, j)
	a = m.M
	c = d
	goto a
ae:
	bm = Fn2162(m, f, 20252432, 2)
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
	Fn4116(m, dJ, 16837895)
	a = m.M
	c = f
	goto a
E:
	bk = 0
	bl = Fn2162(m, d, 20252432, bk)
	a = m.M
	if bl < bk {
		c = d
		goto a
	}
	if bl != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
	dH = Fn4103(m, dG, 16982026, b+16)
	a = m.M
	c = d
	goto a
ad:
	bg = Fn2162(m, f, 20252432, 2)
	a = m.M
	if bg < 0 {
		c = f
		goto a
	}
	if bg == 0 {
		dE = *(*int32)(unsafe.Add(a, uint32(l0+108)))
		dF = *(*int32)(unsafe.Add(a, uint32(dE+4)))
		Fn4116(m, dF, 16837823)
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
	Fn2144(m, f)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	aC = 0
	bj = Fn873(m, 20300532, b+104, -2147483647, aC)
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
	U = Fn873(m, 20290124, T+12, -2147483647, S)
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
	Fn2144(m, W)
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
	Fn2144(m, X)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bw == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = 0
	Y = Fn873(m, 20298060, b+104, -2147483647, bx)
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
	Fn2144(m, Y)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n != 0 {
		goto au
	}
	dL = 0
	bA = *(*int32)(unsafe.Add(a, _consts[19]))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dL < dM {
		goto av
	}
	Fn4116(m, bA, 16801249)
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
	s = Fn2167(m, n, 20298564)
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
	Fn2144(m, n)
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
	Fn2144(m, f)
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
	Fn2144(m, U)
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
	Fn4116(m, bA, 16954031)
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
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, Z, dR, 16920368)
	a = m.M
	h = dQ
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bC
	dS = Fn2184(m, s)
	a = m.M
	if dS != 0 {
		goto aB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[20]))
	dX = Fn4108(m, Z, dW, 16927714, C)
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
	Fn2144(m, s)
	a = m.M
	h = aa
	goto d
aB:
	dY = Fn868(m, Z, s, 16898002, bC)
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
	bK = Fn2162(m, h, 20252432, 2)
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
	d1 = Fn873(m, 20298060, t+4, -2147483647, 0)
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
	Fn2144(m, h)
	a = m.M
	e = ab
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20252432
	bM = 0
	d2 = Fn873(m, 20298988, t+8, -2147483646, bM)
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
	Fn2144(m, D)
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
	Fn2144(m, af)
	a = m.M
	ag = ad
	goto k
ah:
	bU = -1
	bV = 1
	d8 = Fn1664(m, v, u, 21, bV, 0, bV)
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
	Fn2144(m, v)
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
	Fn2144(m, v)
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
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	if aj == eb {
		goto aJ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = ed + -1
	Fn2197(m, aj)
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
	al = Fn1646(m, aG)
	a = m.M
	if al != 0 {
		goto aN
	}
	o = 0
	goto f
aJ:
	F = Fn2372(m, 16)
	a = m.M
	if F == 0 {
		ee = Fn4137(m)
		a = m.M
		o = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20189268
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = bY + 1
aO:
	Fn2197(m, F)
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
	aJ = Fn873(m, 20298564, G+8, -2147483646, 0)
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
	Fn2144(m, w)
	a = m.M
	q = aJ
	goto g
ak:
	Fn4116(m, b1, 16954031)
	a = m.M
	q = aI
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(x))) = 17063712
	ek = Fn870(m, ch, 20298988, 17038937, x)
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
	Fn2144(m, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 17063712
	cT = 16783762
	cU = b + 32
	aS = 0
	eR = m.G0
	l = eR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cT
	ax = Fn4648(m, cT, aS)
	a = m.M
	if ax < aS {
		O = aS
		goto t
	}
	if ax != 0 {
		goto aS
	}
	O = 20198636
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
	Fn2144(m, ay)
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
	aN = Fn873(m, 20297392, J+8, -2147483646, 0)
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
	Fn2144(m, y)
	a = m.M
	j = aN
	goto h
aq:
	Fn4116(m, ck, 16954031)
	a = m.M
	j = aM
	goto h
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cu = 16985067
	cv = b + 80
	aO = 0
	es = m.G0
	k = es - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cu
	ap = Fn4648(m, cu, aO)
	a = m.M
	if ap < aO {
		K = aO
		goto v
	}
	if ap != 0 {
		goto aU
	}
	K = 20198636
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
	Fn2144(m, aq)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if ew != 0 {
		goto aV
	}
	cA = 20150632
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
	eB = Fn2179(m, ar, i+12, 20287728, i+8)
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
	Fn2144(m, L)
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
	Fn2144(m, as)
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
	eK = *(*int32)(unsafe.Add(a, _consts[20]))
	eL = Fn4103(m, eK, 17043143, av)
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
	Fn2144(m, g)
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
	Fn2144(m, aw)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	eM = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+87))))
	if eN&16 != 0 {
		goto aZ
	}
	eO = Fn4136(m)
	a = m.M
	cR = -1
a0:
	if aL <= cR {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4116(m, eQ, 16879424)
	a = m.M
	c = d
	goto a
aU:
	et = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = et
	if ap == 1 {
		eu = Fn4649(m, k+8, k+4)
		a = m.M
		K = eu
		goto v
	}
	ev = Fn4650(m, k+8, k+4, 0, ap)
	a = m.M
	K = ev
	goto v
aV:
	cA = 20150616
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
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ar, eA, 16920368)
	a = m.M
	g = ez
	goto c
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cC
	cH = -2
	aQ = Fn875(m, ar, eE&cH, L&cH, cC)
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
	Fn2144(m, at)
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
	Fn2144(m, au)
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
		eT = Fn4649(m, l+8, l+4)
		a = m.M
		O = eT
		goto t
	}
	eU = Fn4650(m, l+8, l+4, 0, ax)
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
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 20252432
	c1 = 0
	eZ = Fn873(m, 20298988, z+8, -2147483646, c1)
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
	eY = Fn873(m, 20298060, z+4, -2147483647, 0)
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
	Fn2144(m, P)
	a = m.M
	az = aT
	goto y
}
func Fn8827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bZ, b0, b, b1, b2, ax, b3, b4, j, ay, az, b5, b6, b7, b8, aA int32
	var b9, ca, cb, cc, cd, aB, L, ce, cf, cg, ch, q, aC, aD, ci, cj int32
	var ck, cl, N, aE, cm, aF, d, cn, r, O, aG, P, c, co, cp, cq int32
	var am, s, cr, cs, aH, ct, cu, cv, an, t, cw, cx, aI, Q, J, cy int32
	var cz, cA, aJ, cB, cC, k, aK, aL, cD, cE, cF, cG, aM, cH, cI, R int32
	var cJ, S, aN, aO, cK, cL, aP, T, cM, cN, cO, cP, u, aQ, aR, cQ int32
	var cR, cS, cT, U, aS, cU, aT, e, cV, aU, v, V, aV, W, cW, X int32
	var Y, cX, cY, aW, i, aX, aY, aZ, a0, a1, ao, a2, cZ, a3, c0, g int32
	var c1, c2, c3, a4, c4, c5, l, a5, a6, c6, c7, c8, c9, a7, ap, a8 int32
	var n, aq, da, db, dc, a9, ba, dd, Z, de, df, bb, aa, dg, dh, di int32
	var dj, w, bc, bd, dk, dl, dm, dn, ab, be, do, bf, f, dp, x, ac int32
	var bg, bh, bi, dq, dr, ds, bj, dt, du, o, bk, bl, dv, dw, dx, dy int32
	var bm, dz, y, dA, ar, ad, dB, dC, dD, z, ae, bn, as, A, dE, B int32
	var K, bo, af, dF, dG, dH, ag, bp, bq, br, bs, bt, bu, dI, ah, ai int32
	var dJ, h, dK, dL, dM, dN, bv, dO, dP, dQ, dR, bw, at, bx, by, bz int32
	var bA, p, C, bB, aj, bC, bD, bE, bF, bG, bH, bI, ak, bJ, bK, bL int32
	var dS, D, bM, dT, E, dU, dV, dW, au, F, dX, dY, bN, dZ, d0, d1 int32
	var av, G, d2, d3, bO, aw, bP, bQ, al, bR, bS, bT, bU, d4, H, bV int32
	var d5, I, bW, bX int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, bY, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW int64
	_, _, _, _ = bZ, cy, c1, dq
	bZ = 0
	b0 = m.G0
	b = b0 - 240
	m.G0 = b
	d6 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = d6
	b1 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if b1 == 2 {
		aA = 20507316
		goto v
	}
	b2 = 20507312
	ax = b + 192
	b3 = 0
	b4 = m.G0
	j = b4 - 32
	m.G0 = j
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b3
	az = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ay
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b5
	d7 = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d7
	b6 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b6 != 2 {
		goto w
	}
	Fn4273(m, az)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ay
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b8 == b7 {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = j + 32
	aA = 20507316
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	cb = Fn2158(m, ca, b9, b+192)
	a = m.M
	switch cb {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = cd + 88
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cc
	if L == 0 {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cf = *(*int32)(unsafe.Add(a, _consts[51]))
	if cf == 2 {
		goto A
	}
	cg = 0
	ch = m.G0
	q = ch - 16
	m.G0 = q
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cg
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 239
	ci = *(*int32)(unsafe.Add(a, _consts[51]))
	if ci != 2 {
		goto B
	}
	Fn4273(m, aD)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aC
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ck == cj {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = q + 16
A:
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	if ce == cl {
		goto C
	}
	N = b + 56
	aE = 0
	cm = m.G0
	aF = 48
	d = cm - aF
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aE)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cn)
	Fn11411(m, d+36, d+47)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = eb
	m.G0 = d + aF
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 56
	ec = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
a:
	m.G0 = b + 240
	return
w:
	Fn8670(m, b2, j+8)
	a = m.M
	goto h
b:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
c:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if dV == 3 {
		bN = 20512832
		goto E
	}
	dW = m.G0
	au = 16
	F = dW - au
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	Fn8573(m, b+192, 20512792, 4622, 19579719, au, F+4)
	a = m.M
	m.G0 = F + au
	dX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dX != 0 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bN = dY
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if dU == dZ {
		goto G
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if d0 == 3 {
		bO = 20512832
		goto H
	}
	d1 = m.G0
	av = 16
	G = d1 - av
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	Fn8573(m, b+192, 20512792, 4622, 19579719, av, G+4)
	a = m.M
	m.G0 = G + av
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d2 != 0 {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bO = d3
H:
	aw = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
K:
	al = Fn12723(m, 8)
	a = m.M
	if al == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
M:
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
Q:
	bM = 16
	dT = m.G0
	E = dT - bM
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(E))) = 19579719
	Fn11408(m, b+200)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(E)
	Fn8594(m, 16963262, E+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bL = 16
	dS = m.G0
	D = dS - bL
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(D))) = 19579719
	Fn11408(m, b+200)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(D)
	Fn8594(m, 16963262, D+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if cp == 3 {
		aH = 20512832
		goto S
	}
	cq = m.G0
	am = 16
	s = cq - am
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	Fn8573(m, b+192, 20512792, 4622, 19579719, am, s+4)
	a = m.M
	m.G0 = s + am
	cr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cr != 0 {
		goto R
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aH = cs
S:
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if co == ct {
		goto T
	}
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if cu == 3 {
		aI = 20512832
		goto U
	}
	cv = m.G0
	an = 16
	t = cv - an
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	Fn8573(m, b+192, 20512792, 4622, 19579719, an, t+4)
	a = m.M
	m.G0 = t + an
	cw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cw != 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aI = cx
U:
	Q = *(*int32)(unsafe.Add(a, uint32(aI)))
	J = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = J + 1
	if J == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, Q)
	a = m.M
d:
	cy = 0
	eg = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eg
	cz = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if cz == 2 {
		aM = 20507364
		goto V
	}
	cA = 20507360
	aJ = b + 192
	cB = 0
	cC = m.G0
	k = cC - 32
	m.G0 = k
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cB
	aL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aK
	cD = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cD
	eh = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eh
	cE = *(*int32)(unsafe.Add(a, _consts[54]))
	if cE != 2 {
		goto W
	}
	Fn4273(m, aL)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aK
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cG == cF {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = k + 32
	aM = 20507364
V:
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	cI = m.G0
	R = cI - 16
	m.G0 = R
	cJ = Fn2158(m, c, cH, R+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		goto e
	}
	Fn2144(m, S)
	a = m.M
e:
	m.G0 = R + 16
	switch cJ {
	case 0:
		goto c
	case 1:
		goto X
	default:
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = cL + 88
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cK
	if T == 0 {
		goto Y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cN = *(*int32)(unsafe.Add(a, _consts[51]))
	if cN == 2 {
		goto Z
	}
	cO = 0
	cP = m.G0
	u = cP - 16
	m.G0 = u
	aQ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cO
	aR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 239
	cQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if cQ != 2 {
		goto aa
	}
	Fn4273(m, aR)
	a = m.M
	cR = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aQ
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cS == cR {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = u + 16
Z:
	cT = *(*int32)(unsafe.Add(a, _consts[52]))
	if cM == cT {
		goto P
	}
	U = b + 96
	aS = 0
	cU = m.G0
	aT = 48
	e = cU - aT
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aS)
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cV)
	Fn11411(m, e+36, e+47)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(U))) = el
	m.G0 = e + aT
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = b + 96
	em = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	goto b
z:
	r = b + 56
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11406(m, q+4)
	a = m.M
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aG)
	goto D
X:
	cW = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	if Y == cW {
		goto ad
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56]))) = cY + -1
	Fn2197(m, Y)
	a = m.M
	i = Y
ae:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+3836)))
	a0 = aZ + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ao = i + -8
	*(*int32)(unsafe.Add(a, uint32(a1))) = ao
	a2 = i + -4
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | cZ&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aX
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aX
	a3 = aY + 3824
	c0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = ao
	g = i
af:
	if g == 0 {
		goto O
	}
	c1 = 0
	eq = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eq
	c2 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if c2 == 2 {
		a7 = 20507332
		goto ag
	}
	c3 = 20507328
	a4 = b + 192
	c4 = 0
	c5 = m.G0
	l = c5 - 32
	m.G0 = l
	a5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = c4
	a6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a5
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c6
	er = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = er
	c7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c7 != 2 {
		goto ah
	}
	Fn4273(m, a6)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a5
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if c9 == c8 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = l + 32
	a7 = 20507332
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 0
	n = Fn1648(m, a8)
	a = m.M
	if n == a8 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if da&32 != 0 {
		goto ai
	}
	if aq == 20193232 {
		goto aj
	}
	db = Fn2627(m, aq, 20193232)
	a = m.M
	if db == 0 {
		goto ak
	}
aj:
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, dc, 16792923)
	a = m.M
	Z = -1
n:
	if -1 < Z {
		goto o
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = df + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = de
	if aa == 0 {
		goto al
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dh = *(*int32)(unsafe.Add(a, _consts[51]))
	if dh == 2 {
		goto am
	}
	di = 0
	dj = m.G0
	w = dj - 16
	m.G0 = w
	bc = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = di
	bd = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 239
	dk = *(*int32)(unsafe.Add(a, _consts[51]))
	if dk != 2 {
		goto an
	}
	Fn4273(m, bd)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bc
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dm == dl {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = w + 16
am:
	dn = *(*int32)(unsafe.Add(a, _consts[52]))
	if dg == dn {
		goto M
	}
	ab = b + 200
	be = 0
	do = m.G0
	bf = 48
	f = do - bf
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(be)
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dp)
	Fn11411(m, f+36, f+47)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = ev
	m.G0 = f + bf
	ew = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ez
o:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto q
	}
	Fn2144(m, n)
	a = m.M
q:
	if 0 <= Z {
		goto ao
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	ak = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
Y:
	v = b + 96
	V = Fn12722(m, 8)
	a = m.M
	if V != 0 {
		goto ap
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
W:
	Fn8670(m, cA, k+8)
	a = m.M
	goto k
aa:
	Fn11406(m, u+4)
	a = m.M
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(V))) = 19765396
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aV)
	goto ab
ad:
	aW = Fn4220(m, 20190240)
	a = m.M
	if aW != 0 {
		i = aW
		goto ae
	}
	Fn1777(m, 20193444)
	a = m.M
	g = 0
	goto af
ah:
	Fn8670(m, c3, l+8)
	a = m.M
	goto m
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ba + 1
as:
	dd = Fn1792(m, g, ap, n)
	a = m.M
	Z = dd
	goto n
ak:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto n
al:
	x = b + 128
	ac = Fn12722(m, 8)
	a = m.M
	if ac != 0 {
		goto at
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11406(m, w+4)
	a = m.M
	goto p
at:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19765396
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bg)
	goto o
ao:
	dq = 0
	eE = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eE
	dr = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if dr == 2 {
		bm = 20507348
		goto au
	}
	ds = 20507344
	bj = b + 192
	dt = 0
	du = m.G0
	o = du - 32
	m.G0 = o
	bk = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dt
	bl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bk
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dv
	eF = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eF
	dw = *(*int32)(unsafe.Add(a, _consts[60]))
	if dw != 2 {
		goto av
	}
	Fn4273(m, bl)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bk
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dy == dx {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = o + 32
	bm = 20507348
au:
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	y = Fn2167(m, c, dz)
	a = m.M
	if y != 0 {
		goto aw
	}
	dA = m.G0
	ar = dA - 16
	m.G0 = ar
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		bY = 0
		goto ax
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dC = *(*int32)(unsafe.Add(a, _consts[51]))
	if dC == 2 {
		goto ay
	}
	Fn8564(m, ar+15)
	a = m.M
ay:
	dD = *(*int32)(unsafe.Add(a, _consts[52]))
	if dB == dD {
		goto az
	}
	Fn8565(m, b+200, ad)
	a = m.M
	bY = 1
ax:
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bY
	m.G0 = ar + 16
	eG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if eG != 1 {
		goto aA
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eK
aB:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
g:
	bu = 1
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dI != bu {
		goto aC
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	ak = bu
	goto f
av:
	Fn8670(m, ds, o+8)
	a = m.M
	goto r
aw:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	A = b + 8
	dE = m.G0
	B = dE - 48
	m.G0 = B
	K = Fn2567(m, as)
	a = m.M
	if K == as {
		goto aD
	}
	bo = Fn861(m, y, K, g)
	a = m.M
	if bo == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bo
	bp = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto s
	}
	Fn2144(m, K)
	a = m.M
s:
	m.G0 = B + 48
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto g
	}
	Fn2144(m, y)
	a = m.M
	goto g
az:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	z = b + 160
	ae = Fn12722(m, 8)
	a = m.M
	if ae != 0 {
		goto aG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto aB
aG:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ae))) = 19765396
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bn)
	goto aH
aI:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto aJ
	}
	dF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dG = *(*int32)(unsafe.Add(a, _consts[51]))
	if dG == 2 {
		goto aK
	}
	Fn8564(m, B+47)
	a = m.M
aK:
	dH = *(*int32)(unsafe.Add(a, _consts[52]))
	if dF == dH {
		goto aI
	}
	Fn8565(m, B+8, af)
	a = m.M
aL:
	ag = B + 8
	eP = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eS
	bp = 1
	goto aF
aJ:
	Fn8566(m, B+8)
	a = m.M
	goto aL
aC:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah == 20198636 {
		goto aM
	}
	ai = b + 192
	dJ = m.G0
	h = dJ - 48
	m.G0 = h
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if dL == 3 {
		bv = 20512832
		goto aN
	}
	Fn8585(m, h+8)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dM != 0 {
		goto aO
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = dN
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dK == dO {
		goto aP
	}
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if dP == 3 {
		bw = 20512832
		goto aQ
	}
	Fn8585(m, h+8)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 0 {
		goto aR
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = dR
aQ:
	at = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
aT:
	m.G0 = h + 48
	bA = *(*int32)(unsafe.Add(a, uint32(b)+196))
	p = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if p == 0 {
		goto aU
	}
	C = l0 + 8
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bB + 1
aV:
	aj = Fn12722(m, 8)
	a = m.M
	if aj == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aj))) = p
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto t
	}
	Fn2144(m, p)
	a = m.M
t:
	ak = 1
	goto f
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	ak = 0
	goto f
aM:
	bF = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, _consts[61])) = bG
	if bG != 0 {
		goto u
	}
	Fn2144(m, 20198636)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
aR:
	bz = 16
	Fn8602(m, h+bz, 19579719, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	by = 16
	Fn8602(m, h+by, 19579719, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	goto aT
aW:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bV = 16
	d5 = m.G0
	I = d5 - bV
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(I))) = 19579719
	Fn11408(m, b+200)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(I)
	Fn8594(m, 16963262, I+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bU = 16
	d4 = m.G0
	H = d4 - bU
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(H))) = 19579719
	Fn11408(m, b+200)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(H)
	Fn8594(m, 16963262, H+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
}
func Fn9368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bb, b, ae, af, w, d, bc, ag, bd, i, P, ah, be, bf, ai, aj int32
	var bg, bh, bi, ak, bj, bk, bl, bm, s, Q, al, bn, bo, bp, am, an int32
	var bq, x, n, br, y, R, bs, bt, bu, ao, bv, bw, ap, bx, by, S int32
	var z, aq, ar, bz, o, T, as, at, bA, au, av, U, V, bB, bC, bD int32
	var bE, bF, W, bG, aw, bH, bI, bJ, bK, bL, bM, bN, ax, ay, g, j int32
	var bO, e, bP, bQ, bR, bS, A, bT, X, az, B, bU, bV, bW, bX, C int32
	var p, bY, bZ, aA, b0, h, aB, b1, D, aC, aD, aE, aF, b2, aG, E int32
	var b3, b4, aH, F, b5, b6, b7, b8, t, aI, aJ, b9, ca, cb, cc, aK int32
	var cd, aL, f, ce, cf, v, G, aM, aN, aO, aP, aQ, aR, H, aS, aT int32
	var aU, cg, k, I, ch, aV, aW, J, ci, aX, aY, cj, l, ck, K, L int32
	var N, cl, q, Y, aZ, a0, cm, a1, a2, Z, aa, cn, co, cp, cq, cr int32
	var cs, ct, c, a3, r, cu, O, ab, cv, cw, cx, cy, cz, a4, cA, cB int32
	var ac, cC, cD, cE, cF, cG, cH, cI int32
	var u, a5, a6, ad, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, a7, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, a8, a9, c0, ba, c1 int64
	bb = m.G0
	b = bb - 144
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 32
	af = b + 96
	a5 = base.I64_extend_i32_u(af)
	a6 = base.I64_extend_i32_u(b + 88)
	ad = base.I64_extend_i32_u(int32(4631)) << (uint(u) % 64)
	w = b + 56
	d = b + 104
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = af | 4
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = ae
	P = ae + 44
u:
	if i == bc {
		goto v
	}
	ah = i + 56
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ak = Fn12723(m, 200)
	a = m.M
	if ak == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4726))<<(uint(u)%64) | base.I64_extend_i32_u(P)
	bj = Fn8682(m, b+4, 19618064, 16780778, b+96)
	a = m.M
	if bj != 0 {
		goto x
	}
	Fn9376(m, b+96, i, bf)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 1 {
		goto y
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4658))<<(uint(u)%64) | base.I64_extend_i32_u(b+48)
	Fn8591(m, b+32, 17041818, b+88)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bm == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == 0 {
		goto A
	}
	m.T0[al].(func(*base.Module, int32))(m, Q)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bn != 0 {
		Fn12726(m, Q)
		a = m.M
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != -2147483588 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if n != 0 {
		goto C
	}
	R = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
D:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad | base.I64_extend_i32_u(b+16)
	bu = Fn8682(m, b+4, 19618064, 16777319, b+96)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bu == 0 {
		goto E
	}
	if ao != 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(b)+36))
		Fn12726(m, bv)
		a = m.M
	}
a:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cE != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, cF)
		a = m.M
	}
x:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cG != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, cH)
		a = m.M
	}
F:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cI)
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
G:
	m.G0 = b + 144
	return
H:
	if ac == -1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto G
b:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ck != K {
		goto i
	}
	L = b + 4
	N = 1
	cl = m.G0
	q = cl - 16
	m.G0 = q
	Y = N + K
	if uint32(N) <= uint32(Y) {
		goto I
	}
	aZ = 0
	Fn8633(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 143
	a9 = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a9)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a9)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch ci + 1 {
	case 0:
		goto J
	case 1:
		goto a
	default:
	}
	Fn12726(m, J)
	a = m.M
	goto a
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch ch + 1 {
	case 0:
		goto K
	case 1:
		goto b
	default:
	}
	Fn12726(m, I)
	a = m.M
	goto b
k:
	Fn2144(m, h)
	a = m.M
	goto e
L:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cg = m.G0
	k = cg - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 143
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a8)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a8)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 1, 200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	cO = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	goto c
z:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(bo < bp) {
		Fn8601(m, s)
		a = m.M
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	bs = Fn9377(m, x, b+96)
	a = m.M
	if bs != 0 {
		goto M
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	goto D
C:
	br = *(*int32)(unsafe.Add(a, uint32(i+8)))
	y = Fn12723(m, n)
	a = m.M
	if y == 0 {
		goto N
	}
	if n == 0 {
		R = y
		goto h
	}
	base.MemoryCopy(m, y, br, n)
	R = y
	goto h
E:
	if ao != 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		Fn12726(m, bw)
		a = m.M
	}
	if x == -2147483631 {
		goto b
	}
	if bi&1 != 0 {
		goto b
	}
	ap = i + 40
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn8725(m, b+32, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 13 < uint32(by-S) {
		W = S
		goto l
	}
	z = b + 4
	aq = 14
	ar = 1
	bz = m.G0
	o = bz - 16
	m.G0 = o
	T = aq + S
	if uint32(aq) <= uint32(T) {
		goto O
	}
	as = 0
	Fn8633(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = bG + W
	bH = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aw))) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(aw)+6)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bI == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4644))<<(uint(u)%64) | a6
	bJ = Fn8682(m, b+48, 19618064, 16780778, b+96)
	a = m.M
	if bJ == 0 {
		goto m
	}
	goto j
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = bF
	goto l
O:
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	au = 8
	av = at << 1
	if uint32(T) < uint32(av) {
		goto R
	}
	U = T
S:
	if uint32(U) < uint32(au) {
		goto T
	}
	V = U
U:
	Fn8635(m, o+4, at, bA, V, ar, ar)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bB != 1 {
		goto V
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	U = av
	goto S
T:
	V = au
	goto U
V:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bE
	m.G0 = o + 16
	goto Q
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = b + 4
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bO = m.G0
	e = bO - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	if 50 < uint32(j) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e+8)
	bP = Fn8682(m, ay, 19618064, 16780778, e+32)
	a = m.M
	aA = bP
X:
	m.G0 = e + 48
	if aA == 0 {
		goto Y
	}
	if ax == 0 {
		goto d
	}
	Fn12726(m, g)
	a = m.M
	goto d
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8802(m, b+96, bK)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4645))<<(uint(u)%64) | a5
	bL = Fn8682(m, b+48, 19618064, 16780778, b+88)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if !(bM < 1) {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn12726(m, bN)
		a = m.M
	}
	if bL != 0 {
		goto j
	}
	goto m
Y:
	if ax != 0 {
		Fn12726(m, g)
		a = m.M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	h = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
Z:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if b1&2 == 0 {
		goto aa
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+440)))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		aG = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
	E = D
ab:
	if E != 0 {
		goto ac
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = b4 + 88
	F = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3
	if F == 0 {
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b6 == 2 {
		goto ae
	}
	b7 = 0
	b8 = m.G0
	t = b8 - 16
	m.G0 = t
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b7
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 143
	b9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b9 != 2 {
		goto af
	}
	Fn4273(m, aJ)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aI
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cb == ca {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = t + 16
ae:
	cc = *(*int32)(unsafe.Add(a, _consts[52]))
	if b5 == cc {
		goto L
	}
	aK = 0
	cd = m.G0
	aL = 48
	f = cd - aL
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aK)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ce)
	Fn11411(m, f+36, f+47)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = cV
	m.G0 = f + aL
ag:
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn8816(m, b+48)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU == 0 {
		goto k
	}
	goto e
W:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+25)))
	if bQ <= -65 {
		goto ah
	}
	X = 25
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	az = j + -24
	B = g + az
	bU = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if bU <= -65 {
		goto ai
	}
	C = 0
g:
	p = C + az
aj:
	if uint32(p) < uint32(j) {
		goto ak
	}
	if j == p {
		goto q
	}
al:
	Fn8634(m, g, j, p, j, 19578152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8634(m, g, j, 0, A, 19578136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(g)+24)))
	if !(bR <= -65) {
		X = 24
		goto p
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(g)+23)))
	if -65 < bS {
		goto an
	}
	A = 22
ao:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(g+A))))
	if bT <= -65 {
		goto am
	}
	X = A
	goto p
an:
	A = 23
	goto ao
ai:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	if !(bV <= -65) {
		C = 1
		goto g
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if !(bW <= -65) {
		C = 2
		goto g
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	if !(-64 <= bX) {
		p = j + -20
		goto aj
	}
	C = 3
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j - p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g + p
	a7 = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a7 | base.I64_extend_i32_u(e+24)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a7 | base.I64_extend_i32_u(e+16)
	bZ = Fn8682(m, ay, 19618064, 16777348, e+32)
	a = m.M
	aA = bZ
	goto X
ak:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(g+p))))
	if bY < -64 {
		goto al
	}
	goto q
ad:
	H = Fn12722(m, 8)
	a = m.M
	if H != 0 {
		goto ap
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4643))<<(uint(u)%64) | a6
	cf = Fn8682(m, b+4, 19618064, 16777303, b+96)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if cf == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto r
	}
	aM = G + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto r
	}
	Fn2144(m, v)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
	goto d
n:
	E = aG
	goto ab
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aE = Fn12692(m, aD, 46)
	a = m.M
	if aE != 0 {
		goto ar
	}
	aF = aD
as:
	b2 = Fn3052(m, aF)
	a = m.M
	aG = b2
	goto n
ar:
	aF = aE + 1
	goto as
af:
	Fn11406(m, t+4)
	a = m.M
	goto o
aq:
	if 1073741823 < G {
		goto s
	}
	aP = G + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto s
	}
	Fn2144(m, v)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto e
	}
	goto k
ap:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = 19765396
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aS)
	goto ag
K:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto b
	}
	Fn2144(m, I)
	a = m.M
	goto b
J:
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto a
	}
	Fn2144(m, J)
	a = m.M
	goto a
i:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cs = 93
	*(*uint8)(unsafe.Add(a, uint32(cr+K))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 1
	if aj == 0 {
		goto f
	}
	if x == -2147483588 {
		goto f
	}
	ct = m.G0
	c = ct - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a3 != -2147483588 {
		goto at
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r != 0 {
		goto au
	}
	ab = 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
av:
	ba = 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(ba)%64) | base.I64_extend_i32_u(c+16)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4606))<<(uint(ba)%64) | base.I64_extend_i32_u(c+8)
	Fn8591(m, b+96, 16777217, c+40)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cx == 0 {
		goto aw
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12725(m, cy)
	a = m.M
aw:
	m.G0 = c + 64
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad | a5
	cz = Fn8682(m, b+4, 19618064, 16777978, b+48)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cz == 0 {
		goto ax
	}
	if a4 == 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12726(m, cA)
	a = m.M
	goto a
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(Y) < uint32(a2) {
		goto ay
	}
	Z = Y
az:
	if uint32(Z) < uint32(a1) {
		goto aA
	}
	aa = Z
aB:
	Fn8635(m, q+4, a0, cm, aa, N, N)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cn != 1 {
		goto aC
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, co, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Z = a2
	goto az
aA:
	aa = a1
	goto aB
aC:
	cq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cq
	m.G0 = q + 16
	goto i
f:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, cD)
		a = m.M
	}
	if ac == -2 {
		i = ah
		P = P + 56
		goto u
	}
	goto H
aD:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8633(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 28
	cv = Fn9377(m, a3, c+40)
	a = m.M
	if cv != 0 {
		goto aD
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	goto av
au:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = Fn12722(m, r)
	a = m.M
	if O == 0 {
		goto aE
	}
	if r == 0 {
		ab = O
		goto t
	}
	base.MemoryCopy(m, O, cu, r)
	ab = O
	goto t
ax:
	if a4 == 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12726(m, cB)
	a = m.M
	goto f
	goto f
}
func Fn9377(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba int32
	if l0 < 0 {
		a = l0 ^ -2147483648
	} else {
		a = 87
	}
	switch a {
	default:
		b = Fn8815(m, l1, 19602644, 17)
		return b
	case 1:
		c = Fn8815(m, l1, 19603943, 12)
		return c
	case 2:
		d = Fn8815(m, l1, 19602661, 9)
		return d
	case 3:
		e = Fn8815(m, l1, 19602999, 19)
		return e
	case 4:
		f = Fn8815(m, l1, 19603486, 14)
		return f
	case 5:
		g = Fn8815(m, l1, 19603500, 24)
		return g
	case 6:
		h = Fn8815(m, l1, 19603524, 7)
		return h
	case 7:
		i = Fn8815(m, l1, 19603531, 12)
		return i
	case 8:
		j = Fn8815(m, l1, 19603543, 15)
		return j
	case 9:
		k = Fn8815(m, l1, 19603558, 15)
		return k
	case 10:
		l = Fn8815(m, l1, 19603573, 11)
		return l
	case 11:
		n = Fn8815(m, l1, 19603584, 19)
		return n
	case 12:
		o = Fn8815(m, l1, 19603955, 10)
		return o
	case 13:
		p = Fn8815(m, l1, 19603965, 21)
		return p
	case 14:
		q = Fn8815(m, l1, 19603986, 14)
		return q
	case 15:
		r = Fn8815(m, l1, 19604000, 20)
		return r
	case 16:
		s = Fn8815(m, l1, 19604020, 16)
		return s
	case 17:
		t = Fn8815(m, l1, 19604036, 26)
		return t
	case 18:
		u = Fn8815(m, l1, 19604062, 13)
		return u
	case 19:
		v = Fn8815(m, l1, 19604075, 12)
		return v
	case 20:
		w = Fn8815(m, l1, 19604087, 18)
		return w
	case 21:
		x = Fn8815(m, l1, 19604105, 9)
		return x
	case 22:
		y = Fn8815(m, l1, 19604114, 15)
		return y
	case 23:
		z = Fn8815(m, l1, 19581032, 11)
		return z
	case 24:
		A = Fn8815(m, l1, 19604129, 13)
		return A
	case 25:
		B = Fn8815(m, l1, 20102360, 9)
		return B
	case 26:
		C = Fn8815(m, l1, 19604142, 8)
		return C
	case 27:
		D = Fn8815(m, l1, 19604150, 13)
		return D
	case 28:
		E = Fn8815(m, l1, 19604163, 15)
		return E
	case 29:
		F = Fn8815(m, l1, 19604178, 11)
		return F
	case 30:
		G = Fn8815(m, l1, 19604189, 14)
		return G
	case 31:
		H = Fn8815(m, l1, 19604203, 16)
		return H
	case 32:
		I = Fn8815(m, l1, 19604219, 15)
		return I
	case 33:
		J = Fn8815(m, l1, 19604234, 23)
		return J
	case 34:
		K = Fn8815(m, l1, 19604257, 16)
		return K
	case 35:
		L = Fn8815(m, l1, 19582856, 4)
		return L
	case 36:
		M = Fn8815(m, l1, 19604273, 9)
		return M
	case 37:
		N = Fn8815(m, l1, 19604282, 16)
		return N
	case 38:
		O = Fn8815(m, l1, 19603603, 17)
		return O
	case 39:
		P = Fn8815(m, l1, 19603620, 12)
		return P
	case 40:
		Q = Fn8815(m, l1, 19603632, 12)
		return Q
	case 41:
		R = Fn8815(m, l1, 19603644, 9)
		return R
	case 42:
		S = Fn8815(m, l1, 19603653, 10)
		return S
	case 43:
		T = Fn8815(m, l1, 19603663, 10)
		return T
	case 44:
		U = Fn8815(m, l1, 19603673, 8)
		return U
	case 45:
		V = Fn8815(m, l1, 19603681, 21)
		return V
	case 46:
		W = Fn8815(m, l1, 19603702, 9)
		return W
	case 47:
		X = Fn8815(m, l1, 19603711, 12)
		return X
	case 48:
		Y = Fn8815(m, l1, 19603723, 8)
		return Y
	case 49:
		Z = Fn8815(m, l1, 19603731, 11)
		return Z
	case 50:
		aa = Fn8815(m, l1, 19603742, 16)
		return aa
	case 51:
		ab = Fn8815(m, l1, 19603758, 14)
		return ab
	case 52:
		ac = Fn8815(m, l1, 19603772, 10)
		return ac
	case 53:
		ad = Fn8815(m, l1, 19603782, 13)
		return ad
	case 54:
		ae = Fn8815(m, l1, 19603795, 10)
		return ae
	case 55:
		af = Fn8815(m, l1, 19603805, 15)
		return af
	case 56:
		ag = Fn8815(m, l1, 19603820, 14)
		return ag
	case 57:
		ah = Fn8815(m, l1, 19603834, 22)
		return ah
	case 58:
		ai = Fn8815(m, l1, 19603856, 11)
		return ai
	case 59:
		aj = Fn8815(m, l1, 19603867, 15)
		return aj
	case 60:
		ak = Fn8815(m, l1, 19603882, 12)
		return ak
	case 61:
		al = Fn8815(m, l1, 19603894, 13)
		return al
	case 62:
		am = Fn8815(m, l1, 19603907, 22)
		return am
	case 63:
		an = Fn8815(m, l1, 19603929, 14)
		return an
	case 64:
		ao = Fn8815(m, l1, 19602670, 9)
		return ao
	case 65:
		ap = Fn8815(m, l1, 19602679, 12)
		return ap
	case 66:
		aq = Fn8815(m, l1, 19602691, 26)
		return aq
	case 67:
		ar = Fn8815(m, l1, 19602717, 26)
		return ar
	case 68:
		as = Fn8815(m, l1, 19602743, 9)
		return as
	case 69:
		at = Fn8815(m, l1, 19602752, 11)
		return at
	case 70:
		au = Fn8815(m, l1, 19602763, 9)
		return au
	case 71:
		av = Fn8815(m, l1, 19602772, 12)
		return av
	case 72:
		aw = Fn8815(m, l1, 19602784, 13)
		return aw
	case 73:
		ax = Fn8815(m, l1, 19602797, 16)
		return ax
	case 74:
		ay = Fn8815(m, l1, 19603018, 23)
		return ay
	case 75:
		az = Fn8815(m, l1, 19603041, 26)
		return az
	case 76:
		aA = Fn8815(m, l1, 19603067, 13)
		return aA
	case 77:
		aB = Fn8815(m, l1, 19603080, 15)
		return aB
	case 78:
		aC = Fn8815(m, l1, 19603095, 14)
		return aC
	case 79:
		aD = Fn8815(m, l1, 19603109, 14)
		return aD
	case 80:
		aE = Fn8815(m, l1, 19603123, 15)
		return aE
	case 81:
		aF = Fn8815(m, l1, 19603138, 15)
		return aF
	case 82:
		aG = Fn8815(m, l1, 19603153, 18)
		return aG
	case 83:
		aH = Fn8815(m, l1, 19603171, 15)
		return aH
	case 84:
		aI = Fn8815(m, l1, 19603186, 14)
		return aI
	case 85:
		aJ = Fn8815(m, l1, 19603200, 14)
		return aJ
	case 86:
		aK = Fn8815(m, l1, 19603214, 13)
		return aK
	case 87:
		aL = Fn8815(m, l1, 19603227, 17)
		return aL
	case 88:
		aM = Fn8815(m, l1, 19603244, 19)
		return aM
	case 89:
		aN = Fn8815(m, l1, 19603263, 14)
		return aN
	case 90:
		aO = Fn8815(m, l1, 19603277, 16)
		return aO
	case 91:
		aP = Fn8815(m, l1, 19603293, 27)
		return aP
	case 92:
		aQ = Fn8815(m, l1, 19603320, 29)
		return aQ
	case 93:
		aR = Fn8815(m, l1, 19603349, 30)
		return aR
	case 94:
		aS = Fn8815(m, l1, 19603379, 32)
		return aS
	case 95:
		aT = Fn8815(m, l1, 19603411, 24)
		return aT
	case 96:
		aU = Fn8815(m, l1, 19603435, 8)
		return aU
	case 97:
		aV = Fn8815(m, l1, 19603443, 11)
		return aV
	case 98:
		aW = Fn8815(m, l1, 19603454, 20)
		return aW
	case 99:
		aX = Fn8815(m, l1, 19603474, 12)
		return aX
	case 100:
		aY = Fn8815(m, l1, 19602813, 10)
		return aY
	case 101:
		aZ = Fn8815(m, l1, 19602823, 9)
		return aZ
	case 102:
		a0 = Fn8815(m, l1, 19602832, 12)
		return a0
	case 103:
		a1 = Fn8815(m, l1, 19602844, 12)
		return a1
	case 104:
		a2 = Fn8815(m, l1, 19602856, 12)
		return a2
	case 105:
		a3 = Fn8815(m, l1, 19602868, 15)
		return a3
	case 106:
		a4 = Fn8815(m, l1, 19602883, 18)
		return a4
	case 107:
		a5 = Fn8815(m, l1, 19602901, 18)
		return a5
	case 108:
		a6 = Fn8815(m, l1, 19602919, 20)
		return a6
	case 109:
		a7 = Fn8815(m, l1, 19602939, 13)
		return a7
	case 110:
		a8 = Fn8815(m, l1, 19602952, 16)
		return a8
	case 111:
		a9 = Fn8815(m, l1, 19602968, 12)
		return a9
	case 112:
		ba = Fn8815(m, l1, 19602980, 19)
		return ba
	}
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var be, b, t, u, o, ab, K, bf, v, g, i, ac, f, l, bg, L int32
	var bh, bi, d, ad, c, ae, bj, bk, af, ag, w, ah, ai, N, aj, ak int32
	var bl, bm, r, bn, s, bo, bp, al, am, n, an, bq, ao, O, br, ap int32
	var aq, ar, bs, bt, as, x, bu, bv, bw, bx, p, at, au, by, bz, bA int32
	var bB, av, aw, bC, P, y, bD, bE, bF, bG, bH, bI, ax, ay, Q, bJ int32
	var az, aA, bK, R, z, bL, bM, bN, bO, bP, bQ, aB, aC, aD, aE, bR int32
	var aF, e, bS, bT, q, S, aG, bU, bV, bW, aH, aI, aJ, aK, bX, T int32
	var A, bY, bZ, b0, b1, b2, aL, aM, b3, U, B, b4, b5, b6, b7, b8 int32
	var b9, aN, ca, aO, cb, cc, cd, aP, aQ, aR, ce, cf, cg, ch, aS, ci int32
	var aT, cj, V, C, ck, cl, cm, aU, cn, co, aV, cp, aW, aX, aY, cq int32
	var j, cr, cs, h, W, X, Y, Z, D, E, F, aZ, a0, a1, a2, ct int32
	var a3, cu, cv, k, cw, a4, a5, a6, a7, aa, a8, a9, G, H, I int32
	var ba, bb, cx, bc, J, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bd int64
	be = m.G0
	b = be - 144
	m.G0 = b
	if l2 != 0 {
		goto t
	}
	u = 1
h:
	if l3 != 0 {
		goto u
	}
	G = l2
	H = u
	I = l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 144
	return
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto l
	}
	Fn2144(m, aa)
	a = m.M
l:
	if i == 0 {
		goto i
	}
	Fn12726(m, f)
	a = m.M
	goto i
v:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = Fn12723(m, l2)
	a = m.M
	if t == 0 {
		goto v
	}
	if l2 == 0 {
		u = t
		goto h
	}
	base.MemoryCopy(m, t, l1, l2)
	u = t
	goto h
u:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
w:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if K != bf {
		goto m
	}
	ba = base.I64_extend_i32_u(int32(4606)) << 32
	bb = ba | base.I64_extend_i32_u(b+24)
	v = b + 56
	g = b + 104
	i = l2
	ac = o
	f = u
	l = l2
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg == -1 {
		goto y
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bh = Fn1785(m, ac, b+12, b+48, b+96, L)
	a = m.M
	if bh == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
B:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&16 != 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = af + 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
E:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	goto a
m:
	cv = m.G0
	k = cv - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19590536
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto m
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ct == cu {
		i = D
		ac = a3
		f = E
		l = F
		goto x
	}
	goto G
e:
	Fn12726(m, Z)
	a = m.M
	D = W
	E = X
	F = Y
	goto c
H:
	cs = m.G0
	h = cs - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 143
	bd = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bd)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bd)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cq = m.G0
	j = cq - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19590479
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&16 != 0 {
		goto I
	}
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = r + 1
	if r == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = r
	if r != 0 {
		goto f
	}
	Fn2144(m, 20225472)
	a = m.M
f:
	bn = m.G0
	s = bn - 16
	m.G0 = s
	if c != 0 {
		goto J
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	J = -1
p:
	m.G0 = s + 16
	if J != -1 {
		goto q
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bt + 88
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs
	if x == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[51]))
	if bv == 2 {
		goto K
	}
	bw = 0
	bx = m.G0
	p = bx - 16
	m.G0 = p
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bw
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 143
	by = *(*int32)(unsafe.Add(a, _consts[51]))
	if by != 2 {
		goto L
	}
	Fn4273(m, au)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = at
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bA == bz {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = p + 16
K:
	bB = *(*int32)(unsafe.Add(a, _consts[52]))
	if bu != bB {
		goto M
	}
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		G = i
		H = f
		I = l
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	if ak != 0 {
		G = i
		H = f
		I = l
		goto d
	}
	Fn2144(m, N)
	a = m.M
	G = i
	H = f
	I = l
	goto d
N:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba | base.I64_extend_i32_u(b+36)
	Fn8591(m, b+48, 16781244, b+96)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	aT = Fn2152(m, c)
	a = m.M
	if aT != 0 {
		goto O
	}
	cj = m.G0
	V = cj - 16
	m.G0 = V
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	if cl == 2 {
		goto Q
	}
	Fn8564(m, V+15)
	a = m.M
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[52]))
	if ck == cm {
		goto R
	}
	Fn8565(m, g, C)
	a = m.M
S:
	m.G0 = V + 16
	cO = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(v))) = cR
	aU = 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	cn = Fn8801(m, c, b+48, b+36, 19618064)
	a = m.M
	if cn != 0 {
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9389(m, b+24, f, l, aS, ci, aV, cp)
	a = m.M
	if i != 0 {
		Fn12726(m, f)
		a = m.M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if co != 0 {
		Fn12726(m, aV)
		a = m.M
	}
	if ch != 0 {
		W = aY
		X = aX
		Y = aW
		Z = aS
		goto e
	}
	D = aY
	E = aX
	F = aW
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aL = Fn3114(m, d, b+92)
	a = m.M
	if aL != 0 {
		goto U
	}
	aM = b + 104
	b3 = m.G0
	U = b3 - 16
	m.G0 = U
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto V
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b5 == 2 {
		goto W
	}
	Fn8564(m, U+15)
	a = m.M
W:
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b4 == b6 {
		goto X
	}
	Fn8565(m, aM, B)
	a = m.M
Y:
	m.G0 = U + 16
	cL = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cN
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	goto a
M:
	aE = 0
	bR = m.G0
	aF = 48
	e = bR - aF
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aE)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bS)
	Fn11411(m, e+36, e+47)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = cH
	m.G0 = e + aF
	bT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bT == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	S = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if S == 0 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if aG == 0 {
		goto aa
	}
	m.T0[aG].(func(*base.Module, int32))(m, S)
	a = m.M
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bU != 0 {
		Fn12726(m, S)
		a = m.M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aJ = Fn3114(m, d, b+92)
	a = m.M
	if aJ != 0 {
		goto N
	}
	aK = b + 104
	bX = m.G0
	T = bX - 16
	m.G0 = T
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto ab
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bZ == 2 {
		goto ac
	}
	Fn8564(m, T+15)
	a = m.M
ac:
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	if bY == b0 {
		goto ad
	}
	Fn8565(m, aK, A)
	a = m.M
ae:
	m.G0 = T + 16
	cI = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cK
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b2
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	av = Fn3114(m, d, b+92)
	a = m.M
	if av != 0 {
		goto af
	}
	aw = b + 104
	bC = m.G0
	P = bC - 16
	m.G0 = P
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto ag
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bE = *(*int32)(unsafe.Add(a, _consts[51]))
	if bE == 2 {
		goto ah
	}
	Fn8564(m, P+15)
	a = m.M
ah:
	bF = *(*int32)(unsafe.Add(a, _consts[52]))
	if bD == bF {
		goto ai
	}
	Fn8565(m, aw, y)
	a = m.M
aj:
	m.G0 = P + 16
	cy = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cA
	bG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	goto a
J:
	bo = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	al = bp & 16777216
	if al != 0 {
		n = c
		goto s
	}
	am = Fn507(m, c)
	a = m.M
	if am != 0 {
		n = am
		goto s
	}
	J = -1
	goto p
s:
	an = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(an) {
		goto ak
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_s(bq * (1 - an&3))
	ap = 0
al:
	if al != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	cx = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if ap != 0 {
		goto am
	}
	bc = cx
an:
	J = bc
	goto p
ak:
	ao = 8
	O = 1
	br = Fn1664(m, n, s+ao, ao, O, O, O)
	a = m.M
	ap = int32(uint32(br) >> 31)
	goto al
am:
	bc = -1
	goto an
L:
	Fn11406(m, p+4)
	a = m.M
	goto r
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	ax = b + 48
	Fn8591(m, ax, 16781244, b+96)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	az = Fn3114(m, c, ax)
	a = m.M
	if az != 0 {
		goto ao
	}
	aA = b + 104
	bK = m.G0
	R = bK - 16
	m.G0 = R
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[51]))
	if bM == 2 {
		goto aq
	}
	Fn8564(m, R+15)
	a = m.M
aq:
	bN = *(*int32)(unsafe.Add(a, _consts[52]))
	if bL == bN {
		goto ar
	}
	Fn8565(m, aA, z)
	a = m.M
as:
	m.G0 = R + 16
	cB = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cD
	bO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	if ay == 0 {
		goto a
	}
	Fn12726(m, Q)
	a = m.M
	goto a
ai:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8566(m, aw)
	a = m.M
	goto aj
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9389(m, b+36, f, l, Q, bJ, az, bQ)
	a = m.M
	if i != 0 {
		Fn12726(m, f)
		a = m.M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay == 0 {
		D = aD
		E = aC
		F = aB
		goto c
	}
	W = aD
	X = aC
	Y = aB
	Z = Q
	goto e
ar:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8566(m, aA)
	a = m.M
	goto as
Z:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(bV < bW) {
		Fn8601(m, q)
		a = m.M
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
ad:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8566(m, aK)
	a = m.M
	goto ae
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	aN = b + 96
	Fn8591(m, b+48, 16781244, aN)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9175(m, aN, J)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9389(m, b+36, f, l, aO, cb, cc, cd)
	a = m.M
	if i != 0 {
		Fn12726(m, f)
		a = m.M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ce != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn12726(m, cf)
		a = m.M
	}
	if ca != 0 {
		W = aR
		X = aQ
		Y = aP
		Z = aO
		goto e
	}
	D = aR
	E = aQ
	F = aP
	goto c
X:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8566(m, aM)
	a = m.M
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = 0
	goto T
R:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8566(m, g)
	a = m.M
	goto S
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bJ, bK, b, bL, bM, ai, bN, bO, i, aj, ak, bP, bQ, bR, bS, al int32
	var B, bT, bU, bV, bW, bX, bY, am, bZ, b0, j, an, ao, b1, b2, b3 int32
	var b4, ap, b5, d, b6, b7, b8, aq, b9, ca, k, ar, as, cb, cc, cd int32
	var ce, at, cf, l, cg, au, ch, g, ci, cj, ck, av, cl, cm, n, aw int32
	var ax, cn, co, cp, cq, ay, cr, f, az, cs, v, aA, C, R, S, aB int32
	var aC, aD, aE, T, aF, w, aG, ct, D, aH, aI, cu, o, U, aJ, V int32
	var aK, cv, aL, W, X, cw, cx, cy, cz, cA, Y, aM, Z, aN, aO, cB int32
	var cC, q, r, x, cD, cE, aa, aP, E, cF, cG, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, aY, aZ, s, cH, cI, t, cJ, cK, a0, cL, cM, u int32
	var a1, F, cN, cO, cP, G, a2, cQ, ab, a3, a4, a5, ac, H, cR, cS int32
	var a6, a7, a8, cT, a9, z, ba, cU, I, cV, bb, bc, c, e, cW, h int32
	var cX, cY, bd, be, J, bf, bg, bh, ad, p, K, ae, af, cZ, ag, bi int32
	var bj, bk, ah, L, c0, c1, bl, bm, bn, c2, bo, A, bp, c3, N, c4 int32
	var bq, br, bs, bt, bu, bv, bw, bx, O, by, bz, c5, c6, c7, P, bA int32
	var bB, bC, bD, bE, bF, Q, bG, bH int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, bI, d1, d2 int64
	_, _, _, _, _ = bJ, bW, b6, ci, cH
	bJ = 0
	bK = m.G0
	b = bK - 272
	m.G0 = b
	c8 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c8
	bL = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if bL == 2 {
		al = 20514228
		goto B
	}
	bM = 20514224
	ai = b + 152
	bN = 0
	bO = m.G0
	i = bO - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bN
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aj
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bP
	c9 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c9
	bQ = *(*int32)(unsafe.Add(a, _consts[66]))
	if bQ != 2 {
		goto C
	}
	Fn4273(m, ak)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aj
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bS == bR {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = i + 32
	al = 20514228
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn9338(m, b+16, B, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bU != 1 {
		goto D
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 272
	return
C:
	Fn8670(m, bM, i+8)
	a = m.M
	goto m
D:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = 0
	de = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = de
	bX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if bX == 2 {
		ap = 20514292
		goto E
	}
	bY = 20514288
	am = b + 152
	bZ = 0
	b0 = m.G0
	j = b0 - 32
	m.G0 = j
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bZ
	ao = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = an
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b1
	df = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = df
	b2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if b2 != 2 {
		goto F
	}
	Fn4273(m, ao)
	a = m.M
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = an
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b4 == b3 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = j + 32
	ap = 20514292
E:
	Fn9345(m, b+16, B, ap)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b5 != 1 {
		goto G
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto b
	}
	Fn2144(m, O)
	a = m.M
	goto b
F:
	Fn8670(m, bY, j+8)
	a = m.M
	goto n
H:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	bI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bI
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	c7 = 28
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c7)
	P = Fn12722(m, 112)
	a = m.M
	if P != 0 {
		goto I
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = 0
	dk = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dk
	b7 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if b7 == 2 {
		at = 20514244
		goto J
	}
	b8 = 20514240
	aq = b + 152
	b9 = 0
	ca = m.G0
	k = ca - 32
	m.G0 = k
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b9
	as = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	cb = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cb
	dl = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dl
	cc = *(*int32)(unsafe.Add(a, _consts[70]))
	if cc != 2 {
		goto K
	}
	Fn4273(m, as)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ar
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ce == cd {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = k + 32
	at = 20514244
J:
	Fn9425(m, b+16, B, at)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cf != 1 {
		goto L
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
K:
	Fn8670(m, b8, k+8)
	a = m.M
	goto o
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cg != 0 {
		goto M
	}
	au = 0
N:
	Fn9226(m, b+16, b+8, au, l2)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ch != 1 {
		goto O
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
	goto e
M:
	au = b + 4
	goto N
O:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	ci = 0
	du = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = du
	cj = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if cj == 2 {
		ay = 20514260
		goto P
	}
	ck = 20514256
	av = b + 152
	cl = 0
	cm = m.G0
	n = cm - 32
	m.G0 = n
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cl
	ax = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aw
	cn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cn
	dv = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dv
	co = *(*int32)(unsafe.Add(a, _consts[72]))
	if co != 2 {
		goto Q
	}
	Fn4273(m, ax)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aw
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cq == cp {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = n + 32
	ay = 20514260
P:
	Fn9468(m, b+16, B, ay)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr != 1 {
		goto R
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + -1
	if aV != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn8868(m, y+8)
	a = m.M
	if y == -1 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aW + -1
	if aW != 1 {
		goto q
	}
	Fn12725(m, y)
	a = m.M
q:
	goto a
Q:
	Fn8670(m, ck, n+8)
	a = m.M
	goto p
S:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = x
	s = b + 152
	cH = 20514264
	cI = m.G0
	t = cI - 16
	m.G0 = t
	dJ = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = dJ
	cJ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 15
	if cJ != 2 {
		goto U
	}
	a0 = 20514276
V:
	m.G0 = t + 16
	cL = *(*int32)(unsafe.Add(a, uint32(a0)))
	cM = m.G0
	u = cM - 48
	m.G0 = u
	a1 = Fn2167(m, d, cL)
	a = m.M
	if a1 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a1
	a2 = 0
X:
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	m.G0 = u + 48
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cQ != 1 {
		goto Y
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ab = b + 256
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a4 == 0 {
		goto Z
	}
	a5 = a4
	ac = a3
aa:
	H = *(*int32)(unsafe.Add(a, uint32(ac)))
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[48]))
	if cR < cS {
		goto ab
	}
	Fn8601(m, H)
	a = m.M
g:
	a8 = a5 + -1
	if a8 != 0 {
		a5 = a8
		ac = ac + 4
		goto aa
	}
Z:
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cT == 0 {
		goto ac
	}
	Fn12725(m, a3)
	a = m.M
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 + -1
	if a9 != 1 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+148)))
	Fn8868(m, z+8)
	a = m.M
	if z == -1 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ba + -1
	if ba != 1 {
		goto h
	}
	Fn12725(m, z)
	a = m.M
h:
	cU = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+144)))
	cV = *(*int32)(unsafe.Add(a, _consts[48]))
	if cU < cV {
		goto ad
	}
	Fn8601(m, I)
	a = m.M
ae:
	goto a
R:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
af:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 16
	aA = Fn9487(m, b+120)
	a = m.M
	if aA == v {
		goto ag
	}
	C = Fn12723(m, 16)
	a = m.M
	if C != 0 {
		goto ah
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dC != 1 {
		goto S
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	cD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto ai
	}
	aa = r
	aP = q
aj:
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[48]))
	if cF < cG {
		goto ak
	}
	Fn8601(m, E)
	a = m.M
i:
	aS = aP + -1
	if aS != 0 {
		aa = aa + 4
		aP = aS
		goto aj
	}
ai:
	if x != 0 {
		Fn12726(m, r)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cE
	dG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = C
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	dA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	T = aE
	aF = C
	w = aD
al:
	aG = Fn9487(m, b+152)
	a = m.M
	if aG == 0 {
		goto am
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if w != ct {
		Y = aF
		goto s
	}
	D = b + 256
	aH = 1
	aI = 4
	cu = m.G0
	o = cu - 16
	m.G0 = o
	U = aH + w
	if uint32(aH) <= uint32(U) {
		goto an
	}
	aJ = 0
	Fn8633(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if !(aB <= 1073741823) {
		q = v
		r = R
		x = 0
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	if aC != 0 {
		q = v
		r = R
		x = 0
		goto c
	}
	Fn2144(m, S)
	a = m.M
	q = v
	r = R
	x = 0
	goto c
am:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, Z)
	a = m.M
t:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	q = w
	r = cC
	x = cB
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(Y+T))) = aG
	aM = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aM
	T = T + 4
	aF = Y
	w = aM
	goto al
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Y = cA
	goto s
an:
	V = 4
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	cv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aL = aK << 1
	if uint32(U) < uint32(aL) {
		goto ap
	}
	W = U
aq:
	if uint32(W) < uint32(V) {
		goto ar
	}
	X = W
as:
	Fn8635(m, o+V, aK, cv, X, aI, aI)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cw != 1 {
		goto at
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, cx, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	W = aL
	goto aq
ar:
	X = V
	goto as
at:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cz
	m.G0 = o + 16
	goto ao
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto i
	}
	Fn2144(m, E)
	a = m.M
	goto i
U:
	cK = Fn8648(m, 20514272, t)
	a = m.M
	a0 = cK
	goto V
W:
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cO = *(*int32)(unsafe.Add(a, _consts[51]))
	if cO == 2 {
		goto av
	}
	Fn8564(m, u+47)
	a = m.M
av:
	cP = *(*int32)(unsafe.Add(a, _consts[52]))
	if cN == cP {
		goto aw
	}
	Fn8565(m, u+8, F)
	a = m.M
ax:
	G = u + 8
	dK = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dN
	a2 = 1
	goto X
aw:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8566(m, u+8)
	a = m.M
	goto ax
Y:
	c = b + 216
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cW = m.G0
	h = cW - 48
	m.G0 = h
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+87)))
	if cY&16 != 0 {
		goto ay
	}
	bd = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
aA:
	J = Fn12722(m, 8)
	a = m.M
	if J == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bf)
	af = bg
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.G0 = h + 48
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cZ != 1 {
		goto H
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ag = b + 256
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bj == 0 {
		goto aC
	}
	bk = bj
	ah = bi
aD:
	L = *(*int32)(unsafe.Add(a, uint32(ah)))
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c0 < c1 {
		goto aE
	}
	Fn8601(m, L)
	a = m.M
j:
	bn = bk + -1
	if bn != 0 {
		bk = bn
		ah = ah + 4
		goto aD
	}
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c2 == 0 {
		goto aF
	}
	Fn12725(m, bi)
	a = m.M
aF:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + -1
	if bo != 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+148)))
	Fn8868(m, A+8)
	a = m.M
	if A == -1 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bp + -1
	if bp != 1 {
		goto k
	}
	Fn12725(m, A)
	a = m.M
k:
	c3 = 0
	N = *(*int32)(unsafe.Add(a, uint32(b+144)))
	c4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c3 < c4 {
		goto aG
	}
	Fn8601(m, N)
	a = m.M
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2144(m, H)
	a = m.M
	goto g
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto v
	}
	Fn2144(m, I)
	a = m.M
v:
	goto ae
aI:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	bh = Fn3114(m, e, h+44)
	a = m.M
	if bh == 0 {
		Fn8616(m, h+8)
		a = m.M
		dS = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = dS
		ad = h + 16
		dT = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(ad)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = dV
		af = 1
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if p != 0 {
		goto aJ
	}
	ae = 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	af = 0
	goto u
aJ:
	K = Fn12722(m, p)
	a = m.M
	if K == 0 {
		goto aI
	}
	if p == 0 {
		ae = K
		goto w
	}
	base.MemoryCopy(m, K, bh, p)
	ae = K
	goto w
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		goto j
	}
	Fn2144(m, L)
	a = m.M
	goto j
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto x
	}
	Fn2144(m, N)
	a = m.M
x:
	goto aH
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto y
	}
	Fn2144(m, e)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto z
	}
	Fn2144(m, l)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto l
	}
	Fn2144(m, Q)
	a = m.M
l:
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	base.MemoryCopy(m, P+8, b+16, int32(104))
	goto aK
}
func Fn9522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dD, b, bg, bu, d, y, cf, bv, cg, V, dE, ch, ci, cj, W, ck int32
	var bV, bW, bw, cl, dF, z, dG, i, X, cm, bh, cn, bX, bY, co, cp int32
	var cq, cr, bZ, b0, cs, ct, cu, e, A, cv, cw, bx, cx, cy, cz, cA int32
	var b1, cB, b2, b3, cC, cD, dH, by, cE, bz, cF, cG, dI, cH, cI, c int32
	var cJ, b4, b5, cK, b6, cL, cM, cN, cO, cP, B, cQ, b7, dJ, C, cR int32
	var f, D, cS, cT, bA, cU, cV, cW, b8, bi, cX, b9, ca, cY, cZ, dK int32
	var bj, c0, dL, c1, c2, cb, bB, dM, dN, dO, c3, dP, dQ, c4, dR, c5 int32
	var c6, dS, dT, E, dU, dV, F, dW int32
	var c7, dX, dY, dZ, d0, c8, cc, d1, c9, da, bC, cd, db, dc, d2, d3 int64
	var d4, d5, bD, bE, bk, bl, Y, Z, aa, ab, ac, ad, ae, bm, bn, G int64
	var d6, d7, d8, j, af, ag, ah, ai, aj, ak, al, d9, ea, k, H, eb int64
	var dd, ec, l, am, an, ao, ap, aq, ar, as, de, ed, n, I, df, dg int64
	var ee, o, at, au, av, aw, ax, ay, az, ef, p, J, dh, T, bo, bF int64
	var bG, bH, bI, bJ, bK, bL, K, q, aA, aB, aC, aD, aE, aF, aG, g int64
	var L, eg, di, eh, dj, dk, ei, ej, dl, dm, dn, do, dp, dq, dr, ek int64
	var el, em, en, ds, ce, dt, du, eo, ep, eq, er, bM, bN, bp, bq, aH int64
	var aI, aJ, aK, aL, aM, aN, br, bs, N, es, et, eu, r, aO, aP, aQ int64
	var aR, aS, aT, aU, ev, ew, s, O, ex, dv, ey, t, aV, aW, aX, aY int64
	var aZ, a0, a1, dw, ez, u, P, dx, dy, eA, v, a2, a3, a4, a5, a6 int64
	var a7, a8, eB, w, Q, dz, U, bt, bO, bP, bQ, bR, bS, bT, bU, R int64
	var x, a9, ba, bb, bc, bd, be, bf, h, S, eC, dA, eD, dB, dC, eE int64
	var eF int64
	dD = m.G0
	b = dD - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = bg + 1
	if bu == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = d + 1
	cf = int32(uint32(y) >> 3)
	if uint32(d) < 8 {
		goto l
	}
	bv = cf * 7
m:
	if uint32(bu) <= uint32(int32(uint32(bv)>>1)) {
		goto n
	}
	cg = bv + 1
	if uint32(cg) < uint32(bu) {
		goto o
	}
	V = cg
p:
	if uint32(V) < 15 {
		goto q
	}
	if 536870911 < uint32(V) {
		goto r
	}
	dE = base.I32_div_u_s(V<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dE+-1)) % 32)
s:
	c7 = base.I64_extend_i32_u(W) * 12
	if base.I32_wrap_i64(int64(uint64(c7)>>32)) != 0 {
		goto a
	}
	ck = base.I32_wrap_i64(c7)
	if 4294967288 < uint32(ck) {
		goto a
	}
	bV = (ck + 4) & -8
	bW = W + 8
	bw = bV + bW
	if uint32(bw) < uint32(bV) {
		goto a
	}
	if 2147483640 < uint32(bw) {
		goto a
	}
	cl = Fn12723(m, bw)
	a = m.M
	if cl != 0 {
		goto t
	}
	Fn11121(m, bw, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dV = m.G0
	F = dV - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 19643026
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(dW)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	Fn11145(m, F+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G0
	E = dT - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 19643026
	dU = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn11145(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return -1
n:
	if y == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = 0
	b4 = cf + base.B2i32(y&7 != cJ)
	if b4 == 1 {
		cO = cJ
		goto u
	}
	b5 = 0
	cK = b4 & 1073741822
v:
	b6 = c + b5
	dl = *(*int64)(unsafe.Add(a, uint32(b6)))
	dm = -1
	dn = 7
	do = 72340172838076673
	dp = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b6))) = int64(uint64(dl^dm)>>(uint(dn)%64))&do + (dl | dp)
	cL = b6 + 8
	dq = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = int64(uint64(dq^dm)>>(uint(dn)%64))&do + (dq | dp)
	cM = b5 + 16
	cN = cK + -2
	if cN != 0 {
		b5 = cM
		cK = cN
		goto v
	}
	if b4&1 == 0 {
		goto w
	}
	cO = cM
u:
	cP = c + cO
	dr = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = int64(uint64(dr^-1)>>7)&72340172838076673 + (dr | 9187201950435737471)
w:
	if uint32(y) < 8 {
		goto x
	}
	ek = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+y))) = ek
g:
	el = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = 0
y:
	cQ = B + 1
	b7 = c + B
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dJ != 128 {
		goto c
	}
	C = c + cQ*-12
	cR = c + (0-B)*12
z:
	f = *(*int32)(unsafe.Add(a, uint32(cR+-4)))
	D = *(*int32)(unsafe.Add(a, uint32(cR+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	ce = (ds + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto A
	}
	if 1 < uint32(f) {
		goto B
	}
	dt = 0
	if f != 1 {
		bM = dt
		bN = dt
		goto d
	}
	du = int64(*(*uint8)(unsafe.Add(a, uint32(D))))
	bM = du
	bN = du
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = bp ^ bM
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = br ^ bN
	N = (bq<<(uint(aH)%64) | bq&aI<<(uint(aJ)%64) | (bq&aK<<(uint(aL)%64) | bq&aM<<(uint(aN)%64)) | (int64(uint64(bp)>>(uint(aN)%64))&aM | int64(uint64(bp)>>(uint(aL)%64))&aK | (int64(uint64(bp)>>(uint(aJ)%64))&aI | int64(uint64(bp)>>(uint(aH)%64))))) * (bs ^ -1)
	es = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(N<<(uint(aH)%64)|N&aI<<(uint(aJ)%64)|(N&aK<<(uint(aL)%64)|N&aM<<(uint(aN)%64))|(int64(uint64(N)>>(uint(aN)%64))&aM|int64(uint64(N)>>(uint(aL)%64))&aK|(int64(uint64(N)>>(uint(aJ)%64))&aI|int64(uint64(N)>>(uint(aH)%64))))^(es+ce)^(bs<<(uint(aH)%64)|bs&aI<<(uint(aJ)%64)|(bs&aK<<(uint(aL)%64)|bs&aM<<(uint(aN)%64))|(int64(uint64(br)>>(uint(aN)%64))&aM|int64(uint64(br)>>(uint(aL)%64))&aK|(int64(uint64(br)>>(uint(aJ)%64))&aI|int64(uint64(br)>>(uint(aH)%64)))))*bq, int64(23))
h:
	bt = U ^ 255
	bO = 56
	bP = 65280
	bQ = 40
	bR = 16711680
	bS = 24
	bT = 4278190080
	bU = 8
	R = (bt<<(uint(bO)%64) | bt&bP<<(uint(bQ)%64) | (bt&bR<<(uint(bS)%64) | bt&bT<<(uint(bU)%64)) | (int64(uint64(U)>>(uint(bU)%64))&bT | int64(uint64(U)>>(uint(bS)%64))&bR | (int64(uint64(U)>>(uint(bQ)%64))&bP | int64(uint64(U)>>(uint(bO)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R<<(uint(bO)%64) | R&bP<<(uint(bQ)%64) | (R&bR<<(uint(bS)%64) | R&bT<<(uint(bU)%64)) | (int64(uint64(R)>>(uint(bU)%64))&bT | int64(uint64(R)>>(uint(bS)%64))&bR | (int64(uint64(R)>>(uint(bQ)%64))&bP | int64(uint64(R)>>(uint(bO)%64)))) ^ bt*3278503208170049880
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	S = (h<<(uint(a9)%64) | h&ba<<(uint(bb)%64) | (h&bc<<(uint(bd)%64) | h&be<<(uint(bf)%64)) | (int64(uint64(h)>>(uint(bf)%64))&be | int64(uint64(h)>>(uint(bd)%64))&bc | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))))) * (x ^ -1)
	b8 = base.I32_wrap_i64(base.I64_rotl((x<<(uint(a9)%64)|x&ba<<(uint(bb)%64)|(x&bc<<(uint(bd)%64)|x&be<<(uint(bf)%64))|(int64(uint64(x)>>(uint(bf)%64))&be|int64(uint64(x)>>(uint(bd)%64))&bc|(int64(uint64(x)>>(uint(bb)%64))&ba|int64(uint64(x)>>(uint(a9)%64)))))*h^(S<<(uint(a9)%64)|S&ba<<(uint(bb)%64)|(S&bc<<(uint(bd)%64)|S&be<<(uint(bf)%64))|(int64(uint64(S)>>(uint(bf)%64))&be|int64(uint64(S)>>(uint(bd)%64))&bc|(int64(uint64(S)>>(uint(bb)%64))&ba|int64(uint64(S)>>(uint(a9)%64))))), h))
	bi = d & b8
	eC = *(*int64)(unsafe.Add(a, uint32(c+bi)))
	dA = eC & -9187201950435737472
	if dA != 0 {
		dC = dA
		cY = bi
		goto C
	}
	cX = bi
	b9 = 8
D:
	ca = (cX + b9) & d
	eD = *(*int64)(unsafe.Add(a, uint32(c+ca)))
	dB = eD & -9187201950435737472
	if dB == 0 {
		cX = ca
		b9 = b9 + 8
		goto D
	}
	dC = dB
	cY = ca
C:
	cZ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dC)))>>3) + cY) & d
	dK = int32(*(*int8)(unsafe.Add(a, uint32(c+cZ))))
	if dK < 0 {
		bj = cZ
		goto E
	}
	eE = *(*int64)(unsafe.Add(a, uint32(c)))
	bj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eE&-9187201950435737472))) >> 3)
E:
	if uint32((bj-bi^(B-bi))&d) < 8 {
		goto i
	}
	c0 = c + bj
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	c1 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(c+(bj+-8)&d+8))) = uint8(c1)
	c2 = -12
	cb = c + bj*c2
	bB = cb + c2
	if dL == 255 {
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	dN = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	*(*int32)(unsafe.Add(a, uint32(bB))) = dM
	dO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c3 = cb + -8
	dP = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(c3))) = dO
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c4 = cb + -4
	dR = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(c4))) = dQ
	goto z
l:
	bv = d
	goto m
t:
	i = cl + bV
	if bW == 0 {
		goto G
	}
	base.MemoryFill(m, i, int32(255), bW)
G:
	X = W + -1
	if uint32(W) < 9 {
		goto H
	}
	cm = int32(uint32(W)>>3) * 7
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto J
	}
	dX = *(*int64)(unsafe.Add(a, uint32(bh)))
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cn = bg
	bX = 0
	bY = bh
	cc = (dX ^ -1) & -9187201950435737472
K:
	if cc != 0 {
		b0 = bX
		cs = bY
		bC = cc
		goto L
	}
	co = bX
	cp = bY
M:
	cq = 8
	cr = co + cq
	bZ = cp + cq
	d1 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	c9 = -9187201950435737472
	da = d1 & c9
	if da == c9 {
		co = cr
		cp = bZ
		goto M
	}
	b0 = cr
	cs = bZ
	bC = da ^ -9187201950435737472
L:
	ct = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bC)))>>3) + b0
	cu = bh + (0-ct)*12
	e = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	A = *(*int32)(unsafe.Add(a, uint32(cu+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	*(*int64)(unsafe.Add(a, uint32(b))) = dZ
	cd = (c8 + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto N
	}
	if 1 < uint32(e) {
		goto O
	}
	db = 0
	if e != 1 {
		bD = db
		bE = db
		goto e
	}
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bD = dc
	bE = dc
e:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = bk ^ bD
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = bm ^ bE
	G = (bl<<(uint(Y)%64) | bl&Z<<(uint(aa)%64) | (bl&ab<<(uint(ac)%64) | bl&ad<<(uint(ae)%64)) | (int64(uint64(bk)>>(uint(ae)%64))&ad | int64(uint64(bk)>>(uint(ac)%64))&ab | (int64(uint64(bk)>>(uint(aa)%64))&Z | int64(uint64(bk)>>(uint(Y)%64))))) * (bn ^ -1)
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(G<<(uint(Y)%64)|G&Z<<(uint(aa)%64)|(G&ab<<(uint(ac)%64)|G&ad<<(uint(ae)%64))|(int64(uint64(G)>>(uint(ae)%64))&ad|int64(uint64(G)>>(uint(ac)%64))&ab|(int64(uint64(G)>>(uint(aa)%64))&Z|int64(uint64(G)>>(uint(Y)%64))))^(d6+cd)^(bn<<(uint(Y)%64)|bn&Z<<(uint(aa)%64)|(bn&ab<<(uint(ac)%64)|bn&ad<<(uint(ae)%64))|(int64(uint64(bm)>>(uint(ae)%64))&ad|int64(uint64(bm)>>(uint(ac)%64))&ab|(int64(uint64(bm)>>(uint(aa)%64))&Z|int64(uint64(bm)>>(uint(Y)%64)))))*bl, int64(23))
j:
	bo = T ^ 255
	bF = 56
	bG = 65280
	bH = 40
	bI = 16711680
	bJ = 24
	bK = 4278190080
	bL = 8
	K = (bo<<(uint(bF)%64) | bo&bG<<(uint(bH)%64) | (bo&bI<<(uint(bJ)%64) | bo&bK<<(uint(bL)%64)) | (int64(uint64(T)>>(uint(bL)%64))&bK | int64(uint64(T)>>(uint(bJ)%64))&bI | (int64(uint64(T)>>(uint(bH)%64))&bG | int64(uint64(T)>>(uint(bF)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K<<(uint(bF)%64) | K&bG<<(uint(bH)%64) | (K&bI<<(uint(bJ)%64) | K&bK<<(uint(bL)%64)) | (int64(uint64(K)>>(uint(bL)%64))&bK | int64(uint64(K)>>(uint(bJ)%64))&bI | (int64(uint64(K)>>(uint(bH)%64))&bG | int64(uint64(K)>>(uint(bF)%64)))) ^ bo*3278503208170049880
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = (g<<(uint(aA)%64) | g&aB<<(uint(aC)%64) | (g&aD<<(uint(aE)%64) | g&aF<<(uint(aG)%64)) | (int64(uint64(g)>>(uint(aG)%64))&aF | int64(uint64(g)>>(uint(aE)%64))&aD | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))))) * (q ^ -1)
	cA = base.I32_wrap_i64(base.I64_rotl((q<<(uint(aA)%64)|q&aB<<(uint(aC)%64)|(q&aD<<(uint(aE)%64)|q&aF<<(uint(aG)%64))|(int64(uint64(q)>>(uint(aG)%64))&aF|int64(uint64(q)>>(uint(aE)%64))&aD|(int64(uint64(q)>>(uint(aC)%64))&aB|int64(uint64(q)>>(uint(aA)%64)))))*g^(L<<(uint(aA)%64)|L&aB<<(uint(aC)%64)|(L&aD<<(uint(aE)%64)|L&aF<<(uint(aG)%64))|(int64(uint64(L)>>(uint(aG)%64))&aF|int64(uint64(L)>>(uint(aE)%64))&aD|(int64(uint64(L)>>(uint(aC)%64))&aB|int64(uint64(L)>>(uint(aA)%64))))), g))
	b1 = X & cA
	eg = *(*int64)(unsafe.Add(a, uint32(i+b1)))
	di = eg & -9187201950435737472
	if di != 0 {
		dk = di
		cC = b1
		goto P
	}
	cB = b1
	b2 = 8
Q:
	b3 = (cB + b2) & X
	eh = *(*int64)(unsafe.Add(a, uint32(i+b3)))
	dj = eh & -9187201950435737472
	if dj == 0 {
		cB = b3
		b2 = b2 + 8
		goto Q
	}
	dk = dj
	cC = b3
P:
	cD = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dk)))>>3) + cC) & X
	dH = int32(*(*int8)(unsafe.Add(a, uint32(i+cD))))
	if dH < 0 {
		by = cD
		goto R
	}
	ei = *(*int64)(unsafe.Add(a, uint32(i)))
	by = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ei&-9187201950435737472))) >> 3)
R:
	cE = int32(uint32(cA) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+by))) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(i+(by+-8)&X+8))) = uint8(cE)
	bz = -12
	cF = i + by*bz + bz
	cG = bh + ct*bz + bz
	dI = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = dI
	ej = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = ej
	cH = cn + -1
	if cH != 0 {
		cn = cH
		bX = b0
		bY = cs
		cc = (bC + -1) & bC
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cm - bg
	if d == 0 {
		goto b
	}
	cI = (y*12 + 4) & -8
	if d+cI == -9 {
		goto b
	}
	Fn12726(m, bh-cI)
	a = m.M
	goto b
r:
	dF = m.G0
	z = dF - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 19643026
	dG = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+28)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 12
	Fn11145(m, z+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = 4
	ci = 8
	if uint32(V) < uint32(ch) {
		goto S
	}
	cj = V&ci + ci
T:
	W = cj
	goto s
o:
	V = bu
	goto p
S:
	cj = ch
	goto T
H:
	cm = X
	goto I
N:
	if 16 < uint32(e) {
		goto U
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)))
	d8 = *(*int64)(unsafe.Add(a, uint32(A)))
	j = d7 ^ d8
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(A+e+-8)))
	k = d9 ^ ea
	H = (j<<(uint(af)%64) | j&ag<<(uint(ah)%64) | (j&ai<<(uint(aj)%64) | j&ak<<(uint(al)%64)) | (int64(uint64(j)>>(uint(al)%64))&ak | int64(uint64(j)>>(uint(aj)%64))&ai | (int64(uint64(j)>>(uint(ah)%64))&ag | int64(uint64(j)>>(uint(af)%64))))) * (k ^ -1)
	eb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(H<<(uint(af)%64)|H&ag<<(uint(ah)%64)|(H&ai<<(uint(aj)%64)|H&ak<<(uint(al)%64))|(int64(uint64(H)>>(uint(al)%64))&ak|int64(uint64(H)>>(uint(aj)%64))&ai|(int64(uint64(H)>>(uint(ah)%64))&ag|int64(uint64(H)>>(uint(af)%64))))^(eb+cd)^(k<<(uint(af)%64)|k&ag<<(uint(ah)%64)|(k&ai<<(uint(aj)%64)|k&ak<<(uint(al)%64))|(int64(uint64(k)>>(uint(al)%64))&ak|int64(uint64(k)>>(uint(aj)%64))&ai|(int64(uint64(k)>>(uint(ah)%64))&ag|int64(uint64(k)>>(uint(af)%64)))))*j, int64(23))
	goto j
O:
	cv = A + e
	if !(3 < uint32(e)) {
		d2 = int64(*(*uint8)(unsafe.Add(a, uint32(cv+-1))))
		d3 = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bD = d3
		bE = d2
		goto e
	}
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(cv+-4))))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bD = d5
	bE = d4
	goto e
U:
	dd = *(*int64)(unsafe.Add(a, uint32(b)))
	cw = A + e + -16
	ec = *(*int64)(unsafe.Add(a, uint32(cw)))
	l = dd ^ ec
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	de = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	n = de ^ ed
	I = (l<<(uint(am)%64) | l&an<<(uint(ao)%64) | (l&ap<<(uint(aq)%64) | l&ar<<(uint(as)%64)) | (int64(uint64(l)>>(uint(as)%64))&ar | int64(uint64(l)>>(uint(aq)%64))&ap | (int64(uint64(l)>>(uint(ao)%64))&an | int64(uint64(l)>>(uint(am)%64))))) * (n ^ -1)
	df = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bx = A
	cx = e
	dg = base.I64_rotl(I<<(uint(am)%64)|I&an<<(uint(ao)%64)|(I&ap<<(uint(aq)%64)|I&ar<<(uint(as)%64))|(int64(uint64(I)>>(uint(as)%64))&ar|int64(uint64(I)>>(uint(aq)%64))&ap|(int64(uint64(I)>>(uint(ao)%64))&an|int64(uint64(I)>>(uint(am)%64))))^(df+cd)^(n<<(uint(am)%64)|n&an<<(uint(ao)%64)|(n&ap<<(uint(aq)%64)|n&ar<<(uint(as)%64))|(int64(uint64(n)>>(uint(as)%64))&ar|int64(uint64(n)>>(uint(aq)%64))&ap|(int64(uint64(n)>>(uint(ao)%64))&an|int64(uint64(n)>>(uint(am)%64)))))*l, int64(23))
V:
	ee = *(*int64)(unsafe.Add(a, uint32(bx)))
	o = dd ^ ee
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	ef = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	p = de ^ ef
	J = (o<<(uint(at)%64) | o&au<<(uint(av)%64) | (o&aw<<(uint(ax)%64) | o&ay<<(uint(az)%64)) | (int64(uint64(o)>>(uint(az)%64))&ay | int64(uint64(o)>>(uint(ax)%64))&aw | (int64(uint64(o)>>(uint(av)%64))&au | int64(uint64(o)>>(uint(at)%64))))) * (p ^ -1)
	dh = base.I64_rotl(J<<(uint(at)%64)|J&au<<(uint(av)%64)|(J&aw<<(uint(ax)%64)|J&ay<<(uint(az)%64))|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))&aw|(int64(uint64(J)>>(uint(av)%64))&au|int64(uint64(J)>>(uint(at)%64))))^(dg+df)^(p<<(uint(at)%64)|p&au<<(uint(av)%64)|(p&aw<<(uint(ax)%64)|p&ay<<(uint(az)%64))|(int64(uint64(p)>>(uint(az)%64))&ay|int64(uint64(p)>>(uint(ax)%64))&aw|(int64(uint64(p)>>(uint(av)%64))&au|int64(uint64(p)>>(uint(at)%64)))))*o, int64(23))
	cy = 16
	cz = cx + -16
	if uint32(cy) < uint32(cz) {
		bx = bx + cy
		cx = cz
		dg = dh
		goto V
	}
	T = dh
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv - bg
	goto b
x:
	if y == 0 {
		goto g
	}
	base.MemoryCopy(m, c+8, c, y)
	goto g
c:
	if B != d {
		B = cQ
		goto y
	}
	goto f
F:
	c6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c+(B+-8)&d+8))) = uint8(c6)
	dS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = dS
	eF = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eF
	goto c
i:
	c5 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(c+(B+-8)&d+8))) = uint8(c5)
	goto c
A:
	if 16 < uint32(f) {
		goto W
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)))
	eu = *(*int64)(unsafe.Add(a, uint32(D)))
	r = et ^ eu
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	ev = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(D+f+-8)))
	s = ev ^ ew
	O = (r<<(uint(aO)%64) | r&aP<<(uint(aQ)%64) | (r&aR<<(uint(aS)%64) | r&aT<<(uint(aU)%64)) | (int64(uint64(r)>>(uint(aU)%64))&aT | int64(uint64(r)>>(uint(aS)%64))&aR | (int64(uint64(r)>>(uint(aQ)%64))&aP | int64(uint64(r)>>(uint(aO)%64))))) * (s ^ -1)
	ex = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(O<<(uint(aO)%64)|O&aP<<(uint(aQ)%64)|(O&aR<<(uint(aS)%64)|O&aT<<(uint(aU)%64))|(int64(uint64(O)>>(uint(aU)%64))&aT|int64(uint64(O)>>(uint(aS)%64))&aR|(int64(uint64(O)>>(uint(aQ)%64))&aP|int64(uint64(O)>>(uint(aO)%64))))^(ex+ce)^(s<<(uint(aO)%64)|s&aP<<(uint(aQ)%64)|(s&aR<<(uint(aS)%64)|s&aT<<(uint(aU)%64))|(int64(uint64(s)>>(uint(aU)%64))&aT|int64(uint64(s)>>(uint(aS)%64))&aR|(int64(uint64(s)>>(uint(aQ)%64))&aP|int64(uint64(s)>>(uint(aO)%64)))))*r, int64(23))
	goto h
B:
	cS = D + f
	if !(3 < uint32(f)) {
		eo = int64(*(*uint8)(unsafe.Add(a, uint32(cS+-1))))
		ep = int64(*(*uint16)(unsafe.Add(a, uint32(D))))
		bM = ep
		bN = eo
		goto d
	}
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(cS+-4))))
	er = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	bM = er
	bN = eq
	goto d
W:
	dv = *(*int64)(unsafe.Add(a, uint32(b)))
	cT = D + f + -16
	ey = *(*int64)(unsafe.Add(a, uint32(cT)))
	t = dv ^ ey
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	u = dw ^ ez
	P = (t<<(uint(aV)%64) | t&aW<<(uint(aX)%64) | (t&aY<<(uint(aZ)%64) | t&a0<<(uint(a1)%64)) | (int64(uint64(t)>>(uint(a1)%64))&a0 | int64(uint64(t)>>(uint(aZ)%64))&aY | (int64(uint64(t)>>(uint(aX)%64))&aW | int64(uint64(t)>>(uint(aV)%64))))) * (u ^ -1)
	dx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = D
	cU = f
	dy = base.I64_rotl(P<<(uint(aV)%64)|P&aW<<(uint(aX)%64)|(P&aY<<(uint(aZ)%64)|P&a0<<(uint(a1)%64))|(int64(uint64(P)>>(uint(a1)%64))&a0|int64(uint64(P)>>(uint(aZ)%64))&aY|(int64(uint64(P)>>(uint(aX)%64))&aW|int64(uint64(P)>>(uint(aV)%64))))^(dx+ce)^(u<<(uint(aV)%64)|u&aW<<(uint(aX)%64)|(u&aY<<(uint(aZ)%64)|u&a0<<(uint(a1)%64))|(int64(uint64(u)>>(uint(a1)%64))&a0|int64(uint64(u)>>(uint(aZ)%64))&aY|(int64(uint64(u)>>(uint(aX)%64))&aW|int64(uint64(u)>>(uint(aV)%64)))))*t, int64(23))
X:
	eA = *(*int64)(unsafe.Add(a, uint32(bA)))
	v = dv ^ eA
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eB = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	w = dw ^ eB
	Q = (v<<(uint(a2)%64) | v&a3<<(uint(a4)%64) | (v&a5<<(uint(a6)%64) | v&a7<<(uint(a8)%64)) | (int64(uint64(v)>>(uint(a8)%64))&a7 | int64(uint64(v)>>(uint(a6)%64))&a5 | (int64(uint64(v)>>(uint(a4)%64))&a3 | int64(uint64(v)>>(uint(a2)%64))))) * (w ^ -1)
	dz = base.I64_rotl(Q<<(uint(a2)%64)|Q&a3<<(uint(a4)%64)|(Q&a5<<(uint(a6)%64)|Q&a7<<(uint(a8)%64))|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))&a5|(int64(uint64(Q)>>(uint(a4)%64))&a3|int64(uint64(Q)>>(uint(a2)%64))))^(dy+dx)^(w<<(uint(a2)%64)|w&a3<<(uint(a4)%64)|(w&a5<<(uint(a6)%64)|w&a7<<(uint(a8)%64))|(int64(uint64(w)>>(uint(a8)%64))&a7|int64(uint64(w)>>(uint(a6)%64))&a5|(int64(uint64(w)>>(uint(a4)%64))&a3|int64(uint64(w)>>(uint(a2)%64)))))*v, int64(23))
	cV = 16
	cW = cU + -16
	if uint32(cV) < uint32(cW) {
		bA = bA + cV
		cU = cW
		dy = dz
		goto X
	}
	U = dz
	goto h
	goto i
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bv, b, bw, N, v, bx, p, O, ai, aj, by, ak, al, P, Q, bz int32
	var bA, bB, bC, bD, R, bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, am int32
	var bN, l, x, bO, e, y, z, S, an, ao, bP, T, bQ, bR, d, ap int32
	var h, aq, bS, bT, bU, ar, bV, bW, q, as, at, bX, bY, bZ, b0, au int32
	var b1, i, b2, b3, av, A, b4, b5, b6, b7, s, aw, ax, b8, b9, ca int32
	var cb, B, ay, cc, az, f, cd, t, C, aA, ce, aB, aC, aD, aE, aF int32
	var aG, cf, aH, cg, ch, ci, aI, aJ, D, aK, cj, j, ck, U, E, cl int32
	var cm, cn, u, F, aL, aM, aN, aO, aP, aQ, aR, co, cp, cq, aS, aT int32
	var aU, aV, cr, V, aW, aX, aY, k, cs, W, G, ct, r, X, aZ, a0 int32
	var cu, a1, a2, Y, Z, cv, cw, cx, cy, cz, aa, cA, cB, cC, cD, a3 int32
	var cE, a4, H, cF, a5, a6, cG, c, cH, cI, cJ, a7, cK, g, cL, cM int32
	var ab, ac, cN, ad, cO, cP, cQ, cR, cS, ae, af, cT, ag, cU, cV, cW int32
	var cX, cY, cZ, I, J, a8, a9, ba, bb, bc, bd, be, bf, K, L, bg int32
	var bh, bi, bj, bk, bl, bm, bn, c0, c1, c2, bo, c3, c4, n, c5, ah int32
	var bp, bq, c6, o, c7 int32
	var br, bs, bt, c8, c9, da, db, dc, dd, de, df, dg, dh, bu, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG int64
	_, _ = bL, bS
	bv = m.G0
	b = bv - 240
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw != N {
		R = N
		goto i
	}
	v = 1
	bx = m.G0
	p = bx - 16
	m.G0 = p
	O = v + N
	if uint32(v) <= uint32(O) {
		goto C
	}
	ai = 0
	Fn8633(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = 123
	*(*uint8)(unsafe.Add(a, uint32(bE+R))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bG == 3 {
		goto j
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	switch bH {
	default:
	case 2:
		goto D
	case 3:
		goto j
	}
	bI = 0
	bJ = 2
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(bJ)
	w = Fn12722(m, 112)
	a = m.M
	if w == bI {
		goto E
	}
	bK = 32
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	bL = 0
	bM = 3
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(bM)
	*(*int32)(unsafe.Add(a, _consts[76])) = w
j:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	am = base.I32_wrap_i64(bt)
	bN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.I32_wrap_i64(bs) != bN {
		goto c
	}
	l = b + 52
	x = b + 128
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = b + 88
	y = b + 200
	z = b + 92
	S = am
	an = base.I32_wrap_i64(br)
	ao = bO
k:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bP == -1 {
		goto F
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = T
	bQ = Fn1785(m, S, b+8|4, b+80, b+192, T)
	a = m.M
	if bQ == 0 {
		goto G
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
I:
	bS = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c8
	bT = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bT == 2 {
		au = 20504028
		goto J
	}
	bU = 20504024
	ar = b + 192
	bV = 0
	bW = m.G0
	q = bW - 32
	m.G0 = q
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bV
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	bX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bX
	c9 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c9
	bY = *(*int32)(unsafe.Add(a, _consts[78]))
	if bY != 2 {
		goto K
	}
	Fn4273(m, at)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = as
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b0 == bZ {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = q + 32
	au = 20504028
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	i = Fn2167(m, h, b1)
	a = m.M
	if i != 0 {
		goto L
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	av = b3 + 88
	A = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b2
	if A == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b5 == 2 {
		goto N
	}
	b6 = 0
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b6
	ax = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 239
	b8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b8 != 2 {
		goto O
	}
	Fn4273(m, ax)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aw
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ca == b9 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = s + 16
N:
	cb = *(*int32)(unsafe.Add(a, _consts[52]))
	if b4 == cb {
		goto P
	}
	B = b + 128
	ay = 0
	cc = m.G0
	az = 48
	f = cc - az
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ay)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cd)
	Fn11411(m, f+36, f+47)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dd
	m.G0 = f + az
Q:
	de = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dh
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	dr = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dt
	co = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cq
	du = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = dw
	Fn9002(m, l0, b+192)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq
	if bq != 0 {
		goto f
	}
	Fn2144(m, ah)
	a = m.M
f:
	m.G0 = b + 240
	return
R:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bD
	goto i
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = 8
	al = aj << 1
	if uint32(O) < uint32(al) {
		goto S
	}
	P = O
T:
	if uint32(P) < uint32(ak) {
		goto U
	}
	Q = P
V:
	Fn8635(m, p+4, aj, by, Q, v, v)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bz != 1 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	P = al
	goto T
U:
	Q = ak
	goto V
W:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bC
	m.G0 = p + 16
	goto R
D:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = m.G0
	o = c6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19590536
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c4 = m.G0
	n = c4 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19590479
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto p
	}
	Fn2144(m, j)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if c2 == c3 {
		S = bo
		an = c1
		ao = c0
		goto k
	}
	goto c
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a3
	L = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a4
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	Fn2144(m, L)
	a = m.M
g:
	if K == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto a
	}
	Fn2144(m, K)
	a = m.M
	goto a
b:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto r
	}
	Fn2144(m, j)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cC != 1 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = cE
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = cD
	H = b + 192
	cF = *(*int32)(unsafe.Add(a, _consts[76]))
	a5 = 8
	a6 = cF + a5
	cG = m.G0
	c = cG - 80
	m.G0 = c
	Fn9148(m, c+a5, a6, b+36, l2)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != 1 {
		goto aa
	}
	dB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dB
	Fn9002(m, H, c+48)
	a = m.M
s:
	m.G0 = c + 80
	cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cY == -1 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	I = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a3
	J = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a4
	if J == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2144(m, J)
	a = m.M
h:
	if I == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto b
	}
	Fn2144(m, I)
	a = m.M
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn8831(m, b+40)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	if aX != 0 {
		goto t
	}
	Fn2144(m, V)
	a = m.M
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY&1 != 0 {
		goto X
	}
	if aY&65280 == 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cs != W {
		aa = W
		goto v
	}
	G = 1
	ct = m.G0
	r = ct - 16
	m.G0 = r
	X = G + W
	if uint32(G) <= uint32(X) {
		goto ab
	}
	aZ = 0
	Fn8633(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8670(m, bU, q+8)
	a = m.M
	goto l
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	Fn2144(m, h)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Fn8830(m, b+192, b+36, l2)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cr != 1 {
		goto Z
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	Fn9002(m, l0, b+80)
	a = m.M
	goto b
L:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if i == ce {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto y
	}
	Fn2144(m, i)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto z
	}
	Fn2144(m, h)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cf == cg {
		S = aH
		goto k
	}
	goto c
M:
	t = b + 128
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto ae
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11406(m, s+4)
	a = m.M
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
	goto Q
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+87)))
	if ci&16 != 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
af:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = Fn2167(m, cj, d)
	a = m.M
	if j != 0 {
		goto ac
	}
	ck = m.G0
	U = ck - 16
	m.G0 = U
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		bu = 0
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cm = *(*int32)(unsafe.Add(a, _consts[51]))
	if cm == 2 {
		goto ak
	}
	Fn8564(m, U+15)
	a = m.M
ak:
	cn = *(*int32)(unsafe.Add(a, _consts[52]))
	if cl == cn {
		goto al
	}
	Fn8565(m, b+200, E)
	a = m.M
	bu = 1
aj:
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bu
	m.G0 = U + 16
	di = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if di != 1 {
		goto am
	}
	dj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
an:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e))) = dq
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aK)
	goto B
al:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	u = b + 160
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto ao
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aL)
	goto ap
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa + 1
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = 125
	*(*uint8)(unsafe.Add(a, uint32(cA+aa))) = uint8(cB)
	goto u
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = cz
	goto v
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(X) < uint32(a2) {
		goto ar
	}
	Y = X
as:
	if uint32(Y) < uint32(a1) {
		goto at
	}
	Z = Y
au:
	Fn8635(m, r+4, a0, cu, Z, G, G)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cv != 1 {
		goto av
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Y = a2
	goto as
at:
	Z = a1
	goto au
av:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cy
	m.G0 = r + 16
	goto aq
aw:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI == 1 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cL == 1 {
		goto ax
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cM != ab {
		ad = ab
		goto ay
	}
	ac = 1
	Fn8631(m, g, ab, ac, ac, ac)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = cN
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad + 1
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = 44
	*(*uint8)(unsafe.Add(a, uint32(cO+ad))) = uint8(cP)
ax:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cQ)
	Fn9052(m, c+8, g, a7, cJ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cR != -1 {
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cS != ae {
		ag = ae
		goto aA
	}
	af = 1
	Fn8631(m, g, ae, af, af, af)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = cT
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag + 1
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = 58
	*(*uint8)(unsafe.Add(a, uint32(cU+ag))) = uint8(cV)
	Fn8996(m, c+8, a6, b+160, g, l2)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW == -1 {
		goto aB
	}
az:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cX
	dF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = dF
aC:
	if 4294967293 < uint32(cK+-1) {
		goto s
	}
	Fn12725(m, a7)
	a = m.M
	goto s
aB:
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	goto aC
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bv, b, bw, N, v, bx, p, O, ai, aj, by, ak, al, P, Q, bz int32
	var bA, bB, bC, bD, R, bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, am int32
	var bN, l, x, bO, e, y, z, S, an, ao, bP, T, bQ, bR, d, ap int32
	var h, aq, bS, bT, bU, ar, bV, bW, q, as, at, bX, bY, bZ, b0, au int32
	var b1, i, b2, b3, av, A, b4, b5, b6, b7, s, aw, ax, b8, b9, ca int32
	var cb, B, ay, cc, az, f, cd, t, C, aA, ce, aB, aC, aD, aE, aF int32
	var aG, cf, aH, cg, ch, ci, aI, aJ, D, aK, cj, j, ck, U, E, cl int32
	var cm, cn, u, F, aL, aM, aN, aO, aP, aQ, aR, co, cp, cq, aS, aT int32
	var aU, aV, cr, V, aW, aX, aY, k, cs, W, G, ct, r, X, aZ, a0 int32
	var cu, a1, a2, Y, Z, cv, cw, cx, cy, cz, aa, cA, cB, cC, cD, a3 int32
	var cE, a4, H, cF, a5, a6, cG, c, cH, cI, cJ, a7, cK, g, cL, cM int32
	var ab, ac, cN, ad, cO, cP, cQ, cR, cS, ae, af, cT, ag, cU, cV, cW int32
	var cX, cY, cZ, I, J, a8, a9, ba, bb, bc, bd, be, bf, K, L, bg int32
	var bh, bi, bj, bk, bl, bm, bn, c0, c1, c2, bo, c3, c4, n, c5, ah int32
	var bp, bq, c6, o, c7 int32
	var br, bs, bt, c8, c9, da, db, dc, dd, de, df, dg, dh, bu, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG int64
	_, _ = bL, bS
	bv = m.G0
	b = bv - 240
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw != N {
		R = N
		goto i
	}
	v = 1
	bx = m.G0
	p = bx - 16
	m.G0 = p
	O = v + N
	if uint32(v) <= uint32(O) {
		goto C
	}
	ai = 0
	Fn8633(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = 123
	*(*uint8)(unsafe.Add(a, uint32(bE+R))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bG == 3 {
		goto j
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	switch bH {
	default:
	case 2:
		goto D
	case 3:
		goto j
	}
	bI = 0
	bJ = 2
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(bJ)
	w = Fn12722(m, 112)
	a = m.M
	if w == bI {
		goto E
	}
	bK = 32
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	bL = 0
	bM = 3
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(bM)
	*(*int32)(unsafe.Add(a, _consts[76])) = w
j:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	am = base.I32_wrap_i64(bt)
	bN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.I32_wrap_i64(bs) != bN {
		goto c
	}
	l = b + 52
	x = b + 128
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = b + 88
	y = b + 200
	z = b + 92
	S = am
	an = base.I32_wrap_i64(br)
	ao = bO
k:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bP == -1 {
		goto F
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = T
	bQ = Fn1785(m, S, b+8|4, b+80, b+192, T)
	a = m.M
	if bQ == 0 {
		goto G
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
I:
	bS = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c8
	bT = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bT == 2 {
		au = 20504028
		goto J
	}
	bU = 20504024
	ar = b + 192
	bV = 0
	bW = m.G0
	q = bW - 32
	m.G0 = q
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bV
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	bX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bX
	c9 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c9
	bY = *(*int32)(unsafe.Add(a, _consts[78]))
	if bY != 2 {
		goto K
	}
	Fn4273(m, at)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = as
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b0 == bZ {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = q + 32
	au = 20504028
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	i = Fn2167(m, h, b1)
	a = m.M
	if i != 0 {
		goto L
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	av = b3 + 88
	A = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b2
	if A == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b5 == 2 {
		goto N
	}
	b6 = 0
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b6
	ax = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 239
	b8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b8 != 2 {
		goto O
	}
	Fn4273(m, ax)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aw
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ca == b9 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = s + 16
N:
	cb = *(*int32)(unsafe.Add(a, _consts[52]))
	if b4 == cb {
		goto P
	}
	B = b + 128
	ay = 0
	cc = m.G0
	az = 48
	f = cc - az
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ay)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cd)
	Fn11411(m, f+36, f+47)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dd
	m.G0 = f + az
Q:
	de = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dh
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	dr = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dt
	co = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cq
	du = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = dw
	Fn9002(m, l0, b+192)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq
	if bq != 0 {
		goto f
	}
	Fn2144(m, ah)
	a = m.M
f:
	m.G0 = b + 240
	return
R:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bD
	goto i
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = 8
	al = aj << 1
	if uint32(O) < uint32(al) {
		goto S
	}
	P = O
T:
	if uint32(P) < uint32(ak) {
		goto U
	}
	Q = P
V:
	Fn8635(m, p+4, aj, by, Q, v, v)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bz != 1 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	P = al
	goto T
U:
	Q = ak
	goto V
W:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bC
	m.G0 = p + 16
	goto R
D:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = m.G0
	o = c6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19590536
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c4 = m.G0
	n = c4 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19590479
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto p
	}
	Fn2144(m, j)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if c2 == c3 {
		S = bo
		an = c1
		ao = c0
		goto k
	}
	goto c
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a3
	L = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a4
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	Fn2144(m, L)
	a = m.M
g:
	if K == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto a
	}
	Fn2144(m, K)
	a = m.M
	goto a
b:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto r
	}
	Fn2144(m, j)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cC != 1 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = cE
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = cD
	H = b + 192
	cF = *(*int32)(unsafe.Add(a, _consts[76]))
	a5 = 8
	a6 = cF + a5
	cG = m.G0
	c = cG - 80
	m.G0 = c
	Fn9148(m, c+a5, a6, b+36, l2)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != 1 {
		goto aa
	}
	dB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dB
	Fn9002(m, H, c+48)
	a = m.M
s:
	m.G0 = c + 80
	cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cY == -1 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	I = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a3
	J = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a4
	if J == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2144(m, J)
	a = m.M
h:
	if I == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto b
	}
	Fn2144(m, I)
	a = m.M
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn8831(m, b+40)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	if aX != 0 {
		goto t
	}
	Fn2144(m, V)
	a = m.M
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY&1 != 0 {
		goto X
	}
	if aY&65280 == 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cs != W {
		aa = W
		goto v
	}
	G = 1
	ct = m.G0
	r = ct - 16
	m.G0 = r
	X = G + W
	if uint32(G) <= uint32(X) {
		goto ab
	}
	aZ = 0
	Fn8633(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8670(m, bU, q+8)
	a = m.M
	goto l
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	Fn2144(m, h)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Fn8830(m, b+192, b+36, l2)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cr != 1 {
		goto Z
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	Fn9002(m, l0, b+80)
	a = m.M
	goto b
L:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if i == ce {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto y
	}
	Fn2144(m, i)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto z
	}
	Fn2144(m, h)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cf == cg {
		S = aH
		goto k
	}
	goto c
M:
	t = b + 128
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto ae
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11406(m, s+4)
	a = m.M
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
	goto Q
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+87)))
	if ci&16 != 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
af:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = Fn2167(m, cj, d)
	a = m.M
	if j != 0 {
		goto ac
	}
	ck = m.G0
	U = ck - 16
	m.G0 = U
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		bu = 0
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cm = *(*int32)(unsafe.Add(a, _consts[51]))
	if cm == 2 {
		goto ak
	}
	Fn8564(m, U+15)
	a = m.M
ak:
	cn = *(*int32)(unsafe.Add(a, _consts[52]))
	if cl == cn {
		goto al
	}
	Fn8565(m, b+200, E)
	a = m.M
	bu = 1
aj:
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bu
	m.G0 = U + 16
	di = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if di != 1 {
		goto am
	}
	dj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
an:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e))) = dq
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aK)
	goto B
al:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	u = b + 160
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto ao
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aL)
	goto ap
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa + 1
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = 125
	*(*uint8)(unsafe.Add(a, uint32(cA+aa))) = uint8(cB)
	goto u
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = cz
	goto v
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(X) < uint32(a2) {
		goto ar
	}
	Y = X
as:
	if uint32(Y) < uint32(a1) {
		goto at
	}
	Z = Y
au:
	Fn8635(m, r+4, a0, cu, Z, G, G)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cv != 1 {
		goto av
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Y = a2
	goto as
at:
	Z = a1
	goto au
av:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cy
	m.G0 = r + 16
	goto aq
aw:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI == 1 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cL == 1 {
		goto ax
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cM != ab {
		ad = ab
		goto ay
	}
	ac = 1
	Fn8631(m, g, ab, ac, ac, ac)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = cN
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad + 1
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = 44
	*(*uint8)(unsafe.Add(a, uint32(cO+ad))) = uint8(cP)
ax:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cQ)
	Fn9023(m, c+8, g, a7, cJ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cR != -1 {
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cS != ae {
		ag = ae
		goto aA
	}
	af = 1
	Fn8631(m, g, ae, af, af, af)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = cT
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag + 1
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = 58
	*(*uint8)(unsafe.Add(a, uint32(cU+ag))) = uint8(cV)
	Fn8994(m, c+8, a6, b+160, g, l2)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW == -1 {
		goto aB
	}
az:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cX
	dF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = dF
aC:
	if 4294967293 < uint32(cK+-1) {
		goto s
	}
	Fn12725(m, a7)
	a = m.M
	goto s
aB:
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	goto aC
}
func Fn9687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cd, b, aj, ce, cf, cg, ch, T, ak, aG, ci, aH, aI, aJ, aK, aL int32
	var aM, cj, al, am, aN, aO, aP, ck, aQ, N, x, cl, cm, aR, U, cn int32
	var co, cp, cq, y, aS, aT, cr, cs, ct, cu, V, aU, cv, aV, d, cw int32
	var cx, an, z, W, aW, aX, aY, cy, cz, cA, aZ, cB, cC, cD, A, a0 int32
	var a1, cE, cF, cG, cH, ao, cI, cJ, cK, cL, a2, cM, c, ap, a3, a4 int32
	var a5, k, a6, aq, ar, a7, a8, a9, ba, cN, e, as, bb, bc, B, cO int32
	var bd, p, cP, X, at, q, cQ, Y, au, be, Z, bf, cR, av, cS, cT int32
	var bg, C, cU, cV, bh, bi, r, h, cW, cX, i, cY, cZ, c0, c1, c2 int32
	var c3, O, c4, c5, bj, bk, P, c6, c7, c8, c9, da, j, db, dc, bl int32
	var bm, D, aw, ax, bn, bo, dd, de, df, bp, dg, dh, s, bq, br, di int32
	var dj, dk, dl, bs, ay, az, dm, dn, do, bt, bu, dp, Q, dq, dr, ds int32
	var bv, aa, dt, du, dv, dw, E, bw, bx, dx, dy, dz, dA, by, dB, bz int32
	var f, dC, F, ab, bA, bB, bC, dD, dE, dF, l, n, o, bD, bE, bF int32
	var bG, dG, dH, bH, bI, dI, G, dJ, aA, bJ, bK, dK, aB, bL, dL, dM int32
	var aC, bM, dN, g, dO, dP, dQ, dR, dS, dT, dU, dV, dW, H, aD, bN int32
	var ac, bO, dX, ad, ae, dY, dZ, bP, I, bQ, bR, bS, bT, aE, bU, d0 int32
	var bV, d1, t, bW, bX, d2, af, ag, d3, d4, bY, J, bZ, b0, b1, b2 int32
	var aF, b3, d5, b4, d6, R, u, v, w, b5, b6, b7, b8, S, K, ah int32
	var d7, d8, b9, ai, ca, cb, d9, L, ea, eb, cc, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	_, _, _, _, _, _, _ = ci, dd, dq, dO, dR, dU, ec
	cd = m.G0
	b = cd - 192
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, _consts[48]))
	if aj <= -1 {
		goto D
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aj + 1
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cf == ce {
		goto E
	}
	cg = 0
	ch = m.G0
	T = ch - 16
	m.G0 = T
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ak == 1 {
		goto F
	}
	aG = ak
G:
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(aG)
	if ak != 1 {
		goto f
	}
	ci = 0
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	aI = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(T)+15)) = uint8(aH)
	if aH == aI {
		goto H
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[80]))
	if aK == aJ {
		goto I
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[81]))
	cj = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[80])) = aL
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aL)
	al = aJ
J:
	am = *(*int32)(unsafe.Add(a, uint32(aM+al)))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = aO
	if aO != 0 {
		goto h
	}
	Fn2144(m, am)
	a = m.M
h:
	aP = al + 4
	if aK<<2 != aP {
		al = aP
		goto J
	}
	if cj == 0 {
		goto f
	}
	Fn12725(m, aM)
	a = m.M
f:
	m.G0 = T + 16
E:
	aQ = 0
	N = Fn3050(m, 19594197, 19, 1, aQ, aQ)
	a = m.M
	if N == 0 {
		goto K
	}
	x = Fn2167(m, l0, N)
	a = m.M
	if x != 0 {
		goto i
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cm + 88
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl
	if U == 0 {
		goto L
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	co = *(*int32)(unsafe.Add(a, _consts[51]))
	if co == 2 {
		goto M
	}
	cp = 0
	cq = m.G0
	y = cq - 16
	m.G0 = y
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cp
	aT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 191
	cr = *(*int32)(unsafe.Add(a, _consts[51]))
	if cr != 2 {
		goto N
	}
	Fn4273(m, aT)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aS
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ct == cs {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = y + 16
M:
	cu = *(*int32)(unsafe.Add(a, _consts[52]))
	if cn == cu {
		goto O
	}
	V = b + 152
	aU = 0
	cv = m.G0
	aV = 48
	d = cv - aV
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aU)
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cw)
	Fn11411(m, d+36, d+47)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = eh
	m.G0 = d + aV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = el
i:
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aY
	if aY != 0 {
		goto k
	}
	Fn2144(m, N)
	a = m.M
k:
	if x != 0 {
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = cz
	K = cy
	ah = cA
g:
	if ah != 1 {
		goto Q
	}
	if S != 0 {
		goto R
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = d8 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = K
	if ai == d7 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto c
	}
	Fn2144(m, ai)
	a = m.M
c:
	cc = 0
S:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ed + -1
	m.G0 = b + 192
	return cc
O:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = b + 80
	W = Fn12722(m, 8)
	a = m.M
	if W != 0 {
		goto T
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cx = m.G0
	an = cx - 16
	m.G0 = an
	if aj != -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, an+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = cg
	goto G
I:
	ck = 0
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(ck)
	goto f
H:
	Fn10203(m, T+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, y+4)
	a = m.M
	goto j
U:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(W))) = 19765396
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aW)
	goto V
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
W:
	cB = *(*int32)(unsafe.Add(a, _consts[83]))
	if cB == 2 {
		goto X
	}
	cC = 0
	cD = m.G0
	A = cD - 16
	m.G0 = A
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cC
	a1 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b + 191
	cE = *(*int32)(unsafe.Add(a, _consts[83]))
	if cE != 2 {
		goto Y
	}
	Fn4273(m, a1)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a0
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cG == cF {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = A + 16
X:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	ao = 1
	Fn9405(m, b+144, l0+36, cH, ao, ao)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cI != ao {
		goto Z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = cK
	v = cJ
	w = cL
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	if b6 != 0 {
		goto m
	}
	Fn2144(m, l0)
	a = m.M
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		S = u
		K = v
		ah = w
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		S = u
		K = v
		ah = w
		goto g
	}
	Fn2144(m, x)
	a = m.M
	S = u
	K = v
	ah = w
	goto g
Y:
	Fn9370(m, A+4)
	a = m.M
	goto l
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		a4 = ap
		goto aa
	}
	a3 = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	a4 = a3
aa:
	if a2 == 0 {
		aB = a4
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = b + 152
	a6 = 0
	aq = a6
	ar = a6
	a7 = -1
ab:
	a8 = a7 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a5) < uint32(a9) {
		goto ac
	}
	ba = a9
ad:
	if uint32(ba) <= uint32(a8) {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(cN+aq)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		bc = as
		goto ae
	}
	bb = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	bc = bb
ae:
	B = cM + ar
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if cO != -2147483588 {
		aA = bc
		goto p
	}
	bd = 1
	p = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if p == 0 {
		at = bd
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B+8)))
	X = Fn12723(m, p)
	a = m.M
	if X == 0 {
		goto af
	}
	if p == 0 {
		at = X
		goto q
	}
	base.MemoryCopy(m, X, cP, p)
	at = X
q:
	q = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if q == 0 {
		au = bd
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B+20)))
	Y = Fn12723(m, q)
	a = m.M
	if Y == 0 {
		goto ag
	}
	if q == 0 {
		au = Y
		goto r
	}
	base.MemoryCopy(m, Y, cQ, q)
	au = Y
r:
	be = B + 28
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if Z != 0 {
		goto ah
	}
	av = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if cS == 3 {
		bh = 20514864
		goto ai
	}
	cT = m.G0
	bg = 16
	C = cT - bg
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	Fn8573(m, b+144, 20514824, 4603, 19580037, 19, C+4)
	a = m.M
	m.G0 = C + bg
	cU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cU != 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bh = cV
ai:
	bi = 8
	r = b + bi
	h = b + 52
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	cX = m.G0
	i = cX - 48
	m.G0 = i
	cY = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn8599(m, i+bi, cY, cW)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cZ != 1 {
		goto ak
	}
	em = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c0 == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12725(m, c1)
	a = m.M
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c2 == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn12725(m, c3)
	a = m.M
am:
	O = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if O == 0 {
		goto a
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c4 < c5 {
		goto an
	}
	Fn8601(m, O)
	a = m.M
a:
	m.G0 = i + 48
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c7 == 0 {
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	da = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = c9
	n = c8
	o = da
e:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[48]))
	if dG < dH {
		goto ap
	}
	Fn8601(m, c)
	a = m.M
	u = l
	v = n
	w = o
	goto d
n:
	if 1073741823 < aB {
		goto v
	}
	bL = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM + 1
aq:
	dN = m.G0
	g = dN - 16
	m.G0 = g
	switch dM & 255 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	}
	dO = 0
	eD = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eD
	dP = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 15
	if dP == 2 {
		H = 20510692
		goto b
	}
	dQ = Fn8648(m, 20510688, g)
	a = m.M
	H = dQ
b:
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	m.G0 = g + 16
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN + 1
at:
	if dL&1 != 0 {
		goto au
	}
	ac = 20150632
av:
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
aw:
	dX = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	if ae == dX {
		goto ax
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38]))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88]))) = dZ + -1
	Fn2197(m, ae)
	a = m.M
	I = ae
ay:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	base.MemoryFill(m, I+16, int32(0), int32(16))
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+3836)))
	bS = bR + 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aE = I + -8
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = I + -4
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT | d0&3
	bV = bQ + 3824
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = aE
	t = I
az:
	if t == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aC
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	if bX != 0 {
		goto w
	}
	Fn2144(m, l0)
	a = m.M
w:
	d2 = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[89])))
	if ag == d2 {
		goto aB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[89]))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90]))) = d4 + -1
	Fn2197(m, ag)
	a = m.M
	J = ag
aC:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	base.MemoryFill(m, J+16, int32(0), int32(8))
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+3836)))
	b1 = b0 + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aF = J + -8
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF
	b3 = J + -4
	d5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 | d5&3
	b4 = bZ + 3824
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1))) = aF
	R = J
aD:
	if R == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = x
	cc = R
	goto S
o:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = dK
	goto n
ac:
	ba = a5
	goto ad
p:
	if 1073741823 < aA {
		goto x
	}
	bJ = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	bK = ar + 56
	if a2*56 != bK {
		aq = aq + 4
		ar = bK
		a7 = a8
		goto ab
	}
	goto o
aF:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	av = cR
	goto s
ag:
	Fn8571(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8571(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bf < 1073741824 {
		goto aF
	}
	av = Z
	goto s
aG:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = dJ
	goto p
aH:
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dI = m.G0
	G = dI - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(G))) = 19580037
	Fn11408(m, b+152)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(G)
	Fn8594(m, 16963262, G+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = c6
	eq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+52)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+44)) = er
	es = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(P)+36)) = es
	goto a
an:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto a
	}
	Fn2144(m, O)
	a = m.M
	goto a
ao:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+87)))
	if dc&32 != 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = bl + 1
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
aL:
	D = Fn12723(m, 8)
	a = m.M
	if D == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	aw = 1
	ax = 19765972
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		l = D
		n = ax
		o = aw
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		l = D
		n = ax
		o = aw
		goto e
	}
	Fn2144(m, j)
	a = m.M
	l = D
	n = ax
	o = aw
	goto e
aJ:
	dd = 0
	et = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = et
	de = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 191
	if de == 2 {
		bs = 20506084
		goto aM
	}
	df = 20506080
	bp = b + 144
	dg = 0
	dh = m.G0
	s = dh - 32
	m.G0 = s
	bq = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dg
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bq
	di = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = di
	eu = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = eu
	dj = *(*int32)(unsafe.Add(a, _consts[93]))
	if dj != 2 {
		goto aN
	}
	Fn4273(m, br)
	a = m.M
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bq
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dl == dk {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = s + 32
	bs = 20506084
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if dm&32 != 0 {
		goto aO
	}
	if az == 20193232 {
		goto aP
	}
	dn = Fn2627(m, az, 20193232)
	a = m.M
	if dn == 0 {
		goto aQ
	}
aP:
	do = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, do, 16792923)
	a = m.M
	Q = -1
z:
	dq = base.B2i32(-1 < Q)
	if -1 < Q {
		goto A
	}
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = ds + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr
	if aa == 0 {
		goto aR
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	du = *(*int32)(unsafe.Add(a, _consts[51]))
	if du == 2 {
		goto aS
	}
	dv = 0
	dw = m.G0
	E = dw - 16
	m.G0 = E
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dv
	bx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 191
	dx = *(*int32)(unsafe.Add(a, _consts[51]))
	if dx != 2 {
		goto aT
	}
	Fn4273(m, bx)
	a = m.M
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bw
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dz == dy {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = E + 16
aS:
	dA = *(*int32)(unsafe.Add(a, _consts[52]))
	if dt == dA {
		goto aH
	}
	by = 0
	dB = m.G0
	bz = 48
	f = dB - bz
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(by)
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dC)
	Fn11411(m, f+36, f+47)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ey
	m.G0 = f + bz
	ez = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
A:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto C
	}
	Fn2144(m, j)
	a = m.M
C:
	if -1 < Q {
		goto aG
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	l = dE
	n = dD
	o = dF
	goto e
aN:
	Fn8670(m, df, s+8)
	a = m.M
	goto y
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bu + 1
aV:
	dp = Fn1792(m, e, ay, j)
	a = m.M
	Q = dp
	goto z
aQ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto z
aR:
	F = b + 112
	ab = Fn12722(m, 8)
	a = m.M
	if ab != 0 {
		goto aW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn11406(m, E+4)
	a = m.M
	goto B
aW:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ab))) = 19765396
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bA)
	goto A
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		u = l
		v = n
		w = o
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		u = l
		v = n
		w = o
		goto d
	}
	Fn2144(m, c)
	a = m.M
	u = l
	v = n
	w = o
	goto d
as:
	dU = 0
	eF = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eF
	dV = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 15
	if dV == 2 {
		H = 20510676
		goto b
	}
	dW = Fn8648(m, 20510672, g)
	a = m.M
	H = dW
	goto b
ar:
	dR = 0
	eE = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eE
	dS = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 15
	if dS == 2 {
		H = 20510660
		goto b
	}
	dT = Fn8648(m, 20510656, g)
	a = m.M
	H = dT
	goto b
au:
	ac = 20150616
	goto av
aE:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	t = 0
	goto az
ax:
	bP = Fn4222(m, 20216096, 4)
	a = m.M
	if bP != 0 {
		I = bP
		goto ay
	}
	goto aX
aY:
	R = 0
	goto aD
aB:
	bY = Fn4222(m, 20216096, 2)
	a = m.M
	if bY != 0 {
		J = bY
		goto aC
	}
	goto aY
R:
	ea = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(K+12)))
	Fn8567(m, S, ea, eb)
	a = m.M
	goto c
Q:
	d9 = m.G0
	L = d9 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(L))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(L)
	Fn8594(m, 16780778, L+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bT, bU, b, bV, bW, ay, bX, bY, j, az, aA, bZ, b0, b1, b2, as int32
	var h, s, aB, b3, d, b4, aC, V, b5, b6, b7, W, t, N, b8, u int32
	var b9, X, ca, cb, cc, aD, cd, ce, k, aE, aF, cf, cg, ch, ci, aG int32
	var O, at, cj, l, au, ck, cl, cm, aH, aI, v, cn, aJ, aK, co, aL int32
	var cp, aM, aN, cq, aO, aP, aQ, cr, P, aR, aS, aT, Y, Z, aa, n int32
	var cs, aU, aV, ct, cu, aW, ab, cv, cw, cx, cy, w, aX, aY, cz, cA int32
	var cB, cC, ac, aZ, cD, a0, c, cE, x, ad, a1, ae, a2, af, a3, a4 int32
	var o, cF, cG, cH, a5, cI, cJ, p, a6, a7, cK, cL, cM, cN, av, i int32
	var a8, cO, e, cP, a9, ag, cQ, cR, cS, ah, y, Q, cT, z, cU, cV int32
	var cW, ba, cX, cY, q, bb, bc, cZ, c0, c1, c2, bd, c3, c4, be, A int32
	var c5, c6, B, c7, c8, bf, c9, da, C, bg, ai, db, dc, dd, aj, bh int32
	var de, D, df, dg, E, dh, di, bi, dj, dk, F, bj, ak, dl, dm, dn int32
	var al, bk, do, dp, dq, G, dr, ds, aw, ax, bl, dt, bm, f, du, dv int32
	var bn, H, bo, am, bp, bq, br, R, I, r, dw, dx, J, dy, dz, bs int32
	var dA, dB, K, bt, an, dC, dD, dE, ao, bu, dF, g, dG, dH, bv, L int32
	var bw, ap, bx, by, bz, bA, bB, S, bC, bD, aq, bE, bF, ar, dI, bG int32
	var bH, bI, bJ, bK, bL, bM, T, bN, bO, U, bP, bQ, bR int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var bS int64
	_, _, _, _, _, _, _, _, _ = bT, ca, cq, cF, cU, c5, df, dp, dw
	bT = 0
	bU = m.G0
	b = bU - 256
	m.G0 = b
	dJ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dJ
	bV = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if bV == 2 {
		as = 20509300
		goto A
	}
	bW = 20509296
	ay = b + 64
	bX = 0
	bY = m.G0
	j = bY - 32
	m.G0 = j
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bX
	aA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = az
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bZ
	dK = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dK
	b0 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b0 != 2 {
		goto B
	}
	Fn4273(m, aA)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = az
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b2 == b1 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = j + 32
	as = 20509300
A:
	h = b + 104
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = 0
	b3 = m.G0
	d = b3 - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = Fn1799(m, s, b4, d+8)
	a = m.M
	if aC < aB {
		goto C
	}
	if aC != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(d+4)
	Fn9433(m, b+112, 16780778, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
b:
	m.G0 = d + 64
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 1 {
		goto E
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 256
	return
B:
	Fn8670(m, bW, j+8)
	a = m.M
	goto p
F:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N < 1073741824 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	goto b
C:
	V = Fn4125(m)
	a = m.M
	if V == 0 {
		goto H
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b6 == 2 {
		goto I
	}
	Fn8564(m, d+63)
	a = m.M
I:
	b7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b5 == b7 {
		goto F
	}
	Fn8565(m, d+24, V)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	W = d + 24
	dL = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dO
	goto b
H:
	Fn8566(m, d+24)
	a = m.M
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	if N == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
E:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9804(m, b+104, b+8, l2, l3)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 != 1 {
		goto K
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto c
	}
L:
	Fn2144(m, u)
	a = m.M
	goto c
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	ca = 0
	dX = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dX
	cb = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	if cb == 2 {
		aG = 20509412
		goto M
	}
	cc = 20509408
	aD = b + 104
	cd = 0
	ce = m.G0
	k = ce - 32
	m.G0 = k
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cd
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	cf = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cf
	dY = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dY
	cg = *(*int32)(unsafe.Add(a, _consts[101]))
	if cg != 2 {
		goto N
	}
	Fn4273(m, aF)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aE
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ci == ch {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = k + 32
	aG = 20509412
M:
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	at = b + 104
	cj = m.G0
	l = cj - 16
	m.G0 = l
	au = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if au == 20193232 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if ck&536870912 != 0 {
		goto h
	}
	cl = Fn2627(m, au, 20193232)
	a = m.M
	if cl != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	aa = -1
s:
	m.G0 = l + 16
	if aa < 0 {
		goto O
	}
	if aa == 0 {
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	Fn9804(m, b+104, b+64, l2, l3)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs == 0 {
		goto Q
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
a:
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bO + -1
	if bO != 1 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, U+8)
	a = m.M
	if U == -1 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bP + -1
	if bP != 1 {
		goto t
	}
	Fn12725(m, U)
	a = m.M
t:
	goto q
N:
	Fn8670(m, cc, k+8)
	a = m.M
	goto r
f:
	cF = 0
	eb = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = eb
	cG = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if cG == 2 {
		av = 20509316
		goto R
	}
	cH = 20509312
	a5 = b + 64
	cI = 0
	cJ = m.G0
	p = cJ - 32
	m.G0 = p
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cI
	a7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a6
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ec
	cL = *(*int32)(unsafe.Add(a, _consts[103]))
	if cL != 2 {
		goto S
	}
	Fn4273(m, a7)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a6
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cN == cM {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = p + 32
	av = 20509316
R:
	i = b + 104
	a8 = 0
	cO = m.G0
	e = cO - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = Fn1799(m, s, cP, e+8)
	a = m.M
	if a9 < a8 {
		goto T
	}
	if a9 != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(e+4)
	Fn9433(m, b+112, 16780778, e+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
d:
	m.G0 = e + 64
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cT == 0 {
		goto V
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	if o == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bM + -1
	if bM != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn9752(m, T+8)
	a = m.M
	if T == -1 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bN + -1
	if bN != 1 {
		goto v
	}
	Fn12725(m, T)
	a = m.M
v:
	goto a
W:
	Fn8570(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		o = af
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		o = af
		goto f
	}
	Fn2144(m, n)
	a = m.M
	o = af
	goto f
P:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	o = a2
	goto f
O:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cu + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct
	if ab == 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cw = *(*int32)(unsafe.Add(a, _consts[51]))
	if cw == 2 {
		goto Y
	}
	cx = 0
	cy = m.G0
	w = cy - 16
	m.G0 = w
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cx
	aY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 255
	cz = *(*int32)(unsafe.Add(a, _consts[51]))
	if cz != 2 {
		goto Z
	}
	Fn4273(m, aY)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aX
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cB == cA {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = w + 16
Y:
	cC = *(*int32)(unsafe.Add(a, _consts[52]))
	if cv == cC {
		goto W
	}
	ac = b + 216
	aZ = 0
	cD = m.G0
	a0 = 48
	c = cD - a0
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aZ)
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cE)
	Fn11411(m, c+36, c+47)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ac))) = d6
	m.G0 = c + a0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = b + 216
	d7 = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	goto a
h:
	cm = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cm != 20225472 {
		goto ab
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aH != -1 {
		aQ = aH
		goto x
	}
ab:
	aI = Fn2165(m, O)
	a = m.M
	if aI != -1 {
		aQ = aI
		goto x
	}
	v = Fn4125(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if cn == aJ {
		goto ac
	}
	Fn4105(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	aa = -1
	goto s
x:
	cr = Fn1781(m, s, O, aQ, l+12)
	a = m.M
	if cr != -3 {
		goto ad
	}
	Y = 0
	Z = -1
k:
	*(*int32)(unsafe.Add(a, uint32(at))) = Y
	aa = Z
	goto s
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aK != 20193232 {
		goto ae
	}
	aM = 17036955
	aN = aJ
af:
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	cq = Fn4103(m, aN, aM, l)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
	goto j
ae:
	co = Fn2627(m, aK, 20193232)
	a = m.M
	if co != 0 {
		goto ag
	}
	aL = 17036996
ah:
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	aM = aL
	aN = cp
	goto af
ag:
	aL = 17036955
	goto ah
ad:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P == 0 {
		aR = 0
		Y = aR
		Z = aR
		goto k
	}
	aS = 1
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		Y = P
		Z = aS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
	Y = P
	Z = aS
	goto k
X:
	x = b + 216
	ad = Fn12722(m, 8)
	a = m.M
	if ad != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn11406(m, w+4)
	a = m.M
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ad))) = 19765396
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a1)
	goto aa
S:
	Fn8670(m, cH, p+8)
	a = m.M
	goto u
aj:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < 1073741824 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	goto d
T:
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cR = *(*int32)(unsafe.Add(a, _consts[51]))
	if cR == 2 {
		goto am
	}
	Fn8564(m, e+63)
	a = m.M
am:
	cS = *(*int32)(unsafe.Add(a, _consts[52]))
	if cQ == cS {
		goto aj
	}
	Fn8565(m, e+24, ag)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ah = e + 24
	ed = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eg
	goto d
al:
	Fn8566(m, e+24)
	a = m.M
	goto an
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	if Q == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, y)
	a = m.M
	goto d
V:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cU = 0
	el = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = el
	cV = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if cV == 2 {
		bd = 20509332
		goto ao
	}
	cW = 20509328
	ba = b + 64
	cX = 0
	cY = m.G0
	q = cY - 32
	m.G0 = q
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cX
	bc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bb
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cZ
	em = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = em
	c0 = *(*int32)(unsafe.Add(a, _consts[105]))
	if c0 != 2 {
		goto ap
	}
	Fn4273(m, bc)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bb
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if c2 == c1 {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = q + 32
	bd = 20509332
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	Fn10083(m, b+104, s, c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c4 != 1 {
		goto aq
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
g:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto i
	}
	Fn2144(m, z)
	a = m.M
	goto i
ap:
	Fn8670(m, cW, q+8)
	a = m.M
	goto y
aq:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20
	bS = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4722))<<(uint(bS)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(bS)%64) | base.I64_extend_i32_u(int32(19607892))
	Fn8591(m, b+104|4, 16968084, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 34
	aq = Fn12723(m, 112)
	a = m.M
	if aq == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	bE = 104
	base.MemoryCopy(m, aq+8, b+bE, bE)
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dI = *(*int32)(unsafe.Add(a, _consts[48]))
	if bF < dI {
		goto at
	}
	Fn8601(m, ar)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto c
	}
	goto L
ar:
	A = b + 24
	c5 = 20509336
	c6 = m.G0
	B = c6 - 16
	m.G0 = B
	er = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = er
	c7 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(B))) = B + 15
	if c7 != 2 {
		goto au
	}
	bf = 20509348
av:
	m.G0 = B + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	da = m.G0
	C = da - 48
	m.G0 = C
	bg = Fn2167(m, z, c9)
	a = m.M
	if bg == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bg
	bh = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	m.G0 = C + 48
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if de != 1 {
		goto ay
	}
	D = b + 64
	df = 20509352
	dg = m.G0
	E = dg - 16
	m.G0 = E
	ew = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = ew
	dh = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 15
	if dh != 2 {
		goto az
	}
	bi = 20509364
aA:
	m.G0 = E + 16
	dj = *(*int32)(unsafe.Add(a, uint32(bi)))
	dk = m.G0
	F = dk - 48
	m.G0 = F
	bj = Fn2167(m, z, dj)
	a = m.M
	if bj == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bj
	bk = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	m.G0 = F + 48
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if do == 0 {
		goto aD
	}
	Fn8816(m, b+64)
	a = m.M
	dp = 20509384
	dq = m.G0
	G = dq - 16
	m.G0 = G
	eB = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = eB
	dr = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 15
	if dr != 2 {
		goto aE
	}
	aw = 20509396
aF:
	m.G0 = G + 16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		bm = ax
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	bm = dt
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
m:
	Fn8816(m, b+24)
	a = m.M
	goto e
au:
	c8 = Fn8648(m, 20509344, B)
	a = m.M
	bf = c8
	goto av
aw:
	ai = Fn4125(m)
	a = m.M
	if ai == 0 {
		goto aH
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dc = *(*int32)(unsafe.Add(a, _consts[51]))
	if dc == 2 {
		goto aI
	}
	Fn8564(m, C+47)
	a = m.M
aI:
	dd = *(*int32)(unsafe.Add(a, _consts[52]))
	if db == dd {
		goto aJ
	}
	Fn8565(m, C+8, ai)
	a = m.M
aK:
	aj = C + 8
	es = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = es
	et = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ev
	bh = 1
	goto ax
aJ:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8566(m, C+8)
	a = m.M
	goto aK
aD:
	I = b + 104
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dw = 20509368
	dx = m.G0
	J = dx - 16
	m.G0 = J
	eC = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = eC
	dy = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(J))) = J + 15
	if dy != 2 {
		goto aL
	}
	bs = 20509380
aM:
	m.G0 = J + 16
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	dB = m.G0
	K = dB - 48
	m.G0 = K
	bt = Fn2167(m, r, dA)
	a = m.M
	if bt == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bt
	bu = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	m.G0 = K + 48
	dF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dF != 1 {
		goto aP
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
n:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto z
	}
	Fn2144(m, r)
	a = m.M
z:
	Fn8816(m, b+24)
	a = m.M
	goto g
ay:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+87)))
	if dv&16 != 0 {
		goto aQ
	}
	bn = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = bn + 1
aR:
	H = l0 + 8
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aS:
	am = Fn12722(m, 8)
	a = m.M
	if am != 0 {
		goto aT
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	di = Fn8648(m, 20509360, E)
	a = m.M
	bi = di
	goto aA
aB:
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto aU
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dm = *(*int32)(unsafe.Add(a, _consts[51]))
	if dm == 2 {
		goto aV
	}
	Fn8564(m, F+47)
	a = m.M
aV:
	dn = *(*int32)(unsafe.Add(a, _consts[52]))
	if dl == dn {
		goto aW
	}
	Fn8565(m, F+8, ak)
	a = m.M
aX:
	al = F + 8
	ex = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eA
	bk = 1
	goto aC
aW:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8566(m, F+8)
	a = m.M
	goto aX
aE:
	ds = Fn8648(m, 20509392, G)
	a = m.M
	aw = ds
	goto aF
aQ:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R < 1073741824 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	goto e
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
	goto g
aT:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bp)
	goto aZ
aY:
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if R == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
aL:
	dz = Fn8648(m, 20509376, J)
	a = m.M
	bs = dz
	goto aM
aN:
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		goto a0
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dD = *(*int32)(unsafe.Add(a, _consts[51]))
	if dD == 2 {
		goto a1
	}
	Fn8564(m, K+47)
	a = m.M
a1:
	dE = *(*int32)(unsafe.Add(a, _consts[52]))
	if dC == dE {
		goto a2
	}
	Fn8565(m, K+8, an)
	a = m.M
a3:
	ao = K + 8
	eD = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = eG
	bu = 1
	goto aO
a2:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8566(m, K+8)
	a = m.M
	goto a3
a4:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S < 1073741824 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
o:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto m
	}
	Fn2144(m, r)
	a = m.M
	goto m
aP:
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&16 != 0 {
		goto a4
	}
	bv = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bv {
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = bv + 1
a6:
	L = l0 + 8
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
a7:
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto a8
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
	goto n
a8:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ap))) = g
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bx)
	goto a9
a5:
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if S == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
	goto o
as:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bH
	if bH != 0 {
		goto l
	}
	Fn2144(m, ar)
	a = m.M
	goto l
}
func Fn10043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bj, b, bk, bl, bm, c, z, bn, bo, bp, ac, bq, br, o, ad, ae int32
	var bs, bt, bu, bv, af, W, bw, bx, ag, n, p, ah, by, X, E, bz int32
	var bA, bB, bC, F, bD, ai, bE, bF, bG, bH, bI, A, aj, ak, G, bJ int32
	var bK, bL, al, bM, bN, q, am, an, bO, bP, bQ, bR, Y, j, ao, bS int32
	var g, bT, ap, H, bU, bV, bW, I, t, B, bX, u, bY, aq, J, ar int32
	var as, at, k, bZ, au, av, C, b0, b1, b2, aw, K, b3, b4, b5, b6 int32
	var v, ax, ay, b7, b8, b9, ca, L, az, cb, aA, f, cc, w, N, aB int32
	var r, cd, x, Z, aC, ce, cf, cg, aD, aE, l, aF, aG, aH, ch, ci int32
	var cj, ck, aI, cl, cm, s, aJ, aK, cn, co, cp, cq, aL, h, aM, aN int32
	var cr, d, aO, O, cs, P, ct, cu, cv, cw, Q, cx, cy, aP, aQ, aR int32
	var cz, aa, i, cA, aS, cB, e, aT, R, cC, S, cD, cE, cF, cG, T int32
	var cH, cI, aU, aV, aW, cJ, cK, U, aX, cL, cM, cN, y, aY, aZ, cO int32
	var cP, cQ, a0, ab, a1, cR, a2, V, a3, a4, a5, a6, D, a7, cS, cT int32
	var a8, a9, cU, cV, ba, bb, bc, bd, cW, cX, be, bf, cY, cZ, bg, bh int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, bi int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	_, _, _ = bn, bJ, ci
	bj = m.G0
	b = bj - 304
	m.G0 = b
	Fn9488(m, b+32, l1)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk != 1 {
		goto u
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c2
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
a:
	m.G0 = b + 304
	return
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bn = 0
	c3 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = c3
	bo = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if bo == 2 {
		af = 20512012
		goto v
	}
	bp = 20512008
	ac = b + 216
	bq = 0
	br = m.G0
	o = br - 32
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bq
	ae = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bs
	c4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = c4
	bt = *(*int32)(unsafe.Add(a, _consts[115]))
	if bt != 2 {
		goto w
	}
	Fn4273(m, ae)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ad
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bv == bu {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = o + 32
	af = 20512012
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn9339(m, b+32, W, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bx != 1 {
		goto x
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	switch z & 255 {
	case 0:
		goto a
	case 1:
		goto y
	default:
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[48]))
	if cW < cX {
		goto z
	}
	Fn8601(m, c)
	a = m.M
	goto a
w:
	Fn8670(m, bp, o+8)
	a = m.M
	goto l
x:
	ag = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == ag {
		G = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	p = Fn3114(m, n, b+32)
	a = m.M
	if p != 0 {
		goto A
	}
	ah = b + 144
	by = m.G0
	X = by - 16
	m.G0 = X
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	if bA == 2 {
		goto C
	}
	Fn8564(m, X+15)
	a = m.M
C:
	bB = *(*int32)(unsafe.Add(a, _consts[52]))
	if bz == bB {
		goto D
	}
	Fn8565(m, ah, E)
	a = m.M
E:
	m.G0 = X + 16
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	F = b + 148
	c9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = da
	db = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = db
	bD = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bD
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
m:
	Fn2144(m, k)
	a = m.M
	goto a
n:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + -1
	if a6 != a5 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn9752(m, D+8)
	a = m.M
	if D == -1 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a7 + -1
	if a7 != 1 {
		goto j
	}
	Fn12725(m, D)
	a = m.M
j:
	switch z & 255 {
	case 0:
		goto d
	case 1:
		goto G
	default:
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[48]))
	if cS < cT {
		goto H
	}
	Fn8601(m, c)
	a = m.M
d:
	if aG != 0 {
		Fn12726(m, aH)
		a = m.M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto a
	}
	goto m
I:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19779544, 81, 19610716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn9804(m, b+32, b+20, l2, l3)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bZ != 1 {
		goto K
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
L:
	u = l0 + 8
	bY = m.G0
	aq = bY - 16
	m.G0 = aq
	J = Fn12722(m, 8)
	a = m.M
	if J == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 19610732
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 62
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ar)
	m.G0 = aq + 16
	goto F
f:
	bJ = 0
	dc = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dc
	bK = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if bK == 2 {
		Y = 20512044
		goto N
	}
	bL = 20512040
	al = b + 216
	bM = 0
	bN = m.G0
	q = bN - 32
	m.G0 = q
	am = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bM
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	bO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bO
	dd = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dd
	bP = *(*int32)(unsafe.Add(a, _consts[117]))
	if bP != 2 {
		goto O
	}
	Fn4273(m, an)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = am
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bR == bQ {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 32
	Y = 20512044
N:
	j = b + 32
	ao = 0
	bS = m.G0
	g = bS - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	ap = Fn1799(m, W, bT, g+8)
	a = m.M
	if ap < ao {
		goto P
	}
	if ap != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(g+4)
	Fn9433(m, b+40, 16780778, g+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
e:
	m.G0 = g + 64
	bX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bX == 0 {
		goto J
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	switch ai + -4 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		goto g
	case 3:
		goto T
	}
D:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8566(m, ah)
	a = m.M
	goto E
k:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		G = A
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		G = A
		goto f
	}
	Fn2144(m, n)
	a = m.M
	G = A
	goto f
T:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(p+3)))
	if bH^1634100580|(bI^1953264993) != 0 {
		goto g
	}
	if z&255 == 0 {
		goto L
	}
	A = 2
	goto k
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if bG != 1953066351 {
		goto g
	}
	A = 1
	goto k
S:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if bE^1936286066|(bF^101) != 0 {
		goto g
	}
	A = 0
	goto k
O:
	Fn8670(m, bL, q+8)
	a = m.M
	goto o
U:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B < 1073741824 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	goto e
P:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
	if bV == 2 {
		goto X
	}
	Fn8564(m, g+63)
	a = m.M
X:
	bW = *(*int32)(unsafe.Add(a, _consts[52]))
	if bU == bW {
		goto U
	}
	Fn8565(m, g+24, H)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	I = g + 24
	de = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dh
	goto e
W:
	Fn8566(m, g+24)
	a = m.M
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
	if B == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
	goto e
M:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z&255 != 1 {
		l = 0
		goto b
	}
	b0 = Fn2165(m, c)
	a = m.M
	if b0 != -1 {
		l = 0
		goto b
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = b2 + 88
	K = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	if K == 0 {
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b4 == 2 {
		goto aa
	}
	b5 = 0
	b6 = m.G0
	v = b6 - 16
	m.G0 = v
	ax = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b5
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 303
	b7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b7 != 2 {
		goto ab
	}
	Fn4273(m, ay)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ax
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b9 == b8 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = v + 16
aa:
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	if b3 == ca {
		goto I
	}
	L = b + 264
	az = 0
	cb = m.G0
	aA = 48
	f = cb - aA
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(az)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cc)
	Fn11411(m, f+36, f+47)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = dt
	m.G0 = f + aA
ac:
	r = 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cd == 0 {
		l = r
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if Z == 0 {
		goto ad
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == 0 {
		goto ae
	}
	m.T0[aC].(func(*base.Module, int32))(m, Z)
	a = m.M
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ce == 0 {
		l = r
		goto b
	}
	Fn12726(m, Z)
	a = m.M
	l = r
b:
	aF = 8
	Fn9805(m, b+aF, C+aF)
	a = m.M
	du = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	bi = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi | base.I64_extend_i32_u(int32(19610796))
	Fn8591(m, b+216, 16968084, b+32)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ci = 0
	dv = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dv
	cj = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if cj == 2 {
		aL = 20512028
		goto af
	}
	ck = 20512024
	aI = b + 216
	cl = 0
	cm = m.G0
	s = cm - 32
	m.G0 = s
	aJ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cl
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aJ
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cn
	dw = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dw
	co = *(*int32)(unsafe.Add(a, _consts[119]))
	if co != 2 {
		goto ag
	}
	Fn4273(m, aK)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aJ
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cq == cp {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = s + 32
	aL = 20512028
af:
	h = b + 216
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = 0
	cr = m.G0
	d = cr - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aN
	aO = Fn1799(m, W, aM, d+44)
	a = m.M
	if aO < aN {
		goto ah
	}
	if aO == 0 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, O)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cs == 0 {
		goto aj
	}
	dx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dA
	aP = 1
ak:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	if aR != 0 {
		goto h
	}
	Fn2144(m, O)
	a = m.M
h:
	m.G0 = d + 96
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if cz != 1 {
		goto al
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dI
	goto n
Z:
	w = b + 264
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn11406(m, v+4)
	a = m.M
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aB)
	goto ac
ad:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(cf < cg) {
		Fn8601(m, x)
		a = m.M
		l = r
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		l = r
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		l = r
		goto b
	}
	Fn2144(m, x)
	a = m.M
	l = r
	goto b
ag:
	Fn8670(m, ck, s+8)
	a = m.M
	goto q
an:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cy)
	aP = 0
	goto ak
ai:
	cx = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cx)
	goto h
ah:
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cu = *(*int32)(unsafe.Add(a, _consts[51]))
	if cu == 2 {
		goto ap
	}
	Fn8564(m, d+95)
	a = m.M
ap:
	cv = *(*int32)(unsafe.Add(a, _consts[52]))
	if ct == cv {
		goto an
	}
	Fn8565(m, d+56, P)
	a = m.M
aq:
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cw)
	Q = d + 56
	dB = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dE
	goto h
ao:
	Fn8566(m, d+56)
	a = m.M
	goto aq
al:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	if l2 == 0 {
		U = aa
		goto r
	}
	if aa&255 != 2 {
		U = aa
		goto r
	}
	i = b + 176
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = 0
	cB = m.G0
	e = cB - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aS
	aT = Fn1799(m, cA, aM, e+44)
	a = m.M
	if aT < aS {
		goto ar
	}
	if aT == 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, R)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cC == 0 {
		goto at
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dM
	aU = 1
au:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aW
	if aW != 0 {
		goto i
	}
	Fn2144(m, R)
	a = m.M
i:
	m.G0 = e + 96
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if cJ != 0 {
		goto n
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	U = cK
r:
	aX = 2
	cL = *(*int32)(unsafe.Add(a, _consts[120]))
	if cL == aX {
		goto av
	}
	cM = 0
	cN = m.G0
	y = cN - 16
	m.G0 = y
	aY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cM
	aZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 303
	cO = *(*int32)(unsafe.Add(a, _consts[120]))
	if cO != 2 {
		goto aw
	}
	Fn4273(m, aZ)
	a = m.M
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aY
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cQ == cP {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = y + 16
av:
	if U&255 == aX {
		goto ax
	}
	a0 = U
ay:
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		a2 = ab
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	cR = *(*int32)(unsafe.Add(a, _consts[121]))
	a2 = cR
az:
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 55
	V = Fn12722(m, 112)
	a = m.M
	if V != 0 {
		goto aA
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8570(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(cI)
	aU = 0
	goto au
as:
	cH = 512
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cH)
	goto i
ar:
	S = Fn4125(m)
	a = m.M
	if S == 0 {
		goto aC
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cE = *(*int32)(unsafe.Add(a, _consts[51]))
	if cE == 2 {
		goto aD
	}
	Fn8564(m, e+95)
	a = m.M
aD:
	cF = *(*int32)(unsafe.Add(a, _consts[52]))
	if cD == cF {
		goto aB
	}
	Fn8565(m, e+56, S)
	a = m.M
aE:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cG)
	T = e + 56
	dN = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dQ
	goto i
aC:
	Fn8566(m, e+56)
	a = m.M
	goto aE
aw:
	Fn8595(m, y+4)
	a = m.M
	goto s
ax:
	a0 = 0
	goto ay
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 == 0 {
		goto m
	}
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967297
	base.MemoryCopy(m, V+8, b+32, int32(104))
	goto aF
t:
	Fn2144(m, c)
	a = m.M
	goto d
G:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[48]))
	if cU < cV {
		goto aG
	}
	Fn8601(m, c)
	a = m.M
	goto d
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		goto t
	}
	goto d
aG:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto d
	}
	goto t
y:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if cY < cZ {
		goto aH
	}
	Fn8601(m, c)
	a = m.M
	goto a
z:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bw, b, bx, p, by, K, c, L, bz, bA, w, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, bB, q, bC, bD, aA, aB, l, aC, bE, aD, E, bF, aE, aF int32
	var aG, bG, bH, aH, x, bI, bJ, bK, bL, n, aI, aJ, bM, bN, bO, bP int32
	var aK, aL, i, bQ, y, aM, bR, aN, d, bS, bT, o, F, aO, bU, bV int32
	var bW, aP, aQ, bX, z, bY, r, A, bZ, b0, b1, s, b2, aR, b3, G int32
	var b4, b5, j, e, aS, aT, b6, b7, t, b8, b9, B, H, ca, aU, cb int32
	var I, cc, cd, k, f, aV, aW, u, ce, cf, cg, aX, aY, aZ, a0, a1 int32
	var C, ch, D, J, a2, a3, a4, g, a5, a6, ci, h, a7, a8, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, a9, v, ct, cu, cv, cw, cx int64
	var cy, cz, cA, ba, cB, bb, bc, bd, be, bf, cC, cD, cE, cF, cG, bg int64
	var bh, bi, bj, bk, cH, cI, cJ, cK, cL, bl, bm, bn, bo, bp, cM, bq int64
	var br, bs, bt, bu int64
	var bv, cN, cO float64
	_, _, _, _, _ = by, b4, cc, ci, cj
	bw = m.G0
	b = bw - 176
	m.G0 = b
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx == 20150792 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = p + 1
	if p == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = p
	if p != 0 {
		goto g
	}
	Fn2144(m, 20150792)
	a = m.M
g:
	if l2 != 0 {
		goto h
	}
	by = 0
	ck = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	Fn10174(m, b, l1, b+120)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == -1 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bz
	cp = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
c:
	m.G0 = b + 176
	return
h:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a7 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7 + 1
s:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	a8 = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	cM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cM
	cj = 0
	bq = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
q:
	if c == 0 {
		goto t
	}
	switch K + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	default:
	}
a:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a5 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	a6 = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	cL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cL
	ci = 0
	bl = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
p:
	bA = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(base.B2i32(l1 == 20150616))
	goto c
B:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+8))
	Fn10175(m, b+120, l1, cO)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b9 != -1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ca = Fn10176(m, b+128)
	a = m.M
	aU = ca & 255
	if aU == 2 {
		goto D
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cb)
	aX = -1
	aY = aU
E:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	if H < 0 {
		goto F
	}
	aZ = 2
G:
	switch aZ {
	case 0, 1:
		goto d
	case 2:
		goto H
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto d
	}
	Fn2144(m, B)
	a = m.M
d:
	Fn9009(m, b)
	a = m.M
	goto c
k:
	G = b + 40
	b4 = 19579200
	b5 = m.G0
	j = b5 - 48
	m.G0 = j
	e = Fn12722(m, 72)
	a = m.M
	if e == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS + 1
J:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	aT = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	cB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cB
	bb = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(G))) = 4294967296
	m.G0 = j + 48
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	t = b + 40 | 5
	cC = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cF
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+31))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b8
	goto c
K:
	if 1 < uint64(v) {
		goto k
	}
	switch base.I32_wrap_i64(v) {
	default:
		aR = 0
	case 1:
		goto L
	}
M:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
N:
	y = b + 128
	aM = 0
	bR = m.G0
	aN = 48
	d = bR - aN
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aM)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bS)
	Fn11411(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = cw
	m.G0 = d + aN
	bT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bT == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if F == 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if aO == 0 {
		goto P
	}
	m.T0[aO].(func(*base.Module, int32))(m, F)
	a = m.M
P:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU != 0 {
		Fn12726(m, F)
		a = m.M
	}
e:
	bX = m.G0
	z = bX - 48
	m.G0 = z
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bY == 20182860 {
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = r + 1
	if r == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	if r != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	bv = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(bv, float64(-1)) != 0 {
		goto R
	}
S:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = bv
T:
	ba = 0
U:
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	m.G0 = z + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b2 == 0 {
		goto B
	}
	Fn9009(m, b)
	a = m.M
	goto h
b:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aK+-65)&255) < 26 {
		goto W
	}
	aL = 0
X:
	if (aL|aK)&255 != 111 {
		goto a
	}
	i = Q
	goto b
t:
	bB = m.G0
	q = bB - 16
	m.G0 = q
	if l1 != 0 {
		goto Y
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	v = -1
l:
	m.G0 = q + 16
	if v != -1 {
		goto K
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = bH + 88
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG
	if x == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bJ == 2 {
		goto Z
	}
	bK = 0
	bL = m.G0
	n = bL - 16
	m.G0 = n
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bK
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 175
	bM = *(*int32)(unsafe.Add(a, _consts[51]))
	if bM != 2 {
		goto aa
	}
	Fn4273(m, aJ)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aI
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bO == bN {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 16
Z:
	bP = *(*int32)(unsafe.Add(a, _consts[52]))
	if bI != bP {
		goto N
	}
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((as+-65)&255) < 26 {
		goto ab
	}
	at = 0
ac:
	if (at|as)&255 != 116 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((au+-65)&255) < 26 {
		goto ad
	}
	av = 0
ae:
	if (av|au)&255 != 114 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aw+-65)&255) < 26 {
		goto af
	}
	ax = 0
ag:
	if (ax|aw)&255 != 117 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((ay+-65)&255) < 26 {
		goto ah
	}
	az = 0
ai:
	if (az|ay)&255 != 101 {
		goto a
	}
	i = 1
	goto b
aj:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ao+-65)&255) < 26 {
		goto ak
	}
	ap = 0
al:
	if (ap|ao)&255 != 101 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aq+-65)&255) < 26 {
		goto am
	}
	ar = 0
an:
	if (ar|aq)&255 != 115 {
		goto a
	}
	i = 1
	goto b
ao:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((am+-65)&255) < 26 {
		goto ap
	}
	an = 0
aq:
	if (an|am)&255 != 110 {
		goto a
	}
	i = 1
	goto b
ar:
	al = 1
	if w == 49 {
		i = al
		goto b
	}
	switch P + -116 {
	case 0, 5:
		i = al
		goto b
	default:
		goto a
	}
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((aa+-65)&255) < 26 {
		goto as
	}
	ab = 0
at:
	if (ab|aa)&255 != 102 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ac+-65)&255) < 26 {
		goto au
	}
	ad = 0
av:
	if (ad|ac)&255 != 97 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((ae+-65)&255) < 26 {
		goto aw
	}
	af = 0
ax:
	if (af|ae)&255 != 108 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((ag+-65)&255) < 26 {
		goto ay
	}
	ah = 0
az:
	if (ah|ag)&255 != 115 {
		goto a
	}
	ai = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((aj+-65)&255) < 26 {
		goto aA
	}
	ak = ai
aB:
	if (ak|aj)&255 != 101 {
		goto a
	}
	i = ai
	goto b
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((T+-65)&255) < 26 {
		goto aC
	}
	U = 0
aD:
	switch (U|T)&255 + -111 {
	case 0:
		goto aE
	default:
		goto a
	case 10:
		goto aj
	}
v:
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((R+-65)&255) < 26 {
		goto aF
	}
	S = Q
aG:
	switch (S|R)&255 + -110 {
	case 0:
		goto V
	case 1:
		goto ao
	default:
		goto a
	}
u:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w == 48 {
		i = 0
		goto b
	}
	N = 0
	if uint32((w+-65)&255) < 26 {
		goto aH
	}
	O = N
aI:
	P = O | w
	switch P + -102 {
	case 0, 8:
		i = N
		goto b
	default:
		goto ar
	}
aH:
	O = 32
	goto aI
aF:
	S = 32
	goto aG
aE:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((V+-65)&255) < 26 {
		goto aJ
	}
	W = 0
aK:
	if (W|V)&255 != 102 {
		goto a
	}
	X = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((Y+-65)&255) < 26 {
		goto aL
	}
	Z = X
aM:
	if (Z|Y)&255 == 102 {
		i = X
		goto b
	}
	goto a
aC:
	U = 32
	goto aD
aJ:
	W = 32
	goto aK
aL:
	Z = 32
	goto aM
as:
	ab = 32
	goto at
au:
	ad = 32
	goto av
aw:
	af = 32
	goto ax
ay:
	ah = 32
	goto az
aA:
	ak = 32
	goto aB
ap:
	an = 32
	goto aq
ak:
	ap = 32
	goto al
am:
	ar = 32
	goto an
ab:
	at = 32
	goto ac
ad:
	av = 32
	goto ae
af:
	ax = 32
	goto ag
ah:
	az = 32
	goto ai
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+84)))
	aA = bD & 16777216
	if aA != 0 {
		l = l1
		goto n
	}
	aB = Fn507(m, l1)
	a = m.M
	if aB != 0 {
		l = aB
		goto n
	}
	v = -1
	goto l
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(aC) {
		goto aN
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_s(bE * (1 - aC&3))
	aE = 0
aO:
	if aA != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	cs = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aE != 0 {
		goto aP
	}
	a9 = cs
aQ:
	v = a9
	goto l
aN:
	aD = 8
	E = 1
	bF = Fn1664(m, l, q+aD, aD, E, E, E)
	a = m.M
	aE = int32(uint32(bF) >> 31)
	goto aO
aP:
	a9 = -1
	goto aQ
aa:
	Fn11406(m, n+4)
	a = m.M
	goto m
W:
	aL = 32
	goto X
O:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(bV < bW) {
		Fn8601(m, o)
		a = m.M
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
	goto e
R:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b0 == 2 {
		goto aR
	}
	Fn8564(m, z+47)
	a = m.M
aR:
	b1 = *(*int32)(unsafe.Add(a, _consts[52]))
	if bZ != b1 {
		goto aS
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cN = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cN
	goto T
aS:
	s = z + 8
	Fn8565(m, s, A)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	ba = 1
	goto U
L:
	aR = 1
	goto M
I:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	C = b + 120
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if ch != -1 {
		goto aT
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	J = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if J < 0 {
		goto aU
	}
	a2 = 2
aV:
	switch a2 {
	case 0, 1:
		goto f
	case 2:
		goto aW
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto f
	}
	Fn2144(m, D)
	a = m.M
o:
	Fn9009(m, b)
	a = m.M
	goto h
D:
	I = b + 80
	cc = 19579200
	cd = m.G0
	k = cd - 48
	m.G0 = k
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto aX
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	aW = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	cG = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cG
	bg = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967296
	m.G0 = k + 48
	u = b + 80 | 5
	cH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cK
	ce = *(*int32)(unsafe.Add(a, uint32(u)+31))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = cg
	aY = cf
	goto E
aX:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if H == 0 {
		goto d
	}
	Fn12725(m, B)
	a = m.M
	goto d
F:
	aZ = H ^ -2147483648
	goto G
f:
	goto o
aT:
	Fn9637(m, C)
	a = m.M
	goto f
aW:
	if J == 0 {
		goto f
	}
	Fn12725(m, D)
	a = m.M
	goto o
aU:
	a2 = J ^ -2147483648
	goto aV
z:
	Fn11121(m, 72, 8)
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
}
func Fn10179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, d, O, U, c, G, ar, as, Y, at, H, bH, P, bI, bJ, au int32
	var av, aw, J, ax, V, ay, I, bK, bL, bM, Z, az, aA, aB, aC, K int32
	var g, bN, Q, aD, aa, ab, aE, aF, aG, aH, ac, ad, aI, aJ, aK, ae int32
	var aL, af, ag, aM, aN, bO, W, aO, ah, aP, aQ, aR, aS, ai, aT, b int32
	var aU, aj, ak, aV, al, aW, aX, aY, aZ, a0, h, am, bP, a1, L, an int32
	var R, a2, ao, ap, a3, a4, bQ, S, a5, bR, a6, N, a7, a8, a9, ba int32
	var T, bS, n, bT int32
	var bU, bV, bb, i, bc, bd, be, bf, bg, bh, bi, bj, bW, bX, aq, bY int64
	var bk, bl, X, bZ, j, o, p, q, r, s, t, u, v, e, w, b0 int64
	var bm, b1, bn, bo, b2, b3, b4, bp, bq, br, bs, bt, bu, bv, b5, k int64
	var bw, bx, by, bz, bA, bB, bC, b6, b7, l, x, y, z, A, B, C int64
	var D, E, f, F, b8, bD, b9, bE, bF, ca, cb, cc, cd, ce, cf, cg int64
	_ = bI
	bG = m.G0
	d = bG - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = O + 1
	if U == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = c + 1
	ar = int32(uint32(G) >> 3)
	as = ar * 7
	if uint32(c) < 8 {
		goto f
	}
	Y = as
g:
	if uint32(U) <= uint32(int32(uint32(Y)>>1)) {
		goto h
	}
	at = Y + 1
	if uint32(at) < uint32(U) {
		goto i
	}
	H = at
j:
	bH = m.G0
	P = bH - 16
	m.G0 = P
	if H != 0 {
		goto k
	}
	bI = 0
	bU = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bV
l:
	m.G0 = P + 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		T = K
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = 56
	bd = 65280
	be = 40
	bf = 16711680
	bg = 24
	bh = 4278190080
	bi = 8
	bj = -1
	bW = *(*int64)(unsafe.Add(a, uint32(Q)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = O
	aa = 0
	ab = Q
	aq = (bW ^ bj) & -9187201950435737472
n:
	if aq != 0 {
		ad = aa
		aI = ab
		X = aq
		goto o
	}
	aE = aa
	aF = ab
p:
	aG = 8
	aH = aE + aG
	ac = aF + aG
	bY = *(*int64)(unsafe.Add(a, uint32(ac)))
	bk = -9187201950435737472
	bl = bY & bk
	if bl == bk {
		aE = aH
		aF = ac
		goto p
	}
	ad = aH
	aI = ac
	X = bl ^ -9187201950435737472
o:
	aJ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>3) + ad
	bZ = *(*int64)(unsafe.Add(a, uint32(Q-aJ<<4+-16)))
	j = bX ^ bZ
	o = 56
	p = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	u = 8
	v = (j<<(uint(o)%64) | j&p<<(uint(q)%64) | (j&r<<(uint(s)%64) | j&t<<(uint(u)%64)) | (int64(uint64(j)>>(uint(u)%64))&t | int64(uint64(j)>>(uint(s)%64))&r | (int64(uint64(j)>>(uint(q)%64))&p | int64(uint64(j)>>(uint(o)%64))))) * -6364136223846793006
	e = v<<(uint(o)%64) | v&p<<(uint(q)%64) | (v&r<<(uint(s)%64) | v&t<<(uint(u)%64)) | (int64(uint64(v)>>(uint(u)%64))&t | int64(uint64(v)>>(uint(s)%64))&r | (int64(uint64(v)>>(uint(q)%64))&p | int64(uint64(v)>>(uint(o)%64)))) ^ j*3278503208170049880
	w = (e<<(uint(o)%64) | e&p<<(uint(q)%64) | (e&r<<(uint(s)%64) | e&t<<(uint(u)%64)) | (int64(uint64(e)>>(uint(u)%64))&t | int64(uint64(e)>>(uint(s)%64))&r | (int64(uint64(e)>>(uint(q)%64))&p | int64(uint64(e)>>(uint(o)%64))))) * (i ^ bj)
	aK = base.I32_wrap_i64(base.I64_rotl(w<<(uint(o)%64)|w&p<<(uint(q)%64)|(w&r<<(uint(s)%64)|w&t<<(uint(u)%64))|(int64(uint64(w)>>(uint(u)%64))&t|int64(uint64(w)>>(uint(s)%64))&r|(int64(uint64(w)>>(uint(q)%64))&p|int64(uint64(w)>>(uint(o)%64))))^e*(i<<(uint(bc)%64)|i&bd<<(uint(be)%64)|(i&bf<<(uint(bg)%64)|i&bh<<(uint(bi)%64))|(int64(uint64(i)>>(uint(bi)%64))&bh|int64(uint64(i)>>(uint(bg)%64))&bf|(int64(uint64(i)>>(uint(be)%64))&bd|int64(uint64(i)>>(uint(bc)%64))))), e))
	ae = K & aK
	b0 = *(*int64)(unsafe.Add(a, uint32(g+ae)))
	bm = b0 & -9187201950435737472
	if bm != 0 {
		bo = bm
		aM = ae
		goto q
	}
	aL = ae
	af = 8
r:
	ag = (aL + af) & K
	b1 = *(*int64)(unsafe.Add(a, uint32(g+ag)))
	bn = b1 & -9187201950435737472
	if bn == 0 {
		aL = ag
		af = af + 8
		goto r
	}
	bo = bn
	aM = ag
q:
	aN = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3) + aM) & K
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g+aN))))
	if bO < 0 {
		W = aN
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(g)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b2&-9187201950435737472))) >> 3)
s:
	aO = int32(uint32(aK) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+W))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(g+(W+-8)&K+8))) = uint8(aO)
	ah = -1
	aP = 4
	aQ = g + (W^ah)<<(uint(aP)%32)
	aR = Q + (aJ^ah)<<(uint(aP)%32)
	b3 = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = b4
	aS = aD + ah
	if aS != 0 {
		aD = aS
		aa = ad
		ab = aI
		aq = (X + -1) & X
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN - O
	ai = -1
	if c == 0 {
		T = ai
		goto a
	}
	aT = (c<<4 + 23) & -16
	if c+aT == -9 {
		T = ai
		goto a
	}
	Fn12726(m, Q-aT)
	a = m.M
	T = ai
a:
	m.G0 = d + 16
	return T
e:
	bS = m.G0
	n = bS - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19643026
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if G != 0 {
		goto t
	}
	ba = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba - O
	T = -1
	goto a
f:
	Y = c
	goto g
i:
	H = U
	goto j
k:
	if uint32(H) < 15 {
		goto v
	}
	if 536870911 < uint32(H) {
		goto w
	}
	bJ = base.I32_div_u_s(H<<3, int32(7))
	J = int32(1) << (uint(32-base.I32_clz(bJ+-1)) % 32)
x:
	bb = base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(J)
	if base.I32_wrap_i64(int64(uint64(bb)>>32)) != 0 {
		goto b
	}
	ax = base.I32_wrap_i64(bb)
	if 4294967288 < uint32(ax) {
		goto b
	}
	V = J + 8
	ay = (ax + 7) & -8
	I = V + ay
	if uint32(I) < uint32(V) {
		goto b
	}
	if 2147483640 < uint32(I) {
		goto b
	}
	if I != 0 {
		goto y
	}
	az = 8
z:
	aA = az + ay
	if V == 0 {
		goto A
	}
	base.MemoryFill(m, aA, int32(255), V)
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if uint32(J) < 9 {
		goto B
	}
	aC = int32(uint32(J)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	goto l
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = 4
	av = 8
	if uint32(H) < uint32(au) {
		goto D
	}
	aw = H&av + av
E:
	J = aw
	goto x
D:
	aw = au
	goto E
y:
	if 7 < uint32(I) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	bK = Fn12730(m, P+12, 8, I)
	a = m.M
	if bK != 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Z = bL
H:
	if Z != 0 {
		az = Z
		goto z
	}
G:
	Fn8571(m, 8, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bM = Fn12722(m, I)
	a = m.M
	Z = bM
	goto H
B:
	aC = aB
	goto C
t:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = 0
	aj = ar + base.B2i32(G&7 != aU)
	if aj == 1 {
		aZ = aU
		goto I
	}
	ak = 0
	aV = aj & 1073741822
J:
	al = b + ak
	bp = *(*int64)(unsafe.Add(a, uint32(al)))
	bq = -1
	br = 7
	bs = 72340172838076673
	bt = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(bp^bq)>>(uint(br)%64))&bs + (bp | bt)
	aW = al + 8
	bu = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = int64(uint64(bu^bq)>>(uint(br)%64))&bs + (bu | bt)
	aX = ak + 16
	aY = aV + -2
	if aY != 0 {
		ak = aX
		aV = aY
		goto J
	}
	if aj&1 == 0 {
		goto K
	}
	aZ = aX
I:
	a0 = b + aZ
	bv = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = int64(uint64(bv^-1)>>7)&72340172838076673 + (bv | 9187201950435737471)
K:
	if uint32(G) < 8 {
		goto L
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = b5
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = 56
	bx = 65280
	by = 40
	bz = 16711680
	bA = 24
	bB = 4278190080
	bC = 8
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = 0
M:
	am = b + h
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bP != 128 {
		goto d
	}
	a1 = 4
	L = b + (h^-1)<<(uint(a1)%32)
N:
	b7 = *(*int64)(unsafe.Add(a, uint32(b-h<<(uint(a1)%32)+-16)))
	l = b6 ^ b7
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	E = (l<<(uint(x)%64) | l&y<<(uint(z)%64) | (l&A<<(uint(B)%64) | l&C<<(uint(D)%64)) | (int64(uint64(l)>>(uint(D)%64))&C | int64(uint64(l)>>(uint(B)%64))&A | (int64(uint64(l)>>(uint(z)%64))&y | int64(uint64(l)>>(uint(x)%64))))) * -6364136223846793006
	f = E<<(uint(x)%64) | E&y<<(uint(z)%64) | (E&A<<(uint(B)%64) | E&C<<(uint(D)%64)) | (int64(uint64(E)>>(uint(D)%64))&C | int64(uint64(E)>>(uint(B)%64))&A | (int64(uint64(E)>>(uint(z)%64))&y | int64(uint64(E)>>(uint(x)%64)))) ^ l*3278503208170049880
	F = (f<<(uint(x)%64) | f&y<<(uint(z)%64) | (f&A<<(uint(B)%64) | f&C<<(uint(D)%64)) | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))&A | (int64(uint64(f)>>(uint(z)%64))&y | int64(uint64(f)>>(uint(x)%64))))) * (k ^ -1)
	an = base.I32_wrap_i64(base.I64_rotl(F<<(uint(x)%64)|F&y<<(uint(z)%64)|(F&A<<(uint(B)%64)|F&C<<(uint(D)%64))|(int64(uint64(F)>>(uint(D)%64))&C|int64(uint64(F)>>(uint(B)%64))&A|(int64(uint64(F)>>(uint(z)%64))&y|int64(uint64(F)>>(uint(x)%64))))^f*(k<<(uint(bw)%64)|k&bx<<(uint(by)%64)|(k&bz<<(uint(bA)%64)|k&bB<<(uint(bC)%64))|(int64(uint64(k)>>(uint(bC)%64))&bB|int64(uint64(k)>>(uint(bA)%64))&bz|(int64(uint64(k)>>(uint(by)%64))&bx|int64(uint64(k)>>(uint(bw)%64))))), f))
	R = c & an
	b8 = *(*int64)(unsafe.Add(a, uint32(b+R)))
	bD = b8 & -9187201950435737472
	if bD != 0 {
		a3 = R
		bF = bD
		goto O
	}
	a2 = R
	ao = 8
P:
	ap = (a2 + ao) & c
	b9 = *(*int64)(unsafe.Add(a, uint32(b+ap)))
	bE = b9 & -9187201950435737472
	if bE == 0 {
		a2 = ap
		ao = ao + 8
		goto P
	}
	a3 = ap
	bF = bE
O:
	a4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3) + a3) & c
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(b+a4))))
	if bQ < 0 {
		S = a4
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)))
	S = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ca&-9187201950435737472))) >> 3)
Q:
	if uint32((S-R^(h-R))&c) < 8 {
		goto R
	}
	a5 = b + S
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b+(S+-8)&c+8))) = uint8(a6)
	N = b + (S^-1)<<4
	if bR != 255 {
		goto S
	}
	a7 = 255
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a7)
	cb = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cc
d:
	if h != c {
		h = h + 1
		goto M
	}
	if uint32(c) < 8 {
		goto T
	}
	a9 = as
U:
	ba = a9
	goto u
L:
	if G == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, b, G)
	goto c
R:
	a8 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a8)
	goto d
S:
	cd = *(*int64)(unsafe.Add(a, uint32(L)))
	ce = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(L))) = ce
	*(*int64)(unsafe.Add(a, uint32(N))) = cd
	cf = *(*int64)(unsafe.Add(a, uint32(L)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cf
	goto N
T:
	a9 = c
	goto U
}
func Fn11013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, bB, I, d, G, aw, ax, bC, Z, bD, bE, ay, az, aa, bF, ab int32
	var bG, bH, ac, aA, ad, bI, aB, bJ, aC, bK, aD, aE, bL, N, aF, bM int32
	var ae, bN, aG, bO, af, bP, bQ, J, ag, bR, bS, bT, ah, aH, bU, bV int32
	var O, bW, aI, bX, aJ, bY, P, aK, bZ, aL, b0, ai, aM, aj, b1, aN int32
	var b2, aO, b3, aP, aQ, b4, Q, aR, b5, ak, b6, aS, b7, e, b8, f int32
	var b9, g, ca, cb, h, cc, i, cd, j, ce, cf, k, cg, l, ch, n int32
	var ci, aT, R, S, aU, al, o, aV, cj, ck, am, aW, cl, E, cm, cn int32
	var co, an, aX, cp, aY, cq, cr, T, aZ, ao, cs, a0, a1, ct, cu, cv int32
	var a2, cw, p, cx, q, cy, r, a3, cz, s, cA, t, cB, u, cC, U int32
	var a4, K, cD, cE, ap, a5, cF, cG, V, cH, a6, cI, a7, cJ, W, a8 int32
	var cK, a9, cL, v, cM, w, cN, x, cO, ba, H, X, aq, ar, cP, L int32
	var bb, cQ, cR, as, bc, cS, F, cT, cU, at, bd, cV, au, be, cW, bf int32
	var cX, cY, Y, bg, av, cZ, bh, b, c0, y, c1, z, c2, A, bi, c3 int32
	var B, c4, C, c5, D, c6 int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA int64
	c = 0
	bB = m.G0
	I = bB - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(G) < uint32(d) {
		b = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax == 0 {
		goto k
	}
	if aw&1 == 0 {
		goto l
	}
k:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bC != 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bD != 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	H = bE
	X = Z
c:
	if uint32(G) <= uint32(H) {
		bd = X
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aq) < uint32(H) {
		goto p
	}
	ar = aq
q:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = H
	bb = X
r:
	if ar == L {
		goto s
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+L))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64+cQ))))
	as = bb + cR
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bc) <= uint32(as) {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(cS+as<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if uint32(cT) < uint32(F) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if F == 0 {
		b = c
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(F) <= uint32(cU) {
		goto v
	}
u:
	at = L + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = at
	if G != at {
		L = at
		bb = F
		goto r
	}
	bd = F
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	b = c
a:
	m.G0 = I + 16
	return b
w:
	c5 = m.G0
	D = c5 - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19767312
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c4 = m.G0
	C = c4 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bA | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bA | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bi = 0
	c3 = m.G0
	B = c3 - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bi
	bz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bz | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bz | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c2 = m.G0
	A = c2 - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = au
	by = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = by | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = by | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c1 = m.G0
	z = c1 - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	bx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bx | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bx | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19620676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c0 = m.G0
	y = c0 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	bw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bw | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bw | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	H = d
	X = K
	goto c
A:
	cN = m.G0
	x = cN - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19767312
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cM = m.G0
	w = cM - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	bv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bv | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bv | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cL = m.G0
	v = cL - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	bu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bu | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bu | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19774924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = 0
	goto a
f:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(cD) < uint32(K) {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = int32(uint32(K)>>(uint(cE)%32)) + -2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a5) <= uint32(ap) {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cG != 0 {
		goto D
	}
	V = 0
E:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = cH + ap*12
	cI = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(cI) <= uint32(V) {
		goto d
	}
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = V + a7
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	W = *(*int32)(unsafe.Add(a, uint32(cJ+V<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a8) <= uint32(W) {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(cK+W<<2)))
	if uint32(d) < uint32(a9) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d - a9
	goto e
b:
	if uint32(G) <= uint32(R) {
		a4 = S
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = R
	aV = S
F:
	if uint32(al) <= uint32(o) {
		goto G
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aU+o))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64+cj))))
	am = aV + ck
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aW) <= uint32(am) {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(cl+am<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if uint32(cm) < uint32(E) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if E == 0 {
		b = c
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(cn) < uint32(E) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	co = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	an = int32(uint32(E)>>(uint(co)%32)) + -2
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aX) <= uint32(an) {
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = cp + an*12
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cq == 0 {
		goto K
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = *(*int32)(unsafe.Add(a, uint32(cr)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aZ) <= uint32(T) {
		goto L
	}
	ao = o + 1
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(cs+T<<2)))
	if uint32(ao) < uint32(a0) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao - a0
	b = c
	goto a
i:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	R = d
	S = J
	goto b
N:
	ch = m.G0
	n = ch - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19767312
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cg = m.G0
	l = cg - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	bo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bo | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bo | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cf = m.G0
	k = cf - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bn | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bn | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19774924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cd = m.G0
	j = cd - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19767312
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cc = m.G0
	i = cc - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	bm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bm | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bm | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cb = m.G0
	h = cb - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	bl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bl | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bl | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19774924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b9 = m.G0
	g = b9 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19767312
	ca = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b8 = m.G0
	f = b8 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	bk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bk | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bk | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b7 = m.G0
	e = b7 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bj | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bj | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19774924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bO != 1 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bP != 0 {
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	R = bQ
	S = af
	goto b
n:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = int32(uint32(Z)>>(uint(bH)%32)) + -2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(ac) {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = bI + ac*12
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(ad) < uint32(bJ) {
		goto ab
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aD = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aD
	H = aD
	X = Z
	goto c
m:
	if aw&1 == 0 {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if ay != 0 {
		K = ay
		goto f
	}
	ab = Fn12723(m, 2)
	a = m.M
	if ab == 0 {
		goto X
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bG)
	b = ab
	goto a
ac:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if az != 0 {
		K = az
		goto f
	}
	aa = Fn12723(m, 2)
	a = m.M
	if aa == 0 {
		goto Y
	}
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bF)
	b = aa
	goto a
ab:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ad + aE
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bL+ad<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aF) <= uint32(N) {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ae = bM + 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+N<<2)))
	if uint32(ae) < uint32(aG) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae - aG
	b = c
	goto a
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ai = int32(uint32(af)>>(uint(b0)%32)) + -2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aM) <= uint32(ai) {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = b1 + ai*12
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(aj) < uint32(b2) {
		goto ad
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aP = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aP
	R = aP
	S = af
	goto b
Z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if J != 0 {
		goto ae
	}
	ag = Fn12723(m, 2)
	a = m.M
	if ag == 0 {
		goto T
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bR)
	b = ag
	goto a
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(bS) < uint32(J) {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ah = int32(uint32(J)>>(uint(bT)%32)) + -2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) <= uint32(ah) {
		goto S
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bV != 0 {
		goto af
	}
	O = 0
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = bW + ah*12
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(bX) <= uint32(O) {
		goto i
	}
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = O + aJ
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bY+O<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aK) <= uint32(P) {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ+P<<2)))
	if uint32(d) < uint32(aL) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d - aL
	goto e
af:
	O = bU
	goto ag
ad:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aj + aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b4+aj<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aR) <= uint32(Q) {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ak = b5 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(b6+Q<<2)))
	if uint32(ak) < uint32(aS) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak - aS
	b = c
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	b = c
	goto a
ah:
	a4 = E
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = U
	if uint32(U) < uint32(G) {
		o = U
		aV = E
		goto F
	}
	goto ah
h:
	U = o + 1
	goto j
M:
	cB = m.G0
	u = cB - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19767312
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cA = m.G0
	t = cA - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	bt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bt | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bt | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a3 = 0
	cz = m.G0
	s = cz - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a3
	bs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bs | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bs | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cy = m.G0
	r = cy - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	br = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = br | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = br | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cx = m.G0
	q = cx - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	bq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bq | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bq | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19620676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cw = m.G0
	p = cw - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	bp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bp | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bp | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	m.T0[cu].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, I, ax+(ct+-1)&-8+8, aU, al, o, G)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	if cv == 0 {
		b = c
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(a2) <= uint32(o) {
		goto h
	}
	U = a2
	goto j
D:
	V = cF
	goto E
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	au = int32(uint32(F)>>(uint(cV)%32)) + -2
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(be) <= uint32(au) {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = cW + au*12
	cX = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if cX == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cY)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bg) <= uint32(Y) {
		goto x
	}
	av = L + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(cZ+Y<<2)))
	if uint32(av) < uint32(bh) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av - bh
	b = c
	goto a
p:
	ar = H
	goto q
}
func Fn11101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, b, c, e, g, a1, J, Z, r, aa, ab, K, ac, y, s, a2 int32
	var a3, ad, o, z, a4, a5, L, h, ae, a6, a7, a8, a9, ba, A, bb int32
	var af, ag, N, f, B, C, O, ah, p, ai, aj, D, ak, P, al, am int32
	var E, an, ao, ap, aq, ar, as, t, u, v, bc, bd, be, Q, R, S int32
	var F, bf, at, bg, bh, bi, G, T, bj, au, bk, bl, bm, av, aw, bn int32
	var bo, j, bp, bq, k, ax, ay, br, l, az, aA, U, aB, aC, bs, bt int32
	var aD, bu, n, bv, aE, aF, bw, bx, aG, by, bz, bA, bB, H, bC, bD int32
	var bE, bF, bG, bH, bI, aH, bJ, bK, d int32
	var V, aI, aJ, I, aK, W, aL, aM, i, aN, X, aO, aP, aQ, aR, aS int64
	var aT, aU, q, w, aV, aW, aX, aY, Y, x, aZ int64
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19623504, 10)
	a = m.M
	if a1 == 0 {
		goto m
	}
	d = 1
a:
	m.G0 = b + 48
	return d
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if J == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+319)))
	aa = r + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = ab & 31
	V = 32
	aI = base.I64_extend_i32_u(int32(4630)) << (uint(V) % 64)
	aJ = base.I64_extend_i32_u(b + 44)
	I = aI | aJ
	aK = base.I64_extend_i32_u(int32(4637))<<(uint(V)%64) | aJ
	W = base.I64_extend_i32_u(int32(4934)) << (uint(V) % 64)
	aL = W | base.I64_extend_i32_u(b+15)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aM = W
	o = 0
n:
	z = o << (uint(K) % 32)
	if uint32(J) < 3 {
		goto o
	}
	if o != 1 {
		L = o
		h = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	a4 = Fn8682(m, c, e, 19623514, b+16)
	a = m.M
	if a4 != 0 {
		goto d
	}
	L = 2
	h = int32(2) << (uint(ab) % 32)
g:
	if h == 0 {
		goto p
	}
	ae = base.B2i32(h == a3) | base.B2i32(h == a2)
	if uint32(h) <= uint32(ad) {
		goto q
	}
	if ae != 0 {
		goto r
	}
	a6 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19776218, 2)
	a = m.M
	if a6 == 0 {
		goto b
	}
	d = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4935))<<32 | base.I64_extend_i32_u(l0+344)
	bv = Fn8682(m, c, e, 17063575, b+16)
	a = m.M
	if bv == 0 {
		goto s
	}
	d = 1
	goto a
t:
	bu = m.G0
	n = bu - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	aY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aY | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aY | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19620924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI | base.I64_extend_i32_u(b+8)
	A = 1
	bb = Fn8682(m, c, e, 19623528, b+16)
	a = m.M
	if bb != 0 {
		d = A
		goto a
	}
	af = 1
	ag = L + af
	N = 0
	i = aM
	f = N
	B = N
	C = N
h:
	if uint32(r) < uint32(f) {
		goto u
	}
	O = f + h
	if uint32(s) <= uint32(O) {
		aD = O
		goto i
	}
	ah = O << 2
	p = *(*int32)(unsafe.Add(a, uint32(Z+ah)))
	if C&1 != 0 {
		goto v
	}
	aN = base.I64_extend_i32_u(f)
	X = base.I64_extend_i32_u(p)<<32 | aN<<8 | aN
	ai = f
w:
	aj = 0
	if f != r {
		goto x
	}
	q = X
	w = X
	t = aa
	u = aj
e:
	if B != 0 {
		goto y
	}
z:
	az = B + 1
	aA = base.I32_wrap_i64(int64(uint64(q) >> 32))
	U = base.I32_wrap_i64(q)
	aB = 255
	aC = base.I32_wrap_i64(int64(uint64(q) >> 8))
	if U&aB == aC&aB {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+14)
	bs = Fn8682(m, c, e, 16779201, b+16)
	a = m.M
	if bs != 0 {
		d = A
		goto a
	}
	i = w
	f = t
	B = az
	C = u
	goto h
d:
	d = 1
	goto a
o:
	if o != 1 {
		L = o
		h = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	a5 = Fn8682(m, c, e, 19623514, b+16)
	a = m.M
	if a5 != 0 {
		goto d
	}
	goto c
q:
	if ae != 0 {
		goto B
	}
	a9 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19776220, 2)
	a = m.M
	if a9 == 0 {
		goto b
	}
	d = 1
	goto a
r:
	a8 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19620672, 2)
	a = m.M
	if a8 == 0 {
		goto b
	}
	d = 1
	goto a
p:
	a7 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19776216, 2)
	a = m.M
	if a7 == 0 {
		goto b
	}
	d = 1
	goto a
B:
	ba = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19620674, 2)
	a = m.M
	if ba == 0 {
		goto b
	}
	goto d
i:
	goto t
j:
	if uint32(ag) < uint32(J) {
		aM = i
		o = ag
		goto n
	}
	goto c
k:
	br = m.G0
	l = br - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	aX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aX | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aX | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bq = m.G0
	k = bq - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	aW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aW | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aW | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19774924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bp = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
	a = m.M
	if bp != 0 {
		d = A
		goto a
	}
	goto z
D:
	v = 1
	bc = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, v)
	a = m.M
	if bc != 0 {
		d = v
		goto a
	}
	if uint32(ad) <= uint32(h+-1) {
		goto j
	}
	bd = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19623539, 10)
	a = m.M
	if bd != 0 {
		d = v
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = int32(uint32(be)>>(uint(K)%32)) + -2
	if uint32(y) <= uint32(Q) {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(ac+Q*12)+8))
	if R == 0 {
		goto f
	}
	S = int32(uint32(h)>>(uint(K)%32)) + -2
	if uint32(y) <= uint32(S) {
		goto E
	}
	F = ac + S*12
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bf != 0 {
		goto F
	}
	at = 0
	ax = at
	ay = at
	goto k
u:
	as = 0
	if C&1 == as {
		goto D
	}
	q = i
	w = i
	t = f
	u = as
	goto e
l:
	aT = base.I64_extend_i32_u(ao & 255)
	aU = 8
	q = aS | base.I64_extend_i32_u(ar)&255<<(uint(aU)%64) | aR
	w = aT<<(uint(aU)%64) | base.I64_extend_i32_u(aq)<<32 | aT
	t = ap
	u = 1
	goto e
v:
	if p != base.I32_wrap_i64(int64(uint64(i)>>32)) {
		ao = f
		aR = i & -4294967296
		ap = f + 1
		aq = p
		aS = i & 255
		ar = base.I32_wrap_i64(int64(uint64(i) >> 8))
		goto l
	}
	X = base.I64_extend_i32_u(p)<<32 | i&255 | base.I64_extend_i32_u(f<<8&65280)
	ai = base.I32_wrap_i64(i)
	goto w
x:
	aO = base.I64_extend_i32_u(ai) & 255
	aP = base.I64_extend_i32_u(p) << 32
	D = f
	ak = f
	P = Z + 4 + ah
G:
	if uint32(h+af+D) < uint32(s) {
		goto H
	}
	al = f + h + 1
	if uint32(al) < uint32(s) {
		goto I
	}
	am = al
J:
	aD = am
	goto i
K:
	ao = E
	aR = aP
	ap = D + 2
	aq = an
	aS = aO
	ar = ak
	goto l
L:
	aQ = aO | base.I64_extend_i32_u(r)<<8 | aP
	q = aQ
	w = aQ
	t = aa
	u = aj
	goto e
H:
	E = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if p != an {
		goto K
	}
	if r != E {
		D = E
		ak = E
		P = P + 4
		goto G
	}
	goto L
I:
	am = s
	goto J
E:
	bo = m.G0
	j = bo - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	aV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aV | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aV | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = 1
	bn = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, aw)
	a = m.M
	if bn != 0 {
		d = aw
		goto a
	}
	goto j
F:
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	bi = Fn8682(m, c, e, 16780778, b+16)
	a = m.M
	if bi != 0 {
		d = v
		goto a
	}
	if R == 1 {
		goto f
	}
	G = 1
	T = 4
M:
	bj = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
	a = m.M
	if bj != 0 {
		d = 1
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(au) <= uint32(G) {
		ax = G
		ay = au
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+T)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	bm = Fn8682(m, c, e, 16780778, b+16)
	a = m.M
	if bm != 0 {
		d = v
		goto a
	}
	av = G + 1
	if R != av {
		G = av
		T = T + 4
		goto M
	}
	goto f
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	bt = Fn8682(m, c, e, 16779204, b+16)
	a = m.M
	if bt != 0 {
		d = A
		goto a
	}
	i = w
	f = t
	B = az
	C = u
	goto h
s:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(base.B2i32(aE != aF))
	Y = base.I64_extend_i32_u(b + 44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4693))<<32 | Y
	bw = Fn8682(m, c, e, 17063406, b+16)
	a = m.M
	if bw != aF {
		d = 1
		goto a
	}
	x = base.I64_extend_i32_u(int32(4637)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+52)
	bx = Fn8682(m, c, e, 17063524, b+16)
	a = m.M
	if bx != 0 {
		d = 1
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aZ = x | Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	by = Fn8682(m, c, e, 17063503, b+16)
	a = m.M
	if by != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+320)
	bz = Fn11097(m, c, e, 17063444, b+16)
	a = m.M
	if bz != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+324)
	bA = Fn11097(m, c, e, 17063474, b+16)
	a = m.M
	if bA != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+56)
	bB = Fn11097(m, c, e, 17063422, b+16)
	a = m.M
	if bB != 0 {
		d = 1
		goto a
	}
	H = 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H << (uint(bC) % 32)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4855))<<32 | Y
	bD = Fn11097(m, c, e, 17063562, b+16)
	a = m.M
	if bD != 0 {
		d = H
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4936))<<32 | base.I64_extend_i32_u(l0+64)
	bE = Fn11097(m, c, e, 17063350, b+16)
	a = m.M
	if bE != 0 {
		d = H
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE != 0 {
		goto N
	}
	aH = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF*12 + (bG+aG)<<2 + bH + aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	bJ = Fn11097(m, c, e, 17063543, b+16)
	a = m.M
	if bJ != 0 {
		d = H
		goto a
	}
	bK = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775651, 2)
	a = m.M
	d = bK
	goto a
N:
	aH = bI
	goto O
}
func Fn11264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) {
	a := m.M
	var cI, b, a5, cJ, a6, cK, U, C, V, a7, D, cL, u, W, a8, cM int32
	var a9, X, cN, cO, cP, cQ, cR, cS, ba, Y, cT, bb, cU, cV, cW, Z int32
	var p, bc, bd, be, aa, E, ab, bf, ac, bg, bh, bi, cX, bj, cY, F int32
	var ad, bk, ae, G, cZ, v, af, bl, c0, bm, ag, c1, c2, c3, c4, c5 int32
	var c6, ah, bn, c7, H, c8, c, bo, c9, da, db, d, e, ai, dc, bp int32
	var l, bq, br, aj, dd, bs, bt, ak, de, bu, bv, al, df, bw, bx, am int32
	var dg, by, bz, an, dh, bA, bB, ao, di, bC, bD, ap, dj, bE, bF, aq int32
	var dk, bG, bH, ar, dl, bI, bJ, as, dm, bK, bL, at, dn, bM, bN, au int32
	var do, bO, bP, av, dp, bQ, bR, aw, dq, bS, bT, ax, dr, bU, bV, ay int32
	var ds, bW, bX, az, dt, f, g, bY, k, h, I, du, s, dv, bZ, b0 int32
	var J, aA, b1, b2, o, b3, q, dw, K, b4, aB, dx, t, b5, b6, b7 int32
	var x, y, z, dy, dz, aC, n, L, dA, r, A, b8, b9, ca, cb, aD int32
	var w, cc, cd, ce, cf, cg, ch, ci, N, cj, ck, dB, dC, cl, dD, dE int32
	var dF, dG, dH, dI, aE, dJ, dK, dL, dM, dN int32
	var dO, dP, aF, cm, dQ, dR, cn, O, dS, P, dT, dU, dV, aG, co, cp int64
	var dW, cq, aH, dX, dY, aI, cr, dZ, Q, cs, ct, d0, cu, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, i, j int64
	var a0, R, S, cv, cw, cx, d1, a1, a2, B, cy, d2, cz, d3, T, cA int64
	var d4, cB, d5, cC, a3, cD, cE, d6, cF, cG, a4, d7, d8, cH, d9, ea int64
	var eb, ec, ed, ee, ef, eg int64
	_ = dL
	cI = m.G0
	b = cI - 80
	m.G0 = b
	if l6 != 1 {
		goto o
	}
	if l7 != 0 {
		goto p
	}
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(a5)
	cJ = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cJ
	dO = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	bb = 1
q:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	dR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bb)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(cW)
f:
	if l5 != 0 {
		goto r
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dN = 2 - dM
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(dN)
r:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 80
	return
o:
	Z = (l4 + (l3 ^ -1)) & 15
	p = l3 + Z + 1
	if uint32(p) < uint32(l3) {
		goto g
	}
	if uint32(l2) < uint32(p) {
		goto g
	}
	bc = Z + 1
	bd = 3
	be = bc & bd
	if uint32(bd) <= uint32(Z) {
		goto s
	}
	co = 0
	bf = 0
t:
	cp = co
	ac = l1 + (bf + l3)
	bg = be
u:
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cq = cp*10 + dW&15
	bh = bg + -1
	if bh != 0 {
		cp = cq
		ac = ac + 1
		bg = bh
		goto u
	}
	aH = cq
v:
	if aH != 0 {
		goto w
	}
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bi)
	cX = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	dX = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	bo = 1
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bo)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(db)
	if uint32(l4) <= uint32(p) {
		goto f
	}
	d = p
y:
	if uint32(l2) < uint32(d) {
		goto z
	}
	e = l2
A:
	cu = 1
	if uint32(d) < uint32(l2) {
		goto B
	}
	a1 = cu
	aC = e
	a2 = 0
h:
	n = b + 8
	L = base.I32_wrap_i64(a1)
	dA = m.G0
	r = dA - 16
	m.G0 = r
	switch L {
	case 0:
		goto C
	case 1:
		goto c
	default:
	}
	if base.I32_popcnt(L) == 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A == 0 {
		goto c
	}
	b8 = (A + -1) & 1073741823
	b9 = b8 + 1
	ca = 3
	cb = b9 & ca
	B = base.I64_extend_i32_u(L)
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(b8) < uint32(ca) {
		ci = aD
		cD = 0
		goto E
	}
	w = aD
	cc = b9 & 2147483644
	cy = 0
F:
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	cz = d2*B + cy
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(cz)
	cd = w + 4
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(cd))))
	T = 32
	cA = d3*B + int64(uint64(cz)>>(uint(T)%64))
	*(*uint32)(unsafe.Add(a, uint32(cd))) = uint32(cA)
	ce = w + 8
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(ce))))
	cB = d4*B + int64(uint64(cA)>>(uint(T)%64))
	*(*uint32)(unsafe.Add(a, uint32(ce))) = uint32(cB)
	cf = w + 12
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(cf))))
	cC = d5*B + int64(uint64(cB)>>(uint(T)%64))
	*(*uint32)(unsafe.Add(a, uint32(cf))) = uint32(cC)
	a3 = int64(uint64(cC) >> (uint(T) % 64))
	cg = w + 16
	ch = cc + -4
	if ch != 0 {
		w = cg
		cc = ch
		cy = a3
		goto F
	}
	if cb == 0 {
		a4 = a3
		goto G
	}
	ci = cg
	cD = a3
E:
	N = ci
	cj = cb
	cE = cD
H:
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	cF = d6*B + cE
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(cF)
	cG = int64(uint64(cF) >> 32)
	ck = cj + -1
	if ck != 0 {
		N = N + 4
		cj = ck
		cE = cG
		goto H
	}
	a4 = cG
G:
	if a4 == 0 {
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != dB {
		cl = aD
		goto I
	}
	Fn11265(m, n)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = dC
I:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A + 1
	*(*int32)(unsafe.Add(a, uint32(cl+A<<2))) = base.I32_wrap_i64(a4)
c:
	m.G0 = r + 16
	aE = aC
	cH = a2
J:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dJ != 0 {
		goto K
	}
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(dK)
K:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	dL = 0
	eb = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	Fn11269(m, b+64, b+48, cH)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	if uint32(aE) < uint32(l4) {
		d = aE
		goto y
	}
	goto f
p:
	a6 = 0
	cK = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	dP = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	U = a6
	aF = l7
	C = 1
	V = a6
	a7 = 4
L:
	if C+-1 != U {
		ba = U
		Y = a7
		goto i
	}
	D = b + 64
	cL = m.G0
	u = cL - 16
	m.G0 = u
	W = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a9 = a8 << 1
	if uint32(W) < uint32(a9) {
		goto M
	}
	X = W
N:
	Fn11364(m, u+W, a8, cM, X)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cN != 1 {
		goto O
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, cO, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dQ
	bb = 2
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(Y+V))) = base.I32_wrap_i64(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	cm = int64(uint64(aF) >> 32)
	if base.B2i32(cm == 0) == 0 {
		U = ba
		aF = cm
		C = C + 1
		V = V + 4
		a7 = Y
		goto L
	}
	goto P
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ba = cS
	Y = cR
	goto i
M:
	X = a9
	goto N
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cQ
	m.G0 = u + 16
	goto Q
g:
	H = 19760372
	c8 = m.G0
	c = c8 - 32
	m.G0 = c
	if uint32(l2) < uint32(l3) {
		goto R
	}
	if uint32(l2) < uint32(p) {
		goto S
	}
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l3) <= uint32(p) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cn = 0
	aa = 0
U:
	O = 10
	E = l1 + l3 + aa
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	P = 15
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aG = (((cn*O+dS&P)*O+dT&P)*O+dU&P)*O + dV&P
	ab = aa + 4
	if bc&28 != ab {
		cn = aG
		aa = ab
		goto U
	}
	if be == 0 {
		aH = aG
		goto v
	}
	co = aG
	bf = ab
	goto t
w:
	bj = 0
	cY = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	dY = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	aI = aH
	F = 1
	ad = bj
	bk = 4
	ae = bj
V:
	if F+-1 != ae {
		ah = bk
		bn = ae
		goto j
	}
	G = b + 64
	cZ = m.G0
	v = cZ - 16
	m.G0 = v
	af = 4
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bm = bl << 1
	if uint32(af) < uint32(bm) {
		goto W
	}
	ag = af
X:
	Fn11364(m, v+af, bl, c0, ag)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c1 != 1 {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, c2, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c7
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	bo = 2
	goto x
j:
	*(*int32)(unsafe.Add(a, uint32(ah+ad))) = base.I32_wrap_i64(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cr = int64(uint64(aI) >> 32)
	if base.B2i32(cr == 0) == 0 {
		aI = cr
		F = F + 1
		ad = ad + 4
		bk = ah
		ae = bn
		goto V
	}
	goto Z
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = c5
	bn = c6
	goto j
W:
	ag = bm
	goto X
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c4
	m.G0 = v + 16
	goto aa
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ct = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ct | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ct | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	cs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cs | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cs | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = d
	goto A
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[140]))))
	if dc != 0 {
		goto ab
	}
	f = ai
	g = d
	i = 0
a:
	if f == 46 {
		goto e
	}
	if f == 69 {
		goto e
	}
	if f == 101 {
		goto e
	}
	bY = g - d
	if bY == 0 {
		a1 = cu
		aC = g
		a2 = i
		goto h
	}
	k = bY
	h = g
	j = i
b:
	a0 = 1
	R = 10
	I = k
ac:
	if I&1 == 0 {
		cv = a0
		goto ad
	}
	S = a0 * R
	if I == 1 {
		goto ae
	}
	cv = S
ad:
	a0 = cv
	R = R * R
	I = int32(uint32(I) >> 1)
	goto ac
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	aA = b + 64
	b1 = 2
	b2 = b1 + J
	if 536870911 <= uint32(b2) {
		goto af
	}
	o = J + 3
	b3 = o << 2
	q = Fn12727(m, b3, 1)
	a = m.M
	if q == 0 {
		goto ag
	}
	Fn11367(m, q, o, b0, J, b+48, b1)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(q+o<<2+-4)))
	if dw == 0 {
		goto ah
	}
	x = o
	y = o
	z = q
d:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aA))) = y
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dy != 0 {
		Fn12726(m, b0)
		a = m.M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dz
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	aE = bZ
	cH = cx
	goto J
ae:
	if uint64(S) < 4294967296 {
		a1 = S
		aC = h
		a2 = j
		goto h
	}
	cw = S
	bZ = h
	cx = j
	goto k
e:
	du = m.G0
	s = du - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19760264
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19760356
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn11145(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aJ = base.I64_extend_i32_u(ai) & 15
	bp = 1
	l = e - d
	if l == bp {
		k = bp
		h = e
		j = aJ
		goto b
	}
	bq = 1
	br = d + bq
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+br))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[140]))))
	if dd != bq {
		f = aj
		g = br
		i = aJ
		goto a
	}
	aK = aJ*10 + base.I64_extend_i32_u(aj)&15
	bs = 2
	if l == bs {
		k = bs
		h = e
		j = aK
		goto b
	}
	bt = d + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bt))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[140]))))
	if de != 1 {
		f = ak
		g = bt
		i = aK
		goto a
	}
	aL = aK*10 + base.I64_extend_i32_u(ak)&15
	bu = 3
	if l == bu {
		k = bu
		h = e
		j = aL
		goto b
	}
	bv = d + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bv))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[140]))))
	if df != 1 {
		f = al
		g = bv
		i = aL
		goto a
	}
	aM = aL*10 + base.I64_extend_i32_u(al)&15
	bw = 4
	if l == bw {
		k = bw
		h = e
		j = aM
		goto b
	}
	bx = d + 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bx))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[140]))))
	if dg != 1 {
		f = am
		g = bx
		i = aM
		goto a
	}
	aN = aM*10 + base.I64_extend_i32_u(am)&15
	by = 5
	if l == by {
		k = by
		h = e
		j = aN
		goto b
	}
	bz = d + 5
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bz))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[140]))))
	if dh != 1 {
		f = an
		g = bz
		i = aN
		goto a
	}
	aO = aN*10 + base.I64_extend_i32_u(an)&15
	bA = 6
	if l == bA {
		k = bA
		h = e
		j = aO
		goto b
	}
	bB = d + 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bB))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[140]))))
	if di != 1 {
		f = ao
		g = bB
		i = aO
		goto a
	}
	aP = aO*10 + base.I64_extend_i32_u(ao)&15
	bC = 7
	if l == bC {
		k = bC
		h = e
		j = aP
		goto b
	}
	bD = d + 7
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bD))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[140]))))
	if dj != 1 {
		f = ap
		g = bD
		i = aP
		goto a
	}
	aQ = aP*10 + base.I64_extend_i32_u(ap)&15
	bE = 8
	if l == bE {
		k = bE
		h = e
		j = aQ
		goto b
	}
	bF = d + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bF))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[140]))))
	if dk != 1 {
		f = aq
		g = bF
		i = aQ
		goto a
	}
	aR = aQ*10 + base.I64_extend_i32_u(aq)&15
	bG = 9
	if l == bG {
		k = bG
		h = e
		j = aR
		goto b
	}
	bH = d + 9
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bH))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[140]))))
	if dl != 1 {
		f = ar
		g = bH
		i = aR
		goto a
	}
	aS = aR*10 + base.I64_extend_i32_u(ar)&15
	bI = 10
	if l == bI {
		k = bI
		h = e
		j = aS
		goto b
	}
	bJ = d + 10
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bJ))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[140]))))
	if dm != 1 {
		f = as
		g = bJ
		i = aS
		goto a
	}
	aT = aS*10 + base.I64_extend_i32_u(as)&15
	bK = 11
	if l == bK {
		k = bK
		h = e
		j = aT
		goto b
	}
	bL = d + 11
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bL))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[140]))))
	if dn != 1 {
		f = at
		g = bL
		i = aT
		goto a
	}
	aU = aT*10 + base.I64_extend_i32_u(at)&15
	bM = 12
	if l == bM {
		k = bM
		h = e
		j = aU
		goto b
	}
	bN = d + 12
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bN))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[140]))))
	if do != 1 {
		f = au
		g = bN
		i = aU
		goto a
	}
	aV = aU*10 + base.I64_extend_i32_u(au)&15
	bO = 13
	if l == bO {
		k = bO
		h = e
		j = aV
		goto b
	}
	bP = d + 13
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bP))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[140]))))
	if dp != 1 {
		f = av
		g = bP
		i = aV
		goto a
	}
	aW = aV*10 + base.I64_extend_i32_u(av)&15
	bQ = 14
	if l == bQ {
		k = bQ
		h = e
		j = aW
		goto b
	}
	bR = d + 14
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bR))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[140]))))
	if dq != 1 {
		f = aw
		g = bR
		i = aW
		goto a
	}
	aX = aW*10 + base.I64_extend_i32_u(aw)&15
	bS = 15
	if l == bS {
		k = bS
		h = e
		j = aX
		goto b
	}
	bT = d + 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bT))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[140]))))
	if dr != 1 {
		f = ax
		g = bT
		i = aX
		goto a
	}
	aY = aX*10 + base.I64_extend_i32_u(ax)&15
	bU = 16
	if l == bU {
		k = bU
		h = e
		j = aY
		goto b
	}
	bV = d + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bV))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[140]))))
	if ds != 1 {
		f = ay
		g = bV
		i = aY
		goto a
	}
	aZ = aY*10 + base.I64_extend_i32_u(ay)&15
	bW = 17
	if l == bW {
		k = bW
		h = e
		j = aZ
		goto b
	}
	bX = d + 17
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bX))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[140]))))
	if dt != 1 {
		f = az
		g = bX
		i = aZ
		goto a
	}
	cw = 1000000000000000000
	bZ = d + 18
	cx = aZ*10 + base.I64_extend_i32_u(az)&15
	goto k
ai:
	Fn8633(m, 4, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(int32(uint32(o)>>2)) <= uint32(t) {
		x = t
		y = o
		z = q
		goto d
	}
	if uint32(o) < uint32(t) {
		goto aj
	}
	if t != 0 {
		goto ak
	}
	Fn12725(m, q)
	a = m.M
	b5 = 0
	x = b5
	y = b5
	z = 4
	goto d
ag:
	Fn8633(m, 4, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	K = b2 << 2
	b4 = J + 4
al:
	if K != -4 {
		goto am
	}
	t = 0
	goto l
an:
	if uint32(aB) <= uint32(o) {
		t = aB
		goto l
	}
	x = o
	y = o
	z = q
	goto d
am:
	aB = b4 + -1
	dx = *(*int32)(unsafe.Add(a, uint32(q+K)))
	if dx == 0 {
		K = K + -4
		b4 = aB
		goto al
	}
	goto an
ak:
	b6 = t << 2
	b7 = Fn12728(m, q, b6)
	a = m.M
	if b7 == 0 {
		goto ai
	}
	x = t
	y = t
	z = b7
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto c
D:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if dD == -1 {
		goto ao
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dE != 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dF
	d7 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(r))) = d7
n:
	dI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dI
	d8 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(n))) = d8
	goto c
m:
	Fn11368(m, r, n, 0, base.I32_ctz(L))
	a = m.M
	goto n
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if dH != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869184
	goto n
}
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, dN, b, bX, p, F, ar, bY, dO, bZ, b0, b1, as, dP, b2, dQ int32
	var Q, a2, b3, b4, dR, b5, b6, a3, a4, dS, dT, dU, dV, dW, at, y int32
	var au, ag, b7, b8, ae, dX, b9, dY, R, a5, ca, cb, dZ, cc, cd, a6 int32
	var a7, d0, d1, d2, d3, d4, av, d5, a8, c, x, s, ah, ce, a9, t int32
	var aw, ax, ay, cf, d6, d7, ba, d8, bb, cg, ch, d9, az, bc, ci, ea int32
	var bd, eb, be, ec, bf, ai, aA, ed, cj, aj, ee, J, ef, aB, aC, eg int32
	var d, eh, ei, bg, bh, ck, cl, ej, ek, K, bi, cm, el, cn, co, em int32
	var en, eo, ep, cp, G, bj, eq, S, er, aD, es, et, eu, cq, cr, cs int32
	var ct, aE, ev, ew, ex, ey, I, ez, cu, eA, T, bk, cv, cw, eB, cx int32
	var cy, bl, bm, eC, eD, eE, eF, eG, bn, cz, cA, eH, eI, U, cB, eJ int32
	var cC, cD, bo, eK, eL, eM, eN, cE, cF, eO, eP, eQ, V, cG, eR, cH int32
	var cI, bp, eS, eT, eU, eV, cJ, cK, eW, eX, eY, W, cL, eZ, cM, cN int32
	var bq, e0, e1, e2, e3, cO, cP, e4, e5, e6, X, cQ, e7, cR, cS, br int32
	var e8, e9, fa, fb, cT, cU, fc, fd, fe, Y, cV, ff, cW, cX, bs, fg int32
	var fh, fi, fj, cY, cZ, fk, fl, fm, Z, c0, fn, c1, c2, bt, fo, fp int32
	var fq, fr, c3, c4, aa, ab, z, L, c5, c6, q, A, ak, c7, fs, c8 int32
	var bu, c9, bv, da, B, bw, aF, ft, e, db, dc, dd, af, fu, de, fv int32
	var ac, bx, df, dg, fw, dh, di, by, bz, fx, fy, fz, fA, fB, fC, bA int32
	var dj, fD, dk, r, j, al, dl, bB, u, aG, aH, aI, dm, fE, fF, bC int32
	var fG, bD, dn, do, fH, aJ, bE, dp, fI, bF, fJ, bG, fK, bH, am, aK int32
	var fL, dq, an, fM, N, fN, aL, aM, fO, f, fP, fQ, bI, bJ, O, ad int32
	var aN, fR, g, bK, dr, bL, ds, H, bM, v, k, dt, du, ao, dv, bN int32
	var w, aO, aP, aQ, dw, fS, fT, bO, fU, bP, dx, dy, fV, aR, bQ, dz int32
	var fW, bR, fX, bS, fY, bT, ap, aS, fZ, dA, aq, f0, P, f1, aT, aU int32
	var f2, h, f3, f4, aV, f5, i, bU, bV int32
	var C, l, aW, dB, dC, f6, f7, f8, f9, aX, dD, dE, D, n, aY, dF int64
	var dG, aZ, dH, dI, E, o, a0, dJ, dK, a1, dL, dM int64
	bW = 0
	dN = m.G0
	b = dN - 48
	m.G0 = b
	bX = 1
	p = l3 + bX
	if uint32(l2) <= uint32(p) {
		bL = p
		ds = bX
		goto Y
	}
	F = p
	ar = 1
Z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[141]))))
	if dO == 0 {
		goto aa
	}
	bK = ar
ab:
	dr = F + 1
	if l2 != dr {
		F = dr
		ar = bK
		goto Z
	}
	bL = l2
	ds = bK
Y:
	if l5 == 0 {
		dt = bL
		du = 5
		goto w
	}
	H = bL
	bM = ds
ac:
	if uint32(H) < uint32(p) {
		goto x
	}
	if uint32(l2) < uint32(H) {
		goto x
	}
	v = l1 + p
	k = H - p
	if bM&1 == 0 {
		goto ad
	}
	bU = k
	bV = v
y:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
d:
	m.G0 = b + 48
	return
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(P+p) << 32
	goto d
x:
	aV = 19760736
	f5 = m.G0
	i = f5 - 32
	m.G0 = i
	if uint32(l2) < uint32(p) {
		goto ae
	}
	if uint32(l2) < uint32(H) {
		goto af
	}
	a1 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(p) <= uint32(H) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a1 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a1 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ao = b + 28
	if k == 0 {
		goto A
	}
	dv = k + -7
	if uint32(k) < uint32(dv) {
		goto ah
	}
	bN = dv
ai:
	w = 0
aj:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	aP = base.I32_extend8_s(aO)
	if aP < 0 {
		goto ak
	}
	if ((v+3)&-4-v-w)&3 != 0 {
		goto al
	}
	if uint32(bN) <= uint32(w) {
		ap = w
		goto B
	}
	aQ = w
am:
	dw = v + aQ
	fS = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if (fS|fT)&-2139062144 != 0 {
		ap = aQ
		goto B
	}
	bO = aQ + 8
	if uint32(bO) < uint32(bN) {
		aQ = bO
		goto am
	}
	ap = bO
B:
	if uint32(k) <= uint32(ap) {
		aq = ap
		goto f
	}
	aS = ap
an:
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(v+aS))))
	if fZ < 0 {
		aq = aS
		goto f
	}
	dA = aS + 1
	if k != dA {
		aS = dA
		goto an
	}
A:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
ao:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f0 != 1 {
		goto ap
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l5 == 0 {
		goto z
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if f1&1 != 0 {
		goto z
	}
	if uint32(P) <= uint32(k) {
		bU = P
		bV = v
		goto y
	}
	aT = 0
	aU = 19760436
	f2 = m.G0
	h = f2 - 32
	m.G0 = h
	if uint32(k) < uint32(aT) {
		goto aq
	}
	if uint32(k) < uint32(P) {
		goto ar
	}
	a0 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aT) <= uint32(P) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a0 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a0 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778123, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(dt) << 32
	goto d
aa:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[142]))))
	if bZ == 3 {
		bK = 0
		goto ab
	}
	switch bZ {
	default:
	case 1:
		H = F
		bM = ar
		goto ac
	case 2:
		goto at
	}
	dt = F
	du = 16
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	b0 = l2 - p
	b1 = 8192
	if uint32(b0) < uint32(b1) {
		goto au
	}
	as = b1
av:
	dP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(as) <= uint32(dP) {
		goto C
	}
	b2 = 1
	dQ = m.G0
	Q = dQ - 16
	m.G0 = Q
	a2 = as + 0
	if uint32(as) <= uint32(a2) {
		goto aw
	}
	b3 = 0
	Fn8633(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(p) <= uint32(F) {
		goto ax
	}
	O = F
	ad = p
m:
	aN = 19760420
	fR = m.G0
	g = fR - 32
	m.G0 = g
	if uint32(l2) < uint32(ad) {
		goto ay
	}
	if uint32(l2) < uint32(O) {
		goto az
	}
	aZ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ad) <= uint32(O) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aZ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aZ | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	as = b0
	goto av
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	dR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b5 = 8
	b6 = b4 << 1
	if uint32(a2) < uint32(b6) {
		goto aB
	}
	a3 = a2
aC:
	if uint32(a3) < uint32(b5) {
		goto aD
	}
	a4 = a3
aE:
	Fn11339(m, Q+4, b4, dR, a4, b2, b2)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if dS != 1 {
		goto aF
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, dT, dU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a3 = b6
	goto aC
aD:
	a4 = b5
	goto aE
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a4
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dV
	m.G0 = Q + 16
	goto C
ax:
	if !(uint32(F) <= uint32(l2)) {
		O = F
		ad = p
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	at = F
	y = ar
	au = p
	ag = dW
	b7 = bW
	b8 = bW
aG:
	ae = at - au
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ae) <= uint32(dX-ag) {
		goto aH
	}
	b9 = 1
	dY = m.G0
	R = dY - 16
	m.G0 = R
	a5 = ae + ag
	if uint32(ae) <= uint32(a5) {
		goto aI
	}
	ca = 0
	Fn8633(m, ca, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 51539607553
	goto d
aK:
	af = B - q
	fu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(af) <= uint32(fu-z) {
		goto aL
	}
	de = 1
	fv = m.G0
	ac = fv - 16
	m.G0 = ac
	bx = af + z
	if uint32(af) <= uint32(bx) {
		goto aM
	}
	df = 0
	Fn8633(m, df, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(b7)
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0))) = dd
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(db) << 32
	goto d
E:
	if uint32(B) < uint32(q) {
		goto aN
	}
	if uint32(B) <= uint32(l2) {
		goto aK
	}
aN:
	aF = 19760404
	ft = m.G0
	e = ft - 32
	m.G0 = e
	if uint32(l2) < uint32(q) {
		goto aO
	}
	if uint32(l2) < uint32(B) {
		goto aP
	}
	aX = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(q) <= uint32(B) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if l5 == 0 {
		db = bv
		dc = 5
		goto D
	}
	B = bv
	bw = da
	goto E
aR:
	bv = q
	da = c6
	goto F
aS:
	bv = l2
	da = bu
	goto F
n:
	c = a8 + ae
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = c
	x = at + 1
	if uint32(x) < uint32(l2) {
		goto aT
	}
	if l5 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836481
	goto d
G:
	if ae == 0 {
		a8 = av
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	base.MemoryCopy(m, d5+av, l1+au, ae)
	a8 = av
	goto n
aH:
	if at == au {
		a8 = ag
		goto n
	}
	av = ag
	goto G
aV:
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	av = d4
	goto G
aI:
	cb = *(*int32)(unsafe.Add(a, uint32(l4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cc = 8
	cd = cb << 1
	if uint32(a5) < uint32(cd) {
		goto aW
	}
	a6 = a5
aX:
	if uint32(a6) < uint32(cc) {
		goto aY
	}
	a7 = a6
aZ:
	Fn11339(m, R+4, cb, dZ, a7, b9, b9)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if d0 != 1 {
		goto a0
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	a6 = cd
	goto aX
aY:
	a7 = cc
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = d3
	m.G0 = R + 16
	goto aV
e:
	c5 = 1
	c6 = ab & c5
	q = aa + c5
	if uint32(l2) <= uint32(q) {
		goto aR
	}
	A = q
	ak = c6
a1:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[141]))))
	if fs == 0 {
		goto a2
	}
	bu = ak
a3:
	c9 = A + 1
	if l2 != c9 {
		A = c9
		ak = bu
		goto a1
	}
	goto aS
a4:
	fl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != fl {
		goto H
	}
	fm = m.G0
	Z = fm - 16
	m.G0 = Z
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c1 = c0 << 1
	c2 = 8
	if uint32(c2) < uint32(c1) {
		goto a5
	}
	bt = c2
a6:
	Fn11123(m, Z+4, c0, fn, bt)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fo != 1 {
		goto a7
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn8633(m, fp, fq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != fd {
		goto I
	}
	fe = m.G0
	Y = fe - 16
	m.G0 = Y
	cV = *(*int32)(unsafe.Add(a, uint32(l4)))
	ff = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cW = cV << 1
	cX = 8
	if uint32(cX) < uint32(cW) {
		goto a9
	}
	bs = cX
ba:
	Fn11123(m, Y+4, cV, ff, bs)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fg != 1 {
		goto bb
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, fh, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != e5 {
		goto J
	}
	e6 = m.G0
	X = e6 - 16
	m.G0 = X
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cR = cQ << 1
	cS = 8
	if uint32(cS) < uint32(cR) {
		goto bd
	}
	br = cS
be:
	Fn11123(m, X+4, cQ, e7, br)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if e8 != 1 {
		goto bf
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn8633(m, e9, fa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	eX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != eX {
		goto K
	}
	eY = m.G0
	W = eY - 16
	m.G0 = W
	cL = *(*int32)(unsafe.Add(a, uint32(l4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cM = cL << 1
	cN = 8
	if uint32(cN) < uint32(cM) {
		goto bh
	}
	bq = cN
bi:
	Fn11123(m, W+4, cL, eZ, bq)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if e0 != 1 {
		goto bj
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, e1, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != eP {
		goto L
	}
	eQ = m.G0
	V = eQ - 16
	m.G0 = V
	cG = *(*int32)(unsafe.Add(a, uint32(l4)))
	eR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cH = cG << 1
	cI = 8
	if uint32(cI) < uint32(cH) {
		goto bl
	}
	bp = cI
bm:
	Fn11123(m, V+4, cG, eR, bp)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if eS != 1 {
		goto bn
	}
	eT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn8633(m, eT, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	eH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != eH {
		goto M
	}
	eI = m.G0
	U = eI - 16
	m.G0 = U
	cB = *(*int32)(unsafe.Add(a, uint32(l4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cC = cB << 1
	cD = 8
	if uint32(cD) < uint32(cC) {
		goto bp
	}
	bo = cD
bq:
	Fn11123(m, U+4, cB, eJ, bo)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eK != 1 {
		goto br
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn11334(m, b+8, l1, l2, x)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cl == -1 {
		goto bt
	}
	if l5 == 0 {
		goto bu
	}
	if cl == 5 {
		goto bv
	}
bu:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ej
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
bw:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(J+p) << 32
	goto d
aT:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	switch ck + -34 {
	case 0, 13, 58:
		goto a4
	default:
		goto aJ
	case 64:
		goto a8
	case 68:
		goto bc
	case 76:
		goto bg
	case 80:
		goto bk
	case 82:
		goto bo
	case 83:
		goto bs
	}
aU:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y&1 == 0 {
		goto bx
	}
	bg = s
	bh = c
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
bx:
	ah = b + 28
	if c == 0 {
		goto O
	}
	ce = c + -7
	if uint32(c) < uint32(ce) {
		goto by
	}
	a9 = ce
bz:
	t = 0
bA:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	ax = base.I32_extend8_s(aw)
	if ax < 0 {
		goto bB
	}
	if ((s+3)&-4-s-t)&3 != 0 {
		goto bC
	}
	if uint32(a9) <= uint32(t) {
		ai = t
		goto P
	}
	ay = t
bD:
	cf = s + ay
	d6 = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if (d6|d7)&-2139062144 != 0 {
		ai = ay
		goto P
	}
	ba = ay + 8
	if uint32(ba) < uint32(a9) {
		ay = ba
		goto bD
	}
	ai = ba
P:
	if uint32(c) <= uint32(ai) {
		aj = ai
		goto g
	}
	aA = ai
bE:
	ed = int32(*(*int8)(unsafe.Add(a, uint32(s+aA))))
	if ed < 0 {
		aj = aA
		goto g
	}
	cj = aA + 1
	if c != cj {
		aA = cj
		goto bE
	}
O:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
bF:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ee != 1 {
		goto bG
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ef != 0 {
		goto bw
	}
	if uint32(J) <= uint32(c) {
		bg = s
		bh = J
		goto N
	}
	aB = 0
	aC = 19760436
	eg = m.G0
	d = eg - 32
	m.G0 = d
	if uint32(c) < uint32(aB) {
		goto bH
	}
	if uint32(c) < uint32(J) {
		goto bI
	}
	aW = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aB) <= uint32(J) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aW | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aW | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	a9 = 0
	goto bz
g:
	if uint32(aj) < uint32(c) {
		t = aj
		goto bA
	}
	goto O
bC:
	aj = t + 1
	goto g
bB:
	C = 1103806595072
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[143]))))
	switch d8 + -2 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
		l = C
	}
a:
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = l | base.I64_extend_i32_u(t)
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	goto bF
o:
	aj = bf + 1
	goto g
h:
	be = t + 2
	if uint32(c) <= uint32(be) {
		l = 0
		goto a
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(s+be))))
	if ec <= -65 {
		bf = be
		goto o
	}
	l = 2203318222848
	goto a
bN:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(s+ch))))
	switch aw + -240 {
	case 0:
		goto bO
	default:
	case 4:
		goto bP
	}
	if 2 < uint32((ax+15)&255) {
		l = C
		goto a
	}
	if bc < -64 {
		goto p
	}
	l = C
	goto a
bQ:
	az = int32(*(*int8)(unsafe.Add(a, uint32(s+cg))))
	switch aw + -224 {
	case 0:
		goto bR
	default:
	case 13:
		goto bS
	}
	if uint32((ax+31)&255) < 12 {
		goto bT
	}
	if ax&-2 != -18 {
		l = C
		goto a
	}
	if az < -64 {
		goto h
	}
	l = C
	goto a
bU:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(s+bb))))
	if -65 < d9 {
		l = C
		goto a
	}
	bf = bb
	goto o
bM:
	ch = t + 1
	if uint32(ch) < uint32(c) {
		goto bN
	}
	l = 0
	goto a
bL:
	cg = t + 1
	if uint32(cg) < uint32(c) {
		goto bQ
	}
	l = 0
	goto a
bK:
	bb = t + 1
	if uint32(bb) < uint32(c) {
		goto bU
	}
	l = 0
	goto a
bS:
	if -97 < az {
		l = C
		goto a
	}
	goto h
bR:
	if az&-32 == -96 {
		goto h
	}
	l = C
	goto a
bT:
	if az < -64 {
		goto h
	}
	l = C
	goto a
p:
	ci = t + 2
	if uint32(ci) < uint32(c) {
		goto bV
	}
	l = 0
	goto a
bP:
	if -113 < bc {
		l = C
		goto a
	}
	goto p
bO:
	if uint32((bc+112)&255) < 48 {
		goto p
	}
	l = C
	goto a
bV:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(s+ci))))
	if !(ea <= -65) {
		l = 2203318222848
		goto a
	}
	bd = t + 3
	if uint32(c) <= uint32(bd) {
		l = 0
		goto a
	}
	eb = int32(*(*int8)(unsafe.Add(a, uint32(s+bd))))
	if eb < -64 {
		bf = bd
		goto o
	}
	l = 3302829850624
	goto a
bG:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = ei
	bh = eh
	goto N
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aW | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aW | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	dC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dC | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	dB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dB | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(I) <= uint32(ez-c) {
		bn = c
		goto Q
	}
	cu = 1
	eA = m.G0
	T = eA - 16
	m.G0 = T
	bk = I + c
	if uint32(I) <= uint32(bk) {
		goto bW
	}
	cv = 0
	Fn8633(m, cv, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(K)
	I = 1
	goto i
bv:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cp = 1
	G = b + 28
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eq = m.G0
	S = eq - 16
	m.G0 = S
	if y&cp != 0 {
		goto bY
	}
	Fn8838(m, S+4, bj, c)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if er == 0 {
		goto bZ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if es == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 15
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aD + p
q:
	m.G0 = S + 16
	et = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cq == -1 {
		goto b1
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f9
	cs = cp
	ct = cq
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	aE = b + 8
	ev = *(*int32)(unsafe.Add(a, uint32(aE)))
	switch ev + -1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
r:
	goto d
bt:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if uint32(K) < 128 {
		goto bX
	}
	bi = K&63 | -128
	cm = int32(uint32(K) >> 6)
	if !(2048 <= uint32(K)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bi)
		el = cm | 192
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(el)
		I = 2
		goto i
	}
	cn = int32(uint32(K) >> 12)
	co = cm&63 | -128
	if !(65535 < uint32(K)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bi)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(co)
		em = cn | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(em)
		I = 3
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(co)
	en = cn&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(en)
	eo = int32(uint32(K)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(eo)
	I = 4
	goto i
bZ:
	f8 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto q
bY:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto q
b0:
	if !(uint32(c) < uint32(aD)) {
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = aD
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = bj
		*(*int32)(unsafe.Add(a, uint32(G))) = -1
		goto q
	}
	Fn8618(m, 0, aD, c, 19760436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ep
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	cr = 0
	cs = cr
	ct = cr
	goto b2
R:
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Fn12725(m, ey)
	a = m.M
	goto r
b4:
	ex = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if ex != 0 {
		goto R
	}
	goto r
b3:
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if ew == 0 {
		goto r
	}
	goto R
Q:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if I == 0 {
		goto b5
	}
	base.MemoryCopy(m, cz+bn, b+28, I)
b5:
	cA = bn + I
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cA
	aa = ek
	ab = 0
	z = cA
	L = cz
	goto e
b6:
	eG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bn = eG
	goto Q
bW:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)))
	eB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cx = 8
	cy = cw << 1
	if uint32(bk) < uint32(cy) {
		goto b7
	}
	bl = bk
b8:
	if uint32(bl) < uint32(cx) {
		goto b9
	}
	bm = bl
ca:
	Fn11339(m, T+4, cw, eB, bm, cu, cu)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eC != 1 {
		goto cb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, eD, eE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bl = cy
	goto b8
b9:
	bm = cx
	goto ca
cb:
	eF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eF
	m.G0 = T + 16
	goto b6
M:
	cE = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = 9
	*(*uint8)(unsafe.Add(a, uint32(cF+c))) = uint8(eO)
	aa = x
	ab = y
	z = cE
	L = cF
	goto e
bp:
	bo = cC
	goto bq
br:
	eN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bo
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eN
	m.G0 = U + 16
	goto M
L:
	cJ = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eW = 13
	*(*uint8)(unsafe.Add(a, uint32(cK+c))) = uint8(eW)
	aa = x
	ab = y
	z = cJ
	L = cK
	goto e
bl:
	bp = cH
	goto bm
bn:
	eV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bp
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eV
	m.G0 = V + 16
	goto L
K:
	cO = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	e4 = 10
	*(*uint8)(unsafe.Add(a, uint32(cP+c))) = uint8(e4)
	aa = x
	ab = y
	z = cO
	L = cP
	goto e
bh:
	bq = cM
	goto bi
bj:
	e3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bq
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = e3
	m.G0 = W + 16
	goto K
J:
	cT = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fc = 12
	*(*uint8)(unsafe.Add(a, uint32(cU+c))) = uint8(fc)
	aa = x
	ab = y
	z = cT
	L = cU
	goto e
bd:
	br = cR
	goto be
bf:
	fb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = br
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fb
	m.G0 = X + 16
	goto J
I:
	cY = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fk = 8
	*(*uint8)(unsafe.Add(a, uint32(cZ+c))) = uint8(fk)
	aa = x
	ab = y
	z = cY
	L = cZ
	goto e
a9:
	bs = cW
	goto ba
bb:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bs
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fj
	m.G0 = Y + 16
	goto I
H:
	c3 = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*uint8)(unsafe.Add(a, uint32(c4+c))) = uint8(ck)
	aa = x
	ab = y
	z = c3
	L = c4
	goto e
a5:
	bt = c1
	goto a6
a7:
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bt
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fr
	m.G0 = Z + 16
	goto H
a2:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[142]))))
	if c8 == 3 {
		bu = 0
		goto a3
	}
	switch c8 {
	default:
	case 1:
		B = A
		bw = ak
		goto E
	case 2:
		goto cc
	}
	db = A
	dc = 16
	goto D
cc:
	if uint32(A) < uint32(q) {
		O = A
		ad = q
		goto m
	}
	if uint32(A) <= uint32(l2) {
		at = A
		y = ak
		au = q
		ag = z
		b7 = ak
		b8 = A
		goto aG
	}
	O = A
	ad = q
	goto m
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	dE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dE | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	dD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dD | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	j = dk + af
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = j
	if bw&1 == 0 {
		goto cd
	}
	bI = j
	bJ = r
T:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	goto d
U:
	if af == 0 {
		goto ce
	}
	base.MemoryCopy(m, dj+bA, l1+q, af)
ce:
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dk = bA
	r = fD
	goto S
aL:
	if B == q {
		dk = z
		r = L
		goto S
	}
	bA = z
	dj = L
	goto U
cf:
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bA = fC
	dj = fB
	goto U
aM:
	dg = *(*int32)(unsafe.Add(a, uint32(l4)))
	fw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dh = 8
	di = dg << 1
	if uint32(bx) < uint32(di) {
		goto cg
	}
	by = bx
ch:
	if uint32(by) < uint32(dh) {
		goto ci
	}
	bz = by
cj:
	Fn11339(m, ac+4, dg, fw, bz, de, de)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if fx != 1 {
		goto ck
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn8633(m, fy, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	by = di
	goto ch
ci:
	bz = dh
	goto cj
ck:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bz
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fA
	m.G0 = ac + 16
	goto cf
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(N+p) << 32
	goto d
cd:
	al = b + 28
	if j == 0 {
		goto W
	}
	dl = j + -7
	if uint32(j) < uint32(dl) {
		goto cl
	}
	bB = dl
cm:
	u = 0
cn:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r+u))))
	aH = base.I32_extend8_s(aG)
	if aH < 0 {
		goto co
	}
	if ((r+3)&-4-r-u)&3 != 0 {
		goto cp
	}
	if uint32(bB) <= uint32(u) {
		am = u
		goto X
	}
	aI = u
cq:
	dm = r + aI
	fE = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(dm)))
	if (fE|fF)&-2139062144 != 0 {
		am = aI
		goto X
	}
	bC = aI + 8
	if uint32(bC) < uint32(bB) {
		aI = bC
		goto cq
	}
	am = bC
X:
	if uint32(j) <= uint32(am) {
		an = am
		goto j
	}
	aK = am
cr:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(r+aK))))
	if fL < 0 {
		an = aK
		goto j
	}
	dq = aK + 1
	if j != dq {
		aK = dq
		goto cr
	}
W:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fM != 1 {
		goto ct
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l5 == 0 {
		goto V
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if fN&1 != 0 {
		goto V
	}
	if uint32(N) <= uint32(j) {
		bI = N
		bJ = r
		goto T
	}
	aL = 0
	aM = 19760436
	fO = m.G0
	f = fO - 32
	m.G0 = f
	if uint32(j) < uint32(aL) {
		goto cu
	}
	if uint32(j) < uint32(N) {
		goto cv
	}
	aY = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aL) <= uint32(N) {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aY | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	bB = 0
	goto cm
j:
	if uint32(an) < uint32(j) {
		u = an
		goto cn
	}
	goto W
cp:
	an = u + 1
	goto j
co:
	D = 1103806595072
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[143]))))
	switch fG + -2 {
	case 0:
		goto cx
	case 1:
		goto cy
	case 2:
		goto cz
	default:
		n = D
	}
b:
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = n | base.I64_extend_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	goto cs
s:
	an = bH + 1
	goto j
k:
	bG = u + 2
	if uint32(j) <= uint32(bG) {
		n = 0
		goto b
	}
	fK = int32(*(*int8)(unsafe.Add(a, uint32(r+bG))))
	if fK <= -65 {
		bH = bG
		goto s
	}
	n = 2203318222848
	goto b
cA:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(r+do))))
	switch aG + -240 {
	case 0:
		goto cB
	default:
	case 4:
		goto cC
	}
	if 2 < uint32((aH+15)&255) {
		n = D
		goto b
	}
	if bE < -64 {
		goto t
	}
	n = D
	goto b
cD:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(r+dn))))
	switch aG + -224 {
	case 0:
		goto cE
	default:
	case 13:
		goto cF
	}
	if uint32((aH+31)&255) < 12 {
		goto cG
	}
	if aH&-2 != -18 {
		n = D
		goto b
	}
	if aJ < -64 {
		goto k
	}
	n = D
	goto b
cH:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(r+bD))))
	if -65 < fH {
		n = D
		goto b
	}
	bH = bD
	goto s
cz:
	do = u + 1
	if uint32(do) < uint32(j) {
		goto cA
	}
	n = 0
	goto b
cy:
	dn = u + 1
	if uint32(dn) < uint32(j) {
		goto cD
	}
	n = 0
	goto b
cx:
	bD = u + 1
	if uint32(bD) < uint32(j) {
		goto cH
	}
	n = 0
	goto b
cF:
	if -97 < aJ {
		n = D
		goto b
	}
	goto k
cE:
	if aJ&-32 == -96 {
		goto k
	}
	n = D
	goto b
cG:
	if aJ < -64 {
		goto k
	}
	n = D
	goto b
t:
	dp = u + 2
	if uint32(dp) < uint32(j) {
		goto cI
	}
	n = 0
	goto b
cC:
	if -113 < bE {
		n = D
		goto b
	}
	goto t
cB:
	if uint32((bE+112)&255) < 48 {
		goto t
	}
	n = D
	goto b
cI:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(r+dp))))
	if !(fI <= -65) {
		n = 2203318222848
		goto b
	}
	bF = u + 3
	if uint32(j) <= uint32(bF) {
		n = 0
		goto b
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(r+bF))))
	if fJ < -64 {
		bH = bF
		goto s
	}
	n = 3302829850624
	goto b
ct:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = fP
	bJ = fQ
	goto T
cw:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aY | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	dG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dG | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dG | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	dF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dF | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dF | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aZ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aZ | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	dI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dI | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dI | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	dH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dH | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dH | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bN = 0
	goto ai
f:
	if uint32(aq) < uint32(k) {
		w = aq
		goto aj
	}
	goto A
al:
	aq = w + 1
	goto f
ak:
	E = 1103806595072
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[143]))))
	switch fU + -2 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	default:
		o = E
	}
c:
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = o | base.I64_extend_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	goto ao
u:
	aq = bT + 1
	goto f
l:
	bS = w + 2
	if uint32(k) <= uint32(bS) {
		o = 0
		goto c
	}
	fY = int32(*(*int8)(unsafe.Add(a, uint32(v+bS))))
	if fY <= -65 {
		bT = bS
		goto u
	}
	o = 2203318222848
	goto c
cM:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(v+dy))))
	switch aO + -240 {
	case 0:
		goto cN
	default:
	case 4:
		goto cO
	}
	if 2 < uint32((aP+15)&255) {
		o = E
		goto c
	}
	if bQ < -64 {
		goto v
	}
	o = E
	goto c
cP:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(v+dx))))
	switch aO + -224 {
	case 0:
		goto cQ
	default:
	case 13:
		goto cR
	}
	if uint32((aP+31)&255) < 12 {
		goto cS
	}
	if aP&-2 != -18 {
		o = E
		goto c
	}
	if aR < -64 {
		goto l
	}
	o = E
	goto c
cT:
	fV = int32(*(*int8)(unsafe.Add(a, uint32(v+bP))))
	if -65 < fV {
		o = E
		goto c
	}
	bT = bP
	goto u
cL:
	dy = w + 1
	if uint32(dy) < uint32(k) {
		goto cM
	}
	o = 0
	goto c
cK:
	dx = w + 1
	if uint32(dx) < uint32(k) {
		goto cP
	}
	o = 0
	goto c
cJ:
	bP = w + 1
	if uint32(bP) < uint32(k) {
		goto cT
	}
	o = 0
	goto c
cR:
	if -97 < aR {
		o = E
		goto c
	}
	goto l
cQ:
	if aR&-32 == -96 {
		goto l
	}
	o = E
	goto c
cS:
	if aR < -64 {
		goto l
	}
	o = E
	goto c
v:
	dz = w + 2
	if uint32(dz) < uint32(k) {
		goto cU
	}
	o = 0
	goto c
cO:
	if -113 < bQ {
		o = E
		goto c
	}
	goto v
cN:
	if uint32((bQ+112)&255) < 48 {
		goto v
	}
	o = E
	goto c
cU:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(v+dz))))
	if !(fW <= -65) {
		o = 2203318222848
		goto c
	}
	bR = w + 3
	if uint32(k) <= uint32(bR) {
		o = 0
		goto c
	}
	fX = int32(*(*int8)(unsafe.Add(a, uint32(v+bR))))
	if fX < -64 {
		bT = bR
		goto u
	}
	o = 3302829850624
	goto c
ap:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bU = f3
	bV = f4
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a0 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a0 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	dK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dK | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dK | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	dJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dJ | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dJ | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a1 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a1 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dM | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dM | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dL | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, b, cv, v, J, ap, cw, h, cx, Y, K, cy, a7, aq, cz, a8 int32
	var cA, L, c, cB, ar, Z, a9, d, w, aa, ab, as, ba, cC, cD, x int32
	var N, at, cE, i, cF, ac, O, cG, bb, au, cH, bc, cI, y, bd, ad int32
	var be, bf, cJ, cK, z, P, av, cL, j, cM, ae, Q, cN, bg, aw, cO int32
	var bh, cP, R, bi, cQ, o, cR, af, ax, cS, bj, cT, bk, cU, cV, cW int32
	var cX, cY, bl, bm, bn, e, ay, cZ, c0, c1, c2, c3, c4, c5, c6, bo int32
	var c7, A, bp, c8, ag, bq, br, c9, da, B, S, az, db, k, dc, ah int32
	var T, dd, bs, aA, de, bt, df, C, bu, ai, bv, bw, dg, dh, D, U int32
	var aB, di, l, dj, aj, V, dk, bx, aC, dl, by, dm, W, bz, dn, p int32
	var do, ak, aD, dp, bA, dq, bB, g, bC, bD, bE, bF, aE, bG, aF, bH int32
	var dr, bI, ds, bJ, bK, bL, bM, aG, bN, dt, bO, aH, bP, bQ, aI, aJ int32
	var bR, X, al, bS, bT, bU, bV, du, dv, E, bW, F, bX, aK, dw, bY int32
	var bZ, b0, aL, b1, aM, n, aN, dx, dy, dz, dA, b2, dB, b3, dC, q int32
	var dD, G, aO, dE, dF, aP, dG, dH, b4, b5, b6, aQ, aR, dI, dJ, am int32
	var dK, r, aS, b7, dL, b8, aT, dM, dN, dO, dP, dQ, b9, ca, cb, dR int32
	var s, dS, H, aU, dT, dU, aV, dV, dW, cc, cd, ce, aW, aX, dX, dY int32
	var cf, t, dZ, I, aY, aZ, d0, d1, a0, d2, d3, cg, ch, ci, a1, a2 int32
	var cj, an, ck, cl, f, d4, a3, d5, ao, d6, u, a4, cm, d7, cn, a5 int32
	var d8, d9, ea, eb, ec, ed, co, cp, ee, ef, cq, cr, cs, a6, ct, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj int64
	cu = m.G0
	b = cu - 320
	m.G0 = b
	cv = m.G0
	v = cv - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(cw)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	if h == 0 {
		goto b
	}
	if uint32(h) < uint32(J) {
		goto G
	}
	if h == J {
		goto b
	}
H:
	Fn8634(m, ap, J, h, J, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L != 41 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cB != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ar == 0 {
		goto s
	}
	Z = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = a9 + Z*112
	w = d + 16
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ba + 2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
	ej = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ek
	cU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	el = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ep
	cV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	eq = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eq
	aI = cW
	aJ = Z
	bR = cX
	X = d
	al = -1
	bS = aa
	bT = ab
	bU = ba
	bV = as
M:
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(bR)
	eH = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eH
	du = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	eI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	dv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dv
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+80))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW == F {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+84))
	dw = Fn11568(m, l1)
	a = m.M
	if dw != 10 {
		goto N
	}
	if aK == -1 {
		goto O
	}
	bY = 1
	bZ = bY
	b0 = aK + bY
P:
	aL = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aL) {
		goto Q
	}
	aM = 1
t:
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = bZ
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = b0
	n = aM + bW
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto c
	}
	if uint32(n) < uint32(F) {
		goto R
	}
	if n == F {
		goto c
	}
S:
	Fn8634(m, aN, F, n, F, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if h == J {
		goto T
	}
	Y = ap + h
	K = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if K <= -1 {
		goto U
	}
	L = K & 255
d:
	m.G0 = v + 16
	goto I
G:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(ap+h))))
	if cx < -64 {
		goto H
	}
	goto b
V:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	L = a8<<6 | cA&63 | aq<<18&1835008
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(v+4)
	Fn8594(m, 16778016, v+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	a7 = cy & 63
	aq = K & 31
	if !(4294967263 < uint32(K)) {
		L = aq<<6 | a7
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	a8 = a7<<6 | cz&63
	if 4294967280 <= uint32(K) {
		goto V
	}
	L = a8 | aq<<12
	goto d
e:
	m.G0 = b + 320
	return
f:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ef + 1
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto W
	}
	cs = cr
	a6 = cq
X:
	Fn11578(m, a6)
	a = m.M
	ct = cs + -1
	if ct != 0 {
		cs = ct
		a6 = a6 + 8
		goto X
	}
W:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eg == 0 {
		goto e
	}
	Fn12726(m, cq)
	a = m.M
	goto e
u:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	da = m.G0
	B = da - 16
	m.G0 = B
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(db)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	if k == 0 {
		goto g
	}
	if uint32(k) < uint32(S) {
		goto Y
	}
	if k == S {
		goto g
	}
Z:
	Fn8634(m, az, S, k, S, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bq = -2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	br = bq
	goto u
ab:
	Fn8571(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c8 = m.G0
	ag = c8 - 16
	m.G0 = ag
	*(*int64)(unsafe.Add(a, uint32(ag))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ag+15)
	Fn8594(m, 16780778, ag, 19780112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bo = 0
	c7 = m.G0
	A = c7 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 19780108
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 40
	bp = 19778732
	Fn9160(m, bo, A+8, bp, A+12, bp, bo, A, 19780128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	er = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	if Z == 0 {
		goto aa
	}
	bl = -2
	bm = ar + bl
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	bn = 112
	e = a9 + bm*bn
	base.MemoryCopy(m, b+40, e, bn)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bl) <= uint32(ay) {
		br = ay
		goto u
	}
	eu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	ew = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(e)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(e)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eA
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c4
	eB = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	aI = c5
	aJ = ab
	bR = c6
	X = aa
	al = as
	bS = c1
	bT = c2
	bU = ay
	bV = c3
	goto M
s:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cD = m.G0
	x = cD - 16
	m.G0 = x
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(cE)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(N) {
		goto ae
	}
	if i == N {
		goto h
	}
af:
	Fn8634(m, at, N, i, N, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = ad + cC
	if uint32(be) < uint32(ad) {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bf == -1 {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cK = m.G0
	z = cK - 16
	m.G0 = z
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(cL)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	if j == 0 {
		goto j
	}
	if uint32(j) < uint32(P) {
		goto ag
	}
	if j == P {
		goto j
	}
ah:
	Fn8634(m, av, P, j, P, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if 2048 <= uint32(y) {
		goto aj
	}
	ad = 2
	goto i
ak:
	if 128 <= uint32(y) {
		goto ai
	}
	ad = 1
	goto i
h:
	if i == N {
		goto al
	}
	ac = at + i
	O = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if O <= -1 {
		goto am
	}
	y = O & 255
k:
	m.G0 = x + 16
	goto ak
ae:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(at+i))))
	if cF < -64 {
		goto af
	}
	goto h
an:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	y = bc<<6 | cI&63 | au<<18&1835008
	goto k
al:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(x+4)
	Fn8594(m, 16778016, x+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	bb = cG & 63
	au = O & 31
	if !(4294967263 < uint32(O)) {
		y = au<<6 | bb
		goto k
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	bc = bb<<6 | cH&63
	if 4294967280 <= uint32(O) {
		goto an
	}
	y = bc | au<<12
	goto k
aj:
	if uint32(y) < 65536 {
		goto ao
	}
	bd = 4
ap:
	ad = bd
	goto i
ao:
	bd = 3
	goto ap
aq:
	bi = c + 80
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	eh = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		ax = 1
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = Fn12723(m, o)
	a = m.M
	if af == 0 {
		goto ab
	}
	if o == 0 {
		ax = af
		goto v
	}
	base.MemoryCopy(m, af, cR, o)
	ax = af
v:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cS
	ei = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ei
	bj = 1
	cT = base.B2i32(R == 10)
	if R == 10 {
		goto ar
	}
	bk = bf + bj
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cJ + cT
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	goto f
j:
	if j == P {
		goto at
	}
	ae = av + j
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if Q <= -1 {
		goto au
	}
	R = Q & 255
l:
	m.G0 = z + 16
	goto aq
ag:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(av+j))))
	if cM < -64 {
		goto ah
	}
	goto j
av:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	R = bh<<6 | cP&63 | aw<<18&1835008
	goto l
at:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16778016, z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	bg = cN & 63
	aw = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = aw<<6 | bg
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	bh = bg<<6 | cO&63
	if 4294967280 <= uint32(Q) {
		goto av
	}
	R = bh | aw<<12
	goto l
ar:
	bk = bj
	goto as
m:
	bv = ai + c9
	if uint32(bv) < uint32(ai) {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bw == -1 {
		goto ax
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dh = m.G0
	D = dh - 16
	m.G0 = D
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(di)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	if l == 0 {
		goto n
	}
	if uint32(l) < uint32(U) {
		goto ay
	}
	if l == U {
		goto n
	}
az:
	Fn8634(m, aB, U, l, U, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if 2048 <= uint32(C) {
		goto aB
	}
	ai = 2
	goto m
aC:
	if 128 <= uint32(C) {
		goto aA
	}
	ai = 1
	goto m
g:
	if k == S {
		goto aD
	}
	ah = az + k
	T = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if T <= -1 {
		goto aE
	}
	C = T & 255
o:
	m.G0 = B + 16
	goto aC
Y:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(az+k))))
	if dc < -64 {
		goto Z
	}
	goto g
aF:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	C = bt<<6 | df&63 | aA<<18&1835008
	goto o
aD:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(B+4)
	Fn8594(m, 16778016, B+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bs = dd & 63
	aA = T & 31
	if !(4294967263 < uint32(T)) {
		C = aA<<6 | bs
		goto o
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bt = bs<<6 | de&63
	if 4294967280 <= uint32(T) {
		goto aF
	}
	C = bt | aA<<12
	goto o
aB:
	if uint32(C) < 65536 {
		goto aG
	}
	bu = 4
aH:
	ai = bu
	goto m
aG:
	bu = 3
	goto aH
w:
	if aa == 0 {
		goto aI
	}
	aH = ab
	bP = aa
aJ:
	Fn11578(m, aH)
	a = m.M
	bQ = bP + -1
	if bQ != 0 {
		aH = aH + 8
		bP = bQ
		goto aJ
	}
aI:
	if as == 0 {
		goto f
	}
	Fn12726(m, ab)
	a = m.M
	goto f
aK:
	Fn8571(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bz = c + 80
	dn = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dn
	eF = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eF
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		aD = 1
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = Fn12723(m, p)
	a = m.M
	if ak == 0 {
		goto aK
	}
	if p == 0 {
		aD = ak
		goto x
	}
	base.MemoryCopy(m, ak, do, p)
	aD = ak
x:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dp
	eG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eG
	bA = 1
	dq = base.B2i32(W == 10)
	if W == 10 {
		goto aM
	}
	bB = bw + bA
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dg + dq
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	if br != -1 {
		goto w
	}
	g = b + 40
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC == -1 {
		goto aO
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bE == 0 {
		goto aP
	}
	bF = bE
	aE = bD
aQ:
	Fn11578(m, aE)
	a = m.M
	bG = bF + -1
	if bG != 0 {
		bF = bG
		aE = aE + 8
		goto aQ
	}
aP:
	if bC == 0 {
		goto aR
	}
	Fn12725(m, bD)
	a = m.M
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aF < 0 {
		goto aS
	}
	bH = 1
aT:
	switch bH {
	case 0:
		goto p
	case 1:
		goto aU
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if dr == 0 {
		goto p
	}
	bI = 44
aV:
	ds = *(*int32)(unsafe.Add(a, uint32(g+bI)))
	Fn12725(m, ds)
	a = m.M
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+80))
	Fn11578(m, bJ)
	a = m.M
	bO = bJ
aW:
	Fn12725(m, bO)
	a = m.M
aX:
	goto w
n:
	if l == U {
		goto aY
	}
	aj = aB + l
	V = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if V <= -1 {
		goto aZ
	}
	W = V & 255
q:
	m.G0 = D + 16
	goto aL
ay:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(aB+l))))
	if dj < -64 {
		goto az
	}
	goto n
a0:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	W = by<<6 | dm&63 | aC<<18&1835008
	goto q
aY:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(D+4)
	Fn8594(m, 16778016, D+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	bx = dk & 63
	aC = V & 31
	if !(4294967263 < uint32(V)) {
		W = aC<<6 | bx
		goto q
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	by = bx<<6 | dl&63
	if 4294967280 <= uint32(V) {
		goto a0
	}
	W = by | aC<<12
	goto q
aM:
	bB = bA
	goto aN
aO:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bL == 0 {
		goto a1
	}
	bM = bL
	aG = bK
a2:
	Fn11578(m, aG)
	a = m.M
	bN = bM + -1
	if bN != 0 {
		bM = bN
		aG = aG + 8
		goto a2
	}
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dt == 0 {
		goto aX
	}
	bO = bK
	goto aW
aU:
	if aF == 0 {
		goto p
	}
	bI = 40
	goto aV
aS:
	bH = aF ^ -2147483648
	goto aT
a3:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dz
	eK = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = eK
	if al == -1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aJ
	eL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	dA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dA
	b2 = l2 + 24
	eM = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = eM
	dB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = al
	b3 = b + 8
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch dC {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	q = Fn12722(m, 36)
	a = m.M
	if q == 0 {
		goto a7
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = dD
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eQ
	aQ = q
	aR = 11
y:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != al {
		b9 = aJ
		goto z
	}
	am = b + 212
	dK = m.G0
	r = dK - 16
	m.G0 = r
	aS = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b8 = b7 << 1
	if uint32(aS) < uint32(b8) {
		goto a8
	}
	aT = aS
a9:
	Fn12063(m, r+aS, b7, dL, aT, 4, 8)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dM != 1 {
		goto ba
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, dN, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto a3
O:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if bX != -1 {
		bZ = bX + 1
		b0 = aK
		goto P
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if !(2048 <= uint32(aL)) {
		aM = 2
		goto t
	}
	if uint32(aL) < 65536 {
		goto bb
	}
	b1 = 4
bc:
	aM = b1
	goto t
bb:
	b1 = 3
	goto bc
c:
	if n == F {
		goto a
	}
	dy = int32(*(*int8)(unsafe.Add(a, uint32(aN+n))))
	if -1 < dy {
		goto a
	}
	goto a
R:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(aN+n))))
	if dx < -64 {
		goto S
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(an))) = ck
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cl
	Fn11578(m, aI)
	a = m.M
	Fn12726(m, aI)
	a = m.M
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto bd
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d4
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f))) = fc
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = an
	fd = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = ff
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3 != d5 {
		goto B
	}
	ao = b + 40
	d6 = m.G0
	u = d6 - 16
	m.G0 = u
	a4 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cn = cm << 1
	if uint32(a4) < uint32(cn) {
		goto be
	}
	a5 = a4
bf:
	Fn12063(m, u+a4, cm, d7, a5, 4, 8)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d8 != 1 {
		goto bg
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, d9, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cj = Fn12723(m, 8)
	a = m.M
	if cj != 0 {
		an = cj
		ck = a1
		cl = a2
		goto A
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn12726(m, cg)
	a = m.M
	a1 = ch
	a2 = ci
	goto r
bh:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cg = a0
	ch = d3
	ci = d2
	goto C
bi:
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn11121(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	I = Fn12723(m, 24)
	a = m.M
	if I == 0 {
		goto bi
	}
	aY = b + 224
	e5 = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(I))) = e7
	aZ = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d0 == aZ {
		a1 = aZ
		a2 = I
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cg = d1
	ch = aZ
	ci = I
	goto C
bm:
	t = Fn12723(m, 36)
	a = m.M
	if t == 0 {
		goto bj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dZ
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(t))) = e4
	a1 = 10
	a2 = t
	goto r
a4:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch dR {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	s = Fn12722(m, 36)
	a = m.M
	if s == 0 {
		goto bp
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = dS
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(s))) = eX
	aW = s
	aX = 11
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	cf = Fn12723(m, 8)
	a = m.M
	if cf == 0 {
		goto bk
	}
	an = cf
	ck = dY
	cl = dX
	goto A
E:
	Fn12725(m, b4)
	a = m.M
	aQ = b5
	aR = b6
	goto y
a6:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aP)))
	b4 = aP
	b5 = dG
	b6 = dH
	goto E
bq:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	G = Fn12722(m, 24)
	a = m.M
	if G == 0 {
		goto bq
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(G))) = eT
	aO = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dE == aO {
		aQ = G
		aR = aO
		goto y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = dF
	b5 = G
	b6 = aO
	goto E
z:
	ca = b9 + X<<3
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(ca))) = dJ
	cb = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cb
	switch cb {
	case 0:
		goto bl
	case 1:
		goto bh
	default:
		goto bm
	}
br:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	b9 = dQ
	goto z
a8:
	aT = b8
	goto a9
ba:
	dP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = aT
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dP
	m.G0 = r + 16
	goto br
F:
	Fn12725(m, cc)
	a = m.M
	aW = cd
	aX = ce
	goto D
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = aV
	cd = dV
	ce = dW
	goto F
bs:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	H = Fn12722(m, 24)
	a = m.M
	if H == 0 {
		goto bs
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(H))) = e0
	aU = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dT == aU {
		aW = H
		aX = aU
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = dU
	cd = H
	ce = aU
	goto F
bd:
	Fn11121(m, 72, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fi
	ec = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+44))
	co = ed + a3<<3
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(co))) = 9
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3 + cp
	fj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fj
	ee = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ee + cp
	goto e
be:
	a5 = cn
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = eb
	m.G0 = u + 16
	goto B
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, bV, b, bW, bX, bY, n, aG, aH, k, aI, o, p, aJ, l, aK int32
	var q, z, bZ, A, aL, aM, aN, g, aO, U, aP, r, B, d, aQ, aR int32
	var aS, aT, s, aU, h, V, W, X, aV, aW, t, aX, aY, C, D, E int32
	var Y, Z, aa, aZ, a0, u, F, a1, ab, a2, a3, v, G, a4, ac, w int32
	var H, a5, x, a6, ad, a7, a8, c, e, a9, ba, bb, b0, bc, b1, bd int32
	var b2, be, b3, bf, b4, bg, b5, bh, bi, b6, b7, y, b8, bj, bk, bl int32
	var bm, ae, bn, b9, bo, bp, af, bq, ca, I, cb, br, bs, cc, ag, cd int32
	var ce, cf, cg, ah, ai, bt, ch, ci, bu, bv, bw, bx, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, by, bz, bA int32
	var ct, cu, cv, cw, J, K, f, bB, aj, ak, cx, bC, al, am, cy, L int64
	var bD, bE, an, ao, N, bF, bG, ap, aq, cz, cA, cB, cC, cD, cE, cF int64
	var ar, as, at, bH, cG, cH, cI, cJ, cK, cL, cM, cN, bI, O, bJ, au int64
	var av, cO, bK, P, bL, aw, ax, cP, bM, Q, bN, ay, az, cQ, R, bO int64
	var bP, aA, aB, cR, cS, cT, cU, S, bQ, bR, aC, aD, cV, cW, cX, cY int64
	var bS, T, bT, aE, aF, cZ, i, c0, c1, c2, c3, bU, c4, c5, c6, c7 int64
	var c8, c9, da, db int64
	j = 0
	bV = m.G0
	b = bV - 848
	m.G0 = b
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bW&1 == j {
		goto t
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cw
u:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+313)))
	if bX&819 == 0 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	if bY == 1 {
		goto v
	}
	n = 128
w:
	aG = b + 144
	aH = b + 528 + int32(uint32(n&128)>>3)
	K = *(*int64)(unsafe.Add(a, uint32(aH)))
	f = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	k = n & 126
	if k&64 == 0 {
		goto x
	}
	aj = int64(uint64(f) >> (uint(base.I64_extend_i32_u(k+-64)) % 64))
	ak = 0
c:
	*(*int64)(unsafe.Add(a, uint32(aG))) = aj
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ak
	cx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if cx&1 == 0 {
		goto d
	}
	if n&255 == 254 {
		goto y
	}
	aI = b + 128
	o = k | 1
	if o&64 == 0 {
		goto z
	}
	al = int64(uint64(f) >> (uint(base.I64_extend_i32_u(o+-64)) % 64))
	am = 0
e:
	*(*int64)(unsafe.Add(a, uint32(aI))) = al
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = am
	cy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if base.B2i32(cy&1 == 0) == 0 {
		n = n + 2
		goto w
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 177
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 19772220
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 43
A:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bz + -1
	if bz != 1 {
		goto a
	}
	Fn11676(m, l2+16)
	a = m.M
	if l2 == -1 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bA + -1
	if bA != 1 {
		goto a
	}
	Fn12725(m, l2)
	a = m.M
a:
	m.G0 = b + 848
	return
t:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	goto u
b:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+90))))
	if bZ == 0 {
		goto B
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	cM = *(*int64)(unsafe.Add(a, uint32(b+176)))
	cN = *(*int64)(unsafe.Add(a, uint32(b+184)))
	if cK|cL|(cM|cN) == 0 {
		a4 = j
		goto f
	}
	A = 0
	aL = j
C:
	aM = 256
	if uint32(aM) < uint32(A) {
		goto D
	}
	aN = aM
E:
	g = A + 1
F:
	if 0-aN+g == 1 {
		a4 = aL
		goto f
	}
	aO = b + 80
	U = g + -1
	aP = b + 160 + int32(uint32(U)>>3)&536870896
	bI = *(*int64)(unsafe.Add(a, uint32(aP)))
	O = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	r = U & 127
	if r&64 == 0 {
		goto G
	}
	au = int64(uint64(O) >> (uint(base.I64_extend_i32_u(r+-64)) % 64))
	av = 0
g:
	*(*int64)(unsafe.Add(a, uint32(aO))) = au
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = av
	B = g + 1
	cO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if cO&1 == 0 {
		g = B
		goto F
	}
	d = g + 0
	aQ = 255
	if uint32(g+-1) <= 254 {
		goto H
	}
	Y = d
	Z = aQ
	aa = d
h:
	aZ = b + 32
	R = 1
	bO = 0
	a0 = g + -2
	u = a0 & 127
	if u&64 == 0 {
		goto I
	}
	aA = 0
	aB = R << (uint(base.I64_extend_i32_u(u+-64)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aA
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = aB
	F = b + 192 + int32(uint32(a0&128)>>3)
	cR = *(*int64)(unsafe.Add(a, uint32(F)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(F))) = cR | cS
	cT = *(*int64)(unsafe.Add(a, uint32(F)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cT | cU
	a1 = Y
	ab = Z
	a2 = aa
J:
	a3 = b + 16
	S = 1
	bQ = 0
	v = ab & 127
	if v&64 == 0 {
		goto K
	}
	aC = 0
	aD = S << (uint(base.I64_extend_i32_u(v+-64)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(a3))) = aC
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = aD
	G = b + 192 + int32(uint32(ab&128)>>3)
	cV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cV | cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cX | cY
	A = a1
	aL = a2
	goto C
y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 0 <= cF {
		goto d
	}
	goto b
v:
	p = 128
L:
	aJ = b + 112
	L = 1
	bD = 0
	l = p & 126
	if l&64 == 0 {
		goto M
	}
	an = 0
	ao = L << (uint(base.I64_extend_i32_u(l+-64)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = an
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ao
	aK = b + 96
	N = 1
	bF = 0
	q = l | 1
	if q&64 == 0 {
		goto N
	}
	ap = 0
	aq = N << (uint(base.I64_extend_i32_u(q+-64)) % 64)
l:
	*(*int64)(unsafe.Add(a, uint32(aK))) = ap
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = aq
	z = b + 528 + int32(uint32(p)>>3)&16
	cz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	cB = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cz | (cA | cB)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	cE = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cC | (cD | cE)
	if p&255 != 254 {
		p = p + 2
		goto L
	}
	goto b
x:
	if k == 0 {
		aj = K
		ak = f
		goto c
	}
	bB = base.I64_extend_i32_u(k)
	aj = f<<(uint(base.I64_extend_i32_u(64-k))%64) | int64(uint64(K)>>(uint(bB)%64))
	ak = int64(uint64(f) >> (uint(bB) % 64))
	goto c
z:
	if o == 0 {
		al = K
		am = f
		goto e
	}
	bC = base.I64_extend_i32_u(o)
	al = f<<(uint(base.I64_extend_i32_u(64-o))%64) | int64(uint64(K)>>(uint(bC)%64))
	am = int64(uint64(f) >> (uint(bC) % 64))
	goto e
M:
	if l == 0 {
		an = L
		ao = bD
		goto k
	}
	bE = base.I64_extend_i32_u(l)
	an = L << (uint(bE) % 64)
	ao = int64(uint64(L)>>(uint(base.I64_extend_i32_u(64-l))%64)) | bD<<(uint(bE)%64)
	goto k
N:
	if q == 0 {
		ap = N
		aq = bF
		goto l
	}
	bG = base.I64_extend_i32_u(q)
	ap = N << (uint(bG) % 64)
	aq = int64(uint64(N)>>(uint(base.I64_extend_i32_u(64-q))%64)) | bF<<(uint(bG)%64)
	goto l
m:
	bx = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+90))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cm&bx == 0 {
		bU = 0
		goto O
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c3
	bU = 1
O:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+92)))
	by = 256
	base.MemoryCopy(m, l0+96, b+560, by)
	base.MemoryCopy(m, l0+352, b+272, by)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 32 - base.I32_clz(bi+bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = l2
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(cs)
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(l0)+90)) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bq
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bu
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+632)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+624)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+616)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+608)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = db
	goto a
n:
	bu = bh
	bv = j
	bw = j
	goto m
P:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+527)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	b7 = m.G0
	y = b7 - 16
	m.G0 = y
	if b6&1 == 0 {
		bk = 24
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	bj = 24
	bk = b8*bj + bj
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+336))
	Fn11555(m, y+8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + -1
	if bn != 1 {
		goto R
	}
	Fn9792(m, ae, bm)
	a = m.M
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	m.G0 = y + 16
	bo = 1
	bp = bl*5 + b9<<2 + 9
	af = int32(int64(int32(20)<<(uint(32-base.I32_clz(bi&255+bo))%32))+int64(bl*12)) + bk + bm*3 + bp + bp<<(uint(bo)%32) + 100
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bq != 1 {
		I = 2097152
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	I = ca
S:
	if uint32(af) <= uint32(I) {
		br = I
		goto T
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	if cb != 1 {
		goto U
	}
	br = af
T:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+352)))
	base.MemoryFill(m, b+560, int32(0), int32(256))
	cc = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+573)) = uint8(cc)
	i = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	ag = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+616)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+625)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+633)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+641)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+649)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+657)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+665)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+673)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+681)) = uint16(ag)
	cd = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+570)) = uint8(cd)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+655)) = uint8(ce)
	switch bs + -10 {
	case 0, 3:
		goto V
	default:
	}
	cf = 5
	*(*uint8)(unsafe.Add(a, uint32(b+560+bs))) = uint8(cf)
V:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if ah == 255 {
		goto n
	}
	if ah == 2 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt + 1
	if bt <= -1 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bu = ai
	bv = ci
	bw = ch
	goto m
B:
	a8 = 0
	base.MemoryFill(m, b+272, a8, int32(256))
	c = a8
W:
	e = b + 272 + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	a9 = 7
	ba = c + a9
	*(*uint8)(unsafe.Add(a, uint32(e+a9))) = uint8(ba)
	bb = 6
	b0 = c + bb
	*(*uint8)(unsafe.Add(a, uint32(e+bb))) = uint8(b0)
	bc = 5
	b1 = c + bc
	*(*uint8)(unsafe.Add(a, uint32(e+bc))) = uint8(b1)
	bd = 4
	b2 = c + bd
	*(*uint8)(unsafe.Add(a, uint32(e+bd))) = uint8(b2)
	be = 3
	b3 = c + be
	*(*uint8)(unsafe.Add(a, uint32(e+be))) = uint8(b3)
	bf = 2
	b4 = c + bf
	*(*uint8)(unsafe.Add(a, uint32(e+bf))) = uint8(b4)
	bg = 1
	b5 = c + bg
	*(*uint8)(unsafe.Add(a, uint32(e+bg))) = uint8(b5)
	if ba != 255 {
		c = c + 8
		goto W
	}
	bh = j
	goto o
f:
	ac = 0
	base.MemoryFill(m, b+272, ac, int32(256))
	w = ac
	H = ac
X:
	a5 = b + 192 + int32(uint32(w)>>3)&16
	bS = *(*int64)(unsafe.Add(a, uint32(a5)))
	T = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	x = w & 127
	if x&64 == 0 {
		goto Y
	}
	aE = int64(uint64(T) >> (uint(base.I64_extend_i32_u(x+-64)) % 64))
	aF = 0
p:
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	cZ = *(*int64)(unsafe.Add(a, uint32(b)))
	if cZ&1 == 0 {
		ad = H
		goto Z
	}
	a6 = 255
	if H&a6 == a6 {
		goto aa
	}
	ad = H + 1
Z:
	*(*uint8)(unsafe.Add(a, uint32(b+273+w))) = uint8(ad)
	a7 = w + 1
	if a7 != 255 {
		w = a7
		H = ad
		goto X
	}
	bh = a4
	goto o
D:
	aN = A
	goto E
G:
	if r == 0 {
		au = bI
		av = O
		goto g
	}
	bJ = base.I64_extend_i32_u(r)
	au = O<<(uint(base.I64_extend_i32_u(64-r))%64) | int64(uint64(bI)>>(uint(bJ)%64))
	av = int64(uint64(O) >> (uint(bJ) % 64))
	goto g
H:
	aR = 64
	aS = b + aR
	aT = b + 160 + int32(uint32(d)>>3)&536870896
	bK = *(*int64)(unsafe.Add(a, uint32(aT)))
	P = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	s = d & 127
	if s&aR == 0 {
		goto ab
	}
	aw = int64(uint64(P) >> (uint(base.I64_extend_i32_u(s+-64)) % 64))
	ax = 0
q:
	*(*int64)(unsafe.Add(a, uint32(aS))) = aw
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ax
	cP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if base.B2i32(cP&1 == 0) == 0 {
		goto ac
	}
	C = d
	D = U
	E = d
r:
	if B == 2 {
		a1 = C
		ab = D
		a2 = E
		goto J
	}
	Y = C
	Z = D
	aa = E
	goto h
ab:
	if s == 0 {
		aw = bK
		ax = P
		goto q
	}
	bL = base.I64_extend_i32_u(s)
	aw = P<<(uint(base.I64_extend_i32_u(64-s))%64) | int64(uint64(bK)>>(uint(bL)%64))
	ax = int64(uint64(P) >> (uint(bL) % 64))
	goto q
ac:
	aU = 256
	if B == aU {
		Y = aU
		Z = aQ
		aa = d
		goto h
	}
	V = B
	X = d
	h = V
	W = X
ad:
	aV = b + 48
	aW = b + 160 + int32(uint32(h)>>3)&536870896
	bM = *(*int64)(unsafe.Add(a, uint32(aW)))
	Q = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	t = h & 127
	if t&64 == 0 {
		goto ae
	}
	ay = int64(uint64(Q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	az = 0
s:
	*(*int64)(unsafe.Add(a, uint32(aV))) = ay
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = az
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if base.B2i32(cQ&1 == 0) == 0 {
		goto af
	}
	C = h
	D = W
	E = W
	goto r
ag:
	C = aX
	D = 255
	E = h
	goto r
ae:
	if t == 0 {
		ay = bM
		az = Q
		goto s
	}
	bN = base.I64_extend_i32_u(t)
	ay = Q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(bM)>>(uint(bN)%64))
	az = int64(uint64(Q) >> (uint(bN) % 64))
	goto s
af:
	aX = 256
	aY = h + 1
	if aY != aX {
		V = aY
		X = h
		h = V
		W = X
		goto ad
	}
	goto ag
I:
	if u == 0 {
		aA = R
		aB = bO
		goto i
	}
	bP = base.I64_extend_i32_u(u)
	aA = R << (uint(bP) % 64)
	aB = int64(uint64(R)>>(uint(base.I64_extend_i32_u(64-u))%64)) | bO<<(uint(bP)%64)
	goto i
K:
	if v == 0 {
		aC = S
		aD = bQ
		goto j
	}
	bR = base.I64_extend_i32_u(v)
	aC = S << (uint(bR) % 64)
	aD = int64(uint64(S)>>(uint(base.I64_extend_i32_u(64-v))%64)) | bQ<<(uint(bR)%64)
	goto j
aa:
	Fn8672(m, 19631636, 43, 19772792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if x == 0 {
		aE = bS
		aF = T
		goto p
	}
	bT = base.I64_extend_i32_u(x)
	aE = T<<(uint(base.I64_extend_i32_u(64-x))%64) | int64(uint64(bS)>>(uint(bT)%64))
	aF = int64(uint64(T) >> (uint(bT) % 64))
	goto p
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 41
	goto A
}
func Fn12173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dZ, b, d0, E, af, bb, d1, h, d2, aG, ag, d3, cg, bc, d4, ch int32
	var d5, ah, f, d6, d, ci, F, cj, G, ck, bd, d7, cl, cm, cn, be int32
	var co, bf, i, bg, d8, cp, d9, aH, ea, cq, eb, H, cr, cs, c, j int32
	var ec, ed, ee, aI, bh, ct, ef, I, ai, bi, eg, k, eh, aJ, aj, ei int32
	var cu, bj, ej, cv, ek, aK, cw, J, cx, K, cy, bk, el, cz, cA, cB int32
	var bl, cC, bm, l, bn, em, cD, en, aL, eo, ep, eq, er, aM, bo, cE int32
	var cF, cG, L, es, N, ak, bp, et, n, eu, aN, al, ev, cH, bq, ew int32
	var cI, ex, aO, ey, ez, O, am, br, eA, o, eB, aP, an, eC, cJ, bs int32
	var eD, cK, eE, P, cL, aQ, bt, cM, eF, eG, Q, ao, bu, eH, p, eI int32
	var aR, ap, eJ, cN, bv, eK, cO, eL, aq, cP, aS, eM, bw, cQ, eN, aT int32
	var eO, A, bx, cR, eP, cS, by, eQ, eR, eS, eT, eU, g, eV, bz, R int32
	var cT, S, cU, bA, eW, cV, cW, cX, bB, cY, bC, q, bD, eX, cZ, eY int32
	var aU, eZ, aV, c0, bE, e0, T, ar, bF, e1, r, e2, aW, as, e3, c1 int32
	var bG, e4, c2, e5, aX, e6, e7, U, at, bH, e8, s, e9, aY, au, fa int32
	var c3, bI, fb, c4, fc, V, c5, aZ, bJ, c6, fd, fe, W, av, bK, ff int32
	var t, fg, a0, aw, fh, c7, bL, fi, c8, fj, ax, fk, c9, fl, bM, da int32
	var fm, a1, fn, B, bN, db, fo, dc, bO, fp, fq, fr, fs, ft, bP, C int32
	var fu, bQ, dd, X, de, Y, df, bR, fv, dg, dh, di, bS, dj, bT, u int32
	var bU, fw, dk, fx, a2, fy, bV, dl, fz, a3, bW, fA, Z, ay, bX, fB int32
	var v, fC, a4, az, fD, dm, bY, fE, dn, fF, a5, fG, fH, aa, aA, bZ int32
	var fI, w, fJ, a6, aB, fK, do, b0, fL, dp, fM, ab, dq, a7, b1, dr int32
	var fN, fO, ac, aC, b2, fP, x, fQ, a8, aD, fR, ds, b3, fS, dt, fT int32
	var aE, du, dv, fU, b4, dw, fV, a9, fW, D, b5, dx, fX, dy, b6, fY int32
	var fZ, f0, f1, f2, y, f3, b7, ad, dz, ae, dA, b8, f4, dB, dC, dD int32
	var b9, dE, ca, z, cb, f5, dF, f6, ba, f7, f8, f9, aF, ga, cc, gb int32
	var gc, gd, dG, dH, dI, e, dJ, dK, dL, dM, dN, cd, dO, dP, ge, ce int32
	var dQ, gf, gg, gh, dR, dS, gi, cf, dT, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, dU, gw, gx, dV, gy int64
	var gz, gA, dW, gB, gC, gD, dX, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, dY, gQ, gR, gS, gT, gU, gV int64
	dZ = m.G0
	b = dZ - 160
	m.G0 = b
	d0 = m.G0
	E = d0 - 16
	m.G0 = E
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d1)+80))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(af) {
		goto ai
	}
	if h == af {
		goto h
	}
aj:
	Fn8634(m, bb, af, h, af, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	if ah != 91 {
		goto al
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	gk = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gk
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6
	d = f + 80
	ci = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cj == G {
		aH = ci
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+84))
	d7 = Fn11568(m, l1)
	a = m.M
	if d7 != 10 {
		goto am
	}
	if bd == -1 {
		goto an
	}
	cl = 1
	cm = cl
	cn = bd + cl
ao:
	be = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(be) {
		goto ap
	}
	bf = 1
N:
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = cn
	i = bf + cj
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = i
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto i
	}
	if uint32(i) < uint32(G) {
		goto aq
	}
	if i == G {
		goto i
	}
ar:
	Fn8634(m, bg, G, i, G, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == af {
		goto as
	}
	aG = bb + h
	ag = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if ag <= -1 {
		goto at
	}
	ah = ag & 255
j:
	m.G0 = E + 16
	goto ak
ai:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(bb+h))))
	if d2 < -64 {
		goto aj
	}
	goto h
au:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
	ah = ch<<6 | d5&63 | bc<<18&1835008
	goto j
as:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(E+4)
	Fn8594(m, 16778016, E+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	cg = d3 & 63
	bc = ag & 31
	if !(4294967263 < uint32(ag)) {
		ah = bc<<6 | cg
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	ch = cg<<6 | d4&63
	if 4294967280 <= uint32(ag) {
		goto au
	}
	ah = ch | bc<<12
	goto j
a:
	m.G0 = b + 160
	return
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = dI
	dJ = dH
av:
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1114111 < uint32(dK) {
		goto aw
	}
	dL = 2
ax:
	switch dL {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto ay
	case 6:
		goto az
	default:
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dN == 0 {
		goto aA
	}
	cd = dM
	dO = dN
aB:
	Fn12139(m, cd)
	a = m.M
	dP = dO + -1
	if dP != 0 {
		cd = cd + 88
		dO = dP
		goto aB
	}
aA:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ge == 0 {
		goto b
	}
	cf = dM
P:
	Fn12725(m, cf)
	a = m.M
b:
	dT = dJ + -1
	if dT != 0 {
		e = e + 88
		dJ = dT
		goto av
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gj == 0 {
		goto a
	}
	Fn12726(m, dI)
	a = m.M
	goto a
aC:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ct = 0
	ef = m.G0
	I = ef - 16
	m.G0 = I
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(eg)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	if k == ct {
		goto k
	}
	if uint32(k) < uint32(ai) {
		goto aI
	}
	if k == ai {
		goto k
	}
aJ:
	Fn8634(m, bi, ai, k, ai, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gl
	ec = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ed
	gm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = gm
	if j != 0 {
		goto aK
	}
	bh = 1
T:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gq
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836478
	goto a
aL:
	Fn11567(m, l1)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cs != c {
		goto aH
	}
	j = cs
	goto S
al:
	cq = 0
	eb = m.G0
	H = eb - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 19779684
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 24
	cr = 19778732
	Fn9160(m, cq, H+8, cr, H+12, cr, cq, H, 19781404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	if aH != 0 {
		goto aL
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ea
	goto S
c:
	goto aM
an:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if ck != -1 {
		cm = ck + 1
		cn = bd
		goto ao
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if !(2048 <= uint32(be)) {
		bf = 2
		goto N
	}
	if uint32(be) < 65536 {
		goto aN
	}
	co = 4
aO:
	bf = co
	goto N
aN:
	co = 3
	goto aO
i:
	if i == G {
		aH = ci
		goto c
	}
	cp = 1
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(bg+i))))
	if -1 < d9 {
		aH = cp
		goto c
	}
	aH = cp
	goto c
aq:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(bg+i))))
	if d8 < -64 {
		goto ar
	}
	goto i
aK:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = Fn12723(m, j)
	a = m.M
	if aI == 0 {
		goto aG
	}
	if j == 0 {
		bh = aI
		goto T
	}
	base.MemoryCopy(m, aI, ee, j)
	bh = aI
	goto T
U:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	dU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dU
	gw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = gx
	L = b + 36
	es = m.G0
	N = es - 16
	m.G0 = N
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(et)+80))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	if n == cG {
		goto l
	}
	if uint32(n) < uint32(ak) {
		goto aP
	}
	if n == ak {
		goto l
	}
aQ:
	Fn8634(m, bp, ak, n, ak, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if aK != 94 {
		cE = ct
		goto U
	}
	cw = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cx == K {
		aL = cw
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+84))
	el = Fn11568(m, l1)
	a = m.M
	if el != 10 {
		goto aS
	}
	if bk == -1 {
		goto aT
	}
	cz = 1
	cA = cz
	cB = bk + cz
aU:
	bl = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bl) {
		goto aV
	}
	bm = 1
V:
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cA
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = cB
	l = bm + cx
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = l
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto m
	}
	if uint32(l) < uint32(K) {
		goto aW
	}
	if l == K {
		goto m
	}
aX:
	Fn8634(m, bn, K, l, K, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k == ai {
		goto aY
	}
	aJ = bi + k
	aj = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if aj <= -1 {
		goto aZ
	}
	aK = aj & 255
n:
	m.G0 = I + 16
	goto aR
aI:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(bi+k))))
	if eh < -64 {
		goto aJ
	}
	goto k
a0:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+3)))
	aK = cv<<6 | ek&63 | bj<<18&1835008
	goto n
aY:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(I+4)
	Fn8594(m, 16778016, I+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	cu = ei & 63
	bj = aj & 31
	if !(4294967263 < uint32(aj)) {
		aK = bj<<6 | cu
		goto n
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	cv = cu<<6 | ej&63
	if 4294967280 <= uint32(aj) {
		goto a0
	}
	aK = cv | bj<<12
	goto n
W:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gr
	ep = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	gs = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = gs
	if c != 0 {
		goto a1
	}
	bo = 1
X:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gv
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836478
	goto a
a2:
	if aL == 0 {
		goto W
	}
	Fn11567(m, l1)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if eo != c {
		cE = 1
		goto U
	}
	goto W
d:
	goto a2
aT:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if cy != -1 {
		cA = cy + 1
		cB = bk
		goto aU
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if !(2048 <= uint32(bl)) {
		bm = 2
		goto V
	}
	if uint32(bl) < 65536 {
		goto a3
	}
	cC = 4
a4:
	bm = cC
	goto V
a3:
	cC = 3
	goto a4
m:
	if l == K {
		aL = cw
		goto d
	}
	cD = 1
	en = int32(*(*int8)(unsafe.Add(a, uint32(bn+l))))
	if -1 < en {
		aL = cD
		goto d
	}
	aL = cD
	goto d
aW:
	em = int32(*(*int8)(unsafe.Add(a, uint32(bn+l))))
	if em < -64 {
		goto aX
	}
	goto m
a1:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = Fn12723(m, c)
	a = m.M
	if aM == 0 {
		goto aF
	}
	if c == 0 {
		bo = aM
		goto X
	}
	base.MemoryCopy(m, aM, er, c)
	bo = aM
	goto X
o:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = gb
	gK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gO
	gc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gd
	gP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = gP
	dY = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	dG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1114119
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(cE)
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = gV
	goto a
a5:
	fA = m.G0
	Z = fA - 16
	m.G0 = Z
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(fB)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	if v == 0 {
		goto p
	}
	if uint32(v) < uint32(ay) {
		goto a6
	}
	if v == ay {
		goto p
	}
a7:
	Fn8634(m, bX, ay, v, ay, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if aO != 45 {
		goto a5
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	ez = m.G0
	O = ez - 16
	m.G0 = O
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(eA)+80))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	if o == 0 {
		goto q
	}
	if uint32(o) < uint32(am) {
		goto a9
	}
	if o == am {
		goto q
	}
ba:
	Fn8634(m, br, am, o, am, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if n == ak {
		goto bb
	}
	aN = bp + n
	al = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if al <= -1 {
		goto bc
	}
	aO = al & 255
r:
	m.G0 = N + 16
	goto a8
aP:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(bp+n))))
	if eu < -64 {
		goto aQ
	}
	goto l
bd:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	aO = cI<<6 | ex&63 | bq<<18&1835008
	goto r
bb:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(N+4)
	Fn8594(m, 16778016, N+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	cH = ev & 63
	bq = al & 31
	if !(4294967263 < uint32(al)) {
		aO = bq<<6 | cH
		goto r
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	cI = cH<<6 | ew&63
	if 4294967280 <= uint32(al) {
		goto bd
	}
	aO = cI | bq<<12
	goto r
s:
	bt = aQ + ey
	if uint32(bt) < uint32(aQ) {
		goto R
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if cM == -1 {
		goto Q
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+84))
	eG = m.G0
	Q = eG - 16
	m.G0 = Q
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(eH)+80))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	if p == 0 {
		goto t
	}
	if uint32(p) < uint32(ao) {
		goto be
	}
	if p == ao {
		goto t
	}
bf:
	Fn8634(m, bu, ao, p, ao, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if 2048 <= uint32(P) {
		goto bh
	}
	aQ = 2
	goto s
bi:
	if 128 <= uint32(P) {
		goto bg
	}
	aQ = 1
	goto s
q:
	if o == am {
		goto bj
	}
	aP = br + o
	an = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if an <= -1 {
		goto bk
	}
	P = an & 255
u:
	m.G0 = O + 16
	goto bi
a9:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(br+o))))
	if eB < -64 {
		goto ba
	}
	goto q
bl:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	P = cK<<6 | eE&63 | bs<<18&1835008
	goto u
bj:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(O+4)
	Fn8594(m, 16778016, O+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	cJ = eC & 63
	bs = an & 31
	if !(4294967263 < uint32(an)) {
		P = bs<<6 | cJ
		goto u
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	cK = cJ<<6 | eD&63
	if 4294967280 <= uint32(an) {
		goto bl
	}
	P = cK | bs<<12
	goto u
bh:
	if uint32(P) < 65536 {
		goto bm
	}
	cL = 4
bn:
	aQ = cL
	goto s
bm:
	cL = 3
	goto bn
bo:
	dV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L))) = dV
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	aS = 1
	eM = base.B2i32(aq == 10)
	if aq == 10 {
		goto bp
	}
	bw = cM + aS
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	cQ = eF + eM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	eN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eN != 0 {
		g = 4
		goto Y
	}
	aT = b + 24
	eO = m.G0
	A = eO - 16
	m.G0 = A
	bx = 4
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cS = cR << 1
	if uint32(bx) < uint32(cS) {
		goto br
	}
	by = bx
bs:
	Fn12063(m, A+bx, cR, eP, by, 4, 88)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if eQ != 1 {
		goto bt
	}
	eR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, eR, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if p == ao {
		goto bu
	}
	aR = bu + p
	ap = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if ap <= -1 {
		goto bv
	}
	aq = ap & 255
v:
	m.G0 = Q + 16
	goto bo
be:
	eI = int32(*(*int8)(unsafe.Add(a, uint32(bu+p))))
	if eI < -64 {
		goto bf
	}
	goto t
bw:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+3)))
	aq = cO<<6 | eL&63 | bv<<18&1835008
	goto v
bu:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(Q+4)
	Fn8594(m, 16778016, Q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	cN = eJ & 63
	bv = ap & 31
	if !(4294967263 < uint32(ap)) {
		aq = bv<<6 | cN
		goto v
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	cO = cN<<6 | eK&63
	if 4294967280 <= uint32(ap) {
		goto bw
	}
	aq = cO | bv<<12
	goto v
bp:
	bw = aS
	goto bq
Y:
	*(*int64)(unsafe.Add(a, uint32(g))) = 193274642433
	gy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gy
	eV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eV
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(R)+80))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cT == S {
		aU = bz
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(R)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+84))
	eW = Fn11568(m, l1)
	a = m.M
	if eW != 10 {
		goto bx
	}
	if bA == -1 {
		goto by
	}
	cV = 1
	cW = cV
	cX = bA + cV
bz:
	bB = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bB) {
		goto bA
	}
	bC = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = cW
	*(*int32)(unsafe.Add(a, uint32(R)+84)) = cX
	q = bC + cT
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = q
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto w
	}
	if uint32(q) < uint32(S) {
		goto bB
	}
	if q == S {
		goto w
	}
bC:
	Fn8634(m, bD, S, q, S, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = eU
	goto Y
br:
	by = cS
	goto bs
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = by
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = eT
	m.G0 = A + 16
	goto bD
x:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	dW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	if c != 0 {
		goto bE
	}
	bW = 1
aa:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gD
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	dH = bV
	goto O
bF:
	if aU == 0 {
		bV = aS
		goto x
	}
	Fn11567(m, l1)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eZ == c {
		bV = aS
		goto x
	}
	aV = 1
	c0 = g
	bE = 0
bG:
	e0 = m.G0
	T = e0 - 16
	m.G0 = T
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(e1)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	if r == 0 {
		goto y
	}
	if uint32(r) < uint32(ar) {
		goto bH
	}
	if r == ar {
		goto y
	}
bI:
	Fn8634(m, bF, ar, r, ar, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bF
by:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if cU != -1 {
		cW = cU + 1
		cX = bA
		goto bz
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if !(2048 <= uint32(bB)) {
		bC = 2
		goto Z
	}
	if uint32(bB) < 65536 {
		goto bJ
	}
	cY = 4
bK:
	bC = cY
	goto Z
bJ:
	cY = 3
	goto bK
w:
	if q == S {
		aU = bz
		goto e
	}
	cZ = 1
	eY = int32(*(*int8)(unsafe.Add(a, uint32(bD+q))))
	if -1 < eY {
		aU = cZ
		goto e
	}
	aU = cZ
	goto e
bB:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(bD+q))))
	if eX < -64 {
		goto bC
	}
	goto w
bL:
	bV = aV + 1
	goto x
bM:
	if aX != 45 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	e7 = m.G0
	U = e7 - 16
	m.G0 = U
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e8)+80))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = s
	if s == 0 {
		goto z
	}
	if uint32(s) < uint32(at) {
		goto bN
	}
	if s == at {
		goto z
	}
bO:
	Fn8634(m, bH, at, s, at, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if r == ar {
		goto bP
	}
	aW = bF + r
	as = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if as <= -1 {
		goto bQ
	}
	aX = as & 255
A:
	m.G0 = T + 16
	goto bM
bH:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(bF+r))))
	if e2 < -64 {
		goto bI
	}
	goto y
bR:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+3)))
	aX = c2<<6 | e5&63 | bG<<18&1835008
	goto A
bP:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(T+4)
	Fn8594(m, 16778016, T+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	c1 = e3 & 63
	bG = as & 31
	if !(4294967263 < uint32(as)) {
		aX = bG<<6 | c1
		goto A
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	c2 = c1<<6 | e4&63
	if 4294967280 <= uint32(as) {
		goto bR
	}
	aX = c2 | bG<<12
	goto A
B:
	bJ = aZ + e6
	if uint32(bJ) < uint32(aZ) {
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if c6 == -1 {
		goto Q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+84))
	fe = m.G0
	W = fe - 16
	m.G0 = W
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(ff)+80))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = t
	if t == 0 {
		goto C
	}
	if uint32(t) < uint32(av) {
		goto bS
	}
	if t == av {
		goto C
	}
bT:
	Fn8634(m, bK, av, t, av, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if 2048 <= uint32(V) {
		goto bV
	}
	aZ = 2
	goto B
bW:
	if 128 <= uint32(V) {
		goto bU
	}
	aZ = 1
	goto B
z:
	if s == at {
		goto bX
	}
	aY = bH + s
	au = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if au <= -1 {
		goto bY
	}
	V = au & 255
D:
	m.G0 = U + 16
	goto bW
bN:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(bH+s))))
	if e9 < -64 {
		goto bO
	}
	goto z
bZ:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+3)))
	V = c4<<6 | fc&63 | bI<<18&1835008
	goto D
bX:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(U+4)
	Fn8594(m, 16778016, U+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	c3 = fa & 63
	bI = au & 31
	if !(4294967263 < uint32(au)) {
		V = bI<<6 | c3
		goto D
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	c4 = c3<<6 | fb&63
	if 4294967280 <= uint32(au) {
		goto bZ
	}
	V = c4 | bI<<12
	goto D
bV:
	if uint32(V) < 65536 {
		goto b0
	}
	c5 = 4
b1:
	aZ = c5
	goto B
b0:
	c5 = 3
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fk
	gz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	c9 = 1
	fl = base.B2i32(ax == 10)
	if ax == 10 {
		goto b3
	}
	bM = c6 + c9
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	da = fd + fl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	fm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV != fm {
		bP = c0
		goto ab
	}
	a1 = b + 24
	fn = m.G0
	B = fn - 16
	m.G0 = B
	bN = 4
	db = *(*int32)(unsafe.Add(a, uint32(a1)))
	fo = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dc = db << 1
	if uint32(bN) < uint32(dc) {
		goto b5
	}
	bO = bN
b6:
	Fn12063(m, B+bN, db, fo, bO, 4, 88)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fp != 1 {
		goto b7
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, fq, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if t == av {
		goto b8
	}
	a0 = bK + t
	aw = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if aw <= -1 {
		goto b9
	}
	ax = aw & 255
E:
	m.G0 = W + 16
	goto b2
bS:
	fg = int32(*(*int8)(unsafe.Add(a, uint32(bK+t))))
	if fg < -64 {
		goto bT
	}
	goto C
ca:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	ax = c8<<6 | fj&63 | bL<<18&1835008
	goto E
b8:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(W+4)
	Fn8594(m, 16778016, W+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	c7 = fh & 63
	bL = aw & 31
	if !(4294967263 < uint32(aw)) {
		ax = bL<<6 | c7
		goto E
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	c8 = c7<<6 | fi&63
	if 4294967280 <= uint32(aw) {
		goto ca
	}
	ax = c8 | bL<<12
	goto E
b3:
	bM = c9
	goto b4
ab:
	C = bP + bE
	*(*int64)(unsafe.Add(a, uint32(C+88))) = 193274642433
	gA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(C+96))) = gA
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(C+104))) = fu
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(C+120))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(C+116))) = bM
	*(*int32)(unsafe.Add(a, uint32(C+112))) = da
	*(*int32)(unsafe.Add(a, uint32(C+108))) = bJ
	dd = aV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dd
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(X)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if de == Y {
		a2 = bQ
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(X)+84))
	fv = Fn11568(m, l1)
	a = m.M
	if fv != 10 {
		goto cb
	}
	if bR == -1 {
		goto cc
	}
	dg = 1
	dh = dg
	di = bR + dg
cd:
	bS = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bS) {
		goto ce
	}
	bT = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = dh
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = di
	u = bT + de
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto F
	}
	if uint32(u) < uint32(Y) {
		goto cf
	}
	if u == Y {
		goto F
	}
cg:
	Fn8634(m, bU, Y, u, Y, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bP = ft
	goto ab
b5:
	bO = dc
	goto b6
b7:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fs
	m.G0 = B + 16
	goto ch
ad:
	goto bL
ci:
	if a2 == 0 {
		goto ad
	}
	Fn11567(m, l1)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if fy != c {
		aV = dd
		c0 = bP
		bE = bE + 88
		goto bG
	}
	goto ad
f:
	goto ci
cc:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if df != -1 {
		dh = df + 1
		di = bR
		goto cd
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if !(2048 <= uint32(bS)) {
		bT = 2
		goto ac
	}
	if uint32(bS) < 65536 {
		goto cj
	}
	dj = 4
ck:
	bT = dj
	goto ac
cj:
	dj = 3
	goto ck
F:
	if u == Y {
		a2 = bQ
		goto f
	}
	dk = 1
	fx = int32(*(*int8)(unsafe.Add(a, uint32(bU+u))))
	if -1 < fx {
		a2 = dk
		goto f
	}
	a2 = dk
	goto f
cf:
	fw = int32(*(*int8)(unsafe.Add(a, uint32(bU+u))))
	if fw < -64 {
		goto cg
	}
	goto F
bE:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = Fn12723(m, c)
	a = m.M
	if a3 == 0 {
		goto aE
	}
	if c == 0 {
		bW = a3
		goto aa
	}
	base.MemoryCopy(m, a3, fz, c)
	bW = a3
	goto aa
cl:
	if a5 != 93 {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = m.G0
	aa = fH - 16
	m.G0 = aa
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(fI)+80))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = w
	if w == 0 {
		goto G
	}
	if uint32(w) < uint32(aA) {
		goto cm
	}
	if w == aA {
		goto G
	}
cn:
	Fn8634(m, bZ, aA, w, aA, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if v == ay {
		goto co
	}
	a4 = bX + v
	az = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if az <= -1 {
		goto cp
	}
	a5 = az & 255
H:
	m.G0 = Z + 16
	goto cl
a6:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(bX+v))))
	if fC < -64 {
		goto a7
	}
	goto p
cq:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+3)))
	a5 = dn<<6 | fF&63 | bY<<18&1835008
	goto H
co:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(Z+4)
	Fn8594(m, 16778016, Z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	dm = fD & 63
	bY = az & 31
	if !(4294967263 < uint32(az)) {
		a5 = bY<<6 | dm
		goto H
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	dn = dm<<6 | fE&63
	if 4294967280 <= uint32(az) {
		goto cq
	}
	a5 = dn | bY<<12
	goto H
I:
	b1 = a7 + fG
	if uint32(b1) < uint32(a7) {
		goto aD
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if dr == -1 {
		goto aC
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f)+84))
	fO = m.G0
	ac = fO - 16
	m.G0 = ac
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(fP)+80))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = x
	if x == 0 {
		goto J
	}
	if uint32(x) < uint32(aC) {
		goto cr
	}
	if x == aC {
		goto J
	}
cs:
	Fn8634(m, b2, aC, x, aC, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if 2048 <= uint32(ab) {
		goto cu
	}
	a7 = 2
	goto I
cv:
	if 128 <= uint32(ab) {
		goto ct
	}
	a7 = 1
	goto I
G:
	if w == aA {
		goto cw
	}
	a6 = bZ + w
	aB = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if aB <= -1 {
		goto cx
	}
	ab = aB & 255
K:
	m.G0 = aa + 16
	goto cv
cm:
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(bZ+w))))
	if fJ < -64 {
		goto cn
	}
	goto G
cy:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+3)))
	ab = dp<<6 | fM&63 | b0<<18&1835008
	goto K
cw:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(aa+4)
	Fn8594(m, 16778016, aa+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	do = fK & 63
	b0 = aB & 31
	if !(4294967263 < uint32(aB)) {
		ab = b0<<6 | do
		goto K
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	dp = do<<6 | fL&63
	if 4294967280 <= uint32(aB) {
		goto cy
	}
	ab = dp | b0<<12
	goto K
cu:
	if uint32(ab) < 65536 {
		goto cz
	}
	dq = 4
cA:
	a7 = dq
	goto I
cz:
	dq = 3
	goto cA
cB:
	dX = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L))) = dX
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dX
	dv = 1
	fU = base.B2i32(aE == 10)
	if aE == 10 {
		goto cC
	}
	b4 = dr + dv
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	dw = fN + fU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	fV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fV != 0 {
		y = 4
		goto ae
	}
	a9 = b + 24
	fW = m.G0
	D = fW - 16
	m.G0 = D
	b5 = 4
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dy = dx << 1
	if uint32(b5) < uint32(dy) {
		goto cE
	}
	b6 = b5
cF:
	Fn12063(m, D+b5, dx, fX, b6, 4, 88)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fY != 1 {
		goto cG
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, fZ, f0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if x == aC {
		goto cH
	}
	a8 = b2 + x
	aD = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if aD <= -1 {
		goto cI
	}
	aE = aD & 255
L:
	m.G0 = ac + 16
	goto cB
cr:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(b2+x))))
	if fQ < -64 {
		goto cs
	}
	goto J
cJ:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+3)))
	aE = dt<<6 | fT&63 | b3<<18&1835008
	goto L
cH:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(ac+4)
	Fn8594(m, 16778016, ac+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	ds = fR & 63
	b3 = aD & 31
	if !(4294967263 < uint32(aD)) {
		aE = b3<<6 | ds
		goto L
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+2)))
	dt = ds<<6 | fS&63
	if 4294967280 <= uint32(aD) {
		goto cJ
	}
	aE = dt | b3<<12
	goto L
cC:
	b4 = dv
	goto cD
ae:
	*(*int64)(unsafe.Add(a, uint32(y))) = 399433072641
	gE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gE
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = f3
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dz == ae {
		ba = b7
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	f4 = Fn11568(m, l1)
	a = m.M
	if f4 != 10 {
		goto cK
	}
	if b8 == -1 {
		goto cL
	}
	dB = 1
	dC = dB
	dD = b8 + dB
cM:
	b9 = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(b9) {
		goto cN
	}
	ca = 1
af:
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = dC
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = dD
	z = ca + dz
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = z
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 0 {
		goto M
	}
	if uint32(z) < uint32(ae) {
		goto cO
	}
	if z == ae {
		goto M
	}
cP:
	Fn8634(m, cb, ae, z, ae, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = f2
	goto ae
cE:
	b6 = dy
	goto cF
cG:
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = f1
	m.G0 = D + 16
	goto cQ
ag:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gF
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f9
	gG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = gG
	aF = l0 + 32
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4294967296
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	gH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gJ
	dH = 1
	goto O
cT:
	if ba == 0 {
		goto ag
	}
	Fn11567(m, l1)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f7 != c {
		goto o
	}
	goto ag
g:
	goto cT
cL:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	if dA != -1 {
		dC = dA + 1
		dD = b8
		goto cM
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	if !(2048 <= uint32(b9)) {
		ca = 2
		goto af
	}
	if uint32(b9) < 65536 {
		goto cU
	}
	dE = 4
cV:
	ca = dE
	goto af
cU:
	dE = 3
	goto cV
M:
	if z == ae {
		ba = b7
		goto g
	}
	dF = 1
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(cb+z))))
	if -1 < f6 {
		ba = dF
		goto g
	}
	ba = dF
	goto g
cO:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(cb+z))))
	if f5 < -64 {
		goto cP
	}
	goto M
cR:
	cc = Fn12722(m, c)
	a = m.M
	if cc == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	if c == 0 {
		goto cX
	}
	base.MemoryCopy(m, cc, ga, c)
cX:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = c
	goto cS
cW:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gi = *(*int32)(unsafe.Add(a, uint32(e+4+dS)))
	cf = gi
	goto P
az:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn12140(m, dR)
	a = m.M
	cf = dR
	goto P
ay:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ce < 0 {
		goto cY
	}
	dQ = 2
cZ:
	switch dQ {
	case 0:
		goto b
	case 1:
		goto c0
	default:
	}
	if ce == 0 {
		goto c1
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, gf)
	a = m.M
c1:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gg == 0 {
		goto b
	}
	dS = 16
	goto ah
aw:
	dL = dK + -1114112
	goto ax
c0:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gh == 0 {
		goto b
	}
	dS = 8
	goto ah
cY:
	dQ = ce ^ -2147483648
	goto cZ
}
