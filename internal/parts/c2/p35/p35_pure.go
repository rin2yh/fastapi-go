//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p34"
	"unsafe"
)

func Fn3360(m *base.Module) int32 {
	a := m.M
	var dK, b, by, c, a6, dL, dM, dN, dO, dP, bz, ao, dQ, dR, dS, dT int32
	var dU, dV, bA, ap, dW, dX, dY, dZ, d0, d1, bB, a7, d2, d3, d4, d5 int32
	var d6, bC, a8, d7, d8, d9, ea, eb, bD, t, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, bE, aq, el, em, en, eo, ep, eq, bF, H, er, es, et int32
	var eu, ev, ew, ex, ey, bG, T, ez, eA, eB, eC, eD, eE, bH, U, eF int32
	var eG, eH, eI, eJ, eK, eL, bI, V, eM, eN, eO, eP, eQ, eR, eS, bJ int32
	var ar, eT, eU, eV, eW, eX, eY, bK, u, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, bL, W, e8, e9, fa, fb, fc, fd, fe, bM, X, ff, fg, fh int32
	var fi, fj, fk, fl, bN, n, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var bO, Y, fw, fx, fy, fz, fA, fB, fC, bP, a9, fD, fE, fF, fG, fH int32
	var bQ, Z, fI, fJ, fK, fL, fM, fN, fO, bR, v, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, bS, ba, fY, fZ, f0, f1, f2, bT, as, f3, f4, f5 int32
	var f6, f7, f8, bU, aa, f9, ga, gb, gc, gd, ge, gf, bV, at, gg, gh int32
	var gi, gj, gk, gl, bW, au, gm, gn, gp, gq, gr, gs, bX, f, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bY, av, gI int32
	var gJ, gK, gL, gM, gN, bZ, aw, gO, gP, gQ, gR, gS, gT, b0, d, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, b1, ax, hc, hd, he, hf, hg, hh, b2, ay, hi, hj, hk, hl, hm int32
	var hn, b3, I, ho, hp, hq, hr, hs, ht, hu, hv, b4, az, hw, hx, hy int32
	var hz, hA, hB, b5, ab, hC, hD, hE, hF, hG, hH, hI, b6, aA, hJ, hK int32
	var hL, hM, hN, hO, b7, ac, hP, hQ, hR, hS, hT, hU, hV, b8, aB, hW int32
	var hX, hY, hZ, h0, h1, b9, w, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ca, x, ib, ic, id, ie, ig, ih, ii, ij, ik, cb, g, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, cc, aC, iz, iA, iB int32
	var iC, iD, iE, cd, h, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, ce, aD, iS, iT, iU, iV, iW, iX, cf, i, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, cg, k, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, ch, o, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, ci, e, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, cj, y, jN, jO, jP, jQ, jR, jS, jT, jU, ck int32
	var aE, jV, jW, jX, jY, jZ, j0, cl, p, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, cm, z, kb, kc, kd, ke, kf, kg, kh, ki, kj, cn, aF int32
	var kk, kl, km, kn, ko, kp, co, aG, kq, kr, ks, kt, ku, kv, cp, aH int32
	var kw, kx, ky, kz, kA, kB, cq, aI, kC, kD, kE, kF, kG, kH, cr, aJ int32
	var kI, kJ, kK, kL, kM, kN, cs, aK, kO, kP, kQ, kR, kS, kT, ct, bb int32
	var kU, kV, kW, kX, kY, cu, bc, kZ, k0, k1, k2, k3, cv, bd, k4, k5 int32
	var k6, k7, k8, cw, ad, k9, la, lb, lc, ld, le, lf, cx, be, lg, lh int32
	var li, lj, lk, cy, bf, ll, lm, ln, lo, lp, cz, bg, lq, lr, ls, lt int32
	var lu, cA, aL, lv, lw, lx, ly, lz, lA, cB, ae, lB, lC, lD, lE, lF int32
	var lG, lH, cC, af, lI, lJ, lK, lL, lM, lN, lO, cD, bh, lP, lQ, lR int32
	var lS, lT, cE, bi, lU, lV, lW, lX, lY, cF, aM, lZ, l0, l1, l2, l3 int32
	var l4, cG, aN, l5, l6, l7, l8, l9, ma, cH, ag, mb, mc, md, me, mf int32
	var mg, mh, cI, aO, mi, mj, mk, ml, mm, mn, cJ, bj, mo, mp, mq, mr int32
	var ms, cK, aP, mt, mu, mv, mw, mx, my, cL, aQ, mz, mA, mB, mC, mD int32
	var mE, cM, aR, mF, mG, mH, mI, mJ, mK, cN, A, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, cO, aS, mU, mV, mW, mX, mY, mZ, cP, ah, m0, m1 int32
	var m2, m3, m4, m5, m6, cQ, ai, m7, m8, m9, na, nb, nc, nd, cR, aT int32
	var ne, nf, ng, nh, ni, nj, cS, aU, nk, nl, nm, nn, no, np, cT, aV int32
	var nq, nr, ns, nt, nu, nv, cU, bk, nw, nx, ny, nz, nA, cV, bl, nB int32
	var nC, nD, nE, nF, cW, bm, nG, nH, nI, nJ, nK, cX, bn, nL, nM, nN int32
	var nO, nP, cY, bo, nQ, nR, nS, nT, nU, cZ, bp, nV, nW, nX, nY, nZ int32
	var c0, bq, n0, n1, n2, n3, n4, c1, aW, n5, n6, n7, n8, n9, oa, c2 int32
	var aX, ob, oc, od, oe, of, og, c3, J, oh, oi, oj, ok, ol, om, on int32
	var oo, c4, B, op, oq, or, os, ot, ou, ov, ow, ox, c5, K, oy, oz int32
	var oA, oB, oC, oD, oE, oF, c6, aj, oG, oH, oI, oJ, oK, oL, oM, c7 int32
	var L, oN, oO, oP, oQ, oR, oS, oT, oU, c8, C, oV, oW, oX, oY, oZ int32
	var o0, o1, o2, o3, c9, N, o4, o5, o6, o7, o8, o9, pa, pb, da, ak int32
	var pc, pd, pe, pf, pg, ph, pi, db, aY, pj, pk, pl, pm, pn, po, dc int32
	var aZ, pp, pq, pr, ps, pt, pu, dd, a0, pv, pw, px, py, pz, pA, de int32
	var O, pB, pC, pD, pE, pF, pG, pH, pI, df, P, pJ, pK, pL, pM, pN int32
	var pO, pP, pQ, dg, Q, pR, pS, pT, pU, pV, pW, pX, pY, dh, br, pZ int32
	var p0, p1, p2, p3, di, bs, p4, p5, p6, p7, p8, dj, bt, p9, qa, qb int32
	var qc, qd, dk, al, qe, qf, qg, qh, qi, qj, qk, dl, am, ql, qm, qn int32
	var qo, qp, qq, qr, dm, an, qs, qt, qu, qv, qw, qx, qy, dn, a1, qz int32
	var qA, qB, qC, qD, qE, do, a2, qF, qG, qH, qI, qJ, qK, dp, a3, qL int32
	var qM, qN, qO, qP, qQ, dq, a4, qR, qS, qT, qU, qV, qW, dr, R, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, ds, q, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, re, dt, D, rf, rg, rh, ri, rj, rk, rl, rm, rn, du, S int32
	var ro, rp, rq, rr, rs, rt, ru, rv, dv, E, rw, rx, ry, rz, rA, rB int32
	var rC, rD, rE, dw, j, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var rQ, dx, bu, rR, rS, rT, rU, rV, dy, a5, rW, rX, rY, rZ, r0, r1 int32
	var dz, F, r2, r3, r4, r5, r6, r7, r8, r9, sa, dA, r, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, dB, G, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, dC, s, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, dD, l int32
	var sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, dE, dF, dG, bw, dH int32
	var bx, dI, dJ, bv int32
	var sP, sQ, sR, sS int64
	dK = m.G0
	b = dK - 592
	m.G0 = b
	by = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bv = by
		goto b
	}
	a6 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	dO = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	bz = Fn3382(m, b+524, b+528, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5]))) = bz
	if bz == 0 {
		goto a
	}
	ao = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[9])))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	bA = Fn3382(m, b+520, b+528, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11]))) = bA
	if bA == 0 {
		goto a
	}
	ap = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	bB = Fn3382(m, b+516, b+528, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15]))) = bB
	if bB == 0 {
		goto a
	}
	a7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[17])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[18])))
	bC = Fn3382(m, b+512, b+528, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[19]))) = bC
	if bC == 0 {
		goto a
	}
	a8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	ea = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
	eb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	bD = Fn3382(m, b+508, b+528, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[23]))) = bD
	if bD == 0 {
		goto a
	}
	t = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	bE = Fn3382(m, b+504, b+528, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = bE
	if bE == 0 {
		goto a
	}
	aq = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	eq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	bF = Fn3382(m, b+500, b+528, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34]))) = bF
	if bF == 0 {
		goto a
	}
	H = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = er
	es = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = es
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	bG = Fn3382(m, b+496, b+528, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40]))) = bG
	if bG == 0 {
		goto a
	}
	T = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eA
	sP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sP
	eB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	eD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	eE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	bH = Fn3382(m, b+492, b+528, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45]))) = bH
	if bH == 0 {
		goto a
	}
	U = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	eK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	eL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	bI = Fn3382(m, b+488, b+528, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51]))) = bI
	if bI == 0 {
		goto a
	}
	V = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[53])))
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[54])))
	bJ = Fn3382(m, b+484, b+528, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55]))) = bJ
	if bJ == 0 {
		goto a
	}
	ar = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	eX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	eY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	bK = Fn3382(m, b+480, b+528, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59]))) = bK
	if bK == 0 {
		goto a
	}
	u = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	bL = Fn3382(m, b+476, b+528, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = bL
	if bL == 0 {
		goto a
	}
	W = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	fd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[70])))
	fe = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[71])))
	bM = Fn3382(m, b+472, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[72]))) = bM
	if bM == 0 {
		goto a
	}
	X = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	fk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	fl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[78])))
	bN = Fn3382(m, b+468, b+528, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79]))) = bN
	if bN == 0 {
		goto a
	}
	n = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	bO = Fn3382(m, b+464, b+528, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	fB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	bP = Fn3382(m, b+460, b+528, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93]))) = bP
	if bP == 0 {
		goto a
	}
	a9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	fG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	fH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[96])))
	bQ = Fn3382(m, b+456, b+528, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[97]))) = bQ
	if bQ == 0 {
		goto a
	}
	Z = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
	fO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[101])))
	bR = Fn3382(m, b+452, b+528, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102]))) = bR
	if bR == 0 {
		goto a
	}
	v = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	fW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	fX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	bS = Fn3382(m, b+448, b+528, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109]))) = bS
	if bS == 0 {
		goto a
	}
	ba = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[111])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	bT = Fn3382(m, b+444, b+528, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113]))) = bT
	if bT == 0 {
		goto a
	}
	as = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	f7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	bU = Fn3382(m, b+440, b+528, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[117]))) = bU
	if bU == 0 {
		goto a
	}
	aa = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[120])))
	gf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	bV = Fn3382(m, b+436, b+528, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[122]))) = bV
	if bV == 0 {
		goto a
	}
	at = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	gk = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[124])))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[125])))
	bW = Fn3382(m, b+432, b+528, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[126]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	bX = Fn3382(m, b+428, b+528, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[131]))) = bX
	if bX == 0 {
		goto a
	}
	f = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	bY = Fn3382(m, b+424, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	gM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143])))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	bZ = Fn3382(m, b+420, b+528, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[145]))) = bZ
	if bZ == 0 {
		goto a
	}
	aw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[147])))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[148])))
	b0 = Fn3382(m, b+416, b+528, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149]))) = b0
	if b0 == 0 {
		goto a
	}
	d = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	b1 = Fn3382(m, b+412, b+528, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))) = b1
	if b1 == 0 {
		goto a
	}
	ax = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	hg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[163])))
	hh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[164])))
	b2 = Fn3382(m, b+408, b+528, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[165]))) = b2
	if b2 == 0 {
		goto a
	}
	ay = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	hm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[167])))
	hn = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[168])))
	b3 = Fn3382(m, b+404, b+528, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[169]))) = b3
	if b3 == 0 {
		goto a
	}
	I = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	hu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	b4 = Fn3382(m, b+400, b+528, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174]))) = b4
	if b4 == 0 {
		goto a
	}
	az = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	hA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[176])))
	hB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[177])))
	b5 = Fn3382(m, b+396, b+528, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[178]))) = b5
	if b5 == 0 {
		goto a
	}
	ab = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	b6 = Fn3382(m, b+392, b+528, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[182]))) = b6
	if b6 == 0 {
		goto a
	}
	aA = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	hN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[184])))
	hO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[185])))
	b7 = Fn3382(m, b+388, b+528, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[186]))) = b7
	if b7 == 0 {
		goto a
	}
	ac = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[188])))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[189])))
	b8 = Fn3382(m, b+384, b+528, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[190]))) = b8
	if b8 == 0 {
		goto a
	}
	aB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[192])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[193])))
	b9 = Fn3382(m, b+380, b+528, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[194]))) = b9
	if b9 == 0 {
		goto a
	}
	w = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	ia = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	ca = Fn3382(m, b+376, b+528, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200]))) = ca
	if ca == 0 {
		goto a
	}
	x = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	cb = Fn3382(m, b+372, b+528, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205]))) = cb
	if cb == 0 {
		goto a
	}
	g = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = is
	it = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	ix = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	iy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	cc = Fn3382(m, b+368, b+528, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211]))) = cc
	if cc == 0 {
		goto a
	}
	aC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[214])))
	cd = Fn3382(m, b+364, b+528, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[215]))) = cd
	if cd == 0 {
		goto a
	}
	h = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	sQ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = sQ
	iO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	iQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	iR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	ce = Fn3382(m, b+360, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222]))) = ce
	if ce == 0 {
		goto a
	}
	aD = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[224])))
	iX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[225])))
	cf = Fn3382(m, b+356, b+528, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[226]))) = cf
	if cf == 0 {
		goto a
	}
	i = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	ja = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	cg = Fn3382(m, b+352, b+528, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232]))) = cg
	if cg == 0 {
		goto a
	}
	k = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	jj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	jk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	jl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jl
	ch = Fn3382(m, b+348, b+528, ji, jj, jk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237]))) = ch
	if ch == 0 {
		goto a
	}
	o = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ju = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	jv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	ci = Fn3382(m, b+344, b+528, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241]))) = ci
	if ci == 0 {
		goto a
	}
	e = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	jL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	cj = Fn3382(m, b+340, b+528, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248]))) = cj
	if cj == 0 {
		goto a
	}
	y = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jR
	sR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = base.I64_rotl(sR, int64(32))
	jS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	jT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	jU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	ck = Fn3382(m, b+336, b+528, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254]))) = ck
	if ck == 0 {
		goto a
	}
	aE = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[256])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[257])))
	cl = Fn3382(m, b+332, b+528, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[258]))) = cl
	if cl == 0 {
		goto a
	}
	p = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	j9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	ka = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	cm = Fn3382(m, b+328, b+528, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263]))) = cm
	if cm == 0 {
		goto a
	}
	z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	ki = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	kj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	cn = Fn3382(m, b+324, b+528, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[270]))) = cn
	if cn == 0 {
		goto a
	}
	aF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	ko = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[272])))
	kp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[273])))
	co = Fn3382(m, b+320, b+528, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[274]))) = co
	if co == 0 {
		goto a
	}
	aG = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	ku = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[276])))
	kv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[277])))
	cp = Fn3382(m, b+316, b+528, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[278]))) = cp
	if cp == 0 {
		goto a
	}
	aH = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	kA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281])))
	kB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[282])))
	cq = Fn3382(m, b+312, b+528, kz, kA, kB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[283]))) = cq
	if cq == 0 {
		goto a
	}
	aI = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	kG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[70])))
	kH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[285])))
	cr = Fn3382(m, b+308, b+528, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[286]))) = cr
	if cr == 0 {
		goto a
	}
	aJ = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	kM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[288])))
	kN = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[289])))
	cs = Fn3382(m, b+304, b+528, kL, kM, kN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[290]))) = cs
	if cs == 0 {
		goto a
	}
	aK = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[292])))
	kT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[293])))
	ct = Fn3382(m, b+300, b+528, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[294]))) = ct
	if ct == 0 {
		goto a
	}
	bb = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	kX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[296])))
	kY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[297])))
	cu = Fn3382(m, b+296, b+528, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[298]))) = cu
	if cu == 0 {
		goto a
	}
	bc = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[300])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[297])))
	cv = Fn3382(m, b+292, b+528, k1, k2, k3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[301]))) = cv
	if cv == 0 {
		goto a
	}
	bd = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[303])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[297])))
	cw = Fn3382(m, b+288, b+528, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[304]))) = cw
	if cw == 0 {
		goto a
	}
	ad = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	le = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[307])))
	lf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[308])))
	cx = Fn3382(m, b+284, b+528, ld, le, lf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[309]))) = cx
	if cx == 0 {
		goto a
	}
	be = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2])))
	lj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[311])))
	lk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[312])))
	cy = Fn3382(m, b+280, b+528, li, lj, lk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[313]))) = cy
	if cy == 0 {
		goto a
	}
	bf = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	lo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[315])))
	lp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[316])))
	cz = Fn3382(m, b+276, b+528, ln, lo, lp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[317]))) = cz
	if cz == 0 {
		goto a
	}
	bg = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	lt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[319])))
	lu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[312])))
	cA = Fn3382(m, b+272, b+528, ls, lt, lu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[320]))) = cA
	if cA == 0 {
		goto a
	}
	aL = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	lz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[322])))
	lA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[323])))
	cB = Fn3382(m, b+268, b+528, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[324]))) = cB
	if cB == 0 {
		goto a
	}
	ae = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	lG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[326])))
	lH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[327])))
	cC = Fn3382(m, b+264, b+528, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[328]))) = cC
	if cC == 0 {
		goto a
	}
	af = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	lN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[330])))
	lO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[331])))
	cD = Fn3382(m, b+260, b+528, lM, lN, lO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[332]))) = cD
	if cD == 0 {
		goto a
	}
	bh = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	lS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[334])))
	lT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[335])))
	cE = Fn3382(m, b+256, b+528, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[336]))) = cE
	if cE == 0 {
		goto a
	}
	bi = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	lX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[338])))
	lY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[312])))
	cF = Fn3382(m, b+252, b+528, lW, lX, lY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[339]))) = cF
	if cF == 0 {
		goto a
	}
	aM = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[341])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[342])))
	cG = Fn3382(m, b+248, b+528, l2, l3, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[343]))) = cG
	if cG == 0 {
		goto a
	}
	aN = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	l9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[345])))
	ma = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[346])))
	cH = Fn3382(m, b+244, b+528, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[347]))) = cH
	if cH == 0 {
		goto a
	}
	ag = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = md
	me = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	mg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[350])))
	mh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[351])))
	cI = Fn3382(m, b+240, b+528, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[352]))) = cI
	if cI == 0 {
		goto a
	}
	aO = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	mm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[354])))
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[355])))
	cJ = Fn3382(m, b+236, b+528, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[356]))) = cJ
	if cJ == 0 {
		goto a
	}
	bj = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	mr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[358])))
	ms = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[359])))
	cK = Fn3382(m, b+232, b+528, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[360]))) = cK
	if cK == 0 {
		goto a
	}
	aP = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[362])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[363])))
	cL = Fn3382(m, b+228, b+528, mw, mx, my, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[364]))) = cL
	if cL == 0 {
		goto a
	}
	aQ = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	mD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[366])))
	mE = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[363])))
	cM = Fn3382(m, b+224, b+528, mC, mD, mE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[367]))) = cM
	if cM == 0 {
		goto a
	}
	aR = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[369])))
	mK = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[355])))
	cN = Fn3382(m, b+220, b+528, mI, mJ, mK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[370]))) = cN
	if cN == 0 {
		goto a
	}
	A = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	mS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[372])))
	mT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[373])))
	cO = Fn3382(m, b+216, b+528, mR, mS, mT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[374]))) = cO
	if cO == 0 {
		goto a
	}
	aS = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	mY = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[376])))
	mZ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[377])))
	cP = Fn3382(m, b+212, b+528, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[378]))) = cP
	if cP == 0 {
		goto a
	}
	ah = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[380])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[381])))
	cQ = Fn3382(m, b+208, b+528, m4, m5, m6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[382]))) = cQ
	if cQ == 0 {
		goto a
	}
	ai = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	nc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[384])))
	nd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[385])))
	cR = Fn3382(m, b+204, b+528, nb, nc, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[386]))) = cR
	if cR == 0 {
		goto a
	}
	aT = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	ni = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[388])))
	nj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[389])))
	cS = Fn3382(m, b+200, b+528, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[390]))) = cS
	if cS == 0 {
		goto a
	}
	aU = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	no = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[392])))
	np = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[393])))
	cT = Fn3382(m, b+196, b+528, nn, no, np, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[394]))) = cT
	if cT == 0 {
		goto a
	}
	aV = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	nu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[396])))
	nv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[397])))
	cU = Fn3382(m, b+192, b+528, nt, nu, nv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[398]))) = cU
	if cU == 0 {
		goto a
	}
	bk = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	nz = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[400])))
	nA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[297])))
	cV = Fn3382(m, b+188, b+528, ny, nz, nA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[401]))) = cV
	if cV == 0 {
		goto a
	}
	bl = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	nE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[403])))
	nF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[404])))
	cW = Fn3382(m, b+184, b+528, nD, nE, nF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[405]))) = cW
	if cW == 0 {
		goto a
	}
	bm = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[407])))
	nK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[408])))
	cX = Fn3382(m, b+180, b+528, nI, nJ, nK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[409]))) = cX
	if cX == 0 {
		goto a
	}
	bn = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[411])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[412])))
	cY = Fn3382(m, b+176, b+528, nN, nO, nP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[413]))) = cY
	if cY == 0 {
		goto a
	}
	bo = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[415])))
	nU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[297])))
	cZ = Fn3382(m, b+172, b+528, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[416]))) = cZ
	if cZ == 0 {
		goto a
	}
	bp = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	nY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[418])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[297])))
	c0 = Fn3382(m, b+168, b+528, nX, nY, nZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[419]))) = c0
	if c0 == 0 {
		goto a
	}
	bq = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[421])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[422])))
	c1 = Fn3382(m, b+164, b+528, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[423]))) = c1
	if c1 == 0 {
		goto a
	}
	aW = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	n9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[425])))
	oa = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[426])))
	c2 = Fn3382(m, b+160, b+528, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[427]))) = c2
	if c2 == 0 {
		goto a
	}
	aX = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	of = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[429])))
	og = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[430])))
	c3 = Fn3382(m, b+156, b+528, oe, of, og, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[431]))) = c3
	if c3 == 0 {
		goto a
	}
	J = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	on = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[434])))
	oo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[435])))
	c4 = Fn3382(m, b+152, b+528, om, on, oo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[436]))) = c4
	if c4 == 0 {
		goto a
	}
	B = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = or
	os = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	ow = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[440])))
	ox = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[441])))
	c5 = Fn3382(m, b+148, b+528, ov, ow, ox, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[442]))) = c5
	if c5 == 0 {
		goto a
	}
	K = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	oE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[444])))
	oF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[445])))
	c6 = Fn3382(m, b+144, b+528, oD, oE, oF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[446]))) = c6
	if c6 == 0 {
		goto a
	}
	aj = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	oL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[448])))
	oM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[449])))
	c7 = Fn3382(m, b+140, b+528, oK, oL, oM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[450]))) = c7
	if c7 == 0 {
		goto a
	}
	L = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	oT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[452])))
	oU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[453])))
	c8 = Fn3382(m, b+136, b+528, oS, oT, oU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[454]))) = c8
	if c8 == 0 {
		goto a
	}
	C = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	o2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[456])))
	o3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[457])))
	c9 = Fn3382(m, b+132, b+528, o1, o2, o3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[458]))) = c9
	if c9 == 0 {
		goto a
	}
	N = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	pa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[460])))
	pb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[461])))
	da = Fn3382(m, b+128, b+528, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[462]))) = da
	if da == 0 {
		goto a
	}
	ak = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	ph = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[464])))
	pi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[465])))
	db = Fn3382(m, b+124, b+528, pg, ph, pi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[466]))) = db
	if db == 0 {
		goto a
	}
	aY = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	pn = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[468])))
	po = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[469])))
	dc = Fn3382(m, b+120, b+528, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[470]))) = dc
	if dc == 0 {
		goto a
	}
	aZ = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	pt = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[472])))
	pu = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[473])))
	dd = Fn3382(m, b+116, b+528, ps, pt, pu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[474]))) = dd
	if dd == 0 {
		goto a
	}
	a0 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = px
	py = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[2])))
	pz = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[476])))
	pA = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[473])))
	de = Fn3382(m, b+112, b+528, py, pz, pA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[477]))) = de
	if de == 0 {
		goto a
	}
	O = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	pH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[479])))
	pI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[480])))
	df = Fn3382(m, b+108, b+528, pG, pH, pI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[481]))) = df
	if df == 0 {
		goto a
	}
	P = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	pP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[483])))
	pQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[484])))
	dg = Fn3382(m, b+104, b+528, pO, pP, pQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[485]))) = dg
	if dg == 0 {
		goto a
	}
	Q = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	pX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[488])))
	pY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[489])))
	dh = Fn3382(m, b+100, b+528, pW, pX, pY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[490]))) = dh
	if dh == 0 {
		goto a
	}
	br = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	p2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[492])))
	p3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[493])))
	di = Fn3382(m, b+96, b+528, p1, p2, p3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[494]))) = di
	if di == 0 {
		goto a
	}
	bs = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[496])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	dj = Fn3382(m, b+92, b+528, p6, p7, p8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[497]))) = dj
	if dj == 0 {
		goto a
	}
	bt = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	qc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[499])))
	qd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[500])))
	dk = Fn3382(m, b+88, b+528, qb, qc, qd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[501]))) = dk
	if dk == 0 {
		goto a
	}
	al = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	qj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[504])))
	qk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[505])))
	dl = Fn3382(m, b+84, b+528, qi, qj, qk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[506]))) = dl
	if dl == 0 {
		goto a
	}
	am = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	qq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[508])))
	qr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[509])))
	dm = Fn3382(m, b+80, b+528, qp, qq, qr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[510]))) = dm
	if dm == 0 {
		goto a
	}
	an = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	qx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[512])))
	qy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[513])))
	dn = Fn3382(m, b+76, b+528, qw, qx, qy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[514]))) = dn
	if dn == 0 {
		goto a
	}
	a1 = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	qD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[516])))
	qE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[517])))
	do = Fn3382(m, b+72, b+528, qC, qD, qE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[518]))) = do
	if do == 0 {
		goto a
	}
	a2 = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	qJ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[520])))
	qK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[521])))
	dp = Fn3382(m, b+68, b+528, qI, qJ, qK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[522]))) = dp
	if dp == 0 {
		goto a
	}
	a3 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	qP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[524])))
	qQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[525])))
	dq = Fn3382(m, b+64, b+528, qO, qP, qQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[526]))) = dq
	if dq == 0 {
		goto a
	}
	a4 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	qV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[528])))
	qW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[529])))
	dr = Fn3382(m, b+60, b+528, qU, qV, qW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[530]))) = dr
	if dr == 0 {
		goto a
	}
	R = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q1
	q2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	q3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[533])))
	q4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[534])))
	ds = Fn3382(m, b+56, b+528, q2, q3, q4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[535]))) = ds
	if ds == 0 {
		goto a
	}
	q = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = q8
	q9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	rd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[540])))
	re = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[541])))
	dt = Fn3382(m, b+52, b+528, rc, rd, re, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[542]))) = dt
	if dt == 0 {
		goto a
	}
	D = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	rm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[545])))
	rn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[546])))
	du = Fn3382(m, b+48, b+528, rl, rm, rn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[547]))) = du
	if du == 0 {
		goto a
	}
	S = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rp
	rq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rr
	rs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	ru = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[549])))
	rv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[550])))
	dv = Fn3382(m, b+44, b+528, rt, ru, rv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[551]))) = dv
	if dv == 0 {
		goto a
	}
	E = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rx
	ry = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	rD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[555])))
	rE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[556])))
	dw = Fn3382(m, b+40, b+528, rC, rD, rE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[557]))) = dw
	if dw == 0 {
		goto a
	}
	j = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = rK
	sS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sS
	rL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	rP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[563])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[564])))
	dx = Fn3382(m, b+36, b+528, rO, rP, rQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[565]))) = dx
	if dx == 0 {
		goto a
	}
	bu = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2])))
	rU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[567])))
	rV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[568])))
	dy = Fn3382(m, b+32, b+528, rT, rU, rV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[569]))) = dy
	if dy == 0 {
		goto a
	}
	a5 = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	r0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[571])))
	r1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[572])))
	dz = Fn3382(m, b+28, b+528, rZ, r0, r1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[573]))) = dz
	if dz == 0 {
		goto a
	}
	F = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	r9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[575])))
	sa = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[576])))
	dA = Fn3382(m, b+24, b+528, r8, r9, sa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[577]))) = dA
	if dA == 0 {
		goto a
	}
	r = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	sj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[580])))
	sk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[581])))
	dB = Fn3382(m, b+20, b+528, si, sj, sk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[582]))) = dB
	if dB == 0 {
		goto a
	}
	G = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	ss = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[584])))
	st = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[585])))
	dC = Fn3382(m, b+16, b+528, sr, ss, st, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[586]))) = dC
	if dC == 0 {
		goto a
	}
	s = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	sC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[589])))
	sD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[590])))
	dD = Fn3382(m, b+12, b+528, sB, sC, sD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[591]))) = dD
	if dD == 0 {
		goto a
	}
	l = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sJ
	sK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = sK
	sL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	sM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[596])))
	sN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[597])))
	sO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sO
	dE = Fn3382(m, b+8, b+528, sL, sM, sN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[599]))) = dE
	if dE == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		bv = 0
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	bw = 0
	if dG == bw {
		dJ = bw
		goto c
	}
	bv = bw
