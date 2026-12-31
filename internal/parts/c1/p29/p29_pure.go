//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p28"
	"unsafe"
)

func Fn751(m *base.Module) int32 {
	a := m.M
	var e2, b, b6, c, a8, e3, e4, e5, e6, e7, b7, a9, e8, e9, fa, fb int32
	var fc, b8, ba, fd, fe, ff, fg, fh, b9, t, fi, fj, fk, fl, fm, fn int32
	var fo, fp, ca, bb, fq, fr, fs, ft, fu, cb, bc, fv, fw, fx, fy, fz int32
	var cc, bd, fA, fB, fC, fD, fE, cd, be, fF, fG, fH, fI, fJ, ce, bf int32
	var fK, fL, fM, fN, fO, cf, h, fP, cg, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, ch, bg, f4, f5, f6, f7, f8, ci, bh int32
	var f9, ga, gb, gc, gd, cj, bi, ge, gf, gg, gh, gi, ck, bj, gj, gk int32
	var gl, gm, gn, cl, bk, gp, gq, gr, gs, gt, cm, bl, gu, gv, gw, gx int32
	var gy, cn, av, gz, gA, gB, gC, gD, gE, co, I, gF, gG, gH, gI, gJ int32
	var gK, gL, cp, aw, gM, cq, gN, gO, gP, gQ, cr, bm, gR, gS, gT, gU int32
	var gV, cs, ax, gW, ct, gX, gY, gZ, g0, cu, ay, g1, cv, g2, g3, g4 int32
	var g5, cw, bn, g6, g7, g8, g9, ha, cx, az, hb, cy, hc, hd, he, hf int32
	var cz, J, hg, hh, hi, hj, hk, hl, hm, cA, aA, hn, ho, hp, hq, hr int32
	var hs, cB, aB, ht, hu, hv, hw, hx, hy, cC, aC, hz, hA, hB, hC, hD int32
	var hE, cD, bo, hF, hG, hH, hI, hJ, cE, aD, hK, hL, hM, hN, hO, hP int32
	var cF, aE, hQ, hR, hS, hT, hU, hV, cG, K, hW, hX, hY, hZ, h0, h1 int32
	var h2, cH, aF, h3, h4, h5, h6, h7, h8, cI, aG, h9, cJ, ia, ib, ic int32
	var id, cK, aH, ie, cL, ig, ih, ii, ij, cM, aI, ik, il, im, in, io int32
	var ip, cN, aJ, iq, ir, is, it, iu, iv, cO, aK, iw, cP, ix, iy, iz int32
	var iA, cQ, bp, iB, iC, iD, iE, iF, cR, aL, iG, iH, iI, iJ, iK, iL int32
	var cS, aM, iM, cT, iN, iO, iP, iQ, cU, aN, iR, cV, iS, iT, iU, iV int32
	var cW, bq, iW, iX, iY, iZ, i0, cX, br, i1, i2, i3, i4, i5, cY, bs int32
	var i6, i7, i8, i9, ja, cZ, aO, jb, jc, jd, je, jf, jg, c0, aP, jh int32
	var ji, jj, jk, jl, jm, c1, bt, jn, jo, jp, jq, jr, c2, bu, js, jt int32
	var ju, jv, jw, c3, bv, jx, jy, jz, jA, jB, c4, bw, jC, jD, jE, jF int32
	var jG, c5, bx, jH, jI, jJ, jK, jL, c6, by, jM, jN, jO, jP, jQ, c7 int32
	var bz, jR, jS, jT, jU, jV, c8, bA, jW, jX, jY, jZ, j0, c9, bB, j1 int32
	var j2, j3, j4, j5, da, bC, j6, j7, j8, j9, ka, db, aQ, kb, kc, kd int32
	var ke, kf, kg, dc, aR, kh, ki, kj, kk, kl, km, dd, aS, kn, ko, kp int32
	var kq, kr, ks, de, aT, kt, ku, kv, kw, kx, ky, df, aU, kz, kA, kB int32
	var kC, kD, kE, dg, bD, kF, kG, kH, kI, kJ, dh, bE, kK, kL, kM, kN int32
	var kO, di, bF, kP, kQ, kR, kS, kT, dj, bG, kU, kV, kW, kX, kY, dk int32
	var bH, kZ, k0, k1, k2, k3, dl, bI, k4, k5, k6, k7, k8, dm, bJ, k9 int32
	var la, lb, lc, ld, dn, bK, le, lf, lg, lh, li, do, bL, lj, lk, ll int32
	var lm, ln, dp, bM, lo, lp, lq, lr, ls, dq, L, lt, lu, lv, lw, lx int32
	var ly, lz, dr, aV, lA, lB, lC, lD, lE, lF, ds, o, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, dt, bN, lP, lQ, lR, lS, lT, du, n, lU, lV int32
	var lW, lX, lY, lZ, l0, l1, l2, l3, dv, bO, l4, l5, l6, l7, l8, dw int32
	var aW, l9, ma, mb, mc, md, me, dx, bP, mf, mg, mh, mi, mj, dy, aX int32
	var mk, ml, mm, mn, mo, mp, dz, aY, mq, mr, ms, mt, mu, mv, dA, aZ int32
	var mw, mx, my, mz, mA, mB, dB, u, mC, mD, mE, mF, mG, mH, mI, mJ int32
	var dC, a0, mK, mL, mM, mN, mO, mP, dD, a1, mQ, mR, mS, mT, mU, mV int32
	var dE, a2, mW, mX, mY, mZ, m0, m1, dF, v, m2, m3, m4, m5, m6, m7 int32
	var m8, m9, dG, bQ, na, nb, nc, nd, ne, dH, bR, nf, ng, nh, ni, nj int32
	var dI, bS, nk, nl, nm, nn, no, dJ, a3, np, nq, nr, ns, nt, nu, dK int32
	var bT, nv, nw, nx, ny, nz, dL, bU, nA, nB, nC, nD, nE, dM, a4, nF int32
	var nG, nH, nI, nJ, nK, dN, bV, nL, nM, nN, nO, nP, dO, bW, nQ, nR int32
	var nS, nT, nU, dP, bX, nV, nW, nX, nY, nZ, dQ, bY, n0, n1, n2, n3 int32
	var n4, dR, bZ, n5, n6, n7, n8, n9, dS, b0, oa, ob, oc, od, oe, dT int32
	var b1, of, og, oh, oi, oj, dU, a5, ok, ol, om, on, oo, op, dV, k int32
	var oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, dW, N, oC, oD int32
	var oE, oF, oG, oH, oI, dX, g, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, dY, l, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, pb, pc, dZ, O, pd, pe, pf, pg, ph, pi, pj int32
	var d0, P, pk, pl, pm, pn, po, pp, pq, d1, Q, pr, ps, pt, pu, pv int32
	var pw, px, d2, w, py, pz, pA, pB, pC, pD, pE, pF, d3, R, pG, pH int32
	var pI, pJ, pK, pL, pM, d4, S, pN, pO, pP, pQ, pR, pS, pT, d5, T int32
	var pU, pV, pW, pX, pY, pZ, p0, d6, U, p1, p2, p3, p4, p5, p6, p7 int32
	var d7, V, p8, p9, qa, qb, qc, qd, qe, d8, W, qf, qg, qh, qi, qj int32
	var qk, ql, d9, X, qm, qn, qo, qp, qq, qr, qs, ea, Y, qt, qu, qv int32
	var qw, qx, qy, qz, eb, p, qA, qB, qC, qD, qE, qF, qG, qH, qI, ec int32
	var x, qJ, qK, qL, qM, qN, qO, qP, qQ, ed, Z, qR, qS, qT, qU, qV int32
	var qW, qX, ee, a6, qY, qZ, q0, q1, q2, q3, ef, aa, q4, q5, q6, q7 int32
	var q8, q9, ra, eg, y, rb, rc, rd, re, rf, rg, rh, ri, eh, ab, rj int32
	var rk, rl, rm, rn, ro, rp, ei, ac, rq, rr, rs, rt, ru, rv, rw, ej int32
	var ad, rx, ry, rz, rA, rB, rC, rD, ek, ae, rE, rF, rG, rH, rI, rJ int32
	var rK, el, z, rL, rM, rN, rO, rP, rQ, rR, rS, em, A, rT, rU, rV int32
	var en, rW, rX, rY, rZ, eo, B, r0, r1, r2, r3, r4, r5, r6, r7, ep int32
	var q, r8, r9, sa, sb, sc, sd, se, sf, sg, eq, C, sh, si, sj, sk int32
	var sl, sm, sn, so, er, af, sp, sq, sr, ss, st, su, sv, es, ag, sw int32
	var sx, sy, sz, sA, sB, sC, et, D, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var eu, ah, sL, sM, sN, sO, sP, sQ, sR, ev, ai, sS, sT, sU, sV, sW int32
	var sX, sY, ew, E, sZ, s0, s1, s2, s3, s4, s5, s6, ex, F, s7, s8 int32
	var s9, ta, tb, tc, td, te, ey, G, tf, tg, th, ti, tj, tk, tl, tm int32
	var ez, aj, tn, to, tp, tq, tr, ts, tt, eA, ak, tu, tv, tw, tx, ty int32
	var tz, tA, eB, al, tB, tC, tD, tE, tF, tG, tH, eC, am, tI, tJ, tK int32
	var tL, tM, tN, tO, eD, an, tP, tQ, tR, tS, tT, tU, tV, eE, ao, tW int32
	var tX, tY, tZ, t0, t1, t2, eF, ap, t3, t4, t5, t6, t7, t8, t9, eG int32
	var aq, ua, ub, uc, ud, ue, uf, ug, eH, H, uh, ui, uj, uk, ul, um int32
	var un, uo, eI, i, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA int32
	var uB, uC, uD, eJ, r, uE, uF, uG, uH, uI, uJ, uK, uL, uM, eK, ar int32
	var uN, uO, uP, uQ, uR, uS, uT, eL, as, uU, uV, uW, uX, uY, uZ, u0 int32
	var eM, at, u1, u2, u3, u4, u5, u6, u7, eN, au, u8, u9, va, vb, vc int32
	var vd, ve, eO, a7, vf, vg, vh, vi, vj, vk, eP, s, vl, vm, vn, vo int32
	var vp, vq, vr, vs, vt, eQ, j, vu, vv, vw, vx, vy, vz, vA, vB, vC int32
	var vD, eR, vE, vF, vG, vH, eS, e, vI, vJ, vK, vL, vM, vN, vO, vP int32
	var vQ, vR, vS, vT, vU, vV, vW, vX, b3, eT, vY, vZ, v0, v1, eU, d int32
	var v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh int32
	var wi, wj, wk, wl, wm, wn, wo, wp, eV, f, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, eW int32
	var eX, eY, b4, eZ, b5, e0, e1, b2 int32
	var wL int64
	e2 = m.G0
	b = e2 - 752
	m.G0 = b
	b6 = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		b2 = b6
		goto b
	}
	a8 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	b7 = Fn781(m, b+652, b+656, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5]))) = b7
	if b7 == 0 {
		goto a
	}
	a9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	fb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	fc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	b8 = Fn781(m, b+648, b+656, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8]))) = b8
	if b8 == 0 {
		goto a
	}
	ba = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[10])))
	b9 = Fn781(m, b+644, b+656, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11]))) = b9
	if b9 == 0 {
		goto a
	}
	t = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	fo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	ca = Fn781(m, b+640, b+656, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19]))) = ca
	if ca == 0 {
		goto a
	}
	bb = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	ft = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	cb = Fn781(m, b+636, b+656, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22]))) = cb
	if cb == 0 {
		goto a
	}
	bc = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	fy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	fz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	cc = Fn781(m, b+632, b+656, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[24]))) = cc
	if cc == 0 {
		goto a
	}
	bd = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	cd = Fn781(m, b+628, b+656, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[26]))) = cd
	if cd == 0 {
		goto a
	}
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2])))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	ce = Fn781(m, b+624, b+656, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[28]))) = ce
	if ce == 0 {
		goto a
	}
	bf = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	fO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	cf = Fn781(m, b+620, b+656, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30]))) = cf
	if cf == 0 {
		goto a
	}
	h = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fP
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cg
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	ch = Fn781(m, b+616, b+656, f2, cg, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))) = ch
	if ch == 0 {
		goto a
	}
	bg = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	ci = Fn781(m, b+612, b+656, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[46]))) = ci
	if ci == 0 {
		goto a
	}
	bh = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	gc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	gd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	cj = Fn781(m, b+608, b+656, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49]))) = cj
	if cj == 0 {
		goto a
	}
	bi = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	gh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	gi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
	ck = Fn781(m, b+604, b+656, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[51]))) = ck
	if ck == 0 {
		goto a
	}
	bj = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	gm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	gn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[53])))
	cl = Fn781(m, b+600, b+656, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[54]))) = cl
	if cl == 0 {
		goto a
	}
	bk = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[56])))
	gt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	cm = Fn781(m, b+596, b+656, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[58]))) = cm
	if cm == 0 {
		goto a
	}
	bl = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	gx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[60])))
	gy = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	cn = Fn781(m, b+592, b+656, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[62]))) = cn
	if cn == 0 {
		goto a
	}
	av = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	co = Fn781(m, b+588, b+656, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[67]))) = co
	if co == 0 {
		goto a
	}
	I = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	cp = Fn781(m, b+584, b+656, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73]))) = cp
	if cp == 0 {
		goto a
	}
	aw = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gM
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cq
	gN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	cr = Fn781(m, b+580, b+656, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77]))) = cr
	if cr == 0 {
		goto a
	}
	bm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	gU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	cs = Fn781(m, b+576, b+656, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81]))) = cs
	if cs == 0 {
		goto a
	}
	ax = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gW
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ct
	gX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	cu = Fn781(m, b+572, b+656, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84]))) = cu
	if cu == 0 {
		goto a
	}
	ay = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g1
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cv
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[87])))
	cw = Fn781(m, b+568, b+656, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[88]))) = cw
	if cw == 0 {
		goto a
	}
	bn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	ha = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[91])))
	cx = Fn781(m, b+564, b+656, g8, g9, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[92]))) = cx
	if cx == 0 {
		goto a
	}
	az = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hb
	cy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cy
	hc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	hf = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	cz = Fn781(m, b+560, b+656, he, cy, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96]))) = cz
	if cz == 0 {
		goto a
	}
	J = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	cA = Fn781(m, b+556, b+656, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102]))) = cA
	if cA == 0 {
		goto a
	}
	aA = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	hr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	hs = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[106])))
	cB = Fn781(m, b+552, b+656, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107]))) = cB
	if cB == 0 {
		goto a
	}
	aB = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	hx = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109])))
	hy = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[110])))
	cC = Fn781(m, b+548, b+656, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[111]))) = cC
	if cC == 0 {
		goto a
	}
	aC = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	hD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113])))
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[114])))
	cD = Fn781(m, b+544, b+656, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115]))) = cD
	if cD == 0 {
		goto a
	}
	bo = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	hI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[117])))
	cE = Fn781(m, b+540, b+656, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118]))) = cE
	if cE == 0 {
		goto a
	}
	aD = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	hO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[93])))
	hP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[120])))
	cF = Fn781(m, b+536, b+656, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[121]))) = cF
	if cF == 0 {
		goto a
	}
	aE = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	hU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	hV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[124])))
	cG = Fn781(m, b+532, b+656, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[125]))) = cG
	if cG == 0 {
		goto a
	}
	K = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	h1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	h2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	cH = Fn781(m, b+528, b+656, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130]))) = cH
	if cH == 0 {
		goto a
	}
	aF = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[132])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[133])))
	cI = Fn781(m, b+524, b+656, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[134]))) = cI
	if cI == 0 {
		goto a
	}
	aG = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h9
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cJ
	ia = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	ic = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[75])))
	id = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[136])))
	cK = Fn781(m, b+520, b+656, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137]))) = cK
	if cK == 0 {
		goto a
	}
	aH = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ie
	cL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cL
	ig = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	ii = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	ij = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	cM = Fn781(m, b+516, b+656, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140]))) = cM
	if cM == 0 {
		goto a
	}
	aI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = im
	in = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	io = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[75])))
	ip = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[142])))
	cN = Fn781(m, b+512, b+656, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143]))) = cN
	if cN == 0 {
		goto a
	}
	aJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = is
	it = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	iu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[145])))
	iv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[146])))
	cO = Fn781(m, b+508, b+656, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[147]))) = cO
	if cO == 0 {
		goto a
	}
	aK = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iw
	cP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cP
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	iz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	iA = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[139])))
	cQ = Fn781(m, b+504, b+656, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[149]))) = cQ
	if cQ == 0 {
		goto a
	}
	bp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	iE = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	iF = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[151])))
	cR = Fn781(m, b+500, b+656, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[152]))) = cR
	if cR == 0 {
		goto a
	}
	aL = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[154])))
	iL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[155])))
	cS = Fn781(m, b+496, b+656, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[156]))) = cS
	if cS == 0 {
		goto a
	}
	aM = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iM
	cT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cT
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	iP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[158])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[159])))
	cU = Fn781(m, b+492, b+656, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[160]))) = cU
	if cU == 0 {
		goto a
	}
	aN = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iR
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cV
	iS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	iU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[162])))
	iV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	cW = Fn781(m, b+488, b+656, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[163]))) = cW
	if cW == 0 {
		goto a
	}
	bq = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[165])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[166])))
	cX = Fn781(m, b+484, b+656, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[167]))) = cX
	if cX == 0 {
		goto a
	}
	br = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	i4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[158])))
	i5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[169])))
	cY = Fn781(m, b+480, b+656, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[170]))) = cY
	if cY == 0 {
		goto a
	}
	bs = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[162])))
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[172])))
	cZ = Fn781(m, b+476, b+656, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[173]))) = cZ
	if cZ == 0 {
		goto a
	}
	aO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	jf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[158])))
	jg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[155])))
	c0 = Fn781(m, b+472, b+656, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175]))) = c0
	if c0 == 0 {
		goto a
	}
	aP = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	jl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[162])))
	jm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[177])))
	c1 = Fn781(m, b+468, b+656, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178]))) = c1
	if c1 == 0 {
		goto a
	}
	bt = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	jq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[158])))
	jr = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[180])))
	c2 = Fn781(m, b+464, b+656, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[181]))) = c2
	if c2 == 0 {
		goto a
	}
	bu = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2])))
	jv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[162])))
	jw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[180])))
	c3 = Fn781(m, b+460, b+656, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[183]))) = c3
	if c3 == 0 {
		goto a
	}
	bv = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2])))
	jA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[158])))
	jB = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[185])))
	c4 = Fn781(m, b+456, b+656, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[186]))) = c4
	if c4 == 0 {
		goto a
	}
	bw = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[2])))
	jF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[162])))
	jG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[185])))
	c5 = Fn781(m, b+452, b+656, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[188]))) = c5
	if c5 == 0 {
		goto a
	}
	bx = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	jK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[165])))
	jL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[190])))
	c6 = Fn781(m, b+448, b+656, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[191]))) = c6
	if c6 == 0 {
		goto a
	}
	by = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	jP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[165])))
	jQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[193])))
	c7 = Fn781(m, b+444, b+656, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[194]))) = c7
	if c7 == 0 {
		goto a
	}
	bz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2])))
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[196])))
	jV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[197])))
	c8 = Fn781(m, b+440, b+656, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[198]))) = c8
	if c8 == 0 {
		goto a
	}
	bA = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[200])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[197])))
	c9 = Fn781(m, b+436, b+656, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[201]))) = c9
	if c9 == 0 {
		goto a
	}
	bB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[203])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[197])))
	da = Fn781(m, b+432, b+656, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[204]))) = da
	if da == 0 {
		goto a
	}
	bC = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[2])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[206])))
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[197])))
	db = Fn781(m, b+428, b+656, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[207]))) = db
	if db == 0 {
		goto a
	}
	aQ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[196])))
	kg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[124])))
	dc = Fn781(m, b+424, b+656, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[209]))) = dc
	if dc == 0 {
		goto a
	}
	aR = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	kl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[200])))
	km = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[124])))
	dd = Fn781(m, b+420, b+656, kk, kl, km, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[211]))) = dd
	if dd == 0 {
		goto a
	}
	aS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	kr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[203])))
	ks = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[124])))
	de = Fn781(m, b+416, b+656, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[213]))) = de
	if de == 0 {
		goto a
	}
	aT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[206])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[215])))
	df = Fn781(m, b+412, b+656, kw, kx, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[216]))) = df
	if df == 0 {
		goto a
	}
	aU = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	kD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[218])))
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[219])))
	dg = Fn781(m, b+408, b+656, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[220]))) = dg
	if dg == 0 {
		goto a
	}
	bD = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	kI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[165])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[166])))
	dh = Fn781(m, b+404, b+656, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[222]))) = dh
	if dh == 0 {
		goto a
	}
	bE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	kN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[196])))
	kO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[190])))
	di = Fn781(m, b+400, b+656, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[224]))) = di
	if di == 0 {
		goto a
	}
	bF = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	kS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[200])))
	kT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[190])))
	dj = Fn781(m, b+396, b+656, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[226]))) = dj
	if dj == 0 {
		goto a
	}
	bG = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[2])))
	kX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[203])))
	kY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	dk = Fn781(m, b+392, b+656, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[228]))) = dk
	if dk == 0 {
		goto a
	}
	bH = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[206])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[190])))
	dl = Fn781(m, b+388, b+656, k1, k2, k3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[230]))) = dl
	if dl == 0 {
		goto a
	}
	bI = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[2])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[165])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[117])))
	dm = Fn781(m, b+384, b+656, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[232]))) = dm
	if dm == 0 {
		goto a
	}
	bJ = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2])))
	lc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[200])))
	ld = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[234])))
	dn = Fn781(m, b+380, b+656, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[235]))) = dn
	if dn == 0 {
		goto a
	}
	bK = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	lh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[196])))
	li = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[190])))
	do = Fn781(m, b+376, b+656, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[237]))) = do
	if do == 0 {
		goto a
	}
	bL = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	lm = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[200])))
	ln = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[239])))
	dp = Fn781(m, b+372, b+656, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[240]))) = dp
	if dp == 0 {
		goto a
	}
	bM = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[2])))
	lr = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	ls = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[242])))
	dq = Fn781(m, b+368, b+656, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[243]))) = dq
	if dq == 0 {
		goto a
	}
	L = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	ly = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	lz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	dr = Fn781(m, b+364, b+656, lx, ly, lz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[248]))) = dr
	if dr == 0 {
		goto a
	}
	aV = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	lE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[165])))
	lF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[250])))
	ds = Fn781(m, b+360, b+656, lD, lE, lF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[251]))) = ds
	if ds == 0 {
		goto a
	}
	o = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	lN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	lO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	dt = Fn781(m, b+356, b+656, lM, lN, lO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256]))) = dt
	if dt == 0 {
		goto a
	}
	bN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	lS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[40])))
	lT = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[258])))
	du = Fn781(m, b+352, b+656, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[259]))) = du
	if du == 0 {
		goto a
	}
	n = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	l2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	l3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	dv = Fn781(m, b+348, b+656, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266]))) = dv
	if dv == 0 {
		goto a
	}
	bO = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[200])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[234])))
	dw = Fn781(m, b+344, b+656, l6, l7, l8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[268]))) = dw
	if dw == 0 {
		goto a
	}
	aW = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	md = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[270])))
	me = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[124])))
	dx = Fn781(m, b+340, b+656, mc, md, me, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[271]))) = dx
	if dx == 0 {
		goto a
	}
	bP = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2])))
	mi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38])))
	mj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[273])))
	dy = Fn781(m, b+336, b+656, mh, mi, mj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[274]))) = dy
	if dy == 0 {
		goto a
	}
	aX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	mo = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[276])))
	mp = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[277])))
	dz = Fn781(m, b+332, b+656, mn, mo, mp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[278]))) = dz
	if dz == 0 {
		goto a
	}
	aY = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	mu = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[132])))
	mv = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[280])))
	dA = Fn781(m, b+328, b+656, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[281]))) = dA
	if dA == 0 {
		goto a
	}
	aZ = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[132])))
	mB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[283])))
	dB = Fn781(m, b+324, b+656, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[284]))) = dB
	if dB == 0 {
		goto a
	}
	u = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	mI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[286])))
	dC = Fn781(m, b+320, b+656, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[287]))) = dC
	if dC == 0 {
		goto a
	}
	a0 = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[2])))
	mO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[31])))
	mP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[289])))
	dD = Fn781(m, b+316, b+656, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[290]))) = dD
	if dD == 0 {
		goto a
	}
	a1 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	mU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
	mV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[292])))
	dE = Fn781(m, b+312, b+656, mT, mU, mV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[293]))) = dE
	if dE == 0 {
		goto a
	}
	a2 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	m0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[295])))
	m1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[155])))
	dF = Fn781(m, b+308, b+656, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[296]))) = dF
	if dF == 0 {
		goto a
	}
	v = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	m8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300])))
	m9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301])))
	dG = Fn781(m, b+304, b+656, m7, m8, m9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[302]))) = dG
	if dG == 0 {
		goto a
	}
	bQ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2])))
	nd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	ne = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[304])))
	dH = Fn781(m, b+300, b+656, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[305]))) = dH
	if dH == 0 {
		goto a
	}
	bR = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	ni = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[109])))
	nj = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[307])))
	dI = Fn781(m, b+296, b+656, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[308]))) = dI
	if dI == 0 {
		goto a
	}
	bS = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[2])))
	nn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[86])))
	no = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[310])))
	dJ = Fn781(m, b+292, b+656, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[311]))) = dJ
	if dJ == 0 {
		goto a
	}
	a3 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	nt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	nu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[313])))
	dK = Fn781(m, b+288, b+656, ns, nt, nu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[314]))) = dK
	if dK == 0 {
		goto a
	}
	bT = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2])))
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[316])))
	nz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[117])))
	dL = Fn781(m, b+284, b+656, nx, ny, nz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[317]))) = dL
	if dL == 0 {
		goto a
	}
	bU = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[2])))
	nD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	nE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	dM = Fn781(m, b+280, b+656, nC, nD, nE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[319]))) = dM
	if dM == 0 {
		goto a
	}
	a4 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	nJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	nK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[321])))
	dN = Fn781(m, b+276, b+656, nI, nJ, nK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[322]))) = dN
	if dN == 0 {
		goto a
	}
	bV = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	nO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[324])))
	nP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[325])))
	dO = Fn781(m, b+272, b+656, nN, nO, nP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[326]))) = dO
	if dO == 0 {
		goto a
	}
	bW = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	nT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	nU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[117])))
	dP = Fn781(m, b+268, b+656, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[328]))) = dP
	if dP == 0 {
		goto a
	}
	bX = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	nY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[90])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[330])))
	dQ = Fn781(m, b+264, b+656, nX, nY, nZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[331]))) = dQ
	if dQ == 0 {
		goto a
	}
	bY = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[40])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[117])))
	dR = Fn781(m, b+260, b+656, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[333]))) = dR
	if dR == 0 {
		goto a
	}
	bZ = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[90])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[335])))
	dS = Fn781(m, b+256, b+656, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[336]))) = dS
	if dS == 0 {
		goto a
	}
	b0 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	od = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[40])))
	oe = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[117])))
	dT = Fn781(m, b+252, b+656, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[338]))) = dT
	if dT == 0 {
		goto a
	}
	b1 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = of
	og = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[2])))
	oi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[75])))
	oj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[335])))
	dU = Fn781(m, b+248, b+656, oh, oi, oj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[340]))) = dU
	if dU == 0 {
		goto a
	}
	a5 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = om
	on = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	oo = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[344])))
	op = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[345])))
	dV = Fn781(m, b+244, b+656, on, oo, op, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[346]))) = dV
	if dV == 0 {
		goto a
	}
	k = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = or
	os = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	oz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[354])))
	oA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	oB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oB
	dW = Fn781(m, b+240, b+656, oy, oz, oA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357]))) = dW
	if dW == 0 {
		goto a
	}
	N = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	oH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[361])))
	oI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[362])))
	dX = Fn781(m, b+236, b+656, oG, oH, oI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[363]))) = dX
	if dX == 0 {
		goto a
	}
	g = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	o0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	dY = Fn781(m, b+232, b+656, oY, oZ, o0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376]))) = dY
	if dY == 0 {
		goto a
	}
	l = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	pa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	pb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	pc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pc
	dZ = Fn781(m, b+228, b+656, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383]))) = dZ
	if dZ == 0 {
		goto a
	}
	O = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pg
	ph = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	pi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[387])))
	pj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[388])))
	d0 = Fn781(m, b+224, b+656, ph, pi, pj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[389]))) = d0
	if d0 == 0 {
		goto a
	}
	P = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	pp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[391])))
	pq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[392])))
	d1 = Fn781(m, b+220, b+656, po, pp, pq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[393]))) = d1
	if d1 == 0 {
		goto a
	}
	Q = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	pw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[397])))
	px = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[398])))
	d2 = Fn781(m, b+216, b+656, pv, pw, px, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[399]))) = d2
	if d2 == 0 {
		goto a
	}
	w = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	pE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[402])))
	pF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[403])))
	d3 = Fn781(m, b+212, b+656, pD, pE, pF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[404]))) = d3
	if d3 == 0 {
		goto a
	}
	R = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	pL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[407])))
	pM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[408])))
	d4 = Fn781(m, b+208, b+656, pK, pL, pM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[409]))) = d4
	if d4 == 0 {
		goto a
	}
	S = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	pS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[412])))
	pT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[413])))
	d5 = Fn781(m, b+204, b+656, pR, pS, pT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[414]))) = d5
	if d5 == 0 {
		goto a
	}
	T = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	pZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[417])))
	p0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[418])))
	d6 = Fn781(m, b+200, b+656, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[419]))) = d6
	if d6 == 0 {
		goto a
	}
	U = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	p6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[422])))
	p7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[423])))
	d7 = Fn781(m, b+196, b+656, p5, p6, p7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[424]))) = d7
	if d7 == 0 {
		goto a
	}
	V = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	qd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[427])))
	qe = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[428])))
	d8 = Fn781(m, b+192, b+656, qc, qd, qe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[429]))) = d8
	if d8 == 0 {
		goto a
	}
	W = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	qk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[432])))
	ql = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[433])))
	d9 = Fn781(m, b+188, b+656, qj, qk, ql, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[434]))) = d9
	if d9 == 0 {
		goto a
	}
	X = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	qr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[437])))
	qs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[438])))
	ea = Fn781(m, b+184, b+656, qq, qr, qs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[439]))) = ea
	if ea == 0 {
		goto a
	}
	Y = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	qy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[442])))
	qz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[443])))
	eb = Fn781(m, b+180, b+656, qx, qy, qz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[444]))) = eb
	if eb == 0 {
		goto a
	}
	p = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qC
	qD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	qH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[447])))
	qI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[448])))
	ec = Fn781(m, b+176, b+656, qG, qH, qI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[449]))) = ec
	if ec == 0 {
		goto a
	}
	x = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	qP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[452])))
	qQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[453])))
	ed = Fn781(m, b+172, b+656, qO, qP, qQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[454]))) = ed
	if ed == 0 {
		goto a
	}
	Z = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[456])))
	qX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[457])))
	ee = Fn781(m, b+168, b+656, qV, qW, qX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[458]))) = ee
	if ee == 0 {
		goto a
	}
	a6 = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	q2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[461])))
	q3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[462])))
	ef = Fn781(m, b+164, b+656, q1, q2, q3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[463]))) = ef
	if ef == 0 {
		goto a
	}
	aa = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[465])))
	ra = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[466])))
	eg = Fn781(m, b+160, b+656, q8, q9, ra, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[467]))) = eg
	if eg == 0 {
		goto a
	}
	y = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rd
	re = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = re
	rf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	rh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[469])))
	ri = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[470])))
	eh = Fn781(m, b+156, b+656, rg, rh, ri, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[471]))) = eh
	if eh == 0 {
		goto a
	}
	ab = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rm
	rn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	ro = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[473])))
	rp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[474])))
	ei = Fn781(m, b+152, b+656, rn, ro, rp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[475]))) = ei
	if ei == 0 {
		goto a
	}
	ac = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rr
	rs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rt
	ru = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	rv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[478])))
	rw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[479])))
	ej = Fn781(m, b+148, b+656, ru, rv, rw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[480]))) = ej
	if ej == 0 {
		goto a
	}
	ad = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rx
	ry = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	rC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[483])))
	rD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[484])))
	ek = Fn781(m, b+144, b+656, rB, rC, rD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[485]))) = ek
	if ek == 0 {
		goto a
	}
	ae = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[487])))
	rK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[488])))
	el = Fn781(m, b+140, b+656, rI, rJ, rK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[489]))) = el
	if el == 0 {
		goto a
	}
	z = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	rR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[492])))
	rS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[493])))
	em = Fn781(m, b+136, b+656, rQ, rR, rS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[494]))) = em
	if em == 0 {
		goto a
	}
	A = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rT
	rU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rV
	en = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = en
	rW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	rY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[497])))
	rZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[498])))
	eo = Fn781(m, b+132, b+656, rX, rY, rZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[499]))) = eo
	if eo == 0 {
		goto a
	}
	B = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r0
	r1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	r6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[502])))
	r7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[503])))
	ep = Fn781(m, b+128, b+656, r5, r6, r7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[504]))) = ep
	if ep == 0 {
		goto a
	}
	q = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	sf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[507])))
	sg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[508])))
	eq = Fn781(m, b+124, b+656, se, sf, sg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[509]))) = eq
	if eq == 0 {
		goto a
	}
	C = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = si
	sj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	sn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[512])))
	so = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[513])))
	er = Fn781(m, b+120, b+656, sm, sn, so, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[514]))) = er
	if er == 0 {
		goto a
	}
	af = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	su = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[517])))
	sv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[518])))
	es = Fn781(m, b+116, b+656, st, su, sv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[519]))) = es
	if es == 0 {
		goto a
	}
	ag = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	sB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[522])))
	sC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[523])))
	et = Fn781(m, b+112, b+656, sA, sB, sC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[524]))) = et
	if et == 0 {
		goto a
	}
	D = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	sJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[527])))
	sK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[528])))
	eu = Fn781(m, b+108, b+656, sI, sJ, sK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[529]))) = eu
	if eu == 0 {
		goto a
	}
	ah = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sL
	sM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sO
	sP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	sQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[532])))
	sR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[533])))
	ev = Fn781(m, b+104, b+656, sP, sQ, sR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[534]))) = ev
	if ev == 0 {
		goto a
	}
	ai = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sT
	sU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	sX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[537])))
	sY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[538])))
	ew = Fn781(m, b+100, b+656, sW, sX, sY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[539]))) = ew
	if ew == 0 {
		goto a
	}
	E = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	s5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[543])))
	s6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[544])))
	ex = Fn781(m, b+96, b+656, s4, s5, s6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[545]))) = ex
	if ex == 0 {
		goto a
	}
	F = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ta
	tb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	td = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[548])))
	te = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[549])))
	ey = Fn781(m, b+92, b+656, tc, td, te, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[550]))) = ey
	if ey == 0 {
		goto a
	}
	G = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = th
	ti = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	tl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[554])))
	tm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[555])))
	ez = Fn781(m, b+88, b+656, tk, tl, tm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[556]))) = ez
	if ez == 0 {
		goto a
	}
	aj = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	ts = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[559])))
	tt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[560])))
	eA = Fn781(m, b+84, b+656, tr, ts, tt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[561]))) = eA
	if eA == 0 {
		goto a
	}
	ak = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tu
	tv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	tz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[564])))
	tA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[565])))
	eB = Fn781(m, b+80, b+656, ty, tz, tA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[566]))) = eB
	if eB == 0 {
		goto a
	}
	al = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tB
	tC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	tG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[569])))
	tH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[570])))
	eC = Fn781(m, b+76, b+656, tF, tG, tH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[571]))) = eC
	if eC == 0 {
		goto a
	}
	am = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tK
	tL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	tN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[574])))
	tO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[575])))
	eD = Fn781(m, b+72, b+656, tM, tN, tO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[576]))) = eD
	if eD == 0 {
		goto a
	}
	an = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tR
	tS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	tU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[579])))
	tV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[580])))
	eE = Fn781(m, b+68, b+656, tT, tU, tV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[581]))) = eE
	if eE == 0 {
		goto a
	}
	ao = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	t1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[583])))
	t2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[584])))
	eF = Fn781(m, b+64, b+656, t0, t1, t2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[585]))) = eF
	if eF == 0 {
		goto a
	}
	ap = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = t5
	t6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	t8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[587])))
	t9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[588])))
	eG = Fn781(m, b+60, b+656, t7, t8, t9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[589]))) = eG
	if eG == 0 {
		goto a
	}
	aq = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ub
	uc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uc
	ud = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	uf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[592])))
	ug = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[593])))
	eH = Fn781(m, b+56, b+656, ue, uf, ug, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[594]))) = eH
	if eH == 0 {
		goto a
	}
	H = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uh
	ui = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ui
	uj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uj
	uk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = uk
	ul = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	un = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[597])))
	uo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[598])))
	eI = Fn781(m, b+52, b+656, um, un, uo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[599]))) = eI
	if eI == 0 {
		goto a
	}
	i = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = us
	ut = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = uz
	uA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	uC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[605])))
	uD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[606])))
	eJ = Fn781(m, b+48, b+656, uB, uC, uD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[607]))) = eJ
	if eJ == 0 {
		goto a
	}
	r = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uG
	uH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	uL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[610])))
	uM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[611])))
	eK = Fn781(m, b+44, b+656, uK, uL, uM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[612]))) = eK
	if eK == 0 {
		goto a
	}
	ar = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uO
	uP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uP
	uQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	uS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[615])))
	uT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[616])))
	eL = Fn781(m, b+40, b+656, uR, uS, uT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[617]))) = eL
	if eL == 0 {
		goto a
	}
	as = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uU
	uV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	uZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[620])))
	u0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[621])))
	eM = Fn781(m, b+36, b+656, uY, uZ, u0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[622]))) = eM
	if eM == 0 {
		goto a
	}
	at = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = u1
	u2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	u6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[625])))
	u7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[626])))
	eN = Fn781(m, b+32, b+656, u5, u6, u7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[627]))) = eN
	if eN == 0 {
		goto a
	}
	au = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = u9
	va = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = va
	vb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	vd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[630])))
	ve = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[631])))
	eO = Fn781(m, b+28, b+656, vc, vd, ve, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[632]))) = eO
	if eO == 0 {
		goto a
	}
	a7 = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vf
	vg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vg
	vh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2])))
	vj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[636])))
	vk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[637])))
	eP = Fn781(m, b+24, b+656, vi, vj, vk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[638]))) = eP
	if eP == 0 {
		goto a
	}
	s = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vl
	vm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vm
	vn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vo
	vp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vq
	vr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	vs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[643])))
	vt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[644])))
	eQ = Fn781(m, b+20, b+656, vr, vs, vt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[645]))) = eQ
	if eQ == 0 {
		goto a
	}
	j = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vv
	vw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vy
	vz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = vD
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = eR
	vE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vE
	vF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	vG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[651])))
	vH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[652])))
	eS = Fn781(m, b+16, b+656, vF, vG, vH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[653]))) = eS
	if eS == 0 {
		goto a
	}
	e = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vK
	vL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vL
	vM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vM
	vN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = vN
	vO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = vP
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = vQ
	vR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = vS
	vT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = vX
	wL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = wL
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b3
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = eT
	vY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	vZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[662])))
	v0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[663])))
	v1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v1
	eU = Fn781(m, b+12, b+656, vY, vZ, v0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[665]))) = eU
	if eU == 0 {
		goto a
	}
	d = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = v2
	v3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = v3
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = v4
	v5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = v8
	v9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = v9
	wa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = wa
	wb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = wb
	wc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = wd
	we = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = we
	wf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = wf
	wg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = wh
	wi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = wj
	wk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[680])))
	wn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[681])))
	wo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	wp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = wp
	eV = Fn781(m, b+8, b+656, wo, wn, wm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[683]))) = eV
	if eV == 0 {
		goto a
	}
	f = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ws
	wt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = wt
	wu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ww
	wx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[684])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = wF
	wG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	wI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[691])))
	wJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[692])))
	wK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = wK
	eW = Fn781(m, b+4, b+656, wH, wI, wJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[694]))) = eW
	if eW == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		b2 = 0
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	b4 = 0
	if eY == b4 {
		e1 = b4
		goto c
	}
	b2 = b4
