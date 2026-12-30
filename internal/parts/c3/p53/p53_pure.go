//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p52"
	"unsafe"
)

func Fn2718(m *base.Module) int32 {
	a := m.M
	var bX, b, aA, bY, aB, T, bZ, b0, b1, b2, b3, b4, aC, H, b5, b6 int32
	var b7, b8, b9, ca, cb, aD, an, cc, cd, ce, aE, ao, cf, cg, ch, aF int32
	var ap, ci, cj, ck, aG, U, cl, cm, cn, co, cp, cq, aH, aj, cr, cs int32
	var ct, cu, aI, ac, cv, cw, cx, cy, cz, aJ, s, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, aK, o, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, aL, i, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, aM, t, c8, c9, da, db, dc, dd, de, df, dg, dh, aN, h, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aO, I, dw int32
	var dx, dy, dz, dA, dB, dC, aP, u, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, aQ, p, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, aR, j int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, aS, q, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aT, ad, el, em, en, eo int32
	var ep, aU, aV, eq, aW, A, er, es, et, eu, ev, ew, ex, ey, ez, aX int32
	var ak, eA, eB, eC, eD, aY, aq, eE, eF, eG, aZ, V, eH, eI, eJ, eK int32
	var eL, eM, a0, W, eN, eO, eP, eQ, eR, eS, a1, ar, eT, eU, eV, a2 int32
	var B, eW, eX, eY, eZ, e0, e1, e2, e3, e4, a3, X, e5, e6, e7, e8 int32
	var e9, fa, a4, E, fb, fc, fd, fe, ff, fg, fh, fi, a5, v, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, a6, J, ft, fu, fv, fw, fx, fy int32
	var fz, a7, w, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, a8, K, fK int32
	var fL, fM, fN, fO, fP, fQ, a9, as, fR, fS, fT, ba, Y, fU, fV, fW int32
	var fX, fY, fZ, bb, L, f0, f1, f2, f3, f4, f5, f6, bc, Z, f7, f8 int32
	var f9, ga, gb, gc, bd, x, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var be, aa, gn, gp, gq, gr, gs, gt, bf, y, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, bg, r, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, bh, ae, gP, gQ, gR, gS, gT, bi, N, gU, gV, gW, gX, gY, gZ int32
	var g0, bj, ab, g1, g2, g3, g4, g5, g6, bk, O, g7, g8, g9, ha, hb int32
	var hc, bl, k, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, bm, P int32
	var ho, hp, hq, hr, hs, ht, bn, l, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, bo, f, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, bp, z, hV, hW, hX, hY, hZ, h0, h1, h2, bq int32
	var C, h3, h4, h5, h6, h7, h8, h9, ia, ib, br, g, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, bs, af, is, it, iu int32
	var iv, iw, bt, Q, ix, iy, iz, iA, iB, iC, iD, bu, al, iE, iF, iG int32
	var iH, bv, D, iI, iJ, iK, iL, iM, iN, iO, iP, bw, F, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, bx, R, iY, iZ, i0, i1, i2, i3, by, G, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, bz, ag, jc, jd, je, jf, jg, bA, n int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, bB, at, jt, ju int32
	var jv, bC, ah, jw, jx, jy, jz, jA, bD, av, jB, jC, bE, bF, bG, au int32
	var jD, jE, jF, bH, aw, jG, jH, bI, e, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, bJ, am, j8, j9, ka, kb, bK, kc, kd, bL, bM, bN, ax int32
	var bO, S, ke, kf, kg, kh, ki, kj, kk, bP, ay, kl, km, bQ, az, kn int32
	var bR, d, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, bS, ai, ll int32
	var lm, ln, lo, lp, bT, c, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0, l1, l2, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, bU, bV int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, bW, nk int64
	bX = m.G0
	b = bX - 448
	m.G0 = b
	aA = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1]))) = aB
	if aB == 0 {
		goto a
	}
	T = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	aC = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))) = aC
	if aC == 0 {
		goto a
	}
	H = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	aD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = aD
	if aD == 0 {
		goto a
	}
	an = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[11]))) = aE
	if aE == 0 {
		goto a
	}
	ao = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[13]))) = aF
	if aF == 0 {
		goto a
	}
	ap = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))) = aG
	if aG == 0 {
		goto a
	}
	U = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	aH = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = aH
	if aH == 0 {
		goto a
	}
	aj = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	aI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	aJ = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24]))) = aJ
	if aJ == 0 {
		goto a
	}
	s = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	aK = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = aK
	if aK == 0 {
		goto a
	}
	o = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	aL = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = aL
	if aL == 0 {
		goto a
	}
	i = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	aM = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	aN = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36]))) = aN
	if aN == 0 {
		goto a
	}
	h = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	aO = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))) = aO
	if aO == 0 {
		goto a
	}
	I = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	aP = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47]))) = aP
	if aP == 0 {
		goto a
	}
	u = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI
	m2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m2
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dL
	aQ = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	aR = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52]))) = aR
	if aR == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	aS = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = aS
	if aS == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ek
	aT = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55]))) = aT
	if aT == 0 {
		goto a
	}
	ad = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	aU = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57]))) = aU
	if aU == 0 {
		goto a
	}
	aV = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	aW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	es = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	aX = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))) = aX
	if aX == 0 {
		goto a
	}
	ak = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eD
	aY = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64]))) = aY
	if aY == 0 {
		goto a
	}
	aq = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	aZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65]))) = aZ
	if aZ == 0 {
		goto a
	}
	V = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	a0 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[67]))) = a0
	if a0 == 0 {
		goto a
	}
	W = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	a1 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69]))) = a1
	if a1 == 0 {
		goto a
	}
	ar = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	a2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[72]))) = a2
	if a2 == 0 {
		goto a
	}
	B = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e4
	a3 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = a3
	if a3 == 0 {
		goto a
	}
	X = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fa
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77]))) = a4
	if a4 == 0 {
		goto a
	}
	E = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fi
	a5 = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = a5
	if a5 == 0 {
		goto a
	}
	v = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fs
	a6 = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79]))) = a6
	if a6 == 0 {
		goto a
	}
	J = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	a7 = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80]))) = a7
	if a7 == 0 {
		goto a
	}
	w = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	a8 = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fQ
	a9 = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85]))) = a9
	if a9 == 0 {
		goto a
	}
	as = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	ba = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87]))) = ba
	if ba == 0 {
		goto a
	}
	Y = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	bb = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88]))) = bb
	if bb == 0 {
		goto a
	}
	L = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f6
	bc = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89]))) = bc
	if bc == 0 {
		goto a
	}
	Z = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gc
	bd = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[90]))) = bd
	if bd == 0 {
		goto a
	}
	x = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gm
	be = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95]))) = be
	if be == 0 {
		goto a
	}
	aa = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt
	bf = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96]))) = bf
	if bf == 0 {
		goto a
	}
	y = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gD
	bg = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103]))) = bg
	if bg == 0 {
		goto a
	}
	r = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	bh = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = bh
	if bh == 0 {
		goto a
	}
	ae = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	bi = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[108]))) = bi
	if bi == 0 {
		goto a
	}
	N = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g0
	bj = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111]))) = bj
	if bj == 0 {
		goto a
	}
	ab = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g6
	bk = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hb
	m3 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = m3
	hc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hc
	bl = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[119]))) = bl
	if bl == 0 {
		goto a
	}
	k = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hd
	he = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = he
	m4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m4
	hf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hn
	bm = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = bm
	if bm == 0 {
		goto a
	}
	P = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hr
	m5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m5
	hs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ht
	bn = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128]))) = bn
	if bn == 0 {
		goto a
	}
	l = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hF
	bo = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = bo
	if bo == 0 {
		goto a
	}
	f = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	bp = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hY
	m6 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m6
	hZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hZ
	m7 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = m7
	h0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h2
	bq = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141]))) = bq
	if bq == 0 {
		goto a
	}
	C = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ib
	br = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144]))) = br
	if br == 0 {
		goto a
	}
	g = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	bs = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = bs
	if bs == 0 {
		goto a
	}
	af = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = is
	it = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iw
	bt = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148]))) = bt
	if bt == 0 {
		goto a
	}
	Q = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iD
	bu = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[149]))) = bu
	if bu == 0 {
		goto a
	}
	al = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iH
	bv = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150]))) = bv
	if bv == 0 {
		goto a
	}
	D = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iM
	m8 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = m8
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iP
	bw = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156]))) = bw
	if bw == 0 {
		goto a
	}
	F = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iX
	bx = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[157]))) = bx
	if bx == 0 {
		goto a
	}
	R = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iZ
	m9 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m9
	i0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i3
	by = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158]))) = by
	if by == 0 {
		goto a
	}
	G = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jb
	bz = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159]))) = bz
	if bz == 0 {
		goto a
	}
	ag = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jg
	bA = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = js
	bB = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167]))) = bB
	if bB == 0 {
		goto a
	}
	at = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jv
	bC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169]))) = bC
	if bC == 0 {
		goto a
	}
	ah = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jA
	bD = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[171]))) = bD
	if bD == 0 {
		goto a
	}
	av = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	bE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[174]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	na = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b))) = na
	bG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[175]))) = bG
	if bG == 0 {
		goto a
	}
	au = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jF
	bH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179]))) = bH
	if bH == 0 {
		goto a
	}
	aw = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[182]))) = bI
	if bI == 0 {
		goto a
	}
	e = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j7
	bJ = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = bJ
	if bJ == 0 {
		goto a
	}
	am = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kb
	bK = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[213]))) = bK
	if bK == 0 {
		goto a
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	kd = m.G1
	bL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[214]))) = bL
	if bL == 0 {
		goto a
	}
	bM = m.G1
	nb = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nb
	bN = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[216]))) = bN
	if bN == 0 {
		goto a
	}
	ax = m.G1
	nc = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nd
	bO = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[219]))) = bO
	if bO == 0 {
		goto a
	}
	S = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kk
	bP = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[221]))) = bP
	if bP == 0 {
		goto a
	}
	ay = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = km
	bQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[224]))) = bQ
	if bQ == 0 {
		goto a
	}
	az = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kn
	ne = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ne
	bR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[227]))) = bR
	if bR == 0 {
		goto a
	}
	d = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lk
	bS = m.Env.PyTuple_FromArray(m, b, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260]))) = bS
	if bS == 0 {
		goto a
	}
	ai = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lp
	bT = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[266]))) = bT
	if bT == 0 {
		goto a
	}
	c = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lw
	nf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = nf
	lx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lI
	ng = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ng
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lK
	nh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ni
	lL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lL
	nj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	bW = 32
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(nj, bW)
	nk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(nk, bW)
	lM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = md
	me = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = m1
	bU = m.Env.PyTuple_FromArray(m, b, int32(112))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370]))) = bU
	if bU != 0 {
		bV = 0
		goto b
	}
a:
	bV = -1
b:
	m.G0 = b + 448
	return bV
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, hB, b, cF, bz, bA, cG, bB, cH, bC, cI, hC, cJ, hD, cK, hE int32
	var cL, hF, cM, bD, cN, hG, aY, cO, bE, hH, aZ, hI, hJ, hK, a0, cP int32
	var cQ, a1, cR, cS, a2, cT, bF, bG, bH, cU, hL, cV, hM, cW, bI, hN int32
	var a3, cX, g, c, a4, bJ, cY, hO, cZ, ae, hP, c0, c1, c2, hQ, hR int32
	var hS, a5, c3, c4, a6, c5, c6, c7, c8, hT, hU, hV, hW, c9, hX, da int32
	var bK, hY, db, dc, dd, hZ, h0, de, bL, df, dg, h1, dh, h2, di, dj int32
	var bM, dk, dl, e, h3, h4, h5, h6, dm, dn, do, h7, h8, h9, ia, dp int32
	var ib, dq, bN, dr, af, h, ao, ic, id, bO, bP, ie, ig, ih, ii, ap int32
	var bQ, ds, ij, dt, ik, il, im, du, in, io, ip, iq, a7, ir, is, aq int32
	var dv, dw, bR, it, bS, dx, iu, iv, a8, dy, dz, iw, dA, ix, ag, iy int32
	var iz, iA, iB, iC, dB, dC, dD, a9, bT, iD, iE, iF, dE, dF, iG, iH int32
	var l, ba, dG, dH, dI, bb, dJ, iI, iJ, dK, dL, dM, bc, iK, dN, iL int32
	var bU, bd, be, bf, dO, bg, bh, ar, n, D, d, S, iM, iN, dP, iO int32
	var bV, dQ, bW, dR, dS, bX, bi, bY, dT, iP, iQ, iR, dU, dV, bZ, dW int32
	var dX, k, iS, iT, iU, dY, iV, dZ, d0, d1, iW, d2, d3, iX, iY, d4 int32
	var iZ, d5, d6, i0, i1, d7, d8, i2, d9, i3, ea, i4, eb, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, ec, je, T, ed, i, b0, ee, ef, eg, eh int32
	var jf, ei, ej, jg, jh, ji, jj, ek, jk, el, b1, em, jl, b2, en, jm int32
	var jn, U, eo, ep, b3, b4, f, eq, er, es, et, jo, jp, eu, b5, ev int32
	var ew, ex, jq, jr, js, jt, ju, jv, jw, jx, G, jy, jz, o, ey, jA int32
	var ez, jB, eA, eB, eC, jC, eD, eE, jD, eF, jE, eG, eH, jF, eI, eJ int32
	var jG, eK, jH, eL, jI, eM, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, eN int32
	var jS, jT, ah, eO, b6, bj, as, p, b7, eP, eQ, jU, jV, jW, j, jX int32
	var eR, jY, eS, eT, eU, jZ, eV, eW, j0, j1, eX, j2, eY, eZ, j3, j4 int32
	var e0, e1, j5, e2, j6, e3, j7, e4, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, e5, kh, H, e6, b8, e7, e8, e9, fa, ki, bk, bl, fb, b9, fc int32
	var kj, kk, kl, fd, km, ca, kn, at, fe, ko, kp, cb, ff, kq, kr, I int32
	var ks, cc, kt, ku, kv, kw, cd, kx, ky, fg, fh, kz, kA, kB, fi, bm int32
	var fj, fk, fl, kC, ce, au, fm, kD, kE, av, kF, cf, V, kG, fn, cg int32
	var fo, ch, fp, kH, W, u, v, fq, kI, kJ, J, kK, kL, kM, K, fr int32
	var kN, kO, kP, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var X, aw, fF, fG, fH, fI, kQ, ai, Y, L, kR, fJ, kS, kT, kU, kV int32
	var kW, ci, fK, fL, cj, kX, fM, ck, fN, kY, kZ, k0, k1, fO, fP, fQ int32
	var cl, cm, k2, k3, k4, k5, aj, fR, bn, fS, fT, fU, fV, bo, k6, cn int32
	var k7, Z, k8, k9, ak, fW, la, lb, lc, fX, fY, fZ, f0, ld, f1, le int32
	var lf, aa, co, cp, cq, f2, bp, f3, f4, f5, f6, f7, f8, f9, ax, ay int32
	var az, aA, aB, lg, lh, ga, cr, li, lj, cs, gb, gc, gd, ge, ab, gf int32
	var gg, lk, gh, ll, ct, lm, aC, gi, gj, ln, lo, lp, gk, E, lq, lr int32
	var cu, cv, gl, gm, gn, gp, gq, al, aD, gr, w, gs, gt, gu, gv, cw int32
	var gw, cx, ls, lt, am, gx, cy, gy, gz, gA, cz, aE, gB, gC, cA, aF int32
	var lu, lv, aG, gD, gE, gF, gG, gH, gI, an, gJ, gK, gL, N, F, O int32
	var gM, ac, lw, lx, ly, gN, gO, gP, bq, cB, lz, lA, lB, gQ, gR, lC int32
	var lD, q, gS, gT, gU, gV, gW, lE, lF, gX, aH, gY, cC, gZ, g0, g1 int32
	var g2, g3, g4, g5, lG, g6, lH, g7, lI, lJ, lK, lL, g8, g9, ha, hb int32
	var hc, hd, aI, aJ, aK, aL, aM, br, bs, cD, r, s, t, cE, x, y int32
	var z, A, B, C, bt, he, hf, aN, ad, aO, P, Q, aP, aQ, bu, hg int32
	var hh, bv, hi, hj, hk, hl, hm, hn, ho, aR, aS, R, aT, aU, hp, hq int32
	var hr, hs, ht, hu, bw, hv, hw, bx, hx, hy, by, hz, hA, aV, aW int32
	var lM, lN int64
	var lO, lP, lQ, lR float64
	_, _, _, _, _, _, _, _, _ = hK, hP, hS, ii, ix, iC, jd, jR, kg
	aX = 0
	hB = m.G0
	b = hB - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	cF = m.G1
	lM = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lN
	if l3 == aX {
		goto ap
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto z
	}
	if bz == 0 {
		goto ap
	}
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 66409
	hP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto br
	}
	c0 = ae + 4913
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 1 {
		goto bt
	}
	c1 = 3
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	if l2 < 1 {
		goto bv
	}
	c2 = ae + 21592
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	hQ = m.G15
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, ae+102398, b)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a5 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c3 {
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c4
	if c4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a6 == 0 {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	c7 = m.G1
	Fn3701(m, c7+66395, 128, c7+2189)
	a = m.M
	aV = 0
	aW = b
n:
	m.G0 = aW + 192
	return aV
at:
	if aT == 0 {
		goto C
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto C
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	if aS == 0 {
		goto D
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hr {
		goto D
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hs
	if hs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	if aU == 0 {
		goto E
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ht {
		goto E
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hu
	if hu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+168))
	if bw == 0 {
		goto F
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hv {
		goto F
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hw
	if hw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bx == 0 {
		goto G
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto G
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(R)+176))
	if by == 0 {
		aV = aR
		aW = R
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hz {
		aV = aR
		aW = R
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hA
	if hA != 0 {
		aV = aR
		aW = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aV = aR
	aW = R
	goto n
h:
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	if bu == 0 {
		goto H
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hg {
		goto H
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hh
	if hh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	if bv == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	if Q == 0 {
		goto J
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hk {
		goto J
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hl
	if hl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if P == 0 {
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto K
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	ho = m.G1
	Fn3701(m, ho+66395, aQ, ho+2189)
	a = m.M
	aR = 0
	aS = aN
	R = ad
	aT = aO
	aU = aP
	goto at
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt == 0 {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	he = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < he {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hf
	if hf != 0 {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aN = x
	ad = b
	aO = y
	P = z
	Q = A
	aP = B
	aQ = C
	goto h
a:
	cE = 0
	x = cE
	y = cE
	z = r
	A = cE
	B = s
	C = t
	goto c
o:
	cD = 0
	x = cD
	y = cD
	z = br
	A = cD
	B = ab
	C = bs
	goto c
au:
	br = 0
	bs = 167
	goto o
av:
	br = 0
	bs = cw
	goto o
i:
	x = aI
	y = aM
	z = aJ
	A = 0
	B = aK
	C = aL
	goto c
p:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gM
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 0 {
		goto bx
	}
	lw = m.G1
	lx = m.G6
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+42410)
	a = m.M
	aI = N
	aJ = gM
	aK = F
	aL = 173
	aM = O
	goto i
aw:
	N = gK
	F = gL
	O = 0
	goto p
e:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gJ
	gK = gJ
	gL = an
	goto aw
b:
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+87)))
	if lh&16 != 0 {
		goto by
	}
	ab = c
bz:
	gf = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		goto bA
	}
	lk = m.G25
	*(*int32)(unsafe.Add(a, uint32(lk))) = gg + 1
bA:
	gh = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[373])))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[374])))
	lm = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ll, ct, lm)
	a = m.M
	if aC == 0 {
		goto bB
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gi {
		E = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gi + 1
	E = aC
ax:
	lq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lr = m.G28
	if lq == lr {
		goto bC
	}
	gq = b + 148
	al = 0
	aD = E
	gr = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	w = Fn3687(m, aD, gq, gr)
	a = m.M
	if al == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto ay
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	cw = 167
	if w == 0 {
		goto av
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gw + 1
bE:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	am = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto M
	}
	cy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		gz = cy
		goto bF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto M
	}
	gz = gy
bF:
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gA
	if gA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if am == 0 {
		br = cx
		bs = cw
		goto o
	}
	cz = 0
	aE = Fn3798(m, ab, am, cz)
	a = m.M
	if aE == cz {
		br = cz
		bs = cw
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[376])))
	aG = m.Env.PyObject_VectorcallMethod(m, lv, b+144, int32(-2147483646), cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aG
	if aF == cA {
		goto N
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gD {
		goto N
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gE
	if gE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gF {
		goto aA
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gG
	if gG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aA:
	if aG == 0 {
		goto av
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gH {
		an = aG
		goto e
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gI
	if gI != 0 {
		an = aG
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	an = aG
	goto e
j:
	aN = ax
	ad = b
	aO = ay
	P = 0
	Q = az
	aP = aA
	aQ = aB
	goto h
O:
	f2 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = W
	if bp == 0 {
		goto P
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f3 {
		goto P
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f4
	if f4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
P:
	if v == 0 {
		goto Q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto Q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	f7 = 0
	if u == f7 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	x = f7
	y = 0
	z = co
	A = cp
	B = c
	C = cq
	goto c
d:
	co = aw
	cp = 0
	cq = aa
	goto O
f:
	bo = m.G1
	Fn3701(m, bo+66395, 160, bo+2189)
	a = m.M
	Fn3796(m, av, b+188, b+180, b+184)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k6
	cn = 163
	k7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[378])))
	Z = Fn3683(m, k7, b+144, 1)
	a = m.M
	if Z == 0 {
		aa = cn
		goto d
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[377])))
	ak = Fn3684(m, Z, k9)
	a = m.M
	if ak == 0 {
		co = aw
		cp = Z
		cq = cn
		goto O
	}
	fW = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[373])))
	lb = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[374])))
	lc = m.Env.PyDict_SetItem(m, la, lb, ak)
	a = m.M
	if 0 <= lc {
		goto bG
	}
	co = ak
	cp = Z
	cq = cn
	goto O
k:
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fU {
		an = c
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fV
	if fV != 0 {
		an = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	an = c
	goto e
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cl
	if fO == cl {
		gK = cl
		gL = c
		goto aw
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k3
	k4 = m.G15
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	aj = Fn3687(m, k5, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	fR = 170
	if aj == cm {
		r = cm
		s = c
		t = fR
		goto a
	}
	bn = 0
	Fn3734(m, aj, bn, bn, bn)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	r = bn
	s = c
	t = fR
	goto a
bH:
	k0 = m.G26
	k1 = m.Env.PyType_IsSubtype(m, cd, k0)
	a = m.M
	fO = base.B2i32(k1 == 0)
	goto aB
S:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(av)+92))
	cf = kF
bI:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bJ
	}
	kG = m.G5
	if V != kG {
		goto bK
	}
bJ:
	fn = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if fn != 0 {
		cf = fn
		goto bI
	}
	cg = 0
	W = cg
	u = cg
	v = cg
bL:
	fq = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[380])))
	J = Fn3683(m, kJ, b+144, 1)
	a = m.M
	if J != 0 {
		goto bM
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	X = kK
T:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aw
	if X == aw {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(av)+88))
	kQ = m.G3
	ai = 160
	if fI == fH {
		aa = ai
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	L = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if Y == L {
		goto f
	}
	kR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kR)+84))
	if fJ&67108864 == 0 {
		goto bN
	}
	kS = Fn3795(m, Y, L)
	a = m.M
	if kS == 0 {
		aa = ai
		goto d
	}
	goto f
aE:
	if 1073741823 < ce {
		goto aF
	}
	fm = ce + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	kD = m.G5
	if au != kD {
		goto b
	}
	goto S
bO:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aG
	}
	kz = m.G17
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fh, kA)
	a = m.M
	if kB != 0 {
		goto bP
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fi
	fj = fi
	fk = 156
bQ:
	fl = 0
	ax = fl
	ay = fj
	az = fl
	aA = c
	aB = fk
	goto j
bR:
	fg = fe + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	ce = fg
	au = at
	goto aE
V:
	kp = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ff {
		I = cb
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ff + 1
	kq = m.G5
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	I = kr
bS:
	ks = m.Env.PyObject_IsInstance(m, c, I)
	a = m.M
	if ks != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	ku = m.G22
	if cc == ku {
		goto k
	}
	if kt&16777216 != 0 {
		goto k
	}
	kv = m.G22
	kw = m.Env.PyType_IsSubtype(m, cc, kv)
	a = m.M
	if kw != 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+87)))
	if kx&24 != 0 {
		goto k
	}
	ky = m.G26
	if cd != ky {
		goto bH
	}
	fO = 0
	goto aB
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if fc&268435456 != 0 {
		goto W
	}
	kj = m.G26
	if b9 == kj {
		goto W
	}
	if fc&134217728 != 0 {
		goto W
	}
	kk = m.G26
	kl = m.Env.PyType_IsSubtype(m, b9, kk)
	a = m.M
	if kl == 0 {
		goto V
	}
