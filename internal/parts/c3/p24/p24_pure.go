//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p23"
	"unsafe"
)

func Fn298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn289(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn286(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9481(m *base.Module, l0 int32) int32 {
	a := m.M
	var dJ, tG, b, tH, gn, tI, tJ, tK, gp, gq, dK, az, gr, gs, gt, gu int32
	var gv, gw, eI, tL, tM, tN, tO, eJ, eK, gx, tP, eL, tQ, dL, eM, tR int32
	var gy, eN, gz, gA, eO, gB, gC, eP, L, cC, gD, gE, eQ, tS, tT, bU int32
	var dM, a9, tU, tV, gF, gG, tW, gH, gI, eR, cD, tX, tY, eS, eT, dN int32
	var eU, dO, dP, eV, eW, dQ, eX, tZ, t0, gJ, gK, dR, t1, dS, gL, gM int32
	var t2, gN, gO, eY, dT, gP, t3, gQ, gR, eZ, gS, gT, gU, gV, gW, gX int32
	var e0, am, t4, t5, t6, gY, t7, gZ, t8, g0, t9, g1, ua, g2, ub, g3 int32
	var uc, g4, ud, g5, ue, g6, dU, uf, ug, g7, cE, g8, g9, ha, hb, uh int32
	var ui, hc, uj, uk, ul, um, hd, e1, un, uo, up, uq, e2, ur, us, he int32
	var hf, ut, uu, hg, uv, hh, uw, hi, ux, hj, uy, hk, cF, uz, e3, e4 int32
	var uA, uB, bV, hl, hm, uC, uD, uE, hn, ho, e5, uF, uG, bW, hp, hq int32
	var uH, uI, uJ, hr, hs, e6, uK, uL, bX, ht, hu, uM, uN, uO, hv, hw int32
	var hx, uP, uQ, ba, hy, uR, hz, bY, hA, uS, uT, uU, hB, hC, hD, hE int32
	var bb, uV, uW, uX, bZ, hF, hG, uY, uZ, u0, hH, hI, hJ, ad, hK, hL int32
	var u1, u2, u3, hM, u4, u5, u6, hN, hO, u7, u8, u9, hP, hQ, c, an int32
	var p, hR, hS, va, vb, vc, hT, hU, vd, ve, vf, hV, hW, vg, vh, vi int32
	var hX, hY, vj, vk, vl, hZ, h0, vm, vn, vo, h1, h2, vp, vq, vr, h3 int32
	var h4, vs, vt, vu, h5, h6, vv, vw, vx, h7, vy, vz, vA, h8, h9, ao int32
	var q, ia, ib, vB, vC, vD, ic, id, vE, vF, vG, ie, ig, vH, vI, vJ int32
	var ih, ii, vK, vL, vM, ij, ik, vN, vO, vP, il, im, vQ, vR, vS, in int32
	var io, vT, vU, vV, ip, iq, vW, vX, vY, ir, vZ, v0, v1, is, it, ap int32
	var r, iu, iv, v2, v3, v4, iw, ix, v5, v6, v7, iy, iz, v8, v9, wa int32
	var iA, iB, wb, wc, wd, iC, iD, we, wf, wg, iE, iF, wh, wi, wj, iG int32
	var iH, wk, wl, wm, iI, iJ, wn, wo, wp, iK, wq, wr, ws, iL, iM, aq int32
	var s, iN, iO, wt, wu, wv, iP, iQ, ww, wx, wy, iR, iS, wz, wA, wB int32
	var iT, iU, wC, wD, wE, iV, iW, wF, wG, wH, iX, iY, wI, wJ, wK, iZ int32
	var i0, wL, wM, wN, i1, i2, wO, wP, wQ, i3, wR, wS, wT, i4, i5, ar int32
	var t, i6, i7, wU, wV, wW, i8, i9, wX, wY, wZ, ja, jb, w0, w1, w2 int32
	var jc, jd, w3, w4, w5, je, jf, w6, w7, w8, jg, jh, w9, xa, xb, ji int32
	var jj, xc, xd, xe, jk, jl, xf, xg, xh, jm, xi, xj, xk, jn, jo, jp int32
	var jq, xl, xm, xn, jr, js, xo, xp, aA, xq, jt, xr, ju, xs, xt, bc int32
	var jv, jw, jx, xu, xv, jy, jz, jA, xw, xx, z, jB, xy, xz, jC, xA int32
	var xB, xC, aB, jD, jE, jF, xD, xE, b0, jG, jH, xF, xG, xH, jI, jJ int32
	var jK, jL, jM, jN, xI, xJ, jO, xK, xL, xM, aC, jP, jQ, jR, xN, xO int32
	var b1, jS, jT, xP, xQ, xR, jU, jV, jW, jX, jY, cG, xS, xT, xU, xV int32
	var bd, xW, jZ, j0, xX, xY, xZ, j1, j2, cH, x0, x1, x2, x3, be, x4 int32
	var j3, j4, x5, x6, x7, j5, j6, x8, x9, e7, j7, j8, cI, e8, j9, ka int32
	var e9, kb, kc, ya, yb, yc, aD, kd, ke, kf, yd, ye, yf, kg, kh, ki int32
	var yg, yh, ae, yi, yj, yk, yl, kj, kk, kl, km, kn, ym, yn, W, ko int32
	var kp, u, kq, bf, kr, yo, yp, yq, ks, kt, yr, ys, yt, ku, kv, yu int32
	var yv, yw, kw, kx, yx, yy, yz, ky, kz, yA, yB, yC, kA, kB, yD, yE int32
	var yF, kC, kD, yG, yH, yI, yJ, kE, fa, yK, yL, yM, kF, kG, D, kH int32
	var kI, yN, yO, yP, kJ, kK, yQ, yR, yS, kL, kM, yT, yU, yV, kN, kO int32
	var yW, yX, yY, kP, kQ, yZ, y0, y1, kR, kS, y2, y3, y4, kT, kU, y5 int32
	var y6, y7, y8, kV, y9, za, zb, kW, kX, E, kY, kZ, zc, zd, ze, k0 int32
	var k1, zf, zg, zh, k2, k3, zi, zj, zk, k4, k5, zl, zm, zn, k6, k7 int32
	var zo, zp, zq, k8, k9, zr, zs, zt, la, lb, zu, zv, zw, zx, lc, zy int32
	var zz, zA, ld, le, zB, b2, lf, lg, fb, lh, li, fc, lj, zC, zD, zE int32
	var lk, ll, fd, fe, zF, zG, zH, zI, zJ, zK, aE, zL, lm, zM, ln, zN int32
	var zO, as, lo, lp, lq, zP, lr, dV, zQ, zR, b3, zS, ls, lt, ff, b4 int32
	var lu, lv, lw, lx, zT, zU, zV, ly, lz, lA, fg, zW, zX, aF, zY, lB int32
	var zZ, lC, z0, z1, bg, lD, lE, b5, dW, N, lF, lG, fh, z2, lH, lI int32
	var z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, dX, Ae, fi, dY, lJ int32
	var F, Af, Ag, aG, Ah, lK, Ai, lL, Aj, Ak, fj, lM, lN, fk, Al, X int32
	var fl, lO, lP, fm, Am, lQ, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw int32
	var Ax, dZ, lR, lS, fn, Ay, Az, lT, AA, AB, lU, lV, lW, lX, lY, b6 int32
	var lZ, l1, fo, l2, l3, fp, l4, AC, AD, AE, l5, l6, AF, AG, aH, AH int32
	var l7, AI, l8, AJ, AK, fq, l9, ma, fr, d0, AL, Y, fs, mb, mc, ft int32
	var AM, md, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, d1, me, mf int32
	var fu, AY, AZ, aI, A0, mg, A1, mh, A2, A3, bh, mi, mj, d2, mk, O int32
	var ml, mm, fv, A4, mn, mo, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be int32
	var Bf, d3, Bg, fw, d4, mp, aJ, b7, fx, mq, mr, ms, mt, mu, mv, Bh int32
	var Bi, Bj, mw, mx, Bk, Bl, cJ, Bm, my, Bn, mz, Bo, Bp, P, fy, mA int32
	var mB, fz, mC, Bq, Br, cK, mD, Bs, mE, Bt, mF, Bu, Bv, b8, fA, mG int32
	var mH, mI, Bw, Bx, b9, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, By, Bz int32
	var BA, mS, mT, mU, fB, BB, BC, aK, BD, mV, BE, mW, BF, BG, G, mX int32
	var mY, mZ, fC, m0, BH, BI, aL, BJ, m1, BK, m2, BL, BM, fD, m3, m4 int32
	var BN, BO, BP, ca, m5, m6, fE, m7, m8, m9, na, nb, nc, nd, ne, BQ int32
	var BR, BS, nf, ng, BT, BU, cL, BV, nh, BW, ni, BX, BY, cb, fF, fG int32
	var nj, nk, nl, cc, nm, nn, no, np, BZ, B0, B1, nq, nr, ns, nt, B2 int32
	var B3, B4, B5, nu, nv, B6, B7, B8, B9, fH, nw, Ca, Cb, Cc, Cd, nx int32
	var cM, Ce, Cf, Cg, Ch, bi, Ci, ny, nz, Cj, Ck, Cl, nA, nB, nC, cN int32
	var Cm, Cn, aM, Co, nD, Cp, nE, Cq, Cr, ac, nF, nG, Cs, Ct, Cu, Cv int32
	var nH, nI, nJ, nK, nL, Cw, Cx, aN, Cy, nM, Cz, nN, CA, CB, fI, nO int32
	var nP, bj, nQ, fJ, CC, CD, cd, CE, CF, cO, CG, nR, CH, nS, CI, CJ int32
	var ce, fK, nT, nU, nV, cP, nW, nX, nY, nZ, CK, CL, cf, n0, n1, fL int32
	var n2, n3, n4, n5, n6, CM, CN, CO, n7, n8, n9, CP, CQ, aO, d5, fM int32
	var CR, CS, aP, CT, oa, CU, ob, CV, CW, cg, oc, od, cQ, oe, of, CX int32
	var ch, CY, og, oh, oi, oj, ok, ol, CZ, C0, C1, om, on, oo, C2, C3 int32
	var ci, C4, C5, C6, cj, op, oq, or, os, C7, C8, C9, ot, ou, fN, Da int32
	var Db, af, Dc, Dd, De, Df, ov, ow, ox, oy, oz, Dg, Dh, ck, oA, oB int32
	var Di, Dj, Dk, oC, oD, Dl, Dm, aQ, Dn, oE, Do, oF, Dp, Dq, bk, oG int32
	var oH, oI, Dr, Ds, oJ, oK, oL, d6, d7, Dt, Du, cl, Dv, Dw, cR, Dx int32
	var ag, Dy, oM, oN, oO, oP, oQ, Dz, DA, oR, cS, DB, DC, Z, fO, DD int32
	var oS, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, d8, oT, oU, DP int32
	var DQ, cT, fP, oV, oW, oX, DR, cU, oY, oZ, fQ, o0, o1, fR, DS, DT int32
	var ah, o2, o3, o4, o5, fS, DU, DV, DW, DX, o6, o7, o8, o9, pa, DY int32
	var DZ, cm, pb, pc, D0, D1, D2, pd, pe, D3, D4, aR, D5, pf, D6, pg int32
	var D7, D8, bl, ph, pi, pj, D9, Ea, pk, pl, pm, pn, fT, Eb, Ec, aS int32
	var Ed, Ee, aT, Ef, po, Eg, pp, Eh, Ei, fU, pq, pr, fV, ps, Ej, Ek int32
	var pt, El, Em, En, cn, fW, pu, fX, pv, pw, px, co, py, pz, pA, pB int32
	var pC, pD, Eo, Ep, Eq, pE, pF, pG, cV, Er, Es, Et, Eu, bm, Ev, pH int32
	var pI, Ew, Ex, Ey, pJ, pK, fY, fZ, Ez, EA, cW, cp, pL, pM, pN, pO int32
	var EB, EC, ED, pP, pQ, pR, f0, EE, EF, ai, EG, EH, EI, EJ, pS, pT int32
	var pU, pV, EK, y, pW, pX, pY, aj, pZ, p0, EL, EM, p1, EN, EO, EP int32
	var EQ, p2, p3, ER, ES, ET, p4, p5, EU, EV, bn, f1, p6, EW, EX, cq int32
	var cr, p7, p8, p9, qa, qb, qc, EY, EZ, E0, qd, qe, E1, E2, aU, qf int32
	var E3, E4, qg, E5, E6, E7, aV, qh, qi, E8, E9, cs, qj, Fa, Fb, Fc int32
	var qk, ql, qm, qn, qo, Fd, Fe, ct, qp, Ff, Fg, Fh, qq, qr, qs, Fi int32
	var Fj, cu, qt, Fk, Fl, Fm, qu, qv, qw, qx, qy, qz, qA, f2, Fn, qB int32
	var Fo, Fp, qC, qD, qE, cX, Fq, Fr, Fs, Ft, bo, Fu, qF, qG, Fv, Fw int32
	var Fx, qH, qI, qJ, cY, Fy, Fz, FA, FB, bp, FC, qK, qL, FD, FE, FF int32
	var qM, qN, qO, cZ, FG, FH, FI, FJ, bq, FK, qP, qQ, FL, FM, FN, qR int32
	var qS, qT, c0, FO, FP, FQ, FR, br, FS, qU, qV, FT, FU, FV, qW, qX int32
	var qY, c1, FW, FX, FY, FZ, bs, F0, qZ, q0, F1, F2, F3, q1, q2, q3 int32
	var c2, F4, F5, F6, F7, bt, F8, q4, q5, F9, Ga, Gb, q6, q7, q8, c3 int32
	var Gc, Gd, Ge, Gf, bu, Gg, q9, ra, Gh, Gi, Gj, rb, rc, rd, c4, Gk int32
	var Gl, Gm, Gn, bv, Go, re, rf, Gp, Gq, Gr, rg, rh, ri, c5, Gs, Gt int32
	var Gu, Gv, bw, Gw, rj, rk, Gx, Gy, Gz, rl, rm, rn, c6, GA, GB, GC int32
	var GD, bx, GE, ro, rp, GF, GG, GH, rq, rr, rs, c7, GI, GJ, GK, GL int32
	var by, GM, rt, ru, GN, GO, GP, rv, rw, rx, c8, GQ, GR, GS, GT, bz int32
	var GU, ry, rz, GV, GW, GX, rA, rB, rC, c9, GY, GZ, G4, Ha, bA, Hb int32
	var rD, rE, Hc, Hd, He, rF, rG, rH, da, Hf, Hg, Hh, Hi, aW, Hj, Hk int32
	var f3, rI, rJ, rK, Hl, Hm, Hn, rL, rM, rN, db, Ho, Hp, Hq, Hr, bB int32
	var Hs, rO, rP, Ht, Hu, Hv, rQ, rR, rS, dc, Hw, Hx, Hy, Hz, bC, HA int32
	var rT, rU, HB, HC, HD, rV, rW, rX, dd, HE, HF, HG, HH, bD, HI, rY int32
	var rZ, HJ, HK, HL, r0, r1, r2, de, HM, HN, HO, HP, ak, HQ, df, HR int32
	var HS, r3, HT, HU, dg, r4, r5, r6, HV, HW, r7, r8, HX, HY, HZ, r9 int32
	var sa, sb, dh, H0, H1, H2, H3, al, H4, di, H5, H6, sc, H7, H8, dj int32
	var sd, se, sf, H9, Ia, sg, sh, Ib, Ic, Id, si, sj, sk, dk, Ie, If int32
	var Ig, Ih, bE, Ii, sl, sm, Ij, Ik, Il, sn, so, sp, dl, Im, In, Io int32
	var Ip, bF, Iq, sq, sr, Ir, Is, It, ss, st, su, dm, Iu, Iv, Iw, Ix int32
	var bG, Iy, sv, sw, Iz, IA, IB, sx, sy, sz, dn, IC, ID, IE, IF, bH int32
	var IG, sA, sB, IH, II, IJ, sC, sD, sE, do, IK, IL, IM, IN, bI, IO int32
	var sF, sG, IP, IQ, IR, sH, sI, sJ, dp, IS, IT, IU, IV, bJ, IW, sK int32
	var sL, IX, IY, IZ, sM, sN, sO, dq, I0, I1, I2, I3, bK, I4, sP, sQ int32
	var I5, I6, I7, sR, sS, cv, sT, sU, I8, I9, Ja, sV, sW, d9, ea, eb int32
	var ec, sX, sY, sZ, l, s0, s1, s2, s3, f4, f5, ed, s4, dr, ds, s5 int32
	var s6, f6, cw, cx, cy, ee, ef, eg, eh, s7, at, au, av, aw, s8, f7 int32
	var f8, bL, bM, s9, ta, bN, dt, du, dv, tb, cz, aX, aY, aZ, tc, f9 int32
	var ga, gb, td, bO, bP, te, H, I, J, K, ei, ej, h, i, j, k int32
	var tf, bQ, bR, A, B, C, ek, el, em, en, tg, Q, R, S, T, U int32
	var V, th, ti, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, gc, tj, tk int32
	var eo, ep, eq, er, es, dG, dH, dI, gd, ge, gf, gg, tl, a0, n, o int32
	var v, w, x, d, e, f, g, Jb, Jc, Jd, gh, tm, tn, to, gi, gj int32
	var et, aa, a1, a2, eu, a3, a4, a5, a6, a7, a8, ev, tp, tq, ew, ex int32
	var ey, ez, eA, eB, tr, ts, eC, eD, bS, bT, eE, eF, tt, tu, tv, tw int32
	var ab, cA, cB, ax, eG, tx, ty, tz, tA, Je, tB, Jf, Jg, gk, tC, eH int32
	var Jh, tD, tE, Ji, Jj, Jk, Jl, ay, Jm, Jn, tF, gl, gm int32
	var Jo, Jp, Jq, Jr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tP, xW, x4, Ci, Ev, EQ, Fu, FC, FK, FS, F0, F8, Gg, Go, Gw, GE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GM, GU, Hb, Hj, Hs, HA, HI, HQ, H4, Ii, Iq, Iy, IG, IO, IW, I4
	dJ = 0
	tG = m.G0
	b = tG - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	tH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[0])))
	if gn == dJ {
		goto cW
	}
	if gn == l0 {
		gl = b
		gm = dJ
		goto aa
	}
	tI = m.G1
	tJ = m.G6
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m.Env.PyErr_SetString(m, tK, tI+102912)
	a = m.M
	gl = b
	gm = -1
aa:
	m.G0 = gl + 288
	return gm
cW:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gp {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gp + 1
cX:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[0]))) = l0
	dK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1]))) = dK
	az = 1
	if dK == 0 {
		aa = az
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < gr {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = gr + 1
cY:
	gs = m.G1
	gt = m.Env.PyImport_AddModuleRef(m, gs+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[2]))) = gt
	if gt == 0 {
		aa = az
		goto h
	}
	gu = m.G1
	gv = m.Env.PyImport_AddModuleRef(m, gu+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[3]))) = gv
	if gv == 0 {
		aa = az
		goto h
	}
	gw = 0
	eI = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[0])))
	tM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[2])))
	tN = m.Env.PyObject_SetAttrString(m, tL, eI+84169, tM)
	a = m.M
	if tN < gw {
		a1 = gw
		a2 = az
		goto k
	}
	tO = m.G7
	eJ = *(*int32)(unsafe.Add(a, uint32(tO)))
	if eJ&-65536 == 51314688 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(eJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(eJ)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eK + 47568
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK + 46433
	gx = b + 80
	tP = m.Env.PyOS_snprintf(m, gx, int32(200), eK+68343, b+32)
	a = m.M
	eL = 0
	tQ = m.Env.PyErr_WarnEx(m, eL, gx, int32(1))
	a = m.M
	if eL <= tQ {
		goto ab
	}
	dL = 0
	a3 = eL
	a4 = 1
	a5 = dL
	a6 = dL
	a7 = dL
	a8 = dL
s:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ev == 0 {
		goto L
	}
	tp = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < tp {
		goto L
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = tq
	if tq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
L:
	if a3 == 0 {
		eC = b
		eD = a4
		bS = a5
		bT = a6
		eE = a7
		eF = a8
		goto M
	}
	ew = a3
	ex = a4
	ey = a5
	ez = a6
	eA = a7
	eB = a8
cZ:
	tr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < tr {
		eC = b
		eD = ex
		bS = ey
		bT = ez
		eE = eA
		eF = eB
		goto M
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ts
	if ts != 0 {
		eC = b
		eD = ex
		bS = ey
		bT = ez
		eE = eA
		eF = eB
		goto M
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	eC = b
	eD = ex
	bS = ey
	bT = ez
	eE = eA
	eF = eB
M:
	if bS == 0 {
		goto N
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tt {
		goto N
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tu
	if tu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
N:
	if bT == 0 {
		goto O
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tv {
		goto O
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tw
	if tw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
O:
	ab = eC
	cA = eD
	cB = eF
	ax = eE
v:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if eG == 0 {
		goto P
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tx {
		goto P
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = ty
	if ty != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
P:
	if ax == 0 {
		goto Q
	}
	tz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < tz {
		goto Q
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = tA
	if tA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Q:
	Je = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[0])))
	if tB == 0 {
		goto c0
	}
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[1])))
	if cB^1|base.B2i32(Jg == 0) != 0 {
		eH = tB
		goto c1
	}
	gk = m.G1
	Fn9503(m, gk+47563, cA, gk+2801)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[0])))
	if tC == 0 {
		ay = ab
		goto l
	}
	eH = tC
c1:
	Jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[0]))) = 0
	tD = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tD {
		ay = ab
		goto l
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = tE
	if tE != 0 {
		ay = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	ay = ab
l:
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[0])))
	if Jn != 0 {
		goto c2
	}
	tF = -1
c3:
	gl = ay
	gm = tF
	goto aa
k:
	eu = 0
	a3 = a1
	a4 = a2
	a5 = eu
	a6 = eu
	a7 = eu
	a8 = eu
	goto s
h:
	a1 = 0
	a2 = aa
	goto k
ab:
	eM = 0
	tR = m.G1
	gy = m.Env.PyTuple_New(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[4]))) = gy
	if gy == eM {
		a1 = eM
		a2 = az
		goto k
	}
	eN = 0
	gz = m.G1
	gA = m.Env.PyBytes_FromStringAndSize(m, gz+104833, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5]))) = gA
	if gA == eN {
		a1 = eN
		a2 = az
		goto k
	}
	eO = 0
	gB = m.G1
	gC = m.Env.PyUnicode_FromStringAndSize(m, gB+104833, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[6]))) = gC
	if gC == eO {
		a1 = eO
		a2 = az
		goto k
	}
	eP = 0
	L = m.Env.PyBytes_FromStringAndSize(m, eP, int32(7807))
	a = m.M
	if L == eP {
		a1 = eP
		a2 = az
		goto k
	}
	cC = L + 16
	gD = 0
	gE = gD
	eQ = gD
c4:
	tS = m.G1
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(tS+501088+eQ))))
	bU = gE
	dM = tT | 65280
	a9 = eQ + 1
c5:
	if dM&1 == 0 {
		goto c6
	}
	tU = m.G1
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(tU+501088+a9))))
	*(*uint8)(unsafe.Add(a, uint32(cC+bU))) = uint8(tV)
	gF = 1
	dO = bU + gF
	dP = a9 + gF
c7:
	if 7807 <= uint32(dO) {
		goto c8
	}
	if dM&512 == 0 {
		gE = dO
		eQ = dP
		goto c4
	}
	bU = dO
	dM = int32(uint32(dM) >> 1)
	a9 = dP
	goto c5
c8:
	if dP != 5159 {
		goto c9
	}
	eV = 0
	eW = eV
	dQ = eV
	eX = eV
da:
	tZ = m.G1
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ+499536+dQ))))
	gJ = t0 & 127
	gK = 0
	dR = m.Env.PyUnicode_DecodeUTF8(m, cC+eW, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dR
	if dR == gK {
		dS = dR
		goto ac
	}
	if uint32(eX) < 65 {
		dS = dR
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dS = t1
ac:
	if dS != 0 {
		goto db
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	a1 = 0
	a2 = 1
	goto k
c6:
	gG = a9 + 2
	tW = m.G1
	gH = tW + 501088 + a9
	gI = int32(*(*int8)(unsafe.Add(a, uint32(gH))))
	eR = gI & 255
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(gH+1))))
	if gI <= -1 {
		goto dc
	}
	eS = gG
	eT = eR
	dN = cD
ae:
	eU = dN + 3
	if eU == 0 {
		goto dd
	}
	base.MemoryCopy(m, cC+bU, cC+(bU-(eT+dN))+-3, eU)
dd:
	dO = eU + bU
	dP = eS
	goto c7
dc:
	if !(base.I32_extend8_s(cD) < 0) {
		eS = gG
		eT = cD<<2&384 + eR
		dN = cD & 31
		goto ae
	}
	tX = m.G1
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(tX+501088+a9+2))))
	eS = a9 + 3
	eT = cD<<7&16256 + eR
	dN = tY
	goto ae
R:
	et = 0
	a3 = et
	a4 = gi
	a5 = et
	a6 = gj
	a7 = et
	a8 = et
	goto s
af:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a1 = 0
	a2 = to
	goto k
c9:
	Jb = m.G1
	Jc = m.G6
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	m.Env.PyErr_SetString(m, Jd, Jb+67512)
	a = m.M
	gh = 1
	tm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tm {
		gi = gh
		gj = 0
		goto R
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tn
	if tn != 0 {
		gi = gh
		gj = 0
		goto R
	}
	to = gh
	goto af
de:
	eY = gN
	dT = -120
df:
	gP = m.G1
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(gP+500960+dT+120))))
	gQ = t3 & 1023
	gR = m.Env.PyBytes_FromStringAndSize(m, cC+eY, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP+954948+dT+1820))) = gR
	if gR != 0 {
		goto dg
	}
	eZ = 1
	gS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gS {
		gi = eZ
		gj = 0
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gT
	gU = 0
	if gT == gU {
		to = eZ
		goto af
	}
	dG = 0
	dH = eZ
	dI = gU
B:
	gd = dG
	ge = dH
	gf = 0
	gg = dI
ag:
	tl = 0
	a3 = gd
	a4 = ge
	a5 = gf
	a6 = tl
	a7 = tl
	a8 = gg
	goto s
db:
	t2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t2+954948+dQ+288))) = dS
	gN = eW + gJ
	gO = eX + 1
	if gO != 353 {
		eW = gN
		dQ = dQ + 4
		eX = gO
		goto da
	}
	goto de
a:
	a3 = d
	a4 = e
	a5 = f
	a6 = g
	a7 = 0
	a8 = 1
	goto s
e:
	d = v
	e = w
	f = x
	g = 0
	goto a
d:
	v = n
	w = o
	x = 0
	goto e
m:
	n = a0
	o = 1
	goto d
dh:
	gW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	e0 = 288
di:
	am = 1
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4+954948+e0)))
	t6 = m.Env.PyObject_Hash(m, t5)
	a = m.M
	if t6 == -1 {
		aa = am
		goto h
	}
	gY = e0 + 4
	if gY != 1820 {
		e0 = gY
		goto di
	}
	t7 = m.G1
	gZ = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[7]))) = gZ
	if gZ == 0 {
		aa = am
		goto h
	}
	t8 = m.G1
	g0 = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[8]))) = g0
	if g0 == 0 {
		aa = am
		goto h
	}
	t9 = m.G1
	g1 = m.Env.PyLong_FromLongLong(m, int64(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[9]))) = g1
	if g1 == 0 {
		aa = am
		goto h
	}
	ua = m.G1
	g2 = m.Env.PyLong_FromLongLong(m, int64(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[10]))) = g2
	if g2 == 0 {
		aa = am
		goto h
	}
	ub = m.G1
	g3 = m.Env.PyLong_FromLongLong(m, int64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[11]))) = g3
	if g3 == 0 {
		aa = am
		goto h
	}
	uc = m.G1
	g4 = m.Env.PyLong_FromLongLong(m, int64(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[12]))) = g4
	if g4 == 0 {
		aa = am
		goto h
	}
	ud = m.G1
	g5 = m.Env.PyLong_FromLongLong(m, int64(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[13]))) = g5
	if g5 == 0 {
		aa = am
		goto h
	}
	ue = m.G1
	g6 = m.Env.PyLong_FromLongLong(m, int64(9223372036854775807))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[14]))) = g6
	if g6 == 0 {
		aa = am
		goto h
	}
	dU = 0
	uf = m.Env.PyErr_Occurred(m)
	a = m.M
	if uf != 0 {
		a0 = dU
		goto m
	}
	ug = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ug
	g7 = 1
	cE = m.Env.PyTuple_Pack(m, g7, b+16)
	a = m.M
	if cE == 0 {
		goto dj
	}
	g8 = m.G1
	g9 = Fn9482(m, 0, g8+825920, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[15]))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ha {
		hc = g9
		goto dk
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hb
	if hb != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dl:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[15])))
	hc = ui
dk:
	if hc != 0 {
		goto dm
	}
dj:
	uj = m.Env.PyErr_Occurred(m)
	a = m.M
	if uj != 0 {
		n = dU
		o = g7
		goto d
	}
dm:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk != 0 {
		a0 = dU
		goto m
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[16])))
	if um == 0 {
		goto ai
	}
	hd = 0
	e1 = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[0])))
	uo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[17])))
	up = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[18])))
	uq = m.Env.PyObject_SetAttr(m, un, uo, up)
	a = m.M
	if hd <= uq {
		goto ai
	}
	v = 0
	w = 1
	x = hd
	goto e
dg:
	gV = dT + 4
	if gV != 0 {
		eY = eY + gQ
		dT = gV
		goto df
	}
	goto dh
ai:
	e2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e2 == 0 {
		a0 = dU
		goto m
	}
	ur = m.G1
	us = m.Env.PyDict_GetItemString(m, e2, ur+47568)
	a = m.M
	if us != 0 {
		goto dn
	}
	he = 0
	hf = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[0])))
	uu = m.Env.PyDict_SetItemString(m, e2, hf+47568, ut)
	a = m.M
	if uu < he {
		a0 = he
		goto m
	}
dn:
	hg = 0
	uv = Fn9483(m)
	a = m.M
	if uv < hg {
		a0 = hg
		goto m
	}
	hh = 0
	uw = Fn9484(m)
	a = m.M
	if uw < hh {
		a0 = hh
		goto m
	}
	hi = 0
	ux = Fn9485(m)
	a = m.M
	if ux < hi {
		a0 = hi
		goto m
	}
	hj = 0
	uy = Fn9486(m)
	a = m.M
	if uy < hj {
		a0 = hj
		goto m
	}
	hk = 0
	cF = 1
	uz = Fn9487(m)
	a = m.M
	if !(hk <= uz) {
		e3 = 0
		a3 = hk
		a4 = 1
		a5 = e3
		a6 = e3
		a7 = e3
		a8 = cF
		goto s
	}
	e4 = 0
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[19])))
	bV = Fn9488(m, uB, e4, e4)
	a = m.M
	if bV == 0 {
		dG = e4
		dH = 3
		dI = cF
		goto B
	}
	hl = 0
	hm = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[1])))
	uD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[19])))
	uE = m.Env.PyDict_SetItem(m, uC, uD, bV)
	a = m.M
	if hl <= uE {
		goto do
	}
	A = 3
	B = hl
	C = bV
f:
	ek = A
	el = 0
	em = B
	en = C
S:
	tg = 0
	Q = ek
	R = el
	S = em
	T = tg
	U = tg
	V = en
i:
	th = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < th {
		dw = Q
		dx = R
		dy = S
		dz = T
		dA = U
		goto T
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ti
	if ti != 0 {
		dw = Q
		dx = R
		dy = S
		dz = T
		dA = U
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	dw = Q
	dx = R
	dy = S
	dz = T
	dA = U
T:
	if dA == 0 {
		goto dp
	}
	dB = dw
	dC = dx
	dD = dy
	dE = dz
	dF = dA
aj:
	gc = 0
	tj = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tj {
		eo = dB
		ep = dC
		eq = gc
		er = dD
		es = dE
		goto U
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = tk
	if tk != 0 {
		eo = dB
		ep = dC
		eq = gc
		er = dD
		es = dE
		goto U
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	eo = dB
	ep = dC
	eq = gc
	er = dD
	es = dE
U:
	a3 = es
	a4 = eo
	a5 = ep
	a6 = eq
	a7 = er
	a8 = cF
	goto s
dp:
	eo = dw
	ep = dx
	eq = 0
	er = dy
	es = dz
	goto U
do:
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto ak
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ak:
	e5 = 0
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[20])))
	bW = Fn9488(m, uG, e5, e5)
	a = m.M
	if bW == 0 {
		dG = e5
		dH = 4
		dI = cF
		goto B
	}
	hp = 0
	hq = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[1])))
	uI = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[20])))
	uJ = m.Env.PyDict_SetItem(m, uH, uI, bW)
	a = m.M
	if !(hp <= uJ) {
		A = 4
		B = hp
		C = bW
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hr {
		goto al
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hs
	if hs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
al:
	e6 = 0
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[21])))
	bX = Fn9488(m, uL, e6, e6)
	a = m.M
	if bX == 0 {
		dG = e6
		dH = 5
		dI = cF
		goto B
	}
	ht = 0
	hu = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[1])))
	uN = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[21])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, bX)
	a = m.M
	if !(ht <= uO) {
		A = 5
		B = ht
		C = bX
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hv {
		goto am
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hw
	if hw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
am:
	hx = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uP
	uQ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[23])))
	ba = Fn9488(m, uQ, b+80, 1)
	a = m.M
	if ba == 0 {
		n = 0
		o = 6
		goto d
	}
	hy = 6
	uR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[22])))
	bY = Fn9489(m, ba, hz)
	a = m.M
	if bY == 0 {
		bQ = hy
		bR = ba
		goto o
	}
	hA = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	uU = m.Env.PyDict_SetItem(m, uT, hz, bY)
	a = m.M
	if uU < hA {
		at = hy
		au = hA
		av = bY
		aw = ba
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
an:
	hD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hD {
		goto ao
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hE
	if hE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	bb = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uV
	Jo = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = Jo
	uW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = uW
	Jp = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Jp
	Jq = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Jr
	uX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uX
	bZ = Fn9490(m, b+80, 11)
	a = m.M
	if bZ != 0 {
		goto dq
	}
	n = 0
	o = 8
	goto d
o:
	A = bQ
	B = 0
	C = bR
	goto f
b:
	tf = 0
	Q = h
	R = tf
	S = i
	T = tf
	U = j
	V = k
	goto i
C:
	h = 29
	i = ei
	j = ej
	k = c
	goto b
g:
	dB = H
	dC = I
	dD = 0
	dE = J
	dF = K
	goto aj
p:
	te = 0
	H = bO
	I = te
	J = te
	K = bP
	goto g
V:
	td = 0
	dw = f9
	dx = td
	dy = ga
	dz = td
	dA = gb
	goto T
n:
	tc = 0
	Q = aX
	R = tc
	S = aY
	T = tc
	U = W
	V = aZ
	goto i
t:
	aX = 153
	aY = cz
	aZ = D
	goto n
w:
	tb = 0
	Q = dt
	R = tb
	S = tb
	T = du
	U = W
	V = dv
	goto i
q:
	dt = 162
	du = bN
	dv = E
	goto w
ap:
	n = ta
	o = 175
	goto d
r:
	s9 = 0
	d = s9
	e = bL
	f = s9
	g = bM
	goto a
W:
	h = dW
	i = 0
	j = f7
	k = f8
	goto b
j:
	s8 = 0
	Q = at
	R = s8
	S = s8
	T = au
	U = av
	V = aw
	goto i
dq:
	hF = 0
	hG = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	uZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[31])))
	u0 = m.Env.PyDict_SetItem(m, uY, uZ, bZ)
	a = m.M
	if !(hF <= u0) {
		A = 8
		B = hF
		C = bZ
		goto f
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hH {
		goto aq
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hI
	if hI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	hJ = 0
	ad = m.Env.PySet_New(m, hJ)
	a = m.M
	if ad == 0 {
		n = hJ
		o = 24
		goto d
	}
	hK = 0
	hL = 24
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[32])))
	u3 = m.Env.PySet_Add(m, ad, u2)
	a = m.M
	if u3 < hK {
		A = hL
		B = hK
		C = ad
		goto f
	}
	hM = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[33])))
	u6 = m.Env.PySet_Add(m, ad, u5)
	a = m.M
	if u6 < hM {
		cw = hL
		cx = hM
		cy = ad
		goto u
	}
	hN = 0
	hO = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	u8 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[34])))
	u9 = m.Env.PyDict_SetItem(m, u7, u8, ad)
	a = m.M
	if hN <= u9 {
		goto dr
	}
	A = 23
	B = hN
	C = ad
	goto f
