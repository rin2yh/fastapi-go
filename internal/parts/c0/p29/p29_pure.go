//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p28"
	"unsafe"
)

func Fn254(m *base.Module, l0 int32) int32 {
	Fn248(m, l0)
	return 0
}
func Fn2292(m *base.Module) int32 {
	a := m.M
	var dK, b, bw, c, T, dL, dM, dN, dO, dP, dQ, bx, aJ, dR, dS, dT int32
	var dU, dV, by, U, dW, dX, dY, dZ, d0, d1, bz, V, d2, d3, d4, d5 int32
	var d6, d7, bA, aK, d8, d9, ea, eb, ec, bB, aL, ed, ee, ef, eg, eh int32
	var bC, W, ei, ej, ek, el, em, en, bD, X, eo, ep, eq, er, es, et int32
	var bE, Y, eu, ev, ew, ex, ey, ez, bF, Z, eA, eB, eC, eD, eE, eF int32
	var bG, aa, eG, eH, eI, eJ, eK, eL, bH, ab, eM, eN, eO, eP, eQ, eR int32
	var bI, ac, eS, eT, eU, eV, eW, eX, bJ, ad, eY, eZ, e0, e1, e2, e3 int32
	var bK, ae, e4, e5, e6, e7, e8, e9, bL, w, fa, fb, fc, fd, fe, ff int32
	var fg, bM, aM, fh, fi, fj, fk, fl, bN, aN, fm, fn, fo, fp, fq, bO int32
	var f, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, bP, g int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, bQ, d, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, bR, af, f5 int32
	var f6, f7, f8, f9, ga, bS, aO, gb, gc, gd, ge, gf, bT, ag, gg, gh int32
	var gi, gj, gk, gl, bU, k, gm, gn, gp, gq, gr, gs, gt, gu, gv, bV int32
	var l, gw, gx, gy, gz, gA, gB, gC, gD, gE, bW, ah, gF, gG, gH, gI int32
	var gJ, gK, bX, ai, gL, gM, gN, gO, gP, gQ, bY, q, gR, gS, gT, gU int32
	var gV, gW, gX, gY, bZ, x, gZ, g0, g1, g2, g3, g4, g5, b0, aj, g6 int32
	var g7, g8, g9, ha, hb, b1, aP, hc, hd, he, hf, hg, b2, aQ, hh, hi int32
	var hj, hk, hl, b3, ak, hm, hn, ho, hp, hq, hr, b4, aR, hs, ht, hu int32
	var hv, hw, b5, al, hx, hy, hz, hA, hB, hC, b6, y, hD, hE, hF, hG int32
	var hH, hI, hJ, b7, aS, hK, hL, hM, hN, hO, b8, aT, hP, hQ, hR, hS int32
	var hT, b9, am, hU, hV, hW, hX, hY, hZ, ca, aU, h0, h1, h2, h3, h4 int32
	var cb, aV, h5, h6, h7, h8, h9, cc, an, ia, ib, ic, id, ie, ig, cd int32
	var aW, ih, ii, ij, ik, il, ce, aX, im, in, io, ip, iq, cf, aY, ir int32
	var is, it, iu, iv, cg, aZ, iw, ix, iy, iz, iA, ch, a0, iB, iC, iD int32
	var iE, iF, ci, z, iG, iH, iI, iJ, iK, iL, iM, cj, ao, iN, iO, iP int32
	var iQ, iR, iS, ck, a1, iT, iU, iV, iW, iX, cl, r, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, cm, i, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int32
	var cn, j, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, co, h, jq, jr int32
	var js, jt, ju, jv, jw, jx, jy, jz, jA, cp, ap, jB, jC, jD, jE, jF int32
	var jG, cq, a2, jH, jI, jJ, jK, jL, cr, a3, jM, jN, jO, jP, jQ, cs int32
	var s, jR, jS, jT, jU, jV, jW, jX, jY, ct, A, jZ, j0, j1, j2, j3 int32
	var j4, j5, cu, aq, j6, j7, j8, j9, ka, kb, cv, ar, kc, kd, ke, kf int32
	var kg, kh, cw, as, ki, kj, kk, kl, km, kn, cx, B, ko, kp, kq, kr int32
	var ks, kt, ku, cy, a4, kv, kw, kx, ky, kz, cz, at, kA, kB, kC, kD int32
	var kE, kF, cA, C, kG, kH, kI, kJ, kK, kL, kM, cB, D, kN, kO, kP int32
	var kQ, kR, kS, kT, cC, E, kU, kV, kW, kX, kY, kZ, k0, cD, au, k1 int32
	var k2, k3, k4, k5, k6, cE, e, k7, k8, k9, la, cF, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, cG, cH, bt, lk, ll, lm, ln, cI, av, lo, lp int32
	var lq, lr, ls, lt, cJ, n, lu, lv, lw, lx, ly, lz, lA, lB, lC, cK int32
	var F, lD, lE, lF, lG, lH, lI, lJ, cL, aw, lK, lL, lM, lN, lO, lP int32
	var cM, a5, lQ, lR, lS, lT, lU, cN, a6, lV, lW, lX, lY, lZ, cO, ax int32
	var l0, l1, l2, l3, l4, l5, cP, G, l6, l7, l8, l9, ma, mb, mc, cQ int32
	var a7, md, me, mf, mg, mh, cR, a8, mi, mj, mk, ml, mm, cS, a9, mn int32
	var mo, mp, mq, mr, cT, ba, ms, mt, mu, mv, mw, cU, bb, mx, my, mz int32
	var mA, mB, cV, bc, mC, mD, mE, mF, mG, cW, H, mH, mI, mJ, mK, mL int32
	var mM, mN, cX, I, mO, mP, mQ, mR, mS, mT, mU, cY, J, mV, mW, mX int32
	var mY, mZ, m0, m1, cZ, K, m2, m3, m4, m5, m6, m7, m8, c0, L, m9 int32
	var na, nb, nc, nd, ne, nf, c1, ay, ng, nh, ni, nj, nk, nl, c2, az int32
	var nm, nn, no, np, nq, nr, c3, bd, ns, nt, nu, nv, nw, c4, be, nx int32
	var ny, nz, nA, nB, c5, bf, nC, nD, nE, nF, nG, c6, bg, nH, nI, nJ int32
	var nK, nL, c7, bh, nM, nN, nO, nP, nQ, c8, aA, nR, c9, nS, nT, nU int32
	var nV, da, bi, nW, nX, nY, nZ, n0, db, bj, n1, n2, n3, n4, n5, dc int32
	var bk, n6, n7, n8, n9, oa, dd, bl, ob, oc, od, oe, of, de, bm, og int32
	var oh, oi, oj, ok, df, bn, ol, om, on, oo, op, dg, bo, oq, or, os int32
	var ot, ou, dh, N, ov, ow, ox, oy, oz, oA, oB, di, O, oC, oD, oE int32
	var oF, oG, oH, oI, dj, P, oJ, oK, oL, oM, oN, oO, oP, dk, aB, oQ int32
	var oR, oS, oT, oU, oV, dl, bp, oW, oX, oY, oZ, o0, dm, aC, o1, o2 int32
	var o3, o4, o5, o6, dn, Q, o7, o8, o9, pa, pb, pc, pd, do, t, pe int32
	var pf, pg, ph, pi, pj, pk, pl, dp, o, pm, pn, po, pp, pq, pr, ps int32
	var pt, pu, dq, bq, pv, pw, px, py, pz, dr, br, pA, pB, pC, pD, pE int32
	var ds, aD, pF, pG, pH, pI, pJ, pK, dt, u, pL, pM, du, pN, pO, pP int32
	var pQ, pR, dv, aE, pS, pT, pU, pV, pW, pX, dw, R, pY, pZ, p0, p1 int32
	var p2, p3, p4, dx, v, p5, p6, p7, p8, p9, qa, qb, qc, dy, p, qd int32
	var qe, qf, qg, qh, qi, qj, qk, ql, dz, aF, qm, qn, qo, qp, qq, qr int32
	var dA, S, qs, qt, qu, qv, qw, qx, qy, dB, aG, qz, qA, qB, qC, qD int32
	var qE, dC, aH, qF, qG, qH, qI, qJ, qK, dD, aI, qL, qM, qN, qO, qP int32
	var qQ, dE, dF, dG, bu, dH, bv, dI, dJ, bs int32
	dK = m.G0
	b = dK - 560
	m.G0 = b
	bw = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bs = bw
		goto b
	}
	T = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	bx = Fn2383(m, b+508, b+512, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = bx
	if bx == 0 {
		goto a
	}
	aJ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	by = Fn2383(m, b+504, b+512, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10]))) = by
	if by == 0 {
		goto a
	}
	U = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	bz = Fn2383(m, b+500, b+512, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15]))) = bz
	if bz == 0 {
		goto a
	}
	V = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	bA = Fn2383(m, b+496, b+512, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19]))) = bA
	if bA == 0 {
		goto a
	}
	aK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	ec = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	bB = Fn2383(m, b+492, b+512, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23]))) = bB
	if bB == 0 {
		goto a
	}
	aL = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	eg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	bC = Fn2383(m, b+488, b+512, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26]))) = bC
	if bC == 0 {
		goto a
	}
	W = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	en = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	bD = Fn2383(m, b+484, b+512, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31]))) = bD
	if bD == 0 {
		goto a
	}
	X = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	es = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	et = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	bE = Fn2383(m, b+480, b+512, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35]))) = bE
	if bE == 0 {
		goto a
	}
	Y = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[37])))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[38])))
	bF = Fn2383(m, b+476, b+512, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39]))) = bF
	if bF == 0 {
		goto a
	}
	Z = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	eE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	eF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[41])))
	bG = Fn2383(m, b+472, b+512, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42]))) = bG
	if bG == 0 {
		goto a
	}
	aa = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	bH = Fn2383(m, b+468, b+512, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45]))) = bH
	if bH == 0 {
		goto a
	}
	ab = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[48])))
	eR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	bI = Fn2383(m, b+464, b+512, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50]))) = bI
	if bI == 0 {
		goto a
	}
	ac = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	eX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	bJ = Fn2383(m, b+460, b+512, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53]))) = bJ
	if bJ == 0 {
		goto a
	}
	ad = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[48])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	bK = Fn2383(m, b+456, b+512, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56]))) = bK
	if bK == 0 {
		goto a
	}
	ae = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	bL = Fn2383(m, b+452, b+512, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[60]))) = bL
	if bL == 0 {
		goto a
	}
	w = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	bM = Fn2383(m, b+448, b+512, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66]))) = bM
	if bM == 0 {
		goto a
	}
	aM = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[68])))
	fl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[69])))
	bN = Fn2383(m, b+444, b+512, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[70]))) = bN
	if bN == 0 {
		goto a
	}
	aN = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	fp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[72])))
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	bO = Fn2383(m, b+440, b+512, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[74]))) = bO
	if bO == 0 {
		goto a
	}
	f = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	bP = Fn2383(m, b+436, b+512, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = bP
	if bP == 0 {
		goto a
	}
	g = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	bQ = Fn2383(m, b+432, b+512, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = bQ
	if bQ == 0 {
		goto a
	}
	d = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	bR = Fn2383(m, b+428, b+512, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = bR
	if bR == 0 {
		goto a
	}
	af = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	bS = Fn2383(m, b+424, b+512, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98]))) = bS
	if bS == 0 {
		goto a
	}
	aO = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	ge = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	gf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[102])))
	bT = Fn2383(m, b+420, b+512, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[103]))) = bT
	if bT == 0 {
		goto a
	}
	ag = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	gk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	gl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	bU = Fn2383(m, b+416, b+512, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[107]))) = bU
	if bU == 0 {
		goto a
	}
	k = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	gu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	bV = Fn2383(m, b+412, b+512, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = bV
	if bV == 0 {
		goto a
	}
	l = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	gE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	bW = Fn2383(m, b+408, b+512, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))) = bW
	if bW == 0 {
		goto a
	}
	ah = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	gK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	bX = Fn2383(m, b+404, b+512, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124]))) = bX
	if bX == 0 {
		goto a
	}
	ai = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	gP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	bY = Fn2383(m, b+400, b+512, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[128]))) = bY
	if bY == 0 {
		goto a
	}
	q = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	gX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	gY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	bZ = Fn2383(m, b+396, b+512, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = bZ
	if bZ == 0 {
		goto a
	}
	x = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	g5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	b0 = Fn2383(m, b+392, b+512, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137]))) = b0
	if b0 == 0 {
		goto a
	}
	aj = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	hb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	b1 = Fn2383(m, b+388, b+512, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[141]))) = b1
	if b1 == 0 {
		goto a
	}
	aP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[139])))
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[143])))
	b2 = Fn2383(m, b+384, b+512, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[144]))) = b2
	if b2 == 0 {
		goto a
	}
	aQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146])))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[147])))
	b3 = Fn2383(m, b+380, b+512, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[148]))) = b3
	if b3 == 0 {
		goto a
	}
	ak = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	hq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	hr = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	b4 = Fn2383(m, b+376, b+512, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[152]))) = b4
	if b4 == 0 {
		goto a
	}
	aR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[150])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	b5 = Fn2383(m, b+372, b+512, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[155]))) = b5
	if b5 == 0 {
		goto a
	}
	al = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	hB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	hC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	b6 = Fn2383(m, b+368, b+512, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159]))) = b6
	if b6 == 0 {
		goto a
	}
	y = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	hI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	b7 = Fn2383(m, b+364, b+512, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164]))) = b7
	if b7 == 0 {
		goto a
	}
	aS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	hN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[166])))
	hO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[167])))
	b8 = Fn2383(m, b+360, b+512, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[168]))) = b8
	if b8 == 0 {
		goto a
	}
	aT = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	hS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[170])))
	hT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[171])))
	b9 = Fn2383(m, b+356, b+512, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[172]))) = b9
	if b9 == 0 {
		goto a
	}
	am = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	hY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[174])))
	hZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	ca = Fn2383(m, b+352, b+512, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175]))) = ca
	if ca == 0 {
		goto a
	}
	aU = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[3])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[174])))
	h4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
	cb = Fn2383(m, b+348, b+512, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[177]))) = cb
	if cb == 0 {
		goto a
	}
	aV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[180])))
	cc = Fn2383(m, b+344, b+512, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[181]))) = cc
	if cc == 0 {
		goto a
	}
	an = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	ie = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[183])))
	ig = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[184])))
	cd = Fn2383(m, b+340, b+512, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185]))) = cd
	if cd == 0 {
		goto a
	}
	aW = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	ik = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[183])))
	il = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[187])))
	ce = Fn2383(m, b+336, b+512, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188]))) = ce
	if ce == 0 {
		goto a
	}
	aX = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = im
	in = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = in
	io = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	ip = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[190])))
	iq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	cf = Fn2383(m, b+332, b+512, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192]))) = cf
	if cf == 0 {
		goto a
	}
	aY = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	iu = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[194])))
	iv = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	cg = Fn2383(m, b+328, b+512, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[195]))) = cg
	if cg == 0 {
		goto a
	}
	aZ = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	iz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[197])))
	iA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[5])))
	ch = Fn2383(m, b+324, b+512, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[198]))) = ch
	if ch == 0 {
		goto a
	}
	a0 = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	iE = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	iF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[147])))
	ci = Fn2383(m, b+320, b+512, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[201]))) = ci
	if ci == 0 {
		goto a
	}
	z = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	iL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	iM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	cj = Fn2383(m, b+316, b+512, iK, iL, iM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205]))) = cj
	if cj == 0 {
		goto a
	}
	ao = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	iR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[207])))
	iS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[208])))
	ck = Fn2383(m, b+312, b+512, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[209]))) = ck
	if ck == 0 {
		goto a
	}
	a1 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	iW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[211])))
	iX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[73])))
	cl = Fn2383(m, b+308, b+512, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[212]))) = cl
	if cl == 0 {
		goto a
	}
	r = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	i4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	cm = Fn2383(m, b+304, b+512, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218]))) = cm
	if cm == 0 {
		goto a
	}
	i = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	je = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	jf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	cn = Fn2383(m, b+300, b+512, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222]))) = cn
	if cn == 0 {
		goto a
	}
	j = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	jo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	jp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	co = Fn2383(m, b+296, b+512, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225]))) = co
	if co == 0 {
		goto a
	}
	h = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jA
	cp = Fn2383(m, b+292, b+512, jx, jy, jz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228]))) = cp
	if cp == 0 {
		goto a
	}
	ap = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	jF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230])))
	jG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	cq = Fn2383(m, b+288, b+512, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[231]))) = cq
	if cq == 0 {
		goto a
	}
	a2 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	jK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[230])))
	jL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[154])))
	cr = Fn2383(m, b+284, b+512, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[233]))) = cr
	if cr == 0 {
		goto a
	}
	a3 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	jP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[235])))
	jQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	cs = Fn2383(m, b+280, b+512, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[236]))) = cs
	if cs == 0 {
		goto a
	}
	s = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	jX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	jY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	ct = Fn2383(m, b+276, b+512, jW, jX, jY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240]))) = ct
	if ct == 0 {
		goto a
	}
	A = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	j5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	cu = Fn2383(m, b+272, b+512, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243]))) = cu
	if cu == 0 {
		goto a
	}
	aq = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	ka = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[245])))
	kb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	cv = Fn2383(m, b+268, b+512, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[246]))) = cv
	if cv == 0 {
		goto a
	}
	ar = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	kg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[248])))
	kh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[249])))
	cw = Fn2383(m, b+264, b+512, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[250]))) = cw
	if cw == 0 {
		goto a
	}
	as = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	km = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[252])))
	kn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[253])))
	cx = Fn2383(m, b+260, b+512, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[254]))) = cx
	if cx == 0 {
		goto a
	}
	B = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	kt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	ku = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[258])))
	cy = Fn2383(m, b+256, b+512, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[259]))) = cy
	if cy == 0 {
		goto a
	}
	a4 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	ky = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[261])))
	kz = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	cz = Fn2383(m, b+252, b+512, kx, ky, kz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[262]))) = cz
	if cz == 0 {
		goto a
	}
	at = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	kE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[265])))
	kF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[266])))
	cA = Fn2383(m, b+248, b+512, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[267]))) = cA
	if cA == 0 {
		goto a
	}
	C = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	kL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	kM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	cB = Fn2383(m, b+244, b+512, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271]))) = cB
	if cB == 0 {
		goto a
	}
	D = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	kS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
	kT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[275])))
	cC = Fn2383(m, b+240, b+512, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[276]))) = cC
	if cC == 0 {
		goto a
	}
	E = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	kZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	k0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[279])))
	cD = Fn2383(m, b+236, b+512, kY, kZ, k0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[280]))) = cD
	if cD == 0 {
		goto a
	}
	au = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	k5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[283])))
	k6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[284])))
	cE = Fn2383(m, b+232, b+512, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[285]))) = cE
	if cE == 0 {
		goto a
	}
	e = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = la
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cF
	lb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	li = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	lj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	cG = Fn2383(m, b+228, b+512, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296]))) = cG
	if cG == 0 {
		goto a
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cH
	bt = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[3])))
	lm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[288])))
	ln = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[298])))
	cI = Fn2383(m, b+224, b+512, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[299]))) = cI
	if cI == cH {
		goto a
	}
	av = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	ls = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[302])))
	lt = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[303])))
	cJ = Fn2383(m, b+220, b+512, lr, ls, lt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[304]))) = cJ
	if cJ == 0 {
		goto a
	}
	n = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	lB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	lC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	cK = Fn2383(m, b+216, b+512, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308]))) = cK
	if cK == 0 {
		goto a
	}
	F = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	lI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[310])))
	lJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[311])))
	cL = Fn2383(m, b+212, b+512, lH, lI, lJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[312]))) = cL
	if cL == 0 {
		goto a
	}
	aw = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	lO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[315])))
	lP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
	cM = Fn2383(m, b+208, b+512, lN, lO, lP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[317]))) = cM
	if cM == 0 {
		goto a
	}
	a5 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	lU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[319])))
	cN = Fn2383(m, b+204, b+512, lS, lT, lU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[320]))) = cN
	if cN == 0 {
		goto a
	}
	a6 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	lY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[322])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[319])))
	cO = Fn2383(m, b+200, b+512, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[323]))) = cO
	if cO == 0 {
		goto a
	}
	ax = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[325])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[326])))
	cP = Fn2383(m, b+196, b+512, l3, l4, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[327]))) = cP
	if cP == 0 {
		goto a
	}
	G = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	mb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[310])))
	mc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[330])))
	cQ = Fn2383(m, b+192, b+512, ma, mb, mc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[331]))) = cQ
	if cQ == 0 {
		goto a
	}
	a7 = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = md
	me = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3])))
	mg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[333])))
	mh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[334])))
	cR = Fn2383(m, b+188, b+512, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[335]))) = cR
	if cR == 0 {
		goto a
	}
	a8 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	ml = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[337])))
	mm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[338])))
	cS = Fn2383(m, b+184, b+512, mk, ml, mm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[339]))) = cS
	if cS == 0 {
		goto a
	}
	a9 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	mq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[341])))
	mr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[342])))
	cT = Fn2383(m, b+180, b+512, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[343]))) = cT
	if cT == 0 {
		goto a
	}
	ba = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[345])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[346])))
	cU = Fn2383(m, b+176, b+512, mu, mv, mw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[347]))) = cU
	if cU == 0 {
		goto a
	}
	bb = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	mA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[349])))
	mB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[350])))
	cV = Fn2383(m, b+172, b+512, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[351]))) = cV
	if cV == 0 {
		goto a
	}
	bc = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	mF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[353])))
	mG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[354])))
	cW = Fn2383(m, b+168, b+512, mE, mF, mG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[355]))) = cW
	if cW == 0 {
		goto a
	}
	H = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[358])))
	mN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[359])))
	cX = Fn2383(m, b+164, b+512, mL, mM, mN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[360]))) = cX
	if cX == 0 {
		goto a
	}
	I = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	mT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[362])))
	mU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[363])))
	cY = Fn2383(m, b+160, b+512, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[364]))) = cY
	if cY == 0 {
		goto a
	}
	J = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	m0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[366])))
	m1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[363])))
	cZ = Fn2383(m, b+156, b+512, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[367]))) = cZ
	if cZ == 0 {
		goto a
	}
	K = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	m7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	m8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[363])))
	c0 = Fn2383(m, b+152, b+512, m6, m7, m8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370]))) = c0
	if c0 == 0 {
		goto a
	}
	L = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	ne = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[372])))
	nf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[363])))
	c1 = Fn2383(m, b+148, b+512, nd, ne, nf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[373]))) = c1
	if c1 == 0 {
		goto a
	}
	ay = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	nk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[375])))
	nl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[376])))
	c2 = Fn2383(m, b+144, b+512, nj, nk, nl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[377]))) = c2
	if c2 == 0 {
		goto a
	}
	az = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = no
	np = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	nq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[379])))
	nr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[380])))
	c3 = Fn2383(m, b+140, b+512, np, nq, nr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[381]))) = c3
	if c3 == 0 {
		goto a
	}
	bd = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	nv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	nw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[319])))
	c4 = Fn2383(m, b+136, b+512, nu, nv, nw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[383]))) = c4
	if c4 == 0 {
		goto a
	}
	be = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	nA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[385])))
	nB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[386])))
	c5 = Fn2383(m, b+132, b+512, nz, nA, nB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[387]))) = c5
	if c5 == 0 {
		goto a
	}
	bf = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	nF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[389])))
	nG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[386])))
	c6 = Fn2383(m, b+128, b+512, nE, nF, nG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[390]))) = c6
	if c6 == 0 {
		goto a
	}
	bg = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	nK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[290])))
	nL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[392])))
	c7 = Fn2383(m, b+124, b+512, nJ, nK, nL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[393]))) = c7
	if c7 == 0 {
		goto a
	}
	bh = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	nP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[395])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[396])))
	c8 = Fn2383(m, b+120, b+512, nO, nP, nQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[397]))) = c8
	if c8 == 0 {
		goto a
	}
	aA = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nR
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = c9
	nS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	nU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[213])))
	nV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[399])))
	da = Fn2383(m, b+116, b+512, nT, nU, nV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[400]))) = da
	if da == 0 {
		goto a
	}
	bi = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[402])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[403])))
	db = Fn2383(m, b+112, b+512, nY, nZ, n0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[404]))) = db
	if db == 0 {
		goto a
	}
	bj = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[313])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[392])))
	dc = Fn2383(m, b+108, b+512, n3, n4, n5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[406]))) = dc
	if dc == 0 {
		goto a
	}
	bk = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[408])))
	oa = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[396])))
	dd = Fn2383(m, b+104, b+512, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[409]))) = dd
	if dd == 0 {
		goto a
	}
	bl = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	oe = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[411])))
	of = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[412])))
	de = Fn2383(m, b+100, b+512, od, oe, of, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[413]))) = de
	if de == 0 {
		goto a
	}
	bm = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[3])))
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[415])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[392])))
	df = Fn2383(m, b+96, b+512, oi, oj, ok, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[416]))) = df
	if df == 0 {
		goto a
	}
	bn = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = om
	on = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[418])))
	op = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[354])))
	dg = Fn2383(m, b+92, b+512, on, oo, op, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[419]))) = dg
	if dg == 0 {
		goto a
	}
	bo = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = or
	os = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	ot = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[421])))
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[422])))
	dh = Fn2383(m, b+88, b+512, os, ot, ou, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[423]))) = dh
	if dh == 0 {
		goto a
	}
	N = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	oA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[426])))
	oB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[427])))
	di = Fn2383(m, b+84, b+512, oz, oA, oB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[428]))) = di
	if di == 0 {
		goto a
	}
	O = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	oH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[432])))
	oI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[433])))
	dj = Fn2383(m, b+80, b+512, oG, oH, oI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[434]))) = dj
	if dj == 0 {
		goto a
	}
	P = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	oO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[436])))
	oP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[437])))
	dk = Fn2383(m, b+76, b+512, oN, oO, oP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[438]))) = dk
	if dk == 0 {
		goto a
	}
	aB = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	oU = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[436])))
	oV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[440])))
	dl = Fn2383(m, b+72, b+512, oT, oU, oV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[441]))) = dl
	if dl == 0 {
		goto a
	}
	bp = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[443])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[444])))
	dm = Fn2383(m, b+68, b+512, oY, oZ, o0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[445]))) = dm
	if dm == 0 {
		goto a
	}
	aC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	o5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[447])))
	o6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[448])))
	dn = Fn2383(m, b+64, b+512, o4, o5, o6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[449]))) = dn
	if dn == 0 {
		goto a
	}
	Q = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	pc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[452])))
	pd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[453])))
	do = Fn2383(m, b+60, b+512, pb, pc, pd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[454]))) = do
	if do == 0 {
		goto a
	}
	t = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = pg
	ph = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	pk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[452])))
	pl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[456])))
	dp = Fn2383(m, b+56, b+512, pj, pk, pl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[457]))) = dp
	if dp == 0 {
		goto a
	}
	o = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	pt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[452])))
	pu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[460])))
	dq = Fn2383(m, b+52, b+512, ps, pt, pu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[461]))) = dq
	if dq == 0 {
		goto a
	}
	bq = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	py = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[463])))
	pz = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[464])))
	dr = Fn2383(m, b+48, b+512, px, py, pz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[465]))) = dr
	if dr == 0 {
		goto a
	}
	br = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3])))
	pD = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[467])))
	pE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[338])))
	ds = Fn2383(m, b+44, b+512, pC, pD, pE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[468]))) = ds
	if ds == 0 {
		goto a
	}
	aD = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	pJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[470])))
	pK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[471])))
	dt = Fn2383(m, b+40, b+512, pI, pJ, pK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[472]))) = dt
	if dt == 0 {
		goto a
	}
	u = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pM
	du = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = du
	pN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	pQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[476])))
	pR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[477])))
	dv = Fn2383(m, b+36, b+512, pP, pQ, pR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[478]))) = dv
	if dv == 0 {
		goto a
	}
	aE = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	pW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[476])))
	pX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[480])))
	dw = Fn2383(m, b+32, b+512, pV, pW, pX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[481]))) = dw
	if dw == 0 {
		goto a
	}
	R = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	p3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[483])))
	p4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[484])))
	dx = Fn2383(m, b+28, b+512, p2, p3, p4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[485]))) = dx
	if dx == 0 {
		goto a
	}
	v = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	qb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[483])))
	qc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[487])))
	dy = Fn2383(m, b+24, b+512, qa, qb, qc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[488]))) = dy
	if dy == 0 {
		goto a
	}
	p = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	qk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[483])))
	ql = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[490])))
	dz = Fn2383(m, b+20, b+512, qj, qk, ql, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[491]))) = dz
	if dz == 0 {
		goto a
	}
	aF = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	qq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[493])))
	qr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[494])))
	dA = Fn2383(m, b+16, b+512, qp, qq, qr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[495]))) = dA
	if dA == 0 {
		goto a
	}
	S = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	qx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[497])))
	qy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[498])))
	dB = Fn2383(m, b+12, b+512, qw, qx, qy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[499]))) = dB
	if dB == 0 {
		goto a
	}
	aG = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	qD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[497])))
	qE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[501])))
	dC = Fn2383(m, b+8, b+512, qC, qD, qE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[502]))) = dC
	if dC == 0 {
		goto a
	}
	aH = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	qJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[504])))
	qK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[505])))
	dD = Fn2383(m, b+4, b+512, qI, qJ, qK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[506]))) = dD
	if dD == 0 {
		goto a
	}
	aI = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b))) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	qP = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[509])))
	qQ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[510])))
	dE = Fn2383(m, b, b+512, qO, qP, qQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[511]))) = dE
	if dE == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		bs = 0
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	bu = 0
	if dG == bu {
		dJ = bu
		goto c
	}
	bs = bu