W:
	fd = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[373])))
	ca = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[374])))
	kn = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, km, ca, kn)
	a = m.M
	if at == 0 {
		goto bO
	}
	fe = *(*int32)(unsafe.Add(a, uint32(at)))
	if fe < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ko = m.G5
	if at == ko {
		goto S
	}
	goto b
aI:
	if dr == 0 {
		goto bT
	}
	af = 0
	h = Fn3793(m, e, af, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	ao = 148
	if h == af {
		r = af
		s = e
		t = ao
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+4))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+87)))
	if id&16 == 0 {
		goto bU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bO == 1 {
		goto bV
	}
	bP = 0
	if bO < bP {
		r = bP
		s = e
		t = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	ie = m.G1
	ig = m.G35
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+62269, b+96)
	a = m.M
	r = bP
	s = e
	t = ao
	goto a
bW:
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h7 = m.G25
	if do != h7 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h8&-6 != 8 {
		goto V
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = base.B2i32(h9 == 2)
aJ:
	if bN != 0 {
		goto aH
	}
	goto V
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	h3 = m.G23
	if e == h3 {
		goto aL
	}
	h4 = m.G24
	if e == h4 {
		goto aL
	}
	h5 = m.G5
	if e != h5 {
		goto bY
	}
aL:
	h6 = m.G23
	dr = base.B2i32(e == h6)
	goto aI
aM:
	if 1073741823 < bM {
		goto aN
	}
	dl = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	e = dk
	goto aK
bZ:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		e = c
		goto aK
	}
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	bM = dj
	dk = c
	goto aM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = h2
	dk = bL
	goto aM
X:
	h1 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[381])))
	if g != dh {
		goto bW
	}
	goto aH
aO:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hY)+84))
	if db&402653184 == 0 {
		goto X
	}
	if db&134217728 == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
b1:
	dd = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	de = 0
	bL = m.Env.PyObject_VectorcallMethod(m, h0, b+144, int32(-2147483646), de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto aP
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if bL != 0 {
		goto b0
	}
	r = de
	s = c
	t = 147
	goto a
b2:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hT = m.G25
	if c8 != hT {
		goto b3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hU&-6 != 8 {
		goto X
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = base.B2i32(hV == 1)
aQ:
	if bK == 0 {
		goto X
	}
	goto aO
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bJ
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
b4:
	hO = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[384])))
	if g != cZ {
		goto b2
	}
	goto aO
ap:
	switch l2 + -1 {
	case 0:
		bF = aX
		bG = 0
		goto aR
	case 1:
		cS = aX
		goto aS
	case 2:
		goto b5
	default:
		goto bq
	}
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto m
aq:
	hC = m.G1
	cJ = 0
	hD = Fn3786(m, l3, l1+l2<<2, b+144, b+168, l2, bz, hC+66409, cJ)
	a = m.M
	if hD < cJ {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cK != 0 {
		bD = cK
		goto b6
	}
	hE = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cL {
		goto b7
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cL + 1
b7:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cM
	bD = cM
b6:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cN != 0 {
		bE = cN
		goto b8
	}
	hG = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[381])))
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cO + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	bE = aY
b8:
	if l2 != 0 {
		g = bE
		c = bD
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hH != 0 {
		g = bE
		c = bD
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ + 66409
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ + 102944
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, aZ+102398, b+112)
	a = m.M
	goto z
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cI {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cI + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	goto aq
as:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	goto ar
bp:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bA
	goto as
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cU {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cU + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	if bG != 0 {
		bI = bG
		goto ce
	}
	hL = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < cV {
		goto cf
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = cV + 1
cf:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	bI = cW
ce:
	if bF != 0 {
		g = bF
		c = bI
		goto q
	}
	hN = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[381])))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cX + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	g = a3
	c = bI
	goto q
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cT {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cT + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	bF = cS
	bG = a2
	goto aR
b5:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cR {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	cS = a1
	goto aS
br:
	c0 = ae + 5666
	goto bs
bt:
	c1 = 1
	goto bu
bv:
	c2 = ae + 102944
	goto bw
b3:
	hW = m.G22
	if c8 == hW {
		lO = *(*float64)(unsafe.Add(a, uint32(g)+8))
		bK = base.F64_eq(lO, float64(1))
		goto aQ
	}
	c9 = 0
	hX = m.Env.PyObject_RichCompare(m, g, cZ, int32(2))
	a = m.M
	da = Fn3792(m, hX)
	a = m.M
	if c9 <= da {
		bK = da
		goto aQ
	}
	r = c9
	s = c
	t = 146
	goto a
bY:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dm <= dn {
		dr = dn
		goto aI
	}
	r = dm
	s = e
	t = 148
	goto a
bX:
	ia = m.G22
	if do == ia {
		lP = *(*float64)(unsafe.Add(a, uint32(g)+8))
		bN = base.F64_eq(lP, float64(2))
		goto aJ
	}
	dp = 0
	ib = m.Env.PyObject_RichCompare(m, g, dh, int32(2))
	a = m.M
	dq = Fn3792(m, ib)
	a = m.M
	if dp <= dq {
		bN = dq
		goto aJ
	}
	r = dp
	s = c
	t = 154
	goto a
Y:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dy
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[385])))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[386])))
	ix = m.Env.PyObject_GetOptionalAttr(m, iw, dA, b+144)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag != 0 {
		goto cj
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA
	iz = m.G1
	iA = m.G18
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+66012, b+32)
	a = m.M
ck:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dB
	bk = dB
	bl = 149
Z:
	fb = 0
	x = fb
	y = a8
	z = bk
	A = fb
	B = e
	C = bl
	goto c
bT:
	it = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[387])))
	dx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dx {
		a8 = bS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dx + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[387])))
	a8 = iv
	goto Y
l:
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto aT
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	if dw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	bR = m.Env.PyLong_FromLong(m, aq<<7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	if bR == 0 {
		r = af
		s = e
		t = ao
		goto a
	}
	a8 = bR
	goto Y
cl:
	ir = *(*int32)(unsafe.Add(a, uint32(h)+28))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	aq = is
	goto l
aa:
	if a7 == -1 {
		r = af
		s = e
		t = ao
		goto a
	}
	aq = a7
	goto l
bU:
	iq = Fn3794(m, h)
	a = m.M
	a7 = iq
	goto aa
bV:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = ap & 32
	switch int32(uint32(ap)>>2)&7 + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	if bQ == 0 {
		goto co
	}
	if ap&64 != 0 {
		goto cp
	}
	du = 28
cq:
	in = *(*int32)(unsafe.Add(a, uint32(h+du)))
	a7 = in
	goto aa
cn:
	if bQ == 0 {
		goto cr
	}
	if ap&64 != 0 {
		goto cs
	}
	dt = 28
ct:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(h+dt))))
	aq = ik
	goto l
cm:
	if bQ == 0 {
		goto cl
	}
	if ap&64 != 0 {
		goto cu
	}
	ds = 28
cv:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(h+ds))))
	aq = ij
	goto l
cu:
	ds = 20
	goto cv
cr:
	il = *(*int32)(unsafe.Add(a, uint32(h)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aq = im
	goto l
cs:
	dt = 20
	goto ct
co:
	io = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	a7 = ip
	goto aa
cp:
	du = 20
	goto cq
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dC = b + 148
	dD = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[388])))
	bT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[389])))
	if bT != iD {
		goto cw
	}
	dE = 24
cx:
	dF = *(*int32)(unsafe.Add(a, uint32(a9+dE)))
	if dF == 0 {
		goto aU
	}
	iG = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, dC, -2147483646, 0)
	a = m.M
	l = iG
cy:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto aV
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aV:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	bb = 149
	if l == dI {
		bk = ba
		bl = bb
		goto Z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iI = m.G12
	if dJ == iI {
		goto cz
	}
	iJ = m.G29
	if dJ != iJ {
		goto cA
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if dK <= 1073741823 {
		goto cB
	}
	bg = l
	bh = 0
	ar = 0
ab:
	n = 0
	D = bg
	d = a8
	S = bh
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if ar != 0 {
		goto cD
	}
	iM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iN = m.G12
	dP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if iM != iN {
		goto cE
	}
	if dP <= S {
		goto r
	}
	iO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(iO+S<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dQ < 1073741824 {
		dS = dQ
		bX = bV
		goto aW
	}
	bi = bV
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	f = bi
	eq = S + 1
cF:
	if n == 0 {
		goto ac
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto ac
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jo = m.G25
	jp = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[390])))
	if et != jo {
		goto cG
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5&1 == 0 {
		goto cH
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ev {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ev + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	o = d
cJ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jA = m.G25
	if ey != jA {
		goto ad
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(ez) {
		goto cK
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eA = jB * (1 - ez&3)
	if eA != 0 {
		goto cL
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		b6 = eB
		bj = f
		goto ae
	}
	as = f
af:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	p = as
cM:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eP {
		goto aY
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eQ
	if eQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jV = m.G25
	jW = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[391])))
	if jU != jV {
		goto cN
	}
	jX = m.G5
	if j == jX {
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(eR) {
		goto cO
	}
	jY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eS = jY * (1 - eR&3)
	if eS != 0 {
		goto cP
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eT {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eT + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	e6 = p
cR:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e7 {
		goto aZ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e8
	if e8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e9 {
		goto a0
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+180))
	n = f
	D = ki
	d = e6
	S = eq
	goto cC
aU:
	iH = m.Env.PyObject_VectorcallDict(m, a9, dC, int32(-2147483646), int32(0))
	a = m.M
	l = iH
	goto cy
cw:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+85)))
	if iE&8 == 0 {
		goto aU
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	dE = iF
	goto cx
a1:
	if 1073741823 < bU {
		bg = bd
		bh = be
		ar = bf
		goto ab
	}
	dO = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		bg = bd
		bh = be
		ar = bf
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bg = bd
	bh = be
	ar = bf
	goto ab
cA:
	bc = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	if bc == 0 {
		bk = ba
		bl = bb
		goto Z
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iK)+112))
	if dN == 0 {
		bk = ba
		bl = bb
		goto Z
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)))
	bU = iL
	bd = bc
	be = -1
	bf = dN
	goto a1
cB:
	dL = dK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dL
	dM = 0
	bU = dL
	bd = l
	be = dM
	bf = dM
	goto a1
cS:
	ax = f
	ay = d
	az = 0
	aA = e
	aB = 150
	goto j
ah:
	x = n
	y = d
	z = b3
	A = 0
	B = e
	C = b4
	goto c
r:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto a2
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	dW = 151
	dX = m.Env.PyObject_Size(m, e)
	a = m.M
	if dX == -1 {
		b3 = bZ
		b4 = dW
		goto ah
	}
	k = m.Env.PyLong_FromSsize_t(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	if k == 0 {
		b3 = bZ
		b4 = dW
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iT = m.G25
	if iS != iT {
		goto cT
	}
	iU = m.G5
	if k == iU {
		goto ai
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dY) {
		goto cU
	}
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dZ = iV * (1 - dY&3)
	if dZ != 0 {
		goto cV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cW:
	T = k
s:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	if T != 0 {
		i = T
		goto a3
	}
	ax = n
	ay = d
	az = 0
	aA = e
	aB = 151
	goto j
cD:
	bY = m.T0[ar].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bY
	if bY != 0 {
		f = bY
		eq = S
		goto cF
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto r
	}
	iP = m.G30
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = Fn3723(m, dT, iQ)
	a = m.M
	if iR != 0 {
		goto cX
	}
	b3 = 0
	b4 = bb
	goto ah
aW:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dS + 1
	bi = bX
	goto aX
cE:
	if dP <= S {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D+S<<2+16)))
	dR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dR {
		bi = bW
		goto aX
	}
	dS = dR
	bX = bW
	goto aW
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ee {
		goto a4
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ef
	if ef != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto a5
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	if eh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jf = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[392])))
	if i == ei {
		goto a6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jg = m.G25
	if ej != jg {
		goto cY
	}
	jh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jh&-6 != 10 {
		goto cZ
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = base.B2i32(ji == 1)
a7:
	if b1 != 0 {
		goto a6
	}
cZ:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		U = i
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = em + 1
	U = i
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if eo <= 1073741823 {
		goto c0
	}
	N = n
	F = U
	O = i
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	i = d
	goto a3
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
	goto ak
cT:
	je = m.Env.PyNumber_InPlaceXor(m, d, k)
	a = m.M
	T = je
	goto s
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	if d7 == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+56))
	if d8 == 0 {
		goto t
	}
	i2 = m.G42
	d9 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	if i2 != d9 {
		T = d9
		goto s
	}
	i3 = m.G42
	ea = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ea {
		goto t
	}
	i4 = m.G42
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = eb
	if eb != 0 {
		goto t
	}
	i5 = m.G42
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 15710
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i7
	ja = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 144
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, ja+102789, b+80)
	a = m.M
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ec
	ax = n
	ay = d
	az = ec
	aA = e
	aB = 151
	goto j
a9:
	iZ = m.G25
	d5 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	if d5 == 0 {
		goto ai
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+56))
	if d6 == 0 {
		goto ai
	}
	i0 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	T = i0
	goto s
cU:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if iY&1 == 0 {
		goto a9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4 < 1073741824 {
		ed = d4
		goto a8
	}
	goto ak
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(d1) {
		goto a9
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d2 = iW * (1 - d1&3)
	if d2 != 0 {
		goto c1
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= d3 {
		goto ak
	}
	ed = d3
	goto a8
c1:
	iX = m.Env.PyLong_FromSsize_t(m, d2^dZ)
	a = m.M
	T = iX
	goto s
a6:
	jl = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[393])))
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < en {
		U = b2
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[393])))
	U = jn
	goto aj
cY:
	jj = m.G22
	if ej == jj {
		lQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
		b1 = base.F64_eq(lQ, float64(-1))
		goto a7
	}
	ek = 0
	jk = m.Env.PyObject_RichCompare(m, i, ei, int32(2))
	a = m.M
	el = Fn3792(m, jk)
	a = m.M
	if ek <= el {
		b1 = el
		goto a7
	}
	aI = n
	aJ = ek
	aK = e
	aL = 152
	aM = i
	goto i
c0:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep != 0 {
		N = n
		F = U
		O = i
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = n
	F = U
	O = i
	goto p
ba:
	goto cS
ae:
	*(*int32)(unsafe.Add(a, uint32(bj))) = b6 + 1
	as = bj
	goto af
bb:
	x = f
	y = d
	z = eO
	A = 0
	B = e
	C = 150
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ah
	if ah != 0 {
		p = ah
		goto cM
	}
	eO = 0
	goto bb
c2:
	jT = m.Env.PyLong_FromSsize_t(m, eD^eA)
	a = m.M
	ah = jT
	goto u
c3:
	jS = m.Env.PyNumber_Xor(m, G, f)
	a = m.M
	ah = jS
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G == 0 {
		goto ba
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jz = m.G25
	if jy != jz {
		goto c3
	}
	o = G
	goto cJ
c4:
	ju = m.G25
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+48))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+8))
	jx = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, eu, d)
	a = m.M
	G = jx
	goto v
cG:
	jr = m.G22
	if et != jr {
		goto c5
	}
	lR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	js = m.Env.PyFloat_FromDouble(m, base.F64_mul(lR, float64(1.000003e+06)))
	a = m.M
	G = js
	goto v
cH:
	if b5&-8 != 8 {
		goto c4
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5&2 != 0 {
		goto c6
	}
	ex = ew
c7:
	jq = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ex)*1000003)
	a = m.M
	G = jq
	goto v
c6:
	ex = 0 - ew
	goto c7
c5:
	jt = m.Env.PyNumber_Multiply(m, eu, d)
	a = m.M
	G = jt
	goto v
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	if eI == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eJ == 0 {
		goto w
	}
	jG = m.G42
	eK = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, o, f)
	a = m.M
	if jG != eK {
		ah = eK
		goto u
	}
	jH = m.G42
	eL = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < eL {
		goto w
	}
	jI = m.G42
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = eM
	if eM != 0 {
		goto w
	}
	jJ = m.G42
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 94
	jK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jL
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+102789, b+48)
	a = m.M
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eN
	eO = eN
	goto bb
bc:
	jE = m.G25
	eG = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	if eG == 0 {
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+56))
	if eH == 0 {
		goto ad
	}
	jF = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, o, f)
	a = m.M
	ah = jF
	goto u
cK:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if jD&1 == 0 {
		goto bc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= eF {
		as = o
		goto af
	}
	b6 = eF
	bj = o
	goto ae
cL:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eC) {
		goto bc
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eD = jC * (1 - eC&3)
	if eD != 0 {
		goto c2
	}
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= eE {
		as = o
		goto af
	}
	b6 = eE
	bj = o
	goto ae
g:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H == 0 {
		goto ba
	}
	e6 = H
	goto cR
al:
	H = j
	goto g
cN:
	kh = m.Env.PyNumber_And(m, p, j)
	a = m.M
	H = kh
	goto g
ag:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+48))
	if e0 == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+52))
	if e1 == 0 {
		goto x
	}
	j5 = m.G42
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, p, j)
	a = m.M
	if j5 != e2 {
		H = e2
		goto g
	}
	j6 = m.G42
	e3 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < e3 {
		goto x
	}
	j7 = m.G42
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = e4
	if e4 != 0 {
		goto x
	}
	j8 = m.G42
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 38
	j9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ka
	kd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	ke = m.G15
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+102789, b+64)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e5
	ax = f
	ay = d
	az = e5
	aA = e
	aB = 150
	goto j
bd:
	j2 = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(j2)+48))
	if eY == 0 {
		goto ag
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+52))
	if eZ == 0 {
		goto ag
	}
	j3 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, p, j)
	a = m.M
	H = j3
	goto g
cO:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if j1&1 == 0 {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eX + 1
	H = j
	goto g
cP:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(eU) {
		goto bd
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eV = jZ * (1 - eU&3)
	if eV != 0 {
		goto c8
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
	goto al
c8:
	j0 = m.Env.PyLong_FromSsize_t(m, eV&eS)
	a = m.M
	H = j0
	goto g
c9:
	kC = *(*int32)(unsafe.Add(a, uint32(bm)))
	ce = kC
	au = bm
	goto aE
aG:
	bm = Fn3704(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	if bm != 0 {
		goto c9
	}
	fj = 0
	fk = 156
	goto bQ
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	kE = m.G5
	if au != kE {
		goto b
	}
	goto S
bK:
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fo {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fo + 1
da:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fp {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fp + 1
db:
	kH = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	u = kH
	v = ch
	goto bL
bM:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[377])))
	K = Fn3684(m, J, kM)
	a = m.M
	if K == 0 {
		goto be
	}
	fr = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[373])))
	kO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[374])))
	kP = m.Env.PyDict_SetItem(m, kN, kO, K)
	a = m.M
	if kP < 0 {
		goto be
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto bf
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto bg
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fw
	if v == fw {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if W == 0 {
		goto an
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto an
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	if u == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto b
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
be:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		X = K
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		X = K
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	X = K
	goto T
bN:
	kT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+84))
	if -1 < kU {
		goto y
	}
	if -1 < fJ {
		goto y
	}
	kV = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if kV&1073741824 == 0 {
		goto y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if kW&64 == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if ci == 0 {
		goto dc
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if fK < 1 {
		aa = ai
		goto d
	}
	fL = fK
	cj = ci + 16
dd:
	kX = *(*int32)(unsafe.Add(a, uint32(cj)))
	if kX == L {
		goto f
	}
	fM = fL + -1
	if fM == 0 {
		aa = ai
		goto d
	}
	fL = fM
	cj = cj + 4
	goto dd
y:
	kZ = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	if kZ == 0 {
		aa = ai
		goto d
	}
	goto f
dc:
	ck = Y
de:
	if ck == 0 {
		goto df
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if fN == L {
		goto f
	}
	ck = fN
	goto de
df:
	kY = m.G20
	if L != kY {
		aa = ai
		goto d
	}
	goto f
bG:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto bh
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bh:
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fZ {
		goto bi
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0
	if f0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn3674(m, ld)
	a = m.M
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f1
	le = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn3674(m, le)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn3674(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f1
	Fn3797(m, av, v, W, u)
	a = m.M
	goto b
by:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
dg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cs = m.Env.PyObject_VectorcallMethod(m, lj, b+144, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cs
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto bj
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if cs == 0 {
		r = cr
		s = c
		t = 166
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto bk
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	ab = cs
	goto bz
bB:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto dh
	}
	ln = m.G17
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, gj, lo)
	a = m.M
	if lp == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gk = Fn3704(m, ct)
	a = m.M
	if gk == 0 {
		goto au
	}
	E = gk
	goto ax
bC:
	cu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = gl + 1
di:
	gm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gm + 1
dj:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto bl
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bl:
	gq = b + 144
	al = cv
	aD = cu
	gr = 2
	goto bD
bx:
	gN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gN {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gN + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	gO = b + 148
	gP = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[395])))
	cB = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[389])))
	if cB != lz {
		goto dl
	}
	gQ = 24
dm:
	gR = *(*int32)(unsafe.Add(a, uint32(bq+gQ)))
	if gR == 0 {
		goto bm
	}
	lC = m.T0[gR].(func(*base.Module, int32, int32, int32, int32) int32)(m, bq, gO, -2147483646, 0)
	a = m.M
	q = lC
dn:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	gT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gT {
		goto bn
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU
	if gU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	gV = 173
	if q == 0 {
		aI = N
		aJ = gS
		aK = F
		aL = gV
		aM = O
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gW {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gW + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	gX = 0
	aH = m.Env.PyObject_VectorcallMethod(m, lF, b+144, int32(-2147483646), gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto ao
	}
	cC = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		g0 = cC
		goto dp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto ao
	}
	g0 = gZ
dp:
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g2
	if aH == g2 {
		aI = N
		aJ = gX
		aK = F
		aL = gV
		aM = O
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g3 {
		goto bo
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g4
	if g4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bo:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g5
	lG = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[397])))
	lH = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lH)+76))
	if g7 == g5 {
		goto dq
	}
	lI = m.G5
	lJ = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, a4, g6, lI)
	a = m.M
	g8 = lJ
dr:
	g9 = 0
	if g9 <= g8 {
		goto ds
	}
	aI = N
	aJ = g9
	aK = F
	aL = 174
	aM = O
	goto i
bm:
	lD = m.Env.PyObject_VectorcallDict(m, bq, gO, int32(-2147483646), int32(0))
	a = m.M
	q = lD
	goto dn
dl:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+85)))
	if lA&8 == 0 {
		goto bm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cB)+28))
	gQ = lB
	goto dm
dq:
	lK = m.G5
	lL = m.Env.PyObject_SetAttr(m, a4, g6, lK)
	a = m.M
	g8 = lL
	goto dr