D:
	s7 = 0
	Q = ee
	R = s7
	S = ef
	T = eg
	U = s7
	V = eh
	goto i
u:
	ee = cw
	ef = 0
	eg = cx
	eh = cy
	goto D
dr:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = 0
		o = 29
		goto d
	}
	an = 30
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bQ = an
		bR = c
		goto o
	}
	hR = 0
	hS = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[35])))
	vb = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[36])))
	vc = m.Env.PyDict_SetItem(m, p, va, vb)
	a = m.M
	if vc < hR {
		h = an
		i = hR
		j = p
		k = c
		goto b
	}
	hT = 0
	hU = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[37])))
	ve = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[38])))
	vf = m.Env.PyDict_SetItem(m, p, vd, ve)
	a = m.M
	if vf < hT {
		h = an
		i = hT
		j = p
		k = c
		goto b
	}
	hV = 0
	hW = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[39])))
	vh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[40])))
	vi = m.Env.PyDict_SetItem(m, p, vg, vh)
	a = m.M
	if vi < hV {
		h = an
		i = hV
		j = p
		k = c
		goto b
	}
	hX = 0
	hY = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[41])))
	vk = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[42])))
	vl = m.Env.PyDict_SetItem(m, p, vj, vk)
	a = m.M
	if vl < hX {
		h = an
		i = hX
		j = p
		k = c
		goto b
	}
	hZ = 0
	h0 = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[43])))
	vn = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[44])))
	vo = m.Env.PyDict_SetItem(m, p, vm, vn)
	a = m.M
	if vo < hZ {
		h = an
		i = hZ
		j = p
		k = c
		goto b
	}
	h1 = 0
	h2 = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[45])))
	vq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	vr = m.Env.PyDict_SetItem(m, p, vp, vq)
	a = m.M
	if vr < h1 {
		h = an
		i = h1
		j = p
		k = c
		goto b
	}
	h3 = 0
	h4 = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[47])))
	vt = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[48])))
	vu = m.Env.PyDict_SetItem(m, p, vs, vt)
	a = m.M
	if vu < h3 {
		h = an
		i = h3
		j = p
		k = c
		goto b
	}
	h5 = 0
	h6 = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[49])))
	vw = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[50])))
	vx = m.Env.PyDict_SetItem(m, p, vv, vw)
	a = m.M
	if vx < h5 {
		at = an
		au = h5
		av = p
		aw = c
		goto j
	}
	h7 = 0
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[51])))
	vA = m.Env.PyDict_SetItem(m, c, vz, p)
	a = m.M
	if vA < h7 {
		ei = h7
		ej = p
		goto C
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h8 {
		goto as
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h9
	if h9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	ao = 42
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bQ = ao
		bR = c
		goto o
	}
	ia = 0
	ib = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[35])))
	vC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[52])))
	vD = m.Env.PyDict_SetItem(m, q, vB, vC)
	a = m.M
	if vD < ia {
		h = ao
		i = ia
		j = q
		k = c
		goto b
	}
	ic = 0
	id = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[37])))
	vF = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[53])))
	vG = m.Env.PyDict_SetItem(m, q, vE, vF)
	a = m.M
	if vG < ic {
		h = ao
		i = ic
		j = q
		k = c
		goto b
	}
	ie = 0
	ig = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[39])))
	vI = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[53])))
	vJ = m.Env.PyDict_SetItem(m, q, vH, vI)
	a = m.M
	if vJ < ie {
		h = ao
		i = ie
		j = q
		k = c
		goto b
	}
	ih = 0
	ii = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[41])))
	vL = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[53])))
	vM = m.Env.PyDict_SetItem(m, q, vK, vL)
	a = m.M
	if vM < ih {
		h = ao
		i = ih
		j = q
		k = c
		goto b
	}
	ij = 0
	ik = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[43])))
	vO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[54])))
	vP = m.Env.PyDict_SetItem(m, q, vN, vO)
	a = m.M
	if vP < ij {
		h = ao
		i = ij
		j = q
		k = c
		goto b
	}
	il = 0
	im = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[45])))
	vR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[54])))
	vS = m.Env.PyDict_SetItem(m, q, vQ, vR)
	a = m.M
	if vS < il {
		h = ao
		i = il
		j = q
		k = c
		goto b
	}
	in = 0
	io = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[47])))
	vU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[48])))
	vV = m.Env.PyDict_SetItem(m, q, vT, vU)
	a = m.M
	if vV < in {
		h = ao
		i = in
		j = q
		k = c
		goto b
	}
	ip = 0
	iq = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[49])))
	vX = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[50])))
	vY = m.Env.PyDict_SetItem(m, q, vW, vX)
	a = m.M
	if vY < ip {
		at = ao
		au = ip
		av = q
		aw = c
		goto j
	}
	ir = 0
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[55])))
	v1 = m.Env.PyDict_SetItem(m, c, v0, q)
	a = m.M
	if v1 < ir {
		ei = ir
		ej = q
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < is {
		goto at
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = it
	if it != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	ap = 52
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		bQ = ap
		bR = c
		goto o
	}
	iu = 0
	iv = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[35])))
	v3 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[56])))
	v4 = m.Env.PyDict_SetItem(m, r, v2, v3)
	a = m.M
	if v4 < iu {
		h = ap
		i = iu
		j = r
		k = c
		goto b
	}
	iw = 0
	ix = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[37])))
	v6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[57])))
	v7 = m.Env.PyDict_SetItem(m, r, v5, v6)
	a = m.M
	if v7 < iw {
		h = ap
		i = iw
		j = r
		k = c
		goto b
	}
	iy = 0
	iz = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[39])))
	v9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[58])))
	wa = m.Env.PyDict_SetItem(m, r, v8, v9)
	a = m.M
	if wa < iy {
		h = ap
		i = iy
		j = r
		k = c
		goto b
	}
	iA = 0
	iB = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[41])))
	wc = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[58])))
	wd = m.Env.PyDict_SetItem(m, r, wb, wc)
	a = m.M
	if wd < iA {
		h = ap
		i = iA
		j = r
		k = c
		goto b
	}
	iC = 0
	iD = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[43])))
	wf = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[59])))
	wg = m.Env.PyDict_SetItem(m, r, we, wf)
	a = m.M
	if wg < iC {
		h = ap
		i = iC
		j = r
		k = c
		goto b
	}
	iE = 0
	iF = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[45])))
	wi = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[59])))
	wj = m.Env.PyDict_SetItem(m, r, wh, wi)
	a = m.M
	if wj < iE {
		h = ap
		i = iE
		j = r
		k = c
		goto b
	}
	iG = 0
	iH = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[47])))
	wl = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[60])))
	wm = m.Env.PyDict_SetItem(m, r, wk, wl)
	a = m.M
	if wm < iG {
		h = ap
		i = iG
		j = r
		k = c
		goto b
	}
	iI = 0
	iJ = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[49])))
	wo = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[50])))
	wp = m.Env.PyDict_SetItem(m, r, wn, wo)
	a = m.M
	if wp < iI {
		at = ap
		au = iI
		av = r
		aw = c
		goto j
	}
	iK = 0
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[61])))
	ws = m.Env.PyDict_SetItem(m, c, wr, r)
	a = m.M
	if ws < iK {
		ei = iK
		ej = r
		goto C
	}
	iL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iL {
		goto au
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iM
	if iM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	aq = 80
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		bQ = aq
		bR = c
		goto o
	}
	iN = 0
	iO = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[35])))
	wu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[36])))
	wv = m.Env.PyDict_SetItem(m, s, wt, wu)
	a = m.M
	if wv < iN {
		h = aq
		i = iN
		j = s
		k = c
		goto b
	}
	iP = 0
	iQ = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[37])))
	wx = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[38])))
	wy = m.Env.PyDict_SetItem(m, s, ww, wx)
	a = m.M
	if wy < iP {
		h = aq
		i = iP
		j = s
		k = c
		goto b
	}
	iR = 0
	iS = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[39])))
	wA = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[40])))
	wB = m.Env.PyDict_SetItem(m, s, wz, wA)
	a = m.M
	if wB < iR {
		h = aq
		i = iR
		j = s
		k = c
		goto b
	}
	iT = 0
	iU = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[41])))
	wD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[42])))
	wE = m.Env.PyDict_SetItem(m, s, wC, wD)
	a = m.M
	if wE < iT {
		h = aq
		i = iT
		j = s
		k = c
		goto b
	}
	iV = 0
	iW = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[43])))
	wG = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[44])))
	wH = m.Env.PyDict_SetItem(m, s, wF, wG)
	a = m.M
	if wH < iV {
		h = aq
		i = iV
		j = s
		k = c
		goto b
	}
	iX = 0
	iY = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[45])))
	wJ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[46])))
	wK = m.Env.PyDict_SetItem(m, s, wI, wJ)
	a = m.M
	if wK < iX {
		h = aq
		i = iX
		j = s
		k = c
		goto b
	}
	iZ = 0
	i0 = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47])))
	wM = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[48])))
	wN = m.Env.PyDict_SetItem(m, s, wL, wM)
	a = m.M
	if wN < iZ {
		h = aq
		i = iZ
		j = s
		k = c
		goto b
	}
	i1 = 0
	i2 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[49])))
	wP = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[50])))
	wQ = m.Env.PyDict_SetItem(m, s, wO, wP)
	a = m.M
	if wQ < i1 {
		at = aq
		au = i1
		av = s
		aw = c
		goto j
	}
	i3 = 0
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[62])))
	wT = m.Env.PyDict_SetItem(m, c, wS, s)
	a = m.M
	if wT < i3 {
		ei = i3
		ej = s
		goto C
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i4 {
		goto av
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i5
	if i5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	ar = 92
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bQ = ar
		bR = c
		goto o
	}
	i6 = 0
	i7 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[35])))
	wV = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[56])))
	wW = m.Env.PyDict_SetItem(m, t, wU, wV)
	a = m.M
	if wW < i6 {
		h = ar
		i = i6
		j = t
		k = c
		goto b
	}
	i8 = 0
	i9 = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[37])))
	wY = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[57])))
	wZ = m.Env.PyDict_SetItem(m, t, wX, wY)
	a = m.M
	if wZ < i8 {
		h = ar
		i = i8
		j = t
		k = c
		goto b
	}
	ja = 0
	jb = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[39])))
	w1 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[58])))
	w2 = m.Env.PyDict_SetItem(m, t, w0, w1)
	a = m.M
	if w2 < ja {
		h = ar
		i = ja
		j = t
		k = c
		goto b
	}
	jc = 0
	jd = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[41])))
	w4 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[58])))
	w5 = m.Env.PyDict_SetItem(m, t, w3, w4)
	a = m.M
	if w5 < jc {
		h = ar
		i = jc
		j = t
		k = c
		goto b
	}
	je = 0
	jf = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[43])))
	w7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[59])))
	w8 = m.Env.PyDict_SetItem(m, t, w6, w7)
	a = m.M
	if w8 < je {
		h = ar
		i = je
		j = t
		k = c
		goto b
	}
	jg = 0
	jh = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[45])))
	xa = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[59])))
	xb = m.Env.PyDict_SetItem(m, t, w9, xa)
	a = m.M
	if xb < jg {
		h = ar
		i = jg
		j = t
		k = c
		goto b
	}
	ji = 0
	jj = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[47])))
	xd = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[60])))
	xe = m.Env.PyDict_SetItem(m, t, xc, xd)
	a = m.M
	if xe < ji {
		h = ar
		i = ji
		j = t
		k = c
		goto b
	}
	jk = 0
	jl = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[49])))
	xg = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[50])))
	xh = m.Env.PyDict_SetItem(m, t, xf, xg)
	a = m.M
	if xh < jk {
		at = ar
		au = jk
		av = t
		aw = c
		goto j
	}
	jm = 0
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[63])))
	xk = m.Env.PyDict_SetItem(m, c, xj, t)
	a = m.M
	if !(jm <= xk) {
		at = 29
		au = jm
		av = t
		aw = c
		goto j
	}
	jn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jn {
		goto aw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jo
	if jo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	jp = 0
	jq = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	xm = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[64])))
	xn = m.Env.PyDict_SetItem(m, xl, xm, c)
	a = m.M
	if !(jp <= xn) {
		A = 28
		B = jp
		C = c
		goto f
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jr {
		goto ax
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	if js != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[19])))
	aA = Fn9491(m, xp)
	a = m.M
	if aA == 0 {
		n = 0
		o = 104
		goto d
	}
	xq = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[65])))
	xr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(xr)+72))
	if ju == 0 {
		goto ds
	}
	xs = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, aA, jt)
	a = m.M
	bc = xs
dt:
	if bc != 0 {
		goto du
	}
	A = 104
	B = 0
	C = aA
	goto f
ds:
	xt = m.Env.PyObject_GetAttr(m, aA, jt)
	a = m.M
	bc = xt
	goto dt
du:
	jv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jv {
		goto ay
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jw
	if jw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	jx = 0
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[61])))
	jy = Fn9492(m, bc, xv)
	a = m.M
	if !(jx <= jy) {
		H = 104
		I = 0
		J = jx
		K = bc
		goto g
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jz {
		goto az
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jA
	if jA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
az:
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[64])))
	z = Fn9491(m, xx)
	a = m.M
	if jy == 0 {
		goto dv
	}
	if z != 0 {
		goto dw
	}
	n = 0
	o = 105
	goto d
x:
	cG = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[66])))
	xT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[67])))
	xU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	xV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[68])))
	bd = Fn9494(m, cG+825440, xS, xT, xU, xV)
	a = m.M
	if bd != 0 {
		goto dx
	}
	n = 0
	o = 109
	goto d
aA:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	goto x
dv:
	if z != 0 {
		goto dy
	}
	n = 0
	o = 107
	goto d
dw:
	jB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	xy = m.G11
	xz = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[63])))
	if jB == xy {
		goto dz
	}
	xA = m.G33
	if jB != xA {
		goto dA
	}
dz:
	xB = Fn9493(m, z, jC)
	a = m.M
	aB = xB
dB:
	if aB != 0 {
		goto dC
	}
	bO = 105
	bP = z
	goto p
dA:
	xC = m.Env.PyObject_GetItem(m, z, jC)
	a = m.M
	aB = xC
	goto dB
dC:
	jD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jD {
		goto aB
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jE
	if jE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	jF = 105
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[64])))
	b0 = Fn9491(m, xE)
	a = m.M
	if b0 == 0 {
		jG = 0
		ek = jF
		el = jG
		em = jG
		en = aB
		goto S
	}
	jH = 0
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[69])))
	xH = m.Env.PyObject_SetItem(m, b0, xG, aB)
	a = m.M
	if !(jH <= xH) {
		jI = 0
		Q = jF
		R = jI
		S = jI
		T = jH
		U = b0
		V = aB
		goto i
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jJ {
		goto aC
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jK
	if jK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aC:
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jL {
		goto x
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jM
	if jM == 0 {
		jY = aB
		goto aA
	}
	goto x
dy:
	jN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	xI = m.G11
	xJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[62])))
	if jN == xI {
		goto dD
	}
	xK = m.G33
	if jN != xK {
		goto dE
	}
dD:
	xL = Fn9493(m, z, jO)
	a = m.M
	aC = xL
dF:
	if aC != 0 {
		goto dG
	}
	jP = 0
	ek = 107
	el = jP
	em = jP
	en = z
	goto S
dE:
	xM = m.Env.PyObject_GetItem(m, z, jO)
	a = m.M
	aC = xM
	goto dF
dG:
	jQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jQ {
		goto aD
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jR
	if jR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[64])))
	b1 = Fn9491(m, xO)
	a = m.M
	if b1 == 0 {
		jS = 0
		H = 107
		I = jS
		J = jS
		K = aC
		goto g
	}
	jT = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[69])))
	xR = m.Env.PyObject_SetItem(m, b1, xQ, aC)
	a = m.M
	if !(jT <= xR) {
		h = 107
		i = jT
		j = aC
		k = b1
		goto b
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jU {
		goto aE
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jV
	if jV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aE:
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto x
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto x
	}
	jY = aC
	goto aA
dx:
	xW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	jZ = 0
	j0 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	xY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[66])))
	xZ = m.Env.PyDict_SetItem(m, xX, xY, bd)
	a = m.M
	if !(jZ <= xZ) {
		H = 109
		I = 0
		J = jZ
		K = bd
		goto g
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j1 {
		goto aF
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j2
	if j2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aF:
	cH = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[70])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[67])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[71])))
	be = Fn9494(m, cH+825456, x0, x1, x2, x3)
	a = m.M
	if be == 0 {
		n = 0
		o = 114
		goto d
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	j3 = 0
	j4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	x6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[70])))
	x7 = m.Env.PyDict_SetItem(m, x5, x6, be)
	a = m.M
	if !(j3 <= x7) {
		H = 114
		I = 0
		J = j3
		K = be
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j5 {
		goto aG
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j6
	if j6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aG:
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[70])))
	e7 = Fn9491(m, x9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	j7 = 1
	j8 = 138
	if e7 == 0 {
		ab = b
		cA = j8
		cB = j7
		ax = 0
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = Fn9495(m, e7, b+84, -2147483648)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < j9 {
		goto aH
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ka
	if ka != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
aH:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	if cI == e9 {
		ab = b
		cA = j8
		cB = j7
		ax = e9
		goto v
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kb {
		goto aI
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kc
	if kc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aI:
	ya = m.G5
	yb = m.G9
	yc = m.G10
	if cI == ya {
		goto dH
	}
	aD = yb
dI:
	kd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kd + 1
dJ:
	ke = 0
	kf = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	ye = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[72])))
	yf = m.Env.PyDict_SetItem(m, yd, ye, aD)
	a = m.M
	if ke <= yf {
		goto dK
	}
	H = 138
	I = 0
	J = ke
	K = aD
	goto g
dH:
	aD = yc
	goto dI
dK:
	kg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kg {
		goto aJ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kh
	if kh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	ki = 0
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[72])))
	ae = Fn9491(m, yh)
	a = m.M
	if ae == 0 {
		n = ki
		o = 140
		goto d
	}
	yi = m.G9
	if ae == yi {
		goto aK
	}
	yj = m.G10
	if ae == yj {
		goto aK
	}
	yk = m.G5
	if ae != yk {
		goto dL
	}
aK:
	yl = m.G9
	kl = base.B2i32(ae == yl)
dM:
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto aL
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	if kl == 0 {
		goto E
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[64])))
	W = Fn9491(m, yn)
	a = m.M
	if W != 0 {
		goto dN
	}
	n = ki
	o = 141
	goto d
dL:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if kj <= kk {
		kl = kk
		goto dM
	}
	f9 = 140
	ga = kj
	gb = ae
	goto V
E:
	fd = 0
	fe = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	zG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[73])))
	zH = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[74])))
	zI = m.Env.PyDict_SetItem(m, zF, zG, zH)
	a = m.M
	if fd <= zI {
		goto dO
	}
	n = fd
	o = 172
	goto d
dN:
	ko = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ko
	kp = 0
	if ko == 0 {
		H = 143
		I = 0
		J = kp
		K = W
		goto g
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		H = 144
		I = 0
		J = kp
		K = W
		goto g
	}
	kq = 0
	bf = 144
	kr = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[35])))
	yp = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[75])))
	yq = m.Env.PyDict_SetItem(m, u, yo, yp)
	a = m.M
	if yq < kq {
		aX = bf
		aY = kq
		aZ = u
		goto n
	}
	ks = 0
	kt = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[37])))
	ys = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[75])))
	yt = m.Env.PyDict_SetItem(m, u, yr, ys)
	a = m.M
	if yt < ks {
		aX = bf
		aY = ks
		aZ = u
		goto n
	}
	ku = 0
	kv = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[39])))
	yv = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[76])))
	yw = m.Env.PyDict_SetItem(m, u, yu, yv)
	a = m.M
	if yw < ku {
		aX = bf
		aY = ku
		aZ = u
		goto n
	}
	kw = 0
	kx = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[41])))
	yy = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[76])))
	yz = m.Env.PyDict_SetItem(m, u, yx, yy)
	a = m.M
	if yz < kw {
		aX = bf
		aY = kw
		aZ = u
		goto n
	}
	ky = 0
	kz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[43])))
	yB = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[77])))
	yC = m.Env.PyDict_SetItem(m, u, yA, yB)
	a = m.M
	if yC < ky {
		aX = bf
		aY = ky
		aZ = u
		goto n
	}
	kA = 0
	kB = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[47])))
	yE = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[78])))
	yF = m.Env.PyDict_SetItem(m, u, yD, yE)
	a = m.M
	if yF < kA {
		aX = bf
		aY = kA
		aZ = u
		goto n
	}
	kC = 0
	kD = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[49])))
	yH = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[79])))
	yI = m.Env.PyDict_SetItem(m, u, yG, yH)
	a = m.M
	if yI < kC {
		dt = bf
		du = kC
		dv = u
		goto w
	}
	yJ = m.G1
	kE = 0
	fa = 143
	yK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yL = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[80])))
	yM = m.Env.PyDict_SetItem(m, yK, yL, u)
	a = m.M
	if yM < kE {
		aX = fa
		aY = kE
		aZ = u
		goto n
	}
	kF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		bO = 153
		bP = W
		goto p
	}
	kH = 0
	kI = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[35])))
	yO = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[81])))
	yP = m.Env.PyDict_SetItem(m, D, yN, yO)
	a = m.M
	if yP < kH {
		cz = kH
		goto t
	}
	kJ = 0
	kK = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[37])))
	yR = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[81])))
	yS = m.Env.PyDict_SetItem(m, D, yQ, yR)
	a = m.M
	if yS < kJ {
		cz = kJ
		goto t
	}
	kL = 0
	kM = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[39])))
	yU = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[82])))
	yV = m.Env.PyDict_SetItem(m, D, yT, yU)
	a = m.M
	if yV < kL {
		cz = kL
		goto t
	}
	kN = 0
	kO = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[41])))
	yX = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[82])))
	yY = m.Env.PyDict_SetItem(m, D, yW, yX)
	a = m.M
	if yY < kN {
		cz = kN
		goto t
	}
	kP = 0
	kQ = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[43])))
	y0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[83])))
	y1 = m.Env.PyDict_SetItem(m, D, yZ, y0)
	a = m.M
	if y1 < kP {
		cz = kP
		goto t
	}
	kR = 0
	kS = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[47])))
	y3 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[84])))
	y4 = m.Env.PyDict_SetItem(m, D, y2, y3)
	a = m.M
	if y4 < kR {
		cz = kR
		goto t
	}
	kT = 0
	kU = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[49])))
	y6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[79])))
	y7 = m.Env.PyDict_SetItem(m, D, y5, y6)
	a = m.M
	if !(kT <= y7) {
		dt = 153
		du = kT
		dv = D
		goto w
	}
	y8 = m.G1
	kV = 0
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	za = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[85])))
	zb = m.Env.PyDict_SetItem(m, y9, za, D)
	a = m.M
	if zb < kV {
		dt = fa
		du = kV
		dv = D
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kW {
		goto aN
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kX
	if kX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = 162
		bP = W
		goto p
	}
	kY = 0
	kZ = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[35])))
	zd = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[86])))
	ze = m.Env.PyDict_SetItem(m, E, zc, zd)
	a = m.M
	if ze < kY {
		bN = kY
		goto q
	}
	k0 = 0
	k1 = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[37])))
	zg = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[86])))
	zh = m.Env.PyDict_SetItem(m, E, zf, zg)
	a = m.M
	if zh < k0 {
		bN = k0
		goto q
	}
	k2 = 0
	k3 = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[39])))
	zj = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[87])))
	zk = m.Env.PyDict_SetItem(m, E, zi, zj)
	a = m.M
	if zk < k2 {
		bN = k2
		goto q
	}
	k4 = 0
	k5 = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[41])))
	zm = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[87])))
	zn = m.Env.PyDict_SetItem(m, E, zl, zm)
	a = m.M
	if zn < k4 {
		bN = k4
		goto q
	}
	k6 = 0
	k7 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[43])))
	zp = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[88])))
	zq = m.Env.PyDict_SetItem(m, E, zo, zp)
	a = m.M
	if zq < k6 {
		bN = k6
		goto q
	}
	k8 = 0
	k9 = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[47])))
	zs = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[84])))
	zt = m.Env.PyDict_SetItem(m, E, zr, zs)
	a = m.M
	if zt < k8 {
		bN = k8
		goto q
	}
	la = 0
	lb = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[49])))
	zv = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[79])))
	zw = m.Env.PyDict_SetItem(m, E, zu, zv)
	a = m.M
	if zw < la {
		bN = la
		goto q
	}
	zx = m.G1
	lc = 0
	zy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	zz = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[89])))
	zA = m.Env.PyDict_SetItem(m, zy, zz, E)
	a = m.M
	if zA < lc {
		dt = fa
		du = lc
		dv = E
		goto w
	}
	ld = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ld {
		goto aO
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = le
	if le != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b2 = m.Env.PyNumber_InPlaceOr(m, W, zB)
	a = m.M
	if b2 == 0 {
		bO = 141
		bP = W
		goto p
	}
	lf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lf {
		goto aP
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lg
	if lg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lh = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lh {
		goto aQ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = li
	if li != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aQ:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fc
	lj = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[1])))
	zD = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[64])))
	zE = m.Env.PyDict_SetItem(m, zC, zD, b2)
	a = m.M
	if !(fc <= zE) {
		A = 141
		B = fc
		C = b2
		goto f
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lk {
		goto E
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ll
	if ll != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto E
dO:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[20])))
	aE = Fn9491(m, zK)
	a = m.M
	if aE == 0 {
		ta = fd
		goto ap
	}
	zL = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[90])))
	zM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(zM)+72))
	if ln == 0 {
		goto dP
	}
	zN = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aE, lm)
	a = m.M
	as = zN
dQ:
	if as != 0 {
		goto dR
	}
	bO = 175
	bP = aE
	goto p
dP:
	zO = m.Env.PyObject_GetAttr(m, aE, lm)
	a = m.M
	as = zO
	goto dQ
dR:
	lo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lo {
		goto aR
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lp
	if lp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	lq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lq {
		lr = as
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lq + 1
	zP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lr = zP
dS:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[91])))
	b3 = m.Env.PyObject_VectorcallMethod(m, zR, b+80, int32(-2147483647), dV)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9480(m, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	ls = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ls {
		goto aS
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lt
	if lt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	if b3 == 0 {
		ta = dV
		goto ap
	}
	ff = 0
	b4 = Fn9496(m, b3, ff, ff)
	a = m.M
	if b4 == 0 {
		A = 175
		B = ff
		C = b3
		goto f
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lu {
		goto aT
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lv
	if lv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aT:
	lw = 0
	lx = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[1])))
	zU = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[92])))
	zV = m.Env.PyDict_SetItem(m, zT, zU, b4)
	a = m.M
	if !(lw <= zV) {
		v = b4
		w = 175
		x = lw
		goto e
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ly {
		goto aU
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lz
	if lz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aU:
	lA = 176
	fg = 0
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[20])))
	aF = Fn9491(m, zX)
	a = m.M
	if aF == fg {
		bL = lA
		bM = fg
		goto r
	}
	zY = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[93])))
	zZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if lC == 0 {
		goto dT
	}
	z0 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, aF, lB)
	a = m.M
	bg = z0
dU:
	if bg != 0 {
		goto dV
	}
	d = aF
	e = lA
	f = 0
	g = fg
	goto a
dT:
	z1 = m.Env.PyObject_GetAttr(m, aF, lB)
	a = m.M
	bg = z1
	goto dU
dV:
	lD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lD {
		goto aV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lE
	if lE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	b5 = 0
	dW = 176
	N = Fn9496(m, bg, b5, b5)
	a = m.M
	if N == b5 {
		f7 = b5
		f8 = bg
		goto W
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto aW
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aW:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	z2 = m.G27
	if fh != z2 {
		goto dW
	}
	lH = *(*int32)(unsafe.Add(a, uint32(N)))
	if lH <= 1073741823 {
		goto dX
	}
	F = N
X:
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[20])))
	aG = Fn9491(m, Ag)
	a = m.M
	if aG == 0 {
		f7 = b5
		f8 = F
		goto W
	}
	Ah = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[93])))
	Ai = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if lL == 0 {
		goto dY
	}
	Aj = m.T0[lL].(func(*base.Module, int32, int32) int32)(m, aG, lK)
	a = m.M
	fj = Aj
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fj
	if fj == 0 {
		at = dW
		au = aG
		av = b5
		aw = F
		goto j
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lM {
		goto aX
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lN
	if lN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	fk = 0
	Al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = Fn9496(m, Al, 1, fk)
	a = m.M
	if X == fk {
		f7 = fk
		f8 = F
		goto W
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lO = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lO {
		goto aY
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lP
	if lP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Am = m.G27
	if fm != Am {
		goto d0
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = lQ + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
d2:
	lR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lR {
		goto aZ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lS
	if lS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fn
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Az
	lT = *(*int32)(unsafe.Add(a, uint32(fn)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	AA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	AB = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	lU = 25
	lV = 31
	lW = 2
	lX = 7
	lY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	b6 = Fn9497(m, b+80, 3, AA+AB+1, lT<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lT)>>(uint(lW)%32))&lX|(lY<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lY)>>(uint(lW)%32))&lX))
	a = m.M
	if b6 == 0 {
		bQ = dW
		bR = F
		goto o
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lZ {
		goto a0
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	if l1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < l2 {
		goto a1
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = l3
	if l3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
a1:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fp
	l4 = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	AD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[95])))
	AE = m.Env.PyDict_SetItem(m, AC, AD, b6)
	a = m.M
	if fp <= AE {
		goto d3
	}
	v = b6
	w = 176
	x = fp
	goto e
a2:
	if 1073741823 < fi {
		F = dY
		goto X
	}
	lJ = fi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lJ
	if lJ != 0 {
		F = dY
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = dY
	goto X
dW:
	z3 = m.G28
	if fh != z3 {
		goto d4
	}
	z4 = m.G28
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+44))
	z6 = m.T0[z5].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	dX = z6
a3:
	if dX != 0 {
		goto d5
	}
	n = N
	o = 176
	goto d
dX:
	lI = lH + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = lI
	fi = lI
	dY = N
	goto a2
d4:
	z7 = m.G29
	if fh == z7 {
		z8 = m.G29
		z9 = *(*int32)(unsafe.Add(a, uint32(z8)+44))
		Aa = m.T0[z9].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		dX = Aa
		goto a3
	}
	Ab = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[6])))
	Ad = m.Env.PyObject_Format(m, N, Ac)
	a = m.M
	dX = Ad
	goto a3
d5:
	Ae = *(*int32)(unsafe.Add(a, uint32(N)))
	fi = Ae
	dY = dX
	goto a2
dY:
	Ak = m.Env.PyObject_GetAttr(m, aG, lK)
	a = m.M
	fj = Ak
	goto dZ
d0:
	An = m.G28
	if fm != An {
		goto d6
	}
	Ao = m.G28
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+44))
	Aq = m.T0[Ap].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	dZ = Aq
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ == 0 {
		cw = dW
		cx = X
		cy = F
		goto u
	}
	goto d2
d6:
	Ar = m.G29
	if fm == Ar {
		As = m.G29
		At = *(*int32)(unsafe.Add(a, uint32(As)+44))
		Au = m.T0[At].(func(*base.Module, int32) int32)(m, X)
		a = m.M
		dZ = Au
		goto a4
	}
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[6])))
	Ax = m.Env.PyObject_Format(m, X, Aw)
	a = m.M
	dZ = Ax
	goto a4
d3:
	l5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < l5 {
		goto a5
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = l6
	if l6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a5:
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[20])))
	aH = Fn9491(m, AG)
	a = m.M
	if aH == 0 {
		n = 0
		o = 177
		goto d
	}
	AH = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[93])))
	AI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if l8 == 0 {
		goto d7
	}
	AJ = m.T0[l8].(func(*base.Module, int32, int32) int32)(m, aH, l7)
	a = m.M
	fq = AJ
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fq
	if fq == 0 {
		s6 = aH
		goto a6
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < l9 {
		goto a7
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ma
	if ma != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a7:
	fr = 177
	d0 = 0
	AL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = Fn9496(m, AL, d0, d0)
	a = m.M
	if Y == d0 {
		dr = fr
		ds = d0
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mb = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < mb {
		goto a8
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = mc
	if mc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	AM = m.G27
	if ft != AM {
		goto d9
	}
	md = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < md {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = md + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
eb:
	me = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < me {
		goto a9
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mf
	if mf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a9:
	fu = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[20])))
	aI = Fn9491(m, AZ)
	a = m.M
	if aI == fu {
		bL = fr
		bM = fu
		goto r
	}
	A0 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[93])))
	A1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(A1)+72))
	if mh == 0 {
		goto ec
	}
	A2 = m.T0[mh].(func(*base.Module, int32, int32) int32)(m, aI, mg)
	a = m.M
	bh = A2
ed:
	if bh != 0 {
		goto ee
	}
	d = aI
	e = fr
	f = 0
	g = fu
	goto a
d7:
	AK = m.Env.PyObject_GetAttr(m, aH, l7)
	a = m.M
	fq = AK
	goto d8
a6:
	f6 = 0
	ew = s6
	ex = 177
	ey = f6
	ez = f6
	eA = f6
	eB = 1
	goto cZ
y:
	s5 = 0
	d = s5
	e = dr
	f = s5
	g = ds
	goto a
d9:
	AN = m.G28
	if ft != AN {
		goto ef
	}
	AO = m.G28
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+44))
	AQ = m.T0[AP].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	d1 = AQ
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	if d1 == 0 {
		s6 = Y
		goto a6
	}
	goto eb