b:
	m.G0 = b + 592
	return bv
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bv = dJ
	goto b
a:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		bv = by
		goto b
	}
	bx = -1
	dI = dH + bx
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		bv = bx
		goto b
	}
	dJ = bx
	goto c
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, nU, b, fN, cD, fO, nV, fP, fQ, bt, nW, nX, fR, fS, fT, fU int32
	var fV, fW, c, fX, fY, nY, cE, nZ, fZ, n0, f0, n1, n2, e, dO, f1 int32
	var n3, f2, dP, n4, f3, n5, n6, h, f4, ao, f5, f6, f7, n7, n8, n9 int32
	var f8, f9, oa, ob, oc, dQ, bu, od, oe, of, og, i, bv, oh, ga, oi int32
	var gb, oj, ok, K, gc, ol, om, on, oo, gd, ge, gf, gg, gh, a7, cF int32
	var gi, op, dR, oq, bw, gj, gk, or, os, ot, gl, dS, aD, ou, gm, ov int32
	var gn, ow, ox, F, bx, gp, dT, oy, oz, by, gq, dU, gr, gs, gt, gu int32
	var oA, oB, cG, dV, gv, gw, gx, gy, gz, a8, gA, gB, L, gC, gD, gE int32
	var gF, dW, gG, gH, bz, gI, oC, oD, gJ, gK, gL, gM, dX, oE, gN, oF int32
	var dY, cH, cI, gO, cJ, bA, N, aO, aE, oG, oH, gP, oI, dZ, gQ, d0 int32
	var gR, gS, d1, d2, gT, gU, oJ, oK, oL, gV, gW, gX, gY, gZ, oM, cK int32
	var g0, aF, g1, g2, g3, g4, oN, d3, oO, bB, g5, g6, oP, oQ, oR, g7 int32
	var O, oS, g8, oT, g9, oU, oV, ap, d4, d5, oW, ha, oX, hb, oY, oZ int32
	var aq, hc, hd, he, hf, hg, hh, o0, o1, o2, o3, s, hi, hj, hk, hl int32
	var hm, o4, o5, aP, hn, d6, ho, hp, hq, d7, bC, o6, d8, o7, d9, hr int32
	var hs, cL, ht, cM, cN, cO, bD, bE, bF, bG, bH, ea, hu, hv, r, hw int32
	var o8, hx, eb, o9, hy, pa, pb, P, hz, hA, pc, pd, ar, hB, ec, hC int32
	var hD, hE, cP, pe, hF, hG, aQ, pf, hH, hI, pg, ph, hJ, q, hK, pi int32
	var hL, hM, aR, hN, hO, hP, cQ, pj, aS, hQ, pk, cR, cS, hR, hS, hT int32
	var hU, bI, a9, hV, hW, hX, cT, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var aT, cU, pl, ed, aU, pm, h7, ee, h8, ef, h9, pn, aV, ac, ad, po int32
	var ia, eg, pp, ib, pq, pr, aW, ic, id, ps, j, ie, ba, pt, aG, ig int32
	var pu, pv, eh, ih, ii, ij, ik, il, im, in, bb, pw, px, ei, io, ip int32
	var iq, ir, bJ, is, it, iu, iv, iw, ix, iy, py, pz, cV, iz, iA, cW int32
	var iB, iC, iD, iE, pA, pB, ej, iF, iG, iH, aH, cX, iI, iJ, bK, cY int32
	var iK, iL, iM, ek, el, em, bc, pC, iN, pD, pE, pF, iO, pG, pH, pI int32
	var pJ, Q, iP, iQ, iR, iS, pK, pL, pM, pN, pO, en, iT, iU, pP, eo int32
	var iV, cZ, iW, iX, iY, iZ, bL, i0, i1, ep, f, pQ, i2, pR, i3, pS int32
	var pT, R, i4, pU, pV, pW, pX, i5, i6, i7, i8, i9, ja, c0, pY, pZ int32
	var as, c1, p0, jb, p1, jc, p2, p3, S, jd, eq, p4, p5, bM, je, er int32
	var jf, jg, jh, p6, p7, bd, be, ji, jj, es, et, jk, jl, bN, aX, c2 int32
	var c3, d, jm, jn, jo, jp, eu, c4, ev, p8, p9, aI, qa, qb, bO, bP int32
	var jq, jr, ew, ex, js, jt, aY, bQ, c5, c6, ae, ju, jv, qc, qd, qe int32
	var qf, jw, jx, jy, jz, jA, bR, qg, jB, ey, qh, jC, qi, qj, qk, ql int32
	var jD, jE, aZ, jF, qm, qn, jG, jH, jI, c7, qo, jJ, G, ez, c8, at int32
	var au, qp, qq, jK, qr, eA, jL, eB, jM, eC, jN, eD, jO, eE, jP, qs int32
	var qt, qu, jQ, jR, jS, aJ, bS, af, eF, qv, qw, jT, jU, jV, qx, jW int32
	var qy, jX, eG, ag, qz, eH, eI, jY, eJ, jZ, j0, qA, eK, j1, j2, eL int32
	var j3, eM, eN, bf, j4, a0, j5, j6, j7, j8, j9, ka, kb, qB, c9, qC int32
	var eO, kc, eP, eQ, eR, da, db, bg, bT, dc, qD, kd, aK, aL, qE, qF int32
	var ke, qG, eS, kf, eT, kg, eU, kh, eV, ki, ah, bU, kj, kk, kl, qH int32
	var eW, eX, qI, km, kn, ko, kp, dd, eY, eZ, kq, kr, qJ, qK, qL, bV int32
	var bW, e0, e1, e2, de, ks, kt, ku, bX, kv, kw, e3, qM, qN, av, kx int32
	var ky, qO, qP, qQ, bh, qR, qS, df, e4, kz, kA, kB, kC, bY, e5, kD int32
	var kE, a1, kF, kG, e6, kH, kI, dg, qT, qU, aM, qV, qW, bZ, b0, kJ int32
	var kK, e7, e8, kL, kM, a2, b1, dh, di, e9, kN, kO, kP, kQ, kR, b2 int32
	var kS, b3, H, dj, kT, kU, qX, kV, qY, kW, qZ, q0, aw, q1, kX, q2 int32
	var kY, q3, q4, bi, kZ, k0, k1, k2, q5, q6, fa, k3, q7, q8, T, U int32
	var V, dk, k4, dl, q9, ra, ai, k5, rb, rc, rd, re, k6, k7, k8, k9 int32
	var la, fb, rf, rg, ax, fc, lb, rh, ri, rj, rk, rl, dm, fd, lc, ld int32
	var le, lf, b4, fe, lg, lh, rm, b5, li, lj, ff, lk, ll, aj, rn, lm int32
	var ro, ln, rp, rq, W, lo, rr, rs, rt, ru, lp, lq, lr, ls, lt, lu int32
	var b6, lv, lw, rv, rw, rx, fg, dn, ry, rz, ak, rA, lx, rB, ly, rC int32
	var rD, X, lz, fh, rE, rF, b7, lA, fi, lB, lC, lD, rG, rH, bj, b8 int32
	var lE, lF, fj, fk, lG, lH, a3, b9, do, dp, ca, lI, lJ, lK, lL, rI int32
	var rJ, fl, fm, lM, lN, lO, lP, g, rK, rL, ay, az, lQ, lR, lS, lT int32
	var lU, lV, rM, rN, dq, fn, lW, lX, lY, lZ, l4, cb, fo, l5, rO, k int32
	var l6, l7, cc, l8, rP, rQ, l9, ma, cd, mb, rR, mc, fp, md, me, ce int32
	var rS, rT, rU, rV, fq, mf, mg, rW, rX, rY, cf, mh, fr, mi, fs, mj int32
	var mk, cg, ch, ml, mm, I, mn, mo, ft, rZ, fu, bk, ci, mp, mq, mr int32
	var ms, r0, mt, mu, r1, r2, r3, mv, r4, r5, mw, mx, my, mz, mA, al int32
	var am, mB, an, fv, fw, r6, r7, aA, mC, r8, r9, dr, fx, mD, mE, mF int32
	var mG, ds, cj, mH, mI, sa, a4, mJ, ck, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, sb, sc, sd, fy, fz, mV, se, dt, mW, mX, mY, mZ int32
	var m0, m1, bl, bm, bn, du, m2, m3, cl, Y, Z, aa, m4, fA, fB, fC int32
	var fD, fE, fF, fG, fH, m5, cm, cn, m6, dv, dw, m7, m8, m9, na, nb int32
	var dx, nc, nd, bo, bp, bq, a5, ab, a6, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, fI, fJ, fK, ne, aB, aC, fL, co, cp, cq, cr, cs, br, fM int32
	var nf, ng, nh, aN, dH, dI, dJ, J, l, t, n, u, o, v, p, w int32
	var x, y, z, A, B, C, D, E, dK, ni, nj, nk, nl, nm, nn, dL int32
	var no, np, nq, nr, dM, ns, nt, nu, nv, ct, cu, nw, cv, dN, cw, cx int32
	var cy, cz, cA, cB, cC, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int32
	var nT int64
	_, _, _, _, _, _, _, _ = nW, qQ, rj, rx, rV, rY, r3, sd
	bs = 0
	nU = m.G0
	b = nU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	fN = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[600])))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[601])))
	if fO < 1 {
		goto ar
	}
	nV = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	if nV != 16 {
		goto ar
	}
	fP = m.G1
	fQ = fO + -1
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[601]))) = fQ
	bt = *(*int32)(unsafe.Add(a, uint32(fP+940308+fQ<<2)+uint32(_consts[602])))
	nT = 0
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = nT
	*(*int64)(unsafe.Add(a, uint32(bt))) = nT
	nW = m.Env.PyObject_Init(m, bt, cD)
	a = m.M
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	c = bt
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fY {
		cE = l2
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fY + 1
	nY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = nY
cb:
	nZ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[603])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if f0 == 0 {
		goto cc
	}
	n1 = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, cE, fZ)
	a = m.M
	e = n1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	dO = 0
	f1 = 1344
	if e == dO {
		dH = dO
		dI = c
		dJ = f1
		goto i
	}
	n3 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[604])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if f3 == 0 {
		goto ce
	}
	n5 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, dP, f2)
	a = m.M
	h = n5
cf:
	if h == 0 {
		dH = dO
		dI = c
		dJ = f1
		goto i
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto cg
	}
	f5 = 0
	nf = f5
	ng = f4
	nh = f5
ch:
	aN = 0
	l = nf
	t = aN
	n = ng
	u = aN
	o = b
	v = aN
	p = nh
	w = c
	x = 1346
	y = e
	z = h
	A = aN
	B = aN
	C = aN
	D = aN
	E = aN
a:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if dK == 0 {
		goto r
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ni {
		goto r
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nj
	if nj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nk {
		goto s
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nl
	if nl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	nm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nm {
		goto t
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nn
	if nn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	dL = *(*int32)(unsafe.Add(a, uint32(o)+136))
	if dL == 0 {
		goto u
	}
	no = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < no {
		goto u
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = np
	if np != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	nq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nq {
		goto v
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nr
	if nr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if dM == 0 {
		goto w
	}
	ns = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ns {
		goto w
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nt
	if nt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
w:
	nu = m.G1
	Fn4944(m, nu+83166, x, nu+3579)
	a = m.M
	nv = 0
	ct = t
	cu = u
	nw = o
	cv = v
	dN = w
	cw = y
	cx = z
	cy = A
	cz = B
	cA = C
	cB = D
	cC = E
ci:
	if cw == 0 {
		goto x
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nx {
		goto x
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ny
	if ny != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	if cx == 0 {
		goto y
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < nz {
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = nA
	if nA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
y:
	if cy == 0 {
		goto z
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nB {
		goto z
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nC
	if nC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
z:
	if cv == 0 {
		goto A
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nD {
		goto A
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nE
	if nE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	if cA == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	if cB == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
C:
	if cz == 0 {
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nJ {
		goto D
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nK
	if nK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
D:
	if cC == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nL {
		goto E
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nM
	if nM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
E:
	if ct == 0 {
		goto F
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nN {
		goto F
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nO
	if nO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
F:
	if cu == 0 {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nP {
		goto G
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ
	if nQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
G:
	nR = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nR {
		goto as
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nS
	if nS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
as:
	m.G0 = nw + 144
	return nv
i:
	J = 0
	l = J
	t = J
	n = dH
	u = J
	o = b
	v = J
	p = J
	w = dI
	x = dJ
	y = J
	z = J
	A = J
	B = J
	C = J
	D = J
	E = J
	goto a
ar:
	nX = *(*int32)(unsafe.Add(a, uint32(cD)+152))
	fR = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, cD, 0)
	a = m.M
	if fR != 0 {
		c = fR
		goto b9
	}
	fS = 0
	fT = 1341
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		dH = fS
		dI = fU
		dJ = fT
		goto i
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	dH = fS
	dI = fW
	dJ = fT
	goto i
cc:
	n2 = m.Env.PyObject_GetAttr(m, cE, fZ)
	a = m.M
	e = n2
	goto cd
ce:
	n6 = m.Env.PyObject_GetAttr(m, dP, f2)
	a = m.M
	h = n6
	goto cf
cg:
	f6 = 0
	f7 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[605])))
	n8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[606])))
	n9 = m.Env.PyDict_SetItem(m, ao, n7, n8)
	a = m.M
	if n9 < f6 {
		fM = f6
		goto H
	}
	f8 = 0
	f9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[607])))
	ob = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[606])))
	oc = m.Env.PyDict_SetItem(m, ao, oa, ob)
	a = m.M
	if oc < f8 {
		fM = f8
		goto H
	}
	dQ = 0
	bu = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[608])))
	oe = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[609])))
	of = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[610])))
	og = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[611])))
	i = Fn4932(m, bu+808596, dQ, od, c, oe, of, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == dQ {
		fM = dQ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = ao
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
	if bv == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	oh = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[612])))
	oi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if gb == 0 {
		goto cj
	}
	oj = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, l3, ga)
	a = m.M
	K = oj
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	gc = 1351
	if K != 0 {
		goto cl
	}
	aB = 0
	aC = gc
d:
	fL = 0
	co = fL
	cp = aB
	cq = fL
	cr = fL
	cs = aC
j:
	br = 0
	l = co
	t = br
	n = cp
	u = cq
	o = b
	v = br
	p = cr
	w = c
	x = cs
	y = e
	z = h
	A = i
	B = br
	C = br
	D = br
	E = br
	goto a
H:
	nf = ao
	ng = fM
	nh = 0
	goto ch
cj:
	ok = m.Env.PyObject_GetAttr(m, l3, ga)
	a = m.M
	K = ok
	goto ck
cl:
	ol = m.G22
	if K == ol {
		goto at
	}
	om = m.G21
	if K == om {
		goto at
	}
	on = m.G5
	if K != on {
		goto cm
	}
at:
	oo = m.G22
	gf = base.B2i32(K == oo)
cn:
	gg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gg {
		goto au
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gh
	if gh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	a7 = 0
	cF = m.Env.PyList_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if gf == a7 {
		goto co
	}
	if cF != 0 {
		goto cp
	}
	aB = a7
	aC = 1352
	goto d
cm:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if ge < gd {
		aB = gd
		aC = gc
		goto d
	}
	gf = ge
	goto cn
J:
	ne = 0
	co = fI
	cp = fJ
	cq = ne
	cr = ne
	cs = fK
	goto j
av:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hw
	o8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[613])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if hy == hw {
		goto cq
	}
	pa = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, eb, hx)
	a = m.M
	P = pa
cr:
	hz = 1359
	if P != 0 {
		goto cs
	}
	ab = 0
c:
	a6 = 0
	dy = a6
	dz = a6
	dA = ab
	dB = a6
	dC = a6
	dD = hz
	dE = a6
	dF = a6
	dG = a6
K:
	l = dy
	t = dz
	n = dA
	u = dB
	o = b
	v = r
	p = dC
	w = c
	x = dD
	y = e
	z = h
	A = i
	B = dE
	C = 0
	D = dF
	E = dG
	goto a
aw:
	ou = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[612])))
	ov = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if gn == 0 {
		goto ct
	}
	ow = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, l3, gm)
	a = m.M
	F = ow
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	bx = 1354
	if F == 0 {
		aB = a7
		aC = bx
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gp + 1
cv:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	by = m.Env.PyObject_VectorcallMethod(m, oz, b+112, int32(-2147483647), dT)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gq {
		goto L
	}
	dU = gq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		gs = dU
		goto cw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr
cw:
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	if by == gu {
		aB = dT
		aC = bx
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	oB = m.G27
	if oA == oB {
		goto cx
	}
	gz = b + 116
	a8 = 0
	gA = aD
	gB = -2147483646
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	L = Fn4931(m, gA, gz, gB)
	a = m.M
	if a8 == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	gE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ax:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	if L == bz {
		aB = bz
		aC = bx
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oC = m.G28
	if gI == oC {
		goto cz
	}
	oD = m.G29
	if gI != oD {
		goto cA
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		cJ = gJ
		bA = gJ
		goto N
	}
	gL = gK + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	gM = 0
	dY = gL
	cH = gM
	cI = gM
cB:
	if 1073741823 < dY {
		cJ = cH
		bA = cI
		goto N
	}
	gO = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gO
	if gO != 0 {
		cJ = cH
		bA = cI
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cJ = cH
	bA = cI
N:
	N = 0
	aO = cJ
cC:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bA != 0 {
		goto cD
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oH = m.G28
	gP = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if oG != oH {
		goto cE
	}
	if gP <= aO {
		goto k
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(oI+aO<<2)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gQ < 1073741824 {
		gS = gQ
		d1 = dZ
		goto az
	}
	d2 = dZ
aA:
	aF = d2
	g1 = aO + 1
cF:
	if N == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	g4 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[610])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[615])))
	oO = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, oN, d3, oO)
	a = m.M
	if bB == 0 {
		goto cG
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g5 {
		O = bB
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = g5 + 1
	O = bB
aB:
	oS = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[616])))
	oT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if g9 == 0 {
		goto cH
	}
	oU = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, aF, g8)
	a = m.M
	ap = oU
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	d4 = 1353
	d5 = 0
	if ap == d5 {
		goto aC
	}
	oW = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[617])))
	oX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if hb == 0 {
		goto cJ
	}
	oY = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, ap, ha)
	a = m.M
	aq = oY