ds:
	ha = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < hb {
		hd = ha
		goto dt
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = hb + 1
	hd = hc
dt:
	aR = hd
	aS = N
	R = b
	aT = O
	aU = F
	goto at
}
func Fn3908(m *base.Module, l0 int32) int32 {
	a := m.M
	var hD, b, cm, hE, bf, hF, ab, cn, co, hG, hH, hI, cp, g, cq, hJ int32
	var bg, hK, ac, cr, cs, hL, hM, hN, ct, F, hO, hP, bh, bi, cu, cv int32
	var cw, cx, ad, cy, G, cz, hQ, hR, aU, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, hS, bj, hT, ae, cJ, cK, hU, hV, hW, cL, h, cM, hX, bk int32
	var hY, af, cN, cO, hZ, h0, h1, cP, H, h2, h3, bl, bm, cQ, cR, cS int32
	var cT, ag, cU, I, cV, h4, h5, aV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, h6, bn, h7, ah, c5, c6, h8, h9, ia, c7, i, c8, ib, bo, ic int32
	var ai, c9, da, id, ie, ig, db, J, ih, ii, bp, bq, dc, dd, de, df int32
	var K, dg, aj, dh, ij, ik, aW, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var il, br, im, ak, dr, ds, in, io, ip, dt, j, du, iq, bs, ir, al int32
	var dv, dw, is, it, iu, dx, L, iv, iw, bt, bu, dy, dz, dA, dB, am int32
	var dC, N, dD, ix, iy, aX, dE, dF, dG, dH, dI, dJ, dK, dL, dM, iz int32
	var bv, iA, an, dN, dO, iB, iC, iD, dP, d, dQ, iE, bw, iF, ao, dR int32
	var dS, iG, iH, iI, dT, O, iJ, iK, bx, by, dU, dV, dW, dX, ap, dY int32
	var P, dZ, iL, iM, aY, d0, d1, d2, d3, d4, d5, d6, d7, d8, iN, bz int32
	var iO, aq, d9, ea, iP, iQ, iR, eb, k, ec, iS, bA, iT, ar, ed, ee int32
	var iU, iV, iW, ef, Q, iX, iY, bB, bC, eg, eh, ei, ej, R, ek, as int32
	var el, iZ, i0, aZ, em, en, eo, ep, eq, er, es, et, eu, i1, bD, i2 int32
	var at, ev, ew, i3, i4, i5, ex, l, ey, i6, bE, i7, au, ez, eA, i8 int32
	var i9, ja, eB, S, jb, jc, bF, bG, eC, eD, eE, eF, av, eG, T, eH int32
	var jd, je, a0, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, jf, bH, jg, aw int32
	var eR, eS, jh, ji, jj, eT, e, eU, jk, bI, jl, ax, eV, eW, jm, jn int32
	var jo, eX, U, jp, jq, bJ, bK, eY, eZ, e0, e1, ay, e2, V, e3, jr int32
	var js, a1, e4, e5, e6, e7, e8, e9, fa, fb, fc, jt, bL, ju, az, fd int32
	var fe, jv, jw, jx, ff, n, fg, jy, bM, jz, aA, fh, fi, jA, jB, jC int32
	var fj, W, jD, jE, bN, bO, fk, fl, fm, fn, X, fo, aB, fp, jF, jG int32
	var a2, fq, fr, fs, ft, fu, fv, fw, fx, jH, jI, q, jJ, jK, aC, jL int32
	var jM, bP, bQ, fy, fz, fA, fB, aD, bR, fC, fD, jN, jO, a3, fE, fF int32
	var fG, fH, fI, fJ, jP, jQ, r, jR, jS, aE, jT, jU, bS, bT, fK, fL int32
	var fM, fN, aF, bU, fO, fP, jV, jW, a4, fQ, fR, fS, fT, fU, fV, jX int32
	var jY, s, jZ, j0, aG, j1, j2, bV, bW, fW, fX, fY, fZ, f0, bX, aH int32
	var f1, j3, j4, a5, f2, f3, f4, f5, f6, f7, j5, j6, t, j7, j8, aI int32
	var j9, ka, bY, bZ, f8, f9, ga, gb, aJ, b0, gc, gd, kb, kc, a6, ge int32
	var gf, gg, gh, gi, gj, kd, ke, u, kf, kg, aK, kh, ki, b1, b2, gk int32
	var gl, gm, gn, aL, b3, gp, gq, kj, kk, a7, gr, gs, gt, gu, gv, gw int32
	var kl, km, v, kn, ko, aM, kp, kq, b4, b5, gx, gy, gz, gA, gB, b6 int32
	var aN, gC, kr, ks, a8, gD, gE, gF, gG, gH, gI, kt, ku, w, kv, kw int32
	var aO, kx, ky, b7, b8, gJ, gK, gL, gM, aP, b9, gN, gO, kz, kA, a9 int32
	var gP, gQ, gR, gS, gT, gU, kB, kC, x, kD, kE, aQ, kF, kG, ca, cb int32
	var gV, gW, gX, gY, aR, cc, gZ, g0, kH, kI, ba, g1, g2, g3, g4, g5 int32
	var g6, kJ, kK, f, cd, ce, kL, kM, C, cf, B, kN, cg, g7, kO, kP int32
	var g8, kQ, ch, g9, kR, kS, ha, kT, kU, ci, cj, hb, hc, hd, he, ck int32
	var aS, hf, hg, bb, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, Y int32
	var Z, aa, bc, bd, be, aT, hs, ht, o, p, hu, hv, y, z, A, hw int32
	var hx, D, E, hy, hz, hA, hB, c, hC, cl int32
	hD = m.G0
	b = hD - 16
	m.G0 = b
	cm = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[373])))
	bf = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[398])))
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bf, hF)
	a = m.M
	if ab == 0 {
		goto bm
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		g = ab
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn + 1
	g = ab
p:
	cq = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[373])))
	bg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[399])))
	hK = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bg, hK)
	a = m.M
	if ac == 0 {
		goto bn
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		F = ac
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
	F = ac
q:
	hO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hP = m.G28
	if hO == hP {
		goto bo
	}
	ad = g
	cy = b | 4
	G = 0
	cz = -2147483645
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hR
	aU = Fn3687(m, ad, cy, cz)
	a = m.M
	if G == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if aU != 0 {
		goto bq
	}
	c = 989
a:
	hC = m.G1
	Fn3701(m, hC+5653, c, hC+2189)
	a = m.M
	cl = 0
t:
	m.G0 = b + 16
	return cl
bm:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto u
	}
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, co, hH)
	a = m.M
	if hI != 0 {
		goto br
	}
	c = 989
	goto a
u:
	cp = Fn3704(m, bf)
	a = m.M
	if cp != 0 {
		g = cp
		goto p
	}
	c = 989
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	c = hB
	goto a
e:
	if D == 0 {
		c = E
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		c = E
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		c = E
		goto a
	}
	hA = D
	hB = E
	goto v
c:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hw {
		D = z
		E = A
		goto e
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hx
	if hx != 0 {
		D = z
		E = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = z
	E = A
	goto e
w:
	y = g
	z = 0
	A = 989
	goto c
bn:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bs
	}
	hL = m.G17
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cs, hM)
	a = m.M
	if hN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ct = Fn3704(m, bg)
	a = m.M
	if ct == 0 {
		goto w
	}
	F = ct
	goto q
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cu {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cu + 1
bt:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ad = bh
	cy = b
	G = bi
	cz = 4
	goto bp
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	cI = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[373])))
	bj = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[398])))
	hT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bj, hT)
	a = m.M
	if ae == 0 {
		goto bv
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		h = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ + 1
	h = ae
z:
	cM = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[373])))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[401])))
	hY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bk, hY)
	a = m.M
	if af == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		H = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	H = af
A:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G28
	if h2 == h3 {
		goto bx
	}
	ag = h
	cU = b | 4
	I = 0
	cV = -2147483645
by:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h5
	aV = Fn3687(m, ag, cU, cV)
	a = m.M
	if I == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	if aV != 0 {
		goto bz
	}
	c = 990
	goto a
bv:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto D
	}
	hU = m.G17
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, cK, hV)
	a = m.M
	if hW != 0 {
		goto bA
	}
	c = 990
	goto a
D:
	cL = Fn3704(m, bj)
	a = m.M
	if cL != 0 {
		h = cL
		goto z
	}
	c = 990
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
b:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hu {
		c = p
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	if hv != 0 {
		c = p
		goto a
	}
	hA = o
	hB = p
	goto v
bw:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bB
	}
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cO, h0)
	a = m.M
	if h1 == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cP = Fn3704(m, bk)
	a = m.M
	if cP != 0 {
		H = cP
		goto A
	}
bC:
	o = h
	p = 990
	goto b
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cQ + 1
bD:
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cR + 1
bE:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ag = bl
	cU = b
	I = bm
	cV = 4
	goto by
bz:
	c2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
F:
	c4 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[373])))
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[398])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bn, h7)
	a = m.M
	if ah == 0 {
		goto bF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		i = ah
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	i = ah
G:
	c8 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[373])))
	bo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[403])))
	ic = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bo, ic)
	a = m.M
	if ai == 0 {
		goto bG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c9 {
		J = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9 + 1
	J = ai
H:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ii = m.G28
	if ih == ii {
		goto bH
	}
	K = 0
	dg = b | 4
	aj = i
	dh = -2147483645
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ik
	aW = Fn3687(m, aj, dg, dh)
	a = m.M
	if K == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if aW != 0 {
		goto bJ
	}
	c = 991
	goto a
bF:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto K
	}
	h8 = m.G17
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c6, h9)
	a = m.M
	if ia != 0 {
		goto bK
	}
	c = 991
	goto a
K:
	c7 = Fn3704(m, bn)
	a = m.M
	if c7 != 0 {
		i = c7
		goto G
	}
	c = 991
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
i:
	hs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hs {
		goto L
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ht
	if ht != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	if bc == 0 {
		D = bd
		E = be
		goto e
	}
	y = bc
	z = bd
	A = be
	goto c
d:
	bc = 0
	bd = Y
	be = Z
	aT = aa
	goto i
M:
	Y = 0
	Z = 991
	aa = i
	goto d
bG:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bL
	}
	id = m.G17
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, da, ie)
	a = m.M
	if ig == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	db = Fn3704(m, bo)
	a = m.M
	if db == 0 {
		goto M
	}
	J = db
	goto H
bH:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dc {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dc + 1
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bN:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	K = bq
	dg = b
	aj = bp
	dh = 4
	goto bI
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
O:
	dq = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[373])))
	br = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[398])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ak == 0 {
		goto bO
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		j = ak
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr + 1
	j = ak
P:
	du = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[373])))
	bs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[404])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if al == 0 {
		goto bP
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		L = al
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dv + 1
	L = al
Q:
	iv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iw = m.G28
	if iv == iw {
		goto bQ
	}
	am = j
	dC = b | 4
	N = 0
	dD = -2147483645
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iy
	aX = Fn3687(m, am, dC, dD)
	a = m.M
	if N == 0 {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto j
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	if aX != 0 {
		goto bS
	}
	c = 992
	goto a
bO:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto T
	}
	in = m.G17
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, ds, io)
	a = m.M
	if ip != 0 {
		goto bT
	}
	c = 992
	goto a
T:
	dt = Fn3704(m, br)
	a = m.M
	if dt != 0 {
		j = dt
		goto P
	}
	c = 992
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
U:
	y = j
	z = 0
	A = 992
	goto c
bP:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bU
	}
	is = m.G17
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, dw, it)
	a = m.M
	if iu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dx = Fn3704(m, bs)
	a = m.M
	if dx == 0 {
		goto U
	}
	L = dx
	goto Q
bQ:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dy + 1
bV:
	dz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dz + 1
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto V
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	am = bt
	dC = b
	N = bu
	dD = 4
	goto bR
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dK {
		goto W
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dL
	if dL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	dM = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[373])))
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[398])))
	iA = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bv, iA)
	a = m.M
	if an == 0 {
		goto bX
	}
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		d = an
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dN + 1
	d = an
X:
	dQ = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[373])))
	bw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[405])))
	iF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iE, bw, iF)
	a = m.M
	if ao == 0 {
		goto bY
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dR {
		O = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR + 1
	O = ao
Y:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iK = m.G28
	if iJ == iK {
		goto bZ
	}
	ap = d
	dY = b | 4
	P = 0
	dZ = -2147483645
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iM
	aY = Fn3687(m, ap, dY, dZ)
	a = m.M
	if P == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		goto aa
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	if aY != 0 {
		goto b1
	}
	c = 993
	goto a
bX:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto ab
	}
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, dO, iC)
	a = m.M
	if iD != 0 {
		goto b2
	}
	c = 993
	goto a
ab:
	dP = Fn3704(m, bv)
	a = m.M
	if dP != 0 {
		d = dP
		goto X
	}
	c = 993
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bY:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto ac
	}
	iG = m.G17
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, dS, iH)
	a = m.M
	if iI != 0 {
		goto b3
	}
	o = d
	p = 993
	goto b
ac:
	dT = Fn3704(m, bw)
	a = m.M
	if dT != 0 {
		O = dT
		goto Y
	}
	o = d
	p = 993
	goto b
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bZ:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
b4:
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
b5:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto ad
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	ap = bx
	dY = b
	P = by
	dZ = 4
	goto b0
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	d8 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[373])))
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[398])))
	iO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bz, iO)
	a = m.M
	if aq == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d9 {
		k = aq
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9 + 1
	k = aq
af:
	ec = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[373])))
	bA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[405])))
	iT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bA, iT)
	a = m.M
	if ar == 0 {
		goto b7
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		Q = ar
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
	Q = ar
ag:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G28
	if iX == iY {
		goto b8
	}
	R = 0
	ek = b | 4
	as = k
	el = -2147483645
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i0
	aZ = Fn3687(m, as, ek, el)
	a = m.M
	if R == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	eo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eq {
		goto ai
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = er
	if er != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ai:
	if aZ != 0 {
		goto ca
	}
	c = 994
	goto a
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto aj
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, ea, iQ)
	a = m.M
	if iR != 0 {
		goto cb
	}
	c = 994
	goto a
aj:
	eb = Fn3704(m, bz)
	a = m.M
	if eb != 0 {
		k = eb
		goto af
	}
	c = 994
	goto a
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ak:
	Y = 0
	Z = 994
	aa = k
	goto d
b7:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto cc
	}
	iU = m.G17
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, ee, iV)
	a = m.M
	if iW == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	ef = Fn3704(m, bA)
	a = m.M
	if ef == 0 {
		goto ak
	}
	Q = ef
	goto ag
b8:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eg + 1
cd:
	eh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eh + 1
ce:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto al
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	R = bC
	ek = b
	as = bB
	el = 4
	goto b9
ca:
	es = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	eu = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[373])))
	bD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[398])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, i1, bD, i2)
	a = m.M
	if at == 0 {
		goto cf
	}
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ev {
		l = at
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ev + 1
	l = at
an:
	ey = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[373])))
	bE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[408])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, i6, bE, i7)
	a = m.M
	if au == 0 {
		goto cg
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		S = au
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ez + 1
	S = au
ao:
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jc = m.G28
	if jb == jc {
		goto ch
	}
	av = l
	eG = b | 4
	T = 0
	eH = -2147483645
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = je
	a0 = Fn3687(m, av, eG, eH)
	a = m.M
	if T == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eM {
		goto aq
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eN
	if eN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	if a0 != 0 {
		goto cj
	}
	c = 995
	goto a
cf:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto ar
	}
	i3 = m.G17
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ew, i4)
	a = m.M
	if i5 != 0 {
		goto ck
	}
	c = 995
	goto a
ar:
	ex = Fn3704(m, bD)
	a = m.M
	if ex != 0 {
		l = ex
		goto an
	}
	c = 995
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	y = l
	z = 0
	A = 995
	goto c
cg:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cl
	}
	i8 = m.G17
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, eA, i9)
	a = m.M
	if ja == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eB = Fn3704(m, bE)
	a = m.M
	if eB == 0 {
		goto as
	}
	S = eB
	goto ao
ch:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eC + 1
cm:
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cn:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto at
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	if eF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	av = bF
	eG = b
	T = bG
	eH = 4
	goto ci
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eO {
		goto au
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eP
	if eP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	eQ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[373])))
	bH = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[398])))
	jg = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jf, bH, jg)
	a = m.M
	if aw == 0 {
		goto co
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eR {
		e = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eR + 1
	e = aw
av:
	eU = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[373])))
	bI = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[408])))
	jl = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bI, jl)
	a = m.M
	if ax == 0 {
		goto cp
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eV {
		U = ax
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eV + 1
	U = ax
aw:
	jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jq = m.G28
	if jp == jq {
		goto cq
	}
	ay = e
	e2 = b | 4
	V = 0
	e3 = -2147483645
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = js
	a1 = Fn3687(m, ay, e2, e3)
	a = m.M
	if V == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ax
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	e8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	if a1 != 0 {
		goto cs
	}
	c = 996
	goto a
co:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto az
	}
	jh = m.G17
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_GivenExceptionMatches(m, eS, ji)
	a = m.M
	if jj != 0 {
		goto ct
	}
	c = 996
	goto a
az:
	eT = Fn3704(m, bH)
	a = m.M
	if eT != 0 {
		e = eT
		goto av
	}
	c = 996
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cp:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto aA
	}
	jm = m.G17
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, eW, jn)
	a = m.M
	if jo != 0 {
		goto cu
	}
	o = e
	p = 996
	goto b
aA:
	eX = Fn3704(m, bI)
	a = m.M
	if eX != 0 {
		U = eX
		goto aw
	}
	o = e
	p = 996
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cq:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eY {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eY + 1
cv:
	eZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eZ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eZ + 1
cw:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	ay = bJ
	e2 = b
	V = bK
	e3 = 4
	goto cr
cs:
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aC:
	fc = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[373])))
	bL = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[398])))
	ju = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jt, bL, ju)
	a = m.M
	if az == 0 {
		goto cx
	}
	fd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fd {
		n = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fd + 1
	n = az
aD:
	fg = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[373])))
	bM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[408])))
	jz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jy, bM, jz)
	a = m.M
	if aA == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		W = aA
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh + 1
	W = aA
aE:
	jD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jE = m.G28
	if jD == jE {
		goto cz
	}
	X = 0
	fo = b | 4
	aB = n
	fp = -2147483645
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jG
	a2 = Fn3687(m, aB, fo, fp)
	a = m.M
	if X == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fs {
		goto aF
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ft
	if ft != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fu {
		goto aG
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fv
	if fv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	if a2 != 0 {
		goto cB
	}
	c = 997
	goto a
cx:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto aH
	}
	jv = m.G17
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, fe, jw)
	a = m.M
	if jx != 0 {
		goto cC
	}
	c = 997
	goto a
aH:
	ff = Fn3704(m, bL)
	a = m.M
	if ff != 0 {
		n = ff
		goto aD
	}
	c = 997
	goto a
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
aI:
	Y = 0
	Z = 997
	aa = n
	goto d
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cD
	}
	jA = m.G17
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, fi, jB)
	a = m.M
	if jC == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	fj = Fn3704(m, bM)
	a = m.M
	if fj == 0 {
		goto aI
	}
	W = fj
	goto aE
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fk {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fk + 1
cE:
	fl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fl + 1
cF:
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	X = bO
	fo = b
	aB = bN
	fp = 4
	goto cA
cB:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[398])))
	q = Fn3686(m, jI)
	a = m.M
	if q == 0 {
		c = 998
		goto a
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[408])))
	aC = Fn3686(m, jK)
	a = m.M
	if aC == 0 {
		y = q
		z = 0
		A = 998
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jM = m.G28
	if jL == jM {
		goto cG
	}
	aD = q
	bR = 0
	fC = b | 4
	fD = -2147483645
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	a3 = Fn3687(m, aD, fC, fD)
	a = m.M
	Fn3674(m, bR)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	if a3 != 0 {
		goto cI
	}
	c = 998
	goto a
cG:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fy + 1
cJ:
	fz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fz {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fz + 1
cK:
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	aD = bP
	bR = bQ
	fC = b
	fD = 4
	goto cH
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fI {
		goto aO
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fJ
	if fJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[398])))
	r = Fn3686(m, jQ)
	a = m.M
	if r == 0 {
		c = 999
		goto a
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[408])))
	aE = Fn3686(m, jS)
	a = m.M
	if aE == 0 {
		o = r
		p = 999
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jU = m.G28
	if jT == jU {
		goto cL
	}
	aF = r
	bU = 0
	fO = b | 4
	fP = -2147483645
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	a4 = Fn3687(m, aF, fO, fP)
	a = m.M
	Fn3674(m, bU)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto aP
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	fS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fS {
		goto aQ
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fT
	if fT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	if a4 != 0 {
		goto cN
	}
	c = 999
	goto a
cL:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fK {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fK + 1
cO:
	fL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fL {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fL + 1
cP:
	fM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	aF = bS
	bU = bT
	fO = b
	fP = 4
	goto cM
cN:
	fU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aS:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[398])))
	s = Fn3686(m, jY)
	a = m.M
	if s == 0 {
		c = 1000
		goto a
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[408])))
	aG = Fn3686(m, j0)
	a = m.M
	if aG == 0 {
		Y = 0
		Z = 1000
		aa = s
		goto d
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j2 = m.G28
	if j1 == j2 {
		goto cQ
	}
	f0 = b | 4
	bX = 0
	aH = s
	f1 = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	a5 = Fn3687(m, aH, f0, f1)
	a = m.M
	Fn3674(m, bX)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto aT
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	f4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f4 {
		goto aU
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f5
	if f5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	if a5 != 0 {
		goto cS
	}
	c = 1000
	goto a
cQ:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fX + 1
cU:
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	f0 = b
	bX = bW
	aH = bV
	f1 = 4
	goto cR
cS:
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto aW
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aW:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[398])))
	t = Fn3686(m, j6)
	a = m.M
	if t == 0 {
		c = 1001
		goto a
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[408])))
	aI = Fn3686(m, j8)
	a = m.M
	if aI == 0 {
		y = t
		z = 0
		A = 1001
		goto c
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ka = m.G28
	if j9 == ka {
		goto cV
	}
	aJ = t
	b0 = 0
	gc = b | 4
	gd = -2147483645
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	a6 = Fn3687(m, aJ, gc, gd)
	a = m.M
	Fn3674(m, b0)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gg {
		goto aY
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gh
	if gh != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	if a6 != 0 {
		goto cX
	}
	c = 1001
	goto a
cV:
	bY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f8 + 1
cY:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < f9 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = f9 + 1
cZ:
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aZ:
	aJ = bY
	b0 = bZ
	gc = b
	gd = 4
	goto cW
cX:
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[398])))
	u = Fn3686(m, ke)
	a = m.M
	if u == 0 {
		c = 1002
		goto a
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[408])))
	aK = Fn3686(m, kg)
	a = m.M
	if aK == 0 {
		o = u
		p = 1002
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ki = m.G28
	if kh == ki {
		goto c0
	}
	aL = u
	b3 = 0
	gp = b | 4
	gq = -2147483645
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	a7 = Fn3687(m, aL, gp, gq)
	a = m.M
	Fn3674(m, b3)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	gt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gt {
		goto a2
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gu
	if gu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	if a7 != 0 {
		goto c2
	}
	c = 1002
	goto a
c0:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gk + 1
c3:
	gl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gl {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gl + 1
c4:
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto a3
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	aL = b1
	b3 = b2
	gp = b
	gq = 4
	goto c1
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a4:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[398])))
	v = Fn3686(m, km)
	a = m.M
	if v == 0 {
		c = 1003
		goto a
	}
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[408])))
	aM = Fn3686(m, ko)
	a = m.M
	if aM == 0 {
		Y = 0
		Z = 1003
		aa = v
		goto d
	}
	kp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kq = m.G28
	if kp == kq {
		goto c5
	}
	gB = b | 4
	b6 = 0
	aN = v
	gC = -2147483645
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	a8 = Fn3687(m, aN, gB, gC)
	a = m.M
	Fn3674(m, b6)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a6:
	if a8 != 0 {
		goto c7
	}
	c = 1003
	goto a
c5:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gx {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gx + 1
c8:
	gy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gy {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gy + 1
c9:
	gz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	gB = b
	b6 = b5
	aN = b4
	gC = 4
	goto c6
c7:
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a8
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[398])))
	w = Fn3686(m, ku)
	a = m.M
	if w == 0 {
		c = 1004
		goto a
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[418])))
	aO = Fn3686(m, kw)
	a = m.M
	if aO == 0 {
		y = w
		z = 0
		A = 1004
		goto c
	}
	kx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ky = m.G28
	if kx == ky {
		goto da
	}
	aP = w
	b9 = 0
	gN = b | 4
	gO = -2147483645
db:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	a9 = Fn3687(m, aP, gN, gO)
	a = m.M
	Fn3674(m, b9)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto a9
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gQ
	if gQ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a9:
	gR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gR {
		goto ba
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gS
	if gS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ba:
	if a9 != 0 {
		goto dc
	}
	c = 1004
	goto a
da:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gJ + 1
dd:
	gK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gK {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gK + 1
de:
	gL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gL {
		goto bb
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gM
	if gM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bb:
	aP = b7
	b9 = b8
	gN = b
	gO = 4
	goto db
dc:
	gT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gT {
		goto bc
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gU
	if gU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bc:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[398])))
	x = Fn3686(m, kC)
	a = m.M
	if x == 0 {
		c = 1005
		goto a
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[419])))
	aQ = Fn3686(m, kE)
	a = m.M
	if aQ == 0 {
		o = x
		p = 1005
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kG = m.G28
	if kF == kG {
		goto df
	}
	aR = x
	cc = 0
	gZ = b | 4
	g0 = -2147483645
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	ba = Fn3687(m, aR, gZ, g0)
	a = m.M
	Fn3674(m, cc)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto bd
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bd:
	g3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
be:
	if ba != 0 {
		goto dh
	}
	c = 1005
	goto a
df:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gV {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gV + 1
di:
	gW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gW {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gW + 1
dj:
	gX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gX {
		goto bf
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gY
	if gY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	aR = ca
	cc = cb
	gZ = b
	g0 = 4
	goto dg
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g5 {
		goto bg
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = g6
	if g6 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bg:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[398])))
	f = Fn3686(m, kK)
	a = m.M
	if f == 0 {
		c = 1006
		goto a
	}
	cd = 0
	ce = 1006
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[421])))
	C = Fn3686(m, kM)
	a = m.M
	if C == cd {
		Y = cd
		Z = ce
		aa = f
		goto d
	}
	cf = m.Env.PyFloat_FromDouble(m, float64(0.3333333333333333))
	a = m.M
	if cf == 0 {
		bc = C
		bd = cd
		be = ce
		aT = f
		goto i
	}
	B = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if B == 0 {
		bc = C
		bd = cf
		be = ce
		aT = f
		goto i
	}
	kN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[422])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g7 {
		g8 = cg
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = g7 + 1
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[422])))
	g8 = kP