b:
	m.G0 = b + 560
	return bs
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bs = dJ
	goto b
a:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		bs = bw
		goto b
	}
	bv = -1
	dI = dH + bv
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		bs = bv
		goto b
	}
	dJ = bv
	goto c
}
func Fn10686(m *base.Module, l0 int32) int32 {
	a := m.M
	var jZ, n, j0, c1, j1, j2, j3, c2, c3, bM, cb, c4, c5, c6, c7, c8 int32
	var c9, cc, j4, j5, j6, j7, cd, da, ce, db, j8, dc, cf, j9, dd, ka int32
	var de, df, dg, dh, di, dj, dk, cg, G, a6, dl, dm, ch, kb, kc, aV int32
	var bN, aF, kd, ke, dn, do, kf, dp, dq, ci, a7, kg, kh, cj, bO, ck int32
	var cl, bP, bQ, cm, cn, bR, co, ki, kj, dr, ds, bS, kk, bT, dt, du int32
	var kl, dv, dw, cp, bU, dx, dy, dz, cq, cr, dA, dB, dC, dD, dE, cs int32
	var dF, km, kn, ko, dG, bV, kp, dH, dI, kq, dJ, kr, dK, a8, dL, dM int32
	var dN, dO, ks, kt, ct, ku, kv, kw, dP, dQ, dR, dS, dT, dU, dV, kx int32
	var ky, kz, kA, kB, cu, kC, kD, kE, kF, cv, kG, kH, dW, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, aG, cw, kS, kT, kU, kV, kW, kX, bW int32
	var aW, dX, dY, kY, kZ, k0, dZ, d0, a9, k1, k2, aX, d1, k3, k4, k5 int32
	var d2, d3, d4, k6, cx, k7, aH, d5, k8, d6, aY, d7, k9, la, lb, d8 int32
	var d9, ea, eb, cy, lc, ld, ec, le, aI, ed, lf, ee, aZ, ef, lg, lh int32
	var li, eg, eh, ei, ej, cz, lj, lk, ek, ll, aJ, el, lm, em, a0, cA int32
	var ln, lo, lp, en, eo, ep, eq, lq, lr, z, er, bX, J, es, et, cB int32
	var W, cC, eu, ls, lt, Z, ev, lu, lv, ew, ex, lw, lx, aK, ly, ey int32
	var ez, lz, lA, lB, eA, eB, eC, eD, eE, eF, eG, eH, lC, lD, A, eI int32
	var K, eJ, eK, X, eL, cD, eM, lE, lF, aa, eN, lG, lH, eO, eP, eQ int32
	var lI, lJ, aL, cE, cF, cG, cH, eR, lK, eS, eT, lL, lM, lN, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, lO, lP, B, e2, L, e3, e4, ba, e5, Y int32
	var e6, cI, e7, lQ, lR, ab, e8, lS, lT, e9, fa, lU, lV, aM, lW, fb int32
	var fc, lX, lY, lZ, fd, fe, ff, fg, fh, fi, fj, fk, l1, l2, ae, l3 int32
	var fl, l4, fm, l5, l6, aN, fn, fo, C, fp, fq, fr, fs, bY, i, ft int32
	var fu, cJ, j, cK, fv, l7, l8, b, fw, l9, ma, fx, fy, fz, bb, mb int32
	var mc, md, me, ac, mf, mg, cL, fA, mh, mi, mj, fB, mk, ml, fC, fD int32
	var fE, fF, fG, bc, mm, mn, mo, mp, af, mq, mr, ms, mt, fH, mu, mv int32
	var fI, fJ, fK, fL, fM, bd, mw, mx, my, mz, ag, mA, mB, mC, mD, fN int32
	var mE, mF, fO, fP, fQ, fR, fS, be, mG, mH, mI, mJ, ah, mK, mL, mM int32
	var mN, fT, mO, mP, fU, fV, fW, fX, fY, bf, mQ, mR, mS, mT, ai, mU int32
	var mV, mW, mX, fZ, mY, mZ, f0, f1, f2, f3, f4, bg, m0, m1, m2, m3 int32
	var aj, m4, m5, m6, m7, f5, m8, m9, f6, f7, f8, f9, ga, bh, na, nb int32
	var nc, nd, ak, ne, nf, ng, nh, gb, ni, nj, gc, gd, ge, gf, nk, nl int32
	var a1, aO, gg, gh, nm, nn, no, gi, np, nq, gj, gk, gl, gm, gn, gp int32
	var bi, nr, ns, nt, nu, al, nv, nw, nx, ny, gq, nz, nA, gr, gs, gt int32
	var gu, gv, gw, bj, nB, nC, nD, nE, am, nF, nG, nH, nI, gx, nJ, nK int32
	var gy, gz, gA, gB, cM, gC, bk, nL, nM, nN, nO, a2, nP, gD, nQ, nR int32
	var aP, gE, gF, nS, nT, nU, gG, nV, nW, gH, gI, gJ, gK, gL, gM, bl int32
	var nX, nY, nZ, n0, an, n1, n2, n3, n4, gN, n5, n6, gO, gP, gQ, gR int32
	var gS, gT, bm, n7, n8, n9, oa, ao, ob, oc, od, oe, gU, of, og, gV int32
	var gW, gX, gY, gZ, bn, oh, oi, oj, ok, ap, ol, om, on, oo, g0, op int32
	var oq, g1, g2, g3, g4, g5, g6, bo, or, os, ot, ou, aq, ov, ow, ox int32
	var oy, g7, oz, oA, g8, g9, ha, hb, hc, bp, oB, oC, oD, oE, ar, oF int32
	var oG, oH, oI, hd, oJ, oK, he, hf, hg, hh, hi, hj, bq, oL, oM, oN int32
	var oO, as, oP, oQ, oR, oS, hk, oT, oU, hl, hm, hn, ho, hp, hq, br int32
	var oV, oW, oX, oY, at, oZ, o0, o1, o2, hr, o3, o4, hs, ht, hu, hv int32
	var hw, bs, o5, o6, o7, o8, au, o9, pa, pb, pc, hx, pd, pe, hy, hz int32
	var hA, hB, hC, hD, bt, pf, pg, ph, pi, ad, pj, pk, cN, hE, pl, pm int32
	var pn, hF, po, pp, hG, hH, hI, hJ, hK, pq, pr, aQ, ps, hL, hM, pt int32
	var pu, pv, hN, hO, hP, hQ, hR, hS, hT, hU, pw, px, a3, D, cO, hV int32
	var hW, hX, bZ, p, hY, hZ, h0, x, h1, cP, h2, py, pz, o, h3, pA int32
	var pB, h4, h5, h6, bu, pC, pD, pE, pF, av, pG, pH, pI, pJ, h7, pK int32
	var pL, h8, h9, ia, ib, ic, bv, pM, pN, pO, pP, H, pQ, b0, pR, pS int32
	var id, b1, pT, pU, aw, pV, ie, pW, ig, pX, pY, cQ, ih, ii, pZ, p0 int32
	var p1, p2, p3, ij, p4, p5, ik, il, im, in, io, bw, p6, p7, p8, p9 int32
	var I, qa, b2, qb, qc, ip, iq, qd, qe, ax, qf, ir, qg, is, qh, qi int32
	var cR, it, iu, qj, qk, ql, qm, qn, iv, qo, qp, iw, ix, iy, iz, qq int32
	var qr, aR, qs, iA, iB, qt, qu, qv, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var qw, qx, a4, E, iK, iL, iM, iN, cS, y, iO, iP, iQ, iR, F, cT int32
	var iS, qy, qz, r, iT, qA, qB, iU, iV, iW, iX, bx, qC, qD, qE, qF int32
	var ay, qG, qH, qI, qJ, iY, qK, qL, iZ, i0, i1, i2, i3, i4, by, qM int32
	var qN, qO, qP, az, qQ, qR, qS, qT, i5, qU, qV, i6, i7, i8, i9, ja int32
	var jb, bz, qW, qX, qY, qZ, aA, q0, q1, q2, q3, jc, q4, q5, jd, je int32
	var jf, jg, jh, q6, q7, aS, ji, q8, jj, jk, q9, ra, rb, jl, jm, jn int32
	var jo, jp, jq, jr, js, a5, jt, ju, rc, rd, re, jv, jw, S, T, U int32
	var V, jx, jy, jz, jA, jB, jC, cU, cV, jD, aB, aC, aD, aE, jE, s int32
	var q, t, u, v, w, jF, jG, cW, c, d, e, f, g, h, jH, jI int32
	var bA, bB, bC, bD, bE, N, O, P, Q, R, jJ, jK, bF, bG, bH, bI int32
	var b3, b4, b5, b6, jL, jM, bJ, bK, bL, b7, b8, b9, jN, jO, aT, aU int32
	var jP, jQ, jR, rf, rg, rh, cX, cY, jS, jT, k, l, ri, jU, rj, rk int32
	var cZ, jV, ca, rl, jW, jX, rm, rn, ro, rp, rq, rr, jY, c0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j8, ly, lK, lW, mf, mq, mA, mK, mU, m4, ne, nv, nF, nP, n1, ob
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ol, ov, oF, oP, oZ, o9, pj, ps, pG, pQ, qa, qs, qG, qQ, q0, q8
	jZ = m.G0
	n = jZ - 256
	m.G0 = n
	j0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[512])))
	if c1 == 0 {
		goto aY
	}
	if c1 != l0 {
		goto aZ
	}
	c0 = 0
o:
	m.G0 = n + 256
	return c0
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2 + 1
a0:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[512]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[513]))) = bM
	cb = 0
	if bM != 0 {
		goto a1
	}
	k = cb
	l = 1
b:
	ri = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[512])))
	if jU == 0 {
		goto a2
	}
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[513])))
	if k^1|base.B2i32(rk == 0) != 0 {
		ca = jU
		goto a3
	}
	cZ = m.G1
	Fn10708(m, cZ+26981, l, cZ+1833)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[512])))
	if jV == 0 {
		goto g
	}
	ca = jV
a3:
	rl = m.G1
	*(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[512]))) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jW {
		goto g
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jX
	if jX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
g:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[512])))
	if rr != 0 {
		goto a4
	}
	jY = -1
a5:
	c0 = jY
	goto o
aZ:
	j1 = m.G1
	j2 = m.G6
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	m.Env.PyErr_SetString(m, j3, j1+121648)
	a = m.M
	c0 = -1
	goto o
a1:
	c4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c4 + 1
a6:
	c5 = m.G1
	c6 = m.Env.PyImport_AddModuleRef(m, c5+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[514]))) = c6
	if c6 == 0 {
		k = cb
		l = 1
		goto b
	}
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[515]))) = c8
	if c8 == 0 {
		k = cb
		l = 1
		goto b
	}
	c9 = 0
	cc = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[512])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[514])))
	j6 = m.Env.PyObject_SetAttrString(m, j4, cc+106005, j5)
	a = m.M
	if !(c9 <= j6) {
		k = c9
		l = 1
		goto b
	}
	j7 = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(j7)))
	if cd&-65536 == 51314688 {
		goto a7
	}
	da = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(cd)>>(uint(da)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ce + 26986
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ce + 61814
	db = n + 48
	j8 = m.Env.PyOS_snprintf(m, db, int32(200), ce+92658, n+da)
	a = m.M
	dc = 1
	cf = 0
	j9 = m.Env.PyErr_WarnEx(m, cf, db, dc)
	a = m.M
	if j9 < cf {
		k = cf
		l = dc
		goto b
	}
a7:
	dd = 0
	ka = m.G1
	de = m.Env.PyTuple_New(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[516]))) = de
	if de == 0 {
		k = dd
		l = 1
		goto b
	}
	df = 0
	dg = m.G1
	dh = m.Env.PyBytes_FromStringAndSize(m, dg+125401, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[517]))) = dh
	if dh == 0 {
		k = df
		l = 1
		goto b
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+125401, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[518]))) = dk
	if dk == 0 {
		k = di
		l = 1
		goto b
	}
	cg = 0
	G = m.Env.PyBytes_FromStringAndSize(m, cg, int32(2945))
	a = m.M
	if G == cg {
		k = cg
		l = 1
		goto b
	}
	a6 = G + 16
	dl = 0
	dm = dl
	ch = dl
a8:
	kb = m.G1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb+506848+ch))))
	aV = dm
	bN = kc | 65280
	aF = ch + 1
a9:
	if bN&1 == 0 {
		goto ba
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+506848+aF))))
	*(*uint8)(unsafe.Add(a, uint32(a6+aV))) = uint8(ke)
	dn = 1
	bP = aV + dn
	bQ = aF + dn
bb:
	if 2945 <= uint32(bP) {
		goto bc
	}
	if bN&512 == 0 {
		dm = bP
		ch = bQ
		goto a8
	}
	aV = bP
	bN = int32(uint32(bN) >> 1)
	aF = bQ
	goto a9
bc:
	if bQ != 2082 {
		goto bd
	}
	cm = 0
	cn = cm
	bR = cm
	co = cm
be:
	ki = m.G1
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ki+506160+bR))))
	dr = kj & 511
	ds = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a6+cn, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bS
	if bS == ds {
		bT = bS
		goto p
	}
	if uint32(co) < 27 {
		bT = bS
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bT = kk
p:
	if bT != 0 {
		goto bf
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	k = 0
	l = 1
	goto b
ba:
	do = aF + 2
	kf = m.G1
	dp = kf + 506848 + aF
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	ci = dq & 255
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bg
	}
	cj = do
	bO = a7
	ck = ci
r:
	cl = bO + 3
	if cl == 0 {
		goto bh
	}
	base.MemoryCopy(m, a6+aV, a6+(aV-(ck+bO))+-3, cl)
bh:
	bP = cl + aV
	bQ = cj
	goto bb
bg:
	if !(base.I32_extend8_s(a7) < 0) {
		cj = do
		bO = a7 & 31
		ck = a7<<2&384 + ci
		goto r
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+506848+aF+2))))
	cj = aF + 3
	bO = kh
	ck = a7<<7&16256 + ci
	goto r
bd:
	rf = m.G1
	rg = m.G6
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	m.Env.PyErr_SetString(m, rh, rf+90949)
	a = m.M
	cX = 0
	cY = 1
	jS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jS {
		k = cX
		l = cY
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jT
	if jT != 0 {
		k = cX
		l = cY
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = cX
	l = cY
	goto b
bi:
	cp = dv
	bU = -84
bj:
	dx = m.G1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+506752+bU+84))))
	dz = m.Env.PyBytes_FromStringAndSize(m, a6+cp, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx+993876+bU+916))) = dz
	if dz != 0 {
		goto bk
	}
	cq = 0
	cr = 1
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		k = cq
		l = cr
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		k = cq
		l = cr
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = cq
	l = cr
	goto b
bf:
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl+993876+bR+248))) = bT
	dv = cn + dr
	dw = co + 1
	if dw != 146 {
		cn = dv
		bR = bR + 4
		co = dw
		goto be
	}
	goto bi
bl:
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cs = 248
bm:
	dF = 1
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km+993876+cs)))
	ko = m.Env.PyObject_Hash(m, kn)
	a = m.M
	if ko == -1 {
		goto bn
	}
	dG = cs + 4
	if dG != 916 {
		cs = dG
		goto bm
	}
	bV = 0
	kp = m.G1
	dH = m.Env.PyLong_FromLong(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[519]))) = dH
	if dH == bV {
		k = bV
		l = dF
		goto b
	}
	dI = 1
	kq = m.G1
	dJ = m.Env.PyLong_FromLong(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[520]))) = dJ
	if dJ == 0 {
		k = bV
		l = dI
		goto b
	}
	kr = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = kr
	dK = 1
	a8 = m.Env.PyTuple_Pack(m, dK, n)
	a = m.M
	if a8 == 0 {
		goto bo
	}
	dL = m.G1
	dM = Fn10687(m, 0, dL+849312, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[521]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dN {
		ct = dM
		goto bp
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dO
	if dO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[521])))
	ct = kt
bp:
	if ct != 0 {
		dP = ct
		goto t
	}
bo:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto br
	}
	k = 1
	l = dK
	goto b
bk:
	dC = bU + 4
	if dC != 0 {
		cp = cp + dy
		bU = dC
		goto bj
	}
	goto bl
d:
	jR = 1
	k = jR
	l = jR
	goto b
i:
	if aU == 0 {
		k = aG
		l = aT
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jP {
		k = aG
		l = aT
		goto b
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jQ
	if jQ != 0 {
		k = aG
		l = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	k = aG
	l = aT
	goto b
u:
	jN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jN {
		aT = b7
		aU = b8
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jO
	if jO != 0 {
		aT = b7
		aU = b8
		goto i
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aT = b7
	aU = b8
	goto i
j:
	if bL == 0 {
		aT = bJ
		aU = bK
		goto i
	}
	b7 = bJ
	b8 = bK
	b9 = bL
	goto u
v:
	jL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jL {
		bJ = b3
		bK = b4
		bL = b6
		goto j
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jM
	if jM != 0 {
		bJ = b3
		bK = b4
		bL = b6
		goto j
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bJ = b3
	bK = b4
	bL = b6
	goto j
k:
	if bH == 0 {
		bJ = bF
		bK = bG
		bL = bI
		goto j
	}
	b3 = bF
	b4 = bG
	b5 = bH
	b6 = bI
	goto v
f:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jJ {
		bF = N
		bG = O
		bH = Q
		bI = R
		goto k
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jK
	if jK != 0 {
		bF = N
		bG = O
		bH = Q
		bI = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	bF = N
	bG = O
	bH = Q
	bI = R
	goto k
l:
	if bC == 0 {
		bF = bA
		bG = bB
		bH = bD
		bI = bE
		goto k
	}
	N = bA
	O = bB
	P = bC
	Q = bD
	R = bE
	goto f
a:
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jH {
		bA = c
		bB = e
		bC = f
		bD = g
		bE = h
		goto l
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jI
	if jI != 0 {
		bA = c
		bB = e
		bC = f
		bD = g
		bE = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bA = c
	bB = e
	bC = f
	bD = g
	bE = h
	goto l
c:
	jF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jF {
		goto w
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jG
	if jG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	cW = 0
	if t == cW {
		bA = s
		bB = cW
		bC = u
		bD = v
		bE = w
		goto l
	}
	c = s
	d = t
	e = cW
	f = u
	g = v
	h = w
	goto a
h:
	jE = 0
	s = aB
	q = aC
	t = aD
	u = aE
	v = jE
	w = jE
	goto c
m:
	jD = 0
	aB = cU
	aC = cV
	aD = jD
	aE = jD
	goto h
x:
	jC = 0
	s = jy
	q = jz
	t = jC
	u = jA
	v = jC
	w = jB
	goto c
e:
	jx = 0
	c = S
	d = T
	e = jx
	f = U
	g = V
	h = jx
	goto a
bn:
	k = 0
	l = dF
	goto b
t:
	dQ = m.G1
	dR = 0
	dS = Fn10687(m, dP, dQ+849400, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[522]))) = dS
	if dS == dR {
		goto bs
	}
	dT = m.G1
	dU = 0
	dV = Fn10687(m, dU, dT+849420, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[523]))) = dV
	if dV != 0 {
		goto bt
	}
bs:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx != 0 {
		goto d
	}
bt:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky != 0 {
		goto d
	}
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz != 0 {
		goto d
	}
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[524])))
	if kB == 0 {
		goto bu
	}
	cu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[512])))
	kD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[525])))
	kE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[526])))
	kF = m.Env.PyObject_SetAttr(m, kC, kD, kE)
	a = m.M
	if kF < 0 {
		goto d
	}
bu:
	cv = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cv == 0 {
		goto d
	}
	kG = m.G1
	kH = m.Env.PyDict_GetItemString(m, cv, kG+26986)
	a = m.M
	if kH != 0 {
		goto bv
	}
	dW = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[512])))
	kJ = m.Env.PyDict_SetItemString(m, cv, dW+26986, kI)
	a = m.M
	if kJ < 0 {
		goto d
	}
bv:
	kK = Fn10688(m)
	a = m.M
	if kK < 0 {
		goto d
	}
	kL = Fn10689(m)
	a = m.M
	if kL < 0 {
		goto d
	}
	kM = Fn10690(m)
	a = m.M
	if kM < 0 {
		goto d
	}
	kN = Fn10691(m)
	a = m.M
	if kN < 0 {
		goto d
	}
	kO = Fn10692(m)
	a = m.M
	if kO < 0 {
		goto d
	}
	kP = Fn10693(m)
	a = m.M
	if kP < 0 {
		goto d
	}
	kQ = Fn10694(m)
	a = m.M
	if kQ < 0 {
		goto d
	}
	kR = Fn10695(m)
	a = m.M
	if kR < 0 {
		goto d
	}
	aG = 1
	cw = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[513])))
	kT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[527])))
	kU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[528])))
	kV = m.Env.PyDict_SetItem(m, kS, kT, kU)
	a = m.M
	if 0 <= kV {
		goto bw
	}
	k = aG
	l = 1
	goto b
br:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[521])))
	dP = kw
	goto t
bw:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[529])))
	bW = 0
	aW = Fn10696(m, kX, bW, bW, bW, bW)
	a = m.M
	if aW == 0 {
		k = aG
		l = 10
		goto b
	}
	dX = 0
	dY = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[513])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[529])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, aW)
	a = m.M
	if !(dX <= k0) {
		aB = 10
		aC = aW
		aD = dX
		aE = 0
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	a9 = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[530])))
	aX = Fn10696(m, k2, a9, a9, a9, a9)
	a = m.M
	if aX == 0 {
		k = aG
		l = 11
		goto b
	}
	d1 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[513])))
	k4 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[530])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, aX)
	a = m.M
	if !(0 <= k5) {
		aB = 11
		aC = aX
		aD = a9
		aE = 0
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	d4 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k6
	cx = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[532])))
	aH = Fn10696(m, k7, n+48, 1, cx, cx)
	a = m.M
	if aH == 0 {
		k = 1
		l = 12
		goto b
	}
	d5 = 12
	k8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[531])))
	aY = Fn10697(m, aH, d6)
	a = m.M
	if aY == 0 {
		aB = d5
		aC = aH
		aD = 0
		aE = cx
		goto h
	}
	d7 = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[513])))
	lb = m.Env.PyDict_SetItem(m, la, d6, aY)
	a = m.M
	if lb < d7 {
		aB = d5
		aC = aH
		aD = aY
		aE = d7
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	cy = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[534])))
	ec = 1
	le = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[535])))
	aI = Fn10696(m, ld, n+48, ec, le, ec)
	a = m.M
	if aI == 0 {
		k = 1
		l = 14
		goto b
	}
	ed = 14
	lf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[533])))
	aZ = Fn10697(m, aI, ee)
	a = m.M
	if aZ == 0 {
		cU = ed
		cV = aI
		goto m
	}
	ef = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[513])))
	li = m.Env.PyDict_SetItem(m, lh, ee, aZ)
	a = m.M
	if li < ef {
		aB = ed
		aC = aI
		aD = aZ
		aE = ef
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eg {
		goto C
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eh
	if eh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto D
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	cz = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[534])))
	ek = 1
	ll = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[535])))
	aJ = Fn10696(m, lk, n+48, ek, ll, ek)
	a = m.M
	if aJ == 0 {
		k = 1
		l = 15
		goto b
	}
	el = 15
	lm = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[536])))
	a0 = Fn10697(m, aJ, em)
	a = m.M
	if a0 == 0 {
		cU = el
		cV = aJ
		goto m
	}
	cA = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[513])))
	lp = m.Env.PyDict_SetItem(m, lo, em, a0)
	a = m.M
	if lp < cA {
		cE = el
		cF = aJ
		cG = a0
		cH = cA
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ep {
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	if eq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lr
	z = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if z != 0 {
		goto bx
	}
	k = 1
	l = 18
	goto b
by:
	lK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	eS = 0
	eT = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[513])))
	lM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[537])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, aL)
	a = m.M
	if lN < eS {
		s = eQ
		q = aa
		t = X
		u = aL
		v = K
		w = eS
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eU {
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eV
	if eV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	eW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eW {
		goto H
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eX
	if eX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	eY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eY {
		goto I
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eZ
	if eZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e0 {
		goto J
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e1
	if e1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	lO = m.G11
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lP
	B = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if B != 0 {
		goto bz
	}
	k = 1
	l = 28
	goto b
n:
	eR = 0
	s = cE
	q = cF
	t = cG
	u = eR
	v = cH
	w = eR
	goto c
bx:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = er + 1
bA:
	bX = 18
	J = Fn10698(m, z)
	a = m.M
	if J == 0 {
		cE = bX
		cF = z
		cG = z
		cH = cA
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < es {
		goto K
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = et
	if et != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	cB = 0
	W = Fn10699(m, J)
	a = m.M
	if W == cB {
		jy = bX
		jz = z
		jA = J
		jB = cB
		goto x
	}
	cC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[538])))
	ls = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[539])))
	lt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[540])))
	Z = Fn10700(m, W, J, eu, eu, ls, lt)
	a = m.M
	if Z == 0 {
		s = bX
		q = z
		t = W
		u = J
		v = 0
		w = cB
		goto c
	}
	if J == z {
		goto bB
	}
	ev = 0
	lu = m.G1
	lv = m.Env.PyDict_SetItemString(m, Z, lu+106098, z)
	a = m.M
	if lv < ev {
		s = bX
		q = z
		t = W
		u = J
		v = Z
		w = ev
		goto c
	}
bB:
	ew = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[538])))
	aK = Fn10701(m, W, lx, J, Z)
	a = m.M
	if aK == 0 {
		S = 18
		T = W
		U = J
		V = Z
		goto e
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ey = 0
	ez = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[513])))
	lA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[538])))
	lB = m.Env.PyDict_SetItem(m, lz, lA, aK)
	a = m.M
	if !(ey <= lB) {
		s = 18
		q = aK
		t = W
		u = J
		v = Z
		w = ey
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eC {
		goto N
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eD
	if eD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	lC = m.G11
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lD
	A = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if A == 0 {
		k = 1
		l = 23
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eI {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eI + 1
bC:
	K = Fn10698(m, A)
	a = m.M
	if K == 0 {
		S = 23
		T = A
		U = A
		V = 0
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	X = Fn10699(m, K)
	a = m.M
	if X == 0 {
		eL = 0
		N = 23
		O = eL
		P = A
		Q = K
		R = eL
		goto f
	}
	cD = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[537])))
	lE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[539])))
	lF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[541])))
	aa = Fn10700(m, X, K, eM, eM, lE, lF)
	a = m.M
	if aa == 0 {
		S = 23
		T = X
		U = A
		V = K
		goto e
	}
	if K == A {
		goto bD
	}
	eN = 0
	lG = m.G1
	lH = m.Env.PyDict_SetItemString(m, aa, lG+106098, A)
	a = m.M
	if !(eN <= lH) {
		s = 23
		q = aa
		t = X
		u = A
		v = K
		w = eN
		goto c
	}
bD:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto R
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	eQ = 23
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[537])))
	aL = Fn10701(m, X, lJ, K, aa)
	a = m.M
	if aL != 0 {
		goto by
	}
	cE = eQ
	cF = aa
	cG = X
	cH = K
	goto n
bz:
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = e2 + 1
bE:
	L = Fn10698(m, B)
	a = m.M
	if L == 0 {
		S = 28
		T = B
		U = 0
		V = B
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	ba = 28
	e5 = 0
	Y = Fn10699(m, L)
	a = m.M
	if Y == 0 {
		e6 = 0
		s = ba
		q = L
		t = e6
		u = e6
		v = B
		w = e5
		goto c
	}
	cI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[542])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[539])))
	lR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[543])))
	ab = Fn10700(m, Y, L, e7, e7, lQ, lR)
	a = m.M
	if ab == 0 {
		s = ba
		q = L
		t = Y
		u = 0
		v = B
		w = e5
		goto c
	}
	if L == B {
		goto bF
	}
	e8 = 0
	lS = m.G1
	lT = m.Env.PyDict_SetItemString(m, ab, lS+106098, B)
	a = m.M
	if lT < e8 {
		s = ba
		q = L
		t = Y
		u = ab
		v = B
		w = e8
		goto c
	}
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e9 {
		goto T
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fa
	if fa != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[542])))
	aM = Fn10701(m, Y, lV, L, ab)
	a = m.M
	if aM == 0 {
		aB = ba
		aC = L
		aD = Y
		aE = ab
		goto h
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	fb = 0
	fc = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[513])))
	lY = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[542])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aM)
	a = m.M
	if lZ < fb {
		s = ba
		q = L
		t = Y
		u = ab
		v = aM
		w = fb
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[536])))
	ae = Fn10702(m, l2)
	a = m.M
	if ae == 0 {
		k = 1
		l = 33
		goto b
	}
	l3 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[544])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if fm == 0 {
		goto bG
	}
	l5 = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ae, fl)
	a = m.M
	aN = l5
bH:
	if aN != 0 {
		goto bI
	}
	cU = 33
	cV = ae
	goto m
bG:
	l6 = m.Env.PyObject_GetAttr(m, ae, fl)
	a = m.M
	aN = l6
	goto bH
bI:
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fn {
		goto Y
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fo
	if fo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aN
	C = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if C == 0 {
		fp = 0
		S = 33
		T = aN
		U = fp
		V = fp
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Z:
	fs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fs {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fs + 1
bJ:
	bY = 33
	i = Fn10698(m, C)
	a = m.M
	if i == 0 {
		aB = bY
		aC = C
		aD = C
		aE = 0
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ft {
		goto aa
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fu
	if fu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	cJ = 0
	j = Fn10699(m, i)
	a = m.M
	if j == cJ {
		jy = bY
		jz = C
		jA = i
		jB = cJ
		goto x
	}
	cK = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[545])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[539])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[546])))
	b = Fn10700(m, j, i, fv, fv, l7, l8)
	a = m.M
	if b == 0 {
		s = bY
		q = C
		t = j
		u = i
		v = 0
		w = cJ
		goto c
	}
	if i == C {
		goto bK
	}
	fw = 0
	l9 = m.G1
	ma = m.Env.PyDict_SetItemString(m, b, l9+106098, C)
	a = m.M
	if ma < fw {
		s = bY
		q = C
		t = j
		u = i
		v = b
		w = fw
		goto c
	}
bK:
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	fz = 0
	bb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[547])))
	mc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[539])))
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[513])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[548])))
	ac = Fn10703(m, bb+848912, fz, mb, mc, md, me)
	a = m.M
	if ac == 0 {
		c = 45
		d = j
		e = 0
		f = i
		g = b
		h = fz
		goto a
	}
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	mg = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cL
	fA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fA + 1
bL:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mi = m.G9
	mj = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[550])))
	if mh != mi {
		goto bM
	}
	mk = m.Env.PyDict_SetItem(m, b, fB, ac)
	a = m.M
	fC = mk
bN:
	fD = 0
	if fD <= fC {
		goto bO
	}
	s = 45
	q = ac
	t = j
	u = i
	v = b
	w = fD
	goto c
bM:
	ml = m.Env.PyObject_SetItem(m, b, fB, ac)
	a = m.M
	fC = ml
	goto bN
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fE {
		goto ac
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fF
	if fF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	fG = 0
	bc = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[551])))
	mn = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[539])))
	mo = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[513])))
	mp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[552])))
	af = Fn10703(m, bc+848928, fG, mm, mn, mo, mp)
	a = m.M
	if af == 0 {
		c = 60
		d = j
		e = 0
		f = i
		g = b
		h = fG
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ms = m.G9
	mt = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[553])))
	if mr != ms {
		goto bP
	}
	mu = m.Env.PyDict_SetItem(m, b, fH, af)
	a = m.M
	fI = mu
bQ:
	fJ = 0
	if fJ <= fI {
		goto bR
	}
	s = 60
	q = af
	t = j
	u = i
	v = b
	w = fJ
	goto c
bP:
	mv = m.Env.PyObject_SetItem(m, b, fH, af)
	a = m.M
	fI = mv
	goto bQ
bR:
	fK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fK {
		goto ad
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fL
	if fL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	fM = 0
	bd = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[554])))
	mx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[539])))
	my = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[513])))
	mz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[555])))
	ag = Fn10703(m, bd+848944, fM, mw, mx, my, mz)
	a = m.M
	if ag == 0 {
		c = 63
		d = j
		e = 0
		f = i
		g = b
		h = fM
		goto a
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = m.G9
	mD = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[556])))
	if mB != mC {
		goto bS
	}
	mE = m.Env.PyDict_SetItem(m, b, fN, ag)
	a = m.M
	fO = mE
bT:
	fP = 0
	if fP <= fO {
		goto bU
	}
	s = 63
	q = ag
	t = j
	u = i
	v = b
	w = fP
	goto c
bS:
	mF = m.Env.PyObject_SetItem(m, b, fN, ag)
	a = m.M
	fO = mF
	goto bT
bU:
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fQ {
		goto ae
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fR
	if fR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	fS = 0
	be = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[557])))
	mH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[539])))
	mI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[513])))
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[558])))
	ah = Fn10703(m, be+848960, fS, mG, mH, mI, mJ)
	a = m.M
	if ah == 0 {
		c = 66
		d = j
		e = 0
		f = i
		g = b
		h = fS
		goto a
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mM = m.G9
	mN = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[559])))
	if mL != mM {
		goto bV
	}
	mO = m.Env.PyDict_SetItem(m, b, fT, ah)
	a = m.M
	fU = mO
bW:
	fV = 0
	if fV <= fU {
		goto bX
	}
	s = 66
	q = ah
	t = j
	u = i
	v = b
	w = fV
	goto c
bV:
	mP = m.Env.PyObject_SetItem(m, b, fT, ah)
	a = m.M
	fU = mP
	goto bW
bX:
	fW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	fY = 0
	bf = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[560])))
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[539])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[513])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[561])))
	ai = Fn10703(m, bf+848976, fY, mQ, mR, mS, mT)
	a = m.M
	if ai == 0 {
		c = 71
		d = j
		e = 0
		f = i
		g = b
		h = fY
		goto a
	}
	mU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G9
	mX = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[562])))
	if mV != mW {
		goto bY
	}
	mY = m.Env.PyDict_SetItem(m, b, fZ, ai)
	a = m.M
	f0 = mY
bZ:
	f1 = 0
	if f1 <= f0 {
		goto b0
	}
	s = 71
	q = ai
	t = j
	u = i
	v = b
	w = f1
	goto c
bY:
	mZ = m.Env.PyObject_SetItem(m, b, fZ, ai)
	a = m.M
	f0 = mZ
	goto bZ
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	f4 = 0
	bg = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[563])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[539])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[513])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[564])))
	aj = Fn10703(m, bg+848992, f4, m0, m1, m2, m3)
	a = m.M
	if aj == 0 {
		c = 79
		d = j
		e = 0
		f = i
		g = b
		h = f4
		goto a
	}
	m4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m6 = m.G9
	m7 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[565])))
	if m5 != m6 {
		goto b1
	}
	m8 = m.Env.PyDict_SetItem(m, b, f5, aj)
	a = m.M
	f6 = m8
b2:
	f7 = 0
	if f7 <= f6 {
		goto b3
	}
	s = 79
	q = aj
	t = j
	u = i
	v = b
	w = f7
	goto c
b1:
	m9 = m.Env.PyObject_SetItem(m, b, f5, aj)
	a = m.M
	f6 = m9
	goto b2
b3:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto ah
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	ga = 0
	bh = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[566])))
	nb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[539])))
	nc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[513])))
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[567])))
	ak = Fn10703(m, bh+849008, ga, na, nb, nc, nd)
	a = m.M
	if ak == 0 {
		c = 82
		d = j
		e = 0
		f = i
		g = b
		h = ga
		goto a
	}
	ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ng = m.G9
	nh = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[568])))
	if nf != ng {
		goto b4
	}
	ni = m.Env.PyDict_SetItem(m, b, gb, ak)
	a = m.M
	gc = ni
b5:
	gd = 0
	if gd <= gc {
		goto b6
	}
	s = 82
	q = ak
	t = j
	u = i
	v = b
	w = gd
	goto c
b4:
	nj = m.Env.PyObject_SetItem(m, b, gb, ak)
	a = m.M
	gc = nj
	goto b5
b6:
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto ai
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[531])))
	a1 = Fn10702(m, nl)
	a = m.M
	if a1 == 0 {
		S = 85
		T = j
		U = i
		V = b
		goto e
	}
	aO = Fn10704(m, a1)
	a = m.M
	if aO == 0 {
		s = 85
		q = a1
		t = j
		u = i
		v = b
		w = 0
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nn = m.G9
	no = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[569])))
	if nm != nn {
		goto b7
	}
	np = m.Env.PyDict_SetItem(m, b, gi, aO)
	a = m.M
	gj = np
b8:
	gk = 0
	if gk <= gj {
		goto b9
	}
	c = 85
	d = j
	e = gk
	f = i
	g = b
	h = aO
	goto a
b7:
	nq = m.Env.PyObject_SetItem(m, b, gi, aO)
	a = m.M
	gj = nq
	goto b8
b9:
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		goto ak
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	gn = 87
	gp = 0
	bi = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[570])))
	ns = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[539])))
	nt = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[513])))
	nu = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[571])))
	al = Fn10703(m, bi+849024, gp, nr, ns, nt, nu)
	a = m.M
	if al == 0 {
		c = gn
		d = j
		e = 0
		f = i
		g = b
		h = gp
		goto a
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[572])))
	if nw != nx {
		goto ca
	}
	nz = m.Env.PyDict_SetItem(m, b, gq, al)
	a = m.M
	gr = nz
cb:
	gs = 0
	if gs <= gr {
		goto cc
	}
	c = gn
	d = j
	e = gs
	f = i
	g = b
	h = al
	goto a
ca:
	nA = m.Env.PyObject_SetItem(m, b, gq, al)
	a = m.M
	gr = nA
	goto cb
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto al
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	gv = 101
	gw = 0
	bj = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[573])))
	nC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[539])))
	nD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[513])))
	nE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[574])))
	am = Fn10703(m, bj+849040, gw, nB, nC, nD, nE)
	a = m.M
	if am == 0 {
		c = gv
		d = j
		e = 0
		f = i
		g = b
		h = gw
		goto a
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nH = m.G9
	nI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[575])))
	if nG != nH {
		goto cd
	}
	nJ = m.Env.PyDict_SetItem(m, b, gx, am)
	a = m.M
	gy = nJ
ce:
	gz = 0
	if gz <= gy {
		goto cf
	}
	c = gv
	d = j
	e = gz
	f = i
	g = b
	h = am
	goto a
cd:
	nK = m.Env.PyObject_SetItem(m, b, gx, am)
	a = m.M
	gy = nK
	goto ce
cf:
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto am
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	cM = 105
	gC = 0
	bk = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[576])))
	nM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[539])))
	nN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[513])))
	nO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[577])))
	a2 = Fn10703(m, bk+849056, gC, nL, nM, nN, nO)
	a = m.M
	if a2 == 0 {
		c = cM
		d = j
		e = 0
		f = i
		g = b
		h = gC
		goto a
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = a2
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = gD
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[578])))
	aP = Fn10705(m, nR, n+52, -2147483647)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gE {
		goto an
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gF
	if gF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	if aP == 0 {
		c = cM
		d = j
		e = 0
		f = i
		g = b
		h = gD
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nT = m.G9
	nU = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[579])))
	if nS != nT {
		goto cg
	}
	nV = m.Env.PyDict_SetItem(m, b, gG, aP)
	a = m.M
	gH = nV
ch:
	gI = 0
	if gI <= gH {
		goto ci
	}
	c = cM
	d = j
	e = gI
	f = i
	g = b
	h = aP
	goto a
cg:
	nW = m.Env.PyObject_SetItem(m, b, gG, aP)
	a = m.M
	gH = nW
	goto ch
ci:
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	gL = 110
	gM = 0
	bl = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[580])))
	nY = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[539])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[513])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[581])))
	an = Fn10703(m, bl+849072, gM, nX, nY, nZ, n0)
	a = m.M
	if an == 0 {
		c = gL
		d = j
		e = 0
		f = i
		g = b
		h = gM
		goto a
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n3 = m.G9
	n4 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[582])))
	if n2 != n3 {
		goto cj
	}
	n5 = m.Env.PyDict_SetItem(m, b, gN, an)
	a = m.M
	gO = n5
ck:
	gP = 0
	if gP <= gO {
		goto cl
	}
	c = gL
	d = j
	e = gP
	f = i
	g = b
	h = an
	goto a
cj:
	n6 = m.Env.PyObject_SetItem(m, b, gN, an)
	a = m.M
	gO = n6
	goto ck
cl:
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ap
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	gS = 114
	gT = 0
	bm = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[583])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[539])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[513])))
	oa = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[584])))
	ao = Fn10703(m, bm+849088, gT, n7, n8, n9, oa)
	a = m.M
	if ao == 0 {
		c = gS
		d = j
		e = 0
		f = i
		g = b
		h = gT
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[585])))
	if oc != od {
		goto cm
	}
	of = m.Env.PyDict_SetItem(m, b, gU, ao)
	a = m.M
	gV = of
cn:
	gW = 0
	if gW <= gV {
		goto co
	}
	c = gS
	d = j
	e = gW
	f = i
	g = b
	h = ao
	goto a
cm:
	og = m.Env.PyObject_SetItem(m, b, gU, ao)
	a = m.M
	gV = og
	goto cn
co:
	gX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gX {
		goto aq
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY
	if gY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	gZ = 125
	bn = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[586])))
	oi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[539])))
	oj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[513])))
	ok = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[587])))
	ap = Fn10703(m, bn+849104, 8, oh, oi, oj, ok)
	a = m.M
	if ap == 0 {
		S = gZ
		T = j
		U = i
		V = b
		goto e
	}
	ol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(b)+4))
	on = m.G9
	oo = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[588])))
	if om != on {
		goto cp
	}
	op = m.Env.PyDict_SetItem(m, b, g0, ap)
	a = m.M
	g1 = op
cq:
	g2 = 0
	if g1 < g2 {
		c = gZ
		d = j
		e = g2
		f = i
		g = b
		h = ap
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g3 {
		goto ar
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g4
	if g4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	g5 = 156
	g6 = 0
	bo = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[589])))
	os = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[539])))
	ot = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[513])))
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[590])))
	aq = Fn10703(m, bo+849120, g6, or, os, ot, ou)
	a = m.M
	if aq != 0 {
		goto cr
	}
	c = g5
	d = j
	e = 0
	f = i
	g = b
	h = g6
	goto a
cp:
	oq = m.Env.PyObject_SetItem(m, b, g0, ap)
	a = m.M
	g1 = oq
	goto cq
cr:
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ox = m.G9
	oy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[591])))
	if ow != ox {
		goto cs
	}
	oz = m.Env.PyDict_SetItem(m, b, g7, aq)
	a = m.M
	g8 = oz
ct:
	g9 = 0
	if g9 <= g8 {
		goto cu
	}
	c = g5
	d = j
	e = g9
	f = i
	g = b
	h = aq
	goto a
cs:
	oA = m.Env.PyObject_SetItem(m, b, g7, aq)
	a = m.M
	g8 = oA
	goto ct
cu:
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto as
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	hc = 172
	bp = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[592])))
	oC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[539])))
	oD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[513])))
	oE = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[593])))
	ar = Fn10703(m, bp+849136, 8, oB, oC, oD, oE)
	a = m.M
	if ar == 0 {
		S = hc
		T = j
		U = i
		V = b
		goto e
	}
	oF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oH = m.G9
	oI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[594])))
	if oG != oH {
		goto cv
	}
	oJ = m.Env.PyDict_SetItem(m, b, hd, ar)
	a = m.M
	he = oJ
cw:
	hf = 0
	if he < hf {
		c = hc
		d = j
		e = hf
		f = i
		g = b
		h = ar
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto at
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	hi = 203
	hj = 0
	bq = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[595])))
	oM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[539])))
	oN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[513])))
	oO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[596])))
	as = Fn10703(m, bq+849152, hj, oL, oM, oN, oO)
	a = m.M
	if as != 0 {
		goto cx
	}
	c = hi
	d = j
	e = 0
	f = i
	g = b
	h = hj
	goto a
cv:
	oK = m.Env.PyObject_SetItem(m, b, hd, ar)
	a = m.M
	he = oK
	goto cw
cx:
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oR = m.G9
	oS = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[597])))
	if oQ != oR {
		goto cy
	}
	oT = m.Env.PyDict_SetItem(m, b, hk, as)
	a = m.M
	hl = oT
cz:
	hm = 0
	if hm <= hl {
		goto cA
	}
	c = hi
	d = j
	e = hm
	f = i
	g = b
	h = as
	goto a
cy:
	oU = m.Env.PyObject_SetItem(m, b, hk, as)
	a = m.M
	hl = oU
	goto cz
cA:
	hn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hn {
		goto au
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ho
	if ho != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	hp = 220
	hq = 0
	br = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[598])))
	oW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[539])))
	oX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[513])))
	oY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[599])))
	at = Fn10703(m, br+849168, hq, oV, oW, oX, oY)
	a = m.M
	if at == 0 {
		c = hp
		d = j
		e = 0
		f = i
		g = b
		h = hq
		goto a
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o1 = m.G9
	o2 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[600])))
	if o0 != o1 {
		goto cB
	}
	o3 = m.Env.PyDict_SetItem(m, b, hr, at)
	a = m.M
	hs = o3
cC:
	ht = 0
	if ht <= hs {
		goto cD
	}
	c = hp
	d = j
	e = ht
	f = i
	g = b
	h = at
	goto a
cB:
	o4 = m.Env.PyObject_SetItem(m, b, hr, at)
	a = m.M
	hs = o4
	goto cC
cD:
	hu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hu {
		goto av
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hv
	if hv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	hw = 240
	bs = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[601])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[539])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[513])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[602])))
	au = Fn10703(m, bs+849184, 8, o5, o6, o7, o8)
	a = m.M
	if au == 0 {
		S = hw
		T = j
		U = i
		V = b
		goto e
	}
	o9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pb = m.G9
	pc = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[603])))
	if pa != pb {
		goto cE
	}
	pd = m.Env.PyDict_SetItem(m, b, hx, au)
	a = m.M
	hy = pd