cK:
	if aq == 0 {
		goto aC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto aD
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	he = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if hg == 0 {
		goto aE
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh == 0 {
		goto aE
	}
	o0 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, O, aq)
	a = m.M
	s = o0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s != 0 {
		goto cL
	}
	bD = d5
	bE = aq
	bF = aF
	bG = O
	bH = d4
aG:
	ea = 0
	hu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hu {
		co = bD
		cp = bE
		cq = ea
		cr = bG
		cs = bH
		goto j
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hv
	if hv != 0 {
		co = bD
		cp = bE
		cq = ea
		cr = bG
		cs = bH
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	co = bD
	cp = bE
	cq = ea
	cr = bG
	cs = bH
	goto j
co:
	if cF != 0 {
		r = cF
		goto av
	}
	aB = a7
	aC = 1357
	goto d
cp:
	gi = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[610])))
	dR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[618])))
	oq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, op, dR, oq)
	a = m.M
	if bw == 0 {
		goto cM
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gj {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gj + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	aD = bw
	goto aw
cM:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto aH
	}
	or = m.G13
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, gk, os)
	a = m.M
	if ot != 0 {
		goto cO
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gl
	aB = gl
	aC = 1354
	goto d
aH:
	dS = Fn4947(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	if dS != 0 {
		aD = dS
		goto aw
	}
	aB = a7
	aC = 1354
	goto d
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ct:
	ox = m.Env.PyObject_GetAttr(m, l3, gm)
	a = m.M
	F = ox
	goto cu
cx:
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gv {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gv + 1
cP:
	gw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gw {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gw + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	gx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gx {
		goto aI
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gy
	if gy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	gz = b + 112
	a8 = dV
	gA = cG
	gB = 3
	goto cy
cA:
	dX = m.Env.PyObject_GetIter(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	if dX == 0 {
		fI = L
		fJ = bz
		fK = bx
		goto J
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oE)+112))
	if gN == 0 {
		fI = L
		fJ = bz
		fK = bx
		goto J
	}
	oF = *(*int32)(unsafe.Add(a, uint32(L)))
	dY = oF
	cH = -1
	cI = gN
	goto cB
l:
	bD = cM
	bE = 0
	bF = aF
	bG = cN
	bH = cO
	goto aG
aJ:
	ht = 0
	cM = ht
	cN = ht
	cO = 1353
	goto l
aC:
	cM = d5
	cN = O
	cO = d4
	goto l
cR:
	cM = aP
	cN = d7
	cO = 1352
	goto l
cS:
	cK = 0
	g0 = 1354
	if N != 0 {
		bD = cK
		bE = cK
		bF = N
		bG = cK
		bH = g0
		goto aG
	}
	fI = cK
	fJ = 0
	fK = g0
	goto J
k:
	gV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gV {
		goto aK
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gW
	if gW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gX
	if N == gX {
		goto P
	}
	gY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gY {
		goto P
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gZ
	if gZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = oM
	goto av
cD:
	gT = m.T0[bA].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if gT != 0 {
		aF = gT
		g1 = aO
		goto cF
	}
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto k
	}
	oJ = m.G18
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = Fn4968(m, gU, oK)
	a = m.M
	if oL == 0 {
		goto cS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(d1))) = gS + 1
	d2 = d1
	goto aA
cE:
	if gP <= aO {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE+aO<<2+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gR {
		d2 = d0
		goto aA
	}
	gS = gR
	d1 = d0
	goto az
cG:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto cT
	}
	oP = m.G13
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, g6, oQ)
	a = m.M
	if oR == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	g7 = Fn4947(m, d3)
	a = m.M
	if g7 == 0 {
		goto aJ
	}
	O = g7
	goto aB
cH:
	oV = m.Env.PyObject_GetAttr(m, aF, g8)
	a = m.M
	ap = oV
	goto cI
cJ:
	oZ = m.Env.PyObject_GetAttr(m, ap, ha)
	a = m.M
	aq = oZ
	goto cK
aE:
	if hf == 0 {
		goto cU
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	if o1 != 0 {
		o2 = Fn4948(m, O, aq)
		a = m.M
		s = o2
		goto aF
	}
cU:
	o3 = Fn4949(m, O, aq)
	a = m.M
	s = o3
	goto aF
cL:
	hi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hi {
		goto aL
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hj
	if hj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	hk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hk {
		goto aM
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hl
	if hl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hm + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aP = m.Env.PyObject_VectorcallMethod(m, o5, b+112, int32(-2147483646), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hn {
		goto Q
	}
	d6 = hn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		hp = d6
		goto cW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ho {
		goto Q
	}
	hp = ho
cW:
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if aP == 0 {
		cM = 0
		cN = d7
		cO = d4
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o6 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if o6 <= d8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = d8 + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(o7+d8<<2))) = aP
	cL = 0
R:
	if cL == 0 {
		N = aF
		aO = g1
		goto cC
	}
	goto cR
cX:
	d9 = m.Env.PyList_Append(m, bC, aP)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		cL = d9
		goto R
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		cL = d9
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cL = d9
	goto R
cq:
	pb = m.Env.PyObject_GetAttr(m, eb, hx)
	a = m.M
	P = pb
	goto cr
cs:
	hA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hA + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	ar = m.Env.PyObject_VectorcallMethod(m, pd, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if hB < 1073741824 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
S:
	cP = 0
	if ar == cP {
		ab = cP
		goto c
	}
	pe = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[621])))
	aQ = m.Env.X_PyType_Lookup(m, hF, hG)
	a = m.M
	if aQ == 0 {
		goto c0
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(pf)+136))
	if hH != 0 {
		goto c1
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hI {
		q = aQ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hI + 1
	q = aQ
aN:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hK
	pi = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[622])))
	aR = m.Env.X_PyType_Lookup(m, hL, hM)
	a = m.M
	if aR == hK {
		goto c2
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+136))
	if hO != 0 {
		goto c3
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hP {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hP + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = aR
	hQ = hN
c5:
	pk = m.G27
	if hQ == pk {
		goto c6
	}
	bI = aS
	a9 = 0
	hV = b + 116
	hW = -2147483648
c7:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	cT = Fn4931(m, bI, hV, hW)
	a = m.M
	if a9 == hX {
		goto T
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hY {
		goto T
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hZ
	if hZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h0 {
		goto aO
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h1
	if h1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h2
	if cT == h2 {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h3 {
		goto aP
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h4
	if h4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aP:
	h5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h5 {
		goto aQ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h6
	if h6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	aT = b + 116
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(cU)+92))
	ed = pl
c8:
	aU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aU == 0 {
		goto c9
	}
	pm = m.G5
	if aU != pm {
		goto da
	}
c9:
	h7 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if h7 != 0 {
		ed = h7
		goto c8
	}
	ee = 0
	aV = ee
	ac = ee
	ad = ee
db:
	po = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[623])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if ib == 0 {
		goto dc
	}
	pq = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, eg, ia)
	a = m.M
	aW = pq
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	if aW != 0 {
		goto de
	}
	aH = 1360
m:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cX == 0 {
		bK = aH
		goto n
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iI {
		bK = aH
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iJ
	if iJ != 0 {
		bK = aH
		goto n
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bK = aH
n:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto V
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iK {
		goto V
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iL
	if iL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	iM = m.G1
	Fn4944(m, iM+83166, bK, iM+3579)
	a = m.M
	Fn5254(m, cU, b+140, b+132, b+136)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	bc = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bc == 0 {
		goto W
	}
	pC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(pC)+64))
	if iN != 0 {
		goto df
	}
	pD = m.Env.PyObject_Call(m, q, bc, int32(0))
	a = m.M
	Q = pD
aR:
	iP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iP {
		goto aS
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iQ
	if iQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	iR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iR {
		goto aT
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iS
	if iS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	if Q == 0 {
		goto W
	}
	pK = m.G22
	if Q == pK {
		goto aU
	}
	pL = m.G21
	if Q == pL {
		goto aU
	}
	pM = m.G5
	if Q != pM {
		goto dg
	}
aU:
	pN = m.G22
	en = base.B2i32(Q == pN)
dh:
	iT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aV:
	if en < 0 {
		goto W
	}
	if en != 0 {
		goto di
	}
	pP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, pP, ek, el, em)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eo
W:
	iV = *(*int32)(unsafe.Add(a, uint32(cU)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aV
	if cZ == 0 {
		goto X
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iW {
		goto X
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iX
	if iX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if ac == 0 {
		goto Y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iY {
		goto Y
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iZ
	if iZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	bL = 0
	if ad == bL {
		ab = bL
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i0 {
		ab = bL
		goto c
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i1
	if i1 != 0 {
		ab = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ab = bL
	goto c
cZ:
	ec = hB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hD = ec
dk:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hE
	if hE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto S
dj:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hC {
		goto S
	}
	hD = hC
	goto dk
c1:
	hJ = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, aQ, ar, hF)
	a = m.M
	if hJ == 0 {
		ab = cP
		goto c
	}
	q = hJ
	goto aN
c0:
	pg = m.G4
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetObject(m, ph, hG)
	a = m.M
	ab = cP
	goto c
e:
	a5 = 0
	l = a5
	t = a5
	n = bo
	u = a5
	o = b
	v = r
	p = a5
	w = c
	x = bp
	y = e
	z = h
	A = i
	B = a5
	C = bq
	D = a5
	E = a5
	goto a
aW:
	bo = 0
	bp = nc
	bq = nd
	goto e
o:
	pQ = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[624])))
	pR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if i3 == 0 {
		goto dl
	}
	pS = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l3, i2)
	a = m.M
	R = pS
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	i4 = 1370
	if R == 0 {
		nc = i4
		nd = f
		goto aW
	}
	pU = m.G22
	if R == pU {
		goto aX
	}
	pV = m.G21
	if R == pV {
		goto aX
	}
	pW = m.G5
	if R != pW {
		goto dn
	}
aX:
	pX = m.G22
	i7 = base.B2i32(R == pX)
do:
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto aY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ja
	if i7 != 0 {
		goto dp
	}
	T = ja
	U = f
	V = 0
dq:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = k4 + 1
dr:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[625])))
	ai = m.Env.PyObject_VectorcallMethod(m, ra, b+112, int32(-2147483647), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn4894(m, dk)
	a = m.M
	k5 = 1387
	if ai == dl {
		Y = dl
		Z = k5
		aa = U
		goto b
	}
	rb = m.G22
	if ai == rb {
		goto aZ
	}
	rc = m.G21
	if ai == rc {
		goto aZ
	}
	rd = m.G5
	if ai != rd {
		goto ds
	}
aZ:
	re = m.G22
	k8 = base.B2i32(ai == re)
dt:
	k9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k9 {
		goto a0
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = la
	if la != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fb
	if k8 == fb {
		goto du
	}
	aj = U
Z:
	rn = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[626])))
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if ln == 0 {
		goto dv
	}
	rp = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, l3, lm)
	a = m.M
	W = rp
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	lo = 1390
	if W == 0 {
		m0 = lo
		goto a1
	}
	rr = m.G22
	if W == rr {
		goto a2
	}
	rs = m.G21
	if W == rs {
		goto a2
	}
	rt = m.G5
	if W != rt {
		goto dx
	}
a2:
	ru = m.G22
	lr = base.B2i32(W == ru)
dy:
	ls = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ls {
		goto a3
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lt
	if lt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lu
	if lr != 0 {
		goto dz
	}
	g = aj
dA:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[627])))
	ay = Fn4925(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = 1395
	if ay != 0 {
		goto dB
	}
	lQ = lu
	lR = 0
	lS = az
	lT = T
	lU = g
	lV = V
dC:
	fA = lQ
	fB = lR
	fC = 0
	fD = lS
	fE = lT
	fF = lU
	fG = lV
a4:
	fH = 0
	l = fA
	t = fH
	n = fB
	u = fH
	o = b
	v = r
	p = fC
	w = c
	x = fD
	y = e
	z = h
	A = i
	B = fE
	C = fF
	D = fG
	E = fH
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aH = iH
	goto m
U:
	ej = 0
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		ab = ej
		goto c
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		ab = ej
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = ej
	goto c
c2:
	pA = m.G4
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	m.Env.PyErr_SetObject(m, pB, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto U
c3:
	cQ = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, aR, ar, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	if cQ == 0 {
		goto U
	}
	pj = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aS = cQ
	hQ = pj
	goto c5
c6:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hR {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hR + 1
dD:
	hS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hS {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hS + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS
	hT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hT {
		goto a6
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hU
	if hU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a6:
	bI = cS
	a9 = cR
	hV = b + 112
	hW = 1
	goto c7
da:
	h8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = h8 + 1
dF:
	ef = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < h9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = h9 + 1
dG:
	pn = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	aV = aU
	ac = ef
	ad = pn
	goto db
dc:
	pr = m.Env.PyObject_GetAttr(m, eg, ia)
	a = m.M
	aW = pr
	goto dd
de:
	ic = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ic {
		goto a7
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = id
	if id != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a7:
	ps = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW == ps {
		goto dH
	}
	ie = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ie {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ie + 1
dI:
	ba = m.Env.PyNumber_Add(m, h, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	if ba != 0 {
		goto dJ
	}
	cW = 1362
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iB {
		aH = cW
		goto m
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	if iC != 0 {
		aH = cW
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aH = cW
	goto m
dL:
	iD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iD {
		f = bJ
		goto o
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iE
	if iE != 0 {
		f = bJ
		goto o
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	f = bJ
	goto o
dM:
	cW = 1361
	goto dK
a8:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = is
	if ac == is {
		goto aa
	}
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto aa
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iu
	if iu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	if aV == 0 {
		goto ab
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iv {
		goto ab
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw
	if iw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	if ad == 0 {
		goto ac
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ix {
		goto ac
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iy
	if iy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[628])))
	cV = Fn4980(m, q, pz)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iz {
		goto a9
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iA
	if iA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	if cV != 0 {
		goto dL
	}
	nc = hz
	nd = bJ
	goto aW
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	in = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < in {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = in + 1
dN:
	bb = m.Env.PyNumber_Add(m, h, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	if bb != 0 {
		goto dO
	}
	iH = 1367
	goto a5
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	pt = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	if aG == 0 {
		goto dM
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ig {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ig + 1
dP:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[630])))
	eh = m.Env.PyObject_VectorcallMethod(m, pv, b+112, int32(-2147483645), aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto ba
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	if ii != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ba:
	ij = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < il {
		goto bc
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = im
	if im != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if eh != 0 {
		bJ = eh
		goto a8
	}
	bK = 1361
	goto n
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ei = m.Env.PyObject_VectorcallMethod(m, px, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ei
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ei != 0 {
		bJ = ei
		goto a8
	}
	iH = 1365
	goto a5
di:
	Fn4894(m, ek)
	a = m.M
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ep
	Fn4894(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	Fn4894(m, em)
	a = m.M
	Fn5258(m, cU, ac, aV, ad)
	a = m.M
	f = ep
	goto o
df:
	pE = m.G1
	pF = m.Env.Py_EnterRecursiveCall(m, pE+12537)
	a = m.M
	if pF != 0 {
		goto bf
	}
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, q, bc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iO != 0 {
		Q = iO
		goto aR
	}
	pG = m.Env.PyErr_Occurred(m)
	a = m.M
	if pG != 0 {
		goto bf
	}
	pH = m.G1
	pI = m.G16
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	m.Env.PyErr_SetString(m, pJ, pH+50997)
	a = m.M
bf:
	Q = 0
	goto aR
dg:
	pO = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	en = pO
	goto dh
dl:
	pT = m.Env.PyObject_GetAttr(m, l3, i2)
	a = m.M
	R = pT
	goto dm
dn:
	i5 = 0
	i6 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if i6 < i5 {
		bo = i5
		bp = i4
		bq = f
		goto e
	}
	i7 = i6
	goto do
bg:
	dx = 0
	l = m8
	t = dx
	n = m9
	u = dx
	o = b
	v = r
	p = na
	w = c
	x = nb
	y = e
	z = h
	A = i
	B = dx
	C = f
	D = d
	E = dx
	goto a
p:
	m7 = 0
	m8 = m7
	m9 = dv
	na = m7
	nb = dw
	goto bg
g:
	Fn4894(m, cn)
	a = m.M
	m6 = 0
	m8 = cm
	m9 = m6
	na = m6
	nb = 1378
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m5
	cm = G
	cn = H
	goto g
bi:
	m5 = 0
	goto bh
b:
	m4 = 0
	fA = m4
	fB = Y
	fC = m4
	fD = Z
	fE = T
	fF = aa
	fG = V
	goto a4
bj:
	cl = 0
	dy = cl
	dz = cl
	dA = m2
	dB = cl
	dC = cl
	dD = m3
	dE = T
	dF = V
	dG = cl
	goto K
f:
	du = 0
	l = du
	t = du
	n = bl
	u = du
	o = b
	v = r
	p = bm
	w = c
	x = bn
	y = e
	z = h
	A = i
	B = T
	C = aj
	D = V
	E = du
	goto a
a1:
	m1 = 0
	bl = m1
	bm = m1
	bn = m0
	goto f
dB:
	rM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	rN = m.G27
	if rM == rN {
		goto dQ
	}
	l4 = -2147483647
	cb = ay
	fo = 0
	l5 = aT
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fo
	rO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rO
	k = Fn4931(m, cb, l5, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	Fn4894(m, fo)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < l6 {
		goto bk
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = l7
	if l7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bk:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if k == cc {
		Y = cc
		Z = az
		aa = g
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rP = m.G29
	if l8 == rP {
		goto dS
	}
	rQ = m.G28
	if l8 != rQ {
		goto dT
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l9 != 2 {
		ce = l9
		goto bl
	}
	ma = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mb {
		mc = ma
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mb + 1
	rR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	mc = rR
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	fp = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fp)))
	if md <= 1073741823 {
		fs = fp
		mj = md
		mk = cd
		goto bm
	}
	cg = fp
	ch = cd
bn:
	ml = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ml {
		al = cg
		am = ch
		goto q
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mm
	if mm == 0 {
		my = k
		mz = cg
		mA = ch
		goto bo
	}
	al = cg
	am = ch
q:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mB
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	if an != 0 {
		goto dV
	}
	fv = 0
	l = fv
	t = al
	n = mB
	u = fv
	o = b
	v = r
	p = fv
	w = c
	x = 1396
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
dp:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[618])))
	as = Fn4925(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	c1 = 1375
	if as == c0 {
		bo = c0
		bp = c1
		bq = f
		goto e
	}
	p0 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[624])))
	p1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if jc == 0 {
		goto dW
	}
	p2 = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, l3, jb)
	a = m.M
	S = p2
dX:
	if S == 0 {
		bo = c0
		bp = c1
		bq = f
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jd {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jd + 1
dY:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	bM = m.Env.PyObject_VectorcallMethod(m, p5, b+112, int32(-2147483647), eq)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < je {
		goto ad
	}
	er = je + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = er
	if er != 0 {
		jg = er
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jf {
		goto ad
	}
	jg = jf
dZ:
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jh
	if jh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	if bM == 0 {
		bo = eq
		bp = c1
		bq = f
		goto e
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p7 = m.G27
	if p6 == p7 {
		goto d0
	}
	bN = 0
	aX = as
	c2 = -2147483646
	c3 = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	d = Fn4931(m, aX, c3, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	Fn4894(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jm {
		goto bp
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jn
	if jn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bp:
	jo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jo {
		goto bq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jp
	if jp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bq:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eu
	if d == eu {
		bo = eu
		bp = c1
		bq = f
		goto e
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	ev = 1376
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[631])))
	aI = Fn4925(m, p9)
	a = m.M
	if aI == c4 {
		dv = c4
		dw = ev
		goto p
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	qb = m.G27
	if qa == qb {
		goto d1
	}
	aY = aI
	bQ = 0
	c5 = -2147483647
	c6 = aT
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	ae = Fn4931(m, aY, c6, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn4894(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ju {
		goto br
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jv
	if jv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
br:
	if ae != 0 {
		goto d2
	}
	dv = 0
	dw = ev
	goto p
dW:
	p3 = m.Env.PyObject_GetAttr(m, l3, jb)
	a = m.M
	S = p3
	goto dX
d0:
	bd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ji {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ji + 1
d3:
	jj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jj {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jj + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	es = 3
	et = b + 112
	jk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jk {
		bN = bd
		aX = be
		c2 = es
		c3 = et
		goto ae
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jl
	if jl != 0 {
		bN = bd
		aX = be
		c2 = es
		c3 = et
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bN = bd
	aX = be
	c2 = es
	c3 = et
	goto ae
d1:
	bO = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jq + 1
d5:
	jr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jr {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jr + 1
d6:
	ew = 2
	ex = b + 112
	js = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < js {
		aY = bO
		bQ = bP
		c5 = ew
		c6 = ex
		goto af
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jt
	if jt != 0 {
		aY = bO
		bQ = bP
		c5 = ew
		c6 = ex
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aY = bO
	bQ = bP
	c5 = ew
	c6 = ex
	goto af
d2:
	qc = m.G22
	if ae == qc {
		goto bs
	}
	qd = m.G21
	if ae == qd {
		goto bs
	}
	qe = m.G5
	if ae != qe {
		goto d7
	}
bs:
	qf = m.G22
	jy = base.B2i32(ae == qf)
d8:
	jz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jz {
		goto bt
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jA
	if jA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	if jy == bR {
		goto bu
	}
	qg = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[632])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(qh)+76))
	if jC == 0 {
		goto d9
	}
	qi = m.G22
	qj = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, ey, jB, qi)
	a = m.M
	jD = qj
ea:
	jE = 0
	if jE <= jD {
		goto bu
	}
	dv = jE
	dw = 1377
	goto p
d7:
	jw = 0
	jx = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if jx < jw {
		dv = jw
		dw = ev
		goto p
	}
	jy = jx
	goto d8
bu:
	aZ = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ != 0 {
		goto eb
	}
	cm = 0
	cn = bR
	goto g
d9:
	qk = m.G22
	ql = m.Env.PyObject_SetAttr(m, ey, jB, qk)
	a = m.M
	jD = ql
	goto ea
eb:
	jF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qm = m.G28
	if jF == qm {
		goto ec
	}
	qn = m.G29
	if jF != qn {
		goto ed
	}
ec:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jH {
		G = d
		ez = jG
		c8 = jG
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jH + 1
	jI = 0
	G = d
	ez = jI
	c8 = jI
bv:
	at = 0
	au = ez
ag:
	if c8 != 0 {
		goto ee
	}
	qp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qq = m.G28
	jK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if qp != qq {
		goto ef
	}
	if jK <= au {
		goto bw
	}
	qr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(qr+au<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if jL < 1073741824 {
		eC = eA
		jN = jL
		goto bx
	}
	eD = eA
by:
	H = eD
	dj = au + 1
eg:
	if at == 0 {
		goto ah
	}
	kT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kT {
		goto ah
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kU
	if kU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	qX = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[616])))
	qY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if kW == 0 {
		goto eh
	}
	qZ = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, H, kV)
	a = m.M
	aw = qZ
ei:
	if aw == 0 {
		goto bi
	}
	q1 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[633])))
	q2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if kY == 0 {
		goto ej
	}
	q3 = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, aw, kX)
	a = m.M
	bi = q3
ek:
	if bi == 0 {
		m5 = aw
		goto bh
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kZ {
		goto bz
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = k0
	if k0 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	k1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k1 {
		goto bA
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k2
	if k2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bA:
	q5 = m.G22
	if bi != q5 {
		at = H
		au = dj
		goto ag
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if q6 <= fa {
		goto el
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = k3 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = fa + 1
	q7 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(q7+fa<<2))) = H
	at = H
	au = dj
	goto ag
ed:
	c7 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if c7 == 0 {
		cm = 0
		cn = bR
		goto g
	}
	qo = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	if jJ == 0 {
		cm = c7
		cn = bR
		goto g
	}
	G = c7
	ez = -1
	c8 = jJ
	goto bv
ai:
	jR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jR {
		goto bB
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jS
	if jS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	Fn4894(m, at)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bS = 0
	af = m.Env.PyList_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	if af == bS {
		bV = bS
		bW = bS
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qv = m.G28
	if eF == qv {
		goto en
	}
	qw = m.G29
	if eF != qw {
		goto eo
	}
en:
	jT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jT {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jT + 1
ep:
	jU = d + 12
	jV = d + 16
	qx = m.G28
	jW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eF == qx {
		goto eq
	}
	jX = 1
	if jX <= jW {
		goto er
	}
es:
	e0 = d
	e1 = qy
	e2 = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	de = e0
	ks = e2
et:
	kt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kt {
		goto bD
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ku
	if ku != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bD:
	Fn4894(m, ks)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		goto bE
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kw
	if kw != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e3
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[634])))
	av = Fn4925(m, qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	kx = 1380
	if av == e3 {
		kS = e3
		goto bF
	}
	if f != 0 {
		goto eu
	}
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky + 84287
	qO = m.G41
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = m.Env.PyErr_Format(m, qP, ky+8717, b+96)
	a = m.M
	bh = 0
	dy = bh
	dz = bh
	dA = bh
	dB = bh
	dC = bh
	dD = kx
	dE = aJ
	dF = bX
	dG = bh
	goto K
bw:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jQ
	goto ai
ee:
	jO = m.T0[c8].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if jO != 0 {
		H = jO
		dj = au
		goto eg
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eE
	jP = m.Env.PyErr_Occurred(m)
	a = m.M
	if jP == eE {
		goto ai
	}
	qs = m.G18
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = Fn4968(m, jP, qt)
	a = m.M
	if qu != 0 {
		goto ev
	}
	cm = G
	cn = at
	goto g
bx:
	*(*int32)(unsafe.Add(a, uint32(eC))) = jN + 1
	eD = eC
	goto by
ef:
	if jK <= au {
		goto bw
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G+16+au<<2)))
	jM = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jM {
		eD = eB
		goto by
	}
	eC = eB
	jN = jM
	goto bx
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bG:
	de = eZ
	ks = eY
	goto et
h:
	Fn4894(m, bW)
	a = m.M
	lQ = bV
	lR = bS
	lS = 1379
	lT = aJ
	lU = f
	lV = d
	goto dC
bH:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kq
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr == kq {
		goto bG
	}
	qJ = m.G18
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = Fn4968(m, kr, qK)
	a = m.M
	if qL != 0 {
		goto ew
	}
	bV = eZ
	bW = eY
	goto h
bI:
	kb = m.Env.PySequence_Contains(m, aJ, a0)
	a = m.M
	if 0 <= kb {
		goto ex
	}
	dd = a0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bV = bf
	bW = dd
	goto h
ak:
	bf = d
	j4 = 1
	a0 = eM
	j5 = eN
	j6 = d + 8
	j7 = jU
	j8 = d + 4
	j9 = jV
	ka = 0
	goto bI
bJ:
	j3 = 1
	*(*int32)(unsafe.Add(a, uint32(eL))) = j2 + j3
	eM = eL
	eN = j3
	goto ak
eq:
	j0 = 1
	if jW < j0 {
		goto es
	}
	qA = *(*int32)(unsafe.Add(a, uint32(jU)))
	eK = *(*int32)(unsafe.Add(a, uint32(qA)))
	j1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j1 {
		eM = eK
		eN = j0
		goto ak
	}
	j2 = j1
	eL = eK
	goto bJ
er:
	eJ = *(*int32)(unsafe.Add(a, uint32(jV)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if jZ < 1073741824 {
		j2 = jZ
		eL = eJ
		goto bJ
	}
	eM = eJ
	eN = jX
	goto ak
eo:
	eG = 0
	ag = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ag == eG {
		bV = eG
		bW = eG
		goto h
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(qz)+112))
	if eH == 0 {
		bV = ag
		bW = 0
		goto h
	}
	eI = 0
	jY = m.T0[eH].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if jY == eI {
		eY = eI
		eZ = ag
		goto bH
	}
	bf = ag
	j4 = -1
	a0 = jY
	j5 = eI
	j6 = ag + 8
	j7 = ag + 12
	j8 = ag + 4
	j9 = ag + 16
	ka = eH
	goto bI
ex:
	if kb != 0 {
		kc = bs
		goto bK
	}
	qB = *(*int32)(unsafe.Add(a, uint32(af)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if c9 < qB {
		goto ey
	}
	qC = m.Env.PyList_Append(m, af, a0)
	a = m.M
	if qC == 0 {
		kc = c9
		goto bK
	}
	dd = a0
	goto aj
al:
	da = eP
	db = j4
	bg = a0
	bT = eQ
	dc = eR
am:
	switch da {
	case 0:
		goto ez
	case 1:
		goto eA
	default:
	}
	aK = db
	aL = bg
bL:
	if j5 == 0 {
		goto eB
	}
	qE = *(*int32)(unsafe.Add(a, uint32(j8)))
	qF = m.G28
	ke = *(*int32)(unsafe.Add(a, uint32(j6)))
	if qE != qF {
		goto eC
	}
	if aK < ke {
		goto eD
	}
	e0 = bf
	e1 = 0
	e2 = aL
	goto bC
bK:
	eP = 2
	eQ = kc
	eR = bs
	goto al
ey:
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(1073741823 < eO) {
		eP = 0
		eQ = c9
		eR = eO
		goto al
	}
	eP = 1
	eQ = c9
	eR = eO
	goto al
bM:
	da = 1
	db = km
	bg = kn
	bT = ko
	dc = kp
	goto am
eA:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bT + 1
	qD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kd = 2
	*(*int32)(unsafe.Add(a, uint32(qD+bT<<(uint(kd)%32)))) = bg
	da = kd
	goto am
ez:
	*(*int32)(unsafe.Add(a, uint32(bg))) = dc + 1
	km = db
	kn = bg
	ko = bT
	kp = dc
	goto bM
eE:
	da = 0
	db = bU
	bg = ah
	bT = eW
	dc = eX
	goto am
bN:
	kj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kj {
		goto bO
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kk
	if kk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bO:
	kl = m.Env.PySequence_Contains(m, aJ, ah)
	a = m.M
	if kl < 0 {
		dd = ah
		goto aj
	}
	if kl != 0 {
		aK = bU
		aL = ah
		goto bL
	}
	qH = *(*int32)(unsafe.Add(a, uint32(af)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if qH <= eW {
		goto eF
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eX < 1073741824 {
		goto eE
	}
	km = bU
	kn = ah
	ko = eW
	kp = eX
	goto bM
eB:
	ki = m.T0[ka].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if ki != 0 {
		ah = ki
		bU = aK
		goto bN
	}
	eY = aL
	eZ = bf
	goto bH
an:
	ah = eV
	bU = aK + 1
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(eU))) = kh + 1
	eV = eU
	goto an
eC:
	if aK < ke {
		goto eG
	}
	e0 = bf
	e1 = 0
	e2 = aL
	goto bC
eD:
	qG = *(*int32)(unsafe.Add(a, uint32(j7)))
	eS = *(*int32)(unsafe.Add(a, uint32(qG+aK<<2)))
	kf = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kf < 1073741824 {
		eU = eS
		kh = kf
		goto bP
	}
	eV = eS
	goto an
eG:
	eT = *(*int32)(unsafe.Add(a, uint32(j9+aK<<2)))
	kg = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kg {
		eV = eT
		goto an
	}
	eU = eT
	kh = kg
	goto bP
eF:
	qI = m.Env.PyList_Append(m, af, ah)
	a = m.M
	if qI == 0 {
		aK = bU
		aL = ah
		goto bL
	}
	dd = ah
	goto aj
ew:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
bF:
	b3 = 0
	l = b3
	t = b3
	n = kS
	u = b3
	o = b
	v = r
	p = b3
	w = c
	x = kx
	y = e
	z = h
	A = i
	B = aJ
	C = f
	D = bX
	E = b3
	goto a
eu:
	qR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	qS = m.G27
	if qR == qS {
		goto eH
	}
	bY = av
	e5 = 0
	kD = -2147483646
	kE = aT
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e5
	a1 = Fn4931(m, bY, kE, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	Fn4894(m, e5)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kF {
		goto bQ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kG
	if kG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bQ:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e6
	if a1 == e6 {
		kS = e6
		goto bF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kH {
		goto bR
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kI
	if kI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bR:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[635])))
	aM = Fn4925(m, qU)
	a = m.M
	if aM == dg {
		kR = dg
		goto eJ
	}
	qV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qW = m.G27
	if qV == qW {
		goto eK
	}
	a2 = aM
	b1 = 0
	dh = -2147483646
	di = aT
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	e9 = Fn4931(m, a2, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e9
	Fn4894(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kN {
		goto bS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kO
	if kO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bS:
	if e9 != 0 {
		goto eL
	}
	kR = 0
eJ:
	b2 = 0
	l = b2
	t = b2
	n = kR
	u = b2
	o = b
	v = r
	p = b2
	w = c
	x = 1382
	y = e
	z = h
	A = i
	B = aJ
	C = a1
	D = bX
	E = b2
	goto a
eH:
	df = *(*int32)(unsafe.Add(a, uint32(av)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kz {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kz + 1
eM:
	kA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kA {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kA + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	kB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kB {
		goto bT
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kC
	if kC != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bT:
	bY = df
	e5 = e4
	kD = 3
	kE = b + 112
	goto eI
eK:
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kJ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = kJ + 1
eO:
	kK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kK {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kK + 1
eP:
	e7 = 3
	e8 = b + 112
	kL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kL {
		a2 = bZ
		b1 = b0
		dh = e7
		di = e8
		goto ao
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kM
	if kM != 0 {
		a2 = bZ
		b1 = b0
		dh = e7
		di = e8
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	a2 = bZ
	b1 = b0
	dh = e7
	di = e8
	goto ao
eL:
	kP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kP {
		goto bU
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kQ
	if kQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bU:
	T = aJ
	U = e9
	V = bX
	goto dq
eh:
	q0 = m.Env.PyObject_GetAttr(m, H, kV)
	a = m.M
	aw = q0
	goto ei
ej:
	q4 = m.Env.PyObject_GetAttr(m, aw, kX)
	a = m.M
	bi = q4
	goto ek
el:
	q8 = m.Env.PyList_Append(m, aZ, H)
	a = m.M
	if q8 == 0 {
		at = H
		au = dj
		goto ag
	}
	goto bi
ds:
	k6 = 0
	k7 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if k7 < k6 {
		Y = k6
		Z = k5
		aa = U
		goto b
	}
	k8 = k7
	goto dt
du:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[636])))
	ax = Fn4925(m, rg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	fc = 1388
	if ax == 0 {
		Y = fb
		Z = fc
		aa = U
		goto b
	}
	if U == 0 {
		lb = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = lb + 84287
		rh = m.G41
		ri = *(*int32)(unsafe.Add(a, uint32(rh)))
		rj = m.Env.PyErr_Format(m, ri, lb+8717, b)
		a = m.M
		m2 = 0
		m3 = fc
		goto bj
	}
	rk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rl = m.G27
	if rk == rl {
		goto eQ
	}
	b4 = ax
	fe = 0
	lg = -2147483646
	lh = aT
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fe
	rm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rm
	b5 = Fn4931(m, b4, lh, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b5
	Fn4894(m, fe)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < li {
		goto bV
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lj
	if lj != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bV:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ff
	if b5 == ff {
		Y = ff
		Z = fc
		aa = U
		goto b
	}
	lk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lk {
		aj = b5
		goto Z
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ll
	if ll != 0 {
		aj = b5
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aj = b5
	goto Z
eQ:
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lc {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lc + 1
eS:
	ld = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ld {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ld + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dm
	le = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < le {
		goto bW
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lf
	if lf != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bW:
	b4 = dm
	fe = fd
	lg = 3
	lh = b + 112
	goto eR
dv:
	rq = m.Env.PyObject_GetAttr(m, l3, lm)
	a = m.M
	W = rq
	goto dw
dx:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lp <= lq {
		lr = lq
		goto dy
	}
	bl = lp
	bm = 0
	bn = lo
	goto f
dz:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b6
	lv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lv {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lv + 1
eU:
	if aj == 0 {
		lw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = lw + 84287
		rv = m.G41
		rw = *(*int32)(unsafe.Add(a, uint32(rv)))
		rx = m.Env.PyErr_Format(m, rw, lw+8717, b+80)
		a = m.M
		m2 = 0
		m3 = 1392
		goto bj
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	dn = 1392
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[618])))
	ak = Fn4925(m, rz)
	a = m.M
	if ak == 0 {
		bl = 0
		bm = fg
		bn = dn
		goto f
	}
	rA = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[626])))
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if ly == 0 {
		goto eV
	}
	rC = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, l3, lx)
	a = m.M
	X = rC
eW:
	if X == 0 {
		bl = ak
		bm = fg
		bn = dn
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lz {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = lz + 1
eX:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fh
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	b7 = m.Env.PyObject_VectorcallMethod(m, rF, b+112, int32(-2147483647), fh)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lA {
		goto ap
	}
	fi = lA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fi
	if fi != 0 {
		lC = fi
		goto eY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lB {
		goto ap
	}
	lC = lB
eY:
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lD
	if lD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	if b7 == 0 {
		bl = ak
		bm = fh
		bn = dn
		goto f
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rH = m.G27
	if rG == rH {
		goto eZ
	}
	a3 = ak
	b9 = 0
	do = aT
	dp = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	ca = Fn4931(m, a3, do, dp)
	a = m.M
	Fn4894(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lI {
		goto bX
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lJ
	if lJ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bX:
	lK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lK {
		goto bY
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lL
	if lL != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	if ca == 0 {
		m0 = dn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	fl = 0
	fm = m.Env.PyObject_VectorcallMethod(m, rJ, b+112, int32(-2147483645), fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fm
	Fn4894(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl
	lM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lM {
		goto bZ
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lN
	if lN != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bZ:
	if fm != 0 {
		goto e0
	}
	bl = fl
	bm = 0
	bn = 1391
	goto f
eV:
	rD = m.Env.PyObject_GetAttr(m, l3, lx)
	a = m.M
	X = rD
	goto eW
eZ:
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lE {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lE + 1
e1:
	lF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lF {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = lF + 1
e2:
	fj = 3
	fk = b + 112
	lG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lG {
		a3 = b8
		b9 = bj
		do = fk
		dp = fj
		goto aq
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lH
	if lH != 0 {
		a3 = b8
		b9 = bj
		do = fk
		dp = fj
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	a3 = b8
	b9 = bj
	do = fk
	dp = fj
	goto aq
e0:
	lO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lO {
		goto b0
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lP
	if lP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g = fm
	goto dA
dQ:
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lW {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = lW + 1
e3:
	lX = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lX {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lX + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	lY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lY {
		goto b1
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lZ
	if lZ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b1:
	l4 = 2
	cb = dq
	fo = fn
	l5 = b + 112
	goto dR
bo:
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
	al = mz
	am = mA
	goto q
dT:
	I = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if I == 0 {
		Y = cc
		Z = az
		aa = g
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mn {
		goto b2
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mo
	if mo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b2:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ft
	rZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(rZ)+112))
	bk = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	if bk == ft {
		mp = ft
		goto e5
	}
	ci = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if ci != 0 {
		goto e6
	}
	mp = 1
e5:
	mq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mq {
		goto b3
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mr
	if mr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b3:
	ms = 0
	r0 = Fn5162(m)
	a = m.M
	if r0 != 0 {
		Y = ms
		Z = az
		aa = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mp
	mt = m.G1
	if bk != 0 {
		goto e7
	}
	mu = 27185
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mt + mu
	r1 = m.G17
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_Format(m, r2, mt+52540, b+64)
	a = m.M
	Y = ms
	Z = az
	aa = g
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(fs))) = mj + 1
	cg = fs
	ch = mk
	goto bn
e9:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	mh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mh {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mh + 1
fa:
	fr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741824 <= mi {
		cg = fr
		ch = cf
		goto bn
	}
	fs = fr
	mj = mi
	mk = cf
	goto bm
bl:
	if ce < 3 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	rS = m.G1
	rT = m.G17
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, rS+122329, b+32)
	a = m.M
	Y = cc
	Z = az
	aa = g
	goto b
dS:
	me = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if me == 2 {
		goto e9
	}
	ce = me
	goto bl
fb:
	fq = 0
	if ce < fq {
		Y = fq
		Z = az
		aa = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	mf = m.G1
	if ce == 1 {
		goto fc
	}
	mg = 27185
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf + mg
	rW = m.G17
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_Format(m, rX, mf+52540, b+48)
	a = m.M
	Y = fq
	Z = az
	aa = g
	goto b
fc:
	mg = 122704
	goto fd
e6:
	mv = 0
	r4 = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	r5 = Fn5165(m, r4, 2)
	a = m.M
	if mv <= r5 {
		goto fe
	}
	fA = ci
	fB = I
	fC = mv
	fD = az
	fE = T
	fF = g
	fG = V
	goto a4
e7:
	mu = 122704
	goto e8
fe:
	mw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mw {
		al = ci
		am = bk
		goto q
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mx
	if mx != 0 {
		al = ci
		am = bk
		goto q
	}
	my = I
	mz = ci
	mA = bk
	goto bo
dV:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[638])))
	aA = Fn4925(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	mC = 1397
	if aA == fw {
		mX = fw
		mY = mC
		goto b4
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	r9 = m.G27
	if r8 == r9 {
		goto ff
	}
	ds = 0
	cj = aA
	mH = b + 112 | 4
	mI = -2147483647
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
	sa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[639])))
	if a4 == 0 {
		mP = ds
		goto fh
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mJ {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = mJ + 1
fi:
	ck = m.Env.PyObject_Vectorcall(m, cj, mH, mI, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	Fn4894(m, ds)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mK {
		goto b5
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mL
	if mL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b5:
	mM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mM {
		goto b6
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mN
	if mN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b6:
	mO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mO
	if ck != 0 {
		goto fj
	}
	mP = mO
fh:
	mQ = 0
	l = mP
	t = al
	n = mQ
	u = an
	o = b
	v = r
	p = mQ
	w = c
	x = mC
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
b4:
	mZ = 0
	l = mZ
	t = al
	n = mX
	u = an
	o = b
	v = r
	p = mZ
	w = c
	x = mY
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
ff:
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mD + 1
fk:
	mE = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mE {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = mE + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	mF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mF {
		goto b7
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mG
	if mG != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b7:
	ds = fx
	cj = dr
	mH = b + 112
	mI = 2
	goto fg
fj:
	mR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mR {
		goto b8
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mS
	if mS != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b8:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mT
	if g == 0 {
		mU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = mU + 84287
		sb = m.G41
		sc = *(*int32)(unsafe.Add(a, uint32(sb)))
		sd = m.Env.PyErr_Format(m, sc, mU+8717, b+16)
		a = m.M
		fy = 0
		dy = fy
		dz = al
		dA = fy
		dB = an
		dC = fy
		dD = 1401
		dE = T
		dF = V
		dG = am
		goto K
	}
	fz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if fz == 0 {
		mX = mT
		mY = 1401
		goto b4
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mV {
		dt = fz
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mV + 1
	se = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dt = se
fm:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = g
	mW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mW {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = mW + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(dt)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	nv = dt
	ct = al
	cu = an
	nw = b
	cv = r
	dN = c
	cw = e
	cx = h
	cy = i
	cz = T
	cA = g
	cB = V
	cC = am
	goto ci
}
func Fn7724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 65534
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, c)
	a = m.M
c:
	ao = m.G1
	Fn7562(m, ao+65508, 875, ao+2283)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 878
b:
	Fn7518(m, h)
	a = m.M
	aj = m.G1
	Fn7562(m, aj+65508, i, aj+2283)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[641])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn7687(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+65534, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 65534
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+122245, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[641])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 880
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G42
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[641])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 881
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 882
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G22
	if e == aO {
		goto l
	}
	aP = m.G21
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G22
	W = base.B2i32(e == aR)
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[641])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[641])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[641])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[642])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn10212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dy, nr, b, dz, ns, nt, nu, bq, E, e7, cR, e8, nv, nw, dA, bY int32
	var bZ, nx, as, cS, e9, fa, fb, dB, cT, cU, fc, e, c, fd, fe, ff int32
	var fg, fh, fi, ny, nz, dC, b0, fj, fk, dD, dE, fl, fm, av, cV, cW int32
	var cX, fn, aw, fo, fp, fq, fr, fs, S, nA, ft, nB, fu, nC, nD, g int32
	var fv, fw, fx, b1, nE, nF, br, fy, fz, dF, fA, nG, dG, nH, b2, fB int32
	var fC, nI, nJ, nK, fD, X, fE, nL, dH, nM, b3, fF, fG, nN, nO, nP int32
	var fH, Y, fI, nQ, dI, nR, b4, fJ, fK, nS, nT, nU, fL, Z, fM, nV int32
	var dJ, nW, b5, fN, fO, nX, nY, nZ, fP, aa, dK, am, fQ, fR, n0, fS int32
	var fT, fU, n1, fV, fW, fX, fY, cY, n2, fZ, f0, f1, n3, f2, f3, an int32
	var f4, f5, f6, f7, n4, n5, n6, n7, f8, f9, ga, gb, gc, cZ, n8, n9 int32
	var gd, b6, oa, ob, L, dL, oc, ge, gf, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, c0, gg, c1, oo, dM, c2, gh, n, op, oq, N, dN int32
	var or, gi, gj, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, c3, gk int32
	var dO, oD, c4, dP, gl, r, ax, oE, oF, O, dQ, dR, oG, gm, gn, oH int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, c5, oS, c6, dS, gp, x int32
	var oT, oU, P, gq, dT, oV, gr, gs, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, c7, gt, o7, c8, dU, gu, Q, o8, o9, ay, pa, gv, pb int32
	var gw, pc, pd, F, gx, gy, dV, pe, gz, gA, pf, pg, ph, pi, pj, pk int32
	var pl, pm, pn, po, pp, c9, pq, dW, da, gB, ao, b7, pr, gC, ps, pt int32
	var pu, pv, pw, px, py, pz, gD, gE, b8, b9, ca, cb, gF, gG, gH, gI int32
	var gJ, cc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aX, pA, pB, pC int32
	var db, dc, gU, gV, gW, gX, cd, gY, dX, gZ, g0, ce, g1, g2, g3, g4 int32
	var dY, dd, g5, g6, pD, g7, pE, g8, pF, pG, g9, dZ, ha, aY, pH, hb int32
	var pI, hc, pJ, pK, hd, he, hf, hg, hh, hi, aZ, hj, pL, hk, pM, hl int32
	var pN, pO, hm, hn, ho, hp, hq, hr, hs, pP, ht, pQ, pR, hu, hv, hw int32
	var hx, hy, pS, hz, pT, pU, hA, hB, d0, hC, pV, pW, az, pX, pY, cf int32
	var cg, hD, hE, d1, d2, hF, hG, a0, ch, de, df, hH, T, hI, hJ, d3 int32
	var i, ap, pZ, d4, hK, p0, p1, d5, hL, p2, hM, p3, p4, p5, p6, p7 int32
	var p8, aA, d6, hN, hO, aB, R, o, y, p, z, f, A, j, B, s int32
	var C, q, D, aC, d7, aq, a1, hP, p9, qa, qb, k, hQ, hR, hS, d int32
	var hT, hU, hV, hW, hX, hY, qc, qd, bs, d8, hZ, h0, h1, qe, qf, qg int32
	var qh, qi, qj, qk, ql, h2, h3, qm, a2, h4, h5, h6, h7, qn, h8, qo int32
	var h9, qp, qq, a3, ia, ib, ic, id, ie, ig, qr, qs, a4, qt, ih, qu int32
	var ii, qv, qw, ij, ik, il, im, qx, in, qy, io, qz, qA, a5, ip, iq int32
	var ir, is, it, iu, qB, qC, a6, qD, iv, qE, iw, qF, qG, ix, iy, iz int32
	var iA, d9, ci, qH, qI, a7, qJ, qK, bt, ea, iB, iC, iD, iE, at, qL int32
	var iF, qM, qN, qO, iG, qP, iH, qQ, qR, a8, iI, qS, iJ, iK, iL, iM int32
	var bu, dg, qT, qU, a9, iN, qV, qW, eb, qX, qY, ec, aD, iO, ed, ee int32
	var iP, iQ, iR, iS, aE, qZ, iT, q0, q1, q2, iU, q3, iV, q4, q5, ba int32
	var iW, q6, iX, iY, iZ, i0, i1, q7, q8, bb, i2, q9, ra, bc, i3, rb int32
	var rc, cj, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ef, eg, eh, ei int32
	var ej, je, ck, cl, cm, cn, jf, co, cp, cq, ek, el, em, en, jg, U int32
	var jh, ji, rd, jj, re, jk, rf, rg, bd, rh, jl, ri, jm, rj, rk, be int32
	var jn, jo, jp, jq, rl, rm, eo, ep, h, jr, rn, js, ro, jt, rp, rq int32
	var bf, rr, ju, rs, jv, rt, ru, bv, jw, jx, jy, jz, jA, jB, jC, rv int32
	var jD, rw, jE, rx, ry, eq, l, jF, jG, rz, jH, rA, jI, rB, rC, er int32
	var rD, jJ, rE, jK, rF, rG, bg, jL, dh, jM, jN, jO, jP, jQ, rH, jR int32
	var rI, jS, rJ, rK, bh, jT, jU, rL, jV, jW, jX, jY, aF, jZ, j0, j1 int32
	var j2, rM, j3, j4, j5, j6, di, rN, rO, bw, rP, es, j7, j8, aG, rQ int32
	var j9, rR, rS, rT, rU, bx, ka, rV, kb, kc, kd, ke, rW, kf, rX, kg int32
	var rY, rZ, ar, kh, ki, r0, r1, kj, dj, kk, kl, km, kn, ko, kp, kq int32
	var r2, kr, r3, ks, r4, r5, bi, kt, r6, ku, r7, kv, r8, r9, bj, kw int32
	var kx, ky, kz, kA, kB, sa, kC, sb, kD, sc, sd, dk, kE, et, se, kF int32
	var kG, eu, kH, kI, dl, kJ, kK, sf, by, dm, sg, kL, kM, kN, kO, sh int32
	var si, bz, sj, ev, kP, kQ, aH, sk, kR, sl, sm, sn, so, bA, kS, sp int32
	var kT, kU, kV, kW, sq, kX, sr, kY, ss, st, ew, kZ, su, k0, sv, k1 int32
	var sw, sx, bk, k2, dn, k3, k4, k5, k6, k7, aI, k8, k9, la, lb, sy int32
	var lc, ld, le, lf, sz, lg, sA, lh, sB, sC, bl, li, sD, lj, sE, lk int32
	var sF, sG, bm, ll, lm, ln, lo, lp, lq, lr, sH, ls, sI, lt, sJ, sK int32
	var lu, do, sL, sM, bB, aJ, lv, sN, lw, sO, sP, ex, lx, ly, lz, lA int32
	var aK, sQ, lB, sR, sS, ey, sT, ez, lC, lD, sU, sV, sW, lE, sX, lF int32
	var sY, sZ, bn, eA, s0, lG, s1, lH, s2, s3, bo, lI, lJ, lK, lL, lM int32
	var lN, s4, lO, s5, lP, s6, s7, bp, eB, cr, lQ, lR, eC, s8, s9, lS int32
	var lT, ta, lU, tb, lV, tc, td, lW, cs, te, tf, bC, aL, tg, lX, th int32
	var ti, lY, eD, lZ, l3, l4, l5, aM, tj, l6, tk, tl, eE, tm, l7, l8 int32
	var eF, l9, ma, mb, eG, dp, dq, eH, eI, mc, md, me, mf, mg, mh, mi int32
	var mj, ct, cu, eJ, eK, mk, ml, mm, mn, eL, eM, mo, mp, t, u, v int32
	var w, mq, mr, ms, mt, mu, mv, eN, eO, mw, mx, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, my, dr, ds, dt, eY, eZ, e0, e1, e2, e3, mz, du int32
	var dv, cv, cw, cx, cy, cz, cA, cB, V, W, mA, cC, cD, cE, cF, e4 int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, cG, aN, aO, au, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, mM, mN, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, e5, mO, mP, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, ab, G, ac, ad, ae, H, I, J, K, af, ag, ah, ai, aj, ak int32
	var al, dw, mQ, mR, mS, mT, mU, mV, dx, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, bO, e6, bP, bQ, bR, bS, bT, bU, bV, bW, bX, m5, m6, m7 int32
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no int32
	var tn, to, np, nq int64
	var tp float64
	_ = p5
	dy = 0
	nr = m.G0
	b = nr - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[645])))
	bq = Fn10125(m, nu, b+16, 2)
	a = m.M
	if bq != 0 {
		goto b8
	}
	E = 0
	ab = E
	G = dy
	ac = E
	ad = E
	ae = 62
	H = E
	I = E
	J = E
	K = E
	af = E
	ag = E
	ah = E
	ai = E
	aj = E
	ak = E
	al = E
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dw == 0 {
		goto v
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		goto v
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mR
	if mR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	mS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mS {
		goto w
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mT
	if mT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	mU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mU {
		goto x
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mV
	if mV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx == 0 {
		goto y
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mW {
		goto y
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mX
	if mX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mY {
		goto z
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mZ
	if mZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if J == 0 {
		goto A
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m0 {
		goto A
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m1
	if m1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < m2 {
		goto B
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = m3
	if m3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	m4 = m.G1
	Fn10133(m, m4+90243, ae, m4+2413)
	a = m.M
	bO = ab
	e6 = 0
	bP = ac
	bQ = ad
	bR = af
	bS = ag
	bT = ah
	bU = ai
	bV = aj
	bW = ak
	bX = al
ak:
	if bX == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if bP == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bU == 0 {
		goto G
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nd {
		goto G
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ne
	if ne != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	if bT == 0 {
		goto H
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nf {
		goto H
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ng
	if ng != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
H:
	if bO == 0 {
		goto I
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nh {
		goto I
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ni
	if ni != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
I:
	if bQ == 0 {
		goto J
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nj {
		goto J
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nk
	if nk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
J:
	if bS == 0 {
		goto K
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nl {
		goto K
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nm
	if nm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
K:
	if bR == 0 {
		goto L
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nn {
		goto L
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = no
	if no != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
L:
	m.G0 = b + 80
	return e6
b8:
	e7 = b + 20
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	e8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	dA = cR
	bY = cR
	bZ = cR
b9:
	nx = *(*int32)(unsafe.Add(a, uint32(b+16+dA<<2)))
	as = Fn10126(m, bq, nx)
	a = m.M
	if as == 0 {
		goto ca
	}
	cS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch dA {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
		dB = cS
		cT = bY
		cU = bZ
	}
cd:
	if 1073741823 < dB {
		e = cT
		c = cU
		goto n
	}
	fc = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		e = cT
		c = cU
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	e = cT
	c = cU
n:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fe = 1
	ff = fd + fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ff
	if fd < fe {
		dA = ff
		bY = e
		bZ = c
		goto b9
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fg {
		goto al
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fh
	if fh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
al:
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fi + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ny = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = m.G27
	if ny != nz {
		av = 0
		cV = -2147483647
		cW = e7
		goto M
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fj + 1
cf:
	fk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fk {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fk + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = 2
	dE = b + 16
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fl {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	if fm != 0 {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = b0
	cV = dD
	cW = dE
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fn = 0
	aw = Fn10130(m, cX, cW, cV, fn)
	a = m.M
	if av == fn {
		goto N
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fo {
		goto N
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fp
	if fp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	fq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fq {
		goto am
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fr
	if fr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
am:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	if aw != 0 {
		goto ch
	}
	S = 0
	ab = S
	G = fs
	ac = S
	ad = S
	ae = 64
	H = S
	I = S
	J = S
	K = S
	af = S
	ag = S
	ah = S
	ai = S
	aj = S
	ak = e
	al = c
	goto c
f:
	bN = 0
	ab = bN
	G = bD
	ac = bE
	ad = bN
	ae = bF
	H = bG
	I = bH
	J = bI
	K = bJ
	af = bK
	ag = bN
	ah = bN
	ai = bN
	aj = bN
	ak = bL
	al = bM
	goto c
O:
	e5 = 0
	mO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mO {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mP
	if mP != 0 {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bD = cH
	bE = cI
	bF = cJ
	bG = cK
	bH = cL
	bI = cM
	bJ = cN
	bK = e5
	bL = cP
	bM = cQ
	goto f
d:
	mM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mM {
		goto an
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mN
	if mN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	if aU != 0 {
		cH = aN
		cI = aO
		cJ = aP
		cK = aQ
		cL = aR
		cM = aS
		cN = aT
		cO = aU
		cP = aV
		cQ = aW
		goto O
	}
	bD = aN
	bE = aO
	bF = aP
	bG = aQ
	bH = aR
	bI = aS
	bJ = aT
	bK = 0
	bL = aV
	bM = aW
	goto f
ao:
	cG = 0
	aN = cG
	aO = mG
	au = mH
	aP = mI
	aQ = cG
	aR = cG
	aS = cG
	aT = mJ
	aU = cG
	aV = mK
	aW = mL
	goto d
ap:
	mF = 0
	mG = mF
	mH = mB
	mI = mC
	mJ = mF
	mK = mD
	mL = mE
	goto ao
ch:
	nA = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[646])))
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if fu == 0 {
		goto ci
	}
	nC = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, aw, ft)
	a = m.M
	g = nC
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto ck
	}
	mB = aw
	mC = 64
	mD = e
	mE = c
	goto ap
ca:
	mB = bq
	mC = 62
	mD = bY
	mE = bZ
	goto ap
aq:
	fb = cS + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	dB = fb
	cT = e9
	cU = fa
	goto cd
cc:
	if cS <= 1073741823 {
		e9 = as
		fa = bZ
		goto aq
	}
	e = as
	c = bZ
	goto n
cb:
	if cS < 1073741824 {
		e9 = bY
		fa = as
		goto aq
	}
	e = bY
	c = as
	goto n
ci:
	nD = m.Env.PyObject_GetAttr(m, aw, ft)
	a = m.M
	g = nD
	goto cj
ck:
	fv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
cl:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	br = m.Env.PyObject_VectorcallMethod(m, nF, b+16, int32(-2147483647), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fy {
		goto as
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dF = 66
	if br == 0 {
		V = b1
		W = dF
		goto b
	}
	fA = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[648])))
	dG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[649])))
	nH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dG, nH)
	a = m.M
	if b2 == 0 {
		goto cm
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fB {
		X = b2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB + 1
	X = b2
at:
	fE = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[648])))
	dH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[650])))
	nM = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, nL, dH, nM)
	a = m.M
	if b3 == 0 {
		goto cn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fF {
		Y = b3
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF + 1
	Y = b3
au:
	fI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[648])))
	dI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[651])))
	nR = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, dI, nR)
	a = m.M
	if b4 == 0 {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fJ {
		Z = b4
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fJ + 1
	Z = b4
av:
	fM = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[648])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[652])))
	nW = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, nV, dJ, nW)
	a = m.M
	if b5 == 0 {
		goto cp
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fN {
		aa = b5
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN + 1
	aa = b5
aw:
	dK = 0
	am = m.Env.PySet_New(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	fQ = 66
	if am == dK {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = dK
		e3 = Y
		goto P
	}
	fR = 0
	n0 = m.Env.PySet_Add(m, am, X)
	a = m.M
	if n0 < fR {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = fR
		e3 = Y
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	fU = 0
	n1 = m.Env.PySet_Add(m, am, Y)
	a = m.M
	if fU <= n1 {
		goto cq
	}
	fV = 0
	cH = Z
	cI = g
	cJ = 66
	cK = aa
	cL = fU
	cM = fV
	cN = fV
	cO = Y
	cP = e
	cQ = c
	goto O
g:
	e4 = 0
	bD = cC
	bE = g
	bF = cD
	bG = cE
	bH = cF
	bI = e4
	bJ = e4
	bK = e4
	bL = e
	bM = c
	goto f
b:
	mA = 0
	cC = V
	cD = W
	cE = mA
	cF = mA
	goto g
cm:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cr
	}
	nI = m.G13
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, fC, nJ)
	a = m.M
	if nK == 0 {
		V = b1
		W = dF
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fD = Fn10136(m, dG)
	a = m.M
	if fD == 0 {
		V = b1
		W = dF
		goto b
	}
	X = fD
	goto at
ay:
	mG = g
	mH = X
	mI = 66
	mJ = 0
	mK = e
	mL = c
	goto ao
cn:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cs
	}
	nN = m.G13
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_GivenExceptionMatches(m, fG, nO)
	a = m.M
	if nP == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fH = Fn10136(m, dH)
	a = m.M
	if fH == 0 {
		goto ay
	}
	Y = fH
	goto au
h:
	aN = 0
	aO = g
	au = cv
	aP = cw
	aQ = cx
	aR = cy
	aS = cz
	aT = cA
	aU = cB
	aV = e
	aW = c
	goto d
az:
	dv = 0
	cv = X
	cw = 66
	cx = dv
	cy = dv
	cz = dv
	cA = dv
	cB = Y
	goto h
co:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto ct
	}
	nS = m.G13
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, fK, nT)
	a = m.M
	if nU == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fL = Fn10136(m, dI)
	a = m.M
	if fL == 0 {
		goto az
	}
	Z = fL
	goto av
aA:
	du = 0
	aN = Z
	aO = g
	au = X
	aP = 66
	aQ = du
	aR = du
	aS = du
	aT = du
	aU = Y
	aV = e
	aW = c
	goto d
cp:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cu
	}
	nX = m.G13
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, fO, nY)
	a = m.M
	if nZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fP = Fn10136(m, dJ)
	a = m.M
	if fP == 0 {
		goto aA
	}
	aa = fP
	goto aw
P:
	mz = 0
	aN = eY
	aO = g
	au = eZ
	aP = e0
	aQ = e1
	aR = mz
	aS = mz
	aT = e2
	aU = e3
	aV = e
	aW = c
	goto d
cq:
	fW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	fY = 0
	cY = 66
	n2 = m.Env.PySet_Add(m, am, Z)
	a = m.M
	if n2 < fY {
		cC = Z
		cD = cY
		cE = aa
		cF = fY
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fZ {
		goto aC
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0
	if f0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	f1 = 0
	n3 = m.Env.PySet_Add(m, am, aa)
	a = m.M
	if n3 < f1 {
		dr = cY
		ds = aa
		dt = f1
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto aD
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	an = m.Env.PyNumber_And(m, br, am)
	a = m.M
	if an != 0 {
		goto cv
	}
	V = 0
	W = cY
	goto b
o:
	cC = 0
	cD = dr
	cE = ds
	cF = dt
	goto g
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f4 {
		goto aE
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f5
	if f5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n4 = m.G22
	if an == n4 {
		goto aG
	}
	n5 = m.G21
	if an == n5 {
		goto aG
	}
	n6 = m.G5
	if an != n6 {
		goto cw
	}
aG:
	n7 = m.G22
	ga = base.B2i32(an == n7)
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	if ga == 0 {
		goto cy
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[653])))
	gd = Fn10127(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	b6 = 67
	if gd == cZ {
		eW = b6
		eX = cZ
		goto Q
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[649])))
	L = Fn10127(m, ob)
	a = m.M
	if L != 0 {
		goto cz
	}
	gg = 0
cA:
	c1 = 0
	bD = gg
	bE = g
	bF = 68
	bG = cZ
	bH = c1
	bI = c1
	bJ = c1
	bK = c1
	bL = e
	bM = c
	goto f
cw:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if f9 < f8 {
		dr = cY
		ds = an
		dt = f8
		goto o
	}
	ga = f9
	goto cx
Q:
	my = 0
	cC = my
	cD = eW
	cE = eX
	cF = my
	goto g
cy:
	pD = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[654])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(pE)+76))
	if g8 == 0 {
		goto cB
	}
	pF = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, l1)
	a = m.M
	g9 = pF
cC:
	dZ = 0
	if dZ <= g9 {
		goto cD
	}
	V = dZ
	W = 72
	goto b
p:
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[650])))
	N = Fn10127(m, oq)
	a = m.M
	if N != 0 {
		goto cE
	}
	gk = 0
cF:
	dO = 0
	cH = gk
	cI = g
	cJ = 68
	cK = 0
	cL = dO
	cM = dO
	cN = dO
	cO = n
	cP = e
	cQ = c
	goto O
aI:
	if 1073741823 < dM {
		n = c2
		goto p
	}
	gh = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gh
	if gh != 0 {
		n = c2
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = c2
	goto p
cG:
	oo = *(*int32)(unsafe.Add(a, uint32(L)))
	dM = oo
	c2 = c0
	goto aI
cz:
	dL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oc = m.G26
	if dL != oc {
		goto cH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if ge <= 1073741823 {
		goto cI
	}
	n = L
	goto p
cH:
	od = m.G24
	if dL != od {
		goto cJ
	}
	oe = m.G24
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	c0 = og
aJ:
	if c0 != 0 {
		goto cG
	}
	gg = L
	goto cA
cI:
	gf = ge + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	dM = gf
	c2 = L
	goto aI
cJ:
	oh = m.G25
	if dL == oh {
		oi = m.G25
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		c0 = ok
		goto aJ
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[655])))
	on = m.Env.PyObject_Format(m, L, om)
	a = m.M
	c0 = on
	goto aJ
q:
	ax = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[651])))
	O = Fn10127(m, oF)
	a = m.M
	if O != 0 {
		goto cK
	}
	dQ = 0
	cv = r
	cw = 68
	cx = ax
	cy = dQ
	cz = dQ
	cA = dQ
	cB = n
	goto h
aK:
	if 1073741823 < dP {
		r = c4
		goto q
	}
	gl = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gl
	if gl != 0 {
		r = c4
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = c4
	goto q
cL:
	oD = *(*int32)(unsafe.Add(a, uint32(N)))
	c4 = c3
	dP = oD
	goto aK
cE:
	dN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	or = m.G26
	if dN != or {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	if gi <= 1073741823 {
		goto cN
	}
	r = N
	goto q
cM:
	os = m.G24
	if dN != os {
		goto cO
	}
	ot = m.G24
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+44))
	ov = m.T0[ou].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	c3 = ov
aL:
	if c3 != 0 {
		goto cL
	}
	gk = N
	goto cF
cN:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	c4 = N
	dP = gj
	goto aK
cO:
	ow = m.G25
	if dN == ow {
		ox = m.G25
		oy = *(*int32)(unsafe.Add(a, uint32(ox)+44))
		oz = m.T0[oy].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		c3 = oz
		goto aL
	}
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[655])))
	oC = m.Env.PyObject_Format(m, N, oB)
	a = m.M
	c3 = oC
	goto aL
cK:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oG = m.G26
	if dR != oG {
		goto cP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if gm <= 1073741823 {
		goto cQ
	}
	x = O
R:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[652])))
	P = Fn10127(m, oU)
	a = m.M
	if P != 0 {
		goto cR
	}
	gq = 0
	cv = r
	cw = 68
	cx = ax
	cy = x
	cz = gq
	cA = gq
	cB = n
	goto h
aM:
	if 1073741823 < dS {
		x = c6
		goto R
	}
	gp = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gp
	if gp != 0 {
		x = c6
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = c6
	goto R
cP:
	oH = m.G24
	if dR != oH {
		goto cS
	}
	oI = m.G24
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+44))
	oK = m.T0[oJ].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	c5 = oK
aN:
	if c5 != 0 {
		goto cT
	}
	eY = O
	eZ = r
	e0 = 68
	e1 = ax
	e2 = 0
	e3 = n
	goto P
cQ:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = gn
	c6 = O
	dS = gn
	goto aM
cS:
	oL = m.G25
	if dR == oL {
		oM = m.G25
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		c5 = oO
		goto aN
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[655])))
	oR = m.Env.PyObject_Format(m, O, oQ)
	a = m.M
	c5 = oR
	goto aN
cT:
	oS = *(*int32)(unsafe.Add(a, uint32(O)))
	c6 = c5
	dS = oS
	goto aM
cR:
	dT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oV = m.G26
	if dT != oV {
		goto cU
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if gr <= 1073741823 {
		goto cV
	}
	Q = P
S:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[656])))
	ay = Fn10127(m, o9)
	a = m.M
	if ay != 0 {
		goto cW
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = 0
	cB = n
	goto h
aO:
	if 1073741823 < dU {
		Q = c8
		goto S
	}
	gu = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gu
	if gu != 0 {
		Q = c8
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = c8
	goto S
cU:
	oW = m.G24
	if dT != oW {
		goto cX
	}
	oX = m.G24
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+44))
	oZ = m.T0[oY].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c7 = oZ
aP:
	if c7 != 0 {
		goto cY
	}
	gt = 0
	aN = P
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = gt
	aT = gt
	aU = n
	aV = e
	aW = c
	goto d
cV:
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	c8 = P
	dU = gs
	goto aO
cX:
	o0 = m.G25
	if dT == o0 {
		o1 = m.G25
		o2 = *(*int32)(unsafe.Add(a, uint32(o1)+44))
		o3 = m.T0[o2].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		c7 = o3
		goto aP
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[655])))
	o6 = m.Env.PyObject_Format(m, P, o5)
	a = m.M
	c7 = o6
	goto aP
cY:
	o7 = *(*int32)(unsafe.Add(a, uint32(P)))
	c8 = c7
	dU = o7
	goto aO
cW:
	pa = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[657])))
	pb = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if gw == 0 {
		goto cZ
	}
	pc = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ay, gv)
	a = m.M
	F = pc
c0:
	if F != 0 {
		goto c1
	}
	aN = ay
	aO = g
	au = r
	aP = 69
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
cZ:
	pd = m.Env.PyObject_GetAttr(m, ay, gv)
	a = m.M
	F = pd
	goto c0
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		goto aQ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gy
	if gy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pe = m.G26
	if dV != pe {
		goto c2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(F)))
	if gz <= 1073741823 {
		goto c3
	}
	ao = F
T:
	b7 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pr
	gC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC
	ps = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	pv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	pw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	px = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	py = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gD = py + (px + (pw + pv)) + pz + 81
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	b8 = 25
	b9 = 31
	ca = 2
	cb = 7
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gJ = gE<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gE)>>(uint(ca)%32))&cb | (gF<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gF)>>(uint(ca)%32))&cb | (gG<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gG)>>(uint(ca)%32))&cb | (gH<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gH)>>(uint(ca)%32))&cb | (gI<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gI)>>(uint(ca)%32))&cb))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gJ
	cc = Fn10213(m, b+16, 11, gD, gJ)
	a = m.M
	if cc != 0 {
		goto c4
	}
	aN = ao
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
aR:
	if 1073741823 < dW {
		ao = da
		goto T
	}
	gB = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		ao = da
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ao = da
	goto T
c2:
	pf = m.G24
	if dV != pf {
		goto c5
	}
	pg = m.G24
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+44))
	pi = m.T0[ph].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c9 = pi
aS:
	if c9 != 0 {
		goto c6
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = F
	cB = n
	goto h
c3:
	gA = gz + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = gA
	dW = gA
	da = F
	goto aR
c5:
	pj = m.G25
	if dV == pj {
		pk = m.G25
		pl = *(*int32)(unsafe.Add(a, uint32(pk)+44))
		pm = m.T0[pl].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		c9 = pm
		goto aS
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[655])))
	pp = m.Env.PyObject_Format(m, F, po)
	a = m.M
	c9 = pp
	goto aS
c6:
	pq = *(*int32)(unsafe.Add(a, uint32(F)))
	dW = pq
	da = c9
	goto aR
c4:
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto aT
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	gQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	pB = m.G27
	if pA == pB {
		goto c7
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cd = aX
	gY = -2147483647
	dX = pC
	gZ = b + 8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	g0 = 0
	ce = Fn10130(m, cd, gZ, gY, g0)
	a = m.M
	Fn10115(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aZ:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if ce == dY {
		eW = b6
		eX = dY
		goto Q
	}
	dd = 0
	Fn10214(m, ce, dd)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g5 {
		V = dd
		W = b6
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = g6
	if g6 != 0 {
		V = dd
		W = b6
		goto b
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	V = dd
	W = b6
	goto b
c7:
	db = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gU {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gU + 1
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gV + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	gW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gW {
		goto a0
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gX
	if gX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	cd = dc
	gY = 2
	dX = db
	gZ = b + 4
	goto c8
cB:
	pG = m.Env.PyObject_SetAttr(m, l0, g7, l1)
	a = m.M
	g9 = pG
	goto cC
cD:
	ha = 73
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		V = dZ
		W = ha
		goto b
	}
	pH = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[663])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pI)+76))
	if hc == 0 {
		goto db
	}
	pJ = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, l0, hb, aY)
	a = m.M
	hd = pJ
dc:
	he = 0
	if hd < he {
		dr = ha
		ds = aY
		dt = he
		goto o
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hf {
		goto a1
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hg
	if hg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	hh = 74
	hi = 0
	aZ = m.Env.PySet_New(m, hi)
	a = m.M
	if aZ != 0 {
		goto dd
	}
	hj = 0
	cC = hj
	cD = hh
	cE = hj
	cF = hi
	goto g
db:
	pK = m.Env.PyObject_SetAttr(m, l0, hb, aY)
	a = m.M
	hd = pK
	goto dc
dd:
	pL = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[664])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(pM)+76))
	if hl == 0 {
		goto de
	}
	pN = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, l0, hk, aZ)
	a = m.M
	hm = pN
df:
	hn = 0
	if hm < hn {
		dr = hh
		ds = aZ
		dt = hn
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[665])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[666])))
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pP)+76))
	if ht == 0 {
		goto dg
	}
	pQ = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, l0, hs, hr)
	a = m.M
	hu = pQ
dh:
	hv = 0
	if hv <= hu {
		goto di
	}
	V = hv
	W = 75
	goto b
de:
	pO = m.Env.PyObject_SetAttr(m, l0, hk, aZ)
	a = m.M
	hm = pO
	goto df
dg:
	pR = m.Env.PyObject_SetAttr(m, l0, hs, hr)
	a = m.M
	hu = pR
	goto dh
di:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[667])))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[668])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if hz == 0 {
		goto dj
	}
	pT = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, l0, hy, hx)
	a = m.M
	hA = pT
dk:
	hB = 0
	if hB <= hA {
		goto dl
	}
	V = hB
	W = 76
	goto b
dj:
	pU = m.Env.PyObject_SetAttr(m, l0, hy, hx)
	a = m.M
	hA = pU
	goto dk
dl:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	hC = 78
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[669])))
	az = Fn10127(m, pW)
	a = m.M
	if az == d0 {
		eW = hC
		eX = d0
		goto Q
	}
	pX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pY = m.G27
	if pX == pY {
		goto dm
	}
	a0 = az
	ch = 0
	de = -2147483647
	df = e7
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	hH = 0
	T = Fn10130(m, a0, df, de, hH)
	a = m.M
	Fn10115(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hI {
		goto a3
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hJ
	if hJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a3:
	d3 = 0
	if T == d3 {
		V = d3
		W = hC
		goto b
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto dn
	}
	ap = 0
	ab = ap
	G = d3
	ac = g
	ad = ap
	ae = 81
	H = ap
	I = ap
	J = ap
	K = ap
	af = ap
	ag = ap
	ah = ap
	ai = ap
	aj = T
	ak = e
	al = c
	goto c
dm:
	cf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hE + 1
dp:
	d1 = 2
	d2 = b + 16
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a0 = cf
	ch = cg
	de = d1
	df = d2
	goto U
dn:
	pZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[670])))
	hK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hK {
		d5 = d4
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hK + 1
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[670])))
	d5 = p1
dq:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hL
	p2 = m.G5
	if g != p2 {
		goto dr
	}
	hM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM + 19817
	p3 = m.G4
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, hM+122409, b)
	a = m.M
	p6 = m.G5
	hN = p6
	hO = 82
ds:
	aB = 0
	ab = aB
	G = hL
	ac = hN
	ad = aB
	ae = hO
	H = d5
	I = aB
	J = aB
	K = aB
	af = aB
	ag = aB
	ah = aB
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dt:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	y = R
	z = R
	A = d5
	B = R
	C = R
	D = R
	d7 = R
	a1 = R
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
e:
	hP = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qb = Fn10216(m, aA, p9, b+76, b+72, b+68, qa)
	a = m.M
	switch qb + 1 {
	case 0:
		ab = o
		G = R
		ac = g
		ad = p
		ae = d6
		H = f
		I = hP
		J = hP
		K = aA
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	case 1:
		goto du
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == hS {
		goto W
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hT {
		goto W
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hU
	if hU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hV + 1
dv:
	if q == 0 {
		goto X
	}
	hW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	hY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qc = m.G24
	qd = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[671])))
	if hY != qc {
		goto dw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d8&1 == 0 {
		goto dx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hZ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	U = bs
dz:
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jh {
		goto a4
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ji
	if ji != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	rd = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[672])))
	re = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if jk == 0 {
		goto dA
	}
	rf = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, d, jj)
	a = m.M
	bd = rf
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if bd == 0 {
		goto a5
	}
	rh = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[673])))
	ri = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if jm == 0 {
		goto dC
	}
	rj = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, d, jl)
	a = m.M
	be = rj
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto a5
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jn {
		goto a6
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jo
	if jo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jp {
		goto a7
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jq
	if jq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a7:
	if bd != be {
		goto dE
	}
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[674])))
	eo = Fn10127(m, rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	if eo != 0 {
		h = eo
		goto a8
	}
	eN = 84
	eO = U
a9:
	mw = 0
	eP = R
	eQ = eN
	eR = eO
	eS = mw
	eT = mw
	eU = j
	eV = s
ba:
	ab = k
	G = eP
	ac = g
	ad = d
	ae = eQ
	H = eR
	I = eS
	J = eT
	K = aA
	af = eU
	ag = eV
	ah = f
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dr:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[675])))
	aA = Fn10215(m, g, 0, p8, b+4, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d6 = 82
	if aA != 0 {
		goto dt
	}
	hN = g
	hO = d6
	goto ds
a5:
	mx = 0
	eP = R
	eQ = 83
	eR = U
	eS = mx
	eT = mx
	eU = j
	eV = s
	goto ba
bb:
	eP = mr
	eQ = ms
	eR = U
	eS = mt
	eT = mu
	eU = mv
	eV = h
	goto ba
Y:
	mq = 0
	mr = R
	ms = 88
	mt = mq
	mu = mq
	mv = j
	goto bb
a:
	mr = t
	ms = u
	mt = v
	mu = w
	mv = l
	goto bb
bc:
	t = mo
	u = 89
	v = mp
	w = 0
	goto a
bd:
	mo = R
	mp = 0
	goto bc
Z:
	t = eL
	u = 92
	v = eM
	w = 0
	goto a
be:
	eL = 0
	eM = di
	goto Z
bf:
	eL = aG
	eM = mn
	goto Z
bg:
	t = ml
	u = 94
	v = mm
	w = 0
	goto a
bh:
	ml = bi
	mm = mk
	goto bg
aa:
	t = eJ
	u = 97
	v = eK
	w = 0
	goto a
dF:
	eJ = 0
	eK = dm
	goto aa
du:
	h4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h4 {
		goto bi
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h5
	if h5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	if aq != 0 {
		goto r
	}
	qn = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[666])))
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if h9 == 0 {
		goto dG
	}
	qp = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, l0, h8)
	a = m.M
	a3 = qp
dH:
	ia = 111
	if a3 == 0 {
		cn = ia
		goto i
	}
	ib = 0
	ic = m.Env.PyDict_Contains(m, i, a3)
	a = m.M
	if ic < ib {
		ck = ia
		cl = a3
		cm = ib
		goto j
	}
	id = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < id {
		goto bk
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ie
	if ie != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	if ic != 1 {
		goto r
	}
	ig = 112
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[649])))
	a4 = Fn10127(m, qs)
	a = m.M
	if a4 == 0 {
		cn = ig
		goto i
	}
	qt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[666])))
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ii == 0 {
		goto dI
	}
	qv = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, a4)
	a = m.M
	ij = qv
dJ:
	ik = 0
	if ij < ik {
		ck = ig
		cl = a4
		cm = ik
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < il {
		goto r
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = im
	if im != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if aC != 0 {
		goto s
	}
	qx = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[668])))
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if io == 0 {
		goto dK
	}
	qz = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	a5 = qz
dL:
	ip = 115
	if a5 == 0 {
		cn = ip
		goto i
	}
	iq = 0
	ir = m.Env.PyDict_Contains(m, i, a5)
	a = m.M
	if ir < iq {
		ck = ip
		cl = a5
		cm = iq
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < is {
		goto bl
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = it
	if it != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bl:
	if ir != 1 {
		goto s
	}
	iu = 116
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[650])))
	a6 = Fn10127(m, qC)
	a = m.M
	if a6 == 0 {
		cn = iu
		goto i
	}
	qD = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[668])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qE)+76))
	if iw == 0 {
		goto dM
	}
	qF = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, l0, iv, a6)
	a = m.M
	ix = qF