dk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g8
	kQ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[423])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g9 {
		ha = ch
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = g9 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[423])))
	ha = kS
dl:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ha
	kT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kU = m.G28
	if kT == kU {
		goto dm
	}
	ck = 0
	aS = f
	hf = b | 4
	hg = -2147483645
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	bb = Fn3687(m, aS, hf, hg)
	a = m.M
	Fn3674(m, ck)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto bh
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto bi
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		goto bj
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	if bb != 0 {
		goto do
	}
	c = 1006
	goto a
dm:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hb {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hb + 1
dp:
	hc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hc {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hc + 1
dq:
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hd {
		goto bk
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = he
	if he != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bk:
	ck = cj
	aS = ci
	hf = b
	hg = 4
	goto dn
do:
	hn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hn {
		goto bl
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ho
	if ho != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	hp = m.G5
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < hq {
		cl = hp
		goto t
	}
	hr = m.G5
	*(*int32)(unsafe.Add(a, uint32(hr))) = hq + 1
	cl = hr
	goto t
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, lq, b, lr, eC, eD, fR, eE, ls, lt, aq, do, lu, lv, lw, dp int32
	var fS, n, lx, fT, ly, fU, lz, dq, lA, lB, lC, fV, fW, lD, h, o int32
	var aa, lE, fX, lF, lG, j, ai, fY, lH, fZ, lI, f0, lJ, lK, u, lL int32
	var ar, lM, f1, lN, lO, lP, D, f2, f3, lQ, lR, f4, lS, f5, f6, f7 int32
	var f8, as, lT, f9, lU, lV, eF, eG, ga, gb, lW, dr, ds, dt, eH, eI int32
	var lX, p, gc, gd, ge, gf, gg, lY, gh, e, du, dv, c, d, lZ, l4 int32
	var eJ, gi, l5, eK, eL, gj, l6, gk, l7, eM, l8, eN, gl, l9, eO, ma int32
	var mb, eP, gm, gn, eQ, gp, eR, gq, gr, mc, md, me, dw, gs, gt, gu int32
	var gv, gw, gx, mf, eS, mg, bw, gy, gz, mh, mi, mj, gA, E, gB, mk int32
	var eT, ml, bx, gC, gD, mm, mn, mo, gE, at, mp, mq, eU, eV, gF, gG int32
	var gH, gI, gJ, au, gK, aF, mr, av, gL, eW, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, eX, gU, gV, gW, aw, q, ms, mt, gX, mu, gY, mv, mw, aG int32
	var eY, gZ, g0, mx, g1, my, eZ, mz, by, g2, g3, mA, mB, mC, g4, B int32
	var g5, mD, e0, mE, bz, g6, g7, mF, mG, mH, g8, F, mI, g9, mJ, ha int32
	var mK, mL, ab, bA, mM, mN, dx, bB, hb, hc, hd, he, mO, hf, e1, mP int32
	var hg, bC, hh, ax, hi, bD, hj, G, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, mQ, mR, hu, dy, hv, mS, hw, mT, mU, mV, e2, dz, hx, hy int32
	var hz, hA, mW, hB, mX, hC, mY, mZ, ay, g, hD, hE, hF, hG, hH, m0 int32
	var e3, m1, bE, hI, hJ, m2, m3, m4, hK, H, hL, m5, e4, m6, bF, hM int32
	var hN, m7, m8, m9, hO, az, na, nb, e5, e6, hP, hQ, hR, hS, hT, hU int32
	var aA, aH, nc, aB, hV, I, hW, hX, hY, hZ, h0, h1, h2, h3, e7, h4 int32
	var h5, h6, aI, nd, ne, h7, dA, h8, nf, h9, ng, nh, ni, e8, dB, ia int32
	var ib, ic, id, nj, ie, nk, ig, nl, nm, aJ, e9, nn, no, C, ih, ii int32
	var np, nq, ij, ik, il, im, in, dC, nr, io, ip, ns, fa, dD, dE, dF int32
	var iq, k, dG, bG, fb, i, v, w, x, ac, nt, nu, ir, nv, fc, is int32
	var fd, it, fe, iu, ff, iv, iw, nw, nx, ny, ix, iy, iz, l, dH, iA int32
	var nz, nA, iB, iC, dI, iD, nB, fg, dJ, iE, nC, iF, fh, iG, iH, bH int32
	var nD, nE, nF, nG, iI, iJ, iK, nH, nI, nJ, dK, iL, dL, iM, fi, iN int32
	var iO, iP, iQ, fj, bI, bJ, bK, iR, iS, A, iT, iU, nK, nL, dM, aK int32
	var iV, nM, aL, nN, bL, iW, nO, nP, iX, iY, iZ, i0, i1, i2, s, z int32
	var y, i3, i4, i5, i6, i7, i8, aj, i9, nQ, nR, ja, jb, aC, aD, jc int32
	var jd, je, jf, nS, nT, nU, nV, nW, fk, nX, nY, jg, fl, nZ, jh, ji int32
	var jj, ad, n0, jk, jl, jm, n1, n2, jn, n3, n4, n5, n6, jo, dN, jp int32
	var jq, jr, js, jt, ju, aM, n7, n8, n9, aN, dO, dP, dQ, jv, jw, jx int32
	var jy, jz, fm, fn, fo, jA, jB, oa, ob, oc, od, oe, jC, dR, jD, jE int32
	var fp, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, fq, dS int32
	var dT, fr, jS, jT, jU, jV, jW, aO, bM, t, of, og, bN, bO, jX, bP int32
	var jY, jZ, j0, bQ, dU, oh, oi, oj, ok, ol, j1, j2, j3, om, on, oo int32
	var ae, j4, j5, j6, op, fs, aE, bR, j7, oq, j8, j9, or, os, ot, ou int32
	var ov, ft, fu, fv, ka, kb, r, f, kc, kd, ke, kf, fw, kg, kh, ow int32
	var ki, kj, ox, oy, oz, oA, kk, af, oB, oC, oD, oE, oF, fx, kl, km int32
	var kn, fy, oG, fz, ko, kp, oH, oI, ag, oJ, oK, oL, oM, oN, fA, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, oO, kz, fB, fC, ak, al, am, an int32
	var ao, ap, ah, dV, dW, dX, aP, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, J, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var kS, kT, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, kU, kV, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, kW, kX, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, kY, kZ, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, k0, k1, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, k2, db, dc, bv, dd, de, df, dg, dh, di, dj, dk, dl, k3, k4 int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, eB, ln, lo, lp, dm, dn int32
	var oP int64
	var oQ float64
	_, _, _, _, _, _, _, _, _ = lw, lC, lP, nG, nJ, oe, om, oo, ot
	fQ = 0
	lq = m.G0
	b = lq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fQ
	lr = m.G1
	oP = *(*int64)(unsafe.Add(a, uint32(lr)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oP
	if l3 == fQ {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eC < 0 {
		goto e
	}
	if eC == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dq + 44187
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq + 102944
	lA = m.G15
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, dq+102398, b+112)
	a = m.M
e:
	lp = m.G1
	Fn5439(m, lp+44154, 63, lp+1454)
	a = m.M
	dm = b
	dn = 0
g:
	m.G0 = dm + 208
	return dn
Z:
	o = 0
	if h != 0 {
		goto bt
	}
	aa = 0
	bi = aa
	bj = aa
	bk = b
	bl = aa
	bm = aa
	bn = h
	bo = o
	bp = 64
	bq = aa
	br = aa
	bs = aa
	bt = aa
	bu = aa
f:
	k2 = m.G1
	Fn5439(m, k2+44154, bp, k2+1454)
	a = m.M
	db = bi
	dc = bj
	bv = bk
	dd = bl
	de = bm
	df = bn
	dg = bo
	dh = bq
	di = br
	dj = bs
	dk = bt
	dl = bu
bu:
	if df == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
s:
	if dl == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
t:
	if dk == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
u:
	if db == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
v:
	if dd == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
w:
	if dc == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	if de == 0 {
		goto y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lf {
		goto y
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lg
	if lg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
y:
	if dj == 0 {
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto z
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
z:
	if di == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lk
	if lk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
A:
	if dh == 0 {
		goto B
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ll {
		goto B
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lm
	if lm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
B:
	eB = *(*int32)(unsafe.Add(a, uint32(bv)+172))
	if eB == 0 {
		dm = bv
		dn = dg
		goto g
	}
	ln = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ln {
		dm = bv
		dn = dg
		goto g
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lo
	if lo != 0 {
		dm = bv
		dn = dg
		goto g
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	dm = bv
	dn = dg
	goto g
bv:
	lD = m.Env.PyObject_GetAttr(m, n, fT)
	a = m.M
	h = lD
	goto Z
bw:
	if aq == 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto e
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
C:
	lx = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[425])))
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fU == 0 {
		goto bv
	}
	lz = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, n, fT)
	a = m.M
	h = lz
	goto Z
X:
	if l2 != 1 {
		goto bs
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	fS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	n = dp
	goto C
Y:
	eE = 0
	ls = m.G1
	lt = Fn5526(m, l3, l1+l2<<2, b+176, eE, b+172, l2, eC, ls+44187, eE)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lt < eE {
		goto bw
	}
	if l2 != 0 {
		n = aq
		goto C
	}
	if aq != 0 {
		n = aq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do + 44187
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = do + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = do + 102944
	lu = m.G15
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, do+102398, b+144)
	a = m.M
	goto e
br:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < fR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = fR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eD
	goto Y
bt:
	lE = m.G5
	fX = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fX {
		goto bz
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = fX + 1
bz:
	lG = m.G5
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		ai = 0
		bi = ai
		bj = ai
		bk = b
		bl = ai
		bm = ai
		bn = h
		bo = o
		bp = 66
		bq = ai
		br = ai
		bs = ai
		bt = ai
		bu = lG
		goto f
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fY
	lH = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[426])))
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if f0 == fY {
		goto bA
	}
	lJ = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, n, fZ)
	a = m.M
	u = lJ
bB:
	lL = m.G5
	if u != 0 {
		goto bC
	}
	ar = 0
	bi = ar
	bj = ar
	bk = b
	bl = ar
	bm = ar
	bn = h
	bo = o
	bp = 68
	bq = ar
	br = ar
	bs = ar
	bt = j
	bu = lL
	goto f
bA:
	lK = m.Env.PyObject_GetAttr(m, n, fZ)
	a = m.M
	u = lK
	goto bB
bC:
	lM = m.G5
	if u != lM {
		goto bD
	}
	f1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f1 + 16104
	lN = m.G4
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, f1+102649, b)
	a = m.M
	D = 0
	f2 = m.G5
	aQ = D
	aR = D
	aS = D
	aT = f2
	aU = 68
	aV = D
	aW = D
	aX = D
	aY = f2
	aZ = D
	a0 = D
	a1 = D
	a2 = D
	a3 = D
D:
	kS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kS {
		b6 = aQ
		b7 = aR
		b8 = aS
		b9 = aU
		ca = aV
		cb = aW
		cc = aX
		cd = aY
		ce = aZ
		cf = a0
		cg = a1
		ch = a2
		ci = a3
		goto E
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kT
	if kT != 0 {
		b6 = aQ
		b7 = aR
		b8 = aS
		b9 = aU
		ca = aV
		cb = aW
		cc = aX
		cd = aY
		ce = aZ
		cf = a0
		cg = a1
		ch = a2
		ci = a3
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	b6 = aQ
	b7 = aR
	b8 = aS
	b9 = aU
	ca = aV
	cb = aW
	cc = aX
	cd = aY
	ce = aZ
	cf = a0
	cg = a1
	ch = a2
	ci = a3
E:
	if ce == 0 {
		cw = b6
		cx = b7
		cy = b8
		cz = b9
		cA = ca
		cB = cb
		cC = cc
		cD = cd
		cE = cf
		cF = cg
		cG = ch
		cH = ci
		goto F
	}
	cj = b6
	ck = b7
	cl = b8
	cm = b9
	cn = ca
	co = cb
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	ct = cg
	cu = ch
	cv = ci
aa:
	kU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kU {
		cw = cj
		cx = ck
		cy = cl
		cz = cm
		cA = cn
		cB = co
		cC = cp
		cD = cq
		cE = cs
		cF = ct
		cG = cu
		cH = cv
		goto F
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kV
	if kV != 0 {
		cw = cj
		cx = ck
		cy = cl
		cz = cm
		cA = cn
		cB = co
		cC = cp
		cD = cq
		cE = cs
		cF = ct
		cG = cu
		cH = cv
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	cw = cj
	cx = ck
	cy = cl
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cs
	cF = ct
	cG = cu
	cH = cv
F:
	if cF == 0 {
		cI = cw
		cJ = cx
		cK = b
		cL = cy
		cM = h
		cN = o
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = j
		cT = cD
		cU = cE
		cV = cG
		cW = cH
		goto G
	}
	d8 = cw
	d9 = cx
	ea = b
	eb = cy
	ec = h
	ed = o
	ee = cz
	ef = cA
	eg = cB
	eh = cC
	ei = j
	ej = cD
	ek = cE
	el = cF
	em = cG
	en = cH
bE:
	kW = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kW {
		cI = d8
		cJ = d9
		cK = ea
		cL = eb
		cM = ec
		cN = ed
		cO = ee
		cP = ef
		cQ = eg
		cR = eh
		cS = ei
		cT = ej
		cU = ek
		cV = em
		cW = en
		goto G
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = kX
	if kX != 0 {
		cI = d8
		cJ = d9
		cK = ea
		cL = eb
		cM = ec
		cN = ed
		cO = ee
		cP = ef
		cQ = eg
		cR = eh
		cS = ei
		cT = ej
		cU = ek
		cV = em
		cW = en
		goto G
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	cI = d8
	cJ = d9
	cK = ea
	cL = eb
	cM = ec
	cN = ed
	cO = ee
	cP = ef
	cQ = eg
	cR = eh
	cS = ei
	cT = ej
	cU = ek
	cV = em
	cW = en
G:
	if cI == 0 {
		a4 = cJ
		a5 = cK
		a6 = cL
		a7 = cM
		a8 = cN
		a9 = cO
		ba = cP
		bb = cQ
		bc = cR
		bd = cS
		be = cT
		bf = cU
		bg = cV
		bh = cW
		goto h
	}
	K = cI
	L = cJ
	N = cK
	O = cL
	P = cM
	Q = cN
	R = cO
	S = cP
	T = cQ
	U = cR
	V = cS
	W = cT
	X = cU
	Y = cV
	Z = cW
c:
	kY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kY {
		a4 = L
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		goto h
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kZ
	if kZ != 0 {
		a4 = L
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	a4 = L
	a5 = N
	a6 = O
	a7 = P
	a8 = Q
	a9 = R
	ba = S
	bb = T
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
h:
	if bf == 0 {
		eo = a4
		ep = a5
		eq = a6
		er = a7
		es = a8
		et = a9
		eu = ba
		ev = bb
		ew = bc
		ex = bd
		ey = be
		ez = bg
		eA = bh
		goto H
	}
	cX = a4
	cY = a5
	cZ = a6
	c0 = a7
	c1 = a8
	c2 = a9
	c3 = ba
	c4 = bb
	c5 = bc
	c6 = bd
	c7 = be
	c8 = bf
	c9 = bg
	da = bh
ab:
	k0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k0 {
		eo = cX
		ep = cY
		eq = cZ
		er = c0
		es = c1
		et = c2
		eu = c3
		ev = c4
		ew = c5
		ex = c6
		ey = c7
		ez = c9
		eA = da
		goto H
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k1
	if k1 != 0 {
		eo = cX
		ep = cY
		eq = cZ
		er = c0
		es = c1
		et = c2
		eu = c3
		ev = c4
		ew = c5
		ex = c6
		ey = c7
		ez = c9
		eA = da
		goto H
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	eo = cX
	ep = cY
	eq = cZ
	er = c0
	es = c1
	et = c2
	eu = c3
	ev = c4
	ew = c5
	ex = c6
	ey = c7
	ez = c9
	eA = da
H:
	fD = eo
	fE = ep
	fF = eq
	fG = ez
	fH = er
	fI = es
	fJ = et
	fK = eu
	fL = ev
	fM = ew
	fN = ex
	fO = ey
	fP = eA
ac:
	bi = fD
	bj = fP
	bk = fE
	bl = fF
	bm = fG
	bn = fH
	bo = fI
	bp = fJ
	bq = fK
	br = fL
	bs = fM
	bt = fN
	bu = fO
	goto f
bD:
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lQ = m.G9
	lR = m.G1
	if f3 == lQ {
		goto bF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[427])))
	lS = m.G33
	if f3 != lS {
		goto bG
	}
bF:
	f5 = m.Env.PyDict_Size(m, u)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f6 <= 1073741823 {
		goto bH
	}
	dt = u
	eH = f5
	eI = 1
ad:
	lX = m.G5
	if dt != 0 {
		p = dt
		gc = eH
		gd = eI
		goto ae
	}
	kP = 0
	kQ = 68
	kR = lX
bI:
	J = 0
	bS = J
	bT = kP
	bU = J
	bV = u
	bW = kQ
	bX = J
	bY = J
	bZ = J
	b0 = kR
	b1 = J
	b2 = J
	b3 = J
	b4 = J
	b5 = J
I:
	if bV == 0 {
		b6 = bS
		b7 = bT
		b8 = bU
		b9 = bW
		ca = bX
		cb = bY
		cc = bZ
		cd = b0
		ce = b1
		cf = b2
		cg = b3
		ch = b4
		ci = b5
		goto E
	}
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	aU = bW
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = b1
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	goto D
ae:
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	gg = b + 176 | 4
	lY = m.G5
	gh = 0
	e = lY
	du = gh
	dv = gh
J:
	c = du
	d = dv
bJ:
	if gd == 0 {
		goto bK
	}
	lZ = m.Env.PyDict_Size(m, p)
	a = m.M
	if gc != lZ {
		goto bL
	}
	l4 = m.Env.PyDict_Next(m, p, b+200, b+176, b+204)
	a = m.M
	if l4 == 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gi = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < gi {
		eK = eJ
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = gi + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eK = l5
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gj = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < gj {
		r = eL
		f = eK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = gj + 1
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	r = l6
	f = eK
d:
	if c == 0 {
		goto K
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kc {
		goto K
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kd
	if kd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ke {
		goto L
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kf
	if kf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		kh = fw
		goto bN
	}
	kg = fw + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = kg
	kh = kg
bN:
	ow = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[428])))
	if f == ki {
		fz = kh
		goto bO
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ox = m.G25
	if kj != ox {
		goto bP
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if oy&-6 != 8 {
		goto ag
	}
	oz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fy = base.B2i32(oz == 500)
ah:
	if fy == 0 {
		goto ag
	}
	oG = *(*int32)(unsafe.Add(a, uint32(f)))
	fz = oG
bO:
	if 1073741823 < fz {
		goto M
	}
	ko = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ko
	if ko != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	kv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = kv + 1
bQ:
	kw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kw {
		e = r
		du = f
		dv = r
		goto J
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kx
	if kx != 0 {
		e = r
		du = f
		dv = r
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = r
	du = f
	dv = r
	goto J
ai:
	p = as
	gc = 0
	gd = 0
	goto ae
bG:
	if f4 == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	f8 = 0
	as = m.Env.PyObject_VectorcallMethod(m, f4, b+176, int32(-2147483647), f8)
	a = m.M
	lT = m.G5
	if as != 0 {
		goto bS
	}
	kP = f8
	kQ = 68
	kR = lT
	goto bI
bH:
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = f6 + f7
	dt = u
	eH = f5
	eI = f7
	goto ad
i:
	dt = dr
	eH = ds
	eI = 0
	goto ad
bR:
	lW = m.Env.PyObject_GetIter(m, u)
	a = m.M
	dr = lW
	ds = 0
	goto i
bS:
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lU = m.G29
	if f9 == lU {
		goto ai
	}
	lV = m.G12
	if f9 == lV {
		goto ai
	}
	eF = m.Env.PyObject_GetIter(m, as)
	a = m.M
	eG = 0
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		dr = eF
		ds = eG
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		dr = eF
		ds = eG
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	dr = eF
	ds = eG
	goto i
aj:
	bS = kC
	bT = kD
	bU = kF
	bV = kE
	bW = kG
	bX = kH
	bY = kI
	bZ = kJ
	b0 = e
	b1 = kK
	b2 = kL
	b3 = kM
	b4 = kN
	b5 = kO
	goto I
j:
	kA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kA {
		goto ak
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kB
	if kB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ak:
	kC = d7
	kD = dV
	kE = dW
	kF = dX
	kG = dZ
	kH = d0
	kI = d1
	kJ = d2
	kK = d6
	kL = d3
	kM = dY
	kN = d4
	kO = d5
	goto aj
b:
	ah = 0
	dV = al
	dW = ah
	dX = am
	aP = an
	dY = ah
	dZ = ao
	d0 = ah
	d1 = ah
	d2 = ah
	d3 = ah
	d4 = ah
	d5 = ap
	d6 = ah
	d7 = ah
	goto j
N:
	ak = 0
	dV = f
	dW = f
	dX = r
	aP = p
	dY = ak
	dZ = fB
	d0 = ak
	d1 = ak
	d2 = ak
	d3 = ak
	d4 = ak
	d5 = fC
	d6 = ak
	d7 = ak
	goto j
al:
	fB = kz
	fC = 0
	goto N
bT:
	al = f
	am = r
	an = p
	ao = 72
	ap = ky
	goto b
k:
	of = *(*int32)(unsafe.Add(a, uint32(t)+4))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(of)+87)))
	if og&4 == 0 {
		goto bU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bN != 2 {
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jX {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jX + 1
bW:
	bP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jY + 1
bX:
	jZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jZ {
		r = bP
		f = bO
		goto d
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j0
	if j0 != 0 {
		r = bP
		f = bO
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = bP
	f = bO
	goto d
am:
	al = c
	am = d
	an = p
	ao = 68
	ap = 0
	goto b
an:
	bM = 0
	bi = c
	bj = bM
	bk = b
	bl = d
	bm = bM
	bn = h
	bo = o
	bp = 74
	bq = bM
	br = bM
	bs = bM
	bt = j
	bu = e
	goto f
ao:
	aO = 0
	cj = aO
	ck = c
	cl = d
	cm = jT
	cn = aO
	co = aO
	cp = aO
	cq = e
	cr = jU
	cs = aO
	ct = aO
	cu = jV
	cv = jW
	goto aa
ap:
	jS = 0
	jT = 74
	jU = E
	jV = jS
	jW = jS
	goto ao
l:
	fr = 0
	bi = c
	bj = q
	bk = b
	bl = d
	bm = fr
	bn = h
	bo = o
	bp = dS
	bq = dT
	br = fr
	bs = fr
	bt = j
	bu = e
	goto f
aq:
	dS = 76
	dT = eY
	goto l
ar:
	fq = 0
	K = jN
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = jO
	S = fq
	T = fq
	U = jP
	V = j
	W = e
	X = fq
	Y = jQ
	Z = jR
	goto c
as:
	jN = jJ
	jO = jK
	jP = 0
	jQ = jL
	jR = jM
	goto ar
at:
	jJ = B
	jK = 76
	jL = 0
	jM = q
	goto as
au:
	jT = jG
	jU = jH
	jV = jI
	jW = q
	goto ao
av:
	jG = 76
	jH = G
	jI = jF
	goto au
aw:
	fp = 0
	fD = c
	fE = b
	fF = d
	fG = fp
	fH = h
	fI = o
	fJ = jD
	fK = jE
	fL = fp
	fM = fp
	fN = j
	fO = e
	fP = g
	goto ac
ax:
	jD = 78
	jE = 0
	goto aw
ay:
	dR = 0
	cX = c
	cY = b
	cZ = d
	c0 = h
	c1 = o
	c2 = 78
	c3 = dR
	c4 = dR
	c5 = dR
	c6 = j
	c7 = e
	c8 = H
	c9 = dR
	da = g
	goto ab
az:
	jJ = I
	jK = 78
	jL = jC
	jM = g
	goto as
O:
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto aA
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jB
	if jB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	oa = Fn5534(m)
	a = m.M
	if oa != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn
	ob = m.G1
	oc = m.G35
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_Format(m, od, ob+44210, b+96)
	a = m.M
bY:
	kC = 0
	kD = c
	kE = fm
	kF = d
	kG = 81
	kH = v
	kI = w
	kJ = x
	kK = 0
	kL = k
	kM = aK
	kN = i
	kO = g
	goto aj
aB:
	aQ = jv
	aR = c
	aS = d
	aT = aD
	aU = jw
	aV = jx
	aW = s
	aX = z
	aY = e
	aZ = jy
	a0 = k
	a1 = jz
	a2 = i
	a3 = g
	goto D
m:
	jv = dO
	jw = dP
	jx = y
	jy = dQ
	jz = 0
	goto aB
aC:
	dO = jl
	dP = jm
	dQ = ad
	goto m
bZ:
	aN = 0
	dV = c
	dW = ab
	dX = d
	aP = bB
	dY = F
	dZ = 76
	d0 = aN
	d1 = aN
	d2 = aN
	d3 = aN
	d4 = aN
	d5 = q
	d6 = aN
	d7 = dx
	goto j
bL:
	n7 = m.G1
	n8 = m.G6
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	m.Env.PyErr_SetString(m, n9, n7+38869)
	a = m.M
	goto am
a:
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gv {
		goto aD
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gw
	if gw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aD:
	gx = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[429])))
	eS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[430])))
	mg = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mf, eS, mg)
	a = m.M
	if bw == 0 {
		goto b0
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gy {
		E = bw
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gy + 1
	E = bw
aE:
	gB = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[429])))
	eT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[431])))
	ml = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mk, eT, ml)
	a = m.M
	if bx == 0 {
		goto b1
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gC {
		at = bx
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gC + 1
	at = bx
aF:
	mp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mq = m.G28
	if mp == mq {
		goto b2
	}
	gJ = -2147483647
	au = 0
	gK = gg
	aF = E
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	mr = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[432])))
	if av == 0 {
		gU = au
		gV = aF
		gW = at
		goto b4
	}
	gL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gL + 1
b5:
	eW = m.Env.PyObject_Vectorcall(m, aF, gK, gJ, av)
	a = m.M
	if au == 0 {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gM {
		goto P
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gN
	if gN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	gO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gO {
		goto aG
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gP
	if gP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	gQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gQ {
		goto aH
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gR
	if gR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	gS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gS {
		goto aI
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT
	if gT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	if eW != 0 {
		goto b6
	}
	eX = 0
	gU = eX
	gV = eX
	gW = eX
b4:
	aw = 0
	bS = aw
	bT = c
	bU = d
	bV = gU
	bW = 74
	bX = aw
	bY = aw
	bZ = aw
	b0 = e
	b1 = gV
	b2 = aw
	b3 = gW
	b4 = aw
	b5 = aw
	goto I
bK:
	gk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l7 = m.G29
	if gk != l7 {
		goto b7
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	l8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if l8 <= eM {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(p+16+eM<<2)))
	gl = *(*int32)(unsafe.Add(a, uint32(eN)))
	if gl < 1073741824 {
		gn = gl
		eQ = eN
		goto aJ
	}
	t = eN
	goto k
b8:
	gp = m.Env.PyIter_Next(m, p)
	a = m.M
	if gp != 0 {
		t = gp
		goto k
	}
	eR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(eR)+88))
	if gq == 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gr == 0 {
		goto a
	}
	mc = m.G30
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn5471(m, gr, md)
	a = m.M
	if me == 0 {
		goto am
	}
	dw = *(*int32)(unsafe.Add(a, uint32(eR)+88))
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(eR)+88)) = gs
	if dw == gs {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gt {
		goto a
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = gu
	if gu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gn + 1
	t = eQ
	goto k
b7:
	l9 = m.G12
	if gk != l9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ma = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ma <= eO {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO + 1
	mb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(mb+eO<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741824 <= gm {
		t = eP
		goto k
	}
	gn = gm
	eQ = eP
	goto aJ
b0:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto b9
	}
	mh = m.G17
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_GivenExceptionMatches(m, gz, mi)
	a = m.M
	if mj == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	gA = Fn5441(m, eS)
	a = m.M
	if gA == 0 {
		goto an
	}
	E = gA
	goto aE
b1:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto ca
	}
	mm = m.G17
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, gD, mn)
	a = m.M
	if mo == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	gE = Fn5441(m, eT)
	a = m.M
	if gE == 0 {
		goto ap
	}
	at = gE
	goto aF
b2:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < gF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = gF + 1
cb:
	gG = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < gG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = gG + 1
cc:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gH {
		goto aK
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gI
	if gI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aK:
	gJ = 2
	au = eV
	gK = b + 176
	aF = eU
	goto b3
b6:
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		al = c
		am = d
		an = eW
		ao = 74
		ap = 0
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(ms))) = eW
	mt = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[433])))
	mu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gY == 0 {
		goto cd
	}
	mv = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, n, gX)
	a = m.M
	aG = mv
ce:
	eY = 0
	if aG != 0 {
		goto cf
	}
	dS = 75
	dT = eY
	goto l
cd:
	mw = m.Env.PyObject_GetAttr(m, n, gX)
	a = m.M
	aG = mw
	goto ce
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gZ {
		goto aL
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g0
	if g0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	mx = m.G5
	if aG == mx {
		goto n
	}
	g1 = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[429])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[430])))
	mz = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, my, eZ, mz)
	a = m.M
	if by == 0 {
		goto cg
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g2 {
		B = by
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g2 + 1
	B = by
aM:
	g5 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[429])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[434])))
	mE = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mD, e0, mE)
	a = m.M
	if bz == 0 {
		goto ch
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g6 {
		F = bz
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g6 + 1
	F = bz
aN:
	mI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[433])))
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if ha == 0 {
		goto ci
	}
	mK = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, n, g9)
	a = m.M
	ab = mK