cF:
	hz = 0
	if hy < hz {
		c = hw
		d = j
		e = hz
		f = i
		g = b
		h = au
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hA {
		goto aw
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hB
	if hB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	hC = 252
	hD = 0
	bt = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[604])))
	pg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[539])))
	ph = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[513])))
	pi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[605])))
	ad = Fn10703(m, bt+849200, hD, pf, pg, ph, pi)
	a = m.M
	if ad != 0 {
		goto cG
	}
	c = hC
	d = j
	e = 0
	f = i
	g = b
	h = hD
	goto a
cE:
	pe = m.Env.PyObject_SetItem(m, b, hx, au)
	a = m.M
	hy = pe
	goto cF
cG:
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	pk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cN
	hE = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hE {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hE + 1
cH:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = m.G9
	pn = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[607])))
	if pl != pm {
		goto cI
	}
	po = m.Env.PyDict_SetItem(m, b, hF, ad)
	a = m.M
	hG = po
cJ:
	hH = 0
	if hH <= hG {
		goto cK
	}
	c = hC
	d = j
	e = hH
	f = i
	g = b
	h = ad
	goto a
cI:
	pp = m.Env.PyObject_SetItem(m, b, hF, ad)
	a = m.M
	hG = pp
	goto cJ
cK:
	hI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hI {
		goto ax
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hJ
	if hJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ax:
	hK = 33
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[545])))
	aQ = Fn10701(m, j, pr, i, b)
	a = m.M
	if aQ == 0 {
		S = hK
		T = j
		U = i
		V = b
		goto e
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	hL = 0
	hM = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[513])))
	pu = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[545])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, aQ)
	a = m.M
	if pv < hL {
		c = hK
		d = j
		e = hL
		f = i
		g = b
		h = aQ
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hN {
		goto ay
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hO
	if hO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ay:
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hP {
		goto az
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hQ
	if hQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hR {
		goto aA
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hS
	if hS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto aB
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[545])))
	a3 = Fn10702(m, px)
	a = m.M
	if a3 == 0 {
		k = 1
		l = 283
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a3
	D = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if D == 0 {
		cO = 0
		N = 283
		O = cO
		P = a3
		Q = cO
		R = cO
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		goto aC
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aC:
	hX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hX {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hX + 1
cL:
	bZ = 283
	p = Fn10698(m, D)
	a = m.M
	if p == 0 {
		S = bZ
		T = D
		U = D
		V = 0
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto aD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	h0 = 0
	x = Fn10699(m, p)
	a = m.M
	if x == 0 {
		h1 = 0
		c = bZ
		d = D
		e = h0
		f = h1
		g = p
		h = h1
		goto a
	}
	cP = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[608])))
	py = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[539])))
	pz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[609])))
	o = Fn10700(m, x, p, h2, h2, py, pz)
	a = m.M
	if o == 0 {
		c = bZ
		d = D
		e = h0
		f = x
		g = p
		h = 0
		goto a
	}
	if p == D {
		goto cM
	}
	h3 = 0
	pA = m.G1
	pB = m.Env.PyDict_SetItemString(m, o, pA+106098, D)
	a = m.M
	if pB < h3 {
		c = bZ
		d = D
		e = h3
		f = x
		g = p
		h = o
		goto a
	}
cM:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h4 {
		goto aE
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h5
	if h5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	h6 = 0
	bu = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[610])))
	pD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[539])))
	pE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[513])))
	pF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[611])))
	av = Fn10703(m, bu+849216, h6, pC, pD, pE, pF)
	a = m.M
	if av == 0 {
		N = 289
		O = h6
		P = x
		Q = p
		R = o
		goto f
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pI = m.G9
	pJ = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[553])))
	if pH != pI {
		goto cN
	}
	pK = m.Env.PyDict_SetItem(m, o, h7, av)
	a = m.M
	h8 = pK
cO:
	h9 = 0
	if h9 <= h8 {
		goto cP
	}
	c = 289
	d = av
	e = h9
	f = x
	g = p
	h = o
	goto a
cN:
	pL = m.Env.PyObject_SetItem(m, o, h7, av)
	a = m.M
	h8 = pL
	goto cO
cP:
	ia = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ia {
		goto aF
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ib
	if ib != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aF:
	ic = 0
	bv = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[612])))
	pN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[539])))
	pO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[513])))
	pP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[613])))
	H = Fn10703(m, bv+849232, ic, pM, pN, pO, pP)
	a = m.M
	if H == 0 {
		N = 292
		O = ic
		P = x
		Q = p
		R = o
		goto f
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	b0 = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[614])))
	id = m.Env.PyObject_CallObject(m, pS, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = id
	b1 = 292
	if id == b0 {
		c = b1
		d = H
		e = b0
		f = x
		g = p
		h = o
		goto a
	}
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[530])))
	aw = Fn10702(m, pU)
	a = m.M
	if aw == 0 {
		c = b1
		d = H
		e = b0
		f = x
		g = p
		h = o
		goto a
	}
	pV = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[615])))
	pW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if ig == 0 {
		goto cQ
	}
	pX = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, aw, ie)
	a = m.M
	cQ = pX
cR:
	if cQ != 0 {
		goto cS
	}
	c = b1
	d = H
	e = aw
	f = x
	g = p
	h = o
	goto a
cQ:
	pY = m.Env.PyObject_GetAttr(m, aw, ie)
	a = m.M
	cQ = pY
	goto cR
cS:
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ih {
		goto aG
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ii
	if ii != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aG:
	pZ = *(*int32)(unsafe.Add(a, uint32(H)+56))
	*(*int32)(unsafe.Add(a, uint32(pZ)+8)) = cQ
	p0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = p0 + 6640
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p2 = m.G9
	p3 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[559])))
	if p1 != p2 {
		goto cT
	}
	p4 = m.Env.PyDict_SetItem(m, o, ij, H)
	a = m.M
	ik = p4
cU:
	il = 0
	if ik < il {
		c = b1
		d = H
		e = il
		f = x
		g = p
		h = o
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	io = 0
	bw = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[616])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[539])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[513])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[617])))
	I = Fn10703(m, bw+849248, io, p6, p7, p8, p9)
	a = m.M
	if I != 0 {
		goto cV
	}
	N = 295
	O = io
	P = x
	Q = p
	R = o
	goto f
cT:
	p5 = m.Env.PyObject_SetItem(m, o, ij, H)
	a = m.M
	ik = p5
	goto cU
cV:
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	b2 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[614])))
	ip = m.Env.PyObject_CallObject(m, qc, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = ip
	iq = 295
	if ip == b2 {
		c = iq
		d = I
		e = b2
		f = x
		g = p
		h = o
		goto a
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[530])))
	ax = Fn10702(m, qe)
	a = m.M
	if ax == 0 {
		c = iq
		d = I
		e = b2
		f = x
		g = p
		h = o
		goto a
	}
	qf = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[618])))
	qg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	is = *(*int32)(unsafe.Add(a, uint32(qg)+72))
	if is == 0 {
		goto cW
	}
	qh = m.T0[is].(func(*base.Module, int32, int32) int32)(m, ax, ir)
	a = m.M
	cR = qh
cX:
	if cR != 0 {
		goto cY
	}
	s = 295
	q = ax
	t = I
	u = x
	v = p
	w = o
	goto c
cW:
	qi = m.Env.PyObject_GetAttr(m, ax, ir)
	a = m.M
	cR = qi
	goto cX
cY:
	it = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	qj = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(qj)+8)) = cR
	qk = m.G2
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = qk + 6641
	ql = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qm = m.G9
	qn = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[556])))
	if ql != qm {
		goto cZ
	}
	qo = m.Env.PyDict_SetItem(m, o, iv, I)
	a = m.M
	iw = qo
c0:
	ix = 0
	if ix <= iw {
		goto c1
	}
	c = 295
	d = I
	e = ix
	f = x
	g = p
	h = o
	goto a
cZ:
	qp = m.Env.PyObject_SetItem(m, o, iv, I)
	a = m.M
	iw = qp
	goto c0
c1:
	iy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iy {
		goto aJ
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iz
	if iz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[608])))
	aR = Fn10701(m, x, qr, p, o)
	a = m.M
	if aR == 0 {
		N = 283
		O = 0
		P = x
		Q = p
		R = o
		goto f
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iA = 0
	iB = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[513])))
	qu = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[608])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, aR)
	a = m.M
	if !(iA <= qv) {
		c = 283
		d = aR
		e = iA
		f = x
		g = p
		h = o
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		goto aL
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aL:
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto aM
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	iI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iI {
		goto aN
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iJ
	if iJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[545])))
	a4 = Fn10702(m, qx)
	a = m.M
	if a4 == 0 {
		k = 1
		l = 299
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a4
	E = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if E == 0 {
		iK = 0
		b3 = 299
		b4 = iK
		b5 = a4
		b6 = iK
		goto v
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aO:
	iN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iN + 1
c2:
	cS = 299
	y = Fn10698(m, E)
	a = m.M
	if y == 0 {
		iO = 0
		N = cS
		O = iO
		P = E
		Q = E
		R = iO
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iP {
		goto aP
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iQ
	if iQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	iR = 0
	F = Fn10699(m, y)
	a = m.M
	if F == 0 {
		N = cS
		O = iR
		P = E
		Q = 0
		R = y
		goto f
	}
	cT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[619])))
	qy = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[539])))
	qz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[620])))
	r = Fn10700(m, F, y, iS, iS, qy, qz)
	a = m.M
	if r == 0 {
		N = cS
		O = iR
		P = E
		Q = F
		R = y
		goto f
	}
	if y == E {
		goto c3
	}
	iT = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, r, qA+106098, E)
	a = m.M
	if !(iT <= qB) {
		c = 299
		d = r
		e = iT
		f = E
		g = F
		h = y
		goto a
	}
c3:
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iU {
		goto aQ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iV
	if iV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	iW = 302
	iX = 0
	bx = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[621])))
	qD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[539])))
	qE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[513])))
	qF = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[622])))
	ay = Fn10703(m, bx+849264, iX, qC, qD, qE, qF)
	a = m.M
	if ay == 0 {
		c = iW
		d = r
		e = 0
		f = iX
		g = F
		h = y
		goto a
	}
	qG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qI = m.G9
	qJ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[553])))
	if qH != qI {
		goto c4
	}
	qK = m.Env.PyDict_SetItem(m, r, iY, ay)
	a = m.M
	iZ = qK
c5:
	i0 = 0
	if i0 <= iZ {
		goto c6
	}
	c = iW
	d = r
	e = i0
	f = ay
	g = F
	h = y
	goto a
c4:
	qL = m.Env.PyObject_SetItem(m, r, iY, ay)
	a = m.M
	iZ = qL
	goto c5
c6:
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i1 {
		goto aR
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i2
	if i2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aR:
	i3 = 305
	i4 = 0
	by = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[623])))
	qN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[539])))
	qO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[513])))
	qP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[624])))
	az = Fn10703(m, by+849280, i4, qM, qN, qO, qP)
	a = m.M
	if az == 0 {
		c = i3
		d = r
		e = 0
		f = i4
		g = F
		h = y
		goto a
	}
	qQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qS = m.G9
	qT = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[559])))
	if qR != qS {
		goto c7
	}
	qU = m.Env.PyDict_SetItem(m, r, i5, az)
	a = m.M
	i6 = qU
c8:
	i7 = 0
	if i7 <= i6 {
		goto c9
	}
	c = i3
	d = r
	e = i7
	f = az
	g = F
	h = y
	goto a
c7:
	qV = m.Env.PyObject_SetItem(m, r, i5, az)
	a = m.M
	i6 = qV
	goto c8
c9:
	i8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i8 {
		goto aS
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i9
	if i9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ja = 308
	jb = 0
	bz = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[625])))
	qX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[539])))
	qY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[513])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[626])))
	aA = Fn10703(m, bz+849296, jb, qW, qX, qY, qZ)
	a = m.M
	if aA == 0 {
		c = ja
		d = r
		e = 0
		f = jb
		g = F
		h = y
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q2 = m.G9
	q3 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[556])))
	if q1 != q2 {
		goto da
	}
	q4 = m.Env.PyDict_SetItem(m, r, jc, aA)
	a = m.M
	jd = q4
db:
	je = 0
	if je <= jd {
		goto dc
	}
	c = ja
	d = r
	e = je
	f = aA
	g = F
	h = y
	goto a
da:
	q5 = m.Env.PyObject_SetItem(m, r, jc, aA)
	a = m.M
	jd = q5
	goto db
dc:
	jf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aT:
	jh = 299
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[619])))
	aS = Fn10701(m, F, q7, y, r)
	a = m.M
	if aS == 0 {
		ji = 0
		c = jh
		d = r
		e = ji
		f = ji
		g = F
		h = y
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	jj = 0
	jk = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[513])))
	ra = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[619])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aS)
	a = m.M
	if rb < jj {
		c = jh
		d = r
		e = jj
		f = aS
		g = F
		h = y
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jl {
		goto aU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jm
	if jm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aU:
	jn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jn {
		goto aV
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jo
	if jo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	jp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jp {
		goto aW
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jq
	if jq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	jr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jr {
		goto aX
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = js
	if js != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aX:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		goto d
	}
	jt = 0
	ju = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[513])))
	rd = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[627])))
	re = m.Env.PyDict_SetItem(m, rc, rd, a5)
	a = m.M
	if !(jt <= re) {
		b7 = 1
		b8 = jt
		b9 = a5
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jv {
		goto g
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jw
	if jw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
a2:
	rm = m.Env.PyErr_Occurred(m)
	a = m.M
	if rm != 0 {
		goto g
	}
	rn = m.G1
	ro = m.G3
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	m.Env.PyErr_SetString(m, rp, rn+26981)
	a = m.M
	goto g
a4:
	jY = 0
	goto a5
}
func Fn10990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, kC, b, dP, dQ, dR, dS, kD, cN, kE, ba, dT, dU, kF, kG, kH int32
	var bb, cO, bT, am, kI, dV, kJ, dW, kK, kL, u, dX, dY, dZ, kM, kN int32
	var bU, bV, d0, d1, d2, d3, aH, bc, d4, d5, d6, bd, d7, d8, d9, ea int32
	var eb, ec, ed, ee, kO, be, kP, kQ, kR, kS, bf, bW, bg, ef, eg, cP int32
	var eh, cQ, kT, kU, bX, ei, ej, cR, ek, el, em, en, kV, cS, kW, bh int32
	var eo, ep, kX, kY, kZ, bi, cT, bY, an, k0, eq, k1, er, k2, k3, v int32
	var es, et, eu, ev, k4, k5, bZ, b0, ew, ex, ey, ez, aI, eA, eB, eC int32
	var w, eD, eE, cU, eF, eG, eH, k6, k7, k8, k9, eI, eJ, eK, eL, eM int32
	var eN, eO, la, cV, lb, bj, eP, eQ, lc, ld, le, bk, cW, b1, ao, lf int32
	var eR, lg, eS, lh, li, x, eT, eU, eV, eW, lj, lk, b2, b3, eX, eY int32
	var eZ, e0, aJ, e1, e2, e3, y, e4, e5, b4, cX, e6, e7, cY, ll, lm int32
	var ln, lo, e8, e9, fa, fb, fc, bl, lp, lq, lr, ls, cZ, c0, fd, fe int32
	var ff, fg, j, l, lt, lu, fh, lv, fi, lw, bm, lx, ly, lz, lA, bn int32
	var b5, bo, fj, fk, c1, lB, c2, lC, c3, lD, fl, lE, fm, lF, n, lG int32
	var fn, lH, fo, lI, lJ, q, fp, fq, lK, Q, fr, lL, lM, k, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, lN, c4, lO, bp, fB, fC, lP, lQ, lR int32
	var c5, c6, fD, ap, lS, fE, lT, fF, lU, lV, z, fG, fH, fI, fJ, lW int32
	var lX, b6, b7, fK, fL, fM, fN, aK, fO, fP, bq, fQ, J, fR, fS, fT int32
	var fU, fV, fW, fX, fY, lY, c7, lZ, br, fZ, f0, l3, l4, l5, f1, c8 int32
	var aq, l6, f2, l7, f3, l8, l9, K, f4, f5, f6, ma, mb, b8, c9, f7 int32
	var f8, f9, ga, gb, gc, bs, gd, ge, mc, b9, gf, gg, gh, gi, gj, bt int32
	var gk, gl, gm, gn, ca, aL, md, me, R, mf, gp, mg, gq, mh, mi, A int32
	var gr, gs, mj, mk, S, ml, gt, mm, gu, mn, mo, ar, gv, gw, mp, mq int32
	var cb, da, gx, gy, gz, gA, db, gB, gC, gD, aM, gE, gF, cc, dc, gG int32
	var gH, gI, mr, ms, T, mt, gJ, mu, gK, mv, mw, as, gL, gM, gN, gO int32
	var gP, gQ, dd, gR, mx, my, U, gS, mz, gT, mA, gU, mB, mC, B, gV int32
	var gW, mD, gX, mE, gY, mF, mG, cd, mH, mI, ce, de, gZ, g0, g1, g2 int32
	var g3, g4, aN, g5, mJ, at, g6, mK, mL, df, g7, g8, g9, ha, hb, hc int32
	var au, hd, cf, cg, ch, ci, cj, ck, aO, he, aP, mM, mN, V, mO, mP int32
	var hf, mQ, hg, mR, mS, s, hh, hi, mT, mU, W, mV, hj, mW, hk, mX int32
	var mY, av, hl, hm, mZ, m0, cl, dg, hn, ho, hp, hq, hr, dh, hs, ht int32
	var bu, hu, hv, hw, di, hx, hy, dj, hz, hA, cm, m1, m2, m3, hB, hC int32
	var hD, bv, bw, m4, bx, m5, m6, m7, m8, cn, hE, hF, hG, m9, hH, na int32
	var hI, hJ, nb, nc, nd, ne, nf, ng, nh, o, hK, hL, hM, ni, hN, nj int32
	var nk, hO, hP, aw, nl, hQ, nm, hR, nn, no, L, hS, np, nq, hT, dk int32
	var hU, hV, N, nr, ns, by, aQ, hW, aR, hX, bz, co, hY, nt, nu, X int32
	var nv, hZ, nw, h0, nx, ny, aS, h1, h2, nz, h3, h4, bA, dl, h5, nA int32
	var h6, nB, nC, ax, h7, h8, nD, nE, h9, ia, ib, dm, nF, nG, p, ic int32
	var id, nH, nI, bB, bC, ie, ig, dn, ih, ii, cp, bD, ay, cq, aT, ij int32
	var ik, il, do, nJ, nK, im, in, io, dp, nL, nM, nN, nO, cr, cs, nP int32
	var nQ, bE, bF, ip, iq, ir, nR, nS, nT, nU, is, nV, nW, Y, nX, it int32
	var nY, iu, nZ, n0, C, iv, iw, n1, n2, Z, n3, ix, n4, iy, n5, n6 int32
	var aU, iz, iA, n7, n8, ct, cu, iB, iC, iD, iE, iF, iG, iH, dq, aV int32
	var iI, iJ, dr, iK, iL, ds, iM, iN, bG, iO, cv, n9, oa, aa, ob, iP int32
	var oc, iQ, od, oe, D, iR, iS, of, og, ab, oh, iT, oi, iU, oj, ok int32
	var ac, iV, iW, iX, ol, om, ad, on, iY, oo, iZ, op, oq, aW, i0, i1 int32
	var or, os, cw, cx, i2, i3, i4, i5, bH, i6, i7, i8, bI, ot, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ou, ji, jj, jk, jl, cy, cz, cA, cB int32
	var jm, az, aX, aY, aZ, ov, ow, ox, r, bJ, oy, oz, oA, oB, jn, oC int32
	var oD, ae, dt, oE, jo, oF, jp, oG, oH, t, jq, jr, oI, oJ, af, oK int32
	var js, oL, jt, oM, oN, a0, ju, jv, oO, oP, cC, du, jw, jx, jy, jz int32
	var jA, jB, bK, jC, oQ, oR, jD, jE, jF, jG, bL, dv, jH, jI, aA, aB int32
	var oS, oT, ag, oU, jJ, oV, jK, oW, oX, E, jL, jM, oY, oZ, ah, o0 int32
	var jN, o1, jO, o2, o3, cD, jP, jQ, o4, o5, ai, o6, jR, o7, jS, o8 int32
	var o9, a1, jT, jU, pa, pb, cE, dw, jV, jW, jX, jY, dx, bM, jZ, j0 int32
	var bN, dy, j1, j2, j3, j4, j5, j6, cF, j7, j8, pc, pd, pe, pf, pg int32
	var ph, aj, F, G, H, pi, pj, pk, pl, a2, pm, pn, j9, ka, aC, aD int32
	var aE, dz, dA, dB, dC, dD, dE, bO, dF, kb, kc, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, ak, al, aF, aG, dO, cG, cH, c, d, e, f, g, h int32
	var i, kd, O, a3, a4, a5, a6, a7, a8, a9, P, cI, ke, kf, cJ, kg int32
	var kh, cK, ki, kj, kk, kl, km, kn, ko, kp, cL, cM, bP, bQ, bR, bS int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	I = 0
	kC = m.G0
	b = kC - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 1
bw:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
bx:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dR
	dS = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[628])))
	cN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[629])))
	kE = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cN, kE)
	a = m.M
	if ba == dR {
		goto by
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	am = ba
bA:
	kI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[630])))
	kJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if dW == 0 {
		goto bB
	}
	kK = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, am, dV)
	a = m.M
	u = kK
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	dX = 90
	if u == 0 {
		cG = dX
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dY {
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ
	if dZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G43
	if kM == kN {
		goto bD
	}
	aH = 0
	bc = u
	d4 = b + 4
	d5 = -2147483648
bE:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	bd = Fn10891(m, bc, d4, d5)
	a = m.M
	if aH == d6 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	if bd == ec {
		aF = d9
		aG = dX
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	kO = m.G5
	if bd == kO {
		goto bF
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kQ
	kR = m.G6
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	bf = Fn10891(m, kS, b+4, -2147483647)
	a = m.M
	Fn10873(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bW = 92
	if bf == be {
		aF = be
		aG = bW
		goto d
	}
	bg = 0
	Fn10920(m, bf, bg, bg)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ef {
		aF = bg
		aG = bW
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eg
	if eg != 0 {
		aF = bg
		aG = bW
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	cP = 0
	c = l1
	d = l2
	e = bg
	f = cP
	g = bW
	h = cP
	i = cP
a:
	kd = 0
	O = kd
	a3 = c
	a4 = d
	a5 = e
	a6 = f
	a7 = g
	a8 = h
	a9 = i
	P = kd
f:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cI == 0 {
		goto n
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ke {
		goto n
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kf
	if kf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
n:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cJ == 0 {
		goto o
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kg {
		goto o
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kh
	if kh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
o:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cK == 0 {
		goto p
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ki {
		goto p
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kj
	if kj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kk {
		goto q
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kl
	if kl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	km = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < km {
		goto r
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kn
	if kn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	ko = m.G1
	Fn10888(m, ko+49464, a7, ko+1175)
	a = m.M
	kp = 0
	cL = a3
	cM = a4
	bP = a5
	bQ = a6
	bR = a8
	bS = a9
bG:
	if bP == 0 {
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kq {
		goto s
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kr
	if kr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	if bR == 0 {
		goto t
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ks {
		goto t
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt
	if kt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
t:
	if bQ == 0 {
		goto u
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ku {
		goto u
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kv
	if kv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	if bS == 0 {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kw {
		goto v
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kx
	if kx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	ky = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ky {
		goto M
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kz
	if kz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
M:
	kA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kA {
		goto N
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kB
	if kB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
N:
	m.G0 = b + 48
	return kp
by:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto O
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, dU, kG)
	a = m.M
	if kH != 0 {
		goto bH
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	c = l1
	d = l2
	e = bb
	f = bb
	g = 90
	h = bb
	i = bb
	goto a
O:
	cO = Fn10890(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	if cO != 0 {
		am = cO
		goto bA
	}
	bT = 0
	c = l1
	d = l2
	e = bT
	f = bT
	g = 90
	h = bT
	i = bT
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bB:
	kL = m.Env.PyObject_GetAttr(m, am, dV)
	a = m.M
	u = kL
	goto bC
i:
	cH = 0
	c = l1
	d = l2
	e = cH
	f = cH
	g = cG
	h = cH
	i = cH
	goto a
bD:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d0 + 1
bI:
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto P
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	aH = bU
	bc = bV
	d4 = b
	d5 = 1
	goto bE
d:
	dO = 0
	c = l1
	d = l2
	e = aF
	f = dO
	g = aG
	h = dO
	i = dO
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bK:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bX = m.Env.PyObject_VectorcallMethod(m, kU, b, int32(-2147483647), cQ)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bX == 0 {
		cR = 0
		c = l1
		d = l2
		e = cQ
		f = cR
		g = 95
		h = cR
		i = cR
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
R:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em
	en = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[628])))
	cS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[633])))
	kW = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cS, kW)
	a = m.M
	if bh == em {
		goto bL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eo {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eo + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	an = bh
bN:
	k0 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[634])))
	k1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if er == 0 {
		goto bO
	}
	k2 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, an, eq)
	a = m.M
	v = k2
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	es = 97
	if v == 0 {
		cG = es
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ev
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k5 = m.G43
	if k4 == k5 {
		goto bQ
	}
	aI = ev
	eA = v
	eB = b + 4
	eC = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	w = Fn10891(m, eA, eB, eC)
	a = m.M
	if aI == 0 {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eE
	if eE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eF {
		goto T
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eG
	if eG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
T:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	if w == eH {
		cG = es
		goto i
	}
	k6 = m.G31
	if w == k6 {
		goto U
	}
	k7 = m.G30
	if w == k7 {
		goto U
	}
	k8 = m.G5
	if w != k8 {
		goto bS
	}
U:
	k9 = m.G31
	eK = base.B2i32(w == k9)
bT:
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto V
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eM
	if eM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if eK != 0 {
		j = l1
		l = 0
		goto W
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[628])))
	cV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[635])))
	lb = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, la, cV, lb)
	a = m.M
	if bj == eN {
		goto bU
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eP + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	ao = bj
bW:
	lf = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[636])))
	lg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if eS == 0 {
		goto bX
	}
	lh = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, ao, eR)
	a = m.M
	x = lh
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	eT = 98
	if x == 0 {
		cG = eT
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eW
	lj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lk = m.G43
	if lj == lk {
		goto bZ
	}
	aJ = eW
	e1 = x
	e2 = b + 4
	e3 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	y = Fn10891(m, e1, e2, e3)
	a = m.M
	if aJ == 0 {
		goto x
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto x
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if y != 0 {
		goto b1
	}
	cY = 0
	c = l1
	d = l2
	e = cY
	f = b4
	g = eT
	h = cY
	i = cY
	goto a
bL:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto Z
	}
	kX = m.G11
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ep, kY)
	a = m.M
	if kZ != 0 {
		goto b2
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	c = l1
	d = l2
	e = bi
	f = bi
	g = 97
	h = bi
	i = bi
	goto a
Z:
	cT = Fn10890(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cT
	if cT != 0 {
		an = cT
		goto bN
	}
	bY = 0
	c = l1
	d = l2
	e = bY
	f = bY
	g = 97
	h = bY
	i = bY
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bO:
	k3 = m.Env.PyObject_GetAttr(m, an, eq)
	a = m.M
	v = k3
	goto bP
bQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ew {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ew + 1
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ex + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	aI = bZ
	eA = b0
	eB = b
	eC = 2
	goto bR
c:
	c = j
	d = n
	e = l
	f = ak
	g = al
	h = k
	i = 0
	goto a
y:
	O = 0
	a3 = dG
	a4 = dH
	a5 = dI
	a6 = dJ
	a7 = dK
	a8 = dL
	a9 = dM
	P = dN
	goto f
z:
	kb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kb {
		goto ab
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kc
	if kc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	dG = dz
	dH = dA
	dI = dB
	dJ = dC
	dK = dD
	dL = dE
	dM = 0
	dN = dF
	goto y
e:
	dz = j
	dA = n
	dB = l
	dC = aC
	dD = aD
	dE = k
	bO = aE
	dF = 0
	goto z
ac:
	ka = 0
	O = ka
	a3 = j
	a4 = n
	a5 = l
	a6 = ca
	a7 = aL
	a8 = k
	a9 = ka
	P = j9
	goto f
j:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[637])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[638])))
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(ni)+76))
	if hN == 0 {
		goto b5
	}
	nj = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, l0, hM, hL)
	a = m.M
	hO = nj
b6:
	hP = 0
	if hP <= hO {
		goto b7
	}
	c = j
	d = n
	e = l
	f = o
	g = 126
	h = k
	i = hP
	goto a
g:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10873(m, m4)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	Fn10873(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10873(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	Fn10873(m, bv)
	a = m.M
	m6 = m.G25
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = Fn10993(m, aP, m7)
	a = m.M
	if m8 == bx {
		goto b8
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+88)) = hE
	if cn == hE {
		goto A
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hF {
		goto A
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hG
	if hG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
A:
	m9 = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < hH {
		goto b9
	}
	na = m.G5
	*(*int32)(unsafe.Add(a, uint32(na))) = hH + 1
b9:
	hI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hI {
		goto ad
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ
	if hJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10987(m, aP, nb, nc, nd)
	a = m.M
	ne = m.G5
	o = ne
	goto j
ae:
	hB = m.G5
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < hC {
		o = hB
		goto j
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = hC + 1
	o = hD
	goto j
ca:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = he
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10992(m, aP, b+32, b+28, b+24)
	a = m.M
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[639])))
	V = Fn10882(m, mN)
	a = m.M
	if V != 0 {
		goto cb
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = he
	bw = mO
	goto g
B:
	aO = 0
	if ck != 0 {
		dz = cf
		dA = cg
		dB = ch
		dC = aO
		dD = ci
		dE = cj
		bO = ck
		dF = aO
		goto z
	}
	O = aO
	a3 = cf
	a4 = cg
	a5 = ch
	a6 = aO
	a7 = ci
	a8 = cj
	a9 = aO
	P = aO
	goto f
bS:
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto bT
	}
	cf = l1
	cg = l2
	ch = 0
	ci = 97
	cj = eI
	ck = w
	goto B
af:
	lG = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[640])))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fo == 0 {
		goto cc
	}
	lI = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	q = lI
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	fp = 0
	if q == fp {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fq + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	lK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	if Q == 0 {
		goto ag
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fr + 1
cf:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[642])))
	k = m.Env.PyObject_VectorcallMethod(m, lM, b, int32(-2147483646), Q)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fu {
		goto ai
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fv
	if fv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if k != 0 {
		goto cg
	}
ag:
	fy = 0
	c = j
	d = n
	e = l
	f = fp
	g = 110
	h = fy
	i = fy
	goto a
ak:
	lC = m.G5
	if c2 != 0 {
		goto ch
	}
	c3 = 0
	c = j
	d = lC
	e = l
	f = c3
	g = 108
	h = c3
	i = c3
	goto a
ci:
	lB = m.Env.PyObject_GetAttr(m, l0, fh)
	a = m.M
	c2 = lB
	goto ak
cj:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ly
	lz = m.G10
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	bn = Fn10891(m, lA, b+4, -2147483647)
	a = m.M
	Fn10873(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	b5 = 104
	if bn == bm {
		aF = bm
		aG = b5
		goto d
	}
	bo = 0
	Fn10920(m, bn, bo, bo)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fj {
		aF = bo
		aG = b5
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk
	if fk != 0 {
		aF = bo
		aG = b5
		goto d
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	c1 = 0
	c = l1
	d = l2
	e = bo
	f = c1
	g = b5
	h = c1
	i = c1
	goto a
W:
	lt = m.G5
	if l2 != lt {
		n = l2
		goto af
	}
	lu = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[644])))
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fi == 0 {
		goto ci
	}
	lw = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, l0, fh)
	a = m.M
	c2 = lw
	goto ak
bU:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto al
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, eQ, ld)
	a = m.M
	if le != 0 {
		goto ck
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	c = l1
	d = l2
	e = bk
	f = bk
	g = 98
	h = bk
	i = bk
	goto a
al:
	cW = Fn10890(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	if cW != 0 {
		ao = cW
		goto bW
	}
	b1 = 0
	c = l1
	d = l2
	e = b1
	f = b1
	g = 98
	h = b1
	i = b1
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bX:
	li = m.Env.PyObject_GetAttr(m, ao, eR)
	a = m.M
	x = li
	goto bY
bZ:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eX {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eX + 1
cl:
	eY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	aJ = b2
	e1 = b3
	e2 = b
	e3 = 2
	goto b0
b1:
	ll = m.G31
	if y == ll {
		goto an
	}
	lm = m.G30
	if y == lm {
		goto an
	}
	ln = m.G5
	if y != ln {
		goto cn
	}
an:
	lo = m.G31
	fa = base.B2i32(y == lo)
co:
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	if fa == 0 {
		goto cj
	}
	bl = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[645])))
	lq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[646])))
	lr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[628])))
	ls = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[647])))
	cZ = Fn10887(m, bl+853440, 8, lp, lq, lr, ls)
	a = m.M
	if cZ != 0 {
		goto cp
	}
	c0 = 0
	c = l1
	d = l2
	e = c0
	f = b4
	g = 99
	h = c0
	i = c0
	goto a
