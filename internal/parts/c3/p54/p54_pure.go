//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p53"
	"unsafe"
)

func Fn1266(m *base.Module) int32 {
	a := m.M
	var cz, b, aY, c, ah, cA, cB, cC, cD, aZ, ai, cE, cF, cG, cH, a0 int32
	var aj, cI, cJ, cK, cL, a1, ak, cM, cN, cO, cP, a2, al, cQ, cR, cS int32
	var cT, a3, am, cU, cV, cW, cX, a4, an, cY, cZ, c0, c1, a5, ao, c2 int32
	var c3, c4, c5, a6, ap, c6, c7, c8, c9, a7, aq, da, db, dc, dd, a8 int32
	var ar, de, df, dg, dh, a9, v, di, dj, dk, dl, dm, ba, as, dn, do int32
	var dp, dq, bb, at, dr, ds, dt, du, bc, au, dv, dw, dx, dy, bd, av int32
	var dz, dA, dB, dC, be, aw, dD, dE, dF, dG, bf, ax, dH, dI, dJ, dK int32
	var bg, ay, dL, dM, dN, dO, bh, az, dP, dQ, dR, dS, bi, aA, dT, dU int32
	var dV, dW, bj, aB, dX, dY, dZ, d0, bk, aC, d1, d2, d3, d4, bl, aD int32
	var d5, d6, d7, d8, bm, aE, d9, ea, eb, ec, bn, aF, ed, ee, ef, eg int32
	var bo, aG, eh, ei, ej, ek, bp, n, el, em, en, eo, ep, eq, er, es int32
	var bq, w, et, eu, ev, ew, ex, br, x, ey, ez, eA, eB, eC, bs, y int32
	var eD, eE, eF, eG, eH, bt, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, bu, z, eS, eT, eU, eV, eW, bv, f, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, bw, A, e8, e9, fa, fb, fc, bx, j, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, by, B, fn, fo, fp, fq, fr, bz int32
	var C, fs, ft, fu, fv, fw, bA, aH, fx, fy, fz, fA, bB, d, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bC, D, fN, fO, fP, fQ int32
	var fR, bD, E, fS, fT, fU, fV, bE, q, fW, fX, fY, fZ, f0, f1, f2 int32
	var bF, F, f3, f4, f5, f6, f7, bG, G, f8, f9, ga, gb, bH, r, gc int32
	var gd, ge, gf, gg, gh, gi, bI, H, gj, gk, gl, gm, gn, bJ, I, gp int32
	var gq, gr, gs, bK, s, gt, gu, gv, aV, gw, gx, gy, bL, o, gz, gA int32
	var gB, gC, gD, gE, gF, gG, bM, u, gH, gI, gJ, gK, gL, gM, bN, J int32
	var gN, gO, gP, gQ, gR, bO, e, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, bP, g, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var bQ, K, hf, hg, hh, hi, hj, bR, L, hk, hl, hm, hn, ho, bS, N int32
	var hp, hq, hr, hs, ht, bT, O, hu, hv, hw, hx, hy, bU, P, hz, hA int32
	var hB, hC, hD, bV, Q, hE, hF, hG, hH, hI, bW, R, hJ, hK, hL, hM int32
	var hN, bX, S, hO, hP, hQ, hR, hS, bY, aI, hT, hU, hV, hW, bZ, aJ int32
	var hX, hY, hZ, h0, b0, aK, h1, h2, h3, h4, b1, T, h5, h6, h7, h8 int32
	var h9, b2, U, ia, ib, ic, id, ie, b3, V, ig, ih, ii, ij, ik, b4 int32
	var aL, il, im, in, io, b5, aM, ip, iq, ir, is, b6, aN, it, iu, iv int32
	var iw, b7, aO, ix, iy, iz, iA, b8, W, iB, iC, iD, iE, iF, b9, X int32
	var iG, iH, iI, iJ, iK, ca, Y, iL, iM, iN, iO, iP, cb, aP, iQ, iR int32
	var iS, iT, cc, aQ, iU, iV, iW, iX, cd, aR, iY, iZ, i0, i1, ce, aS int32
	var i2, i3, i4, i5, cf, aT, i6, i7, i8, i9, cg, Z, ja, jb, jc, jd int32
	var je, ch, aa, jf, jg, jh, ji, jj, ci, ab, jk, jl, jm, jn, jo, cj int32
	var h, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, ck, t, jA, jB int32
	var jC, jD, jE, jF, jG, cl, ac, jH, jI, jJ, jK, jL, cm, l, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, cn, k, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, co, ad, j5, j6, j7, j8, cp, ae, j9, ka, kb, kc, kd int32
	var cq, af, ke, kf, kg, kh, ki, cr, ag, kj, kk, kl, km, kn, cs, p int32
	var ko, kp, kq, kr, ks, kt, ku, kv, ct, cu, cv, aW, cw, aX, cx, cy int32
	var aU int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL int64
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0, l1, l2, l3 int64
	var l4 int64
	cz = m.G0
	b = cz - 800
	m.G0 = b
	aY = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aU = aY
		goto b
	}
	ah = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cA
	kw = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kw
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	aZ = Fn1310(m, b+744, b+752, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))) = aZ
	if aZ == 0 {
		goto a
	}
	ai = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cE
	kx = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kx
	cF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	a0 = Fn1310(m, b+736, b+752, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))) = a0
	if a0 == 0 {
		goto a
	}
	aj = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cI
	ky = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ky
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[3])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	a1 = Fn1310(m, b+728, b+752, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))) = a1
	if a1 == 0 {
		goto a
	}
	ak = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cM
	kz = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kz
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	a2 = Fn1310(m, b+720, b+752, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12]))) = a2
	if a2 == 0 {
		goto a
	}
	al = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cQ
	kA = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kA
	cR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	a3 = Fn1310(m, b+712, b+752, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14]))) = a3
	if a3 == 0 {
		goto a
	}
	am = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cU
	kB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kB
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	cW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	cX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	a4 = Fn1310(m, b+704, b+752, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16]))) = a4
	if a4 == 0 {
		goto a
	}
	an = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cY
	kC = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kC
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	c0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	c1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	a5 = Fn1310(m, b+696, b+752, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21]))) = a5
	if a5 == 0 {
		goto a
	}
	ao = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = c2
	kD = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kD
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	a6 = Fn1310(m, b+688, b+752, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[23]))) = a6
	if a6 == 0 {
		goto a
	}
	ap = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = c6
	kE = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kE
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	a7 = Fn1310(m, b+680, b+752, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26]))) = a7
	if a7 == 0 {
		goto a
	}
	aq = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = da
	kF = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kF
	db = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	a8 = Fn1310(m, b+672, b+752, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = de
	kG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kG
	df = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	a9 = Fn1310(m, b+664, b+752, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[33]))) = a9
	if a9 == 0 {
		goto a
	}
	v = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = dj
	kH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kH
	dk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	ba = Fn1310(m, b+656, b+752, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dn
	kI = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kI
	do = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	dp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	bb = Fn1310(m, b+648, b+752, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dr
	kJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kJ
	ds = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	bc = Fn1310(m, b+640, b+752, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dv
	kK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kK
	dw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	bd = Fn1310(m, b+632, b+752, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[44]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dz
	kL = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kL
	dA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	dC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	be = Fn1310(m, b+624, b+752, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dD
	kM = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kM
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	bf = Fn1310(m, b+616, b+752, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48]))) = bf
	if bf == 0 {
		goto a
	}
	ax = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dH
	kN = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kN
	dI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	bg = Fn1310(m, b+608, b+752, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[50]))) = bg
	if bg == 0 {
		goto a
	}
	ay = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dL
	kO = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kO
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	dN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[7])))
	bh = Fn1310(m, b+600, b+752, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[52]))) = bh
	if bh == 0 {
		goto a
	}
	az = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dP
	kP = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kP
	dQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	bi = Fn1310(m, b+592, b+752, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54]))) = bi
	if bi == 0 {
		goto a
	}
	aA = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dT
	kQ = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kQ
	dU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	bj = Fn1310(m, b+584, b+752, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56]))) = bj
	if bj == 0 {
		goto a
	}
	aB = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = dX
	kR = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kR
	dY = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	bk = Fn1310(m, b+576, b+752, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[58]))) = bk
	if bk == 0 {
		goto a
	}
	aC = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = d1
	kS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kS
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	bl = Fn1310(m, b+568, b+752, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60]))) = bl
	if bl == 0 {
		goto a
	}
	aD = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = d5
	kT = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kT
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	bm = Fn1310(m, b+560, b+752, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62]))) = bm
	if bm == 0 {
		goto a
	}
	aE = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = d9
	kU = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kU
	ea = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[65])))
	ec = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66])))
	bn = Fn1310(m, b+552, b+752, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[67]))) = bn
	if bn == 0 {
		goto a
	}
	aF = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ed
	kV = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kV
	ee = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[65])))
	eg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	bo = Fn1310(m, b+544, b+752, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[70]))) = bo
	if bo == 0 {
		goto a
	}
	aG = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = eh
	kW = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kW
	ei = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	ej = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65])))
	ek = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[72])))
	bp = Fn1310(m, b+536, b+752, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[73]))) = bp
	if bp == 0 {
		goto a
	}
	n = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = el
	em = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = em
	en = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = ep
	kX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kX
	eq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	er = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	es = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	bq = Fn1310(m, b+528, b+752, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = bq
	if bq == 0 {
		goto a
	}
	w = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = eu
	kY = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kY
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	br = Fn1310(m, b+520, b+752, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86]))) = br
	if br == 0 {
		goto a
	}
	x = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ez
	kZ = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kZ
	eA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	eB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	eC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	bs = Fn1310(m, b+512, b+752, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))) = bs
	if bs == 0 {
		goto a
	}
	y = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = eE
	k0 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k0
	eF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	bt = Fn1310(m, b+504, b+752, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93]))) = bt
	if bt == 0 {
		goto a
	}
	i = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	k1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k1
	bu = Fn1310(m, b+496, b+752, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = bu
	if bu == 0 {
		goto a
	}
	z = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = eT
	k2 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k2
	eU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	bv = Fn1310(m, b+488, b+752, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107]))) = bv
	if bv == 0 {
		goto a
	}
	f = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	k3 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k3
	bw = Fn1310(m, b+480, b+752, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = bw
	if bw == 0 {
		goto a
	}
	A = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = e9
	k4 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k4
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	fc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	bx = Fn1310(m, b+472, b+752, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115]))) = bx
	if bx == 0 {
		goto a
	}
	j = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	k5 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k5
	by = Fn1310(m, b+464, b+752, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = by
	if by == 0 {
		goto a
	}
	B = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fo
	k6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k6
	fp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	bz = Fn1310(m, b+456, b+752, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127]))) = bz
	if bz == 0 {
		goto a
	}
	C = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ft
	k7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k7
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	fv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	fw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	bA = Fn1310(m, b+448, b+752, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fx
	k8 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k8
	fy = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	fz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[133])))
	fA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[134])))
	bB = Fn1310(m, b+440, b+752, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[135]))) = bB
	if bB == 0 {
		goto a
	}
	d = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = fJ
	k9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k9
	fK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	bC = Fn1310(m, b+432, b+752, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = bC
	if bC == 0 {
		goto a
	}
	D = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fO
	la = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = la
	fP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	bD = Fn1310(m, b+424, b+752, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[143]))) = bD
	if bD == 0 {
		goto a
	}
	E = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fS
	lb = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lc
	fT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	fU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	fV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	bE = Fn1310(m, b+416, b+752, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148]))) = bE
	if bE == 0 {
		goto a
	}
	q = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = fZ
	ld = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ld
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	bF = Fn1310(m, b+408, b+752, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))) = bF
	if bF == 0 {
		goto a
	}
	F = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = f4
	le = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = le
	f5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	f7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	bG = Fn1310(m, b+400, b+752, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[157]))) = bG
	if bG == 0 {
		goto a
	}
	G = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = f8
	lf = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lg
	f9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	ga = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	gb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	bH = Fn1310(m, b+392, b+752, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161]))) = bH
	if bH == 0 {
		goto a
	}
	r = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = gf
	lh = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lh
	gg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	gh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	gi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	bI = Fn1310(m, b+384, b+752, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = bI
	if bI == 0 {
		goto a
	}
	H = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gk
	li = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = li
	gl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	gm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	bJ = Fn1310(m, b+376, b+752, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168]))) = bJ
	if bJ == 0 {
		goto a
	}
	I = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gp
	lj = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lk
	gq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	gr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	gs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	bK = Fn1310(m, b+368, b+752, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172]))) = bK
	if bK == 0 {
		goto a
	}
	s = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = gv
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aV
	ll = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ll
	gw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	gx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	gy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	bL = Fn1310(m, b+360, b+752, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177]))) = bL
	if bL == 0 {
		goto a
	}
	o = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = gD
	lm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lm
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	bM = Fn1310(m, b+352, b+752, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))) = bM
	if bM == 0 {
		goto a
	}
	u = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = gJ
	ln = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ln
	gK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	gM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	bN = Fn1310(m, b+344, b+752, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186]))) = bN
	if bN == 0 {
		goto a
	}
	J = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gO
	lo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lo
	gP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	gQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	gR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	bO = Fn1310(m, b+336, b+752, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[188]))) = bO
	if bO == 0 {
		goto a
	}
	e = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = g0
	lp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lp
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	bP = Fn1310(m, b+328, b+752, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = bP
	if bP == 0 {
		goto a
	}
	g = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	hd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	he = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	lq = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lq
	bQ = Fn1310(m, b+320, b+752, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204]))) = bQ
	if bQ == 0 {
		goto a
	}
	K = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hg
	lr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lr
	hh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	hi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	hj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206])))
	bR = Fn1310(m, b+312, b+752, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207]))) = bR
	if bR == 0 {
		goto a
	}
	L = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hl
	ls = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ls
	hm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	hn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	ho = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	bS = Fn1310(m, b+304, b+752, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[210]))) = bS
	if bS == 0 {
		goto a
	}
	N = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hq
	lt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lt
	hr = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[212])))
	bT = Fn1310(m, b+296, b+752, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[213]))) = bT
	if bT == 0 {
		goto a
	}
	O = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hv
	lu = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lu
	hw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	hx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84])))
	hy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[209])))
	bU = Fn1310(m, b+288, b+752, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215]))) = bU
	if bU == 0 {
		goto a
	}
	P = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hA
	lv = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lv
	hB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	hC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	hD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[217])))
	bV = Fn1310(m, b+280, b+752, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[218]))) = bV
	if bV == 0 {
		goto a
	}
	Q = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hF
	lw = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lw
	hG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	hH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	hI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	bW = Fn1310(m, b+272, b+752, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[224]))) = bW
	if bW == 0 {
		goto a
	}
	R = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hK
	lx = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lx
	hL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	hM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	hN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[226])))
	bX = Fn1310(m, b+264, b+752, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[227]))) = bX
	if bX == 0 {
		goto a
	}
	S = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = hP
	ly = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ly
	hQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	hR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[230])))
	hS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231])))
	bY = Fn1310(m, b+256, b+752, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232]))) = bY
	if bY == 0 {
		goto a
	}
	aI = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hT
	lz = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lz
	hU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	hV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[234])))
	hW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[235])))
	bZ = Fn1310(m, b+248, b+752, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[236]))) = bZ
	if bZ == 0 {
		goto a
	}
	aJ = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hX
	lA = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lA
	hY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[238])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[239])))
	b0 = Fn1310(m, b+240, b+752, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[240]))) = b0
	if b0 == 0 {
		goto a
	}
	aK = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = h1
	lB = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lB
	h2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[242])))
	h4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[243])))
	b1 = Fn1310(m, b+232, b+752, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[244]))) = b1
	if b1 == 0 {
		goto a
	}
	T = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = h6
	lC = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lC
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[84])))
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246])))
	b2 = Fn1310(m, b+224, b+752, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247]))) = b2
	if b2 == 0 {
		goto a
	}
	U = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ib
	lD = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lD
	ic = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[249])))
	b3 = Fn1310(m, b+216, b+752, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[250]))) = b3
	if b3 == 0 {
		goto a
	}
	V = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ih
	lE = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lE
	ii = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252])))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[253])))
	b4 = Fn1310(m, b+208, b+752, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[254]))) = b4
	if b4 == 0 {
		goto a
	}
	aL = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = il
	lF = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lF
	im = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	in = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[256])))
	io = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257])))
	b5 = Fn1310(m, b+200, b+752, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[258]))) = b5
	if b5 == 0 {
		goto a
	}
	aM = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ip
	lG = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lG
	iq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	ir = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[260])))
	is = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[261])))
	b6 = Fn1310(m, b+192, b+752, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[262]))) = b6
	if b6 == 0 {
		goto a
	}
	aN = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = it
	lH = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lH
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	iv = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[264])))
	iw = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[265])))
	b7 = Fn1310(m, b+184, b+752, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[266]))) = b7
	if b7 == 0 {
		goto a
	}
	aO = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ix
	lI = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lI
	iy = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	iz = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[242])))
	iA = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[268])))
	b8 = Fn1310(m, b+176, b+752, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[269]))) = b8
	if b8 == 0 {
		goto a
	}
	W = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = iC
	lJ = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lJ
	iD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[84])))
	iF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	b9 = Fn1310(m, b+168, b+752, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[271]))) = b9
	if b9 == 0 {
		goto a
	}
	X = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = iH
	lK = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lK
	iI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	iJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	iK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	ca = Fn1310(m, b+160, b+752, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[274]))) = ca
	if ca == 0 {
		goto a
	}
	Y = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = iM
	lL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lL
	iN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	iO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[252])))
	iP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[253])))
	cb = Fn1310(m, b+152, b+752, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[276]))) = cb
	if cb == 0 {
		goto a
	}
	aP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iQ
	lM = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lM
	iR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	iS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[256])))
	iT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	cc = Fn1310(m, b+144, b+752, iR, iS, iT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[279]))) = cc
	if cc == 0 {
		goto a
	}
	aQ = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iU
	lN = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lN
	iV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	iW = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[260])))
	iX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[261])))
	cd = Fn1310(m, b+136, b+752, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[281]))) = cd
	if cd == 0 {
		goto a
	}
	aR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = iY
	lO = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lO
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[264])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[283])))
	ce = Fn1310(m, b+128, b+752, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[284]))) = ce
	if ce == 0 {
		goto a
	}
	aS = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = i2
	lP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lP
	i3 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[242])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[268])))
	cf = Fn1310(m, b+120, b+752, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[286]))) = cf
	if cf == 0 {
		goto a
	}
	aT = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = i6
	lQ = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lQ
	i7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[234])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[288])))
	cg = Fn1310(m, b+112, b+752, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[289]))) = cg
	if cg == 0 {
		goto a
	}
	Z = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jb
	lR = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lR
	jc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	jd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	je = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[292])))
	ch = Fn1310(m, b+104, b+752, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[293]))) = ch
	if ch == 0 {
		goto a
	}
	aa = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jg
	lS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lS
	jh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	ji = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[296])))
	jj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[297])))
	ci = Fn1310(m, b+96, b+752, jh, ji, jj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298]))) = ci
	if ci == 0 {
		goto a
	}
	ab = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jl
	lT = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lT
	jm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	jn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300])))
	jo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[301])))
	cj = Fn1310(m, b+88, b+752, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[302]))) = cj
	if cj == 0 {
		goto a
	}
	h = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	lU = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lU
	ck = Fn1310(m, b+80, b+752, jx, jy, jz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311]))) = ck
	if ck == 0 {
		goto a
	}
	t = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = jD
	lV = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lV
	jE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	jF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	jG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	cl = Fn1310(m, b+72, b+752, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316]))) = cl
	if cl == 0 {
		goto a
	}
	ac = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jI
	lW = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lW
	jJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	jK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[319])))
	jL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[320])))
	cm = Fn1310(m, b+64, b+752, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[321]))) = cm
	if cm == 0 {
		goto a
	}
	l = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = jR
	lX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lX
	jS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	jT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	jU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	cn = Fn1310(m, b+56, b+752, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[328]))) = cn
	if cn == 0 {
		goto a
	}
	k = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[334])))
	j4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[335])))
	lY = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lY
	co = Fn1310(m, b+48, b+752, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337]))) = co
	if co == 0 {
		goto a
	}
	ad = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = j5
	lZ = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = lZ
	l0 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l0
	j6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[339])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[340])))
	cp = Fn1310(m, b+40, b+752, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[341]))) = cp
	if cp == 0 {
		goto a
	}
	ae = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ka
	l1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l1
	kb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	kc = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	kd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[343])))
	cq = Fn1310(m, b+32, b+752, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[344]))) = cq
	if cq == 0 {
		goto a
	}
	af = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = kf
	l2 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l2
	kg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	kh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	ki = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[346])))
	cr = Fn1310(m, b+24, b+752, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[347]))) = cr
	if cr == 0 {
		goto a
	}
	ag = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = kk
	l3 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l3
	kl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	km = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[84])))
	kn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[349])))
	cs = Fn1310(m, b+16, b+752, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[350]))) = cs
	if cs == 0 {
		goto a
	}
	p = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = ks
	l4 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l4
	kt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	ku = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[352])))
	kv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[353])))
	ct = Fn1310(m, b+8, b+752, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354]))) = ct
	if ct == 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		aU = 0
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	aW = 0
	if cv == aW {
		cy = aW
		goto c
	}
	aU = aW
b:
	m.G0 = b + 800
	return aU
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = cy
	goto b
a:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		aU = aY
		goto b
	}
	aX = -1
	cx = cw + aX
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		aU = aX
		goto b
	}
	cy = aX
	goto c
}
func Fn4620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, h3, b, cL, bW, bX, cM, bY, cN, h4, cO, h5, cP, h6, cQ, h7 int32
	var cR, a2, h8, bZ, h9, b0, cS, b1, cT, ia, cU, ib, cV, a3, ic, id int32
	var ie, i, a4, c, G, cW, cX, ig, b2, ih, au, cY, cZ, ii, ij, ik int32
	var c0, b3, Q, il, c1, im, c2, in, io, n, b4, c3, c4, c5, ip, iq int32
	var q, c6, b5, c7, c8, c9, ir, is, it, iu, da, db, dc, dd, de, df int32
	var dg, iv, b6, iw, av, dh, di, ix, iy, iz, dj, b7, R, iA, dk, iB int32
	var dl, iC, iD, f, aw, dm, dn, do, dp, iE, b8, iF, ax, dq, dr, iG int32
	var iH, iI, ds, w, iJ, dt, iK, du, iL, iM, o, dv, dw, dx, iN, iO int32
	var dy, ad, dz, b9, dA, dB, dC, iP, iQ, ca, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, d, dN, iR, cb, iS, ay, dO, dP, iT, iU, iV, dQ int32
	var cc, az, iW, iX, dR, dS, dT, aA, dU, dV, iY, cd, iZ, aB, dW, dX int32
	var i0, i1, i2, dY, ce, S, i3, dZ, i4, d0, i5, i6, x, d1, d2, d3 int32
	var i7, i8, a5, cf, d4, d5, d6, d7, d8, aC, d9, ea, eb, i9, a6, ec int32
	var ed, ee, ef, eg, g, eh, ei, ja, cg, jb, aD, ej, ek, jc, jd, je int32
	var el, ch, T, jf, em, jg, en, jh, ji, r, eo, ep, eq, jj, jk, a7 int32
	var ci, er, es, et, eu, ae, aE, ev, ew, ex, h, ey, ez, eA, eB, a8 int32
	var a9, ba, bb, eC, jl, cj, jm, aF, eD, eE, jn, jo, jp, eF, ck, U int32
	var jq, eG, jr, eH, js, jt, y, eI, eJ, af, ju, jv, jw, eK, jx, eL int32
	var eM, eN, jy, cl, jz, aG, eO, eP, jA, jB, jC, eQ, cm, V, jD, eR int32
	var jE, eS, jF, jG, W, eT, eU, eV, cn, eW, eX, eY, eZ, p, ag, jH int32
	var co, X, jI, e0, cp, e1, cq, e2, jJ, bc, s, t, e3, e4, jK, cr int32
	var jL, aH, e5, e6, jM, jN, jO, e7, z, jP, e8, jQ, e9, jR, jS, u int32
	var fa, fb, jT, jU, ah, ai, fc, fd, cs, ct, fe, ff, H, Y, bd, be int32
	var fg, aI, fh, fi, fj, fk, fl, fm, fn, fo, fp, bf, fq, fr, fs, ft int32
	var fu, fv, aJ, bg, fw, fx, v, fy, bh, fz, fA, fB, bi, fC, fD, fE int32
	var fF, fG, fH, jV, bj, Z, I, jW, fI, jX, jY, jZ, j0, j1, cu, fJ int32
	var cv, fK, j2, fL, cw, fM, j3, j4, cx, fN, e, fO, j5, fP, j6, fQ int32
	var j7, j8, J, cy, fR, j9, cz, ka, aK, fS, fT, kb, kc, kd, fU, A int32
	var ke, fV, kf, fW, kg, kh, aa, fX, fY, fZ, f0, f1, f2, f3, f4, ki int32
	var f5, f6, f7, kj, f8, kk, f9, kl, km, B, bk, bl, kn, ko, K, kp int32
	var ga, kq, gb, kr, ks, ab, gc, gd, ge, gf, gg, gh, gi, gj, kt, ku int32
	var kv, bm, bn, bo, gk, gl, gm, bp, gn, gp, gq, gr, gs, bq, gt, gu int32
	var gv, br, gw, gx, gy, gz, gA, gB, gC, C, D, E, gD, gE, kw, cA int32
	var kx, aL, gF, gG, ky, kz, kA, gH, cB, L, kB, kC, bs, bt, gI, gJ int32
	var gK, gL, aM, aj, gM, gN, kD, ac, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, cC, gX, gY, cD, gZ, kE, cE, kF, aN, g0, g1, kG, kH, kI, g2 int32
	var F, kJ, kK, bu, cF, g3, g4, g5, g6, g7, g8, ak, g9, kL, aO, ha int32
	var kM, bv, hb, hc, cG, hd, he, hf, hg, bw, hh, hi, hj, hk, al, am int32
	var an, hl, hm, hn, ao, ap, aq, ar, bx, as, ho, hp, kN, kO, kP, kQ int32
	var kR, kS, at, aP, hq, by, bz, bA, bB, bC, bD, aQ, aR, hr, cH, cI int32
	var hs, bE, bF, j, k, l, ht, bG, bH, bI, bJ, bK, cJ, aS, N, O int32
	var P, aT, aU, aV, aW, bL, hu, hv, bM, hw, hx, bN, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, bO, aX, aY, aZ, a0, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bP, hP, hQ, bQ, hR, hS, bR, hT, hU, hV, bS, kT, kU, kV int32
	var bT, hW, hX, bU, hY, hZ, bV, h0, h1, h2, a1 int32
	var kW, kX int64
	_, _ = ie, kV
	cK = 0
	h3 = m.G0
	b = h3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cL = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kX
	if l3 == cK {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW < 0 {
		goto o
	}
	if bW == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 94939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 21592
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a3+102398, b)
	a = m.M
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == 0 {
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hY {
		goto p
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hZ
	if hZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h0 {
		goto q
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h1
	if h1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
q:
	h2 = m.G1
	Fn4423(m, h2+94932, 493, h2+2220)
	a = m.M
	a1 = 0
i:
	m.G0 = b + 144
	return a1
o:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == 0 {
		goto h
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto h
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hX
	if hX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS + 94939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS + 21592
	kT = m.G15
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, bS+102398, b+32)
	a = m.M
	goto o
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bg:
	cX = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[357])))
	b2 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[358])))
	ih = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b2, ih)
	a = m.M
	if au == 0 {
		goto bh
	}
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cY + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	Q = au
bj:
	il = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[359])))
	im = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if c2 == 0 {
		goto bk
	}
	in = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, Q, c1)
	a = m.M
	n = in
bl:
	b4 = 504
	if n == 0 {
		bE = c
		bF = b4
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c5 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	q = m.Env.PyObject_VectorcallMethod(m, iq, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
r:
	if q == 0 {
		bE = c
		bF = b4
		goto k
	}
	ir = m.G23
	if q == ir {
		goto ae
	}
	is = m.G24
	if q == is {
		goto ae
	}
	it = m.G5
	if q != it {
		goto bo
	}
ae:
	iu = m.G23
	dc = base.B2i32(q == iu)
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	if dc == df {
		d = c
		goto ag
	}
	dg = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[357])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[358])))
	iw = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b6, iw)
	a = m.M
	if av == 0 {
		goto bq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dh + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	R = av
bs:
	iA = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[359])))
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dl == 0 {
		goto bt
	}
	iC = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, R, dk)
	a = m.M
	f = iC
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	aw = 505
	if f == 0 {
		bE = c
		bF = aw
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
bv:
	dp = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[357])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[358])))
	iF = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b8, iF)
	a = m.M
	if ax == 0 {
		goto bw
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		w = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq + 1
	w = ax
ai:
	iJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[359])))
	iK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if du == 0 {
		goto bx
	}
	iL = m.T0[du].(func(*base.Module, int32, int32) int32)(m, w, dt)
	a = m.M
	o = iL
by:
	if o != 0 {
		goto bz
	}
	bG = c
	bH = f
	bI = w
	bJ = 0
	bK = aw
s:
	cJ = 0
	aS = bG
	N = bH
	O = bI
	P = bJ
	aT = cJ
	aU = cJ
	aV = bK
	aW = cJ
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bL == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == 0 {
		goto u
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hw {
		goto u
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx
	if hx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN == 0 {
		goto v
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hy {
		goto v
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hz
	if hz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	hA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hA {
		goto w
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hB
	if hB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	hC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hC {
		goto x
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hD
	if hD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if P == 0 {
		goto y
	}
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto y
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hF
	if hF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	hG = m.G1
	Fn4423(m, hG+94932, aV, hG+2220)
	a = m.M
	bO = aS
	aX = 0
	aY = aT
	aZ = aU
	a0 = aW
bA:
	if aZ == 0 {
		goto z
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hH {
		goto z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hI
	if hI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hJ {
		goto A
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hK
	if hK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if a0 == 0 {
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hL {
		goto B
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hM
	if hM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	hN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hN {
		goto aj
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hO
	if hO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hP {
		goto C
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hQ
	if hQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bQ == 0 {
		goto D
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hR {
		goto D
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hS
	if hS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
D:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR == 0 {
		a1 = aX
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hT {
		a1 = aX
		goto i
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hU
	if hU != 0 {
		a1 = aX
		goto i
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a1 = aX
	goto i
Z:
	if l2 != 2 {
		goto bf
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cT + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	ia = m.G23
	cU = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < cU {
		goto bD
	}
	ib = m.G23
	*(*int32)(unsafe.Add(a, uint32(ib))) = cU + 1
bD:
	cV = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	i = cV
	goto j
aa:
	h4 = m.G1
	cO = 0
	h5 = Fn4566(m, l3, l1+l2<<2, b+80, b+64, l2, bW, h4+94939, cO)
	a = m.M
	if h5 < cO {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP != 0 {
		a2 = cP
		goto bE
	}
	h6 = m.G23
	cQ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < cQ {
		goto bF
	}
	h7 = m.G23
	*(*int32)(unsafe.Add(a, uint32(h7))) = cQ + 1
bF:
	cR = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	a2 = cR
bE:
	if 1 < uint32(l2) {
		i = a2
		goto j
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if h8 == 0 {
		hV = l2
		goto ac
	}
	bZ = l2 + 1
	if bZ == 2 {
		i = a2
		goto j
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b+64+bZ<<2)))
	if h9 == 0 {
		hV = bZ
		goto ac
	}
	i = a2
	goto j
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cN + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	goto aa
be:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cM + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	goto ab
a:
	ht = 0
	bG = j
	bH = ht
	bI = ht
	bJ = k
	bK = l
	goto s
bh:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto ak
	}
	ii = m.G17
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cZ, ij)
	a = m.M
	if ik != 0 {
		goto bI
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	j = c
	k = c0
	l = 504
	goto a
ak:
	b3 = Fn4447(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	if b3 != 0 {
		Q = b3
		goto bj
	}
	j = c
	k = 0
	l = 504
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bk:
	io = m.Env.PyObject_GetAttr(m, Q, c1)
	a = m.M
	n = io
	goto bl
k:
	j = bE
	k = 0
	l = bF
	goto a
bn:
	b5 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c8 = b5
bK:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto r
bJ:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7
	goto bK
bo:
	da = 0
	db = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if db < da {
		j = c
		k = da
		l = b4
		goto a
	}
	dc = db
	goto bp
al:
	hs = 0
	bG = c
	bH = f
	bI = hs
	bJ = hs
	bK = aw
	goto s
ag:
	dN = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[357])))
	cb = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[361])))
	iS = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cb, iS)
	a = m.M
	if ay == 0 {
		goto bL
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dO {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	az = ay
bN:
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[362])))
	dR = m.Env.PyObject_HasAttrWithError(m, az, iX)
	a = m.M
	if dR == -1 {
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if dR == aA {
		C = aA
		D = aA
		E = aA
		goto e
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dU
	dV = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[357])))
	cd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[358])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cd, iZ)
	a = m.M
	if aB == dU {
		goto bO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	S = aB
bQ:
	i3 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[363])))
	i4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if d0 == 0 {
		goto bR
	}
	i5 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, S, dZ)
	a = m.M
	x = i5
bS:
	d1 = 508
	if x == 0 {
		bE = d
		bF = d1
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G28
	if i7 == i8 {
		goto bT
	}
	d8 = 0
	aC = x
	d9 = b + 84
	ea = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	eb = 0
	i9 = Fn4448(m, aC, d9, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i9
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a6 == eb {
		goto E
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ed
	if ed != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto ap
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		j = d
		k = ee
		l = d1
		goto a
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[357])))
	cg = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[358])))
	jb = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cg, jb)
	a = m.M
	if aD == eh {
		goto bV
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	T = aD
bX:
	jf = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[363])))
	jg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if en == 0 {
		goto bY
	}
	jh = m.T0[en].(func(*base.Module, int32, int32) int32)(m, T, em)
	a = m.M
	r = jh
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	eo = 509
	if r != 0 {
		goto b0
	}
	a9 = 0
	ba = eo
F:
	bb = 0
	aS = d
	N = bb
	O = bb
	P = a9
	aT = bb
	aU = g
	aV = ba
	aW = bb
	goto l
bq:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto aq
	}
	ix = m.G17
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, di, iy)
	a = m.M
	if iz != 0 {
		goto b1
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	j = c
	k = dj
	l = 505
	goto a
aq:
	b7 = Fn4447(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b7
	if b7 != 0 {
		R = b7
		goto bs
	}
	j = c
	k = 0
	l = 505
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	iD = m.Env.PyObject_GetAttr(m, R, dk)
	a = m.M
	f = iD
	goto bu
bw:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto b2
	}
	iG = m.G17
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, dr, iH)
	a = m.M
	if iI == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	ds = Fn4447(m, b8)
	a = m.M
	if ds == 0 {
		goto al
	}
	w = ds
	goto ai
bx:
	iM = m.Env.PyObject_GetAttr(m, w, dt)
	a = m.M
	o = iM
	goto by
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dx + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	dy = 0
	ad = m.Env.PyObject_VectorcallMethod(m, iO, b+80, int32(-2147483646), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto G
	}
	b9 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		dB = b9
		goto b4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA
b4:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if ad == 0 {
		bG = c
		bH = f
		bI = 0
		bJ = dy
		bK = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ca = m.Env.PyObject_VectorcallMethod(m, iQ, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	if ca == dK {
		j = c
		k = dH
		l = aw
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto av
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	d = ca
	goto ag
H:
	cI = 0
	aS = d
	N = cI
	O = cI
	P = cH
	aT = h
	aU = g
	aV = 510
	aW = cI
	goto l
f:
	hr = 0
	aS = d
	N = hr
	O = hr
	P = aQ
	aT = h
	aU = g
	aV = aR
	aW = y
	goto l
m:
	aS = d
	N = 0
	O = by
	P = bz
	aT = bA
	aU = bB
	aV = bC
	aW = bD
	goto l
g:
	Fn4425(m, ag, s, bc, t)
	a = m.M
	hq = 0
	by = hq
	bz = hq
	bA = h
	bB = g
	bC = aP
	bD = p
	goto m
c:
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	Fn4405(m, ao)
	a = m.M
	Fn4405(m, aq)
	a = m.M
	Fn4405(m, ar)
	a = m.M
	Fn4572(m, bx, b+116, b+112, b+108)
	a = m.M
	Fn4424(m, bx, b+128, b+124, b+120)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto aw
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hp
	if hp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4425(m, bx, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4468(m, bx, kQ, kR, kS)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	aP = ap
	goto g
ax:
	ao = J
	ap = cy
	aq = 0
	ar = hn
	goto c
ay:
	hn = 0
	goto ax
az:
	by = 0
	bz = hm
	bA = C
	bB = D
	bC = 529
	bD = E
	goto m
I:
	hm = 0
	goto az
aA:
	hl = 0
	by = hl
	bz = hl
	bA = C
	bB = D
	bC = 530
	bD = E
	goto m
d:
	bO = d
	aX = d
	aY = al
	aZ = am
	a0 = an
	goto bA
e:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	gE = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[357])))
	cA = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[366])))
	kx = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cA, kx)
	a = m.M
	if aL == gD {
		goto b5
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gF + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	L = aL
b7:
	kB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kC = m.G28
	if kB == kC {
		goto b8
	}
	aM = L
	aj = 0
	gM = b + 80 | 4
	gN = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	kD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[367])))
	if ac == 0 {
		goto I
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gO + 1
ca:
	gP = m.Env.PyObject_Vectorcall(m, aM, gM, gN, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gP
	if aj == 0 {
		goto J
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto J
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gS {
		goto aB
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gT
	if gT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	gU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gU {
		goto aC
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gV
	if gV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gW
	if gP == gW {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gX {
		goto aD
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gY
	if gY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aD:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	gZ = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[357])))
	cE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[368])))
	kF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kE, cE, kF)
	a = m.M
	if aN == cD {
		goto cb
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g0 {
		F = aN
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g0 + 1
	F = aN
aE:
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kK = m.G28
	if kJ == kK {
		goto cc
	}
	g7 = 0
	g8 = b + 80 | 4
	ak = F
	g9 = -2147483646
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	kL = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	if aO == 0 {
		hh = ak
		goto ce
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ha {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ha + 1
cf:
	kM = m.Env.PyObject_Vectorcall(m, ak, g8, g9, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kM
	bv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bv == 0 {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hb {
		goto K
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hc
	if hc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hd {
		goto aF
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = he
	if he != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bw != 0 {
		goto cg
	}
	hh = 0
ce:
	by = 0
	bz = hh
	bA = C
	bB = D
	bC = 530
	bD = E
	goto m
bO:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aH
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, dX, i1)
	a = m.M
	if i2 != 0 {
		goto ch
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dY
	j = d
	k = dY
	l = 508
	goto a
am:
	j = d
	k = 0
	l = 507
	goto a
bL:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aI
	}
	iT = m.G17
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dP, iU)
	a = m.M
	if iV != 0 {
		goto ci
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dQ
	j = d
	k = dQ
	l = 507
	goto a
aI:
	cc = Fn4447(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	if cc == 0 {
		goto am
	}
	az = cc
	goto bN
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
aH:
	ce = Fn4447(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	if ce != 0 {
		S = ce
		goto bQ
	}
	j = d
	k = 0
	l = 508
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
bR:
	i6 = m.Env.PyObject_GetAttr(m, S, dZ)
	a = m.M
	x = i6
	goto bS
bT:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d4 + 1
cj:
	d5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d5 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d5 + 1
ck:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	d8 = a5
	aC = cf
	d9 = b + 80
	ea = 2
	goto bU
cl:
	eC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[357])))
	cj = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[361])))
	jm = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cj, jm)
	a = m.M
	if aF == 0 {
		goto cm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	U = aF
co:
	jq = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[369])))
	jr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if eH == 0 {
		goto cp
	}
	js = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, U, eG)
	a = m.M
	y = js
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	if y == 0 {
		cH = a8
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto aK
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	ju = m.G5
	jv = m.G24
	jw = m.G23
	eK = base.B2i32(i == jw) | (base.B2i32(i == jv) | base.B2i32(i == ju))
	if eK != 1 {
		goto cr
	}
	jx = m.G23
	eM = base.B2i32(i == jx)
cs:
	if eM == 0 {
		goto ct
	}
	p = y
cu:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	co = jH
cv:
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	if X == 0 {
		goto cw
	}
	jI = m.G5
	if X != jI {
		goto cx
	}
cw:
	e0 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if e0 != 0 {
		co = e0
		goto cv
	}
	cp = 0
	bc = cp
	s = cp
	t = cp
cy:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e3
	e4 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[357])))
	cr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[361])))
	jL = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jK, cr, jL)
	a = m.M
	if aH == e3 {
		goto cz
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		z = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5 + 1
	z = aH
aL:
	jP = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[362])))
	jQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if e9 == 0 {
		goto cA
	}
	jR = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, z, e8)
	a = m.M
	u = jR
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		v = z
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jU = m.G28
	if jT == jU {
		goto cC
	}
	H = 0
	Y = u
	bd = b + 80 | 4
	be = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	fg = 0
	aI = Fn4448(m, Y, bd, be, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if H == fg {
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto M
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fj {
		goto aN
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fk
	if fk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aN:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl
	if aI == fl {
		goto cD
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fm {
		goto aO
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fn
	if fn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cE:
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bc
	if bf == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if s == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fs {
		goto O
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ft
	if ft != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if t == 0 {
		al = h
		am = g
		an = p
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fu {
		al = h
		am = g
		an = p
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fv
	if fv != 0 {
		al = h
		am = g
		an = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	al = h
	am = g
	an = p
	goto d
bV:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aP
	}
	jc = m.G17
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, ek, jd)
	a = m.M
	if je != 0 {
		goto cF
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	a9 = el
	ba = 509
	goto F
aP:
	ch = Fn4447(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	if ch != 0 {
		T = ch
		goto bX
	}
	a9 = 0
	ba = 509
	goto F
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bY:
	ji = m.Env.PyObject_GetAttr(m, T, em)
	a = m.M
	r = ji
	goto bZ
b0:
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto aQ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jk = m.G28
	if jj == jk {
		goto cG
	}
	ae = 0
	aE = r
	ev = b + 84
	ew = -2147483647
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	ex = 0
	h = Fn4448(m, aE, ev, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if ae == ex {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	eA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aR:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	if h != 0 {
		goto cl
	}
	a9 = a8
	ba = eo
	goto F
cG:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = er + 1
cI:
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	et = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	ae = ci
	aE = a7
	ev = b + 80
	ew = 2
	goto cH
cm:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aT
	}
	jn = m.G17
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eE, jo)
	a = m.M
	if jp != 0 {
		goto cK
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eF
	cH = eF
	goto H
aT:
	ck = Fn4447(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck == 0 {
		cH = a8
		goto H
	}
	U = ck
	goto co
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cp:
	jt = m.Env.PyObject_GetAttr(m, U, eG)
	a = m.M
	y = jt
	goto cq
cr:
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eL {
		eM = eL
		goto cs
	}
	aQ = af
	aR = 511
	goto f
ct:
	eN = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[357])))
	cl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[361])))
	jz = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jy, cl, jz)
	a = m.M
	if aG == 0 {
		goto cL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	V = aG
cN:
	jD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[370])))
	jE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eS == 0 {
		goto cO
	}
	jF = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, V, eR)
	a = m.M
	W = jF
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	eT = 512
	if W == 0 {
		aQ = af
		aR = eT
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eU {
		goto aU
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eV
	if eV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	cn = Fn4441(m, y, W, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	if cn == 0 {
		aQ = af
		aR = eT
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto aV
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eY {
		goto aW
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eZ
	if eZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	p = cn
	goto cu
cL:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto aX
	}
	jA = m.G17
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, eP, jB)
	a = m.M
	if jC != 0 {
		goto cQ
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	aQ = eQ
	aR = 512
	goto f
aX:
	cm = Fn4447(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	if cm != 0 {
		V = cm
		goto cN
	}
	aQ = af
	aR = 512
	goto f
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cO:
	jG = m.Env.PyObject_GetAttr(m, V, eR)
	a = m.M
	W = jG
	goto cP
cx:
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e1 + 1
cR:
	cq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e2 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e2 + 1
cS:
	jJ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	bc = X
	s = cq
	t = jJ
	goto cy
b:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == fy {
		goto Q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto Q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
Q:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fB
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi == fB {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fE
	if v == fE {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fF {
		goto S
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	if fG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	jV = m.G55
	bj = 514
	if fH == 0 {
		aP = bj
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	I = *(*int32)(unsafe.Add(a, uint32(jV)))
	if Z == I {
		goto T
	}
	jW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jW)+84))
	if fI&67108864 == 0 {
		goto cT
	}
	jX = Fn4445(m, Z, I)
	a = m.M
	cx = jX
aY:
	if cx == 0 {
		aP = bj
		goto g
	}
T:
	fN = m.G1
	Fn4423(m, fN+94932, 514, fN+2220)
	a = m.M
	Fn4424(m, ag, b+136, b+132, b+140)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fO + 1
cU:
	j5 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[371])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if fQ == 0 {
		goto cV
	}
	j7 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, e, fP)
	a = m.M
	J = j7
cW:
	cy = 517
	if J != 0 {
		goto cX
	}
	bn = cy
	bo = 0
U:
	gk = 0
	ao = gk
	ap = bn
	aq = gk
	ar = bo
	goto c
cz:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aZ
	}
	jM = m.G17
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_GivenExceptionMatches(m, e6, jN)
	a = m.M
	if jO != 0 {
		goto cY
	}
	v = 0
	goto b
aZ:
	e7 = Fn4447(m, cr)
	a = m.M
	if e7 != 0 {
		z = e7
		goto aL
	}
	v = 0
	goto b
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cA:
	jS = m.Env.PyObject_GetAttr(m, z, e8)
	a = m.M
	u = jS
	goto cB
cC:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fc + 1
cZ:
	fd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	cs = 4
	ct = b + 80
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		H = ah
		Y = ai
		bd = ct
		be = cs
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		H = ah
		Y = ai
		bd = ct
		be = cs
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	H = ah
	Y = ai
	bd = ct
	be = cs
	goto L
cD:
	aJ = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == aJ {
		v = aJ
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fw {
		v = aJ
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fx
	if fx != 0 {
		v = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	v = aJ
	goto b
cT:
	jY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+84))
	if -1 < jZ {
		goto n
	}
	if -1 < fI {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if j0&1073741824 == 0 {
		goto n
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if j1&64 == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if cu == 0 {
		goto c1
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if fJ < 1 {
		aP = bj
		goto g
	}
	cv = cu + 16
	fK = fJ
c2:
	j2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if j2 == I {
		goto T
	}
	fL = fK + -1
	if fL == 0 {
		aP = bj
		goto g
	}
	cv = cv + 4
	fK = fL
	goto c2
n:
	j4 = m.Env.PyErr_GivenExceptionMatches(m, Z, I)
	a = m.M
	cx = j4
	goto aY
c1:
	cw = Z
c3:
	if cw == 0 {
		goto c4
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if fM != I {
		cw = fM
		goto c3
	}
	goto T
c4:
	j3 = m.G20
	cx = base.B2i32(I == j3)
	goto aY
cV:
	j8 = m.Env.PyObject_GetAttr(m, e, fP)
	a = m.M
	J = j8
	goto cW
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bp == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gn {
		goto V
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gp
	if gp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gs
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq == gs {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
W:
	gv = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	br = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bc
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gw
	if br == gw {
		goto X
	}
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto Y
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		C = h
		D = g
		E = p
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gB {
		C = h
		D = g
		E = p
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	if gC != 0 {
		C = h
		D = g
		E = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = h
	D = g
	E = p
	goto e
cX:
	fR = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[357])))
	cz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[361])))
	ka = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, j9, cz, ka)
	a = m.M
	if aK == 0 {
		goto c5
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fS {
		A = aK
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS + 1
	A = aK
a3:
	ke = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[372])))
	kf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fW == 0 {
		goto c6
	}
	kg = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, A, fV)
	a = m.M
	aa = kg
c7:
	if aa == 0 {
		hn = A
		goto ax
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a4:
	fZ = 0
	f0 = Fn4567(m, J, aa)
	a = m.M
	if f0 < fZ {
		ao = J
		ap = cy
		aq = aa
		ar = fZ
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto a6
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	if f0 == 0 {
		goto c8
	}
	if eK == 0 {
		goto c9
	}
	ki = m.G23
	f7 = base.B2i32(i == ki)
da:
	if f7 == 0 {
		goto a0
	}
c8:
	kj = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[371])))
	kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if f9 == 0 {
		goto db
	}
	kl = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, e, f8)
	a = m.M
	B = kl
dc:
	bk = 0
	bl = 522
	if B == bk {
		bn = bl
		bo = bk
		goto U
	}
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[361])))
	K = Fn4427(m, ko)
	a = m.M
	if K != 0 {
		goto dd
	}
	ao = 0
	ap = bl
	aq = B
	ar = bk
	goto c