ef:
	AR = m.G29
	if ft == AR {
		AS = m.G29
		AT = *(*int32)(unsafe.Add(a, uint32(AS)+44))
		AU = m.T0[AT].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		d1 = AU
		goto ba
	}
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[6])))
	AX = m.Env.PyObject_Format(m, Y, AW)
	a = m.M
	d1 = AX
	goto ba
ec:
	A3 = m.Env.PyObject_GetAttr(m, aI, mg)
	a = m.M
	bh = A3
	goto ed
ee:
	mi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mi {
		goto bb
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mj
	if mj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	d2 = 0
	mk = 177
	O = Fn9496(m, bh, 1, d2)
	a = m.M
	if O == d2 {
		cw = mk
		cx = d2
		cy = bh
		goto u
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ml {
		goto bc
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mm
	if mm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bc:
	fv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A4 = m.G27
	if fv != A4 {
		goto eg
	}
	mn = *(*int32)(unsafe.Add(a, uint32(O)))
	if mn <= 1073741823 {
		goto eh
	}
	aJ = O
Y:
	b7 = Fn9498(m, b+76, aJ)
	a = m.M
	if b7 == 0 {
		cw = mk
		cx = d2
		cy = aJ
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mq = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mq {
		goto bd
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mr
	if mr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bd:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mt {
		goto be
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mu
	if mu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	mv = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	Bi = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[96])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, b7)
	a = m.M
	if 0 <= Bj {
		goto ei
	}
	gd = b7
	ge = 177
	gf = ms
	gg = 1
	goto ag
bf:
	if 1073741823 < fw {
		aJ = d4
		goto Y
	}
	mp = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mp
	if mp != 0 {
		aJ = d4
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aJ = d4
	goto Y
eg:
	A5 = m.G28
	if fv != A5 {
		goto ej
	}
	A6 = m.G28
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+44))
	A8 = m.T0[A7].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	d3 = A8
bg:
	if d3 != 0 {
		goto ek
	}
	dG = O
	dH = 177
	dI = 1
	goto B
eh:
	mo = mn + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = mo
	fw = mo
	d4 = O
	goto bf
ej:
	A9 = m.G29
	if fv == A9 {
		Ba = m.G29
		Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+44))
		Bc = m.T0[Bb].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		d3 = Bc
		goto bg
	}
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[6])))
	Bf = m.Env.PyObject_Format(m, O, Be)
	a = m.M
	d3 = Bf
	goto bg
ek:
	Bg = *(*int32)(unsafe.Add(a, uint32(O)))
	fw = Bg
	d4 = d3
	goto bf
ei:
	mw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mw {
		goto bh
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mx
	if mx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bh:
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[19])))
	cJ = Fn9491(m, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	if cJ == 0 {
		ab = b
		cA = 178
		cB = 1
		ax = 0
		goto v
	}
	Bm = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[97])))
	Bn = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(Bn)+72))
	if mz == 0 {
		goto el
	}
	Bo = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, cJ, my)
	a = m.M
	P = Bo
em:
	if P != 0 {
		goto en
	}
	n = 0
	o = 178
	goto d
el:
	Bp = m.Env.PyObject_GetAttr(m, cJ, my)
	a = m.M
	P = Bp
	goto em
en:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mA {
		goto bi
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mB
	if mB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bi:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fz
	mC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mC {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mC + 1
eo:
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[20])))
	cK = Fn9491(m, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	mD = 178
	if cK == 0 {
		f4 = mD
		f5 = fz
		ed = P
		goto Z
	}
	Bs = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[98])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(Bt)+72))
	if mF == 0 {
		goto ep
	}
	Bu = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, cK, mE)
	a = m.M
	b8 = Bu
eq:
	if b8 == 0 {
		f4 = mD
		f5 = fz
		ed = P
		goto Z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mG {
		goto bj
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mH
	if mH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bj:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	b9 = m.Env.PyObject_VectorcallMethod(m, Bx, b+64, int32(-2147483646), mI)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mJ {
		goto bk
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mK
	if mK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bk:
	mL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mL {
		goto bl
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mM
	if mM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bl:
	mN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mN {
		goto bm
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mO
	if mO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bm:
	mP = 178
	if b9 == 0 {
		s3 = mP
		goto bn
	}
	mQ = 0
	mR = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[1])))
	Bz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[100])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, b9)
	a = m.M
	if mQ <= BA {
		goto er
	}
	d = b9
	e = mP
	f = 0
	g = mQ
	goto a
Z:
	s4 = 0
	Q = f4
	R = s4
	S = s4
	T = f5
	U = ed
	V = ed
	goto i
ep:
	Bv = m.Env.PyObject_GetAttr(m, cK, mE)
	a = m.M
	b8 = Bv
	goto eq
bn:
	n = 0
	o = s3
	goto d
er:
	mS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mS {
		goto bo
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mT
	if mT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bo:
	mU = 179
	fB = 0
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[19])))
	aK = Fn9491(m, BC)
	a = m.M
	if aK == fB {
		bL = mU
		bM = fB
		goto r
	}
	BD = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[97])))
	BE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(BE)+72))
	if mW == 0 {
		goto es
	}
	BF = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, aK, mV)
	a = m.M
	G = BF
et:
	if G != 0 {
		goto eu
	}
	d = 0
	e = mU
	f = aK
	g = fB
	goto a
es:
	BG = m.Env.PyObject_GetAttr(m, aK, mV)
	a = m.M
	G = BG
	goto et
eu:
	mX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mX {
		goto bp
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mY
	if mY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bp:
	mZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mZ {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mZ + 1
ev:
	fC = 0
	m0 = 179
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[20])))
	aL = Fn9491(m, BI)
	a = m.M
	if aL == fC {
		f4 = m0
		f5 = fC
		ed = G
		goto Z
	}
	BJ = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[101])))
	BK = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(BK)+72))
	if m2 == 0 {
		goto ew
	}
	BL = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, aL, m1)
	a = m.M
	fD = BL
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	if fD != 0 {
		goto ey
	}
	Q = m0
	R = aL
	S = 0
	T = fC
	U = G
	V = G
	goto i
ew:
	BM = m.Env.PyObject_GetAttr(m, aL, m1)
	a = m.M
	fD = BM
	goto ex
ey:
	m3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m3 {
		goto bq
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m4
	if m4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bq:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BN
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	ca = m.Env.PyObject_VectorcallMethod(m, BP, b+64, int32(-2147483646), int32(0))
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto br
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m6
	if m6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m7 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < m7 {
		goto bs
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = m8
	if m8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bs:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < na {
		goto bt
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nb
	if nb != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bt:
	nc = 179
	if ca == 0 {
		dr = nc
		ds = m9
		goto y
	}
	nd = 0
	ne = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	BR = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[102])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, ca)
	a = m.M
	if !(nd <= BS) {
		d = ca
		e = nc
		f = 0
		g = nd
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nf {
		goto bu
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ng
	if ng != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bu:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[21])))
	cL = Fn9491(m, BU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	if cL == 0 {
		ab = b
		cA = 181
		cB = 1
		ax = 0
		goto v
	}
	BV = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[103])))
	BW = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(BW)+72))
	if ni == 0 {
		goto ez
	}
	BX = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cL, nh)
	a = m.M
	cb = BX
eA:
	fF = 181
	if cb == 0 {
		s3 = fF
		goto bn
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nj = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nj {
		goto bv
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nk
	if nk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bv:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = Fn9495(m, cb, b+68, -2147483648)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nm {
		goto bw
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nn
	if nn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bw:
	if cc == 0 {
		dr = fF
		ds = nl
		goto y
	}
	no = 0
	np = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	B0 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[104])))
	B1 = m.Env.PyDict_SetItem(m, BZ, B0, cc)
	a = m.M
	if no <= B1 {
		goto eB
	}
	d = cc
	e = fF
	f = 0
	g = no
	goto a
ez:
	BY = m.Env.PyObject_GetAttr(m, cL, nh)
	a = m.M
	cb = BY
	goto eA
eB:
	nq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nq {
		goto bx
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nr
	if nr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bx:
	ns = 0
	nt = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	B3 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[105])))
	B4 = m.G5
	B5 = m.Env.PyDict_SetItem(m, B2, B3, B4)
	a = m.M
	if !(ns <= B5) {
		n = ns
		o = 182
		goto d
	}
	nu = 0
	nv = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	B7 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[106])))
	B8 = m.G10
	B9 = m.Env.PyDict_SetItem(m, B6, B7, B8)
	a = m.M
	if !(nu <= B9) {
		n = nu
		o = 184
		goto d
	}
	fH = 0
	nw = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	Cb = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[107])))
	Cc = m.G5
	Cd = m.Env.PyDict_SetItem(m, Ca, Cb, Cc)
	a = m.M
	if !(fH <= Cd) {
		n = fH
		o = 185
		goto d
	}
	nx = 188
	cM = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[108])))
	Cf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[67])))
	Cg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	Ch = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[109])))
	bi = Fn9494(m, cM+825472, Ce, Cf, Cg, Ch)
	a = m.M
	if bi == 0 {
		v = fH
		w = nx
		x = 0
		goto e
	}
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	ny = 0
	nz = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	Ck = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[108])))
	Cl = m.Env.PyDict_SetItem(m, Cj, Ck, bi)
	a = m.M
	if !(ny <= Cl) {
		d = bi
		e = nx
		f = 0
		g = ny
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nA {
		goto by
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nB
	if nB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
by:
	nC = 194
	cN = 0
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[20])))
	aM = Fn9491(m, Cn)
	a = m.M
	if aM == cN {
		s1 = nC
		s2 = cN
		goto bz
	}
	Co = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[110])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(Cp)+72))
	if nE == 0 {
		goto eC
	}
	Cq = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, aM, nD)
	a = m.M
	ac = Cq
eD:
	if ac != 0 {
		goto eE
	}
	v = aM
	w = nC
	x = cN
	goto e
bz:
	v = 0
	w = s1
	x = s2
	goto e
eC:
	Cr = m.Env.PyObject_GetAttr(m, aM, nD)
	a = m.M
	ac = Cr
	goto eD
eE:
	nF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nF {
		goto bA
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nG
	if nG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bA:
	Cs = m.G9
	if ac == Cs {
		goto bB
	}
	Ct = m.G10
	if ac == Ct {
		goto bB
	}
	Cu = m.G5
	if ac != Cu {
		goto eF
	}
bB:
	Cv = m.G9
	nJ = base.B2i32(ac == Cv)
eG:
	nK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nK {
		goto bC
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nL
	if nL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bC:
	if nJ == 0 {
		goto eH
	}
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[19])))
	aN = Fn9491(m, Cx)
	a = m.M
	if aN != 0 {
		goto eI
	}
	v = 0
	w = 195
	x = cN
	goto e
eF:
	nH = 0
	nI = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if nH <= nI {
		nJ = nI
		goto eG
	}
	f9 = 194
	ga = nH
	gb = ac
	goto V
bD:
	d = bj
	e = fJ
	f = 0
	g = cd
	goto a
z:
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[20])))
	ci = Fn9491(m, C3)
	a = m.M
	if ci != 0 {
		goto eJ
	}
	v = 0
	w = 204
	x = cN
	goto e
bE:
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
	goto z
eH:
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n9
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[108])))
	aO = Fn9491(m, CQ)
	a = m.M
	if aO != 0 {
		goto eK
	}
	n = n9
	o = 199
	goto d
eI:
	Cy = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[97])))
	Cz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(Cz)+72))
	if nN == 0 {
		goto eL
	}
	CA = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, aN, nM)
	a = m.M
	fI = CA
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fI
	if fI != 0 {
		goto eN
	}
	A = 195
	B = 0
	C = aN
	goto f
eL:
	CB = m.Env.PyObject_GetAttr(m, aN, nM)
	a = m.M
	fI = CB
	goto eM
eN:
	nO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nO {
		goto bF
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nP
	if nP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bF:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nQ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nQ + 1
eO:
	fJ = 195
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[108])))
	cd = Fn9491(m, CD)
	a = m.M
	if cd == 0 {
		n = bj
		o = fJ
		goto d
	}
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[20])))
	cO = Fn9491(m, CF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if cO == 0 {
		goto bD
	}
	CG = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[110])))
	CH = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(CH)+72))
	if nS == 0 {
		goto eP
	}
	CI = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, cO, nR)
	a = m.M
	ce = CI
eQ:
	if ce == 0 {
		goto bD
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nT {
		goto bG
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nU
	if nU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bG:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cP = Fn9495(m, cd, b+68, -2147483647)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nW {
		goto bH
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nX
	if nX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bH:
	nY = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nY {
		goto bI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nZ
	if nZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bI:
	if cP == 0 {
		n = bj
		o = fJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	cf = m.Env.PyObject_VectorcallMethod(m, CL, b+64, int32(-2147483646), int32(0))
	a = m.M
	Fn9480(m, bj)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < n0 {
		goto bJ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = n1
	if n1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bJ:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < n2 {
		goto bK
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = n3
	if n3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bK:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n4
	if cf != 0 {
		goto eR
	}
	ab = b
	cA = 195
	cB = 1
	ax = n4
	goto v
eP:
	CJ = m.Env.PyObject_GetAttr(m, cO, nR)
	a = m.M
	ce = CJ
	goto eQ
eR:
	n5 = 0
	n6 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	CN = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[112])))
	CO = m.Env.PyDict_SetItem(m, CM, CN, cf)
	a = m.M
	if !(n5 <= CO) {
		H = 195
		I = 0
		J = n5
		K = cf
		goto g
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n7 {
		goto z
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = n8
	if n8 == 0 {
		oo = cf
		goto bE
	}
	goto z
eK:
	d5 = 0
	fM = 199
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[19])))
	aP = Fn9491(m, CS)
	a = m.M
	if aP == d5 {
		cw = fM
		cx = d5
		cy = aO
		goto u
	}
	CT = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[113])))
	CU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(CU)+72))
	if ob == 0 {
		goto eS
	}
	CV = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, aP, oa)
	a = m.M
	cg = CV
eT:
	if cg != 0 {
		goto eU
	}
	ee = fM
	ef = aP
	eg = d5
	eh = aO
	goto D
eS:
	CW = m.Env.PyObject_GetAttr(m, aP, oa)
	a = m.M
	cg = CW
	goto eT
eU:
	oc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oc {
		goto bL
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = od
	if od != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cQ = Fn9495(m, cg, b+68, -2147483648)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oe {
		goto bM
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = of
	if of != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bM:
	if cQ == 0 {
		cw = fM
		cx = d5
		cy = aO
		goto u
	}
	CX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	ch = Fn9495(m, aO, b+68, -2147483647)
	a = m.M
	CY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9480(m, CY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	og = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < og {
		goto bN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oh
	if oh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bN:
	oi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oi {
		goto bO
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oj
	if oj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bO:
	if ch == 0 {
		n = 0
		o = 199
		goto d
	}
	ok = 0
	ol = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
	C0 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[112])))
	C1 = m.Env.PyDict_SetItem(m, CZ, C0, ch)
	a = m.M
	if !(ok <= C1) {
		H = 199
		I = 0
		J = ok
		K = ch
		goto g
	}
	om = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < om {
		goto z
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = on
	if on != 0 {
		goto z
	}
	oo = ch
	goto bE
eJ:
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[114])))
	C6 = m.G5
	cj = Fn9499(m, ci, C5, C6)
	a = m.M
	if cj == 0 {
		bO = 204
		bP = ci
		goto p
	}
	op = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < op {
		goto bP
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = oq
	if oq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bP:
	or = 0
	os = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	C8 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[115])))
	C9 = m.Env.PyDict_SetItem(m, C7, C8, cj)
	a = m.M
	if !(or <= C9) {
		A = 204
		B = or
		C = cj
		goto f
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ot {
		goto bQ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ou
	if ou != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bQ:
	fN = 0
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[115])))
	af = Fn9491(m, Db)
	a = m.M
	if af == 0 {
		v = 0
		w = 205
		x = fN
		goto e
	}
	Dc = m.G9
	if af == Dc {
		goto bR
	}
	Dd = m.G10
	if af == Dd {
		goto bR
	}
	De = m.G5
	if af != De {
		goto eV
	}
bR:
	Df = m.G9
	ox = base.B2i32(af == Df)
eW:
	oy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oy {
		goto bS
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oz
	if oz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	if ox == 0 {
		goto F
	}
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[115])))
	ck = Fn9491(m, Dh)
	a = m.M
	if ck != 0 {
		goto eX
	}
	v = 0
	w = 206
	x = fN
	goto e
eV:
	ov = 0
	ow = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if ov <= ow {
		ox = ow
		goto eW
	}
	A = 205
	B = ov
	C = af
	goto f
F:
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[19])))
	aQ = Fn9491(m, Dm)
	a = m.M
	if aQ != 0 {
		goto eY
	}
	v = 0
	w = 208
	x = fN
	goto e
eX:
	oA = 0
	oB = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[112])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, ck)
	a = m.M
	if !(oA <= Dk) {
		A = 206
		B = oA
		C = ck
		goto f
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < oC {
		goto F
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = oD
	if oD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto F
eY:
	Dn = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[65])))
	Do = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(Do)+72))
	if oF == 0 {
		goto eZ
	}
	Dp = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, aQ, oE)
	a = m.M
	bk = Dp
e0:
	if bk != 0 {
		goto e1
	}
	A = 208
	B = 0
	C = aQ
	goto f
eZ:
	Dq = m.Env.PyObject_GetAttr(m, aQ, oE)
	a = m.M
	bk = Dq
	goto e0
e1:
	oG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oG {
		goto bT
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oH
	if oH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bT:
	oI = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[61])))
	oJ = Fn9492(m, bk, Ds)
	a = m.M
	if !(oI <= oJ) {
		H = 208
		I = 0
		J = oI
		K = bk
		goto g
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oK {
		goto bU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oL
	if oL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bU:
	if oJ == 0 {
		goto A
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	d7 = 214
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[108])))
	cl = Fn9491(m, Du)
	a = m.M
	if cl == d6 {
		bL = d7
		bM = d6
		goto r
	}
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[112])))
	cR = Fn9491(m, Dw)
	a = m.M
	if cR != 0 {
		goto e2
	}
	d = 0
	e = d7
	f = cl
	g = d6
	goto a
c:
	s0 = 0
	v = s0
	w = l
	x = s0
	goto e
bV:
	Q = sX
	R = 0
	S = sY
	T = ag
	U = sZ
	V = ag
	goto i
G:
	sX = 215
	sY = 0
	sZ = ec
	goto bV
A:
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[19])))
	aR = Fn9491(m, D4)
	a = m.M
	if aR != 0 {
		goto e3
	}
	l = 219
	goto c
e2:
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	ag = Fn9495(m, cl, b+68, -2147483647)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9480(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	oM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oM {
		goto bW
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = oN
	if oN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bW:
	oO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < oO {
		goto bX
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oP
	if oP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bX:
	if ag == 0 {
		l = d7
		goto c
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oQ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = oQ + 1
e4:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[108])))
	oR = Fn9491(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oR
	cS = 0
	if oR == cS {
		ec = cS
		goto G
	}
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[100])))
	Z = Fn9491(m, DC)
	a = m.M
	if Z == 0 {
		ec = cS
		goto G
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	DD = m.G27
	if fO != DD {
		goto e5
	}
	oS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oS {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = oS + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
e7:
	oT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oT {
		goto bY
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oU
	if oU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bY:
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[116])))
	cT = Fn9498(m, b+72, DQ)
	a = m.M
	if cT == 0 {
		ec = cS
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oV = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < oV {
		goto bZ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = oW
	if oW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bZ:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	DR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = Fn9495(m, DR, b+68, -2147483647)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oY {
		goto b0
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oZ
	if oZ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b0:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < o0 {
		goto b1
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = o1
	if o1 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
b1:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fR
	if cU == fR {
		ec = fR
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	DS = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	ah = m.Env.PyObject_VectorcallMethod(m, DT, b+64, int32(-2147483646), int32(0))
	a = m.M
	Fn9480(m, ag)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < o2 {
		goto b2
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = o3
	if o3 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b2:
	o4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b3:
	fS = 0
	if ah == fS {
		s1 = d7
		s2 = fS
		goto bz
	}
	DU = m.G9
	if ah == DU {
		goto b4
	}
	DV = m.G10
	if ah == DV {
		goto b4
	}
	DW = m.G5
	if ah != DW {
		goto e8
	}
b4:
	DX = m.G9
	o8 = base.B2i32(ah == DX)
e9:
	o9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o9 {
		goto b5
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pa
	if pa != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b5:
	if o8 == 0 {
		goto A
	}
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[100])))
	cm = Fn9491(m, DZ)
	a = m.M
	if cm != 0 {
		goto fa
	}
	v = 0
	w = 216
	x = fS
	goto e
e5:
	DE = m.G28
	if fO != DE {
		goto fb
	}
	DF = m.G28
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+44))
	DH = m.T0[DG].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	d8 = DH
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	if d8 != 0 {
		goto e7
	}
	sX = 215
	sY = Z
	sZ = cS
	goto bV
fb:
	DI = m.G29
	if fO == DI {
		DJ = m.G29
		DK = *(*int32)(unsafe.Add(a, uint32(DJ)+44))
		DL = m.T0[DK].(func(*base.Module, int32) int32)(m, Z)
		a = m.M
		d8 = DL
		goto b6
	}
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[6])))
	DO = m.Env.PyObject_Format(m, Z, DN)
	a = m.M
	d8 = DO
	goto b6
e8:
	o6 = 0
	o7 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if o6 <= o7 {
		o8 = o7
		goto e9
	}
	f9 = 214
	ga = o6
	gb = ah
	goto V
fa:
	pb = 0
	pc = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	D1 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[112])))
	D2 = m.Env.PyDict_SetItem(m, D0, D1, cm)
	a = m.M
	if !(pb <= D2) {
		H = 216
		I = 0
		J = pb
		K = cm
		goto g
	}
	pd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < pd {
		goto A
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = pe
	if pe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto A
e3:
	D5 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[118])))
	D6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(D6)+72))
	if pg == 0 {
		goto fc
	}
	D7 = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, aR, pf)
	a = m.M
	bl = D7
fd:
	if bl != 0 {
		goto fe
	}
	bO = 219
	bP = aR
	goto p
fc:
	D8 = m.Env.PyObject_GetAttr(m, aR, pf)
	a = m.M
	bl = D8
	goto fd
fe:
	ph = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ph {
		goto b7
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pi
	if pi != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b7:
	pj = 0
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[119])))
	pk = m.Env.PySequence_Contains(m, bl, Ea)
	a = m.M
	if !(pj <= pk) {
		v = bl
		w = 219
		x = pj
		goto e
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pl {
		goto b8
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pm
	if pm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b8:
	if pk != 1 {
		goto H
	}
	pn = 220
	fT = 0
	Eb = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[108])))
	aS = Fn9491(m, Ec)
	a = m.M
	if aS == fT {
		bL = pn
		bM = fT
		goto r
	}
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[19])))
	aT = Fn9491(m, Ee)
	a = m.M
	if aT != 0 {
		goto ff
	}
	d = 0
	e = pn
	f = aS
	g = fT
	goto a
H:
	pG = 222
	cV = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[120])))
	Es = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[67])))
	Et = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	Eu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[121])))
	bm = Fn9494(m, cV+825488, Er, Es, Et, Eu)
	a = m.M
	if bm == 0 {
		l = pG
		goto c
	}
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	pH = 0
	pI = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	Ex = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[120])))
	Ey = m.Env.PyDict_SetItem(m, Ew, Ex, bm)
	a = m.M
	if pH <= Ey {
		goto fg
	}
	d = bm
	e = pG
	f = 0
	g = pH
	goto a
ff:
	Ef = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[118])))
	Eg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Eg)+72))
	if pp == 0 {
		goto fh
	}
	Eh = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, aT, po)
	a = m.M
	fU = Eh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	if fU != 0 {
		goto fj
	}
	ek = 220
	el = aS
	em = 0
	en = aT
	goto S
fh:
	Ei = m.Env.PyObject_GetAttr(m, aT, po)
	a = m.M
	fU = Ei
	goto fi
fj:
	pq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pq {
		goto b9
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pr
	if pr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b9:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ps = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ej = m.G11
	Ek = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[119])))
	if ps == Ej {
		goto fk
	}
	El = m.G33
	if ps != El {
		goto fl
	}
fk:
	Em = Fn9493(m, fV, pt)
	a = m.M
	cn = Em
fm:
	fW = 220
	if cn != 0 {
		goto fn
	}
	pu = 0
	d = pu
	e = fW
	f = aS
	g = pu
	goto a
fl:
	En = m.Env.PyObject_GetItem(m, fV, pt)
	a = m.M
	cn = En
	goto fm
fn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pv = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < pv {
		goto ca
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = pw
	if pw != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
ca:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = Fn9495(m, aS, b+68, -2147483647)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < py {
		goto cb
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = pz
	if pz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cb:
	pA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pA {
		goto cc
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pB
	if pB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cc:
	if co == 0 {
		l = fW
		goto c
	}
	pC = 0
	pD = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[1])))
	Ep = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[112])))
	Eq = m.Env.PyDict_SetItem(m, Eo, Ep, co)
	a = m.M
	if !(pC <= Eq) {
		d = co
		e = fW
		f = 0
		g = pC
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pE {
		goto H
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pF
	if pF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto H
fg:
	pJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pJ {
		goto cd
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pK
	if pK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cd:
	fY = 228
	fZ = 0
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[120])))
	cW = Fn9491(m, EA)
	a = m.M
	if cW == fZ {
		bL = fY
		bM = fZ
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = Fn9495(m, cW, b+68, -2147483648)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pL {
		goto ce
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pM
	if pM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ce:
	if cp == 0 {
		dr = fY
		ds = fZ
		goto y
	}
	pN = 0
	pO = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	EC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[122])))
	ED = m.Env.PyDict_SetItem(m, EB, EC, cp)
	a = m.M
	if !(pN <= ED) {
		d = cp
		e = fY
		f = 0
		g = pN
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pP {
		goto cf
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pQ
	if pQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cf:
	pR = 230
	f0 = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[122])))
	ai = Fn9491(m, EF)
	a = m.M
	if ai == f0 {
		bL = pR
		bM = f0
		goto r
	}
	EG = m.G9
	if ai == EG {
		goto cg
	}
	EH = m.G10
	if ai == EH {
		goto cg
	}
	EI = m.G5
	if ai != EI {
		goto fo
	}
cg:
	EJ = m.G9
	pT = base.B2i32(ai == EJ)
fp:
	pU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pU {
		goto ch
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pV
	if pV != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ch:
	if pT == 0 {
		goto ci
	}
	EK = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[123])))
	pW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pW {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = pW + 1
fq:
	pX = 0
	pY = 1
fr:
	aj = *(*int32)(unsafe.Add(a, uint32(y+16+pX<<2)))
	pZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pZ {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = pZ + 1
fs:
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	EL = m.G27
	if p0 == EL {
		goto cj
	}
	EM = m.G5
	if aj == EM {
		goto cj
	}
	p1 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = p1 + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = EN
	EO = m.G12
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	EQ = m.Env.PyErr_Format(m, EP, p1+21685, b)
	a = m.M
	ee = 231
	ef = 0
	eg = y
	eh = aj
	goto D
fo:
	pS = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if 0 <= pS {
		pT = pS
		goto fp
	}
	n = ai
	o = pR
	goto d
I:
	v = y
	w = eb
	x = 0
	goto e
ci:
	qE = 243
	cX = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[124])))
	Fr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	Fs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	Ft = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[125])))
	bo = Fn9494(m, cX+825504, Fq, Fr, Fs, Ft)
	a = m.M
	if bo == 0 {
		dr = qE
		ds = f0
		goto y
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qF = 0
	qG = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[124])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, bo)
	a = m.M
	if qF <= Fx {
		goto ft
	}
	d = bo
	e = qE
	f = 0
	g = qF
	goto a
fu:
	qx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qx {
		goto ck
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qy
	if qy != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ck:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[126])))
	f2 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[0])))
	Fn = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(Fn)+76))
	if qB == 0 {
		goto fv
	}
	Fo = m.T0[qB].(func(*base.Module, int32, int32, int32) int32)(m, f2, qA, 0)
	a = m.M
	qC = Fo
fw:
	qD = 0
	if qD <= qC {
		goto ci
	}
	gd = 0
	ge = 240
	gf = qD
	gg = 1
	goto ag
cj:
	p2 = 0
	p3 = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[1])))
	ES = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[126])))
	ET = m.Env.PyDict_SetItem(m, ER, ES, aj)
	a = m.M
	if !(p2 <= ET) {
		ee = 231
		ef = p2
		eg = y
		eh = aj
		goto D
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p4 {
		goto cl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p5
	if p5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cl:
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[64])))
	bn = Fn9491(m, EV)
	a = m.M
	if bn == 0 {
		eb = 236
		goto I
	}
	f1 = 0
	p6 = 236
	EW = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[126])))
	cq = Fn9491(m, EX)
	a = m.M
	if cq == f1 {
		at = p6
		au = y
		av = f1
		aw = bn
		goto j
	}
	cr = Fn9500(m, bn, cq)
	a = m.M
	if cr == 0 {
		Q = p6
		R = cq
		S = 0
		T = y
		U = f1
		V = bn
		goto i
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cm
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cm:
	p9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < p9 {
		goto cn
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qa
	if qa != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cn:
	qb = 0
	qc = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[1])))
	EZ = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[126])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, cr)
	a = m.M
	if !(qb <= E0) {
		H = 236
		I = qb
		J = y
		K = cr
		goto g
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qd {
		goto co
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qe
	if qe != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
co:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[126])))
	aU = Fn9491(m, E2)
	a = m.M
	if aU == 0 {
		eb = 237
		goto I
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	E3 = m.G11
	E4 = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[43])))
	if qf == E3 {
		goto fx
	}
	E5 = m.G33
	if qf != E5 {
		goto fy
	}
fx:
	E6 = Fn9493(m, aU, qg)
	a = m.M
	aV = E6
fz:
	if aV != 0 {
		goto fA
	}
	H = 237
	I = 0
	J = y
	K = aU
	goto g
fy:
	E7 = m.Env.PyObject_GetItem(m, aU, qg)
	a = m.M
	aV = E7
	goto fz