b:
	m.G0 = b + 752
	return b2
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b2 = e1
	goto b
a:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		b2 = b6
		goto b
	}
	b5 = -1
	e0 = eZ + b5
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		b2 = b5
		goto b
	}
	e1 = b5
	goto c
}
func Fn1100(m *base.Module, l0 int32) int32 {
	a := m.M
	var fS, pn, b, fT, fU, po, ea, pp, bH, fV, fW, pq, pr, ps, fX, eb int32
	var aC, pt, pu, cU, ec, fY, fZ, f0, f1, f2, bI, bq, f3, f4, e, f5 int32
	var f6, f7, f8, f9, ed, bJ, ah, ee, pv, pw, px, ef, ga, c, E, d int32
	var py, pz, pA, pB, gb, gc, gd, cV, r, br, ge, pC, gf, pD, pE, pF int32
	var pG, bK, eg, gg, gh, pH, gi, pI, pJ, pK, pL, pM, gj, pN, gk, pO int32
	var bL, gl, pP, gm, bM, gn, gp, bN, bs, gq, pQ, eh, pR, bO, gr, gs int32
	var pS, pT, pU, gt, ei, bP, gu, gv, gw, gx, gy, gz, V, s, gA, gB int32
	var pV, gC, pW, pX, pY, pZ, bQ, ej, gD, gE, p0, gF, p1, p2, p3, p4 int32
	var p5, gG, p6, gH, p7, bR, gI, p8, gJ, bS, gK, gL, gM, p9, gN, qa int32
	var gO, qb, qc, x, a1, gP, qd, ek, qe, bT, gQ, gR, qf, qg, qh, gS int32
	var ai, qi, gT, qj, gU, qk, ql, W, gV, gW, qm, qn, cW, el, gX, gY int32
	var gZ, g0, g1, bU, bt, g2, qo, qp, X, g3, g4, g5, g6, em, qq, qr int32
	var g7, cX, g8, qs, g9, qt, qu, qv, en, cY, ha, hb, hc, hd, he, hf int32
	var hg, qw, eo, qx, bV, hh, hi, qy, qz, qA, hj, ep, F, t, hk, hl int32
	var qB, hm, qC, qD, qE, qF, bW, eq, hn, ho, qG, hp, qH, qI, qJ, qK int32
	var qL, hq, qM, hr, qN, bX, hs, qO, ht, bY, hu, hv, hw, hx, hy, qP int32
	var er, qQ, cZ, hz, hA, qR, qS, qT, hB, hC, hD, hE, hF, aD, c0, qU int32
	var hG, qV, hH, qW, qX, G, hI, hJ, qY, bZ, qZ, q0, es, q1, q2, q3 int32
	var aj, q4, q5, q6, q7, q8, et, hK, hL, hM, q9, b0, hN, hO, ra, hP int32
	var rb, hQ, rc, rd, y, a2, hR, re, eu, rf, b1, hS, hT, rg, rh, ri int32
	var hU, ak, rj, hV, rk, hW, rl, rm, Y, hX, hY, hZ, rn, ro, c1, ev int32
	var h0, h1, h2, h3, bu, b2, h4, h5, rp, rq, Z, h6, h7, h8, h9, ew int32
	var rr, rs, ia, c2, ib, rt, ic, ru, rv, rw, ex, c3, id, ie, ig, ih int32
	var ii, ij, aE, rx, ey, a3, ry, ik, ez, il, eA, im, rz, a4, z, H int32
	var in, io, rA, eB, rB, b3, ip, iq, rC, rD, rE, eC, eD, eE, aF, rF int32
	var rG, c4, c5, ir, is, it, iu, b4, iv, bv, iw, v, ix, iy, iz, iA int32
	var c6, iB, rH, rI, iC, iD, c7, iE, rJ, iF, eF, iG, iH, b5, rK, rL int32
	var rM, rN, eG, iI, iJ, rO, rP, rQ, eH, b6, iK, eI, iL, eJ, iM, iN int32
	var iO, I, iP, iQ, eK, rR, eL, al, iR, iS, iT, iU, iV, rS, iW, iX int32
	var rT, rU, rV, rW, rX, iY, iZ, a5, i0, i1, c8, i2, i3, i4, i5, i6 int32
	var i7, i8, eM, i9, ja, eN, jb, jc, jd, c9, rY, rZ, aG, da, r0, je int32
	var r1, jf, r2, r3, R, jg, jh, r4, db, ji, eO, r5, r6, b7, jj, r7 int32
	var r8, jk, r9, sa, sb, sc, sd, se, bw, b8, jl, jm, eP, eQ, jn, jo int32
	var dc, a6, dd, de, sf, sg, eR, jp, jq, jr, js, jt, b9, eS, ju, jv int32
	var ca, aH, df, sh, jw, si, jx, sj, sk, A, jy, jz, sl, cb, sm, sn int32
	var eT, so, sp, sq, am, sr, ss, st, su, sv, eU, jA, jB, jC, sw, cc int32
	var jD, jE, bx, dg, aI, sx, jF, sy, jG, sz, sA, J, jH, jI, sB, cd int32
	var sC, sD, eV, sE, sF, sG, an, sH, sI, sJ, sK, sL, eW, jJ, jK, jL int32
	var sM, ce, jM, jN, eX, jO, dh, aJ, di, sN, jP, sO, jQ, sP, sQ, B int32
	var jR, jS, sR, cf, sS, sT, eY, sU, sV, sW, ao, sX, sY, sZ, s0, s1 int32
	var eZ, jT, jU, jV, s2, cg, jW, jX, s3, jY, s4, jZ, s5, s6, o, a7 int32
	var j0, j1, s7, e0, s8, ch, j2, j3, s9, ta, tb, j4, e1, a8, tc, j5 int32
	var td, j6, te, tf, ap, j7, j8, j9, tg, th, by, ci, ka, kb, e2, e3 int32
	var kc, kd, dj, a9, dk, dl, ti, tj, tk, dm, ke, kf, kg, kh, ki, aq int32
	var tl, tm, kj, dn, kk, tn, kl, to, tp, tq, e4, do, km, kn, ko, kp int32
	var kq, kr, aK, e5, dp, tr, ks, ts, kt, tt, tu, C, ku, kv, tv, cj int32
	var tw, tx, e6, ty, tz, tA, ar, tB, tC, tD, tE, tF, e7, kw, kx, ky int32
	var tG, ck, kz, kA, dq, dr, aL, tH, kB, tI, kC, tJ, tK, K, kD, kE int32
	var tL, cl, tM, tN, e8, tO, tP, tQ, as, tR, tS, tT, tU, tV, e9, kF int32
	var kG, kH, tW, cm, kI, kJ, cn, kK, aM, ds, tX, kL, tY, kM, tZ, t0 int32
	var D, kN, kO, t1, co, t2, t3, fa, t4, t5, t6, at, t7, t8, t9, ua int32
	var ub, fb, kP, kQ, kR, uc, cp, kS, kT, ud, kU, ue, kV, uf, ug, p int32
	var dt, ba, kW, uh, fc, ui, cq, kX, kY, uj, uk, ul, kZ, fd, bb, um int32
	var k0, un, k1, uo, up, aa, k2, k3, k4, uq, ur, bz, cr, k5, k6, fe int32
	var ff, k7, k8, aN, du, bc, dv, us, ut, ab, k9, la, lb, lc, fg, uu int32
	var uv, ld, dw, le, uw, lf, ux, uy, uz, fh, dx, lg, lh, li, lj, lk int32
	var ll, uA, lm, uB, ln, uC, uD, S, lo, uE, uF, uG, uH, lp, lq, lr int32
	var ls, lt, fi, lu, lv, lw, uI, lx, uJ, uK, ly, lz, dy, lA, lB, uL int32
	var fj, lC, bA, bB, T, U, dz, lD, lE, lF, lG, lH, lI, dA, lJ, lK int32
	var aO, fk, lL, bC, lM, bD, lN, au, q, lO, uM, fl, uN, cs, lP, lQ int32
	var uO, uP, uQ, lR, av, uR, lS, uS, lT, uT, uU, u, lU, lV, uV, uW int32
	var uX, uY, lW, uZ, lX, fm, lY, fn, fo, lZ, l1, fp, l2, u0, ct, l3 int32
	var fq, fr, l4, u1, l5, fs, bE, u2, u3, u4, dB, ft, l6, fu, l7, u5 int32
	var l8, fv, l9, u6, ma, cu, fw, u7, dC, mb, mc, u8, u9, dD, md, me int32
	var mf, mg, mh, mi, dE, mj, cv, fx, bd, mk, va, fy, vb, cw, ml, mm int32
	var vc, vd, ve, mn, be, mo, mp, mq, mr, ms, mt, vf, vg, vh, vi, cx int32
	var mu, vj, fz, vk, cy, mv, mw, vl, vm, vn, mx, aw, vo, vp, fA, fB int32
	var my, mz, mA, mB, mC, cz, bF, mD, n, mE, mF, mG, mH, dF, aP, mI int32
	var vq, vr, mJ, mK, dG, mL, vs, mM, fC, mN, mO, cA, vt, vu, vv, vw int32
	var fD, mP, mQ, vx, vy, vz, dH, mR, fE, mS, mT, mU, fF, cB, cC, mV int32
	var mW, L, cD, cE, cF, mX, mY, mZ, vA, fG, aQ, cG, m0, vB, vC, m1 int32
	var m2, m3, m4, m5, aR, aS, m6, m7, m8, m9, dI, na, nb, nc, dJ, nd int32
	var ne, nf, dK, ng, nh, ni, dL, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, cH, cI, cJ, ax, bf, w, vD, vE, nt, dM, nu, vF, nv, vG, vH int32
	var vI, nw, dN, nx, ny, nz, nA, nB, nC, vJ, nD, nE, vK, vL, vM, nF int32
	var nG, nH, nI, nJ, bg, bh, bi, nK, aT, aU, aV, aW, aX, nL, dO, nM int32
	var nN, nO, nP, nQ, nR, dP, dQ, cK, bj, vN, vO, vP, dR, dS, nS, nT int32
	var nU, nV, nW, bG, cL, nX, vQ, vR, ac, nY, nZ, n0, n1, n2, n3, bk int32
	var vS, vT, n4, dT, n5, vU, n6, vV, vW, vX, fH, dU, n7, n8, n9, oa int32
	var ob, oc, od, oe, vY, vZ, v0, v1, v2, of, v3, v4, dV, og, oh, v5 int32
	var oi, v6, oj, v7, v8, fI, ok, v9, fJ, wa, cM, ol, om, wb, wc, wd int32
	var on, fK, bl, we, oo, wf, op, wg, wh, ay, oq, or, os, wi, wj, cN int32
	var cO, ot, ou, fL, fM, ov, ow, aY, bm, dW, dX, wk, wl, wm, ox, oy int32
	var oz, oA, az, ad, wn, wo, oB, dY, oC, wp, oD, wq, wr, ws, fN, dZ int32
	var oE, oF, oG, oH, oI, oJ, oK, bn, fO, aA, wt, wu, oL, d0, oM, wv int32
	var oN, ww, wx, wy, fP, d1, oO, oP, oQ, oR, oS, oT, oU, oV, wz, wA int32
	var wB, wC, wD, oW, wE, wF, fQ, oX, oY, oZ, aZ, a0, j, k, l, o0 int32
	var f, g, h, i, cP, cQ, cR, cS, cT, o1, ae, af, N, O, aB, P int32
	var Q, ag, d2, o2, o3, o4, o5, d3, o6, o7, o8, o9, d4, pa, pb, pc int32
	var pd, pe, pf, pg, fR, d5, d6, d7, d8, ph, pi, bo, d9, bp, pj, pk int32
	var pl, pm int32
	_, _, _, _, _, _, _, _, _, _ = rN, rQ, rV, sc, u9, vw, vz, vM, v2, wD
	fS = 0
	pn = m.G0
	b = pn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cW:
	fU = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[695])))
	ea = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[696])))
	pp = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, ea, pp)
	a = m.M
	if bH == 0 {
		goto cX
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aC = bH
cZ:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pu = m.G32
	if pt == pu {
		goto c0
	}
	f2 = b + 140
	bI = aC
	bq = 0
	f3 = -2147483648
c1:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	e = Fn772(m, bI, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if bq == f4 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
U:
	f7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f9
	if e != 0 {
		goto c2
	}
	ed = f9
aS:
	bJ = 0
	ae = l0
	af = bJ
	N = bJ
	O = ed
	aB = 1532
	P = bJ
	Q = bJ
	ag = bJ
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto V
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < o2 {
		goto V
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = o3
	if o3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
V:
	if Q == 0 {
		goto W
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o4 {
		goto W
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = o5
	if o5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d3 == 0 {
		goto X
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o6 {
		goto X
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o7
	if o7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
X:
	if N == 0 {
		goto Y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o8 {
		goto Y
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o9
	if o9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d4 == 0 {
		goto Z
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pa {
		goto Z
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pb
	if pb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pc {
		goto aa
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pd
	if pd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	pg = m.G1
	Fn780(m, pg+8687, aB, pg+2244)
	a = m.M
	fR = 0
	if af == fR {
		bo = ae
		d9 = fR
		bp = ag
		goto ac
	}
	d5 = ae
	d6 = af
	d7 = fR
	d8 = ag
c3:
	ph = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ph {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pi
	if pi != 0 {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	bo = d5
	d9 = d7
	bp = d8
ac:
	if bp == 0 {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	if bo == 0 {
		goto ae
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pl {
		goto ae
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pm
	if pm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	m.G0 = b + 160
	return d9
c2:
	ah = b + 140
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	pv = m.G5
	pw = m.G14
	px = m.G26
	ef = base.B2i32(e == px)
	ga = ef | (base.B2i32(e == pw) | base.B2i32(e == pv))
	c = l0
	E = ee
	d = ee
f:
	py = m.G26
	if c == py {
		goto aT
	}
	pz = m.G14
	if c == pz {
		goto aT
	}
	pA = m.G5
	if c != pA {
		goto c4
	}
aT:
	pB = m.G26
	gd = base.B2i32(c == pB)
c5:
	if gd == 0 {
		goto aU
	}
	cV = 0
	r = Fn948(m, c, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	br = 1534
	if r == cV {
		f = c
		g = cV
		h = br
		i = d
		goto a
	}
	ge = 1
	pC = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[697])))
	if r == gf {
		bM = ge
		goto r
	}
	pD = m.G5
	if r != pD {
		goto c6
	}
	bM = 0
r:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bM != 0 {
		goto c7
	}
	bN = 0
	bs = Fn948(m, c, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	if bs == bN {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	gq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[695])))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[698])))
	pR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, pQ, eh, pR)
	a = m.M
	if bO == 0 {
		goto c8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = bO
da:
	gu = 0
	gv = m.Env.PySequence_Contains(m, bP, bs)
	a = m.M
	if gv < gu {
		f = c
		g = gu
		h = br
		i = d
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gw {
		goto aW
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gx
	if gx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if gv != 0 {
		goto aU
	}
c7:
	V = 0
	s = Fn948(m, c, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	gA = 1535
	if s == V {
		f = c
		g = V
		h = gA
		i = d
		goto a
	}
	gB = 1
	pV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[699])))
	if s == gC {
		bS = gB
		goto s
	}
	pW = m.G5
	if s != pW {
		goto db
	}
	bS = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gK {
		goto aY
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gL
	if gL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gM
	if bS == gM {
		goto dc
	}
	if E == 0 {
		goto af
	}
	p9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[370])))
	qa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gO == 0 {
		goto dd
	}
	qb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, e, gN)
	a = m.M
	x = qb
de:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	a1 = 1537
	if x == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	gP = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[695])))
	ek = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[700])))
	qe = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qd, ek, qe)
	a = m.M
	if bT == 0 {
		goto df
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		ai = bT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gQ + 1
	ai = bT
aZ:
	qi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[701])))
	qj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if gU == 0 {
		goto dg
	}
	qk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, ai, gT)
	a = m.M
	W = qk
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	if W == 0 {
		j = ai
		k = V
		l = a1
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	qm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qn = m.G32
	if qm == qn {
		goto di
	}
	g1 = -2147483647
	bU = W
	bt = 0
	g2 = ah
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qp
	X = Fn772(m, bU, g2, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	if bt == 0 {
		goto ag
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto ag
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ag:
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a1:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	if X == em {
		aZ = a1
		a0 = em
		goto d
	}
	qq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qr = m.G11
	if qq != qr {
		goto dk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if g7 <= cX {
		goto a2
	}
	if cX <= g7>>1 {
		goto a2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = g8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cX + 1
	qs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+cX<<2))) = X
t:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto af
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	hg = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[695])))
	eo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[703])))
	qx = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qw, eo, qx)
	a = m.M
	if bV == 0 {
		goto dm
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	aA = bV
do:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wu = m.G11
	if wt != wu {
		goto dp
	}
	oL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oL <= d0 {
		goto a4
	}
	if d0 <= oL>>1 {
		goto a4
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oM {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oM + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0 + 1
	wv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+d0<<2))) = aA
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oQ {
		goto a5
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oR
	if oR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+56))
	if oU == oS {
		goto dr
	}
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if oV != 0 {
		goto ds
	}
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wA = m.G1
	wB = m.G16
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_Format(m, wC, wA+71579, b+128)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oW
	f = c
	g = oW
	h = 1541
	i = d
a:
	cP = f
	cQ = g
	cR = h
	cS = 0
	cT = i
v:
	o1 = 0
	ae = cP
	af = e
	N = o1
	O = cQ
	aB = cR
	P = cS
	Q = o1
	ag = cT
	goto c