c5:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto de
	}
	kb = m.G17
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, fT, kc)
	a = m.M
	if kd == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fU = Fn4447(m, cz)
	a = m.M
	if fU == 0 {
		goto ay
	}
	A = fU
	goto a3
c6:
	kh = m.Env.PyObject_GetAttr(m, A, fV)
	a = m.M
	aa = kh
	goto c7
c9:
	f5 = 0
	f6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f5 <= f6 {
		f7 = f6
		goto da
	}
	bn = 518
	bo = f5
	goto U
db:
	km = m.Env.PyObject_GetAttr(m, e, f8)
	a = m.M
	B = km
	goto dc
dd:
	kp = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[373])))
	kq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if gb == 0 {
		goto df
	}
	kr = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, K, ga)
	a = m.M
	ab = kr
dg:
	if ab == 0 {
		ao = K
		ap = bl
		aq = B
		ar = bk
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto a7
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	ge = 0
	gf = Fn4567(m, B, ab)
	a = m.M
	if ge <= gf {
		goto dh
	}
	ao = ge
	ap = bl
	aq = B
	ar = ab
	goto c
df:
	ks = m.Env.PyObject_GetAttr(m, K, ga)
	a = m.M
	ab = ks
	goto dg
dh:
	gg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gg {
		goto a8
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gh
	if gh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a8:
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gi {
		goto a9
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gj
	if gj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a9:
	if gf != 0 {
		goto a0
	}
	kt = m.Env.PyThreadState_Get(m)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4468(m, kt, ku, e, kv)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	bn = 527
	bo = bm
	goto U
b5:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto ba
	}
	ky = m.G17
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gG, kz)
	a = m.M
	if kA != 0 {
		goto di
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	hm = gH
	goto az
ba:
	cB = Fn4447(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	if cB == 0 {
		goto I
	}
	L = cB
	goto b7
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
b8:
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gI {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI + 1
dj:
	gJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gJ + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto bb
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	if gL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	aM = bt
	aj = bs
	gM = b + 80
	gN = 3
	goto b9
cb:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dl
	}
	kG = m.G17
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, g1, kH)
	a = m.M
	if kI == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	g2 = Fn4447(m, cE)
	a = m.M
	if g2 == 0 {
		goto aA
	}
	F = g2
	goto aE
cc:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = g3 + 1
dm:
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < g4 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = g4 + 1
dn:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g5 {
		goto bc
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g6
	if g6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g7 = bu
	g8 = b + 80
	ak = cF
	g9 = 3
	goto cd
cg:
	hi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hi {
		goto bd
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hj
	if hj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		al = C
		am = D
		an = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hk + 1
	al = C
	am = D
	an = E
	goto d
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, i1, b, dB, bc, dC, cE, dD, cF, dE, cG, dF, i2, dG, i3, cH int32
	var dH, cI, dI, cJ, dJ, bd, i4, i5, i6, i7, dK, i8, dL, dM, cK, cL int32
	var i9, cM, cN, ad, ae, ja, jb, jc, jd, dN, g, cO, k, l, dO, je int32
	var jf, dP, jg, cP, jh, aC, dQ, dR, ji, jj, jk, dS, u, jl, dT, jm int32
	var dU, jn, jo, n, aD, dV, dW, jp, jq, be, cQ, dX, dY, dZ, d0, aE int32
	var af, d1, d2, d3, jr, d4, d5, d6, d7, cR, bf, d8, d9, h, ea, js int32
	var cS, jt, aF, eb, ec, ju, jv, jw, ag, cT, F, jx, ed, jy, ee, jz int32
	var jA, bg, ef, eg, eh, G, ei, ej, jB, ek, jC, jD, d, el, jE, cU int32
	var jF, em, en, eo, jG, cV, jH, aG, ep, eq, jI, jJ, jK, er, v, jL int32
	var jM, bh, cW, es, et, eu, ev, aH, ew, ex, ey, ez, bi, bj, eA, eB int32
	var eC, eD, jN, ah, ai, bk, eE, eF, eG, w, bl, jO, eH, eI, jP, eJ int32
	var eK, eL, eM, cX, eN, aI, eO, cY, eP, eQ, eR, eS, cZ, x, y, eT int32
	var c0, c1, c2, z, o, p, q, jQ, eU, jR, jS, jT, c, aJ, A, eV int32
	var jU, jV, eW, eX, bm, eY, jW, c3, c4, eZ, jX, c5, c6, e0, jY, e1 int32
	var c7, e2, e3, aK, jZ, j0, j1, j2, c8, e4, e5, j3, j4, j5, aL, e6 int32
	var c9, e7, bn, e8, da, e9, db, dc, fa, fb, e, fc, fd, fe, j6, j7 int32
	var aM, aN, j8, ff, fg, j9, aj, ka, fh, kb, kc, fi, fj, K, L, fk int32
	var fl, fm, bo, fn, fo, fp, fq, dd, fr, fs, ft, fu, kd, de, ke, aO int32
	var fv, fw, kf, kg, kh, fx, df, N, ki, fy, kj, fz, kk, kl, O, fA int32
	var fB, fC, fD, aP, km, dg, P, kn, fE, dh, fF, di, fG, ko, Q, i int32
	var f, fH, fI, kp, dj, kq, aQ, fJ, fK, kr, ks, kt, fL, B, ku, fM int32
	var kv, fN, kw, kx, r, fO, fP, ky, kz, bp, bq, fQ, fR, fS, fT, ak int32
	var fU, fV, fW, fX, aR, fY, fZ, dk, f0, f1, dl, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, al, br, gb, gc, gd, ge, gf, bs, gg, gh, gi, bt int32
	var gj, gk, gl, bu, gm, gn, gp, gq, kA, bv, R, H, kB, gr, kC, kD int32
	var kE, kF, kG, dm, gs, dn, gt, kH, gu, do, gv, kI, kJ, dp, gw, j int32
	var gx, gy, gz, kK, dq, kL, aS, gA, gB, kM, kN, kO, gC, C, kP, gD int32
	var kQ, gE, kR, kS, am, gF, gG, kT, kU, an, aT, gH, gI, dr, ds, gJ int32
	var gK, I, S, bw, bx, gL, by, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, bz, gX, gY, gZ, g0, g1, bA, g2, g3, g4, bB, g5, g6, g7 int32
	var g8, g9, ha, hb, ao, ap, aU, bC, hc, hd, he, hf, hg, hh, D, dt int32
	var kV, hi, hj, du, hk, aV, hl, dv, hm, aW, aX, hn, ho, hp, hq, bD int32
	var hr, hs, ht, hu, hv, hw, aq, bE, bF, kW, kX, bG, hx, hy, hz, hA int32
	var hB, hC, dw, J, hD, bH, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, bI, hQ, hR, hS, hT, hU, hV, ar, bJ, bK, kY, kZ, bL, hW int32
	var hX, hY, hZ, h0, h1, bM, as, at, aY, bN, bO, h2, h3, dx, k0, k1 int32
	var k2, k3, k4, bP, au, av, aw, ax, ay, az, aA, h4, bQ, h5, h6, h7 int32
	var h8, h9, ia, bR, ib, ic, id, bS, ie, ig, ih, bT, ii, ij, dy, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, ik, il, im, in, io, ip, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, iq, ir, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, cd, ce, cf, cg, ch, ci, cj, ck, cl, is, it, a8, iu int32
	var cm, T, s, U, V, W, E, aB, X, cn, iv, iw, co, ix, iy, cp int32
	var iz, iA, iB, iC, iD, dz, cq, cr, cs, ct, cu, cv, cw, iE, iF, Y int32
	var t, Z, aa, ab, ac, iG, iH, iI, iJ, iK, iL, iM, iN, cx, iO, iP int32
	var cy, iQ, iR, cz, iS, iT, a9, cA, k5, k6, k7, cB, iU, iV, cC, iW int32
	var iX, cD, iY, iZ, i0, ba, bb int32
	var k8, k9 int64
	_, _, _, _, _, _, _ = i6, j2, j5, kX, kZ, k4, k7
	dA = 0
	i1 = m.G0
	b = i1 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	dB = m.G1
	k8 = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k9
	if l3 == dA {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto f
	}
	if bc == 0 {
		goto ay
	}
	dC = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd + 65331
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd + 21592
	i4 = m.G15
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, bd+102398, b+48)
	a = m.M
g:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cC == 0 {
		goto n
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iW {
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iX
	if iX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
n:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD == 0 {
		goto o
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iY {
		goto o
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iZ
	if iZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
o:
	i0 = m.G1
	Fn4423(m, i0+65324, 714, i0+2220)
	a = m.M
	ba = 0
	bb = b
h:
	m.G0 = bb + 192
	return ba
f:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cB == 0 {
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iU {
		goto g
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iV
	if iV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA + 65331
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA + 21592
	k5 = m.G15
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, cA+102398, b+80)
	a = m.M
	goto f
br:
	a9 = ae + 2
	goto d
bs:
	a9 = ae + 3
	goto d
bt:
	a9 = l2 + cL
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	dO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dO + 1
bu:
	je = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je)+87)))
	if jf&8 != 0 {
		goto bv
	}
	h = k
p:
	ea = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[357])))
	cS = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[358])))
	jt = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, js, cS, jt)
	a = m.M
	if aF == 0 {
		goto bw
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eb + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	F = aF
by:
	jx = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[376])))
	jy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if ee == 0 {
		goto bz
	}
	jz = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, F, ed)
	a = m.M
	bg = jz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bg
	if bg != 0 {
		goto bB
	}
	ef = 0
	im = F
	in = ef
	io = ef
	ip = 718
bC:
	b2 = 0
	b3 = im
	b4 = in
	b5 = b
	b6 = h
	b7 = b2
	b8 = io
	b9 = b2
	ca = b2
	cb = ip
	cc = b2