dN:
	iy = 0
	if ix < iy {
		ck = iu
		cl = a6
		cm = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if aq != 0 {
		goto t
	}
	d9 = 120
	ci = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[676])))
	a7 = Fn10127(m, qI)
	a = m.M
	if a7 == ci {
		goto bm
	}
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[674])))
	bt = Fn10127(m, qK)
	a = m.M
	if bt == 0 {
		co = ci
		cp = d9
		cq = a7
		goto k
	}
	ea = Fn10128(m, a7, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ea
	if ea == 0 {
		eh = ci
		ei = a7
		ej = bt
		goto bn
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto bo
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	iD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iD {
		goto bp
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iE
	if iE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bp:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ea
	qL = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < iF {
		goto dO
	}
	qM = m.G5
	*(*int32)(unsafe.Add(a, uint32(qM))) = iF + 1
dO:
	qN = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = qN
	qO = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[666])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if iH == 0 {
		goto dP
	}
	qQ = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	a8 = qQ
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto dR
	}
	eh = ci
	ei = 0
	ej = at
bn:
	je = 0
	ab = o
	G = eh
	ac = g
	ad = p
	ae = d9
	H = ei
	I = je
	J = je
	K = ej
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 != 0 {
		U = a2
		goto dz
	}
	eN = d6
	eO = f
	goto a9
dS:
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h0 != 0 {
		goto dT
	}
	h3 = h2
dU:
	qm = m.Env.PyLong_FromLong(m, h3+1)
	a = m.M
	a2 = qm
	goto l
dw:
	qj = m.G25
	if hY != qj {
		goto dV
	}
	tp = *(*float64)(unsafe.Add(a, uint32(f)+8))
	qk = m.Env.PyFloat_FromDouble(m, base.F64_add(tp, float64(1)))
	a = m.M
	a2 = qk
	goto l
dx:
	h0 = d8 & 2
	h1 = int32(uint32(d8) >> 3)
	if h1 == 1 {
		goto dS
	}
	if h1 != 2 {
		goto dW
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	np = tn<<30 | to
	if h0 != 0 {
		goto dX
	}
	nq = np
dY:
	qe = m.Env.PyLong_FromLongLong(m, nq+1)
	a = m.M
	a2 = qe
	goto l
dW:
	qf = m.G24
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, f, bs)
	a = m.M
	a2 = qi
	goto l
dX:
	nq = 0 - np
	goto dY
dV:
	ql = m.Env.PyNumber_Add(m, f, bs)
	a = m.M
	a2 = ql
	goto l
dT:
	h3 = 0 - h2
	goto dU
ab:
	jg = 0
	ab = o
	G = ek
	ac = g
	ad = p
	ae = el
	H = em
	I = en
	J = jg
	K = jg
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
k:
	ek = co
	el = cp
	em = cq
	en = 0
	goto ab
i:
	jf = 0
	co = jf
	cp = cn
	cq = jf
	goto k
j:
	ek = 0
	el = ck
	em = cl
	en = cm
	goto ab
dG:
	qq = m.Env.PyObject_GetAttr(m, l0, h8)
	a = m.M
	a3 = qq
	goto dH
dI:
	qw = m.Env.PyObject_SetAttr(m, l0, ih, a4)
	a = m.M
	ij = qw
	goto dJ
dK:
	qA = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	a5 = qA
	goto dL
dM:
	qG = m.Env.PyObject_SetAttr(m, l0, iv, a6)
	a = m.M
	ix = qG
	goto dN
bm:
	co = ci
	cp = d9
	cq = 0
	goto k
t:
	if aC != 0 {
		goto u
	}
	bu = 124
	dg = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[677])))
	a9 = Fn10127(m, qU)
	a = m.M
	if a9 != 0 {
		goto dZ
	}
	iN = 0
	ek = iN
	el = bu
	em = iN
	en = dg
	goto ab