cX:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a6
	}
	pq = m.G20
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, fW, pr)
	a = m.M
	if ps != 0 {
		goto dt
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fX
	ed = fX
	goto aS
a6:
	eb = Fn783(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eb
	if eb != 0 {
		aC = eb
		goto cZ
	}
	ed = 0
	goto aS
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
c0:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fY {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fY + 1
du:
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto a7
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	f2 = b + 136
	bI = cU
	bq = ec
	f3 = 1
	goto c1
b:
	o0 = 0
	ae = c
	af = e
	N = j
	O = k
	aB = l
	P = o0
	Q = o0
	ag = d
	goto c
d:
	cP = c
	cQ = 0
	cR = aZ
	cS = a0
	cT = d
	goto v
dw:
	cP = c
	cQ = 0
	cR = 1539
	cS = oZ
	cT = d
	goto v
c4:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gb <= gc {
		gd = gc
		goto c5
	}
	f = c
	g = gb
	h = 1534
	i = d
	goto a
a8:
	dP = 0
	dQ = 1544
	cK = Fn948(m, c, dP, dP)
	a = m.M
	if cK == dP {
		f = c
		g = dP
		h = dQ
		i = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vN = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	vO = m.G32
	if vN == vO {
		goto dx
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nW = -2147483646
	bG = vP
	cL = bj
	nX = ah
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	ac = Fn772(m, cL, nX, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if bG == 0 {
		goto ah
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nY {
		goto ah
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nZ
	if nZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < n0 {
		goto a9
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = n1
	if n1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a9:
	n2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n2 {
		goto ba
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n3
	if n3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ba:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	if ac == bk {
		f = c
		g = bk
		h = dQ
		i = d
		goto a
	}
	vS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vT = m.G11
	if vS != vT {
		goto dz
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n4 <= dT {
		goto bb
	}
	if dT <= n4>>1 {
		goto bb
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT + 1
	vU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dT<<2))) = ac
w:
	n9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n9 {
		goto bc
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oa
	if oa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bc:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == ob {
		goto dB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	if oe != 0 {
		goto dC
	}
dB:
	vY = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vY
	vZ = m.G1
	v0 = m.G16
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_Format(m, v1, vZ+71579, b+112)
	a = m.M
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = of
	f = c
	g = of
	h = 1546
	i = d
	goto a
l:
	nL = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = a4
	if dO == 0 {
		goto ai
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nM {
		goto ai
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nN
	if nN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ai:
	if z == 0 {
		goto aj
	}
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if H == 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nQ {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nR
	if nR != 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = c
	af = e
	N = aT
	O = aU
	aB = aV
	P = aW
	Q = aX
	ag = d
	goto c
g:
	nK = 0
	aT = nK
	aU = bg
	aV = bh
	aW = bi
	aX = nK
	goto l
bd:
	nJ = 0
	bg = nJ
	bh = 1557
	bi = nJ
	goto g
be:
	bg = nH
	bh = nI
	bi = 0
	goto g
bf:
	nG = 0
	aT = nG
	aU = cv
	aV = fx
	aW = nG
	aX = bd
	goto l
bg:
	nF = 0
	bg = nF
	bh = 1560
	bi = nF
	goto g
bh:
	nA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nA {
		goto bi
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nB
	if nB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bi:
	nC = 0
	vJ = Fn1035(m)
	a = m.M
	if vJ != 0 {
		bg = nC
		bh = aP
		bi = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nD = m.G1
	if aQ != 0 {
		goto dD
	}
	nE = 29060
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD + nE
	vK = m.G34
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_Format(m, vL, nD+55638, b+48)
	a = m.M
	bg = nC
	bh = aP
	bi = aQ
	goto g
ak:
	vD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vE = m.G11
	if vD != vE {
		goto dF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nt <= dM {
		goto bj
	}
	if dM <= nt>>1 {
		goto bj
	}
	nu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nu {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nu + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dM + 1
	vF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vF+dM<<2))) = w
	c = ax
	E = bf
	d = w
	goto f
m:
	ax = cJ
	bf = cH
	w = cI
	goto ak
bk:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cH = nq
	cI = nr
	cJ = ns
	goto m
e:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz == 0 {
		goto al
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lD {
		goto al
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lE
	if lE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto am
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto an
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == 0 {
		goto ao
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lJ {
		goto ao
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lK
	if lK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	if aO != 0 {
		goto dH
	}
	lL = 0
	au = lL
	q = lL
ap:
	lO = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[695])))
	fl = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[700])))
	uN = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, uM, fl, uN)
	a = m.M
	if cs == 0 {
		goto dI
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lP {
		av = cs
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lP + 1
	av = cs
bl:
	uR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[705])))
	uS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if lT == 0 {
		goto dJ
	}
	uT = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, av, lS)
	a = m.M
	u = uT
dK:
	if u != 0 {
		goto dL
	}
	cD = av
	cE = 0
	cF = 1557
x:
	mX = 0
	aT = cD
	aU = cE
	aV = cF
	aW = mX
	aX = mX
	goto l
aU:
	if ga != 0 {
		jd = ef
		goto bm
	}
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jb <= jc {
		jd = jc
		goto bm
	}
	f = c
	g = jb
	h = 1562
	i = d
	goto a
c6:
	pE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pF = m.G33
	if pE != pF {
		goto dM
	}
	pG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pG != 1 {
		goto dN
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eg = bK & 32
	gg = int32(uint32(bK)>>2) & 7
	if gg == 1 {
		goto dO
	}
	if gg != 2 {
		goto dP
	}
	if eg == 0 {
		goto dQ
	}
	if bK&64 != 0 {
		goto dR
	}
	gh = 28
dS:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(r+gh))))
	bL = pH
y:
	if bL == 92 {
		bM = ge
		goto r
	}
dN:
	bM = 0
	goto r
dM:
	gl = 0
	pP = m.Env.PyObject_RichCompare(m, r, gf, int32(2))
	a = m.M
	gm = Fn963(m, pP)
	a = m.M
	if gm < gl {
		f = c
		g = gl
		h = br
		i = d
		goto a
	}
	bM = gm
	goto r
dP:
	if eg == 0 {
		goto dT
	}
	if bK&64 != 0 {
		goto dU
	}
	gj = 28
dV:
	gk = r + gj
dW:
	pO = *(*int32)(unsafe.Add(a, uint32(gk)))
	bL = pO
	goto y
dQ:
	pL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bL = pM
	goto y
dO:
	if eg == 0 {
		goto dX
	}
	if bK&64 != 0 {
		goto dY
	}
	gi = 28
dZ:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(r+gi))))
	bL = pI
	goto y
dR:
	gh = 20
	goto dS
dX:
	pJ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bL = pK
	goto y
dY:
	gi = 20
	goto dZ
dT:
	pN = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gk = pN
	goto dW
dU:
	gj = 20
	goto dV
c8:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto bn
	}
	pS = m.G20
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_GivenExceptionMatches(m, gs, pT)
	a = m.M
	if pU != 0 {
		goto d0
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gt
	f = c
	g = gt
	h = br
	i = d
	goto a
bn:
	ei = Fn783(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	if ei == 0 {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	bP = ei
	goto da
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
db:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pY = m.G33
	if pX != pY {
		goto d1
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pZ != 1 {
		goto d2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ej = bQ & 32
	gD = int32(uint32(bQ)>>2) & 7
	if gD == 1 {
		goto d3
	}
	if gD != 2 {
		goto d4
	}
	if ej == 0 {
		goto d5
	}
	if bQ&64 != 0 {
		goto d6
	}
	gE = 28
d7:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+gE))))
	bR = p0
z:
	if bR == 46 {
		bS = gB
		goto s
	}
d2:
	bS = 0
	goto s
d1:
	gI = 0
	p8 = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gJ = Fn963(m, p8)
	a = m.M
	if gJ < gI {
		aZ = gA
		a0 = gI
		goto d
	}
	bS = gJ
	goto s
d4:
	if ej == 0 {
		goto d8
	}
	if bQ&64 != 0 {
		goto d9
	}
	gG = 28
ea:
	gH = s + gG
eb:
	p7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	bR = p7
	goto z
d5:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	bR = p5
	goto z
d3:
	if ej == 0 {
		goto ec
	}
	if bQ&64 != 0 {
		goto ed
	}
	gF = 28
ee:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+gF))))
	bR = p1
	goto z
d6:
	gE = 20
	goto d7
ec:
	p2 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	bR = p3
	goto z
ed:
	gF = 20
	goto ee
d8:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	gH = p6
	goto eb
d9:
	gG = 20
	goto ea
dc:
	F = 0
	t = Fn948(m, c, F, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	hk = 1543
	if t == F {
		f = c
		g = F
		h = hk
		i = d
		goto a
	}
	hl = 1
	qB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[697])))
	if t == hm {
		bY = hl
		goto A
	}
	qC = m.G5
	if t != qC {
		goto ef
	}
	bY = 0
A:
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bo:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if bY == hw {
		goto eg
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[695])))
	er = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[706])))
	qQ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, qP, er, qQ)
	a = m.M
	if cZ == hx {
		goto eh
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	goto a8
dd:
	qc = m.Env.PyObject_GetAttr(m, e, gN)
	a = m.M
	x = qc
	goto de
df:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto ej
	}
	qf = m.G20
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, gR, qg)
	a = m.M
	if qh == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	gS = Fn783(m, ek)
	a = m.M
	if gS == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	ai = gS
	goto aZ
dg:
	ql = m.Env.PyObject_GetAttr(m, ai, gT)
	a = m.M
	W = ql
	goto dh
di:
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	el = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gX + 1
ek:
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cW
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	g1 = 2
	bU = cW
	bt = el
	g2 = b + 136
	goto dj
dk:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	en = 0
	cY = m.Env.PyObject_VectorcallMethod(m, qv, b+136, int32(-2147483646), en)
	a = m.M
	if cY == en {
		aZ = a1
		a0 = en
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto t
a2:
	g9 = 0
	qt = m.Env.PyList_Append(m, x, X)
	a = m.M
	if qt < g9 {
		aZ = a1
		a0 = g9
		goto d
	}
	goto t
dm:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto bq
	}
	qy = m.G20
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_GivenExceptionMatches(m, hi, qz)
	a = m.M
	if qA != 0 {
		goto em
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hj
	f = c
	g = hj
	h = 1539
	i = d
	goto a
bq:
	ep = Fn783(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep != 0 {
		aA = ep
		goto do
	}
	f = c
	g = V
	h = 1539
	i = d
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
ef:
	qD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qE = m.G33
	if qD != qE {
		goto en
	}
	qF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qF != 1 {
		goto eo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eq = bW & 32
	hn = int32(uint32(bW)>>2) & 7
	if hn == 1 {
		goto ep
	}
	if hn != 2 {
		goto eq
	}
	if eq == 0 {
		goto er
	}
	if bW&64 != 0 {
		goto es
	}
	ho = 28
et:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(t+ho))))
	bX = qG
B:
	if bX == 92 {
		bY = hl
		goto A
	}
eo:
	bY = 0
	goto A
en:
	hs = 0
	qO = m.Env.PyObject_RichCompare(m, t, hm, int32(2))
	a = m.M
	ht = Fn963(m, qO)
	a = m.M
	if ht < hs {
		aZ = hk
		a0 = hs
		goto d
	}
	bY = ht
	goto A
eq:
	if eq == 0 {
		goto eu
	}
	if bW&64 != 0 {
		goto ev
	}
	hq = 28
ew:
	hr = t + hq
ex:
	qN = *(*int32)(unsafe.Add(a, uint32(hr)))
	bX = qN
	goto B
er:
	qK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bX = qL
	goto B
ep:
	if eq == 0 {
		goto ey
	}
	if bW&64 != 0 {
		goto ez
	}
	hp = 28
eA:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(t+hp))))
	bX = qH
	goto B
es:
	ho = 20
	goto et
ey:
	qI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bX = qJ
	goto B
ez:
	hp = 20
	goto eA
eu:
	qM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hr = qM
	goto ex
ev:
	hq = 20
	goto ew
eg:
	if ga != 0 {
		hF = ef
		goto br
	}
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hD <= hE {
		hF = hE
		goto br
	}
	cP = c
	cQ = 0
	cR = 1551
	cS = hD
	cT = d
	goto v
eh:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto bs
	}
	qR = m.G20
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_GivenExceptionMatches(m, hA, qS)
	a = m.M
	if qT != 0 {
		goto eB
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hB
	f = c
	g = hB
	h = 1544
	i = d
	goto a
bs:
	hC = Fn783(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hC
	if hC != 0 {
		goto a8
	}
	f = c
	g = F
	h = 1544
	i = d
	goto a
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
br:
	if hF == 0 {
		goto aq
	}
	aD = Fn948(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	c0 = 1551
	if aD == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	qU = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[298])))
	qV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hH == 0 {
		goto eC
	}
	qW = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	G = qW
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	if G == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[708])))
	qZ = m.G5
	if bZ != qZ {
		goto eE
	}
	q0 = m.G5
	if G != q0 {
		goto C
	}
	b0 = 0
D:
	hN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hN {
		goto bu
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hO
	if hO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bu:
	if b0 == 0 {
		goto aq
	}
	ra = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[370])))
	rb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if hQ == 0 {
		goto eF
	}
	rc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	y = rc
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	a2 = 1552
	if y == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	hR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[695])))
	eu = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[700])))
	rf = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, re, eu, rf)
	a = m.M
	if b1 == 0 {
		goto eH
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		ak = b1
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hS + 1
	ak = b1
bv:
	rj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[701])))
	rk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if hW == 0 {
		goto eI
	}
	rl = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ak, hV)
	a = m.M
	Y = rl
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	if Y != 0 {
		goto eK
	}
	hX = 0
	ae = c
	af = e
	N = hX
	O = F
	aB = a2
	P = hX
	Q = ak
	ag = d
	goto c
aq:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	ey = rx
eL:
	a3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if a3 == 0 {
		goto eM
	}
	ry = m.G5
	if a3 != ry {
		goto eN
	}
eM:
	ik = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ik != 0 {
		ey = ik
		goto eL
	}
	ez = 0
	a4 = ez
	z = ez
	H = ez
eO:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = in
	io = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[695])))
	eB = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[437])))
	rB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rA, eB, rB)
	a = m.M
	if b3 == in {
		goto eP
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ip {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ip + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	aF = b3
eR:
	rF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rG = m.G32
	if rF == rG {
		goto eS
	}
	b4 = aF
	iv = -2147483647
	bv = 0
	iw = ah
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	v = Fn772(m, b4, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if bv == 0 {
		goto ar
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto ar
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bw:
	c6 = 0
	if v == c6 {
		eH = c6
		goto as
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rH = m.G13
	if iB == rH {
		goto eU
	}
	rI = m.G11
	if iB != rI {
		goto eV
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		b5 = iC
		goto bx
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iE {
		iF = iD
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iE + 1
	rJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = rJ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	eF = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iG {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = iG + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	eJ = c7
by:
	iM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a5 = eJ
at:
	if d == 0 {
		goto au
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto au
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bA
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	if z == i4 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto av
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if a4 == 0 {
		goto aw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i7 {
		goto aw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i8
	if i8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aw:
	eM = 0
	if H == eM {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	eN = 0
	if ja == eN {
		nq = eN
		nr = a5
		ns = c8
		goto bk
	}
	ax = c8
	bf = eN
	w = a5
	goto ak
eC:
	qX = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	G = qX
	goto eD
eY:
	q9 = m.Env.PyUnicode_Equal(m, G, bZ)
	a = m.M
	b0 = base.B2i32(q9 == 0)
	goto D
C:
	aj = m.Env.PyObject_RichCompare(m, G, bZ, int32(3))
	a = m.M
	if aj == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	q4 = m.G26
	if aj == q4 {
		goto bB
	}
	q5 = m.G14
	if aj == q5 {
		goto bB
	}
	q6 = m.G5
	if aj != q6 {
		goto eZ
	}
bB:
	q7 = m.G26
	et = base.B2i32(aj == q7)
e0:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	hM = 0
	if et < hM {
		aZ = c0
		a0 = hM
		goto d
	}
	b0 = et
	goto D
eE:
	es = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q1 = m.G25
	if es == q1 {
		goto C
	}
	q2 = m.G27
	if es != q2 {
		goto e1
	}
	if G != bZ {
		goto C
	}
	b0 = 0
	goto D
e1:
	q3 = m.G33
	if es != q3 {
		goto C
	}
	if G != bZ {
		goto eY
	}
	b0 = 0
	goto D
eZ:
	q8 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	et = q8
	goto e0
eF:
	rd = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	y = rd
	goto eG
eH:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto e2
	}
	rg = m.G20
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_GivenExceptionMatches(m, hT, rh)
	a = m.M
	if ri == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	hU = Fn783(m, eu)
	a = m.M
	if hU == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	ak = hU
	goto bv
eI:
	rm = m.Env.PyObject_GetAttr(m, ak, hV)
	a = m.M
	Y = rm
	goto eJ
eK:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto bD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bD:
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G32
	if rn == ro {
		goto e3
	}
	bu = 0
	b2 = Y
	h4 = -2147483647
	h5 = ah
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rq
	Z = Fn772(m, b2, h5, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	if bu == 0 {
		goto ax
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h6 {
		goto ax
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h7
	if h7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto bE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ew
	if Z == ew {
		f = c
		g = ew
		h = a2
		i = d
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rs = m.G11
	if rr != rs {
		goto e5
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ia <= c2 {
		goto bF
	}
	if c2 <= ia>>1 {
		goto bF
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ib + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c2 + 1
	rt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+c2<<2))) = Z
E:
	ig = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ig {
		goto bG
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ih
	if ih != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aq
e3:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h0 + 1
e7:
	h1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = h1 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto bI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	bu = ev
	b2 = c1
	h4 = 2
	h5 = b + 136
	goto e4
e5:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ex = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rw, b+136, int32(-2147483646), ex)
	a = m.M
	if c3 == ex {
		f = c
		g = ex
		h = a2
		i = d
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto E
bF:
	ic = 0
	ru = m.Env.PyList_Append(m, y, Z)
	a = m.M
	if ru < ic {
		f = c
		g = ic
		h = a2
		i = d
		goto a
	}
	goto E
eN:
	il = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < il {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = il + 1
e9:
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	im = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < im {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = im + 1
fa:
	rz = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	a4 = a3
	z = eA
	H = rz
	goto eO
eP:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bJ
	}
	rC = m.G20
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, iq, rD)
	a = m.M
	if rE != 0 {
		goto fb
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	T = eC
	U = eC
	goto e
bJ:
	eD = Fn783(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = 0
	if eD == eE {
		T = eE
		U = eE
		goto e
	}
	aF = eD
	goto eR
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eS:
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ir {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ir + 1
fc:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < is {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = is + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	it = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < it {
		goto bK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iu
	if iu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bK:
	b4 = c5
	iv = 2
	bv = c4
	iw = b + 136
	goto eT
eV:
	iO = 0
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == iO {
		T = iO
		U = c6
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bL:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eK
	rR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(rR)+112))
	al = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if al == eK {
		iS = eK
		goto fe
	}
	iR = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iR
	if iR != 0 {
		goto ff
	}
	iS = 1
fe:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iT {
		goto bM
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	if iU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	iV = 0
	rS = Fn1035(m)
	a = m.M
	if rS != 0 {
		T = iV
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iS
	iW = m.G1
	if al != 0 {
		goto fg
	}
	iX = 29060
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iW + iX
	rT = m.G34
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, iW+55638, b+96)
	a = m.M
	T = iV
	U = al
	goto e
fi:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	iK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iK {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iK + 1
fj:
	eI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eI
	iL = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iL {
		eJ = b6
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL + 1
	eJ = b6
	goto by
as:
	T = 0
	U = eH
	goto e
bx:
	if b5 < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rK = m.G1
	rL = m.G34
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_Format(m, rM, rK+106600, b+64)
	a = m.M
	T = 0
	U = c6
	goto e
eU:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto fi
	}
	b5 = iH
	goto bx
fk:
	eG = 0
	if b5 < eG {
		eH = eG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	iI = m.G1
	if b5 == 1 {
		goto fl
	}
	iJ = 29060
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	rO = m.G34
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, iI+55638, b+80)
	a = m.M
	eH = eG
	goto as
fl:
	iJ = 107136
	goto fm
ff:
	rW = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	rX = Fn1038(m, rW, 2)
	a = m.M
	if 0 <= rX {
		goto fn
	}
	T = I
	U = al
	goto e
fg:
	iX = 107136
	goto fh
fn:
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		a5 = al
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		a5 = al
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	a5 = al
	goto at
bm:
	if jd != 0 {
		goto fo
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[700])))
	aG = Fn769(m, rZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	da = 1563
	if aG == c9 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	r0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[705])))
	r1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jf == 0 {
		goto fp
	}
	r2 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aG, je)
	a = m.M
	R = r2
fq:
	if R == 0 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bN:
	r4 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[710])))
	ji = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ji {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ji + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = db
	eO = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[711])))
	b7 = m.Env.PyObject_VectorcallMethod(m, r6, b+136, int32(-2147483646), eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn746(m, db)
	a = m.M
	if b7 != 0 {
		goto fs
	}
	j = R
	k = eO
	l = 1564
	goto b
fo:
	ca = 0
	aH = Fn948(m, e, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	df = 1565
	if aH == ca {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	sh = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[298])))
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if jx == 0 {
		goto ft
	}
	sj = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aH, jw)
	a = m.M
	A = sj
fu:
	if A == 0 {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto bO
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sl = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[708])))
	sm = m.G5
	if cb != sm {
		goto fv
	}
	sn = m.G5
	if A != sn {
		goto F
	}
	cc = 1
G:
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bP
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	if cc != 0 {
		goto bQ
	}
	bx = 0
	dg = 1566
	aI = Fn948(m, e, bx, bx)
	a = m.M
	if aI == bx {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[298])))
	sy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if jG == 0 {
		goto fw
	}
	sz = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, aI, jF)
	a = m.M
	J = sz
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == 0 {
		j = aI
		k = bx
		l = dg
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto bR
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	sB = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[410])))
	sC = m.G5
	if cd != sC {
		goto fy
	}
	sD = m.G5
	if J != sD {
		goto H
	}
	ce = 1
I:
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto bS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	if ce == eX {
		goto h
	}
	jO = m.Env.PyObject_Size(m, e)
	a = m.M
	if jO != -1 {
		goto fz
	}
	f = c
	g = eX
	h = 1567
	i = d
	goto a
fp:
	r3 = m.Env.PyObject_GetAttr(m, aG, je)
	a = m.M
	R = r3
	goto fq
fs:
	jj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	r7 = m.G33
	if jj == r7 {
		goto fA
	}
	r8 = m.G5
	if b7 != r8 {
		jk = m.G1
		r9 = *(*int32)(unsafe.Add(a, uint32(jj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = jk + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r9
		sa = m.G16
		sb = *(*int32)(unsafe.Add(a, uint32(sa)))
		sc = m.Env.PyErr_Format(m, sb, jk+28825, b)
		a = m.M
		j = R
		k = eO
		l = 1564
		goto b
	}
fA:
	sd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	se = m.G32
	if sd == se {
		goto fB
	}
	dc = 0
	a6 = R
	dd = -2147483647
	de = ah
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	sf = Fn772(m, a6, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn746(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jp {
		goto bT
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jq
	if jq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bT:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < js {
		goto bU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jt
	if jt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		f = c
		g = jr
		h = da
		i = d
		goto a
	}
	eS = 0
	Fn815(m, b9, eS, eS)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ju {
		goto bV
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jv
	if jv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f = c
	g = eS
	h = da
	i = d
	goto a
fB:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jl {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jl + 1
fC:
	jm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jm {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm + 1
fD:
	eP = 2
	eQ = b + 136
	jn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jn {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jo
	if jo != 0 {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dc = bw
	a6 = b8
	dd = eP
	de = eQ
	goto ay
ft:
	sk = m.Env.PyObject_GetAttr(m, aH, jw)
	a = m.M
	A = sk
	goto fu
i:
	j = bA
	k = 0
	l = bB
	goto b
fE:
	sw = m.Env.PyUnicode_Equal(m, A, cb)
	a = m.M
	cc = base.B2i32(sw != 0)
	goto G
F:
	am = m.Env.PyObject_RichCompare(m, A, cb, int32(2))
	a = m.M
	if am == 0 {
		bA = A
		bB = df
		goto i
	}
	sr = m.G26
	if am == sr {
		goto bW
	}
	ss = m.G14
	if am == ss {
		goto bW
	}
	st = m.G5
	if am != st {
		goto fF
	}
bW:
	su = m.G26
	eU = base.B2i32(am == su)
fG:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto bX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	jC = 0
	if eU < jC {
		j = A
		k = jC
		l = df
		goto b
	}
	cc = eU
	goto G
fv:
	eT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G25
	if eT == so {
		goto F
	}
	sp = m.G27
	if eT != sp {
		goto fH
	}
	if A != cb {
		goto F
	}
	cc = 1
	goto G
fH:
	sq = m.G33
	if eT != sq {
		goto F
	}
	if A != cb {
		goto fE
	}
	cc = 1
	goto G
fF:
	sv = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	eU = sv
	goto fG
bY:
	f = c
	g = 0
	h = lC
	i = d
	goto a
h:
	aK = Fn948(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	e5 = 0
	dp = 1571
	if aK == e5 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	tr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[298])))
	ts = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ts)+72))
	if kt == 0 {
		goto fI
	}
	tt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aK, ks)
	a = m.M
	C = tt
fJ:
	if C == 0 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bZ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	tv = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[708])))
	tw = m.G5
	if cj != tw {
		goto fK
	}
	tx = m.G5
	if C != tx {
		goto J
	}
	ck = 1
K:
	kz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kz {
		goto b0
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kA
	if kA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b0:
	if ck != 0 {
		goto b1
	}
	dq = 0
	dr = 1572
	aL = Fn948(m, e, -1, 1)
	a = m.M
	if aL == dq {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tH = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[298])))
	tI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if kC == 0 {
		goto fL
	}
	tJ = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aL, kB)
	a = m.M
	K = tJ
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	if K == 0 {
		j = aL
		k = dq
		l = dr
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b2:
	tL = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[410])))
	tM = m.G5
	if cl != tM {
		goto fN
	}
	tN = m.G5
	if K != tN {
		goto L
	}
	cm = 1
M:
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		goto b3
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	if cm == cn {
		goto j
	}
	kK = m.Env.PyObject_Size(m, e)
	a = m.M
	if kK != -1 {
		goto fO
	}
	f = c
	g = cn
	h = 1573
	i = d
	goto a
bQ:
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[370])))
	s4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if jZ == 0 {
		goto fP
	}
	s5 = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, e, jY)
	a = m.M
	o = s5
fQ:
	a7 = 1569
	if o == 0 {
		lC = a7
		goto bY
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j0
	j1 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[695])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[700])))
	s8 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, s7, e0, s8)
	a = m.M
	if ch == j0 {
		goto fR
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j2 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	a8 = ch
fT:
	tc = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[701])))
	td = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if j6 == 0 {
		goto fU
	}
	te = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, a8, j5)
	a = m.M
	ap = te
fV:
	if ap == 0 {
		bA = o
		bB = a7
		goto i
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j7 {
		goto b4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j8
	if j8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b4:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j9
	tg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	th = m.G32
	if tg == th {
		goto fW
	}
	dj = j9
	a9 = ap
	dk = -2147483647
	dl = ah
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tj
	tk = Fn772(m, a9, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tk
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto aA
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aA:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kh {
		goto b5
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ki
	if ki != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b5:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		j = o
		k = kg
		l = a7
		goto b
	}
	tl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tm = m.G11
	if tl != tm {
		goto fX
	}
	kj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kj <= dn {
		goto b6
	}
	if dn <= kj>>1 {
		goto b6
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dn + 1
	tn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+dn<<2))) = aq
N:
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
fw:
	sA = m.Env.PyObject_GetAttr(m, aI, jF)
	a = m.M
	J = sA
	goto fx
fZ:
	sM = m.Env.PyUnicode_Equal(m, J, cd)
	a = m.M
	ce = base.B2i32(sM != 0)
	goto I
H:
	an = m.Env.PyObject_RichCompare(m, J, cd, int32(2))
	a = m.M
	if an == 0 {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sH = m.G26
	if an == sH {
		goto b8
	}
	sI = m.G14
	if an == sI {
		goto b8
	}
	sJ = m.G5
	if an != sJ {
		goto f0
	}
b8:
	sK = m.G26
	eW = base.B2i32(an == sK)
f1:
	jJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jJ {
		goto b9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jK
	if jK != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b9:
	jL = 0
	if eW < jL {
		f = c
		g = jL
		h = dg
		i = d
		goto a
	}
	ce = eW
	goto I
fy:
	eV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sE = m.G25
	if eV == sE {
		goto H
	}
	sF = m.G27
	if eV != sF {
		goto f2
	}
	if J != cd {
		goto H
	}
	ce = 1
	goto I
f2:
	sG = m.G33
	if eV != sG {
		goto H
	}
	if J != cd {
		goto fZ
	}
	ce = 1
	goto I
f0:
	sL = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	eW = sL
	goto f1
fz:
	if jO < 2 {
		goto h
	}
	dh = 0
	aJ = Fn948(m, e, 1, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	di = 1568
	if aJ == dh {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	sN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[298])))
	sO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if jQ == 0 {
		goto f3
	}
	sP = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, aJ, jP)
	a = m.M
	B = sP
f4:
	if B == 0 {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto ca
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sR = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[708])))
	sS = m.G5
	if cf != sS {
		goto f5
	}
	sT = m.G5
	if B != sT {
		goto O
	}
	cg = 1