cj:
	if ab != 0 {
		goto ck
	}
	bA = 0
	d8 = B
	d9 = c
	ea = b
	eb = d
	ec = h
	ed = o
	ee = 76
	ef = bA
	eg = bA
	eh = bA
	ei = j
	ej = e
	ek = bA
	el = F
	em = bA
	en = q
	goto bE
cl:
	aM = 0
	aQ = B
	aR = c
	aS = d
	aT = ab
	aU = 76
	aV = aM
	aW = aM
	aX = aM
	aY = e
	aZ = aM
	a0 = aM
	a1 = F
	a2 = aM
	a3 = q
	goto D
n:
	mW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[435])))
	mX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hC == 0 {
		goto cm
	}
	mY = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, n, hB)
	a = m.M
	ay = mY
cn:
	if ay != 0 {
		goto co
	}
	dS = 77
	dT = eY
	goto l
cg:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cp
	}
	mA = m.G17
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, g3, mB)
	a = m.M
	if mC == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	g4 = Fn5441(m, eZ)
	a = m.M
	if g4 == 0 {
		goto aq
	}
	B = g4
	goto aM
ch:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto cq
	}
	mF = m.G17
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, g7, mG)
	a = m.M
	if mH == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	g8 = Fn5441(m, e0)
	a = m.M
	if g8 == 0 {
		goto at
	}
	F = g8
	goto aN
ci:
	mL = m.Env.PyObject_GetAttr(m, n, g9)
	a = m.M
	ab = mL
	goto cj
ck:
	mM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mN = m.G28
	if mM != mN {
		goto cr
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hb + 1
cs:
	hc = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hc {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hc + 1
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hd {
		goto aO
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = he
	if he != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	mO = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[436])))
	if hf == 0 {
		goto bZ
	}
	bC = bB
	hh = b + 176
	ax = hf
	hi = 2
	bD = dx
cu:
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hj + 1
cv:
	G = m.Env.PyObject_Vectorcall(m, bD, hh, hi, ax)
	a = m.M
	if bC == 0 {
		goto Q
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	hm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hm {
		goto aP
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hn
	if hn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	ho = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ho {
		goto aQ
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hp
	if hp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hq {
		goto aR
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hr
	if hr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aR:
	hs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hs {
		goto aS
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ht
	if ht != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aS:
	if G != 0 {
		goto cw
	}
	dS = 76
	dT = 0
	goto l
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	mP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[436])))
	if hg == e1 {
		goto cl
	}
	bC = e1
	hh = b + 180
	ax = hg
	hi = -2147483647
	bD = B
	goto cu
cw:
	mQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mR = m.G12
	if mQ != mR {
		goto cx
	}
	hu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hu <= dy {
		goto aT
	}
	if dy <= hu>>1 {
		goto aT
	}
	hv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hv {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hv + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dy + 1
	mS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(mS+dy<<2))) = G
o:
	hz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hz {
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hA
	if hA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto n
cx:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	e2 = 0
	dz = m.Env.PyObject_VectorcallMethod(m, mV, b+176, int32(-2147483646), e2)
	a = m.M
	if dz == e2 {
		jF = e2
		goto av
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto o
aT:
	hw = 0
	mT = m.Env.PyList_Append(m, q, G)
	a = m.M
	if hw <= mT {
		goto o
	}
	jF = hw
	goto av
cm:
	mZ = m.Env.PyObject_GetAttr(m, n, hB)
	a = m.M
	ay = mZ
	goto cn
co:
	g = m.Env.PyNumber_InPlaceAdd(m, q, ay)
	a = m.M
	if g == 0 {
		jG = 77
		jH = ay
		jI = 0
		goto au
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hD {
		goto aU
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hE
	if hE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	hF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hF {
		goto aV
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hG
	if hG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	hH = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[429])))
	e3 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[430])))
	m1 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, m0, e3, m1)
	a = m.M
	if bE == 0 {
		goto cz
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hI {
		H = bE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hI + 1
	H = bE
aW:
	hL = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[429])))
	e4 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[438])))
	m6 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, m5, e4, m6)
	a = m.M
	if bF == 0 {
		goto cA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hM {
		az = bF
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hM + 1
	az = bF
aX:
	na = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nb = m.G28
	if na == nb {
		goto cB
	}
	hT = -2147483647
	hU = gg
	aA = 0
	aH = H
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aA
	nc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[439])))
	if aB == 0 {
		h4 = az
		h5 = aA
		h6 = aH
		goto cD
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV + 1
cE:
	I = m.Env.PyObject_Vectorcall(m, aH, hU, hT, aB)
	a = m.M
	if aA == 0 {
		goto R
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hW {
		goto R
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hX
	if hX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto aY
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aY:
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h0 {
		goto aZ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h1
	if h1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h2 {
		goto a0
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h3
	if h3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	if I != 0 {
		goto cF
	}
	e7 = 0
	h4 = e7
	h5 = e7
	h6 = e7
cD:
	aI = 0
	bS = aI
	bT = c
	bU = d
	bV = h4
	bW = 78
	bX = aI
	bY = aI
	bZ = aI
	b0 = e
	b1 = h5
	b2 = h6
	b3 = aI
	b4 = aI
	b5 = g
	goto I
cz:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto cG
	}
	m2 = m.G17
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, hJ, m3)
	a = m.M
	if m4 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	hK = Fn5441(m, e3)
	a = m.M
	if hK == 0 {
		goto ax
	}
	H = hK
	goto aW
cA:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cH
	}
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, hN, m8)
	a = m.M
	if m9 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	hO = Fn5441(m, e4)
	a = m.M
	if hO == 0 {
		goto ay
	}
	az = hO
	goto aX
cB:
	e5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < hP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = hP + 1
cI:
	hQ = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < hQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = hQ + 1
cJ:
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	hT = 2
	hU = b + 176
	aA = e6
	aH = e5
	goto cC
cF:
	nd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ne = m.G12
	if nd != ne {
		goto cK
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h7 <= dA {
		goto a2
	}
	if dA <= h7>>1 {
		goto a2
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = h8 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dA + 1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(nf+dA<<2))) = I
p:
	ic = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ic {
		goto a3
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = id
	if id != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	nj = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[440])))
	nk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if ig == 0 {
		goto cM
	}
	nl = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, n, ie)
	a = m.M
	aJ = nl
cN:
	if aJ != 0 {
		goto cO
	}
	jD = 80
	jE = 0
	goto aw
cK:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	e8 = 0
	dB = m.Env.PyObject_VectorcallMethod(m, ni, b+176, int32(-2147483646), e8)
	a = m.M
	if dB == e8 {
		jC = e8
		goto az
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ia {
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ib
	if ib != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto p
a2:
	h9 = 0
	ng = m.Env.PyList_Append(m, g, I)
	a = m.M
	if h9 <= ng {
		goto p
	}
	jC = h9
	goto az
cM:
	nm = m.Env.PyObject_GetAttr(m, n, ie)
	a = m.M
	aJ = nm
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[441])))
	C = Fn5435(m, no, b+180, -2147483647, e9)
	a = m.M
	if C == 0 {
		ih = 0
		fD = c
		fE = b
		fF = d
		fG = aJ
		fH = h
		fI = o
		fJ = 81
		fK = e9
		fL = ih
		fM = ih
		fN = j
		fO = e
		fP = g
		goto ac
	}
	ii = *(*int32)(unsafe.Add(a, uint32(C)+4))
	np = m.G12
	if ii == np {
		goto cP
	}
	nq = m.G29
	if ii != nq {
		goto cQ
	}
cP:
	ij = *(*int32)(unsafe.Add(a, uint32(C)))
	if ij <= 1073741823 {
		goto cR
	}
	k = C
	dG = 0
	bG = 0
S:
	fb = 0
	i = aJ
	v = fb
	w = fb
	x = fb
	ac = dG
T:
	if bG != 0 {
		goto cS
	}
	nt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nu = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nt != nu {
		goto cT
	}
	if ir <= ac {
		goto q
	}
	nv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(nv+ac<<2)))
	is = *(*int32)(unsafe.Add(a, uint32(fc)))
	if is < 1073741824 {
		fe = fc
		iu = is
		goto a4
	}
	ff = fc
a5:
	l = ff
	dH = ac + 1
cU:
	iA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G29
	if iA == nz {
		goto cV
	}
	nA = m.G12
	if iA != nA {
		goto cW
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iB != 3 {
		bH = iB
		goto a6
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iD {
		fg = iC
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iD + 1
	nB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fg = nB
cX:
	dJ = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iE {
		iF = fg
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iE + 1
	nC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = nC
cY:
	fh = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if iG <= 1073741823 {
		iO = dJ
		iP = iG
		iQ = dI
		fj = fh
		goto a7
	}
	bI = dJ
	bJ = dI
	bK = fh
a8:
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iR {
		s = bI
		z = bJ
		y = bK
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iS
	if iS == 0 {
		iZ = l
		i0 = bI
		i1 = bJ
		i2 = bK
		goto a9
	}
	s = bI
	z = bJ
	y = bK
r:
	if x == 0 {
		goto U
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i3 {
		goto U
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i4
	if i4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	if w == 0 {
		goto V
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i5 {
		goto V
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i6
	if i6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i7 {
		goto W
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i8
	if i8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	aj = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto cZ
	}
	a4 = c
	a5 = b
	a6 = d
	a7 = h
	a8 = o
	a9 = 82
	ba = y
	bb = s
	bc = z
	bd = j
	be = e
	bf = k
	bg = i
	bh = g
	goto h
ba:
	if 1073741823 < fa {
		k = dD
		dG = dE
		bG = dF
		goto S
	}
	iq = fa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iq
	if iq != 0 {
		k = dD
		dG = dE
		bG = dF
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dD
	dG = dE
	bG = dF
	goto S
cQ:
	im = 81
	in = 0
	dC = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dC != 0 {
		goto c0
	}
	jN = C
	jO = im
	jP = in
	jQ = aJ
	jR = g
	goto ar
cR:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ik
	il = 0
	fa = ik
	dD = C
	dE = il
	dF = il
	goto ba
c0:
	nr = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nr)+112))
	if io == 0 {
		ip = 0
		K = C
		L = c
		N = b
		O = d
		P = h
		Q = o
		R = im
		S = ip
		T = ip
		U = in
		V = j
		W = e
		X = dC
		Y = aJ
		Z = g
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(C)))
	fa = ns
	dD = dC
	dE = -1
	dF = io
	goto ba
q:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto bb
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	iz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iz + 1
c1:
	db = c
	dc = g
	bv = b
	dd = d
	de = i
	df = h
	dg = i
	dh = v
	di = w
	dj = x
	dk = j
	dl = e
	goto bu
cS:
	iv = m.T0[bG].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if iv != 0 {
		l = iv
		dH = ac
		goto cU
	}
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto q
	}
	nw = m.G30
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = Fn5471(m, iw, nx)
	a = m.M
	if ny != 0 {
		goto c2
	}
	cX = c
	cY = b
	cZ = d
	c0 = h
	c1 = o
	c2 = 81
	c3 = v
	c4 = w
	c5 = x
	c6 = j
	c7 = e
	c8 = k
	c9 = i
	da = g
	goto ab
a4:
	*(*int32)(unsafe.Add(a, uint32(fe))) = iu + 1
	ff = fe
	goto a5
cT:
	if ir <= ac {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k+16+ac<<2)))
	it = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < it {
		ff = fd
		goto a5
	}
	fe = fd
	iu = it
	goto a4
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a9:
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	s = i0
	z = i1
	y = i2
	goto r
cW:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto c3
	}
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 81
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint32(fj))) = iP + 1
	bI = iO
	bJ = iQ
	bK = fj
	goto a8