cn:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto co
	}
	cf = l1
	cg = l2
	ch = 0
	ci = 98
	cj = e8
	ck = y
	goto B
cp:
	fd = Fn10991(m, l1)
	a = m.M
	if fd == 0 {
		fe = 0
		c = l1
		d = l2
		e = cZ
		f = b4
		g = 102
		h = fe
		i = fe
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ap:
	j = fd
	l = cZ
	goto W
ch:
	lD = m.G5
	fl = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < fl {
		goto aq
	}
	lE = m.G5
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = fm
	if fm != 0 {
		goto aq
	}
	lF = m.G5
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
aq:
	n = c2
	goto af
cc:
	lJ = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	q = lJ
	goto cd
cg:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	fA = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[628])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[648])))
	lO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lN, c4, lO)
	a = m.M
	if bp == fz {
		goto cq
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fB {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fB + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	ap = bp
cs:
	lS = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[649])))
	lT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fF == 0 {
		goto ct
	}
	lU = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ap, fE)
	a = m.M
	z = lU
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	fG = 112
	if z != 0 {
		goto cv
	}
	fH = 0
	c = j
	d = n
	e = l
	f = fH
	g = fG
	h = k
	i = fH
	goto a
cq:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto ar
	}
	lP = m.G11
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fC, lQ)
	a = m.M
	if lR != 0 {
		goto cw
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c = j
	d = n
	e = l
	f = c5
	g = 112
	h = k
	i = c5
	goto a
ar:
	c6 = Fn10890(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c6
	if c6 != 0 {
		ap = c6
		goto cs
	}
	fD = 0
	c = j
	d = n
	e = l
	f = fD
	g = 112
	h = k
	i = fD
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
ct:
	lV = m.Env.PyObject_GetAttr(m, ap, fE)
	a = m.M
	z = lV
	goto cu
cv:
	fI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fI {
		goto as
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fJ
	if fJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lX = m.G43
	if lW == lX {
		goto cx
	}
	aK = 0
	fO = -2147483648
	fP = b + 4
	bq = z
cy:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	J = Fn10891(m, bq, fP, fO)
	a = m.M
	if aK == fQ {
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto C
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
at:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fW
	if J == fW {
		ak = fT
		al = fG
		goto c
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fX
	fY = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[628])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[648])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lY, c7, lZ)
	a = m.M
	if br == fX {
		goto cz
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fZ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fZ + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	aq = br
cB:
	l6 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[650])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if f3 == 0 {
		goto cC
	}
	l8 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, aq, f2)
	a = m.M
	K = l8
cD:
	f4 = 112
	if K != 0 {
		goto cE
	}
	aC = 0
	aD = f4
	aE = J
	goto e
cx:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fK {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fK + 1
cF:
	fL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fL + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto au
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aK = b6
	fO = 1
	fP = b
	bq = b7
	goto cy
cz:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto av
	}
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f0, l4)
	a = m.M
	if l5 != 0 {
		goto cH
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	aC = f1
	aD = 112
	aE = J
	goto e
av:
	c8 = Fn10890(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c8
	if c8 != 0 {
		aq = c8
		goto cB
	}
	aC = 0
	aD = 112
	aE = J
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
cC:
	l9 = m.Env.PyObject_GetAttr(m, aq, f2)
	a = m.M
	K = l9
	goto cD
cE:
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ma = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mb = m.G43
	if ma == mb {
		goto cI
	}
	gb = 0
	gc = b + 4
	bs = K
	gd = -2147483648
cJ:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(b))) = gb
	mc = Fn10891(m, bs, gc, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mc
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b9 == ge {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gf {
		goto D
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gg
	if gg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
D:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bt == 0 {
		aC = gh
		aD = f4
		aE = J
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gk {
		goto ay
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gl
	if gl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	gm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
az:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	if J != bt {
		goto ae
	}
	aL = 113
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[639])))
	R = Fn10882(m, me)
	a = m.M
	if R == 0 {
		ak = ca
		al = aL
		goto c
	}
	mf = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[651])))
	mg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gq == 0 {
		goto cK
	}
	mh = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, R, gp)
	a = m.M
	A = mh
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		j9 = R
		goto ac
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[639])))
	S = Fn10882(m, mk)
	a = m.M
	if S == 0 {
		ak = ca
		al = aL
		goto c
	}
	ml = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[652])))
	mm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gu == 0 {
		goto cM
	}
	mn = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, S, gt)
	a = m.M
	ar = mn
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if ar == 0 {
		j9 = S
		goto ac
	}
	gv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	mp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mq = m.G43
	if mp == mq {
		goto cO
	}
	db = 0
	gB = A
	gC = b + 4
	gD = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	aM = Fn10891(m, gB, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	Fn10873(m, db)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	dc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aD:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	if aM == gI {
		ak = cc
		al = aL
		goto c
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[639])))
	T = Fn10882(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		ak = cc
		al = aL
		goto c
	}
	mt = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[653])))
	mu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gK == 0 {
		goto cQ
	}
	mv = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, T, gJ)
	a = m.M
	as = mv
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	if as == 0 {
		ak = cc
		al = aL
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gL {
		goto aE
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gM
	if gM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gN {
		goto aF
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gO
	if gO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gP {
		goto aG
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gQ
	if gQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aG:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	if aM != as {
		goto ae
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gR
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[654])))
	U = Fn10882(m, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	gS = 115
	if U == gR {
		ak = dd
		al = gS
		goto c
	}
	mz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[655])))
	mA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gU == 0 {
		goto cS
	}
	mB = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, U, gT)
	a = m.M
	B = mB
cT:
	if B == 0 {
		ak = dd
		al = gS
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gV {
		goto aH
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gW
	if gW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	mD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[656])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gY == 0 {
		goto cU
	}
	mF = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	cd = mF
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	if cd != 0 {
		goto cW
	}
	aC = 0
	aD = 115
	aE = B
	goto e
cI:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f7 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f7 + 1
cX:
	f8 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = f8 + 1
cY:
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f9 {
		goto aI
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ga
	if ga != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	gb = b8
	gc = b
	bs = c9
	gd = 1
	goto cJ
cK:
	mi = m.Env.PyObject_GetAttr(m, R, gp)
	a = m.M
	A = mi
	goto cL
cM:
	mo = m.Env.PyObject_GetAttr(m, S, gt)
	a = m.M
	ar = mo
	goto cN
cO:
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	da = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gx {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gx + 1
cZ:
	gy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gy {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gy + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto aJ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	db = da
	gB = cb
	gC = b
	gD = 2
	goto cP
cQ:
	mw = m.Env.PyObject_GetAttr(m, T, gJ)
	a = m.M
	as = mw
	goto cR
cS:
	mC = m.Env.PyObject_GetAttr(m, U, gT)
	a = m.M
	B = mC
	goto cT
cU:
	mG = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	cd = mG
	goto cV
cW:
	mH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mI = m.G43
	if mH == mI {
		goto c1
	}
	g3 = b + 4
	g4 = -2147483647
	aN = B
	g5 = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = g5
	mJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[657])))
	if at == 0 {
		hd = aN
		goto c3
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6 + 1
c4:
	mK = m.Env.PyObject_Vectorcall(m, aN, g3, g4, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10873(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < g7 {
		goto aK
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = g8
	if g8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g9 {
		goto aL
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ha
	if ha != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aL:
	hb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hb {
		goto aM
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hc
	if hc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aM:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au != 0 {
		goto ca
	}
	hd = 0
c3:
	cf = j
	cg = n
	ch = l
	ci = 115
	cj = k
	ck = hd
	goto B
c1:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	de = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gZ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gZ + 1
c5:
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g1 {
		goto aN
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g2
	if g2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aN:
	g3 = b
	g4 = 2
	aN = de
	g5 = ce
	goto c2
cb:
	mP = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[639])))
	mQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hg == 0 {
		goto c7
	}
	mR = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, V, hf)
	a = m.M
	s = mR
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s != 0 {
		goto c9
	}
	bv = V
	bw = 0
	goto g
c7:
	mS = m.Env.PyObject_GetAttr(m, V, hf)
	a = m.M
	s = mS
	goto c8
c9:
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hh {
		goto aO
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hi
	if hi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[639])))
	W = Fn10882(m, mU)
	a = m.M
	if W == 0 {
		bv = 0
		bw = s
		goto g
	}
	mV = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[652])))
	mW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hk == 0 {
		goto da
	}
	mX = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, W, hj)
	a = m.M
	av = mX
db:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if av == 0 {
		bv = W
		bw = s
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hl {
		goto aP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hm
	if hm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m0 = m.G43
	if mZ == m0 {
		goto dc
	}
	hr = b + 4
	dh = 0
	hs = s
	ht = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	bu = Fn10891(m, hs, hr, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	Fn10873(m, dh)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hu {
		goto aQ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hv
	if hv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aQ:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hx {
		goto aR
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hy
	if hy != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aR:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	if bu == dj {
		bv = dj
		bw = hw
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hz {
		goto aS
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hA
	if hA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aS:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10873(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10873(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10873(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm
	o = au
	goto j
da:
	mY = m.Env.PyObject_GetAttr(m, W, hj)
	a = m.M
	av = mY
	goto db
dc:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hn + 1
de:
	ho = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ho {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ho + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hp {
		goto aT
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aT:
	hr = b
	dh = dg
	hs = cl
	ht = 3
	goto dd
b8:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10987(m, aP, nf, ng, nh)
	a = m.M
	c = j
	d = n
	e = l
	f = au
	g = 117
	h = k
	i = bx
	goto a
b5:
	nk = m.Env.PyObject_SetAttr(m, l0, hM, hL)
	a = m.M
	hO = nk
	goto b6
b7:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10992(m, aw, b+24, b+28, b+32)
	a = m.M
	nl = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[640])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hR == 0 {
		goto dg
	}
	nn = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l0, hQ)
	a = m.M
	L = nn
dh:
	if L == 0 {
		goto di
	}
	hS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hS + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[658])))
	hT = 0
	dk = m.Env.PyObject_VectorcallMethod(m, nq, b, int32(-2147483646), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	Fn10873(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		goto aU
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if dk != 0 {
		goto dk
	}
di:
	N = 0
	Fn10873(m, N)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10873(m, nr)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10873(m, ns)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	if by == N {
		bz = N
		co = N
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hW {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hW + 1
dl:
	aR = *(*int32)(unsafe.Add(a, uint32(by)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	if aR != 0 {
		goto dm
	}
	bz = aQ
	co = 0
E:
	hY = 129
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[659])))
	X = Fn10882(m, nu)
	a = m.M
	if X == 0 {
		cA = N
		cB = hY
		goto k
	}
	nv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[660])))
	nw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if h0 == 0 {
		goto dn
	}
	nx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, X, hZ)
	a = m.M
	aS = nx
do:
	if aS != 0 {
		goto dp
	}
	az = 0
	aX = X
	aY = N
	aZ = hY
h:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10987(m, aw, ov, ow, ox)
	a = m.M
	r = 0
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn10873(m, aX)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10873(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	oz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10873(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	oA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10873(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn10873(m, aY)
	a = m.M
	Fn10986(m, bJ, b+20, b+16, b+12)
	a = m.M
	Fn10985(m, bJ, b+32, b+28, b+24)
	a = m.M
	oB = m.G5
	if o == oB {
		goto F
	}
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jn
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[639])))
	ae = Fn10882(m, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	dt = 137
	if ae == jn {
		dv = r
		goto aV
	}
	oE = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[651])))
	oF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if jp == 0 {
		goto dq
	}
	oG = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, ae, jo)
	a = m.M
	t = oG
dr:
	if t == 0 {
		dv = r
		goto aV
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jq {
		goto aW
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jr
	if jr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[639])))
	af = Fn10882(m, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		F = r
		G = dt
		H = t
		goto b
	}
	oK = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[652])))
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if jt == 0 {
		goto ds
	}
	oM = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, af, js)
	a = m.M
	a0 = oM
dt:
	if a0 == 0 {
		F = r
		G = dt
		H = t
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ju {
		goto aX
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jv
	if jv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oP = m.G43
	if oO == oP {
		goto du
	}
	jA = 0
	jB = b + 4
	bK = t
	jC = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b))) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	oQ = Fn10891(m, bK, jB, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10873(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto aY
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	jF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jF {
		goto aZ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jG
	if jG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aZ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bL != 0 {
		goto dw
	}
	dv = 0
aV:
	F = dv
	G = dt
	H = 0
b:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10987(m, bJ, pi, pj, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10873(m, pl)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	pm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10873(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	pn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10873(m, pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	O = F
	a3 = j
	a4 = n
	a5 = l
	a6 = o
	a7 = G
	a8 = k
	a9 = az
	P = H
	goto f
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hQ)
	a = m.M
	L = no
	goto dh
k:
	jm = 0
	az = jm
	aX = jm
	aY = cA
	aZ = cB
	goto h
l:
	az = p
	aX = 0
	aY = cy
	aZ = cz
	goto h
a0:
	cy = 0
	cz = jl
	goto l
dk:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir
	nR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10987(m, aw, nR, nS, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	nU = m.G5
	if o == nU {
		goto G
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = is
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[639])))
	Y = Fn10882(m, nW)
	a = m.M
	if Y == is {
		jk = ir
		goto a1
	}
	nX = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[651])))
	nY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iu == 0 {
		goto dx
	}
	nZ = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, Y, it)
	a = m.M
	C = nZ
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if C == 0 {
		jj = Y
		goto a2
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iv {
		goto a3
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iw
	if iw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a3:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[639])))
	Z = Fn10882(m, n2)
	a = m.M
	if Z != 0 {
		goto dz
	}
	c = j
	d = n
	e = l
	f = o
	g = 137
	h = k
	i = 0
	goto a
dm:
	hX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hX {
		bz = aQ
		co = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hX + 1
	bz = aQ
	co = aR
	goto E
dn:
	ny = m.Env.PyObject_GetAttr(m, X, hZ)
	a = m.M
	aS = ny
	goto do
dp:
	h1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	nz = Fn10921(m, bz, aS)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h3 {
		goto a5
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h4
	if h4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a5:
	Fn10915(m, aw, bz, by, co)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	if nz == 0 {
		cA = bA
		cB = 128
		goto k
	}
	dl = m.G1
	Fn10888(m, dl+49464, 128, dl+1175)
	a = m.M
	Fn10985(m, aw, b+40, b+44, b+36)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[638])))
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if h6 == 0 {
		goto dA
	}
	nB = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, l0, h5)
	a = m.M
	ax = nB
dB:
	h7 = 130
	if ax == 0 {
		cA = bA
		cB = h7
		goto k
	}
	h8 = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[637])))
	h9 = Fn10994(m, ax, nE)
	a = m.M
	if h8 <= h9 {
		goto dC
	}
	az = 0
	aX = h8
	aY = ax
	aZ = h7
	goto h
dA:
	nC = m.Env.PyObject_GetAttr(m, l0, h5)
	a = m.M
	ax = nC
	goto dB
dC:
	ia = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	dm = 0
	if h9 == dm {
		dp = dm
		goto H
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[661])))
	p = Fn10995(m, k, nG)
	a = m.M
	if p != 0 {
		goto dD
	}
	cA = 0
	cB = 131
	goto k
dE:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	cs = 133
	nP = m.G76
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	bE = Fn10891(m, nQ, b+4, -2147483648)
	a = m.M
	if bE == 0 {
		jl = cs
		goto a0
	}
	bF = 0
	Fn10920(m, bE, bF, bF)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ip {
		cy = bF
		cz = cs
		goto l
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iq
	if iq != 0 {
		cy = bF
		cz = cs
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	cy = bF
	cz = cs
	goto l
H:
	nL = m.Env.PyThreadState_Get(m)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10915(m, nL, nM, nN, nO)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	az = dp
	aX = cr
	aY = dm
	aZ = 134
	goto h
dD:
	ic = m.G5
	if p == ic {
		dp = ic
		goto H
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = id + 1
dF:
	nH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nI = m.G43
	if nH == nI {
		goto dG
	}
	cp = b + 4
	bD = 0
	ay = p
	cq = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	aT = Fn10891(m, ay, cp, cq)
	a = m.M
	Fn10873(m, bD)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ij {
		goto a7
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ik
	if ik != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	il = 132
	if aT == 0 {
		jl = il
		goto a0
	}
	do = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[637])))
	im = Fn10996(m, aT, nK, do)
	a = m.M
	if do <= im {
		goto dH
	}
	az = p
	aX = do
	aY = aT
	aZ = il
	goto h
dG:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ie {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ie + 1
dI:
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig + 1
dJ:
	dn = 1
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		cp = b
		bD = bC
		ay = bB
		cq = dn
		goto I
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		cp = b
		bD = bC
		ay = bB
		cq = dn
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cp = b
	bD = bC
	ay = bB
	cq = dn
	goto I
dH:
	in = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < in {
		goto a8
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = io
	if io != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a8:
	if im != 0 {
		goto dE
	}
	dp = p
	goto H
a1:
	c = j
	d = n
	e = l
	f = o
	g = 137
	h = k
	i = jk
	goto a
a2:
	aC = o
	aD = 137
	aE = jj
	goto e
G:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ji
	kp = ou
	cL = j
	cM = n
	bP = l
	bQ = o
	bR = k
	bS = ji
	goto bG
dx:
	n0 = m.Env.PyObject_GetAttr(m, Y, it)
	a = m.M
	C = n0
	goto dy
dz:
	n3 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[652])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if iy == 0 {
		goto dK
	}
	n5 = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, Z, ix)
	a = m.M
	aU = n5
dL:
	if aU == 0 {
		jj = Z
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iz {
		goto a9
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iA
	if iA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	n7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n8 = m.G43
	if n7 == n8 {
		goto dM
	}
	iF = C
	iG = b + 4
	iH = -2147483647
	dq = 0
dN:
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = Fn10891(m, iF, iG, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	Fn10873(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iI {
		goto ba
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iJ
	if iJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iK = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iK {
		goto bb
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = iL
	if iL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bb:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	if aV == ds {
		jk = ds
		goto a1
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iM {
		goto bc
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iN
	if iN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if aV != o {
		goto G
	}
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iO
	cv = 139
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[639])))
	aa = Fn10882(m, oa)
	a = m.M
	if aa == iO {
		c = j
		d = n
		e = l
		f = o
		g = cv
		h = k
		i = bG
		goto a
	}
	ob = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[639])))
	oc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if iQ == 0 {
		goto dO
	}
	od = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, aa, iP)
	a = m.M
	D = od
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		dG = j
		dH = n
		dI = l
		dJ = o
		dK = cv
		dL = k
		dM = bG
		dN = aa
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iR {
		goto bd
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iS
	if iS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bd:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[639])))
	ab = Fn10882(m, og)
	a = m.M
	if ab == 0 {
		c = j
		d = n
		e = l
		f = o
		g = cv
		h = k
		i = bG
		goto a
	}
	oh = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[652])))
	oi = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if iU == 0 {
		goto dQ
	}
	oj = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, ab, iT)
	a = m.M
	ac = oj