fA:
	qh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qh {
		goto cp
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qi
	if qi != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cp:
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[126])))
	cs = Fn9491(m, E9)
	a = m.M
	if cs == 0 {
		d = y
		e = 237
		f = aV
		g = 0
		goto a
	}
	qj = 0
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[127])))
	Fc = m.Env.PyObject_SetItem(m, cs, Fb, aV)
	a = m.M
	if !(qj <= Fc) {
		dB = 237
		dC = aV
		dD = qj
		dE = y
		dF = cs
		goto aj
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qk {
		goto cq
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ql
	if ql != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cq:
	qm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qm {
		goto cr
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qn
	if qn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cr:
	qo = 238
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[126])))
	ct = Fn9491(m, Fe)
	a = m.M
	if ct == 0 {
		eb = qo
		goto I
	}
	qp = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[43])))
	Fg = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[128])))
	Fh = m.Env.PyObject_SetItem(m, ct, Ff, Fg)
	a = m.M
	if !(0 <= Fh) {
		v = y
		w = qo
		x = ct
		goto e
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qq {
		goto cs
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qr
	if qr != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cs:
	qs = 239
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[126])))
	cu = Fn9491(m, Fj)
	a = m.M
	if cu == 0 {
		eb = qs
		goto I
	}
	qt = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[45])))
	Fl = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[129])))
	Fm = m.Env.PyObject_SetItem(m, cu, Fk, Fl)
	a = m.M
	if !(0 <= Fm) {
		v = y
		w = qs
		x = cu
		goto e
	}
	qu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qu {
		goto ct
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qv
	if qv != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ct:
	qw = 1
	if pY&qw != 0 {
		pX = qw
		pY = 0
		goto fr
	}
	goto fu
fv:
	Fp = m.Env.PyObject_SetAttr(m, f2, qA, int32(0))
	a = m.M
	qC = Fp
	goto fw
ft:
	qH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qH {
		goto cu
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qI
	if qI != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cu:
	qJ = 252
	cY = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[130])))
	Fz = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[67])))
	FA = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	FB = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[131])))
	bp = Fn9494(m, cY+825520, Fy, Fz, FA, FB)
	a = m.M
	if bp == 0 {
		l = qJ
		goto c
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	qK = 0
	qL = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[1])))
	FE = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[130])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, bp)
	a = m.M
	if !(qK <= FF) {
		d = bp
		e = qJ
		f = 0
		g = qK
		goto a
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qM {
		goto cv
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qN
	if qN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cv:
	qO = 260
	cZ = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[132])))
	FH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[67])))
	FI = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	FJ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[133])))
	bq = Fn9494(m, cZ+825536, FG, FH, FI, FJ)
	a = m.M
	if bq == 0 {
		l = qO
		goto c
	}
	FK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	qP = 0
	qQ = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[1])))
	FM = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[132])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, bq)
	a = m.M
	if !(qP <= FN) {
		d = bq
		e = qO
		f = 0
		g = qP
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qR {
		goto cw
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qS
	if qS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cw:
	qT = 278
	c0 = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[134])))
	FP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[67])))
	FQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	FR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[135])))
	br = Fn9494(m, c0+825552, FO, FP, FQ, FR)
	a = m.M
	if br == 0 {
		l = qT
		goto c
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	qU = 0
	qV = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[1])))
	FU = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[134])))
	FV = m.Env.PyDict_SetItem(m, FT, FU, br)
	a = m.M
	if !(qU <= FV) {
		d = br
		e = qT
		f = 0
		g = qU
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qW {
		goto cx
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qX
	if qX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cx:
	qY = 299
	c1 = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[136])))
	FX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[67])))
	FY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	FZ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[137])))
	bs = Fn9494(m, c1+825568, FW, FX, FY, FZ)
	a = m.M
	if bs == 0 {
		l = qY
		goto c
	}
	F0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	qZ = 0
	q0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[1])))
	F2 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[136])))
	F3 = m.Env.PyDict_SetItem(m, F1, F2, bs)
	a = m.M
	if !(qZ <= F3) {
		d = bs
		e = qY
		f = 0
		g = qZ
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < q1 {
		goto cy
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = q2
	if q2 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cy:
	q3 = 311
	c2 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[138])))
	F5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[67])))
	F6 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	F7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[139])))
	bt = Fn9494(m, c2+825584, F4, F5, F6, F7)
	a = m.M
	if bt == 0 {
		l = q3
		goto c
	}
	F8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	q4 = 0
	q5 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[138])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, bt)
	a = m.M
	if !(q4 <= Gb) {
		d = bt
		e = q3
		f = 0
		g = q4
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < q6 {
		goto cz
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q7
	if q7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cz:
	q8 = 315
	c3 = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[26])))
	Gd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[67])))
	Ge = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	Gf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[140])))
	bu = Fn9494(m, c3+825600, Gc, Gd, Ge, Gf)
	a = m.M
	if bu == 0 {
		l = q8
		goto c
	}
	Gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	q9 = 0
	ra = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	Gi = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[26])))
	Gj = m.Env.PyDict_SetItem(m, Gh, Gi, bu)
	a = m.M
	if !(q9 <= Gj) {
		d = bu
		e = q8
		f = 0
		g = q9
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rb {
		goto cA
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rc
	if rc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cA:
	rd = 336
	c4 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	Gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[67])))
	Gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	Gn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[142])))
	bv = Fn9494(m, c4+825616, Gk, Gl, Gm, Gn)
	a = m.M
	if bv == 0 {
		l = rd
		goto c
	}
	Go = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	re = 0
	rf = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[1])))
	Gq = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[141])))
	Gr = m.Env.PyDict_SetItem(m, Gp, Gq, bv)
	a = m.M
	if !(re <= Gr) {
		d = bv
		e = rd
		f = 0
		g = re
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rg {
		goto cB
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rh
	if rh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cB:
	ri = 348
	c5 = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[143])))
	Gt = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[67])))
	Gu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	Gv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[144])))
	bw = Fn9494(m, c5+825632, Gs, Gt, Gu, Gv)
	a = m.M
	if bw == 0 {
		l = ri
		goto c
	}
	Gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	rj = 0
	rk = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[1])))
	Gy = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[143])))
	Gz = m.Env.PyDict_SetItem(m, Gx, Gy, bw)
	a = m.M
	if !(rj <= Gz) {
		d = bw
		e = ri
		f = 0
		g = rj
		goto a
	}
	rl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rl {
		goto cC
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rm
	if rm != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cC:
	rn = 356
	c6 = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[145])))
	GB = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[67])))
	GC = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	GD = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[146])))
	bx = Fn9494(m, c6+825648, GA, GB, GC, GD)
	a = m.M
	if bx == 0 {
		l = rn
		goto c
	}
	GE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	ro = 0
	rp = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[1])))
	GG = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[145])))
	GH = m.Env.PyDict_SetItem(m, GF, GG, bx)
	a = m.M
	if !(ro <= GH) {
		d = bx
		e = rn
		f = 0
		g = ro
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rq {
		goto cD
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rr
	if rr != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cD:
	rs = 366
	c7 = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[147])))
	GJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[67])))
	GK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	GL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[148])))
	by = Fn9494(m, c7+825664, GI, GJ, GK, GL)
	a = m.M
	if by == 0 {
		l = rs
		goto c
	}
	GM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	rt = 0
	ru = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[147])))
	GP = m.Env.PyDict_SetItem(m, GN, GO, by)
	a = m.M
	if !(rt <= GP) {
		d = by
		e = rs
		f = 0
		g = rt
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rv {
		goto cE
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rw
	if rw != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cE:
	rx = 378
	c8 = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[149])))
	GR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[67])))
	GS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	GT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[150])))
	bz = Fn9494(m, c8+825680, GQ, GR, GS, GT)
	a = m.M
	if bz == 0 {
		l = rx
		goto c
	}
	GU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	ry = 0
	rz = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[1])))
	GW = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[149])))
	GX = m.Env.PyDict_SetItem(m, GV, GW, bz)
	a = m.M
	if !(ry <= GX) {
		d = bz
		e = rx
		f = 0
		g = ry
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rA {
		goto cF
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rB
	if rB != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cF:
	rC = 384
	c9 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[151])))
	GZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[67])))
	G4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	Ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[152])))
	bA = Fn9494(m, c9+825696, GY, GZ, G4, Ha)
	a = m.M
	if bA == 0 {
		l = rC
		goto c
	}
	Hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	rD = 0
	rE = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[1])))
	Hd = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[151])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, bA)
	a = m.M
	if !(rD <= He) {
		d = bA
		e = rC
		f = 0
		g = rD
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rF {
		goto cG
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rG
	if rG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cG:
	rH = 428
	da = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[30])))
	Hg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[67])))
	Hh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	Hi = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[153])))
	aW = Fn9494(m, da+825712, Hf, Hg, Hh, Hi)
	a = m.M
	if aW == 0 {
		l = rH
		goto c
	}
	Hj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Hk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = f3
	rI = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rI {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = rI + 1
fB:
	rJ = 0
	rK = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[1])))
	Hm = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[30])))
	Hn = m.Env.PyDict_SetItem(m, Hl, Hm, aW)
	a = m.M
	if !(rJ <= Hn) {
		d = aW
		e = rH
		f = 0
		g = rJ
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rL {
		goto cH
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rM
	if rM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cH:
	rN = 466
	db = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[24])))
	Hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[67])))
	Hq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	Hr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[155])))
	bB = Fn9494(m, db+825728, Ho, Hp, Hq, Hr)
	a = m.M
	if bB == 0 {
		l = rN
		goto c
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	rO = 0
	rP = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[1])))
	Hu = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[24])))
	Hv = m.Env.PyDict_SetItem(m, Ht, Hu, bB)
	a = m.M
	if !(rO <= Hv) {
		d = bB
		e = rN
		f = 0
		g = rO
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rQ {
		goto cI
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rR
	if rR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cI:
	rS = 478
	dc = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[156])))
	Hx = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[67])))
	Hy = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	Hz = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[157])))
	bC = Fn9494(m, dc+825744, Hw, Hx, Hy, Hz)
	a = m.M
	if bC == 0 {
		l = rS
		goto c
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	rT = 0
	rU = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[1])))
	HC = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[156])))
	HD = m.Env.PyDict_SetItem(m, HB, HC, bC)
	a = m.M
	if !(rT <= HD) {
		d = bC
		e = rS
		f = 0
		g = rT
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < rV {
		goto cJ
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = rW
	if rW != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cJ:
	rX = 483
	dd = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[158])))
	HF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[67])))
	HG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	HH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[159])))
	bD = Fn9494(m, dd+825760, HE, HF, HG, HH)
	a = m.M
	if bD == 0 {
		l = rX
		goto c
	}
	HI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	rY = 0
	rZ = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[1])))
	HK = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[158])))
	HL = m.Env.PyDict_SetItem(m, HJ, HK, bD)
	a = m.M
	if !(rY <= HL) {
		d = bD
		e = rX
		f = 0
		g = rY
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < r0 {
		goto cK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = r1
	if r1 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cK:
	r2 = 488
	de = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[28])))
	HN = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[67])))
	HO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	HP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[160])))
	ak = Fn9494(m, de+825776, HM, HN, HO, HP)
	a = m.M
	if ak == 0 {
		l = r2
		goto c
	}
	HQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	df = 0
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[161])))
	r3 = m.Env.PyObject_CallObject(m, HS, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = r3
	if r3 == df {
		ea = df
		goto J
	}
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[138])))
	dg = Fn9491(m, HU)
	a = m.M
	if dg == 0 {
		ea = df
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r4 = Fn9495(m, dg, b+68, -2147483648)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < r5 {
		goto cL
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = r6
	if r6 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cL:
	if r4 == 0 {
		ea = df
		goto J
	}
	HV = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(HV)+8)) = r4
	HW = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = HW + 5320
	r7 = 0
	r8 = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[1])))
	HY = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[28])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, ak)
	a = m.M
	if HZ < r7 {
		ea = r7
		goto J
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < r9 {
		goto cM
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = sa
	if sa != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cM:
	sb = 500
	dh = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[27])))
	H1 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[67])))
	H2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	H3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[162])))
	al = Fn9494(m, dh+825792, H0, H1, H2, H3)
	a = m.M
	if al == 0 {
		l = sb
		goto c
	}
	H4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	di = 0
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[161])))
	sc = m.Env.PyObject_CallObject(m, H6, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = sc
	if sc == di {
		d9 = di
		goto K
	}
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[138])))
	dj = Fn9491(m, H8)
	a = m.M
	if dj == 0 {
		d9 = di
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	sd = Fn9495(m, dj, b+68, -2147483648)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < se {
		goto cN
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = sf
	if sf != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cN:
	if sd == 0 {
		d9 = di
		goto K
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(H9)+8)) = sd
	Ia = m.G2
	*(*int32)(unsafe.Add(a, uint32(al)+72)) = Ia + 5321
	sg = 0
	sh = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[1])))
	Ic = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[27])))
	Id = m.Env.PyDict_SetItem(m, Ib, Ic, al)
	a = m.M
	if Id < sg {
		d9 = sg
		goto K
	}
	si = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < si {
		goto cO
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = sj
	if sj != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cO:
	sk = 508
	dk = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[163])))
	If = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[67])))
	Ig = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	Ih = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[164])))
	bE = Fn9494(m, dk+825808, Ie, If, Ig, Ih)
	a = m.M
	if bE == 0 {
		l = sk
		goto c
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	sl = 0
	sm = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[1])))
	Ik = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[163])))
	Il = m.Env.PyDict_SetItem(m, Ij, Ik, bE)
	a = m.M
	if sl <= Il {
		goto fC
	}
	d = bE
	e = sk
	f = 0
	g = sl
	goto a
J:
	d = ak
	e = r2
	f = 0
	g = ea
	goto a
K:
	d = al
	e = sb
	f = 0
	g = d9
	goto a
fC:
	sn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < sn {
		goto cP
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = so
	if so != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cP:
	sp = 593
	dl = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[165])))
	In = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[67])))
	Io = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	Ip = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[166])))
	bF = Fn9494(m, dl+825824, Im, In, Io, Ip)
	a = m.M
	if bF == 0 {
		l = sp
		goto c
	}
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	sq = 0
	sr = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[1])))
	Is = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[165])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, bF)
	a = m.M
	if !(sq <= It) {
		d = bF
		e = sp
		f = 0
		g = sq
		goto a
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ss {
		goto cQ
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = st
	if st != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cQ:
	su = 633
	dm = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[25])))
	Iv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[67])))
	Iw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	Ix = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[167])))
	bG = Fn9494(m, dm+825840, Iu, Iv, Iw, Ix)
	a = m.M
	if bG == 0 {
		l = su
		goto c
	}
	Iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	sv = 0
	sw = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	IA = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[25])))
	IB = m.Env.PyDict_SetItem(m, Iz, IA, bG)
	a = m.M
	if !(sv <= IB) {
		d = bG
		e = su
		f = 0
		g = sv
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < sx {
		goto cR
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = sy
	if sy != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cR:
	sz = 642
	dn = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[168])))
	ID = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[67])))
	IE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	IF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[169])))
	bH = Fn9494(m, dn+825856, IC, ID, IE, IF)
	a = m.M
	if bH == 0 {
		l = sz
		goto c
	}
	IG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	sA = 0
	sB = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[1])))
	II = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[168])))
	IJ = m.Env.PyDict_SetItem(m, IH, II, bH)
	a = m.M
	if !(sA <= IJ) {
		d = bH
		e = sz
		f = 0
		g = sA
		goto a
	}
	sC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < sC {
		goto cS
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = sD
	if sD != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cS:
	sE = 754
	do = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[29])))
	IL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[67])))
	IM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	IN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[170])))
	bI = Fn9494(m, do+825872, IK, IL, IM, IN)
	a = m.M
	if bI == 0 {
		l = sE
		goto c
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	sF = 0
	sG = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[1])))
	IQ = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[29])))
	IR = m.Env.PyDict_SetItem(m, IP, IQ, bI)
	a = m.M
	if !(sF <= IR) {
		d = bI
		e = sE
		f = 0
		g = sF
		goto a
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < sH {
		goto cT
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sI
	if sI != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cT:
	sJ = 758
	dp = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[171])))
	IT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[67])))
	IU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	IV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[172])))
	bJ = Fn9494(m, dp+825888, IS, IT, IU, IV)
	a = m.M
	if bJ == 0 {
		l = sJ
		goto c
	}
	IW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	sK = 0
	sL = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[1])))
	IY = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[171])))
	IZ = m.Env.PyDict_SetItem(m, IX, IY, bJ)
	a = m.M
	if !(sK <= IZ) {
		d = bJ
		e = sJ
		f = 0
		g = sK
		goto a
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sM {
		goto cU
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sN
	if sN != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cU:
	sO = 762
	dq = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[173])))
	I1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[67])))
	I2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	I3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[174])))
	bK = Fn9494(m, dq+825904, I0, I1, I2, I3)
	a = m.M
	if bK == 0 {
		l = sO
		goto c
	}
	I4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	sP = 0
	sQ = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1])))
	I6 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[173])))
	I7 = m.Env.PyDict_SetItem(m, I5, I6, bK)
	a = m.M
	if !(sP <= I7) {
		d = bK
		e = sO
		f = 0
		g = sP
		goto a
	}
	sR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sR {
		goto cV
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sS
	if sS != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cV:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		l = 1
		goto c
	}
	sT = 0
	sU = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[1])))
	I9 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[175])))
	Ja = m.Env.PyDict_SetItem(m, I8, I9, cv)
	a = m.M
	if !(sT <= Ja) {
		v = cv
		w = 1
		x = sT
		goto e
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sV {
		ay = b
		goto l
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sW
	if sW != 0 {
		ay = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	ay = b
	goto l
c0:
	Ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ji != 0 {
		ay = ab
		goto l
	}
	Jj = m.G1
	Jk = m.G3
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	m.Env.PyErr_SetString(m, Jl, Jj+47563)
	a = m.M
	ay = ab
	goto l
c2:
	tF = 0
	goto c3
}
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, lJ, b, em, cY, cZ, en, c0, eo, c1, ep, lK, lL, aD, lM, eq int32
	var lN, er, b9, es, lO, et, lP, eu, ca, ev, lQ, ew, lR, cb, ex, ey int32
	var cc, ez, c2, c3, a4, eA, lS, eB, lT, eC, eD, eE, lU, eF, lV, eG int32
	var cd, c4, ce, lW, eH, lX, a5, lY, eI, eJ, lZ, l4, l5, eK, eL, cf int32
	var eM, eN, cg, eO, eP, eQ, ch, ci, eR, G, H, I, eS, eT, eU, eV int32
	var eW, eX, l6, c5, l7, a6, eY, eZ, l8, l9, ma, e0, J, mb, mc, cj int32
	var c6, e1, e2, e3, e4, e5, e6, a7, e7, i, ck, e8, e9, cl, fa, fb int32
	var am, fc, md, me, fd, fe, cm, ff, mf, c7, a8, fg, mg, c8, cn, fh int32
	var mh, fi, c9, fj, fk, a9, mi, mj, mk, ml, da, fl, fm, mm, mn, mo int32
	var co, fn, ba, fo, cp, fp, db, fq, fr, fs, ft, fu, dc, bb, bc, bd int32
	var be, fv, n, fw, fx, fy, mp, mq, bf, aE, mr, fz, bg, ms, aF, mt int32
	var bh, fA, mu, mv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bi int32
	var d, e, c, g, fM, fN, fO, fP, fQ, fR, fS, mw, dd, mx, bj, fT int32
	var fU, my, mz, mA, fV, K, mB, mC, de, df, fW, fX, fY, fZ, bk, f0 int32
	var aG, f1, f2, y, f3, f4, f5, f6, mD, mE, f7, mF, dg, mG, bl, f8 int32
	var f9, mH, mI, mJ, mK, ad, mL, ga, ae, L, mM, gb, mN, gc, mO, mP int32
	var an, mQ, gd, ao, ge, gf, gg, gh, cq, dh, mR, mS, mT, gi, gj, mU int32
	var mV, cr, gk, gl, gm, mW, ap, gn, gp, mX, mY, gq, h, gr, mZ, di int32
	var m0, bm, gs, gt, m1, m2, m3, gu, aH, cs, m4, aI, gv, gw, dj, f int32
	var m5, dk, gx, gy, dl, dm, gz, dn, af, do, j, dp, bn, dq, aJ, dr int32
	var gA, gB, gC, gD, gE, l, gF, gG, gH, gI, m6, ds, m7, bo, gJ, gK int32
	var m8, m9, na, gL, N, nb, gM, nc, gN, nd, ne, O, gO, gP, gQ, aK int32
	var aL, gR, gS, gT, bp, nf, ng, gU, k, gV, gW, gX, gY, gZ, g0, dt int32
	var g1, g2, g3, g4, nh, du, ni, bq, g5, g6, nj, nk, nl, g7, dv, nm int32
	var nn, no, np, nq, aq, nr, g8, ns, g9, nt, nu, C, ha, hb, hc, nv int32
	var nw, aM, br, hd, he, dw, dx, hf, hg, ag, ct, cu, cv, nx, ny, bs int32
	var hh, hi, dy, hj, hk, dz, hl, hm, ar, nz, dA, as, nA, hn, dB, ho int32
	var dC, hp, nB, at, p, q, hq, hr, nC, dD, nD, bt, hs, ht, nE, nF int32
	var nG, hu, P, nH, hv, nI, hw, nJ, nK, D, hx, hy, nL, nM, cw, cx int32
	var hz, hA, hB, hC, hD, bu, hE, hF, nN, nO, bv, cy, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, nP, nQ, ah, dE, dF, nR int32
	var hU, nS, hV, nT, bw, cz, hW, hX, E, hY, cA, hZ, h0, h1, h2, h3 int32
	var cB, h4, h5, au, cC, nU, av, ai, nV, h6, nW, nX, nY, nZ, n0, dG int32
	var h7, dH, h8, n1, h9, dI, ia, n2, n3, dJ, n4, dK, ib, n5, aw, aj int32
	var n6, ic, n7, n8, n9, oa, ob, dL, id, dM, ie, oc, ig, dN, ih, od int32
	var oe, dO, cD, of, dP, og, bx, ii, ij, oh, oi, oj, ik, Q, ok, il int32
	var ol, im, om, on, r, in, io, oo, by, op, oq, dQ, or, os, ot, R int32
	var ou, ov, ow, ox, oy, dR, ip, iq, ir, oz, bz, is, it, iu, oA, dS int32
	var oB, bA, iv, iw, oC, oD, oE, ix, S, oF, iy, oG, iz, oH, oI, z int32
	var iA, iB, iC, iD, oJ, oK, F, iE, dT, iF, iG, iH, oL, oM, oN, oO int32
	var iI, iJ, iK, iL, iM, iN, oP, dU, oQ, bB, iO, iP, oR, oS, oT, iQ int32
	var o, iR, oU, oV, iS, dV, oW, iT, iU, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, A, iV, iW, iX, o6, o7, dW, iY, dX, iZ, i0, i1, i2, i3 int32
	var i4, i5, o8, B, i6, i7, i8, i9, ja, jb, o9, pa, pb, pc, aN, dY int32
	var jc, jd, dZ, je, jf, jg, jh, cE, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, d0, jr, js, d1, jt, ju, jv, jw, cF, jx, jy, jz, jA, jB, ax int32
	var jC, jD, cG, jE, jF, jG, jH, jI, jJ, d2, jK, ay, az, aA, aB, bC int32
	var bD, bE, bF, bG, jL, cH, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, bH, cI, cJ, cK, j0, pd, pe, pf, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, cL, ke, pg, ph, ak, pi, kf int32
	var pj, kg, pk, pl, aC, kh, ki, kj, d3, pm, pn, po, pp, bI, kk, kl int32
	var km, bJ, kn, ko, bK, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, kQ, ej, ek, el, a0, T int32
	var cM, cN, cO, kR, kS, kT, pq, pr, ps, pt, pu, a1, a2, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, a3, s, t, u, U, V, W, X, Y int32
	var Z, aa, ab, ac, v, w, x, cP, k4, k5, cQ, k6, k7, k8, k9, la int32
	var lb, lc, ld, cR, le, lf, lg, lh, li, lj, lk, b0, al, b1, b2, b3 int32
	var b4, cS, cT, cU, b5, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var lw, lx, ly, lz, lA, cV, lB, lC, cW, lD, lE, cX, lF, lG, b6, b7 int32
	var pv, pw, px, py, lH, lI int64
	var pz float64
	_, _, _, _, _, _ = lY, l5, ml, mo, nq, pu
	b8 = 0
	lJ = m.G0
	b = lJ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	em = m.G1
	pv = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pw
	if l3 == b8 {
		goto an
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY <= -1 {
		goto g
	}
	if cY == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bQ
	default:
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 35084
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 21920
	lY = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bS
	}
	eI = a5 + 5130
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	if l2 < 0 {
		goto bU
	}
	eJ = 3
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	lZ = m.G12
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, a5+104287, b)
	a = m.M
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cf == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cg == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	eQ = m.G1
	Fn9652(m, eQ+35075, 411, eQ+2501)
	a = m.M
	b6 = 0
	b7 = b
l:
	m.G0 = b7 + 144
	return b6
x:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eT + 1
bW:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eU + 1
bX:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eV + 1
bY:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[178])))
	c5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[179])))
	l7 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, c5, l7)
	a = m.M
	if a6 == eW {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eY {
		J = a6
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eY + 1
	J = a6
ar:
	mb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mc = m.G21
	if mb == mc {
		goto b0
	}
	e5 = 0
	e6 = b + 112 | 4
	a7 = J
	e7 = -2147483645
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e5
	i = Fn9646(m, a7, e6, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ck == 0 {
		goto y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < e8 {
		goto y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = e9
	if e9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fa {
		goto as
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fb
	if fb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
as:
	am = 424
	if i == 0 {
		a1 = cl
		a2 = am
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G31
	if fc == md {
		goto b2
	}
	me = m.G32
	if fc != me {
		goto b3
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fd != 4 {
		a9 = fd
		goto at
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ff {
		c7 = fe
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ff + 1
	mf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c7 = mf
b4:
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fg {
		c8 = c7
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fg + 1
	mg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = mg
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	cn = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fh {
		fi = c8
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fh + 1
	mh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fi = mh
b6:
	c9 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if fj <= 1073741823 {
		fr = fj
		fs = cm
		ft = a8
		fu = cn
		dc = c9
		goto au
	}
	bb = cm
	bc = a8
	bd = cn
	be = c9
av:
	fv = *(*int32)(unsafe.Add(a, uint32(i)))
	if fv <= 1073741823 {
		goto b7
	}
	bi = b + 140
	d = bb
	e = bc
	c = bd
	g = be
m:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto ax
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fQ {
		goto ay
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fR
	if fR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	fS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[178])))
	dd = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[180])))
	mx = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dd, mx)
	a = m.M
	if bj == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		K = bj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
	K = bj
az:
	mB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mC = m.G21
	if mB == mC {
		goto b9
	}
	bk = K
	f0 = b + 116
	aG = 0
	f1 = -2147483648
ca:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	y = Fn9646(m, bk, f0, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	if aG == f2 {
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f3 {
		goto z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f4
	if f4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	f5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f5 {
		goto aA
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f6
	if f6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aA:
	if y == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mD = m.G35
	mE = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[178])))
	if g == mD {
		goto cb
	}
	gq = f7
	h = y
cc:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gr
	mZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[181])))
	m0 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, gq, di, m0)
	a = m.M
	if bm == gr {
		goto cd
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gs {
		aH = bm
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gs + 1
	aH = bm
aB:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	m4 = m.G50
	aI = Fn9646(m, m4, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto aC
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aC:
	dj = 430
	if aI == 0 {
		goto aD
	}
	f = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if f == 0 {
		goto aD
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(m5)+112))
	if dk == 0 {
		ej = cs
		ek = dj
		el = f
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gx {
		goto aE
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gy
	if gy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dl
	if dl != 0 {
		goto ce
	}
	dm = 0
	cI = dm
	cJ = dm
	cK = dm
cf:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto aF
	}
	pd = m.G23
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn9686(m, j0, pe)
	a = m.M
	if pf != 0 {
		goto cg
	}
	j1 = cI
	j2 = b
	j3 = h
	j4 = cJ
	j5 = dj
	j6 = d
	j7 = e
	j8 = c
	j9 = g
	ka = f
	kb = cK
ch:
	aO = j1
	aP = 0
	aQ = j2
	aR = j3
	aS = j4
	aT = j5
	aU = j6
	aV = j7
	aW = j8
	aX = j9
	aY = ka
	aZ = kb
h:
	kp = aO
	kq = 0
	kr = aP
	ks = aQ
	kt = aR
	ku = aS
	kv = aT
	kw = aU
	kx = aV
	ky = aW
	kz = aX
	kA = aY
	kB = aZ
ci:
	kC = kp
	kD = kq
	kE = kr
	kF = ks
	kG = kt
	kH = ku
	kI = kv
	kJ = kw
	kK = kx
	kL = ky
	kM = kz
	kN = kA
	kO = 0
	kP = kB
cj:
	bL = kC
	bM = kD
	bN = kE
	bO = kF
	bP = kG
	bQ = kH
	bR = kI
	bS = kJ
	bT = kK
	bU = kL
	bV = kM
	bW = kN
	bX = kO
	bY = 0
	bZ = kP
n:
	d4 = bM
	d5 = bN
	d6 = bO
	d7 = bL
	d8 = bP
	d9 = bQ
	ea = bR
	eb = bS
	ec = bT
	ed = bU
	ee = bV
	ef = bW
	eg = bX
	eh = bY
	ei = bZ
aG:
	s = d4
	t = d5
	u = d6
	U = ei
	V = d7
	W = d8
	X = d9
	Y = ea
	Z = eb
	aa = ec
	ab = ed
	ac = ee
	v = ef
	w = eg
	x = eh
a:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if cP == 0 {
		goto C
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k4 {
		goto C
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k5
	if k5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if cQ == 0 {
		goto D
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto D
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
D:
	if t == 0 {
		goto E
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < k8 {
		goto E
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = k9
	if k9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if v == 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < la {
		goto F
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lb
	if lb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if s == 0 {
		goto G
	}
	lc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lc {
		goto G
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ld
	if ld != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if cR == 0 {
		goto H
	}
	le = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < le {
		goto H
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lf
	if lf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	lg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lg {
		goto I
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lh
	if lh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if w == 0 {
		goto J
	}
	li = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < li {
		goto J
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lj
	if lj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	lk = m.G1
	Fn9652(m, lk+35075, Y, lk+2501)
	a = m.M
	b0 = 0
	al = u
	b1 = U
	b2 = V
	b3 = W
	b4 = X
	cS = Z
	cT = aa
	cU = ab
	b5 = ac
ck:
	if b5 == 0 {
		goto K
	}
	ll = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ll {
		goto K
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lm
	if lm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
K:
	if b3 == 0 {
		goto L
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ln {
		goto L
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lo
	if lo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
L:
	if b4 == 0 {
		goto M
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lp {
		goto M
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lq
	if lq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
M:
	if b1 == 0 {
		goto N
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lr {
		goto N
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ls
	if ls != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
N:
	if b2 == 0 {
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lt {
		goto O
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lu
	if lu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
O:
	lv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lv {
		goto aH
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lw
	if lw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aH:
	lx = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lx {
		goto aI
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ly
	if ly != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aI:
	lz = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lz {
		goto aJ
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lA
	if lA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(al)+96))
	if cV == 0 {
		goto P
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lB {
		goto P
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lC
	if lC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
P:
	cW = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if cW == 0 {
		goto Q
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lD {
		goto Q
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lE
	if lE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(al)+104))
	if cX == 0 {
		b6 = b0
		b7 = al
		goto l
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lF {
		b6 = b0
		b7 = al
		goto l
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lG
	if lG != 0 {
		b6 = b0
		b7 = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	b6 = b0
	b7 = al
	goto l
o:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	G = ch
	H = eR
	I = ci
	goto x
cl:
	if aD == 0 {
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eK {
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eL
	if eL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
an:
	switch l2 {
	case 0:
		goto cm
	case 1:
		c2 = b8
		c3 = 0
		goto aK
	case 2:
		ey = b8
		goto aL
	case 3:
		goto cn
	default:
		goto bR
	}
ao:
	lK = m.G1
	lL = Fn9778(m, l3, l1+l2<<2, b+112, b+96, l2, cY, lK+35084)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if lL < 0 {
		goto cl
	}
	if aD != 0 {
		b9 = aD
		goto co
	}
	lM = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < eq {
		goto cp
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = eq + 1
cp:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	b9 = er
co:
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if es != 0 {
		ca = es
		goto cq
	}
	lO = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < et {
		goto cr
	}
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lP))) = et + 1
cr:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	ca = eu
cq:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ev != 0 {
		G = b9
		H = ev
		I = ca
		goto x
	}
	lQ = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < ew {
		ch = b9
		ci = ca
		goto o
	}
	lR = m.G5
	*(*int32)(unsafe.Add(a, uint32(lR))) = ew + 1
	ch = b9
	ci = ca
	goto o
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ep {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ep + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
	goto ao
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eo {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eo + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	goto ap
bQ:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	en = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < en {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = en + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	goto aq
aM:
	if c4 != 0 {
		G = cd
		H = c4
		I = ce
		goto x
	}
	lW = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < eH {
		ch = cd
		ci = ce
		goto o
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = eH + 1
	ch = cd
	ci = ce
	goto o
aN:
	lU = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < eF {
		goto cv
	}
	lV = m.G5
	*(*int32)(unsafe.Add(a, uint32(lV))) = eF + 1
cv:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	cd = eD
	c4 = eE
	ce = eG
	goto aM
cm:
	lS = m.G5
	eB = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < eB {
		goto cw
	}
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(lT))) = eB + 1
cw:
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = eC
	eE = 0
	goto aN
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eA {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eA + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	if c3 == 0 {
		eD = a4
		eE = c2
		goto aN
	}
	cd = a4
	c4 = c2
	ce = c3
	goto aM
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ez {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	c2 = ey
	c3 = cc
	goto aK
cn:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ex {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ex + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	ey = cb
	goto aL
bS:
	eI = a5 + 5883
	goto bT
bU:
	eJ = 0
	goto bV
aO:
	a3 = 0
	s = kZ
	t = k0
	u = b
	U = a3
	V = a3
	W = a3
	X = a3
	Y = k1
	Z = I
	aa = G
	ab = H
	ac = a3
	v = k2
	w = k3
	x = a3
	goto a
aP:
	kZ = kV
	k0 = kW
	k1 = kX
	k2 = kY
	k3 = 0
	goto aO
e:
	kU = 0
	kV = kU
	kW = a1
	kX = a2
	kY = kU
	goto aP
aQ:
	a1 = 0
	a2 = 424
	goto e
bZ:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cA
	}
	l8 = m.G16
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, eZ, l9)
	a = m.M
	if ma == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	e0 = Fn9665(m, c5)
	a = m.M
	if e0 == 0 {
		goto aQ
	}
	J = e0
	goto ar
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < e1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = e1 + 1
cB:
	e2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e2 + 1
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto aR
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	e5 = cj
	e6 = b + 112
	a7 = c6
	e7 = 4
	goto b1
p:
	kR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kR {
		goto aS
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kS
	if kS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kT
	pq = Fn9820(m)
	a = m.M
	if pq != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	pr = m.G1
	ps = m.G22
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_Format(m, pt, pr+45284, b+80)
	a = m.M
cD:
	kV = kT
	kW = aE
	kX = am
	kY = cO
	goto aP
aT:
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	bi = fH
	d = fI
	e = fJ
	c = fK
	g = fL
	goto m
b7:
	fE = fv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	fF = b + 140
	if fE != 0 {
		bi = fF
		d = bb
		e = bc
		c = bd
		g = be
		goto m
	}
	fG = i
	fH = fF
	fI = bb
	fJ = bc
	fK = bd
	fL = be
	goto aT
b3:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n == 0 {
		a1 = cl
		a2 = am
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		goto aU
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aU:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	aE = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aE != 0 {
		goto cE
	}
	cM = mp + 21920
	cN = 0
	cO = fy
	goto p
au:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fr + 1
	bb = fs
	bc = ft
	bd = fu
	be = dc
	goto av
cF:
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cG:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	fo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fo {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fp {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fp + 1
cI:
	db = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= fq {
		bb = co
		bc = ba
		bd = cp
		be = db
		goto av
	}
	fr = fq
	fs = co
	ft = ba
	fu = cp
	dc = db
	goto au
at:
	if a9 < 5 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	mi = m.G1
	mj = m.G22
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+104371, b+48)
	a = m.M
	a1 = cl
	a2 = am
	goto e
b2:
	fk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fk == 4 {
		goto cF
	}
	a9 = fk
	goto at
cJ:
	da = 0
	if a9 < da {
		a1 = da
		a2 = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	fl = m.G1
	if a9 == 1 {
		goto cK
	}
	fm = 21920
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fl + fm
	mm = m.G22
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, fl+45284, b+64)
	a = m.M
	a1 = da
	a2 = am
	goto e
cK:
	fm = 104833
	goto cL
cE:
	mr = m.G1
	fz = 0
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bg == 0 {
		cM = mr + 104833
		cN = 1
		cO = fz
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	ms = m.G1
	aF = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		cM = ms + 21920
		cN = 2
		cO = fz
		goto p
	}
	mt = m.G1
	bh = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bh == 0 {
		cM = mt + 21920
		cN = 3
		cO = aF
		goto p
	}
	fA = 0
	mu = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	mv = Fn9819(m, mu, 4)
	a = m.M
	if !(fA <= mv) {
		kZ = bh
		k0 = aE
		k1 = am
		k2 = aF
		k3 = fA
		goto aO
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(fB <= 1073741823) {
		bi = b + 132
		d = aE
		e = bg
		c = aF
		g = bh
		goto m
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	fD = b + 132
	if fC == 0 {
		fG = n
		fH = fD
		fI = aE
		fJ = bg
		fK = aF
		fL = bh
		goto aT
	}
	bi = fD
	d = aE
	e = bg
	c = aF
	g = bh
	goto m
A:
	T = 0
	s = T
	t = T
	u = b
	U = T
	V = T
	W = T
	X = T
	Y = 426
	Z = d
	aa = e
	ab = c
	ac = g
	v = T
	w = T
	x = T
	goto a
b8:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto cM
	}
	my = m.G16
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fU, mz)
	a = m.M
	if mA == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fV = Fn9665(m, dd)
	a = m.M
	if fV == 0 {
		goto A
	}
	K = fV
	goto az
b9:
	de = *(*int32)(unsafe.Add(a, uint32(K)+8))
	df = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fW {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fW + 1
cN:
	fX = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fX {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fX + 1
cO:
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aV:
	bk = de
	f0 = b + 112
	aG = df
	f1 = 1
	goto ca
cb:
	mF = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[182])))
	mG = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, f7, dg, mG)
	a = m.M
	if bl == 0 {
		goto cP
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f8 {
		L = bl
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f8 + 1
	L = bl
aW:
	mM = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[183])))
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if gc == 0 {
		goto cQ
	}
	mO = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, L, gb)
	a = m.M
	an = mO
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	mQ = m.G35
	gd = 428
	if an != 0 {
		goto cS
	}
	ao = 0
	s = L
	t = ao
	u = b
	U = ao
	V = ao
	W = y
	X = ao
	Y = gd
	Z = d
	aa = e
	ab = c
	ac = mQ
	v = ao
	w = ao
	x = ao
	goto a
cP:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aX
	}
	mH = m.G16
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.G35
	mK = m.Env.PyErr_GivenExceptionMatches(m, f9, mI)
	a = m.M
	if mK != 0 {
		goto cT
	}
	ad = 0
	s = ad
	t = ad
	u = b
	U = ad
	V = ad
	W = y
	X = ad
	Y = 428
	Z = d
	aa = e
	ab = c
	ac = mJ
	v = ad
	w = ad
	x = ad
	goto a
aX:
	mL = m.G35
	ga = Fn9665(m, dg)
	a = m.M
	if ga != 0 {
		L = ga
		goto aW
	}
	ae = 0
	s = ae
	t = ae
	u = b
	U = ae
	V = ae
	W = y
	X = ae
	Y = 428
	Z = d
	aa = e
	ab = c
	ac = mL
	v = ae
	w = ae
	x = ae
	goto a
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cQ:
	mP = m.Env.PyObject_GetAttr(m, L, gb)
	a = m.M
	an = mP
	goto cR
cS:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gg = b + 116
	gh = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[184])))
	dh = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[185])))
	if dh != mR {
		goto cU
	}
	gi = 24
cV:
	gj = *(*int32)(unsafe.Add(a, uint32(cq+gi)))
	if gj == 0 {
		goto aZ
	}
	mU = m.T0[gj].(func(*base.Module, int32, int32, int32, int32) int32)(m, cq, gg, -2147483646, 0)
	a = m.M
	cr = mU
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cr
	gk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gk {
		goto a0
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gl
	if gl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gm
	mW = m.G35
	if cr != 0 {
		goto cX
	}
	ap = 0
	s = ap
	t = gm
	u = b
	U = ap
	V = ap
	W = y
	X = ap
	Y = gd
	Z = d
	aa = e
	ab = c
	ac = mW
	v = ap
	w = ap
	x = ap
	goto a
aZ:
	mV = m.Env.PyObject_VectorcallDict(m, cq, gg, int32(-2147483646), int32(0))
	a = m.M
	cr = mV
	goto cW
cU:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+85)))
	if mS&8 == 0 {
		goto aZ
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dh)+28))
	gi = mT
	goto cV
cX:
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		goto a1
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[178])))
	gq = mY
	h = cr
	goto cc
B:
	a0 = 0
	s = a0
	t = ej
	u = b
	U = a0
	V = a0
	W = h
	X = a0
	Y = ek
	Z = d
	aa = e
	ab = c
	ac = g
	v = el
	w = a0
	x = a0
	goto a
a2:
	kQ = 0
	ej = kQ
	ek = 430
	el = kQ
	goto B
cd:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cY
	}
	m1 = m.G16
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, gt, m2)
	a = m.M
	if m3 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gu = Fn9665(m, di)
	a = m.M
	if gu == 0 {
		goto a2
	}
	aH = gu
	goto aB
aD:
	ej = cs
	ek = dj
	el = 0
	goto B
aF:
	kc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kc {
		goto a3
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kd
	if kd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	ke = 452
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[186])))
	ak = Fn9644(m, ph)
	a = m.M
	if ak == cL {
		bK = cL
		goto i
	}
	pi = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[187])))
	pj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if kg == 0 {
		goto cZ
	}
	pk = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, ak, kf)
	a = m.M
	aC = pk
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	if aC != 0 {
		goto c1
	}
	kh = 0
	kC = cI
	kD = kh
	kE = cL
	kF = b
	kG = h
	kH = cJ
	kI = ke
	kJ = d
	kK = e
	kL = c
	kM = g
	kN = kh
	kO = ak
	kP = cK
	goto cj
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ce:
	gz = b + 116
	dn = 0
	do = dn
	dp = dl
	dq = dn
	dr = dn
	af = do
	j = dp
	bn = dq
	aJ = dr
c2:
	if bn == 0 {
		goto R
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gA {
		goto R
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gB
	if gB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
R:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if gE == gC {
		goto c3
	}
	l = m.T0[gE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto c4
	}
	Fn9798(m)
	a = m.M
c5:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	s = bH
	t = bH
	u = b
	U = aJ
	V = af
	W = h
	X = j
	Y = 431
	Z = d
	aa = e
	ab = c
	ac = g
	v = f
	w = bH
	x = bH
	goto a
a4:
	jZ = 0
	d4 = jW
	d5 = jX
	d6 = b
	d7 = af
	d8 = h
	d9 = j
	ea = jY
	eb = d
	ec = e
	ed = c
	ee = g
	ef = f
	eg = jZ
	eh = jZ
	ei = l
	goto aG
a5:
	jV = 0
	jW = jV
	jX = jV
	jY = 432
	goto a4
a6:
	jW = jT
	jX = jU
	jY = 432
	goto a4
a7:
	kp = k
	kq = 0
	kr = jS
	ks = b
	kt = h
	ku = j
	kv = 433
	kw = d
	kx = e
	ky = c
	kz = g
	kA = f
	kB = l
	goto ci
a8:
	jL = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = at
	if cH == 0 {
		goto S
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jM {
		goto S
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jN
	if jN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
S:
	if p == 0 {
		goto T
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto T
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if q == 0 {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jQ {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jR
	if jR != 0 {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bL = k
	bM = bC
	bN = bD
	bO = b
	bP = h
	bQ = j
	bR = bE
	bS = d
	bT = e
	bU = c
	bV = g
	bW = f
	bX = bF
	bY = bG
	bZ = l
	goto n
b:
	bC = ay
	bD = az
	bE = aA
	bF = aB
	bG = 0
	goto a8
c6:
	jK = 0
	ay = jK
	az = jK
	aA = 435
	aB = au
	goto b
a9:
	nr = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[188])))
	ns = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ns)+72))
	if g9 == 0 {
		goto c7
	}
	nt = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, aq, g8)
	a = m.M
	C = nt
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	if C == 0 {
		jS = dt
		goto a7
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ba:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hc
	nv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nw = m.G21
	if nv == nw {
		goto c9
	}
	ag = hc
	ct = C
	cu = -2147483646
	cv = gz
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ny
	bs = Fn9646(m, ct, cv, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	if ag == 0 {
		goto V
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hh {
		goto V
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hi
	if hi != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hj {
		goto bb
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hk
	if hk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bb:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	if bs == dz {
		jS = dz
		goto a7
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hl {
		goto bc
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hm
	if hm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	dA = nz
da:
	as = *(*int32)(unsafe.Add(a, uint32(dA)))
	if as == 0 {
		goto db
	}
	nA = m.G5
	if as != nA {
		goto dc
	}
db:
	hn = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if hn != 0 {
		dA = hn
		goto da
	}
	dB = 0
	at = dB
	p = dB
	q = dB
dd:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	hr = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[178])))
	dD = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[182])))
	nD = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nC, dD, nD)
	a = m.M
	if bt == hq {
		goto de
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		P = bt
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hs + 1
	P = bt
bd:
	nH = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[190])))
	nI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hw == 0 {
		goto df
	}
	nJ = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, P, hv)
	a = m.M
	D = nJ
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D == 0 {
		E = P
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hx {
		goto be
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hy
	if hy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
be:
	nL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nM = m.G21
	if nL == nM {
		goto dh
	}
	hD = 0
	bu = D
	hE = -2147483646
	hF = gz
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hD
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nO
	bv = Fn9646(m, bu, hF, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	cy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cy == 0 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hG {
		goto W
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hH
	if hH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hI {
		goto bf
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hJ
	if hJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bf:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hK
	if bv == hK {
		goto dj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hL {
		goto bg
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hM
	if hM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bg:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hN
	if p == hN {
		goto X
	}
	hO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hO {
		goto X
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hP
	if hP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if at == 0 {
		goto Y
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hQ {
		goto Y
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hR
	if hR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	hS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hS {
		goto Z
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hT
	if hT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[182])))
	ah = Fn9644(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	dE = 450
	dF = 0
	if ah == dF {
		aO = k
		aP = dF
		aQ = b
		aR = h
		aS = j
		aT = dE
		aU = d
		aV = e
		aW = c
		aX = g
		aY = f
		aZ = l
		goto h
	}
	nR = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[192])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hV == 0 {
		goto dk
	}
	nT = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, ah, hU)
	a = m.M
	A = nT
dl:
	if A == 0 {
		aO = k
		aP = dF
		aQ = b
		aR = h
		aS = j
		aT = dE
		aU = d
		aV = e
		aW = c
		aX = g
		aY = f
		aZ = l
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = iX + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	dW = m.Env.PyObject_VectorcallMethod(m, o7, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dW
	iY = *(*int32)(unsafe.Add(a, uint32(A)))
	if iY < 1073741824 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
aa:
	if dW == 0 {
		j1 = k
		j2 = b
		j3 = h
		j4 = j
		j5 = dE
		j6 = d
		j7 = e
		j8 = c
		j9 = g
		ka = f
		kb = l
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i2 {
		goto bi
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i3
	if i3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	b0 = dW
	al = b
	b1 = l
	b2 = k
	b3 = h
	b4 = j
	cS = d
	cT = e
	cU = c
	b5 = g
	goto ck
c3:
	nm = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nm
	nn = m.G1
	no = m.G12
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_Format(m, np, nn+26848, b+32)
	a = m.M
	goto c5
c4:
	if aJ == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gH
	gI = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[178])))
	ds = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[182])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, m6, ds, m7)
	a = m.M
	if bo == gH {
		goto do
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		N = bo
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ + 1
	N = bo
bj:
	nb = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[192])))
	nc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if gN == 0 {
		goto dp
	}
	nd = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, N, gM)
	a = m.M
	O = nd
dq:
	if O != 0 {
		goto dr
	}
	jT = N
	jU = 0
	goto a6
do:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto ds
	}
	m8 = m.G16
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_GivenExceptionMatches(m, gK, m9)
	a = m.M
	if na == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	gL = Fn9665(m, ds)
	a = m.M
	if gL == 0 {
		goto a5
	}
	N = gL
	goto bj
dp:
	ne = m.Env.PyObject_GetAttr(m, N, gM)
	a = m.M
	O = ne
	goto dq
dr:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto bk
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gQ + 1
dt:
	aK = Fn9802(m, d, l)
	a = m.M
	if aK != 0 {
		goto du
	}
	gR = 0
dv:
	d4 = gR
	d5 = O
	d6 = b
	d7 = af
	d8 = h
	d9 = j
	ea = 432
	eb = d
	ec = e
	ed = c
	ee = g
	ef = f
	eg = 0
	eh = 0
	ei = l
	goto aG
dw:
	gS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gS {
		goto bl
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gT
	if gT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[194])))
	gU = 0
	k = m.Env.PyObject_VectorcallMethod(m, ng, b+112, int32(-2147483645), gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if bp == gU {
		goto ac
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gV {
		goto ac
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gW
	if gW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto bn
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bn:
	dt = 0
	if k != 0 {
		goto dx
	}
	jT = 0
	jU = dt
	goto a6
du:
	aL = Fn9802(m, aK, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	if aL != 0 {
		goto dw
	}
	gR = aK
	goto dv
dx:
	if af == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g3
	g4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[178])))
	du = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[195])))
	ni = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nh, du, ni)
	a = m.M
	if bq == g3 {
		goto dy
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	aq = bq
	goto a9
dy:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto bo
	}
	nj = m.G16
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, g6, nk)
	a = m.M
	if nl != 0 {
		goto dA
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g7
	aO = k
	aP = g7
	aQ = b
	aR = h
	aS = j
	aT = 433
	aU = d
	aV = e
	aW = c
	aX = g
	aY = f
	aZ = l
	goto h
bo:
	dv = Fn9665(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dv
	if dv != 0 {
		aq = dv
		goto a9
	}
	aO = k
	aP = dt
	aQ = b
	aR = h
	aS = j
	aT = 433
	aU = d
	aV = e
	aW = c
	aX = g
	aY = f
	aZ = l
	goto h
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
c7:
	nu = m.Env.PyObject_GetAttr(m, aq, g8)
	a = m.M
	C = nu
	goto c8
c9:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	br = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd + 1
dB:
	he = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < he {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = he + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	dw = 3
	dx = b + 112
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		ag = br
		ct = aM
		cu = dw
		cv = dx
		goto U
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hg
	if hg != 0 {
		ag = br
		ct = aM
		cu = dw
		cv = dx
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ag = br
	ct = aM
	cu = dw
	cv = dx
	goto U
dc:
	ho = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ho {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ho + 1
dD:
	dC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hp {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hp + 1
dE:
	nB = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	at = as
	p = dC
	q = nB
	goto dd
j:
	goto c6
d:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cG = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = at
	if cG == jC {
		goto ae
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jE {
		goto ae
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jF
	if jF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ae:
	if p == 0 {
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto af
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if q == 0 {
		goto ag
	}
	jI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jI {
		goto ag
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jJ
	if jJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	d2 = m.T0[dk].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	if d2 == 0 {
		cI = k
		cJ = j
		cK = l
		goto cf
	}
	do = k
	dp = d2
	dq = j
	dr = l
	af = do
	j = dp
	bn = dq
	aJ = dr
	goto c2
bp:
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
	ax = jA
	goto d
q:
	jq = m.G1
	Fn9652(m, jq+35075, 435, jq+2501)
	a = m.M
	Fn9653(m, ar, b+140, b+132, b+136)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jr = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jr {
		goto bq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = js
	if js != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jt = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
br:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jv
	jw = b + 136
	cF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cF == jv {
		ax = jw
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jx {
		ax = jw
		goto d
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jy
	jz = b + 136
	if jy != 0 {
		ax = jz
		goto d
	}
	jA = jz
	jB = cF
	goto bp
bs:
	jp = 0
	ay = jp
	az = jp
	aA = 446
	aB = au
	goto b
bt:
	ay = 0
	az = jo
	aA = 446
	aB = au
	goto b
bu:
	ay = jn
	az = 0
	aA = 446
	aB = au
	goto b
bv:
	ay = jl
	az = jm
	aA = 446
	aB = 0
	goto b
k:
	jo = 0
	goto bt
dF:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jc = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jc {
		goto bw
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jd
	if jd != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < je {
		goto bx
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jf
	if jf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
bx:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jg
	jh = b + 140
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cE == jg {
		ax = jh
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ji {
		ax = jh
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jj
	jk = b + 140
	if jj != 0 {
		ax = jk
		goto d
	}
	jA = jk
	jB = cE
	goto bp
ah:
	o9 = m.Env.PyThreadState_Get(m)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9687(m, o9, pa, pb, pc)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	ay = aN
	az = aN
	aA = 449
	aB = aN
	goto b
f:
	if B == 0 {
		jn = o
		goto bu
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
by:
	i8 = 0
	i9 = Fn9803(m, j, B)
	a = m.M
	if i8 <= i9 {
		goto dG
	}
	ay = 0
	az = i8
	aA = 446
	aB = B
	goto b
dH:
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iT != 0 {
		goto dI
	}
	i5 = i4
dJ:
	o8 = m.Env.PyLong_FromLong(m, i5+-1)
	a = m.M
	B = o8
	goto f
dk:
	o5 = m.Env.PyObject_GetAttr(m, ah, hU)
	a = m.M
	A = o5
	goto dl
c:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hY
	cA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cA == hY {
		goto ai
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hZ {
		goto ai
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = h0
	if h0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ai:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h1
	if E == h1 {
		goto aj
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h2 {
		goto aj
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h3
	if h3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cB == 0 {
		goto ak
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto ak
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = h5
	if h5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ak:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	cC = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	nU = m.G78
	if cC == au {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nU)))
	if av == ai {
		goto q
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nV)+84))
	if h6&67108864 == 0 {
		goto dK
	}
	nW = Fn9670(m, av, ai)
	a = m.M
	dJ = nW
bz:
	if dJ != 0 {
		goto q
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	dK = n4
dL:
	if dK == 0 {
		goto j
	}
	ib = dK
dM:
	n5 = m.G67
	aw = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n5)))
	if aw == aj {
		goto al
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(n6)+84))
	if ic&67108864 == 0 {
		goto dN
	}
	n7 = Fn9670(m, aw, aj)
	a = m.M
	dO = n7
bA:
	if dO == 0 {
		goto j
	}
al:
	cD = m.G1
	Fn9652(m, cD+35075, 435, cD+2501)
	a = m.M
	Fn9653(m, ar, b+136, b+132, b+140)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[178])))
	dP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[182])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if bx == 0 {
		goto dO
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ii {
		Q = bx
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ii + 1
	Q = bx
bB:
	ok = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[196])))
	ol = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	im = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if im == 0 {
		goto dP
	}
	om = m.T0[im].(func(*base.Module, int32, int32) int32)(m, Q, il)
	a = m.M
	r = om
dQ:
	if r == 0 {
		jo = Q
		goto bt
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto bC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bC:
	oo = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[197])))
	op = m.G5
	if by != op {
		goto dR
	}
	oq = m.G5
	if r != oq {
		goto r
	}
	bz = 1
s:
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < is {
		goto bD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bD:
	if bz == 0 {
		goto ah
	}
	iu = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[178])))
	dS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[182])))
	oB = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oA, dS, oB)
	a = m.M
	if bA == 0 {
		goto dS
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iv {
		S = bA
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iv + 1
	S = bA
bE:
	oF = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[192])))
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iz == 0 {
		goto dT
	}
	oH = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, S, iy)
	a = m.M
	z = oH
dU:
	if z != 0 {
		goto dV
	}
	iA = 0
	bC = iA
	bD = iA
	bE = 446
	bF = au
	bG = S
	goto a8
de:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto bF
	}
	nE = m.G16
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, ht, nF)
	a = m.M
	if nG != 0 {
		goto dW
	}
	E = 0
	goto c
bF:
	hu = Fn9665(m, dD)
	a = m.M
	if hu != 0 {
		P = hu
		goto bd
	}
	E = 0
	goto c
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
df:
	nK = m.Env.PyObject_GetAttr(m, P, hv)
	a = m.M
	D = nK
	goto dg
dh:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hz + 1
dX:
	hA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hA + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	hB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hB {
		goto bG
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hC
	if hC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bG:
	hD = cw
	bu = cx
	hE = 3
	hF = b + 112
	goto di
dj:
	bw = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cz == bw {
		E = bw
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hW {
		E = bw
		goto c
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hX
	if hX != 0 {
		E = bw
		goto c
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = bw
	goto c
dK:
	nX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+84))
	if -1 < nY {
		goto t
	}
	if -1 < h6 {
		goto t
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if nZ&1073741824 == 0 {
		goto t
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if n0&64 == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)+172))
	if dG == 0 {
		goto dZ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if h7 < 1 {
		ib = cC
		goto dM
	}
	dH = dG + 16
	h8 = h7
d0:
	n1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if n1 == ai {
		goto q
	}
	h9 = h8 + -1
	if h9 == 0 {
		dK = cC
		goto dL
	}
	dH = dH + 4
	h8 = h9
	goto d0
t:
	n3 = m.Env.PyErr_GivenExceptionMatches(m, av, ai)
	a = m.M
	dJ = n3
	goto bz
dZ:
	dI = av
d1:
	if dI == 0 {
		goto d2
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dI)+128))
	if ia == ai {
		goto q
	}
	dI = ia
	goto d1
d2:
	n2 = m.G18
	dJ = base.B2i32(ai == n2)
	goto bz
dN:
	n8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+84))
	if -1 < n9 {
		goto u
	}
	if -1 < ic {
		goto u
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if oa&1073741824 == 0 {
		goto u
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ob&64 == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if dL == 0 {
		goto d3
	}
	id = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if id < 1 {
		goto j
	}
	dM = dL + 16
	ie = id
d4:
	oc = *(*int32)(unsafe.Add(a, uint32(dM)))
	if oc == aj {
		goto al
	}
	ig = ie + -1
	if ig == 0 {
		goto j
	}
	dM = dM + 4
	ie = ig
	goto d4
u:
	oe = m.Env.PyErr_GivenExceptionMatches(m, aw, aj)
	a = m.M
	dO = oe
	goto bA
d3:
	dN = aw
d5:
	if dN == 0 {
		goto d6
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dN)+128))
	if ih != aj {
		dN = ih
		goto d5
	}
	goto al
d6:
	od = m.G18
	dO = base.B2i32(aj == od)
	goto bA
dO:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto d7
	}
	oh = m.G16
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, ij, oi)
	a = m.M
	if oj == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	ik = Fn9665(m, dP)
	a = m.M
	if ik == 0 {
		goto bs
	}
	Q = ik
	goto bB