c4:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iL {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iL + 1
c5:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < iM {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iM + 1
c6:
	fi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741824 <= iN {
		bI = dL
		bJ = dK
		bK = fi
		goto a8
	}
	iO = dL
	iP = iN
	iQ = dK
	fj = fi
	goto a7
a6:
	if bH < 4 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	nD = m.G1
	nE = m.G35
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, nD+102482, b+64)
	a = m.M
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 81
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
cV:
	iH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iH == 3 {
		goto c4
	}
	bH = iH
	goto a6
c7:
	iI = 81
	if bH < 0 {
		K = l
		L = c
		N = b
		O = d
		P = h
		Q = o
		R = iI
		S = v
		T = w
		U = x
		V = j
		W = e
		X = k
		Y = i
		Z = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	iJ = m.G1
	if bH == 1 {
		goto c8
	}
	iK = 21592
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ + iK
	nH = m.G35
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_Format(m, nI, iJ+44210, b+80)
	a = m.M
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = iI
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
c8:
	iK = 102944
	goto c9
c3:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bc:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(nL)+112))
	aK = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aK == 0 {
		iV = 0
		fm = iV
		fn = nK + 21592
		fo = iV
		goto O
	}
	nM = m.G1
	aL = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aL == 0 {
		fm = 0
		fn = nM + 102944
		fo = 1
		goto O
	}
	nN = m.G1
	bL = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bL == 0 {
		fm = aL
		fn = nN + 21592
		fo = 2
		goto O
	}
	iW = 0
	nO = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	nP = Fn5533(m, nO, 3)
	a = m.M
	if !(iW <= nP) {
		dV = c
		dW = aL
		dX = d
		aP = A
		dY = aK
		dZ = 81
		d0 = v
		d1 = w
		d2 = x
		d3 = k
		d4 = i
		d5 = g
		d6 = bL
		d7 = iW
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iX {
		s = aL
		z = aK
		y = bL
		goto r
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iY
	if iY != 0 {
		s = aL
		z = aK
		y = bL
		goto r
	}
	iZ = A
	i0 = aL
	i1 = aK
	i2 = bL
	goto a9
cZ:
	i9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i9 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i9 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = i
	nQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nR = m.G29
	if nQ != nR {
		goto db
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ja {
		aC = s
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja + 1
	aC = s
bd:
	aD = m.Env.PyNumber_Add(m, aj, aC)
	a = m.M
	if aD != 0 {
		goto dc
	}
	cj = aj
	ck = c
	cl = d
	cm = 82
	cn = y
	co = s
	cp = z
	cq = e
	cr = aC
	cs = k
	ct = 0
	cu = i
	cv = g
	goto aa
db:
	jb = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if jb != 0 {
		aC = jb
		goto bd
	}
	K = aj
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 82
	S = y
	T = s
	U = z
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
dc:
	jc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jc {
		goto be
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jd
	if jd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
be:
	je = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < je {
		goto bf
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jf
	if jf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bf:
	nS = m.G5
	if y == nS {
		nT = m.G1
		nU = m.G15
		nV = *(*int32)(unsafe.Add(a, uint32(nU)))
		m.Env.PyErr_SetString(m, nV, nT+55479)
		a = m.M
		nW = m.G5
		fk = 0
		jv = fk
		jw = 82
		jx = nW
		jy = fk
		jz = fk
		goto aB
	}
	nX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nY = m.G9
	if nX != nY {
		goto dd
	}
	jg = m.Env.PyDict_Copy(m, y)
	a = m.M
	if jg != 0 {
		ad = jg
		goto bg
	}
	ji = 82
	jj = 0
de:
	dO = 0
	dP = ji
	dQ = jj
	goto m
bg:
	n0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(n0)+64))
	if jk == 0 {
		goto df
	}
	jl = 0
	jm = 82
	n1 = m.G1
	n2 = m.Env.Py_EnterRecursiveCall(m, n1+10679)
	a = m.M
	if n2 != 0 {
		goto aC
	}
	jn = m.T0[jk].(func(*base.Module, int32, int32, int32) int32)(m, z, aD, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jn != 0 {
		dN = jn
		goto bh
	}
	n3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n3 != 0 {
		goto aC
	}
	n4 = m.G1
	n5 = m.G16
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	m.Env.PyErr_SetString(m, n6, n4+42561)
	a = m.M
	dO = jl
	dP = jm
	dQ = ad
	goto m
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	nZ = m.G9
	jh = Fn5435(m, nZ, b+180, -2147483647, fl)
	a = m.M
	if jh != 0 {
		ad = jh
		goto bg
	}
	ji = 82
	jj = fl
	goto de
bh:
	jp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jp {
		goto bi
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jq
	if jq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	jr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jr {
		goto bj
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = js
	if js != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bj:
	jt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jt {
		i = dN
		v = y
		w = s
		x = z
		ac = dH
		goto T
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ju
	if ju != 0 {
		i = dN
		v = y
		w = s
		x = z
		ac = dH
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	i = dN
	v = y
	w = s
	x = z
	ac = dH
	goto T
df:
	jo = m.Env.PyObject_Call(m, z, aD, ad)
	a = m.M
	if jo != 0 {
		dN = jo
		goto bh
	}
	dO = 0
	dP = 82
	dQ = ad
	goto m
bU:
	ae = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if ae != 0 {
		goto dg
	}
	j4 = 0
	ft = j4
	fu = j4
	fv = t
bk:
	Fn5424(m, ae)
	a = m.M
	Fn5424(m, fu)
	a = m.M
	Fn5424(m, ft)
	a = m.M
	Fn5424(m, fv)
	a = m.M
	al = c
	am = d
	an = p
	ao = 68
	ap = 0
	goto b
bV:
	bQ = 0
	dU = 68
	if bN < bQ {
		al = c
		am = d
		an = p
		ao = dU
		ap = bQ
		goto b
	}
	oh = m.G5
	if t == oh {
		oi = m.G1
		oj = m.G15
		ok = *(*int32)(unsafe.Add(a, uint32(oj)))
		m.Env.PyErr_SetString(m, ok, oi+59857)
		a = m.M
		al = c
		am = d
		an = p
		ao = dU
		ap = bQ
		goto b
	}
	ol = m.G35
	j1 = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1 < uint32(bN) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	j2 = m.G1
	if bN == 1 {
		goto di
	}
	j3 = 21592
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2 + j3
	om = m.Env.PyErr_Format(m, j1, j2+44210, b+32)
	a = m.M
	al = c
	am = d
	an = p
	ao = dU
	ap = bQ
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	on = m.G1
	oo = m.Env.PyErr_Format(m, j1, on+102482, b+48)
	a = m.M
	al = c
	am = d
	an = p
	ao = dU
	ap = bQ
	goto b
di:
	j3 = 102944
	goto dj
dk:
	ka = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ka {
		r = bR
		f = aE
		goto d
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kb
	if kb != 0 {
		r = bR
		f = aE
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	r = bR
	f = aE
	goto d
dg:
	j5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j5 {
		goto bl
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j6
	if j6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	op = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(op)+112))
	aE = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if aE != 0 {
		goto dl
	}
	j7 = 0
dm:
	oq = Fn5534(m)
	a = m.M
	if oq != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j7
	j8 = m.G1
	if aE != 0 {
		goto do
	}
	j9 = 21592
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j8 + j9
	or = m.G35
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_Format(m, os, j8+44210, b+16)
	a = m.M
dn:
	ft = 0
	fu = aE
	fv = 0
	goto bk
dq:
	ou = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	ov = Fn5533(m, ou, 2)
	a = m.M
	if ov == 0 {
		goto dk
	}
	ft = bR
	fu = aE
	fv = 0
	goto bk
dl:
	bR = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if bR != 0 {
		goto dq
	}
	j7 = 1
	goto dm
do:
	j9 = 102944
	goto dp
dr:
	ky = 0
	oO = m.Env.PyDict_SetItem(m, j, f, r)
	a = m.M
	if ky <= oO {
		c = f
		d = r
		goto bJ
	}
	goto bT
ag:
	kp = 69
	oH = m.G17
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	ag = m.Env.PyObject_RichCompare(m, f, oI, int32(2))
	a = m.M
	if ag == 0 {
		kz = kp
		goto al
	}
	oJ = m.G23
	if ag == oJ {
		goto bm
	}
	oK = m.G24
	if ag == oK {
		goto bm
	}
	oL = m.G5
	if ag != oL {
		goto ds
	}
bm:
	oM = m.G23
	fA = base.B2i32(ag == oM)
dt:
	kq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bn:
	ks = 0
	if fA < ks {
		fB = kp
		fC = ks
		goto N
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kt {
		goto bo
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ku
	if ku != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bo:
	if fA == 0 {
		goto dr
	}
	goto M
bP:
	oA = m.G22
	if kj == oA {
		oQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
		fy = base.F64_eq(oQ, float64(500))
		goto ah
	}
	kk = 69
	af = m.Env.PyObject_RichCompare(m, f, ki, int32(2))
	a = m.M
	if af == 0 {
		kz = kk
		goto al
	}
	oB = m.G23
	if af == oB {
		goto bp
	}
	oC = m.G24
	if af == oC {
		goto bp
	}
	oD = m.G5
	if af != oD {
		goto du
	}
bp:
	oE = m.G23
	fx = base.B2i32(af == oE)
dv:
	kl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kl {
		goto bq
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = km
	if km != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bq:
	kn = 0
	if fx < kn {
		fB = kk
		fC = kn
		goto N
	}
	fy = fx
	goto ah
du:
	oF = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	fx = oF
	goto dv
ds:
	oN = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	fA = oN
	goto dt
}
func Fn6992(m *base.Module) int32 {
	a := m.M
	var G, b, d, H, I, J, i, j, K, k, f, L, N, l, e, O int32
	var P, Q, n, o, R, p, q, S, r, g, T, U, s, h, V, W int32
	var t, X, u, Y, v, w, Z, x, aa, y, ab, z, A, ac, B, C int32
	var ad, D, c, ae, af, ag, ah, E, F int32
	var ai, aj, ak, al, am int64
	G = m.G0
	b = G - 64
	m.G0 = b
	d = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[445]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[450]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[454]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[455]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[457]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[459]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[462]))) = t
	if t == 0 {
		goto a
	}
	X = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[464]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[465]))) = x
	if x == 0 {
		goto a
	}
	aa = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[467]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[468]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[470]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	ai = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = am
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	E = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[480]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 64
	return F
}
func Fn8975(m *base.Module, l0 int32) int32 {
	a := m.M
	var g2, l, g3, cf, g4, g5, g6, cg, ch, a2, bl, ci, cj, ck, cl, cm int32
	var cn, bm, g7, g8, g9, ha, bn, co, bo, cp, hb, cq, bp, hc, cr, hd int32
	var cs, ct, cu, cv, cw, cx, cy, bq, s, ay, cz, cA, br, he, hf, ai int32
	var a3, S, hg, hh, cB, cC, hi, cD, cE, bs, az, hj, hk, bt, a4, bu int32
	var bv, a5, a6, bw, bx, a7, by, hl, cF, cG, a8, hm, a9, cH, cI, hn int32
	var cJ, cK, bz, ba, cL, ho, cM, cN, bA, bB, cO, cP, cQ, cR, cS, bC int32
	var bD, hp, hq, hr, cT, aj, hs, cU, ht, cV, bE, hu, cW, hv, cX, hw int32
	var hx, cY, aA, cZ, c0, c1, c2, hy, hz, c3, hA, hB, hC, hD, bF, hE int32
	var hF, hG, hH, bG, hI, hJ, c4, hK, hL, hM, hN, hO, hP, hQ, hR, r int32
	var hS, w, hT, hU, hV, hW, hX, hY, hZ, h0, ak, c5, c6, h1, h2, h3 int32
	var c7, c8, bH, h4, h5, al, c9, h6, h7, h8, da, db, bI, h9, ia, ib int32
	var ic, bJ, id, ie, ig, ih, bK, ii, ij, ik, il, im, in, T, dc, bL int32
	var io, ip, am, an, dd, de, df, dg, dh, di, iq, ir, is, dj, dk, bM int32
	var it, iu, iv, iw, ix, iy, ao, iz, iA, ap, dl, dm, iB, iC, aq, dn int32
	var do, dp, dq, dr, iD, iE, iF, ds, dt, bN, iG, iH, iI, iJ, bO, iK int32
	var iL, iM, iN, iO, iP, U, iQ, iR, ar, V, du, dv, dw, dx, dy, bP int32
	var iS, iT, as, W, dz, dA, dB, dC, iU, iV, at, au, dD, dE, dF, dG int32
	var dH, dI, iW, iX, iY, dJ, dK, aB, dL, iZ, i0, i1, i2, C, i3, i4 int32
	var bQ, dM, dN, dO, i5, i6, i7, dP, dQ, av, dR, dS, i8, i9, ja, dT int32
	var dU, dV, dW, jb, jc, v, dX, aC, bR, jd, je, jf, jg, A, jh, ji int32
	var bS, dY, jj, jk, jl, dZ, jm, jn, d0, d1, d2, d3, d4, d5, jo, jp int32
	var X, jq, d6, d7, jr, js, jt, d8, d9, ea, eb, ec, ju, jv, aD, aw int32
	var ed, ee, ef, eg, jw, jx, jy, eh, ei, bT, jz, jA, jB, b, bU, ej int32
	var f, jC, jD, ek, el, em, jE, jF, en, eo, jG, jH, ep, eq, er, jI int32
	var jJ, es, et, jK, jL, jM, eu, jN, jO, jP, jQ, ev, ew, jR, jS, jT int32
	var ex, jU, jV, jW, jX, ey, bV, jY, jZ, Y, j0, j1, j2, ez, j3, j4 int32
	var eA, eB, eC, eD, bW, aE, j5, j6, j7, j8, D, j9, ka, Z, eE, eF int32
	var kb, kc, kd, eG, ke, kf, eH, eI, eJ, eK, bX, aF, kg, kh, ki, kj int32
	var aa, kk, ab, eL, eM, kl, km, kn, eN, ko, kp, eO, eP, eQ, eR, bY int32
	var aG, kq, kr, ks, kt, E, ku, kv, kw, kx, eS, ky, kz, eT, eU, eV int32
	var eW, bZ, aH, kA, kB, kC, kD, F, kE, kF, kG, kH, eX, kI, kJ, eY int32
	var eZ, e0, e1, b0, aI, kK, kL, kM, kN, t, kO, b1, kP, kQ, e2, kR int32
	var kS, e3, kT, kU, kV, kW, kX, e4, kY, kZ, e5, e6, e7, e8, b2, aJ int32
	var k0, k1, k2, k3, u, k4, b3, k5, k6, e9, k7, k8, fa, k9, la, lb int32
	var lc, ld, fb, le, lf, fc, fd, fe, ff, b4, aK, lg, lh, li, lj, G int32
	var lk, ll, lm, ln, fg, lo, lp, fh, fi, fj, fk, b5, aL, lq, lr, ls int32
	var lt, H, lu, lv, lw, lx, fl, ly, lz, fm, fn, fo, fp, fq, lA, lB int32
	var I, lC, fr, fs, ft, fu, lD, lE, lF, fv, fw, fx, fy, b6, lG, lH int32
	var lI, c, fz, bb, aM, lJ, lK, lL, lM, J, lN, lO, lP, lQ, fA, lR int32
	var lS, fB, fC, fD, fE, fF, bc, aN, lT, lU, lV, lW, K, lX, lY, lZ int32
	var l1, fG, l2, l3, fH, fI, fJ, fK, fL, bd, aO, l4, l5, l6, l7, B int32
	var l8, l9, b7, fM, ma, mb, mc, fN, md, me, fO, fP, fQ, fR, fS, be int32
	var aP, mf, mg, mh, mi, L, mj, mk, ml, mm, fT, mn, mo, fU, fV, fW int32
	var fX, fY, bf, aQ, mp, mq, mr, ms, N, mt, mu, mv, mw, fZ, mx, my int32
	var f0, f1, f2, f3, f4, bg, aR, mz, mA, mB, mC, O, mD, mE, mF, mG int32
	var f5, mH, mI, f6, f7, f8, f9, ga, bh, aS, mJ, mK, mL, mM, P, mN int32
	var mO, mP, mQ, gb, mR, mS, gc, gd, ge, gf, gg, bi, aT, mT, mU, mV int32
	var mW, Q, mX, mY, mZ, m0, gh, m1, m2, gi, gj, gk, gl, gm, bj, aU int32
	var m3, m4, m5, m6, R, m7, m8, m9, na, gn, nb, nc, gp, gq, gr, gs int32
	var gt, gu, nd, ne, ac, nf, gv, gw, ng, nh, ni, gx, gy, gz, gA, ax int32
	var gB, gC, nj, nk, nl, gD, gE, x, y, z, gF, gG, gH, n, o, p int32
	var q, gI, gJ, gK, b8, b9, ca, gL, h, g, i, j, k, gM, gN, aV int32
	var aW, aX, aY, gO, gP, aZ, a0, a1, ad, ae, af, gQ, gR, ag, ah, gS int32
	var gT, gU, nm, nn, no, cb, cc, gV, gW, d, e, np, gX, nq, nr, cd int32
	var gY, bk, ns, gZ, g0, nt, nu, nv, nw, nx, ny, g1, ce int32
	var nz, nA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hb, i3, jh, jq, j9, ka, kk, ku, kE, kO, k4, lk, lu, lC, lN, lX
	_, _, _, _, _, _, _, _ = l8, mj, mt, mD, mN, mX, m7, nf
	g2 = m.G0
	l = g2 - 256
	m.G0 = l
	g3 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[481])))
	if cf == 0 {
		goto aq
	}
	if cf != l0 {
		goto ar
	}
	ce = 0
l:
	m.G0 = l + 256
	return ce
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + 1
as:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[481]))) = l0
	a2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[482]))) = a2
	bl = 0
	if a2 != 0 {
		goto at
	}
	d = bl
	e = 1
a:
	np = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[481])))
	if gX == 0 {
		goto au
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[482])))
	if d^1|base.B2i32(nr == 0) != 0 {
		bk = gX
		goto av
	}
	cd = m.G1
	Fn8996(m, cd+45932, e, cd+2734)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[481])))
	if gY == 0 {
		goto f
	}
	bk = gY
av:
	ns = m.G1
	*(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[481]))) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gZ {
		goto f
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g0
	if g0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[481])))
	if ny != 0 {
		goto aw
	}
	g1 = -1
ax:
	ce = g1
	goto l
ar:
	g4 = m.G1
	g5 = m.G6
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetString(m, g6, g4+100860)
	a = m.M
	ce = -1
	goto l
at:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ci {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
ay:
	cj = m.G1
	ck = m.Env.PyImport_AddModuleRef(m, cj+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[483]))) = ck
	if ck == 0 {
		d = bl
		e = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[484]))) = cm
	if cm == 0 {
		d = bl
		e = 1
		goto a
	}
	cn = 0
	bm = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[481])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[483])))
	g9 = m.Env.PyObject_SetAttrString(m, g7, bm+82552, g8)
	a = m.M
	if !(cn <= g9) {
		d = cn
		e = 1
		goto a
	}
	ha = m.G7
	bn = *(*int32)(unsafe.Add(a, uint32(ha)))
	if bn&-65536 == 51314688 {
		goto az
	}
	co = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = int32(uint32(bn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(l+36))) = int32(uint32(bn)>>(uint(co)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 64424509443
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bo + 45983
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bo + 45249
	cp = l + 48
	hb = m.Env.PyOS_snprintf(m, cp, int32(200), bo+66868, l+co)
	a = m.M
	cq = 1
	bp = 0
	hc = m.Env.PyErr_WarnEx(m, bp, cp, cq)
	a = m.M
	if hc < bp {
		d = bp
		e = cq
		goto a
	}
az:
	cr = 0
	hd = m.G1
	cs = m.Env.PyTuple_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[485]))) = cs
	if cs == 0 {
		d = cr
		e = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+102944, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[486]))) = cv
	if cv == 0 {
		d = ct
		e = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+102944, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[487]))) = cy
	if cy == 0 {
		d = cw
		e = 1
		goto a
	}
	bq = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bq, int32(3906))
	a = m.M
	if s == bq {
		d = bq
		e = 1
		goto a
	}
	ay = s + 16
	cz = 0
	cA = cz
	br = cz
aA:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+490832+br))))
	ai = cA
	a3 = hf | 65280
	S = br + 1
aB:
	if a3&1 == 0 {
		goto aC
	}
	hg = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+490832+S))))
	*(*uint8)(unsafe.Add(a, uint32(ay+ai))) = uint8(hh)
	cB = 1
	a5 = ai + cB
	a6 = S + cB
aD:
	if 3906 <= uint32(a5) {
		goto aE
	}
	if a3&512 == 0 {
		cA = a5
		br = a6
		goto aA
	}
	ai = a5
	a3 = int32(uint32(a3) >> 1)
	S = a6
	goto aB
aE:
	if a6 != 2663 {
		goto aF
	}
	bw = 0
	bx = bw
	a7 = bw
	by = bw
aG:
	hl = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(hl+490000+a7))))
	cG = 0
	a8 = m.Env.PyUnicode_DecodeUTF8(m, ay+bx, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = a8
	if a8 == cG {
		a9 = a8
		goto m
	}
	if uint32(by) < 29 {
		a9 = a8
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, l+48)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(l)+48))
	a9 = hm
m:
	if a9 != 0 {
		goto aH
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	d = 0
	e = 1
	goto a
aC:
	cC = S + 2
	hi = m.G1
	cD = hi + 490832 + S
	cE = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	bs = cE & 255
	az = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	if cE <= -1 {
		goto aI
	}
	bt = cC
	a4 = az
	bu = bs
o:
	bv = a4 + 3
	if bv == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ay+ai, ay+(ai-(bu+a4))+-3, bv)
aJ:
	a5 = bv + ai
	a6 = bt
	goto aD
aI:
	if !(base.I32_extend8_s(az) < 0) {
		bt = cC
		a4 = az & 31
		bu = az<<2&384 + bs
		goto o
	}
	hj = m.G1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+490832+S+2))))
	bt = S + 3
	a4 = hk
	bu = az<<7&16256 + bs
	goto o
aF:
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+66037)
	a = m.M
	cb = 0
	cc = 1
	gV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gV {
		d = cb
		e = cc
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gW
	if gW != 0 {
		d = cb
		e = cc
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = cb
	e = cc
	goto a
aK:
	bz = cJ
	ba = -84
aL:
	cL = m.G1
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(cL+490736+ba+84))))
	cM = ho & 511
	cN = m.Env.PyBytes_FromStringAndSize(m, ay+bz, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL+938740+ba+1024))) = cN
	if cN != 0 {
		goto aM
	}
	bA = 0
	bB = 1
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		d = bA
		e = bB
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		d = bA
		e = bB
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = bA
	e = bB
	goto a
aH:
	hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(hn+938740+a7+212))) = a9
	cJ = bx + cF
	cK = by + 1
	if cK != 182 {
		bx = cJ
		a7 = a7 + 4
		by = cK
		goto aG
	}
	goto aK
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bC = 212
aO:
	bD = 1
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp+938740+bC)))
	hr = m.Env.PyObject_Hash(m, hq)
	a = m.M
	if hr == -1 {
		goto aP
	}
	cT = bC + 4
	if cT != 1024 {
		bC = cT
		goto aO
	}
	aj = 0
	hs = m.G1
	cU = m.Env.PyLong_FromLong(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[488]))) = cU
	if cU == aj {
		d = aj
		e = bD
		goto a
	}
	ht = m.G1
	cV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[489]))) = cV
	if cV == 0 {
		d = aj
		e = bD
		goto a
	}
	bE = 1
	hu = m.G1
	cW = m.Env.PyLong_FromLong(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[490]))) = cW
	if cW == 0 {
		d = aj
		e = bE
		goto a
	}
	hv = m.G1
	cX = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[491]))) = cX
	if cX == 0 {
		d = aj
		e = bE
		goto a
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto d
	}
	hx = m.G8
	*(*int32)(unsafe.Add(a, uint32(l))) = hx
	cY = 1
	aA = m.Env.PyTuple_Pack(m, cY, l)
	a = m.M
	if aA == 0 {
		goto aQ
	}
	cZ = m.G1
	c0 = Fn8976(m, 0, cZ+811712, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[492]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c1 {
		c3 = c0
		goto aR
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	if c2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[492])))
	c3 = hz
aR:
	if c3 != 0 {
		goto q
	}
aQ:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto q
	}
	d = 1
	e = cY
	goto a
aM:
	cQ = ba + 4
	if cQ != 0 {
		bz = bz + cM
		ba = cQ
		goto aL
	}
	goto aN
d:
	gU = 1
	d = gU
	e = gU
	goto a
h:
	if ah == 0 {
		d = r
		e = ag
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gS {
		d = r
		e = ag
		goto a
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gT
	if gT != 0 {
		d = r
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = r
	e = ag
	goto a
g:
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gQ {
		ag = ad
		ah = af
		goto h
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gR
	if gR != 0 {
		ag = ad
		ah = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = ad
	ah = af
	goto h
i:
	if a0 == 0 {
		ag = aZ
		ah = a1
		goto h
	}
	ad = aZ
	ae = a0
	af = a1
	goto g
j:
	gO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gO {
		aZ = aV
		a0 = aX
		a1 = aY
		goto i
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gP
	if gP != 0 {
		aZ = aV
		a0 = aX
		a1 = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aZ = aV
	a0 = aX
	a1 = aY
	goto i
b:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto r
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if i == 0 {
		aZ = h
		a0 = j
		a1 = k
		goto i
	}
	aV = h
	aW = i
	aX = j
	aY = k
	goto j
k:
	gL = 0
	h = b8
	g = b9
	i = gL
	j = gL
	k = ca
	goto b
s:
	ad = 32
	ae = gK
	af = 0
	goto g
t:
	aV = 32
	aW = gI
	aX = gJ
	aY = 0
	goto j
c:
	h = n
	g = o
	i = p
	j = q
	k = 0
	goto b
u:
	gH = 0
	n = gF
	o = gG
	p = gH
	q = gH
	goto c
e:
	n = x
	o = y
	p = 0
	q = z
	goto c
aP:
	d = 0
	e = bD
	goto a
q:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto d
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[493])))
	if hD == 0 {
		goto aT
	}
	bF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[481])))
	hF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[494])))
	hG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[495])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto d
	}
aT:
	bG = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bG == 0 {
		goto d
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bG, hI+45983)
	a = m.M
	if hJ != 0 {
		goto aU
	}
	c4 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[481])))
	hL = m.Env.PyDict_SetItemString(m, bG, c4+45983, hK)
	a = m.M
	if hL < 0 {
		goto d
	}
aU:
	hM = Fn8977(m)
	a = m.M
	if hM < 0 {
		goto d
	}
	hN = Fn8978(m)
	a = m.M
	if hN < 0 {
		goto d
	}
	hO = Fn8979(m)
	a = m.M
	if hO < 0 {
		goto d
	}
	hP = Fn8980(m)
	a = m.M
	if hP < 0 {
		goto d
	}
	hQ = Fn8981(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	hR = Fn8982(m)
	a = m.M
	if hR < 0 {
		goto d
	}
	r = 1
	hS = Fn8983(m)
	a = m.M
	if !(0 <= hS) {
		d = r
		e = 1
		goto a
	}
	w = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = hT
	nz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = nz
	hU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = hX
	nA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = nA
	hY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = h0
	ak = Fn8984(m, l+48, 12)
	a = m.M
	if ak == 0 {
		d = r
		e = 17
		goto a
	}
	c5 = 0
	c6 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[482])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[506])))
	h3 = m.Env.PyDict_SetItem(m, h1, h2, ak)
	a = m.M
	if !(c5 <= h3) {
		n = 17
		o = ak
		p = c5
		q = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	bH = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[507])))
	al = Fn8985(m, h5, bH, bH)
	a = m.M
	if al == 0 {
		d = r
		e = 21
		goto a
	}
	c9 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[482])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[507])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, al)
	a = m.M
	if !(0 <= h8) {
		n = 21
		o = al
		p = bH
		q = 0
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	bI = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[482])))
	ia = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[503])))
	ib = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[508])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		d = r
		e = 24
		goto a
	}
	bJ = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[482])))
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[497])))
	ig = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[509])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		d = r
		e = 25
		goto a
	}
	bK = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[482])))
	ij = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[510])))
	ik = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[511])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		d = r
		e = 26
		goto a
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[497])))
	T = Fn8986(m, in)
	a = m.M
	if T == 0 {
		d = r
		e = 27
		goto a
	}
	dc = 27
	bL = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[510])))
	am = Fn8986(m, ip)
	a = m.M
	if am == bL {
		b8 = dc
		b9 = T
		ca = bL
		goto k
	}
	an = Fn8987(m, T, am)
	a = m.M
	if an == 0 {
		h = dc
		g = T
		i = am
		j = 0
		k = bL
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	dh = 0
	di = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[482])))
	ir = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[496])))
	is = m.Env.PyDict_SetItem(m, iq, ir, an)
	a = m.M
	if !(dh <= is) {
		ad = 27
		ae = an
		af = dh
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	bM = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[482])))
	iu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[499])))
	iv = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[512])))
	iw = m.Env.PyDict_SetItem(m, it, iu, iv)
	a = m.M
	if !(0 <= iw) {
		d = r
		e = 28
		goto a
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[499])))
	ao = Fn8986(m, iy)
	a = m.M
	if ao == 0 {
		d = r
		e = 29
		goto a
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[513])))
	ap = m.Env.PyNumber_Add(m, ao, iA)
	a = m.M
	if ap == 0 {
		ad = 29
		ae = ao
		af = 0
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[514])))
	aq = m.Env.PyNumber_Add(m, ap, iC)
	a = m.M
	if aq == 0 {
		dn = 0
		aV = 29
		aW = ap
		aX = dn
		aY = dn
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	dq = 0
	dr = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[482])))
	iE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[500])))
	iF = m.Env.PyDict_SetItem(m, iD, iE, aq)
	a = m.M
	if !(dq <= iF) {
		ad = 29
		ae = aq
		af = dq
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	bN = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[482])))
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[501])))
	iI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[515])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		d = r
		e = 30
		goto a
	}
	bO = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[482])))
	iL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[516])))
	iM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[517])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		d = r
		e = 31
		goto a
	}
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[499])))
	U = Fn8986(m, iP)
	a = m.M
	if U == 0 {
		d = r
		e = 32
		goto a
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[496])))
	ar = Fn8986(m, iR)
	a = m.M
	if ar == 0 {
		gK = U
		goto s
	}
	V = Fn8987(m, U, ar)
	a = m.M
	if V == 0 {
		gI = ar
		gJ = U
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto E
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	dy = 32
	bP = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[516])))
	as = Fn8986(m, iT)
	a = m.M
	if as == bP {
		b8 = dy
		b9 = V
		ca = bP
		goto k
	}
	W = Fn8987(m, V, as)
	a = m.M
	if W == 0 {
		h = dy
		g = V
		i = as
		j = 0
		k = bP
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dz {
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[503])))
	at = Fn8986(m, iV)
	a = m.M
	if at == 0 {
		gK = W
		goto s
	}
	au = Fn8987(m, W, at)
	a = m.M
	if au == 0 {
		gI = at
		gJ = W
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dF {
		goto I
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dG
	if dG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	dH = 0
	dI = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[482])))
	iX = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[502])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, au)
	a = m.M
	if !(dH <= iY) {
		n = 32
		o = au
		p = dH
		q = 0
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dK
	if dK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	aB = m.G1
	dL = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[498])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[518])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[482])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[519])))
	C = Fn8988(m, aB+811408, dL, iZ, dL, i0, i1, i2)
	a = m.M
	if C == 0 {
		d = r
		e = 37
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	i4 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bQ
	dM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dM + 1
aV:
	dN = 0
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[482])))
	i6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[498])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, C)
	a = m.M
	if !(dN <= i7) {
		n = 37
		o = C
		p = dN
		q = 0
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = r
		e = 52
		goto a
	}
	dR = 0
	dS = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[482])))
	i9 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[521])))
	ja = m.Env.PyDict_SetItem(m, i8, i9, av)
	a = m.M
	if !(dR <= ja) {
		n = 52
		o = av
		p = dR
		q = 0
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	dV = 0
	dW = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[522])))
	jc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[518])))
	v = Fn8989(m, jb, jc, dV)
	a = m.M
	if v == 0 {
		d = r
		e = 55
		goto a
	}
	dX = 57
	aC = m.G1
	bR = 0
	jd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[523])))
	je = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[518])))
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[482])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[524])))
	A = Fn8988(m, aC+811424, bR, jd, bR, je, jf, jg)
	a = m.M
	if A == bR {
		x = dX
		y = v
		z = dV
		goto e
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ji = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bS
	dY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dY + 1
aW:
	jj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jk = m.G9
	jl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[525])))
	if jj != jk {
		goto aX
	}
	jm = m.Env.PyDict_SetItem(m, v, dZ, A)
	a = m.M
	d0 = jm