bD:
	iq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iq {
		aZ = b4
		a0 = b5
		a1 = b6
		a2 = b7
		a3 = b8
		a4 = b9
		a5 = ca
		a6 = cb
		a7 = cc
		goto q
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ir
	if ir != 0 {
		aZ = b4
		a0 = b5
		a1 = b6
		a2 = b7
		a3 = b8
		a4 = b9
		a5 = ca
		a6 = cb
		a7 = cc
		goto q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	aZ = b4
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	a5 = ca
	a6 = cb
	a7 = cc
q:
	if a4 == 0 {
		T = aZ
		s = a0
		U = a1
		V = a2
		W = a3
		E = a5
		aB = a6
		X = a7
		goto e
	}
	cd = aZ
	ce = a0
	cf = a1
	cg = a2
	ch = a3
	ci = a4
	cj = a5
	ck = a6
	cl = a7
bE:
	is = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < is {
		T = cd
		s = ce
		U = cf
		V = cg
		W = ch
		E = cj
		aB = ck
		X = cl
		goto e
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = it
	if it != 0 {
		T = cd
		s = ce
		U = cf
		V = cg
		W = ch
		E = cj
		aB = ck
		X = cl
		goto e
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	T = cd
	s = ce
	U = cf
	V = cg
	W = ch
	E = cj
	aB = ck
	X = cl
e:
	cn = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if cn == 0 {
		goto r
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iv {
		goto r
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iw
	if iw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
r:
	co = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if co == 0 {
		goto s
	}
	ix = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ix {
		goto s
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iy
	if iy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+176))
	if cp == 0 {
		goto t
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iz {
		goto t
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iA
	if iA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
t:
	if E == 0 {
		goto u
	}
	iB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iB {
		goto u
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iC
	if iC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	iD = m.G1
	Fn4423(m, iD+65324, aB, iD+2220)
	a = m.M
	dz = 0
	if T == dz {
		Y = dz
		t = s
		Z = U
		aa = V
		ab = W
		ac = X
		goto v
	}
	cq = dz
	cr = T
	cs = s
	ct = U
	cu = V
	cv = W
	cw = X
bF:
	iE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iE {
		Y = cq
		t = cs
		Z = ct
		aa = cu
		ab = cv
		ac = cw
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iF
	if iF != 0 {
		Y = cq
		t = cs
		Z = ct
		aa = cu
		ab = cv
		ac = cw
		goto v
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	Y = cq
	t = cs
	Z = ct
	aa = cu
	ab = cv
	ac = cw
v:
	if ab == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	if aa == 0 {
		goto x
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iI {
		goto x
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iJ
	if iJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iK {
		goto y
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iL
	if iL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if Z == 0 {
		goto z
	}
	iM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iM {
		goto z
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iN
	if iN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if cx == 0 {
		goto A
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iO {
		goto A
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iP
	if iP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	cy = *(*int32)(unsafe.Add(a, uint32(t)+116))
	if cy == 0 {
		goto B
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iQ {
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iR
	if iR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if cz == 0 {
		ba = Y
		bb = t
		goto h
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iS {
		ba = Y
		bb = t
		goto h
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iT
	if iT != 0 {
		ba = Y
		bb = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	ba = Y
	bb = t
	goto h
aB:
	dL = 3
	dM = l2 & dL
	if dM == dL {
		cN = l2
		goto bG
	}
	cK = b + 112 + l2<<2
	cL = 0
bH:
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if i9 == 0 {
		goto bt
	}
	cM = cL + 1
	if dM^cM != 3 {
		cK = cK + 4
		cL = cM
		goto bH
	}
	cN = l2 + cM
bG:
	if uint32(l2) < 3 {
		goto i
	}
	ad = b + 112 + cN<<2
	ae = cN
bI:
	ja = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ja == 0 {
		a9 = ae
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if jb != 0 {
		goto bJ
	}
	a9 = ae + 1
	goto d
bo:
	i7 = m.G1
	dK = 0
	i8 = Fn4566(m, l3, dC, b+128, b+112, l2, bc, i7+65331, dK)
	a = m.M
	if i8 < dK {
		goto f
	}
	goto aB
ay:
	if l2 != 3 {
		goto bq
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dH {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dH + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dI + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dJ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	goto i
az:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dF + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	i2 = m.G1
	dG = 0
	i3 = Fn4566(m, l3, dC, b+128, b+112, l2, bc, i2+65331, dG)
	a = m.M
	if i3 < dG {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto aB
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dE + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	goto az
bp:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dD {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dD + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	goto aA
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if jc == 0 {
		goto br
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if jd == 0 {
		goto bs
	}
	dN = ae + 4
	if dN != 3 {
		ad = ad + 16
		ae = dN
		goto bI
	}
	goto i
aC:
	cm = 0
	T = cm
	s = b
	U = k
	V = cm
	W = cm
	E = iu
	aB = 717
	X = cm
	goto e
aD:
	iu = 0
	goto aC
aE:
	a8 = 0
	T = a8
	s = b
	U = h
	V = a8
	W = a8
	E = a8
	aB = 718
	X = a8
	goto e
bv:
	dP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[357])))
	cP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[358])))
	jh = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cP, jh)
	a = m.M
	if aC == 0 {
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dQ {
		u = aC
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ + 1
	u = aC
aF:
	jl = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[363])))
	jm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dU == 0 {
		goto bR
	}
	jn = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, u, dT)
	a = m.M
	n = jn
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	if n != 0 {
		goto bT
	}
	aD = 0
	cd = aD
	ce = b
	cf = k
	cg = aD
	ch = aD
	ci = u
	cj = aD
	ck = 717
	cl = aD
	goto bE
bQ:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto bU
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dR, jj)
	a = m.M
	if jk == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dS = Fn4447(m, cP)
	a = m.M
	if dS == 0 {
		goto aD
	}
	u = dS
	goto aF
bR:
	jo = m.Env.PyObject_GetAttr(m, u, dT)
	a = m.M
	n = jo
	goto bS
bT:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto aG
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	jp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jq = m.G28
	if jp == jq {
		goto bV
	}
	aE = n
	af = 0
	d1 = b + 132
	d2 = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	d3 = 0
	jr = Fn4448(m, aE, d1, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jr
	if af == d3 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto aH
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	bf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bf == cR {
		iu = cR
		goto aC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		h = bf
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		h = bf
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = bf
	goto p
bV:
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dX + 1
bX:
	dY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	aE = be
	af = cQ
	d1 = b + 128
	d2 = 2
	goto bW
D:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if il == ik {
		aZ = bU
		a0 = b
		a1 = bV
		a2 = bW
		a3 = bX
		a4 = bY
		a5 = bZ
		a6 = b0
		a7 = b1
		goto q
	}
	b3 = il
	b4 = bU
	b5 = b
	b6 = bV
	b7 = bW
	b8 = bX
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	goto bD
bw:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto aJ
	}
	ju = m.G17
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, ec, jv)
	a = m.M
	if jw != 0 {
		goto bZ
	}
	ag = 0
	dy = b + 188
	bU = ag
	bV = h
	bW = ag
	bX = ag
	bY = ag
	bZ = ag
	b0 = 718
	b1 = ag
	goto D
aJ:
	cT = Fn4447(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT == 0 {
		goto aE
	}
	F = cT
	goto by
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bz:
	jA = m.Env.PyObject_GetAttr(m, F, ed)
	a = m.M
	bg = jA
	goto bA
bB:
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	G = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bg
	ei = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ei {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ei + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cO
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ej + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = h
	jB = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < ek {
		goto b2
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = ek + 1
b2:
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = jD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	if d == 0 {
		el = 0
		im = G
		in = el
		io = el
		ip = 718
		goto bC
	}
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jE))) = G
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cU
	jF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jF == cU {
		goto aL
	}
	em = b + 132
b3:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = en
	eo = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[357])))
	cV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[377])))
	jH = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jG, cV, jH)
	a = m.M
	if aG == en {
		goto b4
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ep {
		v = aG
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ep + 1
	v = aG
aM:
	jL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jM = m.G28
	if jL == jM {
		goto b5
	}
	aH = v
	ew = 0
	ex = -2147483646
	ey = em
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	ez = 0
	bi = Fn4448(m, aH, ey, ex, ez)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bj == ez {
		goto E
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto E
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eB
	if eB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eC {
		goto aN
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD
	if eD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	if bi != 0 {
		goto b7
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ah = jN
aO:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	if ah == bk {
		goto F
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	w = *(*int32)(unsafe.Add(a, uint32(eG)))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(eG))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bl
	if w == bl {
		goto b8
	}
	jO = m.G5
	if w != jO {
		goto b9
	}
b8:
	if w != 0 {
		goto ca
	}
G:
	eS = 0
	cZ = 0
	x = eS
	y = eS
cb:
	Fn4424(m, ai, b+164, b+168, b+172)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eT != 0 {
		goto cc
	}
	c0 = 0
	hL = h
	hM = c0
	hN = c0
	hO = c0
cd:
	hP = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = cZ
	if bI == 0 {
		goto H
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hQ {
		goto H
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hR
	if hR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hS {
		goto I
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hT
	if hT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		goto J
	}
	hU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hU {
		goto J
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hV
	if hV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bK == 0 {
		goto aP
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if kY == ar {
		goto aP
	}
	kZ = m.Env.PyException_SetTraceback(m, bK, ar)
	a = m.M
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = bK
	if bL == 0 {
		goto K
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hW {
		goto K
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hX
	if hX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
K:
	if bJ == 0 {
		goto L
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hY {
		goto L
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hZ
	if hZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
L:
	if ar == 0 {
		goto M
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h0 {
		goto M
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h1
	if h1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bM
	dy = b + 172
	bU = d
	bV = hL
	bW = hM
	bX = hN
	bY = bM
	bZ = bM
	b0 = 721
	b1 = hO
	goto D
aQ:
	eR = 0
	cq = eQ
	cr = d
	cs = b
	ct = h
	cu = eR
	cv = cU
	cw = eR
	goto bF
ce:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eK + 1
	eQ = eP
	goto aQ
b9:
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eN + 1
cf:
	aI = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aI != 0 {
		goto cg
	}
	cY = 0
aR:
	cZ = w
	x = cX
	y = cY
	goto cb
ca:
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto G
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	eJ = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK <= 1073741823 {
		goto ce
	}
	eQ = eJ
	goto aQ
b7:
	eH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jP != 0 {
		goto b3
	}
	goto aL
b4:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aT
	}
	jI = m.G17
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, eq, jJ)
	a = m.M
	if jK != 0 {
		goto ch
	}
	ah = 0
	goto aO
aT:
	er = Fn4447(m, cV)
	a = m.M
	if er != 0 {
		v = er
		goto aM
	}
	ah = 0
	goto aO
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b5:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < es {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = es + 1
ci:
	et = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < et {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = et + 1
cj:
	eu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eu {
		goto aU
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aU:
	aH = cW
	ew = bh
	ex = 3
	ey = b + 128
	goto b6
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eO {
		cY = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO + 1
	cY = aI
	goto aR
b:
	h4 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = cZ
	if bQ == 0 {
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto N
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h6
	if h6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	if x == 0 {
		goto O
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h7 {
		goto O
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h8
	if h8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if y == 0 {
		goto P
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto P
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bR == 0 {
		goto Q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto Q
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Q:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = id
	bS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bS == id {
		goto R
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ie {
		goto R
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ig
	if ig != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
R:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	bT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bT == ih {
		goto S
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ii {
		goto S
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ij
	if ij != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
S:
	dy = b + 172
	bU = d
	bV = aA
	bW = av
	bX = az
	bY = aw
	bZ = ax
	b0 = ay
	b1 = au
	goto D
j:
	au = q
	av = o
	aw = bP
	ax = 0
	ay = aJ
	az = p
	aA = z
	goto b
k:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h2 {
		goto aV
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h3
	if h3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	dx = 0
	k0 = Fn4637(m)
	a = m.M
	if k0 == dx {
		goto ck
	}
	au = q
	av = o
	aw = aY
	ax = dx
	ay = aJ
	az = p
	aA = z
	goto b
c:
	au = dd
	av = bo
	aw = as
	ax = 0
	ay = at
	az = L
	aA = K
	goto b
aW:
	as = A
	at = 726
	goto c
cc:
	c1 = 0
	c2 = eT
	z = h
	o = c1
	p = c1
	q = c1
cl:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c2 <= jQ>>1 {
		goto cm
	}
	eU = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eU
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(jR+eU<<2)))
	c = jS
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	aJ = 725
	A = 0
	if c == A {
		bP = A
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = m.G29
	if eV == jU {
		goto co
	}
	jV = m.G12
	if eV != jV {
		goto cp
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eW != 4 {
		aK = eW
		goto aX
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eY {
		c3 = eX
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY + 1
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = jW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eZ {
		c5 = c3
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eZ + 1
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = jX
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < e0 {
		e1 = c5
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e0 + 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = jY
cs:
	c7 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < e2 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = e2 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	db = c6
	dc = bm
aY:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto aZ
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	if fb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	K = db
	L = dc
T:
	if p == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fm
	bo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if o == fm {
		goto V
	}
	fn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fn {
		goto V
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fo
	if fo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fp {
		goto a0
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fq
	if fq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if q == 0 {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto W
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fs
	if fs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ft
	fu = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[357])))
	de = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[358])))
	ke = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kd, de, ke)
	a = m.M
	if aO == ft {
		goto cu
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	N = aO
cw:
	ki = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[378])))
	kj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fz == 0 {
		goto cx
	}
	kk = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, N, fy)
	a = m.M
	O = kk
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	if O == 0 {
		goto aW
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto a1
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fB
	if fB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if L != O {
		goto a
	}
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	dg = km
cz:
	P = *(*int32)(unsafe.Add(a, uint32(dg)))
	if P == 0 {
		goto cA
	}
	kn = m.G5
	if P != kn {
		goto cB
	}
cA:
	fE = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if fE != 0 {
		dg = fE
		goto cz
	}
	dh = 0
	Q = dh
	i = dh
	f = dh
cC:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fH
	fI = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[357])))
	dj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[358])))
	kq = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kp, dj, kq)
	a = m.M
	if aQ == fH {
		goto cD
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fJ {
		B = aQ
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ + 1
	B = aQ
a3:
	ku = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[378])))
	kv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fN == 0 {
		goto cE
	}
	kw = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, B, fM)
	a = m.M
	r = kw
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	if r == 0 {
		al = B
		goto X
	}
	fO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fO {
		goto a4
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fP
	if fP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	ky = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kz = m.G28
	if ky == kz {
		goto cG
	}
	ak = 0
	fU = r
	fV = em
	fW = -2147483647
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	fX = 0
	aR = Fn4448(m, fU, fV, fW, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aR
	if ak == fX {
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fY {
		goto Y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fZ
	if fZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f0 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < f0 {
		goto a5
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = f1
	if f1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
a5:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	if aR == dl {
		al = dl
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f2 {
		goto a6
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f3
	if f3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a6:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f4
	if f == f4 {
		goto Z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto Z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	if Q == 0 {
		goto aa
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aa
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	if i == 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f9 {
		goto a
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ga
	if ga != 0 {
		goto a
	}
cI:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hK != 0 {
		c2 = hK
		z = K
		o = bo
		p = L
		q = dd
		goto cl
	}
	hL = K
	hM = bo
	hN = L
	hO = dd
	goto cd
cm:
	jT = Fn4640(m, d)
	a = m.M
	c = jT
	goto cn
cp:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		bP = A
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto a7
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fe
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(j7)+112))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aN != 0 {
		goto cJ
	}
	aY = fe
	bN = j6 + 21592
	bO = 0
	goto k
cK:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e6 + 1
cL:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9
	e7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e7 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e7 + 1
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e8 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = e8 + 1
cN:
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	e9 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < e9 {
		db = bn
		dc = aL
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = e9 + 1
	db = bn
	dc = aL
	goto aY
aX:
	if aK < 5 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	jZ = m.G1
	j0 = m.G35
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_Format(m, j1, jZ+102482, b)
	a = m.M
	au = q
	av = o
	aw = A
	ax = 0
	ay = aJ
	az = p
	aA = z
	goto b
co:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e3 == 4 {
		goto cK
	}
	aK = e3
	goto aX
cO:
	c8 = 0
	if aK < c8 {
		bP = c8
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	e4 = m.G1
	if aK == 1 {
		goto cP
	}
	e5 = 21592
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4 + e5
	j3 = m.G35
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, e4+44210, b+16)
	a = m.M
	bP = c8
	goto j
cP:
	e5 = 102944
	goto cQ
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	j8 = m.G1
	ff = 0
	fg = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if fg == 0 {
		aY = ff
		bN = j8 + 102944
		bO = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fg
	j9 = m.G1
	aj = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aj == 0 {
		aY = ff
		bN = j9 + 21592
		bO = 2
		goto k
	}
	ka = m.G1
	fh = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if fh == 0 {
		aY = aj
		bN = ka + 21592
		bO = 3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fh
	kb = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	kc = Fn4636(m, kb, 4)
	a = m.M
	if !(0 <= kc) {
		au = q
		av = o
		aw = aj
		ax = e
		ay = aJ
		az = p
		aA = z
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		K = aj
		L = aN
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		K = aj
		L = aN
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = aj
	L = aN
	goto T
cu:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto a8
	}
	kf = m.G17
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, fw, kg)
	a = m.M
	if kh != 0 {
		goto cR
	}
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	as = fx
	at = 726
	goto c
a8:
	df = Fn4447(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = df
	if df == 0 {
		goto aW
	}
	N = df
	goto cw
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cx:
	kl = m.Env.PyObject_GetAttr(m, N, fy)
	a = m.M
	O = kl
	goto cy
cB:
	fF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fF {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fF + 1
cS:
	di = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fG {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fG + 1
cT:
	ko = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	i = ko
	f = di
	goto cC
X:
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if br == 0 {
		goto ab
	}
	gb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gb {
		goto ab
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gc
	if gc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ab:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gd
	if al == gd {
		goto ac
	}
	ge = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ge {
		goto ac
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gf
	if gf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs == 0 {
		goto ad
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gg {
		goto ad
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gh
	if gh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ad:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gi
	bt = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bt == gi {
		goto ae
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gj {
		goto ae
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gk
	if gk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ae:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gl
	bu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bu == gl {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	kA = m.G55
	bv = 729
	if gq == gp {
		J = bv
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	H = *(*int32)(unsafe.Add(a, uint32(kA)))
	if R == H {
		goto ag
	}
	kB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if gr&67108864 == 0 {
		goto cU
	}
	kC = Fn4445(m, R, H)
	a = m.M
	dp = kC
a9:
	if dp == 0 {
		J = bv
		goto l
	}
ag:
	gw = m.G1
	Fn4423(m, gw+65324, 729, gw+2220)
	a = m.M
	Fn4424(m, aP, b+176, b+180, b+184)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gx + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gy + 1
cW:
	gz = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[357])))
	dq = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[358])))
	kL = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kK, dq, kL)
	a = m.M
	if aS == 0 {
		goto cX
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gA {
		C = aS
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA + 1
	C = aS
ba:
	kP = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[378])))
	kQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gE == 0 {
		goto cY
	}
	kR = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, C, gD)
	a = m.M
	am = kR
cZ:
	if am == 0 {
		ao = C
		ap = g
		goto bb
	}
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		goto bc
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	kT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kU = m.G28
	if kT == kU {
		goto c0
	}
	I = 0
	S = g
	bw = -2147483645
	bx = b + 128 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	gL = 0
	by = Fn4448(m, S, bx, bw, gL)
	a = m.M
	if I == gL {
		goto ai
	}
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto ai
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gN
	if gN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto bd
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bd:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gQ {
		goto be
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gR
	if gR != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
be:
	if by != 0 {
		goto c1
	}
	gS = 0
	ao = gS
	ap = gS
bb:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	if ap == bC {
		goto aj
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto aj
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = he
	if ao == he {
		goto ak
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hf {
		goto ak
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hg
	if hg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hh)))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(hh))) = dt
	if D == dt {
		goto c2
	}
	kV = m.G5
	if D != kV {
		goto c3
	}
c2:
	if D == 0 {
		goto al
	}
	hi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hi {
		goto al
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hj
	if hj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	hm = 0
	aW = hm
	aX = hm
	hn = dt
c4:
	Fn4424(m, aU, b+160, b+156, b+152)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ho {
		goto bf
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hp
	if hp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bf:
	hq = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hn
	if bD == 0 {
		goto am
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hr {
		goto am
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hs
	if hs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
am:
	if aX == 0 {
		goto an
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ht {
		goto an
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hu
	if hu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	if aW == 0 {
		goto ao
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hv {
		goto ao
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hw
	if hw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		goto bg
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if kW == aq {
		goto bg
	}
	kX = m.Env.PyException_SetTraceback(m, bF, aq)
	a = m.M
bg:
	bG = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	*(*int32)(unsafe.Add(a, uint32(aU)+88)) = bF
	if bG == 0 {
		goto ap
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hx {
		goto ap
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hy
	if hy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ap:
	if bE == 0 {
		goto aq
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hz {
		goto aq
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hA
	if hA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aq:
	if aq == 0 {
		goto ar
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hB {
		goto ar
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hC
	if hC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ar:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	J = 731
l:
	hD = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = Q
	if bH == 0 {
		goto as
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	hG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hG {
		goto at
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hH
	if hH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if i == 0 {
		as = A
		at = J
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hI {
		as = A
		at = J
		goto c
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hJ
	if hJ != 0 {
		as = A
		at = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	as = A
	at = J
	goto c
bh:
	al = 0
	goto X
cD:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c5
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, fK, ks)
	a = m.M
	if kt == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fL = Fn4447(m, dj)
	a = m.M
	if fL == 0 {
		goto bh
	}
	B = fL
	goto a3
cE:
	kx = m.Env.PyObject_GetAttr(m, B, fM)
	a = m.M
	r = kx
	goto cF
cG:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fQ + 1
c6:
	fR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fR {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fR + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto bi
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bi:
	ak = bp
	fU = bq
	fV = b + 128
	fW = 2
	goto cH
cU:
	kD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+84))
	if -1 < kE {
		goto m
	}
	if -1 < gr {
		goto m
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if kF&1073741824 == 0 {
		goto m
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if kG&64 == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if dm == 0 {
		goto c8
	}
	gs = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if gs < 1 {
		J = bv
		goto l
	}
	dn = dm + 16
	gt = gs
c9:
	kH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if kH == H {
		goto ag
	}
	gu = gt + -1
	if gu == 0 {
		J = bv
		goto l
	}
	dn = dn + 4
	gt = gu
	goto c9
m:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, R, H)
	a = m.M
	dp = kJ
	goto a9
c8:
	do = R
da:
	if do == 0 {
		goto db
	}
	gv = *(*int32)(unsafe.Add(a, uint32(do)+128))
	if gv != H {
		do = gv
		goto da
	}
	goto ag
db:
	kI = m.G20
	dp = base.B2i32(H == kI)
	goto a9
bj:
	ao = 0
	ap = g
	goto bb
cX:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto dc
	}
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, gB, kN)
	a = m.M
	if kO == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gC = Fn4447(m, dq)
	a = m.M
	if gC == 0 {
		goto bj
	}
	C = gC
	goto ba
cY:
	kS = m.Env.PyObject_GetAttr(m, C, gD)
	a = m.M
	am = kS
	goto cZ
c0:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gH + 1
dd:
	gI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gI {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gI + 1
de:
	dr = 4
	ds = b + 128
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		I = an
		S = aT
		bw = dr
		bx = ds
		goto ah
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gK
	if gK != 0 {
		I = an
		S = aT
		bw = dr
		bx = ds
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = an
	S = aT
	bw = dr
	bx = ds
	goto ah
c1:
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gT {
		goto bk
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gU
	if gU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bk:
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto bl
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bz == 0 {
		goto au
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto bm
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bm:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bA == g1 {
		goto av
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g2 {
		goto av
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g3
	if g3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
av:
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = Q
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g5
	if bB == g5 {
		goto aw
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g6 {
		goto aw
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g7
	if g7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aw:
	if f == 0 {
		goto ax
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		goto ax
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if i == 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ha {
		goto a
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hb
	if hb == 0 {
		goto cI
	}
	goto a
c3:
	du = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hk {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hk + 1
df:
	aV = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aV != 0 {
		goto dg
	}
	dv = 0
bn:
	aW = dv
	aX = du
	hn = D
	goto c4
dg:
	hl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hl {
		dv = aV
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hl + 1
	dv = aV
	goto bn
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	k1 = m.G1
	k2 = m.G35
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+44210, b+32)
	a = m.M
	au = q
	av = o
	aw = aY
	ax = dx
	ay = aJ
	az = p
	aA = z
	goto b
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aw, b, ax, u, v, E, w, ay, az, h, p, aA, aB, aC, q int32
	var F, c, aD, aE, aF, r, aG, aH, aI, G, H, I, aJ, x, aK, k int32
	var J, K, aL, aM, aN, L, d, aO, N, aP, O, aQ, aR, e, P, aS int32
	var aT, Q, aU, aV, aW, i, R, S, aX, aY, y, z, T, U, V, W int32
	var l, X, j, Y, Z, g, aa, ab, ac, ad, ae, af, A, aZ, ag, a0 int32
	var ah, a1, a2, ai, s, aj, a3, ak, a4, al, a5, a6, B, am, an, ao int32
	var C, ap, aq, ar, f, as, n, t, at, au, av, o int32
	var a7 int64
	_, _ = aC, aI
	D = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ax = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 16368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+102398, b)
	a = m.M
b:
	av = m.G1
	Fn7453(m, av+16334, 139, av+996)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = n
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = n
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
a:
	as = m.G1
	Fn7453(m, as+16334, f, as+996)
	a = m.M
	n = 0
	goto j
e:
	f = 142
	goto a
k:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
l:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	C = 142
	if e == 0 {
		f = C
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		f = C
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = C
		goto a
	}
	ar = e
	goto k
u:
	if 1073741823 < s {
		f = A
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am == 0 {
		ar = g
		goto k
	}
	f = A
	goto a
d:
	a3 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[380])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if al == 0 {
		goto v
	}
	a5 = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = a5
w:
	if B != 0 {
		n = B
		goto j
	}
	f = 143
	goto a
x:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[381])))
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[382])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, x, aK)
	a = m.M
	if k == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	d = k
n:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[383])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto z
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aQ
A:
	if e == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G9
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[384])))
	if P == aS {
		goto B
	}
	aU = m.G33
	if P != aU {
		goto C
	}
B:
	aV = Fn7650(m, e, Q)
	a = m.M
	i = aV
D:
	if i == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G28
	if aX == aY {
		goto E
	}
	l = d
	X = b + 60
	j = 0
	Y = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = 0
	g = Fn7464(m, l, X, Y, Z)
	a = m.M
	if j == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	A = 142
	if g == 0 {
		f = A
		goto a
	}
	aZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[380])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ah == 0 {
		goto G
	}
	a1 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = a1
H:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai < 0 {
		goto u
	}
	if 1073741823 < s {
		goto d
	}
	aj = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
I:
	if h == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[380])))
	aF = m.Env.PyObject_HasAttrWithError(m, c, aE)
	a = m.M
	switch aF + 1 {
	case 0:
		f = 141
		goto a
	case 1:
		goto x
	default:
		goto d
	}
h:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
i:
	w = 0
	ay = m.G1
	az = Fn7638(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ay+16368, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < w {
		goto I
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 16368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+102398, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto L
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	L = Fn7469(m, x)
	a = m.M
	if L == 0 {
		goto e
	}
	d = L
	goto n
z:
	aR = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aR
	goto A
C:
	aW = m.Env.PyObject_GetItem(m, e, Q)
	a = m.M
	i = aW
	goto D
E:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = y
	X = b + 56
	j = z
	Y = 2
	goto F
G:
	a2 = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = a2
	goto H
v:
	a6 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = a6
	goto w
}
func Fn7996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, hf, b, c, hg, hh, bx, cw, hi, hj, hk, by, cx, hl, hm, cy int32
	var hn, ho, hp, o, hq, aA, hr, hs, bz, ht, hu, hv, hw, cz, x, hx int32
	var hy, hz, hA, hB, bA, cA, cB, cC, aB, cD, cE, cF, L, cG, hC, hD int32
	var hE, cH, bB, cI, cJ, bC, cK, cL, N, cM, hF, hG, hH, cN, ag, cO int32
	var cP, cQ, cR, cS, cT, aU, cU, cV, bD, cW, cX, hI, cY, bE, hJ, cZ int32
	var hK, hL, O, c0, c1, hM, P, c2, bF, hN, hO, ah, c3, c4, c5, c6 int32
	var c7, c8, aV, c9, da, bG, db, dc, dd, de, hP, Q, df, ai, I, dg int32
	var hQ, hR, J, dh, di, dj, dk, aW, hS, dl, hT, dm, hU, hV, y, dn int32
	var do, hW, dp, hX, dq, hY, hZ, dr, bH, h0, h1, h2, h3, ds, bI, bJ int32
	var t, dt, du, dv, dw, h4, h5, aj, dx, bK, dy, dz, dA, bL, h6, aC int32
	var h7, h8, q, dB, dC, dD, h9, ia, bM, dE, bN, ib, aX, aY, dF, aZ int32
	var ic, id, ie, dG, a0, dH, ig, ih, ii, bO, aD, dI, dJ, dK, bP, dL int32
	var dM, ij, ik, il, im, dN, in, io, r, ip, iq, ir, bQ, is, z, bR int32
	var it, iu, a1, bS, dO, dP, dQ, dR, dS, aE, bT, dT, ak, dU, dV, dW int32
	var dX, dY, dZ, a2, iv, iw, ix, d0, iy, iz, A, iA, iB, a3, bU, d1 int32
	var d2, d3, d4, aF, bV, d5, d6, d7, al, d8, d9, a4, ea, iC, iD, am int32
	var bW, iE, iF, B, iG, iH, a5, bX, eb, ec, ed, ee, bY, aG, ef, eg int32
	var eh, an, ei, ej, ek, el, em, en, iI, eo, bZ, ep, b0, aH, eq, er int32
	var es, iJ, b1, R, iK, et, b2, eu, b3, ev, iL, i, C, a6, ew, ex int32
	var iM, iN, iO, b4, ey, iP, iQ, iR, aI, iS, iT, iU, iV, a7, aJ, S int32
	var ez, eA, eB, iW, b5, iX, aK, eC, eD, iY, iZ, i0, eE, b6, eF, i1 int32
	var eG, i2, b7, b8, b9, ca, i3, cb, i4, i5, cc, eH, i6, eI, eJ, ao int32
	var eK, eL, eM, D, i7, eN, cd, i8, eO, i9, ja, ap, ce, jb, jc, a8 int32
	var a9, eP, eQ, eR, eS, aL, aq, eT, eU, jd, ar, eV, eW, eX, eY, eZ int32
	var e0, cf, je, jf, jg, aM, e1, e2, e3, e4, cg, e5, e6, aN, jh, ji int32
	var E, aO, jj, e7, ch, jk, e8, jl, jm, T, jn, jo, as, at, e9, fa int32
	var ci, fb, fc, aP, U, ba, bb, jp, au, fd, fe, cj, ff, fg, fh, jq int32
	var av, fi, fj, fk, fl, fm, fn, ck, fo, fp, jr, aQ, aR, fq, fr, fs int32
	var bc, ft, fu, fv, fw, fx, js, jt, ju, k, n, j, bd, fy, fz, fA int32
	var fB, fC, be, fD, fE, bf, fF, fG, bg, fH, fI, fJ, cl, cm, cn, V int32
	var aw, jv, fK, jw, jx, jy, fL, jz, jA, jB, jC, W, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, jD, jE, fU, jF, u, X, Y, K, Z, jG, jH, jI int32
	var jJ, jK, co, fV, fW, jL, cp, F, fX, bh, jM, bi, fY, fZ, f0, f1 int32
	var aS, bj, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bk, jN, gd int32
	var bl, ge, gf, gg, gh, gi, gj, gk, aa, jO, gl, jP, gm, jQ, jR, jS int32
	var gn, jT, jU, jV, jW, ab, gp, gq, bm, gr, gs, gt, gu, cq, jX, bn int32
	var gv, gw, cr, cs, gx, aT, gy, gz, gA, bo, gB, gC, gD, bp, gE, gF int32
	var jY, gG, ct, jZ, gH, j0, j1, ac, gI, gJ, j2, ad, gK, cu, j3, j4 int32
	var ax, gL, gM, gN, gO, gP, gQ, gR, gS, cv, gT, gU, ay, ae, gV, gW int32
	var j5, bq, gX, gY, e, f, d, g, h, br, gZ, g0, v, G, l, p int32
	var H, bs, g1, g2, bt, g3, g4, bu, g5, g6, g7, g8, bv, g9, ha, j6 int32
	var hb, af, az, w, j7, hc, hd int32
	var he, bw int64
	s = 0
	hf = m.G0
	b = hf - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hg {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	default:
		hc = b
		hd = s
	}
bg:
	m.G0 = hc + 48
	return hd
c:
	j7 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hc = w
	hd = j7
	goto bg
f:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = -1
	Fn7754(m, af)
	a = m.M
	w = az
	goto c
d:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bs == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bt == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bu == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto q
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bv == 0 {
		goto r
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g9 {
		goto r
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ha
	if ha != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	j6 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	if j6 == 0 {
		af = v
		az = l
		goto f
	}
	Fn7981(m, 0)
	a = m.M
	hb = m.G1
	Fn7741(m, hb+92072, H, hb+1683)
	a = m.M
	af = v
	az = l
	goto f
a:
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if br == 0 {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gZ {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g0
	if g0 != 0 {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	v = e
	G = f
	l = d
	p = g
	H = h
	goto d
bh:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gX {
		goto s
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY
	if gY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	w = b
	goto c
i:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < gW {
		af = ay
		az = ae
		goto f
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = gW + 1
	af = ay
	az = ae
	goto f
g:
	jY = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[385])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if gH == 0 {
		goto bi
	}
	j0 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ct, gG)
	a = m.M
	ac = j0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	if ac != 0 {
		goto bk
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 289
	goto a
X:
	if aT == 0 {
		goto t
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gy {
		goto t
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gz
	if gz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
t:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gA
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bo == gA {
		goto u
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gB {
		goto u
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gC
	if gC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gD
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bp == gD {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
Y:
	if 1073741823 < cs {
		goto g
	}
	gx = cs + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gx
	if gx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		goto g
	}
	jO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[386])))
	jP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(jP)+64))
	if gm != 0 {
		goto bl
	}
	jQ = m.Env.PyObject_Call(m, aa, gl, int32(0))
	a = m.M
	ab = jQ
Z:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gp {
		goto aa
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gq
	if gq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	gr = 280
	if ab == bm {
		e = l0
		f = l1
		d = b
		g = bm
		h = gr
		goto a
	}
	gs = Fn7980(m, l0, ab, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gt {
		goto ab
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gu
	if gu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if gs == 1 {
		goto bm
	}
	if gs != 0 {
		e = l0
		f = l1
		d = b
		g = bm
		h = gr
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = jX
	goto Y
ac:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto e
bn:
	if X == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f6
	if Y == f6 {
		goto x
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f7 {
		goto x
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f8
	if f8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9
	if Z == f9 {
		goto y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ga {
		goto y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gb
	if gb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(gc)))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(gc))) = jN
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gd
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bk == gd {
		goto z
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ge {
		goto z
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gf
	if gf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bl == 0 {
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gg {
		goto A
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gh
	if gh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	if K == 0 {
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gj
	if gj != 0 {
		goto e
	}
	gk = K
	goto ac
h:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(fX)))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fX))) = jM
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh == 0 {
		goto B
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fY {
		goto B
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fZ
	if fZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bi == 0 {
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f0 {
		goto C
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f1
	if f1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	aS = 0
	bj = 280
	if F == aS {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f2 {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f3
	if f3 != 0 {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aS
	h = bj
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	jG = m.G23
	if u == jG {
		goto ad
	}
	jH = m.G24
	if u == jH {
		goto ad
	}
	jI = m.G5
	if u != jI {
		goto bo
	}
ad:
	jJ = m.G23
	co = base.B2i32(u == jJ)
bp:
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto ae
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	if co < 0 {
		F = K
		goto h
	}
	if co != 0 {
		goto bn
	}
	jL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7772(m, jL, X, Y, Z)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cp
	F = K
	goto h
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fA
	if k == fA {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bf == 0 {
		goto H
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fF {
		goto H
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fG
	if fG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bg == 0 {
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	fJ = m.G1
	Fn7741(m, fJ+91506, n, fJ+1683)
	a = m.M
	Fn7983(m, l1, b+28, b+36, b+24)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V == 0 {
		F = j
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jv)+64))
	if fK != 0 {
		goto bq
	}
	jw = m.Env.PyObject_Call(m, aw, V, int32(0))
	a = m.M
	W = jw
af:
	fM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fM {
		goto ag
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fN
	if fN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto ah
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fQ
	if W == fQ {
		F = j
		goto h
	}
	fR = Fn7980(m, l0, W, b+44)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	if fR == 1 {
		goto br
	}
	if fR != 0 {
		F = j
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u = jD
	X = cl
	Y = cm
	K = j
	Z = cn
	goto D
bs:
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jt
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	ju = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ju
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	w = b
	goto c
aj:
	if aQ == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bc == fs {
		goto K
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ft {
		goto K
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fu
	if fu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	if aR == fv {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fx
	if fx == 0 {
		gk = aR
		goto ac
	}
	goto e
ak:
	i7 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[387])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eO == 0 {
		goto bt
	}
	i9 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cd, eN)
	a = m.M
	ap = i9
bu:
	ce = 286
	if ap == 0 {
		k = D
		n = ce
		j = i
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jc = m.G28
	if jb == jc {
		goto bv
	}
	aL = D
	aq = 0
	eT = es
	eU = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	jd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jd
	ar = Fn7732(m, aL, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	if aq == 0 {
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eX {
		goto al
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eY
	if eY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
am:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if ar == cf {
		k = cf
		n = ce
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jg, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	e1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e1 {
		goto an
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e2
	if e2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto ao
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e4
	if e4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	if aM == cg {
		k = cg
		n = ce
		j = i
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto ap
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[389])))
	E = Fn7734(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aO = 287
	if E == aN {
		k = aN
		n = aO
		j = i
		goto b
	}
	jj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[390])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e8 == 0 {
		goto bx
	}
	jl = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ch, e7)
	a = m.M
	T = jl
by:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if T == 0 {
		k = aN
		n = aO
		j = i
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jo = m.G28
	if jn == jo {
		goto bz
	}
	aP = 0
	U = E
	ba = -2147483646
	bb = es
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	au = Fn7732(m, U, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	Fn7703(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	if au == fh {
		k = cj
		n = aO
		j = i
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = Fn8001(m, jq, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if av == 0 {
		k = cj
		n = aO
		j = i
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto as
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	fl = Fn7980(m, l0, av, b+44)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fm {
		goto at
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fn
	if fn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if fl == 1 {
		goto bs
	}
	if fl != 0 {
		k = fk
		n = aO
		j = i
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fo {
		goto au
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fp
	if fp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = jr
	aR = i
	goto aj
bf:
	if l2 != 0 {
		ay = l0
		ae = b
		goto i
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 290
	goto a
k:
	eK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
av:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	e = l0
	f = l1
	d = b
	g = eM
	h = 280
	goto a
be:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i6
	if l2 != 0 {
		goto bA
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 280
	goto a
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bw
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bw
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i4
	cc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bw
	if l2 == 0 {
		F = cc
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eH {
		u = l2
		X = b9
		Y = ca
		K = cc
		Z = cb
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eH + 1
	u = l2
	X = b9
	Y = ca
	K = cc
	Z = cb
	goto D
N:
	k = 0
	n = b7
	j = b8
	goto b
bc:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = he
	eG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i2
	if l2 != 0 {
		aQ = eF
		aR = eG
		goto aj
	}
	b7 = 287
	b8 = eG
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	es = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iJ
bB:
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	if R == 0 {
		goto bC
	}
	iK = m.G5
	if R != iK {
		goto bD
	}
bC:
	et = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if et != 0 {
		b1 = et
		goto bB
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	i = b2
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b0
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	a6 = 282
	if C == 0 {
		b7 = a6
		b8 = i
		goto N
	}
	ew = 0
	ex = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[391])))
	iN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[392])))
	iO = m.Env.PyDict_SetItem(m, C, iM, iN)
	a = m.M
	if iO < ew {
		k = ew
		n = a6
		j = i
		goto b
	}
	b4 = 0
	ey = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[393])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[394])))
	iR = m.Env.PyDict_SetItem(m, C, iP, iQ)
	a = m.M
	if iR < b4 {
		k = b4
		n = a6
		j = i
		goto b
	}
	aI = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[395])))
	iT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[396])))
	iU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[397])))
	iV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[398])))
	a7 = Fn7731(m, aI+794532, 8, iS, c, iT, iU, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	if a7 == 0 {
		k = b4
		n = a6
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = C
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	if aJ == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
bF:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[397])))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[389])))
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b5, iX)
	a = m.M
	if aK == eA {
		goto bG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	D = aK
	goto ak
bb:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	if l2 == 0 {
		ao = eo
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ep {
		b0 = l2
		aH = bZ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ep + 1
	b0 = l2
	aH = bZ
	goto O
bI:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[399])))
	A = Fn7734(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if A != 0 {
		goto bJ
	}
	v = l0
	G = l1
	l = b
	p = d0
	H = 280
	goto d
Q:
	r = 0
	Fn7703(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Fn7703(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn7703(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn7703(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn7703(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	ip = m.G55
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn7998(m, l1, iq)
	a = m.M
	if ir != 0 {
		goto bK
	}
	a2 = 276
R:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7999(m, l1, iv, iw, ix)
	a = m.M
	e = l0
	f = l1
	d = b
	g = r
	h = a2
	goto a
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+44))
	io = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = in
	if l2 != 0 {
		aT = dN
		goto X
	}
	goto Q
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = df + 1
bM:
	ai = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	I = 272
	if ai == 0 {
		e = l0
		f = l1
		d = b
		g = Q
		h = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	dg = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	J = m.Env.PyObject_VectorcallMethod(m, hR, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		goto ay
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dk
	if dk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if J == aW {
		e = l0
		f = l1
		d = b
		g = aW
		h = I
		goto a
	}
	hS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[401])))
	hT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dm == 0 {
		goto bN
	}
	hU = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, J, dl)
	a = m.M
	y = hU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y == 0 {
		e = l0
		f = l1
		d = b
		g = aW
		h = I
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	hW = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[402])))
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hX)+64))
	if dq == 0 {
		goto bP
	}
	hY = m.G1
	hZ = m.Env.Py_EnterRecursiveCall(m, hY+10679)
	a = m.M
	if hZ != 0 {
		goto S
	}
	dr = 0
	bH = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, y, dp, dr)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bH == dr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	t = bH
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto aA
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dv + 1
bS:
	dw = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	aj = m.Env.PyObject_VectorcallMethod(m, h5, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		goto T
	}
	bK = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		dz = bK
		goto bT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto T
	}
	dz = dy
bT:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bL
	if aj == bL {
		e = l0
		f = l1
		d = b
		g = bL
		h = I
		goto a
	}
	h6 = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	q = Fn7732(m, h8, b+4, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	Fn7703(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	if q == dD {
		e = l0
		f = l1
		d = b
		g = aC
		h = I
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ia = m.G29
	if h9 != ia {
		goto bU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM <= 1073741823 {
		goto bV
	}
	aX = bM
	aY = q
aC:
	if 1073741823 < aX {
		goto aD
	}
	dF = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[406])))
	ie = m.Env.PyObject_RichCompare(m, aY, id, int32(5))
	a = m.M
	dG = Fn7963(m, ie)
	a = m.M
	if aZ <= dG {
		goto bW
	}
	e = l0
	f = l1
	d = b
	g = aZ
	h = 274
	goto a
j:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < de {
		af = l0
		az = b
		goto f
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = de + 1
	af = l0
	az = b
	goto f
bX:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	db = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto j
a9:
	if l2 != 0 {
		goto j
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 269
	goto a
aE:
	hI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[385])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cZ == 0 {
		goto bY
	}
	hK = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, bE, cY)
	a = m.M
	O = hK
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O != 0 {
		goto b0
	}
	v = l0
	G = l1
	l = b
	p = 0
	H = 268
	goto d
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cW {
		goto aF
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	if cX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aE
a8:
	if l2 != 0 {
		goto aE
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 267
	goto a
a7:
	hh = m.G5
	if l2 == hh {
		goto b2
	}
	bx = 0
	cw = 264
	if l2 == bx {
		e = l0
		f = l1
		d = b
		g = bx
		h = cw
		goto a
	}
	hi = m.G1
	hj = m.G15
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+56199)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bx
	h = cw
	goto a
b2:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hl = m.G9
	hm = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[407])))
	if cx == hl {
		goto b3
	}
	hn = m.G33
	if cx != hn {
		goto b4
	}
b3:
	ho = Fn7979(m, by, cy)
	a = m.M
	o = ho
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto b6
	}
	v = l0
	G = l1
	l = b
	p = 0
	H = 265
	goto d
b4:
	hp = m.Env.PyObject_GetItem(m, by, cy)
	a = m.M
	o = hp
	goto b5
b6:
	hq = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[408])))
	hr = m.G5
	if aA != hr {
		goto b7
	}
	hs = m.G5
	if o != hs {
		goto l
	}
	aB = 1
m:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto aG
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	if aB == cF {
		goto bL
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
b8:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hC
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	cH = 0
	bB = m.Env.PyObject_VectorcallMethod(m, hE, b, int32(-2147483646), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto aH
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bB != 0 {
		goto b9
	}
	e = l0
	f = l1
	d = b
	g = cH
	h = 266
	goto a
l:
	cz = 265
	x = m.Env.PyObject_RichCompare(m, o, aA, int32(2))
	a = m.M
	if x != 0 {
		goto ca
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = cz
	goto a
b7:
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ht = m.G22
	if bz == ht {
		goto l
	}
	hu = m.G25
	if bz != hu {
		goto cb
	}
	if o != aA {
		goto l
	}
	aB = 1
	goto m
cb:
	hv = m.G11
	if bz != hv {
		goto l
	}
	if o == aA {
		aB = 1
		goto m
	}
	hw = m.Env.PyUnicode_Equal(m, o, aA)
	a = m.M
	aB = base.B2i32(hw != 0)
	goto m
ca:
	hx = m.G23
	if x == hx {
		goto aI
	}
	hy = m.G24
	if x == hy {
		goto aI
	}
	hz = m.G5
	if x != hz {
		goto cc
	}
aI:
	hA = m.G23
	bA = base.B2i32(x == hA)
cd:
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cA {
		goto aJ
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	cC = 0
	if bA < cC {
		e = l0
		f = l1
		d = b
		g = cC
		h = cz
		goto a
	}
	aB = bA
	goto m
cc:
	hB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bA = hB
	goto cd
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bB
	cK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cK {
		goto aK
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cL
	if cL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cM + 1
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cN = 0
	ag = m.Env.PyObject_VectorcallMethod(m, hH, b, int32(-2147483646), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		goto aL
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if ag == 0 {
		e = l0
		f = l1
		d = b
		g = cN
		h = 267
		goto a
	}
	cQ = Fn7980(m, l0, ag, b+44)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto aM
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	if cQ == 1 {
		goto cf
	}
	if cQ == 0 {
		goto b1
	}
	v = l0
	G = l1
	l = b
	p = cT
	H = 267
	goto d
cf:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cU {
		goto U
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = b
	goto c
bY:
	hL = m.Env.PyObject_GetAttr(m, bE, cY)
	a = m.M
	O = hL
	goto bZ
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto aN
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	hM = m.G5
	if O == hM {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c2 + 1
cg:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	ah = m.Env.PyObject_VectorcallMethod(m, hO, b, int32(-2147483647), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto aO
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if ah == 0 {
		e = l0
		f = l1
		d = b
		g = bF
		h = 269
		goto a
	}
	c5 = Fn7980(m, l0, ah, b+44)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto aP
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aP:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	if c5 == 1 {
		goto ch
	}
	if c5 == 0 {
		goto bX
	}
	v = l0
	G = l1
	l = b
	p = c8
	H = 269
	goto d
ch:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	w = b
	goto c
bN:
	hV = m.Env.PyObject_GetAttr(m, J, dl)
	a = m.M
	y = hV
	goto bO
bP:
	bI = 0
	bJ = m.Env.PyObject_Call(m, y, dp, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	if bJ == bI {
		e = l0
		f = l1
		d = b
		g = bI
		h = I
		goto a
	}
	t = bJ
	goto bR
S:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds
	e = l0
	f = l1
	d = b
	g = ds
	h = I
	goto a
bQ:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 != 0 {
		goto S
	}
	h1 = m.G1
	h2 = m.G16
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+42561)
	a = m.M
	goto S
bU:
	bN = m.Env.PySequence_Tuple(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	if bN == 0 {
		e = l0
		f = l1
		d = b
		g = aC
		h = I
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = ib
	aY = bN
	goto aC
bV:
	dE = bM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	aX = dE
	aY = q
	goto aC
bW:
	if dG == 0 {
		goto bI
	}
	Fn7997(m, l1, b+20, b+16, b+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dH {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dH + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	ig = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ig
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[387])))
	bO = 0
	aD = m.Env.PyObject_VectorcallMethod(m, ii, b, int32(-2147483646), bO)
	a = m.M
	Fn7703(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	if aD == bO {
		goto Q
	}
	dI = Fn7980(m, l0, aD, b+44)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto aQ
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if dI == 1 {
		goto cj
	}
	if dI != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dL {
		goto aR
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dM
	if dM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = ij
	goto X
cj:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = il
	im = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = im
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	w = b
	goto c
bK:
	bQ = m.G1
	Fn7741(m, bQ+91506, 276, bQ+1683)
	a = m.M
	Fn7983(m, l1, b+32, b+40, b+36)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[410])))
	z = Fn7734(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	bR = 278
	if z == 0 {
		a2 = bR
		goto R
	}
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iu = m.G28
	if it == iu {
		goto ck
	}
	dS = b + 4
	aE = z
	bT = 0
	dT = -2147483648
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	ak = Fn7732(m, aE, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	Fn7703(m, bT)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dU {
		goto aS
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	if dV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dW
	if ak == dW {
		a2 = bR
		goto R
	}
	dX = 0
	Fn7777(m, ak, dX, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dY {
		goto aT
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dZ
	if dZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a2 = bR
	goto R
ck:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dO {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dO + 1
cm:
	dP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dP {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dP + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto aU
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	dS = b
	aE = a1
	bT = bS
	dT = 1
	goto cl
bJ:
	iA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iB = m.G28
	if iA == iB {
		goto co
	}
	aF = A
	bV = 0
	d5 = -2147483648
	d6 = b + 4
cp:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	al = Fn7732(m, aF, d6, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	Fn7703(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d8 {
		goto aV
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9
	if d9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	ea = 280
	if al == a4 {
		e = l0
		f = l1
		d = b
		g = a4
		h = ea
		goto a
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[411])))
	am = Fn8000(m, al, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	if am == 0 {
		e = l0
		f = l1
		d = b
		g = a4
		h = ea
		goto a
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[412])))
	B = Fn8000(m, al, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == bW {
		ao = am
		goto k
	}
	iG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iH = m.G28
	if iG == iH {
		goto cq
	}
	bY = bW
	aG = B
	ef = b + 4
	eg = -2147483648
cr:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	an = Fn7732(m, aG, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	Fn7703(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto aW
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ek
	if an == ek {
		ao = am
		goto k
	}
	el = Fn7980(m, l0, an, b+44)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < em {
		goto aX
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = en
	if en != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if el == 1 {
		goto cs
	}
	if el != 0 {
		ao = am
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = iI
	aH = al
	goto O
co:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d1 + 1
ct:
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d2 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d2 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto aY
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aY:
	aF = a3
	bV = bU
	d5 = 1
	d6 = b
	goto cp
cq:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eb {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eb + 1
cv:
	ec = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ec {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ec + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto aZ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	bY = bX
	aG = a5
	ef = b
	eg = 1
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = al
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	w = b
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eu + 1
cx:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ev {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ev + 1
cy:
	iL = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	i = iL
	goto bE
bG:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto a0
	}
	iY = m.G17
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, eD, iZ)
	a = m.M
	if i0 != 0 {
		goto cz
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE
	k = eE
	n = 286
	j = i
	goto b
a0:
	b6 = Fn7748(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	if b6 != 0 {
		D = b6
		goto ak
	}
	b7 = 286
	b8 = i
	goto N
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eI {
		goto g
	}
	eJ = eI + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eJ
	cr = l2
	cs = eJ
	goto Y
bt:
	ja = m.Env.PyObject_GetAttr(m, cd, eN)
	a = m.M
	ap = ja
	goto bu
bv:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eP {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eP + 1
cA:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto a1
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	aL = a9
	aq = a8
	eT = b
	eU = 3
	goto bw
bx:
	jm = m.Env.PyObject_GetAttr(m, ch, e7)
	a = m.M
	T = jm
	goto by
bz:
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e9 + 1
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	ci = 3
	fb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fb {
		aP = as
		U = at
		ba = ci
		bb = b
		goto M
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fc
	if fc != 0 {
		aP = as
		U = at
		ba = ci
		bb = b
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aP = as
	U = at
	ba = ci
	bb = b
	goto M
bq:
	jx = m.G1
	jy = m.Env.Py_EnterRecursiveCall(m, jx+10679)
	a = m.M
	if jy != 0 {
		goto a2
	}
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, aw, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fL != 0 {
		W = fL
		goto af
	}
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz != 0 {
		goto a2
	}
	jA = m.G1
	jB = m.G16
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	m.Env.PyErr_SetString(m, jC, jA+42561)
	a = m.M
a2:
	W = 0
	goto af
br:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cm
	jE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jE
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fU
	jF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	w = b
	goto c
bo:
	jK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	co = jK
	goto bp
bl:
	jR = m.G1
	jS = m.Env.Py_EnterRecursiveCall(m, jR+10679)
	a = m.M
	if jS != 0 {
		goto a3
	}
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, aa, gl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gn != 0 {
		ab = gn
		goto Z
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto a3
	}
	jU = m.G1
	jV = m.G16
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	m.Env.PyErr_SetString(m, jW, jU+42561)
	a = m.M
a3:
	ab = 0
	goto Z
bm:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gv {
		goto W
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gw
	if gw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	w = b
	goto c
bi:
	j1 = m.Env.PyObject_GetAttr(m, ct, gG)
	a = m.M
	ac = j1
	goto bj
bk:
	gI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gI {
		goto a4
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gJ
	if gJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a4:
	j2 = m.G5
	if ac == j2 {
		ay = l0
		ae = b
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gK + 1
cE:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ax = m.Env.PyObject_VectorcallMethod(m, j4, b, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a5:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	gO = 290
	if ax == gN {
		e = l0
		f = l1
		d = b
		g = cu
		h = gO
		goto a
	}
	gP = Fn7980(m, l0, ax, b+44)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gS
	if gP == 1 {
		goto bh
	}
	if gP != 0 {
		e = l0
		f = l1
		d = b
		g = gS
		h = gO
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gT {
		ay = l0
		ae = b
		goto i
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gU
	if gU != 0 {
		ay = l0
		ae = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	ay = l0
	ae = b
	goto i
}
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, kv, b, c6, c7, c8, eA, c9, eB, da, eC, db, kw, kx, eD, ky int32
	var eE, kz, eF, bc, eG, kA, eH, kB, eI, bd, kC, dc, kD, dd, kE, de int32
	var eJ, df, eK, dg, eL, kF, bU, kG, eM, kH, dh, bV, kI, kJ, kK, E int32
	var aE, kL, F, G, d, kM, eN, eO, kN, kO, eP, w, eQ, eR, eS, kP int32
	var kQ, kR, kS, eT, eU, be, eV, eW, eX, kT, kU, eY, kV, kW, kX, eZ int32
	var kY, e0, kZ, k0, e1, e2, k1, e3, k2, e4, k3, k4, e5, di, k5, e6 int32
	var k6, dj, k7, bf, e7, e8, k8, k9, la, e9, H, lb, lc, dk, dl, fa int32
	var fb, fc, fd, bg, aF, fe, ff, fg, fh, fi, fj, fk, fl, fm, Y, ld int32
	var fn, le, fo, lf, lg, fp, dm, bW, fq, fr, fs, bX, c, ft, lh, dn int32
	var li, bh, fu, fv, lj, lk, ll, fw, I, lm, fx, ln, fy, lo, lp, af int32
	var fz, fA, fB, fC, fD, lq, fE, lr, fF, ls, lt, bi, fG, fH, fI, lu int32
	var do, lv, bj, fJ, fK, lw, lx, ly, fL, J, lz, fM, lA, fN, lB, lC int32
	var K, bk, fO, fP, lD, lE, bl, bm, fQ, fR, dp, dq, fS, fT, Z, ag int32
	var bY, bZ, fU, x, fV, fW, fX, fY, bn, dr, lF, lG, lH, lI, fZ, f0 int32
	var f1, f2, f3, f4, lJ, ds, lK, bo, f5, f6, lL, lM, lN, f7, L, lO int32
	var f8, lP, f9, lQ, lR, N, ga, gb, lS, lT, bp, bq, gc, gd, dt, du int32
	var ge, gf, aa, ah, b0, b1, gg, y, gh, gi, gj, gk, lU, lV, lW, lX int32
	var gl, gm, gn, gp, gq, gr, lY, dv, lZ, br, gs, gt, l4, l5, l6, gu int32
	var O, l7, l8, bs, bt, gv, gw, dw, dx, gx, gy, ab, b2, ai, b3, gz int32
	var aj, gA, gB, gC, gD, l9, gE, ma, gF, mb, mc, gG, gH, gI, gJ, md int32
	var gK, me, gL, mf, mg, gM, gN, mh, dy, dz, mi, mj, t, gO, mk, ml int32
	var gP, gQ, gR, gS, gT, b4, dA, dB, dC, dD, mm, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, dE, mn, dF, b5, b6, b7, g2, e, b8, bu, dG, o, p int32
	var q, P, mo, mp, g3, mq, dH, g4, dI, g5, g6, dJ, dK, g7, g8, mr int32
	var ms, mt, g9, ha, h, b9, hb, mu, mv, hc, hd, ca, he, mw, dL, cb int32
	var hf, mx, hg, dM, hh, hi, bv, my, mz, mA, mB, dN, hj, hk, hl, mC int32
	var mD, mE, cc, hm, cd, hn, dO, ho, hp, hq, dP, hr, bw, bx, by, hs int32
	var ht, r, hu, hv, mF, hw, mG, ce, aG, mH, aH, mI, bz, hx, mJ, mK int32
	var hy, hz, hA, hB, hC, hD, g, i, j, hE, hF, hG, hH, hI, hJ, mL int32
	var hK, mM, hL, mN, mO, cf, hM, hN, ac, mP, mQ, hO, hP, ak, z, hQ int32
	var hR, hS, hT, hU, hV, mR, mS, mT, mU, mV, hW, dQ, mW, hX, hY, hZ int32
	var Q, mX, h0, mY, mZ, h1, m0, m1, m2, h2, al, h3, h4, h5, h6, m3 int32
	var h7, m4, h8, m5, m6, h9, ia, ib, ic, id, ie, ig, ih, ii, k, l int32
	var n, ij, m7, dR, m8, bA, ik, il, m9, na, nb, im, R, nc, nd, bB int32
	var bC, in, io, dS, dT, ip, iq, ad, am, cg, ch, ir, f, is, it, iu int32
	var iv, iw, ne, nf, ix, iy, ci, iz, ng, dU, cj, iA, nh, iB, dV, iC int32
	var iD, bD, ni, nj, nk, nl, dW, iE, iF, iG, nm, nn, no, ck, iH, cl int32
	var iI, dX, iJ, dY, iK, iL, iM, bE, bF, bG, iN, iO, s, iP, iQ, np int32
	var nq, cm, aI, iR, nr, aJ, ns, bH, iS, nt, nu, iT, iU, iV, iW, iX int32
	var iY, u, A, B, nv, iZ, nw, i0, nx, ny, i1, i2, i3, i4, i5, nz int32
	var i6, nA, i7, nB, nC, i8, i9, ja, jb, nD, jc, nE, jd, nF, nG, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, dZ, d0, d1, jo, jp, nH, nI int32
	var nJ, nK, nL, cn, co, cp, cq, cr, cs, jq, jr, js, jt, ju, nM, d2 int32
	var d3, d4, jv, jw, nN, nO, nP, nQ, nR, d5, d6, jx, jy, jz, bI, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, d7, d8, d9, ea, eb, ec int32
	var ed, ee, jL, ct, cu, cv, cw, cx, cy, cz, cA, cB, jM, C, D, jN int32
	var ef, eg, eh, ei, ej, ek, el, em, aK, ae, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, jO, jP, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, jQ, jR, an, ao, ap, aq int32
	var ar, as, at, au, av, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, jS int32
	var jT, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, jU, jV, aw, ax, ay, az, aA, aB, aC, aD, jW, jX, jY int32
	var jZ, a5, a6, ex, S, T, U, V, W, X, j0, a7, a8, a9, v, ba int32
	var bb, j1, j2, j3, j4, j5, j6, j7, j8, cV, j9, ka, cW, kb, kc, cX int32
	var kd, ke, cY, kf, kg, cZ, kh, ki, ey, c0, nS, nT, nU, c1, kj, kk int32
	var c2, kl, km, c3, kn, ko, c4, kp, kq, c5, kr, ks, kt, bS, bT int32
	var ku, nV, nW, nX int64
	_, _, _, _, _, _, _, _ = kK, mB, mE, nl, no, nL, nR, nU
	ez = 0
	kv = m.G0
	b = kv - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	ku = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ku
	c6 = m.G1
	nV = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nX
	if l3 == ez {
		goto ac
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto s
	}
	if c7 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV + 21592
	kI = m.G15
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, bV+102398, b+96)
	a = m.M
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c2 == 0 {
		goto t
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kl {
		goto t
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = km
	if km != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c3 == 0 {
		goto u
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kn {
		goto u
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ko
	if ko != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
u:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c4 == 0 {
		goto v
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kp {
		goto v
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kq
	if kq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c5 == 0 {
		goto w
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kr {
		goto w
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ks
	if ks != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
w:
	kt = m.G1
	Fn8113(m, kt+76445, 321, kt+2298)
	a = m.M
	bS = 0
	bT = b
h:
	m.G0 = bT + 224
	return bS
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c1 == 0 {
		goto g
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kj {
		goto g
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kk
	if kk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0 + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0 + 21592
	nS = m.G15
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, c0+102398, b+128)
	a = m.M
	goto s
e:
	kL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+200))
	G = *(*int32)(unsafe.Add(a, uint32(b)+196))
	d = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[416])))
	if kM == 0 {
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eN + 1
br:
	eO = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	eP = 0
	w = m.Env.PyObject_VectorcallMethod(m, kO, b+160, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	eS = 329
	if w == 0 {
		a5 = eP
		a6 = eS
		goto f
	}
	kP = m.G23
	if w == kP {
		goto ai
	}
	kQ = m.G24
	if w == kQ {
		goto ai
	}
	kR = m.G5
	if w != kR {
		goto bs
	}
ai:
	kS = m.G23
	eV = base.B2i32(w == kS)
bt:
	eW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eW {
		goto aj
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eX
	if eX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if eV != 0 {
		goto ag
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[419])))
	eY = 0
	kV = m.G44
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	Fn8148(m, kW, kU, eY)
	a = m.M
	a5 = eY
	a6 = eS
f:
	ex = 0
	S = ex
	T = a5
	U = b
	V = ex
	W = ex
	X = a6
b:
	j0 = m.G1
	Fn8113(m, j0+76445, X, j0+2298)
	a = m.M
	a7 = 0
	a8 = S
	a9 = T
	v = U
	ba = V
	bb = W
ak:
	if a8 == 0 {
		goto y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j1 {
		goto y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j2
	if j2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
y:
	if ba == 0 {
		goto z
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j3 {
		goto z
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j4
	if j4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if bb == 0 {
		goto A
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j5 {
		goto A
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j6
	if j6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if a9 == 0 {
		goto B
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < j7 {
		goto B
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = j8
	if j8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	cV = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if cV == 0 {
		goto C
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j9 {
		goto C
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ka
	if ka != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
C:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+196))
	if cW == 0 {
		goto D
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kb {
		goto D
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kc
	if kc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
D:
	cX = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if cX == 0 {
		goto E
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kd {
		goto E
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ke
	if ke != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
E:
	cY = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if cY == 0 {
		goto F
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kf {
		goto F
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = kg
	if kg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+208))
	if cZ == 0 {
		bS = a7
		bT = v
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kh {
		bS = a7
		bT = v
		goto h
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ki
	if ki != 0 {
		bS = a7
		bT = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	bS = a7
	bT = v
	goto h
ac:
	if l2 != 3 {
		goto bq
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eJ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eL {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eL + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	kF = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(kF)))
	if bU < 1073741824 {
		goto bx
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kG
al:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
	E = dh
	aE = dh
	goto e
ad:
	db = 0
	kw = m.G1
	kx = Fn8310(m, l3, l1+l2<<2, b+160, db, b+192, l2, c7, kw+78734, db)
	a = m.M
	if kx < db {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eD != 0 {
		bc = eD
		goto by
	}
	ky = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < eE {
		goto bz
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = eE + 1
bz:
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eF
	bc = eF
by:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if eG != 0 {
		bd = eG
		goto bA
	}
	kA = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < eH {
		goto bB
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = eH + 1
bB:
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eI
	bd = eI
bA:
	if 2 < uint32(l2) {
		E = bc
		aE = bd
		goto e
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if kC != 0 {
		goto bC
	}
	ey = l2
	goto x
ae:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eC {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eC + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = da
	goto ad
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eB + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c9
	goto ae
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c8
	goto af
bC:
	dc = l2 + 1
	if dc == 3 {
		E = bc
		aE = bd
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b+192+dc<<2)))
	if kD == 0 {
		ey = dc
		goto x
	}
	dd = l2 + 2
	if dd == 3 {
		E = bc
		aE = bd
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b+192+dd<<2)))
	if kE == 0 {
		ey = dd
		goto x
	}
	E = bc
	aE = bd
	goto e
bx:
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eM
	if bU == 1073741823 {
		goto al
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = bU + 2
	goto al
i:
	if aA == 0 {
		goto G
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jW {
		goto G
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jX
	if jX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	if aD == 0 {
		S = aw
		T = ax
		U = ay
		V = az
		W = aB
		X = aC
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jY {
		S = aw
		T = ax
		U = ay
		V = az
		W = aB
		X = aC
		goto b
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jZ
	if jZ != 0 {
		S = aw
		T = ax
		U = ay
		V = az
		W = aB
		X = aC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	S = aw
	T = ax
	U = ay
	V = az
	W = aB
	X = aC
	goto b
am:
	jU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jU {
		aw = cM
		ax = cN
		ay = cO
		az = cP
		aA = cQ
		aB = cR
		aC = cS
		aD = cU
		goto i
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jV
	if jV != 0 {
		aw = cM
		ax = cN
		ay = cO
		az = cP
		aA = cQ
		aB = cR
		aC = cS
		aD = cU
		goto i
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	aw = cM
	ax = cN
	ay = cO
	az = cP
	aA = cQ
	aB = cR
	aC = cS
	aD = cU
	goto i
j:
	if bQ == 0 {
		aw = bJ
		ax = bK
		ay = bL
		az = bM
		aA = bN
		aB = bO
		aC = bP
		aD = bR
		goto i
	}
	cM = bJ
	cN = bK
	cO = bL
	cP = bM
	cQ = bN
	cR = bO
	cS = bP
	cT = bQ
	cU = bR
	goto am
an:
	jS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jS {
		bJ = cC
		bK = cD
		bL = cE
		bM = cF
		bN = cG
		bO = cH
		bP = cI
		bQ = cJ
		bR = cL
		goto j
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jT
	if jT != 0 {
		bJ = cC
		bK = cD
		bL = cE
		bM = cF
		bN = cG
		bO = cH
		bP = cI
		bQ = cJ
		bR = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bJ = cC
	bK = cD
	bL = cE
	bM = cF
	bN = cG
	bO = cH
	bP = cI
	bQ = cJ
	bR = cL
	goto j
c:
	if au == 0 {
		bJ = an
		bK = ao
		bL = b
		bM = ap
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = av
		goto j
	}
	cC = an
	cD = ao
	cE = b
	cF = ap
	cG = aq
	cH = ar
	cI = as
	cJ = at
	cK = au
	cL = av
	goto an
k:
	jQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jQ {
		an = aV
		ao = aW
		ap = aY
		aq = aZ
		ar = a0
		as = a1
		at = a2
		au = a3
		av = a4
		goto c
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jR
	if jR != 0 {
		an = aV
		ao = aW
		ap = aY
		aq = aZ
		ar = a0
		as = a1
		at = a2
		au = a3
		av = a4
		goto c
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	an = aV
	ao = aW
	ap = aY
	aq = aZ
	ar = a0
	as = a1
	at = a2
	au = a3
	av = a4
	goto c
ao:
	if ep == 0 {
		an = en
		ao = eo
		ap = eq
		aq = er
		ar = es
		as = et
		at = eu
		au = ev
		av = ew
		goto c
	}
	aV = en
	aW = eo
	aX = ep
	aY = eq
	aZ = er
	a0 = es
	a1 = et
	a2 = eu
	a3 = ev
	a4 = ew
	goto k
d:
	jO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jO {
		goto ap
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jP
	if jP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	en = aL
	eo = aM
	ep = aS
	eq = aN
	er = aT
	es = aO
	et = aP
	eu = aQ
	ev = aR
	ew = aU
	goto ao
aq:
	aK = 0
	if ef == aK {
		an = eg
		ao = eh
		ap = ei
		aq = aK
		ar = ej
		as = ek
		at = el
		au = em
		av = aK
		goto c
	}
	ae = ef
	aL = eg
	aM = eh
	aN = ei
	aO = ej
	aP = ek
	aQ = el
	aR = em
	aS = aK
	aT = aK
	aU = aK
	goto d
ag:
	kX = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[420])))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(kY)+76))
	if e0 == 0 {
		goto bG
	}
	kZ = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, d, eZ, G)
	a = m.M
	e1 = kZ
bH:
	e2 = 0
	if e2 <= e1 {
		goto bI
	}
	a5 = e2
	a6 = 330
	goto f
bs:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eT <= eU {
		eV = eU
		goto bt
	}
	be = 0
	ef = w
	eg = be
	eh = be
	ei = be
	ej = be
	ek = 329
	el = eT
	em = be
	goto aq
bG:
	k0 = m.Env.PyObject_SetAttr(m, d, eZ, G)
	a = m.M
	e1 = k0
	goto bH
bI:
	k1 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[421])))
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(k2)+76))
	if e4 == 0 {
		goto bJ
	}
	k3 = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, d, e3, F)
	a = m.M
	e5 = k3
bK:
	di = 0
	if di <= e5 {
		goto bL
	}
	a5 = di
	a6 = 331
	goto f
bJ:
	k4 = m.Env.PyObject_SetAttr(m, d, e3, F)
	a = m.M
	e5 = k4
	goto bK
bL:
	k5 = m.G5
	if E != k5 {
		goto bM
	}
	e6 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[422])))
	dj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[423])))
	k7 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k6, dj, k7)
	a = m.M
	if bf == 0 {
		goto bN
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e7 {
		H = bf
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e7 + 1
	H = bf
ar:
	lb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lc = m.G28
	if lb == lc {
		goto bO
	}
	bg = H
	aF = 0
	fe = -2147483647
	ff = b + 164
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	fg = 0
	fh = Fn8111(m, bg, ff, fe, fg)
	a = m.M
	if aF == fg {
		goto H
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto H
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	fk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fk {
		goto as
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fl
	if fl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	if fh != 0 {
		Y = fh
		goto I
	}
	a5 = 0
	a6 = 332
	goto f
at:
	a5 = di
	a6 = 332
	goto f
I:
	ld = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[424])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if fo == 0 {
		goto bQ
	}
	lf = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, d, fn, Y)
	a = m.M
	fp = lf
bR:
	dm = 0
	if dm <= fp {
		goto bS
	}
	bW = 0
	d8 = Y
	d9 = bW
	ea = bW
	eb = dm
	ec = bW
	ed = 332
	ee = bW
au:
	jL = 0
	ct = d8
	cu = d9
	cv = ea
	cw = eb
	cx = ec
	cy = ed
	cz = jL
	cA = jL
	cB = ee
J:
	jM = 0
	ae = ct
	aL = cu
	aM = cv
	aN = cw
	aO = cx
	aP = cy
	aQ = cz
	aR = cA
	aS = cB
	aT = jM
	aU = jM
	goto d
bM:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		Y = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fm + 1
	Y = E
	goto I
bN:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto bT
	}
	k8 = m.G17
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, e8, k9)
	a = m.M
	if la == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	e9 = Fn8120(m, dj)
	a = m.M
	if e9 == 0 {
		goto at
	}
	H = e9
	goto ar
bO:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fa {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fa + 1
bU:
	fb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fb {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = fb + 1
bV:
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto av
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	bg = dk
	aF = dl
	fe = 2
	ff = b + 160
	goto bP
bQ:
	lg = m.Env.PyObject_SetAttr(m, d, fn, Y)
	a = m.M
	fp = lg
	goto bR
a:
	jN = 0
	S = c
	T = C
	U = b
	V = jN
	W = jN
	X = D
	goto b
aw:
	C = 0
	D = 335
	goto a
bS:
	fq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fq {
		goto ax
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr
	if fr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fs + 1
bW:
	bX = b + 164
	c = F
K:
	ft = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[422])))
	dn = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[425])))
	li = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lh, dn, li)
	a = m.M
	if bh == 0 {
		goto bX
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fu {
		I = bh
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fu + 1
	I = bh
ay:
	lm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[426])))
	ln = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fy == 0 {
		goto bY
	}
	lo = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	af = lo
bZ:
	if af != 0 {
		goto b0
	}
	jI = I
	jJ = dm
	jK = 335
b1:
	d7 = 0
	d8 = jI
	d9 = c
	ea = d7
	eb = jJ
	ec = d7
	ed = jK
	ee = d7
	goto au
L:
	C = 0
	D = 337
	goto a
az:
	en = c
	eo = jA
	ep = jB
	eq = jC
	er = jD
	es = jE
	et = jF
	eu = jG
	ev = jH
	ew = 0
	goto ao
aA:
	bI = 0
	jA = bI
	jB = jy
	jC = jz
	jD = bI
	jE = bI
	jF = 337
	jG = bI
	jH = bI
	goto az
aB:
	C = bn
	D = 339
	goto a
M:
	jx = 0
	aV = c
	aW = o
	aX = h
	aY = p
	aZ = jx
	a0 = q
	a1 = d5
	a2 = jx
	a3 = e
	a4 = d6
	goto k
N:
	jv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jv {
		goto aC
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jw
	if jw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	nN = Fn8344(m)
	a = m.M
	if nN != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	nO = m.G1
	nP = m.G35
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, nO+44210, b+80)
	a = m.M
b2:
	ef = d2
	eg = c
	eh = o
	ei = p
	ej = q
	ek = 345
	el = aG
	em = e
	goto aq
aD:
	nM = *(*int32)(unsafe.Add(a, uint32(js)))
	m.Env.PyErr_SetString(m, nM, jt)
	a = m.M
	ct = z
	cu = c
	cv = i
	cw = j
	cx = g
	cy = 346
	cz = 0
	cA = e
	cB = ju
	goto J
aE:
	jr = 0
	ae = z
	aL = c
	aM = i
	aN = j
	aO = g
	aP = 346
	aQ = jr
	aR = e
	aS = Q
	aT = jr
	aU = 0
	goto d
l:
	jq = 0
	cC = c
	cD = cn
	cE = b
	cF = co
	cG = jq
	cH = cp
	cI = cq
	cJ = cr
	cK = cs
	cL = jq
	goto an
m:
	ij = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[422])))
	dR = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[427])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dR, m8)
	a = m.M
	if bA == 0 {
		goto b3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ik {
		R = bA
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik + 1
	R = bA
aF:
	nc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nd = m.G28
	if nc == nd {
		goto b4
	}
	ad = 0
	am = R
	cg = -2147483647
	ch = bX
O:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ad
	ir = 0
	f = Fn8111(m, am, ch, cg, ir)
	a = m.M
	if ad == ir {
		goto P
	}
	is = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < is {
		goto P
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = it
	if it != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	iu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iu {
		goto aG
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iv
	if iv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	if f != 0 {
		goto b5
	}
	S = c
	T = k
	U = b
	V = l
	W = n
	X = 348
	goto b
n:
	dG = 0
	o = dG
	p = dG
	q = dG
	P = b8
Q:
	if bu != 0 {
		goto b6
	}
	mo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mp = m.G12
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mo != mp {
		goto b7
	}
	if g3 <= P {
		goto o
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(mq+P<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if g4 < 1073741824 {
		g6 = g4
		dJ = dH
		goto aH
	}
	dK = dH
aI:
	h = dK
	b9 = P + 1
b8:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mu = m.G29
	if hb == mu {
		goto b9
	}
	mv = m.G12
	if hb != mv {
		goto ca
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hc != 3 {
		bv = hc
		goto aJ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < he {
		dL = hd
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = he + 1
	mw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dL = mw
cb:
	cb = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hf {
		hg = dL
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hf + 1
	mx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hg = mx
cc:
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(dM)))
	if hh <= 1073741823 {
		hp = hh
		hq = cb
		dP = dM
		hr = ca
		goto aK
	}
	bw = cb
	bx = dM
	by = ca
aL:
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hs {
		g = bw
		i = bx
		j = by
		goto p
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht == 0 {
		hA = h
		hB = bw
		hC = bx
		hD = by
		goto aM
	}
	g = bw
	i = bx
	j = by
p:
	if p == 0 {
		goto R
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hE {
		goto R
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hF
	if hF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	hG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hG {
		goto S
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hH
	if hH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	hI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hI {
		goto T
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hJ
	if hJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	mL = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[428])))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if hL == 0 {
		goto cd
	}
	mN = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, d, hK)
	a = m.M
	cf = mN
ce:
	hM = 0
	hN = 346
	if cf != 0 {
		goto cf
	}
	id = 0
	ie = hN
	ig = hM
cg:
	an = c
	ao = i
	ap = j
	aq = id
	ar = g
	as = ie
	at = 0
	au = e
	av = ig
	goto c
aN:
	if 1073741823 < dF {
		e = b5
		b8 = b6
		bu = b7
		goto n
	}
	g2 = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g2
	if g2 != 0 {
		e = b5
		b8 = b6
		bu = b7
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = b5
	b8 = b6
	bu = b7
	goto n
ch:
	mn = *(*int32)(unsafe.Add(a, uint32(t)))
	dF = mn
	b5 = b4
	b6 = -1
	b7 = gU
	goto aN
aO:
	dE = 0
	aV = c
	aW = dE
	aX = gW
	aY = dE
	aZ = gX
	a0 = dE
	a1 = gY
	a2 = gZ
	a3 = g0
	a4 = g1
	goto k
ci:
	mm = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mm)+112))
	if gU != 0 {
		goto ch
	}
	gV = 0
	gW = t
	gX = gV
	gY = gT
	gZ = gV
	g0 = b4
	g1 = gS
	goto aO
U:
	dD = 0
	gW = dA
	gX = dD
	gY = dB
	gZ = dD
	g0 = dD
	g1 = dC
	goto aO
cj:
	fI = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[422])))
	do = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[429])))
	lv = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lu, do, lv)
	a = m.M
	if bj == 0 {
		goto ck
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		J = bj
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ + 1
	J = bj
aP:
	lz = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[430])))
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fN == 0 {
		goto cl
	}
	lB = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, J, fM)
	a = m.M
	K = lB
cm:
	if K != 0 {
		goto cn
	}
	bk = 0
	cM = c
	cN = bk
	cO = b
	cP = bk
	cQ = bk
	cR = bk
	cS = 337
	cT = J
	cU = bk
	goto am
bX:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto co
	}
	lj = m.G17
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fv, lk)
	a = m.M
	if ll == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fw = Fn8120(m, dn)
	a = m.M
	if fw == 0 {
		goto aw
	}
	I = fw
	goto ay
bY:
	lp = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	af = lp
	goto bZ
b0:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aQ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	fB = m.Env.PyObject_IsInstance(m, c, af)
	a = m.M
	if fB == -1 {
		dA = af
		dB = 335
		dC = 0
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto aR
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fD
	if fD != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	if fB == 0 {
		goto cj
	}
	lq = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[431])))
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fF == 0 {
		goto cp
	}
	ls = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, fE)
	a = m.M
	bi = ls
cq:
	if bi != 0 {
		goto cr
	}
	C = 0
	D = 336
	goto a
cp:
	lt = m.Env.PyObject_GetAttr(m, c, fE)
	a = m.M
	bi = lt
	goto cq
cr:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		c = bi
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		c = bi
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = bi
	goto K
ck:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cs
	}
	lw = m.G17
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_GivenExceptionMatches(m, fK, lx)
	a = m.M
	if ly == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fL = Fn8120(m, do)
	a = m.M
	if fL == 0 {
		goto L
	}
	J = fL
	goto aP
cl:
	lC = m.Env.PyObject_GetAttr(m, J, fM)
	a = m.M
	K = lC
	goto cm
cn:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aS
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	lD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lE = m.G28
	if lD == lE {
		goto ct
	}
	Z = 0
	ag = K
	bY = -2147483647
	bZ = bX
V:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	fU = 0
	x = Fn8111(m, ag, bZ, bY, fU)
	a = m.M
	if Z == fU {
		goto W
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fV {
		goto W
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fW
	if fW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bn = 0
	dr = 337
	if x == bn {
		C = bn
		D = dr
		goto a
	}
	lF = m.G23
	if x == lF {
		goto aU
	}
	lG = m.G24
	if x == lG {
		goto aU
	}
	lH = m.G5
	if x != lH {
		goto cu
	}
aU:
	lI = m.G23
	f1 = base.B2i32(x == lI)
cv:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	if f1 != 0 {
		goto aW
	}
	f4 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[422])))
	ds = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[429])))
	lK = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, ds, lK)
	a = m.M
	if bo == 0 {
		goto cw
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f5 {
		L = bo
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f5 + 1
	L = bo
aX:
	lO = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[432])))
	lP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f9 == 0 {
		goto cx
	}
	lQ = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, L, f8)
	a = m.M
	N = lQ
cy:
	if N != 0 {
		goto cz
	}
	jI = L
	jJ = 0
	jK = 337
	goto b1
ct:
	bl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fQ + 1
cA:
	fR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fR + 1
cB:
	dp = 2
	dq = b + 160
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		Z = bm
		ag = bl
		bY = dp
		bZ = dq
		goto V
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		Z = bm
		ag = bl
		bY = dp
		bZ = dq
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Z = bm
	ag = bl
	bY = dp
	bZ = dq
	goto V
cu:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if f0 < fZ {
		jy = x
		jz = fZ
		goto aA
	}
	f1 = f0
	goto cv
q:
	mh = m.G5
	if aE != mh {
		goto cC
	}
	dy = 0
	k = dy
	l = dy
	n = dy
	goto m
cD:
	md = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[428])))
	me = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(me)+76))
	if gL == 0 {
		goto cE
	}
	mf = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, d, gK, F)
	a = m.M
	gM = mf
cF:
	gN = 0
	if gN <= gM {
		goto q
	}
	C = gN
	D = 342
	goto a
aW:
	gr = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[422])))
	dv = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[433])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dv, lZ)
	a = m.M
	if br == 0 {
		goto cG
	}
	gs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gs {
		O = br
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gs + 1
	O = br
aY:
	l7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l8 = m.G28
	if l7 == l8 {
		goto cH
	}
	ab = 0
	b2 = -2147483647
	ai = O
	b3 = bX
X:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	gz = 0
	aj = Fn8111(m, ai, b3, b2, gz)
	a = m.M
	if ab == gz {
		goto Y
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gA {
		goto Y
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gB
	if gB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	gC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aZ:
	if aj != 0 {
		goto cI
	}
	C = 0
	D = 339
	goto a
cw:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 == 0 {
		goto cJ
	}
	lL = m.G17
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, f6, lM)
	a = m.M
	if lN == 0 {
		C = bn
		D = dr
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	f7 = Fn8120(m, ds)
	a = m.M
	if f7 == 0 {
		C = bn
		D = dr
		goto a
	}
	L = f7
	goto aX
cx:
	lR = m.Env.PyObject_GetAttr(m, L, f8)
	a = m.M
	N = lR
	goto cy
cz:
	ga = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ga {
		goto a0
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gb
	if gb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a0:
	lS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lT = m.G28
	if lS == lT {
		goto cK
	}
	aa = 0
	ah = N
	b0 = -2147483647
	b1 = bX
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	gg = 0
	y = Fn8111(m, ah, b1, b0, gg)
	a = m.M
	if aa == gg {
		goto aa
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gh {
		goto aa
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gi
	if gi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto a1
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	if y == 0 {
		goto L
	}
	lU = m.G23
	if y == lU {
		goto a2
	}
	lV = m.G24
	if y == lV {
		goto a2
	}
	lW = m.G5
	if y != lW {
		goto cL
	}
a2:
	lX = m.G23
	gn = base.B2i32(y == lX)
cM:
	gp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	if gn == 0 {
		goto cD
	}
	goto aW
cK:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gc {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gc + 1
cN:
	gd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gd {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gd + 1
cO:
	dt = 2
	du = b + 160
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		aa = bq
		ah = bp
		b0 = dt
		b1 = du
		goto Z
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		aa = bq
		ah = bp
		b0 = dt
		b1 = du
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aa = bq
	ah = bp
	b0 = dt
	b1 = du
	goto Z
cL:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if gm < gl {
		jy = y
		jz = gl
		goto aA
	}
	gn = gm
	goto cM
cG:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cP
	}
	l4 = m.G17
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_GivenExceptionMatches(m, gt, l5)
	a = m.M
	if l6 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	gu = Fn8120(m, dv)
	a = m.M
	if gu == 0 {
		goto aB
	}
	O = gu
	goto aY
cH:
	bs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gv {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gv + 1
cQ:
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gw {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw + 1
cR:
	dw = 2
	dx = b + 160
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		ab = bt
		b2 = dw
		ai = bs
		b3 = dx
		goto X
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		ab = bt
		b2 = dw
		ai = bs
		b3 = dx
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ab = bt
	b2 = dw
	ai = bs
	b3 = dx
	goto X
cI:
	l9 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[428])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(ma)+76))
	if gF == 0 {
		goto cS
	}
	mb = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, aj)
	a = m.M
	gG = mb
cT:
	gH = 0
	if gH <= gG {
		goto cU
	}
	dA = aj
	dB = 339
	dC = gH
	goto U
cS:
	mc = m.Env.PyObject_SetAttr(m, d, gE, aj)
	a = m.M
	gG = mc
	goto cT
cU:
	gI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gI {
		goto q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gJ
	if gJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto q
cE:
	mg = m.Env.PyObject_SetAttr(m, d, gK, F)
	a = m.M
	gM = mg
	goto cF
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dz
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[434])))
	t = Fn8111(m, mj, b+164, -2147483647, dz)
	a = m.M
	if t == 0 {
		C = dz
		D = 345
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mk = m.G12
	if gO == mk {
		goto cV
	}
	ml = m.G29
	if gO != ml {
		goto cW
	}
cV:
	gP = *(*int32)(unsafe.Add(a, uint32(t)))
	if gP <= 1073741823 {
		goto cX
	}
	e = t
	b8 = 0
	bu = 0
	goto n
cW:
	gS = 0
	gT = 345
	b4 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if b4 != 0 {
		goto ci
	}
	dA = t
	dB = gT
	dC = gS
	goto U
cX:
	gQ = gP + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gQ
	gR = 0
	dF = gQ
	b5 = t
	b6 = gR
	b7 = gR
	goto aN
o:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		k = o
		l = p
		n = q
		goto m
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		k = o
		l = p
		n = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = o
	l = p
	n = q
	goto m
b6:
	g7 = m.T0[bu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g7 != 0 {
		h = g7
		b9 = P
		goto b8
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto o
	}
	mr = m.G30
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = Fn8149(m, g8, ms)
	a = m.M
	if mt != 0 {
		goto cY
	}
	cn = o
	co = p
	cp = q
	cq = 345
	cr = 0
	cs = e
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = g6 + 1
	dK = dJ
	goto aI
b7:
	if g3 <= P {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g5 {
		dK = dI
		goto aI
	}
	g6 = g5
	dJ = dI
	goto aH
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aM:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	g = hB
	i = hC
	j = hD
	goto p
cZ:
	hu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	mF = m.G1
	hw = 0
	mG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aG = m.T0[ce].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aG != 0 {
		goto c0
	}
	d2 = hw
	d3 = mF + 21592
	d4 = 0
	goto N
a5:
	d5 = 345
	d6 = 0
	goto M
ca:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cZ
	}
	goto a5
aK:
	*(*int32)(unsafe.Add(a, uint32(dP))) = hp + 1
	bw = hq
	bx = dP
	by = hr
	goto aL
c1:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hm {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hm + 1
c2:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hn {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hn + 1
c3:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741824 <= ho {
		bw = cd
		bx = dO
		by = cc
		goto aL
	}
	hp = ho
	hq = cd
	dP = dO
	hr = cc
	goto aK
aJ:
	if bv < 4 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	my = m.G1
	mz = m.G35
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_Format(m, mA, my+102482, b+48)
	a = m.M
	goto a5
b9:
	hi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hi == 3 {
		goto c1
	}
	bv = hi
	goto aJ
c4:
	dN = 0
	hj = 345
	if bv < dN {
		d5 = hj
		d6 = dN
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	hk = m.G1
	if bv == 1 {
		goto c5
	}
	hl = 21592
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hk + hl
	mC = m.G35
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, hk+44210, b+64)
	a = m.M
	d5 = hj
	d6 = dN
	goto M
c5:
	hl = 102944
	goto c6
c0:
	mH = m.G1
	aH = m.T0[ce].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aH == 0 {
		d2 = hw
		d3 = mH + 102944
		d4 = 1
		goto N
	}
	mI = m.G1
	bz = m.T0[ce].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bz == 0 {
		d2 = aH
		d3 = mI + 21592
		d4 = 2
		goto N
	}
	hx = 0
	mJ = m.T0[ce].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	mK = Fn8343(m, mJ, 3)
	a = m.M
	if !(hx <= mK) {
		ae = aH
		aL = c
		aM = o
		aN = p
		aO = q
		aP = 345
		aQ = aG
		aR = e
		aS = hx
		aT = bz
		aU = r
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hy {
		g = aH
		i = bz
		j = aG
		goto p
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hz
	if hz != 0 {
		g = aH
		i = bz
		j = aG
		goto p
	}
	hA = r
	hB = aH
	hC = bz
	hD = aG
	goto aM
cd:
	mO = m.Env.PyObject_GetAttr(m, d, hK)
	a = m.M
	cf = mO
	goto ce
c7:
	ih = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ih {
		o = i
		p = j
		q = g
		P = b9
		goto Q
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ii
	if ii != 0 {
		o = i
		p = j
		q = g
		P = b9
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	o = i
	p = j
	q = g
	P = b9
	goto Q
cf:
	ac = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ac != 0 {
		goto c8
	}
	hQ = cf
	hR = 0
c9:
	aV = c
	aW = i
	aX = hQ
	aY = j
	aZ = hR
	a0 = g
	a1 = hN
	a2 = 0
	a3 = e
	a4 = hM
	goto k
a6:
	id = ib
	ie = 346
	ig = ic
	goto cg
da:
	hS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hS {
		goto a7
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hT
	if hT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a7:
	hU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hU {
		goto a8
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hV
	if hV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a8:
	mR = m.G1
	mS = m.G5
	mT = m.G15
	if i != mS {
		goto db
	}
	js = mT
	jt = mR + 55479
	ju = 0
	goto aD
c8:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cf
	mP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mQ = m.G29
	if mP != mQ {
		goto dc
	}
	hO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hO {
		ak = g
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hO + 1
	ak = g
a9:
	z = m.Env.PyNumber_Add(m, ac, ak)
	a = m.M
	if z != 0 {
		goto da
	}
	hQ = ak
	hR = ac
	goto c9
dc:
	hP = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if hP != 0 {
		ak = hP
		goto a9
	}
	ib = ac
	ic = 0
	goto a6
db:
	mU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mV = m.G9
	if mU != mV {
		goto dd
	}
	hW = m.Env.PyDict_Copy(m, i)
	a = m.M
	if hW != 0 {
		Q = hW
		goto ba
	}
	hY = 346
	hZ = 0
de:
	ct = z
	cu = c
	cv = i
	cw = j
	cx = g
	cy = hY
	cz = 0
	cA = e
	cB = hZ
	goto J
ba:
	mX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if h0 == 0 {
		goto df
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+10679)
	a = m.M
	if mZ != 0 {
		goto aE
	}
	h1 = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, j, z, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if h1 != 0 {
		al = h1
		goto bb
	}
	m0 = m.G1
	m1 = m.G16
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 != 0 {
		goto aE
	}
	js = m1
	jt = m0 + 42561
	ju = Q
	goto aD
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	mW = m.G9
	hX = Fn8111(m, mW, b+164, -2147483647, dQ)
	a = m.M
	if hX != 0 {
		Q = hX
		goto ba
	}
	hY = 346
	hZ = dQ
	goto de
bb:
	h3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h3 {
		goto bc
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h4
	if h4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h5 {
		goto bd
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h6
	if h6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bd:
	m3 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[428])))
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if h8 == 0 {
		goto dg
	}
	m5 = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, al)
	a = m.M
	h9 = m5
dh:
	ia = 0
	if ia <= h9 {
		goto c7
	}
	ib = al
	ic = ia
	goto a6
df:
	h2 = m.Env.PyObject_Call(m, j, z, Q)
	a = m.M
	if h2 != 0 {
		al = h2
		goto bb
	}
	ct = z
	cu = c
	cv = i
	cw = j
	cx = g
	cy = 346
	cz = 0
	cA = e
	cB = Q
	goto J
dg:
	m6 = m.Env.PyObject_SetAttr(m, d, h7, al)
	a = m.M
	h9 = m6
	goto dh
b3:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto be
	}
	m9 = m.G17
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, il, na)
	a = m.M
	if nb != 0 {
		goto di
	}
	S = c
	T = k
	U = b
	V = l
	W = n
	X = 348
	goto b
be:
	im = Fn8120(m, dR)
	a = m.M
	if im != 0 {
		R = im
		goto aF
	}
	S = c
	T = k
	U = b
	V = l
	W = n
	X = 348
	goto b
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
b4:
	bB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	in = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < in {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = in + 1
dj:
	io = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < io {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = io + 1
dk:
	dS = 2
	dT = b + 160
	ip = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ip {
		ad = bC
		am = bB
		cg = dS
		ch = dT
		goto O
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iq
	if iq != 0 {
		ad = bC
		am = bB
		cg = dS
		ch = dT
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ad = bC
	am = bB
	cg = dS
	ch = dT
	goto O
b5:
	iw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ne = m.G29
	if iw == ne {
		goto dl
	}
	nf = m.G12
	if iw != nf {
		goto dm
	}
	ix = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ix != 3 {
		bD = ix
		goto bf
	}
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		dU = iy
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iz + 1
	ng = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dU = ng
dn:
	cj = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iA {
		iB = dU
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iA + 1
	nh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iB = nh
do:
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if iC <= 1073741823 {
		dY = dV
		iK = iC
		iL = ci
		iM = cj
		goto bg
	}
	bE = dV
	bF = ci
	bG = cj
bh:
	iN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iN {
		u = bE
		A = bF
		B = bG
		goto r
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iO
	if iO == 0 {
		iV = bE
		iW = f
		iX = bF
		iY = bG
		goto bi
	}
	u = bE
	A = bF
	B = bG
r:
	nv = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[435])))
	nw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if i0 == 0 {
		goto dp
	}
	nx = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, d, iZ, A)
	a = m.M
	i1 = nx
dq:
	i2 = 0
	i3 = 348
	if i1 < i2 {
		jl = i2
		jm = A
		goto dr
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i4 {
		goto bj
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i5
	if i5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bj:
	nz = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[436])))
	nA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(nA)+76))
	if i7 == 0 {
		goto ds
	}
	nB = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, d, i6, B)
	a = m.M
	i8 = nB
dt:
	i9 = 0
	if i9 <= i8 {
		goto du
	}
	jl = 0
	jm = i9
dr:
	jn = 0
	ae = u
	aL = c
	aM = k
	aN = l
	aO = n
	aP = i3
	aQ = jn
	aR = jl
	aS = jm
	aT = B
	aU = jn
	goto d
ab:
	jo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jo {
		goto bk
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jp
	if jp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bk:
	nH = Fn8344(m)
	a = m.M
	if nH != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	nI = m.G1
	nJ = m.G35
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+44210, b+32)
	a = m.M
dv:
	jA = k
	jB = aI
	jC = l
	jD = d1
	jE = n
	jF = 348
	jG = 0
	jH = 0
	goto az
bi:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	u = iV
	A = iX
	B = iY
	goto r
dw:
	iP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iP {
		goto bl
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iQ
	if iQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bl:
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(nq)+112))
	aI = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aI != 0 {
		goto dx
	}
	iR = 0
	dZ = np + 21592
	d0 = iR
	d1 = iR
	goto ab
bm:
	cn = k
	co = l
	cp = n
	cq = 348
	cr = 0
	cs = f
	goto l
dm:
	s = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if s != 0 {
		goto dw
	}
	goto bm
bg:
	*(*int32)(unsafe.Add(a, uint32(dY))) = iK + 1
	bE = dY
	bF = iL
	bG = iM
	goto bh
dy:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iH + 1
dz:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iI {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iI + 1
dA:
	dX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	iJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= iJ {
		bE = dX
		bF = ck
		bG = cl
		goto bh
	}
	dY = dX
	iK = iJ
	iL = ck
	iM = cl
	goto bg
bf:
	if bD < 4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ni = m.G1
	nj = m.G35
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, ni+102482, b)
	a = m.M
	goto bm
dl:
	iD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iD == 3 {
		goto dy
	}
	bD = iD
	goto bf
dB:
	dW = 0
	iE = 348
	if bD < dW {
		cn = k
		co = l
		cp = n
		cq = iE
		cr = dW
		cs = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	iF = m.G1
	if bD == 1 {
		goto dC
	}
	iG = 21592
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iF + iG
	nm = m.G35
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iF+44210, b+16)
	a = m.M
	cn = k
	co = l
	cp = n
	cq = iE
	cr = dW
	cs = f
	goto l
dC:
	iG = 102944
	goto dD
dx:
	nr = m.G1
	aJ = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aJ == 0 {
		dZ = nr + 102944
		d0 = 1
		d1 = 0
		goto ab
	}
	ns = m.G1
	bH = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bH == 0 {
		dZ = ns + 21592
		d0 = 2
		d1 = aJ
		goto ab
	}
	iS = 0
	nt = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	nu = Fn8343(m, nt, 3)
	a = m.M
	if !(iS <= nu) {
		ae = bH
		aL = c
		aM = k
		aN = l
		aO = n
		aP = 348
		aQ = s
		aR = iS
		aS = aI
		aT = aJ
		aU = 0
		goto d
	}
	iT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iT {
		u = bH
		A = aI
		B = aJ
		goto r
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iU
	if iU != 0 {
		u = bH
		A = aI
		B = aJ
		goto r
	}
	iV = bH
	iW = s
	iX = aI
	iY = aJ
	goto bi
dp:
	ny = m.Env.PyObject_SetAttr(m, d, iZ, A)
	a = m.M
	i1 = ny
	goto dq
ds:
	nC = m.Env.PyObject_SetAttr(m, d, i6, B)
	a = m.M
	i8 = nC
	goto dt
du:
	ja = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	nD = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[437])))
	nE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(nE)+76))
	if jd == 0 {
		goto dE
	}
	nF = m.T0[jd].(func(*base.Module, int32, int32, int32) int32)(m, d, jc, u)
	a = m.M
	je = nF
dF:
	jf = 0
	if je < jf {
		d8 = u
		d9 = c
		ea = k
		eb = l
		ec = n
		ed = i3
		ee = jf
		goto au
	}
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jg {
		goto bo
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	ji = m.G5
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < jj {
		a7 = ji
		a8 = c
		a9 = k
		v = b
		ba = l
		bb = n
		goto ak
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = jj + 1
	a7 = jk
	a8 = c
	a9 = k
	v = b
	ba = l
	bb = n
	goto ak
dE:
	nG = m.Env.PyObject_SetAttr(m, d, jc, u)
	a = m.M
	je = nG
	goto dF
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, ix, b, c2, bw, c3, bZ, c4, b0, c5, b1, c6, iy, iz, b2, c7 int32
	var b3, c8, b4, c9, bx, iA, iB, iC, iD, iE, da, db, b5, b6, iF, b7 int32
	var b8, ar, as, iG, iH, iI, iJ, dc, dd, by, aN, at, iK, iL, de, iM int32
	var b9, iN, aO, df, dg, iO, iP, iQ, dh, p, iR, iS, ca, cb, di, dj int32
	var dk, dl, aP, au, dm, dn, bz, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var iT, cc, iU, aQ, dx, dy, iV, iW, iX, dz, q, iY, iZ, cd, ce, dA int32
	var dB, dC, dD, aR, av, dE, dF, bA, dG, dH, dI, dJ, cf, dK, dL, dM int32
	var i0, cg, i1, aS, dN, dO, i2, i3, i4, dP, r, i5, dQ, i6, dR, i7 int32
	var i8, L, dS, bB, dT, dU, dV, i9, ch, ja, aT, dW, dX, jb, jc, jd int32
	var dY, s, je, dZ, jf, d0, jg, jh, T, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ji, ea, jj, ci, jk, aU, eb, ec, jl, jm, jn, ed, t, jo int32
	var ee, jp, ef, jq, jr, u, eg, eh, js, jt, cj, ck, ei, ej, ek, el int32
	var aw, U, em, en, ju, eo, jv, V, ep, bC, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, cl, jw, cm, jx, aV, eC, jy, eD, eE, jz int32
	var jA, jB, cn, jC, aW, co, eF, jD, jE, cp, N, jF, cq, W, jG, eG int32
	var cr, eH, cs, eI, jH, bD, h, i, eJ, jI, ct, jJ, aX, eK, eL, jK int32
	var jL, jM, eM, v, jN, eN, jO, eO, jP, jQ, g, eP, eQ, eR, eS, jR int32
	var cu, jS, aY, eT, eU, jT, jU, jV, eV, X, jW, jX, cv, cw, eW, eX int32
	var eY, eZ, ax, e0, Y, e1, jY, Z, e2, w, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, jZ, cx, j0, aZ, fc, fd, j1, j2, j3, fe, x, j4, ff int32
	var j5, fg, j6, j7, y, fh, fi, j8, j9, cy, cz, fj, fk, fl, fm, ay int32
	var a0, fn, fo, ka, kb, bE, fp, fq, fr, fs, ft, fu, fv, kc, cA, kd int32
	var a1, fw, fx, ke, kf, kg, fy, z, kh, fz, ki, fA, kj, kk, A, fB int32
	var fC, fD, kl, km, cB, cC, fE, fF, fG, fH, a2, az, fI, fJ, bF, fK int32
	var fL, fM, fN, fO, fP, fQ, kn, fR, ko, kp, fS, fT, a3, O, kq, kr int32
	var P, ks, fU, kt, fV, ku, kv, B, fW, fX, kw, kx, cD, cE, fY, fZ int32
	var f0, f1, a4, f2, cF, f3, bG, f4, f5, f6, f7, ky, kz, kA, kB, kC int32
	var kD, cG, cH, kE, kF, kG, kH, f8, kI, kJ, f9, ga, a5, bH, cI, cJ int32
	var gb, gc, a6, a7, gd, ge, aa, gf, gg, a8, kK, cK, gh, ab, Q, kL int32
	var gi, kM, kN, kO, kP, kQ, cL, gj, cM, gk, kR, gl, cN, gm, kS, kT int32
	var cO, cP, kU, bI, gn, bJ, gp, gq, gr, bK, gs, gt, gu, gv, gw, gx int32
	var gy, kV, cQ, kW, a9, gz, gA, kX, kY, kZ, gB, C, k0, gC, k1, gD int32
	var k2, k3, D, gE, gF, k4, k5, cR, cS, gG, gH, gI, gJ, aA, gK, ac int32
	var gL, k6, ad, gM, c, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var k7, cT, k8, ba, gY, gZ, k9, la, lb, g0, E, lc, g1, ld, g2, le int32
	var lf, j, g3, g4, lg, g5, lh, g6, li, lj, aB, cU, lk, ll, cV, cW int32
	var g7, g8, g9, ha, bb, hb, aC, hc, k, hd, he, hf, hg, hh, hi, lm int32
	var ln, lo, lp, hj, hk, hl, hm, hn, lq, lr, R, ls, ho, lt, hp, lu int32
	var lv, F, hq, hr, lw, lx, cX, cY, hs, ht, hu, hv, aD, bL, hw, hx int32
	var hy, ly, ae, hz, bM, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var af, hL, hM, hN, bc, bd, be, hO, hP, hQ, G, H, I, J, hR, bN int32
	var hS, hT, hU, hV, bf, hW, hX, ag, ah, ai, aj, ak, hY, hZ, h0, h1 int32
	var h2, h3, h4, cZ, bg, bh, bi, bj, bk, h5, h6, aE, aF, aG, aH, aI int32
	var aJ, bl, bm, bn, bo, bp, bq, br, h7, h8, al, am, an, ao, ap, aq int32
	var h9, ia, aK, aL, aM, S, bs, ib, ic, id, c0, bO, bP, bQ, bR, ie int32
	var ig, d, e, ih, l, n, o, ii, ij, K, f, bS, ik, il, bT, im int32
	var in, bU, io, ip, bt, bV, lz, lA, lB, bW, iq, ir, bX, is, it, bY int32
	var iu, iv, iw, bu, bv int32
	var lC, lD int64
	_, _ = iC, lB
	c1 = 0
	ix = m.G0
	b = ix - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c2 = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lD
	if l3 == c1 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto j
	}
	if bw == 0 {
		goto Q
	}
	c3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bj
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto bk
	default:
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 11363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 21592
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bx+102398, b)
	a = m.M
k:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bX == 0 {
		goto r
	}
	is = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < is {
		goto r
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = it
	if it != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY == 0 {
		goto s
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iu {
		goto s
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iv
	if iv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
s:
	iw = m.G1
	Fn9284(m, iw+11354, 309, iw+2460)
	a = m.M
	bu = 0
	bv = b
l:
	m.G0 = bv + 128
	return bu
j:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bW == 0 {
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iq {
		goto k
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ir
	if ir != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV + 11363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV + 21592
	lz = m.G15
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, bV+102398, b+32)
	a = m.M
	goto j
bm:
	bt = as + 2
	goto h
bn:
	bt = as + 3
	goto h
bo:
	bt = l2 + b6
	goto h
m:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	iK = m.G5
	iL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[440])))
	if aN != iK {
		goto bp
	}
	iM = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[441])))
	iN = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, de, b9, iN)
	a = m.M
	if aO == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		p = aO
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
	p = aO
T:
	iR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iS = m.G28
	if iR == iS {
		goto br
	}
	aP = p
	au = 0
	dm = b + 84
	dn = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	bz = Fn9278(m, aP, dm, dn)
	a = m.M
	if au == 0 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	if bz == 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
V:
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		K = du
		f = b
		goto i
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	K = dw
	f = b
i:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bS == 0 {
		goto v
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ik {
		goto v
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = il
	if il != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bT == 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < im {
		goto w
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = in
	if in != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bU == 0 {
		bu = K
		bv = f
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < io {
		bu = K
		bv = f
		goto l
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ip
	if ip != 0 {
		bu = K
		bv = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	bu = K
	bv = f
	goto l
W:
	da = 3
	db = l2 & da
	if db == da {
		b8 = l2
		goto bt
	}
	b5 = b + 64 + l2<<2
	b6 = 0
bu:
	iF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iF == 0 {
		goto bo
	}
	b7 = b6 + 1
	if db^b7 != 3 {
		b5 = b5 + 4
		b6 = b7
		goto bu
	}
	b8 = l2 + b7
bt:
	if uint32(l2) < 3 {
		goto m
	}
	ar = b + 64 + b8<<2
	as = b8
bv:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if iG == 0 {
		bt = as
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if iH != 0 {
		goto bw
	}
	bt = as + 1
	goto h
bj:
	iD = m.G1
	iE = Fn9409(m, l3, c3, b+80, b+64, l2, bw, iD+11363)
	a = m.M
	if iE < 0 {
		goto j
	}
	goto W
Q:
	if l2 != 3 {
		goto bl
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c9 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	goto m
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	iy = m.G1
	iz = Fn9409(m, l3, c3, b+80, b+64, l2, bw, iy+11363)
	a = m.M
	if iz < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto W
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c5 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto R
bk:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c4 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	goto S
bw:
	iI = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if iI == 0 {
		goto bm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if iJ == 0 {
		goto bn
	}
	dc = as + 4
	if dc != 3 {
		ar = ar + 16
		as = dc
		goto bv
	}
	goto m
b:
	if n == 0 {
		K = l
		f = o
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		K = l
		f = o
		goto i
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		K = l
		f = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	K = l
	f = o
	goto i
a:
	ih = m.G1
	Fn9284(m, ih+11354, d, ih+2460)
	a = m.M
	l = 0
	n = e
	o = b
	goto b
u:
	d = 314
	e = 0
	goto a
bp:
	iT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[442])))
	iU = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, de, cc, iU)
	a = m.M
	if aQ == 0 {
		goto bD
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dx {
		q = aQ
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dx + 1
	q = aQ
X:
	iY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iZ = m.G28
	if iY == iZ {
		goto bE
	}
	aR = q
	av = 0
	dE = b + 84
	dF = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	bA = Fn9278(m, aR, dE, dF)
	a = m.M
	if av == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		goto Y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	cf = 0
	if bA != 0 {
		goto bG
	}
	d = 316
	e = cf
	goto a
bq:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bH
	}
	iO = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, dg, iP)
	a = m.M
	if iQ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dh = Fn9297(m, b9)
	a = m.M
	if dh == 0 {
		goto u
	}
	p = dh
	goto T
br:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	di = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < di {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = di + 1
bI:
	dj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dj + 1
bJ:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	aP = ca
	au = cb
	dm = b + 80
	dn = 2
	goto bs
aa:
	d = 316
	e = 0
	goto a
bD:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bK
	}
	iV = m.G17
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dy, iW)
	a = m.M
	if iX == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dz = Fn9297(m, cc)
	a = m.M
	if dz == 0 {
		goto aa
	}
	q = dz
	goto X
bE:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dA + 1
bL:
	dB = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dB + 1
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto ab
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aR = cd
	av = ce
	dE = b + 80
	dF = 2
	goto bF
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dK {
		goto ac
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dL
	if dL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ac:
	dM = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[440])))
	cg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[443])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i0, cg, i1)
	a = m.M
	if aS == 0 {
		goto bN
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dN {
		r = aS
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dN + 1
	r = aS
ad:
	i5 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[444])))
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if dR == 0 {
		goto bO
	}
	i7 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, r, dQ)
	a = m.M
	L = i7
bP:
	dS = 317
	bB = 0
	if L == bB {
		h3 = r
		h4 = dS
		goto ae
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	dV = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[440])))
	ch = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[443])))
	ja = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, i9, ch, ja)
	a = m.M
	if aT == 0 {
		goto bQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		s = aT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dW + 1
	s = aT
ag:
	je = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[445])))
	jf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if d0 == 0 {
		goto bR
	}
	jg = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, s, dZ)
	a = m.M
	T = jg
bS:
	if T != 0 {
		goto bT
	}
	d1 = 0
	bg = s
	bh = d1
	bi = L
	bj = d1
	bk = dS
ah:
	h5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h5 {
		aE = bh
		aF = bi
		aG = b
		aH = bj
		aI = bk
		aJ = bB
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h6
	if h6 != 0 {
		aE = bh
		aF = bi
		aG = b
		aH = bj
		aI = bk
		aJ = bB
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = bh
	aF = bi
	aG = b
	aH = bj
	aI = bk
	aJ = bB
n:
	if aF != 0 {
		goto bU
	}
	aK = aE
	aL = aG
	aM = aH
	S = aJ
	bs = aI
o:
	if S == 0 {
		goto y
	}
	ib = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ib {
		goto y
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ic
	if ic != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	id = m.G1
	Fn9284(m, id+11354, bs, id+2460)
	a = m.M
	c0 = 0
	if aM == c0 {
		l = c0
		n = aK
		o = aL
		goto b
	}
	bO = c0
	bP = aK
	bQ = aL
	bR = aM
bV:
	ie = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ie {
		l = bO
		n = bP
		o = bQ
		goto b
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ig
	if ig != 0 {
		l = bO
		n = bP
		o = bQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	l = bO
	n = bP
	o = bQ
	goto b
bN:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto ai
	}
	i2 = m.G17
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, dO, i3)
	a = m.M
	if i4 != 0 {
		goto bW
	}
	d = 317
	e = cf
	goto a
ai:
	dP = Fn9297(m, cg)
	a = m.M
	if dP != 0 {
		r = dP
		goto ad
	}
	d = 317
	e = cf
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bO:
	i8 = m.Env.PyObject_GetAttr(m, r, dQ)
	a = m.M
	L = i8
	goto bP
p:
	if an == 0 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h9 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ia
	if ia != 0 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aK = al
	aL = am
	aM = ao
	S = ap
	bs = aq
	goto o
z:
	h7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h7 {
		al = bl
		am = bn
		an = bo
		ao = bp
		ap = bq
		aq = br
		goto p
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h8
	if h8 != 0 {
		al = bl
		am = bn
		an = bo
		ao = bp
		ap = bq
		aq = br
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	al = bl
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto p
ae:
	cZ = 0
	bg = h3
	bh = cZ
	bi = cZ
	bj = cZ
	bk = h4
	goto ah
aj:
	h2 = 0
	bl = h2
	bm = L
	bn = b
	bo = hZ
	bp = h2
	bq = h0
	br = h1
	goto z
ak:
	hY = 0
	hZ = hY
	h0 = hY
	h1 = 317
	goto aj
bQ:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bX
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, dX, jc)
	a = m.M
	if jd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dY = Fn9297(m, ch)
	a = m.M
	if dY == 0 {
		goto ak
	}
	s = dY
	goto ag
bR:
	jh = m.Env.PyObject_GetAttr(m, s, dZ)
	a = m.M
	T = jh
	goto bS
bT:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	d4 = 0
	d5 = m.Env.PySequence_Contains(m, T, L)
	a = m.M
	if !(d4 <= d5) {
		hZ = T
		h0 = d4
		h1 = 317
		goto aj
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto am
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	ji = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[440])))
	if d5 != 1 {
		goto bY
	}
	jj = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[443])))
	jk = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ci, jk)
	a = m.M
	if aU == 0 {
		goto bZ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		t = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eb + 1
	t = aU
ao:
	jo = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[444])))
	jp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ef == 0 {
		goto b0
	}
	jq = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, t, ee)
	a = m.M
	u = jq
b1:
	if u != 0 {
		goto b2
	}
	h3 = t
	h4 = 318
	goto ae
ap:
	d = 318
	e = 0
	goto a
aq:
	d = 322
	e = 0
	goto a
c:
	if ag != 0 {
		bg = ag
		bh = ah
		bi = ai
		bj = aj
		bk = ak
		goto ah
	}
	aE = ah
	aF = ai
	aG = b
	aH = aj
	aI = ak
	aJ = 0
	goto n
d:
	hR = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = bD
	if bN == 0 {
		goto A
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hU {
		goto B
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hV
	if hV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bf = 0
	if i == bf {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hW {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hX
	if hX != 0 {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ag = G
	ah = bf
	ai = H
	aj = I
	ak = J
	goto c
C:
	hQ = 0
	G = hQ
	H = cK
	I = hQ
	J = gh
	goto d
ar:
	d = 335
	e = 0
	goto a
D:
	hO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hO {
		d = bc
		e = bd
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hP
	if hP != 0 {
		d = bc
		e = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	d = bc
	e = bd
	goto a
e:
	hL = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < hM {
		l = hL
		n = af
		o = b
		goto b
	}
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM + 1
	l = hN
	n = af
	o = b
	goto b
as:
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	af = hJ
	goto e
bY:
	jw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[446])))
	jx = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ea, cm, jx)
	a = m.M
	if aV == 0 {
		goto b3
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eC < 1073741824 {
		goto b4
	}
	jy = m.G5
	if aV != jy {
		goto E
	}
f:
	gy = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[440])))
	cQ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[443])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if a9 == 0 {
		goto b5
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gz {
		C = a9
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gz + 1
	C = a9
at:
	k0 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[447])))
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if gD == 0 {
		goto b6
	}
	k2 = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, C, gC)
	a = m.M
	D = k2
b7:
	if D != 0 {
		goto b8
	}
	bc = 335
	bd = 0
	be = C
	goto D
bZ:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b9
	}
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, ec, jm)
	a = m.M
	if jn == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ed = Fn9297(m, ci)
	a = m.M
	if ed == 0 {
		goto ap
	}
	t = ed
	goto ao
b0:
	jr = m.Env.PyObject_GetAttr(m, t, ee)
	a = m.M
	u = jr
	goto b1
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	js = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jt = m.G28
	if js == jt {
		goto ca
	}
	aw = u
	U = 0
	em = b + 80 | 4
	en = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	ju = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	eo = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jv
	V = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[449])))
	if V != 0 {
		goto cc
	}
	ex = U
	ey = aw
cd:
	ez = 0
	aE = ez
	aF = ex
	aG = b
	aH = ez
	aI = 318
	aJ = ey
	goto n
ca:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ei {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ei + 1
ce:
	ej = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ej {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ej + 1
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto av
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	aw = cj
	U = ck
	em = b + 80
	en = 3
	goto cb
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eA {
		af = 0
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eB
	cl = 0
	if eB == cl {
		hJ = cl
		hK = bC
		goto as
	}
	af = cl
	goto e
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ep + 1
ch:
	bC = m.Env.PyObject_Vectorcall(m, aw, em, en, V)
	a = m.M
	if U == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < es {
		goto aw
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = et
	if et != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eu {
		goto ax
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ev
	if ev != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	if bC != 0 {
		goto cg
	}
	ew = 0
	ex = ew
	ey = ew
	goto cd
E:
	cp = b + 84
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cq = jF
ci:
	W = *(*int32)(unsafe.Add(a, uint32(cq)))
	if W == 0 {
		goto cj
	}
	jG = m.G5
	if W != jG {
		goto ck
	}
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eG != 0 {
		cq = eG
		goto ci
	}
	cr = 0
	bD = cr
	h = cr
	i = cr
cl:
	eJ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[440])))
	ct = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[443])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ct, jJ)
	a = m.M
	if aX == 0 {
		goto cm
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		v = aX
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK + 1
	v = aX
ay:
	jN = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[450])))
	jO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eO == 0 {
		goto cn
	}
	jP = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, v, eN)
	a = m.M
	g = jP
co:
	if g != 0 {
		goto cp
	}
	eP = 0
	bH = v
	cI = eP
	cJ = eP
cq:
	gb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gb {
		goto az
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gc
	if gc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
az:
	if cI == 0 {
		aa = cJ
		goto G
	}
	a6 = cI
	a7 = cJ
aA:
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gd {
		aa = a7
		goto G
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge
	if ge != 0 {
		aa = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aa = a7
G:
	if aa == 0 {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	kK = m.G55
	cK = 0
	gh = 324
	if a8 == cK {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(kK)))
	if ab != Q {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = 0
	bJ = a8
cs:
	gp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gp {
		goto H
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gq
	if gq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	gr = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bD
	if bK == 0 {
		goto I
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gs {
		goto I
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gt
	if gt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto J
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gw {
		goto f
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gx
	if gx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aB:
	if 1073741823 < co {
		goto aC
	}
	eF = co + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eF
	if eF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	jD = m.G5
	if aW != jD {
		goto E
	}
	goto f
b3:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto ct
	}
	jz = m.G17
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, eE, jA)
	a = m.M
	if jB == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	cn = Fn9297(m, cm)
	a = m.M
	if cn == 0 {
		goto aq
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cn)))
	aW = cn
	co = jC
	goto aB
b4:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eD
	aW = aV
	co = eD
	goto aB
aC:
	jE = m.G5
	if aW == jE {
		goto f
	}
	goto E
ck:
	eH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eH {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eH + 1
cu:
	cs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eI {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eI + 1
cv:
	jH = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	bD = W
	h = cs
	i = jH
	goto cl
cm:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto cw
	}
	jK = m.G17
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eL, jL)
	a = m.M
	if jM == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eM = Fn9297(m, ct)
	a = m.M
	if eM == 0 {
		goto g
	}
	v = eM
	goto ay
cn:
	jQ = m.Env.PyObject_GetAttr(m, v, eN)
	a = m.M
	g = jQ
	goto co
cp:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	eS = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[440])))
	cu = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[446])))
	jS = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cu, jS)
	a = m.M
	if aY == 0 {
		goto cx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eT {
		X = aY
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT + 1
	X = aY
aE:
	jW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jX = m.G28
	if jW == jX {
		goto cy
	}
	ax = g
	e0 = b + 80 | 4
	Y = 0
	e1 = -2147483646
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	jY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[451])))
	if Z == 0 {
		bH = X
		cI = ax
		cJ = Y
		goto cq
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e2 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2 + 1
cA:
	w = m.Env.PyObject_Vectorcall(m, ax, e0, e1, Z)
	a = m.M
	if Y == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e9 {
		goto aH
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	if fa != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	if w == 0 {
		goto g
	}
	fb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[440])))
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[443])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cx, j0)
	a = m.M
	if aZ == 0 {
		goto cB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		x = aZ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc + 1
	x = aZ
aI:
	j4 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[444])))
	j5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fg == 0 {
		goto cC
	}
	j6 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, x, ff)
	a = m.M
	y = j6
cD:
	if y == 0 {
		fT = x
		goto aJ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j9 = m.G28
	if j8 == j9 {
		goto cE
	}
	ay = 0
	a0 = y
	fn = -2147483646
	fo = cp
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kb
	bE = Fn9278(m, a0, fo, fn)
	a = m.M
	if ay == 0 {
		goto L
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	fr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fr {
		goto aL
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fs
	if fs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aL:
	if bE == 0 {
		goto M
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	fv = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[440])))
	cA = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[443])))
	kd = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cA, kd)
	a = m.M
	if a1 == 0 {
		goto cG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fw {
		z = a1
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw + 1
	z = a1
aN:
	kh = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[452])))
	ki = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fA == 0 {
		goto cH
	}
	kj = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, z, fz)
	a = m.M
	A = kj
cI:
	fB = 331
	if A != 0 {
		goto cJ
	}
	G = 0
	H = z
	I = w
	J = fB
	goto d
cx:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aO
	}
	jT = m.G17
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eU, jU)
	a = m.M
	if jV != 0 {
		goto cK
	}
	a6 = g
	a7 = 0
	goto aA
aO:
	eV = Fn9297(m, cu)
	a = m.M
	if eV != 0 {
		X = eV
		goto aE
	}
	a6 = g
	a7 = 0
	goto aA
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cy:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eW + 1
cL:
	eX = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eX {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eX + 1
cM:
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	ax = cv
	e0 = b + 80
	Y = cw
	e1 = 3
	goto cz
aJ:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9259(m, fT)
	a = m.M
	Fn9430(m, a3, b+112, b+108, b+104)
	a = m.M
	Fn9285(m, a3, b+124, b+120, b+116)
	a = m.M
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[443])))
	P = Fn9276(m, kr)
	a = m.M
	if P == O {
		cH = O
		goto aQ
	}
	ks = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[452])))
	kt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fV == 0 {
		goto cN
	}
	ku = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, P, fU)
	a = m.M
	B = ku
cO:
	if B != 0 {
		goto cP
	}
	cH = P
aQ:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9286(m, a3, kE, kF, kG)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9259(m, kH)
	a = m.M
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f8
	kI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9259(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f8
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9259(m, kJ)
	a = m.M
	f9 = cH
	ga = 331
cQ:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	G = f9
	H = a5
	I = w
	J = ga
	goto d
M:
	fT = 0
	goto aJ
cB:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto cR
	}
	j1 = m.G17
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fd, j2)
	a = m.M
	if j3 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	fe = Fn9297(m, cx)
	a = m.M
	if fe == 0 {
		goto M
	}
	x = fe
	goto aI
cC:
	j7 = m.Env.PyObject_GetAttr(m, x, ff)
	a = m.M
	y = j7
	goto cD
cE:
	cy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fj {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fj + 1
cS:
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fk {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fk + 1
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fl {
		goto aR
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fm
	if fm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	ay = cz
	a0 = cy
	fn = 3
	fo = b + 80
	goto cF
aS:
	fS = 0
	G = fS
	H = fS
	I = w
	J = 331
	goto d
cG:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto cU
	}
	ke = m.G17
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, fx, kf)
	a = m.M
	if kg == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	fy = Fn9297(m, cA)
	a = m.M
	if fy == 0 {
		goto aS
	}
	z = fy
	goto aN
cH:
	kk = m.Env.PyObject_GetAttr(m, z, fz)
	a = m.M
	A = kk
	goto cI
cJ:
	fC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aT:
	kl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	km = m.G28
	if kl == km {
		goto cV
	}
	a2 = A
	az = 0
	fI = -2147483647
	fJ = cp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bF = Fn9278(m, a2, fJ, fI)
	a = m.M
	if az == 0 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto aU
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fN
	if fN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aU:
	if bF != 0 {
		goto cX
	}
	fO = 0
	G = fO
	H = fO
	I = w
	J = fB
	goto d
cV:
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fE {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fE + 1
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fF + 1
cZ:
	fG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	a2 = cB
	az = cC
	fI = 2
	fJ = b + 80
	goto cW
cX:
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto aW
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aW:
	kn = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < fR {
		goto c0
	}
	ko = m.G5
	*(*int32)(unsafe.Add(a, uint32(ko))) = fR + 1
c0:
	Fn9286(m, N, h, bD, i)
	a = m.M
	kp = m.G5
	bO = kp
	bP = 0
	bQ = b
	bR = w
	goto bV
cN:
	kv = m.Env.PyObject_GetAttr(m, P, fU)
	a = m.M
	B = kv
	goto cO
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	kw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kx = m.G28
	if kw == kx {
		goto c1
	}
	a4 = B
	f2 = -2147483647
	cF = 0
	f3 = cp
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	bG = Fn9278(m, a4, f3, f2)
	a = m.M
	Fn9259(m, cF)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	if bG != 0 {
		goto c3
	}
	cH = 0
	goto aQ
c1:
	cD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fY + 1
c4:
	fZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fZ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fZ + 1
c5:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	a4 = cD
	f2 = 2
	cF = cE
	f3 = b + 80
	goto c2
c3:
	f6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a0:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9286(m, a3, ky, kz, kA)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9319(m, a3, kB, kC, kD)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cG
	f9 = cG
	ga = 329
	goto cQ
cr:
	kL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kL)+84))
	if gi&67108864 == 0 {
		goto c6
	}
	kM = Fn9302(m, ab, Q)
	a = m.M
	cO = kM
a1:
	cP = 0
	if cO == cP {
		G = cP
		H = cK
		I = cP
		J = gh
		goto d
	}
	kU = *(*int32)(unsafe.Add(a, uint32(N)+88))
	bI = kU
a2:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = gn
	if bI == gn {
		goto H
	}
	bJ = bI
	goto cs
c6:
	kN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+84))
	if -1 < kO {
		goto q
	}
	if -1 < gi {
		goto q
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if kP&1073741824 == 0 {
		goto q
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if kQ&64 == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cL == 0 {
		goto c7
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if gj < 1 {
		goto C
	}
	cM = cL + 16
	gk = gj
c8:
	kR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if kR == Q {
		bI = a8
		goto a2
	}
	gl = gk + -1
	if gl == 0 {
		goto C
	}
	cM = cM + 4
	gk = gl
	goto c8
q:
	kT = m.Env.PyErr_GivenExceptionMatches(m, ab, Q)
	a = m.M
	cO = kT
	goto a1
c7:
	cN = ab
c9:
	if cN == 0 {
		goto da
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	if gm != Q {
		cN = gm
		goto c9
	}
	bI = a8
	goto a2
da:
	kS = m.G20
	cO = base.B2i32(Q == kS)
	goto a1
b5:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto db
	}
	kX = m.G17
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, gA, kY)
	a = m.M
	if kZ == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	gB = Fn9297(m, cQ)
	a = m.M
	if gB == 0 {
		goto ar
	}
	C = gB
	goto at
b6:
	k3 = m.Env.PyObject_GetAttr(m, C, gC)
	a = m.M
	D = k3
	goto b7
b8:
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto a3
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a3:
	k4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k5 = m.G28
	if k4 == k5 {
		goto dc
	}
	aA = D
	gK = b + 84
	ac = 0
	gL = -2147483647
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	k6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[451])))
	if ad == 0 {
		gU = aA
		gV = ac
		goto de
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM + 1
df:
	c = m.Env.PyObject_Vectorcall(m, aA, gK, gL, ad)
	a = m.M
	if ac == 0 {
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gN {
		goto O
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gO
	if gO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	gP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	gR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gR {
		goto a5
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gS
	if gS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	if c != 0 {
		goto dg
	}
	gT = 0
	gU = gT
	gV = gT
de:
	gW = 0
	ag = gU
	ah = gW
	ai = gV
	aj = gW
	ak = 335
	goto c
dc:
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gG + 1
dh:
	gH = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gH + 1
di:
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	aA = cR
	gK = b + 80
	ac = cS
	gL = 2
	goto dd
dg:
	gX = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[440])))
	cT = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[453])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cT, k8)
	a = m.M
	if ba == 0 {
		goto dj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		E = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
	E = ba
a7:
	lc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[454])))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if g2 == 0 {
		goto dk
	}
	le = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, E, g1)
	a = m.M
	j = le
dl:
	if j != 0 {
		goto dm
	}
	bc = 336
	bd = c
	be = E
	goto D
dj:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto a8
	}
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gZ, la)
	a = m.M
	if lb != 0 {
		goto dn
	}
	d = 336
	e = c
	goto a
a8:
	g0 = Fn9297(m, cT)
	a = m.M
	if g0 != 0 {
		E = g0
		goto a7
	}
	d = 336
	e = c
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dk:
	lf = m.Env.PyObject_GetAttr(m, E, g1)
	a = m.M
	j = lf
	goto dl
dm:
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a9:
	lg = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[455])))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if g6 == 0 {
		goto do
	}
	li = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, c, g5)
	a = m.M
	aB = li