dP:
	on = m.Env.PyObject_GetAttr(m, Q, il)
	a = m.M
	r = on
	goto dQ
d8:
	oz = m.Env.PyUnicode_Equal(m, r, by)
	a = m.M
	bz = base.B2i32(oz != 0)
	goto s
r:
	R = m.Env.PyObject_RichCompare(m, r, by, int32(2))
	a = m.M
	if R == 0 {
		jn = r
		goto bu
	}
	ou = m.G9
	if R == ou {
		goto bH
	}
	ov = m.G10
	if R == ov {
		goto bH
	}
	ow = m.G5
	if R != ow {
		goto d9
	}
bH:
	ox = m.G9
	dR = base.B2i32(R == ox)
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ip {
		goto bI
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iq
	if iq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bI:
	ir = 0
	if ir <= dR {
		bz = dR
		goto s
	}
	jl = r
	jm = ir
	goto bv
dR:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	or = m.G29
	if dQ == or {
		goto r
	}
	os = m.G28
	if dQ != os {
		goto eb
	}
	if r != by {
		goto r
	}
	bz = 1
	goto s
eb:
	ot = m.G27
	if dQ != ot {
		goto r
	}
	if r != by {
		goto d8
	}
	bz = 1
	goto s
d9:
	oy = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dR = oy
	goto ea
dS:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto ec
	}
	oC = m.G16
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, iw, oD)
	a = m.M
	if oE == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	ix = Fn9665(m, dS)
	a = m.M
	if ix == 0 {
		goto k
	}
	S = ix
	goto bE
dT:
	oI = m.Env.PyObject_GetAttr(m, S, iy)
	a = m.M
	z = oI
	goto dU
dV:
	iB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iB {
		goto bJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iC
	if iC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bJ:
	iD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iD {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iD + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	F = m.Env.PyObject_VectorcallMethod(m, oK, b+112, int32(-2147483646), int32(0))
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iE {
		goto am
	}
	dT = iE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		iG = dT
		goto ee
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iF {
		goto am
	}
	iG = iF
ee:
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iH
	if iH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	if F == 0 {
		goto k
	}
	oL = m.G9
	if F == oL {
		goto bK
	}
	oM = m.G10
	if F == oM {
		goto bK
	}
	oN = m.G5
	if F != oN {
		goto ef
	}
bK:
	oO = m.G9
	iK = base.B2i32(F == oO)
eg:
	iL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iL {
		goto bL
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iM
	if iM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bL:
	if iK == 0 {
		goto ah
	}
	iN = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[178])))
	dU = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[181])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dU, oQ)
	a = m.M
	if bB == 0 {
		goto eh
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iO {
		o = bB
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iO + 1
	o = bB
bM:
	iR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oU = m.G28
	oV = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[199])))
	if iR != oU {
		goto ei
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dV&1 == 0 {
		goto ej
	}
	oW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	B = oW
	goto f
ef:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iJ < iI {
		jl = F
		jm = iI
		goto bv
	}
	iK = iJ
	goto eg
eh:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto ek
	}
	oR = m.G16
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, iP, oS)
	a = m.M
	if oT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	iQ = Fn9665(m, dU)
	a = m.M
	if iQ == 0 {
		goto k
	}
	o = iQ
	goto bM
ei:
	o2 = m.G29
	if iR != o2 {
		goto el
	}
	pz = *(*float64)(unsafe.Add(a, uint32(o)+8))
	o3 = m.Env.PyFloat_FromDouble(m, base.F64_add(pz, float64(-1)))
	a = m.M
	B = o3
	goto f
ej:
	iT = dV & 2
	iU = int32(uint32(dV) >> 3)
	if iU == 1 {
		goto dH
	}
	if iU != 2 {
		goto em
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	lH = px<<30 | py
	if iT != 0 {
		goto en
	}
	lI = lH
eo:
	oX = m.Env.PyLong_FromLongLong(m, lI+-1)
	a = m.M
	B = oX
	goto f
em:
	oY = m.G28
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+48))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	o1 = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, o, iS)
	a = m.M
	B = o1
	goto f
en:
	lI = 0 - lH
	goto eo
el:
	o4 = m.Env.PyNumber_Subtract(m, o, iS)
	a = m.M
	B = o4
	goto f
dn:
	dX = iY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX == 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	i0 = dX
eq:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i1
	if i1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto aa
ep:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iZ {
		goto aa
	}
	i0 = iZ
	goto eq
dI:
	i5 = 0 - i4
	goto dJ
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ja {
		goto bN
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jb
	if jb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bN:
	if i9 != 0 {
		goto dF
	}
	goto ah
i:
	aO = cI
	aP = bK
	aQ = b
	aR = h
	aS = cJ
	aT = ke
	aU = d
	aV = e
	aW = c
	aX = g
	aY = 0
	aZ = cK
	goto h
cZ:
	pl = m.Env.PyObject_GetAttr(m, ak, kf)
	a = m.M
	aC = pl
	goto c0
c1:
	ki = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ki {
		goto bO
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kj
	if kj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bO:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d3
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	po = m.G78
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	bI = Fn9646(m, pp, b+116, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d3
	kk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kk {
		goto bP
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kl
	if kl != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bP:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = km
	if bI == km {
		bK = d3
		goto i
	}
	bJ = 0
	Fn9696(m, bI, bJ, bJ)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kn {
		bK = bJ
		goto i
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ko
	if ko != 0 {
		bK = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bK = bJ
	goto i
}
func Fn11335(m *base.Module, l0 int32) int32 {
	a := m.M
	var ra, e, rb, f4, rc, rd, re, f5, f6, dp, d9, f7, f8, f9, ga, gb int32
	var gc, ea, rf, rg, rh, ri, eb, gd, ec, ge, rj, gf, ed, rk, gg, rl int32
	var gh, gi, gj, gk, gl, gm, gn, ee, W, b9, gp, gq, ef, rm, rn, bJ int32
	var dq, bj, ro, rp, gr, gs, rq, gt, gu, eg, ca, rr, rs, eh, dr, ei int32
	var ej, ds, dt, ek, el, du, em, rt, ru, gv, gw, dv, rv, dw, gx, gy int32
	var rw, gz, gA, en, dx, gB, gC, gD, eo, ep, gE, gF, gG, gH, gI, eq int32
	var rx, ry, rz, gJ, rA, gK, cb, gL, gM, gN, gO, rB, rC, gP, rD, rE int32
	var rF, er, rG, gQ, rH, gR, rI, cc, cd, gS, gT, gU, gV, gW, rJ, gX int32
	var rK, rL, rM, rN, es, rO, rP, rQ, rR, et, rS, rT, gY, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, bK, r9, as, sa int32
	var sb, sc, sd, se, sf, sg, bL, bk, sh, si, sj, sk, sl, sm, eu, gZ int32
	var bM, sn, so, sp, g0, g1, g2, g3, g4, g5, sq, sr, bl, g6, ss, g7 int32
	var bN, g8, st, su, sv, g9, ha, hb, hc, ev, sw, sx, bO, hd, sy, sz int32
	var sA, he, hf, hg, ew, sB, sC, bP, hh, sD, sE, sF, hi, hj, hk, ce int32
	var sG, sH, bQ, hl, sI, sJ, sK, hm, hn, ho, sL, sM, bm, hp, sN, sO int32
	var bR, bS, hq, hr, hs, ht, hu, hv, sP, sQ, sR, hw, hx, Y, sS, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, s1, s2, bT, hy, hz, s3, s4, s5, hA int32
	var hB, s6, s7, at, s8, hC, s9, hD, ta, tb, X, ex, hE, hF, hG, tc int32
	var td, cf, te, tf, dy, hH, hI, hJ, hK, hL, hM, hN, hO, tg, th, bU int32
	var hP, L, hQ, hR, hS, G, hT, hU, hV, ey, bV, H, ez, hW, ti, tj int32
	var x, hX, hY, tk, tl, hZ, h0, eA, J, tm, tn, h1, h2, h3, to, tp int32
	var h4, h5, h6, cg, tq, tr, ts, tt, au, tu, tv, eB, h7, tw, tx, ty int32
	var h8, h9, eC, ch, tz, tA, tB, tC, ah, tD, tE, tF, tG, tH, ia, tI int32
	var tJ, ib, ic, id, eD, ci, tK, tL, tM, tN, av, tO, tP, tQ, tR, ie int32
	var tS, tT, ig, ih, ii, eE, cj, tU, tV, tW, tX, aw, tY, tZ, t0, t1 int32
	var ij, t2, t3, ik, il, im, in, t4, t5, ax, t6, io, t7, ip, t8, t9 int32
	var ay, iq, ir, ua, ub, uc, is, ud, ue, it, iu, iv, iw, uf, ug, az int32
	var uh, ix, iy, iz, iA, ui, uj, uk, iB, iC, iD, iE, iF, iG, iH, iI int32
	var ul, um, aA, un, iJ, uo, iK, up, uq, bn, eF, iL, iM, N, iN, iO int32
	var iP, dz, g, dA, iQ, iR, eG, p, eH, iS, ur, us, b, iT, iU, ut int32
	var uu, iV, iW, eI, ck, uv, uw, ux, uy, ai, uz, uA, eJ, iX, uB, uC int32
	var uD, iY, uE, uF, iZ, i0, i1, i2, eK, cl, uG, uH, uI, uJ, aB, uK int32
	var uL, uM, uN, i3, uO, uP, i4, i5, i6, i7, eL, cm, uQ, uR, uS, uT int32
	var aC, uU, uV, uW, uX, i8, uY, uZ, i9, ja, jb, jc, eM, cn, u0, u1 int32
	var u2, u3, aD, u4, u5, u6, u7, jd, u8, u9, je, jf, jg, jh, eN, co int32
	var va, vb, vc, vd, aE, ve, vf, vg, vh, ji, vi, vj, jj, jk, jl, jm int32
	var eO, cp, vk, vl, vm, vn, aF, vo, vp, vq, vr, jn, vs, vt, jo, jp int32
	var jq, jr, eP, cq, vu, vv, vw, vx, aG, vy, vz, vA, vB, js, vC, vD int32
	var jt, ju, jv, jw, eQ, cr, vE, vF, vG, vH, aH, vI, vJ, vK, vL, jx int32
	var vM, vN, jy, jz, jA, jB, vO, vP, jC, vQ, vR, jD, bo, vS, vT, vU int32
	var jE, vV, vW, jF, jG, jH, jI, eR, cs, vX, vY, vZ, v0, aI, v1, v2 int32
	var v3, v4, jJ, v5, v6, jK, jL, jM, jN, eS, ct, v7, v8, v9, wa, aj int32
	var wb, wc, eT, jO, wd, we, wf, jP, wg, wh, jQ, jR, jS, jT, eU, cu int32
	var wi, wj, wk, wl, aJ, wm, wn, wo, wp, jU, wq, wr, jV, jW, jX, jY int32
	var eV, cv, ws, wt, wu, wv, aK, ww, wx, wy, wz, jZ, wA, wB, j0, j1 int32
	var j2, j3, wC, wD, j4, wE, wF, j5, bp, wG, wH, wI, j6, wJ, wK, j7 int32
	var j8, j9, ka, eW, cw, wL, wM, wN, wO, aL, wP, wQ, wR, wS, kb, wT int32
	var wU, kc, kd, ke, kf, eX, cx, wV, wW, wX, wY, aM, wZ, w0, w1, w2 int32
	var kg, w3, w4, kh, ki, kj, kk, eY, cy, w5, w6, w7, w8, aN, w9, xa int32
	var xb, xc, kl, xd, xe, km, kn, ko, kp, eZ, cz, xf, xg, xh, xi, aO int32
	var xj, xk, xl, xm, kq, xn, xo, kr, ks, kt, ku, e0, cA, xp, xq, xr int32
	var xs, ak, xt, xu, e1, kv, xv, xw, xx, kw, xy, xz, kx, ky, kz, kA int32
	var e2, cB, xA, xB, xC, xD, al, xE, xF, e3, kB, xG, xH, xI, kC, xJ int32
	var xK, kD, kE, kF, kG, e4, cC, xL, xM, xN, xO, aP, xP, xQ, xR, xS int32
	var kH, xT, xU, kI, kJ, kK, kL, e5, cD, xV, xW, xX, xY, aQ, xZ, x0 int32
	var x1, x2, kM, x3, x4, kN, kO, kP, kQ, e6, cE, x5, x6, x7, x8, aR int32
	var x9, ya, yb, yc, kR, yd, ye, kS, kT, kU, kV, e7, cF, yf, yg, yh int32
	var yi, aS, yj, yk, yl, ym, kW, yn, yo, kX, kY, kZ, k0, yp, yq, bq int32
	var yr, k1, k2, ys, yt, yu, k3, k4, k5, k6, k7, k8, k9, la, yv, yw int32
	var bW, lb, lc, O, ld, le, lf, K, lg, lh, V, li, e8, lj, yx, yy int32
	var I, lk, yz, yA, ll, lm, e9, fa, Z, yB, yC, ln, lo, lp, yD, yE int32
	var lq, lr, ls, cG, yF, yG, yH, yI, br, yJ, lt, yK, yL, yM, lu, lv int32
	var fb, cH, yN, yO, yP, yQ, am, yR, yS, yT, yU, yV, lw, yW, yX, lx int32
	var ly, lz, lA, yY, yZ, aT, lB, lC, lD, lE, lF, lG, y0, lH, lI, lJ int32
	var lK, y1, y2, y3, lL, lM, lN, lO, lP, lQ, lR, lS, y4, y5, aU, y6 int32
	var lT, y7, lU, y8, y9, bs, lV, lW, lX, lY, P, lZ, l1, l2, o, l3 int32
	var l4, fc, cI, q, fd, l5, za, zb, c, l6, zc, zd, l7, l8, fe, cJ int32
	var ze, zf, zg, zh, an, zi, zj, ff, l9, zk, zl, zm, ma, zn, zo, mb int32
	var mc, md, me, fg, cK, zp, zq, zr, zs, aV, zt, zu, zv, zw, mf, zx int32
	var zy, mg, mh, mi, mj, fh, cL, zz, zA, zB, zC, aW, zD, zE, zF, zG int32
	var mk, zH, zI, ml, mm, mn, mo, fi, cM, zJ, zK, zL, zM, aX, zN, zO int32
	var zP, zQ, mp, zR, zS, mq, mr, ms, mt, fj, cN, zT, zU, zV, zW, aY int32
	var zX, zY, zZ, z0, mu, z1, z2, mv, mw, mx, my, fk, cO, z3, z4, z5 int32
	var z6, aZ, z7, z8, z9, Aa, mz, Ab, Ac, mA, mB, mC, mD, fl, cP, Ad int32
	var Ae, Af, Ag, a0, Ah, Ai, Aj, Ak, mE, Al, Am, mF, mG, mH, mI, An int32
	var Ao, mJ, Ap, Aq, mK, mL, bt, Ar, As, At, mM, Au, Av, mN, mO, mP int32
	var mQ, fm, cQ, Aw, Ax, Ay, Az, a1, AA, AB, AC, AD, mR, AE, AF, mS int32
	var mT, mU, mV, fn, cR, AG, AH, AI, AJ, ao, AK, AL, fo, mW, AM, AN int32
	var AO, mX, AP, AQ, mY, mZ, m0, m1, fp, cS, AR, AS, AT, AU, a2, AV int32
	var AW, AX, AY, m2, AZ, A0, m3, m4, m5, m6, fq, cT, A1, A2, A3, A4 int32
	var a3, A5, A6, A7, A8, m7, A9, Ba, m8, m9, na, nb, fr, cU, Bb, Bc int32
	var Bd, Be, a4, Bf, Bg, Bh, Bi, nc, Bj, Bk, nd, ne, nf, ng, Bl, Bm int32
	var nh, Bn, Bo, ni, nj, bu, Bp, Bq, Br, nk, Bs, Bt, nl, nm, nn, no int32
	var fs, cV, Bu, Bv, Bw, Bx, a5, By, Bz, BA, BB, np, BC, BD, nq, nr int32
	var ns, nt, ft, cW, BE, BF, BG, BH, a6, BI, BJ, BK, BL, nu, BM, BN int32
	var nv, nw, nx, ny, fu, cX, BO, BP, BQ, BR, a7, BS, BT, BU, BV, nz int32
	var BW, BX, nA, nB, nC, nD, fv, cY, BY, BZ, B0, B1, a8, B2, B3, B4 int32
	var B5, nE, B6, B7, nF, nG, nH, nI, fw, cZ, B8, B9, Ca, Cb, ap, Cc int32
	var Cd, fx, nJ, Ce, Cf, Cg, nK, Ch, Ci, nL, nM, nN, nO, fy, c0, Cj int32
	var Ck, Cl, Cm, aq, Cn, Co, fz, nP, Cp, Cq, Cr, nQ, Cs, Ct, nR, nS int32
	var nT, nU, fA, c1, Cu, Cv, Cw, Cx, a9, Cy, Cz, CA, CB, nV, CC, CD int32
	var nW, nX, nY, nZ, fB, c2, CE, CF, CG, CH, ba, CI, CJ, CK, CL, n0 int32
	var CM, CN, n1, n2, n3, n4, fC, c3, CO, CP, CQ, CR, bb, CS, CT, CU int32
	var CV, n5, CW, CX, n6, n7, n8, n9, CY, CZ, bv, C0, oa, ob, C1, C2 int32
	var C3, oc, od, oe, of, og, oh, oi, oj, dB, C4, ok, C5, C6, d, C7 int32
	var C8, ol, om, on, C9, Da, oo, fD, op, oq, bw, Db, Dc, Dd, or, De int32
	var Df, os, ot, ou, ov, Dg, Dh, Di, ow, Dj, Dk, Dl, Dm, ox, dC, dD int32
	var Dn, Do, bc, Dp, oy, Dq, oz, Dr, Ds, bX, oA, oB, oC, bx, oD, oE int32
	var Dt, Du, Dv, oF, Dw, Dx, oG, oH, oI, oJ, Dy, Dz, DA, oK, DB, DC int32
	var DD, DE, oL, oM, oN, DF, DG, DH, oO, DI, DJ, DK, DL, oP, oQ, oR int32
	var dE, fE, dF, DM, DN, DO, DP, aa, DQ, DR, oS, oT, oU, DS, DT, oV int32
	var fF, oW, DU, DV, DW, bd, DX, DY, DZ, D0, oX, D1, D2, oY, oZ, o0 int32
	var o1, o2, o3, dG, o4, c4, D3, D4, D5, D6, be, D7, D8, D9, Ea, o5 int32
	var Eb, Ec, o6, o7, o8, o9, dH, pa, c5, Ed, Ee, Ef, Eg, ar, Eh, Ei int32
	var fG, pb, Ej, Ek, El, pc, Em, En, pd, pe, pf, pg, dI, ph, c6, Eo int32
	var Ep, Eq, Er, bf, Es, Et, Eu, Ev, pi, Ew, Ex, pj, pk, pl, pm, dJ int32
	var pn, c7, Ey, Ez, EA, EB, bg, EC, ED, EE, EF, po, EG, EH, pp, pq int32
	var pr, ps, dK, fH, c8, EI, EJ, EK, EL, bY, EM, fI, EN, EO, by, pt int32
	var pu, EP, EQ, ER, pv, ES, ET, pw, px, py, pz, dL, fJ, c9, EU, EV int32
	var EW, EX, bZ, EY, fK, EZ, E0, bz, pA, pB, E1, E2, E3, pC, E4, E5 int32
	var pD, pE, pF, pG, E6, E7, pH, E8, E9, pI, fL, bh, Fa, pJ, Fb, pK int32
	var Fc, Fd, bA, dM, pL, pM, fM, da, Fe, Ff, Fg, Fh, b0, Fi, pN, bB int32
	var pO, pP, pQ, pR, Fj, Fk, Fl, pS, Fm, Fn, pT, pU, pV, pW, dN, pX int32
	var db, Fo, Fp, Fq, Fr, bi, Fs, Ft, Fu, Fv, pY, Fw, Fx, pZ, p0, p1 int32
	var p2, dO, fN, dc, Fy, Fz, FA, FB, bC, FC, bD, p3, p4, FD, FE, FF int32
	var p5, FG, FH, p6, p7, p8, p9, dP, fO, dd, FI, FJ, FK, FL, bE, FM int32
	var bF, qa, qb, FN, FO, FP, qc, FQ, FR, qd, qe, qf, qg, qh, FS, FT int32
	var qi, FU, bG, FV, qj, qk, FW, FX, FY, ql, qm, qn, qo, b1, qp, qq int32
	var FZ, F0, F1, qr, qs, qt, dQ, dR, dS, dT, ab, ac, ad, qu, b2, b3 int32
	var qv, fP, fQ, fR, fS, qw, qx, qy, qz, qA, dU, dV, dW, dX, qB, de int32
	var df, dg, dh, qC, qD, qE, qF, qG, dY, dZ, d0, d1, d2, r, s, t int32
	var u, v, w, qH, qI, qJ, qK, qL, qM, fT, fU, fV, fW, d3, d4, d5 int32
	var qN, ae, af, ag, qO, fX, fY, fZ, Q, R, S, T, U, qP, h, i int32
	var j, k, f, l, n, qQ, qR, A, B, C, D, E, F, qS, qT, di int32
	var dj, dk, dl, dm, b4, b5, b6, b7, b8, qU, qV, dn, do, bH, bI, qW int32
	var qX, qY, qZ, d6, d7, q0, q1, q2, F2, F3, F4, f0, f1, q3, q4, y int32
	var z, F5, q5, F6, F7, f2, q6, d8, F8, q7, q8, F9, Ga, Gb, Gc, Gd int32
	var Ge, q9, f3 int32
	var Gf, Gg, Gh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rj, tu, tD, tE, tO, tY, uh, uz, uK, uU, u4, ve, vo, vy, vI, v1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wb, wm, ww, wP, wZ, w9, xj, xt, xE, xP, xZ, x9, yj, yr, yJ, yR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yS, y0, zi, zt, zD, zN, zX, z7, Ah, AA, AK, AV, A5, Bf, By, BI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BS, B2, Cc, Cn, Cy, CI, CS, C0, DX, D7, Eh, Es, EC, EM, EY, Fi
	_, _, _, _ = Fs, FC, FM, FV
	ra = m.G0
	e = ra - 256
	m.G0 = e
	rb = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[201])))
	if f4 == 0 {
		goto b7
	}
	if f4 != l0 {
		goto b8
	}
	f3 = 0
z:
	m.G0 = e + 256
	return f3
b7:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f5 + 1
b9:
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[201]))) = l0
	dp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[202]))) = dp
	d9 = 0
	if dp != 0 {
		goto ca
	}
	y = d9
	z = 1