dP:
	qR = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	a8 = qR
	goto dQ
dR:
	iI = 0
	qS = m.Env.PyDict_SetItem(m, i, a8, at)
	a = m.M
	if !(iI <= qS) {
		eh = 0
		ei = iI
		ej = at
		goto bn
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iJ {
		goto bq
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iK
	if iK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iL {
		goto t
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iM
	if iM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto t
ac:
	eg = 0
	ab = o
	G = eg
	ac = g
	ad = p
	ae = bu
	H = eg
	I = ef
	J = eg
	K = a9
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i1 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1 + 1
d0:
	q7 = m.G21
	q8 = m.G22
	if aq != 0 {
		goto d1
	}
	bb = q7
d2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i2 + 1
d3:
	q9 = m.G21
	ra = m.G22
	if aC != 0 {
		goto d4
	}
	bc = q9
d5:
	i3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = i3 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	cj = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	Fn10115(m, l0)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i4 {
		goto br
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i5
	if i5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	i6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bs:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i8
	if cj != 0 {
		goto d7
	}
	co = i8
	cp = 126
	cq = 0
	goto k
dZ:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[674])))
	eb = Fn10127(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	if eb == 0 {
		ef = dg
		goto ac
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[674])))
	ec = Fn10127(m, qY)
	a = m.M
	if ec == 0 {
		ef = dg
		goto ac
	}
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if aD == 0 {
		iO = 0
		ab = o
		G = iO
		ac = g
		ad = p
		ae = bu
		H = ec
		I = dg
		J = iO
		K = a9
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = eb
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = Fn10128(m, a9, aD)
	a = m.M
	if ee == ed {
		ef = ed
		goto ac
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iP {
		goto bt
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iQ
	if iQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	iR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iR {
		goto bu
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS
	if iS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if aE == 0 {
		co = 0
		cp = bu
		cq = ee
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = ee
	qZ = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < iT {
		goto d8
	}
	q0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q0))) = iT + 1
d8:
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = q1
	q2 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[668])))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if iV == 0 {
		goto d9
	}
	q4 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l0, iU)
	a = m.M
	ba = q4
ea:
	if ba == 0 {
		cn = bu
		goto i
	}
	iW = 0
	q6 = m.Env.PyDict_SetItem(m, i, ba, aE)
	a = m.M
	if q6 < iW {
		ck = bu
		cl = ba
		cm = iW
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iX {
		goto bv
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY
	if iY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	iZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto u
d9:
	q5 = m.Env.PyObject_GetAttr(m, l0, iU)
	a = m.M
	ba = q5
	goto ea
d1:
	bb = q8
	goto d2
d4:
	bc = ra
	goto d5
d7:
	i9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i9 {
		goto bw
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja
	if ja != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jb = m.G5
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < jc {
		bO = o
		e6 = jb
		bP = g
		bQ = p
		bR = j
		bS = s
		bT = q
		bU = i
		bV = T
		bW = e
		bX = c
		goto ak
	}
	jd = m.G5
	*(*int32)(unsafe.Add(a, uint32(jd))) = jc + 1
	bO = o
	e6 = jd
	bP = g
	bQ = p
	bR = j
	bS = s
	bT = q
	bU = i
	bV = T
	bW = e
	bX = c
	goto ak
dA:
	rg = m.Env.PyObject_GetAttr(m, d, jj)
	a = m.M
	bd = rg
	goto dB
dC:
	rk = m.Env.PyObject_GetAttr(m, d, jl)
	a = m.M
	be = rk
	goto dD
a8:
	Fn10115(m, s)
	a = m.M
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	rn = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[679])))
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if jt == jr {
		goto eb
	}
	rp = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, d, js)
	a = m.M
	bf = rp
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf == 0 {
		goto Y
	}
	rr = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[673])))
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rs)+72))
	if jv == 0 {
		goto ed
	}
	rt = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, d, ju)
	a = m.M
	bv = rt