dR:
	if ac == 0 {
		dG = j
		dH = n
		dI = l
		dJ = o
		dK = cv
		dL = k
		dM = bG
		dN = ab
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
be:
	iX = 139
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[639])))
	ad = Fn10882(m, om)
	a = m.M
	if ad == 0 {
		aC = o
		aD = iX
		aE = ac
		goto e
	}
	on = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[653])))
	oo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if iZ == 0 {
		goto dS
	}
	op = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, ad, iY)
	a = m.M
	aW = op
dT:
	if aW == 0 {
		dz = j
		dA = n
		dB = l
		dC = o
		dD = iX
		dE = k
		bO = ac
		dF = ad
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i0 {
		goto bf
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i1
	if i1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bf:
	or = *(*int32)(unsafe.Add(a, uint32(D)+4))
	os = m.G43
	if or == os {
		goto dU
	}
	bH = D
	i6 = 0
	i7 = b + 4
	i8 = -2147483646
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	bI = Fn10891(m, bH, i7, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	ot = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10873(m, ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i9 {
		goto bg
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ja
	if ja != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bg:
	jb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jb {
		goto bh
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jc
	if jc != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bh:
	jd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jd {
		goto bi
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = je
	if je != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bi:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jf
	if bI != 0 {
		goto dW
	}
	c = j
	d = n
	e = l
	f = o
	g = 139
	h = k
	i = jf
	goto a
dK:
	n6 = m.Env.PyObject_GetAttr(m, Z, ix)
	a = m.M
	aU = n6
	goto dL
dM:
	ct = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iB {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iB + 1
dX:
	iC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iC + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cu
	iD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iD {
		goto bj
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iE
	if iE != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bj:
	iF = cu
	iG = b
	iH = 2
	dq = ct
	goto dN
dO:
	oe = m.Env.PyObject_GetAttr(m, aa, iP)
	a = m.M
	D = oe
	goto dP
dQ:
	ok = m.Env.PyObject_GetAttr(m, ab, iT)
	a = m.M
	ac = ok
	goto dR
dS:
	oq = m.Env.PyObject_GetAttr(m, ad, iY)
	a = m.M
	aW = oq
	goto dT
dU:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < i2 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = i2 + 1
dZ:
	i3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = i3 + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	i4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i4 {
		goto bk
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i5
	if i5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bk:
	bH = cx
	i6 = cw
	i7 = b
	i8 = 3
	goto dV
dW:
	jg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jg {
		goto bl
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jh
	if jh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto G
F:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10987(m, bJ, pc, pd, pe)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10915(m, bJ, pf, pg, ph)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	O = aj
	a3 = j
	a4 = n
	a5 = l
	a6 = o
	a7 = aZ
	a8 = k
	a9 = az
	P = aj
	goto f
dw:
	jH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jH {
		goto bm
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jI
	if jI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bm:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	if bL != o {
		goto F
	}
	aB = 139
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[639])))
	ag = Fn10882(m, oT)
	a = m.M
	if ag != 0 {
		goto d1
	}
	F = 0
	G = aB
	H = aA
	goto b
dq:
	oH = m.Env.PyObject_GetAttr(m, ae, jo)
	a = m.M
	t = oH
	goto dr
ds:
	oN = m.Env.PyObject_GetAttr(m, af, js)
	a = m.M
	a0 = oN
	goto dt
du:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	du = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jw {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = jw + 1
d2:
	jx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jx {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jx + 1
d3:
	jy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jy {
		goto bn
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jz
	if jz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bn:
	jA = cC
	jB = b
	bK = du
	jC = 2
	goto dv
d1:
	oU = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[639])))
	oV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if jK == 0 {
		goto d4
	}
	oW = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, ag, jJ)
	a = m.M
	E = oW
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	if E == 0 {
		F = ag
		G = aB
		H = aA
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jL {
		goto bo
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jM
	if jM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bo:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[639])))
	ah = Fn10882(m, oZ)
	a = m.M
	if ah != 0 {
		goto d6
	}
	F = 0
	G = aB
	H = aA
	goto b
d4:
	oX = m.Env.PyObject_GetAttr(m, ag, jJ)
	a = m.M
	E = oX
	goto d5
d6:
	o0 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[652])))
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if jO == 0 {
		goto d7
	}
	o2 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, ah, jN)
	a = m.M
	cD = o2
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	if cD == 0 {
		F = ah
		G = aB
		H = aA
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jP {
		goto bp
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jQ
	if jQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[639])))
	ai = Fn10882(m, o5)
	a = m.M
	if ai != 0 {
		goto d9
	}
	F = 0
	G = aB
	H = aA
	goto b
d7:
	o3 = m.Env.PyObject_GetAttr(m, ah, jN)
	a = m.M
	cD = o3
	goto d8
d9:
	o6 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[653])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if jS == 0 {
		goto ea
	}
	o8 = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ai, jR)
	a = m.M
	a1 = o8
eb:
	if a1 == 0 {
		F = ai
		G = aB
		H = aA
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jT {
		goto bq
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jU
	if jU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bq:
	pa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pb = m.G43
	if pa == pb {
		goto ec
	}
	dx = 0
	bM = E
	jZ = b + 4
	j0 = -2147483646
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	bN = Fn10891(m, bM, jZ, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	Fn10873(m, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < j1 {
		goto br
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = j2
	if j2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j3 {
		goto bs
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j4
	if j4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bs:
	j5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j5 {
		goto bt
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j6
	if j6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bt:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF
	if bN == cF {
		F = cF
		G = aB
		H = cF
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j7 {
		goto bu
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j8
	if j8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto F
ea:
	o9 = m.Env.PyObject_GetAttr(m, ai, jR)
	a = m.M
	a1 = o9
	goto eb
ec:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jV {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = jV + 1
ee:
	jW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jW {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jW + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	jX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jX {
		goto bv
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jY
	if jY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	dx = dw
	bM = cE
	jZ = b
	j0 = 3
	goto ed
}
func Fn13645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, kI, b, dq, k, cm, dr, ds, dt, du, kJ, cn, kK, aY, dv, dw int32
	var kL, kM, kN, dx, co, Q, kO, kP, bC, cp, dy, dz, dA, dB, aZ, aB int32
	var dC, dD, K, dE, dF, dG, dH, R, L, kQ, dI, dJ, ae, kR, dK, dL int32
	var kS, kT, dM, n, kU, dN, dO, af, dP, dQ, dR, bD, kV, ag, dS, kW int32
	var bE, cq, dT, dU, dV, dW, a0, aC, dX, dY, dZ, a1, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, aD, a2, kX, cr, ah, kY, d9, cs, ea, ct, eb int32
	var kZ, S, q, r, ec, c, ed, k0, k1, ee, ef, eg, bF, eh, ei, ej int32
	var cu, k2, ek, cv, ai, bG, z, T, k3, k4, el, k5, cw, em, cx, en int32
	var cy, eo, cz, ep, eq, er, k6, k7, k8, cA, es, et, eu, ev, ew, d int32
	var ex, k9, cB, la, a3, ey, ez, lb, lc, ld, cC, bH, eA, a4, eB, eC int32
	var eD, eE, eF, le, eG, eH, lf, cD, lg, a5, eI, eJ, lh, li, lj, eK int32
	var cE, eL, lk, cF, ll, a6, eM, eN, lm, ln, lo, cG, a7, eO, eP, eQ int32
	var eR, eS, lp, eT, bI, eU, lq, eV, eW, a8, lr, ls, eX, eY, eZ, e0 int32
	var aj, e1, lt, a9, lu, lv, lw, lx, ly, N, e2, e3, lz, lA, cH, lB int32
	var lC, lD, ba, bJ, e4, e5, e6, lE, lF, e7, I, e8, e9, fa, lG, lH int32
	var lI, lJ, fb, fc, fd, fe, ff, fg, fh, fi, lK, cI, lL, bb, fj, fk int32
	var lM, lN, lO, fl, cJ, fm, fn, fo, lP, cK, lQ, bc, fp, fq, lR, lS int32
	var lT, cL, fr, fs, lU, cM, lV, bd, ft, fu, lW, lX, lY, fv, cN, U int32
	var lZ, l3, bK, bL, fw, fx, fy, fz, be, aE, fA, fB, e, fC, fD, fE int32
	var fF, fG, cO, fH, fI, fJ, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var l8, fQ, l9, ma, mb, mc, aF, fR, fS, cP, fT, fU, md, fV, me, fW int32
	var mf, mg, A, fX, fY, mh, mi, bf, fZ, cQ, f0, f1, f2, cR, f3, f4 int32
	var f5, mj, mk, f6, f7, f8, cS, ml, f9, bM, cT, o, B, V, mm, mn int32
	var ga, mo, cU, gb, cV, gc, gd, cW, bN, cX, ge, mp, mq, mr, gf, gg int32
	var ms, gh, mt, gi, mu, mv, C, mw, bO, mx, bP, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, cY, ak, gj, gk, gl, mI, mJ, mK, bQ, gm, gn int32
	var gp, bR, gq, cZ, mL, mM, mN, gr, gs, mO, mP, mQ, D, gt, gu, gv int32
	var gw, c0, gx, mR, c1, mS, bg, gy, gz, mT, mU, mV, c2, W, aG, gA int32
	var mW, mX, bS, bT, gB, gC, gD, gE, bh, gF, aH, gG, c3, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, l, al, gP, gQ, gR, mY, gS, mZ, gT, m0, m1 int32
	var J, E, m2, gU, gV, am, m3, gW, gX, m4, m5, gY, s, m6, gZ, g0 int32
	var an, g1, g2, g3, bU, m7, ao, g4, m8, bV, c4, g5, g6, g7, g8, bi int32
	var aI, g9, ha, hb, bj, hc, hd, he, hf, hg, hh, hi, hj, hk, bW, m9 int32
	var c5, ap, na, hl, c6, hm, c7, hn, nb, aq, x, y, nc, ho, nd, hp int32
	var ne, nf, F, hq, ng, nh, bk, hr, c8, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, ni, hF, nj, hG, nk, bX, hH, hI, bY, hJ int32
	var hK, hL, aJ, aK, aL, aM, nl, hM, nm, nn, no, hN, np, nq, nr, ns int32
	var G, hO, hP, hQ, hR, nt, nu, nv, nw, nx, c9, hS, hT, ny, da, hU int32
	var bZ, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, b0, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, nz, nA, ii, nB, nC, nD, nE, aN int32
	var ij, ik, il, im, in, nF, nG, io, ip, X, nH, nI, b1, b2, iq, ir int32
	var is, it, bl, aO, iu, iv, db, iw, ix, iy, iz, iA, Y, nJ, nK, b3 int32
	var b4, iB, iC, iD, iE, bm, aP, iF, iG, dc, iH, iI, iJ, iK, iL, iM int32
	var dd, aQ, Z, nL, nM, b5, b6, iN, iO, iP, iQ, bn, aR, iR, iS, de int32
	var iT, iU, iV, iW, iX, iY, df, dg, iZ, i0, b7, i1, i2, i3, i4, i5 int32
	var i6, nN, i7, nO, i8, nP, nQ, nR, i9, nS, nT, nU, nV, aS, ja, jb int32
	var jc, jd, je, dh, aa, di, jf, jg, nW, jh, nX, ji, nY, nZ, t, ar int32
	var aT, jj, n0, dj, n1, bo, jk, jl, n2, n3, n4, jm, as, jn, jo, jp int32
	var jq, n5, dk, n6, bp, jr, js, n7, n8, n9, jt, at, ju, jv, jw, jx int32
	var jy, jz, jA, oa, jB, au, av, aw, b8, b9, ca, dl, jC, jD, u, v int32
	var w, p, cb, jE, jF, jG, jH, jI, O, P, ab, cc, jJ, jK, cd, jL int32
	var jM, jN, aU, aV, aW, aX, ob, jO, oc, od, oe, jP, of, og, oh, oi int32
	var H, jQ, jR, jS, jT, oj, ok, ol, om, on, dm, jU, jV, oo, dn, jW int32
	var ce, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb int32
	var kc, cf, kd, ke, kf, kg, kh, ki, kj, kk, op, oq, or, kl, os, ot int32
	var km, kn, ac, ad, do, f, g, h, i, j, cg, ko, kp, bq, br, bs int32
	var ch, bt, bu, ci, kq, kr, cj, ks, kt, ck, ku, kv, kw, dp, bv, bw int32
	var bx, by, bz, bA, kx, ky, ax, ay, az, aA, cl, kz, kA, kB, kC, kD int32
	var kE, kF, kG int32
	var kH int64
	_, _, _ = lr, lF, or
	bB = 0
	kI = m.G0
	b = kI - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq + 1
b2:
	k = m.Env.PySet_New(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto b3
	}
	cm = 0
	bq = l0
	br = bB
	bs = cm
	ch = 283
	bt = cm
	bu = cm
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ci == 0 {
		goto m
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kq {
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kr
	if kr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
m:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cj == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ck == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
o:
	kw = m.G1
	Fn13461(m, kw+14422, ch, kw+2597)
	a = m.M
	dp = 0
	if br == dp {
		ax = bq
		ay = bs
		az = bt
		aA = bu
		cl = dp
		goto p
	}
	bv = bq
	bw = br
	bx = bs
	by = bt
	bz = bu
	bA = dp
ay:
	kx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kx {
		ax = bv
		ay = bx
		az = by
		aA = bz
		cl = bA
		goto p
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ky
	if ky != 0 {
		ax = bv
		ay = bx
		az = by
		aA = bz
		cl = bA
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ax = bv
	ay = bx
	az = by
	aA = bz
	cl = bA
p:
	if az == 0 {
		goto q
	}
	kz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kz {
		goto q
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kA
	if kA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kB {
		goto r
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kC
	if kC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if ay == 0 {
		goto s
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kD {
		goto s
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kE
	if kE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	if ax == 0 {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kF {
		goto t
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kG
	if kG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	m.G0 = b + 48
	return cl
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dr {
		goto az
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ds
	if ds != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
az:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dt
	du = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[662])))
	cn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[663])))
	kK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cn, kK)
	a = m.M
	if aY == dt {
		goto b4
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dv + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	Q = aY
b6:
	kO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kP = m.G43
	if kO == kP {
		goto b7
	}
	aZ = Q
	aB = 0
	dC = b + 40
	dD = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	K = Fn13451(m, aZ, dC, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if aB == 0 {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		goto u
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	dG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dG {
		goto aA
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dH
	if dH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aA:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	L = 284
	if K == R {
		ac = R
		ad = L
		goto c
	}
	kQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[664])))
	ae = m.Env.X_PyType_Lookup(m, dI, dJ)
	a = m.M
	if ae == 0 {
		goto b9
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(kR)+136))
	if dK != 0 {
		goto ca
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		n = ae
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dL + 1
	n = ae
aB:
	kU = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[665])))
	af = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if af == 0 {
		goto cb
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cc
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dR + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	ag = af
	dS = dP
ce:
	kW = m.G43
	if dS == kW {
		goto cf
	}
	a0 = ag
	aC = 0
	dX = b + 40
	dY = -2147483648
cg:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	a1 = Fn13451(m, a0, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	if aC == dZ {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	if a1 == d4 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d5 {
		goto aD
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d6
	if d6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto aE
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	aD = b + 40
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cr = kX
ch:
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ah == 0 {
		goto ci
	}
	kY = m.G5
	if ah != kY {
		goto cj
	}
ci:
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if d9 != 0 {
		cr = d9
		goto ch
	}
	cs = 0
	S = cs
	q = cs
	r = cs
ck:
	ec = 0
	c = m.Env.PySet_New(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto cl
	}
	O = 0
	P = ec
	ab = 285
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc == 0 {
		goto x
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jJ {
		goto x
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jK
	if jK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
x:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cd == 0 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jL {
		goto y
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jM
	if jM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	jN = m.G1
	Fn13461(m, jN+14422, ab, jN+2597)
	a = m.M
	Fn13593(m, a2, b+20, b+24, b+28)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aX == 0 {
		goto z
	}
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(ob)+64))
	if jO != 0 {
		goto cm
	}
	oc = m.Env.PyObject_Call(m, n, aX, int32(0))
	a = m.M
	H = oc
aF:
	jQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jQ {
		goto aG
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jR
	if jR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	jS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jS {
		goto aH
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jT
	if jT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	if H == 0 {
		goto z
	}
	oj = m.G31
	if H == oj {
		goto aI
	}
	ok = m.G30
	if H == ok {
		goto aI
	}
	ol = m.G5
	if H != ol {
		goto cn
	}
aI:
	om = m.G31
	dm = base.B2i32(H == om)
co:
	jU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jU {
		goto aJ
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jV
	if jV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aJ:
	if dm < 0 {
		goto z
	}
	if dm != 0 {
		goto cp
	}
	oo = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, oo, aU, aV, aW)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
z:
	jW = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = S
	if ce == 0 {
		goto A
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jX {
		goto A
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jY
	if jY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jZ {
		goto B
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j0
	if j0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	j1 = 0
	if r == j1 {
		goto C
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j2 {
		goto C
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j3
	if j3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	f = O
	g = j1
	h = L
	i = P
	j = 0
a:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cg == 0 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
D:
	bq = k
	br = f
	bs = g
	ch = h
	bt = i
	bu = j
	goto l
c:
	do = 0
	f = do
	g = ac
	h = ad
	i = do
	j = do
	goto a
b4:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto aK
	}
	kL = m.G11
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, dw, kM)
	a = m.M
	if kN != 0 {
		goto cq
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	ac = dx
	ad = 284
	goto c
aK:
	co = Fn13464(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if co != 0 {
		Q = co
		goto b6
	}
	ac = 0
	ad = 284
	goto c
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b7:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dy + 1
cr:
	dz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dz + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto aL
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	aZ = bC
	aB = cp
	dC = b + 36
	dD = 2
	goto b8
ca:
	dM = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, ae, K, dI)
	a = m.M
	if dM == 0 {
		ac = R
		ad = L
		goto c
	}
	n = dM
	goto aB
b9:
	kS = m.G4
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetObject(m, kT, dJ)
	a = m.M
	ac = R
	ad = L
	goto c
w:
	km = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < km {
		ac = R
		ad = L
		goto c
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kn
	if kn != 0 {
		ac = R
		ad = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ac = R
	ad = L
	goto c
cb:
	os = m.G4
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	m.Env.PyErr_SetObject(m, ot, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto w
cc:
	bD = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, af, K, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	if bD == 0 {
		goto w
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ag = bD
	dS = kV
	goto ce
cf:
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dT {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dT + 1
ct:
	dU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dU {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dU + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto aM
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	a0 = bE
	aC = cq
	dX = b + 36
	dY = 1
	goto cg
cj:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea + 1
cv:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eb + 1
cw:
	kZ = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	S = ah
	q = ct
	r = kZ
	goto ck
cl:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k0 = m.G20
	if ed == k0 {
		goto cx
	}
	k1 = m.G21
	if ed != k1 {
		goto cy
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ee = 0
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		cv = ee
		ai = k
		bG = ee
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ef + 1
	eg = 0
	cv = eg
	ai = k
	bG = eg
aN:
	z = 0
	T = cv
aO:
	if bG != 0 {
		goto cz
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k4 = m.G20
	el = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if k3 != k4 {
		goto cA
	}
	if el <= T {
		goto aP
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(k5+T<<2)))
	em = *(*int32)(unsafe.Add(a, uint32(cw)))
	if em < 1073741824 {
		cy = cw
		eo = em
		goto aQ
	}
	cz = cw
aR:
	aa = cz
	di = T + 1
cB:
	if z == 0 {
		goto E
	}
	jf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jf {
		goto E
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jg
	if jg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	nW = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[666])))
	nX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if ji == 0 {
		goto cC
	}
	nY = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, aa, jh)
	a = m.M
	t = nY
cD:
	ar = 286
	aT = 0
	if t == aT {
		jB = ar
		goto aS
	}
	jj = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[662])))
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[667])))
	n1 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, n0, dj, n1)
	a = m.M
	if bo == 0 {
		goto cE
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jk {
		as = bo
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jk + 1
	as = bo
aT:
	jn = Fn13609(m, t, as)
	a = m.M
	if 0 <= jn {
		goto cF
	}
	au = t
	av = ar
	aw = as
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	b8 = aa
	b9 = av
	ca = aw
cG:
	dl = 0
	jC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if jC <= 1073741823 {
		goto cH
	}
	u = dl
	v = 0
	w = b9
	p = ca
b:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb == 0 {
		goto F
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jE {
		goto F
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jF
	if jF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jG
	if p == jG {
		goto G
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jH {
		goto G
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jI
	if jI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	O = v
	P = u
	ab = w
	goto d
cy:
	bF = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	eh = 0
	ei = 285
	if bF == 0 {
		ej = 0
		u = ej
		v = ej
		w = ei
		p = eh
		goto b
	}
	cu = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	if ek == cu {
		u = cu
		v = cu
		w = ei
		p = eh
		goto b
	}
	cv = -1
	ai = bF
	bG = ek
	goto aN
aS:
	au = 0
	av = jB
	aw = aT
	goto f
cI:
	jB = 285
	goto aS
H:
	u = d
	v = c
	w = 289
	p = dh
	goto b
I:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(df))) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = S
	if b7 == iZ {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i3 {
		goto K
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = i4
	if i4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i5 {
		goto L
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i6
	if i6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	nN = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[668])))
	nO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(nO)+64))
	if i8 != 0 {
		goto cJ
	}
	nP = m.Env.PyObject_Call(m, n, i7, int32(0))
	a = m.M
	aS = nP
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		goto aV
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	if aS != 0 {
		goto cK
	}
	jc = 0
	f = c
	g = jc
	h = L
	i = d
	j = jc
	goto a
aW:
	nL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nM = m.G43
	if nL == nM {
		goto cL
	}
	bn = Z
	aR = 0
	iR = -2147483646
	iS = aD
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	de = Fn13451(m, bn, iS, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = de
	if aR == 0 {
		goto M
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iT {
		goto M
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iU
	if iU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
M:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		goto aX
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aX:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iY
	if de == iY {
		dh = iV
		goto H
	}
	df = b + 28
	dg = de
	goto I
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = c
	P = d
	ab = aQ
	goto d
aY:
	eB = 0
	eC = Fn13609(m, l2, a4)
	a = m.M
	if eB <= eC {
		goto cN
	}
	u = d
	v = c
	w = 288
	p = eB
	goto b
cO:
	bH = 0
	eA = 285
	if z != 0 {
		b8 = z
		b9 = eA
		ca = bH
		goto cG
	}
	u = bH
	v = bH
	w = eA
	p = bH
	goto b
N:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < es {
		goto aZ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = et
	if et != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aZ:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	if z == eu {
		goto O
	}
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto O
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	d = m.Env.PyNumber_Subtract(m, k, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto cP
	}
	O = c
	P = d
	ab = 287
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto N
cz:
	ep = m.T0[bG].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if ep != 0 {
		aa = ep
		di = T
		goto cB
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == eq {
		goto N
	}
	k6 = m.G22
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = Fn13484(m, er, k7)
	a = m.M
	if k8 == 0 {
		goto cO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	*(*int32)(unsafe.Add(a, uint32(cy))) = eo + 1
	cz = cy
	goto aR
cA:
	if el <= T {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai+16+T<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < en {
		cz = cx
		goto aR
	}
	cy = cx
	eo = en
	goto aQ
cP:
	ex = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[662])))
	cB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[669])))
	la = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cB, la)
	a = m.M
	if a3 == 0 {
		goto cQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ey + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	a4 = a3
	goto aY
cQ:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto a0
	}
	lb = m.G11
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, ez, lc)
	a = m.M
	if ld != 0 {
		goto cS
	}
	aQ = 288
	goto g
a0:
	cC = Fn13464(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	if cC != 0 {
		a4 = cC
		goto aY
	}
	O = c
	P = d
	ab = 288
	goto d
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cN:
	eD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eD {
		goto a1
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eE
	if eE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eF
	if eC == eF {
		goto a2
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if le == 0 {
		goto a2
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[662])))
	cD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[670])))
	lg = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lf, cD, lg)
	a = m.M
	if a5 == eG {
		goto cT
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	Z = a5
	goto aW
a2:
	eL = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[662])))
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[671])))
	ll = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lk, cF, ll)
	a = m.M
	if a6 == 0 {
		goto cV
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	a7 = a6
cX:
	eO = 0
	eP = Fn13609(m, l2, a7)
	a = m.M
	if eO <= eP {
		goto cY
	}
	u = d
	v = c
	w = 290
	p = eO
	goto b
cT:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto a3
	}
	lh = m.G11
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eJ, li)
	a = m.M
	if lj != 0 {
		goto cZ
	}
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK
	dh = eK
	goto H
a3:
	cE = Fn13464(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	if cE != 0 {
		Z = cE
		goto aW
	}
	dh = 0
	goto H
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cV:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto a4
	}
	lm = m.G11
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, eN, ln)
	a = m.M
	if lo != 0 {
		goto c0
	}
	aQ = 290
	goto g
a4:
	cG = Fn13464(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if cG != 0 {
		a7 = cG
		goto cX
	}
	O = c
	P = d
	ab = 290
	goto d
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cY:
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto a5
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a5:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eS
	if eP == eS {
		goto P
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lp == 0 {
		goto P
	}
	eT = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[672])))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[673])))
	if eU < 1 {
		goto a6
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if lq != 16 {
		goto a6
	}
	eV = m.G1
	eW = eU + -1
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[673]))) = eW
	a8 = *(*int32)(unsafe.Add(a, uint32(eV+1015044+eW<<2)+1768))
	kH = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = kH
	*(*int64)(unsafe.Add(a, uint32(a8))) = kH
	lr = m.Env.PyObject_Init(m, a8, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	aj = a8
c1:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = c
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + 1
c2:
	lt = m.G2
	a9 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[674])))
	lv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[675])))
	lw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[676])))
	lx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[677])))
	ly = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[678])))
	N = Fn13611(m, lu, lt+8261, lv, aj, lw, lx, ly)
	a = m.M
	if N == 0 {
		ba = aj
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e2 {
		goto a7
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e3
	if e3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(N)+60)))
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+60)) = uint8(lA)
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	if lz == cH {
		goto c3
	}
	lB = m.G1
	lC = m.G25
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	m.Env.PyErr_SetString(m, lD, lB+62585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = d
	v = c
	w = 291
	p = cH
	goto b
a8:
	u = d
	v = c
	w = 295
	p = 0
	goto b
R:
	u = d
	v = c
	w = 293
	p = dd
	goto b
a9:
	nJ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nK = m.G43
	if nJ == nK {
		goto c4
	}
	bm = Y
	aP = 0
	iF = -2147483646
	iG = aD
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	dc = Fn13451(m, bm, iG, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	if aP == 0 {
		goto S
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iH {
		goto S
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iI
	if iI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iK {
		goto ba
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iL
	if iL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ba:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM
	if dc == iM {
		dd = iJ
		goto R
	}
	df = b + 20
	dg = dc
	goto I
c6:
	fm = m.Env.PyObject_Size(m, k)
	a = m.M
	if fm == -1 {
		goto a8
	}
	if fg != fm {
		goto c7
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[662])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[670])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cK, lQ)
	a = m.M
	if bc == fn {
		goto c8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fp + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	X = bc
da:
	nH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nI = m.G43
	if nH == nI {
		goto db
	}
	bl = X
	aO = 0
	iu = -2147483646
	iv = aD
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	db = Fn13451(m, bl, iv, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db
	if aO == 0 {
		goto T
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iw {
		goto T
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ix
	if ix != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iy {
		goto bb
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iz
	if iz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bb:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iA
	if db == iA {
		goto dd
	}
	df = b + 20
	dg = db
	goto I
de:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	fi = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[662])))
	cI = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[670])))
	lL = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lK, cI, lL)
	a = m.M
	if bb == fh {
		goto df
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	Y = bb
	goto a9
P:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fg != -1 {
		goto c6
	}
	goto a8
c3:
	lE = m.G5
	lF = Fn13477(m, N, lE, b+36)
	a = m.M
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+60)) = uint8(e7)
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	e8 = 291
	if I != 0 {
		goto dh
	}
	u = d
	v = c
	w = e8
	p = e7
	goto b