c:
	F5 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[201])))
	if q5 == 0 {
		goto cb
	}
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[202])))
	if y^1|base.B2i32(F7 == 0) != 0 {
		d8 = q5
		goto cc
	}
	f2 = m.G1
	Fn11364(m, f2+47863, z, f2+2380)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[201])))
	if q6 == 0 {
		goto i
	}
	d8 = q6
cc:
	F8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[201]))) = 0
	q7 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < q7 {
		goto i
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = q8
	if q8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
i:
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[201])))
	if Ge != 0 {
		goto cd
	}
	q9 = -1
ce:
	f3 = q9
	goto z
b8:
	rc = m.G1
	rd = m.G6
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	m.Env.PyErr_SetString(m, re, rc+102994)
	a = m.M
	f3 = -1
	goto z
ca:
	f7 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < f7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = f7 + 1
cf:
	f8 = m.G1
	f9 = m.Env.PyImport_AddModuleRef(m, f8+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[203]))) = f9
	if f9 == 0 {
		y = d9
		z = 1
		goto c
	}
	ga = m.G1
	gb = m.Env.PyImport_AddModuleRef(m, ga+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[204]))) = gb
	if gb == 0 {
		y = d9
		z = 1
		goto c
	}
	gc = 0
	ea = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[201])))
	rg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[203])))
	rh = m.Env.PyObject_SetAttrString(m, rf, ea+84169, rg)
	a = m.M
	if !(gc <= rh) {
		y = gc
		z = 1
		goto c
	}
	ri = m.G7
	eb = *(*int32)(unsafe.Add(a, uint32(ri)))
	if eb&-65536 == 51314688 {
		goto cg
	}
	gd = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(eb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(eb)>>(uint(gd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ec + 47868
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ec + 46433
	ge = e + 48
	rj = m.Env.PyOS_snprintf(m, ge, int32(200), ec+68343, e+gd)
	a = m.M
	gf = 1
	ed = 0
	rk = m.Env.PyErr_WarnEx(m, ed, ge, gf)
	a = m.M
	if rk < ed {
		y = ed
		z = gf
		goto c
	}
cg:
	gg = 0
	rl = m.G1
	gh = m.Env.PyTuple_New(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[205]))) = gh
	if gh == 0 {
		y = gg
		z = 1
		goto c
	}
	gi = 0
	gj = m.G1
	gk = m.Env.PyBytes_FromStringAndSize(m, gj+104833, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[206]))) = gk
	if gk == 0 {
		y = gi
		z = 1
		goto c
	}
	gl = 0
	gm = m.G1
	gn = m.Env.PyUnicode_FromStringAndSize(m, gm+104833, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[207]))) = gn
	if gn == 0 {
		y = gl
		z = 1
		goto c
	}
	ee = 0
	W = m.Env.PyBytes_FromStringAndSize(m, ee, int32(7008))
	a = m.M
	if W == ee {
		y = ee
		z = 1
		goto c
	}
	b9 = W + 16
	gp = 0
	gq = gp
	ef = gp
ch:
	rm = m.G1
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm+623552+ef))))
	bJ = gq
	dq = rn | 65280
	bj = ef + 1
ci:
	if dq&1 == 0 {
		goto cj
	}
	ro = m.G1
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+623552+bj))))
	*(*uint8)(unsafe.Add(a, uint32(b9+bJ))) = uint8(rp)
	gr = 1
	ds = bJ + gr
	dt = bj + gr
ck:
	if 7008 <= uint32(ds) {
		goto cl
	}
	if dq&512 == 0 {
		gq = ds
		ef = dt
		goto ch
	}
	bJ = ds
	dq = int32(uint32(dq) >> 1)
	bj = dt
	goto ci
cl:
	if dt != 4043 {
		goto cm
	}
	ek = 0
	el = ek
	du = ek
	em = ek
cn:
	rt = m.G1
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(rt+622400+du))))
	gv = ru & 1023
	gw = 0
	dv = m.Env.PyUnicode_DecodeUTF8(m, b9+el, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dv
	if dv == gw {
		dw = dv
		goto A
	}
	if uint32(em) < 17 {
		dw = dv
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dw = rv
A:
	if dw != 0 {
		goto co
	}
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gx {
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gy
	if gy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	y = 0
	z = 1
	goto c
cj:
	gs = bj + 2
	rq = m.G1
	gt = rq + 623552 + bj
	gu = int32(*(*int8)(unsafe.Add(a, uint32(gt))))
	eg = gu & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(gt+1))))
	if gu <= -1 {
		goto cp
	}
	eh = gs
	dr = ca
	ei = eg
B:
	ej = dr + 3
	if ej == 0 {
		goto cq
	}
	base.MemoryCopy(m, b9+bJ, b9+(bJ-(ei+dr))+-3, ej)
cq:
	ds = ej + bJ
	dt = eh
	goto ck
cp:
	if !(base.I32_extend8_s(ca) < 0) {
		eh = gs
		dr = ca & 31
		ei = ca<<2&384 + eg
		goto B
	}
	rr = m.G1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr+623552+bj+2))))
	eh = bj + 3
	dr = rs
	ei = ca<<7&16256 + eg
	goto B
cm:
	F2 = m.G1
	F3 = m.G6
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	m.Env.PyErr_SetString(m, F4, F2+67512)
	a = m.M
	f0 = 0
	f1 = 1
	q3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q3 {
		y = f0
		z = f1
		goto c
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q4
	if q4 != 0 {
		y = f0
		z = f1
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = f0
	z = f1
	goto c
cr:
	en = gz
	dx = -208
cs:
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+623344+dx+208))))
	gD = m.Env.PyBytes_FromStringAndSize(m, b9+en, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB+973732+dx+1596))) = gD
	if gD != 0 {
		goto ct
	}
	eo = 0
	ep = 1
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		y = eo
		z = ep
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		y = eo
		z = ep
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = eo
	z = ep
	goto c
co:
	rw = m.G1
	*(*int32)(unsafe.Add(a, uint32(rw+973732+du+456))) = dw
	gz = el + gv
	gA = em + 1
	if gA != 233 {
		el = gz
		du = du + 4
		em = gA
		goto cn
	}
	goto cr
cu:
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto C
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	eq = 456
cv:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx+973732+eq)))
	rz = m.Env.PyObject_Hash(m, ry)
	a = m.M
	if rz == -1 {
		goto t
	}
	gJ = eq + 4
	if gJ != 1596 {
		eq = gJ
		goto cv
	}
	rA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = rA
	gK = 1
	cb = m.Env.PyTuple_Pack(m, gK, e)
	a = m.M
	if cb == 0 {
		goto cw
	}
	gL = m.G1
	gM = Fn11336(m, 0, gL+852096, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[208]))) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gN {
		gP = gM
		goto cx
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gO
	if gO != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cy:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[208])))
	gP = rC
cx:
	if gP != 0 {
		goto D
	}
cw:
	rD = m.Env.PyErr_Occurred(m)
	a = m.M
	if rD == 0 {
		goto D
	}
	y = 1
	z = gK
	goto c
ct:
	gG = dx + 4
	if gG != 0 {
		en = en + gC
		dx = gG
		goto cs
	}
	goto cu
D:
	rE = m.Env.PyErr_Occurred(m)
	a = m.M
	if rE != 0 {
		goto e
	}
	rF = m.Env.PyErr_Occurred(m)
	a = m.M
	if rF != 0 {
		goto e
	}
	er = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[208])))
	gQ = Fn11336(m, rG, er+852184, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[209]))) = gQ
	if gQ != 0 {
		goto cz
	}
	rH = m.Env.PyErr_Occurred(m)
	a = m.M
	if rH != 0 {
		goto e
	}
cz:
	gR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gR == 0 {
		goto l
	}
	rI = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, rI+94257, int32(9))
	a = m.M
	if cc == 0 {
		goto l
	}
	cd = m.Env.PyObject_GetItem(m, gR, cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
E:
	if cd == 0 {
		goto l
	}
	gU = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gV {
		goto F
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gW
	if gW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
F:
	if gU == -1 {
		goto l
	}
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[210]))) = gU
cA:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[211])))
	if rN == 0 {
		goto cB
	}
	es = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[201])))
	rP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[212])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[213])))
	rR = m.Env.PyObject_SetAttr(m, rO, rP, rQ)
	a = m.M
	if rR < 0 {
		goto e
	}
cB:
	et = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if et == 0 {
		goto e
	}
	rS = m.G1
	rT = m.Env.PyDict_GetItemString(m, et, rS+47868)
	a = m.M
	if rT != 0 {
		goto cC
	}
	gY = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[201])))
	rV = m.Env.PyDict_SetItemString(m, et, gY+47868, rU)
	a = m.M
	if rV < 0 {
		goto e
	}
cC:
	rW = Fn11337(m)
	a = m.M
	if rW < 0 {
		goto e
	}
	rX = Fn11338(m)
	a = m.M
	if rX < 0 {
		goto e
	}
	rY = Fn11339(m)
	a = m.M
	if rY < 0 {
		goto e
	}
	rZ = Fn11340(m)
	a = m.M
	if rZ < 0 {
		goto e
	}
	r0 = Fn11341(m)
	a = m.M
	if r0 < 0 {
		goto e
	}
	r1 = Fn11342(m)
	a = m.M
	if r1 < 0 {
		goto e
	}
	r2 = Fn11343(m)
	a = m.M
	if r2 < 0 {
		goto e
	}
	r3 = Fn11344(m)
	a = m.M
	if r3 < 0 {
		goto e
	}
	r4 = Fn11345(m)
	a = m.M
	if r4 < 0 {
		goto e
	}
	r5 = Fn11346(m)
	a = m.M
	if r5 < 0 {
		goto e
	}
	r6 = Fn11347(m)
	a = m.M
	if r6 < 0 {
		goto e
	}
	r7 = Fn11348(m)
	a = m.M
	if r7 < 0 {
		goto e
	}
	r8 = Fn11349(m)
	a = m.M
	if r8 < 0 {
		goto e
	}
	bK = 1
	r9 = Fn11350(m)
	a = m.M
	if 0 <= r9 {
		goto cD
	}
	y = bK
	z = 1
	goto c
e:
	q2 = 1
	y = q2
	z = q2
	goto c
l:
	gX = 1
	rK = m.G1
	*(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[210]))) = gX
	rL = m.Env.PyErr_Occurred(m)
	a = m.M
	if rL == 0 {
		goto cA
	}
	y = 1
	z = gX
	goto c
cD:
	as = m.G1
	Gf = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Gf
	sa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[221])))
	bL = Fn11351(m, sg, e+48, 8)
	a = m.M
	if bL == 0 {
		y = bK
		z = 12
		goto c
	}
	bk = m.G1
	Gg = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Gg
	sh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = si
	sj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sm
	eu = 0
cE:
	gZ = *(*int32)(unsafe.Add(a, uint32(e+48+eu)))
	bM = Fn11352(m, bL, gZ)
	a = m.M
	if bM == 0 {
		goto G
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[202])))
	sp = m.Env.PyDict_SetItem(m, so, gZ, bM)
	a = m.M
	if sp < 0 {
		goto G
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g0 {
		goto H
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g1
	if g1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	g2 = eu + 4
	if g2 != 32 {
		eu = g2
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g3 {
		goto I
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g4
	if g4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	g5 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[223])))
	bl = Fn11351(m, sr, e+48, 1)
	a = m.M
	if bl != 0 {
		goto cF
	}
	y = 1
	z = 22
	goto c
J:
	q0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < q0 {
		y = bK
		z = d6
		goto c
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = q1
	if q1 != 0 {
		y = bK
		z = d6
		goto c
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	y = bK
	z = d6
	goto c
m:
	if bI == 0 {
		goto u
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qW {
		goto u
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qX
	if qX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
u:
	if bH == 0 {
		goto v
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qY {
		goto v
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qZ
	if qZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
v:
	if do == 0 {
		y = bK
		z = dn
		goto c
	}
	d6 = dn
	d7 = do
	goto J
n:
	qU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < qU {
		dn = b4
		do = b5
		bH = b6
		bI = b7
		goto m
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qV
	if qV != 0 {
		dn = b4
		do = b5
		bH = b6
		bI = b7
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dn = b4
	do = b5
	bH = b6
	bI = b7
	goto m
o:
	if dm == 0 {
		dn = di
		do = dj
		bH = dk
		bI = dl
		goto m
	}
	b4 = di
	b5 = dj
	b6 = dk
	b7 = dl
	b8 = dm
	goto n
d:
	qS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qS {
		di = A
		dj = C
		dk = D
		dl = E
		dm = F
		goto o
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qT
	if qT != 0 {
		di = A
		dj = C
		dk = D
		dl = E
		dm = F
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	di = A
	dj = C
	dk = D
	dl = E
	dm = F
	goto o
a:
	qQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qQ {
		goto K
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qR
	if qR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if i == 0 {
		di = h
		dj = j
		dk = k
		dl = l
		dm = n
		goto o
	}
	A = h
	B = i
	C = j
	D = k
	E = l
	F = n
	goto d
f:
	qP = 0
	h = Q
	i = qP
	j = R
	k = S
	f = T
	l = U
	n = qP
	goto a
w:
	fZ = 0
	Q = fX
	R = fZ
	S = fZ
	T = fY
	U = fZ
	goto f
g:
	qO = 0
	Q = ae
	R = af
	S = qO
	T = ag
	U = qO
	goto f
p:
	qN = 0
	b4 = d3
	b5 = d4
	b6 = qN
	b7 = qN
	b8 = d5
	goto n
L:
	y = 1
	z = 36
	goto c
x:
	Q = fT
	R = fU
	S = 0
	T = fV
	U = fW
	goto f
M:
	qM = 0
	h = qH
	i = qI
	j = qM
	k = qM
	f = qJ
	l = qK
	n = qL
	goto a
b:
	h = r
	i = s
	j = t
	k = u
	f = v
	l = w
	n = 0
	goto a
q:
	r = dY
	s = dZ
	t = d0
	u = d1
	v = d2
	w = 0
	goto b
N:
	dY = qD
	dZ = qE
	d0 = 0
	d1 = qF
	d2 = qG
	goto q
k:
	qC = 0
	A = de
	B = df
	C = dg
	D = qC
	E = qC
	F = dh
	goto d
r:
	qB = 0
	A = dU
	B = dV
	C = qB
	D = qB
	E = dW
	F = dX
	goto d
O:
	Q = qx
	R = qy
	S = qz
	T = qA
	U = 0
	goto f
y:
	qw = 0
	r = fP
	s = fQ
	t = qw
	u = qw
	v = fR
	w = fS
	goto b
j:
	qv = 0
	Q = b2
	R = qv
	S = b3
	T = d
	U = qv
	goto f
h:
	qu = 0
	r = ab
	s = ac
	t = qu
	u = qu
	v = d
	w = ad
	goto b
s:
	dY = dQ
	dZ = dR
	d0 = dS
	d1 = 0
	d2 = dT
	goto q
G:
	dQ = 12
	dR = bM
	dS = 0
	dT = bL
	goto s
cF:
	g6 = 22
	ss = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[222])))
	bN = Fn11352(m, bl, g7)
	a = m.M
	if bN == 0 {
		fX = g6
		fY = bl
		goto w
	}
	g8 = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[202])))
	sv = m.Env.PyDict_SetItem(m, su, g7, bN)
	a = m.M
	if sv < g8 {
		fP = g6
		fQ = bN
		fR = bl
		fS = g8
		goto y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g9 {
		goto P
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ha
	if ha != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
P:
	hb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Q:
	ev = 0
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[224])))
	bO = Fn11351(m, sx, ev, ev)
	a = m.M
	if bO == 0 {
		y = 1
		z = 24
		goto c
	}
	hd = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[202])))
	sz = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[224])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, bO)
	a = m.M
	if !(0 <= sA) {
		he = 0
		Q = 24
		R = ev
		S = he
		T = bO
		U = he
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto R
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
R:
	ew = 0
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[225])))
	bP = Fn11351(m, sC, ew, ew)
	a = m.M
	if bP == 0 {
		y = 1
		z = 25
		goto c
	}
	hh = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[202])))
	sE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[225])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, bP)
	a = m.M
	if !(0 <= sF) {
		hi = 0
		Q = 25
		R = ew
		S = hi
		T = bP
		U = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hj {
		goto S
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hk
	if hk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
S:
	ce = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[226])))
	bQ = Fn11351(m, sH, ce, ce)
	a = m.M
	if bQ == 0 {
		y = 1
		z = 26
		goto c
	}
	hl = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[202])))
	sJ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[226])))
	sK = m.Env.PyDict_SetItem(m, sI, sJ, bQ)
	a = m.M
	if !(0 <= sK) {
		hm = 0
		Q = 26
		R = ce
		S = hm
		T = bQ
		U = hm
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hn {
		goto T
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ho
	if ho != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
T:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[218])))
	bm = Fn11353(m, sM)
	a = m.M
	if bm == 0 {
		y = 1
		z = 28
		goto c
	}
	hp = 28
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[217])))
	bR = Fn11353(m, sO)
	a = m.M
	if bR == 0 {
		ae = hp
		af = ce
		ag = bm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bm
	bS = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if bS == 0 {
		dQ = hp
		dR = bR
		dS = ce
		dT = bm
		goto s
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hq {
		goto U
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hr
	if hr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	hs = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hs {
		goto V
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ht
	if ht != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
V:
	hu = 0
	hv = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[202])))
	sQ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[227])))
	sR = m.Env.PyDict_SetItem(m, sP, sQ, bS)
	a = m.M
	if !(hu <= sR) {
		d3 = 28
		d4 = hu
		d5 = bS
		goto p
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hw {
		goto W
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hx
	if hx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
W:
	Y = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = sT
	Gh = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = Gh
	sU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = s2
	bT = Fn11354(m, e+48, 13)
	a = m.M
	if bT == 0 {
		y = 1
		z = 30
		goto c
	}
	hy = 0
	hz = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[202])))
	s4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[232])))
	s5 = m.Env.PyDict_SetItem(m, s3, s4, bT)
	a = m.M
	if !(hy <= s5) {
		d3 = 30
		d4 = hy
		d5 = bT
		goto p
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto X
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
X:
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[224])))
	at = Fn11353(m, s7)
	a = m.M
	if at == 0 {
		goto L
	}
	s8 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[233])))
	s9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hD == 0 {
		goto cG
	}
	ta = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, at, hC)
	a = m.M
	X = ta
cH:
	if X != 0 {
		goto cI
	}
	ex = 0
	Q = 36
	R = ex
	S = ex
	T = at
	U = ex
	goto f
cG:
	tb = m.Env.PyObject_GetAttr(m, at, hC)
	a = m.M
	X = tb
	goto cH
cI:
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto Y
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	hG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hG + 1
cJ:
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[222])))
	cf = Fn11353(m, td)
	a = m.M
	if cf == 0 {
		dU = 36
		dV = X
		dW = X
		dX = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cf
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = X
	dy = m.Env.PyObject_VectorcallMethod(m, tf, e+48, int32(-2147483646), int32(0))
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	hJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hJ {
		goto aa
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hK
	if hK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aa:
	hL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hL {
		goto ab
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hM
	if hM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	if dy == 0 {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hN {
		goto ac
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hO
	if hO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ac:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[215])))
	bU = Fn11353(m, th)
	a = m.M
	if bU == 0 {
		y = 1
		z = 38
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bU
	hP = 38
	L = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if L == 0 {
		d3 = hP
		d4 = 0
		d5 = bU
		goto p
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hQ {
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hR
	if hR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	hS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hS {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hS + 1
cK:
	G = Fn11355(m, L)
	a = m.M
	if G == 0 {
		hT = 0
		b4 = hP
		b5 = hT
		b6 = hT
		b7 = L
		b8 = L
		goto n
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		goto ae
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	ey = 0
	bV = 38
	H = Fn11356(m, G)
	a = m.M
	if H == ey {
		fT = bV
		fU = ey
		fV = G
		fW = L
		goto x
	}
	ez = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[230])))
	ti = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[235])))
	tj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[236])))
	x = Fn11357(m, H, G, hW, hW, ti, tj)
	a = m.M
	if x == 0 {
		hX = 0
		h = bV
		i = hX
		j = ey
		k = hX
		f = G
		l = L
		n = H
		goto a
	}
	if G == L {
		goto cL
	}
	hY = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, x, tk+84701, L)
	a = m.M
	if !(hY <= tl) {
		h = bV
		i = x
		j = hY
		k = 0
		f = G
		l = L
		n = H
		goto a
	}
cL:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	eA = 0
	J = m.Env.PyList_New(m, eA)
	a = m.M
	if J == eA {
		lB = bV
		lC = x
		lD = eA
		lE = G
		lF = H
		goto ag
	}
	tm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tn = m.G11
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[237])))
	h3 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[238])))
	if tm != tn {
		goto cM
	}
	to = m.Env.PyDict_SetItem(m, x, h3, h2)
	a = m.M
	h4 = to
cN:
	h5 = 0
	if h5 <= h4 {
		goto cO
	}
	h = 44
	i = x
	j = h5
	k = 0
	f = G
	l = J
	n = H
	goto a
cP:
	y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Fn11361(m, Z, aT)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lH {
		goto ah
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lI
	if lI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	lJ = 0
	lK = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[202])))
	y2 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[239])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, aT)
	a = m.M
	if y3 < lJ {
		r = fa
		s = V
		t = K
		u = lJ
		v = I
		w = aT
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lL {
		goto ai
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lM
	if lM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lN {
		goto aj
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lO
	if lO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	lP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lP {
		goto ak
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lQ
	if lQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	lR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[224])))
	aU = Fn11353(m, y5)
	a = m.M
	if aU != 0 {
		goto cQ
	}
	y = 1
	z = 298
	goto c
ag:
	lG = 0
	h = lB
	i = lC
	j = lD
	k = lG
	f = lE
	l = lG
	n = lF
	goto a
cM:
	tp = m.Env.PyObject_SetItem(m, x, h3, h2)
	a = m.M
	h4 = tp
	goto cN
cO:
	h6 = 0
	cg = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[240])))
	tr = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[235])))
	ts = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[202])))
	tt = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[241])))
	au = Fn11358(m, cg+851152, 1, tq, h6, tr, ts, tt)
	a = m.M
	if au == 0 {
		h = 46
		i = x
		j = h6
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	tv = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = eB
	h7 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < h7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = h7 + 1
cR:
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[243])))
	ty = Fn11359(m, x, tx, au)
	a = m.M
	if !(0 <= ty) {
		h = 46
		i = x
		j = 0
		k = au
		f = G
		l = J
		n = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h8 {
		goto am
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h9
	if h9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
am:
	eC = 0
	ch = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[244])))
	tA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[235])))
	tB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[202])))
	tC = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[245])))
	ah = Fn11358(m, ch+851168, eC, tz, eC, tA, tB, tC)
	a = m.M
	if ah == 0 {
		h = 68
		i = x
		j = eC
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tE = m.Env.PyList_Append(m, J, ah)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tG = m.G11
	tH = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[246])))
	if tF != tG {
		goto cS
	}
	tI = m.Env.PyDict_SetItem(m, x, ia, ah)
	a = m.M
	ib = tI
cT:
	if 0 <= ib {
		goto cU
	}
	h = 68
	i = x
	j = 0
	k = ah
	f = G
	l = J
	n = H
	goto a
cS:
	tJ = m.Env.PyObject_SetItem(m, x, ia, ah)
	a = m.M
	ib = tJ
	goto cT
cU:
	ic = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ic {
		goto an
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = id
	if id != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	eD = 0
	ci = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[247])))
	tL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[235])))
	tM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[202])))
	tN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[248])))
	av = Fn11358(m, ci+851184, eD, tK, eD, tL, tM, tN)
	a = m.M
	if av == 0 {
		h = 75
		i = x
		j = eD
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tQ = m.G11
	tR = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[249])))
	if tP != tQ {
		goto cV
	}
	tS = m.Env.PyDict_SetItem(m, x, ie, av)
	a = m.M
	ig = tS
cW:
	if 0 <= ig {
		goto cX
	}
	h = 75
	i = x
	j = 0
	k = av
	f = G
	l = J
	n = H
	goto a
cV:
	tT = m.Env.PyObject_SetItem(m, x, ie, av)
	a = m.M
	ig = tT
	goto cW
cX:
	ih = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ih {
		goto ao
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ii
	if ii != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ao:
	eE = 0
	cj = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[250])))
	tV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[235])))
	tW = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[202])))
	tX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[251])))
	aw = Fn11358(m, cj+851200, eE, tU, eE, tV, tW, tX)
	a = m.M
	if aw == 0 {
		h = 82
		i = x
		j = eE
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	t0 = m.G11
	t1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[252])))
	if tZ != t0 {
		goto cY
	}
	t2 = m.Env.PyDict_SetItem(m, x, ij, aw)
	a = m.M
	ik = t2
cZ:
	if 0 <= ik {
		goto c0
	}
	h = 82
	i = x
	j = 0
	k = aw
	f = G
	l = J
	n = H
	goto a
cY:
	t3 = m.Env.PyObject_SetItem(m, x, ij, aw)
	a = m.M
	ik = t3
	goto cZ
c0:
	il = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < il {
		goto ap
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = im
	if im != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	in = 0
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[215])))
	ax = Fn11353(m, t5)
	a = m.M
	if ax == 0 {
		h = 89
		i = x
		j = in
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	t6 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[253])))
	t7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(t7)+72))
	if ip == 0 {
		goto c1
	}
	t8 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ax, io)
	a = m.M
	ay = t8
c2:
	if ay != 0 {
		goto c3
	}
	h = 89
	i = x
	j = in
	k = ax
	f = G
	l = J
	n = H
	goto a
c1:
	t9 = m.Env.PyObject_GetAttr(m, ax, io)
	a = m.M
	ay = t9
	goto c2
c3:
	iq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iq {
		goto aq
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ir
	if ir != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	ua = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ub = m.G11
	uc = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[253])))
	if ua != ub {
		goto c4
	}
	ud = m.Env.PyDict_SetItem(m, x, is, ay)
	a = m.M
	it = ud
c5:
	iu = 0
	if iu <= it {
		goto c6
	}
	h = 89
	i = x
	j = ay
	k = iu
	f = G
	l = J
	n = H
	goto a
c4:
	ue = m.Env.PyObject_SetItem(m, x, is, ay)
	a = m.M
	it = ue
	goto c5
c6:
	iv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iv {
		goto ar
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iw
	if iw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ar:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[230])))
	az = Fn11360(m, H, ug, G, x)
	a = m.M
	if az == 0 {
		qH = bV
		qI = x
		qJ = G
		qK = J
		qL = H
		goto M
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn11361(m, J, az)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ix {
		goto as
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iy
	if iy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	iz = 0
	iA = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[202])))
	uj = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[230])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, az)
	a = m.M
	if !(iz <= uk) {
		h = bV
		i = x
		j = az
		k = iz
		f = G
		l = 0
		n = H
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iB {
		goto at
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iC
	if iC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	iD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iD {
		goto au
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iE
	if iE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	iF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iF {
		goto av
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iG
	if iG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	iH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iH {
		goto aw
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iI
	if iI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[224])))
	aA = Fn11353(m, um)
	a = m.M
	if aA == 0 {
		y = 1
		z = 92
		goto c
	}
	un = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[254])))
	uo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if iK == 0 {
		goto c7
	}
	up = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, aA, iJ)
	a = m.M
	bn = up
c8:
	if bn != 0 {
		goto c9
	}
	eF = 0
	Q = 92
	R = eF
	S = eF
	T = aA
	U = eF
	goto f
c7:
	uq = m.Env.PyObject_GetAttr(m, aA, iJ)
	a = m.M
	bn = uq
	goto c8