ee:
	if bv == 0 {
		goto Y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jy {
		goto by
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jz
	if jz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	if bf != bv {
		goto ef
	}
	jA = m.G47
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < jB {
		l = jA
		goto bz
	}
	jC = m.G47
	*(*int32)(unsafe.Add(a, uint32(jC))) = jB + 1
	l = jC
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if j == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	rz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[680])))
	rA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jI == 0 {
		goto eg
	}
	rB = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, d, jH)
	a = m.M
	er = rB
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er == 0 {
		goto bd
	}
	rD = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[681])))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(rE)+72))
	if jK == 0 {
		goto ei
	}
	rF = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, c, jJ)
	a = m.M
	bg = rF
ej:
	if bg == 0 {
		goto bd
	}
	jL = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jM = Fn10217(m, dh, bg)
	a = m.M
	if jL <= jM {
		goto ek
	}
	mo = bg
	mp = jL
	goto bc
dE:
	ep = Fn10128(m, T, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	if ep != 0 {
		h = ep
		goto a8
	}
	eN = 86
	eO = U
	goto a9
eb:
	rq = m.Env.PyObject_GetAttr(m, d, js)
	a = m.M
	bf = rq
	goto ec
ed:
	ru = m.Env.PyObject_GetAttr(m, d, ju)
	a = m.M
	bv = ru
	goto ee
ef:
	rv = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[679])))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jE == 0 {
		goto el
	}
	rx = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, d, jD)
	a = m.M
	eq = rx
em:
	if eq == 0 {
		goto Y
	}
	l = eq
	goto bz
el:
	ry = m.Env.PyObject_GetAttr(m, d, jD)
	a = m.M
	eq = ry
	goto em
eg:
	rC = m.Env.PyObject_GetAttr(m, d, jH)
	a = m.M
	er = rC
	goto eh
ei:
	rG = m.Env.PyObject_GetAttr(m, c, jJ)
	a = m.M
	bg = rG
	goto ej
ek:
	jN = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jN {
		goto bA
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jO
	if jO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jP {
		goto bB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jQ
	if jQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bB:
	if jM == 0 {
		goto en
	}
	rH = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[663])))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jS == 0 {
		goto eo
	}
	rJ = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	bh = rJ
ep:
	if bh != 0 {
		goto eq
	}
	jT = 0
	jV = jT
	jW = jT
er:
	t = jV
	u = 90
	v = jW
	w = 0
	goto a
ae:
	goto dF
m:
	y = k
	z = d
	A = U
	B = l
	C = h
	D = f
	d7 = ct
	a1 = cu
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
	goto e
en:
	r2 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[680])))
	r3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(r3)+72))
	if ks == 0 {
		goto es
	}
	r4 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, d, kr)
	a = m.M
	bi = r4
et:
	kt = 0
	if bi != 0 {
		goto eu
	}
	ml = 0
	mm = kt
	goto bg
eo:
	rK = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	bh = rK
	goto ep
ev:
	jX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jX {
		goto bC
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jY
	if jY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	aF = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aF != 0 {
		goto ew
	}
	jZ = 0
	j3 = jZ
	j4 = jZ
ex:
	t = j3
	u = 91
	v = j4
	w = 0
	goto a
eq:
	jU = 0
	rL = m.Env.PyObject_SetItem(m, bh, f, k)
	a = m.M
	if jU <= rL {
		goto ev
	}
	jV = bh
	jW = jU
	goto er
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	di = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[676])))
	bw = Fn10127(m, rO)
	a = m.M
	if bw == di {
		goto be
	}
	rP = m.G26
	es = Fn10128(m, bw, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	if es != 0 {
		goto ez
	}
	eL = bw
	eM = di
	goto Z
ew:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j0 + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = h
	j1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j1 + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = l
	j2 = 0
	rM = m.Env.PyDict_SetItem(m, i, k, aF)
	a = m.M
	if j2 <= rM {
		goto ey
	}
	j3 = aF
	j4 = j2
	goto ex
ez:
	j7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bE:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = es
	rQ = m.G5
	j9 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < j9 {
		goto eC
	}
	rR = m.G5
	*(*int32)(unsafe.Add(a, uint32(rR))) = j9 + 1
eC:
	rS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = rS
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[651])))
	bx = Fn10127(m, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	if bx == 0 {
		mn = di
		goto bf
	}
	ka = 0
	rV = m.Env.PyDict_SetItem(m, i, bx, aG)
	a = m.M
	if rV < ka {
		mn = ka
		goto bf
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kb {
		goto bF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kc
	if kc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kd {
		goto bG
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ke
	if ke != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bG:
	rW = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[664])))
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kg == 0 {
		goto eD
	}
	rY = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l0, kf)
	a = m.M
	ar = rY
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		goto eF
	}
	kh = 0
	kn = kh
	ko = kh
eG:
	t = kn
	u = 93
	v = ko
	w = 0
	goto a
eD:
	rZ = m.Env.PyObject_GetAttr(m, l0, kf)
	a = m.M
	ar = rZ
	goto eE
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kp {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kq
	if kq != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	ct = aC
	cu = aq
	goto m
eF:
	ki = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ki {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[682])))
	kj = 0
	dj = m.Env.PyObject_VectorcallMethod(m, r1, b+16, int32(-2147483646), kj)
	a = m.M
	Fn10115(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kk {
		goto bH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kl
	if kl != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bH:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = km
	if dj != 0 {
		goto eH
	}
	kn = 0
	ko = km
	goto eG
es:
	r5 = m.Env.PyObject_GetAttr(m, d, kr)
	a = m.M
	bi = r5
	goto et
eu:
	r6 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[683])))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if kv == 0 {
		goto eJ
	}
	r8 = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, c, ku)
	a = m.M
	bj = r8
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if bj == 0 {
		mk = kt
		goto bh
	}
	kw = 0
	kx = Fn10217(m, bi, bj)
	a = m.M
	if kx < kw {
		mk = kw
		goto bh
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ky {
		goto bI
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kz
	if kz != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kA {
		goto bJ
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kB
	if kB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bJ:
	if kx == 0 {
		goto eL
	}
	sa = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[663])))
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if kD == 0 {
		goto eM
	}
	sc = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	dk = sc
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	if dk != 0 {
		goto eO
	}
	kE = 0
	kF = kE
	kG = kE
eP:
	t = kF
	u = 95
	v = kG
	w = 0
	goto a
eJ:
	r9 = m.Env.PyObject_GetAttr(m, c, ku)
	a = m.M
	bj = r9
	goto eK
eL:
	sq = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[680])))
	sr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(sr)+72))
	if kY == 0 {
		goto eQ
	}
	ss = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, d, kX)
	a = m.M
	ew = ss
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	kZ = 0
	if ew == kZ {
		goto bK
	}
	su = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[684])))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if k1 == 0 {
		goto eS
	}
	sw = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, c, k0)
	a = m.M
	bk = sw
eT:
	if bk == 0 {
		goto bK
	}
	k2 = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k3 = Fn10217(m, dn, bk)
	a = m.M
	if k2 <= k3 {
		goto eU
	}
	mi = bk
	mj = k2
eV:
	t = mi
	u = 98
	v = mj
	w = 0
	goto a
eM:
	sd = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	dk = sd
	goto eN
eW:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kH = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kH {
		goto bL
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = kI
	if kI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bL:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	if dl == 0 {
		kL = et
		goto eX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kJ {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kJ + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = h
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		by = dl
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
	sf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	by = sf
eZ:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = l
	dm = 0
	sg = m.Env.PyDict_SetItem(m, i, k, by)
	a = m.M
	if dm <= sg {
		goto e0
	}
	kL = dm
eX:
	kM = 0
	t = kM
	u = 96
	v = kL
	w = kM
	goto a
eO:
	et = 0
	se = m.Env.PyObject_SetItem(m, dk, f, k)
	a = m.M
	if et <= se {
		goto eW
	}
	kF = 0
	kG = et
	goto eP
e0:
	kN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kN {
		goto bM
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kO
	if kO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bM:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[676])))
	bz = Fn10127(m, si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	if bz == 0 {
		goto ae
	}
	sj = m.G26
	ev = Fn10128(m, bz, sj)
	a = m.M
	if ev == 0 {
		goto ae
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kP {
		goto bN
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kQ
	if kQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bN:
	aH = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	if aH == 0 {
		eJ = ev
		eK = dm
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ev
	sk = m.G5
	kR = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < kR {
		goto e1
	}
	sl = m.G5
	*(*int32)(unsafe.Add(a, uint32(sl))) = kR + 1
e1:
	sm = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = sm
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[652])))
	bA = Fn10127(m, so)
	a = m.M
	if bA == 0 {
		goto ae
	}
	kS = 0
	sp = m.Env.PyDict_SetItem(m, i, bA, aH)
	a = m.M
	if !(kS <= sp) {
		eJ = bA
		eK = kS
		goto aa
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kT {
		goto bO
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kU
	if kU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bO:
	kV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kV {
		goto bP
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kW
	if kW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ct = aC
	cu = aq
	goto m
eQ:
	st = m.Env.PyObject_GetAttr(m, d, kX)
	a = m.M
	ew = st
	goto eR
bK:
	mi = 0
	mj = kZ
	goto eV
eS:
	sx = m.Env.PyObject_GetAttr(m, c, k0)
	a = m.M
	bk = sx
	goto eT
eU:
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k4 {
		goto bQ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = k5
	if k5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if k3 == 0 {
		goto e2
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aI != 0 {
		goto e3
	}
	k8 = 0
	lc = k8
	ld = k8
e4:
	t = lc
	u = 99
	v = ld
	w = 0
	goto a
e2:
	sz = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[680])))
	sA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sA)+72))
	if lh == 0 {
		goto e5
	}
	sB = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, lg)
	a = m.M
	bl = sB
e6:
	li = 0
	if bl != 0 {
		goto e7
	}
	mg = 0
	mh = li
e8:
	t = mg
	u = 100
	v = mh
	w = 0
	goto a
e9:
	le = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < le {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lf
	if lf != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ct = aC
	cu = aq
	goto m
e3:
	k9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k9 + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = h
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = la + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = l
	lb = 0
	sy = m.Env.PyDict_SetItem(m, i, k, aI)
	a = m.M
	if lb <= sy {
		goto e9
	}
	lc = aI
	ld = lb
	goto e4
e5:
	sC = m.Env.PyObject_GetAttr(m, d, lg)
	a = m.M
	bl = sC
	goto e6
e7:
	sD = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[685])))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if lk == 0 {
		goto fc
	}
	sF = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, c, lj)
	a = m.M
	bm = sF
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if bm == 0 {
		mf = li
		goto bS
	}
	ll = 0
	lm = Fn10217(m, bl, bm)
	a = m.M
	if lm < ll {
		mf = ll
		goto bS
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ln {
		goto bT
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lo
	if lo != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bT:
	lp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lp {
		goto bU
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lq
	if lq != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bU:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lr
	if lm == lr {
		goto fe
	}
	sH = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[666])))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if lt == 0 {
		goto ff
	}
	sJ = m.T0[lt].(func(*base.Module, int32, int32, int32) int32)(m, l0, ls, k)
	a = m.M
	lu = sJ
fg:
	do = 0
	if do <= lu {
		goto fh
	}
	mc = 101
	md = do
fi:
	me = 0
	t = me
	u = mc
	v = md
	w = me
	goto a
fc:
	sG = m.Env.PyObject_GetAttr(m, c, lj)
	a = m.M
	bm = sG
	goto fd
bS:
	mg = bl
	mh = mf
	goto e8
af:
	t = eH
	u = 102
	v = eI
	w = 0
	goto a
ag:
	eH = 0
	eI = do
	goto af
fe:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[686])))
	if sV == 0 {
		goto bV
	}
	sW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[680])))
	sX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if lF == 0 {
		goto fj
	}
	sY = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, d, lE)
	a = m.M
	bn = sY
fk:
	eA = 0
	if bn == eA {
		eG = eA
		goto ah
	}
	s0 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[687])))
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if lH == 0 {
		goto fl
	}
	s2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, lG)
	a = m.M
	bo = s2
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		mb = eA
		goto bW
	}
	lI = 0
	lJ = Fn10217(m, bn, bo)
	a = m.M
	if lJ < lI {
		mb = lI
		goto bW
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lK {
		goto bX
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lL
	if lL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bX:
	lM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lM {
		goto bY
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lN
	if lN != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if lJ != 0 {
		goto bV
	}
	s4 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[680])))
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if lP == 0 {
		goto fn
	}
	s6 = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, d, lO)
	a = m.M
	bp = s6
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	eB = 0
	if bp == eB {
		eG = eB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	cr = m.Env.PyTuple_FromArray(m, b+16, int32(1))
	a = m.M
	if cr == 0 {
		eG = eB
		goto ah
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lQ {
		goto bZ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lR
	if lR != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	s8 = m.G55
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	Fn10214(m, s9, cr)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto b0
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	dp = eC
	dq = 0
ai:
	t = dp
	u = 105
	v = dq
	w = 0
	goto a
ff:
	sK = m.Env.PyObject_SetAttr(m, l0, ls, k)
	a = m.M
	lu = sK
	goto fg
fh:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[688])))
	bB = Fn10127(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	if bB == 0 {
		goto ag
	}
	aJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aJ == 0 {
		goto ag
	}
	lv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lv {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lv + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = h
	sN = m.G47
	lw = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < lw {
		goto fq
	}
	sO = m.G47
	*(*int32)(unsafe.Add(a, uint32(sO))) = lw + 1
fq:
	sP = m.G47
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = sP
	ex = Fn10128(m, bB, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	if ex == 0 {
		eH = aJ
		eI = do
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lz {
		goto b2
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lA
	if lA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b2:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aK == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ex
	sQ = m.G5
	lB = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < lB {
		goto fr
	}
	sR = m.G5
	*(*int32)(unsafe.Add(a, uint32(sR))) = lB + 1
fr:
	sS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = sS
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	sT = m.Env.PyDict_SetItem(m, i, k, aK)
	a = m.M
	if !(ey <= sT) {
		eH = aK
		eI = ey
		goto af
	}
	ez = 1
	lC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lC {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lD
	if lD != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ct = aC
	cu = ez
	goto m
ah:
	dp = 0
	dq = eG
	goto ai
bW:
	dp = bn
	dq = mb
	goto ai
b0:
	dp = eC
	dq = 0
	goto ai
bV:
	ta = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[668])))
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(tb)+76))
	if lV == 0 {
		goto fs
	}
	tc = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, l0, lU, k)
	a = m.M
	lW = tc
ft:
	cs = 0
	if cs <= lW {
		goto fu
	}
	mc = 106
	md = cs
	goto fi
fj:
	sZ = m.Env.PyObject_GetAttr(m, d, lE)
	a = m.M
	bn = sZ
	goto fk
fl:
	s3 = m.Env.PyObject_GetAttr(m, c, lG)
	a = m.M
	bo = s3
	goto fm
fn:
	s7 = m.Env.PyObject_GetAttr(m, d, lO)
	a = m.M
	bp = s7
	goto fo
fs:
	td = m.Env.PyObject_SetAttr(m, l0, lU, k)
	a = m.M
	lW = td
	goto ft
fu:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[677])))
	bC = Fn10127(m, tf)
	a = m.M
	if bC == 0 {
		eF = cs
		goto aj
	}
	aL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aL == 0 {
		goto b3
	}
	tg = m.G26
	lX = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < lX {
		goto fv
	}
	th = m.G26
	*(*int32)(unsafe.Add(a, uint32(th))) = lX + 1
fv:
	ti = m.G26
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = ti
	lY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lY {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lY + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = h
	eD = Fn10128(m, bC, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	if eD == 0 {
		goto b3
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lZ {
		goto b4
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l3
	if l3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b4:
	l4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < l4 {
		goto b5
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = l5
	if l5 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b5:
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	if aM == 0 {
		eF = cs
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eD
	tj = m.G5
	l6 = *(*int32)(unsafe.Add(a, uint32(tj)))
	if 1073741823 < l6 {
		goto fx
	}
	tk = m.G5
	*(*int32)(unsafe.Add(a, uint32(tk))) = l6 + 1
fx:
	tl = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = tl
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	tm = m.Env.PyDict_SetItem(m, i, k, aM)
	a = m.M
	if tm < eE {
		eF = eE
		goto aj
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < l7 {
		goto b6
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = l8
	if l8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ct = 1
	cu = aq
	goto m
b7:
	t = l9
	u = 107
	v = ma
	w = 0
	goto a
aj:
	l9 = 0
	ma = eF
	goto b7
b3:
	l9 = bC
	ma = cs
	goto b7
}
func Fn10975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var nn, b, eE, no, np, nq, eF, nr, eG, ns, nt, T, nu, eH, nv, eI int32
	var nw, nx, ar, eJ, eK, eL, ny, nz, bL, eM, eN, eO, eP, cL, nA, nB int32
	var nC, eQ, nD, eR, nE, nF, U, nG, eS, nH, eT, nI, nJ, as, eU, eV int32
	var eW, eX, nK, dk, nL, bM, eY, eZ, nM, nN, nO, e0, bh, e1, e2, e3 int32
	var e4, nP, nQ, nR, cM, nS, nT, cN, nU, nV, H, nW, e5, nX, e6, nY int32
	var nZ, t, dl, dm, n0, e7, e8, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var oa, ob, cO, e9, fa, oc, dn, cP, fb, I, od, fc, oe, fd, of, og int32
	var u, do, oh, fe, ff, oi, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var cQ, fg, ot, dp, cR, fh, Q, dq, ou, ov, ow, fi, ox, oy, fj, fk int32
	var fl, fm, fn, bN, fo, fp, fq, fr, oz, oA, dr, ds, fs, ft, fu, fv int32
	var fw, dt, bO, fx, bP, fy, fz, fA, fB, bi, fC, fD, oB, fE, oC, fF int32
	var oD, oE, J, oF, oG, oH, oI, fG, fH, fI, fJ, fK, fL, oJ, fM, oK int32
	var fN, oL, oM, bj, fO, oN, oO, k, fP, fQ, fR, fS, fT, oP, oQ, fU int32
	var fV, cS, fW, oR, fX, du, fY, fZ, bQ, oS, oT, oU, oV, dv, f0, f1 int32
	var f2, oW, oX, oY, cT, f3, dw, f4, f5, dx, f6, bR, bS, f7, f8, y int32
	var f9, ga, gb, oZ, dy, at, bT, gc, o0, o1, gd, ge, gf, gg, gh, z int32
	var s, gi, gj, o2, o3, o4, o5, gk, gl, cU, gm, gn, gp, gq, gr, o6 int32
	var gs, gt, o7, o8, o9, gu, d, c, pa, gv, pb, dz, pc, bU, gw, gx int32
	var pd, pe, pf, pg, ph, gy, R, pi, gz, pj, gA, pk, pl, bk, pm, gB int32
	var pn, po, dA, dB, gC, gD, gE, gF, gG, gH, bV, bl, gI, S, gJ, gK int32
	var gL, gM, gN, gO, pp, pq, pr, ps, pt, gP, pu, gQ, gR, gS, pv, gT int32
	var pw, gU, px, py, K, pz, pA, pB, pC, pD, gV, pE, pF, gW, pG, gX int32
	var pH, pI, aa, gY, pJ, dC, pK, bW, gZ, g0, pL, pM, pN, g1, au, g2 int32
	var g3, g4, g5, g6, g7, g8, pO, pP, i, g9, ha, hb, pQ, pR, hc, hd int32
	var cV, he, pS, hf, dD, hg, hh, bX, pT, pU, pV, pW, dE, hi, hj, hk int32
	var pX, pY, pZ, cW, hl, dF, hm, hn, ho, dG, bY, bZ, hp, hq, A, hr int32
	var hs, p0, dH, av, b0, p1, p2, ht, hu, hv, hw, hx, ab, ac, hy, hz int32
	var hA, hB, p3, hC, p4, hD, p5, p6, ad, hE, p7, dI, p8, b1, hF, hG int32
	var p9, qa, qb, hH, aw, hI, hJ, hK, hL, hM, hN, hO, qc, qd, n, hP int32
	var hQ, hR, qe, qf, hS, hT, cX, hU, qg, hV, dJ, hW, hX, b2, qh, qi int32
	var qj, qk, dK, hY, hZ, h0, ql, qm, qn, cY, h1, dL, h2, h3, dM, h4 int32
	var b3, b4, h5, h6, B, h7, h8, qo, dN, ax, b5, qp, qq, h9, ia, ib int32
	var ic, id, ay, az, ie, ig, qr, ih, qs, ii, qt, qu, ae, ij, qv, dO int32
	var qw, b6, ik, il, qx, qy, qz, im, aA, in, io, ip, iq, ir, is, it int32
	var qA, qB, l, iu, iv, iw, qC, qD, ix, iy, cZ, iz, qE, iA, dP, iB int32
	var iC, b7, qF, qG, qH, qI, dQ, iD, iE, iF, qJ, qK, qL, c0, iG, dR int32
	var iH, iI, dS, iJ, b8, b9, iK, iL, C, iM, iN, qM, dT, aB, ca, iO int32
	var qN, qO, iP, iQ, iR, iS, iT, aC, aD, iU, iV, qP, iW, qQ, iX, qR int32
	var qS, af, qT, qU, bm, iY, iZ, i0, i1, i2, i3, i4, qV, qW, j, i5 int32
	var qX, qY, i6, i7, c1, i8, qZ, i9, dU, ja, jb, cb, q0, q1, q2, q3 int32
	var dV, jc, jd, je, q4, q5, q6, c2, jf, dW, jg, jh, dX, ji, cc, cd int32
	var jj, jk, D, jl, jm, q7, dY, ag, ce, q8, q9, jn, jo, jp, jq, jr int32
	var aE, aF, js, jt, ra, ju, rb, jv, rc, rd, ah, jw, re, rf, bn, jx int32
	var jy, jz, jA, jB, jC, c3, rg, jD, rh, jE, ri, rj, bo, rk, rl, o int32
	var jF, jG, jH, rm, rn, jI, jJ, c4, jK, ro, jL, dZ, jM, jN, cf, rp int32
	var rq, rr, rs, d0, jO, jP, jQ, rt, ru, rv, c5, jR, d1, jS, jT, d2 int32
	var jU, cg, ch, jV, jW, E, jX, jY, rw, d3, ai, ci, rx, ry, jZ, j0 int32
	var j1, j2, j3, aG, aH, j4, j5, rz, rA, p, j6, rB, rC, j7, j8, c6 int32
	var j9, rD, ka, d4, kb, kc, cj, rE, rF, rG, rH, d5, kd, ke, kf, rI int32
	var rJ, rK, c7, kg, d6, kh, ki, d7, kj, ck, cl, kk, kl, F, km, kn int32
	var rL, d8, aI, cm, rM, rN, ko, kp, kq, kr, ks, aJ, aK, kt, ku, cn int32
	var co, L, N, h, q, rO, rP, rQ, rR, kv, kw, rS, kx, rT, ky, rU int32
	var rV, O, rW, rX, rY, rZ, kz, kA, kB, kC, kD, kE, r0, kF, r1, kG int32
	var r2, r3, bp, kH, r4, r5, kI, r, kJ, kK, kL, kM, kN, r6, r7, kO int32
	var kP, c8, kQ, r8, kR, d9, kS, kT, cp, r9, sa, sb, sc, ea, kU, kV int32
	var kW, sd, se, sf, c9, kX, eb, kY, kZ, k0, ec, cq, cr, k1, k2, G int32
	var k3, k4, sg, ed, aj, cs, k5, sh, si, k6, k7, k8, k9, la, ct, cu int32
	var lb, lc, ld, le, lf, lg, lh, li, sj, ee, ef, lj, aL, cv, da, lk int32
	var ll, lm, eg, eh, ln, lo, lp, lq, sk, ei, ej, lr, ls, lt, lu, lv int32
	var sl, lw, lx, sm, sn, so, ek, el, ly, lz, lA, lB, lC, sp, lD, lE int32
	var sq, sr, ss, db, dc, dd, lF, lG, lH, st, lI, lJ, su, sv, sw, lK int32
	var lL, lM, lN, lO, lP, lQ, lR, sx, lS, lT, em, lU, lV, lW, lX, lY int32
	var lZ, l5, l6, sy, sz, sA, en, eo, bq, br, bs, bt, bu, l7, l8, l9 int32
	var ma, mb, mc, md, me, sB, mf, mg, sC, sD, sE, mh, mi, mj, mk, cw int32
	var cx, cy, ml, mm, mn, sF, mo, sG, mp, sH, sI, P, sJ, sK, sL, sM int32
	var sN, mq, sO, sP, sQ, sR, V, sS, sT, sU, ak, sV, sW, ep, eq, mr int32
	var ms, mt, mu, er, cz, mv, mw, mx, cA, my, mz, sX, sY, sZ, es, et int32
	var mA, mB, mC, mD, cB, eu, mE, mF, ev, mG, mH, mI, mJ, s0, s1, de int32
	var s2, mK, s3, mL, W, X, Y, Z, al, am, an, ao, cC, cD, cE, cF int32
	var cG, aM, aN, aO, aP, aQ, ew, ex, ey, ez, eA, eB, aR, aS, ap, aT int32
	var aU, aV, aW, mM, mN, mO, mP, mQ, mR, mS, mT, s4, mU, s5, mV, s6 int32
	var s7, bv, s8, mW, s9, ta, tb, mX, mY, mZ, m0, tc, eC, m1, td, te int32
	var tf, tg, m2, m3, df, eD, m4, m5, m6, m7, bw, bx, by, bz, bA, bB int32
	var m8, m9, aX, aY, aZ, a0, a1, cH, aq, bC, bD, bE, bF, bG, bH, na int32
	var nb, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, nc, nd, dg int32
	var be, dh, di, bf, ne, nf, ng, nh, e, f, g, v, w, x, ni, bI int32
	var bJ, bK, cI, cJ, cK, nj, nk, bg, dj, nl, nm int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oV, oY, o9, pW, pZ, qk, qn, qI, qL, q3, q6, rs, rv, rH, rK, sc
	_, _, _, _, _, _ = sf, so, ss, sw, sA, sE
	nn = m.G0
	b = nn - 384
	m.G0 = b
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eE + 1
cq:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[689])))
	if np == 0 {
		goto P
	}
	nq = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[690])))
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if eG == 0 {
		goto cr
	}
	ns = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	T = ns
cs:
	if T != 0 {
		goto ct
	}
	e = l1
	f = 0
	g = 853
a:
	v = e
	w = f
	x = g
b:
	ni = m.G1
	Fn10771(m, ni+60047, x, ni+2309)
	a = m.M
	bI = v
	bJ = w
	bK = 0
q:
	if bJ == 0 {
		bg = bI
		dj = bK
		goto E
	}
	cI = bI
	cJ = bJ
	cK = bK
Q:
	nj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nj {
		bg = cI
		dj = cK
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nk
	if nk != 0 {
		bg = cI
		dj = cK
		goto E
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	bg = cI
	dj = cK
E:
	if bg == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	m.G0 = b + 384
	return dj
r:
	if bf == 0 {
		goto G
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ne {
		goto G
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nf
	if nf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	ng = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ng {
		goto H
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nh
	if nh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	e = dg
	f = di
	g = dh
	goto a
l:
	nc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nc {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nd
	if nd != 0 {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	dg = a8
	be = a9
	dh = bb
	di = bc
	bf = bd
	goto r
g:
	if a4 == 0 {
		dg = a2
		be = a3
		dh = a5
		di = a6
		bf = a7
		goto r
	}
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
	bd = a7
	goto l
h:
	na = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < na {
		goto R
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nb
	if nb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	a2 = bC
	a3 = bD
	a4 = bE
	a5 = bF
	a6 = bG
	a7 = bH
	goto g
i:
	cH = 0
	if aX == cH {
		a2 = aY
		a3 = cH
		a4 = aZ
		a5 = a0
		a6 = a1
		a7 = cH
		goto g
	}
	aq = aX
	bC = aY
	bD = cH
	bE = aZ
	bF = a0
	bG = a1
	bH = cH
	goto h
s:
	m8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m8 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m9
	if m9 != 0 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aX = bw
	aY = bx
	aZ = by
	a0 = bz
	a1 = bB
	goto i
S:
	m7 = 0
	bw = m7
	bx = l1
	by = m4
	bz = m5
	bA = m6
	bB = m7
	goto s
T:
	m4 = 0
	m5 = 855
	m6 = as
	goto S
U:
	e = l1
	f = 0
	g = cN
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(df))) = m2 + 1
	*(*int32)(unsafe.Add(a, uint32(eD)+20)) = df
	cI = m3
	cJ = df
	cK = eD
	goto Q
W:
	mR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mR {
		goto X
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mS
	if mS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if mQ == 0 {
		goto cu
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
cv:
	s4 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[696])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if mV == 0 {
		goto cw
	}
	s6 = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, l0, mU)
	a = m.M
	bv = s6
cx:
	s8 = m.G5
	if bv != 0 {
		goto cy
	}
	mW = 0
	a8 = s8
	a9 = mW
	ba = l0
	bb = 874
	bc = c
	bd = mW
	goto l
Y:
	mP = 0
	a8 = mO
	a9 = mP
	ba = V
	bb = 878
	bc = c
	bd = mP
	goto l
j:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto Z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	if aV == 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aW
		goto i
	}
	bw = aR
	bx = aS
	by = aT
	bz = aU
	bA = aV
	bB = aW
	goto s
I:
	aR = ew
	aS = ex
	ap = ey
	aT = 0
	aU = ez
	aV = eA
	aW = eB
	goto j
f:
	ew = 0
	ex = aM
	ey = aN
	ez = aO
	eA = aP
	eB = aQ
	goto I
P:
	nC = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[690])))
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if eR == 0 {
		goto cz
	}
	nE = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, l0, eQ)
	a = m.M
	U = nE
cA:
	if U != 0 {
		goto cB
	}
	e = l1
	f = 0
	g = 855
	goto a
cr:
	nt = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	T = nt
	goto cs
ct:
	nu = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[691])))
	nv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if eI == 0 {
		goto cC
	}
	nw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, T, eH)
	a = m.M
	ar = nw