Q:
	bJ = 291
	e4 = m.G1
	Fn13461(m, e4+32762, bJ, e4+2597)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e5 {
		aQ = bJ
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e6
	if e6 != 0 {
		aQ = bJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aQ = bJ
	goto g
a6:
	ls = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	eX = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if eX != 0 {
		aj = eX
		goto c1
	}
	eY = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < eZ {
		ba = eY
		goto Q
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ + 1
	ba = e0
	goto Q
dh:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto bc
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	lG = m.G31
	if I == lG {
		goto bd
	}
	lH = m.G30
	if I == lH {
		goto bd
	}
	lI = m.G5
	if I != lI {
		goto di
	}
bd:
	lJ = m.G31
	fd = base.B2i32(I == lJ)
dj:
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		goto be
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if fd != 0 {
		goto de
	}
	goto P
di:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fb <= fc {
		fd = fc
		goto dj
	}
	u = d
	v = c
	w = e8
	p = fb
	goto b
df:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto bf
	}
	lM = m.G11
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, fk, lN)
	a = m.M
	if lO != 0 {
		goto dk
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl
	dd = fl
	goto R
bf:
	cJ = Fn13464(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	if cJ != 0 {
		Y = cJ
		goto a9
	}
	dd = 0
	goto R
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
c7:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fr
	fs = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[662])))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[679])))
	lV = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, lU, cM, lV)
	a = m.M
	if bd == fr {
		goto dl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	U = bd
dn:
	lZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l3 = m.G43
	if lZ == l3 {
		goto do
	}
	be = U
	aE = 0
	fA = -2147483646
	fB = aD
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	e = Fn13451(m, be, fB, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if aE == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
U:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto bg
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if e != 0 {
		goto dq
	}
	cO = fE
bh:
	u = d
	v = c
	w = 298
	p = cO
	goto b
c8:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bi
	}
	lR = m.G11
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fq, lS)
	a = m.M
	if lT != 0 {
		goto dr
	}
	aQ = 296
	goto g
bi:
	cL = Fn13464(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cL
	if cL != 0 {
		X = cL
		goto da
	}
	O = c
	P = d
	ab = 296
	goto d
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
dq:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fH
	if q == fH {
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if S == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[668])))
	l5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+64))
	if fP != 0 {
		goto ds
	}
	l6 = m.Env.PyObject_Call(m, n, fO, int32(0))
	a = m.M
	aF = l6
bj:
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		goto bk
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	cP = 0
	if aF == cP {
		f = c
		g = cP
		h = L
		i = d
		j = e
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fT {
		goto bl
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fU
	if fU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bl:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[680])))
	me = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto dt
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, e, fV)
	a = m.M
	A = mf
du:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	fX = 300
	if A == 0 {
		f = c
		g = cP
		h = fX
		i = d
		j = e
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fY + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	bf = m.Env.PyObject_VectorcallMethod(m, mi, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	fZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if fZ < 1073741824 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
Y:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR
	if bf == cR {
		f = c
		g = cR
		h = fX
		i = d
		j = e
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		goto bm
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f4
	if f4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mj = m.G20
	if f5 == mj {
		goto dx
	}
	mk = m.G21
	if f5 != mk {
		goto dy
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		bM = f6
		cT = f6
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f7 + 1
	f8 = 0
	bM = f8
	cT = f8
bn:
	o = 0
	B = cT
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bM != 0 {
		goto dz
	}
	mm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	mn = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if mm != mn {
		goto dA
	}
	if ga <= B {
		goto j
	}
	mo = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mo+B<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if gb < 1073741824 {
		gd = gb
		cW = cU
		goto bo
	}
	bN = cU
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	l = bN
	al = B + 1
dB:
	if o == 0 {
		goto Z
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		goto Z
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gQ
	if gQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gR
	mY = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[682])))
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gT == gR {
		goto dC
	}
	m0 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l, gS)
	a = m.M
	J = m0
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	E = 302
	if J != 0 {
		goto dE
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
dl:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto bq
	}
	lW = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, fu, lX)
	a = m.M
	if lY != 0 {
		goto dF
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	cO = fv
	goto bh
bq:
	cN = Fn13464(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	if cN != 0 {
		U = cN
		goto dn
	}
	cO = 0
	goto bh
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
do:
	bK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fw {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fw + 1
dG:
	fx = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fx {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fx + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto br
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	be = bL
	aE = bK
	fA = 3
	fB = b + 36
	goto dp
ds:
	l7 = m.G1
	l8 = m.Env.Py_EnterRecursiveCall(m, l7+19531)
	a = m.M
	if l8 != 0 {
		goto bs
	}
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, n, fO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fQ != 0 {
		aF = fQ
		goto bj
	}
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 != 0 {
		goto bs
	}
	ma = m.G1
	mb = m.G12
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+56327)
	a = m.M
bs:
	aF = 0
	goto bj
dt:
	mg = m.Env.PyObject_GetAttr(m, e, fV)
	a = m.M
	A = mg
	goto du
dw:
	cQ = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f1 = cQ
dJ:
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto Y
dI:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f0 {
		goto Y
	}
	f1 = f0
	goto dJ
dy:
	cS = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	if cS == 0 {
		bq = k
		br = c
		bs = 0
		ch = 301
		bt = d
		bu = e
		goto l
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ml)+112))
	if f9 != 0 {
		bM = f9
		cT = -1
		goto bn
	}
	f = c
	g = 0
	h = 301
	i = d
	j = e
	goto a
aa:
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	if io <= 1073741823 {
		goto dK
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
dL:
	nF = m.G4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	m.Env.PyErr_SetObject(m, nG, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto aa
j:
	gf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gf {
		goto bt
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gg
	if gg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	ms = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[683])))
	mt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gi == 0 {
		goto dM
	}
	mu = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, e, gh)
	a = m.M
	C = mu
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if C != 0 {
		goto dO
	}
	bq = k
	br = c
	bs = o
	ch = 305
	bt = d
	bu = e
	goto l
dz:
	cX = m.T0[bM].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	if cX != 0 {
		l = cX
		al = B
		goto dB
	}
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto j
	}
	mp = m.G22
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn13484(m, ge, mq)
	a = m.M
	if mr != 0 {
		goto dP
	}
	f = c
	g = o
	h = 301
	i = d
	j = e
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(cW))) = gd + 1
	bN = cW
	goto bp
dA:
	if ga <= B {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V+B<<2+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gc {
		bN = cV
		goto bp
	}
	gd = gc
	cW = cV
	goto bo
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
dM:
	mv = m.Env.PyObject_GetAttr(m, e, gh)
	a = m.M
	C = mv
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	mw = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[684])))
	if bO == 0 {
		goto dQ
	}
	mx = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[685])))
	switch bP + -128 {
	case 0:
		goto dR
	case 1:
		cY = bP
		goto ab
	case 2:
		goto dS
	default:
	}
	if bP != 8 {
		cY = bP
		goto ab
	}
	my = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	D = my
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if D != 0 {
		goto dT
	}
	f = c
	g = o
	h = 305
	i = d
	j = e
	goto a
dR:
	mQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, 1)
	a = m.M
	D = mQ
	goto e
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = c
	g = o
	h = 305
	i = d
	j = e
	goto a
ac:
	gp = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gq = b + 40
	cZ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[687])))
	if cZ != mL {
		goto dU
	}
	gr = 24
dV:
	gs = *(*int32)(unsafe.Add(a, uint32(bR+gr)))
	if gs == 0 {
		goto bv
	}
	mO = m.T0[gs].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, gq, -2147483646, 0)
	a = m.M
	D = mO
	goto e
ab:
	if cY&1 == 0 {
		goto ac
	}
	ak = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ak == 0 {
		goto bu
	}
	gj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gj {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gj + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = C
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[684])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[685]))))
	if mI&2 == 0 {
		goto dX
	}
	mJ = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, 0)
	a = m.M
	bQ = mJ
dY:
	gm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gm {
		D = bQ
		goto e
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gn
	if gn != 0 {
		D = bQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = bQ
	goto e
dQ:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[686])))
	if mB != 0 {
		goto ac
	}
	mC = m.G1
	mD = Fn13632(m, mC+1015220)
	a = m.M
	if mD < 0 {
		goto bu
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[684])))
	if mF == 0 {
		goto ac
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[685])))
	cY = mH
	goto ab
dS:
	mz = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b+32, 1, 0)
	a = m.M
	D = mz
	goto e
dX:
	mK = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	bQ = mK
	goto dY
bv:
	mP = m.Env.PyObject_VectorcallDict(m, bR, gq, int32(-2147483646), int32(0))
	a = m.M
	D = mP
	goto e
dU:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+85)))
	if mM&8 == 0 {
		goto bv
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cZ)+28))
	gr = mN
	goto dV