P:
	jW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jW {
		goto cb
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jX
	if jX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	if cg == 0 {
		goto h
	}
	goto bQ
f3:
	sQ = m.Env.PyObject_GetAttr(m, aJ, jP)
	a = m.M
	B = sQ
	goto f4
f6:
	s2 = m.Env.PyUnicode_Equal(m, B, cf)
	a = m.M
	cg = base.B2i32(s2 != 0)
	goto P
O:
	ao = m.Env.PyObject_RichCompare(m, B, cf, int32(2))
	a = m.M
	if ao == 0 {
		bA = B
		bB = di
		goto i
	}
	sX = m.G26
	if ao == sX {
		goto cc
	}
	sY = m.G14
	if ao == sY {
		goto cc
	}
	sZ = m.G5
	if ao != sZ {
		goto f7
	}
cc:
	s0 = m.G26
	eZ = base.B2i32(ao == s0)
f8:
	jT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jT {
		goto cd
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jU
	if jU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	jV = 0
	if eZ < jV {
		j = B
		k = jV
		l = di
		goto b
	}
	cg = eZ
	goto P
f5:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sU = m.G25
	if eY == sU {
		goto O
	}
	sV = m.G27
	if eY != sV {
		goto f9
	}
	if B != cf {
		goto O
	}
	cg = 1
	goto P
f9:
	sW = m.G33
	if eY != sW {
		goto O
	}
	if B != cf {
		goto f6
	}
	cg = 1
	goto P
f7:
	s1 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eZ = s1
	goto f8
fP:
	s6 = m.Env.PyObject_GetAttr(m, e, jY)
	a = m.M
	o = s6
	goto fQ
fR:
	j3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j3 == 0 {
		goto ce
	}
	s9 = m.G20
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_GivenExceptionMatches(m, j3, ta)
	a = m.M
	if tb != 0 {
		goto ga
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j4
	j = o
	k = j4
	l = a7
	goto b
ce:
	e1 = Fn783(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e1
	if e1 == 0 {
		bA = o
		bB = a7
		goto i
	}
	a8 = e1
	goto fT
ga:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
fU:
	tf = m.Env.PyObject_GetAttr(m, a8, j5)
	a = m.M
	ap = tf
	goto fV
fW:
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ka {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ka + 1
gb:
	kb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kb {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb + 1
gc:
	e2 = 2
	e3 = b + 136
	kc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kc {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kd
	if kd != 0 {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	dj = by
	a9 = ci
	dk = e2
	dl = e3
	goto az
fX:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	e4 = 0
	do = m.Env.PyObject_VectorcallMethod(m, tq, b+136, int32(-2147483646), e4)
	a = m.M
	if do == e4 {
		j = o
		k = e4
		l = a7
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto N
b6:
	kl = 0
	to = m.Env.PyList_Append(m, o, aq)
	a = m.M
	if to < kl {
		j = o
		k = kl
		l = a7
		goto b
	}
	goto N
fI:
	tu = m.Env.PyObject_GetAttr(m, aK, ks)
	a = m.M
	C = tu
	goto fJ
gd:
	tG = m.Env.PyUnicode_Equal(m, C, cj)
	a = m.M
	ck = base.B2i32(tG != 0)
	goto K
J:
	ar = m.Env.PyObject_RichCompare(m, C, cj, int32(2))
	a = m.M
	if ar == 0 {
		bA = C
		bB = dp
		goto i
	}
	tB = m.G26
	if ar == tB {
		goto cf
	}
	tC = m.G14
	if ar == tC {
		goto cf
	}
	tD = m.G5
	if ar != tD {
		goto ge
	}
cf:
	tE = m.G26
	e7 = base.B2i32(ar == tE)
gf:
	kw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kw {
		goto cg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kx
	if kx != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cg:
	ky = 0
	if e7 < ky {
		j = C
		k = ky
		l = dp
		goto b
	}
	ck = e7
	goto K
fK:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ty = m.G25
	if e6 == ty {
		goto J
	}
	tz = m.G27
	if e6 != tz {
		goto gg
	}
	if C != cj {
		goto J
	}
	ck = 1
	goto K
gg:
	tA = m.G33
	if e6 != tA {
		goto J
	}
	if C != cj {
		goto gd
	}
	ck = 1
	goto K
ge:
	tF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	e7 = tF
	goto gf
j:
	uA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[370])))
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if ln == 0 {
		goto gh
	}
	uC = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, e, lm)
	a = m.M
	S = uC
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	lo = 1577
	if S == 0 {
		lC = lo
		goto bY
	}
	uE = m.G26
	if S == uE {
		goto ch
	}
	uF = m.G14
	if S == uF {
		goto ch
	}
	uG = m.G5
	if S != uG {
		goto gj
	}
ch:
	uH = m.G26
	lr = base.B2i32(S == uH)
gk:
	ls = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ls {
		goto ci
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lt
	if lt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	if lr == fi {
		goto cj
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[713])))
	lw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[298])))
	uI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(uI)+76))
	if lx == 0 {
		goto gl
	}
	uJ = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, e, lw, lv)
	a = m.M
	ly = uJ
gm:
	lz = 0
	if lz <= ly {
		goto cj
	}
	f = c
	g = lz
	h = 1578
	i = d
	goto a
b1:
	ud = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[370])))
	ue = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if kV == 0 {
		goto gn
	}
	uf = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	p = uf
gp:
	dt = 0
	ba = 1575
	if p == dt {
		f = c
		g = dt
		h = ba
		i = d
		goto a
	}
	kW = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[695])))
	fc = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[700])))
	ui = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, uh, fc, ui)
	a = m.M
	if cq == 0 {
		goto gq
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kX + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cq
	bb = cq
gs:
	um = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[701])))
	un = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(un)+72))
	if k1 == 0 {
		goto gt
	}
	uo = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, bb, k0)
	a = m.M
	aa = uo
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	if aa == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ck:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k4
	uq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ur = m.G32
	if uq == ur {
		goto gv
	}
	aN = k4
	du = -2147483647
	bc = aa
	dv = ah
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ut
	ab = Fn772(m, bc, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	if aN == 0 {
		goto aC
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k9 {
		goto aC
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = la
	if la != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	lb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lb {
		goto cl
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lc
	if lc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cl:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	if ab == fg {
		j = p
		k = fg
		l = ba
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uv = m.G11
	if uu != uv {
		goto gw
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ld <= dw {
		goto cm
	}
	if dw <= ld>>1 {
		goto cm
	}
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = le + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dw + 1
	uw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dw<<2))) = ab
Q:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cn:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lk {
		goto j
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ll
	if ll != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
fL:
	tK = m.Env.PyObject_GetAttr(m, aL, kB)
	a = m.M
	K = tK
	goto fM
gy:
	tW = m.Env.PyUnicode_Equal(m, K, cl)
	a = m.M
	cm = base.B2i32(tW != 0)
	goto M
L:
	as = m.Env.PyObject_RichCompare(m, K, cl, int32(2))
	a = m.M
	if as == 0 {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tR = m.G26
	if as == tR {
		goto co
	}
	tS = m.G14
	if as == tS {
		goto co
	}
	tT = m.G5
	if as != tT {
		goto gz
	}
co:
	tU = m.G26
	e9 = base.B2i32(as == tU)
gA:
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto cp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cp:
	kH = 0
	if e9 < kH {
		f = c
		g = kH
		h = dr
		i = d
		goto a
	}
	cm = e9
	goto M
fN:
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	tO = m.G25
	if e8 == tO {
		goto L
	}
	tP = m.G27
	if e8 != tP {
		goto gB
	}
	if K != cl {
		goto L
	}
	cm = 1
	goto M
gB:
	tQ = m.G33
	if e8 != tQ {
		goto L
	}
	if K != cl {
		goto gy
	}
	cm = 1
	goto M
gz:
	tV = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e9 = tV
	goto gA
fO:
	if kK < 2 {
		goto j
	}
	aM = Fn948(m, e, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ds = 1574
	if aM == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	tX = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[298])))
	tY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kM == 0 {
		goto gC
	}
	tZ = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aM, kL)
	a = m.M
	D = tZ
gD:
	if D == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kN {
		goto cq
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kO
	if kO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t1 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[708])))
	t2 = m.G5
	if co != t2 {
		goto gE
	}
	t3 = m.G5
	if D != t3 {
		goto R
	}
	cp = 1