cD:
	if ar != 0 {
		goto cE
	}
	eJ = 0
	aM = l1
	aN = T
	aO = 853
	aP = eJ
	aQ = eJ
	goto f
cC:
	nx = m.Env.PyObject_GetAttr(m, T, eH)
	a = m.M
	ar = nx
	goto cD
cE:
	eK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[697])))
	bL = Fn10757(m, nz)
	a = m.M
	if bL == 0 {
		m4 = 0
		m5 = 853
		m6 = ar
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ab
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eO {
		goto ac
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eP
	if eP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	if ar != bL {
		goto P
	}
	cL = 0
	nA = m.G55
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	Fn10806(m, nB, cL, cL, cL)
	a = m.M
	e = l1
	f = cL
	g = 853
	goto a
cz:
	nF = m.Env.PyObject_GetAttr(m, l0, eQ)
	a = m.M
	U = nF
	goto cA
cB:
	nG = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[691])))
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if eT == 0 {
		goto cF
	}
	nI = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, U, eS)
	a = m.M
	as = nI
cG:
	if as != 0 {
		goto cH
	}
	eU = 0
	aM = l1
	aN = U
	aO = 855
	aP = eU
	aQ = eU
	goto f
cF:
	nJ = m.Env.PyObject_GetAttr(m, U, eS)
	a = m.M
	as = nJ
	goto cG
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto ad
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	eX = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[692])))
	dk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[693])))
	nL = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dk, nL)
	a = m.M
	if bM == 0 {
		goto cI
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eY {
		bh = bM
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eY + 1
	bh = bM
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	if as != bh {
		goto cJ
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[689])))
	if nQ == 0 {
		goto ah
	}
	nR = m.G5
	if l4 != nR {
		goto ah
	}
	cM = 0
	nS = m.G55
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	Fn10806(m, nT, cM, cM, cM)
	a = m.M
	e = l1
	f = cM
	g = 856
	goto a
cI:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cK
	}
	nM = m.G13
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, eZ, nN)
	a = m.M
	if nO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e0 = Fn10774(m, dk)
	a = m.M
	if e0 == 0 {
		goto T
	}
	bh = e0
	goto ae
cJ:
	oB = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[694])))
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if fF == 0 {
		goto cL
	}
	oD = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, l0, fE)
	a = m.M
	J = oD
cM:
	if J != 0 {
		goto cN
	}
	e = l1
	f = 0
	g = 863
	goto a
ah:
	cN = 857
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[698])))
	H = Fn10757(m, nV)
	a = m.M
	if H == 0 {
		goto U
	}
	nW = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[699])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if e6 == 0 {
		goto cO
	}
	nY = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	t = nY
cP:
	dl = 0
	if t != 0 {
		goto cQ
	}
	e9 = 0
cR:
	fa = 0
	aq = H
	bC = l1
	bD = fa
	bE = e9
	bF = 858
	bG = dl
	bH = fa
	goto h
cO:
	nZ = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	t = nZ
	goto cP
t:
	od = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[700])))
	oe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if fd == 0 {
		goto cS
	}
	of = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, l4, fc)
	a = m.M
	u = of
cT:
	if u != 0 {
		goto cU
	}
	fg = 0
cV:
	aq = H
	bC = l1
	bD = 0
	bE = fg
	bF = 859
	bG = dl
	bH = I
	goto h
ai:
	if 1073741823 < dn {
		I = cP
		goto t
	}
	fb = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fb
	if fb != 0 {
		I = cP
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = cP
	goto t
cW:
	oc = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = oc
	cP = cO
	goto ai
cQ:
	dm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n0 = m.G26
	if dm != n0 {
		goto cX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e7 <= 1073741823 {
		goto cY
	}
	I = t
	goto t
cX:
	n1 = m.G24
	if dm != n1 {
		goto cZ
	}
	n2 = m.G24
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+44))
	n4 = m.T0[n3].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	cO = n4
aj:
	if cO != 0 {
		goto cW
	}
	e9 = t
	goto cR
cY:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = e8
	dn = e8
	cP = t
	goto ai
cZ:
	n5 = m.G25
	if dm == n5 {
		n6 = m.G25
		n7 = *(*int32)(unsafe.Add(a, uint32(n6)+44))
		n8 = m.T0[n7].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		cO = n8
		goto aj
	}
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[701])))
	ob = m.Env.PyObject_Format(m, t, oa)
	a = m.M
	cO = ob
	goto aj
cS:
	og = m.Env.PyObject_GetAttr(m, l4, fc)
	a = m.M
	u = og
	goto cT
u:
	dq = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = I
	fi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Q
	ox = *(*int32)(unsafe.Add(a, uint32(I)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fk = 25
	fl = 31
	fm = 2
	fn = 7
	bN = Fn10952(m, b+352, 5, ox+oy+103, fj<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fj)>>(uint(fm)%32))&fn|(fi<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fi)>>(uint(fm)%32))&fn))
	a = m.M
	if bN != 0 {
		goto c0
	}
	aq = H
	bC = l1
	bD = Q
	bE = 0
	bF = 858
	bG = dl
	bH = I
	goto h
ak:
	if 1073741823 < dp {
		Q = cR
		goto u
	}
	fh = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fh
	if fh != 0 {
		Q = cR
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Q = cR
	goto u
c1:
	ot = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = ot
	cR = cQ
	goto ak
cU:
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oh = m.G26
	if do != oh {
		goto c2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if fe <= 1073741823 {
		goto c3
	}
	Q = u
	goto u
c2:
	oi = m.G24
	if do != oi {
		goto c4
	}
	oj = m.G24
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+44))
	ol = m.T0[ok].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cQ = ol
al:
	if cQ != 0 {
		goto c1
	}
	fg = u
	goto cV
c3:
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	dp = ff
	cR = u
	goto ak
c4:
	om = m.G25
	if do == om {
		on = m.G25
		oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
		op = m.T0[oo].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cQ = op
		goto al
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[701])))
	os = m.Env.PyObject_Format(m, u, or)
	a = m.M
	cQ = os
	goto al
c0:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto am
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	fq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fq {
		goto an
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fr
	if fr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	oz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oA = m.G27
	if oz == oA {
		goto c5
	}
	fw = b + 380
	dt = 0
	bO = H
	fx = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bN
	bP = Fn10758(m, bO, fw, fx, 0)
	a = m.M
	Fn10740(m, dt)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ap:
	if bP == 0 {
		goto U
	}
	bi = 0
	Fn10806(m, bP, bi, bi, bi)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fC {
		e = l1
		f = bi
		g = cN
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fD
	if fD != 0 {
		e = l1
		f = bi
		g = cN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	e = l1
	f = bi
	g = cN
	goto a
c5:
	dr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fs {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fs + 1
c7:
	ft = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ft {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ft + 1
c8:
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fw = b + 376
	dt = ds
	bO = dr
	fx = 2
	goto c6
cL:
	oE = m.Env.PyObject_GetAttr(m, l0, fE)
	a = m.M
	J = oE
	goto cM
cN:
	oF = m.G22
	if J == oF {
		goto ar
	}
	oG = m.G21
	if J == oG {
		goto ar
	}
	oH = m.G5
	if J != oH {
		goto c9
	}
ar:
	oI = m.G22
	fI = base.B2i32(J == oI)
da:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if fI != 0 {
		goto db
	}
	d = l1
	c = 0
dc:
	pa = m.G5
	if d != pa {
		goto at
	}
	gv = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[692])))
	dz = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[705])))
	pc = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pb, dz, pc)
	a = m.M
	if bU == 0 {
		goto dd
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gw {
		R = bU
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gw + 1
	R = bU
au:
	pi = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[690])))
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if gA == 0 {
		goto de
	}
	pk = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, l0, gz)
	a = m.M
	bk = pk
df:
	pm = m.G5
	if bk != 0 {
		goto dg
	}
	gB = 0
	a8 = pm
	a9 = gB
	ba = R
	bb = 869
	bc = c
	bd = gB
	goto l
m:
	aM = cC
	aN = cD
	aO = cF
	aP = cG
	aQ = cE
	goto f
d:
	cC = al
	cD = am
	cE = an
	cF = ao
	cG = 0
	goto m
e:
	if X == 0 {
		e = W
		f = Y
		g = Z
		goto a
	}
	al = W
	am = X
	an = Y
	ao = Z
	goto d
c9:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fG <= fH {
		fI = fH
		goto da
	}
	W = l1
	X = J
	Y = fG
	Z = 863
	goto e
av:
	mm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mm {
		goto aw
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mn
	if mn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if ml == 0 {
		goto dh
	}
	sF = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[696])))
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if mp == 0 {
		goto di
	}
	sH = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, l0, mo)
	a = m.M
	P = sH
dj:
	sJ = m.G5
	if P != 0 {
		goto dk
	}
	v = sJ
	w = c
	x = 873
	goto b
n:
	a8 = d
	a9 = cw
	ba = cx
	bb = cy
	bc = c
	bd = 0
	goto l
ax:
	cw = 0
	cx = aa
	cy = 880
	goto n
ay:
	aR = 0
	aS = d
	ap = mh
	aT = mi
	aU = mj
	aV = mk
	aW = c
	goto j
az:
	md = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < md {
		goto aA
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = me
	if me != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	sB = Fn10910(m)
	a = m.M
	if sB != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mc
	mf = m.G1
	if av != 0 {
		goto dm
	}
	mg = 27185
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mf + mg
	sC = m.G17
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_Format(m, sD, mf+52540, b+288)
	a = m.M
dl:
	a2 = d
	a3 = 0
	a4 = av
	a5 = 881
	a6 = c
	a7 = 0
	goto g
aB:
	bw = mb
	bx = d
	by = l8
	bz = l9
	bA = ma
	bB = c
	goto s
aC:
	al = d
	am = ad
	an = c
	ao = 882
	goto d
k:
	l7 = 0
	aq = bq
	bC = br
	bD = l7
	bE = bs
	bF = bt
	bG = bu
	bH = l7
	goto h
J:
	bq = n
	br = d
	bs = en
	bt = eo
	bu = c
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lU
	l5 = m.G1
	if lX != 0 {
		goto do
	}
	l6 = 122704
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5 + l6
	sy = m.G17
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_Format(m, sz, l5+52540, b+32)
	a = m.M
	W = lV
	X = lW
	Y = lY
	Z = lZ
	goto e
aE:
	lU = lS
	lV = d
	lW = em
	lX = base.B2i32(em == 0)
	lY = c
	lZ = lT
	goto aD
aF:
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		goto aG
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	lR = 883
	sx = Fn10910(m)
	a = m.M
	if sx == 0 {
		lS = lO
		lT = lR
		em = ax
		goto aE
	}
	W = d
	X = ax
	Y = c
	Z = lR
	goto e
aH:
	aR = 0
	aS = d
	ap = lN
	aT = lM
	aU = lK
	aV = lL
	aW = c
	goto j
aI:
	bq = ae
	br = d
	bs = 0
	bt = 884
	bu = c
	goto k
aJ:
	lG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lG {
		goto aK
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lH
	if lH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	st = Fn10910(m)
	a = m.M
	if st != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lF
	lI = m.G1
	if aB != 0 {
		goto dr
	}
	lJ = 27185
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lI + lJ
	su = m.G17
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, lI+52540, b+240)
	a = m.M
dq:
	aX = aB
	aY = d
	aZ = 0
	a0 = 885
	a1 = c
	goto i
v:
	a2 = d
	a3 = 0
	a4 = dd
	a5 = db
	a6 = c
	a7 = dc
	goto g
aL:
	lz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lz {
		goto aM
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lA
	if lA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	lB = 887
	lC = 0
	sp = Fn10910(m)
	a = m.M
	if sp != 0 {
		db = lB
		dc = lC
		dd = ag
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ly
	lD = m.G1
	if ag != 0 {
		goto dt
	}
	lE = 27185
du:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD + lE
	sq = m.G17
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_Format(m, sr, lD+52540, b+192)
	a = m.M
	db = lB
	dc = lC
	dd = ag
	goto v
K:
	bq = o
	br = d
	bs = ek
	bt = el
	bu = c
	goto k
aN:
	ls = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ls {
		goto aO
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lt
	if lt != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	lu = 889
	lv = 0
	sl = Fn10910(m)
	a = m.M
	if sl != 0 {
		db = lu
		dc = lv
		dd = ai
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lr
	lw = m.G1
	if ai != 0 {
		goto dv
	}
	lx = 27185
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lw + lx
	sm = m.G17
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lw+52540, b+144)
	a = m.M
	db = lu
	dc = lv
	dd = ai
	goto v
L:
	bq = p
	br = d
	bs = ei
	bt = ej
	bu = c
	goto k
aP:
	lo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lo {
		goto aQ
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lp
	if lp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	lq = 892
	sk = Fn10910(m)
	a = m.M
	if sk == 0 {
		lS = ln
		lT = lq
		em = aI
		goto aE
	}
	W = d
	X = aI
	Y = c
	Z = lq
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eh)+20)) = eg
	cI = lm
	cJ = eg
	cK = eh
	goto Q
db:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL + 1
dx:
	oJ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[694])))
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if fN == 0 {
		goto dy
	}
	oL = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l0, fM)
	a = m.M
	bj = oL
dz:
	if bj != 0 {
		goto dA
	}
	fO = 0
	bq = l0
	br = l1
	bs = fO
	bt = 864
	bu = fO
	goto k
dy:
	oM = m.Env.PyObject_GetAttr(m, l0, fM)
	a = m.M
	bj = oM
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	k = m.Env.PyObject_VectorcallMethod(m, oO, b+352, int32(-2147483642), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aT:
	if k == 0 {
		e = l1
		f = 0
		g = 864
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oP = m.G29
	if fT == oP {
		goto dB
	}
	oQ = m.G28
	if fT != oQ {
		goto dC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fU != 2 {
		bQ = fU
		goto aU
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fW {
		fX = fV
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fW + 1
	oR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fX = oR
dD:
	du = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(du)))
	if fY <= 1073741823 {
		f5 = cS
		dx = du
		f6 = fY
		goto aV
	}
	bR = cS
	bS = du
aW:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		z = bR
		s = bS
		goto w
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 == 0 {
		gf = k
		gg = bR
		gh = bS
		goto aX
	}
	z = bR
	s = bS
w:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gi {
		goto aY
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gj
	if gj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aY:
	o2 = m.G22
	if s == o2 {
		goto aZ
	}
	o3 = m.G21
	if s == o3 {
		goto aZ
	}
	o4 = m.G5
	if s != o4 {
		goto dE
	}
aZ:
	o5 = m.G22
	gl = base.B2i32(s == o5)
dF:
	if gl != 0 {
		goto dG
	}
	d = z
	c = s
	goto dc
a0:
	gq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gq {
		goto a1
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gr
	if gr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a1:
	o6 = Fn10910(m)
	a = m.M
	if o6 != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gs = m.G1
	if at != 0 {
		goto dI
	}
	gt = 27185
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gs + gt
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, gs+52540, b+336)
	a = m.M
dH:
	gu = 0
	a2 = l1
	a3 = gu
	a4 = at
	a5 = 864
	a6 = 0
	a7 = gu
	goto g
aX:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	z = gg
	s = gh
	goto w
dK:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto a2
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	oZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(oZ)+112))
	at = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if at != 0 {
		goto dL
	}
	gp = 0
	goto a0
a3:
	f9 = 0
	aM = l1
	aN = k
	aO = 864
	aP = f9
	aQ = f9
	goto f
dC:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dK
	}
	goto a3
aV:
	*(*int32)(unsafe.Add(a, uint32(dx))) = f6 + 1
	bR = f5
	bS = dx
	goto aW
dM:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f3 + 1
dN:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= f4 {
		bR = cT
		bS = dw
		goto aW
	}
	f5 = cT
	dx = dw
	f6 = f4
	goto aV
aU:
	if bQ < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	oS = m.G1
	oT = m.G17
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_Format(m, oU, oS+122329, b+304)
	a = m.M
	goto a3
dB:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fZ == 2 {
		goto dM
	}
	bQ = fZ
	goto aU
dO:
	dv = 0
	f0 = 864
	if !(dv <= bQ) {
		aM = l1
		aN = k
		aO = f0
		aP = 0
		aQ = dv
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	f1 = m.G1
	if bQ == 1 {
		goto dP
	}
	f2 = 27185
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f1 + f2
	oW = m.G17
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, f1+52540, b+320)
	a = m.M
	aM = l1
	aN = k
	aO = f0
	aP = 0
	aQ = dv
	goto f
dP:
	f2 = 122704
	goto dQ
dL:
	bT = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT == 0 {
		gp = 1
		goto a0
	}
	gc = 0
	o0 = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	o1 = Fn10908(m, o0)
	a = m.M
	if !(gc <= o1) {
		bw = bT
		bx = l1
		by = at
		bz = 864
		bA = y
		bB = gc
		goto s
	}
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gd {
		z = at
		s = bT
		goto w
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ge
	if ge != 0 {
		z = at
		s = bT
		goto w
	}
	gf = y
	gg = at
	gh = bT
	goto aX
dE:
	gk = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= gk {
		gl = gk
		goto dF
	}
	v = z
	w = s
	x = 865
	goto b
dG:
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU == 0 {
		v = z
		w = s
		x = 866
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gm + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = z
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= gn {
		lm = z
		eg = s
		eh = cU
		goto aR
	}
	m2 = gn
	m3 = z
	df = s
	eD = cU
	goto V
dI:
	gt = 122704
	goto dJ
at:
	pF = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[706])))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gX == 0 {
		goto dS
	}
	pH = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aa = pH
dT:
	if aa != 0 {
		goto dU
	}
	e = d
	f = c
	g = 880
	goto a
dd:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a4
	}
	pd = m.G13
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.G5
	pg = m.Env.PyErr_GivenExceptionMatches(m, gx, pe)
	a = m.M
	if pg != 0 {
		goto dV
	}
	v = pf
	w = c
	x = 869
	goto b
a4:
	ph = m.G5
	gy = Fn10774(m, dz)
	a = m.M
	if gy != 0 {
		R = gy
		goto au
	}
	v = ph
	w = c
	x = 869
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
de:
	pl = m.Env.PyObject_GetAttr(m, l0, gz)
	a = m.M
	bk = pl
	goto df
dg:
	pn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	po = m.G27
	if pn == po {
		goto dW
	}
	gG = b + 356
	gH = -2147483647
	bV = R
	bl = 0
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bl
	gI = 0
	S = Fn10758(m, bV, gG, gH, gI)
	a = m.M
	if bl == gI {
		goto M
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto M
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	gL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gN {
		goto a6
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gO
	if gO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a6:
	pp = m.G5
	if S != 0 {
		goto dY
	}
	v = pp
	w = c
	x = 869
	goto b
dW:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gC {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gC + 1
dZ:
	gD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = gD + 1
d0:
	gE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	gG = b + 352
	gH = 2
	bV = dA
	bl = dB
	goto dX
dY:
	pq = m.G22
	if S == pq {
		goto a8
	}
	pr = m.G21
	if S == pr {
		goto a8
	}
	ps = m.G5
	if S != ps {
		goto d1
	}
a8:
	pt = m.G22
	gQ = base.B2i32(S == pt)
d2:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gR {
		goto a9
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gS
	if gS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	if gQ != 0 {
		goto at
	}
	pv = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[707])))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if gU == 0 {
		goto d3
	}
	px = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, l0, gT)
	a = m.M
	K = px
d4:
	pz = m.G5
	if K != 0 {
		goto d5
	}
	v = pz
	w = c
	x = 872
	goto b
d1:
	gP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	pu = m.G5
	if 0 <= gP {
		gQ = gP
		goto d2
	}
	W = pu
	X = S
	Y = c
	Z = 869
	goto e
d3:
	py = m.Env.PyObject_GetAttr(m, l0, gT)
	a = m.M
	K = py
	goto d4
d5:
	pA = m.G22
	if K == pA {
		goto ba
	}
	pB = m.G21
	if K == pB {
		goto ba
	}
	pC = m.G5
	if K != pC {
		goto d6
	}
ba:
	pD = m.G22
	ml = base.B2i32(K == pD)
	goto av
d6:
	gV = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	pE = m.G5
	if 0 <= gV {
		ml = gV
		goto av
	}
	W = pE
	X = K
	Y = c
	Z = 872
	goto e
dS:
	pI = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aa = pI
	goto dT
dU:
	gY = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[692])))
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[708])))
	pK = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, pJ, dC, pK)
	a = m.M
	if bW == 0 {
		goto d7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gZ {
		au = bW
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gZ + 1
	au = bW
bb:
	g2 = 0
	g3 = Fn10956(m, aa, au)
	a = m.M
	if g2 <= g3 {
		goto d8
	}
	mh = au
	mi = aa
	mj = 880
	mk = g2
	goto ay
d7:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto d9
	}
	pL = m.G13
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_GivenExceptionMatches(m, g0, pM)
	a = m.M
	if pN == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	g1 = Fn10774(m, dC)
	a = m.M
	if g1 == 0 {
		goto ax
	}
	au = g1
	goto bb
d8:
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g4 {
		goto bc
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	if g5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto bd
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bd:
	if g3 == 0 {
		goto ea
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	i = m.Env.PyObject_VectorcallMethod(m, pP, b+352, int32(-2147483643), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g9 {
		goto be
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ha
	if ha != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
be:
	if i != 0 {
		goto ec
	}
	e = d
	f = c
	g = 881
	goto a
o:
	rO = m.G22
	if h == rO {
		goto bf
	}
	rP = m.G21
	if h == rP {
		goto bf
	}
	rQ = m.G5
	if h != rQ {
		goto ed
	}
bf:
	rR = m.G22
	kw = base.B2i32(h == rR)
ee:
	if kw != 0 {
		goto bg
	}
	rS = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[696])))
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(rT)+72))
	if ky == 0 {
		goto ef
	}
	rU = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l0, kx)
	a = m.M
	O = rU
eg:
	if O == 0 {
		goto bh
	}
	rW = m.G22
	if O == rW {
		goto bi
	}
	rX = m.G21
	if O == rX {
		goto bi
	}
	rY = m.G5
	if O != rY {
		goto eh
	}
bi:
	rZ = m.G22
	kB = base.B2i32(O == rZ)
ei:
	kC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kC {
		goto bj
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kD
	if kD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bj:
	if kB == 0 {
		goto bg
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kE + 1
ej:
	r0 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[696])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if kG == 0 {
		goto ek
	}
	r2 = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, l0, kF)
	a = m.M
	bp = r2
el:
	if bp != 0 {
		goto em
	}
	kH = 0
	a2 = q
	a3 = kH
	a4 = l0
	a5 = 895
	a6 = h
	a7 = kH
	goto g
ea:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[706])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto en
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ad = p5
eo:
	if ad != 0 {
		goto ep
	}
	e = d
	f = c
	g = 882
	goto a
ec:
	hb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pQ = m.G29
	if hb == pQ {
		goto eq
	}
	pR = m.G28
	if hb != pR {
		goto er
	}
	hc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hc != 2 {
		bX = hc
		goto bk
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < he {
		hf = hd
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = he + 1
	pS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hf = pS
es:
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hg <= 1073741823 {
		hn = cV
		ho = hg
		dG = dD
		goto bl
	}
	bY = cV
	bZ = dD
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		ab = bY
		ac = bZ
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq == 0 {
		hv = i
		hw = bY
		hx = bZ
		goto bn
	}
	ab = bY
	ac = bZ
x:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto bo
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bo:
	if c != 0 {
		goto et
	}
	h = ac
	q = ab
	goto o
bn:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	ab = hw
	ac = hx
	goto x
er:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto eu
	}
	al = d
	am = i
	an = c
	ao = 881
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(dG))) = ho + 1
	bY = hn
	bZ = dG
	goto bm
ev:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hl {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hl + 1
ew:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= hm {
		bY = cW
		bZ = dF
		goto bm
	}
	hn = cW
	ho = hm
	dG = dF
	goto bl
bk:
	if bX < 3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	pT = m.G1
	pU = m.G17
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+122329, b+256)
	a = m.M
	al = d
	am = i
	an = c
	ao = 881
	goto d
eq:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hh == 2 {
		goto ev
	}
	bX = hh
	goto bk
ex:
	dE = 0
	hi = 881
	if bX < dE {
		cC = d
		cD = i
		cE = c
		cF = hi
		cG = dE
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bX
	hj = m.G1
	if bX == 1 {
		goto ey
	}
	hk = 27185
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hj + hk
	pX = m.G17
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, hj+52540, b+272)
	a = m.M
	cC = d
	cD = i
	cE = c
	cF = hi
	cG = dE
	goto m
ey:
	hk = 122704
	goto ez
