//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p32"
	"unsafe"
)

func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eF, j9, f, ka, eG, eH, bt, eI, ct, eJ, kb, kc, cu, kd, ke, kf int32
	var ab, kg, kh, ki, cv, kj, eK, eL, eM, eN, kk, dr, ds, eO, kl, cw int32
	var eP, eQ, km, eR, cx, eS, eT, eU, kn, eV, ko, eW, bu, c, g, kp int32
	var kq, eX, n, cy, kr, ks, kt, ku, aw, eY, kv, eZ, e0, e1, ax, e2 int32
	var e3, e4, dt, e5, kw, d, k, ac, kx, ky, e6, o, cz, kz, kA, kB int32
	var kC, ay, e7, kD, e8, e9, fa, az, fb, fc, fd, du, fe, kE, j, ff int32
	var p, cA, kF, kG, kH, kI, aA, fg, kJ, fh, fi, fj, aB, fk, fl, fm int32
	var dv, fn, kK, ad, kL, kM, kN, ag, kO, kP, y, cB, kQ, kR, kS, kT int32
	var aC, fo, kU, fp, fq, fr, aD, fs, ft, fu, fv, a3, fw, kV, a4, kW int32
	var dw, cC, fx, fy, cD, cE, fz, kX, fA, dx, kY, dy, fB, fC, dz, dA int32
	var kZ, fD, k0, dB, cF, fE, fF, cG, a5, cH, fG, k1, bv, fH, k2, dC int32
	var k3, k4, dD, k5, k6, dE, k7, k8, dF, fI, fJ, fK, fL, fM, dG, dH int32
	var k9, fN, fO, la, fP, fQ, fR, a6, a7, a8, fS, z, h, fT, lb, bw int32
	var fU, fV, bx, lc, by, fW, fX, bz, ld, bA, fY, fZ, f0, bB, le, f1 int32
	var ah, G, H, lf, cI, dI, lg, f2, f3, f4, dJ, dK, cJ, a9, ba, cK int32
	var f5, lh, f6, dL, dM, dN, bb, bC, ai, f7, li, bD, f8, f9, bE, lj int32
	var bF, ga, gb, bG, lk, bH, gc, gd, bI, ll, ge, aj, I, J, lm, cL int32
	var dO, ln, gf, gg, gh, dP, dQ, cM, bc, bd, cN, gi, lo, gj, dR, gk int32
	var cO, ak, lp, lq, A, cP, lr, ls, lt, lu, aE, gl, lv, gm, gn, gp int32
	var aF, gq, gr, gs, dS, gt, lw, cQ, gu, w, ae, gv, lx, bJ, gw, gx int32
	var bK, ly, bL, gy, gz, bM, lz, bN, gA, gB, gC, bO, lA, gD, al, K int32
	var L, lB, cR, dT, lC, gE, gF, gG, dU, dV, cS, be, bf, cT, gH, lD int32
	var gI, cU, dW, gJ, dX, gK, gL, gM, gN, dY, gO, dZ, cV, cW, lE, N int32
	var lF, gP, q, cX, lG, lH, lI, lJ, aG, gQ, lK, gR, gS, gT, aH, gU int32
	var gV, gW, d0, gX, lL, d1, am, lM, lN, B, cY, lO, lP, lQ, lR, aI int32
	var gY, lS, gZ, g0, g1, aJ, g2, g3, g4, d2, g5, lT, g6, g7, bg, cZ int32
	var g8, g9, bP, ha, d3, hb, d4, hc, hd, he, C, r, hf, lU, bQ, hg int32
	var hh, bR, lV, bS, hi, hj, bT, lW, bU, hk, hl, hm, bV, lX, hn, an int32
	var O, P, lY, c0, d5, lZ, ho, hp, hq, d6, d7, c1, bh, bi, c2, hr int32
	var l4, hs, d8, e, c3, l5, l6, l7, l8, aK, ht, l9, hu, hv, hw, aL int32
	var hx, hy, hz, d9, hA, ma, c4, mb, mc, md, me, aM, hB, mf, hC, hD int32
	var hE, aN, hF, hG, hH, bW, hI, mg, hJ, hK, bj, bX, ao, hL, mh, bY int32
	var hM, hN, bZ, mi, b0, hO, hP, b1, mj, b2, hQ, hR, b3, mk, hS, ap int32
	var Q, R, ml, c5, ea, mm, hT, hU, hV, eb, ec, c6, bk, bl, c7, hW int32
	var mn, hX, c8, hY, hZ, h0, h1, h2, S, mo, mp, h3, s, c9, mq, mr int32
	var ms, mt, aO, h4, mu, h5, h6, h7, aP, h8, h9, ia, ed, ib, mv, mw int32
	var mx, x, da, my, mz, mA, mB, aQ, ic, mC, id, ie, ig, aR, ih, ii int32
	var ij, b4, ik, mD, il, mE, im, in, ee, io, ip, iq, ir, D, i, is int32
	var mF, b5, it, iu, b6, mG, b7, iv, iw, b8, mH, b9, ix, iy, iz, ca int32
	var mI, iA, aq, T, U, mJ, db, ef, mK, iB, iC, iD, eg, eh, dc, bm int32
	var bn, dd, iE, mL, iF, ei, ej, ek, bo, cb, ar, iG, mM, cc, iH, iI int32
	var cd, mN, ce, iJ, iK, cf, mO, cg, iL, iM, ch, mP, iN, as, V, W int32
	var mQ, de, el, mR, iO, iP, iQ, em, en, df, bp, bq, dg, iR, mS, iS int32
	var eo, iT, ci, iU, mT, mU, mV, at, mW, mX, E, dh, mY, mZ, m0, m1 int32
	var aS, iV, m2, iW, iX, iY, aT, iZ, i0, i1, ep, i2, m3, cj, i3, l int32
	var af, i4, m4, ck, i5, i6, cl, m5, cm, i7, i8, cn, m6, co, i9, ja int32
	var jb, cp, m7, jc, au, X, Y, m8, di, eq, m9, jd, je, jf, er, es int32
	var dj, br, bs, dk, jg, na, jh, cq, et, eu, ji, jj, jk, ev, jl, jm int32
	var ew, jn, jo, ex, dl, dm, nb, Z, nc, jp, t, dn, nd, ne, nf, ng int32
	var aU, jq, nh, jr, js, jt, aV, ju, jv, jw, ey, jx, ni, jy, do, nj int32
	var nk, nl, av, nm, nn, F, no, np, nq, nr, aW, jz, ns, jA, jB, jC int32
	var aX, jD, jE, jF, ez, jG, nt, jH, jI, cr, aY, jJ, jK, cs, eA, jL int32
	var jM, eB, jN, jO, jP, eC, u, dp, nu, nv, nw, nx, aZ, jQ, ny, jR int32
	var jS, jT, a0, jU, jV, jW, eD, jX, nz, v, dq, nA, nB, nC, nD, a1 int32
	var jY, nE, jZ, j0, j1, a2, j2, j3, j4, eE, j5, nF, b, nG, nH, j6 int32
	var j7, j8 int32
	var aa int64
	_, _, _, _ = kW, lE, mE, nb
	eF = 0
	j9 = m.G0
	f = j9 - 112
	m.G0 = f
	if l3 == eF {
		eG = eF
		goto ao
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	eG = ka
ao:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = eH
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = eH
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aa
	if l3 != 0 {
		goto R
	}
	if l1 == 0 {
		goto R
	}
	if l2&-2 == 2 {
		ct = l1
		goto ap
	}
R:
	bt = 0
	eI = Fn4244(m, l1, l2, bt, l3, 20152880, 2, 3, bt, bt, f+100)
	a = m.M
	if eI == bt {
		b = bt
		goto a
	}
	ct = eI
ap:
	eJ = 0
	kb = *(*int32)(unsafe.Add(a, uint32(ct)))
	kc = Fn516(m, kb, f+56, eJ)
	a = m.M
	if kc != 0 {
		b = eJ
		goto a
	}
	cu = 0
	kd = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	ke = Fn516(m, kd, f+8, cu)
	a = m.M
	if ke != 0 {
		b = cu
		goto a
	}
	if eG+l2 == 2 {
		bu = -1
		goto S
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	ab = Fn507(m, kf)
	a = m.M
	if ab == 0 {
		goto aq
	}
	if ab != 0 {
		goto ar
	}
	Fn4147(m, 16960771, 714)
	a = m.M
T:
	eR = -1
as:
	cx = eR
U:
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto V
	}
	Fn2144(m, ab)
	a = m.M
V:
	if cx != -1 {
		bu = cx
		goto S
	}
aq:
	eU = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	eV = *(*int32)(unsafe.Add(a, uint32(kn+88)))
	if eV == eU {
		eW = eU
		goto at
	}
	ko = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	eW = ko
at:
	if eW != 0 {
		b = cu
		goto a
	}
	bu = -1
S:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if g <= c {
		goto au
	}
	if -1 < c {
		goto av
	}
	kp = 0
	kq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, kq, 16907705)
	a = m.M
	b = kp
a:
	nG = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if nG == 0 {
		goto aw
	}
	Fn515(m, f+56)
	a = m.M
aw:
	nH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if nH == 0 {
		goto ax
	}
	Fn515(m, f+8)
	a = m.M
ax:
	m.G0 = f + 112
	return b
ar:
	kg = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+87))))
	if kh&1 == 0 {
		ki = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ki, 16951298)
		a = m.M
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if !(15 < uint32(cv)) {
		kj = *(*int32)(unsafe.Add(a, uint32(ab+12)))
		cx = kj * (1 - cv&3)
		goto U
	}
	eK = 3
	eL = int32(uint32(cv) >> (uint(eK) % 32))
	eM = cv & eK
	eN = eL<<2 + ab
	kk = *(*int32)(unsafe.Add(a, uint32(eN+8)))
	dr = kk
	ds = eN + 4
	eO = eL + -1
ay:
	if 3 < uint32(dr) {
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ds)))
	cw = kl | dr<<30
	eP = eO + -1
	if 0 < eP {
		dr = cw
		ds = ds + -4
		eO = eP
		goto ay
	}
	if cw < 0 {
		goto az
	}
	cx = cw * (1 - eM)
	goto U
s:
	km = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, km, 16803312)
	a = m.M
	goto T
az:
	if uint32(eM) < 2 {
		goto s
	}
	eQ = -2147483648
	if cw == eQ {
		eR = eQ
		goto as
	}
	goto s
au:
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if 0 <= bu {
		goto aA
	}
	j = 2147483647
aB:
	if g != 0 {
		goto aC
	}
	if d != 0 {
		goto aD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn2147(m, 20152128)
	a = m.M
	if p != 0 {
		goto aE
	}
	b = 0
	goto a
av:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn2147(m, 20152128)
	a = m.M
	if n == 0 {
		b = cu
		goto a
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(n+24))) = cy
	if -1 < c {
		goto aF
	}
	kr = 0
	ks = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ks, 16907759)
	a = m.M
	ax = kr
t:
	*(*int32)(unsafe.Add(a, uint32(n+28))) = ax
	if ax != 0 {
		goto aG
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		b = cy
		goto a
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e3
	if e3 != 0 {
		b = cy
		goto a
	}
	Fn2144(m, n)
	a = m.M
	b = cy
	goto a
aF:
	if c == 0 {
		ax = 20268832
		goto t
	}
	if !(uint32(c) < 2147483631) {
		kt = 0
		ku = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ku, 16928966)
		a = m.M
		ax = kt
		goto t
	}
	aw = Fn2372(m, c+17)
	a = m.M
	if aw == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 20154224
	eY = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < eY {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = eY + 1
aI:
	Fn2197(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = c
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+c+16))) = uint8(kv)
	e0 = aw
aJ:
	e1 = e0
aK:
	ax = e1
	goto t
aH:
	eZ = Fn4137(m)
	a = m.M
	if eZ != 0 {
		e0 = eZ
		goto aJ
	}
	e1 = 0
	goto aK
aG:
	e4 = 16
	dt = ax + e4
	*(*int32)(unsafe.Add(a, uint32(n+20))) = dt
	*(*int32)(unsafe.Add(a, uint32(n+e4))) = dt
	e5 = 8
	kw = *(*int32)(unsafe.Add(a, uint32(ax+e5)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = kw
	*(*int32)(unsafe.Add(a, uint32(n+e5))) = c
	if c == 0 {
		b = n
		goto a
	}
	if eX == 0 {
		b = n
		goto a
	}
	if c == 0 {
		b = n
		goto a
	}
	base.MemoryCopy(m, dt, eX, c)
	b = n
	goto a
aA:
	if bu != 0 {
		j = bu
		goto aB
	}
	if !(-1 < c) {
		kx = 0
		ky = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, ky, 16907705)
		a = m.M
		b = kx
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn2147(m, 20152128)
	a = m.M
	if o == 0 {
		b = 0
		goto a
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(o+24))) = cz
	if -1 < c {
		goto aL
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, kA, 16907759)
	a = m.M
	az = kz
u:
	*(*int32)(unsafe.Add(a, uint32(o+28))) = az
	if az != 0 {
		goto aM
	}
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fb {
		b = cz
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fc
	if fc != 0 {
		b = cz
		goto a
	}
	Fn2144(m, o)
	a = m.M
	b = cz
	goto a
aL:
	if c == 0 {
		az = 20268832
		goto u
	}
	if !(uint32(c) < 2147483631) {
		kB = 0
		kC = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, kC, 16928966)
		a = m.M
		az = kB
		goto u
	}
	ay = Fn2372(m, c+17)
	a = m.M
	if ay == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 20154224
	e7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < e7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = e7 + 1
aO:
	Fn2197(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = c
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+c+16))) = uint8(kD)
	e9 = ay
aP:
	fa = e9
aQ:
	az = fa
	goto u
aN:
	e8 = Fn4137(m)
	a = m.M
	if e8 != 0 {
		e9 = e8
		goto aP
	}
	fa = 0
	goto aQ
aM:
	fd = 16
	du = az + fd
	*(*int32)(unsafe.Add(a, uint32(o+20))) = du
	*(*int32)(unsafe.Add(a, uint32(o+fd))) = du
	fe = 8
	kE = *(*int32)(unsafe.Add(a, uint32(az+fe)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = kE
	*(*int32)(unsafe.Add(a, uint32(o+fe))) = c
	if c == 0 {
		b = o
		goto a
	}
	if e6 == 0 {
		b = o
		goto a
	}
	if c == 0 {
		b = o
		goto a
	}
	base.MemoryCopy(m, du, e6, c)
	b = o
	goto a
aC:
	if d != 0 {
		goto aR
	}
	if g != 1 {
		goto aS
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	fT = 0
	if z&3 == fT {
		goto W
	}
	if c == 0 {
		goto W
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if lb != h&255 {
		goto aT
	}
	a9 = z
	ba = c
j:
	cK = a9
	f5 = ba
aU:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if lh != h&255 {
		goto aV
	}
	dL = cK
aW:
	if dL == 0 {
		goto aX
	}
	dM = z + c
	if j == 1 {
		cO = j
		goto X
	}
	dN = 1
	bb = dL
aY:
	bC = bb + 1
	ai = dM - bC
	f7 = 0
	if bC&3 == f7 {
		goto Y
	}
	if ai == 0 {
		goto Y
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if li != h&255 {
		goto aZ
	}
	bc = bC
	bd = ai
k:
	cN = bc
	gi = bd
a0:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if lo != h&255 {
		goto a1
	}
	dR = cN
a2:
	if dR != 0 {
		goto a3
	}
	cO = dN
X:
	ak = c - cO
	if -1 < ak {
		goto a4
	}
	lp = 0
	lq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, lq, 16907705)
	a = m.M
	b = lp
	goto a
aD:
	if c < j {
		goto a5
	}
	ad = j
a6:
	kL = base.I32_div_s(c^2147483647, ad)
	if d <= kL {
		goto a7
	}
	kM = 0
	kN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, kN, 16900385)
	a = m.M
	b = kM
	goto a
aE:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(p+24))) = cA
	if -1 < c {
		goto a8
	}
	kF = 0
	kG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, kG, 16907759)
	a = m.M
	aB = kF
v:
	*(*int32)(unsafe.Add(a, uint32(p+28))) = aB
	if aB != 0 {
		goto a9
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fk {
		b = cA
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fl
	if fl != 0 {
		b = cA
		goto a
	}
	Fn2144(m, p)
	a = m.M
	b = cA
	goto a
a8:
	if c == 0 {
		aB = 20268832
		goto v
	}
	if !(uint32(c) < 2147483631) {
		kH = 0
		kI = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, kI, 16928966)
		a = m.M
		aB = kH
		goto v
	}
	aA = Fn2372(m, c+17)
	a = m.M
	if aA == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 20154224
	fg = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < fg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = fg + 1
bb:
	Fn2197(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = c
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+c+16))) = uint8(kJ)
	fi = aA
bc:
	fj = fi
bd:
	aB = fj
	goto v
ba:
	fh = Fn4137(m)
	a = m.M
	if fh != 0 {
		fi = fh
		goto bc
	}
	fj = 0
	goto bd
a9:
	fm = 16
	dv = aB + fm
	*(*int32)(unsafe.Add(a, uint32(p+20))) = dv
	*(*int32)(unsafe.Add(a, uint32(p+fm))) = dv
	fn = 8
	kK = *(*int32)(unsafe.Add(a, uint32(aB+fn)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = kK
	*(*int32)(unsafe.Add(a, uint32(p+fn))) = c
	if c == 0 {
		b = p
		goto a
	}
	if ff == 0 {
		b = p
		goto a
	}
	if c == 0 {
		b = p
		goto a
	}
	base.MemoryCopy(m, dv, ff, c)
	b = p
	goto a
a7:
	ag = ad*d + c
	if -1 < ag {
		goto be
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, kP, 16907705)
	a = m.M
	b = kO
	goto a
a5:
	ad = c + 1
	goto a6
be:
	y = Fn2147(m, 20152128)
	a = m.M
	if y == 0 {
		b = 0
		goto a
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(y+24))) = cB
	if -1 < ag {
		goto bf
	}
	kQ = 0
	kR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, kR, 16907759)
	a = m.M
	aD = kQ
w:
	*(*int32)(unsafe.Add(a, uint32(y+28))) = aD
	if aD != 0 {
		goto bg
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		b = cB
		goto a
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		b = cB
		goto a
	}
	Fn2144(m, y)
	a = m.M
	b = cB
	goto a
bf:
	if ag == 0 {
		aD = 20268832
		goto w
	}
	if !(uint32(ag) < 2147483631) {
		kS = 0
		kT = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, kT, 16928966)
		a = m.M
		aD = kS
		goto w
	}
	aC = Fn2372(m, ag+17)
	a = m.M
	if aC == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = 20154224
	fo = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < fo {
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = fo + 1
bi:
	Fn2197(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = ag
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+ag+16))) = uint8(kU)
	fq = aC
bj:
	fr = fq
bk:
	aD = fr
	goto w
bh:
	fp = Fn4137(m)
	a = m.M
	if fp != 0 {
		fq = fp
		goto bj
	}
	fr = 0
	goto bk
bg:
	fu = 20
	fv = 16
	a3 = aD + fv
	*(*int32)(unsafe.Add(a, uint32(y+fu))) = a3
	*(*int32)(unsafe.Add(a, uint32(y+fv))) = a3
	fw = 8
	kV = *(*int32)(unsafe.Add(a, uint32(aD+fw)))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = kV
	*(*int32)(unsafe.Add(a, uint32(y+fw))) = ag
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+fu)))
	if d < 2 {
		goto bl
	}
	kW = base.B2i32(d == 0)
	if d == 0 {
		goto bm
	}
	base.MemoryCopy(m, a3, k, d)
bm:
	dw = a3 + d
	if 2 <= ad {
		goto bn
	}
	a6 = a4
	a7 = dw
	a8 = 0
l:
	fS = c - a8
	if fS != 0 {
		goto bo
	}
	b = y
	goto a
bl:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(k0)
	dB = a3 + d
	if 2 <= ad {
		goto bp
	}
	a6 = a4
	a7 = dB
	a8 = 0
	goto l
bn:
	cC = ad + -1
	if ad == 2 {
		dz = a4
		dA = dw
		goto bq
	}
	fx = 1
	fy = d + fx
	cD = a4
	cE = dw
	fz = cC & -2
br:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(kX)
	fA = cE + 1
	if d == 0 {
		goto bs
	}
	base.MemoryCopy(m, fA, k, d)
bs:
	dx = cE + fy
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(kY)
	if d == 0 {
		goto bt
	}
	base.MemoryCopy(m, dx+1, k, d)
bt:
	dy = cD + 2
	fB = fz + -2
	if fB != 0 {
		cD = dy
		cE = dx + fy
		fz = fB
		goto br
	}
	fC = fA + d + d + 1
	if cC&fx == 0 {
		a6 = dy
		a7 = fC
		a8 = cC
		goto l
	}
	dz = dy
	dA = fC
bq:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(kZ)
	fD = dA + 1
	if d == 0 {
		goto bu
	}
	base.MemoryCopy(m, fD, k, d)
bu:
	a6 = dz + 1
	a7 = fD + d
	a8 = cC
	goto l
bp:
	cF = ad + -1
	fE = 3
	fF = cF & fE
	if uint32(ad+-2) < uint32(fE) {
		fK = a4
		fL = dB
		goto bv
	}
	cG = d + 1
	a5 = a4
	cH = dB
	fG = cF & -4
bw:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(k1)
	bv = 1
	fH = cH + bv
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(k2)
	dC = cH + cG
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+bv))))
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(k3)
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(dC+bv))) = uint8(k4)
	dD = dC + cG
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+2))))
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(k5)
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(dD+bv))) = uint8(k6)
	dE = dD + cG
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+3))))
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(k7)
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(dE+bv))) = uint8(k8)
	dF = a5 + 4
	fI = fG + -4
	if fI != 0 {
		a5 = dF
		cH = dE + cG
		fG = fI
		goto bw
	}
	fJ = fH + d + d + d + d + 3
	if fF == 0 {
		a6 = dF
		a7 = fJ
		a8 = cF
		goto l
	}
	fK = dF
	fL = fJ
bv:
	fM = fF
	dG = fK
	dH = fL
bx:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(k9)
	fN = 1
	fO = dH + fN
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(la)
	fP = dG + fN
	fQ = fO + d
	fR = fM + -1
	if fR != 0 {
		fM = fR
		dG = fP
		dH = fQ
		goto bx
	}
	a6 = fP
	a7 = fQ
	a8 = cF
	goto l
bo:
	base.MemoryCopy(m, a7, a6, fS)
	b = y
	goto a
aX:
	v = Fn2147(m, 20152128)
	a = m.M
	if v != 0 {
		goto by
	}
	b = 0
	goto a
aR:
	if d != g {
		goto bz
	}
	if g != 1 {
		goto bA
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	hf = 0
	if C&3 == hf {
		goto Z
	}
	if c == 0 {
		goto Z
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if lU != r&255 {
		goto bB
	}
	bh = C
	bi = c
m:
	c2 = bh
	hr = bi
bC:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if l4 != r&255 {
		goto bD
	}
	d8 = c2
bE:
	e = Fn2147(m, 20152128)
	a = m.M
	if d8 != 0 {
		goto bF
	}
	if e != 0 {
		goto bG
	}
	b = 0
	goto a
aS:
	gO = 0
	if c < gO {
		goto bH
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cV = 0
	cW = Fn708(m, dZ, c, ac, g, j, cV)
	a = m.M
	lE = base.B2i32(cV < cW)
	if cV < cW {
		goto bI
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < N {
		goto bJ
	}
bH:
	lF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, lF, 16907705)
	a = m.M
	b = gO
	goto a
x:
	dL = 0
	goto aW
b:
	if ah == 0 {
		goto x
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if lf == h&255 {
		dK = G
		cJ = H
		goto aa
	}
	if uint32(H) < 4 {
		dK = G
		cJ = H
		goto aa
	}
	cI = G
	dI = H
bK:
	lg = *(*int32)(unsafe.Add(a, uint32(cI)))
	f2 = lg ^ h&255*16843009
	f3 = -2139062144
	if (16843008-f2|f2)&f3 != f3 {
		a9 = cI
		ba = dI
		goto j
	}
	f4 = cI + 4
	dJ = dI + -4
	if 3 < uint32(dJ) {
		cI = f4
		dI = dJ
		goto bK
	}
	dK = f4
	cJ = dJ
aa:
	if cJ == 0 {
		goto x
	}
	a9 = dK
	ba = cJ
	goto j
W:
	ah = base.B2i32(c != fT)
	G = z
	H = c
	goto b
aT:
	bw = c + -1
	fU = 0
	fV = base.B2i32(bw != fU)
	bx = z + 1
	if bx&3 == fU {
		ah = fV
		G = bx
		H = bw
		goto b
	}
	if bw == 0 {
		ah = fV
		G = bx
		H = bw
		goto b
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if lc == h&255 {
		a9 = bx
		ba = bw
		goto j
	}
	by = c + -2
	fW = 0
	fX = base.B2i32(by != fW)
	bz = z + 2
	if bz&3 == fW {
		ah = fX
		G = bz
		H = by
		goto b
	}
	if by == 0 {
		ah = fX
		G = bz
		H = by
		goto b
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if ld == h&255 {
		a9 = bz
		ba = by
		goto j
	}
	bA = c + -3
	fY = 0
	fZ = base.B2i32(bA != fY)
	f0 = 3
	bB = z + f0
	if bB&f0 == fY {
		ah = fZ
		G = bB
		H = bA
		goto b
	}
	if bA == 0 {
		ah = fZ
		G = bB
		H = bA
		goto b
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if le == h&255 {
		a9 = bB
		ba = bA
		goto j
	}
	f1 = c + -4
	ah = base.B2i32(f1 != 0)
	G = z + 4
	H = f1
	goto b
aV:
	f6 = f5 + -1
	if f6 != 0 {
		cK = cK + 1
		f5 = f6
		goto aU
	}
	goto x
bL:
	cO = j
	goto X
a3:
	gk = dN + 1
	if j != gk {
		dN = gk
		bb = dR
		goto aY
	}
	goto bL
y:
	dR = 0
	goto a2
c:
	if aj == 0 {
		goto y
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if lm == h&255 {
		dQ = I
		cM = J
		goto ab
	}
	if uint32(J) < 4 {
		dQ = I
		cM = J
		goto ab
	}
	cL = I
	dO = J
bM:
	ln = *(*int32)(unsafe.Add(a, uint32(cL)))
	gf = ln ^ h&255*16843009
	gg = -2139062144
	if (16843008-gf|gf)&gg != gg {
		bc = cL
		bd = dO
		goto k
	}
	gh = cL + 4
	dP = dO + -4
	if 3 < uint32(dP) {
		cL = gh
		dO = dP
		goto bM
	}
	dQ = gh
	cM = dP
ab:
	if cM == 0 {
		goto y
	}
	bc = dQ
	bd = cM
	goto k
Y:
	aj = base.B2i32(ai != f7)
	I = bC
	J = ai
	goto c
aZ:
	bD = ai + -1
	f8 = 0
	f9 = base.B2i32(bD != f8)
	bE = bb + 2
	if bE&3 == f8 {
		aj = f9
		I = bE
		J = bD
		goto c
	}
	if bD == 0 {
		aj = f9
		I = bE
		J = bD
		goto c
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if lj == h&255 {
		bc = bE
		bd = bD
		goto k
	}
	bF = ai + -2
	ga = 0
	gb = base.B2i32(bF != ga)
	j6 = 3
	bG = bb + j6
	if bG&j6 == ga {
		aj = gb
		I = bG
		J = bF
		goto c
	}
	if bF == 0 {
		aj = gb
		I = bG
		J = bF
		goto c
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if lk == h&255 {
		bc = bG
		bd = bF
		goto k
	}
	bH = ai + -3
	gc = 0
	gd = base.B2i32(bH != gc)
	bI = bb + 4
	if bI&3 == gc {
		aj = gd
		I = bI
		J = bH
		goto c
	}
	if bH == 0 {
		aj = gd
		I = bI
		J = bH
		goto c
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ll == h&255 {
		bc = bI
		bd = bH
		goto k
	}
	ge = ai + -4
	aj = base.B2i32(ge != 0)
	I = bb + 5
	J = ge
	goto c
a1:
	gj = gi + -1
	if gj != 0 {
		cN = cN + 1
		gi = gj
		goto a0
	}
	goto y
a4:
	A = Fn2147(m, 20152128)
	a = m.M
	if A == 0 {
		b = 0
		goto a
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(A+24))) = cP
	if -1 < ak {
		goto bN
	}
	lr = 0
	ls = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ls, 16907759)
	a = m.M
	aF = lr
z:
	*(*int32)(unsafe.Add(a, uint32(A+28))) = aF
	if aF != 0 {
		goto bO
	}
	gq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gq {
		b = cP
		goto a
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gr
	if gr != 0 {
		b = cP
		goto a
	}
	Fn2144(m, A)
	a = m.M
	b = cP
	goto a
bN:
	if ak == 0 {
		aF = 20268832
		goto z
	}
	if !(uint32(ak) < 2147483631) {
		lt = 0
		lu = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, lu, 16928966)
		a = m.M
		aF = lt
		goto z
	}
	aE = Fn2372(m, ak+17)
	a = m.M
	if aE == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = 20154224
	gl = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < gl {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = gl + 1
bQ:
	Fn2197(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = ak
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+ak+16))) = uint8(lv)
	gn = aE
bR:
	gp = gn
bS:
	aF = gp
	goto z
bP:
	gm = Fn4137(m)
	a = m.M
	if gm != 0 {
		gn = gm
		goto bR
	}
	gp = 0
	goto bS
bO:
	gs = 16
	dS = aF + gs
	*(*int32)(unsafe.Add(a, uint32(A+20))) = dS
	*(*int32)(unsafe.Add(a, uint32(A+gs))) = dS
	gt = 8
	lw = *(*int32)(unsafe.Add(a, uint32(aF+gt)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = lw
	*(*int32)(unsafe.Add(a, uint32(A+gt))) = ak
	cQ = dS
	gu = cO + 1
	w = z
bT:
	ae = dM - w
	gv = 0
	if w&3 == gv {
		goto ac
	}
	if ae == 0 {
		goto ac
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if lx != h&255 {
		goto bU
	}
	be = w
	bf = ae
n:
	cT = be
	gH = bf
bV:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if lD != h&255 {
		goto bW
	}
	cU = cT
bX:
	if cU == 0 {
		gM = cQ
		gN = w
		dY = ae
		goto bY
	}
	dW = cU - w
	if dW == 0 {
		goto bZ
	}
	base.MemoryCopy(m, cQ, w, dW)
bZ:
	gJ = 1
	dX = cU + gJ
	gK = cQ + dW
	gL = gu + -1
	if gJ < gL {
		cQ = gK
		gu = gL
		w = dX
		goto bT
	}
	gM = gK
	gN = dX
	dY = dM - dX
bY:
	if dY != 0 {
		goto b0
	}
	b = A
	goto a
A:
	cU = 0
	goto bX
d:
	if al == 0 {
		goto A
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if lB == h&255 {
		dV = K
		cS = L
		goto ad
	}
	if uint32(L) < 4 {
		dV = K
		cS = L
		goto ad
	}
	cR = K
	dT = L
b1:
	lC = *(*int32)(unsafe.Add(a, uint32(cR)))
	gE = lC ^ h&255*16843009
	gF = -2139062144
	if (16843008-gE|gE)&gF != gF {
		be = cR
		bf = dT
		goto n
	}
	gG = cR + 4
	dU = dT + -4
	if 3 < uint32(dU) {
		cR = gG
		dT = dU
		goto b1
	}
	dV = gG
	cS = dU
ad:
	if cS == 0 {
		goto A
	}
	be = dV
	bf = cS
	goto n
ac:
	al = base.B2i32(ae != gv)
	K = w
	L = ae
	goto d
bU:
	bJ = ae + -1
	gw = 0
	gx = base.B2i32(bJ != gw)
	bK = w + 1
	if bK&3 == gw {
		al = gx
		K = bK
		L = bJ
		goto d
	}
	if bJ == 0 {
		al = gx
		K = bK
		L = bJ
		goto d
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ly == h&255 {
		be = bK
		bf = bJ
		goto n
	}
	bL = ae + -2
	gy = 0
	gz = base.B2i32(bL != gy)
	bM = w + 2
	if bM&3 == gy {
		al = gz
		K = bM
		L = bL
		goto d
	}
	if bL == 0 {
		al = gz
		K = bM
		L = bL
		goto d
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if lz == h&255 {
		be = bM
		bf = bL
		goto n
	}
	bN = ae + -3
	gA = 0
	gB = base.B2i32(bN != gA)
	gC = 3
	bO = w + gC
	if bO&gC == gA {
		al = gB
		K = bO
		L = bN
		goto d
	}
	if bN == 0 {
		al = gB
		K = bO
		L = bN
		goto d
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if lA == h&255 {
		be = bO
		bf = bN
		goto n
	}
	gD = ae + -4
	al = base.B2i32(gD != 0)
	K = w + 4
	L = gD
	goto d
bW:
	gI = gH + -1
	if gI != 0 {
		cT = cT + 1
		gH = gI
		goto bV
	}
	goto A
b0:
	base.MemoryCopy(m, gM, gN, dY)
	b = A
	goto a
bI:
	if cV < cW {
		goto b2
	}
	d1 = 0
b3:
	am = c - d1*g
	if -1 < am {
		goto b4
	}
	lM = 0
	lN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, lN, 16907705)
	a = m.M
	b = lM
	goto a
bJ:
	gP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn2147(m, 20152128)
	a = m.M
	if q == 0 {
		b = 0
		goto a
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(q+24))) = cX
	if -1 < N {
		goto b5
	}
	lG = 0
	lH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, lH, 16907759)
	a = m.M
	aH = lG
B:
	*(*int32)(unsafe.Add(a, uint32(q+28))) = aH
	if aH != 0 {
		goto b6
	}
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gU {
		b = cX
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gV
	if gV != 0 {
		b = cX
		goto a
	}
	Fn2144(m, q)
	a = m.M
	b = cX
	goto a
b5:
	if N == 0 {
		aH = 20268832
		goto B
	}
	if !(uint32(N) < 2147483631) {
		lI = 0
		lJ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, lJ, 16928966)
		a = m.M
		aH = lI
		goto B
	}
	aG = Fn2372(m, N+17)
	a = m.M
	if aG == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = 20154224
	gQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < gQ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = gQ + 1
b8:
	Fn2197(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = N
	lK = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+N+16))) = uint8(lK)
	gS = aG
b9:
	gT = gS
ca:
	aH = gT
	goto B
b7:
	gR = Fn4137(m)
	a = m.M
	if gR != 0 {
		gS = gR
		goto b9
	}
	gT = 0
	goto ca
b6:
	gW = 16
	d0 = aH + gW
	*(*int32)(unsafe.Add(a, uint32(q+20))) = d0
	*(*int32)(unsafe.Add(a, uint32(q+gW))) = d0
	gX = 8
	lL = *(*int32)(unsafe.Add(a, uint32(aH+gX)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = lL
	*(*int32)(unsafe.Add(a, uint32(q+gX))) = N
	if N == 0 {
		b = q
		goto a
	}
	if gP == 0 {
		b = q
		goto a
	}
	if N == 0 {
		b = q
		goto a
	}
	base.MemoryCopy(m, d0, gP, N)
	b = q
	goto a
b4:
	B = Fn2147(m, 20152128)
	a = m.M
	if B != 0 {
		goto cb
	}
	b = 0
	goto a
b2:
	d1 = cW
	goto b3
cb:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = cY
	if -1 < am {
		goto cc
	}
	lO = 0
	lP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, lP, 16907759)
	a = m.M
	aJ = lO
C:
	*(*int32)(unsafe.Add(a, uint32(B+28))) = aJ
	if aJ != 0 {
		goto cd
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g2 {
		b = cY
		goto a
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g3
	if g3 != 0 {
		b = cY
		goto a
	}
	Fn2144(m, B)
	a = m.M
	b = cY
	goto a
cc:
	if am == 0 {
		aJ = 20268832
		goto C
	}
	if !(uint32(am) < 2147483631) {
		lQ = 0
		lR = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, lR, 16928966)
		a = m.M
		aJ = lQ
		goto C
	}
	aI = Fn2372(m, am+17)
	a = m.M
	if aI == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = 20154224
	gY = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < gY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = gY + 1
cf:
	Fn2197(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = am
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+am+16))) = uint8(lS)
	g0 = aI
cg:
	g1 = g0
ch:
	aJ = g1
	goto C
ce:
	gZ = Fn4137(m)
	a = m.M
	if gZ != 0 {
		g0 = gZ
		goto cg
	}
	g1 = 0
	goto ch
cd:
	g4 = 16
	d2 = aJ + g4
	*(*int32)(unsafe.Add(a, uint32(B+20))) = d2
	*(*int32)(unsafe.Add(a, uint32(B+g4))) = d2
	g5 = 8
	lT = *(*int32)(unsafe.Add(a, uint32(aJ+g5)))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = lT
	*(*int32)(unsafe.Add(a, uint32(B+g5))) = am
	g6 = dZ + c
	g7 = d1 + 1
	bg = dZ
	cZ = d2
ci:
	g8 = g6 - bg
	g9 = -1
	bP = Fn708(m, bg, g8, ac, g, g9, 1)
	a = m.M
	if bP == g9 {
		d4 = g8
		hc = bg
		hd = cZ
		goto cj
	}
	if bP == 0 {
		goto ck
	}
	base.MemoryCopy(m, cZ, bg, bP)
ck:
	ha = cZ + bP
	d3 = bg + bP + g
	hb = g7 + -1
	if 1 < hb {
		g7 = hb
		bg = d3
		cZ = ha
		goto ci
	}
	d4 = g6 - d3
	hc = d3
	hd = ha
cj:
	if d4 == 0 {
		b = B
		goto a
	}
	base.MemoryCopy(m, hd, hc, d4)
	b = B
	goto a
bz:
	if g != 1 {
		goto cl
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	is = 0
	if D&3 == is {
		goto ae
	}
	if c == 0 {
		goto ae
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if mF != i&255 {
		goto cm
	}
	bm = D
	bn = c
o:
	dd = bm
	iE = bn
cn:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if mL != i&255 {
		goto co
	}
	ei = dd
cp:
	if ei == 0 {
		goto cq
	}
	ej = D + c
	if j == 1 {
		ci = j
		goto af
	}
	ek = 1
	bo = ei
cr:
	cb = bo + 1
	ar = ej - cb
	iG = 0
	if cb&3 == iG {
		goto ag
	}
	if ar == 0 {
		goto ag
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if mM != i&255 {
		goto cs
	}
	bp = cb
	bq = ar
p:
	dg = bp
	iR = bq
ct:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if mS != i&255 {
		goto cu
	}
	eo = dg
cv:
	if eo != 0 {
		goto cw
	}
	ci = ek
af:
	iU = d + -1
	mT = base.I32_div_s(c^2147483647, ci)
	if iU <= mT {
		goto cx
	}
	mU = 0
	mV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, mV, 16900385)
	a = m.M
	b = mU
	goto a
bA:
	hZ = l0 + 20
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = -1
	h2 = Fn708(m, h0, c, ac, g, h1, 1)
	a = m.M
	if h2 != h1 {
		goto cy
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < S {
		goto cz
	}
	mo = 0
	mp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mp, 16907705)
	a = m.M
	b = mo
	goto a
D:
	d8 = 0
	goto bE
e:
	if an == 0 {
		goto D
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if lY == r&255 {
		d7 = O
		c1 = P
		goto ah
	}
	if uint32(P) < 4 {
		d7 = O
		c1 = P
		goto ah
	}
	c0 = O
	d5 = P
cA:
	lZ = *(*int32)(unsafe.Add(a, uint32(c0)))
	ho = lZ ^ r&255*16843009
	hp = -2139062144
	if (16843008-ho|ho)&hp != hp {
		bh = c0
		bi = d5
		goto m
	}
	hq = c0 + 4
	d6 = d5 + -4
	if 3 < uint32(d6) {
		c0 = hq
		d5 = d6
		goto cA
	}
	d7 = hq
	c1 = d6
ah:
	if c1 == 0 {
		goto D
	}
	bh = d7
	bi = c1
	goto m
Z:
	an = base.B2i32(c != hf)
	O = C
	P = c
	goto e
bB:
	bQ = c + -1
	hg = 0
	hh = base.B2i32(bQ != hg)
	bR = C + 1
	if bR&3 == hg {
		an = hh
		O = bR
		P = bQ
		goto e
	}
	if bQ == 0 {
		an = hh
		O = bR
		P = bQ
		goto e
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if lV == r&255 {
		bh = bR
		bi = bQ
		goto m
	}
	bS = c + -2
	hi = 0
	hj = base.B2i32(bS != hi)
	bT = C + 2
	if bT&3 == hi {
		an = hj
		O = bT
		P = bS
		goto e
	}
	if bS == 0 {
		an = hj
		O = bT
		P = bS
		goto e
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if lW == r&255 {
		bh = bT
		bi = bS
		goto m
	}
	bU = c + -3
	hk = 0
	hl = base.B2i32(bU != hk)
	hm = 3
	bV = C + hm
	if bV&hm == hk {
		an = hl
		O = bV
		P = bU
		goto e
	}
	if bU == 0 {
		an = hl
		O = bV
		P = bU
		goto e
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if lX == r&255 {
		bh = bV
		bi = bU
		goto m
	}
	hn = c + -4
	an = base.B2i32(hn != 0)
	O = C + 4
	P = hn
	goto e
bD:
	hs = hr + -1
	if hs != 0 {
		c2 = c2 + 1
		hr = hs
		goto bC
	}
	goto D
bF:
	if e != 0 {
		goto cB
	}
	b = 0
	goto a
bG:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = c3
	if -1 < c {
		goto cC
	}
	l5 = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, l6, 16907759)
	a = m.M
	aL = l5
E:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aL
	if aL != 0 {
		goto cD
	}
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		b = c3
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	if hy != 0 {
		b = c3
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = c3
	goto a
cC:
	if c == 0 {
		aL = 20268832
		goto E
	}
	if !(uint32(c) < 2147483631) {
		l7 = 0
		l8 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, l8, 16928966)
		a = m.M
		aL = l7
		goto E
	}
	aK = Fn2372(m, c+17)
	a = m.M
	if aK == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = 20154224
	ht = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < ht {
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ht + 1
cF:
	Fn2197(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = c
	l9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+c+16))) = uint8(l9)
	hv = aK
cG:
	hw = hv
cH:
	aL = hw
	goto E
cE:
	hu = Fn4137(m)
	a = m.M
	if hu != 0 {
		hv = hu
		goto cG
	}
	hw = 0
	goto cH
cD:
	hz = 16
	d9 = aL + hz
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d9
	*(*int32)(unsafe.Add(a, uint32(e+hz))) = d9
	hA = 8
	ma = *(*int32)(unsafe.Add(a, uint32(aL+hA)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ma
	*(*int32)(unsafe.Add(a, uint32(e+hA))) = c
	if c == 0 {
		b = e
		goto a
	}
	if C == 0 {
		b = e
		goto a
	}
	if c == 0 {
		b = e
		goto a
	}
	base.MemoryCopy(m, d9, C, c)
	b = e
	goto a
cB:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = c4
	if -1 < c {
		goto cI
	}
	mb = 0
	mc = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mc, 16907759)
	a = m.M
	aN = mb
F:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aN
	if aN != 0 {
		goto cJ
	}
	hF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hF {
		b = c4
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hG
	if hG != 0 {
		b = c4
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = c4
	goto a
cI:
	if c == 0 {
		aN = 20268832
		goto F
	}
	if !(uint32(c) < 2147483631) {
		md = 0
		me = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, me, 16928966)
		a = m.M
		aN = md
		goto F
	}
	aM = Fn2372(m, c+17)
	a = m.M
	if aM == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = 20154224
	hB = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < hB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = hB + 1
cL:
	Fn2197(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = c
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+c+16))) = uint8(mf)
	hD = aM
cM:
	hE = hD
cN:
	aN = hE
	goto F
cK:
	hC = Fn4137(m)
	a = m.M
	if hC != 0 {
		hD = hC
		goto cM
	}
	hE = 0
	goto cN
cJ:
	hH = 16
	bW = aN + hH
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bW
	*(*int32)(unsafe.Add(a, uint32(e+hH))) = bW
	hI = 8
	mg = *(*int32)(unsafe.Add(a, uint32(aN+hI)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = mg
	*(*int32)(unsafe.Add(a, uint32(e+hI))) = c
	if c == 0 {
		goto cO
	}
	base.MemoryCopy(m, bW, C, c)
cO:
	hJ = bW + (d8 - C)
	*(*uint8)(unsafe.Add(a, uint32(hJ))) = uint8(he)
	if !(2 <= uint32(j)) {
		b = e
		goto a
	}
	hK = j + 1
	bj = hJ
cP:
	bX = bj + 1
	ao = bW + c - bX
	hL = 0
	if bX&3 == hL {
		goto ai
	}
	if ao == 0 {
		goto ai
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if mh != r&255 {
		goto cQ
	}
	bk = bX
	bl = ao
q:
	c7 = bk
	hW = bl
cR:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if mn != r&255 {
		goto cS
	}
	c8 = c7
cT:
	if c8 != 0 {
		goto cU
	}
	b = e
	goto a
cV:
	b = e
	goto a
cU:
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(he)
	hY = hK + -1
	if 2 < hY {
		hK = hY
		bj = c8
		goto cP
	}
	goto cV
G:
	c8 = 0
	goto cT
f:
	if ap == 0 {
		goto G
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ml == r&255 {
		ec = Q
		c6 = R
		goto aj
	}
	if uint32(R) < 4 {
		ec = Q
		c6 = R
		goto aj
	}
	c5 = Q
	ea = R
cW:
	mm = *(*int32)(unsafe.Add(a, uint32(c5)))
	hT = mm ^ r&255*16843009
	hU = -2139062144
	if (16843008-hT|hT)&hU != hU {
		bk = c5
		bl = ea
		goto q
	}
	hV = c5 + 4
	eb = ea + -4
	if 3 < uint32(eb) {
		c5 = hV
		ea = eb
		goto cW
	}
	ec = hV
	c6 = eb
aj:
	if c6 == 0 {
		goto G
	}
	bk = ec
	bl = c6
	goto q
ai:
	ap = base.B2i32(ao != hL)
	Q = bX
	R = ao
	goto f
cQ:
	bY = ao + -1
	hM = 0
	hN = base.B2i32(bY != hM)
	bZ = bj + 2
	if bZ&3 == hM {
		ap = hN
		Q = bZ
		R = bY
		goto f
	}
	if bY == 0 {
		ap = hN
		Q = bZ
		R = bY
		goto f
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if mi == r&255 {
		bk = bZ
		bl = bY
		goto q
	}
	b0 = ao + -2
	hO = 0
	hP = base.B2i32(b0 != hO)
	j7 = 3
	b1 = bj + j7
	if b1&j7 == hO {
		ap = hP
		Q = b1
		R = b0
		goto f
	}
	if b0 == 0 {
		ap = hP
		Q = b1
		R = b0
		goto f
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if mj == r&255 {
		bk = b1
		bl = b0
		goto q
	}
	b2 = ao + -3
	hQ = 0
	hR = base.B2i32(b2 != hQ)
	b3 = bj + 4
	if b3&3 == hQ {
		ap = hR
		Q = b3
		R = b2
		goto f
	}
	if b2 == 0 {
		ap = hR
		Q = b3
		R = b2
		goto f
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if mk == r&255 {
		bk = b3
		bl = b2
		goto q
	}
	hS = ao + -4
	ap = base.B2i32(hS != 0)
	Q = bj + 5
	R = hS
	goto f
cS:
	hX = hW + -1
	if hX != 0 {
		c7 = c7 + 1
		hW = hX
		goto cR
	}
	goto G
cy:
	if -1 < c {
		goto cX
	}
	mw = 0
	mx = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mx, 16907705)
	a = m.M
	b = mw
	goto a
cz:
	h3 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	s = Fn2147(m, 20152128)
	a = m.M
	if s == 0 {
		b = 0
		goto a
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(s+24))) = c9
	if -1 < S {
		goto cY
	}
	mq = 0
	mr = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mr, 16907759)
	a = m.M
	aP = mq
H:
	*(*int32)(unsafe.Add(a, uint32(s+28))) = aP
	if aP != 0 {
		goto cZ
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h8 {
		b = c9
		goto a
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h9
	if h9 != 0 {
		b = c9
		goto a
	}
	Fn2144(m, s)
	a = m.M
	b = c9
	goto a
cY:
	if S == 0 {
		aP = 20268832
		goto H
	}
	if !(uint32(S) < 2147483631) {
		ms = 0
		mt = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, mt, 16928966)
		a = m.M
		aP = ms
		goto H
	}
	aO = Fn2372(m, S+17)
	a = m.M
	if aO == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = 20154224
	h4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < h4 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h4 + 1
c1:
	Fn2197(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = S
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+S+16))) = uint8(mu)
	h6 = aO
c2:
	h7 = h6
c3:
	aP = h7
	goto H
c0:
	h5 = Fn4137(m)
	a = m.M
	if h5 != 0 {
		h6 = h5
		goto c2
	}
	h7 = 0
	goto c3
cZ:
	ia = 16
	ed = aP + ia
	*(*int32)(unsafe.Add(a, uint32(s+20))) = ed
	*(*int32)(unsafe.Add(a, uint32(s+ia))) = ed
	ib = 8
	mv = *(*int32)(unsafe.Add(a, uint32(aP+ib)))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = mv
	*(*int32)(unsafe.Add(a, uint32(s+ib))) = S
	if S == 0 {
		b = s
		goto a
	}
	if h3 == 0 {
		b = s
		goto a
	}
	if S == 0 {
		b = s
		goto a
	}
	base.MemoryCopy(m, ed, h3, S)
	b = s
	goto a
cX:
	x = Fn2147(m, 20152128)
	a = m.M
	if x == 0 {
		b = 0
		goto a
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(x+24))) = da
	if -1 < c {
		goto c4
	}
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mz, 16907759)
	a = m.M
	aR = my
I:
	*(*int32)(unsafe.Add(a, uint32(x+28))) = aR
	if aR != 0 {
		goto c5
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		b = da
		goto a
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		b = da
		goto a
	}
	Fn2144(m, x)
	a = m.M
	b = da
	goto a
c4:
	if c == 0 {
		aR = 20268832
		goto I
	}
	if !(uint32(c) < 2147483631) {
		mA = 0
		mB = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, mB, 16928966)
		a = m.M
		aR = mA
		goto I
	}
	aQ = Fn2372(m, c+17)
	a = m.M
	if aQ == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = 20154224
	ic = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < ic {
		goto c7
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ic + 1
c7:
	Fn2197(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = c
	mC = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+c+16))) = uint8(mC)
	ie = aQ
c8:
	ig = ie
c9:
	aR = ig
	goto I
c6:
	id = Fn4137(m)
	a = m.M
	if id != 0 {
		ie = id
		goto c8
	}
	ig = 0
	goto c9
c5:
	ij = 16
	b4 = aR + ij
	*(*int32)(unsafe.Add(a, uint32(x+20))) = b4
	*(*int32)(unsafe.Add(a, uint32(x+ij))) = b4
	ik = 8
	mD = *(*int32)(unsafe.Add(a, uint32(aR+ik)))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = mD
	*(*int32)(unsafe.Add(a, uint32(x+ik))) = c
	if c == 0 {
		goto da
	}
	base.MemoryCopy(m, b4, h0, c)
da:
	il = b4 + h2
	mE = base.B2i32(g == 0)
	if g == 0 {
		goto db
	}
	base.MemoryCopy(m, il, k, g)
db:
	if !(2 <= uint32(j)) {
		b = x
		goto a
	}
	im = j + 1
	in = il
dc:
	ee = in + g
	io = -1
	ip = Fn708(m, ee, b4+c-ee, ac, g, io, 1)
	a = m.M
	if ip != io {
		goto dd
	}
	b = x
	goto a
de:
	b = x
	goto a
dd:
	iq = ee + ip
	if g == 0 {
		goto df
	}
	base.MemoryCopy(m, iq, k, g)
df:
	ir = im + -1
	if 2 < ir {
		im = ir
		in = iq
		goto dc
	}
	goto de
cq:
	u = Fn2147(m, 20152128)
	a = m.M
	if u != 0 {
		goto dg
	}
	b = 0
	goto a
cl:
	jo = 0
	if c < jo {
		goto dh
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dl = 0
	dm = Fn708(m, ex, c, ac, g, j, dl)
	a = m.M
	nb = base.B2i32(dl < dm)
	if dl < dm {
		goto di
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < Z {
		goto dj
	}
dh:
	nc = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, nc, 16907705)
	a = m.M
	b = jo
	goto a
J:
	ei = 0
	goto cp
g:
	if aq == 0 {
		goto J
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if mJ == i&255 {
		eh = T
		dc = U
		goto ak
	}
	if uint32(U) < 4 {
		eh = T
		dc = U
		goto ak
	}
	db = T
	ef = U
dk:
	mK = *(*int32)(unsafe.Add(a, uint32(db)))
	iB = mK ^ i&255*16843009
	iC = -2139062144
	if (16843008-iB|iB)&iC != iC {
		bm = db
		bn = ef
		goto o
	}
	iD = db + 4
	eg = ef + -4
	if 3 < uint32(eg) {
		db = iD
		ef = eg
		goto dk
	}
	eh = iD
	dc = eg
ak:
	if dc == 0 {
		goto J
	}
	bm = eh
	bn = dc
	goto o
ae:
	aq = base.B2i32(c != is)
	T = D
	U = c
	goto g
cm:
	b5 = c + -1
	it = 0
	iu = base.B2i32(b5 != it)
	b6 = D + 1
	if b6&3 == it {
		aq = iu
		T = b6
		U = b5
		goto g
	}
	if b5 == 0 {
		aq = iu
		T = b6
		U = b5
		goto g
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if mG == i&255 {
		bm = b6
		bn = b5
		goto o
	}
	b7 = c + -2
	iv = 0
	iw = base.B2i32(b7 != iv)
	b8 = D + 2
	if b8&3 == iv {
		aq = iw
		T = b8
		U = b7
		goto g
	}
	if b7 == 0 {
		aq = iw
		T = b8
		U = b7
		goto g
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if mH == i&255 {
		bm = b8
		bn = b7
		goto o
	}
	b9 = c + -3
	ix = 0
	iy = base.B2i32(b9 != ix)
	iz = 3
	ca = D + iz
	if ca&iz == ix {
		aq = iy
		T = ca
		U = b9
		goto g
	}
	if b9 == 0 {
		aq = iy
		T = ca
		U = b9
		goto g
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if mI == i&255 {
		bm = ca
		bn = b9
		goto o
	}
	iA = c + -4
	aq = base.B2i32(iA != 0)
	T = D + 4
	U = iA
	goto g
co:
	iF = iE + -1
	if iF != 0 {
		dd = dd + 1
		iE = iF
		goto cn
	}
	goto J
dl:
	ci = j
	goto af
cw:
	iT = ek + 1
	if j != iT {
		ek = iT
		bo = eo
		goto cr
	}
	goto dl
K:
	eo = 0
	goto cv
h:
	if as == 0 {
		goto K
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if mQ == i&255 {
		en = V
		df = W
		goto al
	}
	if uint32(W) < 4 {
		en = V
		df = W
		goto al
	}
	de = V
	el = W
dm:
	mR = *(*int32)(unsafe.Add(a, uint32(de)))
	iO = mR ^ i&255*16843009
	iP = -2139062144
	if (16843008-iO|iO)&iP != iP {
		bp = de
		bq = el
		goto p
	}
	iQ = de + 4
	em = el + -4
	if 3 < uint32(em) {
		de = iQ
		el = em
		goto dm
	}
	en = iQ
	df = em
al:
	if df == 0 {
		goto K
	}
	bp = en
	bq = df
	goto p
ag:
	as = base.B2i32(ar != iG)
	V = cb
	W = ar
	goto h
cs:
	cc = ar + -1
	iH = 0
	iI = base.B2i32(cc != iH)
	cd = bo + 2
	if cd&3 == iH {
		as = iI
		V = cd
		W = cc
		goto h
	}
	if cc == 0 {
		as = iI
		V = cd
		W = cc
		goto h
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if mN == i&255 {
		bp = cd
		bq = cc
		goto p
	}
	ce = ar + -2
	iJ = 0
	iK = base.B2i32(ce != iJ)
	j8 = 3
	cf = bo + j8
	if cf&j8 == iJ {
		as = iK
		V = cf
		W = ce
		goto h
	}
	if ce == 0 {
		as = iK
		V = cf
		W = ce
		goto h
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if mO == i&255 {
		bp = cf
		bq = ce
		goto p
	}
	cg = ar + -3
	iL = 0
	iM = base.B2i32(cg != iL)
	ch = bo + 4
	if ch&3 == iL {
		as = iM
		V = ch
		W = cg
		goto h
	}
	if cg == 0 {
		as = iM
		V = ch
		W = cg
		goto h
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if mP == i&255 {
		bp = ch
		bq = cg
		goto p
	}
	iN = ar + -4
	as = base.B2i32(iN != 0)
	V = bo + 5
	W = iN
	goto h
cu:
	iS = iR + -1
	if iS != 0 {
		dg = dg + 1
		iR = iS
		goto ct
	}
	goto K
cx:
	at = ci*iU + c
	if !(-1 < at) {
		mW = 0
		mX = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, mX, 16907705)
		a = m.M
		b = mW
		goto a
	}
	E = Fn2147(m, 20152128)
	a = m.M
	if E == 0 {
		b = 0
		goto a
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(E+24))) = dh
	if -1 < at {
		goto dn
	}
	mY = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, mZ, 16907759)
	a = m.M
	aT = mY
L:
	*(*int32)(unsafe.Add(a, uint32(E+28))) = aT
	if aT != 0 {
		goto do
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iZ {
		b = dh
		goto a
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i0
	if i0 != 0 {
		b = dh
		goto a
	}
	Fn2144(m, E)
	a = m.M
	b = dh
	goto a
dn:
	if at == 0 {
		aT = 20268832
		goto L
	}
	if !(uint32(at) < 2147483631) {
		m0 = 0
		m1 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, m1, 16928966)
		a = m.M
		aT = m0
		goto L
	}
	aS = Fn2372(m, at+17)
	a = m.M
	if aS == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = 20154224
	iV = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < iV {
		goto dq
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = iV + 1
dq:
	Fn2197(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = at
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+at+16))) = uint8(m2)
	iX = aS
dr:
	iY = iX
ds:
	aT = iY
	goto L
dp:
	iW = Fn4137(m)
	a = m.M
	if iW != 0 {
		iX = iW
		goto dr
	}
	iY = 0
	goto ds
do:
	i1 = 16
	ep = aT + i1
	*(*int32)(unsafe.Add(a, uint32(E+20))) = ep
	*(*int32)(unsafe.Add(a, uint32(E+i1))) = ep
	i2 = 8
	m3 = *(*int32)(unsafe.Add(a, uint32(aT+i2)))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = m3
	*(*int32)(unsafe.Add(a, uint32(E+i2))) = at
	cj = ep
	i3 = ci + 1
	l = D
dt:
	af = ej - l
	i4 = 0
	if l&3 == i4 {
		goto am
	}
	if af == 0 {
		goto am
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if m4 != i&255 {
		goto du
	}
	br = l
	bs = af
r:
	dk = br
	jg = bs
dv:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if na != i&255 {
		goto dw
	}
	cq = dk
dx:
	if cq == 0 {
		jm = cj
		ew = af
		jn = l
		goto dy
	}
	if cq != l {
		goto dz
	}
	eu = cj
	ji = l
dA:
	if d == 0 {
		goto dB
	}
	base.MemoryCopy(m, eu, k, d)
dB:
	jj = eu + d
	jk = 1
	ev = ji + jk
	jl = i3 + -1
	if jk < jl {
		cj = jj
		i3 = jl
		l = ev
		goto dt
	}
	jm = jj
	ew = ej - ev
	jn = ev
dy:
	if ew != 0 {
		goto dC
	}
	b = E
	goto a
M:
	cq = 0
	goto dx
i:
	if au == 0 {
		goto M
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if m8 == i&255 {
		es = X
		dj = Y
		goto an
	}
	if uint32(Y) < 4 {
		es = X
		dj = Y
		goto an
	}
	di = X
	eq = Y
dD:
	m9 = *(*int32)(unsafe.Add(a, uint32(di)))
	jd = m9 ^ i&255*16843009
	je = -2139062144
	if (16843008-jd|jd)&je != je {
		br = di
		bs = eq
		goto r
	}
	jf = di + 4
	er = eq + -4
	if 3 < uint32(er) {
		di = jf
		eq = er
		goto dD
	}
	es = jf
	dj = er
an:
	if dj == 0 {
		goto M
	}
	br = es
	bs = dj
	goto r
am:
	au = base.B2i32(af != i4)
	X = l
	Y = af
	goto i
du:
	ck = af + -1
	i5 = 0
	i6 = base.B2i32(ck != i5)
	cl = l + 1
	if cl&3 == i5 {
		au = i6
		X = cl
		Y = ck
		goto i
	}
	if ck == 0 {
		au = i6
		X = cl
		Y = ck
		goto i
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if m5 == i&255 {
		br = cl
		bs = ck
		goto r
	}
	cm = af + -2
	i7 = 0
	i8 = base.B2i32(cm != i7)
	cn = l + 2
	if cn&3 == i7 {
		au = i8
		X = cn
		Y = cm
		goto i
	}
	if cm == 0 {
		au = i8
		X = cn
		Y = cm
		goto i
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if m6 == i&255 {
		br = cn
		bs = cm
		goto r
	}
	co = af + -3
	i9 = 0
	ja = base.B2i32(co != i9)
	jb = 3
	cp = l + jb
	if cp&jb == i9 {
		au = ja
		X = cp
		Y = co
		goto i
	}
	if co == 0 {
		au = ja
		X = cp
		Y = co
		goto i
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if m7 == i&255 {
		br = cp
		bs = co
		goto r
	}
	jc = af + -4
	au = base.B2i32(jc != 0)
	X = l + 4
	Y = jc
	goto i
dw:
	jh = jg + -1
	if jh != 0 {
		dk = dk + 1
		jg = jh
		goto dv
	}
	goto M
dz:
	et = cq - l
	if et == 0 {
		goto dE
	}
	base.MemoryCopy(m, cj, l, et)
dE:
	eu = cj + et
	ji = cq
	goto dA
dC:
	base.MemoryCopy(m, jm, jn, ew)
	b = E
	goto a
di:
	jy = d - g
	if dl < dm {
		goto dF
	}
	do = 0
dG:
	nj = base.I32_div_u_s(c^2147483647, do)
	if jy <= nj {
		goto dH
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, nl, 16900385)
	a = m.M
	b = nk
	goto a
dj:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn2147(m, 20152128)
	a = m.M
	if t == 0 {
		b = 0
		goto a
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(t+24))) = dn
	if -1 < Z {
		goto dI
	}
	nd = 0
	ne = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ne, 16907759)
	a = m.M
	aV = nd
N:
	*(*int32)(unsafe.Add(a, uint32(t+28))) = aV
	if aV != 0 {
		goto dJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ju {
		b = dn
		goto a
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jv
	if jv != 0 {
		b = dn
		goto a
	}
	Fn2144(m, t)
	a = m.M
	b = dn
	goto a
dI:
	if Z == 0 {
		aV = 20268832
		goto N
	}
	if !(uint32(Z) < 2147483631) {
		nf = 0
		ng = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ng, 16928966)
		a = m.M
		aV = nf
		goto N
	}
	aU = Fn2372(m, Z+17)
	a = m.M
	if aU == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = 20154224
	jq = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < jq {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = jq + 1
dL:
	Fn2197(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = Z
	nh = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+Z+16))) = uint8(nh)
	js = aU
dM:
	jt = js
dN:
	aV = jt
	goto N
dK:
	jr = Fn4137(m)
	a = m.M
	if jr != 0 {
		js = jr
		goto dM
	}
	jt = 0
	goto dN
dJ:
	jw = 16
	ey = aV + jw
	*(*int32)(unsafe.Add(a, uint32(t+20))) = ey
	*(*int32)(unsafe.Add(a, uint32(t+jw))) = ey
	jx = 8
	ni = *(*int32)(unsafe.Add(a, uint32(aV+jx)))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ni
	*(*int32)(unsafe.Add(a, uint32(t+jx))) = Z
	if Z == 0 {
		b = t
		goto a
	}
	if jp == 0 {
		b = t
		goto a
	}
	if Z == 0 {
		b = t
		goto a
	}
	base.MemoryCopy(m, ey, jp, Z)
	b = t
	goto a
dH:
	av = do*jy + c
	if -1 < av {
		goto dO
	}
	nm = 0
	nn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, nn, 16907705)
	a = m.M
	b = nm
	goto a
dF:
	do = dm
	goto dG
dO:
	F = Fn2147(m, 20152128)
	a = m.M
	if F == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F+24))) = 0
	if -1 < av {
		goto dP
	}
	no = 0
	np = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, np, 16907759)
	a = m.M
	aX = no
O:
	*(*int32)(unsafe.Add(a, uint32(F+28))) = aX
	if aX != 0 {
		goto dQ
	}
	jD = *(*int32)(unsafe.Add(a, uint32(F)))
	if jD <= 1073741823 {
		goto dR
	}
	b = 0
	goto a
dP:
	if av == 0 {
		aX = 20268832
		goto O
	}
	if !(uint32(av) < 2147483631) {
		nq = 0
		nr = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, nr, 16928966)
		a = m.M
		aX = nq
		goto O
	}
	aW = Fn2372(m, av+17)
	a = m.M
	if aW == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = 20154224
	jz = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < jz {
		goto dT
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = jz + 1
dT:
	Fn2197(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = av
	ns = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+av+16))) = uint8(ns)
	jB = aW
dU:
	jC = jB
dV:
	aX = jC
	goto O
dS:
	jA = Fn4137(m)
	a = m.M
	if jA != 0 {
		jB = jA
		goto dU
	}
	jC = 0
	goto dV
dQ:
	jF = 16
	ez = aX + jF
	*(*int32)(unsafe.Add(a, uint32(F+20))) = ez
	*(*int32)(unsafe.Add(a, uint32(F+jF))) = ez
	jG = 8
	nt = *(*int32)(unsafe.Add(a, uint32(aX+jG)))
	*(*int32)(unsafe.Add(a, uint32(F+12))) = nt
	*(*int32)(unsafe.Add(a, uint32(F+jG))) = av
	jH = ex + c
	jI = do + 1
	cr = ez
	aY = ex
dW:
	jJ = jH - aY
	jK = 1
	cs = Fn708(m, aY, jJ, ac, g, -1, jK)
	a = m.M
	switch cs + jK {
	case 0:
		jO = cr
		jP = aY
		eC = jJ
		goto dX
	case 1:
		eA = cr
		jL = aY
		goto dY
	default:
	}
	if cs == 0 {
		goto dZ
	}
	base.MemoryCopy(m, cr, aY, cs)
dZ:
	eA = cr + cs
	jL = aY + cs
dY:
	if d == 0 {
		goto d0
	}
	base.MemoryCopy(m, eA, k, d)
d0:
	jM = eA + d
	eB = jL + g
	jN = jI + -1
	if 1 < uint32(jN) {
		jI = jN
		cr = jM
		aY = eB
		goto dW
	}
	jO = jM
	jP = eB
	eC = jH - eB
dX:
	if eC == 0 {
		b = F
		goto a
	}
	base.MemoryCopy(m, jO, jP, eC)
	b = F
	goto a
dR:
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jE
	if jE != 0 {
		b = 0
		goto a
	}
	Fn2144(m, F)
	a = m.M
	b = 0
	goto a
dg:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(u+24))) = dp
	if -1 < c {
		goto d1
	}
	nu = 0
	nv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, nv, 16907759)
	a = m.M
	a0 = nu
P:
	*(*int32)(unsafe.Add(a, uint32(u+28))) = a0
	if a0 != 0 {
		goto d2
	}
	jU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jU {
		b = dp
		goto a
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jV
	if jV != 0 {
		b = dp
		goto a
	}
	Fn2144(m, u)
	a = m.M
	b = dp
	goto a
d1:
	if c == 0 {
		a0 = 20268832
		goto P
	}
	if !(uint32(c) < 2147483631) {
		nw = 0
		nx = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, nx, 16928966)
		a = m.M
		a0 = nw
		goto P
	}
	aZ = Fn2372(m, c+17)
	a = m.M
	if aZ == 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = 20154224
	jQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < jQ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = jQ + 1
d4:
	Fn2197(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = c
	ny = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+c+16))) = uint8(ny)
	jS = aZ
d5:
	jT = jS
d6:
	a0 = jT
	goto P
d3:
	jR = Fn4137(m)
	a = m.M
	if jR != 0 {
		jS = jR
		goto d5
	}
	jT = 0
	goto d6
d2:
	jW = 16
	eD = a0 + jW
	*(*int32)(unsafe.Add(a, uint32(u+20))) = eD
	*(*int32)(unsafe.Add(a, uint32(u+jW))) = eD
	jX = 8
	nz = *(*int32)(unsafe.Add(a, uint32(a0+jX)))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = nz
	*(*int32)(unsafe.Add(a, uint32(u+jX))) = c
	if c == 0 {
		b = u
		goto a
	}
	if D == 0 {
		b = u
		goto a
	}
	if c == 0 {
		b = u
		goto a
	}
	base.MemoryCopy(m, eD, D, c)
	b = u
	goto a
by:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(v+24))) = dq
	if -1 < c {
		goto d7
	}
	nA = 0
	nB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, nB, 16907759)
	a = m.M
	a2 = nA
Q:
	*(*int32)(unsafe.Add(a, uint32(v+28))) = a2
	if a2 != 0 {
		goto d8
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j2 {
		b = dq
		goto a
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j3
	if j3 != 0 {
		b = dq
		goto a
	}
	Fn2144(m, v)
	a = m.M
	b = dq
	goto a
d7:
	if c == 0 {
		a2 = 20268832
		goto Q
	}
	if !(uint32(c) < 2147483631) {
		nC = 0
		nD = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, nD, 16928966)
		a = m.M
		a2 = nC
		goto Q
	}
	a1 = Fn2372(m, c+17)
	a = m.M
	if a1 == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(a1+4))) = 20154224
	jY = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < jY {
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = jY + 1
ea:
	Fn2197(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = c
	nE = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+c+16))) = uint8(nE)
	j0 = a1
eb:
	j1 = j0
ec:
	a2 = j1
	goto Q
d9:
	jZ = Fn4137(m)
	a = m.M
	if jZ != 0 {
		j0 = jZ
		goto eb
	}
	j1 = 0
	goto ec
d8:
	j4 = 16
	eE = a2 + j4
	*(*int32)(unsafe.Add(a, uint32(v+20))) = eE
	*(*int32)(unsafe.Add(a, uint32(v+j4))) = eE
	j5 = 8
	nF = *(*int32)(unsafe.Add(a, uint32(a2+j5)))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = nF
	*(*int32)(unsafe.Add(a, uint32(v+j5))) = c
	if c == 0 {
		b = v
		goto a
	}
	if z == 0 {
		b = v
		goto a
	}
	if c == 0 {
		b = v
		goto a
	}
	base.MemoryCopy(m, eE, z, c)
	b = v
	goto a
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var nU, b, nV, bs, eQ, nW, nX, nY, nZ, n0, n1, eR, bt, bu, n2, cy int32
	var cz, eS, eT, cA, eU, n3, eV, aV, E, cB, cC, eW, eX, n4, n5, n6 int32
	var bv, eY, bw, eZ, e0, n7, n8, e1, e2, F, cD, n9, af, cE, e3, cF int32
	var e4, oa, e5, cG, e6, cH, e7, cI, e8, ob, e9, cJ, fa, oc, od, aw int32
	var fb, V, cK, cL, cM, fc, oe, of, og, oh, fd, fe, ff, oi, aW, oj int32
	var bx, by, ok, ol, fg, ag, fh, cN, fi, fj, fk, bz, om, on, cO, fl int32
	var fm, fn, fo, fp, fq, cP, fr, oo, fs, op, bA, bB, f, e, ft, oq int32
	var fu, i, fv, fw, fx, fy, cQ, fz, or, fA, os, cR, ot, ah, cS, ou int32
	var ov, ow, fB, fC, bC, ax, ox, fD, fE, oy, fF, oz, fG, fH, oA, fI int32
	var fJ, fK, oB, oC, G, fL, oD, fM, oE, fN, oF, cT, fO, oG, fP, oH int32
	var oI, fQ, oJ, aX, oK, bD, bE, oL, oM, fR, ai, fS, cU, fT, fU, fV int32
	var bF, oN, oO, cV, fW, fX, fY, fZ, f0, f1, cW, f2, oP, f3, oQ, bG int32
	var f4, j, bH, cX, H, f5, f6, f7, f8, f9, cY, cZ, c0, k, ga, oR int32
	var oS, oT, oU, oV, gb, gc, oW, gd, c1, ge, gf, c2, gg, gh, oX, gi int32
	var gj, oY, gk, oZ, c3, gl, W, gm, o0, gn, c4, gp, gq, c5, gr, gs int32
	var o1, gt, gu, o2, gv, o3, c6, gw, X, gx, aY, gy, bI, bJ, o4, o5 int32
	var gz, q, gA, gB, gC, o6, gD, gE, gF, gG, gH, c7, gI, o7, gJ, o8 int32
	var Y, gK, gL, gM, gN, gO, aZ, gP, c8, r, gQ, o9, gR, c9, gS, gT int32
	var da, gU, gV, pa, gW, gX, pb, gY, pc, db, gZ, g0, pd, g1, dc, g2 int32
	var g3, dd, g4, g5, pe, g6, g7, pf, g8, pg, de, g9, g, ph, df, pi int32
	var pj, pk, dg, ha, pl, hb, dh, hc, hd, di, he, hf, pm, hg, hh, pn int32
	var hi, po, dj, hj, hk, pp, hl, dk, hm, hn, dl, ho, hp, pq, hq, hr int32
	var pr, hs, ps, dm, ht, hu, pt, hv, dn, hw, hx, do, hy, hz, pu, hA int32
	var hB, pv, hC, pw, dp, hD, px, py, dq, hE, pz, dr, hF, hG, bK, bL int32
	var pA, pB, hH, s, hI, hJ, hK, pC, hL, hM, hN, hO, hP, ds, hQ, pD int32
	var hR, pE, bM, a0, a1, l, pF, pG, hS, bN, hT, hU, dt, pH, pI, pJ int32
	var pK, pL, bO, hV, hW, bP, bQ, ay, hX, hY, hZ, h0, h1, h2, n, I int32
	var az, h3, h4, h5, Z, a2, du, bR, h6, pM, dv, bS, dw, a3, dx, pN int32
	var h7, h8, bT, h9, ia, ib, bU, ic, bV, bW, id, ie, h, y, t, z int32
	var pO, c, ig, ih, pP, pQ, ii, dy, ij, dz, pR, ik, il, pS, pT, pU int32
	var im, pV, pW, pX, in, io, ip, pY, pZ, p0, iq, dA, ir, is, p1, it int32
	var p2, iu, iv, o, p3, bX, p4, bY, p5, iw, bZ, p6, dB, aA, ix, iy int32
	var iz, iA, dC, iB, iC, iD, dD, iE, iF, p7, a4, iG, p8, p9, qa, qb int32
	var qc, iH, dE, iI, iJ, qd, iK, iL, d, dF, qe, qf, qg, dG, dH, qh int32
	var iM, aB, iN, qi, qj, iO, qk, iP, ql, aC, dI, dJ, qm, aj, dK, qn int32
	var qo, qp, iQ, iR, aD, qq, iS, iT, qr, iU, qs, iV, iW, qt, iX, iY int32
	var iZ, qu, a5, i0, i1, i2, b0, b1, dL, b2, qv, dM, qw, qx, qy, i3 int32
	var i4, qz, a6, dN, i5, i6, b3, dO, dP, qA, ak, dQ, qB, qC, qD, i7 int32
	var i8, aE, qE, i9, ja, qF, jb, qG, jc, jd, qH, je, jf, jg, qI, a7 int32
	var jh, ji, jj, b4, b5, dR, dS, jk, qJ, qK, qL, qM, dT, jl, jm, dU int32
	var jn, dV, qN, a8, qO, jo, jp, aF, qP, jq, jr, qQ, js, qR, jt, ju int32
	var qS, jv, dW, jw, jx, qT, a9, dX, qU, al, dY, qV, qW, qX, jy, jz int32
	var b6, aG, qY, jA, jB, qZ, jC, q0, jD, jE, q1, jF, jG, jH, q2, q3 int32
	var aa, q4, q5, p, q6, b7, q7, b8, q8, jI, b9, q9, dZ, aH, jJ, jK int32
	var jL, jM, d0, jN, jO, jP, d1, jQ, jR, ra, ba, jS, d2, d3, rb, rc int32
	var jT, rd, jU, re, jV, d4, rf, am, d5, rg, rh, ri, jW, jX, ca, aI int32
	var rj, jY, jZ, rk, j0, rl, j1, j2, rm, j3, j4, j5, rn, ro, u, j6 int32
	var rp, j7, rq, j8, rr, j9, A, bb, ka, kb, kc, kd, rs, rt, ke, kf int32
	var J, ru, d6, rv, rw, rx, kg, kh, ry, d7, ki, kj, d8, rz, an, d9 int32
	var rA, rB, rC, kk, kl, cb, aJ, rD, km, kn, rE, ko, rF, kp, kq, rG int32
	var kr, ks, kt, rH, rI, v, ku, rJ, kv, rK, kw, rL, kx, K, bc, ky int32
	var kz, kA, kB, rM, rN, kC, kD, L, rO, ea, rP, rQ, rR, kE, kF, rS int32
	var eb, kG, kH, ec, rT, ao, ed, rU, rV, rW, kI, kJ, cc, aK, rX, kK int32
	var kL, rY, kM, rZ, kN, kO, r0, kP, kQ, kR, r1, r2, w, kS, r3, kT int32
	var r4, kU, r5, kV, N, bd, kW, kX, kY, kZ, r6, r7, k0, k1, O, r8 int32
	var ee, r9, sa, sb, k2, k3, sc, ef, k4, k5, aL, k6, k7, sd, se, sf int32
	var sg, sh, si, k8, eg, eh, sj, k9, la, lb, cd, be, sk, sl, lc, ld int32
	var le, lf, lg, ce, aM, sm, sn, lh, li, lj, lk, so, ll, lm, cf, ln int32
	var sp, lo, sq, lp, sr, lq, ss, st, su, sv, sw, lr, sx, cg, sy, ls int32
	var sz, sA, bf, sB, B, lt, lu, lv, lw, ch, ci, ei, sC, sD, sE, lx int32
	var sF, sG, bg, sH, C, ly, lz, lA, lB, cj, ck, ej, sI, sJ, lC, sK int32
	var sL, sM, sN, sO, ek, sP, ap, el, sQ, sR, sS, lD, lE, cl, aN, sT int32
	var lF, lG, sU, lH, sV, lI, lJ, sW, lK, lL, lM, sX, sY, P, lN, sZ int32
	var lO, s0, lP, lQ, s1, s2, s3, lR, lS, cm, lT, lU, em, s4, bh, s5 int32
	var lV, lW, aO, s6, lX, lY, s7, lZ, s8, l3, l4, s9, l5, en, l6, l7 int32
	var ta, bi, tb, cn, eo, tc, l8, l9, td, te, tf, tg, ep, th, ma, ti int32
	var tj, mb, mc, tk, md, tl, me, mf, mg, eq, Q, tm, tn, er, x, ab int32
	var mh, es, mi, to, tp, tq, mj, et, mk, ml, tr, mm, mn, mo, bj, ts int32
	var tt, tu, mp, eu, mq, mr, tv, ms, mt, mu, mv, ev, mw, ew, ex, mx int32
	var my, mz, mA, ey, ez, ac, mB, mC, mD, tw, aq, mE, tx, ty, mF, tz int32
	var tA, tB, tC, eA, tD, mG, mH, tE, eB, bk, eC, tF, mI, mJ, co, mK int32
	var mL, aP, mM, mN, cp, tG, tH, tI, mO, eD, mP, mQ, tJ, mR, mS, eE int32
	var tK, tL, eF, cq, mT, mU, mV, mW, eG, mX, tM, mY, tN, mZ, D, m0 int32
	var tO, eH, m1, m2, bl, cr, m3, ar, as, tP, tQ, bm, m4, eI, tR, tS int32
	var tT, tU, tV, aQ, tW, tX, tY, tZ, eJ, m5, m6, m7, bn, cs, m8, ad int32
	var t0, m9, t1, na, nb, nc, nd, t2, ne, t3, nf, bo, t4, ng, eK, nh int32
	var t5, eL, t6, ct, ni, nj, nk, t7, t8, t9, ua, ub, nl, uc, eM, ud int32
	var nm, aR, bp, ue, nn, no, uf, ug, np, cu, nq, nr, eN, ns, at, uh int32
	var eO, nt, cv, nu, nv, nw, nx, ny, nz, nA, nB, ui, nC, nD, nE, bq int32
	var br, nF, nG, nH, uj, cw, nI, nJ, nK, nL, uk, ul, um, nM, nN, eP int32
	var un, cx, ae, nO, nP, R, S, nQ, nR, au, av, aS, aT, aU, nS, nT int32
	var uo, up, uq, T, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oh, oq, oA, oB, oU, py, qt, qH, qM, qS, q1, q2, rc, rm, rn, rG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = rH, r0, r1, sg, sv, sW, sX, s2, s9, te, tf, tU, um, uq
	nU = m.G0
	b = nU - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 244
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 240
	nV = m.G0
	bs = nV - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = b + 224
	eQ = 4
	nW = *(*int32)(unsafe.Add(a, uint32(l1+eQ)))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(nW+87))))
	if nX&eQ != 0 {
		goto bM
	}
	nY = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, nZ, 16924329)
	a = m.M
	eR = nY
bN:
	m.G0 = bs + 16
	if eR == 0 {
		T = b
		U = 0
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if bu == 20193232 {
		goto v
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bu+84)))
	if n2&536870912 != 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bu+172)))
	if cy != 0 {
		goto bO
	}
	cz = bu
bP:
	if cz == 20193232 {
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cz+128)))
	if eS != 0 {
		cz = eS
		goto bP
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	uo = 0
	up = *(*int32)(unsafe.Add(a, _consts[2]))
	uq = Fn4103(m, up, 16973271, b+208)
	a = m.M
	T = b
	U = uo
d:
	m.G0 = T + 272
	return U
bM:
	n0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n1 = Fn4230(m, l1, l1+16, n0, 16963719, bs+12, 0)
	a = m.M
	eR = n1
	goto bN
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	E = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cB == 0 {
		goto bQ
	}
	if cB < 1 {
		goto ax
	}
	cC = E + 16
	eW = cB
bR:
	eX = *(*int32)(unsafe.Add(a, uint32(cC)))
	n4 = *(*int32)(unsafe.Add(a, uint32(eX+4)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4+84)))
	if n5 < 0 {
		goto ay
	}
	n6 = m.G0
	bv = n6 - 16
	m.G0 = bv
	eY = Fn2158(m, eX, 20279968, bv+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = e0
	if e0 != 0 {
		goto I
	}
	Fn2144(m, bw)
	a = m.M
I:
	m.G0 = bv + 16
	if eY < 0 {
		goto h
	}
	if eY == 0 {
		goto ay
	}
	n7 = 0
	n8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, n8, 17039227)
	a = m.M
	T = b
	U = n7
	goto d
bO:
	eT = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	if eT < 1 {
		goto aw
	}
	cA = cy + 16
	eU = eT
bS:
	n3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if n3 == 20193232 {
		goto v
	}
	eV = eU + -1
	if eV == 0 {
		goto aw
	}
	cA = cA + 4
	eU = eV
	goto bS
h:
	T = b
	U = 0
	goto d
J:
	ft = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if ft == 20193232 {
		goto bT
	}
	oq = Fn2627(m, ft, 20193232)
	a = m.M
bT:
	fu = 0
	i = Fn1844(m, bt, fu)
	a = m.M
	if i == fu {
		goto bU
	}
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+3836)))
	fx = fw + 4
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cQ = i + -8
	*(*int32)(unsafe.Add(a, uint32(fy))) = cQ
	fz = i + -4
	or = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy | or&3
	fA = fv + 3824
	os = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = os + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fw
	*(*int32)(unsafe.Add(a, uint32(fx))) = cQ
bU:
	if i == 0 {
		au = b
		av = e
		goto f
	}
	cR = 20281524
	ot = m.G0
	ah = ot - 16
	m.G0 = ah
	cS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if cS == 20193232 {
		goto K
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cS+84)))
	if ou&536870912 != 0 {
		goto K
	}
	ov = Fn2627(m, cS, 20193232)
	a = m.M
	if ov != 0 {
		goto K
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	G = 0
i:
	m.G0 = ah + 16
	if G != 0 {
		goto bV
	}
	fL = 0
	oD = *(*int32)(unsafe.Add(a, _consts[0]))
	fM = *(*int32)(unsafe.Add(a, uint32(oD+88)))
	if fM == fL {
		fN = fL
		goto bW
	}
	oE = *(*int32)(unsafe.Add(a, uint32(fM+4)))
	fN = oE
bW:
	if fN != 0 {
		R = b
		S = e
		goto g
	}
	oF = *(*int32)(unsafe.Add(a, uint32(f+144)))
	cT = 0
	fO = base.B2i32(oF == cT)
	oG = *(*int32)(unsafe.Add(a, uint32(f+104)))
	if oG == cT {
		goto bX
	}
	fP = 0
	h = cT
	y = fO
	t = fP
	z = fP
c:
	pO = *(*int32)(unsafe.Add(a, uint32(bB+152)))
	c = m.T0[pO].(func(*base.Module, int32, int32) int32)(m, bB, t)
	a = m.M
	if c != 0 {
		goto bY
	}
	cx = h
az:
	if cx == 0 {
		R = b
		S = e
		goto g
	}
	ae = cx
j:
	nO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nO {
		R = b
		S = e
		goto g
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nP
	if nP != 0 {
		R = b
		S = e
		goto g
	}
	Fn2144(m, ae)
	a = m.M
	R = b
	S = e
g:
	nQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nQ {
		au = R
		av = S
		goto f
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nR
	if nR != 0 {
		au = R
		av = S
		goto f
	}
	Fn2144(m, i)
	a = m.M
	au = R
	av = S
f:
	aS = au
	aT = 0
	aU = av
L:
	nS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nS {
		T = aS
		U = aT
		goto d
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nT
	if nT != 0 {
		T = aS
		U = aT
		goto d
	}
	Fn2144(m, aU)
	a = m.M
	T = aS
	U = aT
	goto d
bQ:
	fe = 20217688
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fe
	ff = 1
	oi = m.G0
	aW = oi - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = b + 176
	oj = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	if by == oj {
		goto bZ
	}
	ok = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6]))) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7]))) = ol + -1
	Fn2197(m, by)
	a = m.M
	ag = by
b0:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = -1
	fh = ff
	cN = ag + 16
	fi = 0
b1:
	fj = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = fj + 4
	fk = 1
	bz = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fi&fk != 0 {
		cO = fk
		goto b2
	}
	om = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(om+85))))
	cO = int32(uint32(on&64) >> 6)
b2:
	fl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fl {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fl + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(cN))) = bz
	fm = fh + -1
	if fm != 0 {
		fh = fm
		cN = cN + 4
		fi = cO
		goto b1
	}
	if cO == 0 {
		bA = ag
		goto aA
	}
	fn = *(*int32)(unsafe.Add(a, _consts[5]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+3836)))
	fp = fo + 4
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cP = ag + -8
	*(*int32)(unsafe.Add(a, uint32(fq))) = cP
	fr = ag + -4
	oo = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq | oo&3
	fs = fn + 3824
	op = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = op + 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fo
	*(*int32)(unsafe.Add(a, uint32(fp))) = cP
	bA = ag
aA:
	m.G0 = aW + 16
	if bA == 0 {
		goto h
	}
	bB = l0
	f = fe
	e = bA
	goto J
ax:
	e2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if e2 < 1 {
		V = l0
		goto M
	}
	F = l0
	cD = 0
b4:
	n9 = *(*int32)(unsafe.Add(a, uint32(E+16+cD<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(n9+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if cE == 0 {
		goto b5
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	if e3 < 1 {
		goto N
	}
	cF = cE + 16
	e4 = e3
b6:
	oa = *(*int32)(unsafe.Add(a, uint32(cF)))
	if oa == af {
		aw = F
		goto k
	}
	e5 = e4 + -1
	if e5 == 0 {
		goto N
	}
	cF = cF + 4
	e4 = e5
	goto b6
ay:
	e1 = eW + -1
	if e1 != 0 {
		cC = cC + 4
		eW = e1
		goto bR
	}
	goto ax
b7:
	if V == 0 {
		goto h
	}
	if V == l0 {
		cL = l0
		goto b8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(V+156)))
	if cK != 1168 {
		goto b9
	}
	cL = V
b8:
	cM = Fn2644(m, E)
	a = m.M
	if cM == 0 {
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fc {
		bB = cL
		f = cM
		e = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fc + 1
	bB = cL
	f = cM
	e = E
	goto J
M:
	goto b7
ca:
	V = aw
	goto M
k:
	fb = cD + 1
	if fb != e2 {
		F = aw
		cD = fb
		goto b4
	}
	goto ca
N:
	cH = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if cH == 0 {
		goto cb
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	if e7 < 1 {
		goto O
	}
	cI = cH + 16
	e8 = e7
cc:
	ob = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ob == F {
		goto aB
	}
	e9 = e8 + -1
	if e9 == 0 {
		goto O
	}
	cI = cI + 4
	e8 = e9
	goto cc
b5:
	cG = F
cd:
	if cG == af {
		aw = F
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cG+128)))
	if e6 != 0 {
		cG = e6
		goto cd
	}
	if af == 20217688 {
		aw = F
		goto k
	}
	goto N
aB:
	aw = af
	goto k
O:
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, od, 16842600)
	a = m.M
	V = oc
	goto M
cb:
	cJ = af
ce:
	if cJ == F {
		goto aB
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cJ+128)))
	if fa != 0 {
		cJ = fa
		goto ce
	}
	if F == 20217688 {
		aw = af
		goto k
	}
	goto O
b9:
	if cK == 0 {
		oe = *(*int32)(unsafe.Add(a, uint32(V+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = oe
		of = 0
		og = *(*int32)(unsafe.Add(a, _consts[2]))
		oh = Fn4103(m, og, 16845607, b+192)
		a = m.M
		T = b
		U = of
		goto d
	}
	fd = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, V, l1, l2)
	a = m.M
	if fd != 0 {
		T = b
		U = fd
		goto d
	}
	goto h
cf:
	bA = 0
	goto aA
bZ:
	fg = Fn4222(m, 20216096, ff)
	a = m.M
	if fg != 0 {
		ag = fg
		goto b0
	}
	goto cf
P:
	un = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, un, eP)
	a = m.M
	cx = j
	goto az
Q:
	if n == 0 {
		ae = j
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h4
	if h4 != 0 {
		goto aC
	}
	Fn2144(m, j)
	a = m.M
aC:
	h5 = 8
	Z = *(*int32)(unsafe.Add(a, uint32(n+h5)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e+h5)))
	if a2 < 2 {
		h = n
		y = I
		t = Z
		z = az
		goto c
	}
	if cX|I == 0 {
		goto aD
	}
	if bH|az != 0 {
		h = n
		y = I
		t = Z
		z = az
		goto c
	}
	if cX == 0 {
		goto aD
	}
	du = e + 16
	bR = 1
cg:
	h6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if h6 == f {
		goto ch
	}
	pM = *(*int32)(unsafe.Add(a, uint32(h6+104)))
	if pM == 0 {
		goto ci
	}
	h = n
	y = I
	t = Z
	z = 1
	goto c
aE:
	Fn2144(m, h2)
	a = m.M
	n = hZ
	I = h0
	az = h1
	goto Q
w:
	hX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hX {
		ae = j
		goto j
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hY
	if hY != 0 {
		ae = j
		goto j
	}
	hZ = 0
	h0 = bP
	h1 = bQ
	h2 = ay
	goto aE
aF:
	if l == 0 {
		goto cj
	}
	pF = *(*int32)(unsafe.Add(a, uint32(l+4)))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF+87))))
	if pG&2 != 0 {
		goto ck
	}
cj:
	Fn4147(m, 16960581, 3235)
	a = m.M
	dt = -1
aG:
	if dt == -1 {
		bP = a0
		bQ = a1
		ay = l
		goto w
	}
	if l == 0 {
		goto cl
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(pH+87))))
	if pI&2 != 0 {
		goto cm
	}
cl:
	Fn4147(m, 16960581, 3284)
	a = m.M
	bO = 0
cn:
	hV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hV {
		n = bO
		I = a0
		az = a1
		goto Q
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hW
	if hW != 0 {
		n = bO
		I = a0
		az = a1
		goto Q
	}
	hZ = bO
	h0 = a0
	h1 = a1
	h2 = l
	goto aE
co:
	hF = 0
	if -1 < H {
		goto cp
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	bM = 0
aH:
	if bM == 0 {
		ae = j
		goto j
	}
	a0 = hF
	a1 = hF
	l = bM
	goto aF
bX:
	pz = *(*int32)(unsafe.Add(a, uint32(f+20)))
	dr = 0
	h = dr
	y = fO
	t = dr
	z = base.B2i32(pz == dr)
	goto c
bV:
	oH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(oH+87))))
	if oI&16 == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	fQ = 1
	oJ = m.G0
	aX = oJ - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b + 160
	oK = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	if bE == oK {
		goto cr
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6]))) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7]))) = oM + -1
	Fn2197(m, bE)
	a = m.M
	ai = bE
cs:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = -1
	fS = fQ
	cU = ai + 16
	fT = 0
ct:
	fU = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fU + 4
	fV = 1
	bF = *(*int32)(unsafe.Add(a, uint32(fU)))
	if fT&fV != 0 {
		cV = fV
		goto cu
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(oN+85))))
	cV = int32(uint32(oO&64) >> 6)
cu:
	fW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fW {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fW + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(cU))) = bF
	fX = fS + -1
	if fX != 0 {
		fS = fX
		cU = cU + 4
		fT = cV
		goto ct
	}
	if cV == 0 {
		bG = ai
		goto aI
	}
	fY = *(*int32)(unsafe.Add(a, _consts[5]))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+3836)))
	f0 = fZ + 4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cW = ai + -8
	*(*int32)(unsafe.Add(a, uint32(f1))) = cW
	f2 = ai + -4
	oP = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 | oP&3
	f3 = fY + 3824
	oQ = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = oQ + 1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fZ
	*(*int32)(unsafe.Add(a, uint32(f0))) = cW
	bG = ai
aI:
	m.G0 = aX + 16
	if bG != 0 {
		j = bG
		goto aJ
	}
	R = b
	S = e
	goto g
K:
	ow = *(*int32)(unsafe.Add(a, _consts[8]))
	if ow != 20225472 {
		goto cw
	}
	fB = *(*int32)(unsafe.Add(a, _consts[9]))
	if fB != -1 {
		fK = fB
		goto aK
	}
cw:
	fC = Fn2165(m, cR)
	a = m.M
	if fC != -1 {
		fK = fC
		goto aK
	}
	bC = 0
	ax = Fn4125(m)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	if ox == fD {
		goto cx
	}
	Fn4105(m, ax)
	a = m.M
	G = bC
	goto i
aK:
	oB = Fn1781(m, i, cR, fK, ah+12)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	G = oC
	goto i
cx:
	fE = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if fE != 20193232 {
		goto cy
	}
	fG = 17036955
	fH = fD
cz:
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ax
	oA = Fn4103(m, fH, fG, ah)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		G = bC
		goto i
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		G = bC
		goto i
	}
	Fn2144(m, ax)
	a = m.M
	G = bC
	goto i
cy:
	oy = Fn2627(m, fE, 20193232)
	a = m.M
	if oy != 0 {
		goto cA
	}
	fF = 17036996
cB:
	oz = *(*int32)(unsafe.Add(a, _consts[2]))
	fG = fF
	fH = oz
	goto cz
cA:
	fF = 17036955
	goto cB
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(f+104)))
	cX = *(*int32)(unsafe.Add(a, uint32(f+144)))
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if H < 1 {
		goto co
	}
	f5 = 0
	f6 = 20277904
	f7 = 20282144
	f8 = j + 16
	f9 = H
	cY = f8
	cZ = f5
	c0 = f5
cC:
	k = *(*int32)(unsafe.Add(a, uint32(cY)))
	ga = *(*int32)(unsafe.Add(a, uint32(k+4)))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ga+87))))
	if oR&16 != 0 {
		goto cD
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ga+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oS
	oT = *(*int32)(unsafe.Add(a, _consts[2]))
	oU = Fn4103(m, oT, 17043883, b+128)
	a = m.M
	ae = j
	goto j
cq:
	f4 = Fn570(m, G)
	a = m.M
	if f4 == 0 {
		R = b
		S = e
		goto g
	}
	j = f4
	goto aJ
cE:
	bG = 0
	goto aI
cr:
	fR = Fn4222(m, 20216096, fQ)
	a = m.M
	if fR != 0 {
		ai = fR
		goto cs
	}
	goto cE
cF:
	aY = H - (W + X)
	if -1 < aY {
		goto cG
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	Y = 0
aL:
	if Y == 0 {
		cx = j
		goto az
	}
	gK = 20280564
	gL = 20277504
	gM = 20277576
	gN = 20282144
	gO = 20277904
	aZ = 0
	gP = H
	c8 = f8
cH:
	r = *(*int32)(unsafe.Add(a, uint32(c8)))
	if W == 0 {
		goto cI
	}
	if r != gO {
		goto cJ
	}
	gZ = 1
cK:
	if gZ != 0 {
		dq = aZ
		goto R
	}
cI:
	if X == 0 {
		goto cL
	}
	if r != gN {
		goto cM
	}
	g9 = 1
cN:
	if g9 != 0 {
		dq = aZ
		goto R
	}
cL:
	g = Fn4998(m, aV, r)
	a = m.M
	if g == 0 {
		bP = W
		bQ = X
		ay = Y
		goto w
	}
	ph = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(ph+aZ<<2))) = g
	df = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if df == 20193232 {
		goto S
	}
	pi = *(*int32)(unsafe.Add(a, uint32(df+84)))
	if pi&536870912 != 0 {
		goto S
	}
	pj = Fn2627(m, df, 20193232)
	a = m.M
	if pj != 0 {
		goto S
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	dg = -1
cO:
	if dg < 0 {
		bP = W
		bQ = X
		ay = Y
		goto w
	}
	if dg == 0 {
		goto x
	}
	if g != gK {
		goto cP
	}
	hj = 1
cQ:
	if hj != 0 {
		goto x
	}
	if g != gL {
		goto cR
	}
	ht = 1
cS:
	if ht != 0 {
		goto x
	}
	if g != gM {
		goto cT
	}
	hD = 1
cU:
	if hD != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	px = *(*int32)(unsafe.Add(a, _consts[10]))
	py = Fn4103(m, px, 16928149, b+144)
	a = m.M
	bP = W
	bQ = X
	ay = Y
	goto w
cD:
	oV = Fn3178(m, k)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if base.B2i32(gb != 0)&base.B2i32(oV == gb) == 0 {
		eP = 16811107
		goto P
	}
	if k != f6 {
		goto cV
	}
	gl = 1
cW:
	if gl == 0 {
		W = cZ
		goto aM
	}
	if cX|cZ == 0 {
		W = 1
		goto aM
	}
	eP = 16920061
	goto P
aM:
	if k != f7 {
		goto cX
	}
	gw = 1
cY:
	if gw == 0 {
		X = c0
		goto aN
	}
	if bH|c0 == 0 {
		X = 1
		goto aN
	}
	eP = 16920106
	goto P
cV:
	gc = 0
	oW = *(*int32)(unsafe.Add(a, _consts[11]))
	gd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if oW != gd {
		c3 = gc
		goto aO
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	ge = 2
	gf = 7
	c2 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	gg = int32(uint32(c2)>>(uint(ge)%32)) & gf
	if int32(uint32(c1)>>(uint(ge)%32))&gf != gg {
		c3 = gc
		goto aO
	}
	if c2&32 == 0 {
		goto cZ
	}
	if c2&64 != 0 {
		goto c0
	}
	gh = 28
c1:
	gi = k + gh
c2:
	if c1&32 == 0 {
		goto c3
	}
	if c1&64 != 0 {
		goto c4
	}
	gj = 28
c5:
	gk = f6 + gj
c6:
	oZ = Fn12675(m, gi, gk, gg*gd)
	a = m.M
	c3 = base.B2i32(oZ == 0)
aO:
	gl = c3
	goto cW
cZ:
	oX = *(*int32)(unsafe.Add(a, uint32(k+28)))
	gi = oX
	goto c2
c0:
	gh = 20
	goto c1
c3:
	oY = *(*int32)(unsafe.Add(a, _consts[13]))
	gk = oY
	goto c6
c4:
	gj = 20
	goto c5
aN:
	gx = f9 + -1
	if gx != 0 {
		f9 = gx
		cY = cY + 4
		cZ = W
		c0 = X
		goto cC
	}
	goto cF
cX:
	gm = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[14]))
	gn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if o0 != gn {
		c6 = gm
		goto aP
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[15]))
	gp = 2
	gq = 7
	c5 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	gr = int32(uint32(c5)>>(uint(gp)%32)) & gq
	if int32(uint32(c4)>>(uint(gp)%32))&gq != gr {
		c6 = gm
		goto aP
	}
	if c5&32 == 0 {
		goto c7
	}
	if c5&64 != 0 {
		goto c8
	}
	gs = 28
c9:
	gt = k + gs
da:
	if c4&32 == 0 {
		goto db
	}
	if c4&64 != 0 {
		goto dc
	}
	gu = 28
dd:
	gv = f7 + gu
de:
	o3 = Fn12675(m, gt, gv, gr*gn)
	a = m.M
	c6 = base.B2i32(o3 == 0)
aP:
	gw = c6
	goto cY
c7:
	o1 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	gt = o1
	goto da
c8:
	gs = 20
	goto c9
db:
	o2 = *(*int32)(unsafe.Add(a, _consts[16]))
	gv = o2
	goto de
dc:
	gu = 20
	goto dd
cG:
	gy = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[17])))
	if bJ == gy {
		goto df
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[17]))) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18]))) = o5 + -1
	Fn2197(m, bJ)
	a = m.M
	q = bJ
dg:
	if aY != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
di:
	gE = *(*int32)(unsafe.Add(a, _consts[5]))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+3836)))
	gG = gF + 4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	c7 = q + -8
	*(*int32)(unsafe.Add(a, uint32(gH))) = c7
	gI = q + -4
	o7 = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gH | o7&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aY
	gJ = gE + 3824
	o8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = o8 + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = gF
	*(*int32)(unsafe.Add(a, uint32(gG))) = c7
	Y = q
	goto aL
aQ:
	Y = gD
	goto aL
df:
	gz = Fn4220(m, 20187664)
	a = m.M
	if gz == 0 {
		gD = gy
		goto aQ
	}
	q = gz
	goto dg
dh:
	gA = Fn2363(m, aY, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = gA
	if gA != 0 {
		goto di
	}
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		goto aR
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto aR
	}
	Fn2144(m, q)
	a = m.M
aR:
	o6 = Fn4137(m)
	a = m.M
	gD = o6
	goto aQ
R:
	hE = gP + -1
	if hE != 0 {
		aZ = dq
		gP = hE
		c8 = c8 + 4
		goto cH
	}
	a0 = W
	a1 = X
	l = Y
	goto aF
cJ:
	gQ = 0
	o9 = *(*int32)(unsafe.Add(a, _consts[11]))
	gR = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if o9 != gR {
		db = gQ
		goto aS
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[12]))
	gS = 2
	gT = 7
	da = *(*int32)(unsafe.Add(a, uint32(r+16)))
	gU = int32(uint32(da)>>(uint(gS)%32)) & gT
	if int32(uint32(c9)>>(uint(gS)%32))&gT != gU {
		db = gQ
		goto aS
	}
	if da&32 == 0 {
		goto dj
	}
	if da&64 != 0 {
		goto dk
	}
	gV = 28
dl:
	gW = r + gV
dm:
	if c9&32 == 0 {
		goto dn
	}
	if c9&64 != 0 {
		goto do
	}
	gX = 28
dp:
	gY = gO + gX
dq:
	pc = Fn12675(m, gW, gY, gU*gR)
	a = m.M
	db = base.B2i32(pc == 0)
aS:
	gZ = db
	goto cK
dj:
	pa = *(*int32)(unsafe.Add(a, uint32(r+28)))
	gW = pa
	goto dm
dk:
	gV = 20
	goto dl
dn:
	pb = *(*int32)(unsafe.Add(a, _consts[13]))
	gY = pb
	goto dq
do:
	gX = 20
	goto dp
cM:
	g0 = 0
	pd = *(*int32)(unsafe.Add(a, _consts[14]))
	g1 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if pd != g1 {
		de = g0
		goto aT
	}
	dc = *(*int32)(unsafe.Add(a, _consts[15]))
	g2 = 2
	g3 = 7
	dd = *(*int32)(unsafe.Add(a, uint32(r+16)))
	g4 = int32(uint32(dd)>>(uint(g2)%32)) & g3
	if int32(uint32(dc)>>(uint(g2)%32))&g3 != g4 {
		de = g0
		goto aT
	}
	if dd&32 == 0 {
		goto dr
	}
	if dd&64 != 0 {
		goto ds
	}
	g5 = 28
dt:
	g6 = r + g5
du:
	if dc&32 == 0 {
		goto dv
	}
	if dc&64 != 0 {
		goto dw
	}
	g7 = 28
dx:
	g8 = gN + g7
dy:
	pg = Fn12675(m, g6, g8, g4*g1)
	a = m.M
	de = base.B2i32(pg == 0)
aT:
	g9 = de
	goto cN
dr:
	pe = *(*int32)(unsafe.Add(a, uint32(r+28)))
	g6 = pe
	goto du
ds:
	g5 = 20
	goto dt
dv:
	pf = *(*int32)(unsafe.Add(a, _consts[16]))
	g8 = pf
	goto dy
dw:
	g7 = 20
	goto dx
S:
	pk = Fn1831(m, i, g)
	a = m.M
	dg = pk
	goto cO
x:
	dq = aZ + 1
	goto R
cP:
	ha = 0
	pl = *(*int32)(unsafe.Add(a, _consts[19]))
	hb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if pl != hb {
		dj = ha
		goto aU
	}
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	hc = 2
	hd = 7
	di = *(*int32)(unsafe.Add(a, uint32(g+16)))
	he = int32(uint32(di)>>(uint(hc)%32)) & hd
	if int32(uint32(dh)>>(uint(hc)%32))&hd != he {
		dj = ha
		goto aU
	}
	if di&32 == 0 {
		goto dz
	}
	if di&64 != 0 {
		goto dA
	}
	hf = 28
dB:
	hg = g + hf
dC:
	if dh&32 == 0 {
		goto dD
	}
	if dh&64 != 0 {
		goto dE
	}
	hh = 28
dF:
	hi = gK + hh
dG:
	po = Fn12675(m, hg, hi, he*hb)
	a = m.M
	dj = base.B2i32(po == 0)
aU:
	hj = dj
	goto cQ
dz:
	pm = *(*int32)(unsafe.Add(a, uint32(g+28)))
	hg = pm
	goto dC
dA:
	hf = 20
	goto dB
dD:
	pn = *(*int32)(unsafe.Add(a, _consts[21]))
	hi = pn
	goto dG
dE:
	hh = 20
	goto dF
cR:
	hk = 0
	pp = *(*int32)(unsafe.Add(a, _consts[22]))
	hl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if pp != hl {
		dm = hk
		goto aV
	}
	dk = *(*int32)(unsafe.Add(a, _consts[23]))
	hm = 2
	hn = 7
	dl = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ho = int32(uint32(dl)>>(uint(hm)%32)) & hn
	if int32(uint32(dk)>>(uint(hm)%32))&hn != ho {
		dm = hk
		goto aV
	}
	if dl&32 == 0 {
		goto dH
	}
	if dl&64 != 0 {
		goto dI
	}
	hp = 28
dJ:
	hq = g + hp
dK:
	if dk&32 == 0 {
		goto dL
	}
	if dk&64 != 0 {
		goto dM
	}
	hr = 28
dN:
	hs = gL + hr
dO:
	ps = Fn12675(m, hq, hs, ho*hl)
	a = m.M
	dm = base.B2i32(ps == 0)
aV:
	ht = dm
	goto cS
dH:
	pq = *(*int32)(unsafe.Add(a, uint32(g+28)))
	hq = pq
	goto dK
dI:
	hp = 20
	goto dJ
dL:
	pr = *(*int32)(unsafe.Add(a, _consts[24]))
	hs = pr
	goto dO
dM:
	hr = 20
	goto dN
cT:
	hu = 0
	pt = *(*int32)(unsafe.Add(a, _consts[25]))
	hv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if pt != hv {
		dp = hu
		goto aW
	}
	dn = *(*int32)(unsafe.Add(a, _consts[26]))
	hw = 2
	hx = 7
	do = *(*int32)(unsafe.Add(a, uint32(g+16)))
	hy = int32(uint32(do)>>(uint(hw)%32)) & hx
	if int32(uint32(dn)>>(uint(hw)%32))&hx != hy {
		dp = hu
		goto aW
	}
	if do&32 == 0 {
		goto dP
	}
	if do&64 != 0 {
		goto dQ
	}
	hz = 28
dR:
	hA = g + hz
dS:
	if dn&32 == 0 {
		goto dT
	}
	if dn&64 != 0 {
		goto dU
	}
	hB = 28
dV:
	hC = gM + hB
dW:
	pw = Fn12675(m, hA, hC, hy*hv)
	a = m.M
	dp = base.B2i32(pw == 0)
aW:
	hD = dp
	goto cU
dP:
	pu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	hA = pu
	goto dS
dQ:
	hz = 20
	goto dR
dT:
	pv = *(*int32)(unsafe.Add(a, _consts[27]))
	hC = pv
	goto dW
dU:
	hB = 20
	goto dV
cp:
	hG = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17])))
	if bL == hG {
		goto dX
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17]))) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[18]))) = pB + -1
	Fn2197(m, bL)
	a = m.M
	s = bL
dY:
	if H != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
d0:
	hM = *(*int32)(unsafe.Add(a, _consts[5]))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+3836)))
	hO = hN + 4
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ds = s + -8
	*(*int32)(unsafe.Add(a, uint32(hP))) = ds
	hQ = s + -4
	pD = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP | pD&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = H
	*(*int32)(unsafe.Add(a, uint32(s+8))) = H
	hR = hM + 3824
	pE = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = pE + 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hN
	*(*int32)(unsafe.Add(a, uint32(hO))) = ds
	bM = s
	goto aH
aX:
	bM = hL
	goto aH
dX:
	hH = Fn4220(m, 20187664)
	a = m.M
	if hH == 0 {
		hL = hG
		goto aX
	}
	s = hH
	goto dY
dZ:
	hI = Fn2363(m, H, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = hI
	if hI != 0 {
		goto d0
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hJ {
		goto aY
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hK
	if hK != 0 {
		goto aY
	}
	Fn2144(m, s)
	a = m.M
aY:
	pC = Fn4137(m)
	a = m.M
	hL = pC
	goto aX
ck:
	hS = 0
	bN = Fn1586(m, l, hS, hS)
	a = m.M
	if bN == 0 {
		dt = -1
		goto aG
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hT {
		goto aZ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hU
	if hU != 0 {
		goto aZ
	}
	Fn2144(m, bN)
	a = m.M
aZ:
	dt = 0
	goto aG
cm:
	pJ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	pK = *(*int32)(unsafe.Add(a, uint32(l+8)))
	pL = Fn2575(m, pJ, pK)
	a = m.M
	bO = pL
	goto cn
d1:
	h = n
	y = I
	t = Z
	z = 0
	goto c
aD:
	dv = e + 16
	bS = 1
	dw = I
	a3 = az
d2:
	dx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dx == f {
		bV = dw
		bW = a3
		goto T
	}
	if dw != 0 {
		goto d3
	}
	pN = *(*int32)(unsafe.Add(a, uint32(dx+144)))
	if pN == 0 {
		goto d4
	}
d3:
	h7 = 1
	if bH != 0 {
		h = n
		y = h7
		t = Z
		z = a3
		goto c
	}
	bT = h7
	h9 = 0
d5:
	if a3 == 0 {
		goto d6
	}
	bU = 1
	ic = 0
d7:
	if h9 != 0 {
		bV = bT
		bW = bU
		goto T
	}
	if ic&base.B2i32(bS < a2) != 0 {
		id = bT
		ie = bU
		goto a0
	}
	h = n
	y = bT
	t = Z
	z = bU
	goto c
a1:
	du = du + 4
	bR = bR + 1
	goto cg
ch:
	if a2 <= bR {
		goto d1
	}
	goto a1
ci:
	if bR < a2 {
		goto a1
	}
	h = n
	y = I
	t = Z
	z = 0
	goto c
a0:
	dv = dv + 4
	bS = bS + 1
	dw = id
	a3 = ie
	goto d2
T:
	if a2 <= bS {
		h = n
		y = bV
		t = Z
		z = bW
		goto c
	}
	id = bV
	ie = bW
	goto a0
d4:
	h8 = 0
	if bH != 0 {
		bV = h8
		bW = a3
		goto T
	}
	bT = h8
	h9 = 1
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(dx+104)))
	ib = 0
	bU = base.B2i32(ia != ib)
	ic = base.B2i32(ia == ib)
	goto d7
bY:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = c + 424
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 372
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 384
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 212
	ig = c + 84
	*(*int32)(unsafe.Add(a, uint32(ig))) = 17920
	ih = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ih {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ih + 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if pP&2 == 0 {
		goto U
	}
	pQ = Fn4217(m, e)
	a = m.M
	if pQ == 0 {
		goto a2
	}
	ii = e + -8
	dy = *(*int32)(unsafe.Add(a, uint32(ii)))
	if dy == 0 {
		goto a2
	}
	ij = -4
	dz = e + ij
	pR = *(*int32)(unsafe.Add(a, uint32(dz)))
	ik = pR & ij
	*(*int32)(unsafe.Add(a, uint32(ik))) = dy
	il = dy + 4
	pS = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(il))) = pS&3 | ik
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(ii))) = pT
	pU = *(*int32)(unsafe.Add(a, _consts[5]))
	im = pU + 3824
	pV = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(im))) = pV + -1
	pW = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = pW & 1
a2:
	pX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pX {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1342177280
U:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = e
	in = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < in {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = in + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c+160))) = 362
	*(*int32)(unsafe.Add(a, uint32(c+152))) = 135
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 1167
	*(*int32)(unsafe.Add(a, uint32(c+128))) = f
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 1169
	*(*int32)(unsafe.Add(a, uint32(c+92))) = 1170
	io = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < io {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = io + 1
d9:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(c+456))) = ip
	*(*int64)(unsafe.Add(a, uint32(c+448))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+432))) = aV
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if pY&2 == ip {
		goto ea
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[5]))
	p0 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	iq = p0 + -1
	dA = pZ + iq*28
	ir = dA + 91548
	if 10 < uint32(iq) {
		goto eb
	}
	is = dA + 97240
ec:
	p1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[28])))
	if p1 == c {
		goto ed
	}
	it = is
ee:
	*(*int32)(unsafe.Add(a, uint32(it+16))) = i
ef:
	if h != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c+436))) = 0
y:
	o = Fn3114(m, aV, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	if o == 0 {
		goto a
	}
	if o&3 == 0 {
		aA = o
		goto l
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p3 != 0 {
		goto eh
	}
	iG = o - o
ei:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iG == p8 {
		goto ej
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, p9, 16810799)
	a = m.M
a:
	nM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nM {
		au = b
		av = e
		goto f
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nN
	if nN != 0 {
		au = b
		av = e
		goto f
	}
	Fn2144(m, c)
	a = m.M
	au = b
	av = e
	goto f
ea:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = i
	goto ef
eb:
	is = ir
	goto ec
ed:
	it = ir
	goto ee
eg:
	p2 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if p2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c+436))) = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+436))) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iu {
		goto y
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iv
	if iv != 0 {
		goto y
	}
	Fn2144(m, h)
	a = m.M
	goto y
ej:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if qa&2 == 0 {
		goto ek
	}
	qb = *(*int32)(unsafe.Add(a, _consts[5]))
	qc = *(*int32)(unsafe.Add(a, uint32(c+180)))
	iH = qc + -1
	dE = qb + iH*28
	iI = dE + 91548
	if 10 < uint32(iH) {
		goto el
	}
	iJ = dE + 97240
em:
	qd = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[28])))
	if qd == c {
		goto en
	}
	iK = iJ
eo:
	iL = iK + 16
ep:
	d = *(*int32)(unsafe.Add(a, uint32(iL)))
	dF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dF == 20193232 {
		goto V
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dF+84)))
	if qe&536870912 != 0 {
		goto V
	}
	qf = Fn2627(m, dF, 20193232)
	a = m.M
	if qf != 0 {
		goto V
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	dG = -1
eq:
	if dG < 0 {
		goto a
	}
	if dG != 0 {
		goto a3
	}
	dH = 0
	qh = *(*int32)(unsafe.Add(a, _consts[0]))
	iM = *(*int32)(unsafe.Add(a, uint32(qh+56)))
	if iM == dH {
		aC = dH
		goto a4
	}
	aB = iM
er:
	iN = int32(*(*int8)(unsafe.Add(a, uint32(aB+38))))
	if 2 < iN {
		goto es
	}
	if iN == 1 {
		goto a5
	}
	qi = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	qj = *(*int32)(unsafe.Add(a, uint32(aB)))
	iO = qj & -2
	qk = *(*int32)(unsafe.Add(a, uint32(iO+120)))
	if uint32(iO+qk<<1+128) <= uint32(qi) {
		goto a5
	}
es:
	iP = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if iP != 0 {
		aB = iP
		goto er
	}
	aC = dH
a4:
	if aC == 0 {
		goto a3
	}
	dI = 20280032
	dJ = b + 264
	qm = m.G0
	aj = qm - 16
	m.G0 = aj
	dK = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if dK == 20193232 {
		goto W
	}
	qn = *(*int32)(unsafe.Add(a, uint32(dK+84)))
	if qn&536870912 != 0 {
		goto W
	}
	qo = Fn2627(m, dK, 20193232)
	a = m.M
	if qo != 0 {
		goto W
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dL = -1
a6:
	m.G0 = aj + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if b2 == 0 {
		b3 = dL
		goto X
	}
	qv = 20279936
	dM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(dM+87))))
	if qw&32 != 0 {
		goto et
	}
	if dM == 20193232 {
		goto eu
	}
	qx = Fn2627(m, dM, 20193232)
	a = m.M
	if qx == 0 {
		goto ev
	}
eu:
	qy = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, qy, 16792923)
	a = m.M
	a6 = -1
a7:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	i5 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < i5 {
		b3 = a6
		goto X
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = i6
	if i6 != 0 {
		b3 = a6
		goto X
	}
	Fn2144(m, dN)
	a = m.M
	b3 = a6
X:
	if b3 < 0 {
		goto a
	}
a3:
	dO = 20280564
	dP = b + 264
	qA = m.G0
	ak = qA - 16
	m.G0 = ak
	dQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dQ == 20193232 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(dQ+84)))
	if qB&536870912 != 0 {
		goto Y
	}
	qC = Fn2627(m, dQ, 20193232)
	a = m.M
	if qC != 0 {
		goto Y
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dR = -1
a8:
	m.G0 = ak + 16
	if dR < 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dS == 0 {
		goto ew
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dS+4)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jk+87))))
	if qJ&16 != 0 {
		goto ex
	}
	qK = *(*int32)(unsafe.Add(a, uint32(jk+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qK
	qL = *(*int32)(unsafe.Add(a, _consts[2]))
	qM = Fn4103(m, qL, 16857606, b+112)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jl = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jl {
		goto a
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm
	if jm != 0 {
		goto a
	}
	Fn2144(m, dT)
	a = m.M
	goto a
m:
	iG = a4 - o
	goto ei
l:
	ix = aA + -5
	iy = aA + -4
ey:
	iz = 4
	iA = ix + iz
	dC = iy + iz
	iB = *(*int32)(unsafe.Add(a, uint32(dC)))
	iC = -2139062144
	if (16843008-iB|iB)&iC == iC {
		ix = iA
		iy = dC
		goto ey
	}
	iD = iA
	dD = dC
ez:
	iE = 1
	iF = iD + iE
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if p7 != 0 {
		iD = iF
		dD = dD + iE
		goto ez
	}
	a4 = iF
	goto m
eh:
	bX = o + 1
	if bX&3 == 0 {
		aA = bX
		goto l
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if p4 == 0 {
		a4 = bX
		goto m
	}
	bY = o + 2
	if bY&3 == 0 {
		aA = bY
		goto l
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if p5 == 0 {
		a4 = bY
		goto m
	}
	iw = 3
	bZ = o + iw
	if bZ&iw == 0 {
		aA = bZ
		goto l
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if p6 == 0 {
		a4 = bZ
		goto m
	}
	dB = o + 4
	if dB&3 != 0 {
		a4 = dB
		goto m
	}
	aA = dB
	goto l
ek:
	iL = c + 132
	goto ep
el:
	iJ = iI
	goto em
en:
	iK = iI
	goto eo
V:
	qg = Fn1831(m, d, 20279936)
	a = m.M
	dG = qg
	goto eq
a5:
	ql = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = ql
	goto a4
W:
	qp = *(*int32)(unsafe.Add(a, _consts[29]))
	if qp != 20225472 {
		goto eA
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if iQ != -1 {
		iZ = iQ
		goto a9
	}
eA:
	iR = Fn2165(m, dI)
	a = m.M
	if iR != -1 {
		iZ = iR
		goto a9
	}
	aD = Fn4125(m)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	iS = *(*int32)(unsafe.Add(a, _consts[2]))
	if qq == iS {
		goto eB
	}
	Fn4105(m, aD)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dL = -1
	goto a6
a9:
	qu = Fn1781(m, aC, dI, iZ, aj+12)
	a = m.M
	if qu != -3 {
		goto eC
	}
	b0 = 0
	b1 = -1
aa:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = b0
	dL = b1
	goto a6
eB:
	iT = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if iT != 20193232 {
		goto eD
	}
	iV = 17036955
	iW = iS
eE:
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aD
	qt = Fn4103(m, iW, iV, aj)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iX {
		goto Z
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iY
	if iY != 0 {
		goto Z
	}
	Fn2144(m, aD)
	a = m.M
	goto Z
eD:
	qr = Fn2627(m, iT, 20193232)
	a = m.M
	if qr != 0 {
		goto eF
	}
	iU = 17036996
eG:
	qs = *(*int32)(unsafe.Add(a, _consts[2]))
	iV = iU
	iW = qs
	goto eE
eF:
	iU = 17036955
	goto eG
eC:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if a5 == 0 {
		i0 = 0
		b0 = i0
		b1 = i0
		goto aa
	}
	i1 = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i2 {
		b0 = a5
		b1 = i1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = i2 + 1
	b0 = a5
	b1 = i1
	goto aa
et:
	i3 = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < i3 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = i3 + 1
eH:
	i4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i4 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = i4 + 1
eI:
	qz = Fn1792(m, d, qv, b2)
	a = m.M
	a6 = qz
	goto a7
ev:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a6 = -1
	goto a7
Y:
	qD = *(*int32)(unsafe.Add(a, _consts[32]))
	if qD != 20225472 {
		goto eJ
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if i7 != -1 {
		jg = i7
		goto ba
	}
eJ:
	i8 = Fn2165(m, dO)
	a = m.M
	if i8 != -1 {
		jg = i8
		goto ba
	}
	aE = Fn4125(m)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	i9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if qE == i9 {
		goto eK
	}
	Fn4105(m, aE)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dR = -1
	goto a8
ba:
	qI = Fn1781(m, d, dO, jg, ak+12)
	a = m.M
	if qI != -3 {
		goto eL
	}
	b4 = 0
	b5 = -1
ac:
	*(*int32)(unsafe.Add(a, uint32(dP))) = b4
	dR = b5
	goto a8
eK:
	ja = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ja != 20193232 {
		goto eM
	}
	jc = 17036955
	jd = i9
eN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aE
	qH = Fn4103(m, jd, jc, ak)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < je {
		goto ab
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jf
	if jf != 0 {
		goto ab
	}
	Fn2144(m, aE)
	a = m.M
	goto ab
eM:
	qF = Fn2627(m, ja, 20193232)
	a = m.M
	if qF != 0 {
		goto eO
	}
	jb = 17036996
eP:
	qG = *(*int32)(unsafe.Add(a, _consts[2]))
	jc = jb
	jd = qG
	goto eN
eO:
	jb = 17036955
	goto eP
eL:
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a7 == 0 {
		jh = 0
		b4 = jh
		b5 = jh
		goto ac
	}
	ji = 1
	jj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jj {
		b4 = a7
		b5 = ji
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = jj + 1
	b4 = a7
	b5 = ji
	goto ac
bb:
	dX = 20278032
	qU = m.G0
	al = qU - 16
	m.G0 = al
	dY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dY == 20193232 {
		goto ad
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	if qV&536870912 != 0 {
		goto ad
	}
	qW = Fn2627(m, dY, 20193232)
	a = m.M
	if qW != 0 {
		goto ad
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	aa = 0
n:
	m.G0 = al + 16
	if aa == 0 {
		goto eQ
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4+87))))
	if q5&16 == 0 {
		goto ae
	}
	p = Fn3114(m, aa, 0)
	a = m.M
	if p == 0 {
		goto a
	}
	if p&3 == 0 {
		aH = p
		goto o
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q6 != 0 {
		goto eR
	}
	jS = p - p
eS:
	d2 = jS + 1
	d3 = Fn2362(m, d2)
	a = m.M
	if d3 != 0 {
		goto eT
	}
	rb = *(*int32)(unsafe.Add(a, _consts[0]))
	rc = Fn1132(m, rb)
	a = m.M
	goto a
ex:
	*(*int32)(unsafe.Add(a, uint32(c+440))) = dS
	dV = 20280564
	qN = m.G0
	a8 = qN - 16
	m.G0 = a8
	qO = *(*int32)(unsafe.Add(a, _consts[32]))
	if qO != 20225472 {
		goto eU
	}
	jo = *(*int32)(unsafe.Add(a, _consts[33]))
	if jo != -1 {
		jx = jo
		goto bc
	}
eU:
	jp = Fn2165(m, dV)
	a = m.M
	if jp != -1 {
		jx = jp
		goto bc
	}
	aF = Fn4125(m)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	jq = *(*int32)(unsafe.Add(a, _consts[2]))
	if qP == jq {
		goto eV
	}
	Fn4105(m, aF)
	a = m.M
	a9 = -1
z:
	m.G0 = a8 + 16
	if a9 < 0 {
		goto a
	}
	goto bb
ew:
	dU = *(*int32)(unsafe.Add(a, uint32(c+432)))
	jn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jn {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jn + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(c+440))) = dU
	goto bb
bc:
	qT = Fn1813(m, d, dV, jx)
	a = m.M
	a9 = qT
	goto z
eV:
	jr = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if jr != 20193232 {
		goto eX
	}
	jt = 17036955
	ju = jq
eY:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dV
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = aF
	qS = Fn4103(m, ju, jt, a8)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jv {
		a9 = -1
		goto z
	}
	dW = -1
	jw = jv + dW
	*(*int32)(unsafe.Add(a, uint32(aF))) = jw
	if jw != 0 {
		a9 = dW
		goto z
	}
	Fn2144(m, aF)
	a = m.M
	a9 = dW
	goto z
eX:
	qQ = Fn2627(m, jr, 20193232)
	a = m.M
	if qQ != 0 {
		goto eZ
	}
	js = 17036996
e0:
	qR = *(*int32)(unsafe.Add(a, _consts[2]))
	jt = js
	ju = qR
	goto eY
eZ:
	js = 17036955
	goto e0
ae:
	d4 = 20280120
	rf = m.G0
	am = rf - 16
	m.G0 = am
	d5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d5 == 20193232 {
		goto af
	}
	rg = *(*int32)(unsafe.Add(a, uint32(d5+84)))
	if rg&536870912 != 0 {
		goto af
	}
	rh = Fn2627(m, d5, 20193232)
	a = m.M
	if rh != 0 {
		goto af
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	u = 0
p:
	m.G0 = am + 16
	if u != 0 {
		goto e1
	}
	j6 = 0
	rp = *(*int32)(unsafe.Add(a, _consts[0]))
	j7 = *(*int32)(unsafe.Add(a, uint32(rp+88)))
	if j7 == j6 {
		j8 = j6
		goto e2
	}
	rq = *(*int32)(unsafe.Add(a, uint32(j7+4)))
	j8 = rq
e2:
	if j8 == 0 {
		goto ag
	}
	goto a
eQ:
	jT = 0
	rd = *(*int32)(unsafe.Add(a, _consts[0]))
	jU = *(*int32)(unsafe.Add(a, uint32(rd+88)))
	if jU == jT {
		jV = jT
		goto e3
	}
	re = *(*int32)(unsafe.Add(a, uint32(jU+4)))
	jV = re
e3:
	if jV != 0 {
		goto a
	}
	goto ae
ad:
	qX = *(*int32)(unsafe.Add(a, _consts[34]))
	if qX != 20225472 {
		goto e4
	}
	jy = *(*int32)(unsafe.Add(a, _consts[35]))
	if jy != -1 {
		jH = jy
		goto bd
	}
e4:
	jz = Fn2165(m, dX)
	a = m.M
	if jz != -1 {
		jH = jz
		goto bd
	}
	b6 = 0
	aG = Fn4125(m)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	jA = *(*int32)(unsafe.Add(a, _consts[2]))
	if qY == jA {
		goto e5
	}
	Fn4105(m, aG)
	a = m.M
	aa = b6
	goto n
bd:
	q2 = Fn1781(m, d, dX, jH, al+12)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aa = q3
	goto n
e5:
	jB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if jB != 20193232 {
		goto e6
	}
	jD = 17036955
	jE = jA
e7:
	*(*int32)(unsafe.Add(a, uint32(al))) = dX
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aG
	q1 = Fn4103(m, jE, jD, al)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jF {
		aa = b6
		goto n
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jG
	if jG != 0 {
		aa = b6
		goto n
	}
	Fn2144(m, aG)
	a = m.M
	aa = b6
	goto n
e6:
	qZ = Fn2627(m, jB, 20193232)
	a = m.M
	if qZ != 0 {
		goto e8
	}
	jC = 17036996
e9:
	q0 = *(*int32)(unsafe.Add(a, _consts[2]))
	jD = jC
	jE = q0
	goto e7
e8:
	jC = 17036955
	goto e9
eT:
	if d2 == 0 {
		goto fa
	}
	base.MemoryCopy(m, d3, p, d2)
fa:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d3
	goto ae
q:
	jS = ba - p
	goto eS
o:
	jJ = aH + -5
	jK = aH + -4
fb:
	jL = 4
	jM = jJ + jL
	d0 = jK + jL
	jN = *(*int32)(unsafe.Add(a, uint32(d0)))
	jO = -2139062144
	if (16843008-jN|jN)&jO == jO {
		jJ = jM
		jK = d0
		goto fb
	}
	jP = jM
	d1 = d0
fc:
	jQ = 1
	jR = jP + jQ
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if ra != 0 {
		jP = jR
		d1 = d1 + jQ
		goto fc
	}
	ba = jR
	goto q
eR:
	b7 = p + 1
	if b7&3 == 0 {
		aH = b7
		goto o
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if q7 == 0 {
		ba = b7
		goto q
	}
	b8 = p + 2
	if b8&3 == 0 {
		aH = b8
		goto o
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if q8 == 0 {
		ba = b8
		goto q
	}
	jI = 3
	b9 = p + jI
	if b9&jI == 0 {
		aH = b9
		goto o
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if q9 == 0 {
		ba = b9
		goto q
	}
	dZ = p + 4
	if dZ&3 != 0 {
		ba = dZ
		goto q
	}
	aH = dZ
	goto o
ag:
	d8 = 20279076
	rz = m.G0
	an = rz - 16
	m.G0 = an
	d9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d9 == 20193232 {
		goto ah
	}
	rA = *(*int32)(unsafe.Add(a, uint32(d9+84)))
	if rA&536870912 != 0 {
		goto ah
	}
	rB = Fn2627(m, d9, 20193232)
	a = m.M
	if rB != 0 {
		goto ah
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	v = 0
r:
	m.G0 = an + 16
	if v != 0 {
		goto fd
	}
	ku = 0
	rJ = *(*int32)(unsafe.Add(a, _consts[0]))
	kv = *(*int32)(unsafe.Add(a, uint32(rJ+88)))
	if kv == ku {
		kw = ku
		goto fe
	}
	rK = *(*int32)(unsafe.Add(a, uint32(kv+4)))
	kw = rK
fe:
	if kw == 0 {
		goto ai
	}
	goto a
e1:
	rr = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if rr != 20184656 {
		goto ag
	}
	j9 = 0
	A = Fn2625(m, 20185492, j9)
	a = m.M
	if A == j9 {
		goto A
	}
	Fn2201(m, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bb != u {
		goto ff
	}
	J = A
be:
	if J == 0 {
		goto a
	}
	ru = 20280120
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(d6+87))))
	if rv&32 != 0 {
		goto fg
	}
	if d6 == 20193232 {
		goto fh
	}
	rw = Fn2627(m, d6, 20193232)
	a = m.M
	if rw == 0 {
		goto fi
	}
fh:
	rx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, rx, 16792923)
	a = m.M
	d7 = -1
bf:
	ki = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ki {
		goto bg
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kj
	if kj != 0 {
		goto bg
	}
	Fn2144(m, J)
	a = m.M
bg:
	if d7 < 0 {
		goto a
	}
	goto ag
af:
	ri = *(*int32)(unsafe.Add(a, _consts[36]))
	if ri != 20225472 {
		goto fj
	}
	jW = *(*int32)(unsafe.Add(a, _consts[37]))
	if jW != -1 {
		j5 = jW
		goto bh
	}
fj:
	jX = Fn2165(m, d4)
	a = m.M
	if jX != -1 {
		j5 = jX
		goto bh
	}
	ca = 0
	aI = Fn4125(m)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	jY = *(*int32)(unsafe.Add(a, _consts[2]))
	if rj == jY {
		goto fk
	}
	Fn4105(m, aI)
	a = m.M
	u = ca
	goto p
bh:
	rn = Fn1781(m, d, d4, j5, am+12)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(am)+12))
	u = ro
	goto p
fk:
	jZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if jZ != 20193232 {
		goto fl
	}
	j1 = 17036955
	j2 = jY
fm:
	*(*int32)(unsafe.Add(a, uint32(am))) = d4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aI
	rm = Fn4103(m, j2, j1, am)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j3 {
		u = ca
		goto p
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = j4
	if j4 != 0 {
		u = ca
		goto p
	}
	Fn2144(m, aI)
	a = m.M
	u = ca
	goto p
fl:
	rk = Fn2627(m, jZ, 20193232)
	a = m.M
	if rk != 0 {
		goto fn
	}
	j0 = 17036996
fo:
	rl = *(*int32)(unsafe.Add(a, _consts[2]))
	j1 = j0
	j2 = rl
	goto fm
fn:
	j0 = 17036955
	goto fo
A:
	J = 0
	goto be
ff:
	ka = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ka {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ka + 1
fp:
	kb = A + 8
	*(*int32)(unsafe.Add(a, uint32(kb))) = u
	if bb == 0 {
		goto aj
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kc {
		goto aj
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kd
	if kd != 0 {
		goto aj
	}
	Fn2144(m, bb)
	a = m.M
aj:
	rs = *(*int32)(unsafe.Add(a, uint32(kb)))
	rt = Fn1464(m, A, rs)
	a = m.M
	if !(rt <= -1) {
		J = A
		goto be
	}
	ke = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ke {
		goto A
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kf
	if kf != 0 {
		goto A
	}
	Fn2144(m, A)
	a = m.M
	goto A
fg:
	kg = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < kg {
		goto fq
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = kg + 1
fq:
	kh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kh {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kh + 1
fr:
	ry = Fn1792(m, d, ru, J)
	a = m.M
	d7 = ry
	goto bf
fi:
	Fn4147(m, 16960634, 2799)
	a = m.M
	d7 = -1
	goto bf
ai:
	ec = 20277464
	rT = m.G0
	ao = rT - 16
	m.G0 = ao
	ed = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ed == 20193232 {
		goto ak
	}
	rU = *(*int32)(unsafe.Add(a, uint32(ed+84)))
	if rU&536870912 != 0 {
		goto ak
	}
	rV = Fn2627(m, ed, 20193232)
	a = m.M
	if rV != 0 {
		goto ak
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	w = 0
s:
	m.G0 = ao + 16
	if w != 0 {
		goto fs
	}
	kS = 0
	r3 = *(*int32)(unsafe.Add(a, _consts[0]))
	kT = *(*int32)(unsafe.Add(a, uint32(r3+88)))
	if kT == kS {
		kU = kS
		goto ft
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(kT+4)))
	kU = r4
ft:
	if kU == 0 {
		goto al
	}
	goto a
fd:
	rL = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if rL != 20184656 {
		goto ai
	}
	kx = 0
	K = Fn2625(m, 20185076, kx)
	a = m.M
	if K == kx {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bc != v {
		goto fu
	}
	L = K
bi:
	if L == 0 {
		goto a
	}
	rO = 20279076
	ea = *(*int32)(unsafe.Add(a, uint32(d+4)))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(ea+87))))
	if rP&32 != 0 {
		goto fv
	}
	if ea == 20193232 {
		goto fw
	}
	rQ = Fn2627(m, ea, 20193232)
	a = m.M
	if rQ == 0 {
		goto fx
	}
fw:
	rR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, rR, 16792923)
	a = m.M
	eb = -1
bj:
	kG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kG {
		goto bk
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kH
	if kH != 0 {
		goto bk
	}
	Fn2144(m, L)
	a = m.M
bk:
	if eb < 0 {
		goto a
	}
	goto ai
ah:
	rC = *(*int32)(unsafe.Add(a, _consts[39]))
	if rC != 20225472 {
		goto fy
	}
	kk = *(*int32)(unsafe.Add(a, _consts[40]))
	if kk != -1 {
		kt = kk
		goto bl
	}
fy:
	kl = Fn2165(m, d8)
	a = m.M
	if kl != -1 {
		kt = kl
		goto bl
	}
	cb = 0
	aJ = Fn4125(m)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	km = *(*int32)(unsafe.Add(a, _consts[2]))
	if rD == km {
		goto fz
	}
	Fn4105(m, aJ)
	a = m.M
	v = cb
	goto r
bl:
	rH = Fn1781(m, d, d8, kt, an+12)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	v = rI
	goto r
fz:
	kn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if kn != 20193232 {
		goto fA
	}
	kp = 17036955
	kq = km
fB:
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aJ
	rG = Fn4103(m, kq, kp, an)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kr {
		v = cb
		goto r
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ks
	if ks != 0 {
		v = cb
		goto r
	}
	Fn2144(m, aJ)
	a = m.M
	v = cb
	goto r
fA:
	rE = Fn2627(m, kn, 20193232)
	a = m.M
	if rE != 0 {
		goto fC
	}
	ko = 17036996
fD:
	rF = *(*int32)(unsafe.Add(a, _consts[2]))
	kp = ko
	kq = rF
	goto fB
fC:
	ko = 17036955
	goto fD
B:
	L = 0
	goto bi
fu:
	ky = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ky {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ky + 1
fE:
	kz = K + 8
	*(*int32)(unsafe.Add(a, uint32(kz))) = v
	if bc == 0 {
		goto am
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kA {
		goto am
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kB
	if kB != 0 {
		goto am
	}
	Fn2144(m, bc)
	a = m.M
am:
	rM = *(*int32)(unsafe.Add(a, uint32(kz)))
	rN = Fn1464(m, K, rM)
	a = m.M
	if !(rN <= -1) {
		L = K
		goto bi
	}
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kC {
		goto B
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kD
	if kD != 0 {
		goto B
	}
	Fn2144(m, K)
	a = m.M
	goto B
fv:
	kE = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < kE {
		goto fF
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = kE + 1
fF:
	kF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kF {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kF + 1
fG:
	rS = Fn1792(m, d, rO, L)
	a = m.M
	eb = rS
	goto bj
fx:
	Fn4147(m, 16960634, 2799)
	a = m.M
	eb = -1
	goto bj
al:
	aL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c+436)))
	if k6 == 0 {
		cf = aL
		goto an
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(k7+86))))
	if sd&128 != 0 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	se = 0
	sf = *(*int32)(unsafe.Add(a, _consts[2]))
	sg = Fn4103(m, sf, 16991835, b+96)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(c+436)))
	k8 = sh
	eg = se
fI:
	eh = *(*int32)(unsafe.Add(a, uint32(k8+8)))
	sj = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if sj != 0 {
		goto fJ
	}
	la = 0
fK:
	if eh < 1 {
		cf = aL
		goto an
	}
	if la != 0 {
		goto fL
	}
	lb = eh
	cd = 16
	be = eg
fM:
	sk = *(*int32)(unsafe.Add(a, uint32(c+436)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk+cd)))
	lc = Fn3114(m, sl, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be))) = lc
	if lc == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be+8))) = aL + cd + -16
	ld = 4
	*(*int32)(unsafe.Add(a, uint32(be+ld))) = 16
	le = cd + ld
	lf = lb + -1
	if lf != 0 {
		lb = lf
		cd = le
		be = be + 20
		goto fM
	}
	cf = aL + le + -16
an:
	if z == 0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c+104))) = -16
	ln = c + 84
	sp = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = sp | 8
fN:
	if y == 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c+144))) = -1
	lo = c + 84
	sq = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = sq | 16
fO:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cf
	lp = 20
	sr = *(*int32)(unsafe.Add(a, uint32(f+lp)))
	*(*int32)(unsafe.Add(a, uint32(c+lp))) = sr
	lq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(lq+86))))
	if ss&128 != 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	st = 0
	su = *(*int32)(unsafe.Add(a, _consts[2]))
	sv = Fn4103(m, su, 16991835, b+64)
	a = m.M
	lr = st
fQ:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = lr
	sx = 0
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	sy = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if sy == sx {
		goto fR
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[42])))
	if ls != 0 {
		ei = ls
		goto fS
	}
	sz = 20217688
	sA = 20221092
	bf = 0
	sB = *(*int32)(unsafe.Add(a, _consts[43]))
	B = Fn2625(m, 20159484, bf)
	a = m.M
	if B == bf {
		ch = bf
		goto C
	}
	Fn2201(m, B)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < lt {
		goto fT
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = lt + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = sz
	lu = Fn3211(m, sB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+12))) = lu
	if lu != 0 {
		goto fU
	}
	lv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lv {
		ch = bf
		goto C
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lw
	if lw != 0 {
		ch = bf
		goto C
	}
	Fn2144(m, B)
	a = m.M
	ci = 0
fV:
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[42]))) = ci
	if ci == 0 {
		goto a
	}
	ei = ci
fS:
	sC = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	sD = Fn1839(m, d, sC, ei, 0, 1)
	a = m.M
	if sD < 0 {
		goto a
	}
fR:
	sE = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if sE == 0 {
		goto fW
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[45])))
	if lx != 0 {
		ej = lx
		goto fX
	}
	sF = 20217688
	sG = 20221112
	bg = 0
	sH = *(*int32)(unsafe.Add(a, _consts[46]))
	C = Fn2625(m, 20159484, bg)
	a = m.M
	if C == bg {
		cj = bg
		goto D
	}
	Fn2201(m, C)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < ly {
		goto fY
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = ly + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = sF
	lz = Fn3211(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+12))) = lz
	if lz != 0 {
		goto fZ
	}
	lA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lA {
		cj = bg
		goto D
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lB
	if lB != 0 {
		cj = bg
		goto D
	}
	Fn2144(m, C)
	a = m.M
	ck = 0
f0:
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[45]))) = ck
	if ck == 0 {
		goto a
	}
	ej = ck
fX:
	sI = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	sJ = Fn1839(m, d, sI, ej, 0, 1)
	a = m.M
	if sJ < 0 {
		goto a
	}
fW:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(c+124))) = lC
	if lC < t {
		goto f1
	}
	sK = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if sK == 0 {
		goto ao
	}
f1:
	sL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if sL != 0 {
		goto bm
	}
	sM = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if sM != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c+72))) = 131
bm:
	sN = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if sN != 0 {
		goto ao
	}
	sO = *(*int32)(unsafe.Add(a, uint32(f+76)))
	if sO != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 231
ao:
	ek = 20277504
	sP = m.G0
	ap = sP - 16
	m.G0 = ap
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if el == 20193232 {
		goto ap
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if sQ&536870912 != 0 {
		goto ap
	}
	sR = Fn2627(m, el, 20193232)
	a = m.M
	if sR != 0 {
		goto ap
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	P = 0
t:
	m.G0 = ap + 16
	if P != 0 {
		goto f2
	}
	lN = 0
	sZ = *(*int32)(unsafe.Add(a, _consts[0]))
	lO = *(*int32)(unsafe.Add(a, uint32(sZ+88)))
	if lO == lN {
		lP = lN
		goto f3
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(lO+4)))
	lP = s0
f3:
	if lP == 0 {
		goto bn
	}
	goto a
fs:
	r5 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if r5 != 20184656 {
		goto al
	}
	kV = 0
	N = Fn2625(m, 20185076, kV)
	a = m.M
	if N == kV {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if bd != w {
		goto f4
	}
	O = N
bo:
	if O == 0 {
		goto a
	}
	r8 = 20277464
	ee = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(ee+87))))
	if r9&32 != 0 {
		goto f5
	}
	if ee == 20193232 {
		goto f6
	}
	sa = Fn2627(m, ee, 20193232)
	a = m.M
	if sa == 0 {
		goto f7
	}
f6:
	sb = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, sb, 16792923)
	a = m.M
	ef = -1
bp:
	k4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k4 {
		goto bq
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k5
	if k5 != 0 {
		goto bq
	}
	Fn2144(m, O)
	a = m.M
bq:
	if ef < 0 {
		goto a
	}
	goto al
ak:
	rW = *(*int32)(unsafe.Add(a, _consts[47]))
	if rW != 20225472 {
		goto f8
	}
	kI = *(*int32)(unsafe.Add(a, _consts[48]))
	if kI != -1 {
		kR = kI
		goto br
	}
f8:
	kJ = Fn2165(m, ec)
	a = m.M
	if kJ != -1 {
		kR = kJ
		goto br
	}
	cc = 0
	aK = Fn4125(m)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	kK = *(*int32)(unsafe.Add(a, _consts[2]))
	if rX == kK {
		goto f9
	}
	Fn4105(m, aK)
	a = m.M
	w = cc
	goto s
br:
	r1 = Fn1781(m, d, ec, kR, ao+12)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	w = r2
	goto s
f9:
	kL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if kL != 20193232 {
		goto ga
	}
	kN = 17036955
	kO = kK
gb:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aK
	r0 = Fn4103(m, kO, kN, ao)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		w = cc
		goto s
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kQ
	if kQ != 0 {
		w = cc
		goto s
	}
	Fn2144(m, aK)
	a = m.M
	w = cc
	goto s
ga:
	rY = Fn2627(m, kL, 20193232)
	a = m.M
	if rY != 0 {
		goto gc
	}
	kM = 17036996
gd:
	rZ = *(*int32)(unsafe.Add(a, _consts[2]))
	kN = kM
	kO = rZ
	goto gb
gc:
	kM = 17036955
	goto gd
E:
	O = 0
	goto bo
f4:
	kW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kW {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = kW + 1
ge:
	kX = N + 8
	*(*int32)(unsafe.Add(a, uint32(kX))) = w
	if bd == 0 {
		goto aq
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kY {
		goto aq
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kZ
	if kZ != 0 {
		goto aq
	}
	Fn2144(m, bd)
	a = m.M
aq:
	r6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	r7 = Fn1464(m, N, r6)
	a = m.M
	if !(r7 <= -1) {
		O = N
		goto bo
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k0 {
		goto E
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k1
	if k1 != 0 {
		goto E
	}
	Fn2144(m, N)
	a = m.M
	goto E
f5:
	k2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < k2 {
		goto gf
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = k2 + 1
gf:
	k3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k3 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = k3 + 1
gg:
	sc = Fn1792(m, d, r8, O)
	a = m.M
	ef = sc
	goto bp
f7:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ef = -1
	goto bp
gh:
	uk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uk
	ul = *(*int32)(unsafe.Add(a, _consts[2]))
	um = Fn4103(m, ul, 17046746, b+80)
	a = m.M
	goto a
fH:
	si = *(*int32)(unsafe.Add(a, uint32(k7+16)))
	k8 = k6
	eg = c + si
	goto fI
fJ:
	k9 = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if k9&67108864 == 0 {
		goto gh
	}
	la = base.B2i32(k9&8388608 == 0)
	goto fK
fL:
	lg = eh
	ce = 16
	aM = eg
gi:
	sm = *(*int32)(unsafe.Add(a, uint32(c+436)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm+ce)))
	lh = Fn3114(m, sn, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = lh
	if lh == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = aL + ce + -16
	li = 4
	lj = 16
	*(*int32)(unsafe.Add(a, uint32(aM+li))) = lj
	lk = aM + 12
	so = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = so | lj
	ll = ce + li
	lm = lg + -1
	if lm != 0 {
		lg = lm
		ce = ll
		aM = aM + 20
		goto gi
	}
	cf = aL + ll + -16
	goto an
fP:
	sw = *(*int32)(unsafe.Add(a, uint32(lq+16)))
	lr = c + sw
	goto fQ
C:
	ci = ch
	goto fV
fU:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = sA
	*(*int32)(unsafe.Add(a, uint32(B+16))) = 0
	ch = B
	goto C
D:
	ck = cj
	goto f0
fZ:
	*(*int32)(unsafe.Add(a, uint32(C+20))) = sG
	*(*int32)(unsafe.Add(a, uint32(C+16))) = 0
	cj = C
	goto D
bn:
	tb = m.G0
	cn = tb - 16
	m.G0 = cn
	eo = Fn1801(m, d, 20277576)
	a = m.M
	if eo != 0 {
		goto gj
	}
	tc = Fn4117(m)
	a = m.M
	if tc != 0 {
		goto gk
	}
	l8 = 0
gl:
	ep = l8
bs:
	m.G0 = cn + 16
	if ep < 0 {
		goto a
	}
	th = Fn2667(m, c, 1, 0)
	a = m.M
	if th != 0 {
		goto a
	}
	ma = 20218128
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ma
	ti = 0
	tj = *(*int32)(unsafe.Add(a, _consts[50]))
	if tj == ti {
		goto gm
	}
	mb = ma
gn:
	Fn2696(m, c, mb, b+264, 0)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	tk = *(*int32)(unsafe.Add(a, uint32(mc)))
	if tk != 0 {
		mb = mc
		goto gn
	}
gm:
	md = c + 84
	tl = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(md))) = tl | 4096
	me = *(*int32)(unsafe.Add(a, uint32(c+168)))
	mf = *(*int32)(unsafe.Add(a, uint32(me+8)))
	if mf < 1 {
		goto gp
	}
	mg = mf
	eq = me + 16
gq:
	Q = *(*int32)(unsafe.Add(a, uint32(eq)))
	tm = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	tn = *(*int32)(unsafe.Add(a, uint32(tm+84)))
	if -1 < tn {
		goto gr
	}
	er = -1
	x = Fn1667(m, c)
	a = m.M
	if x == 0 {
		ac = er
		goto e
	}
	ab = Fn3363(m, c, 0)
	a = m.M
	if ab != 0 {
		goto gs
	}
	mh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mh {
		ac = er
		goto e
	}
	es = -1
	mi = mh + es
	*(*int32)(unsafe.Add(a, uint32(x))) = mi
	if mi == 0 {
		ey = es
		ez = x
		goto ar
	}
	ac = es
e:
	if ac < 0 {
		goto a
	}
gr:
	mB = mg + -1
	if mB != 0 {
		mg = mB
		eq = eq + 4
		goto gq
	}
gp:
	mC = c + 132
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	tw = m.G0
	aq = tw - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	mE = 1
	tx = *(*int32)(unsafe.Add(a, uint32(mD+24)))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(tx+6))))
	if ty != 0 {
		eA = mE
		goto bt
	}
gt:
	mF = 0
	tz = Fn1785(m, mD, aq+12, aq+8, aq+4, mF)
	a = m.M
	if tz == mF {
		eA = mE
		goto bt
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(tA+4)))
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(tB+87))))
	if tC&16 != 0 {
		goto gt
	}
	eA = 0
bt:
	m.G0 = aq + 16
	if eA != 0 {
		goto gu
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = tD
	mG = *(*int32)(unsafe.Add(a, _consts[51]))
	mH = b + 32
	tE = m.G0
	eB = tE - 16
	m.G0 = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = mH
	bk = Fn3064(m, 16851228, mH)
	a = m.M
	if bk != 0 {
		goto gv
	}
	cp = -1
as:
	m.G0 = eB + 16
	if cp == -1 {
		goto a
	}
gu:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if tG&2 == 0 {
		mS = mC
		goto gw
	}
	tH = *(*int32)(unsafe.Add(a, _consts[5]))
	tI = *(*int32)(unsafe.Add(a, uint32(c+180)))
	mO = tI + -1
	eD = tH + mO*28
	mP = eD + 91548
	if 10 < uint32(mO) {
		goto gx
	}
	mQ = eD + 97240
gy:
	tJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[28])))
	if tJ == c {
		goto gz
	}
	mR = mQ
gA:
	mS = mR + 16
gw:
	eE = *(*int32)(unsafe.Add(a, uint32(mS)))
	if eE == 0 {
		goto gB
	}
	tK = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tK+87))))
	if tL&32 != 0 {
		goto gC
	}
gB:
	Fn4147(m, 16960634, 4552)
	a = m.M
	D = 0
gD:
	if D == 0 {
		goto a
	}
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = m0
	tO = Fn1785(m, D, b+260, b+256, b+252, m0)
	a = m.M
	if tO == 0 {
		goto bu
	}
	eH = 20281320
gE:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m2 = m1 + 4
	bl = *(*int32)(unsafe.Add(a, uint32(m2)))
	cr = b + 264
	m3 = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, uint32(bl+192)))
	as = m3 + (ar^2535165)&4095*12
	tP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	if tP != ar {
		goto bv
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	if tQ != eH {
		goto bv
	}
	bm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	if bm != 0 {
		goto gF
	}
	eI = 1
bw:
	*(*int32)(unsafe.Add(a, uint32(cr))) = eI
bx:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bn == 1 {
		goto at
	}
	if bn&1 == 0 {
		goto gG
	}
	cs = bn & -2
	m8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m8 {
		ad = cs
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = m8 + 1
	ad = cs
by:
	t0 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	m9 = *(*int32)(unsafe.Add(a, uint32(t0+136)))
	if m9 != 0 {
		goto gH
	}
	bo = ad
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t4
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ng
	eK = 16
	nh = b + eK
	t5 = m.G0
	eL = t5 - eK
	m.G0 = eL
	t6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = nh
	ct = Fn875(m, t6, ng, bo, nh)
	a = m.M
	m.G0 = eL + eK
	ni = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ni {
		goto bz
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nj
	if nj != 0 {
		goto bz
	}
	Fn2144(m, bo)
	a = m.M
bz:
	if ct != 0 {
		goto gJ
	}
	nk = 12
	t7 = *(*int32)(unsafe.Add(a, uint32(c+nk)))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8+4)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9+nk)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ub
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t7
	nl = 0
	uc = m.G0
	eM = uc - 16
	m.G0 = eM
	ud = *(*int32)(unsafe.Add(a, _consts[0]))
	nm = ud + 88
	aR = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = nl
	if aR == nl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = b
	bp = Fn3064(m, 17045507, b)
	a = m.M
	if bp == 0 {
		goto bA
	}
	ue = Fn1145(m, aR, bp)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nn {
		goto bB
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = no
	if no != 0 {
		goto bB
	}
	Fn2144(m, bp)
	a = m.M
bB:
	if ue < 0 {
		goto bA
	}
	uf = 0
	ug = *(*int32)(unsafe.Add(a, _consts[0]))
	np = ug + 88
	cu = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(np))) = aR
	if cu == uf {
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nq {
		goto b
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nr
	if nr != 0 {
		goto b
	}
	Fn2144(m, cu)
	a = m.M
b:
	m.G0 = eM + 16
gK:
	ny = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ny {
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nz
	if nz != 0 {
		goto a
	}
	Fn2144(m, D)
	a = m.M
	goto a
f2:
	lQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if lQ == 20155656 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lQ
	s1 = *(*int32)(unsafe.Add(a, _consts[2]))
	s2 = Fn4103(m, s1, 16979775, b+48)
	a = m.M
	goto a
ap:
	sS = *(*int32)(unsafe.Add(a, _consts[55]))
	if sS != 20225472 {
		goto gM
	}
	lD = *(*int32)(unsafe.Add(a, _consts[56]))
	if lD != -1 {
		lM = lD
		goto bC
	}
gM:
	lE = Fn2165(m, ek)
	a = m.M
	if lE != -1 {
		lM = lE
		goto bC
	}
	cl = 0
	aN = Fn4125(m)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	lF = *(*int32)(unsafe.Add(a, _consts[2]))
	if sT == lF {
		goto gN
	}
	Fn4105(m, aN)
	a = m.M
	P = cl
	goto t
bC:
	sX = Fn1781(m, d, ek, lM, ap+12)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = sY
	goto t
gN:
	lG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if lG != 20193232 {
		goto gO
	}
	lI = 17036955
	lJ = lF
gP:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ek
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aN
	sW = Fn4103(m, lJ, lI, ap)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lK {
		P = cl
		goto t
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lL
	if lL != 0 {
		P = cl
		goto t
	}
	Fn2144(m, aN)
	a = m.M
	P = cl
	goto t
gO:
	sU = Fn2627(m, lG, 20193232)
	a = m.M
	if sU != 0 {
		goto gQ
	}
	lH = 17036996
gR:
	sV = *(*int32)(unsafe.Add(a, _consts[2]))
	lI = lH
	lJ = sV
	goto gP
gQ:
	lH = 17036955
	goto gR
gL:
	s3 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if s3 == 20155656 {
		goto gS
	}
	Fn4147(m, 16960744, 69)
	a = m.M
gT:
	em = 20277504
	s4 = m.G0
	bh = s4 - 16
	m.G0 = bh
	s5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if s5 != 20225472 {
		goto gU
	}
	lV = *(*int32)(unsafe.Add(a, _consts[56]))
	if lV != -1 {
		l7 = lV
		goto bD
	}
gU:
	lW = Fn2165(m, em)
	a = m.M
	if lW != -1 {
		l7 = lW
		goto bD
	}
	aO = Fn4125(m)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	lX = *(*int32)(unsafe.Add(a, _consts[2]))
	if s6 == lX {
		goto gV
	}
	Fn4105(m, aO)
	a = m.M
	bi = -1
F:
	m.G0 = bh + 16
	if bi < 0 {
		goto a
	}
	goto bn
gS:
	if c == 0 {
		goto bE
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lR + 1
bE:
	lS = P + 8
	cm = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = c
	if cm == 0 {
		goto au
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lT {
		goto au
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lU
	if lU != 0 {
		goto au
	}
	Fn2144(m, cm)
	a = m.M
au:
	goto gT
bD:
	ta = Fn1813(m, d, em, l7)
	a = m.M
	bi = ta
	goto F
gV:
	lY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if lY != 20193232 {
		goto gW
	}
	l3 = 17036955
	l4 = lX
gX:
	*(*int32)(unsafe.Add(a, uint32(bh))) = em
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aO
	s9 = Fn4103(m, l4, l3, bh)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l5 {
		bi = -1
		goto F
	}
	en = -1
	l6 = l5 + en
	*(*int32)(unsafe.Add(a, uint32(aO))) = l6
	if l6 != 0 {
		bi = en
		goto F
	}
	Fn2144(m, aO)
	a = m.M
	bi = en
	goto F
gW:
	s7 = Fn2627(m, lY, 20193232)
	a = m.M
	if s7 != 0 {
		goto gY
	}
	lZ = 17036996
gZ:
	s8 = *(*int32)(unsafe.Add(a, _consts[2]))
	l3 = lZ
	l4 = s8
	goto gX
gY:
	lZ = 17036955
	goto gZ
gj:
	l9 = *(*int32)(unsafe.Add(a, uint32(eo+4)))
	if l9 == 20155656 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = l9
	td = *(*int32)(unsafe.Add(a, _consts[2]))
	te = Fn4103(m, td, 16979721, cn)
	a = m.M
	ep = -1
	goto bs
gk:
	l8 = -1
	goto gl
g0:
	tf = Fn888(m, eo, d)
	a = m.M
	tg = Fn1812(m, d, 20277576)
	a = m.M
	ep = tg >> 31
	goto bs
ar:
	Fn2144(m, ez)
	a = m.M
	ac = ey
	goto e
gs:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(Q+84))))
	if to&2 == 0 {
		goto g1
	}
	tp = *(*int32)(unsafe.Add(a, _consts[5]))
	tq = *(*int32)(unsafe.Add(a, uint32(Q+180)))
	mj = tq + -1
	et = tp + mj*28
	mk = et + 91548
	if 10 < uint32(mj) {
		goto g2
	}
	ml = et + 97240
g3:
	tr = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
	if tr == Q {
		goto g4
	}
	mm = ml
g5:
	mn = mm + 20
g6:
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	if mo != 0 {
		ew = mo
		goto bF
	}
	bj = Fn1776(m)
	a = m.M
	if bj == 0 {
		goto g7
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(Q+84))))
	if ts&2 == 0 {
		goto g8
	}
	tt = *(*int32)(unsafe.Add(a, _consts[5]))
	tu = *(*int32)(unsafe.Add(a, uint32(Q+180)))
	mp = tu + -1
	eu = tt + mp*28
	mq = eu + 91548
	if 10 < uint32(mp) {
		goto g9
	}
	mr = eu + 97240
ha:
	tv = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28])))
	if tv == Q {
		goto hb
	}
	ms = mr
hc:
	*(*int32)(unsafe.Add(a, uint32(ms+20))) = bj
	ew = bj
bF:
	ex = Fn1807(m, ew, x, ab)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mx {
		goto bG
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = my
	if my != 0 {
		goto bG
	}
	Fn2144(m, ab)
	a = m.M
bG:
	mz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mz {
		ac = ex
		goto e
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mA
	if mA != 0 {
		ac = ex
		goto e
	}
	ey = ex
	ez = x
	goto ar
g1:
	mn = Q + 180
	goto g6
g2:
	ml = mk
	goto g3
g4:
	mm = mk
	goto g5
g8:
	*(*int32)(unsafe.Add(a, uint32(Q+180))) = bj
	ew = bj
	goto bF
g7:
	mt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mt {
		goto bH
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mu
	if mu != 0 {
		goto bH
	}
	Fn2144(m, x)
	a = m.M
bH:
	mv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mv {
		ac = er
		goto e
	}
	ev = -1
	mw = mv + ev
	*(*int32)(unsafe.Add(a, uint32(ab))) = mw
	if mw == 0 {
		ey = ev
		ez = ab
		goto ar
	}
	ac = ev
	goto e
g9:
	mr = mq
	goto ha
hb:
	ms = mq
	goto hc
gv:
	eC = 0
	tF = *(*int32)(unsafe.Add(a, _consts[51]))
	if mG != 0 {
		goto hd
	}
	mI = tF
he:
	mJ = 0
	co = Fn3416(m, bk, mI, 1, mJ, mJ)
	a = m.M
	if co != 0 {
		goto hf
	}
	aP = -1
av:
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		cp = aP
		goto as
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		cp = aP
		goto as
	}
	Fn2144(m, bk)
	a = m.M
	cp = aP
	goto as
hf:
	mK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mK {
		aP = eC
		goto av
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mL
	if mL != 0 {
		aP = eC
		goto av
	}
	Fn2144(m, co)
	a = m.M
	aP = eC
	goto av
hd:
	mI = mG
	goto he
gx:
	mQ = mP
	goto gy
gz:
	mR = mP
	goto gA
gC:
	eF = 0
	cq = Fn1844(m, eE, eF)
	a = m.M
	if cq == eF {
		mZ = eF
		goto hg
	}
	mT = *(*int32)(unsafe.Add(a, _consts[5]))
	mU = *(*int32)(unsafe.Add(a, uint32(mT+3836)))
	mV = mU + 4
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	eG = cq + -8
	*(*int32)(unsafe.Add(a, uint32(mW))) = eG
	mX = cq + -4
	tM = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mW | tM&3
	mY = mT + 3824
	tN = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = tN + 1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mU
	*(*int32)(unsafe.Add(a, uint32(mV))) = eG
	mZ = cq
hg:
	D = mZ
	goto gD
bu:
	nC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nC {
		goto bI
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nD
	if nD != 0 {
		goto bI
	}
	Fn2144(m, D)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	nE = 0
	bq = Fn859(m, 20220880, b+264, 2, nE)
	a = m.M
	if bq == nE {
		goto a
	}
	br = Fn2167(m, bq, 20279076)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nF {
		goto bJ
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nG
	if nG != 0 {
		goto bJ
	}
	Fn2144(m, bq)
	a = m.M
bJ:
	if br == 0 {
		goto a
	}
	nH = 0
	uj = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = Fn851(m, uj, br, nH, nH, l2)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nI {
		goto bK
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nJ
	if nJ != 0 {
		goto bK
	}
	Fn2144(m, br)
	a = m.M
bK:
	if cw == 0 {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nK {
		aS = b
		aT = c
		aU = e
		goto L
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nL
	if nL != 0 {
		aS = b
		aT = c
		aU = e
		goto L
	}
	Fn2144(m, cw)
	a = m.M
	aS = b
	aT = c
	aU = e
	goto L
bv:
	if ar != 0 {
		aQ = ar
		goto G
	}
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(bl+206))))
	if 999 < uint32(tR) {
		aQ = ar
		goto G
	}
	tS = *(*int32)(unsafe.Add(a, _consts[57]))
	if tS != 20225472 {
		aQ = ar
		goto G
	}
	tT = *(*int32)(unsafe.Add(a, _consts[58]))
	if 100 < tT {
		aQ = ar
		goto G
	}
	tU = Fn2617(m, m3, bl)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(bl+192)))
	aQ = tV
G:
	tW = Fn2632(m, bl, eH, cr)
	a = m.M
	if -1 < tW {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = 1
	goto bx
gF:
	m4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if !(m4 < 1073741824) {
		eI = bm | 1
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = m4 + 1
	eI = bm
	goto bw
hh:
	if aQ == 0 {
		goto u
	}
	tX = *(*int32)(unsafe.Add(a, _consts[57]))
	if tX != 20225472 {
		goto u
	}
	tY = *(*int32)(unsafe.Add(a, _consts[58]))
	if 100 < tY {
		goto u
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54]))) = tZ & -2
	eJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	m5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < m5 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = m5 + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[52]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53]))) = eH
	m6 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < m6 {
		goto u
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = m7
	if m7 != 0 {
		goto u
	}
	Fn2144(m, eJ)
	a = m.M
u:
	goto bx
H:
	ui = Fn1785(m, D, b+260, b+256, b+252, 0)
	a = m.M
	if ui != 0 {
		goto gE
	}
	goto bu
gJ:
	nA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nA {
		goto H
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nB
	if nB != 0 {
		goto H
	}
	Fn2144(m, ct)
	a = m.M
	goto H
at:
	nd = 0
	t2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ne = *(*int32)(unsafe.Add(a, uint32(t2+88)))
	if ne == nd {
		nf = nd
		goto hj
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(ne+4)))
	nf = t3
hj:
	if nf == 0 {
		goto H
	}
	goto gK
gG:
	if bn == 0 {
		goto at
	}
	ad = bn
	goto by
gH:
	t1 = *(*int32)(unsafe.Add(a, uint32(m2)))
	na = m.T0[m9].(func(*base.Module, int32, int32, int32) int32)(m, ad, m1, t1)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nb {
		goto bL
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nc
	if nc != 0 {
		goto bL
	}
	Fn2144(m, ad)
	a = m.M
bL:
	if na != 0 {
		bo = na
		goto gI
	}
	goto at
bA:
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	ns = eN + 88
	at = *(*int32)(unsafe.Add(a, uint32(ns)))
	if at == 0 {
		*(*int32)(unsafe.Add(a, uint32(ns))) = aR
		goto b
	}
	uh = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if uh == 0 {
		goto hk
	}
	eO = eN + 88
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(eO))) = nt
	Fn1104(m, at, aR)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = at
	if cv == nt {
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nu {
		goto b
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nv
	if nv != 0 {
		goto b
	}
	Fn2144(m, cv)
	a = m.M
	goto b
hk:
	*(*int32)(unsafe.Add(a, uint32(eN+88))) = aR
	nw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nw {
		goto b
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nx
	if nx != 0 {
		goto b
	}
	Fn2144(m, at)
	a = m.M
	goto b
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, fw, b, fx, S, H, i, j, b3, b4, fy, fz, be, an, fA, I int32
	var bf, b5, b6, fB, b7, b8, bg, bh, fC, fD, fE, fF, fG, bi, fH, fI int32
	var fJ, J, fK, fL, ae, b9, fM, fN, fO, T, U, fP, s, ca, cb, fQ int32
	var fR, cc, ao, cd, fS, K, fT, bj, ce, ap, fU, fV, cf, fW, w, fX int32
	var cg, q, ch, fY, fZ, ci, cj, bk, ck, aq, f0, f1, cl, cm, cn, f2 int32
	var co, af, f3, f4, cp, cq, f5, f6, ag, f7, f8, cr, cs, ct, cu, cv int32
	var cw, t, f9, cx, ga, gb, k, cy, cz, gc, cA, gd, cB, ge, cC, gf int32
	var cD, gg, gh, ah, gi, gj, cE, gk, gl, gm, gn, ar, gp, gq, gr, as int32
	var cF, gs, cG, gt, gu, cH, bl, gv, cI, bm, at, V, bn, bo, gw, gx int32
	var cJ, cK, l, c, ai, au, cL, gy, cM, gz, gA, gB, gC, cN, cO, av int32
	var cP, L, cQ, gD, bp, aw, gE, gF, gG, bq, br, bs, bt, bu, bv, cR int32
	var cS, ax, ay, az, aA, aB, aC, gH, gI, W, cT, aD, g, X, cU, cV int32
	var cW, x, y, gJ, gK, gL, gM, gN, h, gO, bw, cX, gP, gQ, cY, gR int32
	var cZ, gS, c0, c1, c2, gT, gU, aE, c3, c4, N, O, c5, gV, gW, c6 int32
	var c7, c8, c9, gX, gY, da, gZ, db, dc, dd, de, g0, g1, df, g2, n int32
	var g3, bx, dg, dh, g4, P, by, di, dj, g5, dk, dl, bz, bA, g6, g7 int32
	var g8, g9, ha, bB, hb, hc, dm, dn, aF, aG, do, dp, dq, dr, aH, ds int32
	var dt, hd, he, du, dv, dw, dx, dy, dz, hf, aI, aJ, dA, dB, dC, dD int32
	var aK, dE, dF, hg, z, u, A, B, C, D, hh, hi, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, Y, aj, Z, ak, dQ, hj, dR, dS, v, hk int32
	var hl, dT, dU, dV, dW, dX, dY, bC, dZ, hm, d0, d1, bD, o, p, aL int32
	var aM, d2, hn, E, bE, ho, hp, hq, bF, hr, hs, aN, d3, aO, d4, aP int32
	var d5, d6, d7, aQ, aR, d8, ht, hu, bG, d9, ea, aS, eb, ec, hv, F int32
	var bH, hw, hx, hy, bI, hz, hA, aT, ed, aU, ee, aV, ef, eg, eh, aW int32
	var aX, hB, hC, G, d, hD, aY, ei, ej, aZ, ek, el, a0, em, en, hE int32
	var hF, hG, eo, f, al, hH, bJ, hI, hJ, hK, bK, bL, hL, bM, a1, ep int32
	var hM, aa, hN, hO, bN, eq, a2, er, es, hP, hQ, hR, et, bO, bP, bQ int32
	var eu, ab, hS, bR, hT, bS, hU, hV, hW, hX, hY, ev, ew, hZ, h0, h1 int32
	var ex, ey, a3, ez, eA, bT, eB, h2, bU, a4, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ib, ic, a5, id int32
	var ie, ig, ih, eM, eN, ii, ij, eO, eP, eQ, eR, bV, eS, eT, a6, ik int32
	var e, il, eU, Q, a7, bW, eV, im, eW, eX, in, eY, io, r, eZ, e0 int32
	var e1, e2, e3, e4, ip, a8, e5, e6, a9, e7, e8, ba, e9, fa, fb, fc int32
	var fd, fe, bX, bb, iq, ff, bY, ir, bc, is, R, bZ, fg, it, fh, b0 int32
	var iu, iv, iw, ix, iy, ac, fi, fj, ad, fk, iz, fl, iA, fm, fn, fo int32
	var iB, iC int32
	var iD, iE, iF, iG, iH, iI, fp, fq, fr, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, b1, bd, iR, iS, iT, iU, iV, iW, iX, fs, iY, iZ, i0, i1, i2 int64
	var b2, i3, i4, ft, i5, fu, i6, fv, i7, i8, i9 int64
	_, _, _ = fO, gq, iq
	am = 0
	fw = m.G0
	b = fw - 560
	m.G0 = b
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8966(m, b+16, fx, S)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == am {
		goto ap
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto aq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= b3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 + 1
ar:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn8967(m, b+32, H)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(b4)
	fy = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = fy + 1
	fz = *(*int32)(unsafe.Add(a, uint32(l4)))
	be = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fz != be {
		bi = be
		goto N
	}
	an = 1
	fA = m.G0
	I = fA - 16
	m.G0 = I
	bf = an + be
	if uint32(an) <= uint32(bf) {
		goto as
	}
	b5 = 0
	Fn8633(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ad = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	iz = Fn8694(m, fj, l2, b+32)
	a = m.M
	fl = iz & 255
	if fl != 39 {
		fm = fl
		goto av
	}
	iA = Fn8695(m, fj, l2)
	a = m.M
	fm = iA & 255
av:
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fn {
		goto O
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fo
	if fo != 0 {
		goto O
	}
	Fn2144(m, ad)
	a = m.M
O:
	Fn9074(m, b+224, fm, l2, l4, l3)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if iB == -1 {
		goto aw
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iC
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	goto b
n:
	bb = Fn12723(m, 14)
	a = m.M
	if bb == 0 {
		goto at
	}
	iq = 0
	i7 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(bb)+6)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bb))) = i8
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= ff {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ff + 1
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	ir = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bY != ir {
		goto P
	}
	bc = l3 + 144
	is = m.G0
	R = is - 16
	m.G0 = R
	bZ = 4
	fg = *(*int32)(unsafe.Add(a, uint32(bc)))
	it = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fh = fg << 1
	if uint32(bZ) < uint32(fh) {
		goto ay
	}
	b0 = bZ
az:
	Fn8635(m, R+bZ, fg, it, b0, 4, 36)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if iu != 1 {
		goto aA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, iv, iw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2144(m, H)
	a = m.M
	goto b
a:
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
R:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto b
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto b
	}
	goto Q
e:
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto S
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto S
	}
	Fn2144(m, G)
	a = m.M
S:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto T
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		goto T
	}
	Fn2144(m, d)
	a = m.M
T:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ip == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a8 == 0 {
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e5 {
		goto i
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6
	if e6 != 0 {
		goto i
	}
	Fn2144(m, a8)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a9 == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto o
	}
	Fn2144(m, a9)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ba == 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e9 {
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fa
	if fa != 0 {
		goto a
	}
	Fn2144(m, ba)
	a = m.M
	goto a
U:
	if i == 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
V:
	Fn8968(m, b+224)
	a = m.M
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if hm == 0 {
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(bC) < uint32(d0) {
		goto aC
	}
aB:
	d1 = b + 509
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	o = b + 248
	p = b + 232
	aL = bD
	aM = dZ
j:
	d2 = b + 8
	hn = m.G0
	E = hn - 16
	m.G0 = E
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE != 0 {
		goto aD
	}
	aQ = p
	aR = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d2))) = aR
	m.G0 = E + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d8 == 0 {
		goto aE
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = ht
	d = d8
aF:
	if d != 0 {
		goto aG
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hD == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aY == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		goto k
	}
	Fn2144(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aZ == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = el
	if el != 0 {
		goto q
	}
	Fn2144(m, aZ)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a0 == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en != 0 {
		goto r
	}
	Fn2144(m, a0)
	a = m.M
r:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if hE == -1 {
		goto W
	}
	Fn9096(m, b+224, l1+80, b+28, b+216, l1, l3, ah)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hF == -1 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hG
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto a
f:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto X
	}
	Fn2144(m, l)
	a = m.M
X:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto Y
	}
	Fn2144(m, c)
	a = m.M
Y:
	Fn8968(m, b+224)
	a = m.M
	goto U
c:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[62]))
	if hk < hl {
		goto aH
	}
	Fn8601(m, v)
	a = m.M
	goto f
Z:
	v = c
	goto c
aI:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i1
	Fn9002(m, l0, b+376)
	a = m.M
	if i == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	Fn8968(m, b+32)
	a = m.M
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
	bX = ae
	goto n
aa:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if gi == 0 {
		goto ab
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gj&1 != 0 {
		goto ab
	}
	as = l1 + 72
ac:
	base.MemoryCopy(m, b+224, b+32, int32(144))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cF == gs {
		bC = 0
		dZ = am
		goto V
	}
	cG = b + 549
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	cI = 0
	bm = cF
	at = cI
	V = cI
	bn = am
	bo = am
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bm + 1
	gw = *(*int32)(unsafe.Add(a, uint32(b)+232))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if 16 < uint32(gx) {
		goto aL
	}
	cJ = b + 228
aM:
	cK = cJ + bm<<3
	l = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	c = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l
	if uint32(bl) <= uint32(V) {
		goto ad
	}
	ai = cH + V*36
	au = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if au != c {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= cL {
		cM = au
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	gy = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	cM = gy
aN:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	g = cM
	X = ai
	cU = V
	cV = gz
	cW = gA
	x = bn
	y = bo
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+33)))
	gK = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn8950(m, b+376, gu, gt, b+372, l, X, l3, gK)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gL == 0 {
		goto aP
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iR
	Fn9002(m, l0, b+440)
	a = m.M
	v = g
	goto c
aQ:
	t = b + 224
	f9 = 20539396
	cx = b + 376
	ga = 0
	gb = m.G0
	k = gb - 64
	m.G0 = k
	cy = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ga
	cz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cy
	iL = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(k))) = iL
	gc = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gc
	cA = 20539400
	gd = *(*int32)(unsafe.Add(a, _consts[63]))
	if gd != 2 {
		goto aR
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cA
	Fn4273(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = cy
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ge == cB {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = k + 64
	gg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gg != 0 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ah = gh
	goto aa
aS:
	fO = 0
	iE = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(J)+31)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(J))) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 167503724544
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = -4294967257
	T = b + 184
	U = b + 224
	fP = m.G0
	s = fP - 32
	m.G0 = s
	ca = Fn8818(m)
	a = m.M
	Fn8799(m, s+4, U)
	a = m.M
	if ca == 2 {
		goto aT
	}
	Fn4821(m, ca)
	a = m.M
aT:
	cb = -1
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[62]))
	cc = fR + cb
	*(*int32)(unsafe.Add(a, _consts[62])) = cc
	ao = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if ao == fQ {
		goto u
	}
	if 0 < cc {
		goto aU
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if S == 20198636 {
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fK != 0 {
		goto aV
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fL == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if ae != 0 {
		goto aW
	}
	bX = 0
	goto n
aq:
	J = Fn12723(m, 39)
	a = m.M
	if J != 0 {
		goto aS
	}
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bi + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fI = 123
	*(*uint8)(unsafe.Add(a, uint32(fH+bi))) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 19599460
	fJ = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 559
	if fJ != 2 {
		goto aQ
	}
	ah = 20539400
	goto aa
aX:
	fG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bi = fG
	goto N
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b7 = 8
	b8 = b6 << 1
	if uint32(bf) < uint32(b8) {
		goto aY
	}
	bg = bf
aZ:
	if uint32(bg) < uint32(b7) {
		goto a0
	}
	bh = bg
a1:
	Fn8635(m, I+4, b6, fB, bh, an, an)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fC != 1 {
		goto a2
	}
	fD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, fD, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bg = b8
	goto aZ
a0:
	bh = b7
	goto a1
a2:
	fF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bh
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fF
	m.G0 = I + 16
	goto aX
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+376)
	Fn8591(m, b+224, 16780778, b+32)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fM == -1 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fN
	iD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iD
	goto b
aW:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 < 1073741824 {
		goto aJ
	}
	bX = ae
	goto n
a3:
	q = b + 224
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if ch == 2 {
		goto v
	}
	if ch != 0 {
		goto a4
	}
	fY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if fY == 0 {
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = fZ
a5:
	Fn12725(m, co)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if af == 0 {
		goto l
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f3 < f4 {
		goto a6
	}
	Fn8601(m, af)
	a = m.M
l:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if f5 < 1 {
		goto a7
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn12725(m, f6)
	a = m.M
a7:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ag == 0 {
		goto m
	}
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f7 < f8 {
		goto a8
	}
	Fn8601(m, ag)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Fn9002(m, l0, b+184)
	a = m.M
	if i == 0 {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw == 0 {
		goto Q
	}
	goto b
u:
	fS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fS != -1 {
		goto ba
	}
	ce = cb
	fr = fp
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if ap == 0 {
		goto x
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[62]))
	if fU < fV {
		goto bc
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd + 1
	goto u
x:
	fW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = fW
	iJ = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = iJ
	w = Fn12722(m, 32)
	a = m.M
	if w == 0 {
		goto bd
	}
	fX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fX
	iK = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = iK
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ce
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cg)
	m.G0 = s + 32
	goto a3
be:
	Fn8633(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	K = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if K != 0 {
		goto bf
	}
	fq = 1
bg:
	ce = K
	fr = base.I64_extend_i32_u(K)<<32 | fq
	goto bb
bf:
	fT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bj = Fn12722(m, K)
	a = m.M
	if bj == 0 {
		goto be
	}
	if K == 0 {
		goto bh
	}
	base.MemoryCopy(m, bj, fT, K)
bh:
	fq = base.I64_extend_i32_u(bj)
	goto bg
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf + 1
	goto x
bd:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cj == 0 {
		goto bi
	}
	bk = ci
	ck = cj
bj:
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f0 < f1 {
		goto bk
	}
	Fn8601(m, aq)
	a = m.M
y:
	cn = ck + -1
	if cn != 0 {
		bk = bk + 4
		ck = cn
		goto bj
	}
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f2 == 0 {
		goto v
	}
	co = ci
	goto a5
bk:
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto y
	}
	Fn2144(m, aq)
	a = m.M
	goto y
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto l
	}
	Fn2144(m, af)
	a = m.M
	goto l
m:
	goto a9
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto m
	}
	Fn2144(m, ag)
	a = m.M
	goto m
aR:
	Fn8982(m, k+24, f9, k)
	a = m.M
	iM = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if iM == 1 {
		iN = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = iQ
		*(*int32)(unsafe.Add(a, uint32(t))) = 1
		goto t
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	gf = *(*int32)(unsafe.Add(a, _consts[70]))
	if gf != 0 {
		goto bl
	}
	cD = cC
bm:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cD
	goto t
bl:
	cD = cA
	goto bm
ab:
	cE = 20539504
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if gk == 3 {
		as = cE
		goto ac
	}
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	switch gl {
	default:
	case 2:
		goto bn
	case 3:
		goto bo
	}
	gm = 0
	gn = 2
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(gn)
	ar = Fn12722(m, 112)
	a = m.M
	if ar == gm {
		goto bp
	}
	gp = 32
	*(*uint8)(unsafe.Add(a, uint32(ar)+8)) = uint8(gp)
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	gq = 0
	gr = 3
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(gr)
	*(*int32)(unsafe.Add(a, _consts[72])) = ar
bo:
	as = cE
	goto ac
bn:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	cJ = gw
	goto aM
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dQ != hj {
		bm = dQ
		at = Y
		V = aj
		bn = Z
		bo = ak
		goto aK
	}
	bC = Y
	dZ = Z
	goto V
ae:
	Fn2144(m, c)
	a = m.M
	Y = dM
	aj = dN
	Z = dO
	ak = dP
	goto g
d:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[62]))
	if hh < hi {
		goto bq
	}
	Fn8601(m, u)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto af
	}
	Fn2144(m, l)
	a = m.M
af:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		Y = A
		aj = B
		Z = C
		ak = D
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		Y = A
		aj = B
		Z = C
		ak = D
		goto g
	}
	dM = A
	dN = B
	dO = C
	dP = D
	goto ae
br:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	hg = m.G0
	z = hg - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aD
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fs | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fs | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19581408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	N = cU + 1
	O = at + gJ
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if c5 == 0 {
		goto bu
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= c6 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c6 + 1
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = g
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gW
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gV
	gX = *(*int32)(unsafe.Add(a, uint32(c5)))
	gY = *(*int32)(unsafe.Add(a, uint32(X)))
	if gY != 0 {
		goto bw
	}
	da = 20
bx:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if db == 2 {
		goto by
	}
	dc = db
bz:
	if dc&1 != 0 {
		goto bA
	}
	dd = 20
bB:
	de = X + dd
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	Fn9084(m, b+376, b+216, g0, g1)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if df != -1 {
		dn = df
		goto ag
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if g2 == 1 {
		goto br
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+220))
	g3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 < uint32(g3-bx) {
		bB = bx
		goto ah
	}
	dg = 2
	dh = 1
	g4 = m.G0
	P = g4 - 16
	m.G0 = P
	by = dg + bx
	if uint32(dg) <= uint32(by) {
		goto bC
	}
	di = 0
	Fn8633(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c
	if gv&255 == 2 {
		goto bE
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if gM != 1 {
		u = c
		A = at
		B = V
		C = L
		D = W
		goto d
	}
	gN = m.G0
	h = gN - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 424
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(h+12)
	Fn8591(m, h+52, 16963301, h+16)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(gO)))
	cX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cX {
		cY = bw
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cX + 1
	gP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cY = gQ
bF:
	gR = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, h+32, gR)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cY
	iV = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = iV
	gS = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gS
	c0 = h + 16
	Fn8924(m, b+376, c0)
	a = m.M
	Fn8798(m, c0)
	a = m.M
	m.G0 = h + 64
	Fn9002(m, l0, b+376)
	a = m.M
	goto Z
ad:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+87)))
	if gC&16 != 0 {
		goto bG
	}
	cN = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < cN {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = cN + 1
bH:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
bI:
	av = Fn12723(m, 8)
	a = m.M
	if av == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	ax = 0
	ay = av
	az = 19765972
	aA = bn & -256
	aB = 1
	bd = 0
	aC = bo
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aA
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(gI)
	Fn9002(m, l0, b+376)
	a = m.M
	goto f
bJ:
	W = *(*int32)(unsafe.Add(a, uint32(b)+376))
	cT = Fn8949(m, l1+8, L, W)
	a = m.M
	if cT == 0 {
		goto bD
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(bl) <= uint32(aD) {
		goto bs
	}
	g = c
	X = cH + aD*36
	cU = aD
	cV = W
	cW = L
	x = L
	y = W
	goto aO
bG:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	L = Fn3114(m, c, b+376)
	a = m.M
	if L != 0 {
		goto bJ
	}
	cQ = b + 520
	gD = m.G0
	bp = gD - 16
	m.G0 = bp
	aw = Fn4125(m)
	a = m.M
	if aw == 0 {
		goto bL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gF = *(*int32)(unsafe.Add(a, _consts[74]))
	if gF == 2 {
		goto bM
	}
	Fn8564(m, bp+15)
	a = m.M
bM:
	gG = *(*int32)(unsafe.Add(a, _consts[75]))
	if gE == gG {
		goto bN
	}
	Fn8565(m, cQ, aw)
	a = m.M
bO:
	m.G0 = bp + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+544))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+536))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+520))
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		ax = bq
		ay = bs
		az = br
		aA = bv
		aB = bt
		bd = b1
		aC = bu
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		ax = bq
		ay = bs
		az = br
		aA = bv
		aB = bt
		bd = b1
		aC = bu
		goto A
	}
	Fn2144(m, c)
	a = m.M
	ax = bq
	ay = bs
	az = br
	aA = bv
	aB = bt
	bd = b1
	aC = bu
	goto A
bN:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8566(m, cQ)
	a = m.M
	goto bO
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c2
	Fn9083(m, b+376, l1, b+424, b+420, l3, ah, as, b+216)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gT != -1 {
		gU = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gU
		iW = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iW
		Fn8954(m, b+440)
		a = m.M
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c2
	if aE == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4
	if c4 != 0 {
		goto B
	}
	Fn2144(m, aE)
	a = m.M
B:
	u = c
	A = at
	B = V
	C = L
	D = W
	goto d
bQ:
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(hf)
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	if aJ == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dB
	if dB != 0 {
		goto C
	}
	Fn2144(m, aJ)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD
	if dD != 0 {
		goto D
	}
	Fn2144(m, aI)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c7
	if aK == 0 {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	Fn2144(m, aK)
	a = m.M
	u = g
	A = O
	B = N
	C = x
	D = y
	goto d
bu:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[62]))
	if hd < he {
		goto bR
	}
	Fn8601(m, g)
	a = m.M
E:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ai
	}
	Fn2144(m, l)
	a = m.M
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		Y = O
		aj = N
		Z = x
		ak = y
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz == 0 {
		dM = O
		dN = N
		dO = x
		dP = y
		goto ae
	}
	Y = O
	aj = N
	Z = x
	ak = y
	goto g
bw:
	da = 0
	goto bx
by:
	dc = gZ
	goto bz
bA:
	dd = da
	goto bB
ag:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	if aF == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		goto F
	}
	Fn2144(m, aF)
	a = m.M
F:
	if aG == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr
	if dr != 0 {
		goto G
	}
	Fn2144(m, aG)
	a = m.M
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c7
	if aH == 0 {
		v = g
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		v = g
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		v = g
		goto c
	}
	Fn2144(m, aH)
	a = m.M
	v = g
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bB + 2
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hc = 8250
	*(*uint16)(unsafe.Add(a, uint32(hb+bB))) = uint16(hc)
	Fn8997(m, b+376, gX+8, b+420, n, l3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if dm == -1 {
		goto bQ
	}
	dn = dm
	goto ag
bS:
	ha = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = ha
	goto ah
bC:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = 8
	dl = dj << 1
	if uint32(by) < uint32(dl) {
		goto bT
	}
	bz = by
bU:
	if uint32(bz) < uint32(dk) {
		goto bV
	}
	bA = bz
bW:
	Fn8635(m, P+4, dj, g5, bA, dh, dh)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if g6 != 1 {
		goto bX
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, g7, g8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	bz = dl
	goto bU
bV:
	bA = dk
	goto bW
bX:
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g9
	m.G0 = P + 16
	goto bS
bR:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
	goto E
bq:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto z
	}
	Fn2144(m, u)
	a = m.M
	goto z
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
	goto f
bY:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	io = m.G0
	r = io - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 559
	fv = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(fv)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(fv)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	ik = m.G0
	e = ik - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0
	fu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fu | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fu | base.I64_extend_i32_u(e+8)
	Fn8591(m, e+52, 16777605, e+16)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if Q != 0 {
		goto b1
	}
	bW = 1
aj:
	if a6 == 0 {
		goto ak
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eV < 1073741824 {
		goto b2
	}
ak:
	im = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, e+52, im)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= eW {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eX
	i6 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i6
	in = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = in
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	eY = e + 16
	Fn8924(m, b+224, eY)
	a = m.M
	Fn8798(m, eY)
	a = m.M
	if il == eX {
		goto b4
	}
	Fn12725(m, eU)
	a = m.M
b4:
	m.G0 = e + 64
	Fn9002(m, l0, b+224)
	a = m.M
	goto U
aD:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if ho != hp {
		goto b5
	}
	hq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if hq == -1 {
		goto b6
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bF
	hr = Fn1786(m, bE, b+236, E+8, E+12)
	a = m.M
	if hr == bF {
		goto b7
	}
	hs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = hs + -1
	aN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
b8:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		aQ = aO
		aR = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4 + 1
	aQ = aO
	aR = aN
	goto p
b6:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP == 0 {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto H
	}
	Fn2144(m, aP)
	a = m.M
H:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	aQ = p
	aR = d7
	goto p
aE:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hu != 1 {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d9
	if bG == d9 {
		goto al
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aS == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto I
	}
	Fn2144(m, aS)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bG
	goto j
al:
	hv = m.G0
	F = hv - 16
	m.G0 = F
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH != 0 {
		goto b9
	}
	aW = o
	aX = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	m.G0 = F + 16
	hB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(b)))
	G = hB
	d = hC
	goto aF
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if hw != hx {
		goto ca
	}
	hy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hy == -1 {
		goto cb
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bI
	hz = Fn1786(m, bH, b+252, F+8, F+12)
	a = m.M
	if hz == bI {
		goto cc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hA + -1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ed + 1
cd:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ee {
		aW = aU
		aX = aT
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ee + 1
	aW = aU
	aX = aT
	goto J
cb:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if aV == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto K
	}
	Fn2144(m, aV)
	a = m.M
K:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	aW = o
	aX = eh
	goto J
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = G
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+87)))
	if h1&16 != 0 {
		goto ce
	}
	ex = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < ex {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = ex + 1
cf:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
cg:
	a3 = Fn12723(m, 8)
	a = m.M
	if a3 == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	ez = 0
	eF = ez
	eG = ez
	eH = a3
	eI = 1
	eJ = aL
	eK = 19765972
	eL = aM
	ft = 0
ch:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eL
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(ib)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eJ<<8 | eF
	Fn9002(m, l0, b+376)
	a = m.M
	goto e
W:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eo&1 != 0 {
		goto b0
	}
	if eo&65280 == 0 {
		goto am
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+220))
	al = f + 12
	hH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bJ = hH + -1
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bJ
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(al)+12)))
	if hI != 0 {
		goto ci
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = hJ
L:
	hS = *(*int32)(unsafe.Add(a, uint32(f)))
	if hS != ab {
		bS = ab
		goto cj
	}
	bR = 1
	Fn8631(m, f, ab, bR, bR, bR)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = hT
cj:
	hU = 255
	*(*uint8)(unsafe.Add(a, uint32(b+424))) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bS + 1
	hV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hW = 125
	*(*uint8)(unsafe.Add(a, uint32(hV+bS))) = uint8(hW)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if hX == 255 {
		goto am
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 376
	hY = Fn9132(m, b+440, b+224)
	a = m.M
	if hY != 0 {
		goto bZ
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+380))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if b2&255 != 3 {
		goto ck
	}
	ew = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	hZ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	m.T0[hZ].(func(*base.Module, int32))(m, ew)
	a = m.M
ck:
	if ev != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i3
		*(*int32)(unsafe.Add(a, uint32(l0))) = ev
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ci:
	hK = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hK != bK {
		bM = bK
		goto cl
	}
	bL = 1
	Fn8631(m, f, bK, bL, bL, bL)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = hL
cl:
	a1 = bM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = 10
	*(*uint8)(unsafe.Add(a, uint32(ep+bM))) = uint8(hM)
	if bJ == 0 {
		ab = a1
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aa == 0 {
		ab = a1
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)))
	hO = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = hO
	eq = bJ
	a2 = a1
	er = ep
cm:
	if uint32(aa) <= uint32(bN-a2) {
		et = bN
		bO = a2
		bP = er
		goto cn
	}
	es = 1
	Fn8631(m, f, a2, aa, es, es)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	et = hQ
	bO = hR
	bP = hP
cn:
	if aa == 0 {
		goto co
	}
	base.MemoryCopy(m, bP+bO, hN, aa)
co:
	bQ = bO + aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	eu = eq + -1
	if eu != 0 {
		bN = et
		eq = eu
		a2 = bQ
		er = bP
		goto cm
	}
	ab = bQ
	goto L
cp:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bT
	Fn9083(m, b+424, l1, b+440, b+420, l3, ah, as, b+216)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if id == -1 {
		goto cq
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ie
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[62]))
	if ig < ih {
		goto cr
	}
	Fn8601(m, d)
	a = m.M
	goto e
ce:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	bT = Fn3114(m, d, b+376)
	a = m.M
	if bT != 0 {
		goto cp
	}
	eB = b + 480
	h2 = m.G0
	bU = h2 - 16
	m.G0 = bU
	a4 = Fn4125(m)
	a = m.M
	if a4 == 0 {
		goto ct
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	h4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if h4 == 2 {
		goto cu
	}
	Fn8564(m, bU+15)
	a = m.M
cu:
	h5 = *(*int32)(unsafe.Add(a, _consts[75]))
	if h3 == h5 {
		goto cv
	}
	Fn8565(m, eB, a4)
	a = m.M
cw:
	m.G0 = bU + 16
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto an
	}
	Fn2144(m, d)
	a = m.M
an:
	eF = eC & 255
	eG = h6
	eH = h8
	eI = h9
	eJ = int32(uint32(eC) >> 8)
	eK = h7
	eL = ia
	ft = i4
	goto ch
cv:
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn8566(m, eB)
	a = m.M
	goto cw
cq:
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[62]))
	if ii < ij {
		goto cx
	}
	Fn8601(m, d)
	a = m.M
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto ao
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto ao
	}
	Fn2144(m, G)
	a = m.M
ao:
	bV = int32(uint32(bT) >> 8)
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		aL = bV
		aM = a5
		goto j
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		aL = bV
		aM = a5
		goto j
	}
	Fn2144(m, d)
	a = m.M
	aL = bV
	aM = a5
	goto j
cr:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto M
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto M
	}
	Fn2144(m, d)
	a = m.M
	goto M
b2:
	*(*int32)(unsafe.Add(a, uint32(a6))) = eV + 1
	goto ak
cy:
	Fn8633(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	a7 = Fn12722(m, Q)
	a = m.M
	if a7 == 0 {
		goto cy
	}
	if Q == 0 {
		bW = a7
		goto aj
	}
	base.MemoryCopy(m, a7, eU, Q)
	bW = a7
	goto aj
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bY + 1
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ac = iy + bY*36
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = bX
	fi = 14
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	goto h
ay:
	b0 = fh
	goto az
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ix
	m.G0 = R + 16
	goto P
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, fw, b, fx, S, H, i, j, b3, b4, fy, fz, be, an, fA, I int32
	var bf, b5, b6, fB, b7, b8, bg, bh, fC, fD, fE, fF, fG, bi, fH, fI int32
	var fJ, J, fK, fL, ae, b9, fM, fN, fO, T, U, fP, s, ca, cb, fQ int32
	var fR, cc, ao, cd, fS, K, fT, bj, ce, ap, fU, fV, cf, fW, w, fX int32
	var cg, q, ch, fY, fZ, ci, cj, bk, ck, aq, f0, f1, cl, cm, cn, f2 int32
	var co, af, f3, f4, cp, cq, f5, f6, ag, f7, f8, cr, cs, ct, cu, cv int32
	var cw, t, f9, cx, ga, gb, k, cy, cz, gc, cA, gd, cB, ge, cC, gf int32
	var cD, gg, gh, ah, gi, gj, cE, gk, gl, gm, gn, ar, gp, gq, gr, as int32
	var cF, gs, cG, gt, gu, cH, bl, gv, cI, bm, at, V, bn, bo, gw, gx int32
	var cJ, cK, l, c, ai, au, cL, gy, cM, gz, gA, gB, gC, cN, cO, av int32
	var cP, L, cQ, gD, bp, aw, gE, gF, gG, bq, br, bs, bt, bu, bv, cR int32
	var cS, ax, ay, az, aA, aB, aC, gH, gI, W, cT, aD, g, X, cU, cV int32
	var cW, x, y, gJ, gK, gL, gM, gN, h, gO, bw, cX, gP, gQ, cY, gR int32
	var cZ, gS, c0, c1, c2, gT, gU, aE, c3, c4, N, O, c5, gV, gW, c6 int32
	var c7, c8, c9, gX, gY, da, gZ, db, dc, dd, de, g0, g1, df, g2, n int32
	var g3, bx, dg, dh, g4, P, by, di, dj, g5, dk, dl, bz, bA, g6, g7 int32
	var g8, g9, ha, bB, hb, hc, dm, dn, aF, aG, do, dp, dq, dr, aH, ds int32
	var dt, hd, he, du, dv, dw, dx, dy, dz, hf, aI, aJ, dA, dB, dC, dD int32
	var aK, dE, dF, hg, z, u, A, B, C, D, hh, hi, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, Y, aj, Z, ak, dQ, hj, dR, dS, v, hk int32
	var hl, dT, dU, dV, dW, dX, dY, bC, dZ, hm, d0, d1, bD, o, p, aL int32
	var aM, d2, hn, E, bE, ho, hp, hq, bF, hr, hs, aN, d3, aO, d4, aP int32
	var d5, d6, d7, aQ, aR, d8, ht, hu, bG, d9, ea, aS, eb, ec, hv, F int32
	var bH, hw, hx, hy, bI, hz, hA, aT, ed, aU, ee, aV, ef, eg, eh, aW int32
	var aX, hB, hC, G, d, hD, aY, ei, ej, aZ, ek, el, a0, em, en, hE int32
	var hF, hG, eo, f, al, hH, bJ, hI, hJ, hK, bK, bL, hL, bM, a1, ep int32
	var hM, aa, hN, hO, bN, eq, a2, er, es, hP, hQ, hR, et, bO, bP, bQ int32
	var eu, ab, hS, bR, hT, bS, hU, hV, hW, hX, hY, ev, ew, hZ, h0, h1 int32
	var ex, ey, a3, ez, eA, bT, eB, h2, bU, a4, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ib, ic, a5, id int32
	var ie, ig, ih, eM, eN, ii, ij, eO, eP, eQ, eR, bV, eS, eT, a6, ik int32
	var e, il, eU, Q, a7, bW, eV, im, eW, eX, in, eY, io, r, eZ, e0 int32
	var e1, e2, e3, e4, ip, a8, e5, e6, a9, e7, e8, ba, e9, fa, fb, fc int32
	var fd, fe, bX, bb, iq, ff, bY, ir, bc, is, R, bZ, fg, it, fh, b0 int32
	var iu, iv, iw, ix, iy, ac, fi, fj, ad, fk, iz, fl, iA, fm, fn, fo int32
	var iB, iC int32
	var iD, iE, iF, iG, iH, iI, fp, fq, fr, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, b1, bd, iR, iS, iT, iU, iV, iW, iX, fs, iY, iZ, i0, i1, i2 int64
	var b2, i3, i4, ft, i5, fu, i6, fv, i7, i8, i9 int64
	_, _, _ = fO, gq, iq
	am = 0
	fw = m.G0
	b = fw - 560
	m.G0 = b
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8966(m, b+16, fx, S)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == am {
		goto ap
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto aq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= b3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 + 1
ar:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn8967(m, b+32, H)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(b4)
	fy = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = fy + 1
	fz = *(*int32)(unsafe.Add(a, uint32(l4)))
	be = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fz != be {
		bi = be
		goto N
	}
	an = 1
	fA = m.G0
	I = fA - 16
	m.G0 = I
	bf = an + be
	if uint32(an) <= uint32(bf) {
		goto as
	}
	b5 = 0
	Fn8633(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ad = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	iz = Fn8694(m, fj, l2, b+32)
	a = m.M
	fl = iz & 255
	if fl != 39 {
		fm = fl
		goto av
	}
	iA = Fn8695(m, fj, l2)
	a = m.M
	fm = iA & 255
av:
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fn {
		goto O
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fo
	if fo != 0 {
		goto O
	}
	Fn2144(m, ad)
	a = m.M
O:
	Fn9102(m, b+224, fm, l2, l4, l3)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if iB == -1 {
		goto aw
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iC
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	goto b
n:
	bb = Fn12723(m, 14)
	a = m.M
	if bb == 0 {
		goto at
	}
	iq = 0
	i7 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(bb)+6)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bb))) = i8
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= ff {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ff + 1
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	ir = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bY != ir {
		goto P
	}
	bc = l3 + 144
	is = m.G0
	R = is - 16
	m.G0 = R
	bZ = 4
	fg = *(*int32)(unsafe.Add(a, uint32(bc)))
	it = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fh = fg << 1
	if uint32(bZ) < uint32(fh) {
		goto ay
	}
	b0 = bZ
az:
	Fn8635(m, R+bZ, fg, it, b0, 4, 36)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if iu != 1 {
		goto aA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, iv, iw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2144(m, H)
	a = m.M
	goto b
a:
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
R:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto b
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto b
	}
	goto Q
e:
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto S
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto S
	}
	Fn2144(m, G)
	a = m.M
S:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto T
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		goto T
	}
	Fn2144(m, d)
	a = m.M
T:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ip == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a8 == 0 {
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e5 {
		goto i
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6
	if e6 != 0 {
		goto i
	}
	Fn2144(m, a8)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a9 == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto o
	}
	Fn2144(m, a9)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ba == 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e9 {
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fa
	if fa != 0 {
		goto a
	}
	Fn2144(m, ba)
	a = m.M
	goto a
U:
	if i == 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
V:
	Fn8968(m, b+224)
	a = m.M
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if hm == 0 {
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(bC) < uint32(d0) {
		goto aC
	}
aB:
	d1 = b + 509
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	o = b + 248
	p = b + 232
	aL = bD
	aM = dZ
j:
	d2 = b + 8
	hn = m.G0
	E = hn - 16
	m.G0 = E
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE != 0 {
		goto aD
	}
	aQ = p
	aR = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d2))) = aR
	m.G0 = E + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d8 == 0 {
		goto aE
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = ht
	d = d8
aF:
	if d != 0 {
		goto aG
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hD == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aY == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		goto k
	}
	Fn2144(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aZ == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = el
	if el != 0 {
		goto q
	}
	Fn2144(m, aZ)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a0 == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en != 0 {
		goto r
	}
	Fn2144(m, a0)
	a = m.M
r:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if hE == -1 {
		goto W
	}
	Fn9123(m, b+224, l1+80, b+28, b+216, l1, l3, ah)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hF == -1 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hG
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto a
f:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto X
	}
	Fn2144(m, l)
	a = m.M
X:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto Y
	}
	Fn2144(m, c)
	a = m.M
Y:
	Fn8968(m, b+224)
	a = m.M
	goto U
c:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[62]))
	if hk < hl {
		goto aH
	}
	Fn8601(m, v)
	a = m.M
	goto f
Z:
	v = c
	goto c
aI:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i1
	Fn9002(m, l0, b+376)
	a = m.M
	if i == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	Fn8968(m, b+32)
	a = m.M
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
	bX = ae
	goto n
aa:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if gi == 0 {
		goto ab
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gj&1 != 0 {
		goto ab
	}
	as = l1 + 72
ac:
	base.MemoryCopy(m, b+224, b+32, int32(144))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cF == gs {
		bC = 0
		dZ = am
		goto V
	}
	cG = b + 549
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	cI = 0
	bm = cF
	at = cI
	V = cI
	bn = am
	bo = am
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bm + 1
	gw = *(*int32)(unsafe.Add(a, uint32(b)+232))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if 16 < uint32(gx) {
		goto aL
	}
	cJ = b + 228
aM:
	cK = cJ + bm<<3
	l = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	c = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l
	if uint32(bl) <= uint32(V) {
		goto ad
	}
	ai = cH + V*36
	au = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if au != c {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= cL {
		cM = au
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	gy = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	cM = gy
aN:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	g = cM
	X = ai
	cU = V
	cV = gz
	cW = gA
	x = bn
	y = bo
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+33)))
	gK = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn8950(m, b+376, gu, gt, b+372, l, X, l3, gK)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gL == 0 {
		goto aP
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iR
	Fn9002(m, l0, b+440)
	a = m.M
	v = g
	goto c
aQ:
	t = b + 224
	f9 = 20539396
	cx = b + 376
	ga = 0
	gb = m.G0
	k = gb - 64
	m.G0 = k
	cy = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ga
	cz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cy
	iL = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(k))) = iL
	gc = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gc
	cA = 20539400
	gd = *(*int32)(unsafe.Add(a, _consts[63]))
	if gd != 2 {
		goto aR
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cA
	Fn4273(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = cy
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ge == cB {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = k + 64
	gg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gg != 0 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ah = gh
	goto aa
aS:
	fO = 0
	iE = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(J)+31)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(J))) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 167503724544
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = -4294967257
	T = b + 184
	U = b + 224
	fP = m.G0
	s = fP - 32
	m.G0 = s
	ca = Fn8818(m)
	a = m.M
	Fn8799(m, s+4, U)
	a = m.M
	if ca == 2 {
		goto aT
	}
	Fn4821(m, ca)
	a = m.M
aT:
	cb = -1
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[62]))
	cc = fR + cb
	*(*int32)(unsafe.Add(a, _consts[62])) = cc
	ao = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if ao == fQ {
		goto u
	}
	if 0 < cc {
		goto aU
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if S == 20198636 {
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fK != 0 {
		goto aV
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fL == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if ae != 0 {
		goto aW
	}
	bX = 0
	goto n
aq:
	J = Fn12723(m, 39)
	a = m.M
	if J != 0 {
		goto aS
	}
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bi + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fI = 123
	*(*uint8)(unsafe.Add(a, uint32(fH+bi))) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 19599460
	fJ = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 559
	if fJ != 2 {
		goto aQ
	}
	ah = 20539400
	goto aa
aX:
	fG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bi = fG
	goto N
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b7 = 8
	b8 = b6 << 1
	if uint32(bf) < uint32(b8) {
		goto aY
	}
	bg = bf
aZ:
	if uint32(bg) < uint32(b7) {
		goto a0
	}
	bh = bg
a1:
	Fn8635(m, I+4, b6, fB, bh, an, an)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fC != 1 {
		goto a2
	}
	fD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, fD, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bg = b8
	goto aZ
a0:
	bh = b7
	goto a1
a2:
	fF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bh
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fF
	m.G0 = I + 16
	goto aX
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+376)
	Fn8591(m, b+224, 16780778, b+32)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fM == -1 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fN
	iD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iD
	goto b
aW:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 < 1073741824 {
		goto aJ
	}
	bX = ae
	goto n
a3:
	q = b + 224
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if ch == 2 {
		goto v
	}
	if ch != 0 {
		goto a4
	}
	fY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if fY == 0 {
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = fZ
a5:
	Fn12725(m, co)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if af == 0 {
		goto l
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f3 < f4 {
		goto a6
	}
	Fn8601(m, af)
	a = m.M
l:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if f5 < 1 {
		goto a7
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn12725(m, f6)
	a = m.M
a7:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ag == 0 {
		goto m
	}
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f7 < f8 {
		goto a8
	}
	Fn8601(m, ag)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Fn9002(m, l0, b+184)
	a = m.M
	if i == 0 {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw == 0 {
		goto Q
	}
	goto b
u:
	fS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fS != -1 {
		goto ba
	}
	ce = cb
	fr = fp
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if ap == 0 {
		goto x
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[62]))
	if fU < fV {
		goto bc
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd + 1
	goto u
x:
	fW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = fW
	iJ = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = iJ
	w = Fn12722(m, 32)
	a = m.M
	if w == 0 {
		goto bd
	}
	fX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fX
	iK = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = iK
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ce
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cg)
	m.G0 = s + 32
	goto a3
be:
	Fn8633(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	K = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if K != 0 {
		goto bf
	}
	fq = 1
bg:
	ce = K
	fr = base.I64_extend_i32_u(K)<<32 | fq
	goto bb
bf:
	fT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bj = Fn12722(m, K)
	a = m.M
	if bj == 0 {
		goto be
	}
	if K == 0 {
		goto bh
	}
	base.MemoryCopy(m, bj, fT, K)
bh:
	fq = base.I64_extend_i32_u(bj)
	goto bg
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf + 1
	goto x
bd:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cj == 0 {
		goto bi
	}
	bk = ci
	ck = cj
bj:
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f0 < f1 {
		goto bk
	}
	Fn8601(m, aq)
	a = m.M
y:
	cn = ck + -1
	if cn != 0 {
		bk = bk + 4
		ck = cn
		goto bj
	}
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f2 == 0 {
		goto v
	}
	co = ci
	goto a5
bk:
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto y
	}
	Fn2144(m, aq)
	a = m.M
	goto y
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto l
	}
	Fn2144(m, af)
	a = m.M
	goto l
m:
	goto a9
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto m
	}
	Fn2144(m, ag)
	a = m.M
	goto m
aR:
	Fn8982(m, k+24, f9, k)
	a = m.M
	iM = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if iM == 1 {
		iN = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = iQ
		*(*int32)(unsafe.Add(a, uint32(t))) = 1
		goto t
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	gf = *(*int32)(unsafe.Add(a, _consts[70]))
	if gf != 0 {
		goto bl
	}
	cD = cC
bm:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cD
	goto t
bl:
	cD = cA
	goto bm
ab:
	cE = 20539504
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if gk == 3 {
		as = cE
		goto ac
	}
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	switch gl {
	default:
	case 2:
		goto bn
	case 3:
		goto bo
	}
	gm = 0
	gn = 2
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(gn)
	ar = Fn12722(m, 112)
	a = m.M
	if ar == gm {
		goto bp
	}
	gp = 32
	*(*uint8)(unsafe.Add(a, uint32(ar)+8)) = uint8(gp)
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	gq = 0
	gr = 3
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(gr)
	*(*int32)(unsafe.Add(a, _consts[72])) = ar
bo:
	as = cE
	goto ac
bn:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	cJ = gw
	goto aM
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dQ != hj {
		bm = dQ
		at = Y
		V = aj
		bn = Z
		bo = ak
		goto aK
	}
	bC = Y
	dZ = Z
	goto V
ae:
	Fn2144(m, c)
	a = m.M
	Y = dM
	aj = dN
	Z = dO
	ak = dP
	goto g
d:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[62]))
	if hh < hi {
		goto bq
	}
	Fn8601(m, u)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto af
	}
	Fn2144(m, l)
	a = m.M
af:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		Y = A
		aj = B
		Z = C
		ak = D
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		Y = A
		aj = B
		Z = C
		ak = D
		goto g
	}
	dM = A
	dN = B
	dO = C
	dP = D
	goto ae
br:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	hg = m.G0
	z = hg - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aD
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fs | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fs | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19581408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	N = cU + 1
	O = at + gJ
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if c5 == 0 {
		goto bu
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= c6 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c6 + 1
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = g
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gW
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gV
	gX = *(*int32)(unsafe.Add(a, uint32(c5)))
	gY = *(*int32)(unsafe.Add(a, uint32(X)))
	if gY != 0 {
		goto bw
	}
	da = 20
bx:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if db == 2 {
		goto by
	}
	dc = db
bz:
	if dc&1 != 0 {
		goto bA
	}
	dd = 20
bB:
	de = X + dd
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	Fn9112(m, b+376, b+216, g0, g1)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if df != -1 {
		dn = df
		goto ag
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if g2 == 1 {
		goto br
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+220))
	g3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 < uint32(g3-bx) {
		bB = bx
		goto ah
	}
	dg = 2
	dh = 1
	g4 = m.G0
	P = g4 - 16
	m.G0 = P
	by = dg + bx
	if uint32(dg) <= uint32(by) {
		goto bC
	}
	di = 0
	Fn8633(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c
	if gv&255 == 2 {
		goto bE
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if gM != 1 {
		u = c
		A = at
		B = V
		C = L
		D = W
		goto d
	}
	gN = m.G0
	h = gN - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 424
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(h+12)
	Fn8591(m, h+52, 16963301, h+16)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(gO)))
	cX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cX {
		cY = bw
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cX + 1
	gP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cY = gQ
bF:
	gR = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, h+32, gR)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cY
	iV = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = iV
	gS = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gS
	c0 = h + 16
	Fn8924(m, b+376, c0)
	a = m.M
	Fn8798(m, c0)
	a = m.M
	m.G0 = h + 64
	Fn9002(m, l0, b+376)
	a = m.M
	goto Z
ad:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+87)))
	if gC&16 != 0 {
		goto bG
	}
	cN = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < cN {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = cN + 1
bH:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
bI:
	av = Fn12723(m, 8)
	a = m.M
	if av == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	ax = 0
	ay = av
	az = 19765972
	aA = bn & -256
	aB = 1
	bd = 0
	aC = bo
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aA
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(gI)
	Fn9002(m, l0, b+376)
	a = m.M
	goto f
bJ:
	W = *(*int32)(unsafe.Add(a, uint32(b)+376))
	cT = Fn8949(m, l1+8, L, W)
	a = m.M
	if cT == 0 {
		goto bD
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(bl) <= uint32(aD) {
		goto bs
	}
	g = c
	X = cH + aD*36
	cU = aD
	cV = W
	cW = L
	x = L
	y = W
	goto aO
bG:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	L = Fn3114(m, c, b+376)
	a = m.M
	if L != 0 {
		goto bJ
	}
	cQ = b + 520
	gD = m.G0
	bp = gD - 16
	m.G0 = bp
	aw = Fn4125(m)
	a = m.M
	if aw == 0 {
		goto bL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gF = *(*int32)(unsafe.Add(a, _consts[74]))
	if gF == 2 {
		goto bM
	}
	Fn8564(m, bp+15)
	a = m.M
bM:
	gG = *(*int32)(unsafe.Add(a, _consts[75]))
	if gE == gG {
		goto bN
	}
	Fn8565(m, cQ, aw)
	a = m.M
bO:
	m.G0 = bp + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+544))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+536))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+520))
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		ax = bq
		ay = bs
		az = br
		aA = bv
		aB = bt
		bd = b1
		aC = bu
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		ax = bq
		ay = bs
		az = br
		aA = bv
		aB = bt
		bd = b1
		aC = bu
		goto A
	}
	Fn2144(m, c)
	a = m.M
	ax = bq
	ay = bs
	az = br
	aA = bv
	aB = bt
	bd = b1
	aC = bu
	goto A
bN:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8566(m, cQ)
	a = m.M
	goto bO
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c2
	Fn9111(m, b+376, l1, b+424, b+420, l3, ah, as, b+216)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gT != -1 {
		gU = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gU
		iW = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iW
		Fn8954(m, b+440)
		a = m.M
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c2
	if aE == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4
	if c4 != 0 {
		goto B
	}
	Fn2144(m, aE)
	a = m.M
B:
	u = c
	A = at
	B = V
	C = L
	D = W
	goto d
bQ:
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(hf)
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	if aJ == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dB
	if dB != 0 {
		goto C
	}
	Fn2144(m, aJ)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD
	if dD != 0 {
		goto D
	}
	Fn2144(m, aI)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c7
	if aK == 0 {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		u = g
		A = O
		B = N
		C = x
		D = y
		goto d
	}
	Fn2144(m, aK)
	a = m.M
	u = g
	A = O
	B = N
	C = x
	D = y
	goto d
bu:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[62]))
	if hd < he {
		goto bR
	}
	Fn8601(m, g)
	a = m.M
E:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ai
	}
	Fn2144(m, l)
	a = m.M
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		Y = O
		aj = N
		Z = x
		ak = y
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz == 0 {
		dM = O
		dN = N
		dO = x
		dP = y
		goto ae
	}
	Y = O
	aj = N
	Z = x
	ak = y
	goto g
bw:
	da = 0
	goto bx
by:
	dc = gZ
	goto bz
bA:
	dd = da
	goto bB
ag:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	if aF == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		goto F
	}
	Fn2144(m, aF)
	a = m.M
F:
	if aG == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr
	if dr != 0 {
		goto G
	}
	Fn2144(m, aG)
	a = m.M
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c7
	if aH == 0 {
		v = g
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		v = g
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		v = g
		goto c
	}
	Fn2144(m, aH)
	a = m.M
	v = g
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bB + 2
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hc = 8250
	*(*uint16)(unsafe.Add(a, uint32(hb+bB))) = uint16(hc)
	Fn8998(m, b+376, gX+8, b+420, n, l3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if dm == -1 {
		goto bQ
	}
	dn = dm
	goto ag
bS:
	ha = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = ha
	goto ah
bC:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = 8
	dl = dj << 1
	if uint32(by) < uint32(dl) {
		goto bT
	}
	bz = by
bU:
	if uint32(bz) < uint32(dk) {
		goto bV
	}
	bA = bz
bW:
	Fn8635(m, P+4, dj, g5, bA, dh, dh)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if g6 != 1 {
		goto bX
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, g7, g8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	bz = dl
	goto bU
bV:
	bA = dk
	goto bW
bX:
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g9
	m.G0 = P + 16
	goto bS
bR:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
	goto E
bq:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto z
	}
	Fn2144(m, u)
	a = m.M
	goto z
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
	goto f
bY:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	io = m.G0
	r = io - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 559
	fv = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(fv)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(fv)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	ik = m.G0
	e = ik - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0
	fu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fu | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fu | base.I64_extend_i32_u(e+8)
	Fn8591(m, e+52, 16777605, e+16)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if Q != 0 {
		goto b1
	}
	bW = 1
aj:
	if a6 == 0 {
		goto ak
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eV < 1073741824 {
		goto b2
	}
ak:
	im = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, e+52, im)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= eW {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eX
	i6 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i6
	in = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = in
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	eY = e + 16
	Fn8924(m, b+224, eY)
	a = m.M
	Fn8798(m, eY)
	a = m.M
	if il == eX {
		goto b4
	}
	Fn12725(m, eU)
	a = m.M
b4:
	m.G0 = e + 64
	Fn9002(m, l0, b+224)
	a = m.M
	goto U
aD:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if ho != hp {
		goto b5
	}
	hq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if hq == -1 {
		goto b6
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bF
	hr = Fn1786(m, bE, b+236, E+8, E+12)
	a = m.M
	if hr == bF {
		goto b7
	}
	hs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = hs + -1
	aN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
b8:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		aQ = aO
		aR = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4 + 1
	aQ = aO
	aR = aN
	goto p
b6:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP == 0 {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto H
	}
	Fn2144(m, aP)
	a = m.M
H:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	aQ = p
	aR = d7
	goto p
aE:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hu != 1 {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d9
	if bG == d9 {
		goto al
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aS == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto I
	}
	Fn2144(m, aS)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bG
	goto j
al:
	hv = m.G0
	F = hv - 16
	m.G0 = F
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH != 0 {
		goto b9
	}
	aW = o
	aX = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	m.G0 = F + 16
	hB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(b)))
	G = hB
	d = hC
	goto aF
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if hw != hx {
		goto ca
	}
	hy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hy == -1 {
		goto cb
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bI
	hz = Fn1786(m, bH, b+252, F+8, F+12)
	a = m.M
	if hz == bI {
		goto cc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hA + -1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ed + 1
cd:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ee {
		aW = aU
		aX = aT
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ee + 1
	aW = aU
	aX = aT
	goto J
cb:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if aV == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto K
	}
	Fn2144(m, aV)
	a = m.M
K:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	aW = o
	aX = eh
	goto J
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = G
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+87)))
	if h1&16 != 0 {
		goto ce
	}
	ex = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < ex {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = ex + 1
cf:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
cg:
	a3 = Fn12723(m, 8)
	a = m.M
	if a3 == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	ez = 0
	eF = ez
	eG = ez
	eH = a3
	eI = 1
	eJ = aL
	eK = 19765972
	eL = aM
	ft = 0
ch:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eL
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(ib)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eJ<<8 | eF
	Fn9002(m, l0, b+376)
	a = m.M
	goto e
W:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eo&1 != 0 {
		goto b0
	}
	if eo&65280 == 0 {
		goto am
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+220))
	al = f + 12
	hH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bJ = hH + -1
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bJ
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(al)+12)))
	if hI != 0 {
		goto ci
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = hJ
L:
	hS = *(*int32)(unsafe.Add(a, uint32(f)))
	if hS != ab {
		bS = ab
		goto cj
	}
	bR = 1
	Fn8631(m, f, ab, bR, bR, bR)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = hT
cj:
	hU = 255
	*(*uint8)(unsafe.Add(a, uint32(b+424))) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bS + 1
	hV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hW = 125
	*(*uint8)(unsafe.Add(a, uint32(hV+bS))) = uint8(hW)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if hX == 255 {
		goto am
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 376
	hY = Fn9132(m, b+440, b+224)
	a = m.M
	if hY != 0 {
		goto bZ
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+380))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if b2&255 != 3 {
		goto ck
	}
	ew = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	hZ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	m.T0[hZ].(func(*base.Module, int32))(m, ew)
	a = m.M
ck:
	if ev != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i3
		*(*int32)(unsafe.Add(a, uint32(l0))) = ev
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ci:
	hK = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hK != bK {
		bM = bK
		goto cl
	}
	bL = 1
	Fn8631(m, f, bK, bL, bL, bL)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = hL
cl:
	a1 = bM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = 10
	*(*uint8)(unsafe.Add(a, uint32(ep+bM))) = uint8(hM)
	if bJ == 0 {
		ab = a1
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aa == 0 {
		ab = a1
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)))
	hO = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = hO
	eq = bJ
	a2 = a1
	er = ep
cm:
	if uint32(aa) <= uint32(bN-a2) {
		et = bN
		bO = a2
		bP = er
		goto cn
	}
	es = 1
	Fn8631(m, f, a2, aa, es, es)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	et = hQ
	bO = hR
	bP = hP
cn:
	if aa == 0 {
		goto co
	}
	base.MemoryCopy(m, bP+bO, hN, aa)
co:
	bQ = bO + aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	eu = eq + -1
	if eu != 0 {
		bN = et
		eq = eu
		a2 = bQ
		er = bP
		goto cm
	}
	ab = bQ
	goto L
cp:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bT
	Fn9111(m, b+424, l1, b+440, b+420, l3, ah, as, b+216)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if id == -1 {
		goto cq
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ie
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[62]))
	if ig < ih {
		goto cr
	}
	Fn8601(m, d)
	a = m.M
	goto e
ce:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	bT = Fn3114(m, d, b+376)
	a = m.M
	if bT != 0 {
		goto cp
	}
	eB = b + 480
	h2 = m.G0
	bU = h2 - 16
	m.G0 = bU
	a4 = Fn4125(m)
	a = m.M
	if a4 == 0 {
		goto ct
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	h4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if h4 == 2 {
		goto cu
	}
	Fn8564(m, bU+15)
	a = m.M
cu:
	h5 = *(*int32)(unsafe.Add(a, _consts[75]))
	if h3 == h5 {
		goto cv
	}
	Fn8565(m, eB, a4)
	a = m.M
cw:
	m.G0 = bU + 16
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto an
	}
	Fn2144(m, d)
	a = m.M
an:
	eF = eC & 255
	eG = h6
	eH = h8
	eI = h9
	eJ = int32(uint32(eC) >> 8)
	eK = h7
	eL = ia
	ft = i4
	goto ch
cv:
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn8566(m, eB)
	a = m.M
	goto cw
cq:
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[62]))
	if ii < ij {
		goto cx
	}
	Fn8601(m, d)
	a = m.M
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto ao
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto ao
	}
	Fn2144(m, G)
	a = m.M
ao:
	bV = int32(uint32(bT) >> 8)
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		aL = bV
		aM = a5
		goto j
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		aL = bV
		aM = a5
		goto j
	}
	Fn2144(m, d)
	a = m.M
	aL = bV
	aM = a5
	goto j
cr:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto M
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto M
	}
	Fn2144(m, d)
	a = m.M
	goto M
b2:
	*(*int32)(unsafe.Add(a, uint32(a6))) = eV + 1
	goto ak
cy:
	Fn8633(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	a7 = Fn12722(m, Q)
	a = m.M
	if a7 == 0 {
		goto cy
	}
	if Q == 0 {
		bW = a7
		goto aj
	}
	base.MemoryCopy(m, a7, eU, Q)
	bW = a7
	goto aj
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bY + 1
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ac = iy + bY*36
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = bX
	fi = 14
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	goto h
ay:
	b0 = fh
	goto az
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ix
	m.G0 = R + 16
	goto P
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b7, b8, b, b9, ca, cb, ao, cc, cd, j, ap, aq, ce, cf, cg, ch int32
	var ac, ci, cj, ck, ar, cl, cm, k, as, at, cn, co, cp, cq, au, h int32
	var cr, cs, f, ct, cu, i, d, av, cv, ad, K, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, aw, ax, ay, az, cG, aA, aB, aC, aD, w, x int32
	var aE, cH, ae, L, cI, cJ, cK, cL, cM, aF, cN, cO, cP, cQ, cR, aG int32
	var cS, cT, l, aH, aI, cU, cV, cW, cX, aJ, cY, af, cZ, c0, c1, aK int32
	var c2, ag, N, c3, c4, c5, y, O, aL, c6, c7, c8, c9, aM, da, db int32
	var n, aN, aO, dc, dd, de, df, aP, dg, dh, z, di, dj, dk, aQ, dl int32
	var dm, o, aR, aS, dn, do, dp, dq, aT, dr, g, ds, ah, P, dt, du int32
	var dv, A, Q, aU, dw, dx, dy, dz, aV, dA, dB, p, aW, aX, dC, dD int32
	var dE, dF, aY, dG, F, dH, ai, R, dI, dJ, dK, dL, aZ, dM, B, aj int32
	var a0, dN, dO, dP, a1, a2, a3, a4, a5, G, ak, dQ, al, S, dR, dS int32
	var dT, dU, C, T, a6, D, U, a7, a8, a9, V, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, dV, bk, W, dW, bl, bm, bn, bo, dX, q, dY int32
	var dZ, d0, bp, d1, d2, r, bq, br, d3, d4, d5, d6, bs, d7, s, H int32
	var bt, d8, am, X, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bu int32
	var ek, el, t, bv, bw, em, en, eo, ep, bx, eq, er, I, es, by, et int32
	var bz, eu, ev, u, bA, bB, ew, ex, ey, ez, bC, e, eA, bD, eB, c int32
	var bE, Y, eC, Z, eD, eE, eF, eG, aa, eH, eI, bF, bG, bH, bI, eJ int32
	var bJ, bK, bL, bM, an, bN, bO, eK, bP, eL, eM, E, eN, eO, bQ, eP int32
	var bR, bS, bT, J, bU, eQ, bV, eR, bW, v, eS, ab, bX, bY int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bZ, fB, fC, fD int64
	var fE, fF, b0, b1, b2, b3, fG, fH, fI, fJ, fK, fL, fM, fN, b4, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, b5, fZ, f0, f1, f2, f3 int64
	var b6, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	_, _, _, _, _, _, _, _, _, _ = b7, ci, cP, c7, di, dx, dY, eh, es, eL
	b7 = 0
	b8 = m.G0
	b = b8 - 432
	m.G0 = b
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	eT = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eT
	ca = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if ca == 2 {
		ac = 20504964
		goto M
	}
	cb = 20504960
	ao = b + 144
	cc = 0
	cd = m.G0
	j = cd - 32
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cc
	aq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	ce = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ce
	eU = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eU
	cf = *(*int32)(unsafe.Add(a, _consts[77]))
	if cf != 2 {
		goto N
	}
	Fn4273(m, aq)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = ap
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ch == cg {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = j + 32
	ac = 20504964
M:
	ci = 0
	eV = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eV
	cj = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if cj == 2 {
		au = 20504980
		goto O
	}
	ck = 20504976
	ar = b + 40
	cl = 0
	cm = m.G0
	k = cm - 32
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cl
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = as
	cn = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cn
	eW = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eW
	co = *(*int32)(unsafe.Add(a, _consts[79]))
	if co != 2 {
		goto P
	}
	Fn4273(m, at)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = as
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if cq == cp {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = k + 32
	au = 20504980
O:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(au)))
	Fn9338(m, b+144, h, cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cs != 1 {
		goto Q
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
a:
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if dX != 1 {
		goto R
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	m.G0 = b + 432
	return
N:
	Fn8670(m, cb, j+8)
	a = m.M
	goto u
P:
	Fn8670(m, ck, k+8)
	a = m.M
	goto v
Q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn9339(m, b+144, f, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cu != 1 {
		goto S
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
l:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
T:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	x = Fn3114(m, w, b+40)
	a = m.M
	if x != 0 {
		goto U
	}
	aE = b + 152
	cH = m.G0
	ae = cH - 16
	m.G0 = ae
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cJ = *(*int32)(unsafe.Add(a, _consts[74]))
	if cJ == 2 {
		goto W
	}
	Fn8564(m, ae+15)
	a = m.M
W:
	cK = *(*int32)(unsafe.Add(a, _consts[75]))
	if cI == cK {
		goto X
	}
	Fn8565(m, aE, L)
	a = m.M
Y:
	m.G0 = ae + 16
	fu = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = fw
	cL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
w:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto a
	}
Z:
	Fn2144(m, w)
	a = m.M
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
	goto l
d:
	Fn9226(m, b, b+288, l2, l3)
	a = m.M
	goto c
g:
	Fn9344(m, b+144, h, ac)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cG == 0 {
		goto T
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto a
S:
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = Fn3114(m, i, b+40)
	a = m.M
	if d != 0 {
		goto aa
	}
	av = b + 152
	cv = m.G0
	ad = cv - 16
	m.G0 = ad
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cx = *(*int32)(unsafe.Add(a, _consts[74]))
	if cx == 2 {
		goto ac
	}
	Fn8564(m, ad+15)
	a = m.M
ac:
	cy = *(*int32)(unsafe.Add(a, _consts[75]))
	if cw == cy {
		goto ad
	}
	Fn8565(m, av, K)
	a = m.M
ae:
	m.G0 = ad + 16
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e7
	cz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	goto c
h:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
	goto g
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch cB + -6 {
	case 0:
		goto af
	default:
		goto d
	case 7:
		goto ag
	case 8:
		goto ah
	case 14:
		goto ai
	case 18:
		goto aj
	}
ad:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8566(m, av)
	a = m.M
	goto ae
m:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
	goto h
aj:
	fn = *(*int64)(unsafe.Add(a, uint32(d)))
	fo = *(*int64)(unsafe.Add(a, uint32(d+8)))
	fp = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if base.B2i32(fn^3271131159846940265|(fo^3271131159846942821)|(fp^7305804402566194547) == 0) == 0 {
		goto d
	}
	goto m
af:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if cE^1702060386|(cF^13366) == 0 {
		goto m
	}
	goto d
ai:
	fk = *(*int64)(unsafe.Add(a, uint32(d)))
	fl = *(*int64)(unsafe.Add(a, uint32(d+8)))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(d+16))))
	if fk^3271131159846940265|(fl^3271131159846942821)|(fm^1952672100) == 0 {
		goto m
	}
	goto d
ag:
	fe = *(*int64)(unsafe.Add(a, uint32(d)))
	ff = *(*int64)(unsafe.Add(a, uint32(d+5)))
	if fe^7957695015192261990|(ff^8097879461177749353) != 0 {
		goto d
	}
	Fn9342(m, b, l1, l2, l3)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if cD == 0 {
		goto c
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	Fn9343(m, b+8, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
ah:
	e8 = *(*int64)(unsafe.Add(a, uint32(d)))
	e9 = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if e8^7957695015192261990|(e9^7955997335093079663) != 0 {
		goto d
	}
	Fn9340(m, b, l1, l2, l3)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if cC == 0 {
		goto c
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fd
	Fn9341(m, b+8, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
b:
	Fn9348(m, b, x, aF, l1, l2, l3)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto a
	}
	goto Z
U:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b9&1 == 0 {
		goto b
	}
	switch aF + -5 {
	case 0:
		goto ak
	default:
		goto b
	case 4:
		goto al
	}
X:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8566(m, aE)
	a = m.M
	goto Y
am:
	base.MemoryCopy(m, b+144, b+40, int32(104))
	bj = 112
	dV = m.G0
	bk = dV - 16
	m.G0 = bk
	W = Fn12722(m, bj)
	a = m.M
	if W != 0 {
		goto an
	}
	Fn8571(m, 8, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9347(m, b+40)
	a = m.M
	goto b
x:
	c7 = 0
	fG = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = fG
	c8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 431
	if c8 == 2 {
		aP = 20508036
		goto ao
	}
	c9 = 20508032
	aM = b + 288
	da = 0
	db = m.G0
	n = db - 32
	m.G0 = n
	aN = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = da
	aO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aN
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dc
	fH = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fH
	dd = *(*int32)(unsafe.Add(a, _consts[87]))
	if dd != 2 {
		goto ap
	}
	Fn4273(m, aO)
	a = m.M
	de = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aN
	df = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if df == de {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = n + 32
	aP = 20508036
ao:
	Fn9345(m, b+144, h, aP)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dg == 0 {
		goto aq
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fL
	dh = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(dh)
	goto n
al:
	fx = *(*int64)(unsafe.Add(a, uint32(x)))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if base.B2i32(fx^8314045561195225444|(fy^115) == 0) == 0 {
		goto b
	}
	cP = 0
	fz = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fz
	cQ = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if cQ == 2 {
		aJ = 20507988
		goto ar
	}
	cR = 20507984
	aG = b + 144
	cS = 0
	cT = m.G0
	l = cT - 32
	m.G0 = l
	aH = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cS
	aI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aH
	cU = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cU
	fA = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fA
	cV = *(*int32)(unsafe.Add(a, _consts[89]))
	if cV != 2 {
		goto as
	}
	Fn4273(m, aI)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aH
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if cX == cW {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = l + 32
	aJ = 20507988
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if af == 20193232 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if cZ&536870912 != 0 {
		goto o
	}
	c0 = Fn2627(m, af, 20193232)
	a = m.M
	if c0 != 0 {
		goto o
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	aK = -1
at:
	switch aK {
	case 0:
		goto x
	case 1:
		goto b
	default:
	}
	c2 = m.G0
	ag = c2 - 16
	m.G0 = ag
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		bZ = 0
		goto au
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if c4 == 2 {
		goto av
	}
	Fn8564(m, ag+15)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, _consts[75]))
	if c3 == c5 {
		goto aw
	}
	Fn8565(m, b+152, N)
	a = m.M
	bZ = 1
au:
	*(*int64)(unsafe.Add(a, uint32(b+144))) = bZ
	m.G0 = ag + 16
	fB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if fB != 1 {
		goto ax
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fF
ay:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	c6 = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(c6)
	goto n
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if cN^1701080941|(cO^108) != 0 {
		goto b
	}
	goto x
as:
	Fn8670(m, cR, l+8)
	a = m.M
	goto z
o:
	c1 = Fn1831(m, h, cY)
	a = m.M
	aK = c1
	goto at
aw:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	y = b + 328
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto az
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aL)
	goto aA
ap:
	Fn8670(m, c9, n+8)
	a = m.M
	goto y
aq:
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	di = 0
	fM = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fM
	dj = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if dj == 2 {
		aT = 20508004
		goto aB
	}
	dk = 20508000
	aQ = b + 144
	dl = 0
	dm = m.G0
	o = dm - 32
	m.G0 = o
	aR = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = dl
	aS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aR
	dn = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dn
	fN = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fN
	do = *(*int32)(unsafe.Add(a, _consts[91]))
	if do != 2 {
		goto aC
	}
	Fn4273(m, aS)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aR
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dq == dp {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = o + 32
	aT = 20508004
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = Fn2167(m, z, dr)
	a = m.M
	if g != 0 {
		goto aD
	}
	ds = m.G0
	ah = ds - 16
	m.G0 = ah
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		b4 = 0
		goto aE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	du = *(*int32)(unsafe.Add(a, _consts[74]))
	if du == 2 {
		goto aF
	}
	Fn8564(m, ah+15)
	a = m.M
aF:
	dv = *(*int32)(unsafe.Add(a, _consts[75]))
	if dt == dv {
		goto aG
	}
	Fn8565(m, b+152, P)
	a = m.M
	b4 = 1
aE:
	*(*int64)(unsafe.Add(a, uint32(b+144))) = b4
	m.G0 = ah + 16
	fO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if fO != 1 {
		goto aH
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fS
aI:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	dw = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(dw)
p:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd == 0 {
		goto B
	}
i:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if uint32(bi) <= 253 {
		goto am
	}
	if bi != 254 {
		goto b
	}
	goto n
aC:
	Fn8670(m, dk, o+8)
	a = m.M
	goto A
B:
	Fn2144(m, z)
	a = m.M
	goto i
aJ:
	Fn9346(m, b+40, ak)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto C
	}
	Fn2144(m, g)
	a = m.M
C:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto i
	}
	goto B
aD:
	dx = 0
	fX = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fX
	dy = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if dy == 2 {
		aY = 20508020
		goto aK
	}
	dz = 20508016
	aV = b + 144
	dA = 0
	dB = m.G0
	p = dB - 32
	m.G0 = p
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = dA
	aX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aW
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dC
	fY = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fY
	dD = *(*int32)(unsafe.Add(a, _consts[93]))
	if dD != 2 {
		goto aL
	}
	Fn4273(m, aX)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aW
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dF == dE {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = p + 32
	aY = 20508020
aK:
	dG = *(*int32)(unsafe.Add(a, uint32(aY)))
	F = Fn504(m, g, dG)
	a = m.M
	if F != 0 {
		goto aM
	}
	dH = m.G0
	ai = dH - 16
	m.G0 = ai
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		b5 = 0
		goto aN
	}
	dI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dJ = *(*int32)(unsafe.Add(a, _consts[74]))
	if dJ == 2 {
		goto aO
	}
	Fn8564(m, ai+15)
	a = m.M
aO:
	dK = *(*int32)(unsafe.Add(a, _consts[75]))
	if dI == dK {
		goto aP
	}
	Fn8565(m, b+152, R)
	a = m.M
	b5 = 1
aN:
	*(*int64)(unsafe.Add(a, uint32(b+144))) = b5
	m.G0 = ai + 16
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if fZ != 1 {
		goto aQ
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f3
aR:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	Fn8816(m, b+288)
	a = m.M
	V = 255
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(V)
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
	goto p
aG:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	A = b + 360
	Q = Fn12722(m, 8)
	a = m.M
	if Q != 0 {
		goto aS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto aI
aS:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765396
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aU)
	goto aT
aL:
	Fn8670(m, dz, p+8)
	a = m.M
	goto D
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto E
	}
	Fn2144(m, G)
	a = m.M
E:
	if ak != 0 {
		goto aJ
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gf
	V = 254
	goto q
aU:
	D = b + 392
	U = Fn12722(m, 8)
	a = m.M
	if U != 0 {
		goto aV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	C = b + 248
	T = Fn12722(m, 8)
	a = m.M
	if T != 0 {
		goto aW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8690(m, b+144, F)
	a = m.M
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if aZ != 1 {
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dM == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aj == 0 {
		goto aX
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a0 == 0 {
		goto aY
	}
	m.T0[a0].(func(*base.Module, int32))(m, aj)
	a = m.M
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dN != 0 {
		Fn12726(m, aj)
		a = m.M
	}
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto F
	}
	Fn2144(m, F)
	a = m.M
F:
	a5 = 255
	if aZ != 0 {
		V = a5
		goto q
	}
	if dL&1 == 0 {
		V = a5
		goto q
	}
	G = Fn3049(m, 19583392, 23)
	a = m.M
	if G == 0 {
		goto aZ
	}
	ak = Fn504(m, g, G)
	a = m.M
	if ak != 0 {
		goto r
	}
	dQ = m.G0
	al = dQ - 16
	m.G0 = al
	S = Fn4125(m)
	a = m.M
	if S == 0 {
		b6 = 0
		goto a0
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dS = *(*int32)(unsafe.Add(a, _consts[74]))
	if dS == 2 {
		goto a1
	}
	Fn8564(m, al+15)
	a = m.M
a1:
	dT = *(*int32)(unsafe.Add(a, _consts[75]))
	if dR == dT {
		goto a2
	}
	Fn8565(m, b+152, S)
	a = m.M
	b6 = 1
a0:
	*(*int64)(unsafe.Add(a, uint32(b+144))) = b6
	m.G0 = al + 16
	dU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dU == 0 {
		goto aU
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f7
	goto r
aP:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(dO < dP) {
		Fn8601(m, B)
		a = m.M
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
	goto e
aZ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8570(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	goto aR
aW:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(T))) = 19765396
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a6)
	goto a3
aV:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(U))) = 19765396
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(a7)
	goto r
a4:
	*(*int64)(unsafe.Add(a, uint32(W))) = 4294967297
	base.MemoryCopy(m, W+8, b+144, int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if dW != 254 {
		goto w
	}
	Fn9347(m, b+40)
	a = m.M
	goto w
an:
	m.G0 = bk + 16
	goto a4
R:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = q
	dY = 0
	gk = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gk
	dZ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if dZ == 2 {
		bs = 20504916
		goto a5
	}
	d0 = 20504912
	bp = b + 40
	d1 = 0
	d2 = m.G0
	r = d2 - 32
	m.G0 = r
	bq = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = d1
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bq
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d3
	gl = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gl
	d4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if d4 != 2 {
		goto a6
	}
	Fn4273(m, br)
	a = m.M
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = bq
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if d6 == d5 {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = r + 32
	bs = 20504916
a5:
	Fn9344(m, b+144, h, bs)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d7 != 1 {
		goto a7
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
s:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bT + -1
	if bT != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+288)))
	Fn8868(m, J+8)
	a = m.M
	if J == -1 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bU + -1
	if bU != 1 {
		goto H
	}
	Fn12725(m, J)
	a = m.M
H:
	goto f
a6:
	Fn8670(m, d0, r+8)
	a = m.M
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
	goto f
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bV = 112
	eR = m.G0
	bW = eR - 16
	m.G0 = bW
	v = Fn12722(m, bV)
	a = m.M
	if v != 0 {
		goto a9
	}
	Fn8571(m, 8, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = Fn3114(m, s, b+40)
	a = m.M
	if H != 0 {
		goto ba
	}
	bt = b + 152
	d8 = m.G0
	am = d8 - 16
	m.G0 = am
	X = Fn4125(m)
	a = m.M
	if X == 0 {
		goto bb
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ea = *(*int32)(unsafe.Add(a, _consts[74]))
	if ea == 2 {
		goto bc
	}
	Fn8564(m, am+15)
	a = m.M
bc:
	eb = *(*int32)(unsafe.Add(a, _consts[75]))
	if d9 == eb {
		goto bd
	}
	Fn8565(m, bt, X)
	a = m.M
be:
	m.G0 = am + 16
	gr = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gt
	ec = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto s
	}
	Fn2144(m, s)
	a = m.M
	goto s
ba:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch ee + -5 {
	case 0:
		goto bf
	default:
		ab = q
		goto j
	case 4:
		goto bg
	}
bd:
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn8566(m, bt)
	a = m.M
	goto be
I:
	eh = 0
	gw = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gw
	ei = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if ei == 2 {
		bx = 20504948
		goto bh
	}
	ej = 20504944
	bu = b + 40
	ek = 0
	el = m.G0
	t = el - 32
	m.G0 = t
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ek
	bw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bv
	em = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = em
	gx = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gx
	en = *(*int32)(unsafe.Add(a, _consts[83]))
	if en != 2 {
		goto bi
	}
	Fn4273(m, bw)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = bv
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ep == eo {
		goto J
	}
	Fn8563(m)
	a = m.M
J:
	m.G0 = t + 32
	bx = 20504948
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn9338(m, b+144, h, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if er == 0 {
		goto bj
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	goto t
bg:
	gu = *(*int64)(unsafe.Add(a, uint32(H)))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if base.B2i32(gu^8314045561195225444|(gv^115) == 0) == 0 {
		ab = q
		goto j
	}
	goto I
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(H)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(H+4))))
	if ef^1701080941|(eg^108) != 0 {
		ab = q
		goto j
	}
	goto I
bi:
	Fn8670(m, ej, t+8)
	a = m.M
	goto J
bj:
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if I == 0 {
		goto bk
	}
	es = 0
	gC = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = gC
	by = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if by == 2 {
		bC = 20503948
		goto bl
	}
	et = 20503944
	bz = b + 144
	eu = 0
	ev = m.G0
	u = ev - 32
	m.G0 = u
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = eu
	bB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bA
	ew = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ew
	gD = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gD
	ex = *(*int32)(unsafe.Add(a, _consts[95]))
	if ex != 2 {
		goto bm
	}
	Fn4273(m, bB)
	a = m.M
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = bA
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ez == ey {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = u + 32
	bC = 20503948
bl:
	e = b + 144
	eA = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = 0
	eB = m.G0
	c = eB - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bD
	bE = Fn1799(m, I, eA, c+44)
	a = m.M
	if bE < bD {
		goto bn
	}
	if bE == 0 {
		goto bo
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, Y)
	a = m.M
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eC == 0 {
		goto bp
	}
	gE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gH
	bF = 1
bq:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH
	if bH != 0 {
		goto k
	}
	Fn2144(m, Y)
	a = m.M
k:
	m.G0 = c + 96
	bI = 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if eJ != bI {
		goto br
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = gP
	bM = by
	an = bI
bs:
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto L
	}
	Fn2144(m, I)
	a = m.M
L:
	eK = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(eK)
	if an != 2 {
		goto bt
	}
bk:
	bP = 0
bu:
	eL = 20504920
	eM = m.G0
	E = eM - 16
	m.G0 = E
	gU = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = gU
	eN = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 15
	if eN != 2 {
		goto bv
	}
	bQ = 20504932
bw:
	m.G0 = E + 16
	Fn9350(m, b+144, h, bQ)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eP != 1 {
		goto a8
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	goto t
bt:
	Fn8711(m, b+144)
	a = m.M
	if an&1 == 0 {
		bP = bM
		goto bu
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+70))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+62))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+54))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+46))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gT
	goto t
bm:
	Fn8670(m, et, u+8)
	a = m.M
	goto K
bx:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eI)
	bF = 0
	goto bq
bo:
	eH = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(eH)
	goto k
bn:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto by
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eE = *(*int32)(unsafe.Add(a, _consts[74]))
	if eE == 2 {
		goto bz
	}
	Fn8564(m, c+95)
	a = m.M
bz:
	eF = *(*int32)(unsafe.Add(a, _consts[75]))
	if eD == eF {
		goto bx
	}
	Fn8565(m, c+56, Z)
	a = m.M
bA:
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eG)
	aa = c + 56
	gI = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gL
	goto k
by:
	Fn8566(m, c+56)
	a = m.M
	goto bA
br:
	bJ = 2
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if bK == bJ {
		goto bB
	}
	bL = 0
bC:
	bM = bK
	an = bL
	goto bs
bB:
	bL = bJ
	goto bC
bv:
	eO = Fn8648(m, 20504928, E)
	a = m.M
	bQ = eO
	goto bw
bD:
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eQ
	eS = 4
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(eS)
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	ab = v
	goto j
a9:
	m.G0 = bW + 16
	goto bD
}
func Fn9673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, ix, q, es, dr, et, eu, ev, iy, b5, H, x, b, ds, I, y int32
	var J, r, c, s, t, u, v, h, l, n, o, w, i, j, cG, dt int32
	var z, A, B, C, D, E, F, S, iz, e, du, ew, ex, K, iA, iB int32
	var ey, iC, dv, cH, iD, iE, iF, ez, iG, iH, a2, eA, eB, iI, iJ, iK int32
	var iL, eC, b6, dw, iM, a3, dx, iN, iO, iP, eD, eE, bB, iQ, eF, eG int32
	var iR, eH, iS, eI, eJ, iT, eK, eL, eM, iU, b7, eN, eO, eP, cI, cJ int32
	var cK, k, iV, iW, b8, iX, iY, eQ, bC, iZ, i0, eR, dy, cL, dz, dA int32
	var eS, eT, eU, dB, eV, i1, eW, dC, dD, i2, i3, eX, bD, i4, i5, eY int32
	var cM, b9, cN, eZ, i6, i7, e0, cO, i8, i9, ja, jb, bE, e1, e2, jc int32
	var jd, je, jf, e3, jg, e4, L, jh, bF, cP, e5, ji, jj, e6, jk, jl int32
	var jm, jn, jo, cQ, jp, jq, jr, e7, js, jt, a4, e8, e9, ju, jv, jw int32
	var jx, fa, jy, jz, jA, jB, fb, jC, jD, jE, jF, jG, ca, fc, jH, dE int32
	var cR, jI, jJ, jK, jL, jM, cb, cS, cT, cU, cV, cW, cX, fd, fe, jN int32
	var ff, jO, jP, fg, jQ, jR, jS, jT, jU, jV, fh, P, jW, cY, cZ, Q int32
	var jX, c0, aJ, R, jY, jZ, fi, fj, c1, dF, c2, dG, fk, j0, bG, j1 int32
	var bH, j2, j3, fl, fm, a5, fn, aK, dH, j4, a6, dI, j5, j6, j7, fo int32
	var fp, bI, j8, fq, fr, j9, fs, ka, ft, fu, kb, fv, fw, fx, kc, cc int32
	var fy, fz, fA, c3, c4, cd, kd, ke, fB, kf, kg, fC, c5, kh, ki, kj int32
	var kk, bJ, fD, fE, kl, km, kn, ko, fF, kp, fG, N, kq, bK, c6, fH int32
	var d, fI, fJ, kr, ks, kt, ku, kv, kw, kx, ky, kz, c7, ce, kA, kB int32
	var c8, cf, a7, dJ, fK, fL, a8, bL, fM, fN, fO, fP, kC, dK, c9, fQ int32
	var dL, fR, fS, fT, da, dM, fU, fV, fW, kD, kE, a9, kF, dN, fX, cg int32
	var dO, dP, fY, bM, fZ, f0, f1, kG, f2, db, kH, dc, f3, f4, f5, f6 int32
	var kI, ba, dQ, f7, dR, f8, kJ, f9, dS, dT, kK, kL, kM, kN, kO, dU int32
	var dV, kP, ch, ga, gb, gc, bN, dW, gd, ge, aR, kQ, bO, gf, gg, gh int32
	var gi, kR, dX, dd, gj, dY, gk, gl, gm, de, dZ, gn, gp, gq, kS, kT int32
	var bb, kU, gr, gs, gt, ci, d0, d1, gu, kV, bP, gv, gw, gx, kW, gy int32
	var cj, kX, df, gz, gA, gB, gC, kY, bc, d2, gD, d3, gE, kZ, gF, d4 int32
	var d5, k0, k1, k2, k3, k4, d6, d7, k5, gG, gH, ck, dg, cl, k6, k7 int32
	var d8, d9, gI, gJ, gK, gL, cm, gM, gN, gO, bQ, ea, gP, gQ, cn, co int32
	var gR, gS, gT, gU, gV, k8, eb, gW, gX, gY, bR, k9, la, lb, dh, lc int32
	var ld, gZ, g0, g1, le, ec, g2, g3, di, g4, aL, ed, lf, bd, ee, lg int32
	var lh, li, g5, g6, bS, lj, g7, g8, lk, g9, ll, ha, hb, lm, hc, hd int32
	var he, ln, cp, hf, hg, hh, dj, dk, cq, lo, hi, lp, lq, hj, dl, lr int32
	var ls, lt, lu, bT, hk, hl, lv, lw, lx, ly, hm, lz, hn, O, lA, bU int32
	var dm, ho, lB, lC, lD, lE, lF, lG, lH, lI, be, bV, bW, bX, bY, bZ int32
	var b0, hp, hq, lJ, lK, hr, hs, ht, b1, lL, lM, lN, dn, lO, lP, hu int32
	var hv, hw, lQ, hx, hy, cr, lR, do, ef, eg, eh, ei, ej, ek, el, hz int32
	var hA, cs, ct, cu, b2, cv, cw, cx, cy, cz, cA, cB, cC, cD, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, em, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var f, bf, p, aS, aM, aT, aN, g, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, aO, aU, aV, aW, aX, aY, aP, aQ, bt, bu, bv int32
	var bw, bx, by, bz, aZ, ik, il, lS, b3, en, im, lT, lU, lV, in, io int32
	var lW, lX, lY, ip, iq, eo, ep, lZ, ir int32
	var is, G, T, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, dp, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt int64
	var mu, mv, mw, mx, my, mz, dq, mA, mB, mC, mD, mE, mF, mG, mH, mI int64
	var mJ, mK, mL, mM, mN, b4, mO, eq, er, cE, cF, aG, aH, aI, it, iu int64
	var iv, iw, a0, bA, a1, mP, mQ, mR int64
	_, _, _, _, _ = iD, iT, jp, kb, lm
	U = 0
	is = 0
	ix = m.G0
	q = ix - 336
	m.G0 = q
	es = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+8))
	if uint32(dr) < uint32(eu) {
		goto ar
	}
	ev = eu
as:
	if uint32(ev) <= uint32(es) {
		eo = l0
		ep = q
		goto C
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = 4
	H = l0
	x = l1
	b = q
	ds = es
	I = dr
	y = et
	J = iy
	r = q + 189
	c = q + 296
	s = q + 221
	t = q + 69
	u = q + 285
	v = q + 157
	h = q + 120 | b5
	l = q + 288 | b5
	n = q + 256 | b5
	o = q + 325
	w = q + 117
	i = q + 40 | b5
	j = q + 80 | b5
	cG = U
	dt = U
	z = U
	A = U
	B = U
	G = is
	C = U
	D = U
	E = U
	F = U
	S = U
	T = is
at:
	iz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = *(*int32)(unsafe.Add(a, uint32(iz+ds<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		ex = du
		goto au
	}
	ew = du + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	ex = ew
au:
	K = ds + 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+87)))
	if iB&32 != 0 {
		goto av
	}
	ey = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < ey {
		dv = ex
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = ey + 1
	iC = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = iC
aw:
	if 1073741823 < dv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dv + 1
ax:
	cH = Fn12723(m, 8)
	a = m.M
	if cH == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(cH))) = e
	ig = cH
	iw = 0
	ih = 1
	ii = 19765972
az:
	ij = 0
	f = H
	bf = x
	p = b
	aS = K
	aM = I
	aT = y
	aN = e
	g = J
	bg = r
	bh = c
	bi = s
	bj = t
	bk = u
	bl = v
	bm = h
	bn = l
	bo = n
	bp = o
	bq = w
	br = i
	bs = j
	aO = -2
	aU = ig
	a0 = iw
	aV = ih
	aW = ii
	aX = ij
	aY = ij
	aP = cG
	aQ = dt
	bt = z
	bu = A
	bv = B
	bA = G
	bw = C
	bx = D
	by = E
	bz = F
	aZ = S
	a1 = T
b:
	ik = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ik {
		goto D
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = il
	if il != 0 {
		goto D
	}
	Fn2144(m, aN)
	a = m.M
D:
	if aO != -2 {
		goto aA
	}
	mP = *(*int64)(unsafe.Add(a, uint32(g)))
	if mP == 0 {
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if lS == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	en = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if en == 0 {
		goto aB
	}
	im = *(*int32)(unsafe.Add(a, uint32(b3)))
	if im == 0 {
		goto aC
	}
	m.T0[im].(func(*base.Module, int32))(m, en)
	a = m.M
aC:
	lT = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if lT != 0 {
		Fn12726(m, en)
		a = m.M
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	lW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+24)))
	*(*uint16)(unsafe.Add(a, uint32(g)+37)) = uint16(lW)
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+26)))
	*(*uint8)(unsafe.Add(a, uint32(g)+39)) = uint8(lX)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aP<<8 | aX&255
	eo = f
	ep = p
C:
	*(*int32)(unsafe.Add(a, uint32(eo)+44)) = -2
	ir = ep
aD:
	m.G0 = ir + 336
	return
aE:
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aQ
	mR = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+29)) = mR
	lZ = *(*int32)(unsafe.Add(a, uint32(p)+15))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = lZ
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f))) = aP<<8 | aX&255
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aO
	ir = p
	goto aD
ar:
	ev = dr
	goto as
aF:
	eo = f
	ep = p
	goto C
E:
	Fn2144(m, h2)
	a = m.M
	f = hD
	bf = hE
	p = hF
	aS = hG
	aM = hH
	aT = hI
	aN = hJ
	g = hK
	bg = hL
	bh = hM
	bi = hN
	bj = hO
	bk = hP
	bl = hQ
	bm = hR
	bn = hS
	bo = hT
	bp = hU
	bq = hV
	br = hW
	bs = hX
	aO = hY
	aU = hZ
	a0 = it
	aV = h0
	aW = h1
	aX = h3
	aY = h4
	aP = h5
	aQ = h6
	bt = h7
	bu = h8
	bv = h9
	bA = iu
	bw = ia
	bx = ib
	by = ic
	bz = id
	aZ = ie
	a1 = iv
	goto b
a:
	em = -2
	hB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hB {
		f = V
		bf = W
		p = X
		aS = Y
		aM = Z
		aT = aa
		aN = ab
		g = ac
		bg = ad
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		bn = ak
		bo = al
		bp = am
		bq = an
		br = ao
		bs = ap
		aO = em
		aU = aq
		a0 = aG
		aV = ar
		aW = as
		aX = au
		aY = av
		aP = aw
		aQ = ax
		bt = ay
		bu = az
		bv = aA
		bA = aH
		bw = aB
		bx = aC
		by = aD
		bz = aE
		aZ = aF
		a1 = aI
		goto b
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hC
	if hC != 0 {
		f = V
		bf = W
		p = X
		aS = Y
		aM = Z
		aT = aa
		aN = ab
		g = ac
		bg = ad
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		bn = ak
		bo = al
		bp = am
		bq = an
		br = ao
		bs = ap
		aO = em
		aU = aq
		a0 = aG
		aV = ar
		aW = as
		aX = au
		aY = av
		aP = aw
		aQ = ax
		bt = ay
		bu = az
		bv = aA
		bA = aH
		bw = aB
		bx = aC
		by = aD
		bz = aE
		aZ = aF
		a1 = aI
		goto b
	}
	hD = V
	hE = W
	hF = X
	hG = Y
	hH = Z
	hI = aa
	hJ = ab
	hK = ac
	hL = ad
	hM = ae
	hN = af
	hO = ag
	hP = ah
	hQ = ai
	hR = aj
	hS = ak
	hT = al
	hU = am
	hV = an
	hW = ao
	hX = ap
	hY = em
	hZ = aq
	it = aG
	h0 = ar
	h1 = as
	h2 = at
	h3 = au
	h4 = av
	h5 = aw
	h6 = ax
	h7 = ay
	h8 = az
	h9 = aA
	iu = aH
	ia = aB
	ib = aC
	ic = aD
	id = aE
	ie = aF
	iv = aI
	goto E
d:
	fn = 0
	aK = Fn3050(m, 19580696, 3, 1, fn, fn)
	a = m.M
	if aK == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	dH = b + 256
	j4 = m.G0
	a6 = j4 - 16
	m.G0 = a6
	dI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dI == 20193232 {
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dI+84)))
	if j5&536870912 != 0 {
		goto l
	}
	j6 = Fn2627(m, dI, 20193232)
	a = m.M
	if j6 != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	cd = -1
F:
	m.G0 = a6 + 16
	kd = base.B2i32(cd < 0)
	if cd < 0 {
		goto aH
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cd != 0 {
		goto aI
	}
	fB = 0
aJ:
	d = fB
G:
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fI {
		goto H
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fJ
	if fJ != 0 {
		goto H
	}
	Fn2144(m, aK)
	a = m.M
H:
	if kd == 0 {
		goto aK
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(kr)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(ks)
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+216))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	mt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cs = kv
	cE = mt
	ct = kw
	cu = ku
	b2 = ky
	cv = kt
	cw = kx
	cx = z
	cy = A
	cz = B
	cF = G
	cA = C
	cB = D
	cC = E
	cD = F
h:
	Fn9357(m, b+40)
	a = m.M
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = h
	ak = l
	al = n
	am = o
	an = w
	ao = i
	ap = j
	aq = cs
	aG = cE
	ar = ct
	as = cu
	at = k
	au = b2
	av = cv
	aw = int32(uint32(b2) >> 8)
	ax = cw
	ay = cx
	az = cy
	aA = cz
	aH = cF
	aB = cA
	aC = cB
	aD = cC
	aE = cD
	aF = S
	aI = T
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483588
	if P != 0 {
		Fn12726(m, cZ)
		a = m.M
	}
	if Q != 0 {
		Fn12726(m, aJ)
		a = m.M
	}
	if R == 0 {
		a5 = aJ
		goto d
	}
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[62]))
	if j2 < j3 {
		goto aL
	}
	Fn8601(m, R)
	a = m.M
	a5 = aJ
	goto d
aM:
	Fn8571(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8571(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8571(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	j1 = m.G0
	bH = j1 - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(bH))) = 19580037
	Fn11408(m, b+296)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bH)
	Fn8594(m, 16963262, bH+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	j0 = m.G0
	bG = j0 - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(bG))) = 19580037
	Fn11408(m, b+296)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bG)
	Fn8594(m, 16963262, bG+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8570(m, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	iD = 0
	l2 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = l2
	iE = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if iE == 2 {
		eC = 20512508
		goto aW
	}
	iF = 20512504
	ez = b + 288
	iG = 0
	iH = m.G0
	a2 = iH - 32
	m.G0 = a2
	eA = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = iG
	eB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = eB
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = eA
	iI = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = iI
	l3 = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = l3
	iJ = *(*int32)(unsafe.Add(a, _consts[98]))
	if iJ != 2 {
		goto aX
	}
	Fn4273(m, eB)
	a = m.M
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = eA
	iL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if iL == iK {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = a2 + 32
	eC = 20512508
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dw = b + 40
	iM = m.G0
	a3 = iM - 16
	m.G0 = a3
	dx = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dx == 20193232 {
		goto n
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dx+84)))
	if iN&536870912 != 0 {
		goto n
	}
	iO = Fn2627(m, dx, 20193232)
	a = m.M
	if iO != 0 {
		goto n
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	cK = -1
J:
	m.G0 = a3 + 16
	if cK < 0 {
		goto aY
	}
	if cK == 0 {
		goto aZ
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+87)))
	if iW&16 != 0 {
		goto a0
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741824 <= b8 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = b8 + 1
	if b8 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = b8
	if b8 != 0 {
		goto o
	}
	Fn2144(m, 20225472)
	a = m.M
o:
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if iX == 3 {
		eR = 20514864
		goto a1
	}
	iY = m.G0
	eQ = 16
	bC = iY - eQ
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 0
	Fn8573(m, b+288, 20514824, 4603, 19580037, 19, bC+4)
	a = m.M
	m.G0 = bC + eQ
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iZ != 0 {
		goto aT
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eR = i0
a1:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if dy == cL {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy+172)))
	if dz != 0 {
		goto a2
	}
	dA = dy
a3:
	if dA != cL {
		goto a4
	}
	dD = 1
L:
	if dD != 0 {
		goto K
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if i2 == 3 {
		eY = 20514864
		goto a5
	}
	i3 = m.G0
	eX = 16
	bD = i3 - eX
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = 0
	Fn8573(m, b+288, 20514824, 4603, 19580037, 19, bD+4)
	a = m.M
	m.G0 = bD + eX
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i4 != 0 {
		goto aS
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eY = i5
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(eY)))
	b9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741824 <= b9 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = b9 + 1
	if b9 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = b9
	if b9 != 0 {
		goto p
	}
	Fn2144(m, cM)
	a = m.M
p:
	cN = Fn12723(m, 8)
	a = m.M
	if cN == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = 49
	*(*int32)(unsafe.Add(a, uint32(cN))) = 19612656
	eZ = 0
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = h
	ak = l
	al = n
	am = o
	an = w
	ao = i
	ap = j
	aq = cN
	aG = 0
	ar = 1
	as = 19578072
	at = k
	au = eZ
	av = eZ
	aw = cG
	ax = dt
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
aX:
	Fn8670(m, iF, a2+8)
	a = m.M
	goto I
K:
	fh = 1
	P = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if P == 0 {
		cZ = fh
		goto M
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k+40)))
	cY = Fn12723(m, P)
	a = m.M
	if cY == 0 {
		goto aQ
	}
	if P == 0 {
		cZ = cY
		goto M
	}
	base.MemoryCopy(m, cY, jW, P)
	cZ = cY
M:
	Q = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if Q == 0 {
		aJ = fh
		goto N
	}
	jX = *(*int32)(unsafe.Add(a, uint32(k+52)))
	c0 = Fn12723(m, Q)
	a = m.M
	if c0 == 0 {
		goto aP
	}
	if Q == 0 {
		aJ = c0
		goto N
	}
	base.MemoryCopy(m, c0, jX, Q)
	aJ = c0
N:
	R = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if R == 0 {
		goto O
	}
	jY = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[62]))
	if jZ <= jY {
		goto aO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fi + 1
O:
	fj = 1
	if P == 0 {
		dF = fj
		goto P
	}
	c1 = Fn12723(m, P)
	a = m.M
	if c1 == 0 {
		goto aN
	}
	if P == 0 {
		dF = c1
		goto P
	}
	base.MemoryCopy(m, c1, cZ, P)
	dF = c1
P:
	if Q == 0 {
		dG = fj
		goto Q
	}
	c2 = Fn12723(m, Q)
	a = m.M
	if c2 == 0 {
		goto aM
	}
	if Q == 0 {
		dG = c2
		goto Q
	}
	base.MemoryCopy(m, c2, aJ, Q)
	dG = c2
Q:
	if R == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= fk {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fk + 1
	goto m
a0:
	jp = 0
	md = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = md
	jq = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 335
	if jq == 2 {
		fa = 20512524
		goto a6
	}
	jr = 20512520
	e7 = b + 256
	js = 0
	jt = m.G0
	a4 = jt - 32
	m.G0 = a4
	e8 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = js
	e9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = e9
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = e8
	ju = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = ju
	me = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = me
	jv = *(*int32)(unsafe.Add(a, _consts[101]))
	if jv != 2 {
		goto a7
	}
	Fn4273(m, e9)
	a = m.M
	jw = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = e8
	jx = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if jx == jw {
		goto R
	}
	Fn8563(m)
	a = m.M
R:
	m.G0 = a4 + 32
	fa = 20512524
a6:
	jy = *(*int32)(unsafe.Add(a, uint32(fa)))
	Fn9338(m, b+288, e, jy)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jz != 1 {
		goto a8
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(jA)
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jB)
	fb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+316))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = h
	ak = l
	al = n
	am = o
	an = w
	ao = i
	ap = j
	aq = jE
	aG = mf
	ar = jF
	as = jD
	at = k
	au = fb
	av = jC
	aw = int32(uint32(fb) >> 8)
	ax = jG
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
aZ:
	cQ = Fn12723(m, 8)
	a = m.M
	if cQ == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 19763840
	ig = cQ
	iw = 0
	ih = 1
	ii = 19578040
	goto az
aY:
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = i7 + 88
	cO = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = i6
	if cO == 0 {
		goto a9
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	i9 = *(*int32)(unsafe.Add(a, _consts[74]))
	if i9 == 2 {
		goto ba
	}
	ja = 0
	jb = m.G0
	bE = jb - 16
	m.G0 = bE
	e1 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ja
	e2 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = b + 335
	jc = *(*int32)(unsafe.Add(a, _consts[74]))
	if jc != 2 {
		goto bb
	}
	Fn4273(m, e2)
	a = m.M
	jd = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = e1
	je = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if je == jd {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = bE + 16
ba:
	jf = *(*int32)(unsafe.Add(a, _consts[75]))
	if i8 == jf {
		goto aV
	}
	e3 = 0
	jg = m.G0
	e4 = 48
	L = jg - e4
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cO
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(e3)
	jh = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+47)) = uint8(jh)
	Fn11411(m, L+36, L+47)
	a = m.M
	l4 = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = l7
	m.G0 = L + e4
	l8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mb
bc:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ji)
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jj)
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+188)))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	f = H
	bf = x
	p = b
	aS = K
	aM = I
	aT = y
	aN = e
	g = J
	bg = r
	bh = c
	bi = s
	bj = t
	bk = u
	bl = v
	bm = h
	bn = l
	bo = n
	bp = o
	bq = w
	br = i
	bs = j
	aO = -2
	aU = jm
	a0 = mc
	aV = jn
	aW = jl
	aX = e6
	aY = jk
	aP = int32(uint32(e6) >> 8)
	aQ = jo
	bt = z
	bu = A
	bv = B
	bA = G
	bw = C
	bx = D
	by = E
	bz = F
	aZ = S
	a1 = T
	goto b
n:
	iP = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if iP != 20225472 {
		goto bd
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	if eD != -1 {
		eM = eD
		goto T
	}
bd:
	eE = Fn2165(m, b6)
	a = m.M
	if eE != -1 {
		eM = eE
		goto T
	}
	bB = Fn4125(m)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	if iQ == eF {
		goto be
	}
	Fn4105(m, bB)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	cK = -1
	goto J
T:
	iU = Fn1781(m, e, b6, eM, a3+12)
	a = m.M
	if iU != -3 {
		goto bf
	}
	cI = 0
	cJ = -1
r:
	*(*int32)(unsafe.Add(a, uint32(dw))) = cI
	cK = cJ
	goto J
be:
	eG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eG != 20193232 {
		goto bg
	}
	eI = 17036955
	eJ = eF
bh:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b6
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bB
	iT = Fn4103(m, eJ, eI, a3)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eL
	if eL != 0 {
		goto q
	}
	Fn2144(m, bB)
	a = m.M
	goto q
bg:
	iR = Fn2627(m, eG, 20193232)
	a = m.M
	if iR != 0 {
		goto bi
	}
	eH = 17036996
bj:
	iS = *(*int32)(unsafe.Add(a, _consts[2]))
	eI = eH
	eJ = iS
	goto bh
bi:
	eH = 17036955
	goto bj
bf:
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if b7 == 0 {
		eN = 0
		cI = eN
		cJ = eN
		goto r
	}
	eO = 1
	eP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eP {
		cI = b7
		cJ = eO
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eP + 1
	cI = b7
	cJ = eO
	goto r
s:
	dD = dC
	goto L
a2:
	eT = 0
	eU = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	if eU < 1 {
		dC = eT
		goto s
	}
	dB = dz + 16
	eV = eU
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if i1 == cL {
		goto bl
	}
	eW = eV + -1
	if eW == 0 {
		dC = eT
		goto s
	}
	dB = dB + 4
	eV = eW
	goto bk
bm:
	dC = base.B2i32(cL == 20217688)
	goto s
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(dA+128)))
	if eS != 0 {
		dA = eS
		goto a3
	}
	goto bm
bl:
	dD = 1
	goto L
a9:
	bF = b + 160
	cP = Fn12722(m, 8)
	a = m.M
	if cP != 0 {
		goto bn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn11406(m, bE+4)
	a = m.M
	goto S
bn:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cP))) = 19765396
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bF)+28)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(e5)
	goto bc
a7:
	Fn8670(m, jr, a4+8)
	a = m.M
	goto R
a8:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	fc = Fn3114(m, k, b+256)
	a = m.M
	if fc != 0 {
		goto bo
	}
	jH = m.G0
	dE = jH - 16
	m.G0 = dE
	cR = Fn4125(m)
	a = m.M
	if cR == 0 {
		goto bp
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	jJ = *(*int32)(unsafe.Add(a, _consts[74]))
	if jJ == 2 {
		goto bq
	}
	Fn8564(m, dE+15)
	a = m.M
bq:
	jK = *(*int32)(unsafe.Add(a, _consts[75]))
	if jI == jK {
		goto br
	}
	Fn8565(m, c, cR)
	a = m.M
bs:
	m.G0 = dE + 16
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(jL)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jM)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	cS = int32(uint32(cb) >> 8)
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	if ca == 0 {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = h
		ak = l
		al = n
		am = o
		an = w
		ao = i
		ap = j
		aq = cV
		aG = dp
		ar = cU
		as = cW
		at = k
		au = cb
		av = cX
		aw = cS
		ax = cT
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fd {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = h
		ak = l
		al = n
		am = o
		an = w
		ao = i
		ap = j
		aq = cV
		aG = dp
		ar = cU
		as = cW
		at = k
		au = cb
		av = cX
		aw = cS
		ax = cT
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fe
	if fe != 0 {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = h
		ak = l
		al = n
		am = o
		an = w
		ao = i
		ap = j
		aq = cV
		aG = dp
		ar = cU
		as = cW
		at = k
		au = cb
		av = cX
		aw = cS
		ax = cT
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	Fn2144(m, ca)
	a = m.M
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = h
	ak = l
	al = n
	am = o
	an = w
	ao = i
	ap = j
	aq = cV
	aG = dp
	ar = cU
	as = cW
	at = k
	au = cb
	av = cX
	aw = cS
	ax = cT
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
bo:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn9689(m, b+80, fc, jN, ca)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ff != -1 {
		goto bt
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(jO)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jP)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = h
	ak = l
	al = n
	am = o
	an = w
	ao = i
	ap = j
	aq = jS
	aG = mg
	ar = jT
	as = jR
	at = k
	au = fg
	av = jQ
	aw = int32(uint32(fg) >> 8)
	ax = jU
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
br:
	Fn8570(m, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8566(m, c)
	a = m.M
	goto bs
bt:
	jV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = jV
	mh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = mk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ff
	a5 = cG
	goto d
aL:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		a5 = aJ
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fm
	if fm != 0 {
		a5 = aJ
		goto d
	}
	Fn2144(m, R)
	a = m.M
	a5 = aJ
	goto d
bu:
	Fn8570(m, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	kf = 0
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	fC = kg + 88
	c5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = kf
	if c5 == 0 {
		goto bv
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	ki = *(*int32)(unsafe.Add(a, _consts[74]))
	if ki == 2 {
		goto bw
	}
	kj = 0
	kk = m.G0
	bJ = kk - 16
	m.G0 = bJ
	fD = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = kj
	fE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = b + 335
	kl = *(*int32)(unsafe.Add(a, _consts[74]))
	if kl != 2 {
		goto bx
	}
	Fn4273(m, fE)
	a = m.M
	km = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = fD
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if kn == km {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = bJ + 16
bw:
	ko = *(*int32)(unsafe.Add(a, _consts[75]))
	if kh == ko {
		goto bu
	}
	fF = 0
	kp = m.G0
	fG = 48
	N = kp - fG
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(fF)
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(fF)
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+47)) = uint8(kq)
	Fn11411(m, N+36, N+47)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = mo
	m.G0 = N + fG
	mp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ms
	d = a5
	goto G
l:
	j7 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if j7 != 20225472 {
		goto by
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if fo != -1 {
		fx = fo
		goto V
	}
by:
	fp = Fn2165(m, aK)
	a = m.M
	if fp != -1 {
		fx = fp
		goto V
	}
	bI = Fn4125(m)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	fq = *(*int32)(unsafe.Add(a, _consts[2]))
	if j8 == fq {
		goto bz
	}
	Fn4105(m, bI)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	cd = -1
	goto F
V:
	kc = Fn1781(m, e, aK, fx, a6+12)
	a = m.M
	if kc != -3 {
		goto bA
	}
	c3 = 0
	c4 = -1
u:
	*(*int32)(unsafe.Add(a, uint32(dH))) = c3
	cd = c4
	goto F
bz:
	fr = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if fr != 20193232 {
		goto bB
	}
	ft = 17036955
	fu = fq
bC:
	*(*int32)(unsafe.Add(a, uint32(a6))) = aK
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bI
	kb = Fn4103(m, fu, ft, a6)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fv {
		goto t
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fw
	if fw != 0 {
		goto t
	}
	Fn2144(m, bI)
	a = m.M
	goto t
bB:
	j9 = Fn2627(m, fr, 20193232)
	a = m.M
	if j9 != 0 {
		goto bD
	}
	fs = 17036996
bE:
	ka = *(*int32)(unsafe.Add(a, _consts[2]))
	ft = fs
	fu = ka
	goto bC
bD:
	fs = 17036955
	goto bE
bA:
	cc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if cc == 0 {
		fy = 0
		c3 = fy
		c4 = fy
		goto u
	}
	fz = 1
	fA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fA {
		c3 = cc
		c4 = fz
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fA + 1
	c3 = cc
	c4 = fz
	goto u
aI:
	fB = ke
	goto aJ
bv:
	bK = b + 192
	c6 = Fn12722(m, 8)
	a = m.M
	if c6 != 0 {
		goto bF
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn11406(m, bJ+4)
	a = m.M
	goto U
bG:
	d = a5
	goto G
bF:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c6))) = 19765396
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(bK)+28)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(fH)
	goto bG
aK:
	if d == 0 {
		goto bH
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(kz)+84))
	if c7&67108864 != 0 {
		goto bI
	}
	ce = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < ce {
		c8 = c7
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = ce + 1
	if ce == 1073741823 {
		c8 = c7
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = ce
	if ce != 0 {
		c8 = c7
		goto v
	}
	Fn2144(m, 20216096)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	c8 = kB
v:
	if c8&33554432 != 0 {
		goto bJ
	}
	cf = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741824 <= cf {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = cf + 1
	if cf == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = cf
	if cf != 0 {
		goto w
	}
	Fn2144(m, 20187664)
	a = m.M
w:
	a7 = Fn12723(m, 8)
	a = m.M
	if a7 != 0 {
		goto bK
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g4 = 0
	aL = Fn3050(m, 19580702, 5, 1, g4, g4)
	a = m.M
	if aL == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ed = b + 240
	lf = m.G0
	bd = lf - 16
	m.G0 = bd
	ee = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ee == 20193232 {
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ee+84)))
	if lg&536870912 != 0 {
		goto x
	}
	lh = Fn2627(m, ee, 20193232)
	a = m.M
	if lh != 0 {
		goto x
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	cq = -1
W:
	m.G0 = bd + 16
	if cq < 0 {
		goto bM
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto bN
	}
	hi = 0
bO:
	be = hi
	bV = A
	bW = B
	b4 = G
	bX = C
	bY = D
	bZ = E
	b0 = F
bP:
	hp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hp {
		goto X
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hq
	if hq != 0 {
		goto X
	}
	Fn2144(m, aL)
	a = m.M
X:
	if -1 < cq {
		goto bQ
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+230)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(lJ)
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(lK)
	if di == -1 {
		goto Y
	}
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hs == 0 {
		goto bR
	}
	ht = hs
	b1 = hr
bS:
	lL = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch lL {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
	}
e:
	hw = ht + -1
	if hw != 0 {
		ht = hw
		b1 = b1 + 16
		goto bS
	}
bR:
	lQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if lQ == 0 {
		goto Y
	}
	Fn12725(m, hr)
	a = m.M
Y:
	cs = bY
	cE = b4
	ct = bX
	cu = bZ
	b2 = bV
	cv = b0
	cw = bW
	cx = be
	cy = bV
	cz = bW
	cF = b4
	cA = bX
	cB = bY
	cC = bZ
	cD = b0
	goto h
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		di = ec
		goto i
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		di = ec
		goto i
	}
	Fn2144(m, d)
	a = m.M
	di = ec
	goto i
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	eb = b + 228
	gW = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if gX == 0 {
		goto bV
	}
	gY = gX
	bR = gW
bW:
	k9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	switch k9 {
	case 0:
		goto bX
	case 1:
		goto bY
	default:
	}
f:
	g1 = gY + -1
	if g1 != 0 {
		gY = g1
		bR = bR + 16
		goto bW
	}
bV:
	le = *(*int32)(unsafe.Add(a, uint32(eb)))
	if le == 0 {
		goto bZ
	}
	Fn12725(m, gW)
	a = m.M
bZ:
	goto Z
ab:
	gP = int32(uint32(ea) >> 1)
	if gP == 0 {
		goto b0
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cn = gQ
	co = gQ + ea<<4 + -16
	gR = gP
b1:
	mA = *(*int64)(unsafe.Add(a, uint32(cn)))
	mB = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(cn))) = mB
	*(*int64)(unsafe.Add(a, uint32(co))) = mA
	gS = 8
	gT = cn + gS
	mC = *(*int64)(unsafe.Add(a, uint32(gT)))
	gU = co + gS
	mD = *(*int64)(unsafe.Add(a, uint32(gU)))
	*(*int64)(unsafe.Add(a, uint32(gT))) = mD
	*(*int64)(unsafe.Add(a, uint32(gU))) = mC
	gV = gR + -1
	if gV != 0 {
		cn = cn + 16
		co = co + -16
		gR = gV
		goto b1
	}
b0:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k8
	mE = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(h))) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto Z
g:
	if bQ == 0 {
		goto aa
	}
	ea = bQ
	goto ab
ac:
	Fn2144(m, d)
	a = m.M
	bQ = gO
	goto g
y:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		bQ = cm
		goto g
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gN
	if gN != 0 {
		bQ = cm
		goto g
	}
	gO = cm
	goto ac
ad:
	Fn8571(m, 8, gL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8571(m, 8, gK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	di = -1
	goto i
bK:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(a7))) = 19617960
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(ck)
	dg = 19578072
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cl
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k6)
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(k7)
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gI {
		cs = a7
		cE = dq
		ct = cl
		cu = dg
		b2 = d9
		cv = ck
		cw = d8
		cx = z
		cy = A
		cz = B
		cF = G
		cA = C
		cB = D
		cC = E
		cD = F
		goto h
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gJ
	if gJ != 0 {
		cs = a7
		cE = dq
		ct = cl
		cu = dg
		b2 = d9
		cv = ck
		cw = d8
		cx = z
		cy = A
		cz = B
		cF = G
		cA = C
		cB = D
		cC = E
		cD = F
		goto h
	}
	Fn2144(m, d)
	a = m.M
	cs = a7
	cE = dq
	ct = cl
	cu = dg
	b2 = d9
	cv = ck
	cw = d8
	cx = z
	cy = A
	cz = B
	cF = G
	cA = C
	cB = D
	cC = E
	cD = F
	goto h
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		ge = dW
		goto b2
	}
	gd = dW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gd
	ge = gd
b2:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 0 {
		dX = ge
		goto b3
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(kQ)))
	gf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gf {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf + 1
b4:
	Fn9690(m, b+256, bO)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gg {
		goto af
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gh
	if gh != 0 {
		goto af
	}
	Fn2144(m, bO)
	a = m.M
af:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if gi != -1 {
		goto b5
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = kR
b3:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 34359738368
	if 1073741823 < dX {
		bQ = dd
		goto g
	}
	gj = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		bQ = dd
		goto g
	}
	gO = dd
	goto ac
bI:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		fL = dJ
		goto b6
	}
	fK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	fL = fK
b6:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		dK = fL
		goto b7
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fM + 1
b8:
	Fn9690(m, b+256, bL)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fN {
		goto ag
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fO
	if fO != 0 {
		goto ag
	}
	Fn2144(m, bL)
	a = m.M
ag:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fP != -1 {
		goto b9
	}
	kC = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = kC
b7:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 34359738368
	if 1073741823 < dK {
		bN = c9
		goto k
	}
	fQ = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ
	if fQ == 0 {
		gc = c9
		goto ah
	}
	bN = c9
k:
	if bN != 0 {
		ea = bN
		goto ab
	}
	goto aa
ah:
	Fn2144(m, d)
	a = m.M
	bN = gc
	goto k
b9:
	dL = a8 + -1
	if 268435454 < uint32(dL) {
		goto j
	}
	fR = 3
	if uint32(fR) < uint32(dL) {
		goto ca
	}
	fS = fR
cb:
	fT = fS + 1
	da = fT << 4
	if 2147483641 <= uint32(da) {
		goto j
	}
	if da != 0 {
		goto cc
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dM
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		fV = 28
		goto ai
	}
	fU = Fn12731(m, 16, dM)
	a = m.M
	if fU != 0 {
		goto cd
	}
	fW = 48
ce:
	if fW != 0 {
		gK = dM
		goto ae
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a9 = kD
cf:
	if a9 == 0 {
		gK = da
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fP
	mu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = mu
	kF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = kF
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fT
	if a8 == dN {
		ch = dN
		goto z
	}
	fX = 20
	cg = 1
	dO = fX
	dP = d + fX
	fY = a9
cg:
	bM = *(*int32)(unsafe.Add(a, uint32(dP)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fZ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fZ + 1
ch:
	Fn9690(m, b+288, bM)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f0 {
		goto aj
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f1
	if f1 != 0 {
		goto aj
	}
	Fn2144(m, bM)
	a = m.M
aj:
	mv = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mv
	kG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kG
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if f2 == -1 {
		ch = cg
		goto z
	}
	db = cg + 1
	kH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cg != kH {
		dU = fY
		goto ak
	}
	dc = b + 228
	f3 = a8 - db
	if uint32(a8) < uint32(f3) {
		goto ci
	}
	f4 = f3
cj:
	f5 = f4 + 1
	f6 = 16
	kI = m.G0
	ba = kI - f6
	m.G0 = ba
	dQ = f5 + cg
	if uint32(f5) <= uint32(dQ) {
		goto ck
	}
	f7 = 0
	Fn8633(m, f7, f7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	fS = dL
	goto cb
cc:
	kE = Fn12723(m, da)
	a = m.M
	a9 = kE
	goto cf
ai:
	fW = fV
	goto ce
cd:
	*(*int32)(unsafe.Add(a, uint32(b+288))) = fU
	fV = 0
	goto ai
z:
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ga {
		bN = ch
		goto k
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gb
	if gb != 0 {
		bN = ch
		goto k
	}
	gc = ch
	goto ah
cl:
	ch = a8
	goto z
ak:
	dV = dU + dO
	*(*int32)(unsafe.Add(a, uint32(dV+-4))) = f2
	mw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(dV))) = mw
	kP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = db
	if a8 != db {
		cg = db
		dO = dO + 16
		dP = dP + 4
		fY = dU
		goto cg
	}
	goto cl
ci:
	f4 = 0
	goto cj
cm:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dU = kO
	goto ak
ck:
	dR = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	kJ = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f9 = f8 << 1
	if uint32(dQ) < uint32(f9) {
		goto cn
	}
	dS = dQ
co:
	if uint32(dS) < uint32(dR) {
		goto cp
	}
	dT = dS
cq:
	Fn8635(m, ba+dR, f8, kJ, dT, 8, f6)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if kK != 1 {
		goto cr
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, kL, kM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	dS = f9
	goto co
cp:
	dT = dR
	goto cq
cr:
	kN = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dT
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = kN
	m.G0 = ba + 16
	goto cm
b5:
	dY = aR + -1
	if 268435454 < uint32(dY) {
		goto j
	}
	gk = 3
	if uint32(gk) < uint32(dY) {
		goto cs
	}
	gl = gk
ct:
	gm = gl + 1
	de = gm << 4
	if 2147483641 <= uint32(de) {
		goto j
	}
	if de != 0 {
		goto cu
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dZ
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		gp = 28
		goto al
	}
	gn = Fn12731(m, 16, dZ)
	a = m.M
	if gn != 0 {
		goto cv
	}
	gq = 48
cw:
	if gq != 0 {
		gL = dZ
		goto ad
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bb = kS
cx:
	if bb == 0 {
		gL = de
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gi
	mx = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(bb)+4)) = mx
	kU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = kU
	gr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gm
	gs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aR) < uint32(gs) {
		goto cy
	}
	gt = gs
cz:
	if uint32(gt) < 2 {
		cm = gr
		goto y
	}
	ci = 1
	d0 = 4
	d1 = 20
	gu = bb
cA:
	kV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(kV+d0)))
	gv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gv {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gv + 1
cB:
	Fn9690(m, b+288, bP)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gw {
		goto am
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gx
	if gx != 0 {
		goto am
	}
	Fn2144(m, bP)
	a = m.M
am:
	my = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = my
	kW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kW
	gy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if gy != -1 {
		goto cC
	}
	cm = ci
	goto y
cs:
	gl = dY
	goto ct
cu:
	kT = Fn12723(m, de)
	a = m.M
	bb = kT
	goto cx
al:
	gq = gp
	goto cw
cv:
	*(*int32)(unsafe.Add(a, uint32(b+288))) = gn
	gp = 0
	goto al
cy:
	gt = aR
	goto cz
cC:
	cj = ci + 1
	kX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ci != kX {
		d6 = gu
		goto an
	}
	df = b + 228
	gz = aR - cj
	if uint32(aR) < uint32(gz) {
		goto cD
	}
	gA = gz
cE:
	gB = gA + 1
	gC = 16
	kY = m.G0
	bc = kY - gC
	m.G0 = bc
	d2 = gB + ci
	if uint32(gB) <= uint32(d2) {
		goto cF
	}
	gD = 0
	Fn8633(m, gD, gD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	d7 = d6 + d1
	*(*int32)(unsafe.Add(a, uint32(d7+-4))) = gy
	mz = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(d7))) = mz
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cj
	gG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aR) < uint32(gG) {
		goto cG
	}
	gH = gG
cH:
	if uint32(cj) < uint32(gH) {
		ci = cj
		d0 = d0 + 4
		d1 = d1 + 16
		gu = d6
		goto cA
	}
	cm = cj
	goto y
cD:
	gA = 0
	goto cE
cI:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d6 = k4
	goto an
cF:
	d3 = 4
	gE = *(*int32)(unsafe.Add(a, uint32(df)))
	kZ = *(*int32)(unsafe.Add(a, uint32(df)+4))
	gF = gE << 1
	if uint32(d2) < uint32(gF) {
		goto cJ
	}
	d4 = d2
cK:
	if uint32(d4) < uint32(d3) {
		goto cL
	}
	d5 = d4
cM:
	Fn8635(m, bc+d3, gE, kZ, d5, 8, gC)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if k0 != 1 {
		goto cN
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn8633(m, k1, k2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	d4 = gF
	goto cK
cL:
	d5 = d3
	goto cM
cN:
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(df))) = d5
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = k3
	m.G0 = bc + 16
	goto cI
cG:
	gH = aR
	goto cH
bY:
	dh = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[62]))
	if lc < ld {
		goto cO
	}
	Fn8601(m, dh)
	a = m.M
	goto f
bX:
	la = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	if la == 0 {
		goto f
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	Fn12725(m, lb)
	a = m.M
	goto f
cO:
	gZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gZ {
		goto f
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = g0
	if g0 != 0 {
		goto f
	}
	Fn2144(m, dh)
	a = m.M
	goto f
cP:
	Fn8570(m, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	lp = 0
	lq = *(*int32)(unsafe.Add(a, _consts[0]))
	hj = lq + 88
	dl = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = lp
	if dl == 0 {
		goto cQ
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ls = *(*int32)(unsafe.Add(a, _consts[74]))
	if ls == 2 {
		goto cR
	}
	lt = 0
	lu = m.G0
	bT = lu - 16
	m.G0 = bT
	hk = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = lt
	hl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = hl
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = b + 335
	lv = *(*int32)(unsafe.Add(a, _consts[74]))
	if lv != 2 {
		goto cS
	}
	Fn4273(m, hl)
	a = m.M
	lw = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = hk
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if lx == lw {
		goto ao
	}
	Fn8563(m)
	a = m.M
ao:
	m.G0 = bT + 16
cR:
	ly = *(*int32)(unsafe.Add(a, _consts[75]))
	if lr == ly {
		goto cP
	}
	hm = 0
	lz = m.G0
	hn = 48
	O = lz - hn
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = dl
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(hm)
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(hm)
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+47)) = uint8(lA)
	Fn11411(m, O+36, O+47)
	a = m.M
	mF = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = mI
	m.G0 = O + hn
	mJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mM
cT:
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(lB)
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+230)) = uint8(lC)
	lD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+276))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+280))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	be = z
	bV = lD
	bW = lE
	b4 = mN
	bX = lF
	bY = lG
	bZ = lH
	b0 = lI
	goto bP
x:
	li = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if li != 20225472 {
		goto cU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if g5 != -1 {
		he = g5
		goto ap
	}
cU:
	g6 = Fn2165(m, aL)
	a = m.M
	if g6 != -1 {
		he = g6
		goto ap
	}
	bS = Fn4125(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	g7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if lj == g7 {
		goto cV
	}
	Fn4105(m, bS)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	cq = -1
	goto W
ap:
	ln = Fn1781(m, e, aL, he, bd+12)
	a = m.M
	if ln != -3 {
		goto cW
	}
	dj = 0
	dk = -1
B:
	*(*int32)(unsafe.Add(a, uint32(ed))) = dj
	cq = dk
	goto W
cV:
	g8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if g8 != 20193232 {
		goto cX
	}
	ha = 17036955
	hb = g7
cY:
	*(*int32)(unsafe.Add(a, uint32(bd))) = aL
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bS
	lm = Fn4103(m, hb, ha, bd)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hd
	if hd != 0 {
		goto A
	}
	Fn2144(m, bS)
	a = m.M
	goto A
cX:
	lk = Fn2627(m, g8, 20193232)
	a = m.M
	if lk != 0 {
		goto cZ
	}
	g9 = 17036996
c0:
	ll = *(*int32)(unsafe.Add(a, _consts[2]))
	ha = g9
	hb = ll
	goto cY
cZ:
	g9 = 17036955
	goto c0
cW:
	cp = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if cp == 0 {
		hf = 0
		dj = hf
		dk = hf
		goto B
	}
	hg = 1
	hh = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hh {
		dj = cp
		dk = hg
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hh + 1
	dj = cp
	dk = hg
	goto B
bN:
	hi = lo
	goto bO
cQ:
	bU = b + 256
	dm = Fn12722(m, 8)
	a = m.M
	if dm != 0 {
		goto c1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn11406(m, bT+4)
	a = m.M
	goto ao
c1:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dm))) = 19765396
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(bU)+28)) = uint8(ho)
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(ho)
	goto cT
bQ:
	if be != 0 {
		cr = be
		goto aq
	}
	hx = 20198636
	hy = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < hy {
		cr = hx
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = hy + 1
	cr = hx
aq:
	mO = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mO
	lR = *(*int32)(unsafe.Add(a, uint32(t)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+31)) = lR
	do = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ef = int32(uint32(do) >> 8)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+44))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	er = *(*int64)(unsafe.Add(a, uint32(b)+128))
	hz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hz {
		f = H
		bf = x
		p = b
		aS = K
		aM = I
		aT = y
		aN = e
		g = J
		bg = r
		bh = c
		bi = s
		bj = t
		bk = u
		bl = v
		bm = h
		bn = l
		bo = n
		bp = o
		bq = w
		br = i
		bs = j
		aO = el
		aU = ei
		a0 = eq
		aV = ej
		aW = eh
		aX = do
		aY = eg
		aP = ef
		aQ = ek
		bt = be
		bu = bV
		bv = bW
		bA = b4
		bw = bX
		bx = bY
		by = bZ
		bz = b0
		aZ = cr
		a1 = er
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hA
	if hA != 0 {
		f = H
		bf = x
		p = b
		aS = K
		aM = I
		aT = y
		aN = e
		g = J
		bg = r
		bh = c
		bi = s
		bj = t
		bk = u
		bl = v
		bm = h
		bn = l
		bo = n
		bp = o
		bq = w
		br = i
		bs = j
		aO = el
		aU = ei
		a0 = eq
		aV = ej
		aW = eh
		aX = do
		aY = eg
		aP = ef
		aQ = ek
		bt = be
		bu = bV
		bv = bW
		bA = b4
		bw = bX
		bx = bY
		by = bZ
		bz = b0
		aZ = cr
		a1 = er
		goto b
	}
	hD = H
	hE = x
	hF = b
	hG = K
	hH = I
	hI = y
	hJ = e
	hK = J
	hL = r
	hM = c
	hN = s
	hO = t
	hP = u
	hQ = v
	hR = h
	hS = l
	hT = n
	hU = o
	hV = w
	hW = i
	hX = j
	hY = el
	hZ = ei
	it = eq
	h0 = ej
	h1 = eh
	h2 = k
	h3 = do
	h4 = eg
	h5 = ef
	h6 = ek
	h7 = be
	h8 = bV
	h9 = bW
	iu = b4
	ia = bX
	ib = bY
	ic = bZ
	id = b0
	ie = cr
	iv = er
	goto E
bU:
	dn = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	lO = 0
	lP = *(*int32)(unsafe.Add(a, _consts[62]))
	if lO < lP {
		goto c2
	}
	Fn8601(m, dn)
	a = m.M
	goto e
bT:
	lM = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if lM == 0 {
		goto e
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	Fn12725(m, lN)
	a = m.M
	goto e
c2:
	hu = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hu {
		goto e
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hv
	if hv != 0 {
		goto e
	}
	Fn2144(m, dn)
	a = m.M
	goto e
aA:
	lY = *(*int32)(unsafe.Add(a, uint32(p)+31))
	*(*int32)(unsafe.Add(a, uint32(p)+15)) = lY
	mQ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = mQ
	if aO != -3 {
		goto aE
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aM) < uint32(ip) {
		goto c3
	}
	iq = ip
c4:
	if uint32(aS) < uint32(iq) {
		H = f
		x = bf
		b = p
		ds = aS
		I = aM
		y = aT
		J = g
		r = bg
		c = bh
		s = bi
		t = bj
		u = bk
		v = bl
		h = bm
		l = bn
		n = bo
		o = bp
		w = bq
		i = br
		j = bs
		cG = aP
		dt = aQ
		z = bt
		A = bu
		B = bv
		G = bA
		C = bw
		D = bx
		E = by
		F = bz
		S = aZ
		T = a1
		goto at
	}
	goto aF
aB:
	lU = 0
	lV = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(lU < lV) {
		Fn8601(m, b3)
		a = m.M
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < in {
		goto c
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = io
	if io != 0 {
		goto c
	}
	Fn2144(m, b3)
	a = m.M
	goto c
c3:
	iq = aM
	goto c4
}
func Fn10094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, eE, b, eF, c, bJ, au, bK, z, eG, bL, J, av, aw, bM, eH int32
	var C, ax, bN, eI, eJ, A, ay, K, bO, n, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bP, i, bQ, B, ff, fg, fh int32
	var fi, fj, bR, fk, j, bS, L, bT, fl, d, bU, bV, fm, bW, N, az int32
	var e, bX, fn, fo, fp, fq, fr, fs, ft, bY, O, aA, fu, bZ, b0, fv int32
	var fw, aB, b1, f, g, fx, fy, fz, fA, fB, fC, fD, b2, P, aC, fE int32
	var b3, b4, Q, b5, b6, fF, o, b7, fG, b8, b9, aD, aE, fH, fI, fJ int32
	var fK, fL, ca, aF, fM, fN, cb, cc, cd, fO, D, ce, fP, l, fQ, cf int32
	var cg, R, ch, ci, cj, ck, cl, cm, aG, E, aH, fR, cn, fS, aI, S int32
	var co, cp, fT, p, aJ, cq, cr, fU, cs, ct, aK, aL, fV, fW, fX, fY int32
	var fZ, aM, f0, aN, f1, f2, cu, cv, cw, cx, T, f3, f4, cy, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, cz, U, cA, cB, ge, q, cC, gf, cD int32
	var cE, aO, aP, gg, gh, gi, gj, gk, gl, aQ, V, aR, W, X, gm, r int32
	var aS, cF, cG, gn, cH, cI, aT, aU, gp, gq, gr, gs, gt, cJ, gu, gv int32
	var cK, cL, gw, gx, aV, Y, cM, cN, gy, s, aW, cO, cP, gz, cQ, cR int32
	var aX, aY, gA, gB, gC, gD, gE, aZ, gF, a0, gG, gH, gI, cS, gJ, gK int32
	var cT, a1, cU, a2, F, a3, cV, cW, a4, gL, gM, Z, gN, t, a5, cX int32
	var gO, cY, a6, gP, gQ, gR, gS, gT, a7, cZ, gU, a8, c0, c1, c2, gV int32
	var gW, gX, c3, gY, a9, c4, c5, c6, aa, gZ, g0, c7, g1, g2, ba, c8 int32
	var c9, da, ab, g3, g4, db, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var dc, dd, de, ac, hf, hg, df, hh, hi, hj, dg, dh, di, ad, hk, hl int32
	var dj, hm, hn, ho, dk, dl, ae, dm, dn, do, dp, dq, dr, bb, G, bc int32
	var hp, ds, hq, bd, af, dt, du, hr, u, be, dv, dw, hs, dx, dy, bf int32
	var bg, ht, hu, hv, hw, hx, bh, hy, bi, hz, hA, dz, dA, dB, dC, ag int32
	var hB, hC, dD, hD, hE, hF, hG, hH, hI, hJ, hK, hL, dE, ah, dF, dG int32
	var hM, v, dH, hN, dI, dJ, bj, bk, hO, hP, hQ, hR, hS, hT, bl, ai int32
	var bm, aj, ak, hU, w, bn, dK, dL, hV, dM, dN, bo, bp, hW, hX, hY int32
	var hZ, h0, dO, h1, h2, dP, dQ, h3, h4, bq, al, dR, dS, h5, x, br int32
	var dT, dU, h6, dV, dW, bs, bt, h7, h8, h9, ia, ib, bu, ic, bv, id int32
	var ie, ig, dX, ih, ii, dY, bw, dZ, bx, H, by, d0, d1, bz, ij, ik int32
	var am, il, y, bA, d2, im, d3, bB, in, io, ip, iq, ir, bC, d4, is int32
	var bD, d5, d6, d7, it, iu, iv, d8, iw, bE, d9, ea, eb, an, ix, iy int32
	var ec, iz, iA, bF, ed, ee, ef, ao, iB, iC, eg, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, eh, ei, ej, ap, iN, iO, ek, iP, iQ, iR, iS int32
	var k, el, em, en, aq, iT, iU, eo, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, I, i4, ep, eq, er, es, ar, i5, i6, et, i7, eu, bG, ev, i8 int32
	var ew, ex, ey, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, bH, ez, as, eA, jt, ju, jv, jw, jx int64
	var jy, jz, bI, eB, at, eC, jA, jB, eD, jC int64
	_, _, _ = fM, gG, id
	h = 0
	eE = m.G0
	b = eE - 496
	m.G0 = b
	ew = 32
	ex = base.I64_extend_i32_u(l2)<<(uint(ew)%64) | base.I64_extend_i32_u(l1)
	eF = m.G0
	c = eF - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4311744512
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 42949673210
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 17179869184
	bJ = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+82)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(c)+74)) = 144680345676153346
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bJ)
	au = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 45035996273704961
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 9007199254740993
	bK = 1
	Fn11491(m, c+84, h, bK, 4, 12)
	a = m.M
	ey = int64(uint64(ex) >> (uint(ew) % 64))
	z = base.I32_wrap_i64(ey)
	eG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ey == 0 {
		av = bK
		goto v
	}
	J = Fn12722(m, z)
	a = m.M
	if J == 0 {
		goto N
	}
	if z == 0 {
		av = J
		goto v
	}
	base.MemoryCopy(m, J, base.I32_wrap_i64(ex), z)
	av = J
v:
	aw = eG + bL*12
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bL + 1
	base.MemoryCopy(m, b, c+8, int32(104))
	m.G0 = c + 112
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	if bM != 1 {
		goto O
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if C == 2 {
		A = h
		ay = h
		K = h
		goto w
	}
	if C == 255 {
		A = h
		ay = h
		K = h
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bN + 1
	if bN <= -1 {
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = ax
	ay = eI
	K = eJ
w:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if 2147483637 <= uint32(n) {
		goto Q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	bP = (n + 11) & 2147483644
	i = Fn12723(m, bP)
	a = m.M
	if i == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	bQ = i + 8
	if n == 0 {
		goto S
	}
	base.MemoryCopy(m, bQ, eO, n)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 250
	*(*int64)(unsafe.Add(a, uint32(b)+222)) = 144680345676153089
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eM
	*(*uint8)(unsafe.Add(a, uint32(b)+230)) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(b)+221)) = uint8(e1)
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(e2)
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fb
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(b)+229)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(b)+227)) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(b)+226)) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(e9)
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(eH)
	*(*uint8)(unsafe.Add(a, uint32(b)+245)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	B = 2
	ff = B - eT
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(ff)
	fg = B - eV
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(fg)
	fh = B - eW
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(eX)
	fi = B - eU
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(fi)
	fj = B - eS
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(fj)
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bR)
	fk = eQ << (uint(bR) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(fk)
	Fn11496(m, b+248, b+156, bQ, n)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	L = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if L == B {
		goto T
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bT + -1
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = je
	fl = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fl
	d = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bT != 1 {
		goto g
	}
	if i == -1 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bV + -1
	if bV != 1 {
		goto g
	}
	if uint32(n+11) < 4 {
		goto g
	}
	Fn12725(m, i)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bS
	jf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = jk
	fm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = L
	bW = b + 256
	if L != 1 {
		goto x
	}
	if j != 38 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bU
U:
	cb = 33
	if cb < j {
		goto V
	}
	cc = cb
W:
	switch cc + -33 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
Z:
	if C == 2 {
		goto p
	}
	if C == 255 {
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ep + -1
	if ep != 1 {
		goto p
	}
	Fn11505(m, A, K)
	a = m.M
p:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if er == 0 {
		goto aa
	}
	es = er
	ar = eq
ab:
	i5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if i5 != 0 {
		i6 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
		Fn12726(m, i6)
		a = m.M
	}
	et = es + -1
	if et != 0 {
		es = et
		ar = ar + 12
		goto ab
	}
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i7 != 0 {
		Fn12726(m, eq)
		a = m.M
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if eu == 2 {
		goto q
	}
	if eu == 255 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ev + -1
	if ev != 1 {
		goto q
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11505(m, bG, i8)
	a = m.M
q:
	m.G0 = b + 496
	return
N:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i4 = *(*int32)(unsafe.Add(a, uint32(bW+I)))
	Fn12726(m, i4)
	a = m.M
	goto e
h:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i1
	jC = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(N))) = jC
	if j == -1 {
		goto ac
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if i2 == 0 {
		goto e
	}
	I = 32
	goto f
X:
	if j == -1 {
		goto ad
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iZ == 0 {
		goto e
	}
	I = 32
	goto f
Y:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iY < 1 {
		goto e
	}
	I = 12
	goto f
i:
	el = *(*int32)(unsafe.Add(a, uint32(b)+360))
	em = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if em == 0 {
		goto ae
	}
	en = em
	aq = el
af:
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if iT != 0 {
		iU = *(*int32)(unsafe.Add(a, uint32(aq+4)))
		Fn12726(m, iU)
		a = m.M
	}
	eo = en + -1
	if eo != 0 {
		en = eo
		aq = aq + 12
		goto af
	}
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if iV != 0 {
		Fn12726(m, el)
		a = m.M
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iW == 0 {
		goto h
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn12726(m, iX)
	a = m.M
	goto h
j:
	iS = m.G0
	k = iS - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19766408
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 495
	eD = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eD)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eD)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ei == 0 {
		goto ag
	}
	ej = ei
	ap = eh
ah:
	iN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iN != 0 {
		iO = *(*int32)(unsafe.Add(a, uint32(ap+4)))
		Fn12726(m, iO)
		a = m.M
	}
	ek = ej + -1
	if ek != 0 {
		ej = ek
		ap = ap + 12
		goto ah
	}
ag:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if iP != 0 {
		Fn12726(m, eh)
		a = m.M
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iQ == 0 {
		goto j
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn12726(m, iR)
	a = m.M
	goto j
c:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	ah = b + 456
	dF = 79
	dG = 1
	hM = m.G0
	v = hM - 16
	m.G0 = v
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	hN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dI = 8
	dJ = dH << 1
	if uint32(dF) < uint32(dJ) {
		goto ai
	}
	bj = dF
aj:
	if uint32(bj) < uint32(dI) {
		goto ak
	}
	bk = bj
al:
	Fn12063(m, v+4, dH, hN, bk, dG, dG)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if hO != 1 {
		goto am
	}
	hP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, hP, hQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(hq-bd) {
		bh = bd
		goto y
	}
	af = b + 324
	dt = 19
	du = 1
	hr = m.G0
	u = hr - 16
	m.G0 = u
	be = dt + bd
	if uint32(dt) <= uint32(be) {
		goto an
	}
	dv = 0
	Fn8633(m, dv, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e == G {
		goto a
	}
	bc = 0
ao:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(d+G+bc))))
	if hp == 10 {
		goto c
	}
	ds = bc + 1
	if e-G != ds {
		bc = ds
		goto ao
	}
	goto a
z:
	ae = dk
ap:
	dm = 16843008
	dn = d + ae
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = 168430090
	dq = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	dr = -2139062144
	if (dm-(do^dp)|do)&(dm-(dq^dp)|dq)&dr != dr {
		G = ae
		goto r
	}
	bb = ae + 8
	if uint32(bb) <= uint32(dl) {
		ae = bb
		goto ap
	}
	G = bb
	goto r
l:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+360))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dh == 0 {
		goto aq
	}
	di = dh
	ad = dg
ar:
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hk != 0 {
		hl = *(*int32)(unsafe.Add(a, uint32(ad+4)))
		Fn12726(m, hl)
		a = m.M
	}
	dj = di + -1
	if dj != 0 {
		di = dj
		ad = ad + 12
		goto ar
	}
aq:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hm != 0 {
		Fn12726(m, dg)
		a = m.M
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hn == 0 {
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn12726(m, ho)
	a = m.M
	goto h
m:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dd == 0 {
		goto as
	}
	de = dd
	ac = dc
at:
	hf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hf != 0 {
		hg = *(*int32)(unsafe.Add(a, uint32(ac+4)))
		Fn12726(m, hg)
		a = m.M
	}
	df = de + -1
	if df != 0 {
		de = df
		ac = ac + 12
		goto at
	}
as:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hh != 0 {
		Fn12726(m, dc)
		a = m.M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hi == 0 {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn12726(m, hj)
	a = m.M
	goto j
d:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	U = b + 456
	cA = 79
	cB = 1
	ge = m.G0
	q = ge - 16
	m.G0 = q
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	gf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cD = 8
	cE = cC << 1
	if uint32(cA) < uint32(cE) {
		goto au
	}
	aO = cA
av:
	if uint32(aO) < uint32(cD) {
		goto aw
	}
	aP = aO
ax:
	Fn12063(m, q+4, cC, gf, aP, cB, cB)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gg != 1 {
		goto ay
	}
	gh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, gh, gi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(fS-aI) {
		aM = aI
		goto A
	}
	S = b + 324
	co = 19
	cp = 1
	fT = m.G0
	p = fT - 16
	m.G0 = p
	aJ = co + aI
	if uint32(co) <= uint32(aJ) {
		goto az
	}
	cq = 0
	Fn8633(m, cq, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if g == E {
		goto b
	}
	aH = 0
aA:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f+E+aH))))
	if fR == 10 {
		goto d
	}
	cn = aH + 1
	if g-E != cn {
		aH = cn
		goto aA
	}
	goto b
B:
	R = cf
aB:
	ch = 16843008
	ci = f + R
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = 168430090
	cl = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cm = -2139062144
	if (ch-(cj^ck)|cj)&(ch-(cl^ck)|cl)&cm != cm {
		E = R
		goto s
	}
	aG = R + 8
	if uint32(aG) <= uint32(cg) {
		R = aG
		goto aB
	}
	E = aG
	goto s
aC:
	cf = 0
	cg = g + -8
	goto B
aD:
	dk = 0
	dl = e + -8
	goto z
R:
	Fn11121(m, bP, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fP = m.G0
	l = fP - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19759052
	fQ = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19624008
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cd = 0
	fO = m.G0
	D = fO - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 20089660
	ce = 19630168
	Fn9160(m, cd, D+8, ce, D+12, ce, cd, b, 19766368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS
	goto Z
x:
	N = l0 + 4
	if L&1 != 0 {
		goto aE
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 4294967296
	if j != -1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 296
	bX = b + 344
	Fn11497(m, b+356, b+336)
	a = m.M
	if 7 < uint32(e) {
		goto aG
	}
	if e == 0 {
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fn == 10 {
		goto c
	}
	if e == 1 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fo == 10 {
		goto c
	}
	if e == 2 {
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fp == 10 {
		goto c
	}
	if e == 3 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if fq == 10 {
		goto c
	}
	if e == 4 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fr == 10 {
		goto c
	}
	if e == 5 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if fs == 10 {
		goto c
	}
	if e == 6 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ft != 10 {
		goto a
	}
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	Q = b + 456
	b5 = 18
	b6 = 1
	fF = m.G0
	o = fF - 16
	m.G0 = o
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b8 = 8
	b9 = b7 << 1
	if uint32(b5) < uint32(b9) {
		goto aH
	}
	aD = b5
aI:
	if uint32(aD) < uint32(b8) {
		goto aJ
	}
	aE = aD
aK:
	Fn11492(m, o+4, b7, fG, aE, b6, b6)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fH != 1 {
		goto aL
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, fI, fJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if 17 < uint32(j) {
		aB = az
		goto C
	}
	if int32(1)<<(uint(j)%32)&155648 == 0 {
		aB = az
		goto C
	}
	aB = b + 260
C:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 296
	Fn11497(m, b+356, b+336)
	a = m.M
	b1 = b + 344
	f = *(*int32)(unsafe.Add(a, uint32(b)+336))
	g = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if 7 < uint32(g) {
		goto aM
	}
	if g == 0 {
		goto b
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fx == 10 {
		goto d
	}
	if g == 1 {
		goto b
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fy == 10 {
		goto d
	}
	if g == 2 {
		goto b
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fz == 10 {
		goto d
	}
	if g == 3 {
		goto b
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if fA == 10 {
		goto d
	}
	if g == 4 {
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fB == 10 {
		goto d
	}
	if g == 5 {
		goto b
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if fC == 10 {
		goto d
	}
	if g == 6 {
		goto b
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if fD != 10 {
		goto b
	}
	goto d
aG:
	bY = (d + 3) & -4
	if bY == d {
		goto aD
	}
	O = bY - d
	aA = 0
aN:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(d+aA))))
	if fu == 10 {
		goto c
	}
	bZ = aA + 1
	if O != bZ {
		aA = bZ
		goto aN
	}
	b0 = e + -8
	if uint32(b0) < uint32(O) {
		G = O
		goto r
	}
	dk = O
	dl = b0
	goto z
aM:
	b2 = (f + 3) & -4
	if b2 == f {
		goto aC
	}
	P = b2 - f
	aC = 0
aO:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(f+aC))))
	if fE == 10 {
		goto d
	}
	b3 = aC + 1
	if P != b3 {
		aC = b3
		goto aO
	}
	b4 = g + -8
	if uint32(b4) < uint32(P) {
		E = P
		goto s
	}
	cf = P
	cg = b4
	goto B
aP:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(N))) = jl
	fL = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+464))
	aF = fL + ca
	fM = 0
	jm = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aF))) = jm
	jn = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = jn
	fN = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ca + 18
	goto U
aH:
	aD = b9
	goto aI
aJ:
	aE = b8
	goto aK
aL:
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fK
	m.G0 = o + 16
	goto aP
V:
	cc = j
	goto W
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aN = f0 + aM
	f1 = 0
	jo = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(aN))) = jo
	jp = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = jp
	f2 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(aN)+15)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aM + 19
	cu = b + 456
	Fn11497(m, cu, b+336)
	a = m.M
	Fn11498(m, b+440, cu)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cw == f1 {
		goto aQ
	}
	cx = cw
	T = cv
aR:
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if f3 != 0 {
		f4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
		Fn12726(m, f4)
		a = m.M
	}
	cy = cx + -1
	if cy != 0 {
		cx = cy
		T = T + 12
		goto aR
	}
aQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if f5 != 0 {
		Fn12726(m, cv)
		a = m.M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if f6 != 0 {
		f7 = *(*int32)(unsafe.Add(a, uint32(b)+472))
		Fn12726(m, f7)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+440)
	f8 = Fn8682(m, b+324, 19766384, 16780778, b+456)
	a = m.M
	if f8 != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4892))<<32 | base.I64_extend_i32_u(b1)
	f9 = Fn8682(m, b+324, 19766384, 16779685, b+456)
	a = m.M
	if f9 != 0 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ga == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn12726(m, gb)
	a = m.M
	goto l
aS:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aM = fZ
	goto A
az:
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	fU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cs = 8
	ct = cr << 1
	if uint32(aJ) < uint32(ct) {
		goto aT
	}
	aK = aJ
aU:
	if uint32(aK) < uint32(cs) {
		goto aV
	}
	aL = aK
aW:
	Fn11492(m, p+4, cr, fU, aL, cp, cp)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fV != 1 {
		goto aX
	}
	fW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, fW, fX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aK = ct
	goto aU
aV:
	aL = cs
	goto aW
aX:
	fY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = fY
	m.G0 = p + 16
	goto aS
D:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gc == 0 {
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn12726(m, gd)
	a = m.M
	goto m
aY:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+456))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+464))
	aQ = cz
	V = gk
aZ:
	aR = gl + aQ
	if aR != V {
		cJ = V
		goto E
	}
	W = b + 456
	X = 1
	gm = m.G0
	r = gm - 16
	m.G0 = r
	aS = X + V
	if uint32(X) <= uint32(aS) {
		goto a0
	}
	cF = 0
	Fn8633(m, cF, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aO = cE
	goto av
aw:
	aP = cD
	goto ax
ay:
	gj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = gj
	m.G0 = q + 16
	goto aY
a1:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gw
	jq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jq
	gx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(gx-aV) {
		aZ = aV
		goto F
	}
	Y = b + 324
	cM = 19
	cN = 1
	gy = m.G0
	s = gy - 16
	m.G0 = s
	aW = cM + aV
	if uint32(cM) <= uint32(aW) {
		goto a2
	}
	cO = 0
	Fn8633(m, cO, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+460))
	gv = 126
	*(*uint8)(unsafe.Add(a, uint32(aR+gu))) = uint8(gv)
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aR + cK
	cL = aQ + cK
	if cL != 79 {
		aQ = cL
		V = cJ
		goto aZ
	}
	goto a1
a3:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cJ = gt
	goto E
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	gn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = 8
	cI = cG << 1
	if uint32(aS) < uint32(cI) {
		goto a4
	}
	aT = aS
a5:
	if uint32(aT) < uint32(cH) {
		goto a6
	}
	aU = aT
a7:
	Fn12063(m, r+4, cG, gn, aU, X, X)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if gp != 1 {
		goto a8
	}
	gq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, gq, gr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aT = cI
	goto a5
a6:
	aU = cH
	goto a7
a8:
	gs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = gs
	m.G0 = r + 16
	goto a3
F:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a0 = gF + aZ
	gG = 0
	jr = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(a0))) = jr
	js = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = js
	gH = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(a0)+15)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aZ + 19
	bH = base.I64_extend_i32_u(int32(4631)) << 32
	ez = bH | base.I64_extend_i32_u(b+392)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ez
	gI = Fn8682(m, b+324, 19766384, 17063703, b+456)
	a = m.M
	if gI != 0 {
		goto t
	}
	cS = b + 404
	Fn11498(m, cS, b+356)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH | base.I64_extend_i32_u(cS)
	gJ = Fn8682(m, b+324, 19766384, 16780778, b+456)
	a = m.M
	if gJ != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ez
	gK = Fn8682(m, b+324, 19766384, 17063703, b+456)
	a = m.M
	if gK != 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cT == 0 {
		goto G
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	cU = *(*int32)(unsafe.Add(a, uint32(b)+372))
	as = base.I64_extend_i32_u(int32(4630)) << 32
	eA = base.I64_extend_i32_u(b + 440)
	a2 = a1
	F = cU + 16
	a3 = cU + 20
	cV = cT * 24
	cW = 4
	a4 = a1
a9:
	gL = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = gL + -1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as | eA
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as | base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as | base.I64_extend_i32_u(F+-8)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as | base.I64_extend_i32_u(F+-12)
	Fn8591(m, b+428, 17041753, b+456)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if a2 != gM {
		a7 = cW
		goto H
	}
	Z = b + 416
	gN = m.G0
	t = gN - 16
	m.G0 = t
	a5 = 4
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	gO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cY = cX << 1
	if uint32(a5) < uint32(cY) {
		goto ba
	}
	a6 = a5
bb:
	Fn12063(m, t+a5, cX, gO, a6, 4, 12)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if gP != 1 {
		goto bc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, gQ, gR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aZ = gE
	goto F
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	gz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cQ = 8
	cR = cP << 1
	if uint32(aW) < uint32(cR) {
		goto be
	}
	aX = aW
bf:
	if uint32(aX) < uint32(cQ) {
		goto bg
	}
	aY = aX
bh:
	Fn11492(m, s+4, cP, gz, aY, cN, cN)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if gA != 1 {
		goto bi
	}
	gB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, gB, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aX = cR
	goto bf
bg:
	aY = cQ
	goto bh
bi:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gD
	m.G0 = s + 16
	goto bd
bj:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if hb != 0 {
		hc = *(*int32)(unsafe.Add(a, uint32(b)+408))
		Fn12726(m, hc)
		a = m.M
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hd == 0 {
		goto l
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn12726(m, he)
	a = m.M
	goto l
t:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if g9 == 0 {
		goto m
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn12726(m, ha)
	a = m.M
	goto m
n:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if g7 == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Fn12726(m, g8)
	a = m.M
	goto t
G:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4892))<<32 | base.I64_extend_i32_u(b1)
	g6 = Fn8682(m, b+324, 19766384, 16779685, b+456)
	a = m.M
	if g6 == 0 {
		goto bj
	}
	goto n
bk:
	c2 = b + 456
	gV = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn11501(m, c2, gV, a8)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gW
	ju = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH | eA
	gX = Fn11502(m, b+324, 19766384, c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gX == 0 {
		goto bl
	}
	if c3 != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(b)+444))
		Fn12726(m, gY)
		a = m.M
	}
	a9 = b + 416
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c5 == 0 {
		goto bm
	}
	c6 = c5
	aa = c4
bn:
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gZ == 0 {
		goto bo
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	Fn12725(m, g0)
	a = m.M
bo:
	c7 = c6 + -1
	if c7 != 0 {
		c6 = c7
		aa = aa + 12
		goto bn
	}
bm:
	g1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if g1 == 0 {
		goto bp
	}
	Fn12725(m, c4)
	a = m.M
bp:
	goto n
H:
	cZ = a7 + a4
	gU = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = gU
	jt = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = jt
	a8 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a8
	c0 = 24
	c1 = cV + -24
	if c1 != 0 {
		a2 = a8
		F = F + c0
		a3 = a3 + c0
		cV = c1
		cW = a7
		a4 = a4 + 12
		goto a9
	}
	goto bk
bq:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+420))
	a7 = gT
	goto H
ba:
	a6 = cY
	goto bb
bc:
	gS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gS
	m.G0 = t + 16
	goto bq
bl:
	if c3 != 0 {
		g2 = *(*int32)(unsafe.Add(a, uint32(b)+444))
		Fn12726(m, g2)
		a = m.M
	}
	ba = b + 416
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if c9 == 0 {
		goto br
	}
	da = c9
	ab = c8
bs:
	g3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if g3 == 0 {
		goto bt
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	Fn12725(m, g4)
	a = m.M
bt:
	db = da + -1
	if db != 0 {
		da = db
		ab = ab + 12
		goto bs
	}
br:
	g5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if g5 == 0 {
		goto bu
	}
	Fn12725(m, c8)
	a = m.M
bu:
	goto G
y:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bi = hy + bh
	hz = 0
	jv = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(bi))) = jv
	jw = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = jw
	hA = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(bi)+15)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bh + 19
	dz = b + 456
	Fn11497(m, dz, b+336)
	a = m.M
	Fn11498(m, b+440, dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if dB == hz {
		goto bv
	}
	dC = dB
	ag = dA
bw:
	hB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if hB != 0 {
		hC = *(*int32)(unsafe.Add(a, uint32(ag+4)))
		Fn12726(m, hC)
		a = m.M
	}
	dD = dC + -1
	if dD != 0 {
		dC = dD
		ag = ag + 12
		goto bw
	}
bv:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if hD != 0 {
		Fn12726(m, dA)
		a = m.M
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if hE != 0 {
		hF = *(*int32)(unsafe.Add(a, uint32(b)+472))
		Fn12726(m, hF)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+440)
	hG = Fn8682(m, b+324, 19766384, 16780778, b+456)
	a = m.M
	if hG != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4893))<<32 | base.I64_extend_i32_u(bX)
	hH = Fn8682(m, b+324, 19766384, 16779685, b+456)
	a = m.M
	if hH != 0 {
		goto I
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if hI == 0 {
		goto i
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn12726(m, hJ)
	a = m.M
	goto i
bx:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bh = hx
	goto y
an:
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	hs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dx = 8
	dy = dw << 1
	if uint32(be) < uint32(dy) {
		goto by
	}
	bf = be
bz:
	if uint32(bf) < uint32(dx) {
		goto bA
	}
	bg = bf
bB:
	Fn11492(m, u+4, dw, hs, bg, du, du)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ht != 1 {
		goto bC
	}
	hu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, hu, hv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bf = dy
	goto bz
bA:
	bg = dx
	goto bB
bC:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = bg
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = hw
	m.G0 = u + 16
	goto bx
I:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if hK == 0 {
		goto k
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn12726(m, hL)
	a = m.M
	goto k
bD:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+456))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bl = dE
	ai = hS
bE:
	bm = hT + bl
	if bm != ai {
		dO = ai
		goto J
	}
	aj = b + 456
	ak = 1
	hU = m.G0
	w = hU - 16
	m.G0 = w
	bn = ak + ai
	if uint32(ak) <= uint32(bn) {
		goto bF
	}
	dK = 0
	Fn8633(m, dK, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bj = dJ
	goto aj
ak:
	bk = dI
	goto al
am:
	hR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = hR
	m.G0 = v + 16
	goto bD
bG:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = h3
	jx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jx
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(h4-bq) {
		bu = bq
		goto K
	}
	al = b + 324
	dR = 19
	dS = 1
	h5 = m.G0
	x = h5 - 16
	m.G0 = x
	br = dR + bq
	if uint32(dR) <= uint32(br) {
		goto bH
	}
	dT = 0
	Fn8633(m, dT, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	h2 = 126
	*(*uint8)(unsafe.Add(a, uint32(bm+h1))) = uint8(h2)
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bm + dP
	dQ = bl + dP
	if dQ != 79 {
		bl = dQ
		ai = dO
		goto bE
	}
	goto bG
bI:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dO = h0
	goto J
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	hV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dM = 8
	dN = dL << 1
	if uint32(bn) < uint32(dN) {
		goto bJ
	}
	bo = bn
bK:
	if uint32(bo) < uint32(dM) {
		goto bL
	}
	bp = bo
bM:
	Fn12063(m, w+4, dL, hV, bp, ak, ak)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hW != 1 {
		goto bN
	}
	hX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, hX, hY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	bo = dN
	goto bK
bL:
	bp = dM
	goto bM
bN:
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = hZ
	m.G0 = w + 16
	goto bI
K:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bv = ic + bu
	id = 0
	jy = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(bv))) = jy
	jz = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = jz
	ie = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(bv)+15)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bu + 19
	bI = base.I64_extend_i32_u(int32(4631)) << 32
	eB = bI | base.I64_extend_i32_u(b+392)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	ig = Fn8682(m, b+324, 19766384, 17063703, b+456)
	a = m.M
	if ig != 0 {
		goto u
	}
	dX = b + 404
	Fn11498(m, dX, b+356)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI | base.I64_extend_i32_u(dX)
	ih = Fn8682(m, b+324, 19766384, 16780778, b+456)
	a = m.M
	if ih != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	ii = Fn8682(m, b+324, 19766384, 17063703, b+456)
	a = m.M
	if ii != 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if dY == 0 {
		goto L
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	at = base.I64_extend_i32_u(int32(4630)) << 32
	eC = base.I64_extend_i32_u(b + 440)
	bx = bw
	H = dZ + 16
	by = dZ + 20
	d0 = dY * 24
	d1 = 4
	bz = bw
bO:
	ij = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ij + -1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at | eC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at | base.I64_extend_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at | base.I64_extend_i32_u(H+-8)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at | base.I64_extend_i32_u(H+-12)
	Fn8591(m, b+428, 17041753, b+456)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bx != ik {
		bC = d1
		goto M
	}
	am = b + 416
	il = m.G0
	y = il - 16
	m.G0 = y
	bA = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	im = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d3 = d2 << 1
	if uint32(bA) < uint32(d3) {
		goto bP
	}
	bB = bA
bQ:
	Fn12063(m, y+bA, d2, im, bB, 4, 12)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if in != 1 {
		goto bR
	}
	io = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, io, ip)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bu = ib
	goto K
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	h6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dV = 8
	dW = dU << 1
	if uint32(br) < uint32(dW) {
		goto bT
	}
	bs = br
bU:
	if uint32(bs) < uint32(dV) {
		goto bV
	}
	bt = bs
bW:
	Fn11492(m, x+4, dU, h6, bt, dS, dS)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if h7 != 1 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, h8, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	bs = dW
	goto bU
bV:
	bt = dV
	goto bW
bX:
	ia = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ia
	m.G0 = x + 16
	goto bS
bY:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if iJ != 0 {
		iK = *(*int32)(unsafe.Add(a, uint32(b)+408))
		Fn12726(m, iK)
		a = m.M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iL == 0 {
		goto i
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn12726(m, iM)
	a = m.M
	goto i
u:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iH == 0 {
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn12726(m, iI)
	a = m.M
	goto k
o:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if iF == 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Fn12726(m, iG)
	a = m.M
	goto u
L:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4893))<<32 | base.I64_extend_i32_u(bX)
	iE = Fn8682(m, b+324, 19766384, 16779685, b+456)
	a = m.M
	if iE == 0 {
		goto bY
	}
	goto o
bZ:
	d7 = b + 456
	it = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn11501(m, d7, it, bD)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = iu
	jB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI | eC
	iv = Fn11502(m, b+324, 19766384, d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if iv == 0 {
		goto b0
	}
	if d8 != 0 {
		iw = *(*int32)(unsafe.Add(a, uint32(b)+444))
		Fn12726(m, iw)
		a = m.M
	}
	bE = b + 416
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if ea == 0 {
		goto b1
	}
	eb = ea
	an = d9
b2:
	ix = *(*int32)(unsafe.Add(a, uint32(an)))
	if ix == 0 {
		goto b3
	}
	iy = *(*int32)(unsafe.Add(a, uint32(an+4)))
	Fn12725(m, iy)
	a = m.M
b3:
	ec = eb + -1
	if ec != 0 {
		eb = ec
		an = an + 12
		goto b2
	}
b1:
	iz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if iz == 0 {
		goto b4
	}
	Fn12725(m, d9)
	a = m.M
b4:
	goto o
M:
	d4 = bC + bz
	is = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = is
	jA = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(d4))) = jA
	bD = bx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bD
	d5 = 24
	d6 = d0 + -24
	if d6 != 0 {
		bx = bD
		H = H + d5
		by = by + d5
		d0 = d6
		d1 = bC
		bz = bz + 12
		goto bO
	}
	goto bZ
b5:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bC = ir
	goto M
bP:
	bB = d3
	goto bQ
bR:
	iq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = bB
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = iq
	m.G0 = y + 16
	goto b5
b0:
	if d8 != 0 {
		iA = *(*int32)(unsafe.Add(a, uint32(b)+444))
		Fn12726(m, iA)
		a = m.M
	}
	bF = b + 416
	ed = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ee == 0 {
		goto b6
	}
	ef = ee
	ao = ed
b7:
	iB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if iB == 0 {
		goto b8
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	Fn12725(m, iC)
	a = m.M
b8:
	eg = ef + -1
	if eg != 0 {
		ef = eg
		ao = ao + 12
		goto b7
	}
b6:
	iD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if iD == 0 {
		goto b9
	}
	Fn12725(m, ed)
	a = m.M
b9:
	goto L
ad:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if i0 == 0 {
		goto e
	}
	I = 8
	goto f
ac:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if i3 == 0 {
		goto e
	}
	I = 8
	goto f
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ek, b, bN, el, em, bO, t, ba, en, bb, aM, eo, O, an, ep, bP int32
	var bc, eq, bQ, er, Z, P, u, v, bd, ao, es, bR, be, et, bS, eu int32
	var aa, Q, bT, aN, R, f, bU, bf, bV, w, bW, ap, ev, bX, bg, bY int32
	var ew, bZ, ex, aq, C, b0, ab, ac, aO, b1, l, ad, p, ey, ez, x int32
	var eA, eB, ar, eC, eD, b2, eE, ae, b3, aP, b4, b5, b6, b7, eF, b8 int32
	var b9, ca, eG, bh, bi, cb, cc, eH, d, as, eI, cd, bj, eJ, ce, eK int32
	var S, af, cf, y, bk, at, eL, cg, bl, eM, ch, eN, T, ag, ci, ah int32
	var q, c, eO, au, cj, ck, bm, bn, av, eP, eQ, eR, eS, eT, cl, eU int32
	var eV, eW, eX, cm, ai, r, eY, eZ, cn, aw, ax, z, e, co, A, ay int32
	var az, e0, cp, bo, cq, e1, cr, e2, aA, D, cs, aB, aC, aQ, bp, e3 int32
	var e4, e5, e6, e7, ct, e8, e9, fa, fb, cu, aj, s, fc, fd, fe, aR int32
	var ff, U, bq, cv, fg, cw, br, fh, fi, fj, fk, fl, bs, cx, cy, aD int32
	var aE, aS, g, E, fm, cz, cA, cB, fn, cC, F, cD, cE, fo, cF, cG int32
	var fp, cH, aT, aF, h, aU, bt, cI, G, H, cJ, aV, cK, bu, cL, fq int32
	var cM, fr, cN, cO, cP, fs, cQ, I, cR, cS, ft, cT, cU, fu, cV, aW int32
	var aG, i, aX, bv, cW, n, V, bw, fv, fw, fx, fy, fz, fA, cX, fB int32
	var fC, fD, fE, cY, W, cZ, c0, c1, fF, c2, fG, c3, fH, bx, by, fI int32
	var c4, c5, c6, fJ, c7, J, c8, c9, fK, da, db, fL, dc, aY, aH, j int32
	var aZ, bz, dd, bA, de, df, dg, a0, fM, fN, dh, fO, fP, fQ, fR, aI int32
	var fS, fT, di, fU, fV, fW, fX, bB, fY, fZ, f0, f1, aJ, dj, dk, dl int32
	var f2, f3, ak, bC, f4, f5, f6, f7, dm, f8, f9, ga, dn, gb, gc, gd int32
	var ge, gf, gg, do, al, gh, gi, dp, gj, gk, dq, bD, gl, X, a1, bE int32
	var o, gm, aK, gn, gp, dr, gq, a2, ds, gr, K, gs, gt, dt, gu, gv int32
	var du, dv, dw, a3, dx, gw, gx, dy, k, gy, aL, gz, gA, dz, gB, a4 int32
	var gC, bF, dA, dB, L, gD, gE, dC, gF, gG, dD, dE, dF, a5, dG, gH int32
	var gI, dH, N, gJ, gK, dI, gL, gM, dJ, dK, dL, a6, dM, gN, gO, dN int32
	var gP, gQ, dO, gR, am, a7, dP, dQ, gS, Y, dR, gT, dS, dT, bG, bH int32
	var gU, gV, gW, gX, gY, dU, a8, gZ, g0, B, bI, g1, a9, dV, dW, dX int32
	var dY, dZ, d0, bJ, bK, bL, bM int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, d1, hb, hc, hd, he, hf, d2 int64
	var d3, d4, d5, d6, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, eh, ei, ej int64
	_, _, _ = eo, eA, gZ
	ek = m.G0
	b = ek - 608
	m.G0 = b
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	if em != 1 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l3) <= uint32(bO) {
		goto z
	}
	t = Fn12723(m, 72)
	a = m.M
	if t == 0 {
		goto af
	}
	ba = Fn12723(m, l3)
	a = m.M
	if ba != 0 {
		goto ag
	}
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 608
	return
k:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eh
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	goto a
A:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h5
	bJ = dX
	bK = dY
	bL = dZ
	bM = d0
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = -1
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = dV
	dW = 1
	dX = a9
	dY = dW
	dZ = dV
	d0 = dW
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = 4294967296
	a7 = b + 596
	dP = 27
	dQ = 1
	gS = m.G0
	Y = gS - 16
	m.G0 = Y
	dR = *(*int32)(unsafe.Add(a, uint32(a7)))
	gT = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dS = 8
	dT = dR << 1
	if uint32(dP) < uint32(dT) {
		goto ah
	}
	bG = dP
ai:
	if uint32(bG) < uint32(dS) {
		goto aj
	}
	bH = bG
ak:
	Fn8635(m, Y+4, dR, gT, bH, dQ, dQ)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if gU != 1 {
		goto al
	}
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, gV, gW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if 128 <= uint32(R) {
		goto am
	}
	bf = 1
D:
	bV = bf + f
	if uint32(R&2097119+-65) < 26 {
		goto l
	}
	if uint32(R+-48) < 10 {
		goto l
	}
	switch R + -43 {
	case 0, 2, 3:
		goto l
	default:
		goto c
	case 15:
		l = aN
		ad = bV
		goto E
	}
an:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if l3 == 0 {
		goto ap
	}
	base.MemoryCopy(m, ba, l2, l3)
ap:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	bT = 1
	bJ = t
	bK = bT
	bL = 0
	bM = bT
	goto k
z:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	if bN == 2 {
		goto aq
	}
	bb = bN
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(bb)
	if l3 != 0 {
		goto as
	}
	aM = Fn12723(m, 14)
	a = m.M
	if aM == 0 {
		goto ao
	}
	eo = 0
	g2 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(aM)+6)) = g2
	g3 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = g3
	O = Fn12723(m, 72)
	a = m.M
	if O == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 62277025889
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(O))) = 2147483653
	a9 = O
	goto B
aq:
	bb = el
	goto ar
as:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if -1 < an {
		goto at
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	bP = ep & 63
	bc = an & 31
	if 4294967264 <= uint32(an) {
		goto au
	}
	Z = l2 + 2
	P = bc<<6 | bP
m:
	u = l2 + l3
	if 13 < uint32(P) {
		goto av
	}
	if int32(1)<<(uint(P)%32)&9728 != 0 {
		goto aw
	}
av:
	if 32 < uint32(P) {
		aN = Z
		R = P
		f = 0
		goto C
	}
aw:
	if Z == u {
		goto c
	}
	v = Z
	bd = 1
ax:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if ao <= -1 {
		goto ay
	}
	aa = v + 1
	Q = ao & 255
n:
	if 13 < uint32(Q) {
		goto az
	}
	if int32(1)<<(uint(Q)%32)&9728 != 0 {
		goto aA
	}
az:
	if 32 < uint32(Q) {
		aN = aa
		R = Q
		f = bd
		goto C
	}
aA:
	if aa != u {
		v = aa
		bd = bd + 1
		goto ax
	}
	goto c
at:
	Z = l2 + 1
	P = an & 255
	goto m
au:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	bQ = bP<<6 | eq&63
	if !(4294967280 <= uint32(an)) {
		Z = l2 + 3
		P = bQ | bc<<12
		goto m
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	Z = l2 + 4
	P = bQ<<6 | er&63 | bc<<18&1835008
	goto m
ay:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bR = es & 63
	be = ao & 31
	if !(4294967263 < uint32(ao)) {
		aa = v + 2
		Q = be<<6 | bR
		goto n
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bS = bR<<6 | et&63
	if !(4294967280 <= uint32(ao)) {
		aa = v + 3
		Q = bS | be<<12
		goto n
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	aa = v + 4
	Q = bS<<6 | eu&63 | be<<18&1835008
	goto n
am:
	if !(2048 <= uint32(R)) {
		bf = 2
		goto D
	}
	if uint32(R) < 65536 {
		goto aB
	}
	bU = 4
aC:
	bf = bU
	goto D
aB:
	bU = 3
	goto aC
E:
	p = ad + -1
	if uint32(p) <= uint32(f) {
		goto c
	}
	if uint32(l3) < uint32(p) {
		goto o
	}
	if f == l3 {
		goto F
	}
	if f == 0 {
		goto aD
	}
	ey = int32(*(*int8)(unsafe.Add(a, uint32(l2+f))))
	if ey <= -65 {
		goto o
	}
aD:
	if p == l3 {
		goto F
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(l2+p))))
	if ez <= -65 {
		goto o
	}
F:
	x = p - f
	if x <= -1 {
		goto aE
	}
	eA = base.B2i32(p == f)
	if p == f {
		d = 1
		goto G
	}
	eB = m.G0
	ar = eB - 16
	m.G0 = ar
	if 1 <= uint32(x) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	eC = Fn12730(m, ar+12, 4, x)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if eC != 0 {
		goto aG
	}
	b2 = eD
aH:
	ae = b2
aI:
	m.G0 = ar + 16
	if ae == 0 {
		goto aJ
	}
	b3 = l2 + f
	if ad+-2 == f {
		bi = 0
		goto aK
	}
	aP = 0
aL:
	b4 = ae + aP
	b5 = b3 + aP
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if uint32((b6+-65)&255) < 26 {
		goto aM
	}
	b7 = 0
aN:
	eF = b7 | b6
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(eF)
	b8 = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+b8))))
	if uint32((b9+-65)&255) < 26 {
		goto aO
	}
	ca = 0
aP:
	eG = ca | b9
	*(*uint8)(unsafe.Add(a, uint32(b4+b8))) = uint8(eG)
	bh = aP + 2
	if x&2147483646 != bh {
		aP = bh
		goto aL
	}
	if x&1 == 0 {
		d = ae
		goto G
	}
	bi = bh
aK:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b3+bi))))
	if uint32((cb+-65)&255) < 26 {
		goto aQ
	}
	cc = 0
aR:
	eH = cc | cb
	*(*uint8)(unsafe.Add(a, uint32(ae+bi))) = uint8(eH)
	d = ae
G:
	if l != u {
		goto aS
	}
	ah = l
	q = -1
	c = ad
h:
	if c == 0 {
		goto H
	}
	if uint32(c) < uint32(l3) {
		goto aT
	}
	if c != l3 {
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l2
	au = Fn12723(m, 24)
	a = m.M
	if au != 0 {
		goto aU
	}
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if aN == u {
		goto c
	}
	w = aN
	bW = bV
aV:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -1 < ap {
		goto aW
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bX = ev & 63
	bg = ap & 31
	if 4294967263 < uint32(ap) {
		goto aX
	}
	aq = w + 2
	C = bg<<6 | bX
J:
	if 128 <= uint32(C) {
		goto aY
	}
	ab = aq
	ac = C
	aO = 1
p:
	b1 = aO + bW
	if uint32(ac&2097119+-65) < 26 {
		goto q
	}
	if uint32(ac+-48) < 10 {
		goto q
	}
	switch ac + -43 {
	case 0, 2, 3:
		goto q
	default:
		goto c
	case 15:
		l = ab
		ad = b1
		goto E
	}
aX:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bZ = bX<<6 | ew&63
	if 4294967280 <= uint32(ap) {
		goto aZ
	}
	aq = w + 3
	C = bZ | bg<<12
	goto J
aW:
	bY = 1
	ab = w + bY
	ac = ap & 255
	aO = bY
	goto p
aZ:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	aq = w + 4
	C = bZ<<6 | ex&63 | bg<<18&1835008
	goto J
aY:
	if !(2048 <= uint32(C)) {
		ab = aq
		ac = C
		aO = 2
		goto p
	}
	if uint32(C) < 65536 {
		goto a0
	}
	b0 = 4
a1:
	ab = aq
	ac = C
	aO = b0
	goto p
a0:
	b0 = 3
	goto a1
q:
	if ab != u {
		w = ab
		bW = b1
		goto aV
	}
	goto c
aJ:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11158(m, l2, l3, f, p, 19578240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eE = Fn12722(m, x)
	a = m.M
	ae = eE
	goto aI
aG:
	b2 = 0
	goto aH
aM:
	b7 = 32
	goto aN
aO:
	ca = 32
	goto aP
aQ:
	cc = 32
	goto aR
aS:
	as = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -1 < as {
		goto a2
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cd = eI & 63
	bj = as & 31
	if 4294967264 <= uint32(as) {
		goto a3
	}
	S = l + 2
	af = bj<<6 | cd
r:
	if af == 92 {
		goto a4
	}
	if af != 47 {
		ah = S
		q = af
		c = ad
		goto h
	}
a4:
	cf = ad + 1
	if S != u {
		goto a5
	}
	ah = S
	q = -1
	c = cf
	goto h
a2:
	S = l + 1
	af = as & 255
	goto r
a3:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	ce = cd<<6 | eJ&63
	if !(4294967280 <= uint32(as)) {
		S = l + 3
		af = ce | bj<<12
		goto r
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = l + 4
	af = ce<<6 | eK&63 | bj<<18&1835008
	goto r
a5:
	y = S
	bk = cf
a6:
	at = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if at <= -1 {
		goto a7
	}
	T = y + 1
	ag = at & 255
s:
	if ag == 47 {
		goto a8
	}
	if ag != 92 {
		ah = T
		q = ag
		c = bk
		goto h
	}
a8:
	ci = bk + 1
	if T != u {
		y = T
		bk = ci
		goto a6
	}
	ah = T
	q = -1
	c = ci
	goto h
a7:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	cg = eL & 63
	bl = at & 31
	if !(4294967263 < uint32(at)) {
		T = y + 2
		ag = bl<<6 | cg
		goto s
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ch = cg<<6 | eM&63
	if !(4294967280 <= uint32(at)) {
		T = y + 3
		ag = ch | bl<<12
		goto s
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	T = y + 4
	ag = ch<<6 | eN&63 | bl<<18&1835008
	goto s
I:
	Fn11158(m, l2, l3, 0, c, 19578256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < eO {
		goto H
	}
	goto I
aU:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 3
	if q == -1 {
		g = c
		E = cj
		goto d
	}
	if 128 <= uint32(q) {
		goto a9
	}
	bm = 1
K:
	bn = bm + c
	av = 0
	switch q + -35 {
	case 0, 12, 28:
		g = c
		E = av
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aw = c
		ax = av
		goto i
	case 9:
		goto ba
	default:
	}
	if q != 92 {
		aw = c
		ax = av
		goto i
	}
	switch x + -2 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	default:
		cm = 0
	}
bf:
	ai = cm
e:
	if ai == 0 {
		aw = c
		ax = av
		goto i
	}
	g = c
	E = av
d:
	if g == 0 {
		goto L
	}
	if uint32(g) < uint32(l3) {
		goto bg
	}
	if l3 != g {
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l3 - g
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l2 + g
	d1 = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1 | base.I64_extend_i32_u(b+376)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1 | base.I64_extend_i32_u(b+220)
	Fn8591(m, b+240, 16777217, b+8)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn10735(m, b+520, aV, cK, l2, l3, bb&1)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if bu != 2 {
		goto bh
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
bi:
	if cJ != 0 {
		Fn12726(m, aV)
		a = m.M
	}
bj:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fW != 0 {
		fX = *(*int32)(unsafe.Add(a, uint32(b)+232))
		Fn12726(m, fX)
		a = m.M
	}
	if p == f {
		goto N
	}
bk:
	Fn12726(m, d)
	a = m.M
N:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bB != 2 {
		goto bl
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+436))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dX = fZ
	dY = fY
	dZ = f1
	d0 = f0
	goto A
b:
	Fn11158(m, l2, l3, H, G, 19578272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cz = 4
	cA = b + 8 | cz
	cB = 0
	fn = m.G0
	cC = 16
	F = fn - cC
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cB
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 4294967296
	cD = 10
	cE = 1
	Fn8631(m, F+cz, cB, cD, cE, cE)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(F)+4))
	*(*int64)(unsafe.Add(a, uint32(cA))) = g4
	fo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = fo + cF
	g5 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(cG))) = g5
	fp = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(cG)+8)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cF + cD
	m.G0 = F + cC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483551
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cH
	aT = b + 424
	aF = b + 8
	h = Fn12722(m, 72)
	a = m.M
	if h == cH {
		goto bm
	}
	if l3 == 0 {
		bt = 1
		goto P
	}
	aU = Fn12722(m, l3)
	a = m.M
	if aU == 0 {
		goto bn
	}
	if l3 == 0 {
		bt = aU
		goto P
	}
	base.MemoryCopy(m, aU, l2, l3)
	bt = aU
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cI
	g6 = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(aF)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ha
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	goto bj
a9:
	if !(2048 <= uint32(q)) {
		bm = 2
		goto K
	}
	if uint32(q) < 65536 {
		goto bo
	}
	ck = 4
bp:
	bm = ck
	goto K
bo:
	ck = 3
	goto bp
i:
	if ah == u {
		g = aw
		E = ax
		goto d
	}
	z = ah
	e = aw
	co = bn
	A = ax
	ay = au
bq:
	az = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -1 < az {
		goto br
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	cp = e0 & 63
	bo = az & 31
	if 4294967263 < uint32(az) {
		goto bs
	}
	aA = z + 2
	D = bo<<6 | cp
Q:
	if 128 <= uint32(D) {
		goto bt
	}
	aB = aA
	aC = D
	aQ = 1
t:
	bp = aQ + co
	switch aC + -35 {
	case 0, 12, 28:
		g = e
		E = A
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aD = e
		aE = A
		aS = ay
		goto j
	case 9:
		goto bu
	default:
	}
	if aC != 92 {
		aD = e
		aE = A
		aS = ay
		goto j
	}
	switch x + -2 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	default:
		cu = 0
	}
bz:
	aj = cu
f:
	if aj == 0 {
		aD = e
		aE = A
		aS = ay
		goto j
	}
	g = e
	E = A
	goto d
ba:
	r = bn + -1
	if r == c {
		goto O
	}
	if uint32(r) < uint32(c) {
		G = r
		H = c
		goto b
	}
	if uint32(l3) < uint32(r) {
		G = r
		H = c
		goto b
	}
	if c == l3 {
		goto R
	}
	if c == 0 {
		goto bA
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if eY < -64 {
		G = r
		H = c
		goto b
	}
bA:
	if r == l3 {
		goto R
	}
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(l2+r))))
	if eZ < -64 {
		G = r
		H = c
		goto b
	}
R:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = r - c
	*(*int32)(unsafe.Add(a, uint32(au))) = l2 + c
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cn
	aw = bn
	ax = cn
	goto i
bB:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = base.B2i32(eX == 1701603686)
	goto bf
bc:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cl = d + 2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if (eT^29559|(eU^115))&65535 != 0 {
		goto bC
	}
	ai = 1
	goto e
bb:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ai = base.B2i32(eS == 29559)
	goto e
be:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ai = base.B2i32(eQ^1886680168|(eR^115) == 0)
	goto e
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if eP != 1886680168 {
		goto bB
	}
	ai = 1
	goto e
bC:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	ai = base.B2i32((eV^29798|(eW^112))&65535 == 0)
	goto e
bD:
	g = aD
	E = aE
	goto d
bs:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	cr = cp<<6 | e1&63
	if 4294967280 <= uint32(az) {
		goto bE
	}
	aA = z + 3
	D = cr | bo<<12
	goto Q
br:
	cq = 1
	aB = z + cq
	aC = az & 255
	aQ = cq
	goto t
bE:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	aA = z + 4
	D = cr<<6 | e2&63 | bo<<18&1835008
	goto Q
bt:
	if !(2048 <= uint32(D)) {
		aB = aA
		aC = D
		aQ = 2
		goto t
	}
	if uint32(D) < 65536 {
		goto bF
	}
	cs = 4
bG:
	aB = aA
	aC = D
	aQ = cs
	goto t
bF:
	cs = 3
	goto bG
j:
	if aB != u {
		z = aB
		e = aD
		co = bp
		A = aE
		ay = aS
		goto bq
	}
	goto bD
bu:
	s = bp + -1
	if s == e {
		goto O
	}
	if uint32(s) < uint32(e) {
		G = s
		H = e
		goto b
	}
	if uint32(l3) < uint32(s) {
		G = s
		H = e
		goto b
	}
	if e == l3 {
		goto S
	}
	if e == 0 {
		goto bH
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(l2+e))))
	if fc <= -65 {
		G = s
		H = e
		goto b
	}
bH:
	if s == l3 {
		goto S
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(l2+s))))
	if fd <= -65 {
		G = s
		H = e
		goto b
	}
S:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if A != fe {
		bs = ay
		goto T
	}
	aR = b + 228
	ff = m.G0
	U = ff - 16
	m.G0 = U
	bq = 4
	cv = *(*int32)(unsafe.Add(a, uint32(aR)))
	fg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cw = cv << 1
	if uint32(bq) < uint32(cw) {
		goto bI
	}
	br = bq
bJ:
	Fn11339(m, U+bq, cv, fg, br, 4, 8)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fh != 1 {
		goto bK
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, fi, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = base.B2i32(fb == 1701603686)
	goto bz
bw:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ct = d + 2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if (e7^29559|(e8^115))&65535 != 0 {
		goto bM
	}
	aj = 1
	goto f
bv:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(e6 == 29559)
	goto f
by:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aj = base.B2i32(e4^1886680168|(e5^115) == 0)
	goto f
bx:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e3 != 1886680168 {
		goto bL
	}
	aj = 1
	goto f
bM:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	aj = base.B2i32((e9^29798|(fa^112))&65535 == 0)
	goto f
T:
	cx = bs + A<<3
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = s - e
	*(*int32)(unsafe.Add(a, uint32(cx))) = l2 + e
	cy = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cy
	aD = bp
	aE = cy
	aS = bs
	goto j
bN:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bs = fl
	goto T
bI:
	br = cw
	goto bJ
bK:
	fk = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = br
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = fk
	m.G0 = U + 16
	goto bN
M:
	Fn11158(m, l2, l3, g, l3, 19578288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(l2+g))))
	if -65 < fm {
		goto L
	}
	goto M
bn:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cL
	hg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hi
	fq = Fn10464(m, b+240, aV, cK, en&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(fq)
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(cM)
	hj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hl
	if E == cM {
		goto bO
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if fr != 0 {
		goto bP
	}
	cN = 4
	cO = b + 376 | cN
	cP = 0
	fs = m.G0
	cQ = 16
	I = fs - cQ
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cP
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 4294967296
	cR = 10
	cS = 1
	Fn8631(m, I+cN, cP, cR, cS, cS)
	a = m.M
	hm = *(*int64)(unsafe.Add(a, uint32(I)+4))
	*(*int64)(unsafe.Add(a, uint32(cO))) = hm
	ft = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cU = ft + cT
	hn = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hn
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(cU)+8)) = uint16(fu)
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cT + cR
	m.G0 = I + cQ
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -2147483551
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cV
	aW = b + 424
	aG = b + 376
	i = Fn12722(m, 72)
	a = m.M
	if i == cV {
		goto bQ
	}
	if l3 == 0 {
		bv = 1
		goto U
	}
	aX = Fn12722(m, l3)
	a = m.M
	if aX == 0 {
		goto bR
	}
	if l3 == 0 {
		bv = aX
		goto U
	}
	base.MemoryCopy(m, aX, l2, l3)
	bv = aX
U:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cW
	ho = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aG)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = hs
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
V:
	aI = b + 8
	fS = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fS == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	Fn12725(m, fT)
	a = m.M
bS:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+84)))
	if uint32(di) < 2 {
		goto u
	}
	switch di + -2 {
	default:
	case 1:
		goto bT
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if cJ != 0 {
		Fn12726(m, aV)
		a = m.M
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fQ != 0 {
		fR = *(*int32)(unsafe.Add(a, uint32(b)+232))
		Fn12726(m, fR)
		a = m.M
	}
	if p == f {
		goto N
	}
	goto bk
v:
	switch V + -2 {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2:
		goto bW
	case 3:
		goto bX
	default:
		cY = 0
	}
bY:
	W = cY
g:
	if W != 0 {
		goto bZ
	}
	cZ = 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cZ
	if W != 0 {
		goto b1
	}
	c0 = 19578304
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c1 + E<<3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 219
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 312
	Fn10736(m, b+376, b+352)
	a = m.M
	ht = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ht
	fF = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fF
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if c2 == -1 {
		goto b3
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = hx
	fG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	goto V
bO:
	base.MemoryCopy(m, b+416, b+8, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = -1
	goto W
bP:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(V) < uint32(bw) {
		goto b4
	}
	if V != bw {
		goto X
	}
	goto v
bR:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11158(m, n, bw, 0, V, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(n+V))))
	if -65 < fv {
		goto v
	}
	goto X
b5:
	fE = *(*int32)(unsafe.Add(a, uint32(n)))
	cY = base.B2i32(fE == 1701603686)
	goto bY
bV:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	cX = n + 2
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if (fA^29559|(fB^115))&65535 != 0 {
		goto b6
	}
	W = 1
	goto g
bU:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	W = base.B2i32(fz == 29559)
	goto g
bX:
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	W = base.B2i32(fx^1886680168|(fy^115) == 0)
	goto g
bW:
	fw = *(*int32)(unsafe.Add(a, uint32(n)))
	if fw != 1886680168 {
		goto b5
	}
	W = 1
	goto g
b6:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	W = base.B2i32((fC^29798|(fD^112))&65535 == 0)
	goto g
bZ:
	cZ = V
	goto b0
b1:
	c0 = n
	goto b2
b3:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hy
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c3
	fH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bx = c3 * 72
	by = fH
b7:
	if bx == 0 {
		goto b8
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(by+52))))
	if fI != 0 {
		bx = bx + -72
		by = by + 72
		goto b7
	}
	c4 = 4
	c5 = b + 376 | c4
	c6 = 0
	fJ = m.G0
	c7 = 16
	J = fJ - c7
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c6
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 4294967296
	c8 = 10
	c9 = 1
	Fn8631(m, J+c4, c6, c8, c9, c9)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(J)+4))
	*(*int64)(unsafe.Add(a, uint32(c5))) = hz
	fK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	da = *(*int32)(unsafe.Add(a, uint32(J)+12))
	db = fK + da
	hA = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(db))) = hA
	fL = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(db)+8)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = da + c8
	m.G0 = J + c7
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -2147483551
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dc
	aY = b + 424
	aH = b + 376
	j = Fn12722(m, 72)
	a = m.M
	if j == dc {
		goto b9
	}
	if l3 == 0 {
		bz = 1
		goto Y
	}
	aZ = Fn12722(m, l3)
	a = m.M
	if aZ == 0 {
		goto ca
	}
	if l3 == 0 {
		bz = aZ
		goto Y
	}
	base.MemoryCopy(m, aZ, l2, l3)
	bz = aZ
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dd
	hB = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(aH)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = hF
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	bA = b + 320
	de = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if df == 0 {
		goto cb
	}
	dg = df
	a0 = de + 20
cc:
	fM = *(*int32)(unsafe.Add(a, uint32(a0+-4)))
	if fM == 0 {
		goto cd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	Fn12725(m, fN)
	a = m.M
cd:
	dh = dg + -1
	if dh != 0 {
		dg = dh
		a0 = a0 + 72
		goto cc
	}
cb:
	fO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fO == 0 {
		goto ce
	}
	Fn12725(m, de)
	a = m.M
ce:
	goto V
b8:
	base.MemoryCopy(m, b+416, b+8, int32(92))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fP
	hG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = hG
	goto W
ca:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	goto bi
u:
	goto cf
bT:
	fU = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if fU == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	Fn12725(m, fV)
	a = m.M
	goto u
bl:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+432))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+428))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	base.MemoryCopy(m, b+136, b+440, int32(80))
	if bB == -1 {
		bJ = dj
		bK = aJ
		bL = dl
		bM = dk
		goto k
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eg
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f3 == -1 {
		goto cg
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ak) < uint32(bC) {
		goto ch
	}
	if ak != bC {
		goto aa
	}
Z:
	f5 = Fn8985(m, l1+8, aJ, ak)
	a = m.M
	if f5 == 0 {
		goto ci
	}
cg:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if f7 == -1 {
		goto cj
	}
	dm = l1 + 84
ck:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ga == -1 {
		goto cl
	}
	dn = l1 + 96
cm:
	Fn10472(m, b+520, b+8, f6, dm, f8, f9, dn)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if gb != -1 {
		goto cn
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((gc+-1)&255) {
		goto co
	}
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(gd)
co:
	base.MemoryCopy(m, b+416, b+8, int32(104))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ge == 2 {
		goto cp
	}
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if gf == 3 {
		dp = 20514768
		goto cq
	}
	gg = m.G0
	do = 16
	al = gg - do
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	Fn8573(m, b+136, 20514728, 4600, 19579831, 12, al+4)
	a = m.M
	m.G0 = al + do
	gh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gh != 0 {
		goto cr
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dp = gi
cq:
	gj = *(*int32)(unsafe.Add(a, uint32(dp)))
	Fn8599(m, b+136, 20217688, gj)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gk != 0 {
		goto cs
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	base.MemoryCopy(m, dq+8, b+416, int32(104))
	dO = dq
ct:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dO
	goto a
cr:
	gR = m.G0
	am = gR - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(am))) = 19579831
	Fn11408(m, b+144)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(am)
	Fn8594(m, 16963262, am+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dO = gQ
	goto ct
cs:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hQ
	N = b + 416
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if gJ == 0 {
		goto cy
	}
	gK = *(*int32)(unsafe.Add(a, uint32(N)+20))
	Fn12725(m, gK)
	a = m.M
cy:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+84)))
	if uint32(dI) < 2 {
		goto w
	}
	switch dI + -2 {
	default:
	case 1:
		goto cz
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto cv
	}
	gy = m.G0
	aL = gy - 16
	m.G0 = aL
	if 1 <= uint32(l3) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 0
	gz = Fn12730(m, aL+12, 4, l3)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if gz != 0 {
		goto cB
	}
	dz = gA
cC:
	a4 = dz
cD:
	m.G0 = aL + 16
	if a4 == 0 {
		goto cu
	}
	if l3 == 0 {
		goto cE
	}
	base.MemoryCopy(m, a4, l2, l3)
cE:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	hI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = hM
	gC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gC != 2 {
		goto cF
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dA {
		goto a
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dB
	if dB != 0 {
		goto a
	}
	Fn2144(m, bF)
	a = m.M
	goto a
ci:
	bD = b + 416
	gl = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	X = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if X != 0 {
		goto cG
	}
	bE = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bD))) = X
	o = Fn12723(m, 72)
	a = m.M
	if o == 0 {
		goto cx
	}
	gm = m.G0
	aK = gm - 16
	m.G0 = aK
	if 1 <= uint32(l3) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
	gn = Fn12730(m, aK+12, 4, l3)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if gn != 0 {
		goto cI
	}
	dr = gp
cJ:
	a2 = dr
cK:
	m.G0 = aK + 16
	if a2 == 0 {
		goto cw
	}
	if l3 == 0 {
		goto cL
	}
	base.MemoryCopy(m, a2, l2, l3)
cL:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ds
	hH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = hH
	gr = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	K = b + 8
	gs = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if gs == ds {
		goto cM
	}
	gt = *(*int32)(unsafe.Add(a, uint32(K)+20))
	Fn12725(m, gt)
	a = m.M
cM:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(K)+84)))
	if uint32(dt) < 2 {
		goto x
	}
	switch dt + -2 {
	default:
	case 1:
		goto cN
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn11158(m, aJ, bC, 0, ak, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(aJ+ak))))
	if -65 < f4 {
		goto Z
	}
	goto aa
cj:
	dm = 0
	goto ck
cl:
	dn = 0
	goto cm
cO:
	Fn8633(m, 1, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	a1 = Fn12722(m, X)
	a = m.M
	if a1 == 0 {
		goto cO
	}
	if X == 0 {
		bE = a1
		goto ab
	}
	base.MemoryCopy(m, a1, gl, X)
	bE = a1
	goto ab
cH:
	gq = Fn12722(m, l3)
	a = m.M
	a2 = gq
	goto cK
cI:
	dr = 0
	goto cJ
x:
	du = *(*int32)(unsafe.Add(a, uint32(K)+92))
	if du == -1 {
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)+96))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+100))
	if dw == 0 {
		goto cP
	}
	a3 = dv + 20
	dx = dw
cQ:
	gw = *(*int32)(unsafe.Add(a, uint32(a3+-4)))
	if gw == 0 {
		goto cR
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn12725(m, gx)
	a = m.M
cR:
	dy = dx + -1
	if dy != 0 {
		a3 = a3 + 72
		dx = dy
		goto cQ
	}
cP:
	if du == 0 {
		goto ac
	}
	Fn12725(m, dv)
	a = m.M
ac:
	goto a
cN:
	gu = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if gu == 0 {
		goto x
	}
	gv = *(*int32)(unsafe.Add(a, uint32(K)+76))
	Fn12725(m, gv)
	a = m.M
	goto x
cA:
	gB = Fn12722(m, l3)
	a = m.M
	a4 = gB
	goto cD
cB:
	dz = 0
	goto cC
cF:
	L = b + 8
	gD = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if gD == 0 {
		goto cS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(L)+20))
	Fn12725(m, gE)
	a = m.M
cS:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+84)))
	if uint32(dC) < 2 {
		goto y
	}
	switch dC + -2 {
	default:
	case 1:
		goto cT
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	goto a
y:
	dD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if dD == -1 {
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(L)+96))
	dF = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if dF == 0 {
		goto cV
	}
	a5 = dE + 20
	dG = dF
cW:
	gH = *(*int32)(unsafe.Add(a, uint32(a5+-4)))
	if gH == 0 {
		goto cX
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn12725(m, gI)
	a = m.M
cX:
	dH = dG + -1
	if dH != 0 {
		a5 = a5 + 72
		dG = dH
		goto cW
	}
cV:
	if dD == 0 {
		goto ad
	}
	Fn12725(m, dE)
	a = m.M
ad:
	goto cU
cT:
	gF = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if gF == 0 {
		goto y
	}
	gG = *(*int32)(unsafe.Add(a, uint32(L)+76))
	Fn12725(m, gG)
	a = m.M
	goto y
cY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hY
	gP = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gP
	goto a
w:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if dJ == -1 {
		goto ae
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)+96))
	dL = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if dL == 0 {
		goto cZ
	}
	a6 = dK + 20
	dM = dL
c0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6+-4)))
	if gN == 0 {
		goto c1
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn12725(m, gO)
	a = m.M
c1:
	dN = dM + -1
	if dN != 0 {
		a6 = a6 + 72
		dM = dN
		goto c0
	}
cZ:
	if dJ == 0 {
		goto ae
	}
	Fn12725(m, dK)
	a = m.M
ae:
	goto cY
cz:
	gL = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if gL == 0 {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(N)+76))
	Fn12725(m, gM)
	a = m.M
	goto w
c2:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+604))
	a8 = gY + dU
	gZ = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(a8))) = hZ
	h0 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = h1
	g0 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(a8)+23)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = dU + 27
	B = Fn12723(m, 72)
	a = m.M
	if B == 0 {
		goto c3
	}
	bI = Fn12723(m, l3)
	a = m.M
	if bI == 0 {
		goto c4
	}
	if l3 == 0 {
		goto c5
	}
	base.MemoryCopy(m, bI, l2, l3)
c5:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(B))) = -2147483643
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = h2
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = g1
	a9 = B
	goto B
ah:
	bG = dT
	goto ai
aj:
	bH = dS
	goto ak
al:
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bH
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gX
	m.G0 = Y + 16
	goto c2
c4:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h8, b, at, aa, cN, cO, cP, bi, cQ, cR, af, h9, ia, ib, ic, bj int32
	var id, ie, ig, ih, cS, y, q, cT, cU, ag, au, cV, cW, cX, ii, bk int32
	var cY, cZ, c0, c1, ij, bl, c2, bm, c3, bn, c4, c5, c6, c7, c8, ik int32
	var bo, c9, da, ab, A, B, av, db, bp, bq, dc, v, dd, de, df, dg int32
	var dh, T, di, dj, dk, dl, dm, dn, do, aw, dp, dq, ah, w, br, dr int32
	var ds, dt, du, dv, U, dw, dx, dy, dz, dA, dB, dC, ax, dD, dE, bs int32
	var dF, dG, dH, dI, dJ, V, dK, dL, dM, dN, dO, dP, dQ, ay, dR, dS int32
	var bt, il, az, ai, bu, dT, bv, bw, dU, dV, dW, dX, dY, aA, aB, dZ int32
	var d0, d1, C, D, z, aC, d2, d3, d4, d5, d6, aj, aD, d7, d8, d9 int32
	var im, ea, bx, eb, ec, ed, ee, in, by, ef, bz, eg, bA, eh, ei, ej int32
	var ek, el, io, bB, em, aE, bC, s, aF, en, eo, ep, eq, er, ak, aG int32
	var es, et, eu, ip, ev, bD, ew, ex, ey, ez, iq, bE, eA, bF, eB, bG int32
	var eC, eD, eE, eF, eG, ir, bH, eH, aH, bI, t, aI, eI, eJ, eK, eL int32
	var eM, al, aJ, eN, eO, eP, is, eQ, bJ, eR, eS, eT, eU, it, bK, eV int32
	var bL, eW, bM, eX, eY, eZ, e0, e1, iu, bN, e2, bO, aK, u, bP, bQ int32
	var e3, e4, e5, e6, am, aL, e7, e8, e9, iv, fa, bR, fb, fc, fd, fe int32
	var iw, bS, ff, bT, fg, bU, fh, fi, fj, fk, fl, ix, bV, fm, E, fn int32
	var iy, W, F, x, bW, bX, bY, bZ, fo, fp, r, fq, fr, an, aM, fs int32
	var ft, fu, iz, b0, fv, fw, fx, fy, iA, b1, fz, b2, fA, b3, fB, fC int32
	var fD, fE, fF, iB, b4, fG, fH, ac, G, ao, b5, b6, b7, b8, fI, fJ int32
	var fK, fL, fM, X, fN, fO, fP, fQ, fR, fS, fT, aN, fU, fV, ad, fW int32
	var fX, fY, fZ, f0, Y, f1, f2, f3, f4, f5, f6, f7, aO, f8, f9, b9 int32
	var ga, gb, gc, gd, ge, Z, gf, gg, gh, gi, gj, gk, gl, aP, gm, gn int32
	var aQ, aR, ae, gp, ca, cb, iC, c, iD, gq, H, ap, gr, gs, aq, gt int32
	var cc, iE, iF, iG, gu, iH, iI, iJ, I, gv, cd, ce, iK, d, gw, iL int32
	var J, gx, cf, cg, iM, e, gy, ch, ci, iN, f, gz, iO, K, gA, cj int32
	var ck, iP, g, gB, iQ, L, gC, iR, N, gD, cl, cm, iS, h, gE, cn int32
	var co, iT, i, gF, cp, cq, iU, j, gG, cr, cs, iV, k, gH, ct, cu int32
	var iW, l, gI, iX, O, gJ, cv, cw, iY, n, gK, iZ, P, gL, i0, Q int32
	var gM, i1, R, gN, i2, S, gO, cx, cy, i3, o, gP, cz, cA, i4, p int32
	var gQ, gR int32
	var ar, aS, as, gS, gT, i5, aT, gU, i6, aU, gV, i7, gW, i8, gX, cB int64
	var gY, gZ, i9, g0, g1, cC, g2, ja, aV, g3, jb, aW, g4, jc, g5, jd int64
	var g6, cD, g7, g8, je, g9, ha, cE, hb, jf, aX, hc, jg, aY, hd, jh int64
	var he, ji, hf, cF, hg, hh, jj, hi, hj, cG, hk, jk, aZ, hl, jl, a0 int64
	var hm, jm, hn, jn, ho, cH, hp, hq, jo, hr, hs, cI, ht, jp, a1, hu int64
	var jq, a2, hv, jr, hw, js, hx, cJ, hy, hz, jt, hA, hB, cK, hC, ju int64
	var a3, hD, jv, a4, hE, jw, hF, jx, hG, cL, hH, hI, jy, hJ, hK, cM int64
	var a5, hL, hM, a6, hN, hO, a7, hP, a8, hQ, hR, a9, hS, hT, hU, ba int64
	var hV, bb, hW, bc, hX, bd, hY, be, hZ, h0, bf, h1, h2, h3, h4, h5 int64
	var bg, h6, bh, h7 int64
	_, _, _, _, _, _, _, _, _ = h9, ia, ib, ic, id, ie, ig, ih, iD
	h8 = m.G0
	b = h8 - 1328
	m.G0 = b
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto A
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 0 {
		goto B
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if as == 0 {
		goto C
	}
	gS = as + ar
	if uint64(gS) < uint64(as) {
		goto D
	}
	if uint64(ar) < uint64(aS) {
		goto E
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l1)+26)))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	if uint64(ar) < 4294967296 {
		goto F
	}
	cN = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	base.MemoryFill(m, b+16, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	if uint64(aS) < 4294967296 {
		goto H
	}
	cO = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cO
	base.MemoryFill(m, b+184, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	if uint64(as) < 4294967296 {
		goto J
	}
	cP = 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cP
	bi = 0
	base.MemoryFill(m, b+352, bi, int32(152))
	base.MemoryFill(m, b+512, bi, int32(156))
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cQ
	cR = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(aa)-base.I64_clz(gS+-1))*1292913986+82746495104) >> 32))
	af = base.I32_extend16_s(cR)
	if aa < bi {
		goto L
	}
	h9 = Fn11154(m, b+8, aa)
	a = m.M
	ia = Fn11154(m, b+176, aa)
	a = m.M
	ib = Fn11154(m, b+344, aa)
	a = m.M
M:
	if -1 < af {
		goto N
	}
	bj = (0 - af) & 65535
	id = Fn11175(m, b+8, bj)
	a = m.M
	ie = Fn11175(m, b+176, bj)
	a = m.M
	ig = Fn11175(m, b+344, bj)
	a = m.M
O:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	y = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if uint32(y) < uint32(cS) {
		goto P
	}
	q = y
Q:
	if 40 < uint32(q) {
		goto R
	}
	if q != 0 {
		goto S
	}
	ab = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = ab
	A = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if uint32(ab) < uint32(A) {
		goto T
	}
	B = ab
U:
	if 41 <= uint32(B) {
		goto V
	}
	av = B << 2
W:
	if av != 0 {
		goto X
	}
	dc = 0
Y:
	if dc < at {
		goto Z
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if 41 <= uint32(v) {
		goto aa
	}
	if v != 0 {
		goto ab
	}
	ah = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	w = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if 41 <= uint32(w) {
		goto ac
	}
	br = 0
	if w == br {
		bs = br
		goto j
	}
	dr = 2
	ds = w << (uint(dr) % 32)
	dt = ds + -4
	du = int32(uint32(dt)>>(uint(dr)%32)) + 1
	dv = du & 3
	if 12 <= uint32(dt) {
		goto ad
	}
	dC = b + 176
	g7 = 0
ae:
	ax = dC
	g8 = g7
	dD = dv << 2
af:
	je = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	g9 = je*10 + g8
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(g9)
	ha = int64(uint64(g9) >> 32)
	dE = dD + -4
	if dE != 0 {
		ax = ax + 4
		g8 = ha
		dD = dE
		goto af
	}
	cE = ha
ag:
	if base.B2i32(cE == 0) == 0 {
		goto ah
	}
	bs = w
j:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bs
	if y == 0 {
		bt = br
		goto k
	}
	dF = 2
	dG = y << (uint(dF) % 32)
	dH = dG + -4
	dI = int32(uint32(dH)>>(uint(dF)%32)) + 1
	dJ = dI & 3
	if 12 <= uint32(dH) {
		goto ai
	}
	dQ = b + 344
	hg = 0
aj:
	ay = dQ
	hh = hg
	dR = dJ << 2
ak:
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	hi = jj*10 + hh
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(hi)
	hj = int64(uint64(hi) >> 32)
	dS = dR + -4
	if dS != 0 {
		ay = ay + 4
		hh = hj
		dR = dS
		goto ak
	}
	cG = hj
al:
	if base.B2i32(cG == 0) == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = y
	az = af
	ai = ah
	bu = y
l:
	dT = b + 672
	bv = b + 508
	bw = 164
	base.MemoryCopy(m, dT, bv, bw)
	dU = Fn11154(m, dT, 1)
	a = m.M
	dV = b + 836
	base.MemoryCopy(m, dV, bv, bw)
	dW = Fn11154(m, dV, 2)
	a = m.M
	dX = b + 1000
	base.MemoryCopy(m, dX, bv, bw)
	dY = Fn11154(m, dX, 3)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(dY)+160))
	if uint32(aA) < uint32(ai) {
		goto an
	}
	aB = aA
ao:
	if 40 < uint32(aB) {
		ae = aB
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dU)+160))
	d0 = *(*int32)(unsafe.Add(a, uint32(dW)+160))
	d1 = ai
	C = bu
	D = aB
	z = 0
ap:
	aC = D << 2
aq:
	if aC == 0 {
		goto ar
	}
	d2 = aC + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+(b+8))))
	d4 = *(*int32)(unsafe.Add(a, uint32(b+996+aC)))
	if d3 == d4 {
		aC = d2
		goto aq
	}
	if uint32(d3) < uint32(d4) {
		aE = d1
		bC = 0
		goto n
	}
ar:
	if D == 0 {
		goto a
	}
	d5 = 1
	if D == d5 {
		eh = d5
		ei = 0
		goto as
	}
	d6 = 1
	aj = b + 8
	aD = b + 1000
	d7 = d6
	d8 = 0
at:
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	im = *(*int32)(unsafe.Add(a, uint32(aD)))
	ea = -1
	bx = d9 + (im ^ ea)
	eb = bx + d7&1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	ec = 4
	ed = aj + ec
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	in = *(*int32)(unsafe.Add(a, uint32(aD+ec)))
	by = ee + (in ^ ea)
	ef = by + (base.B2i32(uint32(bx) < uint32(d9)) | base.B2i32(uint32(eb) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef
	bz = base.B2i32(uint32(by) < uint32(ee)) | base.B2i32(uint32(ef) < uint32(by))
	eg = 8
	bA = d8 + 2
	if D&62 != bA {
		aj = aj + eg
		aD = aD + eg
		d7 = bz
		d8 = bA
		goto at
	}
	if D&d6 == 0 {
		goto au
	}
	eh = bz
	ei = bA
as:
	ej = ei << 2
	ek = b + 8 + ej
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	io = *(*int32)(unsafe.Add(a, uint32(dY+ej)))
	bB = el + (io ^ -1)
	em = bB + eh
	*(*int32)(unsafe.Add(a, uint32(ek))) = em
	if uint32(bB) < uint32(el) {
		goto a
	}
	if uint32(em) < uint32(bB) {
		goto a
	}
av:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(gQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.G0 = b + 1328
	return
b:
	if uint32(z) <= 16 {
		gQ = az
		gR = x
		goto r
	}
	gP = 0
	cz = 17
	cA = 19641656
	i4 = m.G0
	p = i4 - 32
	m.G0 = p
	if uint32(cz) < uint32(x) {
		goto aw
	}
	bh = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gP) <= uint32(x) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bh | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778123, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gO = 0
	cx = 40
	cy = 19630536
	i3 = m.G0
	o = i3 - 32
	m.G0 = o
	if uint32(cx) < uint32(H) {
		goto az
	}
	bg = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gO) <= uint32(H) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bg | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778123, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gN = 40
	i2 = m.G0
	S = i2 - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = gN
	h5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = h5 | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = h5 | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gM = 40
	i1 = m.G0
	R = i1 - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gM
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gM
	h4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = h4 | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = h4 | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	gL = 40
	i0 = m.G0
	Q = i0 - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gL
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gL
	h3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = h3 | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = h3 | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gK = 17
	iZ = m.G0
	P = iZ - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = gK
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gK
	h2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = h2 | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = h2 | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19641624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gJ = 0
	cv = 40
	cw = 19630536
	iY = m.G0
	n = iY - 32
	m.G0 = n
	if uint32(cv) < uint32(G) {
		goto aG
	}
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gJ) <= uint32(G) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bf | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bf | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778123, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gI = 40
	iX = m.G0
	O = iX - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gI
	h0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = h0 | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = h0 | base.I64_extend_i32_u(O+12)
	Fn8594(m, 16778292, O+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gH = 0
	ct = 40
	cu = 19630536
	iW = m.G0
	l = iW - 32
	m.G0 = l
	if uint32(ct) < uint32(r) {
		goto aK
	}
	be = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gH) <= uint32(r) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = be | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = be | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778123, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gG = 0
	cr = 40
	cs = 19630536
	iV = m.G0
	k = iV - 32
	m.G0 = k
	if uint32(cr) < uint32(F) {
		goto aN
	}
	bd = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gG) <= uint32(F) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bd | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778123, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	gF = 0
	cp = 40
	cq = 19630536
	iU = m.G0
	j = iU - 32
	m.G0 = j
	if uint32(cp) < uint32(u) {
		goto aQ
	}
	bc = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gF) <= uint32(u) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bc | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778123, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gE = 0
	cn = 40
	co = 19630536
	iT = m.G0
	i = iT - 32
	m.G0 = i
	if uint32(cn) < uint32(t) {
		goto aT
	}
	bb = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gE) <= uint32(t) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	gD = 0
	cl = 40
	cm = 19630536
	iS = m.G0
	h = iS - 32
	m.G0 = h
	if uint32(cl) < uint32(s) {
		goto aW
	}
	ba = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gD) <= uint32(s) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ba | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778123, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	gC = 40
	iR = m.G0
	N = iR - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gC
	hU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = hU | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = hU | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gB = 40
	iQ = m.G0
	L = iQ - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = gB
	hT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = hT | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hT | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gA = 0
	cj = 40
	ck = 19630536
	iP = m.G0
	g = iP - 32
	m.G0 = g
	if uint32(cj) < uint32(w) {
		goto a0
	}
	a9 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gA) <= uint32(w) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a9 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a9 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gz = 40
	iO = m.G0
	K = iO - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gz
	hR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = hR | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = hR | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gy = 0
	ch = 40
	ci = 19630536
	iN = m.G0
	f = iN - 32
	m.G0 = f
	if uint32(ch) < uint32(v) {
		goto a3
	}
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gy) <= uint32(v) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gx = 0
	cf = 40
	cg = 19630536
	iM = m.G0
	e = iM - 32
	m.G0 = e
	if uint32(cf) < uint32(B) {
		goto a5
	}
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gx) <= uint32(B) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	gw = 40
	iL = m.G0
	J = iL - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gw
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gw
	hO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = hO | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = hO | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gv = 0
	cd = 40
	ce = 19630536
	iK = m.G0
	d = iK - 32
	m.G0 = d
	if uint32(cd) < uint32(q) {
		goto a8
	}
	a6 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gv) <= uint32(q) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a6 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8594(m, 19641352, 111, 19641672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19641424, 109, 19641688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19641212, 57, 19641608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8594(m, 19641164, 59, 19641592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8594(m, 19641056, 57, 19641576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cN = 1
	goto G
H:
	cO = 1
	goto I
J:
	cP = 1
	goto K
L:
	ic = Fn11154(m, b+508, base.I32_extend16_s(0-aa))
	a = m.M
	goto M
N:
	ih = Fn11175(m, b+508, cR&32767)
	a = m.M
	goto O
P:
	q = cS
	goto Q
S:
	cT = 0
	if q == 1 {
		c4 = cT
		c5 = cT
		goto ba
	}
	cU = 0
	ag = b + 1164
	au = b + 344
	cV = cU
	cW = cU
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	ii = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = cX + ii
	cY = bk + cV&1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	cZ = 4
	c0 = ag + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(au+cZ)))
	ij = *(*int32)(unsafe.Add(a, uint32(c0)))
	bl = c1 + ij
	c2 = bl + (base.B2i32(uint32(bk) < uint32(cX)) | base.B2i32(uint32(cY) < uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2
	bm = base.B2i32(uint32(bl) < uint32(c1)) | base.B2i32(uint32(c2) < uint32(bl))
	c3 = 8
	bn = cW + 2
	if q&62 != bn {
		ag = ag + c3
		au = au + c3
		cV = bm
		cW = bn
		goto bb
	}
	if q&1 == 0 {
		goto bc
	}
	c4 = bm
	c5 = bn
ba:
	c6 = c5 << 2
	c7 = b + 1164 + c6
	c8 = *(*int32)(unsafe.Add(a, uint32(b+344+c6)))
	ik = *(*int32)(unsafe.Add(a, uint32(c7)))
	bo = c8 + ik
	c9 = bo + c4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	if uint32(bo) < uint32(c8) {
		goto s
	}
	if !(uint32(c9) < uint32(bo)) {
		ab = q
		goto c
	}
s:
	if q == 40 {
		goto a7
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+q<<2))) = da
	ab = q + da
	goto c
bc:
	if bm == 0 {
		ab = q
		goto c
	}
	goto s
T:
	B = A
	goto U
bd:
	dc = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
	goto Y
X:
	db = av + -4
	bp = *(*int32)(unsafe.Add(a, uint32(db+(b+508))))
	bq = *(*int32)(unsafe.Add(a, uint32(b+1160+av)))
	if bp == bq {
		av = db
		goto W
	}
	goto bd
Z:
	il = *(*int32)(unsafe.Add(a, uint32(b)+168))
	az = af + 1
	ai = il
	bu = y
	goto l
ab:
	dd = 2
	de = v << (uint(dd) % 32)
	df = de + -4
	dg = int32(uint32(df)>>(uint(dd)%32)) + 1
	dh = dg & 3
	if 12 <= uint32(df) {
		goto be
	}
	do = b + 8
	gY = 0
bf:
	aw = do
	gZ = gY
	dp = dh << 2
bg:
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	g0 = i9*10 + gZ
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(g0)
	g1 = int64(uint64(g0) >> 32)
	dq = dp + -4
	if dq != 0 {
		aw = aw + 4
		gZ = g1
		dp = dq
		goto bg
	}
	cC = g1
bh:
	if cC == 0 {
		ah = v
		goto i
	}
	if v == 40 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+de))) = base.I32_wrap_i64(cC)
	ah = v + 1
	goto i
be:
	T = b + 8
	gT = 0
	di = dg & 2147483644
bi:
	i5 = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	aT = 10
	gU = i5*aT + gT
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(gU)
	dj = T + 4
	i6 = int64(*(*uint32)(unsafe.Add(a, uint32(dj))))
	aU = 32
	gV = i6*aT + int64(uint64(gU)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dj))) = uint32(gV)
	dk = T + 8
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(dk))))
	gW = i7*aT + int64(uint64(gV)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dk))) = uint32(gW)
	dl = T + 12
	i8 = int64(*(*uint32)(unsafe.Add(a, uint32(dl))))
	gX = i8*aT + int64(uint64(gW)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dl))) = uint32(gX)
	cB = int64(uint64(gX) >> (uint(aU) % 64))
	dm = T + 16
	dn = di + -4
	if dn != 0 {
		T = dm
		gT = cB
		di = dn
		goto bi
	}
	if dh == 0 {
		cC = cB
		goto bh
	}
	do = dm
	gY = cB
	goto bf
ad:
	U = b + 176
	g2 = 0
	dw = du & 2147483644
bj:
	ja = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	aV = 10
	g3 = ja*aV + g2
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(g3)
	dx = U + 4
	jb = int64(*(*uint32)(unsafe.Add(a, uint32(dx))))
	aW = 32
	g4 = jb*aV + int64(uint64(g3)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dx))) = uint32(g4)
	dy = U + 8
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(dy))))
	g5 = jc*aV + int64(uint64(g4)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dy))) = uint32(g5)
	dz = U + 12
	jd = int64(*(*uint32)(unsafe.Add(a, uint32(dz))))
	g6 = jd*aV + int64(uint64(g5)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dz))) = uint32(g6)
	cD = int64(uint64(g6) >> (uint(aW) % 64))
	dA = U + 16
	dB = dw + -4
	if dB != 0 {
		U = dA
		g2 = cD
		dw = dB
		goto bj
	}
	if dv == 0 {
		cE = cD
		goto ag
	}
	dC = dA
	g7 = cD
	goto ae
ah:
	if w == 40 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+ds))) = base.I32_wrap_i64(cE)
	bs = w + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bt
	az = af
	ai = ah
	bu = bt
	goto l
ai:
	V = b + 344
	hb = 0
	dK = dI & 2147483644
bk:
	jf = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	aX = 10
	hc = jf*aX + hb
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(hc)
	dL = V + 4
	jg = int64(*(*uint32)(unsafe.Add(a, uint32(dL))))
	aY = 32
	hd = jg*aX + int64(uint64(hc)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dL))) = uint32(hd)
	dM = V + 8
	jh = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	he = jh*aX + int64(uint64(hd)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dM))) = uint32(he)
	dN = V + 12
	ji = int64(*(*uint32)(unsafe.Add(a, uint32(dN))))
	hf = ji*aX + int64(uint64(he)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dN))) = uint32(hf)
	cF = int64(uint64(hf) >> (uint(aY) % 64))
	dO = V + 16
	dP = dK + -4
	if dP != 0 {
		V = dO
		hb = cF
		dK = dP
		goto bk
	}
	if dJ == 0 {
		cG = cF
		goto al
	}
	dQ = dO
	hg = cF
	goto aj
am:
	if y == 40 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+dG))) = base.I32_wrap_i64(cG)
	bt = y + 1
	goto k
d:
	aq = x
bl:
	if aq == 0 {
		goto bm
	}
	gt = aq + -1
	cc = gt + l2
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if iE == 57 {
		aq = gt
		goto bl
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	iG = iF + 1
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(iG)
	gu = x - aq
	if gu == 0 {
		goto b
	}
	base.MemoryFill(m, l2+aq, int32(48), gu)
	goto b
bn:
	if at <= b7 {
		goto b
	}
	iD = Fn11154(m, b+8, 1)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(A) < uint32(gq) {
		goto bo
	}
	H = A
bp:
	if 41 <= uint32(H) {
		goto ay
	}
	ap = H << 2
bq:
	if ap == 0 {
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b+4+ap)))
	gs = *(*int32)(unsafe.Add(a, uint32(b+504+ap)))
	if gr == gs {
		ap = ap + -4
		goto bq
	}
	if uint32(gr) < uint32(gs) {
		goto b
	}
	goto d
m:
	gp = 0
	ca = 40
	cb = 19630536
	iC = m.G0
	c = iC - 32
	m.G0 = c
	if uint32(ca) < uint32(ae) {
		goto br
	}
	a5 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gp) <= uint32(ae) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aB = ai
	goto ao
bt:
	ae = aR
	goto m
n:
	if uint32(d0) < uint32(aE) {
		goto bu
	}
	s = d0
bv:
	if 41 <= uint32(s) {
		goto aV
	}
	aF = s << 2
bw:
	if aF == 0 {
		goto t
	}
	en = aF + -4
	eo = *(*int32)(unsafe.Add(a, uint32(en+(b+8))))
	ep = *(*int32)(unsafe.Add(a, uint32(b+832+aF)))
	if eo == ep {
		aF = en
		goto bw
	}
	if uint32(ep) <= uint32(eo) {
		goto t
	}
	aH = aE
	bI = bC
bx:
	if uint32(dZ) < uint32(aH) {
		goto by
	}
	t = dZ
bz:
	if 41 <= uint32(t) {
		goto aS
	}
	aI = t << 2
bA:
	if aI == 0 {
		goto u
	}
	eI = aI + -4
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+(b+8))))
	eK = *(*int32)(unsafe.Add(a, uint32(b+668+aI)))
	if eJ == eK {
		aI = eI
		goto bA
	}
	if uint32(eK) <= uint32(eJ) {
		goto u
	}
	bO = bI
	aK = aH
bB:
	if uint32(A) < uint32(aK) {
		goto bC
	}
	u = A
bD:
	if 41 <= uint32(u) {
		goto aP
	}
	bP = u << 2
bE:
	if bP == 0 {
		goto v
	}
	bQ = bP + -4
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ+(b+8))))
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ+(b+508))))
	if e3 == e4 {
		bP = bQ
		goto bE
	}
	if uint32(e4) <= uint32(e3) {
		goto v
	}
	E = aK
	fn = bO
bF:
	if z == 17 {
		goto aE
	}
	iy = fn + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+z))) = uint8(iy)
	W = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(W) < uint32(E) {
		goto bG
	}
	F = W
bH:
	if 41 <= uint32(F) {
		goto aM
	}
	x = z + 1
	bW = F << 2
bI:
	if bW != 0 {
		goto bJ
	}
	fo = 0
bK:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	if uint32(C) < uint32(fp) {
		goto bL
	}
	r = C
bM:
	if 40 < uint32(r) {
		goto aJ
	}
	if r != 0 {
		goto bN
	}
	ac = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = ac
	if uint32(ac) < uint32(A) {
		goto bO
	}
	G = ac
bP:
	if 41 <= uint32(G) {
		goto aF
	}
	ao = G << 2
bQ:
	if ao != 0 {
		goto bR
	}
	b7 = 0
bS:
	if fo < at {
		goto bn
	}
	if b7 < at {
		goto d
	}
	b8 = 0
	if E == b8 {
		ad = b8
		goto w
	}
	fI = 2
	fJ = E << (uint(fI) % 32)
	fK = fJ + -4
	fL = int32(uint32(fK)>>(uint(fI)%32)) + 1
	fM = fL & 3
	if 12 <= uint32(fK) {
		goto bT
	}
	fT = b + 8
	hp = 0
bU:
	aN = fT
	hq = hp
	fU = fM << 2
bV:
	jo = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	hr = jo*10 + hq
	*(*uint32)(unsafe.Add(a, uint32(aN))) = uint32(hr)
	hs = int64(uint64(hr) >> 32)
	fV = fU + -4
	if fV != 0 {
		aN = aN + 4
		hq = hs
		fU = fV
		goto bV
	}
	cI = hs
bW:
	if base.B2i32(cI == 0) == 0 {
		goto bX
	}
	ad = E
w:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	if W == 0 {
		b9 = b8
		goto x
	}
	fW = 2
	fX = W << (uint(fW) % 32)
	fY = fX + -4
	fZ = int32(uint32(fY)>>(uint(fW)%32)) + 1
	f0 = fZ & 3
	if 12 <= uint32(fY) {
		goto bY
	}
	f7 = b + 176
	hy = 0
bZ:
	aO = f7
	hz = hy
	f8 = f0 << 2
b0:
	jt = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	hA = jt*10 + hz
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(hA)
	hB = int64(uint64(hA) >> 32)
	f9 = f8 + -4
	if f9 != 0 {
		aO = aO + 4
		hz = hB
		f8 = f9
		goto b0
	}
	cK = hB
b1:
	if base.B2i32(cK == 0) == 0 {
		goto b2
	}
	b9 = W
x:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b9
	if C != 0 {
		goto b3
	}
	aQ = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aQ
	if uint32(aA) < uint32(ad) {
		goto b4
	}
	aR = aA
b5:
	if uint32(aR) < 41 {
		d1 = ad
		C = aQ
		D = aR
		z = x
		goto ap
	}
	goto bt
a:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	aE = D
	bC = 8
	goto n
au:
	if bz == 0 {
		goto av
	}
	goto a
bu:
	s = aE
	goto bv
t:
	if s == 0 {
		goto f
	}
	eq = 1
	if s == eq {
		eC = eq
		eD = 0
		goto b6
	}
	er = 1
	ak = b + 8
	aG = b + 836
	es = er
	et = 0
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	ip = *(*int32)(unsafe.Add(a, uint32(aG)))
	ev = -1
	bD = eu + (ip ^ ev)
	ew = bD + es&1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	ex = 4
	ey = ak + ex
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	iq = *(*int32)(unsafe.Add(a, uint32(aG+ex)))
	bE = ez + (iq ^ ev)
	eA = bE + (base.B2i32(uint32(bD) < uint32(eu)) | base.B2i32(uint32(ew) < uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA
	bF = base.B2i32(uint32(bE) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bE))
	eB = 8
	bG = et + 2
	if s&62 != bG {
		ak = ak + eB
		aG = aG + eB
		es = bF
		et = bG
		goto b7
	}
	if s&er == 0 {
		goto b8
	}
	eC = bF
	eD = bG
b6:
	eE = eD << 2
	eF = b + 8 + eE
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ir = *(*int32)(unsafe.Add(a, uint32(dW+eE)))
	bH = eG + (ir ^ -1)
	eH = bH + eC
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH
	if uint32(bH) < uint32(eG) {
		goto f
	}
	if !(uint32(eH) < uint32(bH)) {
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	aH = s
	bI = bC | 4
	goto bx
b8:
	if bF == 0 {
		goto o
	}
	goto f
by:
	t = aH
	goto bz
u:
	if t == 0 {
		goto g
	}
	eL = 1
	if t == eL {
		eX = eL
		eY = 0
		goto b9
	}
	eM = 1
	al = b + 8
	aJ = b + 672
	eN = eM
	eO = 0
ca:
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	is = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eQ = -1
	bJ = eP + (is ^ eQ)
	eR = bJ + eN&1
	*(*int32)(unsafe.Add(a, uint32(al))) = eR
	eS = 4
	eT = al + eS
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	it = *(*int32)(unsafe.Add(a, uint32(aJ+eS)))
	bK = eU + (it ^ eQ)
	eV = bK + (base.B2i32(uint32(bJ) < uint32(eP)) | base.B2i32(uint32(eR) < uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV
	bL = base.B2i32(uint32(bK) < uint32(eU)) | base.B2i32(uint32(eV) < uint32(bK))
	eW = 8
	bM = eO + 2
	if t&62 != bM {
		al = al + eW
		aJ = aJ + eW
		eN = bL
		eO = bM
		goto ca
	}
	if t&eM == 0 {
		goto cb
	}
	eX = bL
	eY = bM
b9:
	eZ = eY << 2
	e0 = b + 8 + eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	iu = *(*int32)(unsafe.Add(a, uint32(dU+eZ)))
	bN = e1 + (iu ^ -1)
	e2 = bN + eX
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2
	if uint32(bN) < uint32(e1) {
		goto g
	}
	if !(uint32(e2) < uint32(bN)) {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	bO = bI + 2
	aK = t
	goto bB
cb:
	if bL == 0 {
		goto p
	}
	goto g
bC:
	u = aK
	goto bD
v:
	if u == 0 {
		goto h
	}
	e5 = 1
	if u == e5 {
		fh = e5
		fi = 0
		goto cc
	}
	e6 = 1
	am = b + 8
	aL = b + 508
	e7 = e6
	e8 = 0
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(am)))
	iv = *(*int32)(unsafe.Add(a, uint32(aL)))
	fa = -1
	bR = e9 + (iv ^ fa)
	fb = bR + e7&1
	*(*int32)(unsafe.Add(a, uint32(am))) = fb
	fc = 4
	fd = am + fc
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	iw = *(*int32)(unsafe.Add(a, uint32(aL+fc)))
	bS = fe + (iw ^ fa)
	ff = bS + (base.B2i32(uint32(bR) < uint32(e9)) | base.B2i32(uint32(fb) < uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	bT = base.B2i32(uint32(bS) < uint32(fe)) | base.B2i32(uint32(ff) < uint32(bS))
	fg = 8
	bU = e8 + 2
	if u&62 != bU {
		am = am + fg
		aL = aL + fg
		e7 = bT
		e8 = bU
		goto cd
	}
	if u&e6 == 0 {
		goto ce
	}
	fh = bT
	fi = bU
cc:
	fj = fi << 2
	fk = b + 8 + fj
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ix = *(*int32)(unsafe.Add(a, uint32(b+508+fj)))
	bV = fl + (ix ^ -1)
	fm = bV + fh
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm
	if uint32(bV) < uint32(fl) {
		goto h
	}
	if !(uint32(fm) < uint32(bV)) {
		goto q
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	E = u
	fn = bO + 1
	goto bF
ce:
	if bT == 0 {
		goto q
	}
	goto h
bG:
	F = E
	goto bH
cf:
	fo = base.B2i32(uint32(bZ) < uint32(bY)) - base.B2i32(uint32(bY) < uint32(bZ))
	goto bK
bJ:
	bX = bW + -4
	bY = *(*int32)(unsafe.Add(a, uint32(bX+(b+8))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+(b+176))))
	if bY == bZ {
		bW = bX
		goto bI
	}
	goto cf
bL:
	r = fp
	goto bM
bN:
	fq = 0
	if r == 1 {
		fB = fq
		fC = fq
		goto cg
	}
	fr = 0
	an = b + 1164
	aM = b + 344
	fs = fr
	ft = fr
ch:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	iz = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = fu + iz
	fv = b0 + fs&1
	*(*int32)(unsafe.Add(a, uint32(an))) = fv
	fw = 4
	fx = an + fw
	fy = *(*int32)(unsafe.Add(a, uint32(aM+fw)))
	iA = *(*int32)(unsafe.Add(a, uint32(fx)))
	b1 = fy + iA
	fz = b1 + (base.B2i32(uint32(b0) < uint32(fu)) | base.B2i32(uint32(fv) < uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz
	b2 = base.B2i32(uint32(b1) < uint32(fy)) | base.B2i32(uint32(fz) < uint32(b1))
	fA = 8
	b3 = ft + 2
	if r&62 != b3 {
		an = an + fA
		aM = aM + fA
		fs = b2
		ft = b3
		goto ch
	}
	if r&1 == 0 {
		goto ci
	}
	fB = b2
	fC = b3
cg:
	fD = fC << 2
	fE = b + 1164 + fD
	fF = *(*int32)(unsafe.Add(a, uint32(b+344+fD)))
	iB = *(*int32)(unsafe.Add(a, uint32(fE)))
	b4 = fF + iB
	fG = b4 + fB
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG
	if uint32(b4) < uint32(fF) {
		goto z
	}
	if !(uint32(fG) < uint32(b4)) {
		ac = r
		goto e
	}
z:
	if r == 40 {
		goto aI
	}
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+r<<2))) = fH
	ac = r + fH
	goto e
ci:
	if b2 == 0 {
		ac = r
		goto e
	}
	goto z
bO:
	G = A
	goto bP
cj:
	b7 = base.B2i32(uint32(b6) < uint32(b5)) - base.B2i32(uint32(b5) < uint32(b6))
	goto bS
bR:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+504+ao)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+1160+ao)))
	if b5 == b6 {
		ao = ao + -4
		goto bQ
	}
	goto cj
bT:
	X = b + 8
	hk = 0
	fN = fL & 2147483644
ck:
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	aZ = 10
	hl = jk*aZ + hk
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(hl)
	fO = X + 4
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(fO))))
	a0 = 32
	hm = jl*aZ + int64(uint64(hl)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fO))) = uint32(hm)
	fP = X + 8
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(fP))))
	hn = jm*aZ + int64(uint64(hm)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fP))) = uint32(hn)
	fQ = X + 12
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(fQ))))
	ho = jn*aZ + int64(uint64(hn)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fQ))) = uint32(ho)
	cH = int64(uint64(ho) >> (uint(a0) % 64))
	fR = X + 16
	fS = fN + -4
	if fS != 0 {
		X = fR
		hk = cH
		fN = fS
		goto ck
	}
	if fM == 0 {
		cI = cH
		goto bW
	}
	fT = fR
	hp = cH
	goto bU
bX:
	if E == 40 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+fJ))) = base.I32_wrap_i64(cI)
	ad = E + 1
	goto w
bY:
	Y = b + 176
	ht = 0
	f1 = fZ & 2147483644
cl:
	jp = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	a1 = 10
	hu = jp*a1 + ht
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(hu)
	f2 = Y + 4
	jq = int64(*(*uint32)(unsafe.Add(a, uint32(f2))))
	a2 = 32
	hv = jq*a1 + int64(uint64(hu)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f2))) = uint32(hv)
	f3 = Y + 8
	jr = int64(*(*uint32)(unsafe.Add(a, uint32(f3))))
	hw = jr*a1 + int64(uint64(hv)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f3))) = uint32(hw)
	f4 = Y + 12
	js = int64(*(*uint32)(unsafe.Add(a, uint32(f4))))
	hx = js*a1 + int64(uint64(hw)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f4))) = uint32(hx)
	cJ = int64(uint64(hx) >> (uint(a2) % 64))
	f5 = Y + 16
	f6 = f1 + -4
	if f6 != 0 {
		Y = f5
		ht = cJ
		f1 = f6
		goto cl
	}
	if f0 == 0 {
		cK = cJ
		goto b1
	}
	f7 = f5
	hy = cJ
	goto bZ
b2:
	if W == 40 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+fX))) = base.I32_wrap_i64(cK)
	b9 = W + 1
	goto x
b3:
	ga = 2
	gb = C << (uint(ga) % 32)
	gc = gb + -4
	gd = int32(uint32(gc)>>(uint(ga)%32)) + 1
	ge = gd & 3
	if 12 <= uint32(gc) {
		goto cm
	}
	gl = b + 344
	hH = 0
cn:
	aP = gl
	hI = hH
	gm = ge << 2
co:
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	hJ = jy*10 + hI
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(hJ)
	hK = int64(uint64(hJ) >> 32)
	gn = gm + -4
	if gn != 0 {
		aP = aP + 4
		hI = hK
		gm = gn
		goto co
	}
	cM = hK
cp:
	if cM == 0 {
		aQ = C
		goto y
	}
	if C == 40 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+gb))) = base.I32_wrap_i64(cM)
	aQ = C + 1
	goto y
cm:
	Z = b + 344
	hC = 0
	gf = gd & 2147483644
cq:
	ju = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	a3 = 10
	hD = ju*a3 + hC
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(hD)
	gg = Z + 4
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(gg))))
	a4 = 32
	hE = jv*a3 + int64(uint64(hD)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gg))) = uint32(hE)
	gh = Z + 8
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(gh))))
	hF = jw*a3 + int64(uint64(hE)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gh))) = uint32(hF)
	gi = Z + 12
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(gi))))
	hG = jx*a3 + int64(uint64(hF)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gi))) = uint32(hG)
	cL = int64(uint64(hG) >> (uint(a4) % 64))
	gj = Z + 16
	gk = gf + -4
	if gk != 0 {
		Z = gj
		hC = cL
		gf = gk
		goto cq
	}
	if ge == 0 {
		cM = cL
		goto cp
	}
	gl = gj
	hH = cL
	goto cn
b4:
	aR = ad
	goto b5
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	hL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	H = gq
	goto bp
bm:
	iH = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(iH)
	if z == 0 {
		goto cr
	}
	base.MemoryFill(m, l2+1, int32(48), z)
cr:
	if !(15 < uint32(z)) {
		iI = 48
		*(*uint8)(unsafe.Add(a, uint32(l2+x))) = uint8(iI)
		gQ = az + 1
		gR = z + 2
		goto r
	}
	iJ = m.G0
	I = iJ - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 17
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = x
	hM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hM | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = hM | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19641640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a6 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	hN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hN | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hN | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	hP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hP | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hP | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ch
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ch
	hQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hQ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hQ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a9 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a9 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cj
	hS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = hS | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hS | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cl
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ba | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cl
	hV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hV | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hV | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cn
	hW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hW | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hW | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cp
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bc | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cp
	hX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hX | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hX | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bd | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	hY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = hY | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hY | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ct
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = be | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = be | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ct
	hZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hZ | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hZ | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cv
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bf | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bf | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cv
	h1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = h1 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = h1 | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bg | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cx
	h6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = h6 | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = h6 | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bh | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz
	h7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = h7 | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = h7 | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c4, fR, b, c, h, fS, p, fT, fU, fV, a0, fW, fX, q, fY, fZ int32
	var f0, a1, f1, f2, c5, c6, ay, f3, az, bA, bB, bC, f4, f5, f6, c7 int32
	var f7, a2, c8, aA, c9, f8, u, f9, da, ga, gb, Z, bD, gc, gd, bE int32
	var bF, db, dc, dd, ae, aB, k, af, de, aC, v, bG, a3, ge, gf, a4 int32
	var df, gg, gh, a5, gi, gj, a6, gk, gl, a7, bH, gm, gn, ag, gp, w int32
	var dg, gq, bI, dh, gr, di, gs, gt, dj, dk, a8, gu, gv, x, y, aD int32
	var aE, gw, dl, gx, bJ, dm, gy, gz, dn, do, a9, gA, gB, ah, gC, z int32
	var f, r, gD, gE, bK, dp, gF, aF, gG, gH, A, gI, gJ, ai, gK, gL int32
	var gM, gN, dq, bL, dr, aG, ds, gO, dt, bM, du, gP, dv, gQ, gR, aj int32
	var gS, B, gT, gU, ak, bN, dw, gV, dx, bO, gW, dy, ba, s, gX, gY int32
	var bb, dz, dA, dB, gZ, C, g0, dC, bP, dD, g1, dE, g2, g3, dF, dG int32
	var g4, bc, g5, aH, dH, dI, g6, D, dJ, g7, bQ, dK, g8, dL, dM, g9 int32
	var ha, dN, dO, hb, bR, aI, hc, hd, al, bd, he, bS, bT, dP, dQ, dR int32
	var hf, hg, hh, hi, dS, bU, dT, aJ, dU, hj, dV, bV, dW, hk, dX, bW int32
	var bX, bY, hl, E, hm, dY, bZ, b0, hn, dZ, ho, hp, b1, b2, be, hq int32
	var aK, hr, F, b3, hs, G, ht, b4, hu, b5, d0, hv, d1, d2, hw, hx int32
	var bf, b6, bg, hy, aL, hz, b7, d3, d4, hA, hB, hC, hD, d5, b8, d6 int32
	var aM, d7, hE, d8, b9, d9, hF, ea, ca, cb, cc, hG, H, eb, l, cd int32
	var ec, ed, hH, hI, hJ, ce, cf, ee, ef, aN, hK, aO, cg, ch, ci, hL int32
	var hM, hN, eg, hO, bh, eh, aP, ei, hP, I, hQ, ej, hR, hS, aa, cj int32
	var hT, hU, ck, cl, ek, el, em, am, aQ, en, eo, n, an, ao, ap, aq int32
	var ep, aR, J, cm, bi, hV, hW, bj, eq, hX, hY, bk, hZ, h0, bl, h1 int32
	var h2, bm, cn, h3, h4, ar, h5, K, er, h6, co, es, h7, et, h8, h9 int32
	var eu, ev, bn, ia, ib, L, N, aS, aT, ic, ew, id, cp, ex, ie, ig int32
	var ey, ez, bo, ih, ii, as, ij, O, g, j, ik, P, il, eA, im, cq int32
	var eB, in, eC, i, eD, io, at, ip, cr, eE, au, t, ab, ac, ad, iq int32
	var ir, cs, eF, eG, is, Q, it, eH, ct, eI, iu, eJ, iv, iw, eK, eL int32
	var ix, bp, iy, bq, br, iz, d, iA, R, iB, iC, cu, eM, iD, aU, iE int32
	var iF, S, iG, iH, av, eN, bs, eO, eP, iI, T, eQ, iJ, cv, eR, iK int32
	var eS, eT, iL, iM, eU, eV, iN, cw, aV, iO, iP, aw, bt, iQ, cx, eW int32
	var iR, U, eX, cy, cz, iS, e, iT, ax, iU, V, eY, eZ, e0, iV, iW int32
	var e1, cA, e2, aW, e3, iX, e4, cB, e5, iY, e6, cC, cD, cE, cF, iZ int32
	var e7, i0, e8, cG, cH, i1, e9, i2, i3, cI, cJ, bu, i4, aX, i5, W int32
	var cK, i6, X, i7, cL, i8, cM, fa, i9, fb, ja, jb, bv, cN, bw, jc int32
	var aY, jd, cO, fc, fd, fe, je, jf, jg, jh, ff, cP, fg, aZ, fh, ji int32
	var fi, cQ, fj, jj, fk, cR, cS, cT, cU, jk, Y, fl, o, cV, fm, fn int32
	var jl, jm, jn, cW, cX int32
	var jo, jp, jq, jr, js, jt, ju, jv, fo, bx, fp, cY, cZ, jw, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, c0, fz, by, fA, c1, c2, jx, fB, fC int64
	var fD, fE, bz, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, c3 int64
	c4 = 0
	fR = m.G0
	b = fR - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(c) {
		goto L
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if fS != 0 {
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(h) < uint32(p) {
		goto N
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = fT
	cg = fU
	ch = 2
O:
	ci = ch & 255
	switch cg {
	default:
		aP = ci
	case 1:
		goto P
	case 2:
		goto Q
	}
t:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(aP) < uint32(ei) {
		goto R
	}
	hP = m.G0
	I = hP - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aP
	fB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = fB | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fB | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 144
	return
e:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	fl = base.I32_wrap_i64(int64(uint64(c3) >> 32))
	o = Fn12723(m, 12)
	a = m.M
	cV = base.I32_wrap_i64(c3)
	fm = 2
	if uint32(fm) < uint32(cV) {
		goto V
	}
	fn = fm
W:
	switch fn {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	}
	if o == 0 {
		goto U
	}
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jl)
	cW = h
	cX = 4
u:
	*(*int32)(unsafe.Add(a, uint32(o+cX))) = cW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
Z:
	jk = m.G0
	Y = jk - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fa
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cM
	fQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = fQ | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = fQ | base.I64_extend_i32_u(Y+12)
	Fn8594(m, 16778292, Y+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cU
	goto a
v:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a0)+96)))
	aO = fW
	cg = fX
	ch = hK
	goto O
aa:
	ee = b + 112
	ef = l1 + 608 + int32(uint32(a0)>>3)&16
	fz = *(*int64)(unsafe.Add(a, uint32(ef)))
	by = *(*int64)(unsafe.Add(a, uint32(ef+8)))
	aN = a0 & 127
	if aN&64 == 0 {
		goto ab
	}
	c1 = int64(uint64(by) >> (uint(base.I64_extend_i32_u(aN+-64)) % 64))
	c2 = 0
w:
	*(*int64)(unsafe.Add(a, uint32(ee))) = c1
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = c2
	jx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if jx&1 == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	goto e
g:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	eb = base.I32_wrap_i64(int64(uint64(c0) >> 32))
	l = Fn12723(m, 12)
	a = m.M
	cd = base.I32_wrap_i64(c0)
	ec = 2
	if uint32(ec) < uint32(cd) {
		goto ac
	}
	ed = ec
ad:
	switch ed {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	}
	if l == 0 {
		goto ag
	}
	hH = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hH)
	ce = h
	cf = 4
x:
	*(*int32)(unsafe.Add(a, uint32(l+cf))) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
y:
	bC = bB & 255
	switch bA {
	default:
		aA = bC
	case 1:
		goto ah
	case 2:
		goto ai
	}
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(aA) < uint32(c9) {
		goto aj
	}
	f8 = m.G0
	u = f8 - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aA
	fq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fq | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fq | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1)+96)))
	az = f1
	bA = f2
	bB = f3
	goto y
ak:
	c5 = b + 48
	c6 = l1 + 608 + int32(uint32(a1)>>3)&16
	fo = *(*int64)(unsafe.Add(a, uint32(c6)))
	bx = *(*int64)(unsafe.Add(a, uint32(c6+8)))
	ay = a1 & 127
	if ay&64 == 0 {
		goto al
	}
	cY = int64(uint64(bx) >> (uint(base.I64_extend_i32_u(ay+-64)) % 64))
	cZ = 0
B:
	*(*int64)(unsafe.Add(a, uint32(c5))) = cY
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = cZ
	jw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if jw&1 == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(h) < uint32(q) {
		goto am
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = fY
	bA = fZ
	bB = 2
	goto y
N:
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(fV+h))))
	fW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(l3)))
	jo = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	jp = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	jq = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	jr = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(jo|jp|(jq|jr) == 0) == 0 {
		goto aa
	}
	goto v
am:
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+h))))
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	js = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	jt = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	ju = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	jv = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(js|jt|(ju|jv) == 0) == 0 {
		goto ak
	}
	goto A
al:
	if ay == 0 {
		cY = fo
		cZ = bx
		goto B
	}
	fp = base.I64_extend_i32_u(ay)
	cY = bx<<(uint(base.I64_extend_i32_u(64-ay))%64) | int64(uint64(fo)>>(uint(fp)%64))
	cZ = int64(uint64(bx) >> (uint(fp) % 64))
	goto B
h:
	if c == h {
		goto an
	}
	bD = h + -1
	gc = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gc&1 == 0 {
		goto ao
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(bF) < uint32(bE) {
		goto ap
	}
	db = bF - bE
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gd + db
ao:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = bD
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = bD
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	dc = c + 3
	if uint32(dc) < uint32(c) {
		goto ar
	}
	dd = dc
as:
	ae = l1 + 352
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = bD
	af = Z
at:
	if 134217727 < uint32(af) {
		goto au
	}
	if uint32(c) <= uint32(k) {
		goto av
	}
	ba = k
	s = af
C:
	if ba != c {
		k = ba + -1
		af = s
		goto at
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if gX != 1 {
		goto aw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(bb) {
		goto ax
	}
	dz = c - bb
ay:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gY + dz
	if c != 0 {
		goto az
	}
	dA = 16
	dB = b + dA
	gZ = m.G0
	C = gZ - dA
	m.G0 = C
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	dC = g0 + 1
	bP = dC + s&134217727
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(dD) <= uint32(bP) {
		goto aA
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dE = *(*int32)(unsafe.Add(a, uint32(g1+bP<<2)))
	if dE <= -1 {
		goto aB
	}
	dF = 0
	dG = dE
aC:
	*(*int32)(unsafe.Add(a, uint32(dB))) = dF
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dG
	m.G0 = C + 16
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g4&1 == 0 {
		goto aD
	}
	bc = Fn12722(m, 12)
	a = m.M
	if bc != 0 {
		goto aE
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if f4 == 1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	goto g
ah:
	aA = bC + 6
	goto z
aF:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+348))
	if !(uint32(f6) <= uint32(az)) {
		aA = az*6 + bC + 12
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	f7 = m.G0
	a2 = f7 - 16
	m.G0 = a2
	c8 = int32(1) << (uint(c7) % 32)
	if !(26 < uint32(c7&31)) {
		m.G0 = a2 + 16
		Z = int32(int64(c8) | int64(int32(1073741824)))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = base.I64_extend_i32_u(c8)
	Fn8600(m, 20105300, 43, a2+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	da = *(*int32)(unsafe.Add(a, uint32(f9+aA<<2)))
	if -1 < da {
		Z = da
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11535(m, b+128, b+136, bA, az, bB)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ga != -1 {
		goto g
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Z = gb
	goto h
an:
	if c != 0 {
		goto aG
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	dY = hm + 1
	bZ = dY + Z&134217727
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(b0) <= uint32(bZ) {
		goto aH
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dZ = *(*int32)(unsafe.Add(a, uint32(hn+bZ<<2)))
	if dZ <= -1 {
		goto aI
	}
	b1 = dZ
	b2 = 0
aJ:
	if b2&1 == 0 {
		goto aK
	}
	be = Fn12722(m, 12)
	a = m.M
	if be != 0 {
		goto aL
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	db = bE - bF
	goto aq
ar:
	dd = -1
	goto as
i:
	if uint32(r) < 134217728 {
		goto D
	}
	if r&268435456 != 0 {
		goto D
	}
	if r&134217728 != 0 {
		goto aM
	}
	if r&1073741824 != 0 {
		goto aN
	}
	if r&536870912 == 0 {
		goto aO
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if gD != 1 {
		goto aP
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(f) < uint32(bK) {
		goto aQ
	}
	dp = f - bK
aR:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gE + dp
	if uint32(q) <= uint32(f) {
		goto aS
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aB+f))))
	aF = Fn12722(m, 12)
	a = m.M
	if aF != 0 {
		goto aT
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if -1 < aE {
		f = y
		r = aE
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gw != 1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = y
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aB+y))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ae+dl))))
	bJ = aD + gx
	if uint32(de) <= uint32(bJ) {
		goto aV
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC+bJ<<2)))
	if dm <= -1 {
		goto aW
	}
	dn = 0
	do = dm
aX:
	if dn != 1 {
		f = y
		r = do
		goto i
	}
	a9 = Fn12722(m, 12)
	a = m.M
	if a9 != 0 {
		goto aY
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	y = v
	aD = bG
	aE = a4
	goto b
aZ:
	y = v + -2
	aD = a5
	aE = a6
	goto b
a0:
	y = v + -3
	aD = a6
	aE = a7
	goto b
a1:
	y = v + -1
	aD = a4
	aE = a5
	goto b
au:
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gm != 0 {
		goto a2
	}
	gn = m.G0
	ag = gn - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ag)
	Fn8594(m, 16780778, ag+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	v = k
	bG = af
a3:
	a3 = aB + -3 + v
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(a3+3))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ge))))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC+(bG+gf)<<2)))
	if uint32(v) <= uint32(dd) {
		goto E
	}
	if 134217728 <= uint32(a4) {
		goto E
	}
	df = 2
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a3+df))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gg))))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC+(a4+gh)<<(uint(df)%32))))
	if 134217727 < uint32(a5) {
		goto a1
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(a3+1))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gi))))
	a6 = *(*int32)(unsafe.Add(a, uint32(aC+(a5+gj)<<2)))
	if 134217727 < uint32(a6) {
		goto aZ
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gk))))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC+(a6+gl)<<2)))
	if 134217727 < uint32(a7) {
		goto a0
	}
	bH = v + -4
	if uint32(c) <= uint32(bH) {
		v = bH
		bG = a7
		goto a3
	}
	ba = bH
	s = a7
	goto C
a2:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = k
	if uint32(k) < uint32(q) {
		goto a4
	}
	gp = m.G0
	w = gp - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	fr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fr | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fr | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19774704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+k))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(ae+dg))))
	bI = af&134217727 + gq
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(dh) <= uint32(bI) {
		goto a5
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	di = *(*int32)(unsafe.Add(a, uint32(gr+bI<<2)))
	if di <= -1 {
		goto a6
	}
	dj = 0
	dk = di
a7:
	if dj&1 == 0 {
		f = k
		r = dk
		goto i
	}
	a8 = Fn12722(m, 12)
	a = m.M
	if a8 != 0 {
		goto a8
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	gv = m.G0
	x = gv - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fs | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fs | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+32, b+136, af, dg<<8)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dj = gt
	dk = gs
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = k
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(gu)
	goto a9
aV:
	gC = m.G0
	z = gC - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bJ
	ft = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ft | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ft | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gB = m.G0
	ah = gB - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ah)
	Fn8594(m, 16780778, ah+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+40, b+136, aD, dl<<8)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dn = gz
	do = gy
	goto aX
ba:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = y
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(gA)
	goto ba
D:
	ba = f
	s = r
	goto C
bb:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(f) < uint32(bO) {
		goto bc
	}
	dy = f - bO
bd:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gW + dy
	goto a
be:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dv
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + dw
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(f) < uint32(bN) {
		goto bf
	}
	dx = f - bN
bg:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gV + dx
	goto a
aP:
	gU = m.G0
	ak = gU - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ak)
	Fn8594(m, 16780778, ak+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	gS = m.G0
	B = gS - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19774604
	gT = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(gT)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19774720
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+348)))
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if gL == 1 {
		goto bh
	}
	bL = int32(uint32(r&134217727) >> (uint(gM) % 32))
	if uint32(dq) <= uint32(bL) {
		goto bi
	}
	dr = gN + bL<<3
	aG = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if aG == 0 {
		goto bj
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ds+8))))
	if gO&2 != 0 {
		goto bk
	}
bh:
	dv = 0
bl:
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if gQ&1 != 0 {
		goto be
	}
	gR = m.G0
	aj = gR - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aj)
	Fn8594(m, 16780778, aj+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if gI&1 != 0 {
		goto bb
	}
	gJ = m.G0
	ai = gJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ai)
	Fn8594(m, 16780778, ai+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	dp = bK - f
	goto aR
aS:
	gH = m.G0
	A = gH - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	fu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = fu | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fu | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19774736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(gF)
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(gG)
	goto bm
bn:
	Fn8618(m, 0, 4, du, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8611(m, bL, dq, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bM = 13
	if uint32(aG) < uint32(bM) {
		goto bo
	}
	du = aG - bM
	if uint32(du) <= 3 {
		goto bn
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ds+21)))
	dv = gP
	goto bl
bj:
	dt = 0
	Fn8611(m, dt, dt, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8618(m, bM, aG, aG, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dx = bN - f
	goto bg
bc:
	dy = bO - f
	goto bd
bp:
	hl = m.G0
	E = hl - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	fv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = fv | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fv | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19774784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bY
	cU = bW
	goto f
F:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+348)))
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if hg == 1 {
		goto bq
	}
	bU = int32(uint32(dR&134217727) >> (uint(hh) % 32))
	if uint32(dS) <= uint32(bU) {
		goto br
	}
	dT = hi + bU<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if aJ == 0 {
		goto bs
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dU+8))))
	if hj&2 != 0 {
		goto bt
	}
bq:
	dX = 0
bu:
	bW = 1
	bX = dQ
	bY = dX
	goto j
aD:
	bT = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dP&134217728 == bT {
		bW = bT
		bX = bb
		bY = s
		goto j
	}
	dQ = bT
	dR = dP
	goto F
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bS
	goto a
bv:
	bd = Fn12722(m, 12)
	a = m.M
	if bd != 0 {
		goto bw
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	hd = m.G0
	al = hd - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(al))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(al)
	Fn8594(m, 16780778, al+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dz = bb - c
	goto ay
az:
	aH = c + -1
	if uint32(q) <= uint32(aH) {
		goto bp
	}
	dH = b + 24
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aH))))
	g6 = m.G0
	D = g6 - 16
	m.G0 = D
	dJ = dI & 255
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+dJ)+352)))
	bQ = s&134217727 + g7
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(dK) <= uint32(bQ) {
		goto bx
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dL = *(*int32)(unsafe.Add(a, uint32(g8+bQ<<2)))
	if dL <= -1 {
		goto by
	}
	dN = 0
	dO = dL
bz:
	*(*int32)(unsafe.Add(a, uint32(dH))) = dN
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dO
	m.G0 = D + 16
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hb&1 != 0 {
		goto bv
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR&134217728 != 0 {
		dQ = c
		dR = bR
		goto F
	}
	if bR&536870912 != 0 {
		goto bA
	}
	bW = 0
	bX = aH
	bY = s
	goto j
aA:
	Fn8611(m, bP, dD, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l1
	Fn11538(m, C, C+8, s, dC<<16|1)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	dF = g3
	dG = g2
	goto aC
bB:
	bS = bc
	goto k
aE:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 0
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(g5)
	goto bB
bx:
	Fn8611(m, bQ, dK, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l1
	dM = 8
	Fn11538(m, D, D+dM, s, dJ<<(uint(dM)%32))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(D)))
	dN = ha
	dO = g9
	goto bz
bA:
	aI = Fn12722(m, 12)
	a = m.M
	if aI != 0 {
		goto bC
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bS = aI
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aH
	*(*uint8)(unsafe.Add(a, uint32(aI)+1)) = uint8(dI)
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(hc)
	goto bD
bE:
	bS = bd
	goto k
bw:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(he)
	goto bE
bF:
	Fn8618(m, 0, 4, dW, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8611(m, bU, dS, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bV = 13
	if uint32(aJ) < uint32(bV) {
		goto bG
	}
	dW = aJ - bV
	if uint32(dW) <= 3 {
		goto bF
	}
	hk = *(*int32)(unsafe.Add(a, uint32(dU+21)))
	dX = hk
	goto bu
bs:
	dV = 0
	Fn8611(m, dV, dV, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8618(m, bV, aJ, aJ, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	hG = m.G0
	H = hG - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b5
	fy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = fy | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fy | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	cU = ca
	goto f
G:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	hB = *(*int32)(unsafe.Add(a, uint32(hA+348)))
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	hD = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if hB == 1 {
		goto bI
	}
	b8 = int32(uint32(d4&134217727) >> (uint(hC) % 32))
	if uint32(d5) <= uint32(b8) {
		goto bJ
	}
	d6 = hD + b8<<3
	aM = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if aM == 0 {
		goto bK
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(d7+8))))
	if hE&2 != 0 {
		goto bL
	}
bI:
	ea = 0
bM:
	ca = 1
	cb = ea
	cc = d3
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b7
	goto a
bN:
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ht+aK))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b4)+352)))
	b5 = Z&134217727 + hu
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(d0) <= uint32(b5) {
		goto bH
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	d1 = *(*int32)(unsafe.Add(a, uint32(hv+b5<<2)))
	if d1 <= -1 {
		goto bO
	}
	bf = d1
	b6 = 0
bP:
	if b6&1 == 0 {
		goto bQ
	}
	bg = Fn12722(m, 12)
	a = m.M
	if bg != 0 {
		goto bR
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hs = m.G0
	G = hs - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bZ
	fx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fx | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fx | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	b3 = 0
	if b1&134217728 == b3 {
		ca = b3
		cb = b0
		cc = b2
		goto l
	}
	d3 = b3
	d4 = b1
	goto G
aG:
	aK = c + -1
	if uint32(aK) < uint32(q) {
		goto bN
	}
	hr = m.G0
	F = hr - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aK
	fw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = fw | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = fw | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19774784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b, b+136, Z, dY<<16|1)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = ho
	b2 = hp
	goto aJ
bS:
	b7 = be
	goto m
aL:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 0
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(hq)
	goto bS
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	d2 = 8
	Fn11538(m, b+d2, b+136, Z, b4<<(uint(d2)%32))
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = hw
	b6 = hx
	goto bP
bQ:
	if bf&134217728 != 0 {
		d3 = c
		d4 = bf
		goto G
	}
	if bf&536870912 != 0 {
		goto bT
	}
	ca = 0
	cb = aK
	cc = b6
	goto l
bU:
	b7 = bg
	goto m
bR:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = c
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(hy)
	goto bU
bT:
	aL = Fn12722(m, 12)
	a = m.M
	if aL != 0 {
		goto bV
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	b7 = aL
	goto m
bV:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aK
	*(*uint8)(unsafe.Add(a, uint32(aL)+1)) = uint8(b4)
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(hz)
	goto bW
bX:
	Fn8618(m, 0, 4, d9, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8611(m, b8, d5, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	b9 = 13
	if uint32(aM) < uint32(b9) {
		goto bY
	}
	d9 = aM - b9
	if uint32(d9) <= 3 {
		goto bX
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d7+21)))
	ea = hF
	goto bM
bK:
	d8 = 0
	Fn8611(m, d8, d8, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn8618(m, b9, aM, aM, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if l == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cd
	hJ = 3
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hJ)
	ce = base.I32_wrap_i64(int64(uint64(c0)>>32))&-256 | eb&255
	cf = 8
	goto x
ae:
	if l == 0 {
		goto b0
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(eb)
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hI)
	ce = h
	cf = 4
	goto x
ac:
	ed = cd + -3
	goto ad
ab:
	if aN == 0 {
		c1 = fz
		c2 = by
		goto w
	}
	fA = base.I64_extend_i32_u(aN)
	c1 = by<<(uint(base.I64_extend_i32_u(64-aN))%64) | int64(uint64(fz)>>(uint(fA)%64))
	c2 = int64(uint64(by) >> (uint(fA) % 64))
	goto w
n:
	if c == h {
		goto b1
	}
	cj = h + -1
	hT = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if hT&1 == 0 {
		goto b2
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(cl) < uint32(ck) {
		goto b3
	}
	ek = cl - ck
b4:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = hU + ek
b2:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = cj
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = cj
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	el = c + 3
	if uint32(el) < uint32(c) {
		goto b5
	}
	em = el
b6:
	am = l1 + 352
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	n = cj
	an = aa
	ao = 0
	ap = c4
	aq = c4
b7:
	if 134217727 < uint32(an) {
		goto b8
	}
	if uint32(c) <= uint32(n) {
		goto b9
	}
	au = n
	t = an
	ab = ao
	ac = ap
	ad = aq
c:
	if au != c {
		n = au + -1
		an = t
		ao = ab
		ap = ac
		aq = ad
		goto b7
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if iq != 1 {
		goto ca
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(cs) {
		goto cb
	}
	eF = c - cs
cc:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = ir + eF
	if c != 0 {
		goto cd
	}
	eG = b + 80
	is = m.G0
	Q = is - 16
	m.G0 = Q
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	eH = it + 1
	ct = eH + t&134217727
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(eI) <= uint32(ct) {
		goto ce
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(iu+ct<<2)))
	if eJ <= -1 {
		goto cf
	}
	eK = 0
	eL = eJ
cg:
	*(*int32)(unsafe.Add(a, uint32(eG))) = eK
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = eL
	m.G0 = Q + 16
	ix = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ix&1 == 0 {
		goto ch
	}
	bp = Fn12722(m, 12)
	a = m.M
	if bp != 0 {
		goto ci
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if hL == 1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	goto e
P:
	aP = ci + 6
	goto t
cj:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+348))
	if !(uint32(hN) <= uint32(aO)) {
		aP = aO*6 + ci + 12
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	hO = m.G0
	bh = hO - 16
	m.G0 = bh
	eh = int32(1) << (uint(eg) % 32)
	if !(26 < uint32(eg&31)) {
		m.G0 = bh + 16
		aa = int32(int64(eh) | int64(int32(1073741824)))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = base.I64_extend_i32_u(eh)
	Fn8600(m, 20105300, 43, bh+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	ej = *(*int32)(unsafe.Add(a, uint32(hQ+aP<<2)))
	if -1 < ej {
		aa = ej
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11535(m, b+128, b+136, cg, aO, ch)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hR != -1 {
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aa = hS
	goto n
b1:
	if c != 0 {
		goto ck
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	e8 = i0 + 1
	cG = e8 + aa&134217727
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(cH) <= uint32(cG) {
		goto cl
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	e9 = *(*int32)(unsafe.Add(a, uint32(i1+cG<<2)))
	if e9 <= -1 {
		goto cm
	}
	cI = e9
	cJ = 0
cn:
	if cJ&1 == 0 {
		goto co
	}
	bu = Fn12722(m, 12)
	a = m.M
	if bu != 0 {
		goto cp
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	ek = ck - cl
	goto b4
b5:
	em = -1
	goto b6
cq:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(g) < uint32(cF) {
		goto cr
	}
	e7 = g - cF
cs:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = iZ + e7
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0))) = cC
	goto a
H:
	e0 = 1
	iV = *(*int32)(unsafe.Add(a, uint32(eo+348)))
	iW = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if iV == e0 {
		goto ct
	}
	cA = int32(uint32(eY&134217727) >> (uint(en) % 32))
	if uint32(e1) <= uint32(cA) {
		goto cu
	}
	e2 = iW + cA<<3
	aW = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if aW == 0 {
		goto cv
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(e3+8))))
	if iX&2 != 0 {
		goto cw
	}
ct:
	e6 = 0
cx:
	cC = e0
	cD = e6
	cE = eZ
	goto o
cy:
	iU = m.G0
	V = iU - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bs
	fN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = fN | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fN | base.I64_extend_i32_u(V+12)
	Fn8594(m, 16778292, V+16, 19774784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	iT = m.G0
	ax = iT - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ax))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ax)
	Fn8594(m, 16780778, ax+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	eX = 0
	cy = 4
	cz = 19774476
	iS = m.G0
	e = iS - 32
	m.G0 = e
	if uint32(at) < uint32(eX) {
		goto cB
	}
	if uint32(at) < uint32(cy) {
		goto cC
	}
	fK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fK | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fK | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	eW = 0
	iR = m.G0
	U = iR - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = eW
	fJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fJ | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fJ | base.I64_extend_i32_u(U+12)
	Fn8594(m, 16778292, U+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cx
	goto a
cE:
	bt = Fn12722(m, 12)
	a = m.M
	if bt != 0 {
		goto cF
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	iP = m.G0
	aw = iP - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aw))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aw)
	Fn8594(m, 16780778, aw+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	bs = c + -1
	if uint32(p) <= uint32(bs) {
		goto cy
	}
	eO = b + 88
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+bs))))
	iI = m.G0
	T = iI - 16
	m.G0 = T
	eQ = eP & 255
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eQ)+352)))
	cv = t&134217727 + iJ
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(eR) <= uint32(cv) {
		goto cG
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	eS = *(*int32)(unsafe.Add(a, uint32(iK+cv<<2)))
	if eS <= -1 {
		goto cH
	}
	eU = 0
	eV = eS
cI:
	*(*int32)(unsafe.Add(a, uint32(eO))) = eU
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eV
	m.G0 = T + 16
	iN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if iN&1 != 0 {
		goto cE
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cw&134217728 == 0 {
		goto cJ
	}
	eY = cw
	eZ = c
	goto H
ch:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if eN&134217728 == 0 {
		cC = ab
		cD = ac
		cE = ad
		goto o
	}
	eY = eN
	eZ = 0
	goto H
cK:
	iG = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if iG&1 != 0 {
		goto cq
	}
	iH = m.G0
	av = iH - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(av))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(av)
	Fn8594(m, 16780778, av+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	iB = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if iB != 1 {
		goto cz
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(g) < uint32(cu) {
		goto cM
	}
	eM = g - cu
cN:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = iC + eM
	if uint32(p) <= uint32(g) {
		goto cO
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+g))))
	aU = Fn12722(m, 12)
	a = m.M
	if aU != 0 {
		goto cP
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	iA = m.G0
	R = iA - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cq
	fH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fH | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fH | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	bq = 13
	br = 19772416
	iz = m.G0
	d = iz - 32
	m.G0 = d
	if uint32(i) < uint32(bq) {
		goto cS
	}
	if uint32(i) < uint32(i) {
		goto cT
	}
	bz = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bq) <= uint32(i) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bz | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint32(j) < 134217728 {
		au = g
		t = j
		ab = ao
		ac = ap
		ad = aq
		goto c
	}
	if j&268435456 != 0 {
		au = g
		t = j
		ab = ao
		ac = ap
		ad = aq
		goto c
	}
	if j&134217728 != 0 {
		goto cV
	}
	if j&1073741824 != 0 {
		goto cK
	}
	if j&536870912 != 0 {
		goto cL
	}
	ik = m.G0
	P = ik - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 19774604
	il = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(il)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19774720
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn11145(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if aT <= -1 {
		goto cW
	}
	g = N
	j = aT
	goto q
I:
	N = J
	aS = cm
	aT = bj
	goto d
cX:
	N = J + -2
	aS = bk
	aT = bl
	goto d
cY:
	N = J + -3
	aS = bl
	aT = bm
	goto d
cZ:
	N = J + -1
	aS = bj
	aT = bk
	goto d
b8:
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if h3 != 0 {
		goto c0
	}
	h4 = m.G0
	ar = h4 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ar)
	Fn8594(m, 16780778, ar+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	J = n
	cm = an
c1:
	bi = aQ + -3 + J
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bi+3))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(am+hV))))
	bj = *(*int32)(unsafe.Add(a, uint32(aR+(cm+hW)<<2)))
	if uint32(J) <= uint32(em) {
		goto I
	}
	if 134217728 <= uint32(bj) {
		goto I
	}
	eq = 2
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bi+eq))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(am+hX))))
	bk = *(*int32)(unsafe.Add(a, uint32(aR+(bj+hY)<<(uint(eq)%32))))
	if 134217727 < uint32(bk) {
		goto cZ
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi+1))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(am+hZ))))
	bl = *(*int32)(unsafe.Add(a, uint32(aR+(bk+h0)<<2)))
	if 134217727 < uint32(bl) {
		goto cX
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(am+h1))))
	bm = *(*int32)(unsafe.Add(a, uint32(aR+(bl+h2)<<2)))
	if 134217727 < uint32(bm) {
		goto cY
	}
	cn = J + -4
	if uint32(c) <= uint32(cn) {
		J = cn
		cm = bm
		goto c1
	}
	au = cn
	t = bm
	ab = ao
	ac = ap
	ad = aq
	goto c
c0:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = n
	if uint32(n) < uint32(p) {
		goto c2
	}
	h5 = m.G0
	K = h5 - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = n
	fC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fC | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fC | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19774704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+n))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(am+er))))
	co = an&134217727 + h6
	es = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(es) <= uint32(co) {
		goto c3
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	et = *(*int32)(unsafe.Add(a, uint32(h7+co<<2)))
	if et <= -1 {
		goto c4
	}
	eu = et
	ev = 0
c5:
	if ev&1 == 0 {
		goto c6
	}
	bn = Fn12722(m, 12)
	a = m.M
	if bn != 0 {
		goto c7
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	ib = m.G0
	L = ib - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = co
	fD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fD | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fD | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+96, b+136, an, er<<8)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = h8
	ev = h9
	goto c5
c6:
	g = n
	j = eu
	goto q
c8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	goto a
c7:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = n
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(ia)
	goto c8
cW:
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ic != 1 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = N
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+N))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(am+ew))))
	cp = aS + id
	if uint32(ep) <= uint32(cp) {
		goto da
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aR+cp<<2)))
	if ex <= -1 {
		goto db
	}
	ey = 0
	ez = ex
dc:
	if ey != 1 {
		g = N
		j = ez
		goto q
	}
	bo = Fn12722(m, 12)
	a = m.M
	if bo != 0 {
		goto dd
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	ij = m.G0
	O = ij - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cp
	fE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fE | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fE | base.I64_extend_i32_u(O+12)
	Fn8594(m, 16778292, O+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	ii = m.G0
	as = ii - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(as))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(as)
	Fn8594(m, 16780778, as+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+104, b+136, aS, ew<<8)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ey = ig
	ez = ie
	goto dc
de:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	goto a
dd:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = N
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(ih)
	goto de
cV:
	eA = 0
	im = *(*int32)(unsafe.Add(a, uint32(eo+348)))
	if im == 1 {
		cr = eA
		goto J
	}
	cq = int32(uint32(j&134217727) >> (uint(en&31) % 32))
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(eB) <= uint32(cq) {
		goto cQ
	}
	in = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	eC = in + cq<<3
	i = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if i == 0 {
		goto cD
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+8)))
	if io&2 == 0 {
		cr = eA
		goto J
	}
	if uint32(i) < 13 {
		goto cR
	}
	at = i + -13
	if uint32(at) <= 3 {
		goto cA
	}
	ip = *(*int32)(unsafe.Add(a, uint32(eD)+21))
	cr = ip
J:
	eE = 1
	au = g
	t = j
	ab = eE
	ac = cr
	ad = g + eE
	goto c
cb:
	eF = cs - c
	goto cc
ce:
	Fn8611(m, ct, eI, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l1
	Fn11538(m, Q, Q+8, t, eH<<16|1)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(Q)))
	eK = iw
	eL = iv
	goto cg
df:
	cx = bp
	goto p
ci:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 0
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(iy)
	goto df
cU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bz | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	fG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fG | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fG | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	fF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fF | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fF | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	eM = cu - g
	goto cN
cO:
	iF = m.G0
	S = iF - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	fI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fI | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fI | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19774736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	goto a
cP:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(iD)
	iE = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(iE)
	goto dg
cG:
	Fn8611(m, cv, eR, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l1
	eT = 8
	Fn11538(m, T, T+eT, t, eQ<<(uint(eT)%32))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(T)))
	eU = iM
	eV = iL
	goto cI
cJ:
	if cw&536870912 == 0 {
		cC = ab
		cD = ac
		cE = ad
		goto o
	}
	aV = Fn12722(m, 12)
	a = m.M
	if aV != 0 {
		goto dh
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	cx = aV
	goto p
dh:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bs
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(eP)
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(iO)
	goto di
dj:
	cx = bt
	goto p
cF:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = c
	iQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(iQ)
	goto dj
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	fM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fM | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fM | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	fL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fL | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fL | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn8618(m, 0, 4, e5, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn8611(m, cA, e1, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cB = 13
	if uint32(aW) < uint32(cB) {
		goto dl
	}
	e5 = aW - cB
	if uint32(e5) <= 3 {
		goto dk
	}
	iY = *(*int32)(unsafe.Add(a, uint32(e3+21)))
	e6 = iY
	goto cx
cv:
	e4 = 0
	Fn8611(m, e4, e4, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn8618(m, cB, aW, aW, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	e7 = cF - g
	goto cs
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cT
	cU = cR
	goto f
K:
	fe = 1
	je = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	jf = *(*int32)(unsafe.Add(a, uint32(je+348)))
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	jh = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if jf == fe {
		goto dm
	}
	cP = int32(uint32(fd&134217727) >> (uint(jg) % 32))
	if uint32(ff) <= uint32(cP) {
		goto dn
	}
	fg = jh + cP<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if aZ == 0 {
		goto do
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fh+8))))
	if ji&2 != 0 {
		goto dp
	}
dm:
	fk = 0
dq:
	cR = fe
	cS = fc
	cT = fk
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cO
	goto a
dr:
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i7+aX))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cL)+352)))
	cM = aa&134217727 + i8
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(fa) <= uint32(cM) {
		goto Z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	fb = *(*int32)(unsafe.Add(a, uint32(i9+cM<<2)))
	if fb <= -1 {
		goto ds
	}
	bv = fb
	cN = 0
dt:
	if cN&1 == 0 {
		goto du
	}
	bw = Fn12722(m, 12)
	a = m.M
	if bw != 0 {
		goto dv
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	i6 = m.G0
	X = i6 - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cG
	fP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = fP | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = fP | base.I64_extend_i32_u(X+12)
	Fn8594(m, 16778292, X+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	cK = 0
	if cI&134217728 == cK {
		cR = cK
		cS = cH
		cT = cJ
		goto r
	}
	fc = cK
	fd = cI
	goto K
ck:
	aX = c + -1
	if uint32(aX) < uint32(p) {
		goto dr
	}
	i5 = m.G0
	W = i5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aX
	fO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = fO | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = fO | base.I64_extend_i32_u(W+12)
	Fn8594(m, 16778292, W+16, 19774784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+64, b+136, aa, e8<<16|1)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = i2
	cJ = i3
	goto cn
dw:
	cO = bu
	goto s
cp:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 0
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(i4)
	goto dw
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn11538(m, b+72, b+136, aa, cL<<8)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = ja
	cN = jb
	goto dt
du:
	if bv&134217728 != 0 {
		fc = c
		fd = bv
		goto K
	}
	if bv&536870912 != 0 {
		goto dx
	}
	cR = 0
	cS = aX
	cT = cN
	goto r
dy:
	cO = bw
	goto s
dv:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c
	jc = 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(jc)
	goto dy
dx:
	aY = Fn12722(m, 12)
	a = m.M
	if aY != 0 {
		goto dz
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	cO = aY
	goto s
dz:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aX
	*(*uint8)(unsafe.Add(a, uint32(aY)+1)) = uint8(cL)
	jd = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(jd)
	goto dA
dB:
	Fn8618(m, 0, 4, fj, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn8611(m, cP, ff, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	cQ = 13
	if uint32(aZ) < uint32(cQ) {
		goto dC
	}
	fj = aZ - cQ
	if uint32(fj) <= 3 {
		goto dB
	}
	jj = *(*int32)(unsafe.Add(a, uint32(fh+21)))
	fk = jj
	goto dq
do:
	fi = 0
	Fn8611(m, fi, fi, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	Fn8618(m, cQ, aZ, aZ, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if o == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cV
	jn = 3
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jn)
	cW = base.I32_wrap_i64(int64(uint64(c3)>>32))&-256 | fl&255
	cX = 8
	goto u
X:
	if o == 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fl)
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jm)
	cW = h
	cX = 4
	goto u
V:
	fn = cV + -3
	goto W
}
func Fn12073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, kw, b, ew, kx, bB, ex, A, ky, U, bC, kz, bD, r, bE, ey int32
	var kA, ez, eA, kB, kC, kD, kE, kF, kG, kH, bF, kI, kJ, l, i, V int32
	var B, eB, kK, n, kL, kM, kN, kO, eC, kP, kQ, eD, kR, kS, kT, W int32
	var X, eE, kU, kV, kW, bG, eF, eG, eH, eI, Y, eJ, eK, kX, bH, eL int32
	var eM, eN, bI, eO, eP, kY, bJ, eQ, eR, eS, bK, eT, kZ, bL, eU, eV int32
	var bM, eW, eX, k0, k1, eY, eZ, k2, e0, k3, e1, bN, Z, bO, F, L int32
	var bP, bQ, e2, e3, e4, e5, k4, bR, e6, e7, e8, bS, bT, aa, e9, fa int32
	var ab, k5, bU, fb, fc, fd, k6, k7, bV, bW, fe, k8, bX, ff, k9, la int32
	var p, fg, lb, lc, fh, ld, fi, le, fj, lf, fk, fl, lg, g, lh, li int32
	var lj, e, C, ac, lk, ll, lm, fm, ln, lo, fn, lp, lq, lr, fo, ls int32
	var lt, fp, lu, fq, lv, fr, lw, lx, ly, bY, bZ, b0, b1, b2, b3, lz int32
	var lA, lB, G, lC, lD, lE, s, ad, h, lF, f, D, ae, lG, lH, lI int32
	var fs, lJ, lK, ft, lL, lM, lN, fu, lO, lP, fv, lQ, fw, lR, fx, lS int32
	var lT, lU, fy, lV, c, d, b4, t, af, ag, ah, fz, fA, ai, aj, fB int32
	var fC, lW, fD, fE, b5, b6, b7, b8, fF, fG, fH, fI, fJ, ak, fK, b9 int32
	var fL, fM, lX, ca, cb, cc, cd, ce, fN, fO, fP, fQ, fR, al, fS, cf int32
	var fT, fU, lY, cg, ch, ci, cj, ck, fV, fW, fX, fY, fZ, am, f0, cl int32
	var f1, f2, f3, lZ, cm, cn, co, cp, cq, f4, f5, f6, f7, f8, an, f9 int32
	var cr, ga, gb, l3, cs, ct, cu, cv, cw, gc, gd, ge, gf, gg, ao, gh int32
	var cx, gi, gj, l4, cy, cz, cA, cB, cC, gk, gl, gm, gn, gp, ap, gq int32
	var cD, gr, gs, l5, cE, cF, cG, cH, cI, gt, gu, gv, gw, gx, aq, gy int32
	var gz, ar, l6, cJ, cK, cL, cM, cN, gA, gB, gC, gD, gE, cO, gF, H int32
	var gG, as, gH, at, gI, au, gJ, av, aw, ax, gK, gL, gM, ay, az, gN int32
	var gO, cP, gP, gQ, gR, gS, aA, aB, gT, gU, l7, l8, gV, l9, q, k int32
	var gW, ma, cQ, u, aC, aD, aE, gX, gY, aF, aG, gZ, g0, mb, g1, g2 int32
	var cR, cS, cT, cU, g3, g4, g5, g6, g7, aH, g8, cV, g9, ha, mc, cW int32
	var cX, cY, cZ, c0, hb, hc, hd, he, hf, aI, hg, c1, hh, hi, md, c2 int32
	var c3, c4, c5, c6, hj, hk, hl, hm, hn, aJ, ho, c7, hp, hq, me, c8 int32
	var c9, da, db, dc, hr, hs, ht, hu, hv, aK, hw, dd, hx, hy, mf, de int32
	var df, dg, dh, di, hz, hA, hB, hC, hD, aL, hE, dj, hF, hG, mg, dk int32
	var dl, dm, dn, do, hH, hI, hJ, hK, hL, aM, hM, dp, hN, hO, mh, dq int32
	var dr, ds, dt, du, hP, hQ, hR, hS, hT, aN, hU, dv, hV, hW, mi, dw int32
	var dx, dy, dz, dA, hX, hY, hZ, h0, h1, aO, h2, h3, aP, mj, dB, dC int32
	var dD, dE, dF, h4, h5, h6, h7, h8, dG, h9, I, ia, aQ, ib, aR, ic int32
	var aS, id, aT, aU, aV, ie, ig, ih, aW, aX, ii, ij, dH, ik, il, im int32
	var in, aY, aZ, io, ip, mk, ml, J, N, mm, mn, mo, iq, a0, dI, a1 int32
	var mp, mq, mr, ir, ms, dJ, mt, mu, mv, mw, is, a2, v, it, iu, O int32
	var iv, a3, iw, a4, ix, a5, a6, a7, iy, iz, iA, a8, a9, iB, iC, dK int32
	var iD, iE, iF, iG, ba, bb, iH, iI, dL, iJ, dM, mx, w, my, bc, mz int32
	var bd, be, iK, mA, mB, iL, mC, mD, iM, iN, iO, mE, bf, mF, E, dN int32
	var iP, dO, iQ, mG, iR, dP, dQ, mH, mI, mJ, mK, mL, dR, mM, mN, iS int32
	var iT, iU, dS, iV, iW, dT, iX, iY, mO, dU, iZ, dV, dW, dX, dY, i0 int32
	var i1, i2, i3, i4, bg, i5, dZ, i6, i7, mP, d0, i8, d1, d2, d3, d4 int32
	var i9, ja, jb, jc, jd, bh, je, d5, jf, jg, mQ, d6, jh, d7, d8, d9 int32
	var ea, ji, jj, jk, jl, jm, bi, jn, eb, jo, jp, mR, ec, jq, ed, ee int32
	var ef, eg, jr, js, jt, ju, jv, bj, jw, eh, jx, jy, mS, ei, jz, ej int32
	var ek, el, em, jA, jB, jC, jD, jE, bk, jF, bl, bm, mT, jG, jH, en int32
	var eo, ep, eq, jI, jJ, jK, jL, jM, er, jN, bn, bo, mU, P, mV, mW int32
	var jO, mX, Q, jP, bp, jQ, bq, jR, br, bs, bt, jS, jT, jU, bu, bv int32
	var jV, jW, es, jX, jY, jZ, j0, bw, bx, j1, j2, mY, mZ, o, m0, j int32
	var et, by, m1, m2, j3, j4, j5, R, bz, S, T, m3, m4, m5, eu, m6 int32
	var m7, j6, ev, bA, j7, m8, j8, m9, na, j9, nb, nc, x int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, ka, y, kb, kc, kd, ke, kf, kg, kh, ki, kj, z, kk int64
	var kl, km, kn, ko, kp, kq, kr, nw, nx, ny, nz, nA, nB, nC, nD, nE int64
	var nF, nG, nH, nI, nJ, nK, nL, ks, kt, ku, nM, nN, nO, nP, nQ, nR int64
	var nS, kv, nT, nU, nV, nW, nX int64
	K = 0
	kw = m.G0
	b = kw - 144
	m.G0 = b
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+20)))
	if kx == K {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bB < 0 {
		goto ah
	}
	ex = 2
ai:
	switch ex {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if uint32(r) < 128 {
		goto al
	}
	bE = r&63 | -128
	ey = int32(uint32(r) >> 6)
	if 2048 <= uint32(r) {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(bE)
	kA = ey | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(kA)
	s = 2
l:
	ad = Fn12723(m, s)
	a = m.M
	if ad == 0 {
		goto an
	}
	if s == 0 {
		goto ao
	}
	base.MemoryCopy(m, ad, b+112, s)
ao:
	h = b + 68
	lF = m.G0
	f = lF - 32
	m.G0 = f
	Fn12116(m, f+8, ad, s)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae != 2 {
		fs = ae
		goto ap
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if lG == 26211 {
		goto g
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if lH == 25459 {
		goto g
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if lI == 25452 {
		goto g
	}
	fs = 2
ap:
	Fn12117(m, f+20, D, fs)
	a = m.M
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if lJ != 1 {
		goto aq
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(lK)
c:
	lU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lU != 0 {
		goto r
	}
s:
	m.G0 = f + 32
	Fn12726(m, ad)
	a = m.M
d:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fy != -1 {
		goto ar
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
a:
	o = b + 8
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = l2 + 28
	by = b + 48
	m1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if m1 != -1 {
		goto as
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	switch m2 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	}
	if j != 0 {
		goto av
	}
	S = 1
	T = 3
h:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(T)
	nO = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(et)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(et)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = nQ
aw:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if m3 != -1 {
		goto t
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+52)))
	eu = b + 12
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+16)))
	if m6&1 == 0 {
		goto u
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if m7 != 0 {
		goto u
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j6 == 0 {
		goto ax
	}
	ev = 4
	bA = 0
ay:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(j7) <= uint32(bA) {
		goto az
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j8 = m8 + ev
	m9 = *(*int32)(unsafe.Add(a, uint32(j8+-4)))
	na = *(*int32)(unsafe.Add(a, uint32(j8)))
	Fn11587(m, m9, na, eu)
	a = m.M
	j9 = bA + 1
	if j6 != j9 {
		ev = ev + 8
		bA = j9
		goto ay
	}
ax:
	Fn11583(m, eu)
	a = m.M
	nb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nb)
u:
	if (base.B2i32(-1 < bB)&base.B2i32(m4 == 2)^m5)&1 == 0 {
		goto t
	}
	Fn12082(m, eu)
	a = m.M
t:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nX
aA:
	m.G0 = b + 144
	return
v:
	iV = 1
	if uint32(iV) < uint32(dS) {
		goto aB
	}
	iW = iV
aC:
	if 0 < iW {
		goto aD
	}
	dT = 18
aE:
	iX = dT | 9
	iY = iX << 4
	mO = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[120])))
	dU = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[121])))
	iZ = 14
	if uint32(dU) < uint32(iZ) {
		goto aF
	}
	dV = iZ
aG:
	dW = 0
	if dV == dW {
		bg = dW
		goto w
	}
	dX = mO
	dY = d
	i0 = dV
aH:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 != i2 {
		goto aI
	}
	i3 = 1
	i4 = i0 + -1
	if i4 != 0 {
		dX = dX + i3
		dY = dY + i3
		i0 = i4
		goto aH
	}
	bg = dW
w:
	if bg != 0 {
		goto aJ
	}
	i5 = dU + -14
aK:
	if 0 < i5 {
		goto aL
	}
	dZ = iX
aM:
	i6 = dZ + 5
	i7 = i6 << 4
	mP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[120])))
	d0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[121])))
	i8 = 14
	if uint32(d0) < uint32(i8) {
		goto aN
	}
	d1 = i8
aO:
	d2 = 0
	if d1 == d2 {
		bh = d2
		goto x
	}
	d3 = mP
	d4 = d
	i9 = d1
aP:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if ja != jb {
		goto aQ
	}
	jc = 1
	jd = i9 + -1
	if jd != 0 {
		d3 = d3 + jc
		d4 = d4 + jc
		i9 = jd
		goto aP
	}
	bh = d2
x:
	if bh != 0 {
		goto aR
	}
	je = d0 + -14
aS:
	if 0 < je {
		goto aT
	}
	d5 = i6
aU:
	jf = d5 + 2
	jg = jf << 4
	mQ = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[120])))
	d6 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[121])))
	jh = 14
	if uint32(d6) < uint32(jh) {
		goto aV
	}
	d7 = jh
aW:
	d8 = 0
	if d7 == d8 {
		bi = d8
		goto y
	}
	d9 = mQ
	ea = d
	ji = d7
aX:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if jj != jk {
		goto aY
	}
	jl = 1
	jm = ji + -1
	if jm != 0 {
		d9 = d9 + jl
		ea = ea + jl
		ji = jm
		goto aX
	}
	bi = d8
y:
	if bi != 0 {
		goto aZ
	}
	jn = d6 + -14
a0:
	if 0 < jn {
		goto a1
	}
	eb = jf
a2:
	jo = eb + 1
	jp = jo << 4
	mR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[120])))
	ec = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[121])))
	jq = 14
	if uint32(ec) < uint32(jq) {
		goto a3
	}
	ed = jq
a4:
	ee = 0
	if ed == ee {
		bj = ee
		goto z
	}
	ef = mR
	eg = d
	jr = ed
a5:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if js != jt {
		goto a6
	}
	ju = 1
	jv = jr + -1
	if jv != 0 {
		ef = ef + ju
		eg = eg + ju
		jr = jv
		goto a5
	}
	bj = ee
z:
	if bj != 0 {
		goto a7
	}
	jw = ec + -14
a8:
	if 0 < jw {
		goto a9
	}
	eh = jo
ba:
	jx = eh + 1
	jy = jx << 4
	mS = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[120])))
	ei = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[121])))
	jz = 14
	if uint32(ei) < uint32(jz) {
		goto bb
	}
	ej = jz
bc:
	ek = 0
	if ej == ek {
		bk = ek
		goto A
	}
	el = mS
	em = d
	jA = ej
bd:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if jB != jC {
		goto be
	}
	jD = 1
	jE = jA + -1
	if jE != 0 {
		el = el + jD
		em = em + jD
		jA = jE
		goto bd
	}
	bk = ek
A:
	if bk != 0 {
		goto bf
	}
	jF = ei + -14
bg:
	if 0 < jF {
		goto bh
	}
	bl = jx
bi:
	bm = bl << 4
	mT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	jH = 14
	if uint32(jG) < uint32(jH) {
		goto bj
	}
	en = jH
bk:
	eo = 0
	if en == eo {
		er = eo
		goto B
	}
	ep = mT
	eq = d
	jI = en
bl:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if jJ != jK {
		goto bm
	}
	jL = 1
	jM = jI + -1
	if jM != 0 {
		ep = ep + jL
		eq = eq + jL
		jI = jM
		goto bl
	}
	er = eo
B:
	if er != 0 {
		goto C
	}
	ku = base.I64_extend_i32_u(bl)
	if base.I32_wrap_i64(int64(base.Ui64(int64(8384))>>(uint(ku)%64)))&1 == 0 {
		goto C
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[123])))
	bo = bn << 3
	mU = m.G0
	P = mU - 16
	m.G0 = P
	if 4 <= uint32(bo) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	mV = Fn12730(m, P+12, 4, bo)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if mV != 0 {
		goto bo
	}
	jO = mW
bp:
	Q = jO
bq:
	m.G0 = P + 16
	if Q == 0 {
		goto br
	}
	switch bl + -13 {
	case 0, 14:
		jX = 0
		goto bs
	default:
	}
	jP = 0
	bp = jP
	jQ = jP
bt:
	bq = Q + bp
	jR = 4
	br = jN + bp
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(br+jR)))
	if uint32(bt) < uint32(bs) {
		goto bu
	}
	jS = bt
bv:
	*(*int32)(unsafe.Add(a, uint32(bq+jR))) = jS
	if uint32(bs) < uint32(bt) {
		goto bw
	}
	jT = bt
bx:
	*(*int32)(unsafe.Add(a, uint32(bq))) = jT
	jU = 12
	bu = *(*int32)(unsafe.Add(a, uint32(br+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(br+jU)))
	if uint32(bv) < uint32(bu) {
		goto by
	}
	jV = bv
bz:
	*(*int32)(unsafe.Add(a, uint32(bq+jU))) = jV
	if uint32(bu) < uint32(bv) {
		goto bA
	}
	jW = bv
bB:
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = jW
	es = jQ + 2
	if bn&-2 != es {
		bp = bp + 16
		jQ = es
		goto bt
	}
	if int64(1)<<(uint(ku)%64)&31705813294 != 0 {
		goto bC
	}
	jX = es
bs:
	jY = jX << 3
	jZ = Q + jY
	j0 = jN + jY
	bw = *(*int32)(unsafe.Add(a, uint32(j0)))
	bx = *(*int32)(unsafe.Add(a, uint32(j0+4)))
	if uint32(bx) < uint32(bw) {
		goto bD
	}
	j1 = bx
bE:
	*(*int32)(unsafe.Add(a, uint32(jZ)+4)) = j1
	if uint32(bw) < uint32(bx) {
		goto bF
	}
	j2 = bx
bG:
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j2
bC:
	mY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(mY)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	Fn11583(m, b+68)
	a = m.M
	nM = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nN
	goto a
D:
	if uint64(ks) < uint64(kt) {
		goto bH
	}
	iU = 1
bI:
	dS = iU
	goto v
bJ:
	Fn8571(m, 4, iu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8571(m, 4, ia)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8571(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn8571(m, 4, gG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8571(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8571(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(G)
	lC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if lC != 0 {
		lD = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn12726(m, lD)
		a = m.M
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if lE == 0 {
		goto d
	}
	Fn12726(m, bF)
	a = m.M
	goto d
i:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	G = lB
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	lz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if lz != 0 {
		Fn12726(m, b1)
		a = m.M
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if lA == 0 {
		goto d
	}
	Fn12726(m, bF)
	a = m.M
	goto d
al:
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(r)
	s = 1
	goto l
bO:
	Fn8571(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	g = b + 68
	lh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	li = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	lj = m.G0
	e = lj - 32
	m.G0 = e
	Fn12116(m, e+8, lh, li)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac != 2 {
		fm = ac
		goto bP
	}
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if lk == 26211 {
		goto j
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ll == 25459 {
		goto j
	}
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if lm == 25452 {
		goto j
	}
	fm = 2
bP:
	Fn12117(m, e+20, C, fm)
	a = m.M
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ln != 1 {
		goto bQ
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(lo)
e:
	ly = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ly != 0 {
		goto E
	}
F:
	m.G0 = e + 32
	goto d
ak:
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12116(m, b+88, kG, kH)
	a = m.M
	Fn12116(m, b+100, kF, kE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn12117(m, b+112, bF, kI)
	a = m.M
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if kJ == 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l != 0 {
		goto bR
	}
	G = 0
	goto b
ag:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto bS
	}
	bC = 1
G:
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bD = l2 + 28
	nd = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nf
	goto aA
ah:
	ex = bB ^ -2147483648
	goto ai
bS:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = Fn12723(m, A)
	a = m.M
	if U == 0 {
		goto bO
	}
	if A == 0 {
		bC = U
		goto G
	}
	base.MemoryCopy(m, U, ky, A)
	bC = U
	goto G
am:
	ez = int32(uint32(r) >> 12)
	eA = ey&63 | -128
	if !(65535 < uint32(r)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(bE)
		*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(eA)
		kB = ez | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(kB)
		s = 3
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(eA)
	kC = ez&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(kC)
	kD = int32(uint32(r)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(kD)
	s = 4
	goto l
bR:
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch i + -6 {
	case 0:
		goto bT
	default:
	case 10:
		goto bU
	}
H:
	bG = b + 112
	eF = 6
	if uint32(i) < uint32(eF) {
		goto bV
	}
	eG = eF
bW:
	eH = Fn12675(m, 19780556, l, eG)
	a = m.M
	if eH != 0 {
		goto bX
	}
	eI = 6 - i
bY:
	if 0 < eI {
		goto bZ
	}
	Y = 3
b0:
	eJ = Y + 2
	eK = eJ << 4
	kX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[124])))
	bH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[125])))
	if uint32(bH) < uint32(i) {
		goto b1
	}
	eL = i
b2:
	eM = Fn12675(m, kX, l, eL)
	a = m.M
	if eM != 0 {
		goto b3
	}
	eN = bH - i
b4:
	if 0 < eN {
		goto b5
	}
	bI = eJ
b6:
	eO = bI + 1
	eP = eO << 4
	kY = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[124])))
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[125])))
	if uint32(bJ) < uint32(i) {
		goto b7
	}
	eQ = i
b8:
	eR = Fn12675(m, kY, l, eQ)
	a = m.M
	if eR != 0 {
		goto b9
	}
	eS = bJ - i
ca:
	if 0 < eS {
		goto cb
	}
	bK = eO
cc:
	eT = bK << 4
	kZ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[124])))
	bL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[125])))
	if uint32(bL) < uint32(i) {
		goto cd
	}
	eU = i
ce:
	eV = Fn12675(m, kZ, l, eU)
	a = m.M
	if eV != 0 {
		goto cf
	}
	bM = bL - i
cg:
	if bM != 0 {
		eY = Y
		eZ = 0
		goto ch
	}
	eW = int32(uint32(bM)>>31) + bK
	if 6 < uint32(eW) {
		goto ci
	}
	eX = eW << 4
	k0 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[126])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[127])))
	eY = k0
	eZ = k1
ch:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = eZ
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(k2)
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if k3 != 0 {
		goto i
	}
	e1 = 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		G = e1
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = 0
	switch Z {
	case 0:
		bV = L
		bW = L
		goto I
	case 1:
		aa = L
		e9 = L
		goto cj
	default:
	}
	bP = 0
	bQ = Z
ck:
	e2 = int32(uint32(bQ) >> 1)
	e3 = e2 + bP
	e4 = 4
	e5 = bN + e3<<(uint(e4)%32)
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bR = *(*int32)(unsafe.Add(a, uint32(e5+e4)))
	if uint32(bR) < uint32(F) {
		goto cl
	}
	e6 = F
cm:
	e7 = Fn12675(m, k4, bO, e6)
	a = m.M
	if e7 != 0 {
		goto cn
	}
	e8 = bR - F
co:
	if 0 < e8 {
		goto cp
	}
	bS = e3
cq:
	bT = bQ - e2
	if 1 < uint32(bT) {
		bP = bS
		bQ = bT
		goto ck
	}
	aa = bS
	e9 = bT
cj:
	fa = 4
	ab = bN + aa<<(uint(fa)%32)
	k5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = *(*int32)(unsafe.Add(a, uint32(ab+fa)))
	if uint32(bU) < uint32(F) {
		goto cr
	}
	fb = F
cs:
	fc = Fn12675(m, k5, bO, fb)
	a = m.M
	if fc != 0 {
		goto ct
	}
	fd = bU - F
cu:
	if fd != 0 {
		bV = L
		bW = e9
		goto I
	}
	if uint32(Z) <= uint32(aa) {
		goto cv
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bV = k7
	bW = k6
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if fe == 0 {
		G = e1
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = 3
	bZ = l
	b0 = i
	b1 = bO
	b2 = fe
	b3 = k8
	goto m
cw:
	fk = 1
	fl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fl == 0 {
		G = fk
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bY = fk
	bZ = fl
	b0 = lg
	b1 = B
	b2 = K
	b3 = K
	goto m
cx:
	bX = b + 112
	ff = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	la = m.G0
	p = la - 32
	m.G0 = p
	Fn12119(m, p+20, 19780556, 6)
	a = m.M
	fg = 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if lb != fg {
		goto cy
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+21)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+1)) = uint8(lc)
	fi = fg
cz:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fi)
	m.G0 = p + 32
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if le != 0 {
		goto i
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fj == 0 {
		goto cA
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bY = 2
	bZ = fj
	b0 = lf
	b1 = ff
	b2 = K
	b3 = K
	goto m
bT:
	kV = *(*int32)(unsafe.Add(a, uint32(l)))
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	if kV^1769104211|(kW^29808) == 0 {
		goto cx
	}
	goto H
bU:
	ng = *(*int64)(unsafe.Add(a, uint32(l)))
	nh = *(*int64)(unsafe.Add(a, uint32(l+8)))
	if ng^6875977875043804487|(nh^8751179515808735555) != 0 {
		goto H
	}
	V = b + 112
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kK = m.G0
	n = kK - 32
	m.G0 = n
	switch eB + -3 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	case 5:
		goto cD
	}
n:
	Fn12119(m, n+20, 19780540, 16)
	a = m.M
	eC = 1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if kP != eC {
		goto cE
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(kQ)
	eE = eC
cF:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(eE)
	m.G0 = n + 32
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if kU == 0 {
		goto cw
	}
	goto i
cG:
	Fn8624(m, 19830872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	eE = 0
	goto cF
cC:
	kN = *(*int32)(unsafe.Add(a, uint32(B)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	if kN^1768125281|(kO^105) != 0 {
		goto n
	}
	W = 19830888
	X = 5
	goto k
cD:
	ni = *(*int64)(unsafe.Add(a, uint32(B)))
	if ni != 7234309766870430561 {
		goto n
	}
	W = 19830893
	X = 8
	goto k
cB:
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if (kL^28257|(kM^121))&65535 != 0 {
		goto n
	}
	W = 19830901
	X = 3
	goto k
cE:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if eD == 0 {
		goto cG
	}
	kR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Fn12120(m, n+8, eD, kR, B, eB)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = kT
	X = kS
	goto k
bV:
	eG = i
	goto bW
bX:
	eI = eH
	goto bY
bZ:
	Y = 0
	goto b0
b1:
	eL = bH
	goto b2
b3:
	eN = eM
	goto b4
b5:
	bI = Y
	goto b6
ci:
	e0 = 7
	Fn8611(m, e0, e0, 19951276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	eQ = bJ
	goto b8
b9:
	eS = eR
	goto ca
cb:
	bK = bI
	goto cc
cd:
	eU = bL
	goto ce
cf:
	bM = eV
	goto cg
cv:
	Fn8611(m, aa, Z, 19830852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	e6 = bR
	goto cm
cn:
	e8 = e7
	goto co
cp:
	bS = bP
	goto cq
cr:
	fb = bU
	goto cs
ct:
	fd = fc
	goto cu
cH:
	Fn8624(m, 19830904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if fh == 0 {
		goto cH
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)+28))
	Fn12120(m, p+8, fh, ld, ff, k9)
	a = m.M
	nj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(bX)+4)) = nj
	fi = 0
	goto cz
cA:
	G = 1
	goto b
E:
	Fn12725(m, C)
	a = m.M
	goto F
cI:
	Fn8624(m, 19830904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn12118(m, e+20, C, ac)
	a = m.M
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if lq == 0 {
		goto cJ
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(lr)
	goto e
bQ:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fn == 0 {
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto e
cJ:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fo != 0 {
		ls = *(*int32)(unsafe.Add(a, uint32(e)+28))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = ls
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = fo
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto e
	}
	Fn12119(m, e+20, 19780556, 6)
	a = m.M
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if lt != 0 {
		goto cK
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fp == 0 {
		goto cI
	}
	lu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn12120(m, e, fp, lu, C, ac)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if fq == 0 {
		goto cL
	}
	lv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lv
	goto e
cK:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(lx)
	goto e
cL:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fr)
	lw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if lw == fr {
		goto F
	}
	goto E
r:
	Fn12725(m, D)
	a = m.M
	goto s
cM:
	Fn8624(m, 19830904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn12118(m, f+20, D, ae)
	a = m.M
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if lM == 0 {
		goto cN
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(lN)
	goto c
aq:
	ft = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ft == 0 {
		goto g
	}
	lL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = lL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto c
cN:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fu != 0 {
		lO = *(*int32)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = lO
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = fu
		*(*int32)(unsafe.Add(a, uint32(h))) = 1
		goto c
	}
	Fn12119(m, f+20, 19780556, 6)
	a = m.M
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if lP != 0 {
		goto cO
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fv == 0 {
		goto cM
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn12120(m, f, fv, lQ, D, ae)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if fw == 0 {
		goto cP
	}
	lR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = lR
	goto c
cO:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(lT)
	goto c
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fx)
	lS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lS == fx {
		goto s
	}
	goto r
ar:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch fy {
	default:
	case 1:
		goto cQ
	case 2:
		goto cR
	case 3:
		goto cS
	}
	switch c + -11 {
	case 0:
		goto cT
	default:
	case 3:
		goto cU
	}
J:
	fE = 11
	if uint32(c) < uint32(fE) {
		goto cV
	}
	b5 = fE
cW:
	b6 = 0
	if b5 == b6 {
		ak = b6
		goto K
	}
	b7 = 19881640
	b8 = d
	fF = b5
cX:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fG != fH {
		goto cY
	}
	fI = 1
	fJ = fF + -1
	if fJ != 0 {
		b7 = b7 + fI
		b8 = b8 + fI
		fF = fJ
		goto cX
	}
	ak = b6
K:
	if ak != 0 {
		goto cZ
	}
	fK = 11 - c
c0:
	if 0 < fK {
		goto c1
	}
	b9 = 32
c2:
	fL = b9 | 16
	fM = fL << 4
	lX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[128])))
	ca = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[129])))
	if uint32(ca) < uint32(c) {
		goto c3
	}
	cb = c
c4:
	cc = 0
	if cb == cc {
		al = cc
		goto L
	}
	cd = lX
	ce = d
	fN = cb
c5:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fO != fP {
		goto c6
	}
	fQ = 1
	fR = fN + -1
	if fR != 0 {
		cd = cd + fQ
		ce = ce + fQ
		fN = fR
		goto c5
	}
	al = cc
L:
	if al != 0 {
		goto c7
	}
	fS = ca - c
c8:
	if 0 < fS {
		goto c9
	}
	cf = fL
da:
	fT = cf | 8
	fU = fT << 4
	lY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[128])))
	cg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[129])))
	if uint32(cg) < uint32(c) {
		goto db
	}
	ch = c
dc:
	ci = 0
	if ch == ci {
		am = ci
		goto M
	}
	cj = lY
	ck = d
	fV = ch
dd:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fW != fX {
		goto de
	}
	fY = 1
	fZ = fV + -1
	if fZ != 0 {
		cj = cj + fY
		ck = ck + fY
		fV = fZ
		goto dd
	}
	am = ci
M:
	if am != 0 {
		goto df
	}
	f0 = cg - c
dg:
	if 0 < f0 {
		goto dh
	}
	cl = fT
di:
	f1 = 4
	f2 = cl | f1
	f3 = f2 << (uint(f1) % 32)
	lZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[128])))
	cm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[129])))
	if uint32(cm) < uint32(c) {
		goto dj
	}
	cn = c
dk:
	co = 0
	if cn == co {
		an = co
		goto N
	}
	cp = lZ
	cq = d
	f4 = cn
dl:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if f5 != f6 {
		goto dm
	}
	f7 = 1
	f8 = f4 + -1
	if f8 != 0 {
		cp = cp + f7
		cq = cq + f7
		f4 = f8
		goto dl
	}
	an = co
N:
	if an != 0 {
		goto dn
	}
	f9 = cm - c
do:
	if 0 < f9 {
		goto dp
	}
	cr = f2
dq:
	ga = cr + 2
	gb = ga << 4
	l3 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[128])))
	cs = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[129])))
	if uint32(cs) < uint32(c) {
		goto dr
	}
	ct = c
ds:
	cu = 0
	if ct == cu {
		ao = cu
		goto O
	}
	cv = l3
	cw = d
	gc = ct
dt:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if gd != ge {
		goto du
	}
	gf = 1
	gg = gc + -1
	if gg != 0 {
		cv = cv + gf
		cw = cw + gf
		gc = gg
		goto dt
	}
	ao = cu
O:
	if ao != 0 {
		goto dv
	}
	gh = cs - c
dw:
	if 0 < gh {
		goto dx
	}
	cx = ga
dy:
	gi = cx + 1
	gj = gi << 4
	l4 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[128])))
	cy = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[129])))
	if uint32(cy) < uint32(c) {
		goto dz
	}
	cz = c
dA:
	cA = 0
	if cz == cA {
		ap = cA
		goto P
	}
	cB = l4
	cC = d
	gk = cz
dB:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if gl != gm {
		goto dC
	}
	gn = 1
	gp = gk + -1
	if gp != 0 {
		cB = cB + gn
		cC = cC + gn
		gk = gp
		goto dB
	}
	ap = cA
P:
	if ap != 0 {
		goto dD
	}
	gq = cy - c
dE:
	if 0 < gq {
		goto dF
	}
	cD = gi
dG:
	gr = cD + 1
	gs = gr << 4
	l5 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[128])))
	cE = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[129])))
	if uint32(cE) < uint32(c) {
		goto dH
	}
	cF = c
dI:
	cG = 0
	if cF == cG {
		aq = cG
		goto Q
	}
	cH = l5
	cI = d
	gt = cF
dJ:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if gu != gv {
		goto dK
	}
	gw = 1
	gx = gt + -1
	if gx != 0 {
		cH = cH + gw
		cI = cI + gw
		gt = gx
		goto dJ
	}
	aq = cG
Q:
	if aq != 0 {
		goto dL
	}
	gy = cE - c
dM:
	if 0 < gy {
		goto dN
	}
	gz = gr
dO:
	ar = gz << 4
	l6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[129])))
	if uint32(cJ) < uint32(c) {
		goto dP
	}
	cK = c
dQ:
	cL = 0
	if cK == cL {
		cO = cL
		goto R
	}
	cM = l6
	cN = d
	gA = cK
dR:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gB != gC {
		goto dS
	}
	gD = 1
	gE = gA + -1
	if gE != 0 {
		cM = cM + gD
		cN = cN + gD
		gA = gE
		goto dR
	}
	cO = cL
R:
	if cJ != c {
		goto S
	}
	if cO != 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[130])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[131])))
	gG = H << 3
	as = Fn12723(m, gG)
	a = m.M
	if as == 0 {
		goto bM
	}
	if H == 1 {
		gP = 0
		goto dT
	}
	gH = 0
	at = gH
	gI = gH
dU:
	au = as + at
	gJ = 4
	av = gF + at
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+gJ)))
	if uint32(ax) < uint32(aw) {
		goto dV
	}
	gK = ax
dW:
	*(*int32)(unsafe.Add(a, uint32(au+gJ))) = gK
	if uint32(aw) < uint32(ax) {
		goto dX
	}
	gL = ax
dY:
	*(*int32)(unsafe.Add(a, uint32(au))) = gL
	gM = 12
	ay = *(*int32)(unsafe.Add(a, uint32(av+8)))
	az = *(*int32)(unsafe.Add(a, uint32(av+gM)))
	if uint32(az) < uint32(ay) {
		goto dZ
	}
	gN = az
d0:
	*(*int32)(unsafe.Add(a, uint32(au+gM))) = gN
	if uint32(ay) < uint32(az) {
		goto d1
	}
	gO = az
d2:
	*(*int32)(unsafe.Add(a, uint32(au+8))) = gO
	cP = gI + 2
	if H&-2 != cP {
		at = at + 16
		gI = cP
		goto dU
	}
	if H&1 == 0 {
		goto d3
	}
	gP = cP
dT:
	gQ = gP << 3
	gR = as + gQ
	gS = gF + gQ
	aA = *(*int32)(unsafe.Add(a, uint32(gS)))
	aB = *(*int32)(unsafe.Add(a, uint32(gS+4)))
	if uint32(aB) < uint32(aA) {
		goto d4
	}
	gT = aB
d5:
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = gT
	if uint32(aA) < uint32(aB) {
		goto d6
	}
	gU = aB
d7:
	*(*int32)(unsafe.Add(a, uint32(gR))) = gU
d3:
	l7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(l7)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	Fn11583(m, b+68)
	a = m.M
	nq = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nr
	goto a
cS:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch c + -3 {
	case 0:
		goto d8
	default:
	case 7:
		goto d9
	case 11:
		goto ea
	case 14:
		goto eb
	case 19:
		goto ec
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(mw)
	goto a
cR:
	g2 = 10
	if uint32(c) < uint32(g2) {
		goto ed
	}
	cR = g2
ee:
	cS = 0
	if cR == cS {
		aH = cS
		goto T
	}
	cT = 19942649
	cU = d
	g3 = cR
ef:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if g4 != g5 {
		goto eg
	}
	g6 = 1
	g7 = g3 + -1
	if g7 != 0 {
		cT = cT + g6
		cU = cU + g6
		g3 = g7
		goto ef
	}
	aH = cS
T:
	if aH != 0 {
		goto eh
	}
	g8 = 10 - c
ei:
	if 0 < g8 {
		goto ej
	}
	cV = 85
ek:
	g9 = cV | 42
	ha = g9 << 4
	mc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[132])))
	cW = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[133])))
	if uint32(cW) < uint32(c) {
		goto el
	}
	cX = c
em:
	cY = 0
	if cX == cY {
		aI = cY
		goto U
	}
	cZ = mc
	c0 = d
	hb = cX
en:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if hc != hd {
		goto eo
	}
	he = 1
	hf = hb + -1
	if hf != 0 {
		cZ = cZ + he
		c0 = c0 + he
		hb = hf
		goto en
	}
	aI = cY
U:
	if aI != 0 {
		goto ep
	}
	hg = cW - c
eq:
	if 0 < hg {
		goto er
	}
	c1 = g9
es:
	hh = c1 + 21
	hi = hh << 4
	md = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[132])))
	c2 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[133])))
	if uint32(c2) < uint32(c) {
		goto et
	}
	c3 = c
eu:
	c4 = 0
	if c3 == c4 {
		aJ = c4
		goto V
	}
	c5 = md
	c6 = d
	hj = c3
ev:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if hk != hl {
		goto ew
	}
	hm = 1
	hn = hj + -1
	if hn != 0 {
		c5 = c5 + hm
		c6 = c6 + hm
		hj = hn
		goto ev
	}
	aJ = c4
V:
	if aJ != 0 {
		goto ex
	}
	ho = c2 - c
ey:
	if 0 < ho {
		goto ez
	}
	c7 = hh
eA:
	hp = c7 + 11
	hq = hp << 4
	me = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[132])))
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[133])))
	if uint32(c8) < uint32(c) {
		goto eB
	}
	c9 = c
eC:
	da = 0
	if c9 == da {
		aK = da
		goto W
	}
	db = me
	dc = d
	hr = c9
eD:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if hs != ht {
		goto eE
	}
	hu = 1
	hv = hr + -1
	if hv != 0 {
		db = db + hu
		dc = dc + hu
		hr = hv
		goto eD
	}
	aK = da
W:
	if aK != 0 {
		goto eF
	}
	hw = c8 - c
eG:
	if 0 < hw {
		goto eH
	}
	dd = hp
eI:
	hx = dd + 5
	hy = hx << 4
	mf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[132])))
	de = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[133])))
	if uint32(de) < uint32(c) {
		goto eJ
	}
	df = c
eK:
	dg = 0
	if df == dg {
		aL = dg
		goto X
	}
	dh = mf
	di = d
	hz = df
eL:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if hA != hB {
		goto eM
	}
	hC = 1
	hD = hz + -1
	if hD != 0 {
		dh = dh + hC
		di = di + hC
		hz = hD
		goto eL
	}
	aL = dg
X:
	if aL != 0 {
		goto eN
	}
	hE = de - c
eO:
	if 0 < hE {
		goto eP
	}
	dj = hx
eQ:
	hF = dj + 3
	hG = hF << 4
	mg = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[132])))
	dk = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[133])))
	if uint32(dk) < uint32(c) {
		goto eR
	}
	dl = c
eS:
	dm = 0
	if dl == dm {
		aM = dm
		goto Y
	}
	dn = mg
	do = d
	hH = dl
eT:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if hI != hJ {
		goto eU
	}
	hK = 1
	hL = hH + -1
	if hL != 0 {
		dn = dn + hK
		do = do + hK
		hH = hL
		goto eT
	}
	aM = dm
Y:
	if aM != 0 {
		goto eV
	}
	hM = dk - c
eW:
	if 0 < hM {
		goto eX
	}
	dp = hF
eY:
	hN = dp + 1
	hO = hN << 4
	mh = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[132])))
	dq = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[133])))
	if uint32(dq) < uint32(c) {
		goto eZ
	}
	dr = c
e0:
	ds = 0
	if dr == ds {
		aN = ds
		goto Z
	}
	dt = mh
	du = d
	hP = dr
e1:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hQ != hR {
		goto e2
	}
	hS = 1
	hT = hP + -1
	if hT != 0 {
		dt = dt + hS
		du = du + hS
		hP = hT
		goto e1
	}
	aN = ds
Z:
	if aN != 0 {
		goto e3
	}
	hU = dq - c
e4:
	if 0 < hU {
		goto e5
	}
	dv = hN
e6:
	hV = dv + 1
	hW = hV << 4
	mi = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[132])))
	dw = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[133])))
	if uint32(dw) < uint32(c) {
		goto e7
	}
	dx = c
e8:
	dy = 0
	if dx == dy {
		aO = dy
		goto aa
	}
	dz = mi
	dA = d
	hX = dx
e9:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if hY != hZ {
		goto fa
	}
	h0 = 1
	h1 = hX + -1
	if h1 != 0 {
		dz = dz + h0
		dA = dA + h0
		hX = h1
		goto e9
	}
	aO = dy
aa:
	if aO != 0 {
		goto fb
	}
	h2 = dw - c
fc:
	if 0 < h2 {
		goto fd
	}
	h3 = hV
fe:
	aP = h3 << 4
	mj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	dB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
	if uint32(dB) < uint32(c) {
		goto ff
	}
	dC = c
fg:
	dD = 0
	if dC == dD {
		dG = dD
		goto ab
	}
	dE = mj
	dF = d
	h4 = dC
fh:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if h5 != h6 {
		goto fi
	}
	h7 = 1
	h8 = h4 + -1
	if h8 != 0 {
		dE = dE + h7
		dF = dF + h7
		h4 = h8
		goto fh
	}
	dG = dD
ab:
	if dB != c {
		goto ac
	}
	if dG != 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	I = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[135])))
	ia = I << 3
	aQ = Fn12723(m, ia)
	a = m.M
	if aQ == 0 {
		goto bK
	}
	if I == 1 {
		ik = 0
		goto fj
	}
	ib = 0
	aR = ib
	ic = ib
fk:
	aS = aQ + aR
	id = 4
	aT = h9 + aR
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+id)))
	if uint32(aV) < uint32(aU) {
		goto fl
	}
	ie = aV
fm:
	*(*int32)(unsafe.Add(a, uint32(aS+id))) = ie
	if uint32(aU) < uint32(aV) {
		goto fn
	}
	ig = aV
fo:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ig
	ih = 12
	aW = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(aT+ih)))
	if uint32(aX) < uint32(aW) {
		goto fp
	}
	ii = aX
fq:
	*(*int32)(unsafe.Add(a, uint32(aS+ih))) = ii
	if uint32(aW) < uint32(aX) {
		goto fr
	}
	ij = aX
fs:
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = ij
	dH = ic + 2
	if I&-2 != dH {
		aR = aR + 16
		ic = dH
		goto fk
	}
	if I&1 == 0 {
		goto ft
	}
	ik = dH
fj:
	il = ik << 3
	im = aQ + il
	in = h9 + il
	aY = *(*int32)(unsafe.Add(a, uint32(in)))
	aZ = *(*int32)(unsafe.Add(a, uint32(in+4)))
	if uint32(aZ) < uint32(aY) {
		goto fu
	}
	io = aZ
fv:
	*(*int32)(unsafe.Add(a, uint32(im)+4)) = io
	if uint32(aY) < uint32(aZ) {
		goto fw
	}
	ip = aZ
fx:
	*(*int32)(unsafe.Add(a, uint32(im))) = ip
ft:
	mk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(mk)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	Fn11583(m, b+68)
	a = m.M
	ny = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nz
	goto a
cQ:
	if c == 14 {
		goto fy
	}
	Fn12124(m, b+48, d, c)
	a = m.M
	goto a
fz:
	gV = b + 48
	l9 = m.G0
	q = l9 - 16
	m.G0 = q
	k = Fn12722(m, 80)
	a = m.M
	if k != 0 {
		goto fA
	}
	Fn8633(m, 4, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	no = *(*int64)(unsafe.Add(a, uint32(d)))
	np = *(*int64)(unsafe.Add(a, uint32(d+3)))
	if no^8093917844664313943|(np^7305790155588068724) == 0 {
		goto fz
	}
	goto J
cU:
	nk = *(*int64)(unsafe.Add(a, uint32(d)))
	nl = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if nk^6875977853635355972|(nl^8243102915230588780) != 0 {
		goto J
	}
	b4 = Fn12723(m, 568)
	a = m.M
	if b4 == 0 {
		goto bN
	}
	t = -560
fB:
	af = b4 + t
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	if uint32(ah) < uint32(ag) {
		goto fC
	}
	fz = ah
fD:
	*(*int32)(unsafe.Add(a, uint32(af+564))) = fz
	if uint32(ag) < uint32(ah) {
		goto fE
	}
	fA = ah
fF:
	*(*int32)(unsafe.Add(a, uint32(af+560))) = fA
	if t == 0 {
		goto fG
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	if uint32(aj) < uint32(ai) {
		goto fH
	}
	fB = aj
fI:
	*(*int32)(unsafe.Add(a, uint32(af+572))) = fB
	if uint32(ai) < uint32(aj) {
		goto fJ
	}
	fC = aj
fK:
	*(*int32)(unsafe.Add(a, uint32(af+568))) = fC
	t = t + 16
	goto fB
fG:
	lW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(lW)
	fD = 71
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	Fn11583(m, b+68)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nn
	goto a
fC:
	fz = ag
	goto fD
fE:
	fA = ag
	goto fF
fH:
	fB = ai
	goto fI
fJ:
	fC = ai
	goto fK
cV:
	b5 = c
	goto cW
cY:
	ak = fG - fH
	goto K
cZ:
	fK = ak
	goto c0
c1:
	b9 = 0
	goto c2
c3:
	cb = ca
	goto c4
c6:
	al = fO - fP
	goto L
c7:
	fS = al
	goto c8
c9:
	cf = b9
	goto da
db:
	ch = cg
	goto dc
de:
	am = fW - fX
	goto M
df:
	f0 = am
	goto dg
dh:
	cl = cf
	goto di
dj:
	cn = cm
	goto dk
dm:
	an = f5 - f6
	goto N
dn:
	f9 = an
	goto do
dp:
	cr = cl
	goto dq
dr:
	ct = cs
	goto ds
du:
	ao = gd - ge
	goto O
dv:
	gh = ao
	goto dw
dx:
	cx = cr
	goto dy
dz:
	cz = cy
	goto dA
dC:
	ap = gl - gm
	goto P
dD:
	gq = ap
	goto dE
dF:
	cD = cx
	goto dG
dH:
	cF = cE
	goto dI
dK:
	aq = gu - gv
	goto Q
dL:
	gy = aq
	goto dM
dN:
	gz = cD
	goto dO
dP:
	cK = cJ
	goto dQ
dS:
	cO = gB - gC
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	l8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(l8)
	goto a
dV:
	gK = aw
	goto dW
dX:
	gL = aw
	goto dY
dZ:
	gN = ay
	goto d0
d1:
	gO = ay
	goto d2
d4:
	gT = aA
	goto d5
d6:
	gU = aA
	goto d7
fA:
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = 52776558145536
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = 35592393990239
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = 35386235559983
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 35360465756200
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 35227321769984
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 24739011630720
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 687194767520
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 571230650501
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 137438953504
	*(*int64)(unsafe.Add(a, uint32(k))) = 55834574857
	gW = 10
	*(*int32)(unsafe.Add(a, uint32(q))) = gW
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gW
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(ma)
	Fn11583(m, q)
	a = m.M
	ns = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(gV)+8)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(gV))) = nt
	m.G0 = q + 16
	goto a
fy:
	nu = *(*int64)(unsafe.Add(a, uint32(d)))
	nv = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if nu^6875977853635355972|(nv^8243102915230588780) == 0 {
		goto fL
	}
	ka = 5579788867187860850
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	kb = 56
	kc = 65280
	kd = 40
	ke = 16711680
	kf = 24
	kg = 4278190080
	kh = 8
	ki = y<<(uint(kb)%64) | y&kc<<(uint(kd)%64) | (y&ke<<(uint(kf)%64) | y&kg<<(uint(kh)%64)) | (int64(uint64(y)>>(uint(kh)%64))&kg | int64(uint64(y)>>(uint(kf)%64))&ke | (int64(uint64(y)>>(uint(kd)%64))&kc | int64(uint64(y)>>(uint(kb)%64))))
	if ki != ka {
		ks = ka
		kt = ki
		goto D
	}
	kj = 7310009957299872367
	z = *(*int64)(unsafe.Add(a, uint32(d+6)))
	kk = 56
	kl = 65280
	km = 40
	kn = 16711680
	ko = 24
	kp = 4278190080
	kq = 8
	kr = z<<(uint(kk)%64) | z&kl<<(uint(km)%64) | (z&kn<<(uint(ko)%64) | z&kp<<(uint(kq)%64)) | (int64(uint64(z)>>(uint(kq)%64))&kp | int64(uint64(z)>>(uint(ko)%64))&kn | (int64(uint64(z)>>(uint(km)%64))&kl | int64(uint64(z)>>(uint(kk)%64))))
	if kr != kj {
		ks = kj
		kt = kr
		goto D
	}
	dS = 0
	goto v
fL:
	cQ = Fn12723(m, 568)
	a = m.M
	if cQ == 0 {
		goto bL
	}
	u = -560
fM:
	aC = cQ + u
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	if uint32(aE) < uint32(aD) {
		goto fN
	}
	gX = aE
fO:
	*(*int32)(unsafe.Add(a, uint32(aC+564))) = gX
	if uint32(aD) < uint32(aE) {
		goto fP
	}
	gY = aE
fQ:
	*(*int32)(unsafe.Add(a, uint32(aC+560))) = gY
	if u == 0 {
		goto fR
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	if uint32(aG) < uint32(aF) {
		goto fS
	}
	gZ = aG
fT:
	*(*int32)(unsafe.Add(a, uint32(aC+572))) = gZ
	if uint32(aF) < uint32(aG) {
		goto fU
	}
	g0 = aG
fV:
	*(*int32)(unsafe.Add(a, uint32(aC+568))) = g0
	u = u + 16
	goto fM
fR:
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(mb)
	g1 = 71
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	Fn11583(m, b+112)
	a = m.M
	nw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nx
	goto a
fN:
	gX = aD
	goto fO
fP:
	gY = aD
	goto fQ
fS:
	gZ = aF
	goto fT
fU:
	g0 = aF
	goto fV
ed:
	cR = c
	goto ee
eg:
	aH = g4 - g5
	goto T
eh:
	g8 = aH
	goto ei
ej:
	cV = 0
	goto ek
el:
	cX = cW
	goto em
eo:
	aI = hc - hd
	goto U
ep:
	hg = aI
	goto eq
er:
	c1 = cV
	goto es
et:
	c3 = c2
	goto eu
ew:
	aJ = hk - hl
	goto V
ex:
	ho = aJ
	goto ey
ez:
	c7 = c1
	goto eA
eB:
	c9 = c8
	goto eC
eE:
	aK = hs - ht
	goto W
eF:
	hw = aK
	goto eG
eH:
	dd = c7
	goto eI
eJ:
	df = de
	goto eK
eM:
	aL = hA - hB
	goto X
eN:
	hE = aL
	goto eO
eP:
	dj = dd
	goto eQ
eR:
	dl = dk
	goto eS
eU:
	aM = hI - hJ
	goto Y
eV:
	hM = aM
	goto eW
eX:
	dp = dj
	goto eY
eZ:
	dr = dq
	goto e0
e2:
	aN = hQ - hR
	goto Z
e3:
	hU = aN
	goto e4
e5:
	dv = dp
	goto e6
e7:
	dx = dw
	goto e8
fa:
	aO = hY - hZ
	goto aa
fb:
	h2 = aO
	goto fc
fd:
	h3 = dv
	goto fe
ff:
	dC = dB
	goto fg
fi:
	dG = h5 - h6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ml)
	goto a
fl:
	ie = aU
	goto fm
fn:
	ig = aU
	goto fo
fp:
	ii = aW
	goto fq
fr:
	ij = aW
	goto fs
fu:
	io = aY
	goto fv
fw:
	ip = aY
	goto fx
fW:
	is = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dJ == is {
		goto ad
	}
	a2 = dJ
fX:
	v = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if v == 0 {
		dL = 4
		goto ae
	}
	it = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	iu = v << 3
	O = Fn12723(m, iu)
	a = m.M
	if O == 0 {
		goto bJ
	}
	if v == 1 {
		iD = 0
		goto fY
	}
	iv = 0
	a3 = iv
	iw = iv
fZ:
	a4 = O + a3
	ix = 4
	a5 = it + a3
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+ix)))
	if uint32(a7) < uint32(a6) {
		goto f0
	}
	iy = a7
f1:
	*(*int32)(unsafe.Add(a, uint32(a4+ix))) = iy
	if uint32(a6) < uint32(a7) {
		goto f2
	}
	iz = a7
f3:
	*(*int32)(unsafe.Add(a, uint32(a4))) = iz
	iA = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a5+iA)))
	if uint32(a9) < uint32(a8) {
		goto f4
	}
	iB = a9
f5:
	*(*int32)(unsafe.Add(a, uint32(a4+iA))) = iB
	if uint32(a8) < uint32(a9) {
		goto f6
	}
	iC = a9
f7:
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = iC
	dK = iw + 2
	if v&-2 != dK {
		a3 = a3 + 16
		iw = dK
		goto fZ
	}
	if v&1 == 0 {
		dL = O
		goto ae
	}
	iD = dK
fY:
	iE = iD << 3
	iF = O + iE
	iG = it + iE
	ba = *(*int32)(unsafe.Add(a, uint32(iG)))
	bb = *(*int32)(unsafe.Add(a, uint32(iG+4)))
	if uint32(bb) < uint32(ba) {
		goto f8
	}
	iH = bb
f9:
	*(*int32)(unsafe.Add(a, uint32(iF)+4)) = iH
	if uint32(ba) < uint32(bb) {
		goto ga
	}
	iI = bb
gb:
	*(*int32)(unsafe.Add(a, uint32(iF))) = iI
	dL = O
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(base.B2i32(v == iJ))
	Fn11583(m, b+68)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == iJ {
		goto o
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bc != w {
		goto p
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bd = mz
	be = dM
	iK = w
gc:
	mA = *(*int32)(unsafe.Add(a, uint32(bd)))
	mB = *(*int32)(unsafe.Add(a, uint32(be)))
	if mA != mB {
		goto p
	}
	iL = 4
	mC = *(*int32)(unsafe.Add(a, uint32(bd+iL)))
	mD = *(*int32)(unsafe.Add(a, uint32(be+iL)))
	if mC != mD {
		goto p
	}
	iM = 8
	iN = iK + -1
	if iN == 0 {
		goto o
	}
	bd = bd + iM
	be = be + iM
	iK = iN
	goto gc
gd:
	Fn12129(m, b+48, N, J)
	a = m.M
	goto a
d9:
	nI = *(*int64)(unsafe.Add(a, uint32(d)))
	nJ = int64(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if nI^7309978122650283863|(nJ^27489) == 0 {
		goto gd
	}
	goto f
ea:
	nG = *(*int64)(unsafe.Add(a, uint32(d)))
	nH = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if nG^7305804402549220691|(nH^7737577176213448035) != 0 {
		goto f
	}
	Fn12128(m, b+48, N, J)
	a = m.M
	goto a
ec:
	nD = *(*int64)(unsafe.Add(a, uint32(d)))
	nE = *(*int64)(unsafe.Add(a, uint32(d+8)))
	nF = *(*int64)(unsafe.Add(a, uint32(d+14)))
	if nD^7308609269528621639|(nE^8243122732211651423)|(nF^7737577176213451365) != 0 {
		goto f
	}
	Fn12127(m, b+48, N, J)
	a = m.M
	goto a
eb:
	nA = *(*int64)(unsafe.Add(a, uint32(d)))
	nB = *(*int64)(unsafe.Add(a, uint32(d+8)))
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if nA^4998842137558803283|(nB^7957695011081254008)|(nC^115) != 0 {
		goto f
	}
	Fn12126(m, b+48, N, J)
	a = m.M
	goto a
d8:
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (mm^26433|(mn^101))&65535 != 0 {
		goto f
	}
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(mo)
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 17179869184
	Fn11583(m, b+128)
	a = m.M
	a0 = b + 68
	dI = iq
	a1 = -432
ge:
	mp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
	if J != mp {
		goto gf
	}
	mq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[141])))
	mr = Fn12675(m, N, mq, J)
	a = m.M
	if mr == 0 {
		goto gg
	}
gf:
	ir = a1 + 16
	if ir != 0 {
		dI = dI + 1
		a1 = ir
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	ms = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(ms)
gh:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dJ != 0 {
		goto fW
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(mt)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	mu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mu == 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn12726(m, mv)
	a = m.M
	goto a
gg:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 20025148
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dI<<4 + 20025164
	goto gh
ad:
	nK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nL
	goto a
f0:
	iy = a6
	goto f1
f2:
	iz = a6
	goto f3
f4:
	iB = a8
	goto f5
f6:
	iC = a8
	goto f7
f8:
	iH = ba
	goto f9
ga:
	iI = ba
	goto gb
o:
	if mx != 0 {
		Fn12726(m, dM)
		a = m.M
	}
	iT = a2 + 16
	if iT != is {
		a2 = iT
		goto fX
	}
	goto ad
p:
	iO = w << 3
	mE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uint32(w) <= uint32(mE-bc) {
		dR = bc
		goto af
	}
	bf = b + 128
	mF = m.G0
	E = mF - 16
	m.G0 = E
	dN = w + bc
	if uint32(w) <= uint32(dN) {
		goto gi
	}
	iP = 0
	Fn8633(m, iP, iP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if iO == 0 {
		goto gj
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	base.MemoryCopy(m, mM+dR<<3, dM, iO)
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dR + w
	Fn11583(m, b+128)
	a = m.M
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if mN != 0 {
		goto gk
	}
	iS = 0
gl:
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(iS)
	goto o
gm:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dR = mL
	goto af
gi:
	dO = 4
	iQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iR = iQ << 1
	if uint32(dN) < uint32(iR) {
		goto gn
	}
	dP = dN
gp:
	if uint32(dP) < uint32(dO) {
		goto gq
	}
	dQ = dP
gr:
	Fn12063(m, E+dO, iQ, mG, dQ, 4, 8)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if mH != 1 {
		goto gs
	}
	mI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, mI, mJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	dP = iR
	goto gp
gq:
	dQ = dO
	goto gr
gs:
	mK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = mK
	m.G0 = E + 16
	goto gm
gk:
	iS = my
	goto gl
bH:
	iU = -1
	goto bI
aB:
	iW = dS
	goto aC
aD:
	dT = 0
	goto aE
aF:
	dV = dU
	goto aG
aI:
	bg = i1 - i2
	goto w
aJ:
	i5 = bg
	goto aK
aL:
	dZ = dT
	goto aM
aN:
	d1 = d0
	goto aO
aQ:
	bh = ja - jb
	goto x
aR:
	je = bh
	goto aS
aT:
	d5 = dZ
	goto aU
aV:
	d7 = d6
	goto aW
aY:
	bi = jj - jk
	goto y
aZ:
	jn = bi
	goto a0
a1:
	eb = d5
	goto a2
a3:
	ed = ec
	goto a4
a6:
	bj = js - jt
	goto z
a7:
	jw = bj
	goto a8
a9:
	eh = eb
	goto ba
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	mZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(mZ)
	goto a
bb:
	ej = ei
	goto bc
be:
	bk = jB - jC
	goto A
bf:
	jF = bk
	goto bg
bh:
	bl = eh
	goto bi
bj:
	en = jG
	goto bk
bm:
	er = jJ - jK
	goto B
br:
	Fn8571(m, 4, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	mX = Fn12722(m, bo)
	a = m.M
	Q = mX
	goto bq
bo:
	jO = 0
	goto bp
bu:
	jS = bs
	goto bv
bw:
	jT = bs
	goto bx
by:
	jV = bu
	goto bz
bA:
	jW = bu
	goto bB
bD:
	j1 = bw
	goto bE
bF:
	j2 = bw
	goto bG
gt:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	nR = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = nS
	goto aw
q:
	if j == 0 {
		S = R
		T = bz
		goto h
	}
	base.MemoryCopy(m, R, m0, j)
	S = R
	T = bz
	goto h
au:
	if j != 0 {
		goto gu
	}
	S = 1
	T = 5
	goto h
at:
	if j != 0 {
		goto gv
	}
	S = 1
	T = 4
	goto h
av:
	j3 = Fn12722(m, j)
	a = m.M
	if j3 != 0 {
		R = j3
		bz = 3
		goto q
	}
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	j4 = Fn12722(m, j)
	a = m.M
	if j4 != 0 {
		R = j4
		bz = 4
		goto q
	}
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	j5 = Fn12722(m, j)
	a = m.M
	if j5 == 0 {
		goto gt
	}
	R = j5
	bz = 5
	goto q
az:
	nc = m.G0
	x = nc - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j7
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bA
	kv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = kv | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kv | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12344(m *base.Module, l0 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	return a & 65535
}