dp:
	if aB != 0 {
		goto dq
	}
	cU = 0
	bl = c
	bm = j
	bn = b
	bo = cU
	bp = cU
	bq = cU
	br = 336
	goto z
do:
	lj = m.Env.PyObject_GetAttr(m, c, g5)
	a = m.M
	aB = lj
	goto dp
dq:
	lk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ll = m.G28
	if lk == ll {
		goto dr
	}
	bb = j
	hb = b + 84
	aC = 0
	hc = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	k = Fn9278(m, bb, hb, hc)
	a = m.M
	if aC == 0 {
		goto P
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hd {
		goto P
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = he
	if he != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hf {
		goto ba
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hg
	if hg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	hh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hh {
		goto bb
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hi
	if hi != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if k != 0 {
		goto dt
	}
	d = 336
	e = c
	goto a
dr:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g7 + 1
du:
	g8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g8 + 1
dv:
	g9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g9 {
		goto bc
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ha
	if ha != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bc:
	bb = cV
	hb = b + 80
	aC = cW
	hc = 2
	goto ds
dt:
	lm = m.G23
	if k == lm {
		goto bd
	}
	ln = m.G24
	if k == ln {
		goto bd
	}
	lo = m.G5
	if k != lo {
		goto dw
	}
bd:
	lp = m.G23
	hl = base.B2i32(k == lp)
dx:
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hm {
		goto be
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	if hn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	if hl != 0 {
		af = c
		goto e
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[443])))
	R = Fn9276(m, lr)
	a = m.M
	if R != 0 {
		goto dy
	}
	d = 337
	e = c
	goto a
dw:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hj <= hk {
		hl = hk
		goto dx
	}
	al = c
	am = b
	an = k
	ao = 0
	ap = hj
	aq = 336
	goto p
dy:
	ls = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[444])))
	lt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if hp == 0 {
		goto dz
	}
	lu = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, R, ho)
	a = m.M
	F = lu