eu:
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto bp
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bp:
	p0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(p0)+112))
	av = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if av == 0 {
		mc = 0
		goto az
	}
	b0 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if b0 == 0 {
		mc = 1
		goto az
	}
	p1 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	p2 = Fn10908(m, p1)
	a = m.M
	if !(0 <= p2) {
		l8 = av
		l9 = 881
		ma = A
		mb = b0
		goto aB
	}
	ht = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ht {
		ab = av
		ac = b0
		goto x
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hu
	if hu != 0 {
		ab = av
		ac = b0
		goto x
	}
	hv = A
	hw = av
	hx = b0
	goto bn
et:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(hA <= 1073741823) {
		h = ac
		q = ab
		goto o
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hB
	if hB != 0 {
		h = ac
		q = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	q = ab
	goto o
en:
	p6 = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ad = p6
	goto eo
ep:
	hE = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[692])))
	dI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[710])))
	p8 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, p7, dI, p8)
	a = m.M
	if b1 == 0 {
		goto eA
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hF {
		aw = b1
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF + 1
	aw = b1
bq:
	hI = 0
	hJ = m.Env.PySequence_Contains(m, aw, ad)
	a = m.M
	if hI <= hJ {
		goto eB
	}
	ew = aw
	ex = d
	ey = ad
	ez = 882
	eA = hI
	eB = c
	goto I
eA:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto eC
	}
	p9 = m.G13
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, hG, qa)
	a = m.M
	if qb == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	hH = Fn10774(m, dI)
	a = m.M
	if hH == 0 {
		goto aC
	}
	aw = hH
	goto bq
eB:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	hM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	if hJ != 1 {
		goto eD
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hO {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hO + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[711])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	n = m.Env.PyObject_VectorcallMethod(m, qd, b+352, int32(-2147483643), int32(0))
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hP {
		goto bt
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	if hQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bt:
	if n != 0 {
		goto eF
	}
	e = d
	f = c
	g = 883
	goto a
c:
	Fn10740(m, c)
	a = m.M
	h = L
	q = N
	goto o
p:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = cn
	N = co
	goto c
eD:
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[706])))
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if ii == 0 {
		goto eG
	}
	qt = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	ae = qt
eH:
	if ae != 0 {
		goto eI
	}
	e = d
	f = c
	g = 884
	goto a
eF:
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qe = m.G29
	if hR == qe {
		goto eJ
	}
	qf = m.G28
	if hR != qf {
		goto eK
	}
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hS != 2 {
		b2 = hS
		goto bu
	}
	hT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hU {
		hV = hT
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hU + 1
	qg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hV = qg
eL:
	dJ = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hW <= 1073741823 {
		h3 = hW
		dM = dJ
		h4 = cX
		goto bv
	}
	b3 = dJ
	b4 = cX
bw:
	h5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h5 {
		ay = b3
		az = b4
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h6
	if h6 == 0 {
		ib = n
		ic = b3
		id = b4
		goto bx
	}
	ay = b3
	az = b4
y:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		L = ay
		N = az
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ig
	if ig == 0 {
		cn = ay
		co = az
		goto p
	}
	L = ay
	N = az
	goto c
bx:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	ay = ic
	az = id
	goto y
eM:
	h7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h7 {
		goto by
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h8
	if h8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	qo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	ax = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if ax != 0 {
		goto eN
	}
	lO = 0
	goto aF
bz:
	en = 0
	eo = 883
	goto J
eK:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto eM
	}
	goto bz
bv:
	*(*int32)(unsafe.Add(a, uint32(dM))) = h3 + 1
	b3 = dM
	b4 = h4
	goto bw
eO:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < h1 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = h1 + 1
eP:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= h2 {
		b3 = dL
		b4 = cY
		goto bw
	}
	h3 = h2
	dM = dL
	h4 = cY
	goto bv
bu:
	if b2 < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qh = m.G1
	qi = m.G17
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_Format(m, qj, qh+122329, b+48)
	a = m.M
	goto bz
eJ:
	hX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hX == 2 {
		goto eO
	}
	b2 = hX
	goto bu
eQ:
	dK = 0
	hY = 883
	if b2 < dK {
		en = dK
		eo = hY
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	hZ = m.G1
	if b2 == 1 {
		goto eR
	}
	h0 = 27185
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ + h0
	ql = m.G17
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, hZ+52540, b+64)
	a = m.M
	en = dK
	eo = hY
	goto J
eR:
	h0 = 122704
	goto eS
eN:
	b5 = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b5 == 0 {
		lO = 1
		goto aF
	}
	qp = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	qq = Fn10908(m, qp)
	a = m.M
	if !(0 <= qq) {
		lK = 883
		lL = B
		lM = b5
		lN = ax
		goto aH
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h9 {
		ay = b5
		az = ax
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ia
	if ia != 0 {
		ay = b5
		az = ax
		goto y
	}
	ib = B
	ic = b5
	id = ax
	goto bx
eG:
	qu = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	ae = qu
	goto eH
eI:
	ij = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[692])))
	dO = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[712])))
	qw = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, qv, dO, qw)
	a = m.M
	if b6 == 0 {
		goto eT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ik {
		aA = b6
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik + 1
	aA = b6
bA:
	in = 0
	io = Fn10956(m, ae, aA)
	a = m.M
	if in <= io {
		goto eU
	}
	aq = ae
	bC = d
	bD = 0
	bE = aA
	bF = 884
	bG = c
	bH = in
	goto h
eT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto eV
	}
	qx = m.G13
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, il, qy)
	a = m.M
	if qz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	im = Fn10774(m, dO)
	a = m.M
	if im == 0 {
		goto aI
	}
	aA = im
	goto bA
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ip {
		goto bB
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iq
	if iq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bB:
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto bC
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = is
	if is != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	if io == 0 {
		goto eW
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[713])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, qB, b+352, int32(-2147483643), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iu {
		goto bD
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iv
	if iv != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bD:
	if l != 0 {
		goto eY
	}
	e = d
	f = c
	g = 885
	goto a
eW:
	qP = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[706])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if iX == 0 {
		goto eZ
	}
	qR = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	af = qR
e0:
	if af != 0 {
		goto e1
	}
	e = d
	f = c
	g = 886
	goto a
eY:
	iw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qC = m.G29
	if iw == qC {
		goto e2
	}
	qD = m.G28
	if iw != qD {
		goto e3
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ix != 2 {
		b7 = ix
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iz {
		iA = iy
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iz + 1
	qE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iA = qE
e4:
	dP = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iB <= 1073741823 {
		iI = iB
		dS = dP
		iJ = cZ
		goto bF
	}
	b8 = dP
	b9 = cZ
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iK {
		aC = b8
		aD = b9
		goto z
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iL
	if iL == 0 {
		iR = l
		iS = b8
		iT = b9
		goto bH
	}
	aC = b8
	aD = b9
z:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		L = aC
		N = aD
		goto c
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV == 0 {
		cn = aC
		co = aD
		goto p
	}
	L = aC
	N = aD
	goto c
bH:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	aC = iS
	aD = iT
	goto z
e5:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iM {
		goto bI
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iN
	if iN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bI:
	qM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(qM)+112))
	aB = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aB != 0 {
		goto e6
	}
	lF = 0
	goto aJ
bJ:
	cw = 0
	cx = l
	cy = 885
	goto n
e3:
	C = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if C != 0 {
		goto e5
	}
	goto bJ
bF:
	*(*int32)(unsafe.Add(a, uint32(dS))) = iI + 1
	b8 = dS
	b9 = iJ
	goto bG
e7:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iG + 1
e8:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= iH {
		b8 = dR
		b9 = c0
		goto bG
	}
	iI = iH
	dS = dR
	iJ = c0
	goto bF
bE:
	if b7 < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	qF = m.G1
	qG = m.G17
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.Env.PyErr_Format(m, qH, qF+122329, b+208)
	a = m.M
	goto bJ
e2:
	iC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iC == 2 {
		goto e7
	}
	b7 = iC
	goto bE
e9:
	dQ = 0
	iD = 885
	if b7 < dQ {
		cw = dQ
		cx = l
		cy = iD
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b7
	iE = m.G1
	if b7 == 1 {
		goto fa
	}
	iF = 27185
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE + iF
	qJ = m.G17
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, iE+52540, b+224)
	a = m.M
	cw = dQ
	cx = l
	cy = iD
	goto n
fa:
	iF = 122704
	goto fb
e6:
	ca = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ca == 0 {
		lF = 1
		goto aJ
	}
	iO = 0
	qN = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	qO = Fn10908(m, qN)
	a = m.M
	if !(iO <= qO) {
		aR = aB
		aS = d
		ap = ca
		aT = iO
		aU = 885
		aV = C
		aW = c
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iP {
		aC = ca
		aD = aB
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iQ
	if iQ != 0 {
		aC = ca
		aD = aB
		goto z
	}
	iR = C
	iS = ca
	iT = aB
	goto bH
eZ:
	qS = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	af = qS
	goto e0
e1:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[714])))
	bm = Fn10757(m, qU)
	a = m.M
	if bm == 0 {
		cw = 0
		cx = af
		cy = 886
		goto n
	}
	iY = 0
	iZ = Fn10956(m, af, bm)
	a = m.M
	if !(iY <= iZ) {
		mh = bm
		mi = af
		mj = 886
		mk = iY
		goto ay
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto bK
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bK:
	i2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i2 {
		goto bL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i3
	if i3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bL:
	if iZ == 0 {
		goto fc
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[715])))
	j = m.Env.PyObject_VectorcallMethod(m, qW, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn10740(m, l0)
	a = m.M
	if j != 0 {
		goto fe
	}
	e = d
	f = c
	g = 887
	goto a
fc:
	ra = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[706])))
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if jv == 0 {
		goto ff
	}
	rc = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l0, ju)
	a = m.M
	ah = rc
fg:
	if ah != 0 {
		goto fh
	}
	e = d
	f = c
	g = 888
	goto a
fe:
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qX = m.G29
	if i5 == qX {
		goto fi
	}
	qY = m.G28
	if i5 != qY {
		goto fj
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i6 != 2 {
		cb = i6
		goto bM
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < i8 {
		i9 = i7
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = i8 + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i9 = qZ
fk:
	dU = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ja <= 1073741823 {
		jh = ja
		dX = dU
		ji = c1
		goto bN
	}
	cc = dU
	cd = c1
bO:
	jj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jj {
		aE = cc
		aF = cd
		goto A
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jk
	if jk == 0 {
		jp = j
		jq = cc
		jr = cd
		goto bP
	}
	aE = cc
	aF = cd
A:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		L = aE
		N = aF
		goto c
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jt
	if jt == 0 {
		cn = aE
		co = aF
		goto p
	}
	L = aE
	N = aF
	goto c
bP:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	aE = jq
	aF = jr
	goto A
fj:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto fl
	}
	al = d
	am = j
	an = c
	ao = 887
	goto d
bN:
	*(*int32)(unsafe.Add(a, uint32(dX))) = jh + 1
	cc = dX
	cd = ji
	goto bO
fm:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jf {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jf + 1
fn:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741824 <= jg {
		cc = dW
		cd = c2
		goto bO
	}
	jh = jg
	dX = dW
	ji = c2
	goto bN
bM:
	if cb < 3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	q0 = m.G1
	q1 = m.G17
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_Format(m, q2, q0+122329, b+160)
	a = m.M
	al = d
	am = j
	an = c
	ao = 887
	goto d
fi:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jb == 2 {
		goto fm
	}
	cb = jb
	goto bM
fo:
	dV = 0
	jc = 887
	if cb < dV {
		cC = d
		cD = j
		cE = c
		cF = jc
		cG = dV
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	jd = m.G1
	if cb == 1 {
		goto fp
	}
	je = 27185
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jd + je
	q4 = m.G17
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, jd+52540, b+176)
	a = m.M
	cC = d
	cD = j
	cE = c
	cF = jc
	cG = dV
	goto m
fp:
	je = 122704
	goto fq
fl:
	jl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jl {
		goto bQ
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jm
	if jm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(q7)+112))
	ag = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag == 0 {
		ly = 0
		goto aL
	}
	ce = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ce == 0 {
		ly = 1
		goto aL
	}
	q8 = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	q9 = Fn10908(m, q8)
	a = m.M
	if !(0 <= q9) {
		l8 = ag
		l9 = 887
		ma = D
		mb = ce
		goto aB
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jn {
		aE = ce
		aF = ag
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	if jo != 0 {
		aE = ce
		aF = ag
		goto A
	}
	jp = D
	jq = ce
	jr = ag
	goto bP
ff:
	rd = m.Env.PyObject_GetAttr(m, l0, ju)
	a = m.M
	ah = rd
	goto fg
fh:
	jw = 888
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[716])))
	bn = Fn10757(m, rf)
	a = m.M
	if bn == 0 {
		al = d
		am = ah
		an = c
		ao = jw
		goto d
	}
	jx = 0
	jy = Fn10956(m, ah, bn)
	a = m.M
	if !(jx <= jy) {
		ew = bn
		ex = d
		ey = ah
		ez = jw
		eA = jx
		eB = c
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jz {
		goto bR
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jA
	if jA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	jB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jB {
		goto bS
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jC
	if jC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bS:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jy == 0 {
		goto fr
	}
	if 1073741823 < c3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fs:
	rg = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[717])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if jE == 0 {
		goto ft
	}
	ri = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l0, jD)
	a = m.M
	bo = ri
fu:
	if bo != 0 {
		goto fv
	}
	aM = d
	aN = l0
	aO = 889
	aP = 0
	aQ = c
	goto f
fr:
	if 1073741823 < c3 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[718])))
	p = m.Env.PyObject_VectorcallMethod(m, rA, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn10740(m, l0)
	a = m.M
	if p != 0 {
		goto fx
	}
	e = d
	f = c
	g = 892
	goto a
ft:
	rj = m.Env.PyObject_GetAttr(m, l0, jD)
	a = m.M
	bo = rj
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bo
	o = m.Env.PyObject_VectorcallMethod(m, rl, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn10740(m, l0)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jF {
		goto bT
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jG
	if jG != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bT:
	if o == 0 {
		e = d
		f = c
		g = 889
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rm = m.G29
	if jH == rm {
		goto fy
	}
	rn = m.G28
	if jH != rn {
		goto fz
	}
	jI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jI != 2 {
		cf = jI
		goto bU
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jK {
		jL = jJ
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = jK + 1
	ro = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jL = ro
fA:
	dZ = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if jM <= 1073741823 {
		jT = jM
		d2 = dZ
		jU = c4
		goto bV
	}
	cg = dZ
	ch = c4
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jV {
		aG = cg
		aH = ch
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jW
	if jW == 0 {
		j1 = o
		j2 = cg
		j3 = ch
		goto bX
	}
	aG = cg
	aH = ch
B:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		L = aG
		N = aH
		goto c
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 == 0 {
		cn = aG
		co = aH
		goto p
	}
	L = aG
	N = aH
	goto c
bX:
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	aG = j2
	aH = j3
	goto B
fB:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto bY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	rw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	ai = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ai != 0 {
		goto fC
	}
	lr = 0
	goto aN
bZ:
	ek = 0
	el = 889
	goto K
fz:
	E = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if E != 0 {
		goto fB
	}
	goto bZ
bV:
	*(*int32)(unsafe.Add(a, uint32(d2))) = jT + 1
	cg = d2
	ch = jU
	goto bW
fD:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jR {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jR + 1
fE:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741824 <= jS {
		cg = d1
		ch = c5
		goto bW
	}
	jT = jS
	d2 = d1
	jU = c5
	goto bV
bU:
	if cf < 3 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rp = m.G1
	rq = m.G17
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_Format(m, rr, rp+122329, b+112)
	a = m.M
	goto bZ
fy:
	jN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jN == 2 {
		goto fD
	}
	cf = jN
	goto bU
fF:
	d0 = 0
	jO = 889
	if cf < d0 {
		ek = d0
		el = jO
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	jP = m.G1
	if cf == 1 {
		goto fG
	}
	jQ = 27185
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jP + jQ
	rt = m.G17
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, jP+52540, b+128)
	a = m.M
	ek = d0
	el = jO
	goto K
fG:
	jQ = 122704
	goto fH
fC:
	ci = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ci == 0 {
		lr = 1
		goto aN
	}
	rx = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ry = Fn10908(m, rx)
	a = m.M
	if !(0 <= ry) {
		aR = 0
		aS = d
		ap = ci
		aT = ai
		aU = 889
		aV = E
		aW = c
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jZ {
		aG = ci
		aH = ai
		goto B
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = j0
	if j0 != 0 {
		aG = ci
		aH = ai
		goto B
	}
	j1 = E
	j2 = ci
	j3 = ai
	goto bX
fx:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rB = m.G29
	if j6 == rB {
		goto fI
	}
	rC = m.G28
	if j6 != rC {
		goto fJ
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if j7 != 2 {
		cj = j7
		goto b0
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		ka = j8
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = j9 + 1
	rD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ka = rD
fK:
	d4 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if kb <= 1073741823 {
		ki = kb
		d7 = d4
		kj = c6
		goto b1
	}
	ck = d4
	cl = c6
b2:
	kk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kk {
		aJ = ck
		aK = cl
		goto C
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kl
	if kl == 0 {
		kq = p
		kr = ck
		ks = cl
		goto b3
	}
	aJ = ck
	aK = cl
C:
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kt {
		L = aJ
		N = aK
		goto c
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ku
	if ku != 0 {
		L = aJ
		N = aK
		goto c
	}
	cn = aJ
	co = aK
	goto p
b3:
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	aJ = kr
	aK = ks
	goto C
fL:
	km = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < km {
		goto b4
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kn
	if kn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b4:
	rL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(rL)+112))
	aI = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aI != 0 {
		goto fM
	}
	ln = 0
	goto aP
b5:
	ei = 0
	ej = 892
	goto L
fJ:
	F = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if F != 0 {
		goto fL
	}
	goto b5
b1:
	*(*int32)(unsafe.Add(a, uint32(d7))) = ki + 1
	ck = d7
	cl = kj
	goto b2
fN:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kg + 1
fO:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= kh {
		ck = d6
		cl = c7
		goto b2
	}
	ki = kh
	d7 = d6
	kj = c7
	goto b1
b0:
	if cj < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	rE = m.G1
	rF = m.G17
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+122329, b+80)
	a = m.M
	goto b5
fI:
	kc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if kc == 2 {
		goto fN
	}
	cj = kc
	goto b0
fP:
	d5 = 0
	kd = 892
	if cj < d5 {
		ei = d5
		ej = kd
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ke = m.G1
	if cj == 1 {
		goto fQ
	}
	kf = 27185
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ke + kf
	rI = m.G17
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, ke+52540, b+96)
	a = m.M
	ei = d5
	ej = kd
	goto L
fQ:
	kf = 122704
	goto fR
fM:
	cm = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		ln = 1
		goto aP
	}
	rM = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rN = Fn10908(m, rM)
	a = m.M
	if !(0 <= rN) {
		lK = 892
		lL = F
		lM = cm
		lN = aI
		goto aH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ko {
		aJ = cm
		aK = aI
		goto C
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kp
	if kp != 0 {
		aJ = cm
		aK = aI
		goto C
	}
	kq = F
	kr = cm
	ks = aI
	goto b3
b6:
	da = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if da != 0 {
		goto fS
	}
	v = aL
	w = cv
	x = 896
	goto b
bg:
	aL = q
	cv = h
	goto b6
b7:
	v = q
	w = h
	x = lj
	goto b
bh:
	lj = 894
	goto b7
ed:
	kv = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kv < 0 {
		goto bh
	}
	kw = kv
	goto ee
ef:
	rV = m.Env.PyObject_GetAttr(m, l0, kx)
	a = m.M
	O = rV
	goto eg
eh:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ei
	}
	aX = O
	aY = q
	aZ = kz
	a0 = 894
	a1 = h
	goto i
ek:
	r3 = m.Env.PyObject_GetAttr(m, l0, kF)
	a = m.M
	bp = r3
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[695])))
	kI = 0
	r = m.Env.PyObject_VectorcallMethod(m, r5, b+352, int32(-2147483642), kI)
	a = m.M
	if l0 == kI {
		goto N
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kJ {
		goto N
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kK
	if kK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
N:
	kL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kL {
		goto b8
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kM
	if kM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b8:
	if r == 0 {
		lj = 895
		goto b7
	}
	kN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r6 = m.G29
	if kN == r6 {
		goto fT
	}
	r7 = m.G28
	if kN != r7 {
		goto fU
	}
	kO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kO != 2 {
		cp = kO
		goto b9
	}
	kP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kQ {
		kR = kP
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kQ + 1
	r8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kR = r8
fV:
	d9 = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if kS <= 1073741823 {
		kZ = kS
		k0 = c8
		ec = d9
		goto ca
	}
	cq = c8
	cr = d9
cb:
	k1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k1 {
		ct = cq
		cu = cr
		goto D
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k2
	if k2 == 0 {
		k8 = cq
		k9 = cr
		la = r
		goto cc
	}
	ct = cq
	cu = cr
D:
	lb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lb {
		goto cd
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lc
	if lc != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ld {
		goto ce
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = le
	if le != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	aL = ct
	cv = cu
	goto b6
O:
	bq = r
	br = q
	bs = ee
	bt = ef
	bu = h
	goto k
cf:
	lg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lg {
		goto cg
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lh
	if lh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cg:
	li = 895
	sj = Fn10910(m)
	a = m.M
	if sj == 0 {
		goto fW
	}
	W = q
	X = aj
	Y = h
	Z = li
	goto e
cc:
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
	ct = k8
	cu = k9
	goto D
fX:
	k3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k3 {
		goto ch
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k4
	if k4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	sg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(sg)+112))
	aj = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aj != 0 {
		goto fY
	}
	lf = 0
	goto cf
ci:
	ee = 0
	ef = 895
	goto O
fU:
	G = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if G != 0 {
		goto fX
	}
	goto ci
ca:
	*(*int32)(unsafe.Add(a, uint32(ec))) = kZ + 1
	cq = k0
	cr = ec
	goto cb
fZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kX = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kX {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = kX + 1
f0:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= kY {
		cq = c9
		cr = eb
		goto cb
	}
	kZ = kY
	k0 = c9
	ec = eb
	goto ca
b9:
	if cp < 3 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	r9 = m.G1
	sa = m.G17
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_Format(m, sb, r9+122329, b)
	a = m.M
	goto ci
fT:
	kT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kT == 2 {
		goto fZ
	}
	cp = kT
	goto b9
f1:
	ea = 0
	kU = 895
	if cp < ea {
		ee = ea
		ef = kU
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	kV = m.G1
	if cp == 1 {
		goto f2
	}
	kW = 27185
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kV + kW
	sd = m.G17
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_Format(m, se, kV+52540, b+16)
	a = m.M
	ee = ea
	ef = kU
	goto O
f2:
	kW = 122704
	goto f3
fY:
	cs = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if cs == 0 {
		lf = 1
		goto cf
	}
	k5 = 0
	sh = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	si = Fn10908(m, sh)
	a = m.M
	if !(k5 <= si) {
		aR = k5
		aS = q
		ap = aj
		aT = cs
		aU = 895
		aV = G
		aW = h
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k6 {
		ct = aj
		cu = cs
		goto D
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k7
	if k7 != 0 {
		ct = aj
		cu = cs
		goto D
	}
	k8 = aj
	k9 = cs
	la = G
	goto cc
fW:
	lU = lf
	lV = q
	lW = aj
	lX = base.B2i32(aj == 0)
	lY = h
	lZ = li
	goto aD
fS:
	lk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lk {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = lk + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = aL
	ll = *(*int32)(unsafe.Add(a, uint32(cv)))
	if ll < 1073741824 {
		m2 = ll
		m3 = aL
		df = cv
		eD = da
		goto V
	}
	lm = aL
	eg = cv
	eh = da
	goto aR
dv:
	lx = 122704
	goto dw
dt:
	lE = 122704
	goto du
dr:
	lJ = 122704
	goto ds
do:
	l6 = 27185
	goto dp
dm:
	mg = 122704
	goto dn
dh:
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[719])))
	sR = m.G5
	V = Fn10757(m, sQ)
	a = m.M
	if V != 0 {
		goto f5
	}
	v = sR
	w = c
	x = 878
	goto b
di:
	sI = m.Env.PyObject_GetAttr(m, l0, mo)
	a = m.M
	P = sI
	goto dj
dk:
	sK = m.G22
	if P == sK {
		goto cj
	}
	sL = m.G21
	if P == sL {
		goto cj
	}
	sM = m.G5
	if P != sM {
		goto f6
	}
cj:
	sN = m.G22
	mQ = base.B2i32(P == sN)
	goto W
f6:
	mq = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	sO = m.G5
	if 0 <= mq {
		mQ = mq
		goto W
	}
	W = sO
	X = P
	Y = c
	Z = 873
	goto e
f5:
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[720])))
	sU = m.G5
	ak = Fn10757(m, sT)
	a = m.M
	if ak == 0 {
		mO = sU
		goto Y
	}
	sV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sW = m.G27
	if sV == sW {
		goto f7
	}
	er = 0
	cz = ak
	mv = b + 356
	mw = -2147483648
f8:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = er
	cA = Fn10758(m, cz, mv, mw, mx)
	a = m.M
	Fn10740(m, er)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < my {
		goto ck
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mz
	if mz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ck:
	sX = m.G5
	if cA == 0 {
		mO = sX
		goto Y
	}
	sY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sZ = m.G27
	if sY == sZ {
		goto f9
	}
	cB = V
	eu = 0
	mE = b + 356
	mF = -2147483646
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cA
	ev = Fn10758(m, cB, mE, mF, 0)
	a = m.M
	Fn10740(m, eu)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mG {
		goto cl
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mH
	if mH != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cl:
	mI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mI {
		goto cm
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mJ
	if mJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cm:
	s0 = m.G5
	if ev != 0 {
		goto gb
	}
	v = s0
	w = c
	x = 878
	goto b
f7:
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mr {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mr + 1
gc:
	ms = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ms {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = ms + 1
gd:
	mt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mt {
		goto cn
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mu
	if mu != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cn:
	er = eq
	cz = ep
	mv = b + 352
	mw = 1
	goto f8
f9:
	es = *(*int32)(unsafe.Add(a, uint32(V)+8))
	et = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mA {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mA + 1
ge:
	mB = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mB {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mB + 1
gf:
	mC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mC {
		goto co
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mD
	if mD != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
co:
	cB = es
	eu = et
	mE = b + 352
	mF = 3
	goto ga
gb:
	s1 = m.G5
	de = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if de == 0 {
		al = s1
		am = ev
		an = c
		ao = 878
		goto d
	}
	s2 = m.G5
	mK = *(*int32)(unsafe.Add(a, uint32(s2)))
	if 1073741823 < mK {
		goto gg
	}
	s3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3))) = mK + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(de)+20)) = ev
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = mL
	bI = mL
	bJ = c
	bK = de
	goto q
cu:
	tc = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[721])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	td = m.G5
	if 1073741823 < m1 {
		bI = td
		bJ = c
		bK = eC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = m1 + 1
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[721])))
	tg = m.G5
	bI = tg
	bJ = c
	bK = tf
	goto q
cw:
	s7 = m.Env.PyObject_GetAttr(m, l0, mU)
	a = m.M
	bv = s7
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	s9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = s9
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bv
	mX = m.Env.PyObject_VectorcallMethod(m, tb, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn10740(m, l0)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mY {
		goto cp
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mZ
	if mZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cp:
	m0 = m.G5
	if mX != 0 {
		bI = m0
		bJ = c
		bK = mX
		goto q
	}
	v = m0
	w = c
	x = 874
	goto b
}