c9:
	iL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iL {
		goto ax
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iM
	if iM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bn
	N = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if N == 0 {
		d3 = 92
		d4 = 0
		d5 = bn
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iN {
		goto ay
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iO
	if iO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ay:
	iP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iP {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iP + 1
da:
	dz = 92
	g = Fn11355(m, N)
	a = m.M
	if g == 0 {
		dA = 0
		h = dz
		i = dA
		j = dA
		k = dA
		f = N
		l = dA
		n = N
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iQ {
		goto az
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iR
	if iR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eG = 0
	p = Fn11356(m, g)
	a = m.M
	if p == eG {
		qD = dz
		qE = g
		qF = eG
		qG = N
		goto N
	}
	eH = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[229])))
	ur = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[235])))
	us = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[255])))
	b = Fn11357(m, p, g, iS, iS, ur, us)
	a = m.M
	if b == 0 {
		iT = 0
		h = dz
		i = g
		j = iT
		k = eG
		f = N
		l = iT
		n = p
		goto a
	}
	if g == N {
		goto db
	}
	iU = 0
	ut = m.G1
	uu = m.Env.PyDict_SetItemString(m, b, ut+84701, N)
	a = m.M
	if !(iU <= uu) {
		h = dz
		i = g
		j = b
		k = iU
		f = N
		l = 0
		n = p
		goto a
	}
db:
	iV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iV {
		goto aA
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iW
	if iW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	eI = 0
	ck = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[256])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[235])))
	ux = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[202])))
	uy = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[257])))
	ai = Fn11358(m, ck+851216, eI, uv, eI, uw, ux, uy)
	a = m.M
	if ai == 0 {
		A = 104
		B = g
		C = b
		D = 0
		E = eI
		F = p
		goto d
	}
	uz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	uA = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = eJ
	iX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iX {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iX + 1
dc:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uC = m.G11
	uD = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[259])))
	if uB != uC {
		goto dd
	}
	uE = m.Env.PyDict_SetItem(m, b, iY, ai)
	a = m.M
	iZ = uE
de:
	i0 = 0
	if i0 <= iZ {
		goto df
	}
	h = 104
	i = g
	j = b
	k = i0
	f = ai
	l = 0
	n = p
	goto a
dd:
	uF = m.Env.PyObject_SetItem(m, b, iY, ai)
	a = m.M
	iZ = uF
	goto de
df:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto aB
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i2
	if i2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	eK = 0
	cl = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[260])))
	uH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[235])))
	uI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[202])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[261])))
	aB = Fn11358(m, cl+851232, eK, uG, eK, uH, uI, uJ)
	a = m.M
	if aB == 0 {
		A = 115
		B = g
		C = b
		D = 0
		E = eK
		F = p
		goto d
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = m.G11
	uN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[262])))
	if uL != uM {
		goto dg
	}
	uO = m.Env.PyDict_SetItem(m, b, i3, aB)
	a = m.M
	i4 = uO
dh:
	i5 = 0
	if i5 <= i4 {
		goto di
	}
	h = 115
	i = g
	j = b
	k = i5
	f = aB
	l = 0
	n = p
	goto a
dg:
	uP = m.Env.PyObject_SetItem(m, b, i3, aB)
	a = m.M
	i4 = uP
	goto dh
di:
	i6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i6 {
		goto aC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i7
	if i7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	eL = 0
	cm = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[263])))
	uR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[235])))
	uS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[202])))
	uT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[264])))
	aC = Fn11358(m, cm+851248, eL, uQ, eL, uR, uS, uT)
	a = m.M
	if aC == 0 {
		A = 122
		B = g
		C = b
		D = 0
		E = eL
		F = p
		goto d
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uW = m.G11
	uX = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[265])))
	if uV != uW {
		goto dj
	}
	uY = m.Env.PyDict_SetItem(m, b, i8, aC)
	a = m.M
	i9 = uY
dk:
	ja = 0
	if ja <= i9 {
		goto dl
	}
	h = 122
	i = g
	j = b
	k = ja
	f = aC
	l = 0
	n = p
	goto a
dj:
	uZ = m.Env.PyObject_SetItem(m, b, i8, aC)
	a = m.M
	i9 = uZ
	goto dk
dl:
	jb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jb {
		goto aD
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jc
	if jc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	eM = 0
	cn = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[266])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[235])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[202])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[267])))
	aD = Fn11358(m, cn+851264, eM, u0, eM, u1, u2, u3)
	a = m.M
	if aD == 0 {
		A = 125
		B = g
		C = b
		D = 0
		E = eM
		F = p
		goto d
	}
	u4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u6 = m.G11
	u7 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[268])))
	if u5 != u6 {
		goto dm
	}
	u8 = m.Env.PyDict_SetItem(m, b, jd, aD)
	a = m.M
	je = u8
dn:
	jf = 0
	if jf <= je {
		goto do
	}
	h = 125
	i = g
	j = b
	k = jf
	f = aD
	l = 0
	n = p
	goto a
dm:
	u9 = m.Env.PyObject_SetItem(m, b, jd, aD)
	a = m.M
	je = u9
	goto dn
do:
	jg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jg {
		goto aE
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jh
	if jh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	eN = 0
	co = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[269])))
	vb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[235])))
	vc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[202])))
	vd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[270])))
	aE = Fn11358(m, co+851280, eN, va, eN, vb, vc, vd)
	a = m.M
	if aE == 0 {
		A = 128
		B = g
		C = b
		D = 0
		E = eN
		F = p
		goto d
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vg = m.G11
	vh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[271])))
	if vf != vg {
		goto dp
	}
	vi = m.Env.PyDict_SetItem(m, b, ji, aE)
	a = m.M
	jj = vi
dq:
	jk = 0
	if jk <= jj {
		goto dr
	}
	h = 128
	i = g
	j = b
	k = jk
	f = aE
	l = 0
	n = p
	goto a
dp:
	vj = m.Env.PyObject_SetItem(m, b, ji, aE)
	a = m.M
	jj = vj
	goto dq
dr:
	jl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jl {
		goto aF
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jm
	if jm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	eO = 0
	cp = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[272])))
	vl = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[235])))
	vm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[202])))
	vn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[273])))
	aF = Fn11358(m, cp+851296, eO, vk, eO, vl, vm, vn)
	a = m.M
	if aF == 0 {
		A = 135
		B = g
		C = b
		D = 0
		E = eO
		F = p
		goto d
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vq = m.G11
	vr = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[274])))
	if vp != vq {
		goto ds
	}
	vs = m.Env.PyDict_SetItem(m, b, jn, aF)
	a = m.M
	jo = vs
dt:
	jp = 0
	if jp <= jo {
		goto du
	}
	h = 135
	i = g
	j = b
	k = jp
	f = aF
	l = 0
	n = p
	goto a
ds:
	vt = m.Env.PyObject_SetItem(m, b, jn, aF)
	a = m.M
	jo = vt
	goto dt
du:
	jq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jq {
		goto aG
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jr
	if jr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	eP = 0
	cq = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[275])))
	vv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[235])))
	vw = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[202])))
	vx = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[276])))
	aG = Fn11358(m, cq+851312, eP, vu, eP, vv, vw, vx)
	a = m.M
	if aG == 0 {
		A = 138
		B = g
		C = b
		D = 0
		E = eP
		F = p
		goto d
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vA = m.G11
	vB = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[277])))
	if vz != vA {
		goto dv
	}
	vC = m.Env.PyDict_SetItem(m, b, js, aG)
	a = m.M
	jt = vC
dw:
	ju = 0
	if ju <= jt {
		goto dx
	}
	h = 138
	i = g
	j = b
	k = ju
	f = aG
	l = 0
	n = p
	goto a
dv:
	vD = m.Env.PyObject_SetItem(m, b, js, aG)
	a = m.M
	jt = vD
	goto dw
dx:
	jv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jv {
		goto aH
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jw
	if jw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	eQ = 0
	cr = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[278])))
	vF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[235])))
	vG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[202])))
	vH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[279])))
	aH = Fn11358(m, cr+851328, eQ, vE, eQ, vF, vG, vH)
	a = m.M
	if aH == 0 {
		A = 141
		B = g
		C = b
		D = 0
		E = eQ
		F = p
		goto d
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vK = m.G11
	vL = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[280])))
	if vJ != vK {
		goto dy
	}
	vM = m.Env.PyDict_SetItem(m, b, jx, aH)
	a = m.M
	jy = vM
dz:
	jz = 0
	if jz <= jy {
		goto dA
	}
	h = 141
	i = g
	j = b
	k = jz
	f = aH
	l = 0
	n = p
	goto a
dy:
	vN = m.Env.PyObject_SetItem(m, b, jx, aH)
	a = m.M
	jy = vN
	goto dz
dA:
	jA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jA {
		goto aI
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jB
	if jB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[280])))
	jC = m.Env.PyObject_GetItem(m, b, vP)
	a = m.M
	if jC != 0 {
		bo = jC
		goto aJ
	}
	vQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[280])))
	jD = Fn11353(m, vR)
	a = m.M
	if jD != 0 {
		bo = jD
		goto aJ
	}
	de = 149
	df = g
	dg = b
	dh = p
	goto k
aJ:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vT = m.G11
	vU = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[281])))
	if vS != vT {
		goto dB
	}
	vV = m.Env.PyDict_SetItem(m, b, jE, bo)
	a = m.M
	jF = vV
dC:
	jG = 0
	if jG <= jF {
		goto dD
	}
	h = 149
	i = g
	j = b
	k = jG
	f = bo
	l = 0
	n = p
	goto a
dB:
	vW = m.Env.PyObject_SetItem(m, b, jE, bo)
	a = m.M
	jF = vW
	goto dC
dD:
	jH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jH {
		goto aK
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jI
	if jI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aK:
	eR = 0
	cs = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[282])))
	vY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[235])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[202])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[283])))
	aI = Fn11358(m, cs+851344, eR, vX, eR, vY, vZ, v0)
	a = m.M
	if aI == 0 {
		A = 151
		B = g
		C = b
		D = 0
		E = eR
		F = p
		goto d
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v3 = m.G11
	v4 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[284])))
	if v2 != v3 {
		goto dE
	}
	v5 = m.Env.PyDict_SetItem(m, b, jJ, aI)
	a = m.M
	jK = v5
dF:
	jL = 0
	if jL <= jK {
		goto dG
	}
	h = 151
	i = g
	j = b
	k = jL
	f = aI
	l = 0
	n = p
	goto a
dE:
	v6 = m.Env.PyObject_SetItem(m, b, jJ, aI)
	a = m.M
	jK = v6
	goto dF
dG:
	jM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jM {
		goto aL
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jN
	if jN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	eS = 0
	ct = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[285])))
	v8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[235])))
	v9 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[202])))
	wa = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[286])))
	aj = Fn11358(m, ct+851360, eS, v7, eS, v8, v9, wa)
	a = m.M
	if aj == 0 {
		A = 160
		B = g
		C = b
		D = 0
		E = eS
		F = p
		goto d
	}
	wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	wc = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = eT
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO + 1
dH:
	wd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	we = m.G11
	wf = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[287])))
	if wd != we {
		goto dI
	}
	wg = m.Env.PyDict_SetItem(m, b, jP, aj)
	a = m.M
	jQ = wg
dJ:
	jR = 0
	if jR <= jQ {
		goto dK
	}
	h = 160
	i = g
	j = b
	k = jR
	f = aj
	l = 0
	n = p
	goto a
dI:
	wh = m.Env.PyObject_SetItem(m, b, jP, aj)
	a = m.M
	jQ = wh
	goto dJ
dK:
	jS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jS {
		goto aM
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jT
	if jT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	eU = 0
	cu = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[288])))
	wj = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[235])))
	wk = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[202])))
	wl = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[289])))
	aJ = Fn11358(m, cu+851376, eU, wi, eU, wj, wk, wl)
	a = m.M
	if aJ == 0 {
		A = 173
		B = g
		C = b
		D = 0
		E = eU
		F = p
		goto d
	}
	wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wo = m.G11
	wp = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[290])))
	if wn != wo {
		goto dL
	}
	wq = m.Env.PyDict_SetItem(m, b, jU, aJ)
	a = m.M
	jV = wq
dM:
	jW = 0
	if jW <= jV {
		goto dN
	}
	h = 173
	i = g
	j = b
	k = jW
	f = aJ
	l = 0
	n = p
	goto a
dL:
	wr = m.Env.PyObject_SetItem(m, b, jU, aJ)
	a = m.M
	jV = wr
	goto dM
dN:
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jX {
		goto aN
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jY
	if jY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	eV = 0
	cv = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[291])))
	wt = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[235])))
	wu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[202])))
	wv = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[292])))
	aK = Fn11358(m, cv+851392, eV, ws, eV, wt, wu, wv)
	a = m.M
	if aK == 0 {
		A = 179
		B = g
		C = b
		D = 0
		E = eV
		F = p
		goto d
	}
	ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wy = m.G11
	wz = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[293])))
	if wx != wy {
		goto dO
	}
	wA = m.Env.PyDict_SetItem(m, b, jZ, aK)
	a = m.M
	j0 = wA
dP:
	j1 = 0
	if j1 <= j0 {
		goto dQ
	}
	h = 179
	i = g
	j = b
	k = j1
	f = aK
	l = 0
	n = p
	goto a
dO:
	wB = m.Env.PyObject_SetItem(m, b, jZ, aK)
	a = m.M
	j0 = wB
	goto dP
dQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j2 {
		goto aO
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j3
	if j3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[293])))
	j4 = m.Env.PyObject_GetItem(m, b, wD)
	a = m.M
	if j4 != 0 {
		bp = j4
		goto aP
	}
	wE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[293])))
	j5 = Fn11353(m, wF)
	a = m.M
	if j5 != 0 {
		bp = j5
		goto aP
	}
	de = 184
	df = g
	dg = b
	dh = p
	goto k
aP:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wH = m.G11
	wI = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[294])))
	if wG != wH {
		goto dR
	}
	wJ = m.Env.PyDict_SetItem(m, b, j6, bp)
	a = m.M
	j7 = wJ
dS:
	j8 = 0
	if j8 <= j7 {
		goto dT
	}
	h = 184
	i = g
	j = b
	k = j8
	f = bp
	l = 0
	n = p
	goto a
dR:
	wK = m.Env.PyObject_SetItem(m, b, j6, bp)
	a = m.M
	j7 = wK
	goto dS
dT:
	j9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < j9 {
		goto aQ
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ka
	if ka != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aQ:
	eW = 0
	cw = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[295])))
	wM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[235])))
	wN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[202])))
	wO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[296])))
	aL = Fn11358(m, cw+851408, eW, wL, eW, wM, wN, wO)
	a = m.M
	if aL == 0 {
		A = 186
		B = g
		C = b
		D = 0
		E = eW
		F = p
		goto d
	}
	wP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wR = m.G11
	wS = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[297])))
	if wQ != wR {
		goto dU
	}
	wT = m.Env.PyDict_SetItem(m, b, kb, aL)
	a = m.M
	kc = wT
dV:
	kd = 0
	if kd <= kc {
		goto dW
	}
	h = 186
	i = g
	j = b
	k = kd
	f = aL
	l = 0
	n = p
	goto a
dU:
	wU = m.Env.PyObject_SetItem(m, b, kb, aL)
	a = m.M
	kc = wU
	goto dV
dW:
	ke = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ke {
		goto aR
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kf
	if kf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aR:
	eX = 0
	cx = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[298])))
	wW = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[235])))
	wX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[202])))
	wY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[299])))
	aM = Fn11358(m, cx+851424, eX, wV, eX, wW, wX, wY)
	a = m.M
	if aM == 0 {
		A = 198
		B = g
		C = b
		D = 0
		E = eX
		F = p
		goto d
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w1 = m.G11
	w2 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[300])))
	if w0 != w1 {
		goto dX
	}
	w3 = m.Env.PyDict_SetItem(m, b, kg, aM)
	a = m.M
	kh = w3
dY:
	ki = 0
	if ki <= kh {
		goto dZ
	}
	h = 198
	i = g
	j = b
	k = ki
	f = aM
	l = 0
	n = p
	goto a
dX:
	w4 = m.Env.PyObject_SetItem(m, b, kg, aM)
	a = m.M
	kh = w4
	goto dY
dZ:
	kj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	eY = 0
	cy = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[301])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[235])))
	w7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[202])))
	w8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[302])))
	aN = Fn11358(m, cy+851440, eY, w5, eY, w6, w7, w8)
	a = m.M
	if aN == 0 {
		A = 204
		B = g
		C = b
		D = 0
		E = eY
		F = p
		goto d
	}
	w9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xb = m.G11
	xc = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[303])))
	if xa != xb {
		goto d0
	}
	xd = m.Env.PyDict_SetItem(m, b, kl, aN)
	a = m.M
	km = xd
d1:
	kn = 0
	if kn <= km {
		goto d2
	}
	h = 204
	i = g
	j = b
	k = kn
	f = aN
	l = 0
	n = p
	goto a
d0:
	xe = m.Env.PyObject_SetItem(m, b, kl, aN)
	a = m.M
	km = xe
	goto d1
d2:
	ko = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ko {
		goto aT
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kp
	if kp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aT:
	eZ = 0
	cz = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[304])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[235])))
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[202])))
	xi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[305])))
	aO = Fn11358(m, cz+851456, eZ, xf, eZ, xg, xh, xi)
	a = m.M
	if aO == 0 {
		A = 211
		B = g
		C = b
		D = 0
		E = eZ
		F = p
		goto d
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xl = m.G11
	xm = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[306])))
	if xk != xl {
		goto d3
	}
	xn = m.Env.PyDict_SetItem(m, b, kq, aO)
	a = m.M
	kr = xn
d4:
	ks = 0
	if ks <= kr {
		goto d5
	}
	h = 211
	i = g
	j = b
	k = ks
	f = aO
	l = 0
	n = p
	goto a
d3:
	xo = m.Env.PyObject_SetItem(m, b, kq, aO)
	a = m.M
	kr = xo
	goto d4
d5:
	kt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kt {
		goto aU
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ku
	if ku != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aU:
	e0 = 0
	cA = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[307])))
	xq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[235])))
	xr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[202])))
	xs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[308])))
	ak = Fn11358(m, cA+851472, e0, xp, e0, xq, xr, xs)
	a = m.M
	if ak == 0 {
		A = 224
		B = g
		C = b
		D = 0
		E = e0
		F = p
		goto d
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	xu = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = e1
	kv = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kv {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kv + 1
d6:
	xv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xw = m.G11
	xx = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[309])))
	if xv != xw {
		goto d7
	}
	xy = m.Env.PyDict_SetItem(m, b, kw, ak)
	a = m.M
	kx = xy
d8:
	ky = 0
	if ky <= kx {
		goto d9
	}
	h = 224
	i = g
	j = b
	k = ky
	f = ak
	l = 0
	n = p
	goto a
d7:
	xz = m.Env.PyObject_SetItem(m, b, kw, ak)
	a = m.M
	kx = xz
	goto d8
d9:
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kz {
		goto aV
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kA
	if kA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	e2 = 0
	cB = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[310])))
	xB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[235])))
	xC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[202])))
	xD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[311])))
	al = Fn11358(m, cB+851488, e2, xA, e2, xB, xC, xD)
	a = m.M
	if al == 0 {
		A = 235
		B = g
		C = b
		D = 0
		E = e2
		F = p
		goto d
	}
	xE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	xF = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = e3
	kB = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kB {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kB + 1
ea:
	xG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xH = m.G11
	xI = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[312])))
	if xG != xH {
		goto eb
	}
	xJ = m.Env.PyDict_SetItem(m, b, kC, al)
	a = m.M
	kD = xJ
ec:
	kE = 0
	if kE <= kD {
		goto ed
	}
	h = 235
	i = g
	j = b
	k = kE
	f = al
	l = 0
	n = p
	goto a
eb:
	xK = m.Env.PyObject_SetItem(m, b, kC, al)
	a = m.M
	kD = xK
	goto ec
ed:
	kF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kF {
		goto aW
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kG
	if kG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	e4 = 0
	cC = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[313])))
	xM = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[235])))
	xN = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[202])))
	xO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[314])))
	aP = Fn11358(m, cC+851504, e4, xL, e4, xM, xN, xO)
	a = m.M
	if aP == 0 {
		A = 245
		B = g
		C = b
		D = 0
		E = e4
		F = p
		goto d
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xR = m.G11
	xS = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[315])))
	if xQ != xR {
		goto ee
	}
	xT = m.Env.PyDict_SetItem(m, b, kH, aP)
	a = m.M
	kI = xT
ef:
	kJ = 0
	if kJ <= kI {
		goto eg
	}
	h = 245
	i = g
	j = b
	k = kJ
	f = aP
	l = 0
	n = p
	goto a
ee:
	xU = m.Env.PyObject_SetItem(m, b, kH, aP)
	a = m.M
	kI = xU
	goto ef
eg:
	kK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kK {
		goto aX
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kL
	if kL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	e5 = 0
	cD = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[316])))
	xW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[235])))
	xX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[202])))
	xY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[317])))
	aQ = Fn11358(m, cD+851520, e5, xV, e5, xW, xX, xY)
	a = m.M
	if aQ == 0 {
		A = 257
		B = g
		C = b
		D = 0
		E = e5
		F = p
		goto d
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x1 = m.G11
	x2 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[318])))
	if x0 != x1 {
		goto eh
	}
	x3 = m.Env.PyDict_SetItem(m, b, kM, aQ)
	a = m.M
	kN = x3
ei:
	kO = 0
	if kO <= kN {
		goto ej
	}
	h = 257
	i = g
	j = b
	k = kO
	f = aQ
	l = 0
	n = p
	goto a
eh:
	x4 = m.Env.PyObject_SetItem(m, b, kM, aQ)
	a = m.M
	kN = x4
	goto ei
ej:
	kP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kP {
		goto aY
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kQ
	if kQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aY:
	e6 = 0
	cE = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[319])))
	x6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[235])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[202])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[320])))
	aR = Fn11358(m, cE+851536, e6, x5, e6, x6, x7, x8)
	a = m.M
	if aR == 0 {
		A = 261
		B = g
		C = b
		D = 0
		E = e6
		F = p
		goto d
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yb = m.G11
	yc = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[321])))
	if ya != yb {
		goto ek
	}
	yd = m.Env.PyDict_SetItem(m, b, kR, aR)
	a = m.M
	kS = yd
el:
	kT = 0
	if kT <= kS {
		goto em
	}
	h = 261
	i = g
	j = b
	k = kT
	f = aR
	l = 0
	n = p
	goto a
ek:
	ye = m.Env.PyObject_SetItem(m, b, kR, aR)
	a = m.M
	kS = ye
	goto el
em:
	kU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kU {
		goto aZ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kV
	if kV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	e7 = 0
	cF = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[322])))
	yg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[235])))
	yh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[202])))
	yi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[323])))
	aS = Fn11358(m, cF+851552, e7, yf, e7, yg, yh, yi)
	a = m.M
	if aS == 0 {
		A = 268
		B = g
		C = b
		D = 0
		E = e7
		F = p
		goto d
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yl = m.G11
	ym = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[324])))
	if yk != yl {
		goto en
	}
	yn = m.Env.PyDict_SetItem(m, b, kW, aS)
	a = m.M
	kX = yn
eo:
	kY = 0
	if kY <= kX {
		goto ep
	}
	h = 268
	i = g
	j = b
	k = kY
	f = aS
	l = 0
	n = p
	goto a
en:
	yo = m.Env.PyObject_SetItem(m, b, kW, aS)
	a = m.M
	kX = yo
	goto eo
ep:
	kZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kZ {
		goto a0
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k0
	if k0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[229])))
	bq = Fn11360(m, p, yq, g, b)
	a = m.M
	if bq == 0 {
		de = 92
		df = g
		dg = b
		dh = p
		goto k
	}
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	k1 = 0
	k2 = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[202])))
	yt = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[229])))
	yu = m.Env.PyDict_SetItem(m, ys, yt, bq)
	a = m.M
	if !(k1 <= yu) {
		h = 92
		i = g
		j = b
		k = k1
		f = bq
		l = 0
		n = p
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k3 {
		goto a1
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k4
	if k4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k5 {
		goto a2
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k6
	if k6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a2:
	k7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k7 {
		goto a3
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k8
	if k8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	k9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k9 {
		goto a4
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = la
	if la != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a4:
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[215])))
	bW = Fn11353(m, yw)
	a = m.M
	if bW == 0 {
		y = 1
		z = 277
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bW
	lb = 277
	lc = 0
	O = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if O == 0 {
		dU = lb
		dV = bW
		dW = lc
		dX = 0
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ld {
		goto a5
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = le
	if le != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a5:
	lf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lf {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lf + 1
eq:
	K = Fn11355(m, O)
	a = m.M
	if K == 0 {
		dU = lb
		dV = O
		dW = lc
		dX = O
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lg {
		goto a6
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lh
	if lh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a6:
	V = Fn11356(m, K)
	a = m.M
	if V == 0 {
		li = 0
		b4 = 277
		b5 = K
		b6 = li
		b7 = li
		b8 = O
		goto n
	}
	e8 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[239])))
	yx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[235])))
	yy = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[325])))
	I = Fn11357(m, V, K, lj, lj, yx, yy)
	a = m.M
	if I == 0 {
		de = 277
		df = V
		dg = K
		dh = O
		goto k
	}
	if K == O {
		goto er
	}
	lk = 0
	yz = m.G1
	yA = m.Env.PyDict_SetItemString(m, I, yz+84701, O)
	a = m.M
	if !(lk <= yA) {
		h = 277
		i = V
		j = K
		k = lk
		f = I
		l = 0
		n = O
		goto a
	}
er:
	ll = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ll {
		goto a7
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lm
	if lm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e9 = 0
	fa = 277
	Z = m.Env.PyList_New(m, e9)
	a = m.M
	if Z == e9 {
		dY = fa
		dZ = V
		d0 = K
		d1 = e9
		d2 = I
		goto q
	}
	yB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yC = m.G11
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[326])))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[238])))
	if yB != yC {
		goto es
	}
	yD = m.Env.PyDict_SetItem(m, I, lp, lo)
	a = m.M
	lq = yD
et:
	lr = 0
	if lr <= lq {
		goto eu
	}
	h = 287
	i = V
	j = K
	k = lr
	f = I
	l = 0
	n = Z
	goto a
es:
	yE = m.Env.PyObject_SetItem(m, I, lp, lo)
	a = m.M
	lq = yE
	goto et
eu:
	ls = 0
	cG = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[327])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[235])))
	yH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[202])))
	yI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[328])))
	br = Fn11358(m, cG+851568, 1, yF, ls, yG, yH, yI)
	a = m.M
	if br == 0 {
		h = 289
		i = V
		j = K
		k = ls
		f = I
		l = 0
		n = Z
		goto a
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	lt = 0
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[243])))
	yM = Fn11359(m, I, yL, br)
	a = m.M
	if !(lt <= yM) {
		h = 289
		i = V
		j = K
		k = lt
		f = I
		l = br
		n = Z
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lu {
		goto a8
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lv
	if lv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a8:
	fb = 0
	cH = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[329])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[235])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[202])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[330])))
	am = Fn11358(m, cH+851584, fb, yN, fb, yO, yP, yQ)
	a = m.M
	if am == 0 {
		h = 294
		i = V
		j = K
		k = fb
		f = I
		l = 0
		n = Z
		goto a
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	yS = m.Env.PyList_Append(m, Z, am)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yU = m.G11
	yV = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[259])))
	if yT != yU {
		goto ev
	}
	yW = m.Env.PyDict_SetItem(m, I, lw, am)
	a = m.M
	lx = yW
ew:
	ly = 0
	if ly <= lx {
		goto ex
	}
	h = 294
	i = V
	j = K
	k = ly
	f = I
	l = am
	n = Z
	goto a
ev:
	yX = m.Env.PyObject_SetItem(m, I, lw, am)
	a = m.M
	lx = yX
	goto ew
ex:
	lz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lz {
		goto a9
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lA
	if lA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[239])))
	aT = Fn11360(m, V, yZ, K, I)
	a = m.M
	if aT != 0 {
		goto cP
	}
	lB = fa
	lC = V
	lD = K
	lE = I
	lF = Z
	goto ag
cQ:
	y6 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[254])))
	y7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if lU == 0 {
		goto ey
	}
	y8 = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, aU, lT)
	a = m.M
	bs = y8
ez:
	if bs != 0 {
		goto eA
	}
	d6 = 298
	d7 = aU
	goto J
ey:
	y9 = m.Env.PyObject_GetAttr(m, aU, lT)
	a = m.M
	bs = y9
	goto ez
eA:
	lV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lV {
		goto ba
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lW
	if lW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bs
	lX = 298
	lY = 0
	P = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if P == 0 {
		dU = lX
		dV = bs
		dW = 0
		dX = lY
		goto r
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lZ {
		goto bb
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l1
	if l1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bb:
	l2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l2 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = l2 + 1
eB:
	o = Fn11355(m, P)
	a = m.M
	if o == 0 {
		de = lX
		df = P
		dg = P
		dh = lY
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l3 {
		goto bc
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l4
	if l4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bc:
	fc = 0
	cI = 298
	q = Fn11356(m, o)
	a = m.M
	if q == fc {
		qx = cI
		qy = P
		qz = fc
		qA = o
		goto O
	}
	fd = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[228])))
	za = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[235])))
	zb = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[331])))
	c = Fn11357(m, q, o, l5, l5, za, zb)
	a = m.M
	if c == 0 {
		dY = cI
		dZ = q
		d0 = P
		d1 = fc
		d2 = o
		goto q
	}
	if o == P {
		goto eC
	}
	l6 = 0
	zc = m.G1
	zd = m.Env.PyDict_SetItemString(m, c, zc+84701, P)
	a = m.M
	if zd < l6 {
		r = cI
		s = q
		t = P
		u = l6
		v = o
		w = c
		goto b
	}
eC:
	l7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l7 {
		goto bd
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l8
	if l8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	fe = 0
	cJ = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[332])))
	zf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[235])))
	zg = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[202])))
	zh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[333])))
	an = Fn11358(m, cJ+851600, fe, ze, fe, zf, zg, zh)
	a = m.M
	if an == 0 {
		r = 309
		s = q
		t = fe
		u = 0
		v = o
		w = c
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	zj = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = ff
	l9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l9 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = l9 + 1
eD:
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G11
	zm = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[259])))
	if zk != zl {
		goto eE
	}
	zn = m.Env.PyDict_SetItem(m, c, ma, an)
	a = m.M
	mb = zn
eF:
	mc = 0
	if mc <= mb {
		goto eG
	}
	r = 309
	s = q
	t = an
	u = mc
	v = o
	w = c
	goto b
eE:
	zo = m.Env.PyObject_SetItem(m, c, ma, an)
	a = m.M
	mb = zo
	goto eF
eG:
	md = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < md {
		goto be
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = me
	if me != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	fg = 0
	cK = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[334])))
	zq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[235])))
	zr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[202])))
	zs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[335])))
	aV = Fn11358(m, cK+851616, fg, zp, fg, zq, zr, zs)
	a = m.M
	if aV == 0 {
		r = 322
		s = q
		t = fg
		u = 0
		v = o
		w = c
		goto b
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zv = m.G11
	zw = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[265])))
	if zu != zv {
		goto eH
	}
	zx = m.Env.PyDict_SetItem(m, c, mf, aV)
	a = m.M
	mg = zx
eI:
	mh = 0
	if mh <= mg {
		goto eJ
	}
	r = 322
	s = q
	t = aV
	u = mh
	v = o
	w = c
	goto b
eH:
	zy = m.Env.PyObject_SetItem(m, c, mf, aV)
	a = m.M
	mg = zy
	goto eI
eJ:
	mi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mi {
		goto bf
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mj
	if mj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bf:
	fh = 0
	cL = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[336])))
	zA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[235])))
	zB = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[202])))
	zC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[337])))
	aW = Fn11358(m, cL+851632, fh, zz, fh, zA, zB, zC)
	a = m.M
	if aW == 0 {
		r = 325
		s = q
		t = fh
		u = 0
		v = o
		w = c
		goto b
	}
	zD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zF = m.G11
	zG = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[262])))
	if zE != zF {
		goto eK
	}
	zH = m.Env.PyDict_SetItem(m, c, mk, aW)
	a = m.M
	ml = zH
eL:
	mm = 0
	if mm <= ml {
		goto eM
	}
	r = 325
	s = q
	t = aW
	u = mm
	v = o
	w = c
	goto b
eK:
	zI = m.Env.PyObject_SetItem(m, c, mk, aW)
	a = m.M
	ml = zI
	goto eL
eM:
	mn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mn {
		goto bg
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mo
	if mo != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bg:
	fi = 0
	cM = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[338])))
	zK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[235])))
	zL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[202])))
	zM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[339])))
	aX = Fn11358(m, cM+851648, fi, zJ, fi, zK, zL, zM)
	a = m.M
	if aX == 0 {
		r = 328
		s = q
		t = fi
		u = 0
		v = o
		w = c
		goto b
	}
	zN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zP = m.G11
	zQ = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[268])))
	if zO != zP {
		goto eN
	}
	zR = m.Env.PyDict_SetItem(m, c, mp, aX)
	a = m.M
	mq = zR
eO:
	mr = 0
	if mr <= mq {
		goto eP
	}
	r = 328
	s = q
	t = aX
	u = mr
	v = o
	w = c
	goto b
eN:
	zS = m.Env.PyObject_SetItem(m, c, mp, aX)
	a = m.M
	mq = zS
	goto eO
eP:
	ms = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ms {
		goto bh
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mt
	if mt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	fj = 0
	cN = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[340])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[235])))
	zV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[202])))
	zW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[341])))
	aY = Fn11358(m, cN+851664, fj, zT, fj, zU, zV, zW)
	a = m.M
	if aY == 0 {
		r = 331
		s = q
		t = fj
		u = 0
		v = o
		w = c
		goto b
	}
	zX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zZ = m.G11
	z0 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[274])))
	if zY != zZ {
		goto eQ
	}
	z1 = m.Env.PyDict_SetItem(m, c, mu, aY)
	a = m.M
	mv = z1
eR:
	mw = 0
	if mw <= mv {
		goto eS
	}
	r = 331
	s = q
	t = aY
	u = mw
	v = o
	w = c
	goto b
eQ:
	z2 = m.Env.PyObject_SetItem(m, c, mu, aY)
	a = m.M
	mv = z2
	goto eR
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mx {
		goto bi
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = my
	if my != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	fk = 0
	cO = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[342])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[235])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[202])))
	z6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[343])))
	aZ = Fn11358(m, cO+851680, fk, z3, fk, z4, z5, z6)
	a = m.M
	if aZ == 0 {
		r = 334
		s = q
		t = fk
		u = 0
		v = o
		w = c
		goto b
	}
	z7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z9 = m.G11
	Aa = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[277])))
	if z8 != z9 {
		goto eT
	}
	Ab = m.Env.PyDict_SetItem(m, c, mz, aZ)
	a = m.M
	mA = Ab
eU:
	mB = 0
	if mB <= mA {
		goto eV
	}
	r = 334
	s = q
	t = aZ
	u = mB
	v = o
	w = c
	goto b
eT:
	Ac = m.Env.PyObject_SetItem(m, c, mz, aZ)
	a = m.M
	mA = Ac
	goto eU