S:
	kS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kS {
		goto cr
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kT
	if kT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cr:
	if cp == 0 {
		goto j
	}
	goto b1
gC:
	t0 = m.Env.PyObject_GetAttr(m, aM, kL)
	a = m.M
	D = t0
	goto gD
gF:
	uc = m.Env.PyUnicode_Equal(m, D, co)
	a = m.M
	cp = base.B2i32(uc != 0)
	goto S
R:
	at = m.Env.PyObject_RichCompare(m, D, co, int32(2))
	a = m.M
	if at == 0 {
		bA = D
		bB = ds
		goto i
	}
	t7 = m.G26
	if at == t7 {
		goto cs
	}
	t8 = m.G14
	if at == t8 {
		goto cs
	}
	t9 = m.G5
	if at != t9 {
		goto gG
	}
cs:
	ua = m.G26
	fb = base.B2i32(at == ua)
gH:
	kP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kP {
		goto ct
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kQ
	if kQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ct:
	kR = 0
	if fb < kR {
		j = D
		k = kR
		l = ds
		goto b
	}
	cp = fb
	goto S
gE:
	fa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t4 = m.G25
	if fa == t4 {
		goto R
	}
	t5 = m.G27
	if fa != t5 {
		goto gI
	}
	if D != co {
		goto R
	}
	cp = 1
	goto S
gI:
	t6 = m.G33
	if fa != t6 {
		goto R
	}
	if D != co {
		goto gF
	}
	cp = 1
	goto S
gG:
	ub = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	fb = ub
	goto gH
gn:
	ug = m.Env.PyObject_GetAttr(m, e, kU)
	a = m.M
	p = ug
	goto gp
gq:
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto cu
	}
	uj = m.G20
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kY, uk)
	a = m.M
	if ul != 0 {
		goto gJ
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kZ
	j = p
	k = kZ
	l = ba
	goto b
cu:
	fd = Fn783(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	if fd == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	bb = fd
	goto gs
gJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
gt:
	up = m.Env.PyObject_GetAttr(m, bb, k0)
	a = m.M
	aa = up
	goto gu
gv:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k5 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k5 + 1
gK:
	k6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k6 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k6 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	fe = 2
	ff = b + 136
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k7 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k8
	if k8 != 0 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aN = cr
	du = fe
	bc = bz
	dv = ff
	goto aB
gw:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	fh = 0
	dx = m.Env.PyObject_VectorcallMethod(m, uz, b+136, int32(-2147483646), fh)
	a = m.M
	if dx == fh {
		j = p
		k = fh
		l = ba
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lg {
		goto Q
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lh
	if lh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto Q
cm:
	lf = 0
	ux = m.Env.PyList_Append(m, p, ab)
	a = m.M
	if ux < lf {
		j = p
		k = lf
		l = ba
		goto b
	}
	goto Q
gh:
	uD = m.Env.PyObject_GetAttr(m, e, lm)
	a = m.M
	S = uD
	goto gi
gj:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if lq < lp {
		f = c
		g = lp
		h = lo
		i = d
		goto a
	}
	lr = lq
	goto gk
cj:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	if dy != 0 {
		goto gM
	}
	cP = c
	cQ = 0
	cR = 1579
	cS = fi
	cT = d
	goto v
gl:
	uK = m.Env.PyObject_SetAttr(m, e, lw, lv)
	a = m.M
	ly = uK
	goto gm
gM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lA {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lA + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = e
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lB {
		fj = dy
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lB + 1
	uL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fj = uL
gO:
	*(*int32)(unsafe.Add(a, uint32(fj)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	d5 = c
	d6 = e
	d7 = fj
	d8 = d
	goto c3
dH:
	bC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lM + 1
gP:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	if bD == 0 {
		au = 0
		q = bC
		goto ap
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lN {
		au = bD
		q = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lN + 1
	au = bD
	q = bC
	goto ap
dI:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto gQ
	}
	uO = m.G20
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_GivenExceptionMatches(m, lQ, uP)
	a = m.M
	if uQ == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	lR = Fn783(m, fl)
	a = m.M
	if lR == 0 {
		goto bd
	}
	av = lR
	goto bl
dJ:
	uU = m.Env.PyObject_GetAttr(m, av, lS)
	a = m.M
	u = uU
	goto dK
n:
	if d == 0 {
		goto aD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		goto aD
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	if m7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cv:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dI == 0 {
		goto aE
	}
	na = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < na {
		goto aE
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nb
	if nb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aE:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nc
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dJ == nc {
		goto aF
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nd {
		goto aF
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ne
	if ne != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aF:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nf
	dK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dK == nf {
		goto aG
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ng {
		goto aG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nh
	if nh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aG:
	ni = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = a4
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nj
	if dL == nj {
		goto aH
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nk {
		goto aH
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nl
	if nl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aH:
	if z == 0 {
		goto aI
	}
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nm {
		goto aI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	if nn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if H == 0 {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = np
	if np != 0 {
		ax = aS
		bf = E
		w = aR
		goto ak
	}
	nq = E
	nr = aR
	ns = aS
	goto bk
cw:
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
	aR = m4
	aS = m5
	goto n
gR:
	mY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mY {
		goto cx
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mZ
	if mZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cx:
	vA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	aQ = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if aQ != 0 {
		goto gS
	}
	nz = 0
	goto bh
dL:
	lU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lU {
		goto cy
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lV
	if lV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cy:
	if q == u {
		dC = 1
		goto aJ
	}
	uV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+84))
	if -1 < uW {
		goto aK
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if uX&64 == 0 {
		goto aK
	}
	uY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(uY)+84))
	if -1 < lW {
		goto cz
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if uZ&64 == 0 {
		goto cz
	}
	lX = 1
	if q == u {
		ct = lX
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if fm == 0 {
		goto gT
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if 1 <= lY {
		goto gU
	}
	l3 = 0
gV:
	dC = l3
aJ:
	mb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mb {
		goto cA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mc
	if mc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cA:
	if aO == 0 {
		goto cB
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if u8 == au {
		goto cB
	}
	u9 = m.Env.PyException_SetTraceback(m, aO, au)
	a = m.M
cB:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = aO
	if dD == 0 {
		goto aL
	}
	md = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < md {
		goto aL
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = me
	if me != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aL:
	if q == 0 {
		goto aM
	}
	mf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mf {
		goto aM
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mg
	if mg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if au == 0 {
		goto aN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mh {
		goto aN
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mi
	if mi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	if dC != 0 {
		goto gW
	}
	bg = dE
	bh = 1555
	bi = 0
	goto g
aK:
	u7 = m.Env.PyErr_GivenExceptionMatches(m, q, u)
	a = m.M
	dC = u7
	goto aJ
cz:
	if lW&67108864 == 0 {
		goto aK
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fq {
		goto gX
	}
	fw = 0
cC:
	dC = fw
	goto aJ
o:
	l3 = ct
	goto gV
gT:
	fp = q
gY:
	if fp == 0 {
		goto gZ
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if l2 != u {
		fp = l2
		goto gY
	}
	ct = lX
	goto o
gU:
	fn = fm + 16
	fo = lY + -1
g0:
	lZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	l1 = base.B2i32(lZ == u)
	if lZ == u {
		ct = l1
		goto o
	}
	if fo != 0 {
		fn = fn + 4
		fo = fo + -1
		goto g0
	}
	ct = l1
	goto o
gZ:
	u0 = m.G23
	ct = base.B2i32(u == u0)
	goto o
gX:
	fr = u + 16
	l4 = fq
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if q == u1 {
		goto g2
	}
	l5 = l4 + -1
	if l5 != 0 {
		fr = fr + 4
		l4 = l5
		goto g1
	}
	fs = 0
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(u+16+fs<<2)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < u3 {
		goto p
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if u4&64 == 0 {
		goto p
	}
	dB = 1
	if q == bE {
		cu = dB
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ft == 0 {
		goto g4
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if l6 < 1 {
		goto p
	}
	fu = ft + 16
	l7 = l6
g5:
	u5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if u5 == bE {
		cu = dB
		goto q
	}
	l8 = l7 + -1
	if l8 == 0 {
		goto p
	}
	fu = fu + 4
	l7 = l8
	goto g5
g2:
	fw = 1
	goto cC
q:
	fw = cu
	goto cC
g6:
	cu = 0
	goto q
p:
	ma = fs + 1
	if ma != fq {
		fs = ma
		goto g3
	}
	goto g6
g4:
	fv = q
g7:
	if fv == 0 {
		goto g8
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if l9 != bE {
		fv = l9
		goto g7
	}
	cu = dB
	goto q
g8:
	u6 = m.G23
	if bE == u6 {
		cu = dB
		goto q
	}
	goto p
gW:
	mj = m.G1
	Fn780(m, mj+8687, 1555, mj+2244)
	a = m.M
	Fn941(m, aE, b+152, b+156, b+148)
	a = m.M
	cv = 0
	fx = 1558
	bd = Fn948(m, c, cv, cv)
	a = m.M
	if bd == cv {
		nH = cv
		nI = fx
		goto be
	}
	mk = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[695])))
	fy = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[715])))
	vb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, va, fy, vb)
	a = m.M
	if cw == 0 {
		goto g9
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ml {
		be = cw
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ml + 1
	be = cw
cD:
	mo = 0
	mp = m.Env.PySequence_Contains(m, be, bd)
	a = m.M
	if mo <= mp {
		goto ha
	}
	aT = be
	aU = mo
	aV = fx
	aW = 0
	aX = bd
	goto l
g9:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto hb
	}
	vc = m.G20
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, mm, vd)
	a = m.M
	if ve == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	mn = Fn783(m, fy)
	a = m.M
	if mn == 0 {
		goto bf
	}
	be = mn
	goto cD
ha:
	mq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mq {
		goto cE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mr
	if mr != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cE:
	ms = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ms {
		goto cF
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mt
	if mt != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cF:
	if mp == 0 {
		vf = m.Env.PyThreadState_Get(m)
		a = m.M
		vg = *(*int32)(unsafe.Add(a, uint32(b)+152))
		vh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		vi = *(*int32)(unsafe.Add(a, uint32(b)+148))
		Fn805(m, vf, vg, vh, vi)
		a = m.M
		cx = 0
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
		bg = cx
		bh = 1559
		bi = cx
		goto g
	}
	mu = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[695])))
	fz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[412])))
	vk = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, vj, fz, vk)
	a = m.M
	if cy == 0 {
		goto hc
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mv {
		aw = cy
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mv + 1
	aw = cy
cG:
	vo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	vp = m.G32
	if vo == vp {
		goto hd
	}
	mC = -2147483647
	cz = aw
	bF = 0
	mD = ah
he:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	n = Fn772(m, cz, mD, mC)
	a = m.M
	if bF == 0 {
		goto aO
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mE {
		goto aO
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mF
	if mF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	mG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mG {
		goto cH
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mH
	if mH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cH:
	dF = 0
	aP = 1560
	if n == dF {
		nH = dF
		nI = aP
		goto be
	}
	mI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vq = m.G13
	if mI == vq {
		goto hf
	}
	vr = m.G11
	if mI != vr {
		goto hg
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != 2 {
		cA = mJ
		goto cI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mL {
		mM = mK
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mM = vs
hh:
	fC = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if mN <= 1073741823 {
		mT = mN
		mU = dG
		fF = fC
		goto cJ
	}
	cB = dG
	cC = fC
cK:
	mV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mV {
		aR = cB
		aS = cC
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mW
	if mW == 0 {
		m3 = n
		m4 = cB
		m5 = cC
		goto cw
	}
	aR = cB
	aS = cC
	goto n
hc:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto hi
	}
	vl = m.G20
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, mw, vm)
	a = m.M
	if vn == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hi:
	mx = Fn783(m, fz)
	a = m.M
	if mx == 0 {
		goto bg
	}
	aw = mx
	goto cG
hd:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	my = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < my {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = my + 1
hj:
	mz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mz {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = mz + 1
hk:
	mA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mA {
		goto cL
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mB
	if mB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cL:
	mC = 2
	cz = fA
	bF = fB
	mD = b + 136
	goto he
hg:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L != 0 {
		goto gR
	}
	cD = n
	cE = dF
	cF = aP
	goto x
cJ:
	*(*int32)(unsafe.Add(a, uint32(fF))) = mT + 1
	cB = mU
	cC = fF
	goto cK
hl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mR {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mR + 1
hm:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741824 <= mS {
		cB = dH
		cC = fE
		goto cK
	}
	mT = mS
	mU = dH
	fF = fE
	goto cJ
cI:
	if cA < 3 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	vt = m.G1
	vu = m.G34
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+106600, b+16)
	a = m.M
	cD = n
	cE = dF
	cF = aP
	goto x
hf:
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mO == 2 {
		goto hl
	}
	cA = mO
	goto cI
hn:
	fD = 0
	if cA < fD {
		cD = n
		cE = fD
		cF = aP
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	mP = m.G1
	if cA == 1 {
		goto ho
	}
	mQ = 29060
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP + mQ
	vx = m.G34
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, mP+55638, b+32)
	a = m.M
	cD = n
	cE = fD
	cF = aP
	goto x
ho:
	mQ = 107136
	goto hp
gS:
	cG = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cG == 0 {
		nz = 1
		goto bh
	}
	m0 = 0
	vB = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	vC = Fn1038(m, vB, 2)
	a = m.M
	if !(m0 <= vC) {
		aT = m0
		aU = L
		aV = aP
		aW = aQ
		aX = cG
		goto l
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m1 {
		aR = aQ
		aS = cG
		goto n
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m2
	if m2 != 0 {
		aR = aQ
		aS = cG
		goto n
	}
	m3 = L
	m4 = aQ
	m5 = cG
	goto cw
dF:
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nw = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vI, b+136, int32(-2147483646), nw)
	a = m.M
	if dN != 0 {
		goto hq
	}
	f = ax
	g = nw
	h = 1561
	i = w
	goto a
bj:
	nv = 0
	vG = m.Env.PyList_Append(m, e, w)
	a = m.M
	if nv <= vG {
		c = ax
		E = bf
		d = w
		goto f
	}
	f = ax
	g = nv
	h = 1561
	i = w
	goto a
hq:
	nx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nx {
		c = ax
		E = bf
		d = w
		goto f
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ny
	if ny != 0 {
		c = ax
		E = bf
		d = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	c = ax
	E = bf
	d = w
	goto f
dD:
	nE = 107136
	goto dE
dx:
	dR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = nS + 1
hr:
	nT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nT {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = nT + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	nU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nU {
		goto cM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nV
	if nV != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cM:
	nW = 3
	bG = dR
	cL = dS
	nX = b + 136
	goto dy
dz:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fH = 0
	dU = m.Env.PyObject_VectorcallMethod(m, vX, b+136, int32(-2147483646), fH)
	a = m.M
	if dU == fH {
		aZ = dQ
		a0 = fH
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < n7 {
		goto w
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = n8
	if n8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto w
bb:
	n6 = 0
	vV = m.Env.PyList_Append(m, e, ac)
	a = m.M
	if vV < n6 {
		aZ = dQ
		a0 = n6
		goto d
	}
	goto w
dC:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[716])))
	dV = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, c, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if dV == 0 {
		f = c
		g = bk
		h = 1546
		i = d
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < og {
		goto cN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oh
	if oh != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cN:
	v5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[370])))
	v6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if oj == 0 {
		goto ht
	}
	v7 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	fI = v7
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		bn = bk
		goto k
	}
	ok = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[695])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[700])))
	wa = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, v9, fJ, wa)
	a = m.M
	if cM == 0 {
		goto hv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ol {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ol + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	bl = cM
hx:
	we = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[701])))
	wf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	op = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if op == 0 {
		goto hy
	}
	wg = m.T0[op].(func(*base.Module, int32, int32) int32)(m, bl, oo)
	a = m.M
	ay = wg
hz:
	if ay == 0 {
		bn = bk
		goto k
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oq {
		goto cO
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = or
	if or != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cO:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = os
	wi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	wj = m.G32
	if wi == wj {
		goto hA
	}
	aY = os
	bm = ay
	dW = -2147483647
	dX = ah
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[717])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wl
	wm = Fn772(m, bm, dX, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wm
	if aY == 0 {
		goto aQ
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	oz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oz {
		goto cP
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oA
	if oA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if az != 0 {
		goto hB
	}
	bn = 0
k:
	fO = 0
	ae = dV
	af = e
	N = fO
	O = bn
	aB = 1547
	P = fO
	Q = fO
	ag = d
	goto c
ht:
	v8 = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	fI = v8
	goto hu
hv:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cQ
	}
	wb = m.G20
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_GivenExceptionMatches(m, om, wc)
	a = m.M
	if wd != 0 {
		goto hC
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = on
	bn = on
	goto k
cQ:
	fK = Fn783(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fK
	if fK == 0 {
		bn = bk
		goto k
	}
	bl = fK
	goto hx
hC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hy:
	wh = m.Env.PyObject_GetAttr(m, bl, oo)
	a = m.M
	ay = wh
	goto hz
hA:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ot {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ot + 1
hD:
	ou = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ou {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ou + 1
hE:
	fL = 2
	fM = b + 136
	ov = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ov {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ow
	if ow != 0 {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aY = cO
	bm = cN
	dW = fL
	dX = fM
	goto aP
hB:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	wn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wo = m.G11
	if wn != wo {
		goto hF
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if oB <= dY {
		goto cR
	}
	if dY <= oB>>1 {
		goto cR
	}
	oC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oC {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = oC + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dY + 1
	wp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dY<<2))) = az
T:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cS
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oI {
		goto cT
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oJ
	if oJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cT:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oK
	c = dV
	E = oK
	goto f
hF:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	fN = 0
	dZ = m.Env.PyObject_VectorcallMethod(m, ws, b+136, int32(-2147483646), fN)
	a = m.M
	if dZ == fN {
		bn = fN
		goto k
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oE {
		goto T
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oF
	if oF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	goto T
cR:
	oD = 0
	wq = m.Env.PyList_Append(m, ad, az)
	a = m.M
	if wq < oD {
		bn = oD
		goto k
	}
	goto T
cU:
	goto dw
dp:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fP = 0
	d1 = m.Env.PyObject_VectorcallMethod(m, wy, b+136, int32(-2147483646), fP)
	a = m.M
	if d1 == fP {
		oZ = fP
		goto cU
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oO {
		goto u
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oP
	if oP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	goto u
a4:
	oN = 0
	ww = m.Env.PyList_Append(m, e, aA)
	a = m.M
	if oN <= ww {
		goto u
	}
	oZ = oN
	goto cU
ds:
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[716])))
	fQ = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, c, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	if fQ == 0 {
		f = c
		g = V
		h = 1541
		i = d
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oX {
		goto cV
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oY
	if oY != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = fQ
	E = 1
	goto f
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fR, c, b, fS, fT, cn, fU, fV, fW, co, ab, cp, fX, fY, cq, cr int32
	var aT, fZ, cs, ct, aU, by, aV, bz, bA, cu, cv, cw, bB, f0, f1, d int32
	var H, ac, cx, p, f2, f3, cy, f4, bC, cz, bD, cA, cB, bE, bF, cC int32
	var cD, f5, f6, f7, cE, cF, cG, f8, bG, f9, ad, cH, cI, ga, gb, gc int32
	var cJ, q, gd, ge, ae, af, cK, cL, bH, bI, cM, cN, I, D, aW, aX int32
	var gf, gg, cO, h, cP, cQ, cR, cS, cT, gh, gi, cU, cV, cW, cX, cY int32
	var aY, gj, cZ, gk, bJ, aZ, a0, a1, c0, ag, c1, a2, c2, c3, c4, gl int32
	var bK, gm, ah, c5, c6, gn, gp, gq, c7, r, gr, gs, bL, bM, c8, c9 int32
	var da, db, N, ai, dc, dd, gt, de, i, df, dg, dh, di, s, J, dj int32
	var gu, gv, dk, dl, dm, a3, bN, gw, dn, gx, bO, a4, a5, a6, do, e int32
	var a7, O, t, gy, gz, dp, gA, bP, dq, bQ, dr, ds, bR, bS, dt, du int32
	var gB, gC, gD, dv, dw, f, aj, dx, gE, gF, dy, dz, a8, dA, gG, dB int32
	var bT, dC, dD, ak, gH, gI, gJ, gK, bU, dE, dF, gL, gM, gN, a9, dG int32
	var bV, dH, bW, dI, dJ, al, am, dK, dL, j, dM, dN, gO, bX, E, an int32
	var dO, gP, gQ, dP, dQ, dR, dS, dT, ao, ap, ba, dU, dV, bb, dW, dX int32
	var gR, gS, gT, dY, gU, bY, gV, aq, dZ, d0, gW, gX, gY, d1, u, gZ int32
	var g0, bZ, b0, d2, d3, d4, d5, K, P, d6, d7, g1, g2, g3, g4, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bc, ej, ek, el, g5 int32
	var b1, g6, ar, em, g7, en, eo, g8, g9, ha, b2, hb, as, b3, ep, eq int32
	var at, b4, er, hc, es, b5, et, hd, eu, b6, ev, he, ew, bd, ex, ey int32
	var v, Q, au, F, R, hf, hg, ez, hh, b7, eA, b8, eB, eC, b9, ca int32
	var eD, eE, hi, hj, hk, S, eF, eG, eH, eI, eJ, g, w, eK, eL, eM int32
	var hl, hm, eN, eO, be, eP, hn, eQ, cb, eR, eS, av, ho, hp, hq, hr int32
	var cc, eT, eU, eV, hs, ht, hu, bf, eW, cd, eX, eY, ce, eZ, aw, ax int32
	var e0, e1, k, e2, e3, hv, cf, G, ay, e4, hw, hx, e5, e6, e7, e8 int32
	var e9, az, aA, bg, fa, fb, bh, fc, fd, aB, cg, fe, hy, ff, ch, fg int32
	var hz, fh, hA, fi, hB, hC, bi, fj, fk, fl, fm, fn, fo, fp, hD, fq int32
	var fr, hE, hF, hG, fs, ft, fu, bj, bk, bl, bm, fv, T, U, V, W int32
	var ci, fw, fx, fy, cj, hH, fz, fA, hI, hJ, hK, X, Y, Z, aa, fB int32
	var aC, aD, aE, fC, ck, cl, cm, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, bn, bo, bp, bq, br, bs, bt, fD, fE, x, y, z int32
	var A, B, C, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, l, n, o int32
	var hL, fP, fQ, aS, bu, bv, bw, bx int32
	_, _, _, _, _, _ = gK, gN, hr, hu, hG, hK
	fR = m.G0
	c = fR - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fS {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		bw = c
		bx = 0
	}
q:
	m.G0 = bw + 112
	return bx
h:
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = -1
	Fn4670(m, aS)
	a = m.M
	bw = bu
	bx = bv
	goto q
a:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hL != 0 {
		goto aH
	}
	aS = l
	bu = n
	bv = 0
	goto h
b:
	if A == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if B == 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		l = l0
		n = c
		o = z
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = l0
	n = c
	o = z
	goto a
L:
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	x = bn
	y = bo
	z = bp
	A = br
	B = bs
	C = bt
	goto b
i:
	if aO == 0 {
		x = aL
		y = aM
		z = aN
		A = aP
		B = aQ
		C = aR
		goto b
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	goto L
e:
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = 0
	aQ = aJ
	aR = aK
	goto i
v:
	cm = 0
	aF = cm
	aG = cm
	aH = ck
	aI = d
	aJ = cl
	aK = cm
	goto e
M:
	ck = 1223
	cl = 0
	goto v
f:
	fC = 0
	aL = fC
	aM = fC
	aN = J
	aO = d
	aP = aC
	aQ = aD
	aR = aE
	goto i
c:
	fB = 0
	aF = fB
	aG = fB
	aH = X
	aI = Y
	aJ = Z
	aK = aa
	goto e
N:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = 0
	hH = Fn4931(m)
	a = m.M
	if hH == cj {
		goto aI
	}
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
P:
	X = 1225
	Y = d
	Z = s
	aa = e
	goto c
Q:
	X = 1226
	Y = d
	Z = 0
	aa = e
	goto c
d:
	ci = 0
	bn = ci
	bo = T
	bp = U
	bq = V
	br = W
	bs = ci
	bt = ci
	goto L
j:
	fv = 0
	x = fv
	y = bj
	z = bk
	A = bl
	B = fv
	C = bm
	goto b
R:
	fu = 0
	bj = fu
	bk = fs
	bl = ft
	bm = fu
	goto j
S:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G13
	if eM == hl {
		goto aJ
	}
	hm = m.G11
	if eM != hm {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN != 2 {
		av = eN
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eP {
		eQ = eO
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eP + 1
	hn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eQ = hn
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eR <= 1073741823 {
		eY = eR
		ce = cb
		eZ = be
		goto U
	}
	aw = cb
	ax = be
V:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		az = aw
		aA = ax
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 == 0 {
		e7 = aw
		e8 = g
		e9 = ax
		goto W
	}
	az = aw
	aA = ax
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if bg == 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if bh == 0 {
		goto x
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto x
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	aB = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aB != 0 {
		goto aM
	}
	fs = 1231
	ft = w
	goto R
l:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aS = l0
		bu = c
		bv = eH
		goto h
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aS = l0
	bu = c
	bv = eJ
	goto h
aN:
	eD = m.T0[Q].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if eD != 0 {
		g = eD
		w = v
		eK = Q
		eL = au
		goto S
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		S = v
		goto l
	}
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn4694(m, eE, hj)
	a = m.M
	if hk != 0 {
		goto aO
	}
	fs = 1230
	ft = v
	goto R
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hg = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hf != hg {
		goto aP
	}
	if ez <= R {
		S = F
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh+R<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eA < 1073741824 {
		eC = eA
		b9 = b7
		goto Z
	}
	ca = b7
aa:
	g = ca
	w = F
	eK = 0
	eL = R + 1
	goto S
m:
	if Q != 0 {
		goto aN
	}
	F = v
	R = au
	goto Y
g:
	cx = c + 100
	p = ac
y:
	if H != 0 {
		goto aQ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto aR
	}
	if cy <= p {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f4+p<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz < 1073741824 {
		cB = cz
		bE = bC
		goto ab
	}
	bF = bC
ac:
	ag = p + 1
	c1 = bF
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if a2 == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[718])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[719])))
	gm = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bK, gm)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		r = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	r = ah
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gs = m.G32
	if gr == gs {
		goto aU
	}
	N = 0
	ai = r
	dc = -2147483647
	dd = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gt
	de = 0
	i = Fn4655(m, ai, dd, dc, de)
	a = m.M
	if N == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto ae
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	s = 0
	J = 1223
	if i == s {
		ck = J
		cl = s
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gu = m.G11
	if dj == gu {
		goto aW
	}
	gv = m.G13
	if dj != gv {
		goto aX
	}
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if dk <= 1073741823 {
		goto aY
	}
	e = i
	a7 = 0
	O = 0
B:
	t = a7
C:
	if O != 0 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gy != gz {
		goto a0
	}
	if dp <= t {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gA+t<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dq < 1073741824 {
		ds = dq
		bR = bP
		goto af
	}
	bS = bP
ag:
	f = bS
	aj = t + 1
a1:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G13
	if dx == gE {
		goto a2
	}
	gF = m.G11
	if dx != gF {
		goto a3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dy != 2 {
		ak = dy
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		dB = dz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = gG
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dC <= 1073741823 {
		bW = bT
		dI = a8
		dJ = dC
		goto ai
	}
	al = bT
	am = a8
aj:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		ao = al
		ap = am
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL == 0 {
		dR = al
		dS = am
		dT = f
		goto ak
	}
	ao = al
	ap = am
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if ba == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if bb == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = m.Env.PySet_Add(m, gR, gS)
	a = m.M
	if gT != -1 {
		goto a5
	}
	X = 1224
	Y = d
	Z = s
	aa = e
	goto c
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	if l2 == bB {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cw
	Q = f0
	au = f1
	goto m
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	if l2 != 0 {
		goto a7
	}
	X = 1227
	Y = aU
	Z = by
	aa = aV
	goto c
aE:
	fT = m.G5
	if l2 == fT {
		goto a8
	}
	cn = 1216
	if l2 == 0 {
		l = l0
		n = c
		o = cn
		goto a
	}
	fU = m.G1
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+38801)
	a = m.M
	l = l0
	n = c
	o = cn
	goto a
a8:
	co = m.Env.PySet_New(m, int32(0))
	a = m.M
	if co == 0 {
		l = l0
		n = c
		o = 1220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fX = m.G11
	if cp == fX {
		goto a9
	}
	fY = m.G13
	if cp != fY {
		goto ba
	}
a9:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		cr = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
	cr = 0
bb:
	d = ab
	H = cr
	ac = 0
	goto g
ba:
	aT = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if aT == 0 {
		l = l0
		n = c
		o = 1222
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	if cs != 0 {
		d = aT
		H = cs
		ac = -1
		goto g
	}
	ct = 0
	T = ct
	U = 1222
	V = aT
	W = ct
	goto d
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aU
	H = bz
	ac = bA
	goto g
a6:
	bj = bB
	bk = 1231
	bl = cw
	bm = 0
	goto j
bc:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto bd
	}
	X = 1227
	Y = d
	Z = 0
	aa = e
	goto c
n:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[718])))
	bG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[720])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bG, f9)
	a = m.M
	if ad == 0 {
		goto be
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		q = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
	q = ad
am:
	gd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = m.G32
	if gd == ge {
		goto bf
	}
	I = q
	D = 0
	aW = -2147483646
	aX = cx
F:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	gf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gg
	cO = 0
	h = Fn4655(m, I, aX, aW, cO)
	a = m.M
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto an
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	if h != 0 {
		goto bg
	}
	l = l0
	n = c
	o = 1230
	goto a
aQ:
	cC = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cC != 0 {
		ag = p
		c1 = cC
		goto aS
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto n
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn4694(m, cD, f6)
	a = m.M
	if f7 != 0 {
		goto bh
	}
	ck = 1222
	cl = 0
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB + 1
	bF = bE
	goto ac
aR:
	if cy <= p {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cA {
		bF = bD
		goto ac
	}
	cB = cA
	bE = bD
	goto ab
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
be:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ao
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bi
	}
	l = l0
	n = c
	o = 1230
	goto a
ao:
	cJ = Fn4666(m, bG)
	a = m.M
	if cJ != 0 {
		q = cJ
		goto am
	}
	l = l0
	n = c
	o = 1230
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bf:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL + 1
bk:
	bH = 3
	bI = c + 96
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = ae
	D = af
	aW = bH
	aX = bI
	goto F
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G11
	if cT == gh {
		goto bl
	}
	gi = m.G13
	if cT != gi {
		goto bm
	}
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bn
	}
	F = h
	R = 0
	goto Y
ap:
	if 1073741823 < bJ {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	c0 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = aZ
	Q = a0
	au = a1
	goto m
bm:
	cX = 1230
	cY = 0
	aY = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aY != 0 {
		goto bo
	}
	T = cY
	U = cX
	V = h
	W = 0
	goto d
bn:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	bJ = cV
	aZ = h
	a0 = cW
	a1 = cW
	goto ap
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cZ == 0 {
		T = cY
		U = cX
		V = h
		W = aY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = gk
	aZ = aY
	a0 = cZ
	a1 = -1
	goto ap
aT:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn4666(m, bK)
	a = m.M
	if c7 == 0 {
		goto M
	}
	r = c7
	goto ad
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	N = bM
	ai = bL
	dc = 2
	dd = c + 96
	goto aV
ar:
	if 1073741823 < bO {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	do = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = a4
	a7 = a5
	O = a6
	goto B
aX:
	a3 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if a3 != 0 {
		goto bs
	}
	bN = 0
	aL = bN
	aM = bN
	aN = J
	aO = d
	aP = i
	aQ = s
	aR = bN
	goto i
aY:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	dm = 0
	bO = dl
	a4 = i
	a5 = dm
	a6 = dm
	goto ar
bs:
	gw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	if dn == 0 {
		aC = i
		aD = s
		aE = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = gx
	a4 = a3
	a5 = -1
	a6 = dn
	goto ar
o:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		p = ag
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		p = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ag
	goto y
aZ:
	dt = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dt != 0 {
		f = dt
		aj = t
		goto a1
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto o
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = Fn4694(m, du, gC)
	a = m.M
	if gD == 0 {
		X = J
		Y = d
		Z = s
		aa = e
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ds + 1
	bS = bR
	goto ag
a0:
	if dp <= t {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		bS = bQ
		goto ag
	}
	ds = dr
	bR = bQ
	goto af
ak:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	ao = dR
	ap = dS
	goto p
a3:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		aC = f
		aD = s
		aE = e
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto as
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(gO)+112))
	E = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if E != 0 {
		goto bt
	}
	fw = 0
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	al = bW
	am = dI
	goto aj
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dG + 1
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dH {
		al = bV
		am = a9
		goto aj
	}
	bW = bV
	dI = a9
	dJ = dH
	goto ai
ah:
	if ak < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	gH = m.G1
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, gH+106600, c)
	a = m.M
	aC = f
	aD = s
	aE = e
	goto f
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dD == 2 {
		goto bu
	}
	ak = dD
	goto ah
bw:
	bU = 0
	if ak < bU {
		aC = f
		aD = bU
		aE = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dE = m.G1
	if ak == 1 {
		goto bx
	}
	dF = 29060
by:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + dF
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, dE+55638, c+16)
	a = m.M
	aC = f
	aD = bU
	aE = e
	goto f
bx:
	dF = 107136
	goto by
bt:
	an = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if an == 0 {
		fw = 1
		goto N
	}
	dO = 0
	gP = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gQ = Fn4934(m, gP, 2)
	a = m.M
	if !(dO <= gQ) {
		aL = an
		aM = E
		aN = J
		aO = d
		aP = dO
		aQ = j
		aR = e
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		ao = an
		ap = E
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		ao = an
		ap = E
		goto p
	}
	dR = an
	dS = E
	dT = j
	goto ak
a5:
	dY = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[718])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[721])))
	gV = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bY, gV)
	a = m.M
	if aq == 0 {
		goto bz
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		u = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	u = aq
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G32
	if gZ == g0 {
		goto bA
	}
	K = 0
	P = u
	d6 = -2147483646
	d7 = c + 96 | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g3
	g4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[722])))
	if L == 0 {
		eh = K
		ei = P
		goto bC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d8 + 1
bD:
	d9 = m.Env.PyObject_Vectorcall(m, P, d7, d6, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if d9 != 0 {
		goto bE
	}
	eg = 0
	eh = eg
	ei = eg
bC:
	aF = eh
	aG = ei
	aH = 1225
	aI = d
	aJ = 0
	aK = e
	goto e
bz:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bF
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, d0, gX)
	a = m.M
	if gY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d1 = Fn4666(m, bY)
	a = m.M
	if d1 == 0 {
		goto P
	}
	u = d1
	goto at
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2 + 1
bG:
	d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + 1
bH:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	K = b0
	P = bZ
	d6 = 3
	d7 = c + 96
	goto bB
bE:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if bc == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	el = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[718])))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[723])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b1, g6)
	a = m.M
	if ar == 0 {
		goto bI
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if em < 1073741824 {
		goto bJ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g7 == ar {
		t = aj
		goto C
	}
ax:
	goto bc
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1073741823 < b3 {
		goto az
	}
	eq = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bI:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eo, g9)
	a = m.M
	if ha == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	b2 = Fn4666(m, b1)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b2
	b3 = hb
	goto ay
bJ:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	as = ar
	b3 = en
	goto ay
az:
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < er {
		es = b4
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = er + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hc
bL:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = es
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < et {
		eu = b5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = et + 1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = hd
bM:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eu
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ev {
		ew = b6
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev + 1
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = he
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bw = c
	bx = at
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	ca = b9
	goto aa
aP:
	if ez <= R {
		S = F
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F+R<<2+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eB {
		ca = b8
		goto aa
	}
	eC = eB
	b9 = b8
	goto Z
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	S = v
	goto l
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	fo = 1230
	fp = 0
	hD = Fn4931(m)
	a = m.M
	if hD != 0 {
		bj = fp
		bk = fo
		bl = w
		bm = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fl
	fq = m.G1
	if G != 0 {
		goto bO
	}
	fr = 29060
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fq + fr
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, fq+55638, c+80)
	a = m.M
	bj = fp
	bk = fo
	bl = w
	bm = G
	goto j
W:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	az = e7
	aA = e9
	goto k
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	G = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G != 0 {
		goto bR
	}
	fl = 0
	goto aA
aD:
	T = 0
	U = 1230
	V = g
	W = w
	goto d
aK:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bQ
	}
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY + 1
	aw = ce
	ax = eZ
	goto V
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eW + 1
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eX {
		aw = cd
		ax = bf
		goto V
	}
	eY = eX
	ce = cd
	eZ = bf
	goto U
T:
	if av < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106600, c+48)
	a = m.M
	goto aD
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eS == 2 {
		goto bS
	}
	av = eS
	goto T
bU:
	cc = 0
	eT = 1230
	if av < cc {
		T = cc
		U = eT
		V = g
		W = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	eU = m.G1
	if av == 1 {
		goto bV
	}
	eV = 29060
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU + eV
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, eU+55638, c+64)
	a = m.M
	T = cc
	U = eT
	V = g
	W = w
	goto d
bV:
	eV = 107136
	goto bW
bR:
	ay = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ay == 0 {
		fl = 1
		goto aA
	}
	e4 = 0
	hw = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hx = Fn4934(m, hw, 2)
	a = m.M
	if !(e4 <= hx) {
		x = e4
		y = ay
		z = 1230
		A = w
		B = k
		C = G
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		az = ay
		aA = G
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		az = ay
		aA = G
		goto k
	}
	e7 = ay
	e8 = k
	e9 = G
	goto W
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		ff = cg
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ff = hy
bX:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ff
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fg {
		fh = ch
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fg + 1
	hz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fh = hz
bY:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = fh
	hA = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < fi {
		goto bZ
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = fi + 1
bZ:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto K
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bw = c
	bx = aB
	goto q
bO:
	fr = 107136
	goto bP
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fw
	fz = m.G1
	if E != 0 {
		goto b0
	}
	fA = 29060
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fz + fA
	hI = m.G34
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, fz+55638, c+32)
	a = m.M
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
b0:
	fA = 107136
	goto b1
aH:
	fP = 0
	Fn4949(m, fP)
	a = m.M
	fQ = m.G1
	Fn4659(m, fQ+21126, o, fQ+1823)
	a = m.M
	aS = l
	bu = n
	bv = fP
	goto h
}
func Fn6858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bU, u8, b, jq, u9, hC, va, dr, jr, js, vb, vc, vd, jt, bu, ve int32
	var vf, hD, hE, ju, jv, jw, jx, ds, db, jy, jz, jA, p, jB, jC, jD int32
	var jE, hF, vg, jF, vh, jG, vi, vj, bv, ah, vk, jH, vl, jI, vm, vn int32
	var o, jJ, jK, vo, vp, vq, vr, jL, jM, jN, jO, jP, jQ, vs, vt, jR int32
	var dc, jS, jT, jU, aK, hG, dt, aL, jV, jW, vu, vv, aO, jX, jY, jZ int32
	var j0, hH, vw, vx, vy, vz, j1, j2, L, j3, j4, j5, j6, vA, vB, fe int32
	var aP, j7, j8, j9, vC, hI, vD, du, ka, kb, vE, vF, vG, kc, bw, vH int32
	var kd, vI, ke, vJ, vK, dv, kf, kg, hJ, bJ, ai, vL, ff, vM, kh, vN int32
	var vO, vP, vQ, vR, ki, kj, kk, kl, km, kn, vS, hK, vT, dw, ko, kp int32
	var vU, vV, vW, kq, bx, vX, kr, vY, ks, vZ, v0, dx, kt, ku, hL, bK int32
	var ac, v1, fg, v2, kv, v3, kw, v4, v5, kx, v6, v7, v8, aj, v9, dy int32
	var wa, wb, wc, hM, wd, we, wf, wg, wh, wi, wj, wk, ky, kz, q, kA int32
	var kB, wl, kC, wm, kD, hN, wn, wo, ak, kE, kF, wp, by, kG, wq, wr int32
	var kH, kI, kJ, kK, hO, ws, fh, wt, kL, wu, aQ, wv, hP, fi, fj, fk int32
	var kM, fl, n, dz, fm, kN, ww, wx, kO, aR, e, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, hQ, hR, hS, hT, hU, i, l, r, f, d int32
	var g, h, kP, kQ, kR, kS, D, j, k, bV, wy, wz, kT, wA, hV, kU int32
	var hW, kV, hX, kW, hY, kX, kY, wB, wC, wD, kZ, k0, k1, wE, dA, wF int32
	var wG, wH, wI, k2, k3, k4, wJ, wK, wL, bz, k5, bA, k6, bB, k7, wM int32
	var wN, bL, wO, k8, wP, k9, wQ, wR, fy, la, lb, dd, fz, lc, ld, le int32
	var wS, wT, wU, bM, wV, lf, wW, lg, wX, wY, fA, wZ, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, w0, hZ, w1, bW, lq, lr, ls, w2, fB, w3, lt int32
	var w4, lu, c, bN, lv, lw, lx, w5, h0, w6, dB, ly, lz, w7, w8, w9 int32
	var lA, bX, lB, lC, lD, lE, xa, lF, xb, lG, xc, xd, v, de, lH, xe int32
	var xf, lI, lJ, fC, lK, xg, h1, fD, lL, xh, lM, h2, lN, lO, dC, xi int32
	var xj, xk, xl, h3, lP, lQ, lR, xm, xn, xo, fE, lS, fF, lT, h4, lU int32
	var lV, lW, h5, lX, dD, dE, dF, lY, lZ, ad, l2, l3, xp, l4, xq, fG int32
	var df, xr, dg, xs, dG, xt, xu, l5, l6, l7, l8, l9, ma, bY, al, z int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, xv, xw, w, ml, mm, mn int32
	var mo, mp, xx, xy, xz, xA, mq, mr, ms, xB, h6, xC, dH, mt, mu, xD int32
	var xE, xF, mv, bZ, mw, mx, my, mz, xG, xH, A, mA, mB, mC, xI, xJ int32
	var mD, mE, fH, mF, xK, mG, h7, mH, mI, dI, xL, xM, xN, xO, h8, mJ int32
	var mK, mL, xP, xQ, xR, fI, mM, h9, mN, mO, ia, mP, dJ, dK, mQ, mR int32
	var am, mS, mT, xS, ib, bO, dL, mU, xT, xU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, bP, bQ, m5, m6, m7, m8, m9, na, nb, xV, nc, xW int32
	var xX, nd, xY, ne, xZ, x0, x1, nf, x2, ng, x3, x4, bR, nh, x5, ic int32
	var x6, dM, ni, nj, x7, x8, x9, nk, b0, nl, nm, nn, no, np, fJ, nq int32
	var nr, ns, ya, id, yb, dN, nt, nu, yc, yd, ye, nv, bC, yf, yg, ie int32
	var ig, nw, nx, ny, nz, dO, dh, nA, nB, nC, y, nD, nE, nF, nG, ih int32
	var nH, nI, nJ, nK, yh, ii, yi, dP, nL, nM, yj, yk, yl, nN, b1, nO int32
	var ym, ij, yn, dQ, nP, nQ, yo, yp, yq, nR, di, yr, ys, aS, nS, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, yt, ik, yu, dR, n3, n4, yv int32
	var yw, yx, n5, b2, n6, yy, n7, n8, n9, yz, oa, yA, ob, yB, yC, aM int32
	var oc, yD, yE, B, od, il, oe, of, og, oh, yF, yG, oi, oj, fK, ok int32
	var yH, ol, im, om, on, dS, yI, yJ, yK, yL, in, oo, op, yM, yN, yO int32
	var fL, oq, io, or, os, ip, ot, dT, dU, ou, ov, an, ow, ox, oy, yP int32
	var iq, b3, dV, oz, yQ, yR, oA, oB, oC, oD, oE, b4, b5, oF, oG, oH int32
	var oI, oJ, yS, ir, yT, dW, oK, oL, yU, yV, yW, oM, aT, oN, yX, is int32
	var yY, dX, oO, oP, yZ, y0, y1, oQ, dj, y2, y3, it, iu, oR, oS, oT int32
	var oU, dY, oV, oW, dk, oX, fM, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var y4, o7, y5, o8, y6, y7, iv, o9, pa, pb, y8, y9, E, pc, pd, pe int32
	var pf, za, zb, pg, ph, fN, pi, zc, pj, iw, pk, pl, dZ, zd, ze, zf int32
	var zg, ix, pm, pn, po, zh, zi, zj, fO, pp, iy, pq, pr, iz, ps, d0 int32
	var d1, pt, pu, ao, pv, pw, zk, iA, bS, d2, px, zl, zm, py, pz, pA int32
	var pB, pC, b6, b7, zn, pD, zo, pE, zp, zq, C, zr, zs, zt, zu, pF int32
	var pG, pH, b8, pI, zv, pJ, zw, pK, zx, zy, bD, d3, iB, b9, pL, pM int32
	var pN, pO, iC, zz, pP, pQ, zA, zB, zC, iD, iE, pR, pS, pT, pU, pV int32
	var pW, iF, iG, pX, pY, pZ, zD, p0, p1, zE, zF, zG, p2, iH, fP, fQ int32
	var fR, iI, iJ, iK, iL, d4, p3, p4, zH, zI, bE, zJ, zK, d5, zL, zM int32
	var d6, d7, p5, p6, iM, iN, p7, p8, ca, fS, d8, fT, fU, p9, qa, qb int32
	var qc, qd, qe, zN, zO, zP, zQ, zR, zS, cb, iO, iP, zT, zU, zV, zW int32
	var cc, zX, zY, qf, qg, qh, qi, qj, qk, zZ, ql, qm, z0, z1, z2, fV int32
	var fW, fX, fY, iQ, qn, qo, qp, z3, qq, z4, qr, z5, z6, bT, qs, qt int32
	var qu, z7, z8, cd, qv, qw, qx, qy, qz, z9, iR, Aa, d9, qA, qB, Ab int32
	var Ac, Ad, qC, bF, Ae, Af, iS, iT, qD, qE, qF, qG, ea, dl, qH, qI int32
	var qJ, F, qK, qL, qM, qN, qO, Ag, Ah, qP, qQ, fZ, qR, Ai, qS, iU int32
	var qT, qU, eb, Aj, Ak, Al, Am, iV, qV, qW, qX, An, Ao, Ap, f0, qY int32
	var iW, qZ, q0, iX, q1, ec, ed, q2, q3, ap, q4, q5, Aq, iY, ce, ee int32
	var q6, Ar, As, q7, q8, q9, ra, rb, cf, dm, rc, rd, re, rf, rg, At int32
	var Au, Av, G, H, I, J, K, t, s, x, u, rh, Aw, iZ, Ax, ef int32
	var ri, rj, Ay, Az, AA, rk, bG, AB, rl, AC, rm, AD, AE, cg, rn, ro int32
	var rp, rq, rr, rs, dn, rt, ru, rv, rw, rx, ry, rz, AF, i0, AG, eg int32
	var rA, rB, AH, AI, AJ, rC, bH, AK, rD, AL, rE, AM, AN, ch, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, rO, AO, rP, AP, i1, AQ, eh, rQ, rR int32
	var AR, AS, AT, rS, aU, AU, f1, rT, rU, rV, do, AV, AW, i2, i3, rW int32
	var rX, rY, rZ, r0, ei, r1, dp, r2, aV, r3, r4, r5, r6, r7, r8, AX int32
	var AY, AZ, A0, r9, sa, sb, sc, sd, ci, se, sf, sg, sh, si, sj, sk int32
	var ej, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, i4, i5, i6, i7, i8, i9, ja, jb, jc int32
	var jd, je, sw, sx, sy, A1, sz, sA, A2, A3, A4, sB, sC, sD, sE, sF int32
	var sG, sH, sI, sJ, sK, sL, sM, jf, jg, jh, sN, sO, sP, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, ji, jj, jk, jl, sY, sZ, s0, s1, s2, s3, s4 int32
	var s5, jm, jn, jo, s6, s7, A5, A6, A7, A8, A9, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, s8, s9, ta, cj, Ba, aq int32
	var tb, tc, td, ae, te, tf, af, tg, th, ti, tj, tk, tl, tm, tn, to int32
	var tp, tq, tr, ts, tt, tu, tv, tw, ek, el, aN, tx, ty, tz, tA, tB int32
	var tC, tD, tE, tF, tG, tH, bI, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, dq, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, us, ut, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, jp, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, uu, uv, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, uw, ux, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, uy int32
	var uz, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, uA, uB, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, cX, hi, hj, uC, uD, uE, ag, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, uF, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, uG, uH, hA int32
	var cY, cZ, c0, hB, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, uI, uJ int32
	var uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ int32
	var u0, u1, u2, u3, u4, u5, u6, u7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wI, wL, xl, xo, xO, xR, yL, yO, zg, zj, zC, zG, z2, Am, Ap, A4
	_ = A9
	bU = 0
	u8 = m.G0
	b = u8 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bU
	jq = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[724])))
	hC = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[725])))
	va = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, u9, hC, va)
	a = m.M
	if dr == bU {
		goto c7
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jr {
		bu = dr
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jr + 1
	bu = dr
aA:
	ve = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	vf = m.G32
	if ve == vf {
		goto c8
	}
	ds = bu
	db = 0
	jy = b + 276
	jz = -2147483647
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = db
	jA = 0
	p = Fn6235(m, ds, jy, jz, jA)
	a = m.M
	if db == jA {
		goto x
	}
	jB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jB {
		goto x
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jC
	if jC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
x:
	jD = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jD {
		goto aB
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jE
	if jE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aB:
	hF = 0
	if p == hF {
		uE = hF
		goto aC
	}
	vg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[726])))
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if jG == 0 {
		goto da
	}
	vi = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, l0, jF)
	a = m.M
	bv = vi
db:
	if bv != 0 {
		goto dc
	}
	ah = 0
	be = b
	bf = ah
	bg = ah
	bh = ah
	bi = p
	bj = hF
	bk = 2009
	bl = ah
	bm = ah
	bn = ah
	bo = ah
	bp = ah
	bq = ah
	br = ah
	bs = ah
	bt = ah
c:
	uF = m.G1
	Fn6255(m, uF+57799, bk, uF+2714)
	a = m.M
	eY = be
	eZ = bf
	e0 = bg
	e1 = bh
	e2 = 0
	e3 = bi
	e4 = bj
	e5 = bl
	e6 = bm
	e7 = bn
	e8 = bo
	e9 = bp
	fa = bq
	fb = br
	fc = bs
	fd = bt
y:
	if e3 == 0 {
		hA = eY
		cY = eZ
		cZ = e0
		c0 = e1
		hB = e2
		c1 = e4
		c2 = e5
		c3 = e6
		c4 = e7
		c5 = e8
		c6 = e9
		c7 = fa
		c8 = fb
		c9 = fc
		da = fd
		goto z
	}
	hk = eY
	hl = eZ
	hm = e0
	hn = e1
	ho = e2
	hp = e3
	hq = e4
	hr = e5
	hs = e6
	ht = e7
	hu = e8
	hv = e9
	hw = fa
	hx = fb
	hy = fc
	hz = fd
dd:
	uG = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < uG {
		hA = hk
		cY = hl
		cZ = hm
		c0 = hn
		hB = ho
		c1 = hq
		c2 = hr
		c3 = hs
		c4 = ht
		c5 = hu
		c6 = hv
		c7 = hw
		c8 = hx
		c9 = hy
		da = hz
		goto z
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = uH
	if uH != 0 {
		hA = hk
		cY = hl
		cZ = hm
		c0 = hn
		hB = ho
		c1 = hq
		c2 = hr
		c3 = hs
		c4 = ht
		c5 = hu
		c6 = hv
		c7 = hw
		c8 = hx
		c9 = hy
		da = hz
		goto z
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	hA = hk
	cY = hl
	cZ = hm
	c0 = hn
	hB = ho
	c1 = hq
	c2 = hr
	c3 = hs
	c4 = ht
	c5 = hu
	c6 = hv
	c7 = hw
	c8 = hx
	c9 = hy
	da = hz
z:
	if da == 0 {
		goto A
	}
	uI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uI {
		goto A
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = uJ
	if uJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
A:
	if c9 == 0 {
		goto B
	}
	uK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uK {
		goto B
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uL
	if uL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
B:
	if c8 == 0 {
		goto C
	}
	uM = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uM {
		goto C
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = uN
	if uN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
C:
	if cY == 0 {
		goto D
	}
	uO = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < uO {
		goto D
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = uP
	if uP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
D:
	if c0 == 0 {
		goto E
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < uQ {
		goto E
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = uR
	if uR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
E:
	if cZ == 0 {
		goto F
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < uS {
		goto F
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = uT
	if uT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
F:
	if c7 == 0 {
		goto G
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uU {
		goto G
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uV
	if uV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
G:
	if c6 == 0 {
		goto H
	}
	uW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < uW {
		goto H
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = uX
	if uX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
H:
	if c5 == 0 {
		goto I
	}
	uY = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < uY {
		goto I
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = uZ
	if uZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
I:
	if c4 == 0 {
		goto J
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < u0 {
		goto J
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = u1
	if u1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
J:
	if c3 == 0 {
		goto K
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < u2 {
		goto K
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = u3
	if u3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
K:
	if c2 == 0 {
		goto L
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < u4 {
		goto L
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = u5
	if u5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
L:
	if c1 == 0 {
		goto M
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < u6 {
		goto M
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = u7
	if u7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
M:
	m.G0 = hA + 320
	return hB
aC:
	ag = 0
	be = b
	bf = ag
	bg = ag
	bh = ag
	bi = ag
	bj = uE
	bk = 2007
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	bp = ag
	bq = ag
	br = ag
	bs = ag
	bt = ag
	goto c
aD:
	uE = 0
	goto aC
c7:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto de
	}
	vb = m.G20
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = m.Env.PyErr_GivenExceptionMatches(m, js, vc)
	a = m.M
	if vd == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	jt = Fn6258(m, hC)
	a = m.M
	if jt == 0 {
		goto aD
	}
	bu = jt
	goto aA
c8:
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < ju {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = ju + 1
df:
	jv = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < jv {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = jv + 1
dg:
	jw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jw {
		goto aE
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jx
	if jx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aE:
	ds = hD
	db = hE
	jy = b + 272
	jz = 2
	goto c9
da:
	vj = m.Env.PyObject_GetAttr(m, l0, jF)
	a = m.M
	bv = vj
	goto db
dc:
	vk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[727])))
	vl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if jI == 0 {
		goto dh
	}
	vm = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, bv, jH)
	a = m.M
	o = vm
di:
	if o != 0 {
		goto dj
	}
	tx = bv
	ty = 2009
dk:
	tz = tx
	tA = ty
	tB = 0
dl:
	tC = 0
	tD = tz
	tE = tC
	tF = tA
	tG = tC
	tH = tB
dm:
	bI = 0
	tI = tD
	tJ = tE
	tK = bI
	tL = bI
	tM = bI
	tN = tF
	tO = bI
	tP = bI
	tQ = bI
	tR = bI
	tS = bI
	tT = bI
	tU = tG
	tV = tH
dn:
	tW = tI
	tX = tJ
	tY = 0
	tZ = tK
	t0 = tL
	t1 = tM
	t2 = tN
	t3 = tO
	t4 = tP
	t5 = tQ
	t6 = tR
	t7 = tS
	t8 = tT
	t9 = tU
	ua = tV
do:
	ub = tW
	uc = tX
	ud = tY
	ue = tZ
	uf = t0
	ug = t1
	uh = t2
	ui = t3
	uj = t4
	uk = t5
	ul = t6
	um = t7
	un = t8
	uo = t9
	up = ua
	uq = 0
dp:
	ur = 0
	dq = ub
	gd = uc
	ge = ud
	gf = ue
	gg = uf
	gh = ug
	gi = uh
	gj = ui
	gk = uj
	gl = uk
	gm = ul
	gn = um
	gp = un
	gq = uo
	gr = up
	gs = uq
	gt = ur
	gu = ur
N:
	us = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < us {
		goto aF
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ut
	if ut != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aF:
	gv = gd
	gw = ge
	gx = gf
	gy = gg
	gz = gh
	gA = gi
	gB = gl
	gC = gm
	gD = gn
	gE = gp
	gF = gq
	gG = gr
	gH = gs
	gI = gu
	gJ = gt
	gK = gj
	gL = gk
aG:
	jp = 0
	if gw == jp {
		ck = b
		cl = gv
		cm = gx
		cn = gy
		co = p
		cp = gz
		cq = gA
		cr = gB
		cs = gC
		ct = gD
		cu = gE
		cv = gF
		cw = gG
		cx = o
		cy = gH
		cz = jp
		cA = gI
		cB = gJ
		cC = gK
		cD = gL
		goto h
	}
	aW = gv
	aX = gw
	aY = gx
	aZ = gy
	a0 = gz
	a1 = gA
	a2 = gB
	a3 = gC
	a4 = gD
	a5 = gE
	a6 = gF
	a7 = gG
	a8 = gH
	a9 = jp
	ba = gI
	bb = gJ
	bc = gK
	bd = gL
d:
	uu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < uu {
		ck = b
		cl = aW
		cm = aY
		cn = aZ
		co = p
		cp = a0
		cq = a1
		cr = a2
		cs = a3
		ct = a4
		cu = a5
		cv = a6
		cw = a7
		cx = o
		cy = a8
		cz = a9
		cA = ba
		cB = bb
		cC = bc
		cD = bd
		goto h
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = uv
	if uv != 0 {
		ck = b
		cl = aW
		cm = aY
		cn = aZ
		co = p
		cp = a0
		cq = a1
		cr = a2
		cs = a3
		ct = a4
		cu = a5
		cv = a6
		cw = a7
		cx = o
		cy = a8
		cz = a9
		cA = ba
		cB = bb
		cC = bc
		cD = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ck = b
	cl = aW
	cm = aY
	cn = aZ
	co = p
	cp = a0
	cq = a1
	cr = a2
	cs = a3
	ct = a4
	cu = a5
	cv = a6
	cw = a7
	cx = o
	cy = a8
	cz = a9
	cA = ba
	cB = bb
	cC = bc
	cD = bd
h:
	if cy == 0 {
		ar = ck
		as = cl
		at = cm
		au = cn
		av = co
		aw = cp
		ax = cq
		ay = cr
		az = cs
		aA = ct
		aB = cu
		aC = cv
		aD = cw
		aE = cx
		aF = cz
		aG = cA
		aH = cB
		aI = cC
		aJ = cD
		goto b
	}
	em = ck
	en = cl
	eo = cm
	ep = cn
	eq = co
	er = cp
	es = cq
	et = cr
	eu = cs
	ev = ct
	ew = cu
	ex = cv
	ey = cw
	ez = cx
	eA = cy
	eB = cz
	eC = cA
	eD = cB
	eE = cC
	eF = cD
aH:
	uw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < uw {
		ar = em
		as = en
		at = eo
		au = ep
		av = eq
		aw = er
		ax = es
		ay = et
		az = eu
		aA = ev
		aB = ew
		aC = ex
		aD = ey
		aE = ez
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = eF
		goto b
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ux
	if ux != 0 {
		ar = em
		as = en
		at = eo
		au = ep
		av = eq
		aw = er
		ax = es
		ay = et
		az = eu
		aA = ev
		aB = ew
		aC = ex
		aD = ey
		aE = ez
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = eF
		goto b
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	ar = em
	as = en
	at = eo
	au = ep
	av = eq
	aw = er
	ax = es
	ay = et
	az = eu
	aA = ev
	aB = ew
	aC = ex
	aD = ey
	aE = ez
	aF = eB
	aG = eC
	aH = eD
	aI = eE
	aJ = eF
b:
	if aH == 0 {
		eG = ar
		eH = as
		eI = at
		eJ = au
		eK = av
		eL = aw
		eM = ax
		eN = ay
		eO = az
		eP = aA
		eQ = aB
		eR = aC
		eS = aD
		eT = aE
		eU = aF
		eV = aG
		eW = aI
		eX = aJ
		goto O
	}
	cE = ar
	cF = as
	cG = at
	cH = au
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = aA
	cO = aB
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	cT = aG
	cU = aH
	cV = aI
	cW = aJ
l:
	uy = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < uy {
		eG = cE
		eH = cF
		eI = cG
		eJ = cH
		eK = cI
		eL = cJ
		eM = cK
		eN = cL
		eO = cM
		eP = cN
		eQ = cO
		eR = cP
		eS = cQ
		eT = cR
		eU = cS
		eV = cT
		eW = cV
		eX = cW
		goto O
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = uz
	if uz != 0 {
		eG = cE
		eH = cF
		eI = cG
		eJ = cH
		eK = cI
		eL = cJ
		eM = cK
		eN = cL
		eO = cM
		eP = cN
		eQ = cO
		eR = cP
		eS = cQ
		eT = cR
		eU = cS
		eV = cT
		eW = cV
		eX = cW
		goto O
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	eG = cE
	eH = cF
	eI = cG
	eJ = cH
	eK = cI
	eL = cJ
	eM = cK
	eN = cL
	eO = cM
	eP = cN
	eQ = cO
	eR = cP
	eS = cQ
	eT = cR
	eU = cS
	eV = cT
	eW = cV
	eX = cW
O:
	if eV == 0 {
		g4 = eG
		g5 = eH
		g6 = eI
		g7 = eJ
		g8 = eK
		g9 = eL
		ha = eM
		hb = eN
		hc = eO
		hd = eP
		he = eQ
		hf = eR
		hg = eS
		hh = eT
		cX = eU
		hi = eW
		hj = eX
		goto P
	}
	gM = eG
	gN = eH
	gO = eI
	gP = eJ
	gQ = eK
	gR = eL
	gS = eM
	gT = eN
	gU = eO
	gV = eP
	gW = eQ
	gX = eR
	gY = eS
	gZ = eT
	g0 = eU
	g1 = eV
	g2 = eW
	g3 = eX
dq:
	uA = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < uA {
		g4 = gM
		g5 = gN
		g6 = gO
		g7 = gP
		g8 = gQ
		g9 = gR
		ha = gS
		hb = gT
		hc = gU
		hd = gV
		he = gW
		hf = gX
		hg = gY
		hh = gZ
		cX = g0
		hi = g2
		hj = g3
		goto P
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = uB
	if uB != 0 {
		g4 = gM
		g5 = gN
		g6 = gO
		g7 = gP
		g8 = gQ
		g9 = gR
		ha = gS
		hb = gT
		hc = gU
		hd = gV
		he = gW
		hf = gX
		hg = gY
		hh = gZ
		cX = g0
		hi = g2
		hj = g3
		goto P
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	g4 = gM
	g5 = gN
	g6 = gO
	g7 = gP
	g8 = gQ
	g9 = gR
	ha = gS
	hb = gT
	hc = gU
	hd = gV
	he = gW
	hf = gX
	hg = gY
	hh = gZ
	cX = g0
	hi = g2
	hj = g3
P:
	if cX == 0 {
		goto Q
	}
	uC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < uC {
		goto Q
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = uD
	if uD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
Q:
	be = g4
	bf = g5
	bg = g6
	bh = g7
	bi = g8
	bj = g9
	bk = ha
	bl = hi
	bm = hj
	bn = hb
	bo = hc
	bp = hd
	bq = he
	br = hf
	bs = hg
	bt = hh
	goto c
dh:
	vn = m.Env.PyObject_GetAttr(m, bv, jH)
	a = m.M
	o = vn
	goto di
dj:
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jJ {
		goto aI
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jK
	if jK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aI:
	vo = m.G26
	if o == vo {
		goto aJ
	}
	vp = m.G14
	if o == vp {
		goto aJ
	}
	vq = m.G5
	if o != vq {
		goto dr
	}
aJ:
	vr = m.G26
	jN = base.B2i32(o == vr)
ds:
	if jN == 0 {
		goto aK
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jO + 1
dt:
	jP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jP {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jP + 1
du:
	jQ = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vs
	vt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[729])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	jR = 0
	dc = m.Env.PyObject_VectorcallMethod(m, vt, b+272, int32(-2147483646), jR)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jS {
		goto aL
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jT
	if jT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aL:
	jU = 2010
	if dc != 0 {
		goto dv
	}
	aK = 0
	tI = p
	tJ = aK
	tK = aK
	tL = aK
	tM = aK
	tN = jU
	tO = aK
	tP = aK
	tQ = aK
	tR = aK
	tS = aK
	tT = aK
	tU = jR
	tV = aK
	goto dn
i:
	aN = 0
	be = b
	bf = aN
	bg = aN
	bh = aN
	bi = p
	bj = ek
	bk = el
	bl = aN
	bm = aN
	bn = aN
	bo = aN
	bp = aN
	bq = aN
	br = aN
	bs = aN
	bt = o
	goto c
aM:
	ek = tw
	el = 2010
	goto i
dr:
	jL = 0
	jM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if jM < jL {
		tw = jL
		goto aM
	}
	jN = jM
	goto ds
aN:
	ek = hH
	el = 2011
	goto i
aO:
	tv = 0
	em = b
	en = tg
	eo = th
	ep = ti
	eq = p
	er = tj
	es = tk
	et = tl
	eu = tm
	ev = tn
	ew = to
	ex = tp
	ey = tq
	ez = o
	eA = tr
	eB = tv
	eC = tv
	eD = ts
	eE = tt
	eF = tu
	goto aH
aP:
	af = 0
	tg = af
	th = af
	ti = af
	tj = af
	tk = te
	tl = af
	tm = af
	tn = af
	to = af
	tp = af
	tq = af
	tr = tf
	ts = af
	tt = af
	tu = af
	goto aO
aQ:
	ae = 0
	cE = b
	cF = ae
	cG = ae
	cH = ae
	cI = p
	cJ = ae
	cK = tb
	cL = ae
	cM = ae
	cN = ae
	cO = ae
	cP = ae
	cQ = ae
	cR = o
	cS = tc
	cT = ae
	cU = td
	cV = ae
	cW = ae
	goto l
e:
	Ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj)+28)) = Ba
	aq = 0
	hk = b
	hl = aq
	hm = aq
	hn = aq
	ho = cj
	hp = p
	hq = aq
	hr = aq
	hs = aq
	ht = aq
	hu = aq
	hv = aq
	hw = aq
	hx = aq
	hy = aq
	hz = o
	goto dd
dw:
	vO = m.G26
	if aP == vO {
		goto aR
	}
	vP = m.G14
	if aP == vP {
		goto aR
	}
	vQ = m.G5
	if aP != vQ {
		goto dx
	}
aR:
	vR = m.G26
	kk = base.B2i32(aP == vR)
dy:
	kl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kl {
		goto aS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = km
	if km != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aS:
	if kk != 0 {
		goto dz
	}
	kn = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[724])))
	hK = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[730])))
	vT = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, vS, hK, vT)
	a = m.M
	if dw == 0 {
		goto dA
	}
	ko = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ko {
		bx = dw
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ko + 1
	bx = dw
aT:
	vX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[731])))
	vY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if ks == 0 {
		goto dB
	}
	vZ = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, bx, kr)
	a = m.M
	dx = vZ
dC:
	if dx != 0 {
		goto dD
	}
	tx = bx
	ty = 2013
	goto dk
dE:
	j9 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[724])))
	hI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[730])))
	vD = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, vC, hI, vD)
	a = m.M
	if du == 0 {
		goto dF
	}
	ka = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ka {
		bw = du
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ka + 1
	bw = du
aU:
	vH = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[731])))
	vI = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(vI)+72))
	if ke == 0 {
		goto dG
	}
	vJ = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, bw, kd)
	a = m.M
	dv = vJ
dH:
	if dv != 0 {
		goto dI
	}
	te = 2011
	tf = bw
	goto aP
aK:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j6 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j6 + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	fe = 0
	aP = m.Env.PyObject_VectorcallMethod(m, vB, b+272, int32(-2147483646), fe)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto aV
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j8
	if j8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aV:
	if aP != 0 {
		goto dw
	}
	ek = fe
	el = 2012
	goto i
dv:
	hG = 0
	dt = Fn6682(m, dc, hG, hG)
	a = m.M
	if dt == 0 {
		aL = 0
		tW = p
		tX = aL
		tY = dc
		tZ = aL
		t0 = aL
		t1 = aL
		t2 = jU
		t3 = aL
		t4 = aL
		t5 = aL
		t6 = aL
		t7 = aL
		t8 = aL
		t9 = aL
		ua = hG
		goto do
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jV {
		goto aW
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jW
	if jW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dt
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[733])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	aO = m.Env.PyObject_VectorcallMethod(m, vv, b+272, int32(-2147483646), int32(0))
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		goto aX
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jY
	if jY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aX:
	jZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jZ {
		goto aY
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = j0
	if j0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aY:
	hH = 0
	if aO == hH {
		tw = hH
		goto aM
	}
	vw = m.G26
	if aO == vw {
		goto aZ
	}
	vx = m.G14
	if aO == vx {
		goto aZ
	}
	vy = m.G5
	if aO != vy {
		goto dK
	}
aZ:
	vz = m.G26
	j3 = base.B2i32(aO == vz)
dL:
	j4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < j4 {
		goto a0
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j5
	if j5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a0:
	if j3 == 0 {
		goto dE
	}
	goto aK
dK:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if j1 <= j2 {
		j3 = j2
		goto dL
	}
	L = 0
	ck = b
	cl = L
	cm = L
	cn = L
	co = p
	cp = L
	cq = 2010
	cr = L
	cs = L
	ct = L
	cu = L
	cv = L
	cw = L
	cx = o
	cy = aO
	cz = j1
	cA = L
	cB = L
	cC = L
	cD = L
	goto h
dF:
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto dM
	}
	vE = m.G20
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	vG = m.Env.PyErr_GivenExceptionMatches(m, kb, vF)
	a = m.M
	if vG == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	kc = Fn6258(m, hI)
	a = m.M
	if kc == 0 {
		goto aN
	}
	bw = kc
	goto aU
dG:
	vK = m.Env.PyObject_GetAttr(m, bw, kd)
	a = m.M
	dv = vK
	goto dH
dI:
	kf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kf {
		goto a1
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg
	if kg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	hJ = m.Env.PyDict_New(m)
	a = m.M
	if hJ == 0 {
		tb = 2011
		tc = 0
		td = dv
		goto aQ
	}
	bJ = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bJ == 0 {
		ai = 0
		tg = ai
		th = ai
		ti = ai
		tj = ai
		tk = 2011
		tl = ai
		tm = ai
		tn = ai
		to = ai
		tp = ai
		tq = ai
		tr = hJ
		ts = dv
		tt = ai
		tu = ai
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = hJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = dv
	vL = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(vL)))
	if !(ff < 1073741824) {
		vM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = vM
		cj = bJ
		goto e
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = kh
	*(*int32)(unsafe.Add(a, uint32(kh))) = ff + 1
	if ff == 1073741823 {
		cj = bJ
		goto e
	}
	vN = m.G5
	*(*int32)(unsafe.Add(a, uint32(vN))) = ff + 2
	cj = bJ
	goto e
dx:
	ki = 0
	kj = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if ki <= kj {
		kk = kj
		goto dy
	}
	tz = aP
	tA = 2012
	tB = ki
	goto dl
a2:
	ek = fe
	el = 2013
	goto i
dz:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v4 = m.G9
	v5 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[734])))
	if kw == v4 {
		goto dN
	}
	v6 = m.G10
	if kw != v6 {
		goto dO
	}
dN:
	v7 = Fn6799(m, l1, kx)
	a = m.M
	aj = v7
dP:
	if aj != 0 {
		goto dQ
	}
	ek = fe
	el = 2014
	goto i
dA:
	kp = m.Env.PyErr_Occurred(m)
	a = m.M
	if kp == 0 {
		goto dR
	}
	vU = m.G20
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_GivenExceptionMatches(m, kp, vV)
	a = m.M
	if vW == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	kq = Fn6258(m, hK)
	a = m.M
	if kq == 0 {
		goto a2
	}
	bx = kq
	goto aT
dB:
	v0 = m.Env.PyObject_GetAttr(m, bx, kr)
	a = m.M
	dx = v0
	goto dC
dD:
	kt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kt {
		goto a3
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ku
	if ku != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a3:
	hL = m.Env.PyDict_New(m)
	a = m.M
	if hL == 0 {
		te = 2013
		tf = dx
		goto aP
	}
	bK = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bK == 0 {
		ac = 0
		ub = hL
		uc = ac
		ud = ac
		ue = ac
		uf = ac
		ug = ac
		uh = 2013
		ui = ac
		uj = ac
		uk = ac
		ul = ac
		um = ac
		un = ac
		uo = ac
		up = ac
		uq = dx
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = hL
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = dx
	v1 = m.G5
	fg = *(*int32)(unsafe.Add(a, uint32(v1)))
	if !(fg < 1073741824) {
		v2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK)+24)) = v2
		cj = bK
		goto e
	}
	kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = kv
	*(*int32)(unsafe.Add(a, uint32(kv))) = fg + 1
	if fg == 1073741823 {
		cj = bK
		goto e
	}
	v3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(v3))) = fg + 2
	cj = bK
	goto e
dO:
	v8 = m.Env.PyObject_GetItem(m, l1, kx)
	a = m.M
	aj = v8
	goto dP
dQ:
	v9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[735])))
	wa = m.G5
	if dy != wa {
		goto dS
	}
	wb = m.G5
	wc = m.G26
	if aj != wb {
		goto m
	}
	q = wc
n:
	kA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kA {
		goto a4
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kB
	if kB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	wl = m.G5
	kC = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < kC {
		goto dT
	}
	wm = m.G5
	*(*int32)(unsafe.Add(a, uint32(wm))) = kC + 1
dT:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kD {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kD + 1
dU:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hN
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[736])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	ak = m.Env.PyObject_VectorcallMethod(m, wo, b+272, int32(-2147483647), hN)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto a5
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF
	if kF != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a5:
	wp = m.G5
	if ak != 0 {
		goto dV
	}
	by = 0
	be = b
	bf = by
	bg = by
	bh = by
	bi = p
	bj = hN
	bk = 2016
	bl = by
	bm = by
	bn = by
	bo = by
	bp = by
	bq = by
	br = wp
	bs = q
	bt = o
	goto c
m:
	kz = m.Env.PyObject_RichCompare(m, aj, dy, int32(2))
	a = m.M
	if kz != 0 {
		q = kz
		goto n
	}
	tb = 2014
	tc = 0
	td = aj
	goto aQ
dS:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	wd = m.G25
	if hM == wd {
		goto m
	}
	we = m.G27
	if hM != we {
		goto dW
	}
	wf = m.G26
	if aj == dy {
		q = wf
		goto n
	}
	goto m
dW:
	wg = m.G33
	if hM != wg {
		goto m
	}
	wh = m.G26
	if aj == dy {
		q = wh
		goto n
	}
	wi = m.G14
	wj = m.G26
	wk = m.Env.PyUnicode_Equal(m, aj, dy)
	a = m.M
	if wk != 0 {
		goto dX
	}
	ky = wi
dY:
	q = ky
	goto n
dX:
	ky = wj
	goto dY
dV:
	kG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	wq = m.G11
	if kG == wq {
		goto dZ
	}
	wr = m.G13
	if kG != wr {
		goto d0
	}
dZ:
	kH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kH <= 1073741823 {
		goto d1
	}
	fl = 0
	n = ak
	dz = 0
R:
	fm = b + 272 | 4
	kN = m.G5
	ww = m.G14
	wx = m.G26
	kO = base.B2i32(q == wx)
	aR = 0
	e = kN
	fn = aR
	fo = aR
	fp = aR
	fq = fl
	fr = aR
	fs = aR
	ft = aR
	fu = aR
	fv = aR
	fw = aR
	fx = aR
S:
	hQ = fn
	hR = fo
	hS = fp
	hT = fq
	hU = fr
	i = fs
	l = ft
	r = fu
	f = fv
	d = fw
	g = fx
a6:
	h = hU
	kP = hQ
	kQ = hT
	kR = hR
	kS = hS
d2:
	D = kP
	j = kR
	k = kS
	bV = kQ
d3:
	if dz != 0 {
		goto d4
	}
	wy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wz = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if wy != wz {
		goto d5
	}
	if kT <= bV {
		goto o
	}
	wA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(wA+bV<<2)))
	kU = *(*int32)(unsafe.Add(a, uint32(hV)))
	if kU < 1073741824 {
		hX = hV
		kW = kU
		goto a7
	}
	hY = hV
a8:
	c = hY
	bN = bV + 1
d6:
	if D == 0 {
		goto T
	}
	lv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lv {
		goto T
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lw
	if lw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	lx = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[724])))
	h0 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[737])))
	w6 = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, w5, h0, w6)
	a = m.M
	if dB == 0 {
		goto d7
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ly {
		bX = dB
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ly + 1
	bX = dB
a9:
	lB = 0
	lC = m.Env.PyObject_IsInstance(m, c, bX)
	a = m.M
	if lC != -1 {
		goto d8
	}
	N = bX
	O = c
	P = lB
	Q = j
	R = k
	S = h
	T = 2017
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
a:
	s8 = 0
	dq = N
	gd = O
	ge = P
	gf = Q
	gg = R
	gh = S
	gi = T
	gj = U
	gk = V
	gl = W
	gm = X
	gn = Y
	gp = Z
	gq = aa
	gr = q
	gs = s8
	gt = ab
	gu = s8
	goto N
ba:
	cE = b
	cF = c
	cG = j
	cH = k
	cI = p
	cJ = h
	cK = s9
	cL = f
	cM = d
	cN = r
	cO = g
	cP = e
	cQ = q
	cR = o
	cS = ta
	cT = 0
	cU = n
	cV = i
	cW = l
	goto l
bb:
	s9 = 2017
	ta = 0
	goto ba
bc:
	if 1073741823 < hP {
		fl = fi
		n = fj
		dz = fk
		goto R
	}
	kM = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kM
	if kM != 0 {
		fl = fi
		n = fj
		dz = fk
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	fl = fi
	n = fj
	dz = fk
	goto R
d0:
	kK = 2016
	hO = 0
	ws = m.G5
	fh = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if fh == hO {
		tD = ak
		tE = hO
		tF = kK
		tG = ws
		tH = q
		goto dm
	}
	wt = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(wt)+112))
	wu = m.G5
	if kL != 0 {
		goto d9
	}
	aQ = 0
	N = ak
	O = hO
	P = aQ
	Q = aQ
	R = aQ
	S = aQ
	T = kK
	U = aQ
	V = aQ
	W = aQ
	X = aQ
	Y = aQ
	Z = aQ
	aa = wu
	ab = fh
	goto a
d1:
	kI = kH + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kI
	kJ = 0
	hP = kI
	fi = kJ
	fj = ak
	fk = kJ
	goto bc
d9:
	wv = *(*int32)(unsafe.Add(a, uint32(ak)))
	hP = wv
	fi = -1
	fj = fh
	fk = kL
	goto bc
U:
	s6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s6 {
		goto bd
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s7
	if s7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	A5 = Fn6738(m)
	a = m.M
	if A5 != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jn
	A6 = m.G1
	A7 = m.G34
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, A6+55638, b+224)
	a = m.M
ea:
	gv = c
	gw = jo
	gx = j
	gy = k
	gz = h
	gA = 2018
	gB = f
	gC = d
	gD = r
	gE = g
	gF = e
	gG = q
	gH = df
	gI = 0
	gJ = n
	gK = i
	gL = l
	goto aG
be:
	cE = b
	cF = c
	cG = al
	cH = z
	cI = p
	cJ = sY
	cK = sZ
	cL = s0
	cM = s1
	cN = s2
	cO = s3
	cP = e
	cQ = q
	cR = o
	cS = s4
	cT = s5
	cU = n
	cV = i
	cW = l
	goto l
V:
	sY = ji
	sZ = jj
	s0 = f
	s1 = d
	s2 = r
	s3 = g
	s4 = jk
	s5 = jl
	goto be
bf:
	sY = w
	sZ = sS
	s0 = sT
	s1 = sU
	s2 = sV
	s3 = bT
	s4 = sW
	s5 = sX
	goto be
bg:
	sS = sN
	sT = sO
	sU = sP
	sV = cd
	sW = sQ
	sX = sR
	goto bf
W:
	sN = 2023
	sO = f
	sP = d
	sQ = jh
	sR = 0
	goto bg
X:
	N = F
	O = c
	P = jf
	Q = al
	R = z
	S = w
	T = jg
	U = i
	V = l
	W = f
	X = d
	Y = cd
	Z = bT
	aa = e
	ab = n
	goto a
bh:
	gv = c
	gw = sB
	gx = sC
	gy = sD
	gz = sE
	gA = sF
	gB = sG
	gC = sH
	gD = sI
	gE = sJ
	gF = e
	gG = q
	gH = sK
	gI = 0
	gJ = n
	gK = sL
	gL = sM
	goto aG
bi:
	sx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sx {
		goto bj
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sy
	if sy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	A1 = Fn6738(m)
	a = m.M
	if A1 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sw
	sz = m.G1
	if ce != 0 {
		goto ec
	}
	sA = 29060
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sz + sA
	A2 = m.G34
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_Format(m, A3, sz+55638, b+176)
	a = m.M
eb:
	sB = ce
	sC = al
	sD = z
	sE = w
	sF = 2023
	sG = f
	sH = d
	sI = cd
	sJ = bT
	sK = 0
	sL = i
	sM = l
	goto bh
Y:
	ar = b
	as = c
	at = i4
	au = i5
	av = p
	aw = i6
	ax = i7
	ay = i8
	az = i9
	aA = ja
	aB = jb
	aC = e
	aD = q
	aE = o
	aF = 0
	aG = jc
	aH = n
	aI = jd
	aJ = je
	goto b
p:
	i4 = f2
	i5 = f3
	i6 = f4
	i7 = f5
	i8 = f8
	i9 = f9
	ja = ga
	jb = gb
	jc = gc
	jd = f6
	je = f7
	goto Y
bk:
	f2 = sl
	f3 = sm
	f4 = sn
	f5 = so
	f6 = sp
	f7 = sq
	f8 = su
	f9 = sv
	ga = sr
	gb = ss
	gc = st
	goto p
j:
	sl = G
	sm = H
	sn = I
	so = ej
	sp = J
	sq = K
	sr = t
	ss = u
	st = 0
	su = s
	sv = x
	goto bk
bl:
	ej = 2047
	goto j
bm:
	em = b
	en = c
	eo = G
	ep = H
	eq = p
	er = I
	es = sj
	et = s
	eu = x
	ev = t
	ew = u
	ex = e
	ey = q
	ez = o
	eA = sk
	eB = 0
	eC = rp
	eD = n
	eE = J
	eF = K
	goto aH
Z:
	eY = b
	eZ = c
	e0 = G
	e1 = H
	e2 = dn
	e3 = p
	e4 = I
	e5 = J
	e6 = K
	e7 = s
	e8 = x
	e9 = t
	fa = u
	fb = e
	fc = q
	fd = o
	goto y
bn:
	ej = 2049
	goto j
ee:
	ej = 2050
	goto j
aa:
	goto ee
ef:
	ci = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ci != 0 {
		goto eg
	}
	ej = 2052
	goto j
f:
	rh = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[724])))
	iZ = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[730])))
	Ax = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	ef = m.Env.X_PyDict_GetItem_KnownHash(m, Aw, iZ, Ax)
	a = m.M
	if ef == 0 {
		goto eh
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ri {
		bG = ef
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ri + 1
	bG = ef
bo:
	AB = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[738])))
	AC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if rm == 0 {
		goto ei
	}
	AD = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, bG, rl)
	a = m.M
	cg = AD
ej:
	if cg != 0 {
		goto ek
	}
	rJ = bG
	rK = 2047
	rL = 0
el:
	rM = 0
	aW = c
	aX = rJ
	aY = G
	aZ = H
	a0 = I
	a1 = rK
	a2 = s
	a3 = x
	a4 = t
	a5 = u
	a6 = e
	a7 = q
	a8 = rM
	a9 = rL
	ba = rM
	bb = n
	bc = J
	bd = K
	goto d
em:
	z3 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[739])))
	z4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if qr == 0 {
		goto en
	}
	z5 = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, c, qq)
	a = m.M
	bT = z5
eo:
	if bT != 0 {
		goto ep
	}
	ji = w
	jj = 2021
	jk = de
	jl = 0
	goto V
bp:
	qo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < qo {
		goto bq
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = qp
	if qp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bq:
	if qn == 0 {
		h = w
		kP = c
		kQ = bN
		kR = al
		kS = z
		goto d2
	}
	goto em
ab:
	f2 = j
	f3 = k
	f4 = h
	f5 = iQ
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = r
	gb = g
	gc = 0
	goto p
br:
	iQ = 2025
	goto ab
q:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = fV
	ay = f
	az = d
	aA = fW
	aB = g
	aC = e
	aD = q
	aE = o
	aF = fX
	aG = fY
	aH = n
	aI = i
	aJ = l
	goto b
bs:
	qh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qh {
		goto bt
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qi
	if qi != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bt:
	qj = 2026
	qk = 0
	zZ = Fn6738(m)
	a = m.M
	if zZ != 0 {
		fV = qj
		fW = r
		fX = qk
		fY = bO
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qg
	ql = m.G1
	if bO != 0 {
		goto eq
	}
	qm = 29060
er:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ql + qm
	z0 = m.G34
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, ql+55638, b+128)
	a = m.M
	fV = qj
	fW = r
	fX = qk
	fY = bO
	goto q
es:
	x1 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[739])))
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(x2)+72))
	if ng == 0 {
		goto et
	}
	x3 = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, c, nf)
	a = m.M
	bR = x3
eu:
	if bR != 0 {
		goto ev
	}
	iQ = 2029
	goto ab
k:
	if d == 0 {
		goto ac
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m5 {
		goto ac
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m6
	if m6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if f == 0 {
		goto ad
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m7 {
		goto ad
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m8
	if m8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m9 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m9 + 1
ew:
	if g == 0 {
		goto ae
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < na {
		goto ae
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nb
	if nb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	xV = m.G5
	nc = *(*int32)(unsafe.Add(a, uint32(xV)))
	if 1073741823 < nc {
		goto ex
	}
	xW = m.G5
	*(*int32)(unsafe.Add(a, uint32(xW))) = nc + 1
ex:
	xX = m.G5
	if r != 0 {
		goto ey
	}
	G = j
	H = k
	I = h
	J = i
	K = l
	t = xX
	s = bP
	x = bQ
	u = c
	goto f
bu:
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
	bP = m3
	bQ = m4
	goto k
ez:
	m0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m0 {
		bP = dL
		bQ = bO
		goto k
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = m1
	if m1 != 0 {
		bP = dL
		bQ = bO
		goto k
	}
	m2 = am
	m3 = dL
	m4 = bO
	goto bu
bv:
	aW = c
	aX = mV
	aY = j
	aZ = k
	a0 = h
	a1 = mW
	a2 = f
	a3 = d
	a4 = r
	a5 = g
	a6 = e
	a7 = q
	a8 = mX
	a9 = mY
	ba = mZ
	bb = n
	bc = i
	bd = l
	goto d
eA:
	ms = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[724])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[740])))
	xC = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, xB, h6, xC)
	a = m.M
	if dH == 0 {
		goto eB
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mt {
		bZ = dH
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mt + 1
	bZ = dH
bw:
	mw = m.Env.PyObject_IsInstance(m, c, bZ)
	a = m.M
	if mw != -1 {
		goto eC
	}
	N = bZ
	O = c
	P = lB
	Q = j
	R = k
	S = h
	T = 2025
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mk + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[741])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z
	w = m.Env.PyObject_VectorcallMethod(m, xw, b+272, int32(-2147483646), int32(0))
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ml {
		goto bx
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mm
	if mm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	if w != 0 {
		goto eF
	}
	ji = h
	jj = 2019
	jk = de
	jl = 0
	goto V
o:
	k0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k0 {
		goto by
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = k1
	if k1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	wE = m.G5
	if e == wE {
		goto eG
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dA == 3 {
		goto eH
	}
	if dA < 4 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 3
	wF = m.G1
	wG = m.G34
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+106600, b+240)
	a = m.M
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2054
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = e
	bs = q
	bt = o
	goto c
d4:
	kX = m.T0[dz].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if kX != 0 {
		c = kX
		bN = bV
		goto d6
	}
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto o
	}
	wB = m.G15
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = Fn6292(m, kY, wC)
	a = m.M
	if wD != 0 {
		goto eJ
	}
	kZ = 0
	cE = b
	cF = D
	cG = j
	cH = k
	cI = p
	cJ = h
	cK = 2016
	cL = f
	cM = d
	cN = r
	cO = g
	cP = e
	cQ = q
	cR = o
	cS = kZ
	cT = kZ
	cU = n
	cV = i
	cW = l
	goto l
a7:
	*(*int32)(unsafe.Add(a, uint32(hX))) = kW + 1
	hY = hX
	goto a8
d5:
	if kT <= bV {
		goto o
	}
	hW = *(*int32)(unsafe.Add(a, uint32(n+16+bV<<2)))
	kV = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < kV {
		hY = hW
		goto a8
	}
	hX = hW
	kW = kV
	goto a7
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
eK:
	lo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lo {
		goto bz
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lp
	if lp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bz:
	w0 = m.G5
	hZ = m.Env.PyDict_New(m)
	a = m.M
	if hZ != 0 {
		goto eL
	}
	lq = w0
	lr = 0
eM:
	ls = 0
	aW = D
	aX = fA
	aY = j
	aZ = k
	a0 = h
	a1 = 2056
	a2 = f
	a3 = d
	a4 = r
	a5 = g
	a6 = lq
	a7 = q
	a8 = ls
	a9 = 0
	ba = lr
	bb = ls
	bc = i
	bd = l
	goto d
bA:
	gM = b
	gN = D
	gO = j
	gP = k
	gQ = p
	gR = h
	gS = lh
	gT = li
	gU = d
	gV = lj
	gW = lk
	gX = ll
	gY = q
	gZ = o
	g0 = lm
	g1 = ln
	g2 = i
	g3 = l
	goto dq
eG:
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[730])))
	wU = m.G5
	bM = Fn6228(m, wT)
	a = m.M
	if bM != 0 {
		goto eN
	}
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2056
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = wU
	bs = q
	bt = o
	goto c
eH:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k5 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k5 + 1
eO:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k6 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = k6 + 1
eP:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	k7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k7 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = k7 + 1
eQ:
	Fn6160(m, f)
	a = m.M
	Fn6160(m, g)
	a = m.M
	Fn6160(m, r)
	a = m.M
	wM = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[730])))
	bL = Fn6228(m, wN)
	a = m.M
	if bL != 0 {
		goto eR
	}
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2055
	bl = i
	bm = l
	bn = bz
	bo = d
	bp = bB
	bq = bA
	br = e
	bs = q
	bt = o
	goto c
eI:
	k2 = 2054
	if dA < 0 {
		be = b
		bf = D
		bg = j
		bh = k
		bi = p
		bj = h
		bk = k2
		bl = i
		bm = l
		bn = f
		bo = d
		bp = r
		bq = g
		br = e
		bs = q
		bt = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dA
	k3 = m.G1
	if dA == 1 {
		goto eS
	}
	k4 = 29060
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k3 + k4
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, k3+55638, b+256)
	a = m.M
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = k2
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = e
	bs = q
	bt = o
	goto c
eS:
	k4 = 107136
	goto eT
eR:
	wO = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[742])))
	wP = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if k9 == 0 {
		goto eU
	}
	wQ = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, bL, k8)
	a = m.M
	fy = wQ
eV:
	if fy != 0 {
		goto eW
	}
	lh = 2055
	li = bz
	lj = bB
	lk = bA
	ll = e
	lm = 0
	ln = bL
	goto bA
eU:
	wR = m.Env.PyObject_GetAttr(m, bL, k8)
	a = m.M
	fy = wR
	goto eV
eW:
	la = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < la {
		goto bB
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lb
	if lb != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bB:
	dd = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if dd == 0 {
		fz = 0
		aW = D
		aX = fy
		aY = j
		aZ = k
		a0 = h
		a1 = 2055
		a2 = bz
		a3 = d
		a4 = bB
		a5 = bA
		a6 = e
		a7 = q
		a8 = fz
		a9 = fz
		ba = fz
		bb = fz
		bc = i
		bd = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = fy
	lc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lc {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lc + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = bz
	ld = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ld {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ld + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(dd)+24)) = bA
	le = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < le {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = le + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(dd)+28)) = bB
	eY = b
	eZ = D
	e0 = j
	e1 = k
	e2 = dd
	e3 = p
	e4 = h
	e5 = i
	e6 = l
	e7 = bz
	e8 = d
	e9 = bB
	fa = bA
	fb = e
	fc = q
	fd = o
	goto y
eN:
	wV = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[731])))
	wW = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if lg == 0 {
		goto e0
	}
	wX = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, bM, lf)
	a = m.M
	fA = wX
e1:
	wZ = m.G5
	if fA != 0 {
		goto eK
	}
	lh = 2056
	li = f
	lj = r
	lk = g
	ll = wZ
	lm = 0
	ln = bM
	goto bA
e0:
	wY = m.Env.PyObject_GetAttr(m, bM, lf)
	a = m.M
	fA = wY
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = hZ
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fA
	w2 = m.G5
	fB = *(*int32)(unsafe.Add(a, uint32(w2)))
	if fB < 1073741824 {
		goto e3
	}
	w3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = w3
bC:
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+28)) = lu
	eY = b
	eZ = D
	e0 = j
	e1 = k
	e2 = bW
	e3 = p
	e4 = h
	e5 = i
	e6 = l
	e7 = f
	e8 = d
	e9 = r
	fa = g
	fb = lu
	fc = q
	fd = o
	goto y
eL:
	w1 = m.G5
	bW = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bW != 0 {
		goto e2
	}
	lq = w1
	lr = hZ
	goto eM
e3:
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = lt
	*(*int32)(unsafe.Add(a, uint32(lt))) = fB + 1
	if fB == 1073741823 {
		goto bC
	}
	w4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w4))) = fB + 2
	goto bC