dT:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto bw
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto bx
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c0
	gx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[662])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[670])))
	mS = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mR, c1, mS)
	a = m.M
	if bg == c0 {
		goto dZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gy {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gy + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	W = bg
d1:
	aG = m.Env.PyNumber_Subtract(m, k, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	gA = 306
	if aG == 0 {
		f = c
		g = o
		h = gA
		i = d
		j = e
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mX = m.G43
	if mW == mX {
		goto d2
	}
	bh = W
	gF = -2147483646
	aH = 0
	gG = aD
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	c3 = Fn13451(m, bh, gG, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	if aH == 0 {
		goto ad
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gH {
		goto ad
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gI
	if gI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gJ {
		goto by
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gK
	if gK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto bz
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bz:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gN
	if c3 == gN {
		f = c
		g = o
		h = gA
		i = d
		j = e
		goto a
	}
	gO = 0
	Fn13432(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gO
	bv = k
	bw = c
	bx = o
	by = d
	bz = e
	bA = c3
	goto ay
dZ:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto bA
	}
	mT = m.G11
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, gz, mU)
	a = m.M
	if mV != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
d5:
	f = c
	g = o
	h = 306
	i = d
	j = e
	goto a
bA:
	c2 = Fn13464(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	if c2 != 0 {
		W = c2
		goto d1
	}
	goto d5
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
d2:
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gB + 1
d6:
	gC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gC {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gC + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	gD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gD {
		goto bB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gE
	if gE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bB:
	bh = bT
	gF = 3
	aH = bS
	gG = b + 36
	goto d3
dC:
	m1 = m.Env.PyObject_GetAttr(m, l, gS)
	a = m.M
	J = m1
	goto dD
dE:
	m2 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[664])))
	am = m.Env.X_PyType_Lookup(m, gU, gV)
	a = m.M
	if am == 0 {
		goto d8
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(m3)+136))
	if gW != 0 {
		goto d9
	}
	gX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gX {
		s = am
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gX + 1
	s = am
bC:
	m6 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[665])))
	an = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if an == 0 {
		goto dL
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+136))
	if g2 != 0 {
		goto ea
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = g3 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ao = an
	g4 = g1
ec:
	m8 = m.G43
	if g4 == m8 {
		goto ed
	}
	bi = ao
	aI = 0
	g9 = aD
	ha = -2147483648
ee:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	bj = Fn13451(m, bi, g9, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	if aI == hb {
		goto ae
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hc {
		goto ae
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hd
	if hd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ae:
	he = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < he {
		goto bD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hf
	if hf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bD:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hg
	if bj == hg {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hh {
		goto bE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hi
	if hi != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto bF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	c5 = m9
ef:
	ap = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ap == 0 {
		goto eg
	}
	na = m.G5
	if ap != na {
		goto eh
	}
eg:
	hl = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if hl != 0 {
		c5 = hl
		goto ef
	}
	c6 = 0
	aq = c6
	x = c6
	y = c6
ei:
	nc = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[688])))
	nd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if hp == 0 {
		goto ej
	}
	ne = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l, ho)
	a = m.M
	F = ne
ek:
	if F == 0 {
		goto el
	}
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hq + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	bk = m.Env.PyObject_VectorcallMethod(m, nh, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	hr = *(*int32)(unsafe.Add(a, uint32(F)))
	if hr < 1073741824 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
af:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hv
	if bk == hv {
		goto i
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto bG
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hx
	if hx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bG:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hy
	if y == hy {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if aq == 0 {
		goto ah
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hB {
		goto ah
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hC
	if hC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	if x == 0 {
		goto ai
	}
	hD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hD {
		goto ai
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hE
	if hE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	ni = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[668])))
	nj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nj)+64))
	if hG != 0 {
		goto eo
	}
	nk = m.Env.PyObject_Call(m, s, hF, int32(0))
	a = m.M
	aN = nk
bH:
	ij = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ij {
		goto bI
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ik
	if ik != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bI:
	if aN != 0 {
		goto ep
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
d9:
	gY = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, am, J, gU)
	a = m.M
	if gY != 0 {
		s = gY
		goto bC
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
d8:
	m4 = m.G4
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetObject(m, m5, gV)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ea:
	bU = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, an, J, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	if bU == 0 {
		goto aa
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ao = bU
	g4 = m7
	goto ec
ed:
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g5 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = g5 + 1
eq:
	g6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g6 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = g6 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	g7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g7 {
		goto bJ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g8
	if g8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bJ:
	bi = bV
	aI = c4
	g9 = b + 36
	ha = 1
	goto ee
eh:
	hm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hm {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hm + 1
es:
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hn + 1
et:
	nb = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	x = nb
	y = c7
	goto ei
ej:
	nf = m.Env.PyObject_GetAttr(m, l, ho)
	a = m.M
	F = nf
	goto ek
bK:
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
	o = l
	B = al
	goto h
eo:
	nz = m.G1
	nA = m.Env.Py_EnterRecursiveCall(m, nz+19531)
	a = m.M
	if nA != 0 {
		goto bL
	}
	ii = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, s, hF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ii != 0 {
		aN = ii
		goto bH
	}
	nB = m.Env.PyErr_Occurred(m)
	a = m.M
	if nB != 0 {
		goto bL
	}
	nC = m.G1
	nD = m.G12
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	m.Env.PyErr_SetString(m, nE, nC+56327)
	a = m.M
bL:
	aN = 0
	goto bH
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto aj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hJ {
		goto aj
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hK
	if hK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aj:
	hL = m.G1
	Fn13461(m, hL+14422, 303, hL+2597)
	a = m.M
	Fn13593(m, bW, b+20, b+16, b+24)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	aM = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aM == 0 {
		goto ak
	}
	nl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nl)+64))
	if hM != 0 {
		goto eu
	}
	nm = m.Env.PyObject_Call(m, s, aM, int32(0))
	a = m.M
	G = nm
bM:
	hO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hO {
		goto bN
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hP
	if hP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bN:
	hQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hQ {
		goto bO
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hR
	if hR != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bO:
	if G == 0 {
		goto ak
	}
	nt = m.G31
	if G == nt {
		goto bP
	}
	nu = m.G30
	if G == nu {
		goto bP
	}
	nv = m.G5
	if G != nv {
		goto ev
	}
bP:
	nw = m.G31
	c9 = base.B2i32(G == nw)
ew:
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hS {
		goto bQ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	if hT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bQ:
	if c9 < 0 {
		goto ak
	}
	if c9 != 0 {
		goto ex
	}
	ny = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, ny, aJ, aK, aL)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
ak:
	hU = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = aq
	if bZ == 0 {
		goto al
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hV {
		goto al
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hW
	if hW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
al:
	if y == 0 {
		goto am
	}
	hX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hX {
		goto am
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hY
	if hY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	if x != 0 {
		goto ey
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
el:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX == 0 {
		goto i
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hH {
		goto i
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hI
	if hI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto i
en:
	c8 = hr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ht = c8
eA:
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hu
	if hu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto af
ez:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs
	goto eA
ey:
	ig = *(*int32)(unsafe.Add(a, uint32(x)))
	if ig <= 1073741823 {
		goto eB
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ex:
	if aJ == 0 {
		goto an
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hZ {
		goto an
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h0
	if h0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h1
	if aK == h1 {
		goto ao
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h2 {
		goto ao
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h3
	if h3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h4
	if aL == h4 {
		goto ap
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h5 {
		goto ap
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h6
	if h6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ap:
	h7 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = aq
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h8
	if b0 == h8 {
		goto aq
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h9 {
		goto aq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ia
	if ia != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ib {
		goto ar
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ic
	if ic != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	if x == 0 {
		o = l
		B = al
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < id {
		o = l
		B = al
		goto h
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ie
	if ie != 0 {
		o = l
		B = al
		goto h
	}
	in = x
	goto bK
eu:
	nn = m.G1
	no = m.Env.Py_EnterRecursiveCall(m, nn+19531)
	a = m.M
	if no != 0 {
		goto bR
	}
	hN = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, s, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hN != 0 {
		G = hN
		goto bM
	}
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto bR
	}
	nq = m.G1
	nr = m.G12
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	m.Env.PyErr_SetString(m, ns, nq+56327)
	a = m.M
bR:
	G = 0
	goto bM
ev:
	nx = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	c9 = nx
	goto ew
eB:
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ih
	if ih != 0 {
		f = c
		g = l
		h = E
		i = d
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ep:
	il = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < il {
		o = l
		B = al
		goto h
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = im
	if im != 0 {
		o = l
		B = al
		goto h
	}
	in = aN
	goto bK
dK:
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ip
	if ip != 0 {
		f = c
		g = l
		h = E
		i = d
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
db:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iq {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iq + 1
eC:
	ir = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ir {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ir + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	is = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < is {
		goto bS
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = it
	if it != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bS:
	bl = b2
	aO = b1
	iu = 3
	iv = b + 36
	goto dc
dd:
	O = c
	P = d
	ab = 296
	goto d
c4:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iB {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iB + 1
eE:
	iC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iC {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = iC + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	iD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iD {
		goto bT
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iE
	if iE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bT:
	bm = b4
	aP = b3
	iF = 3
	iG = b + 36
	goto c5
cL:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iN {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = iN + 1
eG:
	iO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bU
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	bn = b6
	aR = b5
	iR = 3
	iS = b + 36
	goto cM
cJ:
	nQ = m.G1
	nR = m.Env.Py_EnterRecursiveCall(m, nQ+19531)
	a = m.M
	if nR != 0 {
		goto bV
	}
	i9 = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, n, i7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i9 != 0 {
		aS = i9
		goto aU
	}
	nS = m.Env.PyErr_Occurred(m)
	a = m.M
	if nS != 0 {
		goto bV
	}
	nT = m.G1
	nU = m.G12
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	m.Env.PyErr_SetString(m, nV, nT+56327)
	a = m.M
bV:
	aS = 0
	goto aU
cK:
	jd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jd {
		goto bW
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = je
	if je != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	bv = k
	bw = c
	bx = 0
	by = d
	bz = 0
	bA = dg
	goto ay
cC:
	nZ = m.Env.PyObject_GetAttr(m, aa, jh)
	a = m.M
	t = nZ
	goto cD
cE:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto eI
	}
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, jl, n3)
	a = m.M
	if n4 == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	jm = Fn13464(m, dj)
	a = m.M
	if jm == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	as = jm
	goto aT
cF:
	jo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jo {
		goto bX
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jp
	if jp != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bX:
	if jn != 0 {
		goto eJ
	}
	jq = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[662])))
	dk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[690])))
	n6 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, n5, dk, n6)
	a = m.M
	if bp == 0 {
		goto eK
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jr {
		at = bp
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jr + 1
	at = bp
bY:
	ju = Fn13609(m, t, at)
	a = m.M
	if 0 <= ju {
		goto eL
	}
	au = t
	av = ar
	aw = at
	goto f
k:
	oa = m.Env.PySet_Add(m, c, aa)
	a = m.M
	if oa == 0 {
		z = aa
		T = di
		goto aO
	}
	goto cI
eJ:
	jz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jz {
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jA
	if jA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto k
eK:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto eM
	}
	n7 = m.G11
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, js, n8)
	a = m.M
	if n9 == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	jt = Fn13464(m, dk)
	a = m.M
	if jt == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	at = jt
	goto bY
eL:
	jv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jv {
		goto bZ
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jw
	if jw != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bZ:
	jx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jx {
		goto b0
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jy
	if jy != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b0:
	if ju == 0 {
		z = aa
		T = di
		goto aO
	}
	goto k
cH:
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jD
	if jD != 0 {
		u = dl
		v = 0
		w = b9
		p = ca
		goto b
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	u = dl
	v = 0
	w = b9
	p = ca
	goto b
cp:
	if aU == 0 {
		goto as
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j4 {
		goto as
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j5
	if j5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j6
	if aV == j6 {
		goto at
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j7 {
		goto at
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = j8
	if j8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
at:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j9
	if aW == j9 {
		goto au
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ka {
		goto au
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kb
	if kb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = S
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kd
	if cf == kd {
		goto av
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ke {
		goto av
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kf
	if kf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	if q == 0 {
		goto aw
	}
	kg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kg {
		goto aw
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kh
	if kh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	if r == 0 {
		goto ax
	}
	ki = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ki {
		goto ax
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kj
	if kj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = kk + 37895
	op = m.G27
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, kk+11197, b)
	a = m.M
	kl = 0
	f = O
	g = kl
	h = 300
	i = P
	j = kl
	goto a
cm:
	od = m.G1
	oe = m.Env.Py_EnterRecursiveCall(m, od+19531)
	a = m.M
	if oe != 0 {
		goto b1
	}
	jP = m.T0[jO].(func(*base.Module, int32, int32, int32) int32)(m, n, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jP != 0 {
		H = jP
		goto aF
	}
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of != 0 {
		goto b1
	}
	og = m.G1
	oh = m.G12
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	m.Env.PyErr_SetString(m, oi, og+56327)
	a = m.M
b1:
	H = 0
	goto aF
cn:
	on = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	dm = on
	goto co
}
func Fn13676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, ge, b, c, gf, gg, bN, gh, gi, gj, gk, H, bO, gl, gm, gn int32
	var bP, ba, gp, gq, aC, bQ, bR, bS, bT, gr, V, bU, gs, gt, gu, gv int32
	var gw, gx, gy, bV, bW, bX, bY, W, bZ, gz, gA, gB, gC, gD, gE, gF int32
	var b0, b1, X, b2, gG, gH, gI, b3, gJ, gK, b4, b5, aD, gL, b6, l int32
	var b7, bb, s, gM, gN, b8, gO, bc, b9, bd, ca, cb, be, bf, cc, cd int32
	var gP, gQ, gR, ce, cf, cg, ch, ci, cj, aE, aF, ck, cl, Y, cm, cn int32
	var gS, gT, aG, co, cp, cq, cr, cs, gU, aH, ct, gV, gW, gX, cu, gY int32
	var gZ, C, g0, g1, bg, bh, cv, cw, cx, cy, cz, al, cA, Z, cB, g int32
	var cC, cD, cE, cF, h, cG, cH, aI, cI, cJ, g2, g3, g4, g5, cK, cL int32
	var cM, cN, cO, g6, o, cP, g7, g8, g9, cQ, cR, cS, cT, cU, i, cV int32
	var cW, cX, aJ, cY, cZ, ha, hb, hc, hd, c0, c1, bi, he, hf, hg, hh int32
	var hi, c2, c3, c4, hj, p, c5, hk, hl, hm, c6, aK, c7, hn, ho, hp int32
	var hq, c8, hr, c9, hs, ht, t, bj, hu, hv, da, hw, hx, hy, D, hz int32
	var bk, db, hA, hB, dc, I, dd, hC, hD, hE, hF, hG, de, df, dg, J int32
	var q, dh, di, dj, dk, hH, dl, hI, hJ, bl, dm, hK, hL, hM, hN, bm int32
	var dn, am, do, dp, dq, dr, hO, hP, aL, ds, dt, du, dv, dw, dx, hQ int32
	var dy, dz, hR, hS, hT, hU, dA, hV, aM, hW, r, dB, dC, hX, hY, hZ int32
	var dD, n, h0, E, dE, h1, h2, h3, h4, h5, dF, h6, dG, h7, h8, h9 int32
	var ia, K, dH, ib, ic, bn, bo, dI, dJ, dK, dL, an, dM, aa, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, aN, dV, dW, dX, dY, id, ie, ig, dZ, d int32
	var ih, F, d0, ii, ij, ik, il, im, d1, in, d2, io, ip, iq, ir, j int32
	var aO, L, d3, is, it, d4, iu, iv, iw, d5, ix, bp, iy, ao, d6, d7 int32
	var iz, iA, iB, d8, u, iC, d9, iD, ea, iE, iF, v, eb, ec, iG, iH int32
	var bq, br, ed, ee, ef, eg, ab, eh, ei, ap, ej, ac, ek, el, em, en int32
	var eo, iI, iJ, aq, bs, ep, eq, iK, iL, bt, bu, er, es, et, eu, ar int32
	var ev, ad, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aP, eG, eH, bv int32
	var ae, af, eI, bw, bx, by, bz, ag, ah, ai, eJ, eK, eL, eM, aQ, e int32
	var f, eN, eO, eP, eQ, eR, eS, eT, as, at, au, av, aw, eU, eV, eW int32
	var eX, eY, eZ, e0, N, O, P, aR, Q, R, S, T, G, aS, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, w, bA, iM int32
	var fg, fh, bB, fi, ax, fj, bC, fk, x, y, bD, iN, U, fl, iO, iP int32
	var iQ, fm, iR, iS, fn, fo, fp, aT, iT, fq, k, bE, aU, z, iU, iV int32
	var fr, iW, bF, fs, bG, ft, fu, bH, bI, fv, fw, iX, iY, iZ, fx, fy int32
	var fz, aV, fA, fB, fC, fD, fE, fF, aj, aW, aX, i0, i1, aY, fG, fH int32
	var fI, fJ, fK, fL, fM, aZ, a0, fN, fO, ak, fP, fQ, i2, i3, a1, fR int32
	var fS, fT, fU, fV, a2, a3, fW, a4, fX, fY, fZ, f0, f1, f2, a5, f3 int32
	var f4, f5, a6, f6, f7, f8, a7, f9, ga, bJ, bK, bL, ay, az, aA, gb int32
	var gc, A, B, bM, i4, gd, a8, a9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gn, gu, gB, gI, gX, g9, hi, hm, hp, hy, hE, hT, h3, ik, iw, iQ
	_ = i1
	aB = 0
	ge = m.G0
	b = ge - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aB
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gf {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		a9 = aB
	}
l:
	m.G0 = b + 272
	return a9
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13472(m, l0)
	a = m.M
	a9 = a8
	goto l
b:
	bM = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if i4 == bM {
		a8 = bM
		goto h
	}
	gd = m.G1
	Fn13618(m)
	a = m.M
	Fn13461(m, gd+34540, B, gd+2597)
	a = m.M
	a8 = bM
	goto h
m:
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		A = ay
		B = aA
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		A = ay
		B = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ay
	B = aA
	goto b
Z:
	if bK == 0 {
		A = bJ
		B = bL
		goto b
	}
	ay = bJ
	az = bK
	aA = bL
	goto m
i:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aS
	if N == aS {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if P == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	ff = *(*int32)(unsafe.Add(a, uint32(G)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ff)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(ff))) = bA
	if w == bA {
		goto a3
	}
	iM = m.G5
	if w != iM {
		goto a4
	}
a3:
	if w == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	fk = 0
	x = fk
	y = fk
	bD = bA
a5:
	Fn13593(m, G, b+268, b+264, b+260)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(iN)+24))
	if U != 0 {
		goto a6
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fl + 26900
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, fl+77819, b)
	a = m.M
	fV = 0
a7:
	a2 = fV
	a3 = 676
v:
	fW = *(*int32)(unsafe.Add(a, uint32(G)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bD
	if a4 == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		goto z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f4
	if f4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == f5 {
		goto A
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto A
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f8
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == f8 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bJ = G
	bK = a2
	bL = a3
	goto Z
aa:
	e0 = 0
	N = e0
	O = eU
	P = eV
	aR = eW
	Q = e0
	R = eX
	S = eY
	T = eZ
	goto i
f:
	eU = as
	eV = at
	eW = au
	eX = av
	eY = aw
	eZ = 0
	goto aa
ab:
	as = eQ
	at = eR
	au = eS
	av = 0
	aw = eT
	goto f
ac:
	eQ = eN
	eR = 0
	eS = eO
	eT = eP
	goto ab
a:
	eN = e
	eO = f
	eP = 0
	goto ac
ad:
	aQ = 0
	N = eJ
	O = eK
	P = aQ
	aR = eL
	Q = aQ
	R = aQ
	S = eM
	T = aQ
	goto i
c:
	eJ = ag
	eK = ah
	eL = ai
	eM = 0
	goto ad
C:
	N = p
	O = bw
	P = bx
	aR = bj
	Q = t
	R = by
	S = bz
	T = 0
	goto i
d:
	eI = 0
	bw = ae
	bx = eI
	by = eI
	bz = af
	goto C
D:
	e = 0
	f = bv
	goto a
E:
	e = 0
	f = 672
	goto a
F:
	e = 0
	f = 674
	goto a
g:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(gr)+24))
	if V != 0 {
		goto a8
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU + 26900
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, bU+77819, b+32)
	a = m.M
	e = 0
	f = 663
	goto a
a2:
	if l2 == 0 {
		goto F
	}
	goto g
a1:
	if l2 != 0 {
		goto g
	}
	goto E
a0:
	gg = m.G5
	if l2 == gg {
		goto a9
	}
	bN = 659
	if l2 == 0 {
		A = l1
		B = bN
		goto b
	}
	gh = m.G1
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+34698)
	a = m.M
	A = l1
	B = bN
	goto b
a9:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(gk)+24))
	if H == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO + 26900
		gl = m.G15
		gm = *(*int32)(unsafe.Add(a, uint32(gl)))
		gn = m.Env.PyErr_Format(m, gm, bO+77819, b+16)
		a = m.M
		e = 0
		f = 662
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bP + 1
ba:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ba
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
	aC = m.Env.PyObject_VectorcallMethod(m, gq, b+248, int32(-2147483647), ba)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto ae
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if aC == 0 {
		e = ba
		f = 662
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto g
a8:
	gv = m.G31
	if V == gv {
		goto af
	}
	gw = m.G30
	if V == gw {
		goto af
	}
	gx = m.G5
	if V != gx {
		goto bb
	}
af:
	gy = m.G31
	bX = base.B2i32(V == gy)
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 0 {
		goto bd
	}
	W = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if W != 0 {
		goto be
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ + 67561
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, bZ+77819, b+64)
	a = m.M
	e = 0
	f = 665
	goto a
bb:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if bV <= bW {
		bX = bW
		goto bc
	}
	e = bV
	f = 663
	goto a
ag:
	if cs == 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(gU)+16))
	if aH != 0 {
		goto bf
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct + 67369
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ct+77819, b+144)
	a = m.M
	e = 0
	f = 666
	goto a
bd:
	X = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	if X != 0 {
		goto bg
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2 + 26900
	gG = m.G15
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, b2+77819, b+48)
	a = m.M
	A = l1
	B = 676
	goto b
be:
	gC = m.G31
	if W == gC {
		goto ah
	}
	gD = m.G30
	if W == gD {
		goto ah
	}
	gE = m.G5
	if W != gE {
		goto bh
	}
ah:
	gF = m.G31
	cs = base.B2i32(W == gF)
	goto ag
bh:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if b0 <= b1 {
		cs = b1
		goto ag
	}
	e = b0
	f = 665
	goto a
bg:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gJ = m.G20
	if b3 == gJ {
		goto bi
	}
	gK = m.G21
	if b3 != gK {
		goto bj
	}
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		b5 = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
	b5 = 0
bk:
	l = X
	b7 = 0
	bb = b5
bl:
	s = b7
G:
	if bb != 0 {
		goto bm
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gN = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gM != gN {
		goto bn
	}
	if b8 <= s {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gO+s<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b9 < 1073741824 {
		cb = b9
		be = bc
		goto ai
	}
	bf = bc
aj:
	cj = bf
	aE = s + 1
bo:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	if aF == 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl
	if cl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
bp:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cn
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Y
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+248, int32(-2147483647), cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	if aG != 0 {
		goto bq
	}
	bJ = l1
	bK = l
	bL = 677
	goto Z
bj:
	aD = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if aD == 0 {
		A = l1
		B = 676
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if b6 != 0 {
		l = aD
		b7 = -1
		bb = b6
		goto bl
	}
	ay = l1
	az = aD
	aA = 676
	goto m
j:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		a8 = cg
		goto h
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	a8 = ci
	goto h
bm:
	cc = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if cc != 0 {
		cj = cc
		aE = s
		goto bo
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto j
	}
	gP = m.G22
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn13484(m, cd, gQ)
	a = m.M
	if gR != 0 {
		goto br
	}
	ay = l1
	az = l
	aA = 676
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
	bf = be
	goto aj
bn:
	if b8 <= s {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+16+s<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		bf = bd
		goto aj
	}
	cb = ca
	be = bd
	goto ai
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bq:
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cq {
		s = aE
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	if cr != 0 {
		s = aE
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aE
	goto G
e:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(hQ)+32))
	if dy != 0 {
		goto bs
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz + 6279
	hR = m.G15
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, dz+77819, b+80)
	a = m.M
	e = 0
	f = 671
	goto a
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		C = aH
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	C = gZ
bt:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g1 = m.G43
	if g0 == g1 {
		goto bu
	}
	cz = b + 252
	al = C
	cA = -2147483648
	Z = 0
bv:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	g = Fn13451(m, al, cz, cA)
	a = m.M
	if Z == cB {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	h = 0
	cG = 666
	if g == h {
		e = h
		f = cG
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
bw:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if aI == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cI {
		goto J
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	g2 = m.G31
	if g == g2 {
		goto an
	}
	g3 = m.G30
	if g == g3 {
		goto an
	}
	g4 = m.G5
	if g != g4 {
		goto bx
	}
an:
	g5 = m.G31
	cM = base.B2i32(g == g5)
by:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	if cM == 0 {
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g6)+36))
	if o != 0 {
		goto bz
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP + 29216
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, cP+77819, b+160)
	a = m.M
	e = h
	f = 667
	goto a
bu:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
bA:
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cw + 1
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ap
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	cz = b + 248
	al = bg
	cA = 1
	Z = bh
	goto bv
bx:
	cK = 0
	cL = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cK <= cL {
		cM = cL
		goto by
	}
	eJ = g
	eK = 0
	eL = cG
	eM = cK
	goto ad
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	if cS == 0 {
		goto bD
	}
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cT != 0 {
		i = cT
		goto aq
	}
	cU = Fn13678(m)
	a = m.M
	if cU != 0 {
		i = cU
		goto aq
	}
	ag = o
	ah = h
	ai = 667
	goto c
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto as
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	if c2 == 0 {
		goto e
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(hj)+24))
	if p != 0 {
		goto bE
	}
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5 + 26900
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, c5+77819, b+192)
	a = m.M
	e = h
	f = 669
	goto a
bD:
	he = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = he
	hf = m.G1
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+34556, b+176)
	a = m.M
	ag = o
	ah = h
	ai = 667
	goto c
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto at
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if aJ == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	ha = m.G31
	if i == ha {
		goto au
	}
	hb = m.G30
	if i == hb {
		goto au
	}
	hc = m.G5
	if i != hc {
		goto bG
	}
au:
	hd = m.G31
	c2 = base.B2i32(i == hd)
	goto ar
bG:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto ar
	}
	bi = 0
	eU = bi
	eV = bi
	eW = 667
	eX = bi
	eY = c0
	eZ = i
	goto aa
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c6 + 1
bH:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK == 0 {
		c7 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = c7 + 34321
		hn = m.G27
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		hp = m.Env.PyErr_Format(m, ho, c7+11197, b+208)
		a = m.M
		ag = p
		ah = h
		ai = 669
		goto c
	}
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[693])))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if c9 == 0 {
		goto bI
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, aK, c8)
	a = m.M
	t = hs
bJ:
	bj = 669
	if t == 0 {
		ag = p
		ah = h
		ai = bj
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	if hv != 0 {
		goto bK
	}
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = da + 52275
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, da+77819, b+224)
	a = m.M
	ae = h
	af = 0
	goto d
bI:
	ht = m.Env.PyObject_GetAttr(m, aK, c8)
	a = m.M
	t = ht
	goto bJ
bK:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		ae = h
		af = 0
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < db {
		dc = bk
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = db + 1
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	dc = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dc
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto bM
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd + 26727
	hC = m.G27
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, dd+11197, b+240)
	a = m.M
bN:
	dg = 0
	bw = h
	bx = dg
	by = D
	bz = dg
	goto C
L:
	q = m.Env.PyNumber_Add(m, D, J)
	a = m.M
	if q != 0 {
		goto bO
	}
	bw = h
	bx = J
	by = D
	bz = 0
	goto C
bM:
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hG = m.G21
	if hF != hG {
		goto bP
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		J = I
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = de + 1
	J = I
	goto L
bP:
	df = m.Env.PySequence_Tuple(m, I)
	a = m.M
	if df != 0 {
		J = df
		goto L
	}
	goto bN
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dh {
		goto av
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = di
	if di != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if dl == 0 {
		goto bQ
	}
	hI = m.G1
	hJ = m.Env.Py_EnterRecursiveCall(m, hI+19531)
	a = m.M
	if hJ != 0 {
		ae = h
		af = q
		goto d
	}
	bl = 0
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bl)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		am = dm
		goto ax
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK != 0 {
		ae = bl
		af = q
		goto d
	}
	hL = m.G1
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	m.Env.PyErr_SetString(m, hN, hL+56327)
	a = m.M
	ae = bl
	af = q
	goto d
ax:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto az
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = am
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[694])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	aL = m.Env.PyObject_VectorcallMethod(m, hP, b+248, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aA
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aB:
	if aL == 0 {
		bv = bj
		goto D
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
bQ:
	bm = 0
	dn = m.Env.PyObject_Call(m, t, q, bm)
	a = m.M
	if dn == bm {
		ae = bm
		af = q
		goto d
	}
	am = dn
	goto ax
bs:
	hU = m.G5
	dA = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[662])))
	aM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[695])))
	hW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, hV, aM, hW)
	a = m.M
	if dy != hU {
		goto bR
	}
	if r == 0 {
		goto bS
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		n = r
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
	n = r
aC:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h0)+24))
	if E != 0 {
		goto bT
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE + 26900
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, dE+77819, b+96)
	a = m.M
	ag = n
	ah = 0
	ai = 672
	goto c
bR:
	if r == 0 {
		goto bU
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		d = r
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dX + 1
	d = r
aD:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ih)+24))
	if F != 0 {
		goto bV
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d0 + 26900
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d0+77819, b+112)
	a = m.M
	eN = 0
	eO = 674
	eP = d
	goto ac
bS:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bW
	}
	hX = m.G11
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dC, hY)
	a = m.M
	if hZ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dD = Fn13464(m, aM)
	a = m.M
	if dD == 0 {
		goto E
	}
	n = dD
	goto aC
bT:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h5 = m.G20
	if h4 != h5 {
		goto bX
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dF <= h6>>1 {
		goto bY
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dG
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+dG<<2)))
	K = h8
aE:
	dH = 672
	if K != 0 {
		goto bZ
	}
	ag = n
	ah = 0
	ai = dH
	goto c
bX:
	ia = Fn13627(m, E)
	a = m.M
	K = ia
	goto aE
bY:
	h9 = Fn13626(m, E)
	a = m.M
	K = h9
	goto aE
bZ:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G43
	if ib == ic {
		goto b0
	}
	an = n
	dM = b + 252
	aa = 0
	dN = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	dO = Fn13451(m, an, dM, dN)
	a = m.M
	if aa == 0 {
		goto M
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto aG
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dU
	if dU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	if dO == 0 {
		bv = dH
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a9 = dO
	goto l
b0:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dI + 1
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	an = bn
	dM = b + 248
	aa = bo
	dN = 2
	goto b1
bU:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto b4
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dY, ie)
	a = m.M
	if ig == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dZ = Fn13464(m, aM)
	a = m.M
	if dZ == 0 {
		goto F
	}
	d = dZ
	goto aD
bV:
	il = *(*int32)(unsafe.Add(a, uint32(F)+4))
	im = m.G20
	if il != im {
		goto b5
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	in = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if d1 <= in>>1 {
		goto b6
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d2
	io = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(io+d2<<2)))
	j = ip
aI:
	aO = 0
	L = 674
	if j != 0 {
		goto b7
	}
	d3 = 0
	as = d3
	at = d3
	au = L
	av = aO
	aw = d
	goto f
b5:
	ir = Fn13627(m, F)
	a = m.M
	j = ir
	goto aI
b6:
	iq = Fn13626(m, F)
	a = m.M
	j = iq
	goto aI
b7:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	it = *(*int32)(unsafe.Add(a, uint32(is)+12))
	if it == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4 + 79874
		iu = m.G15
		iv = *(*int32)(unsafe.Add(a, uint32(iu)))
		iw = m.Env.PyErr_Format(m, iv, d4+77819, b+128)
		a = m.M
		as = 0
		at = j
		au = L
		av = aO
		aw = d
		goto f
	}
	d5 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[662])))
	bp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[696])))
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ix, bp, iy)
	a = m.M
	if ao == 0 {
		goto b8
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		u = ao
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6 + 1
	u = ao
aJ:
	iC = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[697])))
	iD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ea == 0 {
		goto b9
	}
	iE = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, u, d9)
	a = m.M
	v = iE
ca:
	if v != 0 {
		goto cb
	}
	as = u
	at = j
	au = L
	av = aO
	aw = d
	goto f
aK:
	as = 0
	at = j
	au = L
	av = aO
	aw = d
	goto f
b8:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto cc
	}
	iz = m.G11
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, d7, iA)
	a = m.M
	if iB == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d8 = Fn13464(m, bp)
	a = m.M
	if d8 == 0 {
		goto aK
	}
	u = d8
	goto aJ
b9:
	iF = m.Env.PyObject_GetAttr(m, u, d9)
	a = m.M
	v = iF
	goto ca
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	iG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iH = m.G43
	if iG == iH {
		goto cd
	}
	ab = 0
	eh = b + 252
	ei = -2147483648
	ap = v
ce:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = Fn13451(m, ap, eh, ei)
	a = m.M
	if ab == ej {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < em {
		goto aM
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = en
	if en != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	eo = 0
	if ac != 0 {
		goto cf
	}
	eQ = eo
	eR = j
	eS = L
	eT = d
	goto ab
cd:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ed + 1
cg:
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee + 1
ch:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto aN
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	ab = br
	eh = b + 248
	ei = 1
	ap = bq
	goto ce
cf:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	aq = Fn13639(m, iJ, ac)
	a = m.M
	if aq == 0 {
		bs = 0
		N = bs
		O = eo
		P = j
		aR = L
		Q = ac
		R = bs
		S = d
		T = bs
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ep {
		goto aO
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq
	if eq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iL = m.G43
	if iK == iL {
		goto ci
	}
	ar = d
	ev = b + 252
	ad = 0
	ew = -2147483646
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	ex = Fn13451(m, ar, ev, ew)
	a = m.M
	if ad == 0 {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto aP
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto aQ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto aR
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	if ex == 0 {
		bv = L
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a9 = ex
	goto l
ci:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er + 1
ck:
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < es {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = es + 1
cl:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	ar = bt
	ev = b + 248
	ad = bu
	ew = 3
	goto cj
a4:
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fi + 1
cm:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ax != 0 {
		goto cn
	}
	bC = 0
aT:
	x = bC
	y = bB
	bD = w
	goto a5
cn:
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fj {
		bC = ax
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj + 1
	bC = ax
	goto aT
a6:
	fm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iR = m.G20
	if fm == iR {
		goto co
	}
	iS = m.G21
	if fm != iS {
		goto cp
	}
co:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if fn <= 1073741823 {
		goto cq
	}
	k = U
	bE = 0
	aU = 0
aU:
	z = bE
R:
	if aU != 0 {
		goto cr
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iU != iV {
		goto cs
	}
	if fr <= z {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(iW+z<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fs < 1073741824 {
		fu = fs
		bH = bF
		goto aV
	}
	bI = bF
aW:
	fM = bI
	aZ = z + 1
ct:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fM
	if a0 == 0 {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto S
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fO
	if fO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
S:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fP + 1
cu:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fQ
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
	a1 = m.Env.PyObject_VectorcallMethod(m, i3, b+248, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fR {
		goto aX
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fS
	if fS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	if a1 != 0 {
		goto cv
	}
	a2 = k
	a3 = 677
	goto v
cp:
	fp = 676
	aT = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aT != 0 {
		goto cw
	}
	a2 = 0
	a3 = fp
	goto v
cq:
	*(*int32)(unsafe.Add(a, uint32(U))) = fn + 1
	fo = 0
	k = U
	bE = fo
	aU = fo
	goto aU
cw:
	iT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	if fq == 0 {
		a2 = aT
		a3 = fp
		goto v
	}
	k = aT
	bE = -1
	aU = fq
	goto aU
k:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bD
	if aV == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto V
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aX == 0 {
		goto aZ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if i0 == aj {
		goto aZ
	}
	i1 = m.Env.PyException_SetTraceback(m, aX, aj)
	a = m.M
aZ:
	aY = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aX
	if aY == 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	if aW == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
X:
	if aj == 0 {
		goto Y
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	A = G
	B = aR
	goto b
cr:
	fv = m.T0[aU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if fv != 0 {
		fM = fv
		aZ = z
		goto ct
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto k
	}
	iX = m.G22
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = Fn13484(m, fw, iY)
	a = m.M
	if iZ == 0 {
		fV = k
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(bH))) = fu + 1
	bI = bH
	goto aW
cs:
	if fr <= z {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+16+z<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ft {
		bI = bG
		goto aW
	}
	fu = ft
	bH = bG
	goto aV
cv:
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		z = aZ
		goto R
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fU
	if fU != 0 {
		z = aZ
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	z = aZ
	goto R
}
