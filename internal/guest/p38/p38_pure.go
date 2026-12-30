//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37"
	"unsafe"
)

func Fn4727(m *base.Module, l0 int32) {
	a := m.M
	var aA, ic, b, e, cU, id, S, ie, ig, ih, ii, ij, ik, il, im, cV int32
	var aB, cW, in, cX, T, cY, cZ, g, c, f, c0, io, c1, aC, ip, c2 int32
	var iq, ir, r, c3, is, aD, it, iu, iv, aE, c4, c5, iw, C, aF, c6 int32
	var c7, U, aG, ix, c8, aH, c9, iy, V, iz, iA, da, iB, db, aI, dc int32
	var iC, W, iD, iE, dd, iF, de, aJ, df, iG, X, iH, iI, dg, iJ, dh int32
	var aK, di, iK, Y, iL, iM, dj, iN, dk, aL, dl, iO, Z, iP, iQ, dm int32
	var iR, dn, aM, do, iS, aa, iT, iU, dp, iV, dq, aN, dr, iW, ab, iX int32
	var iY, ds, iZ, dt, aO, du, i0, ac, i1, i2, dv, i3, dw, aP, dx, i4 int32
	var ad, i5, i6, dy, i7, dz, aQ, dA, i8, ae, i9, ja, dB, jb, dC, aR int32
	var jc, dD, D, jd, dE, dF, dG, dH, je, dI, aS, dJ, dK, dL, af, dM int32
	var jf, s, dN, jg, aT, jh, ji, jj, aU, dO, dP, jk, E, aV, dQ, dR int32
	var ag, dS, jl, dT, aW, aX, dU, dV, jm, dW, F, jn, dX, dY, dZ, d0 int32
	var jo, d1, aY, d2, d3, d4, ah, d5, jp, t, d6, jq, aZ, jr, js, jt int32
	var a0, d7, d8, ju, G, a1, d9, ea, ai, eb, jv, ec, a2, a3, ed, ee int32
	var jw, ef, H, jx, eg, eh, ei, ej, jy, ek, a4, el, em, en, aj, eo int32
	var jz, u, ep, jA, a5, jB, jC, jD, a6, eq, er, jE, I, a7, es, et int32
	var ak, eu, jF, ev, a8, a9, ew, ex, ey, jG, ez, ba, jH, jI, eA, J int32
	var jJ, eB, eC, eD, eE, jK, eF, bb, eG, eH, eI, al, eJ, jL, v, eK int32
	var jM, bc, jN, jO, jP, bd, eL, eM, jQ, K, be, eN, eO, am, eP, jR int32
	var eQ, bf, bg, eR, eS, eT, jS, eU, bh, jT, jU, eV, L, jV, eW, eX int32
	var eY, eZ, jW, e0, bi, e1, e2, e3, an, e4, jX, w, e5, jY, bj, jZ int32
	var j0, j1, bk, e6, e7, j2, N, bl, e8, e9, ao, fa, j3, fb, bm, bn int32
	var fc, fd, fe, j4, ff, bo, j5, j6, fg, O, j7, fh, fi, fj, fk, j8 int32
	var fl, bp, fm, fn, fo, ap, fp, j9, x, fq, ka, bq, kb, kc, kd, br int32
	var fr, fs, ke, P, bs, ft, fu, aq, fv, kf, fw, bt, bu, fx, fy, fz int32
	var fA, fB, ar, as, kg, kh, fC, o, fD, fE, fF, fG, bv, fH, ki, fI int32
	var kj, d, bw, kk, fJ, bx, kl, fK, km, kn, by, fL, bz, bA, fM, fN int32
	var fO, bB, fP, ko, fQ, bC, bD, fR, kp, kq, fS, kr, fT, bE, ks, kt int32
	var p, bF, fU, fV, i, bG, ku, fW, bH, kv, kw, fX, kx, fY, bI, ky int32
	var kz, bJ, fZ, f0, bK, kA, f1, bL, f2, f3, f4, f5, bM, kB, f6, bN int32
	var kC, kD, bO, kE, f7, bP, kF, y, f8, h, z, bQ, kG, f9, bR, ga int32
	var gb, bS, gc, bT, bU, gd, ge, gf, bV, gg, kH, gh, bW, bX, kI, kJ int32
	var gi, kK, gj, bY, kL, q, gk, gl, j, bZ, kM, gm, b0, kN, kO, gn int32
	var kP, gp, b1, kQ, kR, b2, gq, gr, b3, kS, gs, b4, gt, gu, gv, gw int32
	var b5, kT, gx, b6, kU, b7, kV, gy, b8, gz, gA, gB, gC, gD, gE, kW int32
	var gF, kX, gG, b9, kY, gH, ca, gI, gJ, cb, kZ, gK, cc, k0, cd, gL int32
	var ce, cf, gM, gN, gO, cg, gP, k1, gQ, ch, ci, cj, k2, k3, ck, gR int32
	var k4, cl, k5, k6, gS, k7, cm, k8, gT, cn, k9, la, co, gU, cp, cq int32
	var gV, gW, gX, cr, gY, lb, gZ, cs, ct, lc, ld, cu, le, g0, cv, lf int32
	var lg, lh, cw, li, g1, cx, g2, cy, cz, lj, lk, cA, at, g3, g4, g5 int32
	var g6, cB, g7, ll, g8, lm, g9, A, cC, ln, ha, cD, lo, cE, hb, cF int32
	var lp, lq, lr, ls, cG, cH, lt, hc, cI, hd, he, lu, lv, hf, B, hg int32
	var hh, hi, hj, lw, hk, hl, lx, ly, lz, n, Q, hm, hn, ho, hp, hq int32
	var hr, R, cJ, hs, lA, ht, lB, k, au, hu, hv, cK, hw, lC, lD, lE int32
	var lF, lG, hx, cL, lH, hy, hz, hA, hB, cM, hC, lI, lJ, lK, l, av int32
	var hD, cN, hE, lL, lM, hF, hG, hH, hI, hJ, hK, hL, lN, hM, cO, lO int32
	var lP, hN, lQ, hO, cP, lR, lS, lT, aw, hP, hQ, cQ, hR, hS, lU, hT int32
	var hU, lV, hV, hW, ax, hX, hY, hZ, cR, h0, h1, h2, cS, lW, h3, ay int32
	var h4, h5, h6, az, h7, h8, h9, cT, ia, ib, lX int32
	var lY int64
	_, _, _ = im, lu, lX
	aA = 0
	ic = m.G0
	b = ic - 464
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = uint16(aA)
	cU = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	id = m.G0
	S = id - 16
	m.G0 = S
	ie = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+87))))
	if ig&32 != 0 {
		goto an
	}
	ih = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ih, 16782744)
	a = m.M
	aB = -1
B:
	m.G0 = S + 16
	if -1 < aB {
		goto h
	}
	cW = 0
	in = *(*int32)(unsafe.Add(a, _consts[2]))
	cX = in + 88
	T = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW
	if T == cW {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto h
	}
	Fn2144(m, T)
	a = m.M
h:
	g = *(*int32)(unsafe.Add(a, uint32(e+3848)))
	if g == 0 {
		goto ao
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if f != 0 {
		c0 = 0
		io = m.G0
		c1 = 16
		aC = io - c1
		m.G0 = aC
		*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c0
		ip = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn5016(m, 20299796, ip, 17056021, c0)
		a = m.M
		m.G0 = aC + c1
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+3844)))
	iq = 20198636
	ir = m.G0
	r = ir - 16
	m.G0 = r
	c3 = Fn3052(m, 16967169)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c3
	if c3 != 0 {
		goto ap
	}
	U = -1
l:
	m.G0 = r + 16
	if !(-1 < U) {
		aG = 0
		ix = m.G0
		c8 = 16
		aH = ix - c8
		m.G0 = aH
		*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aG
		Fn4120(m, 16967120, aG, aG)
		a = m.M
		m.G0 = aH + c8
	}
	c9 = 16899350
	iy = m.G0
	V = iy - 16
	m.G0 = V
	if f == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c9
	Fn5015(m, 17054339, V)
	a = m.M
aq:
	iz = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iA = Fn1870(m, iz, c9, 20198636)
	a = m.M
	m.G0 = V + 16
	if !(0 <= iA>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = 16899350
		da = b + 448
		iB = m.G0
		db = 16
		aI = iB - db
		m.G0 = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = da
		Fn4120(m, 16857096, da, 0)
		a = m.M
		m.G0 = aI + db
	}
	dc = 16786657
	iC = m.G0
	W = iC - 16
	m.G0 = W
	if f == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	Fn5015(m, 17054339, W)
	a = m.M
ar:
	iD = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iE = Fn1870(m, iD, dc, 20198636)
	a = m.M
	m.G0 = W + 16
	if !(-1 < iE>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = 16786657
		dd = b + 432
		iF = m.G0
		de = 16
		aJ = iF - de
		m.G0 = aJ
		*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dd
		Fn4120(m, 16857096, dd, 0)
		a = m.M
		m.G0 = aJ + de
	}
	df = 17002031
	iG = m.G0
	X = iG - 16
	m.G0 = X
	if f == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = df
	Fn5015(m, 17054339, X)
	a = m.M
as:
	iH = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iI = Fn1870(m, iH, df, 20198636)
	a = m.M
	m.G0 = X + 16
	if !(-1 < iI>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = 17002031
		dg = b + 416
		iJ = m.G0
		dh = 16
		aK = iJ - dh
		m.G0 = aK
		*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dg
		Fn4120(m, 16857096, dg, 0)
		a = m.M
		m.G0 = aK + dh
	}
	di = 17001384
	iK = m.G0
	Y = iK - 16
	m.G0 = Y
	if f == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	Fn5015(m, 17054339, Y)
	a = m.M
at:
	iL = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iM = Fn1870(m, iL, di, 20198636)
	a = m.M
	m.G0 = Y + 16
	if !(-1 < iM>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = 17001384
		dj = b + 400
		iN = m.G0
		dk = 16
		aL = iN - dk
		m.G0 = aL
		*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dj
		Fn4120(m, 16857096, dj, 0)
		a = m.M
		m.G0 = aL + dk
	}
	dl = 16958655
	iO = m.G0
	Z = iO - 16
	m.G0 = Z
	if f == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dl
	Fn5015(m, 17054339, Z)
	a = m.M
au:
	iP = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iQ = Fn1870(m, iP, dl, 20198636)
	a = m.M
	m.G0 = Z + 16
	if !(-1 < iQ>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = 16958655
		dm = b + 384
		iR = m.G0
		dn = 16
		aM = iR - dn
		m.G0 = aM
		*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dm
		Fn4120(m, 16857096, dm, 0)
		a = m.M
		m.G0 = aM + dn
	}
	do = 16917061
	iS = m.G0
	aa = iS - 16
	m.G0 = aa
	if f == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	Fn5015(m, 17054339, aa)
	a = m.M
av:
	iT = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iU = Fn1870(m, iT, do, 20198636)
	a = m.M
	m.G0 = aa + 16
	if !(-1 < iU>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = 16917061
		dp = b + 368
		iV = m.G0
		dq = 16
		aN = iV - dq
		m.G0 = aN
		*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dp
		Fn4120(m, 16857096, dp, 0)
		a = m.M
		m.G0 = aN + dq
	}
	dr = 16911166
	iW = m.G0
	ab = iW - 16
	m.G0 = ab
	if f == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr
	Fn5015(m, 17054339, ab)
	a = m.M
aw:
	iX = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	iY = Fn1870(m, iX, dr, 20198636)
	a = m.M
	m.G0 = ab + 16
	if !(-1 < iY>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = 16911166
		ds = b + 352
		iZ = m.G0
		dt = 16
		aO = iZ - dt
		m.G0 = aO
		*(*int32)(unsafe.Add(a, uint32(aO)+12)) = ds
		Fn4120(m, 16857096, ds, 0)
		a = m.M
		m.G0 = aO + dt
	}
	du = 16897310
	i0 = m.G0
	ac = i0 - 16
	m.G0 = ac
	if f == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	Fn5015(m, 17054339, ac)
	a = m.M
ax:
	i1 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	i2 = Fn1870(m, i1, du, 20198636)
	a = m.M
	m.G0 = ac + 16
	if !(-1 < i2>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = 16897310
		dv = b + 336
		i3 = m.G0
		dw = 16
		aP = i3 - dw
		m.G0 = aP
		*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dv
		Fn4120(m, 16857096, dv, 0)
		a = m.M
		m.G0 = aP + dw
	}
	dx = 16966037
	i4 = m.G0
	ad = i4 - 16
	m.G0 = ad
	if f == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dx
	Fn5015(m, 17054339, ad)
	a = m.M
ay:
	i5 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	i6 = Fn1870(m, i5, dx, 20198636)
	a = m.M
	m.G0 = ad + 16
	if !(-1 < i6>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = 16966037
		dy = b + 320
		i7 = m.G0
		dz = 16
		aQ = i7 - dz
		m.G0 = aQ
		*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dy
		Fn4120(m, 16857096, dy, 0)
		a = m.M
		m.G0 = aQ + dz
	}
	dA = 16899253
	i8 = m.G0
	ae = i8 - 16
	m.G0 = ae
	if f == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA
	Fn5015(m, 17054339, ae)
	a = m.M
az:
	i9 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	ja = Fn1870(m, i9, dA, 20198636)
	a = m.M
	m.G0 = ae + 16
	if !(-1 < ja>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 16899253
		dB = b + 304
		jb = m.G0
		dC = 16
		aR = jb - dC
		m.G0 = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dB
		Fn4120(m, 16857096, dB, 0)
		a = m.M
		m.G0 = aR + dC
	}
	if f != 0 {
		goto aA
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dD = b + 460
	D = Fn3052(m, 16965614)
	a = m.M
	if D != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dG = -1
aC:
	if !(-1 < dG) {
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16888561
		dH = b + 144
		je = m.G0
		dI = 16
		aS = je - dI
		m.G0 = aS
		*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dH
		Fn4120(m, 16857055, dH, 0)
		a = m.M
		m.G0 = aS + dI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if dJ != 0 {
		af = dJ
		goto aD
	}
	dK = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < dK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = dK + 1
aE:
	dL = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dL
	af = dL
aD:
	dM = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	jf = m.G0
	s = jf - 16
	m.G0 = s
	dN = Fn3052(m, 16888561)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dN
	if dN != 0 {
		goto aF
	}
	ag = -1
m:
	m.G0 = s + 16
	if !(-1 < ag) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16888561
		dS = b + 128
		jl = m.G0
		dT = 16
		aW = jl - dT
		m.G0 = aW
		*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dS
		Fn4120(m, 16857055, dS, 0)
		a = m.M
		m.G0 = aW + dT
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		goto C
	}
	Fn2144(m, aX)
	a = m.M
C:
	jm = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dW = b + 460
	F = Fn3052(m, 16963936)
	a = m.M
	if F != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dZ = -1
aH:
	if !(-1 < dZ) {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16787839
		d0 = b + 112
		jo = m.G0
		d1 = 16
		aY = jo - d1
		m.G0 = aY
		*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d0
		Fn4120(m, 16857055, d0, 0)
		a = m.M
		m.G0 = aY + d1
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if d2 != 0 {
		ah = d2
		goto aI
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < d3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d3 + 1
aJ:
	d4 = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d4
	ah = d4
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	jp = m.G0
	t = jp - 16
	m.G0 = t
	d6 = Fn3052(m, 16787839)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d6
	if d6 != 0 {
		goto aK
	}
	ai = -1
n:
	m.G0 = t + 16
	if !(-1 < ai) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16787839
		eb = b + 96
		jv = m.G0
		ec = 16
		a2 = jv - ec
		m.G0 = a2
		*(*int32)(unsafe.Add(a, uint32(a2)+12)) = eb
		Fn4120(m, 16857055, eb, 0)
		a = m.M
		m.G0 = a2 + ec
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ed = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ed {
		goto D
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ee
	if ee != 0 {
		goto D
	}
	Fn2144(m, a3)
	a = m.M
D:
	jw = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	ef = b + 460
	H = Fn3052(m, 16965245)
	a = m.M
	if H != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	ei = -1
aM:
	if !(-1 < ei) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16859903
		ej = b + 80
		jy = m.G0
		ek = 16
		a4 = jy - ek
		m.G0 = a4
		*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ej
		Fn4120(m, 16857055, ej, 0)
		a = m.M
		m.G0 = a4 + ek
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if el != 0 {
		aj = el
		goto aN
	}
	em = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < em {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = em + 1
aO:
	en = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = en
	aj = en
aN:
	eo = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	jz = m.G0
	u = jz - 16
	m.G0 = u
	ep = Fn3052(m, 16859903)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ep
	if ep != 0 {
		goto aP
	}
	ak = -1
o:
	m.G0 = u + 16
	if !(-1 < ak) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16859903
		eu = b + 64
		jF = m.G0
		ev = 16
		a8 = jF - ev
		m.G0 = a8
		*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eu
		Fn4120(m, 16857055, eu, 0)
		a = m.M
		m.G0 = a8 + ev
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ew = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ew {
		goto i
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ex
	if ex == 0 {
		fz = a9
		goto E
	}
i:
	fA = 0
	fB = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	if as == fB {
		goto aQ
	}
	kg = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7]))) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8]))) = kh + -1
	Fn2197(m, as)
	a = m.M
	o = as
aR:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	fD = *(*int32)(unsafe.Add(a, _consts[6]))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+3836)))
	fF = fE + 4
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bv = o + -8
	*(*int32)(unsafe.Add(a, uint32(fG))) = bv
	fH = o + -4
	ki = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fG | ki&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = fA
	*(*int32)(unsafe.Add(a, uint32(o+8))) = fA
	fI = fD + 3824
	kj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = kj + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fE
	*(*int32)(unsafe.Add(a, uint32(fF))) = bv
	d = o
aS:
	if d == 0 {
		bw = 0
		kk = m.G0
		fJ = 16
		bx = kk - fJ
		m.G0 = bx
		*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bw
		Fn4120(m, 16844859, bw, bw)
		a = m.M
		m.G0 = bx + fJ
	}
	kl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if kl != 20190240 {
		goto aT
	}
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fK
	km = Fn1785(m, g, b+460, b+456, b+452, fK)
	a = m.M
	if km == 0 {
		goto b
	}
	if d == 0 {
		goto aU
	}
aV:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+452))
	by = *(*int32)(unsafe.Add(a, uint32(kn+4)))
	if by == 20198044 {
		goto aW
	}
	fL = 20198044
	bz = *(*int32)(unsafe.Add(a, uint32(by+172)))
	if bz != 0 {
		goto aX
	}
	bA = by
aY:
	if bA != fL {
		goto aZ
	}
	bD = 1
F:
	if bD == 0 {
		goto a0
	}
aW:
	if f == 0 {
		goto a1
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+456))
	kp = *(*int32)(unsafe.Add(a, uint32(fR+4)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(kp+87))))
	if kq&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fR
		fS = b + 32
		kr = m.G0
		fT = 16
		bE = kr - fT
		m.G0 = bE
		*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fS
		ks = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn5038(m, 20299796, ks, 17056190, fS)
		a = m.M
		m.G0 = bE + fT
	}
a1:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+452))
	p = Fn3353(m, 20228184, kt, 0)
	a = m.M
	if p == 0 {
		goto a2
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	fU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fU + 1
a3:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fV + 1
a4:
	i = Fn2574(m, bF, p)
	a = m.M
	if i != 0 {
		goto a5
	}
	bG = 0
	ku = m.G0
	fW = 16
	bH = ku - fW
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bG
	Fn4120(m, 16844859, bG, bG)
	a = m.M
	m.G0 = bH + fW
e:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f5
	if f5 != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+456))
	kD = Fn510(m, g, kC, 20198636)
	a = m.M
	if !(-1 < kD) {
		bO = 0
		kE = m.G0
		f7 = 16
		bP = kE - f7
		m.G0 = bP
		*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bO
		Fn4120(m, 16844859, bO, bO)
		a = m.M
		m.G0 = bP + f7
	}
a0:
	kF = Fn1785(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if kF != 0 {
		goto aV
	}
b:
	lg = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if lg != 20190240 {
		goto a6
	}
	Fn1819(m, g)
	a = m.M
G:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cy = g2 + 3844
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == 0 {
		goto a7
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+87))))
	if lk&32 != 0 {
		goto a8
	}
a7:
	Fn4147(m, 16960634, 4552)
	a = m.M
	A = 0
a9:
	if A == 0 {
		cC = 0
		ln = m.G0
		ha = 16
		cD = ln - ha
		m.G0 = cD
		*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cC
		Fn4120(m, 16835767, cC, cC)
		a = m.M
		m.G0 = cD + ha
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cy)))
	Fn1819(m, lo)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(cy)))
	hb = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[9])))
	if cE == 0 {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if hb == 0 {
		goto ba
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cF+84)))
	if lp&536870912 != 0 {
		goto bb
	}
ba:
	if cF == 20193232 {
		goto bc
	}
	lq = Fn2627(m, cF, 20193232)
	a = m.M
	if lq == 0 {
		goto H
	}
bc:
	lr = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, lr, 16792923)
	a = m.M
	cG = -1
I:
	if cG != 0 {
		cH = 0
		lt = m.G0
		hc = 16
		cI = lt - hc
		m.G0 = cI
		*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cH
		Fn4120(m, 16835767, cH, cH)
		a = m.M
		m.G0 = cI + hc
	}
	if A == 0 {
		goto q
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hd {
		goto q
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = he
	if he != 0 {
		goto q
	}
	Fn2144(m, A)
	a = m.M
q:
	lu = Fn4207(m, l0, 2, 1)
	a = m.M
	lv = m.G0
	hf = 32
	B = lv - hf
	m.G0 = B
	hg = *(*int32)(unsafe.Add(a, uint32(e+3736)))
	if hg&hf != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e+3816)))
	if hh == 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(hh+8)))
	if hi < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = hi
	hj = 0
	lw = *(*int32)(unsafe.Add(a, _consts[11]))
	hk = 16959837
	if hg&4 != 0 {
		goto bd
	}
	hl = 16892012
be:
	lx = Fn3426(m, lw, hk, hj, hk, hj, hl, B+16)
	a = m.M
	if lx == 0 {
		goto bf
	}
	Fn4119(m, 16876780, 0)
	a = m.M
bf:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(e+3736))))
	if ly&4 == 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e+3816)))
	n = Fn2153(m, lz)
	a = m.M
	if n != 0 {
		goto bg
	}
	Fn4119(m, 16930442, 0)
	a = m.M
a:
	m.G0 = B + 32
	if d == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if R+-1 < 0 {
		goto J
	}
	if f == 0 {
		goto bh
	}
	cJ = R<<2 + -4
	hs = R
bi:
	lA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(lA+cJ)))
	lB = *(*int32)(unsafe.Add(a, uint32(ht+20)))
	k = *(*int32)(unsafe.Add(a, uint32(lB+8)))
	if k == 20198636 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au < 1 {
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ht+16)))
	if 1073741823 < uint32(au) {
		cK = au
		goto bj
	}
	hv = au + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	cK = hv
bj:
	hw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	lC = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	if hw == lC {
		goto bk
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	if hw != lD {
		goto bl
	}
bk:
	if 1073741823 < uint32(cK) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cK + -1
c:
	hB = hs + -1
	if 0 < hB {
		cJ = cJ + -4
		hs = hB
		goto bi
	}
J:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hJ {
		goto r
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hK
	if hK != 0 {
		goto r
	}
	Fn2144(m, d)
	a = m.M
r:
	if f == 0 {
		goto bm
	}
	hL = 0
	lN = m.G0
	hM = 16
	cO = lN - hM
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = hL
	lO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5038(m, 20299796, lO, 17053935, hL)
	a = m.M
	m.G0 = cO + hM
	lP = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	Fn2112(m, lP)
	a = m.M
	hN = 0
	lQ = m.G0
	hO = 16
	cP = lQ - hO
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = hN
	lR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5038(m, 20299796, lR, 17054023, hN)
	a = m.M
	m.G0 = cP + hO
bn:
	lT = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	Fn2112(m, lT)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e+3852)))
	if aw == 0 {
		goto K
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if hP < 1 {
		h1 = aw
		h2 = hP
		goto bo
	}
	hQ = 0
	cQ = hQ
	hR = aw
	hS = hQ
bp:
	lU = *(*int32)(unsafe.Add(a, uint32(hR+12)))
	hT = *(*int32)(unsafe.Add(a, uint32(lU+cQ)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+4)))
	if hU == 20198044 {
		goto bq
	}
	lV = Fn2627(m, hU, 20198044)
	a = m.M
	if lV == 0 {
		goto f
	}
bq:
	hV = Fn2109(m, hT)
	a = m.M
	if hV == 0 {
		goto f
	}
	hW = hV + 16
	ax = *(*int32)(unsafe.Add(a, uint32(hW)))
	if ax == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto f
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto f
	}
	Fn2144(m, ax)
	a = m.M
f:
	hZ = hS + 1
	cR = *(*int32)(unsafe.Add(a, uint32(e+3852)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	if hZ < h0 {
		cQ = cQ + 4
		hR = cR
		hS = hZ
		goto bp
	}
	h1 = cR
	h2 = h0
bo:
	cS = 0
	lW = Fn1573(m, h1, cS, h2, cS)
	a = m.M
	if lW == cS {
		goto K
	}
	Fn4119(m, 16788266, 0)
	a = m.M
K:
	h3 = e + 3888
	ay = *(*int32)(unsafe.Add(a, uint32(h3)))
	if ay == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h4 {
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h5
	if h5 != 0 {
		goto s
	}
	Fn2144(m, ay)
	a = m.M
s:
	h6 = e + 3892
	az = *(*int32)(unsafe.Add(a, uint32(h6)))
	if az == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h8
	if h8 != 0 {
		goto t
	}
	Fn2144(m, az)
	a = m.M
t:
	h9 = e + 3848
	cT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ia {
		goto L
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ib
	if ib != 0 {
		goto L
	}
	Fn2144(m, cT)
	a = m.M
L:
	lX = Fn4207(m, l0, 2, 1)
	a = m.M
ao:
	m.G0 = b + 464
	return
an:
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[12])))
	if ik == 0 {
		*(*int32)(unsafe.Add(a, uint32(S))) = aA
		il = *(*int32)(unsafe.Add(a, _consts[1]))
		im = Fn4103(m, il, 16958445, S)
		a = m.M
		aB = -1
		goto B
	}
	cV = cU + 16
	lY = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = lY & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aA))
	aB = ii
	goto B
ap:
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, is, r+12)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if it&32 != 0 {
		goto br
	}
	if aD == 20193232 {
		goto bs
	}
	iu = Fn2627(m, aD, 20193232)
	a = m.M
	if iu == 0 {
		goto bt
	}
bs:
	iv = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, iv, 16792923)
	a = m.M
	C = -1
M:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c6 {
		U = C
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c7
	if c7 != 0 {
		U = C
		goto l
	}
	Fn2144(m, aF)
	a = m.M
	U = C
	goto l
br:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4 + 1
bu:
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < c5 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = c5 + 1
bv:
	iw = Fn1792(m, c2, aE, iq)
	a = m.M
	C = iw
	goto M
bt:
	Fn4147(m, 16960634, 2799)
	a = m.M
	C = -1
	goto M
E:
	Fn2144(m, fz)
	a = m.M
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16888561
	ey = b + 288
	jG = m.G0
	ez = 16
	ba = jG - ez
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ey
	jH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5016(m, 20299796, jH, 17054355, ey)
	a = m.M
	m.G0 = ba + ez
	jI = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	eA = b + 460
	J = Fn3052(m, 16965614)
	a = m.M
	if J != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eD = -1
bx:
	if !(0 <= eD) {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = 16888561
		eE = b + 272
		jK = m.G0
		eF = 16
		bb = jK - eF
		m.G0 = bb
		*(*int32)(unsafe.Add(a, uint32(bb)+12)) = eE
		Fn4120(m, 16857055, eE, 0)
		a = m.M
		m.G0 = bb + eF
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if eG != 0 {
		al = eG
		goto by
	}
	eH = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < eH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = eH + 1
bz:
	eI = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eI
	al = eI
by:
	eJ = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	jL = m.G0
	v = jL - 16
	m.G0 = v
	eK = Fn3052(m, 16888561)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eK
	if eK != 0 {
		goto bA
	}
	am = -1
u:
	m.G0 = v + 16
	if !(-1 < am) {
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16888561
		eP = b + 256
		jR = m.G0
		eQ = 16
		bf = jR - eQ
		m.G0 = bf
		*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eP
		Fn4120(m, 16857055, eP, 0)
		a = m.M
		m.G0 = bf + eQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eS
	if eS != 0 {
		goto N
	}
	Fn2144(m, bg)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 16787839
	eT = b + 240
	jS = m.G0
	eU = 16
	bh = jS - eU
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = eT
	jT = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5016(m, 20299796, jT, 17054355, eT)
	a = m.M
	m.G0 = bh + eU
	jU = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	eV = b + 460
	L = Fn3052(m, 16963936)
	a = m.M
	if L != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eY = -1
bC:
	if !(-1 < eY) {
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16787839
		eZ = b + 224
		jW = m.G0
		e0 = 16
		bi = jW - e0
		m.G0 = bi
		*(*int32)(unsafe.Add(a, uint32(bi)+12)) = eZ
		Fn4120(m, 16857055, eZ, 0)
		a = m.M
		m.G0 = bi + e0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if e1 != 0 {
		an = e1
		goto bD
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < e2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = e2 + 1
bE:
	e3 = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e3
	an = e3
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	jX = m.G0
	w = jX - 16
	m.G0 = w
	e5 = Fn3052(m, 16787839)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e5
	if e5 != 0 {
		goto bF
	}
	ao = -1
v:
	m.G0 = w + 16
	if !(-1 < ao) {
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = 16787839
		fa = b + 208
		j3 = m.G0
		fb = 16
		bm = j3 - fb
		m.G0 = bm
		*(*int32)(unsafe.Add(a, uint32(bm)+12)) = fa
		Fn4120(m, 16857055, fa, 0)
		a = m.M
		m.G0 = bm + fb
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+460))
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fd
	if fd != 0 {
		goto O
	}
	Fn2144(m, bn)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16859903
	fe = b + 192
	j4 = m.G0
	ff = 16
	bo = j4 - ff
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = fe
	j5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5016(m, 20299796, j5, 17054355, fe)
	a = m.M
	m.G0 = bo + ff
	j6 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	fg = b + 460
	O = Fn3052(m, 16965245)
	a = m.M
	if O != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fj = -1
bH:
	if !(-1 < fj) {
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16859903
		fk = b + 176
		j8 = m.G0
		fl = 16
		bp = j8 - fl
		m.G0 = bp
		*(*int32)(unsafe.Add(a, uint32(bp)+12)) = fk
		Fn4120(m, 16857055, fk, 0)
		a = m.M
		m.G0 = bp + fl
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fm != 0 {
		ap = fm
		goto bI
	}
	fn = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < fn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = fn + 1
bJ:
	fo = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fo
	ap = fo
bI:
	fp = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	j9 = m.G0
	x = j9 - 16
	m.G0 = x
	fq = Fn3052(m, 16859903)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fq
	if fq != 0 {
		goto bK
	}
	aq = -1
w:
	m.G0 = x + 16
	if !(-1 < aq) {
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16859903
		fv = b + 160
		kf = m.G0
		fw = 16
		bt = kf - fw
		m.G0 = bt
		*(*int32)(unsafe.Add(a, uint32(bt)+12)) = fv
		Fn4120(m, 16857055, fv, 0)
		a = m.M
		m.G0 = bt + fw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+460))
	fx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fx {
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fy
	if fy != 0 {
		goto i
	}
	fz = bu
	goto E
aB:
	jd = Fn1799(m, jc, D, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		goto P
	}
	Fn2144(m, D)
	a = m.M
P:
	dG = jd
	goto aC
aF:
	jg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, jg, s+12)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if jh&32 != 0 {
		goto bL
	}
	if aT == 20193232 {
		goto bM
	}
	ji = Fn2627(m, aT, 20193232)
	a = m.M
	if ji == 0 {
		goto bN
	}
bM:
	jj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jj, 16792923)
	a = m.M
	E = -1
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dQ {
		ag = E
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dR
	if dR != 0 {
		ag = E
		goto m
	}
	Fn2144(m, aV)
	a = m.M
	ag = E
	goto m
bL:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO + 1
bO:
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dP + 1
bP:
	jk = Fn1792(m, dM, aU, af)
	a = m.M
	E = jk
	goto Q
bN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto Q
aG:
	jn = Fn1799(m, jm, F, dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto R
	}
	Fn2144(m, F)
	a = m.M
R:
	dZ = jn
	goto aH
aK:
	jq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, jq, t+12)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if jr&32 != 0 {
		goto bQ
	}
	if aZ == 20193232 {
		goto bR
	}
	js = Fn2627(m, aZ, 20193232)
	a = m.M
	if js == 0 {
		goto bS
	}
bR:
	jt = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jt, 16792923)
	a = m.M
	G = -1
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		ai = G
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		ai = G
		goto n
	}
	Fn2144(m, a1)
	a = m.M
	ai = G
	goto n
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d7 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7 + 1
bT:
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d8 + 1
bU:
	ju = Fn1792(m, d5, a0, ah)
	a = m.M
	G = ju
	goto S
bS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	G = -1
	goto S
aL:
	jx = Fn1799(m, jw, H, ef)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eh
	if eh != 0 {
		goto T
	}
	Fn2144(m, H)
	a = m.M
T:
	ei = jx
	goto aM
aP:
	jA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, jA, u+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(eo+4)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if jB&32 != 0 {
		goto bV
	}
	if a5 == 20193232 {
		goto bW
	}
	jC = Fn2627(m, a5, 20193232)
	a = m.M
	if jC == 0 {
		goto bX
	}
bW:
	jD = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jD, 16792923)
	a = m.M
	I = -1
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		ak = I
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = et
	if et != 0 {
		ak = I
		goto o
	}
	Fn2144(m, a7)
	a = m.M
	ak = I
	goto o
bV:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er + 1
bZ:
	jE = Fn1792(m, eo, a6, aj)
	a = m.M
	I = jE
	goto U
bX:
	Fn4147(m, 16960634, 2799)
	a = m.M
	I = -1
	goto U
bw:
	jJ = Fn1799(m, jI, J, eA)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eB {
		goto V
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eC
	if eC != 0 {
		goto V
	}
	Fn2144(m, J)
	a = m.M
V:
	eD = jJ
	goto bx
bA:
	jM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, jM, v+12)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(eJ+4)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if jN&32 != 0 {
		goto b0
	}
	if bc == 20193232 {
		goto b1
	}
	jO = Fn2627(m, bc, 20193232)
	a = m.M
	if jO == 0 {
		goto b2
	}
b1:
	jP = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jP, 16792923)
	a = m.M
	K = -1
W:
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eN {
		am = K
		goto u
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eO
	if eO != 0 {
		am = K
		goto u
	}
	Fn2144(m, be)
	a = m.M
	am = K
	goto u
b0:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eL + 1
b3:
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eM + 1
b4:
	jQ = Fn1792(m, eJ, bd, al)
	a = m.M
	K = jQ
	goto W
b2:
	Fn4147(m, 16960634, 2799)
	a = m.M
	K = -1
	goto W
bB:
	jV = Fn1799(m, jU, L, eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto X
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto X
	}
	Fn2144(m, L)
	a = m.M
X:
	eY = jV
	goto bC
bF:
	jY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, jY, w+12)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if jZ&32 != 0 {
		goto b5
	}
	if bj == 20193232 {
		goto b6
	}
	j0 = Fn2627(m, bj, 20193232)
	a = m.M
	if j0 == 0 {
		goto b7
	}
b6:
	j1 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, j1, 16792923)
	a = m.M
	N = -1
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e8 {
		ao = N
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e9
	if e9 != 0 {
		ao = N
		goto v
	}
	Fn2144(m, bl)
	a = m.M
	ao = N
	goto v
b5:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6 + 1
b8:
	e7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = e7 + 1
b9:
	j2 = Fn1792(m, e4, bk, an)
	a = m.M
	N = j2
	goto Y
b7:
	Fn4147(m, 16960634, 2799)
	a = m.M
	N = -1
	goto Y
bG:
	j7 = Fn1799(m, j6, O, fg)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto Z
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto Z
	}
	Fn2144(m, O)
	a = m.M
Z:
	fj = j7
	goto bH
bK:
	ka = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, ka, x+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if kb&32 != 0 {
		goto ca
	}
	if bq == 20193232 {
		goto cb
	}
	kc = Fn2627(m, bq, 20193232)
	a = m.M
	if kc == 0 {
		goto cc
	}
cb:
	kd = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, kd, 16792923)
	a = m.M
	P = -1
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ft {
		aq = P
		goto w
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fu
	if fu != 0 {
		aq = P
		goto w
	}
	Fn2144(m, bs)
	a = m.M
	aq = P
	goto w
ca:
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fr {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fr + 1
cd:
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fs + 1
ce:
	ke = Fn1792(m, fp, br, ap)
	a = m.M
	P = ke
	goto aa
cc:
	Fn4147(m, 16960634, 2799)
	a = m.M
	P = -1
	goto aa
cf:
	d = fB
	goto aS
aQ:
	fC = Fn4220(m, 20187664)
	a = m.M
	if fC == 0 {
		goto cf
	}
	o = fC
	goto aR
aU:
	if f == 0 {
		goto ab
	}
cg:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cd = *(*int32)(unsafe.Add(a, uint32(k0+4)))
	if cd == 20198044 {
		goto ch
	}
	gL = 20198044
	ce = *(*int32)(unsafe.Add(a, uint32(cd+172)))
	if ce != 0 {
		goto ci
	}
	cf = cd
cj:
	if cf != gL {
		goto ck
	}
	ci = 1
ac:
	if ci == 0 {
		goto cl
	}
ch:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+456))
	k2 = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2+87))))
	if k3&16 == 0 {
		gS = cj
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = 16
	gR = b + ck
	k4 = m.G0
	cl = k4 - ck
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = gR
	k5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5038(m, 20299796, k5, 17056190, gR)
	a = m.M
	m.G0 = cl + ck
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	gS = k6
cm:
	k7 = Fn510(m, g, gS, 20198636)
	a = m.M
	if !(-1 < k7) {
		cm = 0
		k8 = m.G0
		gT = 16
		cn = k8 - gT
		m.G0 = cn
		*(*int32)(unsafe.Add(a, uint32(cn)+12)) = cm
		Fn4120(m, 16844859, cm, cm)
		a = m.M
		m.G0 = cn + gT
	}
cl:
	k9 = Fn1785(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if k9 != 0 {
		goto cg
	}
	goto b
aT:
	y = Fn571(m, g)
	a = m.M
	if y == 0 {
		goto cn
	}
	f8 = Fn572(m, y)
	a = m.M
	if f8 == 0 {
		goto co
	}
	h = f8
cp:
	z = Fn504(m, g, h)
	a = m.M
	if z != 0 {
		goto cq
	}
	bQ = 0
	kG = m.G0
	f9 = 16
	bR = kG - f9
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bQ
	Fn4120(m, 16844859, bQ, bQ)
	a = m.M
	m.G0 = bR + f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ga {
		goto j
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gb
	if gb == 0 {
		goto ad
	}
j:
	gD = Fn572(m, y)
	a = m.M
	if gD != 0 {
		h = gD
		goto cp
	}
co:
	gE = 0
	kW = *(*int32)(unsafe.Add(a, _consts[2]))
	gF = *(*int32)(unsafe.Add(a, uint32(kW+88)))
	if gF == gE {
		gG = gE
		goto cr
	}
	kX = *(*int32)(unsafe.Add(a, uint32(gF+4)))
	gG = kX
cr:
	if gG != 0 {
		b9 = 0
		kY = m.G0
		gH = 16
		ca = kY - gH
		m.G0 = ca
		*(*int32)(unsafe.Add(a, uint32(ca)+12)) = b9
		Fn4120(m, 16844859, b9, b9)
		a = m.M
		m.G0 = ca + gH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gI {
		goto b
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gJ
	if gJ != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
	goto b
x:
	bD = bC
	goto F
aX:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if fO < 1 {
		bC = fN
		goto x
	}
	bB = bz + 16
	fP = fO
cs:
	ko = *(*int32)(unsafe.Add(a, uint32(bB)))
	if ko == fL {
		goto ct
	}
	fQ = fP + -1
	if fQ == 0 {
		bC = fN
		goto x
	}
	bB = bB + 4
	fP = fQ
	goto cs
cu:
	bC = 0
	goto x
aZ:
	fM = *(*int32)(unsafe.Add(a, uint32(bA+128)))
	if fM != 0 {
		bA = fM
		goto aY
	}
	goto cu
ct:
	bD = 1
	goto F
a2:
	bM = 0
	kB = m.G0
	f6 = 16
	bN = kB - f6
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bM
	Fn4120(m, 16844859, bM, bM)
	a = m.M
	m.G0 = bN + f6
	goto p
a5:
	if i == 0 {
		goto ae
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv+84)))
	if kw&33554432 == 0 {
		goto ae
	}
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fX + 1
cv:
	kx = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fY = d + 8
	bI = *(*int32)(unsafe.Add(a, uint32(fY)))
	if kx <= bI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = bI + 1
	ky = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ky+bI<<2))) = i
	bJ = 0
af:
	if bJ < 0 {
		goto cx
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fZ {
		goto e
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		goto e
	}
cy:
	Fn2144(m, i)
	a = m.M
	goto e
cx:
	bK = 0
	kA = m.G0
	f1 = 16
	bL = kA - f1
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bK
	Fn4120(m, 16844859, bK, bK)
	a = m.M
	m.G0 = bL + f1
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f2 {
		goto e
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f3
	if f3 != 0 {
		goto e
	}
	goto cy
ae:
	Fn4147(m, 16960581, 569)
	a = m.M
	bJ = -1
	goto af
cw:
	kz = Fn1566(m, d, i)
	a = m.M
	bJ = kz
	goto af
cn:
	cb = 0
	kZ = m.G0
	gK = 16
	cc = kZ - gK
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = cb
	Fn4120(m, 16844859, cb, cb)
	a = m.M
	m.G0 = cc + gK
	goto b
ad:
	Fn2144(m, h)
	a = m.M
	goto j
cq:
	bS = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bS == 20198044 {
		goto cz
	}
	gc = 20198044
	bT = *(*int32)(unsafe.Add(a, uint32(bS+172)))
	if bT != 0 {
		goto cA
	}
	bU = bS
cB:
	if bU != gc {
		goto cC
	}
	bX = 1
ag:
	if bX == 0 {
		goto cD
	}
cz:
	if f == 0 {
		goto cE
	}
	kI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+87))))
	if kJ&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
		gi = b + 48
		kK = m.G0
		gj = 16
		bY = kK - gj
		m.G0 = bY
		*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gi
		kL = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn5038(m, 20299796, kL, 17056190, gi)
		a = m.M
		m.G0 = bY + gj
	}
cE:
	if d == 0 {
		goto k
	}
	q = Fn3353(m, 20228184, z, 0)
	a = m.M
	if q == 0 {
		goto cF
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gk + 1
cG:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gl + 1
cH:
	j = Fn2574(m, h, q)
	a = m.M
	if j != 0 {
		goto cI
	}
	bZ = 0
	kM = m.G0
	gm = 16
	b0 = kM - gm
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bZ
	Fn4120(m, 16844859, bZ, bZ)
	a = m.M
	m.G0 = b0 + gm
g:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
k:
	kU = Fn510(m, g, h, 20198636)
	a = m.M
	if !(-1 < kU) {
		b7 = 0
		kV = m.G0
		gy = 16
		b8 = kV - gy
		m.G0 = b8
		*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b7
		Fn4120(m, 16844859, b7, b7)
		a = m.M
		m.G0 = b8 + gy
	}
cD:
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto ah
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto ah
	}
	Fn2144(m, z)
	a = m.M
ah:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto j
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto j
	}
	goto ad
y:
	bX = bW
	goto ag
cA:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	if gf < 1 {
		bW = ge
		goto y
	}
	bV = bT + 16
	gg = gf
cJ:
	kH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if kH == gc {
		goto cK
	}
	gh = gg + -1
	if gh == 0 {
		bW = ge
		goto y
	}
	bV = bV + 4
	gg = gh
	goto cJ
cL:
	bW = 0
	goto y
cC:
	gd = *(*int32)(unsafe.Add(a, uint32(bU+128)))
	if gd != 0 {
		bU = gd
		goto cB
	}
	goto cL
cK:
	bX = 1
	goto ag
cF:
	b5 = 0
	kT = m.G0
	gx = 16
	b6 = kT - gx
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b5
	Fn4120(m, 16844859, b5, b5)
	a = m.M
	m.G0 = b6 + gx
	goto k
cI:
	if j == 0 {
		goto ai
	}
	kN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+84)))
	if kO&33554432 == 0 {
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gn + 1
cM:
	kP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gp = d + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if kP <= b1 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = b1 + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(kQ+b1<<2))) = j
	b2 = 0
aj:
	if b2 < 0 {
		goto cO
	}
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gq {
		goto g
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gr
	if gr != 0 {
		goto g
	}
cP:
	Fn2144(m, j)
	a = m.M
	goto g
cO:
	b3 = 0
	kS = m.G0
	gs = 16
	b4 = kS - gs
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b3
	Fn4120(m, 16844859, b3, b3)
	a = m.M
	m.G0 = b4 + gs
	gt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gt {
		goto g
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gu
	if gu != 0 {
		goto g
	}
	goto cP
ai:
	Fn4147(m, 16960581, 569)
	a = m.M
	b2 = -1
	goto aj
cN:
	kR = Fn1566(m, d, j)
	a = m.M
	b2 = kR
	goto aj
ab:
	la = *(*int32)(unsafe.Add(a, uint32(b)+452))
	co = *(*int32)(unsafe.Add(a, uint32(la+4)))
	if co == 20198044 {
		goto cQ
	}
	gU = 20198044
	cp = *(*int32)(unsafe.Add(a, uint32(co+172)))
	if cp != 0 {
		goto cR
	}
	cq = co
cS:
	if cq != gU {
		goto cT
	}
	ct = 1
ak:
	if ct == 0 {
		goto cU
	}
cQ:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+456))
	ld = Fn510(m, g, lc, 20198636)
	a = m.M
	if !(-1 < ld) {
		cu = 0
		le = m.G0
		g0 = 16
		cv = le - g0
		m.G0 = cv
		*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cu
		Fn4120(m, 16844859, cu, cu)
		a = m.M
		m.G0 = cv + g0
	}
cU:
	lf = Fn1785(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if lf != 0 {
		goto ab
	}
	goto b
z:
	ci = ch
	goto ac
ci:
	gN = 0
	gO = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	if gO < 1 {
		ch = gN
		goto z
	}
	cg = ce + 16
	gP = gO
cV:
	k1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if k1 == gL {
		goto cW
	}
	gQ = gP + -1
	if gQ == 0 {
		ch = gN
		goto z
	}
	cg = cg + 4
	gP = gQ
	goto cV
cX:
	ch = 0
	goto z
ck:
	gM = *(*int32)(unsafe.Add(a, uint32(cf+128)))
	if gM != 0 {
		cf = gM
		goto cj
	}
	goto cX
cW:
	ci = 1
	goto ac
A:
	ct = cs
	goto ak
cR:
	gW = 0
	gX = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if gX < 1 {
		cs = gW
		goto A
	}
	cr = cp + 16
	gY = gX
cY:
	lb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if lb == gU {
		goto cZ
	}
	gZ = gY + -1
	if gZ == 0 {
		cs = gW
		goto A
	}
	cr = cr + 4
	gY = gZ
	goto cY
c0:
	cs = 0
	goto A
cT:
	gV = *(*int32)(unsafe.Add(a, uint32(cq+128)))
	if gV != 0 {
		cq = gV
		goto cS
	}
	goto c0
cZ:
	ct = 1
	goto ak
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g
	lh = Fn873(m, 20286180, b+460, -2147483647, 0)
	a = m.M
	if lh != 0 {
		goto G
	}
	cw = 0
	li = m.G0
	g1 = 16
	cx = li - g1
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cw
	Fn4120(m, 16844736, cw, cw)
	a = m.M
	m.G0 = cx + g1
	goto G
a8:
	cA = 0
	at = Fn1844(m, cz, cA)
	a = m.M
	if at == cA {
		g9 = cA
		goto c1
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[6]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+3836)))
	g5 = g4 + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cB = at + -8
	*(*int32)(unsafe.Add(a, uint32(g6))) = cB
	g7 = at + -4
	ll = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g6 | ll&3
	g8 = g3 + 3824
	lm = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = lm + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = g4
	*(*int32)(unsafe.Add(a, uint32(g5))) = cB
	g9 = at
c1:
	A = g9
	goto a9
bb:
	ls = Fn1825(m, cE, hb, 1, 0)
	a = m.M
	cG = ls
	goto I
H:
	Fn4147(m, 16960634, 4369)
	a = m.M
	cG = -1
	goto I
bd:
	hl = 16876607
	goto be
bg:
	Q = Fn3091(m, n)
	a = m.M
	if Q != 0 {
		goto c2
	}
	Fn4119(m, 16930442, 0)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hm {
		goto a
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hn
	if hn != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
c2:
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 16
	Fn5015(m, 17054599, B)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ho {
		goto al
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hp
	if hp != 0 {
		goto al
	}
	Fn2144(m, n)
	a = m.M
al:
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto a
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto a
	}
	Fn2144(m, Q)
	a = m.M
	goto a
bh:
	cM = R<<2 + -4
	hC = R
c3:
	lI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+cM)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ+20)))
	l = *(*int32)(unsafe.Add(a, uint32(lK+8)))
	if l == 20198636 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av < 1 {
		goto d
	}
	if 1073741823 < uint32(av) {
		cN = av
		goto c4
	}
	hD = av + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = hD
	cN = hD
c4:
	hE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	lL = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	if hE == lL {
		goto am
	}
	lM = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	if hE == lM {
		goto am
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if hF == 0 {
		goto c5
	}
	Fn2112(m, hF)
	a = m.M
c5:
	hG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hG {
		goto d
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hH
	if hH != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	hI = hC + -1
	if 0 < hI {
		cM = cM + -4
		hC = hI
		goto c3
	}
	goto J
bl:
	lE = *(*int32)(unsafe.Add(a, uint32(hu+4)))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE+87))))
	if lF&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = hu
		lG = m.G0
		hx = 16
		cL = lG - hx
		m.G0 = cL
		*(*int32)(unsafe.Add(a, uint32(cL)+12)) = b
		lH = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn5038(m, 20299796, lH, 17056216, b)
		a = m.M
		m.G0 = cL + hx
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if hy == 0 {
		goto c6
	}
	Fn2112(m, hy)
	a = m.M
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hz {
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hA
	if hA != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
am:
	if 1073741823 < uint32(cN) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + -1
	goto d
bm:
	lS = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	Fn2112(m, lS)
	a = m.M
	goto bn
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a1, lK, d, J, eb, ec, ed, ee, cc, ef, lL, eg, lM, o, lN, bv int32
	var bw, lO, lP, eh, Y, ei, ej, ek, el, em, cd, en, lQ, eo, lR, e int32
	var a2, bx, K, ep, eq, er, es, ce, et, lS, eu, lT, p, by, L, ev int32
	var ew, ex, ey, cf, ez, lU, eA, lV, q, bz, N, eB, eC, eD, eE, cg int32
	var eF, lW, eG, lX, b, eH, bA, O, eI, eJ, eK, eL, ch, eM, lY, eN int32
	var lZ, r, l6, eO, bB, eP, eQ, bC, eR, eS, eT, l7, l8, l9, ma, bD int32
	var a3, mb, mc, eU, md, eV, me, eW, eX, mf, mg, mh, eY, eZ, mi, e0 int32
	var e1, ci, e2, mj, a4, mk, ml, e3, e4, mm, mn, mo, mp, mq, mr, ms int32
	var e5, mt, mu, mv, mw, mx, e6, c, my, mz, mA, e7, e8, mB, e9, fa int32
	var cj, fb, mC, a5, mD, mE, fc, fd, mF, mG, mH, mI, mJ, mK, mL, fe int32
	var mM, mN, mO, mP, mQ, am, ck, mR, mS, mT, ff, fg, mU, cl, fh, fi int32
	var fj, fk, mV, mW, fl, mX, mY, mZ, m0, m1, fm, fn, fo, fp, cm, fq int32
	var m2, fr, m3, m4, cn, fs, m5, m6, ft, fu, m7, m8, fv, fw, m9, fx int32
	var fy, co, fz, na, a6, nb, nc, fA, fB, nd, ne, nf, ng, nh, ni, nj int32
	var fC, nk, nl, nm, nn, no, np, aK, cp, nq, nr, ns, nt, fD, fE, aL int32
	var nu, fF, nv, fG, cq, fH, fI, nw, an, nx, ny, nz, fJ, fK, nA, fL int32
	var fM, cr, fN, nB, a7, nC, nD, fO, fP, nE, nF, nG, nH, nI, nJ, nK int32
	var fQ, nL, nM, nN, nO, nP, fR, nQ, aM, cs, nR, nS, nT, nU, fS, fT int32
	var aN, nV, fU, nW, fV, ct, fW, fX, nX, ao, nY, nZ, fY, n0, fZ, f0 int32
	var n1, f1, f2, cu, f3, n2, a8, n3, n4, f4, f5, n5, n6, n7, n8, n9 int32
	var oa, ob, f6, oc, od, oe, of, og, ap, cv, oh, oi, oj, f7, f8, ok int32
	var cw, f9, ga, cx, gb, ol, om, gc, on, oo, op, oq, or, gd, ge, gf int32
	var gg, cy, gh, os, gi, ot, ou, cz, aq, cA, ov, ow, ox, gj, gk, oy int32
	var cB, gl, gm, gn, gp, oz, oA, gq, oB, oC, oD, oE, oF, gr, gs, gt int32
	var gu, cC, gv, oG, gw, oH, oI, cD, gx, oJ, oK, gy, gz, oL, oM, gA int32
	var oN, oO, oP, oQ, oR, gB, gC, gD, gE, cE, gF, oS, gG, oT, oU, cF int32
	var gH, oV, oW, gI, cG, cH, oX, ar, cI, oY, oZ, o0, gJ, gK, aO, o1 int32
	var gL, gM, o2, gN, o3, gO, gP, o4, gQ, gR, gS, o5, a9, gT, gU, gV int32
	var bE, bF, cJ, gW, o6, bG, bH, o7, o8, cK, gX, gY, gZ, o9, g0, pa int32
	var g1, pb, cL, as, cM, pc, pd, pe, g2, g3, pf, bI, g4, g5, g6, cN int32
	var at, cO, pg, ph, pi, g7, g8, pj, bJ, g9, ha, hb, hc, pk, aP, cP int32
	var pl, pm, pn, po, hd, he, aQ, pp, hf, pq, hg, cQ, hh, hi, pr, au int32
	var av, cR, ps, pt, pu, hj, hk, pv, cS, hl, hm, cT, hn, pw, px, ho int32
	var py, pz, pA, pB, pC, hp, hq, hr, hs, cU, ht, pD, hu, pE, pF, cV int32
	var ba, pG, aR, cW, pH, pI, pJ, pK, hv, hw, aS, pL, hx, pM, hy, cX int32
	var hz, hA, pN, aw, w, cY, pO, pP, pQ, hB, hC, pR, bK, hD, hE, hF int32
	var cZ, pS, pT, pU, hG, hH, pV, bL, hI, hJ, hK, Z, pW, pX, pY, bM int32
	var hL, hM, bN, hN, hO, bO, hP, hQ, c0, hR, pZ, p0, hS, p1, p2, p3 int32
	var p4, p5, hT, hU, hV, hW, c1, hX, p6, hY, p7, p8, c2, c3, hZ, p9 int32
	var qa, h0, qb, qc, qd, qe, qf, h1, h2, h3, h4, c4, h5, qg, h6, qh int32
	var qi, c5, c6, h7, qj, qk, h8, ql, qm, qn, qo, qp, h9, ia, ib, ic int32
	var c7, id, qq, ie, qr, qs, c8, ig, ih, ii, bP, qt, qu, ij, qv, s int32
	var ik, P, E, t, C, F, G, qw, bQ, c9, il, qx, aT, da, qy, qz int32
	var im, in, db, qA, qB, qC, dc, dd, x, io, qD, ip, iq, ir, is, it int32
	var iu, iv, de, iw, qE, ix, qF, bR, Q, bb, y, iy, qG, iz, iA, iB int32
	var iC, iD, iE, iF, df, iG, qH, iH, qI, bS, u, dg, z, iI, qJ, iJ int32
	var iK, iL, iM, iN, iO, iP, dh, iQ, qK, iR, qL, bT, aa, di, A, iS int32
	var qM, iT, iU, iV, iW, iX, iY, iZ, dj, i0, qN, i1, qO, bU, ab, qP int32
	var i2, i3, i4, i5, i6, i7, i8, bc, qQ, qR, dk, bV, ac, ax, ad, ae int32
	var qS, qT, bW, aU, qU, qV, i9, qW, ja, qX, jb, dl, dm, jc, qY, qZ int32
	var jd, q0, q1, q2, q3, q4, je, jf, jg, jh, dn, ji, q5, jj, q6, q7 int32
	var do, dp, dq, bd, q8, ay, dr, q9, ra, rb, jk, jl, bX, aV, rc, jm int32
	var jn, rd, jo, re, jp, jq, rf, jr, js, jt, rg, rh, af, ju, ri, jv int32
	var rj, jw, jx, rk, bY, jy, ds, jz, rl, jA, rm, jB, rn, dt, bZ, jC int32
	var du, jD, ro, jE, rp, jF, rq, dv, b0, jG, dw, jH, rr, jI, rs, jJ int32
	var rt, dx, jK, ru, rv, jL, jM, dy, jN, jO, dz, rw, rx, jP, ry, be int32
	var rz, rA, jQ, jR, dA, jS, jT, rB, rC, jU, bf, rD, dB, jV, aW, jW int32
	var jX, rE, dC, rF, jY, rG, rH, jZ, dD, j0, b1, j1, dE, j2, rI, j3 int32
	var rJ, j4, rK, dF, b2, j5, dG, j6, rL, j7, rM, j8, rN, b3, j9, ka int32
	var aX, ag, R, S, T, az, kb, dH, dI, rO, rP, rQ, kc, kd, rR, dJ int32
	var dK, b4, dL, aA, dM, dN, rS, rT, rU, ke, kf, rV, dO, kg, kh, rW int32
	var b5, bg, rX, rY, ki, rZ, kj, r0, kk, r1, aB, kl, dP, dQ, r2, r3 int32
	var r4, km, kn, r5, dR, dS, b6, dT, aC, r6, ko, r7, r8, kp, dU, kq int32
	var kr, b7, dV, r9, sa, ks, sb, bh, sc, sd, kt, ku, dW, kv, kw, se int32
	var sf, kx, bi, sg, dX, ky, dY, dZ, kz, sh, d0, si, kA, sj, sk, kB int32
	var aD, ah, ai, aj, sl, sm, sn, bj, so, kC, kD, kE, sp, bk, sq, kF int32
	var kG, kH, sr, bl, ss, kI, kJ, kK, d1, kL, kM, st, su, b8, kN, kO int32
	var kP, kQ, kR, kS, kT, H, kU, kV, U, V, D, I, v, W, X, b9 int32
	var d2, bm, bn, ak, sv, kW, sw, d3, sx, sy, sz, bo, d4, kX, kY, sA int32
	var sB, d5, bp, d6, d7, sC, B, bq, sD, sE, sF, sG, kZ, sH, k0, k1 int32
	var sI, k2, k3, sJ, sK, k4, sL, sM, sN, al, k5, k6, ca, sO, k7, sP int32
	var k8, k9, la, sQ, sR, lb, lc, ld, sS, sT, le, lf, lg, lh, sU, sV int32
	var br, li, lj, sW, lk, sX, ll, lm, d8, sY, cb, d9, ln, lo, aY, aZ int32
	var lp, lq, lr, ls, lt, lu, bs, lv, lw, lx, ea, f, g, h, i, j int32
	var k, l, n, ly, lz, aE, aF, a0, aG, aH, aI, aJ, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, bt, bu int32
	_, _, _, _, _, _, _, _, _, _, _, _ = mh, mA, m8, nv, nz, nW, n0, o4, pq, pM, rf, rg
	a1 = 0
	lK = m.G0
	d = lK - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a1
	J = Fn2624(m, 20213584, a1)
	a = m.M
	if J == a1 {
		o = a1
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(J+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(J+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(J+20))) = J + 32
	*(*int32)(unsafe.Add(a, uint32(J+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(J+8))) = 0
	eb = *(*int32)(unsafe.Add(a, _consts[6]))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+3836)))
	ed = ec + 4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cc = J + -8
	*(*int32)(unsafe.Add(a, uint32(ee))) = cc
	ef = J + -4
	lL = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ee | lL&3
	eg = eb + 3824
	lM = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = lM + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ec
	*(*int32)(unsafe.Add(a, uint32(ed))) = cc
	o = J
bN:
	if o == 0 {
		bt = d
		bu = a1
		goto m
	}
	lN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13])))
	if bw == lN {
		goto bO
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13]))) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14]))) = lP + -1
	Fn2197(m, bw)
	a = m.M
	Y = bw
bP:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[6]))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+3836)))
	el = ek + 4
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cd = Y + -8
	*(*int32)(unsafe.Add(a, uint32(em))) = cd
	en = Y + -4
	lQ = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = em | lQ&3
	*(*int32)(unsafe.Add(a, uint32(Y+28))) = ei
	*(*int32)(unsafe.Add(a, uint32(Y+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ei
	eo = ej + 3824
	lR = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = lR + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ek
	*(*int32)(unsafe.Add(a, uint32(el))) = cd
	e = Y
bQ:
	if e != 0 {
		goto bR
	}
	a2 = 0
	aE = d
	aF = a2
	a0 = o
	aG = a2
	aH = a2
	aI = a2
	aJ = a2
C:
	lA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lA {
		goto ac
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lB
	if lB != 0 {
		goto ac
	}
	Fn2144(m, a0)
	a = m.M
ac:
	if aJ == 0 {
		goto D
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lC {
		goto D
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lD
	if lD != 0 {
		goto D
	}
	Fn2144(m, aJ)
	a = m.M
D:
	if aI == 0 {
		goto E
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lE {
		goto E
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lF
	if lF != 0 {
		goto E
	}
	Fn2144(m, aI)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lG {
		goto F
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lH
	if lH != 0 {
		goto F
	}
	Fn2144(m, aH)
	a = m.M
F:
	if aG == 0 {
		bt = aE
		bu = aF
		goto m
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lI {
		bt = aE
		bu = aF
		goto m
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lJ
	if lJ != 0 {
		bt = aE
		bu = aF
		goto m
	}
	Fn2144(m, aG)
	a = m.M
	bt = aE
	bu = aF
m:
	m.G0 = bt + 80
	return bu
bR:
	bx = 0
	K = Fn2624(m, 20213584, bx)
	a = m.M
	if K == bx {
		p = bx
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(K+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(K+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(K+20))) = K + 32
	*(*int32)(unsafe.Add(a, uint32(K+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(K+8))) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+3836)))
	er = eq + 4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ce = K + -8
	*(*int32)(unsafe.Add(a, uint32(es))) = ce
	et = K + -4
	lS = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = es | lS&3
	eu = ep + 3824
	lT = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = lT + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eq
	*(*int32)(unsafe.Add(a, uint32(er))) = ce
	p = K
bS:
	if p == 0 {
		lx = bx
		goto ad
	}
	by = 0
	L = Fn2624(m, 20213584, by)
	a = m.M
	if L == by {
		q = by
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(L+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(L+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(L+20))) = L + 32
	*(*int32)(unsafe.Add(a, uint32(L+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(L+8))) = 0
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+3836)))
	ex = ew + 4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cf = L + -8
	*(*int32)(unsafe.Add(a, uint32(ey))) = cf
	ez = L + -4
	lU = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey | lU&3
	eA = ev + 3824
	lV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = lV + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ew
	*(*int32)(unsafe.Add(a, uint32(ex))) = cf
	q = L
bT:
	if q == 0 {
		lx = by
		goto ad
	}
	bz = 0
	N = Fn2624(m, 20213584, bz)
	a = m.M
	if N == bz {
		b = bz
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(N+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(N+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(N+20))) = N + 32
	*(*int32)(unsafe.Add(a, uint32(N+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(N+8))) = 0
	eB = *(*int32)(unsafe.Add(a, _consts[6]))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+3836)))
	eD = eC + 4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	cg = N + -8
	*(*int32)(unsafe.Add(a, uint32(eE))) = cg
	eF = N + -4
	lW = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE | lW&3
	eG = eB + 3824
	lX = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = lX + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eC
	*(*int32)(unsafe.Add(a, uint32(eD))) = cg
	b = N
bU:
	if b != 0 {
		goto bV
	}
	eH = 0
	f = d
	g = bz
	h = o
	i = e
	j = eH
	k = q
	l = p
	n = eH
a:
	ly = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ly {
		aE = f
		aF = g
		a0 = h
		aG = j
		aH = k
		aI = l
		aJ = n
		goto C
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lz
	if lz != 0 {
		aE = f
		aF = g
		a0 = h
		aG = j
		aH = k
		aI = l
		aJ = n
		goto C
	}
	Fn2144(m, i)
	a = m.M
	aE = f
	aF = g
	a0 = h
	aG = j
	aH = k
	aI = l
	aJ = n
	goto C
bO:
	eh = Fn4220(m, 20190240)
	a = m.M
	if eh != 0 {
		Y = eh
		goto bP
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto bQ
ad:
	ea = 0
	f = d
	g = ea
	h = o
	i = e
	j = ea
	k = ea
	l = p
	n = lx
	goto a
bV:
	bA = 0
	O = Fn2624(m, 20213584, bA)
	a = m.M
	if O == bA {
		r = bA
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(O+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(O+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(O+20))) = O + 32
	*(*int32)(unsafe.Add(a, uint32(O+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(O+8))) = 0
	eI = *(*int32)(unsafe.Add(a, _consts[6]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+3836)))
	eK = eJ + 4
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ch = O + -8
	*(*int32)(unsafe.Add(a, uint32(eL))) = ch
	eM = O + -4
	lY = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL | lY&3
	eN = eI + 3824
	lZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = lZ + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eK))) = ch
	r = O
bW:
	if r == 0 {
		f = d
		g = bA
		h = o
		i = e
		j = 0
		k = q
		l = p
		n = b
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l6 != 1 {
		goto n
	}
	eO = 0
	bB = Fn541(m, p, l3, 112, 60, 16999213)
	a = m.M
	if bB == 0 {
		f = d
		g = eO
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eP {
		goto ae
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eQ
	if eQ != 0 {
		goto ae
	}
	Fn2144(m, bB)
	a = m.M
ae:
	if l1 == 0 {
		goto n
	}
	bC = Fn541(m, b, l1, 112, 60, 16999213)
	a = m.M
	if bC == 0 {
		f = d
		g = eO
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS
	if eS != 0 {
		goto n
	}
	Fn2144(m, bC)
	a = m.M
n:
	eT = l0 + 12
	l7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	l8 = Fn1785(m, l7, d+56, d+64, d+60, 0)
	a = m.M
	if l8 == 0 {
		goto af
	}
bX:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ma = m.G0
	bD = ma - 16
	m.G0 = bD
	a3 = Fn1653(m, l9, bD+12)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if mb == 0 {
		goto bY
	}
	mc = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, mc, 16900847)
	a = m.M
bY:
	m.G0 = bD + 16
	if a3 != -1 {
		goto bZ
	}
	eU = 0
	md = *(*int32)(unsafe.Add(a, _consts[2]))
	eV = *(*int32)(unsafe.Add(a, uint32(md+88)))
	if eV == eU {
		eW = eU
		goto b0
	}
	me = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	eW = me
b0:
	if eW == 0 {
		goto b1
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
af:
	pY = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	switch pY {
	case 0, 3, 4, 5, 6:
		goto b2
	case 1:
		goto b3
	default:
	}
G:
	if l1 == 0 {
		goto o
	}
	bN = Fn541(m, b, l1, 112, 60, 16999213)
	a = m.M
	if bN != 0 {
		goto b4
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
bZ:
	e6 = a3 & 8
	c = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if a3&1 == 0 {
		goto b5
	}
	if e6 == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[16]))
	mA = Fn4103(m, mz, 16895266, d+48)
	a = m.M
	e7 = l0 + 32
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	mB = *(*int32)(unsafe.Add(a, uint32(e8+8)))
	if mB < 1 {
		goto ag
	}
	e9 = 0
	fa = e8
	cj = e9
	fb = e9
b7:
	mC = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(mC+cj)))
	mD = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	mE = Fn3167(m, mD, c)
	a = m.M
	if mE == 0 {
		goto b8
	}
	fc = fb + 1
	fd = *(*int32)(unsafe.Add(a, uint32(e7)))
	mF = *(*int32)(unsafe.Add(a, uint32(fd+8)))
	if mF <= fc {
		goto ag
	}
	fa = fd
	cj = cj + 4
	fb = fc
	goto b7
b1:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	mf = 0
	mg = *(*int32)(unsafe.Add(a, _consts[16]))
	mh = Fn4103(m, mg, 16895266, d)
	a = m.M
	eY = l0 + 32
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	mi = *(*int32)(unsafe.Add(a, uint32(eZ+8)))
	if mi < 1 {
		goto ah
	}
	e0 = 0
	e1 = eZ
	ci = e0
	e2 = e0
b9:
	mj = *(*int32)(unsafe.Add(a, uint32(e1+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(mj+ci)))
	mk = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	ml = Fn3167(m, mk, eX)
	a = m.M
	if ml == 0 {
		goto ca
	}
	e3 = e2 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	mm = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	if mm <= e3 {
		goto ah
	}
	e1 = e4
	ci = ci + 4
	e2 = e3
	goto b9
ai:
	f = d
	g = mf
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ah:
	mx = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, mx, 16890118)
	a = m.M
	goto ai
ca:
	mn = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	mq = Fn1654(m, mp)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	ms = Fn1654(m, mr)
	a = m.M
	e5 = 1
	mt = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	mu = Fn1654(m, mt)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	mw = Fn1654(m, mv)
	a = m.M
	Fn4160(m, mo, mq, ms+e5, mu, mw+e5)
	a = m.M
	goto ai
c:
	pW = *(*int32)(unsafe.Add(a, uint32(eT)))
	pX = Fn1785(m, pW, d+56, d+64, d+60, 0)
	a = m.M
	if pX != 0 {
		goto bX
	}
	goto af
b5:
	if e6 == 0 {
		goto cb
	}
	if l1 != 0 {
		goto cc
	}
	fu = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[16]))
	m8 = Fn4103(m, m7, 16893869, fu)
	a = m.M
	fv = l0 + 32
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fw+8)))
	if m9 < 1 {
		goto aj
	}
	fx = 0
	fy = fw
	co = fx
	fz = fx
cd:
	na = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(na+co)))
	nb = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	nc = Fn3167(m, nb, c)
	a = m.M
	if nc == 0 {
		goto ce
	}
	fA = fz + 1
	fB = *(*int32)(unsafe.Add(a, uint32(fv)))
	nd = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	if nd <= fA {
		goto aj
	}
	fy = fB
	co = co + 4
	fz = fA
	goto cd
b6:
	am = Fn1648(m, 2)
	a = m.M
	if am != 0 {
		goto cf
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ak:
	f = d
	g = my
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ag:
	mQ = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, mQ, 16890118)
	a = m.M
	goto ak
b8:
	mG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	mJ = Fn1654(m, mI)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	mL = Fn1654(m, mK)
	a = m.M
	fe = 1
	mM = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	mN = Fn1654(m, mM)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	mP = Fn1654(m, mO)
	a = m.M
	Fn4160(m, mH, mJ, mL+fe, mN, mP+fe)
	a = m.M
	goto ak
cf:
	ck = *(*int32)(unsafe.Add(a, uint32(e+4)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if mR&32 != 0 {
		goto cg
	}
	if ck == 20193232 {
		goto ch
	}
	mS = Fn2627(m, ck, 20193232)
	a = m.M
	if mS == 0 {
		goto ci
	}
ch:
	mT = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, mT, 16792923)
	a = m.M
	cl = -1
al:
	fh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fi
	if fi != 0 {
		goto am
	}
	Fn2144(m, am)
	a = m.M
am:
	fj = 0
	if cl < fj {
		f = d
		g = fj
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if fk == 20213584 {
		goto cj
	}
	mV = Fn2627(m, fk, 20213584)
	a = m.M
	if mV == 0 {
		goto ck
	}
cj:
	mW = Fn2470(m, l3, c)
	a = m.M
	cn = mW
an:
	if cn < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fs == 20213584 {
		goto ao
	}
	m5 = Fn2627(m, fs, 20213584)
	a = m.M
	if m5 != 0 {
		goto ao
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	ft = -1
cl:
	if ft < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	goto c
cg:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fg + 1
cn:
	mU = Fn1792(m, e, c, am)
	a = m.M
	cl = mU
	goto al
ci:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cl = -1
	goto al
ck:
	fl = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if fl == 20214160 {
		goto co
	}
	mX = Fn2627(m, fl, 20214160)
	a = m.M
	if mX == 0 {
		goto ap
	}
co:
	mY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if mY != 1 {
		goto ap
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if mZ != 20214160 {
		goto H
	}
	m0 = Fn4225(m, l3)
	a = m.M
	if m0 != 0 {
		goto H
	}
	m1 = Fn4225(m, c)
	a = m.M
	if m1 == 0 {
		goto H
	}
	fm = *(*int32)(unsafe.Add(a, _consts[6]))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+3836)))
	fo = fn + 4
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cm = l3 + -8
	*(*int32)(unsafe.Add(a, uint32(fp))) = cm
	fq = l3 + -4
	m2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp | m2&3
	fr = fm + 3824
	m3 = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = m3 + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fn
	*(*int32)(unsafe.Add(a, uint32(fo))) = cm
H:
	m4 = Fn2470(m, l3, c)
	a = m.M
	cn = m4
	goto an
ap:
	Fn4147(m, 16960608, 3121)
	a = m.M
	cn = -1
	goto an
ao:
	m6 = Fn2468(m, l1, c)
	a = m.M
	ft = m6
	goto cl
cb:
	if a3&134 == 0 {
		goto cp
	}
	aq = Fn1648(m, 1)
	a = m.M
	if aq != 0 {
		goto cq
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cc:
	np = m.G0
	aK = np - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cp == 20213584 {
		goto p
	}
	if cp == 20214160 {
		goto p
	}
	nq = Fn2627(m, cp, 20213584)
	a = m.M
	if nq != 0 {
		goto p
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ns = Fn2627(m, nr, 20214160)
	a = m.M
	if ns != 0 {
		goto p
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	an = -1
f:
	m.G0 = aK + 16
	if an < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if an != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	nx = 0
	ny = *(*int32)(unsafe.Add(a, _consts[16]))
	nz = Fn4103(m, ny, 16944426, d+16)
	a = m.M
	fJ = l0 + 32
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	nA = *(*int32)(unsafe.Add(a, uint32(fK+8)))
	if nA < 1 {
		goto aq
	}
	fL = 0
	fM = fK
	cr = fL
	fN = fL
cs:
	nB = *(*int32)(unsafe.Add(a, uint32(fM+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(nB+cr)))
	nC = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	nD = Fn3167(m, nC, c)
	a = m.M
	if nD == 0 {
		goto ct
	}
	fO = fN + 1
	fP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	nE = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	if nE <= fO {
		goto aq
	}
	fM = fP
	cr = cr + 4
	fN = fO
	goto cs
ar:
	f = d
	g = fu
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
aj:
	no = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, no, 16890118)
	a = m.M
	goto ar
ce:
	ne = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	nh = Fn1654(m, ng)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	nj = Fn1654(m, ni)
	a = m.M
	fC = 1
	nk = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	nl = Fn1654(m, nk)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	nn = Fn1654(m, nm)
	a = m.M
	Fn4160(m, nf, nh, nj+fC, nl, nn+fC)
	a = m.M
	goto ar
p:
	nt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if nt != 20225472 {
		goto cu
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fD != -1 {
		fI = fD
		goto as
	}
cu:
	fE = Fn2165(m, c)
	a = m.M
	if fE != -1 {
		fI = fE
		goto as
	}
	aL = Fn4125(m)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	fF = *(*int32)(unsafe.Add(a, _consts[10]))
	if nu == fF {
		goto cv
	}
	Fn4105(m, aL)
	a = m.M
	an = -1
	goto f
as:
	nw = Fn2442(m, l1, c, fI, aK+12)
	a = m.M
	an = nw
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(aK))) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aL
	nv = Fn4103(m, fF, 17037031, aK)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		an = -1
		goto f
	}
	cq = -1
	fH = fG + cq
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		an = cq
		goto f
	}
	Fn2144(m, aL)
	a = m.M
	an = cq
	goto f
cr:
	fR = 0
	nQ = m.G0
	aM = nQ - 16
	m.G0 = aM
	cs = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if cs == 20213584 {
		goto q
	}
	if cs == 20214160 {
		goto q
	}
	nR = Fn2627(m, cs, 20213584)
	a = m.M
	if nR != 0 {
		goto q
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	nT = Fn2627(m, nS, 20214160)
	a = m.M
	if nT != 0 {
		goto q
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	ao = -1
g:
	m.G0 = aM + 16
	if ao < 0 {
		f = d
		g = fR
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if ao == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	nY = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[16]))
	fY = 32
	n0 = Fn4103(m, nZ, 17049543, d+fY)
	a = m.M
	fZ = l0 + fY
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(f0+8)))
	if n1 < 1 {
		goto at
	}
	f1 = 0
	f2 = f0
	cu = f1
	f3 = f1
cx:
	n2 = *(*int32)(unsafe.Add(a, uint32(f2+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n2+cu)))
	n3 = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	n4 = Fn3167(m, n3, c)
	a = m.M
	if n4 == 0 {
		goto cy
	}
	f4 = f3 + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5+8)))
	if n5 <= f4 {
		goto at
	}
	f2 = f5
	cu = cu + 4
	f3 = f4
	goto cx
au:
	f = d
	g = nx
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
aq:
	nP = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, nP, 16890118)
	a = m.M
	goto au
ct:
	nF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	nI = Fn1654(m, nH)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	nK = Fn1654(m, nJ)
	a = m.M
	fQ = 1
	nL = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	nM = Fn1654(m, nL)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	nO = Fn1654(m, nN)
	a = m.M
	Fn4160(m, nG, nI, nK+fQ, nM, nO+fQ)
	a = m.M
	goto au
q:
	nU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if nU != 20225472 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fS != -1 {
		fX = fS
		goto av
	}
cz:
	fT = Fn2165(m, c)
	a = m.M
	if fT != -1 {
		fX = fT
		goto av
	}
	aN = Fn4125(m)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	fU = *(*int32)(unsafe.Add(a, _consts[10]))
	if nV == fU {
		goto cA
	}
	Fn4105(m, aN)
	a = m.M
	ao = -1
	goto g
av:
	nX = Fn2442(m, l4, c, fX, aM+12)
	a = m.M
	ao = nX
	goto g
cA:
	*(*int32)(unsafe.Add(a, uint32(aM))) = c
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aN
	nW = Fn4103(m, fU, 17037031, aM)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		ao = -1
		goto g
	}
	ct = -1
	fW = fV + ct
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		ao = ct
		goto g
	}
	Fn2144(m, aN)
	a = m.M
	ao = ct
	goto g
cw:
	ap = Fn1648(m, 4)
	a = m.M
	if ap == 0 {
		f = d
		g = fR
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if oh&32 != 0 {
		goto cB
	}
	if cv == 20193232 {
		goto cC
	}
	oi = Fn2627(m, cv, 20193232)
	a = m.M
	if oi == 0 {
		goto cD
	}
cC:
	oj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, oj, 16792923)
	a = m.M
	cw = -1
aw:
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto ax
	}
	Fn2144(m, ap)
	a = m.M
ax:
	cx = 0
	if cw < cx {
		f = d
		g = cx
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if gb == 20213584 {
		goto cE
	}
	ol = Fn2627(m, gb, 20213584)
	a = m.M
	if ol == 0 {
		goto cF
	}
cE:
	om = Fn2470(m, l2, c)
	a = m.M
	cz = om
ay:
	if -1 < cz {
		goto c
	}
	f = d
	g = cx
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
az:
	f = d
	g = nY
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
at:
	og = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, og, 16890118)
	a = m.M
	goto az
cy:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(a8+20)))
	n9 = Fn1654(m, n8)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	ob = Fn1654(m, oa)
	a = m.M
	f6 = 1
	oc = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	od = Fn1654(m, oc)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	of = Fn1654(m, oe)
	a = m.M
	Fn4160(m, n7, n9, ob+f6, od, of+f6)
	a = m.M
	goto az
cB:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = f8 + 1
cH:
	ok = Fn1792(m, e, c, ap)
	a = m.M
	cw = ok
	goto aw
cD:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cw = -1
	goto aw
cF:
	gc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if gc == 20214160 {
		goto cI
	}
	on = Fn2627(m, gc, 20214160)
	a = m.M
	if on == 0 {
		goto aA
	}
cI:
	oo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if oo != 1 {
		goto aA
	}
	op = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if op != 20214160 {
		goto I
	}
	oq = Fn4225(m, l2)
	a = m.M
	if oq != 0 {
		goto I
	}
	or = Fn4225(m, c)
	a = m.M
	if or == 0 {
		goto I
	}
	gd = *(*int32)(unsafe.Add(a, _consts[6]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+3836)))
	gf = ge + 4
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cy = l2 + -8
	*(*int32)(unsafe.Add(a, uint32(gg))) = cy
	gh = l2 + -4
	os = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg | os&3
	gi = gd + 3824
	ot = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ot + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ge
	*(*int32)(unsafe.Add(a, uint32(gf))) = cy
I:
	ou = Fn2470(m, l2, c)
	a = m.M
	cz = ou
	goto ay
aA:
	Fn4147(m, 16960608, 3121)
	a = m.M
	cz = -1
	goto ay
cp:
	if l5 == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	cH = d + 76
	oX = m.G0
	ar = oX - 16
	m.G0 = ar
	cI = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if cI == 20193232 {
		goto J
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cI+84)))
	if oY&536870912 != 0 {
		goto J
	}
	oZ = Fn2627(m, cI, 20193232)
	a = m.M
	if oZ != 0 {
		goto J
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cJ = -1
aB:
	m.G0 = ar + 16
	if cJ < 0 {
		goto aC
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if gW == 0 {
		goto r
	}
	o6 = m.G0
	bG = o6 - 16
	m.G0 = bG
	bH = Fn1653(m, gW, bG+12)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if o7 == 0 {
		goto cJ
	}
	o8 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, o8, 16900847)
	a = m.M
cJ:
	m.G0 = bG + 16
	cK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gX {
		goto aD
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gY
	if gY != 0 {
		goto aD
	}
	Fn2144(m, cK)
	a = m.M
aD:
	if -1 < bH {
		goto cK
	}
	gZ = 0
	o9 = *(*int32)(unsafe.Add(a, _consts[2]))
	g0 = *(*int32)(unsafe.Add(a, uint32(o9+88)))
	if g0 == gZ {
		g1 = gZ
		goto cL
	}
	pa = *(*int32)(unsafe.Add(a, uint32(g0+4)))
	g1 = pa
cL:
	if g1 != 0 {
		goto aC
	}
	pb = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, pb, 16892806)
	a = m.M
aC:
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cq:
	cA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if ov&32 != 0 {
		goto cM
	}
	if cA == 20193232 {
		goto cN
	}
	ow = Fn2627(m, cA, 20193232)
	a = m.M
	if ow == 0 {
		goto cO
	}
cN:
	ox = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ox, 16792923)
	a = m.M
	cB = -1
aE:
	gl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gl {
		goto aF
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gm
	if gm != 0 {
		goto aF
	}
	Fn2144(m, aq)
	a = m.M
aF:
	gn = 0
	if cB < gn {
		f = d
		g = gn
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if gp == 20213584 {
		goto cP
	}
	oz = Fn2627(m, gp, 20213584)
	a = m.M
	if oz == 0 {
		goto cQ
	}
cP:
	oA = Fn2470(m, o, c)
	a = m.M
	cD = oA
aG:
	if cD < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gx == 20213584 {
		goto aH
	}
	oJ = Fn2627(m, gx, 20213584)
	a = m.M
	if oJ != 0 {
		goto aH
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	gy = -1
cR:
	if gy < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if a3&1024 == 0 {
		goto cS
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gz == 20213584 {
		goto cT
	}
	oL = Fn2627(m, gz, 20213584)
	a = m.M
	if oL == 0 {
		goto cU
	}
cT:
	oM = Fn2470(m, l4, c)
	a = m.M
	cF = oM
aI:
	if 0 <= cF {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cM:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
cV:
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gk {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gk + 1
cW:
	oy = Fn1792(m, e, c, aq)
	a = m.M
	cB = oy
	goto aE
cO:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cB = -1
	goto aE
cQ:
	gq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if gq == 20214160 {
		goto cX
	}
	oB = Fn2627(m, gq, 20214160)
	a = m.M
	if oB == 0 {
		goto aJ
	}
cX:
	oC = *(*int32)(unsafe.Add(a, uint32(o)))
	if oC != 1 {
		goto aJ
	}
	oD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if oD != 20214160 {
		goto K
	}
	oE = Fn4225(m, o)
	a = m.M
	if oE != 0 {
		goto K
	}
	oF = Fn4225(m, c)
	a = m.M
	if oF == 0 {
		goto K
	}
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+3836)))
	gt = gs + 4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cC = o + -8
	*(*int32)(unsafe.Add(a, uint32(gu))) = cC
	gv = o + -4
	oG = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gu | oG&3
	gw = gr + 3824
	oH = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = oH + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gs
	*(*int32)(unsafe.Add(a, uint32(gt))) = cC
K:
	oI = Fn2470(m, o, c)
	a = m.M
	cD = oI
	goto aG
aJ:
	Fn4147(m, 16960608, 3121)
	a = m.M
	cD = -1
	goto aG
aH:
	oK = Fn2468(m, l3, c)
	a = m.M
	gy = oK
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gH == 20213584 {
		goto aK
	}
	oV = Fn2627(m, gH, 20213584)
	a = m.M
	if oV != 0 {
		goto aK
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	gI = -1
cY:
	if 0 <= gI {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cU:
	gA = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gA == 20214160 {
		goto cZ
	}
	oN = Fn2627(m, gA, 20214160)
	a = m.M
	if oN == 0 {
		goto aL
	}
cZ:
	oO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if oO != 1 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if oP != 20214160 {
		goto L
	}
	oQ = Fn4225(m, l4)
	a = m.M
	if oQ != 0 {
		goto L
	}
	oR = Fn4225(m, c)
	a = m.M
	if oR == 0 {
		goto L
	}
	gB = *(*int32)(unsafe.Add(a, _consts[6]))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+3836)))
	gD = gC + 4
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cE = l4 + -8
	*(*int32)(unsafe.Add(a, uint32(gE))) = cE
	gF = l4 + -4
	oS = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE | oS&3
	gG = gB + 3824
	oT = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = oT + 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gC
	*(*int32)(unsafe.Add(a, uint32(gD))) = cE
L:
	oU = Fn2470(m, l4, c)
	a = m.M
	cF = oU
	goto aI
aL:
	Fn4147(m, 16960608, 3121)
	a = m.M
	cF = -1
	goto aI
aK:
	oW = Fn2468(m, l4, c)
	a = m.M
	gI = oW
	goto cY
d:
	if Z != 0 {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
r:
	if l1 == 0 {
		goto aM
	}
	hc = 0
	pk = m.G0
	aP = pk - 16
	m.G0 = aP
	cP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cP == 20213584 {
		goto s
	}
	if cP == 20214160 {
		goto s
	}
	pl = Fn2627(m, cP, 20213584)
	a = m.M
	if pl != 0 {
		goto s
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	pn = Fn2627(m, pm, 20214160)
	a = m.M
	if pn != 0 {
		goto s
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	au = -1
h:
	m.G0 = aP + 16
	if au < 0 {
		f = d
		g = hc
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if au == 0 {
		goto aM
	}
	av = Fn1648(m, 4)
	a = m.M
	if av == 0 {
		f = d
		g = hc
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if ps&32 != 0 {
		goto c0
	}
	if cR == 20193232 {
		goto c1
	}
	pt = Fn2627(m, cR, 20193232)
	a = m.M
	if pt == 0 {
		goto c2
	}
c1:
	pu = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, pu, 16792923)
	a = m.M
	cS = -1
aN:
	hl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hl {
		goto aO
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hm
	if hm != 0 {
		goto aO
	}
	Fn2144(m, av)
	a = m.M
aO:
	cT = 0
	if cS < cT {
		f = d
		g = cT
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if hn == 20213584 {
		goto c3
	}
	pw = Fn2627(m, hn, 20213584)
	a = m.M
	if pw == 0 {
		goto c4
	}
c3:
	px = Fn2470(m, l2, c)
	a = m.M
	cV = px
aP:
	if -1 < cV {
		goto c
	}
	f = d
	g = cT
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cK:
	if bH&1 == 0 {
		goto c5
	}
	cL = 0
	as = Fn1648(m, 2)
	a = m.M
	if as == cL {
		f = d
		g = cL
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(cM+87))))
	if pc&32 != 0 {
		goto c6
	}
	if cM == 20193232 {
		goto c7
	}
	pd = Fn2627(m, cM, 20193232)
	a = m.M
	if pd == 0 {
		goto c8
	}
c7:
	pe = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, pe, 16792923)
	a = m.M
	bI = -1
aQ:
	g4 = base.B2i32(-1 < bI)
	g5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g5 {
		Z = g4
		goto d
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		Z = g4
		goto d
	}
	Fn2144(m, as)
	a = m.M
	if -1 < bI {
		goto c
	}
	f = d
	g = cL
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
J:
	o0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o0 != 20225472 {
		goto c9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if gJ != -1 {
		gS = gJ
		goto aR
	}
c9:
	gK = Fn2165(m, c)
	a = m.M
	if gK != -1 {
		gS = gK
		goto aR
	}
	aO = Fn4125(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	gL = *(*int32)(unsafe.Add(a, _consts[10]))
	if o1 == gL {
		goto da
	}
	Fn4105(m, aO)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cJ = -1
	goto aB
aR:
	o5 = Fn1781(m, cG, c, gS, ar+12)
	a = m.M
	if o5 != -3 {
		goto db
	}
	bE = 0
	bF = -1
N:
	*(*int32)(unsafe.Add(a, uint32(cH))) = bE
	cJ = bF
	goto aB
da:
	gM = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if gM != 20193232 {
		goto dc
	}
	gO = 17036955
	gP = gL
dd:
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aO
	o4 = Fn4103(m, gP, gO, ar)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gR
	if gR != 0 {
		goto M
	}
	Fn2144(m, aO)
	a = m.M
	goto M
dc:
	o2 = Fn2627(m, gM, 20193232)
	a = m.M
	if o2 != 0 {
		goto de
	}
	gN = 17036996
df:
	o3 = *(*int32)(unsafe.Add(a, _consts[10]))
	gO = gN
	gP = o3
	goto dd
de:
	gN = 17036955
	goto df
db:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if a9 == 0 {
		gT = 0
		bE = gT
		bF = gT
		goto N
	}
	gU = 1
	gV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gV {
		bE = a9
		bF = gU
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gV + 1
	bE = a9
	bF = gU
	goto N
c5:
	if bH&134 == 0 {
		goto r
	}
	if bH&8 != 0 {
		goto r
	}
	cN = 0
	at = Fn1648(m, 3)
	a = m.M
	if at == cN {
		f = d
		g = cN
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if pg&32 != 0 {
		goto dg
	}
	if cO == 20193232 {
		goto dh
	}
	ph = Fn2627(m, cO, 20193232)
	a = m.M
	if ph == 0 {
		goto di
	}
dh:
	pi = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, pi, 16792923)
	a = m.M
	bJ = -1
aS:
	g9 = base.B2i32(-1 < bJ)
	ha = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ha {
		Z = g9
		goto d
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hb
	if hb != 0 {
		Z = g9
		goto d
	}
	Fn2144(m, at)
	a = m.M
	if -1 < bJ {
		goto c
	}
	f = d
	g = cN
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
c6:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = g3 + 1
dk:
	pf = Fn1792(m, e, c, as)
	a = m.M
	bI = pf
	goto aQ
c8:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bI = -1
	goto aQ
dg:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g7 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g7 + 1
dl:
	g8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g8 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g8 + 1
dm:
	pj = Fn1792(m, e, c, at)
	a = m.M
	bJ = pj
	goto aS
di:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bJ = -1
	goto aS
aM:
	ba = 0
	pG = m.G0
	aR = pG - 16
	m.G0 = aR
	cW = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if cW == 20213584 {
		goto t
	}
	if cW == 20214160 {
		goto t
	}
	pH = Fn2627(m, cW, 20213584)
	a = m.M
	if pH != 0 {
		goto t
	}
	pI = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	pJ = Fn2627(m, pI, 20214160)
	a = m.M
	if pJ != 0 {
		goto t
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	aw = -1
i:
	m.G0 = aR + 16
	if aw < 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	w = Fn1648(m, 3)
	a = m.M
	if aw == 0 {
		goto dn
	}
	if w == 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if pO&32 != 0 {
		goto do
	}
	if cY == 20193232 {
		goto dp
	}
	pP = Fn2627(m, cY, 20193232)
	a = m.M
	if pP == 0 {
		goto dq
	}
dp:
	pQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, pQ, 16792923)
	a = m.M
	bK = -1
aT:
	hD = base.B2i32(-1 < bK)
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hE {
		Z = hD
		goto d
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hF
	if hF != 0 {
		Z = hD
		goto d
	}
	Fn2144(m, w)
	a = m.M
	if -1 < bK {
		goto c
	}
	f = d
	g = ba
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
s:
	po = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if po != 20225472 {
		goto dr
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hd != -1 {
		hi = hd
		goto aU
	}
dr:
	he = Fn2165(m, c)
	a = m.M
	if he != -1 {
		hi = he
		goto aU
	}
	aQ = Fn4125(m)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	hf = *(*int32)(unsafe.Add(a, _consts[10]))
	if pp == hf {
		goto ds
	}
	Fn4105(m, aQ)
	a = m.M
	au = -1
	goto h
aU:
	pr = Fn2442(m, l1, c, hi, aP+12)
	a = m.M
	au = pr
	goto h
ds:
	*(*int32)(unsafe.Add(a, uint32(aP))) = c
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aQ
	pq = Fn4103(m, hf, 17037031, aP)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hg {
		au = -1
		goto h
	}
	cQ = -1
	hh = hg + cQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hh
	if hh != 0 {
		au = cQ
		goto h
	}
	Fn2144(m, aQ)
	a = m.M
	au = cQ
	goto h
c0:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
dt:
	hk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hk {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = hk + 1
du:
	pv = Fn1792(m, e, c, av)
	a = m.M
	cS = pv
	goto aN
c2:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cS = -1
	goto aN
c4:
	ho = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ho == 20214160 {
		goto dv
	}
	py = Fn2627(m, ho, 20214160)
	a = m.M
	if py == 0 {
		goto aV
	}
dv:
	pz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if pz != 1 {
		goto aV
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if pA != 20214160 {
		goto O
	}
	pB = Fn4225(m, l2)
	a = m.M
	if pB != 0 {
		goto O
	}
	pC = Fn4225(m, c)
	a = m.M
	if pC == 0 {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, _consts[6]))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+3836)))
	hr = hq + 4
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	cU = l2 + -8
	*(*int32)(unsafe.Add(a, uint32(hs))) = cU
	ht = l2 + -4
	pD = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hs | pD&3
	hu = hp + 3824
	pE = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = pE + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hq
	*(*int32)(unsafe.Add(a, uint32(hr))) = cU
O:
	pF = Fn2470(m, l2, c)
	a = m.M
	cV = pF
	goto aP
aV:
	Fn4147(m, 16960608, 3121)
	a = m.M
	cV = -1
	goto aP
t:
	pK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if pK != 20225472 {
		goto dw
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hv != -1 {
		hA = hv
		goto aW
	}
dw:
	hw = Fn2165(m, c)
	a = m.M
	if hw != -1 {
		hA = hw
		goto aW
	}
	aS = Fn4125(m)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	hx = *(*int32)(unsafe.Add(a, _consts[10]))
	if pL == hx {
		goto dx
	}
	Fn4105(m, aS)
	a = m.M
	aw = -1
	goto i
aW:
	pN = Fn2442(m, l3, c, hA, aR+12)
	a = m.M
	aw = pN
	goto i
dx:
	*(*int32)(unsafe.Add(a, uint32(aR))) = c
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aS
	pM = Fn4103(m, hx, 17037031, aR)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hy {
		aw = -1
		goto i
	}
	cX = -1
	hz = hy + cX
	*(*int32)(unsafe.Add(a, uint32(aS))) = hz
	if hz != 0 {
		aw = cX
		goto i
	}
	Fn2144(m, aS)
	a = m.M
	aw = cX
	goto i
dn:
	if w == 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if pS&32 != 0 {
		goto dy
	}
	if cZ == 20193232 {
		goto dz
	}
	pT = Fn2627(m, cZ, 20193232)
	a = m.M
	if pT == 0 {
		goto dA
	}
dz:
	pU = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, pU, 16792923)
	a = m.M
	bL = -1
aX:
	hI = base.B2i32(-1 < bL)
	hJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hJ {
		Z = hI
		goto d
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hK
	if hK != 0 {
		Z = hI
		goto d
	}
	Fn2144(m, w)
	a = m.M
	if -1 < bL {
		goto c
	}
	f = d
	g = ba
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
do:
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hB {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hB + 1
dB:
	hC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hC {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hC + 1
dC:
	pR = Fn1792(m, e, c, w)
	a = m.M
	bK = pR
	goto aT
dq:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bK = -1
	goto aT
dy:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
dD:
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hH {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hH + 1
dE:
	pV = Fn1792(m, e, c, w)
	a = m.M
	bL = pV
	goto aX
dA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bL = -1
	goto aX
u:
	ig = l0 + 28
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+8)))
	if ii < 1 {
		H = l0
		kU = l1
		kV = l2
		U = d
		V = o
		D = e
		I = r
		v = q
		W = p
		X = b
		b9 = ii
		goto aY
	}
	bP = l0
	qt = l1
	qu = l2
	ij = l4
	qv = l5
	s = d
	ik = ih
	P = o
	E = e
	t = r
	C = q
	F = p
	G = b
	qw = ig
	bQ = l0 + 40
	c9 = 0
dF:
	il = 0
	qx = *(*int32)(unsafe.Add(a, uint32(ik+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(qx+c9<<2)))
	da = aT + 60
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if qy&128 == il {
		in = il
		goto dG
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if qz == 1 {
		goto dH
	}
	im = qv
dI:
	in = im
dG:
	db = 0
	qA = *(*int32)(unsafe.Add(a, uint32(aT+56)))
	if qA == db {
		dc = db
		goto aZ
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(aT+52))))
	if qB&1 != 0 {
		dc = 0
		goto aZ
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bP+60))))
	dc = base.B2i32(qC&128 == 0)
aZ:
	dd = 0
	x = Fn2624(m, 20213584, dd)
	a = m.M
	if x == dd {
		bR = dd
		goto v
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(x+96))) = io
	*(*int64)(unsafe.Add(a, uint32(x+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(x+20))) = x + 32
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(x+8))) = 0
	if G == io {
		goto a0
	}
	qD = Fn2452(m, x, G)
	a = m.M
	if qD == 0 {
		goto a0
	}
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iq {
		bR = ip
		goto v
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ir
	if ir != 0 {
		bR = ip
		goto v
	}
	Fn2144(m, x)
	a = m.M
	Q = 0
dJ:
	if Q == 0 {
		f = s
		g = db
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	bb = 0
	y = Fn2624(m, 20213584, bb)
	a = m.M
	if y == bb {
		bS = bb
		goto w
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(y+96))) = iy
	*(*int64)(unsafe.Add(a, uint32(y+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(y+20))) = y + 32
	*(*int32)(unsafe.Add(a, uint32(y+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(y+8))) = 0
	if C == iy {
		goto a1
	}
	qG = Fn2452(m, y, C)
	a = m.M
	if qG == 0 {
		goto a1
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		bS = iz
		goto w
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		bS = iz
		goto w
	}
	Fn2144(m, y)
	a = m.M
	u = 0
dK:
	if u == 0 {
		goto a2
	}
	dg = 0
	z = Fn2624(m, 20213584, dg)
	a = m.M
	if z == dg {
		bT = dg
		goto x
	}
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(z+96))) = iI
	*(*int64)(unsafe.Add(a, uint32(z+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(z+20))) = z + 32
	*(*int32)(unsafe.Add(a, uint32(z+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(z+8))) = 0
	if F == iI {
		goto a3
	}
	qJ = Fn2452(m, z, F)
	a = m.M
	if qJ == 0 {
		goto a3
	}
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iK {
		bT = iJ
		goto x
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iL
	if iL != 0 {
		bT = iJ
		goto x
	}
	Fn2144(m, z)
	a = m.M
	aa = 0
dL:
	if aa == 0 {
		goto a2
	}
	di = 0
	A = Fn2624(m, 20213584, di)
	a = m.M
	if A == di {
		bU = di
		goto y
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(A+96))) = iS
	*(*int64)(unsafe.Add(a, uint32(A+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(A+20))) = A + 32
	*(*int32)(unsafe.Add(a, uint32(A+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(A+8))) = 0
	if ij == iS {
		goto a4
	}
	qM = Fn2452(m, A, ij)
	a = m.M
	if qM == 0 {
		goto a4
	}
	iT = 0
	iU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iU {
		bU = iT
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iV
	if iV != 0 {
		bU = iT
		goto y
	}
	Fn2144(m, A)
	a = m.M
	ab = 0
dM:
	if ab == 0 {
		aY = aa
		aZ = bb
		goto a5
	}
	qP = Fn4967(m, aT, Q, u, aa, ab, in)
	a = m.M
	if qP != 0 {
		goto dN
	}
	aY = aa
	aZ = ab
a5:
	lp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lp {
		goto a6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lq
	if lq != 0 {
		goto a6
	}
	Fn2144(m, Q)
	a = m.M
a6:
	if u == 0 {
		goto P
	}
	lr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lr {
		goto P
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ls
	if ls != 0 {
		goto P
	}
	Fn2144(m, u)
	a = m.M
P:
	if aY == 0 {
		goto Q
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lt {
		goto Q
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lu
	if lu != 0 {
		goto Q
	}
	Fn2144(m, aY)
	a = m.M
Q:
	bs = 0
	if aZ == bs {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lv {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lw
	if lw != 0 {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	Fn2144(m, aZ)
	a = m.M
	f = s
	g = bs
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
b3:
	c0 = 20277432
	hR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hR == 20213584 {
		goto dO
	}
	pZ = Fn2627(m, hR, 20213584)
	a = m.M
	if pZ == 0 {
		goto dP
	}
dO:
	p0 = Fn2470(m, b, c0)
	a = m.M
	c2 = p0
a7:
	if c2 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	c3 = 20277540
	hZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hZ == 20213584 {
		goto dQ
	}
	p9 = Fn2627(m, hZ, 20213584)
	a = m.M
	if p9 == 0 {
		goto dR
	}
dQ:
	qa = Fn2470(m, b, c3)
	a = m.M
	c5 = qa
a8:
	if c5 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	c6 = 20277648
	h7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h7 == 20213584 {
		goto dS
	}
	qj = Fn2627(m, h7, 20213584)
	a = m.M
	if qj == 0 {
		goto dT
	}
dS:
	qk = Fn2470(m, b, c6)
	a = m.M
	c8 = qk
a9:
	if c8 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	goto u
b2:
	bM = Fn541(m, b, o, 112, 60, 16999213)
	a = m.M
	if bM == 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		goto G
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hM
	if hM != 0 {
		goto G
	}
	Fn2144(m, bM)
	a = m.M
	goto G
o:
	bO = Fn541(m, p, l3, 112, 60, 16999213)
	a = m.M
	if bO != 0 {
		goto dU
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hN {
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hO
	if hO != 0 {
		goto o
	}
	Fn2144(m, bN)
	a = m.M
	goto o
dU:
	hP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hQ
	if hQ != 0 {
		goto u
	}
	Fn2144(m, bO)
	a = m.M
	goto u
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hS == 20214160 {
		goto dV
	}
	p1 = Fn2627(m, hS, 20214160)
	a = m.M
	if p1 == 0 {
		goto ba
	}
dV:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if p2 != 1 {
		goto ba
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p3 != 20214160 {
		goto R
	}
	p4 = Fn4225(m, b)
	a = m.M
	if p4 != 0 {
		goto R
	}
	p5 = Fn4225(m, c0)
	a = m.M
	if p5 == 0 {
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, _consts[6]))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+3836)))
	hV = hU + 4
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	c1 = b + -8
	*(*int32)(unsafe.Add(a, uint32(hW))) = c1
	hX = b + -4
	p6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hW | p6&3
	hY = hT + 3824
	p7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hU
	*(*int32)(unsafe.Add(a, uint32(hV))) = c1
R:
	p8 = Fn2470(m, b, c0)
	a = m.M
	c2 = p8
	goto a7
ba:
	Fn4147(m, 16960608, 3121)
	a = m.M
	c2 = -1
	goto a7
dR:
	h0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h0 == 20214160 {
		goto dW
	}
	qb = Fn2627(m, h0, 20214160)
	a = m.M
	if qb == 0 {
		goto bb
	}
dW:
	qc = *(*int32)(unsafe.Add(a, uint32(b)))
	if qc != 1 {
		goto bb
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if qd != 20214160 {
		goto S
	}
	qe = Fn4225(m, b)
	a = m.M
	if qe != 0 {
		goto S
	}
	qf = Fn4225(m, c3)
	a = m.M
	if qf == 0 {
		goto S
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+3836)))
	h3 = h2 + 4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	c4 = b + -8
	*(*int32)(unsafe.Add(a, uint32(h4))) = c4
	h5 = b + -4
	qg = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h4 | qg&3
	h6 = h1 + 3824
	qh = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = qh + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = h2
	*(*int32)(unsafe.Add(a, uint32(h3))) = c4
S:
	qi = Fn2470(m, b, c3)
	a = m.M
	c5 = qi
	goto a8
bb:
	Fn4147(m, 16960608, 3121)
	a = m.M
	c5 = -1
	goto a8
dT:
	h8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h8 == 20214160 {
		goto dX
	}
	ql = Fn2627(m, h8, 20214160)
	a = m.M
	if ql == 0 {
		goto bc
	}
dX:
	qm = *(*int32)(unsafe.Add(a, uint32(b)))
	if qm != 1 {
		goto bc
	}
	qn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if qn != 20214160 {
		goto T
	}
	qo = Fn4225(m, b)
	a = m.M
	if qo != 0 {
		goto T
	}
	qp = Fn4225(m, c6)
	a = m.M
	if qp == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+3836)))
	ib = ia + 4
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	c7 = b + -8
	*(*int32)(unsafe.Add(a, uint32(ic))) = c7
	id = b + -4
	qq = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ic | qq&3
	ie = h9 + 3824
	qr = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = qr + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ia
	*(*int32)(unsafe.Add(a, uint32(ib))) = c7
T:
	qs = Fn2470(m, b, c6)
	a = m.M
	c8 = qs
	goto a9
bc:
	Fn4147(m, 16960608, 3121)
	a = m.M
	c8 = -1
	goto a9
a2:
	aY = 0
	aZ = bb
	goto a5
aY:
	if b9+-1 < 0 {
		goto dY
	}
	d2 = b9<<2 + -4
	bm = b9
dZ:
	bn = bm + -1
	ak = *(*int32)(unsafe.Add(a, uint32(H+28)))
	sv = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	kW = *(*int32)(unsafe.Add(a, uint32(sv+d2)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(kW+60))))
	if sw&32 == 0 {
		goto d0
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(kW+28)))
	sx = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(sx+87))))
	if sy&2 != 0 {
		goto d1
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	bp = -1
z:
	if bp < 0 {
		f = U
		g = 0
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
d0:
	if 0 < bn {
		d2 = d2 + -4
		bm = bn
		goto dZ
	}
dY:
	d6 = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if uint32(d6+-3) < 4 {
		goto d2
	}
	if d6 != 0 {
		k7 = d6
		goto bd
	}
d2:
	d7 = 0
	sC = m.G0
	B = sC - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d7
	bq = Fn1648(m, 5)
	a = m.M
	if bq == d7 {
		ca = d7
		goto U
	}
	sD = Fn1786(m, D, B+4, B+12, B+8)
	a = m.M
	if sD == 0 {
		goto d3
	}
d4:
	sE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	sF = Fn1654(m, sE)
	a = m.M
	switch sF + 1 {
	case 0:
		goto d5
	default:
	case 2:
		goto d6
	}
V:
	sN = Fn1786(m, D, B+4, B+12, B+8)
	a = m.M
	if sN != 0 {
		goto d4
	}
d3:
	al = 1
j:
	k5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k5 {
		ca = al
		goto U
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k6
	if k6 != 0 {
		ca = al
		goto U
	}
	Fn2144(m, bq)
	a = m.M
	ca = al
U:
	m.G0 = B + 16
	if ca != 0 {
		goto d7
	}
	f = U
	g = 0
	h = V
	i = D
	j = I
	k = v
	l = W
	n = X
	goto a
d8:
	H = bP
	kU = qt
	kV = qu
	U = s
	V = P
	D = E
	I = t
	v = C
	W = F
	X = G
	b9 = kT
	goto aY
dH:
	im = bP
	goto dI
v:
	Q = bR
	goto dJ
a0:
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	it = *(*int32)(unsafe.Add(a, uint32(is+3836)))
	iu = it + 4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	de = x + -8
	*(*int32)(unsafe.Add(a, uint32(iv))) = de
	iw = x + -4
	qE = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv | qE&3
	ix = is + 3824
	qF = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = qF + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = it
	*(*int32)(unsafe.Add(a, uint32(iu))) = de
	bR = x
	goto v
w:
	u = bS
	goto dK
a1:
	iC = *(*int32)(unsafe.Add(a, _consts[6]))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+3836)))
	iE = iD + 4
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	df = y + -8
	*(*int32)(unsafe.Add(a, uint32(iF))) = df
	iG = y + -4
	qH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iF | qH&3
	iH = iC + 3824
	qI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = qI + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = iD
	*(*int32)(unsafe.Add(a, uint32(iE))) = df
	bS = y
	goto w
x:
	aa = bT
	goto dL
a3:
	iM = *(*int32)(unsafe.Add(a, _consts[6]))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+3836)))
	iO = iN + 4
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	dh = z + -8
	*(*int32)(unsafe.Add(a, uint32(iP))) = dh
	iQ = z + -4
	qK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iP | qK&3
	iR = iM + 3824
	qL = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = qL + 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = iN
	*(*int32)(unsafe.Add(a, uint32(iO))) = dh
	bT = z
	goto x
y:
	ab = bU
	goto dM
a4:
	iW = *(*int32)(unsafe.Add(a, _consts[6]))
	iX = *(*int32)(unsafe.Add(a, uint32(iW+3836)))
	iY = iX + 4
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dj = A + -8
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dj
	i0 = A + -4
	qN = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = iZ | qN&3
	i1 = iW + 3824
	qO = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = qO + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iX
	*(*int32)(unsafe.Add(a, uint32(iY))) = dj
	bU = A
	goto y
dN:
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i2 {
		goto be
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3
	if i3 != 0 {
		goto be
	}
	Fn2144(m, Q)
	a = m.M
be:
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		goto bf
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i5
	if i5 != 0 {
		goto bf
	}
	Fn2144(m, aa)
	a = m.M
bf:
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i6 {
		goto bg
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7
	if i7 != 0 {
		goto bg
	}
	Fn2144(m, ab)
	a = m.M
bg:
	if dc == 0 {
		goto bh
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = i8
	bc = aT + 12
	qQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	qR = Fn1785(m, qQ, s+68, s+76, s+72, i8)
	a = m.M
	if qR == 0 {
		goto W
	}
	dk = 0
	bV = aT + 28
	ac = ab
	ax = dk
	ad = dk
	ae = dk
d9:
	qS = *(*int32)(unsafe.Add(a, uint32(s)+72))
	qT = m.G0
	bW = qT - 16
	m.G0 = bW
	aU = Fn1653(m, qS, bW+12)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if qU == 0 {
		goto ea
	}
	qV = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, qV, 16900847)
	a = m.M
ea:
	m.G0 = bW + 16
	if aU != -1 {
		goto eb
	}
	i9 = 0
	qW = *(*int32)(unsafe.Add(a, _consts[2]))
	ja = *(*int32)(unsafe.Add(a, uint32(qW+88)))
	if ja == i9 {
		jb = i9
		goto ec
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ja+4)))
	jb = qX
ec:
	if jb == 0 {
		aD = ac
		ah = ax
		ai = ad
		aj = ae
		goto e
	}
b:
	d1 = 0
	kL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kL {
		f = s
		g = d1
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kM
	if kM != 0 {
		f = s
		g = d1
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	Fn2144(m, u)
	a = m.M
	f = s
	g = d1
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
bh:
	b8 = Fn541(m, C, u, 112, 60, 16999213)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kN {
		goto bi
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kO
	if kO != 0 {
		goto bi
	}
	Fn2144(m, u)
	a = m.M
bi:
	if b8 != 0 {
		goto ed
	}
	f = s
	g = 0
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
W:
	st = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	su = st | 32
	*(*uint16)(unsafe.Add(a, uint32(da))) = uint16(su)
	goto bh
ee:
	if ah == 0 {
		goto ef
	}
	sn = *(*int32)(unsafe.Add(a, uint32(bc)))
	bj = Fn3052(m, 16964689)
	a = m.M
	if bj != 0 {
		goto eg
	}
	kE = -1
eh:
	if kE < 0 {
		goto b
	}
ef:
	if ai == 0 {
		goto ei
	}
	sp = *(*int32)(unsafe.Add(a, uint32(bc)))
	bk = Fn3052(m, 16964341)
	a = m.M
	if bk != 0 {
		goto ej
	}
	kH = -1
ek:
	if kH < 0 {
		goto b
	}
ei:
	if aj == 0 {
		goto W
	}
	sr = *(*int32)(unsafe.Add(a, uint32(bc)))
	bl = Fn3052(m, 16964773)
	a = m.M
	if bl != 0 {
		goto el
	}
	kK = -1
em:
	if -1 < kK {
		goto W
	}
	goto b
e:
	sl = *(*int32)(unsafe.Add(a, uint32(bc)))
	sm = Fn1785(m, sl, s+68, s+76, s+72, 0)
	a = m.M
	if sm != 0 {
		ac = aD
		ax = ah
		ad = ai
		ae = aj
		goto d9
	}
	goto ee
eb:
	if aU&4 != 0 {
		aD = ac
		ah = ax
		ai = ad
		aj = ae
		goto e
	}
	dl = int32(uint32(aU)>>12) & 15
	if aU&2048 != 0 {
		goto en
	}
	if dl != 5 {
		goto eo
	}
en:
	dm = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jc = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if jc == 20213584 {
		goto ep
	}
	qY = Fn2627(m, jc, 20213584)
	a = m.M
	if qY == 0 {
		goto eq
	}
ep:
	qZ = Fn2470(m, t, dm)
	a = m.M
	do = qZ
bj:
	if do < 0 {
		goto b
	}
eo:
	dp = bP + 12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+76))
	q8 = m.G0
	ay = q8 - 16
	m.G0 = ay
	dr = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	if dr == 20193232 {
		goto X
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dr+84)))
	if q9&536870912 != 0 {
		goto X
	}
	ra = Fn2627(m, dr, 20193232)
	a = m.M
	if ra != 0 {
		goto X
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	af = 0
k:
	m.G0 = ay + 16
	if af != 0 {
		goto er
	}
	ju = 0
	ri = *(*int32)(unsafe.Add(a, _consts[2]))
	jv = *(*int32)(unsafe.Add(a, uint32(ri+88)))
	if jv == ju {
		jw = ju
		goto es
	}
	rj = *(*int32)(unsafe.Add(a, uint32(jv+4)))
	jw = rj
es:
	if jw != 0 {
		goto b
	}
er:
	if dl != 4 {
		aX = dl
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
	jx = 4
	rk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if rk != 1 {
		aX = jx
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jy = 16964689
	ds = 0
	jz = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	if jz&64 == ds {
		dt = ds
		goto bk
	}
	rl = Fn12685(m, jy)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if rl != jA {
		dt = ds
		goto bk
	}
	if jz&32 == 0 {
		goto et
	}
	jB = bY + 20
eu:
	rn = Fn12675(m, jB, jy, jA)
	a = m.M
	dt = base.B2i32(rn == 0)
bk:
	if dt != 0 {
		goto bl
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jC = 16964341
	du = 0
	jD = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	if jD&64 == du {
		dv = du
		goto bm
	}
	ro = Fn12685(m, jC)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	if ro != jE {
		dv = du
		goto bm
	}
	if jD&32 == 0 {
		goto ev
	}
	jF = bZ + 20
ew:
	rq = Fn12675(m, jF, jC, jE)
	a = m.M
	dv = base.B2i32(rq == 0)
bm:
	if dv != 0 {
		goto bl
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jG = 16964773
	dw = 0
	jH = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	if jH&64 == dw {
		dx = dw
		goto bn
	}
	rr = Fn12685(m, jG)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if rr != jI {
		dx = dw
		goto bn
	}
	if jH&32 == 0 {
		goto ex
	}
	jJ = b0 + 20
ey:
	rt = Fn12675(m, jJ, jG, jI)
	a = m.M
	dx = base.B2i32(rt == 0)
bn:
	if dx == 0 {
		aX = jx
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
bl:
	jK = *(*int32)(unsafe.Add(a, uint32(bV)))
	ru = *(*int32)(unsafe.Add(a, uint32(jK+8)))
	if ru < 1 {
		dC = ac
		goto Y
	}
	rv = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jL = 0
	jM = jK
	dy = jL
	jN = ac
	jO = jL
ez:
	dz = 12
	rw = *(*int32)(unsafe.Add(a, uint32(jM+dz)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+dy)))
	jP = 0
	ry = m.G0
	be = ry - 16
	m.G0 = be
	rz = *(*int32)(unsafe.Add(a, uint32(rx+dz)))
	rA = Fn1799(m, rz, rv, be+dz)
	a = m.M
	if rA < jP {
		goto bo
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jQ == 0 {
		jU = jP
		goto bp
	}
	jR = Fn1654(m, jQ)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jS {
		goto bq
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jT
	if jT != 0 {
		goto bq
	}
	Fn2144(m, dA)
	a = m.M
bq:
	if -1 < jR {
		jU = jR
		goto bp
	}
	rB = Fn4117(m)
	a = m.M
	if rB != 0 {
		goto bo
	}
	rC = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, rC, 16892806)
	a = m.M
bo:
	bf = -1
eA:
	m.G0 = be + 16
	rD = base.B2i32(bf != 4)
	if bf != 4 {
		goto eB
	}
	dB = 1
eC:
	jV = -1
	if jV < bf {
		goto eD
	}
	aW = jV
eE:
	if bf < 0 {
		goto br
	}
	if rD == 0 {
		goto br
	}
	jW = jO + 1
	jX = *(*int32)(unsafe.Add(a, uint32(bV)))
	rE = *(*int32)(unsafe.Add(a, uint32(jX+8)))
	if rE <= jW {
		dC = aW
		goto Y
	}
	jM = jX
	dy = dy + 4
	jN = aW
	jO = jW
	goto ez
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if jd == 20214160 {
		goto eF
	}
	q0 = Fn2627(m, jd, 20214160)
	a = m.M
	if q0 == 0 {
		goto bs
	}
eF:
	q1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if q1 != 1 {
		goto bs
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if q2 != 20214160 {
		goto Z
	}
	q3 = Fn4225(m, t)
	a = m.M
	if q3 != 0 {
		goto Z
	}
	q4 = Fn4225(m, dm)
	a = m.M
	if q4 == 0 {
		goto Z
	}
	je = *(*int32)(unsafe.Add(a, _consts[6]))
	jf = *(*int32)(unsafe.Add(a, uint32(je+3836)))
	jg = jf + 4
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	dn = t + -8
	*(*int32)(unsafe.Add(a, uint32(jh))) = dn
	ji = t + -4
	q5 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jh | q5&3
	jj = je + 3824
	q6 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jf
	*(*int32)(unsafe.Add(a, uint32(jg))) = dn
Z:
	q7 = Fn2470(m, t, dm)
	a = m.M
	do = q7
	goto bj
bs:
	Fn4147(m, 16960608, 3121)
	a = m.M
	do = -1
	goto bj
X:
	rb = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if rb != 20225472 {
		goto eG
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if jk != -1 {
		jt = jk
		goto bt
	}
eG:
	jl = Fn2165(m, bd)
	a = m.M
	if jl != -1 {
		jt = jl
		goto bt
	}
	bX = 0
	aV = Fn4125(m)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	jm = *(*int32)(unsafe.Add(a, _consts[10]))
	if rc == jm {
		goto eH
	}
	Fn4105(m, aV)
	a = m.M
	af = bX
	goto k
bt:
	rg = Fn1781(m, dq, bd, jt, ay+12)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	af = rh
	goto k
eH:
	jn = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	if jn != 20193232 {
		goto eI
	}
	jp = 17036955
	jq = jm
eJ:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aV
	rf = Fn4103(m, jq, jp, ay)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jr {
		af = bX
		goto k
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = js
	if js != 0 {
		af = bX
		goto k
	}
	Fn2144(m, aV)
	a = m.M
	af = bX
	goto k
eI:
	rd = Fn2627(m, jn, 20193232)
	a = m.M
	if rd != 0 {
		goto eK
	}
	jo = 17036996
eL:
	re = *(*int32)(unsafe.Add(a, _consts[10]))
	jp = jo
	jq = re
	goto eJ
eK:
	jo = 17036955
	goto eL
l:
	if af != 0 {
		goto eM
	}
	az = Fn1648(m, aU&4091)
	a = m.M
	if az == 0 {
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dp)))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dI = *(*int32)(unsafe.Add(a, uint32(kb+4)))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if rO&32 != 0 {
		goto eN
	}
	if dI == 20193232 {
		goto eO
	}
	rP = Fn2627(m, dI, 20193232)
	a = m.M
	if rP == 0 {
		goto eP
	}
eO:
	rQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, rQ, 16792923)
	a = m.M
	dJ = -1
bu:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		dL = dK
		goto bv
	}
	b4 = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b4
	if b4 != 0 {
		dL = b4
		goto bv
	}
	Fn2144(m, az)
	a = m.M
	dL = b4
bv:
	if dJ < 0 {
		goto b
	}
	aA = Fn1648(m, aX)
	a = m.M
	if aA == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dN+87))))
	if rS&32 != 0 {
		goto eQ
	}
	if dN == 20193232 {
		goto eR
	}
	rT = Fn2627(m, dN, 20193232)
	a = m.M
	if rT == 0 {
		goto eS
	}
eR:
	rU = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, rU, 16792923)
	a = m.M
	dO = -1
bw:
	kg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kg {
		goto bx
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kh
	if kh != 0 {
		goto bx
	}
	Fn2144(m, aA)
	a = m.M
bx:
	if -1 < dO {
		aD = dL
		ah = R
		ai = S
		aj = T
		goto e
	}
	goto b
et:
	rm = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	jB = rm
	goto eu
ev:
	rp = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	jF = rp
	goto ew
ex:
	rs = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	jJ = rs
	goto ey
by:
	j0 = 3
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	j1 = 16964689
	dE = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	if j2&64 == dE {
		dF = dE
		goto bz
	}
	rI = Fn12685(m, j1)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if rI != j3 {
		dF = dE
		goto bz
	}
	if j2&32 == 0 {
		goto eT
	}
	j4 = b1 + 20
eU:
	rK = Fn12675(m, j4, j1, j3)
	a = m.M
	dF = base.B2i32(rK == 0)
bz:
	if dF == 0 {
		goto eV
	}
	aX = j0
	ag = dD
	R = 1
	S = ad
	T = ae
	goto l
Y:
	rF = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if jY == 20213584 {
		goto bA
	}
	rG = Fn2627(m, jY, 20213584)
	a = m.M
	if rG != 0 {
		goto bA
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	jZ = -1
eW:
	if jZ < 0 {
		goto b
	}
	dD = dC
	goto by
br:
	if aW < 0 {
		goto b
	}
	if dB != 0 {
		dD = aW
		goto by
	}
	dC = aW
	goto Y
bp:
	bf = int32(uint32(jU)>>12) & 15
	goto eA
eB:
	dB = jN
	goto eC
eD:
	aW = dB
	goto eE
bA:
	rH = Fn2468(m, u, rF)
	a = m.M
	jZ = rH
	goto eW
eV:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	j5 = 16964773
	dG = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	if j6&64 == dG {
		b3 = dG
		goto bB
	}
	rL = Fn12685(m, j5)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if rL != j7 {
		b3 = dG
		goto bB
	}
	if j6&32 == 0 {
		goto eX
	}
	j8 = b2 + 20
eY:
	rN = Fn12675(m, j8, j5, j7)
	a = m.M
	b3 = base.B2i32(rN == 0)
bB:
	if b3 != 0 {
		goto eZ
	}
	j9 = 1
e0:
	if b3 != 0 {
		goto e1
	}
	ka = ae
e2:
	aX = j0
	ag = dD
	R = ax
	S = j9
	T = ka
	goto l
eT:
	rJ = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	j4 = rJ
	goto eU
eX:
	rM = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	j8 = rM
	goto eY
eZ:
	j9 = ad
	goto e0
e1:
	ka = 1
	goto e2
eM:
	rW = m.G0
	b5 = rW - 16
	m.G0 = b5
	bg = Fn1653(m, af, b5+12)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if rX == 0 {
		goto e3
	}
	rY = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, rY, 16900847)
	a = m.M
e3:
	m.G0 = b5 + 16
	if bg != -1 {
		goto e4
	}
	ki = 0
	rZ = *(*int32)(unsafe.Add(a, _consts[2]))
	kj = *(*int32)(unsafe.Add(a, uint32(rZ+88)))
	if kj == ki {
		kk = ki
		goto e5
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(kj+4)))
	kk = r0
e5:
	if kk != 0 {
		goto b
	}
e4:
	if aX != 4 {
		aC = ag
		goto A
	}
	if bg&16 != 0 {
		aC = ag
		goto A
	}
	if aU&16 == 0 {
		aC = ag
		goto A
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if r1 == 1 {
		aC = ag
		goto A
	}
	aB = Fn1648(m, bg|16)
	a = m.M
	if aB == 0 {
		goto b
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dp)))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(kl+4)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+87))))
	if r2&32 != 0 {
		goto e6
	}
	if dQ == 20193232 {
		goto e7
	}
	r3 = Fn2627(m, dQ, 20193232)
	a = m.M
	if r3 == 0 {
		goto e8
	}
e7:
	r4 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, r4, 16792923)
	a = m.M
	dR = -1
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		dT = dS
		goto bD
	}
	b6 = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6
	if b6 != 0 {
		dT = b6
		goto bD
	}
	Fn2144(m, aB)
	a = m.M
	dT = b6
bD:
	if dR < 0 {
		goto b
	}
	aC = dT
A:
	if bg&134 == 0 {
		aD = aC
		ah = R
		ai = S
		aj = T
		goto e
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if r6 == 1 {
		aD = aC
		ah = R
		ai = S
		aj = T
		goto e
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bV)))
	r7 = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	if r7 < 1 {
		d0 = aC
		goto aa
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	kp = 0
	dU = kp
	kq = ko
	kr = bg
	b7 = kp
e9:
	dV = 12
	r9 = *(*int32)(unsafe.Add(a, uint32(kq+dV)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9+dU)))
	ks = 0
	sb = m.G0
	bh = sb - 16
	m.G0 = bh
	sc = *(*int32)(unsafe.Add(a, uint32(sa+dV)))
	sd = Fn1799(m, sc, r8, bh+dV)
	a = m.M
	if sd < ks {
		goto bE
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if kt == 0 {
		kx = ks
		goto bF
	}
	ku = Fn1654(m, kt)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kv {
		goto bG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = kw
	if kw != 0 {
		goto bG
	}
	Fn2144(m, dW)
	a = m.M
bG:
	if -1 < ku {
		kx = ku
		goto bF
	}
	se = Fn4117(m)
	a = m.M
	if se != 0 {
		goto bE
	}
	sf = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, sf, 16892806)
	a = m.M
bE:
	bi = -1
fa:
	m.G0 = bh + 16
	sg = base.B2i32(bi != 4)
	if bi != 4 {
		goto fb
	}
	dX = 1
fc:
	ky = -1
	if ky < bi {
		goto fd
	}
	dY = ky
fe:
	if bi < 0 {
		goto bH
	}
	if sg == 0 {
		goto bH
	}
	dZ = b7 + 1
	kz = *(*int32)(unsafe.Add(a, uint32(bV)))
	sh = *(*int32)(unsafe.Add(a, uint32(kz+8)))
	if sh <= dZ {
		d0 = dZ
		goto aa
	}
	dU = dU + 4
	kq = kz
	kr = dY
	b7 = dZ
	goto e9
eN:
	kc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kc {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kc + 1
ff:
	kd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kd {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kd + 1
fg:
	rR = Fn1792(m, kb, dH, az)
	a = m.M
	dJ = rR
	goto bu
eP:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dJ = -1
	goto bu
eQ:
	ke = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ke {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ke + 1
fh:
	kf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kf {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kf + 1
fi:
	rV = Fn1792(m, E, dM, aA)
	a = m.M
	dO = rV
	goto bw
eS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dO = -1
	goto bw
e6:
	km = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < km {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = km + 1
fj:
	kn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kn {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = kn + 1
fk:
	r5 = Fn1792(m, kl, dP, aB)
	a = m.M
	dR = r5
	goto bC
e8:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dR = -1
	goto bC
aa:
	si = *(*int32)(unsafe.Add(a, uint32(s)+76))
	kA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if kA == 20213584 {
		goto bI
	}
	sj = Fn2627(m, kA, 20213584)
	a = m.M
	if sj != 0 {
		goto bI
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	kB = -1
fl:
	if kB < 0 {
		goto b
	}
	aD = d0
	ah = R
	ai = S
	aj = T
	goto e
bH:
	if dY < 0 {
		goto b
	}
	if dX != 0 {
		aD = b7
		ah = R
		ai = S
		aj = T
		goto e
	}
	d0 = b7
	goto aa
bF:
	bi = int32(uint32(kx)>>12) & 15
	goto fa
fb:
	dX = kr
	goto fc
fd:
	dY = dX
	goto fe
bI:
	sk = Fn2468(m, u, si)
	a = m.M
	kB = sk
	goto fl
eg:
	so = Fn1812(m, sn, bj)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kC {
		goto bJ
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kD
	if kD != 0 {
		goto bJ
	}
	Fn2144(m, bj)
	a = m.M
bJ:
	kE = so
	goto eh
ej:
	sq = Fn1812(m, sp, bk)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto bK
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto bK
	}
	Fn2144(m, bk)
	a = m.M
bK:
	kH = sq
	goto ek
el:
	ss = Fn1812(m, sr, bl)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kI {
		goto bL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kJ
	if kJ != 0 {
		goto bL
	}
	Fn2144(m, bl)
	a = m.M
bL:
	kK = ss
	goto em
ed:
	kP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kQ
	if kQ != 0 {
		goto bM
	}
	Fn2144(m, b8)
	a = m.M
bM:
	kR = c9 + 1
	kS = *(*int32)(unsafe.Add(a, uint32(qw)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS+8)))
	if kR < kT {
		ik = kS
		c9 = kR
		goto dF
	}
	goto d8
d1:
	if ak != d3 {
		goto fm
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bo = Fn1569(m, ak, 0, sz)
	a = m.M
	if bo != 0 {
		goto fn
	}
	bp = -1
	goto z
ab:
	bp = d5
	goto z
fm:
	if d3 != 0 {
		goto fo
	}
	sA = Fn1574(m, ak, bn, bm, 0)
	a = m.M
	bp = sA
	goto z
fn:
	d4 = Fn1574(m, ak, bn, bm, bo)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kX {
		d5 = d4
		goto ab
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kY
	if kY != 0 {
		d5 = d4
		goto ab
	}
	Fn2144(m, bo)
	a = m.M
	bp = d4
	goto z
fo:
	sB = Fn1574(m, ak, bn, bm, d3)
	a = m.M
	d5 = sB
	goto ab
bd:
	if k7 == 1 {
		goto fp
	}
	sP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	lk = sP
fq:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(H+60))))
	ll = int32(uint32(sX)>>7) & 1
	lm = lk
fr:
	d8 = 0
	sY = Fn5003(m, lm, D, kU, v, I, ll)
	a = m.M
	if sY == d8 {
		f = U
		g = d8
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	cb = Fn541(m, kV, v, 112, 60, 16999213)
	a = m.M
	if cb == 0 {
		f = U
		g = d8
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	d9 = 1
	ln = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ln {
		f = U
		g = d9
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lo
	if lo != 0 {
		f = U
		g = d9
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	Fn2144(m, cb)
	a = m.M
	f = U
	g = d9
	h = V
	i = D
	j = I
	k = v
	l = W
	n = X
	goto a
d7:
	sO = *(*int32)(unsafe.Add(a, uint32(H+40)))
	k7 = sO
	goto bd
d6:
	kZ = 0
	sH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k0 = Fn2466(m, v, sH)
	a = m.M
	if k0 < kZ {
		al = kZ
		goto j
	}
	if k0 != 0 {
		goto fs
	}
	k1 = 0
	sI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k2 = Fn2466(m, I, sI)
	a = m.M
	if k2 < k1 {
		al = k1
		goto j
	}
	if k2 == 0 {
		goto V
	}
fs:
	k3 = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sK = Fn1807(m, D, sJ, bq)
	a = m.M
	if sK < k3 {
		al = k3
		goto j
	}
	k4 = 0
	sL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sM = Fn2467(m, v, sL)
	a = m.M
	if sM < k4 {
		al = k4
		goto j
	}
	goto V
d5:
	sG = Fn4117(m)
	a = m.M
	if sG == 0 {
		goto V
	}
	al = 0
	goto j
fp:
	k8 = 0
	k9 = Fn2467(m, v, 20277432)
	a = m.M
	if k9 < k8 {
		br = k8
		goto B
	}
	if k9 == 0 {
		goto ft
	}
	la = H + 60
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(la))))
	sR = sQ | 8
	*(*uint16)(unsafe.Add(a, uint32(la))) = uint16(sR)
ft:
	lb = 0
	lc = Fn2467(m, v, 20277540)
	a = m.M
	if lc < lb {
		br = lb
		goto B
	}
	if lc == 0 {
		goto fu
	}
	ld = H + 60
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(ld))))
	sT = sS | 16
	*(*uint16)(unsafe.Add(a, uint32(ld))) = uint16(sT)
fu:
	le = 0
	lf = Fn2467(m, v, 20277648)
	a = m.M
	if lf < le {
		br = le
		goto B
	}
	lg = 1
	if lf == 0 {
		br = lg
		goto B
	}
	lh = H + 60
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	sV = sU | 1024
	*(*uint16)(unsafe.Add(a, uint32(lh))) = uint16(sV)
	br = lg
B:
	if br == 0 {
		f = U
		g = 0
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	li = 1
	lj = *(*int32)(unsafe.Add(a, uint32(H+12)))
	sW = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if sW == li {
		ll = li
		lm = lj
		goto fr
	}
	lk = lj
	goto fq
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fq, b, d, f, bT, ao, ap, bU, bV, bW, e, fr, s, aq, ar, fs int32
	var c, ft, bg, bX, bY, bZ, bh, b0, bi, fu, i, fv, b1, K, U, V int32
	var W, X, L, as, bj, N, b2, Y, O, b3, b4, y, z, A, B, bk int32
	var Z, at, b5, b6, au, b7, b8, fw, av, aw, b9, ca, cb, cc, cd, ce int32
	var g, cf, fx, cg, ch, ci, aa, fy, fz, cj, fA, ck, fB, cl, fC, fD int32
	var fE, fF, fG, ax, fH, fI, fJ, fK, cm, fL, bl, ay, fM, C, bm, cn int32
	var co, fN, cp, cq, bn, bo, fO, fP, fQ, fR, fS, bp, fT, fU, fV, cr int32
	var cs, fW, fX, ct, az, aA, cu, cv, cw, cx, cy, cz, aB, aC, cA, cB int32
	var cC, cD, cE, cF, cG, cH, P, Q, fY, t, cI, cJ, fZ, f0, cK, aD int32
	var cL, f1, D, f2, bq, cM, aE, f3, f4, cN, f5, u, f6, cO, j, cP int32
	var f7, f8, cQ, cR, br, cS, aF, f9, ga, cT, cU, cV, gb, cW, ab, gc int32
	var gd, cX, cY, ge, gf, ac, gg, gh, cZ, c0, gi, v, R, gj, gk, k int32
	var gl, aG, bs, bt, c1, ad, h, c2, gm, c3, c4, gn, gp, c5, gq, c6 int32
	var gr, c7, gs, gt, gu, gv, gw, aH, gx, gy, gz, gA, c8, gB, bu, aI int32
	var gC, E, bv, c9, da, gD, db, dc, bw, bx, gE, gF, gG, gH, gI, by int32
	var gJ, gK, gL, dd, de, gM, gN, df, aJ, aK, dg, dh, di, dj, dk, dl int32
	var aL, aM, dm, dn, do, dp, dq, dr, ds, dt, S, du, dv, dw, aN, w int32
	var gO, gP, gQ, l, dx, gR, gS, dy, dz, bz, dA, aO, gT, gU, dB, dC int32
	var dD, gV, dE, ae, gW, gX, dF, dG, gY, gZ, af, g0, g1, dH, dI, bA int32
	var g2, aP, g3, F, bB, dJ, g4, dK, bC, g5, g6, g7, g8, g9, ag, ha int32
	var x, n, dL, G, hb, hc, bD, hd, aQ, he, H, bE, dM, hf, dN, bF int32
	var hg, hh, hi, hj, hk, ah, hl, o, dO, hm, hn, dP, dQ, bG, dR, aR int32
	var ho, hp, dS, dT, dU, hq, dV, ai, hr, hs, dW, dX, ht, hu, aj, hv int32
	var hw, dY, dZ, hx, hy, d0, d1, hz, d2, hA, d3, d4, hB, hC, hD, hE int32
	var hF, aS, hG, hH, hI, hJ, d5, hK, p, hL, hM, bH, aT, hN, I, bI int32
	var d6, d7, hO, d8, d9, bJ, bK, hP, hQ, hR, hS, hT, bL, hU, hV, hW int32
	var ea, eb, hX, aU, aV, ec, ed, ee, ef, eg, eh, hY, q, hZ, bM, ak int32
	var bN, ei, r, ej, h0, h1, h2, ek, h3, el, em, h4, h5, h6, h7, h8 int32
	var aW, h9, ia, ib, ic, en, id, bO, aX, ie, J, bP, eo, ep, ig, eq int32
	var er, bQ, bR, ih, ii, ij, ik, il, bS, im, in, io, es, et, ip, eu int32
	var ev, aY, aZ, ew, ex, ey, ez, eA, eB, eC, eD, T, eE, eF, eG, iq int32
	var eH, a0, a1, eI, eJ, eK, eL, eM, eN, al, a2, eO, eP, a3, eQ, eR int32
	var ir, a4, a5, eS, eT, eU, eV, a6, eW, eX, eY, eZ, e0, am, a7, e1 int32
	var e2, a8, e3, e4, is, a9, ba, e5, e6, e7, e8, an, bb, e9, fa, bc int32
	var fb, fc, it, bd, be, fd, fe, ff, fg, fh, fi int32
	var bf, fj, fk, iu, iv, iw, ix, iy, fl, fm, fn, fo, iz, iA, fp, iB int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	_, _, _, _, _ = fI, gy, gO, hH, ia
	fq = m.G0
	b = fq - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
aC:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if ap == 0 {
		goto U
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= bU {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
U:
	if ao == 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fr != bW {
		goto aD
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(s) <= uint32(e) {
		goto aE
	}
	aq = 0
	ar = 19576268
	fs = m.G0
	c = fs - 32
	m.G0 = c
	if uint32(e) < uint32(aq) {
		goto aF
	}
	if uint32(e) < uint32(s) {
		goto aG
	}
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aq) <= uint32(s) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
a:
	an = b + 4
	bb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bb == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fa
	if fa != 0 {
		goto r
	}
	Fn2144(m, bb)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if bc == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fc
	if fc != 0 {
		goto s
	}
	Fn2144(m, bc)
	a = m.M
s:
	it = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if it == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an)+28))
	be = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if be == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fe
	if fe != 0 {
		goto t
	}
	Fn2144(m, be)
	a = m.M
t:
	if bd == 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ff {
		goto g
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	if fg != 0 {
		goto g
	}
	Fn2144(m, bd)
	a = m.M
g:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fh {
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fi
	if fi != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
W:
	if R != 0 {
		goto aI
	}
	x = 0
u:
	if uint32(f) <= uint32(x) {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+x<<2+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dL + 1
aJ:
	G = Fn12723(m, 39)
	a = m.M
	if G == 0 {
		goto aK
	}
	hb = 0
	iP = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(G)+31)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(G))) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if hc == hb {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bD != hd {
		goto X
	}
	aQ = l3 + 144
	he = m.G0
	H = he - 16
	m.G0 = H
	bE = 4
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hf = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dN = dM << 1
	if uint32(bE) < uint32(dN) {
		goto aM
	}
	bF = bE
aN:
	Fn8635(m, H+bE, dM, hf, bF, 4, 36)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hg != 1 {
		goto aO
	}
	hh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, hh, hi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gi = m.G0
	v = gi - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	fp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fp | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fp | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19576252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if f == e {
		R = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	fl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl | base.I64_extend_i32_u(b+36)
	Fn8591(m, b+60, 16777635, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	P = l0 + 8
	Q = b + 56
	fY = m.G0
	t = fY - 32
	m.G0 = t
	cI = Fn8818(m)
	a = m.M
	Fn8799(m, t+4, Q)
	a = m.M
	if cI == 2 {
		goto aS
	}
	Fn4821(m, cI)
	a = m.M
aS:
	cJ = -1
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[24]))
	cK = f0 + cJ
	*(*int32)(unsafe.Add(a, _consts[24])) = cK
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if aD == fZ {
		goto w
	}
	if 0 < cK {
		goto aT
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if uint32(e) <= uint32(s) {
		goto aQ
	}
	bg = f + 1
	bX = bg - e
	if uint32(bg) < uint32(bX) {
		goto aU
	}
	bY = bX
aV:
	if uint32(e) < uint32(bg) {
		goto aW
	}
	bZ = 0
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = 2
	bi = bh + s<<(uint(b0)%32)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	b1 = 1
	K = 0
	U = bi + 4
	V = b1
	W = bZ
	X = bh
	L = fu
h:
	as = K
	bj = d + 16 + K<<2
	N = U
	b2 = V
	Y = W
	O = X
aY:
	if b2 == 2 {
		b4 = O
		goto Y
	}
	b3 = 1
	if O == 0 {
		goto Z
	}
	if O == bi {
		goto Z
	}
	y = N
	z = b3
	A = Y
	B = O + 4
	bk = O
aa:
	if f != as {
		goto aZ
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Z = b + 4
	at = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if at == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b6
	if b6 != 0 {
		goto x
	}
	Fn2144(m, at)
	a = m.M
x:
	au = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if au == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if b8 != 0 {
		goto y
	}
	Fn2144(m, au)
	a = m.M
y:
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if fw == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aw == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ca
	if ca != 0 {
		goto z
	}
	Fn2144(m, aw)
	a = m.M
z:
	if av == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cc
	if cc != 0 {
		goto i
	}
	Fn2144(m, av)
	a = m.M
i:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
aD:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ft == 1 {
		goto aR
	}
	R = e
	goto W
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fk | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fk | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fj | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bY = 0
	goto aV
aW:
	bZ = bY
	goto aX
ab:
	Fn2144(m, cG)
	a = m.M
	K = aa
	U = y
	V = z
	W = A
	X = B
	L = cH
	goto h
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cj
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ck
	if aC == 0 {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cB
	if cB != 0 {
		goto A
	}
	Fn2144(m, aC)
	a = m.M
A:
	cC = 2
	if aB == 0 {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cC
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cC
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cE
	cF = 2
	if cE != 0 {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cF
		goto h
	}
	cG = aB
	cH = cF
	goto ab
aZ:
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
a2:
	Fn8896(m, b+56, b+4, as)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fx != 1 {
		goto a3
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
a4:
	y = N
	z = b3
	A = Y + -1
	B = 0
	bk = bi
	goto aa
Y:
	if N == bh+e<<(uint(b0)%32) {
		goto a0
	}
	y = N + 4
	z = 2
	A = Y
	B = b4
	bk = N
	goto aa
Z:
	if Y != 0 {
		goto a4
	}
	b4 = 0
	goto Y
a3:
	ci = 1
	aa = as + ci
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fy != ci {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = fA
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = fz
	fB = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	cl = fB + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if fC != 1 {
		cm = cl
		goto a6
	}
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if fD == 3 {
		goto ac
	}
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch fE {
	default:
	case 2:
		goto a7
	case 3:
		goto ac
	}
	fF = 0
	fG = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(fG)
	ax = Fn12722(m, 112)
	a = m.M
	if ax == fF {
		goto a8
	}
	fH = 32
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	fI = 0
	fJ = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(fJ)
	*(*int32)(unsafe.Add(a, _consts[26])) = ax
ac:
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	cm = fK + 8
a6:
	if fv&b1 != 0 {
		goto aP
	}
	if L&255 == 1 {
		goto ad
	}
	fL = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fL != bl {
		bp = bl
		goto ae
	}
	ay = 1
	fM = m.G0
	C = fM - 16
	m.G0 = C
	bm = ay + bl
	if uint32(ay) <= uint32(bm) {
		goto a9
	}
	cn = 0
	Fn8633(m, cn, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	goto a1
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto bb
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz == 0 {
		cG = g
		cH = L
		goto ab
	}
bb:
	as = aa
	bj = bj + 4
	N = y
	b2 = z
	Y = A
	O = B
	goto aY
a7:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	fV = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fV)
	Fn8994(m, b+40, cm, b+56, i, l3)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto af
	}
	Fn2144(m, g)
	a = m.M
af:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fW == -1 {
		goto ba
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iy
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	az = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cj
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ck
	if aA == ct {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cv
	if cv != 0 {
		goto B
	}
	Fn2144(m, aA)
	a = m.M
B:
	if az == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp + 1
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = 44
	*(*uint8)(unsafe.Add(a, uint32(fT+bp))) = uint8(fU)
	goto ad
bc:
	fS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = fS
	goto ae
a9:
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = 8
	cq = co << 1
	if uint32(bm) < uint32(cq) {
		goto bd
	}
	bn = bm
be:
	if uint32(bn) < uint32(cp) {
		goto bf
	}
	bo = bn
bg:
	Fn8635(m, C+4, co, fN, bo, ay, ay)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fO != 1 {
		goto bh
	}
	fP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, fP, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bn = cq
	goto be
bf:
	bo = cp
	goto bg
bh:
	fR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fR
	m.G0 = C + 16
	goto bc
bi:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 56
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if cP == 2 {
		goto C
	}
	if cP != 0 {
		goto bj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f7 == 0 {
		goto C
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = f8
bk:
	Fn12725(m, cW)
	a = m.M
C:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ab == 0 {
		goto j
	}
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[24]))
	if gc < gd {
		goto bl
	}
	Fn8601(m, ab)
	a = m.M
j:
	ge = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ge < 1 {
		goto bm
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, gf)
	a = m.M
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ac == 0 {
		goto k
	}
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[24]))
	if gg < gh {
		goto bn
	}
	Fn8601(m, ac)
	a = m.M
bo:
	goto a
w:
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if f1 != -1 {
		goto bp
	}
	cM = cJ
	fo = fm
bq:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if aE == 0 {
		goto D
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f3 < f4 {
		goto br
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cL {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL + 1
	goto w
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f5
	iz = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = iz
	u = Fn12722(m, 32)
	a = m.M
	if u == 0 {
		goto bs
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f6
	iA = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = iA
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fo
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cO)
	m.G0 = t + 32
	goto bi
bt:
	Fn8633(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	D = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if D != 0 {
		goto bu
	}
	fn = 1
bv:
	cM = D
	fo = base.I64_extend_i32_u(D)<<32 | fn
	goto bq
bu:
	f2 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bq = Fn12722(m, D)
	a = m.M
	if bq == 0 {
		goto bt
	}
	if D == 0 {
		goto bw
	}
	base.MemoryCopy(m, bq, f2, D)
bw:
	fn = base.I64_extend_i32_u(bq)
	goto bv
br:
	cN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cN + 1
	goto D
bs:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cR == 0 {
		goto bx
	}
	br = cQ
	cS = cR
by:
	aF = *(*int32)(unsafe.Add(a, uint32(br)))
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[24]))
	if f9 < ga {
		goto bz
	}
	Fn8601(m, aF)
	a = m.M
E:
	cV = cS + -1
	if cV != 0 {
		br = br + 4
		cS = cV
		goto by
	}
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gb == 0 {
		goto C
	}
	cW = cQ
	goto bk
bz:
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cU
	if cU != 0 {
		goto E
	}
	Fn2144(m, aF)
	a = m.M
	goto E
bl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
	goto j
k:
	goto bo
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	if c0 != 0 {
		goto k
	}
	Fn2144(m, ac)
	a = m.M
	goto k
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		goto ag
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e0
	if e0 != 0 {
		goto ag
	}
	Fn2144(m, d)
	a = m.M
ag:
	am = b + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a7 == 0 {
		goto F
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto F
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto F
	}
	Fn2144(m, a7)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if a8 == 0 {
		goto G
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto G
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto G
	}
	Fn2144(m, a8)
	a = m.M
G:
	is = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if is == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ba == 0 {
		goto H
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e5 {
		goto H
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e6
	if e6 != 0 {
		goto H
	}
	Fn2144(m, ba)
	a = m.M
H:
	if a9 == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto l
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto l
	}
	Fn2144(m, a9)
	a = m.M
l:
	goto b
ah:
	Fn2144(m, eY)
	a = m.M
	goto c
ai:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i2
	eW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eW {
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eX
	if eX != 0 {
		goto c
	}
	eY = a6
	goto ah
v:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto aj
	}
	Fn2144(m, d)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	al = b + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a2 == 0 {
		goto I
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eO {
		goto I
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eP
	if eP != 0 {
		goto I
	}
	Fn2144(m, a2)
	a = m.M
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if a3 == 0 {
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eR
	if eR != 0 {
		goto J
	}
	Fn2144(m, a3)
	a = m.M
J:
	ir = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if ir == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if a5 == 0 {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	if eT != 0 {
		goto K
	}
	Fn2144(m, a5)
	a = m.M
K:
	if a4 == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		goto m
	}
	Fn2144(m, a4)
	a = m.M
m:
	goto b
aK:
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iq
	iY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iY
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eG
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eF
	if a1 == eH {
		goto L
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eI {
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eJ
	if eJ != 0 {
		goto L
	}
	Fn2144(m, a1)
	a = m.M
L:
	if a0 == 0 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto c
	}
	eY = a0
	goto ah
bA:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8571(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aG = 0
	bs = d + 16
	bt = gj
	c1 = R << 2
	ad = gk
bD:
	if f != aG {
		goto bE
	}
	aN = f
bF:
	if uint32(R) <= uint32(f) {
		x = aN
		goto u
	}
	w = Fn12723(m, 41)
	a = m.M
	if w == 0 {
		goto bC
	}
	gO = 0
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(w)+40)) = uint8(gP)
	iG = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(w))) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if gQ != 0 {
		goto bG
	}
	l = b + 56
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if dx == 2 {
		goto M
	}
	if dx != 0 {
		goto bH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gR == 0 {
		goto M
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dE = gS
bI:
	Fn12725(m, dE)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ae == 0 {
		goto n
	}
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[24]))
	if gW < gX {
		goto bJ
	}
	Fn8601(m, ae)
	a = m.M
n:
	gY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if gY < 1 {
		goto bK
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn12725(m, gZ)
	a = m.M
bK:
	af = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if af == 0 {
		goto o
	}
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if g0 < g1 {
		goto bL
	}
	Fn8601(m, af)
	a = m.M
bM:
	x = aN
	goto u
bN:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c2 + 1
bO:
	Fn8896(m, b+56, b+4, aG)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gm == 0 {
		goto bP
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gn != 1 {
		goto bQ
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gq
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gp
	gr = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c7 = gr + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gs != 1 {
		c8 = c7
		goto bR
	}
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if gt == 3 {
		goto al
	}
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch gu {
	default:
	case 2:
		goto bS
	case 3:
		goto al
	}
	gv = 0
	gw = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(gw)
	aH = Fn12722(m, 112)
	a = m.M
	if aH == gv {
		goto bT
	}
	gx = 32
	*(*uint8)(unsafe.Add(a, uint32(aH)+8)) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4294967297
	gy = 0
	gz = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(gz)
	*(*int32)(unsafe.Add(a, _consts[26])) = aH
al:
	gA = *(*int32)(unsafe.Add(a, _consts[26]))
	c8 = gA + 8
bR:
	if gl&1 != 0 {
		goto bU
	}
	if ad&255 == 1 {
		goto am
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gB != bu {
		by = bu
		goto an
	}
	aI = 1
	gC = m.G0
	E = gC - 16
	m.G0 = E
	bv = aI + bu
	if uint32(aI) <= uint32(bv) {
		goto bV
	}
	c9 = 0
	Fn8633(m, c9, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	goto bN
d:
	du = 4
	dv = aG + 1
	dw = c1 + -4
	if dw != 0 {
		aG = dv
		bs = bs + du
		bt = bt + du
		c1 = dw
		ad = S
		goto bD
	}
	aN = dv
	goto bF
ao:
	Fn2144(m, ds)
	a = m.M
	S = dt
	goto d
bW:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c5
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aM == 0 {
		goto N
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto N
	}
	Fn2144(m, aM)
	a = m.M
N:
	do = 2
	if aL == 0 {
		S = do
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		S = do
		goto d
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dq
	dr = 2
	if dq != 0 {
		S = dr
		goto d
	}
	ds = aL
	dt = dr
	goto ao
bQ:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		S = ad
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl == 0 {
		ds = h
		dt = ad
		goto ao
	}
	S = ad
	goto d
bS:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gL = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(gL)
	Fn8994(m, b+40, c8, b+56, k, l3)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto ap
	}
	Fn2144(m, h)
	a = m.M
ap:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gM == -1 {
		goto bW
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gN
	iF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iF
	df = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c5
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aK == df {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dh
	if dh != 0 {
		goto O
	}
	Fn2144(m, aK)
	a = m.M
O:
	if aJ == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < di {
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj
	if dj != 0 {
		goto a
	}
	Fn2144(m, aJ)
	a = m.M
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = by + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gK = 44
	*(*uint8)(unsafe.Add(a, uint32(gJ+by))) = uint8(gK)
	goto am
bX:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	by = gI
	goto an
bV:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	db = 8
	dc = da << 1
	if uint32(bv) < uint32(dc) {
		goto bY
	}
	bw = bv
bZ:
	if uint32(bw) < uint32(db) {
		goto b0
	}
	bx = bw
b1:
	Fn8635(m, E+4, da, gD, bx, aI, aI)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gE != 1 {
		goto b2
	}
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, gF, gG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	bw = dc
	goto bZ
b0:
	bx = db
	goto b1
b2:
	gH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = gH
	m.G0 = E + 16
	goto bX
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bA != g2 {
		goto aq
	}
	aP = l3 + 144
	g3 = m.G0
	F = g3 - 16
	m.G0 = F
	bB = 4
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dK = dJ << 1
	if uint32(bB) < uint32(dK) {
		goto b3
	}
	bC = bB
b4:
	Fn8635(m, F+bB, dJ, g4, bC, 4, 36)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if g5 != 1 {
		goto b5
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, g6, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dz == 0 {
		goto b6
	}
	bz = dy
	dA = dz
b7:
	aO = *(*int32)(unsafe.Add(a, uint32(bz)))
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[24]))
	if gT < gU {
		goto b8
	}
	Fn8601(m, aO)
	a = m.M
P:
	dD = dA + -1
	if dD != 0 {
		bz = bz + 4
		dA = dD
		goto b7
	}
b6:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gV == 0 {
		goto M
	}
	dE = dy
	goto bI
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dC
	if dC != 0 {
		goto P
	}
	Fn2144(m, aO)
	a = m.M
	goto P
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto n
	}
	Fn2144(m, ae)
	a = m.M
	goto n
o:
	goto bM
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dI
	if dI != 0 {
		goto o
	}
	Fn2144(m, af)
	a = m.M
	goto o
aq:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bA + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ag = g9 + bA*36
	iL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ag))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = iO
	ha = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = ha
	x = aN
	goto u
b3:
	bC = dK
	goto b4
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = g8
	m.G0 = F + 16
	goto aq
ar:
	Fn8896(m, b+56, b+4, R)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hx != 0 {
		a6 = n
		goto ai
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hy&1 != 0 {
		goto b9
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 == 0 {
		eg = n
		goto as
	}
f:
	if f-x == 1 {
		goto v
	}
	eh = 1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bM = x<<2 + d + 20
	ak = hY
	bN = R + eh
	ei = x ^ -1 + f
ca:
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ej + 1
cb:
	Fn8896(m, b+56, b+4, bN)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h0 == 1 {
		a6 = r
		goto ai
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h1 != 1 {
		goto cc
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = h3
	el = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	em = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if h4 != 1 {
		en = em
		goto cd
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if h5 == 3 {
		goto at
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch h6 {
	default:
	case 2:
		goto ce
	case 3:
		goto at
	}
	h7 = 0
	h8 = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(h8)
	aW = Fn12722(m, 112)
	a = m.M
	if aW == h7 {
		goto cf
	}
	h9 = 32
	*(*uint8)(unsafe.Add(a, uint32(aW)+8)) = uint8(h9)
	*(*int64)(unsafe.Add(a, uint32(aW))) = 4294967297
	ia = 0
	ib = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(ib)
	*(*int32)(unsafe.Add(a, _consts[26])) = aW
at:
	ic = *(*int32)(unsafe.Add(a, _consts[26]))
	en = ic + 8
cd:
	if hZ&eh != 0 {
		goto bA
	}
	if ak&255 == 1 {
		goto au
	}
	id = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if id != bO {
		bS = bO
		goto av
	}
	aX = 1
	ie = m.G0
	J = ie - 16
	m.G0 = J
	bP = aX + bO
	if uint32(aX) <= uint32(bP) {
		goto cg
	}
	eo = 0
	Fn8633(m, eo, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	o = b + 56
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if dO == 2 {
		goto Q
	}
	if dO != 0 {
		goto ch
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hm == 0 {
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dV = hn
ci:
	Fn12725(m, dV)
	a = m.M
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ai == 0 {
		goto p
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[24]))
	if hr < hs {
		goto cj
	}
	Fn8601(m, ai)
	a = m.M
p:
	ht = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ht < 1 {
		goto ck
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Fn12725(m, hu)
	a = m.M
ck:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aj == 0 {
		goto q
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	if hv < hw {
		goto cl
	}
	Fn8601(m, aj)
	a = m.M
cm:
	goto ar
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bD + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ah = hk + bD*36
	iU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ah))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = iX
	hl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = hl
	goto ar
aM:
	bF = dN
	goto aN
aO:
	hj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = hj
	m.G0 = H + 16
	goto X
ch:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dQ == 0 {
		goto cn
	}
	bG = dP
	dR = dQ
co:
	aR = *(*int32)(unsafe.Add(a, uint32(bG)))
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[24]))
	if ho < hp {
		goto cp
	}
	Fn8601(m, aR)
	a = m.M
R:
	dU = dR + -1
	if dU != 0 {
		bG = bG + 4
		dR = dU
		goto co
	}
cn:
	hq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hq == 0 {
		goto Q
	}
	dV = dP
	goto ci
cp:
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		goto R
	}
	Fn2144(m, aR)
	a = m.M
	goto R
cj:
	dW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dW {
		goto p
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dX
	if dX != 0 {
		goto p
	}
	Fn2144(m, ai)
	a = m.M
	goto p
q:
	goto cm
cl:
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto q
	}
	Fn2144(m, aj)
	a = m.M
	goto q
as:
	Fn2144(m, eg)
	a = m.M
	goto f
b9:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = hA
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	d4 = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if hB != 1 {
		d5 = d4
		goto cq
	}
	hC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if hC == 3 {
		goto aw
	}
	hD = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch hD {
	default:
	case 2:
		goto cr
	case 3:
		goto aw
	}
	hE = 0
	hF = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(hF)
	aS = Fn12722(m, 112)
	a = m.M
	if aS == hE {
		goto cs
	}
	hG = 32
	*(*uint8)(unsafe.Add(a, uint32(aS)+8)) = uint8(hG)
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4294967297
	hH = 0
	hI = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(hI)
	*(*int32)(unsafe.Add(a, _consts[26])) = aS
aw:
	hJ = *(*int32)(unsafe.Add(a, _consts[26]))
	d5 = hJ + 8
cq:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if hK == 1 {
		goto bB
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if hL == 1 {
		goto ax
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hM != bH {
		bL = bH
		goto ay
	}
	aT = 1
	hN = m.G0
	I = hN - 16
	m.G0 = I
	bI = aT + bH
	if uint32(aT) <= uint32(bI) {
		goto ct
	}
	d6 = 0
	Fn8633(m, d6, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hW = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(hW)
	Fn8994(m, b+40, d5, b+56, p, l3)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	if eb != 0 {
		goto az
	}
	Fn2144(m, n)
	a = m.M
az:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hX != -1 {
		eF = d3
		eG = d2
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = d2
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = d3
	if aV == 0 {
		goto S
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ec {
		goto S
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed
	if ed != 0 {
		goto S
	}
	Fn2144(m, aV)
	a = m.M
S:
	if aU == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ee {
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ef
	if ef != 0 {
		goto f
	}
	eg = aU
	goto as
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bL + 1
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hV = 44
	*(*uint8)(unsafe.Add(a, uint32(hU+bL))) = uint8(hV)
	goto ax
cu:
	hT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = hT
	goto ay
ct:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	hO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d8 = 8
	d9 = d7 << 1
	if uint32(bI) < uint32(d9) {
		goto cv
	}
	bJ = bI
cw:
	if uint32(bJ) < uint32(d8) {
		goto cx
	}
	bK = bJ
cy:
	Fn8635(m, I+4, d7, hO, bK, aT, aT)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hP != 1 {
		goto cz
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, hQ, hR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	bJ = d9
	goto cw
cx:
	bK = d8
	goto cy
cz:
	hS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hS
	m.G0 = I + 16
	goto cu
e:
	eE = ei + -1
	if eE != 0 {
		bM = bM + 4
		ak = T
		bN = bN + 1
		ei = eE
		goto ca
	}
	goto v
aA:
	Fn2144(m, eC)
	a = m.M
	T = eD
	goto e
cA:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ek
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = el
	if aZ == 0 {
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ew {
		goto T
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ex
	if ex != 0 {
		goto T
	}
	Fn2144(m, aZ)
	a = m.M
T:
	ey = 2
	if aY == 0 {
		T = ey
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		T = ey
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	eB = 2
	if eA != 0 {
		T = eB
		goto e
	}
	eC = aY
	eD = eB
	goto aA
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		T = ak
		goto e
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev == 0 {
		eC = r
		eD = ak
		goto aA
	}
	T = ak
	goto e
ce:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	io = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(io)
	Fn8994(m, b+40, en, b+56, q, l3)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto aB
	}
	Fn2144(m, r)
	a = m.M
aB:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ip == -1 {
		goto cA
	}
	eF = el
	eG = ek
	goto ak
av:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bS + 1
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	in = 44
	*(*uint8)(unsafe.Add(a, uint32(im+bS))) = uint8(in)
	goto au
cB:
	il = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = il
	goto av
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eq = 8
	er = ep << 1
	if uint32(bP) < uint32(er) {
		goto cC
	}
	bQ = bP
cD:
	if uint32(bQ) < uint32(eq) {
		goto cE
	}
	bR = bQ
cF:
	Fn8635(m, J+4, ep, ig, bR, aX, aX)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ih != 1 {
		goto cG
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, ii, ij)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	bQ = er
	goto cD
cE:
	bR = eq
	goto cF
cG:
	ik = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ik
	m.G0 = J + 16
	goto cB
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fq, b, d, f, bT, ao, ap, bU, bV, bW, e, fr, s, aq, ar, fs int32
	var c, ft, bg, bX, bY, bZ, bh, b0, bi, fu, i, fv, b1, K, U, V int32
	var W, X, L, as, bj, N, b2, Y, O, b3, b4, y, z, A, B, bk int32
	var Z, at, b5, b6, au, b7, b8, fw, av, aw, b9, ca, cb, cc, cd, ce int32
	var g, cf, fx, cg, ch, ci, aa, fy, fz, cj, fA, ck, fB, cl, fC, fD int32
	var fE, fF, fG, ax, fH, fI, fJ, fK, cm, fL, bl, ay, fM, C, bm, cn int32
	var co, fN, cp, cq, bn, bo, fO, fP, fQ, fR, fS, bp, fT, fU, fV, cr int32
	var cs, fW, fX, ct, az, aA, cu, cv, cw, cx, cy, cz, aB, aC, cA, cB int32
	var cC, cD, cE, cF, cG, cH, P, Q, fY, t, cI, cJ, fZ, f0, cK, aD int32
	var cL, f1, D, f2, bq, cM, aE, f3, f4, cN, f5, u, f6, cO, j, cP int32
	var f7, f8, cQ, cR, br, cS, aF, f9, ga, cT, cU, cV, gb, cW, ab, gc int32
	var gd, cX, cY, ge, gf, ac, gg, gh, cZ, c0, gi, v, R, gj, gk, k int32
	var gl, aG, bs, bt, c1, ad, h, c2, gm, c3, c4, gn, gp, c5, gq, c6 int32
	var gr, c7, gs, gt, gu, gv, gw, aH, gx, gy, gz, gA, c8, gB, bu, aI int32
	var gC, E, bv, c9, da, gD, db, dc, bw, bx, gE, gF, gG, gH, gI, by int32
	var gJ, gK, gL, dd, de, gM, gN, df, aJ, aK, dg, dh, di, dj, dk, dl int32
	var aL, aM, dm, dn, do, dp, dq, dr, ds, dt, S, du, dv, dw, aN, w int32
	var gO, gP, gQ, l, dx, gR, gS, dy, dz, bz, dA, aO, gT, gU, dB, dC int32
	var dD, gV, dE, ae, gW, gX, dF, dG, gY, gZ, af, g0, g1, dH, dI, bA int32
	var g2, aP, g3, F, bB, dJ, g4, dK, bC, g5, g6, g7, g8, g9, ag, ha int32
	var x, n, dL, G, hb, hc, bD, hd, aQ, he, H, bE, dM, hf, dN, bF int32
	var hg, hh, hi, hj, hk, ah, hl, o, dO, hm, hn, dP, dQ, bG, dR, aR int32
	var ho, hp, dS, dT, dU, hq, dV, ai, hr, hs, dW, dX, ht, hu, aj, hv int32
	var hw, dY, dZ, hx, hy, d0, d1, hz, d2, hA, d3, d4, hB, hC, hD, hE int32
	var hF, aS, hG, hH, hI, hJ, d5, hK, p, hL, hM, bH, aT, hN, I, bI int32
	var d6, d7, hO, d8, d9, bJ, bK, hP, hQ, hR, hS, hT, bL, hU, hV, hW int32
	var ea, eb, hX, aU, aV, ec, ed, ee, ef, eg, eh, hY, q, hZ, bM, ak int32
	var bN, ei, r, ej, h0, h1, h2, ek, h3, el, em, h4, h5, h6, h7, h8 int32
	var aW, h9, ia, ib, ic, en, id, bO, aX, ie, J, bP, eo, ep, ig, eq int32
	var er, bQ, bR, ih, ii, ij, ik, il, bS, im, in, io, es, et, ip, eu int32
	var ev, aY, aZ, ew, ex, ey, ez, eA, eB, eC, eD, T, eE, eF, eG, iq int32
	var eH, a0, a1, eI, eJ, eK, eL, eM, eN, al, a2, eO, eP, a3, eQ, eR int32
	var ir, a4, a5, eS, eT, eU, eV, a6, eW, eX, eY, eZ, e0, am, a7, e1 int32
	var e2, a8, e3, e4, is, a9, ba, e5, e6, e7, e8, an, bb, e9, fa, bc int32
	var fb, fc, it, bd, be, fd, fe, ff, fg, fh, fi int32
	var bf, fj, fk, iu, iv, iw, ix, iy, fl, fm, fn, fo, iz, iA, fp, iB int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	_, _, _, _, _ = fI, gy, gO, hH, ia
	fq = m.G0
	b = fq - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
aC:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if ap == 0 {
		goto U
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= bU {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
U:
	if ao == 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fr != bW {
		goto aD
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(s) <= uint32(e) {
		goto aE
	}
	aq = 0
	ar = 19576268
	fs = m.G0
	c = fs - 32
	m.G0 = c
	if uint32(e) < uint32(aq) {
		goto aF
	}
	if uint32(e) < uint32(s) {
		goto aG
	}
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aq) <= uint32(s) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
a:
	an = b + 4
	bb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bb == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fa
	if fa != 0 {
		goto r
	}
	Fn2144(m, bb)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if bc == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fc
	if fc != 0 {
		goto s
	}
	Fn2144(m, bc)
	a = m.M
s:
	it = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if it == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an)+28))
	be = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if be == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fe
	if fe != 0 {
		goto t
	}
	Fn2144(m, be)
	a = m.M
t:
	if bd == 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ff {
		goto g
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	if fg != 0 {
		goto g
	}
	Fn2144(m, bd)
	a = m.M
g:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fh {
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fi
	if fi != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
W:
	if R != 0 {
		goto aI
	}
	x = 0
u:
	if uint32(f) <= uint32(x) {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+x<<2+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dL + 1
aJ:
	G = Fn12723(m, 39)
	a = m.M
	if G == 0 {
		goto aK
	}
	hb = 0
	iP = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(G)+31)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(G))) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if hc == hb {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bD != hd {
		goto X
	}
	aQ = l3 + 144
	he = m.G0
	H = he - 16
	m.G0 = H
	bE = 4
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hf = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dN = dM << 1
	if uint32(bE) < uint32(dN) {
		goto aM
	}
	bF = bE
aN:
	Fn8635(m, H+bE, dM, hf, bF, 4, 36)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hg != 1 {
		goto aO
	}
	hh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, hh, hi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gi = m.G0
	v = gi - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	fp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fp | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fp | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19576252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if f == e {
		R = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	fl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl | base.I64_extend_i32_u(b+36)
	Fn8591(m, b+60, 16777635, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	P = l0 + 8
	Q = b + 56
	fY = m.G0
	t = fY - 32
	m.G0 = t
	cI = Fn8818(m)
	a = m.M
	Fn8799(m, t+4, Q)
	a = m.M
	if cI == 2 {
		goto aS
	}
	Fn4821(m, cI)
	a = m.M
aS:
	cJ = -1
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[24]))
	cK = f0 + cJ
	*(*int32)(unsafe.Add(a, _consts[24])) = cK
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if aD == fZ {
		goto w
	}
	if 0 < cK {
		goto aT
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if uint32(e) <= uint32(s) {
		goto aQ
	}
	bg = f + 1
	bX = bg - e
	if uint32(bg) < uint32(bX) {
		goto aU
	}
	bY = bX
aV:
	if uint32(e) < uint32(bg) {
		goto aW
	}
	bZ = 0
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = 2
	bi = bh + s<<(uint(b0)%32)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	b1 = 1
	K = 0
	U = bi + 4
	V = b1
	W = bZ
	X = bh
	L = fu
h:
	as = K
	bj = d + 16 + K<<2
	N = U
	b2 = V
	Y = W
	O = X
aY:
	if b2 == 2 {
		b4 = O
		goto Y
	}
	b3 = 1
	if O == 0 {
		goto Z
	}
	if O == bi {
		goto Z
	}
	y = N
	z = b3
	A = Y
	B = O + 4
	bk = O
aa:
	if f != as {
		goto aZ
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Z = b + 4
	at = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if at == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b6
	if b6 != 0 {
		goto x
	}
	Fn2144(m, at)
	a = m.M
x:
	au = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if au == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if b8 != 0 {
		goto y
	}
	Fn2144(m, au)
	a = m.M
y:
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if fw == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aw == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ca
	if ca != 0 {
		goto z
	}
	Fn2144(m, aw)
	a = m.M
z:
	if av == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cc
	if cc != 0 {
		goto i
	}
	Fn2144(m, av)
	a = m.M
i:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
aD:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ft == 1 {
		goto aR
	}
	R = e
	goto W
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fk | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fk | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fj | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bY = 0
	goto aV
aW:
	bZ = bY
	goto aX
ab:
	Fn2144(m, cG)
	a = m.M
	K = aa
	U = y
	V = z
	W = A
	X = B
	L = cH
	goto h
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cj
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ck
	if aC == 0 {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cB
	if cB != 0 {
		goto A
	}
	Fn2144(m, aC)
	a = m.M
A:
	cC = 2
	if aB == 0 {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cC
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cC
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cE
	cF = 2
	if cE != 0 {
		K = aa
		U = y
		V = z
		W = A
		X = B
		L = cF
		goto h
	}
	cG = aB
	cH = cF
	goto ab
aZ:
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
a2:
	Fn8896(m, b+56, b+4, as)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fx != 1 {
		goto a3
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
a4:
	y = N
	z = b3
	A = Y + -1
	B = 0
	bk = bi
	goto aa
Y:
	if N == bh+e<<(uint(b0)%32) {
		goto a0
	}
	y = N + 4
	z = 2
	A = Y
	B = b4
	bk = N
	goto aa
Z:
	if Y != 0 {
		goto a4
	}
	b4 = 0
	goto Y
a3:
	ci = 1
	aa = as + ci
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fy != ci {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = fA
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = fz
	fB = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	cl = fB + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if fC != 1 {
		cm = cl
		goto a6
	}
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if fD == 3 {
		goto ac
	}
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch fE {
	default:
	case 2:
		goto a7
	case 3:
		goto ac
	}
	fF = 0
	fG = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(fG)
	ax = Fn12722(m, 112)
	a = m.M
	if ax == fF {
		goto a8
	}
	fH = 32
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	fI = 0
	fJ = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(fJ)
	*(*int32)(unsafe.Add(a, _consts[26])) = ax
ac:
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	cm = fK + 8
a6:
	if fv&b1 != 0 {
		goto aP
	}
	if L&255 == 1 {
		goto ad
	}
	fL = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fL != bl {
		bp = bl
		goto ae
	}
	ay = 1
	fM = m.G0
	C = fM - 16
	m.G0 = C
	bm = ay + bl
	if uint32(ay) <= uint32(bm) {
		goto a9
	}
	cn = 0
	Fn8633(m, cn, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	goto a1
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto bb
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz == 0 {
		cG = g
		cH = L
		goto ab
	}
bb:
	as = aa
	bj = bj + 4
	N = y
	b2 = z
	Y = A
	O = B
	goto aY
a7:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	fV = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fV)
	Fn8996(m, b+40, cm, b+56, i, l3)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto af
	}
	Fn2144(m, g)
	a = m.M
af:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fW == -1 {
		goto ba
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iy
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	az = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cj
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ck
	if aA == ct {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cv
	if cv != 0 {
		goto B
	}
	Fn2144(m, aA)
	a = m.M
B:
	if az == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp + 1
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = 44
	*(*uint8)(unsafe.Add(a, uint32(fT+bp))) = uint8(fU)
	goto ad
bc:
	fS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = fS
	goto ae
a9:
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = 8
	cq = co << 1
	if uint32(bm) < uint32(cq) {
		goto bd
	}
	bn = bm
be:
	if uint32(bn) < uint32(cp) {
		goto bf
	}
	bo = bn
bg:
	Fn8635(m, C+4, co, fN, bo, ay, ay)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fO != 1 {
		goto bh
	}
	fP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, fP, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bn = cq
	goto be
bf:
	bo = cp
	goto bg
bh:
	fR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fR
	m.G0 = C + 16
	goto bc
bi:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 56
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if cP == 2 {
		goto C
	}
	if cP != 0 {
		goto bj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f7 == 0 {
		goto C
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = f8
bk:
	Fn12725(m, cW)
	a = m.M
C:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ab == 0 {
		goto j
	}
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[24]))
	if gc < gd {
		goto bl
	}
	Fn8601(m, ab)
	a = m.M
j:
	ge = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ge < 1 {
		goto bm
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, gf)
	a = m.M
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ac == 0 {
		goto k
	}
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[24]))
	if gg < gh {
		goto bn
	}
	Fn8601(m, ac)
	a = m.M
bo:
	goto a
w:
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if f1 != -1 {
		goto bp
	}
	cM = cJ
	fo = fm
bq:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if aE == 0 {
		goto D
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f3 < f4 {
		goto br
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cL {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL + 1
	goto w
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f5
	iz = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = iz
	u = Fn12722(m, 32)
	a = m.M
	if u == 0 {
		goto bs
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f6
	iA = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = iA
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fo
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cO)
	m.G0 = t + 32
	goto bi
bt:
	Fn8633(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	D = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if D != 0 {
		goto bu
	}
	fn = 1
bv:
	cM = D
	fo = base.I64_extend_i32_u(D)<<32 | fn
	goto bq
bu:
	f2 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bq = Fn12722(m, D)
	a = m.M
	if bq == 0 {
		goto bt
	}
	if D == 0 {
		goto bw
	}
	base.MemoryCopy(m, bq, f2, D)
bw:
	fn = base.I64_extend_i32_u(bq)
	goto bv
br:
	cN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cN + 1
	goto D
bs:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cR == 0 {
		goto bx
	}
	br = cQ
	cS = cR
by:
	aF = *(*int32)(unsafe.Add(a, uint32(br)))
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[24]))
	if f9 < ga {
		goto bz
	}
	Fn8601(m, aF)
	a = m.M
E:
	cV = cS + -1
	if cV != 0 {
		br = br + 4
		cS = cV
		goto by
	}
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gb == 0 {
		goto C
	}
	cW = cQ
	goto bk
bz:
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cU
	if cU != 0 {
		goto E
	}
	Fn2144(m, aF)
	a = m.M
	goto E
bl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
	goto j
k:
	goto bo
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	if c0 != 0 {
		goto k
	}
	Fn2144(m, ac)
	a = m.M
	goto k
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		goto ag
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e0
	if e0 != 0 {
		goto ag
	}
	Fn2144(m, d)
	a = m.M
ag:
	am = b + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a7 == 0 {
		goto F
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto F
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto F
	}
	Fn2144(m, a7)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if a8 == 0 {
		goto G
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto G
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto G
	}
	Fn2144(m, a8)
	a = m.M
G:
	is = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if is == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ba == 0 {
		goto H
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e5 {
		goto H
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e6
	if e6 != 0 {
		goto H
	}
	Fn2144(m, ba)
	a = m.M
H:
	if a9 == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto l
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto l
	}
	Fn2144(m, a9)
	a = m.M
l:
	goto b
ah:
	Fn2144(m, eY)
	a = m.M
	goto c
ai:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i2
	eW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eW {
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eX
	if eX != 0 {
		goto c
	}
	eY = a6
	goto ah
v:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto aj
	}
	Fn2144(m, d)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	al = b + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a2 == 0 {
		goto I
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eO {
		goto I
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eP
	if eP != 0 {
		goto I
	}
	Fn2144(m, a2)
	a = m.M
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if a3 == 0 {
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eR
	if eR != 0 {
		goto J
	}
	Fn2144(m, a3)
	a = m.M
J:
	ir = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if ir == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if a5 == 0 {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	if eT != 0 {
		goto K
	}
	Fn2144(m, a5)
	a = m.M
K:
	if a4 == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		goto m
	}
	Fn2144(m, a4)
	a = m.M
m:
	goto b
aK:
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iq
	iY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iY
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eG
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eF
	if a1 == eH {
		goto L
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eI {
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eJ
	if eJ != 0 {
		goto L
	}
	Fn2144(m, a1)
	a = m.M
L:
	if a0 == 0 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto c
	}
	eY = a0
	goto ah
bA:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8571(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aG = 0
	bs = d + 16
	bt = gj
	c1 = R << 2
	ad = gk
bD:
	if f != aG {
		goto bE
	}
	aN = f
bF:
	if uint32(R) <= uint32(f) {
		x = aN
		goto u
	}
	w = Fn12723(m, 41)
	a = m.M
	if w == 0 {
		goto bC
	}
	gO = 0
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(w)+40)) = uint8(gP)
	iG = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(w))) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if gQ != 0 {
		goto bG
	}
	l = b + 56
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if dx == 2 {
		goto M
	}
	if dx != 0 {
		goto bH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gR == 0 {
		goto M
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dE = gS
bI:
	Fn12725(m, dE)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ae == 0 {
		goto n
	}
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[24]))
	if gW < gX {
		goto bJ
	}
	Fn8601(m, ae)
	a = m.M
n:
	gY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if gY < 1 {
		goto bK
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn12725(m, gZ)
	a = m.M
bK:
	af = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if af == 0 {
		goto o
	}
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if g0 < g1 {
		goto bL
	}
	Fn8601(m, af)
	a = m.M
bM:
	x = aN
	goto u
bN:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c2 + 1
bO:
	Fn8896(m, b+56, b+4, aG)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gm == 0 {
		goto bP
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gn != 1 {
		goto bQ
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gq
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gp
	gr = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c7 = gr + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gs != 1 {
		c8 = c7
		goto bR
	}
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if gt == 3 {
		goto al
	}
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch gu {
	default:
	case 2:
		goto bS
	case 3:
		goto al
	}
	gv = 0
	gw = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(gw)
	aH = Fn12722(m, 112)
	a = m.M
	if aH == gv {
		goto bT
	}
	gx = 32
	*(*uint8)(unsafe.Add(a, uint32(aH)+8)) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4294967297
	gy = 0
	gz = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(gz)
	*(*int32)(unsafe.Add(a, _consts[26])) = aH
al:
	gA = *(*int32)(unsafe.Add(a, _consts[26]))
	c8 = gA + 8
bR:
	if gl&1 != 0 {
		goto bU
	}
	if ad&255 == 1 {
		goto am
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gB != bu {
		by = bu
		goto an
	}
	aI = 1
	gC = m.G0
	E = gC - 16
	m.G0 = E
	bv = aI + bu
	if uint32(aI) <= uint32(bv) {
		goto bV
	}
	c9 = 0
	Fn8633(m, c9, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	goto bN
d:
	du = 4
	dv = aG + 1
	dw = c1 + -4
	if dw != 0 {
		aG = dv
		bs = bs + du
		bt = bt + du
		c1 = dw
		ad = S
		goto bD
	}
	aN = dv
	goto bF
ao:
	Fn2144(m, ds)
	a = m.M
	S = dt
	goto d
bW:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c5
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aM == 0 {
		goto N
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto N
	}
	Fn2144(m, aM)
	a = m.M
N:
	do = 2
	if aL == 0 {
		S = do
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		S = do
		goto d
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dq
	dr = 2
	if dq != 0 {
		S = dr
		goto d
	}
	ds = aL
	dt = dr
	goto ao
bQ:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		S = ad
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl == 0 {
		ds = h
		dt = ad
		goto ao
	}
	S = ad
	goto d
bS:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gL = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(gL)
	Fn8996(m, b+40, c8, b+56, k, l3)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto ap
	}
	Fn2144(m, h)
	a = m.M
ap:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gM == -1 {
		goto bW
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gN
	iF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iF
	df = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c5
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aK == df {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dh
	if dh != 0 {
		goto O
	}
	Fn2144(m, aK)
	a = m.M
O:
	if aJ == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < di {
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj
	if dj != 0 {
		goto a
	}
	Fn2144(m, aJ)
	a = m.M
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = by + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gK = 44
	*(*uint8)(unsafe.Add(a, uint32(gJ+by))) = uint8(gK)
	goto am
bX:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	by = gI
	goto an
bV:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	db = 8
	dc = da << 1
	if uint32(bv) < uint32(dc) {
		goto bY
	}
	bw = bv
bZ:
	if uint32(bw) < uint32(db) {
		goto b0
	}
	bx = bw
b1:
	Fn8635(m, E+4, da, gD, bx, aI, aI)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gE != 1 {
		goto b2
	}
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, gF, gG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	bw = dc
	goto bZ
b0:
	bx = db
	goto b1
b2:
	gH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = gH
	m.G0 = E + 16
	goto bX
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bA != g2 {
		goto aq
	}
	aP = l3 + 144
	g3 = m.G0
	F = g3 - 16
	m.G0 = F
	bB = 4
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dK = dJ << 1
	if uint32(bB) < uint32(dK) {
		goto b3
	}
	bC = bB
b4:
	Fn8635(m, F+bB, dJ, g4, bC, 4, 36)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if g5 != 1 {
		goto b5
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, g6, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dz == 0 {
		goto b6
	}
	bz = dy
	dA = dz
b7:
	aO = *(*int32)(unsafe.Add(a, uint32(bz)))
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[24]))
	if gT < gU {
		goto b8
	}
	Fn8601(m, aO)
	a = m.M
P:
	dD = dA + -1
	if dD != 0 {
		bz = bz + 4
		dA = dD
		goto b7
	}
b6:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gV == 0 {
		goto M
	}
	dE = dy
	goto bI
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dC
	if dC != 0 {
		goto P
	}
	Fn2144(m, aO)
	a = m.M
	goto P
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto n
	}
	Fn2144(m, ae)
	a = m.M
	goto n
o:
	goto bM
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dI
	if dI != 0 {
		goto o
	}
	Fn2144(m, af)
	a = m.M
	goto o
aq:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bA + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ag = g9 + bA*36
	iL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ag))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = iO
	ha = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = ha
	x = aN
	goto u
b3:
	bC = dK
	goto b4
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = g8
	m.G0 = F + 16
	goto aq
ar:
	Fn8896(m, b+56, b+4, R)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hx != 0 {
		a6 = n
		goto ai
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hy&1 != 0 {
		goto b9
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 == 0 {
		eg = n
		goto as
	}
f:
	if f-x == 1 {
		goto v
	}
	eh = 1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bM = x<<2 + d + 20
	ak = hY
	bN = R + eh
	ei = x ^ -1 + f
ca:
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ej + 1
cb:
	Fn8896(m, b+56, b+4, bN)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h0 == 1 {
		a6 = r
		goto ai
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h1 != 1 {
		goto cc
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = h3
	el = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	em = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if h4 != 1 {
		en = em
		goto cd
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if h5 == 3 {
		goto at
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch h6 {
	default:
	case 2:
		goto ce
	case 3:
		goto at
	}
	h7 = 0
	h8 = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(h8)
	aW = Fn12722(m, 112)
	a = m.M
	if aW == h7 {
		goto cf
	}
	h9 = 32
	*(*uint8)(unsafe.Add(a, uint32(aW)+8)) = uint8(h9)
	*(*int64)(unsafe.Add(a, uint32(aW))) = 4294967297
	ia = 0
	ib = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(ib)
	*(*int32)(unsafe.Add(a, _consts[26])) = aW
at:
	ic = *(*int32)(unsafe.Add(a, _consts[26]))
	en = ic + 8
cd:
	if hZ&eh != 0 {
		goto bA
	}
	if ak&255 == 1 {
		goto au
	}
	id = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if id != bO {
		bS = bO
		goto av
	}
	aX = 1
	ie = m.G0
	J = ie - 16
	m.G0 = J
	bP = aX + bO
	if uint32(aX) <= uint32(bP) {
		goto cg
	}
	eo = 0
	Fn8633(m, eo, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	o = b + 56
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if dO == 2 {
		goto Q
	}
	if dO != 0 {
		goto ch
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hm == 0 {
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dV = hn
ci:
	Fn12725(m, dV)
	a = m.M
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ai == 0 {
		goto p
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[24]))
	if hr < hs {
		goto cj
	}
	Fn8601(m, ai)
	a = m.M
p:
	ht = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ht < 1 {
		goto ck
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Fn12725(m, hu)
	a = m.M
ck:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aj == 0 {
		goto q
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	if hv < hw {
		goto cl
	}
	Fn8601(m, aj)
	a = m.M
cm:
	goto ar
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bD + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ah = hk + bD*36
	iU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ah))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = iX
	hl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = hl
	goto ar
aM:
	bF = dN
	goto aN
aO:
	hj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = hj
	m.G0 = H + 16
	goto X
ch:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dQ == 0 {
		goto cn
	}
	bG = dP
	dR = dQ
co:
	aR = *(*int32)(unsafe.Add(a, uint32(bG)))
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[24]))
	if ho < hp {
		goto cp
	}
	Fn8601(m, aR)
	a = m.M
R:
	dU = dR + -1
	if dU != 0 {
		bG = bG + 4
		dR = dU
		goto co
	}
cn:
	hq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hq == 0 {
		goto Q
	}
	dV = dP
	goto ci
cp:
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		goto R
	}
	Fn2144(m, aR)
	a = m.M
	goto R
cj:
	dW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dW {
		goto p
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dX
	if dX != 0 {
		goto p
	}
	Fn2144(m, ai)
	a = m.M
	goto p
q:
	goto cm
cl:
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto q
	}
	Fn2144(m, aj)
	a = m.M
	goto q
as:
	Fn2144(m, eg)
	a = m.M
	goto f
b9:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = hA
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	d4 = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if hB != 1 {
		d5 = d4
		goto cq
	}
	hC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if hC == 3 {
		goto aw
	}
	hD = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	switch hD {
	default:
	case 2:
		goto cr
	case 3:
		goto aw
	}
	hE = 0
	hF = 2
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(hF)
	aS = Fn12722(m, 112)
	a = m.M
	if aS == hE {
		goto cs
	}
	hG = 32
	*(*uint8)(unsafe.Add(a, uint32(aS)+8)) = uint8(hG)
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4294967297
	hH = 0
	hI = 3
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(hI)
	*(*int32)(unsafe.Add(a, _consts[26])) = aS
aw:
	hJ = *(*int32)(unsafe.Add(a, _consts[26]))
	d5 = hJ + 8
cq:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if hK == 1 {
		goto bB
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if hL == 1 {
		goto ax
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hM != bH {
		bL = bH
		goto ay
	}
	aT = 1
	hN = m.G0
	I = hN - 16
	m.G0 = I
	bI = aT + bH
	if uint32(aT) <= uint32(bI) {
		goto ct
	}
	d6 = 0
	Fn8633(m, d6, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hW = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(hW)
	Fn8996(m, b+40, d5, b+56, p, l3)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	if eb != 0 {
		goto az
	}
	Fn2144(m, n)
	a = m.M
az:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hX != -1 {
		eF = d3
		eG = d2
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = d2
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = d3
	if aV == 0 {
		goto S
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ec {
		goto S
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed
	if ed != 0 {
		goto S
	}
	Fn2144(m, aV)
	a = m.M
S:
	if aU == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ee {
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ef
	if ef != 0 {
		goto f
	}
	eg = aU
	goto as
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bL + 1
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hV = 44
	*(*uint8)(unsafe.Add(a, uint32(hU+bL))) = uint8(hV)
	goto ax
cu:
	hT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = hT
	goto ay
ct:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	hO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d8 = 8
	d9 = d7 << 1
	if uint32(bI) < uint32(d9) {
		goto cv
	}
	bJ = bI
cw:
	if uint32(bJ) < uint32(d8) {
		goto cx
	}
	bK = bJ
cy:
	Fn8635(m, I+4, d7, hO, bK, aT, aT)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hP != 1 {
		goto cz
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, hQ, hR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	bJ = d9
	goto cw
cx:
	bK = d8
	goto cy
cz:
	hS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hS
	m.G0 = I + 16
	goto cu
e:
	eE = ei + -1
	if eE != 0 {
		bM = bM + 4
		ak = T
		bN = bN + 1
		ei = eE
		goto ca
	}
	goto v
aA:
	Fn2144(m, eC)
	a = m.M
	T = eD
	goto e
cA:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ek
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = el
	if aZ == 0 {
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ew {
		goto T
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ex
	if ex != 0 {
		goto T
	}
	Fn2144(m, aZ)
	a = m.M
T:
	ey = 2
	if aY == 0 {
		T = ey
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		T = ey
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	eB = 2
	if eA != 0 {
		T = eB
		goto e
	}
	eC = aY
	eD = eB
	goto aA
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		T = ak
		goto e
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev == 0 {
		eC = r
		eD = ak
		goto aA
	}
	T = ak
	goto e
ce:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	io = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(io)
	Fn8996(m, b+40, en, b+56, q, l3)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto aB
	}
	Fn2144(m, r)
	a = m.M
aB:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ip == -1 {
		goto cA
	}
	eF = el
	eG = ek
	goto ak
av:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bS + 1
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	in = 44
	*(*uint8)(unsafe.Add(a, uint32(im+bS))) = uint8(in)
	goto au
cB:
	il = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = il
	goto av
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eq = 8
	er = ep << 1
	if uint32(bP) < uint32(er) {
		goto cC
	}
	bQ = bP
cD:
	if uint32(bQ) < uint32(eq) {
		goto cE
	}
	bR = bQ
cF:
	Fn8635(m, J+4, ep, ig, bR, aX, aX)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ih != 1 {
		goto cG
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, ii, ij)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	bQ = er
	goto cD
cE:
	bR = eq
	goto cF
cG:
	ik = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ik
	m.G0 = J + 16
	goto cB
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eL, eM, b, eN, eO, bx, eP, eQ, y, by, bz, eR, eS, eT, eU, bA int32
	var eV, eW, eX, bB, eY, eZ, z, bC, bD, e0, e1, e2, e3, bE, e4, n int32
	var X, e5, bF, e6, g, bG, ak, e7, al, e8, e9, fa, fb, am, fc, fd int32
	var bH, bI, bJ, fe, bK, a0, ff, o, fg, bL, fh, h, bM, an, fi, ao int32
	var fj, fk, fl, fm, ap, fn, fo, bN, bO, bP, fp, fq, bQ, fr, bR, fs int32
	var ft, fu, bS, fv, fw, A, bT, bU, fx, fy, fz, fA, bV, fB, p, fC int32
	var fD, bW, fE, i, bX, aq, fF, ar, fG, fH, fI, fJ, as, fK, fL, bY int32
	var bZ, b0, fM, fN, a1, fO, fP, fQ, b1, fR, fS, B, b2, b3, fT, fU int32
	var fV, fW, b4, fX, t, fY, fZ, f0, f1, b5, f2, f3, C, b6, b7, f4 int32
	var f5, f6, f7, b8, Y, a2, f8, D, a3, f9, ga, gb, b9, ca, N, gc int32
	var cb, cc, gd, cd, ge, ce, cf, gf, cg, ch, ci, gg, Z, cj, ck, cl int32
	var at, au, av, c, O, gh, cm, aw, cn, co, cp, gi, gj, cq, ax, gk int32
	var gl, gm, gn, P, cr, cs, gp, gq, gr, gs, ay, ct, gt, cu, l, gu int32
	var Q, az, cv, aA, cw, gv, gw, cx, R, cy, aB, cz, cA, gx, cB, a4 int32
	var gy, a5, cC, cD, cE, gz, E, cF, aC, gA, gB, cG, cH, aa, gC, gD int32
	var cI, cJ, a6, cK, ab, gE, gF, cL, cM, cN, gG, gH, aD, a7, cO, a8 int32
	var cP, a9, ba, cQ, bb, cR, cS, bc, cT, aE, gI, gJ, cU, cV, cW, cX int32
	var gK, cY, cZ, ac, c0, bd, gL, be, c1, u, bf, gM, c2, c3, aF, aG int32
	var aH, aI, aJ, s, c4, gN, bg, gO, gP, e, c5, f, c6, gQ, gR, c7 int32
	var c8, aK, c9, da, db, dc, gS, bh, aL, gT, gU, gV, gW, gX, dd, de int32
	var bi, df, dg, gY, dh, gZ, bj, di, ad, dj, dk, dl, S, dm, dn, g0 int32
	var g1, g2, g3, bk, bl, do, dp, bm, dq, dr, g4, ds, dt, bn, du, g5 int32
	var dv, d, g6, g7, g8, g9, ha, hb, hc, dw, T, dx, aM, dy, hd, he int32
	var hf, dz, hg, hh, F, dA, dB, hi, hj, hk, hl, dC, q, hm, dD, hn int32
	var j, dE, aN, ho, aO, hp, hq, hr, hs, aP, ht, hu, dF, dG, dH, hv int32
	var dI, hw, hx, hy, dJ, hz, hA, G, dK, dL, hB, hC, hD, hE, dM, r int32
	var hF, dN, hG, k, dO, aQ, hH, aR, hI, hJ, hK, hL, aS, hM, hN, dP int32
	var dQ, dR, hO, bo, hP, hQ, hR, hS, dS, hT, hU, H, dT, dU, hV, hW int32
	var hX, hY, dV, hZ, h0, h1, h2, h3, h4, dW, h5, h6, I, dX, dY, h7 int32
	var h8, h9, ia, dZ, ae, bp, ib, J, bq, ic, id, ie, d0, d1, U, ig int32
	var d2, d3, ih, d4, ii, d5, d6, ij, d7, d8, d9, ik, af, ea, eb, ec int32
	var aT, aU, aV, v, ag, il, br, aW, im, in, io, V, aX, ed, W, ip int32
	var iq, ir, ee, is, it, K, ef, eg, iu, iv, iw, ix, eh, iy, L, iz int32
	var ei, ej, ah, iA, iB, ek, el, ai, iC, iD, em, en, bs, eo, iE, ep int32
	var iF, iG, iH, eq, er, bt, es, iI, iJ, iK, w, iL, et, eu, ev, ew int32
	var iM, ex, iN, iO, x, iP, iQ, aY, iR, ey, ez, eA, eB, eC, eD, bu int32
	var eE, eF, eG, aj, eH, bv, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, bw, jR, eI, eJ, aZ int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH, eK, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eL, eV, fs, fO, fZ, gf, hd, hw, hQ, h2, ij, ip
	eL = 0
	eM = m.G0
	b = eM - 624
	m.G0 = b
	iU = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = iU
	eN = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if eN == 2 {
		bA = 20510788
		goto af
	}
	eO = 20510784
	bx = b + 576
	eP = 0
	eQ = m.G0
	y = eQ - 32
	m.G0 = y
	by = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eP
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = by
	eR = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eR
	iV = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = iV
	eS = *(*int32)(unsafe.Add(a, _consts[34]))
	if eS != 2 {
		goto ag
	}
	Fn4273(m, bz)
	a = m.M
	eT = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = by
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if eU == eT {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = y + 32
	bA = 20510788
af:
	eV = 0
	iW = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = iW
	eW = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if eW == 2 {
		bE = 20510932
		goto ah
	}
	eX = 20510928
	bB = b + 576
	eY = 0
	eZ = m.G0
	z = eZ - 32
	m.G0 = z
	bC = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eY
	bD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bC
	e0 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = e0
	iX = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = iX
	e1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if e1 != 2 {
		goto ai
	}
	Fn4273(m, bD)
	a = m.M
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bC
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if e3 == e2 {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = z + 32
	bE = 20510932
ah:
	e4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	n = b + 576
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bF = 0
	e6 = m.G0
	g = e6 - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bF
	bG = Fn1799(m, X, e5, g+44)
	a = m.M
	if bG < bF {
		goto aj
	}
	if bG == 0 {
		goto ak
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, ak)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e7 == 0 {
		goto al
	}
	iY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = i1
	bH = 1
am:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto e
	}
	Fn2144(m, ak)
	a = m.M
e:
	m.G0 = g + 96
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if fe != 1 {
		goto an
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i9
ao:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 624
	return
ag:
	Fn8670(m, eO, y+8)
	a = m.M
	goto B
ai:
	Fn8670(m, eX, z+8)
	a = m.M
	goto C
ap:
	Fn8570(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(fd)
	bH = 0
	goto am
ak:
	fc = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fc)
	goto e
aj:
	al = Fn4125(m)
	a = m.M
	if al == 0 {
		goto aq
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e9 = *(*int32)(unsafe.Add(a, _consts[38]))
	if e9 == 2 {
		goto ar
	}
	Fn8564(m, g+95)
	a = m.M
ar:
	fa = *(*int32)(unsafe.Add(a, _consts[39]))
	if e8 == fa {
		goto ap
	}
	Fn8565(m, g+56, al)
	a = m.M
as:
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fb)
	am = g + 56
	i2 = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = i5
	goto e
aq:
	Fn8566(m, g+56)
	a = m.M
	goto as
an:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+577)))
	if bK != 2 {
		a0 = bK
		goto at
	}
	if l2 != 0 {
		goto au
	}
	a0 = 2
at:
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(a0)
	bQ = a0
av:
	Fn9486(m, b+144, l1, l2, 2)
	a = m.M
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if fr != 1 {
		goto aw
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
au:
	o = b + 104
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = 0
	fh = m.G0
	h = fh - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bL
	bM = Fn1799(m, fg, e4, h+44)
	a = m.M
	if bM < bL {
		goto ax
	}
	if bM == 0 {
		goto ay
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, an)
	a = m.M
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fi == 0 {
		goto az
	}
	ja = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = jd
	bN = 1
aA:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bP
	if bP != 0 {
		goto f
	}
	Fn2144(m, an)
	a = m.M
f:
	m.G0 = h + 96
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if fp != 0 {
		goto ao
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	bQ = fq
	goto av
aB:
	Fn8570(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fo)
	bN = 0
	goto aA
ay:
	fn = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(fn)
	goto f
ax:
	ao = Fn4125(m)
	a = m.M
	if ao == 0 {
		goto aC
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	if fk == 2 {
		goto aD
	}
	Fn8564(m, h+95)
	a = m.M
aD:
	fl = *(*int32)(unsafe.Add(a, _consts[39]))
	if fj == fl {
		goto aB
	}
	Fn8565(m, h+56, ao)
	a = m.M
aE:
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fm)
	ap = h + 56
	je = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = jh
	goto f
aC:
	Fn8566(m, h+56)
	a = m.M
	goto aE
aw:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	fs = 0
	jm = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = jm
	ft = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if ft == 2 {
		bV = 20510804
		goto aF
	}
	fu = 20510800
	bS = b + 576
	fv = 0
	fw = m.G0
	A = fw - 32
	m.G0 = A
	bT = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fv
	bU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bT
	fx = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fx
	jn = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = jn
	fy = *(*int32)(unsafe.Add(a, _consts[41]))
	if fy != 2 {
		goto aG
	}
	Fn4273(m, bU)
	a = m.M
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bT
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fA == fz {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = A + 32
	bV = 20510804
aF:
	if l2 != 0 {
		goto aH
	}
	fB = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+184)) = uint16(fB)
	a1 = 2
aI:
	fO = 0
	jw = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = jw
	fP = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 623
	if fP == 2 {
		b4 = 20510820
		goto aJ
	}
	fQ = 20510816
	b1 = b + 8
	fR = 0
	fS = m.G0
	B = fS - 32
	m.G0 = B
	b2 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fR
	b3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = b3
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b2
	fT = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = fT
	jx = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = jx
	fU = *(*int32)(unsafe.Add(a, _consts[43]))
	if fU != 2 {
		goto aK
	}
	Fn4273(m, b3)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = b2
	fW = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fW == fV {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = B + 32
	b4 = 20510820
aJ:
	Fn9425(m, b+576, X, b4)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if fX != 1 {
		goto aL
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aG:
	Fn8670(m, fu, A+8)
	a = m.M
	goto D
g:
	if u == 0 {
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = eG + -1
	if eG != 1 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn8868(m, aj+8)
	a = m.M
	if aj == -1 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = eH + -1
	if eH != 1 {
		goto h
	}
	Fn12725(m, aj)
	a = m.M
h:
	bv = b + 424
	Fn8870(m, b+472)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	if iS == 0 {
		goto aM
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	Fn12725(m, iT)
	a = m.M
aM:
	Fn8871(m, bv)
	a = m.M
	goto a
F:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto G
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto G
	}
	Fn2144(m, f)
	a = m.M
G:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto H
	}
	Fn2144(m, e)
	a = m.M
H:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eE {
		goto g
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eF
	if eF != 0 {
		goto g
	}
	Fn2144(m, bu)
	a = m.M
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ld = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lg
	goto F
c:
	iQ = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	iR = *(*int32)(unsafe.Add(a, _consts[24]))
	if iQ < iR {
		goto aN
	}
	Fn8601(m, aY)
	a = m.M
aO:
	goto F
aP:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aH:
	p = b + 184
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	fD = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = 0
	fE = m.G0
	i = fE - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bW
	bX = Fn1799(m, fC, fD, i+44)
	a = m.M
	if bX < bW {
		goto aQ
	}
	if bX == 0 {
		goto aR
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, aq)
	a = m.M
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fF == 0 {
		goto aS
	}
	jo = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jr
	bY = 1
aT:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto j
	}
	Fn2144(m, aq)
	a = m.M
j:
	m.G0 = i + 96
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if fM != 0 {
		goto aP
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	a1 = fN
	goto aI
aU:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(fL)
	bY = 0
	goto aT
aR:
	fK = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fK)
	goto j
aQ:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto aV
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fH = *(*int32)(unsafe.Add(a, _consts[38]))
	if fH == 2 {
		goto aW
	}
	Fn8564(m, i+95)
	a = m.M
aW:
	fI = *(*int32)(unsafe.Add(a, _consts[39]))
	if fG == fI {
		goto aU
	}
	Fn8565(m, i+56, ar)
	a = m.M
aX:
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fJ)
	as = i + 56
	js = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jv
	goto j
aV:
	Fn8566(m, i+56)
	a = m.M
	goto aX
aK:
	Fn8670(m, fQ, B+8)
	a = m.M
	goto E
aL:
	t = *(*int32)(unsafe.Add(a, uint32(b)+580))
	fY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Fn9503(m, b+424, fY)
	a = m.M
	fZ = 0
	jC = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = jC
	f0 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if f0 == 2 {
		b8 = 20510836
		goto aY
	}
	f1 = 20510832
	b5 = b + 576
	f2 = 0
	f3 = m.G0
	C = f3 - 32
	m.G0 = C
	b6 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = f2
	b7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = b6
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = f4
	jD = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = jD
	f5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if f5 != 2 {
		goto aZ
	}
	Fn4273(m, b7)
	a = m.M
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = b6
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if f7 == f6 {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = C + 32
	b8 = 20510836
aY:
	Y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	a2 = b + 576
	f8 = m.G0
	D = f8 - 16
	m.G0 = D
	a3 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a3 == 20193232 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a3+84)))
	if f9&536870912 != 0 {
		goto s
	}
	ga = Fn2627(m, a3, 20193232)
	a = m.M
	if ga != 0 {
		goto s
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	av = -1
J:
	m.G0 = D + 16
	if av < 0 {
		goto a0
	}
	if av == 0 {
		goto a1
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if bR == 0 {
		goto a2
	}
	O = l0 + 8
	gh = m.G0
	cm = gh - 16
	m.G0 = cm
	aw = Fn12722(m, 8)
	a = m.M
	if aw == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 19607640
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 54
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+28)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cn)
	m.G0 = cm + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp == 0 {
		goto K
	}
b:
	cD = b + 472
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if cE == 0 {
		goto a4
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	E = gz + 12
	cF = cE
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gA = 0
	gB = *(*int32)(unsafe.Add(a, _consts[24]))
	if gA < gB {
		goto a6
	}
	Fn8601(m, aC)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(E+-12)))
	if aa == 0 {
		goto k
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[24]))
	if gC < gD {
		goto a7
	}
	Fn8601(m, aa)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a6 == 0 {
		goto L
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cK + -1
	if cK != 1 {
		goto L
	}
	Fn8865(m, E)
	a = m.M
L:
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ab == 0 {
		goto l
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[24]))
	if gE < gF {
		goto a8
	}
	Fn8601(m, ab)
	a = m.M
l:
	cN = cF + -1
	if cN != 0 {
		E = E + 36
		cF = cN
		goto a5
	}
a4:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if gG != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(b)+476))
		Fn12726(m, gH)
		a = m.M
	}
	aD = b + 424
	a7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if a7 == 0 {
		goto M
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cO == 0 {
		goto a9
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jQ = *(*int64)(unsafe.Add(a, uint32(a8)))
	cP = cO
	a9 = a8
	ba = a8 + 8
	bw = (jQ ^ -1) & -9187201950435737472
ba:
	if bw != 0 {
		bc = a9
		cT = ba
		aZ = bw
		goto bb
	}
	cQ = a9
	bb = ba
bc:
	cR = bb + 8
	cS = cQ + -128
	jR = *(*int64)(unsafe.Add(a, uint32(bb)))
	eI = -9187201950435737472
	eJ = jR & eI
	if eJ == eI {
		cQ = cS
		bb = cR
		goto bc
	}
	bc = cS
	cT = cR
	aZ = eJ ^ -9187201950435737472
bb:
	aE = *(*int32)(unsafe.Add(a, uint32(bc-base.I32_wrap_i64(base.I64_ctz(aZ))<<1&240+-16)))
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if gI < gJ {
		goto bd
	}
	Fn8601(m, aE)
	a = m.M
u:
	cW = cP + -1
	if cW != 0 {
		cP = cW
		a9 = bc
		ba = cT
		bw = (aZ + -1) & aZ
		goto ba
	}
a9:
	cX = a7 << 4
	if cX+a7 == -25 {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn12725(m, gK-cX+-16)
	a = m.M
M:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cZ
	if cZ != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
aZ:
	Fn8670(m, f1, C+8)
	a = m.M
	goto I
be:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	gM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bf != gM {
		goto N
	}
	if bR != 0 {
		goto bf
	}
	c2 = 2
bg:
	c3 = 4
	aF = b + 588
	aG = b + 236
	aH = b + 596
	aI = b + 344 | c3
	aJ = b + 224 | c3
	s = b + 232
	c4 = t
bh:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gN == -1 {
		goto bi
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bg
	gO = Fn1785(m, c4, b+12, b+564, b+576, bg)
	a = m.M
	if gO == 0 {
		goto bj
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+564))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bk:
	f = *(*int32)(unsafe.Add(a, uint32(b)+576))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c6 + 1
bl:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+87)))
	if gR&16 != 0 {
		goto bm
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < c7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = c7 + 1
bn:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c8 + 1
bo:
	aK = Fn12722(m, 8)
	a = m.M
	if aK != 0 {
		goto bp
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c0 {
		u = ac
		goto d
	}
	bd = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		be = bd
		goto br
	}
	Fn2144(m, c)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	be = gL
br:
	if 1073741823 < be {
		u = ac
		goto d
	}
	c1 = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		u = ac
		goto d
	}
	Fn2144(m, c)
	a = m.M
	u = ac
	goto d
K:
	Fn2144(m, c)
	a = m.M
	goto b
a2:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+87)))
	if gw&32 != 0 {
		goto bs
	}
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = cx + 1
bt:
	R = l0 + 8
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
bu:
	aB = Fn12722(m, 8)
	a = m.M
	if aB != 0 {
		goto bv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	u = cw
	goto d
a0:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[2]))
	cq = gj + 88
	ax = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = gi
	if ax == 0 {
		goto bw
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gl = *(*int32)(unsafe.Add(a, _consts[38]))
	if gl == 2 {
		goto bx
	}
	gm = 0
	gn = m.G0
	P = gn - 16
	m.G0 = P
	cr = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = gm
	cs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b + 623
	gp = *(*int32)(unsafe.Add(a, _consts[38]))
	if gp != 2 {
		goto by
	}
	Fn4273(m, cs)
	a = m.M
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cr
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if gr == gq {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = P + 16
bx:
	gs = *(*int32)(unsafe.Add(a, _consts[39]))
	if gk == gs {
		goto be
	}
	ay = b + 496
	ct = 0
	gt = m.G0
	cu = 48
	l = gt - cu
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(ct)
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(gu)
	Fn11411(m, l+36, l+47)
	a = m.M
	jE = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = jH
	m.G0 = l + cu
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aA = b + 496
	jI = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jL
	goto b
s:
	gb = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if gb != 20225472 {
		goto bA
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if b9 != -1 {
		ci = b9
		goto P
	}
bA:
	ca = Fn2165(m, Y)
	a = m.M
	if ca != -1 {
		ci = ca
		goto P
	}
	N = Fn4125(m)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cb = *(*int32)(unsafe.Add(a, _consts[10]))
	if gc == cb {
		goto bB
	}
	Fn4105(m, N)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	av = -1
	goto J
P:
	gg = Fn1781(m, X, Y, ci, D+12)
	a = m.M
	if gg != -3 {
		goto bC
	}
	at = 0
	au = -1
w:
	*(*int32)(unsafe.Add(a, uint32(a2))) = at
	av = au
	goto J
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if cc != 20193232 {
		goto bD
	}
	ce = 17036955
	cf = cb
bE:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	gf = Fn4103(m, cf, ce, D)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto v
	}
	Fn2144(m, N)
	a = m.M
	goto v
bD:
	gd = Fn2627(m, cc, 20193232)
	a = m.M
	if gd != 0 {
		goto bF
	}
	cd = 17036996
bG:
	ge = *(*int32)(unsafe.Add(a, _consts[10]))
	ce = cd
	cf = ge
	goto bE
bF:
	cd = 17036955
	goto bG
bC:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if Z == 0 {
		cj = 0
		at = cj
		au = cj
		goto w
	}
	ck = 1
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		at = Z
		au = ck
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
	at = Z
	au = ck
	goto w
a3:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Q = b + 496
	az = Fn12722(m, 8)
	a = m.M
	if az != 0 {
		goto bH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn11406(m, P+4)
	a = m.M
	goto O
bH:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(az))) = 19765396
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cv)
	goto bz
Q:
	if 1073741823 < a5 {
		goto b
	}
	cC = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto b
	}
	goto K
R:
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = gy
	goto Q
bs:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn9226(m, b+576, b+8, l2, l3)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if gx != 1 {
		goto bq
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cB {
		goto b
	}
	a4 = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		a5 = a4
		goto Q
	}
	Fn2144(m, c)
	a = m.M
	goto R
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto R
bv:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cz)
	goto bJ
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cH
	if cH != 0 {
		goto t
	}
	Fn2144(m, aC)
	a = m.M
	goto t
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cJ
	if cJ != 0 {
		goto k
	}
	Fn2144(m, aa)
	a = m.M
	goto k
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto l
	}
	Fn2144(m, ab)
	a = m.M
	goto l
bd:
	cU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cU {
		goto u
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV
	if cV != 0 {
		goto u
	}
	Fn2144(m, aE)
	a = m.M
	goto u
N:
	iO = m.G0
	x = iO - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19590536
	iP = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(iP)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	c2 = 0
	goto bg
m:
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto S
	}
	Fn2144(m, f)
	a = m.M
S:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto T
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto T
	}
	Fn2144(m, e)
	a = m.M
T:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if iM == iN {
		c4 = ex
		goto bh
	}
	goto N
bi:
	iK = m.G0
	w = iK - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 19590479
	iL = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(iL)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn11145(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ha
	j6 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j6
	hb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+87)))
	if hc&32 != 0 {
		goto bL
	}
	dw = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < dw {
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = dw + 1
bM:
	T = l0 + 8
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dx + 1
bN:
	aM = Fn12722(m, 8)
	a = m.M
	if aM != 0 {
		goto bO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < df {
		goto U
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dg
	if dg != 0 {
		goto U
	}
	Fn2144(m, bi)
	a = m.M
U:
	Fn9504(m, b+384, l1, l2, l3)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gY != 1 {
		goto bP
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
bm:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 0
	db = Fn3114(m, e, b+564)
	a = m.M
	if db != 0 {
		goto bK
	}
	dc = b + 584
	gS = m.G0
	bh = gS - 16
	m.G0 = bh
	aL = Fn4125(m)
	a = m.M
	if aL == 0 {
		goto bR
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gU = *(*int32)(unsafe.Add(a, _consts[38]))
	if gU == 2 {
		goto bS
	}
	Fn8564(m, bh+15)
	a = m.M
bS:
	gV = *(*int32)(unsafe.Add(a, _consts[39]))
	if gT == gV {
		goto bT
	}
	Fn8565(m, dc, aL)
	a = m.M
bU:
	m.G0 = bh + 16
	jS = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = jU
	gW = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gX
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
	goto i
bp:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aK))) = e
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(c9)
	goto i
bT:
	Fn8570(m, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8566(m, dc)
	a = m.M
	goto bU
bP:
	dh = b + 384 | 4
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+484))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+476))
	di = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if ad == di {
		bn = di
		goto V
	}
	dj = ad & 3
	dk = 0
	if uint32(ad) < 4 {
		do = dk
		dp = dk
		goto bV
	}
	dl = 0
	S = bj + 141
	dm = dl
	dn = dl
bW:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(S+-108))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(S+-72))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+-36))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bk = dm + g0 + g1 + g2 + g3
	bl = dn + 4
	if ad&-4 != bl {
		S = S + 144
		dm = bk
		dn = bl
		goto bW
	}
	if dj == 0 {
		bn = bk
		goto V
	}
	do = bk
	dp = bl
bV:
	bm = dp*36 + bj + 33
	dq = do
	dr = dj
bX:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ds = dq + g4
	dt = dr + -1
	if dt != 0 {
		bm = bm + 36
		dq = ds
		dr = dt
		goto bX
	}
	bn = ds
V:
	du = 112
	g5 = m.G0
	dv = g5 - 16
	m.G0 = dv
	d = Fn12722(m, du)
	a = m.M
	if d != 0 {
		goto bY
	}
	Fn8571(m, 8, du)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	g6 = 47
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = j4
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g7
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gZ
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bj
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j5 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = j5
	g8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g8
	goto a
bY:
	m.G0 = dv + 16
	goto bZ
bL:
	hd = 0
	j7 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = j7
	he = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if he == 2 {
		dC = 20510852
		goto b0
	}
	hf = 20510848
	dz = b + 576
	hg = 0
	hh = m.G0
	F = hh - 32
	m.G0 = F
	dA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = hg
	dB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = dB
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dA
	hi = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hi
	j8 = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = j8
	hj = *(*int32)(unsafe.Add(a, _consts[49]))
	if hj != 2 {
		goto b1
	}
	Fn4273(m, dB)
	a = m.M
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dA
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if hl == hk {
		goto W
	}
	Fn8563(m)
	a = m.M
W:
	m.G0 = F + 32
	dC = 20510852
b0:
	q = b + 264
	hm = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = 0
	hn = m.G0
	j = hn - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = dD
	dE = Fn1799(m, f, hm, j+44)
	a = m.M
	if dE < dD {
		goto b2
	}
	if dE == 0 {
		goto b3
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, aN)
	a = m.M
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ho == 0 {
		goto b4
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = kc
	dF = 1
b5:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dH
	if dH != 0 {
		goto n
	}
	Fn2144(m, aN)
	a = m.M
n:
	m.G0 = j + 96
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if hv != 1 {
		goto b6
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
b7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
bO:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(aM))) = f
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dy)
	goto b7
b1:
	Fn8670(m, hf, F+8)
	a = m.M
	goto W
b8:
	Fn8570(m, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(hu)
	dF = 0
	goto b5
b3:
	ht = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ht)
	goto n
b2:
	aO = Fn4125(m)
	a = m.M
	if aO == 0 {
		goto b9
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hq = *(*int32)(unsafe.Add(a, _consts[38]))
	if hq == 2 {
		goto ca
	}
	Fn8564(m, j+95)
	a = m.M
ca:
	hr = *(*int32)(unsafe.Add(a, _consts[39]))
	if hp == hr {
		goto b8
	}
	Fn8565(m, j+56, aO)
	a = m.M
cb:
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(hs)
	aP = j + 56
	kd = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = kg
	goto n
b9:
	Fn8566(m, j+56)
	a = m.M
	goto cb
b6:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	hw = 0
	kl = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = kl
	hx = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if hx == 2 {
		dM = 20510868
		goto cc
	}
	hy = 20510864
	dJ = b + 576
	hz = 0
	hA = m.G0
	G = hA - 32
	m.G0 = G
	dK = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = hz
	dL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = dK
	hB = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = hB
	km = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = km
	hC = *(*int32)(unsafe.Add(a, _consts[51]))
	if hC != 2 {
		goto cd
	}
	Fn4273(m, dL)
	a = m.M
	hD = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dK
	hE = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if hE == hD {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = G + 32
	dM = 20510868
cc:
	r = b + 304
	hF = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	hG = m.G0
	k = hG - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dN
	dO = Fn1799(m, f, hF, k+44)
	a = m.M
	if dO < dN {
		goto ce
	}
	if dO == 0 {
		goto cf
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, aQ)
	a = m.M
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if hH == 0 {
		goto cg
	}
	kn = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kq
	dP = 1
ch:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dR
	if dR != 0 {
		goto o
	}
	Fn2144(m, aQ)
	a = m.M
o:
	m.G0 = k + 96
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if hO != 1 {
		goto ci
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
cd:
	Fn8670(m, hy, G+8)
	a = m.M
	goto X
cj:
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(hN)
	dP = 0
	goto ch
cf:
	hM = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(hM)
	goto o
ce:
	aR = Fn4125(m)
	a = m.M
	if aR == 0 {
		goto ck
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if hJ == 2 {
		goto cl
	}
	Fn8564(m, k+95)
	a = m.M
cl:
	hK = *(*int32)(unsafe.Add(a, _consts[39]))
	if hI == hK {
		goto cj
	}
	Fn8565(m, k+56, aR)
	a = m.M
cm:
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(hL)
	aS = k + 56
	kr = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ku
	goto o
ck:
	Fn8566(m, k+56)
	a = m.M
	goto cm
ci:
	if dI == 2 {
		goto cn
	}
	bo = dI
co:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if hP&1 != 0 {
		goto cp
	}
	hQ = 0
	kz = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = kz
	hR = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if hR == 2 {
		dV = 20510884
		goto cq
	}
	hS = 20510880
	dS = b + 576
	hT = 0
	hU = m.G0
	H = hU - 32
	m.G0 = H
	dT = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = hT
	dU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dU
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dT
	hV = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = hV
	kA = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = kA
	hW = *(*int32)(unsafe.Add(a, _consts[53]))
	if hW != 2 {
		goto cr
	}
	Fn4273(m, dU)
	a = m.M
	hX = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dT
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if hY == hX {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = H + 32
	dV = 20510884
cq:
	hZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	Fn9505(m, b+344, f, hZ)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if h0 == 0 {
		goto cs
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
cn:
	bo = base.B2i32(bQ&255 != 0)
	goto co
cp:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= es {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = es + 1
ct:
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bt
	iI = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = iI
	k8 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = k8
	iJ = bo & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+609)) = uint8(iJ)
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = 0
	Fn9507(m, b+424, b+564, b+576)
	a = m.M
	goto m
cr:
	Fn8670(m, hS, H+8)
	a = m.M
	goto Y
cs:
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h1
	kF = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kF
	h2 = 0
	kG = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = kG
	h3 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if h3 == 2 {
		dZ = 20510900
		goto cu
	}
	h4 = 20510896
	dW = b + 576
	h5 = 0
	h6 = m.G0
	I = h6 - 32
	m.G0 = I
	dX = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = h5
	dY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = dY
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = dX
	h7 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = h7
	kH = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = kH
	h8 = *(*int32)(unsafe.Add(a, _consts[55]))
	if h8 != 2 {
		goto cv
	}
	Fn4273(m, dY)
	a = m.M
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dX
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ia == h9 {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	m.G0 = I + 32
	dZ = 20510900
cu:
	ae = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 0
	bp = b + 564
	ib = m.G0
	J = ib - 16
	m.G0 = J
	bq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bq == 20193232 {
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bq+84)))
	if ic&536870912 != 0 {
		goto x
	}
	id = Fn2627(m, bq, 20193232)
	a = m.M
	if id != 0 {
		goto x
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	aV = -1
aa:
	m.G0 = J + 16
	if aV < 0 {
		goto cw
	}
	if aV == 0 {
		goto cx
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+564))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= ag {
		W = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	if ag == 1073741823 {
		W = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		W = v
		goto p
	}
	Fn2144(m, v)
	a = m.M
	W = v
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	ip = 0
	kR = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kR
	iq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b + 623
	if iq == 2 {
		eh = 20510916
		goto cy
	}
	ir = 20510912
	ee = b + 564
	is = 0
	it = m.G0
	K = it - 32
	m.G0 = K
	ef = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = is
	eg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = eg
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ef
	iu = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = iu
	kS = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = kS
	iv = *(*int32)(unsafe.Add(a, _consts[57]))
	if iv != 2 {
		goto cz
	}
	Fn4273(m, eg)
	a = m.M
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ef
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ix == iw {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	m.G0 = K + 32
	eh = 20510916
cy:
	Fn9425(m, b+576, f, eh)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if iy != 1 {
		goto cA
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if ah == 0 {
		goto q
	}
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[24]))
	if iA < iB {
		goto cB
	}
	Fn8601(m, ah)
	a = m.M
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ai == 0 {
		goto r
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[24]))
	if iC < iD {
		goto cC
	}
	Fn8601(m, ai)
	a = m.M
cD:
	goto c
cv:
	Fn8670(m, h4, I+8)
	a = m.M
	goto Z
cE:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eo {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eo + 1
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ep
	iF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bs
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ep
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aH))) = k5
	iG = bo & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+609)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = iE
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = W
	k6 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k6
	iH = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = iH
	Fn9507(m, b+424, b+564, b+576)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = er
	if er != 0 {
		goto m
	}
	Fn2144(m, L)
	a = m.M
	goto m
cx:
	W = 0
	goto p
cw:
	il = m.G0
	br = il - 16
	m.G0 = br
	aW = Fn4125(m)
	a = m.M
	if aW == 0 {
		eK = 0
		goto cG
	}
	im = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	in = *(*int32)(unsafe.Add(a, _consts[38]))
	if in == 2 {
		goto cH
	}
	Fn8564(m, br+15)
	a = m.M
cH:
	io = *(*int32)(unsafe.Add(a, _consts[39]))
	if im == io {
		goto cI
	}
	Fn8565(m, b+584, aW)
	a = m.M
	eK = 1
cG:
	*(*int64)(unsafe.Add(a, uint32(b+576))) = eK
	m.G0 = br + 16
	kI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	if kI != 1 {
		goto cJ
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kM
cK:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto ac
x:
	ie = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if ie != 20225472 {
		goto cL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if d0 != -1 {
		d9 = d0
		goto ad
	}
cL:
	d1 = Fn2165(m, ae)
	a = m.M
	if d1 != -1 {
		d9 = d1
		goto ad
	}
	U = Fn4125(m)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(U+4)))
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if ig == d2 {
		goto cM
	}
	Fn4105(m, U)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	aV = -1
	goto aa
ad:
	ik = Fn1781(m, f, ae, d9, J+12)
	a = m.M
	if ik != -3 {
		goto cN
	}
	aT = 0
	aU = -1
A:
	*(*int32)(unsafe.Add(a, uint32(bp))) = aT
	aV = aU
	goto aa
cM:
	d3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if d3 != 20193232 {
		goto cO
	}
	d5 = 17036955
	d6 = d2
cP:
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = U
	ij = Fn4103(m, d6, d5, J)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d7 {
		goto z
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d8
	if d8 != 0 {
		goto z
	}
	Fn2144(m, U)
	a = m.M
	goto z
cO:
	ih = Fn2627(m, d3, 20193232)
	a = m.M
	if ih != 0 {
		goto cQ
	}
	d4 = 17036996
cR:
	ii = *(*int32)(unsafe.Add(a, _consts[10]))
	d5 = d4
	d6 = ii
	goto cP
cQ:
	d4 = 17036955
	goto cR
cN:
	af = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if af == 0 {
		ea = 0
		aT = ea
		aU = ea
		goto A
	}
	eb = 1
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		aT = af
		aU = eb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ec + 1
	aT = af
	aU = eb
	goto A
cI:
	Fn8570(m, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	V = b + 528
	aX = Fn12722(m, 8)
	a = m.M
	if aX != 0 {
		goto cS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	goto cK
cS:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aX))) = 19765396
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+28)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ed)
	goto cT
cz:
	Fn8670(m, ir, K+8)
	a = m.M
	goto ab
cA:
	L = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	Fn9226(m, b+64, b+60, l2, l3)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if iz != 1 {
		goto cE
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k0
	Fn9506(m, b+72, b+24, b+576)
	a = m.M
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto y
	}
	Fn2144(m, L)
	a = m.M
	goto y
q:
	goto ac
cB:
	ek = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = el
	if el != 0 {
		goto q
	}
	Fn2144(m, ah)
	a = m.M
	goto q
r:
	goto cD
cC:
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto r
	}
	Fn2144(m, ai)
	a = m.M
	goto r
aN:
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ez
	if ez != 0 {
		goto ae
	}
	Fn2144(m, aY)
	a = m.M
ae:
	goto aO
}
func Fn10030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ec, ed, b, ee, ef, bv, eg, eh, q, bw, bx, ei, ej, ek, el, by int32
	var aE, em, n, en, eo, ep, eq, bz, er, es, r, bA, bB, et, eu, ev int32
	var ew, bC, bD, ex, O, bE, ey, P, R, bF, bG, aF, bH, bI, bJ, ez int32
	var aG, s, bK, bL, eA, eB, S, bM, eC, t, aH, bN, aI, bO, eD, bP int32
	var aJ, aK, eE, eF, eG, eH, eI, aL, bQ, bR, aM, bS, bT, o, bU, eJ int32
	var eK, T, bV, U, aN, bW, bX, eL, eM, bY, bZ, b0, eN, b1, G, b2 int32
	var b3, b4, V, b5, b6, eO, Q, aO, b7, b8, eP, W, b9, ca, eQ, u int32
	var aP, cb, aQ, cc, eR, cd, aR, aS, eS, eT, eU, eV, eW, aT, ce, eX int32
	var eY, v, w, X, eZ, e0, cf, aU, aV, cg, ch, ci, e1, Y, j, k int32
	var e2, e3, e4, cj, e5, e6, x, ck, cl, e7, e8, e9, fa, cm, fb, cn int32
	var aW, aX, co, cp, cq, c, fc, cr, cs, aY, ct, cu, cv, aZ, a0, cw int32
	var cx, cy, fd, Z, cz, aa, a1, cA, cB, fe, ff, cC, cD, cE, fg, cF int32
	var fh, fi, cG, cH, a2, cI, cJ, cK, a3, a4, cL, cM, cN, fj, cO, fk int32
	var cP, h, fl, l, fm, fn, H, fo, fp, cQ, fq, cR, fr, i, cS, ab int32
	var fs, ac, ft, fu, fv, ad, fw, cT, cU, cV, fx, fy, fz, cW, cX, a5 int32
	var cY, cZ, c0, a6, a7, c1, c2, c3, fA, ae, p, fB, c4, I, fC, fD int32
	var d, fE, fF, c5, fG, c6, fH, c7, fI, fJ, fK, af, c8, c9, da, fL int32
	var fM, ag, fN, db, dc, fO, a8, fP, y, ah, a9, ai, dd, ba, de, z int32
	var aj, bb, ak, fQ, df, fR, dg, J, fS, fT, e, fU, fV, dh, fW, di int32
	var fX, dj, fY, fZ, f0, al, dk, dl, dm, f1, f2, am, f3, dn, do, f4 int32
	var f5, dp, K, f6, f7, f, f8, f9, dq, ga, dr, gb, ds, gc, gd, ge int32
	var an, dt, du, dv, gf, gg, ao, gh, dw, dx, gi, gj, L, gk, dy, ap int32
	var dz, gl, gm, dA, dB, dC, N, gn, gp, g, gq, gr, dD, gs, dE, gt int32
	var dF, gu, gv, gw, aq, dG, dH, dI, gx, gy, ar, gz, dJ, dK, gA, bc int32
	var gB, A, as, bd, at, dL, be, dM, B, au, bf, av, gC, bg, gD, C int32
	var aw, bh, ax, dN, bi, dO, D, ay, bj, az, gE, gF, dP, dQ, bk, dR int32
	var dS, dT, bl, bm, dU, dV, dW, gG, dX, dY, gH, bn, gI, E, aA, bo int32
	var aB, dZ, bp, d0, F, aC, bq, aD, br, d1, gJ, gK, d2, d3, bs, d4 int32
	var d5, d6, bt, bu, d7, d8, d9, gL, ea, eb int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC int64
	_, _, _, _, _, _, _, _ = ec, eo, e2, fm, fC, fS, f6, gn
	ec = 0
	ed = m.G0
	b = ed - 624
	m.G0 = b
	gM = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gM
	ee = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 623
	if ee == 2 {
		by = 20509668
		goto Y
	}
	ef = 20509664
	bv = b + 584
	eg = 0
	eh = m.G0
	q = eh - 32
	m.G0 = q
	bw = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eg
	bx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bw
	ei = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ei
	gN = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gN
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	if ej != 2 {
		goto Z
	}
	Fn4273(m, bx)
	a = m.M
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bw
	el = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if el == ek {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = q + 32
	by = 20509668
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+80, aE, by)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if em != 1 {
		goto aa
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 624
	return
Z:
	Fn8670(m, ef, q+8)
	a = m.M
	goto m
aa:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	en = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if en == 0 {
		goto ab
	}
	eo = 0
	gS = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = gS
	ep = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 623
	if ep == 2 {
		bC = 20509716
		goto ac
	}
	eq = 20509712
	bz = b + 80
	er = 0
	es = m.G0
	r = es - 32
	m.G0 = r
	bA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = er
	bB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bA
	et = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = et
	gT = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gT
	eu = *(*int32)(unsafe.Add(a, _consts[61]))
	if eu != 2 {
		goto ad
	}
	Fn4273(m, bB)
	a = m.M
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bA
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ew == ev {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = r + 32
	bC = 20509716
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= bD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bD + 1
ae:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ex
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b + 28
	Fn10111(m, b+16, b+560)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bE == O {
		goto af
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = Fn12723(m, 32)
	a = m.M
	if P != 0 {
		goto ag
	}
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2144(m, n)
	a = m.M
	goto c
d:
	bs = b + 60
	d4 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if d5 == 0 {
		goto ah
	}
	d6 = d5
	bt = d4
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d8
	if d8 != 0 {
		goto p
	}
	Fn2144(m, bu)
	a = m.M
p:
	d9 = d6 + -1
	if d9 != 0 {
		d6 = d9
		bt = bt + 4
		goto ai
	}
ah:
	gL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gL == 0 {
		goto aj
	}
	Fn12725(m, d4)
	a = m.M
aj:
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	if eb != 0 {
		goto c
	}
	goto o
f:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if gJ != 0 {
		gK = *(*int32)(unsafe.Add(a, uint32(b)+588))
		Fn12726(m, gK)
		a = m.M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto d
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
g:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	if ae == d1 {
		goto f
	}
	Fn12726(m, p)
	a = m.M
	goto f
ak:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	bn = b + 96
	gI = *(*int32)(unsafe.Add(a, uint32(b)+588))
	E = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if E != 0 {
		goto al
	}
	bo = 1
q:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bn))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+584)
	aB = b + 108
	dZ = 16968022
	bp = b + 560
	d0 = 1
	if bp&d0 == 0 {
		goto am
	}
	F = int32(uint32(bp) >> 1)
	if F == 0 {
		bq = d0
		goto r
	}
	aC = Fn12722(m, F)
	a = m.M
	if aC == 0 {
		goto an
	}
	if F == 0 {
		bq = aC
		goto r
	}
	base.MemoryCopy(m, aC, dZ, F)
	bq = aC
r:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(gH)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 40
	aD = Fn12722(m, 112)
	a = m.M
	if aD != 0 {
		goto ap
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dX {
		goto c
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dY
	if dY == 0 {
		goto o
	}
	goto c
aq:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = fg
	hp = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	Fn10114(m, b+256, b+80)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cF != -1 {
		goto ar
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if fh != 0 {
		fi = *(*int32)(unsafe.Add(a, uint32(b)+588))
		Fn12726(m, fi)
		a = m.M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	a2 = b + 60
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cJ == 0 {
		goto as
	}
	cK = cJ
	a3 = cI
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cL {
		goto t
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cM
	if cM != 0 {
		goto t
	}
	Fn2144(m, a4)
	a = m.M
t:
	cN = cK + -1
	if cN != 0 {
		cK = cN
		a3 = a3 + 4
		goto at
	}
as:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fj == 0 {
		goto au
	}
	Fn12725(m, cI)
	a = m.M
au:
	goto a
av:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if gW != 1 {
		goto ax
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gZ
	bU = *(*int32)(unsafe.Add(a, uint32(b)+612))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto ay
	}
	T = bU
	bV = o
az:
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	bW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX
	if bX != 0 {
		goto u
	}
	Fn2144(m, aN)
	a = m.M
u:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[24]))
	if eL < eM {
		goto aA
	}
	Fn8601(m, U)
	a = m.M
h:
	b0 = bV + -1
	if b0 != 0 {
		T = T + 8
		bV = b0
		goto az
	}
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if eN != 0 {
		Fn12726(m, bU)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eK
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 4
	ez = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ez
	gU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gV
	aG = 12
	s = bJ
	bK = P
aB:
	Fn10111(m, b+8, b+584)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL == 0 {
		goto aC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if s != eB {
		aL = bK
		goto v
	}
	S = b + 608
	bM = 1
	eC = m.G0
	t = eC - 16
	m.G0 = t
	aH = bM + s
	if uint32(bM) <= uint32(aH) {
		goto aD
	}
	bN = 0
	Fn8633(m, bN, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 17179869184
	aF = *(*int32)(unsafe.Add(a, uint32(b)+560))
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bH {
		o = O
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bI
	if bI != 0 {
		o = O
		goto b
	}
	Fn2144(m, aF)
	a = m.M
	o = O
	goto b
ab:
	R = Fn12723(m, 8)
	a = m.M
	if R == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(R))) = 19608032
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	goto a
ad:
	Fn8670(m, eq, r+8)
	a = m.M
	goto n
aC:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+584))
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bS {
		o = s
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT
	if bT != 0 {
		o = s
		goto b
	}
	Fn2144(m, aM)
	a = m.M
	o = s
	goto b
v:
	bQ = aL + aG
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eA
	*(*int32)(unsafe.Add(a, uint32(bQ+-4))) = bL
	bR = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bR
	aG = aG + 8
	s = bR
	bK = aL
	goto aB
aE:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+612))
	aL = eI
	goto v
aD:
	aI = 4
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bP = bO << 1
	if uint32(aH) < uint32(bP) {
		goto aF
	}
	aJ = aH
aG:
	if uint32(aJ) < uint32(aI) {
		goto aH
	}
	aK = aJ
aI:
	Fn8635(m, t+aI, bO, eD, aK, 4, 8)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eE != 1 {
		goto aJ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, eF, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aJ = bP
	goto aG
aH:
	aK = aI
	goto aI
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = eH
	m.G0 = t + 16
	goto aE
ax:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	G = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b2 = G + o<<3
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 80
	b3 = Fn10112(m, b+608)
	a = m.M
	if b3 != 0 {
		goto aK
	}
	b4 = 0
	v = b4
	w = 4
	X = b4
aL:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if g4 != 1 {
		goto aM
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto aN
	}
	cf = v
	aU = w
aO:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ch
	if ch != 0 {
		goto w
	}
	Fn2144(m, aV)
	a = m.M
w:
	ci = cf + -1
	if ci != 0 {
		cf = ci
		aU = aU + 4
		goto aO
	}
aN:
	if X != 0 {
		Fn12726(m, w)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e0
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	if o == 0 {
		goto aP
	}
	Z = G
	cz = o
aQ:
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	cA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cB
	if cB != 0 {
		goto x
	}
	Fn2144(m, a1)
	a = m.M
x:
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[24]))
	if fe < ff {
		goto aR
	}
	Fn8601(m, aa)
	a = m.M
j:
	cE = cz + -1
	if cE != 0 {
		Z = Z + 8
		cz = cE
		goto aQ
	}
aP:
	if b1 == 0 {
		goto a
	}
	Fn12726(m, G)
	a = m.M
	goto a
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ
	if bZ != 0 {
		goto h
	}
	Fn2144(m, U)
	a = m.M
	goto h
aK:
	V = Fn12723(m, 16)
	a = m.M
	if V == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = V
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b6
	eO = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eO
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g3
	Q = b5
	aO = b6
	b7 = V
aS:
	b8 = Fn10112(m, b+584)
	a = m.M
	if b8 == 0 {
		goto aT
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if Q != eP {
		aT = b7
		goto y
	}
	W = b + 560
	b9 = 1
	ca = 4
	eQ = m.G0
	u = eQ - 16
	m.G0 = u
	aP = b9 + Q
	if uint32(b9) <= uint32(aP) {
		goto aU
	}
	cb = 0
	Fn8633(m, cb, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+564))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+560))
	v = Q
	w = eX
	X = eY
	goto aL
y:
	*(*int32)(unsafe.Add(a, uint32(aT+aO))) = b8
	ce = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ce
	Q = ce
	aO = aO + 4
	b7 = aT
	goto aS
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aT = eW
	goto y
aU:
	aQ = 4
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	eR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cd = cc << 1
	if uint32(aP) < uint32(cd) {
		goto aW
	}
	aR = aP
aX:
	if uint32(aR) < uint32(aQ) {
		goto aY
	}
	aS = aR
aZ:
	Fn8635(m, u+aQ, cc, eR, aS, ca, ca)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eS != 1 {
		goto a0
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, eT, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aR = cd
	goto aX
aY:
	aS = aQ
	goto aZ
a0:
	eV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eV
	m.G0 = u + 16
	goto aV
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Fn10108(m, b+80, w, v)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e1 != 1 {
		goto a1
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
z:
	if v == 0 {
		goto a2
	}
	cn = v
	aW = w
a3:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cp
	if cp != 0 {
		goto A
	}
	Fn2144(m, aX)
	a = m.M
A:
	cq = cn + -1
	if cq != 0 {
		cn = cq
		aW = aW + 4
		goto a3
	}
a2:
	if X == 0 {
		goto i
	}
	Fn12726(m, w)
	a = m.M
	goto i
a4:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Fn10113(m, b+216, l1, b+72)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fc != 1 {
		goto aq
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto B
	}
	Fn2144(m, c)
	a = m.M
B:
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	aY = b + 60
	ct = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cu == 0 {
		goto a5
	}
	cv = cu
	aZ = ct
a6:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cx
	if cx != 0 {
		goto C
	}
	Fn2144(m, a0)
	a = m.M
C:
	cy = cv + -1
	if cy != 0 {
		cv = cy
		aZ = aZ + 4
		goto a6
	}
a5:
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fd == 0 {
		goto a7
	}
	Fn12725(m, ct)
	a = m.M
a7:
	goto i
a1:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e2 = 0
	hf = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hf
	e3 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 623
	if e3 == 2 {
		cm = 20509684
		goto a8
	}
	e4 = 20509680
	cj = b + 584
	e5 = 0
	e6 = m.G0
	x = e6 - 32
	m.G0 = x
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = e5
	cl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ck
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e7
	hg = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = hg
	e8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if e8 != 2 {
		goto a9
	}
	Fn4273(m, cl)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ck
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fa == e9 {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = x + 32
	cm = 20509684
a8:
	Fn9345(m, b+80, aE, cm)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fb != 1 {
		goto a4
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k == 0 {
		goto z
	}
	Fn12726(m, j)
	a = m.M
	goto z
a9:
	Fn8670(m, e4, x+8)
	a = m.M
	goto D
aR:
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto j
	}
	Fn2144(m, aa)
	a = m.M
	goto j
ar:
	cO = 144
	fk = m.G0
	cP = fk - 16
	m.G0 = cP
	h = Fn12722(m, cO)
	a = m.M
	if h != 0 {
		goto ba
	}
	Fn8571(m, 8, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	hu = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = hx
	fl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fl
	base.MemoryCopy(m, h+40, b+296, int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	l = b + 80
	fm = 20509688
	fn = m.G0
	H = fn - 16
	m.G0 = H
	hy = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = hy
	fo = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(H))) = H + 15
	if fo != 2 {
		goto bc
	}
	cQ = 20509700
bd:
	m.G0 = H + 16
	fq = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = 0
	fr = m.G0
	i = fr - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cR
	cS = Fn1799(m, aE, fq, i+44)
	a = m.M
	if cS < cR {
		goto be
	}
	if cS == 0 {
		goto bf
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8810(m, i, ab)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if fs == 0 {
		goto bg
	}
	hz = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = hC
	cT = 1
bh:
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto e
	}
	Fn2144(m, ab)
	a = m.M
e:
	m.G0 = i + 96
	fx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fx != 1 {
		goto bi
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	Fn9788(m, b+76)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if fy != 0 {
		fz = *(*int32)(unsafe.Add(a, uint32(b)+588))
		Fn12726(m, fz)
		a = m.M
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto E
	}
	Fn2144(m, c)
	a = m.M
E:
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	a5 = b + 60
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cZ == 0 {
		goto bj
	}
	c0 = cZ
	a6 = cY
bk:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c2
	if c2 != 0 {
		goto F
	}
	Fn2144(m, a7)
	a = m.M
F:
	c3 = c0 + -1
	if c3 != 0 {
		c0 = c3
		a6 = a6 + 4
		goto bk
	}
bj:
	fA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fA == 0 {
		goto bl
	}
	Fn12725(m, cY)
	a = m.M
bl:
	goto a
ba:
	m.G0 = cP + 16
	goto bb
bc:
	fp = Fn8648(m, 20509696, H)
	a = m.M
	cQ = fp
	goto bd
bm:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	fw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fw
	hH = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = hH
	cT = 0
	goto bh
bf:
	*(*int64)(unsafe.Add(a, uint32(l))) = -4294967296
	goto e
be:
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto bn
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fu = *(*int32)(unsafe.Add(a, _consts[38]))
	if fu == 2 {
		goto bo
	}
	Fn8564(m, i+95)
	a = m.M
bo:
	fv = *(*int32)(unsafe.Add(a, _consts[39]))
	if ft == fv {
		goto bm
	}
	Fn8565(m, i+56, ac)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ad = i + 56
	hD = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = hG
	goto e
bn:
	Fn8566(m, i+56)
	a = m.M
	goto bp
bi:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == -1 {
		goto bq
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch fB + -3 {
	case 0:
		goto br
	default:
	case 2:
		goto bs
	}
G:
	L = l0 + 8
	gk = m.G0
	dy = gk - 16
	m.G0 = dy
	ap = Fn12722(m, 8)
	a = m.M
	if ap == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19607976
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 56
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(dz)
	m.G0 = dy + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ae != 0 {
		Fn12726(m, p)
		a = m.M
	}
	Fn9788(m, b+76)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if gl != 0 {
		gm = *(*int32)(unsafe.Add(a, uint32(b)+588))
		Fn12726(m, gm)
		a = m.M
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto H
	}
	Fn2144(m, c)
	a = m.M
H:
	if k == 0 {
		goto d
	}
	Fn12726(m, j)
	a = m.M
	goto d
k:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if gE != 0 {
		gF = *(*int32)(unsafe.Add(a, uint32(b)+588))
		Fn12726(m, gF)
		a = m.M
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto I
	}
	Fn2144(m, c)
	a = m.M
I:
	bk = b + 60
	dR = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if dS == 0 {
		goto bu
	}
	dT = dS
	bl = dR
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dV
	if dV != 0 {
		goto J
	}
	Fn2144(m, bm)
	a = m.M
J:
	dW = dT + -1
	if dW != 0 {
		dT = dW
		bl = bl + 4
		goto bv
	}
bu:
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gG == 0 {
		goto bw
	}
	Fn12725(m, dR)
	a = m.M
bw:
	goto a
l:
	if ae == 0 {
		goto k
	}
	Fn12726(m, p)
	a = m.M
	goto k
bx:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	bg = b + 96
	gD = *(*int32)(unsafe.Add(a, uint32(b)+588))
	C = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if C != 0 {
		goto by
	}
	bh = 1
K:
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+584)
	ax = b + 108
	dN = 16968008
	bi = b + 560
	dO = 1
	if bi&dO == 0 {
		goto bz
	}
	D = int32(uint32(bi) >> 1)
	if D == 0 {
		bj = dO
		goto L
	}
	ay = Fn12722(m, D)
	a = m.M
	if ay == 0 {
		goto bA
	}
	if D == 0 {
		bj = ay
		goto L
	}
	base.MemoryCopy(m, ay, dN, D)
	bj = ay
L:
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
bB:
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 38
	az = Fn12722(m, 112)
	a = m.M
	if az != 0 {
		goto bC
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	bc = b + 96
	gB = *(*int32)(unsafe.Add(a, uint32(b)+588))
	A = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if A != 0 {
		goto bE
	}
	bd = 1
M:
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bc))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+584)
	at = b + 108
	dL = 16968038
	be = b + 560
	dM = 1
	if be&dM == 0 {
		goto bF
	}
	B = int32(uint32(be) >> 1)
	if B == 0 {
		bf = dM
		goto N
	}
	au = Fn12722(m, B)
	a = m.M
	if au == 0 {
		goto bG
	}
	if B == 0 {
		bf = au
		goto N
	}
	base.MemoryCopy(m, au, dL, B)
	bf = au
N:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(at))) = B
bH:
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 39
	av = Fn12722(m, 112)
	a = m.M
	if av != 0 {
		goto bI
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	N = b + 480
	gn = 0
	gp = m.G0
	g = gp - 96
	m.G0 = g
	iq = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = iq
	gq = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g + 95
	if gq == 2 {
		dD = 20506260
		goto bL
	}
	gr = Fn8648(m, 20506256, g+48)
	a = m.M
	dD = gr
bL:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	Fn9349(m, g+48, gs, dE)
	a = m.M
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	if gt != 1 {
		goto bM
	}
	ir = *(*int64)(unsafe.Add(a, uint32(g)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = is
	it = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = iu
bN:
	iv = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = iy
	dI = 1
bO:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dI)
	m.G0 = g + 96
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
	if gx != 1 {
		goto ak
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	Fn9788(m, b+608)
	a = m.M
	gy = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b+188)))
	gz = *(*int32)(unsafe.Add(a, _consts[24]))
	if gy < gz {
		goto bP
	}
	Fn8601(m, ar)
	a = m.M
bQ:
	goto l
bs:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if gi^1634692198|(gj^116) == 0 {
		goto bJ
	}
	goto G
br:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	df = p + 2
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if (fQ^28265|(fR^116))&65535 != 0 {
		goto bR
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	J = b + 400
	fS = 0
	fT = m.G0
	e = fT - 96
	m.G0 = e
	hZ = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = hZ
	fU = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 95
	if fU == 2 {
		dh = 20506260
		goto bT
	}
	fV = Fn8648(m, 20506256, e+48)
	a = m.M
	dh = fV
bT:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	Fn9349(m, e+48, fW, di)
	a = m.M
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if fX != 1 {
		goto bU
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h3
bV:
	h4 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = h7
	dm = 1
bW:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dm)
	m.G0 = e + 96
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if f1 != 1 {
		goto bx
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ib
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	Fn9788(m, b+608)
	a = m.M
	f2 = 0
	am = *(*int32)(unsafe.Add(a, uint32(b+188)))
	f3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f2 < f3 {
		goto bX
	}
	Fn8601(m, am)
	a = m.M
bY:
	goto l
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	I = b + 520
	fC = 0
	fD = m.G0
	d = fD - 96
	m.G0 = d
	hM = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = hM
	fE = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 95
	if fE == 2 {
		c5 = 20506260
		goto b0
	}
	fF = Fn8648(m, 20506256, d+48)
	a = m.M
	c5 = fF
b0:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Fn9349(m, d+48, fG, c6)
	a = m.M
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if fH != 1 {
		goto b1
	}
	hN = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hQ
b2:
	hR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = hU
	da = 1
b3:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(da)
	m.G0 = d + 96
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+520)))
	if fL != 1 {
		goto b4
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	Fn9788(m, b+608)
	a = m.M
	fM = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b+188)))
	fN = *(*int32)(unsafe.Add(a, _consts[24]))
	if fM < fN {
		goto b5
	}
	Fn8601(m, ag)
	a = m.M
b6:
	goto k
b1:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if c7 != 2 {
		af = c7
		goto O
	}
	if l2 == 0 {
		af = 2
		goto O
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, d+8, fI, c6)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fJ != 0 {
		goto b2
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	af = fK
O:
	c8 = 0
	if af&255 == 2 {
		goto b7
	}
	c9 = af
b8:
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(c9)
	da = c8
	goto b3
b7:
	c9 = c8
	goto b8
b4:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+521)))
	a8 = b + 96
	fP = *(*int32)(unsafe.Add(a, uint32(b)+588))
	y = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if y != 0 {
		goto b9
	}
	a9 = 1
P:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+584)
	ai = b + 108
	dd = 16968052
	ba = b + 560
	de = 1
	if ba&de == 0 {
		goto ca
	}
	z = int32(uint32(ba) >> 1)
	if z == 0 {
		bb = de
		goto Q
	}
	aj = Fn12722(m, z)
	a = m.M
	if aj == 0 {
		goto cb
	}
	if z == 0 {
		bb = aj
		goto Q
	}
	base.MemoryCopy(m, aj, dd, z)
	bb = aj
Q:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
cc:
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 41
	ak = Fn12722(m, 112)
	a = m.M
	if ak != 0 {
		goto cd
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto R
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto R
	}
	Fn2144(m, ag)
	a = m.M
R:
	goto b6
ce:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ah = Fn12722(m, y)
	a = m.M
	if ah == 0 {
		goto ce
	}
	if y == 0 {
		a9 = ah
		goto P
	}
	base.MemoryCopy(m, ah, fP, y)
	a9 = ah
	goto P
cb:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	Fn8591(m, ai, dd, ba)
	a = m.M
	goto cc
cf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	goto f
cd:
	*(*int64)(unsafe.Add(a, uint32(ak))) = 4294967297
	base.MemoryCopy(m, ak+8, b+80, int32(104))
	goto cf
bR:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if (f4^29811|(f5^114))&65535 != 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dp {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	K = b + 440
	f6 = 0
	f7 = m.G0
	f = f7 - 96
	m.G0 = f
	ic = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = ic
	f8 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = f + 95
	if f8 == 2 {
		dq = 20506260
		goto ch
	}
	f9 = Fn8648(m, 20506256, f+48)
	a = m.M
	dq = f9
ch:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn9349(m, f+48, ga, dr)
	a = m.M
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if gb != 1 {
		goto ci
	}
	id = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ih
cj:
	ii = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = il
	dv = 1
ck:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dv)
	m.G0 = f + 96
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if gf != 1 {
		goto bD
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ip
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	Fn9788(m, b+608)
	a = m.M
	gg = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b+188)))
	gh = *(*int32)(unsafe.Add(a, _consts[24]))
	if gg < gh {
		goto cl
	}
	Fn8601(m, ao)
	a = m.M
cm:
	goto l
bU:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if dj != 2 {
		al = dj
		goto S
	}
	if l2 == 0 {
		al = 2
		goto S
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, e+8, fY, di)
	a = m.M
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fZ != 0 {
		goto bV
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	al = f0
S:
	dk = 0
	if al&255 == 2 {
		goto cn
	}
	dl = al
co:
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(dl)
	dm = dk
	goto bW
cn:
	dl = dk
	goto co
bX:
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto T
	}
	Fn2144(m, am)
	a = m.M
T:
	goto bY
ci:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if ds != 2 {
		an = ds
		goto U
	}
	if l2 == 0 {
		an = 2
		goto U
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, f+8, gc, dr)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if gd != 0 {
		goto cj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	an = ge
U:
	dt = 0
	if an&255 == 2 {
		goto cp
	}
	du = an
cq:
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(du)
	dv = dt
	goto ck
cp:
	du = dt
	goto cq
cl:
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto V
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto V
	}
	Fn2144(m, ao)
	a = m.M
V:
	goto cm
bt:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+49)))
	if dF != 2 {
		aq = dF
		goto W
	}
	if l2 == 0 {
		aq = 2
		goto W
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, g+8, gu, dE)
	a = m.M
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gv != 0 {
		goto bN
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	aq = gw
W:
	dG = 0
	if aq&255 == 2 {
		goto cr
	}
	dH = aq
cs:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(dH)
	dI = dG
	goto bO
cr:
	dH = dG
	goto cs
bP:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK != 0 {
		goto X
	}
	Fn2144(m, ar)
	a = m.M
X:
	goto bQ
ct:
	Fn8633(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	as = Fn12722(m, A)
	a = m.M
	if as == 0 {
		goto ct
	}
	if A == 0 {
		bd = as
		goto M
	}
	base.MemoryCopy(m, as, gB, A)
	bd = as
	goto M
bG:
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8591(m, at, dL, be)
	a = m.M
	goto bH
cu:
	br = av
	goto g
bI:
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	base.MemoryCopy(m, av+8, b+80, int32(104))
	goto cu
cv:
	Fn8633(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	aw = Fn12722(m, C)
	a = m.M
	if aw == 0 {
		goto cv
	}
	if C == 0 {
		bh = aw
		goto K
	}
	base.MemoryCopy(m, aw, gD, C)
	bh = aw
	goto K
bA:
	Fn8633(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8591(m, ax, dN, bi)
	a = m.M
	goto bB
cw:
	br = az
	goto g
bC:
	*(*int64)(unsafe.Add(a, uint32(az))) = 4294967297
	base.MemoryCopy(m, az+8, b+80, int32(104))
	goto cw
cx:
	Fn8633(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aA = Fn12722(m, E)
	a = m.M
	if aA == 0 {
		goto cx
	}
	if E == 0 {
		bo = aA
		goto q
	}
	base.MemoryCopy(m, aA, gI, E)
	bo = aA
	goto q
an:
	Fn8633(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8591(m, aB, dZ, bp)
	a = m.M
	goto ao
cy:
	br = aD
	goto g
ap:
	*(*int64)(unsafe.Add(a, uint32(aD))) = 4294967297
	base.MemoryCopy(m, aD+8, b+80, int32(104))
	goto cy
}
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ec, ed, ee, b, ef, ag, bs, ah, bt, ai, H, c, eg, bu, bv, bw int32
	var aj, bx, by, aM, j, bz, bA, bB, aN, aO, bC, aP, t, eh, aQ, ei int32
	var ej, aR, bD, ek, U, V, bE, aS, ak, el, z, aT, bF, em, bG, aU int32
	var en, eo, ep, eq, er, aV, W, bH, k, bI, bJ, aW, es, et, bK, bL int32
	var bM, I, eu, ev, ew, al, ex, ey, bN, bO, bP, ez, bQ, eA, bR, bS int32
	var aX, bT, am, bU, aY, eB, bV, A, bW, eC, eD, an, eE, eF, bX, bY int32
	var bZ, aZ, b0, b1, X, eG, b2, ao, b3, a0, eH, B, b4, b5, eI, eJ int32
	var ap, eK, eL, b6, b7, b8, eM, eN, a1, b9, ca, cb, J, eO, aq, eP int32
	var eQ, cc, cd, ce, eR, eS, a2, eT, eU, eV, ar, eW, eX, cf, cg, ch int32
	var a3, as, ci, a4, l, cj, ck, a5, a6, C, cl, n, a7, a8, eY, eZ int32
	var cm, cn, co, K, e0, e1, e2, at, e3, e4, cp, cq, cr, e5, cs, e6 int32
	var ct, a9, cu, au, cv, ba, e7, cw, D, cx, e8, e9, av, fa, fb, cy int32
	var cz, cA, bb, cB, cC, Y, fc, cD, aw, cE, bc, fd, E, cF, cG, fe int32
	var ff, ax, fg, fh, cH, cI, cJ, fi, fj, bd, cK, cL, cM, L, fk, ay int32
	var fl, fm, cN, cO, cP, fn, fo, cQ, fp, fq, az, fr, fs, cR, cS, ft int32
	var fu, cT, cU, fv, fw, cV, cW, fx, fy, fz, cX, N, fA, fB, cY, fC int32
	var fD, fE, be, cZ, c0, c1, O, fF, aA, fG, fH, c2, c3, c4, fI, fJ int32
	var fK, c5, c6, d, fL, c7, c8, c9, da, aB, w, F, bf, db, dc, dd int32
	var fM, de, fN, aC, fO, fP, fQ, df, Z, dg, dh, bg, o, u, aa, fR int32
	var di, bh, fS, dj, fT, f, i, x, dk, fU, fV, dl, p, q, r, P int32
	var dm, dn, bi, do, dp, dq, dr, ds, dt, du, fW, dv, dw, dx, dy, bj int32
	var v, dz, fX, fY, aD, ab, fZ, f0, dA, ac, bk, bl, f1, f2, dB, f3 int32
	var f4, f5, y, f6, bm, f7, f8, dC, aE, f9, ga, gb, gc, Q, dD, dE int32
	var gd, ge, gf, gg, dF, gh, dG, e, gi, gj, s, R, aF, dH, dI, dJ int32
	var dK, dL, bn, dM, gk, dN, bo, gl, aG, gm, G, bp, dO, gn, dP, bq int32
	var dQ, gp, gq, gr, gs, gt, gu, gv, dR, dS, gw, gx, gy, S, gz, br int32
	var dT, gA, dU, aH, dV, dW, dX, dY, gB, g, gC, gD, aI, ad, dZ, aJ int32
	var d0, gE, T, gF, h, gG, gH, aK, ae, d1, aL, d2 int32
	var gI, gJ, gK, d3, af, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, d4, d5, d6, d7, d8, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, d9, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, ea, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, eb, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it int64
	ec = l2
	ed = l5
	ee = m.G0
	b = ee - 432
	m.G0 = b
	ef = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ef {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eg == -1 {
		goto Z
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bu = 72
	bv = ai * bu
	bw = c + bv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aj = H * bu
	bx = 56
	by = base.I32_div_u_s(aj, bx)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + bx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 431
	if ai == 0 {
		aX = c
		goto s
	}
	aM = b + 160
	j = b + 120
	bz = 4
	bA = 0
	bB = c
	aN = bA
	aO = bA
aa:
	bC = c + aO
	base.MemoryCopy(m, b+216, bC, int32(72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch aP {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t != 0 {
		goto ad
	}
	U = t
	V = 1
	af = base.I64_extend_i32_u(t)
t:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bE == -1 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aS != bE {
		goto G
	}
	ak = b + 272
	el = m.G0
	z = el - 16
	m.G0 = z
	aT = 4
	bF = *(*int32)(unsafe.Add(a, uint32(ak)))
	em = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bG = bF << 1
	if uint32(aT) < uint32(bG) {
		goto af
	}
	aU = aT
ag:
	Fn8635(m, z+aT, bF, em, aU, 8, 16)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if en != 1 {
		goto ah
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, eo, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 432
	return
u:
	gF = m.G0
	h = gF - 32
	m.G0 = h
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+87)))
	if gH&64 != 0 {
		goto ai
	}
	aK = *(*int32)(unsafe.Add(a, _consts[68]))
	ae = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae + 1
	if ae == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae
	if ae != 0 {
		goto v
	}
	Fn2144(m, aK)
	a = m.M
v:
	d1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < d1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d1 + 1
aj:
	aL = Fn12722(m, 8)
	a = m.M
	if aL == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(aL))) = d
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(d2)
al:
	iq = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	m.G0 = h + 32
	goto a
H:
	Fn8601(m, l1)
	a = m.M
	goto a
j:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fx
	hV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hV
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(ed)
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if fy == 3 {
		cY = 20513488
		goto am
	}
	fz = m.G0
	cX = 16
	N = fz - cX
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	Fn8573(m, b+216, 20513448, 4625, 19580067, 15, N+4)
	a = m.M
	m.G0 = N + cX
	fA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fA != 0 {
		goto an
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cY = fB
am:
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	fD = *(*int32)(unsafe.Add(a, uint32(cY)))
	Fn8599(m, b+216, fC, fD)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fE != 1 {
		goto ao
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hZ
	be = b + 296
	cZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if c0 == 0 {
		goto ap
	}
	c1 = c0
	O = cZ + 44
aq:
	Fn9357(m, O+-44)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if fF == -1 {
		goto ar
	}
	Fn9358(m, O)
	a = m.M
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[24]))
	if fG < fH {
		goto as
	}
	Fn8601(m, aA)
	a = m.M
w:
	c4 = c1 + -1
	if c4 != 0 {
		c1 = c4
		O = O + 56
		goto aq
	}
ap:
	fI = *(*int32)(unsafe.Add(a, uint32(be)))
	if fI == 0 {
		goto at
	}
	Fn12725(m, cZ)
	a = m.M
at:
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[24]))
	if fJ < fK {
		goto au
	}
	Fn8601(m, l1)
	a = m.M
x:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h3
	goto a
k:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[24]))
	if fw <= fv {
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cW
	if cW != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
g:
	if a2 == 0 {
		goto j
	}
	goto k
av:
	Fn11121(m, bb, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn11121(m, aZ, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8571(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cQ == -1 {
		goto b
	}
	switch cQ {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
b:
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[24]))
	if fu <= ft {
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cT {
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cU
	if cU != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
W:
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hQ
	goto y
Y:
	ah = Fn12723(m, 8)
	a = m.M
	if ah == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 132
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19583576
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bt)
	goto y
X:
	ag = Fn12723(m, 8)
	a = m.M
	if ag == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19583432
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bs)
	goto y
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	ch = 72
	a3 = c + ai*ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	as = H * ch
	ci = base.I32_div_u_s(as, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 431
	if ai == 0 {
		a9 = c
		goto I
	}
	a4 = b + 280
	l = b + 240
	cj = b + 224
	ck = 0
	a5 = ck
	a6 = ck
aE:
	C = c + a6
	cl = 72
	base.MemoryCopy(m, cj, C, cl)
	n = c + a5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	he = *(*int64)(unsafe.Add(a, uint32(C+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(C+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(C+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(C+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(C+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hi
	a7 = C + cl
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eY == -1 {
		cs = b + 228
		goto J
	}
	Fn10261(m, b+104, cj)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eZ != 1 {
		cs = b + 104 | 4
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	hj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hm
	if a8 == -1 {
		goto K
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if cn == 0 {
		goto aF
	}
	co = cn
	K = cm
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)))
	switch e0 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
e:
	cr = co + -1
	if cr != 0 {
		co = cr
		K = K + 16
		goto aG
	}
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e5 == 0 {
		goto K
	}
	Fn12725(m, cm)
	a = m.M
K:
	Fn9357(m, b+376)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hr
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	hy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hB
	a9 = n
I:
	cu = 72
	au = b + cu
	cv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 34359738368
	ba = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int64)(unsafe.Add(a, uint32(au))) = 34359738376
	e7 = base.I32_div_u_s(cv-ba, cu)
	if cv == ba {
		goto aK
	}
	cw = e7
	D = ba
aL:
	Fn9357(m, D+16)
	a = m.M
	cx = D + 56
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if e8 == -1 {
		goto aM
	}
	Fn9358(m, cx)
	a = m.M
aM:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e9 != -1 {
		goto aN
	}
	av = *(*int32)(unsafe.Add(a, uint32(D+4)))
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[24]))
	if fa < fb {
		goto aO
	}
	Fn8601(m, av)
	a = m.M
l:
	cA = cw + -1
	if cA != 0 {
		cw = cA
		D = D + 72
		goto aL
	}
aK:
	if H == 0 {
		Y = c
		goto m
	}
	bb = ci * 56
	if as == bb {
		Y = c
		goto m
	}
	if 55 < uint32(as) {
		goto aP
	}
	cB = 8
	if as == 0 {
		Y = cB
		goto m
	}
	Fn12726(m, c)
	a = m.M
	Y = cB
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	fc = base.I32_div_u_s(a9-c, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fc
	cD = 72
	aw = b + cD
	cE = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fd = base.I32_div_u_s(cE-bc, cD)
	if cE == bc {
		goto aQ
	}
	E = bc
	cF = fd
aR:
	Fn9357(m, E+16)
	a = m.M
	cG = E + 56
	fe = *(*int32)(unsafe.Add(a, uint32(cG)))
	if fe == -1 {
		goto aS
	}
	Fn9358(m, cG)
	a = m.M
aS:
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if ff != -1 {
		goto aT
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[24]))
	if fg < fh {
		goto aU
	}
	Fn8601(m, ax)
	a = m.M
n:
	cJ = cF + -1
	if cJ != 0 {
		E = E + 72
		cF = cJ
		goto aR
	}
aQ:
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if fi == 0 {
		goto aV
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn12725(m, fj)
	a = m.M
aV:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if hH != 1 {
		goto aW
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hL
	bd = b + 56
	cK = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if cL == 0 {
		goto aX
	}
	cM = cL
	L = cK + 44
aY:
	Fn9357(m, L+-44)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if fk == -1 {
		goto aZ
	}
	Fn9358(m, L)
	a = m.M
aZ:
	ay = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[24]))
	if fl < fm {
		goto a0
	}
	Fn8601(m, ay)
	a = m.M
z:
	cP = cM + -1
	if cP != 0 {
		cM = cP
		L = L + 56
		goto aY
	}
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fn == 0 {
		goto a1
	}
	Fn12725(m, cK)
	a = m.M
a1:
	goto k
s:
	bT = 72
	am = b + bT
	bU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 34359738368
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int64)(unsafe.Add(a, uint32(am))) = 34359738376
	eB = base.I32_div_u_s(bU-aY, bT)
	if bU == aY {
		goto a2
	}
	bV = eB
	A = aY
a3:
	Fn9357(m, A+16)
	a = m.M
	bW = A + 56
	eC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if eC == -1 {
		goto a4
	}
	Fn9358(m, bW)
	a = m.M
a4:
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if eD != -1 {
		goto a5
	}
	an = *(*int32)(unsafe.Add(a, uint32(A+4)))
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[24]))
	if eE < eF {
		goto a6
	}
	Fn8601(m, an)
	a = m.M
o:
	bZ = bV + -1
	if bZ != 0 {
		bV = bZ
		A = A + 72
		goto a3
	}
a2:
	if H == 0 {
		X = c
		goto p
	}
	aZ = by * 56
	if aj == aZ {
		X = c
		goto p
	}
	if 55 < uint32(aj) {
		goto a7
	}
	b0 = 8
	if aj == 0 {
		X = b0
		goto p
	}
	Fn12726(m, c)
	a = m.M
	X = b0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = by
	eG = base.I32_div_u_s(aX-c, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eG
	b2 = 72
	ao = b + b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eH = base.I32_div_u_s(b3-a0, b2)
	if b3 == a0 {
		goto a8
	}
	B = a0
	b4 = eH
a9:
	Fn9357(m, B+16)
	a = m.M
	b5 = B + 56
	eI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eI == -1 {
		goto ba
	}
	Fn9358(m, b5)
	a = m.M
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if eJ != -1 {
		goto bb
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[24]))
	if eK < eL {
		goto bc
	}
	Fn8601(m, ap)
	a = m.M
q:
	b8 = b4 + -1
	if b8 != 0 {
		B = B + 72
		b4 = b8
		goto a9
	}
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if eM == 0 {
		goto bd
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn12725(m, eN)
	a = m.M
bd:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if d9 != 1 {
		goto be
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hc
	a1 = b + 216
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if ca == 0 {
		goto bf
	}
	cb = ca
	J = b9 + 44
bg:
	Fn9357(m, J+-44)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	if eO == -1 {
		goto bh
	}
	Fn9358(m, J)
	a = m.M
bh:
	aq = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if eP < eQ {
		goto bi
	}
	Fn8601(m, aq)
	a = m.M
A:
	ce = cb + -1
	if ce != 0 {
		cb = ce
		J = J + 56
		goto bg
	}
bf:
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if eR == 0 {
		goto L
	}
	Fn12725(m, b9)
	a = m.M
L:
	a2 = base.I32_wrap_i64(d9)
	eT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch eT {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
		goto g
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	aX = c + bR
	goto s
ac:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	U = bB
	V = base.I32_wrap_i64(d3)
	af = int64(uint64(d3) >> 32)
	goto t
ab:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[24]))
	if ej <= ei {
		goto ay
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bD + 1
bm:
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = aR
	V = ek
	af = gK
	goto t
ad:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = Fn12723(m, t)
	a = m.M
	if aQ == 0 {
		goto az
	}
	if t == 0 {
		goto bn
	}
	base.MemoryCopy(m, aQ, eh, t)
bn:
	U = t
	V = aQ
	af = base.I64_extend_i32_u(t)
	goto t
M:
	k = c + aN
	bI = 72
	bJ = bC + bI
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bH
	base.MemoryCopy(m, b+104, b+216, bI)
	gL = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gP
	aW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	es = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if es == -1 {
		bQ = b + 104 | bz
		goto N
	}
	Fn10261(m, b+216, b+104)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if et != 1 {
		bQ = b + 216 | bz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gT
	if aW == -1 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bL == 0 {
		goto bo
	}
	bM = bL
	I = bK
bp:
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	switch eu {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
f:
	bP = bM + -1
	if bP != 0 {
		bM = bP
		I = I + 16
		goto bp
	}
bo:
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ez == 0 {
		goto O
	}
	Fn12725(m, bK)
	a = m.M
O:
	Fn9357(m, b+376)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gY
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g2
	aX = k
	goto s
ae:
	W = Fn12723(m, 48)
	a = m.M
	if W == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W))) = aP
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = af<<32 | base.I64_extend_i32_u(V)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	bH = 1
	goto M
G:
	er = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aV = er + aS<<4
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = af<<32 | base.I64_extend_i32_u(V)
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aV))) = aP
	bH = aS + 1
	goto M
af:
	aU = bG
	goto ag
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = eq
	m.G0 = z + 16
	goto G
bt:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+164))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(k))) = g8
	*(*int64)(unsafe.Add(a, uint32(k+48))) = g3
	*(*int32)(unsafe.Add(a, uint32(k+44))) = aW
	*(*int32)(unsafe.Add(a, uint32(k+40))) = eA
	bR = aN + 56
	bS = aO + 72
	if bv != bS {
		bB = k
		aN = bR
		aO = bS
		goto aa
	}
	goto bl
N:
	eA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	if aW != -2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	goto bs
br:
	al = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[24]))
	if ex < ey {
		goto bu
	}
	Fn8601(m, al)
	a = m.M
	goto f
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ev == 0 {
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(I+8)))
	Fn12725(m, ew)
	a = m.M
	goto f
bu:
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bO
	if bO != 0 {
		goto f
	}
	Fn2144(m, al)
	a = m.M
	goto f
a5:
	Fn9645(m, A)
	a = m.M
	goto o
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		goto o
	}
	Fn2144(m, an)
	a = m.M
	goto o
a7:
	b1 = Fn12728(m, c, aZ)
	a = m.M
	if b1 == 0 {
		goto aw
	}
	X = b1
	goto p
bb:
	Fn9645(m, B)
	a = m.M
	goto q
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b7
	if b7 != 0 {
		goto q
	}
	Fn2144(m, ap)
	a = m.M
	goto q
be:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eS
	hd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	goto L
bi:
	cc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cd
	if cd != 0 {
		goto A
	}
	Fn2144(m, aq)
	a = m.M
	goto A
bk:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[24]))
	if eW < eX {
		goto bv
	}
	Fn8601(m, ar)
	a = m.M
	goto g
bj:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eU == 0 {
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12726(m, eV)
	a = m.M
	if a2 != 0 {
		goto k
	}
	goto j
bv:
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cf {
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cg
	if cg != 0 {
		goto g
	}
	Fn2144(m, ar)
	a = m.M
	if a2 != 0 {
		goto k
	}
	goto j
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a9 = c + ct
	goto I
bx:
	hC = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hG
	*(*int64)(unsafe.Add(a, uint32(n+48))) = hs
	*(*int32)(unsafe.Add(a, uint32(n+44))) = a8
	*(*int32)(unsafe.Add(a, uint32(n+40))) = e6
	ct = a5 + 56
	if a7 != a3 {
		a5 = ct
		a6 = a6 + 72
		goto aE
	}
	goto bw
J:
	e6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	hs = *(*int64)(unsafe.Add(a, uint32(b)+284))
	ht = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hx
	if a8 != -2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	goto aJ
aI:
	at = *(*int32)(unsafe.Add(a, uint32(K+4)))
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e3 < e4 {
		goto by
	}
	Fn8601(m, at)
	a = m.M
	goto e
aH:
	e1 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if e1 == 0 {
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	Fn12725(m, e2)
	a = m.M
	goto e
by:
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cq
	if cq != 0 {
		goto e
	}
	Fn2144(m, at)
	a = m.M
	goto e
aN:
	Fn9645(m, D)
	a = m.M
	goto l
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cz
	if cz != 0 {
		goto l
	}
	Fn2144(m, av)
	a = m.M
	goto l
aP:
	cC = Fn12728(m, c, bb)
	a = m.M
	if cC == 0 {
		goto av
	}
	Y = cC
	goto m
aT:
	Fn9645(m, E)
	a = m.M
	goto n
aU:
	cH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cI
	if cI != 0 {
		goto n
	}
	Fn2144(m, ax)
	a = m.M
	goto n
aW:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	hM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hM
	goto j
a0:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cO
	if cO != 0 {
		goto z
	}
	Fn2144(m, ay)
	a = m.M
	goto z
aD:
	az = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[24]))
	if fr < fs {
		goto bz
	}
	Fn8601(m, az)
	a = m.M
	goto b
aC:
	fp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if fp == 0 {
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn12726(m, fq)
	a = m.M
	goto b
bz:
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto b
	}
	Fn2144(m, az)
	a = m.M
	goto b
an:
	gE = m.G0
	T = gE - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(T))) = 19580067
	Fn11408(m, b+224)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16963262, T+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fL
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = h5
	if l6 == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if c9 == c8 {
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ea = 32
	aB = b + 112
	w = b + 224
	F = da + 44
	bf = da
	db = c9 * 56
bB:
	dc = *(*int32)(unsafe.Add(a, uint32(F+-44)))
	if dc < 0 {
		goto bC
	}
	dd = 87
bD:
	switch dd + -58 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
r:
	dR = 56
	dS = db + -56
	if dS != 0 {
		F = F + dR
		bf = bf + dR
		db = dS
		goto bB
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if gw != 0 {
		goto bG
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if gx != 0 {
		gy = *(*int32)(unsafe.Add(a, uint32(b)+420))
		Fn12726(m, gy)
		a = m.M
	}
P:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto u
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	if dY != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
	gB = m.G0
	g = gB - 32
	m.G0 = g
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+87)))
	if gD&64 != 0 {
		goto bH
	}
	aI = *(*int32)(unsafe.Add(a, _consts[68]))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad + 1
	if ad == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad
	if ad != 0 {
		goto B
	}
	Fn2144(m, aI)
	a = m.M
B:
	dZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < dZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = dZ + 1
bI:
	aJ = Fn12722(m, 8)
	a = m.M
	if aJ == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d0)
bK:
	im = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = im
	in = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	m.G0 = g + 32
	goto a
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3
	if c3 != 0 {
		goto w
	}
	Fn2144(m, aA)
	a = m.M
	goto w
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c6
	if c6 != 0 {
		goto x
	}
	Fn2144(m, l1)
	a = m.M
	goto x
bL:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fO = *(*int32)(unsafe.Add(a, uint32(F)))
	if fO == -1 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 104
	fP = Fn9375(m, F, b+216)
	a = m.M
	if fP != 0 {
		goto bN
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	df = b + 8
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = 0
	bg = Z + dg
	if dg != 0 {
		goto bO
	}
	p = Z
	q = dh
	r = 0
c:
	if p == bg {
		aD = q
		ab = r
		goto C
	}
	P = bg
bP:
	dm = -1
	dn = P + dm
	bi = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	if dm < bi {
		bj = dn
		v = bi
		goto bQ
	}
	do = P + -2
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	dq = base.I32_extend8_s(dp)
	if dq < -64 {
		goto bR
	}
	dx = do
	dy = dp & 31
bS:
	bj = dx
	v = dy<<6 | bi&63
bQ:
	if uint32(v+-9) < 5 {
		goto h
	}
	if v == 32 {
		goto h
	}
	if uint32(v) < 133 {
		goto d
	}
	dz = int32(uint32(v) >> 8)
	switch dz + -22 {
	case 0:
		goto bT
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto bU
	case 26:
		goto bV
	default:
	}
	if dz != 0 {
		goto d
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(v&255)+uint32(_consts[70]))))
	if fY&1 == 0 {
		goto d
	}
h:
	if p != bj {
		P = bj
		goto bP
	}
	aD = q
	ab = r
C:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = aD - ab
	*(*int32)(unsafe.Add(a, uint32(df))) = Z + ab
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(int32(4606))<<(uint(ea)%64) | base.I64_extend_i32_u(b+376)
	Fn8591(m, b+176, 16780185, b+216)
	a = m.M
	if fQ != 0 {
		Fn12726(m, Z)
		a = m.M
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h7
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fZ
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(int32(4645))<<(uint(ea)%64) | base.I64_extend_i32_u(b+72)
	Fn8591(m, b+216, 16780776, b+376)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	dA = 0
	ac = Fn3050(m, 19765748, 8, 1, dA, dA)
	a = m.M
	if ac == 0 {
		goto bX
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if -1 < bl {
		goto bY
	}
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, f2, 16907809)
	a = m.M
	y = f1
D:
	if y == 0 {
		goto bZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if f6 != 0 {
		Fn12726(m, bk)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f0
	bm = Fn873(m, ac, b+216, -2147483646, 0)
	a = m.M
	if bm != 0 {
		goto R
	}
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[2]))
	dC = f8 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = f7
	if aE == 0 {
		goto b0
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ga = *(*int32)(unsafe.Add(a, _consts[38]))
	if ga == 2 {
		goto b1
	}
	gb = 0
	gc = m.G0
	Q = gc - 16
	m.G0 = Q
	dD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = gb
	dE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 431
	gd = *(*int32)(unsafe.Add(a, _consts[38]))
	if gd != 2 {
		goto b2
	}
	Fn4273(m, dE)
	a = m.M
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dD
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if gf == ge {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = Q + 16
b1:
	gg = *(*int32)(unsafe.Add(a, _consts[39]))
	if f9 == gg {
		goto b3
	}
	dF = 0
	gh = m.G0
	dG = 48
	e = gh - dG
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dF)
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(gi)
	Fn11411(m, e+36, e+47)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = ib
	m.G0 = e + dG
	ic = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ig
R:
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto T
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto T
	}
	Fn2144(m, y)
	a = m.M
T:
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto U
	}
	Fn2144(m, ac)
	a = m.M
U:
	if bm != 0 {
		goto b4
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(aB))) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Fn8937(m, b+104)
	a = m.M
b5:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gu < 1 {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12726(m, gv)
	a = m.M
	goto r
bF:
	de = F + -36
	fN = *(*int32)(unsafe.Add(a, uint32(de)))
	if fN == 0 {
		goto r
	}
	aC = de
	goto Q
bE:
	fM = *(*int32)(unsafe.Add(a, uint32(F+-36)))
	if fM == 0 {
		goto r
	}
	aC = bf + 8
	goto Q
bC:
	dd = dc ^ -2147483648
	goto bD
b3:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	R = b + 376
	aF = Fn12722(m, 8)
	a = m.M
	if aF != 0 {
		goto b6
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	gj = m.G0
	s = gj - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(s))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 431
	eb = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eb)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eb)%64) | base.I64_extend_i32_u(s)
	Fn8594(m, 16780435, s+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 28
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19583501
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	goto bW
bO:
	o = Z
	u = dh
b7:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if aa <= -1 {
		goto b8
	}
	f = o + 1
	i = aa & 255
E:
	x = f - o + u
	if uint32(i+-9) < 5 {
		goto i
	}
	if i == 32 {
		goto i
	}
	if uint32(i) < 133 {
		p = f
		q = x
		r = u
		goto c
	}
	dk = int32(uint32(i) >> 8)
	switch dk + -22 {
	case 0:
		goto b9
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		p = f
		q = x
		r = u
		goto c
	case 10:
		goto ca
	case 26:
		goto cb
	default:
	}
	if dk != 0 {
		p = f
		q = x
		r = u
		goto c
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[70]))))
	if fU&1 == 0 {
		p = f
		q = x
		r = u
		goto c
	}
i:
	if f != bg {
		o = f
		u = x
		goto b7
	}
	dl = 0
	aD = dl
	ab = dl
	goto C
b8:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	di = fR & 63
	bh = aa & 31
	if !(4294967263 < uint32(aa)) {
		f = o + 2
		i = bh<<6 | di
		goto E
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dj = di<<6 | fS&63
	if !(4294967280 <= uint32(aa)) {
		f = o + 3
		i = dj | bh<<12
		goto E
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	f = o + 4
	i = dj<<6 | fT&63 | bh<<18&1835008
	goto E
ca:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[70]))))
	if fV&2 == 0 {
		p = f
		q = x
		r = u
		goto c
	}
	goto i
cb:
	if i != 12288 {
		p = f
		q = x
		r = u
		goto c
	}
	goto i
b9:
	if i != 5760 {
		p = f
		q = x
		r = u
		goto c
	}
	goto i
cc:
	aD = q - p + P
	ab = r
	goto C
bR:
	dr = P + -3
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	dt = base.I32_extend8_s(ds)
	if dt < -64 {
		goto cd
	}
	dv = dr
	dw = ds & 15
ce:
	dx = dv
	dy = dw<<6 | dq&63
	goto bS
cd:
	du = P + -4
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	dv = du
	dw = fW&7<<6 | dt&63
	goto ce
d:
	goto cc
bU:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(v&255)+uint32(_consts[70]))))
	if fX&2 != 0 {
		goto h
	}
	goto d
bV:
	if v == 12288 {
		goto h
	}
	goto d
bT:
	if v == 5760 {
		goto h
	}
	goto d
bY:
	if bk != 0 {
		dB = 0
		f3 = Fn3050(m, bk, bl, 1, dB, dB)
		a = m.M
		y = f3
		goto D
	}
	if bl == 0 {
		y = 20275416
		goto D
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, f5, 16907861)
	a = m.M
	y = f4
	goto D
b2:
	Fn11406(m, Q+4)
	a = m.M
	goto S
b6:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aF))) = 19765396
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(dH)
	goto R
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	Fn8937(m, b+104)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	dM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= dM {
		dN = bn
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dM + 1
	gk = *(*int32)(unsafe.Add(a, uint32(aC)))
	dN = gk
cf:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+424))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bo != gl {
		goto V
	}
	aG = b + 416
	gm = m.G0
	G = gm - 16
	m.G0 = G
	bp = 4
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	gn = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dP = dO << 1
	if uint32(bp) < uint32(dP) {
		goto cg
	}
	bq = bp
ch:
	dQ = 4
	Fn11412(m, G+bp, dO, gn, bq, dQ, dQ)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if gp != 1 {
		goto ci
	}
	gq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, gq, gr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(gt+bo<<2))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bo + 1
	goto b5
cg:
	bq = dP
	goto ch
ci:
	gs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gs
	m.G0 = G + 16
	goto V
bG:
	S = Fn12723(m, 20)
	a = m.M
	if S == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(S))) = 19583529
	il = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = il
	gz = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gz
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 19583560
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(br)
	gA = Fn10264(m, b+216)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(dT)
	dU = d + 28
	aH = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = gA
	if aH == br {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		goto F
	}
	Fn2144(m, aH)
	a = m.M
F:
	goto P
bJ:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn8565(m, g, d)
	a = m.M
	goto bK
ak:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8565(m, h, d)
	a = m.M
	goto al
}
func Fn10512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, eW, b, b5, b6, bu, f, b7, b8, eX, eY, aG, eZ, aH, aI, bv int32
	var b9, y, ca, e0, bw, bx, by, bz, cb, bA, cc, cd, e1, bB, e2, e3 int32
	var bC, bD, e4, e5, ce, e6, e7, e8, v, cf, e9, fa, fb, fc, bE, bF int32
	var bG, bH, cg, ch, fd, aJ, ci, fe, ff, fg, fh, aK, aL, aM, aN, cj int32
	var ck, fi, fj, cl, cm, cn, fk, n, z, G, al, g, fl, aO, co, cp int32
	var cq, fm, fn, cr, am, fo, H, cs, fp, ct, cu, cv, fq, cw, fr, fs int32
	var ft, fu, fv, j, fw, fx, cx, aP, fy, fz, fA, fB, I, cy, cz, fC int32
	var fD, fE, fF, aQ, cA, fG, cB, h, fH, J, aR, cC, aS, fI, K, cD int32
	var fJ, L, an, N, aT, fK, fL, fM, cE, cF, fN, aU, cG, cH, fO, fP int32
	var cI, cJ, aV, fQ, cK, bI, fR, w, bJ, fS, fT, cL, fU, fV, fW, cM int32
	var fX, fY, fZ, f0, ao, cN, cO, f1, bK, aW, f2, f3, f4, cP, f5, f6 int32
	var f7, aX, k, f8, ap, cQ, cR, f9, bL, cS, ga, gb, gc, gd, A, bM int32
	var ge, O, P, gf, gg, gh, gi, aq, cT, aY, gj, gk, gl, cU, cV, aZ int32
	var cW, cX, gm, cY, gn, cZ, bN, c0, gp, c1, gq, c2, gr, ar, gs, o int32
	var bO, c3, c4, gt, p, a0, as, gu, gv, c5, a1, gw, gx, gy, gz, Q int32
	var c6, c7, gA, gB, gC, gD, a2, c8, gE, c9, i, gF, R, a3, da, a4 int32
	var S, gG, T, db, a5, gH, gI, gJ, a6, dc, dd, de, df, gK, gL, gM int32
	var dg, gN, x, bP, gO, gP, dh, gQ, gR, gS, di, gT, gU, gV, gW, at int32
	var U, gX, B, dj, dk, gY, gZ, g0, a7, l, g1, au, dl, dm, g2, bQ int32
	var dn, g3, g4, g5, g6, C, bR, g7, V, W, g8, g9, ha, hb, av, do int32
	var a8, hc, hd, he, dp, dq, a9, dr, ds, hf, dt, hg, bS, du, hh, dv int32
	var hi, hj, aw, hk, q, bT, dw, dx, hl, r, ba, ax, hm, bU, bb, hn int32
	var ho, hp, X, bc, dy, Y, hq, Z, dz, bd, hr, hs, ht, be, dA, dB int32
	var dC, dD, hu, hv, hw, dE, dF, hx, c, dG, dH, dI, hy, hz, hA, hB int32
	var D, bV, hC, aa, ab, hD, hE, hF, hG, ay, dJ, bf, hH, hI, hJ, dK int32
	var dL, bg, dM, dN, hK, dO, hL, bW, dP, hM, dQ, hN, hO, az, hP, s int32
	var bX, dR, dS, bh, aA, hQ, bY, bi, hR, hS, hT, ac, bj, dT, ad, hU int32
	var ae, dU, bk, hV, hW, hX, bl, dV, dW, dX, dY, hY, hZ, h0, dZ, d0 int32
	var h1, d, d1, d2, d3, h2, h3, h4, h5, E, bZ, h6, af, ag, h7, h8 int32
	var h9, ia, aB, d4, bm, ib, ic, id, d5, d6, bn, d7, d8, ie, d9, ig int32
	var b0, ea, ih, eb, ii, ij, aC, ik, t, b1, ec, ed, bo, ah, il, ai int32
	var aD, bp, im, in, io, ip, bq, ee, ef, iq, ir, is, eg, eh, it, e int32
	var ei, ej, ek, iu, iv, iw, ix, F, b2, iy, aj, ak, iz, iA, iB, iC int32
	var aE, el, br, iD, iE, iF, em, en, bs, eo, ep, iG, eq, iH, b3, er int32
	var iI, es, iJ, iK, aF, iL, u, b4, et, eu, ev, ew int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ex int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, ey, ez, eA, eB, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, eC, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int64
	var ke, eD, eE, eF, eG, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int64
	var eH, eI, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var eJ, eK, eL, eM, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, eN int64
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int64
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, eO, eP int64
	var eQ, eR, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6 int64
	var l7, l8, eS, eT, eU, eV, l9, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj int64
	var mk, ml float64
	_, _, _, _, _ = fv, ga, gb, g3, g4
	bt = 0
	eW = m.G0
	b = eW - 448
	m.G0 = b
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 < bt {
		goto Z
	}
	b6 = 3
aa:
	switch b6 + -2 {
	case 0, 1, 3:
		goto ab
	case 2:
		goto ac
	default:
	}
	bu = Fn12723(m, 72)
	a = m.M
	if bu == 0 {
		goto ad
	}
	f = b + 328
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b7 < 0 {
		goto ae
	}
	b8 = 3
af:
	switch b8 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
b:
	cd = b + 368
	Fn10560(m, cd, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -1
	e1 = 0
	iN = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iN
	iO = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iO
	iP = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iR
	base.MemoryCopy(m, bu, cd, int32(72))
	cl = bu
	cm = e1
	cn = 1
an:
	aO = cl
	co = cm
	cp = cn
	cq = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cp
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i3
	fm = int32(uint32(aO) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(fm)
	fn = int32(uint32(aO) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(fn)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
d:
	m.G0 = b + 448
	return
f:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am == 0 {
		goto e
	}
	fo = m.G0
	H = fo - 16
	m.G0 = H
	cs = Fn524(m, g, am, 12)
	a = m.M
	if cs != 20199428 {
		j = cs
		goto ap
	}
	fp = 0
	ct = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < ct {
		goto C
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = cu
	if cu != 0 {
		goto C
	}
	Fn2144(m, 20199428)
	a = m.M
C:
	cv = 4
	fq = *(*int32)(unsafe.Add(a, uint32(am+cv)))
	cw = 12
	fr = *(*int32)(unsafe.Add(a, uint32(fq+cw)))
	fs = *(*int32)(unsafe.Add(a, uint32(g+cv)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+cw)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fr
	fu = *(*int32)(unsafe.Add(a, _consts[10]))
	fv = Fn4103(m, fu, 17045799, H)
	a = m.M
	j = fp
ap:
	m.G0 = H + 16
	if j != 0 {
		goto aq
	}
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = fx + 88
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fw
	if aP == 0 {
		goto ar
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fz = *(*int32)(unsafe.Add(a, _consts[38]))
	if fz == 2 {
		goto as
	}
	fA = 0
	fB = m.G0
	I = fB - 16
	m.G0 = I
	cy = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fA
	cz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b + 447
	fC = *(*int32)(unsafe.Add(a, _consts[38]))
	if fC != 2 {
		goto at
	}
	Fn4273(m, cz)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cy
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fE == fD {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = I + 16
as:
	fF = *(*int32)(unsafe.Add(a, _consts[39]))
	if fy == fF {
		goto au
	}
	aQ = b + 256
	cA = 0
	fG = m.G0
	cB = 48
	h = fG - cB
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cA)
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(fH)
	Fn11411(m, h+36, h+47)
	a = m.M
	i4 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = i7
	m.G0 = h + cB
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aS = b + 256
	i8 = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jf
	fI = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fI
a:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cr)
	goto f
aw:
	if z&255 != 0 {
		goto f
	}
	cr = 0
	goto E
c:
	if G != -1 {
		aO = z
		co = G
		cp = al
		cq = g
		goto ao
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch fl {
	default:
		goto f
	case 1:
		goto aw
	case 2:
		cr = z
		goto E
	}
ax:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fk = m.G0
	n = fk - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 447
	ex = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ex)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ex)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10563(m, b+368, l2)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if fd != 0 {
		goto az
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn10585(m, b+328, aJ, l2)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ci == -1 {
		goto aA
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iX
	fe = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aK = ff
	aL = ci
	aM = fe
	aN = fg
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		z = aK
		G = aL
		al = aM
		g = aN
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ck
	if ck != 0 {
		z = aK
		G = aL
		al = aM
		g = aN
		goto c
	}
	Fn2144(m, aJ)
	a = m.M
	z = aK
	G = aL
	al = aM
	g = aN
	goto c
ac:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 328
	ml = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	e2 = Fn9185(m, b+368, ml, bB, bB)
	a = m.M
	if e2 != 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if -1 < bD {
		goto aC
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, e5, 16907809)
	a = m.M
	v = e4
g:
	if v == 0 {
		goto ax
	}
	Fn10585(m, b+368, v, l2)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cf == -1 {
		goto aD
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iU
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+376))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bE = fa
	bF = cf
	bG = e9
	bH = fb
aE:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto F
	}
	Fn2144(m, v)
	a = m.M
F:
	if e3 == 0 {
		z = bE
		G = bF
		al = bG
		g = bH
		goto c
	}
	Fn12726(m, bC)
	a = m.M
	z = bE
	G = bF
	al = bG
	g = bH
	goto c
Z:
	b6 = b5 ^ -2147483648
	goto aa
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bz
	goto b
G:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8633(m, 4, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cc + 1
	if cc < 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	goto b
al:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cb + 1
	if 0 <= cb {
		goto aF
	}
	goto G
ak:
	b9 = -1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e0 != b9 {
		goto aI
	}
	bx = ca
	by = b9
H:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	mk = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = mk
	goto b
ai:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto aJ
	}
	bv = 4
I:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = iM
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(eX)
	goto b
ae:
	b8 = b7 ^ -2147483648
	goto af
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = aG << 2
	aI = Fn12722(m, aH)
	a = m.M
	if aI == 0 {
		goto aH
	}
	if aH == 0 {
		bv = aI
		goto I
	}
	base.MemoryCopy(m, aI, eZ, aH)
	bv = aI
	goto I
aI:
	if y == 0 {
		bx = 1
		by = 0
		goto H
	}
	bw = Fn12722(m, y)
	a = m.M
	if bw == 0 {
		goto aG
	}
	if y == 0 {
		goto aK
	}
	base.MemoryCopy(m, bw, ca, y)
aK:
	bx = bw
	by = y
	goto H
aC:
	if bC != 0 {
		ce = 0
		e6 = Fn3050(m, bC, bD, 1, ce, ce)
		a = m.M
		v = e6
		goto g
	}
	if bD == 0 {
		v = 20275416
		goto g
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, e8, 16907861)
	a = m.M
	v = e7
	goto g
aD:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bE = 1
	bF = -1
	bG = bt
	bH = fc
	goto aE
az:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i0
	fi = *(*int32)(unsafe.Add(a, uint32(b)+380))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+376))
	cl = fj
	cm = 1
	cn = fi
	goto an
aA:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aK = 1
	aL = -1
	aM = bt
	aN = fh
	goto aB
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 == 0 {
		goto J
	}
	as = Fn2159(m, g, a0, 1)
	a = m.M
	if as != 0 {
		goto aL
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = gv + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = gu
	if a1 == 0 {
		goto aM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gx = *(*int32)(unsafe.Add(a, _consts[38]))
	if gx == 2 {
		goto aN
	}
	gy = 0
	gz = m.G0
	Q = gz - 16
	m.G0 = Q
	c6 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = gy
	c7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 447
	gA = *(*int32)(unsafe.Add(a, _consts[38]))
	if gA != 2 {
		goto aO
	}
	Fn4273(m, c7)
	a = m.M
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = c6
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if gC == gB {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = Q + 16
aN:
	gD = *(*int32)(unsafe.Add(a, _consts[39]))
	if gw == gD {
		goto aP
	}
	a2 = b + 296
	c8 = 0
	gE = m.G0
	c9 = 48
	i = gE - c9
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(c8)
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(gF)
	Fn11411(m, i+36, i+47)
	a = m.M
	jM = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(a2))) = jP
	m.G0 = i + c9
aQ:
	a4 = b + 296
	jQ = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jT
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = j5
	gL = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gL
	goto a
aS:
	gt = m.G0
	p = gt - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 447
	eC = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eC)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eC)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8570(m, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	K = b + 16
	cD = 0
	fJ = m.G0
	L = fJ - 48
	m.G0 = L
	an = Fn1648(m, cD)
	a = m.M
	if an == cD {
		goto aT
	}
	N = Fn2159(m, j, an, 2)
	a = m.M
	if N != 0 {
		goto L
	}
	aT = Fn4125(m)
	a = m.M
	if aT == 0 {
		goto aU
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fL = *(*int32)(unsafe.Add(a, _consts[38]))
	if fL == 2 {
		goto aV
	}
	Fn8564(m, L+47)
	a = m.M
aV:
	fM = *(*int32)(unsafe.Add(a, _consts[39]))
	if fK == fM {
		goto aW
	}
	Fn8565(m, L+8, aT)
	a = m.M
L:
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cF
	if cF != 0 {
		goto M
	}
	Fn2144(m, an)
	a = m.M
M:
	if N != 0 {
		goto aX
	}
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(fN)
	aU = L + 8
	jg = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = jj
h:
	m.G0 = L + 48
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if fO != 1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jr
	fP = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fP
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
ar:
	J = b + 256
	aR = Fn12722(m, 8)
	a = m.M
	if aR != 0 {
		goto aZ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn11406(m, I+4)
	a = m.M
	goto D
aZ:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aR))) = 19765396
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cC)
	goto av
aW:
	Fn8570(m, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8566(m, L+8)
	a = m.M
	goto L
aT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8981(m, K, N)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto h
	}
	Fn2144(m, N)
	a = m.M
	goto h
aY:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if fQ != 0 {
		goto a0
	}
	if 1073741823 < aV {
		goto N
	}
	cK = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto N
	}
	Fn2144(m, j)
	a = m.M
N:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	fR = m.G0
	w = fR - 16
	m.G0 = w
	bJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if bI < bJ {
		goto a1
	}
	if bJ == -1 {
		goto a2
	}
	fS = Fn4712(m)
	a = m.M
	fT = 0
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if fS == fT {
		goto a3
	}
	if cL&255 == 3 {
		goto a4
	}
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+14)) = uint8(fU)
	Fn11401(m, w+14)
	a = m.M
a4:
	fV = Fn4710(m)
	a = m.M
	if fV != 0 {
		goto a5
	}
a6:
	f0 = Fn11403(m)
	a = m.M
	ao = f0
i:
	m.G0 = w + 16
	cN = Fn2152(m, am)
	a = m.M
	if cN != 0 {
		goto a7
	}
	cO = b + 376
	f1 = m.G0
	bK = f1 - 16
	m.G0 = bK
	aW = Fn4125(m)
	a = m.M
	if aW == 0 {
		goto a8
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	f3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if f3 == 2 {
		goto a9
	}
	Fn8564(m, bK+15)
	a = m.M
a9:
	f4 = *(*int32)(unsafe.Add(a, _consts[39]))
	if f2 == f4 {
		goto ba
	}
	Fn8565(m, cO, aW)
	a = m.M
bb:
	m.G0 = bK + 16
	js = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jv
	cP = 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cP
	f5 = Fn8801(m, am, b+328, b, 19618064)
	a = m.M
	if ao == 2 {
		goto bd
	}
	f6 = 0
	f7 = m.G0
	aX = f7 - 16
	m.G0 = aX
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	if k == f6 {
		goto be
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if k != f8 {
		goto bf
	}
	ap = k + 100
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	Fn4760(m, k)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f9 + -1
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = bL
	*(*int32)(unsafe.Add(a, _consts[6])) = bL
	Fn4763(m, k, 1, bL)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if k != cS+114856 {
		goto bh
	}
	base.MemoryCopy(m, k, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(cS+3700))) = k
j:
	m.G0 = aX + 16
bd:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = gc + -1
	if f5 != 0 {
		goto aS
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gd
	jw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19581032
	A = b + 368
	bM = b + 328
	ge = m.G0
	O = ge - 48
	m.G0 = O
	P = Fn1776(m)
	a = m.M
	if P == 0 {
		goto bi
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(bM)))
	gi = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aq = Fn3049(m, gh, gi)
	a = m.M
	if aq == 0 {
		goto bj
	}
	cT = Fn1807(m, P, aq, gg)
	a = m.M
	if -1 < cT {
		goto k
	}
	aY = Fn4125(m)
	a = m.M
	if aY == 0 {
		goto bk
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gk = *(*int32)(unsafe.Add(a, _consts[38]))
	if gk == 2 {
		goto bl
	}
	Fn8564(m, O+47)
	a = m.M
bl:
	gl = *(*int32)(unsafe.Add(a, _consts[39]))
	if gj != gl {
		goto bm
	}
	Fn8570(m, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gr
	jF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483625
	ar = b + 328
	gs = m.G0
	o = gs - 96
	m.G0 = o
	bO = Fn12722(m, 72)
	a = m.M
	if bO != 0 {
		goto bo
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if 1073741823 < aV {
		goto e
	}
	c2 = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
	goto e
a5:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if cL&255 == 3 {
		goto a6
	}
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(fY)
	Fn11402(m, w+15)
	a = m.M
	fZ = Fn11403(m)
	a = m.M
	ao = fZ
	goto i
a2:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, w, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bJ + 1
	cM = 2
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fX == fW {
		ao = cM
		goto i
	}
	Fn8563(m)
	a = m.M
	ao = cM
	goto i
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cN
	cP = bI
	goto bc
ba:
	Fn8570(m, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8566(m, cO)
	a = m.M
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(aX))) = k
	Fn4738(m, 16915629, 16901368, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if ao != 1 {
		goto j
	}
	ga = Fn4272(m)
	a = m.M
	goto j
bh:
	Fn2361(m, k)
	a = m.M
	goto j
bp:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if gm == 0 {
		goto bn
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eB
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eB
	jB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eA
	jC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ez
	jD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ey
	jE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jE
	gn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gn
	cZ = b + 216
	bN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if bN < 0 {
		goto bq
	}
	c0 = cY
br:
	switch c0 {
	case 0, 2:
		goto l
	case 1:
		goto bs
	default:
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if gp == 0 {
		goto l
	}
	c1 = b + 224
bt:
	gq = *(*int32)(unsafe.Add(a, uint32(c1)))
	Fn12725(m, gq)
	a = m.M
l:
	goto a
bj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto O
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		goto O
	}
	Fn2144(m, aq)
	a = m.M
O:
	if -1 < cT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aZ = O + 8
	jx = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = jA
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	if cX != 0 {
		goto m
	}
	Fn2144(m, P)
	a = m.M
m:
	m.G0 = O + 48
	goto bp
bm:
	Fn8565(m, O+8, aY)
	a = m.M
	goto k
bk:
	Fn8566(m, O+8)
	a = m.M
	goto k
bu:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	goto m
bs:
	if bN == 0 {
		goto l
	}
	c1 = b + 220
	goto bt
bq:
	c0 = bN ^ -2147483648
	goto br
bo:
	c3 = o + 80
	Fn10559(m, c3, l2)
	a = m.M
	c4 = o + 8
	Fn10560(m, c4, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = -1
	jH = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(ar)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = jL
	base.MemoryCopy(m, bO, c4, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 96
	goto a
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba == 0 {
		goto P
	}
	ax = Fn2159(m, g, ba, 0)
	a = m.M
	if ax != 0 {
		goto bv
	}
	hm = m.G0
	bU = hm - 16
	m.G0 = bU
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		eI = 0
		goto bw
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ho = *(*int32)(unsafe.Add(a, _consts[38]))
	if ho == 2 {
		goto bx
	}
	Fn8564(m, bU+15)
	a = m.M
bx:
	hp = *(*int32)(unsafe.Add(a, _consts[39]))
	if hn == hp {
		goto by
	}
	Fn8565(m, b+376, bb)
	a = m.M
	eI = 1
bw:
	*(*int64)(unsafe.Add(a, uint32(b+368))) = eI
	m.G0 = bU + 16
	kq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if kq != 1 {
		goto bz
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
bA:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ky
bB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	kD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kK
	hv = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hv
	goto a
bC:
	hl = m.G0
	r = hl - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 447
	eH = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eH)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eH)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8570(m, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if gM != 0 {
		goto J
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	gN = m.G0
	x = gN - 16
	m.G0 = x
	bP = *(*int32)(unsafe.Add(a, _consts[24]))
	if dg < bP {
		goto bE
	}
	if bP == -1 {
		goto bF
	}
	gO = Fn4712(m)
	a = m.M
	gP = 0
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if gO == gP {
		goto bG
	}
	if dh&255 == 3 {
		goto bH
	}
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(gQ)
	Fn11401(m, x+14)
	a = m.M
bH:
	gR = Fn4710(m)
	a = m.M
	if gR != 0 {
		goto bI
	}
bJ:
	gW = Fn11403(m)
	a = m.M
	at = gW
n:
	m.G0 = x + 16
	U = b + 368
	gX = m.G0
	B = gX - 48
	m.G0 = B
	dj = Fn2152(m, a0)
	a = m.M
	if dj != 0 {
		goto bK
	}
	Fn8616(m, B+16)
	a = m.M
	j6 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = j9
	dk = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(U))) = dk
	m.G0 = B + 48
	gY = Fn8801(m, a0, b+368, b+216, 19618064)
	a = m.M
	if at == 2 {
		goto bM
	}
	gZ = 0
	g0 = m.G0
	a7 = g0 - 16
	m.G0 = a7
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	if l == gZ {
		goto bN
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != g1 {
		goto bO
	}
	au = l + 100
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	Fn4760(m, l)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = g2 + -1
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = bQ
	*(*int32)(unsafe.Add(a, _consts[6])) = bQ
	Fn4763(m, l, 1, bQ)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if l != dn+114856 {
		goto bQ
	}
	base.MemoryCopy(m, l, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(dn+3700))) = l
o:
	m.G0 = a7 + 16
bM:
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = g5 + -1
	if gY != 0 {
		goto bC
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g6
	ka = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ka
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19949790
	C = b + 368
	bR = b + 216
	g7 = m.G0
	V = g7 - 48
	m.G0 = V
	W = Fn1776(m)
	a = m.M
	if W == 0 {
		goto bR
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(bR)))
	hb = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	av = Fn3049(m, ha, hb)
	a = m.M
	if av == 0 {
		goto bS
	}
	do = Fn1807(m, W, av, g9)
	a = m.M
	if -1 < do {
		goto p
	}
	a8 = Fn4125(m)
	a = m.M
	if a8 == 0 {
		goto bT
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hd = *(*int32)(unsafe.Add(a, _consts[38]))
	if hd == 2 {
		goto bU
	}
	Fn8564(m, V+47)
	a = m.M
bU:
	he = *(*int32)(unsafe.Add(a, _consts[39]))
	if hc != he {
		goto bV
	}
	Fn8570(m, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	S = b + 56
	gG = m.G0
	T = gG - 48
	m.G0 = T
	db = Fn2163(m, as)
	a = m.M
	if -1 < db {
		goto bW
	}
	a5 = Fn4125(m)
	a = m.M
	if a5 == 0 {
		goto bX
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gI = *(*int32)(unsafe.Add(a, _consts[38]))
	if gI == 2 {
		goto bY
	}
	Fn8564(m, T+47)
	a = m.M
bY:
	gJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if gH == gJ {
		goto bZ
	}
	Fn8565(m, T+8, a5)
	a = m.M
b0:
	a6 = T + 8
	jU = *(*int64)(unsafe.Add(a, uint32(a6)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = jX
	dd = 1
b1:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dd)
	m.G0 = T + 48
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		goto Q
	}
	Fn2144(m, as)
	a = m.M
Q:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if gK == 0 {
		goto bD
	}
	goto aR
aM:
	R = b + 296
	a3 = Fn12722(m, 8)
	a = m.M
	if a3 != 0 {
		goto b2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn11406(m, Q+4)
	a = m.M
	goto K
b2:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a3))) = 19765396
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(da)
	goto aQ
bZ:
	Fn8570(m, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(base.B2i32(db != dc))
	dd = dc
	goto b1
bX:
	Fn8566(m, T+8)
	a = m.M
	goto b0
bI:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	if dh&255 == 3 {
		goto bJ
	}
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(gU)
	Fn11402(m, x+15)
	a = m.M
	gV = Fn11403(m)
	a = m.M
	at = gV
	goto n
bF:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, x, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bP + 1
	di = 2
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if gT == gS {
		at = di
		goto n
	}
	Fn8563(m)
	a = m.M
	at = di
	goto n
bK:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dj
	dk = 0
	goto bL
bO:
	*(*int32)(unsafe.Add(a, uint32(a7))) = l
	Fn4738(m, 16915629, 16901368, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if at != 1 {
		goto o
	}
	g3 = Fn4272(m)
	a = m.M
	goto o
bQ:
	Fn2361(m, l)
	a = m.M
	goto o
b3:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hf != 1 {
		goto b4
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eG
	kf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eF
	kg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eE
	kh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eD
	ki = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ki
	hg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hg
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	if bS < 0 {
		goto b5
	}
	du = dt
b6:
	switch du {
	case 0, 2:
		goto q
	case 1:
		goto b7
	default:
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hh == 0 {
		goto q
	}
	dv = b + 8
b8:
	hi = *(*int32)(unsafe.Add(a, uint32(dv)))
	Fn12725(m, hi)
	a = m.M
q:
	goto a
bS:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		goto R
	}
	Fn2144(m, av)
	a = m.M
R:
	if -1 < do {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	a9 = V + 8
	kb = *(*int64)(unsafe.Add(a, uint32(a9)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ke
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto r
	}
	Fn2144(m, W)
	a = m.M
r:
	m.G0 = V + 48
	goto b3
bV:
	Fn8565(m, V+8, a8)
	a = m.M
	goto p
bT:
	Fn8566(m, V+8)
	a = m.M
	goto p
b9:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	goto r
b4:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hj
	kj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483626
	aw = b + 328
	hk = m.G0
	q = hk - 96
	m.G0 = q
	bT = Fn12722(m, 72)
	a = m.M
	if bT != 0 {
		goto ca
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if bS == 0 {
		goto q
	}
	dv = b + 4
	goto b8
b5:
	du = bS ^ -2147483648
	goto b6
ca:
	dw = q + 80
	Fn10559(m, dw, l2)
	a = m.M
	dx = q + 8
	Fn10560(m, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = -1
	kl = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(aw)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = kp
	base.MemoryCopy(m, bT, dx, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = q + 96
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bh == 0 {
		goto S
	}
	aA = Fn2159(m, g, bh, 5)
	a = m.M
	if aA != 0 {
		goto cb
	}
	hQ = m.G0
	bY = hQ - 16
	m.G0 = bY
	bi = Fn4125(m)
	a = m.M
	if bi == 0 {
		eN = 0
		goto cc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hS = *(*int32)(unsafe.Add(a, _consts[38]))
	if hS == 2 {
		goto cd
	}
	Fn8564(m, bY+15)
	a = m.M
cd:
	hT = *(*int32)(unsafe.Add(a, _consts[39]))
	if hR == hT {
		goto ce
	}
	Fn8565(m, b+376, bi)
	a = m.M
	eN = 1
cc:
	*(*int64)(unsafe.Add(a, uint32(b+368))) = eN
	m.G0 = bY + 16
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if k5 != 1 {
		goto cf
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k9
cg:
	la = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ld
ch:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	li = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lp
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hZ
	goto a
ci:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if hw != 0 {
		goto P
	}
	dE = b | 4
	dF = 0
	hx = m.G0
	c = hx - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	dG = Fn8818(m)
	a = m.M
	dH = Fn2152(m, ba)
	a = m.M
	if dH != 0 {
		goto cj
	}
	Fn8616(m, c+72)
	a = m.M
	kL = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kO
	dI = 1
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dI
	hy = Fn8801(m, ba, c+24, c+12, 19618064)
	a = m.M
	if dG == 2 {
		goto cl
	}
	Fn4821(m, dG)
	a = m.M
cl:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = hA + -1
	if hy == hz {
		goto cm
	}
	Fn8600(m, 20089860, 55, c+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Y = b + 96
	hq = m.G0
	Z = hq - 48
	m.G0 = Z
	dz = Fn2163(m, ax)
	a = m.M
	if -1 < dz {
		goto cn
	}
	bd = Fn4125(m)
	a = m.M
	if bd == 0 {
		goto co
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hs = *(*int32)(unsafe.Add(a, _consts[38]))
	if hs == 2 {
		goto cp
	}
	Fn8564(m, Z+47)
	a = m.M
cp:
	ht = *(*int32)(unsafe.Add(a, _consts[39]))
	if hr == ht {
		goto cq
	}
	Fn8565(m, Z+8, bd)
	a = m.M
cr:
	be = Z + 8
	kz = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = kC
	dB = 1
cs:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dB)
	m.G0 = Z + 48
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto T
	}
	Fn2144(m, ax)
	a = m.M
T:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if hu == 0 {
		goto ci
	}
	goto bB
by:
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	X = b + 328
	bc = Fn12722(m, 8)
	a = m.M
	if bc != 0 {
		goto ct
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	goto bA
ct:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bc))) = 19765396
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(dy)
	goto cu
cq:
	Fn8570(m, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(base.B2i32(dz != dA))
	dB = dA
	goto cs
co:
	Fn8566(m, Z+8)
	a = m.M
	goto cr
cv:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19938421
	D = b + 368
	bV = b + 216
	hC = m.G0
	aa = hC - 48
	m.G0 = aa
	ab = Fn1776(m)
	a = m.M
	if ab == 0 {
		goto cw
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(bV)))
	hG = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ay = Fn3049(m, hF, hG)
	a = m.M
	if ay == 0 {
		goto cx
	}
	dJ = Fn1807(m, ab, ay, hE)
	a = m.M
	if -1 < dJ {
		goto s
	}
	bf = Fn4125(m)
	a = m.M
	if bf == 0 {
		goto cy
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hI = *(*int32)(unsafe.Add(a, _consts[38]))
	if hI == 2 {
		goto cz
	}
	Fn8564(m, aa+47)
	a = m.M
cz:
	hJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if hH != hJ {
		goto cA
	}
	Fn8570(m, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dH
	dI = dF
	goto ck
cm:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = hB
	kP = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(dE))) = kP
	m.G0 = c + 112
	goto cv
cB:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hK != 1 {
		goto cC
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eM
	kU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eL
	kV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eK
	kW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eJ
	kX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kX
	hL = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hL
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if bW < 0 {
		goto cD
	}
	dP = dO
cE:
	switch dP {
	case 0, 2:
		goto t
	case 1:
		goto cF
	default:
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hM == 0 {
		goto t
	}
	dQ = b + 8
cG:
	hN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	Fn12725(m, hN)
	a = m.M
t:
	goto a
cx:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto U
	}
	Fn2144(m, ay)
	a = m.M
U:
	if -1 < dJ {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	bg = aa + 8
	kQ = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = kT
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN
	if dN != 0 {
		goto u
	}
	Fn2144(m, ab)
	a = m.M
u:
	m.G0 = aa + 48
	goto cB
cA:
	Fn8565(m, aa+8, bf)
	a = m.M
	goto s
cy:
	Fn8566(m, aa+8)
	a = m.M
	goto s
cH:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	goto u
cC:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hO
	kY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483627
	az = b + 328
	hP = m.G0
	s = hP - 96
	m.G0 = s
	bX = Fn12722(m, 72)
	a = m.M
	if bX != 0 {
		goto cI
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if bW == 0 {
		goto t
	}
	dQ = b + 4
	goto cG
cD:
	dP = bW ^ -2147483648
	goto cE
cI:
	dR = s + 80
	Fn10559(m, dR, l2)
	a = m.M
	dS = s + 8
	Fn10560(m, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = -1
	k0 = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(az)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = k4
	base.MemoryCopy(m, bX, dS, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = s + 96
	goto a
S:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bo == 0 {
		goto V
	}
	ah = b + 176
	il = m.G0
	ai = il - 48
	m.G0 = ai
	aD = Fn2159(m, g, bo, 4)
	a = m.M
	if aD != 0 {
		goto cJ
	}
	bp = Fn4125(m)
	a = m.M
	if bp == 0 {
		goto cK
	}
	im = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	in = *(*int32)(unsafe.Add(a, _consts[38]))
	if in == 2 {
		goto cL
	}
	Fn8564(m, ai+47)
	a = m.M
cL:
	io = *(*int32)(unsafe.Add(a, _consts[39]))
	if im == io {
		goto cM
	}
	Fn8565(m, ai+8, bp)
	a = m.M
cN:
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ip)
	bq = ai + 8
	lK = *(*int64)(unsafe.Add(a, uint32(bq)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(bq)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = lN
v:
	m.G0 = ai + 48
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if iq == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lV
	ir = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ir
	goto a
cP:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if h0 != 0 {
		goto S
	}
	dZ = b | 4
	d0 = 0
	h1 = m.G0
	d = h1 - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	d1 = Fn8818(m)
	a = m.M
	d2 = Fn2152(m, bh)
	a = m.M
	if d2 != 0 {
		goto cQ
	}
	Fn8616(m, d+72)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = lt
	d3 = 1
cR:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d3
	h2 = Fn8801(m, bh, d+24, d+12, 19618064)
	a = m.M
	if d1 == 2 {
		goto cS
	}
	Fn4821(m, d1)
	a = m.M
cS:
	h3 = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = h4 + -1
	if h2 == h3 {
		goto cT
	}
	Fn8600(m, 20089860, 55, d+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	ad = b + 136
	hU = m.G0
	ae = hU - 48
	m.G0 = ae
	dU = Fn2163(m, aA)
	a = m.M
	if -1 < dU {
		goto cU
	}
	bk = Fn4125(m)
	a = m.M
	if bk == 0 {
		goto cV
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hW = *(*int32)(unsafe.Add(a, _consts[38]))
	if hW == 2 {
		goto cW
	}
	Fn8564(m, ae+47)
	a = m.M
cW:
	hX = *(*int32)(unsafe.Add(a, _consts[39]))
	if hV == hX {
		goto cX
	}
	Fn8565(m, ae+8, bk)
	a = m.M
cY:
	bl = ae + 8
	le = *(*int64)(unsafe.Add(a, uint32(bl)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = lh
	dW = 1
cZ:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(dW)
	m.G0 = ae + 48
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		goto W
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		goto W
	}
	Fn2144(m, aA)
	a = m.M
W:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if hY == 0 {
		goto cP
	}
	goto ch
ce:
	Fn8570(m, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	ac = b + 328
	bj = Fn12722(m, 8)
	a = m.M
	if bj != 0 {
		goto c0
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	goto cg
c0:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bj))) = 19765396
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+28)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(dT)
	goto c1
cX:
	Fn8570(m, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+1)) = uint8(base.B2i32(dU != dV))
	dW = dV
	goto cZ
cV:
	Fn8566(m, ae+8)
	a = m.M
	goto cY
c2:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19581043
	E = b + 368
	bZ = b + 216
	h6 = m.G0
	af = h6 - 48
	m.G0 = af
	ag = Fn1776(m)
	a = m.M
	if ag == 0 {
		goto c3
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ia = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aB = Fn3049(m, h9, ia)
	a = m.M
	if aB == 0 {
		goto c4
	}
	d4 = Fn1807(m, ag, aB, h8)
	a = m.M
	if -1 < d4 {
		goto w
	}
	bm = Fn4125(m)
	a = m.M
	if bm == 0 {
		goto c5
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ic = *(*int32)(unsafe.Add(a, _consts[38]))
	if ic == 2 {
		goto c6
	}
	Fn8564(m, af+47)
	a = m.M
c6:
	id = *(*int32)(unsafe.Add(a, _consts[39]))
	if ib != id {
		goto c7
	}
	Fn8570(m, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d2
	d3 = d0
	goto cR
cT:
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = h5
	lu = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = lu
	m.G0 = d + 112
	goto c2
c8:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ie != 1 {
		goto c9
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eR
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eR
	lz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eQ
	lA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eP
	lB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eO
	lC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lC
	ig = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ig
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 < 0 {
		goto da
	}
	ea = d9
db:
	switch ea {
	case 0, 2:
		goto x
	case 1:
		goto dc
	default:
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ih == 0 {
		goto x
	}
	eb = b + 8
dd:
	ii = *(*int32)(unsafe.Add(a, uint32(eb)))
	Fn12725(m, ii)
	a = m.M
x:
	goto a
c4:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d5 {
		goto X
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6
	if d6 != 0 {
		goto X
	}
	Fn2144(m, aB)
	a = m.M
X:
	if -1 < d4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	bn = af + 8
	lv = *(*int64)(unsafe.Add(a, uint32(bn)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ly
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		goto y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	if d8 != 0 {
		goto y
	}
	Fn2144(m, ag)
	a = m.M
y:
	m.G0 = af + 48
	goto c8
c7:
	Fn8565(m, af+8, bm)
	a = m.M
	goto w
c5:
	Fn8566(m, af+8)
	a = m.M
	goto w
de:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	goto y
c9:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ij
	lD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483628
	aC = b + 328
	ik = m.G0
	t = ik - 96
	m.G0 = t
	b1 = Fn12722(m, 72)
	a = m.M
	if b1 != 0 {
		goto df
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	if b0 == 0 {
		goto x
	}
	eb = b + 4
	goto dd
da:
	ea = b0 ^ -2147483648
	goto db
df:
	ec = t + 80
	Fn10559(m, ec, l2)
	a = m.M
	ed = t + 8
	Fn10560(m, ed, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = -1
	lF = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(aC)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = lJ
	base.MemoryCopy(m, b1, ed, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = t + 96
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto d
cM:
	Fn8570(m, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	Fn8981(m, ah, aD)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ef
	if ef != 0 {
		goto v
	}
	Fn2144(m, aD)
	a = m.M
	goto v
cK:
	Fn8566(m, ai+8)
	a = m.M
	goto cN
cO:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if is != 0 {
		goto V
	}
	eg = b | 4
	eh = 0
	it = m.G0
	e = it - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eh
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	ei = Fn8818(m)
	a = m.M
	ej = Fn2152(m, bo)
	a = m.M
	if ej != 0 {
		goto dg
	}
	Fn8616(m, e+72)
	a = m.M
	lW = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = lZ
	ek = 1
dh:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ek
	iu = Fn8801(m, bo, e+24, e+12, 19618064)
	a = m.M
	if ei == 2 {
		goto di
	}
	Fn4821(m, ei)
	a = m.M
di:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = iw + -1
	if iu == iv {
		goto dj
	}
	Fn8600(m, 20089860, 55, e+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19581045
	F = b + 368
	b2 = b + 216
	iy = m.G0
	aj = iy - 48
	m.G0 = aj
	ak = Fn1776(m)
	a = m.M
	if ak == 0 {
		goto dl
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(b2)))
	iC = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aE = Fn3049(m, iB, iC)
	a = m.M
	if aE == 0 {
		goto dm
	}
	el = Fn1807(m, ak, aE, iA)
	a = m.M
	if -1 < el {
		goto z
	}
	br = Fn4125(m)
	a = m.M
	if br == 0 {
		goto dn
	}
	iD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	iE = *(*int32)(unsafe.Add(a, _consts[38]))
	if iE == 2 {
		goto do
	}
	Fn8564(m, aj+47)
	a = m.M
do:
	iF = *(*int32)(unsafe.Add(a, _consts[39]))
	if iD != iF {
		goto dp
	}
	Fn8570(m, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ej
	ek = eh
	goto dh
dj:
	ix = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = ix
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(eg))) = l4
	m.G0 = e + 112
	goto dk
dq:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iG != 1 {
		goto dr
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eV
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eU
	ma = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eT
	mb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eS
	mc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mc
	iH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iH
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b3 < 0 {
		goto ds
	}
	er = eq
dt:
	switch er {
	case 0, 2:
		goto A
	case 1:
		goto du
	default:
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if iI == 0 {
		goto A
	}
	es = b + 8
dv:
	iJ = *(*int32)(unsafe.Add(a, uint32(es)))
	Fn12725(m, iJ)
	a = m.M
A:
	goto a
dm:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto Y
	}
	Fn2144(m, aE)
	a = m.M
Y:
	if -1 < el {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	bs = aj + 8
	l5 = *(*int64)(unsafe.Add(a, uint32(bs)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = l8
	eo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ep
	if ep != 0 {
		goto B
	}
	Fn2144(m, ak)
	a = m.M
B:
	m.G0 = aj + 48
	goto dq
dp:
	Fn8565(m, aj+8, br)
	a = m.M
	goto z
dn:
	Fn8566(m, aj+8)
	a = m.M
	goto z
dw:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	goto B
dr:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iK
	md = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483629
	aF = b + 328
	iL = m.G0
	u = iL - 96
	m.G0 = u
	b4 = Fn12722(m, 72)
	a = m.M
	if b4 != 0 {
		goto dx
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	if b3 == 0 {
		goto A
	}
	es = b + 4
	goto dv
ds:
	er = b3 ^ -2147483648
	goto dt
dx:
	et = u + 80
	Fn10559(m, et, l2)
	a = m.M
	eu = u + 8
	Fn10560(m, eu, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = -1
	mf = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(aF)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = mj
	base.MemoryCopy(m, b4, eu, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = u + 96
	goto a
}
func Fn10659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dz, b, R, dA, r, s, t, aO, dB, dC, dD, aP, dE, dF, y, aQ int32
	var aR, dG, dH, dI, dJ, S, av, aS, dK, aT, dL, dM, z, aU, dN, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dO, u, aw, o, a7 int32
	var a8, a9, ba, ax, bb, dP, bc, dQ, d, dR, dS, bd, W, dT, dU, dV int32
	var dW, E, be, bf, dX, dY, dZ, d0, X, bg, d1, bh, g, d2, F, Y int32
	var bi, ay, bj, d3, d4, bk, d5, d6, d7, d8, d9, bl, bm, bn, bo, az int32
	var bp, ea, bq, eb, ec, aA, ed, ee, br, Z, ef, eg, eh, ei, G, bs int32
	var bt, ej, ek, el, em, aa, bu, en, bv, h, eo, H, ab, bw, bx, by int32
	var ep, eq, er, es, bz, et, eu, A, bA, bB, ev, ew, ex, ey, bC, aB int32
	var ez, eA, eB, aC, ac, eC, eD, eE, I, ad, bD, eF, eG, eH, eI, aD int32
	var ae, eJ, eK, eL, J, af, bE, eM, bF, bG, eN, eO, bH, bI, eP, ag int32
	var eQ, bJ, bK, bL, bM, eR, eS, bN, ah, eT, bO, bP, eU, eV, eW, k int32
	var l, n, bQ, eX, eY, eZ, bR, e0, e1, B, bS, bT, e2, e3, e4, e5 int32
	var T, aE, bU, e6, bV, aF, e7, j, bW, e8, e9, fa, bX, bY, bZ, b0 int32
	var b1, b2, C, fb, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var fc, fd, fe, ff, fg, cf, cg, v, D, aG, p, ch, ci, cj, ck, aH int32
	var cl, fh, cm, fi, c, fj, fk, cn, ai, fl, fm, fn, fo, K, co, cp int32
	var fp, fq, fr, fs, aj, cq, ft, cr, i, fu, L, ak, cs, aI, ct, fv int32
	var fw, cu, fx, fy, fz, fA, fB, cv, cw, cx, cy, aJ, cz, fC, cA, fD int32
	var fE, aK, fF, aL, al, fG, fH, fI, N, am, cB, cC, cD, fJ, U, fK int32
	var fL, O, fM, fN, cE, fO, fP, P, fQ, an, fR, fS, fT, ao, fU, cF int32
	var cG, fV, fW, V, fX, fY, Q, fZ, ap, f0, f1, f2, aq, cH, cI, f3 int32
	var cJ, cK, cL, cM, cN, cO, ar, cP, cQ, w, cR, f4, f5, e, f6, as int32
	var cS, cT, aM, cU, cV, q, cW, cX, at, cY, cZ, x, c0, c1, f7, f8 int32
	var f, f9, au, c2, c3, aN, c4, c5 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, c6, c7, c8, c9, gk, gl int64
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, da, gL, gM, gN, gO, gP, gQ, gR int64
	var gS, gT, gU, gV, gW, gX, db, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, dc, dd, de int64
	var df, hk, hl, hm, hn, ho, dg, dh, di, dj, hp, hq, hr, hs, dk, dl int64
	var dm, dn, ht, hu, hv, hw, hx, hy, hz, hA, do, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, dp, hT, dq int64
	var dr, ds, dt, hU, hV, hW, hX, hY, hZ, h0, h1, du, h2, dv, dw, dx int64
	var dy, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip int64
	_, _, _, _ = dB, eq, eX, fK
	dz = m.G0
	b = dz - 256
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if R == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if dA != 0 {
		goto S
	}
	Fn10719(m, b+128, l1, l2, l3, l4)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+136))
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == -1 {
		goto T
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = R
a:
	m.G0 = b + 256
	return
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= c0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c0 + 1
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	f8 = m.G0
	f = f8 - 112
	m.G0 = f
	if c1 == 0 {
		goto g
	}
	Fn9192(m, f, x, c1, f7)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f9 == 0 {
		goto V
	}
	ih = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ik
	Fn10727(m, f+72, f+40, l2, l3)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = il
	au = f + 80
	im = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ip
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		goto l
	}
	Fn2144(m, x)
	a = m.M
l:
	m.G0 = f + 112
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = aF
	if at == 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		goto a
	}
	Fn2144(m, at)
	a = m.M
	goto a
c:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
h:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	f5 = m.G0
	e = f5 - 112
	m.G0 = e
	if cR == 0 {
		goto i
	}
	Fn9192(m, e, w, cR, f4)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f6 == 0 {
		goto W
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ia
	Fn10727(m, e+72, e+40, l2, l3)
	a = m.M
	ib = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ib
	as = e + 80
	ic = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ig
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto m
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT != 0 {
		goto m
	}
	Fn2144(m, w)
	a = m.M
m:
	m.G0 = e + 112
	goto a
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = aF
	if ar == 0 {
		q = D
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		q = D
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		q = D
		goto c
	}
	Fn2144(m, ar)
	a = m.M
	q = D
	goto c
X:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if eU != 2 {
		goto aa
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(eV)
aa:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if eW != 0 {
		goto ab
	}
	Fn10719(m, b+128, l1, l2, l3, l4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bQ == -1 {
		goto ac
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ
	goto a
f:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = m.T0[eS].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(bN)))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eT
	if ah == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bP
	if bP != 0 {
		goto b
	}
	Fn2144(m, ah)
	a = m.M
	goto b
ad:
	u = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	aw = 0
	o = Fn2624(m, 20213584, aw)
	a = m.M
	if o == aw {
		d = aw
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+3836)))
	a9 = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ax = o + -8
	*(*int32)(unsafe.Add(a, uint32(ba))) = ax
	bb = o + -4
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba | dP&3
	bc = a7 + 3824
	dQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9))) = ax
	d = o
ae:
	if d != 0 {
		goto af
	}
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = dS + 88
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dR
	if W == 0 {
		goto ag
	}
	dT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dU = *(*int32)(unsafe.Add(a, _consts[38]))
	if dU == 2 {
		goto ah
	}
	dV = 0
	dW = m.G0
	E = dW - 16
	m.G0 = E
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dV
	bf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 255
	dX = *(*int32)(unsafe.Add(a, _consts[38]))
	if dX != 2 {
		goto ai
	}
	Fn4273(m, bf)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = be
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dZ == dY {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = E + 16
ah:
	d0 = *(*int32)(unsafe.Add(a, _consts[39]))
	if dT == d0 {
		goto Z
	}
	X = b + 176
	bg = 0
	d1 = m.G0
	bh = 48
	g = d1 - bh
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bg)
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(d2)
	Fn11411(m, g+36, g+47)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = gs
	m.G0 = g + bh
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gB = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gI
	ep = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ep
n:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[24]))
	if eN < eO {
		goto aj
	}
	Fn8601(m, z)
	a = m.M
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	Fn10358(m, b+128, R, b+24, b+28, b+12)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if gj != 1 {
		goto ak
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c9
	gk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c8
	gl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c7
	gm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c6
	gn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gn
	dN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto t
	}
	Fn2144(m, s)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto u
	}
	Fn2144(m, r)
	a = m.M
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
S:
	dB = 0
	gd = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gd
	dC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if dC == 2 {
		S = 20506980
		goto al
	}
	dD = 20506976
	aP = b + 128
	dE = 0
	dF = m.G0
	y = dF - 32
	m.G0 = y
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dE
	aR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aQ
	dG = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dG
	ge = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ge
	dH = *(*int32)(unsafe.Add(a, _consts[80]))
	if dH != 2 {
		goto am
	}
	Fn4273(m, aR)
	a = m.M
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = aQ
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dJ == dI {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = y + 32
	S = 20506980
al:
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= aS {
		aT = av
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	aT = dK
an:
	dL = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4895
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10592(m, b+128, dM+8, l2, l3, l4)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == -1 {
		goto ad
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	goto f
am:
	Fn8670(m, dD, y+8)
	a = m.M
	goto v
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto w
	}
	Fn2144(m, s)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto x
	}
	Fn2144(m, r)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto y
	}
	Fn2144(m, t)
	a = m.M
y:
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	x = dO
	goto r
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
	goto f
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto z
	}
	Fn2144(m, d)
	a = m.M
z:
	eP = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	eQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if eP < eQ {
		goto ap
	}
	Fn8601(m, ag)
	a = m.M
aq:
	Fn10340(m, b+32)
	a = m.M
	x = aB
	goto r
ar:
	eq = 0
	gJ = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gJ
	er = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if er == 2 {
		bC = 20505412
		goto as
	}
	es = 20505408
	bz = b + 128
	et = 0
	eu = m.G0
	A = eu - 32
	m.G0 = A
	bA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = et
	bB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bA
	ev = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ev
	gK = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = gK
	ew = *(*int32)(unsafe.Add(a, _consts[82]))
	if ew != 2 {
		goto at
	}
	Fn4273(m, bB)
	a = m.M
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bA
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ey == ex {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = A + 32
	bC = 20505412
as:
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	ez = *(*int32)(unsafe.Add(a, uint32(bC)))
	eA = Fn2180(m, aB, ez, d, 0)
	a = m.M
	if eA != -1 {
		goto au
	}
	eB = m.G0
	aC = eB - 16
	m.G0 = aC
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		da = 0
		goto av
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eD = *(*int32)(unsafe.Add(a, _consts[38]))
	if eD == 2 {
		goto aw
	}
	Fn8564(m, aC+15)
	a = m.M
aw:
	eE = *(*int32)(unsafe.Add(a, _consts[39]))
	if eC == eE {
		goto ax
	}
	Fn8565(m, b+136, ac)
	a = m.M
	da = 1
av:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = da
	m.G0 = aC + 16
	gL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if gL != 1 {
		goto ay
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gP
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gX
	eF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eF
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj == 20213584 {
		goto aB
	}
	d3 = Fn2627(m, bj, 20213584)
	a = m.M
	if d3 == 0 {
		goto aC
	}
aB:
	d4 = Fn2470(m, d, ay)
	a = m.M
	aA = d4
B:
	if -1 < aA {
		goto ar
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	br = ee + 88
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ed
	if Z == 0 {
		goto aD
	}
	ef = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	if eg == 2 {
		goto aE
	}
	eh = 0
	ei = m.G0
	G = ei - 16
	m.G0 = G
	bs = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eh
	bt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 255
	ej = *(*int32)(unsafe.Add(a, _consts[38]))
	if ej != 2 {
		goto aF
	}
	Fn4273(m, bt)
	a = m.M
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bs
	el = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if el == ek {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = G + 16
aE:
	em = *(*int32)(unsafe.Add(a, _consts[39]))
	if ef == em {
		goto Y
	}
	aa = b + 136
	bu = 0
	en = m.G0
	bv = 48
	h = en - bv
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bu)
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eo)
	Fn11411(m, h+36, h+47)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = gw
	m.G0 = h + bv
	gx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(u))) = gA
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
	goto j
ag:
	F = b + 176
	Y = Fn12722(m, 8)
	a = m.M
	if Y != 0 {
		goto aH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11406(m, E+4)
	a = m.M
	goto s
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19765396
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bi)
	goto j
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bk == 20214160 {
		goto aI
	}
	d5 = Fn2627(m, bk, 20214160)
	a = m.M
	if d5 == 0 {
		goto D
	}
aI:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6 != 1 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d7 != 20214160 {
		goto o
	}
	d8 = Fn4225(m, d)
	a = m.M
	if d8 != 0 {
		goto o
	}
	d9 = Fn4225(m, ay)
	a = m.M
	if d9 == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+3836)))
	bn = bm + 4
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	az = d + -8
	*(*int32)(unsafe.Add(a, uint32(bo))) = az
	bp = d + -4
	ea = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo | ea&3
	bq = bl + 3824
	eb = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = eb + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = az
o:
	ec = Fn2470(m, d, ay)
	a = m.M
	aA = ec
	goto B
D:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aA = -1
	goto B
aD:
	H = b + 176
	ab = Fn12722(m, 8)
	a = m.M
	if ab != 0 {
		goto aJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn11406(m, G+4)
	a = m.M
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ab))) = 19765396
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bw)
	goto aG
at:
	Fn8670(m, es, A+8)
	a = m.M
	goto A
au:
	eG = *(*int32)(unsafe.Add(a, uint32(S)))
	eH = Fn2180(m, aB, eG, z, 0)
	a = m.M
	if eH != -1 {
		goto ao
	}
	eI = m.G0
	aD = eI - 16
	m.G0 = aD
	ae = Fn4125(m)
	a = m.M
	if ae == 0 {
		db = 0
		goto aK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eK = *(*int32)(unsafe.Add(a, _consts[38]))
	if eK == 2 {
		goto aL
	}
	Fn8564(m, aD+15)
	a = m.M
aL:
	eL = *(*int32)(unsafe.Add(a, _consts[39]))
	if eJ == eL {
		goto aM
	}
	Fn8565(m, b+136, ae)
	a = m.M
	db = 1
aK:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = db
	m.G0 = aD + 16
	gY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if gY != 1 {
		goto aN
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g2
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ha
	eM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eM
	goto aA
ax:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	I = b + 96
	ad = Fn12722(m, 8)
	a = m.M
	if ad != 0 {
		goto aP
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	goto az
aP:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ad))) = 19765396
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bD)
	goto aQ
aM:
	Fn8570(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	J = b + 64
	af = Fn12722(m, 8)
	a = m.M
	if af != 0 {
		goto aR
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	goto aO
aR:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19765396
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bE)
	goto aS
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	if bK != 0 {
		goto E
	}
	Fn2144(m, ag)
	a = m.M
E:
	goto aq
aT:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10370(m, b+128, fc)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fd != 1 {
		goto aU
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dn
	ht = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dm
	hu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dl
	hv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dk
	hw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hw
	fe = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fe
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[24]))
	if ff < fg {
		goto aV
	}
	Fn8601(m, j)
	a = m.M
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10370(m, b+128, e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e9 != 1 {
		goto aW
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = df
	hk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = de
	hl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dd
	hm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dc
	hn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hn
	fa = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fa
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto F
	}
	Fn2144(m, l)
	a = m.M
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto G
	}
	Fn2144(m, k)
	a = m.M
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
ab:
	eX = 0
	he = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = he
	eY = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if eY == 2 {
		T = 20506980
		goto aX
	}
	eZ = 20506976
	bR = b + 128
	e0 = 0
	e1 = m.G0
	B = e1 - 32
	m.G0 = B
	bS = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = e0
	bT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bS
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e2
	hf = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hf
	e3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if e3 != 2 {
		goto aY
	}
	Fn4273(m, bT)
	a = m.M
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bS
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if e5 == e4 {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = B + 32
	T = 20506980
aX:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bU {
		bV = aE
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	bV = e6
aZ:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4895
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10592(m, b+128, e7+8, l2, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bW == -1 {
		goto aT
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW
	goto e
aY:
	Fn8670(m, eZ, B+8)
	a = m.M
	goto H
aW:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10358(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	ho = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ho != 1 {
		goto a0
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dj
	hp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = di
	hq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dh
	hr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dg
	hs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hs
	fb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fb
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto I
	}
	Fn2144(m, l)
	a = m.M
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto J
	}
	Fn2144(m, k)
	a = m.M
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		q = C
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		q = C
		goto c
	}
	Fn2144(m, n)
	a = m.M
	q = C
	goto c
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto K
	}
	Fn2144(m, l)
	a = m.M
K:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto L
	}
	Fn2144(m, k)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		w = C
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		w = C
		goto h
	}
	Fn2144(m, n)
	a = m.M
	w = C
	goto h
aU:
	v = b + 216
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aG = 0
	p = Fn2624(m, 20213584, aG)
	a = m.M
	if p == aG {
		c = aG
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(p+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(p+20))) = p + 32
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 0
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+3836)))
	cj = ci + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = p + -8
	*(*int32)(unsafe.Add(a, uint32(ck))) = aH
	cl = p + -4
	fh = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck | fh&3
	cm = ch + 3824
	fi = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fi + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ci
	*(*int32)(unsafe.Add(a, uint32(cj))) = aH
	c = p
a1:
	if c != 0 {
		goto a2
	}
	fj = 0
	fk = *(*int32)(unsafe.Add(a, _consts[2]))
	cn = fk + 88
	ai = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fj
	if ai == 0 {
		goto a3
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fm = *(*int32)(unsafe.Add(a, _consts[38]))
	if fm == 2 {
		goto a4
	}
	fn = 0
	fo = m.G0
	K = fo - 16
	m.G0 = K
	co = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fn
	cp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b + 255
	fp = *(*int32)(unsafe.Add(a, _consts[38]))
	if fp != 2 {
		goto a5
	}
	Fn4273(m, cp)
	a = m.M
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = co
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fr == fq {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	m.G0 = K + 16
a4:
	fs = *(*int32)(unsafe.Add(a, _consts[39]))
	if fl == fs {
		goto X
	}
	aj = b + 216
	cq = 0
	ft = m.G0
	cr = 48
	i = ft - cr
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cq)
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(fu)
	Fn11411(m, i+36, i+47)
	a = m.M
	hx = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(aj))) = hA
	m.G0 = i + cr
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hG = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hN
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fJ
p:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[24]))
	if fV < fW {
		goto a6
	}
	Fn8601(m, j)
	a = m.M
	goto d
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cf {
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
	goto e
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
	goto d
a7:
	V = b + 128
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	fY = m.G0
	Q = fY - 48
	m.G0 = Q
	fZ = Fn2181(m, D, fX, j)
	a = m.M
	if fZ != -1 {
		du = 0
		goto a8
	}
	ap = Fn4125(m)
	a = m.M
	if ap == 0 {
		goto a9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if f1 == 2 {
		goto ba
	}
	Fn8564(m, Q+47)
	a = m.M
ba:
	f2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if f0 == f2 {
		goto bb
	}
	Fn8565(m, Q+8, ap)
	a = m.M
bc:
	aq = Q + 8
	hY = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = h1
	du = 1
a8:
	*(*int64)(unsafe.Add(a, uint32(V))) = du
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto N
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto N
	}
	Fn2144(m, j)
	a = m.M
N:
	m.G0 = Q + 48
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if h2 != 1 {
		goto bd
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dy
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dx
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dw
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dv
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h6
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f3
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
be:
	U = b + 128
	fK = 20505416
	fL = m.G0
	O = fL - 16
	m.G0 = O
	hO = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = hO
	fM = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(O))) = O + 15
	if fM != 2 {
		goto bf
	}
	cE = 20505428
bg:
	m.G0 = O + 16
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	fP = m.G0
	P = fP - 48
	m.G0 = P
	fQ = Fn2181(m, D, fO, c)
	a = m.M
	if fQ != -1 {
		dp = 0
		goto bh
	}
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		goto bi
	}
	fR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fS = *(*int32)(unsafe.Add(a, _consts[38]))
	if fS == 2 {
		goto bj
	}
	Fn8564(m, P+47)
	a = m.M
bj:
	fT = *(*int32)(unsafe.Add(a, _consts[39]))
	if fR == fT {
		goto bk
	}
	Fn8565(m, P+8, an)
	a = m.M
bl:
	ao = P + 8
	hP = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = hS
	dp = 1
bh:
	*(*int64)(unsafe.Add(a, uint32(U))) = dp
	m.G0 = P + 48
	hT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hT != 1 {
		goto a7
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dt
	hU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ds
	hV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dr
	hW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dq
	hX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hX
	fU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fU
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
	goto p
a2:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	ct = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ct == 20213584 {
		goto bm
	}
	fv = Fn2627(m, ct, 20213584)
	a = m.M
	if fv == 0 {
		goto bn
	}
bm:
	fw = Fn2470(m, c, aI)
	a = m.M
	aK = fw
O:
	if -1 < aK {
		goto be
	}
	fF = m.G0
	aL = fF - 16
	m.G0 = aL
	al = Fn4125(m)
	a = m.M
	if al == 0 {
		do = 0
		goto bo
	}
	fG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fH = *(*int32)(unsafe.Add(a, _consts[38]))
	if fH == 2 {
		goto bp
	}
	Fn8564(m, aL+15)
	a = m.M
bp:
	fI = *(*int32)(unsafe.Add(a, _consts[39]))
	if fG == fI {
		goto bq
	}
	Fn8565(m, b+136, al)
	a = m.M
	do = 1
bo:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = do
	m.G0 = aL + 16
	hB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hB != 1 {
		goto br
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(v))) = hF
bs:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
	goto k
a3:
	L = b + 216
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto bt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn11406(m, K+4)
	a = m.M
	goto M
bt:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cs)
	goto k
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cu == 20214160 {
		goto bu
	}
	fx = Fn2627(m, cu, 20214160)
	a = m.M
	if fx == 0 {
		goto P
	}
bu:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if fy != 1 {
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fz != 20214160 {
		goto q
	}
	fA = Fn4225(m, c)
	a = m.M
	if fA != 0 {
		goto q
	}
	fB = Fn4225(m, aI)
	a = m.M
	if fB == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+3836)))
	cx = cw + 4
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aJ = c + -8
	*(*int32)(unsafe.Add(a, uint32(cy))) = aJ
	cz = c + -4
	fC = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy | fC&3
	cA = cv + 3824
	fD = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fD + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ
q:
	fE = Fn2470(m, c, aI)
	a = m.M
	aK = fE
	goto O
P:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aK = -1
	goto O
bq:
	Fn8570(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	N = b + 216
	am = Fn12722(m, 8)
	a = m.M
	if am != 0 {
		goto bv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	goto bs
bv:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(am))) = 19765396
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cB)
	goto bw
bf:
	fN = Fn8648(m, 20505424, O)
	a = m.M
	cE = fN
	goto bg
bk:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8566(m, P+8)
	a = m.M
	goto bl
bb:
	Fn8570(m, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8566(m, Q+8)
	a = m.M
	goto bc
bd:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto Q
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto Q
	}
	Fn2144(m, c)
	a = m.M
Q:
	Fn10340(m, b+12)
	a = m.M
	w = D
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto m
W:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cU {
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cV
	if cV != 0 {
		goto i
	}
	Fn2144(m, aM)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto l
V:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c4 {
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c5
	if c5 != 0 {
		goto g
	}
	Fn2144(m, aN)
	a = m.M
	goto g
}
func Fn10784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dR, b, U, dS, dT, a9, ba, dU, c, dV, dW, ad, dX, bb, bc, bd int32
	var be, bf, dY, dZ, d0, aH, ae, bg, bh, bi, bj, aI, bk, d1, bl, d2 int32
	var bm, w, d3, d4, bn, af, d5, d6, d7, d8, D, bo, bp, d9, ea, eb int32
	var ec, ag, bq, ed, br, e, ee, E, ah, bs, ai, ef, n, bt, eg, V int32
	var eh, bu, bv, F, ei, bw, bx, ej, by, ek, bz, bA, el, bB, aJ, bC int32
	var bD, em, G, en, eo, bE, aj, ep, eq, er, es, H, bF, bG, et, eu int32
	var ev, ew, ak, bH, ex, bI, f, ey, I, al, bJ, bK, bL, ez, o, eA int32
	var p, eB, bM, eC, eD, eE, bN, bO, eF, eG, aK, eH, aL, bP, W, bQ int32
	var bR, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bS, eR, k, bT, A, X int32
	var bU, bV, eS, bW, bX, bY, bZ, eT, J, aM, b0, eU, eV, eW, b1, b2 int32
	var aN, b3, b4, b5, aO, eX, j, x, b6, eY, b7, aP, aQ, aR, b8, b9 int32
	var ca, cb, cc, aS, cd, ce, cf, cg, ch, ci, eZ, aT, cj, e0, ck, cl int32
	var cm, e1, cn, co, e2, am, cp, cq, aU, i, cr, e3, Y, e4, e5, cs int32
	var e6, Z, aV, K, e7, ct, e8, e9, fa, fb, fc, fd, fe, ff, fg, aW int32
	var l, cu, aa, aX, fh, fi, aY, aZ, cv, y, cw, a0, fj, fk, fl, cx int32
	var cy, fm, an, fn, a1, ao, fo, fp, fq, L, ap, cz, cA, cB, fr, q int32
	var fs, r, B, aq, cC, cD, v, ft, fu, fv, N, fw, fx, O, cE, ar int32
	var fy, fz, fA, as, cF, fB, fC, C, fD, ab, fE, fF, P, fG, at, fH int32
	var fI, fJ, au, fK, cG, cH, cI, cJ, cK, cL, cM, cN, av, fL, fM, fN int32
	var z, a2, aw, cO, a3, s, cP, cQ, cR, cS, a4, cT, fO, cU, fP, d int32
	var fQ, fR, cV, ax, fS, fT, fU, fV, Q, cW, cX, fW, fX, fY, fZ, ay int32
	var cY, f0, cZ, g, f1, f2, f3, c0, f4, f5, f6, t, c1, f7, f8, c2 int32
	var f9, ga, gb, gc, gd, c3, c4, c5, c6, a5, c7, ge, c8, gf, gg, az int32
	var gh, gi, c9, aA, gj, gk, gl, gm, R, da, db, gn, gp, gq, gr, aB int32
	var dc, gs, dd, h, gt, S, aC, de, df, dg, aD, dh, di, T, aE, dj int32
	var gu, gv, aF, gw, dk, dl, dm, a6, gx, a7, dn, gy, gz, ac, gA, gB int32
	var gC, gD, u, aG, do, dp int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, a8, dq int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, dr, ds, dt, du, dv, hp, hq, hr, hs, dw, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, dx, dy, dz, dA, dB, dC, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, dD, dE, dF, dG, hK, hL, hM, hN, hO, hP, hQ, hR, dH, hS int64
	var dI, dJ, dK, dL, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, dM, dN, dO, dP int64
	var ii, ij, ik, il, dQ int64
	_ = el
	dR = m.G0
	b = dR - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+87)))
	if dT&32 != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < a9 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = a9 + 1
M:
	ba = 20190240
	dU = m.G0
	c = dU - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	dV = Fn9156(m, c+16, c+44)
	a = m.M
	if dV != 0 {
		goto N
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW
	gE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gE
	ad = Fn12722(m, 12)
	a = m.M
	if ad == 0 {
		goto O
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dX
	gF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ad))) = gF
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	bd = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = be
	if be != 0 {
		goto n
	}
	Fn2144(m, ba)
	a = m.M
n:
	m.G0 = c + 64
a:
	m.G0 = b + 288
	return
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	if U == 0 {
		goto P
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U+4)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+87))))
	if d0&32 != 0 {
		goto Q
	}
P:
	Fn4147(m, 16960634, 4552)
	a = m.M
	w = 0
R:
	if w != 0 {
		goto S
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = d4 + 88
	af = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d3
	if af == 0 {
		goto T
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if d6 == 2 {
		goto U
	}
	d7 = 0
	d8 = m.G0
	D = d8 - 16
	m.G0 = D
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = d7
	bp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 287
	d9 = *(*int32)(unsafe.Add(a, _consts[38]))
	if d9 != 2 {
		goto V
	}
	Fn4273(m, bp)
	a = m.M
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bo
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if eb == ea {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = D + 16
U:
	ec = *(*int32)(unsafe.Add(a, _consts[39]))
	if d5 == ec {
		goto W
	}
	ag = b + 152
	bq = 0
	ed = m.G0
	br = 48
	e = ed - br
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bq)
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ee)
	Fn11411(m, e+36, e+47)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ag))) = gJ
	m.G0 = e + br
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ai = b + 152
	gK = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gR
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ef
	goto a
O:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if bf == 255 {
		goto Y
	}
	aN = bf
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = w
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	b5 = b4 * 76
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if b4 == 0 {
		goto aa
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aO
	b6 = b5
ab:
	eY = *(*int32)(unsafe.Add(a, uint32(x+64)))
	if eY != j {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+60)))
	aP = 0
	if j == aP {
		aS = aP
		goto p
	}
	aQ = b7
	aR = eX
	b8 = j
ad:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if b9 != ca {
		goto ae
	}
	cb = 1
	cc = b8 + -1
	if cc != 0 {
		aQ = aQ + cb
		aR = aR + cb
		b8 = cc
		goto ad
	}
	aS = aP
p:
	if aS == 0 {
		goto af
	}
ac:
	cd = b6 + -76
	if cd != 0 {
		x = x + 76
		b6 = cd
		goto ab
	}
aa:
	if aN&255 != 0 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if ce == 0 {
		goto ah
	}
	cf = b + 96
	cg = 8
	Fn10267(m, cf, ce+cg, l4, l5)
	a = m.M
	Fn10820(m, b+48, b+12, b+cg, l3, cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ci == -1 {
		B = ch
		goto h
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = b3
	if aG == 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < do {
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dp
	if dp != 0 {
		goto a
	}
	Fn2144(m, aG)
	a = m.M
	goto a
i:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto q
	}
	Fn2144(m, k)
	a = m.M
q:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eT == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto ai
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b0 == 0 {
		goto aj
	}
	m.T0[b0].(func(*base.Module, int32))(m, aM)
	a = m.M
aj:
	eU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if eU == 0 {
		goto b
	}
	Fn12726(m, aM)
	a = m.M
	goto b
r:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8570(m, aj)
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
S:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bt + 1
al:
	eg = m.G0
	V = eg - 16
	m.G0 = V
	eh = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if eh != 20225472 {
		goto am
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bu != -1 {
		bD = bu
		goto s
	}
am:
	bv = Fn2165(m, n)
	a = m.M
	if bv != -1 {
		bD = bv
		goto s
	}
	F = Fn4125(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	if ei == bw {
		goto an
	}
	Fn4105(m, F)
	a = m.M
	G = -1
d:
	m.G0 = V + 16
	if -1 < G {
		goto ao
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = eo + 88
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = en
	if aj == 0 {
		goto ap
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eq = *(*int32)(unsafe.Add(a, _consts[38]))
	if eq == 2 {
		goto aq
	}
	er = 0
	es = m.G0
	H = es - 16
	m.G0 = H
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = er
	bG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 287
	et = *(*int32)(unsafe.Add(a, _consts[38]))
	if et != 2 {
		goto ar
	}
	Fn4273(m, bG)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bF
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ev == eu {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = H + 16
aq:
	ew = *(*int32)(unsafe.Add(a, _consts[39]))
	if ep == ew {
		goto ak
	}
	ak = b + 104
	bH = 0
	ex = m.G0
	bI = 48
	f = ex - bI
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bH)
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ey)
	Fn11411(m, f+36, f+47)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ak))) = gV
	m.G0 = f + bI
	gW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gZ
as:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g3
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto u
	}
	Fn2144(m, n)
	a = m.M
u:
	if -1 < G {
		goto b
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g7
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if ez == 3 {
		goto at
	}
	o = b + 48
	eA = m.G0
	p = eA - 16
	m.G0 = p
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bM)
	if eB != bM {
		goto v
	}
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eC
	eE = Fn4272(m)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bN)
	if bN == bO {
		goto au
	}
	Fn4273(m, eE)
	a = m.M
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = eD
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if eG == eF {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if a8 == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = a8
	aK = *(*int32)(unsafe.Add(a, _consts[85]))
	if 2 < uint32(aK) {
		goto aw
	}
	eH = Fn11390(m, aK)
	a = m.M
	W = eH
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ + -1
	dq = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if bQ != 1 {
		goto ay
	}
	Fn11391(m, W)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dq
	if a8 == dq {
		goto az
	}
av:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	eI = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bR
	eJ = Fn4272(m)
	a = m.M
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if eK == 3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	Fn11404(m, b+76, p+8)
	a = m.M
aA:
	Fn4273(m, eJ)
	a = m.M
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = eI
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if eM == eL {
		goto aB
	}
	Fn8563(m)
	a = m.M
aB:
	eN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eN != 1 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if eO != 0 {
		goto w
	}
	m.G0 = p + 16
	bS = b + 72
aC:
	eR = *(*int32)(unsafe.Add(a, uint32(bS)))
	k = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bT + 1
aD:
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X < 1073741824 {
		goto aE
	}
	if k != A {
		goto j
	}
	goto i
Q:
	aH = 0
	ae = Fn1844(m, U, aH)
	a = m.M
	if ae == aH {
		bm = aH
		goto aF
	}
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aI = ae + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = aI
	bk = ae + -4
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | d1&3
	bl = bg + 3824
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = aI
	bm = ae
aF:
	w = bm
	goto R
T:
	E = b + 152
	ah = Fn12722(m, 8)
	a = m.M
	if ah != 0 {
		goto aG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11406(m, D+4)
	a = m.M
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19765396
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bs)
	goto X
s:
	em = Fn1813(m, w, n, bD)
	a = m.M
	G = em
	goto d
an:
	bx = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bx != 20193232 {
		goto aH
	}
	bz = 17036955
	bA = bw
aI:
	*(*int32)(unsafe.Add(a, uint32(V))) = n
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = F
	el = Fn4103(m, bA, bz, V)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		G = -1
		goto d
	}
	aJ = -1
	bC = bB + aJ
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		G = aJ
		goto d
	}
	Fn2144(m, F)
	a = m.M
	G = aJ
	goto d
aH:
	ej = Fn2627(m, bx, 20193232)
	a = m.M
	if ej != 0 {
		goto aJ
	}
	by = 17036996
aK:
	ek = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = by
	bA = ek
	goto aI
aJ:
	by = 17036955
	goto aK
ap:
	I = b + 48
	al = Fn12722(m, 8)
	a = m.M
	if al != 0 {
		goto aL
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11406(m, H+4)
	a = m.M
	goto t
aL:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(al))) = 19765396
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bJ)
	goto as
at:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eP != 1 {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eQ != 0 {
		goto r
	}
	bS = b + 72
	goto aC
w:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn11405(m, p, p+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10203(m, p+8, 17063712, 20103702, 20103736)
	a = m.M
	goto x
aw:
	aL = aK + -8
	bP = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bP + 1
	if bP <= -1 {
		goto x
	}
	W = aL
	goto ax
j:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto y
	}
	Fn2144(m, k)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hf
	eS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eS
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
	if X == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	if X != 0 {
		goto z
	}
	Fn2144(m, A)
	a = m.M
	if k == A {
		goto i
	}
	goto j
z:
	if k == A {
		goto i
	}
	goto j
ai:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[24]))
	if !(eV < eW) {
		Fn8601(m, J)
		a = m.M
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto b
	}
	Fn2144(m, J)
	a = m.M
	goto b
Y:
	aN = dY
	goto Z
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = b3
	if aq == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	if cD != 0 {
		goto k
	}
	Fn2144(m, aq)
	a = m.M
k:
	if aN&255 != 0 {
		goto aM
	}
	v = Fn1776(m)
	a = m.M
	if v == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn10821(m, b+96, b+16, ft, v)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fu == 0 {
		goto aO
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dC
	hC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dB
	hD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dA
	hE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dz
	hF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hF
	fv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv
e:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
aP:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fs = m.G0
	r = fs - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 287
	dy = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dy)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dy)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fr = m.G0
	q = fr - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 287
	dx = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dx)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dx)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cw + 1
aW:
	a0 = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if fj&32 != 0 {
		goto aX
	}
	if a0 == 20193232 {
		goto aY
	}
	fk = Fn2627(m, a0, 20193232)
	a = m.M
	if fk == 0 {
		goto aZ
	}
aY:
	fl = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, fl, 16792923)
	a = m.M
	an = -1
A:
	if -1 < an {
		goto B
	}
	fn = m.G0
	a1 = fn - 16
	m.G0 = a1
	ao = Fn4125(m)
	a = m.M
	if ao == 0 {
		dw = 0
		goto a0
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = *(*int32)(unsafe.Add(a, _consts[38]))
	if fp == 2 {
		goto a1
	}
	Fn8564(m, a1+15)
	a = m.M
a1:
	fq = *(*int32)(unsafe.Add(a, _consts[39]))
	if fo == fq {
		goto a2
	}
	Fn8565(m, b+104, ao)
	a = m.M
	dw = 1
a0:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = dw
	m.G0 = a1 + 16
	ht = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if ht != 1 {
		goto a3
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hx
B:
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto C
	}
	Fn2144(m, y)
	a = m.M
C:
	if -1 < an {
		B = l2
		goto h
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
ag:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	fb = Fn8815(m, b+96, fa, e9)
	a = m.M
	if fb != 0 {
		goto aS
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	hp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hp
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	ff = Fn8815(m, b+96, fe, fd)
	a = m.M
	if ff != 0 {
		goto aR
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg
	hq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hq
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto aQ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cu + 1
a4:
	aa = Fn12723(m, 48)
	a = m.M
	if aa == 0 {
		goto aP
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX
	hr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = hr
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	hs = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = hs
	fi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = fi
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto c
af:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+72)))
	if eZ != 0 {
		goto a5
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= cj {
		ck = aT
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	ck = e0
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4895
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = b + 96
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	cn = 8
	Fn10267(m, cm, e1+cn, l4, l5)
	a = m.M
	Fn10820(m, b+48, b+12, b+cn, l3, cm)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if co == -1 {
		goto a7
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hn
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	am = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = cl
	if am == 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto c
	}
	Fn2144(m, am)
	a = m.M
	goto c
ae:
	aS = b9 - ca
	goto p
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10340(m, b+16)
	a = m.M
	B = e8
	goto h
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto aV
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cr + 1
a8:
	if j != 0 {
		goto a9
	}
	aV = 1
D:
	K = Fn12723(m, 48)
	a = m.M
	if K == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = e7
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	ho = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ho
	dr = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ct
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
a9:
	e3 = m.G0
	Y = e3 - 16
	m.G0 = Y
	if 1 <= uint32(j) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	e4 = Fn12730(m, Y+12, 4, j)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if e4 != 0 {
		goto bb
	}
	cs = e5
bc:
	Z = cs
bd:
	m.G0 = Y + 16
	if Z == 0 {
		goto aU
	}
	if j == 0 {
		aV = Z
		goto D
	}
	base.MemoryCopy(m, Z, b7, j)
	aV = Z
	goto D
ba:
	e6 = Fn12722(m, j)
	a = m.M
	Z = e6
	goto bd
bb:
	cs = 0
	goto bc
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cx + 1
be:
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cy + 1
bf:
	fm = Fn1792(m, cv, y, aZ)
	a = m.M
	an = fm
	goto A
aZ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	an = -1
	goto A
a2:
	Fn8570(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	L = b + 48
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto bg
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	goto B
bg:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19765396
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cz)
	goto bh
f:
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	fN = Fn8815(m, b+96, fM, fL)
	a = m.M
	if fN != 0 {
		goto bi
	}
	z = b + 248
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a3 = 0
	s = Fn2624(m, 20213584, a3)
	a = m.M
	if s == a3 {
		d = a3
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(s+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(s+20))) = s + 32
	*(*int32)(unsafe.Add(a, uint32(s+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(s+8))) = 0
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+3836)))
	cR = cQ + 4
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a4 = s + -8
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4
	cT = s + -4
	fO = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS | fO&3
	cU = cP + 3824
	fP = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = fP + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cR))) = a4
	d = s
bj:
	if d != 0 {
		goto bk
	}
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[2]))
	cV = fR + 88
	ax = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fQ
	if ax == 0 {
		goto bl
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fT = *(*int32)(unsafe.Add(a, _consts[38]))
	if fT == 2 {
		goto bm
	}
	fU = 0
	fV = m.G0
	Q = fV - 16
	m.G0 = Q
	cW = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fU
	cX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 287
	fW = *(*int32)(unsafe.Add(a, _consts[38]))
	if fW != 2 {
		goto bn
	}
	Fn4273(m, cX)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cW
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fY == fX {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = Q + 16
bm:
	fZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if fS == fZ {
		goto bo
	}
	ay = b + 248
	cY = 0
	f0 = m.G0
	cZ = 48
	g = f0 - cZ
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cY)
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(f1)
	Fn11411(m, g+36, g+47)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = h0
	m.G0 = g + cZ
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h9 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ih
	gu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gu
	if cO != 0 {
		Fn12726(m, aw)
		a = m.M
	}
	gv = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b+92)))
	gw = *(*int32)(unsafe.Add(a, _consts[24]))
	if gv < gw {
		goto bp
	}
	Fn8601(m, aF)
	a = m.M
bq:
	goto a
aM:
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741824 <= cM {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = cM + 1
br:
	cN = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	av = cN
	goto f
aN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		av = C
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		av = C
		goto f
	}
	Fn2144(m, v)
	a = m.M
	av = C
	goto f
aO:
	N = b + 96
	fw = *(*int32)(unsafe.Add(a, uint32(B)))
	fx = m.G0
	O = fx - 48
	m.G0 = O
	cE = Fn1843(m, fw)
	a = m.M
	if cE == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cE
	cF = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(N))) = cF
	m.G0 = O + 48
	fB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fB != 1 {
		goto bv
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dG
	hK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dF
	hL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dE
	hM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dD
	hN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hN
	fC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fC
	goto e
bt:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto bw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fz = *(*int32)(unsafe.Add(a, _consts[38]))
	if fz == 2 {
		goto bx
	}
	Fn8564(m, O+47)
	a = m.M
bx:
	fA = *(*int32)(unsafe.Add(a, _consts[39]))
	if fy == fA {
		goto by
	}
	Fn8565(m, O+8, ar)
	a = m.M
bz:
	as = O + 8
	hG = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = hJ
	cF = 1
	goto bu
by:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8566(m, O+8)
	a = m.M
	goto bz
bv:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn1819(m, fD)
	a = m.M
	ab = b + 96
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	fF = m.G0
	P = fF - 48
	m.G0 = P
	fG = Fn1840(m, fE, v)
	a = m.M
	if -1 < fG {
		dH = 0
		goto bA
	}
	at = Fn4125(m)
	a = m.M
	if at == 0 {
		goto bB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fI = *(*int32)(unsafe.Add(a, _consts[38]))
	if fI == 2 {
		goto bC
	}
	Fn8564(m, P+47)
	a = m.M
bC:
	fJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if fH == fJ {
		goto bD
	}
	Fn8565(m, P+8, at)
	a = m.M
bE:
	au = P + 8
	hO = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = hR
	dH = 1
bA:
	*(*int64)(unsafe.Add(a, uint32(ab))) = dH
	m.G0 = P + 48
	hS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if hS != 1 {
		goto bs
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dL
	hT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dK
	hU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dJ
	hV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dI
	hW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hW
	fK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fK
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto e
	}
	Fn2144(m, C)
	a = m.M
	goto e
bD:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8566(m, P+8)
	a = m.M
	goto bE
bF:
	Fn8570(m, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	gD = m.G0
	u = gD - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(u))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 287
	dQ = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dQ)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dQ)%64) | base.I64_extend_i32_u(u)
	Fn8594(m, 16780435, u+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	if cO != 0 {
		Fn12726(m, aw)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	dm = b + 96
	a6 = b + 48
	gx = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	dn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dn + 1
bI:
	gy = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ac = Fn2567(m, 3)
	a = m.M
	if ac != 0 {
		goto bJ
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	T = b + 248
	aE = Fn12722(m, 8)
	a = m.M
	if aE != 0 {
		goto bK
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if -1 < a2 {
		goto bL
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, f3, 16907809)
	a = m.M
	t = f2
l:
	if t == 0 {
		goto bG
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c1 == 20213584 {
		goto bM
	}
	f7 = Fn2627(m, c1, 20213584)
	a = m.M
	if f7 == 0 {
		goto bN
	}
bM:
	f8 = Fn2470(m, d, t)
	a = m.M
	az = f8
F:
	if -1 < az {
		goto G
	}
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = gi + 88
	aA = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = gh
	if aA == 0 {
		goto bO
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gk = *(*int32)(unsafe.Add(a, _consts[38]))
	if gk == 2 {
		goto bP
	}
	gl = 0
	gm = m.G0
	R = gm - 16
	m.G0 = R
	da = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = gl
	db = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b + 287
	gn = *(*int32)(unsafe.Add(a, _consts[38]))
	if gn != 2 {
		goto bQ
	}
	Fn4273(m, db)
	a = m.M
	gp = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = da
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if gq == gp {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = R + 16
bP:
	gr = *(*int32)(unsafe.Add(a, _consts[39]))
	if gj == gr {
		goto bF
	}
	aB = b + 208
	dc = 0
	gs = m.G0
	dd = 48
	h = gs - dd
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(dc)
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(gt)
	Fn11411(m, h+36, h+47)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aB))) = h4
	m.G0 = h + dd
G:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto I
	}
	Fn2144(m, t)
	a = m.M
I:
	if -1 < az {
		goto bH
	}
	aD = b + 208
	h5 = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(z))) = h8
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
	goto g
bn:
	Fn11406(m, Q+4)
	a = m.M
	goto E
bL:
	if aw != 0 {
		c0 = 0
		f4 = Fn3050(m, aw, a2, 1, c0, c0)
		a = m.M
		t = f4
		goto l
	}
	if a2 == 0 {
		t = 20275416
		goto l
	}
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, f6, 16907861)
	a = m.M
	t = f5
	goto l
bN:
	c2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c2 == 20214160 {
		goto bR
	}
	f9 = Fn2627(m, c2, 20214160)
	a = m.M
	if f9 == 0 {
		goto J
	}
bR:
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	if ga != 1 {
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if gb != 20214160 {
		goto m
	}
	gc = Fn4225(m, d)
	a = m.M
	if gc != 0 {
		goto m
	}
	gd = Fn4225(m, t)
	a = m.M
	if gd == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+3836)))
	c5 = c4 + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a5 = d + -8
	*(*int32)(unsafe.Add(a, uint32(c6))) = a5
	c7 = d + -4
	ge = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 | ge&3
	c8 = c3 + 3824
	gf = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = gf + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c4
	*(*int32)(unsafe.Add(a, uint32(c5))) = a5
m:
	gg = Fn2470(m, d, t)
	a = m.M
	az = gg
	goto F
J:
	Fn4147(m, 16960608, 3121)
	a = m.M
	az = -1
	goto F
bO:
	S = b + 208
	aC = Fn12722(m, 8)
	a = m.M
	if aC != 0 {
		goto bS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn11406(m, R+4)
	a = m.M
	goto H
bS:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aC))) = 19765396
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+28)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(de)
	goto G
bK:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aE))) = 19765396
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dj)
	goto g
bp:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto K
	}
	Fn2144(m, aF)
	a = m.M
K:
	goto bq
bT:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gA != 1 {
		goto bU
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dP
	ii = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dO
	ij = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dN
	ik = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dM
	il = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = il
	gB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gB
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = gy
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = gz
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	goto bT
bU:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gC
	goto a
}
func Fn11014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var fo, q, v, aT, bo, cP, fp, C, fq, fr, cQ, w, fs, r, ft, fu int32
	var E, cR, fv, bp, F, b7, fw, G, cS, b8, fx, H, bq, fy, d, cT int32
	var a6, cU, cV, cW, cX, s, br, I, cY, fz, bs, J, b9, fA, K, cZ int32
	var ca, fB, L, bt, fC, e, c0, c1, c2, c3, fD, c4, c5, c6, fE, fF int32
	var D, fG, fH, x, fI, t, fJ, fK, N, c7, fL, bu, O, cb, fM, P int32
	var c8, cc, fN, Q, bv, fO, f, c9, a7, da, db, dc, dd, u, bw, R int32
	var de, fP, bx, S, cd, fQ, T, df, ce, fR, U, by, fS, g, dg, dh int32
	var di, dj, fT, dk, dl, dm, fU, dn, fV, V, do, dp, fW, W, dq, dr int32
	var fX, X, ds, dt, fY, Y, du, aU, dv, cf, fZ, f0, Z, a8, dw, cg int32
	var f1, dx, f2, aa, dy, f3, a9, dz, f4, ab, f5, ac, f6, aV, dA, ch int32
	var f7, f8, ad, ba, dB, f9, dC, ga, ae, dD, gb, bb, dE, gc, af, gd int32
	var ag, ge, dF, bz, bA, dG, ci, ah, bB, b, aW, gf, aX, aY, bC, cj int32
	var dH, gg, ai, ck, gh, aj, y, z, aZ, dI, dJ, cl, cm, bc, bD, cn int32
	var gi, ak, co, gj, al, cp, gk, am, dK, cq, gl, an, bd, gm, p, gn int32
	var gp, bE, cr, bF, gq, bG, gr, h, dL, gs, gt, gu, dM, bH, gv, i int32
	var bI, bJ, gw, j, dN, gx, ao, dO, bK, be, dP, cs, gy, gz, ap, bf int32
	var dQ, ct, gA, dR, gB, aq, gC, ar, gD, as, gE, cu, cv, dS, gF, at int32
	var gG, au, gH, av, dT, a0, dU, cw, gI, gJ, aw, bg, dV, cx, gK, dW int32
	var gL, ax, dX, gM, bh, dY, gN, ay, gO, az, gP, a1, dZ, cy, gQ, gR int32
	var aA, bi, d0, gS, d1, gT, aB, d2, gU, bj, d3, gV, aC, gW, aD, gX int32
	var d4, a2, bL, cz, cA, gY, bk, bM, c, aS, gZ, a3, a4, bN, cB, bO int32
	var g0, d5, g1, aE, cC, g2, g3, aF, A, B, a5, d6, d7, cD, cE, bl int32
	var bP, cF, g4, aG, cG, g5, aH, cH, g6, aI, d8, cI, bQ, g7, g8, aJ int32
	var bR, g9, k, bS, bT, ha, l, o, hb, hc, cJ, bU, cK, bV, hd, bW int32
	var he, n, d9, hf, aK, ea, bm, eb, cL, hg, hh, aL, bn, ec, cM, hi int32
	var ed, hj, aM, hk, aN, hl, aO, hm, cN, cO, ee, hn, aP, ho, aQ, hp int32
	var aR, ef int32
	var eg, eh, bX, ei, ej, ek, el, bY, em, en, eo, ep, bZ, eq, er, es int64
	var et, b0, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, b1, eM, eN, b2, eO, eP, b3, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var b4, fb, fc, b5, fd, fe, b6, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	_ = g0
	fo = m.G0
	q = fo - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aT) < uint32(v) {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cP == 0 {
		goto A
	}
	if bo&1 == 0 {
		goto B
	}
A:
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fp != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if fq != 0 {
		goto D
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a2 = fr
	bL = C
g:
	if uint32(aT) <= uint32(a2) {
		ef = bL
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(cz) < uint32(a2) {
		goto E
	}
	cA = cz
F:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = a2
	bM = bL
G:
	if bk == cA {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(bM) {
		ee = bM
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+bk))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+44+gZ))))
	a4 = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aS+a4<<2)))
	switch bN&255 + -254 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	A = a4 + 2
	if uint32(c) < uint32(A) {
		goto L
	}
	B = int32(uint32(bN)>>2)&63 + base.B2i32(bN&3 != 0)
	a5 = c - A
	if uint32(a5) < uint32(B) {
		goto M
	}
	d6 = 2
	d7 = -1
	cD = B << (uint(d6) % 32)
	cE = aS + A<<(uint(d6)%32)
N:
	if cD == 0 {
		goto j
	}
	bl = d7 + 1
	bP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if a3 == bP&255 {
		goto O
	}
	if a3 == int32(uint32(bP)>>8)&255 {
		goto P
	}
	if a3 == int32(uint32(bP)>>16)&255 {
		goto Q
	}
	if a3 != int32(uint32(bP)>>24) {
		d7 = bl
		cD = cD + -4
		cE = cE + 4
		goto N
	}
	cF = B + A + bl<<2 + 3
	if uint32(cF) < uint32(c) {
		bQ = cF
		goto c
	}
	g4 = m.G0
	aG = g4 - 32
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cF
	e7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = e7 | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = e7 | base.I64_extend_i32_u(aG+12)
	Fn8594(m, 16778292, aG+16, 19775020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	return
k:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d4
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = d4
	a2 = v
	bL = w
	goto g
l:
	if uint32(E) <= uint32(a1) {
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bp+a1<<2)))
	if dZ <= -1 {
		goto S
	}
	cy = cX + a1
	if uint32(E) <= uint32(cy) {
		goto T
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bp+cy<<2)))
	bi = gQ
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d0) <= uint32(bi) {
		goto V
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(gS+bi<<2)))
	if uint32(v) < uint32(d1) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v - d1
	goto a
m:
	if uint32(I) <= uint32(a0) {
		goto X
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bs+a0<<2)))
	if dU <= -1 {
		goto Y
	}
	cw = c6 + a0
	if uint32(I) <= uint32(cw) {
		goto Z
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bs+cw<<2)))
	bg = gI
aa:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dV) <= uint32(bg) {
		goto ab
	}
	cx = fE + 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(gK+bg<<2)))
	if uint32(cx) < uint32(dW) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cx - dW
	goto a
d:
	if uint32(aT) <= uint32(bz) {
		dT = bA
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = bz
	bB = bA
ad:
	if uint32(ci) <= uint32(ah) {
		goto ae
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bB) < uint32(b) {
		goto af
	}
	dS = bB
ag:
	gF = m.G0
	at = gF - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dS
	eW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = eW | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = eW | base.I64_extend_i32_u(at+12)
	Fn8594(m, 16778292, at+16, 19774972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dF
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = dF
	bz = v
	bA = x
	goto d
p:
	if uint32(N) <= uint32(aV) {
		goto ah
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bu+aV<<2)))
	if dA <= -1 {
		goto ai
	}
	ch = dd + aV
	if uint32(N) <= uint32(ch) {
		goto aj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bu+ch<<2)))
	ba = f7
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dB) <= uint32(ba) {
		goto al
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(f9+ba<<2)))
	if uint32(v) < uint32(dC) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v - dC
	goto a
q:
	if uint32(R) <= uint32(aU) {
		goto an
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bx+aU<<2)))
	if dv <= -1 {
		goto ao
	}
	cf = dm + aU
	if uint32(R) <= uint32(cf) {
		goto ap
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bx+cf<<2)))
	a8 = fZ
aq:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dw) <= uint32(a8) {
		goto ar
	}
	cg = fU + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(f1+a8<<2)))
	if uint32(cg) < uint32(dx) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cg - dx
	goto a
at:
	du = 2
	aU = S + int32(uint32(S)>>(uint(du)%32)) + base.B2i32(S&3 != 0) + du
	goto q
au:
	dt = 0
	fY = m.G0
	Y = fY - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dt
	ez = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = ez | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ez | base.I64_extend_i32_u(Y+12)
	Fn8594(m, 16778292, Y+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ds = 2
	aV = O + int32(uint32(O)>>(uint(ds)%32)) + base.B2i32(O&3 != 0) + ds
	goto p
aw:
	dr = 0
	fX = m.G0
	X = fX - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dr
	ey = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = ey | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = ey | base.I64_extend_i32_u(X+12)
	Fn8594(m, 16778292, X+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dq = 2
	a0 = J + int32(uint32(J)>>(uint(dq)%32)) + base.B2i32(J&3 != 0) + dq
	goto m
ay:
	dp = 0
	fW = m.G0
	W = fW - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp
	ex = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = ex | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ex | base.I64_extend_i32_u(W+12)
	Fn8594(m, 16778292, W+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	do = 2
	a1 = F + int32(uint32(F)>>(uint(do)%32)) + base.B2i32(F&3 != 0) + do
	goto l
aA:
	dn = 0
	fV = m.G0
	V = fV - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dn
	ew = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = ew | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ew | base.I64_extend_i32_u(V+12)
	Fn8594(m, 16778292, V+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fF != 1 {
		goto aB
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if fG != 0 {
		goto aC
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bz = fH
	bA = D
	goto d
D:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(s) < uint32(C) {
		goto aD
	}
	if s == C {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	I = s - C
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = fz + C<<2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if J != 255 {
		goto aE
	}
	b9 = cY + 2
	if uint32(b9) < uint32(I) {
		c0 = b9
		goto r
	}
	fA = m.G0
	K = fA - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b9
	ek = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = ek | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ek | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if bo&1 != 0 {
		goto aF
	}
	cQ = 316
aG:
	w = *(*int32)(unsafe.Add(a, uint32(l0+cQ)))
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(fs) <= uint32(w+-1) {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) < uint32(w) {
		goto aH
	}
	if r == w {
		goto aA
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = r - w
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = fv + w<<2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if F != 255 {
		goto aI
	}
	b7 = cR + 2
	if uint32(b7) < uint32(E) {
		cT = b7
		goto s
	}
	fw = m.G0
	G = fw - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b7
	eg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = eg | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = eg | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cQ = 320
	goto aG
s:
	if ft != 0 {
		goto aJ
	}
	a6 = 0
aK:
	cU = *(*int32)(unsafe.Add(a, uint32(bp+cT<<2)))
	if -1 < cU {
		goto aL
	}
	cV = 1
aM:
	if uint32(cV) <= uint32(a6) {
		goto k
	}
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = cW
	cX = a6 + cW
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = cX
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if F != 255 {
		goto az
	}
	a1 = cR + 2
	goto l
aH:
	bq = 19775164
	fy = m.G0
	d = fy - 32
	m.G0 = d
	if uint32(r) < uint32(w) {
		goto aN
	}
	if uint32(r) < uint32(r) {
		goto aO
	}
	bX = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(w) <= uint32(r) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cS = 2
	b8 = F + int32(uint32(F)>>(uint(cS)%32)) + base.B2i32(F&3 != 0) + cS
	if uint32(b8) < uint32(E) {
		cT = b8
		goto s
	}
	fx = m.G0
	H = fx - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b8
	eh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = eh | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = eh | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	ej = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ej | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ej | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	ei = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ei | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ei | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	a6 = fu
	goto aK
aL:
	cV = cU
	goto aM
r:
	c1 = *(*int32)(unsafe.Add(a, uint32(bs+c0<<2)))
	if -1 < c1 {
		goto aQ
	}
	c2 = 1
aR:
	if uint32(br) < uint32(c2) {
		goto aS
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c3
	*(*int32)(unsafe.Add(a, uint32(l2))) = c3
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	c4 = fD + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = c4
	a2 = c4
	bL = C
	goto g
aD:
	bt = 19775164
	fC = m.G0
	e = fC - 32
	m.G0 = e
	if uint32(s) < uint32(C) {
		goto aT
	}
	if uint32(s) < uint32(s) {
		goto aU
	}
	bY = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(C) <= uint32(s) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bY | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cZ = 2
	ca = J + int32(uint32(J)>>(uint(cZ)%32)) + base.B2i32(J&3 != 0) + cZ
	if uint32(ca) < uint32(I) {
		c0 = ca
		goto r
	}
	fB = m.G0
	L = fB - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	el = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = el | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = el | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bY | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	en = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = en | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = en | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	em = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = em | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = em | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c5
	c6 = br + c5
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = c6
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if J != 255 {
		goto ax
	}
	a0 = cY + 2
	goto m
aQ:
	c2 = c1
	goto aR
aC:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) < uint32(D) {
		goto aW
	}
	if u == D {
		goto au
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	R = u - D
	de = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = fP + D<<2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if S != 255 {
		goto aX
	}
	cd = de + 2
	if uint32(cd) < uint32(R) {
		dg = cd
		goto t
	}
	fQ = m.G0
	T = fQ - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cd
	es = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = es | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = es | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(fI) <= uint32(x+-1) {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(x) {
		goto aY
	}
	if t == x {
		goto aw
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	N = t - x
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = fL + x<<2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if O != 255 {
		goto aZ
	}
	cb = c7 + 2
	if uint32(cb) < uint32(N) {
		c9 = cb
		goto u
	}
	fM = m.G0
	P = fM - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cb
	eo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = eo | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = eo | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if fJ != 0 {
		goto a0
	}
	a7 = 0
a1:
	da = *(*int32)(unsafe.Add(a, uint32(bu+c9<<2)))
	if -1 < da {
		goto a2
	}
	db = 1
a3:
	if uint32(db) <= uint32(a7) {
		goto o
	}
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dc
	dd = a7 + dc
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dd
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if O != 255 {
		goto av
	}
	aV = c7 + 2
	goto p
aY:
	bv = 19775164
	fO = m.G0
	f = fO - 32
	m.G0 = f
	if uint32(t) < uint32(x) {
		goto a4
	}
	if uint32(t) < uint32(t) {
		goto a5
	}
	bZ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(x) <= uint32(t) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	c8 = 2
	cc = O + int32(uint32(O)>>(uint(c8)%32)) + base.B2i32(O&3 != 0) + c8
	if uint32(cc) < uint32(N) {
		c9 = cc
		goto u
	}
	fN = m.G0
	Q = fN - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cc
	ep = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = ep | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = ep | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	er = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = er | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = er | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	eq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eq | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eq | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	a7 = fK
	goto a1
a2:
	db = da
	goto a3
t:
	dh = *(*int32)(unsafe.Add(a, uint32(bx+dg<<2)))
	if -1 < dh {
		goto a7
	}
	di = 1
a8:
	if uint32(bw) < uint32(di) {
		goto a9
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dj
	*(*int32)(unsafe.Add(a, uint32(l2))) = dj
	fT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dk = fT + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dk
	bz = dk
	bA = D
	goto d
aW:
	by = 19775164
	fS = m.G0
	g = fS - 32
	m.G0 = g
	if uint32(u) < uint32(D) {
		goto ba
	}
	if uint32(u) < uint32(u) {
		goto bb
	}
	b0 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(D) <= uint32(u) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	df = 2
	ce = S + int32(uint32(S)>>(uint(df)%32)) + base.B2i32(S&3 != 0) + df
	if uint32(ce) < uint32(R) {
		dg = ce
		goto t
	}
	fR = m.G0
	U = fR - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ce
	et = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = et | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = et | base.I64_extend_i32_u(U+12)
	Fn8594(m, 16778292, U+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	ev = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ev | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ev | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	eu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eu | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eu | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dl
	dm = bw + dl
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dm
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if S != 255 {
		goto at
	}
	aU = de + 2
	goto q
a7:
	di = dh
	goto a8
as:
	f5 = m.G0
	ac = f5 - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 19767312
	f6 = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(f6)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn11145(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	f4 = m.G0
	ab = f4 - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a8
	eC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = eC | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eC | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	dy = 0
	f3 = m.G0
	a9 = f3 - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 19781384
	dz = 19630168
	Fn9160(m, dy, a9+8, dz, a9+12, dz, dy, aU, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	f2 = m.G0
	aa = f2 - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aU
	eB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = eB | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eB | base.I64_extend_i32_u(aa+12)
	Fn8594(m, 16778292, aa+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if bw != 0 {
		goto bd
	}
	a8 = dv & 2147483647
	goto aq
ap:
	f0 = m.G0
	Z = f0 - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cf
	eA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = eA | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = eA | base.I64_extend_i32_u(Z+12)
	Fn8594(m, 16778292, Z+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gd = m.G0
	ag = gd - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 19767312
	ge = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(ge)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn11145(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gc = m.G0
	af = gc - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ba
	eF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = eF | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = eF | base.I64_extend_i32_u(af+12)
	Fn8594(m, 16778292, af+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	dD = 0
	gb = m.G0
	bb = gb - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = 19781384
	dE = 19630168
	Fn9160(m, dD, bb+8, dE, bb+12, dE, dD, aV, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ga = m.G0
	ae = ga - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aV
	eE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eE | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eE | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if a7 != 0 {
		goto be
	}
	ba = dA & 2147483647
	goto ak
aj:
	f8 = m.G0
	ad = f8 - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ch
	eD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = eD | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = eD | base.I64_extend_i32_u(ad+12)
	Fn8594(m, 16778292, ad+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dT
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
ae:
	gH = m.G0
	av = gH - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ah
	eY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = eY | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = eY | base.I64_extend_i32_u(av+12)
	Fn8594(m, 16778292, av+16, 19620676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	gG = m.G0
	au = gG - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cu
	eX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = eX | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = eX | base.I64_extend_i32_u(au+12)
	Fn8594(m, 16778292, au+16, 19775084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dG+ah))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+44+gf))))
	aY = bB
bg:
	bC = *(*int32)(unsafe.Add(a, uint32(aW+aY<<2)))
	switch bC&255 + -254 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	y = aY + 2
	if uint32(b) < uint32(y) {
		goto bj
	}
	z = int32(uint32(bC)>>2)&63 + base.B2i32(bC&3 != 0)
	aZ = b - y
	if uint32(aZ) < uint32(z) {
		goto bk
	}
	dI = 2
	dJ = -1
	cl = z << (uint(dI) % 32)
	cm = aW + y<<(uint(dI)%32)
bl:
	if cl == 0 {
		goto e
	}
	bc = dJ + 1
	bD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if aX == bD&255 {
		goto bm
	}
	if aX == int32(uint32(bD)>>8)&255 {
		goto bn
	}
	if aX == int32(uint32(bD)>>16)&255 {
		goto bo
	}
	if aX != int32(uint32(bD)>>24) {
		dJ = bc
		cl = cl + -4
		cm = cm + 4
		goto bl
	}
	cn = z + y + bc<<2 + 3
	if uint32(cn) < uint32(b) {
		bd = cn
		goto b
	}
	gi = m.G0
	ak = gi - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cn
	eI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = eI | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = eI | base.I64_extend_i32_u(ak+12)
	Fn8594(m, 16778292, ak+16, 19775020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	dS = cv
	goto ag
e:
	cu = aY + 1
	if uint32(b) <= uint32(cu) {
		goto bf
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aW+cu<<2)))
	if uint32(cv) < uint32(b) {
		aY = cv
		goto bg
	}
	goto bp
v:
	if uint32(bE) <= uint32(be) {
		goto bq
	}
	dP = *(*int32)(unsafe.Add(a, uint32(cr+be<<2)))
	if dP <= -1 {
		goto br
	}
	cs = be + 1
	if uint32(bE) <= uint32(cs) {
		goto bs
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cr+cs<<2)))
	bf = gy
bt:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dQ) <= uint32(bf) {
		goto bu
	}
	ct = ah + 1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(gA+bf<<2)))
	if uint32(ct) < uint32(dR) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ct - dR
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bK
	if uint32(bK) < uint32(aT) {
		ah = bK
		bB = p
		goto ad
	}
	dT = p
	goto n
x:
	bK = ah + 1
	goto w
bw:
	dO = 2
	be = bF + int32(uint32(bF)>>(uint(dO)%32)) + base.B2i32(bF&3 != 0) + dO
	goto v
bx:
	dN = 0
	gx = m.G0
	ao = gx - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dN
	eS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = eS | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = eS | base.I64_extend_i32_u(ao+12)
	Fn8594(m, 16778292, ao+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bI = 0
	bJ = 19775100
	gw = m.G0
	j = gw - 32
	m.G0 = j
	if uint32(aZ) < uint32(bI) {
		goto by
	}
	if uint32(aZ) < uint32(z) {
		goto bz
	}
	b3 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bI) <= uint32(z) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b3 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b3 | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778123, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bH = 19775116
	gv = m.G0
	i = gv - 32
	m.G0 = i
	if uint32(b) < uint32(y) {
		goto bB
	}
	if uint32(b) < uint32(b) {
		goto bC
	}
	b2 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(y) <= uint32(b) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b2 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if uint32(gn) < uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if p == 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(gp) < uint32(p) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	if uint32(b) < uint32(p) {
		goto bF
	}
	if b == p {
		goto bx
	}
	bE = b - p
	cr = aW + p<<2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if bF != 255 {
		goto bw
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	be = gq + 2
	goto v
b:
	gm = *(*int32)(unsafe.Add(a, uint32(aW+bd<<2)))
	p = gm
	goto y
bh:
	if aX != int32(uint32(bC)>>8)&255 {
		goto e
	}
	ck = aY + 2
	if uint32(ck) < uint32(b) {
		bd = ck
		goto b
	}
	gh = m.G0
	aj = gh - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ck
	eH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = eH | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = eH | base.I64_extend_i32_u(aj+12)
	Fn8594(m, 16778292, aj+16, 19775004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	cj = aX + 2 + aY
	if uint32(b) <= uint32(cj) {
		goto bG
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aW+cj<<2)))
	if dH != 1 {
		p = dH
		goto y
	}
	goto e
bG:
	gg = m.G0
	ai = gg - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cj
	eG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = eG | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = eG | base.I64_extend_i32_u(ai+12)
	Fn8594(m, 16778292, ai+16, 19774988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	dK = 2
	cq = z + y + bc<<(uint(dK)%32) + dK
	if uint32(cq) < uint32(b) {
		bd = cq
		goto b
	}
	gl = m.G0
	an = gl - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cq
	eL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = eL | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = eL | base.I64_extend_i32_u(an+12)
	Fn8594(m, 16778292, an+16, 19775036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cp = z + y + bc<<2 + 1
	if uint32(cp) < uint32(b) {
		bd = cp
		goto b
	}
	gk = m.G0
	am = gk - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cp
	eK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = eK | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = eK | base.I64_extend_i32_u(am+12)
	Fn8594(m, 16778292, am+16, 19775052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	co = bc<<2 + (z + y)
	if uint32(co) < uint32(b) {
		bd = co
		goto b
	}
	gj = m.G0
	al = gj - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = co
	eJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = eJ | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = eJ | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19775068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gs = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	m.T0[gt].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, q, cP+(gs+-1)&-8+8, dG, ci, ah, aT)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if gu == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(dM) <= uint32(ah) {
		goto x
	}
	bK = dM
	goto w
bF:
	bG = 19775148
	gr = m.G0
	h = gr - 32
	m.G0 = h
	if uint32(b) < uint32(p) {
		goto bH
	}
	if uint32(b) < uint32(b) {
		goto bI
	}
	b1 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(p) <= uint32(b) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b1 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778123, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b1 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	eN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eN | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eN | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	eM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eM | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eM | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b2 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	eP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eP | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eP | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	eO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eO | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eO | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b3 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b3 | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aZ
	eR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eR | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eR | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aZ
	eQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eQ | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eQ | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778741, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	gD = m.G0
	as = gD - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 19767312
	gE = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(gE)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn11145(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gC = m.G0
	ar = gC - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bf
	eV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = eV | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = eV | base.I64_extend_i32_u(ar+12)
	Fn8594(m, 16778292, ar+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gB = m.G0
	aq = gB - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = be
	eU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = eU | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = eU | base.I64_extend_i32_u(aq+12)
	Fn8594(m, 16778292, aq+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bf = dP & 2147483647
	goto bt
bs:
	gz = m.G0
	ap = gz - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cs
	eT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = eT | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = eT | base.I64_extend_i32_u(ap+12)
	Fn8594(m, 16778292, ap+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gO = m.G0
	az = gO - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 19767312
	gP = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+28)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = az + 12
	Fn11145(m, az+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gN = m.G0
	ay = gN - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bg
	e1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = e1 | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = e1 | base.I64_extend_i32_u(ay+12)
	Fn8594(m, 16778292, ay+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	dX = 0
	gM = m.G0
	bh = gM - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 19781384
	dY = 19630168
	Fn9160(m, dX, bh+8, dY, bh+12, dY, dX, a0, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gL = m.G0
	ax = gL - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = a0
	e0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = e0 | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = e0 | base.I64_extend_i32_u(ax+12)
	Fn8594(m, 16778292, ax+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if br != 0 {
		goto bK
	}
	bg = dU & 2147483647
	goto aa
Z:
	gJ = m.G0
	aw = gJ - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cw
	eZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = eZ | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = eZ | base.I64_extend_i32_u(aw+12)
	Fn8594(m, 16778292, aw+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gW = m.G0
	aD = gW - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 19767312
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+28)) = uint16(gX)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aD + 12
	Fn11145(m, aD+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gV = m.G0
	aC = gV - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bi
	e4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = e4 | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = e4 | base.I64_extend_i32_u(aC+12)
	Fn8594(m, 16778292, aC+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	d2 = 0
	gU = m.G0
	bj = gU - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 19781384
	d3 = 19630168
	Fn9160(m, d2, bj+8, d3, bj+12, d3, d2, a1, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gT = m.G0
	aB = gT - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a1
	e3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = e3 | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = e3 | base.I64_extend_i32_u(aB+12)
	Fn8594(m, 16778292, aB+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if a6 != 0 {
		goto bL
	}
	bi = dZ & 2147483647
	goto U
T:
	gR = m.G0
	aA = gR - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cy
	e2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = e2 | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = e2 | base.I64_extend_i32_u(aA+12)
	Fn8594(m, 16778292, aA+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
E:
	cA = a2
	goto F
H:
	hp = m.G0
	aR = hp - 32
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cA
	fn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = fn | base.I64_extend_i32_u(aR+8)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = fn | base.I64_extend_i32_u(aR+12)
	Fn8594(m, 16778292, aR+16, 19620676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	ho = m.G0
	aQ = ho - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cN
	fm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = fm | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = fm | base.I64_extend_i32_u(aQ+12)
	Fn8594(m, 16778292, aQ+16, 19775084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	hn = m.G0
	aP = hn - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = ee
	fl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = fl | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = fl | base.I64_extend_i32_u(aP+12)
	Fn8594(m, 16778292, aP+16, 19774972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto bN
bO:
	ee = cO
	goto i
z:
	cN = a4 + 1
	if uint32(c) <= uint32(cN) {
		goto bM
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aS+cN<<2)))
	if uint32(cO) < uint32(c) {
		a4 = cO
		goto I
	}
	goto bO
j:
	if bo&1 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
f:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if uint32(hb) < uint32(o) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if o == 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(o) <= uint32(hc) {
		goto bQ
	}
bP:
	cJ = bk + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cJ
	if cJ != aT {
		bk = cJ
		bM = o
		goto G
	}
	ef = o
	goto h
J:
	if a3 != int32(uint32(bN)>>8)&255 {
		goto j
	}
	cC = a4 + 2
	if uint32(c) <= uint32(cC) {
		goto bR
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aS+cC<<2)))
	o = g2
	goto f
K:
	cB = a3 + 2 + a4
	if uint32(c) <= uint32(cB) {
		goto bS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS+cB<<2)))
	g0 = base.B2i32(bO != 1)
	if bO != 1 {
		goto bT
	}
	if bo&1 == 0 {
		goto z
	}
bT:
	if bO != 1 {
		goto bU
	}
	d5 = 0
bV:
	o = d5
	goto f
bS:
	g1 = m.G0
	aE = g1 - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cB
	e5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = e5 | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = e5 | base.I64_extend_i32_u(aE+12)
	Fn8594(m, 16778292, aE+16, 19774988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	d5 = bO
	goto bV
bR:
	g3 = m.G0
	aF = g3 - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cC
	e6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = e6 | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = e6 | base.I64_extend_i32_u(aF+12)
	Fn8594(m, 16778292, aF+16, 19775004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bS = 0
	bT = 19775100
	ha = m.G0
	l = ha - 32
	m.G0 = l
	if uint32(a5) < uint32(bS) {
		goto bW
	}
	if uint32(a5) < uint32(B) {
		goto bX
	}
	b5 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bS) <= uint32(B) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b5 | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778123, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bR = 19775116
	g9 = m.G0
	k = g9 - 32
	m.G0 = k
	if uint32(c) < uint32(A) {
		goto bZ
	}
	if uint32(c) < uint32(c) {
		goto b0
	}
	b4 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(A) <= uint32(c) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b4 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b4 | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778123, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	g8 = m.G0
	aJ = g8 - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cI
	fa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = fa | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = fa | base.I64_extend_i32_u(aJ+12)
	Fn8594(m, 16778292, aJ+16, 19775036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g7 = *(*int32)(unsafe.Add(a, uint32(aS+bQ<<2)))
	o = g7
	goto f
Q:
	d8 = 2
	cI = B + A + bl<<(uint(d8)%32) + d8
	if uint32(c) <= uint32(cI) {
		goto b2
	}
	bQ = cI
	goto c
P:
	cH = B + A + bl<<2 + 1
	if uint32(cH) < uint32(c) {
		bQ = cH
		goto c
	}
	g6 = m.G0
	aI = g6 - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cH
	e9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = e9 | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = e9 | base.I64_extend_i32_u(aI+12)
	Fn8594(m, 16778292, aI+16, 19775052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cG = bl<<2 + (B + A)
	if uint32(cG) < uint32(c) {
		bQ = cG
		goto c
	}
	g5 = m.G0
	aH = g5 - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cG
	e8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = e8 | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = e8 | base.I64_extend_i32_u(aH+12)
	Fn8594(m, 16778292, aH+16, 19775068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b4 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b4 | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	fc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fc | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fc | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	fb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fb | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fb | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778741, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a5
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b5 | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a5
	fe = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fe | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fe | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a5
	fd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fd | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fd | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778741, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	if uint32(c) < uint32(o) {
		goto b3
	}
	if c == o {
		goto b4
	}
	bU = c - o
	cK = aS + o<<2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if bV != 255 {
		goto b5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bm = hd + 2
b6:
	if uint32(bU) <= uint32(bm) {
		goto b7
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cK+bm<<2)))
	if eb <= -1 {
		goto b8
	}
	cL = bm + 1
	if uint32(bU) <= uint32(cL) {
		goto b9
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cK+cL<<2)))
	bn = hg
ca:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ec) <= uint32(bn) {
		goto cb
	}
	cM = bk + 1
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(hi+bn<<2)))
	if uint32(cM) < uint32(ed) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cM - ed
	goto a
b5:
	ea = 2
	bm = bV + int32(uint32(bV)>>(uint(ea)%32)) + base.B2i32(bV&3 != 0) + ea
	goto b6
b4:
	d9 = 0
	hf = m.G0
	aK = hf - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = d9
	fh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = fh | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = fh | base.I64_extend_i32_u(aK+12)
	Fn8594(m, 16778292, aK+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	bW = 19775148
	he = m.G0
	n = he - 32
	m.G0 = n
	if uint32(c) < uint32(o) {
		goto cd
	}
	if uint32(c) < uint32(c) {
		goto ce
	}
	b6 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(o) <= uint32(c) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b6 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b6 | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778123, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b6 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b6 | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	fg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fg | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fg | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ff = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ff | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ff | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778741, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	hl = m.G0
	aO = hl - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 19767312
	hm = 1
	*(*uint16)(unsafe.Add(a, uint32(aO)+28)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aO + 12
	Fn11145(m, aO+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	hk = m.G0
	aN = hk - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bn
	fk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = fk | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = fk | base.I64_extend_i32_u(aN+12)
	Fn8594(m, 16778292, aN+16, 19775132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	hj = m.G0
	aM = hj - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bm
	fj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = fj | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = fj | base.I64_extend_i32_u(aM+12)
	Fn8594(m, 16778292, aM+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	bn = eb & 2147483647
	goto ca
b9:
	hh = m.G0
	aL = hh - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cL
	fi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = fi | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = fi | base.I64_extend_i32_u(aL+12)
	Fn8594(m, 16778292, aL+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, eH, eI, eJ, eK, eL, bj, bk, cr, G, aa, ab, ac, cs, ct, cu int64
	var cv, aw, cw, cx, cy, cz, cA, cB, cC, eM, eN, eO, eP, eQ, eR, cD int64
	var cE, cF, cG, eS, cH, cI, cJ, ax, cK, cL, cM, cN, cO, cP, H, I int64
	var cQ, eT, bl, cR, cS, cT, bm, bn, cU, bo, cV, cW, cX, ay, bp, cY int64
	var ad, az, cZ, c0, bq, c1, br, c2, c3, c4, aA, bs, c5, bt, aB, bu int64
	var ae, bv, bw, bx, aC, by, c6, c7, bz, c8, c9, bA, da, bB, db, dc int64
	var eU, eV, eW, eX, J, bC, bD, aD, aE, dd, bE, de, df, dg, af, dh int64
	var bF, ag, i, l, di, bG, K, dj, dk, aF, dl, dm, dn, do, dp, eY int64
	var dq, aG, eZ, dr, ds, e0, dt, du, bH, dv, e1, dw, dx, dy, dz, dA int64
	var dB, aH, e2, bI, e3, e4, dC int64
	var e5, b, dD, aI, x, ah, e6, e7, aJ, e8, bJ, q, d, dE, t, dF int32
	var aK, y, ai, e9, bK, bL, L, fa, bM, fb, bN, fc, bO, fd, bP, fe int32
	var bQ, ff, bR, fg, dG, dH, o, p, fh, fi, aL, aM, aN, f, fj, dI int32
	var fk, z, fl, fm, fn, fo, fp, fq, fr, A, fs, ft, fu, fv, fw, fx int32
	var fy, dJ, bS, dK, bT, dL, fz, fA, dM, u, aO, N, O, dN, aP, bU int32
	var aj, fB, fC, dO, ak, fD, fE, P, bV, aQ, fF, fG, g, h, Q, bW int32
	var dP, al, am, dQ, bX, fH, dR, bY, bZ, b0, aR, fI, B, b1, dS, fJ int32
	var dT, b2, fK, fL, fM, fN, fO, fP, b3, dU, b4, fQ, fR, b5, b6, b7 int32
	var j, fS, k, e, b8, aS, dV, dW, dX, an, aT, fT, dY, dZ, v, R int32
	var n, fU, aU, fV, c, fW, ao, d0, aV, d1, d2, d3, ap, aW, fX, d4 int32
	var d5, aX, b9, d6, r, s, S, aY, aZ, d7, d8, a0, fY, a1, T, a2 int32
	var fZ, d9, ea, ca, cb, eb, a3, C, ec, ed, ee, ef, eg, a4, eh, U int32
	var cc, cd, f0, ei, ej, a5, a6, a7, a8, f1, ek, D, el, em, en, a9 int32
	var ba, f2, E, f3, f4, f5, f6, f7, f8, V, W, bb, ce, f9, cf, cg int32
	var bc, eo, bd, ga, ep, X, ch, aq, be, eq, er, es, ci, Y, bf, cj int32
	var ck, cl, gb, bg, ar, as, w, et, eu, Z, at, gc, ev, gd, F, cm int32
	var ew, ex, au, ge, cn, ey, ez, gf, co, gg, cp, gh, eA, eB, bh, bi int32
	var eC, eD int32
	var gi, gj, eE, gk, gl, av, eF, eG float64
	_, _, _, _ = e6, e9, fg, gh
	cq = 0
	e5 = m.G0
	b = e5 - 128
	m.G0 = b
	dD = l4 & 255
	if dD == 45 {
		goto T
	}
	if dD != 78 {
		bJ = l4
		q = 1
		d = l3
		goto x
	}
	if l5 != 0 {
		goto U
	}
	eC = l3
	eD = 11
	dC = cq
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eC
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
c:
	m.G0 = b + 128
	return
m:
	if uint32(x) < uint32(l2) {
		goto W
	}
	co = x
X:
	if uint32(x) < uint32(l2) {
		goto Y
	}
	bh = co
	bi = 6
n:
	eC = bh
	eD = bi
	dC = base.I64_extend_i32_u(aI)
	goto V
x:
	dE = bJ & 255
	if dE == 48 {
		goto Z
	}
	if dE == 73 {
		goto aa
	}
	if uint32((bJ+-49)&255) < 9 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 60129542141
	goto c
T:
	aJ = l3 + 1
	if uint32(aJ) < uint32(l2) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 30064771069
	goto c
U:
	aI = l3 + 3
	x = l3 + 1
	ah = l3 + 2
	e6 = base.B2i32(uint32(l2) <= uint32(ah))
	if uint32(l2) <= uint32(ah) {
		goto m
	}
	if uint32(aI) < uint32(x) {
		goto m
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if e7 != 20065 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9221120237041090560
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto c
ac:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	bJ = e8
	q = 0
	d = aJ
	goto x
ad:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gf
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
b:
	if uint32(l2) < uint32(l3) {
		goto ae
	}
	j = l1 + l3
	if l2 == l3 {
		k = 0
		goto z
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch fS + -43 {
	case 0:
		goto d
	default:
		k = 0
	case 2:
		goto af
	}
z:
	e = l2 - l3
	if uint32(e) <= uint32(k) {
		goto d
	}
	b8 = e - k
	if uint32(b8) < 8 {
		an = k
		ay = 0
		goto A
	}
	aS = k
	dV = b8
	bn = 0
ag:
	cU = *(*int64)(unsafe.Add(a, uint32(j+aS)))
	bo = cU + -3472328296227680304
	if (cU+5063812098665367110|bo)&-9187201950435737472 != 0 {
		an = aS
		ay = bn
		goto A
	}
	cV = bo*10 + int64(uint64(bo)>>8)
	cW = 1095216660735
	cX = int64(uint64(int64(uint64(cV)>>16)&cW*42949672960001+cV&cW*4294967296000100)>>32) + bn*100000000
	dW = aS + 8
	dX = dV + -8
	if 7 < uint32(dX) {
		aS = dW
		dV = dX
		bn = cX
		goto ag
	}
	an = dW
	ay = cX
A:
	if uint32(e) <= uint32(an) {
		v = an
		ad = ay
		goto B
	}
	aT = an
	bp = ay
ah:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+aT))))
	dY = fT + -48
	if 9 < uint32(dY&255) {
		v = aT
		ad = bp
		goto B
	}
	cY = bp*10 + base.I64_extend_i32_u(dY)&255
	dZ = aT + 1
	if uint32(dZ) < uint32(e) {
		aT = dZ
		bp = cY
		goto ah
	}
	v = e
	ad = cY
B:
	if v == k {
		goto d
	}
	R = j + k
	n = v - k
	if uint32(n) <= 1 {
		goto C
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fU != 48 {
		goto C
	}
d:
	ba = b + 24
	f2 = m.G0
	E = f2 - 32
	m.G0 = E
	if uint32(l2) <= uint32(l3) {
		goto ai
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	Fn11270(m, E+12, l1, l2, l3, f3, l5)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if f4 != -1 {
		goto aj
	}
	Fn8594(m, 19760144, 207, 19760248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if 4294967279 < uint32(d) {
		goto D
	}
	aN = d + 16
	if uint32(l2) < uint32(aN) {
		goto D
	}
	f = l1 + d
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 246 <= uint32((fj+-58)&255) {
		goto ak
	}
	g = 0
	h = 1
a:
	eQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(f)))
	Q = g + d
	if uint32(l2) <= uint32(Q) {
		goto al
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	if bW == 46 {
		goto b
	}
	if bW == 69 {
		goto b
	}
	if bW == 101 {
		goto b
	}
al:
	cD = eR & 1085102592571150095
	if h == 0 {
		goto am
	}
	cE = cD << (uint(base.I64_extend_i32_u(g*56)) % 64) * 2561
	cF = 1095216660735
	cG = int64(uint64(int64(uint64(cE)>>8)&cF*4294967296000100+int64(uint64(cE)>>24)&cF*42949672960001) >> 32)
	if q == 0 {
		am = Q
		I = cG
		goto j
	}
	al = Q
	H = cG
o:
	if H < 0 {
		dQ = al
		cQ = H
		goto E
	}
	b5 = l3
	b6 = -1
	b7 = al
	bm = H
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	goto c
Z:
	aL = d + 1
	if uint32(l2) <= uint32(aL) {
		goto y
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	if uint32((aM+-48)&255) < 10 {
		goto an
	}
	if aM == 46 {
		goto b
	}
	if aM == 69 {
		goto b
	}
	if aM != 101 {
		goto y
	}
	goto b
aa:
	t = b + 24
	if l5 != 0 {
		goto ao
	}
	if q != 0 {
		goto ap
	}
	dF = 13
aq:
	o = d
	p = dF
e:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
ar:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fh != 0 {
		goto ad
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fi
	gi = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto c
ao:
	aK = d + 8
	y = d + 1
	ai = d + 7
	e9 = base.B2i32(uint32(l2) <= uint32(ai))
	if uint32(l2) <= uint32(ai) {
		goto p
	}
	if uint32(aK) < uint32(y) {
		goto p
	}
	bK = l1 + y
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(bK+6))))
	eJ = int64(*(*uint16)(unsafe.Add(a, uint32(bK+4))))
	if eH|(eI<<48|eJ<<32) != 34186468354778734 {
		goto p
	}
	if q != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -4503599627370496
at:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto ar
ap:
	dF = 11
	goto aq
p:
	if uint32(y) < uint32(l2) {
		goto au
	}
	bL = y
av:
	if uint32(l2) <= uint32(y) {
		goto f
	}
	L = 10
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if fa == 110 {
		goto aw
	}
	o = y
	p = L
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 9218868437227405312
	goto at
au:
	bL = l2
	goto av
f:
	o = bL
	p = 6
	goto e
aw:
	bM = d + 2
	if uint32(l2) <= uint32(bM) {
		goto f
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bM))))
	if fb != 102 {
		o = bM
		p = L
		goto e
	}
	bN = d + 3
	if uint32(l2) <= uint32(bN) {
		goto f
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bN))))
	if fc != 105 {
		o = bN
		p = L
		goto e
	}
	bO = d + 4
	if uint32(l2) <= uint32(bO) {
		goto f
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bO))))
	if fd != 110 {
		o = bO
		p = L
		goto e
	}
	bP = d + 5
	if uint32(l2) <= uint32(bP) {
		goto f
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bP))))
	if fe != 105 {
		o = bP
		p = L
		goto e
	}
	bQ = d + 6
	if uint32(l2) <= uint32(bQ) {
		goto f
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bQ))))
	if ff != 116 {
		o = bQ
		p = L
		goto e
	}
	if uint32(l2) <= uint32(ai) {
		o = bL
		p = 6
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	fg = base.B2i32(bR == 121)
	if bR == 121 {
		goto ax
	}
	dG = 10
ay:
	if bR == 121 {
		goto az
	}
	dH = ai
aA:
	o = dH
	p = dG
	goto e
ax:
	dG = 6
	goto ay
az:
	dH = aK
	goto aA
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 60129542141
	goto c
E:
	bX = 0
	fH = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fH
	eT = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	dR = 4
	bY = bX
	bZ = bX
	b0 = bX
	bl = cQ
aB:
	if bZ != b0 {
		b3 = dR
		dU = b0
		goto G
	}
	aR = b + 72
	fI = m.G0
	B = fI - 16
	m.G0 = B
	b1 = 4
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dT = dS << 1
	if uint32(b1) < uint32(dT) {
		goto aC
	}
	b2 = b1
aD:
	Fn11364(m, B+b1, dS, fJ, b2)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fK != 1 {
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, fL, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 9223372036854775808 < uint64(I) {
		dQ = am
		cQ = I
		goto E
	}
	b5 = l3
	b6 = -1
	b7 = am
	bm = 0 - I
	goto F
H:
	dN = d + 4300
	if uint32(dN) < uint32(d) {
		goto aF
	}
	aP = dN
aG:
	if uint32(aP) <= uint32(O) {
		ak = O
		goto I
	}
	if uint32(l2) < uint32(O) {
		goto aH
	}
	bU = l2
aI:
	aj = O
aJ:
	if bU != aj {
		goto aK
	}
	aQ = bU
J:
	Fn11264(m, b+48, l1, l2, d, aQ, q, 0, cC)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fF == 0 {
		goto aL
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fG
	eM = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto c
h:
	cs = 1085102592571150095
	ct = 2561
	cu = eL & cs * ct
	cv = 8
	aw = 1095216660735
	cw = 4294967296000100
	cx = 24
	cy = 42949672960001
	cz = 32
	cA = eK & cs * ct
	cB = ac*(int64(uint64(int64(uint64(cu)>>(uint(cv)%64))&aw*cw+int64(uint64(cu)>>(uint(cx)%64))&aw*cy)>>(uint(cz)%64))*100000000+int64(uint64(int64(uint64(cA)>>(uint(cv)%64))&aw*cw+int64(uint64(cA)>>(uint(cx)%64))&aw*cy)>>(uint(cz)%64))) + ab
	if q == 0 {
		am = N
		I = cB
		goto j
	}
	al = N
	H = cB
	goto o
k:
	if uint32(l2) <= uint32(u) {
		N = u
		ab = G
		ac = aa
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if uint32((aO+-48)&255) < 10 {
		O = u
		cC = G
		goto H
	}
	if aO == 46 {
		goto b
	}
	if aO == 69 {
		goto b
	}
	if aO == 101 {
		goto b
	}
	N = u
	ab = G
	ac = aa
	goto h
aM:
	u = d + 19
	G = bk*10 + base.I64_extend_i32_u(dL)&15
	aa = 1000
	goto k
D:
	Fn11263(m, b+24, l1, l2, d)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch fz {
	default:
	case 1:
		goto b
	case 2:
		goto aN
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if q != 0 {
		al = dM
		H = cr
		goto o
	}
	am = dM
	I = cr
	goto j
ak:
	dI = 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((fk+-58)&255) < 246 {
		g = dI
		h = dI
		goto a
	}
	z = 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(246 <= uint32((fl+-58)&255)) {
		g = 2
		h = z
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if !(246 <= uint32((fm+-58)&255)) {
		g = 3
		h = z
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if !(246 <= uint32((fn+-58)&255)) {
		g = 4
		h = z
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(246 <= uint32((fo+-58)&255)) {
		g = 5
		h = z
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if !(246 <= uint32((fp+-58)&255)) {
		g = 6
		h = z
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if !(246 <= uint32((fq+-58)&255)) {
		g = 7
		h = z
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(246 <= uint32((fr+-58)&255)) {
		g = 8
		h = z
		goto a
	}
	A = 0
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if !(246 <= uint32((fs+-58)&255)) {
		g = 9
		h = A
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if !(246 <= uint32((ft+-58)&255)) {
		g = 10
		h = A
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if !(246 <= uint32((fu+-58)&255)) {
		g = 11
		h = A
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if !(246 <= uint32((fv+-58)&255)) {
		g = 12
		h = A
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if !(246 <= uint32((fw+-58)&255)) {
		g = 13
		h = A
		goto a
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if !(246 <= uint32((fx+-58)&255)) {
		g = 14
		h = A
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if !(246 <= uint32((fy+-58)&255)) {
		g = 15
		h = A
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eL = *(*int64)(unsafe.Add(a, uint32(f)))
	if !(uint32(aN) < uint32(l2)) {
		N = l2
		ab = 0
		ac = 1
		goto h
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if !(uint32((dJ+-48)&255) <= 9) {
		u = aN
		G = 0
		aa = 1
		goto k
	}
	bj = base.I64_extend_i32_u(dJ) & 15
	bS = d + 17
	if !(uint32(bS) < uint32(l2)) {
		N = l2
		ab = bj
		ac = 10
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bS))))
	if !(uint32((dK+-48)&255) <= 9) {
		u = bS
		G = bj
		aa = 10
		goto k
	}
	bk = bj*10 + base.I64_extend_i32_u(dK)&15
	bT = d + 18
	if !(uint32(bT) < uint32(l2)) {
		N = l2
		ab = bk
		ac = 100
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bT))))
	if uint32((dL+-48)&255) <= 9 {
		goto aM
	}
	u = bT
	G = bk
	aa = 100
	goto k
aN:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = fA
	cC = cq
	goto H
aL:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eP
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ
	goto c
aO:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509437
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4301
	goto c
q:
	if uint32(l2) <= uint32(P) {
		aQ = P
		goto J
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+P))))
	if bV == 46 {
		goto b
	}
	if bV == 69 {
		goto b
	}
	if bV == 101 {
		goto b
	}
	aQ = P
	goto J
I:
	if uint32(l2) <= uint32(ak) {
		P = ak
		goto q
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[94]))))
	if fE != 0 {
		goto aO
	}
	P = ak
	goto q
aF:
	aP = -1
	goto aG
aH:
	bU = O
	goto aI
aP:
	ak = aP
	goto I
aK:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aj))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[94]))))
	if fC != 1 {
		P = aj
		goto q
	}
	dO = aj + 1
	if uint32(dO) < uint32(aP) {
		aj = dO
		goto aJ
	}
	goto aP
am:
	dP = g << 3
	eS = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[95])))
	cH = 2561
	cI = cD * cH
	cJ = 8
	ax = 1095216660735
	cK = 4294967296000100
	cL = 24
	cM = 42949672960001
	cN = 32
	cO = eQ & 1085102592571150095 << (uint(base.I64_extend_i32_u(128-dP)) % 64) * cH
	cP = eS*int64(uint64(int64(uint64(cI)>>(uint(cJ)%64))&ax*cK+int64(uint64(cI)>>(uint(cL)%64))&ax*cM)>>(uint(cN)%64)) + int64(uint64(int64(uint64(cO)>>(uint(cJ)%64))&ax*cK+int64(uint64(cO)>>(uint(cL)%64))&ax*cM)>>(uint(cN)%64))
	if q == 0 {
		am = Q
		I = cP
		goto j
	}
	al = Q
	H = cP
	goto o
aQ:
	cS = base.I64_extend_i32_u(b4)
	if q != 0 {
		goto aR
	}
	cT = cS
aS:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b5 = fQ
	b6 = fR
	b7 = dQ
	bm = cT
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b3+bY))) = base.I32_wrap_i64(bl)
	b4 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	cR = int64(uint64(bl) >> 32)
	if cR != 0 {
		dR = b3
		bY = bY + 4
		bZ = b4
		b0 = dU
		bl = cR
		goto aB
	}
	goto aQ
aT:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b3 = fO
	dU = fP
	goto G
aC:
	b2 = dT
	goto aD
aE:
	fN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b2
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = fN
	m.G0 = B + 16
	goto aT
aR:
	cT = cS | 8589934592
	goto aS
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ez
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ey
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = eG
	ez = -2
	goto K
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	if i <= -23 {
		Z = w
		goto g
	}
	if 37 < i {
		Z = w
		goto g
	}
	if 9007199254740992 < uint64(l) {
		Z = w
		goto g
	}
	if w != 0 {
		Z = w
		goto g
	}
	if i < 23 {
		goto aU
	}
	di = 0
	bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)<<3)+uint32(_consts[96])))
	K = 32
	dj = int64(uint64(bG) >> (uint(K) % 64))
	dk = int64(uint64(l) >> (uint(K) % 64))
	aF = 4294967295
	dl = bG & aF
	dm = l & aF
	dn = dl * dm
	do = int64(uint64(dn)>>(uint(K)%64)) + dl*dk
	dp = do&aF + dj*dm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di*l + di*bG + dj*dk + int64(uint64(do)>>(uint(K)%64)) + int64(uint64(dp)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp<<(uint(K)%64) | dn&aF
	et = 0
	eY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if eY != 0 {
		Z = et
		goto g
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(dq) {
		Z = et
		goto g
	}
	av = base.F64_mul(base.F64_convert_i64_u(dq), float64(1e+22))
s:
	if k != 0 {
		goto aV
	}
	eF = av
aW:
	ey = cb + l3
	eG = eF
	goto L
i:
	if uint32(n) <= uint32(V) {
		bc = W
		aD = J
		goto M
	}
	bb = V
	ce = W
	bC = J
aX:
	if ce != 0 {
		goto aY
	}
	ar = bb
	as = n
	ag = bC
l:
	w = 1
	i = base.I64_extend_i32_u(as) - base.I64_extend_i32_u(ar) + by
	l = ag
	goto r
C:
	if uint32(e) <= uint32(v) {
		goto N
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	if fW != 46 {
		goto N
	}
	ao = v + 1
	d0 = e - ao
	if 8 <= uint32(d0) {
		goto aZ
	}
	ap = ao
	aA = ad
O:
	if uint32(e) <= uint32(ap) {
		aX = ap
		bt = aA
		goto P
	}
	aW = ap
	bs = aA
a0:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+aW))))
	d4 = fX + -48
	if 9 < uint32(d4&255) {
		aX = aW
		bt = bs
		goto P
	}
	c5 = bs*10 + base.I64_extend_i32_u(d4)&255
	d5 = aW + 1
	if uint32(d5) < uint32(e) {
		aW = d5
		bs = c5
		goto a0
	}
	aX = e
	bt = c5
P:
	b9 = aX - ao
	if b9 == 0 {
		goto d
	}
	r = aX
	aB = 0 - base.I64_extend_i32_u(b9)
	bu = bt
	s = b9
	S = j + ao
a1:
	aY = s + n
	if uint32(e) <= uint32(r) {
		goto a2
	}
	if r == 0 {
		goto d
	}
	if aY == 0 {
		goto d
	}
	aZ = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	if uint32((d7+-65)&255) < 26 {
		goto a3
	}
	d8 = aZ
a4:
	if (d8|d7)&255 == 101 {
		goto a5
	}
	cb = r
	aC = aB
	by = 0
Q:
	eb = 0
	if uint32(aY) < 20 {
		w = eb
		i = aC
		l = bu
		goto r
	}
	a3 = aY + -19
	C = k
a6:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	if ec != 48 {
		goto a7
	}
	ed = C + 1
	if uint32(ed) < uint32(e) {
		C = ed
		goto a6
	}
	ee = a3 - b8
	if uint32(a3) < uint32(ee) {
		goto a8
	}
	ef = ee
a9:
	a5 = e
	a6 = e
	a7 = ef
t:
	if uint32(a7) <= uint32(a6-a5) {
		w = eb
		i = aC
		l = bu
		goto r
	}
	a8 = 0
ba:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(R+a8))))
	if f1 != 48 {
		D = a8
		goto bb
	}
	ek = a8 + 1
	if n != ek {
		a8 = ek
		goto ba
	}
	D = n
bb:
	el = 19
	if uint32(n-D) <= 7 {
		V = D
		W = el
		J = 0
		goto i
	}
	c6 = 0
	c7 = *(*int64)(unsafe.Add(a, uint32(R+D)))
	bz = c7 + -3472328296227680304
	if (c7+5063812098665367110|bz)&-9187201950435737472 != c6 {
		V = D
		W = el
		J = c6
		goto i
	}
	c8 = bz*10 + int64(uint64(bz)>>8)
	c9 = 1095216660735
	bA = int64(uint64(int64(uint64(c8)>>16)&c9*42949672960001+c8&c9*4294967296000100) >> 32)
	em = 11
	en = 8
	a9 = D + en
	if uint32(en) <= uint32(n-a9) {
		goto bc
	}
	V = a9
	W = em
	J = bA
	goto i
ae:
	aU = 19760388
	fV = m.G0
	c = fV - 32
	m.G0 = c
	if uint32(l2) < uint32(l3) {
		goto bd
	}
	if uint32(l2) < uint32(l2) {
		goto be
	}
	az = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l3) <= uint32(l2) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	k = 1
	goto z
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	c0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	cZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d6 = 0
	r = v
	aB = 0
	bu = ad
	s = d6
	S = d6
	goto a1
aZ:
	aV = ao
	bq = ad
	d1 = d0
bg:
	c1 = *(*int64)(unsafe.Add(a, uint32(j+aV)))
	br = c1 + -3472328296227680304
	if (c1+5063812098665367110|br)&-9187201950435737472 != 0 {
		ap = aV
		aA = bq
		goto O
	}
	c2 = br*10 + int64(uint64(br)>>8)
	c3 = 1095216660735
	c4 = int64(uint64(int64(uint64(c2)>>16)&c3*42949672960001+c2&c3*4294967296000100)>>32) + bq*100000000
	d2 = aV + 8
	d3 = d1 + -8
	if 7 < uint32(d3) {
		aV = d2
		bq = c4
		d1 = d3
		goto bg
	}
	ap = d2
	aA = c4
	goto O
a5:
	a0 = r + 1
	if uint32(e) <= uint32(a0) {
		a1 = aZ
		T = a0
		goto u
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(j+a0))))
	switch fY + -43 {
	case 0:
		goto bh
	default:
		a1 = aZ
		T = a0
	case 2:
		goto bi
	}
u:
	if uint32(e) <= uint32(T) {
		goto d
	}
	a2 = T
	ae = 0
bj:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+a2))))
	d9 = fZ + -48
	if 9 < uint32(d9&255) {
		ca = a2
		bw = ae
		goto bk
	}
	if ae < 268435456 {
		goto bl
	}
	bv = ae
bm:
	ea = a2 + 1
	if uint32(ea) < uint32(e) {
		a2 = ea
		ae = bv
		goto bj
	}
	ca = e
	bw = bv
bk:
	if ca == T {
		goto d
	}
	if a1 != 0 {
		goto bn
	}
	bx = bw
bo:
	cb = ca
	aC = bx + aB
	by = bx
	goto Q
a2:
	if aY == 0 {
		goto d
	}
	cb = r
	aC = aB
	by = 0
	goto Q
a3:
	d8 = 32
	goto a4
bh:
	a1 = aZ
	T = r + 2
	goto u
bi:
	a1 = 1
	T = r + 2
	goto u
bl:
	bv = ae*10 + base.I64_extend_i32_u(d9)&255
	goto bm
bn:
	bx = 0 - bw
	goto bo
a7:
	eg = a3 + (k - C)
	if uint32(a3) < uint32(eg) {
		goto bp
	}
	a4 = eg
bq:
	eh = base.B2i32(uint32(C) < uint32(e)) & base.B2i32(ec == 46)
	U = C + eh
	if uint32(U) < uint32(e) {
		goto br
	}
	a5 = U
	a6 = U
	a7 = a4
	goto t
a8:
	ef = 0
	goto a9
bp:
	a4 = 0
	goto bq
br:
	cc = j + eh + C
	cd = U
bs:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if f0 == 48 {
		goto bt
	}
	a5 = U
	a6 = cd
	a7 = a4
	goto t
bu:
	a5 = U
	a6 = e
	a7 = a4
	goto t
bt:
	ei = 1
	ej = cd + ei
	if uint32(ej) < uint32(e) {
		cc = cc + ei
		cd = ej
		goto bs
	}
	goto bu
bc:
	da = *(*int64)(unsafe.Add(a, uint32(R+a9)))
	bB = da + -3472328296227680304
	if (da+5063812098665367110|bB)&-9187201950435737472 != 0 {
		V = a9
		W = em
		J = bA
		goto i
	}
	db = bB*10 + int64(uint64(bB)>>8)
	dc = 1095216660735
	V = D + 16
	W = 3
	J = int64(uint64(int64(uint64(db)>>16)&dc*42949672960001+db&dc*4294967296000100)>>32) + bA*100000000
	goto i
bv:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f6 != 0 {
		goto bw
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ey = f7
	eG = gj
	goto L
aj:
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = f5
	eU = *(*int64)(unsafe.Add(a, uint32(E)+20))
	*(*int64)(unsafe.Add(a, uint32(ba)+12)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(E)+12))
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	m.G0 = E + 32
	goto bv
ai:
	Fn8568(m, 19760092, 35, 19760128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f8
	eW = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	ez = -3
	goto K
M:
	if S == 0 {
		goto bx
	}
	eo = 0
	if aD != 0 {
		X = eo
		goto v
	}
	if s == 0 {
		X = eo
		goto v
	}
	bd = 0
by:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(S+bd))))
	if ga != 48 {
		X = bd
		goto v
	}
	ep = bd + 1
	if s != ep {
		bd = ep
		goto by
	}
	X = s
v:
	if uint32(bc) < 9 {
		Y = X
		bf = bc
		af = aD
		goto w
	}
	ch = s - X
	aq = X
	be = bc
	aE = aD
bz:
	if uint32(ch) < 8 {
		Y = aq
		bf = be
		af = aE
		goto w
	}
	dd = *(*int64)(unsafe.Add(a, uint32(S+aq)))
	bE = dd + -3472328296227680304
	if (dd+5063812098665367110|bE)&-9187201950435737472 != 0 {
		Y = aq
		bf = be
		af = aE
		goto w
	}
	de = bE*10 + int64(uint64(bE)>>8)
	df = 1095216660735
	dg = int64(uint64(int64(uint64(de)>>16)&df*42949672960001+de&df*4294967296000100)>>32) + aE*100000000
	eq = -8
	er = 8
	es = aq + er
	ci = be + eq
	if uint32(er) < uint32(ci) {
		ch = ch + eq
		aq = es
		be = ci
		aE = dg
		goto bz
	}
	Y = es
	bf = ci
	af = dg
w:
	cj = 0
	if uint32(s) <= uint32(Y) {
		ar = Y
		as = cj
		ag = af
		goto l
	}
	ck = bf + -1
	cl = Y
	dh = af
bA:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(S+cl))))
	bF = dh*10 + base.I64_extend_i32_u(gb+-48)&255
	bg = cl + 1
	if uint32(s) <= uint32(bg) {
		ar = bg
		as = cj
		ag = bF
		goto l
	}
	if ck != 0 {
		ck = ck + -1
		cl = bg
		dh = bF
		goto bA
	}
	ar = bg
	as = cj
	ag = bF
	goto l
bB:
	if cf == 0 {
		ar = cg
		as = n
		ag = bD
		goto l
	}
	bc = cf
	aD = bD
	goto M
aY:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(R+bb))))
	bD = bC*10 + base.I64_extend_i32_u(f9+-48)&255
	cf = ce + -1
	cg = bb + 1
	if uint32(cg) < uint32(n) {
		bb = cg
		ce = cf
		bC = bD
		goto aX
	}
	goto bB
bx:
	Fn8672(m, 19631636, 43, 20091436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11256(m, b+72, i, l)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		au = at
		aH = aG
		goto R
	}
	if at < 0 {
		au = at
		aH = aG
		goto R
	}
	Fn11256(m, b+24, i, l+1)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if at != gc {
		goto bC
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aG == eZ {
		cn = at
		bI = aG
		goto S
	}
bC:
	ev = b + 24
	dr = base.I64_clz(l)
	ds = l << (uint(dr) % 64)
	gd = m.G0
	F = gd - 32
	m.G0 = F
	cm = base.I32_wrap_i64(i) + 342
	if 650 < uint32(cm) {
		goto bD
	}
	ew = cm << 4
	e0 = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[97])))
	dt = 0
	Fn12736(m, F+16, e0, dt, ds, dt)
	a = m.M
	du = *(*int64)(unsafe.Add(a, uint32(F)+16))
	bH = *(*int64)(unsafe.Add(a, uint32(F)+24))
	dv = 511
	if bH&dv != dv {
		dz = du
		dA = bH
		goto bE
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[98])))
	dw = 0
	Fn12736(m, F, e1, dw, ds, dw)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dy = dx + du
	dz = dy
	dA = base.I64_extend_i32_u(base.B2i32(uint64(dy) < uint64(dx))) + bH
bE:
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(ev))) = dz
	m.G0 = F + 32
	dB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ex = base.I32_wrap_i64(int64(uint64(dB)>>63)) ^ 1
	au = base.I32_wrap_i64(i)*217706>>16 - (ex + base.I32_wrap_i64(dr)) + -31692
	aH = dB << (uint(base.I64_extend_i32_u(ex)) % 64)
R:
	if -1 < au {
		cn = au
		bI = aH
		goto S
	}
	Fn11257(m, b+24, b+88, aH, au+32768)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cn = ge
	bI = e2
S:
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(cn)<<52 | bI)
	goto s
aU:
	eu = base.I32_wrap_i64(i)
	eE = base.F64_convert_i64_u(l)
	if !(i < 0) {
		gk = *(*float64)(unsafe.Add(a, uint32(eu<<3)+uint32(_consts[99])))
		av = base.F64_mul(gk, eE)
		goto s
	}
	gl = *(*float64)(unsafe.Add(a, uint32(20102552-eu<<3)))
	av = base.F64_div(eE, gl)
	goto s
bD:
	Fn8611(m, cm, 651, 20102344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	eF = base.F64_neg(av)
	goto aW
W:
	co = l2
	goto X
Y:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if gg != 97 {
		bh = x
		bi = 10
		goto n
	}
	if uint32(l2) <= uint32(ah) {
		bh = co
		bi = 6
		goto n
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah))))
	gh = base.B2i32(cp == 78)
	if cp == 78 {
		goto bF
	}
	eA = 10
bG:
	if cp == 78 {
		goto bH
	}
	eB = ah
bI:
	bh = eB
	bi = eA
	goto n
bF:
	eA = 6
	goto bG
bH:
	eB = aI
	goto bI
}
func Fn11657(m *base.Module, l0 int32) {
	a := m.M
	var bY, b, G, bZ, aB, b0, aC, H, b1, b2, aD, x, aE, I, i, l int32
	var aF, n, aG, aH, J, K, L, N, O, s, P, aI, aJ, t, y, b3 int32
	var o, Q, aK, b4, aL, R, b5, b6, b7, b8, b9, S, aM, aN, aO, u int32
	var aP, aQ, v, T, U, z, ca, p, V, aR, W, aS, cb, aT, X, Y int32
	var cc, cd, ce, cf, cg, ch, A, Z, B, aa, w, aU, aV, aW, aX, aY int32
	var ab, aZ, ac, C, D, ci, ad, j, a0, a1, a2, a3, g, a4, a5, a6 int32
	var a7, a8, ae, a9, ba, cj, af, bb, ck, cl, cm, bc, bd, cn, ag, be int32
	var co, ah, bf, cp, cq, cr, e, ai, bg, bh, bi, aj, bj, bk, cs, ak int32
	var bl, ct, cu, cv, bm, cw, bn, cx, bo, E, F, k, q, al, bp, bq int32
	var br, h, bs, bt, bu, bv, bw, am, bx, by, cy, an, bz, cz, cA, cB int32
	var bA, bB, cC, ao, bC, cD, ap, bD, cE, cF, cG, f, aq, bE, bF, bG int32
	var ar, bH, bI, cH, as, bJ, cI, cJ, cK, bK, cL, c, at, bL, bM, cM int32
	var au, bN, bO, cN, cO, av, bP, cP, cQ, cR, bQ, cS, d, aw, bR, bS int32
	var cT, ax, bT, bU, cU, cV, ay, bV, cW, cX, cY, bW, cZ, bX, c0, c1 int32
	var c2 int32
	var az, r, aA int64
	bY = m.G0
	b = bY - 288
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != -1 {
		goto F
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aB == -1 {
		goto a
	}
	if aB != 1114112 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if aC == -1 {
		goto a
	}
	if aC == 1114112 {
		goto b
	}
a:
	x = Fn12723(m, 88)
	a = m.M
	if x == 0 {
		goto G
	}
	base.MemoryCopy(m, x, l0, int32(88))
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114112
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	I = b + 116
	i = aE
	l = x
k:
	aF = -1
	n = i + aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = b + 24
	J = 88
	K = n * J
	base.MemoryCopy(m, aH, l+K, J)
	base.MemoryCopy(m, b+112, aH, J)
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == aF {
		goto H
	}
	if 1114111 < uint32(L) {
		goto I
	}
	N = 2
J:
	if 6 <= uint32(N) {
		goto K
	}
	E = l
	F = n
m:
	k = F
	q = E
r:
	Fn11657(m, b+112)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == -1 {
		goto L
	}
	if 1114111 < uint32(al) {
		goto M
	}
	bp = 2
N:
	switch bp {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto O
	case 6:
		goto P
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == 0 {
		goto Q
	}
	h = bq
	bs = br
R:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1114111 < uint32(bt) {
		goto S
	}
	bu = 2
T:
	switch bu {
	case 0, 1, 2, 3, 5:
		goto i
	case 4:
		goto U
	case 6:
		goto V
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bw == 0 {
		goto W
	}
	am = bv
	bx = bw
X:
	Fn12139(m, am)
	a = m.M
	by = bx + -1
	if by != 0 {
		am = am + 88
		bx = by
		goto X
	}
W:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cy == 0 {
		goto i
	}
	ao = bv
s:
	Fn12725(m, ao)
	a = m.M
i:
	bC = bs + -1
	if bC != 0 {
		h = h + 88
		bs = bC
		goto R
	}
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cD == 0 {
		goto c
	}
	Fn12726(m, bq)
	a = m.M
	if k == 0 {
		goto l
	}
	i = k
	l = q
	goto k
b:
	m.G0 = b + 288
	return
F:
	if 1114111 < uint32(G) {
		goto Y
	}
	H = 2
Z:
	if uint32(H) < 6 {
		goto b
	}
	switch H + -6 {
	default:
	case 1:
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aD == -1 {
		goto a
	}
	if aD == 1114112 {
		goto b
	}
	goto a
Y:
	H = G + -1114112
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b1 != 0 {
		goto a
	}
	goto b
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c1 == 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, c2)
	a = m.M
	goto b
G:
	Fn11121(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	switch N + -6 {
	default:
	case 1:
		goto ab
	}
	aO = b + 200
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aP = 88
	base.MemoryCopy(m, aO, u, aP)
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(u))) = 1114112
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = aA
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aQ+K, aO, aP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	k = i
	q = aQ
	goto r
H:
	O = b + 200
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	P = 88
	base.MemoryCopy(m, O, s, P)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = r
	aI = 1114112
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aJ+K, O, P)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryCopy(m, O, t, P)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = r
	if i != aG {
		S = aJ
		goto t
	}
	y = b + 12
	b3 = m.G0
	o = b3 - 16
	m.G0 = o
	Q = 4
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aL = aK << 1
	if uint32(Q) < uint32(aL) {
		goto ac
	}
	R = Q
ad:
	Fn12063(m, o+Q, aK, b4, R, 4, 88)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b5 != 1 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, b6, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	N = L + -1114112
	goto J
t:
	aM = 88
	base.MemoryCopy(m, S+i*aM, b+200, aM)
	aN = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	k = aN
	q = S
	goto r
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = b9
	goto t
ac:
	R = aL
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b8
	m.G0 = o + 16
	goto af
ab:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	U = T + v*88
	if uint32(v) <= uint32(aG-n) {
		goto ag
	}
	z = b + 12
	ca = m.G0
	p = ca - 16
	m.G0 = p
	V = v + n
	if uint32(v) <= uint32(V) {
		goto ah
	}
	aR = 0
	Fn8633(m, aR, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	ci = base.I32_div_u_s(U-D, int32(88))
	if U == D {
		E = ac
		F = C
		goto m
	}
	ad = 0
ai:
	j = D + ad*88
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(a0) {
		goto aj
	}
	a1 = 2
ak:
	switch a1 {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto al
	case 6:
		goto am
	default:
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a3 == 0 {
		goto an
	}
	g = a2
	a4 = a3
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1114111 < uint32(a5) {
		goto ap
	}
	a6 = 2
aq:
	switch a6 {
	case 0, 1, 2, 3, 5:
		goto j
	case 4:
		goto ar
	case 6:
		goto as
	default:
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a8 == 0 {
		goto at
	}
	ae = a7
	a9 = a8
au:
	Fn12139(m, ae)
	a = m.M
	ba = a9 + -1
	if ba != 0 {
		ae = ae + 88
		a9 = ba
		goto au
	}
at:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cj == 0 {
		goto j
	}
	ag = a7
v:
	Fn12725(m, ag)
	a = m.M
j:
	be = a4 + -1
	if be != 0 {
		g = g + 88
		a4 = be
		goto ao
	}
an:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if co != 0 {
		Fn12726(m, a2)
		a = m.M
	}
d:
	bo = ad + 1
	if bo != ci {
		ad = bo
		goto ai
	}
	E = ac
	F = C
	goto m
w:
	B = A + Z*88
	aa = Z
	w = T
av:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU != -1 {
		goto aw
	}
	ac = A
	C = aa
	D = w + 88
	goto u
ag:
	if v == 0 {
		ac = l
		C = n
		D = T
		goto u
	}
	A = l
	Z = n
	goto w
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = ch
	Z = cg
	goto w
ah:
	W = 4
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aT = aS << 1
	if uint32(V) < uint32(aT) {
		goto ay
	}
	X = V
az:
	if uint32(X) < uint32(W) {
		goto aA
	}
	Y = X
aB:
	Fn12063(m, p+W, aS, cb, Y, 4, 88)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cc != 1 {
		goto aC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cd, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	X = aT
	goto az
aA:
	Y = W
	goto aB
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cf
	m.G0 = p + 16
	goto ax
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	E = A
	F = ab
	goto m
aw:
	aV = b + 200
	aW = 4
	aX = 84
	base.MemoryCopy(m, aV, w+aW, aX)
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	base.MemoryCopy(m, B+aW, aV, aX)
	aY = 88
	ab = aa + 1
	aZ = w + aY
	if aZ != U {
		B = B + aY
		aa = ab
		w = aZ
		goto av
	}
	goto aD
x:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4+bn)))
	Fn12726(m, cx)
	a = m.M
	goto d
am:
	e = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn11657(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == -1 {
		goto aE
	}
	if 1114111 < uint32(ai) {
		goto aF
	}
	bg = 2
aG:
	switch bg {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto aH
	case 6:
		goto aI
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi == 0 {
		goto aJ
	}
	aj = bh
	bj = bi
aK:
	Fn12139(m, aj)
	a = m.M
	bk = bj + -1
	if bk != 0 {
		aj = aj + 88
		bj = bk
		goto aK
	}
aJ:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cs == 0 {
		goto e
	}
	Fn12725(m, bh)
	a = m.M
	Fn12725(m, e)
	a = m.M
n:
	goto d
al:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah < 0 {
		goto aL
	}
	bf = 2
aM:
	switch bf {
	case 0:
		goto d
	case 1:
		goto aN
	default:
	}
	if ah != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
		Fn12726(m, cp)
		a = m.M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cq == 0 {
		goto d
	}
	bn = 16
	goto x
aj:
	a1 = a0 + -1114112
	goto ak
y:
	cn = *(*int32)(unsafe.Add(a, uint32(g+4+bd)))
	ag = cn
	goto v
as:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn12140(m, bc)
	a = m.M
	ag = bc
	goto v
ar:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af < 0 {
		goto aO
	}
	bb = 2
aP:
	switch bb {
	case 0:
		goto j
	case 1:
		goto aQ
	default:
	}
	if af == 0 {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn12725(m, ck)
	a = m.M
aR:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cl == 0 {
		goto j
	}
	bd = 16
	goto y
ap:
	a6 = a5 + -1114112
	goto aq
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm == 0 {
		goto j
	}
	bd = 8
	goto y
aO:
	bb = af ^ -2147483648
	goto aP
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cr == 0 {
		goto d
	}
	bn = 8
	goto x
aL:
	bf = ah ^ -2147483648
	goto aM
z:
	cw = *(*int32)(unsafe.Add(a, uint32(e+4+bm)))
	Fn12725(m, cw)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto n
e:
	Fn12725(m, e)
	a = m.M
	goto n
aE:
	Fn12142(m, e+4)
	a = m.M
	Fn12142(m, e+8)
	a = m.M
	goto e
aI:
	Fn12141(m, e+4)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto n
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak < 0 {
		goto aS
	}
	bl = 2
aT:
	switch bl {
	case 0:
		goto e
	case 1:
		goto aU
	default:
	}
	if ak == 0 {
		goto aV
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, ct)
	a = m.M
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cu == 0 {
		goto e
	}
	bm = 16
	goto z
aF:
	bg = ai + -1114112
	goto aG
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv == 0 {
		goto e
	}
	bm = 8
	goto z
aS:
	bl = ak ^ -2147483648
	goto aT
A:
	c0 = *(*int32)(unsafe.Add(a, uint32(I+bX)))
	Fn12726(m, c0)
	a = m.M
	if k == 0 {
		goto l
	}
	i = k
	l = q
	goto k
c:
	if k == 0 {
		goto l
	}
	i = k
	l = q
	goto k
L:
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11657(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == -1 {
		goto aW
	}
	if 1114111 < uint32(at) {
		goto aX
	}
	bL = 2
aY:
	switch bL {
	case 0, 1, 2, 3, 5:
		goto f
	case 4:
		goto aZ
	case 6:
		goto a0
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM == 0 {
		goto a1
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = cM
	bN = bM
a2:
	Fn12139(m, au)
	a = m.M
	bO = bN + -1
	if bO != 0 {
		au = au + 88
		bN = bO
		goto a2
	}
a1:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cN == 0 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, cO)
	a = m.M
	Fn12725(m, c)
	a = m.M
o:
	d = *(*int32)(unsafe.Add(a, uint32(b+120)))
	Fn11657(m, d)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == -1 {
		goto a3
	}
	if 1114111 < uint32(aw) {
		goto a4
	}
	bR = 2
a5:
	switch bR {
	case 0, 1, 2, 3, 5:
		goto g
	case 4:
		goto a6
	case 6:
		goto a7
	default:
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bS == 0 {
		goto a8
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = cT
	bT = bS
a9:
	Fn12139(m, ax)
	a = m.M
	bU = bT + -1
	if bU != 0 {
		ax = ax + 88
		bT = bU
		goto a9
	}
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cU == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, cV)
	a = m.M
	Fn12725(m, d)
	a = m.M
p:
	goto c
P:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11657(m, f)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq == -1 {
		goto ba
	}
	if 1114111 < uint32(aq) {
		goto bb
	}
	bE = 2
bc:
	switch bE {
	case 0, 1, 2, 3, 5:
		goto h
	case 4:
		goto bd
	case 6:
		goto be
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bG == 0 {
		goto bf
	}
	ar = bF
	bH = bG
bg:
	Fn12139(m, ar)
	a = m.M
	bI = bH + -1
	if bI != 0 {
		ar = ar + 88
		bH = bI
		goto bg
	}
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cH == 0 {
		goto h
	}
	Fn12725(m, bF)
	a = m.M
	Fn12725(m, f)
	a = m.M
q:
	if k == 0 {
		goto l
	}
	i = k
	l = q
	goto k
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap < 0 {
		goto bh
	}
	bD = 2
bi:
	switch bD {
	case 0:
		goto c
	case 1:
		goto bj
	default:
	}
	if ap != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(b)+120))
		Fn12726(m, cE)
		a = m.M
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cF == 0 {
		goto c
	}
	bX = 16
	goto A
M:
	bp = al + -1114112
	goto N
B:
	cC = *(*int32)(unsafe.Add(a, uint32(h+4+bB)))
	ao = cC
	goto s
V:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12140(m, bA)
	a = m.M
	ao = bA
	goto s
U:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an < 0 {
		goto bk
	}
	bz = 2
bl:
	switch bz {
	case 0:
		goto i
	case 1:
		goto bm
	default:
	}
	if an == 0 {
		goto bn
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn12725(m, cz)
	a = m.M
bn:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cA == 0 {
		goto i
	}
	bB = 16
	goto B
S:
	bu = bt + -1114112
	goto T
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cB == 0 {
		goto i
	}
	bB = 8
	goto B
bk:
	bz = an ^ -2147483648
	goto bl
bj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cG == 0 {
		goto c
	}
	bX = 8
	goto A
bh:
	bD = ap ^ -2147483648
	goto bi
C:
	cL = *(*int32)(unsafe.Add(a, uint32(f+4+bK)))
	Fn12725(m, cL)
	a = m.M
	Fn12725(m, f)
	a = m.M
	goto q
h:
	Fn12725(m, f)
	a = m.M
	goto q
ba:
	Fn12142(m, f+4)
	a = m.M
	Fn12142(m, f+8)
	a = m.M
	goto h
be:
	Fn12141(m, f+4)
	a = m.M
	Fn12725(m, f)
	a = m.M
	goto q
bd:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as < 0 {
		goto bo
	}
	bJ = 2
bp:
	switch bJ {
	case 0:
		goto h
	case 1:
		goto bq
	default:
	}
	if as == 0 {
		goto br
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, cI)
	a = m.M
br:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cJ == 0 {
		goto h
	}
	bK = 16
	goto C
bb:
	bE = aq + -1114112
	goto bc
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cK == 0 {
		goto h
	}
	bK = 8
	goto C
bo:
	bJ = as ^ -2147483648
	goto bp
D:
	cS = *(*int32)(unsafe.Add(a, uint32(c+4+bQ)))
	Fn12725(m, cS)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto o
f:
	Fn12725(m, c)
	a = m.M
	goto o
aW:
	Fn12142(m, c+4)
	a = m.M
	Fn12142(m, c+8)
	a = m.M
	goto f
a0:
	Fn12141(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto o
aZ:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av < 0 {
		goto bs
	}
	bP = 2
bt:
	switch bP {
	case 0:
		goto f
	case 1:
		goto bu
	default:
	}
	if av == 0 {
		goto bv
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, cP)
	a = m.M
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cQ == 0 {
		goto f
	}
	bQ = 16
	goto D
aX:
	bL = at + -1114112
	goto aY
bu:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cR == 0 {
		goto f
	}
	bQ = 8
	goto D
bs:
	bP = av ^ -2147483648
	goto bt
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+4+bW)))
	Fn12725(m, cZ)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto p
g:
	Fn12725(m, d)
	a = m.M
	goto p
a3:
	Fn12142(m, d+4)
	a = m.M
	Fn12142(m, d+8)
	a = m.M
	goto g
a7:
	Fn12141(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto p
a6:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay < 0 {
		goto bw
	}
	bV = 2
bx:
	switch bV {
	case 0:
		goto g
	case 1:
		goto by
	default:
	}
	if ay == 0 {
		goto bz
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, cW)
	a = m.M
bz:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cX == 0 {
		goto g
	}
	bW = 16
	goto E
a4:
	bR = aw + -1114112
	goto a5
by:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY == 0 {
		goto g
	}
	bW = 8
	goto E
bw:
	bV = ay ^ -2147483648
	goto bx
}
func Fn12051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, g, u, aq, ar, as, at, au, i, av, aw, ax, v, d, w, ay int32
	var az, j, k, b, L, bv, x, aA, N, aB, O, aC, P, y, aD, Q int32
	var aE, aF, aG, R, aH, S, z, aI, T, aJ, aK, f, aL, U, aM, V int32
	var W, aN, l, aO, aP, n, aQ, aR, bw, aS, aT, bx, aU, aV, o, aW int32
	var aX, aY, X, aZ, a0, A, a1, Y, Z, a2, p, aa, B, by, ab, a3 int32
	var c, e, C, h, a4, a5, ac, bz, a6, ad, ae, a7, D, q, r, s int32
	var a8, bA, bB, a9, ba, E, F, bb, af, G, bc, ag, ah, t, bd, ai int32
	var aj, be, bC, bD, bf, bg, H, I, bh, ak, al, am, an, J, bi, bj int32
	var ao, bk, bl, bm, ap, K, bn, bo int32
	var bp, bq, br, bs, bE, bF, bG, bH, bI, bt, bJ, bK, bL, bM, bN, bO int64
	_ = bz
	bu = m.G0
	g = bu - 336
	m.G0 = g
	bp = 4611686018427387904
	bq = base.I64_extend_i32_u(l1)
	br = base.I64_div_u_s(bp, bq)
	if uint32(l1) < 4097 {
		goto i
	}
	u = 1
	aq = base.I32_clz(l1|u) ^ 31
	ar = aq - int32(uint32(aq)>>(uint(u)%32))
	i = int32(uint32(int32(int64(u<<(uint(ar)%32))+int64(int32(uint32(l1)>>(uint(ar)%32))))) >> (uint(u) % 32))
j:
	bs = br + base.I64_extend_i32_u(base.B2i32(br*bq != bp))
	av = l0 + -24
	aw = l0 + 60
	ax = 0
	v = 1
	d = ax
	w = ax
k:
	ay = 0
	az = base.B2i32(uint32(d) < uint32(l1))
	if az == ay {
		Y = ay
		Z = 1
		goto l
	}
	j = d * 24
	k = l0 + j
	b = l1 - d
	if uint32(b) < uint32(i) {
		goto c
	}
	if 2 <= uint32(b) {
		goto m
	}
	o = b
a:
	aW = 1
	A = o<<(uint(aW)%32) | aW
d:
	a1 = 1
	bt = base.I64_extend_i32_u(d)
	Y = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(A)>>(uint(a1)%32))+d)+bt)*bs ^ (base.I64_extend_i32_u(d-int32(uint32(v)>>(uint(a1)%32)))+bt)*bs))
	Z = A
l:
	if uint32(w) < 2 {
		bl = v
		bm = w
		goto e
	}
	a2 = d * 24
	p = v
	aa = w
n:
	B = aa + -1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+B))))
	if uint32(by) < uint32(Y) {
		bl = p
		bm = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+4+B<<2)))
	a3 = 1
	c = int32(uint32(ab) >> (uint(a3) % 32))
	e = int32(uint32(p) >> (uint(a3) % 32))
	C = c + e
	if uint32(l3) < uint32(C) {
		goto o
	}
	if (ab|p)&1 == 0 {
		goto p
	}
o:
	h = l0 + (d-C)*24
	if ab&1 == 0 {
		goto q
	}
r:
	if p&1 != 0 {
		goto s
	}
	a5 = 1
	Fn12052(m, h+c*24, e, l2, l3, base.I32_clz(e|a5)<<(uint(a5)%32)^62, 0)
	a = m.M
s:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto t
	}
	ac = e
u:
	if uint32(l3) < uint32(ac) {
		goto b
	}
	bz = base.B2i32(uint32(e) < uint32(c))
	a6 = 24
	ad = h + c*a6
	ae = ac * a6
	if ae == 0 {
		goto v
	}
	if uint32(e) < uint32(c) {
		goto w
	}
	a7 = h
x:
	base.MemoryCopy(m, l2, a7, ae)
v:
	D = l2 + ae
	if uint32(e) < uint32(c) {
		goto y
	}
	q = ad
	r = h
	s = l2
z:
	a8 = 12
	bA = *(*int32)(unsafe.Add(a, uint32(q+a8)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 == ba {
		goto A
	}
	E = base.B2i32(uint32(a9) < uint32(ba))
B:
	if E != 0 {
		goto C
	}
	F = s
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bL
	bb = 24
	af = r + bb
	G = s + (E^1)*bb
	if G == D {
		am = af
		an = D
		J = G
		goto f
	}
	bc = q + E*24
	if bc != l0+a2 {
		q = bc
		r = af
		s = G
		goto z
	}
	am = af
	an = D
	J = G
f:
	bi = an - J
	if bi == 0 {
		goto b
	}
	base.MemoryCopy(m, am, J, bi)
b:
	bj = 1
	ao = C<<(uint(bj)%32) | bj
E:
	bk = 1
	if uint32(bk) < uint32(B) {
		p = ao
		aa = B
		goto n
	}
	ap = ao
	K = bk
F:
	*(*uint8)(unsafe.Add(a, uint32(g+270+K))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(g+4+K<<2))) = ap
	if az == 0 {
		goto g
	}
	bn = 1
	v = Z
	d = int32(uint32(Z)>>(uint(bn)%32)) + d
	w = K + bn
	goto k
i:
	as = l1 - int32(uint32(l1)>>1)
	at = 64
	if uint32(as) < uint32(at) {
		goto G
	}
	au = at
H:
	i = au
	goto j
G:
	au = as
	goto H
g:
	if ap&1 != 0 {
		goto I
	}
	bo = 1
	Fn12052(m, l0, l1, l2, l3, base.I32_clz(l1|bo)<<(uint(bo)%32)^62, 0)
	a = m.M
I:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto J
	}
	if uint32(i) < uint32(b) {
		goto K
	}
	aX = b
L:
	A = aX << 1
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(k+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if x == aA {
		goto M
	}
	N = base.B2i32(uint32(x) < uint32(aA))
N:
	if N != 0 {
		goto O
	}
	aB = 2
	if b == aB {
		o = aB
		goto a
	}
	O = 2
	aC = L
	P = x
	y = aw + j
P:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = *(*int32)(unsafe.Add(a, uint32(y+-12)))
	if Q == P {
		goto Q
	}
	aE = base.B2i32(uint32(Q) < uint32(P))
R:
	if aE != 0 {
		f = O
		goto h
	}
	aF = O + 1
	if b != aF {
		O = aF
		aC = aD
		P = Q
		y = y + 24
		goto P
	}
S:
	f = b
h:
	if uint32(f) < uint32(i) {
		goto c
	}
	if N == 0 {
		o = f
		goto a
	}
	aL = int32(uint32(f) >> 1)
	if aL == 0 {
		o = f
		goto a
	}
	U = f
	aM = aL
T:
	V = av + U*24
	W = l0
	aN = aM
U:
	l = W + j
	aO = 8
	aP = l + aO
	bE = *(*int64)(unsafe.Add(a, uint32(aP)))
	n = V + j
	aQ = n + aO
	bF = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = bF
	*(*int64)(unsafe.Add(a, uint32(aQ))) = bE
	aR = 20
	bw = *(*int32)(unsafe.Add(a, uint32(n+aR)))
	aS = 16
	aT = n + aS
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = l + aS
	bG = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l)))
	bI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bI
	*(*int64)(unsafe.Add(a, uint32(n))) = bH
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx
	*(*int32)(unsafe.Add(a, uint32(l+aR))) = bw
	aV = aN + -1
	if aV != 0 {
		V = V + -24
		W = W + 24
		aN = aV
		goto U
	}
	o = U
	goto a
O:
	aG = 2
	if b == aG {
		U = aG
		aM = 1
		goto T
	}
	R = 2
	aH = L
	S = x
	z = aw + j
V:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z+-12)))
	if T == S {
		goto W
	}
	aJ = base.B2i32(uint32(T) < uint32(S))
X:
	if aJ != 1 {
		f = R
		goto h
	}
	aK = R + 1
	if b != aK {
		R = aK
		aH = aI
		S = T
		z = z + 24
		goto V
	}
	goto S
M:
	N = base.B2i32(uint32(L) < uint32(bv))
	goto N
Q:
	aE = base.B2i32(uint32(aD) < uint32(aC))
	goto R
W:
	aJ = base.B2i32(uint32(aI) < uint32(aH))
	goto X
J:
	aY = 32
	if uint32(b) < uint32(aY) {
		goto Y
	}
	X = aY
Z:
	aZ = 0
	Fn12052(m, k, X, l2, l3, aZ, aZ)
	a = m.M
	a0 = 1
	A = X<<(uint(a0)%32) | a0
	goto d
K:
	aX = i
	goto L
Y:
	X = b
	goto Z
e:
	ap = bl
	K = bm
	goto F
q:
	a4 = 1
	Fn12052(m, h, c, l2, l3, base.I32_clz(c|a4)<<(uint(a4)%32)^62, 0)
	a = m.M
	goto r
p:
	ao = C << 1
	goto E
t:
	ac = c
	goto u
w:
	a7 = ad
	goto x
y:
	ag = ad
	ah = D
	t = av + a2
aa:
	bd = -24
	ai = ag + bd
	aj = ah + bd
	be = -12
	bC = *(*int32)(unsafe.Add(a, uint32(ah+be)))
	bD = *(*int32)(unsafe.Add(a, uint32(ag+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bf == bg {
		goto ab
	}
	H = base.B2i32(uint32(bf) < uint32(bg))
ac:
	if H != 0 {
		goto ad
	}
	I = aj
ae:
	bM = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bO
	bh = 24
	ak = aj + H*bh
	al = ai + (H^1)*bh
	if al == h {
		goto af
	}
	if ak != l2 {
		ag = al
		ah = ak
		t = t + -24
		goto aa
	}
af:
	am = al
	an = ak
	J = l2
	goto f
A:
	E = base.B2i32(uint32(bA) < uint32(bB))
	goto B
C:
	F = q
	goto D
ab:
	H = base.B2i32(uint32(bC) < uint32(bD))
	goto ac
ad:
	I = ai
	goto ae
	goto g
}
func Fn12052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dP, y, bS, e, b, ac, ad, ae, r, s, B, aT, aU, dQ, dR, dS int32
	var af, ag, ah, bT, bU, bV, ai, aj, aV, bW, ak, bX, bY, bZ, b0, b1 int32
	var b2, b3, al, am, aW, b4, an, b5, b6, b7, f, aX, b8, b9, dT, dU int32
	var ca, cb, cc, cd, aY, aZ, ao, a0, a1, ce, cf, a2, t, cg, a3, ch int32
	var dV, dW, ci, a4, cj, ck, a5, cl, a6, g, C, cm, cn, co, a7, ap int32
	var a8, cp, D, k, a9, cq, ba, bb, bc, cr, bd, be, cs, bf, bg, aq int32
	var bh, bi, ct, cu, bj, u, cv, bk, cw, dX, dY, cx, bl, cy, cz, bm int32
	var cA, bn, h, E, cB, cC, bo, bp, F, ar, l, bq, G, cD, br, bs int32
	var bt, cE, bu, bv, as, dZ, c, d0, n, d1, d, o, cF, v, d2, d3 int32
	var cG, cH, bw, cI, at, d4, d5, cJ, cK, bx, H, cL, I, cM, d6, au int32
	var d7, cN, cO, av, cP, cQ, d8, d9, cR, cS, aw, J, ea, cT, K, eb int32
	var cU, cV, ax, by, ay, az, aA, cW, i, ec, ed, cX, cY, bz, cZ, aB int32
	var ee, ef, c0, c1, bA, L, c2, N, c3, eg, aC, eh, c4, c5, aD, c6 int32
	var c7, ei, ej, c8, c9, aE, O, ek, da, P, el, db, dc, j, aF, bB int32
	var aG, aH, aI, dd, bC, bD, w, de, bE, bF, df, p, bG, bH, em, Q int32
	var dg, dh, aJ, z, bI, di, en, dj, dk, R, dl, dm, S, dn, bJ, bK int32
	var bL, bM, do, q, bN, bO, eo, T, dp, dq, bP, bQ, A, bR, dr, ep int32
	var ds, dt, U, du, dv, dw, V, dx, W, X, Y, Z, aa, dy, eq, er int32
	var dz, dA, aK, aL, dB, es, et, dC, dD, aM, aN, ab, aO, x, dE, dF int32
	var dG, aP, dH, aQ, eu, aR, dI, dJ, dK int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, aS, dL, dM, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, dN, fy, fz, fA, fB, fC, fD, fE, dO, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	dP = m.G0
	y = dP - 32
	m.G0 = y
	if 33 <= uint32(l1) {
		goto h
	}
	d = l0
	o = l1
b:
	if uint32(o) < 2 {
		goto a
	}
	cF = 1
	v = int32(uint32(o) >> (uint(cF) % 32))
	if uint32(o) < 8 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d+84)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d+60)))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cG == cH {
		goto j
	}
	bw = base.B2i32(uint32(cG) < uint32(cH))
k:
	if bw != 0 {
		goto l
	}
	cI = 72
m:
	at = d + cI
	d4 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ == cK {
		goto n
	}
	bx = base.B2i32(uint32(cJ) < uint32(cK))
o:
	H = d + (bx^1)*24
	if bw != 0 {
		goto p
	}
	cL = 48
q:
	I = d + cL
	cM = 12
	d6 = *(*int32)(unsafe.Add(a, uint32(I+cM)))
	au = d + bx*24
	d7 = *(*int32)(unsafe.Add(a, uint32(au+cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)))
	if cN == cO {
		goto r
	}
	av = base.B2i32(uint32(cN) < uint32(cO))
s:
	if av != 0 {
		goto t
	}
	cP = I
u:
	cQ = 12
	d8 = *(*int32)(unsafe.Add(a, uint32(at+cQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(H+cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	if cR == cS {
		goto v
	}
	aw = base.B2i32(uint32(cR) < uint32(cS))
w:
	if aw != 0 {
		goto x
	}
	J = cP
y:
	ea = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if aw != 0 {
		goto z
	}
	cT = H
A:
	if av != 0 {
		goto B
	}
	K = cT
C:
	eb = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if av != 0 {
		goto D
	}
	ax = au
E:
	e2 = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = e4
	if cU == cV {
		goto F
	}
	by = base.B2i32(uint32(cU) < uint32(cV))
G:
	if by != 0 {
		goto H
	}
	ay = K
I:
	e5 = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e7
	if by != 0 {
		goto J
	}
	az = J
K:
	e8 = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = fa
	if aw != 0 {
		goto L
	}
	aA = at
M:
	fb = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = fd
	cW = v * 24
	i = d + cW
	ec = *(*int32)(unsafe.Add(a, uint32(i+84)))
	ed = *(*int32)(unsafe.Add(a, uint32(i+60)))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cX == cY {
		goto N
	}
	bz = base.B2i32(uint32(cX) < uint32(cY))
O:
	if bz != 0 {
		goto P
	}
	cZ = 72
Q:
	aB = i + cZ
	ee = *(*int32)(unsafe.Add(a, uint32(i+36)))
	ef = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c0 == c1 {
		goto R
	}
	bA = base.B2i32(uint32(c0) < uint32(c1))
S:
	L = i + (bA^1)*24
	if bz != 0 {
		goto T
	}
	c2 = 48
U:
	N = i + c2
	c3 = 12
	eg = *(*int32)(unsafe.Add(a, uint32(N+c3)))
	aC = i + bA*24
	eh = *(*int32)(unsafe.Add(a, uint32(aC+c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c4 == c5 {
		goto V
	}
	aD = base.B2i32(uint32(c4) < uint32(c5))
W:
	if aD != 0 {
		goto X
	}
	c6 = N
Y:
	c7 = 12
	ei = *(*int32)(unsafe.Add(a, uint32(aB+c7)))
	ej = *(*int32)(unsafe.Add(a, uint32(L+c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if c8 == c9 {
		goto Z
	}
	aE = base.B2i32(uint32(c8) < uint32(c9))
aa:
	if aE != 0 {
		goto ab
	}
	O = c6
ac:
	ek = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aE != 0 {
		goto ad
	}
	da = L
ae:
	if aD != 0 {
		goto af
	}
	P = da
ag:
	el = *(*int32)(unsafe.Add(a, uint32(P+12)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	j = l2 + cW
	if aD != 0 {
		goto ah
	}
	aF = aC
ai:
	fe = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fg
	if db == dc {
		goto aj
	}
	bB = base.B2i32(uint32(db) < uint32(dc))
ak:
	if bB != 0 {
		goto al
	}
	aG = P
am:
	fh = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fj
	if bB != 0 {
		goto an
	}
	aH = O
ao:
	fk = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fm
	if aE != 0 {
		goto ap
	}
	aI = aB
aq:
	fn = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = fp
	w = 4
ar:
	de = o - v
	if uint32(v) <= uint32(w) {
		goto as
	}
	bE = w
	bF = w * 24
at:
	df = bE * 24
	p = l2 + df
	bG = d + df
	fw = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fx
	dN = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dN
	bH = *(*int32)(unsafe.Add(a, uint32(p+12)))
	em = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	Q = base.I32_wrap_i64(dN)
	dg = *(*int32)(unsafe.Add(a, uint32(p+-24)))
	if Q == dg {
		goto au
	}
	dh = base.B2i32(uint32(Q) < uint32(dg))
av:
	if dh != 1 {
		goto aw
	}
	fy = *(*int64)(unsafe.Add(a, uint32(p)+16))
	fz = *(*int64)(unsafe.Add(a, uint32(p)+4))
	aJ = bF
ax:
	z = l2 + aJ
	bI = z + -24
	fA = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(z))) = fC
	if aJ != 24 {
		goto ay
	}
	R = l2
az:
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bH
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
aw:
	dl = bE + 1
	if dl != v {
		bE = dl
		bF = bF + 24
		goto at
	}
as:
	dm = v * 24
	S = l2 + dm
	if uint32(de) <= uint32(w) {
		goto aA
	}
	dn = 24
	bJ = w * dn
	bK = S
	bL = dn
	bM = w
aB:
	do = bM * 24
	q = S + do
	bN = d + dm + do
	fD = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fE
	dO = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dO
	bO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	eo = *(*int32)(unsafe.Add(a, uint32(q+-12)))
	T = base.I32_wrap_i64(dO)
	dp = *(*int32)(unsafe.Add(a, uint32(q+-24)))
	if T == dp {
		goto aC
	}
	dq = base.B2i32(uint32(T) < uint32(dp))
aD:
	if dq != 1 {
		goto aE
	}
	fF = *(*int64)(unsafe.Add(a, uint32(q)+16))
	fG = *(*int64)(unsafe.Add(a, uint32(q)+4))
	bP = bK
	bQ = bL
aF:
	A = bP + bJ
	bR = A + -24
	fH = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(A))) = fJ
	if bJ != bQ {
		goto aG
	}
	U = S
aH:
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(U))) = T
aE:
	du = bM + 1
	if du != de {
		bK = bK + 24
		bL = bL + -24
		bM = du
		goto aB
	}
aA:
	dv = -24
	dw = o*24 + dv
	V = d
	dx = v
	W = l2
	X = l2 + dw
	Y = S + dv
	Z = d + dw
	aa = S
aI:
	dy = 12
	eq = *(*int32)(unsafe.Add(a, uint32(aa+dy)))
	er = *(*int32)(unsafe.Add(a, uint32(W+dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)))
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if dz == dA {
		goto aJ
	}
	aK = base.B2i32(uint32(dz) < uint32(dA))
aK:
	if aK != 0 {
		goto aL
	}
	aL = W
aM:
	fK = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(V))) = fM
	dB = 12
	es = *(*int32)(unsafe.Add(a, uint32(X+dB)))
	et = *(*int32)(unsafe.Add(a, uint32(Y+dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dC == dD {
		goto aN
	}
	aM = base.B2i32(uint32(dC) < uint32(dD))
aO:
	if aM != 0 {
		goto aP
	}
	aN = X
aQ:
	fN = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fP
	ab = 24
	aO = aa + aK*ab
	x = W + (aK^1)*ab
	dE = Y + (0-aM)*ab
	dF = aM*ab + X
	dG = -24
	aP = V + ab
	dH = dx + -1
	if dH != 0 {
		V = aP
		dx = dH
		W = x
		X = dF + dG
		Y = dE
		Z = Z + dG
		aa = aO
		goto aI
	}
	aQ = dE + 24
	if o&1 == 0 {
		dJ = x
		dK = aO
		goto aR
	}
	eu = base.B2i32(uint32(x) < uint32(aQ))
	if uint32(x) < uint32(aQ) {
		goto aS
	}
	aR = aO
aT:
	fQ = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = fS
	dI = 24
	dJ = x + eu*dI
	dK = aO + base.B2i32(uint32(aQ) <= uint32(x))*dI
aR:
	if dJ != aQ {
		goto aU
	}
	if dK == dF+0 {
		goto a
	}
aU:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = y + 32
	return
h:
	bS = l2 + -24
	e = l0
	b = l1
	ac = l4
	ad = l5
c:
	if ac != 0 {
		goto aV
	}
	Fn12051(m, e, b, l2, l3, 1)
	a = m.M
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d0 = m.G0
	n = d0 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19778828
	d1 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	as = 19778764
	dZ = m.G0
	c = dZ - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aY
	}
	if uint32(b) < uint32(b) {
		goto aZ
	}
	aS = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ae = int32(uint32(b) >> 3)
	r = e + ae*168
	s = e + ae*96
	if uint32(b) < 64 {
		goto a1
	}
	if uint32(ae) < 8 {
		af = e
		ag = s
		ah = r
		goto a2
	}
	B = int32(uint32(ae) >> 3)
	aT = B * 96
	aU = B * 168
	dQ = Fn12053(m, e, e+aT, e+aU, B)
	a = m.M
	dR = Fn12053(m, s, s+aT, s+aU, B)
	a = m.M
	dS = Fn12053(m, r, r+aT, r+aU, B)
	a = m.M
	af = dQ
	ag = dR
	ah = dS
a2:
	bT = 12
	bU = *(*int32)(unsafe.Add(a, uint32(af+bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bT)))
	ai = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ai == aj {
		goto a3
	}
	aV = base.B2i32(uint32(ai) < uint32(aj))
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == ak {
		goto a5
	}
	bX = base.B2i32(uint32(ai) < uint32(ak))
a6:
	if aV != bX {
		b0 = af
		goto a7
	}
	if aj == ak {
		goto a8
	}
	bY = base.B2i32(uint32(aj) < uint32(ak))
a9:
	if aV^bY != 0 {
		goto ba
	}
	bZ = ag
bb:
	b0 = bZ
a7:
	f = b0
e:
	aX = ac + -1
	ev = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ex
	b8 = base.I32_div_u_s(f-e, int32(24))
	if ad == 0 {
		goto bc
	}
	b9 = 12
	dT = *(*int32)(unsafe.Add(a, uint32(ad+b9)))
	dU = *(*int32)(unsafe.Add(a, uint32(f+b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca == cb {
		goto bd
	}
	cc = base.B2i32(uint32(ca) < uint32(cb))
be:
	if cc != 1 {
		goto f
	}
bc:
	if uint32(l3) < uint32(b) {
		goto d
	}
	cd = b * 24
	aY = l2 + cd
	aZ = 0
	ao = e
	a0 = aY
	a1 = b8
bf:
	ce = e + a1*24
	if uint32(ce) <= uint32(ao) {
		g = aZ
		C = ao
		cm = a0
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = aZ
	t = ao
	cg = a0
bh:
	a3 = cg + -24
	ch = 12
	dV = *(*int32)(unsafe.Add(a, uint32(t+ch)))
	dW = *(*int32)(unsafe.Add(a, uint32(f+ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if ci == cf {
		goto bi
	}
	a4 = base.B2i32(uint32(ci) < uint32(cf))
bj:
	if a4 != 0 {
		goto bk
	}
	cj = a3
bl:
	ck = 24
	a5 = cj + a2*ck
	ey = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = eA
	cl = a2 + a4
	a6 = t + ck
	if uint32(a6) < uint32(ce) {
		a2 = cl
		t = a6
		cg = a3
		goto bh
	}
	g = cl
	C = a6
	cm = a3
bg:
	if a1 == b {
		goto bm
	}
	cn = cm + -24
	co = 24
	a7 = cn + g*co
	eB = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = eD
	aZ = g
	ao = C + co
	a0 = cn
	a1 = b
	goto bf
a1:
	b1 = 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s+b1)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == am {
		goto bn
	}
	aW = base.B2i32(uint32(al) < uint32(am))
bo:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == an {
		goto bp
	}
	b5 = base.B2i32(uint32(al) < uint32(an))
bq:
	if aW != b5 {
		f = e
		goto e
	}
	if am == an {
		goto br
	}
	b6 = base.B2i32(uint32(am) < uint32(an))
bs:
	if aW^b6 != 0 {
		goto bt
	}
	b7 = s
bu:
	f = b7
	goto e
a3:
	aV = base.B2i32(uint32(bU) < uint32(bV))
	goto a4
a5:
	bX = base.B2i32(uint32(bU) < uint32(bW))
	goto a6
a8:
	bY = base.B2i32(uint32(bV) < uint32(bW))
	goto a9
ba:
	bZ = ah
	goto bb
bn:
	aW = base.B2i32(uint32(b2) < uint32(b3))
	goto bo
bp:
	b5 = base.B2i32(uint32(b2) < uint32(b4))
	goto bq
br:
	b6 = base.B2i32(uint32(b3) < uint32(b4))
	goto bs
bt:
	b7 = r
	goto bu
f:
	if uint32(l3) < uint32(b) {
		goto d
	}
	cs = b * 24
	bf = l2 + cs
	bg = 0
	aq = e
	bh = bf
	bi = b8
bv:
	ct = e + bi*24
	if uint32(ct) <= uint32(aq) {
		h = bg
		E = aq
		cB = bh
		goto bw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = bg
	u = aq
	cv = bh
bx:
	bk = cv + -24
	cw = 12
	dX = *(*int32)(unsafe.Add(a, uint32(f+cw)))
	dY = *(*int32)(unsafe.Add(a, uint32(u+cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if cu == cx {
		goto by
	}
	bl = base.B2i32(uint32(cx) <= uint32(cu))
bz:
	if bl != 0 {
		goto bA
	}
	cy = bk
bB:
	cz = 24
	bm = cy + bj*cz
	eN = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = eP
	cA = bj + bl
	bn = u + cz
	if uint32(bn) < uint32(ct) {
		bj = cA
		u = bn
		cv = bk
		goto bx
	}
	h = cA
	E = bn
	cB = bk
bw:
	if bi == b {
		goto bC
	}
	cC = 24
	bo = l2 + h*cC
	eQ = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = eS
	bg = h + 1
	aq = E + cC
	bh = cB + -24
	bi = b
	goto bv
bd:
	cc = base.B2i32(uint32(dT) < uint32(dU))
	goto be
bm:
	ap = g * 24
	if ap == 0 {
		goto bD
	}
	base.MemoryCopy(m, e, l2, ap)
bD:
	a8 = b - g
	if b == g {
		goto g
	}
	cp = e + ap
	if b == g+1 {
		bc = 0
		goto bE
	}
	D = bS + cd
	k = cp
	a9 = 0
bF:
	eE = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(k))) = eG
	cq = 24
	ba = aY + (a9^536870910)*cq
	eH = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(k+cq))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(ba+16)))
	*(*int64)(unsafe.Add(a, uint32(k+40))) = eJ
	bb = a9 + 2
	if a8&-2 != bb {
		D = D + -48
		k = k + 48
		a9 = bb
		goto bF
	}
	if a8&1 == 0 {
		goto g
	}
	bc = bb
bE:
	cr = 24
	bd = cp + bc*cr
	be = aY + (bc^-1)*cr
	eK = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eM
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto aW
	}
	Fn12052(m, e+ap, a8, l2, l3, aX, y+8)
	a = m.M
	if uint32(g) < 33 {
		d = e
		o = g
		goto b
	}
	b = g
	ac = aX
	goto c
bi:
	a4 = base.B2i32(uint32(dV) < uint32(dW))
	goto bj
bk:
	cj = l2
	goto bl
bC:
	bp = h * 24
	if bp == 0 {
		goto bG
	}
	base.MemoryCopy(m, e, l2, bp)
bG:
	if b == h {
		goto a
	}
	F = b - h
	ar = e + bp
	if b == h+1 {
		bt = 0
		goto bH
	}
	l = ar
	bq = 0
	G = bS + cs
bI:
	eT = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l))) = eV
	cD = 24
	br = bf + (bq^536870910)*cD
	eW = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(l+cD))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(br+16)))
	*(*int64)(unsafe.Add(a, uint32(l+40))) = eY
	bs = bq + 2
	if F&-2 != bs {
		l = l + 48
		bq = bs
		G = G + -48
		goto bI
	}
	if F&1 == 0 {
		goto bJ
	}
	bt = bs
bH:
	cE = 24
	bu = ar + bt*cE
	bv = bf + (bt^-1)*cE
	eZ = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = e1
bJ:
	if uint32(b) < uint32(h) {
		goto aX
	}
	if uint32(F) < 33 {
		d = ar
		o = F
		goto b
	}
	e = ar
	b = F
	ac = aX
	ad = 0
	goto c
by:
	bl = base.B2i32(uint32(dY) <= uint32(dX))
	goto bz
bA:
	cy = l2
	goto bB
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	dd = v * 24
	bC = l2 + dd
	bD = d + dd
	ft = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = fv
	w = cF
	goto ar
j:
	bw = base.B2i32(uint32(d2) < uint32(d3))
	goto k
l:
	cI = 48
	goto m
n:
	bx = base.B2i32(uint32(d4) < uint32(d5))
	goto o
p:
	cL = 72
	goto q
r:
	av = base.B2i32(uint32(d6) < uint32(d7))
	goto s
t:
	cP = H
	goto u
v:
	aw = base.B2i32(uint32(d8) < uint32(d9))
	goto w
x:
	J = at
	goto y
z:
	cT = I
	goto A
B:
	K = au
	goto C
D:
	ax = I
	goto E
F:
	by = base.B2i32(uint32(ea) < uint32(eb))
	goto G
H:
	ay = J
	goto I
J:
	az = K
	goto K
L:
	aA = H
	goto M
N:
	bz = base.B2i32(uint32(ec) < uint32(ed))
	goto O
P:
	cZ = 48
	goto Q
R:
	bA = base.B2i32(uint32(ee) < uint32(ef))
	goto S
T:
	c2 = 72
	goto U
V:
	aD = base.B2i32(uint32(eg) < uint32(eh))
	goto W
X:
	c6 = L
	goto Y
Z:
	aE = base.B2i32(uint32(ei) < uint32(ej))
	goto aa
ab:
	O = aB
	goto ac
ad:
	da = N
	goto ae
af:
	P = aC
	goto ag
ah:
	aF = N
	goto ai
aj:
	bB = base.B2i32(uint32(ek) < uint32(el))
	goto ak
al:
	aG = O
	goto am
an:
	aH = P
	goto ao
ap:
	aI = L
	goto aq
au:
	dh = base.B2i32(uint32(bH) < uint32(em))
	goto av
bK:
	R = l2 + di
	goto az
ay:
	di = aJ + -24
	en = *(*int32)(unsafe.Add(a, uint32(z+-36)))
	dj = *(*int32)(unsafe.Add(a, uint32(z+-48)))
	if Q == dj {
		goto bL
	}
	dk = base.B2i32(uint32(Q) < uint32(dj))
bM:
	if dk != 0 {
		aJ = di
		goto ax
	}
	goto bK
bL:
	dk = base.B2i32(uint32(bH) < uint32(en))
	goto bM
aC:
	dq = base.B2i32(uint32(bO) < uint32(eo))
	goto aD
bN:
	U = dr + bJ
	goto aH
aG:
	dr = bP + -24
	ep = *(*int32)(unsafe.Add(a, uint32(A+-36)))
	ds = *(*int32)(unsafe.Add(a, uint32(A+-48)))
	if T == ds {
		goto bO
	}
	dt = base.B2i32(uint32(T) < uint32(ds))
bP:
	if dt != 0 {
		bP = dr
		bQ = bQ + 24
		goto aF
	}
	goto bN
bO:
	dt = base.B2i32(uint32(bO) < uint32(ep))
	goto bP
aJ:
	aK = base.B2i32(uint32(eq) < uint32(er))
	goto aK
aL:
	aL = aa
	goto aM
aN:
	aM = base.B2i32(uint32(es) < uint32(et))
	goto aO
aP:
	aN = Y
	goto aQ
aS:
	aR = x
	goto aT
}
func Fn12139(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, c, q, r, s, t, u, d, v, w, K, e, x int32
	var L, N, O, y, z, P, f, A, Q, g, B, R, S, T, b, h int32
	var C, D, E, i, F, G, U, j, H, V, W, X, I, Y, J, Z int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114111 < uint32(l) {
		goto j
	}
	n = 2
k:
	switch n {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto l
	case 6:
		goto m
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto n
	}
	c = o
	q = p
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(r) {
		goto p
	}
	s = 2
q:
	switch s {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto t
	}
	d = t
	v = u
u:
	Fn12139(m, d)
	a = m.M
	w = v + -1
	if w != 0 {
		d = d + 88
		v = w
		goto u
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto c
	}
	f = t
e:
	Fn12725(m, f)
	a = m.M
c:
	A = q + -1
	if A != 0 {
		c = c + 88
		q = A
		goto o
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q == 0 {
		goto b
	}
	k = o
f:
	Fn12726(m, k)
	a = m.M
b:
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4+J)))
	k = Z
	goto f
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11657(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == -1 {
		goto v
	}
	if 1114111 < uint32(h) {
		goto w
	}
	C = 2
x:
	switch C {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto y
	case 6:
		goto z
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto A
	}
	i = D
	F = E
B:
	Fn12139(m, i)
	a = m.M
	G = F + -1
	if G != 0 {
		i = i + 88
		F = G
		goto B
	}
A:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto a
	}
	Fn12725(m, D)
	a = m.M
d:
	k = b
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g < 0 {
		goto C
	}
	B = 2
D:
	switch B {
	case 0:
		goto b
	case 1:
		goto E
	default:
	}
	if g != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, R)
		a = m.M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto b
	}
	J = 16
	goto g
j:
	n = l + -1114112
	goto k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c+4+z)))
	f = P
	goto e
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12140(m, y)
	a = m.M
	f = y
	goto e
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < 0 {
		goto F
	}
	x = 2
G:
	switch x {
	case 0:
		goto c
	case 1:
		goto H
	default:
	}
	if e == 0 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, L)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N == 0 {
		goto c
	}
	z = 16
	goto h
p:
	s = r + -1114112
	goto q
H:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto c
	}
	z = 8
	goto h
F:
	x = e ^ -2147483648
	goto G
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T == 0 {
		goto b
	}
	J = 8
	goto g
C:
	B = g ^ -2147483648
	goto D
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4+I)))
	Fn12725(m, Y)
	a = m.M
	goto d
a:
	goto d
v:
	Fn12142(m, b+4)
	a = m.M
	Fn12142(m, b+8)
	a = m.M
	goto a
z:
	Fn12141(m, b+4)
	a = m.M
	goto d
y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j < 0 {
		goto J
	}
	H = 2
K:
	switch H {
	case 0:
		goto a
	case 1:
		goto L
	default:
	}
	if j == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, V)
	a = m.M
M:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto a
	}
	I = 16
	goto i
w:
	C = h + -1114112
	goto x
L:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto a
	}
	I = 8
	goto i
J:
	H = j ^ -2147483648
	goto K
}
func Fn12140(m *base.Module, l0 int32) {
	a := m.M
	var f, u, v, w, e, x, y, z, A, B, g, C, D, ae, h, E int32
	var af, ag, ah, F, G, ai, i, H, aj, j, I, ak, al, am, d, k int32
	var J, K, L, l, N, O, an, n, P, ao, ap, aq, Q, ar, b, o int32
	var R, S, as, p, T, U, at, au, q, V, av, aw, ax, W, ay, c int32
	var r, X, Y, az, s, Z, aa, aA, aB, t, ab, aC, aD, aE, ac, aF int32
	var ad, aG int32
	Fn11657(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == -1 {
		goto o
	}
	if 1114111 < uint32(f) {
		goto p
	}
	u = 2
q:
	switch u {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto t
	}
	e = v
	x = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1114111 < uint32(y) {
		goto v
	}
	z = 2
w:
	switch z {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto z
	}
	g = A
	C = B
A:
	Fn12139(m, g)
	a = m.M
	D = C + -1
	if D != 0 {
		g = g + 88
		C = D
		goto A
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae == 0 {
		goto e
	}
	i = A
i:
	Fn12725(m, i)
	a = m.M
e:
	H = x + -1
	if H != 0 {
		e = e + 88
		x = H
		goto u
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj == 0 {
		goto a
	}
	Fn12726(m, v)
	a = m.M
	return
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4+ad)))
	Fn12726(m, aG)
	a = m.M
	return
a:
	return
o:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn11657(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == -1 {
		goto B
	}
	if 1114111 < uint32(o) {
		goto C
	}
	R = 2
D:
	switch R {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = as
	T = S
H:
	Fn12139(m, p)
	a = m.M
	U = T + -1
	if U != 0 {
		p = p + 88
		T = U
		goto H
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, au)
	a = m.M
	Fn12725(m, b)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn11657(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == -1 {
		goto I
	}
	if 1114111 < uint32(r) {
		goto J
	}
	X = 2
K:
	switch X {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = az
	Z = Y
O:
	Fn12139(m, s)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		s = s + 88
		Z = aa
		goto O
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aB)
	a = m.M
	Fn12725(m, c)
	a = m.M
g:
	goto a
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn11657(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == -1 {
		goto P
	}
	if 1114111 < uint32(k) {
		goto Q
	}
	J = 2
R:
	switch J {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		goto U
	}
	l = K
	N = L
V:
	Fn12139(m, l)
	a = m.M
	O = N + -1
	if O != 0 {
		l = l + 88
		N = O
		goto V
	}
U:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == 0 {
		goto d
	}
	Fn12725(m, K)
	a = m.M
	Fn12725(m, d)
	a = m.M
h:
	return
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j < 0 {
		goto W
	}
	I = 2
X:
	switch I {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if j != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, ak)
		a = m.M
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto a
	}
	ad = 16
	goto j
p:
	u = f + -1114112
	goto q
k:
	ai = *(*int32)(unsafe.Add(a, uint32(e+4+G)))
	i = ai
	goto i
y:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn12140(m, F)
	a = m.M
	i = F
	goto i
x:
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h < 0 {
		goto Z
	}
	E = 2
aa:
	switch E {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if h == 0 {
		goto ac
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, af)
	a = m.M
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ag == 0 {
		goto e
	}
	G = 16
	goto k
v:
	z = y + -1114112
	goto w
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto e
	}
	G = 8
	goto k
Z:
	E = h ^ -2147483648
	goto aa
Y:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto a
	}
	ad = 8
	goto j
W:
	I = j ^ -2147483648
	goto X
l:
	ar = *(*int32)(unsafe.Add(a, uint32(d+4+Q)))
	Fn12725(m, ar)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto h
d:
	Fn12725(m, d)
	a = m.M
	goto h
P:
	Fn12142(m, d+4)
	a = m.M
	Fn12142(m, d+8)
	a = m.M
	goto d
T:
	Fn12141(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto h
S:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n < 0 {
		goto ad
	}
	P = 2
ae:
	switch P {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if n == 0 {
		goto ag
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, ao)
	a = m.M
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap == 0 {
		goto d
	}
	Q = 16
	goto l
Q:
	J = k + -1114112
	goto R
af:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto d
	}
	Q = 8
	goto l
ad:
	P = n ^ -2147483648
	goto ae
m:
	ay = *(*int32)(unsafe.Add(a, uint32(b+4+W)))
	Fn12725(m, ay)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto f
b:
	Fn12725(m, b)
	a = m.M
	goto f
B:
	Fn12142(m, b+4)
	a = m.M
	Fn12142(m, b+8)
	a = m.M
	goto b
F:
	Fn12141(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto f
E:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q < 0 {
		goto ah
	}
	V = 2
ai:
	switch V {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if q == 0 {
		goto ak
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, av)
	a = m.M
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto b
	}
	W = 16
	goto m
C:
	R = o + -1114112
	goto D
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax == 0 {
		goto b
	}
	W = 8
	goto m
ah:
	V = q ^ -2147483648
	goto ai
n:
	aF = *(*int32)(unsafe.Add(a, uint32(c+4+ac)))
	Fn12725(m, aF)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto g
c:
	Fn12725(m, c)
	a = m.M
	goto g
I:
	Fn12142(m, c+4)
	a = m.M
	Fn12142(m, c+8)
	a = m.M
	goto c
M:
	Fn12141(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto g
L:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t < 0 {
		goto al
	}
	ab = 2
am:
	switch ab {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if t == 0 {
		goto ao
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aC)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD == 0 {
		goto c
	}
	ac = 16
	goto n
J:
	X = r + -1114112
	goto K
an:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE == 0 {
		goto c
	}
	ac = 8
	goto n
al:
	ab = t ^ -2147483648
	goto am
}
func Fn12141(m *base.Module, l0 int32) {
	a := m.M
	var d, g, v, w, x, f, y, z, A, B, C, h, D, E, af, i int32
	var F, ag, ah, ai, G, H, aj, j, I, ak, k, J, al, am, an, e int32
	var l, K, L, N, n, O, P, ao, o, Q, ap, aq, ar, R, as, b int32
	var p, S, T, at, q, U, V, au, av, r, W, aw, ax, ay, X, az int32
	var c, s, Y, Z, aA, t, aa, ab, aB, aC, u, ac, aD, aE, aF, ad int32
	var aG, ae, aH int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11657(m, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == -1 {
		goto o
	}
	if 1114111 < uint32(g) {
		goto p
	}
	v = 2
q:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto t
	}
	f = w
	y = x
u:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(z) {
		goto v
	}
	A = 2
w:
	switch A {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == 0 {
		goto z
	}
	h = B
	D = C
A:
	Fn12139(m, h)
	a = m.M
	E = D + -1
	if E != 0 {
		h = h + 88
		D = E
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af == 0 {
		goto e
	}
	j = B
i:
	Fn12725(m, j)
	a = m.M
e:
	I = y + -1
	if I != 0 {
		f = f + 88
		y = I
		goto u
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto a
	}
	Fn12726(m, w)
	a = m.M
	Fn12726(m, d)
	a = m.M
	return
j:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4+ae)))
	Fn12726(m, aH)
	a = m.M
	Fn12726(m, d)
	a = m.M
	return
a:
	Fn12726(m, d)
	a = m.M
	return
o:
	b = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn11657(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == -1 {
		goto B
	}
	if 1114111 < uint32(p) {
		goto C
	}
	S = 2
D:
	switch S {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = at
	U = T
H:
	Fn12139(m, q)
	a = m.M
	V = U + -1
	if V != 0 {
		q = q + 88
		U = V
		goto H
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, av)
	a = m.M
	Fn12725(m, b)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn11657(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == -1 {
		goto I
	}
	if 1114111 < uint32(s) {
		goto J
	}
	Y = 2
K:
	switch Y {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 0 {
		goto N
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = aA
	aa = Z
O:
	Fn12139(m, t)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		t = t + 88
		aa = ab
		goto O
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aC)
	a = m.M
	Fn12725(m, c)
	a = m.M
g:
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn11657(m, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == -1 {
		goto P
	}
	if 1114111 < uint32(l) {
		goto Q
	}
	K = 2
R:
	switch K {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N == 0 {
		goto U
	}
	n = L
	O = N
V:
	Fn12139(m, n)
	a = m.M
	P = O + -1
	if P != 0 {
		n = n + 88
		O = P
		goto V
	}
U:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao == 0 {
		goto d
	}
	Fn12725(m, L)
	a = m.M
	Fn12725(m, e)
	a = m.M
h:
	Fn12726(m, d)
	a = m.M
	return
r:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k < 0 {
		goto W
	}
	J = 2
X:
	switch J {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if k != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(d)+8))
		Fn12726(m, al)
		a = m.M
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am == 0 {
		goto a
	}
	ae = 16
	goto j
p:
	v = g + -1114112
	goto q
k:
	aj = *(*int32)(unsafe.Add(a, uint32(f+4+H)))
	j = aj
	goto i
y:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn12140(m, G)
	a = m.M
	j = G
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i < 0 {
		goto Z
	}
	F = 2
aa:
	switch F {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if i == 0 {
		goto ac
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ah == 0 {
		goto e
	}
	H = 16
	goto k
v:
	A = z + -1114112
	goto w
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 0 {
		goto e
	}
	H = 8
	goto k
Z:
	F = i ^ -2147483648
	goto aa
Y:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == 0 {
		goto a
	}
	ae = 8
	goto j
W:
	J = k ^ -2147483648
	goto X
l:
	as = *(*int32)(unsafe.Add(a, uint32(e+4+R)))
	Fn12725(m, as)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto h
d:
	Fn12725(m, e)
	a = m.M
	goto h
P:
	Fn12142(m, e+4)
	a = m.M
	Fn12142(m, e+8)
	a = m.M
	goto d
T:
	Fn12141(m, e+4)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto h
S:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o < 0 {
		goto ad
	}
	Q = 2
ae:
	switch Q {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if o == 0 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, ap)
	a = m.M
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == 0 {
		goto d
	}
	R = 16
	goto l
Q:
	K = l + -1114112
	goto R
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == 0 {
		goto d
	}
	R = 8
	goto l
ad:
	Q = o ^ -2147483648
	goto ae
m:
	az = *(*int32)(unsafe.Add(a, uint32(b+4+X)))
	Fn12725(m, az)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto f
b:
	Fn12725(m, b)
	a = m.M
	goto f
B:
	Fn12142(m, b+4)
	a = m.M
	Fn12142(m, b+8)
	a = m.M
	goto b
F:
	Fn12141(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto f
E:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r < 0 {
		goto ah
	}
	W = 2
ai:
	switch W {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if r == 0 {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aw)
	a = m.M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == 0 {
		goto b
	}
	X = 16
	goto m
C:
	S = p + -1114112
	goto D
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay == 0 {
		goto b
	}
	X = 8
	goto m
ah:
	W = r ^ -2147483648
	goto ai
n:
	aG = *(*int32)(unsafe.Add(a, uint32(c+4+ad)))
	Fn12725(m, aG)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto g
c:
	Fn12725(m, c)
	a = m.M
	goto g
I:
	Fn12142(m, c+4)
	a = m.M
	Fn12142(m, c+8)
	a = m.M
	goto c
M:
	Fn12141(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto g
L:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < 0 {
		goto al
	}
	ac = 2
am:
	switch ac {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if u == 0 {
		goto ao
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aD)
	a = m.M
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE == 0 {
		goto c
	}
	ad = 16
	goto n
J:
	Y = s + -1114112
	goto K
an:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 0 {
		goto c
	}
	ad = 8
	goto n
al:
	ac = u ^ -2147483648
	goto am
}
func Fn12142(m *base.Module, l0 int32) {
	a := m.M
	var b, g, v, w, ae, f, x, y, z, A, B, h, C, D, af, i int32
	var E, ag, ah, ai, F, G, aj, j, H, ak, al, k, I, am, an, ao int32
	var e, l, J, K, L, n, N, O, ap, o, P, aq, ar, as, Q, at int32
	var c, p, R, S, au, q, T, U, av, aw, r, V, ax, ay, az, W int32
	var aA, d, s, X, Y, aB, t, Z, aa, aC, aD, u, ab, aE, aF, aG int32
	var ac, aH, ad, aI int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11657(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == -1 {
		goto o
	}
	if 1114111 < uint32(g) {
		goto p
	}
	v = 2
q:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = ae
	x = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(y) {
		goto v
	}
	z = 2
w:
	switch z {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == 0 {
		goto z
	}
	h = A
	C = B
A:
	Fn12139(m, h)
	a = m.M
	D = C + -1
	if D != 0 {
		h = h + 88
		C = D
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af == 0 {
		goto e
	}
	j = A
i:
	Fn12725(m, j)
	a = m.M
e:
	H = x + -1
	if H != 0 {
		f = f + 88
		x = H
		goto u
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, al)
	a = m.M
	Fn12726(m, b)
	a = m.M
	return
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b+4+ad)))
	Fn12726(m, aI)
	a = m.M
	Fn12726(m, b)
	a = m.M
	return
a:
	Fn12726(m, b)
	a = m.M
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn11657(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == -1 {
		goto B
	}
	if 1114111 < uint32(p) {
		goto C
	}
	R = 2
D:
	switch R {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = au
	T = S
H:
	Fn12139(m, q)
	a = m.M
	U = T + -1
	if U != 0 {
		q = q + 88
		T = U
		goto H
	}
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aw)
	a = m.M
	Fn12725(m, c)
	a = m.M
f:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn11657(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == -1 {
		goto I
	}
	if 1114111 < uint32(s) {
		goto J
	}
	X = 2
K:
	switch X {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y == 0 {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = aB
	Z = Y
O:
	Fn12139(m, t)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		t = t + 88
		Z = aa
		goto O
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, aD)
	a = m.M
	Fn12725(m, d)
	a = m.M
g:
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn11657(m, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == -1 {
		goto P
	}
	if 1114111 < uint32(l) {
		goto Q
	}
	J = 2
R:
	switch J {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		goto U
	}
	n = K
	N = L
V:
	Fn12139(m, n)
	a = m.M
	O = N + -1
	if O != 0 {
		n = n + 88
		N = O
		goto V
	}
U:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ap == 0 {
		goto d
	}
	Fn12725(m, K)
	a = m.M
	Fn12725(m, e)
	a = m.M
h:
	Fn12726(m, b)
	a = m.M
	return
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k < 0 {
		goto W
	}
	I = 2
X:
	switch I {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if k != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, am)
		a = m.M
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto a
	}
	ad = 16
	goto j
p:
	v = g + -1114112
	goto q
k:
	aj = *(*int32)(unsafe.Add(a, uint32(f+4+G)))
	j = aj
	goto i
y:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn12140(m, F)
	a = m.M
	j = F
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i < 0 {
		goto Z
	}
	E = 2
aa:
	switch E {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if i == 0 {
		goto ac
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ah == 0 {
		goto e
	}
	G = 16
	goto k
v:
	z = y + -1114112
	goto w
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 0 {
		goto e
	}
	G = 8
	goto k
Z:
	E = i ^ -2147483648
	goto aa
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		goto a
	}
	ad = 8
	goto j
W:
	I = k ^ -2147483648
	goto X
l:
	at = *(*int32)(unsafe.Add(a, uint32(e+4+Q)))
	Fn12725(m, at)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto h
d:
	Fn12725(m, e)
	a = m.M
	goto h
P:
	Fn12142(m, e+4)
	a = m.M
	Fn12142(m, e+8)
	a = m.M
	goto d
T:
	Fn12141(m, e+4)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto h
S:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o < 0 {
		goto ad
	}
	P = 2
ae:
	switch P {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if o == 0 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, aq)
	a = m.M
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar == 0 {
		goto d
	}
	Q = 16
	goto l
Q:
	J = l + -1114112
	goto R
af:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as == 0 {
		goto d
	}
	Q = 8
	goto l
ad:
	P = o ^ -2147483648
	goto ae
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4+W)))
	Fn12725(m, aA)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto f
b:
	Fn12725(m, c)
	a = m.M
	goto f
B:
	Fn12142(m, c+4)
	a = m.M
	Fn12142(m, c+8)
	a = m.M
	goto b
F:
	Fn12141(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto f
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r < 0 {
		goto ah
	}
	V = 2
ai:
	switch V {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if r == 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, ax)
	a = m.M
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay == 0 {
		goto b
	}
	W = 16
	goto m
C:
	R = p + -1114112
	goto D
aj:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az == 0 {
		goto b
	}
	W = 8
	goto m
ah:
	V = r ^ -2147483648
	goto ai
n:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4+ac)))
	Fn12725(m, aH)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto g
c:
	Fn12725(m, d)
	a = m.M
	goto g
I:
	Fn12142(m, d+4)
	a = m.M
	Fn12142(m, d+8)
	a = m.M
	goto c
M:
	Fn12141(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto g
L:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < 0 {
		goto al
	}
	ab = 2
am:
	switch ab {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if u == 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, aE)
	a = m.M
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aF == 0 {
		goto c
	}
	ac = 16
	goto n
J:
	X = s + -1114112
	goto K
an:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 0 {
		goto c
	}
	ac = 8
	goto n
al:
	ab = u ^ -2147483648
	goto am
}
func Fn12472(m *base.Module, l0 int32) int32 {
	return 0
}