d7:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto e4
	}
	w7 = m.G20
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_GivenExceptionMatches(m, lz, w8)
	a = m.M
	if w9 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e4:
	lA = Fn6258(m, h0)
	a = m.M
	if lA == 0 {
		goto bb
	}
	bX = lA
	goto a9
d8:
	lD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lD {
		goto bD
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lE
	if lE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bD:
	if lC == 0 {
		goto eA
	}
	xa = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[743])))
	xb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	if lG == 0 {
		goto e5
	}
	xc = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, c, lF)
	a = m.M
	v = xc
e6:
	de = 0
	if v != 0 {
		goto e7
	}
	s9 = 2018
	ta = de
	goto ba
e5:
	xd = m.Env.PyObject_GetAttr(m, c, lF)
	a = m.M
	v = xd
	goto e6
e7:
	lH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	xe = m.G13
	if lH == xe {
		goto e8
	}
	xf = m.G11
	if lH != xf {
		goto e9
	}
	lI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lI != 3 {
		dC = lI
		goto bE
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lK {
		h1 = lJ
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lK + 1
	xg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h1 = xg
fa:
	fD = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lL {
		lM = h1
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lL + 1
	xh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lM = xh
fb:
	h2 = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(h2)))
	if lN <= 1073741823 {
		lV = fD
		lW = lN
		h5 = h2
		lX = fC
		goto bF
	}
	dD = fD
	dE = h2
	dF = fC
bG:
	lY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lY {
		bY = dD
		al = dE
		z = dF
		goto r
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ
	if lZ == 0 {
		l7 = v
		l8 = dD
		l9 = dE
		ma = dF
		goto bH
	}
	bY = dD
	al = dE
	z = dF
r:
	if k == 0 {
		goto af
	}
	mb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mb {
		goto af
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mc
	if mc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	md = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < md {
		goto ag
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = me
	if me != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	mf = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mf {
		goto bI
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mg
	if mg != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bI:
	if kO|(base.B2i32(q == ww)|base.B2i32(q == kN)) != 0 {
		mj = kO
		goto bJ
	}
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if mh <= mi {
		mj = mi
		goto bJ
	}
	ji = h
	jj = 2019
	jk = 0
	jl = mh
	goto V
bH:
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	bY = l8
	al = l9
	z = ma
	goto r
fc:
	l2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < l2 {
		goto bK
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	if l3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	xp = m.G1
	l4 = 0
	xq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(xq)+112))
	df = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if df != 0 {
		goto fd
	}
	jm = 0
	jn = xp + 29060
	jo = l4
	goto U
bL:
	N = v
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2018
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
e9:
	ad = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if ad != 0 {
		goto fc
	}
	goto bL
bF:
	*(*int32)(unsafe.Add(a, uint32(h5))) = lW + 1
	dD = lV
	dE = h5
	dF = lX
	goto bG
fe:
	fE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lS {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lS + 1
ff:
	fF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lT {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lT + 1
fg:
	h4 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	lU = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741824 <= lU {
		dD = fF
		dE = h4
		dF = fE
		goto bG
	}
	lV = fF
	lW = lU
	h5 = h4
	lX = fE
	goto bF
bE:
	if dC < 4 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	xi = m.G1
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, xi+106600, b+192)
	a = m.M
	goto bL
e8:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lO == 3 {
		goto fe
	}
	dC = lO
	goto bE
fh:
	h3 = 0
	lP = 2018
	if dC < h3 {
		N = v
		O = c
		P = h3
		Q = j
		R = k
		S = h
		T = lP
		U = i
		V = l
		W = f
		X = d
		Y = r
		Z = g
		aa = e
		ab = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	lQ = m.G1
	if dC == 1 {
		goto fi
	}
	lR = 29060
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lQ + lR
	xm = m.G34
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.Env.PyErr_Format(m, xn, lQ+55638, b+208)
	a = m.M
	N = v
	O = c
	P = h3
	Q = j
	R = k
	S = h
	T = lP
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fi:
	lR = 107136
	goto fj
fd:
	xr = m.G1
	dg = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if dg == 0 {
		jm = 1
		jn = xr + 107136
		jo = l4
		goto U
	}
	xs = m.G1
	dG = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if dG == 0 {
		jm = 2
		jn = xs + 29060
		jo = dg
		goto U
	}
	xt = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	xu = Fn6741(m, xt, 3)
	a = m.M
	if !(0 <= xu) {
		mV = dg
		mW = 2018
		mX = df
		mY = ad
		mZ = dG
		goto bv
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l5 {
		bY = dg
		al = dG
		z = df
		goto r
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l6
	if l6 != 0 {
		bY = dg
		al = dG
		z = df
		goto r
	}
	l7 = ad
	l8 = dg
	l9 = dG
	ma = df
	goto bH
bJ:
	if mj == 0 {
		D = c
		j = al
		k = z
		bV = bN
		goto d3
	}
	goto eD
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mn {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = mn + 1
fk:
	if h == 0 {
		goto ah
	}
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mo {
		goto ah
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mp
	if mp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	xx = m.G26
	if w == xx {
		goto bM
	}
	xy = m.G14
	if w == xy {
		goto bM
	}
	xz = m.G5
	if w != xz {
		goto fl
	}
bM:
	xA = m.G26
	qn = base.B2i32(w == xA)
	goto bp
fl:
	mq = 0
	mr = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if mq <= mr {
		qn = mr
		goto bp
	}
	N = w
	O = c
	P = mq
	Q = al
	R = z
	S = w
	T = 2019
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
eB:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto fm
	}
	xD = m.G20
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_GivenExceptionMatches(m, mu, xE)
	a = m.M
	if xF == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	mv = Fn6258(m, h6)
	a = m.M
	if mv == 0 {
		goto br
	}
	bZ = mv
	goto bw
eC:
	mx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mx {
		goto bN
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = my
	if my != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bN:
	if mw == 0 {
		goto es
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mz + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	A = m.Env.PyObject_VectorcallMethod(m, xH, b+272, int32(-2147483646), int32(0))
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mA {
		goto bO
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mB
	if mB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	if A == 0 {
		iQ = 2026
		goto ab
	}
	mC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	xI = m.G13
	if mC == xI {
		goto fo
	}
	xJ = m.G11
	if mC != xJ {
		goto fp
	}
	mD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mD != 2 {
		dI = mD
		goto bP
	}
	mE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < mF {
		mG = mE
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = mF + 1
	xK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mG = xK
fq:
	h7 = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(h7)))
	if mH <= 1073741823 {
		mO = mH
		ia = h7
		mP = fH
		goto bQ
	}
	dJ = h7
	dK = fH
bR:
	mQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mQ {
		bP = dJ
		bQ = dK
		goto k
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mR
	if mR == 0 {
		m2 = A
		m3 = dJ
		m4 = dK
		goto bu
	}
	bP = dJ
	bQ = dK
	goto k
fr:
	mS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mS {
		goto bS
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mT
	if mT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bS:
	xS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(xS)+112))
	bO = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	if bO != 0 {
		goto fs
	}
	qg = 0
	goto bs
bT:
	N = A
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2026
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fp:
	am = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if am != 0 {
		goto fr
	}
	goto bT
bQ:
	*(*int32)(unsafe.Add(a, uint32(ia))) = mO + 1
	dJ = ia
	dK = mP
	goto bR
ft:
	fI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < mM {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = mM + 1
fu:
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741824 <= mN {
		dJ = h9
		dK = fI
		goto bR
	}
	mO = mN
	ia = h9
	mP = fI
	goto bQ
bP:
	if dI < 3 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	xL = m.G1
	xM = m.G34
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = m.Env.PyErr_Format(m, xN, xL+106600, b+96)
	a = m.M
	goto bT
fo:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mI == 2 {
		goto ft
	}
	dI = mI
	goto bP
fv:
	h8 = 0
	mJ = 2026
	if dI < h8 {
		N = A
		O = c
		P = h8
		Q = j
		R = k
		S = h
		T = mJ
		U = i
		V = l
		W = f
		X = d
		Y = r
		Z = g
		aa = e
		ab = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	mK = m.G1
	if dI == 1 {
		goto fw
	}
	mL = 29060
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mK + mL
	xP = m.G34
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_Format(m, xQ, mK+55638, b+112)
	a = m.M
	N = A
	O = c
	P = h8
	Q = j
	R = k
	S = h
	T = mJ
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fw:
	mL = 107136
	goto fx
fs:
	dL = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	if dL == 0 {
		qg = 1
		goto bs
	}
	mU = 0
	xT = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	xU = Fn6741(m, xT, 2)
	a = m.M
	if mU <= xU {
		goto ez
	}
	mV = dL
	mW = 2026
	mX = am
	mY = mU
	mZ = bO
	goto bv
ey:
	nd = *(*int32)(unsafe.Add(a, uint32(r)))
	xY = m.G5
	if !(nd <= 1073741823) {
		G = j
		H = k
		I = h
		J = i
		K = l
		t = xY
		s = bP
		x = bQ
		u = c
		goto f
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ne
	xZ = m.G5
	if ne != 0 {
		G = j
		H = k
		I = h
		J = i
		K = l
		t = xZ
		s = bP
		x = bQ
		u = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x0 = m.G5
	G = j
	H = k
	I = h
	J = i
	K = l
	t = x0
	s = bP
	x = bQ
	u = c
	goto f
et:
	x4 = m.Env.PyObject_GetAttr(m, c, nf)
	a = m.M
	bR = x4
	goto eu
ev:
	nh = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[724])))
	ic = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[745])))
	x6 = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	dM = m.Env.X_PyDict_GetItem_KnownHash(m, x5, ic, x6)
	a = m.M
	if dM == 0 {
		goto fy
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ni {
		b0 = dM
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ni + 1
	b0 = dM
bU:
	nl = m.Env.PyObject_IsInstance(m, bR, b0)
	a = m.M
	if nl != -1 {
		goto fz
	}
	N = bR
	O = c
	P = b0
	Q = j
	R = k
	S = h
	T = 2029
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
bV:
	N = bR
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2029
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fy:
	nj = m.Env.PyErr_Occurred(m)
	a = m.M
	if nj == 0 {
		goto fA
	}
	x7 = m.G20
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_GivenExceptionMatches(m, nj, x8)
	a = m.M
	if x9 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fA:
	nk = Fn6258(m, ic)
	a = m.M
	if nk == 0 {
		goto bV
	}
	b0 = nk
	goto bU
fz:
	nm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nm {
		goto bW
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nn
	if nn != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bW:
	no = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < no {
		goto bX
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = np
	if np != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if nl == 0 {
		goto fB
	}
	if 1073741823 < fJ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
fC:
	if r == 0 {
		goto ai
	}
	nq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nq {
		goto ai
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nr
	if nr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	ns = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[724])))
	id = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[746])))
	yb = *(*int32)(unsafe.Add(a, uint32(id)+12))
	dN = m.Env.X_PyDict_GetItem_KnownHash(m, ya, id, yb)
	a = m.M
	if dN == 0 {
		goto fD
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nt {
		bC = dN
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = nt + 1
	bC = dN
bY:
	yf = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	yg = m.G32
	if yf == yg {
		goto fE
	}
	dO = bC
	dh = 0
	nA = b + 276
	nB = -2147483647
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dh
	nC = 0
	y = Fn6235(m, dO, nA, nB, nC)
	a = m.M
	if dh == nC {
		goto aj
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nD {
		goto aj
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nE
	if nE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aj:
	nF = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nF {
		goto bZ
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nG
	if nG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bZ:
	ih = 0
	if y != 0 {
		goto fG
	}
	nY = 2031
	nZ = l
fH:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = nY
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = 0
	aH = n
	aI = i
	aJ = nZ
	goto b
b0:
	f2 = j
	f3 = k
	f4 = h
	f5 = 2031
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = c
	gb = g
	gc = 0
	goto p
b1:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = 2033
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = y
	aH = n
	aI = i
	aJ = y
	goto b
b2:
	qf = 0
	dq = b1
	gd = c
	ge = qf
	gf = j
	gg = k
	gh = h
	gi = 2033
	gj = i
	gk = y
	gl = f
	gm = d
	gn = c
	gp = g
	gq = e
	gr = q
	gs = qf
	gt = n
	gu = y
	goto N
b3:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = 2035
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = 0
	aH = n
	aI = aS
	aJ = y
	goto b
ak:
	d4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p3
	Fn6160(m, iK)
	a = m.M
	Fn6160(m, iL)
	a = m.M
	Fn6160(m, p3)
	a = m.M
	Fn6160(m, iI)
	a = m.M
	Fn6160(m, iJ)
	a = m.M
	Fn6760(m, d4, b+304, b+300, b+296)
	a = m.M
	Fn6697(m, d4, b+316, b+312, b+308)
	a = m.M
	p4 = 2039
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[747])))
	bE = Fn6228(m, zI)
	a = m.M
	if bE != 0 {
		goto fI
	}
	iO = p4
	iP = 0
b4:
	zT = *(*int32)(unsafe.Add(a, uint32(b)+304))
	zU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6707(m, d4, zT, zU, zV)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn6160(m, zW)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cc
	zX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn6160(m, zX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cc
	zY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn6160(m, zY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cc
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = iO
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = cc
	aG = iP
	aH = n
	aI = aS
	aJ = y
	goto b
s:
	iI = fP
	iJ = fQ
	iK = 0
	iL = fR
	goto ak
b5:
	iH = 0
	fP = iH
	fQ = iH
	fR = iH
	goto s
b6:
	pY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pY {
		goto b7
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pZ
	if pZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b7:
	zD = Fn6738(m)
	a = m.M
	if zD != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pX
	p0 = m.G1
	if b3 != 0 {
		goto fK
	}
	p1 = 29060
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	zE = m.G34
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_Format(m, zF, p0+55638, b+80)
	a = m.M
fJ:
	p2 = 0
	iI = p2
	iJ = p2
	iK = b3
	iL = 0
	goto ak
al:
	i4 = j
	i5 = k
	i6 = h
	i7 = iF
	i8 = b4
	i9 = b5
	ja = c
	jb = g
	jc = iG
	jd = aS
	je = y
	goto Y
b8:
	iF = 2039
	iG = 0
	goto al
b9:
	N = aT
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2040
	U = aS
	V = y
	W = b4
	X = b5
	Y = c
	Z = g
	aa = e
	ab = n
	goto a
ca:
	G = j
	H = k
	I = h
	J = pS
	K = pT
	t = c
	s = pU
	x = pV
	u = pW
	goto f
t:
	pS = aS
	pT = y
	pU = b4
	pV = b5
	pW = iv
	goto ca
fB:
	if 1073741823 < fJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
fM:
	Fn6160(m, r)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pb {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pb + 1
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	E = m.Env.PyObject_VectorcallMethod(m, y9, b+272, int32(-2147483646), int32(0))
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pc {
		goto cb
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pd
	if pd != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cb:
	pe = 0
	if E != 0 {
		goto fO
	}
	f2 = j
	f3 = k
	f4 = h
	f5 = 2045
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = c
	gb = g
	gc = pe
	goto p
fD:
	nu = m.Env.PyErr_Occurred(m)
	a = m.M
	if nu == 0 {
		goto fP
	}
	yc = m.G20
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, nu, yd)
	a = m.M
	if ye == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	nv = Fn6258(m, id)
	a = m.M
	if nv == 0 {
		goto b0
	}
	bC = nv
	goto bY
fE:
	ie = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	nw = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nw {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nw + 1
fQ:
	nx = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < nx {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = nx + 1
fR:
	ny = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ny {
		goto cc
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nz
	if nz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cc:
	dO = ie
	dh = ig
	nA = b + 272
	nB = 2
	goto fF
fS:
	if i == 0 {
		goto am
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n0 {
		goto am
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n1
	if n1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	n2 = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[724])))
	ik = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[748])))
	yu = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dR = m.Env.X_PyDict_GetItem_KnownHash(m, yt, ik, yu)
	a = m.M
	if dR == 0 {
		goto fT
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < n3 {
		b2 = dR
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = n3 + 1
	b2 = dR
cd:
	n6 = 0
	yy = m.Env.PyObject_SetItem(m, y, b2, c)
	a = m.M
	if n6 <= yy {
		goto fU
	}
	n7 = 0
	aW = c
	aX = b2
	aY = j
	aZ = k
	a0 = h
	a1 = 2035
	a2 = f
	a3 = d
	a4 = c
	a5 = g
	a6 = e
	a7 = q
	a8 = n7
	a9 = n6
	ba = n7
	bb = n
	bc = aS
	bd = y
	goto d
fG:
	if l == 0 {
		goto an
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nH {
		goto an
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nI
	if nI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	nJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nJ {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = nJ + 1
fV:
	nK = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[724])))
	ii = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[748])))
	yi = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	dP = m.Env.X_PyDict_GetItem_KnownHash(m, yh, ii, yi)
	a = m.M
	if dP == 0 {
		goto fW
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < nL {
		b1 = dP
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = nL + 1
	b1 = dP
ce:
	nO = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[724])))
	ij = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[749])))
	yn = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	dQ = m.Env.X_PyDict_GetItem_KnownHash(m, ym, ij, yn)
	a = m.M
	if dQ == 0 {
		goto fX
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nP {
		di = dQ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nP + 1
	di = dQ
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b1
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[750])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = y
	aS = m.Env.PyObject_VectorcallMethod(m, ys, b+272, int32(-2147483645), int32(0))
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nS {
		goto cg
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nT
	if nT != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cg:
	nU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nU {
		goto ch
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nV
	if nV != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ch:
	nW = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nW {
		goto ci
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nX
	if nX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ci:
	if aS != 0 {
		goto fS
	}
	nY = 2032
	nZ = y
	goto fH
fW:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto fY
	}
	yj = m.G20
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_GivenExceptionMatches(m, nM, yk)
	a = m.M
	if yl == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fY:
	nN = Fn6258(m, ii)
	a = m.M
	if nN == 0 {
		goto b1
	}
	b1 = nN
	goto ce
fX:
	nQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nQ == 0 {
		goto fZ
	}
	yo = m.G20
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, nQ, yp)
	a = m.M
	if yq == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fZ:
	nR = Fn6258(m, ij)
	a = m.M
	if nR == 0 {
		goto b2
	}
	di = nR
	goto cf
fT:
	n4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n4 == 0 {
		goto f0
	}
	yv = m.G20
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, n4, yw)
	a = m.M
	if yx == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	n5 = Fn6258(m, ik)
	a = m.M
	if n5 == 0 {
		goto b3
	}
	b2 = n5
	goto cd
fU:
	n8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < n8 {
		goto cj
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = n9
	if n9 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cj:
	yz = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[739])))
	yA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if ob == 0 {
		goto f1
	}
	yB = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, oa)
	a = m.M
	aM = yB
f2:
	if aM == 0 {
		goto b5
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oc {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = oc + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	B = m.Env.PyObject_VectorcallMethod(m, yE, b+272, int32(-2147483646), int32(0))
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < od {
		goto ao
	}
	il = od + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = il
	if il != 0 {
		of = il
		goto f4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oe {
		goto ao
	}
	of = oe
f4:
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = og
	if og != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ao:
	if B == 0 {
		goto b5
	}
	oh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	yF = m.G13
	if oh == yF {
		goto f5
	}
	yG = m.G11
	if oh != yG {
		goto f6
	}
	oi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if oi != 2 {
		dS = oi
		goto ck
	}
	oj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < ok {
		ol = oj
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = ok + 1
	yH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ol = yH
f7:
	im = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	om = *(*int32)(unsafe.Add(a, uint32(im)))
	if om <= 1073741823 {
		os = om
		ip = im
		ot = fK
		goto cl
	}
	dT = im
	dU = fK
cm:
	ou = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ou {
		b4 = dT
		b5 = dU
		goto u
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ov
	if ov == 0 {
		oC = B
		oD = dT
		oE = dU
		goto cn
	}
	b4 = dT
	b5 = dU
u:
	if d == 0 {
		goto ap
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oF {
		goto ap
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oG
	if oG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if f == 0 {
		goto aq
	}
	oH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oH {
		goto aq
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oI
	if oI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	oJ = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[724])))
	ir = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[747])))
	yT = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, yS, ir, yT)
	a = m.M
	if dW == 0 {
		goto f8
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oK {
		aT = dW
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = oK + 1
	aT = dW
co:
	oN = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[724])))
	is = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[748])))
	yY = *(*int32)(unsafe.Add(a, uint32(is)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, yX, is, yY)
	a = m.M
	if dX == 0 {
		goto f9
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oO {
		dj = dX
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oO + 1
	dj = dX
cp:
	y2 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	y3 = m.G32
	if y2 == y3 {
		goto ga
	}
	dY = aT
	oV = fm
	oW = -2147483645
	dk = 0
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dk
	oX = 0
	fM = Fn6235(m, dY, oV, oW, oX)
	a = m.M
	if dk == oX {
		goto ar
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oY {
		goto ar
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oZ
	if oZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ar:
	o0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < o0 {
		goto cq
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = o1
	if o1 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cq:
	o2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o2 {
		goto cr
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o3
	if o3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cr:
	o4 = 0
	if fM != 0 {
		goto gc
	}
	iF = 2039
	iG = o4
	goto al
f1:
	yC = m.Env.PyObject_GetAttr(m, c, oa)
	a = m.M
	aM = yC
	goto f2
cn:
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
	b4 = oD
	b5 = oE
	goto u
gd:
	ox = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ox {
		goto cs
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oy
	if oy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cs:
	yP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(yP)+112))
	b3 = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if b3 != 0 {
		goto ge
	}
	pX = 0
	goto b6
ct:
	ow = 0
	fP = B
	fQ = ow
	fR = ow
	goto s
f6:
	an = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if an != 0 {
		goto gd
	}
	goto ct
cl:
	*(*int32)(unsafe.Add(a, uint32(ip))) = os + 1
	dT = ip
	dU = ot
	goto cm
gf:
	fL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oq {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = oq + 1
gg:
	io = *(*int32)(unsafe.Add(a, uint32(B)+20))
	or = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741824 <= or {
		dT = io
		dU = fL
		goto cm
	}
	os = or
	ip = io
	ot = fL
	goto cl
ck:
	if dS < 3 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	yI = m.G1
	yJ = m.G34
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_Format(m, yK, yI+106600, b+48)
	a = m.M
	goto ct
f5:
	on = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if on == 2 {
		goto gf
	}
	dS = on
	goto ck
gh:
	in = 0
	if !(in <= dS) {
		fP = B
		fQ = 0
		fR = in
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	oo = m.G1
	if dS == 1 {
		goto gi
	}
	op = 29060
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oo + op
	yM = m.G34
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = m.Env.PyErr_Format(m, yN, oo+55638, b+64)
	a = m.M
	fP = B
	fQ = 0
	fR = in
	goto s
gi:
	op = 107136
	goto gj
ge:
	dV = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if dV == 0 {
		pX = 1
		goto b6
	}
	oz = 0
	yQ = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	yR = Fn6741(m, yQ, 2)
	a = m.M
	if yR < oz {
		iI = oz
		iJ = dV
		iK = b3
		iL = an
		goto ak
	}
	oA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oA {
		b4 = dV
		b5 = b3
		goto u
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oB
	if oB != 0 {
		b4 = dV
		b5 = b3
		goto u
	}
	oC = an
	oD = dV
	oE = b3
	goto cn
f8:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto gk
	}
	yU = m.G20
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, oL, yV)
	a = m.M
	if yW == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	oM = Fn6258(m, ir)
	a = m.M
	if oM == 0 {
		goto b8
	}
	aT = oM
	goto co
f9:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto gl
	}
	yZ = m.G20
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = m.Env.PyErr_GivenExceptionMatches(m, oP, y0)
	a = m.M
	if y1 == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	oQ = Fn6258(m, is)
	a = m.M
	if oQ == 0 {
		goto b9
	}
	dj = oQ
	goto cp
ga:
	it = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < oR {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = oR + 1
gm:
	oS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < oS {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = oS + 1
gn:
	oT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oT {
		goto cu
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oU
	if oU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cu:
	dY = it
	oV = b + 272
	oW = 4
	dk = iu
	goto gb
gc:
	o5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < o5 {
		goto cv
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = o6
	if o6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cv:
	y4 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[739])))
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(y5)+72))
	if o8 == 0 {
		goto gp
	}
	y6 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, c, o7)
	a = m.M
	iv = y6
gq:
	if iv != 0 {
		goto gr
	}
	iF = 2042
	iG = o4
	goto al
gp:
	y7 = m.Env.PyObject_GetAttr(m, c, o7)
	a = m.M
	iv = y7
	goto gq
gr:
	if g == 0 {
		goto t
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o9 {
		goto t
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pa
	if pa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto t
fO:
	pf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	za = m.G13
	if pf == za {
		goto gs
	}
	zb = m.G11
	if pf != zb {
		goto gt
	}
	pg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if pg != 2 {
		dZ = pg
		goto cw
	}
	ph = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pi {
		pj = ph
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = pi + 1
	zc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	pj = zc
gu:
	iw = *(*int32)(unsafe.Add(a, uint32(pj)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(iw)))
	if pk <= 1073741823 {
		pr = pk
		iz = iw
		ps = fN
		goto cx
	}
	d0 = iw
	d1 = fN
cy:
	pt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pt {
		b6 = d0
		b7 = d1
		goto v
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pu
	if pu == 0 {
		pA = E
		pB = d0
		pC = d1
		goto cz
	}
	b6 = d0
	b7 = d1
v:
	Fn6160(m, d)
	a = m.M
	Fn6160(m, f)
	a = m.M
	zn = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[751])))
	zo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(zo)+72))
	if pE == 0 {
		goto gv
	}
	zp = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, c, pD)
	a = m.M
	C = zp
gw:
	if C == 0 {
		goto cA
	}
	zr = m.G26
	if C == zr {
		goto cB
	}
	zs = m.G14
	if C == zs {
		goto cB
	}
	zt = m.G5
	if C != zt {
		goto gx
	}
cB:
	zu = m.G26
	pH = base.B2i32(C == zu)
gy:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if pH != 0 {
		goto gz
	}
	if 1073741823 < b8 {
		goto cC
	}
	pI = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pI
	if pI != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cC:
	zv = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[739])))
	zw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(zw)+72))
	if pK == 0 {
		goto gA
	}
	zx = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, c, pJ)
	a = m.M
	bD = zx