eV:
	mC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mC {
		goto bj
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mD
	if mD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bj:
	fl = 0
	cP = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[344])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[235])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[202])))
	Ag = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[345])))
	a0 = Fn11358(m, cP+851696, fl, Ad, fl, Ae, Af, Ag)
	a = m.M
	if a0 == 0 {
		r = 337
		s = q
		t = fl
		u = 0
		v = o
		w = c
		goto b
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Aj = m.G11
	Ak = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[280])))
	if Ai != Aj {
		goto eW
	}
	Al = m.Env.PyDict_SetItem(m, c, mE, a0)
	a = m.M
	mF = Al
eX:
	mG = 0
	if mG <= mF {
		goto eY
	}
	r = 337
	s = q
	t = a0
	u = mG
	v = o
	w = c
	goto b
eW:
	Am = m.Env.PyObject_SetItem(m, c, mE, a0)
	a = m.M
	mF = Am
	goto eX
eY:
	mH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mH {
		goto bk
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mI
	if mI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bk:
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[280])))
	mJ = m.Env.PyObject_GetItem(m, c, Ao)
	a = m.M
	if mJ != 0 {
		bt = mJ
		goto bl
	}
	Ap = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[280])))
	mK = Fn11353(m, Aq)
	a = m.M
	if mK != 0 {
		bt = mK
		goto bl
	}
	mL = 0
	r = 345
	s = q
	t = mL
	u = mL
	v = o
	w = c
	goto b
bl:
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = m.G11
	At = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[281])))
	if Ar != As {
		goto eZ
	}
	Au = m.Env.PyDict_SetItem(m, c, mM, bt)
	a = m.M
	mN = Au
e0:
	mO = 0
	if mO <= mN {
		goto e1
	}
	r = 345
	s = q
	t = bt
	u = mO
	v = o
	w = c
	goto b
eZ:
	Av = m.Env.PyObject_SetItem(m, c, mM, bt)
	a = m.M
	mN = Av
	goto e0
e1:
	mP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mP {
		goto bm
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mQ
	if mQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bm:
	fm = 0
	cQ = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[346])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[235])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[202])))
	Az = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[347])))
	a1 = Fn11358(m, cQ+851712, fm, Aw, fm, Ax, Ay, Az)
	a = m.M
	if a1 == 0 {
		r = 347
		s = q
		t = fm
		u = 0
		v = o
		w = c
		goto b
	}
	AA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	AB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AC = m.G11
	AD = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[284])))
	if AB != AC {
		goto e2
	}
	AE = m.Env.PyDict_SetItem(m, c, mR, a1)
	a = m.M
	mS = AE
e3:
	mT = 0
	if mT <= mS {
		goto e4
	}
	r = 347
	s = q
	t = a1
	u = mT
	v = o
	w = c
	goto b
e2:
	AF = m.Env.PyObject_SetItem(m, c, mR, a1)
	a = m.M
	mS = AF
	goto e3
e4:
	mU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mU {
		goto bn
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mV
	if mV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bn:
	fn = 0
	cR = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[348])))
	AH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[235])))
	AI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[202])))
	AJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[349])))
	ao = Fn11358(m, cR+851728, fn, AG, fn, AH, AI, AJ)
	a = m.M
	if ao == 0 {
		r = 356
		s = q
		t = fn
		u = 0
		v = o
		w = c
		goto b
	}
	AK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	AL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = fo
	mW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mW {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mW + 1
e5:
	AM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AN = m.G11
	AO = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[287])))
	if AM != AN {
		goto e6
	}
	AP = m.Env.PyDict_SetItem(m, c, mX, ao)
	a = m.M
	mY = AP
e7:
	mZ = 0
	if mZ <= mY {
		goto e8
	}
	r = 356
	s = q
	t = ao
	u = mZ
	v = o
	w = c
	goto b
e6:
	AQ = m.Env.PyObject_SetItem(m, c, mX, ao)
	a = m.M
	mY = AQ
	goto e7
e8:
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < m0 {
		goto bo
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = m1
	if m1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	fp = 0
	cS = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[350])))
	AS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[235])))
	AT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[202])))
	AU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[351])))
	a2 = Fn11358(m, cS+851744, fp, AR, fp, AS, AT, AU)
	a = m.M
	if a2 == 0 {
		r = 359
		s = q
		t = fp
		u = 0
		v = o
		w = c
		goto b
	}
	AV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	AW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AX = m.G11
	AY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[271])))
	if AW != AX {
		goto e9
	}
	AZ = m.Env.PyDict_SetItem(m, c, m2, a2)
	a = m.M
	m3 = AZ
fa:
	m4 = 0
	if m4 <= m3 {
		goto fb
	}
	r = 359
	s = q
	t = a2
	u = m4
	v = o
	w = c
	goto b
e9:
	A0 = m.Env.PyObject_SetItem(m, c, m2, a2)
	a = m.M
	m3 = A0
	goto fa
fb:
	m5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < m5 {
		goto bp
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = m6
	if m6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	fq = 0
	cT = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[352])))
	A2 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[235])))
	A3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[202])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[353])))
	a3 = Fn11358(m, cT+851760, fq, A1, fq, A2, A3, A4)
	a = m.M
	if a3 == 0 {
		r = 366
		s = q
		t = fq
		u = 0
		v = o
		w = c
		goto b
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A7 = m.G11
	A8 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[290])))
	if A6 != A7 {
		goto fc
	}
	A9 = m.Env.PyDict_SetItem(m, c, m7, a3)
	a = m.M
	m8 = A9
fd:
	m9 = 0
	if m9 <= m8 {
		goto fe
	}
	r = 366
	s = q
	t = a3
	u = m9
	v = o
	w = c
	goto b
fc:
	Ba = m.Env.PyObject_SetItem(m, c, m7, a3)
	a = m.M
	m8 = Ba
	goto fd
fe:
	na = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < na {
		goto bq
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nb
	if nb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bq:
	fr = 0
	cU = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[354])))
	Bc = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[235])))
	Bd = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[202])))
	Be = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[355])))
	a4 = Fn11358(m, cU+851776, fr, Bb, fr, Bc, Bd, Be)
	a = m.M
	if a4 == 0 {
		r = 372
		s = q
		t = fr
		u = 0
		v = o
		w = c
		goto b
	}
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bh = m.G11
	Bi = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[293])))
	if Bg != Bh {
		goto ff
	}
	Bj = m.Env.PyDict_SetItem(m, c, nc, a4)
	a = m.M
	nd = Bj
fg:
	ne = 0
	if ne <= nd {
		goto fh
	}
	r = 372
	s = q
	t = a4
	u = ne
	v = o
	w = c
	goto b
ff:
	Bk = m.Env.PyObject_SetItem(m, c, nc, a4)
	a = m.M
	nd = Bk
	goto fg
fh:
	nf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nf {
		goto br
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ng
	if ng != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[293])))
	nh = m.Env.PyObject_GetItem(m, c, Bm)
	a = m.M
	if nh != 0 {
		bu = nh
		goto bs
	}
	Bn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[293])))
	ni = Fn11353(m, Bo)
	a = m.M
	if ni != 0 {
		bu = ni
		goto bs
	}
	nj = 0
	r = 378
	s = q
	t = nj
	u = nj
	v = o
	w = c
	goto b
bs:
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = m.G11
	Br = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[294])))
	if Bp != Bq {
		goto fi
	}
	Bs = m.Env.PyDict_SetItem(m, c, nk, bu)
	a = m.M
	nl = Bs
fj:
	nm = 0
	if nm <= nl {
		goto fk
	}
	r = 378
	s = q
	t = bu
	u = nm
	v = o
	w = c
	goto b
fi:
	Bt = m.Env.PyObject_SetItem(m, c, nk, bu)
	a = m.M
	nl = Bt
	goto fj
fk:
	nn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nn {
		goto bt
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = no
	if no != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	fs = 0
	cV = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[356])))
	Bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[235])))
	Bw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[202])))
	Bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[357])))
	a5 = Fn11358(m, cV+851792, fs, Bu, fs, Bv, Bw, Bx)
	a = m.M
	if a5 == 0 {
		r = 380
		s = q
		t = fs
		u = 0
		v = o
		w = c
		goto b
	}
	By = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BA = m.G11
	BB = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[300])))
	if Bz != BA {
		goto fl
	}
	BC = m.Env.PyDict_SetItem(m, c, np, a5)
	a = m.M
	nq = BC
fm:
	nr = 0
	if nr <= nq {
		goto fn
	}
	r = 380
	s = q
	t = a5
	u = nr
	v = o
	w = c
	goto b
fl:
	BD = m.Env.PyObject_SetItem(m, c, np, a5)
	a = m.M
	nq = BD
	goto fm
fn:
	ns = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ns {
		goto bu
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nt
	if nt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bu:
	ft = 0
	cW = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[358])))
	BF = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[235])))
	BG = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[202])))
	BH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[359])))
	a6 = Fn11358(m, cW+851808, ft, BE, ft, BF, BG, BH)
	a = m.M
	if a6 == 0 {
		r = 385
		s = q
		t = ft
		u = 0
		v = o
		w = c
		goto b
	}
	BI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BK = m.G11
	BL = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[360])))
	if BJ != BK {
		goto fo
	}
	BM = m.Env.PyDict_SetItem(m, c, nu, a6)
	a = m.M
	nv = BM
fp:
	nw = 0
	if nw <= nv {
		goto fq
	}
	r = 385
	s = q
	t = a6
	u = nw
	v = o
	w = c
	goto b
fo:
	BN = m.Env.PyObject_SetItem(m, c, nu, a6)
	a = m.M
	nv = BN
	goto fp
fq:
	nx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nx {
		goto bv
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ny
	if ny != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	fu = 0
	cX = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[361])))
	BP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[235])))
	BQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[202])))
	BR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[362])))
	a7 = Fn11358(m, cX+851824, fu, BO, fu, BP, BQ, BR)
	a = m.M
	if a7 == 0 {
		r = 397
		s = q
		t = fu
		u = 0
		v = o
		w = c
		goto b
	}
	BS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	BT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BU = m.G11
	BV = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[303])))
	if BT != BU {
		goto fr
	}
	BW = m.Env.PyDict_SetItem(m, c, nz, a7)
	a = m.M
	nA = BW
fs:
	nB = 0
	if nB <= nA {
		goto ft
	}
	r = 397
	s = q
	t = a7
	u = nB
	v = o
	w = c
	goto b
fr:
	BX = m.Env.PyObject_SetItem(m, c, nz, a7)
	a = m.M
	nA = BX
	goto fs
ft:
	nC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nC {
		goto bw
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nD
	if nD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bw:
	fv = 0
	cY = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[363])))
	BZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[235])))
	B0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[202])))
	B1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[364])))
	a8 = Fn11358(m, cY+851840, fv, BY, fv, BZ, B0, B1)
	a = m.M
	if a8 == 0 {
		r = 404
		s = q
		t = fv
		u = 0
		v = o
		w = c
		goto b
	}
	B2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B4 = m.G11
	B5 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[306])))
	if B3 != B4 {
		goto fu
	}
	B6 = m.Env.PyDict_SetItem(m, c, nE, a8)
	a = m.M
	nF = B6
fv:
	nG = 0
	if nG <= nF {
		goto fw
	}
	h = 404
	i = q
	j = a8
	k = 0
	f = o
	l = c
	n = nG
	goto a
fu:
	B7 = m.Env.PyObject_SetItem(m, c, nE, a8)
	a = m.M
	nF = B7
	goto fv
fw:
	nH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nH {
		goto bx
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nI
	if nI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bx:
	fw = 0
	cZ = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[365])))
	B9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[235])))
	Ca = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[202])))
	Cb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[366])))
	ap = Fn11358(m, cZ+851856, fw, B8, fw, B9, Ca, Cb)
	a = m.M
	if ap == 0 {
		r = 407
		s = q
		t = fw
		u = 0
		v = o
		w = c
		goto b
	}
	Cc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Cd = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = fx
	nJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nJ {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nJ + 1
fx:
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cf = m.G11
	Cg = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[309])))
	if Ce != Cf {
		goto fy
	}
	Ch = m.Env.PyDict_SetItem(m, c, nK, ap)
	a = m.M
	nL = Ch
fz:
	nM = 0
	if nM <= nL {
		goto fA
	}
	h = 407
	i = q
	j = ap
	k = 0
	f = o
	l = c
	n = nM
	goto a
fy:
	Ci = m.Env.PyObject_SetItem(m, c, nK, ap)
	a = m.M
	nL = Ci
	goto fz
fA:
	nN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nN {
		goto by
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nO
	if nO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
by:
	fy = 0
	c0 = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[367])))
	Ck = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[235])))
	Cl = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[202])))
	Cm = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[368])))
	aq = Fn11358(m, c0+851872, fy, Cj, fy, Ck, Cl, Cm)
	a = m.M
	if aq == 0 {
		r = 410
		s = q
		t = fy
		u = 0
		v = o
		w = c
		goto b
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	Co = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = fz
	nP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nP {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = nP + 1
fB:
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cq = m.G11
	Cr = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[312])))
	if Cp != Cq {
		goto fC
	}
	Cs = m.Env.PyDict_SetItem(m, c, nQ, aq)
	a = m.M
	nR = Cs
fD:
	nS = 0
	if nS <= nR {
		goto fE
	}
	h = 410
	i = q
	j = aq
	k = 0
	f = o
	l = c
	n = nS
	goto a
fC:
	Ct = m.Env.PyObject_SetItem(m, c, nQ, aq)
	a = m.M
	nR = Ct
	goto fD
fE:
	nT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nT {
		goto bz
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nU
	if nU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bz:
	fA = 0
	c1 = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[369])))
	Cv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[235])))
	Cw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[202])))
	Cx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[370])))
	a9 = Fn11358(m, c1+851888, fA, Cu, fA, Cv, Cw, Cx)
	a = m.M
	if a9 == 0 {
		r = 422
		s = q
		t = fA
		u = 0
		v = o
		w = c
		goto b
	}
	Cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CA = m.G11
	CB = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[318])))
	if Cz != CA {
		goto fF
	}
	CC = m.Env.PyDict_SetItem(m, c, nV, a9)
	a = m.M
	nW = CC
fG:
	nX = 0
	if nX <= nW {
		goto fH
	}
	h = 422
	i = q
	j = a9
	k = 0
	f = o
	l = c
	n = nX
	goto a
fF:
	CD = m.Env.PyObject_SetItem(m, c, nV, a9)
	a = m.M
	nW = CD
	goto fG
fH:
	nY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nY {
		goto bA
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nZ
	if nZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bA:
	fB = 0
	c2 = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[371])))
	CF = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[235])))
	CG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[202])))
	CH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[372])))
	ba = Fn11358(m, c2+851904, fB, CE, fB, CF, CG, CH)
	a = m.M
	if ba == 0 {
		r = 426
		s = q
		t = fB
		u = 0
		v = o
		w = c
		goto b
	}
	CI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CK = m.G11
	CL = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[321])))
	if CJ != CK {
		goto fI
	}
	CM = m.Env.PyDict_SetItem(m, c, n0, ba)
	a = m.M
	n1 = CM
fJ:
	n2 = 0
	if n2 <= n1 {
		goto fK
	}
	h = 426
	i = q
	j = ba
	k = 0
	f = o
	l = c
	n = n2
	goto a
fI:
	CN = m.Env.PyObject_SetItem(m, c, n0, ba)
	a = m.M
	n1 = CN
	goto fJ
fK:
	n3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < n3 {
		goto bB
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = n4
	if n4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bB:
	fC = 0
	c3 = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[373])))
	CP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[235])))
	CQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[202])))
	CR = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[374])))
	bb = Fn11358(m, c3+851920, fC, CO, fC, CP, CQ, CR)
	a = m.M
	if bb == 0 {
		r = 433
		s = q
		t = fC
		u = 0
		v = o
		w = c
		goto b
	}
	CS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CU = m.G11
	CV = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[324])))
	if CT != CU {
		goto fL
	}
	CW = m.Env.PyDict_SetItem(m, c, n5, bb)
	a = m.M
	n6 = CW
fM:
	n7 = 0
	if n7 <= n6 {
		goto fN
	}
	h = 433
	i = q
	j = bb
	k = 0
	f = o
	l = c
	n = n7
	goto a
fL:
	CX = m.Env.PyObject_SetItem(m, c, n5, bb)
	a = m.M
	n6 = CX
	goto fM
fN:
	n8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < n8 {
		goto bC
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = n9
	if n9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bC:
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[228])))
	bv = Fn11360(m, q, CZ, o, c)
	a = m.M
	if bv == 0 {
		fP = cI
		fQ = q
		fR = o
		fS = c
		goto y
	}
	C0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	oa = 0
	ob = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[202])))
	C2 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[228])))
	C3 = m.Env.PyDict_SetItem(m, C1, C2, bv)
	a = m.M
	if !(oa <= C3) {
		h = cI
		i = q
		j = bv
		k = 0
		f = o
		l = c
		n = oa
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oc {
		goto bD
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = od
	if od != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	oe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oe {
		goto bE
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = of
	if of != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	og = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < og {
		goto bF
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oh
	if oh != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bF:
	oi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oi {
		goto bG
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oj
	if oj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bG:
	dB = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[205])))
	ok = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[231])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[235])))
	C6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[375])))
	d = Fn11357(m, 0, C4, ok, ok, C5, C6)
	a = m.M
	if d == 0 {
		y = 1
		z = 442
		goto c
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C8 = m.G11
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[205])))
	on = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[238])))
	if C7 != C8 {
		goto fO
	}
	C9 = m.Env.PyDict_SetItem(m, d, on, om)
	a = m.M
	oo = C9
fP:
	fD = 0
	if fD <= oo {
		goto fQ
	}
	op = 0
	Q = 460
	R = fD
	S = op
	T = d
	U = op
	goto f
fO:
	Da = m.Env.PyObject_SetItem(m, d, on, om)
	a = m.M
	oo = Da
	goto fP
fQ:
	oq = 461
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		ae = oq
		af = fD
		ag = d
		goto g
	}
	Db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dc = m.G11
	Dd = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[376])))
	if Db != Dc {
		goto fR
	}
	De = m.Env.PyDict_SetItem(m, d, or, bw)
	a = m.M
	os = De
fS:
	ot = 0
	if os < ot {
		fP = oq
		fQ = bw
		fR = d
		fS = ot
		goto y
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ou {
		goto bH
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ov
	if ov != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bH:
	Dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dh = m.G11
	Di = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[377])))
	if Dg != Dh {
		goto fT
	}
	Dj = m.G10
	Dk = m.Env.PyDict_SetItem(m, d, ow, Dj)
	a = m.M
	ox = Dk
fU:
	dC = 0
	if dC <= ox {
		goto fV
	}
	b2 = 462
	b3 = dC
	goto j
fR:
	Df = m.Env.PyObject_SetItem(m, d, or, bw)
	a = m.M
	os = Df
	goto fS
fT:
	Dl = m.G10
	Dm = m.Env.PyObject_SetItem(m, d, ow, Dl)
	a = m.M
	ox = Dm
	goto fU
fV:
	dD = 463
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[226])))
	bc = Fn11353(m, Do)
	a = m.M
	if bc == 0 {
		b2 = dD
		b3 = dC
		goto j
	}
	Dp = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[378])))
	Dq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(Dq)+72))
	if oz == 0 {
		goto fW
	}
	Dr = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bc, oy)
	a = m.M
	bX = Dr
fX:
	if bX == 0 {
		qx = dD
		qy = bc
		qz = dC
		qA = d
		goto O
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oA {
		goto bI
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oB
	if oB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bI:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	oC = 0
	bx = Fn11362(m, bX, e+52, -2147483648, oC)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oD {
		goto bJ
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = oE
	if oE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bJ:
	if bx == 0 {
		ae = dD
		af = oC
		ag = d
		goto g
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Du = m.G11
	Dv = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[379])))
	if Dt != Du {
		goto fY
	}
	Dw = m.Env.PyDict_SetItem(m, d, oF, bx)
	a = m.M
	oG = Dw
fZ:
	oH = 0
	if oG < oH {
		ab = dD
		ac = bx
		ad = oH
		goto h
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oI {
		goto bK
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oJ
	if oJ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bK:
	Dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dz = m.G11
	DA = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[380])))
	if Dy != Dz {
		goto f0
	}
	DB = m.G10
	DC = m.Env.PyDict_SetItem(m, d, oK, DB)
	a = m.M
	oL = DC
f1:
	oM = 0
	if oM <= oL {
		goto f2
	}
	oN = 0
	Q = 464
	R = oM
	S = oN
	T = d
	U = oN
	goto f
fW:
	Ds = m.Env.PyObject_GetAttr(m, bc, oy)
	a = m.M
	bX = Ds
	goto fX
fY:
	Dx = m.Env.PyObject_SetItem(m, d, oF, bx)
	a = m.M
	oG = Dx
	goto fZ
f0:
	DD = m.G10
	DE = m.Env.PyObject_SetItem(m, d, oK, DD)
	a = m.M
	oL = DE
	goto f1
f2:
	DF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DG = m.G11
	DH = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[381])))
	if DF != DG {
		goto f3
	}
	DI = m.G10
	DJ = m.Env.PyDict_SetItem(m, d, oO, DI)
	a = m.M
	oP = DJ
f4:
	oQ = 0
	if oQ <= oP {
		goto f5
	}
	oR = 0
	Q = 465
	R = oQ
	S = oR
	T = d
	U = oR
	goto f
f3:
	DK = m.G10
	DL = m.Env.PyObject_SetItem(m, d, oO, DK)
	a = m.M
	oP = DL
	goto f4
f5:
	dE = 0
	fE = 467
	dF = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[205])))
	DN = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[382])))
	DO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[383])))
	DP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[235])))
	aa = Fn11357(m, dE, DM, DN, DO, DP, dE)
	a = m.M
	if aa == dE {
		ae = fE
		af = dE
		ag = d
		goto g
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	DR = m.G11
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[384])))
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[238])))
	if DQ != DR {
		goto f6
	}
	DS = m.Env.PyDict_SetItem(m, aa, oU, oT)
	a = m.M
	oV = DS
f7:
	fF = 0
	if fF <= oV {
		goto f8
	}
	dQ = 468
	dR = aa
	dS = fF
	dT = d
	goto s
f6:
	DT = m.Env.PyObject_SetItem(m, aa, oU, oT)
	a = m.M
	oV = DT
	goto f7
f8:
	oW = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[205])))
	DV = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[382])))
	DW = m.G8
	bd = Fn11360(m, DW, DV, DU, aa)
	a = m.M
	if bd == 0 {
		dQ = fE
		dR = aa
		dS = fF
		dT = d
		goto s
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DZ = m.G11
	D0 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[382])))
	if DY != DZ {
		goto f9
	}
	D1 = m.Env.PyDict_SetItem(m, d, oX, bd)
	a = m.M
	oY = D1
ga:
	oZ = 0
	if oY < oZ {
		qH = fE
		qI = aa
		qJ = d
		qK = oZ
		qL = bd
		goto M
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bL:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < o2 {
		goto bM
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = o3
	if o3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bM:
	dG = 0
	o4 = 470
	c4 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[385])))
	D4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[235])))
	D5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[202])))
	D6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[386])))
	be = Fn11358(m, c4+851936, dG, D3, dG, D4, D5, D6)
	a = m.M
	if be == dG {
		ae = o4
		af = dG
		ag = d
		goto g
	}
	D7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D9 = m.G11
	Ea = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[259])))
	if D8 != D9 {
		goto gb
	}
	Eb = m.Env.PyDict_SetItem(m, d, o5, be)
	a = m.M
	o6 = Eb
gc:
	o7 = 0
	if o6 < o7 {
		ab = o4
		ac = be
		ad = o7
		goto h
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < o8 {
		goto bN
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = o9
	if o9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bN:
	dH = 0
	pa = 487
	c5 = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[387])))
	Ee = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[235])))
	Ef = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[202])))
	Eg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[388])))
	ar = Fn11358(m, c5+851952, dH, Ed, dH, Ee, Ef, Eg)
	a = m.M
	if ar == dH {
		ae = pa
		af = dH
		ag = d
		goto g
	}
	Eh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	Ei = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = fG
	pb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < pb {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = pb + 1
gd:
	Ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ek = m.G11
	El = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[246])))
	if Ej != Ek {
		goto ge
	}
	Em = m.Env.PyDict_SetItem(m, d, pc, ar)
	a = m.M
	pd = Em
gf:
	pe = 0
	if pd < pe {
		ab = pa
		ac = ar
		ad = pe
		goto h
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < pf {
		goto bO
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = pg
	if pg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bO:
	dI = 0
	ph = 494
	c6 = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[389])))
	Ep = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[235])))
	Eq = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[202])))
	Er = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[390])))
	bf = Fn11358(m, c6+851968, dI, Eo, dI, Ep, Eq, Er)
	a = m.M
	if bf == dI {
		ae = ph
		af = dI
		ag = d
		goto g
	}
	Es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Eu = m.G11
	Ev = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[391])))
	if Et != Eu {
		goto gg
	}
	Ew = m.Env.PyDict_SetItem(m, d, pi, bf)
	a = m.M
	pj = Ew
gh:
	pk = 0
	if pj < pk {
		ab = ph
		ac = bf
		ad = pk
		goto h
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pl {
		goto bP
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pm
	if pm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bP:
	dJ = 0
	pn = 502
	c7 = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[392])))
	Ez = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[235])))
	EA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[202])))
	EB = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[393])))
	bg = Fn11358(m, c7+851984, dJ, Ey, dJ, Ez, EA, EB)
	a = m.M
	if bg == dJ {
		ae = pn
		af = dJ
		ag = d
		goto g
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EE = m.G11
	EF = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[394])))
	if ED != EE {
		goto gi
	}
	EG = m.Env.PyDict_SetItem(m, d, po, bg)
	a = m.M
	pp = EG
gj:
	pq = 0
	if pp < pq {
		ab = pn
		ac = bg
		ad = pq
		goto h
	}
	pr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pr {
		goto bQ
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ps
	if ps != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bQ:
	dK = 0
	fH = 510
	c8 = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[395])))
	EJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[235])))
	EK = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[202])))
	EL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[396])))
	bY = Fn11358(m, c8+852000, dK, EI, dK, EJ, EK, EL)
	a = m.M
	if bY == dK {
		ae = fH
		af = dK
		ag = d
		goto g
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bY
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fI
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[397])))
	by = Fn11362(m, EO, e+52, -2147483647, fI)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pt {
		goto bR
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pu
	if pu != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bR:
	if by == 0 {
		ae = fH
		af = fI
		ag = d
		goto g
	}
	EP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EQ = m.G11
	ER = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[398])))
	if EP != EQ {
		goto gk
	}
	ES = m.Env.PyDict_SetItem(m, d, pv, by)
	a = m.M
	pw = ES
gl:
	px = 0
	if pw < px {
		ab = fH
		ac = by
		ad = px
		goto h
	}
	py = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < py {
		goto bS
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pz
	if pz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bS:
	dL = 0
	fJ = 515
	c9 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[399])))
	EV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[235])))
	EW = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[202])))
	EX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[400])))
	bZ = Fn11358(m, c9+852016, dL, EU, dL, EV, EW, EX)
	a = m.M
	if bZ == dL {
		ae = fJ
		af = dL
		ag = d
		goto g
	}
	EY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bZ
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fK
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[397])))
	bz = Fn11362(m, E0, e+52, -2147483647, fK)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pA {
		goto bT
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pB
	if pB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bT:
	if bz == 0 {
		b2 = fJ
		b3 = fK
		goto j
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E2 = m.G11
	E3 = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[401])))
	if E1 != E2 {
		goto gm
	}
	E4 = m.Env.PyDict_SetItem(m, d, pC, bz)
	a = m.M
	pD = E4
gn:
	pE = 0
	if pD < pE {
		ab = fJ
		ac = bz
		ad = pE
		goto h
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pF {
		goto bU
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pG
	if pG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bU:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[401])))
	pH = m.Env.PyObject_GetItem(m, d, E7)
	a = m.M
	if pH != 0 {
		bh = pH
		goto bV
	}
	E8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[401])))
	pI = Fn11353(m, E9)
	a = m.M
	if pI != 0 {
		bh = pI
		goto bV
	}
	fL = 0
	Q = 521
	R = fL
	S = fL
	T = d
	U = fL
	goto f
f9:
	D2 = m.Env.PyObject_SetItem(m, d, oX, bd)
	a = m.M
	oY = D2
	goto ga
gb:
	Ec = m.Env.PyObject_SetItem(m, d, o5, be)
	a = m.M
	o6 = Ec
	goto gc
ge:
	En = m.Env.PyObject_SetItem(m, d, pc, ar)
	a = m.M
	pd = En
	goto gf
gg:
	Ex = m.Env.PyObject_SetItem(m, d, pi, bf)
	a = m.M
	pj = Ex
	goto gh
gi:
	EH = m.Env.PyObject_SetItem(m, d, po, bg)
	a = m.M
	pp = EH
	goto gj
gk:
	ET = m.Env.PyObject_SetItem(m, d, pv, by)
	a = m.M
	pw = ET
	goto gl
gm:
	E5 = m.Env.PyObject_SetItem(m, d, pC, bz)
	a = m.M
	pD = E5
	goto gn
bV:
	Fa = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[402])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(Fb)+72))
	if pK == 0 {
		goto gp
	}
	Fc = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, bh, pJ)
	a = m.M
	bA = Fc
gq:
	dM = 521
	if bA != 0 {
		goto gr
	}
	fT = dM
	fU = 0
	fV = d
	fW = bh
	goto x
gp:
	Fd = m.Env.PyObject_GetAttr(m, bh, pJ)
	a = m.M
	bA = Fd
	goto gq
gr:
	pL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pL {
		goto bW
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pM
	if pM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bW:
	fM = 0
	da = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[399])))
	Ff = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[235])))
	Fg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[202])))
	Fh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[403])))
	b0 = Fn11358(m, da+852032, fM, Fe, fM, Ff, Fg, Fh)
	a = m.M
	if b0 == 0 {
		Q = dM
		R = bA
		S = fM
		T = d
		U = 0
		goto f
	}
	Fi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = b0
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = pN
	bB = Fn11362(m, bA, e+52, -2147483647, pN)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pO {
		goto bX
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pP
	if pP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pQ {
		goto bY
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pR
	if pR != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bY:
	if bB == 0 {
		fX = dM
		fY = d
		goto w
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fk = m.G11
	Fl = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[401])))
	if Fj != Fk {
		goto gs
	}
	Fm = m.Env.PyDict_SetItem(m, d, pS, bB)
	a = m.M
	pT = Fm
gt:
	pU = 0
	if pT < pU {
		ab = dM
		ac = bB
		ad = pU
		goto h
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pV {
		goto bZ
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pW
	if pW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bZ:
	dN = 0
	pX = 527
	db = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[404])))
	Fp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[235])))
	Fq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[202])))
	Fr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[405])))
	bi = Fn11358(m, db+852048, dN, Fo, dN, Fp, Fq, Fr)
	a = m.M
	if bi == dN {
		b2 = pX
		b3 = dN
		goto j
	}
	Fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fu = m.G11
	Fv = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[274])))
	if Ft != Fu {
		goto gu
	}
	Fw = m.Env.PyDict_SetItem(m, d, pY, bi)
	a = m.M
	pZ = Fw
gv:
	p0 = 0
	if pZ < p0 {
		ab = pX
		ac = bi
		ad = p0
		goto h
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < p1 {
		goto b0
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = p2
	if p2 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b0:
	dO = 0
	fN = 536
	dc = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[406])))
	Fz = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[235])))
	FA = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[202])))
	FB = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[407])))
	bC = Fn11358(m, dc+852064, 2, Fy, dO, Fz, FA, FB)
	a = m.M
	if bC == dO {
		b2 = fN
		b3 = dO
		goto j
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	bD = Fn11363(m, bC)
	a = m.M
	if bD == 0 {
		qD = fN
		qE = bC
		qF = dO
		qG = d
		goto N
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p3 {
		goto b1
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p4
	if p4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b1:
	FD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FE = m.G11
	FF = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[408])))
	if FD != FE {
		goto gw
	}
	FG = m.Env.PyDict_SetItem(m, d, p5, bD)
	a = m.M
	p6 = FG
gx:
	p7 = 0
	if p7 <= p6 {
		goto gy
	}
	fT = fN
	fU = bD
	fV = d
	fW = p7
	goto x
gs:
	Fn = m.Env.PyObject_SetItem(m, d, pS, bB)
	a = m.M
	pT = Fn
	goto gt
gu:
	Fx = m.Env.PyObject_SetItem(m, d, pY, bi)
	a = m.M
	pZ = Fx
	goto gv
gw:
	FH = m.Env.PyObject_SetItem(m, d, p5, bD)
	a = m.M
	p6 = FH
	goto gx
gy:
	p8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p8 {
		goto b2
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = p9
	if p9 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b2:
	dP = 0
	fO = 543
	dd = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[409])))
	FJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[235])))
	FK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[202])))
	FL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[410])))
	bE = Fn11358(m, dd+852080, 2, FI, dP, FJ, FK, FL)
	a = m.M
	if bE == dP {
		b2 = fO
		b3 = dP
		goto j
	}
	FM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	bF = Fn11363(m, bE)
	a = m.M
	if bF == 0 {
		Q = fO
		R = bE
		S = dP
		T = d
		U = 0
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qa {
		goto b3
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qb
	if qb != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b3:
	FN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FO = m.G11
	FP = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[411])))
	if FN != FO {
		goto gz
	}
	FQ = m.Env.PyDict_SetItem(m, d, qc, bF)
	a = m.M
	qd = FQ
gA:
	qe = 0
	if qd < qe {
		ab = fO
		ac = bF
		ad = qe
		goto h
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qf {
		goto b4
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qg
	if qg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b4:
	qh = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[205])))
	FT = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[231])))
	qi = 442
	FU = m.G8
	bG = Fn11360(m, FU, FT, FS, d)
	a = m.M
	if bG == 0 {
		fX = qi
		fY = d
		goto w
	}
	FV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	qj = 0
	qk = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[202])))
	FX = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[231])))
	FY = m.Env.PyDict_SetItem(m, FW, FX, bG)
	a = m.M
	if FY < qj {
		ab = qi
		ac = bG
		ad = qj
		goto h
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ql {
		goto b5
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qm
	if qm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b5:
	qn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qn {
		goto b6
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qo
	if qo != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b6:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto e
	}
	qp = 0
	qq = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[202])))
	F0 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[412])))
	F1 = m.Env.PyDict_SetItem(m, FZ, F0, b1)
	a = m.M
	if qp <= F1 {
		goto gB
	}
	qr = 0
	Q = 1
	R = qp
	S = qr
	T = b1
	U = qr
	goto f
gz:
	FR = m.Env.PyObject_SetItem(m, d, qc, bF)
	a = m.M
	qd = FR
	goto gA
gB:
	qs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qs {
		goto i
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qt
	if qt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
cb:
	F9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F9 != 0 {
		goto i
	}
	Ga = m.G1
	Gb = m.G3
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	m.Env.PyErr_SetString(m, Gc, Ga+47863)
	a = m.M
	goto i
cd:
	q9 = 0
	goto ce
}