dA:
	if F != 0 {
		goto dB
	}
	bc = 337
	bd = c
	be = R
	goto D
dz:
	lv = m.Env.PyObject_GetAttr(m, R, ho)
	a = m.M
	F = lv
	goto dA
dB:
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hq {
		goto bf
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hr
	if hr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	lw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lx = m.G28
	if lw == lx {
		goto dC
	}
	aD = F
	bL = 0
	hw = b + 80 | 4
	hx = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	hy = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ly
	ae = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[451])))
	if ae == 0 {
		hF = aD
		hG = bL
		goto dE
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hz + 1
dF:
	bM = m.Env.PyObject_Vectorcall(m, aD, hw, hx, ae)
	a = m.M
	Fn9259(m, bL)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto bg
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hB
	if hB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hC {
		goto bh
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hD
	if hD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bh:
	if bM != 0 {
		goto dG
	}
	hE = 0
	hF = hE
	hG = hE
dE:
	ag = hF
	ah = c
	ai = hG
	aj = 0
	ak = 337
	goto c
dC:
	cX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hs {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hs + 1
dH:
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dI:
	hu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hu {
		goto bi
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hv
	if hv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	aD = cX
	bL = cY
	hw = b + 80
	hx = 3
	goto dD
dG:
	hH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hH {
		af = c
		goto e
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hI
	if hI != 0 {
		af = c
		goto e
	}
	hJ = c
	hK = bM
	goto as
bU:
	bl = aE
	bm = aF
	bn = aG
	bo = 0
	bp = aH
	bq = aJ
	br = aI
	goto z
}