gB:
	if bD == 0 {
		goto cA
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d3 {
		b9 = bD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d3 + 1
	if d3 == 1073741823 {
		b9 = bD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d3
	if d3 == 0 {
		iB = bD
		goto cD
	}
	b9 = bD
g:
	Fn6160(m, g)
	a = m.M
	pS = i
	pT = l
	pU = b6
	pV = b7
	pW = b9
	goto ca
as:
	pR = 0
	aW = c
	aX = E
	aY = j
	aZ = k
	a0 = h
	a1 = iD
	a2 = f
	a3 = d
	a4 = c
	a5 = g
	a6 = e
	a7 = q
	a8 = pR
	a9 = iE
	ba = pR
	bb = n
	bc = i
	bd = l
	goto d
cE:
	pM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pM {
		goto cF
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pN
	if pN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cF:
	pO = 2045
	iC = 0
	zz = Fn6738(m)
	a = m.M
	if zz == iC {
		goto gC
	}
	fV = pO
	fW = c
	fX = iC
	fY = bS
	goto q
cz:
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
	b6 = pB
	b7 = pC
	goto v
gD:
	pv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pv {
		goto cG
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pw
	if pw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cG:
	zk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(zk)+112))
	bS = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	if bS != 0 {
		goto gE
	}
	pL = 0
	goto cE
cH:
	iD = 2045
	iE = 0
	goto as
gt:
	ao = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if ao != 0 {
		goto gD
	}
	goto cH
cx:
	*(*int32)(unsafe.Add(a, uint32(iz))) = pr + 1
	d0 = iz
	d1 = ps
	goto cy
gF:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	pp = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < pp {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = pp + 1
gG:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+20))
	pq = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741824 <= pq {
		d0 = iy
		d1 = fO
		goto cy
	}
	pr = pq
	iz = iy
	ps = fO
	goto cx
cw:
	if dZ < 3 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	zd = m.G1
	ze = m.G34
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = m.Env.PyErr_Format(m, zf, zd+106600, b)
	a = m.M
	goto cH
gs:
	pl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if pl == 2 {
		goto gF
	}
	dZ = pl
	goto cw
gH:
	ix = 0
	pm = 2045
	if dZ < ix {
		iD = pm
		iE = ix
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	pn = m.G1
	if dZ == 1 {
		goto gI
	}
	po = 29060
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pn + po
	zh = m.G34
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = m.Env.PyErr_Format(m, zi, pn+55638, b+16)
	a = m.M
	iD = pm
	iE = ix
	goto as
gI:
	po = 107136
	goto gJ
gE:
	d2 = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	if d2 == 0 {
		pL = 1
		goto cE
	}
	px = 0
	zl = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	zm = Fn6741(m, zl, 2)
	a = m.M
	if !(px <= zm) {
		dq = ao
		gd = c
		ge = px
		gf = j
		gg = k
		gh = h
		gi = 2045
		gj = i
		gk = l
		gl = f
		gm = d
		gn = c
		gp = g
		gq = e
		gr = q
		gs = d2
		gt = n
		gu = bS
		goto N
	}
	py = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < py {
		b6 = d2
		b7 = bS
		goto v
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pz
	if pz != 0 {
		b6 = d2
		b7 = bS
		goto v
	}
	pA = ao
	pB = d2
	pC = bS
	goto cz
gv:
	zq = m.Env.PyObject_GetAttr(m, c, pD)
	a = m.M
	C = zq
	goto gw
cA:
	sl = j
	sm = k
	sn = h
	so = 2046
	sp = i
	sq = l
	sr = c
	ss = g
	st = pe
	su = b6
	sv = b7
	goto bk
gx:
	pF = 0
	pG = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if pF <= pG {
		pH = pG
		goto gy
	}
	ck = b
	cl = c
	cm = j
	cn = k
	co = p
	cp = h
	cq = 2046
	cr = b6
	cs = b7
	ct = c
	cu = g
	cv = e
	cw = q
	cx = o
	cy = C
	cz = pF
	cA = 0
	cB = n
	cC = i
	cD = l
	goto h
cD:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	b9 = iB
	goto g
gz:
	if 1073741823 < b8 {
		b9 = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
	if b8 == 1073741823 {
		b9 = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		b9 = C
		goto g
	}
	iB = C
	goto cD
gA:
	zy = m.Env.PyObject_GetAttr(m, c, pJ)
	a = m.M
	bD = zy
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pL
	pP = m.G1
	if bS != 0 {
		goto gK
	}
	pQ = 29060
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pP + pQ
	zA = m.G34
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.Env.PyErr_Format(m, zB, pP+55638, b+32)
	a = m.M
	fV = pO
	fW = c
	fX = iC
	fY = bS
	goto q
gK:
	pQ = 107136
	goto gL
fK:
	p1 = 107136
	goto fL
fI:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[748])))
	d5 = Fn6228(m, zK)
	a = m.M
	if d5 == 0 {
		iO = 2040
		iP = bE
		goto b4
	}
	zL = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	zM = m.G32
	if zL == zM {
		goto gM
	}
	ca = bE
	fS = fm
	d8 = 0
	fT = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
	fU = Fn6235(m, ca, fS, fT, 0)
	a = m.M
	Fn6160(m, d8)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < p9 {
		goto cI
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qa
	if qa != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cI:
	qb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qb {
		goto cJ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qc
	if qc != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cJ:
	if fU != 0 {
		goto gN
	}
	iO = p4
	iP = 0
	goto b4
gM:
	d6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < p5 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = p5 + 1
gO:
	p6 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < p6 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = p6 + 1
gP:
	iM = 4
	iN = b + 272
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p7 {
		ca = d6
		fS = iN
		d8 = d7
		fT = iM
		goto at
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p8
	if p8 != 0 {
		ca = d6
		fS = iN
		d8 = d7
		fT = iM
		goto at
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ca = d6
	fS = iN
	d8 = d7
	fT = iM
	goto at
gN:
	qd = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < qd {
		goto cK
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = qe
	if qe != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cK:
	zN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	zO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6707(m, d4, zN, zO, zP)
	a = m.M
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	zR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	zS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn6286(m, d4, zQ, zR, zS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cb
	i4 = j
	i5 = k
	i6 = h
	i7 = 2037
	i8 = f
	i9 = d
	ja = c
	jb = g
	jc = cb
	jd = aS
	je = y
	goto Y
eq:
	qm = 107136
	goto er
en:
	z6 = m.Env.PyObject_GetAttr(m, c, qq)
	a = m.M
	bT = z6
	goto eo
ep:
	if g == 0 {
		goto au
	}
	qs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qs {
		goto au
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qt
	if qt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	qu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qu {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qu + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	cd = m.Env.PyObject_VectorcallMethod(m, z8, b+272, int32(-2147483646), int32(0))
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qv {
		goto cL
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = qw
	if qw != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cL:
	if cd == 0 {
		sS = 2022
		sT = f
		sU = d
		sV = r
		sW = de
		sX = 0
		goto bf
	}
	if r == 0 {
		goto av
	}
	qx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qx {
		goto av
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qy
	if qy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	qz = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[724])))
	iR = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[753])))
	Aa = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, z9, iR, Aa)
	a = m.M
	if d9 == 0 {
		goto gR
	}
	qA = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qA {
		bF = d9
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qA + 1
	bF = d9
cM:
	Ae = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	Af = m.G32
	if Ae == Af {
		goto gS
	}
	ea = bF
	dl = 0
	qH = -2147483645
	qI = fm
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dl
	qJ = 0
	F = Fn6235(m, ea, qI, qH, qJ)
	a = m.M
	if dl == qJ {
		goto aw
	}
	qK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qK {
		goto aw
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qL
	if qL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aw:
	qM = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qM {
		goto cN
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qN
	if qN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cN:
	if F != 0 {
		goto gU
	}
	jh = 0
	goto W
gR:
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB == 0 {
		goto gV
	}
	Ab = m.G20
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ad = m.Env.PyErr_GivenExceptionMatches(m, qB, Ac)
	a = m.M
	if Ad == 0 {
		jh = de
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gV:
	qC = Fn6258(m, iR)
	a = m.M
	if qC == 0 {
		jh = de
		goto W
	}
	bF = qC
	goto cM
gS:
	iS = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	qD = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < qD {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = qD + 1
gW:
	qE = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qE {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = qE + 1
gX:
	qF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qF {
		goto cO
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qG
	if qG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cO:
	ea = iS
	dl = iT
	qH = 4
	qI = b + 272
	goto gT
gU:
	qO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Ag = m.G13
	if qO == Ag {
		goto gY
	}
	Ah = m.G11
	if qO != Ah {
		goto gZ
	}
	qP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if qP != 2 {
		eb = qP
		goto cP
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < qR {
		qS = qQ
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = qR + 1
	Ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qS = Ai
g0:
	iU = *(*int32)(unsafe.Add(a, uint32(qS)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(iU)))
	if qT <= 1073741823 {
		q0 = qT
		iX = iU
		q1 = fZ
		goto cQ
	}
	ec = iU
	ed = fZ
cR:
	q2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < q2 {
		cf = ec
		dm = ed
		goto w
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = q3
	if q3 == 0 {
		q9 = F
		ra = ec
		rb = ed
		goto cS
	}
	cf = ec
	dm = ed
w:
	if d == 0 {
		goto ax
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rc {
		goto ax
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rd
	if rd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	if f == 0 {
		goto ay
	}
	re = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < re {
		goto ay
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = rf
	if rf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	rg = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[754])))
	Av = m.Env.PyObject_SetItem(m, cf, Au, bT)
	a = m.M
	if Av < rg {
		goto g1
	}
	G = al
	H = z
	I = w
	J = i
	K = l
	t = cd
	s = cf
	x = dm
	u = bT
	goto f
cS:
	m.Env.X_Py_Dealloc(m, q9)
	a = m.M
	cf = ra
	dm = rb
	goto w
g2:
	q4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < q4 {
		goto cT
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = q5
	if q5 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cT:
	Aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(Aq)+112))
	ce = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if ce != 0 {
		goto g3
	}
	sw = 0
	goto bi
cU:
	jf = 0
	jg = 2023
	goto X
gZ:
	ap = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if ap != 0 {
		goto g2
	}
	goto cU
cQ:
	*(*int32)(unsafe.Add(a, uint32(iX))) = q0 + 1
	ec = iX
	ed = q1
	goto cR
g4:
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < qY {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = qY + 1
g5:
	iW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	qZ = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741824 <= qZ {
		ec = iW
		ed = f0
		goto cR
	}
	q0 = qZ
	iX = iW
	q1 = f0
	goto cQ
cP:
	if eb < 3 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	Aj = m.G1
	Ak = m.G34
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = m.Env.PyErr_Format(m, Al, Aj+106600, b+144)
	a = m.M
	goto cU
gY:
	qU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if qU == 2 {
		goto g4
	}
	eb = qU
	goto cP
g6:
	iV = 0
	qV = 2023
	if eb < iV {
		jf = iV
		jg = qV
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	qW = m.G1
	if eb == 1 {
		goto g7
	}
	qX = 29060
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qW + qX
	An = m.G34
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = m.Env.PyErr_Format(m, Ao, qW+55638, b+160)
	a = m.M
	jf = iV
	jg = qV
	goto X
g7:
	qX = 107136
	goto g8
g3:
	ee = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if ee == 0 {
		sw = 1
		goto bi
	}
	q6 = 0
	Ar = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	As = Fn6741(m, Ar, 2)
	a = m.M
	if !(q6 <= As) {
		aW = c
		aX = ce
		aY = al
		aZ = z
		a0 = w
		a1 = 2023
		a2 = f
		a3 = d
		a4 = cd
		a5 = bT
		a6 = e
		a7 = q
		a8 = ap
		a9 = q6
		ba = ee
		bb = n
		bc = i
		bd = l
		goto d
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < q7 {
		cf = ee
		dm = ce
		goto w
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = q8
	if q8 != 0 {
		cf = ee
		dm = ce
		goto w
	}
	q9 = ap
	ra = ee
	rb = ce
	goto cS
g1:
	sN = 2024
	sO = cf
	sP = dm
	sQ = rg
	sR = 0
	goto bg
eh:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto g9
	}
	Ay = m.G20
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = m.Env.PyErr_GivenExceptionMatches(m, rj, Az)
	a = m.M
	if AA == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
g9:
	rk = Fn6258(m, iZ)
	a = m.M
	if rk == 0 {
		goto bl
	}
	bG = rk
	goto bo
ei:
	AE = m.Env.PyObject_GetAttr(m, bG, rl)
	a = m.M
	cg = AE
	goto ej
ha:
	rN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rN {
		goto cV
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rO
	if rO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cV:
	if rI == 0 {
		hQ = c
		hR = G
		hS = H
		hT = bN
		hU = I
		i = J
		l = K
		r = t
		f = s
		d = x
		g = u
		goto a6
	}
	AO = m.G5
	if e == AO {
		goto hb
	}
	rP = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[724])))
	i1 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[755])))
	AQ = *(*int32)(unsafe.Add(a, uint32(i1)+12))
	eh = m.Env.X_PyDict_GetItem_KnownHash(m, AP, i1, AQ)
	a = m.M
	if eh == 0 {
		goto hc
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rQ {
		aU = eh
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = rQ + 1
	aU = eh
cW:
	AU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if AU == 0 {
		goto hd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rT = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rT {
		do = f1
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = rT + 1
	do = f1
cX:
	AV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	AW = m.G32
	if AV == AW {
		goto he
	}
	r0 = -2147483645
	ei = aU
	r1 = fm
	dp = 0
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dp
	r2 = 0
	aV = Fn6235(m, ei, r1, r0, r2)
	a = m.M
	if dp == r2 {
		goto az
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < r3 {
		goto az
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = r4
	if r4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
az:
	r5 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < r5 {
		goto cY
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = r6
	if r6 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cY:
	r7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < r7 {
		goto cZ
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r8
	if r8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cZ:
	if aV == 0 {
		goto aa
	}
	AX = m.G26
	if aV == AX {
		goto c0
	}
	AY = m.G14
	if aV == AY {
		goto c0
	}
	AZ = m.G5
	if aV != AZ {
		goto hg
	}
c0:
	A0 = m.G26
	sb = base.B2i32(aV == A0)
hh:
	sc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < sc {
		goto c1
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = sd
	if sd != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c1:
	if sb == 0 {
		hQ = c
		hR = G
		hS = H
		hT = bN
		hU = I
		i = J
		l = K
		r = t
		f = s
		d = x
		g = u
		goto a6
	}
hb:
	goto ef
ek:
	rn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rn {
		goto c2
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ro
	if ro != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
c2:
	rp = 0
	rq = Fn6847(m, x, cg)
	a = m.M
	if !(rp <= rq) {
		sj = 2047
		sk = cg
		goto bm
	}
	rr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rr {
		goto c3
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = rs
	if rs != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c3:
	if rq == 0 {
		goto hi
	}
	dn = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if dn != 0 {
		goto hj
	}
	ej = 2048
	goto j
hi:
	rz = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[724])))
	i0 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[730])))
	AG = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, AF, i0, AG)
	a = m.M
	if eg == 0 {
		goto hk
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rA {
		bH = eg
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = rA + 1
	bH = eg
c4:
	AK = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[742])))
	AL = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(AL)+72))
	if rE == 0 {
		goto hl
	}
	AM = m.T0[rE].(func(*base.Module, int32, int32) int32)(m, bH, rD)
	a = m.M
	ch = AM
hm:
	if ch != 0 {
		goto hn
	}
	sj = 2049
	sk = bH
	goto bm
hj:
	rt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rt {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = rt + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(dn)+16)) = x
	ru = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ru {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ru + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(dn)+20)) = s
	rv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rv {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = rv + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(dn)+24)) = u
	rw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rw {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = rw + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(dn)+28)) = t
	rx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rx {
		goto Z
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ry
	if ry != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto Z
hk:
	rB = m.Env.PyErr_Occurred(m)
	a = m.M
	if rB == 0 {
		goto hs
	}
	AH = m.G20
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	AJ = m.Env.PyErr_GivenExceptionMatches(m, rB, AI)
	a = m.M
	if AJ == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	rC = Fn6258(m, i0)
	a = m.M
	if rC == 0 {
		goto bn
	}
	bH = rC
	goto c4
hl:
	AN = m.Env.PyObject_GetAttr(m, bH, rD)
	a = m.M
	ch = AN
	goto hm
hn:
	rF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rF {
		goto c5
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = rG
	if rG != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
c5:
	rH = 0
	rI = Fn6847(m, x, ch)
	a = m.M
	if rH <= rI {
		goto ha
	}
	rJ = ch
	rK = 2049
	rL = rH
	goto el
hc:
	rR = m.Env.PyErr_Occurred(m)
	a = m.M
	if rR == 0 {
		goto ht
	}
	AR = m.G20
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = m.Env.PyErr_GivenExceptionMatches(m, rR, AS)
	a = m.M
	if AT == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ht:
	rS = Fn6258(m, i1)
	a = m.M
	if rS == 0 {
		goto aa
	}
	aU = rS
	goto cW
hd:
	rU = 0
	rV = Fn6685(m, e, rU)
	a = m.M
	if rV != 0 {
		do = rV
		goto cX
	}
	ar = b
	as = c
	at = G
	au = H
	av = p
	aw = I
	ax = 2050
	ay = s
	az = x
	aA = t
	aB = u
	aC = e
	aD = q
	aE = o
	aF = rU
	aG = aU
	aH = n
	aI = J
	aJ = K
	goto b
he:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	rW = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < rW {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = rW + 1
hu:
	rX = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < rX {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = rX + 1
hv:
	rY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < rY {
		goto c6
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = rZ
	if rZ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c6:
	r0 = 4
	ei = i2
	r1 = b + 272
	dp = i3
	goto hf
hg:
	r9 = 0
	sa = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if r9 <= sa {
		sb = sa
		goto hh
	}
	sB = aV
	sC = G
	sD = H
	sE = I
	sF = 2050
	sG = s
	sH = x
	sI = t
	sJ = u
	sK = r9
	sL = J
	sM = K
	goto bh
eg:
	se = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < se {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = se + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = s
	sf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sf {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = sf + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = u
	sg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sg {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = sg + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(ci)+24)) = t
	sh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sh {
		e = ci
		fn = c
		fo = G
		fp = H
		fq = bN
		fr = I
		fs = J
		ft = K
		fu = t
		fv = s
		fw = x
		fx = u
		goto S
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = si
	if si != 0 {
		e = ci
		fn = c
		fo = G
		fp = H
		fq = bN
		fr = I
		fs = J
		ft = K
		fu = t
		fv = s
		fw = x
		fx = u
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = ci
	fn = c
	fo = G
	fp = H
	fq = bN
	fr = I
	fs = J
	ft = K
	fu = t
	fv = s
	fw = x
	fx = u
	goto S
ec:
	sA = 107136
	goto ed
}