aY:
	d1 = 0
	if d0 < d1 {
		n = dX
		o = v
		p = A
		q = d1
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	d4 = 55
	d5 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[522])))
	jp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[485])))
	X = Fn8990(m, jo, jp, v)
	a = m.M
	if X == 0 {
		gF = d4
		gG = v
		goto u
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	d6 = 0
	d7 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[482])))
	js = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[522])))
	jt = m.Env.PyDict_SetItem(m, jr, js, X)
	a = m.M
	if jt < d6 {
		n = d4
		o = v
		p = X
		q = d6
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto N
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	ec = 61
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[522])))
	aD = Fn8986(m, jv)
	a = m.M
	if aD == 0 {
		d = r
		e = ec
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 0
	aw = Fn8991(m, aD, l+52, -2147483648)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if aw == 0 {
		d = r
		e = ec
		goto a
	}
	ef = 0
	eg = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[482])))
	jx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[522])))
	jy = m.Env.PyDict_SetItem(m, jw, jx, aw)
	a = m.M
	if ef <= jy {
		goto aZ
	}
	n = 61
	o = aw
	p = ef
	q = 0
	goto c
aX:
	jn = m.Env.PyObject_SetItem(m, v, dZ, A)
	a = m.M
	d0 = jn
	goto aY
aZ:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto Q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ei
	if ei != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	bT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[505])))
	jA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[518])))
	jB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[526])))
	b = Fn8989(m, jz, jA, jB)
	a = m.M
	if b == 0 {
		d = r
		e = 64
		goto a
	}
	bU = 64
	ej = 0
	f = m.Env.PyList_New(m, ej)
	a = m.M
	if f == 0 {
		n = bU
		o = b
		p = ej
		q = 0
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[527])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[528])))
	if jC != jD {
		goto a0
	}
	jE = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = jE
a1:
	eo = 0
	if eo <= en {
		goto a2
	}
	n = 67
	o = b
	p = eo
	q = f
	goto c
a0:
	jF = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = jF
	goto a1
a2:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = m.G9
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[529])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[530])))
	if jG != jH {
		goto a3
	}
	jI = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = jI
a4:
	et = 0
	if et <= es {
		goto a5
	}
	n = 72
	o = b
	p = et
	q = f
	goto c
a3:
	jJ = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = jJ
	goto a4
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jL = m.G9
	jM = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[531])))
	if jK != jL {
		goto a6
	}
	jN = m.G5
	jO = m.Env.PyDict_SetItem(m, b, eu, jN)
	a = m.M
	ev = jO
a7:
	ew = 0
	if ew <= ev {
		goto a8
	}
	n = 73
	o = b
	p = ew
	q = f
	goto c
a6:
	jP = m.G5
	jQ = m.Env.PyObject_SetItem(m, b, eu, jP)
	a = m.M
	ev = jQ
	goto a7
a8:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jS = m.G9
	jT = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[532])))
	if jR != jS {
		goto a9
	}
	jU = m.G5
	jV = m.Env.PyDict_SetItem(m, b, ex, jU)
	a = m.M
	ey = jV
ba:
	bV = 0
	if bV <= ey {
		goto bb
	}
	n = 74
	o = b
	p = bV
	q = f
	goto c
a9:
	jW = m.G5
	jX = m.Env.PyObject_SetItem(m, b, ex, jW)
	a = m.M
	ey = jX
	goto ba
bb:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[522])))
	Y = Fn8986(m, jZ)
	a = m.M
	if Y == 0 {
		h = 76
		g = b
		i = bV
		j = f
		k = 0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j1 = m.G9
	j2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[533])))
	if j0 != j1 {
		goto bc
	}
	j3 = m.Env.PyDict_SetItem(m, b, ez, Y)
	a = m.M
	eA = j3
bd:
	eB = 0
	if eB <= eA {
		goto be
	}
	h = 76
	g = b
	i = Y
	j = f
	k = eB
	goto b
bc:
	j4 = m.Env.PyObject_SetItem(m, b, ez, Y)
	a = m.M
	eA = j4
	goto bd
be:
	eC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eC {
		goto R
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eD
	if eD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	bW = 0
	aE = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[534])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[518])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[482])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[535])))
	D = Fn8988(m, aE+811440, 2, j5, bW, j6, j7, j8)
	a = m.M
	if D == 0 {
		h = 78
		g = b
		i = 0
		j = f
		k = bW
		goto b
	}
	j9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	ka = m.Env.PyList_Append(m, f, D)
	a = m.M
	Z = Fn8992(m, D)
	a = m.M
	if Z == 0 {
		h = 78
		g = b
		i = D
		j = f
		k = bW
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G9
	kd = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[536])))
	if kb != kc {
		goto bf
	}
	ke = m.Env.PyDict_SetItem(m, b, eG, Z)
	a = m.M
	eH = ke
bg:
	eI = 0
	if eI <= eH {
		goto bh
	}
	h = 78
	g = b
	i = eI
	j = f
	k = Z
	goto b
bf:
	kf = m.Env.PyObject_SetItem(m, b, eG, Z)
	a = m.M
	eH = kf
	goto bg
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	bX = 0
	aF = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[537])))
	kh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[518])))
	ki = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[482])))
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[538])))
	aa = Fn8988(m, aF+811456, 2, kg, bX, kh, ki, kj)
	a = m.M
	if aa == 0 {
		h = 82
		g = b
		i = bX
		j = f
		k = 0
		goto b
	}
	kk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ab = Fn8992(m, aa)
	a = m.M
	if ab == 0 {
		h = 82
		g = b
		i = bX
		j = f
		k = aa
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	km = m.G9
	kn = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[539])))
	if kl != km {
		goto bi
	}
	ko = m.Env.PyDict_SetItem(m, b, eN, ab)
	a = m.M
	eO = ko
bj:
	eP = 0
	if eP <= eO {
		goto bk
	}
	h = 82
	g = b
	i = ab
	j = f
	k = eP
	goto b
bi:
	kp = m.Env.PyObject_SetItem(m, b, eN, ab)
	a = m.M
	eO = kp
	goto bj
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	bY = 0
	aG = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[540])))
	kr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[518])))
	ks = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[482])))
	kt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[541])))
	E = Fn8988(m, aG+811472, bY, kq, bY, kr, ks, kt)
	a = m.M
	if E == 0 {
		h = 111
		g = b
		i = 0
		j = f
		k = bY
		goto b
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kw = m.G9
	kx = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[542])))
	if kv != kw {
		goto bl
	}
	ky = m.Env.PyDict_SetItem(m, b, eS, E)
	a = m.M
	eT = ky
bm:
	eU = 0
	if eU <= eT {
		goto bn
	}
	h = 111
	g = b
	i = E
	j = f
	k = eU
	goto b
bl:
	kz = m.Env.PyObject_SetItem(m, b, eS, E)
	a = m.M
	eT = kz
	goto bm
bn:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eV {
		goto W
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	if eW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	bZ = 0
	aH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[543])))
	kB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[518])))
	kC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[482])))
	kD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[544])))
	F = Fn8988(m, aH+811488, bZ, kA, bZ, kB, kC, kD)
	a = m.M
	if F == 0 {
		h = 116
		g = b
		i = 0
		j = f
		k = bZ
		goto b
	}
	kE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kG = m.G9
	kH = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[545])))
	if kF != kG {
		goto bo
	}
	kI = m.Env.PyDict_SetItem(m, b, eX, F)
	a = m.M
	eY = kI
bp:
	eZ = 0
	if eZ <= eY {
		goto bq
	}
	h = 116
	g = b
	i = F
	j = f
	k = eZ
	goto b
bo:
	kJ = m.Env.PyObject_SetItem(m, b, eX, F)
	a = m.M
	eY = kJ
	goto bp
bq:
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto X
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	b0 = 0
	aI = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[546])))
	kL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[518])))
	kM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[482])))
	kN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[547])))
	t = Fn8988(m, aI+811504, b0, kK, b0, kL, kM, kN)
	a = m.M
	if t == 0 {
		h = 128
		g = b
		i = 0
		j = f
		k = b0
		goto b
	}
	kO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b1 = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[548])))
	e2 = m.Env.PyObject_CallObject(m, kQ, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = e2
	if e2 == 0 {
		h = 128
		g = b
		i = t
		j = f
		k = b1
		goto b
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[521])))
	e3 = Fn8986(m, kS)
	a = m.M
	if e3 == 0 {
		h = 128
		g = b
		i = t
		j = f
		k = b1
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(kT)+8)) = e3
	kU = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = kU + 4991
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G9
	kX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[549])))
	if kV != kW {
		goto br
	}
	kY = m.Env.PyDict_SetItem(m, b, e4, t)
	a = m.M
	e5 = kY
bs:
	e6 = 0
	if e6 <= e5 {
		goto bt
	}
	h = 128
	g = b
	i = t
	j = f
	k = e6
	goto b
br:
	kZ = m.Env.PyObject_SetItem(m, b, e4, t)
	a = m.M
	e5 = kZ
	goto bs
bt:
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	b2 = 0
	aJ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[550])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[518])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[482])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[551])))
	u = Fn8988(m, aJ+811520, b2, k0, b2, k1, k2, k3)
	a = m.M
	if u == 0 {
		h = 148
		g = b
		i = 0
		j = f
		k = b2
		goto b
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	b3 = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[548])))
	e9 = m.Env.PyObject_CallObject(m, k6, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = e9
	if e9 == 0 {
		h = 148
		g = b
		i = u
		j = f
		k = b3
		goto b
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[521])))
	fa = Fn8986(m, k8)
	a = m.M
	if fa == 0 {
		h = 148
		g = b
		i = u
		j = f
		k = b3
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(k9)+8)) = fa
	la = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = la + 4992
	lb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lc = m.G9
	ld = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[552])))
	if lb != lc {
		goto bu
	}
	le = m.Env.PyDict_SetItem(m, b, fb, u)
	a = m.M
	fc = le
bv:
	fd = 0
	if fd <= fc {
		goto bw
	}
	h = 148
	g = b
	i = u
	j = f
	k = fd
	goto b
bu:
	lf = m.Env.PyObject_SetItem(m, b, fb, u)
	a = m.M
	fc = lf
	goto bv
bw:
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b4 = 0
	aK = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[553])))
	lh = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[518])))
	li = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[482])))
	lj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[554])))
	G = Fn8988(m, aK+811536, b4, lg, b4, lh, li, lj)
	a = m.M
	if G == 0 {
		h = 170
		g = b
		i = 0
		j = f
		k = b4
		goto b
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lm = m.G9
	ln = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[555])))
	if ll != lm {
		goto bx
	}
	lo = m.Env.PyDict_SetItem(m, b, fg, G)
	a = m.M
	fh = lo
by:
	fi = 0
	if fi <= fh {
		goto bz
	}
	h = 170
	g = b
	i = G
	j = f
	k = fi
	goto b
bx:
	lp = m.Env.PyObject_SetItem(m, b, fg, G)
	a = m.M
	fh = lp
	goto by
bz:
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fj {
		goto aa
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fk
	if fk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	b5 = 0
	aL = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[556])))
	lr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[518])))
	ls = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[482])))
	lt = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[557])))
	H = Fn8988(m, aL+811552, b5, lq, b5, lr, ls, lt)
	a = m.M
	if H == 0 {
		h = 183
		g = b
		i = 0
		j = f
		k = b5
		goto b
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lw = m.G9
	lx = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[558])))
	if lv != lw {
		goto bA
	}
	ly = m.Env.PyDict_SetItem(m, b, fl, H)
	a = m.M
	fm = ly
bB:
	fn = 0
	if fn <= fm {
		goto bC
	}
	h = 183
	g = b
	i = H
	j = f
	k = fn
	goto b
bA:
	lz = m.Env.PyObject_SetItem(m, b, fl, H)
	a = m.M
	fm = lz
	goto bB
bC:
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fo {
		goto ab
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fp
	if fp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	fq = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[505])))
	lB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[485])))
	I = Fn8990(m, lA, lB, b)
	a = m.M
	if I == 0 {
		x = bU
		y = b
		z = f
		goto e
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	Fn8995(m, f, I)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	ft = 0
	fu = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[482])))
	lE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[505])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, I)
	a = m.M
	if lF < ft {
		n = bU
		o = b
		p = I
		q = ft
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto ad
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fw
	if fw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	fx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fx {
		goto ae
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fy
	if fy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ae:
	b6 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[504])))
	lH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[518])))
	lI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[559])))
	c = Fn8989(m, lG, lH, lI)
	a = m.M
	if c == 0 {
		d = r
		e = 206
		goto a
	}
	fz = 209
	bb = 0
	aM = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[560])))
	lK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[518])))
	lL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[482])))
	lM = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[561])))
	J = Fn8988(m, aM+811568, bb, lJ, bb, lK, lL, lM)
	a = m.M
	if J == bb {
		x = fz
		y = c
		z = bb
		goto e
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lP = m.G9
	lQ = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[562])))
	if lO != lP {
		goto bD
	}
	lR = m.Env.PyDict_SetItem(m, c, fA, J)
	a = m.M
	fB = lR
bE:
	fC = 0
	if fB < fC {
		n = fz
		o = c
		p = J
		q = fC
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto af
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	fF = 212
	bc = 0
	aN = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[563])))
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[518])))
	lV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[482])))
	lW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[564])))
	K = Fn8988(m, aN+811584, bc, lT, bc, lU, lV, lW)
	a = m.M
	if K == bc {
		x = fF
		y = c
		z = bc
		goto e
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lZ = m.G9
	l1 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[565])))
	if lY != lZ {
		goto bF
	}
	l2 = m.Env.PyDict_SetItem(m, c, fG, K)
	a = m.M
	fH = l2
bG:
	fI = 0
	if fH < fI {
		n = fF
		o = c
		p = K
		q = fI
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	fL = 218
	bd = 0
	aO = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[566])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[518])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[482])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[567])))
	B = Fn8988(m, aO+811600, bd, l4, bd, l5, l6, l7)
	a = m.M
	if B == bd {
		x = fL
		y = c
		z = bd
		goto e
	}
	l8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	l9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = b7
	fM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fM + 1
bH:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mb = m.G9
	mc = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[569])))
	if ma != mb {
		goto bI
	}
	md = m.Env.PyDict_SetItem(m, c, fN, B)
	a = m.M
	fO = md
bJ:
	fP = 0
	if fO < fP {
		n = fL
		o = c
		p = B
		q = fP
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	fS = 272
	be = 0
	aP = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[570])))
	mg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[518])))
	mh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[482])))
	mi = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[571])))
	L = Fn8988(m, aP+811616, be, mf, be, mg, mh, mi)
	a = m.M
	if L == be {
		x = fS
		y = c
		z = be
		goto e
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ml = m.G9
	mm = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[572])))
	if mk != ml {
		goto bK
	}
	mn = m.Env.PyDict_SetItem(m, c, fT, L)
	a = m.M
	fU = mn
bL:
	fV = 0
	if fU < fV {
		n = fS
		o = c
		p = L
		q = fV
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fW {
		goto ai
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fX
	if fX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	fY = 278
	bf = 0
	aQ = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[573])))
	mq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[518])))
	mr = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[482])))
	ms = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[574])))
	N = Fn8988(m, aQ+811632, bf, mp, bf, mq, mr, ms)
	a = m.M
	if N == bf {
		x = fY
		y = c
		z = bf
		goto e
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = m.G9
	mw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[575])))
	if mu != mv {
		goto bM
	}
	mx = m.Env.PyDict_SetItem(m, c, fZ, N)
	a = m.M
	f0 = mx
bN:
	f1 = 0
	if f0 < f1 {
		n = fY
		o = c
		p = N
		q = f1
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f2 {
		goto aj
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f3
	if f3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	f4 = 281
	bg = 0
	aR = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[576])))
	mA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[518])))
	mB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[482])))
	mC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[577])))
	O = Fn8988(m, aR+811648, bg, mz, bg, mA, mB, mC)
	a = m.M
	if O == bg {
		x = f4
		y = c
		z = bg
		goto e
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G9
	mG = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[578])))
	if mE != mF {
		goto bO
	}
	mH = m.Env.PyDict_SetItem(m, c, f5, O)
	a = m.M
	f6 = mH
bP:
	f7 = 0
	if f6 < f7 {
		n = f4
		o = c
		p = O
		q = f7
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f8 {
		goto ak
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f9
	if f9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	ga = 284
	bh = 0
	aS = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[579])))
	mK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[518])))
	mL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[482])))
	mM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[580])))
	P = Fn8988(m, aS+811664, bh, mJ, bh, mK, mL, mM)
	a = m.M
	if P == bh {
		x = ga
		y = c
		z = bh
		goto e
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mP = m.G9
	mQ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[581])))
	if mO != mP {
		goto bQ
	}
	mR = m.Env.PyDict_SetItem(m, c, gb, P)
	a = m.M
	gc = mR
bR:
	gd = 0
	if gc < gd {
		n = ga
		o = c
		p = P
		q = gd
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ge {
		goto al
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gf
	if gf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	gg = 296
	bi = 0
	aT = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[582])))
	mU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[518])))
	mV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[482])))
	mW = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[583])))
	Q = Fn8988(m, aT+811680, bi, mT, bi, mU, mV, mW)
	a = m.M
	if Q == bi {
		x = gg
		y = c
		z = bi
		goto e
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mZ = m.G9
	m0 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[584])))
	if mY != mZ {
		goto bS
	}
	m1 = m.Env.PyDict_SetItem(m, c, gh, Q)
	a = m.M
	gi = m1
bT:
	gj = 0
	if gi < gj {
		n = gg
		o = c
		p = Q
		q = gj
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gk {
		goto am
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gl
	if gl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	gm = 307
	bj = 0
	aU = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[585])))
	m4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[518])))
	m5 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[482])))
	m6 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[586])))
	R = Fn8988(m, aU+811696, bj, m3, bj, m4, m5, m6)
	a = m.M
	if R == bj {
		b8 = gm
		b9 = c
		ca = bj
		goto k
	}
	m7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G9
	na = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[587])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, c, gn, R)
	a = m.M
	gp = nb
bV:
	gq = 0
	if gp < gq {
		n = gm
		o = c
		p = R
		q = gq
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	gt = 206
	gu = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[504])))
	ne = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[485])))
	ac = Fn8990(m, nd, ne, c)
	a = m.M
	if ac == 0 {
		gF = gt
		gG = c
		goto u
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	gv = 0
	gw = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[482])))
	nh = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[504])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, ac)
	a = m.M
	if ni < gv {
		n = gt
		o = c
		p = ac
		q = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gx {
		goto ao
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gy
	if gy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto ap
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto d
	}
	gB = 0
	gC = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[482])))
	nk = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[588])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, ax)
	a = m.M
	if gB <= nl {
		goto bW
	}
	n = 1
	o = ax
	p = gB
	q = 0
	goto c
bD:
	lS = m.Env.PyObject_SetItem(m, c, fA, J)
	a = m.M
	fB = lS
	goto bE
bF:
	l3 = m.Env.PyObject_SetItem(m, c, fG, K)
	a = m.M
	fH = l3
	goto bG
bI:
	me = m.Env.PyObject_SetItem(m, c, fN, B)
	a = m.M
	fO = me
	goto bJ
bK:
	mo = m.Env.PyObject_SetItem(m, c, fT, L)
	a = m.M
	fU = mo
	goto bL
bM:
	my = m.Env.PyObject_SetItem(m, c, fZ, N)
	a = m.M
	f0 = my
	goto bN
bO:
	mI = m.Env.PyObject_SetItem(m, c, f5, O)
	a = m.M
	f6 = mI
	goto bP
bQ:
	mS = m.Env.PyObject_SetItem(m, c, gb, P)
	a = m.M
	gc = mS
	goto bR
bS:
	m2 = m.Env.PyObject_SetItem(m, c, gh, Q)
	a = m.M
	gi = m2
	goto bT
bU:
	nc = m.Env.PyObject_SetItem(m, c, gn, R)
	a = m.M
	gp = nc
	goto bV
bW:
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto f
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gE
	if gE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
au:
	nt = m.Env.PyErr_Occurred(m)
	a = m.M
	if nt != 0 {
		goto f
	}
	nu = m.G1
	nv = m.G3
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	m.Env.PyErr_SetString(m, nw, nu+45932)
	a = m.M
	goto f
aw:
	g1 = 0
	goto ax
}
func Fn9931(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, hC, b, hD, ci, hE, cj, hF, hG, j, hH, hI, hJ, hK, ck, cl int32
	var cm, cn, bm, hL, hM, hN, hO, ax, co, cp, cq, hP, cr, hQ, cs, hR int32
	var hS, h, bn, ct, cu, hT, hU, n, cv, bo, cw, cx, cy, cz, hV, hW int32
	var hX, hY, cA, cB, cC, cD, aQ, hZ, h0, h1, h2, ay, cE, cF, cG, cH int32
	var cI, h3, bp, h4, az, cJ, cK, h5, h6, h7, bq, y, h8, cL, cM, G int32
	var h9, cN, cO, cP, f, cQ, ia, cR, cS, H, cT, cU, cV, aR, ib, I int32
	var cW, ic, aS, aT, cX, cY, cZ, c0, aA, aj, c1, c2, c3, aB, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, br, aU, id, bs, J, ie, de, bt int32
	var df, bu, dg, ig, K, L, N, dh, ih, bv, ii, aC, di, dj, ij, ik int32
	var il, dk, bw, dl, ak, im, dm, dn, do, dp, dq, dr, ds, dt, du, in int32
	var dv, io, dw, ip, iq, ir, dx, is, it, iu, iv, al, dy, dz, dA, dB int32
	var iw, ix, bx, dC, dD, iy, iz, by, aV, dE, bz, bA, bB, am, s, dF int32
	var dG, dH, dI, dJ, iA, iB, iC, iD, iE, bC, dK, dL, iF, bD, dM, iG int32
	var dN, iH, dO, iI, iJ, O, dP, dQ, iK, dR, iL, bE, iM, aD, dS, dT int32
	var iN, iO, iP, bF, P, iQ, dU, iR, dV, iS, iT, t, bG, dW, dX, iU int32
	var dY, iV, dZ, iW, iX, k, d0, d1, iY, iZ, i0, i1, d2, d3, d4, d5 int32
	var d6, d7, d8, i2, bH, i3, aE, d9, ea, i4, i5, i6, bI, eb, ec, i7 int32
	var bJ, i8, aF, ed, ee, i9, ja, jb, bK, Q, jc, ef, jd, eg, je, jf int32
	var o, eh, ei, ej, jg, jh, an, ao, ek, el, bL, em, en, aW, z, R int32
	var aX, eo, S, ep, eq, er, es, et, ji, eu, jj, ev, jk, jl, ew, ex int32
	var ey, T, jm, ez, jn, eA, jo, jp, p, bM, eB, eC, jq, jr, ap, aq int32
	var eD, eE, bN, eF, eG, aY, A, U, aZ, eH, V, eI, eJ, eK, eL, eM int32
	var js, eN, jt, eO, ju, jv, eP, eQ, eR, eS, a0, jw, bO, W, jx, eT int32
	var bP, eU, bQ, eV, jy, ar, u, v, eW, eX, jz, bR, jA, aG, eY, eZ int32
	var jB, jC, jD, e0, bS, e1, l, jE, e2, jF, e3, jG, jH, X, aH, jI int32
	var e4, jJ, e5, jK, jL, Y, jM, e6, jN, e7, jO, jP, Z, jQ, jR, a1 int32
	var a2, e8, e9, fa, fb, as, aa, fc, fd, jS, B, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, jT, aI, aJ, fs, ft, bT, fu int32
	var fv, fw, fx, fy, fz, fA, fB, jU, fC, jV, fD, jW, jX, i, fE, fF int32
	var fG, jY, jZ, aK, fH, bU, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, q int32
	var r, fR, a3, fS, fT, C, w, fU, a4, fV, fW, fX, a5, fY, fZ, f0 int32
	var f1, f2, f3, a6, f4, f5, f6, a7, f7, f8, f9, ga, j0, ab, D, j1 int32
	var gb, j2, j3, j4, j5, j6, bV, gc, bW, gd, j7, ge, bX, gf, j8, j9 int32
	var bY, a8, ka, bZ, kb, aL, gg, gh, kc, kd, ke, b0, E, kf, gi, gj int32
	var ac, kg, gk, gl, kh, ki, gm, g, gn, kj, gp, gq, ad, gr, gs, gt int32
	var a9, kk, ae, gu, kl, ba, bb, gv, gw, gx, gy, aM, at, gz, gA, gB int32
	var aN, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bc, km, b1, af, kn, gL int32
	var b2, gM, b3, gN, ko, ag, ah, ai, gO, kp, b4, kq, aO, gP, gQ, kr int32
	var ks, kt, gR, b5, gS, au, ku, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var kv, kw, bd, g2, g3, g4, g5, kx, ky, b6, g6, g7, b7, av, g8, b8 int32
	var b9, ca, aw, x, g9, ha, hb, hc, hd, kz, kA, kB, kC, kD, cb, he int32
	var hf, kE, cc, cd, kF, kG, kH, kI, ce, e, hg, be, hh, hi, hj, hk int32
	var hl, hm, c, bf, hn, ho, cf, cg, d, bg, hp, hq, aP, bh, hr, hs int32
	var bi, ht, hu, bj, hv, hw, bk, hx, hy, bl, hz, hA, hB, ch int32
	F = 0
	hC = m.G0
	b = hC - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	hD = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[589])))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cj == F {
		goto a2
	}
	hF = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, ci)
	a = m.M
	j = hF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j != 0 {
		goto a4
	}
	d = 1122
b:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bg == 0 {
		aP = d
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hp {
		aP = d
		goto e
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hq
	if hq != 0 {
		aP = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aP = d
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bh == 0 {
		goto k
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hr {
		goto k
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hs
	if hs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi == 0 {
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ht {
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hu
	if hu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bj == 0 {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hv {
		goto m
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hw
	if hw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk == 0 {
		goto n
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bl == 0 {
		goto o
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hz {
		goto o
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hA
	if hA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	hB = m.G1
	Fn9710(m, hB+6487, aP, hB+2355)
	a = m.M
	ch = 0
V:
	m.G0 = b + 48
	return ch
a2:
	hG = m.Env.PyObject_GetAttr(m, l0, ci)
	a = m.M
	j = hG
	goto a3
a4:
	hH = m.G23
	if j == hH {
		goto W
	}
	hI = m.G24
	if j == hI {
		goto W
	}
	hJ = m.G5
	if j != hJ {
		goto a5
	}
W:
	hK = m.G23
	cl = base.B2i32(j == hK)
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if cl != 0 {
		goto a7
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hM
	hN = m.G6
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	ax = Fn9722(m, hO, b+4, -2147483647)
	a = m.M
	Fn9694(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if ax != 0 {
		goto a8
	}
	aP = 1123
	goto e
p:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	d = cg
	goto b
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bf == 0 {
		d = c
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hn {
		d = c
		goto b
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ho
	if ho != 0 {
		d = c
		goto b
	}
	cf = bf
	cg = c
	goto p
a5:
	ck = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ck {
		cl = ck
		goto a6
	}
	c = 1122
	goto a
a7:
	hP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[591])))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cs == 0 {
		goto a9
	}
	hR = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, l0, cr)
	a = m.M
	h = hR
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	bn = 1125
	if h == 0 {
		c = bn
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + 1
bb:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	n = m.Env.PyObject_VectorcallMethod(m, hU, b, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv < 1073741824 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
q:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	if n == cz {
		c = bn
		goto a
	}
	hV = m.G23
	if n == hV {
		goto Y
	}
	hW = m.G24
	if n == hW {
		goto Y
	}
	hX = m.G5
	if n != hX {
		goto bd
	}
Y:
	hY = m.G23
	cB = base.B2i32(n == hY)
be:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if cB == 0 {
		goto bf
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0
	h1 = m.G6
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ay = Fn9722(m, h2, b+4, -2147483647)
	a = m.M
	Fn9694(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	cE = 1126
	if ay == aQ {
		d = cE
		goto b
	}
	Fn9836(m, ay, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cF {
		d = cE
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cG
	cH = 1126
	if cG == 0 {
		cf = ay
		cg = cH
		goto p
	}
	d = cH
	goto b
a8:
	Fn9836(m, ax, 0)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ax)))
	if !(co <= 1073741823) {
		d = 1123
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cp
	cq = 1123
	if cp == 0 {
		cf = ax
		cg = cq
		goto p
	}
	d = cq
	goto b
a9:
	hS = m.Env.PyObject_GetAttr(m, l0, cr)
	a = m.M
	h = hS
	goto ba
bc:
	bo = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cx = bo
bh:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
bg:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw
	goto bh
bd:
	cA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cA < 0 {
		c = bn
		goto a
	}
	cB = cA
	goto be
bf:
	cI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[594])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[595])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, h3, bp, h4)
	a = m.M
	if az == 0 {
		goto bi
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	y = az
bk:
	h8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[596])))
	G = m.Env.X_PyType_Lookup(m, cL, cM)
	a = m.M
	if G == 0 {
		goto bl
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(h9)+136))
	if cN != 0 {
		goto bm
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		f = G
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + 1
	f = G
aa:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	ia = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[597])))
	H = m.Env.X_PyType_Lookup(m, cR, cS)
	a = m.M
	if H == cQ {
		goto bn
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+136))
	if cU != 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cV + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = H
	cW = cT
bq:
	ic = m.G28
	if cW == ic {
		goto br
	}
	aA = I
	aj = 0
	c1 = b + 4
	c2 = -2147483648
bs:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	aB = Fn9722(m, aA, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if aj == c3 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ab:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	if aB == c8 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	dd = 4
	br = b + dd
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bs = id
bt:
	J = *(*int32)(unsafe.Add(a, uint32(bs)))
	if J == 0 {
		goto bu
	}
	ie = m.G5
	if J != ie {
		goto bv
	}
bu:
	de = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if de != 0 {
		bs = de
		goto bt
	}
	bt = 0
	K = bt
	L = bt
	N = bt
bw:
	dh = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[594])))
	bv = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[598])))
	ii = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bv, ii)
	a = m.M
	if aC == 0 {
		goto bx
	}
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = di + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	ak = aC
bz:
	im = m.Env.PyObject_SetItem(m, ak, l0, l0)
	a = m.M
	if 0 <= im {
		goto bA
	}
	by = ak
ae:
	Fn9694(m, by)
	a = m.M
	aV = 0
	Fn9694(m, aV)
	a = m.M
	Fn9694(m, aV)
	a = m.M
	Fn9694(m, aV)
	a = m.M
	dE = m.G1
	Fn9710(m, dE+6487, 1129, dE+2355)
	a = m.M
	Fn9711(m, aU, b+44, b+36, b+32)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	if am == aV {
		goto t
	}
	s = Fn9723(m, f, am, 0)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ag:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if s == dJ {
		goto t
	}
	iA = m.G23
	if s == iA {
		goto ah
	}
	iB = m.G24
	if s == iB {
		goto ah
	}
	iC = m.G5
	if s != iC {
		goto bB
	}
ah:
	iD = m.G23
	bC = base.B2i32(s == iD)
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if bC < 0 {
		goto t
	}
	if bC != 0 {
		goto bD
	}
	iF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, iF, bz, bA, bB)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
t:
	Fn9712(m, aU, L, K, N)
	a = m.M
u:
	c = 1128
	goto a
bi:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aj
	}
	h5 = m.G17
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, cK, h6)
	a = m.M
	if h7 != 0 {
		goto bE
	}
	d = 1128
	goto b
aj:
	bq = Fn9729(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	if bq != 0 {
		y = bq
		goto bk
	}
	d = 1128
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ak:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	bO = jw
bF:
	W = *(*int32)(unsafe.Add(a, uint32(bO)))
	if W == 0 {
		goto bG
	}
	jx = m.G5
	if W != jx {
		goto bH
	}
bG:
	eT = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if eT != 0 {
		bO = eT
		goto bF
	}
	bP = 0
	ar = bP
	u = bP
	v = bP
bI:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eW
	eX = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[594])))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[599])))
	jA = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jz, bR, jA)
	a = m.M
	if aG == eW {
		goto bJ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	l = aG
bL:
	jE = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[600])))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if e3 == 0 {
		goto bM
	}
	jG = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, l0, e2)
	a = m.M
	X = jG
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	aH = 1142
	if X == 0 {
		q = l
		r = aH
		goto d
	}
	jI = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[601])))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if e5 == 0 {
		goto bO
	}
	jK = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	Y = jK
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Y != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C = l
	w = 1142
f:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fU
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a4 == fU {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a5 == fX {
		goto w
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fY {
		goto w
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fZ
	if fZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0
	if C == f0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 == f3 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 == f6 {
		goto z
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto z
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
z:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	j0 = m.G17
	if ga == f9 {
		e = w
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j0)))
	if ab == D {
		goto A
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(j1)+84))
	if gb&67108864 == 0 {
		goto bR
	}
	j2 = Fn9727(m, ab, D)
	a = m.M
	bY = j2
al:
	if bY == 0 {
		e = w
		goto c
	}
A:
	a8 = m.G1
	Fn9710(m, a8+6487, w, a8+2355)
	a = m.M
	Fn9711(m, a0, b+32, b+40, b+20)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[594])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[595])))
	kb = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ka, bZ, kb)
	a = m.M
	if aL == 0 {
		goto bS
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	E = aL
bU:
	kf = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[596])))
	ac = m.Env.X_PyType_Lookup(m, gi, gj)
	a = m.M
	if ac == 0 {
		goto bV
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kg)+136))
	if gk != 0 {
		goto bW
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gl {
		g = ac
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl + 1
	g = ac
am:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gn
	kj = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[597])))
	ad = m.Env.X_PyType_Lookup(m, gp, gq)
	a = m.M
	if ad == gn {
		goto bX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+136))
	if gs != 0 {
		goto bY
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	ae = ad
	gu = gr
b0:
	kl = m.G28
	if gu == kl {
		goto b1
	}
	aM = ae
	at = 0
	gz = -2147483648
	gA = br
b2:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aN = Fn9722(m, aM, gA, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	if at == gB {
		goto B
	}
	gC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gC {
		goto B
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gD
	if gD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gE {
		goto an
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gF
	if gF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	if aN == gG {
		goto C
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gH {
		goto ao
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gI
	if gI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gJ {
		goto ap
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	if gK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	b1 = km
b3:
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	if af == 0 {
		goto b4
	}
	kn = m.G5
	if af != kn {
		goto b5
	}
b4:
	gL = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if gL != 0 {
		b1 = gL
		goto b3
	}
	b2 = 0
	ag = b2
	ah = b2
	ai = b2
b6:
	gO = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[594])))
	b4 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[598])))
	kq = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, b4, kq)
	a = m.M
	if aO == 0 {
		goto b7
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gP + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	au = aO
b9:
	ku = m.Env.PyObject_DelItem(m, au, l0)
	a = m.M
	if 0 <= ku {
		goto ca
	}
	b7 = au
aq:
	av = 0
	Fn9694(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	Fn9694(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	Fn9694(m, b7)
	a = m.M
	Fn9694(m, av)
	a = m.M
	g8 = m.G1
	Fn9710(m, g8+6487, 1146, g8+2355)
	a = m.M
	Fn9711(m, bc, b+24, b+28, b+44)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	if aw == av {
		goto D
	}
	x = Fn9723(m, g, aw, 0)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g9 {
		goto ar
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ha
	if ha != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hb {
		goto as
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hc
	if hc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hd
	if x == hd {
		goto D
	}
	kz = m.G23
	if x == kz {
		goto at
	}
	kA = m.G24
	if x == kA {
		goto at
	}
	kB = m.G5
	if x != kB {
		goto cb
	}
at:
	kC = m.G23
	cb = base.B2i32(x == kC)
cc:
	he = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < he {
		goto au
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hf
	if hf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	if cb < 0 {
		goto D
	}
	if cb != 0 {
		goto cd
	}
	kE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, kE, b8, b9, ca)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cc
D:
	Fn9712(m, bc, ag, ah, ai)
	a = m.M
	e = 1145
c:
	hg = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	be = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = ar
	if be == 0 {
		goto E
	}
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hh {
		goto E
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hi
	if hi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto F
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		c = e
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		c = e
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = e
	goto a
av:
	iQ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[602])))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dV == 0 {
		goto ce
	}
	iS = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, P, dU)
	a = m.M
	t = iS
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	bG = 1133
	if t == 0 {
		c = bG
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	iU = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[603])))
	iV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if dZ == 0 {
		goto cg
	}
	iW = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, t, dY)
	a = m.M
	k = iW
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		c = bG
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto ax
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iY = m.G23
	if k == iY {
		goto ay
	}
	iZ = m.G24
	if k == iZ {
		goto ay
	}
	i0 = m.G5
	if k != i0 {
		goto ci
	}
ay:
	i1 = m.G23
	d3 = base.B2i32(k == i1)
cj:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d6
	if d3 == d6 {
		goto ck
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	d8 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[594])))
	bH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[604])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, i2, bH, i3)
	a = m.M
	if aE == d7 {
		goto cl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	T = aE
cn:
	jm = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[605])))
	jn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eA == 0 {
		goto co
	}
	jo = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, T, ez)
	a = m.M
	p = jo
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bM = 1135
	if p == 0 {
		c = bM
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jr = m.G28
	if jq == jr {
		goto cq
	}
	aY = -2147483648
	A = 0
	U = p
	aZ = br
G:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	V = Fn9722(m, U, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if A == eH {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eM
	if V == eM {
		c = bM
		goto a
	}
	js = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[606])))
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jt)+76))
	if eO == 0 {
		goto cr
	}
	ju = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, l0, eN, V)
	a = m.M
	eP = ju
cs:
	if eP < 0 {
		c = bM
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eQ {
		goto g
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eR
	if eR != 0 {
		goto g
	}
	eS = V
ct:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ak
h:
	iG = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[606])))
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dO == 0 {
		goto cu
	}
	iI = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, l0, dN)
	a = m.M
	O = iI
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O != 0 {
		goto cw
	}
	c = 1131
	goto a
bl:
	iy = m.G4
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.Env.PyErr_SetObject(m, iz, cM)
	a = m.M
	goto u
bm:
	cP = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, G, y, cL)
	a = m.M
	if cP == 0 {
		goto u
	}
	f = cP
	goto aa
s:
	bx = 1128
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		c = bx
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		c = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bx
	goto a
bn:
	iw = m.G4
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetObject(m, ix, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto s
bo:
	aR = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, H, y, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	if aR == 0 {
		goto s
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	I = aR
	cW = ib
	goto bq
br:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cX + 1
cx:
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cY + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto aC
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	aA = aT
	aj = aS
	c1 = b
	c2 = 1
	goto bs
bv:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = df + 1
cz:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
cA:
	ig = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	L = bu
	N = ig
	goto bw
bx:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto aD
	}
	ij = m.G17
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dj, ik)
	a = m.M
	if il != 0 {
		goto cB
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	by = dk
	goto ae
aD:
	bw = Fn9729(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	dl = 0
	if bw == dl {
		by = dl
		goto ae
	}
	ak = bw
	goto bz
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto aE
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	if L == do {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	if K == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[607])))
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(io)+64))
	if dw != 0 {
		goto cC
	}
	ip = m.Env.PyObject_Call(m, f, dv, int32(0))
	a = m.M
	al = ip
aF:
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto aG
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if al == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dA {
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dB
	if dB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
cC:
	iq = m.G1
	ir = m.Env.Py_EnterRecursiveCall(m, iq+10679)
	a = m.M
	if ir != 0 {
		goto aH
	}
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, f, dv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dx != 0 {
		al = dx
		goto aF
	}
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto aH
	}
	it = m.G1
	iu = m.G16
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.Env.PyErr_SetString(m, iv, it+42561)
	a = m.M
aH:
	al = 0
	goto aF
bD:
	Fn9694(m, bz)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dM
	Fn9694(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM
	Fn9694(m, bB)
	a = m.M
	Fn9712(m, aU, L, K, N)
	a = m.M
	goto h
bB:
	iE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bC = iE
	goto bC
cu:
	iJ = m.Env.PyObject_GetAttr(m, l0, dN)
	a = m.M
	O = iJ
	goto cv
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dP {
		goto aI
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ
	if dQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	iK = m.G5
	if O != iK {
		goto ak
	}
	dR = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[594])))
	bE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[608])))
	iM = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bE, iM)
	a = m.M
	if aD == 0 {
		goto cD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dS {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dS + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	P = aD
	goto av
cD:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aJ
	}
	iN = m.G17
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, dT, iO)
	a = m.M
	if iP != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = 1133
	goto a
aJ:
	bF = Fn9729(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	if bF != 0 {
		P = bF
		goto av
	}
	c = 1133
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	iT = m.Env.PyObject_GetAttr(m, P, dU)
	a = m.M
	t = iT
	goto cf
cg:
	iX = m.Env.PyObject_GetAttr(m, t, dY)
	a = m.M
	k = iX
	goto ch
ci:
	d2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if d2 < 0 {
		c = bG
		goto a
	}
	d3 = d2
	goto cj
ck:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[594])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[604])))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i7, bJ, i8)
	a = m.M
	if aF == eb {
		goto cG
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ed + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	Q = aF
cI:
	jc = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[609])))
	jd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eg == 0 {
		goto cJ
	}
	je = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, Q, ef)
	a = m.M
	o = je
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	eh = 1138
	if o == 0 {
		d = eh
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jh = m.G28
	if jg == jh {
		goto cL
	}
	aW = -2147483648
	z = 0
	R = o
	aX = br
L:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	S = Fn9722(m, R, aX, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	if z == eo {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		goto aL
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = es
	if es != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	if S == et {
		d = eh
		goto b
	}
	ji = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[606])))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jj)+76))
	if ev == 0 {
		goto cM
	}
	jk = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, l0, eu, S)
	a = m.M
	ew = jk
cN:
	if 0 <= ew {
		goto cO
	}
	c = 1138
	goto a
cl:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto aM
	}
	i4 = m.G17
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, ea, i5)
	a = m.M
	if i6 != 0 {
		goto cP
	}
	d = 1135
	goto b
aM:
	bI = Fn9729(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bI != 0 {
		T = bI
		goto cn
	}
	d = 1135
	goto b
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cG:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aN
	}
	i9 = m.G17
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, ee, ja)
	a = m.M
	if jb != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = 1138
	goto a
aN:
	bK = Fn9729(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	if bK != 0 {
		Q = bK
		goto cI
	}
	c = 1138
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cJ:
	jf = m.Env.PyObject_GetAttr(m, Q, ef)
	a = m.M
	o = jf
	goto cK
cL:
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ek + 1
cR:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = el + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	bL = 1
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		aW = bL
		z = an
		R = ao
		aX = b
		goto L
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		aW = bL
		z = an
		R = ao
		aX = b
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aW = bL
	z = an
	R = ao
	aX = b
	goto L
cM:
	jl = m.Env.PyObject_SetAttr(m, l0, eu, S)
	a = m.M
	ew = jl
	goto cN
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto g
	}
	eS = S
	goto ct
co:
	jp = m.Env.PyObject_GetAttr(m, T, ez)
	a = m.M
	p = jp
	goto cp
cq:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD + 1
cT:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	bN = 1
	eF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eF {
		aY = bN
		A = ap
		U = aq
		aZ = b
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		aY = bN
		A = ap
		U = aq
		aZ = b
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aY = bN
	A = ap
	U = aq
	aZ = b
	goto G
cr:
	jv = m.Env.PyObject_SetAttr(m, l0, eN, V)
	a = m.M
	eP = jv
	goto cs
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eU + 1
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eV {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eV + 1
cW:
	jy = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	ar = W
	u = bQ
	v = jy
	goto bI
d:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fR
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 == fR {
		C = q
		w = r
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fS {
		C = q
		w = r
		goto f
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fT
	if fT != 0 {
		C = q
		w = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	C = q
	w = r
	goto f
bJ:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aO
	}
	jB = m.G17
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eZ, jC)
	a = m.M
	if jD != 0 {
		goto cX
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = e0
cY:
	q = e1
	r = 1142
	goto d
aO:
	bS = Fn9729(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	if bS != 0 {
		l = bS
		goto bL
	}
	e1 = 0
	goto cY
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bM:
	jH = m.Env.PyObject_GetAttr(m, l0, e2)
	a = m.M
	X = jH
	goto bN
bO:
	jL = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	Y = jL
	goto bP
bQ:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[610])))
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if e7 == 0 {
		goto cZ
	}
	jO = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, l0, e6)
	a = m.M
	Z = jO
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Z != 0 {
		goto c1
	}
	q = l
	r = 1143
	goto d
cZ:
	jP = m.Env.PyObject_GetAttr(m, l0, e6)
	a = m.M
	Z = jP
	goto c0
c1:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G28
	if jQ == jR {
		goto c2
	}
	as = l
	aa = 0
	fc = b | dd
	fd = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	jS = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if B == 0 {
		aI = as
		aJ = aa
		goto c4
	}
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fe {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fe + 1
c5:
	ff = m.Env.PyObject_Vectorcall(m, as, fc, fd, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ff
	if aa == 0 {
		goto N
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto N
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		goto aP
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fk {
		goto aQ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fl
	if fl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fo {
		goto aS
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fp
	if fp != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ff != 0 {
		goto c6
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = 0
	aJ = jT
c4:
	if aJ == 0 {
		q = aI
		r = aH
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fs {
		q = aI
		r = aH
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ft
	if ft != 0 {
		q = aI
		r = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	q = aI
	r = aH
	goto d
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e8 + 1
c7:
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto aU
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	as = a2
	aa = a1
	fc = b
	fd = 2
	goto c3
c6:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fu {
		goto aV
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fv
	if fv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aV:
	if u == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if ar == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	if v == 0 {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	jU = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[591])))
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fD == 0 {
		goto c9
	}
	jW = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, l0, fC)
	a = m.M
	i = jW
da:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	fE = 1148
	if i == 0 {
		c = fE
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fF {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fF + 1
db:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aK = m.Env.PyObject_VectorcallMethod(m, jZ, b, int32(-2147483647), fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if fH < 1073741824 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
R:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fL
	if aK == fL {
		c = fE
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fM {
		goto aW
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fN
	if fN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	fO = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < fP {
		ch = fO
		goto V
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP + 1
	ch = fQ
	goto V
c9:
	jX = m.Env.PyObject_GetAttr(m, l0, fC)
	a = m.M
	i = jX
	goto da
dc:
	bU = fH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fJ = bU
de:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fK
	if fK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto R
dd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fI {
		goto R
	}
	fJ = fI
	goto de
bR:
	j3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+84))
	if -1 < j4 {
		goto i
	}
	if -1 < gb {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if j5&1073741824 == 0 {
		goto i
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if j6&64 == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if bV == 0 {
		goto df
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if gc < 1 {
		e = w
		goto c
	}
	bW = bV + 16
	gd = gc
dg:
	j7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if j7 == D {
		goto A
	}
	ge = gd + -1
	if ge == 0 {
		e = w
		goto c
	}
	bW = bW + 4
	gd = ge
	goto dg
i:
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ab, D)
	a = m.M
	bY = j9
	goto al
df:
	bX = ab
dh:
	if bX == 0 {
		goto di
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	if gf != D {
		bX = gf
		goto dh
	}
	goto A
di:
	j8 = m.G20
	bY = base.B2i32(D == j8)
	goto al
bS:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto aX
	}
	kc = m.G17
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, gh, kd)
	a = m.M
	if ke != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = 1145
	goto c
aX:
	b0 = Fn9729(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b0
	if b0 != 0 {
		E = b0
		goto bU
	}
	e = 1145
	goto c
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bW:
	gm = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, ac, E, gi)
	a = m.M
	if gm != 0 {
		g = gm
		goto am
	}
	e = 1145
	goto c
bV:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, gj)
	a = m.M
	e = 1145
	goto c
j:
	kF = m.Env.PyThreadState_Get(m)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9800(m, kF, kG, kH, kI)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	e = 1147
	goto c
C:
	b6 = 1145
	g6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g6 {
		e = b6
		goto c
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g7
	if g7 != 0 {
		e = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = b6
	goto c
bX:
	kx = m.G4
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetObject(m, ky, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto C
bY:
	a9 = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, ad, E, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	if a9 == 0 {
		goto C
	}
	kk = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ae = a9
	gu = kk
	goto b0
b1:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gv {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gv + 1
dk:
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gw + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	aM = bb
	at = ba
	gz = 1
	gA = b
	goto b2
b5:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gM + 1
dm:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gN + 1
dn:
	ko = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = b3
	ah = af
	ai = ko
	goto b6
b7:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto aZ
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, gQ, ks)
	a = m.M
	if kt != 0 {
		goto do
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gR
	b7 = gR
	goto aq
aZ:
	b5 = Fn9729(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	gS = 0
	if b5 == gS {
		b7 = gS
		goto aq
	}
	au = b5
	goto b9
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
ca:
	gT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gT {
		goto a0
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gU
	if gU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a0:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gV
	if ag == gV {
		goto S
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gW {
		goto S
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gX
	if gX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	if ah == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	if ai == 0 {
		goto U
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g0 {
		goto U
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g1
	if g1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[607])))
	bd = Fn9723(m, g, kw, 0)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g2 {
		goto a1
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g3
	if g3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	if bd == 0 {
		e = 1145
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g4 {
		goto j
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g5
	if g5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto j
cd:
	Fn9694(m, b8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	Fn9694(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	Fn9694(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	Fn9712(m, bc, ag, ah, ai)
	a = m.M
	goto j
cb:
	kD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	cb = kD
	goto cc
}
