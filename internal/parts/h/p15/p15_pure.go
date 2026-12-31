//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p14"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32) int32 {
	a := m.M
	var bp, bq, G, ac, br, bs, fX, bt, bu, bv, bw, fY, aN, fZ, ad, f0 int32
	var f1, f2, f3, bx, f4, f5, aO, by, bz, H, ae, bA, bB, f6, bC, bD int32
	var bE, bF, f7, f8, f9, bG, ga, gb, c, gc, b, e, aP, bH, n, aQ int32
	var aR, I, f, bI, J, af, bJ, bK, gd, bL, bM, bN, bO, ge, gf, gg int32
	var bP, j, K, ag, bQ, bR, gh, bS, bT, bU, bV, gi, gj, bW, gk, gl int32
	var gm, aS, gn, bX, gp, bY, bZ, b0, gq, p, gr, b1, gs, b2, gt, b3 int32
	var gu, gv, b4, gw, b5, ah, gx, L, ai, b6, b7, gy, b8, b9, ca, cb int32
	var gz, aT, gA, N, aj, cc, cd, gB, ce, cf, cg, ch, gC, gD, ci, gE int32
	var gF, gG, aU, gH, cj, gI, ck, aV, aW, cl, gJ, gK, gL, gM, cm, gN int32
	var gO, gP, ak, gQ, gR, cn, gS, co, gT, cp, gU, gV, cq, cr, gW, al int32
	var cs, gX, q, gY, ct, gZ, cu, g0, cv, g1, g2, cw, am, g3, O, an int32
	var cx, cy, g4, cz, cA, cB, cC, g5, g6, cD, g7, g8, g9, aX, ha, cE int32
	var hb, cF, cG, cH, hc, r, hd, cI, he, cJ, hf, cK, hg, cL, hh, cM int32
	var P, cN, hi, Q, ao, cO, cP, hj, cQ, cR, cS, cT, hk, hl, cU, hm int32
	var hn, ho, aY, hp, cV, hq, cW, A, cX, hr, hs, ht, aZ, hu, cY, hv int32
	var cZ, B, hw, hx, hy, hz, c0, hA, hB, c1, c2, hC, c3, hD, a0, c4 int32
	var c5, c6, c7, hE, c8, hF, c9, hG, da, hH, db, hI, ap, dc, R, aq int32
	var dd, de, hJ, df, dg, dh, di, hK, hL, dj, hM, hN, hO, a1, hP, dk int32
	var hQ, dl, dm, dn, hR, s, hS, do, hT, dp, hU, dq, hV, dr, hW, ds int32
	var ar, hX, S, as, dt, du, hY, dv, dw, dx, dy, hZ, h0, dz, h1, h2 int32
	var h3, a2, h4, dA, h5, dB, dC, dD, h6, t, h7, dE, h8, dF, h9, dG int32
	var ia, dH, ib, dI, at, ic, T, au, dJ, dK, id, dL, dM, dN, dO, ie int32
	var ig, dP, ih, ii, ij, a3, ik, dQ, il, dR, dS, dT, im, u, in, dU int32
	var io, dV, ip, dW, iq, dX, ir, dY, av, is, U, aw, dZ, d0, it, d1 int32
	var d2, d3, d4, iu, iv, d5, iw, ix, iy, a4, iz, d6, iA, d7, d8, d9 int32
	var iB, iC, iD, a5, iE, ea, iF, eb, ec, ed, iG, v, iH, ee, iI, ef int32
	var iJ, eg, iK, eh, iL, ei, ax, iM, V, ay, ej, ek, iN, el, em, en int32
	var eo, iO, iP, ep, iQ, iR, iS, a6, iT, eq, iU, er, es, et, iV, w int32
	var iW, eu, iX, ev, iY, ew, iZ, ex, i0, ey, az, i1, W, aA, ez, eA int32
	var i2, eB, eC, eD, eE, i3, i4, eF, i5, i6, i7, a7, i8, eG, i9, eH int32
	var eI, eJ, ja, jb, jc, a8, jd, eK, je, eL, eM, eN, eO, jf, x, jg int32
	var eP, jh, eQ, ji, eR, jj, eS, jk, eT, aB, jl, X, aC, eU, eV, jm int32
	var eW, eX, eY, eZ, jn, jo, jp, e0, jq, jr, js, a9, jt, e1, ju, e2 int32
	var e3, e4, jv, y, jw, e5, jx, e6, jy, e7, e8, jz, e9, k, jA, jB int32
	var fa, d, jC, jD, jE, ba, jF, bb, C, jG, g, fb, z, fc, aD, aE int32
	var jH, aF, jI, jJ, jK, jL, fd, jM, jN, fe, jO, bc, ff, aG, fg, fh int32
	var jP, jQ, fi, fj, jR, fk, bd, be, jS, bf, fl, bg, fm, fn, Y, jT int32
	var jU, jV, D, jW, Z, fo, fp, fq, fr, aH, fs, aI, ft, aJ, jX, jY int32
	var fu, fv, jZ, j0, fw, j1, j2, j3, j4, bh, fx, fy, bi, bj, fz, j5 int32
	var j6, fA, fB, j7, E, j8, aa, fC, fD, fE, fF, aK, fG, aL, fH, aM int32
	var j9, F, ka, fI, kb, kc, fJ, kd, ke, kf, kg, bk, fK, fL, bl, bm int32
	var fM, kh, bn, ki, fN, kj, kk, kl, l, ab, km, fO, kn, fP, ko, fQ int32
	var kp, kq, h, i, fR, bo, fS, fT, kr, ks, kt, fU, ku, kv, fV, o int32
	var fW, kw int32
	_, _, _, _, _, _, _, _ = gb, gO, hE, jE, jF, jG, kq, kt
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if G != 0 {
		goto an
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fZ != 0 {
		o = aN
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != f0 {
		goto w
	}
	f1 = Fn64(m, l0)
	a = m.M
	if -1 < f1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	o = 0
d:
	fW = l0 + 88
	kw = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = kw + -1
	return o
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fY, 16891482)
	a = m.M
	goto v
an:
	ac = m.G0
	br = *(*int32)(unsafe.Add(a, uint32(G+788)))
	bs = 8192
	if uint32(br+bs) < uint32(ac) {
		bw = 0
		goto ap
	}
	fX = *(*int32)(unsafe.Add(a, uint32(G+792)))
	if fX != 0 {
		bu = 1
		bv = br
		goto aq
	}
	Fn4007(m, G)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G+788)))
	bu = base.B2i32(uint32(ac) <= uint32(bt+bs))
	bv = bt
aq:
	bw = bu & base.B2i32(uint32(bv+-16384) <= uint32(ac))
ap:
	m.G0 = ac
	if bw == 0 {
		goto v
	}
	goto u
w:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(f3+ad<<2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	aO = Fn210(m, l0)
	a = m.M
	if aO == 0 {
		goto y
	}
	by = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	if bz == 4000 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto ar
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f2 != 0 {
		o = aN
		goto d
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	kv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kv != 0 {
		o = aN
		goto d
	}
	fV = Fn210(m, l0)
	a = m.M
	if fV != 0 {
		o = fV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	goto x
A:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f8 != 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = Fn2579(m, 4)
	a = m.M
	if bG != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = Fn1228(m, ga)
	a = m.M
e:
	fU = l0 + 88
	ku = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ku + -1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, f7, 16891482)
	a = m.M
	goto A
ar:
	ae = m.G0
	bA = *(*int32)(unsafe.Add(a, uint32(H+788)))
	bB = 8192
	if uint32(bA+bB) < uint32(ae) {
		bF = 0
		goto at
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(H+792)))
	if f6 != 0 {
		bD = 1
		bE = bA
		goto au
	}
	Fn4007(m, H)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(H+788)))
	bD = base.B2i32(uint32(ae) <= uint32(bC+bB))
	bE = bC
au:
	bF = bD & base.B2i32(uint32(bE+-16384) <= uint32(ae))
at:
	m.G0 = ae
	if bF == 0 {
		goto A
	}
	goto z
as:
	c = l0 + 60
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if gc != 0 {
		goto e
	}
	b = l0 + 88
	e = l0 + 8
	aP = 0
	bH = f9
	n = bG
	aQ = aP
	aR = aP
	I = 1
	f = aP
av:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 1
	if bI == 4000 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J != 0 {
		goto aw
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ks = *(*int32)(unsafe.Add(a, _consts[0]))
	kt = Fn1228(m, ks)
	a = m.M
	goto e
D:
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if gf == 0 {
		goto ax
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = gg
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = d + -1
	if f == 0 {
		goto ay
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jC == 0 {
		goto az
	}
ay:
	Fn2582(m, n)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ge, 16891482)
	a = m.M
	goto D
aw:
	af = m.G0
	bJ = *(*int32)(unsafe.Add(a, uint32(J+788)))
	bK = 8192
	if uint32(bJ+bK) < uint32(af) {
		bO = 0
		goto aA
	}
	gd = *(*int32)(unsafe.Add(a, uint32(J+792)))
	if gd != 0 {
		bM = 1
		bN = bJ
		goto aB
	}
	Fn4007(m, J)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(J+788)))
	bM = base.B2i32(uint32(af) <= uint32(bL+bK))
	bN = bL
aB:
	bO = bM & base.B2i32(uint32(bN+-16384) <= uint32(af))
aA:
	m.G0 = af
	if bO == 0 {
		goto D
	}
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if f != I {
		bo = n
		fS = I
		goto aC
	}
	fR = Fn2581(m, n, I<<3)
	a = m.M
	if fR == 0 {
		goto C
	}
	bo = fR
	fS = I << 1
aC:
	*(*int32)(unsafe.Add(a, uint32(bo+aQ))) = i
	fT = 1
	kr = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = kr
	n = bo
	aQ = aQ + 4
	aR = aR + fT
	I = fS
	f = f + fT
	goto av
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP == 4000 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K != 0 {
		goto aD
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if gj != 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bW != gk {
		aS = bW
		goto aE
	}
	gl = Fn64(m, l0)
	a = m.M
	if gl < 0 {
		goto aF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = gm
aE:
	gn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(gn+aS<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gp != 27 {
		bY = 0
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS + 1
	bY = bX
aG:
	bZ = bY
aH:
	if bZ == 0 {
		goto j
	}
	b0 = Fn210(m, l0)
	a = m.M
	if b0 == 0 {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn5197(m, gq, 8)
	a = m.M
	if p == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*int32)(unsafe.Add(a, uint32(p+4))) = b0
aI:
	if p == 0 {
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	if gr == 0 {
		k = p
		goto c
	}
aJ:
	b1 = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(gs+88)))
	if b2 == b1 {
		b3 = b1
		goto aK
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	b3 = gt
aK:
	if b3 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gu = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = gu + -1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gi, 16891482)
	a = m.M
	goto F
aD:
	ag = m.G0
	bQ = *(*int32)(unsafe.Add(a, uint32(K+788)))
	bR = 8192
	if uint32(bQ+bR) < uint32(ag) {
		bV = 0
		goto aM
	}
	gh = *(*int32)(unsafe.Add(a, uint32(K+792)))
	if gh != 0 {
		bT = 1
		bU = bQ
		goto aN
	}
	Fn4007(m, K)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(K+788)))
	bT = base.B2i32(uint32(ag) <= uint32(bS+bR))
	bU = bS
aN:
	bV = bT & base.B2i32(uint32(bU+-16384) <= uint32(ag))
aM:
	m.G0 = ag
	if bV == 0 {
		goto F
	}
	goto E
aO:
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	fa = jB + -1
	if y != 0 {
		h = fa
		i = y
		goto b
	}
	d = fa
	goto a
c:
	jA = *(*int32)(unsafe.Add(a, uint32(b)))
	h = jA + -1
	i = k
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if gx != 0 {
		d = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
	if ah == 4000 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 0 {
		goto aP
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gw = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	ah = b5
	goto G
aF:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bZ = 0
	goto aH
aL:
	gv = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = gv + -1
	if p == 0 {
		ah = b4
		goto G
	}
	h = b4
	i = p
	goto b
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if gA != 0 {
		al = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 1
	if aT == 4000 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto aQ
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gz, 16891482)
	a = m.M
	goto I
aP:
	ai = m.G0
	b6 = *(*int32)(unsafe.Add(a, uint32(L+788)))
	b7 = 8192
	if uint32(b6+b7) < uint32(ai) {
		cb = 0
		goto aR
	}
	gy = *(*int32)(unsafe.Add(a, uint32(L+792)))
	if gy != 0 {
		b9 = 1
		ca = b6
		goto aS
	}
	Fn4007(m, L)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(L+788)))
	b9 = base.B2i32(uint32(ai) <= uint32(b8+b7))
	ca = b8
aS:
	cb = b9 & base.B2i32(uint32(ca+-16384) <= uint32(ai))
aR:
	m.G0 = ai
	if cb == 0 {
		goto I
	}
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g3 != 0 {
		d = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
	if am == 4000 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O != 0 {
		goto aT
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn5197(m, gX, 8)
	a = m.M
	if q == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*int32)(unsafe.Add(a, uint32(q+4))) = cr
aV:
	if q == 0 {
		goto aW
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	if gY == 0 {
		k = q
		goto c
	}
aW:
	ct = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*int32)(unsafe.Add(a, uint32(gZ+88)))
	if cu == ct {
		cv = ct
		goto aX
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	cv = g0
aX:
	if cv == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = g1 + -1
	goto a
f:
	cs = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	am = cs
	goto K
M:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if gD != 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ci != gE {
		aU = ci
		goto aZ
	}
	gF = Fn64(m, l0)
	a = m.M
	if gF < 0 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = gG
aZ:
	gH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(gH+aU<<2)))
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gI != 28 {
		ck = 0
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aU + 1
	ck = cj
a1:
	aV = ck
a2:
	if aV == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	cl = aW + 16
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	if gJ&32 == 0 {
		goto a3
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gK != 60 {
		goto l
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aW+17))))
	if gL != 62 {
		goto l
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aW+18))))
	if gM != 0 {
		goto l
	}
	ak = 0
N:
	if ak != 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gQ != 0 {
		goto O
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gR + -1
a4:
	cr = Fn210(m, l0)
	a = m.M
	if cr != 0 {
		goto aU
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)))
	al = gW
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gC, 16891482)
	a = m.M
	goto M
aQ:
	aj = m.G0
	cc = *(*int32)(unsafe.Add(a, uint32(N+788)))
	cd = 8192
	if uint32(cc+cd) < uint32(aj) {
		ch = 0
		goto a5
	}
	gB = *(*int32)(unsafe.Add(a, uint32(N+792)))
	if gB != 0 {
		cf = 1
		cg = cc
		goto a6
	}
	Fn4007(m, N)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(N+788)))
	cf = base.B2i32(uint32(aj) <= uint32(ce+cd))
	cg = ce
a6:
	ch = cf & base.B2i32(uint32(cg+-16384) <= uint32(aj))
a5:
	m.G0 = aj
	if ch == 0 {
		goto M
	}
	goto J
a7:
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if ak != 0 {
		al = cq
		goto f
	}
	goto a4
k:
	gU = *(*int32)(unsafe.Add(a, uint32(b)))
	al = gU + -1
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aV = 0
	goto a2
O:
	cn = 0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*int32)(unsafe.Add(a, uint32(gS+88)))
	if co == cn {
		cp = cn
		goto a8
	}
	gT = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = gT
a8:
	if cp == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto k
a3:
	gP = Fn9534(m, cl, 16980146)
	a = m.M
	ak = gP
	goto N
l:
	cm = 0
	gN = *(*int32)(unsafe.Add(a, _consts[2]))
	gO = Fn88(m, l0, gN, cm, 17030679, cm)
	a = m.M
	ak = -1
	goto N
aY:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = g2 + -1
	if q != 0 {
		h = cw
		i = q
		goto b
	}
	am = cw
	goto K
P:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g6 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cD != g7 {
		aX = cD
		goto a9
	}
	g8 = Fn64(m, l0)
	a = m.M
	if g8 < 0 {
		goto ba
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = g9
a9:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(ha+aX<<2)))
	hb = *(*int32)(unsafe.Add(a, uint32(cE)))
	if hb != 29 {
		cF = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aX + 1
	cF = cE
bb:
	cG = cF
bc:
	if cG == 0 {
		goto m
	}
	cH = Fn210(m, l0)
	a = m.M
	if cH == 0 {
		goto m
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn5197(m, hc, 8)
	a = m.M
	if r == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	*(*int32)(unsafe.Add(a, uint32(r+4))) = cH
bd:
	if r == 0 {
		goto be
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if hd == 0 {
		k = r
		goto c
	}
be:
	cI = 0
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(he+88)))
	if cJ == cI {
		cK = cI
		goto bf
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	cK = hf
bf:
	if cK == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
m:
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	P = cL
bh:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	hi = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if hi == 0 {
		ap = P
		dc = cN
		goto Q
	}
	if cN != 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
	if P == 4000 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q != 0 {
		goto bi
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g5, 16891482)
	a = m.M
	goto P
aT:
	an = m.G0
	cx = *(*int32)(unsafe.Add(a, uint32(O+788)))
	cy = 8192
	if uint32(cx+cy) < uint32(an) {
		cC = 0
		goto bj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(O+792)))
	if g4 != 0 {
		cA = 1
		cB = cx
		goto bk
	}
	Fn4007(m, O)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(O+788)))
	cA = base.B2i32(uint32(an) <= uint32(cz+cy))
	cB = cz
bk:
	cC = cA & base.B2i32(uint32(cB+-16384) <= uint32(an))
bj:
	m.G0 = an
	if cC == 0 {
		goto P
	}
	goto L
bg:
	hh = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = hh + -1
	if r != 0 {
		h = cM
		i = r
		goto b
	}
	P = cM
	goto bh
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cG = 0
	goto bc
Q:
	if dc != 0 {
		d = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
	if ap == 4000 {
		goto S
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if R != 0 {
		goto bl
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	if hl != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cU != hm {
		aY = cU
		goto bm
	}
	hn = Fn64(m, l0)
	a = m.M
	if hn < 0 {
		goto bn
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = ho
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(hp+aY<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if hq != 20 {
		cW = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aY + 1
	cW = cV
bo:
	A = cW
bp:
	if A == 0 {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cX != hr {
		aZ = cX
		goto bq
	}
	hs = Fn64(m, l0)
	a = m.M
	if hs < 0 {
		goto br
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = ht
bq:
	hu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(hu+aZ<<2)))
	hv = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hv != 21 {
		cZ = 0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aZ + 1
	cZ = cY
bs:
	B = cZ
bt:
	if B == 0 {
		goto g
	}
	hw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	hx = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if hw != hx {
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(A+24)))
	hz = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if hy != hz {
		goto U
	}
	c0 = 0
	hA = *(*int32)(unsafe.Add(a, _consts[2]))
	hB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	c1 = 16
	c2 = *(*int32)(unsafe.Add(a, uint32(A+c1)))
	hC = *(*int32)(unsafe.Add(a, uint32(B+20)))
	c3 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	hD = m.G0
	a0 = hD - c1
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = c0
	c4 = -5
	if c2 == c4 {
		goto bu
	}
	c5 = c2 + 1
bv:
	c6 = -5
	if c3 == c6 {
		goto bw
	}
	c7 = c3 + 1
bx:
	hE = Fn89(m, l0, hA, hB, c5, hC, c7, 16977392, c0)
	a = m.M
	m.G0 = a0 + 16
U:
	c8 = 0
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = *(*int32)(unsafe.Add(a, uint32(hF+88)))
	if c9 == c8 {
		da = c8
		goto by
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = hG
by:
	if da == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	db = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = db
	dc = hI
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hk, 16891482)
	a = m.M
	goto T
bi:
	ao = m.G0
	cO = *(*int32)(unsafe.Add(a, uint32(Q+788)))
	cP = 8192
	if uint32(cO+cP) < uint32(ao) {
		cT = 0
		goto bz
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q+792)))
	if hj != 0 {
		cR = 1
		cS = cO
		goto bA
	}
	Fn4007(m, Q)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(Q+788)))
	cR = base.B2i32(uint32(ao) <= uint32(cQ+cP))
	cS = cQ
bA:
	cT = cR & base.B2i32(uint32(cS+-16384) <= uint32(ao))
bz:
	m.G0 = ao
	if cT == 0 {
		goto T
	}
	goto R
bn:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = 0
	goto bt
bu:
	c5 = c4
	goto bv
bw:
	c7 = c6
	goto bx
V:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if hL != 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dj != hM {
		a1 = dj
		goto bB
	}
	hN = Fn64(m, l0)
	a = m.M
	if hN < 0 {
		goto bC
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = hO
bB:
	hP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(hP+a1<<2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hQ != 20 {
		dl = 0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a1 + 1
	dl = dk
bD:
	dm = dl
bE:
	if dm == 0 {
		goto n
	}
	dn = Fn210(m, l0)
	a = m.M
	if dn == 0 {
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn5197(m, hR, 8)
	a = m.M
	if s == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dn
bF:
	if s == 0 {
		goto bG
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if hS == 0 {
		k = s
		goto c
	}
bG:
	do = 0
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, uint32(hT+88)))
	if dp == do {
		dq = do
		goto bH
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	dq = hU
bH:
	if dq == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
n:
	hV = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ar = dr
bJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if hX != 0 {
		d = ar
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 1
	if ar == 4000 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		goto bK
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hK, 16891482)
	a = m.M
	goto V
bl:
	aq = m.G0
	dd = *(*int32)(unsafe.Add(a, uint32(R+788)))
	de = 8192
	if uint32(dd+de) < uint32(aq) {
		di = 0
		goto bL
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(R+792)))
	if hJ != 0 {
		dg = 1
		dh = dd
		goto bM
	}
	Fn4007(m, R)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(R+788)))
	dg = base.B2i32(uint32(aq) <= uint32(df+de))
	dh = df
bM:
	di = dg & base.B2i32(uint32(dh+-16384) <= uint32(aq))
bL:
	m.G0 = aq
	if di == 0 {
		goto V
	}
	goto S
bI:
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	ds = hW + -1
	if s != 0 {
		h = ds
		i = s
		goto b
	}
	ar = ds
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dm = 0
	goto bE
X:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h0 != 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dz != h1 {
		a2 = dz
		goto bN
	}
	h2 = Fn64(m, l0)
	a = m.M
	if h2 < 0 {
		goto bO
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = h3
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dA = *(*int32)(unsafe.Add(a, uint32(h4+a2<<2)))
	h5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if h5 != 30 {
		dB = 0
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a2 + 1
	dB = dA
bP:
	dC = dB
bQ:
	if dC == 0 {
		goto o
	}
	dD = Fn210(m, l0)
	a = m.M
	if dD == 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn5197(m, h6, 8)
	a = m.M
	if t == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 6
	*(*int32)(unsafe.Add(a, uint32(t+4))) = dD
bR:
	if t == 0 {
		goto bS
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h7 == 0 {
		k = t
		goto c
	}
bS:
	dE = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*int32)(unsafe.Add(a, uint32(h8+88)))
	if dF == dE {
		dG = dE
		goto bT
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	dG = h9
bT:
	if dG == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
o:
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	dH = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	at = dH
bV:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic != 0 {
		d = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	if at == 4000 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if T != 0 {
		goto bW
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hZ, 16891482)
	a = m.M
	goto X
bK:
	as = m.G0
	dt = *(*int32)(unsafe.Add(a, uint32(S+788)))
	du = 8192
	if uint32(dt+du) < uint32(as) {
		dy = 0
		goto bX
	}
	hY = *(*int32)(unsafe.Add(a, uint32(S+792)))
	if hY != 0 {
		dw = 1
		dx = dt
		goto bY
	}
	Fn4007(m, S)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(S+788)))
	dw = base.B2i32(uint32(as) <= uint32(dv+du))
	dx = dv
bY:
	dy = dw & base.B2i32(uint32(dx+-16384) <= uint32(as))
bX:
	m.G0 = as
	if dy == 0 {
		goto X
	}
	goto W
bU:
	ib = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = ib + -1
	if t != 0 {
		h = dI
		i = t
		goto b
	}
	at = dI
	goto bV
bO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dC = 0
	goto bQ
Z:
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	if ig != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ih = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dP != ih {
		a3 = dP
		goto bZ
	}
	ii = Fn64(m, l0)
	a = m.M
	if ii < 0 {
		goto b0
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a3 = ij
bZ:
	ik = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ik+a3<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if il != 21 {
		dR = 0
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a3 + 1
	dR = dQ
b1:
	dS = dR
b2:
	if dS == 0 {
		goto p
	}
	dT = Fn210(m, l0)
	a = m.M
	if dT == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = Fn5197(m, im, 8)
	a = m.M
	if u == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 5
	*(*int32)(unsafe.Add(a, uint32(u+4))) = dT
b3:
	if u == 0 {
		goto b4
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in == 0 {
		k = u
		goto c
	}
b4:
	dU = 0
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*int32)(unsafe.Add(a, uint32(io+88)))
	if dV == dU {
		dW = dU
		goto b5
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	dW = ip
b5:
	if dW == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
p:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	dX = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	av = dX
b7:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if is != 0 {
		d = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	if av == 4000 {
		goto aa
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto b8
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ie, 16891482)
	a = m.M
	goto Z
bW:
	au = m.G0
	dJ = *(*int32)(unsafe.Add(a, uint32(T+788)))
	dK = 8192
	if uint32(dJ+dK) < uint32(au) {
		dO = 0
		goto b9
	}
	id = *(*int32)(unsafe.Add(a, uint32(T+792)))
	if id != 0 {
		dM = 1
		dN = dJ
		goto ca
	}
	Fn4007(m, T)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(T+788)))
	dM = base.B2i32(uint32(au) <= uint32(dL+dK))
	dN = dL
ca:
	dO = dM & base.B2i32(uint32(dN+-16384) <= uint32(au))
b9:
	m.G0 = au
	if dO == 0 {
		goto Z
	}
	goto Y
b6:
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = ir + -1
	if u != 0 {
		h = dY
		i = u
		goto b
	}
	av = dY
	goto b7
b0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dS = 0
	goto b2
ab:
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	if iv != 0 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d5 != iw {
		a4 = d5
		goto cb
	}
	ix = Fn64(m, l0)
	a = m.M
	if ix < 0 {
		goto cc
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = iy
cb:
	iz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(iz+a4<<2)))
	iA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iA != 721 {
		d7 = 0
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a4 + 1
	d7 = d6
cd:
	d8 = d7
ce:
	if d8 == 0 {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d9 != iB {
		a5 = d9
		goto cf
	}
	iC = Fn64(m, l0)
	a = m.M
	if iC < 0 {
		goto cg
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = iD
cf:
	iE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(iE+a5<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if iF != 713 {
		eb = 0
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a5 + 1
	eb = ea
ch:
	ec = eb
ci:
	if ec == 0 {
		goto h
	}
	ed = Fn210(m, l0)
	a = m.M
	if ed == 0 {
		goto h
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn5197(m, iG, 8)
	a = m.M
	if v == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 10
	*(*int32)(unsafe.Add(a, uint32(v+4))) = ed
cj:
	if v == 0 {
		goto ck
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	if iH == 0 {
		k = v
		goto c
	}
ck:
	ee = 0
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	ef = *(*int32)(unsafe.Add(a, uint32(iI+88)))
	if ef == ee {
		eg = ee
		goto cl
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	eg = iJ
cl:
	if eg == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
h:
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	ax = eh
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if iM != 0 {
		d = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
	if ax == 4000 {
		goto ac
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if V != 0 {
		goto co
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	iu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, iu, 16891482)
	a = m.M
	goto ab
b8:
	aw = m.G0
	dZ = *(*int32)(unsafe.Add(a, uint32(U+788)))
	d0 = 8192
	if uint32(dZ+d0) < uint32(aw) {
		d4 = 0
		goto cp
	}
	it = *(*int32)(unsafe.Add(a, uint32(U+792)))
	if it != 0 {
		d2 = 1
		d3 = dZ
		goto cq
	}
	Fn4007(m, U)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(U+788)))
	d2 = base.B2i32(uint32(aw) <= uint32(d1+d0))
	d3 = d1
cq:
	d4 = d2 & base.B2i32(uint32(d3+-16384) <= uint32(aw))
cp:
	m.G0 = aw
	if d4 == 0 {
		goto ab
	}
	goto aa
cm:
	iL = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = iL + -1
	if v != 0 {
		h = ei
		i = v
		goto b
	}
	ax = ei
	goto cn
cc:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d8 = 0
	goto ce
cg:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ec = 0
	goto ci
ad:
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	if iP != 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ep != iQ {
		a6 = ep
		goto cr
	}
	iR = Fn64(m, l0)
	a = m.M
	if iR < 0 {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a6 = iS
cr:
	iT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(iT+a6<<2)))
	iU = *(*int32)(unsafe.Add(a, uint32(eq)))
	if iU != 713 {
		er = 0
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a6 + 1
	er = eq
ct:
	es = er
cu:
	if es == 0 {
		goto q
	}
	et = Fn210(m, l0)
	a = m.M
	if et == 0 {
		goto q
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn5197(m, iV, 8)
	a = m.M
	if w == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 9
	*(*int32)(unsafe.Add(a, uint32(w+4))) = et
cv:
	if w == 0 {
		goto cw
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if iW == 0 {
		k = w
		goto c
	}
cw:
	eu = 0
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*int32)(unsafe.Add(a, uint32(iX+88)))
	if ev == eu {
		ew = eu
		goto cx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	ew = iY
cx:
	if ew == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
q:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	az = ex
cz:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	i1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i1 != 0 {
		d = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	if az == 4000 {
		goto ae
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if W != 0 {
		goto cA
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, iO, 16891482)
	a = m.M
	goto ad
co:
	ay = m.G0
	ej = *(*int32)(unsafe.Add(a, uint32(V+788)))
	ek = 8192
	if uint32(ej+ek) < uint32(ay) {
		eo = 0
		goto cB
	}
	iN = *(*int32)(unsafe.Add(a, uint32(V+792)))
	if iN != 0 {
		em = 1
		en = ej
		goto cC
	}
	Fn4007(m, V)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(V+788)))
	em = base.B2i32(uint32(ay) <= uint32(el+ek))
	en = el
cC:
	eo = em & base.B2i32(uint32(en+-16384) <= uint32(ay))
cB:
	m.G0 = ay
	if eo == 0 {
		goto ad
	}
	goto ac
cy:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ey = i0 + -1
	if w != 0 {
		h = ey
		i = w
		goto b
	}
	az = ey
	goto cz
cs:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	es = 0
	goto cu
af:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i4 != 0 {
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eF != i5 {
		a7 = eF
		goto cD
	}
	i6 = Fn64(m, l0)
	a = m.M
	if i6 < 0 {
		goto cE
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = i7
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(i8+a7<<2)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if i9 != 597 {
		eH = 0
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7 + 1
	eH = eG
cF:
	eI = eH
cG:
	if eI == 0 {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ja = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eJ != ja {
		a8 = eJ
		goto cH
	}
	jb = Fn64(m, l0)
	a = m.M
	if jb < 0 {
		goto cI
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = jc
cH:
	jd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(jd+a8<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(eK)))
	if je != 721 {
		eL = 0
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a8 + 1
	eL = eK
cJ:
	eM = eL
cK:
	if eM == 0 {
		goto i
	}
	eN = Fn210(m, l0)
	a = m.M
	if eN == 0 {
		goto i
	}
	eO = 8
	jf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn5197(m, jf, eO)
	a = m.M
	if x == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	*(*int32)(unsafe.Add(a, uint32(x+4))) = eN
cL:
	if x == 0 {
		goto cM
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	if jg == 0 {
		k = x
		goto c
	}
cM:
	eP = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = *(*int32)(unsafe.Add(a, uint32(jh+88)))
	if eQ == eP {
		eR = eP
		goto cN
	}
	ji = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	eR = ji
cN:
	if eR == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
i:
	jj = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	aB = eS
cP:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	jl = *(*int32)(unsafe.Add(a, uint32(c)))
	if jl != 0 {
		d = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 1
	if aB == 4000 {
		goto ag
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X != 0 {
		goto cQ
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, i3, 16891482)
	a = m.M
	goto af
cA:
	aA = m.G0
	ez = *(*int32)(unsafe.Add(a, uint32(W+788)))
	eA = 8192
	if uint32(ez+eA) < uint32(aA) {
		eE = 0
		goto cR
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(W+792)))
	if i2 != 0 {
		eC = 1
		eD = ez
		goto cS
	}
	Fn4007(m, W)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(W+788)))
	eC = base.B2i32(uint32(aA) <= uint32(eB+eA))
	eD = eB
cS:
	eE = eC & base.B2i32(uint32(eD+-16384) <= uint32(aA))
cR:
	m.G0 = aA
	if eE == 0 {
		goto af
	}
	goto ae
cO:
	jk = *(*int32)(unsafe.Add(a, uint32(b)))
	eT = jk + -1
	if x != 0 {
		h = eT
		i = x
		goto b
	}
	aB = eT
	goto cP
cE:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eI = 0
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eM = 0
	goto cK
ah:
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	if jo != 0 {
		goto ai
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e0 != jq {
		a9 = e0
		goto cT
	}
	jr = Fn64(m, l0)
	a = m.M
	if jr < 0 {
		goto cU
	}
	js = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = js
cT:
	jt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(jt+a9<<2)))
	ju = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ju != 597 {
		e2 = 0
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a9 + 1
	e2 = e1
cV:
	e3 = e2
cW:
	if e3 == 0 {
		goto aj
	}
	e4 = Fn210(m, l0)
	a = m.M
	if e4 == 0 {
		goto aj
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn5197(m, jv, 8)
	a = m.M
	if y == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	*(*int32)(unsafe.Add(a, uint32(y+4))) = e4
cX:
	if y == 0 {
		goto cY
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	if jw == 0 {
		k = y
		goto c
	}
cY:
	e5 = 0
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	e6 = *(*int32)(unsafe.Add(a, uint32(jx+88)))
	if e6 == e5 {
		e7 = e5
		goto cZ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	e7 = jy
cZ:
	if e7 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ai:
	e8 = l0 + 88
	jz = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = jz + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	d = e9
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, jn, 16891482)
	a = m.M
	goto ah
cQ:
	aC = m.G0
	eU = *(*int32)(unsafe.Add(a, uint32(X+788)))
	eV = 8192
	if uint32(eU+eV) < uint32(aC) {
		eZ = 0
		goto c0
	}
	jm = *(*int32)(unsafe.Add(a, uint32(X+792)))
	if jm != 0 {
		eX = 1
		eY = eU
		goto c1
	}
	Fn4007(m, X)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(X+788)))
	eX = base.B2i32(uint32(aC) <= uint32(eW+eV))
	eY = eW
c1:
	eZ = eX & base.B2i32(uint32(eY+-16384) <= uint32(aC))
c0:
	m.G0 = aC
	if eZ == 0 {
		goto ah
	}
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = jp
	goto ai
cU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e3 = 0
	goto cW
az:
	jD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(f) < 1073741825 {
		goto c2
	}
	jE = Fn4493(m)
	a = m.M
	g = 0
r:
	if g == 0 {
		goto c3
	}
	if f < 1 {
		goto ak
	}
	if uint32(f) < 4 {
		ff = 0
		goto c4
	}
	fb = 0
	z = fb
	fc = fb
c5:
	aD = 4
	aE = g + aD
	jH = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = n + z
	jI = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(jH+z))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	jK = *(*int32)(unsafe.Add(a, uint32(aF+aD)))
	*(*int32)(unsafe.Add(a, uint32(jJ+z+aD))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(aE)))
	fd = 8
	jM = *(*int32)(unsafe.Add(a, uint32(aF+fd)))
	*(*int32)(unsafe.Add(a, uint32(jL+z+fd))) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(aE)))
	fe = 12
	jO = *(*int32)(unsafe.Add(a, uint32(aF+fe)))
	*(*int32)(unsafe.Add(a, uint32(jN+z+fe))) = jO
	bc = fc + aD
	if f&2147483644 != bc {
		z = z + 16
		fc = bc
		goto c5
	}
	if f&3 == 0 {
		goto ak
	}
	ff = bc
c4:
	aG = ff << 2
	fg = aR & 3
c6:
	fh = 4
	jP = *(*int32)(unsafe.Add(a, uint32(g+fh)))
	jQ = *(*int32)(unsafe.Add(a, uint32(n+aG)))
	*(*int32)(unsafe.Add(a, uint32(jP+aG))) = jQ
	fi = fg + -1
	if fi != 0 {
		aG = aG + fh
		fg = fi
		goto c6
	}
ak:
	Fn2582(m, n)
	a = m.M
	fj = l0 + 88
	jR = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = jR + fk
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if be+fk < bd {
		Y = bd
		goto al
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = be<<2 + jS + -4
	fl = be
c7:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(fm+-4) < 3 {
		goto c8
	}
	if fm != 0 {
		Y = bg
		goto al
	}
c8:
	fn = fl + -1
	if 0 < fn {
		bf = bf + -4
		fl = fn
		goto c7
	}
	Y = bg
al:
	if Y == 0 {
		o = bd
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	jU = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	if g != 0 {
		goto c9
	}
	D = 0
da:
	jW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = Fn3890(m, D, jW)
	a = m.M
	if Z == 0 {
		goto s
	}
	if D < 1 {
		goto s
	}
	fo = D & 3
	fp = 4
	fq = *(*int32)(unsafe.Add(a, uint32(g+fp)))
	if uint32(D) < uint32(fp) {
		fx = 0
		goto db
	}
	fr = 0
	aH = fr
	fs = fr
dc:
	aI = Z + aH
	ft = 8
	aJ = fq + aH
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(aI+ft))) = jY
	fu = 12
	fv = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aJ+fv)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(aI+fu))) = j0
	fw = 16
	j1 = *(*int32)(unsafe.Add(a, uint32(aJ+ft)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(aI+fw))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ+fu)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aI+20))) = j4
	bh = fs + fv
	if D&2147483644 != bh {
		aH = aH + fw
		fs = bh
		goto dc
	}
	if fo == 0 {
		goto s
	}
	fx = bh
db:
	fy = fx << 2
	bi = fy + Z + 8
	bj = fq + fy
	fz = fo
dd:
	j5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = j6
	fA = 4
	fB = fz + -1
	if fB != 0 {
		bi = bi + fA
		bj = bj + fA
		fz = fB
		goto dd
	}
s:
	if Z != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
de:
	if g != 0 {
		goto df
	}
	E = 0
dg:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = Fn3727(m, E, j8)
	a = m.M
	if aa == 0 {
		goto t
	}
	if E < 1 {
		goto t
	}
	fC = E & 3
	fD = 4
	fE = *(*int32)(unsafe.Add(a, uint32(g+fD)))
	if uint32(E) < uint32(fD) {
		fK = 0
		goto dh
	}
	fF = 0
	aK = fF
	fG = fF
di:
	aL = aa + aK
	fH = 8
	aM = fE + aK
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = 4
	ka = *(*int32)(unsafe.Add(a, uint32(j9+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fH))) = ka
	fI = 12
	kb = *(*int32)(unsafe.Add(a, uint32(aM+F)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fI))) = kc
	fJ = 16
	kd = *(*int32)(unsafe.Add(a, uint32(aM+fH)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fJ))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aM+fI)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = kg
	bk = fG + F
	if E&2147483644 != bk {
		aK = aK + fJ
		fG = bk
		goto di
	}
	if fC == 0 {
		goto t
	}
	fK = bk
dh:
	fL = fK << 2
	bl = fL + aa + 8
	bm = fE + fL
	fM = fC
dj:
	kh = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = 4
	ki = *(*int32)(unsafe.Add(a, uint32(kh+bn)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ki
	fN = fM + -1
	if fN != 0 {
		bl = bl + bn
		bm = bm + bn
		fM = fN
		goto dj
	}
t:
	if aa != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
dk:
	kj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aO != 0 {
		goto dl
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, kl, 16892909)
	a = m.M
	ab = kk
am:
	if ab == 0 {
		goto dm
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if km == 0 {
		o = ab
		goto d
	}
dm:
	fO = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = *(*int32)(unsafe.Add(a, uint32(kn+88)))
	if fP == fO {
		fQ = fO
		goto dn
	}
	ko = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	fQ = ko
dn:
	if fQ == 0 {
		o = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto x
c3:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	kq = Fn1228(m, kp)
	a = m.M
	goto e
c2:
	if f != 0 {
		goto do
	}
	ba = 0
dp:
	if !(uint32(ba) < 4294967284) {
		jF = Fn4493(m)
		a = m.M
		g = 0
		goto r
	}
	bb = ba + 12
	C = Fn5197(m, jD, bb)
	a = m.M
	if C != 0 {
		goto dq
	}
	jG = Fn4493(m)
	a = m.M
	g = 0
	goto r
do:
	ba = f<<2 + -4
	goto dp
dq:
	if bb == 0 {
		goto dr
	}
	base.MemoryFill(m, C, int32(0), bb)
dr:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = C + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	g = C
	goto r
c9:
	jV = *(*int32)(unsafe.Add(a, uint32(g)))
	D = jV
	goto da
df:
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	E = j7
	goto dg
dl:
	l = Fn5197(m, kj, 36)
	a = m.M
	if l == 0 {
		ab = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = jT
	*(*int32)(unsafe.Add(a, uint32(l+28))) = jU
	*(*int32)(unsafe.Add(a, uint32(l+24))) = f4
	*(*int32)(unsafe.Add(a, uint32(l+20))) = f5
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aO
	ab = l
	goto am
	goto C
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, A, eb, aJ, P, bt, aK, aL, aM, aN, aO, ec, v, ed, ee, ef int32
	var ad, eg, bu, bv, bw, bx, eh, aP, aQ, by, ei, ae, bz, bA, ej, bB int32
	var af, bC, bD, aR, ek, bE, el, bF, T, k, bG, em, bH, s, ag, l int32
	var ah, bI, bJ, U, bK, ai, aj, en, eo, bL, n, bM, bN, bO, ep, bP int32
	var bQ, bR, bS, bT, aS, bU, eq, bV, er, b, bW, aT, Q, z, es, et int32
	var bX, V, eu, ev, aU, ak, al, aV, w, ew, h, ex, ey, ez, eA, B int32
	var bY, eB, bZ, b0, b1, C, b2, b3, b4, aW, b5, eC, b6, eD, eE, eF int32
	var b7, eG, b8, aX, eH, eI, aY, am, b9, ca, cb, aZ, R, eJ, eK, x int32
	var eL, e, eM, eN, eO, eP, D, cc, eQ, cd, ce, cf, E, cg, ch, ci int32
	var a0, cj, eR, eS, eT, eU, ck, eV, cl, a1, eW, eX, a2, an, cm, cn int32
	var W, eY, eZ, co, a3, cp, ao, ap, e0, e1, cq, cr, cs, ct, e2, cu int32
	var a4, e3, e4, e5, cv, cw, X, cx, aq, ar, e6, e7, cy, o, cz, cA int32
	var cB, e8, cC, cD, cE, cF, cG, a5, cH, e9, cI, fa, c, cJ, as, Y int32
	var Z, S, fb, i, cK, y, fc, fd, fe, ff, F, cL, fg, cM, cN, cO int32
	var G, cP, cQ, aa, cR, a6, cS, fh, cT, fi, fj, fk, cU, fl, cV, a7 int32
	var fm, fn, a8, at, cW, cX, a9, cY, cZ, c0, ab, c1, au, av, fo, fp int32
	var c2, p, c3, c4, c5, fq, c6, c7, c8, c9, da, ba, db, fr, dc, fs int32
	var d, dd, ac, aw, bb, ax, bc, t, ft, j, fu, fv, fw, fx, H, de int32
	var fy, df, dg, dh, I, di, dj, dk, bd, dl, fz, dm, fA, fB, fC, dn int32
	var fD, do, be, fE, fF, bf, ay, dp, dq, dr, bg, ds, fG, q, az, f int32
	var fH, fI, fJ, fK, J, dt, fL, du, dv, dw, K, dx, dy, dz, bh, dA int32
	var fM, fN, fO, fP, dB, fQ, dC, bi, fR, fS, bj, aA, dD, dE, fT, fU int32
	var dF, bk, dG, aB, aC, fV, fW, dH, dI, dJ, bl, dK, dL, dM, aD, aE int32
	var bm, aF, u, fX, g, fY, fZ, f0, f1, L, dN, f2, dO, dP, dQ, N int32
	var dR, dS, dT, bn, dU, f3, f4, f5, f6, dV, f7, dW, bo, f8, f9, bp int32
	var aG, dX, dY, dZ, ga, gb, d0, bq, d1, aH, aI, gc, gd, d2, d3, d4 int32
	var br, d5, d6, r, d7, d8, O, d9, ge, bs int32
	ea = m.G0
	A = ea - 64
	m.G0 = A
	if l3 == 0 {
		goto an
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aJ = eb + l2
A:
	P = 0
	bt = Fn4625(m, l1, l2, P, l3, 19573948, P, 2, P, P, A+12)
	a = m.M
	if bt == P {
		bs = P
		goto B
	}
	aK = bt
	aL = aJ
ao:
	aM = -1
	if aL != 0 {
		goto ap
	}
	T = 19619644
	k = aM
j:
	bG = l0 + 24
	em = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
	bH = 2147483647
	if uint32(k) < uint32(bH) {
		goto aq
	}
	s = bH
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if T != 19619644 {
		goto as
	}
	ah = 0
	bI = 11
	if uint32(k) < uint32(bI) {
		goto at
	}
	bJ = bI
au:
	U = bJ + 1
	if -1 < U {
		goto av
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	b = 0
C:
	if b == 0 {
		O = ah
		goto e
	}
	bW = ag + -1
	if k == 0 {
		aZ = bW
		goto D
	}
	aT = bW
	Q = 0
aw:
	if aT < 0 {
		W = Q
		goto f
	}
	z = aT
ax:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l+z))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es<<2)+uint32(_consts[4]))))
	if et&8 != 0 {
		goto ay
	}
	bX = -1
	if z != 0 {
		goto az
	}
	ak = bX
	al = z
E:
	aV = z - al
	w = aV + 1
	if -1 < w {
		goto aA
	}
	ew = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ew, 16883941)
	a = m.M
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d7 {
		O = ah
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	if d8 != 0 {
		O = ah
		goto e
	}
	Fn2323(m, b)
	a = m.M
	O = ah
e:
	d9 = l0 + 24
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ge + -1
	bs = O
B:
	m.G0 = A + 64
	return bs
an:
	if l1 == 0 {
		aJ = l2
		goto A
	}
	if 3 <= uint32(l2) {
		aJ = l2
		goto A
	}
	aK = l1
	aL = l2
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aN != 0 {
		goto aB
	}
	aO = 19619644
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	v = Fn509(m, ec)
	a = m.M
	if v == 0 {
		goto F
	}
	if v != 0 {
		goto aD
	}
	Fn4503(m, 16937622, 714)
	a = m.M
G:
	bB = -1
aE:
	af = bB
H:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto I
	}
	Fn2323(m, v)
	a = m.M
I:
	if af == -1 {
		goto F
	}
	T = aO
	k = af
	goto j
aB:
	if aL == 1 {
		T = aN
		k = aM
		goto j
	}
	aO = aN
	goto aC
F:
	aR = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if bE == aR {
		bF = aR
		goto aF
	}
	el = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = el
aF:
	if bF != 0 {
		bs = aR
		goto B
	}
	T = aO
	k = aM
	goto j
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+87))))
	if ee&1 == 0 {
		ef = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ef, 16928100)
		a = m.M
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if !(15 < uint32(ad)) {
		eg = *(*int32)(unsafe.Add(a, uint32(v+12)))
		af = eg * (1 - ad&3)
		goto H
	}
	bu = 3
	bv = int32(uint32(ad) >> (uint(bu) % 32))
	bw = ad & bu
	bx = bv<<2 + v
	eh = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	aP = eh
	aQ = bx + 4
	by = bv + -1
aG:
	if 3 < uint32(aP) {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ae = ei | aP<<30
	bz = by + -1
	if 0 < bz {
		aP = ae
		aQ = aQ + -4
		by = bz
		goto aG
	}
	if ae < 0 {
		goto aH
	}
	af = ae * (1 - bw)
	goto H
k:
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ej, 16800745)
	a = m.M
	goto G
aH:
	if uint32(bw) < 2 {
		goto k
	}
	bA = -2147483648
	if ae == bA {
		bB = bA
		goto aE
	}
	goto k
aq:
	s = k
	goto ar
as:
	ct = 0
	e2 = Fn524(m, T, A+20, ct)
	a = m.M
	if e2 != 0 {
		O = ct
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	switch a4 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	cZ = 11
	if uint32(k) < uint32(cZ) {
		goto aK
	}
	c0 = cZ
aL:
	ab = c0 + 1
	if -1 < ab {
		goto aM
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
J:
	if d != 0 {
		goto aN
	}
	r = 0
d:
	Fn519(m, A+20)
	a = m.M
	O = r
	goto e
at:
	bJ = k
	goto au
av:
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	if aj == bK {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10]))) = eo + -1
	Fn2386(m, aj)
	a = m.M
	n = aj
aP:
	if U != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
aR:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+3836)))
	bS = bR + 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aS = n + -8
	*(*int32)(unsafe.Add(a, uint32(bT))) = aS
	bU = n + -4
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT | eq&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = U
	*(*int32)(unsafe.Add(a, uint32(n+8))) = U
	bV = bQ + 3824
	er = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = er + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = aS
	b = n
	goto C
K:
	b = bP
	goto C
aO:
	bL = Fn4588(m, 19608672)
	a = m.M
	if bL == 0 {
		bP = bK
		goto K
	}
	n = bL
	goto aP
aQ:
	bM = Fn2580(m, U, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bM
	if bM != 0 {
		goto aR
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto L
	}
	Fn2323(m, n)
	a = m.M
L:
	ep = Fn4493(m)
	a = m.M
	bP = ep
	goto K
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = W
	if b == 0 {
		goto aS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+87))))
	if eZ&2 != 0 {
		goto aT
	}
aS:
	Fn4503(m, 16937432, 3269)
	a = m.M
	cs = -1
aU:
	if cs <= -1 {
		goto a
	}
	O = b
	goto e
D:
	if 0 <= aZ {
		goto aV
	}
	W = s
	goto f
aW:
	aZ = ak
	goto D
az:
	V = z
aX:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1+V))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu<<2)+uint32(_consts[4]))))
	if ev&8 != 0 {
		goto aY
	}
	aU = V + -1
	if aU == 0 {
		ak = bX
		al = aU
		goto E
	}
	V = aU
	goto aX
ay:
	if 0 < z {
		z = z + -1
		goto ax
	}
	W = Q
	goto f
aY:
	ak = V + -1
	al = V
	goto E
aA:
	h = Fn2328(m, 19573120)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	if -1 < w {
		goto aZ
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ey, 16883995)
	a = m.M
	C = ex
l:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = C
	if C != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 == 0 {
		goto M
	}
	goto a
aZ:
	if w == 0 {
		C = 19690960
		goto l
	}
	if !(uint32(w) < 2147483631) {
		ez = 0
		eA = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, eA, 16905618)
		a = m.M
		C = ez
		goto l
	}
	B = Fn2589(m, aV+18)
	a = m.M
	if B == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19575216
	bY = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bY + 1
a2:
	Fn2386(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(B+8))) = w
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(B+w+16))) = uint8(eB)
	b0 = B
a3:
	b1 = b0
a4:
	C = b1
	goto l
a1:
	bZ = Fn4493(m)
	a = m.M
	if bZ != 0 {
		b0 = bZ
		goto a3
	}
	b1 = 0
	goto a4
g:
	cb = Q + 1
	if cb != s {
		aT = ak
		Q = cb
		goto aw
	}
	goto aW
a5:
	if 1073741823 < am {
		goto g
	}
	ca = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
	goto g
M:
	Fn2323(m, h)
	a = m.M
	goto a
a0:
	b4 = 16
	aW = C + b4
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aW
	*(*int32)(unsafe.Add(a, uint32(h+b4))) = aW
	b5 = 8
	eC = *(*int32)(unsafe.Add(a, uint32(C+b5)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = eC
	*(*int32)(unsafe.Add(a, uint32(h+b5))) = w
	if aV == -1 {
		goto m
	}
	b6 = l + al
	if b6 == 0 {
		goto m
	}
	if w == 0 {
		goto m
	}
	base.MemoryCopy(m, aW, b6, w)
m:
	if !(11 < uint32(Q)) {
		eD = *(*int32)(unsafe.Add(a, uint32(b+12)))
		*(*int32)(unsafe.Add(a, uint32(eD+Q<<2))) = h
		goto g
	}
	if h == 0 {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+84)))
	if eF&33554432 == 0 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b7 + 1
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b8 = b + 8
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eG <= aX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = aX + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eH+aX<<2))) = h
	aY = 0
O:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		goto a5
	}
	if 1073741823 < am {
		goto a
	}
	b9 = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto a
	}
	goto M
N:
	Fn4503(m, 16937432, 569)
	a = m.M
	aY = -1
	goto O
a7:
	eI = Fn1700(m, b, h)
	a = m.M
	aY = eI
	goto O
aV:
	R = aZ
a8:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+R))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ<<2)+uint32(_consts[4]))))
	if eK&8 == 0 {
		goto a9
	}
	if 0 < R {
		R = R + -1
		goto a8
	}
	W = s
	goto f
a9:
	x = R + 1
	if !(-1 < x) {
		eL = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, eL, 16883941)
		a = m.M
		goto a
	}
	e = Fn2328(m, 19573120)
	a = m.M
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	if -1 < x {
		goto ba
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, eN, 16883995)
	a = m.M
	E = eM
n:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = E
	if E != 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
ba:
	if x == 0 {
		E = 19690960
		goto n
	}
	if !(uint32(x) < 2147483631) {
		eO = 0
		eP = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, eP, 16905618)
		a = m.M
		E = eO
		goto n
	}
	D = Fn2589(m, R+18)
	a = m.M
	if D == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19575216
	cc = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cc {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cc + 1
bd:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = x
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(D+x+16))) = uint8(eQ)
	ce = D
be:
	cf = ce
bf:
	E = cf
	goto n
bc:
	cd = Fn4493(m)
	a = m.M
	if cd != 0 {
		ce = cd
		goto be
	}
	cf = 0
	goto bf
bb:
	ci = 16
	a0 = E + ci
	*(*int32)(unsafe.Add(a, uint32(e+20))) = a0
	*(*int32)(unsafe.Add(a, uint32(e+ci))) = a0
	cj = 8
	eR = *(*int32)(unsafe.Add(a, uint32(E+cj)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eR
	*(*int32)(unsafe.Add(a, uint32(e+cj))) = x
	if x == 0 {
		goto bg
	}
	base.MemoryCopy(m, a0, l, x)
bg:
	if 11 < uint32(k) {
		goto bh
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eS+s<<2))) = e
o:
	W = s + 1
	goto f
bh:
	if e == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+84)))
	if eU&33554432 == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
bi:
	eV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cl = b + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eV <= a1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eW+a1<<2))) = e
	a2 = 0
Q:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto bk
	}
	if 1073741823 < an {
		goto a
	}
	cm = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
P:
	Fn4503(m, 16937432, 569)
	a = m.M
	a2 = -1
	goto Q
bj:
	eX = Fn1700(m, b, e)
	a = m.M
	a2 = eX
	goto Q
bk:
	if 1073741823 < an {
		goto o
	}
	cn = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
	goto o
aT:
	co = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if co < 2 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = a3 + co<<2 + -4
	if uint32(cp) <= uint32(a3) {
		goto R
	}
	ao = a3
	ap = cp
bl:
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = e1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e0
	cq = ao + 4
	cr = ap + -4
	if uint32(cq) < uint32(cr) {
		ao = cq
		ap = cr
		goto bl
	}
R:
	cs = 0
	goto aU
b:
	br = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		r = br
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		r = br
		goto d
	}
	Fn2323(m, c)
	a = m.M
	r = br
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = dZ
	if c == 0 {
		goto bm
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+87))))
	if gb&2 != 0 {
		goto bn
	}
bm:
	Fn4503(m, 16937432, 3269)
	a = m.M
	d4 = -1
bo:
	if d4 <= -1 {
		goto b
	}
	r = c
	goto d
T:
	u = bm + 1
	if -1 < u {
		goto bp
	}
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fX, 16883941)
	a = m.M
	goto b
p:
	if aD <= -2 {
		dZ = aE
		goto S
	}
	bm = aD
	aF = aE
	goto T
U:
	bm = dM
	aF = s
	goto T
aJ:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = 11
	if uint32(k) < uint32(cv) {
		goto bq
	}
	cw = cv
br:
	X = cw + 1
	if -1 < X {
		goto bs
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
V:
	if c != 0 {
		goto bt
	}
	r = 0
	goto d
aI:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e4, 16837753)
	a = m.M
	r = e3
	goto d
bt:
	cJ = 0
	as = ag + -1
	if as < cJ {
		aD = as
		aE = cJ
		goto p
	}
	if k == 0 {
		dM = as
		goto U
	}
	Y = as
	Z = 0
bu:
	S = 0
bv:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l+Y+S))))
	if fb != e5&255 {
		goto bw
	}
	i = Fn2328(m, 19573120)
	a = m.M
	if i == 0 {
		goto b
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(i+24))) = cK
	y = cK - S
	if -1 < y {
		goto bx
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fd, 16883995)
	a = m.M
	G = fc
q:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = G
	if G != 0 {
		goto by
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ == 0 {
		goto W
	}
	goto b
bq:
	cw = k
	goto br
bs:
	cx = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	if ar == cx {
		goto bz
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9]))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10]))) = e7 + -1
	Fn2386(m, ar)
	a = m.M
	o = ar
bA:
	if X != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
bC:
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+3836)))
	cF = cE + 4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	a5 = o + -8
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = o + -4
	e9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG | e9&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = X
	*(*int32)(unsafe.Add(a, uint32(o+8))) = X
	cI = cD + 3824
	fa = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cE
	*(*int32)(unsafe.Add(a, uint32(cF))) = a5
	c = o
	goto V
X:
	c = cC
	goto V
bz:
	cy = Fn4588(m, 19608672)
	a = m.M
	if cy == 0 {
		cC = cx
		goto X
	}
	o = cy
	goto bA
bB:
	cz = Fn2580(m, X, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cz
	if cz != 0 {
		goto bC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto Y
	}
	Fn2323(m, o)
	a = m.M
Y:
	e8 = Fn4493(m)
	a = m.M
	cC = e8
	goto X
bw:
	cY = S + -1
	if 0 < Y+cY+1 {
		S = cY
		goto bv
	}
	aD = Y
	aE = Z
	goto p
bx:
	if y == 0 {
		G = 19690960
		goto q
	}
	if !(uint32(y) < 2147483631) {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ff, 16905618)
		a = m.M
		G = fe
		goto q
	}
	F = Fn2589(m, y+17)
	a = m.M
	if F == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19575216
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cL + 1
bE:
	Fn2386(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = y
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(F+y+16))) = uint8(fg)
	cN = F
bF:
	cO = cN
bG:
	G = cO
	goto q
bD:
	cM = Fn4493(m)
	a = m.M
	if cM != 0 {
		cN = cM
		goto bF
	}
	cO = 0
	goto bG
h:
	a9 = Z + 1
	if aa <= 0 {
		goto bH
	}
	if a9 == s {
		goto bI
	}
	Y = aa + -1
	Z = a9
	goto bu
bJ:
	if 1073741823 < at {
		goto h
	}
	cX = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
	goto h
W:
	Fn2323(m, i)
	a = m.M
	goto b
by:
	aa = Y + S
	cR = 16
	a6 = G + cR
	*(*int32)(unsafe.Add(a, uint32(i+20))) = a6
	*(*int32)(unsafe.Add(a, uint32(i+cR))) = a6
	cS = 8
	fh = *(*int32)(unsafe.Add(a, uint32(G+cS)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fh
	*(*int32)(unsafe.Add(a, uint32(i+cS))) = y
	if S == 0 {
		goto r
	}
	cT = aa + l + 1
	if cT == 0 {
		goto r
	}
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, a6, cT, y)
r:
	if !(11 < uint32(Z)) {
		fi = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(fi+Z<<2))) = i
		goto h
	}
	if i == 0 {
		goto Z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+84)))
	if fk&33554432 == 0 {
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
bK:
	fl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cV = c + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fl <= a7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7 + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fm+a7<<2))) = i
	a8 = 0
aa:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 0 {
		goto bJ
	}
	if 1073741823 < at {
		goto b
	}
	cW = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto b
	}
	goto W
Z:
	Fn4503(m, 16937432, 569)
	a = m.M
	a8 = -1
	goto aa
bL:
	fn = Fn1700(m, c, i)
	a = m.M
	a8 = fn
	goto aa
bI:
	dM = aa + -1
	goto U
bH:
	aD = aa + -1
	aE = a9
	goto p
aN:
	if k != 0 {
		goto bM
	}
	bg = ag
	ds = 0
bN:
	if -1 < bg {
		q = bg
		az = ds
		goto ab
	}
	fG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fG, 16883941)
	a = m.M
c:
	bl = 0
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		r = bl
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		r = bl
		goto d
	}
	Fn2323(m, d)
	a = m.M
	r = bl
	goto d
aK:
	c0 = k
	goto aL
aM:
	c1 = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	if av == c1 {
		goto bO
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9]))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10]))) = fp + -1
	Fn2386(m, av)
	a = m.M
	p = av
bP:
	if ab != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
bR:
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+3836)))
	c9 = c8 + 4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ba = p + -8
	*(*int32)(unsafe.Add(a, uint32(da))) = ba
	db = p + -4
	fr = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = da | fr&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ab
	dc = c7 + 3824
	fs = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fs + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c8
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	d = p
	goto J
ac:
	d = c6
	goto J
bO:
	c2 = Fn4588(m, 19608672)
	a = m.M
	if c2 == 0 {
		c6 = c1
		goto ac
	}
	p = c2
	goto bP
bQ:
	c3 = Fn2580(m, ab, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c3
	if c3 != 0 {
		goto bR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ad
	}
	Fn2323(m, p)
	a = m.M
ad:
	fq = Fn4493(m)
	a = m.M
	c6 = fq
	goto ac
ab:
	f = Fn2328(m, 19573120)
	a = m.M
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < q {
		goto bS
	}
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fI, 16883995)
	a = m.M
	K = fH
s:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = K
	if K != 0 {
		goto bT
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
	goto c
bM:
	dd = 0
	ac = ag
	aw = dd
	bb = dd
bU:
	ax = Fn738(m, l, ac, cu, a4, -1, 2)
	a = m.M
	if 0 <= ax {
		goto bV
	}
	bg = ac
	ds = aw
	goto bN
bW:
	q = ax
	az = s
	goto ab
bV:
	bc = ax + a4
	t = ac - bc
	if !(-1 < t) {
		ft = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, ft, 16883941)
		a = m.M
		goto c
	}
	j = Fn2328(m, 19573120)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 0
	if -1 < t {
		goto bX
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fv, 16883995)
	a = m.M
	I = fu
t:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = I
	if I != 0 {
		goto bY
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj == 0 {
		goto ae
	}
	goto c
bX:
	if t == 0 {
		I = 19690960
		goto t
	}
	if !(uint32(t) < 2147483631) {
		fw = 0
		fx = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fx, 16905618)
		a = m.M
		I = fw
		goto t
	}
	H = Fn2589(m, t+17)
	a = m.M
	if H == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19575216
	de = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < de {
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = de + 1
b0:
	Fn2386(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = t
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(H+t+16))) = uint8(fy)
	dg = H
b1:
	dh = dg
b2:
	I = dh
	goto t
bZ:
	df = Fn4493(m)
	a = m.M
	if df != 0 {
		dg = df
		goto b1
	}
	dh = 0
	goto b2
i:
	dr = aw + 1
	if s != dr {
		ac = ax
		aw = dr
		bb = bb + 4
		goto bU
	}
	goto bW
b3:
	if 1073741823 < ay {
		goto i
	}
	dq = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
	goto i
ae:
	Fn2323(m, j)
	a = m.M
	goto c
bY:
	dk = 16
	bd = I + dk
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bd
	*(*int32)(unsafe.Add(a, uint32(j+dk))) = bd
	dl = 8
	fz = *(*int32)(unsafe.Add(a, uint32(I+dl)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = fz
	*(*int32)(unsafe.Add(a, uint32(j+dl))) = t
	if ac == bc {
		goto u
	}
	dm = l + bc
	if dm == 0 {
		goto u
	}
	if t == 0 {
		goto u
	}
	base.MemoryCopy(m, bd, dm, t)
u:
	if !(11 < uint32(aw)) {
		fA = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(fA+bb))) = j
		goto i
	}
	if j == 0 {
		goto af
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+84)))
	if fC&33554432 == 0 {
		goto af
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dn + 1
b4:
	fD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	do = d + 8
	be = *(*int32)(unsafe.Add(a, uint32(do)))
	if fD <= be {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = be + 1
	fE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fE+be<<2))) = j
	bf = 0
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		goto b3
	}
	if 1073741823 < ay {
		goto c
	}
	dp = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto c
	}
	goto ae
af:
	Fn4503(m, 16937432, 569)
	a = m.M
	bf = -1
	goto ag
b5:
	fF = Fn1700(m, d, j)
	a = m.M
	bf = fF
	goto ag
bS:
	if q == 0 {
		K = 19690960
		goto s
	}
	if !(uint32(q) < 2147483631) {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, fK, 16905618)
		a = m.M
		K = fJ
		goto s
	}
	J = Fn2589(m, q+17)
	a = m.M
	if J == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19575216
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < dt {
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = dt + 1
b7:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = q
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(J+q+16))) = uint8(fL)
	dv = J
b8:
	dw = dv
b9:
	K = dw
	goto s
b6:
	du = Fn4493(m)
	a = m.M
	if du != 0 {
		dv = du
		goto b8
	}
	dw = 0
	goto b9
bT:
	dz = 16
	bh = K + dz
	*(*int32)(unsafe.Add(a, uint32(f+20))) = bh
	*(*int32)(unsafe.Add(a, uint32(f+dz))) = bh
	dA = 8
	fM = *(*int32)(unsafe.Add(a, uint32(K+dA)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = fM
	*(*int32)(unsafe.Add(a, uint32(f+dA))) = q
	if l == 0 {
		goto v
	}
	if q == 0 {
		goto v
	}
	if q == 0 {
		goto v
	}
	base.MemoryCopy(m, bh, l, q)
v:
	if 11 < az {
		goto ca
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fN+az<<2))) = f
w:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az + 1
	if d == 0 {
		goto cb
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+87))))
	if fU&2 != 0 {
		goto cc
	}
cb:
	Fn4503(m, 16937432, 3269)
	a = m.M
	dJ = -1
cd:
	if dJ <= -1 {
		goto c
	}
	r = d
	goto d
ca:
	if f == 0 {
		goto ah
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+84)))
	if fP&33554432 == 0 {
		goto ah
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dB + 1
ce:
	fQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dC = d + 8
	bi = *(*int32)(unsafe.Add(a, uint32(dC)))
	if fQ <= bi {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = bi + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fR+bi<<2))) = f
	bj = 0
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		goto cg
	}
	if 1073741823 < aA {
		goto c
	}
	dD = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
	goto c
ah:
	Fn4503(m, 16937432, 569)
	a = m.M
	bj = -1
	goto ai
cf:
	fS = Fn1700(m, d, f)
	a = m.M
	bj = fS
	goto ai
cg:
	if 1073741823 < aA {
		goto w
	}
	dE = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto w
	}
	Fn2323(m, f)
	a = m.M
	goto w
cc:
	dF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dF < 2 {
		goto aj
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dG = bk + dF<<2 + -4
	if uint32(dG) <= uint32(bk) {
		goto aj
	}
	aB = bk
	aC = dG
ch:
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	fW = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	dH = aB + 4
	dI = aC + -4
	if uint32(dH) < uint32(dI) {
		aB = dH
		aC = dI
		goto ch
	}
aj:
	dJ = 0
	goto cd
bp:
	g = Fn2328(m, 19573120)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	if -1 < u {
		goto ci
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, fZ, 16883995)
	a = m.M
	N = fY
x:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = N
	if N != 0 {
		goto cj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
ci:
	if u == 0 {
		N = 19690960
		goto x
	}
	if !(uint32(u) < 2147483631) {
		f0 = 0
		f1 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, f1, 16905618)
		a = m.M
		N = f0
		goto x
	}
	L = Fn2589(m, bm+18)
	a = m.M
	if L == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 19575216
	dN = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = dN + 1
cl:
	Fn2386(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = u
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+u+16))) = uint8(f2)
	dP = L
cm:
	dQ = dP
cn:
	N = dQ
	goto x
ck:
	dO = Fn4493(m)
	a = m.M
	if dO != 0 {
		dP = dO
		goto cm
	}
	dQ = 0
	goto cn
cj:
	dT = 16
	bn = N + dT
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bn
	*(*int32)(unsafe.Add(a, uint32(g+dT))) = bn
	dU = 8
	f3 = *(*int32)(unsafe.Add(a, uint32(N+dU)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f3
	*(*int32)(unsafe.Add(a, uint32(g+dU))) = u
	if l == 0 {
		goto y
	}
	if u == 0 {
		goto y
	}
	if u == 0 {
		goto y
	}
	base.MemoryCopy(m, bn, l, u)
y:
	if 11 < aF {
		goto co
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f4+aF<<2))) = g
z:
	dZ = aF + 1
	goto S
co:
	if g == 0 {
		goto ak
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+84)))
	if f6&33554432 == 0 {
		goto ak
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
cp:
	f7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dW = c + 8
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if f7 <= bo {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = bo + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f8+bo<<2))) = g
	bp = 0
al:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp == 0 {
		goto cr
	}
	if 1073741823 < aG {
		goto b
	}
	dX = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
ak:
	Fn4503(m, 16937432, 569)
	a = m.M
	bp = -1
	goto al
cq:
	f9 = Fn1700(m, c, g)
	a = m.M
	bp = f9
	goto al
cr:
	if 1073741823 < aG {
		goto z
	}
	dY = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto z
	}
	Fn2323(m, g)
	a = m.M
	goto z
bn:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d0 < 2 {
		goto am
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d1 = bq + d0<<2 + -4
	if uint32(d1) <= uint32(bq) {
		goto am
	}
	aH = bq
	aI = d1
cs:
	gc = *(*int32)(unsafe.Add(a, uint32(aH)))
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = gd
	*(*int32)(unsafe.Add(a, uint32(aI))) = gc
	d2 = aH + 4
	d3 = aI + -4
	if uint32(d2) < uint32(d3) {
		aH = d2
		aI = d3
		goto cs
	}
am:
	d4 = 0
	goto bo
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, ir, e, is, el, em, bg, en, cn, eo, it, iu, c9, iv, iw, ix int32
	var I, iy, iz, iA, co, iB, ep, eq, er, es, iC, da, db, et, iD, cp int32
	var eu, ev, iE, ew, cq, ex, ey, ez, iF, eA, iG, eB, bh, b, f, iH int32
	var eC, cr, iI, iJ, iK, iL, iM, ae, eD, iN, eE, bi, dc, aB, d, j int32
	var J, iO, eF, cs, iP, iQ, iR, iS, iT, af, eG, iU, eH, bj, dd, aC int32
	var i, iV, eI, ct, iW, iX, iY, iZ, i0, ag, eJ, i1, eK, bk, de, aD int32
	var K, i2, i3, i4, aE, i5, i6, i7, i8, ah, eL, i9, eM, eN, eO, ai int32
	var eP, cu, aF, ja, df, cv, eQ, eR, cw, cx, eS, jb, eT, dg, jc, dh int32
	var eU, eV, di, dj, jd, eW, je, dk, cy, eX, eY, cz, cA, aG, eZ, jf int32
	var bl, e0, jg, dl, jh, ji, dm, jj, jk, dn, jl, jm, do, e1, e2, e3 int32
	var e4, e5, dp, dq, jn, e6, e7, jo, e8, e9, fa, aH, aI, aJ, fb, E int32
	var g, fc, jp, bm, fd, fe, bn, jq, bo, ff, fg, bp, jr, bq, fh, fi int32
	var br, js, fj, R, o, p, jt, cB, dr, ju, fk, fl, fm, ds, dt, cC int32
	var aK, aL, cD, fn, jv, fo, du, dv, aM, dw, bs, S, fp, jw, bt, fq int32
	var fr, bu, jx, bv, fs, ft, bw, jy, bx, fu, fv, by, jz, fw, T, q int32
	var r, jA, cE, dx, jB, fx, fy, fz, dy, dz, cF, aN, aO, cG, fA, jC int32
	var fB, dA, fC, jD, fD, jE, jF, jG, jH, jI, aj, fE, jJ, fF, bz, dB int32
	var aP, ak, cH, cI, jK, jL, fG, L, jM, jN, jO, jP, jQ, al, fH, jR int32
	var fI, bA, dC, aQ, fJ, dD, aR, jS, jT, jU, jV, am, fK, jW, fL, fM int32
	var fN, an, fO, fP, aS, cJ, fQ, fR, bB, fS, dE, fT, dF, fU, fV, fW int32
	var F, l, fX, jX, bC, fY, fZ, bD, jY, bE, f0, f1, bF, jZ, bG, f2 int32
	var f3, bH, j0, f4, U, s, t, j1, cK, dG, j2, f5, f6, f7, dH, dI int32
	var cL, aT, aU, cM, f8, j3, f9, dJ, j4, ga, j5, j6, j7, j8, j9, ao int32
	var gb, ka, gc, bI, dK, aV, kb, kc, kd, ke, ap, gd, kf, ge, gf, gg int32
	var V, dL, gh, aW, gi, bJ, W, gj, kg, bK, gk, gl, bL, kh, bM, gm int32
	var gn, bN, ki, bO, gp, gq, bP, kj, gr, X, u, v, kk, cN, dM, kl int32
	var gs, gt, gu, dN, dO, cO, aX, aY, cP, gv, km, gw, cQ, gx, aZ, gy int32
	var gz, kn, gA, N, ko, kp, kq, kr, ks, aq, gB, kt, gC, bQ, dP, a0 int32
	var ku, kv, kw, kx, ar, gD, ky, gE, gF, gG, Y, dQ, gH, kz, gI, gJ int32
	var dR, gK, gL, gM, gN, G, h, gO, kA, bR, gP, gQ, bS, kB, bT, gR int32
	var gS, bU, kC, bV, gT, gU, bW, kD, gV, Z, w, x, kE, cR, dS, kF int32
	var gW, gX, gY, dT, dU, cS, a1, a2, cT, gZ, kG, g0, dV, dW, dX, a3 int32
	var bX, aa, g1, kH, bY, g2, g3, bZ, kI, b0, g4, g5, b1, kJ, b2, g6 int32
	var g7, b3, kK, g8, ab, y, z, kL, cU, dY, kM, g9, ha, hb, dZ, d0 int32
	var cV, a4, a5, cW, hc, kN, hd, d1, he, b4, hf, kO, kP, kQ, a6, kR int32
	var kS, kT, kU, as, hg, kV, hh, hi, hj, at, k, hk, b5, O, hl, kW int32
	var b6, hm, hn, b7, kX, b8, ho, hp, b9, kY, ca, hq, hr, hs, cb, kZ int32
	var ht, ac, A, B, k0, cX, d2, k1, hu, hv, hw, d3, d4, cY, a7, a8 int32
	var cZ, hx, k2, hy, cc, d5, d6, hz, hA, hB, d7, hC, d8, hD, hE, au int32
	var c0, c1, k3, k4, hF, P, k5, k6, k7, k8, k9, av, hG, la, hH, cd int32
	var d9, a9, hI, c2, lb, lc, ld, ba, le, lf, lg, lh, aw, hJ, li, hK int32
	var hL, hM, bb, hN, hO, ce, ax, hP, hQ, cf, ea, hR, hS, eb, hT, ec int32
	var hU, hV, lj, hW, lk, ll, lm, ln, lo, ay, hX, lp, hY, cg, ed, bc int32
	var c3, bd, lq, lr, ls, lt, az, hZ, lu, h0, h1, h2, aA, n, c4, h3 int32
	var Q, h4, lv, ch, h5, h6, ci, lw, cj, h7, h8, ck, lx, cl, h9, ia int32
	var ib, cm, ly, ic, ad, C, D, lz, c5, ee, lA, id, ie, ig, ef, eg int32
	var c6, be, bf, c7, ih, lB, ii, c8, eh, ij, ei, ik, il, im, ej, in int32
	var c, lC, lD, io, ip, iq int32
	var H int64
	_, _, _, _ = ja, jK, kz, k3
	ek = 0
	ir = m.G0
	e = ir - 112
	m.G0 = e
	if l3 == ek {
		el = ek
		goto ax
	}
	is = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	el = is
ax:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = em
	H = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = em
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	if l3 != 0 {
		goto aa
	}
	if l1 == 0 {
		goto aa
	}
	if l2&-2 == 2 {
		cn = l1
		goto ay
	}
aa:
	bg = 0
	en = Fn4625(m, l1, l2, bg, l3, 19575968, 2, 3, bg, bg, e+100)
	a = m.M
	if en == bg {
		c = bg
		goto a
	}
	cn = en
ay:
	eo = 0
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	iu = Fn524(m, it, e+56, eo)
	a = m.M
	if iu != 0 {
		c = eo
		goto a
	}
	c9 = 0
	iv = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	iw = Fn524(m, iv, e+8, c9)
	a = m.M
	if iw != 0 {
		c = c9
		goto a
	}
	if el+l2 == 2 {
		bh = -1
		goto ab
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	I = Fn509(m, ix)
	a = m.M
	if I == 0 {
		goto az
	}
	if I != 0 {
		goto aA
	}
	Fn4503(m, 16937622, 714)
	a = m.M
ac:
	ew = -1
aB:
	cq = ew
ad:
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto ae
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto ae
	}
	Fn2323(m, I)
	a = m.M
ae:
	if cq != -1 {
		bh = cq
		goto ab
	}
az:
	ez = 0
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = *(*int32)(unsafe.Add(a, uint32(iF+88)))
	if eA == ez {
		eB = ez
		goto aC
	}
	iG = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	eB = iG
aC:
	if eB != 0 {
		c = c9
		goto a
	}
	bh = -1
ab:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if f <= b {
		goto aD
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iH != 19575216 {
		goto aE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eC <= 1073741823 {
		goto aF
	}
	c = l0
a:
	lC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if lC == 0 {
		goto aG
	}
	Fn519(m, e+56)
	a = m.M
aG:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lD == 0 {
		goto aH
	}
	Fn519(m, e+8)
	a = m.M
aH:
	m.G0 = e + 112
	return c
aA:
	iy = *(*int32)(unsafe.Add(a, uint32(I+4)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy+87))))
	if iz&1 == 0 {
		iA = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, iA, 16928100)
		a = m.M
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if !(15 < uint32(co)) {
		iB = *(*int32)(unsafe.Add(a, uint32(I+12)))
		cq = iB * (1 - co&3)
		goto ad
	}
	ep = 3
	eq = int32(uint32(co) >> (uint(ep) % 32))
	er = co & ep
	es = eq<<2 + I
	iC = *(*int32)(unsafe.Add(a, uint32(es+8)))
	da = iC
	db = es + 4
	et = eq + -1
aI:
	if 3 < uint32(da) {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(db)))
	cp = iD | da<<30
	eu = et + -1
	if 0 < eu {
		da = cp
		db = db + -4
		et = eu
		goto aI
	}
	if cp < 0 {
		goto aJ
	}
	cq = cp * (1 - er)
	goto ad
B:
	iE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, iE, 16800745)
	a = m.M
	goto ac
aJ:
	if uint32(er) < 2 {
		goto B
	}
	ev = -2147483648
	if cp == ev {
		ew = ev
		goto aB
	}
	goto B
aD:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if 0 <= bh {
		goto aK
	}
	i = 2147483647
aL:
	if f != 0 {
		goto aM
	}
	if d != 0 {
		goto aN
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iV != 19575216 {
		goto aO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eI <= 1073741823 {
		goto aP
	}
	c = l0
	goto a
aE:
	cr = l0 + 16
	if -1 < b {
		goto aQ
	}
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iJ, 16883995)
	a = m.M
	aB = iI
j:
	c = aB
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
	c = l0
	goto a
aQ:
	if cr == 0 {
		goto aR
	}
	if b == 1 {
		iK = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
		aB = iK*24 + 19690980
		goto j
	}
aR:
	if b == 0 {
		aB = 19690960
		goto j
	}
	if !(uint32(b) < 2147483631) {
		iL = 0
		iM = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, iM, 16905618)
		a = m.M
		aB = iL
		goto j
	}
	ae = Fn2589(m, b+17)
	a = m.M
	if ae == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = 19575216
	eD = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < eD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = eD + 1
aT:
	Fn2386(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = b
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+b+16))) = uint8(iN)
	bi = ae
aU:
	if cr == 0 {
		dc = bi
		goto C
	}
	if b == 0 {
		dc = bi
		goto C
	}
	base.MemoryCopy(m, bi+16, cr, b)
	aB = bi
	goto j
C:
	aB = dc
	goto j
aS:
	eE = Fn4493(m)
	a = m.M
	if eE != 0 {
		bi = eE
		goto aU
	}
	dc = 0
	goto C
aK:
	if bh != 0 {
		i = bh
		goto aL
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iO != 19575216 {
		goto aV
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eF <= 1073741823 {
		goto aW
	}
	c = l0
	goto a
aV:
	cs = l0 + 16
	if -1 < b {
		goto aX
	}
	iP = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iQ, 16883995)
	a = m.M
	aC = iP
k:
	c = aC
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
	c = l0
	goto a
aX:
	if cs == 0 {
		goto aY
	}
	if b == 1 {
		iR = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
		aC = iR*24 + 19690980
		goto k
	}
aY:
	if b == 0 {
		aC = 19690960
		goto k
	}
	if !(uint32(b) < 2147483631) {
		iS = 0
		iT = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, iT, 16905618)
		a = m.M
		aC = iS
		goto k
	}
	af = Fn2589(m, b+17)
	a = m.M
	if af == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 19575216
	eG = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < eG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = eG + 1
a0:
	Fn2386(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(af+8))) = b
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(af+b+16))) = uint8(iU)
	bj = af
a1:
	if cs == 0 {
		dd = bj
		goto D
	}
	if b == 0 {
		dd = bj
		goto D
	}
	base.MemoryCopy(m, bj+16, cs, b)
	aC = bj
	goto k
D:
	aC = dd
	goto k
aZ:
	eH = Fn4493(m)
	a = m.M
	if eH != 0 {
		bj = eH
		goto a1
	}
	dd = 0
	goto D
aM:
	if d != 0 {
		goto a2
	}
	if f != 1 {
		goto a3
	}
	E = l0 + 16
	g = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	fc = 0
	if E&3 == fc {
		goto af
	}
	if b == 0 {
		goto af
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if jp != g&255 {
		goto a4
	}
	aK = E
	aL = b
l:
	cD = aK
	fn = aL
a5:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jv != g&255 {
		goto a6
	}
	du = cD
a7:
	if du == 0 {
		goto a8
	}
	dv = E + b
	if i == 1 {
		c3 = i
		goto ag
	}
	aM = du
	dw = 1
a9:
	bs = aM + 1
	S = dv - bs
	fp = 0
	if bs&3 == fp {
		goto ah
	}
	if S == 0 {
		goto ah
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if jw != g&255 {
		goto ba
	}
	aN = bs
	aO = S
m:
	cG = aN
	fA = aO
bb:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if jC != g&255 {
		goto bc
	}
	dA = cG
bd:
	if dA != 0 {
		goto be
	}
	c3 = dw
ag:
	bd = b - c3
	if -1 < bd {
		goto bf
	}
	lq = 0
	lr = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lr, 16883995)
	a = m.M
	aA = lq
E:
	if aA == 0 {
		c = 0
		goto a
	}
	n = E
	c4 = aA + 16
	h3 = c3 + 1
bg:
	Q = dv - n
	h4 = 0
	if n&3 == h4 {
		goto ai
	}
	if Q == 0 {
		goto ai
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if lv != g&255 {
		goto bh
	}
	be = n
	bf = Q
n:
	c7 = be
	ih = bf
bi:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if lB != g&255 {
		goto bj
	}
	c8 = c7
bk:
	if c8 == 0 {
		im = n
		ej = Q
		in = c4
		goto bl
	}
	eh = c8 - n
	if eh == 0 {
		goto bm
	}
	base.MemoryCopy(m, c4, n, eh)
bm:
	ij = 1
	ei = c8 + ij
	ik = c4 + eh
	il = h3 + -1
	if ij < il {
		n = ei
		c4 = ik
		h3 = il
		goto bg
	}
	im = ei
	ej = dv - ei
	in = ik
bl:
	if ej != 0 {
		goto bn
	}
	c = aA
	goto a
aN:
	if b < i {
		goto bo
	}
	K = i
bp:
	i2 = base.I32_div_s(b^2147483647, K)
	if d <= i2 {
		goto bq
	}
	i3 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, i4, 16876258)
	a = m.M
	c = i3
	goto a
aO:
	ct = l0 + 16
	if -1 < b {
		goto br
	}
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iX, 16883995)
	a = m.M
	aD = iW
o:
	c = aD
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eI + 1
	c = l0
	goto a
br:
	if ct == 0 {
		goto bs
	}
	if b == 1 {
		iY = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
		aD = iY*24 + 19690980
		goto o
	}
bs:
	if b == 0 {
		aD = 19690960
		goto o
	}
	if !(uint32(b) < 2147483631) {
		iZ = 0
		i0 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, i0, 16905618)
		a = m.M
		aD = iZ
		goto o
	}
	ag = Fn2589(m, b+17)
	a = m.M
	if ag == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = 19575216
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < eJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = eJ + 1
bu:
	Fn2386(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = b
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+b+16))) = uint8(i1)
	bk = ag
bv:
	if ct == 0 {
		de = bk
		goto F
	}
	if b == 0 {
		de = bk
		goto F
	}
	base.MemoryCopy(m, bk+16, ct, b)
	aD = bk
	goto o
F:
	aD = de
	goto o
bt:
	eK = Fn4493(m)
	a = m.M
	if eK != 0 {
		bk = eK
		goto bv
	}
	de = 0
	goto F
bq:
	aE = K*d + b
	if -1 < aE {
		goto bw
	}
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, i6, 16883995)
	a = m.M
	ai = i5
G:
	if ai == 0 {
		c = 0
		goto a
	}
	eP = 16
	cu = ai + eP
	aF = l0 + eP
	if d < 2 {
		goto bx
	}
	ja = base.B2i32(d == 0)
	if d == 0 {
		goto by
	}
	base.MemoryCopy(m, cu, j, d)
by:
	df = cu + d
	if 2 <= K {
		goto bz
	}
	aH = df
	aI = aF
	aJ = 0
p:
	fb = b - aJ
	if fb != 0 {
		goto bA
	}
	c = ai
	goto a
bo:
	K = b + 1
	goto bp
bw:
	if aE == 0 {
		ai = 19690960
		goto G
	}
	if !(uint32(aE) < 2147483631) {
		i7 = 0
		i8 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, i8, 16905618)
		a = m.M
		ai = i7
		goto G
	}
	ah = Fn2589(m, aE+17)
	a = m.M
	if ah == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 19575216
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < eL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = eL + 1
bC:
	Fn2386(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = aE
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+aE+16))) = uint8(i9)
	eN = ah
bD:
	eO = eN
bE:
	ai = eO
	goto G
bB:
	eM = Fn4493(m)
	a = m.M
	if eM != 0 {
		eN = eM
		goto bD
	}
	eO = 0
	goto bE
bx:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(je)
	dk = cu + d
	if 2 <= K {
		goto bF
	}
	aH = dk
	aI = aF
	aJ = 0
	goto p
bz:
	cv = K + -1
	if K == 2 {
		di = df
		dj = aF
		goto bG
	}
	eQ = 1
	eR = d + eQ
	cw = df
	cx = aF
	eS = cv & -2
bH:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(jb)
	eT = cw + 1
	if d == 0 {
		goto bI
	}
	base.MemoryCopy(m, eT, j, d)
bI:
	dg = cw + eR
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(cx+1))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(jc)
	if d == 0 {
		goto bJ
	}
	base.MemoryCopy(m, dg+1, j, d)
bJ:
	dh = cx + 2
	eU = eS + -2
	if eU != 0 {
		cw = dg + eR
		cx = dh
		eS = eU
		goto bH
	}
	eV = eT + d + d + 1
	if cv&eQ == 0 {
		aH = eV
		aI = dh
		aJ = cv
		goto p
	}
	di = eV
	dj = dh
bG:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(jd)
	eW = di + 1
	if d == 0 {
		goto bK
	}
	base.MemoryCopy(m, eW, j, d)
bK:
	aH = eW + d
	aI = dj + 1
	aJ = cv
	goto p
bF:
	cy = K + -1
	eX = 3
	eY = cy & eX
	if uint32(K+-2) < uint32(eX) {
		e3 = dk
		e4 = aF
		goto bL
	}
	cz = d + 1
	cA = dk
	aG = aF
	eZ = cy & -4
bM:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jf)
	bl = 1
	e0 = cA + bl
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e0))) = uint8(jg)
	dl = cA + cz
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bl))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(jh)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dl+bl))) = uint8(ji)
	dm = dl + cz
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(jj)
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dm+bl))) = uint8(jk)
	dn = dm + cz
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(jl)
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dn+bl))) = uint8(jm)
	do = aG + 4
	e1 = eZ + -4
	if e1 != 0 {
		cA = dn + cz
		aG = do
		eZ = e1
		goto bM
	}
	e2 = e0 + d + d + d + d + 3
	if eY == 0 {
		aH = e2
		aI = do
		aJ = cy
		goto p
	}
	e3 = e2
	e4 = do
bL:
	e5 = eY
	dp = e3
	dq = e4
bN:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(jn)
	e6 = 1
	e7 = dp + e6
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jo)
	e8 = dq + e6
	e9 = e7 + d
	fa = e5 + -1
	if fa != 0 {
		e5 = fa
		dp = e9
		dq = e8
		goto bN
	}
	aH = e9
	aI = e8
	aJ = cy
	goto p
bA:
	base.MemoryCopy(m, aH, aI, fb)
	c = ai
	goto a
a2:
	if d != f {
		goto bO
	}
	if f != 1 {
		goto bP
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = l0 + 16
	l = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	fX = 0
	if F&3 == fX {
		goto aj
	}
	if b == 0 {
		goto aj
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jX != l&255 {
		goto bQ
	}
	aT = F
	aU = b
q:
	cM = aT
	f8 = aU
bR:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if j3 != l&255 {
		goto bS
	}
	dJ = cM
bT:
	if dJ != 0 {
		goto bU
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j4 != 19575216 {
		goto bV
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ga <= 1073741823 {
		goto bW
	}
	c = l0
	goto a
a3:
	ak = l0 + 16
	if b < 0 {
		goto bX
	}
	cH = 0
	cI = Fn796(m, ak, b, J, f, i, cH)
	a = m.M
	jK = base.B2i32(cH < cI)
	if cH < cI {
		goto bY
	}
bX:
	jL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jL != 19575216 {
		goto bZ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fG <= 1073741823 {
		goto b0
	}
	c = l0
	goto a
a8:
	jD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jD != 19575216 {
		goto b1
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fD <= 1073741823 {
		goto b2
	}
	c = l0
	goto a
H:
	du = 0
	goto a7
b:
	if R == 0 {
		goto H
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jt == g&255 {
		dt = o
		cC = p
		goto ak
	}
	if uint32(p) < 4 {
		dt = o
		cC = p
		goto ak
	}
	cB = o
	dr = p
b3:
	ju = *(*int32)(unsafe.Add(a, uint32(cB)))
	fk = ju ^ g&255*16843009
	fl = -2139062144
	if (16843008-fk|fk)&fl != fl {
		aK = cB
		aL = dr
		goto l
	}
	fm = cB + 4
	ds = dr + -4
	if 3 < uint32(ds) {
		cB = fm
		dr = ds
		goto b3
	}
	dt = fm
	cC = ds
ak:
	if cC == 0 {
		goto H
	}
	aK = dt
	aL = cC
	goto l
af:
	R = base.B2i32(b != fc)
	o = E
	p = b
	goto b
a4:
	bm = b + -1
	fd = 0
	fe = base.B2i32(bm != fd)
	bn = l0 + 17
	if bn&3 == fd {
		R = fe
		o = bn
		p = bm
		goto b
	}
	if bm == 0 {
		R = fe
		o = bn
		p = bm
		goto b
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if jq == g&255 {
		aK = bn
		aL = bm
		goto l
	}
	bo = b + -2
	ff = 0
	fg = base.B2i32(bo != ff)
	bp = l0 + 18
	if bp&3 == ff {
		R = fg
		o = bp
		p = bo
		goto b
	}
	if bo == 0 {
		R = fg
		o = bp
		p = bo
		goto b
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if jr == g&255 {
		aK = bp
		aL = bo
		goto l
	}
	bq = b + -3
	fh = 0
	fi = base.B2i32(bq != fh)
	br = l0 + 19
	if br&3 == fh {
		R = fi
		o = br
		p = bq
		goto b
	}
	if bq == 0 {
		R = fi
		o = br
		p = bq
		goto b
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if js == g&255 {
		aK = br
		aL = bq
		goto l
	}
	fj = b + -4
	R = base.B2i32(fj != 0)
	o = l0 + 20
	p = fj
	goto b
a6:
	fo = fn + -1
	if fo != 0 {
		cD = cD + 1
		fn = fo
		goto a5
	}
	goto H
be:
	fC = dw + 1
	if i != fC {
		aM = dA
		dw = fC
		goto a9
	}
	c3 = i
	goto ag
I:
	dA = 0
	goto bd
c:
	if T == 0 {
		goto I
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if jA == g&255 {
		dz = q
		cF = r
		goto al
	}
	if uint32(r) < 4 {
		dz = q
		cF = r
		goto al
	}
	cE = q
	dx = r
b4:
	jB = *(*int32)(unsafe.Add(a, uint32(cE)))
	fx = jB ^ g&255*16843009
	fy = -2139062144
	if (16843008-fx|fx)&fy != fy {
		aN = cE
		aO = dx
		goto m
	}
	fz = cE + 4
	dy = dx + -4
	if 3 < uint32(dy) {
		cE = fz
		dx = dy
		goto b4
	}
	dz = fz
	cF = dy
al:
	if cF == 0 {
		goto I
	}
	aN = dz
	aO = cF
	goto m
ah:
	T = base.B2i32(S != fp)
	q = bs
	r = S
	goto c
ba:
	bt = S + -1
	fq = 0
	fr = base.B2i32(bt != fq)
	bu = aM + 2
	if bu&3 == fq {
		T = fr
		q = bu
		r = bt
		goto c
	}
	if bt == 0 {
		T = fr
		q = bu
		r = bt
		goto c
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if jx == g&255 {
		aN = bu
		aO = bt
		goto m
	}
	bv = S + -2
	fs = 0
	ft = base.B2i32(bv != fs)
	io = 3
	bw = aM + io
	if bw&io == fs {
		T = ft
		q = bw
		r = bv
		goto c
	}
	if bv == 0 {
		T = ft
		q = bw
		r = bv
		goto c
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if jy == g&255 {
		aN = bw
		aO = bv
		goto m
	}
	bx = S + -3
	fu = 0
	fv = base.B2i32(bx != fu)
	by = aM + 4
	if by&3 == fu {
		T = fv
		q = by
		r = bx
		goto c
	}
	if bx == 0 {
		T = fv
		q = by
		r = bx
		goto c
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if jz == g&255 {
		aN = by
		aO = bx
		goto m
	}
	fw = S + -4
	T = base.B2i32(fw != 0)
	q = aM + 5
	r = fw
	goto c
bc:
	fB = fA + -1
	if fB != 0 {
		cG = cG + 1
		fA = fB
		goto bb
	}
	goto I
b1:
	if -1 < b {
		goto b5
	}
	jE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jF, 16883995)
	a = m.M
	aP = jE
r:
	c = aP
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD + 1
	c = l0
	goto a
b5:
	if E == 0 {
		goto b6
	}
	if b == 1 {
		jG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		aP = jG*24 + 19690980
		goto r
	}
b6:
	if b == 0 {
		aP = 19690960
		goto r
	}
	if !(uint32(b) < 2147483631) {
		jH = 0
		jI = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, jI, 16905618)
		a = m.M
		aP = jH
		goto r
	}
	aj = Fn2589(m, b+17)
	a = m.M
	if aj == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 19575216
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < fE {
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = fE + 1
b8:
	Fn2386(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = b
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+b+16))) = uint8(jJ)
	bz = aj
b9:
	if E == 0 {
		dB = bz
		goto J
	}
	if b == 0 {
		dB = bz
		goto J
	}
	base.MemoryCopy(m, bz+16, E, b)
	aP = bz
	goto r
J:
	aP = dB
	goto r
b7:
	fF = Fn4493(m)
	a = m.M
	if fF != 0 {
		bz = fF
		goto b9
	}
	dB = 0
	goto J
bY:
	fJ = 0
	if cH < cI {
		goto ca
	}
	dD = fJ
cb:
	aR = b - dD*f
	if -1 < aR {
		goto cc
	}
	jS = 0
	jT = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jT, 16883995)
	a = m.M
	an = jS
K:
	if an == 0 {
		c = fJ
		goto a
	}
	fO = ak + b
	fP = dD + 1
	aS = ak
	cJ = an + 16
cd:
	fQ = fO - aS
	fR = -1
	bB = Fn796(m, aS, fQ, J, f, fR, 1)
	a = m.M
	if bB == fR {
		dF = fQ
		fU = aS
		fV = cJ
		goto ce
	}
	if bB == 0 {
		goto cf
	}
	base.MemoryCopy(m, cJ, aS, bB)
cf:
	fS = cJ + bB
	dE = aS + bB + f
	fT = fP + -1
	if 1 < fT {
		fP = fT
		aS = dE
		cJ = fS
		goto cd
	}
	dF = fO - dE
	fU = dE
	fV = fS
ce:
	if dF != 0 {
		goto cg
	}
	c = an
	goto a
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < L {
		goto ch
	}
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jN, 16883995)
	a = m.M
	aQ = jM
s:
	c = aQ
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
	c = l0
	goto a
ch:
	if ak == 0 {
		goto ci
	}
	if L == 1 {
		jO = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
		aQ = jO*24 + 19690980
		goto s
	}
ci:
	if L == 0 {
		aQ = 19690960
		goto s
	}
	if !(uint32(L) < 2147483631) {
		jP = 0
		jQ = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, jQ, 16905618)
		a = m.M
		aQ = jP
		goto s
	}
	al = Fn2589(m, L+17)
	a = m.M
	if al == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 19575216
	fH = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < fH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = fH + 1
ck:
	Fn2386(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(al+8))) = L
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(al+L+16))) = uint8(jR)
	bA = al
cl:
	if ak == 0 {
		dC = bA
		goto L
	}
	if L == 0 {
		dC = bA
		goto L
	}
	base.MemoryCopy(m, bA+16, ak, L)
	aQ = bA
	goto s
L:
	aQ = dC
	goto s
cj:
	fI = Fn4493(m)
	a = m.M
	if fI != 0 {
		bA = fI
		goto cl
	}
	dC = 0
	goto L
ca:
	dD = cI
	goto cb
cc:
	if aR == 0 {
		an = 19690960
		goto K
	}
	if !(uint32(aR) < 2147483631) {
		jU = 0
		jV = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, jV, 16905618)
		a = m.M
		an = jU
		goto K
	}
	am = Fn2589(m, aR+17)
	a = m.M
	if am == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = 19575216
	fK = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < fK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = fK + 1
cn:
	Fn2386(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(am+8))) = aR
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(am+aR+16))) = uint8(jW)
	fM = am
co:
	fN = fM
cp:
	an = fN
	goto K
cm:
	fL = Fn4493(m)
	a = m.M
	if fL != 0 {
		fM = fL
		goto co
	}
	fN = 0
	goto cp
cg:
	base.MemoryCopy(m, fV, fU, dF)
	c = an
	goto a
bO:
	if f != 1 {
		goto cq
	}
	G = l0 + 16
	h = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	gO = 0
	if G&3 == gO {
		goto am
	}
	if b == 0 {
		goto am
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if kA != h&255 {
		goto cr
	}
	a1 = G
	a2 = b
t:
	cT = a1
	gZ = a2
cs:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if kG != h&255 {
		goto ct
	}
	dV = cT
cu:
	if dV == 0 {
		goto cv
	}
	dW = G + b
	if i == 1 {
		b4 = i
		goto an
	}
	dX = 1
	a3 = dV
cw:
	bX = a3 + 1
	aa = dW - bX
	g1 = 0
	if bX&3 == g1 {
		goto ao
	}
	if aa == 0 {
		goto ao
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if kH != h&255 {
		goto cx
	}
	a4 = bX
	a5 = aa
u:
	cW = a4
	hc = a5
cy:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if kN != h&255 {
		goto cz
	}
	d1 = cW
cA:
	if d1 != 0 {
		goto cB
	}
	b4 = dX
an:
	hf = d + -1
	kO = base.I32_div_s(b^2147483647, b4)
	if hf <= kO {
		goto cC
	}
	kP = 0
	kQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, kQ, 16876258)
	a = m.M
	c = kP
	goto a
bP:
	aZ = l0 + 16
	gy = -1
	gz = Fn796(m, aZ, b, J, f, gy, 1)
	a = m.M
	if gz != gy {
		goto cD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if kn != 19575216 {
		goto cE
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gA <= 1073741823 {
		goto cF
	}
	c = l0
	goto a
bU:
	if -1 < b {
		goto cG
	}
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kc, 16883995)
	a = m.M
	V = kb
M:
	if V == 0 {
		c = 0
		goto a
	}
	dL = V + 16
	if b == 0 {
		goto cH
	}
	base.MemoryCopy(m, dL, F, b)
cH:
	gh = dL + (dJ - F)
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(fW)
	if 2 <= uint32(i) {
		goto cI
	}
	c = V
	goto a
N:
	dJ = 0
	goto bT
d:
	if U == 0 {
		goto N
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j1 == l&255 {
		dI = s
		cL = t
		goto ap
	}
	if uint32(t) < 4 {
		dI = s
		cL = t
		goto ap
	}
	cK = s
	dG = t
cJ:
	j2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	f5 = j2 ^ l&255*16843009
	f6 = -2139062144
	if (16843008-f5|f5)&f6 != f6 {
		aT = cK
		aU = dG
		goto q
	}
	f7 = cK + 4
	dH = dG + -4
	if 3 < uint32(dH) {
		cK = f7
		dG = dH
		goto cJ
	}
	dI = f7
	cL = dH
ap:
	if cL == 0 {
		goto N
	}
	aT = dI
	aU = cL
	goto q
aj:
	U = base.B2i32(b != fX)
	s = F
	t = b
	goto d
bQ:
	bC = b + -1
	fY = 0
	fZ = base.B2i32(bC != fY)
	bD = l0 + 17
	if bD&3 == fY {
		U = fZ
		s = bD
		t = bC
		goto d
	}
	if bC == 0 {
		U = fZ
		s = bD
		t = bC
		goto d
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if jY == l&255 {
		aT = bD
		aU = bC
		goto q
	}
	bE = b + -2
	f0 = 0
	f1 = base.B2i32(bE != f0)
	bF = l0 + 18
	if bF&3 == f0 {
		U = f1
		s = bF
		t = bE
		goto d
	}
	if bE == 0 {
		U = f1
		s = bF
		t = bE
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if jZ == l&255 {
		aT = bF
		aU = bE
		goto q
	}
	bG = b + -3
	f2 = 0
	f3 = base.B2i32(bG != f2)
	bH = l0 + 19
	if bH&3 == f2 {
		U = f3
		s = bH
		t = bG
		goto d
	}
	if bG == 0 {
		U = f3
		s = bH
		t = bG
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if j0 == l&255 {
		aT = bH
		aU = bG
		goto q
	}
	f4 = b + -4
	U = base.B2i32(f4 != 0)
	s = l0 + 20
	t = f4
	goto d
bS:
	f9 = f8 + -1
	if f9 != 0 {
		cM = cM + 1
		f8 = f9
		goto bR
	}
	goto N
bV:
	if -1 < b {
		goto cK
	}
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, j6, 16883995)
	a = m.M
	aV = j5
v:
	c = aV
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga + 1
	c = l0
	goto a
cK:
	if F == 0 {
		goto cL
	}
	if b == 1 {
		j7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		aV = j7*24 + 19690980
		goto v
	}
cL:
	if b == 0 {
		aV = 19690960
		goto v
	}
	if !(uint32(b) < 2147483631) {
		j8 = 0
		j9 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, j9, 16905618)
		a = m.M
		aV = j8
		goto v
	}
	ao = Fn2589(m, b+17)
	a = m.M
	if ao == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = 19575216
	gb = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = gb + 1
cN:
	Fn2386(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = b
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+b+16))) = uint8(ka)
	bI = ao
cO:
	if F == 0 {
		dK = bI
		goto O
	}
	if b == 0 {
		dK = bI
		goto O
	}
	base.MemoryCopy(m, bI+16, F, b)
	aV = bI
	goto v
O:
	aV = dK
	goto v
cM:
	gc = Fn4493(m)
	a = m.M
	if gc != 0 {
		bI = gc
		goto cO
	}
	dK = 0
	goto O
cG:
	if b == 0 {
		V = 19690960
		goto M
	}
	if !(uint32(b) < 2147483631) {
		kd = 0
		ke = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ke, 16905618)
		a = m.M
		V = kd
		goto M
	}
	ap = Fn2589(m, b+17)
	a = m.M
	if ap == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 19575216
	gd = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < gd {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = gd + 1
cQ:
	Fn2386(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = b
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+b+16))) = uint8(kf)
	gf = ap
cR:
	gg = gf
cS:
	V = gg
	goto M
cP:
	ge = Fn4493(m)
	a = m.M
	if ge != 0 {
		gf = ge
		goto cR
	}
	gg = 0
	goto cS
cI:
	aW = gh
	gi = i + 1
cT:
	bJ = aW + 1
	W = dL + b - bJ
	gj = 0
	if bJ&3 == gj {
		goto aq
	}
	if W == 0 {
		goto aq
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if kg != l&255 {
		goto cU
	}
	aX = bJ
	aY = W
w:
	cP = aX
	gv = aY
cV:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if km != l&255 {
		goto cW
	}
	cQ = cP
cX:
	if cQ != 0 {
		goto cY
	}
	c = V
	goto a
cZ:
	c = V
	goto a
cY:
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fW)
	gx = gi + -1
	if 2 < gx {
		aW = cQ
		gi = gx
		goto cT
	}
	goto cZ
P:
	cQ = 0
	goto cX
e:
	if X == 0 {
		goto P
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if kk == l&255 {
		dO = u
		cO = v
		goto ar
	}
	if uint32(v) < 4 {
		dO = u
		cO = v
		goto ar
	}
	cN = u
	dM = v
c0:
	kl = *(*int32)(unsafe.Add(a, uint32(cN)))
	gs = kl ^ l&255*16843009
	gt = -2139062144
	if (16843008-gs|gs)&gt != gt {
		aX = cN
		aY = dM
		goto w
	}
	gu = cN + 4
	dN = dM + -4
	if 3 < uint32(dN) {
		cN = gu
		dM = dN
		goto c0
	}
	dO = gu
	cO = dN
ar:
	if cO == 0 {
		goto P
	}
	aX = dO
	aY = cO
	goto w
aq:
	X = base.B2i32(W != gj)
	u = bJ
	v = W
	goto e
cU:
	bK = W + -1
	gk = 0
	gl = base.B2i32(bK != gk)
	bL = aW + 2
	if bL&3 == gk {
		X = gl
		u = bL
		v = bK
		goto e
	}
	if bK == 0 {
		X = gl
		u = bL
		v = bK
		goto e
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if kh == l&255 {
		aX = bL
		aY = bK
		goto w
	}
	bM = W + -2
	gm = 0
	gn = base.B2i32(bM != gm)
	ip = 3
	bN = aW + ip
	if bN&ip == gm {
		X = gn
		u = bN
		v = bM
		goto e
	}
	if bM == 0 {
		X = gn
		u = bN
		v = bM
		goto e
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if ki == l&255 {
		aX = bN
		aY = bM
		goto w
	}
	bO = W + -3
	gp = 0
	gq = base.B2i32(bO != gp)
	bP = aW + 4
	if bP&3 == gp {
		X = gq
		u = bP
		v = bO
		goto e
	}
	if bO == 0 {
		X = gq
		u = bP
		v = bO
		goto e
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if kj == l&255 {
		aX = bP
		aY = bO
		goto w
	}
	gr = W + -4
	X = base.B2i32(gr != 0)
	u = aW + 5
	v = gr
	goto e
cW:
	gw = gv + -1
	if gw != 0 {
		cP = cP + 1
		gv = gw
		goto cV
	}
	goto P
cD:
	if -1 < b {
		goto c1
	}
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kv, 16883995)
	a = m.M
	Y = ku
Q:
	if Y == 0 {
		c = 0
		goto a
	}
	dQ = Y + 16
	if b == 0 {
		goto c2
	}
	base.MemoryCopy(m, dQ, aZ, b)
c2:
	gH = dQ + gz
	kz = base.B2i32(f == 0)
	if f == 0 {
		goto c3
	}
	base.MemoryCopy(m, gH, j, f)
c3:
	if 2 <= uint32(i) {
		goto c4
	}
	c = Y
	goto a
cE:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < N {
		goto c5
	}
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kp, 16883995)
	a = m.M
	a0 = ko
x:
	c = a0
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA + 1
	c = l0
	goto a
c5:
	if aZ == 0 {
		goto c6
	}
	if N == 1 {
		kq = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
		a0 = kq*24 + 19690980
		goto x
	}
c6:
	if N == 0 {
		a0 = 19690960
		goto x
	}
	if !(uint32(N) < 2147483631) {
		kr = 0
		ks = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ks, 16905618)
		a = m.M
		a0 = kr
		goto x
	}
	aq = Fn2589(m, N+17)
	a = m.M
	if aq == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 19575216
	gB = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < gB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = gB + 1
c8:
	Fn2386(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = N
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+N+16))) = uint8(kt)
	bQ = aq
c9:
	if aZ == 0 {
		dP = bQ
		goto R
	}
	if N == 0 {
		dP = bQ
		goto R
	}
	base.MemoryCopy(m, bQ+16, aZ, N)
	a0 = bQ
	goto x
R:
	a0 = dP
	goto x
c7:
	gC = Fn4493(m)
	a = m.M
	if gC != 0 {
		bQ = gC
		goto c9
	}
	dP = 0
	goto R
c1:
	if b == 0 {
		Y = 19690960
		goto Q
	}
	if !(uint32(b) < 2147483631) {
		kw = 0
		kx = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, kx, 16905618)
		a = m.M
		Y = kw
		goto Q
	}
	ar = Fn2589(m, b+17)
	a = m.M
	if ar == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = 19575216
	gD = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < gD {
		goto db
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = gD + 1
db:
	Fn2386(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = b
	ky = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+b+16))) = uint8(ky)
	gF = ar
dc:
	gG = gF
dd:
	Y = gG
	goto Q
da:
	gE = Fn4493(m)
	a = m.M
	if gE != 0 {
		gF = gE
		goto dc
	}
	gG = 0
	goto dd
c4:
	gI = i + 1
	gJ = gH
de:
	dR = gJ + f
	gK = -1
	gL = Fn796(m, dR, dQ+b-dR, J, f, gK, 1)
	a = m.M
	if gL != gK {
		goto df
	}
	c = Y
	goto a
dg:
	c = Y
	goto a
df:
	gM = dR + gL
	if f == 0 {
		goto dh
	}
	base.MemoryCopy(m, gM, j, f)
dh:
	gN = gI + -1
	if 2 < gN {
		gI = gN
		gJ = gM
		goto de
	}
	goto dg
cv:
	lj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if lj != 19575216 {
		goto di
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hW <= 1073741823 {
		goto dj
	}
	c = l0
	goto a
cq:
	au = l0 + 16
	if b < 0 {
		goto dk
	}
	c0 = 0
	c1 = Fn796(m, au, b, J, f, i, c0)
	a = m.M
	k3 = base.B2i32(c0 < c1)
	if c0 < c1 {
		goto dl
	}
dk:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k4 != 19575216 {
		goto dm
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hF <= 1073741823 {
		goto dn
	}
	c = l0
	goto a
S:
	dV = 0
	goto cu
f:
	if Z == 0 {
		goto S
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if kE == h&255 {
		dU = w
		cS = x
		goto as
	}
	if uint32(x) < 4 {
		dU = w
		cS = x
		goto as
	}
	cR = w
	dS = x
do:
	kF = *(*int32)(unsafe.Add(a, uint32(cR)))
	gW = kF ^ h&255*16843009
	gX = -2139062144
	if (16843008-gW|gW)&gX != gX {
		a1 = cR
		a2 = dS
		goto t
	}
	gY = cR + 4
	dT = dS + -4
	if 3 < uint32(dT) {
		cR = gY
		dS = dT
		goto do
	}
	dU = gY
	cS = dT
as:
	if cS == 0 {
		goto S
	}
	a1 = dU
	a2 = cS
	goto t
am:
	Z = base.B2i32(b != gO)
	w = G
	x = b
	goto f
cr:
	bR = b + -1
	gP = 0
	gQ = base.B2i32(bR != gP)
	bS = l0 + 17
	if bS&3 == gP {
		Z = gQ
		w = bS
		x = bR
		goto f
	}
	if bR == 0 {
		Z = gQ
		w = bS
		x = bR
		goto f
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if kB == h&255 {
		a1 = bS
		a2 = bR
		goto t
	}
	bT = b + -2
	gR = 0
	gS = base.B2i32(bT != gR)
	bU = l0 + 18
	if bU&3 == gR {
		Z = gS
		w = bU
		x = bT
		goto f
	}
	if bT == 0 {
		Z = gS
		w = bU
		x = bT
		goto f
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if kC == h&255 {
		a1 = bU
		a2 = bT
		goto t
	}
	bV = b + -3
	gT = 0
	gU = base.B2i32(bV != gT)
	bW = l0 + 19
	if bW&3 == gT {
		Z = gU
		w = bW
		x = bV
		goto f
	}
	if bV == 0 {
		Z = gU
		w = bW
		x = bV
		goto f
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if kD == h&255 {
		a1 = bW
		a2 = bV
		goto t
	}
	gV = b + -4
	Z = base.B2i32(gV != 0)
	w = l0 + 20
	x = gV
	goto f
ct:
	g0 = gZ + -1
	if g0 != 0 {
		cT = cT + 1
		gZ = g0
		goto cs
	}
	goto S
dp:
	b4 = i
	goto an
cB:
	he = dX + 1
	if i != he {
		dX = he
		a3 = d1
		goto cw
	}
	goto dp
T:
	d1 = 0
	goto cA
g:
	if ab == 0 {
		goto T
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if kL == h&255 {
		d0 = y
		cV = z
		goto at
	}
	if uint32(z) < 4 {
		d0 = y
		cV = z
		goto at
	}
	cU = y
	dY = z
dq:
	kM = *(*int32)(unsafe.Add(a, uint32(cU)))
	g9 = kM ^ h&255*16843009
	ha = -2139062144
	if (16843008-g9|g9)&ha != ha {
		a4 = cU
		a5 = dY
		goto u
	}
	hb = cU + 4
	dZ = dY + -4
	if 3 < uint32(dZ) {
		cU = hb
		dY = dZ
		goto dq
	}
	d0 = hb
	cV = dZ
at:
	if cV == 0 {
		goto T
	}
	a4 = d0
	a5 = cV
	goto u
ao:
	ab = base.B2i32(aa != g1)
	y = bX
	z = aa
	goto g
cx:
	bY = aa + -1
	g2 = 0
	g3 = base.B2i32(bY != g2)
	bZ = a3 + 2
	if bZ&3 == g2 {
		ab = g3
		y = bZ
		z = bY
		goto g
	}
	if bY == 0 {
		ab = g3
		y = bZ
		z = bY
		goto g
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if kI == h&255 {
		a4 = bZ
		a5 = bY
		goto u
	}
	b0 = aa + -2
	g4 = 0
	g5 = base.B2i32(b0 != g4)
	iq = 3
	b1 = a3 + iq
	if b1&iq == g4 {
		ab = g5
		y = b1
		z = b0
		goto g
	}
	if b0 == 0 {
		ab = g5
		y = b1
		z = b0
		goto g
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if kJ == h&255 {
		a4 = b1
		a5 = b0
		goto u
	}
	b2 = aa + -3
	g6 = 0
	g7 = base.B2i32(b2 != g6)
	b3 = a3 + 4
	if b3&3 == g6 {
		ab = g7
		y = b3
		z = b2
		goto g
	}
	if b2 == 0 {
		ab = g7
		y = b3
		z = b2
		goto g
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if kK == h&255 {
		a4 = b3
		a5 = b2
		goto u
	}
	g8 = aa + -4
	ab = base.B2i32(g8 != 0)
	y = a3 + 5
	z = g8
	goto g
cz:
	hd = hc + -1
	if hd != 0 {
		cW = cW + 1
		hc = hd
		goto cy
	}
	goto T
cC:
	a6 = b4*hf + b
	if -1 < a6 {
		goto dr
	}
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kS, 16883995)
	a = m.M
	at = kR
U:
	if at == 0 {
		c = 0
		goto a
	}
	k = G
	hk = b4 + 1
	b5 = at + 16
ds:
	O = dW - k
	hl = 0
	if k&3 == hl {
		goto au
	}
	if O == 0 {
		goto au
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if kW != h&255 {
		goto dt
	}
	a7 = k
	a8 = O
y:
	cZ = a7
	hx = a8
du:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if k2 != h&255 {
		goto dv
	}
	cc = cZ
dw:
	if cc == 0 {
		d8 = O
		hD = k
		hE = b5
		goto dx
	}
	if cc != k {
		goto dy
	}
	d6 = b5
	hz = k
dz:
	if d == 0 {
		goto dA
	}
	base.MemoryCopy(m, d6, j, d)
dA:
	hA = d6 + d
	hB = 1
	d7 = hz + hB
	hC = hk + -1
	if hB < hC {
		k = d7
		hk = hC
		b5 = hA
		goto ds
	}
	d8 = dW - d7
	hD = d7
	hE = hA
dx:
	if d8 != 0 {
		goto dB
	}
	c = at
	goto a
dr:
	if a6 == 0 {
		at = 19690960
		goto U
	}
	if !(uint32(a6) < 2147483631) {
		kT = 0
		kU = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, kU, 16905618)
		a = m.M
		at = kT
		goto U
	}
	as = Fn2589(m, a6+17)
	a = m.M
	if as == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 19575216
	hg = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < hg {
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hg + 1
dD:
	Fn2386(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(as+8))) = a6
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(as+a6+16))) = uint8(kV)
	hi = as
dE:
	hj = hi
dF:
	at = hj
	goto U
dC:
	hh = Fn4493(m)
	a = m.M
	if hh != 0 {
		hi = hh
		goto dE
	}
	hj = 0
	goto dF
V:
	cc = 0
	goto dw
h:
	if ac == 0 {
		goto V
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if k0 == h&255 {
		d4 = A
		cY = B
		goto av
	}
	if uint32(B) < 4 {
		d4 = A
		cY = B
		goto av
	}
	cX = A
	d2 = B
dG:
	k1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	hu = k1 ^ h&255*16843009
	hv = -2139062144
	if (16843008-hu|hu)&hv != hv {
		a7 = cX
		a8 = d2
		goto y
	}
	hw = cX + 4
	d3 = d2 + -4
	if 3 < uint32(d3) {
		cX = hw
		d2 = d3
		goto dG
	}
	d4 = hw
	cY = d3
av:
	if cY == 0 {
		goto V
	}
	a7 = d4
	a8 = cY
	goto y
au:
	ac = base.B2i32(O != hl)
	A = k
	B = O
	goto h
dt:
	b6 = O + -1
	hm = 0
	hn = base.B2i32(b6 != hm)
	b7 = k + 1
	if b7&3 == hm {
		ac = hn
		A = b7
		B = b6
		goto h
	}
	if b6 == 0 {
		ac = hn
		A = b7
		B = b6
		goto h
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if kX == h&255 {
		a7 = b7
		a8 = b6
		goto y
	}
	b8 = O + -2
	ho = 0
	hp = base.B2i32(b8 != ho)
	b9 = k + 2
	if b9&3 == ho {
		ac = hp
		A = b9
		B = b8
		goto h
	}
	if b8 == 0 {
		ac = hp
		A = b9
		B = b8
		goto h
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if kY == h&255 {
		a7 = b9
		a8 = b8
		goto y
	}
	ca = O + -3
	hq = 0
	hr = base.B2i32(ca != hq)
	hs = 3
	cb = k + hs
	if cb&hs == hq {
		ac = hr
		A = cb
		B = ca
		goto h
	}
	if ca == 0 {
		ac = hr
		A = cb
		B = ca
		goto h
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if kZ == h&255 {
		a7 = cb
		a8 = ca
		goto y
	}
	ht = O + -4
	ac = base.B2i32(ht != 0)
	A = k + 4
	B = ht
	goto h
dv:
	hy = hx + -1
	if hy != 0 {
		cZ = cZ + 1
		hx = hy
		goto du
	}
	goto V
dy:
	d5 = cc - k
	if d5 == 0 {
		goto dH
	}
	base.MemoryCopy(m, b5, k, d5)
dH:
	d6 = b5 + d5
	hz = cc
	goto dz
dB:
	base.MemoryCopy(m, hE, hD, d8)
	c = at
	goto a
dl:
	hI = d - f
	if c0 < c1 {
		goto dI
	}
	c2 = 0
dJ:
	lb = base.I32_div_u_s(b^2147483647, c2)
	if hI <= lb {
		goto dK
	}
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ld, 16876258)
	a = m.M
	c = lc
	goto a
dm:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < P {
		goto dL
	}
	k5 = 0
	k6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, k6, 16883995)
	a = m.M
	a9 = k5
z:
	c = a9
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hF + 1
	c = l0
	goto a
dL:
	if au == 0 {
		goto dM
	}
	if P == 1 {
		k7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
		a9 = k7*24 + 19690980
		goto z
	}
dM:
	if P == 0 {
		a9 = 19690960
		goto z
	}
	if !(uint32(P) < 2147483631) {
		k8 = 0
		k9 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, k9, 16905618)
		a = m.M
		a9 = k8
		goto z
	}
	av = Fn2589(m, P+17)
	a = m.M
	if av == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(av+4))) = 19575216
	hG = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < hG {
		goto dO
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hG + 1
dO:
	Fn2386(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(av+8))) = P
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(av+P+16))) = uint8(la)
	cd = av
dP:
	if au == 0 {
		d9 = cd
		goto W
	}
	if P == 0 {
		d9 = cd
		goto W
	}
	base.MemoryCopy(m, cd+16, au, P)
	a9 = cd
	goto z
W:
	a9 = d9
	goto z
dN:
	hH = Fn4493(m)
	a = m.M
	if hH != 0 {
		cd = hH
		goto dP
	}
	d9 = 0
	goto W
dK:
	ba = c2*hI + b
	if -1 < ba {
		goto dQ
	}
	le = 0
	lf = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lf, 16883995)
	a = m.M
	bb = le
X:
	if bb == 0 {
		c = 0
		goto a
	}
	hN = au + b
	hO = c2 + 1
	ce = bb + 16
	ax = au
dR:
	hP = hN - ax
	hQ = 1
	cf = Fn796(m, ax, hP, J, f, -1, hQ)
	a = m.M
	switch cf + hQ {
	case 0:
		ec = hP
		hU = ce
		hV = ax
		goto dS
	case 1:
		ea = ce
		hR = ax
		goto dT
	default:
	}
	if cf == 0 {
		goto dU
	}
	base.MemoryCopy(m, ce, ax, cf)
dU:
	ea = ce + cf
	hR = ax + cf
dT:
	if d == 0 {
		goto dV
	}
	base.MemoryCopy(m, ea, j, d)
dV:
	hS = ea + d
	eb = hR + f
	hT = hO + -1
	if 1 < uint32(hT) {
		hO = hT
		ce = hS
		ax = eb
		goto dR
	}
	ec = hN - eb
	hU = hS
	hV = eb
dS:
	if ec == 0 {
		goto dW
	}
	base.MemoryCopy(m, hU, hV, ec)
dW:
	c = bb
	goto a
dI:
	c2 = c1
	goto dJ
dQ:
	if ba == 0 {
		bb = 19690960
		goto X
	}
	if !(uint32(ba) < 2147483631) {
		lg = 0
		lh = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, lh, 16905618)
		a = m.M
		bb = lg
		goto X
	}
	aw = Fn2589(m, ba+17)
	a = m.M
	if aw == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 19575216
	hJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < hJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hJ + 1
dY:
	Fn2386(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = ba
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ba+16))) = uint8(li)
	hL = aw
dZ:
	hM = hL
d0:
	bb = hM
	goto X
dX:
	hK = Fn4493(m)
	a = m.M
	if hK != 0 {
		hL = hK
		goto dZ
	}
	hM = 0
	goto d0
di:
	if -1 < b {
		goto d1
	}
	lk = 0
	ll = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ll, 16883995)
	a = m.M
	bc = lk
A:
	c = bc
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hW + 1
	c = l0
	goto a
d1:
	if G == 0 {
		goto d2
	}
	if b == 1 {
		lm = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
		bc = lm*24 + 19690980
		goto A
	}
d2:
	if b == 0 {
		bc = 19690960
		goto A
	}
	if !(uint32(b) < 2147483631) {
		ln = 0
		lo = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, lo, 16905618)
		a = m.M
		bc = ln
		goto A
	}
	ay = Fn2589(m, b+17)
	a = m.M
	if ay == 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 19575216
	hX = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < hX {
		goto d4
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hX + 1
d4:
	Fn2386(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = b
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+b+16))) = uint8(lp)
	cg = ay
d5:
	if G == 0 {
		ed = cg
		goto Y
	}
	if b == 0 {
		ed = cg
		goto Y
	}
	base.MemoryCopy(m, cg+16, G, b)
	bc = cg
	goto A
Y:
	bc = ed
	goto A
d3:
	hY = Fn4493(m)
	a = m.M
	if hY != 0 {
		cg = hY
		goto d5
	}
	ed = 0
	goto Y
bf:
	if bd == 0 {
		aA = 19690960
		goto E
	}
	if !(uint32(bd) < 2147483631) {
		ls = 0
		lt = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, lt, 16905618)
		a = m.M
		aA = ls
		goto E
	}
	az = Fn2589(m, bd+17)
	a = m.M
	if az == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 19575216
	hZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < hZ {
		goto d7
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hZ + 1
d7:
	Fn2386(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(az+8))) = bd
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(az+bd+16))) = uint8(lu)
	h1 = az
d8:
	h2 = h1
d9:
	aA = h2
	goto E
d6:
	h0 = Fn4493(m)
	a = m.M
	if h0 != 0 {
		h1 = h0
		goto d8
	}
	h2 = 0
	goto d9
Z:
	c8 = 0
	goto bk
i:
	if ad == 0 {
		goto Z
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if lz == g&255 {
		eg = C
		c6 = D
		goto aw
	}
	if uint32(D) < 4 {
		eg = C
		c6 = D
		goto aw
	}
	c5 = C
	ee = D
ea:
	lA = *(*int32)(unsafe.Add(a, uint32(c5)))
	id = lA ^ g&255*16843009
	ie = -2139062144
	if (16843008-id|id)&ie != ie {
		be = c5
		bf = ee
		goto n
	}
	ig = c5 + 4
	ef = ee + -4
	if 3 < uint32(ef) {
		c5 = ig
		ee = ef
		goto ea
	}
	eg = ig
	c6 = ef
aw:
	if c6 == 0 {
		goto Z
	}
	be = eg
	bf = c6
	goto n
ai:
	ad = base.B2i32(Q != h4)
	C = n
	D = Q
	goto i
bh:
	ch = Q + -1
	h5 = 0
	h6 = base.B2i32(ch != h5)
	ci = n + 1
	if ci&3 == h5 {
		ad = h6
		C = ci
		D = ch
		goto i
	}
	if ch == 0 {
		ad = h6
		C = ci
		D = ch
		goto i
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if lw == g&255 {
		be = ci
		bf = ch
		goto n
	}
	cj = Q + -2
	h7 = 0
	h8 = base.B2i32(cj != h7)
	ck = n + 2
	if ck&3 == h7 {
		ad = h8
		C = ck
		D = cj
		goto i
	}
	if cj == 0 {
		ad = h8
		C = ck
		D = cj
		goto i
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if lx == g&255 {
		be = ck
		bf = cj
		goto n
	}
	cl = Q + -3
	h9 = 0
	ia = base.B2i32(cl != h9)
	ib = 3
	cm = n + ib
	if cm&ib == h9 {
		ad = ia
		C = cm
		D = cl
		goto i
	}
	if cl == 0 {
		ad = ia
		C = cm
		D = cl
		goto i
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ly == g&255 {
		be = cm
		bf = cl
		goto n
	}
	ic = Q + -4
	ad = base.B2i32(ic != 0)
	C = n + 4
	D = ic
	goto i
bj:
	ii = ih + -1
	if ii != 0 {
		c7 = c7 + 1
		ih = ii
		goto bi
	}
	goto Z
bn:
	base.MemoryCopy(m, in, im, ej)
	c = aA
	goto a
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, b, o, du, dv, l, aT, K, L, dw, dx, aU, q, aV, aW, aX int32
	var aY, aa, aZ, dy, a0, dz, e, a1, dA, dB, a2, a3, a4, ab, a5, j int32
	var N, dC, a6, ac, ad, a7, a8, a9, ae, ba, dD, bb, af, ag, dE, dF int32
	var O, bc, dG, ah, bd, be, f, bf, dH, dI, bg, dJ, t, dK, dL, dM int32
	var y, ai, bh, bi, dN, dO, aj, z, P, bj, bk, bl, bm, bn, bo, bp int32
	var dP, bq, dQ, br, bs, bt, dR, dS, bu, dT, bv, ak, dU, dV, al, bw int32
	var bx, by, am, bz, bA, bB, u, v, bC, i, an, bD, dW, dX, bE, bF int32
	var ao, dY, dZ, bG, bH, d0, bI, ap, d1, bJ, aq, bK, bL, bM, bN, Q int32
	var bO, g, d2, d3, bP, d4, R, bQ, bR, bS, d5, d6, bT, d7, d8, ar int32
	var as, bU, bV, at, d, n, d9, ea, S, T, eb, ec, bW, bX, au, A int32
	var bY, bZ, b0, b1, b2, av, b3, ed, b4, ee, B, aw, b5, b6, ax, p int32
	var b7, k, b8, ef, b9, eg, ca, r, s, ay, cb, cc, cd, ce, C, cf int32
	var cg, eh, ei, ch, ci, cj, ej, ek, el, D, w, U, ck, cl, cm, cn int32
	var E, V, co, cp, az, cq, cr, cs, ct, F, cu, cv, cw, em, aA, aB int32
	var cx, cy, G, aC, cz, cA, aD, cB, cC, H, cD, cE, en, aE, cF, cG int32
	var aF, cH, cI, cJ, aG, aH, cK, eo, cL, cM, ep, eq, er, es, et, W int32
	var aI, cN, cO, eu, h, aJ, cP, cQ, aK, cR, cS, cT, ev, ew, ex, ey int32
	var ez, aL, cU, cV, aM, cW, cX, cY, cZ, c0, c1, I, c2, c3, x, c4 int32
	var eA, eB, eC, X, c5, Y, eD, aN, c6, eE, aO, c7, c8, aP, c9, eF int32
	var da, aQ, db, aR, dc, dd, aS, de, df, dg, dh, eG, di, eH, dj, dk int32
	var eI, Z, dl, dm, dn, do, eJ, dp, dq, J, dr, ds, c int32
	_, _ = er, ez
	dt = m.G0
	b = dt - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if o != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	dv = Fn4454(m, du, 16807046, b)
	a = m.M
	c = dv
a:
	m.G0 = b + 96
	return c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	l = 0
	aT = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	if L == aT {
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = dx + -1
	Fn2386(m, L)
	a = m.M
	q = L
ad:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aa = q + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = q + -4
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | dy&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+8))) = l
	a0 = aV + 3824
	dz = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = aa
	e = q
ae:
	if e == 0 {
		c = l
		goto a
	}
	a1 = 4
	dA = *(*int32)(unsafe.Add(a, uint32(l3+a1)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+87))))
	if dB&a1 == 0 {
		a3 = b + 88
		a4 = 1
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if a2 < 1 {
		goto r
	}
	a3 = l3 + 16
	a4 = a2
af:
	ab = a3
	a5 = a4
ag:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if dC < 0 {
		goto s
	}
	if N == 19600108 {
		goto ah
	}
	a6 = 19600108
	ac = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if ac != 0 {
		goto ai
	}
	ad = N
aj:
	if ad != a6 {
		goto ak
	}
	ag = 1
t:
	if ag == 0 {
		goto h
	}
ah:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if dE != 1 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if dF != 19637168 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		f = O
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	f = O
u:
	bf = 4
	dH = *(*int32)(unsafe.Add(a, uint32(f+bf)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+87))))
	if dI&bf == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bg == 0 {
		goto al
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f+bg<<2+12)))
	if dJ == 19635908 {
		goto v
	}
al:
	t = 2147483647
	dK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+87))))
	if dL&2 != 0 {
		goto am
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	z = -1
f:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < z {
		goto an
	}
	if 1073741823 < P {
		goto w
	}
	bj = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	Fn2323(m, f)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		c = l
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl == 0 {
		goto i
	}
	c = l
	goto a
ao:
	e = aT
	goto ae
ac:
	aU = Fn4588(m, 19608672)
	a = m.M
	if aU == 0 {
		goto ao
	}
	q = aU
	goto ad
j:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = 0
	if u == v {
		c = v
		goto a
	}
	bC = 1
	if o < bC {
		g = u
		goto x
	}
	i = u
	an = l2 + 16
	bD = o
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	dX = Fn2340(m, dW, 19704052, b+92)
	a = m.M
	if -1 < dX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		c = v
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		c = v
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = v
	goto a
y:
	Fn2323(m, e)
	a = m.M
	u = bB
	goto j
r:
	am = Fn590(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		u = am
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		u = am
		goto j
	}
	bB = am
	goto y
g:
	by = a5 + -1
	if by != 0 {
		ab = ab + 4
		a5 = by
		goto ag
	}
	goto r
i:
	bB = 0
	goto y
s:
	if j == 0 {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+84)))
	if dS&33554432 == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bu + 1
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bv = e + 8
	ak = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dT <= ak {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak + 1
	dU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dU+ak<<2))) = j
	al = 0
A:
	if -1 < al {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		c = l
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		c = l
		goto a
	}
	goto i
b:
	bp = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(dP+88)))
	if bq == bp {
		br = bp
		goto at
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = dQ
at:
	if br == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		c = l
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt == 0 {
		goto i
	}
	c = l
	goto a
h:
	dG = Fn2340(m, j, 19704140, b+92)
	a = m.M
	if dG < 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah != 19619644 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, _consts[12])) = be
	if be != 0 {
		goto b
	}
	Fn2323(m, 19619644)
	a = m.M
	goto b
k:
	ag = af
	goto t
ai:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if a9 < 1 {
		af = a8
		goto k
	}
	ae = ac + 16
	ba = a9
av:
	dD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dD == a6 {
		goto aw
	}
	bb = ba + -1
	if bb == 0 {
		af = a8
		goto k
	}
	ae = ae + 4
	ba = bb
	goto av
ax:
	af = 0
	goto k
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(ad+128)))
	if a7 != 0 {
		ad = a7
		goto aj
	}
	goto ax
aw:
	ag = 1
	goto t
au:
	if ah == 0 {
		goto b
	}
	f = ah
	goto u
v:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
am:
	if e != f {
		goto ay
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = Fn1703(m, e, 0, dM)
	a = m.M
	if y != 0 {
		goto az
	}
	z = -1
	goto f
l:
	z = aj
	goto f
ay:
	if f != 0 {
		goto aA
	}
	dN = Fn1708(m, e, t, t, 0)
	a = m.M
	z = dN
	goto f
az:
	ai = Fn1708(m, e, t, t, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		aj = ai
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		aj = ai
		goto l
	}
	Fn2323(m, y)
	a = m.M
	z = ai
	goto f
aA:
	dO = Fn1708(m, e, t, t, f)
	a = m.M
	aj = dO
	goto l
an:
	if 1073741823 < P {
		goto g
	}
	bm = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
	goto g
z:
	Fn4503(m, 16937432, 569)
	a = m.M
	al = -1
	goto A
as:
	dV = Fn1700(m, e, j)
	a = m.M
	al = dV
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	d2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+84)))
	bP = d3 & 67108864
	if bP == 0 {
		R = bC
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = d4
aB:
	if R == o {
		goto aC
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto B
	}
	Fn2323(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if o < R {
		goto aD
	}
	bS = 16782808
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	d5 = *(*int32)(unsafe.Add(a, _consts[6]))
	d6 = Fn4454(m, d5, 16919430, b+48)
	a = m.M
	c = d6
	goto a
aF:
	g = Q
	goto x
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao != 0 {
		goto aG
	}
	Q = i
C:
	bO = bD + -1
	if bO != 0 {
		i = Q
		an = an + 4
		bD = bO
		goto ap
	}
	goto aF
aG:
	if ao == 19619644 {
		Q = i
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	if dZ&67108864 != 0 {
		goto aH
	}
	bG = 17018031
aI:
	bH = b + 64
	d0 = m.G0
	bI = 16
	ap = d0 - bI
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bH
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn910(m, d1, ao, bG, bH)
	a = m.M
	m.G0 = ap + bI
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bL
	if bL != 0 {
		goto D
	}
	Fn2323(m, aq)
	a = m.M
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	Fn2323(m, i)
	a = m.M
E:
	if bJ == 0 {
		c = v
		goto a
	}
	Q = bJ
	goto C
aH:
	bG = 16963338
	goto aI
aC:
	bT = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&2 == bT {
		at = l1
		d = bT
		goto F
	}
	ar = Fn590(m, l1)
	a = m.M
	if ar != 0 {
		at = ar
		d = ar
		goto F
	}
	as = 0
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		c = as
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		c = as
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = as
	goto a
aD:
	bS = 16779619
	goto aE
F:
	n = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if n != 0 {
		goto aJ
	}
	B = 19731580
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B == 0 {
		goto aK
	}
	if n < 1 {
		Z = g
		goto aL
	}
	if bP != 0 {
		goto aM
	}
	aw = b + 84
aN:
	b5 = 16
	b6 = 0
	ax = b6
	p = b6
aO:
	b7 = at + b5 + ax<<2
	k = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = k + 4
	ef = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ef+84)))
	if -1 < b9 {
		goto aP
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ca + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(eg+p<<2+16))) = k
G:
	dj = p + 1
aR:
	dk = ax + 1
	if dk != n {
		ax = dk
		p = dj
		goto aO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = eI
aL:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto H
	}
	Fn2323(m, Z)
	a = m.M
H:
	if d == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = eJ
	goto a
aJ:
	if !(-1 < n) {
		Fn4503(m, 16937735, 40)
		a = m.M
		B = 0
		goto m
	}
	if 20 < uint32(n) {
		goto aS
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[8]))
	S = ea + n<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13])))
	if T == d9 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))) = ec + -1
	Fn2386(m, T)
	a = m.M
	au = T
aT:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = -1
	A = au
aU:
	bY = n << 2
	if bY == 0 {
		goto aV
	}
	base.MemoryFill(m, A+16, int32(0), bY)
aV:
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+3836)))
	b1 = b0 + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	av = A + -8
	*(*int32)(unsafe.Add(a, uint32(b2))) = av
	b3 = A + -4
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 | ed&3
	b4 = bZ + 3824
	ee = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ee + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	B = A
	goto m
J:
	B = 0
	goto m
aW:
	bX = Fn4493(m)
	a = m.M
	if bX != 0 {
		A = bX
		goto aU
	}
	goto J
I:
	bW = Fn4590(m, 19637168, n)
	a = m.M
	if bW != 0 {
		au = bW
		goto aT
	}
	goto J
aS:
	if 536870907 < uint32(n) {
		goto aW
	}
	goto I
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto K
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto K
	}
	Fn2323(m, g)
	a = m.M
K:
	J = 0
	if d == J {
		c = J
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		c = J
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		c = J
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = J
	goto a
aM:
	aw = g + 16
	goto aN
aP:
	if b9&100663296 == 0 {
		goto aX
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = Fn1316(m, l0, k, l2, r)
	a = m.M
	if s != 0 {
		goto aY
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc
	if cc != 0 {
		goto L
	}
	Fn2323(m, ay)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto M
	}
	Fn2323(m, r)
	a = m.M
M:
	C = 0
	if d == C {
		c = C
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		c = C
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		c = C
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = C
	goto a
N:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eH+p<<2+16))) = di
	goto G
aX:
	cw = Fn2340(m, k, 19703996, b+92)
	a = m.M
	if cw < 1 {
		G = cw
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = Fn2345(m, em)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		G = aA
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		G = aA
		goto o
	}
	Fn2323(m, aB)
	a = m.M
	G = aA
o:
	if -1 < G {
		goto aZ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cz {
		goto O
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cA
	if cA != 0 {
		goto O
	}
	Fn2323(m, aC)
	a = m.M
O:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cC
	if cC != 0 {
		goto P
	}
	Fn2323(m, aD)
	a = m.M
P:
	H = 0
	if d == H {
		c = H
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		c = H
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		c = H
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = H
	goto a
aY:
	eh = *(*int32)(unsafe.Add(a, uint32(b8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+87))))
	if ei&4 != 0 {
		di = s
		goto N
	}
	if s != 0 {
		goto a0
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	if cj == ch {
		goto a1
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	if ej != 0 {
		E = ch
		goto d
	}
a1:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, ci, el, 16896653)
	a = m.M
	V = ek
Q:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	Fn2323(m, s)
	a = m.M
R:
	if V != 0 {
		di = V
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cr
	if cr != 0 {
		goto S
	}
	Fn2323(m, az)
	a = m.M
S:
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto T
	}
	Fn2323(m, r)
	a = m.M
T:
	F = 0
	if d == F {
		c = F
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		c = F
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		c = F
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = F
	goto a
d:
	V = E
	goto Q
a0:
	D = 0
	w = Fn1692(m, D)
	a = m.M
	if w == D {
		E = D
		goto d
	}
	U = Fn1709(m, w, s)
	a = m.M
	if U != 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		E = D
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		E = D
		goto d
	}
	Fn2323(m, w)
	a = m.M
	V = 0
	goto Q
a2:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto U
	}
	Fn2323(m, U)
	a = m.M
U:
	E = w
	goto d
aZ:
	en = Fn2340(m, k, 19704100, b+92)
	a = m.M
	if -1 < en {
		goto a3
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cG
	if cG != 0 {
		goto V
	}
	Fn2323(m, aE)
	a = m.M
V:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI
	if cI != 0 {
		goto c
	}
	Fn2323(m, aF)
	a = m.M
c:
	if d == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	c = 0
	goto a
a4:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eG+p<<2+16))) = h
	goto G
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cJ == 0 {
		goto a5
	}
	if o < 1 {
		goto a6
	}
	aG = aw
	aH = l2 + b5
	cK = o
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eo == k {
		goto a8
	}
	cL = 4
	cM = cK + -1
	if cM != 0 {
		aG = aG + cL
		aH = aH + cL
		cK = cM
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[6]))
	er = Fn4454(m, eq, 16941156, b+32)
	a = m.M
	W = ep
a9:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cN {
		h = W
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cO
	if cO != 0 {
		h = W
		goto p
	}
	Fn2323(m, aI)
	a = m.M
	h = W
p:
	if h != 0 {
		goto ba
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		goto W
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ
	if cQ != 0 {
		goto W
	}
	Fn2323(m, aJ)
	a = m.M
W:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto c
	}
	Fn2323(m, aK)
	a = m.M
	goto c
a5:
	eu = Fn1317(m, k, l2, aw)
	a = m.M
	h = eu
	goto p
a8:
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	et = Fn903(m, cJ, es)
	a = m.M
	W = et
	goto a9
ba:
	if G == 0 {
		goto a4
	}
	cT = 4
	ev = *(*int32)(unsafe.Add(a, uint32(h+cT)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+87))))
	if ew&cT != 0 {
		goto bb
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	ez = Fn4454(m, ey, 16953476, b+16)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto X
	}
	Fn2323(m, aL)
	a = m.M
X:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cX
	if cX != 0 {
		goto Y
	}
	Fn2323(m, aM)
	a = m.M
Y:
	if d == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
	c = 0
	goto a
bb:
	I = b + 88
	c2 = h + 16
	c3 = 8
	x = *(*int32)(unsafe.Add(a, uint32(h+c3)))
	c4 = -1
	eA = *(*int32)(unsafe.Add(a, uint32(I)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+c3)))
	eC = Fn2818(m, I, x+eB+c4)
	a = m.M
	if eC != 0 {
		aR = c4
		goto bc
	}
	if x < 1 {
		goto Z
	}
	if x == 1 {
		c9 = 0
		goto bd
	}
	X = p<<2 + 20
	c5 = 0
	Y = c2
be:
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c6 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(eD+X+-4))) = aN
	eE = *(*int32)(unsafe.Add(a, uint32(I)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c7 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(eE+X))) = aO
	c8 = 8
	aP = c5 + 2
	if x&2147483646 != aP {
		X = X + c8
		c5 = aP
		Y = Y + c8
		goto be
	}
	if x&1 == 0 {
		goto Z
	}
	c9 = aP
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	da = c9 << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(c2+da)))
	db = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = db + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(eF+p<<2+da+16))) = aQ
Z:
	aR = x + p
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dd
	if dd != 0 {
		goto aa
	}
	Fn2323(m, h)
	a = m.M
aa:
	if -1 < aR {
		dj = aR
		goto aR
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = df
	if df != 0 {
		goto c
	}
	Fn2323(m, aS)
	a = m.M
	goto c
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cw, he, c, q, bt, ay, bu, cx, hf, aY, hg, X, bv, hh, hi, hj int32
	var hk, cy, cz, Y, hl, cA, hm, cB, bw, cC, cD, hn, Z, aa, ho, hp int32
	var Q, z, hq, cE, cF, hr, hs, bx, cG, az, ht, by, cH, cI, bz, cJ int32
	var hu, hv, hw, cK, cL, hx, bA, aA, cM, hy, r, bB, cN, hz, hA, hB int32
	var cO, hC, ab, cP, hD, hE, cQ, bC, cR, ac, cS, hF, ad, cT, hG, hH int32
	var ae, cU, cV, af, hI, hJ, cW, ag, hK, cX, cY, cZ, c0, c1, c2, hL int32
	var l, hM, aZ, hN, hO, hP, hQ, hR, c3, hS, c4, hT, hU, c5, hV, c6 int32
	var c7, a0, w, c8, c9, da, db, bD, dc, hW, dd, hX, a1, de, n, df int32
	var hY, hZ, dg, h0, h1, h2, h3, h4, dh, di, dj, dk, bE, dl, h5, dm int32
	var h6, h7, bF, ah, dn, h8, h9, ia, aB, aC, do, dp, ib, dq, ic, aD int32
	var id, a2, a3, ie, ig, dr, R, ds, bG, dt, du, dv, a4, ih, ii, bH int32
	var dw, dx, dy, dz, dA, dB, bI, dC, ij, dD, ik, a5, d, bJ, il, dE int32
	var ai, dF, im, in, dG, io, dH, ip, a6, bK, dI, dJ, dK, iq, dL, ir int32
	var is, a7, it, iu, b, dM, dN, iv, iw, ix, dO, iy, iz, iA, iB, iC int32
	var iD, bL, dP, S, dQ, dR, dS, bM, dT, bN, dU, dV, iE, dW, dX, dY int32
	var dZ, F, a8, aj, aE, a9, iF, bO, iG, iH, d0, aF, ba, iI, d1, d2 int32
	var d3, d4, d5, ak, d6, d7, iJ, d8, d9, ea, iK, eb, iL, bb, f, G int32
	var bc, ec, iM, iN, iO, ed, aG, ee, ef, eg, iP, iQ, iR, eh, iS, iT int32
	var iU, iV, bP, bd, ei, ej, aH, ek, el, em, en, eo, bQ, be, ep, eq int32
	var er, bR, es, et, eu, bf, ev, bS, ew, ex, iW, ey, ez, eA, eB, bT int32
	var eC, eD, eE, eF, iX, aI, eG, iY, eH, iZ, eI, aJ, bg, i0, bU, i1 int32
	var i2, eJ, aK, bh, i3, eK, eL, eM, eN, eO, al, eP, eQ, i4, eR, eS int32
	var eT, i5, eU, i6, bi, H, eV, eW, x, I, eX, eY, eZ, i7, e0, i8 int32
	var e1, e2, e3, e4, e5, i, bj, e6, A, e7, i9, J, bV, ja, jb, e8 int32
	var e9, jc, jd, je, k, fa, jf, fb, jg, jh, fc, bW, ji, jj, jk, bX int32
	var fd, fe, ff, fg, fh, fi, fj, jl, K, bY, jm, jn, fk, fl, jo, jp int32
	var jq, bk, L, jr, js, jt, ju, bZ, jv, fm, fn, fo, h, fp, fq, jw int32
	var b0, fr, fs, e, b1, ft, b2, b3, fu, fv, fw, b4, fx, jx, fy, b5 int32
	var b6, jy, jz, jA, fz, am, b7, jB, fA, fB, jC, jD, b8, b9, aL, jE int32
	var T, fC, fD, jF, ca, fE, fF, an, ao, fG, fH, s, j, cb, cc, fI int32
	var jG, fJ, jH, fK, jI, jJ, fL, B, ap, jK, jL, U, C, jM, fM, fN int32
	var jN, jO, cd, fO, aM, jP, ce, fP, fQ, cf, fR, jQ, jR, jS, fS, fT int32
	var jT, cg, aN, fU, jU, o, ch, fV, jV, jW, jX, fW, jY, aq, fX, jZ int32
	var j0, ci, fY, N, cj, aO, j1, ck, j2, O, j3, fZ, f0, j4, j5, f1 int32
	var f2, f3, j6, j7, aP, j8, j9, cl, ka, kb, cm, kc, kd, ke, f4, kf int32
	var ar, f5, kg, kh, V, ki, f6, kj, kk, bl, f7, kl, km, kn, ko, bm int32
	var f8, f9, bn, ga, gb, gc, gd, kp, as, ge, kq, kr, at, ks, gf, gg int32
	var gh, gi, bo, gj, gk, kt, cn, gl, P, aQ, gm, gn, au, gp, gq, gr int32
	var gs, ku, gt, gu, gv, kv, kw, gw, bp, gx, gy, gz, gA, gB, bq, gC int32
	var gD, gE, kx, W, D, ky, gF, gG, kz, kA, co, gH, aR, kB, cp, gI int32
	var gJ, cq, gK, kC, kD, kE, gL, gM, kF, cr, aS, gN, kG, g, kH, gO int32
	var kI, gP, gQ, gR, gS, gT, cs, gU, gV, gW, gX, av, gY, aw, t, gZ int32
	var kJ, kK, g0, aT, g1, g2, aU, kL, kM, u, g3, kN, g4, g5, g6, p int32
	var v, kO, g7, ct, cu, br, aV, cv, g8, g9, ax, aW, aX, ha, hb, bs int32
	var hc, hd, y int32
	var kP, kQ, kR, kS, kT, kU, kV, kW, E int64
	_, _, _, _, _, _ = hm, hR, hV, iV, ko, ku
	cw = 0
	he = m.G0
	c = he - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cw
	bt = l1
	bu = cw
	q = bt
	ay = bu
aP:
	cx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hf = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if hf == 19608144 {
		bt = cx
		bu = q
		q = bt
		ay = bu
		goto aP
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+836)))
	if aY == 0 {
		goto S
	}
	hg = m.G0
	X = hg - 16
	m.G0 = X
	bv = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if bv == 19634640 {
		goto o
	}
	if bv == 19635216 {
		goto o
	}
	hh = Fn2866(m, bv, 19634640)
	a = m.M
	if hh != 0 {
		goto o
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	hj = Fn2866(m, hi, 19635216)
	a = m.M
	if hj != 0 {
		goto o
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	Z = -1
k:
	m.G0 = X + 16
	if Z == 0 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ho = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ho != 19608144 {
		goto aQ
	}
	hp = m.G0
	Q = hp - 16
	m.G0 = Q
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if hq != 19608144 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+788)))
	if uint32(cF) <= uint32(Q) {
		bx = z
		goto T
	}
	if uint32(Q) < uint32(cF+-16384) {
		bx = z
		goto T
	}
	hr = Fn4010(m, cE, 16786071)
	a = m.M
	if hr != 0 {
		r = 0
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bx = hs
T:
	cG = 0
	az = Fn1679(m, bx)
	a = m.M
	if az == cG {
		r = cG
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	by = Fn3330(m, 16946424, Q)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cH {
		r = by
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cI
	if cI != 0 {
		r = by
		goto b
	}
	Fn2323(m, az)
	a = m.M
	r = by
b:
	m.G0 = Q + 16
	bC = r
aS:
	if bC != 0 {
		ac = bC
		goto B
	}
	y = 0
e:
	m.G0 = c + 96
	return y
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(c1) <= uint32(c) {
		goto C
	}
	if uint32(c) < uint32(c1+-16384) {
		goto C
	}
	c2 = 16786040
	hL = m.G0
	l = hL - 112
	m.G0 = l
	hM = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(l) < uint32(hM) {
		goto aT
	}
	aZ = l0 + 44
	hN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if hN != 0 {
		c4 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 1
	hO = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c2
	hP = base.I32_div_s(hO-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = hP
	hQ = *(*int32)(unsafe.Add(a, _consts[15]))
	hR = Fn4459(m, l0, hQ, 16832682, l+16)
	a = m.M
	c3 = -1
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hS + c3
	c4 = c3
aU:
	m.G0 = l + 112
	if c4 == 0 {
		goto C
	}
	y = 0
	goto e
o:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if hk != 19646544 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cy != -1 {
		cD = cy
		goto U
	}
aV:
	cz = Fn2347(m, l1)
	a = m.M
	if cz != -1 {
		cD = cz
		goto U
	}
	Y = Fn4477(m)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	if hl == cA {
		goto aW
	}
	Fn4456(m, Y)
	a = m.M
	Z = -1
	goto k
U:
	hn = Fn2663(m, aY, l1, cD, X+12)
	a = m.M
	Z = hn
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Y
	hm = Fn4454(m, cA, 17017394, X)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		Z = -1
		goto k
	}
	bw = -1
	cC = cB + bw
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		Z = bw
		goto k
	}
	Fn2323(m, Y)
	a = m.M
	Z = bw
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ac
	cS = c + 64
	hF = m.G0
	ad = hF - 48
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cS
	cT = ad + 12
	Fn3245(m, cT)
	a = m.M
	hG = Fn3325(m, cT, 17004246, cS)
	a = m.M
	if -1 < hG {
		goto aX
	}
	Fn3249(m, ad+12)
	a = m.M
	ae = 0
aY:
	m.G0 = ad + 48
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto V
	}
	Fn2323(m, ac)
	a = m.M
V:
	if ae != 0 {
		goto aZ
	}
	y = 0
	goto e
W:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		ac = aa
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR + 1
	ac = aa
	goto B
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bB == 0 {
		goto W
	}
	cN = 4
	hz = *(*int32)(unsafe.Add(a, uint32(bB+cN)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz+87))))
	if hA&cN == 0 {
		goto a0
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	if hB < 1 {
		goto W
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	cO = c + 80
	hC = m.G0
	ab = hC - 48
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cO
	cP = ab + 12
	Fn3245(m, cP)
	a = m.M
	hD = Fn3325(m, cP, 17000558, cO)
	a = m.M
	if -1 < hD {
		goto a1
	}
	Fn3249(m, ab+12)
	a = m.M
	cQ = 0
a2:
	m.G0 = ab + 48
	bC = cQ
	goto aS
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bz == 0 {
		goto X
	}
	cJ = 4
	hu = *(*int32)(unsafe.Add(a, uint32(bz+cJ)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+87))))
	if hv&cJ == 0 {
		goto a3
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if hw < 1 {
		goto X
	}
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if cK <= 1073741823 {
		goto a4
	}
	r = z
	goto b
X:
	cL = 0
	hx = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bA = Fn3433(m, z, 46, cL, hx, 1)
	a = m.M
	if bA == -2 {
		r = cL
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < bA {
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cM {
		r = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cM + 1
	r = aA
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(z))) = cK + 1
	r = z
	goto b
a5:
	hy = Fn3456(m, aA, 0, bA)
	a = m.M
	r = hy
	goto b
a1:
	hE = Fn3264(m, ab+12)
	a = m.M
	cQ = hE
	goto a2
aX:
	hH = Fn3264(m, ad+12)
	a = m.M
	ae = hH
	goto aY
aZ:
	af = 0
	hI = *(*int32)(unsafe.Add(a, _consts[16]))
	hJ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4499(m, cW, hI, ae, hJ, af, af)
	a = m.M
	if ag == af {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	Fn4458(m, cW, hK, ag)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto D
	}
	Fn2323(m, ag)
	a = m.M
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cZ {
		y = af
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c0
	if c0 != 0 {
		y = af
		goto e
	}
	Fn2323(m, ae)
	a = m.M
	y = af
	goto e
C:
	c6 = l0 + 836
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 != 0 {
		n = c7
		goto a6
	}
	a0 = 0
	w = Fn2863(m, 19634640, a0)
	a = m.M
	if w == a0 {
		a1 = a0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(w+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(w+20))) = w + 32
	*(*int32)(unsafe.Add(a, uint32(w+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[8]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+3836)))
	da = c9 + 4
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bD = w + -8
	*(*int32)(unsafe.Add(a, uint32(db))) = bD
	dc = w + -4
	hW = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db | hW&3
	dd = c8 + 3824
	hX = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = hX + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c9
	*(*int32)(unsafe.Add(a, uint32(da))) = bD
	a1 = w
a7:
	*(*int32)(unsafe.Add(a, uint32(c6))) = a1
	de = 0
	if a1 == de {
		cb = a0
		cc = de
		goto a8
	}
	n = a1
a6:
	df = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if df == 19634640 {
		goto a9
	}
	hY = Fn2866(m, df, 19634640)
	a = m.M
	if hY == 0 {
		goto ba
	}
a9:
	hZ = Fn2691(m, n, l1)
	a = m.M
	bF = hZ
Y:
	if bF < 0 {
		j = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if ay == 0 {
		aB = ah
		goto E
	}
	if ah != 0 {
		goto bb
	}
	aB = 0
E:
	if aB != 0 {
		goto bc
	}
	aC = 19619644
bd:
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		d = aC
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	d = aC
Z:
	bJ = 0
	il = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(il+56)))
	if dE == bJ {
		a6 = bJ
		goto aa
	}
	ai = dE
be:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ai+38))))
	if 2 < dF {
		goto bf
	}
	if dF == 1 {
		goto ab
	}
	im = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	in = *(*int32)(unsafe.Add(a, uint32(ai)))
	dG = in & -2
	io = *(*int32)(unsafe.Add(a, uint32(dG+120)))
	if uint32(dG+io<<1+128) <= uint32(im) {
		goto ab
	}
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if dH != 0 {
		ai = dH
		goto be
	}
	a6 = bJ
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dI = 19701076
	dJ = c + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if dK == 19611248 {
		goto bg
	}
	if dK != 19614240 {
		goto bh
	}
bg:
	iq = Fn1954(m, bK, dI, dJ)
	a = m.M
	a7 = iq
F:
	if a7 < 0 {
		j = d
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if it != 0 {
		goto bi
	}
	iu = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, iu, 16920578)
	a = m.M
	j = d
a:
	cb = j
	cc = n
a8:
	fI = 0
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*int32)(unsafe.Add(a, uint32(jG+88)))
	if fJ == fI {
		fK = fI
		goto bj
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fJ+4)))
	fK = jH
bj:
	if fK == 0 {
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if jI == 0 {
		goto h
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if jJ < 0 {
		goto h
	}
	fL = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jK = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if jK != 19608144 {
		goto bk
	}
	jL = m.G0
	U = jL - 16
	m.G0 = U
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if jM != 19608144 {
		goto bl
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+788)))
	if uint32(fN) <= uint32(U) {
		cd = C
		goto ac
	}
	if uint32(U) < uint32(fN+-16384) {
		cd = C
		goto ac
	}
	jN = Fn4010(m, fM, 16786071)
	a = m.M
	if jN != 0 {
		o = 0
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cd = jO
ac:
	fO = 0
	aM = Fn1679(m, cd)
	a = m.M
	if aM == fO {
		o = fO
		goto c
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(U))) = aM
	ce = Fn3330(m, 16946424, U)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fP {
		o = ce
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fQ
	if fQ != 0 {
		o = ce
		goto c
	}
	Fn2323(m, aM)
	a = m.M
	o = ce
c:
	m.G0 = U + 16
	if o != 0 {
		N = o
		goto p
	}
q:
	gB = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = B
	if bq == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gD
	if gD != 0 {
		goto h
	}
	Fn2323(m, bq)
	a = m.M
h:
	gE = 0
	if cc != 0 {
		gY = cb
		aw = gE
		t = cc
		goto ad
	}
	aW = cb
	aX = gE
bm:
	if aW == 0 {
		goto G
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ha {
		goto G
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hb
	if hb != 0 {
		goto G
	}
	Fn2323(m, aW)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bs == 0 {
		y = aX
		goto e
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hc {
		y = aX
		goto e
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hd
	if hd != 0 {
		y = aX
		goto e
	}
	Fn2323(m, bs)
	a = m.M
	y = aX
	goto e
aT:
	hT = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c2
	hU = base.I32_div_s(hT-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l))) = hU
	c5 = l + 32
	hV = Fn9512(m, c5, 80, 16832638, l)
	a = m.M
	Fn5245(m, 16868904, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gZ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if gZ == 19634640 {
		goto ae
	}
	kJ = Fn2866(m, gZ, 19634640)
	a = m.M
	if kJ != 0 {
		goto ae
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	g0 = -1
bn:
	if g0 <= -1 {
		goto bo
	}
	aU = aw
r:
	kL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if kL != 0 {
		goto bp
	}
	kM = m.G0
	u = kM - 64
	m.G0 = u
	g3 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if g3 == 19634640 {
		goto af
	}
	kN = Fn2866(m, g3, 19634640)
	a = m.M
	if kN != 0 {
		goto af
	}
	Fn4503(m, 16937459, 3052)
	a = m.M
bq:
	m.G0 = u + 64
bp:
	aW = gY
	aX = aU
	goto bm
br:
	kx = m.G0
	W = kx - 16
	m.G0 = W
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ky = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ky != 19608144 {
		goto bs
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+788)))
	if uint32(gG) <= uint32(W) {
		co = D
		goto ag
	}
	if uint32(W) < uint32(gG+-16384) {
		co = D
		goto ag
	}
	kz = Fn4010(m, gF, 16786071)
	a = m.M
	if kz != 0 {
		g = 0
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	co = kA
ag:
	gH = 0
	aR = Fn1679(m, co)
	a = m.M
	if aR == gH {
		g = gH
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	cp = Fn3330(m, 16946424, W)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		g = cp
		goto d
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		g = cp
		goto d
	}
	Fn2323(m, aR)
	a = m.M
	g = cp
d:
	m.G0 = W + 16
	if g == 0 {
		goto ah
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gO = *(*int32)(unsafe.Add(a, uint32(kH+3888)))
	if gO != 0 {
		goto bt
	}
	gP = 0
bu:
	if gP < 0 {
		goto ah
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		av = s
		goto l
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR == 0 {
		gX = s
		goto ai
	}
	av = s
l:
	gY = d
	aw = av
	t = n
	goto ad
ba:
	dg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if dg == 19635216 {
		goto bv
	}
	h0 = Fn2866(m, dg, 19635216)
	a = m.M
	if h0 == 0 {
		goto aj
	}
bv:
	h1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if h1 != 1 {
		goto aj
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if h2 != 19635216 {
		goto H
	}
	h3 = Fn4594(m, n)
	a = m.M
	if h3 != 0 {
		goto H
	}
	h4 = Fn4594(m, l1)
	a = m.M
	if h4 == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	di = *(*int32)(unsafe.Add(a, uint32(dh+3836)))
	dj = di + 4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bE = n + -8
	*(*int32)(unsafe.Add(a, uint32(dk))) = bE
	dl = n + -4
	h5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk | h5&3
	dm = dh + 3824
	h6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = di
	*(*int32)(unsafe.Add(a, uint32(dj))) = bE
H:
	h7 = Fn2691(m, n, l1)
	a = m.M
	bF = h7
	goto Y
aj:
	Fn4503(m, 16937459, 3121)
	a = m.M
	bF = -1
	goto Y
bw:
	dp = 16
	ib = *(*int32)(unsafe.Add(a, uint32(ay+dp)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ib
	dq = 1
	ic = m.G0
	aD = ic - dp
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c + 48
	id = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	if a3 == id {
		goto bx
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18]))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19]))) = ig + -1
	Fn2386(m, a3)
	a = m.M
	R = a3
by:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = -1
	ds = dq
	bG = R + 16
	dt = 0
bz:
	du = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = du + 4
	dv = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if dt&dv != 0 {
		bH = dv
		goto bA
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+85))))
	bH = int32(uint32(ii&64) >> 6)
bA:
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dw + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(bG))) = a4
	dx = ds + -1
	if dx != 0 {
		ds = dx
		bG = bG + 4
		dt = bH
		goto bz
	}
	if bH == 0 {
		a5 = R
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, _consts[8]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+3836)))
	dA = dz + 4
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bI = R + -8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bI
	dC = R + -4
	ij = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB | ij&3
	dD = dy + 3824
	ik = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ik + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = dz
	*(*int32)(unsafe.Add(a, uint32(dA))) = bI
	a5 = R
ak:
	m.G0 = aD + 16
	if a5 != 0 {
		d = a5
		goto Z
	}
	j = 0
	goto a
bb:
	dn = 4
	h8 = *(*int32)(unsafe.Add(a, uint32(ah+dn)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8+87))))
	if h9&dn == 0 {
		aB = ah
		goto E
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if 0 < ia {
		goto bw
	}
	aB = ah
	goto E
bc:
	aC = aB
	goto bd
bC:
	a5 = 0
	goto ak
bx:
	dr = Fn4590(m, 19637168, dq)
	a = m.M
	if dr != 0 {
		R = dr
		goto by
	}
	goto bC
ab:
	ip = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	a6 = ip
	goto aa
bh:
	dL = Fn506(m, bK, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL
	if dL != 0 {
		a7 = 1
		goto F
	}
	ir = *(*int32)(unsafe.Add(a, _consts[20]))
	is = Fn4474(m, ir)
	a = m.M
	if is == 0 {
		a7 = -1
		goto F
	}
	Fn4479(m)
	a = m.M
	a7 = 0
	goto F
bi:
	b = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dM + 1
bD:
	if ay == 0 {
		goto bE
	}
	i = b
i:
	bj = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a6 != 0 {
		goto bF
	}
	A = 19619644
bG:
	e7 = 19674560
	i9 = m.G0
	J = i9 - 32
	m.G0 = J
	if A != 0 {
		goto bH
	}
	bV = 19619644
bI:
	ja = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jb = Fn4796(m, ja, e6)
	a = m.M
	if jb == 0 {
		goto bJ
	}
	e8 = Fn1791(m, e7)
	a = m.M
	if e8 != -1 {
		goto al
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if e9 == 0 {
		goto al
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e9+4)))
	if jc != 0 {
		k = 0
		goto am
	}
al:
	jd = Fn4802(m, i, A, bV, d, e8)
	a = m.M
	k = jd
am:
	m.G0 = J + 32
	if k == 0 {
		h = bj
		goto f
	}
	fa = q + 12
	jf = *(*int32)(unsafe.Add(a, uint32(fa)))
	if i == jf {
		L = k
		goto I
	}
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(q+28))) = fb
	jg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(jg+3896))) = fb
	jh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if jh != 19619052 {
		goto an
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	if bW == 19614240 {
		goto J
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bW+84)))
	if ji&536870912 != 0 {
		goto J
	}
	jj = Fn2866(m, bW, 19614240)
	a = m.M
	if jj != 0 {
		goto J
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	bX = -1
bK:
	if -1 < bX {
		goto bL
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fd {
		h = bj
		goto f
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fe
	if fe == 0 {
		fo = k
		goto ao
	}
	h = bj
f:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	if fq != 0 {
		goto ap
	}
	Fn2323(m, i)
	a = m.M
ap:
	if h == 0 {
		j = d
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if jw == 19608144 {
		goto bM
	}
	e = h
K:
	if l2 == 0 {
		goto s
	}
	if e == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b1 == 19619052 {
		goto bN
	}
	ft = 19619052
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+172)))
	if b2 != 0 {
		goto bO
	}
	b3 = b1
bP:
	if b3 != ft {
		goto bQ
	}
	b6 = 1
aq:
	if b6 == 0 {
		goto s
	}
bN:
	jy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jA = *(*int32)(unsafe.Add(a, uint32(jy+3872)))
	if base.B2i32(jz == jA) == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
s:
	if ay != 0 {
		goto bS
	}
	s = e
t:
	if s != 0 {
		goto br
	}
	j = d
	goto a
bE:
	if d == 19619644 {
		goto ar
	}
	dN = 4
	iv = *(*int32)(unsafe.Add(a, uint32(d+dN)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv+87))))
	if iw&dN != 0 {
		goto bT
	}
	i = b
	goto i
ar:
	dO = l0 + 8
	iy = *(*int32)(unsafe.Add(a, uint32(dO)))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iA = *(*int32)(unsafe.Add(a, uint32(iy+3872)))
	if iz == iA {
		goto bU
	}
	i = b
	goto i
bT:
	ix = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ix == 0 {
		goto ar
	}
	i = b
	goto i
bU:
	iB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	iC = *(*int32)(unsafe.Add(a, uint32(dO)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+3844)))
	if iB != iD {
		i = b
		goto i
	}
	bL = 0
	dP = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(dP)))
	if S < S {
		bM = S
		goto as
	}
	if S <= -1 {
		goto bV
	}
	bM = S
as:
	dT = bM - bL
	if 1 <= dT {
		goto bW
	}
	F = -1
bX:
	if F < 0 {
		goto bY
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dP)))
	aj = F
bZ:
	aE = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aj < a9 {
		goto b0
	}
	iF = Fn3457(m, b)
	a = m.M
	f = iF
m:
	if f == 0 {
		goto at
	}
	G = Fn1675(m, l0, f, 19702160)
	a = m.M
	if G == 0 {
		goto at
	}
	bc = Fn1675(m, l0, f, 19702572)
	a = m.M
	if bc != 0 {
		goto b1
	}
	aH = 0
L:
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto au
	}
	Fn2323(m, G)
	a = m.M
au:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto av
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto av
	}
	Fn2323(m, f)
	a = m.M
av:
	eo = 1
	bQ = aj + eo
	be = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if be < a8 {
		bR = be
		goto aw
	}
	if a8 <= -1 {
		goto b2
	}
	bR = a8
aw:
	es = be + bQ
	et = 0
	if et < es {
		goto b3
	}
	eu = et
b4:
	if bQ < 0 {
		goto b5
	}
	bf = bQ
b6:
	ev = bR - bf
	if 1 <= ev {
		goto b7
	}
	bT = -1
b8:
	if base.B2i32(-1 < bT)&aH != 0 {
		aj = bT
		goto bZ
	}
	eC = 0
	eD = Fn1675(m, l0, b, 19702160)
	a = m.M
	if aH&base.B2i32(eD == eC) == 1 {
		aI = eC
		goto ax
	}
	x = b
	I = eD
u:
	if I == 0 {
		goto M
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto M
	}
	Fn2323(m, I)
	a = m.M
M:
	eZ = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*int32)(unsafe.Add(a, uint32(i7+88)))
	if e0 == eZ {
		e1 = eZ
		goto b9
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	e1 = i8
b9:
	if e1 == 0 {
		goto ca
	}
	if x == 0 {
		j = d
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		j = d
		goto a
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		j = d
		goto a
	}
	Fn2323(m, x)
	a = m.M
	j = d
	goto a
ca:
	if x == 0 {
		j = d
		goto a
	}
	i = x
	goto i
bY:
	if F == -2 {
		goto cb
	}
	i = b
	goto i
bV:
	dQ = S + S
	dR = 0
	if dR < dQ {
		goto cc
	}
	dS = dR
cd:
	bM = dS
	goto as
cc:
	dS = dQ
	goto cd
bW:
	bN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dU = int32(uint32(bN)>>2) & 7
	if bN&32 == 0 {
		goto ce
	}
	if bN&64 != 0 {
		goto cf
	}
	dV = 28
cg:
	dW = b + dV
ch:
	dX = -1
	dY = Fn3378(m, dW+dU*bL, dU, dT, 46, 1)
	a = m.M
	if dY == dX {
		goto ci
	}
	dZ = dY + bL
cj:
	F = dZ
	goto bX
ce:
	iE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dW = iE
	goto ch
cf:
	dV = 20
	goto cg
ci:
	dZ = dX
	goto cj
ax:
	eG = 0
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*int32)(unsafe.Add(a, uint32(iY+88)))
	if eH == eG {
		eI = eG
		goto ck
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	eI = iZ
ck:
	if eI == 0 {
		goto cl
	}
	x = b
	I = aI
	goto u
at:
	if f == 0 {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		goto N
	}
	Fn2323(m, f)
	a = m.M
N:
	iX = Fn1675(m, l0, b, 19702160)
	a = m.M
	aI = iX
	goto ax
b0:
	if aj < a9 {
		goto cm
	}
	bO = a9
cn:
	if !(-1 < bO) {
		iG = 0
		iH = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4467(m, iH, 16906276)
		a = m.M
		f = iG
		goto m
	}
	d0 = 19697544
	if aj < aE {
		bb = d0
		goto v
	}
	if a9 <= aE {
		bb = d0
		goto v
	}
	aF = bO - aE
	ba = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ba&64 == 0 {
		goto co
	}
	if ba&32 == 0 {
		goto cp
	}
	d1 = b + 20
cq:
	d2 = d1 + aE
	if aF != 1 {
		goto cr
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	d4 = d3 & 255
	if d3 < 0 {
		goto cs
	}
	d5 = d4*24 + 19724404
ct:
	f = d5
	goto m
cm:
	bO = aj
	goto cn
v:
	f = bb
	goto m
co:
	d9 = b + 28
	ea = int32(uint32(ba)>>2) & 7
	if ba&32 != 0 {
		eb = d9
		goto cu
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = iK
cu:
	iL = Fn3316(m, ea, eb+ea*aE, aF)
	a = m.M
	bb = iL
	goto v
cp:
	iI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d1 = iI
	goto cq
cr:
	ak = Fn3297(m, aF, 127)
	a = m.M
	if ak != 0 {
		goto cv
	}
	f = 0
	goto m
cs:
	d5 = d4<<5 + 19723380
	goto ct
cv:
	d6 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if d6&32 == 0 {
		goto cw
	}
	if d6&64 != 0 {
		goto cx
	}
	d7 = 28
cy:
	d8 = ak + d7
cz:
	if aF == 0 {
		bb = ak
		goto v
	}
	base.MemoryCopy(m, d8, d2, aF)
	f = ak
	goto m
cw:
	iJ = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	d8 = iJ
	goto cz
cx:
	d7 = 20
	goto cy
b1:
	ec = 0
	iM = *(*int32)(unsafe.Add(a, uint32(G+4)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM+87))))
	if iN&16 == ec {
		bd = ec
		goto cA
	}
	iO = m.G0
	ed = 16
	aG = iO - ed
	m.G0 = aG
	ee = 4
	ef = *(*int32)(unsafe.Add(a, uint32(f+ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(G+ee)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(eg+87))))
	if iP&ed == 0 {
		goto ay
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ef+87))))
	if iQ&16 == 0 {
		goto ay
	}
	if G != f {
		goto cB
	}
	bP = 0
az:
	m.G0 = aG + 16
	bd = base.B2i32(bP == 0)
cA:
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ei {
		aH = bd
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej
	if ej != 0 {
		aH = bd
		goto L
	}
	Fn2323(m, bc)
	a = m.M
	aH = bd
	goto L
ay:
	eh = 12
	iS = *(*int32)(unsafe.Add(a, uint32(ef+eh)))
	iT = *(*int32)(unsafe.Add(a, uint32(eg+eh)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = iT
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = iS
	iU = *(*int32)(unsafe.Add(a, _consts[6]))
	iV = Fn4454(m, iU, 16831626, aG)
	a = m.M
	bP = -1
	goto az
cB:
	iR = Fn3443(m, G, f)
	a = m.M
	bP = iR
	goto az
b2:
	ep = be + a8
	eq = 0
	if eq < ep {
		goto cC
	}
	er = eq
cD:
	bR = er
	goto aw
cC:
	er = ep
	goto cD
b7:
	bS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ew = int32(uint32(bS)>>2) & 7
	if bS&32 == 0 {
		goto cE
	}
	if bS&64 != 0 {
		goto cF
	}
	ex = 28
cG:
	ey = b + ex
cH:
	ez = -1
	eA = Fn3378(m, ey+ew*bf, ew, ev, 46, eo)
	a = m.M
	if eA == ez {
		goto cI
	}
	eB = eA + bf
cJ:
	bT = eB
	goto b8
b3:
	eu = es
	goto b4
b5:
	bf = eu
	goto b6
cE:
	iW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ey = iW
	goto cH
cF:
	ex = 20
	goto cG
cI:
	eB = ez
	goto cJ
cl:
	aJ = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F < bg {
		goto cK
	}
	i0 = Fn3457(m, b)
	a = m.M
	H = i0
n:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eV {
		x = H
		I = aI
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	if eW != 0 {
		x = H
		I = aI
		goto u
	}
	Fn2323(m, b)
	a = m.M
	x = H
	I = aI
	goto u
cK:
	if F < bg {
		goto cL
	}
	bU = bg
cM:
	if !(-1 < bU) {
		i1 = 0
		i2 = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4467(m, i2, 16906276)
		a = m.M
		H = i1
		goto n
	}
	eJ = 19697544
	if F < aJ {
		bi = eJ
		goto w
	}
	if bg <= aJ {
		bi = eJ
		goto w
	}
	aK = bU - aJ
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bh&64 == 0 {
		goto cN
	}
	if bh&32 == 0 {
		goto cO
	}
	eK = b + 20
cP:
	eL = eK + aJ
	if aK != 1 {
		goto cQ
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	eN = eM & 255
	if eM < 0 {
		goto cR
	}
	eO = eN*24 + 19724404
cS:
	H = eO
	goto n
cL:
	bU = F
	goto cM
w:
	H = bi
	goto n
cN:
	eS = b + 28
	eT = int32(uint32(bh)>>2) & 7
	if bh&32 != 0 {
		eU = eS
		goto cT
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = i5
cT:
	i6 = Fn3316(m, eT, eU+eT*aJ, aK)
	a = m.M
	bi = i6
	goto w
cO:
	i3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eK = i3
	goto cP
cQ:
	al = Fn3297(m, aK, 127)
	a = m.M
	if al != 0 {
		goto cU
	}
	H = 0
	goto n
cR:
	eO = eN<<5 + 19723380
	goto cS
cU:
	eP = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if eP&32 == 0 {
		goto cV
	}
	if eP&64 != 0 {
		goto cW
	}
	eQ = 28
cX:
	eR = al + eQ
cY:
	if aK == 0 {
		bi = al
		goto w
	}
	base.MemoryCopy(m, eR, eL, aK)
	H = al
	goto n
cV:
	i4 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	eR = i4
	goto cY
cW:
	eQ = 20
	goto cX
cb:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e4 {
		j = d
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	if e5 != 0 {
		j = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	j = d
	goto a
bF:
	A = a6
	goto bG
bH:
	bV = A
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = e7
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	je = Fn899(m, e6, J, 5, 0)
	a = m.M
	k = je
	goto am
ao:
	Fn2323(m, fo)
	a = m.M
	h = 0
	goto f
I:
	jr = *(*int32)(unsafe.Add(a, uint32(fa)))
	if i == jr {
		goto cZ
	}
	h = L
	goto f
an:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto aA
	}
	Fn2323(m, k)
	a = m.M
aA:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	fj = 19674560
	jl = m.G0
	K = jl - 32
	m.G0 = K
	if A != 0 {
		goto c0
	}
	bY = 19619644
c1:
	jm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jn = Fn4796(m, jm, fh)
	a = m.M
	if jn == 0 {
		goto c2
	}
	fk = Fn1791(m, fj)
	a = m.M
	if fk != -1 {
		goto aB
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if fl == 0 {
		goto aB
	}
	jo = *(*int32)(unsafe.Add(a, uint32(fl+4)))
	if jo != 0 {
		bk = 0
		goto aC
	}
aB:
	jp = Fn4802(m, fi, A, bY, d, fk)
	a = m.M
	bk = jp
aC:
	m.G0 = K + 32
	if bk == 0 {
		h = bj
		goto f
	}
	L = bk
	goto I
bL:
	if bX != 0 {
		L = k
		goto I
	}
	goto an
J:
	jk = Fn1989(m, fc, 19702572)
	a = m.M
	bX = jk
	goto bK
c0:
	bY = A
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	jq = Fn899(m, fh, K, 5, 0)
	a = m.M
	bk = jq
	goto aC
cZ:
	js = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ju = *(*int32)(unsafe.Add(a, uint32(js+3872)))
	if jt != ju {
		h = L
		goto f
	}
	bZ = 0
	jv = Fn4804(m, l0, i, bZ)
	a = m.M
	if !(jv <= -1) {
		h = L
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		h = bZ
		goto f
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		h = bZ
		goto f
	}
	fo = L
	goto ao
bM:
	b0 = Fn1678(m, l0, h, 0)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fr {
		e = b0
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	if fs != 0 {
		e = b0
		goto K
	}
	Fn2323(m, h)
	a = m.M
	e = b0
	goto K
O:
	b6 = b5
	goto aq
bO:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if fw < 1 {
		b5 = fv
		goto O
	}
	b4 = b2 + 16
	fx = fw
c3:
	jx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jx == ft {
		goto c4
	}
	fy = fx + -1
	if fy == 0 {
		b5 = fv
		goto O
	}
	b4 = b4 + 4
	fx = fy
	goto c3
c5:
	b5 = 0
	goto O
bQ:
	fu = *(*int32)(unsafe.Add(a, uint32(b3+128)))
	if fu != 0 {
		b3 = fu
		goto bP
	}
	goto c5
c4:
	b6 = 1
	goto aq
bS:
	if e == 0 {
		s = e
		goto t
	}
	am = m.G0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jB = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	if jB == 19608144 {
		goto c6
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	if fA <= 1073741823 {
		goto c7
	}
	m.G0 = am
	ao = e
P:
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fG {
		s = ao
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fH
	if fH != 0 {
		s = ao
		goto t
	}
	Fn2323(m, e)
	a = m.M
	s = ao
	goto t
c6:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(fB) <= uint32(am) {
		b8 = b7
		goto aD
	}
	if uint32(am) < uint32(fB+-16384) {
		b8 = b7
		goto aD
	}
	jC = Fn4010(m, l0, 16786040)
	a = m.M
	if jC != 0 {
		an = 0
		goto j
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b8 = jD
aD:
	b9 = 0
	aL = Fn1681(m, l0, e, b8)
	a = m.M
	if aL == b9 {
		an = b9
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	T = Fn4048(m, l0, aL, jE)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fC {
		goto aE
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fD
	if fD != 0 {
		goto aE
	}
	Fn2323(m, aL)
	a = m.M
aE:
	if T == 0 {
		an = b9
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if jF == 19608144 {
		goto c8
	}
	m.G0 = am
	ao = T
	goto P
c7:
	*(*int32)(unsafe.Add(a, uint32(e))) = fA + 1
	m.G0 = am
	ao = e
	goto P
j:
	m.G0 = am
	ao = an
	goto P
c8:
	ca = Fn1678(m, l0, T, 0)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fE {
		an = ca
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fF
	if fF != 0 {
		an = ca
		goto j
	}
	Fn2323(m, T)
	a = m.M
	an = ca
	goto j
p:
	cj = l1 + 20
	aO = *(*int32)(unsafe.Add(a, uint32(cj)))
	j1 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ck = j1 << 1
	j2 = m.G0
	O = j2 - 32
	m.G0 = O
	if -1 < ck {
		goto c9
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aP = j3
aF:
	m.G0 = O + 32
	j8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+80)))
	cl = Fn3380(m, j9, 0)
	a = m.M
	if cl == 0 {
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cj)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka+84)))
	cm = Fn3380(m, kb, 0)
	a = m.M
	if cm == 0 {
		goto g
	}
	kc = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if kc != 0 {
		goto aG
	}
	kd = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if kd != 0 {
		goto aG
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(B+32))))
	if ke == 0 {
		goto da
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	f4 = c + 16
	kf = m.G0
	ar = kf - 48
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = f4
	f5 = ar + 12
	Fn3245(m, f5)
	a = m.M
	kg = Fn3325(m, f5, 16933272, f4)
	a = m.M
	if -1 < kg {
		goto db
	}
	Fn3249(m, ar+12)
	a = m.M
	V = 0
dc:
	m.G0 = ar + 48
	if V == 0 {
		goto g
	}
	ki = Fn2340(m, B, 19702376, c+92)
	a = m.M
	if ki < 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if f6 == 0 {
		goto dd
	}
	kj = Fn597(m, f6, V)
	a = m.M
	if kj != 0 {
		goto de
	}
dd:
	kk = m.G0
	bl = kk - 16
	m.G0 = bl
	f7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(f7+87))))
	if kl&64 != 0 {
		goto df
	}
	km = *(*int32)(unsafe.Add(a, uint32(f7+12)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = km
	kn = *(*int32)(unsafe.Add(a, _consts[6]))
	ko = Fn4454(m, kn, 17026190, bl)
	a = m.M
y:
	m.G0 = bl + 16
de:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bn == 0 {
		goto x
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ga {
		goto x
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gb
	if gb != 0 {
		goto x
	}
	Fn2323(m, bn)
	a = m.M
x:
	gc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gc {
		goto g
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gd
	if gd != 0 {
		goto g
	}
	Fn2323(m, V)
	a = m.M
g:
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto q
	}
	Fn2323(m, N)
	a = m.M
	goto q
bk:
	ch = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ch == 0 {
		goto aH
	}
	fV = 4
	jV = *(*int32)(unsafe.Add(a, uint32(ch+fV)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(jV+87))))
	if jW&fV == 0 {
		goto dg
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	if jX < 1 {
		goto aH
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	fW = c + 32
	jY = m.G0
	aq = jY - 48
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = fW
	fX = aq + 12
	Fn3245(m, fX)
	a = m.M
	jZ = Fn3325(m, fX, 17000558, fW)
	a = m.M
	if -1 < jZ {
		goto dh
	}
	Fn3249(m, aq+12)
	a = m.M
	ci = 0
di:
	m.G0 = aq + 48
	if ci != 0 {
		N = ci
		goto p
	}
	goto q
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cf == 0 {
		goto aI
	}
	fR = 4
	jQ = *(*int32)(unsafe.Add(a, uint32(cf+fR)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+87))))
	if jR&fR == 0 {
		goto dj
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if jS < 1 {
		goto aI
	}
dj:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if fS <= 1073741823 {
		goto dk
	}
	o = C
	goto c
aI:
	fT = 0
	jT = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cg = Fn3433(m, C, 46, fT, jT, 1)
	a = m.M
	if cg == -2 {
		o = fT
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < cg {
		goto dl
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		o = aN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU + 1
	o = aN
	goto c
dk:
	*(*int32)(unsafe.Add(a, uint32(C))) = fS + 1
	o = C
	goto c
dl:
	jU = Fn3456(m, aN, 0, cg)
	a = m.M
	o = jU
	goto c
aH:
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fY {
		N = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fY + 1
	N = ap
	goto p
dh:
	j0 = Fn3264(m, aq+12)
	a = m.M
	ci = j0
	goto di
c9:
	fZ = *(*int32)(unsafe.Add(a, uint32(aO+112)))
	if fZ == 0 {
		goto dm
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+68)))
	if f0 != 0 {
		j4 = Fn4947(m, aO, f0, int32(uint32(ck)>>1))
		a = m.M
		aP = j4
		goto aF
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = -1
	j5 = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = j5
	f1 = *(*int32)(unsafe.Add(a, uint32(aO+92)))
	f2 = f1 + 16
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = f2
	f3 = 8
	j6 = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = f2 + j6
	j7 = Fn990(m, ck, O+f3)
	a = m.M
	aP = j7
	goto aF
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	kp = m.G0
	as = kp - 48
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = c
	ge = as + 12
	Fn3245(m, ge)
	a = m.M
	kq = Fn3325(m, ge, 16853494, c)
	a = m.M
	if -1 < kq {
		goto dn
	}
	Fn3249(m, as+12)
	a = m.M
	at = 0
do:
	m.G0 = as + 48
	if at == 0 {
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, _consts[17]))
	gf = Fn903(m, ks, at)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gh
	if gh != 0 {
		goto aJ
	}
	Fn2323(m, at)
	a = m.M
aJ:
	if gf == 0 {
		goto g
	}
	gi = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gf
	if bo == 0 {
		goto Q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gk
	if gk != 0 {
		goto Q
	}
	Fn2323(m, bo)
	a = m.M
Q:
	kt = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = Fn4461(m, cn)
	a = m.M
	P = Fn1927(m)
	a = m.M
	if P == kt {
		goto z
	}
	aQ = Fn988(m, cl, cm, aP)
	a = m.M
	if aQ != 0 {
		goto dp
	}
	gm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gm {
		goto z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gn
	if gn != 0 {
		goto z
	}
	Fn2323(m, P)
	a = m.M
z:
	Fn4487(m, gl)
	a = m.M
dq:
	gv = l0 + 88
	kv = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(B+32))) = uint8(kw)
	gw = B + 28
	bp = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = kv
	if bp == 0 {
		goto R
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gx {
		goto R
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gy
	if gy != 0 {
		goto R
	}
	Fn2323(m, bp)
	a = m.M
R:
	goto g
db:
	kh = Fn3264(m, ar+12)
	a = m.M
	V = kh
	goto dc
df:
	bm = Fn1242(m, B, V)
	a = m.M
	if bm == 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < f8 {
		goto y
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = f9
	if f9 != 0 {
		goto y
	}
	Fn2323(m, bm)
	a = m.M
	goto y
dn:
	kr = Fn3264(m, as+12)
	a = m.M
	at = kr
	goto do
dp:
	au = Fn1511(m, cn, aQ, P, 0)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gq
	if gq != 0 {
		goto aK
	}
	Fn2323(m, P)
	a = m.M
aK:
	gr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gr {
		goto aL
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gs
	if gs != 0 {
		goto aL
	}
	Fn2323(m, aQ)
	a = m.M
aL:
	if au == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(au+20))) = aP
	Fn4451(m, cn, gl)
	a = m.M
	ku = Fn5731(m, au)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gt {
		goto aM
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gu
	if gu != 0 {
		goto aM
	}
	Fn2323(m, au)
	a = m.M
aM:
	goto dq
ai:
	Fn2323(m, g)
	a = m.M
	av = gX
	goto l
ah:
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto aN
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto aN
	}
	Fn2323(m, s)
	a = m.M
aN:
	cs = 0
	if g == cs {
		av = cs
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gU {
		av = cs
		goto l
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gV
	gW = 0
	if gV != 0 {
		av = gW
		goto l
	}
	gX = gW
	goto ai
bs:
	cq = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cq == 0 {
		goto aO
	}
	gK = 4
	kC = *(*int32)(unsafe.Add(a, uint32(cq+gK)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC+87))))
	if kD&gK == 0 {
		goto dr
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	if kE < 1 {
		goto aO
	}
dr:
	gL = *(*int32)(unsafe.Add(a, uint32(D)))
	if gL <= 1073741823 {
		goto ds
	}
	g = D
	goto d
aO:
	gM = 0
	kF = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cr = Fn3433(m, D, 46, gM, kF, 1)
	a = m.M
	if cr == -2 {
		g = gM
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < cr {
		goto dt
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gN {
		g = aS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gN + 1
	g = aS
	goto d
ds:
	*(*int32)(unsafe.Add(a, uint32(D))) = gL + 1
	g = D
	goto d
dt:
	kG = Fn3456(m, aS, 0, cr)
	a = m.M
	g = kG
	goto d
bt:
	kI = Fn2688(m, gO, g)
	a = m.M
	gP = kI
	goto bu
bo:
	aT = 0
	if aw == aT {
		aU = aT
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		aU = aT
		goto r
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		aU = aT
		goto r
	}
	Fn2323(m, aw)
	a = m.M
	aU = aT
	goto r
ae:
	kK = Fn2689(m, t, l1)
	a = m.M
	g0 = kK
	goto bn
af:
	g4 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	g5 = t + 8
	g6 = t + 20
	p = *(*int32)(unsafe.Add(a, uint32(g6)))
	v = t + 32
	if p != v {
		g7 = p
		goto du
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g5)))
	if kO < 1 {
		ct = p
		goto dv
	}
	kP = *(*int64)(unsafe.Add(a, uint32(p)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(p)+48))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(u))) = kW
	g7 = u
du:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(v))) = E
	*(*int32)(unsafe.Add(a, uint32(t+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g5))) = E
	*(*int32)(unsafe.Add(a, uint32(g6))) = v
	ct = g7
dv:
	if g4 < 1 {
		goto dw
	}
	cu = ct
	br = g4
dx:
	aV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if aV == 0 {
		ax = br
		goto A
	}
	if aV == 19635428 {
		ax = br
		goto A
	}
	cv = br + -1
	g8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g8 {
		ax = cv
		goto A
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g9
	if g9 != 0 {
		ax = cv
		goto A
	}
	Fn2323(m, aV)
	a = m.M
	ax = cv
A:
	if 0 < ax {
		cu = cu + 8
		br = ax
		goto dx
	}
dw:
	if p == v {
		goto dy
	}
	Fn2582(m, ct)
	a = m.M
dy:
	goto bq
}
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aM, d5, e, aN, d6, aO, cz, cA, cB, bB, aP, P, Q, cC, Z, bC int32
	var bD, d7, d8, d9, ea, cD, aQ, cE, cF, cG, cH, c, aa, u, b, v int32
	var A, x, ab, g, eb, d, cI, ec, y, ed, ee, B, aR, bE, ac, bF int32
	var bG, bH, ef, cJ, eg, cK, ad, aS, ae, af, bI, cL, bJ, ag, cM, k int32
	var cN, eh, aT, bK, C, aU, bL, ah, bM, bN, cO, bO, aV, cP, cQ, ai int32
	var aW, R, S, bP, ei, cR, aj, cS, cT, ej, aX, cU, cV, D, aY, bQ int32
	var ak, bR, bS, cW, bT, cX, cY, al, aZ, T, U, bU, ek, cZ, am, c0 int32
	var c1, c2, el, a0, c3, c4, bV, bW, l, q, r, n, c5, em, c6, a1 int32
	var bX, E, a2, bY, a3, bZ, b0, c7, b1, b2, c8, an, a4, ao, a5, b3 int32
	var en, c9, a6, da, b4, F, a7, b5, a8, b6, db, dc, b7, dd, ap, a9 int32
	var aq, ba, b8, eo, de, bb, df, V, dg, ar, dh, di, dj, dk, ep, o int32
	var s, t, b9, G, bc, ca, as, cb, cc, cd, eq, dl, er, dm, at, bd int32
	var au, av, aw, ce, be, dn, cf, H, bf, cg, ax, ch, ci, cj, es, do int32
	var ay, bg, az, aA, aB, ck, bh, dp, W, dq, aC, cl, dr, ds, dt, et int32
	var du, dv, dw, dx, I, bi, cm, aD, cn, co, cp, eu, dy, aE, bj, aF int32
	var aG, cq, dz, cr, aH, dA, bk, bl, X, dB, bm, dC, dD, dE, ev, dF int32
	var dG, dH, f, h, i, J, aI, z, ew, bn, cs, dI, ct, dJ, ex, ey int32
	var dK, ez, eA, eB, eC, Y, cu, eD, eE, cv, eF, eG, dL, bo, aJ, bp int32
	var j, bq, br, bs, aK, bt, eH, eI, eJ, dM, cw, eK, K, bu, dN, dO int32
	var bv, dP, dQ, cx, p, cy, dR, dS, eL, dT, eM, eN, dU, dV, dW, dX int32
	var eO, bw, L, bx, dY, by, dZ, d0, d1, d2, w, aL, bz, d3, d4, N int32
	var O int32
	var bA int64
	aM = 0
	d5 = m.G0
	e = d5 - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	aN = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if l3 == aM {
		aO = aM
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = d6
N:
	if l1 < 2 {
		P = l0
		Q = aO
		goto h
	}
	if aO != 0 {
		P = l0
		Q = aO
		goto h
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if cz != 65279 {
		goto O
	}
	cA = -1
P:
	cB = l0 + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cB
	bB = cB
	aP = cA
Q:
	if l3 == 0 {
		P = bB
		Q = aP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	P = bB
	Q = aP
h:
	if P != aN {
		goto R
	}
	cC = 19697544
	if l4 == 0 {
		N = cC
		O = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	N = cC
	O = e
d:
	m.G0 = O + 64
	return N
O:
	if cz != 65534 {
		bB = l0
		aP = 0
		goto Q
	}
	cA = 1
	goto P
R:
	Z = e + 16
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(Z))) = bA
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 127
	bC = aN - P
	bD = base.I32_div_s(bC+1, int32(2))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bD
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(d7) < 127 {
		goto S
	}
	if uint32(bC+2) < 3 {
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if d8-d9 < bD {
		goto p
	}
i:
	cG = base.B2i32(Q < 1)
	if Q < 1 {
		goto T
	}
	cH = 16913589
U:
	c = P
	aa = l2
	u = l4
	b = e
	v = Q
	A = aN
	x = cG
	ab = cH
	g = cG ^ 1
q:
	if A-c < 2 {
		bn = c
		cs = A
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch eb + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	k = A + -1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = cN + eh<<2
	if v < 1 {
		goto X
	}
	bK = 0
	if uint32(k) <= uint32(c) {
		l = c
		q = aT
		r = bK
		goto b
	}
	C = c
	aU = aT
Y:
	if C&3 == 0 {
		goto Z
	}
	R = C
	S = aU
aa:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(R+g))))
	cR = bP<<8 | ei
	aj = R + 2
	if bP&248 == 216 {
		goto ab
	}
	aX = aj
	cU = cR
ac:
	*(*int32)(unsafe.Add(a, uint32(S))) = cU
	cV = S + 4
	if uint32(aX) < uint32(k) {
		C = aX
		aU = cV
		goto Y
	}
	l = aX
	q = cV
	r = bK
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	J = l
	aI = (q - cN) >> 2
	z = r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	switch z {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	default:
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ez) < uint32(z) {
		goto ah
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < eA-aI {
		Y = aI
		goto ai
	}
ah:
	eB = Fn3247(m, b+16, 1, z)
	a = m.M
	if eB < 0 {
		L = b
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Y = eC
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch eD + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu+Y<<2))) = z
	cv = Y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv + 1
	eF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = J
	A = eF
	goto q
e:
	aL = 0
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz == aL {
		N = aL
		O = w
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d3 {
		N = aL
		O = w
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = d4
	if d4 != 0 {
		N = aL
		O = w
		goto d
	}
	Fn2323(m, bz)
	a = m.M
	N = aL
	O = w
	goto d
p:
	ea = Fn3247(m, e+16, bD, 127)
	a = m.M
	if ea != -1 {
		goto i
	}
	cD = e + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if aQ == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cF
	if cF != 0 {
		goto j
	}
	Fn2323(m, aQ)
	a = m.M
j:
	w = e
	goto e
S:
	if uint32(bC+2) < 3 {
		goto i
	}
	goto p
T:
	cH = 16905265
	goto U
t:
	bx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dY = L + 16
	by = *(*int32)(unsafe.Add(a, uint32(dY)))
	if by == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dZ {
		goto k
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = d0
	if d0 != 0 {
		goto k
	}
	Fn2323(m, by)
	a = m.M
k:
	if bx == 0 {
		w = L
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d1 {
		w = L
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2
	if d2 != 0 {
		w = L
		goto e
	}
	Fn2323(m, bx)
	a = m.M
	w = L
	goto e
v:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bu == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dO
	if dO != 0 {
		goto l
	}
	Fn2323(m, bu)
	a = m.M
l:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if bv == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dQ
	if dQ != 0 {
		goto m
	}
	Fn2323(m, bv)
	a = m.M
m:
	cx = K + 16
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(K+36)))
	if cy != 0 {
		goto al
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto n
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto n
	}
	Fn2323(m, p)
	a = m.M
n:
	eL = Fn3290(m)
	a = m.M
	bw = eL
o:
	N = bw
	O = K
	goto d
w:
	eK = *(*int32)(unsafe.Add(a, uint32(cw)+60))
	*(*int32)(unsafe.Add(a, uint32(u))) = dM - eK
	K = cw
	goto v
x:
	if u == 0 {
		K = b
		goto v
	}
	dM = bn
	cw = b
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = bo
	eH = Fn3347(m, aJ, j+4, aK, br, j+60, j+8, j+56, j+52, j, j+12, j+16)
	a = m.M
	if eH != 0 {
		L = j
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = eI
	aa = aJ
	u = bp
	b = j
	v = bq
	A = eJ
	x = bs
	ab = aK
	g = bt
	goto q
af:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dL = J - eG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL + -2
	bo = dL
	aJ = aa
	bp = u
	j = b
	bq = v
	br = 16880792
	bs = x
	aK = ab
	bt = g
	goto f
ag:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dK = J - ey
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK + -4
	bo = dK + -2
	aJ = aa
	bp = u
	j = b
	bq = v
	br = 16891045
	bs = x
	aK = ab
	bt = g
	goto f
ae:
	ct = J + -2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	if u != 0 {
		dM = ct
		cw = b
		goto w
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct - dJ
	ex = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = ex - dJ
	aJ = aa
	bp = u
	j = b
	bq = v
	br = 16939387
	bs = x
	aK = ab
	bt = g
	goto f
r:
	if u != 0 {
		goto x
	}
	if bn == cs {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn - dI
	bo = cs - dI
	aJ = aa
	bp = u
	j = b
	bq = v
	br = 16939410
	bs = x
	aK = ab
	bt = g
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	J = f
	aI = h - cI
	z = i
	goto s
y:
	f = dG
	h = dH
	i = 0
	goto a
z:
	if dC&220 == 216 {
		goto am
	}
	f = X
	h = bm
	i = 2
	goto a
g:
	f = bk
	h = bl
	i = 0
	goto a
an:
	if uint32(d) <= uint32(c) {
		bk = c
		bl = y
		goto g
	}
	I = c
	bi = y
ao:
	if I&3 == 0 {
		goto ap
	}
	aF = I
	aG = bi
aq:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aF+g))))
	cr = cq<<8 | dz
	aH = aF + 2
	if cq&248 == 216 {
		X = aH
		dB = aF
		bm = aG
		dC = cq
		dD = cr
		goto z
	}
	if 127 < uint32(cr) {
		f = aH
		h = aG
		i = cr
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(dz)
	dA = aG + 1
	if uint32(aH) < uint32(d) {
		I = aH
		bi = dA
		goto ao
	}
	bk = aH
	bl = dA
	goto g
ar:
	if v < 1 {
		goto as
	}
	b9 = 0
	if uint32(d) <= uint32(c) {
		f = c
		h = y
		i = b9
		goto a
	}
	G = c
	bc = y
at:
	if G&3 == 0 {
		goto au
	}
	au = G
	av = bc
av:
	aw = au + 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(au+g))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if be&248 == 216 {
		W = aw
		dq = au
		aC = av
		cl = be
		dr = ce
		goto A
	}
	if be != 0 {
		du = aw
		dv = av
		dw = be
		dx = ce
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ce)
	dn = av + 1
	if uint32(d) <= uint32(aw) {
		f = aw
		h = dn
		i = b9
		goto a
	}
	G = aw
	bc = dn
	goto at
W:
	n = A + -1
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	em = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c6 = 1
	a1 = c5 + em<<(uint(c6)%32)
	if v < c6 {
		goto aw
	}
	bX = 0
	if uint32(n) <= uint32(c) {
		o = c
		s = a1
		t = bX
		goto c
	}
	E = c
	a2 = a1
ax:
	if E&3 == 0 {
		goto ay
	}
	ao = E
	a5 = a2
az:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ao+g))))
	c9 = b3<<8 | en
	a6 = ao + 2
	if b3&248 == 216 {
		V = a6
		dg = ao
		ar = a5
		dh = b3
		di = c9
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(c9)
	da = a5 + 2
	if uint32(a6) < uint32(n) {
		E = a6
		a2 = da
		goto ax
	}
	o = a6
	s = da
	t = bX
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	J = o
	aI = (s - c5) >> 1
	z = t
	goto s
V:
	d = A + -1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = cI + ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+16))))
	if ee&64 == 0 {
		goto ar
	}
	if v < 1 {
		goto an
	}
	if uint32(d) <= uint32(c) {
		bk = c
		bl = y
		goto g
	}
	B = c
	aR = y
aA:
	if B&3 == 0 {
		goto aB
	}
	ae = B
	af = aR
aC:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g))))
	bJ = bI<<8 | cL
	ag = ae + 2
	if bI&248 == 216 {
		X = ag
		dB = ae
		bm = af
		dC = bI
		dD = bJ
		goto z
	}
	if 127 < uint32(bJ) {
		f = ag
		h = af
		i = bJ
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cL)
	cM = af + 1
	if uint32(ag) < uint32(d) {
		B = ag
		aR = cM
		goto aA
	}
	bk = ag
	bl = cM
	goto g
aB:
	if uint32(B+4) <= uint32(d) {
		goto aD
	}
	ad = B
	aS = aR
D:
	if uint32(d) <= uint32(ad) {
		dG = ad
		dH = aS
		goto y
	}
	ae = ad
	af = aS
	goto aC
aD:
	bE = B
	ac = aR
	bF = B
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG&-2130738945 != 0 {
		goto aF
	}
	bH = bE + 4
	ef = int32(uint32(bG) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ac+1))) = uint8(ef)
	cJ = 8
	eg = int32(uint32(bG) >> (uint(cJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(eg)
	cK = ac + 2
	if uint32(bE+cJ) <= uint32(d) {
		bE = bH
		ac = cK
		bF = bH
		goto aE
	}
	ad = bH
	aS = cK
	goto D
aF:
	ad = bF
	aS = ac
	goto D
X:
	if uint32(k) <= uint32(c) {
		bV = c
		bW = aT
		goto E
	}
	D = c
	aY = aT
aG:
	if D&3 == 0 {
		goto aH
	}
	T = D
	U = aY
aI:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	cZ = bU<<8 | ek
	am = T + 2
	if bU&248 == 216 {
		goto aJ
	}
	a0 = am
	c3 = cZ
aK:
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	c4 = U + 4
	if uint32(a0) < uint32(k) {
		D = a0
		aY = c4
		goto aG
	}
	bV = a0
	bW = c4
E:
	l = bV
	q = bW
	r = 0
	goto b
Z:
	if uint32(C+4) <= uint32(k) {
		goto aL
	}
	ai = C
	aW = aU
F:
	if uint32(ai) < uint32(k) {
		R = ai
		S = aW
		goto aa
	}
	l = ai
	q = aW
	r = bK
	goto b
aL:
	bL = C
	ah = aU
	bM = C
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN&8388736 != 0 {
		goto aN
	}
	cO = 4
	bO = bL + cO
	aV = 8
	cP = int32(uint32(bN)>>(uint(aV)%32))&16711935 | bN<<(uint(aV)%32)&2130738944
	*(*int32)(unsafe.Add(a, uint32(ah+cO))) = int32(uint32(cP) >> 16)
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP & 32767
	cQ = ah + aV
	if uint32(bL+aV) <= uint32(k) {
		bL = bO
		ah = cQ
		bM = bO
		goto aM
	}
	ai = bO
	aW = cQ
	goto F
aN:
	ai = bM
	aW = ah
	goto F
ab:
	if bP&220 != 216 {
		l = aj
		q = S
		r = 2
		goto b
	}
	if !(uint32(aj) < uint32(k)) {
		l = aj
		q = S
		r = 1
		goto b
	}
	cS = R + 4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	if cT&252 != 220 {
		l = cS
		q = S
		r = 3
		goto b
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aj+g))))
	aX = cS
	cU = cR<<10&1047552 | (cT<<8&768 | ej) + 65536
	goto ac
aH:
	if uint32(D+4) <= uint32(k) {
		goto aO
	}
	al = D
	aZ = aY
G:
	if uint32(al) < uint32(k) {
		T = al
		U = aZ
		goto aI
	}
	bV = al
	bW = aZ
	goto E
aO:
	bQ = D
	ak = aY
	bR = D
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS&-2147450880 == 0 {
		goto aQ
	}
	al = bR
	aZ = ak
	goto G
aR:
	al = bT
	aZ = cY
	goto G
aQ:
	cW = 4
	bT = bQ + cW
	*(*int32)(unsafe.Add(a, uint32(ak+cW))) = int32(uint32(bS) >> 16)
	*(*int32)(unsafe.Add(a, uint32(ak))) = bS & 32767
	cX = 8
	cY = ak + cX
	if uint32(bQ+cX) <= uint32(k) {
		bQ = bT
		ak = cY
		bR = bT
		goto aP
	}
	goto aR
aJ:
	if bU&220 != 216 {
		l = am
		q = U
		r = 2
		goto b
	}
	if !(uint32(am) < uint32(k)) {
		l = am
		q = U
		r = 1
		goto b
	}
	c0 = T + 4
	c1 = 3
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+c1))))
	if c2&252 != 220 {
		l = c0
		q = U
		r = c1
		goto b
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(am+g))))
	a0 = c0
	c3 = cZ<<10&1047552 | (c2<<8&768 | el) + 65536
	goto aK
C:
	if dh&220 == 216 {
		goto aS
	}
	o = V
	s = ar
	t = 2
	goto c
aw:
	b4 = 0
	if uint32(n) <= uint32(c) {
		o = c
		s = a1
		t = b4
		goto c
	}
	F = c
	a7 = a1
aT:
	if F&3 == 0 {
		goto aU
	}
	aq = F
	ba = a7
aV:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aq+g))))
	de = b8<<8 | eo
	bb = aq + 2
	if b8&248 == 216 {
		V = bb
		dg = aq
		ar = ba
		dh = b8
		di = de
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(de)
	df = ba + 2
	if uint32(bb) < uint32(n) {
		F = bb
		a7 = df
		goto aT
	}
	o = bb
	s = df
	t = b4
	goto c
ay:
	if uint32(E+4) <= uint32(n) {
		goto aW
	}
	an = E
	a4 = a2
H:
	if uint32(an) < uint32(n) {
		ao = an
		a5 = a4
		goto az
	}
	o = an
	s = a4
	t = bX
	goto c
aW:
	bY = E
	a3 = a2
	bZ = E
aX:
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0&8388736 != 0 {
		goto aY
	}
	c7 = 4
	b1 = bY + c7
	b2 = 8
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(uint32(b0)>>(uint(b2)%32))&16711935 | b0<<(uint(b2)%32)&2130738944
	c8 = a3 + c7
	if uint32(bY+b2) <= uint32(n) {
		bY = b1
		a3 = c8
		bZ = b1
		goto aX
	}
	an = b1
	a4 = c8
	goto H
aY:
	an = bZ
	a4 = a3
	goto H
aU:
	if uint32(F+4) <= uint32(n) {
		goto aZ
	}
	ap = F
	a9 = a7
I:
	if uint32(ap) < uint32(n) {
		aq = ap
		ba = a9
		goto aV
	}
	o = ap
	s = a9
	t = b4
	goto c
aZ:
	b5 = F
	a8 = a7
	b6 = F
a0:
	db = *(*int32)(unsafe.Add(a, uint32(b6)))
	if db&-2147450880 == 0 {
		goto a1
	}
	ap = b6
	a9 = a8
	goto I
a2:
	ap = b7
	a9 = dd
	goto I
a1:
	dc = 4
	b7 = b5 + dc
	*(*int32)(unsafe.Add(a, uint32(a8))) = db
	dd = a8 + dc
	if uint32(b5+8) <= uint32(n) {
		b5 = b7
		a8 = dd
		b6 = b7
		goto a0
	}
	goto a2
aS:
	if !(uint32(V) < uint32(n)) {
		o = V
		s = ar
		t = 1
		goto c
	}
	dj = dg + 4
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(V+x))))
	if dk&252 != 220 {
		o = dj
		s = ar
		t = 3
		goto c
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(V+g))))
	o = dj
	s = ar
	t = di<<10&1047552 | (dk<<8&768 | ep) + 65536
	goto c
B:
	f = du
	h = dv
	i = dw<<8 | dx&255
	goto a
A:
	if cl&220 == 216 {
		goto a3
	}
	f = W
	h = aC
	i = 2
	goto a
as:
	cf = 0
	if uint32(d) <= uint32(c) {
		f = c
		h = y
		i = cf
		goto a
	}
	H = c
	bf = y
a4:
	if H&3 == 0 {
		goto a5
	}
	az = H
	aA = bf
a6:
	aB = az + 2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(az+g))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	if bh&248 == 216 {
		W = aB
		dq = az
		aC = aA
		cl = bh
		dr = ck
		goto A
	}
	if bh != 0 {
		du = aB
		dv = aA
		dw = bh
		dx = ck
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ck)
	dp = aA + 1
	if uint32(d) <= uint32(aB) {
		f = aB
		h = dp
		i = cf
		goto a
	}
	H = aB
	bf = dp
	goto a4
au:
	if uint32(G+4) <= uint32(d) {
		goto a7
	}
	at = G
	bd = bc
J:
	if uint32(at) < uint32(d) {
		au = at
		av = bd
		goto av
	}
	f = at
	h = bd
	i = b9
	goto a
a7:
	ca = G
	as = bc
	cb = G
a8:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc&16711935 != 0 {
		goto a9
	}
	cd = ca + 4
	eq = int32(uint32(cc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(as+1))) = uint8(eq)
	dl = 8
	er = int32(uint32(cc) >> (uint(dl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(er)
	dm = as + 2
	if uint32(ca+dl) <= uint32(d) {
		ca = cd
		as = dm
		cb = cd
		goto a8
	}
	at = cd
	bd = dm
	goto J
a9:
	at = cb
	bd = as
	goto J
a5:
	if uint32(H+4) <= uint32(d) {
		goto ba
	}
	ay = H
	bg = bf
K:
	if uint32(ay) < uint32(d) {
		az = ay
		aA = bg
		goto a6
	}
	f = ay
	h = bg
	i = cf
	goto a
ba:
	cg = H
	ax = bf
	ch = H
bb:
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci&-16711936 == 0 {
		goto bc
	}
	ay = ch
	bg = ax
	goto K
bd:
	ay = cj
	bg = do
	goto K
bc:
	cj = cg + 4
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ci)
	es = int32(uint32(ci) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ax+1))) = uint8(es)
	do = ax + 2
	if uint32(cg+8) <= uint32(d) {
		cg = cj
		ax = do
		ch = cj
		goto bb
	}
	goto bd
a3:
	if !(uint32(W) < uint32(d)) {
		f = W
		h = aC
		i = 1
		goto a
	}
	ds = dq + 4
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(W+x))))
	if dt&252 != 220 {
		f = ds
		h = aC
		i = 3
		goto a
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(W+g))))
	f = ds
	h = aC
	i = dr&255<<10 | cl<<18&786432 | (dt<<8&768 | et) + 65536
	goto a
ap:
	if uint32(I+4) <= uint32(d) {
		goto be
	}
	aE = I
	bj = bi
L:
	if uint32(d) <= uint32(aE) {
		dG = aE
		dH = bj
		goto y
	}
	aF = aE
	aG = bj
	goto aq
be:
	cm = I
	aD = bi
	cn = I
bf:
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co&-8323200 == 0 {
		goto bg
	}
	aE = cn
	bj = aD
	goto L
bh:
	aE = cp
	bj = dy
	goto L
bg:
	cp = cm + 4
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(co)
	eu = int32(uint32(co) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(eu)
	dy = aD + 2
	if uint32(cm+8) <= uint32(d) {
		cm = cp
		aD = dy
		cn = cp
		goto bf
	}
	goto bh
am:
	if !(uint32(X) < uint32(d)) {
		f = X
		h = bm
		i = 1
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(X+x))))
	if dE&252 == 220 {
		goto bi
	}
	dF = 3
bj:
	f = dB + 4
	h = bm
	i = dF
	goto a
bi:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(X+g))))
	dF = dD<<10&1047552 | (dE<<8&768 | ev) + 65536
	goto bj
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = J
	cs = ew
	goto r
ak:
	*(*uint16)(unsafe.Add(a, uint32(cu+Y<<1))) = uint16(z)
	cv = Y
	goto u
aj:
	*(*uint8)(unsafe.Add(a, uint32(cu+Y))) = uint8(z)
	eE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cv = eE
	goto u
al:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = dT
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(K+49))))
	if eM != dT {
		bw = p
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if eN != cy {
		goto bk
	}
	dX = p
bl:
	eO = Fn3295(m, dX)
	a = m.M
	bw = eO
	goto o
bk:
	dU = Fn3296(m, p, cy)
	a = m.M
	if dU != 0 {
		dX = dU
		goto bl
	}
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto M
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto M
	}
	Fn2323(m, p)
	a = m.M
M:
	bw = 0
	goto o
}
func Fn3473(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, bz, dh, jh, bq, bA, bB, bC, n, o, bD, bE, bF, di, p, ji int32
	var jj, jk, j, dj, dk, dl, dm, jl, jm, dn, jn, do, dp, q, r, s int32
	var t, jo, jp, dq, dr, ds, ah, a6, bG, dt, du, dv, dw, U, dx, bH int32
	var dy, dz, dA, bI, a7, br, bs, bt, ai, jq, jr, js, k, jt, dB, dC int32
	var ju, jv, bJ, jw, jx, jy, jz, b, dD, bK, dE, jA, l, dF, jB, bL int32
	var aj, O, X, dG, jC, dH, dI, v, P, ak, Y, dJ, jD, dK, dL, jE int32
	var dM, jF, dN, dO, jG, bM, dP, a8, dQ, dR, al, am, jH, dS, jI, dT int32
	var jJ, jK, dU, bN, bO, an, dV, dW, bP, bQ, dX, jL, dY, dZ, d0, d1 int32
	var d2, w, x, jM, d3, jN, d4, jO, d5, jP, d6, jQ, jR, jS, jT, d7 int32
	var d8, jU, d9, ea, jV, bR, eb, a9, ec, ed, ao, ap, jW, ee, jX, jY int32
	var jZ, ef, bS, bT, aq, eg, eh, bU, bV, ei, j0, ej, ek, el, em, en int32
	var y, z, j1, eo, j2, ep, j3, j4, j5, j6, j7, j8, eq, er, j9, es int32
	var et, ka, eu, ev, ew, ba, ex, ey, ar, as, kb, ez, kc, eA, kd, ke int32
	var eB, bW, eC, bX, bY, bZ, kf, eD, eE, kg, eF, eG, kh, eH, eI, eJ int32
	var bb, eK, eL, at, au, ki, eM, kj, eN, kk, kl, eO, b0, eP, b1, b2 int32
	var b3, km, eQ, eR, kn, eS, eT, ko, eU, eV, eW, bc, eX, eY, av, aw int32
	var kp, eZ, kq, kr, ks, e0, b4, e1, b5, b6, b7, kt, e2, e3, ku, e4 int32
	var e5, kv, e6, e7, e8, bd, e9, fa, ax, ay, kw, fb, kx, fc, ky, kz int32
	var fd, b8, fe, b9, ca, cb, kA, ff, kB, kC, cc, az, Q, Z, fg, kD int32
	var fh, fi, A, R, aA, aa, fj, kE, fk, fl, kF, fm, kG, fn, fo, kH int32
	var cd, fp, be, fq, fr, aB, aC, kI, fs, kJ, ft, kK, kL, fu, ce, cf int32
	var aD, fv, fw, cg, ch, fx, kM, fy, fz, fA, fB, fC, B, C, kN, fD int32
	var kO, fE, kP, fF, kQ, fG, kR, kS, kT, kU, fH, fI, kV, fJ, fK, kW int32
	var ci, fL, bf, fM, fN, aE, aF, kX, fO, kY, kZ, k0, fP, cj, ck, aG int32
	var fQ, fR, cl, cm, fS, k1, fT, fU, fV, fW, fX, D, E, k2, fY, k3 int32
	var fZ, k4, k5, k6, k7, k8, k9, f0, f1, la, f2, f3, lb, f4, f5, f6 int32
	var bg, f7, f8, aH, aI, lc, f9, ld, ga, le, lf, gb, cn, gc, co, cp int32
	var cq, lg, gd, ge, lh, gf, gg, li, gh, gi, gj, bh, gk, gl, aJ, aK int32
	var lj, gm, lk, gn, ll, lm, gp, cr, gq, cs, ct, cu, ln, gr, gs, lo int32
	var gt, gu, lp, gv, gw, gx, bi, gy, gz, aL, aM, lq, gA, lr, ls, lt int32
	var gB, cv, gC, cw, cx, cy, lu, gD, gE, lv, gF, gG, lw, gH, gI, gJ int32
	var bj, gK, gL, aN, aO, lx, gM, ly, gN, lz, lA, gO, cz, gP, cA, cB int32
	var cC, lB, gQ, lC, cD, aP, S, ab, gR, lD, gS, gT, F, T, aQ, ac int32
	var gU, lE, gV, gW, lF, gX, lG, gY, gZ, lH, cE, g0, bk, g1, g2, aR int32
	var aS, lI, g3, lJ, g4, lK, lL, g5, cF, cG, aT, g6, g7, cH, cI, g8 int32
	var lM, g9, ha, hb, hc, hd, G, H, lN, he, lO, hf, lP, hg, lQ, hh int32
	var lR, lS, lT, lU, hi, hj, lV, hk, hl, lW, cJ, hm, bl, hn, ho, aU int32
	var aV, lX, hp, lY, lZ, l1, hq, cK, cL, aW, hr, hs, cM, cN, ht, l2 int32
	var hu, hv, hw, hx, hy, I, J, l3, hz, l4, hA, l5, l6, l7, l8, l9 int32
	var ma, hB, hC, mb, hD, hE, mc, hF, hG, hH, bm, hI, hJ, aX, aY, md int32
	var hK, me, hL, mf, mg, hM, cO, hN, cP, cQ, cR, mh, hO, hP, mi, hQ int32
	var hR, mj, hS, hT, hU, bn, hV, hW, aZ, a0, mk, hX, ml, hY, mm, mn int32
	var hZ, cS, h0, cT, cU, cV, mo, h1, h2, mp, h3, h4, mq, h5, h6, h7 int32
	var bo, h8, h9, a1, a2, mr, ia, ms, mt, mu, ib, cW, ic, cX, cY, cZ int32
	var mv, id, ie, mw, ig, ih, mx, ii, ij, ik, bp, il, im, a3, a4, my int32
	var in, mz, io, mA, mB, ip, c0, iq, c1, c2, c3, mC, ir, is, K, ad int32
	var c4, a5, it, mD, bu, iu, iv, iw, c5, c6, c7, e, mE, mF, mG, h int32
	var mH, mI, mJ, mK, mL, mM, mN, ix, mO, mP, mQ, mR, mS, iy, mT, mU int32
	var mV, mW, mX, iz, mY, mZ, m0, m1, m2, m3, m4, m5, c8, m6, iA, m7 int32
	var m8, m9, na, nb, nc, nd, ne, nf, ae, ng, iB, nh, ni, nj, nk, nl int32
	var nm, nn, iC, no, np, nq, nr, ns, L, iD, iE, iF, nt, bv, iG, iH int32
	var c9, da, db, f, nu, nv, nw, i, nx, iI, iJ, ny, nz, nA, nB, iK int32
	var nC, nD, nE, iL, iM, nF, nG, nH, iN, bw, iO, nI, iP, dc, nJ, nK int32
	var nL, nM, iQ, V, nN, af, nO, iR, iS, nP, iT, nQ, iU, nR, nS, nT int32
	var nU, N, iV, iW, iX, nV, bx, iY, iZ, dd, de, df, d, nW, nX, nY int32
	var g, i0, nZ, n0, n1, n2, i1, n3, i2, i3, n4, n5, i4, i5, by, i6 int32
	var n6, dg, n7, n8, n9, i7, i8, W, i9, oa, ja, jb, ag, ob, jc, jd int32
	var oc, od, oe, of, og, oh, u, je, jf, jg int32
	_, _, _, _, _, _, _ = jE, kF, lF, mM, mW, m2, nc
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bz&32 == 0 {
		goto I
	}
	if bz&64 != 0 {
		goto J
	}
	dh = 28
K:
	bq = l0 + dh
L:
	if 1 <= c {
		goto M
	}
	bA = 0
	ds = bA
	ah = 127
	a6 = bA
	bG = bA
N:
	dt = ds & 1
	if dt != 0 {
		goto O
	}
	du = 0
P:
	if a6 != 0 {
		goto Q
	}
	dv = 0
R:
	dw = bG + dv
	U = dw + 2
	if U != 0 {
		goto S
	}
	b = 19697544
f:
	if b == 0 {
		jg = 0
		goto T
	}
	dD = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bK&32 == dD {
		goto U
	}
	if bK&64 != 0 {
		goto V
	}
	dE = 28
W:
	l = b + dE
X:
	dF = int32(uint32(bK)>>2) & 7
	if base.B2i32(a6 == dD)&base.B2i32(bG == c) == 0 {
		goto Y
	}
	switch dF + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 39
	cD = 1
	aP = 0
	if c == aP {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = S & 32
	if ab == 0 {
		goto ab
	}
	if S&64 != 0 {
		goto ac
	}
	gR = 28
ad:
	gS = l0 + gR
ae:
	gT = 7
	F = int32(uint32(S)>>2) & gT
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = int32(uint32(T)>>2) & gT
	ac = T & 32
	if ac == 0 {
		goto af
	}
	if T&64 != 0 {
		goto ag
	}
	gU = 28
ah:
	gV = b + gU
ai:
	if F != aQ {
		goto aj
	}
	gW = F * c
	if gW == 0 {
		goto k
	}
	base.MemoryCopy(m, gV+F*cD, gS+F*aP, gW)
k:
	*(*int32)(unsafe.Add(a, uint32(l+c<<2+4))) = 39
i:
	jg = b
T:
	return jg
I:
	jh = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bq = jh
	goto L
J:
	dh = 20
	goto K
M:
	bB = 0
	bC = bq
	n = 127
	o = bB
	bD = bB
	bE = bq
	bF = bq
	di = c
	p = bB
ak:
	switch int32(uint32(bz)>>2)&7 + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = jk
l:
	dj = 2
	switch j + -9 {
	case 0, 1, 4:
		q = dj
		r = n
		s = o
		t = p
		goto d
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto an
	case 25:
		goto ao
	case 30:
		goto ap
	default:
	}
	if j == 92 {
		q = dj
		r = n
		s = o
		t = p
		goto d
	}
an:
	if 32 <= uint32(j) {
		goto aq
	}
	q = 4
	r = n
	s = o
	t = p
d:
	if bD <= q^2147483647 {
		goto ar
	}
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, jp, 16836040)
	a = m.M
	return jo
as:
	ds = base.B2i32(t != 0)
	ah = r
	a6 = s
	bG = dq
	goto N
am:
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	j = jj
	goto l
al:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	j = ji
	goto l
aq:
	if j != 127 {
		goto at
	}
	q = 4
	r = n
	s = o
	t = p
	goto d
ao:
	dl = 1
	q = dl
	r = n
	s = o
	t = p + dl
	goto d
ap:
	dk = 1
	q = dk
	r = n
	s = o + dk
	t = p
	goto d
at:
	dm = 1
	if uint32(j) < 127 {
		q = dm
		r = n
		s = o
		t = p
		goto d
	}
	if 1114111 < uint32(j) {
		dn = 0
		goto au
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&67108862)+uint32(_consts[22]))))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl<<8|j&127<<1)+uint32(_consts[23]))))
	dn = jm
au:
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<4)+uint32(_consts[24]))))
	if int32(uint32(jn)>>10)&1 == 0 {
		goto av
	}
	if uint32(n) < uint32(j) {
		goto aw
	}
	do = n
ax:
	q = dm
	r = do
	s = o
	t = p
	goto d
av:
	if 256 <= uint32(j) {
		goto ay
	}
	q = 4
	r = n
	s = o
	t = p
	goto d
aw:
	do = j
	goto ax
ay:
	if uint32(j) < 65536 {
		goto az
	}
	dp = 10
aA:
	q = dp
	r = n
	s = o
	t = p
	goto d
az:
	dp = 6
	goto aA
ar:
	dq = q + bD
	dr = di + -1
	if dr != 0 {
		bC = bC + 4
		n = r
		o = s
		bD = dq
		bE = bE + 1
		bF = bF + 2
		di = dr
		p = t
		goto ak
	}
	goto as
O:
	du = a6
	goto P
Q:
	dv = du
	goto R
S:
	if 128 <= uint32(ah) {
		goto aB
	}
	dx = 1
	a7 = 20
	br = dx
	bs = 0
	bt = 64
	ai = dx
j:
	if -1 < U {
		goto aC
	}
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jr, 16782917)
	a = m.M
	b = jq
	goto f
aD:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jz, 16782867)
	a = m.M
	b = jy
	goto f
aB:
	bH = 28
	if !(256 <= uint32(ah)) {
		dy = 1
		dz = 0
		a7 = bH
		br = dy
		bs = dz
		bt = dz
		ai = dy
		goto j
	}
	if !(65536 <= uint32(ah)) {
		dA = 0
		a7 = bH
		br = dA
		bs = 1
		bt = dA
		ai = 2
		goto j
	}
	if 1114112 <= uint32(ah) {
		goto aD
	}
	bI = 0
	a7 = bH
	br = bI
	bs = bI
	bt = bI
	ai = 4
	goto j
aC:
	if !(uint32(U) < uint32(int32(uint32(a7^2147483647)>>(uint(base.I32_ctz(ai))%32)))) {
		js = Fn4493(m)
		a = m.M
		b = js
		goto f
	}
	k = Fn2589(m, a7+ai*(dw+3))
	a = m.M
	if k == 0 {
		jt = Fn4493(m)
		a = m.M
		b = jt
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19646544
	dB = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < dB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = dB + 1
aE:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = U
	dC = k + 16
	ju = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ju&-256 | ai<<2 | bt | 32
	if !(127 < uint32(ah)) {
		jv = 0
		*(*uint8)(unsafe.Add(a, uint32(k+20+U))) = uint8(jv)
		b = k
		goto f
	}
	bJ = k + 28
	if br != 0 {
		jw = 0
		*(*uint8)(unsafe.Add(a, uint32(bJ+U))) = uint8(jw)
		*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
		b = k
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
	if bs != 0 {
		jx = 0
		*(*uint16)(unsafe.Add(a, uint32(bJ+U<<1))) = uint16(jx)
		b = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+U<<2))) = 0
	b = k
	goto f
U:
	jA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = jA
	goto X
V:
	dE = 20
	goto W
Y:
	if dt != 0 {
		goto aF
	}
	is = 34
aG:
	if a6 != 0 {
		goto aH
	}
	K = 39
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c4 = ad & 32
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dF + -1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	if c4 == 0 {
		goto aL
	}
	if ad&64 != 0 {
		goto aM
	}
	iX = 28
aN:
	bx = l0 + iX
aO:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	iY = l + 4
	if a5 < 1 {
		jf = iY
		goto aP
	}
	iZ = a5
	dd = bx
	de = bx
	df = bx
	d = iY
aQ:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	nY = *(*int32)(unsafe.Add(a, uint32(df)))
	g = nY
m:
	if g == K {
		goto aT
	}
	if g != 92 {
		goto aU
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 92
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	u = d + 8
e:
	je = iZ + -1
	if je != 0 {
		iZ = je
		dd = dd + 2
		de = de + 1
		df = df + 4
		d = u
		goto aQ
	}
	jf = u
aP:
	*(*int32)(unsafe.Add(a, uint32(jf))) = K
	goto i
aa:
	kC = 39
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(kC)
	cc = 1
	az = 0
	if c == az {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Z = Q & 32
	if Z == 0 {
		goto aV
	}
	if Q&64 != 0 {
		goto aW
	}
	fg = 28
aX:
	fh = l0 + fg
aY:
	fi = 7
	A = int32(uint32(Q)>>2) & fi
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = int32(uint32(R)>>2) & fi
	aa = R & 32
	if aa == 0 {
		goto aZ
	}
	if R&64 != 0 {
		goto a0
	}
	fj = 28
a1:
	fk = b + fj
a2:
	if A != aA {
		goto a3
	}
	fl = A * c
	if fl == 0 {
		goto n
	}
	base.MemoryCopy(m, fk+A*cc, fh+A*az, fl)
n:
	lC = 39
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1+2))) = uint16(lC)
	goto i
Z:
	jB = 39
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jB)
	bL = 1
	aj = 0
	if c == aj {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	X = O & 32
	if X == 0 {
		goto a4
	}
	if O&64 != 0 {
		goto a5
	}
	dG = 28
a6:
	dH = l0 + dG
a7:
	dI = 7
	v = int32(uint32(O)>>2) & dI
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ak = int32(uint32(P)>>2) & dI
	Y = P & 32
	if Y == 0 {
		goto a8
	}
	if P&64 != 0 {
		goto a9
	}
	dJ = 28
ba:
	dK = b + dJ
bb:
	if v != ak {
		goto bc
	}
	dL = v * c
	if dL == 0 {
		goto o
	}
	base.MemoryCopy(m, dK+v*bL, dH+v*aj, dL)
o:
	kB = 39
	*(*uint8)(unsafe.Add(a, uint32(l+c+1))) = uint8(kB)
	goto i
c:
	goto o
a4:
	jC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dH = jC
	goto a7
a5:
	dG = 20
	goto a6
a8:
	jD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dK = jD
	goto bb
a9:
	dJ = 20
	goto ba
bc:
	jE = base.B2i32(v != 1)
	if v != 1 {
		goto p
	}
	if ak != 2 {
		goto p
	}
	if Y == 0 {
		goto bd
	}
	if P&64 != 0 {
		goto be
	}
	dM = 28
bf:
	dN = b + dM
bg:
	if X == 0 {
		goto bh
	}
	if O&64 != 0 {
		goto bi
	}
	dO = 28
bj:
	bM = l0 + dO
bk:
	dP = dN + 2
	a8 = bM + aj
	dQ = a8 + c
	dR = a8 + c&-4
	if uint32(dR) <= uint32(a8) {
		bO = dP
		an = a8
		goto bl
	}
	al = dP
	am = a8
bm:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(jH)
	dS = 2
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	*(*uint16)(unsafe.Add(a, uint32(al+dS))) = uint16(jI)
	dT = 4
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(am+dS))))
	*(*uint16)(unsafe.Add(a, uint32(al+dT))) = uint16(jJ)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	*(*uint16)(unsafe.Add(a, uint32(al+6))) = uint16(jK)
	dU = al + 8
	bN = am + dT
	if uint32(bN) < uint32(dR) {
		al = dU
		am = bN
		goto bm
	}
	bO = dU
	an = bN
bl:
	if uint32(dQ) <= uint32(an) {
		goto c
	}
	dV = c + aj + bM
	dW = (dV - an) & 7
	if dW != 0 {
		goto bn
	}
	d1 = an
	d2 = bO
bo:
	if 4294967288 < uint32(an-dV) {
		goto c
	}
	w = d1
	x = d2
bp:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(jM)
	d3 = 2
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+d3))) = uint16(jN)
	d4 = 4
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(w+d3))))
	*(*uint16)(unsafe.Add(a, uint32(x+d4))) = uint16(jO)
	d5 = 6
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+d5))) = uint16(jP)
	d6 = 8
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+d4))))
	*(*uint16)(unsafe.Add(a, uint32(x+d6))) = uint16(jQ)
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(x+10))) = uint16(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(w+d5))))
	*(*uint16)(unsafe.Add(a, uint32(x+12))) = uint16(jS)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(x+14))) = uint16(jT)
	d7 = w + d6
	if uint32(d7) < uint32(dQ) {
		w = d7
		x = x + 16
		goto bp
	}
	goto c
p:
	if v != 1 {
		goto q
	}
	if ak != 4 {
		goto q
	}
	if Y == 0 {
		goto bq
	}
	if P&64 != 0 {
		goto br
	}
	d8 = 28
bs:
	d9 = b + d8
bt:
	if X == 0 {
		goto bu
	}
	if O&64 != 0 {
		goto bv
	}
	ea = 28
bw:
	bR = l0 + ea
bx:
	eb = d9 + 4
	a9 = bR + aj
	ec = a9 + c
	ed = a9 + c&-4
	if uint32(ed) <= uint32(a9) {
		bT = eb
		aq = a9
		goto by
	}
	ao = eb
	ap = a9
bz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(ao))) = jW
	ee = 4
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	*(*int32)(unsafe.Add(a, uint32(ao+ee))) = jX
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+2))))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = jY
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+3))))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = jZ
	ef = ao + 16
	bS = ap + ee
	if uint32(bS) < uint32(ed) {
		ao = ef
		ap = bS
		goto bz
	}
	bT = ef
	aq = bS
by:
	if uint32(ec) <= uint32(aq) {
		goto c
	}
	eg = c + aj + bR
	eh = (eg - aq) & 7
	if eh != 0 {
		goto bA
	}
	em = aq
	en = bT
bB:
	if 4294967288 < uint32(aq-eg) {
		goto c
	}
	y = em
	z = en
bC:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(z))) = j1
	eo = 4
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*int32)(unsafe.Add(a, uint32(z+eo))) = j2
	ep = 8
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	*(*int32)(unsafe.Add(a, uint32(z+ep))) = j3
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = j4
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+eo))))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = j5
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*int32)(unsafe.Add(a, uint32(z+20))) = j6
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	*(*int32)(unsafe.Add(a, uint32(z+24))) = j7
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*int32)(unsafe.Add(a, uint32(z+28))) = j8
	eq = y + ep
	if uint32(eq) < uint32(ec) {
		y = eq
		z = z + 32
		goto bC
	}
	goto c
bd:
	jF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dN = jF
	goto bg
be:
	dM = 20
	goto bf
bh:
	jG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bM = jG
	goto bk
bi:
	dO = 20
	goto bj
bn:
	bP = an
	bQ = bO
	dX = dW
bD:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(jL)
	dY = bQ + 2
	dZ = bP + 1
	d0 = dX + -1
	if d0 != 0 {
		bP = dZ
		bQ = dY
		dX = d0
		goto bD
	}
	d1 = dZ
	d2 = dY
	goto bo
q:
	if v != 2 {
		goto r
	}
	if ak != 4 {
		goto r
	}
	if Y == 0 {
		goto bE
	}
	if P&64 != 0 {
		goto bF
	}
	er = 28
bG:
	es = b + er
bH:
	if X == 0 {
		goto bI
	}
	if O&64 != 0 {
		goto bJ
	}
	et = 28
bK:
	eu = l0 + et
bL:
	ev = es + 4
	ew = 1
	ba = eu + 0
	ex = ba + c<<(uint(ew)%32)
	ey = ba + c&2147483644<<(uint(ew)%32)
	if uint32(ey) <= uint32(ba) {
		eC = ev
		bX = ba
		goto bM
	}
	ar = ev
	as = ba
bN:
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	ez = 4
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	*(*int32)(unsafe.Add(a, uint32(ar+ez))) = kc
	eA = 8
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(as+ez))))
	*(*int32)(unsafe.Add(a, uint32(ar+eA))) = kd
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(as+6))))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = ke
	eB = ar + 16
	bW = as + eA
	if uint32(bW) < uint32(ey) {
		ar = eB
		as = bW
		goto bN
	}
	eC = eB
	bX = bW
bM:
	if uint32(ex) <= uint32(bX) {
		goto c
	}
	bY = eC
	bZ = bX
bO:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	*(*int32)(unsafe.Add(a, uint32(bY))) = kf
	eD = bZ + 2
	if uint32(eD) < uint32(ex) {
		bY = bY + 4
		bZ = eD
		goto bO
	}
	goto c
bq:
	jU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d9 = jU
	goto bt
br:
	d8 = 20
	goto bs
bu:
	jV = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bR = jV
	goto bx
bv:
	ea = 20
	goto bw
bA:
	bU = aq
	bV = bT
	ei = eh
bP:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*int32)(unsafe.Add(a, uint32(bV))) = j0
	ej = bV + 4
	ek = bU + 1
	el = ei + -1
	if el != 0 {
		bU = ek
		bV = ej
		ei = el
		goto bP
	}
	em = ek
	en = ej
	goto bB
r:
	if v != 2 {
		goto s
	}
	if ak != 1 {
		goto s
	}
	if Y == 0 {
		goto bQ
	}
	if P&64 != 0 {
		goto bR
	}
	eE = 28
bS:
	eF = b + eE
bT:
	if X == 0 {
		goto bU
	}
	if O&64 != 0 {
		goto bV
	}
	eG = 28
bW:
	eH = l0 + eG
bX:
	eI = eF + bL
	eJ = 1
	bb = eH + 0
	eK = bb + c<<(uint(eJ)%32)
	eL = bb + c&2147483644<<(uint(eJ)%32)
	if uint32(eL) <= uint32(bb) {
		eP = eI
		b1 = bb
		goto bY
	}
	at = eI
	au = bb
bZ:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ki)
	eM = 2
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(au+eM))))
	*(*uint8)(unsafe.Add(a, uint32(at+1))) = uint8(kj)
	eN = 4
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(au+eN))))
	*(*uint8)(unsafe.Add(a, uint32(at+eM))) = uint8(kk)
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	*(*uint8)(unsafe.Add(a, uint32(at+3))) = uint8(kl)
	eO = at + eN
	b0 = au + 8
	if uint32(b0) < uint32(eL) {
		at = eO
		au = b0
		goto bZ
	}
	eP = eO
	b1 = b0
bY:
	if uint32(eK) <= uint32(b1) {
		goto c
	}
	b2 = eP
	b3 = b1
b0:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(km)
	eQ = b3 + 2
	if uint32(eQ) < uint32(eK) {
		b2 = b2 + 1
		b3 = eQ
		goto b0
	}
	goto c
bE:
	j9 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	es = j9
	goto bH
bF:
	er = 20
	goto bG
bI:
	ka = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eu = ka
	goto bL
bJ:
	et = 20
	goto bK
s:
	if v != 4 {
		goto t
	}
	if ak != 1 {
		goto t
	}
	if Y == 0 {
		goto b1
	}
	if P&64 != 0 {
		goto b2
	}
	eR = 28
b3:
	eS = b + eR
b4:
	if X == 0 {
		goto b5
	}
	if O&64 != 0 {
		goto b6
	}
	eT = 28
b7:
	eU = l0 + eT
b8:
	eV = eS + bL
	eW = 2
	bc = eU + 0
	eX = bc + c<<(uint(eW)%32)
	eY = bc + c&1073741820<<(uint(eW)%32)
	if uint32(eY) <= uint32(bc) {
		e1 = eV
		b5 = bc
		goto b9
	}
	av = eV
	aw = bc
ca:
	kp = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(kp)
	eZ = 4
	kq = *(*int32)(unsafe.Add(a, uint32(aw+eZ)))
	*(*uint8)(unsafe.Add(a, uint32(av+1))) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	*(*uint8)(unsafe.Add(a, uint32(av+2))) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*uint8)(unsafe.Add(a, uint32(av+3))) = uint8(ks)
	e0 = av + eZ
	b4 = aw + 16
	if uint32(b4) < uint32(eY) {
		av = e0
		aw = b4
		goto ca
	}
	e1 = e0
	b5 = b4
b9:
	if uint32(eX) <= uint32(b5) {
		goto c
	}
	b6 = e1
	b7 = b5
cb:
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(kt)
	e2 = b7 + 4
	if uint32(e2) < uint32(eX) {
		b6 = b6 + 1
		b7 = e2
		goto cb
	}
	goto c
bQ:
	kg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eF = kg
	goto bT
bR:
	eE = 20
	goto bS
bU:
	kh = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eH = kh
	goto bX
bV:
	eG = 20
	goto bW
t:
	if Y == 0 {
		goto cc
	}
	if P&64 != 0 {
		goto cd
	}
	e3 = 28
ce:
	e4 = b + e3
cf:
	if X == 0 {
		goto cg
	}
	if O&64 != 0 {
		goto ch
	}
	e5 = 28
ci:
	e6 = l0 + e5
cj:
	e7 = e4 + 2
	e8 = 2
	bd = e6 + 0
	e9 = bd + c<<(uint(e8)%32)
	fa = bd + c&1073741820<<(uint(e8)%32)
	if uint32(fa) <= uint32(bd) {
		fe = e7
		b9 = bd
		goto ck
	}
	ax = e7
	ay = bd
cl:
	kw = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(kw)
	fb = 4
	kx = *(*int32)(unsafe.Add(a, uint32(ay+fb)))
	*(*uint16)(unsafe.Add(a, uint32(ax+2))) = uint16(kx)
	fc = 8
	ky = *(*int32)(unsafe.Add(a, uint32(ay+fc)))
	*(*uint16)(unsafe.Add(a, uint32(ax+fb))) = uint16(ky)
	kz = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*uint16)(unsafe.Add(a, uint32(ax+6))) = uint16(kz)
	fd = ax + fc
	b8 = ay + 16
	if uint32(b8) < uint32(fa) {
		ax = fd
		ay = b8
		goto cl
	}
	fe = fd
	b9 = b8
ck:
	if uint32(e9) <= uint32(b9) {
		goto c
	}
	ca = fe
	cb = b9
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(kA)
	ff = cb + 4
	if uint32(ff) < uint32(e9) {
		ca = ca + 2
		cb = ff
		goto cm
	}
	goto c
b1:
	kn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eS = kn
	goto b4
b2:
	eR = 20
	goto b3
b5:
	ko = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eU = ko
	goto b8
b6:
	eT = 20
	goto b7
cc:
	ku = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e4 = ku
	goto cf
cd:
	e3 = 20
	goto ce
cg:
	kv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e6 = kv
	goto cj
ch:
	e5 = 20
	goto ci
b:
	goto n
aV:
	kD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fh = kD
	goto aY
aW:
	fg = 20
	goto aX
aZ:
	kE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fk = kE
	goto a2
a0:
	fj = 20
	goto a1
a3:
	kF = base.B2i32(A != 1)
	if A != 1 {
		goto u
	}
	if aA != 2 {
		goto u
	}
	if aa == 0 {
		goto cn
	}
	if R&64 != 0 {
		goto co
	}
	fm = 28
cp:
	fn = b + fm
cq:
	if Z == 0 {
		goto cr
	}
	if Q&64 != 0 {
		goto cs
	}
	fo = 28
ct:
	cd = l0 + fo
cu:
	fp = fn + 2
	be = cd + az
	fq = be + c
	fr = be + c&-4
	if uint32(fr) <= uint32(be) {
		cf = fp
		aD = be
		goto cv
	}
	aB = fp
	aC = be
cw:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(kI)
	fs = 2
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	*(*uint16)(unsafe.Add(a, uint32(aB+fs))) = uint16(kJ)
	ft = 4
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(aC+fs))))
	*(*uint16)(unsafe.Add(a, uint32(aB+ft))) = uint16(kK)
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aC+3))))
	*(*uint16)(unsafe.Add(a, uint32(aB+6))) = uint16(kL)
	fu = aB + 8
	ce = aC + ft
	if uint32(ce) < uint32(fr) {
		aB = fu
		aC = ce
		goto cw
	}
	cf = fu
	aD = ce
cv:
	if uint32(fq) <= uint32(aD) {
		goto b
	}
	fv = c + az + cd
	fw = (fv - aD) & 7
	if fw != 0 {
		goto cx
	}
	fB = aD
	fC = cf
cy:
	if 4294967288 < uint32(aD-fv) {
		goto b
	}
	B = fB
	C = fC
cz:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(kN)
	fD = 2
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*uint16)(unsafe.Add(a, uint32(C+fD))) = uint16(kO)
	fE = 4
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(B+fD))))
	*(*uint16)(unsafe.Add(a, uint32(C+fE))) = uint16(kP)
	fF = 6
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*uint16)(unsafe.Add(a, uint32(C+fF))) = uint16(kQ)
	fG = 8
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(B+fE))))
	*(*uint16)(unsafe.Add(a, uint32(C+fG))) = uint16(kR)
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	*(*uint16)(unsafe.Add(a, uint32(C+10))) = uint16(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(B+fF))))
	*(*uint16)(unsafe.Add(a, uint32(C+12))) = uint16(kT)
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(B+7))))
	*(*uint16)(unsafe.Add(a, uint32(C+14))) = uint16(kU)
	fH = B + fG
	if uint32(fH) < uint32(fq) {
		B = fH
		C = C + 16
		goto cz
	}
	goto b
u:
	if A != 1 {
		goto v
	}
	if aA != 4 {
		goto v
	}
	if aa == 0 {
		goto cA
	}
	if R&64 != 0 {
		goto cB
	}
	fI = 28
cC:
	fJ = b + fI
cD:
	if Z == 0 {
		goto cE
	}
	if Q&64 != 0 {
		goto cF
	}
	fK = 28
cG:
	ci = l0 + fK
cH:
	fL = fJ + 4
	bf = ci + az
	fM = bf + c
	fN = bf + c&-4
	if uint32(fN) <= uint32(bf) {
		ck = fL
		aG = bf
		goto cI
	}
	aE = fL
	aF = bf
cJ:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = kX
	fO = 4
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	*(*int32)(unsafe.Add(a, uint32(aE+fO))) = kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+2))))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = k0
	fP = aE + 16
	cj = aF + fO
	if uint32(cj) < uint32(fN) {
		aE = fP
		aF = cj
		goto cJ
	}
	ck = fP
	aG = cj
cI:
	if uint32(fM) <= uint32(aG) {
		goto b
	}
	fQ = c + az + ci
	fR = (fQ - aG) & 7
	if fR != 0 {
		goto cK
	}
	fW = aG
	fX = ck
cL:
	if 4294967288 < uint32(aG-fQ) {
		goto b
	}
	D = fW
	E = fX
cM:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(E))) = k2
	fY = 4
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(E+fY))) = k3
	fZ = 8
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(E+fZ))) = k4
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = k5
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+fY))))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	*(*int32)(unsafe.Add(a, uint32(E+20))) = k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(D+6))))
	*(*int32)(unsafe.Add(a, uint32(E+24))) = k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(D+7))))
	*(*int32)(unsafe.Add(a, uint32(E+28))) = k9
	f0 = D + fZ
	if uint32(f0) < uint32(fM) {
		D = f0
		E = E + 32
		goto cM
	}
	goto b
cn:
	kG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fn = kG
	goto cq
co:
	fm = 20
	goto cp
cr:
	kH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cd = kH
	goto cu
cs:
	fo = 20
	goto ct
cx:
	cg = aD
	ch = cf
	fx = fw
cN:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(kM)
	fy = ch + 2
	fz = cg + 1
	fA = fx + -1
	if fA != 0 {
		cg = fz
		ch = fy
		fx = fA
		goto cN
	}
	fB = fz
	fC = fy
	goto cy
v:
	if A != 2 {
		goto w
	}
	if aA != 4 {
		goto w
	}
	if aa == 0 {
		goto cO
	}
	if R&64 != 0 {
		goto cP
	}
	f1 = 28
cQ:
	f2 = b + f1
cR:
	if Z == 0 {
		goto cS
	}
	if Q&64 != 0 {
		goto cT
	}
	f3 = 28
cU:
	f4 = l0 + f3
cV:
	f5 = f2 + 4
	f6 = 1
	bg = f4 + 0
	f7 = bg + c<<(uint(f6)%32)
	f8 = bg + c&2147483644<<(uint(f6)%32)
	if uint32(f8) <= uint32(bg) {
		gc = f5
		co = bg
		goto cW
	}
	aH = f5
	aI = bg
cX:
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = lc
	f9 = 4
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(aI+2))))
	*(*int32)(unsafe.Add(a, uint32(aH+f9))) = ld
	ga = 8
	le = int32(*(*uint16)(unsafe.Add(a, uint32(aI+f9))))
	*(*int32)(unsafe.Add(a, uint32(aH+ga))) = le
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(aI+6))))
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = lf
	gb = aH + 16
	cn = aI + ga
	if uint32(cn) < uint32(f8) {
		aH = gb
		aI = cn
		goto cX
	}
	gc = gb
	co = cn
cW:
	if uint32(f7) <= uint32(co) {
		goto b
	}
	cp = gc
	cq = co
cY:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	*(*int32)(unsafe.Add(a, uint32(cp))) = lg
	gd = cq + 2
	if uint32(gd) < uint32(f7) {
		cp = cp + 4
		cq = gd
		goto cY
	}
	goto b
cA:
	kV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fJ = kV
	goto cD
cB:
	fI = 20
	goto cC
cE:
	kW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ci = kW
	goto cH
cF:
	fK = 20
	goto cG
cK:
	cl = aG
	cm = ck
	fS = fR
cZ:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*int32)(unsafe.Add(a, uint32(cm))) = k1
	fT = cm + 4
	fU = cl + 1
	fV = fS + -1
	if fV != 0 {
		cl = fU
		cm = fT
		fS = fV
		goto cZ
	}
	fW = fU
	fX = fT
	goto cL
w:
	if A != 2 {
		goto x
	}
	if aA != 1 {
		goto x
	}
	if aa == 0 {
		goto c0
	}
	if R&64 != 0 {
		goto c1
	}
	ge = 28
c2:
	gf = b + ge
c3:
	if Z == 0 {
		goto c4
	}
	if Q&64 != 0 {
		goto c5
	}
	gg = 28
c6:
	gh = l0 + gg
c7:
	gi = gf + cc
	gj = 1
	bh = gh + 0
	gk = bh + c<<(uint(gj)%32)
	gl = bh + c&2147483644<<(uint(gj)%32)
	if uint32(gl) <= uint32(bh) {
		gq = gi
		cs = bh
		goto c8
	}
	aJ = gi
	aK = bh
c9:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(lj)
	gm = 2
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aK+gm))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(lk)
	gn = 4
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aK+gn))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+gm))) = uint8(ll)
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aK+6))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+3))) = uint8(lm)
	gp = aJ + gn
	cr = aK + 8
	if uint32(cr) < uint32(gl) {
		aJ = gp
		aK = cr
		goto c9
	}
	gq = gp
	cs = cr
c8:
	if uint32(gk) <= uint32(cs) {
		goto b
	}
	ct = gq
	cu = cs
da:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(ln)
	gr = cu + 2
	if uint32(gr) < uint32(gk) {
		ct = ct + 1
		cu = gr
		goto da
	}
	goto b
cO:
	la = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f2 = la
	goto cR
cP:
	f1 = 20
	goto cQ
cS:
	lb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f4 = lb
	goto cV
cT:
	f3 = 20
	goto cU
x:
	if A != 4 {
		goto y
	}
	if aA != 1 {
		goto y
	}
	if aa == 0 {
		goto db
	}
	if R&64 != 0 {
		goto dc
	}
	gs = 28
dd:
	gt = b + gs
de:
	if Z == 0 {
		goto df
	}
	if Q&64 != 0 {
		goto dg
	}
	gu = 28
dh:
	gv = l0 + gu
di:
	gw = gt + cc
	gx = 2
	bi = gv + 0
	gy = bi + c<<(uint(gx)%32)
	gz = bi + c&1073741820<<(uint(gx)%32)
	if uint32(gz) <= uint32(bi) {
		gC = gw
		cw = bi
		goto dj
	}
	aL = gw
	aM = bi
dk:
	lq = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(lq)
	gA = 4
	lr = *(*int32)(unsafe.Add(a, uint32(aM+gA)))
	*(*uint8)(unsafe.Add(a, uint32(aL+1))) = uint8(lr)
	ls = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	*(*uint8)(unsafe.Add(a, uint32(aL+2))) = uint8(ls)
	lt = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*uint8)(unsafe.Add(a, uint32(aL+3))) = uint8(lt)
	gB = aL + gA
	cv = aM + 16
	if uint32(cv) < uint32(gz) {
		aL = gB
		aM = cv
		goto dk
	}
	gC = gB
	cw = cv
dj:
	if uint32(gy) <= uint32(cw) {
		goto b
	}
	cx = gC
	cy = cw
dl:
	lu = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(lu)
	gD = cy + 4
	if uint32(gD) < uint32(gy) {
		cx = cx + 1
		cy = gD
		goto dl
	}
	goto b
c0:
	lh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gf = lh
	goto c3
c1:
	ge = 20
	goto c2
c4:
	li = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gh = li
	goto c7
c5:
	gg = 20
	goto c6
y:
	if aa == 0 {
		goto dm
	}
	if R&64 != 0 {
		goto dn
	}
	gE = 28
do:
	gF = b + gE
dp:
	if Z == 0 {
		goto dq
	}
	if Q&64 != 0 {
		goto dr
	}
	gG = 28
ds:
	gH = l0 + gG
dt:
	gI = gF + 2
	gJ = 2
	bj = gH + 0
	gK = bj + c<<(uint(gJ)%32)
	gL = bj + c&1073741820<<(uint(gJ)%32)
	if uint32(gL) <= uint32(bj) {
		gP = gI
		cA = bj
		goto du
	}
	aN = gI
	aO = bj
dv:
	lx = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(lx)
	gM = 4
	ly = *(*int32)(unsafe.Add(a, uint32(aO+gM)))
	*(*uint16)(unsafe.Add(a, uint32(aN+2))) = uint16(ly)
	gN = 8
	lz = *(*int32)(unsafe.Add(a, uint32(aO+gN)))
	*(*uint16)(unsafe.Add(a, uint32(aN+gM))) = uint16(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*uint16)(unsafe.Add(a, uint32(aN+6))) = uint16(lA)
	gO = aN + gN
	cz = aO + 16
	if uint32(cz) < uint32(gL) {
		aN = gO
		aO = cz
		goto dv
	}
	gP = gO
	cA = cz
du:
	if uint32(gK) <= uint32(cA) {
		goto b
	}
	cB = gP
	cC = cA
dw:
	lB = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(lB)
	gQ = cC + 4
	if uint32(gQ) < uint32(gK) {
		cB = cB + 2
		cC = gQ
		goto dw
	}
	goto b
db:
	lo = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gt = lo
	goto de
dc:
	gs = 20
	goto dd
df:
	lp = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gv = lp
	goto di
dg:
	gu = 20
	goto dh
dm:
	lv = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gF = lv
	goto dp
dn:
	gE = 20
	goto do
dq:
	lw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gH = lw
	goto dt
dr:
	gG = 20
	goto ds
a:
	goto k
ab:
	lD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gS = lD
	goto ae
ac:
	gR = 20
	goto ad
af:
	lE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gV = lE
	goto ai
ag:
	gU = 20
	goto ah
aj:
	lF = base.B2i32(F != 1)
	if F != 1 {
		goto z
	}
	if aQ != 2 {
		goto z
	}
	if ac == 0 {
		goto dx
	}
	if T&64 != 0 {
		goto dy
	}
	gX = 28
dz:
	gY = b + gX
dA:
	if ab == 0 {
		goto dB
	}
	if S&64 != 0 {
		goto dC
	}
	gZ = 28
dD:
	cE = l0 + gZ
dE:
	g0 = gY + 2
	bk = cE + aP
	g1 = bk + c
	g2 = bk + c&-4
	if uint32(g2) <= uint32(bk) {
		cG = g0
		aT = bk
		goto dF
	}
	aR = g0
	aS = bk
dG:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(lI)
	g3 = 2
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	*(*uint16)(unsafe.Add(a, uint32(aR+g3))) = uint16(lJ)
	g4 = 4
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aS+g3))))
	*(*uint16)(unsafe.Add(a, uint32(aR+g4))) = uint16(lK)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aS+3))))
	*(*uint16)(unsafe.Add(a, uint32(aR+6))) = uint16(lL)
	g5 = aR + 8
	cF = aS + g4
	if uint32(cF) < uint32(g2) {
		aR = g5
		aS = cF
		goto dG
	}
	cG = g5
	aT = cF
dF:
	if uint32(g1) <= uint32(aT) {
		goto a
	}
	g6 = c + aP + cE
	g7 = (g6 - aT) & 7
	if g7 != 0 {
		goto dH
	}
	hc = aT
	hd = cG
dI:
	if 4294967288 < uint32(aT-g6) {
		goto a
	}
	G = hc
	H = hd
dJ:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(lN)
	he = 2
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*uint16)(unsafe.Add(a, uint32(H+he))) = uint16(lO)
	hf = 4
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(G+he))))
	*(*uint16)(unsafe.Add(a, uint32(H+hf))) = uint16(lP)
	hg = 6
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*uint16)(unsafe.Add(a, uint32(H+hg))) = uint16(lQ)
	hh = 8
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(G+hf))))
	*(*uint16)(unsafe.Add(a, uint32(H+hh))) = uint16(lR)
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(lS)
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(G+hg))))
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(lT)
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+14))) = uint16(lU)
	hi = G + hh
	if uint32(hi) < uint32(g1) {
		G = hi
		H = H + 16
		goto dJ
	}
	goto a
z:
	if F != 1 {
		goto A
	}
	if aQ != 4 {
		goto A
	}
	if ac == 0 {
		goto dK
	}
	if T&64 != 0 {
		goto dL
	}
	hj = 28
dM:
	hk = b + hj
dN:
	if ab == 0 {
		goto dO
	}
	if S&64 != 0 {
		goto dP
	}
	hl = 28
dQ:
	cJ = l0 + hl
dR:
	hm = hk + 4
	bl = cJ + aP
	hn = bl + c
	ho = bl + c&-4
	if uint32(ho) <= uint32(bl) {
		cL = hm
		aW = bl
		goto dS
	}
	aU = hm
	aV = bl
dT:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lX
	hp = 4
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	*(*int32)(unsafe.Add(a, uint32(aU+hp))) = lY
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = lZ
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = l1
	hq = aU + 16
	cK = aV + hp
	if uint32(cK) < uint32(ho) {
		aU = hq
		aV = cK
		goto dT
	}
	cL = hq
	aW = cK
dS:
	if uint32(hn) <= uint32(aW) {
		goto a
	}
	hr = c + aP + cJ
	hs = (hr - aW) & 7
	if hs != 0 {
		goto dU
	}
	hx = aW
	hy = cL
dV:
	if 4294967288 < uint32(aW-hr) {
		goto a
	}
	I = hx
	J = hy
dW:
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(J))) = l3
	hz = 4
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*int32)(unsafe.Add(a, uint32(J+hz))) = l4
	hA = 8
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*int32)(unsafe.Add(a, uint32(J+hA))) = l5
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = l6
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(I+hz))))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = l7
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*int32)(unsafe.Add(a, uint32(J+20))) = l8
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+6))))
	*(*int32)(unsafe.Add(a, uint32(J+24))) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(I+7))))
	*(*int32)(unsafe.Add(a, uint32(J+28))) = ma
	hB = I + hA
	if uint32(hB) < uint32(hn) {
		I = hB
		J = J + 32
		goto dW
	}
	goto a
dx:
	lG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gY = lG
	goto dA
dy:
	gX = 20
	goto dz
dB:
	lH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cE = lH
	goto dE
dC:
	gZ = 20
	goto dD
dH:
	cH = aT
	cI = cG
	g8 = g7
dX:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(lM)
	g9 = cI + 2
	ha = cH + 1
	hb = g8 + -1
	if hb != 0 {
		cH = ha
		cI = g9
		g8 = hb
		goto dX
	}
	hc = ha
	hd = g9
	goto dI
A:
	if F != 2 {
		goto B
	}
	if aQ != 4 {
		goto B
	}
	if ac == 0 {
		goto dY
	}
	if T&64 != 0 {
		goto dZ
	}
	hC = 28
d0:
	hD = b + hC
d1:
	if ab == 0 {
		goto d2
	}
	if S&64 != 0 {
		goto d3
	}
	hE = 28
d4:
	hF = l0 + hE
d5:
	hG = hD + 4
	hH = 1
	bm = hF + 0
	hI = bm + c<<(uint(hH)%32)
	hJ = bm + c&2147483644<<(uint(hH)%32)
	if uint32(hJ) <= uint32(bm) {
		hN = hG
		cP = bm
		goto d6
	}
	aX = hG
	aY = bm
d7:
	md = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	*(*int32)(unsafe.Add(a, uint32(aX))) = md
	hK = 4
	me = int32(*(*uint16)(unsafe.Add(a, uint32(aY+2))))
	*(*int32)(unsafe.Add(a, uint32(aX+hK))) = me
	hL = 8
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(aY+hK))))
	*(*int32)(unsafe.Add(a, uint32(aX+hL))) = mf
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(aY+6))))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = mg
	hM = aX + 16
	cO = aY + hL
	if uint32(cO) < uint32(hJ) {
		aX = hM
		aY = cO
		goto d7
	}
	hN = hM
	cP = cO
d6:
	if uint32(hI) <= uint32(cP) {
		goto a
	}
	cQ = hN
	cR = cP
d8:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mh
	hO = cR + 2
	if uint32(hO) < uint32(hI) {
		cQ = cQ + 4
		cR = hO
		goto d8
	}
	goto a
dK:
	lV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hk = lV
	goto dN
dL:
	hj = 20
	goto dM
dO:
	lW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cJ = lW
	goto dR
dP:
	hl = 20
	goto dQ
dU:
	cM = aW
	cN = cL
	ht = hs
d9:
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*int32)(unsafe.Add(a, uint32(cN))) = l2
	hu = cN + 4
	hv = cM + 1
	hw = ht + -1
	if hw != 0 {
		cM = hv
		cN = hu
		ht = hw
		goto d9
	}
	hx = hv
	hy = hu
	goto dV
B:
	if F != 2 {
		goto C
	}
	if aQ != 1 {
		goto C
	}
	if ac == 0 {
		goto ea
	}
	if T&64 != 0 {
		goto eb
	}
	hP = 28
ec:
	hQ = b + hP
ed:
	if ab == 0 {
		goto ee
	}
	if S&64 != 0 {
		goto ef
	}
	hR = 28
eg:
	hS = l0 + hR
eh:
	hT = hQ + cD
	hU = 1
	bn = hS + 0
	hV = bn + c<<(uint(hU)%32)
	hW = bn + c&2147483644<<(uint(hU)%32)
	if uint32(hW) <= uint32(bn) {
		h0 = hT
		cT = bn
		goto ei
	}
	aZ = hT
	a0 = bn
ej:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(mk)
	hX = 2
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(a0+hX))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+1))) = uint8(ml)
	hY = 4
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(a0+hY))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+hX))) = uint8(mm)
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a0+6))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+3))) = uint8(mn)
	hZ = aZ + hY
	cS = a0 + 8
	if uint32(cS) < uint32(hW) {
		aZ = hZ
		a0 = cS
		goto ej
	}
	h0 = hZ
	cT = cS
ei:
	if uint32(hV) <= uint32(cT) {
		goto a
	}
	cU = h0
	cV = cT
ek:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(mo)
	h1 = cV + 2
	if uint32(h1) < uint32(hV) {
		cU = cU + 1
		cV = h1
		goto ek
	}
	goto a
dY:
	mb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hD = mb
	goto d1
dZ:
	hC = 20
	goto d0
d2:
	mc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hF = mc
	goto d5
d3:
	hE = 20
	goto d4
C:
	if F != 4 {
		goto D
	}
	if aQ != 1 {
		goto D
	}
	if ac == 0 {
		goto el
	}
	if T&64 != 0 {
		goto em
	}
	h2 = 28
en:
	h3 = b + h2
eo:
	if ab == 0 {
		goto ep
	}
	if S&64 != 0 {
		goto eq
	}
	h4 = 28
er:
	h5 = l0 + h4
es:
	h6 = h3 + cD
	h7 = 2
	bo = h5 + 0
	h8 = bo + c<<(uint(h7)%32)
	h9 = bo + c&1073741820<<(uint(h7)%32)
	if uint32(h9) <= uint32(bo) {
		ic = h6
		cX = bo
		goto et
	}
	a1 = h6
	a2 = bo
eu:
	mr = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(mr)
	ia = 4
	ms = *(*int32)(unsafe.Add(a, uint32(a2+ia)))
	*(*uint8)(unsafe.Add(a, uint32(a1+1))) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	*(*uint8)(unsafe.Add(a, uint32(a1+2))) = uint8(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*uint8)(unsafe.Add(a, uint32(a1+3))) = uint8(mu)
	ib = a1 + ia
	cW = a2 + 16
	if uint32(cW) < uint32(h9) {
		a1 = ib
		a2 = cW
		goto eu
	}
	ic = ib
	cX = cW
et:
	if uint32(h8) <= uint32(cX) {
		goto a
	}
	cY = ic
	cZ = cX
ev:
	mv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(mv)
	id = cZ + 4
	if uint32(id) < uint32(h8) {
		cY = cY + 1
		cZ = id
		goto ev
	}
	goto a
ea:
	mi = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hQ = mi
	goto ed
eb:
	hP = 20
	goto ec
ee:
	mj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hS = mj
	goto eh
ef:
	hR = 20
	goto eg
D:
	if ac == 0 {
		goto ew
	}
	if T&64 != 0 {
		goto ex
	}
	ie = 28
ey:
	ig = b + ie
ez:
	if ab == 0 {
		goto eA
	}
	if S&64 != 0 {
		goto eB
	}
	ih = 28
eC:
	ii = l0 + ih
eD:
	ij = ig + 2
	ik = 2
	bp = ii + 0
	il = bp + c<<(uint(ik)%32)
	im = bp + c&1073741820<<(uint(ik)%32)
	if uint32(im) <= uint32(bp) {
		iq = ij
		c1 = bp
		goto eE
	}
	a3 = ij
	a4 = bp
eF:
	my = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(my)
	in = 4
	mz = *(*int32)(unsafe.Add(a, uint32(a4+in)))
	*(*uint16)(unsafe.Add(a, uint32(a3+2))) = uint16(mz)
	io = 8
	mA = *(*int32)(unsafe.Add(a, uint32(a4+io)))
	*(*uint16)(unsafe.Add(a, uint32(a3+in))) = uint16(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*uint16)(unsafe.Add(a, uint32(a3+6))) = uint16(mB)
	ip = a3 + io
	c0 = a4 + 16
	if uint32(c0) < uint32(im) {
		a3 = ip
		a4 = c0
		goto eF
	}
	iq = ip
	c1 = c0
eE:
	if uint32(il) <= uint32(c1) {
		goto a
	}
	c2 = iq
	c3 = c1
eG:
	mC = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(mC)
	ir = c3 + 4
	if uint32(ir) < uint32(il) {
		c2 = c2 + 2
		c3 = ir
		goto eG
	}
	goto a
el:
	mp = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h3 = mp
	goto eo
em:
	h2 = 20
	goto en
ep:
	mq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h5 = mq
	goto es
eq:
	h4 = 20
	goto er
ew:
	mw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ig = mw
	goto ez
ex:
	ie = 20
	goto ey
eA:
	mx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ii = mx
	goto eD
eB:
	ih = 20
	goto eC
aF:
	is = 39
	goto aG
aH:
	K = is
	goto aI
aK:
	if c4 == 0 {
		goto eH
	}
	if ad&64 != 0 {
		goto eI
	}
	iF = 28
eJ:
	bv = l0 + iF
eK:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(K)
	iG = l + 2
	if a5 < 1 {
		iW = iG
		goto eL
	}
	iH = a5
	c9 = bv
	da = bv
	db = bv
	f = iG
eM:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto eN
	case 1:
		goto eO
	default:
	}
	nw = *(*int32)(unsafe.Add(a, uint32(db)))
	i = nw
E:
	if i == K {
		goto eP
	}
	if i != 92 {
		goto eQ
	}
eP:
	nx = 92
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(nx)
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(i)
	N = f + 4
g:
	iV = iH + -1
	if iV != 0 {
		iH = iV
		c9 = c9 + 2
		da = da + 1
		db = db + 4
		f = N
		goto eM
	}
	iW = N
eL:
	*(*uint16)(unsafe.Add(a, uint32(iW))) = uint16(K)
	goto i
aJ:
	if c4 == 0 {
		goto eR
	}
	if ad&64 != 0 {
		goto eS
	}
	it = 28
eT:
	bu = l0 + it
eU:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	iu = 1
	iv = l + iu
	if a5 < iu {
		iE = iv
		goto eV
	}
	iw = a5
	c5 = bu
	c6 = bu
	c7 = bu
	e = iv
eW:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto eX
	case 1:
		goto eY
	default:
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = mG
F:
	if h == K {
		goto eZ
	}
	if h != 92 {
		goto e0
	}
eZ:
	mH = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(h)
	L = e + 2
h:
	iD = iw + -1
	if iD != 0 {
		iw = iD
		c5 = c5 + 2
		c6 = c6 + 1
		c7 = c7 + 4
		e = L
		goto eW
	}
	iE = L
eV:
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(K)
	goto i
eR:
	mD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bu = mD
	goto eU
eS:
	it = 20
	goto eT
eY:
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	h = mF
	goto F
eX:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	h = mE
	goto F
e0:
	switch h + -9 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	case 4:
		goto e3
	}
	if uint32(h) < 32 {
		goto e4
	}
	if h != 127 {
		goto e5
	}
e4:
	mL = 30812
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mL)
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[26]))
	ix = 4
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN+int32(uint32(h)>>(uint(ix)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(mO)
	mP = *(*int32)(unsafe.Add(a, _consts[26]))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(mQ)
	L = e + ix
	goto h
e3:
	mK = 29276
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mK)
	L = e + 2
	goto h
e2:
	mJ = 28252
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mJ)
	L = e + 2
	goto h
e1:
	mI = 29788
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mI)
	L = e + 2
	goto h
e5:
	if uint32(h) <= 126 {
		goto G
	}
	if 1114111 < uint32(h) {
		iy = 0
		goto e6
	}
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&67108862)+uint32(_consts[22]))))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<8|h&127<<1)+uint32(_consts[23]))))
	iy = mS
e6:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(iy<<4)+uint32(_consts[24]))))
	if int32(uint32(mT)>>10)&1 != 0 {
		goto G
	}
	mU = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(mU)
	if 255 < uint32(h) {
		goto e7
	}
	mV = 120
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(mV)
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[26]))
	iz = 4
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX+int32(uint32(h)>>(uint(iz)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, _consts[26]))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(m0)
	L = e + iz
	goto h
G:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	L = e + 1
	goto h
e7:
	if !(65535 < uint32(h)) {
		m1 = 117
		*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(m1)
		m2 = 0
		m3 = *(*int32)(unsafe.Add(a, _consts[26]))
		m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(h)>>12)))))
		*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(m4)
		m5 = *(*int32)(unsafe.Add(a, _consts[26]))
		c8 = 15
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+int32(uint32(h)>>8)&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(m6)
		iA = 4
		m7 = *(*int32)(unsafe.Add(a, _consts[26]))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7+int32(uint32(h)>>(uint(iA)%32))&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+iA))) = uint8(m8)
		m9 = *(*int32)(unsafe.Add(a, _consts[26]))
		na = int32(*(*uint8)(unsafe.Add(a, uint32(m9+h&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(na)
		L = e + 6
		goto h
	}
	nb = 85
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(nb)
	nc = 0
	nd = *(*int32)(unsafe.Add(a, _consts[26]))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(h)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ne)
	nf = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = 15
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf+int32(uint32(h)>>24)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ng)
	iB = 4
	nh = *(*int32)(unsafe.Add(a, _consts[26]))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+int32(uint32(h)>>20)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+iB))) = uint8(ni)
	nj = *(*int32)(unsafe.Add(a, _consts[26]))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj+int32(uint32(h)>>16)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(nk)
	nl = *(*int32)(unsafe.Add(a, _consts[26]))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl+int32(uint32(h)>>12)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(nm)
	nn = *(*int32)(unsafe.Add(a, _consts[26]))
	iC = 8
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn+int32(uint32(h)>>(uint(iC)%32))&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(no)
	np = *(*int32)(unsafe.Add(a, _consts[26]))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(np+int32(uint32(h)>>(uint(iB)%32))&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+iC))) = uint8(nq)
	nr = *(*int32)(unsafe.Add(a, _consts[26]))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+h&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(ns)
	L = e + 10
	goto h
eH:
	nt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bv = nt
	goto eK
eI:
	iF = 20
	goto eJ
eO:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	i = nv
	goto E
eN:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	i = nu
	goto E
eQ:
	switch i + -9 {
	case 0:
		goto e8
	case 1:
		goto e9
	default:
	case 4:
		goto fa
	}
	if uint32(i) < 32 {
		goto fb
	}
	if i != 127 {
		goto fc
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7864412
	iI = 4
	iJ = *(*int32)(unsafe.Add(a, _consts[26]))
	ny = int32(*(*int8)(unsafe.Add(a, uint32(iJ+int32(uint32(i)>>(uint(iI)%32))))))
	*(*uint16)(unsafe.Add(a, uint32(f+iI))) = uint16(ny)
	nz = int32(*(*int8)(unsafe.Add(a, uint32(iJ+i&15))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nz)
	N = f + 8
	goto g
fa:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7471196
	N = f + 4
	goto g
e9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7209052
	N = f + 4
	goto g
e8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7602268
	N = f + 4
	goto g
fc:
	if uint32(i) <= 126 {
		goto H
	}
	if 1114111 < uint32(i) {
		iK = 0
		goto fd
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[22]))))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(nA<<8|i&127<<1)+uint32(_consts[23]))))
	iK = nB
fd:
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<4)+uint32(_consts[24]))))
	if int32(uint32(nC)>>10)&1 != 0 {
		goto H
	}
	nD = 92
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(nD)
	if 255 < uint32(i) {
		goto fe
	}
	nE = 120
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nE)
	iL = 4
	iM = *(*int32)(unsafe.Add(a, _consts[26]))
	nF = int32(*(*int8)(unsafe.Add(a, uint32(iM+int32(uint32(i)>>(uint(iL)%32))))))
	*(*uint16)(unsafe.Add(a, uint32(f+iL))) = uint16(nF)
	nG = int32(*(*int8)(unsafe.Add(a, uint32(iM+i&15))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nG)
	N = f + 8
	goto g
H:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(i)
	N = f + 2
	goto g
fe:
	if !(65535 < uint32(i)) {
		nH = 117
		*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nH)
		iN = 4
		bw = *(*int32)(unsafe.Add(a, _consts[26]))
		iO = 12
		nI = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iO)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f+iN))) = uint16(nI)
		iP = 8
		dc = 15
		nJ = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iP)%32))&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nJ)
		nK = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iN)%32))&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+iP))) = uint16(nK)
		nL = int32(*(*int8)(unsafe.Add(a, uint32(bw+i&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(nL)
		N = f + iO
		goto g
	}
	nM = 85
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nM)
	iQ = 4
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	nN = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>28)))))
	*(*uint16)(unsafe.Add(a, uint32(f+iQ))) = uint16(nN)
	af = 15
	nO = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>24)&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nO)
	iR = 8
	iS = 20
	nP = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iS)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iR))) = uint16(nP)
	iT = 16
	nQ = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iT)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(nQ)
	iU = 12
	nR = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iU)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iU))) = uint16(nR)
	nS = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iR)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(nS)
	nT = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iQ)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iT))) = uint16(nT)
	nU = int32(*(*int8)(unsafe.Add(a, uint32(V+i&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+18))) = uint16(nU)
	N = f + iS
	goto g
aL:
	nV = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bx = nV
	goto aO
aM:
	iX = 20
	goto aN
aS:
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	g = nX
	goto m
aR:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	g = nW
	goto m
aU:
	switch g + -9 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
	case 4:
		goto fh
	}
	if uint32(g) < 32 {
		goto fi
	}
	if g != 127 {
		goto fj
	}
fi:
	*(*int64)(unsafe.Add(a, uint32(d))) = 515396075612
	i0 = *(*int32)(unsafe.Add(a, _consts[26]))
	nZ = int32(*(*int8)(unsafe.Add(a, uint32(i0+int32(uint32(g)>>4)))))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = nZ
	n0 = int32(*(*int8)(unsafe.Add(a, uint32(i0+g&15))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n0
	u = d + 16
	goto e
fh:
	*(*int64)(unsafe.Add(a, uint32(d))) = 489626271836
	u = d + 8
	goto e
fg:
	*(*int64)(unsafe.Add(a, uint32(d))) = 472446402652
	u = d + 8
	goto e
ff:
	*(*int64)(unsafe.Add(a, uint32(d))) = 498216206428
	u = d + 8
	goto e
fj:
	if !(126 < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		u = d + 4
		goto e
	}
	if 1114111 < uint32(g) {
		i1 = 0
		goto fk
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[22]))))
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(n1<<8|g&127<<1)+uint32(_consts[23]))))
	i1 = n2
fk:
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(i1<<4)+uint32(_consts[24]))))
	if int32(uint32(n3)>>10)&1 != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 92
	if 255 < uint32(g) {
		goto fm
	}
	i2 = 4
	*(*int32)(unsafe.Add(a, uint32(d+i2))) = 120
	i3 = *(*int32)(unsafe.Add(a, _consts[26]))
	n4 = int32(*(*int8)(unsafe.Add(a, uint32(i3+int32(uint32(g)>>(uint(i2)%32))))))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n4
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(i3+g&15))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n5
	u = d + 16
	goto e
fl:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	u = d + 4
	goto e
fm:
	if !(65535 < uint32(g)) {
		i4 = 4
		*(*int32)(unsafe.Add(a, uint32(d+i4))) = 117
		i5 = 8
		by = *(*int32)(unsafe.Add(a, _consts[26]))
		i6 = 12
		n6 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i6)%32))))))
		*(*int32)(unsafe.Add(a, uint32(d+i5))) = n6
		dg = 15
		n7 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i5)%32))&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+i6))) = n7
		n8 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i4)%32))&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+16))) = n8
		n9 = int32(*(*int8)(unsafe.Add(a, uint32(by+g&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+20))) = n9
		u = d + 24
		goto e
	}
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(d+i7))) = 85
	i8 = 8
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	i9 = 28
	oa = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i9)%32))))))
	*(*int32)(unsafe.Add(a, uint32(d+i8))) = oa
	ja = 12
	jb = 24
	ag = 15
	ob = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jb)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+ja))) = ob
	jc = 16
	jd = 20
	oc = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jd)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jc))) = oc
	od = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jc)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jd))) = od
	oe = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(ja)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jb))) = oe
	of = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i8)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+i9))) = of
	og = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i7)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = og
	oh = int32(*(*int8)(unsafe.Add(a, uint32(W+g&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = oh
	u = d + 40
	goto e
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, e1, b, bF, e2, bG, aY, e3, e4, e5, c, w, e6, e7, e8, e9 int32
	var l, H, bH, fa, fb, fc, fd, fe, ff, bI, fg, bJ, fh, fi, fj, fk int32
	var fl, ag, bK, fm, fn, fo, fp, fq, bL, bM, bN, ah, ai, fr, fs, bO int32
	var x, bP, bQ, bR, bS, aZ, bT, ft, bU, fu, aj, a0, bV, fv, fw, bW int32
	var bX, bY, fx, y, fy, fz, ak, fA, fB, bZ, b0, X, b1, b2, a1, b3 int32
	var fC, fD, b4, a2, o, b5, a3, a4, b6, b7, b8, b9, ca, fE, fF, cb int32
	var z, fG, fH, cc, a5, al, cd, ce, fI, I, cf, J, cg, ch, fJ, d int32
	var fK, am, fL, fM, fN, fO, fP, ci, fQ, cj, fR, fS, ck, fT, cl, cm int32
	var cn, a6, fU, fV, fW, co, an, ao, cp, cq, ap, fX, fY, cr, cs, ct int32
	var aq, ar, fZ, f0, cu, A, cv, cw, cx, cy, a7, cz, f1, cA, f2, as int32
	var a8, cB, f3, f4, cC, cD, cE, f5, B, f6, a9, f7, ba, K, f8, L int32
	var bb, at, cF, cG, j, f9, n, cH, N, cI, cJ, ga, e, gb, au, gc int32
	var gd, ge, gf, gg, cK, gh, cL, gi, gj, cM, gk, gl, gm, gn, gp, cN int32
	var gq, gr, bc, O, cO, cP, gs, f, gt, av, gu, gv, gw, gx, gy, cQ int32
	var gz, cR, gA, gB, cS, gC, gD, Y, gE, gF, gG, gH, gI, aw, gJ, gK int32
	var gL, bd, cT, gM, cU, gN, cV, ax, cW, cX, cY, gO, gP, gQ, cZ, be int32
	var c0, c1, gR, bf, P, bg, c2, gS, c3, gT, c4, ay, az, c5, c6, c7 int32
	var gU, gV, Z, aA, p, aa, aB, c8, c9, gW, gX, gY, da, gZ, g0, k int32
	var g, db, dc, bh, g1, g2, dd, g3, g4, g5, g6, g7, de, df, dg, aC int32
	var aD, g8, g9, dh, C, di, dj, dk, dl, bi, dm, ha, dn, hb, aE, bj int32
	var do, hc, hd, dp, dq, dr, he, D, hf, hg, aF, hh, hi, ds, dt, ab int32
	var du, dv, bk, dw, hj, hk, dx, bl, q, dy, bm, bn, dz, dA, dB, dC int32
	var dD, hl, hm, dE, E, hn, ho, dF, bo, aG, dG, dH, hp, Q, dI, R int32
	var dJ, dK, hq, h, hr, aH, hs, ht, hu, hv, hw, dL, hx, dM, hy, hz int32
	var dN, hA, hB, dO, dP, bp, hC, hD, hE, dQ, aI, dR, dS, dT, ac, dU int32
	var dV, dW, hF, hG, r, dX, bq, br, dY, dZ, d0, d1, d2, hH, hI, d3 int32
	var ad, hJ, hK, hL, d4, d5, hM, hN, hO, hP, hQ, d6, bs, d7, d8, hR int32
	var bt, hS, hT, aJ, d9, ea, eb, hU, hV, aK, aL, hW, hX, hY, ec, aM int32
	var hZ, h0, ed, bu, ee, aN, aO, h1, h2, ef, F, eg, eh, ei, ej, bv int32
	var ek, h3, el, h4, aP, bw, em, h5, h6, en, eo, ep, h7, G, h8, bx int32
	var h9, by, S, ia, T, bz, eq, aQ, er, ib, U, es, V, et, eu, ic int32
	var i, id, aR, ie, ig, ih, ii, ij, ev, ik, ew, il, im, ex, in, io int32
	var ey, ez, bA, ip, iq, ir, eA, aS, eB, eC, eD, is, it, iu, iv, iw int32
	var eE, bB, eF, eG, ix, bC, iy, iz, aT, eH, eI, eJ, iA, iB, ae, eK int32
	var aU, iC, iD, t, u, eL, aV, eM, eN, eO, af, eP, eQ, eR, iE, iF int32
	var s, eS, bD, bE, eT, eU, eV, eW, eX, iG, iH, eY, W, aW, eZ, e0 int32
	var v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fl, fx, fz, fB, fH, fP, fT, f5, f6, f7, f8, gg, gk, gy, gC, gH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, he, hg, hi, ho, hw, hA, h7, h8, h9, ia, ij, in, iD
	aX = 0
	e1 = m.G0
	b = e1 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	bF = b + 112
	e2 = m.G0
	bG = 16
	aY = e2 - bG
	m.G0 = aY
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bF
	e4 = Fn5582(m, e3, 16901738, 16963338, bF)
	a = m.M
	m.G0 = aY + bG
	if e4 < 0 {
		v = aX
		goto d
	}
	e5 = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	w = c + 41388
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	if e6 == 4 {
		goto N
	}
	e7 = Fn5066(m, w, 1589, w)
	a = m.M
	if e7 < 0 {
		v = e5
		goto d
	}
N:
	e8 = 0
	e9 = m.G0
	l = e9 - 32
	m.G0 = l
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	bH = H + 41388
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))))
	if fa == 4 {
		goto s
	}
	fb = Fn5066(m, bH, 1589, bH)
	a = m.M
	if 0 <= fb {
		goto s
	}
	ag = -1
k:
	m.G0 = l + 32
	if ag < 0 {
		v = e8
		goto d
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if l0 == 19619644 {
		v = bK
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = Fn614(m, fn, l0, fm)
	a = m.M
	switch fo + 1 {
	case 0:
		goto b
	case 1:
		goto O
	default:
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	fq = Fn2340(m, l0, fp, b+132)
	a = m.M
	if fq < 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL != 0 {
		a0 = bL
		goto P
	}
	bM = 0
	bN = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	if ai == bN {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))) = fs + -1
	Fn2386(m, ai)
	a = m.M
	x = ai
R:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+3836)))
	bR = bQ + 4
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aZ = x + -8
	*(*int32)(unsafe.Add(a, uint32(bS))) = aZ
	bT = x + -4
	ft = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS | ft&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(x+8))) = bM
	bU = bP + 3824
	fu = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fu + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bR))) = aZ
	aj = x
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	if aj == 0 {
		goto b
	}
	a0 = aj
P:
	bV = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if fv&2 != 0 {
		goto T
	}
	fw = *(*int32)(unsafe.Add(a, _consts[6]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = Fn9547(m, bW, 46)
	a = m.M
	if bX != 0 {
		goto U
	}
	bY = bW
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	fx = Fn4454(m, fw, 16827477, b)
	a = m.M
a:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aW == 0 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eZ {
		goto b
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e0
	if e0 != 0 {
		goto b
	}
	Fn2323(m, aW)
	a = m.M
b:
	v = 0
d:
	m.G0 = b + 144
	return v
s:
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ff
	bI = l2 << 2
	fg = *(*int32)(unsafe.Add(a, uint32(l+16+bI)))
	bJ = Fn613(m, l0, fg)
	a = m.M
	switch bJ + 1 {
	case 0:
		ag = bJ
		goto k
	case 1:
		goto W
	default:
	}
	ag = 0
	goto k
W:
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	fi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fj = Fn2857(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l))) = fk
	fl = Fn4454(m, fh, 16823777, l)
	a = m.M
	ag = -1
	goto k
g:
	eO = 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(af+eO)))
	eQ = 16
	eR = eP + eQ
	iE = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(iE) < uint32(eR) {
		goto X
	}
	iF = *(*int32)(unsafe.Add(a, uint32(af+12)))
	eT = af
	eU = eP
	eV = eR
	eW = iF
Y:
	*(*int32)(unsafe.Add(a, uint32(eT+4))) = eV
	eX = eW + eU
	if eX != 0 {
		goto Z
	}
aa:
	iG = Fn4493(m)
	a = m.M
	W = iG
ab:
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	*(*int32)(unsafe.Add(a, uint32(W+8))) = L
	*(*int32)(unsafe.Add(a, uint32(W+4))) = z
	v = W
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto g
	}
	Fn2323(m, aV)
	a = m.M
	goto g
ac:
	if bb == 0 {
		goto g
	}
	aV = bb
	goto t
O:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = Fn614(m, g4, l0, g3)
	a = m.M
	switch g5 + 1 {
	case 0:
		goto b
	case 1:
		goto ad
	default:
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	g7 = Fn2340(m, l0, g6, b+132)
	a = m.M
	if g7 < 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if de != 0 {
		bj = de
		goto ae
	}
	df = 0
	dg = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
	if aD == dg {
		goto af
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9]))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10]))) = g9 + -1
	Fn2386(m, aD)
	a = m.M
	C = aD
ag:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = 0
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	dj = *(*int32)(unsafe.Add(a, uint32(di+3836)))
	dk = dj + 4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bi = C + -8
	*(*int32)(unsafe.Add(a, uint32(dl))) = bi
	dm = C + -4
	ha = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl | ha&3
	*(*int32)(unsafe.Add(a, uint32(C+16))) = df
	*(*int32)(unsafe.Add(a, uint32(C+8))) = df
	dn = di + 3824
	hb = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = hb + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk))) = bi
	aE = C
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto b
	}
	bj = aE
ae:
	do = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if hc&2 != 0 {
		goto ai
	}
	hd = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = Fn9547(m, dp, 46)
	a = m.M
	if dq != 0 {
		goto aj
	}
	dr = dp
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	he = Fn4454(m, hd, 16827370, b+64)
	a = m.M
	goto a
al:
	aj = bN
	goto S
Q:
	bO = Fn4588(m, 19608672)
	a = m.M
	if bO == 0 {
		goto al
	}
	x = bO
	goto R
T:
	y = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if uint32(y) < 1073741825 {
		goto am
	}
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	fz = Fn1228(m, fy)
	a = m.M
	goto a
U:
	bY = bX + 1
	goto V
am:
	if y != 0 {
		goto an
	}
	ak = 0
ao:
	if !(uint32(ak) < 4294967284) {
		fA = *(*int32)(unsafe.Add(a, _consts[0]))
		fB = Fn1228(m, fA)
		a = m.M
		goto a
	}
	bZ = ak + 12
	b0 = 4
	X = *(*int32)(unsafe.Add(a, uint32(l1+b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(X+b0)))
	b2 = ak + 19
	a1 = b2 & -8
	b3 = b1 + a1
	fC = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fC) < uint32(b3) {
		goto ap
	}
	fD = *(*int32)(unsafe.Add(a, uint32(X+12)))
	b6 = X
	b7 = b1
	b8 = b3
	b9 = fD
aq:
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = b8
	ca = b9 + b7
	if ca != 0 {
		goto ar
	}
as:
	fE = Fn4493(m)
	a = m.M
	z = fE
at:
	if z != 0 {
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	fH = Fn1228(m, fG)
	a = m.M
	goto a
an:
	ak = y<<2 + -4
	goto ao
au:
	if bZ == 0 {
		goto av
	}
	base.MemoryFill(m, z, int32(0), bZ)
av:
	cc = z + 8
	*(*int32)(unsafe.Add(a, uint32(z+4))) = cc
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto aw
	}
	al = 0
	cd = a5
	ce = y
ax:
	fI = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	I = *(*int32)(unsafe.Add(a, uint32(fI+al)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cf + 1
ay:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, uint32(J+788)))
	if uint32(cg) <= uint32(b) {
		goto u
	}
	if uint32(b) < uint32(cg+-16384) {
		goto u
	}
	ch = 16910085
	fJ = m.G0
	d = fJ - 112
	m.G0 = d
	fK = *(*int32)(unsafe.Add(a, uint32(J+792)))
	if uint32(d) < uint32(fK) {
		goto az
	}
	am = J + 44
	fL = *(*int32)(unsafe.Add(a, uint32(am)))
	if fL != 0 {
		cj = 0
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	fM = *(*int32)(unsafe.Add(a, uint32(J+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ch
	fN = base.I32_div_s(fM-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fN
	fO = *(*int32)(unsafe.Add(a, _consts[15]))
	fP = Fn4459(m, J, fO, 16832682, d+16)
	a = m.M
	ci = -1
	fQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fQ + ci
	cj = ci
aA:
	m.G0 = d + 112
	if cj != 0 {
		goto a
	}
u:
	cl = Fn3828(m, w, I, b+140, l1)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto v
	}
	Fn2323(m, I)
	a = m.M
v:
	if cl != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fU = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if y == fU {
		goto aB
	}
	fV = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, fV, 16857925)
	a = m.M
	goto a
ar:
	fF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(fF+8)))
	if cb == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = cb
aC:
	z = ca
	goto at
ap:
	b4 = 8192
	if uint32(b2) < uint32(b4) {
		goto aD
	}
	a2 = a1
aE:
	o = Fn2579(m, a2+16)
	a = m.M
	if o == 0 {
		goto as
	}
	b5 = 8
	*(*int32)(unsafe.Add(a, uint32(o+b5))) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	a3 = o + 16
	*(*int32)(unsafe.Add(a, uint32(o+12))) = a3
	*(*int32)(unsafe.Add(a, uint32(X+b5))) = o
	a4 = (o+23)&-8 - a3
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a4
	b6 = o
	b7 = a4
	b8 = a4 + a1
	b9 = a3
	goto aq
aD:
	a2 = b4
	goto aE
h:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	fY = Fn2340(m, l0, fX, b+132)
	a = m.M
	if fY < 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cr != 0 {
		a8 = cr
		goto aF
	}
	cs = 0
	ct = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	if ar == ct {
		goto aG
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10]))) = f0 + -1
	Fn2386(m, ar)
	a = m.M
	A = ar
aH:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 0
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+3836)))
	cx = cw + 4
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a7 = A + -8
	*(*int32)(unsafe.Add(a, uint32(cy))) = a7
	cz = A + -4
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy | f1&3
	*(*int32)(unsafe.Add(a, uint32(A+16))) = cs
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cs
	cA = cv + 3824
	f2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = a7
	as = A
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if as == 0 {
		goto b
	}
	a8 = as
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+87))))
	if f3&2 != 0 {
		goto aJ
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[6]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	cD = Fn9547(m, cC, 46)
	a = m.M
	if cD != 0 {
		goto aK
	}
	cE = cC
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	f5 = Fn4454(m, f4, 16829774, b+16)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		ap = ao
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		ap = ao
		goto h
	}
	Fn2323(m, an)
	a = m.M
	ap = ao
	goto h
aw:
	if a5 == 0 {
		ap = aX
		goto h
	}
	an = a5
	ao = aX
	goto w
az:
	fR = *(*int32)(unsafe.Add(a, uint32(J+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ch
	fS = base.I32_div_s(fR-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	ck = d + 32
	fT = Fn9512(m, ck, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(cc+al))) = fW
	co = ce + -1
	if co != 0 {
		al = al + 4
		cd = a6
		ce = co
		goto ax
	}
	an = a6
	ao = cl
	goto w
aM:
	as = ct
	goto aI
aG:
	cu = Fn4588(m, 19608672)
	a = m.M
	if cu == 0 {
		goto aM
	}
	A = cu
	goto aH
aJ:
	B = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if uint32(B) < 1073741825 {
		goto aN
	}
	f6 = Fn4493(m)
	a = m.M
	L = 0
l:
	if L == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B < 1 {
		goto ac
	}
	at = 0
	cF = bb
	cG = B
	j = ap
aO:
	f9 = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	n = *(*int32)(unsafe.Add(a, uint32(f9+at)))
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cH + 1
aP:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(N+788)))
	if uint32(cI) <= uint32(b) {
		goto x
	}
	if uint32(b) < uint32(cI+-16384) {
		goto x
	}
	cJ = 16910085
	ga = m.G0
	e = ga - 112
	m.G0 = e
	gb = *(*int32)(unsafe.Add(a, uint32(N+792)))
	if uint32(e) < uint32(gb) {
		goto aQ
	}
	au = N + 44
	gc = *(*int32)(unsafe.Add(a, uint32(au)))
	if gc != 0 {
		cL = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	gd = *(*int32)(unsafe.Add(a, uint32(N+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cJ
	ge = base.I32_div_s(gd-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, _consts[15]))
	gg = Fn4459(m, N, gf, 16832682, e+16)
	a = m.M
	cK = -1
	gh = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gh + cK
	cL = cK
aR:
	m.G0 = e + 112
	if cL != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if n != 19619644 {
		goto aS
	}
	k = 1
	g = 0
c:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		goto y
	}
	Fn2323(m, n)
	a = m.M
y:
	if k == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g1 = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if B == g1 {
		goto aT
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, g2, 16860264)
	a = m.M
	goto a
aK:
	cE = cD + 1
	goto aL
aN:
	if B != 0 {
		goto aU
	}
	a9 = 0
aV:
	if !(uint32(a9) < 4294967284) {
		f7 = Fn4493(m)
		a = m.M
		L = 0
		goto l
	}
	ba = a9 + 12
	K = Fn5197(m, l1, ba)
	a = m.M
	if K != 0 {
		goto aW
	}
	f8 = Fn4493(m)
	a = m.M
	L = 0
	goto l
aU:
	a9 = B<<2 + -4
	goto aV
aW:
	if ba == 0 {
		goto aX
	}
	base.MemoryFill(m, K, int32(0), ba)
aX:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = K + 8
	*(*int32)(unsafe.Add(a, uint32(K))) = B
	L = K
	goto l
aQ:
	gi = *(*int32)(unsafe.Add(a, uint32(N+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cJ
	gj = base.I32_div_s(gi-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	cM = e + 32
	gk = Fn9512(m, cM, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gl = 0
	gm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = Fn614(m, gn, n, gm)
	a = m.M
	switch gp + 1 {
	case 0:
		k = gl
		g = j
		goto c
	case 1:
		goto aY
	default:
	}
	cN = 0
	gq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	gr = Fn2340(m, n, gq, b+140)
	a = m.M
	if gr < cN {
		k = cN
		g = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bc != 0 {
		goto aZ
	}
	da = 16892421
a0:
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, g0, da)
	a = m.M
	k = gZ
	g = j
	goto c
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[6]))
	gY = Fn4454(m, gX, 16959246, b+48)
	a = m.M
	k = gW
	g = j
	goto c
aZ:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*int32)(unsafe.Add(a, uint32(O+788)))
	if uint32(cO) <= uint32(b) {
		Y = bc
		goto z
	}
	if uint32(b) < uint32(cO+-16384) {
		Y = bc
		goto z
	}
	cP = 16909948
	gs = m.G0
	f = gs - 112
	m.G0 = f
	gt = *(*int32)(unsafe.Add(a, uint32(O+792)))
	if uint32(f) < uint32(gt) {
		goto a1
	}
	av = O + 44
	gu = *(*int32)(unsafe.Add(a, uint32(av)))
	if gu != 0 {
		cR = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	gv = *(*int32)(unsafe.Add(a, uint32(O+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cP
	gw = base.I32_div_s(gv-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gw
	gx = *(*int32)(unsafe.Add(a, _consts[15]))
	gy = Fn4459(m, O, gx, 16832682, f+16)
	a = m.M
	cQ = -1
	gz = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = gz + cQ
	cR = cQ
a2:
	m.G0 = f + 112
	if cR != 0 {
		p = j
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = gD
z:
	gE = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+87))))
	if gF&1 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	gG = *(*int32)(unsafe.Add(a, _consts[3]))
	gH = Fn4454(m, gG, 16962100, b+32)
	a = m.M
	p = j
f:
	aa = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB == aa {
		k = aa
		g = p
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		k = aa
		g = p
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		k = aa
		g = p
		goto c
	}
	Fn2323(m, aB)
	a = m.M
	k = aa
	g = p
	goto c
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(O+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cP
	gB = base.I32_div_s(gA-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = gB
	cS = f + 32
	gC = Fn9512(m, cS, 80, 16832638, f)
	a = m.M
	Fn5245(m, 16868904, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gI = m.G0
	aw = gI - 16
	m.G0 = aw
	gJ = Fn1789(m, Y, aw+12)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if gK == 0 {
		bd = gJ
		goto a4
	}
	gL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gL, 16788227)
	a = m.M
	bd = -1
a4:
	m.G0 = aw + 16
	if bd != -1 {
		goto a5
	}
	cT = 0
	gM = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(gM+88)))
	if cU == cT {
		cV = cT
		goto a6
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = gN
a6:
	if cV != 0 {
		p = j
		goto f
	}
a5:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cX
	if cX != 0 {
		goto m
	}
	Fn2323(m, ax)
	a = m.M
m:
	cY = 0
	gO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	gP = Fn2340(m, n, gO, b+140)
	a = m.M
	if gP < cY {
		k = cY
		g = j
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gQ == 0 {
		da = 16892469
		goto a0
	}
	cZ = 0
	be = m.G0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+788)))
	if uint32(c1) <= uint32(be) {
		bf = cZ
		goto A
	}
	if uint32(be) < uint32(c1+-16384) {
		bf = cZ
		goto A
	}
	gR = Fn4010(m, c0, 16909948)
	a = m.M
	bf = base.B2i32(gR != 0)
A:
	m.G0 = be
	if bf != 0 {
		p = j
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bg = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if c2 == 19646544 {
		goto B
	}
	if c2 == 19575216 {
		goto B
	}
	gS = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, gS, 16835331)
	a = m.M
	ay = -1
n:
	if ay != 0 {
		p = j
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto o
	}
	Fn2323(m, az)
	a = m.M
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c7 != 0 {
		goto a7
	}
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, gV, 16892382)
	a = m.M
	aA = gU
C:
	if aA != 0 {
		k = 1
		g = aA
		goto c
	}
	p = 0
	goto f
B:
	if P == 19619644 {
		c3 = 0
		*(*int32)(unsafe.Add(a, uint32(bg))) = c3
		ay = c3
		goto n
	}
	gT = Fn5198(m, l1, P)
	a = m.M
	if !(0 <= gT) {
		*(*int32)(unsafe.Add(a, uint32(bg))) = 0
		ay = -1
		goto n
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c4 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(bg))) = P
	ay = 0
	goto n
a7:
	Z = Fn5197(m, l1, 12)
	a = m.M
	if Z == 0 {
		aA = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = c7
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = bd
	aA = Z
	goto C
aT:
	*(*int32)(unsafe.Add(a, uint32(L+8+at))) = g
	dd = cG + -1
	if dd != 0 {
		at = at + 4
		cF = bh
		cG = dd
		j = g
		goto aO
	}
	aV = bh
	goto t
ad:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	hL = Fn614(m, hK, l0, hJ)
	a = m.M
	switch hL + 1 {
	case 0:
		goto b
	case 1:
		goto a9
	default:
	}
	d4 = 0
	d5 = -1
	hM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	hN = Fn2340(m, l0, hM, b+132)
	a = m.M
	if hN < d4 {
		t = d5
		u = d4
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if hO != 0 {
		goto ba
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, hQ, 16862821)
	a = m.M
	t = d5
	u = hP
e:
	if t != 0 {
		goto bb
	}
	eL = u
bc:
	v = eL
	goto d
bd:
	aE = dg
	goto ah
af:
	dh = Fn4588(m, 19608672)
	a = m.M
	if dh == 0 {
		goto bd
	}
	C = dh
	goto ag
ai:
	D = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if uint32(D) < 1073741825 {
		goto be
	}
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	hg = Fn1228(m, hf)
	a = m.M
	goto a
aj:
	dr = dq + 1
	goto ak
be:
	if D != 0 {
		goto bf
	}
	aF = 0
bg:
	if !(uint32(aF) < 4294967284) {
		hh = *(*int32)(unsafe.Add(a, _consts[0]))
		hi = Fn1228(m, hh)
		a = m.M
		goto a
	}
	ds = aF + 12
	dt = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1+dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ab+dt)))
	dv = aF + 19
	bk = dv & -8
	dw = du + bk
	hj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(hj) < uint32(dw) {
		goto bh
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	dz = ab
	dA = du
	dB = dw
	dC = hk
bi:
	*(*int32)(unsafe.Add(a, uint32(dz+4))) = dB
	dD = dC + dA
	if dD != 0 {
		goto bj
	}
bk:
	hl = Fn4493(m)
	a = m.M
	E = hl
bl:
	if E != 0 {
		goto bm
	}
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	ho = Fn1228(m, hn)
	a = m.M
	goto a
bf:
	aF = D<<2 + -4
	goto bg
bm:
	if ds == 0 {
		goto bn
	}
	base.MemoryFill(m, E, int32(0), ds)
bn:
	dF = E + 8
	*(*int32)(unsafe.Add(a, uint32(E+4))) = dF
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto bo
	}
	aG = 0
	dG = bo
	dH = D
bp:
	hp = *(*int32)(unsafe.Add(a, uint32(dG+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(hp+aG)))
	dI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI + 1
bq:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, uint32(R+788)))
	if uint32(dJ) <= uint32(b) {
		goto D
	}
	if uint32(b) < uint32(dJ+-16384) {
		goto D
	}
	dK = 16909701
	hq = m.G0
	h = hq - 112
	m.G0 = h
	hr = *(*int32)(unsafe.Add(a, uint32(R+792)))
	if uint32(h) < uint32(hr) {
		goto br
	}
	aH = R + 44
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if hs != 0 {
		dM = 0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	ht = *(*int32)(unsafe.Add(a, uint32(R+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dK
	hu = base.I32_div_s(ht-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hu
	hv = *(*int32)(unsafe.Add(a, _consts[15]))
	hw = Fn4459(m, R, hv, 16832682, h+16)
	a = m.M
	dL = -1
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = hx + dL
	dM = dL
bs:
	m.G0 = h + 112
	if dM != 0 {
		goto a
	}
D:
	hB = Fn3828(m, w, Q, b+140, l1)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto E
	}
	Fn2323(m, Q)
	a = m.M
E:
	if hB != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hC = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if D == hC {
		goto bt
	}
	hD = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, hD, 16857816)
	a = m.M
	goto a
bj:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(hm+8)))
	if dE == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = dE
bu:
	E = dD
	goto bl
bh:
	dx = 8192
	if uint32(dv) < uint32(dx) {
		goto bv
	}
	bl = bk
bw:
	q = Fn2579(m, bl+16)
	a = m.M
	if q == 0 {
		goto bk
	}
	dy = 8
	*(*int32)(unsafe.Add(a, uint32(q+dy))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	bm = q + 16
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bm
	*(*int32)(unsafe.Add(a, uint32(ab+dy))) = q
	bn = (q+23)&-8 - bm
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bn
	dz = q
	dA = bn
	dB = bn + bk
	dC = bm
	goto bi
bv:
	bl = dx
	goto bw
i:
	dT = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l1+dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(ac+dT)))
	dV = 16
	dW = dU + dV
	hF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(hF) < uint32(dW) {
		goto bx
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dY = ac
	dZ = dU
	d0 = dW
	d1 = hG
by:
	*(*int32)(unsafe.Add(a, uint32(dY+4))) = d0
	d2 = d1 + dZ
	if d2 != 0 {
		goto bz
	}
bA:
	hH = Fn4493(m)
	a = m.M
	ad = hH
bB:
	if ad == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = E
	v = ad
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto i
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto i
	}
	Fn2323(m, aI)
	a = m.M
	goto i
bo:
	if bo == 0 {
		goto i
	}
	aI = bo
	goto F
br:
	hy = *(*int32)(unsafe.Add(a, uint32(R+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dK
	hz = base.I32_div_s(hy-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h))) = hz
	dN = h + 32
	hA = Fn9512(m, dN, 80, 16832638, h)
	a = m.M
	Fn5245(m, 16868904, dN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(dF+aG))) = hE
	dQ = dH + -1
	if dQ != 0 {
		aG = aG + 4
		dG = bp
		dH = dQ
		goto bp
	}
	aI = bp
	goto F
bz:
	hI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(hI+8)))
	if d3 == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = d3
bC:
	ad = d2
	goto bB
bx:
	r = Fn2579(m, 8208)
	a = m.M
	if r == 0 {
		goto bA
	}
	dX = 8
	*(*int32)(unsafe.Add(a, uint32(r+dX))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 8192
	bq = r + 16
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bq
	*(*int32)(unsafe.Add(a, uint32(ac+dX))) = r
	br = (r+23)&-8 - bq
	*(*int32)(unsafe.Add(a, uint32(r+4))) = br
	dY = r
	dZ = br
	d0 = br + dV
	d1 = bq
	goto by
a9:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = Fn614(m, hX, l0, hW)
	a = m.M
	switch hY + 1 {
	case 0:
		goto b
	case 1:
		goto bD
	default:
	}
	ec = 0
	aM = -1
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	h0 = Fn2340(m, l0, hZ, b+132)
	a = m.M
	if h0 < ec {
		t = aM
		u = ec
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ed != 0 {
		bw = ed
		goto bE
	}
	bu = 0
	ee = 0
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	if aO == ee {
		goto bF
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9]))) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[10]))) = h2 + -1
	Fn2386(m, aO)
	a = m.M
	F = aO
bG:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = 0
	eg = *(*int32)(unsafe.Add(a, _consts[8]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+3836)))
	ei = eh + 4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bv = F + -8
	*(*int32)(unsafe.Add(a, uint32(ej))) = bv
	ek = F + -4
	h3 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ej | h3&3
	*(*int32)(unsafe.Add(a, uint32(F+16))) = bu
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bu
	el = eg + 3824
	h4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = h4 + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eh
	*(*int32)(unsafe.Add(a, uint32(ei))) = bv
	aP = F
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	if aP == 0 {
		t = aM
		u = bu
		goto e
	}
	bw = aP
bE:
	em = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if h5&2 != 0 {
		goto bI
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[6]))
	en = *(*int32)(unsafe.Add(a, uint32(em+12)))
	eo = Fn9547(m, en, 46)
	a = m.M
	if eo != 0 {
		goto bJ
	}
	ep = en
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	h7 = Fn4454(m, h6, 16829831, b+80)
	a = m.M
	goto a
ba:
	d6 = 0
	bs = m.G0
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+788)))
	if uint32(d8) <= uint32(bs) {
		bt = d6
		goto G
	}
	if uint32(bs) < uint32(d8+-16384) {
		bt = d6
		goto G
	}
	hR = Fn4010(m, d7, 16908983)
	a = m.M
	bt = base.B2i32(hR != 0)
G:
	m.G0 = bs
	if bt != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = Fn3831(m, w, hS, b+140, l1)
	a = m.M
	if hT != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aJ == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ea
	if ea != 0 {
		goto p
	}
	Fn2323(m, aJ)
	a = m.M
p:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eb != 0 {
		goto bL
	}
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hV, 16862781)
	a = m.M
	aL = hU
H:
	if aL == 0 {
		goto a
	}
	t = 0
	u = aL
	goto e
bL:
	aK = Fn5197(m, l1, 12)
	a = m.M
	if aK == 0 {
		aL = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 3
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = eb
	aL = aK
	goto H
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	iC = *(*int32)(unsafe.Add(a, _consts[6]))
	iD = Fn4454(m, iC, 16959292, b+96)
	a = m.M
	goto a
bM:
	aP = ee
	goto bH
bF:
	ef = Fn4588(m, 19608672)
	a = m.M
	if ef == 0 {
		goto bM
	}
	F = ef
	goto bG
bI:
	G = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	if uint32(G) < 1073741825 {
		goto bN
	}
	h8 = Fn4493(m)
	a = m.M
	T = 0
q:
	if T == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G < 1 {
		goto bO
	}
	eq = bz
	aQ = 0
	er = G
bP:
	ib = *(*int32)(unsafe.Add(a, uint32(eq+12)))
	U = *(*int32)(unsafe.Add(a, uint32(ib+aQ)))
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = es + 1
bQ:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	et = *(*int32)(unsafe.Add(a, uint32(V+788)))
	if uint32(et) <= uint32(b) {
		goto I
	}
	if uint32(b) < uint32(et+-16384) {
		goto I
	}
	eu = 16910017
	ic = m.G0
	i = ic - 112
	m.G0 = i
	id = *(*int32)(unsafe.Add(a, uint32(V+792)))
	if uint32(i) < uint32(id) {
		goto bR
	}
	aR = V + 44
	ie = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ie != 0 {
		ew = 0
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	ig = *(*int32)(unsafe.Add(a, uint32(V+784)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = eu
	ih = base.I32_div_s(ig-i, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ih
	ii = *(*int32)(unsafe.Add(a, _consts[15]))
	ij = Fn4459(m, V, ii, 16832682, i+16)
	a = m.M
	ev = -1
	ik = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ik + ev
	ew = ev
bS:
	m.G0 = i + 112
	if ew != 0 {
		goto a
	}
I:
	io = Fn3831(m, w, U, b+136, l1)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto J
	}
	Fn2323(m, U)
	a = m.M
J:
	if io != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ip = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	if G == ip {
		goto bT
	}
	iq = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, iq, 16860322)
	a = m.M
	goto a
bJ:
	ep = eo + 1
	goto bK
bN:
	if G != 0 {
		goto bU
	}
	bx = 0
bV:
	if !(uint32(bx) < 4294967284) {
		h9 = Fn4493(m)
		a = m.M
		T = 0
		goto q
	}
	by = bx + 12
	S = Fn5197(m, l1, by)
	a = m.M
	if S != 0 {
		goto bW
	}
	ia = Fn4493(m)
	a = m.M
	T = 0
	goto q
bU:
	bx = G<<2 + -4
	goto bV
bW:
	if by == 0 {
		goto bX
	}
	base.MemoryFill(m, S, int32(0), by)
bX:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = S + 8
	*(*int32)(unsafe.Add(a, uint32(S))) = G
	T = S
	goto q
j:
	eD = 0
	is = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	it = Fn2340(m, l0, is, b+132)
	a = m.M
	if it < eD {
		t = aM
		u = eD
		goto e
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iu != 0 {
		goto bY
	}
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, iw, 16894523)
	a = m.M
	t = aM
	u = iv
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eC
	if eC != 0 {
		goto j
	}
	Fn2323(m, aS)
	a = m.M
	goto j
bO:
	if bz == 0 {
		goto j
	}
	aS = bz
	goto K
bR:
	il = *(*int32)(unsafe.Add(a, uint32(V+784)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eu
	im = base.I32_div_s(il-i, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(i))) = im
	ex = i + 32
	in = Fn9512(m, ex, 80, 16832638, i)
	a = m.M
	Fn5245(m, 16868904, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(T+8+aQ))) = ir
	eA = er + -1
	if eA != 0 {
		eq = bA
		aQ = aQ + 4
		er = eA
		goto bP
	}
	aS = bA
	goto K
bY:
	eE = 0
	bB = m.G0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+788)))
	if uint32(eG) <= uint32(bB) {
		bC = eE
		goto L
	}
	if uint32(bB) < uint32(eG+-16384) {
		bC = eE
		goto L
	}
	ix = Fn4010(m, eF, 16910017)
	a = m.M
	bC = base.B2i32(ix != 0)
L:
	m.G0 = bB
	if bC != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iz = Fn3831(m, w, iy, b+140, l1)
	a = m.M
	if iz != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eI
	if eI != 0 {
		goto r
	}
	Fn2323(m, aT)
	a = m.M
r:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eJ != 0 {
		goto bZ
	}
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, iB, 16894478)
	a = m.M
	aU = iA
M:
	if aU != 0 {
		t = 0
		u = aU
		goto e
	}
	goto a
bZ:
	ae = Fn5197(m, l1, 12)
	a = m.M
	if ae == 0 {
		aU = 0
		goto M
	}
	eK = 4
	*(*int32)(unsafe.Add(a, uint32(ae))) = eK
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = eJ
	*(*int32)(unsafe.Add(a, uint32(ae+eK))) = T
	aU = ae
	goto M
bb:
	eL = 0
	goto bc
Z:
	iH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(iH+8)))
	if eY == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = eY
b0:
	W = eX
	goto ab
X:
	s = Fn2579(m, 8208)
	a = m.M
	if s == 0 {
		goto aa
	}
	eS = 8
	*(*int32)(unsafe.Add(a, uint32(s+eS))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 8192
	bD = s + 16
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bD
	*(*int32)(unsafe.Add(a, uint32(af+eS))) = s
	bE = (s+23)&-8 - bD
	*(*int32)(unsafe.Add(a, uint32(s+4))) = bE
	eT = s
	eU = bE
	eV = bE + eQ
	eW = bD
	goto Y
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cU, c, f, l, cV, cW, cX, n, cY, aG, aH, cZ, c0, c1, aI, c2 int32
	var c3, c4, g, aJ, c5, e, h, aK, c6, s, aL, c7, c8, c9, da, db int32
	var W, dc, dd, aM, de, t, aN, aO, df, dg, dh, X, di, u, aP, dj int32
	var aQ, dk, aR, dl, Y, dm, dn, do, aS, aT, aU, aV, dp, dq, dr, ds int32
	var dt, du, aW, v, i, dv, dw, dx, dy, aX, Z, aY, aZ, dz, a0, a1 int32
	var dA, a2, dB, dC, w, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aa int32
	var dN, dO, dP, dQ, dR, dS, ab, j, dT, a3, a4, dU, a5, dV, dW, a6 int32
	var a7, a8, ac, a9, ba, dX, dY, ad, bb, bc, bd, ae, x, dZ, be, af int32
	var bf, bg, d0, bh, bi, d1, bj, d2, d3, y, z, d4, bk, ag, bl, bm int32
	var d5, bn, bo, d6, bp, d7, d8, A, B, bq, br, bs, ah, bt, ai, d9 int32
	var ea, eb, ec, C, ed, aj, bu, bv, ee, bw, ef, bx, by, eg, bz, ak int32
	var eh, ei, o, ej, ek, D, bA, bB, bC, al, bD, am, el, em, en, eo int32
	var E, ep, an, bE, bF, eq, bG, er, bH, bI, es, bJ, ao, et, eu, p int32
	var ev, ew, F, bK, bL, bM, ap, bN, aq, ex, ey, ez, eA, G, eB, ar int32
	var bO, bP, eC, bQ, eD, bR, bS, eE, bT, as, eF, eG, q, eH, eI, at int32
	var H, bU, bV, bW, au, bX, av, eJ, eK, eL, eM, I, eN, aw, bY, bZ int32
	var eO, b0, eP, b1, b2, eQ, b3, ax, eR, eS, r, eT, eU, b4, eV, b5 int32
	var eW, eX, eY, eZ, e0, k, b6, e1, e2, b7, e3, e4, e5, e6, b8, ay int32
	var b9, ca, e7, cb, cc, e8, cd, e9, fa, J, fb, fc, fd, fe, K, ff int32
	var ce, az, cf, cg, fg, ch, ci, fh, cj, fi, fj, L, N, ck, fk, aA int32
	var cl, fl, fm, fn, cm, cn, fo, aB, co, fp, fq, O, fr, cp, aC, cq int32
	var cr, fs, cs, ct, ft, cu, fu, fv, P, Q, fw, cv, aD, cw, cx, fx int32
	var cy, cz, fy, cA, fz, fA, R, cB, fB, fC, cC, fD, cD, fE, fF, cE int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, cF, fP, cG, fQ, cH, fR, S int32
	var fS, cI, aE, cJ, cK, fT, cL, cM, fU, cN, fV, fW, T, U, fX, cO int32
	var aF, cP, cQ, fY, cR, cS, fZ, cT, f0, f1, V, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, b, d int32
	_, _, _, _, _, _, _, _ = cX, c1, c4, da, de, dh, do, dt
	cU = m.G0
	c = cU - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if f <= l {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = Fn4454(m, cW, 16923099, c)
	a = m.M
	d = cV
b:
	m.G0 = c + 80
	return d
X:
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if -1 < f {
		goto z
	}
	if l == f {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aH = cY
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = Fn4454(m, c0, 16923031, c+64)
	a = m.M
	d = cZ
	goto b
A:
	if l != f {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if n <= aI {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	c4 = Fn4454(m, c3, 16906870, c+16)
	a = m.M
	d = c2
	goto b
z:
	if -1 < n {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if n == aG {
		goto A
	}
	aH = aG
	goto Y
B:
	g = 0
	aJ = 16861844
	c5 = m.G0
	e = c5 - 112
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(aK) <= uint32(e) {
		W = g
		goto C
	}
	if uint32(e) < uint32(aK+-16384) {
		W = g
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(e) < uint32(c6) {
		goto Z
	}
	s = h + 44
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ
	c8 = base.I32_div_s(c7-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, _consts[15]))
	da = Fn4459(m, h, c9, 16832682, e+16)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = db + -1
aa:
	W = base.B2i32(aL == 0)
C:
	m.G0 = e + 112
	if W != 0 {
		d = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 28 < uint32(t) {
		goto D
	}
	aN = int32(1) << (uint(t) % 32)
	if aN&436207616 != 0 {
		goto E
	}
	if aN&25165824 == 0 {
		goto ab
	}
	aT = 12
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	if aU == l1 {
		goto ad
	}
	aV = 2
	dp = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(aV)%32))+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(aV)%32))+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dq
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[3]))
	dt = Fn4454(m, ds, 16931930, c+48)
	a = m.M
	d = dr
	goto b
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	dd = base.I32_div_s(dc-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	aM = e + 32
	de = Fn9512(m, aM, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	v = 1
	switch aW + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto al
	case 8:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 13:
		goto ar
	case 14:
		goto as
	case 15:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	case 18:
		goto aw
	case 19:
		goto ax
	case 20:
		goto ay
	case 21:
		goto az
	case 22:
		goto aA
	case 23:
		goto aB
	case 24:
		goto aC
	case 25:
		b = v
		goto a
	case 26:
		goto aD
	case 27:
		goto aE
	case 28:
		goto aF
	default:
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, f9, 16862704)
	a = m.M
	b = f8
a:
	d = b
	goto b
E:
	aT = 8
	goto ac
aG:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	di = m.G0
	u = di - 16
	m.G0 = u
	aP = 16896318
	dj = Fn3447(m, X, aP)
	a = m.M
	if dj != 0 {
		Y = aP
		goto g
	}
	aQ = 16885565
	dk = Fn3447(m, X, aQ)
	a = m.M
	if dk != 0 {
		Y = aQ
		goto g
	}
	aR = 16891682
	dl = Fn3447(m, X, aR)
	a = m.M
	if dl != 0 {
		Y = aR
		goto g
	}
	aS = 1
aH:
	m.G0 = u + 16
	if aS == 0 {
		d = g
		goto b
	}
	goto E
D:
	if l1 == 1 {
		aW = t
		goto F
	}
	if l1 == 3 {
		goto aI
	}
	aO = 16892364
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = Fn4454(m, dg, 16783871, c+32)
	a = m.M
	d = df
	goto b
ab:
	if t == 26 {
		goto aG
	}
	goto D
aI:
	aO = 16869661
	goto aJ
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	do = Fn4454(m, dn, 16791590, u)
	a = m.M
	aS = dm
	goto aH
ad:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = du
	goto F
af:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == 26 {
		goto aK
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, f5, 16899010)
	a = m.M
	d = f4
	goto b
aE:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U != 0 {
		goto aL
	}
	V = 1
h:
	b = V
	goto a
aD:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S != 0 {
		goto aM
	}
	T = 1
i:
	b = T
	goto a
aF:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cF == 0 {
		goto G
	}
	fP = Fn3896(m, cF, 1)
	a = m.M
	if fP != 0 {
		goto G
	}
	b = 0
	goto a
aC:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fO = Fn3896(m, fN, l1)
	a = m.M
	b = fO
	goto a
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fK = Fn3896(m, fJ, 1)
	a = m.M
	if fK != 0 {
		goto aN
	}
	b = 0
	goto a
aA:
	fH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fI = Fn3896(m, fH, 1)
	a = m.M
	b = fI
	goto a
aw:
	cD = 1
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fF = Fn3896(m, fE, cD)
	a = m.M
	if fF == 0 {
		d = g
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cE == 0 {
		b = cD
		goto a
	}
	fG = Fn3896(m, cE, 1)
	a = m.M
	b = fG
	goto a
av:
	cB = 1
	fB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fC = Fn3896(m, fB, cB)
	a = m.M
	if fC == 0 {
		d = g
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cC == 0 {
		b = cB
		goto a
	}
	fD = Fn3896(m, cC, 1)
	a = m.M
	b = fD
	goto a
ay:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 0 {
		goto aO
	}
	R = 1
j:
	b = R
	goto a
ax:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O != 0 {
		goto aP
	}
	P = 1
k:
	b = P
	goto a
az:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fq = Fn3906(m, fp)
	a = m.M
	if fq != 0 {
		b = v
		goto a
	}
	d = g
	goto b
au:
	fd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fe = Fn3896(m, fd, 1)
	a = m.M
	if fe != 0 {
		goto aQ
	}
	b = 0
	goto a
at:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b6 != 0 {
		goto aS
	}
aR:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e2, 16807471)
	a = m.M
	d = e1
	goto b
aq:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e0 = Fn3896(m, eZ, 1)
	a = m.M
	b = e0
	goto a
as:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eY = Fn3896(m, eX, 1)
	a = m.M
	b = eY
	goto a
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b5 == 0 {
		b = v
		goto a
	}
	eW = Fn3896(m, b5, 1)
	a = m.M
	b = eW
	goto a
ao:
	at = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bU = 16807438
	if H == at {
		ax = bU
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if bV == 0 {
		ax = bU
		goto l
	}
	bW = 1
	if bV < bW {
		b3 = bW
		goto H
	}
	au = 0
aT:
	bX = 2
	av = *(*int32)(unsafe.Add(a, uint32(H+8+au<<(uint(bX)%32))))
	eJ = *(*int32)(unsafe.Add(a, uint32(av)))
	eK = Fn3896(m, eJ, bX)
	a = m.M
	if eK != 0 {
		goto aU
	}
	r = 0
c:
	if r == 0 {
		b = at
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eU = Fn3896(m, eT, 1)
	a = m.M
	if eU == 0 {
		b = at
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 == 0 {
		b = 1
		goto a
	}
	eV = Fn3896(m, b4, 1)
	a = m.M
	b = eV
	goto a
ap:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = 16807438
	if F == 0 {
		as = bK
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if bL == 0 {
		as = bK
		goto m
	}
	bM = 1
	if bL < bM {
		bT = bM
		goto I
	}
	ap = 0
aV:
	bN = 2
	aq = *(*int32)(unsafe.Add(a, uint32(F+8+ap<<(uint(bN)%32))))
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	ey = Fn3896(m, ex, bN)
	a = m.M
	if ey != 0 {
		goto aW
	}
	q = 0
d:
	if q != 0 {
		goto aX
	}
	b = 0
	goto a
an:
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = 16807438
	if D == 0 {
		ao = bA
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if bB == 0 {
		ao = bA
		goto n
	}
	bC = 1
	if bB < bC {
		bJ = bC
		goto J
	}
	al = 0
aY:
	bD = 2
	am = *(*int32)(unsafe.Add(a, uint32(D+8+al<<(uint(bD)%32))))
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	em = Fn3896(m, el, bD)
	a = m.M
	if em != 0 {
		goto aZ
	}
	p = 0
e:
	if p != 0 {
		goto a0
	}
	b = 0
	goto a
am:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = 16807438
	if B == 0 {
		ak = bq
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if br == 0 {
		ak = bq
		goto o
	}
	bs = 1
	if br < bs {
		bz = bs
		goto K
	}
	ah = 0
a1:
	bt = 2
	ai = *(*int32)(unsafe.Add(a, uint32(B+8+ah<<(uint(bt)%32))))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ea = Fn3896(m, d9, bt)
	a = m.M
	if ea != 0 {
		goto a2
	}
	o = 0
f:
	if o != 0 {
		goto a3
	}
	b = 0
	goto a
al:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z != 0 {
		goto a4
	}
	A = 1
p:
	b = A
	goto a
ak:
	ab = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == ab {
		a3 = ab
		goto a5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = dT
a5:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a4 == 0 {
		a5 = ab
		goto a6
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = dU
a6:
	if a3 == a5 {
		goto a7
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dW, 16815328)
	a = m.M
	d = dV
	goto b
aj:
	aa = 0
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dO = Fn3896(m, dN, 1)
	a = m.M
	if dO == aa {
		b = aa
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dQ = Fn3896(m, dP, 1)
	a = m.M
	if dQ == 0 {
		b = aa
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dS = Fn3896(m, dR, 1)
	a = m.M
	b = dS
	goto a
ai:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = Fn3898(m, dJ)
	a = m.M
	if dK != 0 {
		goto a8
	}
	b = 0
	goto a
ah:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = Fn3896(m, dH, 1)
	a = m.M
	b = dI
	goto a
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dE = Fn3896(m, dD, 1)
	a = m.M
	if dE != 0 {
		goto a9
	}
	b = 0
	goto a
ae:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto ba
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < dv {
		goto bb
	}
ba:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dx, 16816314)
	a = m.M
	d = dw
	goto b
bb:
	if i != 0 {
		goto bc
	}
	w = 1
q:
	b = w
	goto a
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = 1
	if dy < aX {
		a2 = aX
		goto L
	}
	Z = i + 8
	aY = 0
bd:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aZ == 0 {
		goto be
	}
	dz = Fn3896(m, aZ, 1)
	a = m.M
	if dz == 0 {
		goto bf
	}
	a0 = 1
	a1 = aY + a0
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if dA <= a1 {
		a2 = a0
		goto L
	}
	Z = Z + 4
	aY = a1
	goto bd
be:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dC, 16784868)
	a = m.M
	w = dB
	goto q
L:
	w = a2
	goto q
bf:
	w = 0
	goto q
a9:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dG = Fn3896(m, dF, 1)
	a = m.M
	b = dG
	goto a
a8:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = Fn3896(m, dL, 1)
	a = m.M
	b = dM
	goto a
a7:
	if j != 0 {
		goto bg
	}
	ae = 1
M:
	if ae == 0 {
		b = 0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x != 0 {
		goto bh
	}
	y = 1
r:
	b = y
	goto a
bg:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = 1
	if a6 < a7 {
		bd = a7
		goto N
	}
	a8 = 0
	ac = j + 8
	a9 = a6
bi:
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ba == 0 {
		ad = a9
		goto O
	}
	dX = Fn3896(m, ba, 1)
	a = m.M
	if dX != 0 {
		goto bj
	}
	ae = 0
	goto M
N:
	ae = bd
	goto M
bk:
	bd = bb
	goto N
O:
	bb = 1
	bc = a8 + bb
	if bc < ad {
		a8 = bc
		ac = ac + 4
		a9 = ad
		goto bi
	}
	goto bk
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = dY
	goto O
bh:
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	be = 1
	if dZ < be {
		bj = be
		goto P
	}
	af = x + 8
	bf = 0
bl:
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if bg == 0 {
		goto bm
	}
	d0 = Fn3896(m, bg, 1)
	a = m.M
	if d0 == 0 {
		goto bn
	}
	bh = 1
	bi = bf + bh
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d1 <= bi {
		bj = bh
		goto P
	}
	af = af + 4
	bf = bi
	goto bl
bm:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, d3, 16784868)
	a = m.M
	y = d2
	goto r
P:
	y = bj
	goto r
bn:
	y = 0
	goto r
a4:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = 1
	if d4 < bk {
		bp = bk
		goto Q
	}
	ag = z + 8
	bl = 0
bo:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bm == 0 {
		goto bp
	}
	d5 = Fn3896(m, bm, 1)
	a = m.M
	if d5 == 0 {
		goto bq
	}
	bn = 1
	bo = bl + bn
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d6 <= bo {
		bp = bn
		goto Q
	}
	ag = ag + 4
	bl = bo
	goto bo
bp:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, d8, 16784868)
	a = m.M
	A = d7
	goto p
Q:
	A = bp
	goto p
bq:
	A = 0
	goto p
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ek = Fn3896(m, ej, 1)
	a = m.M
	b = ek
	goto a
o:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ei, ak)
	a = m.M
	o = eh
	goto f
K:
	o = bz
	goto f
br:
	bz = bx
	goto K
a2:
	eb = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	ec = Fn3896(m, eb, 1)
	a = m.M
	if ec == 0 {
		o = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if C == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if ed < 1 {
		goto s
	}
	aj = C + 8
	bu = 0
bs:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bv != 0 {
		goto bt
	}
	ak = 16784868
	goto o
s:
	bx = 1
	by = ah + bx
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if by < eg {
		ah = by
		goto a1
	}
	goto br
bu:
	o = 0
	goto f
bt:
	ee = Fn3896(m, bv, 1)
	a = m.M
	if ee == 0 {
		goto bu
	}
	bw = bu + 1
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if ef <= bw {
		goto s
	}
	aj = aj + 4
	bu = bw
	goto bs
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ew = Fn3896(m, ev, 1)
	a = m.M
	b = ew
	goto a
n:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eu, ao)
	a = m.M
	p = et
	goto e
J:
	p = bJ
	goto e
bv:
	bJ = bH
	goto J
aZ:
	en = *(*int32)(unsafe.Add(a, uint32(am+4)))
	eo = Fn3896(m, en, 1)
	a = m.M
	if eo == 0 {
		p = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if E == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if ep < 1 {
		goto t
	}
	an = E + 8
	bE = 0
bw:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if bF != 0 {
		goto bx
	}
	ao = 16784868
	goto n
t:
	bH = 1
	bI = al + bH
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI < es {
		al = bI
		goto aY
	}
	goto bv
by:
	p = 0
	goto e
bx:
	eq = Fn3896(m, bF, 1)
	a = m.M
	if eq == 0 {
		goto by
	}
	bG = bE + 1
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if er <= bG {
		goto t
	}
	an = an + 4
	bE = bG
	goto bw
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eI = Fn3896(m, eH, 1)
	a = m.M
	b = eI
	goto a
m:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eG, as)
	a = m.M
	q = eF
	goto d
I:
	q = bT
	goto d
bz:
	bT = bR
	goto I
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	eA = Fn3896(m, ez, 1)
	a = m.M
	if eA == 0 {
		q = 0
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if G == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if eB < 1 {
		goto u
	}
	ar = G + 8
	bO = 0
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bP != 0 {
		goto bB
	}
	as = 16784868
	goto m
u:
	bR = 1
	bS = ap + bR
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if bS < eE {
		ap = bS
		goto aV
	}
	goto bz
bC:
	q = 0
	goto d
bB:
	eC = Fn3896(m, bP, 1)
	a = m.M
	if eC == 0 {
		goto bC
	}
	bQ = bO + 1
	eD = *(*int32)(unsafe.Add(a, uint32(G)))
	if eD <= bQ {
		goto u
	}
	ar = ar + 4
	bO = bQ
	goto bA
l:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eS, ax)
	a = m.M
	r = eR
	goto c
H:
	r = b3
	goto c
bD:
	b3 = b1
	goto H
aU:
	eL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	eM = Fn3896(m, eL, 1)
	a = m.M
	if eM == 0 {
		r = 0
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if I == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if eN < 1 {
		goto v
	}
	aw = I + 8
	bY = 0
bE:
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bZ != 0 {
		goto bF
	}
	ax = 16784868
	goto l
v:
	b1 = 1
	b2 = au + b1
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if b2 < eQ {
		au = b2
		goto aT
	}
	goto bD
bG:
	r = 0
	goto c
bF:
	eO = Fn3896(m, bZ, 1)
	a = m.M
	if eO == 0 {
		goto bG
	}
	b0 = bY + 1
	eP = *(*int32)(unsafe.Add(a, uint32(I)))
	if eP <= b0 {
		goto v
	}
	aw = aw + 4
	bY = b0
	goto bE
aS:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b7 == 0 {
		goto bH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b6 == e3 {
		goto bI
	}
bH:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e5, 16821830)
	a = m.M
	d = e4
	goto b
bI:
	if k != 0 {
		goto bJ
	}
	J = 1
w:
	if J == 0 {
		b = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fc = Fn3896(m, fb, 1)
	a = m.M
	b = fc
	goto a
bJ:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = 1
	if e6 < b8 {
		cd = b8
		goto R
	}
	ay = k + 8
	b9 = 0
bK:
	ca = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ca == 0 {
		goto bL
	}
	e7 = Fn3896(m, ca, 1)
	a = m.M
	if e7 == 0 {
		goto bM
	}
	cb = 1
	cc = b9 + cb
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e8 <= cc {
		cd = cb
		goto R
	}
	ay = ay + 4
	b9 = cc
	goto bK
bL:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fa, 16784868)
	a = m.M
	J = e9
	goto w
R:
	J = cd
	goto w
bM:
	J = 0
	goto w
aQ:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K != 0 {
		goto bN
	}
	L = 1
x:
	if L == 0 {
		b = 0
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != 0 {
		goto bO
	}
	co = 1
bP:
	b = co
	goto a
bN:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	ce = 1
	if ff < ce {
		cj = ce
		goto S
	}
	az = K + 8
	cf = 0
bQ:
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if cg == 0 {
		goto bR
	}
	fg = Fn3896(m, cg, 1)
	a = m.M
	if fg == 0 {
		goto bS
	}
	ch = 1
	ci = cf + ch
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if fh <= ci {
		cj = ch
		goto S
	}
	az = az + 4
	cf = ci
	goto bQ
bR:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fj, 16784868)
	a = m.M
	L = fi
	goto x
S:
	L = cj
	goto x
bS:
	L = 0
	goto x
bO:
	ck = 1
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if fk < ck {
		aB = ck
		goto y
	}
	aA = N + 8
	cl = 0
bT:
	fl = *(*int32)(unsafe.Add(a, uint32(aA)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+4)))
	fn = Fn3896(m, fm, 1)
	a = m.M
	if fn == 0 {
		goto bU
	}
	cm = 1
	cn = cl + cm
	fo = *(*int32)(unsafe.Add(a, uint32(N)))
	if fo <= cn {
		aB = cm
		goto y
	}
	aA = aA + 4
	cl = cn
	goto bT
y:
	co = aB
	goto bP
bU:
	aB = 0
	goto y
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(O)))
	cp = 1
	if fr < cp {
		cu = cp
		goto T
	}
	aC = O + 8
	cq = 0
bV:
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cr == 0 {
		goto bW
	}
	fs = Fn3896(m, cr, 1)
	a = m.M
	if fs == 0 {
		goto bX
	}
	cs = 1
	ct = cq + cs
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	if ft <= ct {
		cu = cs
		goto T
	}
	aC = aC + 4
	cq = ct
	goto bV
bW:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fv, 16784868)
	a = m.M
	P = fu
	goto k
T:
	P = cu
	goto k
bX:
	P = 0
	goto k
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cv = 1
	if fw < cv {
		cA = cv
		goto U
	}
	aD = Q + 8
	cw = 0
bY:
	cx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cx == 0 {
		goto bZ
	}
	fx = Fn3896(m, cx, 1)
	a = m.M
	if fx == 0 {
		goto b0
	}
	cy = 1
	cz = cw + cy
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fy <= cz {
		cA = cy
		goto U
	}
	aD = aD + 4
	cw = cz
	goto bY
bZ:
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fA, 16784868)
	a = m.M
	R = fz
	goto j
U:
	R = cA
	goto j
b0:
	R = 0
	goto j
aN:
	fL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fM = Fn3896(m, fL, 1)
	a = m.M
	b = fM
	goto a
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cG == 0 {
		goto b1
	}
	fQ = Fn3896(m, cG, 1)
	a = m.M
	if fQ == 0 {
		b = 0
		goto a
	}
b1:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cH == 0 {
		b = v
		goto a
	}
	fR = Fn3896(m, cH, 1)
	a = m.M
	b = fR
	goto a
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	cI = 1
	if fS < cI {
		cN = cI
		goto V
	}
	aE = S + 8
	cJ = 0
b2:
	cK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cK == 0 {
		goto b3
	}
	fT = Fn3896(m, cK, l1)
	a = m.M
	if fT == 0 {
		goto b4
	}
	cL = 1
	cM = cJ + cL
	fU = *(*int32)(unsafe.Add(a, uint32(S)))
	if fU <= cM {
		cN = cL
		goto V
	}
	aE = aE + 4
	cJ = cM
	goto b2
b3:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fW, 16784868)
	a = m.M
	T = fV
	goto i
V:
	T = cN
	goto i
b4:
	T = 0
	goto i
aL:
	fX = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = 1
	if fX < cO {
		cT = cO
		goto W
	}
	aF = U + 8
	cP = 0
b5:
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cQ == 0 {
		goto b6
	}
	fY = Fn3896(m, cQ, l1)
	a = m.M
	if fY == 0 {
		goto b7
	}
	cR = 1
	cS = cP + cR
	fZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if fZ <= cS {
		cT = cR
		goto W
	}
	aF = aF + 4
	cP = cS
	goto b5
b6:
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, f1, 16784868)
	a = m.M
	V = f0
	goto h
W:
	V = cT
	goto h
b7:
	V = 0
	goto h
aK:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f7 = Fn3896(m, f6, 1)
	a = m.M
	b = f7
	goto a
}
func Fn3898(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, y, aP, b, P, Q, R, C, S, e, f, s, aQ, aR, aS, t int32
	var aT, T, U, aU, aV, aW, V, aX, aY, aZ, W, a0, a1, D, X, Y int32
	var g, z, a2, c, Z, aa, ab, E, ac, h, i, u, a3, a4, a5, v int32
	var a6, ad, ae, a7, a8, a9, af, ba, bb, bc, ag, bd, be, F, ah, ai int32
	var j, aj, ak, bf, A, bg, d, al, am, an, G, ao, k, l, w, bh int32
	var bi, bj, x, bk, ap, aq, bl, bm, bn, ar, bo, bp, bq, as, br, bs int32
	var H, at, au, n, av, aw, bt, I, p, bu, ax, ay, bv, az, aA, bw int32
	var aB, J, B, bx, aC, aD, by, aE, bz, K, aF, aG, bA, aH, bB, bC int32
	var q, aI, aJ, L, aK, aL, aM, bD, bE, N, aN, aO, o, O, bF, bG int32
	_, _, _, _, _, _, _, _, _ = aS, aW, aZ, a5, a9, bc, bj, bn, bq
	r = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = m.G0
	b = aP - 48
	m.G0 = b
	if y != 0 {
		goto v
	}
	g = 1
b:
	m.G0 = b + 48
	if g == 0 {
		o = r
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	if z != 0 {
		goto w
	}
	j = 1
c:
	m.G0 = c + 48
	if j == 0 {
		o = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if ak == 0 {
		goto f
	}
	bf = Fn3896(m, ak, 1)
	a = m.M
	if bf == 0 {
		o = r
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bg = m.G0
	d = bg - 48
	m.G0 = d
	if A != 0 {
		goto x
	}
	n = 1
d:
	m.G0 = d + 48
	if n == 0 {
		o = r
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if aw == 0 {
		goto g
	}
	bt = Fn3896(m, aw, 1)
	a = m.M
	if bt == 0 {
		o = r
		goto a
	}
g:
	I = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p == I {
		ax = I
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = bu
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
		az = I
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bv
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA != 0 {
		goto A
	}
	aB = 0
B:
	if ax <= aB+az {
		goto C
	}
	O = 16803961
h:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bG, O)
	a = m.M
	return bF
a:
	return o
v:
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < P {
		g = P
		goto b
	}
	R = Q
	C = y + 8
	S = 0
D:
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	s = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f <= s {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = Fn4454(m, aR, 16923099, b)
	a = m.M
	g = aQ
	goto b
F:
	g = X
	goto b
E:
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if -1 < f {
		goto i
	}
	if s == f {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+24)))
	U = aT
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = Fn4454(m, aV, 16923031, b+32)
	a = m.M
	g = aU
	goto b
j:
	if s != f {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if t <= V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = Fn4454(m, aY, 16906870, b+16)
	a = m.M
	g = aX
	goto b
i:
	if -1 < t {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if t == T {
		goto j
	}
	U = T
	goto G
k:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W == 0 {
		D = R
		goto l
	}
	a0 = Fn3896(m, W, 1)
	a = m.M
	if a0 != 0 {
		goto H
	}
	g = 0
	goto b
l:
	X = 1
	Y = S + X
	if Y < D {
		R = D
		C = C + 4
		S = Y
		goto D
	}
	goto F
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	D = a1
	goto l
w:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if aa < Z {
		j = Z
		goto c
	}
	ab = aa
	E = z + 8
	ac = 0
I:
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	i = *(*int32)(unsafe.Add(a, uint32(h+12)))
	u = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i <= u {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = Fn4454(m, a4, 16923099, c)
	a = m.M
	j = a3
	goto c
K:
	j = ah
	goto c
J:
	v = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if -1 < i {
		goto m
	}
	if u == i {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ae = a6
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = Fn4454(m, a8, 16923031, c+32)
	a = m.M
	j = a7
	goto c
n:
	if u != i {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if v <= af {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = Fn4454(m, bb, 16906870, c+16)
	a = m.M
	j = ba
	goto c
m:
	if -1 < v {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if v == ad {
		goto n
	}
	ae = ad
	goto L
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ag == 0 {
		F = ab
		goto p
	}
	bd = Fn3896(m, ag, 1)
	a = m.M
	if bd != 0 {
		goto M
	}
	j = 0
	goto c
p:
	ah = 1
	ai = ac + ah
	if ai < F {
		ab = F
		E = E + 4
		ac = ai
		goto I
	}
	goto K
M:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	F = be
	goto p
x:
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if am < al {
		n = al
		goto d
	}
	an = am
	G = A + 8
	ao = 0
N:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	w = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if l <= w {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = Fn4454(m, bi, 16923099, d)
	a = m.M
	n = bh
	goto d
P:
	n = at
	goto d
O:
	x = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if -1 < l {
		goto q
	}
	if w == l {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aq = bk
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = Fn4454(m, bm, 16923031, d+32)
	a = m.M
	n = bl
	goto d
r:
	if w != l {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if x <= ar {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = Fn4454(m, bp, 16906870, d+16)
	a = m.M
	n = bo
	goto d
q:
	if -1 < x {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if x == ap {
		goto r
	}
	aq = ap
	goto Q
s:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if as == 0 {
		H = an
		goto t
	}
	br = Fn3896(m, as, 1)
	a = m.M
	if br != 0 {
		goto R
	}
	n = 0
	goto d
t:
	at = 1
	au = ao + at
	if au < H {
		an = H
		G = G + 4
		ao = au
		goto N
	}
	goto P
R:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bs
	goto t
A:
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bw
	goto B
C:
	J = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B == J {
		aC = J
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = bx
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD == 0 {
		aE = J
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = by
T:
	if aC != aE {
		O = 16803896
		goto h
	}
	if p == 0 {
		q = B
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz < 1 {
		q = B
		goto e
	}
	K = p + 8
	aF = 0
U:
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if aG != 0 {
		goto V
	}
	O = 16784868
	goto h
e:
	if q != 0 {
		goto W
	}
	return 1
X:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = bC
	goto e
Y:
	return 0
V:
	bA = Fn3896(m, aG, 1)
	a = m.M
	if bA == 0 {
		goto Y
	}
	aH = aF + 1
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB <= aH {
		goto X
	}
	K = K + 4
	aF = aH
	goto U
W:
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ < aI {
		o = aI
		goto a
	}
	L = q + 8
	aK = 0
	aL = aJ
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if aM == 0 {
		N = aL
		goto u
	}
	bD = Fn3896(m, aM, 1)
	a = m.M
	if bD != 0 {
		goto aa
	}
	return 0
ab:
	o = aN
	goto a
u:
	aN = 1
	aO = aK + aN
	if aO < N {
		L = L + 4
		aK = aO
		aL = N
		goto Z
	}
	goto ab
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bE
	goto u
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, d, i, j, t, k, l, u, n, o, e, p, q, v int32
	var w, f, r, s, b, x, y int32
	if l0 == 0 {
		return 1
	}
	g = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto c
	}
	h = 1
	if c < h {
		b = h
		goto a
	}
	d = g
	i = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto e
	}
	t = Fn3896(m, j, l1)
	a = m.M
	if t == 0 {
		goto f
	}
	k = 1
	l = i + k
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= l {
		b = k
		goto a
	}
	d = d + 4
	i = l
	goto d
e:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, y, 16784868)
	a = m.M
	return x
a:
	return b
c:
	n = 1
	if c < n {
		b = n
		goto a
	}
	o = 0
	e = g
	p = c
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		f = p
		goto b
	}
	v = Fn3896(m, q, l1)
	a = m.M
	if v != 0 {
		goto h
	}
	return 0
f:
	return 0
i:
	b = r
	goto a
b:
	r = 1
	s = o + r
	if s < f {
		o = s
		e = e + 4
		p = f
		goto g
	}
	goto i
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = w
	goto b
}
func Fn3904(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, c, j, d, r, s, t, u, b, v, e, k, l, w int32
	var n, x, o, p, y, q, f, z, A int32
	g = 16807438
	if l0 == 0 {
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		f = g
		goto a
	}
	i = 1
	if h < i {
		q = i
		goto c
	}
	c = 0
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0+8+c<<(uint(j)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Fn3896(m, r, j)
	a = m.M
	if s != 0 {
		goto f
	}
	return 0
a:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, A, f)
	a = m.M
	return z
c:
	return q
g:
	q = o
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = Fn3896(m, t, 1)
	a = m.M
	if u == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v < 1 {
		goto b
	}
	e = b + 8
	k = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto i
	}
	f = 16784868
	goto a
b:
	o = 1
	p = c + o
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < y {
		c = p
		goto e
	}
	goto g
d:
	return 0
i:
	w = Fn3896(m, l, 1)
	a = m.M
	if w == 0 {
		goto d
	}
	n = k + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= n {
		goto b
	}
	e = e + 4
	k = n
	goto h
	goto d
}
func Fn3905(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, i, j, k, f, g, l, c int32
	if l0 == 0 {
		return 1
	}
	d = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < d {
		c = d
		goto a
	}
	b = l0 + 8
	e = 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	k = Fn3896(m, j, 1)
	a = m.M
	if k == 0 {
		goto c
	}
	f = 1
	g = e + f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l <= g {
		c = f
		goto a
	}
	b = b + 4
	e = g
	goto b
a:
	return c
c:
	c = 0
	goto a
}
func Fn3908(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, j, k, l, h, n, c, d, f, v, w, x, g, y, o int32
	var p, z, A, B, q, C, D, E, r, F, G, i, s, t, e int32
	_, _, _ = x, B, E
	u = m.G0
	b = u - 48
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	e = 1
a:
	m.G0 = b + 48
	return e
f:
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k < j {
		e = j
		goto a
	}
	l = k
	h = l0 + 8
	n = 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if d <= f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = Fn4454(m, w, 16923099, b)
	a = m.M
	e = v
	goto a
i:
	e = s
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if -1 < d {
		goto b
	}
	if f == d {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4454(m, A, 16923031, b+32)
	a = m.M
	e = z
	goto a
c:
	if f != d {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if g <= q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn4454(m, D, 16906870, b+16)
	a = m.M
	e = C
	goto a
b:
	if -1 < g {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if g == o {
		goto c
	}
	p = o
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 0 {
		i = l
		goto e
	}
	F = Fn3896(m, r, 1)
	a = m.M
	if F != 0 {
		goto k
	}
	e = 0
	goto a
e:
	s = 1
	t = n + s
	if t < i {
		l = i
		h = h + 4
		n = t
		goto g
	}
	goto i
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = G
	goto e
}
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aB, cq, d, f, aC, cr, i, aD, cs, ct, cu, cv, cw, K, cx int32
	var cy, aE, cz, cA, j, aF, aG, L, aH, aI, cB, cC, N, aJ, cD, cE int32
	var cF, cG, cH, h, aK, cI, cJ, aL, cK, aM, aN, cL, cM, k, aO, aP int32
	var O, cN, cO, aQ, cP, g, aR, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, l, aS, P, aT, aU, aV, c2, c3, Q, aW, n, aX, aY int32
	var R, aZ, a0, c4, c5, S, a1, o, a2, a3, T, a4, a5, c6, c7, U int32
	var a6, c8, c9, a7, V, p, a8, da, a9, q, W, db, dc, dd, de, r int32
	var ba, bb, X, bc, bd, df, dg, Y, be, dh, di, bf, Z, s, bg, dj int32
	var bh, t, aa, dk, dl, dm, dn, u, bi, bj, ab, bk, bl, do, dp, ac int32
	var bm, dq, dr, bn, ds, ad, v, bo, dt, bp, w, ae, du, dv, dw, dx int32
	var x, bq, br, af, bs, bt, dy, dz, ag, bu, dA, dB, bv, ah, y, bw int32
	var dC, bx, z, ai, dD, dE, dF, dG, A, by, bz, aj, bA, bB, dH, dI int32
	var ak, bC, dJ, dK, bD, dL, dM, dN, dO, dP, B, bE, bF, al, bG, bH int32
	var dQ, dR, am, bI, dS, dT, C, bJ, an, bK, bL, bM, dU, dV, ao, bN int32
	var D, bO, bP, ap, bQ, bR, dW, dX, dY, aq, bS, dZ, d0, bT, d1, d2 int32
	var d3, bU, d4, E, bV, bW, ar, bX, bY, d5, d6, as, bZ, F, b0, b1 int32
	var at, b2, b3, d7, d8, au, b4, d9, ea, eb, ec, ed, ee, ef, eg, b5 int32
	var eh, b6, ei, b7, ej, G, b8, b9, av, ca, cb, ek, el, aw, cc, H int32
	var cd, ce, ax, cf, cg, em, en, ay, ch, eo, ep, I, ci, az, cj, eq int32
	var ck, er, cl, es, aA, et, e, eu, ev, ew, ex, cm, cn, co, J, cp int32
	var ey, ez, b int32
	_, _ = cv, cz
	c = 0
	aB = 16861844
	cq = m.G0
	d = cq - 112
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(aC) <= uint32(d) {
		K = c
		goto l
	}
	if uint32(d) < uint32(aC+-16384) {
		K = c
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(d) < uint32(cr) {
		goto D
	}
	i = f + 44
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	ct = base.I32_div_s(cs-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	cv = Fn4459(m, f, cu, 16832682, d+16)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cw + -1
E:
	K = base.B2i32(aD == 0)
l:
	m.G0 = d + 112
	if K != 0 {
		b = c
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch cA + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 13:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	default:
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	case 27:
		goto af
	case 28:
		goto ag
	}
a:
	b = 1
b:
	return b
D:
	cx = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	cy = base.I32_div_s(cx-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	aE = d + 32
	cz = Fn9512(m, aE, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ez = Fn3915(m, ey, l1, l2)
	a = m.M
	if ez == 0 {
		b = c
		goto b
	}
	goto a
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ep != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ci = 16942755
	az = 0
	cj = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if cj&64 == az {
		aA = az
		goto m
	}
	eq = Fn9540(m, ci)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eq != ck {
		aA = az
		goto m
	}
	if cj&32 == 0 {
		goto ah
	}
	cl = I + 20
ai:
	es = Fn9530(m, cl, ci, ck)
	a = m.M
	aA = base.B2i32(es == 0)
m:
	if aA == 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if et == 0 {
		goto aj
	}
	e = 19571624
ak:
	if e != 0 {
		goto al
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[42]))
	ew = Fn4474(m, ev)
	a = m.M
	if ew != 0 {
		J = eu
		goto h
	}
	Fn4479(m)
	a = m.M
am:
	J = 1
h:
	cp = J
an:
	return cp
af:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if cd < 1 {
		goto a
	}
	ce = 0
	ax = H + 8
	cf = cd
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cg == 0 {
		ay = cf
		goto n
	}
	em = Fn3915(m, cg, l1, l2)
	a = m.M
	if em != 0 {
		goto ap
	}
	return 0
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b8 < 1 {
		goto a
	}
	b9 = 0
	av = G + 8
	ca = b8
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if cb == 0 {
		aw = ca
		goto o
	}
	ek = Fn3915(m, cb, l1, l2)
	a = m.M
	if ek != 0 {
		goto ar
	}
	return 0
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b5 == 0 {
		goto as
	}
	eh = Fn3915(m, b5, l1, l2)
	a = m.M
	if eh == 0 {
		b = c
		goto b
	}
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b6 == 0 {
		goto at
	}
	ei = Fn3915(m, b6, l1, l2)
	a = m.M
	if ei == 0 {
		b = c
		goto b
	}
at:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 == 0 {
		goto a
	}
	ej = Fn3915(m, b7, l1, l2)
	a = m.M
	if ej != 0 {
		goto a
	}
	b = c
	goto b
ac:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eg = Fn3915(m, ef, l1, l2)
	a = m.M
	if eg != 0 {
		goto a
	}
	b = c
	goto b
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ec = Fn3915(m, eb, l1, l2)
	a = m.M
	if ec == 0 {
		b = c
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = Fn3915(m, ed, l1, l2)
	a = m.M
	if ee != 0 {
		goto a
	}
	b = c
	goto b
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ea = Fn3915(m, d9, l1, l2)
	a = m.M
	if ea != 0 {
		goto a
	}
	b = c
	goto b
Z:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if F == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b0 < 1 {
		goto a
	}
	b1 = 0
	at = F + 8
	b2 = b0
au:
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b3 == 0 {
		au = b2
		goto p
	}
	d7 = Fn3915(m, b3, l1, l2)
	a = m.M
	if d7 != 0 {
		goto av
	}
	return 0
Y:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if bV < 1 {
		goto a
	}
	bW = 0
	ar = E + 8
	bX = bV
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bY == 0 {
		as = bX
		goto q
	}
	d5 = Fn3915(m, bY, l1, l2)
	a = m.M
	if d5 != 0 {
		goto ax
	}
	return 0
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = Fn3915(m, d2, l1, l2)
	a = m.M
	if d3 == 0 {
		b = c
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bU == 0 {
		goto a
	}
	d4 = Fn3915(m, bU, l1, l2)
	a = m.M
	if d4 != 0 {
		goto a
	}
	b = c
	goto b
W:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d0 = Fn3915(m, dZ, l1, l2)
	a = m.M
	if d0 == 0 {
		b = c
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bT == 0 {
		goto a
	}
	d1 = Fn3915(m, bT, l1, l2)
	a = m.M
	if d1 != 0 {
		goto a
	}
	b = c
	goto b
V:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dT = Fn3915(m, dS, l1, l2)
	a = m.M
	if dT == 0 {
		b = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if bJ < 1 {
		goto i
	}
	an = C + 8
	bK = 0
	bL = bJ
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if bM == 0 {
		ao = bL
		goto r
	}
	dU = Fn3915(m, bM, l1, l2)
	a = m.M
	if dU != 0 {
		goto az
	}
	return 0
U:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dP = Fn3915(m, dO, l1, l2)
	a = m.M
	if dP == 0 {
		b = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if bE < 1 {
		goto a
	}
	bF = 0
	al = B + 8
	bG = bE
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	if bH == 0 {
		am = bG
		goto s
	}
	dQ = Fn3915(m, bH, l1, l2)
	a = m.M
	if dQ != 0 {
		goto aB
	}
	return 0
T:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dN = Fn3915(m, dM, l1, l2)
	a = m.M
	if dN != 0 {
		goto a
	}
	b = c
	goto b
S:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bD == 0 {
		goto a
	}
	dL = Fn3915(m, bD, l1, l2)
	a = m.M
	if dL != 0 {
		goto a
	}
	b = c
	goto b
R:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = Fn3915(m, dJ, l1, l2)
	a = m.M
	if dK != 0 {
		goto a
	}
	b = c
	goto b
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dB = Fn3915(m, dA, l1, l2)
	a = m.M
	if dB == 0 {
		b = c
		goto b
	}
	bv = 8
	ah = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	y = 0
aC:
	bw = 0
	if ah == bw {
		bx = bw
		goto aD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = dC
aD:
	if bx <= y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ah+bv+y<<2)))
	if z == 0 {
		goto d
	}
	ai = 0
	dD = *(*int32)(unsafe.Add(a, uint32(z)))
	dE = Fn3915(m, dD, l1, l2)
	a = m.M
	if dE == ai {
		b = ai
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	dG = Fn3915(m, dF, l1, l2)
	a = m.M
	if dG == 0 {
		b = ai
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by < 1 {
		goto d
	}
	bz = 0
	aj = A + 8
	bA = by
aE:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB == 0 {
		ak = bA
		goto t
	}
	dH = Fn3915(m, bB, l1, l2)
	a = m.M
	if dH != 0 {
		goto aF
	}
	return 0
P:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dr = Fn3915(m, dq, l1, l2)
	a = m.M
	if dr == 0 {
		b = c
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bn == 0 {
		goto aG
	}
	ds = Fn3915(m, bn, l1, l2)
	a = m.M
	if ds == 0 {
		b = c
		goto b
	}
aG:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = 0
aH:
	bo = 0
	if ad == bo {
		bp = bo
		goto aI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	bp = dt
aI:
	if bp <= v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(ad+8+v<<2)))
	if w == 0 {
		goto e
	}
	ae = 0
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	dv = Fn3915(m, du, l1, l2)
	a = m.M
	if dv == ae {
		b = ae
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dx = Fn3915(m, dw, l1, l2)
	a = m.M
	if dx == 0 {
		b = ae
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if bq < 1 {
		goto e
	}
	br = 0
	af = x + 8
	bs = bq
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if bt == 0 {
		ag = bs
		goto u
	}
	dy = Fn3915(m, bt, l1, l2)
	a = m.M
	if dy != 0 {
		goto aK
	}
	return 0
O:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	di = Fn3915(m, dh, l1, l2)
	a = m.M
	if di == 0 {
		b = c
		goto b
	}
	bf = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	s = 0
aL:
	bg = 0
	if Z == bg {
		bh = bg
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = dj
aM:
	if bh <= s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(Z+bf+s<<2)))
	if t == 0 {
		goto f
	}
	aa = 0
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	dl = Fn3915(m, dk, l1, l2)
	a = m.M
	if dl == aa {
		b = aa
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dn = Fn3915(m, dm, l1, l2)
	a = m.M
	if dn == 0 {
		b = aa
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if bi < 1 {
		goto f
	}
	bj = 0
	ab = u + 8
	bk = bi
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		ac = bk
		goto v
	}
	do = Fn3915(m, bl, l1, l2)
	a = m.M
	if do != 0 {
		goto aO
	}
	return 0
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c9 = Fn3915(m, c8, l1, l2)
	a = m.M
	if c9 == 0 {
		b = c
		goto b
	}
	a7 = 8
	V = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	p = 0
aP:
	a8 = 0
	if V == a8 {
		a9 = a8
		goto aQ
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = da
aQ:
	if a9 <= p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(V+a7+p<<2)))
	if q == 0 {
		goto g
	}
	W = 0
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	dc = Fn3915(m, db, l1, l2)
	a = m.M
	if dc == W {
		b = W
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q+4)))
	de = Fn3915(m, dd, l1, l2)
	a = m.M
	if de == 0 {
		b = W
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if r == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ba < 1 {
		goto g
	}
	bb = 0
	X = r + 8
	bc = ba
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if bd == 0 {
		Y = bc
		goto w
	}
	df = Fn3915(m, bd, l1, l2)
	a = m.M
	if df != 0 {
		goto aS
	}
	return 0
M:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a2 < 1 {
		goto a
	}
	a3 = 0
	T = o + 8
	a4 = a2
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a5 == 0 {
		U = a4
		goto x
	}
	c6 = Fn3915(m, a5, l1, l2)
	a = m.M
	if c6 != 0 {
		goto aU
	}
	return 0
L:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS < 1 {
		goto j
	}
	P = l + 8
	aT = 0
	aU = aS
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if aV == 0 {
		Q = aU
		goto y
	}
	c2 = Fn3915(m, aV, l1, l2)
	a = m.M
	if c2 != 0 {
		goto aW
	}
	return 0
K:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cX = Fn3915(m, cW, l1, l2)
	a = m.M
	if cX == 0 {
		b = c
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cZ = Fn3915(m, cY, l1, l2)
	a = m.M
	if cZ == 0 {
		b = c
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c1 = Fn3915(m, c0, l1, l2)
	a = m.M
	if c1 != 0 {
		goto a
	}
	b = c
	goto b
J:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cT = Fn3917(m, cS, l1, l2)
	a = m.M
	if cT == 0 {
		b = c
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cV = Fn3915(m, cU, l1, l2)
	a = m.M
	if cV != 0 {
		goto a
	}
	b = c
	goto b
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = Fn3915(m, cQ, l1, l2)
	a = m.M
	if cR != 0 {
		goto a
	}
	b = c
	goto b
H:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = Fn3915(m, cD, l1, l2)
	a = m.M
	if cE == 0 {
		b = c
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cG = Fn3915(m, cF, l1, l2)
	a = m.M
	if cG == 0 {
		b = c
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	h = 1
	if cH != 0 {
		g = h
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cI != 22 {
		g = h
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cJ != 6 {
		g = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cK != 28 {
		g = h
		goto c
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(aK+aM)))
	cL = *(*int32)(unsafe.Add(a, uint32(aN+aM)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+87))))
	if cM&16 == 0 {
		g = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if k == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO < 1 {
		goto k
	}
	aP = aO
	O = k + 8
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO == 25 {
		goto aY
	}
	aQ = aP + -1
	if aQ == 0 {
		goto k
	}
	aP = aQ
	O = O + 4
	goto aX
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF < 1 {
		goto a
	}
	aG = 0
	L = j + 8
	aH = aF
aZ:
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if aI == 0 {
		N = aH
		goto z
	}
	cB = Fn3915(m, aI, l1, l2)
	a = m.M
	if cB != 0 {
		goto a0
	}
	return 0
z:
	aJ = aG + 1
	if aJ < N {
		aG = aJ
		L = L + 4
		aH = N
		goto aZ
	}
	goto a
a0:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	N = cC
	goto z
A:
	if aR != 0 {
		goto a
	}
	b = c
	goto b
c:
	aR = g
	goto A
k:
	cP = Fn3925(m, l0, aN, k, l1)
	a = m.M
	g = cP
	goto c
aY:
	aR = 1
	goto A
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if aX < 1 {
		goto a
	}
	aY = 0
	R = n + 8
	aZ = aX
a1:
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 == 0 {
		S = aZ
		goto B
	}
	c4 = Fn3915(m, a0, l1, l2)
	a = m.M
	if c4 != 0 {
		goto a2
	}
	return 0
y:
	aW = aT + 1
	if aW < Q {
		P = P + 4
		aT = aW
		aU = Q
		goto aV
	}
	goto j
aW:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = c3
	goto y
B:
	a1 = aY + 1
	if a1 < S {
		aY = a1
		R = R + 4
		aZ = S
		goto a1
	}
	goto a
a2:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	S = c5
	goto B
x:
	a6 = a3 + 1
	if a6 < U {
		a3 = a6
		T = T + 4
		a4 = U
		goto aT
	}
	goto a
aU:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	U = c7
	goto x
g:
	p = p + 1
	goto aP
w:
	be = bb + 1
	if be < Y {
		bb = be
		X = X + 4
		bc = Y
		goto aR
	}
	goto g
aS:
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = dg
	goto w
f:
	s = s + 1
	goto aL
v:
	bm = bj + 1
	if bm < ac {
		bj = bm
		ab = ab + 4
		bk = ac
		goto aN
	}
	goto f
aO:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = dp
	goto v
e:
	v = v + 1
	goto aH
u:
	bu = br + 1
	if bu < ag {
		br = bu
		af = af + 4
		bs = ag
		goto aJ
	}
	goto e
aK:
	dz = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = dz
	goto u
d:
	y = y + 1
	goto aC
t:
	bC = bz + 1
	if bC < ak {
		bz = bC
		aj = aj + 4
		bA = ak
		goto aE
	}
	goto d
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = dI
	goto t
s:
	bI = bF + 1
	if bI < am {
		bF = bI
		al = al + 4
		bG = am
		goto aA
	}
	goto a
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	am = dR
	goto s
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if bO < 1 {
		goto a
	}
	bP = 0
	ap = D + 8
	bQ = bO
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bR == 0 {
		aq = bQ
		goto C
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	dX = Fn3915(m, dW, l1, l2)
	a = m.M
	if dX != 0 {
		goto a4
	}
	return 0
r:
	bN = bK + 1
	if bN < ao {
		an = an + 4
		bK = bN
		bL = ao
		goto ay
	}
	goto i
az:
	dV = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = dV
	goto r
C:
	bS = bP + 1
	if bS < aq {
		bP = bS
		ap = ap + 4
		bQ = aq
		goto a3
	}
	goto a
a4:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = dY
	goto C
q:
	bZ = bW + 1
	if bZ < as {
		bW = bZ
		ar = ar + 4
		bX = as
		goto aw
	}
	goto a
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	as = d6
	goto q
p:
	b4 = b1 + 1
	if b4 < au {
		b1 = b4
		at = at + 4
		b2 = au
		goto au
	}
	goto a
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	au = d8
	goto p
o:
	cc = b9 + 1
	if cc < aw {
		b9 = cc
		av = av + 4
		ca = aw
		goto aq
	}
	goto a
ar:
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = el
	goto o
n:
	ch = ce + 1
	if ch < ay {
		ce = ch
		ax = ax + 4
		cf = ay
		goto ao
	}
	goto a
ap:
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = en
	goto n
ah:
	er = *(*int32)(unsafe.Add(a, uint32(I+28)))
	cl = er
	goto ai
aj:
	e = 19571608
	goto ak
al:
	ex = Fn5198(m, l1, e)
	a = m.M
	if -1 < ex {
		goto a5
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		J = cm
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		J = cm
		goto h
	}
	Fn2323(m, e)
	a = m.M
	cp = 0
	goto an
a5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = e
	goto am
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, u, f, n, v, w, ab, x, ac, ad, b, y, g, z, h, o int32
	var A, B, ae, C, af, ag, c, D, E, ah, F, ai, i, G, j, p int32
	var H, I, aj, J, ak, al, d, K, k, L, q, N, O, P, am, an int32
	var r, Q, R, ao, S, ap, l, T, U, s, V, W, X, aq, ar, t int32
	var Y, Z, aa int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		goto f
	}
	f = u
	n = e + 8
	v = 0
m:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == 0 {
		b = f
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ab&1 != 0 {
		b = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 0 {
		b = f
		goto a
	}
	ac = Fn3915(m, x, l1, l2)
	a = m.M
	if ac != 0 {
		goto n
	}
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z < 1 {
		goto g
	}
	h = z
	o = g + 8
	A = 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		c = h
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ae&1 != 0 {
		c = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if C == 0 {
		c = h
		goto b
	}
	af = Fn3915(m, C, l1, l2)
	a = m.M
	if af != 0 {
		goto p
	}
	return 0
a:
	y = v + 1
	if y < b {
		f = b
		n = n + 4
		v = y
		goto m
	}
	goto f
n:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ad
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ah&1 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if F == 0 {
		goto c
	}
	ai = Fn3915(m, F, l1, l2)
	a = m.M
	if ai != 0 {
		goto c
	}
	return 0
b:
	D = A + 1
	if D < c {
		h = c
		o = o + 4
		A = D
		goto o
	}
	goto g
p:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	c = ag
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G < 1 {
		goto h
	}
	j = G
	p = i + 8
	H = 0
q:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == 0 {
		d = j
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if aj&1 != 0 {
		d = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 0 {
		d = j
		goto d
	}
	ak = Fn3915(m, J, l1, l2)
	a = m.M
	if ak != 0 {
		goto r
	}
	return 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if L < 1 {
		goto i
	}
	q = k + 8
	N = 0
	O = L
s:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P == 0 {
		r = O
		goto j
	}
	am = Fn3915(m, P, l1, l2)
	a = m.M
	if am != 0 {
		goto t
	}
	return 0
d:
	K = H + 1
	if K < d {
		j = d
		p = p + 4
		H = K
		goto q
	}
	goto h
r:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	d = al
	goto d
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if R == 0 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ao&1 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if S == 0 {
		goto e
	}
	ap = Fn3915(m, S, l1, l2)
	a = m.M
	if ap != 0 {
		goto e
	}
	return 0
j:
	Q = N + 1
	if Q < r {
		q = q + 4
		N = Q
		O = r
		goto s
	}
	goto i
t:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	r = an
	goto j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if l == 0 {
		return 1
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U < T {
		aa = T
		goto k
	}
	s = l + 8
	V = 0
	W = U
u:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X == 0 {
		t = W
		goto l
	}
	aq = Fn3915(m, X, l1, l2)
	a = m.M
	if aq != 0 {
		goto v
	}
	return 0
k:
	return aa
w:
	aa = Y
	goto k
l:
	Y = 1
	Z = V + Y
	if Z < t {
		s = s + 4
		V = Z
		W = t
		goto u
	}
	goto w
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	t = ar
	goto l
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ff, i, fg, aK, P, bQ, aL, bR, bS, B, j, bT, Q, ac, bU, bV int32
	var bW, ad, bX, aM, fh, bY, bZ, aN, fi, b0, b1, b2, aO, aP, b3, b4 int32
	var b5, aQ, b6, fj, b7, aR, aS, aT, fk, b8, b9, ca, o, b, cb, cc int32
	var fl, fm, cd, ce, x, ae, fn, cf, cg, ch, ci, cj, fo, aU, aV, ck int32
	var fp, af, cl, cm, ag, cn, co, aW, fq, aX, cp, cq, aY, cr, cs, aZ int32
	var ct, a0, cu, a1, f, ah, g, cv, cw, a2, fr, cx, fs, cy, ft, ai int32
	var aj, fu, fv, R, fw, cz, ak, cA, cB, C, fx, cC, cD, a3, a4, cE int32
	var S, cF, cG, fy, cH, fz, fA, cI, cJ, y, al, fB, cK, cL, cM, cN int32
	var cO, fC, a5, a6, cP, fD, am, cQ, cR, an, cS, cT, a7, fE, ao, a8 int32
	var a9, cU, cV, fF, fG, ap, aq, fH, fI, T, fJ, cW, ar, cX, cY, D int32
	var fK, cZ, c0, ba, bb, c1, q, c2, c3, bc, c4, c5, c6, c7, c8, c9 int32
	var da, bd, db, dc, E, be, dd, de, as, e, df, dg, dh, fL, di, fM int32
	var dj, fN, at, bf, fO, fP, au, fQ, dk, U, dl, dm, dn, do, dp, fR int32
	var fS, av, dq, fT, fU, fV, aw, fW, fX, fY, dr, fZ, f0, ds, f1, dt int32
	var f2, du, dv, dw, dx, dy, bg, dz, dA, f3, ax, bh, f4, f5, ay, f6 int32
	var dB, V, F, dC, dD, bi, dE, dF, dG, dH, dI, dJ, dK, bj, dL, dM int32
	var f7, p, dN, v, dO, f8, G, dP, dQ, f9, dR, dS, dT, dU, bk, bl int32
	var W, bm, d, dV, dW, bn, ga, dX, gb, dY, gc, az, bo, gd, ge, aA int32
	var gf, dZ, H, d0, X, w, d1, gg, I, d2, d3, gh, d4, d5, gi, gj int32
	var aB, gk, gl, gm, d6, gn, gp, d7, gq, d8, gr, d9, ea, eb, ec, ed int32
	var bp, ee, ef, eg, bq, br, eh, ei, ej, bs, ek, gs, el, bt, bu, em int32
	var en, eo, gt, gu, aC, ep, gv, gw, aD, bv, gx, gy, aE, gz, eq, J int32
	var K, er, es, bw, et, eu, ev, ew, ex, ey, ez, bx, eA, eB, eC, r int32
	var Y, eD, gA, eE, gB, eF, by, eG, eH, eI, eJ, eK, eL, eM, z, eN int32
	var eO, k, l, c int32
	var gC, n, L, eP, bz, aF, bA, eQ, gD, gE, s, bB, eR, gF, gG, gH float64
	var eS, eT, aG, eU, eV, eW, eX, eY, bC, eZ, bD, bE, Z, bF, aa, e0 float64
	var bG, e1, bH, bI, t, ab, bJ, e2, bK, h, A, e3, bL, gI, gJ, gK float64
	var aH, N, e4, bM, aI, O, e5, bN, gL, gM, u, bO, e6, aJ, bP, e7 float64
	var e8, e9, gN, gO, fa, fb, gP, gQ, fc, fd, fe int64
	_, _, _, _, _, _ = fw, fx, fJ, fK, fS, gu
	ff = m.G0
	i = ff - 48
	m.G0 = i
	if l3 == 0 {
		goto al
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aK = fg + l2
v:
	P = 0
	bQ = Fn4625(m, l1, l2, P, l3, 19653748, 1, 2, P, P, i+8)
	a = m.M
	if bQ == P {
		c = P
		goto a
	}
	aL = bQ
	bR = aK
am:
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bR == 1 {
		goto an
	}
	B = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	j = Fn591(m, bS)
	a = m.M
	if j != 0 {
		goto ao
	}
	c = 0
a:
	m.G0 = i + 48
	return c
al:
	if l1 == 0 {
		aK = l2
		goto v
	}
	if 2 <= uint32(l2+-1) {
		aK = l2
		goto v
	}
	aL = l1
	bR = l2
	goto am
b:
	Fn2323(m, k)
	a = m.M
	c = l
	goto a
i:
	cb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cb == 19610276 {
		goto ap
	}
	E = o
	be = cb
aq:
	if be != 19603868 {
		p = E
		dN = be
		goto w
	}
	gC = *(*float64)(unsafe.Add(a, uint32(E+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto x
	}
	Fn2323(m, E)
	a = m.M
x:
	n = gC
	L = float64(0)
y:
	e8 = base.I64_reinterpret_f64(L) & 9223372036854775807
	if 9218868437227405311 < e8 {
		goto ar
	}
	eP = base.F64_add(n, L)
as:
	if e8 == 0 {
		goto at
	}
	bz = eP
au:
	as = 0
av:
	if as != 0 {
		goto aw
	}
	e = Fn592(m, b)
	a = m.M
	if e != 0 {
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < df {
		goto z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	if dg != 0 {
		goto z
	}
	Fn2323(m, b)
	a = m.M
z:
	dh = 0
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*int32)(unsafe.Add(a, uint32(fL+88)))
	if di == dh {
		dj = dh
		goto ay
	}
	fM = *(*int32)(unsafe.Add(a, uint32(di+4)))
	dj = fM
ay:
	if dj == 0 {
		goto az
	}
	c = 0
	goto a
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if bX&268435456 == 0 {
		goto aB
	}
	aM = 0
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, fh, 16943833)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		c = aM
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ == 0 {
		k = j
		l = aM
		goto b
	}
	c = aM
	goto a
A:
	ac = 0
	bU = Fn1784(m, ac)
	a = m.M
	if bU != 0 {
		o = bU
		b = Q
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		c = ac
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW == 0 {
		k = Q
		l = ac
		goto b
	}
	c = ac
	goto a
ao:
	if B != 0 {
		goto aA
	}
	Q = j
	goto A
an:
	bT = Fn591(m, bS)
	a = m.M
	if bT != 0 {
		Q = bT
		goto A
	}
	c = 0
	goto a
aB:
	if bX&134217728 == 0 {
		goto aC
	}
	aN = 0
	fi = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, fi, 16943783)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		c = aN
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 == 0 {
		k = j
		l = aN
		goto b
	}
	c = aN
	goto a
aC:
	if ad == 19573120 {
		goto aD
	}
	b2 = 19573120
	aO = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if aO != 0 {
		goto aE
	}
	aP = ad
aF:
	if aP != b2 {
		goto aG
	}
	aS = 1
B:
	if aS == 0 {
		goto aH
	}
aD:
	aT = 0
	fk = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, fk, 16943729)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		c = aT
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 == 0 {
		k = j
		l = aT
		goto b
	}
	c = aT
	goto a
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ca {
		o = B
		b = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ca + 1
	o = B
	b = j
	goto i
j:
	aS = aR
	goto B
aE:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if b5 < 1 {
		aR = b4
		goto j
	}
	aQ = aO + 16
	b6 = b5
aI:
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fj == b2 {
		goto aJ
	}
	b7 = b6 + -1
	if b7 == 0 {
		aR = b4
		goto j
	}
	aQ = aQ + 4
	b6 = b7
	goto aI
aK:
	aR = 0
	goto j
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if b3 != 0 {
		aP = b3
		goto aF
	}
	goto aK
aJ:
	aS = 1
	goto B
ap:
	cc = i + 32
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	if o != 0 {
		goto aL
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aW = -1
C:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if fq == 0 {
		goto aM
	}
	aY = o
D:
	cr = aY
	cs = 1
aN:
	aZ = cr
	ct = o
	a0 = cs
	cu = aW
E:
	switch a0 {
	case 0:
		goto aO
	default:
	}
	a1 = aZ
	f = cu
F:
	ah = a1
aP:
	if ah != 0 {
		goto aQ
	}
	g = Fn592(m, b)
	a = m.M
	if g != 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		goto G
	}
	Fn2323(m, b)
	a = m.M
G:
	a2 = 0
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*int32)(unsafe.Add(a, uint32(fr+88)))
	if cx == a2 {
		cy = a2
		goto aS
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	cy = fs
aS:
	if cy != 0 {
		c = a2
		goto a
	}
	if 1029 < uint32(f+5) {
		goto aT
	}
	S = f<<4 + 19674560
c:
	c = S
	goto a
aL:
	fl = *(*int32)(unsafe.Add(a, uint32(o+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+84)))
	cd = fm & 16777216
	if cd != 0 {
		x = o
		goto H
	}
	ce = Fn509(m, o)
	a = m.M
	if ce != 0 {
		x = ce
		goto H
	}
	aW = -1
	goto C
H:
	ae = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if 15 < uint32(ae) {
		goto aU
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ag = fn * (1 - ae&3)
k:
	if cd != 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto l
	}
	Fn2323(m, x)
	a = m.M
l:
	aW = ag
	goto C
aU:
	cf = 3
	cg = int32(uint32(ae) >> (uint(cf) % 32))
	ch = ae & cf
	ci = 1 - ch
	cj = cg<<2 + x
	fo = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	aU = fo
	aV = cj + 4
	ck = cg + -1
aV:
	if 4 <= uint32(aU) {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	af = fp | aU<<30
	cl = ck + -1
	if 0 < cl {
		aU = af
		aV = aV + -4
		ck = cl
		goto aV
	}
	if af < 0 {
		goto aW
	}
	ag = af * ci
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ci
	ag = -1
	goto k
aW:
	if uint32(ch) < 2 {
		goto m
	}
	cm = -2147483648
	if af == cm {
		ag = cm
		goto k
	}
	goto m
aM:
	aX = 0
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		aY = aX
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		aY = aX
		goto D
	}
	cr = aX
	cs = 0
	goto aN
aX:
	bd = 0
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		c = bd
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc == 0 {
		k = b
		l = bd
		goto b
	}
	c = bd
	goto a
aO:
	Fn2323(m, ct)
	a = m.M
	aZ = 0
	a0 = 1
	goto E
d:
	if 1029 < uint32(f+5) {
		goto aY
	}
	q = f<<4 + 19674560
e:
	if q != 0 {
		goto aZ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto I
	}
	Fn2323(m, g)
	a = m.M
I:
	bc = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		c = bc
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	if c5 == 0 {
		k = b
		l = bc
		goto b
	}
	c = bc
	goto a
a0:
	aZ = a9
	ct = g
	a0 = 0
	cu = a8
	goto E
aQ:
	fF = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	E = ah
	be = fF
	goto aq
aR:
	cF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cF == 19610276 {
		goto a1
	}
	if cF != 19571784 {
		goto d
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(cG) {
		goto a2
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ao = fy * (1 - cG&3)
a3:
	if f < 0 {
		goto a4
	}
	if ao <= f^2147483647 {
		goto J
	}
	goto d
aT:
	if 2147483646 < uint32(f+1073741823) {
		goto a5
	}
	ft = 0
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	if aj == ft {
		goto a6
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14]))) = fv + -1
	Fn2386(m, aj)
	a = m.M
	ak = aj
a7:
	cA = f >> 31
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = f ^ cA - cA
	cB = 8
	*(*int32)(unsafe.Add(a, uint32(ak+cB))) = int32(uint32(f)>>30)&2 | cB
	S = ak
	goto c
a5:
	C = Fn2589(m, 20)
	a = m.M
	if C != 0 {
		goto a8
	}
	fx = Fn4493(m)
	a = m.M
	S = 0
	goto c
a6:
	R = Fn2589(m, 16)
	a = m.M
	if R == 0 {
		fw = Fn4493(m)
		a = m.M
		S = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 19610276
	cz = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < cz {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = cz + 1
a9:
	Fn2386(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 1
	ak = R
	goto a7
a8:
	cC = f >> 31
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19610276
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = cD + 1
ba:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = int32(uint32(f)>>30)&2 | 16
	a3 = C + 12
	a4 = f ^ cC - cC
bb:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 & 1073741823
	cE = int32(uint32(a4) >> 30)
	if cE != 0 {
		a3 = a3 + 4
		a4 = cE
		goto bb
	}
	S = C
	goto c
a2:
	cH = i + 32
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	if g != 0 {
		goto bc
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	a7 = -1
K:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if fE != 0 {
		goto d
	}
	ao = a7
	goto a3
bc:
	fz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+84)))
	cI = fA & 16777216
	if cI != 0 {
		y = g
		goto L
	}
	cJ = Fn509(m, g)
	a = m.M
	if cJ != 0 {
		y = cJ
		goto L
	}
	a7 = -1
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 15 < uint32(al) {
		goto bd
	}
	fB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	an = fB * (1 - al&3)
n:
	if cI != 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto o
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto o
	}
	Fn2323(m, y)
	a = m.M
o:
	a7 = an
	goto K
bd:
	cK = 3
	cL = int32(uint32(al) >> (uint(cK) % 32))
	cM = al & cK
	cN = 1 - cM
	cO = cL<<2 + y
	fC = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	a5 = fC
	a6 = cO + 4
	cP = cL + -1
be:
	if 4 <= uint32(a5) {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a6)))
	am = fD | a5<<30
	cQ = cP + -1
	if 0 < cQ {
		a5 = am
		a6 = a6 + -4
		cP = cQ
		goto be
	}
	if am < 0 {
		goto bf
	}
	an = am * cN
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(cH))) = cN
	an = -1
	goto n
bf:
	if uint32(cM) < 2 {
		goto p
	}
	cR = -2147483648
	if am == cR {
		an = cR
		goto n
	}
	goto p
J:
	a8 = ao + f
	a9 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		a1 = a9
		f = a8
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV == 0 {
		goto a0
	}
	a1 = a9
	f = a8
	goto F
a4:
	if ao < -2147483648-f {
		goto d
	}
	goto J
aZ:
	c6 = Fn547(m, q, g)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto M
	}
	Fn2323(m, q)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto N
	}
	Fn2323(m, g)
	a = m.M
N:
	if c6 != 0 {
		ah = c6
		goto aP
	}
	goto aX
aY:
	if 2147483646 < uint32(f+1073741823) {
		goto bg
	}
	fG = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	if aq == fG {
		goto bh
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13]))) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14]))) = fI + -1
	Fn2386(m, aq)
	a = m.M
	ar = aq
bi:
	cX = f >> 31
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = f ^ cX - cX
	cY = 8
	*(*int32)(unsafe.Add(a, uint32(ar+cY))) = int32(uint32(f)>>30)&2 | cY
	q = ar
	goto e
bg:
	D = Fn2589(m, 20)
	a = m.M
	if D != 0 {
		goto bj
	}
	fK = Fn4493(m)
	a = m.M
	q = 0
	goto e
bh:
	T = Fn2589(m, 16)
	a = m.M
	if T == 0 {
		fJ = Fn4493(m)
		a = m.M
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 19610276
	cW = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < cW {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = cW + 1
bk:
	Fn2386(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 1
	ar = T
	goto bi
bj:
	cZ = f >> 31
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19610276
	c0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < c0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = c0 + 1
bl:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+8))) = int32(uint32(f)>>30)&2 | 16
	ba = D + 12
	bb = f ^ cZ - cZ
bm:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb & 1073741823
	c1 = int32(uint32(bb) >> 30)
	if c1 != 0 {
		ba = ba + 4
		bb = c1
		goto bm
	}
	q = D
	goto e
w:
	if dN == 19579228 {
		goto bn
	}
	eC = p
bo:
	r = eC
bp:
	Y = Fn592(m, b)
	a = m.M
	if Y != 0 {
		goto bq
	}
	eD = 0
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = *(*int32)(unsafe.Add(a, uint32(gA+88)))
	if eE == eD {
		eF = eD
		goto br
	}
	gB = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	eF = gB
br:
	if eF != 0 {
		goto bs
	}
	z = r
f:
	eN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eN {
		c = z
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	if eO != 0 {
		c = z
		goto a
	}
	k = b
	l = z
	goto b
aw:
	f7 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	p = as
	dN = f7
	goto w
bt:
	bj = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dL {
		c = bj
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	if dM == 0 {
		k = b
		l = bj
		goto b
	}
	c = bj
	goto a
ar:
	eP = n
	goto as
at:
	bz = n
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dm != 19603868 {
		goto bu
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e+8)))
	bA = base.F64_add(n, aF)
	if base.F64_ge(base.F64_abs(n), base.F64_abs(aF)) != 0 {
		goto bv
	}
	eQ = base.F64_add(n, base.F64_sub(aF, bA))
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, _consts[44]))
	if dp == 0 {
		goto bx
	}
	fR = *(*int32)(unsafe.Add(a, _consts[45]))
	fS = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, fR)
	a = m.M
bx:
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	dq = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
	if 99 < uint32(dq) {
		goto by
	}
	fT = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47]))) = e
q:
	n = bA
	L = base.F64_add(L, eQ)
	goto y
az:
	fN = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[47])))
	if bf == fN {
		goto bz
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[47]))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46]))) = fP + -1
	U = bf
O:
	Fn2386(m, U)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(U+8))) = bz
	dl = U
bA:
	c = dl
	goto a
bz:
	au = Fn2589(m, 16)
	a = m.M
	if au == 0 {
		fQ = Fn4493(m)
		a = m.M
		dl = fQ
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 19603868
	dk = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < dk {
		U = au
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = dk + 1
	U = au
	goto O
bu:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dm+87))))
	if fU&1 == 0 {
		goto bB
	}
	fV = m.G0
	aw = fV - 16
	m.G0 = aw
	if e != 0 {
		goto bC
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	s = float64(-1)
g:
	m.G0 = aw + 16
	if base.F64_ne(s, float64(-1)) != 0 {
		goto bD
	}
	ds = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*int32)(unsafe.Add(a, uint32(f1+88)))
	if dt == ds {
		du = ds
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	du = f2
bE:
	if du != 0 {
		goto bF
	}
bD:
	bB = base.F64_add(n, s)
	if base.F64_ge(base.F64_abs(n), base.F64_abs(s)) != 0 {
		goto bG
	}
	eR = base.F64_add(n, base.F64_sub(s, bB))
bH:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto P
	}
	Fn2323(m, e)
	a = m.M
P:
	n = bB
	L = base.F64_add(L, eR)
	goto y
bv:
	eQ = base.F64_add(aF, base.F64_sub(n, bA))
	goto bw
by:
	Fn2592(m, e)
	a = m.M
	goto q
bB:
	f3 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	if bh == f3 {
		goto bI
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46]))) = f5 + -1
	V = bh
Q:
	Fn2386(m, V)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(V+8))) = bz
	F = V
bJ:
	if F != 0 {
		goto bK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto R
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto R
	}
	Fn2323(m, e)
	a = m.M
R:
	bi = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		c = bi
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	if dF == 0 {
		k = b
		l = bi
		goto b
	}
	c = bi
	goto a
bF:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto S
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto S
	}
	Fn2323(m, e)
	a = m.M
S:
	bg = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dz {
		c = bg
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	if dA == 0 {
		k = b
		l = bg
		goto b
	}
	c = bg
	goto a
bC:
	fW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if fX&1 == 0 {
		fY = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, fY, 16928100)
		a = m.M
		s = float64(-1)
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(dr)) {
		fZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
		s = base.F64_convert_i32_s(fZ * (1 - dr&3))
		goto g
	}
	gD = Fn1840(m, e, aw+8)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if !(e9 < 1025) {
		f0 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, f0, 16799542)
		a = m.M
		s = float64(-1)
		goto g
	}
	gE = Fn9437(m, gD, base.I32_wrap_i64(e9))
	a = m.M
	s = gE
	goto g
bG:
	eR = base.F64_add(s, base.F64_sub(n, bB))
	goto bH
bK:
	dG = Fn547(m, F, e)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dH {
		goto T
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dI
	if dI != 0 {
		goto T
	}
	Fn2323(m, F)
	a = m.M
T:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto U
	}
	Fn2323(m, e)
	a = m.M
U:
	if dG != 0 {
		as = dG
		goto av
	}
	goto bt
bI:
	ay = Fn2589(m, 16)
	a = m.M
	if ay == 0 {
		f6 = Fn4493(m)
		a = m.M
		F = f6
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 19603868
	dB = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < dB {
		V = ay
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = dB + 1
	V = ay
	goto Q
bn:
	v = i + 32
	dO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dO == 19579228 {
		goto bL
	}
	f8 = Fn2866(m, dO, 19579228)
	a = m.M
	if f8 == 0 {
		goto bM
	}
bL:
	gN = *(*int64)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(v))) = gO
r:
	eS = *(*float64)(unsafe.Add(a, uint32(i)+40))
	eT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if dR <= 1073741823 {
		goto bN
	}
	eU = float64(0)
	eV = float64(0)
bO:
	dT = 1
	eW = eU
	eX = eV
bP:
	bk = p
	W = dT
	bC = eS
	bD = eT
	Z = eT
	aa = eS
	bG = eW
	bH = eX
	dU = bk
	bl = W
	eY = bC
	eZ = bD
	bE = Z
	bF = aa
	e0 = bG
	e1 = bH
V:
	switch bl {
	case 0:
		goto bQ
	default:
	}
	bI = bE
	t = bF
	ab = e0
	bJ = e1
W:
	fa = base.I64_reinterpret_f64(ab) & 9223372036854775807
	if 9218868437227405311 < fa {
		goto bR
	}
	e2 = base.F64_add(t, ab)
bS:
	if fa == 0 {
		goto bT
	}
	bK = e2
bU:
	h = bI
	A = bJ
X:
	fb = base.I64_reinterpret_f64(A) & 9223372036854775807
	if 9218868437227405311 < fb {
		goto bV
	}
	e3 = base.F64_add(h, A)
bW:
	if fb == 0 {
		goto bX
	}
	bL = e3
bY:
	bm = 0
bZ:
	if bm != 0 {
		eC = bm
		goto bo
	}
	d = Fn592(m, b)
	a = m.M
	if d != 0 {
		goto b0
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	if dW != 0 {
		goto Y
	}
	Fn2323(m, b)
	a = m.M
Y:
	bn = 0
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(ga+88)))
	if dX == bn {
		dY = bn
		goto b1
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	dY = gb
b1:
	if dY != 0 {
		c = bn
		goto a
	}
	gc = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	if bo == gc {
		goto b2
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49]))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[50]))) = ge + -1
	H = bo
Z:
	Fn2386(m, H)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(H+16))) = bK
	*(*float64)(unsafe.Add(a, uint32(H+8))) = bL
	d0 = H
b3:
	c = d0
	goto a
bM:
	G = Fn1056(m, p)
	a = m.M
	if G == 0 {
		goto b4
	}
	gF = *(*float64)(unsafe.Add(a, uint32(G+16)))
	gG = *(*float64)(unsafe.Add(a, uint32(G+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto aa
	}
	Fn2323(m, G)
	a = m.M
aa:
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = gF
	*(*float64)(unsafe.Add(a, uint32(v))) = gG
	goto r
b4:
	f9 = Fn4469(m)
	a = m.M
	if f9 != 0 {
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(v))) = -4616189618054758400
		goto r
	}
	gH = Fn1450(m, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(v))) = gH
	goto r
bN:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	aG = float64(0)
	if dS != 0 {
		eU = aG
		eV = aG
		goto bO
	}
	dT = 0
	eW = aG
	eX = aG
	goto bP
bQ:
	Fn2323(m, dU)
	a = m.M
	W = 1
	Z = eZ
	aa = eY
	bl = W
	bE = Z
	bF = aa
	goto V
b5:
	bk = d
	W = 0
	bC = N
	bD = O
	Z = O
	aa = N
	bG = bM
	bH = bN
	dU = bk
	bl = W
	eY = bC
	eZ = bD
	bE = Z
	bF = aa
	e0 = bG
	e1 = bH
	goto V
b6:
	bx = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eA {
		c = bx
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	if eB == 0 {
		k = b
		l = bx
		goto b
	}
	c = bx
	goto a
bR:
	e2 = t
	goto bS
bT:
	bK = t
	goto bU
bV:
	e3 = h
	goto bW
bX:
	bL = h
	goto bY
b0:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if X != 19579228 {
		goto b7
	}
	w = i + 16
	d1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d1 == 19579228 {
		goto b8
	}
	gg = Fn2866(m, d1, 19579228)
	a = m.M
	if gg == 0 {
		goto b9
	}
b8:
	gP = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(w))) = gQ
s:
	fc = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fd
	aH = base.F64_reinterpret_i64(fc)
	N = base.F64_add(t, aH)
	if base.F64_ge(base.F64_abs(t), base.F64_abs(aH)) != 0 {
		goto ca
	}
	e4 = base.F64_add(t, base.F64_sub(aH, N))
cb:
	bM = base.F64_add(ab, e4)
	aI = base.F64_reinterpret_i64(fd)
	O = base.F64_add(h, aI)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(aI)) != 0 {
		goto cc
	}
	e5 = base.F64_add(h, base.F64_sub(aI, O))
cd:
	bN = base.F64_add(A, e5)
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		bI = O
		t = N
		ab = bM
		bJ = bN
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		goto b5
	}
	bI = O
	t = N
	ab = bM
	bJ = bN
	goto W
b2:
	aA = Fn2589(m, 24)
	a = m.M
	if aA == 0 {
		gf = Fn4493(m)
		a = m.M
		d0 = gf
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 19579228
	dZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < dZ {
		H = aA
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = dZ + 1
	H = aA
	goto Z
b7:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if gi&1 == 0 {
		goto ce
	}
	gj = m.G0
	aB = gj - 16
	m.G0 = aB
	if d != 0 {
		goto cf
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	u = float64(-1)
h:
	m.G0 = aB + 16
	if base.F64_ne(u, float64(-1)) != 0 {
		goto cg
	}
	d7 = 0
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*int32)(unsafe.Add(a, uint32(gq+88)))
	if d8 == d7 {
		d9 = d7
		goto ch
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	d9 = gr
ch:
	if d9 != 0 {
		goto ci
	}
cg:
	bO = base.F64_add(h, u)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(u)) != 0 {
		goto cj
	}
	e6 = base.F64_add(h, base.F64_sub(u, bO))
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto ab
	}
	Fn2323(m, d)
	a = m.M
ab:
	h = bO
	A = base.F64_add(A, e6)
	goto X
b9:
	I = Fn1056(m, d)
	a = m.M
	if I == 0 {
		goto cl
	}
	gI = *(*float64)(unsafe.Add(a, uint32(I+16)))
	gJ = *(*float64)(unsafe.Add(a, uint32(I+8)))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d3
	if d3 != 0 {
		goto ac
	}
	Fn2323(m, I)
	a = m.M
ac:
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = gI
	*(*float64)(unsafe.Add(a, uint32(w))) = gJ
	goto s
cl:
	gh = Fn4469(m)
	a = m.M
	if gh != 0 {
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(w))) = -4616189618054758400
		goto s
	}
	gK = Fn1450(m, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(w))) = gK
	goto s
ca:
	e4 = base.F64_add(aH, base.F64_sub(t, N))
	goto cb
cc:
	e5 = base.F64_add(aI, base.F64_sub(h, O))
	goto cd
ce:
	if X == 19603868 {
		goto cm
	}
	eg = 19603868
	bq = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if bq != 0 {
		goto cn
	}
	br = X
co:
	if br != eg {
		goto cp
	}
	bu = 1
ad:
	if bu == 0 {
		goto cq
	}
cm:
	aJ = *(*float64)(unsafe.Add(a, uint32(d+8)))
	bP = base.F64_add(h, aJ)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(aJ)) != 0 {
		goto cr
	}
	e7 = base.F64_add(h, base.F64_sub(aJ, bP))
cs:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, _consts[44]))
	if eo == 0 {
		goto ct
	}
	gt = *(*int32)(unsafe.Add(a, _consts[45]))
	gu = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, gt)
	a = m.M
ct:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[46])))
	if 99 < uint32(ep) {
		goto cu
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[46]))) = ep + 1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[47]))) = d
t:
	h = bP
	A = base.F64_add(A, e7)
	goto X
ci:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto ae
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto ae
	}
	Fn2323(m, d)
	a = m.M
ae:
	bp = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ee {
		c = bp
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	if ef == 0 {
		k = b
		l = bp
		goto b
	}
	c = bp
	goto a
cf:
	gk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+87))))
	if gl&1 == 0 {
		gm = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, gm, 16928100)
		a = m.M
		u = float64(-1)
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(d6)) {
		gn = *(*int32)(unsafe.Add(a, uint32(d+12)))
		u = base.F64_convert_i32_s(gn * (1 - d6&3))
		goto h
	}
	gL = Fn1840(m, d, aB+8)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if !(fe < 1025) {
		gp = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, gp, 16799542)
		a = m.M
		u = float64(-1)
		goto h
	}
	gM = Fn9437(m, gL, base.I32_wrap_i64(fe))
	a = m.M
	u = gM
	goto h
cj:
	e6 = base.F64_add(u, base.F64_sub(h, bO))
	goto ck
cq:
	gw = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
	if bv == gw {
		goto cv
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[49]))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[50]))) = gy + -1
	J = bv
af:
	Fn2386(m, J)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(J+16))) = bK
	*(*float64)(unsafe.Add(a, uint32(J+8))) = bL
	K = J
cw:
	if K != 0 {
		goto cx
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto ag
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto ag
	}
	Fn2323(m, d)
	a = m.M
ag:
	bw = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		c = bw
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	if eu == 0 {
		k = b
		l = bw
		goto b
	}
	c = bw
	goto a
u:
	bu = bt
	goto ad
cn:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if ej < 1 {
		bt = ei
		goto u
	}
	bs = bq + 16
	ek = ej
cy:
	gs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gs == eg {
		goto cz
	}
	el = ek + -1
	if el == 0 {
		bt = ei
		goto u
	}
	bs = bs + 4
	ek = el
	goto cy
cA:
	bt = 0
	goto u
cp:
	eh = *(*int32)(unsafe.Add(a, uint32(br+128)))
	if eh != 0 {
		br = eh
		goto co
	}
	goto cA
cz:
	bu = 1
	goto ad
cr:
	e7 = base.F64_add(aJ, base.F64_sub(h, bP))
	goto cs
cu:
	Fn2592(m, d)
	a = m.M
	goto t
cx:
	ev = Fn547(m, K, d)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ah
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ah
	}
	Fn2323(m, K)
	a = m.M
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto ai
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto ai
	}
	Fn2323(m, d)
	a = m.M
ai:
	if ev != 0 {
		bm = ev
		goto bZ
	}
	goto b6
cv:
	aE = Fn2589(m, 24)
	a = m.M
	if aE == 0 {
		gz = Fn4493(m)
		a = m.M
		K = gz
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = 19579228
	eq = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < eq {
		J = aE
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = eq + 1
	J = aE
	goto af
cB:
	z = 0
	goto f
bq:
	eI = Fn547(m, r, Y)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto aj
	}
	Fn2323(m, r)
	a = m.M
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto ak
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto ak
	}
	Fn2323(m, Y)
	a = m.M
ak:
	if eI != 0 {
		r = eI
		goto bp
	}
	goto cB
bs:
	by = 0
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		z = by
		goto f
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eH
	if eH != 0 {
		z = by
		goto f
	}
	Fn2323(m, r)
	a = m.M
	z = by
	goto f
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var en, k, ba, bb, bc, al, bd, be, bf, bg, bh, bi, am, eo, bj, c int32
	var ep, eq, er, u, l, bk, bl, bm, bn, bo, bp, an, bq, es, br, et int32
	var bs, bt, B, bu, ao, C, bv, eu, D, bw, E, bx, ev, F, ap, by int32
	var bz, bA, bB, bC, G, aq, ar, bD, bE, bF, bG, as, bH, bI, bJ, bK int32
	var bL, n, ew, at, ex, ey, bM, bN, v, bO, bP, i, bQ, bR, bS, bT int32
	var bU, bV, au, bW, ez, bX, eA, bY, bZ, H, b0, av, I, b1, eB, J int32
	var b2, aw, b3, b4, b5, b6, b7, b8, eC, q, ax, eD, eE, b9, ca, w int32
	var cb, cc, d, cd, ce, cf, cg, ch, ci, ay, cj, eF, ck, cl, eG, cm int32
	var eH, cn, co, cp, cq, K, L, cr, N, cs, O, ct, cu, cv, cw, cx int32
	var cy, cz, az, aA, aB, cA, P, cB, eI, Q, cC, cD, cE, eJ, cF, cG int32
	var R, cH, cI, eK, cJ, cK, aC, cL, cM, eL, eM, cN, cO, e, cP, eN int32
	var cQ, cR, cS, cT, cU, cV, aD, cW, eO, cX, eP, S, cY, T, cZ, c0 int32
	var U, c1, c2, c3, aE, eQ, c4, c5, aF, aG, c6, c7, eR, V, eS, j int32
	var c8, c9, da, db, dc, aH, dd, eT, de, eU, W, df, X, dg, dh, Y int32
	var di, dj, dk, Z, dl, dm, x, o, dn, eV, do, dp, dq, dr, aI, ds int32
	var eW, dt, eX, r, aJ, aK, aa, aL, p, ab, f, eY, eZ, ac, aM, du int32
	var aN, dv, aO, dw, aP, dx, aQ, ad, aR, ae, af, aS, ag, dy, e0, dz int32
	var dA, e1, dB, aT, ah, s, e2, dC, dD, e3, dE, dF, e4, e5, dG, aU int32
	var e6, e7, dH, dI, y, dJ, g, dK, dL, dM, dN, aV, dO, e8, dP, e9 int32
	var aW, dQ, aX, dR, aY, dS, aZ, dT, a0, dU, a1, fa, fb, t, a2, fc int32
	var fd, dV, dW, z, dX, dY, h, dZ, d0, d1, d2, d3, a3, d4, fe, d5 int32
	var ff, d6, d7, d8, ai, aj, a4, d9, a5, ea, eb, ec, ed, ee, ef, ak int32
	var eg, a6, eh, fg, a7, ei, a8, A, ej, fh, ek, a9, el, em, b int32
	en = m.G0
	k = en - 16
	m.G0 = k
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ba != 19658056 {
		goto I
	}
	bb = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = bb << (uint(int32(uint32(l2)>>(uint(l1)%32))) % 32)
	if bc&al == 0 {
		b = bb
		goto a
	}
	bd = l0 + 16
	be = int32(int64(al) + int64(int32(-1)))
	bf = base.I32_popcnt(bc & be)
	bg = *(*int32)(unsafe.Add(a, uint32(bd+bf<<3)))
	if bg != 0 {
		goto J
	}
	bh = 1
	bi = bf << (uint(bh) % 32)
	am = bi | bh
	eo = *(*int32)(unsafe.Add(a, uint32(bd+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	bj = Fn4674(m, eo, l1+5, l2, l3, k+8)
	a = m.M
	if bj != 3 {
		b = bj
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ep != 19658056 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if eq&-2 != 2 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if er == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto K
	}
	E = 19731608
i:
	bx = 12
	ev = *(*int32)(unsafe.Add(a, uint32(l0+bx)))
	*(*int32)(unsafe.Add(a, uint32(E+bx))) = ev
	F = E
L:
	if F != 0 {
		goto M
	}
	ap = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		b = ap
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		b = ap
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = ap
a:
	m.G0 = k + 16
	return b
b:
	b = 3
	goto a
d:
	ej = 12
	fh = *(*int32)(unsafe.Add(a, uint32(l0+ej)))
	*(*int32)(unsafe.Add(a, uint32(A+ej))) = fh
	ek = A + am<<2 + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = c
	el = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = em
	if em != 0 {
		goto j
	}
	Fn2323(m, a9)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	goto b
I:
	if ba != 19657844 {
		goto N
	}
	cG = l0 + 8
	R = int32(uint32(l2)>>(uint(l1)%32)) & 31
	cH = *(*int32)(unsafe.Add(a, uint32(cG+R<<2)))
	if cH != 0 {
		goto O
	}
	b = 1
	goto a
J:
	b5 = 0
	b6 = Fn2344(m, bg, l3, 2)
	a = m.M
	if b6 < b5 {
		b = b5
		goto a
	}
	if b6 != 0 {
		goto P
	}
	b = 1
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto Q
	}
	A = 19731608
	goto d
M:
	bA = 16
	bB = F + bA
	bC = bB + bi<<2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+bA)))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	if G == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto e
	}
	Fn2323(m, G)
	a = m.M
e:
	bG = bB + am<<2
	as = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
S:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ
	if bJ != 0 {
		goto k
	}
	Fn2323(m, as)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	goto b
K:
	l = Fn4590(m, 19658056, u)
	a = m.M
	if l == 0 {
		F = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l+8))) = u
	if u < 1 {
		goto m
	}
	bk = u << 2
	if bk == 0 {
		goto m
	}
	base.MemoryFill(m, l+16, int32(0), bk)
m:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+3836)))
	bo = bn + 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = l + -8
	*(*int32)(unsafe.Add(a, uint32(bp))) = an
	bq = l + -4
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp | es&3
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bl
	br = bm + 3824
	et = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = et + bs
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo))) = an
	bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bt < bs {
		E = l
		goto i
	}
	B = 16
	bu = bl
	ao = bt
T:
	C = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C == 0 {
		D = ao
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		D = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
	eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = eu
n:
	*(*int32)(unsafe.Add(a, uint32(l+B))) = C
	bw = bu + 1
	if bw < D {
		B = B + 4
		bu = bw
		ao = D
		goto T
	}
	E = l
	goto i
Q:
	ew = 19658056
	if -1 < n {
		goto U
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	i = 0
V:
	if i == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = n
	if n < 1 {
		goto o
	}
	bQ = n << 2
	if bQ == 0 {
		goto o
	}
	base.MemoryFill(m, i+16, int32(0), bQ)
o:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+3836)))
	bU = bT + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	au = i + -8
	*(*int32)(unsafe.Add(a, uint32(bV))) = au
	bW = i + -4
	ez = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV | ez&3
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bR
	bX = bS + 3824
	eA = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eA + bY
	*(*int32)(unsafe.Add(a, uint32(au))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bZ < bY {
		A = i
		goto d
	}
	H = 16
	b0 = bR
	av = bZ
X:
	I = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if I == 0 {
		J = av
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		J = av
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	eB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = eB
p:
	*(*int32)(unsafe.Add(a, uint32(i+H))) = I
	b2 = b0 + 1
	if J <= b2 {
		A = i
		goto d
	}
	H = H + 4
	b0 = b2
	av = J
	goto X
W:
	aw = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		b = aw
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		b = aw
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = aw
	goto a
U:
	at = 0
	ex = *(*int32)(unsafe.Add(a, _consts[52]))
	ey = *(*int32)(unsafe.Add(a, _consts[53]))
	bM = 3
	bN = *(*int32)(unsafe.Add(a, _consts[54]))
	v = Fn4589(m, (ex+ey*n+bM)&-4, (int32(uint32(bN)>>14)&1+base.B2i32(bN&24 != at))<<(uint(bM)%32))
	a = m.M
	if v == at {
		bP = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = ew
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bO + 1
Z:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = n
	bP = v
Y:
	i = bP
	goto V
P:
	b7 = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b8&-2 == b7 {
		b = b7
		goto a
	}
	eC = 19658056
	q = b8 + -2
	if -1 < q {
		goto aa
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	d = 0
ab:
	if d == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	if q < 1 {
		goto q
	}
	cd = q << 2
	if cd == 0 {
		goto q
	}
	base.MemoryFill(m, d+16, int32(0), cd)
q:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+3836)))
	ch = cg + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = d + -8
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	cj = d + -4
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci | eF&3
	ck = 12
	*(*int32)(unsafe.Add(a, uint32(d+ck))) = ce
	cl = cf + 3824
	eG = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eG + cm
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay
	eH = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	cn = eH & be
	co = base.I32_popcnt(cn)
	cp = co << (uint(cm) % 32)
	if cn == ce {
		goto ad
	}
	cq = 20
	K = l0 + cq
	L = d + cq
	cr = cp
ae:
	N = *(*int32)(unsafe.Add(a, uint32(K+-4)))
	if N == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cs + 1
r:
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = N
	O = *(*int32)(unsafe.Add(a, uint32(K)))
	if O == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ct + 1
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	cu = 8
	cv = cr + -2
	if cv != 0 {
		K = K + cu
		L = L + cu
		cr = cv
		goto ae
	}
ad:
	cw = cp + 2
	cx = l0 + 8
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(cy) <= uint32(cw) {
		goto af
	}
	cz = co << 3
	az = cy
	aA = cz + d + 16
	aB = cz + l0 + 24
	cA = cw
ag:
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	if P == 0 {
		Q = az
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		Q = az
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cB + 1
	eI = *(*int32)(unsafe.Add(a, uint32(cx)))
	Q = eI
t:
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	cC = 4
	cD = cA + 1
	if uint32(cD) < uint32(Q) {
		az = Q
		aA = aA + cC
		aB = aB + cC
		cA = cD
		goto ag
	}
af:
	cE = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+cE)))
	*(*int32)(unsafe.Add(a, uint32(d+cE))) = eJ & int32(int64(al)^int64(int32(-1)))
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	if d != 0 {
		goto ah
	}
	cF = 0
ai:
	b = cF
	goto a
aa:
	ax = 0
	eD = *(*int32)(unsafe.Add(a, _consts[52]))
	eE = *(*int32)(unsafe.Add(a, _consts[53]))
	b9 = 3
	ca = *(*int32)(unsafe.Add(a, _consts[54]))
	w = Fn4589(m, (eD+eE*q+b9)&-4, (int32(uint32(ca)>>14)&1+base.B2i32(ca&24 != ax))<<(uint(b9)%32))
	a = m.M
	if w == ax {
		cc = ax
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = eC
	cb = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < cb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = cb + 1
ak:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = q
	cc = w
aj:
	d = cc
	goto ab
ah:
	cF = 3
	goto ai
N:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 == e0 {
		goto al
	}
	b = 1
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	cI = Fn4674(m, cH, l1+5, l2, l3, k+12)
	a = m.M
	switch cI {
	default:
		b = cI
		goto a
	case 2:
	case 3:
		goto am
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	V = eR + -1
	if V != 0 {
		goto an
	}
	b = 2
	goto a
am:
	eK = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	cJ = 19657844
	cK = 0
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	cL = *(*int32)(unsafe.Add(a, _consts[57]))
	if aC&4 == cK {
		cO = cL
		goto ao
	}
	cM = *(*int32)(unsafe.Add(a, _consts[58]))
	eL = *(*int32)(unsafe.Add(a, uint32(cM+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	cN = eL + eM
	cO = cL + cN<<2 + (cN+3)&-4 + 4
ao:
	e = Fn4589(m, cO, (int32(uint32(aC)>>14)&1+base.B2i32(aC&24 != cK))<<3)
	a = m.M
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cJ
	cP = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < cP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = cP + 1
ap:
	Fn2386(m, e)
	a = m.M
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if eN&4 == 0 {
		goto u
	}
	Fn2054(m, e, cJ)
	a = m.M
u:
	if e == 0 {
		goto aq
	}
	cQ = 0
	cR = e + 8
	base.MemoryFill(m, cR, cQ, int32(128))
	cS = *(*int32)(unsafe.Add(a, _consts[8]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+3836)))
	cU = cT + 4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aD = e + -8
	*(*int32)(unsafe.Add(a, uint32(cV))) = aD
	cW = e + -4
	eO = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV | eO&3
	*(*int32)(unsafe.Add(a, uint32(e+136))) = eK
	cX = cS + 3824
	eP = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = eP + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	*(*int32)(unsafe.Add(a, uint32(cU))) = aD
	S = cQ
ar:
	cY = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(cY+8)))
	if T == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
v:
	c0 = e + S
	*(*int32)(unsafe.Add(a, uint32(c0+8))) = T
	U = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	if U == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c1 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c0+12))) = U
	c2 = S + 8
	if c2 != 128 {
		S = c2
		goto ar
	}
	c3 = cR + R<<2
	aE = *(*int32)(unsafe.Add(a, uint32(c3)))
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c3))) = eQ
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c5
	if c5 != 0 {
		goto x
	}
	Fn2323(m, aE)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	goto b
aq:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c6 {
		b = aF
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c7
	if c7 != 0 {
		b = aF
		goto a
	}
	Fn2323(m, aG)
	a = m.M
	b = aF
	goto a
an:
	if V < 16 {
		goto as
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	j = Fn4588(m, 19657844)
	a = m.M
	if j == 0 {
		goto at
	}
	c8 = 0
	base.MemoryFill(m, j+8, c8, int32(128))
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	da = *(*int32)(unsafe.Add(a, uint32(c9+3836)))
	db = da + 4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aH = j + -8
	*(*int32)(unsafe.Add(a, uint32(dc))) = aH
	dd = j + -4
	eT = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc | eT&3
	*(*int32)(unsafe.Add(a, uint32(j+136))) = eS
	de = c9 + 3824
	eU = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = eU + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = da
	*(*int32)(unsafe.Add(a, uint32(db))) = aH
	W = c8
au:
	df = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(df+8)))
	if X == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg + 1
y:
	dh = j + W
	*(*int32)(unsafe.Add(a, uint32(dh+8))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(df+12)))
	if Y == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di + 1
z:
	*(*int32)(unsafe.Add(a, uint32(dh+12))) = Y
	dj = W + 8
	if dj != 128 {
		W = dj
		goto au
	}
at:
	if j != 0 {
		goto av
	}
	b = 0
	goto a
as:
	x = V << 1
	if x != 0 {
		goto aw
	}
	r = 19731608
A:
	if r != 0 {
		goto ax
	}
	b = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(j+136))) = V
	dk = j + R<<2 + 8
	Z = *(*int32)(unsafe.Add(a, uint32(dk)))
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto f
	}
	Fn2323(m, Z)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	goto b
ax:
	aJ = r + 16
	aK = 0
	aa = aK
	aL = cG
	p = aK
	ab = aK
ay:
	if R == aa {
		aS = p
		ag = ab
		goto B
	}
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	if f == 0 {
		aS = p
		ag = ab
		goto B
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if eY != 19658056 {
		goto az
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if eZ&-2 != 2 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ac == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < du {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = du + 1
aA:
	aN = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	dv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if dv < 1073741824 {
		aQ = dv
		ad = aM
		aR = aN
		goto g
	}
	ae = aM
	af = aN
h:
	*(*int32)(unsafe.Add(a, uint32(af+4))) = ae
	aS = p + 2
	ag = int32(int64(ab) | int64(int32(1)<<(uint(aa)%32)))
B:
	dy = aa + 1
	if dy != 32 {
		aa = dy
		aL = aL + 4
		p = aS
		ab = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ag
	goto b
aw:
	o = Fn4590(m, 19658056, x)
	a = m.M
	if o == 0 {
		r = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o+8))) = x
	if x < 1 {
		goto D
	}
	dn = x << 2
	if dn == 0 {
		goto D
	}
	base.MemoryFill(m, o+16, int32(0), dn)
D:
	eV = 0
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	dp = *(*int32)(unsafe.Add(a, uint32(do+3836)))
	dq = dp + 4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aI = o + -8
	*(*int32)(unsafe.Add(a, uint32(dr))) = aI
	ds = o + -4
	eW = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr | eW&3
	*(*int32)(unsafe.Add(a, uint32(o+12))) = eV
	dt = do + 3824
	eX = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = eX + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dp
	*(*int32)(unsafe.Add(a, uint32(dq))) = aI
	r = o
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	ae = ad
	af = aR
	goto h
az:
	aP = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		ae = f
		af = aP
		goto h
	}
	aQ = dx
	ad = f
	aR = aP
	goto g
C:
	aO = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if dw < 1073741824 {
		aQ = dw
		ad = f
		aR = aO
		goto g
	}
	ae = f
	af = aO
	goto h
al:
	dz = 1
	dA = l0 + 8
	e1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if e1 < dz {
		b = dz
		goto a
	}
	dB = l0 + 16
	aT = 0
	ah = aT
	s = aT
aB:
	e2 = *(*int32)(unsafe.Add(a, uint32(dB+ah)))
	dC = Fn2344(m, l3, e2, 2)
	a = m.M
	if dC < 0 {
		b = aT
		goto a
	}
	if dC == 1 {
		goto aC
	}
	dD = s + 2
	e3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dD < e3 {
		ah = ah + 8
		s = dD
		goto aB
	}
	b = 1
	goto a
aC:
	dE = 2
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e4 = base.I32_div_s(dF, dE)
	switch e4 + -1 {
	case 0:
		b = dE
		goto a
	case 1:
		goto aD
	default:
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fb = 19658268
	t = dF + -2
	if -1 < t {
		goto aE
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	h = 0
aF:
	if h == 0 {
		b = 0
		goto a
	}
	if t < 1 {
		goto E
	}
	dZ = t << 2
	if dZ == 0 {
		goto E
	}
	base.MemoryFill(m, h+16, int32(0), dZ)
E:
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+3836)))
	d2 = d1 + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a3 = h + -8
	*(*int32)(unsafe.Add(a, uint32(d3))) = a3
	d4 = h + -4
	fe = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 | fe&3
	*(*int32)(unsafe.Add(a, uint32(h+12))) = fa
	*(*int32)(unsafe.Add(a, uint32(h+8))) = t
	d5 = d0 + 3824
	ff = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ff + d6
	*(*int32)(unsafe.Add(a, uint32(a3))) = d1
	*(*int32)(unsafe.Add(a, uint32(d2))) = a3
	if s < d6 {
		goto aG
	}
	d7 = 20
	d8 = s
	ai = h + d7
	aj = l0 + d7
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj+-4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(ai+-4))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ea {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ea + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	eb = 8
	ec = d8 + -2
	if ec != 0 {
		d8 = ec
		ai = ai + eb
		aj = aj + eb
		goto aH
	}
aG:
	ed = s + 2
	ee = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ee <= ed {
		a8 = h
		goto F
	}
	ef = ed
	ak = ah
	eg = ee
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+24+ak)))
	eh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eh {
		a7 = eg
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eh + 1
	fg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = fg
aL:
	*(*int32)(unsafe.Add(a, uint32(h+ak+16))) = a6
	ei = ef + 1
	if ei < a7 {
		ef = ei
		ak = ak + 4
		eg = a7
		goto aK
	}
	a8 = h
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a8
	goto b
aD:
	e5 = 19658056
	dG = 2
	aU = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[52]))
	e7 = *(*int32)(unsafe.Add(a, _consts[53]))
	dH = 3
	dI = *(*int32)(unsafe.Add(a, _consts[54]))
	y = Fn4589(m, (e6+e7*dG+dH)&-4, (int32(uint32(dI)>>14)&1+base.B2i32(dI&24 != aU))<<(uint(dH)%32))
	a = m.M
	if y == aU {
		g = aU
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = e5
	dJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < dJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = dJ + 1
aN:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = dG
	g = y
aM:
	if g == 0 {
		b = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 2
	dK = *(*int32)(unsafe.Add(a, _consts[8]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+3836)))
	dM = dL + 4
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aV = g + -8
	*(*int32)(unsafe.Add(a, uint32(dN))) = aV
	dO = g + -4
	e8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN | e8&3
	dP = dK + 3824
	e9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dL
	*(*int32)(unsafe.Add(a, uint32(dM))) = aV
	if s != 0 {
		goto aO
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dR < 1073741824 {
		a0 = aX
		dU = dR
		goto G
	}
	a1 = aX
H:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = int32(1) << (uint(int32(uint32(l2)>>(uint(l1)%32))) % 32)
	a8 = g
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(a0))) = dU + 1
	a1 = a0
	goto H
aO:
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dT {
		a1 = aZ
		goto H
	}
	a0 = aZ
	dU = dT
	goto G
aE:
	a2 = 0
	fc = *(*int32)(unsafe.Add(a, _consts[60]))
	fd = *(*int32)(unsafe.Add(a, _consts[58]))
	dV = 3
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	z = Fn4589(m, (fc+fd*t+dV)&-4, (int32(uint32(dW)>>14)&1+base.B2i32(dW&24 != a2))<<(uint(dV)%32))
	a = m.M
	if z == a2 {
		dY = a2
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = fb
	dX = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < dX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = dX + 1
aS:
	Fn2386(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = t
	dY = z
aR:
	h = dY
	goto aF
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, gV, b, gW, dF, dG, gX, aE, dH, dI, al, E, cy, gY, bq, gZ int32
	var g0, dJ, g1, g2, g3, dK, g4, dL, g5, g6, g7, g8, g9, aF, dM, dN int32
	var dO, dP, cz, dQ, cA, cB, am, ha, hb, hc, V, hd, he, hf, dR, hg int32
	var dS, hh, hi, dT, dU, dV, hj, dW, hk, dX, cC, dY, dZ, d0, d1, d2 int32
	var d3, hl, hm, hn, d4, cD, d5, d6, ho, hp, j, cE, W, cF, br, o int32
	var bs, h, aG, d7, d8, cG, hq, hr, d9, ea, aH, X, aI, eb, ec, bt int32
	var Y, cH, F, hs, cI, ht, ed, hu, ee, hv, cJ, hw, cK, hx, ef, hy int32
	var cL, hz, eg, cM, eh, hA, cN, cO, hB, bu, hC, hD, hE, ei, bv, ej int32
	var cP, bw, bx, cQ, cR, ek, el, em, cS, en, cT, eo, ep, g, l, z int32
	var cU, d, c, Z, p, A, aJ, aa, eq, ab, G, B, cV, an, er, es int32
	var et, eu, ev, ao, by, bz, bA, hF, cW, ew, ex, ey, cX, bB, ez, eA int32
	var ac, cY, ap, e, eB, eC, eD, eE, eF, eG, bC, ad, bD, bE, hG, bF int32
	var eH, aK, bG, eI, ae, eJ, af, H, C, bH, aq, eK, I, J, eL, hH int32
	var aL, eM, eN, aM, hI, aN, eO, eP, aO, hJ, aP, eQ, eR, eS, aQ, hK int32
	var eT, K, q, r, hL, bI, cZ, hM, eU, eV, eW, c0, c1, bJ, ar, as int32
	var bK, eX, hN, eY, eZ, hO, e0, e1, e2, e3, e4, at, bL, bM, bN, hP int32
	var c2, e5, e6, e7, c3, bO, e8, e9, L, N, fa, hQ, aR, fb, fc, aS int32
	var hR, aT, fd, fe, aU, hS, aV, ff, fg, fh, aW, hT, fi, O, s, t int32
	var hU, bP, c4, hV, fj, fk, fl, c5, c6, bQ, au, av, bR, fm, hW, fn int32
	var fo, hX, fp, hY, hZ, h0, c7, c8, h1, h2, fq, fr, h3, fs, ft, fu int32
	var fv, ag, bS, aw, f, fw, P, Q, fx, h4, aX, fy, fz, aY, h5, aZ int32
	var fA, fB, a0, h6, a1, fC, fD, fE, a2, h7, fF, R, u, v, h8, bT int32
	var c9, h9, fG, fH, fI, da, db, bU, ax, ay, bV, fJ, ia, fK, fL, ib int32
	var fM, fN, fO, fP, fQ, fR, bW, ah, bX, bY, ic, bZ, fS, a3, b0, fT int32
	var fU, fV, fW, fX, fY, fZ, a4, a5, n, a6, a7, az, a8, f0, f1, f2 int32
	var S, T, f3, id, a9, f4, f5, ba, ie, bb, f6, f7, bc, ig, bd, f8 int32
	var f9, ga, be, ih, gb, U, w, x, ii, b1, dc, ij, gc, gd, ge, dd int32
	var de, b2, aA, aB, b3, gf, ik, gg, gh, il, gi, im, in, io, df, ip int32
	var gj, gk, gl, gm, gn, gp, gq, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, bf, bg, bh, bi, bj, bk, bl, gr, ai, gs, gt, gu, ce, gv, gw int32
	var cf, dg, gx, dh, di, gy, aC, bm, bn, aD, cg, dj, dk, dl, dm, dn int32
	var do, gz, gA, gB, gC, gD, dp, dq, dr, ds, ch, iq, gE, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, dt, cs, du, ct, cu, gF, y, D, aj int32
	var ak, gG, ir, is, it, dv, dw, iu, iv, gH, gI, iw, ix, iy, gJ, iz int32
	var iA, iB, dx, iC, gK, iD, iE, iF, dy, iG, dz, gL, gM, dA, iH, iI int32
	var dB, iJ, dC, gN, iK, iL, iM, dD, iN, gO, cv, gP, gQ, cw, iO, iP int32
	var bo, gR, gS, gT, gU, i, k, iQ, iR int32
	var bp, iS, iT, iU, iV, iW, cx int64
	_, _, _, _, _, _, _, _, _, _ = g9, hg, hm, hZ, in, is, iy, iA, iE, iL
	dE = 0
	gV = m.G0
	b = gV - 176
	m.G0 = b
	if l3 == dE {
		dF = dE
		goto ar
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	dF = gW
ar:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dG
	gX = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gX
	iS = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iW
	if l1 == dG {
		goto I
	}
	if l2 != 1 {
		goto I
	}
	if l3 == 0 {
		al = l1
		goto as
	}
I:
	aE = 0
	dH = 1
	dI = Fn4625(m, l1, l2, aE, l3, 19870428, dH, dH, aE, aE, b+112)
	a = m.M
	if dI == aE {
		i = b
		k = aE
		goto a
	}
	al = dI
as:
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = b + 64
	gY = m.G0
	bq = gY - 16
	m.G0 = bq
	if E != 0 {
		goto at
	}
	Fn519(m, cy)
	a = m.M
	aF = 1
l:
	m.G0 = bq + 16
	if aF == 0 {
		i = b
		k = 0
		goto a
	}
	dM = dF + l2
	dN = dM + -1
	if dN != 0 {
		goto au
	}
	d5 = 1
av:
	d6 = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = 17565696
	cE = hp
	W = d5
	cF = d6
	br = ho
	o = d6
J:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bs == 0 {
		goto aw
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
aw:
	h = Fn774(m, int32(uint32(br+7)>>3)*5, 0)
	a = m.M
	if h != 0 {
		goto ax
	}
	aG = 0
	if o == aG {
		i = b
		k = aG
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		i = b
		k = aG
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 == 0 {
		gT = b
		gU = aG
		goto K
	}
	i = b
	k = aG
a:
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if iQ == 0 {
		goto ay
	}
	Fn519(m, i+64)
	a = m.M
ay:
	iR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if iR == 0 {
		goto az
	}
	Fn519(m, i+16)
	a = m.M
az:
	m.G0 = i + 176
	return k
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+87))))
	if g0&16 == 0 {
		goto aA
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if dJ&64 != 0 {
		goto aB
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, g2, 16808561)
	a = m.M
	aF = g1
	goto l
aA:
	dL = 0
	g5 = Fn524(m, E, cy, dL)
	a = m.M
	if g5 != 0 {
		goto aC
	}
	aF = 131072
	goto l
aB:
	if dJ&32 == 0 {
		goto aD
	}
	dK = E + 20
aE:
	*(*int32)(unsafe.Add(a, uint32(cy))) = dK
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = g4
	aF = 1
	goto l
aD:
	g3 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	dK = g3
	goto aE
aC:
	g6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+12)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = g7
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	g9 = Fn4454(m, g8, 17025393, bq)
	a = m.M
	aF = dL
	goto l
au:
	dO = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if dO != 0 {
		goto aF
	}
	cA = dN
	cB = 1
aG:
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if am == 0 {
		dT = cA
		goto L
	}
	ha = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+87))))
	if hb&8 != 0 {
		goto aH
	}
	hc = m.G0
	V = hc - 16
	m.G0 = V
	hd = *(*int32)(unsafe.Add(a, _consts[6]))
	if am != 19619644 {
		goto aI
	}
	dR = 16896318
aJ:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 17022604
	*(*int32)(unsafe.Add(a, uint32(V))) = 16982519
	hg = Fn4454(m, hd, 16823403, V)
	a = m.M
	m.G0 = V + 16
	i = b
	k = 0
	goto a
aF:
	dP = 0
	cz = Fn2345(m, dO)
	a = m.M
	if cz < dP {
		i = b
		k = dP
		goto a
	}
	dQ = dM + -2
	if dQ == 0 {
		d5 = cz
		goto av
	}
	cA = dQ
	cB = cz
	goto aG
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d3 == 19619052 {
		goto N
	}
	hl = Fn2866(m, d3, 19619052)
	a = m.M
	if hl != 0 {
		goto N
	}
	hm = Fn4492(m)
	a = m.M
	d4 = 0
aK:
	cD = Fn6658(m, d4, am, 32, 61)
	a = m.M
	if cD == 0 {
		i = b
		k = 0
		goto a
	}
	j = cD + 16
	cE = d0
	W = cB
	cF = d1
	br = d2
	o = cD
	goto J
L:
	dU = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if dU == 0 {
		goto aL
	}
	dV = 0
	hj = Fn524(m, dU, b+16, dV)
	a = m.M
	if hj != 0 {
		i = b
		k = dV
		goto a
	}
	if uint32(dT) < 2 {
		cC = 0
		goto aM
	}
aL:
	dW = 0
	hk = *(*int32)(unsafe.Add(a, uint32(al+16)))
	dX = Fn2345(m, hk)
	a = m.M
	if dX < dW {
		i = b
		k = dW
		goto a
	}
	cC = dX
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am != 0 {
		d0 = dZ
		d1 = cC
		d2 = dY
		goto M
	}
	j = 17565696
	cE = dZ
	W = cB
	cF = cC
	br = dY
	o = 0
	goto J
aH:
	dS = cA + -1
	if dS != 0 {
		dT = dS
		goto L
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d0 = hi
	d1 = 0
	d2 = hh
	goto M
aI:
	he = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(he+12)))
	dR = hf
	goto aJ
N:
	hn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d4 = hn
	goto aK
K:
	Fn2323(m, o)
	a = m.M
	i = gT
	k = gU
	goto a
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if cG == 0 {
		d9 = h
		goto O
	}
	hq = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if hq == 0 {
		goto aN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	ea = hr
aO:
	aH = cE
	X = br
	aI = ea
aP:
	if X < 8 {
		cP = aH
		bw = X
		bx = aI
		goto P
	}
	eb = int32(uint32(X) >> 3)
	ec = 0
	bt = ec
	Y = aI
	cH = ec
aQ:
	F = aH + bt
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j+hs))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(j+ht))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(j+hu))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+hv))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(F+4))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j+hw))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(j+hx))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(j+hy))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j+hz))))
	if uint32((cI|ed|ee|cJ|cK|ef|cL|eg)&255) <= 31 {
		goto aR
	}
	bv = bt
	ej = cH
aS:
	if bv < 1 {
		cP = aH
		bw = X
		bx = aI
		goto P
	}
	cP = aH + bv
	bw = X - bv
	bx = aI + ej*5
P:
	if bw == 0 {
		dz = bx
		goto w
	}
	cQ = 0
	cR = cP
	ek = cQ
	el = bw
	em = bx
	cS = cQ
	en = cQ
aT:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if W == 0 {
		goto Q
	}
	if cT != 61 {
		goto Q
	}
	eo = 1
	ep = cS + 1
aU:
	g = cR
	l = ek
	z = cT
	cU = eo
	d = el
	c = em
	Z = base.B2i32(cT == 61)
	p = ep
	A = en
R:
	switch cU {
	case 0:
		goto aV
	default:
	}
	if bs == 0 {
		goto S
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if e9&32 != 0 {
		bf = g
		bg = l
		bh = z
		bi = d
		bj = c
		bk = Z
		bl = A
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fa = 0
	if L&3 == fa {
		goto T
	}
	if N == 0 {
		goto T
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if hQ != 61 {
		goto aW
	}
	au = L
	av = N
h:
	bR = au
	fm = av
aX:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if hW != 61 {
		goto aY
	}
	fo = bR
aZ:
	if fo == 0 {
		goto S
	}
	hX = e9 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(hX)
	bf = g
	bg = l
	bh = z
	bi = d
	bj = c
	bk = Z
	bl = A
m:
	gr = bf
	ai = bg
	gs = bh
	gt = 1
	gu = bi
	ce = bj
	gv = bk
	gw = p
	cf = bl
a0:
	dg = gr
	gx = gs
	dh = gt
	di = gu
	gy = gv
	aC = gw
U:
	switch dh {
	case 0:
		goto a1
	default:
	}
	bm = di + -1
	if bm == 0 {
		y = ai
		D = ce
		aj = aC
		ak = cf
		goto g
	}
	bn = dg + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cg = base.B2i32(aD == 61)
	if W == 0 {
		goto a2
	}
	if aD == 61 {
		goto a3
	}
a2:
	g = bn
	l = ai
	z = aD
	cU = 0
	d = bm
	c = ce
	Z = cg
	p = aC
	A = cf
	goto R
O:
	ea = d9
	goto aO
aN:
	d9 = cG + 16
	goto O
b:
	if h == 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if cv == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gQ
	if gQ != 0 {
		goto x
	}
	Fn2323(m, cv)
	a = m.M
x:
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	iO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[69])))
	if iO != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70]))) = h
a5:
	bo = 0
	if o == bo {
		i = b
		k = bo
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		i = b
		k = bo
		goto a
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		i = b
		k = bo
		goto a
	}
	gT = b
	gU = bo
	goto K
y:
	gN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gN == 19619052 {
		goto W
	}
	iK = Fn2866(m, gN, 19619052)
	a = m.M
	if iK != 0 {
		goto W
	}
	iL = Fn4492(m)
	a = m.M
	dD = 0
a6:
	if dD == 0 {
		goto b
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dC+p == 8 {
		goto a7
	}
	gO = 16924384
a8:
	Fn4467(m, iN, gO)
	a = m.M
	goto b
w:
	if o == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		goto z
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM != 0 {
		goto z
	}
	Fn2323(m, o)
	a = m.M
z:
	dA = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if dA == 0 {
		dB = h
		goto X
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if iH == 0 {
		goto a9
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dA+20)))
	dB = iI
X:
	iJ = Fn776(m, h, dz-dB)
	a = m.M
	i = b
	k = iJ
	goto a
ba:
	if 6 < uint32(y) {
		goto Y
	}
	if int32(1)<<(uint(y)%32)&74 == 0 {
		goto Y
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gG == 19619052 {
		goto Z
	}
	ir = Fn2866(m, gG, 19619052)
	a = m.M
	if ir != 0 {
		goto Z
	}
	is = Fn4492(m)
	a = m.M
	dv = 0
bb:
	if dv == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if dw == 0 {
		gH = h
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if iu == 0 {
		goto bc
	}
	iv = *(*int32)(unsafe.Add(a, uint32(dw+20)))
	gI = iv
bd:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ix = base.I32_div_s(D-gI, int32(5))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix<<3 + y
	iy = Fn4454(m, iw, 16980484, b)
	a = m.M
	goto b
be:
	bv = X & 2147483640
	ej = eb
	goto aS
aR:
	cM = 4
	eh = 5
	hA = eg | cL<<(uint(eh)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y+cM))) = uint8(hA)
	cN = 3
	cO = 2
	hB = ef<<(uint(cO)%32) | cK<<7 | int32(uint32(cL&248)>>(uint(cN)%32))
	*(*uint8)(unsafe.Add(a, uint32(Y+cN))) = uint8(hB)
	bu = 1
	hC = int32(uint32(cK&254)>>(uint(bu)%32)) | cJ<<(uint(cM)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y+cO))) = uint8(hC)
	hD = ee<<(uint(bu)%32) | cI<<6 | int32(uint32(cJ&240)>>(uint(cM)%32))
	*(*uint8)(unsafe.Add(a, uint32(Y+bu))) = uint8(hD)
	hE = int32(uint32(cI&252)>>(uint(cO)%32)) | ed<<(uint(cN)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(hE)
	ei = cH + bu
	if eb != ei {
		bt = bt + 8
		Y = Y + eh
		cH = ei
		goto aQ
	}
	goto be
Q:
	eo = 0
	ep = cS
	goto aU
g:
	goto ba
A:
	gF = du + -1
	if gF != 0 {
		cR = dt + 1
		ek = cs
		el = gF
		em = ct
		cS = p
		en = cu
		goto aT
	}
	y = cs
	D = ct
	aj = p
	ak = cu
	goto g
n:
	dt = cn
	cs = 3
	du = cp
	ct = cq
	cu = co + cr<<5
	goto A
bf:
	cn = g + e
	co = ac
	cp = d - e
	cq = c + e
	cr = ap
	goto n
o:
	dt = ci
	cs = 6
	du = ck
	ct = cl
	cu = cj + cm<<5
	goto A
bg:
	ci = g + e
	cj = ac
	ck = d - e
	cl = c + e
	cm = ap
	goto o
B:
	iq = dq + ds<<5
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(iq)
	gE = 1
	aH = dp + gE
	X = dr + -1
	aI = ch + gE
	goto aP
bh:
	dp = g + e
	dq = ac
	dr = d - e
	ds = ap
	ch = eB
	goto B
ab:
	dp = gz
	dq = gA
	dr = gB
	ds = gD
	ch = gC
	goto B
p:
	bf = b8
	bg = cc
	bh = b9
	bi = ca
	bj = cb
	bk = Z
	bl = cd
	goto m
bi:
	b8 = g + e
	b9 = eA
	ca = d - e
	cb = c + e
	cc = cY
	cd = ap
	goto p
bj:
	y = at
	D = C + 1
	aj = p
	ak = c2
	goto g
bk:
	y = ah
	D = c + f + 1
	aj = p
	ak = bZ
	goto g
bl:
	y = ao
	D = B + 1
	aj = 0
	ak = cW
	goto g
bm:
	y = ad
	D = c + e + 1
	aj = 0
	ak = bF
	goto g
q:
	dt = b4
	cs = 1
	du = b6
	ct = b7
	cu = b5
	goto A
bn:
	b4 = g + f
	b5 = ag
	b6 = d - f
	b7 = c + f
	goto q
bo:
	b4 = g + e
	b5 = ac
	b6 = d - e
	b7 = c + e
	goto q
ac:
	gr = gk
	ai = gl
	gs = gm
	gt = 0
	gu = gn
	ce = gp
	gv = Z
	gw = p + 1
	cf = gq
	goto a0
bp:
	gk = fS
	gl = ah
	gm = a3
	gn = f ^ -1 + d
	gp = c + f + 1
	gq = bZ
	goto ac
r:
	if bs == 0 {
		goto ad
	}
	f0 = int32(1) << (uint(n&7) % 32)
	f1 = b + 144 + int32(uint32(n)>>3)
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if f0&f2 != 0 {
		bf = a4
		bg = a5
		bh = n
		bi = a6
		bj = a7
		bk = az
		bl = a8
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f3 = 0
	if S&3 == f3 {
		goto ae
	}
	if T == 0 {
		goto ae
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if id != n&255 {
		goto bq
	}
	aA = S
	aB = T
i:
	b3 = aA
	gf = aB
br:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if ik != n&255 {
		goto bs
	}
	gh = b3
bt:
	if gh == 0 {
		goto ad
	}
	il = int32(int64(f2) | int64(f0))
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(il)
	bf = a4
	bg = a5
	bh = n
	bi = a6
	bj = a7
	bk = az
	bl = a8
	goto m
af:
	a4 = fU
	a5 = fV
	n = fW
	a6 = fX
	a7 = fY
	az = 0
	a8 = fZ
	goto r
bu:
	fv = z
	ag = aJ
	bS = l
	aw = A
	f = 0
bv:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if fw&32 != 0 {
		goto bw
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fx = 0
	if P&3 == fx {
		goto ag
	}
	if Q == 0 {
		goto ag
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if h4 != 61 {
		goto bx
	}
	ax = P
	ay = Q
j:
	bV = ax
	fJ = ay
by:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if ia != 61 {
		goto bz
	}
	fL = bV
bA:
	if fL == 0 {
		dC = bS
		goto y
	}
	ib = fw | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ib)
bw:
	fM = c + f
	fN = 2
	fO = 3
	switch bS {
	case 0:
		goto bn
	case 1:
		bW = fN
		ah = fN
		bX = fO
		bY = fO
		goto s
	case 2:
		goto bB
	case 3:
		goto bC
	case 4:
		goto bD
	case 5:
		goto bE
	case 6:
		goto bF
	case 7:
		goto bG
	default:
	}
	b8 = g + f
	b9 = fv
	ca = d - f
	cb = c + f
	cc = bS
	cd = aw
	goto p
aV:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	if !(uint32(aJ) <= 31) {
		a4 = g
		a5 = l
		n = z
		a6 = d
		a7 = c
		az = Z
		a8 = A
		goto r
	}
	if p != 0 {
		goto bH
	}
	if W != 0 {
		goto bI
	}
	aa = g
	eq = z
	ab = aJ
	G = d
	B = c
	cV = l
	an = A
bJ:
	er = 2
	es = 3
	switch cV {
	case 0:
		b4 = aa
		b5 = ab
		b6 = G
		b7 = B
		goto q
	case 1:
		ao = er
		by = es
		bz = er
		bA = es
		goto t
	case 2:
		cn = aa
		co = ab
		cp = G
		cq = B
		cr = an
		goto n
	case 3:
		goto bK
	case 4:
		goto bL
	case 5:
		ci = aa
		cj = ab
		ck = G
		cl = B
		cm = an
		goto o
	case 6:
		goto bM
	case 7:
		gz = aa
		gA = ab
		gB = G
		gC = B
		gD = an
		goto ab
	default:
		b8 = aa
		b9 = eq
		ca = G
		cb = B
		cc = cV
		cd = an
		goto p
	}
bN:
	gk = eH
	gl = ad
	gm = aK
	gn = e ^ -1 + d
	gp = c + e + 1
	gq = bF
	goto ac
bH:
	if bs == 0 {
		dC = l
		goto y
	}
	if W != 0 {
		goto bu
	}
	ae = g
	eJ = z
	af = aJ
	H = d
	C = c
	bH = l
	aq = A
bO:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if eK&32 != 0 {
		goto bP
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eL = 0
	if I&3 == eL {
		goto ah
	}
	if J == 0 {
		goto ah
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if hH != 61 {
		goto bQ
	}
	ar = I
	as = J
k:
	bK = ar
	eX = as
bR:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if hN != 61 {
		goto bS
	}
	eZ = bK
bT:
	if eZ == 0 {
		dC = bH
		goto y
	}
	hO = eK | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(hO)
bP:
	e0 = 2
	e1 = 3
	switch bH {
	case 0:
		b4 = ae
		b5 = af
		b6 = H
		b7 = C
		goto q
	case 1:
		at = e0
		bL = e1
		bM = e0
		bN = e1
		goto u
	case 2:
		cn = ae
		co = af
		cp = H
		cq = C
		cr = aq
		goto n
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		ci = ae
		cj = af
		ck = H
		cl = C
		cm = aq
		goto o
	case 6:
		goto bW
	case 7:
		gz = ae
		gA = af
		gB = H
		gC = C
		gD = aq
		goto ab
	default:
		b8 = ae
		b9 = eJ
		ca = H
		cb = C
		cc = bH
		cd = aq
		goto p
	}
bI:
	eA = z
	ac = aJ
	cY = l
	ap = A
	e = 0
bX:
	eB = c + e
	eC = 2
	eD = 3
	switch cY {
	case 0:
		goto bo
	case 1:
		bC = eC
		ad = eC
		bD = eD
		bE = eD
		goto v
	case 2:
		goto bf
	case 3:
		goto bY
	case 4:
		goto bZ
	case 5:
		goto bg
	case 6:
		goto b0
	case 7:
		goto bh
	default:
		goto bi
	}
b1:
	a4 = cX
	a5 = ao
	n = bB
	a6 = ey
	a7 = ex
	az = base.B2i32(bB == 61)
	a8 = cW
	goto r
t:
	hF = int32(int64(int32(uint32(ab&255)>>(uint(bz)%32))) + int64(an<<(uint(bA)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hF)
	cW = by & ab
	if G == 1 {
		goto bl
	}
	ew = 1
	ex = B + ew
	ey = G + -1
	cX = aa + ew
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(j+bB))))
	if uint32(ez) < 32 {
		aa = cX
		eq = bB
		ab = ez
		G = ey
		B = ex
		cV = ao
		an = cW
		goto bJ
	}
	goto b1
bK:
	ev = 4
	ao = ev
	by = 15
	bz = ev
	bA = 1
	goto t
bL:
	eu = 1
	ao = 5
	by = eu
	bz = eu
	bA = 4
	goto t
bM:
	et = 7
	ao = et
	by = et
	bz = 3
	bA = 2
	goto t
b2:
	fU = g + bG
	fV = ad
	fW = aK
	fX = d - bG
	fY = c + bG
	fZ = bF
	goto af
v:
	hG = int32(int64(int32(uint32(ac&255)>>(uint(bC)%32))) + int64(ap<<(uint(bD)%32)))
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(hG)
	bF = bE & ac
	if d+-1 == e {
		goto bm
	}
	eH = g + e + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if aK == 61 {
		goto bN
	}
	bG = e + 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(j+aK))))
	if uint32(eI) <= 31 {
		eA = aK
		ac = eI
		cY = ad
		ap = bF
		e = bG
		goto bX
	}
	goto b2
bY:
	eG = 4
	bC = eG
	ad = eG
	bD = 1
	bE = 15
	goto v
bZ:
	eF = 1
	bC = eF
	ad = 5
	bD = 4
	bE = eF
	goto v
b0:
	eE = 7
	bC = 3
	ad = eE
	bD = 2
	bE = eE
	goto v
b3:
	a4 = c3
	a5 = at
	n = bO
	a6 = e7
	a7 = e6
	az = base.B2i32(bO == 61)
	a8 = c2
	goto r
C:
	eZ = 0
	goto bT
c:
	if K == 0 {
		goto C
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hL == 61 {
		c1 = q
		bJ = r
		goto ai
	}
	if uint32(r) < 4 {
		c1 = q
		bJ = r
		goto ai
	}
	bI = q
	cZ = r
b4:
	hM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eU = hM ^ 1027423549
	eV = -2139062144
	if (16843008-eU|eU)&eV != eV {
		ar = bI
		as = cZ
		goto k
	}
	eW = bI + 4
	c0 = cZ + -4
	if 3 < uint32(c0) {
		bI = eW
		cZ = c0
		goto b4
	}
	c1 = eW
	bJ = c0
ai:
	if bJ == 0 {
		goto C
	}
	ar = c1
	as = bJ
	goto k
ah:
	K = base.B2i32(J != eL)
	q = I
	r = J
	goto c
bQ:
	aL = J + -1
	eM = 0
	eN = base.B2i32(aL != eM)
	aM = I + 1
	if aM&3 == eM {
		K = eN
		q = aM
		r = aL
		goto c
	}
	if aL == 0 {
		K = eN
		q = aM
		r = aL
		goto c
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hI == 61 {
		ar = aM
		as = aL
		goto k
	}
	aN = J + -2
	eO = 0
	eP = base.B2i32(aN != eO)
	aO = I + 2
	if aO&3 == eO {
		K = eP
		q = aO
		r = aN
		goto c
	}
	if aN == 0 {
		K = eP
		q = aO
		r = aN
		goto c
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if hJ == 61 {
		ar = aO
		as = aN
		goto k
	}
	aP = J + -3
	eQ = 0
	eR = base.B2i32(aP != eQ)
	eS = 3
	aQ = I + eS
	if aQ&eS == eQ {
		K = eR
		q = aQ
		r = aP
		goto c
	}
	if aP == 0 {
		K = eR
		q = aQ
		r = aP
		goto c
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if hK == 61 {
		ar = aQ
		as = aP
		goto k
	}
	eT = J + -4
	K = base.B2i32(eT != 0)
	q = I + 4
	r = eT
	goto c
bS:
	eY = eX + -1
	if eY != 0 {
		bK = bK + 1
		eX = eY
		goto bR
	}
	goto C
u:
	hP = int32(int64(int32(uint32(af&255)>>(uint(bM)%32))) + int64(aq<<(uint(bN)%32)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(hP)
	c2 = bL & af
	if H == 1 {
		goto bj
	}
	e5 = 1
	e6 = C + e5
	e7 = H + -1
	c3 = ae + e5
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+bO))))
	if uint32(e8) < 32 {
		ae = c3
		eJ = bO
		af = e8
		H = e7
		C = e6
		bH = at
		aq = c2
		goto bO
	}
	goto b3
bU:
	e4 = 4
	at = e4
	bL = 15
	bM = e4
	bN = 1
	goto u
bV:
	e3 = 1
	at = 5
	bL = e3
	bM = e3
	bN = 4
	goto u
bW:
	e2 = 7
	at = e2
	bL = e2
	bM = 3
	bN = 2
	goto u
S:
	if 6 < uint32(l) {
		goto b5
	}
	if int32(1)<<(uint(l)%32)&74 != 0 {
		y = l
		D = c
		aj = p
		ak = A
		goto g
	}
b5:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fp == 19619052 {
		goto aj
	}
	hY = Fn2866(m, fp, 19619052)
	a = m.M
	if hY != 0 {
		goto aj
	}
	hZ = Fn4492(m)
	a = m.M
	c7 = 0
b6:
	if c7 == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if c8 == 0 {
		fq = h
		goto ak
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if h1 == 0 {
		goto b7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	fr = h2
b8:
	h3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	fs = 16924418
	if c == fr {
		goto b9
	}
	ft = fs
ca:
	if l != 0 {
		goto cb
	}
	fu = ft
cc:
	Fn4467(m, h3, fu)
	a = m.M
	goto b
D:
	fo = 0
	goto aZ
d:
	if O == 0 {
		goto D
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if hU == 61 {
		c6 = s
		bQ = t
		goto al
	}
	if uint32(t) < 4 {
		c6 = s
		bQ = t
		goto al
	}
	bP = s
	c4 = t
cd:
	hV = *(*int32)(unsafe.Add(a, uint32(bP)))
	fj = hV ^ 1027423549
	fk = -2139062144
	if (16843008-fj|fj)&fk != fk {
		au = bP
		av = c4
		goto h
	}
	fl = bP + 4
	c5 = c4 + -4
	if 3 < uint32(c5) {
		bP = fl
		c4 = c5
		goto cd
	}
	c6 = fl
	bQ = c5
al:
	if bQ == 0 {
		goto D
	}
	au = c6
	av = bQ
	goto h
T:
	O = base.B2i32(N != fa)
	s = L
	t = N
	goto d
aW:
	aR = N + -1
	fb = 0
	fc = base.B2i32(aR != fb)
	aS = L + 1
	if aS&3 == fb {
		O = fc
		s = aS
		t = aR
		goto d
	}
	if aR == 0 {
		O = fc
		s = aS
		t = aR
		goto d
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hR == 61 {
		au = aS
		av = aR
		goto h
	}
	aT = N + -2
	fd = 0
	fe = base.B2i32(aT != fd)
	aU = L + 2
	if aU&3 == fd {
		O = fe
		s = aU
		t = aT
		goto d
	}
	if aT == 0 {
		O = fe
		s = aU
		t = aT
		goto d
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hS == 61 {
		au = aU
		av = aT
		goto h
	}
	aV = N + -3
	ff = 0
	fg = base.B2i32(aV != ff)
	fh = 3
	aW = L + fh
	if aW&fh == ff {
		O = fg
		s = aW
		t = aV
		goto d
	}
	if aV == 0 {
		O = fg
		s = aW
		t = aV
		goto d
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hT == 61 {
		au = aW
		av = aV
		goto h
	}
	fi = N + -4
	O = base.B2i32(fi != 0)
	s = L + 4
	t = fi
	goto d
aY:
	fn = fm + -1
	if fn != 0 {
		bR = bR + 1
		fm = fn
		goto aX
	}
	goto D
aj:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c7 = h0
	goto b6
ak:
	fr = fq
	goto b8
b7:
	fq = c8 + 16
	goto ak
b9:
	ft = 16924445
	goto ca
cb:
	fu = fs
	goto cc
ce:
	fU = g + b0
	fV = ah
	fW = a3
	fX = d - b0
	fY = c + b0
	fZ = bZ
	goto af
E:
	fL = 0
	goto bA
e:
	if R == 0 {
		goto E
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h8 == 61 {
		db = u
		bU = v
		goto am
	}
	if uint32(v) < 4 {
		db = u
		bU = v
		goto am
	}
	bT = u
	c9 = v
cf:
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	fG = h9 ^ 1027423549
	fH = -2139062144
	if (16843008-fG|fG)&fH != fH {
		ax = bT
		ay = c9
		goto j
	}
	fI = bT + 4
	da = c9 + -4
	if 3 < uint32(da) {
		bT = fI
		c9 = da
		goto cf
	}
	db = fI
	bU = da
am:
	if bU == 0 {
		goto E
	}
	ax = db
	ay = bU
	goto j
ag:
	R = base.B2i32(Q != fx)
	u = P
	v = Q
	goto e
bx:
	aX = Q + -1
	fy = 0
	fz = base.B2i32(aX != fy)
	aY = P + 1
	if aY&3 == fy {
		R = fz
		u = aY
		v = aX
		goto e
	}
	if aX == 0 {
		R = fz
		u = aY
		v = aX
		goto e
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if h5 == 61 {
		ax = aY
		ay = aX
		goto j
	}
	aZ = Q + -2
	fA = 0
	fB = base.B2i32(aZ != fA)
	a0 = P + 2
	if a0&3 == fA {
		R = fB
		u = a0
		v = aZ
		goto e
	}
	if aZ == 0 {
		R = fB
		u = a0
		v = aZ
		goto e
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if h6 == 61 {
		ax = a0
		ay = aZ
		goto j
	}
	a1 = Q + -3
	fC = 0
	fD = base.B2i32(a1 != fC)
	fE = 3
	a2 = P + fE
	if a2&fE == fC {
		R = fD
		u = a2
		v = a1
		goto e
	}
	if a1 == 0 {
		R = fD
		u = a2
		v = a1
		goto e
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if h7 == 61 {
		ax = a2
		ay = a1
		goto j
	}
	fF = Q + -4
	R = base.B2i32(fF != 0)
	u = P + 4
	v = fF
	goto e
bz:
	fK = fJ + -1
	if fK != 0 {
		bV = bV + 1
		fJ = fK
		goto by
	}
	goto E
s:
	ic = int32(int64(int32(uint32(ag&255)>>(uint(bW)%32))) + int64(aw<<(uint(bX)%32)))
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(ic)
	bZ = bY & ag
	if d+-1 == f {
		goto bk
	}
	fS = g + f + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if a3 == 61 {
		goto bp
	}
	b0 = f + 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+a3))))
	if uint32(fT) <= 31 {
		fv = a3
		ag = fT
		bS = ah
		aw = bZ
		f = b0
		goto bv
	}
	goto ce
bC:
	fR = 4
	bW = fR
	ah = fR
	bX = 1
	bY = 15
	goto s
bG:
	dp = g + f
	dq = ag
	dr = d - f
	ds = aw
	ch = fM
	goto B
bF:
	fQ = 7
	bW = 3
	ah = fQ
	bX = 2
	bY = fQ
	goto s
bE:
	ci = g + f
	cj = ag
	ck = d - f
	cl = c + f
	cm = aw
	goto o
bD:
	fP = 1
	bW = fP
	ah = 5
	bX = 4
	bY = fP
	goto s
bB:
	cn = g + f
	co = ag
	cp = d - f
	cq = c + f
	cr = aw
	goto n
ad:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gi == 19619052 {
		goto an
	}
	im = Fn2866(m, gi, 19619052)
	a = m.M
	if im != 0 {
		goto an
	}
	in = Fn4492(m)
	a = m.M
	df = 0
cg:
	if df == 0 {
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(df)))
	if az != 0 {
		goto ch
	}
	gj = 16924559
ci:
	Fn4467(m, ip, gj)
	a = m.M
	goto b
F:
	gh = 0
	goto bt
f:
	if U == 0 {
		goto F
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ii == n&255 {
		de = w
		b2 = x
		goto ao
	}
	if uint32(x) < 4 {
		de = w
		b2 = x
		goto ao
	}
	b1 = w
	dc = x
cj:
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	gc = ij ^ n&255*16843009
	gd = -2139062144
	if (16843008-gc|gc)&gd != gd {
		aA = b1
		aB = dc
		goto i
	}
	ge = b1 + 4
	dd = dc + -4
	if 3 < uint32(dd) {
		b1 = ge
		dc = dd
		goto cj
	}
	de = ge
	b2 = dd
ao:
	if b2 == 0 {
		goto F
	}
	aA = de
	aB = b2
	goto i
ae:
	U = base.B2i32(T != f3)
	w = S
	x = T
	goto f
bq:
	a9 = T + -1
	f4 = 0
	f5 = base.B2i32(a9 != f4)
	ba = S + 1
	if ba&3 == f4 {
		U = f5
		w = ba
		x = a9
		goto f
	}
	if a9 == 0 {
		U = f5
		w = ba
		x = a9
		goto f
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if ie == n&255 {
		aA = ba
		aB = a9
		goto i
	}
	bb = T + -2
	f6 = 0
	f7 = base.B2i32(bb != f6)
	bc = S + 2
	if bc&3 == f6 {
		U = f7
		w = bc
		x = bb
		goto f
	}
	if bb == 0 {
		U = f7
		w = bc
		x = bb
		goto f
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if ig == n&255 {
		aA = bc
		aB = bb
		goto i
	}
	bd = T + -3
	f8 = 0
	f9 = base.B2i32(bd != f8)
	ga = 3
	be = S + ga
	if be&ga == f8 {
		U = f9
		w = be
		x = bd
		goto f
	}
	if bd == 0 {
		U = f9
		w = be
		x = bd
		goto f
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ih == n&255 {
		aA = be
		aB = bd
		goto i
	}
	gb = T + -4
	U = base.B2i32(gb != 0)
	w = S + 4
	x = gb
	goto f
bs:
	gg = gf + -1
	if gg != 0 {
		b3 = b3 + 1
		gf = gg
		goto br
	}
	goto F
an:
	io = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	df = io
	goto cg
ch:
	gj = 16924473
	goto ci
ck:
	dh = 1
	goto U
cl:
	dg = bn
	gx = aD
	dh = 0
	di = bm
	gy = cg
	aC = dj
	goto U
G:
	g = dk
	l = ai
	z = dl
	cU = 1
	d = dm
	c = ce
	Z = dn
	p = do
	A = cf
	goto R
a1:
	if ai+aC < 9 {
		goto ck
	}
	dk = dg
	dl = gx
	dm = di
	dn = gy
	do = aC
	goto G
a3:
	dj = aC + 1
	if 7 < uint32(ai) {
		dk = bn
		dl = aD
		dm = bm
		dn = cg
		do = dj
		goto G
	}
	if int32(1)<<(uint(ai)%32)&180 != 0 {
		goto cl
	}
	dk = bn
	dl = aD
	dm = bm
	dn = cg
	do = dj
	goto G
Y:
	if W == 0 {
		goto H
	}
	if y == 0 {
		goto H
	}
	if 7 < aj+y {
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gJ == 19619052 {
		goto ap
	}
	iz = Fn2866(m, gJ, 19619052)
	a = m.M
	if iz != 0 {
		goto ap
	}
	iA = Fn4492(m)
	a = m.M
	dx = 0
cm:
	if dx == 0 {
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dx)))
	Fn4467(m, iC, 16880958)
	a = m.M
	goto b
Z:
	it = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dv = it
	goto bb
aa:
	gI = gH
	goto bd
bc:
	gH = dw + 16
	goto aa
H:
	if cF == 0 {
		dz = D
		goto w
	}
	if ak&255 == 0 {
		dz = D
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gK == 19619052 {
		goto aq
	}
	iD = Fn2866(m, gK, 19619052)
	a = m.M
	if iD != 0 {
		goto aq
	}
	iE = Fn4492(m)
	a = m.M
	dy = 0
cn:
	if dy == 0 {
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn4467(m, iG, 16805849)
	a = m.M
	goto b
ap:
	iB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dx = iB
	goto cm
aq:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dy = iF
	goto cn
a9:
	dB = dA + 16
	goto X
W:
	iM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dD = iM
	goto a6
a7:
	gO = 16880976
	goto a8
V:
	goto a5
a4:
	Fn2582(m, h)
	a = m.M
	goto V
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dq, n, v, bx, L, at, dr, ds, au, by, dt, ad, bz, bA, bB, bC int32
	var bD, N, bE, du, dv, dw, av, bF, bG, O, A, k, B, w, C, bH int32
	var bI, r, bJ, bK, P, o, s, aw, bL, bM, bN, bO, bP, bQ, bR, dx int32
	var ax, bS, bT, bU, ay, bV, az, aA, bW, bX, bY, aB, bZ, dy, b0, aC int32
	var aD, dz, b1, b2, aE, b3, aF, aG, b4, b5, b6, aH, b7, dA, b8, aI int32
	var aJ, dB, dC, dD, dE, dF, dG, dH, ae, aK, aL, Q, af, b9, aM, aN int32
	var ca, dI, cb, aO, aP, cc, D, E, cd, ce, cf, dJ, cg, aQ, dK, dL int32
	var dM, ch, ci, R, S, T, ag, aR, t, e, dN, dO, cj, ck, cl, aS int32
	var U, cm, V, cn, dP, aT, dQ, aU, F, co, cp, dR, cq, dS, dT, dU int32
	var dV, aV, f, aW, cr, dW, b, cs, p, aX, c, x, u, dX, dY, ct int32
	var ah, dZ, d0, cu, W, cv, G, H, cw, ai, aY, aZ, a0, d1, d2, cx int32
	var aj, d3, d4, cy, a1, a2, cz, d, cA, h, a3, a4, q, a5, d5, d6 int32
	var a6, X, d7, d8, cB, ak, cC, d9, Y, al, am, ea, eb, a7, Z, ec int32
	var ed, an, cD, ee, cE, aa, cF, cG, cH, ef, eg, a8, cI, cJ, g, y int32
	var eh, cK, a9, ba, bb, ei, ej, cL, ao, ek, el, cM, em, cN, cO, en int32
	var cP, cQ, cR, bc, bd, ab, eo, cS, ep, cT, cU, eq, cV, cW, er, cX int32
	var cY, cZ, be, bf, bg, es, et, bh, ac, eu, ev, c0, c1, ew, bi, c2 int32
	var c3, c4, c5, c6, c7, ap, c8, aq, ar, ex, bj, ey, c9, ez, da, eA int32
	var bk, db, dc, bl, bm, dd, eB, de, df, dg, I, bn, as, eC, dh, eD int32
	var eE, eF, bo, bp, bq, br, di, eG, dj, dk, J, K, dl, eH, bs, eI int32
	var dm, eJ, eK, bt, bu, bv, bw, dn, eL, do, i, l, j, dp, z int32
	_, _, _, _ = ds, dF, eg, eh
	dq = m.G0
	n = dq - 1104
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v < 2147483638 {
		goto A
	}
	bx = v
B:
	if 10 < v {
		goto C
	}
	L = v << 1
D:
	if 536870911 < uint32(L) {
		goto E
	}
	at = Fn2579(m, L<<2)
	a = m.M
	if at != 0 {
		goto F
	}
E:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = Fn1228(m, dr)
	a = m.M
	z = 0
b:
	m.G0 = n + 1104
	return z
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if au&32 == 0 {
		goto G
	}
	if au&64 != 0 {
		goto H
	}
	by = 28
I:
	ad = l1 + by
J:
	if 1 <= v {
		goto K
	}
	t = at
	e = 0
L:
	if -1 < e {
		goto M
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dO, 16884468)
	a = m.M
	f = dN
c:
	Fn2582(m, t)
	a = m.M
	if f == 0 {
		z = 0
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aW&32 == 0 {
		goto N
	}
	if aW&64 != 0 {
		goto O
	}
	cr = 28
P:
	b = f + cr
Q:
	if 1 <= e {
		goto R
	}
	dp = 0
S:
	Fn2582(m, dp)
	a = m.M
	z = f
	goto b
A:
	bx = v + 10
	goto B
C:
	L = bx
	goto D
G:
	dt = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = dt
	goto J
H:
	by = 20
	goto I
K:
	bz = n + -4
	bA = 0
	bB = L
	bC = at
	bD = bA
	N = bA
	bE = L
T:
	switch int32(uint32(au)>>2)&7 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ad+N<<2)))
	av = dw
m:
	bF = 1
	bG = N + bF
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	O = bB
	A = bC
	k = bD
	B = bE
	w = bF
h:
	C = w + -1
	bH = 2
	bI = n + C<<(uint(bH)%32)
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bH < B {
		P = O
		o = A
		s = B
		goto W
	}
	bJ = O + 10
	bK = Fn2581(m, A, bJ<<2)
	a = m.M
	if bK == 0 {
		goto X
	}
	P = bJ
	o = bK
	s = B + 10
W:
	aw = r + -44032
	if 11171 < uint32(aw) {
		goto Y
	}
	bL = 2
	bM = o + k<<(uint(bL)%32)
	bN = 65535
	bO = aw & bN
	bP = 588
	bQ = base.I32_div_u_s(bO, bP)
	*(*int32)(unsafe.Add(a, uint32(bM))) = bQ | 4352
	bR = 28
	dx = base.I32_div_u_s((aw-bQ*bP)&bN, bR)
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = dx + 4449
	ax = k + bL
	bS = base.I32_rem_u_s(bO, bR)
	if bS != 0 {
		goto Z
	}
	bT = s + -2
	if C == 0 {
		ag = ax
		aR = bT
		goto i
	}
	O = P
	A = o
	k = ax
	B = bT
	w = C
	goto h
aa:
	t = o
	e = ag
	goto L
V:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ad+N<<1))))
	av = dv
	goto m
U:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ad+N))))
	av = du
	goto m
i:
	if bG != v {
		bB = P
		bC = o
		bD = ag
		N = bG
		bE = aR
		goto T
	}
	goto aa
ab:
	ag = R
	aR = S
	goto i
d:
	if T != 0 {
		O = P
		A = o
		k = R
		B = S
		w = T
		goto h
	}
	goto ab
e:
	aK = ae << 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	Q = int32(uint32(aL) >> 8)
	if Q == 0 {
		goto n
	}
	if l2 != 0 {
		goto ac
	}
	if aL&255 != 0 {
		goto n
	}
ac:
	af = Q & 3
	if af == 0 {
		aO = C
		aP = Q
		goto ad
	}
	b9 = 2
	aM = aK + Q<<(uint(b9)%32) + 18335504
	aN = bz + w<<(uint(b9)%32)
	ca = af
ae:
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dI
	cb = ca + -1
	if cb != 0 {
		aM = aM + -4
		aN = aN + 4
		ca = cb
		goto ae
	}
	aO = w + af + -1
	aP = Q & 16777212
ad:
	if uint32(aL) < 1024 {
		R = k
		S = s
		T = aO
		goto d
	}
	cc = 2
	D = aK + aP<<(uint(cc)%32) + 18335492
	E = bz + (w+af)<<(uint(cc)%32)
	cd = aO
	ce = aP
af:
	cf = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+cf))) = dJ
	cg = 8
	aQ = 4
	dK = *(*int32)(unsafe.Add(a, uint32(D+aQ)))
	*(*int32)(unsafe.Add(a, uint32(E+cg))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D+cg)))
	*(*int32)(unsafe.Add(a, uint32(E+aQ))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D+cf)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	ch = cd + aQ
	ci = ce + -4
	if ci != 0 {
		D = D + -16
		E = E + 16
		cd = ch
		ce = ci
		goto af
	}
	R = k
	S = s
	T = ch
	goto d
f:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>7))+uint32(_consts[72]))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<8|r&127<<1)+uint32(_consts[73]))))
	ae = dH
	goto e
ag:
	if 1114111 < uint32(r) {
		ae = 0
		goto e
	}
	goto f
X:
	Fn2582(m, A)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = Fn1228(m, dE)
	a = m.M
	z = 0
	goto b
Y:
	if l0 == 0 {
		goto ag
	}
	bU = l0 + 4
	ay = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ay == 19619052 {
		goto j
	}
	bV = 19619052
	az = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	if az != 0 {
		goto ah
	}
	aA = ay
ai:
	if aA != bV {
		goto aj
	}
	aD = 1
o:
	if aD != 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b1 = m.T0[dz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if b1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = b1
	if w == 0 {
		ag = k
		aR = s
		goto i
	}
	O = P
	A = o
	B = s
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(o+ax<<2))) = bS + 4519
	R = k + 3
	S = s + -3
	T = C
	goto d
j:
	b2 = 0
	if 1114111 < uint32(r) {
		ae = b2
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aE == 19619052 {
		goto f
	}
	b3 = 19619052
	aF = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aF != 0 {
		goto ak
	}
	aG = aE
al:
	if aG != b3 {
		goto am
	}
	aJ = 1
p:
	if aJ != 0 {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+1))))
	if dD == 0 {
		ae = b2
		goto e
	}
	goto f
k:
	aD = aC
	goto o
ah:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if bY < 1 {
		aC = bX
		goto k
	}
	aB = az + 16
	bZ = bY
an:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dy == bV {
		goto ao
	}
	b0 = bZ + -1
	if b0 == 0 {
		aC = bX
		goto k
	}
	aB = aB + 4
	bZ = b0
	goto an
ap:
	aC = 0
	goto k
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(aA+128)))
	if bW != 0 {
		aA = bW
		goto ai
	}
	goto ap
ao:
	aD = 1
	goto o
l:
	aJ = aI
	goto p
ak:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if b6 < 1 {
		aI = b5
		goto l
	}
	aH = aF + 16
	b7 = b6
aq:
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dA == b3 {
		goto ar
	}
	b8 = b7 + -1
	if b8 == 0 {
		aI = b5
		goto l
	}
	aH = aH + 4
	b7 = b8
	goto aq
as:
	aI = 0
	goto l
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG+128)))
	if b4 != 0 {
		aG = b4
		goto al
	}
	goto as
ar:
	aJ = 1
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(o+k<<2))) = r
	R = k + 1
	S = s + -1
	T = C
	goto d
M:
	switch int32(3) {
	case 0:
		goto at
	case 1:
		goto au
	default:
	case 3:
		goto av
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dV, 16921526)
	a = m.M
	aV = dU
q:
	f = aV
	goto c
av:
	dT = Fn3318(m, t, e)
	a = m.M
	f = dT
	goto c
au:
	dS = Fn3317(m, t, e)
	a = m.M
	f = dS
	goto c
at:
	switch e {
	case 0:
		aV = 19697544
		goto q
	case 1:
		goto aw
	default:
	}
	aS = t + e
	U = t
ax:
	cm = 127
	if uint32(aS) <= uint32(U) {
		aU = cm
		goto r
	}
	if U&3 == 0 {
		goto ay
	}
	aT = U
az:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if -1 < dQ {
		U = aT + 1
		goto ax
	}
aA:
	aU = 255
r:
	F = Fn3297(m, e, aU)
	a = m.M
	if F != 0 {
		goto aB
	}
	f = 0
	goto c
aw:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	ck = cj & 255
	if cj < 0 {
		goto aC
	}
	cl = ck*24 + 19724404
aD:
	f = cl
	goto c
aC:
	cl = ck<<5 + 19723380
	goto aD
ay:
	V = U
aE:
	cn = V + 4
	if uint32(aS) < uint32(cn) {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if dP&-2139062144 == 0 {
		V = cn
		goto aE
	}
	goto aA
aF:
	if V == aS {
		aU = cm
		goto r
	}
	aT = V
	goto az
aB:
	co = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if co&32 == 0 {
		goto aG
	}
	if co&64 != 0 {
		goto aH
	}
	cp = 28
aI:
	cq = F + cp
aJ:
	if e == 0 {
		aV = F
		goto q
	}
	base.MemoryCopy(m, cq, t, e)
	f = F
	goto c
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(F+28)))
	cq = dR
	goto aJ
aH:
	cp = 20
	goto aI
N:
	dW = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = dW
	goto Q
O:
	cr = 20
	goto P
R:
	cs = 2
	p = int32(uint32(aW)>>(uint(cs)%32))&7 + -1
	aX = 0
	c = aX
	x = aX
	u = aX
aK:
	switch p {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	if 1114111 < uint32(ct) {
		cu = 0
		goto aN
	}
	ah = ct
s:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>6)&67108862)+uint32(_consts[74]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ<<8|ah&127<<1)+uint32(_consts[75]))))
	cu = d0
aN:
	W = c + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu*9)+uint32(_consts[76]))))
	if cv == 0 {
		goto t
	}
	if e <= W {
		goto t
	}
	G = c << 2
	H = c << 1
	cw = cv
	ai = W
	aY = 0
	aZ = b + cs + H
	a0 = G + 4
aO:
	switch p {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+a0)))
	if 1114111 < uint32(cx) {
		cy = 0
		goto aR
	}
	aj = cx
u:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[74]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d3<<8|aj&127<<1)+uint32(_consts[75]))))
	cy = d4
aR:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cy*9)+uint32(_consts[76]))))
	if a1 == 0 {
		d = ai
		cA = aY
		goto aS
	}
	if uint32(a1) < uint32(cw&255) {
		goto aT
	}
	a2 = aY
aU:
	cz = ai + 1
	if e != cz {
		cw = a1
		ai = cz
		aY = a2
		aZ = aZ + 2
		a0 = a0 + 4
		goto aO
	}
	d = e
	cA = a2
aS:
	if cA == 0 {
		i = d
		l = x
		j = u
		goto a
	}
	h = d - c
	if 19 < h {
		goto aV
	}
	if d <= W {
		i = d
		l = x
		j = u
		goto a
	}
	a3 = b + H
	a4 = b
	q = W
	a5 = b + G
aW:
	switch p {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if 1114111 < uint32(a6) {
		cB = 0
		ak = a6
		goto aZ
	}
	X = a6
v:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(X)>>6)&67108862)+uint32(_consts[74]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7<<8|X&127<<1)+uint32(_consts[75]))))
	cB = d8
	ak = X
aZ:
	if q <= c {
		goto g
	}
	cC = a4 + c
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cB*9)+uint32(_consts[76]))))
	Y = 0
	al = a3
	am = a5
a0:
	switch p {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1114111 < uint32(a7) {
		an = a7
		cD = 0
		goto a3
	}
	Z = a7
w:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Z)>>6)&67108862)+uint32(_consts[74]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<8|Z&127<<1)+uint32(_consts[75]))))
	an = Z
	cD = ed
a3:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cD*9)+uint32(_consts[76]))))
	if uint32(ee) <= uint32(d9&255) {
		goto a4
	}
	switch p {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = an
x:
	cE = Y + -1
	if c < q+cE {
		Y = cE
		al = al + -2
		am = am + -4
		goto a0
	}
	aa = c
a7:
	if aa == q {
		goto g
	}
	switch p {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+aa<<2))) = ak
g:
	cF = 1
	cG = q + cF
	if cG == d {
		i = d
		l = x
		j = u
		goto a
	}
	a3 = a3 + 2
	a4 = a4 + cF
	q = cG
	a5 = a5 + 4
	goto aW
ba:
	dp = j
	goto S
aM:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	ah = dY
	goto s
aL:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	ah = dX
	goto s
a:
	if i < e {
		c = i
		x = l
		u = j
		goto aK
	}
	goto ba
t:
	i = W
	l = x
	j = u
	goto a
aQ:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	aj = d2
	goto u
aP:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	aj = d1
	goto u
aT:
	a2 = 1
	goto aU
aV:
	if x < h {
		goto bb
	}
	g = u
	y = x
bc:
	base.MemoryFill(m, n+80, int32(0), int32(1024))
	eh = base.B2i32(d <= c)
	if d <= c {
		goto bd
	}
	cK = h
	a9 = b + H
	ba = b + c
	bb = b + G
be:
	switch p {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1114111 < uint32(cL) {
		cM = 0
		goto bh
	}
	ao = cL
y:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>6)&67108862)+uint32(_consts[74]))))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<8|ao&127<<1)+uint32(_consts[75]))))
	cM = el
bh:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cM*9)+uint32(_consts[76]))))
	cN = 2
	cO = n + 80 + em<<(uint(cN)%32)
	en = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = en + cP
	cQ = cK + -1
	if cQ != 0 {
		cK = cQ
		a9 = a9 + cN
		ba = ba + cP
		bb = bb + 4
		goto be
	}
bd:
	cR = 0
	bc = cR
	bd = cR
bi:
	ab = n + 80 + bc
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	cS = ab + 4
	ep = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = eo + bd
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = ab + 8
	eq = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = ep + cT
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	cW = ab + 12
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = eq + cV
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = bc + 16
	if cY != 1024 {
		bc = cY
		bd = er + cX
		goto bi
	}
	if d <= c {
		goto bj
	}
	cZ = h
	be = b + H
	bf = b + c
	bg = b + G
bk:
	switch p {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1114111 < uint32(bh) {
		c0 = bh
		c1 = 0
		goto bn
	}
	ac = bh
z:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ac)>>6)&67108862)+uint32(_consts[74]))))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<8|ac&127<<1)+uint32(_consts[75]))))
	c0 = ac
	c1 = ev
bn:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c1*9)+uint32(_consts[76]))))
	bi = 2
	c2 = n + 80 + ew<<(uint(bi)%32)
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 + c4
	*(*int32)(unsafe.Add(a, uint32(g+c3<<(uint(bi)%32)))) = c0
	c5 = cZ + -1
	if c5 != 0 {
		cZ = c5
		be = be + bi
		bf = bf + c4
		bg = bg + 4
		goto bk
	}
bj:
	switch p {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	c6 = h & 3
	if 4294967292 < uint32(c-d) {
		db = 0
		goto bq
	}
	c7 = 0
	ap = c7
	c8 = c7
br:
	aq = b + G + ap
	ar = g + ap
	ex = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	bj = 4
	ey = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	*(*int32)(unsafe.Add(a, uint32(aq+bj))) = ey
	c9 = 8
	ez = *(*int32)(unsafe.Add(a, uint32(ar+c9)))
	*(*int32)(unsafe.Add(a, uint32(aq+c9))) = ez
	da = 12
	eA = *(*int32)(unsafe.Add(a, uint32(ar+da)))
	*(*int32)(unsafe.Add(a, uint32(aq+da))) = eA
	bk = c8 + bj
	if h&2147483644 != bk {
		ap = ap + 16
		c8 = bk
		goto br
	}
	if c6 == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	db = bk
bq:
	dc = db << 2
	bl = g + dc
	bm = b + (G + dc)
	dd = c6
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = eB
	de = 4
	df = dd + -1
	if df != 0 {
		bl = bl + de
		bm = bm + de
		dd = df
		goto bs
	}
	i = d
	l = y
	j = g
	goto a
aY:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<1))))
	X = d6
	goto v
aX:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	X = d5
	goto v
a4:
	aa = q + Y
	goto a7
a2:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	Z = eb
	goto w
a1:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cC+Y))))
	Z = ea
	goto w
a6:
	*(*uint16)(unsafe.Add(a, uint32(al+2))) = uint16(an)
	goto x
a5:
	*(*uint8)(unsafe.Add(a, uint32(cC+Y+1))) = uint8(an)
	goto x
a9:
	*(*uint16)(unsafe.Add(a, uint32(b+aa<<1))) = uint16(ak)
	goto g
a8:
	*(*uint8)(unsafe.Add(a, uint32(b+aa))) = uint8(ak)
	goto g
bb:
	if 536870911 < uint32(h) {
		goto bt
	}
	cH = Fn2581(m, u, h<<2)
	a = m.M
	if cH != 0 {
		g = cH
		y = h
		goto bc
	}
bt:
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = Fn1228(m, ef)
	a = m.M
	Fn2582(m, u)
	a = m.M
	a8 = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		z = a8
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		z = a8
		goto b
	}
	Fn2323(m, f)
	a = m.M
	z = a8
	goto b
bg:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ao = ej
	goto y
bf:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ao = ei
	goto y
bm:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	ac = et
	goto z
bl:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ac = es
	goto z
bp:
	dk = h & 3
	if 4294967292 < uint32(c-d) {
		bu = 0
		goto bu
	}
	J = b + H
	K = g
	dl = 0
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eH)
	bs = 4
	eI = *(*int32)(unsafe.Add(a, uint32(K+bs)))
	*(*uint16)(unsafe.Add(a, uint32(J+2))) = uint16(eI)
	dm = 8
	eJ = *(*int32)(unsafe.Add(a, uint32(K+dm)))
	*(*uint16)(unsafe.Add(a, uint32(J+bs))) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint16)(unsafe.Add(a, uint32(J+6))) = uint16(eK)
	bt = dl + bs
	if h&2147483644 != bt {
		J = J + dm
		K = K + 16
		dl = bt
		goto bv
	}
	if dk == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	bu = bt
bu:
	bv = g + bu<<2
	bw = b + (H + bu<<1)
	dn = dk
bw:
	eL = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(eL)
	do = dn + -1
	if do != 0 {
		bv = bv + 4
		bw = bw + 2
		dn = do
		goto bw
	}
	i = d
	l = y
	j = g
	goto a
bo:
	dg = h & 3
	if 4294967292 < uint32(c-d) {
		bp = 0
		goto bx
	}
	I = g
	bn = 0
by:
	as = b + c + bn
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(eC)
	dh = 4
	eD = *(*int32)(unsafe.Add(a, uint32(I+dh)))
	*(*uint8)(unsafe.Add(a, uint32(as+1))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*uint8)(unsafe.Add(a, uint32(as+2))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*uint8)(unsafe.Add(a, uint32(as+3))) = uint8(eF)
	bo = bn + dh
	if h&2147483644 != bo {
		I = I + 16
		bn = bo
		goto by
	}
	if dg == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	bp = bo
bx:
	bq = g + bp<<2
	br = b + (c + bp)
	di = dg
bz:
	eG = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(eG)
	dj = di + -1
	if dj != 0 {
		bq = bq + 4
		br = br + 1
		di = dj
		goto bz
	}
	i = d
	l = y
	j = g
	goto a
}
func Fn7252(m *base.Module, l0 int32) int32 {
	a := m.M
	var cu, h, io, b6, f, ip, b7, cv, iq, ir, cw, is, it, cx, iu, iv int32
	var iw, ix, j, cy, iy, b8, iz, b9, cz, iA, iB, cA, iC, iD, cB, iE int32
	var iF, iG, iH, k, cC, iI, ca, cD, iJ, iK, cE, iL, iM, cF, iN, iO int32
	var iP, iQ, l, cG, iR, cb, cH, iS, iT, cI, iU, iV, cJ, iW, iX, iY int32
	var iZ, n, ck, cc, i0, cd, cK, i1, i2, cL, i3, i4, cM, i5, i6, i7 int32
	var i8, o, ce, i9, ja, jb, jc, cN, jd, cf, cO, je, jf, cP, jg, jh int32
	var ji, jj, cl, d, jk, cm, cQ, cn, cR, co, cS, jl, jm, g, e, cg int32
	var cT, cU, cp, cV, cW, cq, cX, cY, c, jn, jo, jp, ch, jq, cZ, c0 int32
	var c1, c2, c3, jr, c4, js, c5, ci, c6, c7, cr, c8, c9, cs, da, db int32
	var jt, dc, dd, de, p, ju, df, dg, q, jv, dh, di, r, jw, dj, dk int32
	var s, jx, dl, dm, t, jy, dn, do, u, jz, dp, dq, v, jA, dr, ds int32
	var w, jB, dt, du, x, jC, dv, dw, y, jD, dx, dy, z, jE, dz, dA int32
	var A, jF, dB, dC, B, jG, dD, dE, dF, C, jH, dG, dH, D, jI, dI int32
	var dJ, E, jJ, dK, dL, dM, F, jK, dN, dO, G, jL, dP, dQ, H, jM int32
	var dR, dS, I, jN, dT, dU, J, jO, dV, dW, K, jP, dX, dY, L, jQ int32
	var dZ, d0, N, jR, d1, d2, d3, O, jS, d4, d5, i, P, jT, d6, d7 int32
	var Q, jU, d8, d9, R, jV, ea, eb, S, jW, ec, ed, T, jX, ee, ef int32
	var U, jY, eg, eh, V, jZ, ei, ej, W, j0, ek, el, X, j1, em, en int32
	var Y, j2, eo, ep, Z, j3, eq, er, aa, j4, es, et, ab, j5, eu, ev int32
	var ac, j6, ew, ex, ad, j7, ey, ez, ae, j8, eA, eB, af, j9, eC, eD int32
	var ag, ka, eE, eF, ah, kb, eG, eH, ai, kc, eI, eJ, aj, kd, eK, eL int32
	var ak, ke, eM, eN, al, kf, eO, eP, am, kg, eQ, eR, an, kh, eS, eT int32
	var ao, ki, eU, eV, ap, kj, eW, eX, aq, kk, eY, eZ, ar, kl, e0, e1 int32
	var as, km, e2, e3, at, kn, e4, e5, au, ko, e6, e7, av, kp, e8, e9 int32
	var aw, kq, fa, fb, ax, kr, fc, fd, ay, ks, fe, ff, az, kt, fg, fh int32
	var aA, ku, fi, fj, aB, kv, fk, fl, aC, kw, fm, fn, aD, kx, fo, fp int32
	var aE, ky, fq, fr, aF, kz, fs, ft, aG, kA, fu, fv, aH, kB, fw, fx int32
	var aI, kC, fy, fz, aJ, kD, fA, fB, aK, kE, fC, fD, aL, kF, fE, fF int32
	var aM, kG, fG, fH, aN, kH, fI, fJ, aO, kI, fK, fL, aP, kJ, fM, fN int32
	var aQ, kK, fO, fP, aR, kL, fQ, fR, aS, kM, fS, fT, aT, kN, fU, fV int32
	var aU, kO, fW, fX, fY, aV, kP, fZ, f0, aW, kQ, f1, f2, aX, kR, f3 int32
	var f4, aY, kS, f5, f6, aZ, kT, f7, f8, a0, kU, f9, ga, a1, kV, gb int32
	var gc, a2, kW, gd, ge, a3, kX, gf, gg, a4, kY, gh, gi, a5, kZ, gj int32
	var gk, a6, k0, gl, gm, a7, k1, gn, gp, a8, k2, gq, gr, a9, k3, gs int32
	var gt, ba, k4, gu, gv, bb, k5, gw, gx, bc, k6, gy, gz, bd, k7, gA int32
	var gB, be, k8, gC, gD, bf, k9, gE, gF, bg, la, gG, gH, bh, lb, gI int32
	var gJ, bi, lc, gK, gL, bj, ld, gM, gN, bk, le, gO, gP, bl, lf, gQ int32
	var gR, bm, lg, gS, gT, bn, lh, gU, gV, bo, li, gW, gX, bp, lj, gY int32
	var gZ, bq, lk, g0, g1, br, ll, g2, g3, bs, lm, g4, g5, bt, ln, g6 int32
	var g7, bu, lo, g8, g9, bv, lp, ha, hb, bw, lq, hc, hd, bx, lr, he int32
	var hf, by, ls, hg, hh, bz, lt, hi, hj, bA, lu, hk, hl, bB, lv, hm int32
	var hn, bC, lw, ho, hp, bD, lx, hq, hr, bE, ly, hs, ht, bF, lz, hu int32
	var hv, bG, lA, hw, hx, bH, lB, hy, hz, bI, lC, hA, hB, bJ, lD, hC int32
	var hD, bK, lE, hE, hF, bL, lF, hG, hH, bM, lG, hI, hJ, bN, lH, hK int32
	var hL, bO, lI, hM, hN, bP, lJ, hO, hP, bQ, lK, hQ, hR, bR, lL, hS int32
	var hT, bS, lM, hU, hV, bT, lN, hW, hX, bU, lO, hY, hZ, bV, lP, h0 int32
	var h1, bW, lQ, h2, h3, bX, lR, h4, h5, bY, lS, h6, h7, bZ, lT, h8 int32
	var h9, b0, lU, ia, ib, b1, lV, ic, id, b2, lW, ie, ig, b3, lX, ih int32
	var ii, b4, lY, ij, ik, il, b5, lZ, im, in, l1, l2, l3, ct, l4, l5 int32
	var cj, l6, l7, l8, b int32
	_, _, _, _, _, _, _, _, _ = iw, iG, iP, iY, i7, ji, jk, l4, l8
	cu = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = -1000000000
	io = *(*int32)(unsafe.Add(a, _consts[77]))
	b6 = Fn4508(m, 16837982, io, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b6
	f = -1
	if b6 == cu {
		b = f
		goto b
	}
	ip = m.G0
	b7 = ip - 16
	m.G0 = b7
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cv == 19619052 {
		goto b0
	}
	iq = Fn2866(m, cv, 19619052)
	a = m.M
	if iq != 0 {
		goto b0
	}
	ir = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ir, 16899825)
	a = m.M
	j = -1
c:
	m.G0 = b7 + 16
	if j < 0 {
		b = f
		goto b
	}
	cy = 0
	iy = *(*int32)(unsafe.Add(a, _consts[77]))
	b8 = Fn4508(m, 16837966, iy, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b8
	if b8 == cy {
		b = f
		goto b
	}
	iz = m.G0
	b9 = iz - 16
	m.G0 = b9
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cz == 19619052 {
		goto b1
	}
	iA = Fn2866(m, cz, 19619052)
	a = m.M
	if iA != 0 {
		goto b1
	}
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, iB, 16899825)
	a = m.M
	k = -1
d:
	m.G0 = b9 + 16
	if k < 0 {
		b = f
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, _consts[77]))
	iI = m.G0
	ca = iI - 16
	m.G0 = ca
	cD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cD == 19619052 {
		goto b2
	}
	iJ = Fn2866(m, cD, 19619052)
	a = m.M
	if iJ != 0 {
		goto b2
	}
	iK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, iK, 16899825)
	a = m.M
	l = -1
e:
	m.G0 = ca + 16
	if l < 0 {
		b = f
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	iR = m.G0
	cb = iR - 16
	m.G0 = cb
	cH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cH == 19619052 {
		goto b3
	}
	iS = Fn2866(m, cH, 19619052)
	a = m.M
	if iS != 0 {
		goto b3
	}
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, iT, 16899825)
	a = m.M
	n = -1
f:
	m.G0 = cb + 16
	if n < 0 {
		b = f
		goto b
	}
	ck = 0
	cc = Fn2882(m, ck, 19885396, ck, l0, ck)
	a = m.M
	if cc == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	i0 = m.G0
	cd = i0 - 16
	m.G0 = cd
	cK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cK == 19619052 {
		goto b4
	}
	i1 = Fn2866(m, cK, 19619052)
	a = m.M
	if i1 != 0 {
		goto b4
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, i2, 16899825)
	a = m.M
	o = -1
g:
	m.G0 = cd + 16
	if o < 0 {
		b = f
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	i9 = Fn2836(m, ce)
	a = m.M
	if i9 != 0 {
		goto b5
	}
	ja = Fn2928(m, ce)
	a = m.M
	if 0 <= ja {
		goto b5
	}
	cN = -1
cf:
	if cN < 0 {
		b = f
		goto b
	}
	jd = m.G0
	cf = jd - 16
	m.G0 = cf
	cO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cO == 19619052 {
		goto b6
	}
	je = Fn2866(m, cO, 19619052)
	a = m.M
	if je != 0 {
		goto b6
	}
	jf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, jf, 16899825)
	a = m.M
	cl = -1
b7:
	m.G0 = cf + 16
	if cl < 0 {
		b = f
		goto b
	}
	d = Fn2579(m, 12)
	a = m.M
	if d != 0 {
		goto cg
	}
	jk = Fn4493(m)
	a = m.M
ch:
	if d == 0 {
		b = f
		goto b
	}
	if d != 0 {
		goto ci
	}
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, jm, 16840984)
	a = m.M
	e = jl
b8:
	if e != 0 {
		goto cj
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg == 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cT {
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = cU
	if cU != 0 {
		goto h
	}
	Fn2323(m, cg)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cV {
		goto b9
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cW
	if cW != 0 {
		goto b9
	}
	Fn2323(m, cp)
	a = m.M
b9:
	cq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cX {
		goto ca
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cY
	if cY != 0 {
		goto ca
	}
	Fn2323(m, cq)
	a = m.M
ca:
	Fn2582(m, d)
	a = m.M
	return -1
b:
	return b
b0:
	if b6 != 0 {
		goto ck
	}
	cw = -1
	is = Fn4469(m)
	a = m.M
	if is != 0 {
		j = cw
		goto c
	}
	it = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, it, 16965334)
	a = m.M
	j = cw
	goto c
ck:
	cx = Fn2277(m, l0)
	a = m.M
	if cx == 0 {
		iu = *(*int32)(unsafe.Add(a, _consts[5]))
		iv = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b7))) = iv
		iw = Fn4454(m, iu, 16940840, b7)
		a = m.M
		j = -1
		goto c
	}
	ix = Fn2031(m, cx, 16837989, b6)
	a = m.M
	j = ix
	goto c
b1:
	if b8 != 0 {
		goto cl
	}
	cA = -1
	iC = Fn4469(m)
	a = m.M
	if iC != 0 {
		k = cA
		goto d
	}
	iD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iD, 16965334)
	a = m.M
	k = cA
	goto d
cl:
	cB = Fn2277(m, l0)
	a = m.M
	if cB == 0 {
		iE = *(*int32)(unsafe.Add(a, _consts[5]))
		iF = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b9))) = iF
		iG = Fn4454(m, iE, 16940840, b9)
		a = m.M
		k = -1
		goto d
	}
	iH = Fn2031(m, cB, 16837973, b8)
	a = m.M
	k = iH
	goto d
b2:
	if cC != 0 {
		goto cm
	}
	cE = -1
	iL = Fn4469(m)
	a = m.M
	if iL != 0 {
		l = cE
		goto e
	}
	iM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iM, 16965334)
	a = m.M
	l = cE
	goto e
cm:
	cF = Fn2277(m, l0)
	a = m.M
	if cF == 0 {
		iN = *(*int32)(unsafe.Add(a, _consts[5]))
		iO = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(ca))) = iO
		iP = Fn4454(m, iN, 16940840, ca)
		a = m.M
		l = -1
		goto e
	}
	iQ = Fn2031(m, cF, 16838532, cC)
	a = m.M
	l = iQ
	goto e
b3:
	if cG != 0 {
		goto cn
	}
	cI = -1
	iU = Fn4469(m)
	a = m.M
	if iU != 0 {
		n = cI
		goto f
	}
	iV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, iV, 16965334)
	a = m.M
	n = cI
	goto f
cn:
	cJ = Fn2277(m, l0)
	a = m.M
	if cJ == 0 {
		iW = *(*int32)(unsafe.Add(a, _consts[5]))
		iX = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(cb))) = iX
		iY = Fn4454(m, iW, 16940840, cb)
		a = m.M
		n = -1
		goto f
	}
	iZ = Fn2031(m, cJ, 16784397, cG)
	a = m.M
	n = iZ
	goto f
b4:
	if cc != 0 {
		goto co
	}
	cL = -1
	i3 = Fn4469(m)
	a = m.M
	if i3 != 0 {
		o = cL
		goto g
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, i4, 16965334)
	a = m.M
	o = cL
	goto g
co:
	cM = Fn2277(m, l0)
	a = m.M
	if cM == 0 {
		i5 = *(*int32)(unsafe.Add(a, _consts[5]))
		i6 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(cd))) = i6
		i7 = Fn4454(m, i5, 16940840, cd)
		a = m.M
		o = -1
		goto g
	}
	i8 = Fn2031(m, cM, 16894245, cc)
	a = m.M
	o = i8
	goto g
b5:
	jb = Fn2857(m, ce)
	a = m.M
	jc = Fn5134(m, l0, jb, ce)
	a = m.M
	cN = jc
	goto cf
b6:
	cP = Fn2277(m, l0)
	a = m.M
	if cP == 0 {
		jg = *(*int32)(unsafe.Add(a, _consts[5]))
		jh = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(cf))) = jh
		ji = Fn4454(m, jg, 16940840, cf)
		a = m.M
		cl = -1
		goto b7
	}
	jj = Fn2031(m, cP, 16980771, 19571624)
	a = m.M
	cl = jj
	goto b7
cg:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = cQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	cn = *(*int32)(unsafe.Add(a, _consts[77]))
	cR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < cR {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = cR + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = cn
	co = *(*int32)(unsafe.Add(a, _consts[78]))
	cS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cS {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = cS + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = co
	goto ch
cj:
	c = -1
	if e == 0 {
		goto cb
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if jn != 19576388 {
		goto cb
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if jo != 0 {
		goto cs
	}
cb:
	jp = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, jp, 16797640)
	a = m.M
	c5 = -1
ct:
	if -1 < c5 {
		goto cu
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if ci == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = c7
	if c7 != 0 {
		goto i
	}
	Fn2323(m, ci)
	a = m.M
i:
	cr = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < c8 {
		goto cc
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = c9
	if c9 != 0 {
		goto cc
	}
	Fn2323(m, cr)
	a = m.M
cc:
	cs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	da = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < da {
		goto cd
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = db
	if db != 0 {
		goto cd
	}
	Fn2323(m, cs)
	a = m.M
cd:
	Fn2582(m, d)
	a = m.M
	return -1
ci:
	g = Fn4588(m, 19576388)
	a = m.M
	if g == 0 {
		e = 0
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 3249
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 16967203
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	e = g
	goto b8
cu:
	jt = Fn5134(m, l0, 16967211, e)
	a = m.M
	if e == 0 {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	if jt < 0 {
		b = c
		goto b
	}
	de = 0
	p = Fn1784(m, de)
	a = m.M
	ju = Fn5134(m, l0, 16974270, p)
	a = m.M
	if p == de {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
k:
	if ju < 0 {
		b = c
		goto b
	}
	q = Fn1784(m, 1)
	a = m.M
	jv = Fn5134(m, l0, 16949348, q)
	a = m.M
	if q == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto l
	}
	Fn2323(m, q)
	a = m.M
l:
	if jv < 0 {
		b = c
		goto b
	}
	r = Fn1784(m, 2)
	a = m.M
	jw = Fn5134(m, l0, 16980809, r)
	a = m.M
	if r == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto m
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto m
	}
	Fn2323(m, r)
	a = m.M
m:
	if jw < 0 {
		b = c
		goto b
	}
	s = Fn1784(m, 6)
	a = m.M
	jx = Fn5134(m, l0, 16964965, s)
	a = m.M
	if s == 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto n
	}
	Fn2323(m, s)
	a = m.M
n:
	if jx < 0 {
		b = c
		goto b
	}
	t = Fn1784(m, 5)
	a = m.M
	jy = Fn5134(m, l0, 16964920, t)
	a = m.M
	if t == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = do
	if do != 0 {
		goto o
	}
	Fn2323(m, t)
	a = m.M
o:
	if jy < 0 {
		b = c
		goto b
	}
	u = Fn1784(m, 8192)
	a = m.M
	jz = Fn5134(m, l0, 16974232, u)
	a = m.M
	if u == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto p
	}
	Fn2323(m, u)
	a = m.M
p:
	if jz < 0 {
		b = c
		goto b
	}
	v = Fn1784(m, 16384)
	a = m.M
	jA = Fn5134(m, l0, 16966785, v)
	a = m.M
	if v == 0 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ds
	if ds != 0 {
		goto q
	}
	Fn2323(m, v)
	a = m.M
q:
	if jA < 0 {
		b = c
		goto b
	}
	w = Fn1784(m, 3)
	a = m.M
	jB = Fn5134(m, l0, 16970438, w)
	a = m.M
	if w == 0 {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto r
	}
	Fn2323(m, w)
	a = m.M
r:
	if jB < 0 {
		b = c
		goto b
	}
	x = Fn1784(m, 5)
	a = m.M
	jC = Fn5134(m, l0, 16964222, x)
	a = m.M
	if x == 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto s
	}
	Fn2323(m, x)
	a = m.M
s:
	if jC < 0 {
		b = c
		goto b
	}
	y = Fn1784(m, 1)
	a = m.M
	jD = Fn5134(m, l0, 16966675, y)
	a = m.M
	if y == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
	if dy != 0 {
		goto t
	}
	Fn2323(m, y)
	a = m.M
t:
	if jD < 0 {
		b = c
		goto b
	}
	z = Fn1784(m, 1)
	a = m.M
	jE = Fn5134(m, l0, 16974020, z)
	a = m.M
	if z == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto u
	}
	Fn2323(m, z)
	a = m.M
u:
	if jE < 0 {
		b = c
		goto b
	}
	A = Fn1784(m, 2)
	a = m.M
	jF = Fn5134(m, l0, 16965640, A)
	a = m.M
	if A == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto v
	}
	Fn2323(m, A)
	a = m.M
v:
	if jF < 0 {
		b = c
		goto b
	}
	B = Fn1784(m, 2147483647)
	a = m.M
	jG = Fn5134(m, l0, 16949356, B)
	a = m.M
	if B == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto w
	}
	Fn2323(m, B)
	a = m.M
w:
	if jG < 0 {
		b = c
		goto b
	}
	dF = 0
	C = Fn1784(m, dF)
	a = m.M
	jH = Fn5134(m, l0, 16962929, C)
	a = m.M
	if C == dF {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dH
	if dH != 0 {
		goto x
	}
	Fn2323(m, C)
	a = m.M
x:
	if jH < 0 {
		b = c
		goto b
	}
	D = Fn1784(m, 6)
	a = m.M
	jI = Fn5134(m, l0, 16963079, D)
	a = m.M
	if D == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto y
	}
	Fn2323(m, D)
	a = m.M
y:
	if jI < 0 {
		b = c
		goto b
	}
	E = Fn1784(m, 17)
	a = m.M
	jJ = Fn5134(m, l0, 16963059, E)
	a = m.M
	if E == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto z
	}
	Fn2323(m, E)
	a = m.M
z:
	if jJ < 0 {
		b = c
		goto b
	}
	dM = 0
	F = Fn1784(m, dM)
	a = m.M
	jK = Fn5134(m, l0, 16962918, F)
	a = m.M
	if F == dM {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dO
	if dO != 0 {
		goto A
	}
	Fn2323(m, F)
	a = m.M
A:
	if jK < 0 {
		b = c
		goto b
	}
	G = Fn1784(m, 1)
	a = m.M
	jL = Fn5134(m, l0, 16962834, G)
	a = m.M
	if G == 0 {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto B
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto B
	}
	Fn2323(m, G)
	a = m.M
B:
	if jL < 0 {
		b = c
		goto b
	}
	H = Fn1784(m, 41)
	a = m.M
	jM = Fn5134(m, l0, 16980796, H)
	a = m.M
	if H == 0 {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dS
	if dS != 0 {
		goto C
	}
	Fn2323(m, H)
	a = m.M
C:
	if jM < 0 {
		b = c
		goto b
	}
	I = Fn1784(m, 6)
	a = m.M
	jN = Fn5134(m, l0, 16963067, I)
	a = m.M
	if I == 0 {
		goto D
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto D
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		goto D
	}
	Fn2323(m, I)
	a = m.M
D:
	if jN < 0 {
		b = c
		goto b
	}
	J = Fn1784(m, 17)
	a = m.M
	jO = Fn5134(m, l0, 16963047, J)
	a = m.M
	if J == 0 {
		goto E
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dW
	if dW != 0 {
		goto E
	}
	Fn2323(m, J)
	a = m.M
E:
	if jO < 0 {
		b = c
		goto b
	}
	K = Fn1784(m, 255)
	a = m.M
	jP = Fn5134(m, l0, 16946095, K)
	a = m.M
	if K == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto F
	}
	Fn2323(m, K)
	a = m.M
F:
	if jP < 0 {
		b = c
		goto b
	}
	L = Fn1784(m, 1024)
	a = m.M
	jQ = Fn5134(m, l0, 16973011, L)
	a = m.M
	if L == 0 {
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto G
	}
	Fn2323(m, L)
	a = m.M
G:
	if jQ < 0 {
		b = c
		goto b
	}
	N = Fn1784(m, 5000)
	a = m.M
	jR = Fn5134(m, l0, 16973027, N)
	a = m.M
	if N == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto H
	}
	Fn2323(m, N)
	a = m.M
H:
	if jR < 0 {
		b = c
		goto b
	}
	d3 = 0
	O = Fn1784(m, d3)
	a = m.M
	jS = Fn5134(m, l0, 16944703, O)
	a = m.M
	if O == d3 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d5
	if d5 != 0 {
		goto I
	}
	Fn2323(m, O)
	a = m.M
I:
	if jS < 0 {
		b = c
		goto b
	}
	i = -1
	P = Fn1784(m, i)
	a = m.M
	jT = Fn5134(m, l0, 16947703, P)
	a = m.M
	if P == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto J
	}
	Fn2323(m, P)
	a = m.M
J:
	if jT < 0 {
		b = i
		goto b
	}
	Q = Fn1784(m, 2130706433)
	a = m.M
	jU = Fn5134(m, l0, 16966929, Q)
	a = m.M
	if Q == 0 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d8 {
		goto K
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d9
	if d9 != 0 {
		goto K
	}
	Fn2323(m, Q)
	a = m.M
K:
	if jU < 0 {
		b = i
		goto b
	}
	R = Fn1784(m, -536870912)
	a = m.M
	jV = Fn5134(m, l0, 16962575, R)
	a = m.M
	if R == 0 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ea {
		goto L
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eb
	if eb != 0 {
		goto L
	}
	Fn2323(m, R)
	a = m.M
L:
	if jV < 0 {
		b = i
		goto b
	}
	S = Fn1784(m, -536870911)
	a = m.M
	jW = Fn5134(m, l0, 16962497, S)
	a = m.M
	if S == 0 {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ed
	if ed != 0 {
		goto M
	}
	Fn2323(m, S)
	a = m.M
M:
	if jW < 0 {
		b = i
		goto b
	}
	T = Fn1784(m, -536870657)
	a = m.M
	jX = Fn5134(m, l0, 16962535, T)
	a = m.M
	if T == 0 {
		goto N
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto N
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto N
	}
	Fn2323(m, T)
	a = m.M
N:
	if jX < 0 {
		b = i
		goto b
	}
	U = Fn1784(m, -1)
	a = m.M
	jY = Fn5134(m, l0, 16970569, U)
	a = m.M
	if U == 0 {
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto O
	}
	Fn2323(m, U)
	a = m.M
O:
	if jY < 0 {
		goto a
	}
	V = Fn1784(m, 4)
	a = m.M
	jZ = Fn5134(m, l0, 16955813, V)
	a = m.M
	if V == 0 {
		goto P
	}
	ei = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ej
	if ej != 0 {
		goto P
	}
	Fn2323(m, V)
	a = m.M
P:
	if jZ < 0 {
		goto a
	}
	W = Fn1784(m, 3)
	a = m.M
	j0 = Fn5134(m, l0, 16965877, W)
	a = m.M
	if W == 0 {
		goto Q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = el
	if el != 0 {
		goto Q
	}
	Fn2323(m, W)
	a = m.M
Q:
	if j0 < 0 {
		goto a
	}
	X = Fn1784(m, 1)
	a = m.M
	j1 = Fn5134(m, l0, 16955769, X)
	a = m.M
	if X == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto R
	}
	Fn2323(m, X)
	a = m.M
R:
	if j1 < 0 {
		goto a
	}
	Y = Fn1784(m, 2)
	a = m.M
	j2 = Fn5134(m, l0, 16965039, Y)
	a = m.M
	if Y == 0 {
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ep
	if ep != 0 {
		goto S
	}
	Fn2323(m, Y)
	a = m.M
S:
	if j2 < 0 {
		goto a
	}
	Z = Fn1784(m, 11)
	a = m.M
	j3 = Fn5134(m, l0, 16957244, Z)
	a = m.M
	if Z == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = er
	if er != 0 {
		goto T
	}
	Fn2323(m, Z)
	a = m.M
T:
	if j3 < 0 {
		goto a
	}
	aa = Fn1784(m, 6)
	a = m.M
	j4 = Fn5134(m, l0, 16955085, aa)
	a = m.M
	if aa == 0 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto U
	}
	Fn2323(m, aa)
	a = m.M
U:
	if j4 < 0 {
		goto a
	}
	ab = Fn1784(m, 20)
	a = m.M
	j5 = Fn5134(m, l0, 16957935, ab)
	a = m.M
	if ab == 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto V
	}
	Fn2323(m, ab)
	a = m.M
V:
	if j5 < 0 {
		goto a
	}
	ac = Fn1784(m, 7)
	a = m.M
	j6 = Fn5134(m, l0, 16955156, ac)
	a = m.M
	if ac == 0 {
		goto W
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ex
	if ex != 0 {
		goto W
	}
	Fn2323(m, ac)
	a = m.M
W:
	if j6 < 0 {
		goto a
	}
	ad = Fn1784(m, 13)
	a = m.M
	j7 = Fn5134(m, l0, 16955776, ad)
	a = m.M
	if ad == 0 {
		goto X
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto X
	}
	Fn2323(m, ad)
	a = m.M
X:
	if j7 < 0 {
		goto a
	}
	ae = Fn1784(m, 12)
	a = m.M
	j8 = Fn5134(m, l0, 16965046, ae)
	a = m.M
	if ae == 0 {
		goto Y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eA {
		goto Y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eB
	if eB != 0 {
		goto Y
	}
	Fn2323(m, ae)
	a = m.M
Y:
	if j8 < 0 {
		goto a
	}
	af = Fn1784(m, 7)
	a = m.M
	j9 = Fn5134(m, l0, 16955145, af)
	a = m.M
	if af == 0 {
		goto Z
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto Z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		goto Z
	}
	Fn2323(m, af)
	a = m.M
Z:
	if j9 < 0 {
		goto a
	}
	ag = Fn1784(m, 32)
	a = m.M
	ka = Fn5134(m, l0, 16968635, ag)
	a = m.M
	if ag == 0 {
		goto aa
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto aa
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto aa
	}
	Fn2323(m, ag)
	a = m.M
aa:
	if ka < 0 {
		goto a
	}
	ah = Fn1784(m, 33)
	a = m.M
	kb = Fn5134(m, l0, 16965022, ah)
	a = m.M
	if ah == 0 {
		goto ab
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eG {
		goto ab
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto ab
	}
	Fn2323(m, ah)
	a = m.M
ab:
	if kb < 0 {
		goto a
	}
	ai = Fn1784(m, 34)
	a = m.M
	kc = Fn5134(m, l0, 16962748, ai)
	a = m.M
	if ai == 0 {
		goto ac
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eJ
	if eJ != 0 {
		goto ac
	}
	Fn2323(m, ai)
	a = m.M
ac:
	if kc < 0 {
		goto a
	}
	aj = Fn1784(m, 35)
	a = m.M
	kd = Fn5134(m, l0, 16963006, aj)
	a = m.M
	if aj == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto ad
	}
	Fn2323(m, aj)
	a = m.M
ad:
	if kd < 0 {
		goto a
	}
	ak = Fn1784(m, 36)
	a = m.M
	ke = Fn5134(m, l0, 16962936, ak)
	a = m.M
	if ak == 0 {
		goto ae
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eM {
		goto ae
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eN
	if eN != 0 {
		goto ae
	}
	Fn2323(m, ak)
	a = m.M
ae:
	if ke < 0 {
		goto a
	}
	al = Fn1784(m, 1)
	a = m.M
	kf = Fn5134(m, l0, 16964997, al)
	a = m.M
	if al == 0 {
		goto af
	}
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto af
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto af
	}
	Fn2323(m, al)
	a = m.M
af:
	if kf < 0 {
		goto a
	}
	am = Fn1784(m, 1)
	a = m.M
	kg = Fn5134(m, l0, 16962722, am)
	a = m.M
	if am == 0 {
		goto ag
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto ag
	}
	Fn2323(m, am)
	a = m.M
ag:
	if kg < 0 {
		goto a
	}
	an = Fn1784(m, 20)
	a = m.M
	kh = Fn5134(m, l0, 16955750, an)
	a = m.M
	if an == 0 {
		goto ah
	}
	eS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eS {
		goto ah
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eT
	if eT != 0 {
		goto ah
	}
	Fn2323(m, an)
	a = m.M
ah:
	if kh < 0 {
		goto a
	}
	ao = Fn1784(m, 15)
	a = m.M
	ki = Fn5134(m, l0, 16972562, ao)
	a = m.M
	if ao == 0 {
		goto ai
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		goto ai
	}
	Fn2323(m, ao)
	a = m.M
ai:
	if ki < 0 {
		goto a
	}
	ap = Fn1784(m, 19)
	a = m.M
	kj = Fn5134(m, l0, 16948499, ap)
	a = m.M
	if ap == 0 {
		goto aj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eW {
		goto aj
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eX
	if eX != 0 {
		goto aj
	}
	Fn2323(m, ap)
	a = m.M
aj:
	if kj < 0 {
		goto a
	}
	aq = Fn1784(m, 8)
	a = m.M
	kk = Fn5134(m, l0, 16963533, aq)
	a = m.M
	if aq == 0 {
		goto ak
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eZ
	if eZ != 0 {
		goto ak
	}
	Fn2323(m, aq)
	a = m.M
ak:
	if kk < 0 {
		goto a
	}
	ar = Fn1784(m, 24)
	a = m.M
	kl = Fn5134(m, l0, 16947765, ar)
	a = m.M
	if ar == 0 {
		goto al
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e0 {
		goto al
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e1
	if e1 != 0 {
		goto al
	}
	Fn2323(m, ar)
	a = m.M
al:
	if kl < 0 {
		goto a
	}
	as = Fn1784(m, 37)
	a = m.M
	km = Fn5134(m, l0, 16971920, as)
	a = m.M
	if as == 0 {
		goto am
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e2 {
		goto am
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e3
	if e3 != 0 {
		goto am
	}
	Fn2323(m, as)
	a = m.M
am:
	if km < 0 {
		goto a
	}
	at = Fn1784(m, 38)
	a = m.M
	kn = Fn5134(m, l0, 16971904, at)
	a = m.M
	if at == 0 {
		goto an
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e4 {
		goto an
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e5
	if e5 != 0 {
		goto an
	}
	Fn2323(m, at)
	a = m.M
an:
	if kn < 0 {
		goto a
	}
	au = Fn1784(m, 39)
	a = m.M
	ko = Fn5134(m, l0, 16962981, au)
	a = m.M
	if au == 0 {
		goto ao
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e7
	if e7 != 0 {
		goto ao
	}
	Fn2323(m, au)
	a = m.M
ao:
	if ko < 0 {
		goto a
	}
	av = Fn1784(m, 40)
	a = m.M
	kp = Fn5134(m, l0, 16962955, av)
	a = m.M
	if av == 0 {
		goto ap
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto ap
	}
	Fn2323(m, av)
	a = m.M
ap:
	if kp < 0 {
		goto a
	}
	aw = Fn1784(m, 20)
	a = m.M
	kq = Fn5134(m, l0, 16962519, aw)
	a = m.M
	if aw == 0 {
		goto aq
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto aq
	}
	Fn2323(m, aw)
	a = m.M
aq:
	if kq < 0 {
		goto a
	}
	ax = Fn1784(m, 21)
	a = m.M
	kr = Fn5134(m, l0, 16962558, ax)
	a = m.M
	if ax == 0 {
		goto ar
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fd
	if fd != 0 {
		goto ar
	}
	Fn2323(m, ax)
	a = m.M
ar:
	if kr < 0 {
		goto a
	}
	ay = Fn1784(m, 18)
	a = m.M
	ks = Fn5134(m, l0, 16955712, ay)
	a = m.M
	if ay == 0 {
		goto as
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff
	if ff != 0 {
		goto as
	}
	Fn2323(m, ay)
	a = m.M
as:
	if ks < 0 {
		goto a
	}
	az = Fn1784(m, 17)
	a = m.M
	kt = Fn5134(m, l0, 16968651, az)
	a = m.M
	if az == 0 {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto at
	}
	Fn2323(m, az)
	a = m.M
at:
	if kt < 0 {
		goto a
	}
	aA = Fn1784(m, 19)
	a = m.M
	ku = Fn5134(m, l0, 16962766, aA)
	a = m.M
	if aA == 0 {
		goto au
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto au
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto au
	}
	Fn2323(m, aA)
	a = m.M
au:
	if ku < 0 {
		goto a
	}
	aB = Fn1784(m, 16)
	a = m.M
	kv = Fn5134(m, l0, 16955732, aB)
	a = m.M
	if aB == 0 {
		goto av
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fk {
		goto av
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fl
	if fl != 0 {
		goto av
	}
	Fn2323(m, aB)
	a = m.M
av:
	if kv < 0 {
		goto a
	}
	aC = Fn1784(m, 26)
	a = m.M
	kw = Fn5134(m, l0, 16944839, aC)
	a = m.M
	if aC == 0 {
		goto aw
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fm {
		goto aw
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fn
	if fn != 0 {
		goto aw
	}
	Fn2323(m, aC)
	a = m.M
aw:
	if kw < 0 {
		goto a
	}
	aD = Fn1784(m, 7)
	a = m.M
	kx = Fn5134(m, l0, 16964682, aD)
	a = m.M
	if aD == 0 {
		goto ax
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fo {
		goto ax
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp
	if fp != 0 {
		goto ax
	}
	Fn2323(m, aD)
	a = m.M
ax:
	if kx < 0 {
		goto a
	}
	aE = Fn1784(m, 62)
	a = m.M
	ky = Fn5134(m, l0, 16968470, aE)
	a = m.M
	if aE == 0 {
		goto ay
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fq {
		goto ay
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fr
	if fr != 0 {
		goto ay
	}
	Fn2323(m, aE)
	a = m.M
ay:
	if ky < 0 {
		goto a
	}
	aF = Fn1784(m, 59)
	a = m.M
	kz = Fn5134(m, l0, 16955097, aF)
	a = m.M
	if aF == 0 {
		goto az
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fs {
		goto az
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft
	if ft != 0 {
		goto az
	}
	Fn2323(m, aF)
	a = m.M
az:
	if kz < 0 {
		goto a
	}
	aG = Fn1784(m, 52)
	a = m.M
	kA = Fn5134(m, l0, 16948858, aG)
	a = m.M
	if aG == 0 {
		goto aA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fu {
		goto aA
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv
	if fv != 0 {
		goto aA
	}
	Fn2323(m, aG)
	a = m.M
aA:
	if kA < 0 {
		goto a
	}
	aH = Fn1784(m, 36)
	a = m.M
	kB = Fn5134(m, l0, 16965888, aH)
	a = m.M
	if aH == 0 {
		goto aB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fw {
		goto aB
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fx
	if fx != 0 {
		goto aB
	}
	Fn2323(m, aH)
	a = m.M
aB:
	if kB < 0 {
		goto a
	}
	aI = Fn1784(m, 54)
	a = m.M
	kC = Fn5134(m, l0, 16955171, aI)
	a = m.M
	if aI == 0 {
		goto aC
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fy {
		goto aC
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fz
	if fz != 0 {
		goto aC
	}
	Fn2323(m, aI)
	a = m.M
aC:
	if kC < 0 {
		goto a
	}
	aJ = Fn1784(m, 9)
	a = m.M
	kD = Fn5134(m, l0, 16962796, aJ)
	a = m.M
	if aJ == 0 {
		goto aD
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fA {
		goto aD
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fB
	if fB != 0 {
		goto aD
	}
	Fn2323(m, aJ)
	a = m.M
aD:
	if kD < 0 {
		goto a
	}
	aK = Fn1784(m, 61)
	a = m.M
	kE = Fn5134(m, l0, 16946356, aK)
	a = m.M
	if aK == 0 {
		goto aE
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		goto aE
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fD
	if fD != 0 {
		goto aE
	}
	Fn2323(m, aK)
	a = m.M
aE:
	if kE < 0 {
		goto a
	}
	aL = Fn1784(m, 50)
	a = m.M
	kF = Fn5134(m, l0, 16963544, aL)
	a = m.M
	if aL == 0 {
		goto aF
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fE {
		goto aF
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF
	if fF != 0 {
		goto aF
	}
	Fn2323(m, aL)
	a = m.M
aF:
	if kF < 0 {
		goto a
	}
	aM = Fn1784(m, 58)
	a = m.M
	kG = Fn5134(m, l0, 16955110, aM)
	a = m.M
	if aM == 0 {
		goto aG
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fG {
		goto aG
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fH
	if fH != 0 {
		goto aG
	}
	Fn2323(m, aM)
	a = m.M
aG:
	if kG < 0 {
		goto a
	}
	aN = Fn1784(m, 25)
	a = m.M
	kH = Fn5134(m, l0, 16957255, aN)
	a = m.M
	if aN == 0 {
		goto aH
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fI {
		goto aH
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fJ
	if fJ != 0 {
		goto aH
	}
	Fn2323(m, aN)
	a = m.M
aH:
	if kH < 0 {
		goto a
	}
	aO = Fn1784(m, 51)
	a = m.M
	kI = Fn5134(m, l0, 16948872, aO)
	a = m.M
	if aO == 0 {
		goto aI
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		goto aI
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	if fL != 0 {
		goto aI
	}
	Fn2323(m, aO)
	a = m.M
aI:
	if kI < 0 {
		goto a
	}
	aP = Fn1784(m, 53)
	a = m.M
	kJ = Fn5134(m, l0, 16955184, aP)
	a = m.M
	if aP == 0 {
		goto aJ
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fM {
		goto aJ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fN
	if fN != 0 {
		goto aJ
	}
	Fn2323(m, aP)
	a = m.M
aJ:
	if kJ < 0 {
		goto a
	}
	aQ = Fn1784(m, 49)
	a = m.M
	kK = Fn5134(m, l0, 16963557, aQ)
	a = m.M
	if aQ == 0 {
		goto aK
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fO {
		goto aK
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fP
	if fP != 0 {
		goto aK
	}
	Fn2323(m, aQ)
	a = m.M
aK:
	if kK < 0 {
		goto a
	}
	aR = Fn1784(m, 56)
	a = m.M
	kL = Fn5134(m, l0, 16957920, aR)
	a = m.M
	if aR == 0 {
		goto aL
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fR
	if fR != 0 {
		goto aL
	}
	Fn2323(m, aR)
	a = m.M
aL:
	if kL < 0 {
		goto a
	}
	aS = Fn1784(m, 66)
	a = m.M
	kM = Fn5134(m, l0, 16955626, aS)
	a = m.M
	if aS == 0 {
		goto aM
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fS {
		goto aM
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fT
	if fT != 0 {
		goto aM
	}
	Fn2323(m, aS)
	a = m.M
aM:
	if kM < 0 {
		goto a
	}
	aT = Fn1784(m, 57)
	a = m.M
	kN = Fn5134(m, l0, 16957909, aT)
	a = m.M
	if aT == 0 {
		goto aN
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fU {
		goto aN
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV
	if fV != 0 {
		goto aN
	}
	Fn2323(m, aT)
	a = m.M
aN:
	if kN < 0 {
		goto a
	}
	aU = Fn1784(m, 55)
	a = m.M
	kO = Fn5134(m, l0, 16955127, aU)
	a = m.M
	if aU == 0 {
		goto aO
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fW {
		goto aO
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fX
	if fX != 0 {
		goto aO
	}
	Fn2323(m, aU)
	a = m.M
aO:
	if kO < 0 {
		goto a
	}
	fY = 0
	aV = Fn1784(m, fY)
	a = m.M
	kP = Fn5134(m, l0, 16983620, aV)
	a = m.M
	if aV == fY {
		goto aP
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fZ {
		goto aP
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f0
	if f0 != 0 {
		goto aP
	}
	Fn2323(m, aV)
	a = m.M
aP:
	if kP < 0 {
		goto a
	}
	aW = Fn1784(m, 60)
	a = m.M
	kQ = Fn5134(m, l0, 16946369, aW)
	a = m.M
	if aW == 0 {
		goto aQ
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aQ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aQ
	}
	Fn2323(m, aW)
	a = m.M
aQ:
	if kQ < 0 {
		goto a
	}
	aX = Fn1784(m, 67)
	a = m.M
	kR = Fn5134(m, l0, 16955614, aX)
	a = m.M
	if aX == 0 {
		goto aR
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f4
	if f4 != 0 {
		goto aR
	}
	Fn2323(m, aX)
	a = m.M
aR:
	if kR < 0 {
		goto a
	}
	aY = Fn1784(m, 1)
	a = m.M
	kS = Fn5134(m, l0, 16944965, aY)
	a = m.M
	if aY == 0 {
		goto aS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		goto aS
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f6
	if f6 != 0 {
		goto aS
	}
	Fn2323(m, aY)
	a = m.M
aS:
	if kS < 0 {
		goto a
	}
	aZ = Fn1784(m, 2)
	a = m.M
	kT = Fn5134(m, l0, 16968443, aZ)
	a = m.M
	if aZ == 0 {
		goto aT
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f8
	if f8 != 0 {
		goto aT
	}
	Fn2323(m, aZ)
	a = m.M
aT:
	if kT < 0 {
		goto a
	}
	a0 = Fn1784(m, 3)
	a = m.M
	kU = Fn5134(m, l0, 16966520, a0)
	a = m.M
	if a0 == 0 {
		goto aU
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f9 {
		goto aU
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ga
	if ga != 0 {
		goto aU
	}
	Fn2323(m, a0)
	a = m.M
aU:
	if kU < 0 {
		goto a
	}
	a1 = Fn1784(m, 4)
	a = m.M
	kV = Fn5134(m, l0, 16971258, a1)
	a = m.M
	if a1 == 0 {
		goto aV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gb {
		goto aV
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gc
	if gc != 0 {
		goto aV
	}
	Fn2323(m, a1)
	a = m.M
aV:
	if kV < 0 {
		goto a
	}
	a2 = Fn1784(m, 5)
	a = m.M
	kW = Fn5134(m, l0, 16964983, a2)
	a = m.M
	if a2 == 0 {
		goto aW
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		goto aW
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		goto aW
	}
	Fn2323(m, a2)
	a = m.M
aW:
	if kW < 0 {
		goto a
	}
	a3 = Fn1784(m, 6)
	a = m.M
	kX = Fn5134(m, l0, 16948616, a3)
	a = m.M
	if a3 == 0 {
		goto aX
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gg
	if gg != 0 {
		goto aX
	}
	Fn2323(m, a3)
	a = m.M
aX:
	if kX < 0 {
		goto a
	}
	a4 = Fn1784(m, 7)
	a = m.M
	kY = Fn5134(m, l0, 16948628, a4)
	a = m.M
	if a4 == 0 {
		goto aY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gh {
		goto aY
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gi
	if gi != 0 {
		goto aY
	}
	Fn2323(m, a4)
	a = m.M
aY:
	if kY < 0 {
		goto a
	}
	a5 = Fn1784(m, 8)
	a = m.M
	kZ = Fn5134(m, l0, 16982438, a5)
	a = m.M
	if a5 == 0 {
		goto aZ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gj {
		goto aZ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gk
	if gk != 0 {
		goto aZ
	}
	Fn2323(m, a5)
	a = m.M
aZ:
	if kZ < 0 {
		goto a
	}
	a6 = Fn1784(m, 9)
	a = m.M
	k0 = Fn5134(m, l0, 16948063, a6)
	a = m.M
	if a6 == 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gl {
		goto a0
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gm
	if gm != 0 {
		goto a0
	}
	Fn2323(m, a6)
	a = m.M
a0:
	if k0 < 0 {
		goto a
	}
	a7 = Fn1784(m, 10)
	a = m.M
	k1 = Fn5134(m, l0, 16962893, a7)
	a = m.M
	if a7 == 0 {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gn {
		goto a1
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	if gp != 0 {
		goto a1
	}
	Fn2323(m, a7)
	a = m.M
a1:
	if k1 < 0 {
		goto a
	}
	a8 = Fn1784(m, 11)
	a = m.M
	k2 = Fn5134(m, l0, 16963498, a8)
	a = m.M
	if a8 == 0 {
		goto a2
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto a2
	}
	Fn2323(m, a8)
	a = m.M
a2:
	if k2 < 0 {
		goto a
	}
	a9 = Fn1784(m, 12)
	a = m.M
	k3 = Fn5134(m, l0, 16966916, a9)
	a = m.M
	if a9 == 0 {
		goto a3
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gs {
		goto a3
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gt
	if gt != 0 {
		goto a3
	}
	Fn2323(m, a9)
	a = m.M
a3:
	if k3 < 0 {
		goto a
	}
	ba = Fn1784(m, 13)
	a = m.M
	k4 = Fn5134(m, l0, 16963801, ba)
	a = m.M
	if ba == 0 {
		goto a4
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gu {
		goto a4
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gv
	if gv != 0 {
		goto a4
	}
	Fn2323(m, ba)
	a = m.M
a4:
	if k4 < 0 {
		goto a
	}
	bb = Fn1784(m, 14)
	a = m.M
	k5 = Fn5134(m, l0, 16968335, bb)
	a = m.M
	if bb == 0 {
		goto a5
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto a5
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto a5
	}
	Fn2323(m, bb)
	a = m.M
a5:
	if k5 < 0 {
		goto a
	}
	bc = Fn1784(m, 16)
	a = m.M
	k6 = Fn5134(m, l0, 16955040, bc)
	a = m.M
	if bc == 0 {
		goto a6
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto a6
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto a6
	}
	Fn2323(m, bc)
	a = m.M
a6:
	if k6 < 0 {
		goto a
	}
	bd = Fn1784(m, 17)
	a = m.M
	k7 = Fn5134(m, l0, 16966900, bd)
	a = m.M
	if bd == 0 {
		goto a7
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gA {
		goto a7
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gB
	if gB != 0 {
		goto a7
	}
	Fn2323(m, bd)
	a = m.M
a7:
	if k7 < 0 {
		goto a
	}
	be = Fn1784(m, 18)
	a = m.M
	k8 = Fn5134(m, l0, 16947346, be)
	a = m.M
	if be == 0 {
		goto a8
	}
	gC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gC {
		goto a8
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gD
	if gD != 0 {
		goto a8
	}
	Fn2323(m, be)
	a = m.M
a8:
	if k8 < 0 {
		goto a
	}
	bf = Fn1784(m, 19)
	a = m.M
	k9 = Fn5134(m, l0, 16957601, bf)
	a = m.M
	if bf == 0 {
		goto a9
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gE {
		goto a9
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gF
	if gF != 0 {
		goto a9
	}
	Fn2323(m, bf)
	a = m.M
a9:
	if k9 < 0 {
		goto a
	}
	bg = Fn1784(m, 20)
	a = m.M
	la = Fn5134(m, l0, 16969952, bg)
	a = m.M
	if bg == 0 {
		goto ba
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gG {
		goto ba
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gH
	if gH != 0 {
		goto ba
	}
	Fn2323(m, bg)
	a = m.M
ba:
	if la < 0 {
		goto a
	}
	bh = Fn1784(m, 21)
	a = m.M
	lb = Fn5134(m, l0, 16962420, bh)
	a = m.M
	if bh == 0 {
		goto bb
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gI {
		goto bb
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ
	if gJ != 0 {
		goto bb
	}
	Fn2323(m, bh)
	a = m.M
bb:
	if lb < 0 {
		goto a
	}
	bi = Fn1784(m, 22)
	a = m.M
	lc = Fn5134(m, l0, 16955794, bi)
	a = m.M
	if bi == 0 {
		goto bc
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gL
	if gL != 0 {
		goto bc
	}
	Fn2323(m, bi)
	a = m.M
bc:
	if lc < 0 {
		goto a
	}
	bj = Fn1784(m, 23)
	a = m.M
	ld = Fn5134(m, l0, 16964408, bj)
	a = m.M
	if bj == 0 {
		goto bd
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gM {
		goto bd
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN
	if gN != 0 {
		goto bd
	}
	Fn2323(m, bj)
	a = m.M
bd:
	if ld < 0 {
		goto a
	}
	bk = Fn1784(m, 24)
	a = m.M
	le = Fn5134(m, l0, 16962879, bk)
	a = m.M
	if bk == 0 {
		goto be
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gO {
		goto be
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gP
	if gP != 0 {
		goto be
	}
	Fn2323(m, bk)
	a = m.M
be:
	if le < 0 {
		goto a
	}
	bl = Fn1784(m, 25)
	a = m.M
	lf = Fn5134(m, l0, 16949775, bl)
	a = m.M
	if bl == 0 {
		goto bf
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gQ {
		goto bf
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR
	if gR != 0 {
		goto bf
	}
	Fn2323(m, bl)
	a = m.M
bf:
	if lf < 0 {
		goto a
	}
	bm = Fn1784(m, 26)
	a = m.M
	lg = Fn5134(m, l0, 16963521, bm)
	a = m.M
	if bm == 0 {
		goto bg
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gS {
		goto bg
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gT
	if gT != 0 {
		goto bg
	}
	Fn2323(m, bm)
	a = m.M
bg:
	if lg < 0 {
		goto a
	}
	bn = Fn1784(m, 27)
	a = m.M
	lh = Fn5134(m, l0, 16963688, bn)
	a = m.M
	if bn == 0 {
		goto bh
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gU {
		goto bh
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gV
	if gV != 0 {
		goto bh
	}
	Fn2323(m, bn)
	a = m.M
bh:
	if lh < 0 {
		goto a
	}
	bo = Fn1784(m, 28)
	a = m.M
	li = Fn5134(m, l0, 16963701, bo)
	a = m.M
	if bo == 0 {
		goto bi
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gW {
		goto bi
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gX
	if gX != 0 {
		goto bi
	}
	Fn2323(m, bo)
	a = m.M
bi:
	if li < 0 {
		goto a
	}
	bp = Fn1784(m, 29)
	a = m.M
	lj = Fn5134(m, l0, 16946056, bp)
	a = m.M
	if bp == 0 {
		goto bj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gY {
		goto bj
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gZ
	if gZ != 0 {
		goto bj
	}
	Fn2323(m, bp)
	a = m.M
bj:
	if lj < 0 {
		goto a
	}
	bq = Fn1784(m, 30)
	a = m.M
	lk = Fn5134(m, l0, 16949722, bq)
	a = m.M
	if bq == 0 {
		goto bk
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g0 {
		goto bk
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g1
	if g1 != 0 {
		goto bk
	}
	Fn2323(m, bq)
	a = m.M
bk:
	if lk < 0 {
		goto a
	}
	br = Fn1784(m, 31)
	a = m.M
	ll = Fn5134(m, l0, 16962910, br)
	a = m.M
	if br == 0 {
		goto bl
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g2 {
		goto bl
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g3
	if g3 != 0 {
		goto bl
	}
	Fn2323(m, br)
	a = m.M
bl:
	if ll < 0 {
		goto a
	}
	bs = Fn1784(m, 32)
	a = m.M
	lm = Fn5134(m, l0, 16947244, bs)
	a = m.M
	if bs == 0 {
		goto bm
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g4 {
		goto bm
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g5
	if g5 != 0 {
		goto bm
	}
	Fn2323(m, bs)
	a = m.M
bm:
	if lm < 0 {
		goto a
	}
	bt = Fn1784(m, 33)
	a = m.M
	ln = Fn5134(m, l0, 16944910, bt)
	a = m.M
	if bt == 0 {
		goto bn
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g6 {
		goto bn
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g7
	if g7 != 0 {
		goto bn
	}
	Fn2323(m, bt)
	a = m.M
bn:
	if ln < 0 {
		goto a
	}
	bu = Fn1784(m, 34)
	a = m.M
	lo = Fn5134(m, l0, 16971544, bu)
	a = m.M
	if bu == 0 {
		goto bo
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g8 {
		goto bo
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g9
	if g9 != 0 {
		goto bo
	}
	Fn2323(m, bu)
	a = m.M
bo:
	if lo < 0 {
		goto a
	}
	bv = Fn1784(m, 35)
	a = m.M
	lp = Fn5134(m, l0, 16969649, bv)
	a = m.M
	if bv == 0 {
		goto bp
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto bp
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hb
	if hb != 0 {
		goto bp
	}
	Fn2323(m, bv)
	a = m.M
bp:
	if lp < 0 {
		goto a
	}
	bw = Fn1784(m, 36)
	a = m.M
	lq = Fn5134(m, l0, 16962412, bw)
	a = m.M
	if bw == 0 {
		goto bq
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hc {
		goto bq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hd
	if hd != 0 {
		goto bq
	}
	Fn2323(m, bw)
	a = m.M
bq:
	if lq < 0 {
		goto a
	}
	bx = Fn1784(m, 37)
	a = m.M
	lr = Fn5134(m, l0, 16944952, bx)
	a = m.M
	if bx == 0 {
		goto br
	}
	he = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < he {
		goto br
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hf
	if hf != 0 {
		goto br
	}
	Fn2323(m, bx)
	a = m.M
br:
	if lr < 0 {
		goto a
	}
	by = Fn1784(m, 1)
	a = m.M
	ls = Fn5134(m, l0, 16944876, by)
	a = m.M
	if by == 0 {
		goto bs
	}
	hg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hg {
		goto bs
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hh
	if hh != 0 {
		goto bs
	}
	Fn2323(m, by)
	a = m.M
bs:
	if ls < 0 {
		goto a
	}
	bz = Fn1784(m, 2)
	a = m.M
	lt = Fn5134(m, l0, 16964365, bz)
	a = m.M
	if bz == 0 {
		goto bt
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hi {
		goto bt
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hj
	if hj != 0 {
		goto bt
	}
	Fn2323(m, bz)
	a = m.M
bt:
	if lt < 0 {
		goto a
	}
	bA = Fn1784(m, 3)
	a = m.M
	lu = Fn5134(m, l0, 16956289, bA)
	a = m.M
	if bA == 0 {
		goto bu
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hk {
		goto bu
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hl
	if hl != 0 {
		goto bu
	}
	Fn2323(m, bA)
	a = m.M
bu:
	if lu < 0 {
		goto a
	}
	bB = Fn1784(m, 4)
	a = m.M
	lv = Fn5134(m, l0, 16965812, bB)
	a = m.M
	if bB == 0 {
		goto bv
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hm {
		goto bv
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hn
	if hn != 0 {
		goto bv
	}
	Fn2323(m, bB)
	a = m.M
bv:
	if lv < 0 {
		goto a
	}
	bC = Fn1784(m, 5)
	a = m.M
	lw = Fn5134(m, l0, 16944865, bC)
	a = m.M
	if bC == 0 {
		goto bw
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ho {
		goto bw
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hp
	if hp != 0 {
		goto bw
	}
	Fn2323(m, bC)
	a = m.M
bw:
	if lw < 0 {
		goto a
	}
	bD = Fn1784(m, 6)
	a = m.M
	lx = Fn5134(m, l0, 16944591, bD)
	a = m.M
	if bD == 0 {
		goto bx
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hq {
		goto bx
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hr
	if hr != 0 {
		goto bx
	}
	Fn2323(m, bD)
	a = m.M
bx:
	if lx < 0 {
		goto a
	}
	bE = Fn1784(m, 7)
	a = m.M
	ly = Fn5134(m, l0, 16974854, bE)
	a = m.M
	if bE == 0 {
		goto by
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hs {
		goto by
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ht
	if ht != 0 {
		goto by
	}
	Fn2323(m, bE)
	a = m.M
by:
	if ly < 0 {
		goto a
	}
	bF = Fn1784(m, 8)
	a = m.M
	lz = Fn5134(m, l0, 16970954, bF)
	a = m.M
	if bF == 0 {
		goto bz
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hu {
		goto bz
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hv
	if hv != 0 {
		goto bz
	}
	Fn2323(m, bF)
	a = m.M
bz:
	if lz < 0 {
		goto a
	}
	bG = Fn1784(m, 9)
	a = m.M
	lA = Fn5134(m, l0, 16971985, bG)
	a = m.M
	if bG == 0 {
		goto bA
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto bA
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto bA
	}
	Fn2323(m, bG)
	a = m.M
bA:
	if lA < 0 {
		goto a
	}
	bH = Fn1784(m, 10)
	a = m.M
	lB = Fn5134(m, l0, 16970457, bH)
	a = m.M
	if bH == 0 {
		goto bB
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hy {
		goto bB
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hz
	if hz != 0 {
		goto bB
	}
	Fn2323(m, bH)
	a = m.M
bB:
	if lB < 0 {
		goto a
	}
	bI = Fn1784(m, 11)
	a = m.M
	lC = Fn5134(m, l0, 16964877, bI)
	a = m.M
	if bI == 0 {
		goto bC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hA {
		goto bC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hB
	if hB != 0 {
		goto bC
	}
	Fn2323(m, bI)
	a = m.M
bC:
	if lC < 0 {
		goto a
	}
	bJ = Fn1784(m, 12)
	a = m.M
	lD = Fn5134(m, l0, 16955201, bJ)
	a = m.M
	if bJ == 0 {
		goto bD
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto bD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto bD
	}
	Fn2323(m, bJ)
	a = m.M
bD:
	if lD < 0 {
		goto a
	}
	bK = Fn1784(m, 13)
	a = m.M
	lE = Fn5134(m, l0, 16965123, bK)
	a = m.M
	if bK == 0 {
		goto bE
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hE {
		goto bE
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hF
	if hF != 0 {
		goto bE
	}
	Fn2323(m, bK)
	a = m.M
bE:
	if lE < 0 {
		goto a
	}
	bL = Fn1784(m, 14)
	a = m.M
	lF = Fn5134(m, l0, 16945557, bL)
	a = m.M
	if bL == 0 {
		goto bF
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hG {
		goto bF
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hH
	if hH != 0 {
		goto bF
	}
	Fn2323(m, bL)
	a = m.M
bF:
	if lF < 0 {
		goto a
	}
	bM = Fn1784(m, 1)
	a = m.M
	lG = Fn5134(m, l0, 16969638, bM)
	a = m.M
	if bM == 0 {
		goto bG
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hI {
		goto bG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hJ
	if hJ != 0 {
		goto bG
	}
	Fn2323(m, bM)
	a = m.M
bG:
	if lG < 0 {
		goto a
	}
	bN = Fn1784(m, 2)
	a = m.M
	lH = Fn5134(m, l0, 16970965, bN)
	a = m.M
	if bN == 0 {
		goto bH
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hK {
		goto bH
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hL
	if hL != 0 {
		goto bH
	}
	Fn2323(m, bN)
	a = m.M
bH:
	if lH < 0 {
		goto a
	}
	bO = Fn1784(m, 4)
	a = m.M
	lI = Fn5134(m, l0, 16947409, bO)
	a = m.M
	if bO == 0 {
		goto bI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hM {
		goto bI
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hN
	if hN != 0 {
		goto bI
	}
	Fn2323(m, bO)
	a = m.M
bI:
	if lI < 0 {
		goto a
	}
	bP = Fn1784(m, 8)
	a = m.M
	lJ = Fn5134(m, l0, 16946166, bP)
	a = m.M
	if bP == 0 {
		goto bJ
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hO {
		goto bJ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hP
	if hP != 0 {
		goto bJ
	}
	Fn2323(m, bP)
	a = m.M
bJ:
	if lJ < 0 {
		goto a
	}
	bQ = Fn1784(m, 15)
	a = m.M
	lK = Fn5134(m, l0, 16966481, bQ)
	a = m.M
	if bQ == 0 {
		goto bK
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hQ {
		goto bK
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hR
	if hR != 0 {
		goto bK
	}
	Fn2323(m, bQ)
	a = m.M
bK:
	if lK < 0 {
		goto a
	}
	bR = Fn1784(m, 256)
	a = m.M
	lL = Fn5134(m, l0, 16965606, bR)
	a = m.M
	if bR == 0 {
		goto bL
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hS {
		goto bL
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hT
	if hT != 0 {
		goto bL
	}
	Fn2323(m, bR)
	a = m.M
bL:
	if lL < 0 {
		goto a
	}
	bS = Fn1784(m, 512)
	a = m.M
	lM = Fn5134(m, l0, 16968427, bS)
	a = m.M
	if bS == 0 {
		goto bM
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hU {
		goto bM
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hV
	if hV != 0 {
		goto bM
	}
	Fn2323(m, bS)
	a = m.M
bM:
	if lM < 0 {
		goto a
	}
	bT = Fn1784(m, 1024)
	a = m.M
	lN = Fn5134(m, l0, 16968356, bT)
	a = m.M
	if bT == 0 {
		goto bN
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto bN
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hX
	if hX != 0 {
		goto bN
	}
	Fn2323(m, bT)
	a = m.M
bN:
	if lN < 0 {
		goto a
	}
	bU = Fn1784(m, 2048)
	a = m.M
	lO = Fn5134(m, l0, 16973288, bU)
	a = m.M
	if bU == 0 {
		goto bO
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hY {
		goto bO
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hZ
	if hZ != 0 {
		goto bO
	}
	Fn2323(m, bU)
	a = m.M
bO:
	if lO < 0 {
		goto a
	}
	bV = Fn1784(m, 1536)
	a = m.M
	lP = Fn5134(m, l0, 16948752, bV)
	a = m.M
	if bV == 0 {
		goto bP
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h0 {
		goto bP
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h1
	if h1 != 0 {
		goto bP
	}
	Fn2323(m, bV)
	a = m.M
bP:
	if lP < 0 {
		goto a
	}
	bW = Fn1784(m, 1025)
	a = m.M
	lQ = Fn5134(m, l0, 16947373, bW)
	a = m.M
	if bW == 0 {
		goto bQ
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h2 {
		goto bQ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h3
	if h3 != 0 {
		goto bQ
	}
	Fn2323(m, bW)
	a = m.M
bQ:
	if lQ < 0 {
		goto a
	}
	bX = Fn1784(m, 32)
	a = m.M
	lR = Fn5134(m, l0, 16946140, bX)
	a = m.M
	if bX == 0 {
		goto bR
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h4 {
		goto bR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h5
	if h5 != 0 {
		goto bR
	}
	Fn2323(m, bX)
	a = m.M
bR:
	if lR < 0 {
		goto a
	}
	bY = Fn1784(m, 1)
	a = m.M
	lS = Fn5134(m, l0, 16964591, bY)
	a = m.M
	if bY == 0 {
		goto bS
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h6 {
		goto bS
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = h7
	if h7 != 0 {
		goto bS
	}
	Fn2323(m, bY)
	a = m.M
bS:
	if lS < 0 {
		goto a
	}
	bZ = Fn1784(m, 2)
	a = m.M
	lT = Fn5134(m, l0, 16947394, bZ)
	a = m.M
	if bZ == 0 {
		goto bT
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < h8 {
		goto bT
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = h9
	if h9 != 0 {
		goto bT
	}
	Fn2323(m, bZ)
	a = m.M
bT:
	if lT < 0 {
		goto a
	}
	b0 = Fn1784(m, 4)
	a = m.M
	lU = Fn5134(m, l0, 16972323, b0)
	a = m.M
	if b0 == 0 {
		goto bU
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ia {
		goto bU
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ib
	if ib != 0 {
		goto bU
	}
	Fn2323(m, b0)
	a = m.M
bU:
	if lU < 0 {
		goto a
	}
	b1 = Fn1784(m, 8)
	a = m.M
	lV = Fn5134(m, l0, 16946151, b1)
	a = m.M
	if b1 == 0 {
		goto bV
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto bV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto bV
	}
	Fn2323(m, b1)
	a = m.M
bV:
	if lV < 0 {
		goto a
	}
	b2 = Fn1784(m, 16)
	a = m.M
	lW = Fn5134(m, l0, 16964931, b2)
	a = m.M
	if b2 == 0 {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ie {
		goto bW
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ig
	if ig != 0 {
		goto bW
	}
	Fn2323(m, b2)
	a = m.M
bW:
	if lW < 0 {
		goto a
	}
	b3 = Fn1784(m, 1)
	a = m.M
	lX = Fn5134(m, l0, 16972236, b3)
	a = m.M
	if b3 == 0 {
		goto bX
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ih {
		goto bX
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ii
	if ii != 0 {
		goto bX
	}
	Fn2323(m, b3)
	a = m.M
bX:
	if lX < 0 {
		goto a
	}
	b4 = Fn1784(m, 2)
	a = m.M
	lY = Fn5134(m, l0, 16957049, b4)
	a = m.M
	if b4 == 0 {
		goto bY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ij {
		goto bY
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ik
	if ik != 0 {
		goto bY
	}
	Fn2323(m, b4)
	a = m.M
bY:
	if lY < 0 {
		goto a
	}
	il = 0
	b5 = Fn1784(m, 3)
	a = m.M
	lZ = Fn5134(m, l0, 16957064, b5)
	a = m.M
	if b5 == il {
		goto bZ
	}
	im = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < im {
		goto bZ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = in
	if in != 0 {
		goto bZ
	}
	Fn2323(m, b5)
	a = m.M
bZ:
	if lZ < 0 {
		goto a
	}
	l1 = *(*int32)(unsafe.Add(a, _consts[79]))
	if l1 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	l2 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if l2 != 0 {
		goto cv
	}
	l3 = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(l3)
cv:
	ct = 19666336
	l4 = Fn9331(m, ct)
	a = m.M
	l5 = Fn9332(m, ct, 19551284)
	a = m.M
	if l5 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = ct
ce:
	cj = Fn2575(m, 1)
	a = m.M
	if cj == 0 {
		goto cw
	}
	l6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(l6)
cw:
	*(*int32)(unsafe.Add(a, _consts[82])) = cj
	if cj != 0 {
		b = il
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	l8 = Fn1228(m, l7)
	a = m.M
a:
	b = -1
	goto b
cs:
	ch = e + -8
	jq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if jq != 0 {
		goto cx
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+3836)))
	c1 = c0 + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ch
	c3 = e + -4
	jr = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2 | jr&3
	c4 = cZ + 3824
	js = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = js + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0
	*(*int32)(unsafe.Add(a, uint32(c1))) = ch
cx:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 3251
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 3250
	c5 = 0
	goto ct
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, fe, c, ff, fg, bE, fh, fi, s, aM, fj, bF, aN, aO, fk, al int32
	var fl, bG, fm, C, bH, bI, D, am, bJ, bK, bL, aP, bM, fn, fo, bN int32
	var bO, fp, E, fq, fr, fs, ft, fu, l, an, bP, bQ, bR, bS, aQ, fv int32
	var fw, aR, aS, aT, bT, fx, fy, j, aU, bU, ao, bV, bW, aV, ap, fz int32
	var bX, bY, fA, bZ, b0, fB, fC, aq, F, b1, b2, b3, fD, b4, b5, G int32
	var b6, b7, H, b8, b9, I, b, ca, cb, cc, fE, cd, fF, t, ce, cf int32
	var cg, ar, ch, ci, fG, cj, fH, fI, fJ, fK, fL, ck, fM, cl, n, aW int32
	var cm, cn, aX, co, cp, fN, cq, fO, cr, fP, cs, fQ, fR, fS, ct, e int32
	var cu, fT, fU, cv, fV, cw, as, cx, cy, cz, fW, cA, at, cB, cC, cD int32
	var cE, au, u, fX, cF, aY, aZ, fY, av, fZ, cG, f0, J, cH, cI, K int32
	var aw, cJ, cK, cL, a0, cM, f1, f2, cN, cO, f3, L, f4, f5, f6, f7 int32
	var f8, o, ax, a1, v, f9, cP, a2, a3, ga, ay, gb, cQ, gc, N, cR int32
	var cS, O, az, cT, cU, cV, a4, cW, gd, ge, cX, cY, gf, P, gg, gh int32
	var gi, gj, gk, p, aA, gl, gm, cZ, aB, c0, c1, a5, c2, c3, c4, gn int32
	var gp, c5, gq, gr, gs, c6, c7, gt, gu, a6, c8, g, gv, c9, da, db int32
	var a7, gw, gx, dc, dd, de, a8, df, dg, gy, x, aC, dh, gz, gA, a9 int32
	var Q, gB, aD, di, dj, dk, dl, gC, y, dm, dn, R, do, dp, dq, dr int32
	var ds, dt, du, gD, gE, dv, gF, h, dw, gG, gH, gI, gJ, k, dx, dy int32
	var dz, dA, gK, gL, gM, S, ba, dB, dC, z, dD, dE, aE, dF, gN, w int32
	var dG, bb, dH, dI, gO, T, dJ, gP, gQ, aF, dK, dL, gR, dM, bc, bd int32
	var dN, dO, gS, f, aG, gT, dP, be, gU, dQ, gV, bf, U, V, dR, dS int32
	var gW, dT, dU, dV, W, dW, dX, dY, aH, gX, aI, bg, bh, dZ, d0, d1 int32
	var bi, d2, gY, d3, bj, bk, bl, aJ, bm, bn, d4, d5, d6, bo, d7, gZ int32
	var d8, bp, bq, d9, ea, g0, g1, br, eb, i, g2, ec, ed, ee, bs, g3 int32
	var g4, ef, eg, eh, bt, ei, ej, g5, A, aK, g6, bu, q, X, ek, el int32
	var g7, g8, aL, em, en, eo, ep, eq, er, g9, B, es, et, Y, eu, ev int32
	var ew, ex, ey, ez, eA, ha, hb, eB, eC, hc, eD, hd, eE, eF, bv, he int32
	var bw, Z, aa, eG, eH, hf, eI, eJ, eK, ab, eL, eM, eN, bx, hg, by int32
	var ac, ad, eO, eP, hh, eQ, eR, eS, ae, eT, eU, bz, hi, hj, bA, af int32
	var ag, eV, eW, hk, eX, eY, eZ, ah, e0, e1, bB, hl, e2, e3, hm, bC int32
	var ai, aj, e4, e5, hn, e6, e7, e8, ak, e9, fa, ho, bD, fb, fc, fd int32
	var d int32
	_ = fh
	r = 0
	fe = m.G0
	c = fe - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	ff = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ff == r {
		goto au
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l2 != 0 {
		goto av
	}
	bE = 19619644
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	fh = Fn4454(m, fg, 16961628, c+80)
	a = m.M
	d = r
a:
	m.G0 = c + 112
	return d
au:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if fi&4 == 0 {
		j = l2
		aU = 1
		goto ax
	}
	if l2 == 0 {
		goto ay
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aM = 0
	if l2 == aM {
		l = aM
		goto c
	}
	if s == 0 {
		l = aM
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(fj+84)))
	if bF&67108864 == 0 {
		goto az
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = Fn4006(m, aO, 2)
	a = m.M
	if fk == aN {
		goto aA
	}
	al = aO + 88
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	fm = *(*int32)(unsafe.Add(a, _consts[15]))
	C = Fn3310(m, 16900528)
	a = m.M
	if C == bG {
		goto t
	}
	Fn4458(m, aO, fm, C)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto t
	}
	Fn2323(m, C)
	a = m.M
t:
	D = 0
	Fn4471(m, 16900479, D)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fl
	if am == D {
		l = D
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bJ {
		l = D
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bK
	if bK != 0 {
		l = D
		goto c
	}
	Fn2323(m, am)
	a = m.M
	an = 0
u:
	if an != 0 {
		aS = l2
		aT = 1
		goto J
	}
ay:
	bP = l1 + 44
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto aB
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR
	aS = bQ
	aT = bR
J:
	bT = l1 + 58
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fy = fx & 251
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(fy)
	j = aS
	aU = aT
ax:
	bU = l1 + 64
	ao = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ao == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW
	if bW != 0 {
		goto v
	}
	Fn2323(m, ao)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	if aV != 0 {
		goto aC
	}
	ap = 0
	fz = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, fz, 16796934)
	a = m.M
	if aU != 0 {
		d = ap
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		d = ap
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		d = ap
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = ap
	goto a
av:
	bE = l2
	goto aw
c:
	an = l
	goto u
az:
	bO = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if fp&64 != 0 {
		goto aD
	}
	E = l2
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+84)))
	if -1 < fr {
		goto j
	}
	if -1 < bF {
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if fs&1073741824 == 0 {
		goto j
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if ft&64 == 0 {
		goto j
	}
	fu = Fn2866(m, E, s)
	a = m.M
	an = fu
	goto u
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bL < 1 {
		l = aN
		goto c
	}
	aP = s + 16
	bM = bL
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(aP)))
	fo = Fn4470(m, l2, fn)
	a = m.M
	if fo != 0 {
		goto aG
	}
	bN = bM + -1
	if bN == 0 {
		l = aN
		goto c
	}
	aP = aP + 4
	bM = bN
	goto aF
aG:
	an = 1
	goto u
j:
	l = base.B2i32(E == s)
	goto c
aD:
	E = bO
	goto aE
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aQ == 0 {
		goto aH
	}
	if aQ != 19619644 {
		goto aI
	}
aH:
	fv = Fn888(m, bS)
	a = m.M
	aR = fv
aJ:
	if aR != 0 {
		aS = aR
		aT = 0
		goto J
	}
	d = 0
	goto a
aI:
	fw = Fn903(m, bS, aQ)
	a = m.M
	aR = fw
	goto aJ
aC:
	if j != 0 {
		goto aK
	}
	fA = Fn627(m, aV, 19619644, c+88)
	a = m.M
	I = fA
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ca = 1
	if uint32(ca) < uint32(I+ca) {
		goto aL
	}
	if b == 0 {
		goto aM
	}
	cb = l1 + 58
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc&4 == 0 {
		goto aN
	}
	fE = cc & 250
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(fE)
	cd = l1 + 52
	fF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fF != 0 {
		n = 19571624
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 1
	if t != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = t
m:
	fG = Fn7313(m, l0, l1)
	a = m.M
	if fG == -1 {
		goto aP
	}
	cj = 19571608
aQ:
	n = cj
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cm {
		goto K
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn
	if cn != 0 {
		goto K
	}
	Fn2323(m, aW)
	a = m.M
K:
	if n == 0 {
		d = r
		goto a
	}
	aX = 19619644
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		d = aX
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		d = aX
		goto a
	}
	Fn2323(m, n)
	a = m.M
	d = aX
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aV
	bZ = Fn920(m, 19722836, c+104, -2147483646, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bZ
	if bZ != 0 {
		H = 1
		goto aR
	}
	b0 = 0
	fB = *(*int32)(unsafe.Add(a, _consts[83]))
	fC = Fn4474(m, fB)
	a = m.M
	if fC == b0 {
		goto aS
	}
	aq = Fn4477(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(aq+36)))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + 1
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b2 {
		G = F
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b3
	if b3 != 0 {
		G = F
		goto n
	}
	Fn2323(m, aq)
	a = m.M
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = G
	b6 = 0
aU:
	if b6 != 0 {
		goto aV
	}
	b7 = b0
aW:
	H = b7
aR:
	if aU != 0 {
		I = H
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		I = H
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		I = H
		goto k
	}
	Fn2323(m, j)
	a = m.M
	I = H
	goto k
aS:
	fD = Fn4469(m)
	a = m.M
	if fD != 0 {
		b6 = -1
		goto aU
	}
	b4 = 19619644
	b5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < b5 {
		G = b4
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = b5 + 1
	G = b4
	goto n
aV:
	b7 = -1
	goto aW
aL:
	if b == l1 {
		goto aX
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c4 == gn {
		goto aY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c4 != gp {
		goto aZ
	}
aY:
	c5 = 8
	gq = *(*int32)(unsafe.Add(a, uint32(b+c5)))
	gr = *(*int32)(unsafe.Add(a, uint32(l1+c5)))
	if gq != gr {
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b+58))))
	if gs&2 == 0 {
		goto L
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if c6 != 0 {
		goto a0
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l1
a2:
	x = 0
g:
	aC = x
w:
	if aC != 0 {
		goto h
	}
	dh = b + 58
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	gA = gz & 253
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(gA)
	a9 = 0
	Q = Fn2236(m, 19887320, l1, a9, a9)
	a = m.M
	if Q == a9 {
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	aD = Fn7315(m, l0, b, Q, gB)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto M
	}
	Fn2323(m, Q)
	a = m.M
M:
	if aD == 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dl
	if dl != 0 {
		goto N
	}
	Fn2323(m, aD)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l1+64))) = b
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if gC&4 != 0 {
		goto a3
	}
	d = 19619644
	goto a
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cq = 0
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(fO+88)))
	if cr == cq {
		cs = cq
		goto a4
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = fP
a4:
	fQ = Fn4470(m, cs, fN)
	a = m.M
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = fS + 88
	e = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = fR
	if fQ == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = e
	cu = l1 + 58
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	fU = fT & 254
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fU)
	cv = l1 + 52
	fV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fV != 0 {
		d = 19571624
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 1
	cw = l1 + 40
	as = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if as == cx {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto x
	}
	Fn2323(m, as)
	a = m.M
x:
	fW = Fn7313(m, l0, l1)
	a = m.M
	if fW == -1 {
		goto a6
	}
	cA = 19571608
a7:
	d = cA
	goto a
aN:
	fH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if fH != 0 {
		goto a8
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4467(m, fJ, 16997917)
	a = m.M
	n = fI
	goto l
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = t
	ar = t
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto m
	}
	Fn2323(m, ar)
	a = m.M
	goto m
a9:
	*(*int32)(unsafe.Add(a, uint32(t))) = ce + 1
	cf = l1 + 40
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = t
	if cg == 0 {
		goto m
	}
	ar = cg
	goto ba
aP:
	cj = 0
	goto aQ
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if fK != 0 {
		fL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		Fn4467(m, fL, 16890637)
		a = m.M
		n = 0
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ck + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = b
	fM = Fn7313(m, l0, l1)
	a = m.M
	if fM == -1 {
		goto bc
	}
	cl = 19619644
bd:
	n = cl
	goto l
bc:
	cl = 0
	goto bd
a5:
	at = Fn7314(m, l0, l1, e)
	a = m.M
	if at != 0 {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		d = r
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		d = r
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = r
	goto a
a6:
	cA = 0
	goto a7
be:
	cD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cE
	if cE != 0 {
		goto O
	}
	Fn2323(m, at)
	a = m.M
O:
	au = 0
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	if e == au {
		o = au
		goto d
	}
	if u == 0 {
		o = au
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(fX+84)))
	if cF&67108864 == 0 {
		goto bf
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	fY = Fn4006(m, aZ, 2)
	a = m.M
	if fY == aY {
		goto bg
	}
	av = aZ + 88
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cG
	f0 = *(*int32)(unsafe.Add(a, _consts[15]))
	J = Fn3310(m, 16900528)
	a = m.M
	if J == cG {
		goto y
	}
	Fn4458(m, aZ, f0, J)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto y
	}
	Fn2323(m, J)
	a = m.M
y:
	K = 0
	Fn4471(m, 16900479, K)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fZ
	if aw == K {
		o = K
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cJ {
		o = K
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK
	if cK != 0 {
		o = K
		goto d
	}
	Fn2323(m, aw)
	a = m.M
	ax = 0
z:
	if ax != 0 {
		goto bh
	}
	a1 = 0
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	if e == a1 {
		p = a1
		goto e
	}
	if v == 0 {
		p = a1
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(f9+84)))
	if cP&67108864 == 0 {
		goto bi
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = Fn4006(m, a3, 2)
	a = m.M
	if ga == a2 {
		goto bj
	}
	ay = a3 + 88
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	gc = *(*int32)(unsafe.Add(a, _consts[15]))
	N = Fn3310(m, 16900528)
	a = m.M
	if N == cQ {
		goto A
	}
	Fn4458(m, a3, gc, N)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto A
	}
	Fn2323(m, N)
	a = m.M
A:
	O = 0
	Fn4471(m, 16900479, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = gb
	if az == O {
		p = O
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		p = O
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		p = O
		goto e
	}
	Fn2323(m, az)
	a = m.M
	aA = 0
B:
	if aA == 0 {
		goto bk
	}
bh:
	gl = 0
	gm = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = gm + 88
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e
	if aB == gl {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto C
	}
	Fn2323(m, aB)
	a = m.M
C:
	d = au
	goto a
bk:
	a5 = 19619644
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		d = a5
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		d = a5
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = a5
	goto a
d:
	ax = o
	goto z
bf:
	cO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if f3&64 != 0 {
		goto bl
	}
	L = e
bm:
	f4 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+84)))
	if -1 < f5 {
		goto p
	}
	if -1 < cF {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if f6&1073741824 == 0 {
		goto p
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if f7&64 == 0 {
		goto p
	}
	f8 = Fn2866(m, L, u)
	a = m.M
	ax = f8
	goto z
bg:
	cL = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cL < 1 {
		o = aY
		goto d
	}
	a0 = u + 16
	cM = cL
bn:
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f2 = Fn4470(m, e, f1)
	a = m.M
	if f2 != 0 {
		goto bo
	}
	cN = cM + -1
	if cN == 0 {
		o = aY
		goto d
	}
	a0 = a0 + 4
	cM = cN
	goto bn
bo:
	ax = 1
	goto z
p:
	o = base.B2i32(L == u)
	goto d
bl:
	L = cO
	goto bm
e:
	aA = p
	goto B
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if gf&64 != 0 {
		goto bp
	}
	P = e
bq:
	gg = *(*int32)(unsafe.Add(a, uint32(P+4)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+84)))
	if -1 < gh {
		goto q
	}
	if -1 < cP {
		goto q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if gi&1073741824 == 0 {
		goto q
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if gj&64 == 0 {
		goto q
	}
	gk = Fn2866(m, P, v)
	a = m.M
	aA = gk
	goto B
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cV < 1 {
		p = a2
		goto e
	}
	a4 = v + 16
	cW = cV
br:
	gd = *(*int32)(unsafe.Add(a, uint32(a4)))
	ge = Fn4470(m, e, gd)
	a = m.M
	if ge != 0 {
		goto bs
	}
	cX = cW + -1
	if cX == 0 {
		p = a2
		goto e
	}
	a4 = a4 + 4
	cW = cX
	goto br
bs:
	aA = 1
	goto B
q:
	p = base.B2i32(P == v)
	goto e
bp:
	P = cY
	goto bq
P:
	Fn2323(m, b)
	a = m.M
	d = fd
	goto a
h:
	bD = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		d = bD
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		d = bD
		goto a
	}
	fd = bD
	goto P
b:
	if b == 0 {
		d = dF
		goto a
	}
	goto h
r:
	Fn2323(m, b)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d = ho
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bB = 0
	hl = *(*int32)(unsafe.Add(a, _consts[34]))
	e2 = 16
	e3 = c + e2
	hm = m.G0
	bC = hm - e2
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e3
	ai = Fn3324(m, 16961010, e3)
	a = m.M
	if ai == bB {
		ak = bB
		goto Q
	}
	aj = Fn903(m, hl, ai)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e5
	if e5 != 0 {
		goto R
	}
	Fn2323(m, ai)
	a = m.M
R:
	if aj == 0 {
		ak = bB
		goto Q
	}
	hn = Fn7316(m, l0, l1, aj)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto S
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto S
	}
	Fn2323(m, aj)
	a = m.M
S:
	if hn == -1 {
		goto bt
	}
	e8 = 19619644
bu:
	ak = e8
Q:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ak
	e9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e9 {
		d = ak
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	if fa != 0 {
		d = ak
		goto a
	}
	goto r
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bz = 0
	hi = *(*int32)(unsafe.Add(a, _consts[34]))
	hj = m.G0
	bA = hj - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = c
	af = Fn3324(m, 16962068, c)
	a = m.M
	if af == bz {
		ah = bz
		goto T
	}
	ag = Fn903(m, hi, af)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eW
	if eW != 0 {
		goto U
	}
	Fn2323(m, af)
	a = m.M
U:
	if ag == 0 {
		ah = bz
		goto T
	}
	hk = Fn7316(m, l0, l1, ag)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY
	if eY != 0 {
		goto V
	}
	Fn2323(m, ag)
	a = m.M
V:
	if hk == -1 {
		goto bv
	}
	eZ = 19619644
bw:
	ah = eZ
T:
	m.G0 = bA + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		d = ah
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 == 0 {
		fd = ah
		goto P
	}
	d = ah
	goto a
W:
	if w == 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto D
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto D
	}
	Fn2323(m, w)
	a = m.M
D:
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = Fn614(m, hc, b, 19600612)
	a = m.M
	if eD < 0 {
		goto b
	}
	hd = 0
	eE = *(*int32)(unsafe.Add(a, _consts[34]))
	if eD == hd {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b
	eF = c + 64
	bv = 0
	he = m.G0
	bw = he - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eF
	Z = Fn3324(m, 16960940, eF)
	a = m.M
	if Z == bv {
		ab = bv
		goto X
	}
	aa = Fn903(m, eE, Z)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto Y
	}
	Fn2323(m, Z)
	a = m.M
Y:
	if aa == 0 {
		ab = bv
		goto X
	}
	hf = Fn7316(m, l0, l1, aa)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eJ
	if eJ != 0 {
		goto Z
	}
	Fn2323(m, aa)
	a = m.M
Z:
	if hf == -1 {
		goto by
	}
	eK = 19619644
bz:
	ab = eK
X:
	m.G0 = bw + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eL {
		d = ab
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	if eM != 0 {
		d = ab
		goto a
	}
	goto r
bA:
	if 1073741823 < aG {
		goto aa
	}
	dY = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		goto aa
	}
	Fn2323(m, f)
	a = m.M
aa:
	if dG == 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aH == gX {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aH == aI {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if bg != 0 {
		goto bB
	}
	bh = aH
bC:
	if bh != aI {
		goto bD
	}
	bk = 1
ab:
	if bk != 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bl == aJ {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bm != 0 {
		goto bE
	}
	bn = bl
bF:
	if bn != aJ {
		goto bG
	}
	bq = 1
ac:
	if bq == 0 {
		goto bH
	}
s:
	d9 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if d9 != 0 {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l1
bK:
	A = 0
i:
	aK = A
E:
	if aK != 0 {
		goto b
	}
bH:
	g6 = Fn2355(m, b, 19704524, 19571624)
	a = m.M
	if g6 == -1 {
		goto b
	}
	bu = 0
	q = Fn2236(m, 19887320, l1, bu, bu)
	a = m.M
	if q == bu {
		goto b
	}
	X = Fn2349(m, b, 19706052)
	a = m.M
	if X != 0 {
		goto bL
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	be = 0
	gU = *(*int32)(unsafe.Add(a, _consts[34]))
	dQ = c + 32
	gV = m.G0
	bf = gV - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dQ
	U = Fn3324(m, 16849428, dQ)
	a = m.M
	if U == be {
		W = be
		goto ad
	}
	V = Fn903(m, gU, U)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto ae
	}
	Fn2323(m, U)
	a = m.M
ae:
	if V == 0 {
		W = be
		goto ad
	}
	gW = Fn7316(m, l0, l1, V)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	Fn2323(m, V)
	a = m.M
af:
	if gW == -1 {
		goto bM
	}
	dV = 19619644
bN:
	W = dV
ad:
	m.G0 = bf + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = W
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		d = W
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	if dX == 0 {
		goto r
	}
	d = W
	goto a
aZ:
	dv = 19619644
	if b != dv {
		goto bO
	}
	gF = m.G0
	h = gF - 16
	m.G0 = h
	dw = 4
	gG = *(*int32)(unsafe.Add(a, uint32(l1+dw)))
	gH = Fn2907(m, gG, 19886096)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(gH+12)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+dw)))
	k = Fn4588(m, gJ)
	a = m.M
	if k != 0 {
		goto bP
	}
	aE = -1
F:
	m.G0 = h + 16
	if aE != 0 {
		goto h
	}
	d = dv
	goto a
a0:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b+57))))
	if gt != 0 {
		gu = Fn2690(m, c6, l1)
		a = m.M
		aC = gu
		goto w
	}
	a6 = -1
	c8 = 0
	g = Fn2681(m, c8)
	a = m.M
	if g == c8 {
		x = a6
		goto g
	}
	gv = Fn2690(m, g, l1)
	a = m.M
	if gv == 0 {
		goto bQ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		x = a6
		goto g
	}
	da = -1
	db = c9 + da
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		x = da
		goto g
	}
	Fn2323(m, g)
	a = m.M
	aC = -1
	goto w
bQ:
	a7 = b + 48
	gw = *(*int32)(unsafe.Add(a, uint32(a7)))
	gx = Fn2690(m, g, gw)
	a = m.M
	if gx == 0 {
		goto bR
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		x = a6
		goto g
	}
	dd = -1
	de = dc + dd
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		x = dd
		goto g
	}
	Fn2323(m, g)
	a = m.M
	aC = -1
	goto w
bR:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = g
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto ag
	}
	Fn2323(m, a8)
	a = m.M
ag:
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(b+57))) = uint8(gy)
	goto a2
a3:
	y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dm + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	dn = 0
	R = Fn920(m, 19707960, c+104, -2147483646, dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto ah
	}
	Fn2323(m, y)
	a = m.M
ah:
	if R == 0 {
		d = dn
		goto a
	}
	dq = Fn2345(m, R)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto ai
	}
	Fn2323(m, R)
	a = m.M
ai:
	dt = 0
	if dq < dt {
		d = dt
		goto a
	}
	if dq == 0 {
		d = 19619644
		goto a
	}
	du = l1 + 58
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	gE = gD & 251
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(gE)
	d = 19619644
	goto a
bO:
	dF = 0
	gN = Fn2340(m, b, 19704524, c+100)
	a = m.M
	if gN < dF {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if w == 0 {
		goto W
	}
	if w == 19619644 {
		goto W
	}
	dG = Fn2345(m, w)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dI
	if dI != 0 {
		goto aj
	}
	Fn2323(m, bb)
	a = m.M
aj:
	if dG < 0 {
		goto b
	}
	gO = m.G0
	T = gO - 16
	m.G0 = T
	dJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dJ == gP {
		goto bT
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dJ != gQ {
		goto bU
	}
bT:
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dK {
		f = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dK + 1
	f = aF
f:
	m.G0 = T + 16
	if f == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	gT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == gT {
		goto bA
	}
	if 1073741823 < aG {
		goto o
	}
	dP = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
	goto o
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dx + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	Fn4583(m, k)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dz = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	if dz != 0 {
		goto bW
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	gK = Fn920(m, 19707864, h, -2147483645, dA)
	a = m.M
	S = gK
bX:
	if S != 0 {
		goto bY
	}
	z = -1
G:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		aE = z
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		aE = z
		goto F
	}
	Fn2323(m, k)
	a = m.M
	aE = z
	goto F
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	gL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	gM = Fn920(m, 19707864, h, -2147483646, gL)
	a = m.M
	S = gM
	goto bX
bY:
	ba = 0
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		z = ba
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		z = ba
		goto G
	}
	Fn2323(m, S)
	a = m.M
	z = ba
	goto G
bU:
	dL = 0
	gR = Fn2340(m, b, 19712900, T+12)
	a = m.M
	if gR < dL {
		f = dL
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dM == 0 {
		goto bZ
	}
	bc = Fn888(m, dM)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dN {
		f = bc
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dO
	if dO != 0 {
		f = bc
		goto f
	}
	Fn2323(m, bd)
	a = m.M
	f = bc
	goto f
bZ:
	gS = Fn2349(m, b, 19705384)
	a = m.M
	f = gS
	goto f
bM:
	dV = 0
	goto bN
H:
	bk = bj
	goto ab
bB:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if d1 < 1 {
		bj = d0
		goto H
	}
	bi = bg + 16
	d2 = d1
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gY == aI {
		goto b1
	}
	d3 = d2 + -1
	if d3 == 0 {
		bj = d0
		goto H
	}
	bi = bi + 4
	d2 = d3
	goto b0
b2:
	bj = base.B2i32(aI == 19638760)
	goto H
bD:
	dZ = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if dZ != 0 {
		bh = dZ
		goto bC
	}
	goto b2
b1:
	bk = 1
	goto ab
I:
	bq = bp
	goto ac
bE:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if d6 < 1 {
		bp = d5
		goto I
	}
	bo = bm + 16
	d7 = d6
b3:
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if gZ == aJ {
		goto b4
	}
	d8 = d7 + -1
	if d8 == 0 {
		bp = d5
		goto I
	}
	bo = bo + 4
	d7 = d8
	goto b3
b5:
	bp = base.B2i32(aJ == 19638760)
	goto I
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(bn+128)))
	if d4 != 0 {
		bn = d4
		goto bF
	}
	goto b5
b4:
	bq = 1
	goto ac
bI:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+57))))
	if g0 != 0 {
		g1 = Fn2690(m, d9, l1)
		a = m.M
		aK = g1
		goto E
	}
	br = -1
	eb = 0
	i = Fn2681(m, eb)
	a = m.M
	if i == eb {
		A = br
		goto i
	}
	g2 = Fn2690(m, i, l1)
	a = m.M
	if g2 == 0 {
		goto b6
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		A = br
		goto i
	}
	ed = -1
	ee = ec + ed
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		A = ed
		goto i
	}
	Fn2323(m, i)
	a = m.M
	aK = -1
	goto E
b6:
	bs = b + 48
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	g4 = Fn2690(m, i, g3)
	a = m.M
	if g4 == 0 {
		goto b7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		A = br
		goto i
	}
	eg = -1
	eh = ef + eg
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		A = eg
		goto i
	}
	Fn2323(m, i)
	a = m.M
	aK = -1
	goto E
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = i
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto ak
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ej
	if ej != 0 {
		goto ak
	}
	Fn2323(m, bt)
	a = m.M
ak:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+57))) = uint8(g5)
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
	g7 = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aL = Fn899(m, X, c+92, 1, g8)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto al
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto al
	}
	Fn2323(m, X)
	a = m.M
al:
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto am
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto am
	}
	Fn2323(m, q)
	a = m.M
am:
	if aL == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto an
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto an
	}
	Fn2323(m, aL)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l1+64))) = b
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if g9&4 == 0 {
		goto ao
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < es {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = es + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B
	et = 0
	Y = Fn920(m, 19707960, c+104, -2147483646, et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto ap
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto ap
	}
	Fn2323(m, B)
	a = m.M
ap:
	if Y == 0 {
		d = et
		goto a
	}
	ew = Fn2345(m, Y)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ex {
		goto aq
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey
	if ey != 0 {
		goto aq
	}
	Fn2323(m, Y)
	a = m.M
aq:
	ez = 0
	if ew < ez {
		d = ez
		goto a
	}
	if ew == 0 {
		goto ao
	}
	eA = l1 + 58
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	hb = ha & 251
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(hb)
ao:
	d = 19619644
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	eN = c + 48
	bx = 0
	hg = m.G0
	by = hg - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = eN
	ac = Fn3324(m, 16962198, eN)
	a = m.M
	if ac == bx {
		ae = bx
		goto ar
	}
	ad = Fn903(m, eE, ac)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eP
	if eP != 0 {
		goto as
	}
	Fn2323(m, ac)
	a = m.M
as:
	if ad == 0 {
		ae = bx
		goto ar
	}
	hh = Fn7316(m, l0, l1, ad)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eQ {
		goto at
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR
	if eR != 0 {
		goto at
	}
	Fn2323(m, ad)
	a = m.M
at:
	if hh == -1 {
		goto b9
	}
	eS = 19619644
ca:
	ae = eS
ar:
	m.G0 = by + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ae
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		d = ae
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	if eU == 0 {
		goto r
	}
	d = ae
	goto a
by:
	eK = 0
	goto bz
b9:
	eS = 0
	goto ca
bv:
	eZ = 0
	goto bw
bt:
	e8 = 0
	goto bu
}
func Fn8550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, dv, c, aP, bi, am, an, dw, dx, bj, J, bk, bl, bm, dy, bn int32
	var bo, bp, bq, br, aQ, bs, dz, bt, dA, b, bu, bv, aR, dB, h, ao int32
	var dC, dD, dE, K, bw, bx, by, dF, bz, bA, aS, dG, i, ap, dH, dI int32
	var dJ, L, bB, bC, dK, bD, bE, aT, dL, j, aq, dM, dN, dO, N, bF int32
	var bG, bH, dP, bI, bJ, aU, dQ, k, ar, dR, dS, dT, O, bK, bL, dU int32
	var bM, bN, aV, dV, l, as, dW, dX, dY, P, bO, bP, bQ, dZ, bR, bS int32
	var bT, aW, d0, n, at, d1, d2, d3, Q, bU, bV, d4, bW, bX, aX, d5 int32
	var o, au, d6, d7, d8, R, bY, bZ, b0, d9, b1, b2, aY, ea, p, av int32
	var eb, ec, ed, S, b3, b4, ee, b5, b6, aZ, ef, q, aw, eg, eh, ei int32
	var T, b7, b8, b9, ej, ca, cb, a0, ek, r, ax, el, em, en, U, cc int32
	var cd, eo, ce, cf, a1, ep, s, ay, eq, er, es, V, cg, ch, ci, et int32
	var cj, ck, a2, eu, t, az, ev, ew, ex, W, cl, cm, ey, cn, co, a3 int32
	var ez, u, aA, eA, eB, eC, X, cp, cq, cr, eD, cs, ct, a4, eE, v int32
	var aB, eF, eG, eH, Y, cu, cv, eI, cw, cx, a5, eJ, w, aC, eK, eL int32
	var eM, Z, cy, cz, cA, eN, cB, cC, a6, eO, x, aD, eP, eQ, eR, aa int32
	var cD, cE, eS, cF, cG, a7, eT, y, aE, eU, eV, eW, ab, cH, cI, cJ int32
	var eX, cK, cL, a8, eY, z, aF, eZ, e0, e1, ac, cM, cN, e2, cO, cP int32
	var a9, e3, A, aG, e4, e5, e6, ad, cQ, cR, cS, e7, cT, cU, ba, e8 int32
	var B, aH, e9, fa, fb, ae, cV, cW, fc, cX, cY, bb, fd, C, aI, fe int32
	var ff, fg, af, cZ, c0, c1, fh, c2, c3, bc, fi, D, aJ, fj, fk, fl int32
	var ag, c4, c5, fm, c6, c7, bd, fn, E, aK, fo, fp, fq, ah, c8, c9 int32
	var da, fr, db, dc, be, fs, F, aL, ft, fu, fv, ai, dd, de, fw, df int32
	var dg, bf, fx, G, aM, fy, fz, fA, aj, dh, di, dj, fB, dk, dl, bg int32
	var fC, H, aN, fD, fE, fF, ak, dm, dn, fG, do, dp, dq, bh, fH, I int32
	var aO, fI, fJ, fK, al, dr, ds, f, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, g, dt, du, gb, gc, gd, d int32
	_ = gd
	e = 0
	dv = m.G0
	c = dv - 448
	m.G0 = c
	aP = 27
	bi = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[9])))
	if an == bi {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[9]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10]))) = dx + -1
	Fn2386(m, an)
	a = m.M
	J = an
G:
	bk = Fn2580(m, aP, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bk
	if bk != 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto D
	}
	Fn2323(m, J)
	a = m.M
D:
	dy = Fn4493(m)
	a = m.M
	bn = dy
I:
	b = bn
J:
	if b == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 17003103
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 16973603
	bu = 16807334
	bv = c + 432
	aR = 0
	dB = m.G0
	h = dB - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bu
	ao = Fn5126(m, bu, aR)
	a = m.M
	if ao < aR {
		K = aR
		goto c
	}
	if ao != 0 {
		goto K
	}
	K = 19619644
c:
	m.G0 = h + 16
	if K != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		d = e
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
a:
	m.G0 = c + 448
	return d
H:
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aQ = J + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = aQ
	bs = J + -4
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | dz&3
	*(*int32)(unsafe.Add(a, uint32(J+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aP
	bt = bo + 3824
	dA = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dA + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = aQ
	b = J
	goto J
F:
	bj = Fn4588(m, 19608672)
	a = m.M
	if bj == 0 {
		bn = bi
		goto I
	}
	J = bj
	goto G
L:
	by = b + 12
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 17031053
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 16972758
	bz = 16807334
	bA = c + 416
	aS = 0
	dG = m.G0
	i = dG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bz
	ap = Fn5126(m, bz, aS)
	a = m.M
	if ap < aS {
		L = aS
		goto d
	}
	if ap != 0 {
		goto M
	}
	L = 19619644
d:
	m.G0 = i + 16
	if L != 0 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bB {
		d = e
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if bC != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
K:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dC
	if ao == 1 {
		dD = Fn5127(m, h+8, h+4)
		a = m.M
		K = dD
		goto c
	}
	dE = Fn5128(m, h+8, h+4, 0, ao)
	a = m.M
	K = dE
	goto c
N:
	dK = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(dK+4))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 16984757
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 16971845
	bD = 16807334
	bE = c + 400
	aT = 0
	dL = m.G0
	j = dL - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bD
	aq = Fn5126(m, bD, aT)
	a = m.M
	if aq < aT {
		N = aT
		goto e
	}
	if aq != 0 {
		goto O
	}
	N = 19619644
e:
	m.G0 = j + 16
	if N != 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		d = e
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	if bG != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
M:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dH
	if ap == 1 {
		dI = Fn5127(m, i+8, i+4)
		a = m.M
		L = dI
		goto d
	}
	dJ = Fn5128(m, i+8, i+4, 0, ap)
	a = m.M
	L = dJ
	goto d
P:
	bH = b + 12
	dP = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dP+8))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 16980149
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 16949101
	bI = 16807334
	bJ = c + 384
	aU = 0
	dQ = m.G0
	k = dQ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bI
	ar = Fn5126(m, bI, aU)
	a = m.M
	if ar < aU {
		O = aU
		goto f
	}
	if ar != 0 {
		goto Q
	}
	O = 19619644
f:
	m.G0 = k + 16
	if O != 0 {
		goto R
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bK {
		d = e
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
O:
	dM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dM
	if aq == 1 {
		dN = Fn5127(m, j+8, j+4)
		a = m.M
		N = dN
		goto e
	}
	dO = Fn5128(m, j+8, j+4, 0, aq)
	a = m.M
	N = dO
	goto e
R:
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dU+12))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 16975358
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 16944755
	bM = 16807334
	bN = c + 368
	aV = 0
	dV = m.G0
	l = dV - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bM
	as = Fn5126(m, bM, aV)
	a = m.M
	if as < aV {
		P = aV
		goto g
	}
	if as != 0 {
		goto S
	}
	P = 19619644
g:
	m.G0 = l + 16
	if P != 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bO {
		d = e
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	if bP != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dR
	if ar == 1 {
		dS = Fn5127(m, k+8, k+4)
		a = m.M
		O = dS
		goto f
	}
	dT = Fn5128(m, k+8, k+4, 0, ar)
	a = m.M
	O = dT
	goto f
T:
	bQ = b + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 16
	*(*int32)(unsafe.Add(a, uint32(dZ+bR))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 17003215
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 16944794
	bS = 16807334
	bT = c + 352
	aW = 0
	d0 = m.G0
	n = d0 - bR
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bS
	at = Fn5126(m, bS, aW)
	a = m.M
	if at < aW {
		Q = aW
		goto h
	}
	if at != 0 {
		goto U
	}
	Q = 19619644
h:
	m.G0 = n + 16
	if Q != 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		d = e
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
S:
	dW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dW
	if as == 1 {
		dX = Fn5127(m, l+8, l+4)
		a = m.M
		P = dX
		goto g
	}
	dY = Fn5128(m, l+8, l+4, 0, as)
	a = m.M
	P = dY
	goto g
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d4+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 17031056
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 16957865
	bW = 16807334
	bX = c + 336
	aX = 0
	d5 = m.G0
	o = d5 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bW
	au = Fn5126(m, bW, aX)
	a = m.M
	if au < aX {
		R = aX
		goto i
	}
	if au != 0 {
		goto W
	}
	R = 19619644
i:
	m.G0 = o + 16
	if R != 0 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		d = e
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
U:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d1
	if at == 1 {
		d2 = Fn5127(m, n+8, n+4)
		a = m.M
		Q = d2
		goto h
	}
	d3 = Fn5128(m, n+8, n+4, 0, at)
	a = m.M
	Q = d3
	goto h
X:
	b0 = b + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(d9+24))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 16777680
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 16957334
	b1 = 16807334
	b2 = c + 320
	aY = 0
	ea = m.G0
	p = ea - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b1
	av = Fn5126(m, b1, aY)
	a = m.M
	if av < aY {
		S = aY
		goto j
	}
	if av != 0 {
		goto Y
	}
	S = 19619644
j:
	m.G0 = p + 16
	if S != 0 {
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		d = e
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d6
	if au == 1 {
		d7 = Fn5127(m, o+8, o+4)
		a = m.M
		R = d7
		goto i
	}
	d8 = Fn5128(m, o+8, o+4, 0, au)
	a = m.M
	R = d8
	goto i
Z:
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ee+28))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 17003105
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 16957645
	b5 = 16807334
	b6 = c + 304
	aZ = 0
	ef = m.G0
	q = ef - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b5
	aw = Fn5126(m, b5, aZ)
	a = m.M
	if aw < aZ {
		T = aZ
		goto k
	}
	if aw != 0 {
		goto aa
	}
	T = 19619644
k:
	m.G0 = q + 16
	if T != 0 {
		goto ab
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b7 {
		d = e
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	if b8 != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
Y:
	eb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = eb
	if av == 1 {
		ec = Fn5127(m, p+8, p+4)
		a = m.M
		S = ec
		goto j
	}
	ed = Fn5128(m, p+8, p+4, 0, av)
	a = m.M
	S = ed
	goto j
ab:
	b9 = b + 12
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ej+32))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 16979947
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 16949073
	ca = 16807334
	cb = c + 288
	a0 = 0
	ek = m.G0
	r = ek - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ca
	ax = Fn5126(m, ca, a0)
	a = m.M
	if ax < a0 {
		U = a0
		goto l
	}
	if ax != 0 {
		goto ac
	}
	U = 19619644
l:
	m.G0 = r + 16
	if U != 0 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		d = e
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aa:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eg
	if aw == 1 {
		eh = Fn5127(m, q+8, q+4)
		a = m.M
		T = eh
		goto k
	}
	ei = Fn5128(m, q+8, q+4, 0, aw)
	a = m.M
	T = ei
	goto k
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(eo+36))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 17003085
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 16949763
	ce = 16807334
	cf = c + 272
	a1 = 0
	ep = m.G0
	s = ep - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ce
	ay = Fn5126(m, ce, a1)
	a = m.M
	if ay < a1 {
		V = a1
		goto m
	}
	if ay != 0 {
		goto ae
	}
	V = 19619644
m:
	m.G0 = s + 16
	if V != 0 {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cg {
		d = e
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	if ch != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ac:
	el = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = el
	if ax == 1 {
		em = Fn5127(m, r+8, r+4)
		a = m.M
		U = em
		goto l
	}
	en = Fn5128(m, r+8, r+4, 0, ax)
	a = m.M
	U = en
	goto l
af:
	ci = b + 12
	et = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(et+40))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 16984865
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 16971884
	cj = 16807334
	ck = c + 256
	a2 = 0
	eu = m.G0
	t = eu - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cj
	az = Fn5126(m, cj, a2)
	a = m.M
	if az < a2 {
		W = a2
		goto n
	}
	if az != 0 {
		goto ag
	}
	W = 19619644
n:
	m.G0 = t + 16
	if W != 0 {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		d = e
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	if cm != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = eq
	if ay == 1 {
		er = Fn5127(m, s+8, s+4)
		a = m.M
		V = er
		goto m
	}
	es = Fn5128(m, s+8, s+4, 0, ay)
	a = m.M
	V = es
	goto m
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ey+44))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 16943628
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 16957355
	cn = 16807334
	co = c + 240
	a3 = 0
	ez = m.G0
	u = ez - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cn
	aA = Fn5126(m, cn, a3)
	a = m.M
	if aA < a3 {
		X = a3
		goto o
	}
	if aA != 0 {
		goto ai
	}
	X = 19619644
o:
	m.G0 = u + 16
	if X != 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cp {
		d = e
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if cq != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ag:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ev
	if az == 1 {
		ew = Fn5127(m, t+8, t+4)
		a = m.M
		W = ew
		goto n
	}
	ex = Fn5128(m, t+8, t+4, 0, az)
	a = m.M
	W = ex
	goto n
aj:
	cr = b + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(eD+48))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 16980133
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 16973588
	cs = 16807334
	ct = c + 224
	a4 = 0
	eE = m.G0
	v = eE - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cs
	aB = Fn5126(m, cs, a4)
	a = m.M
	if aB < a4 {
		Y = a4
		goto p
	}
	if aB != 0 {
		goto ak
	}
	Y = 19619644
p:
	m.G0 = v + 16
	if Y != 0 {
		goto al
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cu {
		d = e
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	if cv != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ai:
	eA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = eA
	if aA == 1 {
		eB = Fn5127(m, u+8, u+4)
		a = m.M
		X = eB
		goto o
	}
	eC = Fn5128(m, u+8, u+4, 0, aA)
	a = m.M
	X = eC
	goto o
al:
	eI = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(eI+52))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 16980140
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 16972743
	cw = 16807334
	cx = c + 208
	a5 = 0
	eJ = m.G0
	w = eJ - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cw
	aC = Fn5126(m, cw, a5)
	a = m.M
	if aC < a5 {
		Z = a5
		goto q
	}
	if aC != 0 {
		goto am
	}
	Z = 19619644
q:
	m.G0 = w + 16
	if Z != 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cy {
		d = e
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	if cz != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ak:
	eF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = eF
	if aB == 1 {
		eG = Fn5127(m, v+8, v+4)
		a = m.M
		Y = eG
		goto p
	}
	eH = Fn5128(m, v+8, v+4, 0, aB)
	a = m.M
	Y = eH
	goto p
an:
	cA = b + 12
	eN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(eN+56))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 16980126
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 16971821
	cB = 16807334
	cC = c + 192
	a6 = 0
	eO = m.G0
	x = eO - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cB
	aD = Fn5126(m, cB, a6)
	a = m.M
	if aD < a6 {
		aa = a6
		goto r
	}
	if aD != 0 {
		goto ao
	}
	aa = 19619644
r:
	m.G0 = x + 16
	if aa != 0 {
		goto ap
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cD {
		d = e
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	if cE != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
am:
	eK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = eK
	if aC == 1 {
		eL = Fn5127(m, w+8, w+4)
		a = m.M
		Z = eL
		goto q
	}
	eM = Fn5128(m, w+8, w+4, 0, aC)
	a = m.M
	Z = eM
	goto q
ap:
	eS = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(eS+60))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 16980122
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 16949083
	cF = 16807334
	cG = c + 176
	a7 = 0
	eT = m.G0
	y = eT - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cF
	aE = Fn5126(m, cF, a7)
	a = m.M
	if aE < a7 {
		ab = a7
		goto s
	}
	if aE != 0 {
		goto aq
	}
	ab = 19619644
s:
	m.G0 = y + 16
	if ab != 0 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cH {
		d = e
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ao:
	eP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = eP
	if aD == 1 {
		eQ = Fn5127(m, x+8, x+4)
		a = m.M
		aa = eQ
		goto r
	}
	eR = Fn5128(m, x+8, x+4, 0, aD)
	a = m.M
	aa = eR
	goto r
ar:
	cJ = b + 12
	eX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(eX+64))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 16980112
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 16944728
	cK = 16807334
	cL = c + 160
	a8 = 0
	eY = m.G0
	z = eY - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cK
	aF = Fn5126(m, cK, a8)
	a = m.M
	if aF < a8 {
		ac = a8
		goto t
	}
	if aF != 0 {
		goto as
	}
	ac = 19619644
t:
	m.G0 = z + 16
	if ac != 0 {
		goto at
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		d = e
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aq:
	eU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eU
	if aE == 1 {
		eV = Fn5127(m, y+8, y+4)
		a = m.M
		ab = eV
		goto s
	}
	eW = Fn5128(m, y+8, y+4, 0, aE)
	a = m.M
	ab = eW
	goto s
at:
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(e2+68))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 16980137
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 16944774
	cO = 16807334
	cP = c + 144
	a9 = 0
	e3 = m.G0
	A = e3 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cO
	aG = Fn5126(m, cO, a9)
	a = m.M
	if aG < a9 {
		ad = a9
		goto u
	}
	if aG != 0 {
		goto au
	}
	ad = 19619644
u:
	m.G0 = A + 16
	if ad != 0 {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cQ {
		d = e
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	if cR != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
as:
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eZ
	if aF == 1 {
		e0 = Fn5127(m, z+8, z+4)
		a = m.M
		ac = e0
		goto t
	}
	e1 = Fn5128(m, z+8, z+4, 0, aF)
	a = m.M
	ac = e1
	goto t
av:
	cS = b + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(e7+72))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 16980143
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 16957844
	cT = 16807334
	cU = c + 128
	ba = 0
	e8 = m.G0
	B = e8 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cT
	aH = Fn5126(m, cT, ba)
	a = m.M
	if aH < ba {
		ae = ba
		goto v
	}
	if aH != 0 {
		goto aw
	}
	ae = 19619644
v:
	m.G0 = B + 16
	if ae != 0 {
		goto ax
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cV {
		d = e
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	if cW != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
au:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e4
	if aG == 1 {
		e5 = Fn5127(m, A+8, A+4)
		a = m.M
		ad = e5
		goto u
	}
	e6 = Fn5128(m, A+8, A+4, 0, aG)
	a = m.M
	ad = e6
	goto u
ax:
	fc = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(fc+76))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 16980072
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 16957320
	cX = 16807334
	cY = c + 112
	bb = 0
	fd = m.G0
	C = fd - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cX
	aI = Fn5126(m, cX, bb)
	a = m.M
	if aI < bb {
		af = bb
		goto w
	}
	if aI != 0 {
		goto ay
	}
	af = 19619644
w:
	m.G0 = C + 16
	if af != 0 {
		goto az
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cZ {
		d = e
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	if c0 != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e9
	if aH == 1 {
		fa = Fn5127(m, B+8, B+4)
		a = m.M
		ae = fa
		goto v
	}
	fb = Fn5128(m, B+8, B+4, 0, aH)
	a = m.M
	ae = fb
	goto v
az:
	c1 = b + 12
	fh = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fh+80))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16980136
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16957628
	c2 = 16807334
	c3 = c + 96
	bc = 0
	fi = m.G0
	D = fi - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c2
	aJ = Fn5126(m, c2, bc)
	a = m.M
	if aJ < bc {
		ag = bc
		goto x
	}
	if aJ != 0 {
		goto aA
	}
	ag = 19619644
x:
	m.G0 = D + 16
	if ag != 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		d = e
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	if c5 != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
ay:
	fe = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fe
	if aI == 1 {
		ff = Fn5127(m, C+8, C+4)
		a = m.M
		af = ff
		goto w
	}
	fg = Fn5128(m, C+8, C+4, 0, aI)
	a = m.M
	af = fg
	goto w
aB:
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fm+84))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 16980115
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16949055
	c6 = 16807334
	c7 = c + 80
	bd = 0
	fn = m.G0
	E = fn - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c6
	aK = Fn5126(m, c6, bd)
	a = m.M
	if aK < bd {
		ah = bd
		goto y
	}
	if aK != 0 {
		goto aC
	}
	ah = 19619644
y:
	m.G0 = E + 16
	if ah != 0 {
		goto aD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		d = e
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	if c9 != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aA:
	fj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fj
	if aJ == 1 {
		fk = Fn5127(m, D+8, D+4)
		a = m.M
		ag = fk
		goto x
	}
	fl = Fn5128(m, D+8, D+4, 0, aJ)
	a = m.M
	ag = fl
	goto x
aD:
	da = b + 12
	fr = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(fr+88))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16980130
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16949743
	db = 16807334
	dc = c + 64
	be = 0
	fs = m.G0
	F = fs - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = db
	aL = Fn5126(m, db, be)
	a = m.M
	if aL < be {
		ai = be
		goto z
	}
	if aL != 0 {
		goto aE
	}
	ai = 19619644
z:
	m.G0 = F + 16
	if ai != 0 {
		goto aF
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dd {
		d = e
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	if de != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aC:
	fo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fo
	if aK == 1 {
		fp = Fn5127(m, E+8, E+4)
		a = m.M
		ah = fp
		goto y
	}
	fq = Fn5128(m, E+8, E+4, 0, aK)
	a = m.M
	ah = fq
	goto y
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(fw+92))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16980127
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16971861
	df = 16807334
	dg = c + 48
	bf = 0
	fx = m.G0
	G = fx - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = df
	aM = Fn5126(m, df, bf)
	a = m.M
	if aM < bf {
		aj = bf
		goto A
	}
	if aM != 0 {
		goto aG
	}
	aj = 19619644
A:
	m.G0 = G + 16
	if aj != 0 {
		goto aH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		d = e
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aE:
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ft
	if aL == 1 {
		fu = Fn5127(m, F+8, F+4)
		a = m.M
		ai = fu
		goto z
	}
	fv = Fn5128(m, F+8, F+4, 0, aL)
	a = m.M
	ai = fv
	goto z
aH:
	dj = b + 12
	fB = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(fB+96))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16980109
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16957340
	dk = 16807334
	dl = c + 32
	bg = 0
	fC = m.G0
	H = fC - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dk
	aN = Fn5126(m, dk, bg)
	a = m.M
	if aN < bg {
		ak = bg
		goto B
	}
	if aN != 0 {
		goto aI
	}
	ak = 19619644
B:
	m.G0 = H + 16
	if ak != 0 {
		goto aJ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dm {
		d = e
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	if dn != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aG:
	fy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fy
	if aM == 1 {
		fz = Fn5127(m, G+8, G+4)
		a = m.M
		aj = fz
		goto A
	}
	fA = Fn5128(m, G+8, G+4, 0, aM)
	a = m.M
	aj = fA
	goto A
aJ:
	fG = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(fG+100))) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16943884
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16958006
	do = 16807334
	dp = 16
	dq = c + dp
	bh = 0
	fH = m.G0
	I = fH - dp
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = do
	aO = Fn5126(m, do, bh)
	a = m.M
	if aO < bh {
		al = bh
		goto C
	}
	if aO != 0 {
		goto aK
	}
	al = 19619644
C:
	m.G0 = I + 16
	if al != 0 {
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dr {
		d = e
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	if ds != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fD
	if aN == 1 {
		fE = Fn5127(m, H+8, H+4)
		a = m.M
		ak = fE
		goto B
	}
	fF = Fn5128(m, H+8, H+4, 0, aN)
	a = m.M
	ak = fF
	goto B
aL:
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(f+104))) = al
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if fL != 0 {
		goto aM
	}
	g = 0
b:
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = du
	if du != 0 {
		goto E
	}
	Fn2323(m, b)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[3]))
	gd = Fn4454(m, gc, 16935026, c)
	a = m.M
	d = gb
	goto a
aK:
	fI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fI
	if aO == 1 {
		fJ = Fn5127(m, I+8, I+4)
		a = m.M
		al = fJ
		goto C
	}
	fK = Fn5128(m, I+8, I+4, 0, aO)
	a = m.M
	al = fK
	goto C
aM:
	fM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if fM == 0 {
		g = 1
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if fN == 0 {
		g = 2
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if fO == 0 {
		g = 3
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if fP == 0 {
		g = 4
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if fQ == 0 {
		g = 5
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if fR == 0 {
		g = 6
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if fS == 0 {
		g = 7
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if fT == 0 {
		g = 8
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if fU == 0 {
		g = 9
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if fV == 0 {
		g = 10
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if fW == 0 {
		g = 11
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if fX == 0 {
		g = 12
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if fY == 0 {
		g = 13
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if fZ == 0 {
		g = 14
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	if f0 == 0 {
		g = 15
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f+64)))
	if f1 == 0 {
		g = 16
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if f2 == 0 {
		g = 17
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if f3 == 0 {
		g = 18
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f+76)))
	if f4 == 0 {
		g = 19
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if f5 == 0 {
		g = 20
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if f6 == 0 {
		g = 21
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if f7 == 0 {
		g = 22
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f+92)))
	if f8 == 0 {
		g = 23
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if f9 == 0 {
		g = 24
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f+100)))
	if ga != 0 {
		d = b
		goto a
	}
	g = 25
	goto b
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1402
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	aO = *(*int32)(unsafe.Add(a, _consts[85]))
	aP = m.G0
	W = 16
	w = aP - W
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	aQ = Fn9572(m, aO, 17033876, b)
	a = m.M
	m.G0 = w + W
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1372
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16938287
	U = b + 192
	aM = m.G0
	V = 16
	v = aM - V
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aN = Fn9572(m, 19926312, 17033876, U)
	a = m.M
	m.G0 = v + V
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1173
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938287
	h = 16
	y = b + h
	Z = m.G0
	i = Z - h
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	aa = Fn9572(m, 19926312, 17033876, y)
	a = m.M
	m.G0 = i + h
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1189
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16938287
	z = b + 32
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	ae = Fn9572(m, 19926312, 17033876, z)
	a = m.M
	m.G0 = k + A
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1205
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16938287
	B = b + 48
	ag = m.G0
	C = 16
	l = ag - C
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	ah = Fn9572(m, 19926312, 17033876, B)
	a = m.M
	m.G0 = l + C
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1221
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16938287
	D = b + 64
	aj = m.G0
	E = 16
	n = aj - E
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	ak = Fn9572(m, 19926312, 17033876, D)
	a = m.M
	m.G0 = n + E
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1237
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16938287
	F = b + 80
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	an = Fn9572(m, 19926312, 17033876, F)
	a = m.M
	m.G0 = o + G
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1253
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16938287
	H = b + 96
	ap = m.G0
	I = 16
	p = ap - I
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	aq = Fn9572(m, 19926312, 17033876, H)
	a = m.M
	m.G0 = p + I
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1269
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16938287
	J = b + 112
	at = m.G0
	K = 16
	q = at - K
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	au = Fn9572(m, 19926312, 17033876, J)
	a = m.M
	m.G0 = q + K
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1285
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16938287
	L = b + 128
	ax = m.G0
	N = 16
	r = ax - N
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	ay = Fn9572(m, 19926312, 17033876, L)
	a = m.M
	m.G0 = r + N
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 1301
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16938287
	O = b + 144
	aB = m.G0
	P = 16
	s = aB - P
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	aC = Fn9572(m, 19926312, 17033876, O)
	a = m.M
	m.G0 = s + P
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1317
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16938287
	Q = b + 160
	aF = m.G0
	R = 16
	t = aF - R
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	aG = Fn9572(m, 19926312, 17033876, Q)
	a = m.M
	m.G0 = t + R
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1333
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16938287
	S = b + 176
	aI = m.G0
	T = 16
	u = aI - T
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	aJ = Fn9572(m, 19926312, 17033876, S)
	a = m.M
	m.G0 = u + T
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var fP, c, j, bI, fQ, bJ, bK, fR, Y, fS, bL, fT, bM, fU, bN, bO int32
	var bP, ax, h, bQ, fV, bR, fW, e, bS, L, bT, ay, az, bU, fX, bV int32
	var fY, fZ, f0, aA, bW, bX, bY, bZ, f1, f2, f3, aB, aC, b0, f4, aD int32
	var f5, b1, f6, b2, aE, k, s, b3, w, f7, f8, l, b4, Z, b5, aF int32
	var b6, f9, aG, ga, gb, gc, b7, b8, t, x, aa, aH, ab, b9, aI, N int32
	var ac, ad, gd, aJ, aK, ge, gf, n, gg, ca, gh, cb, gi, gj, gk, cc int32
	var cd, ae, gl, aL, gm, aM, gn, ce, cf, gp, cg, gq, gr, aN, gs, ch int32
	var gt, gu, ci, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, cj, gF, gG int32
	var gH, aO, ck, cl, cm, gI, cn, gJ, gK, gL, co, gM, cp, aP, aQ, cq int32
	var y, z, aR, cr, cs, ct, gN, aS, aT, gO, cu, aU, A, cv, aV, B int32
	var gP, aW, af, gQ, aX, gR, cw, cx, cy, gS, gT, cz, gU, cA, cB, cC int32
	var gV, gW, gX, O, P, cD, C, Q, ag, o, aY, ah, cE, cF, cG, cH int32
	var cI, cJ, aZ, cK, gY, cL, p, cM, cN, a0, cO, cP, cQ, a1, g, cR int32
	var i, cS, a2, R, ai, cT, D, cU, cV, cW, a3, cX, aj, a4, cY, cZ int32
	var a5, a6, gZ, ak, c0, a7, a8, c1, c2, al, c3, g0, c4, S, c5, a9 int32
	var g1, g2, c6, g3, E, c7, g4, ba, c8, u, c9, da, db, dc, T, am int32
	var dd, an, de, g5, df, dg, bb, bc, g6, bd, g7, F, g8, be, dh, v int32
	var di, dj, dk, dl, U, ao, dm, ap, dn, g9, do, dp, bf, bg, ha, hb int32
	var V, dq, bh, hc, hd, dr, he, hf, ds, dt, du, dv, dw, bi, aq, bj int32
	var dx, hg, bk, bl, bm, hh, dy, bn, dz, dA, hi, dB, bo, bp, bq, dC int32
	var dD, hj, ar, hk, br, dE, dF, bs, dG, hl, dH, hm, hn, ho, hp, dI int32
	var hq, W, dJ, bt, hr, hs, dK, ht, hu, dL, dM, hv, bu, dN, hw, dO int32
	var bv, G, dP, bw, hx, hy, dQ, dR, bx, hz, hA, hB, dS, by, hC, dT int32
	var dU, hD, bz, dV, hE, dW, hF, d, as, bA, bB, hG, dX, hH, hI, q int32
	var bC, dY, hJ, dZ, hK, d0, at, bD, au, d1, bE, hL, hM, d2, X, d3 int32
	var d4, hN, d5, d6, bF, d7, hO, d8, hP, d9, ea, eb, ec, hQ, hR, hS int32
	var hT, b int32
	var ed, ee, hU, hV, hW, ef, eg, eh, hX, ei, ej, ek, el, em, av, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, hY, hZ, h0, eA int64
	var eB, eC, h1, eD, eE, eF, eG, eH, aw, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, h2, r, h3, eV, h4, eW, h5, eX, h6, eY int64
	var h7, eZ, h8, e0, h9, bG, ia, ib, e1, e2, ic, e3, e4, H, e5, e6 int64
	var f, I, e7, J, e8, e9, fa, K, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, bH, fK, fL, fM, fN int64
	var fO int64
	_ = gb
	fP = m.G0
	c = fP - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	bI = j + 20
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = Fn8879(m, l0, bI, fQ, 0)
	a = m.M
	if bJ != 0 {
		k = bJ
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	fR = Fn9540(m, bK)
	a = m.M
	Y = fR + 1
J:
	fS = *(*int32)(unsafe.Add(a, uint32(j+88)))
	bL = *(*int32)(unsafe.Add(a, uint32(j+92)))
	if uint32(Y) <= uint32(fS-bL) {
		goto K
	}
	fT = Fn8878(m, j+80)
	a = m.M
	if fT != 0 {
		goto J
	}
	b = 1
a:
	m.G0 = c + 64
	return b
d:
	s = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+408)))
	if b3 < 0 {
		b = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	f8 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	l = m.T0[f8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, b3, f7)
	a = m.M
	if uint32(w^-1) < uint32(l) {
		b = s
		goto a
	}
	b4 = l + w
	Z = *(*int32)(unsafe.Add(a, uint32(l0+408)))
	if uint32(b4) <= uint32(Z) {
		goto h
	}
	if 4294967279 < uint32(w) {
		b = s
		goto a
	}
	if uint32(-17-w) < uint32(l) {
		b = s
		goto a
	}
	b5 = l0 + 408
	aF = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(b5))) = aF
	if uint32(aF) < 268435456 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = Z
	b = s
	goto a
K:
	if Y == 0 {
		goto M
	}
	base.MemoryCopy(m, bL, bK, Y)
M:
	bM = j + 92
	fU = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fU + Y
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = j + 96
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	ax = 1
	if bP == 0 {
		b = ax
		goto a
	}
	h = Fn8879(m, l0, bI, bP, 44)
	a = m.M
	if h == 0 {
		b = ax
		goto a
	}
	bQ = h + 40
	fV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if fV != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(h+32))) = 0
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h+28))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l0
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bR
N:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if fW == 0 {
		k = h
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	L = 0
O:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+L))))
	if bT == 0 {
		goto i
	}
	if bT != 58 {
		goto P
	}
	if L == 0 {
		goto j
	}
	ay = e + 92
	az = bS
	bU = L
Q:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	fY = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if bV != fY {
		aA = bV
		goto k
	}
	fZ = Fn8878(m, e+80)
	a = m.M
	if fZ != 0 {
		goto R
	}
	aE = 0
l:
	if aE == 0 {
		b = ax
		goto a
	}
	k = h
	goto d
P:
	L = L + 1
	goto O
m:
	aE = b2
	goto l
i:
	b2 = 1
	goto m
j:
	bY = e + 92
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f1 = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if bZ != f1 {
		aB = bZ
		goto n
	}
	f2 = Fn8878(m, e+80)
	a = m.M
	if f2 != 0 {
		goto S
	}
	aE = 0
	goto l
k:
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + bW
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fX)
	bX = bU + -1
	if bX != 0 {
		az = az + bW
		bU = bX
		goto Q
	}
	goto j
R:
	f0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = f0
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(bY))) = aB + 1
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	b0 = e + 96
	f4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aD = Fn8879(m, l0, e+60, f4, 8)
	a = m.M
	if aD == aC {
		b2 = aC
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if f5 != b1 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(e+92)))
	*(*int32)(unsafe.Add(a, uint32(e+96))) = f6
U:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aD
	goto i
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(e+92)))
	aB = f3
	goto n
T:
	*(*int32)(unsafe.Add(a, uint32(e+92))) = b1
	goto U
b:
	*(*int32)(unsafe.Add(a, uint32(t+ae<<2))) = 0
	b = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+412))) = y
	cr = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if cr != 0 {
		goto V
	}
	aU = -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0+416))) = aU
q:
	if w == 0 {
		C = y
		Q = aR
		goto W
	}
	A = y
	cv = w
	aV = 0
	B = aR
X:
	gP = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aW = gP + aV
	af = *(*int32)(unsafe.Add(a, uint32(aW)))
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = gQ + -1
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gR != 0 {
		O = A
		P = B
		goto e
	}
	cw = aW + 8
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx == 0 {
		O = A
		P = B
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if cy == 0 {
		goto Y
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(af+9))))
	if gS != 0 {
		goto Z
	}
	gT = 2
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(gT)
	cA = B + 1
aa:
	cB = 2
	cC = z + A<<(uint(cB)%32)
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = gX
	O = A + cB
	P = cA
e:
	cD = cv + -1
	if cD != 0 {
		A = O
		cv = cD
		aV = aV + 12
		B = P
		goto X
	}
	C = O
	Q = P
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(z+C<<2))) = ag
	if Q == ag {
		G = ag
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+432))))
	if 31 < uint32(o) {
		b = 1
		goto a
	}
	if o == 0 {
		goto ab
	}
	if Q>>(uint(o+-1)%32) == 0 {
		goto ac
	}
ab:
	aY = o
ad:
	ah = aY + 1
	if Q>>(uint(aY&255)%32) != 0 {
		aY = ah
		goto ad
	}
	cE = l0 + 432
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(ah)
	cF = ah & 255
	if 2 < uint32(cF) {
		goto ae
	}
	cG = 3
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(cG)
	aZ = cG
af:
	cK = l0 + 424
	gY = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = Fn8965(m, l0, gY, int32(12)<<(uint(aZ)%32), 4361)
	a = m.M
	if cL != 0 {
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+432))) = uint8(o)
	b = 1
	goto a
r:
	x = l0 + 468
	aa = l0 + 456
	aH = l0 + 420
	ab = l0 + 472
	b9 = l0 + 464
	aI = 0
	N = aI
	ac = aI
	ad = aI
ah:
	gd = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = ad << 4
	aK = *(*int32)(unsafe.Add(a, uint32(gd+aJ)))
	ge = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	gf = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, l1, aK)
	a = m.M
	n = Fn8959(m, l0, l1, aK, aK+gf)
	a = m.M
	if n != 0 {
		goto ai
	}
	b = 1
	goto a
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	if l != 0 {
		t = b7
		goto r
	}
	b8 = 0
	y = b8
	z = b7
	aR = b8
	goto o
L:
	b6 = l0 + 420
	f9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aG = Fn8965(m, l0, f9, aF<<4, 4193)
	a = m.M
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+408))) = Z
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = aG
	if uint32(l) <= uint32(Z) {
		goto h
	}
	if l < 0 {
		b = s
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gb = m.T0[ga].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l, aG)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	t = gc
	goto r
aj:
	y = aP
	z = t
	aR = aQ
	goto o
ai:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = gg + -1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if gh == 0 {
		goto ak
	}
	cb = 8
	gi = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != gi {
		b = cb
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+ad<<4)))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = gk
	b = cb
	goto a
ak:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(t+N<<2))) = cd
	ae = N + cc
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	aL = gl + aJ
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+12))))
	if gm != 0 {
		goto al
	}
	aM = 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if gn != aM {
		aN = aM
		goto s
	}
	ce = 0
	cf = Fn8879(m, l0, k+24, cd, ce)
	a = m.M
	if cf == ce {
		aN = aM
		goto s
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cg = 4
	gq = *(*int32)(unsafe.Add(a, uint32(cf+cg)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gp+gq*12+cg))))
	aN = gr
s:
	gs = *(*int32)(unsafe.Add(a, uint32(aH)))
	ch = gs + aJ
	gt = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	gu = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	ci = Fn8961(m, l0, l1, aN&255, gt, gu, aa, l5)
	a = m.M
	if ci != 0 {
		b = ci
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(t+ae<<2))) = gv
am:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = gI
	cn = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cn == 0 {
		co = ac
		goto an
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if gJ != 0 {
		goto ao
	}
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	gL = 2
	*(*uint8)(unsafe.Add(a, uint32(gK+-1))) = uint8(gL)
	co = ac + 1
an:
	aP = N + 2
	aQ = co
ap:
	cq = ad + 1
	if cq != l {
		N = aP
		ac = aQ
		ad = cq
		goto ah
	}
	goto aj
al:
	gw = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	gx = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(x)))
	if gy != 0 {
		goto t
	}
	gz = Fn8878(m, aa)
	a = m.M
	if gz == 0 {
		goto b
	}
t:
	gA = *(*int32)(unsafe.Add(a, uint32(b9)))
	gB = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	gC = m.T0[gB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, c+8, gw, x, gA)
	a = m.M
	if uint32(gC) < 2 {
		goto aq
	}
	gD = Fn8878(m, aa)
	a = m.M
	if gD != 0 {
		goto t
	}
	goto b
aq:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gE == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	gF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if cj != gF {
		aO = cj
		goto ar
	}
	gG = Fn8878(m, aa)
	a = m.M
	if gG == 0 {
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = gH
ar:
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + ck
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(t+ae<<2))) = cm
	if cm == cl {
		b = ck
		goto a
	}
	goto am
ao:
	gM = *(*int32)(unsafe.Add(a, uint32(t+ae<<2)))
	cp = Fn8884(m, l0, cn, n, gM, l4)
	a = m.M
	if cp != 0 {
		b = cp
		goto a
	}
	aP = N
	aQ = ac
	goto ap
V:
	cs = -1
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(ct+cs))))
	if gN == 0 {
		aU = cs
		goto p
	}
	if y < 1 {
		goto q
	}
	aS = z
	aT = 0
as:
	gO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gO == ct {
		aU = aT
		goto p
	}
	cu = aT + 2
	if cu < y {
		aS = aS + 8
		aT = cu
		goto as
	}
	goto q
Y:
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(gU)
	cA = B
	goto aa
Z:
	cz = Fn8884(m, l0, cy, af, cx, l4)
	a = m.M
	if cz == 0 {
		O = A
		P = B
		goto e
	}
	b = cz
	goto a
c:
	if C <= G {
		goto at
	}
	dP = G
	bw = z + G<<2
au:
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(hx+-1))) = uint8(hy)
	dQ = dP + 2
	if dQ < C {
		dP = dQ
		bw = bw + 8
		goto au
	}
at:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dR == 0 {
		goto av
	}
	bx = dR
aw:
	hz = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(hA+-1))) = uint8(hB)
	dS = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	if dS != 0 {
		bx = dS
		goto aw
	}
av:
	by = 0
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if hC == by {
		b = by
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if dT == 0 {
		goto ax
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	if dU != 0 {
		goto ay
	}
	b = 27
	goto a
f:
	ai = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0+428))) = ai
	if C < 1 {
		G = ag
		goto c
	}
	cT = 0
	D = l0 + 456
	cU = 40
	cV = R + -1
	cW = l0 + 424
	a3 = l0 + 472
	cX = l0 + 468
	aj = cT
	a4 = Q
az:
	cY = 2
	cZ = z + aj<<(uint(cY)%32)
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a6 = a5 + -1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gZ != cY {
		goto aA
	}
	ak = l0
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+516)))
	if c0 != 0 {
		ak = c0
		goto aB
	}
	ed = *(*int64)(unsafe.Add(a, uint32(ak+536)))
	ee = *(*int64)(unsafe.Add(a, uint32(ak+544)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + cU
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ee ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ed ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ee ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ed ^ 8317987319222330741
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	a8 = 1
	c1 = Fn8879(m, l0, j+cU, a5, a7)
	a = m.M
	if c1 == a7 {
		b = a8
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	if c2 == 0 {
		b = a8
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	if al != 0 {
		goto aC
	}
	b = 27
	goto a
u:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+424)))
	cN = p & 7
	if cN == 0 {
		a1 = p
		goto aD
	}
	a0 = p*12 + cM + -12
	cO = cN
aE:
	cP = -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP
	cQ = cO + cP
	if cQ != 0 {
		a0 = a0 + -12
		cO = cQ
		goto aE
	}
	a1 = p & -8
aD:
	if uint32(p) < 8 {
		a2 = -1
		R = p
		goto f
	}
	g = a1*12 + cM + -96
	cR = a1
aF:
	i = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g+72))) = i
	*(*int32)(unsafe.Add(a, uint32(g+84))) = i
	*(*int32)(unsafe.Add(a, uint32(g+60))) = i
	*(*int32)(unsafe.Add(a, uint32(g+48))) = i
	*(*int32)(unsafe.Add(a, uint32(g+36))) = i
	*(*int32)(unsafe.Add(a, uint32(g+24))) = i
	*(*int32)(unsafe.Add(a, uint32(g+12))) = i
	cS = cR + -8
	if cS != 0 {
		g = g + -96
		cR = cS
		goto aF
	}
	a2 = i
	R = p
	goto f
ac:
	cI = int32(1) << (uint(o) % 32)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+428)))
	if cJ != 0 {
		a2 = cJ
		R = cI
		goto f
	}
	p = cI
	goto u
ae:
	if !(uint32(cF) < 32) {
		*(*uint8)(unsafe.Add(a, uint32(l0+432))) = uint8(o)
		b = 1
		goto a
	}
	cH = ah & 255
	if uint32(cH) < 29 {
		aZ = cH
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+432))) = uint8(o)
	b = 1
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	p = int32(1) << (uint(aZ) % 32)
	goto u
aG:
	G = bv
	goto c
v:
	bv = aj + 2
	if bv < C {
		aj = bv
		a4 = dO
		goto az
	}
	goto aG
aA:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(hw)
	dO = a4
	goto v
aC:
	c3 = al + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = al + 20
	S = *(*int32)(unsafe.Add(a, uint32(c4)))
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	g1 = base.B2i32(uint32(S) <= uint32(c5-a9))
	if uint32(S) <= uint32(c5-a9) {
		goto aI
	}
	g2 = Fn8878(m, D)
	a = m.M
	if g2 != 0 {
		goto aH
	}
aJ:
	if g1 == 0 {
		b = a8
		goto a
	}
	E = c + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ba = c7 + g4
	c8 = c + 40
	u = c + 48
	c9 = c + 56
	da = c + 16
	db = c + 32
	dc = c + 24
	T = c7
aK:
	if uint32(ba) <= uint32(T) {
		bb = T
		bc = 0
		goto w
	}
	am = T
	dd = ba - T
aL:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	de = base.B2i32(uint32(u) <= uint32(an))
	if uint32(u) <= uint32(an) {
		bb = am
		bc = de
		goto w
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	df = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = an + df
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(g5)
	dg = dd + -1
	if dg != 0 {
		am = am + df
		dd = dg
		goto aL
	}
	bb = ba
	bc = de
w:
	g6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(g6) < uint32(u) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	hU = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(c9))) = hU + 8
	hV = *(*int64)(unsafe.Add(a, uint32(dc)))
	hW = *(*int64)(unsafe.Add(a, uint32(db)))
	ef = *(*int64)(unsafe.Add(a, uint32(c8)))
	eg = hW ^ ef
	eh = hV + eg
	hX = *(*int64)(unsafe.Add(a, uint32(E)))
	ei = *(*int64)(unsafe.Add(a, uint32(da)))
	ej = hX + ei
	ek = 13
	el = ej ^ base.I64_rotl(ei, ek)
	em = eh + el
	av = 32
	en = 16
	eo = eh ^ base.I64_rotl(eg, en)
	ep = 21
	eq = eo + base.I64_rotl(ej, av)
	er = base.I64_rotl(eo, ep) ^ eq
	es = base.I64_rotl(em, av) + er
	et = 17
	eu = em ^ base.I64_rotl(el, et)
	ev = eq + eu
	ew = ev ^ base.I64_rotl(eu, ek)
	ex = es + ew
	*(*int64)(unsafe.Add(a, uint32(da))) = ex ^ base.I64_rotl(ew, et)
	*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_rotl(ex, av)
	ey = es ^ base.I64_rotl(er, en)
	ez = ey + base.I64_rotl(ev, av)
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_rotl(ey, ep) ^ ez
	*(*int64)(unsafe.Add(a, uint32(E))) = ez ^ ef
	if bc != 0 {
		T = bb
		goto aK
	}
aM:
	bd = a5
aN:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	F = bd + 1
	if g7 != 58 {
		bd = F
		goto aN
	}
	g8 = Fn9540(m, F)
	a = m.M
	be = F + g8
	dh = c + 40
	v = c + 48
	di = c + 56
	dj = c + 16
	dk = c + 32
	dl = c + 24
	U = F
aO:
	if uint32(be) <= uint32(U) {
		bf = U
		bg = 0
		goto x
	}
	ao = U
	dm = be - U
aP:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	dn = base.B2i32(uint32(v) <= uint32(ap))
	if uint32(v) <= uint32(ap) {
		bf = ao
		bg = dn
		goto x
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + do
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(g9)
	dp = dm + -1
	if dp != 0 {
		ao = ao + do
		dm = dp
		goto aP
	}
	bf = be
	bg = dn
x:
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ha) < uint32(v) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	hY = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(di))) = hY + 8
	hZ = *(*int64)(unsafe.Add(a, uint32(dl)))
	h0 = *(*int64)(unsafe.Add(a, uint32(dk)))
	eA = *(*int64)(unsafe.Add(a, uint32(dh)))
	eB = h0 ^ eA
	eC = hZ + eB
	h1 = *(*int64)(unsafe.Add(a, uint32(E)))
	eD = *(*int64)(unsafe.Add(a, uint32(dj)))
	eE = h1 + eD
	eF = 13
	eG = eE ^ base.I64_rotl(eD, eF)
	eH = eC + eG
	aw = 32
	eI = 16
	eJ = eC ^ base.I64_rotl(eB, eI)
	eK = 21
	eL = eJ + base.I64_rotl(eE, aw)
	eM = base.I64_rotl(eJ, eK) ^ eL
	eN = base.I64_rotl(eH, aw) + eM
	eO = 17
	eP = eH ^ base.I64_rotl(eG, eO)
	eQ = eL + eP
	eR = eQ ^ base.I64_rotl(eP, eF)
	eS = eN + eR
	*(*int64)(unsafe.Add(a, uint32(dj))) = eS ^ base.I64_rotl(eR, eO)
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_rotl(eS, aw)
	eT = eN ^ base.I64_rotl(eM, eI)
	eU = eT + base.I64_rotl(eQ, aw)
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_rotl(eT, eK) ^ eU
	*(*int64)(unsafe.Add(a, uint32(E))) = eU ^ eA
	if bg != 0 {
		U = bf
		goto aO
	}
aQ:
	hb = Fn9540(m, F)
	a = m.M
	V = hb + 1
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	hc = base.B2i32(uint32(V) <= uint32(dq-bh))
	if uint32(V) <= uint32(dq-bh) {
		goto aS
	}
	hd = Fn8878(m, D)
	a = m.M
	if hd != 0 {
		goto aR
	}
aT:
	if hc == 0 {
		b = 1
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(c+56)))
	hf = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ds = c + 40
	dt = hf - ds
	r = (h2 + base.I64_extend_i32_u(dt)) << 56
	switch base.I32_extend8_s(dt) + -1 {
	case 0:
		e0 = r
		goto y
	case 1:
		eZ = r
		goto z
	case 2:
		eY = r
		goto A
	case 3:
		eX = r
		goto B
	case 4:
		eW = r
		goto C
	case 5:
		eV = r
		goto D
	case 6:
		goto aU
	default:
		bG = r
	}
aV:
	du = c + 24
	ia = *(*int64)(unsafe.Add(a, uint32(du)))
	dv = c + 32
	ib = *(*int64)(unsafe.Add(a, uint32(dv)))
	e1 = ib ^ bG
	e2 = ia + e1
	ic = *(*int64)(unsafe.Add(a, uint32(E)))
	dw = c + 16
	e3 = *(*int64)(unsafe.Add(a, uint32(dw)))
	e4 = ic + e3
	H = 13
	e5 = e4 ^ base.I64_rotl(e3, H)
	e6 = e2 + e5
	f = 32
	I = 16
	e7 = e2 ^ base.I64_rotl(e1, I)
	J = 21
	e8 = e7 + base.I64_rotl(e4, f)
	e9 = base.I64_rotl(e7, J) ^ e8
	fa = base.I64_rotl(e6, f) + e9
	K = 17
	fb = e6 ^ base.I64_rotl(e5, K)
	fc = e8 + fb
	fd = fc ^ base.I64_rotl(fb, H)
	fe = fa + fd
	ff = fa ^ base.I64_rotl(e9, I)
	fg = ff + base.I64_rotl(fc, f)
	fh = base.I64_rotl(ff, J) ^ fg
	fi = base.I64_rotl(fe, f) ^ 255 + fh
	fj = fe ^ base.I64_rotl(fd, K)
	fk = fg ^ bG + fj
	fl = fk ^ base.I64_rotl(fj, H)
	fm = fi + fl
	fn = fi ^ base.I64_rotl(fh, I)
	fo = fn + base.I64_rotl(fk, f)
	fp = base.I64_rotl(fn, J) ^ fo
	fq = base.I64_rotl(fm, f) + fp
	fr = fm ^ base.I64_rotl(fl, K)
	fs = fo + fr
	ft = fs ^ base.I64_rotl(fr, H)
	fu = fq + ft
	fv = fq ^ base.I64_rotl(fp, I)
	fw = fv + base.I64_rotl(fs, f)
	fx = base.I64_rotl(fv, J) ^ fw
	fy = base.I64_rotl(fu, f) + fx
	fz = fu ^ base.I64_rotl(ft, K)
	fA = fw + fz
	fB = fA ^ base.I64_rotl(fz, H)
	fC = fy + fB
	fD = fy ^ base.I64_rotl(fx, I)
	fE = fD + base.I64_rotl(fA, f)
	fF = base.I64_rotl(fD, J) ^ fE
	fG = base.I64_rotl(fC, f) + fF
	fH = fG ^ base.I64_rotl(fF, I)
	fI = fC ^ base.I64_rotl(fB, K)
	fJ = fE + fI
	bH = fH + base.I64_rotl(fJ, f)
	*(*int64)(unsafe.Add(a, uint32(E))) = bH
	fK = fJ ^ base.I64_rotl(fI, H)
	fL = fG + fK
	fM = fL ^ base.I64_rotl(fK, K)
	*(*int64)(unsafe.Add(a, uint32(dw))) = fM
	fN = base.I64_rotl(fH, J) ^ bH
	*(*int64)(unsafe.Add(a, uint32(dv))) = fN
	fO = base.I64_rotl(fL, f)
	*(*int64)(unsafe.Add(a, uint32(du))) = fO
	bi = *(*int32)(unsafe.Add(a, uint32(cW)))
	aq = base.I32_wrap_i64(bH ^ fM ^ fO ^ fN)
	bj = cV & aq
	dx = bi + bj*12
	hg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if hg != ai {
		dH = bj
		goto E
	}
	bk = 0
	bl = bj
	bm = dx
aW:
	hh = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if hh != aq {
		goto F
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a3)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	dz = base.B2i32(bn == 0)
	if bn == 0 {
		ar = dz
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if bn != hi&255 {
		ar = dz
		goto g
	}
	dB = 1
	bo = dy + dB
	bp = dA + dB
aX:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	dC = base.B2i32(bq == 0)
	if bq == 0 {
		ar = dC
		goto g
	}
	dD = 1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if bq == hj&255 {
		bo = bo + dD
		bp = bp + dD
		goto aX
	}
	ar = dC
g:
	if ar == 0 {
		goto F
	}
	b = 8
	goto a
aI:
	if S == 0 {
		goto aY
	}
	base.MemoryCopy(m, a9, g0, S)
aY:
	c6 = l0 + 468
	g3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = g3 + S
	goto aJ
aS:
	if V == 0 {
		goto aZ
	}
	base.MemoryCopy(m, bh, F, V)
aZ:
	dr = l0 + 468
	he = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = he + V
	goto aT
y:
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(ds))))
	bG = e0 | h9
	goto aV
z:
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(c+41))))
	e0 = h8<<8 | eZ
	goto y
A:
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(c+42))))
	eZ = h7<<16 | eY
	goto z
B:
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(c+43))))
	eY = h6<<24 | eX
	goto A
C:
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(c+44))))
	eX = h5<<32 | eW
	goto B
D:
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	eW = h4<<40 | eV
	goto C
aU:
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(c+46))))
	eV = h3<<48 | r
	goto D
E:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+253))))
	if hm == 0 {
		dL = bi
		goto a0
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cX)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	*(*uint8)(unsafe.Add(a, uint32(hn+-1))) = uint8(ho)
	hp = *(*int32)(unsafe.Add(a, uint32(al)))
	dI = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = Fn9540(m, dI)
	a = m.M
	W = hq + 1
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	hr = base.B2i32(uint32(W) <= uint32(dJ-bt))
	if uint32(W) <= uint32(dJ-bt) {
		goto a2
	}
	hs = Fn8878(m, D)
	a = m.M
	if hs != 0 {
		goto a1
	}
a3:
	if hr == 0 {
		b = 1
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(cW)))
	dL = hu
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(a3)))
	hv = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = hv
	*(*int32)(unsafe.Add(a, uint32(cZ))) = dM
	bu = dL + dH*12
	*(*int32)(unsafe.Add(a, uint32(bu))) = ai
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(bu+8))) = dM
	dN = a4 + -1
	if dN != 0 {
		dO = dN
		goto v
	}
	G = aj + 2
	goto c
a4:
	dH = bs
	goto E
F:
	if bk&255 != 0 {
		br = bk
		goto a5
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+432))))
	br = int32(uint32(aq&(cT-R))>>(uint(hk+-1)%32))&int32(uint32(cV)>>2) | 1
a5:
	dE = br & 255
	if uint32(bl) < uint32(dE) {
		goto a6
	}
	dF = 0
a7:
	bs = bl - dE + dF
	dG = bi + bs*12
	hl = *(*int32)(unsafe.Add(a, uint32(dG)))
	if hl == ai {
		bk = br
		bl = bs
		bm = dG
		goto aW
	}
	goto a4
a6:
	dF = R
	goto a7
a2:
	if W == 0 {
		goto a8
	}
	base.MemoryCopy(m, bt, dI, W)
a8:
	dK = l0 + 468
	ht = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + W
	goto a3
G:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = 0
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+253))))
	if hG == bB {
		q = bB
		bC = bA
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dX == 0 {
		q = bB
		bC = bA
		goto H
	}
	hH = Fn9540(m, dX)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	q = hH + 1
	bC = hI
H:
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = as
	dY = 20
	*(*int32)(unsafe.Add(a, uint32(l3+dY))) = q
	hJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = hJ
	dZ = d + dY
	hK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = hK
	d0 = Fn9540(m, as)
	a = m.M
	at = 1
	bD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if uint32(q^-1) < uint32(bD) {
		b = at
		goto a
	}
	au = d0 + 1
	d1 = bD + q
	if uint32(d1^-1) < uint32(au) {
		b = at
		goto a
	}
	bE = d1 + au
	hL = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if uint32(hL) < uint32(bE) {
		goto a9
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d9 = hM
	ea = bD
ba:
	eb = d9 + ea
	if au == 0 {
		goto bb
	}
	base.MemoryCopy(m, eb, as, au)
bb:
	if q == 0 {
		goto I
	}
	ec = eb + d0
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(hQ)
	if q == 0 {
		goto I
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	base.MemoryCopy(m, ec+1, hS, q)
I:
	hT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hT
	b = 0
	goto a
ax:
	dW = *(*int32)(unsafe.Add(a, uint32(j+156)))
	if dW == 0 {
		b = by
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = dW
	as = hF
	goto G
ay:
	hD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bz = hD
bc:
	dV = bz + 1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if hE != 58 {
		bz = dV
		goto bc
	}
	d = dU
	as = dV
	goto G
a9:
	if 4294967271 < uint32(bE) {
		b = at
		goto a
	}
	d2 = bE + 24
	X = Fn8870(m, l0, d2, 4525)
	a = m.M
	if X == 0 {
		b = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = d2
	d3 = d + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if d4 == 0 {
		goto bd
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d3)))
	base.MemoryCopy(m, X, hN, d4)
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if d6 == 0 {
		goto be
	}
	bF = d6
bf:
	d7 = bF + 12
	hO = *(*int32)(unsafe.Add(a, uint32(d7)))
	if hO != d5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = X
bg:
	d8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if d8 != 0 {
		bF = d8
		goto bf
	}
be:
	Fn8874(m, l0, d5, 4533)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = X
	hP = *(*int32)(unsafe.Add(a, uint32(d+20)))
	d9 = X
	ea = hP
	goto ba
}
func Fn9225(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
