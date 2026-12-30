//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p8"
	"unsafe"
)

func Fn4106(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, sz, b, sA, gw, sB, sC, sD, gx, gy, cn, I, gz, gA, gB, gC int32
	var gD, gE, c3, sE, sF, sG, sH, c4, gF, c5, gG, sI, c6, sJ, gH, c7 int32
	var sK, gI, c8, gJ, gK, c9, gL, gM, da, r, aW, gN, gO, db, sL, sM int32
	var aH, co, ap, sN, sO, gP, gQ, sP, gR, gS, dc, aX, sQ, sR, dd, cp int32
	var de, df, cq, cr, dg, dh, cs, di, sS, sT, gT, gU, ct, sU, cu, gV int32
	var gW, sV, gX, gY, dj, cv, gZ, sW, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var dk, dl, sX, sY, sZ, g8, s0, g9, dm, s1, ha, aY, s2, hb, s3, hc int32
	var s4, hd, s5, he, aZ, s6, s7, hf, a0, hg, hh, hi, hj, s8, s9, hk int32
	var ta, tb, hl, tc, a1, a2, hm, hn, ho, hp, hq, td, hr, te, tf, tg int32
	var th, hs, dn, ti, tj, tk, tl, ht, do, tm, tn, hu, hv, to, tp, hw int32
	var tq, hx, tr, hy, ts, hz, tt, hA, tu, hB, J, tv, a3, tw, tx, cw int32
	var hC, hD, hE, ty, tz, tA, dp, hF, hG, aI, tB, tC, cx, hH, hI, hJ int32
	var tD, tE, tF, dq, hK, hL, aJ, tG, tH, cy, hM, hN, hO, tI, tJ, tK int32
	var dr, hP, hQ, aK, a4, tL, tM, ds, hR, tN, tO, tP, dt, hS, hT, du int32
	var tQ, tR, tS, tT, tU, tV, tW, cz, tX, tY, tZ, t0, hU, t1, t2, t3 int32
	var t4, dv, t5, t6, t7, t8, t9, dw, ua, a5, ub, uc, aq, dx, hV, ud int32
	var hW, aL, dy, ue, uf, ug, hX, hY, dz, hZ, h0, dA, uh, a6, ui, uj int32
	var ar, dB, uk, h1, aM, dC, ul, um, un, h2, h3, dD, h4, h5, dE, uo int32
	var a7, up, uq, as, dF, ur, h6, aN, dG, us, ut, uu, h7, h8, dH, h9 int32
	var ia, dI, uv, a8, uw, ux, at, dJ, uy, ib, aO, dK, uz, uA, uB, ic int32
	var id, dL, ie, ig, dM, uC, K, uD, uE, au, dN, uF, ih, aP, ii, uG int32
	var uH, uI, ij, ik, cA, il, im, uJ, uK, aQ, in, io, uL, uM, uN, L int32
	var dO, uO, ip, uP, iq, uQ, uR, av, ir, is, uS, uT, N, uU, it, uV int32
	var iu, uW, uX, dP, iv, iw, uY, aR, ix, iy, iz, iA, iB, dQ, iC, iD int32
	var dR, iE, uZ, u0, u1, iF, iG, u2, u3, O, u4, iH, u5, iI, u6, u7 int32
	var dS, iJ, iK, u8, dT, u, iL, iM, dU, iN, iO, iP, u9, iQ, x, iR int32
	var dV, iS, iT, iU, dW, y, cB, iV, iW, va, l, iX, vb, vc, iY, iZ int32
	var vd, ve, vf, cC, vg, vh, i0, i1, vi, vj, vk, cD, vl, vm, i2, i3 int32
	var vn, vo, vp, cE, vq, vr, i4, i5, vs, vt, vu, cF, vv, vw, i6, i7 int32
	var vx, vy, vz, cG, vA, vB, i8, dX, vC, vD, vE, aw, vF, i9, ja, vG int32
	var vH, vI, jb, jc, jd, je, dY, jf, jg, jh, ji, jj, vJ, vK, P, vL int32
	var jk, vM, jl, vN, vO, dZ, jm, jn, vP, d0, v, jo, jp, d1, jq, jr int32
	var js, vQ, jt, ju, o, d2, jv, jw, jx, d3, jy, jz, vR, n, s, cH int32
	var jA, vS, vT, jB, jC, vU, vV, vW, cI, vX, vY, jD, jE, vZ, v0, v1 int32
	var cJ, v2, v3, jF, jG, v4, v5, v6, cK, v7, v8, jH, jI, v9, wa, wb int32
	var cL, wc, wd, jJ, d4, we, wf, wg, ax, wh, jK, jL, wi, wj, wk, jM int32
	var jN, jO, jP, d5, jQ, jR, jS, jT, jU, jV, a9, wl, wm, wn, wo, ay int32
	var wp, jW, jX, wq, wr, ws, jY, jZ, j0, j1, ba, wt, wu, wv, ww, az int32
	var wx, j2, j3, wy, wz, wA, j4, j5, wB, wC, Q, wD, j6, wE, j7, wF int32
	var wG, d6, j8, j9, d7, ka, d8, wH, wI, R, wJ, kb, wK, kc, wL, wM int32
	var aA, kd, ke, wN, p, d9, kf, kg, kh, ki, kj, kk, kl, km, wO, ea int32
	var i, bb, kn, ko, wP, kp, wQ, h, wR, kq, wS, wT, kr, ks, wU, wV int32
	var wW, kt, wX, wY, wZ, w0, ku, cM, w1, w2, S, w3, kv, w4, kw, w5 int32
	var w6, A, kx, ky, w7, kz, w8, kA, w9, xa, T, kB, kC, xb, xc, xd int32
	var kD, xe, xf, kE, kF, kG, kH, kI, bc, xg, xh, xi, xj, U, xk, xl int32
	var xm, xn, kJ, xo, xp, kK, kL, kM, kN, kO, bd, xq, xr, xs, xt, B int32
	var xu, xv, eb, kP, xw, xx, xy, kQ, xz, xA, kR, kS, kT, kU, be, xB int32
	var xC, xD, xE, V, kV, xF, xG, xH, xI, kW, xJ, xK, kX, kY, kZ, k0 int32
	var bf, xL, xM, xN, xO, W, k1, xP, xQ, xR, xS, k2, xT, xU, k3, k4 int32
	var k5, k6, bg, xV, xW, xX, xY, X, k7, xZ, x0, x1, x2, k8, x3, x4 int32
	var k9, la, lb, lc, bh, x5, x6, x7, x8, Y, ld, x9, ya, yb, yc, le int32
	var yd, ye, lf, lg, lh, li, bi, yf, yg, yh, yi, t, lj, yj, ec, yk int32
	var yl, lk, ym, yn, ll, yo, yp, yq, yr, ys, lm, yt, yu, ln, lo, lp int32
	var lq, bj, yv, yw, yx, yy, Z, lr, yz, yA, yB, yC, ls, yD, yE, lt int32
	var lu, lv, lw, bk, yF, yG, yH, yI, aa, lx, yJ, yK, yL, yM, ly, yN int32
	var yO, lz, lA, lB, lC, bl, yP, yQ, yR, yS, ab, lD, yT, yU, yV, yW int32
	var lE, yX, yY, lF, lG, lH, lI, bm, yZ, y0, y1, y2, C, lJ, y3, y4 int32
	var ed, lK, y5, y6, y7, lL, y8, y9, lM, lN, lO, lP, bn, za, zb, zc int32
	var zd, ac, lQ, ze, zf, zg, zh, lR, zi, zj, lS, lT, lU, lV, bo, zk int32
	var zl, zm, zn, ad, lW, zo, zp, zq, zr, lX, zs, zt, lY, lZ, l1, l2 int32
	var bp, zu, zv, zw, zx, D, l3, zy, zz, ee, l4, zA, zB, zC, l5, zD int32
	var zE, l6, l7, l8, l9, bq, zF, zG, zH, zI, ae, ma, zJ, zK, zL, zM int32
	var mb, zN, zO, mc, md, me, mf, br, zP, zQ, zR, zS, af, mg, zT, zU int32
	var zV, zW, mh, zX, zY, mi, mj, mk, ml, mm, bs, zZ, z0, z1, z2, aS int32
	var z3, z4, z5, aB, mn, mo, mp, z6, z7, z8, mq, z9, Aa, mr, ms, mt int32
	var mu, bt, Ab, Ac, Ad, Ae, ag, mv, Af, Ag, Ah, Ai, mw, Aj, Ak, mx int32
	var my, mz, mA, bu, Al, Am, An, Ao, ah, mB, Ap, Aq, Ar, As, mC, At int32
	var Au, mD, mE, mF, mG, bv, Av, Aw, Ax, Ay, ai, mH, Az, AA, AB, AC int32
	var mI, AD, AE, mJ, mK, mL, mM, bw, AF, AG, AH, AI, aj, mN, AJ, q int32
	var AK, AL, AM, mO, AN, AO, mP, mQ, mR, mS, bx, AP, AQ, AR, AS, ak int32
	var mT, AT, AU, AV, AW, mU, AX, AY, mV, mW, mX, mY, by, AZ, A0, A1 int32
	var A2, al, mZ, A3, A4, A5, A6, m0, A7, A8, m1, m2, m3, m4, bz, A9 int32
	var Ba, Bb, Bc, am, m5, Bd, Be, Bf, Bg, m6, Bh, Bi, m7, m8, m9, na int32
	var Bj, cN, Bk, Bl, aC, Bm, nb, nc, Bn, Bo, Bp, nd, ne, nf, ng, nh int32
	var ni, ef, nj, nk, nl, Bq, Br, bA, cO, cP, Bs, nm, Bt, nn, Bu, Bv int32
	var aD, eg, no, np, nq, nr, ns, nt, nu, aE, nv, bB, an, cQ, eh, nw int32
	var nx, ei, ny, nz, Bw, c, ej, nA, Bx, By, Bz, cR, nB, nC, BA, BB int32
	var nD, nE, nF, BC, BD, nG, nH, BE, BF, BG, nI, BH, BI, BJ, BK, nJ int32
	var nK, BL, BM, BN, nL, BO, BP, BQ, BR, nM, nN, BS, BT, BU, nO, BV int32
	var BW, BX, BY, nP, nQ, nR, bC, BZ, B0, B1, B2, ek, B3, B4, B5, el int32
	var nS, B6, B7, B8, nT, nU, B9, Ca, nV, nW, em, nX, nY, en, bD, Cb int32
	var Cc, Cd, Ce, eo, Cf, Cg, Ch, Ci, nZ, n0, Cj, Ck, n1, n2, ep, n3 int32
	var n4, eq, bE, Cl, Cm, Cn, Co, er, Cp, Cq, Cr, es, n5, Cs, Ct, Cu int32
	var n6, n7, Cv, Cw, n8, n9, et, oa, ob, eu, bF, Cx, Cy, Cz, CA, ev int32
	var CB, CC, CD, CE, oc, od, CF, CG, oe, of, ew, og, oh, ex, bG, CH int32
	var CI, CJ, CK, ey, CL, CM, CN, CO, oi, oj, CP, CQ, ok, ol, ez, om int32
	var on, eA, bH, CR, CS, CT, CU, eB, CV, CW, CX, CY, oo, op, CZ, C0 int32
	var oq, or, eC, os, ot, eD, bI, C1, C2, C3, C4, eE, C5, C6, C7, C8 int32
	var ou, ov, C9, Da, ow, ox, eF, oy, oz, eG, bJ, Db, Dc, Dd, De, eH int32
	var Df, Dg, Dh, Di, oA, oB, Dj, Dk, oC, oD, eI, oE, oF, eJ, bK, Dl int32
	var Dm, Dn, Do, eK, Dp, Dq, Dr, Ds, oG, oH, Dt, Du, oI, oJ, eL, oK int32
	var oL, eM, bL, Dv, Dw, Dx, Dy, eN, Dz, DA, DB, DC, oM, oN, DD, DE int32
	var oO, oP, eO, oQ, oR, eP, bM, DF, DG, DH, DI, eQ, DJ, DK, DL, eR int32
	var oS, DM, DN, DO, oT, oU, DP, DQ, oV, oW, eS, oX, oY, eT, bN, DR int32
	var DS, DT, DU, eU, DV, DW, DX, DY, oZ, o0, DZ, D0, o1, o2, eV, o3 int32
	var o4, eW, bO, D1, D2, D3, D4, eX, D5, D6, D7, D8, o5, o6, D9, Ea int32
	var o7, o8, eY, o9, pa, eZ, bP, Eb, Ec, Ed, Ee, e0, Ef, Eg, Eh, Ei int32
	var pb, pc, Ej, Ek, pd, pe, e1, pf, pg, e2, bQ, El, Em, En, Eo, e3 int32
	var Ep, Eq, Er, Es, ph, pi, Et, Eu, pj, pk, e4, pl, pm, e5, bR, Ev int32
	var Ew, Ex, Ey, e6, Ez, EA, EB, EC, pn, po, ED, EE, pp, pq, e7, pr int32
	var ps, e8, bS, EF, EG, EH, EI, e9, EJ, EK, EL, EM, pt, pu, EN, EO int32
	var pv, pw, fa, px, py, fb, bT, EP, EQ, ER, ES, fc, ET, EU, EV, EW int32
	var pz, pA, EX, EY, pB, pC, fd, pD, pE, fe, bU, EZ, E0, E1, E2, ff int32
	var E3, E4, E5, E6, pF, pG, E7, E8, pH, pI, fg, pJ, pK, fh, bV, E9 int32
	var Fa, Fb, Fc, fi, Fd, Fe, Ff, Fg, pL, pM, Fh, Fi, pN, pO, fj, pP int32
	var pQ, fk, bW, Fj, Fk, Fl, Fm, fl, Fn, Fo, Fp, Fq, pR, pS, Fr, Fs int32
	var pT, pU, fm, pV, pW, fn, bX, Ft, Fu, Fv, Fw, fo, Fx, Fy, Fz, FA int32
	var pX, pY, FB, FC, pZ, p0, fp, p1, p2, fq, bY, FD, FE, FF, FG, fr int32
	var FH, FI, FJ, FK, p3, p4, FL, FM, p5, p6, fs, p7, p8, ft, bZ, FN int32
	var FO, FP, FQ, fu, FR, FS, FT, FU, p9, qa, FV, FW, qb, qc, fv, qd int32
	var qe, fw, b0, FX, FY, FZ, F0, fx, F1, F2, F3, F4, qf, qg, F5, F6 int32
	var qh, qi, fy, qj, qk, fz, b1, F7, F8, F9, Ga, fA, Gb, Gc, Gd, Ge int32
	var ql, qm, Gf, Gg, qn, qo, fB, qp, qq, fC, b2, Gh, Gi, Gj, Gk, fD int32
	var Gl, Gm, Gn, Go, qr, qs, Gp, Gq, qt, qu, fE, qv, qw, fF, b3, Gr int32
	var Gs, Gt, Gu, fG, Gv, Gw, Gx, Gy, qx, qy, Gz, GA, qz, qA, fH, qB int32
	var qC, fI, b4, GB, GC, GD, GE, fJ, GF, GG, GH, GI, qD, qE, GJ, GK int32
	var qF, qG, fK, qH, qI, fL, b5, GL, GM, GN, GO, fM, GP, GQ, GR, GS int32
	var qJ, qK, GT, GU, qL, qM, fN, qN, qO, fO, b6, GV, GW, GX, GY, fP int32
	var GZ, G4, Ha, Hb, qP, qQ, Hc, Hd, qR, qS, fQ, qT, qU, fR, b7, He int32
	var Hf, Hg, Hh, fS, Hi, Hj, Hk, fT, qV, Hl, Hm, Hn, qW, qX, Ho, Hp int32
	var qY, qZ, fU, q0, q1, fV, b8, Hq, Hr, Hs, Ht, fW, Hu, Hv, Hw, Hx int32
	var q2, q3, Hy, Hz, q4, q5, fX, q6, q7, fY, b9, HA, HB, HC, HD, fZ int32
	var HE, HF, HG, HH, q8, q9, HI, HJ, ra, rb, f0, rc, rd, f1, ca, HK int32
	var HL, HM, HN, f2, HO, HP, HQ, HR, re, rf, HS, HT, rg, rh, f3, ri int32
	var rj, f4, cb, HU, HV, HW, HX, f5, HY, HZ, H0, f6, rk, H1, H2, H3 int32
	var rl, rm, H4, H5, rn, ro, f7, rp, rq, f8, cc, H6, H7, H8, H9, f9 int32
	var Ia, Ib, Ic, Id, rr, rs, Ie, If, rt, ru, ga, rv, rw, gb, cd, Ig int32
	var Ih, Ii, Ij, gc, Ik, Il, Im, In, rx, ry, Io, Ip, rz, rA, gd, rB int32
	var rC, ge, ce, Iq, Ir, Is, It, gf, Iu, Iv, Iw, Ix, rD, rE, Iy, Iz int32
	var rF, rG, gg, rH, rI, gh, cf, IA, IB, IC, ID, gi, IE, IF, IG, gj int32
	var rJ, IH, II, IJ, rK, rL, IK, IL, rM, rN, gk, rO, rP, rQ, IM, cS int32
	var IN, cg, gl, IO, rR, rS, IP, IQ, IR, IS, gm, rT, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, aT, r2, r3, IT, IU, IV, r4, r5, j, k, r6, r7 int32
	var r8, r9, aU, aV, sa, w, ch, ci, sb, sc, IW, IX, IY, sd, se, sf int32
	var sg, sh, si, E, F, G, sj, d, e, f, g, cT, sk, sl, cj, ck int32
	var cl, cm, IZ, gn, gp, gq, gr, gs, cU, cV, cW, cX, cY, sm, sn, aF int32
	var z, cZ, c0, aG, c1, so, sp, sq, sr, ss, st, I0, su, I1, I2, gt int32
	var sv, c2, I3, sw, sx, I4, I5, I6, I7, H, I8, I9, sy, gu, gv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sI, vF, wh, wp, wx, xk, xu, xF, xP, xZ, x9, yj, yz, yJ, yT, y3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ze, zo, zy, zJ, zT, z3, Af, Ap, Az, AJ, AT, A3, Bd, Bm, B3, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cp, CB, CL, CV, C5, Df, Dp, Dz, DJ, DV, D5, Ef, Ep, Ez, EJ, ET
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E3, Fd, Fn, Fx, FH, FR, F1, Gb, Gl, Gv, GF, GP, GZ, Hi, Hu, HE
	_, _, _, _, _, _, _ = HO, HY, Ia, Ik, Iu, IE, IO
	ao = 0
	sz = m.G0
	b = sz - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	sA = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[0])))
	if gw == ao {
		goto bP
	}
	if gw == l0 {
		gu = b
		gv = ao
		goto r
	}
	sB = m.G1
	sC = m.G6
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	m.Env.PyErr_SetString(m, sD, sB+96601)
	a = m.M
	gu = b
	gv = -1
r:
	m.G0 = gu + 272
	return gv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
bQ:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[0]))) = l0
	cn = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1]))) = cn
	I = 1
	if cn == 0 {
		E = I
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gz + 1
bR:
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[2]))) = gB
	if gB == 0 {
		E = I
		goto d
	}
	gC = m.G1
	gD = m.Env.PyImport_AddModuleRef(m, gC+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3]))) = gD
	if gD == 0 {
		E = I
		goto d
	}
	gE = 0
	c3 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	sF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2])))
	sG = m.Env.PyObject_SetAttrString(m, sE, c3+83040, sF)
	a = m.M
	if sG < gE {
		F = gE
		G = I
		goto e
	}
	sH = m.G7
	c4 = *(*int32)(unsafe.Add(a, uint32(sH)))
	if c4&-65536 == 51314688 {
		goto s
	}
	gF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c4)>>(uint(gF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c5 + 38323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c5 + 50801
	gG = b + 64
	sI = m.Env.PyOS_snprintf(m, gG, int32(200), c5+74492, b+gF)
	a = m.M
	c6 = 0
	sJ = m.Env.PyErr_WarnEx(m, c6, gG, int32(1))
	a = m.M
	if c6 <= sJ {
		goto s
	}
	gH = 0
	d = c6
	e = 1
	f = gH
	g = gH
a:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < sk {
		goto m
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = sl
	if sl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
m:
	cj = d
	ck = e
	cl = g
	cm = f
i:
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gn = cj
	gp = ck
	gq = IZ
	gr = cl
	gs = cm
bS:
	if gq == 0 {
		aF = gn
		z = b
		cZ = gp
		c0 = gr
		aG = gs
		goto n
	}
	cU = gn
	cV = gp
	cW = gq
	cX = gr
	cY = gs
bT:
	sm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sm {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sn
	if sn != 0 {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aF = cU
	z = b
	cZ = cV
	c0 = cX
	aG = cY
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if c1 == 0 {
		goto o
	}
	so = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < so {
		goto o
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = sp
	if sp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
o:
	if aG == 0 {
		goto p
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sq {
		goto p
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sr
	if sr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ss {
		goto q
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = st
	if st != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	I0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[0])))
	if su == 0 {
		goto bU
	}
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[1])))
	if c0^1|base.B2i32(I2 == 0) != 0 {
		c2 = su
		goto bV
	}
	gt = m.G1
	Fn4117(m, gt+38318, cZ, gt+1880)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[0])))
	if sv == 0 {
		H = z
		goto f
	}
	c2 = sv
bV:
	I3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[0]))) = 0
	sw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < sw {
		H = z
		goto f
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = sx
	if sx != 0 {
		H = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	H = z
f:
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[0])))
	if I9 != 0 {
		goto bW
	}
	sy = -1
bX:
	gu = H
	gv = sy
	goto r
e:
	sj = 0
	d = F
	e = G
	f = sj
	g = sj
	goto a
d:
	F = 0
	G = E
	goto e
s:
	c7 = 0
	sK = m.G1
	gI = m.Env.PyTuple_New(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[4]))) = gI
	if gI == c7 {
		F = c7
		G = I
		goto e
	}
	c8 = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+98896, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[5]))) = gK
	if gK == c8 {
		F = c8
		G = I
		goto e
	}
	c9 = 0
	gL = m.G1
	gM = m.Env.PyUnicode_FromStringAndSize(m, gL+98896, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[6]))) = gM
	if gM == c9 {
		F = c9
		G = I
		goto e
	}
	da = 0
	r = m.Env.PyBytes_FromStringAndSize(m, da, int32(10532))
	a = m.M
	if r == da {
		F = da
		G = I
		goto e
	}
	aW = r + 16
	gN = 0
	gO = gN
	db = gN
bY:
	sL = m.G1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL+341904+db))))
	aH = gO
	co = sM | 65280
	ap = db + 1
bZ:
	if co&1 == 0 {
		goto b0
	}
	sN = m.G1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(sN+341904+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aH))) = uint8(sO)
	gP = 1
	cq = aH + gP
	cr = ap + gP
b1:
	if 10532 <= uint32(cq) {
		goto b2
	}
	if co&512 == 0 {
		gO = cq
		db = cr
		goto bY
	}
	aH = cq
	co = int32(uint32(co) >> 1)
	ap = cr
	goto bZ
b2:
	if cr != 5800 {
		goto b3
	}
	dg = 0
	dh = dg
	cs = dg
	di = dg
b4:
	sS = m.G1
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(sS+340208+cs))))
	gT = sT & 63
	gU = 0
	ct = m.Env.PyUnicode_DecodeUTF8(m, aW+dh, gT, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ct == gU {
		cu = ct
		goto t
	}
	if uint32(di) < 36 {
		cu = ct
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cu = sU
t:
	if cu != 0 {
		goto b5
	}
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto u
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	G = 1
	goto e
b0:
	gQ = ap + 2
	sP = m.G1
	gR = sP + 341904 + ap
	gS = int32(*(*int8)(unsafe.Add(a, uint32(gR))))
	dc = gS & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(gR+1))))
	if gS <= -1 {
		goto b6
	}
	dd = gQ
	cp = aX
	de = dc
v:
	df = cp + 3
	if df == 0 {
		goto b7
	}
	base.MemoryCopy(m, aW+aH, aW+(aH-(de+cp))+-3, df)
b7:
	cq = df + aH
	cr = dd
	goto b1
b6:
	if !(base.I32_extend8_s(aX) < 0) {
		dd = gQ
		cp = aX & 31
		de = aX<<2&384 + dc
		goto v
	}
	sQ = m.G1
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(sQ+341904+ap+2))))
	dd = ap + 3
	cp = sR
	de = aX<<7&16256 + dc
	goto v
w:
	si = 0
	d = sh
	e = sd
	f = si
	g = si
	goto a
x:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	F = 0
	G = sg
	goto e
b3:
	IW = m.G1
	IX = m.G6
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	m.Env.PyErr_SetString(m, IY, IW+73750)
	a = m.M
	sd = 1
	se = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < se {
		sh = 0
		goto w
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sf
	if sf != 0 {
		sh = 0
		goto w
	}
	sg = sd
	goto x
b8:
	dj = gX
	cv = -272
b9:
	gZ = m.G1
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(gZ+341632+cv+272))))
	g0 = sW & 511
	g1 = m.Env.PyBytes_FromStringAndSize(m, aW+dj, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ+805636+cv+2084))) = g1
	if g1 != 0 {
		goto ca
	}
	g2 = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		sb = 0
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		sb = 0
		goto y
	}
	sg = g2
	goto x
b5:
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV+805636+cs+396))) = cu
	gX = dh + gT
	gY = di + 1
	if gY != 354 {
		dh = gX
		cs = cs + 4
		di = gY
		goto b4
	}
	goto b8
y:
	sc = 0
	d = sc
	e = g2
	f = sb
	g = sc
	goto a
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g6 {
		goto z
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g7
	if g7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	dk = 396
cc:
	dl = 1
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX+805636+dk)))
	sZ = m.Env.PyObject_Hash(m, sY)
	a = m.M
	if sZ == -1 {
		E = dl
		goto d
	}
	g8 = dk + 4
	if g8 != 2084 {
		dk = g8
		goto cc
	}
	s0 = m.G1
	g9 = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[7]))) = g9
	if g9 == 0 {
		E = dl
		goto d
	}
	dm = 0
	s1 = m.G1
	ha = m.Env.PyLong_FromLong(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[8]))) = ha
	if ha == dm {
		F = dm
		G = dl
		goto e
	}
	aY = 1
	s2 = m.G1
	hb = m.Env.PyLong_FromLong(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[9]))) = hb
	if hb == 0 {
		E = aY
		goto d
	}
	s3 = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[10]))) = hc
	if hc == 0 {
		E = aY
		goto d
	}
	s4 = m.G1
	hd = m.Env.PyLong_FromLong(m, int32(1024))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[11]))) = hd
	if hd == 0 {
		E = aY
		goto d
	}
	s5 = m.G1
	he = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[12]))) = he
	if he == 0 {
		E = aY
		goto d
	}
	aZ = 0
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		w = aZ
		goto c
	}
	s7 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = s7
	hf = 1
	a0 = m.Env.PyTuple_Pack(m, hf, b)
	a = m.M
	if a0 == 0 {
		goto cd
	}
	hg = m.G1
	hh = Fn4107(m, 0, hg+679536, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[13]))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hi {
		hk = hh
		goto ce
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hj
	if hj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cf:
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[13])))
	hk = s9
ce:
	if hk != 0 {
		goto cg
	}
cd:
	ta = m.Env.PyErr_Occurred(m)
	a = m.M
	if ta != 0 {
		ch = aZ
		ci = hf
		goto h
	}
cg:
	tb = m.Env.PyErr_Occurred(m)
	a = m.M
	if tb != 0 {
		w = aZ
		goto c
	}
	hl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if hl == 0 {
		goto j
	}
	tc = m.G1
	a1 = m.Env.PyUnicode_FromStringAndSize(m, tc+89535, int32(9))
	a = m.M
	if a1 == 0 {
		goto j
	}
	a2 = m.Env.PyObject_GetItem(m, hl, a1)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto j
	}
	ho = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hp {
		goto B
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hq
	if hq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if ho == -1 {
		goto j
	}
	td = m.G1
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[14]))) = ho
ch:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[15])))
	if th == 0 {
		goto C
	}
	hs = 0
	dn = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[0])))
	tj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[16])))
	tk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[17])))
	tl = m.Env.PyObject_SetAttr(m, ti, tj, tk)
	a = m.M
	if hs <= tl {
		goto C
	}
	ht = 1
	d = 0
	e = ht
	f = hs
	g = ht
	goto a
ca:
	g5 = cv + 4
	if g5 != 0 {
		dj = dj + g0
		cv = g5
		goto b9
	}
	goto cb
h:
	d = ch
	e = ci
	f = 0
	g = 1
	goto a
c:
	ch = w
	ci = 1
	goto h
j:
	hr = 1
	te = m.G1
	*(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[14]))) = hr
	tf = m.Env.PyErr_Occurred(m)
	a = m.M
	if tf != 0 {
		ch = aZ
		ci = hr
		goto h
	}
	goto ch
C:
	do = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if do == 0 {
		w = aZ
		goto c
	}
	tm = m.G1
	tn = m.Env.PyDict_GetItemString(m, do, tm+38323)
	a = m.M
	if tn != 0 {
		goto ci
	}
	hu = 0
	hv = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[0])))
	tp = m.Env.PyDict_SetItemString(m, do, hv+38323, to)
	a = m.M
	if tp < hu {
		w = hu
		goto c
	}
ci:
	hw = 0
	tq = Fn4108(m)
	a = m.M
	if tq < hw {
		w = hw
		goto c
	}
	hx = 0
	tr = Fn4109(m)
	a = m.M
	if tr < hx {
		w = hx
		goto c
	}
	hy = 0
	ts = Fn4110(m)
	a = m.M
	if ts < hy {
		w = hy
		goto c
	}
	hz = 0
	tt = Fn4111(m)
	a = m.M
	if tt < hz {
		w = hz
		goto c
	}
	hA = 0
	tu = Fn4112(m)
	a = m.M
	if tu < hA {
		w = hA
		goto c
	}
	hB = 0
	J = 1
	tv = Fn4113(m)
	a = m.M
	if !(hB <= tv) {
		d = hB
		e = 1
		f = 0
		g = J
		goto a
	}
	a3 = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[18])))
	cw = Fn4114(m, tx, a3, a3, a3, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	hC = 5
	if cw == 0 {
		d = a3
		e = hC
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	hD = 0
	hE = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	tz = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[18])))
	tA = m.Env.PyDict_SetItem(m, ty, tz, cw)
	a = m.M
	if !(hD <= tA) {
		d = 0
		e = hC
		f = hD
		g = J
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hF = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hF {
		goto D
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hG
	if hG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[19])))
	cx = Fn4114(m, tC, aI, aI, aI, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	hH = 6
	if cx == 0 {
		d = aI
		e = hH
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	hI = 0
	hJ = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	tE = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[19])))
	tF = m.Env.PyDict_SetItem(m, tD, tE, cx)
	a = m.M
	if !(hI <= tF) {
		d = 0
		e = hH
		f = hI
		g = J
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hK {
		goto E
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hL
	if hL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
E:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[20])))
	cy = Fn4114(m, tH, aJ, aJ, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cy
	hM = 7
	if cy == 0 {
		d = aJ
		e = hM
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	hN = 0
	hO = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[20])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, cy)
	a = m.M
	if !(hN <= tK) {
		d = 0
		e = hM
		f = hN
		g = J
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hP {
		goto F
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hQ
	if hQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
F:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4115(m, a4, b+60, b+52, b+48)
	a = m.M
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[21])))
	ds = Fn4114(m, tM, aK, aK, aK, aK)
	a = m.M
	if ds == aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	hR = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[1])))
	tO = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[21])))
	tP = m.Env.PyDict_SetItem(m, tN, tO, ds)
	a = m.M
	if tP < 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hS {
		goto H
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hT
	if hT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
H:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4105(m, tQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	tR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4105(m, tR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	tS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4105(m, tS)
	a = m.M
cj:
	dw = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ua
	a5 = 1
	ub = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[23])))
	uc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[24])))
	aq = Fn4114(m, ub, b+64, a5, uc, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	dx = 13
	hV = 0
	if aq != 0 {
		goto ck
	}
	d = hV
	e = dx
	f = 0
	g = a5
	goto a
g:
	sa = 0
	d = sa
	e = aU
	f = sa
	g = aV
	goto a
G:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4105(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tU = m.G3
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = Fn4116(m, a4, tV)
	a = m.M
	if tW != 0 {
		goto cl
	}
	hU = 9
cm:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4119(m, a4, t1, t2, t3)
	a = m.M
	aU = hU
	aV = J
	goto g
cn:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4105(m, t4)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4105(m, t5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4105(m, t6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4119(m, a4, t7, t8, t9)
	a = m.M
	goto cj
cl:
	cz = m.G1
	Fn4117(m, cz+38323, 9, cz+1880)
	a = m.M
	Fn4118(m, a4, b+56, b+44, b+40)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	tY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[21])))
	tZ = m.G5
	t0 = m.Env.PyDict_SetItem(m, tX, tY, tZ)
	a = m.M
	if 0 <= t0 {
		goto cn
	}
	hU = 11
	goto cm
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ud = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[22])))
	aL = Fn4120(m, aq, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if aL == 0 {
		d = hV
		e = dx
		f = 0
		g = a5
		goto a
	}
	dy = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[1])))
	ug = m.Env.PyDict_SetItem(m, uf, hW, aL)
	a = m.M
	if ug < dy {
		d = dy
		e = dx
		f = dy
		g = a5
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hX {
		goto I
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hY
	if hY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	hZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hZ {
		goto J
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h0
	if h0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dA = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uh
	a6 = 1
	ui = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
	uj = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	ar = Fn4114(m, ui, b+64, a6, uj, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	dB = 14
	if ar == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	uk = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[25])))
	aM = Fn4120(m, ar, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	if aM == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	dC = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	un = m.Env.PyDict_SetItem(m, um, h1, aM)
	a = m.M
	if un < dC {
		d = dC
		e = dB
		f = dC
		g = a6
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h2 {
		goto K
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h3
	if h3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	h4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h4 {
		goto L
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h5
	if h5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dE = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uo
	a7 = 1
	up = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	uq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[24])))
	as = Fn4114(m, up, b+64, a7, uq, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dF = 15
	if as == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	ur = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[26])))
	aN = Fn4120(m, as, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if aN == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	dG = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	uu = m.Env.PyDict_SetItem(m, ut, h6, aN)
	a = m.M
	if uu < dG {
		d = dG
		e = dF
		f = dG
		g = a7
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dI = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uv
	a8 = 1
	uw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[23])))
	ux = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[24])))
	at = Fn4114(m, uw, b+64, a8, ux, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dJ = 16
	if at == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	uy = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[27])))
	aO = Fn4120(m, at, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	if aO == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	dK = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[1])))
	uB = m.Env.PyDict_SetItem(m, uA, ib, aO)
	a = m.M
	if uB < dK {
		d = dK
		e = dJ
		f = dK
		g = a8
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	ie = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dM = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	K = 1
	uD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[29])))
	uE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[30])))
	au = Fn4114(m, uD, b+64, K, uE, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	dN = 17
	if au == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	uF = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[28])))
	aP = Fn4120(m, au, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	if aP == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	ii = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	uI = m.Env.PyDict_SetItem(m, uH, ih, aP)
	a = m.M
	if !(ii <= uI) {
		d = 0
		e = dN
		f = ii
		g = K
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ij {
		goto Q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ik
	if ik != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	il = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < il {
		goto R
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = im
	if im != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[21])))
	aQ = Fn4121(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	if aQ == 0 {
		ch = 0
		ci = 19
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto S
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	uL = m.G5
	if aQ == uL {
		goto k
	}
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[21])))
	L = Fn4121(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	dO = 20
	if L != 0 {
		goto co
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
T:
	cj = r7
	ck = r8
	cl = 1
	cm = r9
	goto i
U:
	r7 = 0
	r8 = 82
	r9 = r6
	goto T
cp:
	Bs = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[31])))
	Bt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(Bt)+72))
	if nn == 0 {
		goto cq
	}
	Bu = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, bA, nm)
	a = m.M
	aD = Bu
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	if aD != 0 {
		goto cs
	}
	aU = 263
	aV = 1
	goto g
l:
	cj = 0
	ck = cO
	cl = 1
	cm = cP
	goto i
k:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[19])))
	O = Fn4121(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O != 0 {
		goto ct
	}
	ch = 0
	ci = 23
	goto h
co:
	uO = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[32])))
	uP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(uP)+72))
	if iq == 0 {
		goto cu
	}
	uQ = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, L, ip)
	a = m.M
	av = uQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if av != 0 {
		goto cw
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
cu:
	uR = m.Env.PyObject_GetAttr(m, L, ip)
	a = m.M
	av = uR
	goto cv
cw:
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[21])))
	N = Fn4121(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		d = cA
		e = dO
		f = 0
		g = K
		goto a
	}
	uU = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[33])))
	uV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if iu == 0 {
		goto cx
	}
	uW = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, N, it)
	a = m.M
	dP = uW
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	if dP != 0 {
		goto cz
	}
	cO = 20
	cP = 0
	goto l
cx:
	uX = m.Env.PyObject_GetAttr(m, N, it)
	a = m.M
	dP = uX
	goto cy
cz:
	iv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iv {
		goto W
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iw
	if iw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	uY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uY
	aR = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	ix = 1
	iy = 20
	if aR == 0 {
		aU = iy
		aV = ix
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iz {
		goto X
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iA
	if iA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iC {
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iD
	if iD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	iE = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[1])))
	u0 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[34])))
	u1 = m.Env.PyDict_SetItem(m, uZ, u0, aR)
	a = m.M
	if u1 < dR {
		d = iB
		e = iy
		f = dR
		g = ix
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto k
ct:
	u4 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[35])))
	u5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if iI == 0 {
		goto cA
	}
	u6 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, O, iH)
	a = m.M
	dS = u6
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	if dS != 0 {
		goto cC
	}
	cO = 23
	cP = 0
	goto l
cA:
	u7 = m.Env.PyObject_GetAttr(m, O, iH)
	a = m.M
	dS = u7
	goto cB
cC:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iJ {
		goto Z
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u8
	dT = 1
	u = m.Env.PyTuple_FromArray(m, b+64, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	iL = 23
	iM = 0
	if u == 0 {
		d = iM
		e = iL
		f = 0
		g = dT
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iN {
		goto aa
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iO
	if iO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		iQ = u
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iP + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = u9
cD:
	x = Fn4122(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	iR = 0
	if x == iR {
		d = iM
		e = iL
		f = iR
		g = dT
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iS = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iS {
		goto ab
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iT
	if iT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
ab:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iU
	dW = Fn4123(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	if dW == 0 {
		cU = iU
		cV = 23
		cW = x
		cX = 1
		cY = 0
		goto bT
	}
	y = 1
	cB = 23
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[36])))
	va = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[37])))
	l = Fn4124(m, dW, x, iW, iW, va)
	a = m.M
	if l == 0 {
		aU = cB
		aV = y
		goto g
	}
	if x == u {
		goto cE
	}
	iX = 0
	vb = m.G1
	vc = m.Env.PyDict_SetItemString(m, l, vb+83216, u)
	a = m.M
	if vc < iX {
		d = iX
		e = cB
		f = l
		g = y
		goto a
	}
cE:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ac
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ve = m.G9
	vf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[38])))
	if vd != ve {
		goto cF
	}
	vg = m.Env.PyDict_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vg
cG:
	i1 = 0
	if i1 <= i0 {
		goto cH
	}
	d = i1
	e = 24
	f = l
	g = y
	goto a
cF:
	vh = m.Env.PyObject_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vh
	goto cG
cH:
	vi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vj = m.G9
	vk = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[39])))
	if vi != vj {
		goto cI
	}
	vl = m.Env.PyDict_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vl
cJ:
	i3 = 0
	if i3 <= i2 {
		goto cK
	}
	d = i3
	e = 25
	f = l
	g = y
	goto a
cI:
	vm = m.Env.PyObject_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vm
	goto cJ
cK:
	vn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vo = m.G9
	vp = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[40])))
	if vn != vo {
		goto cL
	}
	vq = m.Env.PyDict_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vq
cM:
	i5 = 0
	if i5 <= i4 {
		goto cN
	}
	d = i5
	e = 26
	f = l
	g = y
	goto a
cL:
	vr = m.Env.PyObject_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vr
	goto cM
cN:
	vs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vt = m.G9
	vu = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[41])))
	if vs != vt {
		goto cO
	}
	vv = m.Env.PyDict_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vv
cP:
	i7 = 0
	if i7 <= i6 {
		goto cQ
	}
	d = i7
	e = 27
	f = l
	g = y
	goto a
cO:
	vw = m.Env.PyObject_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vw
	goto cP
cQ:
	vx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vy = m.G9
	vz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[42])))
	if vx != vy {
		goto cR
	}
	vA = m.Env.PyDict_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vA
cS:
	dX = 0
	if dX <= i8 {
		goto cT
	}
	d = dX
	e = 28
	f = l
	g = y
	goto a
cR:
	vB = m.Env.PyObject_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vB
	goto cS
cT:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vE = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[36])))
	aw = Fn4125(m, vD, vE, x, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	if aw == 0 {
		d = dX
		e = cB
		f = l
		g = y
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i9 = 0
	ja = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	vH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[36])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, aw)
	a = m.M
	if vI < i9 {
		d = i9
		e = cB
		f = l
		g = y
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jb {
		goto ad
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jc
	if jc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jd {
		goto ae
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = je
	if je != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jf = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jf {
		goto af
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jg
	if jg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
af:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		goto ag
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[19])))
	P = Fn4121(m, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if P == 0 {
		d = jh
		e = 31
		f = 0
		g = y
		goto a
	}
	vL = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[35])))
	vM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if jl == 0 {
		goto cU
	}
	vN = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, P, jk)
	a = m.M
	dZ = vN
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	if dZ != 0 {
		goto cW
	}
	cO = 31
	cP = 0
	goto l
cU:
	vO = m.Env.PyObject_GetAttr(m, P, jk)
	a = m.M
	dZ = vO
	goto cV
cW:
	jm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jm {
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jn
	if jn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vP
	d0 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	jo = 31
	jp = 0
	if v == 0 {
		d = jp
		e = jo
		f = 0
		g = d0
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jq {
		goto ai
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jr
	if jr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	js = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < js {
		jt = v
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = js + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jt = vQ
cX:
	ju = 0
	o = Fn4122(m, jt)
	a = m.M
	if o == ju {
		d = jp
		e = jo
		f = ju
		g = d0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto aj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aj:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	d3 = Fn4123(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	if d3 == 0 {
		r7 = jx
		r8 = 31
		r9 = o
		goto T
	}
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[43])))
	vR = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[37])))
	n = Fn4124(m, d3, o, jz, jz, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	s = 1
	cH = 31
	if n == 0 {
		d = 0
		e = cH
		f = o
		g = s
		goto a
	}
	if o == v {
		goto cY
	}
	jA = 0
	vS = m.G1
	vT = m.Env.PyDict_SetItemString(m, n, vS+83216, v)
	a = m.M
	if !(jA <= vT) {
		d = jA
		e = cH
		f = o
		g = s
		goto a
	}
cY:
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jB {
		goto ak
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jC
	if jC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vV = m.G9
	vW = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[44])))
	if vU != vV {
		goto cZ
	}
	vX = m.Env.PyDict_SetItem(m, n, cI, cI)
	a = m.M
	jD = vX
c0:
	jE = 0
	if jE <= jD {
		goto c1
	}
	d = jE
	e = 41
	f = o
	g = s
	goto a
cZ:
	vY = m.Env.PyObject_SetItem(m, n, cI, cI)
	a = m.M
	jD = vY
	goto c0
c1:
	vZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v0 = m.G9
	v1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[45])))
	if vZ != v0 {
		goto c2
	}
	v2 = m.Env.PyDict_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v2
c3:
	jG = 0
	if jG <= jF {
		goto c4
	}
	d = jG
	e = 42
	f = o
	g = s
	goto a
c2:
	v3 = m.Env.PyObject_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v3
	goto c3
c4:
	v4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v5 = m.G9
	v6 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[46])))
	if v4 != v5 {
		goto c5
	}
	v7 = m.Env.PyDict_SetItem(m, n, cK, cK)
	a = m.M
	jH = v7
c6:
	jI = 0
	if jI <= jH {
		goto c7
	}
	d = jI
	e = 43
	f = o
	g = s
	goto a
c5:
	v8 = m.Env.PyObject_SetItem(m, n, cK, cK)
	a = m.M
	jH = v8
	goto c6
c7:
	v9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wa = m.G9
	wb = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[47])))
	if v9 != wa {
		goto c8
	}
	wc = m.Env.PyDict_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wc
c9:
	d4 = 0
	if d4 <= jJ {
		goto da
	}
	d = d4
	e = 44
	f = o
	g = s
	goto a
c8:
	wd = m.Env.PyObject_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wd
	goto c9
da:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[43])))
	ax = Fn4125(m, wf, wg, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	if ax == 0 {
		d = d4
		e = cH
		f = o
		g = s
		goto a
	}
	wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	jK = 0
	jL = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	wj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[43])))
	wk = m.Env.PyDict_SetItem(m, wi, wj, ax)
	a = m.M
	if !(jK <= wk) {
		d = jK
		e = cH
		f = o
		g = s
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jM {
		goto al
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jN
	if jN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jO {
		goto am
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jP
	if jP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jQ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jQ {
		goto an
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jR
	if jR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
an:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	jV = 47
	a9 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	wm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	wn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	wo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	ay = Fn4126(m, a9+678480, wl, 0, wm, wn, wo)
	a = m.M
	if ay == 0 {
		d = jS
		e = jV
		f = 0
		g = s
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jW = 0
	jX = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	wr = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[48])))
	ws = m.Env.PyDict_SetItem(m, wq, wr, ay)
	a = m.M
	if ws < jW {
		d = jW
		e = jV
		f = ay
		g = s
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jY {
		goto ap
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jZ
	if jZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	j0 = 61
	j1 = 0
	ba = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	wu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	wv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	ww = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[51])))
	az = Fn4126(m, ba+678496, wt, j1, wu, wv, ww)
	a = m.M
	if az == 0 {
		d = j1
		e = j0
		f = 0
		g = s
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	j2 = 0
	j3 = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	wz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[50])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, az)
	a = m.M
	if wA < j2 {
		d = j2
		e = j0
		f = az
		g = s
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[27])))
	Q = Fn4121(m, wC)
	a = m.M
	if Q == 0 {
		aU = 82
		aV = s
		goto g
	}
	wD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[52])))
	wE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if j7 == 0 {
		goto db
	}
	wF = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, Q, j6)
	a = m.M
	d6 = wF
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	if d6 == 0 {
		r6 = Q
		goto U
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j8 {
		goto ar
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j9
	if j9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	d7 = 1
	ka = 83
	d8 = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[27])))
	R = Fn4121(m, wI)
	a = m.M
	if R != 0 {
		goto dd
	}
	d = d8
	e = ka
	f = 0
	g = d7
	goto a
db:
	wG = m.Env.PyObject_GetAttr(m, Q, j6)
	a = m.M
	d6 = wG
	goto dc
dd:
	wJ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[53])))
	wK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if kc == 0 {
		goto de
	}
	wL = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, R, kb)
	a = m.M
	aA = wL
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if aA == 0 {
		d = d8
		e = ka
		f = R
		g = d7
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		goto as
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wN
	p = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p != 0 {
		goto dg
	}
	d = d8
	e = 82
	f = 0
	g = d7
	goto a
de:
	wM = m.Env.PyObject_GetAttr(m, R, kb)
	a = m.M
	aA = wM
	goto df
dg:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kf = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kf {
		goto at
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = kg
	if kg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kh {
		goto au
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ki
	if ki != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	kj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kj + 1
dh:
	kk = Fn4122(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		r6 = p
		goto U
	}
	kl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kl {
		goto av
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = km
	if km != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	wO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ea = Fn4123(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	i = 1
	bb = 82
	kn = 0
	if ea == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	ko = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[54])))
	wQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[37])))
	h = Fn4124(m, ea, wP, kp, kp, wQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	wR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wR == p {
		goto di
	}
	kq = 0
	wS = m.G1
	wT = m.Env.PyDict_SetItemString(m, h, wS+83216, p)
	a = m.M
	if !(kq <= wT) {
		d = kq
		e = bb
		f = p
		g = i
		goto a
	}
di:
	kr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kr {
		goto aw
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ks
	if ks != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	wU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wV = m.G9
	wW = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[55])))
	if wU != wV {
		goto dj
	}
	wX = m.G31
	wY = m.Env.PyDict_SetItem(m, h, kt, wX)
	a = m.M
	ku = wY
dk:
	cM = 0
	if cM <= ku {
		goto dl
	}
	d = 0
	e = 85
	f = cM
	g = i
	goto a
dj:
	wZ = m.G31
	w0 = m.Env.PyObject_SetItem(m, h, kt, wZ)
	a = m.M
	ku = w0
	goto dk
dl:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[22])))
	S = Fn4121(m, w2)
	a = m.M
	if S == 0 {
		d = 0
		e = 86
		f = cM
		g = i
		goto a
	}
	w3 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[56])))
	w4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if kw == 0 {
		goto dm
	}
	w5 = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, S, kv)
	a = m.M
	A = w5
dn:
	if A != 0 {
		goto do
	}
	d = 0
	e = 86
	f = S
	g = i
	goto a
dm:
	w6 = m.Env.PyObject_GetAttr(m, S, kv)
	a = m.M
	A = w6
	goto dn
do:
	kx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kx {
		goto ax
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ky
	if ky != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	w7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[57])))
	w8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if kA == 0 {
		goto dp
	}
	w9 = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, A, kz)
	a = m.M
	T = w9
dq:
	if T != 0 {
		goto dr
	}
	d = A
	e = 86
	f = cM
	g = i
	goto a
dp:
	xa = m.Env.PyObject_GetAttr(m, A, kz)
	a = m.M
	T = xa
	goto dq
dr:
	kB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kB {
		goto ay
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kC
	if kC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	xb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xc = m.G9
	xd = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[58])))
	if xb != xc {
		goto ds
	}
	xe = m.Env.PyDict_SetItem(m, h, kD, T)
	a = m.M
	kE = xe
dt:
	kF = 0
	if kF <= kE {
		goto du
	}
	d = kF
	e = 86
	f = T
	g = i
	goto a
ds:
	xf = m.Env.PyObject_SetItem(m, h, kD, T)
	a = m.M
	kE = xf
	goto dt
du:
	kG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kG {
		goto az
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kH
	if kH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	kI = 0
	bc = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[59])))
	xh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	xi = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	xj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	U = Fn4126(m, bc+678512, xg, kI, xh, xi, xj)
	a = m.M
	if U == 0 {
		d = kI
		e = 88
		f = 0
		g = i
		goto a
	}
	xk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xm = m.G9
	xn = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[61])))
	if xl != xm {
		goto dv
	}
	xo = m.Env.PyDict_SetItem(m, h, kJ, U)
	a = m.M
	kK = xo
dw:
	kL = 0
	if kL <= kK {
		goto dx
	}
	d = kL
	e = 88
	f = U
	g = i
	goto a
dv:
	xp = m.Env.PyObject_SetItem(m, h, kJ, U)
	a = m.M
	kK = xp
	goto dw
dx:
	kM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kM {
		goto aA
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kN
	if kN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	kO = 0
	bd = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	xr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[37])))
	xs = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	xt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[63])))
	B = Fn4126(m, bd+678528, xq, kO, xr, xs, xt)
	a = m.M
	if B == 0 {
		d = kO
		e = 93
		f = 0
		g = i
		goto a
	}
	xu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	xv = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = eb
	kP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kP + 1
dy:
	xw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xx = m.G9
	xy = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[65])))
	if xw != xx {
		goto dz
	}
	xz = m.Env.PyDict_SetItem(m, h, kQ, B)
	a = m.M
	kR = xz
dA:
	kS = 0
	if kS <= kR {
		goto dB
	}
	d = kS
	e = 93
	f = B
	g = i
	goto a
dz:
	xA = m.Env.PyObject_SetItem(m, h, kQ, B)
	a = m.M
	kR = xA
	goto dA
dB:
	kT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kT {
		goto aB
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kU
	if kU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	be = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[66])))
	xC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	xD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	xE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[67])))
	V = Fn4126(m, be+678544, xB, 0, xC, xD, xE)
	a = m.M
	if V == 0 {
		kV = 0
		d = kV
		e = 97
		f = kV
		g = i
		goto a
	}
	xF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xH = m.G9
	xI = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[68])))
	if xG != xH {
		goto dC
	}
	xJ = m.Env.PyDict_SetItem(m, h, kW, V)
	a = m.M
	kX = xJ
dD:
	kY = 0
	if kY <= kX {
		goto dE
	}
	d = kY
	e = 97
	f = V
	g = i
	goto a
dC:
	xK = m.Env.PyObject_SetItem(m, h, kW, V)
	a = m.M
	kX = xK
	goto dD
dE:
	kZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kZ {
		goto aC
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = k0
	if k0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	bf = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	xM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	xN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	xO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	W = Fn4126(m, bf+678560, xL, 0, xM, xN, xO)
	a = m.M
	if W == 0 {
		k1 = 0
		d = k1
		e = 100
		f = k1
		g = i
		goto a
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xR = m.G9
	xS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[71])))
	if xQ != xR {
		goto dF
	}
	xT = m.Env.PyDict_SetItem(m, h, k2, W)
	a = m.M
	k3 = xT
dG:
	k4 = 0
	if k4 <= k3 {
		goto dH
	}
	d = k4
	e = 100
	f = W
	g = i
	goto a
dF:
	xU = m.Env.PyObject_SetItem(m, h, k2, W)
	a = m.M
	k3 = xU
	goto dG
dH:
	k5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k5 {
		goto aD
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k6
	if k6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	bg = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	xW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	xX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	xY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	X = Fn4126(m, bg+678576, xV, 0, xW, xX, xY)
	a = m.M
	if X == 0 {
		k7 = 0
		d = k7
		e = 103
		f = k7
		g = i
		goto a
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x1 = m.G9
	x2 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[74])))
	if x0 != x1 {
		goto dI
	}
	x3 = m.Env.PyDict_SetItem(m, h, k8, X)
	a = m.M
	k9 = x3
dJ:
	la = 0
	if la <= k9 {
		goto dK
	}
	d = la
	e = 103
	f = X
	g = i
	goto a
dI:
	x4 = m.Env.PyObject_SetItem(m, h, k8, X)
	a = m.M
	k9 = x4
	goto dJ
dK:
	lb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lb {
		goto aE
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lc
	if lc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	bh = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
	x6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	x7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	x8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	Y = Fn4126(m, bh+678592, x5, 0, x6, x7, x8)
	a = m.M
	if Y == 0 {
		ld = 0
		d = ld
		e = 106
		f = ld
		g = i
		goto a
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yb = m.G9
	yc = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[77])))
	if ya != yb {
		goto dL
	}
	yd = m.Env.PyDict_SetItem(m, h, le, Y)
	a = m.M
	lf = yd
dM:
	lg = 0
	if lg <= lf {
		goto dN
	}
	d = lg
	e = 106
	f = Y
	g = i
	goto a
dL:
	ye = m.Env.PyObject_SetItem(m, h, le, Y)
	a = m.M
	lf = ye
	goto dM
dN:
	lh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lh {
		goto aF
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = li
	if li != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	bi = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[78])))
	yg = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	yh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	yi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[79])))
	t = Fn4126(m, bi+678608, yf, 0, yg, yh, yi)
	a = m.M
	if t == 0 {
		lj = 0
		d = lj
		e = 120
		f = lj
		g = i
		goto a
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	ec = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[80])))
	lk = m.Env.PyObject_CallObject(m, yl, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = lk
	if lk == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[20])))
	ll = Fn4121(m, yn)
	a = m.M
	if ll == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	yo = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(yo)+8)) = ll
	yp = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = yp + 2331
	yq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yr = m.G9
	ys = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[81])))
	if yq != yr {
		goto dO
	}
	yt = m.Env.PyDict_SetItem(m, h, lm, t)
	a = m.M
	ln = yt
dP:
	lo = 0
	if lo <= ln {
		goto dQ
	}
	d = lo
	e = 120
	f = t
	g = i
	goto a
dO:
	yu = m.Env.PyObject_SetItem(m, h, lm, t)
	a = m.M
	ln = yu
	goto dP
dQ:
	lp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lp {
		goto aG
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lq
	if lq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	bj = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	yw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
	yx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	yy = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	Z = Fn4126(m, bj+678624, yv, 0, yw, yx, yy)
	a = m.M
	if Z == 0 {
		lr = 0
		d = lr
		e = 127
		f = lr
		g = i
		goto a
	}
	yz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yB = m.G9
	yC = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[84])))
	if yA != yB {
		goto dR
	}
	yD = m.Env.PyDict_SetItem(m, h, ls, Z)
	a = m.M
	lt = yD
dS:
	lu = 0
	if lu <= lt {
		goto dT
	}
	d = lu
	e = 127
	f = Z
	g = i
	goto a
dR:
	yE = m.Env.PyObject_SetItem(m, h, ls, Z)
	a = m.M
	lt = yE
	goto dS
dT:
	lv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lv {
		goto aH
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lw
	if lw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	bk = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	yG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	yH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	yI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[86])))
	aa = Fn4126(m, bk+678640, yF, 0, yG, yH, yI)
	a = m.M
	if aa == 0 {
		lx = 0
		d = lx
		e = 130
		f = lx
		g = i
		goto a
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	yK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yL = m.G9
	yM = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[87])))
	if yK != yL {
		goto dU
	}
	yN = m.Env.PyDict_SetItem(m, h, ly, aa)
	a = m.M
	lz = yN
dV:
	lA = 0
	if lA <= lz {
		goto dW
	}
	d = lA
	e = 130
	f = aa
	g = i
	goto a
dU:
	yO = m.Env.PyObject_SetItem(m, h, ly, aa)
	a = m.M
	lz = yO
	goto dV
dW:
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		goto aI
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	bl = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	yQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	yR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	yS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89])))
	ab = Fn4126(m, bl+678656, yP, 0, yQ, yR, yS)
	a = m.M
	if ab == 0 {
		lD = 0
		d = lD
		e = 138
		f = lD
		g = i
		goto a
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yV = m.G9
	yW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[90])))
	if yU != yV {
		goto dX
	}
	yX = m.Env.PyDict_SetItem(m, h, lE, ab)
	a = m.M
	lF = yX
dY:
	lG = 0
	if lG <= lF {
		goto dZ
	}
	d = lG
	e = 138
	f = ab
	g = i
	goto a
dX:
	yY = m.Env.PyObject_SetItem(m, h, lE, ab)
	a = m.M
	lF = yY
	goto dY
dZ:
	lH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lH {
		goto aJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lI
	if lI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	bm = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	y0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	y1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	y2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[92])))
	C = Fn4126(m, bm+678672, yZ, 0, y0, y1, y2)
	a = m.M
	if C == 0 {
		lJ = 0
		d = lJ
		e = 146
		f = lJ
		g = i
		goto a
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	y4 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = ed
	lK = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lK {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = lK + 1
d0:
	y5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y6 = m.G9
	y7 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[94])))
	if y5 != y6 {
		goto d1
	}
	y8 = m.Env.PyDict_SetItem(m, h, lL, C)
	a = m.M
	lM = y8
d2:
	lN = 0
	if lN <= lM {
		goto d3
	}
	d = lN
	e = 146
	f = C
	g = i
	goto a
d1:
	y9 = m.Env.PyObject_SetItem(m, h, lL, C)
	a = m.M
	lM = y9
	goto d2
d3:
	lO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lO {
		goto aK
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lP
	if lP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	bn = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	zb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	zc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	zd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	ac = Fn4126(m, bn+678688, za, 0, zb, zc, zd)
	a = m.M
	if ac == 0 {
		lQ = 0
		d = lQ
		e = 168
		f = lQ
		g = i
		goto a
	}
	ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zg = m.G9
	zh = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[97])))
	if zf != zg {
		goto d4
	}
	zi = m.Env.PyDict_SetItem(m, h, lR, ac)
	a = m.M
	lS = zi
d5:
	lT = 0
	if lT <= lS {
		goto d6
	}
	d = lT
	e = 168
	f = ac
	g = i
	goto a
d4:
	zj = m.Env.PyObject_SetItem(m, h, lR, ac)
	a = m.M
	lS = zj
	goto d5
d6:
	lU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lU {
		goto aL
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lV
	if lV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	bo = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98])))
	zl = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	zm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	zn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	ad = Fn4126(m, bo+678704, zk, 0, zl, zm, zn)
	a = m.M
	if ad == 0 {
		lW = 0
		d = lW
		e = 172
		f = lW
		g = i
		goto a
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zq = m.G9
	zr = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[100])))
	if zp != zq {
		goto d7
	}
	zs = m.Env.PyDict_SetItem(m, h, lX, ad)
	a = m.M
	lY = zs
d8:
	lZ = 0
	if lZ <= lY {
		goto d9
	}
	d = lZ
	e = 172
	f = ad
	g = i
	goto a
d7:
	zt = m.Env.PyObject_SetItem(m, h, lX, ad)
	a = m.M
	lY = zt
	goto d8
d9:
	l1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l1 {
		goto aM
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l2
	if l2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	bp = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
	zv = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	zw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	zx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[102])))
	D = Fn4126(m, bp+678720, zu, 0, zv, zw, zx)
	a = m.M
	if D == 0 {
		l3 = 0
		d = l3
		e = 176
		f = l3
		g = i
		goto a
	}
	zy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	zz = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = ee
	l4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < l4 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = l4 + 1
ea:
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G9
	zC = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[103])))
	if zA != zB {
		goto eb
	}
	zD = m.Env.PyDict_SetItem(m, h, l5, D)
	a = m.M
	l6 = zD
ec:
	l7 = 0
	if l7 <= l6 {
		goto ed
	}
	d = l7
	e = 176
	f = D
	g = i
	goto a
eb:
	zE = m.Env.PyObject_SetItem(m, h, l5, D)
	a = m.M
	l6 = zE
	goto ec
ed:
	l8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l8 {
		goto aN
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l9
	if l9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	bq = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	zG = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	zH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	zI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	ae = Fn4126(m, bq+678736, zF, 0, zG, zH, zI)
	a = m.M
	if ae == 0 {
		ma = 0
		d = ma
		e = 198
		f = ma
		g = i
		goto a
	}
	zJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zL = m.G9
	zM = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[106])))
	if zK != zL {
		goto ee
	}
	zN = m.Env.PyDict_SetItem(m, h, mb, ae)
	a = m.M
	mc = zN
ef:
	md = 0
	if md <= mc {
		goto eg
	}
	d = md
	e = 198
	f = ae
	g = i
	goto a
ee:
	zO = m.Env.PyObject_SetItem(m, h, mb, ae)
	a = m.M
	mc = zO
	goto ef
eg:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < me {
		goto aO
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mf
	if mf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	br = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	zQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[37])))
	zR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	zS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	af = Fn4126(m, br+678752, zP, 0, zQ, zR, zS)
	a = m.M
	if af == 0 {
		mg = 0
		d = mg
		e = 202
		f = mg
		g = i
		goto a
	}
	zT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	zU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zV = m.G9
	zW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[109])))
	if zU != zV {
		goto eh
	}
	zX = m.Env.PyDict_SetItem(m, h, mh, af)
	a = m.M
	mi = zX
ei:
	mj = 0
	if mj <= mi {
		goto ej
	}
	d = mj
	e = 202
	f = af
	g = i
	goto a
eh:
	zY = m.Env.PyObject_SetItem(m, h, mh, af)
	a = m.M
	mi = zY
	goto ei
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mk {
		goto aP
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ml
	if ml != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	mm = 0
	bs = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
	z1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	aS = Fn4126(m, bs+678768, zZ, mm, z0, z1, z2)
	a = m.M
	if aS == 0 {
		d = 0
		e = 206
		f = mm
		g = i
		goto a
	}
	z3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[112])))
	aB = Fn4128(m, z5, b+68, -2147483647)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mn {
		goto aQ
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mo
	if mo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	if aB == 0 {
		mp = 0
		d = mp
		e = 206
		f = mp
		g = i
		goto a
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z7 = m.G9
	z8 = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[113])))
	if z6 != z7 {
		goto ek
	}
	z9 = m.Env.PyDict_SetItem(m, h, mq, aB)
	a = m.M
	mr = z9
el:
	ms = 0
	if ms <= mr {
		goto em
	}
	d = ms
	e = 206
	f = aB
	g = i
	goto a
ek:
	Aa = m.Env.PyObject_SetItem(m, h, mq, aB)
	a = m.M
	mr = Aa
	goto el
em:
	mt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mt {
		goto aR
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mu
	if mu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	bt = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[114])))
	Ac = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	Ad = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	Ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	ag = Fn4126(m, bt+678784, Ab, 0, Ac, Ad, Ae)
	a = m.M
	if ag == 0 {
		mv = 0
		d = mv
		e = 211
		f = mv
		g = i
		goto a
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ah = m.G9
	Ai = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[116])))
	if Ag != Ah {
		goto en
	}
	Aj = m.Env.PyDict_SetItem(m, h, mw, ag)
	a = m.M
	mx = Aj
eo:
	my = 0
	if my <= mx {
		goto ep
	}
	d = my
	e = 211
	f = ag
	g = i
	goto a
en:
	Ak = m.Env.PyObject_SetItem(m, h, mw, ag)
	a = m.M
	mx = Ak
	goto eo
ep:
	mz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mz {
		goto aS
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mA
	if mA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aS:
	bu = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	Am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[37])))
	An = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	ah = Fn4126(m, bu+678800, Al, 0, Am, An, Ao)
	a = m.M
	if ah == 0 {
		mB = 0
		d = mB
		e = 224
		f = mB
		g = i
		goto a
	}
	Ap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ar = m.G9
	As = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[119])))
	if Aq != Ar {
		goto eq
	}
	At = m.Env.PyDict_SetItem(m, h, mC, ah)
	a = m.M
	mD = At
er:
	mE = 0
	if mE <= mD {
		goto es
	}
	d = mE
	e = 224
	f = ah
	g = i
	goto a
eq:
	Au = m.Env.PyObject_SetItem(m, h, mC, ah)
	a = m.M
	mD = Au
	goto er
es:
	mF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mF {
		goto aT
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mG
	if mG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	bv = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	Aw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	Ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	Ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[121])))
	ai = Fn4126(m, bv+678816, Av, 0, Aw, Ax, Ay)
	a = m.M
	if ai == 0 {
		mH = 0
		d = mH
		e = 232
		f = mH
		g = i
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	AB = m.G9
	AC = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[122])))
	if AA != AB {
		goto et
	}
	AD = m.Env.PyDict_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AD
eu:
	mK = 0
	if mK <= mJ {
		goto ev
	}
	d = mK
	e = 232
	f = ai
	g = i
	goto a
et:
	AE = m.Env.PyObject_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AE
	goto eu
ev:
	mL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mL {
		goto aU
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mM
	if mM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	bw = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	AG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	AH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	AI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[124])))
	aj = Fn4126(m, bw+678832, AF, 0, AG, AH, AI)
	a = m.M
	if aj == 0 {
		mN = 0
		d = mN
		e = 239
		f = mN
		g = i
		goto a
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AL = m.G9
	AM = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[125])))
	if AK != AL {
		goto ew
	}
	AN = m.Env.PyDict_SetItem(m, q, mO, aj)
	a = m.M
	mP = AN
ex:
	mQ = 0
	if mQ <= mP {
		goto ey
	}
	d = mQ
	e = 239
	f = aj
	g = i
	goto a
ew:
	AO = m.Env.PyObject_SetItem(m, q, mO, aj)
	a = m.M
	mP = AO
	goto ex
ey:
	mR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mR {
		goto aV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mS
	if mS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	bx = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	AQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[37])))
	AR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	AS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	ak = Fn4126(m, bx+678848, AP, 0, AQ, AR, AS)
	a = m.M
	if ak == 0 {
		mT = 0
		d = mT
		e = 243
		f = mT
		g = i
		goto a
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AV = m.G9
	AW = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[128])))
	if AU != AV {
		goto ez
	}
	AX = m.Env.PyDict_SetItem(m, q, mU, ak)
	a = m.M
	mV = AX
eA:
	mW = 0
	if mW <= mV {
		goto eB
	}
	d = mW
	e = 243
	f = ak
	g = i
	goto a
ez:
	AY = m.Env.PyObject_SetItem(m, q, mU, ak)
	a = m.M
	mV = AY
	goto eA
eB:
	mX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mX {
		goto aW
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mY
	if mY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	by = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	A0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	A1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	A2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	al = Fn4126(m, by+678864, AZ, 0, A0, A1, A2)
	a = m.M
	if al == 0 {
		mZ = 0
		d = mZ
		e = 252
		f = mZ
		g = i
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	A5 = m.G9
	A6 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[131])))
	if A4 != A5 {
		goto eC
	}
	A7 = m.Env.PyDict_SetItem(m, q, m0, al)
	a = m.M
	m1 = A7
eD:
	m2 = 0
	if m2 <= m1 {
		goto eE
	}
	d = m2
	e = 252
	f = al
	g = i
	goto a
eC:
	A8 = m.Env.PyObject_SetItem(m, q, m0, al)
	a = m.M
	m1 = A8
	goto eD
eE:
	m3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m3 {
		goto aX
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = m4
	if m4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	bz = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[132])))
	Ba = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[37])))
	Bb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	Bc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[133])))
	am = Fn4126(m, bz+678880, A9, 0, Ba, Bb, Bc)
	a = m.M
	if am == 0 {
		m5 = 0
		d = m5
		e = 257
		f = m5
		g = i
		goto a
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Bf = m.G9
	Bg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[134])))
	if Be != Bf {
		goto eF
	}
	Bh = m.Env.PyDict_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bh
eG:
	m8 = 0
	if m8 <= m7 {
		goto eH
	}
	d = m8
	e = 257
	f = am
	g = i
	goto a
eF:
	Bi = m.Env.PyObject_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bi
	goto eG
eH:
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto aY
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	Bj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[54])))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = Fn4125(m, cN, Bk, Bl, q)
	a = m.M
	if aC == 0 {
		aU = bb
		aV = i
		goto g
	}
	Bm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	nb = 0
	nc = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	Bo = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[54])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, aC)
	a = m.M
	if Bp < nb {
		d = nb
		e = bb
		f = aC
		g = i
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nd {
		goto aZ
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ne
	if ne != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	nf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nf {
		goto a0
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ng
	if ng != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nh {
		goto a1
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ni
	if ni != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nj {
		goto a2
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nk
	if nk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
a2:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[26])))
	bA = Fn4121(m, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	if bA != 0 {
		goto cp
	}
	cO = 263
	cP = nl
	goto l
cq:
	Bv = m.Env.PyObject_GetAttr(m, bA, nm)
	a = m.M
	aD = Bv
	goto cr
cs:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	no = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < no {
		goto a3
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = np
	if np != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
a3:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	nr = 1
	ns = m.Env.PyTuple_FromArray(m, b+64, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	if ns == 0 {
		cj = 0
		ck = 263
		cl = nr
		cm = nq
		goto i
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nt {
		goto a4
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nu
	if nu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	nv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nv {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = nv + 1
eI:
	bB = Fn4122(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bB
	an = 1
	cQ = 263
	eh = 0
	if bB == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nw {
		goto a5
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nx
	if nx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	ei = Fn4123(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ei
	if ei == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[135])))
	Bw = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[37])))
	c = Fn4124(m, ei, bB, nz, nz, Bw)
	a = m.M
	if c == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB == ej {
		cR = ej
		goto eJ
	}
	nA = 0
	Bx = m.G1
	By = m.Env.PyDict_SetItemString(m, c, Bx+83216, ej)
	a = m.M
	if By < nA {
		d = nA
		e = cQ
		f = c
		g = an
		goto a
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cR = Bz
eJ:
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto a6
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	BA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BB = m.G9
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[12])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[136])))
	if BA != BB {
		goto eK
	}
	BC = m.Env.PyDict_SetItem(m, c, nF, nE)
	a = m.M
	nG = BC
eL:
	nH = 0
	if nH <= nG {
		goto eM
	}
	d = nH
	e = 264
	f = c
	g = an
	goto a
eK:
	BD = m.Env.PyObject_SetItem(m, c, nF, nE)
	a = m.M
	nG = BD
	goto eL
eM:
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G9
	BG = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[137])))
	if BE != BF {
		goto eN
	}
	BH = m.G5
	BI = m.Env.PyDict_SetItem(m, c, nI, BH)
	a = m.M
	nJ = BI
eO:
	nK = 0
	if nK <= nJ {
		goto eP
	}
	d = nK
	e = 266
	f = c
	g = an
	goto a
eN:
	BJ = m.G5
	BK = m.Env.PyObject_SetItem(m, c, nI, BJ)
	a = m.M
	nJ = BK
	goto eO
eP:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = m.G9
	BN = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[138])))
	if BL != BM {
		goto eQ
	}
	BO = m.G5
	BP = m.Env.PyDict_SetItem(m, c, nL, BO)
	a = m.M
	nM = BP
eR:
	nN = 0
	if nN <= nM {
		goto eS
	}
	d = nN
	e = 267
	f = c
	g = an
	goto a
eQ:
	BQ = m.G5
	BR = m.Env.PyObject_SetItem(m, c, nL, BQ)
	a = m.M
	nM = BR
	goto eR
eS:
	BS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BT = m.G9
	BU = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[139])))
	if BS != BT {
		goto eT
	}
	BV = m.G5
	BW = m.Env.PyDict_SetItem(m, c, nO, BV)
	a = m.M
	nP = BW
eU:
	nQ = 0
	if nQ <= nP {
		goto eV
	}
	d = nQ
	e = 268
	f = c
	g = an
	goto a
eT:
	BX = m.G5
	BY = m.Env.PyObject_SetItem(m, c, nO, BX)
	a = m.M
	nP = BY
	goto eU
eV:
	nR = 0
	bC = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[140])))
	B0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[37])))
	B1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	B2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[141])))
	ek = Fn4126(m, bC+678896, BZ, nR, B0, B1, B2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek != 0 {
		goto eW
	}
	j = nR
	k = 270
b:
	cj = j
	ck = k
	cl = 1
	cm = c
	goto i
eW:
	B3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	el = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(B5)+64)) = el
	nS = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nS {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = nS + 1
eX:
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B7 = m.G9
	B8 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[61])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B6 != B7 {
		goto eY
	}
	B9 = m.Env.PyDict_SetItem(m, c, nT, nU)
	a = m.M
	nV = B9
eZ:
	nW = 0
	if nW <= nV {
		goto e0
	}
	d = nW
	e = 270
	f = c
	g = 1
	goto a
eY:
	Ca = m.Env.PyObject_SetItem(m, c, nT, nU)
	a = m.M
	nV = Ca
	goto eZ
e0:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nX {
		goto a7
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nY
	if nY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
a7:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = en
	bD = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[143])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	Cd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	Ce = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	eo = Fn4126(m, bD+678912, Cb, en, Cc, Cd, Ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	if eo == 0 {
		j = en
		k = 353
		goto b
	}
	Cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	Cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ch = m.G9
	Ci = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[145])))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cg != Ch {
		goto e1
	}
	Cj = m.Env.PyDict_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Cj
e2:
	n2 = 0
	if n2 <= n1 {
		goto e3
	}
	d = n2
	e = 353
	f = c
	g = 1
	goto a
e1:
	Ck = m.Env.PyObject_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Ck
	goto e2
e3:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < n3 {
		goto a8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n4
	if n4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
a8:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	bE = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	Cm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	Cn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Co = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[147])))
	er = Fn4126(m, bE+678928, Cl, eq, Cm, Cn, Co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		j = eq
		k = 364
		goto b
	}
	Cp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	es = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(Cr)+64)) = es
	n5 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n5 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = n5 + 1
e4:
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[148])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cs != Ct {
		goto e5
	}
	Cv = m.Env.PyDict_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cv
e6:
	n9 = 0
	if n9 <= n8 {
		goto e7
	}
	d = n9
	e = 364
	f = c
	g = 1
	goto a
e5:
	Cw = m.Env.PyObject_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cw
	goto e6
e7:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oa = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oa {
		goto a9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ob
	if ob != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a9:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	bF = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[149])))
	Cy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[37])))
	Cz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	CA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[150])))
	ev = Fn4126(m, bF+678944, Cx, eu, Cy, Cz, CA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ev
	if ev == 0 {
		j = eu
		k = 374
		goto b
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[151])))
	od = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CC != CD {
		goto e8
	}
	CF = m.Env.PyDict_SetItem(m, c, oc, od)
	a = m.M
	oe = CF
e9:
	of = 0
	if of <= oe {
		goto fa
	}
	d = of
	e = 374
	f = c
	g = 1
	goto a
e8:
	CG = m.Env.PyObject_SetItem(m, c, oc, od)
	a = m.M
	oe = CG
	goto e9
fa:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	og = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < og {
		goto ba
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oh
	if oh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ba:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[152])))
	CI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[37])))
	CJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	CK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[153])))
	ey = Fn4126(m, bG+678960, CH, ex, CI, CJ, CK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ey
	if ey == 0 {
		j = ex
		k = 382
		goto b
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CN = m.G9
	CO = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[154])))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CM != CN {
		goto fb
	}
	CP = m.Env.PyDict_SetItem(m, c, oi, oj)
	a = m.M
	ok = CP
fc:
	ol = 0
	if ol <= ok {
		goto fd
	}
	d = ol
	e = 382
	f = c
	g = 1
	goto a
fb:
	CQ = m.Env.PyObject_SetItem(m, c, oi, oj)
	a = m.M
	ok = CQ
	goto fc
fd:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	om = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < om {
		goto bb
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = on
	if on != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bb:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	bH = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[155])))
	CS = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	CT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	CU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[156])))
	eB = Fn4126(m, bH+678976, CR, eA, CS, CT, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	if eB == 0 {
		j = eA
		k = 385
		goto b
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CX = m.G9
	CY = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[157])))
	op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CW != CX {
		goto fe
	}
	CZ = m.Env.PyDict_SetItem(m, c, oo, op)
	a = m.M
	oq = CZ
ff:
	or = 0
	if or <= oq {
		goto fg
	}
	d = or
	e = 385
	f = c
	g = 1
	goto a
fe:
	C0 = m.Env.PyObject_SetItem(m, c, oo, op)
	a = m.M
	oq = C0
	goto ff
fg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	os = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < os {
		goto bc
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ot
	if ot != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bc:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	bI = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[158])))
	C2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
	C3 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	C4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[159])))
	eE = Fn4126(m, bI+678992, C1, eD, C2, C3, C4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	if eE == 0 {
		j = eD
		k = 393
		goto b
	}
	C5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C7 = m.G9
	C8 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[160])))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C6 != C7 {
		goto fh
	}
	C9 = m.Env.PyDict_SetItem(m, c, ou, ov)
	a = m.M
	ow = C9
fi:
	ox = 0
	if ox <= ow {
		goto fj
	}
	d = ox
	e = 393
	f = c
	g = 1
	goto a
fh:
	Da = m.Env.PyObject_SetItem(m, c, ou, ov)
	a = m.M
	ow = Da
	goto fi
fj:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oy = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oy {
		goto bd
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = oz
	if oz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bd:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	bJ = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[161])))
	Dc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	Dd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	De = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
	eH = Fn4126(m, bJ+679008, Db, eG, Dc, Dd, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH == 0 {
		j = eG
		k = 429
		goto b
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	Dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dh = m.G9
	Di = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[163])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dg != Dh {
		goto fk
	}
	Dj = m.Env.PyDict_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dj
fl:
	oD = 0
	if oD <= oC {
		goto fm
	}
	d = oD
	e = 429
	f = c
	g = 1
	goto a
fk:
	Dk = m.Env.PyObject_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dk
	goto fl
fm:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oE = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < oE {
		goto be
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = oF
	if oF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
be:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	bK = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[164])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	Dn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	Do = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[165])))
	eK = Fn4126(m, bK+679024, Dl, eJ, Dm, Dn, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	if eK == 0 {
		j = eJ
		k = 438
		goto b
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dr = m.G9
	Ds = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[166])))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dq != Dr {
		goto fn
	}
	Dt = m.Env.PyDict_SetItem(m, c, oG, oH)
	a = m.M
	oI = Dt
fo:
	oJ = 0
	if oJ <= oI {
		goto fp
	}
	d = oJ
	e = 438
	f = c
	g = 1
	goto a
fn:
	Du = m.Env.PyObject_SetItem(m, c, oG, oH)
	a = m.M
	oI = Du
	goto fo
fp:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < oK {
		goto bf
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = oL
	if oL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bf:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	bL = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	Dw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
	Dx = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[168])))
	eN = Fn4126(m, bL+679040, Dv, eM, Dw, Dx, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	if eN == 0 {
		j = eM
		k = 453
		goto b
	}
	Dz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[169])))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DA != DB {
		goto fq
	}
	DD = m.Env.PyDict_SetItem(m, c, oM, oN)
	a = m.M
	oO = DD
fr:
	oP = 0
	if oP <= oO {
		goto fs
	}
	d = oP
	e = 453
	f = c
	g = 1
	goto a
fq:
	DE = m.Env.PyObject_SetItem(m, c, oM, oN)
	a = m.M
	oO = DE
	goto fr
fs:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < oQ {
		goto bg
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = oR
	if oR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bg:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	bM = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[170])))
	DG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	DH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	DI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[171])))
	eQ = Fn4126(m, bM+679056, DF, eP, DG, DH, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	if eQ == 0 {
		j = eP
		k = 488
		goto b
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eR = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(DL)+64)) = eR
	oS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = oS + 1
ft:
	DM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DN = m.G9
	DO = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[172])))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DM != DN {
		goto fu
	}
	DP = m.Env.PyDict_SetItem(m, c, oT, oU)
	a = m.M
	oV = DP
fv:
	oW = 0
	if oW <= oV {
		goto fw
	}
	d = oW
	e = 488
	f = c
	g = 1
	goto a
fu:
	DQ = m.Env.PyObject_SetItem(m, c, oT, oU)
	a = m.M
	oV = DQ
	goto fv
fw:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oX {
		goto bh
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oY
	if oY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bh:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	bN = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[173])))
	DS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
	DT = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[174])))
	eU = Fn4126(m, bN+679072, DR, eT, DS, DT, DU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eU
	if eU == 0 {
		j = eT
		k = 496
		goto b
	}
	DV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DX = m.G9
	DY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[175])))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DW != DX {
		goto fx
	}
	DZ = m.Env.PyDict_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = DZ
fy:
	o2 = 0
	if o2 <= o1 {
		goto fz
	}
	d = o2
	e = 496
	f = c
	g = 1
	goto a
fx:
	D0 = m.Env.PyObject_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = D0
	goto fy
fz:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < o3 {
		goto bi
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = o4
	if o4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bi:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	bO = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[176])))
	D2 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[37])))
	D3 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	D4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[177])))
	eX = Fn4126(m, bO+679088, D1, eW, D2, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	if eX == 0 {
		j = eW
		k = 536
		goto b
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D7 = m.G9
	D8 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[178])))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D6 != D7 {
		goto fA
	}
	D9 = m.Env.PyDict_SetItem(m, c, o5, o6)
	a = m.M
	o7 = D9
fB:
	o8 = 0
	if o8 <= o7 {
		goto fC
	}
	d = o8
	e = 536
	f = c
	g = 1
	goto a
fA:
	Ea = m.Env.PyObject_SetItem(m, c, o5, o6)
	a = m.M
	o7 = Ea
	goto fB
fC:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < o9 {
		goto bj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pa
	if pa != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bj:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eZ
	bP = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[179])))
	Ec = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	Ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	Ee = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[180])))
	e0 = Fn4126(m, bP+679104, Eb, eZ, Ec, Ed, Ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e0
	if e0 == 0 {
		j = eZ
		k = 552
		goto b
	}
	Ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	Eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eh = m.G9
	Ei = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[181])))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eg != Eh {
		goto fD
	}
	Ej = m.Env.PyDict_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ej
fE:
	pe = 0
	if pe <= pd {
		goto fF
	}
	d = pe
	e = 552
	f = c
	g = 1
	goto a
fD:
	Ek = m.Env.PyObject_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ek
	goto fE
fF:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pf = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < pf {
		goto bk
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = pg
	if pg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bk:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	bQ = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
	Em = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37])))
	En = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	Eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[183])))
	e3 = Fn4126(m, bQ+679120, El, e2, Em, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if e3 == 0 {
		j = e2
		k = 561
		goto b
	}
	Ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	Eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Er = m.G9
	Es = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[184])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eq != Er {
		goto fG
	}
	Et = m.Env.PyDict_SetItem(m, c, ph, pi)
	a = m.M
	pj = Et
fH:
	pk = 0
	if pk <= pj {
		goto fI
	}
	d = pk
	e = 561
	f = c
	g = 1
	goto a
fG:
	Eu = m.Env.PyObject_SetItem(m, c, ph, pi)
	a = m.M
	pj = Eu
	goto fH
fI:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < pl {
		goto bl
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = pm
	if pm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bl:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	bR = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[185])))
	Ew = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[186])))
	e6 = Fn4126(m, bR+679136, Ev, e5, Ew, Ex, Ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	if e6 == 0 {
		j = e5
		k = 571
		goto b
	}
	Ez = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EB = m.G9
	EC = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[187])))
	po = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EA != EB {
		goto fJ
	}
	ED = m.Env.PyDict_SetItem(m, c, pn, po)
	a = m.M
	pp = ED
fK:
	pq = 0
	if pq <= pp {
		goto fL
	}
	d = pq
	e = 571
	f = c
	g = 1
	goto a
fJ:
	EE = m.Env.PyObject_SetItem(m, c, pn, po)
	a = m.M
	pp = EE
	goto fK
fL:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pr = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < pr {
		goto bm
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ps
	if ps != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bm:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	bS = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[188])))
	EG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[37])))
	EH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	EI = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[189])))
	e9 = Fn4126(m, bS+679152, EF, e8, EG, EH, EI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	if e9 == 0 {
		j = e8
		k = 612
		goto b
	}
	EJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EL = m.G9
	EM = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[190])))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EK != EL {
		goto fM
	}
	EN = m.Env.PyDict_SetItem(m, c, pt, pu)
	a = m.M
	pv = EN
fN:
	pw = 0
	if pw <= pv {
		goto fO
	}
	d = pw
	e = 612
	f = c
	g = 1
	goto a
fM:
	EO = m.Env.PyObject_SetItem(m, c, pt, pu)
	a = m.M
	pv = EO
	goto fN
fO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	px = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < px {
		goto bn
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = py
	if py != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bn:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	bT = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	EQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	ER = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	ES = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[192])))
	fc = Fn4126(m, bT+679168, EP, fb, EQ, ER, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if fc == 0 {
		j = fb
		k = 633
		goto b
	}
	ET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EV = m.G9
	EW = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[193])))
	pA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EU != EV {
		goto fP
	}
	EX = m.Env.PyDict_SetItem(m, c, pz, pA)
	a = m.M
	pB = EX
fQ:
	pC = 0
	if pC <= pB {
		goto fR
	}
	d = pC
	e = 633
	f = c
	g = 1
	goto a
fP:
	EY = m.Env.PyObject_SetItem(m, c, pz, pA)
	a = m.M
	pB = EY
	goto fQ
fR:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pD = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < pD {
		goto bo
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = pE
	if pE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bo:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	bU = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[194])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	E1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	E2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[195])))
	ff = Fn4126(m, bU+679184, EZ, fe, E0, E1, E2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ff
	if ff == 0 {
		j = fe
		k = 643
		goto b
	}
	E3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	E4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E5 = m.G9
	E6 = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[196])))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E4 != E5 {
		goto fS
	}
	E7 = m.Env.PyDict_SetItem(m, c, pF, pG)
	a = m.M
	pH = E7
fT:
	pI = 0
	if pI <= pH {
		goto fU
	}
	d = pI
	e = 643
	f = c
	g = 1
	goto a
fS:
	E8 = m.Env.PyObject_SetItem(m, c, pF, pG)
	a = m.M
	pH = E8
	goto fT
fU:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pJ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < pJ {
		goto bp
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = pK
	if pK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bp:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	bV = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[197])))
	Fa = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[198])))
	fi = Fn4126(m, bV+679200, E9, fh, Fa, Fb, Fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	if fi == 0 {
		j = fh
		k = 648
		goto b
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ff = m.G9
	Fg = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[199])))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fe != Ff {
		goto fV
	}
	Fh = m.Env.PyDict_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fh
fW:
	pO = 0
	if pO <= pN {
		goto fX
	}
	d = pO
	e = 648
	f = c
	g = 1
	goto a
fV:
	Fi = m.Env.PyObject_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fi
	goto fW
fX:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pP = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < pP {
		goto bq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pQ
	if pQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bq:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	bW = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200])))
	Fk = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37])))
	Fl = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[201])))
	fl = Fn4126(m, bW+679216, Fj, fk, Fk, Fl, Fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fl
	if fl == 0 {
		j = fk
		k = 661
		goto b
	}
	Fn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	Fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fp = m.G9
	Fq = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[202])))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fo != Fp {
		goto fY
	}
	Fr = m.Env.PyDict_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fr
fZ:
	pU = 0
	if pU <= pT {
		goto f0
	}
	d = pU
	e = 661
	f = c
	g = 1
	goto a
fY:
	Fs = m.Env.PyObject_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fs
	goto fZ
f0:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pV {
		goto br
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pW
	if pW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
br:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	bX = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[203])))
	Fu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	Fv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[204])))
	fo = Fn4126(m, bX+679232, Ft, fn, Fu, Fv, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fo
	if fo == 0 {
		j = fn
		k = 679
		goto b
	}
	Fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fz = m.G9
	FA = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[205])))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fy != Fz {
		goto f1
	}
	FB = m.Env.PyDict_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FB
f2:
	p0 = 0
	if p0 <= pZ {
		goto f3
	}
	d = p0
	e = 679
	f = c
	g = 1
	goto a
f1:
	FC = m.Env.PyObject_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FC
	goto f2
f3:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < p1 {
		goto bs
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = p2
	if p2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bs:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	bY = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[206])))
	FE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[37])))
	FF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	FG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[207])))
	fr = Fn4126(m, bY+679248, FD, fq, FE, FF, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	if fr == 0 {
		j = fq
		k = 686
		goto b
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FJ = m.G9
	FK = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[208])))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FI != FJ {
		goto f4
	}
	FL = m.Env.PyDict_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FL
f5:
	p6 = 0
	if p6 <= p5 {
		goto f6
	}
	d = p6
	e = 686
	f = c
	g = 1
	goto a
f4:
	FM = m.Env.PyObject_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FM
	goto f5
f6:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < p7 {
		goto bt
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = p8
	if p8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bt:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	bZ = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[209])))
	FO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	FP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	FQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[210])))
	fu = Fn4126(m, bZ+679264, FN, ft, FO, FP, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fu
	if fu == 0 {
		j = ft
		k = 710
		goto b
	}
	FR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FT = m.G9
	FU = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[211])))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FS != FT {
		goto f7
	}
	FV = m.Env.PyDict_SetItem(m, c, p9, qa)
	a = m.M
	qb = FV
f8:
	qc = 0
	if qc <= qb {
		goto f9
	}
	d = qc
	e = 710
	f = c
	g = 1
	goto a
f7:
	FW = m.Env.PyObject_SetItem(m, c, p9, qa)
	a = m.M
	qb = FW
	goto f8
f9:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < qd {
		goto bu
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = qe
	if qe != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bu:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fw
	b0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[212])))
	FY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[37])))
	FZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	F0 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[213])))
	fx = Fn4126(m, b0+679280, FX, fw, FY, FZ, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fx
	if fx == 0 {
		j = fw
		k = 726
		goto b
	}
	F1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F3 = m.G9
	F4 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[214])))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F2 != F3 {
		goto ga
	}
	F5 = m.Env.PyDict_SetItem(m, c, qf, qg)
	a = m.M
	qh = F5
gb:
	qi = 0
	if qi <= qh {
		goto gc
	}
	d = qi
	e = 726
	f = c
	g = 1
	goto a
ga:
	F6 = m.Env.PyObject_SetItem(m, c, qf, qg)
	a = m.M
	qh = F6
	goto gb
gc:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qj = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < qj {
		goto bv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = qk
	if qk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bv:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fz
	b1 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[215])))
	F8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	F9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[216])))
	fA = Fn4126(m, b1+679296, F7, fz, F8, F9, Ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	if fA == 0 {
		j = fz
		k = 735
		goto b
	}
	Gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gd = m.G9
	Ge = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[217])))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gc != Gd {
		goto gd
	}
	Gf = m.Env.PyDict_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gf
ge:
	qo = 0
	if qo <= qn {
		goto gf
	}
	d = qo
	e = 735
	f = c
	g = 1
	goto a
gd:
	Gg = m.Env.PyObject_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gg
	goto ge
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < qp {
		goto bw
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = qq
	if qq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bw:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fC
	b2 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[218])))
	Gi = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[37])))
	Gj = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[219])))
	fD = Fn4126(m, b2+679312, Gh, fC, Gi, Gj, Gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	if fD == 0 {
		j = fC
		k = 757
		goto b
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gn = m.G9
	Go = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[220])))
	qs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gm != Gn {
		goto gg
	}
	Gp = m.Env.PyDict_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gp
gh:
	qu = 0
	if qu <= qt {
		goto gi
	}
	d = qu
	e = 757
	f = c
	g = 1
	goto a
gg:
	Gq = m.Env.PyObject_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gq
	goto gh
gi:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qv = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qv {
		goto bx
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = qw
	if qw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bx:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fF
	b3 = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[221])))
	Gs = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	Gt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	Gu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222])))
	fG = Fn4126(m, b3+679328, Gr, fF, Gs, Gt, Gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fG
	if fG == 0 {
		j = fF
		k = 786
		goto b
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gx = m.G9
	Gy = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[223])))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gw != Gx {
		goto gj
	}
	Gz = m.Env.PyDict_SetItem(m, c, qx, qy)
	a = m.M
	qz = Gz
gk:
	qA = 0
	if qA <= qz {
		goto gl
	}
	d = qA
	e = 786
	f = c
	g = 1
	goto a
gj:
	GA = m.Env.PyObject_SetItem(m, c, qx, qy)
	a = m.M
	qz = GA
	goto gk
gl:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qB {
		goto by
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = qC
	if qC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
by:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	b4 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[224])))
	GC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	GD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	GE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[225])))
	fJ = Fn4126(m, b4+679344, GB, fI, GC, GD, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if fJ == 0 {
		j = fI
		k = 816
		goto b
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GH = m.G9
	GI = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[226])))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GG != GH {
		goto gm
	}
	GJ = m.Env.PyDict_SetItem(m, c, qD, qE)
	a = m.M
	qF = GJ
gn:
	qG = 0
	if qG <= qF {
		goto gp
	}
	d = qG
	e = 816
	f = c
	g = 1
	goto a
gm:
	GK = m.Env.PyObject_SetItem(m, c, qD, qE)
	a = m.M
	qF = GK
	goto gn
gp:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < qH {
		goto bz
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = qI
	if qI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bz:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fL
	b5 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[227])))
	GM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	GN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[228])))
	fM = Fn4126(m, b5+679360, GL, fL, GM, GN, GO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fM
	if fM == 0 {
		j = fL
		k = 831
		goto b
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GR = m.G9
	GS = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[229])))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GQ != GR {
		goto gq
	}
	GT = m.Env.PyDict_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GT
gr:
	qM = 0
	if qM <= qL {
		goto gs
	}
	d = qM
	e = 831
	f = c
	g = 1
	goto a
gq:
	GU = m.Env.PyObject_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GU
	goto gr
gs:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qN {
		goto bA
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = qO
	if qO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bA:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fO
	b6 = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[230])))
	GW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[37])))
	GX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	GY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[231])))
	fP = Fn4126(m, b6+679376, GV, fO, GW, GX, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	if fP == 0 {
		j = fO
		k = 860
		goto b
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ha = m.G9
	Hb = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[232])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G4 != Ha {
		goto gt
	}
	Hc = m.Env.PyDict_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hc
gu:
	qS = 0
	if qS <= qR {
		goto gv
	}
	d = qS
	e = 860
	f = c
	g = 1
	goto a
gt:
	Hd = m.Env.PyObject_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hd
	goto gu
gv:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qT {
		goto bB
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qU
	if qU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bB:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	b7 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[233])))
	Hf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[37])))
	Hg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[234])))
	fS = Fn4126(m, b7+679392, He, fR, Hf, Hg, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fS
	if fS == 0 {
		j = fR
		k = 863
		goto b
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(Hk)+64)) = fT
	qV = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qV {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qV + 1
gw:
	Hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hm = m.G9
	Hn = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[235])))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hl != Hm {
		goto gx
	}
	Ho = m.Env.PyDict_SetItem(m, c, qW, qX)
	a = m.M
	qY = Ho
gy:
	qZ = 0
	if qZ <= qY {
		goto gz
	}
	d = qZ
	e = 863
	f = c
	g = 1
	goto a
gx:
	Hp = m.Env.PyObject_SetItem(m, c, qW, qX)
	a = m.M
	qY = Hp
	goto gy
gz:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < q0 {
		goto bC
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = q1
	if q1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bC:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	b8 = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37])))
	Hs = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	Ht = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[237])))
	fW = Fn4126(m, b8+679408, Hq, fV, Hr, Hs, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW
	if fW == 0 {
		j = fV
		k = 871
		goto b
	}
	Hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hw = m.G9
	Hx = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[238])))
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hv != Hw {
		goto gA
	}
	Hy = m.Env.PyDict_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hy
gB:
	q5 = 0
	if q5 <= q4 {
		goto gC
	}
	d = q5
	e = 871
	f = c
	g = 1
	goto a
gA:
	Hz = m.Env.PyObject_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hz
	goto gB
gC:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < q6 {
		goto bD
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = q7
	if q7 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bD:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	b9 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[239])))
	HB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	HC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	HD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[240])))
	fZ = Fn4126(m, b9+679424, HA, fY, HB, HC, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	if fZ == 0 {
		j = fY
		k = 874
		goto b
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HG = m.G9
	HH = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[241])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HF != HG {
		goto gD
	}
	HI = m.Env.PyDict_SetItem(m, c, q8, q9)
	a = m.M
	ra = HI
gE:
	rb = 0
	if rb <= ra {
		goto gF
	}
	d = rb
	e = 874
	f = c
	g = 1
	goto a
gD:
	HJ = m.Env.PyObject_SetItem(m, c, q8, q9)
	a = m.M
	ra = HJ
	goto gE
gF:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rc {
		goto bE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = rd
	if rd != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bE:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	ca = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[242])))
	HL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	HM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	HN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[243])))
	f2 = Fn4126(m, ca+679440, HK, f1, HL, HM, HN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	if f2 == 0 {
		j = f1
		k = 889
		goto b
	}
	HO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HQ = m.G9
	HR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[244])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HP != HQ {
		goto gG
	}
	HS = m.Env.PyDict_SetItem(m, c, re, rf)
	a = m.M
	rg = HS
gH:
	rh = 0
	if rh <= rg {
		goto gI
	}
	d = rh
	e = 889
	f = c
	g = 1
	goto a
gG:
	HT = m.Env.PyObject_SetItem(m, c, re, rf)
	a = m.M
	rg = HT
	goto gH
gI:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ri = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ri {
		goto bF
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = rj
	if rj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	cb = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[245])))
	HV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[37])))
	HW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	HX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[246])))
	f5 = Fn4126(m, cb+679456, HU, f4, HV, HW, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if f5 == 0 {
		j = f4
		k = 898
		goto b
	}
	HY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f5)
	a = m.M
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f6 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(H0)+64)) = f6
	rk = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rk {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = rk + 1
gJ:
	H1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H2 = m.G9
	H3 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[247])))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H1 != H2 {
		goto gK
	}
	H4 = m.Env.PyDict_SetItem(m, c, rl, rm)
	a = m.M
	rn = H4
gL:
	ro = 0
	if ro <= rn {
		goto gM
	}
	d = ro
	e = 898
	f = c
	g = 1
	goto a
gK:
	H5 = m.Env.PyObject_SetItem(m, c, rl, rm)
	a = m.M
	rn = H5
	goto gL
gM:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rp {
		goto bG
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rq
	if rq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bG:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f8
	cc = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[248])))
	H7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[37])))
	H8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	H9 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[249])))
	f9 = Fn4126(m, cc+679472, H6, f8, H7, H8, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		j = f8
		k = 904
		goto b
	}
	Ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f9)
	a = m.M
	Ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ic = m.G9
	Id = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[250])))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ib != Ic {
		goto gN
	}
	Ie = m.Env.PyDict_SetItem(m, c, rr, rs)
	a = m.M
	rt = Ie
gO:
	ru = 0
	if ru <= rt {
		goto gP
	}
	d = ru
	e = 904
	f = c
	g = 1
	goto a
gN:
	If = m.Env.PyObject_SetItem(m, c, rr, rs)
	a = m.M
	rt = If
	goto gO
gP:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rv {
		goto bH
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rw
	if rw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bH:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	cd = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[251])))
	Ih = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	Ii = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	Ij = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[252])))
	gc = Fn4126(m, cd+679488, Ig, gb, Ih, Ii, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	if gc == 0 {
		j = gb
		k = 909
		goto b
	}
	Ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Im = m.G9
	In = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[253])))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Il != Im {
		goto gQ
	}
	Io = m.Env.PyDict_SetItem(m, c, rx, ry)
	a = m.M
	rz = Io
gR:
	rA = 0
	if rA <= rz {
		goto gS
	}
	d = rA
	e = 909
	f = c
	g = 1
	goto a
gQ:
	Ip = m.Env.PyObject_SetItem(m, c, rx, ry)
	a = m.M
	rz = Ip
	goto gR
gS:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rB {
		goto bI
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rC
	if rC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	ce = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[254])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	Is = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[255])))
	gf = Fn4126(m, ce+679504, Iq, ge, Ir, Is, It)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf == 0 {
		j = ge
		k = 916
		goto b
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Iw = m.G9
	Ix = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[256])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Iv != Iw {
		goto gT
	}
	Iy = m.Env.PyDict_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iy
gU:
	rG = 0
	if rG <= rF {
		goto gV
	}
	d = rG
	e = 916
	f = c
	g = 1
	goto a
gT:
	Iz = m.Env.PyObject_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iz
	goto gU
gV:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rH = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < rH {
		goto bJ
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = rI
	if rI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bJ:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gh
	cf = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[257])))
	IB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[37])))
	IC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	ID = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[258])))
	gi = Fn4126(m, cf+679520, IA, gh, IB, IC, ID)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gi
	if gi == 0 {
		j = gh
		k = 924
		goto b
	}
	IE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gj = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(IG)+64)) = gj
	rJ = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rJ {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = rJ + 1
gW:
	IH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	II = m.G9
	IJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[260])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if IH != II {
		goto gX
	}
	IK = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = IK
gY:
	rN = 0
	if rN <= rM {
		goto gZ
	}
	d = rN
	e = 924
	f = c
	g = 1
	goto a
gX:
	IL = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = IL
	goto gY
gZ:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rO {
		goto bK
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rP
	if rP != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bK:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rQ
	IM = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[135])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = Fn4125(m, cS, IN, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	if gl == 0 {
		gn = rQ
		gp = 263
		gq = cg
		gr = 1
		gs = c
		goto bS
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	rR = 0
	rS = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[135])))
	IR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IS = m.Env.PyDict_SetItem(m, IP, IQ, IR)
	a = m.M
	if !(rR <= IS) {
		d = rR
		e = 263
		f = c
		g = 1
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rT {
		goto bL
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rU
	if rU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rV {
		goto bM
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rW
	if rW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	rX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < rX {
		goto bN
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = rY
	if rY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bN:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r0 {
		goto bO
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r1
	if r1 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bO:
	aT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	if aT == 0 {
		w = rZ
		goto c
	}
	r2 = 0
	r3 = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	IU = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[261])))
	IV = m.Env.PyDict_SetItem(m, IT, IU, aT)
	a = m.M
	if IV < r2 {
		w = r2
		goto c
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < r4 {
		H = b
		goto f
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = r5
	if r5 != 0 {
		H = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	H = b
	goto f
bU:
	I4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if I4 != 0 {
		H = z
		goto f
	}
	I5 = m.G1
	I6 = m.G3
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	m.Env.PyErr_SetString(m, I7, I5+38318)
	a = m.M
	H = z
	goto f
bW:
	sy = 0
	goto bX
}
func Fn8326(m *base.Module, l0 int32) int32 {
	a := m.M
	var kc, LE, b, o5, o6, LF, kd, LG, fr, o7, o8, LH, LI, LJ, o9, bx int32
	var LK, LL, ke, kf, pa, pb, pc, pd, pe, fs, pf, em, pg, c, ph, pi int32
	var pj, pk, pl, kg, pm, LM, kh, LN, ft, pn, po, LO, LP, LQ, pp, by int32
	var LR, LS, ki, kj, pq, pr, ps, pt, fu, en, pu, pv, am, pw, px, py int32
	var pz, pA, pB, pC, LT, LU, pD, pE, hT, pF, LV, pG, kk, pH, pI, fv int32
	var LW, LX, LY, LZ, kl, pJ, pK, pL, L0, L2, Ma, hU, pM, km, pN, kn int32
	var pO, pP, fw, fx, pQ, pR, a4, pS, pT, Mb, ko, dz, fy, pU, Mc, Md int32
	var b5, pV, pW, pX, pY, pZ, q, r, p0, p1, Me, Mf, p2, hV, p3, Mg int32
	var p4, Mh, Mi, Mj, kp, hW, p5, p6, Mk, Ml, Mm, Mn, p7, p8, p9, hX int32
	var W, Mo, qa, qb, kq, Mp, Mq, Mr, Ms, fz, kr, qc, qd, Mt, qe, Mu int32
	var Mv, Mw, Mx, My, qf, Mz, qg, MA, fA, qh, MB, qi, b6, fB, qj, qk int32
	var hY, X, MC, ql, MD, qm, ME, MF, Y, qn, MG, ks, MH, fC, qo, qp int32
	var MI, MJ, MK, qq, bz, ML, qr, MM, qs, MN, MO, bo, kt, dA, qt, qu int32
	var MP, eo, qv, MQ, MR, qw, b7, qx, qy, dB, qz, MS, MT, qA, MU, MV int32
	var MW, MX, ep, MY, MZ, ku, kv, qB, qC, qD, qE, eq, qF, qG, fD, bp int32
	var qH, qI, qJ, qK, qL, qM, M0, M1, qN, hZ, qO, M2, qP, M3, M4, M5 int32
	var qQ, h0, qR, er, qS, qT, qU, qV, qW, qX, h1, qY, qZ, a5, q0, M6 int32
	var q1, M7, M8, M9, Na, fE, kw, q2, q3, Nb, q4, Nc, Nd, Ne, Nf, Ng int32
	var q5, Nh, q6, Ni, fF, q7, q8, Nj, q9, b8, h2, ra, rb, rc, b9, Nk int32
	var kx, dC, Nl, rd, ky, re, kz, rf, Nm, rg, rh, Nn, kA, No, fG, ri int32
	var rj, Np, Nq, Nr, rk, bA, Ns, Nt, kB, kC, rl, rm, rn, ro, rp, fH int32
	var es, rq, P, rr, rs, rt, ru, dD, kD, rv, Nu, Nv, rw, rx, h3, ry int32
	var Nw, rz, kE, rA, rB, fI, Nx, Ny, Nz, NA, kF, rC, rD, NB, NC, ND int32
	var h4, rE, kG, rF, rG, kH, rH, fJ, fK, rI, rJ, a6, rK, rL, NE, kI int32
	var dE, fL, rM, NF, NG, rN, rO, rP, rQ, rR, et, dF, rS, rT, rU, rV int32
	var NH, rW, NI, rX, NJ, NK, NL, NM, rY, rZ, NN, NO, kJ, NP, NQ, r0 int32
	var kK, r1, r2, r3, NR, r4, r5, NS, NT, NU, r6, r7, eu, ev, ew, r8 int32
	var kL, kM, kN, kO, kP, kQ, r9, sa, sb, kR, sc, sd, ex, fM, fN, se int32
	var fO, sf, ey, dG, NV, NW, ca, NX, sg, NY, sh, NZ, N0, ez, si, sj int32
	var N1, sk, sl, h5, kS, kT, kU, kV, kW, N2, N3, N4, eA, h6, sm, sn int32
	var so, N5, N6, N7, A, an, N8, N9, Oa, Ob, sp, sq, sr, Oc, Od, cb int32
	var Oe, ss, Of, st, Og, Oh, bB, su, sv, Oi, Oj, kX, kY, sw, sx, sy int32
	var sz, sA, fP, kZ, sB, Ok, Ol, fQ, sC, sD, k0, sE, h7, sF, sG, h8 int32
	var Z, Om, sH, On, Oo, Op, Oq, fR, k1, sI, sJ, Or, sK, Os, Ot, Ou int32
	var Ov, Ow, sL, Ox, sM, Oy, fS, sN, sO, Oz, sP, eB, h9, sQ, sR, OA int32
	var OB, eC, sS, OC, OD, eD, eE, sT, sU, OE, bq, sV, sW, sX, sY, sZ int32
	var OF, OG, OH, OI, OJ, OK, OL, k2, s0, s1, s2, OM, s3, ON, s4, OO int32
	var OP, OQ, OR, s5, s6, O, H, k3, aa, OS, s7, OT, OU, OV, OW, fT int32
	var k4, s8, s9, OX, ta, OY, OZ, O0, O1, O2, tb, O3, tc, O4, fU, td int32
	var te, O5, tf, tg, ia, th, ti, O6, O7, cc, tj, O8, tk, O9, tl, Pa int32
	var Pb, bC, tm, tn, Pc, Pd, k5, k6, to, tp, tq, tr, k7, ts, fV, tt int32
	var Pe, Pf, fW, tu, tv, k8, tw, ib, tx, ty, Pg, Ph, eF, tz, tA, Pi int32
	var Pj, eG, bD, tB, tC, Pk, bE, tD, tE, tF, tG, tH, Pl, Pm, Pn, Po int32
	var Pp, tI, tJ, Pq, Pr, ab, tK, tL, tM, Ps, Pt, Pu, Pv, tN, tO, tP int32
	var ic, dH, Pw, Px, eH, tQ, tR, tS, tT, tU, tV, tW, Py, Pz, cd, PA int32
	var PB, k9, la, tX, tY, tZ, t0, fX, lb, t1, t2, R, t3, t4, lc, t5 int32
	var PC, PD, t6, t7, id, t8, PE, t9, ld, ua, ub, fY, PF, PG, PH, PI int32
	var le, uc, ud, ue, PJ, PK, PL, ie, uf, lf, ug, uh, ui, lg, fZ, f0 int32
	var uj, uk, a7, ul, um, un, PM, lh, dI, f1, uo, PN, PO, dJ, up, uq int32
	var ur, us, ut, dK, eI, uu, uv, uw, ux, PP, uy, uz, uA, PQ, uB, uC int32
	var PR, PS, PT, eJ, ig, ih, ii, ij, ce, uD, li, lj, l, L, PU, uE int32
	var PV, uF, PW, uG, PX, uH, PY, PZ, bk, lk, P0, P1, P2, P3, P4, uI int32
	var uJ, P5, uK, uL, uM, P6, ll, P7, P8, P9, Qa, uN, uO, Qb, uP, Qc int32
	var ik, Qd, ac, Qe, uQ, Qf, Qg, Qh, Qi, f2, lm, uR, uS, Qj, uT, Qk int32
	var Ql, Qm, Qn, Qo, uU, Qp, uV, Qq, f3, uW, uX, Qr, uY, Qs, il, uZ int32
	var u0, Qt, Qu, Qv, u1, Qw, cf, Qx, Qy, ln, lo, u2, u3, u4, u5, u6 int32
	var lp, f4, u7, ao, u8, u9, va, Qz, vb, QA, QB, vc, vd, im, ve, QC int32
	var vf, lq, vg, vh, f5, QD, QE, QF, QG, QH, lr, QI, vi, vj, vk, QJ int32
	var QK, QL, QM, in, vl, ls, vm, vn, lt, vo, f6, f7, vp, vq, QN, a8 int32
	var vr, vs, vt, QO, lu, cg, f8, vu, QP, QQ, QR, f9, vv, vw, vx, vy int32
	var vz, z, o, QS, vA, QT, vB, QU, QV, vC, QW, vD, QX, QY, p, QZ int32
	var vE, Q0, vF, Q1, Q2, dL, vG, Q3, Q4, vH, vI, vJ, Q5, Q6, Q7, Q8 int32
	var vK, vL, ga, gb, Q9, Ra, ch, Rb, Rc, lv, lw, vM, vN, vO, vP, gc int32
	var vQ, lx, vR, ap, vS, vT, ly, vU, vV, Rd, Re, vW, vX, io, vY, Rf int32
	var vZ, lz, v0, v1, gd, Rg, Rh, Ri, Rj, lA, v2, v3, Rk, Rl, Rm, ip int32
	var v4, lB, v5, v6, lC, v7, ge, gf, v8, v9, a9, wa, wb, Rn, lD, ci int32
	var gg, wc, Ro, Rp, wd, we, wf, wg, wh, ba, dM, wi, wj, Rq, Rr, Rs int32
	var Rt, wk, wl, wm, Ru, lE, Rv, Rw, Rx, Ry, Rz, wn, wo, wp, lF, RA int32
	var wq, wr, RB, RC, RD, iq, ws, lG, lH, lI, ir, is, it, iu, lJ, iv int32
	var wt, wu, RE, RF, RG, wv, iw, ad, RH, ww, wx, RI, RJ, RK, RL, gh int32
	var lK, wy, wz, RM, wA, RN, RO, RP, RQ, RR, wB, RS, wC, RT, gi, wD int32
	var wE, RU, wF, ix, wG, wH, wI, RV, RW, cj, RX, RY, lL, lM, wJ, wK int32
	var wL, wM, wN, lN, gj, wO, S, wP, wQ, wR, RZ, R0, wS, wT, iy, wU int32
	var R1, wV, lO, wW, wX, gk, R2, R3, R4, R5, lP, wY, wZ, w0, R6, R7 int32
	var R8, iz, w1, lQ, w2, w3, lR, w4, gl, gm, w5, w6, bb, w7, w8, R9 int32
	var lS, dN, gn, w9, Sa, Sb, lT, xa, xb, xc, xd, xe, aO, bF, xf, xg int32
	var Sc, Sd, Se, Sf, xh, xi, xj, iA, ae, Sg, xk, xl, Sh, Si, Sj, Sk int32
	var gp, lU, xm, xn, Sl, xo, Sm, Sn, So, Sp, Sq, xp, Sr, xq, Ss, gq int32
	var xr, xs, St, xt, iB, xu, xv, br, bs, Su, xw, Sv, xx, xy, Sw, xz int32
	var Sx, xA, Sy, bc, bd, Sz, xB, SA, xC, SB, SC, ck, SD, SE, cl, xD int32
	var SF, xE, SG, xF, SH, SI, bG, xG, xH, SJ, SK, lV, lW, xI, xJ, xK int32
	var xL, xM, gr, lX, xN, SL, SM, eK, xO, xP, xQ, xR, SN, lY, lZ, l1 int32
	var l2, xS, xT, xU, xV, xW, SO, xX, SP, SQ, xY, xZ, x0, iC, SR, x1 int32
	var SS, bH, ST, SU, SV, x2, l3, SW, cm, SX, x3, SY, x4, SZ, S0, bI int32
	var S1, x5, x6, x7, S2, S3, l4, l5, x8, x9, ya, yb, yc, l6, gs, yd int32
	var S4, S5, eL, ye, yf, S6, S7, S8, iD, yg, yh, yi, S9, yj, yk, l7 int32
	var yl, ym, yn, yo, yp, yq, yr, ys, l8, aQ, iE, dO, eM, Ta, Tb, yt int32
	var Tc, l9, yu, ma, yv, yw, mb, mc, yx, yy, Td, Te, Tf, md, yz, yA int32
	var yB, af, Tg, yC, Th, yD, Ti, Tj, dP, yE, Tk, Tl, yF, yG, yH, yI int32
	var dQ, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, Tm, Tn, To, Tp int32
	var Tq, yU, Tr, Ts, Tt, yV, yW, yX, yY, yZ, y0, y1, y2, y3, dR, dS int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, zd, me, mf, mg, ze, zf, zg int32
	var zh, zi, zj, zk, zl, eN, eO, eP, eQ, eR, zm, zn, zo, Tu, zp, zq int32
	var Tv, Tw, Tx, zr, iF, iG, iH, gt, mh, mi, zs, zt, zu, Ty, mj, zv int32
	var Tz, iI, zw, zx, TA, TB, TC, TD, iJ, mk, ml, mm, dT, zy, zz, zA int32
	var zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ int32
	var zR, zS, zT, zU, mn, mo, mp, I, d, y, h, g, i, j, aq, TE int32
	var TF, TG, TH, zV, zW, zX, iK, ag, TI, zY, zZ, TJ, TK, TL, TM, gu int32
	var mq, z0, z1, TN, z2, TO, TP, TQ, TR, TS, z3, TT, z4, TU, gv, z5 int32
	var z6, TV, z7, iL, z8, z9, TW, Aa, TX, Ab, TY, Ac, Ad, TZ, T1, cn int32
	var T2, T3, mr, ms, Ae, Af, Ag, Ah, Ai, mt, gw, Aj, ar, Ak, Al, Am int32
	var T4, T5, An, Ao, iM, Ap, T6, Aq, mu, Ar, As, gx, T7, T8, T9, Ua int32
	var mv, At, Au, Av, Ub, Uc, Ud, iN, Aw, mw, Ax, Ay, Az, mx, gy, gz int32
	var AA, AB, be, AC, AD, Ue, my, dU, gA, AE, Uf, Ug, AF, AG, AH, AI int32
	var AJ, dV, dW, AK, AL, AM, AN, AO, AP, AQ, AR, AS, f, e, Uh, AT int32
	var Ui, AU, Uj, Uk, bl, AV, Ul, Um, Un, Uo, AW, AX, AY, AZ, A0, Up int32
	var A1, Uq, A2, Ur, Us, dX, A3, Ut, Uu, A4, A5, A6, Uv, Uw, Ux, A7 int32
	var Uy, A8, A9, Ba, iO, ah, Uz, Bb, Bc, UA, UB, UC, UD, gB, mz, Bd int32
	var Be, UE, Bf, UF, UG, UH, UI, UJ, Bg, UK, Bh, UL, gC, Bi, Bj, UM int32
	var Bk, iP, Bl, Bm, UN, UO, UP, UQ, UR, Bn, Bo, US, Bp, UT, Bq, UU int32
	var UV, bt, iQ, mA, UW, UX, co, UY, Br, UZ, Bs, U0, U1, bJ, Bt, Bu int32
	var U2, U3, mB, mC, Bv, Bw, Bx, By, Bz, gD, BA, mD, U4, U5, eS, BB int32
	var BC, BD, U6, BE, BF, BG, BH, U7, U8, U9, Va, BI, BJ, BK, Vb, BL int32
	var Vc, BM, Vd, Ve, bK, Vf, Vg, cp, Vh, BN, Vi, BO, Vj, Vk, bL, BP int32
	var BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, Vl, Vm int32
	var mE, mF, B4, B5, B6, B7, B8, gE, mG, B9, Vn, Vo, eT, Ca, Cb, Vp int32
	var Cc, Cd, Ce, Cf, Cg, Vq, Vr, Vs, iR, Ch, Ci, Cj, Vt, Ck, Vu, Vv int32
	var Cl, Cm, Cn, iS, Vw, Co, mH, as, iT, dY, gF, Vx, Vy, Cp, Vz, mI int32
	var Cq, mJ, Cr, Cs, mK, mL, Ct, Cu, VA, VB, VC, Cv, Cw, Cx, VD, VE int32
	var VF, Cy, cq, VG, Cz, VH, CA, VI, VJ, dZ, CB, CC, VK, VL, CD, CE int32
	var CF, CG, CH, at, VM, CI, VN, CJ, VO, VP, d0, VQ, VR, iU, CK, CL int32
	var CM, CN, CO, VS, VT, CP, VU, CQ, VV, VW, cr, VX, CR, VY, CS, VZ int32
	var V0, CT, CU, CV, CW, k, mM, ai, V1, CX, V2, V3, V4, V5, gG, mN int32
	var CY, CZ, V6, C0, V7, V8, V9, Wa, Wb, C1, Wc, C2, Wd, gH, C3, C4 int32
	var We, C5, C6, iV, C7, C8, Wf, Wg, cs, Wh, C9, Wi, Da, Wj, Wk, bm int32
	var Db, Dc, Dd, Wl, iW, De, Df, Wm, Wn, ct, Dg, Wo, Wp, Dh, Wq, Wr int32
	var Ws, Wt, Wu, Wv, mO, mP, Di, Dj, Dk, Dl, mQ, Dm, Dn, gI, gJ, Do int32
	var Dp, Dq, Dr, mR, iX, Ds, Dt, Ww, Wx, eU, Du, Wy, Wz, eV, Dv, Dw int32
	var WA, Dx, Dy, Dz, DA, DB, WB, WC, WD, WE, WF, DC, WG, WH, N, DD int32
	var DE, WI, WJ, WK, WL, DF, DG, mS, aj, WM, DH, WN, WO, WP, WQ, gK int32
	var mT, DI, DJ, WR, DK, WS, WT, WU, WV, WW, DL, WX, DM, WY, gL, DN int32
	var DO, WZ, DP, iY, DQ, DR, DS, W0, W1, cu, W2, W3, mU, mV, DT, DU int32
	var DV, DW, gM, mW, DX, DY, T, DZ, D0, D1, W4, W5, D2, D3, iZ, D4 int32
	var W6, D5, mX, D6, D7, gN, W7, W8, W9, Xa, mY, D8, D9, Ea, Xb, Xc int32
	var Xd, i0, Eb, mZ, Ec, Ed, m0, Ee, gO, gP, Ef, Eg, bf, Eh, Ei, Xe int32
	var m1, d1, gQ, Ej, Xf, Xg, Ek, El, Em, En, Eo, U, aP, Ep, Eq, Er int32
	var Es, Xh, Xi, Et, Xj, Eu, Xk, Xl, cv, Xm, Ev, Xn, Ew, Xo, Xp, Ex int32
	var Ey, Ez, EA, Xq, Xr, Xs, Xt, EB, EC, m2, ak, Xu, ED, Xv, Xw, Xx int32
	var Xy, gR, m3, EE, EF, Xz, EG, XA, XB, XC, XD, XE, EH, XF, EI, XG int32
	var gS, EJ, EK, XH, EL, i1, EM, EN, bg, au, XI, XJ, eW, XK, XL, cw int32
	var XM, EO, XN, EP, XO, XP, bu, EQ, ER, ES, XQ, i2, ET, EU, XR, XS int32
	var cx, EV, EW, XT, XU, EX, XV, XW, XX, XY, XZ, X0, m4, m5, EY, EZ int32
	var E0, E1, E2, E3, m6, gT, gU, E4, E5, E6, E7, i3, gV, E8, E9, Fa int32
	var X1, X2, eX, Fb, Fc, X3, m7, Fd, Fe, Ff, Fg, Fh, X4, X5, X6, X7 int32
	var X8, Fi, X9, Ya, bn, Fj, Fk, Yb, i4, i5, Q, Fl, Yc, Yd, cy, Ye int32
	var Yf, m8, m9, Fm, Fn, Fo, Fp, Fq, gW, na, Fr, J, Fs, Ft, Fu, n int32
	var K, Yg, Yh, Yi, Yj, Fv, Fw, Fx, d2, Fy, Yk, Yl, eY, nb, Fz, FA int32
	var FB, FC, FD, FE, FF, Ym, Yn, cz, Yo, Yp, nc, nd, FG, FH, FI, FJ int32
	var gX, FK, ne, FL, V, FM, FN, FO, Yq, Yr, FP, FQ, i6, FR, Ys, FS int32
	var nf, FT, FU, gY, Yt, Yu, Yv, Yw, ng, FV, FW, FX, Yx, Yy, Yz, i7 int32
	var FY, nh, FZ, F0, ni, F1, gZ, g0, F2, F3, bh, F4, F5, YA, nj, cA int32
	var g1, F6, YB, YC, F7, F8, F9, Ga, Gb, d3, d4, Gc, Gd, Ge, Gf, Gg int32
	var al, YD, Gh, YE, YF, YG, YH, g2, nk, Gi, Gj, YI, Gk, YJ, YK, YL int32
	var YM, YN, Gl, YO, Gm, YP, g3, Gn, Go, YQ, Gp, Gq, Gr, Gs, nl, i8 int32
	var Gt, Gu, YR, YS, eZ, Gv, YT, YU, e0, Gw, Gx, Gy, Gz, GA, GB, GC int32
	var YV, YW, YX, YY, YZ, Y0, Y1, i9, GD, GE, GF, Y2, Y3, cB, Y4, Y5 int32
	var nm, nn, GG, GH, GI, GJ, GK, g4, no, GL, av, GM, GN, GO, Y6, Y7 int32
	var GP, GQ, ja, GR, Y8, GS, np, GT, GU, g5, Y9, Za, Zb, Zc, nq, GV int32
	var GW, GX, Zd, Ze, Zf, jb, GY, nr, GZ, G2, ns, G3, g6, g7, G4, G6 int32
	var bi, G7, G8, Zg, nt, cC, g8, Zh, Zi, G9, Ha, Hb, Hc, Hd, d5, d6 int32
	var He, Hf, Hg, Hh, nu, nv, cD, bM, Zj, Zk, Zl, Hi, Zm, cE, Zn, Zo int32
	var nw, nx, Hj, Hk, Hl, Hm, Hn, g9, ny, Ho, aw, Hp, Hq, Zp, Hr, Zq int32
	var Zr, Hs, Ht, jc, Hu, Zs, Hv, nz, Hw, Hx, ha, Zt, Zu, Zv, Zw, Zx int32
	var nA, Zy, Hy, Hz, HA, Zz, ZA, ZB, ZC, jd, HB, nB, HC, HD, nC, HE int32
	var hb, hc, HF, HG, ZD, bj, HH, HI, HJ, ZE, nD, d7, hd, HK, ZF, ZG int32
	var ZH, HL, HM, HN, HO, HP, d8, d9, HQ, HR, HS, HT, HU, HV, HW, HX int32
	var HY, HZ, H0, H1, H2, H3, H4, H5, H6, bN, bv, bO, ax, je, ZI, ZJ int32
	var ZK, ZL, ZM, ZN, ZO, H7, H8, jf, he, ZP, ZQ, H9, Ia, jg, Ib, Ic int32
	var Id, bP, hf, Ie, If, Ig, Ih, Ii, ZR, Ij, ZS, Ik, Il, ZT, ZU, ZV int32
	var ZW, Im, nE, nF, nG, nH, In, Io, Ip, Iq, ZX, Ir, Is, ZY, ZZ, Z0 int32
	var nI, nJ, It, jh, ji, jj, jk, jl, jm, Iu, Iv, Iw, Ix, Z1, Iy, Iz int32
	var Z2, Z3, Z4, jn, jo, jp, jq, jr, hg, hh, IA, IB, nK, IC, ID, IE int32
	var IF, IG, IH, II, IJ, IK, IL, Z5, IM, IN, Z6, Z7, Z8, e1, e2, e3 int32
	var e4, e5, IO, IP, IQ, IR, IS, e6, e7, e8, e9, IT, IU, IV, IW, IX int32
	var IY, IZ, I0, I1, nL, nM, nN, nO, s, t, u, v, w, x, I2, I3 int32
	var I4, I5, I6, I7, I8, js, hi, hj, hk, hl, jt, ju, jv, jw, jx, I9 int32
	var Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, jy, hm, jz int32
	var Z9, aaa, Jn, Jo, nP, nQ, Jp, Jq, Jr, ea, jA, Js, Jt, nR, jB, nS int32
	var nT, nU, nV, nW, nX, nY, nZ, hn, jC, jD, jE, jF, jG, ho, jH, jI int32
	var Ju, Jv, Jw, n0, hp, hq, Jx, Jy, Jz, aab, JA, JB, aac, aad, aae, JC int32
	var n1, n2, n3, JD, JE, JF, JG, JH, JI, JJ, cF, cG, cH, cI, cJ, JK int32
	var JL, JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX, jJ, jK, jL int32
	var JY, JZ, J0, J1, J2, hr, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, Kd, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, of, Ke, Kf, Kg, Kh, Ki, Kj int32
	var Kk, og, oh, oi, oj, Kl, ok, ol, om, on, Km, Kn, Ko, aaf, Kp, Kq int32
	var aag, aah, aai, fa, oo, op, oq, or, os, ot, ou, ov, ow, ox, Kr, Ks int32
	var Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, oy, oz, KD, KE, KF, KG int32
	var KH, fb, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV int32
	var KW, KX, KY, KZ, K0, K1, K2, K3, K4, K5, cK, bw, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, K6, K7, oA, oB, oC, oD, oE, oF int32
	var oG, oH, oI, oJ, oK, oL, oM, oN, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, K8, K9, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, La, Lb, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, Lc, Ld, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, Le, Lf, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var Lg, kb, B, C, D, E, F, G, oO, oP, oQ, oR, oS, oT, oU, Lh int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, Li, eb, ec, ed, ee, ef, eg int32
	var eh, ei, fq, ej, ek, el, Lj, o4, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, Lk, Ll, dq, hR, dr, ds, dt, du, dv, dw, hS, dx int32
	var dy, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA int32
	var LB, LC, LD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LZ, Ma, MX, NA, ND, NU, OJ, Pp, PI, PL, PT, QG, QL, Rj, Rm, RD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R5, R8, Tq, Tx, TC, Ua, Ud, VF, Wt, WF, Xa, Xd, XY, X8, Yw, Yz
	_, _, _, _, _, _, _, _, _, _, _ = YZ, Zc, Zf, Zw, ZB, ZV, Z0, Z4, Z8, aae, aai
	kc = 0
	LE = m.G0
	b = LE - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kc
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o5 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o5 + 1
gn:
	o6 = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[262])))
	kd = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[263])))
	LG = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	fr = m.Env.X_PyDict_GetItem_KnownHash(m, LF, kd, LG)
	a = m.M
	if fr == 0 {
		goto gp
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < o7 {
		bx = fr
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = o7 + 1
	bx = fr
bi:
	LK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	LL = m.G43
	if LK == LL {
		goto gq
	}
	pe = b + 700
	fs = bx
	pf = -2147483648
	em = 0
gr:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = pg
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = em
	c = Fn7958(m, fs, pe, pf)
	a = m.M
	if em == pg {
		goto ap
	}
	ph = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ph {
		goto ap
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pi
	if pi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ap:
	pj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < pj {
		goto bj
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = pk
	if pk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bj:
	pl = 0
	if c != 0 {
		goto gs
	}
	kg = 0
	B = kg
	C = l0
	D = pl
	E = kg
	F = kg
	G = 2505
b:
	oO = B
	oP = C
	oQ = D
	oR = E
	oS = F
	oT = G
	oU = 0
bk:
	Lh = 0
	oV = oO
	oW = oP
	oX = oQ
	oY = oR
	oZ = oS
	o0 = oT
	o1 = Lh
	o2 = Lh
	o3 = oU
bl:
	Li = 0
	eb = Li
	ec = b
	ed = oV
	ee = oW
	ef = oX
	eg = Li
	eh = oY
	ei = oZ
	fq = o0
	ej = o1
	ek = o2
	el = o3
n:
	Lj = m.G1
	Fn7966(m, Lj+32265, fq, Lj+1698)
	a = m.M
	o4 = 0
	if ed == o4 {
		dq = eb
		hR = ec
		dr = ee
		ds = ef
		dt = eg
		du = eh
		dv = ei
		dw = ej
		hS = o4
		dx = ek
		dy = el
		goto u
	}
	hF = eb
	hG = ec
	hH = ed
	hI = ee
	hJ = ef
	hK = eg
	hL = eh
	hM = ei
	hN = ej
	hO = o4
	hP = ek
	hQ = el
bm:
	Lk = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Lk {
		dq = hF
		hR = hG
		dr = hI
		ds = hJ
		dt = hK
		du = hL
		dv = hM
		dw = hN
		hS = hO
		dx = hP
		dy = hQ
		goto u
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Ll
	if Ll != 0 {
		dq = hF
		hR = hG
		dr = hI
		ds = hJ
		dt = hK
		du = hL
		dv = hM
		dw = hN
		hS = hO
		dx = hP
		dy = hQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	dq = hF
	hR = hG
	dr = hI
	ds = hJ
	dt = hK
	du = hL
	dv = hM
	dw = hN
	hS = hO
	dx = hP
	dy = hQ
u:
	if ds == 0 {
		goto aq
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Lm {
		goto aq
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Ln
	if Ln != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aq:
	if dv == 0 {
		goto ar
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Lo {
		goto ar
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Lp
	if Lp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ar:
	if du == 0 {
		goto as
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Lq {
		goto as
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Lr
	if Lr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
as:
	if dy == 0 {
		goto at
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Ls {
		goto at
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Lt
	if Lt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
at:
	if dw == 0 {
		goto au
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Lu {
		goto au
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Lv
	if Lv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
au:
	if dx == 0 {
		goto av
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Lw {
		goto av
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Lx
	if Lx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
av:
	if dt == 0 {
		goto aw
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Ly {
		goto aw
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Lz
	if Lz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aw:
	if dq == 0 {
		goto ax
	}
	LA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < LA {
		goto ax
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = LB
	if LB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ax:
	if dr == 0 {
		goto ay
	}
	LC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < LC {
		goto ay
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = LD
	if LD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ay:
	m.G0 = hR + 704
	return hS
bn:
	kb = 0
	B = kb
	C = l0
	D = kb
	E = kb
	F = kb
	G = 2505
	goto b
gp:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto gt
	}
	LH = m.G11
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = m.Env.PyErr_GivenExceptionMatches(m, o8, LI)
	a = m.M
	if LJ == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	o9 = Fn7969(m, kd)
	a = m.M
	if o9 == 0 {
		goto bn
	}
	bx = o9
	goto bi
gq:
	ke = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < pa {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = pa + 1
gu:
	pb = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < pb {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = pb + 1
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pc {
		goto bo
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pd
	if pd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bo:
	pe = b + 696
	fs = ke
	pf = 1
	em = kf
	goto gr
gs:
	pm = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[262])))
	kh = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[264])))
	LN = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	ft = m.Env.X_PyDict_GetItem_KnownHash(m, LM, kh, LN)
	a = m.M
	if ft == 0 {
		goto gw
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < pn {
		by = ft
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = pn + 1
	by = ft
bp:
	LR = *(*int32)(unsafe.Add(a, uint32(by)+4))
	LS = m.G43
	if LR == LS {
		goto gx
	}
	fu = by
	en = 0
	pu = b + 700
	pv = -2147483647
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = en
	am = Fn7958(m, fu, pu, pv)
	a = m.M
	if en == 0 {
		goto az
	}
	pw = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < pw {
		goto az
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = px
	if px != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
az:
	py = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < py {
		goto bq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = pz
	if pz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bq:
	pA = 0
	if am != 0 {
		goto gz
	}
	pB = 0
	B = c
	C = l0
	D = pB
	E = pB
	F = pA
	G = 2506
	goto b
br:
	Lg = 0
	B = c
	C = l0
	D = pl
	E = Lg
	F = Lg
	G = 2506
	goto b
gw:
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po == 0 {
		goto gA
	}
	LO = m.G11
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	LQ = m.Env.PyErr_GivenExceptionMatches(m, po, LP)
	a = m.M
	if LQ == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gA:
	pp = Fn7969(m, kh)
	a = m.M
	if pp == 0 {
		goto br
	}
	by = pp
	goto bp
gx:
	ki = *(*int32)(unsafe.Add(a, uint32(by)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(by)+12))
	pq = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < pq {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = pq + 1
gB:
	pr = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < pr {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = pr + 1
gC:
	ps = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ps {
		goto bs
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pt
	if pt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	fu = ki
	en = kj
	pu = b + 696
	pv = 2
	goto gy
gz:
	pC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	LT = m.G21
	if pC == LT {
		goto gD
	}
	LU = m.G20
	if pC != LU {
		goto gE
	}
	pD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if pD != 2 {
		fv = pD
		goto bt
	}
	pE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < pF {
		pG = pE
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = pF + 1
	LV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	pG = LV
gF:
	kk = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(kk)))
	if pH <= 1073741823 {
		kn = kk
		pO = hT
		pP = pH
		goto bu
	}
	fw = kk
	fx = hT
bv:
	pQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pQ {
		q = fw
		r = fx
		goto v
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pR
	if pR == 0 {
		pX = fw
		pY = fx
		pZ = am
		goto bw
	}
	q = fw
	r = fx
v:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p0 {
		goto bx
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p1
	if p1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bx:
	Me = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mf = m.G20
	if Me != Mf {
		goto gG
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p2 <= hV {
		goto by
	}
	if hV <= p2>>1 {
		goto by
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < p3 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p3 + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hV + 1
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Mg+hV<<2))) = r
w:
	Mk = m.G31
	if q == Mk {
		goto bz
	}
	Ml = m.G30
	if q == Ml {
		goto bz
	}
	Mm = m.G5
	if q != Mm {
		goto gI
	}
bz:
	Mn = m.G31
	p9 = base.B2i32(q == Mn)
gJ:
	if p9 == 0 {
		goto bA
	}
	hX = 0
	W = Fn8133(m, q, hX, hX)
	a = m.M
	if W == hX {
		qb = hX
		goto bB
	}
	Mo = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[265])))
	if W != qa {
		goto gK
	}
gL:
	fB = 1
x:
	qj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qj {
		goto bC
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qk
	if qk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bC:
	if fB != 0 {
		goto bA
	}
	hY = 0
	X = Fn8133(m, q, hY, hY)
	a = m.M
	if X != 0 {
		goto gM
	}
	B = c
	C = q
	D = r
	E = 0
	F = hY
	G = 2512
	goto b
y:
	eb = j4
	ec = jZ
	ed = j0
	ee = j1
	ef = j3
	eg = j5
	eh = j9
	ei = ka
	fq = j2
	ej = j7
	ek = j6
	el = j8
	goto n
aA:
	Le = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Le {
		jZ = hs
		j0 = ht
		j1 = hu
		j2 = hv
		j3 = hw
		j4 = hy
		j5 = hz
		j6 = hA
		j7 = hB
		j8 = hC
		j9 = hD
		ka = hE
		goto y
	}
	Lf = Le + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Lf
	if Lf != 0 {
		jZ = hs
		j0 = ht
		j1 = hu
		j2 = hv
		j3 = hw
		j4 = hy
		j5 = hz
		j6 = hA
		j7 = hB
		j8 = hC
		j9 = hD
		ka = hE
		goto y
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	jZ = hs
	j0 = ht
	j1 = hu
	j2 = hv
	j3 = hw
	j4 = hy
	j5 = hz
	j6 = hA
	j7 = hB
	j8 = hC
	j9 = hD
	ka = hE
	goto y
d:
	if aW == 0 {
		jZ = aR
		j0 = aS
		j1 = aT
		j2 = aU
		j3 = aV
		j4 = aX
		j5 = aY
		j6 = aZ
		j7 = a0
		j8 = a1
		j9 = a2
		ka = a3
		goto y
	}
	hs = aR
	ht = aS
	hu = aT
	hv = aU
	hw = aV
	hx = aW
	hy = aX
	hz = aY
	hA = aZ
	hB = a0
	hC = a1
	hD = a2
	hE = a3
	goto aA
z:
	Lc = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Lc {
		aR = fc
		aS = fd
		aT = fe
		aU = fg
		aV = fh
		aW = fi
		aX = fj
		aY = fk
		aZ = fl
		a0 = fm
		a1 = fn
		a2 = fo
		a3 = fp
		goto d
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Ld
	if Ld != 0 {
		aR = fc
		aS = fd
		aT = fe
		aU = fg
		aV = fh
		aW = fi
		aX = fj
		aY = fk
		aZ = fl
		a0 = fm
		a1 = fn
		a2 = fo
		a3 = fp
		goto d
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	aR = fc
	aS = fd
	aT = fe
	aU = fg
	aV = fh
	aW = fi
	aX = fj
	aY = fk
	aZ = fl
	a0 = fm
	a1 = fn
	a2 = fo
	a3 = fp
	goto d
h:
	if df == 0 {
		aR = dc
		aS = dd
		aT = de
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		a1 = dn
		a2 = do
		a3 = dp
		goto d
	}
	fc = dc
	fd = dd
	fe = de
	ff = df
	fg = dg
	fh = dh
	fi = di
	fj = dj
	fk = dk
	fl = dl
	fm = dm
	fn = dn
	fo = do
	fp = dp
	goto z
j:
	La = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < La {
		dc = cX
		dd = cY
		de = cZ
		df = c0
		dg = c1
		dh = c2
		di = c3
		dj = c5
		dk = c6
		dl = c7
		dm = c8
		dn = c9
		do = da
		dp = db
		goto h
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Lb
	if Lb != 0 {
		dc = cX
		dd = cY
		de = cZ
		df = c0
		dg = c1
		dh = c2
		di = c3
		dj = c5
		dk = c6
		dl = c7
		dm = c8
		dn = c9
		do = da
		dp = db
		goto h
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	dc = cX
	dd = cY
	de = cZ
	df = c0
	dg = c1
	dh = c2
	di = c3
	dj = c5
	dk = c6
	dl = c7
	dm = c8
	dn = c9
	do = da
	dp = db
	goto h
e:
	if bX == 0 {
		dc = bQ
		dd = bR
		de = bS
		df = bT
		dg = bU
		dh = bV
		di = bW
		dj = bY
		dk = bZ
		dl = b0
		dm = b1
		dn = b2
		do = b3
		dp = b4
		goto h
	}
	cX = bQ
	cY = bR
	cZ = bS
	c0 = bT
	c1 = bU
	c2 = bV
	c3 = bW
	c4 = bX
	c5 = bY
	c6 = bZ
	c7 = b0
	c8 = b1
	c9 = b2
	da = b3
	db = b4
	goto j
c:
	K8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < K8 {
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aE
		bW = aF
		bX = aG
		bY = aH
		bZ = aI
		b0 = aJ
		b1 = aK
		b2 = aL
		b3 = aM
		b4 = aN
		goto e
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = K9
	if K9 != 0 {
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aE
		bW = aF
		bX = aG
		bY = aH
		bZ = aI
		b0 = aJ
		b1 = aK
		b2 = aL
		b3 = aM
		b4 = aN
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aE
	bW = aF
	bX = aG
	bY = aH
	bZ = aI
	b0 = aJ
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = aN
	goto e
bD:
	oN = 0
	if oD == oN {
		bQ = b
		bR = c
		bS = oA
		bT = oB
		bU = oC
		bV = oE
		bW = oF
		bX = oG
		bY = oN
		bZ = oH
		b0 = oI
		b1 = oJ
		b2 = oK
		b3 = oL
		b4 = oM
		goto e
	}
	ay = b
	az = c
	aA = oA
	aB = oB
	aC = oC
	aD = oD
	aE = oE
	aF = oF
	aG = oG
	aH = oN
	aI = oH
	aJ = oI
	aK = oJ
	aL = oK
	aM = oL
	aN = oM
	goto c
f:
	K6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < K6 {
		goto bE
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = K7
	if K7 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bE:
	oA = cK
	oB = cL
	oC = cM
	oD = cQ
	oE = cN
	oF = cO
	oG = cP
	oH = cR
	oI = cS
	oJ = cT
	oK = cU
	oL = cV
	oM = cW
	goto bD
bF:
	K5 = 0
	cK = KT
	bw = KU
	cL = KV
	cM = KW
	cN = KX
	cO = K5
	cP = K5
	cQ = KY
	cR = KZ
	cS = K0
	cT = K1
	cU = K2
	cV = K3
	cW = K4
	goto f
bG:
	KT = KI
	KU = KJ
	KV = 0
	KW = KK
	KX = KL
	KY = KM
	KZ = KN
	K0 = KO
	K1 = KP
	K2 = KQ
	K3 = KR
	K4 = KS
	goto bF
bH:
	fb = 0
	KI = KD
	KJ = KE
	KK = KF
	KL = KG
	KM = fb
	KN = fb
	KO = fb
	KP = fb
	KQ = fb
	KR = fb
	KS = KH
	goto bG
aB:
	KD = l0
	KE = am
	KF = oy
	KG = oz
	KH = 0
	goto bH
bI:
	KC = 0
	oA = Kr
	oB = Ks
	oC = Kt
	oD = Ku
	oE = Kv
	oF = KC
	oG = KC
	oH = Kw
	oI = Kx
	oJ = Ky
	oK = Kz
	oL = KA
	oM = KB
	goto bD
aC:
	Kr = oo
	Ks = 0
	Kt = op
	Ku = oq
	Kv = or
	Kw = os
	Kx = ot
	Ky = ou
	Kz = ov
	KA = ow
	KB = ox
	goto bI
bJ:
	Kn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Kn {
		goto bK
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Ko
	if Ko != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bK:
	aaf = Fn8220(m)
	a = m.M
	if aaf != 0 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = Km
	Kp = m.G1
	if dz != 0 {
		goto gO
	}
	Kq = 24710
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = Kp + Kq
	aag = m.G25
	aah = *(*int32)(unsafe.Add(a, uint32(aag)))
	aai = m.Env.PyErr_Format(m, aah, Kp+49421, b+672)
	a = m.M
gN:
	fa = 0
	oo = l0
	op = 2506
	oq = dz
	or = 0
	os = fa
	ot = fa
	ou = fa
	ov = fa
	ow = fa
	ox = fa
	goto aC
bw:
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
	q = pX
	r = pY
	goto v
gQ:
	pS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pS {
		goto bL
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pT
	if pT != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bL:
	Mb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(Mb)+112))
	dz = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	if dz != 0 {
		goto gR
	}
	Km = 0
	goto bJ
bM:
	oy = 2506
	oz = 0
	goto aB
gE:
	a4 = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if a4 != 0 {
		goto gQ
	}
	goto bM
bu:
	*(*int32)(unsafe.Add(a, uint32(kn))) = pP + 1
	fw = kn
	fx = pO
	goto bv
gS:
	hU = *(*int32)(unsafe.Add(a, uint32(am)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pM {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = pM + 1
gT:
	km = *(*int32)(unsafe.Add(a, uint32(am)+20))
	pN = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= pN {
		fw = km
		fx = hU
		goto bv
	}
	kn = km
	pO = hU
	pP = pN
	goto bu
bt:
	if fv < 3 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 2
	LW = m.G1
	LX = m.G25
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = m.Env.PyErr_Format(m, LY, LW+98363, b+640)
	a = m.M
	goto bM
gD:
	pI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if pI == 2 {
		goto gS
	}
	fv = pI
	goto bt
gU:
	kl = 0
	pJ = 2506
	if fv < kl {
		oy = pJ
		oz = kl
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	pK = m.G1
	if fv == 1 {
		goto gV
	}
	pL = 24710
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pK + pL
	L0 = m.G25
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	Ma = m.Env.PyErr_Format(m, L2, pK+49421, b+656)
	a = m.M
	oy = pJ
	oz = kl
	goto aB
gV:
	pL = 98896
	goto gW
gR:
	fy = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	if fy == 0 {
		Km = 1
		goto bJ
	}
	pU = 0
	Mc = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	Md = Fn8223(m, Mc, 2)
	a = m.M
	if !(pU <= Md) {
		b5 = 0
		ay = b
		az = c
		aA = l0
		aB = a4
		aC = 2506
		aD = dz
		aE = b5
		aF = pU
		aG = fy
		aH = b5
		aI = b5
		aJ = b5
		aK = b5
		aL = b5
		aM = b5
		aN = b5
		goto c
	}
	pV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pV {
		q = fy
		r = dz
		goto v
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pW
	if pW != 0 {
		q = fy
		r = dz
		goto v
	}
	pX = fy
	pY = dz
	pZ = a4
	goto bw
aD:
	B = c
	C = ok
	D = ol
	E = om
	F = 0
	G = on
	goto b
bN:
	ok = q
	ol = r
	om = Kl
	on = 2507
	goto aD
gG:
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = c
	kp = 0
	hW = m.Env.PyObject_VectorcallMethod(m, Mj, b+696, int32(-2147483646), kp)
	a = m.M
	if hW == kp {
		Kl = kp
		goto bN
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < p5 {
		goto w
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p6
	if p6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	goto w
by:
	p4 = 0
	Mh = m.Env.PyList_Append(m, c, r)
	a = m.M
	if p4 <= Mh {
		goto w
	}
	Kl = p4
	goto bN
aE:
	KD = og
	KE = oi
	KF = oj
	KG = oh
	KH = 0
	goto bH
bO:
	og = q
	oh = r
	oi = Y
	oj = 2509
	goto aE
bP:
	cK = q
	bw = Y
	cL = Ke
	cM = 2510
	cN = r
	cO = bo
	cP = 0
	cQ = Kf
	cR = Kg
	cS = Kh
	cT = Ki
	cU = Kj
	cV = Kk
	cW = qw
	goto f
aF:
	of = 0
	if jN == of {
		bQ = b
		bR = c
		bS = jM
		bT = jO
		bU = jP
		bV = jQ
		bW = jR
		bX = jS
		bY = of
		bZ = jT
		b0 = jU
		b1 = jV
		b2 = jW
		b3 = jX
		b4 = jY
		goto e
	}
	cK = jM
	bw = jN
	cL = jO
	cM = jP
	cN = jQ
	cO = jR
	cP = jS
	cQ = of
	cR = jT
	cS = jU
	cT = jV
	cU = jW
	cV = jX
	cW = jY
	goto f
aG:
	Kd = 0
	cX = b
	cY = c
	cZ = n4
	c0 = Kd
	c1 = n5
	c2 = n6
	c3 = Kd
	c4 = n7
	c5 = n8
	c6 = n9
	c7 = oa
	c8 = ob
	c9 = oc
	da = od
	db = oe
	goto j
bQ:
	n4 = J3
	n5 = J4
	n6 = J5
	n7 = J6
	n8 = 0
	n9 = J7
	oa = J8
	ob = J9
	oc = Ka
	od = Kb
	oe = Kc
	goto aG
bR:
	hr = 0
	J3 = JY
	J4 = JZ
	J5 = J0
	J6 = J1
	J7 = hr
	J8 = hr
	J9 = hr
	Ka = hr
	Kb = hr
	Kc = J2
	goto bQ
bS:
	B = c
	C = A
	D = an
	E = 0
	F = h7
	G = k0
	goto b
bT:
	B = c
	C = O
	D = H
	E = 0
	F = ib
	G = k8
	goto b
A:
	oO = c
	oP = l
	oQ = L
	oR = c
	oS = jJ
	oT = jK
	oU = jL
	goto bk
bU:
	ay = b
	az = c
	aA = JK
	aB = JL
	aC = JN
	aD = JO
	aE = JX
	aF = JP
	aG = JQ
	aH = JR
	aI = JS
	aJ = JT
	aK = JU
	aL = JV
	aM = JW
	aN = JM
	goto c
g:
	eb = cF
	ec = b
	ed = c
	ee = cG
	ef = cH
	eg = y
	eh = g
	ei = cI
	fq = cJ
	ej = h
	ek = j
	el = i
	goto n
bV:
	cF = JI
	cG = I
	cH = aq
	cI = d
	cJ = JJ
	goto g
bW:
	Kr = JD
	Ks = JE
	Kt = JF
	Ku = JG
	Kv = JH
	Kw = y
	Kx = j
	Ky = h
	Kz = i
	KA = g
	KB = d
	goto bI
bX:
	JI = 0
	JJ = 2574
	goto bV
aH:
	n3 = 0
	JK = I
	JL = n3
	JM = d
	JN = n1
	JO = ar
	JP = n3
	JQ = n2
	JR = n3
	JS = y
	JT = j
	JU = h
	JV = i
	JW = g
	JX = aq
	goto bU
bY:
	Jy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Jy {
		goto bZ
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Jz
	if Jz != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bZ:
	aab = Fn8220(m)
	a = m.M
	if aab != 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Jx
	JA = m.G1
	if dU != 0 {
		goto gY
	}
	JB = 24710
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = JA + JB
	aac = m.G25
	aad = *(*int32)(unsafe.Add(a, uint32(aac)))
	aae = m.Env.PyErr_Format(m, aad, JA+49421, b+352)
	a = m.M
gX:
	JC = 0
	jM = I
	jN = dU
	jO = JC
	jP = 2574
	jQ = aq
	jR = JC
	jS = 0
	jT = y
	jU = j
	jV = h
	jW = i
	jX = g
	jY = d
	goto aF
o:
	eb = 0
	ec = b
	ed = c
	ee = hp
	ef = f
	eg = y
	eh = g
	ei = d
	fq = hq
	ej = h
	ek = j
	el = i
	goto n
aI:
	hp = e
	hq = n0
	goto o
b0:
	JD = e
	JE = Ju
	JF = Jv
	JG = Jw
	JH = f
	goto bW
B:
	*(*int32)(unsafe.Add(a, uint32(ho)+20)) = hn
	hF = 0
	hG = b
	hH = c
	hI = hn
	hJ = jC
	hK = jD
	hL = jE
	hM = jF
	hN = jG
	hO = ho
	hP = jH
	hQ = jI
	goto bm
aJ:
	*(*int32)(unsafe.Add(a, uint32(jB))) = nR + 1
	hn = jB
	jC = nS
	jD = nV
	jE = nX
	jF = nT
	jG = nW
	ho = nU
	jH = nZ
	jI = nY
	goto B
C:
	jA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if jA != 0 {
		goto g0
	}
	hp = ea
	hq = 2581
	goto o
b1:
	Jp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Jp {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Jp + 1
g1:
	Jq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Jq {
		ea = d
		goto C
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Jr
	if Jr != 0 {
		ea = d
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ea = d
	goto C
aK:
	cF = nP
	cG = e
	cH = f
	cI = d
	cJ = nQ
	goto g
b2:
	if Jm == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = e
	jy = 2579
	hm = m.Env.PyTuple_FromArray(m, b+696, int32(1))
	a = m.M
	if hm == 0 {
		n0 = jy
		goto aI
	}
	jz = 0
	Z9 = m.G23
	aaa = *(*int32)(unsafe.Add(a, uint32(Z9)))
	Fn8001(m, aaa, hm, jz)
	a = m.M
	Jn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Jn {
		nP = jz
		nQ = jy
		goto aK
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Jo
	if Jo != 0 {
		nP = jz
		nQ = jy
		goto aK
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	cF = jz
	cG = e
	cH = f
	cI = d
	cJ = jy
	goto g
b3:
	ay = b
	az = c
	aA = e
	aB = Jf
	aC = Jg
	aD = Jh
	aE = f
	aF = Ji
	aG = Jj
	aH = Jk
	aI = Jl
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
b4:
	Jf = I9
	Jg = Ja
	Jh = Jb
	Ji = Jc
	Jj = Jd
	Jk = 0
	Jl = Je
	goto b3
D:
	I9 = 0
	Ja = jt
	Jb = ju
	Jc = jv
	Jd = jw
	Je = jx
	goto b4
p:
	jt = hi
	ju = hj
	jv = 0
	jw = hk
	jx = hl
	goto D
b5:
	n4 = e
	n5 = 2587
	n6 = f
	n7 = bK
	n8 = 0
	n9 = y
	oa = j
	ob = h
	oc = i
	od = g
	oe = d
	goto aG
b6:
	js = 0
	Jf = js
	Jg = I7
	Jh = I8
	Ji = js
	Jj = js
	Jk = js
	Jl = I6
	goto b3
b7:
	n4 = e
	n5 = I3
	n6 = f
	n7 = I4
	n8 = I5
	n9 = I2
	oa = j
	ob = h
	oc = i
	od = g
	oe = d
	goto aG
a:
	eb = s
	ec = b
	ed = c
	ee = t
	ef = u
	eg = v
	eh = g
	ei = w
	fq = x
	ej = h
	ek = j
	el = i
	goto n
b8:
	s = iX
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
aL:
	s = 0
	t = nL
	u = nM
	v = nN
	w = d
	x = nO
	goto a
b9:
	eb = 0
	ec = b
	ed = c
	ee = IT
	ef = IU
	eg = IV
	eh = IW
	ei = IX
	fq = IY
	ej = IZ
	ek = I1
	el = I0
	goto n
k:
	IT = e6
	IU = e7
	IV = e8
	IW = g
	IX = d
	IY = e9
	IZ = h
	I0 = i
	I1 = j
	goto b9
ca:
	hs = b
	ht = c
	hu = IO
	hv = IP
	hw = IQ
	hx = IR
	hy = IS
	hz = k
	hA = j
	hB = h
	hC = i
	hD = g
	hE = d
	goto aA
l:
	IO = e1
	IP = e3
	IQ = e2
	IR = e4
	IS = e5
	goto ca
cb:
	IK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < IK {
		goto cc
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = IL
	if IL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cc:
	Z5 = Fn8220(m)
	a = m.M
	if Z5 != 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = IJ
	IM = m.G1
	if d1 != 0 {
		goto g3
	}
	IN = 24710
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = IM + IN
	Z6 = m.G25
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)))
	Z8 = m.Env.PyErr_Format(m, Z7, IM+49421, b+272)
	a = m.M
g2:
	dc = b
	dd = c
	de = N
	df = d1
	dg = 2606
	dh = f
	di = 0
	dj = 0
	dk = k
	dl = j
	dm = h
	dn = i
	do = g
	dp = d
	goto h
cd:
	ay = b
	az = c
	aA = IC
	aB = IE
	aC = IF
	aD = IG
	aE = ID
	aF = IH
	aG = II
	aH = 0
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
aM:
	e6 = U
	e7 = aP
	e8 = k
	e9 = nK
	goto k
ce:
	ay = b
	az = c
	aA = U
	aB = IA
	aC = 2611
	aD = bu
	aE = aP
	aF = IB
	aG = EU
	aH = 0
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
q:
	s = hg
	t = U
	u = aP
	v = k
	w = d
	x = hh
	goto a
E:
	fc = b
	fd = c
	fe = n
	ff = jp
	fg = jq
	fh = K
	fi = jr
	fj = J
	fk = Q
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
F:
	aR = b
	aS = c
	aT = n
	aU = jn
	aV = K
	aW = jo
	aX = J
	aY = Q
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
cf:
	Iv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Iv {
		goto cg
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Iw
	if Iw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cg:
	Ix = 2619
	Z1 = Fn8220(m)
	a = m.M
	if Z1 != 0 {
		jn = Ix
		jo = cA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Iu
	Iy = m.G1
	if cA != 0 {
		goto g5
	}
	Iz = 24710
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iy + Iz
	Z2 = m.G25
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)))
	Z4 = m.Env.PyErr_Format(m, Z3, Iy+49421, b+64)
	a = m.M
	jn = Ix
	jo = cA
	goto F
G:
	ay = b
	az = c
	aA = n
	aB = ji
	aC = jj
	aD = jk
	aE = K
	aF = jl
	aG = jm
	aH = J
	aI = Q
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
H:
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = jh
	goto a
aN:
	It = 0
	ji = It
	jj = nI
	jk = av
	jl = It
	jm = nJ
	goto G
ch:
	Io = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Io {
		goto ci
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ip
	if Ip != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ci:
	Iq = 2624
	ZX = Fn8220(m)
	a = m.M
	if ZX != 0 {
		jn = Iq
		jo = cC
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = In
	Ir = m.G1
	if cC != 0 {
		goto g7
	}
	Is = 24710
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ir + Is
	ZY = m.G25
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	Z0 = m.Env.PyErr_Format(m, ZZ, Ir+49421, b+112)
	a = m.M
	jn = Iq
	jo = cC
	goto F
aO:
	nH = 0
	ay = b
	az = c
	aA = bn
	aB = nH
	aC = nE
	aD = aw
	aE = au
	aF = nH
	aG = nF
	aH = nH
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = nG
	goto c
cj:
	Ih = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Ih {
		goto ck
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Ii
	if Ii != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	ZR = m.G5
	Ij = 0
	ZS = Fn8220(m)
	a = m.M
	if ZS == Ij {
		goto g9
	}
	Im = ZR
ha:
	aR = b
	aS = c
	aT = bn
	aU = 2628
	aV = au
	aW = d7
	aX = Ij
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = Im
	goto d
I:
	ZI = Fn8211(m, g, bv)
	a = m.M
	if ZI != -1 {
		goto hb
	}
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = 2629
	goto a
cl:
	bN = H2
	bv = H4
	bO = H5
	ax = H3
	je = H6
	goto I
cm:
	m.Env.X_Py_Dealloc(m, H1)
	a = m.M
	H2 = HW
	H3 = HX
	H4 = H0
	H5 = HY
	H6 = HZ
	goto cl
hc:
	Zk = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[267])))
	Hi = 2628
	Zm = m.G5
	cE = Fn7955(m, Zl)
	a = m.M
	if cE != 0 {
		goto hd
	}
	s = Fi
	t = bn
	u = au
	v = k
	w = Zm
	x = Hi
	goto a
cn:
	Fl = 2616
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[268])))
	cy = Fn7955(m, Yd)
	a = m.M
	if cy == 0 {
		e6 = i4
		e7 = i5
		e8 = Q
		e9 = Fl
		goto k
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	Yf = m.G43
	if Ye == Yf {
		goto he
	}
	Fq = b + 700
	gW = cy
	na = 0
	Fr = -2147483648
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = na
	J = Fn7958(m, gW, Fq, Fr)
	a = m.M
	Fn7932(m, na)
	a = m.M
	Fs = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Fs {
		goto co
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Ft
	if Ft != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
co:
	if J == 0 {
		nL = i4
		nM = i5
		nN = Q
		nO = Fl
		goto aL
	}
	Fu = b + 700
	n = i4
	K = i5
hg:
	Yg = m.G31
	if n == Yg {
		goto cp
	}
	Yh = m.G30
	if n == Yh {
		goto cp
	}
	Yi = m.G5
	if n != Yi {
		goto hh
	}
cp:
	Yj = m.G31
	Fw = base.B2i32(n == Yj)
hi:
	if Fw == 0 {
		goto hj
	}
	Fx = 0
	d2 = Fn8133(m, n, Fx, Fx)
	a = m.M
	if d2 != 0 {
		goto hk
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2618
	goto a
hl:
	Vt = m.G5
	if f != Vt {
		goto hm
	}
	k = y
aP:
	mM = 0
	ai = Fn8133(m, e, mM, mM)
	a = m.M
	if ai != 0 {
		goto hn
	}
	s = mM
	t = e
	u = f
	v = k
	w = d
	x = 2600
	goto a
ho:
	B2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < B2 {
		goto cq
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = B3
	if B3 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cq:
	Vl = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Vm = m.G43
	if Vl == Vm {
		goto hp
	}
	B8 = -2147483647
	gE = bL
	mG = 0
	B9 = b + 700
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mG
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Vo
	eT = Fn7958(m, gE, B9, B8)
	a = m.M
	Fn7932(m, mG)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < Ca {
		goto cr
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = Cb
	if Cb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
cr:
	if eT == 0 {
		goto b5
	}
	Vp = Fn8211(m, bK, eT)
	a = m.M
	if Vp != -1 {
		goto hr
	}
	hi = 2587
	hj = eT
	hk = bK
	hl = y
	goto p
cs:
	B1 = 0
	cK = BP
	bw = BQ
	cL = B1
	cM = BR
	cN = BS
	cO = B1
	cP = BT
	cQ = BU
	cR = BV
	cS = BW
	cT = BX
	cU = BY
	cV = BZ
	cW = B0
	goto f
gM:
	M6 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[270])))
	if X != q1 {
		goto hs
	}
	h2 = 1
aQ:
	ra = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ra {
		goto ct
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rb
	if rb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ct:
	if h2 == 0 {
		O = q
		H = r
		goto aR
	}
	rc = b + 700
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Nk = *(*int32)(unsafe.Add(a, uint32(b9)+92))
	kx = Nk
ht:
	dC = *(*int32)(unsafe.Add(a, uint32(kx)))
	if dC == 0 {
		goto hu
	}
	Nl = m.G5
	if dC != Nl {
		goto hv
	}
hu:
	rd = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if rd != 0 {
		kx = rd
		goto ht
	}
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ky
	rg = ky
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = rg
	rh = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[262])))
	kA = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[271])))
	No = *(*int32)(unsafe.Add(a, uint32(kA)+12))
	fG = m.Env.X_PyDict_GetItem_KnownHash(m, Nn, kA, No)
	a = m.M
	if fG == 0 {
		goto hx
	}
	ri = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ri {
		bA = fG
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ri + 1
	bA = fG
cu:
	Ns = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Nt = m.G43
	if Ns == Nt {
		goto hy
	}
	rp = -2147483647
	fH = bA
	es = 0
	rq = rc
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = es
	P = Fn7958(m, fH, rq, rp)
	a = m.M
	if es == 0 {
		goto aS
	}
	rr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < rr {
		goto aS
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = rs
	if rs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aS:
	rt = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < rt {
		goto cv
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ru
	if ru != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cv:
	dD = 2514
	kD = 0
	if P != 0 {
		goto hA
	}
	eu = 0
	ev = kD
	ew = dD
r:
	r8 = 0
	kL = eu
	kM = ev
	kN = ew
	kO = r8
	kP = r8
cw:
	kQ = q
	r9 = kL
	sa = kM
	sb = kN
	kR = r
	sc = kO
	sd = kP
hB:
	Fn7932(m, sa)
	a = m.M
	Fn7932(m, sc)
	a = m.M
	Fn7932(m, r9)
	a = m.M
	Fn7932(m, sd)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+88)) = fM
	if ex == fM {
		ey = fM
		dG = fM
		goto aT
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	se = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < se {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = se + 1
hC:
	fO = *(*int32)(unsafe.Add(a, uint32(ex)+20))
	if fO != 0 {
		goto hD
	}
	ey = 0
	dG = fN
aT:
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[272])))
	ca = Fn7955(m, NW)
	a = m.M
	if ca != 0 {
		goto hE
	}
	kS = ex
	kT = fM
	kU = 2517
	kV = ey
	kW = dG
cx:
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn8225(m, b9, N2, N3, N4)
	a = m.M
	eA = 0
	jM = kQ
	jN = kS
	jO = kT
	jP = kU
	jQ = kR
	jR = kV
	jS = kW
	jT = eA
	jU = eA
	jV = eA
	jW = eA
	jX = eA
	jY = eA
	goto aF
bA:
	MC = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[273])))
	MD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(MD)+72))
	if qm == 0 {
		goto hF
	}
	ME = m.T0[qm].(func(*base.Module, int32, int32) int32)(m, c, ql)
	a = m.M
	Y = ME
hG:
	if Y != 0 {
		goto hH
	}
	B = c
	C = q
	D = r
	E = 0
	F = pA
	G = 2509
	goto b
gK:
	kq = 0
	Mp = m.G5
	if W == Mp {
		fB = kq
		goto x
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Mr = m.G17
	if Mq != Mr {
		goto hI
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if Ms != 1 {
		fB = kq
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)+16))
	kr = fz & 32
	qc = int32(uint32(fz)>>2) & 7
	if qc == 1 {
		goto hJ
	}
	if qc != 2 {
		goto hK
	}
	if kr == 0 {
		goto hL
	}
	if fz&64 != 0 {
		goto hM
	}
	qd = 28
hN:
	Mt = int32(*(*uint16)(unsafe.Add(a, uint32(W+qd))))
	fA = Mt
J:
	if fA == 59 {
		goto gL
	}
	fB = kq
	goto x
bB:
	ok = q
	ol = r
	om = qb
	on = 2508
	goto aD
gI:
	p7 = 0
	p8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if p8 < p7 {
		qb = p7
		goto bB
	}
	p9 = p8
	goto gJ
hI:
	qh = 0
	MB = m.Env.PyObject_RichCompare(m, W, qa, int32(2))
	a = m.M
	qi = Fn8148(m, MB)
	a = m.M
	if qh <= qi {
		fB = qi
		goto x
	}
	b6 = 0
	jM = q
	jN = W
	jO = b6
	jP = 2508
	jQ = r
	jR = b6
	jS = qh
	jT = b6
	jU = b6
	jV = b6
	jW = b6
	jX = b6
	jY = b6
	goto aF
hK:
	if kr == 0 {
		goto hO
	}
	if fz&64 != 0 {
		goto hP
	}
	qf = 28
hQ:
	qg = W + qf
hR:
	MA = *(*int32)(unsafe.Add(a, uint32(qg)))
	fA = MA
	goto J
hL:
	Mx = *(*int32)(unsafe.Add(a, uint32(W)+28))
	My = int32(*(*uint16)(unsafe.Add(a, uint32(Mx))))
	fA = My
	goto J
hJ:
	if kr == 0 {
		goto hS
	}
	if fz&64 != 0 {
		goto hT
	}
	qe = 28
hU:
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(W+qe))))
	fA = Mu
	goto J
hM:
	qd = 20
	goto hN
hS:
	Mv = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(Mv))))
	fA = Mw
	goto J
hT:
	qe = 20
	goto hU
hO:
	Mz = *(*int32)(unsafe.Add(a, uint32(W)+28))
	qg = Mz
	goto hR
hP:
	qf = 20
	goto hQ
hF:
	MF = m.Env.PyObject_GetAttr(m, c, ql)
	a = m.M
	Y = MF
	goto hG
hH:
	qn = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[262])))
	ks = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[272])))
	MH = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	fC = m.Env.X_PyDict_GetItem_KnownHash(m, MG, ks, MH)
	a = m.M
	if fC == 0 {
		goto hV
	}
	qo = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < qo {
		bz = fC
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = qo + 1
	bz = fC
cy:
	ML = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[274])))
	MM = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(MM)+72))
	if qs == 0 {
		goto hW
	}
	MN = m.T0[qs].(func(*base.Module, int32, int32) int32)(m, bz, qr)
	a = m.M
	bo = MN
hX:
	kt = 2509
	if bo != 0 {
		goto hY
	}
	dA = 0
	KT = q
	KU = Y
	KV = bz
	KW = kt
	KX = r
	KY = dA
	KZ = dA
	K0 = dA
	K1 = dA
	K2 = dA
	K3 = dA
	K4 = dA
	goto bF
hV:
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		goto hZ
	}
	MI = m.G11
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)))
	MK = m.Env.PyErr_GivenExceptionMatches(m, qp, MJ)
	a = m.M
	if MK == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hZ:
	qq = Fn7969(m, ks)
	a = m.M
	if qq == 0 {
		goto bO
	}
	bz = qq
	goto cy
hW:
	MO = m.Env.PyObject_GetAttr(m, bz, qr)
	a = m.M
	bo = MO
	goto hX
hY:
	qt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qt {
		goto cz
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qu
	if qu != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cz:
	MP = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[275])))
	qv = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qv {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = qv + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = r
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eo
	qw = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, MR, b+696, int32(-2147483646), qw)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qx {
		goto cA
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = qy
	if qy != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cA:
	if b7 == 0 {
		dB = 0
		Ke = dB
		Kf = dB
		Kg = dB
		Kh = dB
		Ki = dB
		Kj = dB
		Kk = dB
		goto bP
	}
	qz = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	MS = m.G17
	if qz == MS {
		goto h1
	}
	MT = m.G5
	if b7 != MT {
		qA = m.G1
		MU = *(*int32)(unsafe.Add(a, uint32(qz)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = qA + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = MU
		MV = m.G10
		MW = *(*int32)(unsafe.Add(a, uint32(MV)))
		MX = m.Env.PyErr_Format(m, MW, qA+24481, b)
		a = m.M
		ep = 0
		Ke = b7
		Kf = ep
		Kg = ep
		Kh = ep
		Ki = ep
		Kj = ep
		Kk = ep
		goto bP
	}
h1:
	MY = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	MZ = m.G43
	if MY == MZ {
		goto h2
	}
	eq = 0
	qF = b + 700
	qG = -2147483647
	fD = bo
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eq
	bp = Fn7958(m, fD, qF, qG)
	a = m.M
	if eq == 0 {
		goto aU
	}
	qH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qH {
		goto aU
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qI
	if qI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aU:
	qJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qJ {
		goto cB
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qK
	if qK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cB:
	qL = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qL {
		goto cC
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qM
	if qM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cC:
	if bp == 0 {
		og = q
		oh = r
		oi = Y
		oj = kt
		goto aE
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	M1 = m.G20
	if M0 != M1 {
		goto h4
	}
	qN = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qN <= hZ {
		goto cD
	}
	if hZ <= qN>>1 {
		goto cD
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qO {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = qO + 1
h5:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hZ + 1
	M2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(M2+hZ<<2))) = bp
K:
	qU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qU {
		goto cE
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qV
	if qV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cE:
	qW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qW {
		goto cF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qX
	if qX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cF:
	h1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h1 != 0 {
		goto h6
	}
	qY = 0
	B = c
	C = q
	D = r
	E = qY
	F = qY
	G = 2511
	goto b
h2:
	ku = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < qB {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = qB + 1
h7:
	qC = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < qC {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = qC + 1
h8:
	qD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qD {
		goto cG
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qE
	if qE != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cG:
	eq = kv
	qF = b + 696
	qG = 2
	fD = ku
	goto h3
h9:
	qS = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qS {
		goto K
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qT
	if qT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	goto K
cH:
	er = 0
	BP = q
	BQ = Y
	BR = kt
	BS = r
	BT = bp
	BU = er
	BV = er
	BW = er
	BX = er
	BY = er
	BZ = er
	B0 = qR
	goto cs
h4:
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = Y
	qQ = 0
	h0 = m.Env.PyObject_VectorcallMethod(m, M5, b+696, int32(-2147483646), qQ)
	a = m.M
	if h0 != 0 {
		goto h9
	}
	qR = qQ
	goto cH
cD:
	qP = 0
	M3 = m.Env.PyList_Append(m, Y, bp)
	a = m.M
	if M3 < qP {
		qR = qP
		goto cH
	}
	goto K
h6:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qZ {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qZ + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(h1)+16)) = c
	a5 = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= q0 {
		hn = q
		jC = r
		jD = a5
		jE = a5
		jF = a5
		jG = a5
		ho = h1
		jH = a5
		jI = a5
		goto B
	}
	nR = q0
	jB = q
	nS = r
	nT = a5
	nU = h1
	nV = a5
	nW = a5
	nX = a5
	nY = a5
	nZ = a5
	goto aJ
hs:
	M7 = m.G5
	if X == M7 {
		h2 = 0
		goto aQ
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	M9 = m.G17
	if M8 != M9 {
		goto ib
	}
	Na = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Na != 1 {
		goto ic
	}
	fE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kw = fE & 32
	q2 = int32(uint32(fE)>>2) & 7
	if q2 == 1 {
		goto id
	}
	if q2 != 2 {
		goto ie
	}
	if kw == 0 {
		goto ig
	}
	if fE&64 != 0 {
		goto ih
	}
	q3 = 28
ii:
	Nb = int32(*(*uint16)(unsafe.Add(a, uint32(X+q3))))
	fF = Nb
L:
	if fF == 42 {
		q7 = 2
		goto ij
	}
ic:
	q7 = 3
ij:
	h2 = base.B2i32(2 == q7)
	goto aQ
ib:
	q8 = 0
	Nj = m.Env.PyObject_RichCompare(m, X, q1, int32(2))
	a = m.M
	q9 = Fn8148(m, Nj)
	a = m.M
	if q8 <= q9 {
		h2 = q9
		goto aQ
	}
	b8 = 0
	bQ = b
	bR = c
	bS = q
	bT = b8
	bU = 2512
	bV = r
	bW = q8
	bX = X
	bY = b8
	bZ = b8
	b0 = b8
	b1 = b8
	b2 = b8
	b3 = b8
	b4 = b8
	goto e
ie:
	if kw == 0 {
		goto ik
	}
	if fE&64 != 0 {
		goto il
	}
	q5 = 28
im:
	q6 = X + q5
in:
	Ni = *(*int32)(unsafe.Add(a, uint32(q6)))
	fF = Ni
	goto L
ig:
	Nf = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Ng = int32(*(*uint16)(unsafe.Add(a, uint32(Nf))))
	fF = Ng
	goto L
id:
	if kw == 0 {
		goto io
	}
	if fE&64 != 0 {
		goto ip
	}
	q4 = 28
iq:
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(X+q4))))
	fF = Nc
	goto L
ih:
	q3 = 20
	goto ii
io:
	Nd = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(Nd))))
	fF = Ne
	goto L
ip:
	q4 = 20
	goto iq
ik:
	Nh = *(*int32)(unsafe.Add(a, uint32(X)+28))
	q6 = Nh
	goto in
il:
	q5 = 20
	goto im
m:
	TE = m.G31
	if I == TE {
		goto cI
	}
	TF = m.G30
	if I == TF {
		goto cI
	}
	TG = m.G5
	if I != TG {
		goto ir
	}
cI:
	TH = m.G31
	zX = base.B2i32(I == TH)
is:
	if zX == 0 {
		goto cJ
	}
	iK = 0
	ag = Fn8133(m, I, iK, iK)
	a = m.M
	if ag == iK {
		zZ = iK
		goto cK
	}
	TI = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[277])))
	if ag != zY {
		goto it
	}
	iL = 1
aV:
	z8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z8 {
		goto cL
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z9
	if z9 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cL:
	if iL == 0 {
		goto cJ
	}
	TW = m.G5
	Aa = *(*int32)(unsafe.Add(a, uint32(TW)))
	if 1073741823 < Aa {
		goto iu
	}
	TX = m.G5
	*(*int32)(unsafe.Add(a, uint32(TX))) = Aa + 1
iu:
	Ab = *(*int32)(unsafe.Add(a, uint32(aq)))
	TY = m.G5
	if 1073741823 < Ab {
		AR = I
		AS = TY
		goto cM
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Ac
	Ad = m.G5
	if Ac == 0 {
		AO = I
		AP = Ad
		AQ = aq
		goto cN
	}
	f = Ad
	e = I
aW:
	Uh = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[278])))
	Ui = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AU = *(*int32)(unsafe.Add(a, uint32(Ui)+72))
	if AU == 0 {
		goto iv
	}
	Uj = m.T0[AU].(func(*base.Module, int32, int32) int32)(m, c, AT)
	a = m.M
	bl = Uj
iw:
	AV = 2575
	if bl == 0 {
		n0 = AV
		goto aI
	}
	Ul = m.G31
	if bl == Ul {
		goto cO
	}
	Um = m.G30
	if bl == Um {
		goto cO
	}
	Un = m.G5
	if bl != Un {
		goto ix
	}
cO:
	Uo = m.G31
	AY = base.B2i32(bl == Uo)
iy:
	AZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < AZ {
		goto cP
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = A0
	if A0 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cP:
	if AY == 0 {
		goto cQ
	}
	Up = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[279])))
	Uq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = *(*int32)(unsafe.Add(a, uint32(Uq)+72))
	if A2 == 0 {
		goto iz
	}
	Ur = m.T0[A2].(func(*base.Module, int32, int32) int32)(m, c, A1)
	a = m.M
	dX = Ur
iA:
	if dX == 0 {
		n0 = AV
		goto aI
	}
	A3 = 0
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[280])))
	A4 = Fn8327(m, dX, Uu)
	a = m.M
	if A3 <= A4 {
		goto iB
	}
	hi = 2575
	hj = dX
	hk = A3
	hl = y
	goto p
aX:
	mp = 0
	I = l
	d = mn
	y = mo
	h = mp
	g = c
	i = mp
	j = mp
	aq = L
	goto m
cR:
	oo = zM
	op = zN
	oq = zO
	or = zP
	os = 0
	ot = zQ
	ou = zR
	ov = zS
	ow = zT
	ox = zU
	goto aC
cS:
	zL = 0
	zM = zE
	zN = zF
	zO = zG
	zP = zH
	zQ = zL
	zR = zL
	zS = zI
	zT = zJ
	zU = zK
	goto cR
M:
	th = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < th {
		goto cT
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ti
	if ti != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cT:
	if ia == 0 {
		goto iC
	}
	O6 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[272])))
	cc = Fn7955(m, O7)
	a = m.M
	if cc != 0 {
		goto iD
	}
	tj = 0
	B = c
	C = O
	D = H
	E = tj
	F = tj
	G = 2526
	goto b
iE:
	B = c
	C = k2
	D = an
	E = 0
	F = s6
	G = 2524
	goto b
aR:
	k3 = 0
	aa = Fn8133(m, O, k3, k3)
	a = m.M
	if aa != 0 {
		goto iF
	}
	B = c
	C = O
	D = H
	E = 0
	F = k3
	G = 2525
	goto b
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dC
	re = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < re {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = re + 1
iG:
	kz = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kz
	rf = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < rf {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = rf + 1
iH:
	Nm = m.Env.PyException_GetTraceback(m, dC)
	a = m.M
	rg = Nm
	goto hw
cU:
	N8 = m.G31
	if A == N8 {
		goto cV
	}
	N9 = m.G30
	if A == N9 {
		goto cV
	}
	Oa = m.G5
	if A != Oa {
		goto iI
	}
cV:
	Ob = m.G31
	sr = base.B2i32(A == Ob)
iJ:
	if sr != 0 {
		goto iK
	}
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[272])))
	cb = Fn7955(m, Od)
	a = m.M
	if cb != 0 {
		goto iL
	}
	B = c
	C = A
	D = an
	E = 0
	F = hY
	G = 2520
	goto b
cW:
	r7 = 0
	eu = r7
	ev = r7
	ew = 2514
	goto r
hx:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto iM
	}
	Np = m.G11
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	Nr = m.Env.PyErr_GivenExceptionMatches(m, rj, Nq)
	a = m.M
	if Nr == 0 {
		goto cW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iM:
	rk = Fn7969(m, kA)
	a = m.M
	if rk == 0 {
		goto cW
	}
	bA = rk
	goto cu
hy:
	kB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < rl {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = rl + 1
iN:
	rm = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < rm {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = rm + 1
iO:
	rn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rn {
		goto cX
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ro
	if ro != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cX:
	rp = 2
	fH = kB
	es = kC
	rq = b + 696
	goto hz
hA:
	rv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Nu = m.G21
	if rv == Nu {
		goto iP
	}
	Nv = m.G20
	if rv != Nv {
		goto iQ
	}
	rw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if rw != 2 {
		fI = rw
		goto cY
	}
	rx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ry {
		rz = rx
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = ry + 1
	Nw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	rz = Nw
iR:
	kE = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(kE)))
	if rA <= 1073741823 {
		rG = rA
		kH = kE
		rH = h3
		goto cZ
	}
	fJ = kE
	fK = h3
c0:
	rI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rI {
		et = fJ
		dF = fK
		goto N
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rJ
	if rJ == 0 {
		rP = P
		rQ = fJ
		rR = fK
		goto c1
	}
	et = fJ
	dF = fK
N:
	rS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rS {
		goto c2
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rT
	if rT != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c2:
	rU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rU {
		goto c3
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rV
	if rV != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c3:
	NH = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[281])))
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(NI)+76))
	if rX == 0 {
		goto iS
	}
	NJ = m.G31
	NK = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, c, rW, NJ)
	a = m.M
	rY = NK
iT:
	rZ = 0
	if rZ <= rY {
		goto iU
	}
	r0 = 2515
iV:
	kK = 0
	kQ = et
	r9 = kK
	sa = rZ
	sb = r0
	kR = dF
	sc = kK
	sd = kK
	goto hB
c4:
	r2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < r2 {
		goto c5
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = r3
	if r3 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
c5:
	NR = Fn8220(m)
	a = m.M
	if NR != 0 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = r1
	r4 = m.G1
	if dE != 0 {
		goto iX
	}
	r5 = 24710
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = r4 + r5
	NS = m.G25
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	NU = m.Env.PyErr_Format(m, NT, r4+49421, b+624)
	a = m.M
iW:
	r6 = 0
	kL = r6
	kM = 0
	kN = dD
	kO = dE
	kP = r6
	goto cw
c1:
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
	et = rQ
	dF = rR
	goto N
iQ:
	a6 = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if a6 == 0 {
		eu = P
		ev = kD
		ew = dD
		goto r
	}
	rK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rK {
		goto c6
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rL
	if rL != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
c6:
	NE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(NE)+112))
	dE = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	if dE != 0 {
		goto iZ
	}
	r1 = 0
	goto c4
cZ:
	*(*int32)(unsafe.Add(a, uint32(kH))) = rG + 1
	fJ = kH
	fK = rH
	goto c0
i0:
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rE {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = rE + 1
i1:
	kG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741824 <= rF {
		fJ = kG
		fK = h4
		goto c0
	}
	rG = rF
	kH = kG
	rH = h4
	goto cZ
cY:
	if fI < 3 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 2
	Nx = m.G1
	Ny = m.G25
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = m.Env.PyErr_Format(m, Nz, Nx+98363, b+592)
	a = m.M
	eu = P
	ev = kD
	ew = dD
	goto r
iP:
	rB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if rB == 2 {
		goto i0
	}
	fI = rB
	goto cY
i2:
	kF = 0
	if fI < kF {
		eu = P
		ev = kF
		ew = dD
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fI
	rC = m.G1
	if fI == 1 {
		goto i3
	}
	rD = 24710
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rC + rD
	NB = m.G25
	NC = *(*int32)(unsafe.Add(a, uint32(NB)))
	ND = m.Env.PyErr_Format(m, NC, rC+49421, b+608)
	a = m.M
	eu = P
	ev = kF
	ew = dD
	goto r
i3:
	rD = 98896
	goto i4
iZ:
	fL = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	if fL == 0 {
		r1 = 1
		goto c4
	}
	rM = 0
	NF = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	NG = Fn8223(m, NF, 2)
	a = m.M
	if !(rM <= NG) {
		kL = rM
		kM = fL
		kN = dD
		kO = dE
		kP = a6
		goto cw
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rN {
		et = fL
		dF = dE
		goto N
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rO
	if rO != 0 {
		et = fL
		dF = dE
		goto N
	}
	rP = a6
	rQ = fL
	rR = dE
	goto c1
iS:
	NL = m.G31
	NM = m.Env.PyObject_SetAttr(m, c, rW, NL)
	a = m.M
	rY = NM
	goto iT
iU:
	NN = Fn8211(m, c, dF)
	a = m.M
	if NN == -1 {
		r0 = 2516
		goto iV
	}
	NO = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn7932(m, NO)
	a = m.M
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kJ
	NP = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn7932(m, NP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kJ
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn7932(m, NQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kJ
	A = et
	an = dF
	goto cU
iX:
	r5 = 98896
	goto iY
hD:
	sf = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sf {
		ey = fO
		dG = fN
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = sf + 1
	ey = fO
	dG = fN
	goto aT
i5:
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+88)) = sm
	if h6 == sm {
		goto aY
	}
	sn = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sn {
		goto aY
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = so
	if so != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
aY:
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn8225(m, b9, N5, N6, N7)
	a = m.M
	A = kQ
	an = kR
	goto cU
hE:
	NX = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[282])))
	NY = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(NY)+72))
	if sh == 0 {
		goto i6
	}
	NZ = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, ca, sg)
	a = m.M
	ez = NZ
i7:
	if ez != 0 {
		goto i8
	}
	kS = ex
	kT = ca
	kU = 2517
	kV = ey
	kW = dG
	goto cx
i6:
	N0 = m.Env.PyObject_GetAttr(m, ca, sg)
	a = m.M
	ez = N0
	goto i7
i8:
	si = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < si {
		goto c7
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = sj
	if sj != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
c7:
	N1 = Fn7990(m, dG, ez)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sk {
		goto c8
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = sl
	if sl != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
c8:
	Fn7991(m, b9, dG, ex, ey)
	a = m.M
	if N1 != 0 {
		goto i5
	}
	h5 = 0
	kS = h5
	kT = h5
	kU = sb
	kV = h5
	kW = h5
	goto cx
iI:
	sp = 0
	sq = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if sp <= sq {
		sr = sq
		goto iJ
	}
	ok = A
	ol = an
	om = sp
	on = 2519
	goto aD
iK:
	h8 = 0
	Z = Fn8133(m, A, h8, h8)
	a = m.M
	if Z != 0 {
		goto i9
	}
	B = c
	C = A
	D = an
	E = 0
	F = h8
	G = 2521
	goto b
iL:
	Oe = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[282])))
	Of = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	st = *(*int32)(unsafe.Add(a, uint32(Of)+72))
	if st == 0 {
		goto ja
	}
	Og = m.T0[st].(func(*base.Module, int32, int32) int32)(m, cb, ss)
	a = m.M
	bB = Og
jb:
	if bB != 0 {
		goto jc
	}
	JY = A
	JZ = 2520
	J0 = an
	J1 = cb
	J2 = 0
	goto bR
ja:
	Oh = m.Env.PyObject_GetAttr(m, cb, ss)
	a = m.M
	bB = Oh
	goto jb
jc:
	su = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < su {
		goto c9
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = sv
	if sv != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
c9:
	Oi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Oj = m.G43
	if Oi == Oj {
		goto jd
	}
	sA = -2147483647
	fP = bB
	kZ = 0
	sB = rc
je:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kZ
	Ok = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Ol
	fQ = Fn7958(m, fP, sB, sA)
	a = m.M
	Fn7932(m, kZ)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sC {
		goto da
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sD
	if sD != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
da:
	k0 = 2520
	if fQ != 0 {
		goto jf
	}
	sE = 0
	B = c
	C = A
	D = an
	E = sE
	F = sE
	G = k0
	goto b
jd:
	kX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < sw {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = sw + 1
jg:
	sx = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < sx {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = sx + 1
jh:
	sy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sy {
		goto db
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sz
	if sz != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
db:
	sA = 2
	fP = kX
	kZ = kY
	sB = b + 696
	goto je
jf:
	h7 = 0
	Fn8001(m, fQ, h7, h7)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < sF {
		goto bS
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = sG
	if sG != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	B = c
	C = A
	D = an
	E = 0
	F = h7
	G = k0
	goto b
i9:
	Om = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[270])))
	if Z != sH {
		goto ji
	}
	h9 = 1
aZ:
	sQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sQ {
		goto dc
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sR
	if sR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dc:
	if h9 != 0 {
		goto jj
	}
	O = A
	H = an
	goto aR
ji:
	On = m.G5
	if Z == On {
		h9 = 0
		goto aZ
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Op = m.G17
	if Oo != Op {
		goto jk
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Oq != 1 {
		goto jl
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	k1 = fR & 32
	sI = int32(uint32(fR)>>2) & 7
	if sI == 1 {
		goto jm
	}
	if sI != 2 {
		goto jn
	}
	if k1 == 0 {
		goto jo
	}
	if fR&64 != 0 {
		goto jp
	}
	sJ = 28
jq:
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(Z+sJ))))
	fS = Or
O:
	if fS == 42 {
		sN = 2
		goto jr
	}
jl:
	sN = 3
jr:
	h9 = base.B2i32(2 == sN)
	goto aZ
jk:
	sO = 0
	Oz = m.Env.PyObject_RichCompare(m, Z, sH, int32(2))
	a = m.M
	sP = Fn8148(m, Oz)
	a = m.M
	if sO <= sP {
		h9 = sP
		goto aZ
	}
	eB = 0
	aR = b
	aS = c
	aT = A
	aU = 2521
	aV = an
	aW = Z
	aX = sO
	aY = eB
	aZ = eB
	a0 = eB
	a1 = eB
	a2 = eB
	a3 = eB
	goto d
jn:
	if k1 == 0 {
		goto js
	}
	if fR&64 != 0 {
		goto jt
	}
	sL = 28
ju:
	sM = Z + sL
jv:
	Oy = *(*int32)(unsafe.Add(a, uint32(sM)))
	fS = Oy
	goto O
jo:
	Ov = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	Ow = int32(*(*uint16)(unsafe.Add(a, uint32(Ov))))
	fS = Ow
	goto O
jm:
	if k1 == 0 {
		goto jw
	}
	if fR&64 != 0 {
		goto jx
	}
	sK = 28
jy:
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(Z+sK))))
	fS = Os
	goto O
jp:
	sJ = 20
	goto jq
jw:
	Ot = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot))))
	fS = Ou
	goto O
jx:
	sK = 20
	goto jy
js:
	Ox = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	sM = Ox
	goto jv
jt:
	sL = 20
	goto ju
jj:
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[284])))
	eC = Fn7955(m, OB)
	a = m.M
	if eC == 0 {
		B = c
		C = A
		D = an
		E = 0
		F = h8
		G = 2522
		goto b
	}
	sS = 0
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[285])))
	eD = Fn7965(m, eC, OD, sS)
	a = m.M
	if eD == 0 {
		eE = 0
		hs = b
		ht = c
		hu = A
		hv = 2522
		hw = an
		hx = eC
		hy = eE
		hz = eE
		hA = eE
		hB = eE
		hC = eE
		hD = eE
		hE = sS
		goto aA
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sT {
		goto dd
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sU
	if sU != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dd:
	OE = Fn8211(m, c, eD)
	a = m.M
	if OE == -1 {
		bq = 0
		ay = b
		az = c
		aA = A
		aB = bq
		aC = 2522
		aD = eD
		aE = an
		aF = bq
		aG = bq
		aH = bq
		aI = bq
		aJ = bq
		aK = bq
		aL = bq
		aM = bq
		aN = bq
		goto c
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sV {
		goto de
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sW
	if sW != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
de:
	sX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+56))
	if sY == 0 {
		goto jz
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	if sZ != 0 {
		goto jA
	}
jz:
	OF = *(*int32)(unsafe.Add(a, uint32(sX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = OF
	OG = m.G1
	OH = m.G10
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	OJ = m.Env.PyErr_Format(m, OI, OG+67404, b+576)
	a = m.M
jB:
	s0 = 0
	B = c
	C = A
	D = an
	E = s0
	F = s0
	G = 2523
	goto b
jC:
	s1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < s1 {
		goto df
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = s2
	if s2 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
df:
	OM = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[278])))
	ON = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(ON)+76))
	if s4 == 0 {
		goto jD
	}
	OO = m.G31
	OP = m.T0[s4].(func(*base.Module, int32, int32, int32) int32)(m, c, s3, OO)
	a = m.M
	s5 = OP
jE:
	s6 = 0
	if s5 < s6 {
		goto iE
	}
	O = k2
	H = an
	goto aR
jA:
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[286])))
	k2 = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, A, OL)
	a = m.M
	if k2 != 0 {
		goto jC
	}
	goto jB
jD:
	OQ = m.G31
	OR = m.Env.PyObject_SetAttr(m, c, s3, OQ)
	a = m.M
	s5 = OR
	goto jE
iF:
	OS = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[287])))
	if aa == s7 {
		ia = 0
		goto M
	}
	OT = m.G5
	if aa == OT {
		ia = 1
		goto M
	}
	OU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	OV = m.G17
	if OU != OV {
		goto jF
	}
	OW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if OW != 1 {
		goto jG
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	k4 = fT & 32
	s8 = int32(uint32(fT)>>2) & 7
	if s8 == 1 {
		goto jH
	}
	if s8 != 2 {
		goto jI
	}
	if k4 == 0 {
		goto jJ
	}
	if fT&64 != 0 {
		goto jK
	}
	s9 = 28
jL:
	OX = int32(*(*uint16)(unsafe.Add(a, uint32(aa+s9))))
	fU = OX
P:
	if fU == 61 {
		td = 2
		goto jM
	}
jG:
	td = 3
jM:
	ia = base.B2i32(3 == td)
	goto M
jF:
	te = 0
	O5 = m.Env.PyObject_RichCompare(m, aa, s7, int32(3))
	a = m.M
	tf = Fn8148(m, O5)
	a = m.M
	if te <= tf {
		ia = tf
		goto M
	}
	tg = 0
	zE = O
	zF = 2525
	zG = aa
	zH = H
	zI = tg
	zJ = tg
	zK = te
	goto cS
jI:
	if k4 == 0 {
		goto jN
	}
	if fT&64 != 0 {
		goto jO
	}
	tb = 28
jP:
	tc = aa + tb
jQ:
	O4 = *(*int32)(unsafe.Add(a, uint32(tc)))
	fU = O4
	goto P
jJ:
	O1 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	O2 = int32(*(*uint16)(unsafe.Add(a, uint32(O1))))
	fU = O2
	goto P
jH:
	if k4 == 0 {
		goto jR
	}
	if fT&64 != 0 {
		goto jS
	}
	ta = 28
jT:
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ta))))
	fU = OY
	goto P
jK:
	s9 = 20
	goto jL
jR:
	OZ = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(OZ))))
	fU = O0
	goto P
jS:
	ta = 20
	goto jT
jN:
	O3 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	tc = O3
	goto jQ
jO:
	tb = 20
	goto jP
iC:
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[284])))
	eF = Fn7955(m, Ph)
	a = m.M
	if eF != 0 {
		goto jU
	}
	tz = 0
	B = c
	C = O
	D = H
	E = tz
	F = tz
	G = 2527
	goto b
iD:
	O8 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[282])))
	O9 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(O9)+72))
	if tl == 0 {
		goto jV
	}
	Pa = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, cc, tk)
	a = m.M
	bC = Pa
jW:
	if bC != 0 {
		goto jX
	}
	og = O
	oh = H
	oi = cc
	oj = 2526
	goto aE
jV:
	Pb = m.Env.PyObject_GetAttr(m, cc, tk)
	a = m.M
	bC = Pb
	goto jW
jX:
	tm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tm {
		goto dg
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tn
	if tn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dg:
	Pc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Pd = m.G43
	if Pc == Pd {
		goto jY
	}
	k7 = 0
	ts = b + 700
	fV = bC
	tt = -2147483647
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = k7
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Pf
	fW = Fn7958(m, fV, ts, tt)
	a = m.M
	Fn7932(m, k7)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < tu {
		goto dh
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = tv
	if tv != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
dh:
	k8 = 2526
	if fW != 0 {
		goto j0
	}
	tw = 0
	B = c
	C = O
	D = H
	E = tw
	F = tw
	G = k8
	goto b
jY:
	k5 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	to = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < to {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = to + 1
j1:
	tp = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < tp {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = tp + 1
j2:
	tq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < tq {
		goto di
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = tr
	if tr != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
di:
	k7 = k6
	ts = b + 696
	fV = k5
	tt = 2
	goto jZ
j0:
	ib = 0
	Fn8001(m, fW, ib, ib)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tx {
		goto bT
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ty
	if ty != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	B = c
	C = O
	D = H
	E = 0
	F = ib
	G = k8
	goto b
jU:
	tA = 0
	Pi = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[289])))
	eG = Fn7965(m, eF, Pj, tA)
	a = m.M
	if eG == 0 {
		bD = 0
		ay = b
		az = c
		aA = O
		aB = bD
		aC = 2527
		aD = eF
		aE = H
		aF = bD
		aG = tA
		aH = bD
		aI = bD
		aJ = bD
		aK = bD
		aL = bD
		aM = bD
		aN = bD
		goto c
	}
	tB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < tB {
		goto dj
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = tC
	if tC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dj:
	Pk = Fn8211(m, c, eG)
	a = m.M
	if Pk == -1 {
		bE = 0
		cX = b
		cY = c
		cZ = O
		c0 = bE
		c1 = 2527
		c2 = H
		c3 = bE
		c4 = eG
		c5 = bE
		c6 = bE
		c7 = bE
		c8 = bE
		c9 = bE
		da = bE
		db = bE
		goto j
	}
	tD = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tD {
		goto dk
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = tE
	if tE != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dk:
	tF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+56))
	if tG == 0 {
		goto j3
	}
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+4))
	if tH != 0 {
		goto j4
	}
j3:
	Pl = *(*int32)(unsafe.Add(a, uint32(tF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Pl
	Pm = m.G1
	Pn = m.G10
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)))
	Pp = m.Env.PyErr_Format(m, Po, Pm+67404, b+16)
	a = m.M
	tI = 0
	B = c
	C = O
	D = H
	E = tI
	F = tI
	G = 2528
	goto b
j4:
	tJ = 0
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[286])))
	ab = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, O, Pr)
	a = m.M
	if ab == 0 {
		tK = 0
		oO = c
		oP = O
		oQ = H
		oR = tK
		oS = tK
		oT = 2528
		oU = tJ
		goto bk
	}
	tL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tL {
		goto dl
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tM
	if tM != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dl:
	Ps = m.G31
	if ab == Ps {
		goto dm
	}
	Pt = m.G30
	if ab == Pt {
		goto dm
	}
	Pu = m.G5
	if ab != Pu {
		goto j5
	}
dm:
	Pv = m.G31
	tP = base.B2i32(ab == Pv)
j6:
	if tP == 0 {
		goto dn
	}
	ic = 0
	dH = Fn8133(m, ab, ic, ic)
	a = m.M
	if dH == ic {
		uD = ic
		goto do
	}
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[290])))
	eH = Fn7955(m, Px)
	a = m.M
	if eH != 0 {
		goto j7
	}
	JY = ab
	JZ = 2529
	J0 = H
	J1 = dH
	J2 = 0
	goto bR
dp:
	PU = m.G5
	uE = *(*int32)(unsafe.Add(a, uint32(PU)))
	if 1073741823 < uE {
		goto j8
	}
	PV = m.G5
	*(*int32)(unsafe.Add(a, uint32(PV))) = uE + 1
j8:
	uF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < uF {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = uF + 1
j9:
	PW = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[278])))
	PX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(PX)+72))
	if uH == 0 {
		goto ka
	}
	PY = m.T0[uH].(func(*base.Module, int32, int32) int32)(m, c, uG)
	a = m.M
	bk = PY
kb:
	lk = 2534
	P0 = m.G5
	if bk == 0 {
		jJ = P0
		jK = lk
		jL = tJ
		goto A
	}
	P1 = m.G31
	if bk == P1 {
		goto dq
	}
	P2 = m.G30
	if bk == P2 {
		goto dq
	}
	P3 = m.G5
	if bk != P3 {
		goto kc
	}
dq:
	P4 = m.G31
	uK = base.B2i32(bk == P4)
kd:
	uL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < uL {
		goto dr
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = uM
	if uM != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dr:
	P6 = m.G5
	ll = 0
	if uK == ll {
		mn = P6
		mo = ll
		goto aX
	}
	P7 = m.G31
	if l == P7 {
		goto ds
	}
	P8 = m.G30
	if l == P8 {
		goto ds
	}
	P9 = m.G5
	if l != P9 {
		goto ke
	}
ds:
	Qa = m.G31
	uP = base.B2i32(l == Qa)
kf:
	Qc = m.G5
	if uP == 0 {
		mn = Qc
		mo = ll
		goto aX
	}
	ik = 0
	Qd = m.G5
	ac = Fn8133(m, l, ik, ik)
	a = m.M
	if ac == ik {
		jJ = Qd
		jK = lk
		jL = ik
		goto A
	}
	Qe = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[291])))
	if ac != uQ {
		goto kg
	}
	il = 1
a0:
	uZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < uZ {
		goto dt
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = u0
	if u0 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dt:
	Qt = m.G5
	if il != 0 {
		goto kh
	}
	mn = Qt
	mo = 0
	goto aX
dn:
	l = ab
	L = H
	goto dp
a1:
	B = c
	C = ab
	D = H
	E = 0
	F = li
	G = lj
	goto b
do:
	li = uD
	lj = 2529
	goto a1
j5:
	tN = 0
	tO = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if tO < tN {
		uD = tN
		goto do
	}
	tP = tO
	goto j6
j7:
	tQ = 0
	tR = m.Env.PySequence_Contains(m, eH, dH)
	a = m.M
	if tQ <= tR {
		goto ki
	}
	ig = 2529
	ih = eH
	ii = tQ
	ij = dH
a2:
	ce = 0
	ay = b
	az = c
	aA = ab
	aB = ce
	aC = ig
	aD = ih
	aE = H
	aF = ii
	aG = ij
	aH = ce
	aI = ce
	aJ = ce
	aK = ce
	aL = ce
	aM = ce
	aN = ce
	goto c
ki:
	tS = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tS {
		goto du
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = tT
	if tT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
du:
	tU = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tU {
		goto dv
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = tV
	if tV != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dv:
	if tR != 1 {
		goto dn
	}
	tW = 2530
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[292])))
	cd = Fn7955(m, Pz)
	a = m.M
	if cd == 0 {
		li = 0
		lj = tW
		goto a1
	}
	PA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	PB = m.G43
	if PA == PB {
		goto kj
	}
	fX = cd
	lb = 0
	t1 = b + 700
	t2 = -2147483647
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lb
	R = Fn7958(m, fX, t1, t2)
	a = m.M
	Fn7932(m, lb)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < t3 {
		goto dw
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = t4
	if t4 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dw:
	lc = 0
	if R == lc {
		li = lc
		lj = tW
		goto a1
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	PC = m.G21
	if t5 == PC {
		goto kl
	}
	PD = m.G20
	if t5 != PD {
		goto km
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if t6 != 2 {
		fY = t6
		goto dx
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	id = *(*int32)(unsafe.Add(a, uint32(t7)))
	t8 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < t8 {
		t9 = t7
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = t8 + 1
	PE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t9 = PE
kn:
	ld = *(*int32)(unsafe.Add(a, uint32(t9)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(ld)))
	if ua <= 1073741823 {
		uh = ua
		ui = id
		lg = ld
		goto dy
	}
	fZ = id
	f0 = ld
dz:
	uj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uj {
		dK = fZ
		eI = f0
		goto Q
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uk
	if uk == 0 {
		ur = R
		us = fZ
		ut = f0
		goto dA
	}
	dK = fZ
	eI = f0
Q:
	uu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < uu {
		goto dB
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = uv
	if uv != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dB:
	uw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < uw {
		goto dC
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ux
	if ux != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dC:
	PP = Fn8211(m, c, dK)
	a = m.M
	if PP == -1 {
		goto ko
	}
	l = eI
	L = dK
	goto dp
kj:
	k9 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	la = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	tX = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < tX {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = tX + 1
kp:
	tY = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < tY {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = tY + 1
kq:
	tZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tZ {
		goto dD
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = t0
	if t0 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dD:
	fX = k9
	lb = la
	t1 = b + 696
	t2 = 2
	goto kk
dE:
	uz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uz {
		goto dF
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uA
	if uA != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dF:
	PQ = Fn8220(m)
	a = m.M
	if PQ != 0 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = uy
	uB = m.G1
	if dI != 0 {
		goto ks
	}
	uC = 24710
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = uB + uC
	PR = m.G25
	PS = *(*int32)(unsafe.Add(a, uint32(PR)))
	PT = m.Env.PyErr_Format(m, PS, uB+49421, b+560)
	a = m.M
kr:
	eJ = 0
	aR = b
	aS = c
	aT = ab
	aU = 2530
	aV = H
	aW = dI
	aX = 0
	aY = eJ
	aZ = eJ
	a0 = eJ
	a1 = eJ
	a2 = eJ
	a3 = eJ
	goto d
dA:
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
	dK = us
	eI = ut
	goto Q
ku:
	um = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < um {
		goto dG
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = un
	if un != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dG:
	PM = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(PM)+112))
	dI = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	if dI != 0 {
		goto kv
	}
	uy = 0
	goto dE
dH:
	ul = 0
	ig = 2530
	ih = R
	ii = ul
	ij = ul
	goto a2
km:
	a7 = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if a7 != 0 {
		goto ku
	}
	goto dH
dy:
	*(*int32)(unsafe.Add(a, uint32(lg))) = uh + 1
	fZ = ui
	f0 = lg
	goto dz
kw:
	ie = *(*int32)(unsafe.Add(a, uint32(R)+16))
	uf = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < uf {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = uf + 1
kx:
	lf = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ug = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741824 <= ug {
		fZ = ie
		f0 = lf
		goto dz
	}
	uh = ug
	ui = ie
	lg = lf
	goto dy
dx:
	if fY < 3 {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	PF = m.G1
	PG = m.G25
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	PI = m.Env.PyErr_Format(m, PH, PF+98363, b+528)
	a = m.M
	goto dH
kl:
	ub = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ub == 2 {
		goto kw
	}
	fY = ub
	goto dx
ky:
	le = 0
	uc = 2530
	if !(le <= fY) {
		ig = uc
		ih = R
		ii = 0
		ij = le
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fY
	ud = m.G1
	if fY == 1 {
		goto kz
	}
	ue = 24710
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ud + ue
	PJ = m.G25
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = m.Env.PyErr_Format(m, PK, ud+49421, b+544)
	a = m.M
	ig = uc
	ih = R
	ii = 0
	ij = le
	goto a2
kz:
	ue = 98896
	goto kA
kv:
	f1 = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	if f1 == 0 {
		uy = 1
		goto dE
	}
	uo = 0
	PN = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	PO = Fn8223(m, PN, 2)
	a = m.M
	if !(uo <= PO) {
		dJ = 0
		cK = ab
		bw = a7
		cL = dJ
		cM = 2530
		cN = H
		cO = dI
		cP = f1
		cQ = dJ
		cR = dJ
		cS = dJ
		cT = dJ
		cU = dJ
		cV = dJ
		cW = uo
		goto f
	}
	up = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < up {
		dK = dI
		eI = f1
		goto Q
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uq
	if uq != 0 {
		dK = dI
		eI = f1
		goto Q
	}
	ur = a7
	us = dI
	ut = f1
	goto dA
ko:
	B = c
	C = eI
	D = dK
	E = 0
	F = lc
	G = 2531
	goto b
ks:
	uC = 98896
	goto kt
ka:
	PZ = m.Env.PyObject_GetAttr(m, c, uG)
	a = m.M
	bk = PZ
	goto kb
dI:
	zE = l
	zF = 2534
	zG = zB
	zH = L
	zI = zC
	zJ = c
	zK = zD
	goto cS
kc:
	uI = 0
	uJ = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	P5 = m.G5
	if uJ < uI {
		zB = bk
		zC = uI
		zD = P5
		goto dI
	}
	uK = uJ
	goto kd
ke:
	uN = 0
	uO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Qb = m.G5
	if uO < uN {
		jJ = Qb
		jK = lk
		jL = uN
		goto A
	}
	uP = uO
	goto kf
kg:
	Qf = m.G5
	if ac == Qf {
		il = 0
		goto a0
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Qh = m.G17
	if Qg != Qh {
		goto kB
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if Qi != 1 {
		goto kC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	lm = f2 & 32
	uR = int32(uint32(f2)>>2) & 7
	if uR == 1 {
		goto kD
	}
	if uR != 2 {
		goto kE
	}
	if lm == 0 {
		goto kF
	}
	if f2&64 != 0 {
		goto kG
	}
	uS = 28
kH:
	Qj = int32(*(*uint16)(unsafe.Add(a, uint32(ac+uS))))
	f3 = Qj
R:
	if f3 == 34 {
		uW = 2
		goto kI
	}
kC:
	uW = 3
kI:
	il = base.B2i32(2 == uW)
	goto a0
kB:
	uX = 0
	Qr = m.Env.PyObject_RichCompare(m, ac, uQ, int32(2))
	a = m.M
	uY = Fn8148(m, Qr)
	a = m.M
	Qs = m.G5
	if uY < uX {
		zB = ac
		zC = uX
		zD = Qs
		goto dI
	}
	il = uY
	goto a0
kE:
	if lm == 0 {
		goto kJ
	}
	if f2&64 != 0 {
		goto kK
	}
	uU = 28
kL:
	uV = ac + uU
kM:
	Qq = *(*int32)(unsafe.Add(a, uint32(uV)))
	f3 = Qq
	goto R
kF:
	Qn = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	Qo = int32(*(*uint16)(unsafe.Add(a, uint32(Qn))))
	f3 = Qo
	goto R
kD:
	if lm == 0 {
		goto kN
	}
	if f2&64 != 0 {
		goto kO
	}
	uT = 28
kP:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(ac+uT))))
	f3 = Qk
	goto R
kG:
	uS = 20
	goto kH
kN:
	Ql = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(Ql))))
	f3 = Qm
	goto R
kO:
	uT = 20
	goto kP
kJ:
	Qp = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	uV = Qp
	goto kM
kK:
	uU = 20
	goto kL
kh:
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[293])))
	u1 = 2538
	Qw = m.G5
	cf = Fn7955(m, Qv)
	a = m.M
	if cf == 0 {
		jJ = Qw
		jK = u1
		jL = 0
		goto A
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Qy = m.G43
	if Qx == Qy {
		goto kQ
	}
	u6 = -2147483647
	lp = 0
	f4 = cf
	u7 = b + 700
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lp
	ao = Fn7958(m, f4, u7, u6)
	a = m.M
	Fn7932(m, lp)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < u8 {
		goto dJ
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = u9
	if u9 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dJ:
	va = 0
	Qz = m.G5
	if ao != 0 {
		goto kS
	}
	zy = Qz
	zz = u1
	zA = 0
kT:
	oV = c
	oW = l
	oX = L
	oY = c
	oZ = zy
	o0 = zz
	o1 = 0
	o2 = va
	o3 = zA
	goto bl
kQ:
	ln = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < u2 {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = u2 + 1
kU:
	u3 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < u3 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = u3 + 1
kV:
	u4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < u4 {
		goto dK
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = u5
	if u5 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
dK:
	u6 = 2
	lp = lo
	f4 = ln
	u7 = b + 696
	goto kR
kS:
	vb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	QA = m.G21
	if vb == QA {
		goto kW
	}
	QB = m.G20
	if vb != QB {
		goto kX
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if vc != 2 {
		f5 = vc
		goto dL
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	im = *(*int32)(unsafe.Add(a, uint32(vd)))
	ve = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ve {
		vf = vd
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = ve + 1
	QC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	vf = QC
kY:
	lq = *(*int32)(unsafe.Add(a, uint32(vf)+4))
	vg = *(*int32)(unsafe.Add(a, uint32(lq)))
	if vg <= 1073741823 {
		vn = vg
		lt = lq
		vo = im
		goto dM
	}
	f6 = lq
	f7 = im
dN:
	vp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vp {
		z = f6
		o = f7
		goto S
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vq
	if vq == 0 {
		vx = f6
		vy = ao
		vz = f7
		goto dO
	}
	z = f6
	o = f7
S:
	QS = m.G5
	vA = *(*int32)(unsafe.Add(a, uint32(QS)))
	if 1073741823 < vA {
		goto dP
	}
	QT = m.G5
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(QT))) = vB
	if vB != 0 {
		goto dP
	}
	QU = m.G5
	m.Env.X_Py_Dealloc(m, QU)
	a = m.M
dP:
	QV = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[294])))
	QW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(QW)+72))
	if vD == 0 {
		goto kZ
	}
	QX = m.T0[vD].(func(*base.Module, int32, int32) int32)(m, o, vC)
	a = m.M
	p = QX
k0:
	if p != 0 {
		goto k1
	}
	zy = z
	zz = 2539
	zA = o
	goto kT
a3:
	dT = 0
	ay = b
	az = c
	aA = l
	aB = dT
	aC = mk
	aD = ao
	aE = L
	aF = dT
	aG = ml
	aH = dT
	aI = dT
	aJ = dT
	aK = dT
	aL = dT
	aM = c
	aN = mm
	goto c
dQ:
	zt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < zt {
		goto dR
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = zu
	if zu != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dR:
	Ty = m.G5
	mj = 0
	zv = 2538
	Tz = Fn8220(m)
	a = m.M
	if Tz == mj {
		goto k2
	}
	iI = 0
	aR = b
	aS = c
	aT = l
	aU = zv
	aV = L
	aW = cg
	aX = mj
	aY = iI
	aZ = iI
	a0 = iI
	a1 = iI
	a2 = c
	a3 = Ty
	goto d
dO:
	m.Env.X_Py_Dealloc(m, vy)
	a = m.M
	z = vx
	o = vz
	goto S
k3:
	vs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vs {
		goto dS
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vt
	if vt != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dS:
	QO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(QO)+112))
	cg = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	if cg != 0 {
		goto k4
	}
	zs = 0
	goto dQ
dT:
	mk = 2538
	ml = 0
	mm = vr
	goto a3
kX:
	QN = m.G5
	a8 = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if a8 != 0 {
		goto k3
	}
	vr = QN
	goto dT
dM:
	*(*int32)(unsafe.Add(a, uint32(lt))) = vn + 1
	f6 = lt
	f7 = vo
	goto dN
k5:
	in = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	vl = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < vl {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = vl + 1
k6:
	ls = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	vm = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741824 <= vm {
		f6 = ls
		f7 = in
		goto dN
	}
	vn = vm
	lt = ls
	vo = in
	goto dM
dL:
	if f5 < 3 {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 2
	QD = m.G1
	QE = m.G25
	QF = *(*int32)(unsafe.Add(a, uint32(QE)))
	QG = m.Env.PyErr_Format(m, QF, QD+98363, b+480)
	a = m.M
	QH = m.G5
	vr = QH
	goto dT
kW:
	vh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if vh == 2 {
		goto k5
	}
	f5 = vh
	goto dL
k7:
	lr = 0
	QI = m.G5
	vi = 2538
	if f5 < lr {
		mk = vi
		ml = lr
		mm = QI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f5
	vj = m.G1
	if f5 == 1 {
		goto k8
	}
	vk = 24710
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = vj + vk
	QJ = m.G25
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)))
	QL = m.Env.PyErr_Format(m, QK, vj+49421, b+496)
	a = m.M
	QM = m.G5
	mk = vi
	ml = lr
	mm = QM
	goto a3
k8:
	vk = 98896
	goto k9
k4:
	f8 = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	if f8 == 0 {
		zs = 1
		goto dQ
	}
	vu = 0
	QP = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	QQ = Fn8223(m, QP, 2)
	a = m.M
	QR = m.G5
	if !(vu <= QQ) {
		f9 = 0
		cK = l
		bw = a8
		cL = f9
		cM = 2538
		cN = L
		cO = cg
		cP = f8
		cQ = f9
		cR = f9
		cS = f9
		cT = f9
		cU = vu
		cV = c
		cW = QR
		goto f
	}
	vv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vv {
		z = f8
		o = cg
		goto S
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vw
	if vw != 0 {
		z = f8
		o = cg
		goto S
	}
	vx = f8
	vy = a8
	vz = cg
	goto dO
kZ:
	QY = m.Env.PyObject_GetAttr(m, o, vC)
	a = m.M
	p = QY
	goto k0
k1:
	QZ = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[279])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(Q0)+72))
	if vF == 0 {
		goto la
	}
	Q1 = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, c, vE)
	a = m.M
	dL = Q1
lb:
	if dL != 0 {
		goto lc
	}
	mh = 2541
	mi = va
dU:
	oV = c
	oW = l
	oX = L
	oY = c
	oZ = z
	o0 = mh
	o1 = p
	o2 = mi
	o3 = o
	goto bl
la:
	Q2 = m.Env.PyObject_GetAttr(m, c, vE)
	a = m.M
	dL = Q2
	goto lb
lc:
	vG = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[280])))
	vH = Fn8227(m, dL, Q4)
	a = m.M
	if vG <= vH {
		goto ld
	}
	iF = 2541
	iG = dL
	iH = vG
a4:
	gt = 0
	ay = b
	az = c
	aA = l
	aB = gt
	aC = iF
	aD = iG
	aE = L
	aF = gt
	aG = iH
	aH = gt
	aI = gt
	aJ = gt
	aK = p
	aL = o
	aM = c
	aN = z
	goto c
dV:
	mh = 2545
	mi = 0
	goto dU
ld:
	vI = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vI {
		goto dW
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vJ
	if vJ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dW:
	if vH == 0 {
		goto le
	}
	Q5 = m.G31
	if p == Q5 {
		goto dX
	}
	Q6 = m.G30
	if p == Q6 {
		goto dX
	}
	Q7 = m.G5
	if p != Q7 {
		goto lf
	}
dX:
	Q8 = m.G31
	wv = base.B2i32(p == Q8)
lg:
	if wv == 0 {
		goto dY
	}
	iw = 0
	ad = Fn8133(m, p, iw, iw)
	a = m.M
	if ad == iw {
		wx = iw
		goto dZ
	}
	RH = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[277])))
	if ad != ww {
		goto lh
	}
	ix = 1
a5:
	wG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < wG {
		goto d0
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = wH
	if wH != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d0:
	wI = 0
	if ix == wI {
		goto dY
	}
	bc = wI
	bd = L
d1:
	Sz = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[273])))
	SA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xC = *(*int32)(unsafe.Add(a, uint32(SA)+72))
	if xC == 0 {
		goto li
	}
	SB = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, c, xB)
	a = m.M
	ck = SB
lj:
	if ck != 0 {
		goto lk
	}
	eN = 0
	eO = z
	eP = 2557
	eQ = bc
	eR = bd
s:
	IT = l
	IU = eR
	IV = eN
	IW = c
	IX = eO
	IY = eP
	IZ = p
	I0 = o
	I1 = eQ
	goto b9
d2:
	zn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < zn {
		goto d3
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = zo
	if zo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
d3:
	Tu = Fn8220(m)
	a = m.M
	if Tu != 0 {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = zm
	zp = m.G1
	if dN != 0 {
		goto lm
	}
	zq = 24710
ln:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zp + zq
	Tv = m.G25
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	Tx = m.Env.PyErr_Format(m, Tw, zp+49421, b+464)
	a = m.M
ll:
	zr = 0
	aR = b
	aS = c
	aT = l
	aU = 2545
	aV = L
	aW = dN
	aX = 0
	aY = zr
	aZ = zr
	a0 = p
	a1 = o
	a2 = c
	a3 = z
	goto d
d4:
	JK = l
	JL = zf
	JM = z
	JN = zg
	JO = zh
	JP = zi
	JQ = zj
	JR = zk
	JS = zl
	JT = bc
	JU = p
	JV = o
	JW = c
	JX = bd
	goto bU
a6:
	ze = 0
	zf = ze
	zg = me
	zh = mf
	zi = mg
	zj = aQ
	zk = ze
	zl = af
	goto d4
d5:
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
	I = y7
	d = y8
	y = za
	h = p
	g = zb
	i = o
	j = zc
	aq = zd
	goto m
a7:
	dO = l8
	eM = 0
lo:
	if iE != 0 {
		goto lp
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Tb = m.G20
	yt = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if Ta != Tb {
		goto lq
	}
	if yt <= dO {
		goto T
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(Tc+dO<<2)))
	yu = *(*int32)(unsafe.Add(a, uint32(l9)))
	if yu < 1073741824 {
		yw = yu
		mb = l9
		goto d6
	}
	mc = l9
d7:
	yB = dO + 1
	af = mc
lr:
	Fn7932(m, eM)
	a = m.M
	Tg = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[295])))
	Th = *(*int32)(unsafe.Add(a, uint32(af)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(Th)+72))
	if yD == 0 {
		goto ls
	}
	Ti = m.T0[yD].(func(*base.Module, int32, int32) int32)(m, af, yC)
	a = m.M
	dP = Ti
lt:
	if dP != 0 {
		goto lu
	}
	yJ = 2561
	yK = 0
lv:
	yL = 0
	yM = yL
	yN = yJ
	yO = yK
	yP = yL
	yQ = af
lw:
	bQ = b
	bR = c
	bS = l
	bT = yM
	bU = yN
	bV = bd
	bW = yO
	bX = aQ
	bY = yP
	bZ = yQ
	b0 = bc
	b1 = p
	b2 = o
	b3 = c
	b4 = z
	goto e
d8:
	J3 = l
	J4 = yn
	J5 = yo
	J6 = yp
	J7 = yq
	J8 = ys
	J9 = p
	Ka = o
	Kb = c
	Kc = yr
	goto bQ
d9:
	ST = m.G5
	if bH != 0 {
		goto lx
	}
	eN = 0
	eO = ST
	eP = 2568
	eQ = br
	eR = bs
	goto s
ly:
	SS = m.Env.PyObject_GetAttr(m, c, xz)
	a = m.M
	bH = SS
	goto d9
U:
	Su = m.G5
	xw = *(*int32)(unsafe.Add(a, uint32(Su)))
	if 1073741823 < xw {
		goto lz
	}
	Sv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Sv))) = xw + 1
lz:
	xx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xx {
		goto ea
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xy
	if xy != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ea:
	Sw = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[273])))
	Sx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(Sx)+72))
	if xA == 0 {
		goto ly
	}
	Sy = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, c, xz)
	a = m.M
	bH = Sy
	goto d9
dY:
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[296])))
	cj = Fn7955(m, RW)
	a = m.M
	if cj == 0 {
		goto dV
	}
	RX = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	RY = m.G43
	if RX == RY {
		goto lA
	}
	wN = -2147483647
	lN = 0
	gj = cj
	wO = b + 700
lB:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lN
	S = Fn7958(m, gj, wO, wN)
	a = m.M
	Fn7932(m, lN)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < wP {
		goto eb
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = wQ
	if wQ != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
eb:
	if S == 0 {
		goto dV
	}
	wR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	RZ = m.G21
	if wR == RZ {
		goto lC
	}
	R0 = m.G20
	if wR != R0 {
		goto lD
	}
	wS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if wS != 2 {
		gk = wS
		goto ec
	}
	wT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(wT)))
	wU = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < wU {
		wV = wT
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = wU + 1
	R1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	wV = R1
lE:
	lO = *(*int32)(unsafe.Add(a, uint32(wV)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(lO)))
	if wW <= 1073741823 {
		w3 = wW
		lR = lO
		w4 = iy
		goto ed
	}
	gl = lO
	gm = iy
ee:
	w5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w5 {
		aO = gl
		bF = gm
		goto V
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w6
	if w6 == 0 {
		xc = S
		xd = gl
		xe = gm
		goto ef
	}
	aO = gl
	bF = gm
V:
	xf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < xf {
		goto eg
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = xg
	if xg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
eg:
	Sc = m.G31
	if aO == Sc {
		goto eh
	}
	Sd = m.G30
	if aO == Sd {
		goto eh
	}
	Se = m.G5
	if aO != Se {
		goto lF
	}
eh:
	Sf = m.G31
	xj = base.B2i32(aO == Sf)
lG:
	if xj == 0 {
		br = aO
		bs = bF
		goto U
	}
	iA = 0
	ae = Fn8133(m, aO, iA, iA)
	a = m.M
	if ae == iA {
		xl = iA
		goto ei
	}
	Sg = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[277])))
	if ae != xk {
		goto lH
	}
	iB = 1
a8:
	xu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xu {
		goto ej
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xv
	if xv != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	if iB != 0 {
		bc = aO
		bd = bF
		goto d1
	}
	br = aO
	bs = bF
	goto U
lh:
	RI = m.G5
	if ad != RI {
		goto lI
	}
	ix = 0
	goto a5
dZ:
	mh = 2542
	mi = wx
	goto dU
le:
	ga = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8229(m, ga, b+684, b+688, b+692)
	a = m.M
	gb = 0
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[297])))
	ch = Fn7955(m, Ra)
	a = m.M
	if ch == gb {
		ir = gb
		is = gb
		it = gb
		iu = gb
		goto a9
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	Rc = m.G43
	if Rb == Rc {
		goto lJ
	}
	gc = ch
	vQ = b + 700
	lx = 0
	vR = -2147483647
lK:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lx
	ap = Fn7958(m, gc, vQ, vR)
	a = m.M
	Fn7932(m, lx)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < vS {
		goto ek
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = vT
	if vT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
ek:
	ly = 0
	if ap != 0 {
		goto lL
	}
	vU = 0
	lG = ly
	lH = vU
	lI = vU
el:
	ir = 0
	is = lG
	it = lH
	iu = lI
a9:
	Fn7932(m, is)
	a = m.M
	Fn7932(m, iu)
	a = m.M
	Fn7932(m, ir)
	a = m.M
	Fn7932(m, it)
	a = m.M
	lJ = 0
	Fn7932(m, lJ)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(ga)+88))
	*(*int32)(unsafe.Add(a, uint32(ga)+88)) = lJ
	if iv == lJ {
		goto ba
	}
	wt = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < wt {
		goto ba
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = wu
	if wu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
ba:
	RE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	RF = *(*int32)(unsafe.Add(a, uint32(b)+688))
	RG = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn8225(m, ga, RE, RF, RG)
	a = m.M
	br = 0
	bs = L
	goto U
lf:
	vK = 0
	vL = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if vK <= vL {
		wv = vL
		goto lg
	}
	wx = vK
	goto dZ
lJ:
	lv = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	vM = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < vM {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = vM + 1
lM:
	vN = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < vN {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = vN + 1
lN:
	vO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < vO {
		goto em
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = vP
	if vP != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
em:
	gc = lv
	vQ = b + 696
	lx = lw
	vR = 2
	goto lK
lL:
	vV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Rd = m.G21
	if vV == Rd {
		goto lO
	}
	Re = m.G20
	if vV != Re {
		goto lP
	}
	vW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if vW != 2 {
		gd = vW
		goto en
	}
	vX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	io = *(*int32)(unsafe.Add(a, uint32(vX)))
	vY = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < vY {
		vZ = vX
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = vY + 1
	Rf = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	vZ = Rf
lQ:
	lz = *(*int32)(unsafe.Add(a, uint32(vZ)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if v0 <= 1073741823 {
		v6 = v0
		lC = lz
		v7 = io
		goto eo
	}
	ge = lz
	gf = io
ep:
	v8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < v8 {
		ba = ge
		dM = gf
		goto W
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = v9
	if v9 == 0 {
		wf = ap
		wg = ge
		wh = gf
		goto eq
	}
	ba = ge
	dM = gf
W:
	wi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < wi {
		goto er
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = wj
	if wj != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
er:
	Rq = m.G31
	if ba == Rq {
		goto es
	}
	Rr = m.G30
	if ba == Rr {
		goto es
	}
	Rs = m.G5
	if ba != Rs {
		goto lR
	}
es:
	Rt = m.G31
	wm = base.B2i32(ba == Rt)
lS:
	Ru = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn7932(m, Ru)
	a = m.M
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = lE
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn7932(m, Rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lE
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn7932(m, Rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lE
	if wm != 0 {
		br = ba
		bs = dM
		goto U
	}
	bc = ba
	bd = dM
	goto d1
X:
	ws = 0
	ir = ap
	is = iq
	it = ws
	iu = ws
	goto a9
et:
	wo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wo {
		goto eu
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = wp
	if wp != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eu:
	lF = 0
	RA = Fn8220(m)
	a = m.M
	if RA == lF {
		goto lT
	}
	lG = lF
	lH = 0
	lI = ci
	goto el
eq:
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
	ba = wg
	dM = wh
	goto W
lP:
	a9 = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	if a9 == 0 {
		iq = ly
		goto X
	}
	wa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < wa {
		goto ev
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = wb
	if wb != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ev:
	Rn = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(Rn)+112))
	ci = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	if ci != 0 {
		goto lU
	}
	wn = 0
	goto et
eo:
	*(*int32)(unsafe.Add(a, uint32(lC))) = v6 + 1
	ge = lC
	gf = v7
	goto ep
lV:
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	v4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < v4 {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = v4 + 1
lW:
	lB = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	v5 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741824 <= v5 {
		ge = lB
		gf = ip
		goto ep
	}
	v6 = v5
	lC = lB
	v7 = ip
	goto eo
en:
	if gd < 3 {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 2
	Rg = m.G1
	Rh = m.G25
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	Rj = m.Env.PyErr_Format(m, Ri, Rg+98363, b+384)
	a = m.M
	iq = ly
	goto X
lO:
	v1 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if v1 == 2 {
		goto lV
	}
	gd = v1
	goto en
lX:
	lA = 0
	if gd < lA {
		iq = lA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	v2 = m.G1
	if gd == 1 {
		goto lY
	}
	v3 = 24710
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = v2 + v3
	Rk = m.G25
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	Rm = m.Env.PyErr_Format(m, Rl, v2+49421, b+400)
	a = m.M
	iq = lA
	goto X
lY:
	v3 = 98896
	goto lZ
lU:
	gg = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	if gg == 0 {
		wn = 1
		goto et
	}
	wc = 0
	Ro = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	Rp = Fn8223(m, Ro, 2)
	a = m.M
	if !(wc <= Rp) {
		ir = wc
		is = a9
		it = gg
		iu = ci
		goto a9
	}
	wd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wd {
		ba = gg
		dM = ci
		goto W
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = we
	if we != 0 {
		ba = gg
		dM = ci
		goto W
	}
	wf = a9
	wg = gg
	wh = ci
	goto eq
l0:
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn8225(m, ga, Rx, Ry, Rz)
	a = m.M
	eN = wk
	eO = z
	eP = 2554
	eQ = ba
	eR = dM
	goto s
lR:
	wk = 0
	wl = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if wl < wk {
		goto l0
	}
	wm = wl
	goto lS
lT:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = wn
	wq = m.G1
	if ci != 0 {
		goto l1
	}
	wr = 24710
l2:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = wq + wr
	RB = m.G25
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	RD = m.Env.PyErr_Format(m, RC, wq+49421, b+416)
	a = m.M
	lG = lF
	lH = 0
	lI = ci
	goto el
l1:
	wr = 98896
	goto l2
lI:
	RJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	RK = m.G17
	if RJ != RK {
		goto l3
	}
	RL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if RL != 1 {
		goto l4
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	lK = gh & 32
	wy = int32(uint32(gh)>>2) & 7
	if wy == 1 {
		goto l5
	}
	if wy != 2 {
		goto l6
	}
	if lK == 0 {
		goto l7
	}
	if gh&64 != 0 {
		goto l8
	}
	wz = 28
l9:
	RM = int32(*(*uint16)(unsafe.Add(a, uint32(ad+wz))))
	gi = RM
Y:
	if gi == 39 {
		wD = 2
		goto ma
	}
l4:
	wD = 3
ma:
	ix = base.B2i32(2 == wD)
	goto a5
l3:
	wE = 0
	RU = m.Env.PyObject_RichCompare(m, ad, ww, int32(2))
	a = m.M
	wF = Fn8148(m, RU)
	a = m.M
	if wE <= wF {
		ix = wF
		goto a5
	}
	zM = l
	zN = 2542
	zO = ad
	zP = L
	zQ = wE
	zR = p
	zS = o
	zT = c
	zU = z
	goto cR
l6:
	if lK == 0 {
		goto mb
	}
	if gh&64 != 0 {
		goto mc
	}
	wB = 28
md:
	wC = ad + wB
me:
	RT = *(*int32)(unsafe.Add(a, uint32(wC)))
	gi = RT
	goto Y
l7:
	RQ = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	RR = int32(*(*uint16)(unsafe.Add(a, uint32(RQ))))
	gi = RR
	goto Y
l5:
	if lK == 0 {
		goto mf
	}
	if gh&64 != 0 {
		goto mg
	}
	wA = 28
mh:
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(ad+wA))))
	gi = RN
	goto Y
l8:
	wz = 20
	goto l9
mf:
	RO = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(RO))))
	gi = RP
	goto Y
mg:
	wA = 20
	goto mh
mb:
	RS = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	wC = RS
	goto me
mc:
	wB = 20
	goto md
lA:
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	wJ = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < wJ {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(lM))) = wJ + 1
mi:
	wK = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < wK {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = wK + 1
mj:
	wL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < wL {
		goto ew
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = wM
	if wM != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ew:
	wN = 2
	lN = lM
	gj = lL
	wO = b + 696
	goto lB
ef:
	m.Env.X_Py_Dealloc(m, xc)
	a = m.M
	aO = xd
	bF = xe
	goto V
mk:
	w7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w7 {
		goto ex
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w8
	if w8 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ex:
	R9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(R9)+112))
	dN = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	if dN != 0 {
		goto ml
	}
	zm = 0
	goto d2
ey:
	iF = 2545
	iG = S
	iH = 0
	goto a4
lD:
	bb = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if bb != 0 {
		goto mk
	}
	goto ey
ed:
	*(*int32)(unsafe.Add(a, uint32(lR))) = w3 + 1
	gl = lR
	gm = w4
	goto ee
mm:
	iz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	w1 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < w1 {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = w1 + 1
mn:
	lQ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	w2 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741824 <= w2 {
		gl = lQ
		gm = iz
		goto ee
	}
	w3 = w2
	lR = lQ
	w4 = iz
	goto ed
ec:
	if gk < 3 {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2
	R2 = m.G1
	R3 = m.G25
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	R5 = m.Env.PyErr_Format(m, R4, R2+98363, b+432)
	a = m.M
	goto ey
lC:
	wX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if wX == 2 {
		goto mm
	}
	gk = wX
	goto ec
mo:
	lP = 0
	wY = 2545
	if gk < lP {
		iF = wY
		iG = S
		iH = lP
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gk
	wZ = m.G1
	if gk == 1 {
		goto mp
	}
	w0 = 24710
mq:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = wZ + w0
	R6 = m.G25
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)))
	R8 = m.Env.PyErr_Format(m, R7, wZ+49421, b+448)
	a = m.M
	iF = wY
	iG = S
	iH = lP
	goto a4
mp:
	w0 = 98896
	goto mq
ml:
	gn = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	if gn == 0 {
		zm = 1
		goto d2
	}
	w9 = 0
	Sa = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	Sb = Fn8223(m, Sa, 2)
	a = m.M
	if !(w9 <= Sb) {
		lT = 0
		cK = l
		bw = bb
		cL = lT
		cM = 2545
		cN = L
		cO = dN
		cP = gn
		cQ = lT
		cR = lT
		cS = w9
		cT = p
		cU = o
		cV = c
		cW = z
		goto f
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < xa {
		aO = gn
		bF = dN
		goto V
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = xb
	if xb != 0 {
		aO = gn
		bF = dN
		goto V
	}
	xc = bb
	xd = gn
	xe = dN
	goto ef
lH:
	Sh = m.G5
	if ae != Sh {
		goto mr
	}
	iB = 0
	goto a8
ei:
	eN = xl
	eO = z
	eP = 2546
	eQ = aO
	eR = bF
	goto s
lF:
	xh = 0
	xi = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if xi < xh {
		xl = xh
		goto ei
	}
	xj = xi
	goto lG
mr:
	Si = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Sj = m.G17
	if Si != Sj {
		goto ms
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if Sk != 1 {
		goto mt
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	lU = gp & 32
	xm = int32(uint32(gp)>>2) & 7
	if xm == 1 {
		goto mu
	}
	if xm != 2 {
		goto mv
	}
	if lU == 0 {
		goto mw
	}
	if gp&64 != 0 {
		goto mx
	}
	xn = 28
my:
	Sl = int32(*(*uint16)(unsafe.Add(a, uint32(ae+xn))))
	gq = Sl
Z:
	if gq == 39 {
		xr = 2
		goto mz
	}
mt:
	xr = 3
mz:
	iB = base.B2i32(2 == xr)
	goto a8
ms:
	xs = 0
	St = m.Env.PyObject_RichCompare(m, ae, xk, int32(2))
	a = m.M
	xt = Fn8148(m, St)
	a = m.M
	if xs <= xt {
		iB = xt
		goto a8
	}
	oo = l
	op = 2546
	oq = ae
	or = bF
	os = xs
	ot = aO
	ou = p
	ov = o
	ow = c
	ox = z
	goto aC
mv:
	if lU == 0 {
		goto mA
	}
	if gp&64 != 0 {
		goto mB
	}
	xp = 28
mC:
	xq = ae + xp
mD:
	Ss = *(*int32)(unsafe.Add(a, uint32(xq)))
	gq = Ss
	goto Z
mw:
	Sp = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	Sq = int32(*(*uint16)(unsafe.Add(a, uint32(Sp))))
	gq = Sq
	goto Z
mu:
	if lU == 0 {
		goto mE
	}
	if gp&64 != 0 {
		goto mF
	}
	xo = 28
mG:
	Sm = int32(*(*uint8)(unsafe.Add(a, uint32(ae+xo))))
	gq = Sm
	goto Z
mx:
	xn = 20
	goto my
mE:
	Sn = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	So = int32(*(*uint8)(unsafe.Add(a, uint32(Sn))))
	gq = So
	goto Z
mF:
	xo = 20
	goto mG
mA:
	Sr = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	xq = Sr
	goto mD
mB:
	xp = 20
	goto mC
li:
	SC = m.Env.PyObject_GetAttr(m, c, xB)
	a = m.M
	ck = SC
	goto lj
lk:
	SD = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[272])))
	cl = Fn7955(m, SE)
	a = m.M
	if cl != 0 {
		goto mH
	}
	xD = 0
	lY = 2557
	lZ = xD
	l1 = xD
ez:
	l2 = 0
	zf = l2
	zg = lY
	zh = ck
	zi = lZ
	zj = l1
	zk = l2
	zl = l2
	goto d4
mI:
	xS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < xS {
		goto eA
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = xT
	if xT != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eA:
	xU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < xU {
		goto eB
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xV
	if xV != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
eB:
	xW = 0
	SO = Fn8211(m, c, o)
	a = m.M
	if SO != -1 {
		goto mJ
	}
	eN = xW
	eO = z
	eP = 2559
	eQ = bc
	eR = bd
	goto s
mH:
	SF = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[274])))
	SG = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	xF = *(*int32)(unsafe.Add(a, uint32(SG)+72))
	if xF == 0 {
		goto mK
	}
	SH = m.T0[xF].(func(*base.Module, int32, int32) int32)(m, cl, xE)
	a = m.M
	bG = SH
mL:
	if bG != 0 {
		goto mM
	}
	KI = l
	KJ = cl
	KK = 2557
	KL = bd
	KM = ck
	KN = 0
	KO = bc
	KP = p
	KQ = o
	KR = c
	KS = z
	goto bG
mK:
	SI = m.Env.PyObject_GetAttr(m, cl, xE)
	a = m.M
	bG = SI
	goto mL
mM:
	xG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xG {
		goto eC
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xH
	if xH != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eC:
	SJ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	SK = m.G43
	if SJ == SK {
		goto mN
	}
	xM = -2147483647
	gr = bG
	lX = 0
	xN = b + 700
mO:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lX
	SL = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = SM
	eK = Fn7958(m, gr, xN, xM)
	a = m.M
	Fn7932(m, lX)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < xO {
		goto eD
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = xP
	if xP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
eD:
	xQ = 2557
	xR = 0
	if eK != 0 {
		goto mP
	}
	lY = xQ
	lZ = xR
	l1 = 0
	goto ez
mN:
	lV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	xI = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < xI {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(lW))) = xI + 1
mQ:
	xJ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < xJ {
		goto mR
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = xJ + 1
mR:
	xK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < xK {
		goto eE
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = xL
	if xL != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eE:
	xM = 2
	gr = lV
	lX = lW
	xN = b + 696
	goto mO
mP:
	SN = Fn8211(m, ck, eK)
	a = m.M
	if SN != -1 {
		goto mI
	}
	lY = xQ
	lZ = xR
	l1 = eK
	goto ez
mJ:
	xX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	SP = m.G20
	if xX == SP {
		goto mS
	}
	SQ = m.G21
	if xX != SQ {
		goto mT
	}
mS:
	xY = 0
	xZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < xZ {
		l8 = xY
		aQ = o
		iE = xY
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = xZ + 1
	x0 = 0
	l8 = x0
	aQ = o
	iE = x0
	goto a7
mT:
	iC = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if iC == 0 {
		eN = xW
		eO = z
		eP = 2560
		eQ = bc
		eR = bd
		goto s
	}
	SR = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(SR)+112))
	if x1 != 0 {
		l8 = -1
		aQ = iC
		iE = x1
		goto a7
	}
	yn = 2560
	yo = bd
	yp = iC
	yq = 0
	yr = z
	ys = bc
	goto d8
lx:
	SU = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[272])))
	x2 = 2568
	l3 = 0
	SW = m.G5
	cm = Fn7955(m, SV)
	a = m.M
	if cm == l3 {
		yl = l3
		ym = SW
		goto eF
	}
	SX = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[274])))
	SY = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(SY)+72))
	if x4 == 0 {
		goto mU
	}
	SZ = m.T0[x4].(func(*base.Module, int32, int32) int32)(m, cm, x3)
	a = m.M
	bI = SZ
mV:
	S1 = m.G5
	if bI != 0 {
		goto mW
	}
	x5 = 0
	cX = b
	cY = c
	cZ = l
	c0 = x5
	c1 = x2
	c2 = bs
	c3 = cm
	c4 = bH
	c5 = x5
	c6 = l3
	c7 = br
	c8 = p
	c9 = o
	da = c
	db = S1
	goto j
eF:
	yn = x2
	yo = bs
	yp = bH
	yq = yl
	yr = ym
	ys = br
	goto d8
mU:
	S0 = m.Env.PyObject_GetAttr(m, cm, x3)
	a = m.M
	bI = S0
	goto mV
mW:
	x6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < x6 {
		goto eG
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = x7
	if x7 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
eG:
	S2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	S3 = m.G43
	if S2 == S3 {
		goto mX
	}
	yc = -2147483647
	l6 = 0
	gs = bI
	yd = b + 700
mY:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = l6
	S4 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = S5
	eL = Fn7958(m, gs, yd, yc)
	a = m.M
	Fn7932(m, l6)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ye {
		goto eH
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = yf
	if yf != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
eH:
	S6 = m.G5
	if eL != 0 {
		goto mZ
	}
	yl = 0
	ym = S6
	goto eF
mX:
	l4 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	x8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < x8 {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = x8 + 1
m0:
	x9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < x9 {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = x9 + 1
m1:
	ya = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ya {
		goto eI
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yb
	if yb != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eI:
	yc = 2
	l6 = l5
	gs = l4
	yd = b + 696
	goto mY
mZ:
	S7 = Fn8211(m, bH, eL)
	a = m.M
	S8 = m.G5
	if S7 == -1 {
		iD = 0
		ay = b
		az = c
		aA = l
		aB = iD
		aC = 2568
		aD = eL
		aE = bs
		aF = iD
		aG = bH
		aH = iD
		aI = iD
		aJ = br
		aK = p
		aL = o
		aM = c
		aN = S8
		goto c
	}
	yg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yg {
		goto eJ
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yh
	if yh != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eJ:
	yi = *(*int32)(unsafe.Add(a, uint32(eL)))
	S9 = m.G5
	if !(yi <= 1073741823) {
		I = l
		d = S9
		y = 0
		h = p
		g = c
		i = o
		j = br
		aq = bs
		goto m
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = yj
	yk = m.G5
	l7 = 0
	if yj == l7 {
		y7 = l
		y8 = yk
		y9 = eL
		za = l7
		zb = c
		zc = br
		zd = bs
		goto d5
	}
	I = l
	d = yk
	y = l7
	h = p
	g = c
	i = o
	j = br
	aq = bs
	goto m
t:
	y4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y4 {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y4 + 1
m2:
	y5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if y5 <= 1073741823 {
		goto m3
	}
	I = p
	d = z
	y = dR
	h = p
	g = dS
	i = o
	j = bc
	aq = bd
	goto m
eK:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	dR = y2
	dS = y3
	goto t
m4:
	yR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+56))
	if yS == 0 {
		goto m5
	}
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+8))
	if yT != 0 {
		goto m6
	}
m5:
	Tm = *(*int32)(unsafe.Add(a, uint32(yR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = Tm
	Tn = m.G1
	To = m.G10
	Tp = *(*int32)(unsafe.Add(a, uint32(To)))
	Tq = m.Env.PyErr_Format(m, Tp, Tn+11081, b+368)
	a = m.M
	me = 2562
	mf = dQ
	mg = 0
	goto a6
m7:
	yI = 0
	dQ = m.Env.PyList_New(m, yI)
	a = m.M
	if dQ != 0 {
		goto m4
	}
	yJ = 2562
	yK = yI
	goto lv
T:
	yz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if yz <= 1073741823 {
		goto m8
	}
	dR = eM
	dS = c
	goto t
lp:
	yx = m.T0[iE].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	if yx != 0 {
		yB = dO
		af = yx
		goto lr
	}
	yy = m.Env.PyErr_Occurred(m)
	a = m.M
	if yy == 0 {
		goto T
	}
	Td = m.G22
	Te = *(*int32)(unsafe.Add(a, uint32(Td)))
	Tf = Fn7990(m, yy, Te)
	a = m.M
	if Tf != 0 {
		goto m9
	}
	md = 0
	yM = md
	yN = 2560
	yO = md
	yP = md
	yQ = eM
	goto lw
d6:
	*(*int32)(unsafe.Add(a, uint32(mb))) = yw + 1
	mc = mb
	goto d7
lq:
	if yt <= dO {
		goto T
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aQ+16+dO<<2)))
	yv = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < yv {
		mc = ma
		goto d7
	}
	yw = yv
	mb = ma
	goto d6
m9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
m8:
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = yA
	if yA != 0 {
		dR = eM
		dS = c
		goto t
	}
	y2 = eM
	y3 = c
	goto eK
ls:
	Tj = m.Env.PyObject_GetAttr(m, af, yC)
	a = m.M
	dP = Tj
	goto lt
lu:
	yE = 0
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[300])))
	yF = Fn8147(m, dP, Tl)
	a = m.M
	if !(yE <= yF) {
		me = 2561
		mf = dP
		mg = yE
		goto a6
	}
	yG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < yG {
		goto eL
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = yH
	if yH != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eL:
	if yF == 0 {
		dO = yB
		eM = af
		goto lo
	}
	goto m7
m6:
	yU = 0
	Tr = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[301])))
	Tt = m.T0[yT].(func(*base.Module, int32, int32, int32) int32)(m, af, Ts, dQ)
	a = m.M
	if !(yU <= Tt) {
		me = 2562
		mf = dQ
		mg = yU
		goto a6
	}
	yV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < yV {
		goto eM
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = yW
	if yW != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eM:
	yX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < yX {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = yX + 1
na:
	yY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yY {
		goto eN
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yZ
	if yZ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eN:
	y0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if !(y0 <= 1073741823) {
		dR = af
		dS = af
		goto t
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y1
	if y1 != 0 {
		dR = af
		dS = af
		goto t
	}
	y2 = af
	y3 = af
	goto eK
m3:
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y6
	if y6 == 0 {
		y7 = p
		y8 = z
		y9 = l
		za = dR
		zb = dS
		zc = bc
		zd = bd
		goto d5
	}
	I = p
	d = z
	y = dR
	h = p
	g = dS
	i = o
	j = bc
	aq = bd
	goto m
lm:
	zq = 98896
	goto ln
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = zs
	zw = m.G1
	if cg != 0 {
		goto nb
	}
	zx = 24710
nc:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = zw + zx
	TA = m.G25
	TB = *(*int32)(unsafe.Add(a, uint32(TA)))
	TC = m.Env.PyErr_Format(m, TB, zw+49421, b+512)
	a = m.M
	TD = m.G5
	iJ = 0
	aR = b
	aS = c
	aT = l
	aU = zv
	aV = L
	aW = cg
	aX = mj
	aY = iJ
	aZ = iJ
	a0 = iJ
	a1 = iJ
	a2 = c
	a3 = TD
	goto d
nb:
	zx = 98896
	goto nc
cM:
	f = AS
	e = AR
	goto aW
cN:
	m.Env.X_Py_Dealloc(m, AQ)
	a = m.M
	AR = AO
	AS = AP
	goto cM
cJ:
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[267])))
	cn = Fn7955(m, T1)
	a = m.M
	if cn == 0 {
		goto bX
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	T3 = m.G43
	if T2 == T3 {
		goto nd
	}
	Ai = -2147483647
	mt = 0
	gw = cn
	Aj = b + 700
ne:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mt
	ar = Fn7958(m, gw, Aj, Ai)
	a = m.M
	Fn7932(m, mt)
	a = m.M
	Ak = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < Ak {
		goto eO
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = Al
	if Al != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
eO:
	if ar == 0 {
		goto bX
	}
	Am = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	T4 = m.G21
	if Am == T4 {
		goto nf
	}
	T5 = m.G20
	if Am != T5 {
		goto ng
	}
	An = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if An != 2 {
		gx = An
		goto eP
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Ap = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < Ap {
		Aq = Ao
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = Ap + 1
	T6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Aq = T6
nh:
	mu = *(*int32)(unsafe.Add(a, uint32(Aq)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(mu)))
	if Ar <= 1073741823 {
		Ay = iM
		Az = Ar
		mx = mu
		goto eQ
	}
	gy = iM
	gz = mu
eR:
	AA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < AA {
		dV = gy
		dW = gz
		goto aa
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = AB
	if AB == 0 {
		AH = gy
		AI = ar
		AJ = gz
		goto eS
	}
	dV = gy
	dW = gz
aa:
	AK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AK {
		goto eT
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = AL
	if AL != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
eT:
	AM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < AM {
		f = dV
		e = dW
		goto aW
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = AN
	if AN != 0 {
		f = dV
		e = dW
		goto aW
	}
	AO = dW
	AP = dV
	AQ = I
	goto cN
it:
	TJ = m.G5
	if ag != TJ {
		goto ni
	}
	iL = 0
	goto aV
cK:
	JI = zZ
	JJ = 2571
	goto bV
ir:
	zV = 0
	zW = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if zW < zV {
		zZ = zV
		goto cK
	}
	zX = zW
	goto is
ni:
	TK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	TL = m.G17
	if TK != TL {
		goto nj
	}
	TM = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if TM != 1 {
		goto nk
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	mq = gu & 32
	z0 = int32(uint32(gu)>>2) & 7
	if z0 == 1 {
		goto nl
	}
	if z0 != 2 {
		goto nm
	}
	if mq == 0 {
		goto nn
	}
	if gu&64 != 0 {
		goto no
	}
	z1 = 28
np:
	TN = int32(*(*uint16)(unsafe.Add(a, uint32(ag+z1))))
	gv = TN
ab:
	if gv == 39 {
		z5 = 2
		goto nq
	}
nk:
	z5 = 3
nq:
	iL = base.B2i32(2 == z5)
	goto aV
nj:
	z6 = 0
	TV = m.Env.PyObject_RichCompare(m, ag, zY, int32(2))
	a = m.M
	z7 = Fn8148(m, TV)
	a = m.M
	if z6 <= z7 {
		iL = z7
		goto aV
	}
	JD = I
	JE = z6
	JF = 2571
	JG = ag
	JH = aq
	goto bW
nm:
	if mq == 0 {
		goto nr
	}
	if gu&64 != 0 {
		goto ns
	}
	z3 = 28
nt:
	z4 = ag + z3
nu:
	TU = *(*int32)(unsafe.Add(a, uint32(z4)))
	gv = TU
	goto ab
nn:
	TR = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	TS = int32(*(*uint16)(unsafe.Add(a, uint32(TR))))
	gv = TS
	goto ab
nl:
	if mq == 0 {
		goto nv
	}
	if gu&64 != 0 {
		goto nw
	}
	z2 = 28
nx:
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(ag+z2))))
	gv = TO
	goto ab
no:
	z1 = 20
	goto np
nv:
	TP = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(TP))))
	gv = TQ
	goto ab
nw:
	z2 = 20
	goto nx
nr:
	TT = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	z4 = TT
	goto nu
ns:
	z3 = 20
	goto nt
nd:
	mr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	Ae = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Ae {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = Ae + 1
ny:
	Af = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < Af {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = Af + 1
nz:
	Ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Ag {
		goto eU
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ah
	if Ah != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eU:
	Ai = 2
	mt = ms
	gw = mr
	Aj = b + 696
	goto ne
eS:
	m.Env.X_Py_Dealloc(m, AI)
	a = m.M
	dV = AH
	dW = AJ
	goto aa
nA:
	AC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < AC {
		goto eV
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = AD
	if AD != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
eV:
	Ue = *(*int32)(unsafe.Add(a, uint32(be)+4))
	my = *(*int32)(unsafe.Add(a, uint32(Ue)+112))
	dU = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	if dU != 0 {
		goto nB
	}
	Jx = 0
	goto bY
eW:
	n1 = 2574
	n2 = 0
	goto aH
ng:
	be = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	if be != 0 {
		goto nA
	}
	goto eW
eQ:
	*(*int32)(unsafe.Add(a, uint32(mx))) = Az + 1
	gy = Ay
	gz = mx
	goto eR
nC:
	iN = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	Aw = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < Aw {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = Aw + 1
nD:
	mw = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	Ax = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741824 <= Ax {
		gy = iN
		gz = mw
		goto eR
	}
	Ay = iN
	Az = Ax
	mx = mw
	goto eQ
eP:
	if gx < 3 {
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 2
	T7 = m.G1
	T8 = m.G25
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)))
	Ua = m.Env.PyErr_Format(m, T9, T7+98363, b+320)
	a = m.M
	goto eW
nf:
	As = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if As == 2 {
		goto nC
	}
	gx = As
	goto eP
nE:
	mv = 0
	At = 2574
	if gx < mv {
		n1 = At
		n2 = mv
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gx
	Au = m.G1
	if gx == 1 {
		goto nF
	}
	Av = 24710
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Au + Av
	Ub = m.G25
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)))
	Ud = m.Env.PyErr_Format(m, Uc, Au+49421, b+336)
	a = m.M
	n1 = At
	n2 = mv
	goto aH
nF:
	Av = 98896
	goto nG
nB:
	gA = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	if gA == 0 {
		Jx = 1
		goto bY
	}
	AE = 0
	Uf = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	Ug = Fn8223(m, Uf, 2)
	a = m.M
	if !(AE <= Ug) {
		cK = I
		bw = dU
		cL = be
		cM = 2574
		cN = aq
		cO = 0
		cP = gA
		cQ = AE
		cR = y
		cS = j
		cT = h
		cU = i
		cV = g
		cW = d
		goto f
	}
	AF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < AF {
		dV = dU
		dW = gA
		goto aa
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = AG
	if AG != 0 {
		dV = dU
		dW = gA
		goto aa
	}
	AH = dU
	AI = be
	AJ = gA
	goto eS
iv:
	Uk = m.Env.PyObject_GetAttr(m, c, AT)
	a = m.M
	bl = Uk
	goto iw
ix:
	AW = 0
	AX = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	if AW <= AX {
		AY = AX
		goto iy
	}
	Ju = AW
	Jv = 2575
	Jw = bl
	goto b0
ac:
	U7 = m.G31
	if e == U7 {
		goto eX
	}
	U8 = m.G30
	if e == U8 {
		goto eX
	}
	U9 = m.G5
	if e != U9 {
		goto nH
	}
eX:
	Va = m.G31
	BK = base.B2i32(e == Va)
nI:
	if BK != 0 {
		goto hl
	}
	Vb = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[273])))
	Vc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = *(*int32)(unsafe.Add(a, uint32(Vc)+72))
	if BM == 0 {
		goto nJ
	}
	Vd = m.T0[BM].(func(*base.Module, int32, int32) int32)(m, c, BL)
	a = m.M
	bK = Vd
nK:
	if bK != 0 {
		goto nL
	}
	hp = e
	hq = 2587
	goto o
cQ:
	Uv = m.G5
	Uw = m.G30
	Ux = m.G31
	A7 = base.B2i32(e == Ux) | (base.B2i32(e == Uw) | base.B2i32(e == Uv))
	if A7 != 1 {
		goto nM
	}
	Uy = m.G31
	Ba = base.B2i32(e == Uy)
nN:
	if Ba == 0 {
		goto nO
	}
	iO = 0
	ah = Fn8133(m, e, iO, iO)
	a = m.M
	if ah == iO {
		Bc = iO
		goto eY
	}
	Uz = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[277])))
	if ah != Bb {
		goto nP
	}
	iP = 0
bb:
	Bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Bl {
		goto eZ
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Bm
	if Bm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eZ:
	if iP == 0 {
		goto nQ
	}
nO:
	UN = Fn8211(m, g, f)
	a = m.M
	if UN != -1 {
		goto nR
	}
	hp = e
	hq = 2577
	goto o
iz:
	Us = m.Env.PyObject_GetAttr(m, c, A1)
	a = m.M
	dX = Us
	goto iA
iB:
	A5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < A5 {
		goto e0
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = A6
	if A6 != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
e0:
	if A4 == 0 {
		goto ac
	}
	goto cQ
nQ:
	US = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[273])))
	UT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(UT)+72))
	if Bq == 0 {
		goto nS
	}
	UU = m.T0[Bq].(func(*base.Module, int32, int32) int32)(m, c, Bp)
	a = m.M
	bt = UU
nT:
	if bt != 0 {
		goto nU
	}
	cF = 0
	cG = e
	cH = f
	cI = d
	cJ = 2582
	goto g
nP:
	UA = m.G5
	if ah != UA {
		goto nV
	}
	iP = 1
	goto bb
eY:
	cF = Bc
	cG = e
	cH = f
	cI = d
	cJ = 2576
	goto g
nM:
	A8 = 0
	A9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if A9 < A8 {
		Bc = A8
		goto eY
	}
	Ba = A9
	goto nN
nV:
	UB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	UC = m.G17
	if UB != UC {
		goto nW
	}
	UD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if UD != 1 {
		goto nX
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	mz = gB & 32
	Bd = int32(uint32(gB)>>2) & 7
	if Bd == 1 {
		goto nY
	}
	if Bd != 2 {
		goto nZ
	}
	if mz == 0 {
		goto n0
	}
	if gB&64 != 0 {
		goto n1
	}
	Be = 28
n2:
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(ah+Be))))
	gC = UE
ad:
	if gC == 39 {
		Bi = 2
		goto n3
	}
nX:
	Bi = 3
n3:
	iP = base.B2i32(3 == Bi)
	goto bb
nW:
	Bj = 0
	UM = m.Env.PyObject_RichCompare(m, ah, Bb, int32(3))
	a = m.M
	Bk = Fn8148(m, UM)
	a = m.M
	if Bj <= Bk {
		iP = Bk
		goto bb
	}
	Ju = Bj
	Jv = 2576
	Jw = ah
	goto b0
nZ:
	if mz == 0 {
		goto n4
	}
	if gB&64 != 0 {
		goto n5
	}
	Bg = 28
n6:
	Bh = ah + Bg
n7:
	UL = *(*int32)(unsafe.Add(a, uint32(Bh)))
	gC = UL
	goto ad
n0:
	UI = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	UJ = int32(*(*uint16)(unsafe.Add(a, uint32(UI))))
	gC = UJ
	goto ad
nY:
	if mz == 0 {
		goto n8
	}
	if gB&64 != 0 {
		goto n9
	}
	Bf = 28
oa:
	UF = int32(*(*uint8)(unsafe.Add(a, uint32(ah+Bf))))
	gC = UF
	goto ad
n1:
	Be = 20
	goto n2
n8:
	UG = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	UH = int32(*(*uint8)(unsafe.Add(a, uint32(UG))))
	gC = UH
	goto ad
n9:
	Bf = 20
	goto oa
n4:
	UK = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	Bh = UK
	goto n7
n5:
	Bg = 20
	goto n6
nR:
	UO = m.G5
	if d == UO {
		ea = e
		goto C
	}
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[302])))
	if UQ == 0 {
		goto b1
	}
	if A7 != 0 {
		UR = m.G31
		Jm = base.B2i32(e == UR)
		goto b2
	}
	Bn = 0
	Bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if Bn <= Bo {
		Jm = Bo
		goto b2
	}
	nP = Bn
	nQ = 2579
	goto aK
nS:
	UV = m.Env.PyObject_GetAttr(m, c, Bp)
	a = m.M
	bt = UV
	goto nT
nU:
	iQ = 2582
	mA = 0
	UW = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[272])))
	co = Fn7955(m, UX)
	a = m.M
	if co == mA {
		hi = iQ
		hj = bt
		hk = mA
		hl = y
		goto p
	}
	UY = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[274])))
	UZ = *(*int32)(unsafe.Add(a, uint32(co)+4))
	Bs = *(*int32)(unsafe.Add(a, uint32(UZ)+72))
	if Bs == 0 {
		goto ob
	}
	U0 = m.T0[Bs].(func(*base.Module, int32, int32) int32)(m, co, Br)
	a = m.M
	bJ = U0
oc:
	if bJ != 0 {
		goto od
	}
	I9 = co
	Ja = iQ
	Jb = bt
	Jc = 0
	Jd = mA
	Je = y
	goto b4
ob:
	U1 = m.Env.PyObject_GetAttr(m, co, Br)
	a = m.M
	bJ = U1
	goto oc
od:
	Bt = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Bt {
		goto e1
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Bu
	if Bu != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
e1:
	U2 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	U3 = m.G43
	if U2 == U3 {
		goto oe
	}
	Bz = -2147483647
	gD = bJ
	BA = b + 700
	mD = 0
of:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mD
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = U5
	eS = Fn7958(m, gD, BA, Bz)
	a = m.M
	Fn7932(m, mD)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < BB {
		goto e2
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = BC
	if BC != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
e2:
	BD = 0
	if eS != 0 {
		goto og
	}
	jt = iQ
	ju = bt
	jv = BD
	jw = 0
	jx = y
	goto D
oe:
	mB = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Bv = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < Bv {
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(mC))) = Bv + 1
oh:
	Bw = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Bw {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = Bw + 1
oi:
	Bx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Bx {
		goto e3
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = By
	if By != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
e3:
	Bz = 2
	gD = mB
	BA = b + 696
	mD = mC
	goto of
og:
	U6 = Fn8211(m, bt, eS)
	a = m.M
	if U6 == -1 {
		jt = iQ
		ju = bt
		jv = BD
		jw = eS
		jx = y
		goto D
	}
	BE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < BE {
		goto e4
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = BF
	if BF != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
e4:
	BG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < BG {
		goto ac
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = BH
	if BH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	goto ac
nH:
	BI = 0
	BJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if BI <= BJ {
		BK = BJ
		goto nI
	}
	cF = BI
	cG = e
	cH = f
	cI = d
	cJ = 2585
	goto g
nJ:
	Ve = m.Env.PyObject_GetAttr(m, c, BL)
	a = m.M
	bK = Ve
	goto nK
nL:
	Vf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[272])))
	cp = Fn7955(m, Vg)
	a = m.M
	if cp == 0 {
		goto b5
	}
	Vh = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[274])))
	Vi = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	BO = *(*int32)(unsafe.Add(a, uint32(Vi)+72))
	if BO == 0 {
		goto oj
	}
	Vj = m.T0[BO].(func(*base.Module, int32, int32) int32)(m, cp, BN)
	a = m.M
	bL = Vj
ok:
	if bL != 0 {
		goto ho
	}
	BP = e
	BQ = cp
	BR = 2587
	BS = f
	BT = bK
	BU = 0
	BV = y
	BW = j
	BX = h
	BY = i
	BZ = g
	B0 = d
	goto cs
oj:
	Vk = m.Env.PyObject_GetAttr(m, cp, BN)
	a = m.M
	bL = Vk
	goto ok
hp:
	mE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	B4 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < B4 {
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = B4 + 1
ol:
	B5 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < B5 {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = B5 + 1
om:
	B6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < B6 {
		goto e5
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = B7
	if B7 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e5:
	B8 = 2
	gE = mE
	mG = mF
	B9 = b + 696
	goto hq
hr:
	Cc = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Cc {
		goto e6
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Cd
	if Cd != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
e6:
	Ce = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < Ce {
		goto e7
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = Cf
	if Cf != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
e7:
	Cg = 0
	Vq = Fn8211(m, g, f)
	a = m.M
	if Vq == -1 {
		cF = Cg
		cG = e
		cH = f
		cI = d
		cJ = 2589
		goto g
	}
	Vr = m.G5
	if d != Vr {
		i4 = e
		i5 = f
		Q = y
		goto cn
	}
	Vs = m.G5
	iR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if iR == 0 {
		cF = Cg
		cG = e
		cH = f
		cI = Vs
		cJ = 2591
		goto g
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ch {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Ch + 1
on:
	*(*int32)(unsafe.Add(a, uint32(iR)+16)) = c
	Ci = *(*int32)(unsafe.Add(a, uint32(e)))
	Cj = m.G5
	if 1073741824 <= Ci {
		hn = e
		jC = f
		jD = y
		jE = g
		jF = Cj
		jG = h
		ho = iR
		jH = j
		jI = i
		goto B
	}
	nR = Ci
	jB = e
	nS = f
	nT = Cj
	nU = iR
	nV = y
	nW = h
	nX = g
	nY = i
	nZ = j
	goto aJ
hm:
	Ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Vu = m.G20
	if Ck == Vu {
		goto oo
	}
	Vv = m.G21
	if Ck != Vv {
		goto op
	}
oo:
	Cl = 0
	Cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Cm {
		mH = Cl
		as = f
		iT = Cl
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Cm + 1
	Cn = 0
	mH = Cn
	as = f
	iT = Cn
e8:
	dY = mH
	gF = y
oq:
	if iT != 0 {
		goto or
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Vy = m.G20
	Cp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if Vx != Vy {
		goto os
	}
	if Cp <= dY {
		goto ae
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(as)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(Vz+dY<<2)))
	Cq = *(*int32)(unsafe.Add(a, uint32(mI)))
	if Cq < 1073741824 {
		Cs = Cq
		mK = mI
		goto e9
	}
	mL = mI
fa:
	Cy = dY + 1
	cq = mL
ot:
	Fn7932(m, gF)
	a = m.M
	VG = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[295])))
	VH = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(VH)+72))
	if CA == 0 {
		goto ou
	}
	VI = m.T0[CA].(func(*base.Module, int32, int32) int32)(m, cq, Cz)
	a = m.M
	dZ = VI
ov:
	CB = 2595
	if dZ != 0 {
		goto ow
	}
	hi = CB
	hj = as
	hk = 0
	hl = cq
	goto p
op:
	iS = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if iS == 0 {
		hp = e
		hq = 2594
		goto o
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Co = *(*int32)(unsafe.Add(a, uint32(Vw)+112))
	if Co != 0 {
		mH = -1
		as = iS
		iT = Co
		goto e8
	}
	hi = 2594
	hj = iS
	hk = 0
	hl = y
	goto p
fb:
	VM = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[295])))
	VN = *(*int32)(unsafe.Add(a, uint32(at)+4))
	CJ = *(*int32)(unsafe.Add(a, uint32(VN)+72))
	if CJ == 0 {
		goto ox
	}
	VO = m.T0[CJ].(func(*base.Module, int32, int32) int32)(m, at, CI)
	a = m.M
	d0 = VO
oy:
	if d0 != 0 {
		goto oz
	}
	e6 = e
	e7 = f
	e8 = at
	e9 = 2597
	goto k
oA:
	CG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < CG {
		goto fc
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = CH
	if CH != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fc:
	at = cq
	goto fb
ae:
	Cv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Cv {
		goto fd
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Cw
	if Cw != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fd:
	if gF != 0 {
		at = gF
		goto fb
	}
	Cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = Cx + 15973
	VD = m.G27
	VE = *(*int32)(unsafe.Add(a, uint32(VD)))
	VF = m.Env.PyErr_Format(m, VE, Cx+11032, b+304)
	a = m.M
	e6 = e
	e7 = f
	e8 = 0
	e9 = 2597
	goto k
or:
	Ct = m.T0[iT].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	if Ct != 0 {
		Cy = dY
		cq = Ct
		goto ot
	}
	Cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cu == 0 {
		goto ae
	}
	VA = m.G22
	VB = *(*int32)(unsafe.Add(a, uint32(VA)))
	VC = Fn7990(m, Cu, VB)
	a = m.M
	if VC != 0 {
		goto oB
	}
	I6 = gF
	I7 = 2594
	I8 = as
	goto b6
e9:
	*(*int32)(unsafe.Add(a, uint32(mK))) = Cs + 1
	mL = mK
	goto fa
os:
	if Cp <= dY {
		goto ae
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(as+16+dY<<2)))
	Cr = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < Cr {
		mL = mJ
		goto fa
	}
	Cs = Cr
	mK = mJ
	goto e9
oB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
ou:
	VJ = m.Env.PyObject_GetAttr(m, cq, Cz)
	a = m.M
	dZ = VJ
	goto ov
ow:
	CC = 0
	VK = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[304])))
	CD = Fn8147(m, dZ, VL)
	a = m.M
	if !(CC <= CD) {
		jt = CB
		ju = as
		jv = CC
		jw = dZ
		jx = cq
		goto D
	}
	CE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CE {
		goto fe
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CF
	if CF != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fe:
	if CD == 0 {
		dY = Cy
		gF = cq
		goto oq
	}
	goto oA
ox:
	VP = m.Env.PyObject_GetAttr(m, at, CI)
	a = m.M
	d0 = VP
	goto oy
oz:
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[305])))
	iU = Fn8328(m, d0, VR)
	a = m.M
	if iU == 0 {
		I6 = at
		I7 = 2597
		I8 = d0
		goto b6
	}
	CK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CK {
		goto ff
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CL
	if CL != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ff:
	CM = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < CM {
		goto fg
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = CN
	if CN != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
fg:
	CO = 0
	VS = Fn8211(m, g, at)
	a = m.M
	if VS == -1 {
		s = CO
		t = e
		u = f
		v = at
		w = d
		x = 2598
		goto a
	}
	VT = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[306])))
	VU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(VU)+72))
	if CQ == 0 {
		goto oC
	}
	VV = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, at, CP)
	a = m.M
	cr = VV
oD:
	if cr != 0 {
		goto oE
	}
	s = CO
	t = e
	u = f
	v = at
	w = d
	x = 2599
	goto a
oC:
	VW = m.Env.PyObject_GetAttr(m, at, CP)
	a = m.M
	cr = VW
	goto oD
oE:
	VX = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[307])))
	VY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(VY)+76))
	if CS == 0 {
		goto oF
	}
	VZ = m.T0[CS].(func(*base.Module, int32, int32, int32) int32)(m, c, CR, cr)
	a = m.M
	CT = VZ
oG:
	CU = 0
	if CU <= CT {
		goto oH
	}
	I2 = at
	I3 = 2599
	I4 = cr
	I5 = CU
	goto b7
oF:
	V0 = m.Env.PyObject_SetAttr(m, c, CR, cr)
	a = m.M
	CT = V0
	goto oG
oH:
	CV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < CV {
		k = at
		goto aP
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = CW
	if CW != 0 {
		k = at
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	k = at
	goto aP
hn:
	V1 = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[277])))
	if ai != CX {
		goto oI
	}
	iV = 0
bc:
	C7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < C7 {
		goto fh
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = C8
	if C8 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
fh:
	if iV == 0 {
		goto oJ
	}
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[272])))
	cs = Fn7955(m, Wg)
	a = m.M
	if cs != 0 {
		goto oK
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2601
	goto a
oI:
	V2 = m.G5
	if ai == V2 {
		iV = 1
		goto bc
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	V4 = m.G17
	if V3 != V4 {
		goto oL
	}
	V5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if V5 != 1 {
		goto oM
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	mN = gG & 32
	CY = int32(uint32(gG)>>2) & 7
	if CY == 1 {
		goto oN
	}
	if CY != 2 {
		goto oO
	}
	if mN == 0 {
		goto oP
	}
	if gG&64 != 0 {
		goto oQ
	}
	CZ = 28
oR:
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+CZ))))
	gH = V6
af:
	if gH == 39 {
		C3 = 2
		goto oS
	}
oM:
	C3 = 3
oS:
	iV = base.B2i32(3 == C3)
	goto bc
oL:
	C4 = 0
	We = m.Env.PyObject_RichCompare(m, ai, CX, int32(3))
	a = m.M
	C5 = Fn8148(m, We)
	a = m.M
	if C4 <= C5 {
		iV = C5
		goto bc
	}
	C6 = 0
	bQ = b
	bR = c
	bS = e
	bT = C6
	bU = 2600
	bV = f
	bW = C4
	bX = ai
	bY = C6
	bZ = k
	b0 = j
	b1 = h
	b2 = i
	b3 = g
	b4 = d
	goto e
oO:
	if mN == 0 {
		goto oT
	}
	if gG&64 != 0 {
		goto oU
	}
	C1 = 28
oV:
	C2 = ai + C1
oW:
	Wd = *(*int32)(unsafe.Add(a, uint32(C2)))
	gH = Wd
	goto af
oP:
	Wa = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	Wb = int32(*(*uint16)(unsafe.Add(a, uint32(Wa))))
	gH = Wb
	goto af
oN:
	if mN == 0 {
		goto oX
	}
	if gG&64 != 0 {
		goto oY
	}
	C0 = 28
oZ:
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+C0))))
	gH = V7
	goto af
oQ:
	CZ = 20
	goto oR
oX:
	V8 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	V9 = int32(*(*uint8)(unsafe.Add(a, uint32(V8))))
	gH = V9
	goto af
oY:
	C0 = 20
	goto oZ
oT:
	Wc = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	C2 = Wc
	goto oW
oU:
	C1 = 20
	goto oV
oJ:
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[284])))
	eU = Fn7955(m, Wx)
	a = m.M
	if eU != 0 {
		goto o0
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2603
	goto a
oK:
	Wh = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[282])))
	Wi = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(Wi)+72))
	if Da == 0 {
		goto o1
	}
	Wj = m.T0[Da].(func(*base.Module, int32, int32) int32)(m, cs, C9)
	a = m.M
	bm = Wj
o2:
	if bm != 0 {
		goto o3
	}
	Db = 0
	fc = b
	fd = c
	fe = e
	ff = cs
	fg = 2601
	fh = f
	fi = Db
	fj = Db
	fk = k
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
o1:
	Wk = m.Env.PyObject_GetAttr(m, cs, C9)
	a = m.M
	bm = Wk
	goto o2
o3:
	Dc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < Dc {
		goto fi
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = Dd
	if Dd != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
fi:
	Wl = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[308])))
	De = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < De {
		goto o4
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = De + 1
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iW
	Df = 0
	Wm = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[276])))
	ct = m.Env.PyObject_VectorcallMethod(m, Wn, b+696, int32(-2147483646), Df)
	a = m.M
	Fn7932(m, iW)
	a = m.M
	if ct == 0 {
		e1 = e
		e2 = f
		e3 = 2602
		e4 = bm
		e5 = Df
		goto l
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Wo = m.G17
	if Dg == Wo {
		goto o5
	}
	Wp = m.G5
	if ct != Wp {
		Dh = m.G1
		Wq = *(*int32)(unsafe.Add(a, uint32(Dg)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = Dh + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = Wq
		Wr = m.G10
		Ws = *(*int32)(unsafe.Add(a, uint32(Wr)))
		Wt = m.Env.PyErr_Format(m, Ws, Dh+24481, b+288)
		a = m.M
		dc = b
		dd = c
		de = e
		df = ct
		dg = 2602
		dh = f
		di = bm
		dj = 0
		dk = k
		dl = j
		dm = h
		dn = i
		do = g
		dp = d
		goto h
	}
o5:
	Wu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Wv = m.G43
	if Wu == Wv {
		goto o6
	}
	mQ = 0
	Dm = b + 700
	Dn = -2147483647
	gI = bm
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ct
	gJ = Fn7958(m, gI, Dm, Dn)
	a = m.M
	Fn7932(m, mQ)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Do {
		goto fj
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Dp
	if Dp != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
fj:
	Dq = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Dq {
		goto fk
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Dr
	if Dr != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
fk:
	mR = 2601
	if gJ != 0 {
		goto o8
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
o6:
	mO = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Di = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Di {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = Di + 1
o9:
	Dj = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < Dj {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(mO))) = Dj + 1
pa:
	Dk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Dk {
		goto fl
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Dl
	if Dl != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fl:
	mQ = mP
	Dm = b + 696
	Dn = 2
	gI = mO
	goto o7
o8:
	iX = 0
	Fn8001(m, gJ, iX, iX)
	a = m.M
	Ds = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Ds {
		goto b8
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Dt
	if Dt != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	s = iX
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
o0:
	Du = 0
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[309])))
	eV = Fn7965(m, eU, Wz, Du)
	a = m.M
	if eV == 0 {
		I2 = k
		I3 = 2603
		I4 = eU
		I5 = Du
		goto b7
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Dv {
		goto fm
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = Dw
	if Dw != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
fm:
	WA = Fn8211(m, g, eV)
	a = m.M
	if WA == -1 {
		e1 = e
		e2 = f
		e3 = 2603
		e4 = eV
		e5 = 0
		goto l
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dx {
		goto fn
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Dy
	if Dy != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
fn:
	Dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+56))
	if DA == 0 {
		goto pb
	}
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+4))
	if DB != 0 {
		goto pc
	}
pb:
	WB = *(*int32)(unsafe.Add(a, uint32(Dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = WB
	WC = m.G1
	WD = m.G10
	WE = *(*int32)(unsafe.Add(a, uint32(WD)))
	WF = m.Env.PyErr_Format(m, WE, WC+67404, b+144)
	a = m.M
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2604
	goto a
pc:
	DC = 0
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[286])))
	N = m.T0[DB].(func(*base.Module, int32, int32) int32)(m, e, WH)
	a = m.M
	if N == 0 {
		s = DC
		t = e
		u = f
		v = k
		w = d
		x = 2604
		goto a
	}
	DD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < DD {
		goto fo
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = DE
	if DE != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
fo:
	WI = m.G31
	if N == WI {
		goto fp
	}
	WJ = m.G30
	if N == WJ {
		goto fp
	}
	WK = m.G5
	if N != WK {
		goto pd
	}
fp:
	WL = m.G31
	DG = base.B2i32(N == WL)
pe:
	if DG == 0 {
		bg = N
		au = f
		goto bd
	}
	mS = 0
	aj = Fn8133(m, N, mS, mS)
	a = m.M
	if aj == mS {
		goto fq
	}
	WM = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[277])))
	if aj != DH {
		goto pf
	}
	iY = 0
be:
	DQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < DQ {
		goto fr
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = DR
	if DR != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
fr:
	if iY == 0 {
		bg = N
		au = f
		goto bd
	}
	DS = 2606
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[296])))
	cu = Fn7955(m, W1)
	a = m.M
	if cu == 0 {
		nL = N
		nM = f
		nN = k
		nO = DS
		goto aL
	}
	W2 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	W3 = m.G43
	if W2 == W3 {
		goto pg
	}
	gM = cu
	mW = 0
	DX = -2147483647
	DY = b + 700
ph:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mW
	T = Fn7958(m, gM, DY, DX)
	a = m.M
	Fn7932(m, mW)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < DZ {
		goto fs
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = D0
	if D0 != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
fs:
	if T == 0 {
		e6 = N
		e7 = f
		e8 = k
		e9 = DS
		goto k
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	W4 = m.G21
	if D1 == W4 {
		goto pi
	}
	W5 = m.G20
	if D1 != W5 {
		goto pj
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if D2 != 2 {
		gN = D2
		goto ft
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(D3)))
	D4 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < D4 {
		D5 = D3
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = D4 + 1
	W6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	D5 = W6
pk:
	mX = *(*int32)(unsafe.Add(a, uint32(D5)+4))
	D6 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if D6 <= 1073741823 {
		Ed = D6
		m0 = mX
		Ee = iZ
		goto fu
	}
	gO = mX
	gP = iZ
fv:
	Ef = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ef {
		U = gO
		aP = gP
		goto ag
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Eg
	if Eg == 0 {
		Em = T
		En = gO
		Eo = gP
		goto fw
	}
	U = gO
	aP = gP
ag:
	Ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ep {
		goto fx
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Eq
	if Eq != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
fx:
	Er = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Er {
		goto fy
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Es
	if Es != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
fy:
	Xh = Fn8211(m, g, aP)
	a = m.M
	if Xh != -1 {
		goto pl
	}
	nK = 2607
	goto aM
pm:
	Fa = 0
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[309])))
	eX = Fn7965(m, eW, X2, Fa)
	a = m.M
	if eX != 0 {
		goto pn
	}
	e1 = bg
	e2 = au
	e3 = 2612
	e4 = eW
	e5 = Fa
	goto l
fz:
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[272])))
	cw = Fn7955(m, XL)
	a = m.M
	if cw != 0 {
		goto po
	}
	hg = 0
	hh = 2610
	goto q
bd:
	XI = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[284])))
	eW = Fn7955(m, XJ)
	a = m.M
	if eW != 0 {
		goto pm
	}
	s = DC
	t = bg
	u = au
	v = k
	w = d
	x = 2612
	goto a
pf:
	WN = m.G5
	if aj != WN {
		goto pp
	}
	iY = 1
	goto be
fq:
	e6 = N
	e7 = f
	e8 = k
	e9 = 2605
	goto k
pd:
	DF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if DF < 0 {
		goto fq
	}
	DG = DF
	goto pe
pp:
	WO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	WP = m.G17
	if WO != WP {
		goto pq
	}
	WQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if WQ != 1 {
		goto pr
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	mT = gK & 32
	DI = int32(uint32(gK)>>2) & 7
	if DI == 1 {
		goto ps
	}
	if DI != 2 {
		goto pt
	}
	if mT == 0 {
		goto pu
	}
	if gK&64 != 0 {
		goto pv
	}
	DJ = 28
pw:
	WR = int32(*(*uint16)(unsafe.Add(a, uint32(aj+DJ))))
	gL = WR
ah:
	if gL == 39 {
		DN = 2
		goto px
	}
pr:
	DN = 3
px:
	iY = base.B2i32(3 == DN)
	goto be
pq:
	DO = 0
	WZ = m.Env.PyObject_RichCompare(m, aj, DH, int32(3))
	a = m.M
	DP = Fn8148(m, WZ)
	a = m.M
	if DO <= DP {
		iY = DP
		goto be
	}
	aR = b
	aS = c
	aT = N
	aU = 2605
	aV = f
	aW = aj
	aX = DO
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
pt:
	if mT == 0 {
		goto py
	}
	if gK&64 != 0 {
		goto pz
	}
	DL = 28
pA:
	DM = aj + DL
pB:
	WY = *(*int32)(unsafe.Add(a, uint32(DM)))
	gL = WY
	goto ah
pu:
	WV = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	WW = int32(*(*uint16)(unsafe.Add(a, uint32(WV))))
	gL = WW
	goto ah
ps:
	if mT == 0 {
		goto pC
	}
	if gK&64 != 0 {
		goto pD
	}
	DK = 28
pE:
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(aj+DK))))
	gL = WS
	goto ah
pv:
	DJ = 20
	goto pw
pC:
	WT = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(WT))))
	gL = WU
	goto ah
pD:
	DK = 20
	goto pE
py:
	WX = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	DM = WX
	goto pB
pz:
	DL = 20
	goto pA
pg:
	mU = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	DT = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < DT {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = DT + 1
pF:
	DU = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < DU {
		goto pG
	}
	*(*int32)(unsafe.Add(a, uint32(mU))) = DU + 1
pG:
	DV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < DV {
		goto fA
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = DW
	if DW != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
fA:
	gM = mU
	mW = mV
	DX = 2
	DY = b + 696
	goto ph
fw:
	m.Env.X_Py_Dealloc(m, Em)
	a = m.M
	U = En
	aP = Eo
	goto ag
pH:
	Eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Eh {
		goto fB
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Ei
	if Ei != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
fB:
	Xe = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(Xe)+112))
	d1 = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if d1 != 0 {
		goto pI
	}
	IJ = 0
	goto cb
fC:
	e1 = N
	e2 = f
	e3 = 2606
	e4 = T
	e5 = 0
	goto l
pj:
	bf = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if bf != 0 {
		goto pH
	}
	goto fC
fu:
	*(*int32)(unsafe.Add(a, uint32(m0))) = Ed + 1
	gO = m0
	gP = Ee
	goto fv
pJ:
	i0 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Eb = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Eb {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = Eb + 1
pK:
	mZ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	Ec = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741824 <= Ec {
		gO = mZ
		gP = i0
		goto fv
	}
	Ed = Ec
	m0 = mZ
	Ee = i0
	goto fu
ft:
	if gN < 3 {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 2
	W7 = m.G1
	W8 = m.G25
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)))
	Xa = m.Env.PyErr_Format(m, W9, W7+98363, b+240)
	a = m.M
	goto fC
pi:
	D7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if D7 == 2 {
		goto pJ
	}
	gN = D7
	goto ft
pL:
	mY = 0
	D8 = 2606
	if gN < mY {
		e1 = N
		e2 = f
		e3 = D8
		e4 = T
		e5 = mY
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gN
	D9 = m.G1
	if gN == 1 {
		goto pM
	}
	Ea = 24710
pN:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = D9 + Ea
	Xb = m.G25
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)))
	Xd = m.Env.PyErr_Format(m, Xc, D9+49421, b+256)
	a = m.M
	e1 = N
	e2 = f
	e3 = D8
	e4 = T
	e5 = mY
	goto l
pM:
	Ea = 98896
	goto pN
pI:
	gQ = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if gQ == 0 {
		IJ = 1
		goto cb
	}
	Ej = 0
	Xf = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	Xg = Fn8223(m, Xf, 2)
	a = m.M
	if !(Ej <= Xg) {
		IC = N
		ID = f
		IE = d1
		IF = 2606
		IG = bf
		IH = Ej
		II = gQ
		goto cd
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ek {
		U = gQ
		aP = d1
		goto ag
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = El
	if El != 0 {
		U = gQ
		aP = d1
		goto ag
	}
	Em = bf
	En = gQ
	Eo = d1
	goto fw
pl:
	Xi = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[306])))
	Xj = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Eu = *(*int32)(unsafe.Add(a, uint32(Xj)+72))
	if Eu == 0 {
		goto pO
	}
	Xk = m.T0[Eu].(func(*base.Module, int32, int32) int32)(m, aP, Et)
	a = m.M
	cv = Xk
pP:
	if cv != 0 {
		goto pQ
	}
	nK = 2608
	goto aM
pO:
	Xl = m.Env.PyObject_GetAttr(m, aP, Et)
	a = m.M
	cv = Xl
	goto pP
pQ:
	Xm = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[310])))
	Xn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(Xn)+76))
	if Ew == 0 {
		goto pR
	}
	Xo = m.T0[Ew].(func(*base.Module, int32, int32, int32) int32)(m, c, Ev, cv)
	a = m.M
	Ex = Xo
pS:
	Ey = 0
	if Ey <= Ex {
		goto pT
	}
	IO = U
	IP = 2608
	IQ = aP
	IR = cv
	IS = Ey
	goto ca
pR:
	Xp = m.Env.PyObject_SetAttr(m, c, Ev, cv)
	a = m.M
	Ex = Xp
	goto pS
pT:
	Ez = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Ez {
		goto fD
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = EA
	if EA != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
fD:
	Xq = m.G31
	if U == Xq {
		goto fE
	}
	Xr = m.G30
	if U == Xr {
		goto fE
	}
	Xs = m.G5
	if U != Xs {
		goto pU
	}
fE:
	Xt = m.G31
	EC = base.B2i32(U == Xt)
pV:
	if EC == 0 {
		goto fz
	}
	m2 = 0
	ak = Fn8133(m, U, m2, m2)
	a = m.M
	if ak == m2 {
		goto fF
	}
	Xu = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[277])))
	if ak != ED {
		goto pW
	}
	i1 = 0
bf:
	EM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < EM {
		goto fG
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = EN
	if EN != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fG:
	if i1 != 0 {
		goto fz
	}
	bg = U
	au = aP
	goto bd
pW:
	Xv = m.G5
	if ak != Xv {
		goto pX
	}
	i1 = 1
	goto bf
fF:
	nK = 2609
	goto aM
pU:
	EB = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if EB < 0 {
		goto fF
	}
	EC = EB
	goto pV
pX:
	Xw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Xx = m.G17
	if Xw != Xx {
		goto pY
	}
	Xy = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if Xy != 1 {
		goto pZ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	m3 = gR & 32
	EE = int32(uint32(gR)>>2) & 7
	if EE == 1 {
		goto p0
	}
	if EE != 2 {
		goto p1
	}
	if m3 == 0 {
		goto p2
	}
	if gR&64 != 0 {
		goto p3
	}
	EF = 28
p4:
	Xz = int32(*(*uint16)(unsafe.Add(a, uint32(ak+EF))))
	gS = Xz
ai:
	if gS == 39 {
		EJ = 2
		goto p5
	}
pZ:
	EJ = 3
p5:
	i1 = base.B2i32(3 == EJ)
	goto bf
pY:
	EK = 0
	XH = m.Env.PyObject_RichCompare(m, ak, ED, int32(3))
	a = m.M
	EL = Fn8148(m, XH)
	a = m.M
	if EK <= EL {
		i1 = EL
		goto bf
	}
	aR = b
	aS = c
	aT = U
	aU = 2609
	aV = aP
	aW = ak
	aX = EK
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
p1:
	if m3 == 0 {
		goto p6
	}
	if gR&64 != 0 {
		goto p7
	}
	EH = 28
p8:
	EI = ak + EH
p9:
	XG = *(*int32)(unsafe.Add(a, uint32(EI)))
	gS = XG
	goto ai
p2:
	XD = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	XE = int32(*(*uint16)(unsafe.Add(a, uint32(XD))))
	gS = XE
	goto ai
p0:
	if m3 == 0 {
		goto qa
	}
	if gR&64 != 0 {
		goto qb
	}
	EG = 28
qc:
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(ak+EG))))
	gS = XA
	goto ai
p3:
	EF = 20
	goto p4
qa:
	XB = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	XC = int32(*(*uint8)(unsafe.Add(a, uint32(XB))))
	gS = XC
	goto ai
qb:
	EG = 20
	goto qc
p6:
	XF = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	EI = XF
	goto p9
p7:
	EH = 20
	goto p8
po:
	XM = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[282])))
	XN = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	EP = *(*int32)(unsafe.Add(a, uint32(XN)+72))
	if EP == 0 {
		goto qd
	}
	XO = m.T0[EP].(func(*base.Module, int32, int32) int32)(m, cw, EO)
	a = m.M
	bu = XO
qe:
	if bu != 0 {
		goto qf
	}
	EQ = 0
	fc = b
	fd = c
	fe = U
	ff = cw
	fg = 2610
	fh = aP
	fi = EQ
	fj = EQ
	fk = k
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
qd:
	XP = m.Env.PyObject_GetAttr(m, cw, EO)
	a = m.M
	bu = XP
	goto qe
qf:
	ER = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ER {
		goto fH
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ES
	if ES != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
fH:
	XQ = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[311])))
	ET = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ET {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = ET + 1
qg:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i2
	EU = 0
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[276])))
	cx = m.Env.PyObject_VectorcallMethod(m, XS, b+696, int32(-2147483646), EU)
	a = m.M
	Fn7932(m, i2)
	a = m.M
	if cx == 0 {
		EV = 0
		IA = EV
		IB = EV
		goto ce
	}
	EW = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	XT = m.G17
	if EW == XT {
		goto qh
	}
	XU = m.G5
	if cx != XU {
		EX = m.G1
		XV = *(*int32)(unsafe.Add(a, uint32(EW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = EX + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = XV
		XW = m.G10
		XX = *(*int32)(unsafe.Add(a, uint32(XW)))
		XY = m.Env.PyErr_Format(m, XX, EX+24481, b+224)
		a = m.M
		IA = cx
		IB = 0
		goto ce
	}
qh:
	XZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	X0 = m.G43
	if XZ == X0 {
		goto qi
	}
	E2 = -2147483647
	E3 = b + 700
	m6 = 0
	gT = bu
qj:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cx
	gU = Fn7958(m, gT, E3, E2)
	a = m.M
	Fn7932(m, m6)
	a = m.M
	E4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < E4 {
		goto fI
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = E5
	if E5 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
fI:
	E6 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < E6 {
		goto fJ
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = E7
	if E7 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
fJ:
	i3 = 2610
	if gU != 0 {
		goto qk
	}
	hg = 0
	hh = i3
	goto q
qi:
	m4 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	EY = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < EY {
		goto ql
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = EY + 1
ql:
	EZ = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < EZ {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(m4))) = EZ + 1
qm:
	E0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < E0 {
		goto fK
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = E1
	if E1 != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
fK:
	E2 = 2
	E3 = b + 696
	m6 = m5
	gT = m4
	goto qj
qk:
	gV = 0
	Fn8001(m, gU, gV, gV)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < E8 {
		hg = gV
		hh = i3
		goto q
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = E9
	if E9 != 0 {
		hg = gV
		hh = i3
		goto q
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	hg = gV
	hh = i3
	goto q
pn:
	Fb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Fb {
		goto fL
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Fc
	if Fc != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
fL:
	X3 = Fn8211(m, g, eX)
	a = m.M
	if X3 == -1 {
		m7 = 0
		IC = bg
		ID = au
		IE = m7
		IF = 2612
		IG = eX
		IH = m7
		II = m7
		goto cd
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Fd {
		goto fM
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Fe
	if Fe != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
fM:
	Ff = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+56))
	if Fg == 0 {
		goto qn
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+4))
	if Fh != 0 {
		goto qo
	}
qn:
	X4 = *(*int32)(unsafe.Add(a, uint32(Ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X4
	X5 = m.G1
	X6 = m.G10
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)))
	X8 = m.Env.PyErr_Format(m, X7, X5+67404, b+160)
	a = m.M
	nL = bg
	nM = au
	nN = k
	nO = 2613
	goto aL
qo:
	Fi = 0
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[286])))
	bn = m.T0[Fh].(func(*base.Module, int32, int32) int32)(m, bg, Ya)
	a = m.M
	if bn == 0 {
		s = Fi
		t = bg
		u = au
		v = k
		w = d
		x = 2613
		goto a
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fj {
		goto fN
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fk
	if Fk != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fN:
	Yb = m.G5
	if d == Yb {
		goto hc
	}
	i4 = bn
	i5 = au
	Q = k
	goto cn
he:
	m8 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	Fm = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < Fm {
		goto qp
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = Fm + 1
qp:
	Fn = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Fn {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(m8))) = Fn + 1
qq:
	Fo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Fo {
		goto fO
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Fp
	if Fp != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
fO:
	Fq = b + 696
	gW = m8
	na = m9
	Fr = 1
	goto hf
qr:
	s = J
	t = cD
	u = bM
	v = Q
	w = d
	x = 2625
	goto a
hh:
	Fv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= Fv {
		Fw = Fv
		goto hi
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2617
	goto a
i:
	Zj = Fn8211(m, J, bM)
	a = m.M
	if Zj != -1 {
		n = cD
		K = bM
		goto hg
	}
	goto qr
bg:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cD = nu
	bM = nv
	goto i
aj:
	Gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Gt {
		goto fP
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Gu
	if Gu != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
fP:
	if i8 == 0 {
		goto qs
	}
	YR = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[284])))
	eZ = Fn7955(m, YS)
	a = m.M
	if eZ != 0 {
		goto qt
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2621
	goto a
hj:
	Gq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Gq {
		goto qu
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Gq + 1
qu:
	Gr = *(*int32)(unsafe.Add(a, uint32(K)))
	if Gr <= 1073741823 {
		goto qv
	}
	H2 = J
	H3 = n
	H4 = J
	H5 = Q
	H6 = 0
	goto cl
hk:
	Fy = 2618
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[312])))
	eY = Fn7955(m, Yl)
	a = m.M
	if eY == 0 {
		nb = 0
		ji = nb
		jj = Fy
		jk = d2
		jl = nb
		jm = nb
		goto G
	}
	Fz = 0
	FA = m.Env.PySequence_Contains(m, eY, d2)
	a = m.M
	if !(Fz <= FA) {
		ji = eY
		jj = Fy
		jk = d2
		jl = Fz
		jm = 0
		goto G
	}
	FB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < FB {
		goto fQ
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = FC
	if FC != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
fQ:
	FD = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < FD {
		goto fR
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = FE
	if FE != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
fR:
	if FA != 1 {
		goto qw
	}
	FF = 2619
	Ym = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[313])))
	cz = Fn7955(m, Yn)
	a = m.M
	if cz == 0 {
		jh = FF
		goto H
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Yp = m.G43
	if Yo == Yp {
		goto qx
	}
	gX = cz
	FK = -2147483647
	ne = 0
	FL = Fu
qy:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ne
	V = Fn7958(m, gX, FL, FK)
	a = m.M
	Fn7932(m, ne)
	a = m.M
	FM = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < FM {
		goto fS
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = FN
	if FN != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
fS:
	if V == 0 {
		jh = FF
		goto H
	}
	FO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Yq = m.G21
	if FO == Yq {
		goto qz
	}
	Yr = m.G20
	if FO != Yr {
		goto qA
	}
	FP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if FP != 2 {
		gY = FP
		goto fT
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FR = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < FR {
		FS = FQ
		goto qB
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = FR + 1
	Ys = *(*int32)(unsafe.Add(a, uint32(V)+12))
	FS = Ys
qB:
	nf = *(*int32)(unsafe.Add(a, uint32(FS)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(nf)))
	if FT <= 1073741823 {
		F0 = FT
		ni = nf
		F1 = i6
		goto fU
	}
	gZ = nf
	g0 = i6
fV:
	F2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < F2 {
		d3 = gZ
		d4 = g0
		goto ak
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = F3
	if F3 == 0 {
		F9 = V
		Ga = gZ
		Gb = g0
		goto fW
	}
	d3 = gZ
	d4 = g0
ak:
	Gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Gc {
		goto fX
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gd
	if Gd != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
fX:
	Ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if Ge <= 1073741823 {
		goto qC
	}
	cD = d3
	bM = d4
	goto i
qw:
	Gg = 0
	al = Fn8133(m, n, Gg, Gg)
	a = m.M
	if al != 0 {
		goto qD
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2620
	goto a
qx:
	nc = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	FG = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < FG {
		goto qE
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = FG + 1
qE:
	FH = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < FH {
		goto qF
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = FH + 1
qF:
	FI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FI {
		goto fY
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = FJ
	if FJ != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
fY:
	gX = nc
	FK = 2
	ne = nd
	FL = b + 696
	goto qy
fW:
	m.Env.X_Py_Dealloc(m, F9)
	a = m.M
	d3 = Ga
	d4 = Gb
	goto ak
qG:
	F4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < F4 {
		goto fZ
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = F5
	if F5 != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
fZ:
	YA = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(YA)+112))
	cA = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	if cA != 0 {
		goto qH
	}
	Iu = 0
	goto cf
f0:
	jp = V
	jq = 2619
	jr = 0
	goto E
qA:
	bh = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if bh != 0 {
		goto qG
	}
	goto f0
fU:
	*(*int32)(unsafe.Add(a, uint32(ni))) = F0 + 1
	gZ = ni
	g0 = F1
	goto fV
qI:
	i7 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	FY = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < FY {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = FY + 1
qJ:
	nh = *(*int32)(unsafe.Add(a, uint32(V)+20))
	FZ = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741824 <= FZ {
		gZ = nh
		g0 = i7
		goto fV
	}
	F0 = FZ
	ni = nh
	F1 = i7
	goto fU
fT:
	if gY < 3 {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Yt = m.G1
	Yu = m.G25
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	Yw = m.Env.PyErr_Format(m, Yv, Yt+98363, b+32)
	a = m.M
	goto f0
qz:
	FU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if FU == 2 {
		goto qI
	}
	gY = FU
	goto fT
qK:
	ng = 0
	FV = 2619
	if gY < ng {
		jp = V
		jq = FV
		jr = ng
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gY
	FW = m.G1
	if gY == 1 {
		goto qL
	}
	FX = 24710
qM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FW + FX
	Yx = m.G25
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)))
	Yz = m.Env.PyErr_Format(m, Yy, FW+49421, b+48)
	a = m.M
	jp = V
	jq = FV
	jr = ng
	goto E
qL:
	FX = 98896
	goto qM
qH:
	g1 = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	if g1 == 0 {
		Iu = 1
		goto cf
	}
	F6 = 0
	YB = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	YC = Fn8223(m, YB, 2)
	a = m.M
	if !(F6 <= YC) {
		ji = F6
		jj = 2619
		jk = g1
		jl = cA
		jm = bh
		goto G
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < F7 {
		d3 = g1
		d4 = cA
		goto ak
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = F8
	if F8 != 0 {
		d3 = g1
		d4 = cA
		goto ak
	}
	F9 = bh
	Ga = g1
	Gb = cA
	goto fW
qC:
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Gf
	if Gf == 0 {
		nu = d3
		nv = d4
		goto bg
	}
	cD = d3
	bM = d4
	goto i
qD:
	YD = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[291])))
	if al == Gh {
		i8 = 1
		goto aj
	}
	YE = m.G5
	if al == YE {
		i8 = 0
		goto aj
	}
	YF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	YG = m.G17
	if YF != YG {
		goto qN
	}
	YH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if YH != 1 {
		goto qO
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	nk = g2 & 32
	Gi = int32(uint32(g2)>>2) & 7
	if Gi == 1 {
		goto qP
	}
	if Gi != 2 {
		goto qQ
	}
	if nk == 0 {
		goto qR
	}
	if g2&64 != 0 {
		goto qS
	}
	Gj = 28
qT:
	YI = int32(*(*uint16)(unsafe.Add(a, uint32(al+Gj))))
	g3 = YI
al:
	if g3 == 34 {
		Gn = 2
		goto qU
	}
qO:
	Gn = 3
qU:
	i8 = base.B2i32(2 == Gn)
	goto aj
qN:
	Go = 0
	YQ = m.Env.PyObject_RichCompare(m, al, Gh, int32(2))
	a = m.M
	Gp = Fn8148(m, YQ)
	a = m.M
	if Go <= Gp {
		i8 = Gp
		goto aj
	}
	dc = b
	dd = c
	de = n
	df = al
	dg = 2620
	dh = K
	di = Go
	dj = J
	dk = Q
	dl = j
	dm = h
	dn = i
	do = g
	dp = d
	goto h
qQ:
	if nk == 0 {
		goto qV
	}
	if g2&64 != 0 {
		goto qW
	}
	Gl = 28
qX:
	Gm = al + Gl
qY:
	YP = *(*int32)(unsafe.Add(a, uint32(Gm)))
	g3 = YP
	goto al
qR:
	YM = *(*int32)(unsafe.Add(a, uint32(al)+28))
	YN = int32(*(*uint16)(unsafe.Add(a, uint32(YM))))
	g3 = YN
	goto al
qP:
	if nk == 0 {
		goto qZ
	}
	if g2&64 != 0 {
		goto q0
	}
	Gk = 28
q1:
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(al+Gk))))
	g3 = YJ
	goto al
qS:
	Gj = 20
	goto qT
qZ:
	YK = *(*int32)(unsafe.Add(a, uint32(al)+28))
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(YK))))
	g3 = YL
	goto al
q0:
	Gk = 20
	goto q1
qV:
	YO = *(*int32)(unsafe.Add(a, uint32(al)+28))
	Gm = YO
	goto qY
qW:
	Gl = 20
	goto qX
qv:
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gs
	nl = 0
	if Gs == nl {
		HW = J
		HX = n
		HY = Q
		HZ = nl
		H0 = J
		H1 = K
		goto cm
	}
	bN = J
	bv = J
	bO = Q
	ax = n
	je = nl
	goto I
qs:
	GF = 2624
	Y2 = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[314])))
	cB = Fn7955(m, Y3)
	a = m.M
	if cB == 0 {
		jh = GF
		goto H
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	Y5 = m.G43
	if Y4 == Y5 {
		goto q2
	}
	GK = -2147483647
	g4 = cB
	no = 0
	GL = Fu
q3:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = no
	av = Fn7958(m, g4, GL, GK)
	a = m.M
	Fn7932(m, no)
	a = m.M
	GM = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < GM {
		goto f1
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = GN
	if GN != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
f1:
	if av == 0 {
		jh = GF
		goto H
	}
	GO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Y6 = m.G21
	if GO == Y6 {
		goto q4
	}
	Y7 = m.G20
	if GO != Y7 {
		goto q5
	}
	GP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if GP != 2 {
		g5 = GP
		goto f2
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GR = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < GR {
		GS = GQ
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = GR + 1
	Y8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	GS = Y8
q6:
	np = *(*int32)(unsafe.Add(a, uint32(GS)+4))
	GT = *(*int32)(unsafe.Add(a, uint32(np)))
	if GT <= 1073741823 {
		G2 = GT
		ns = np
		G3 = ja
		goto f3
	}
	g6 = np
	g7 = ja
f4:
	G4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G4 {
		d5 = g6
		d6 = g7
		goto am
	}
	G6 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = G6
	if G6 == 0 {
		Hb = av
		Hc = g6
		Hd = g7
		goto f5
	}
	d5 = g6
	d6 = g7
am:
	He = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < He {
		goto f6
	}
	Hf = He + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Hf
	if Hf != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f6:
	Hg = *(*int32)(unsafe.Add(a, uint32(n)))
	if Hg <= 1073741823 {
		goto q7
	}
	cD = d5
	bM = d6
	goto i
qt:
	Gv = 0
	YT = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[315])))
	e0 = Fn7965(m, eZ, YU, Gv)
	a = m.M
	if e0 == 0 {
		jp = eZ
		jq = 2621
		jr = Gv
		goto E
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Gw {
		goto f7
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Gx
	if Gx != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
f7:
	Gy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Gy {
		goto f8
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gz
	if Gz != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f8:
	GA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+56))
	if GB == 0 {
		goto q8
	}
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+4))
	if GC != 0 {
		goto q9
	}
q8:
	YV = *(*int32)(unsafe.Add(a, uint32(GA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = YV
	YW = m.G1
	YX = m.G10
	YY = *(*int32)(unsafe.Add(a, uint32(YX)))
	YZ = m.Env.PyErr_Format(m, YY, YW+67404, b+128)
	a = m.M
	s = J
	t = n
	u = e0
	v = Q
	w = d
	x = 2622
	goto a
q9:
	Y0 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[286])))
	i9 = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, n, Y1)
	a = m.M
	if i9 == 0 {
		s = J
		t = n
		u = e0
		v = Q
		w = d
		x = 2622
		goto a
	}
	GD = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(GD <= 1073741823) {
		cD = i9
		bM = e0
		goto i
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = GE
	if GE == 0 {
		nu = i9
		nv = e0
		goto bg
	}
	cD = i9
	bM = e0
	goto i
q2:
	nm = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	GG = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < GG {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(nn))) = GG + 1
ra:
	GH = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < GH {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(nm))) = GH + 1
rb:
	GI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < GI {
		goto f9
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = GJ
	if GJ != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
f9:
	GK = 2
	g4 = nm
	no = nn
	GL = b + 696
	goto q3
f5:
	m.Env.X_Py_Dealloc(m, Hb)
	a = m.M
	d5 = Hc
	d6 = Hd
	goto am
rc:
	G7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G7 {
		goto ga
	}
	G8 = G7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = G8
	if G8 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ga:
	Zg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(Zg)+112))
	cC = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	if cC != 0 {
		goto rd
	}
	In = 0
	goto ch
gb:
	nI = 2624
	nJ = 0
	goto aN
q5:
	bi = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if bi != 0 {
		goto rc
	}
	goto gb
f3:
	*(*int32)(unsafe.Add(a, uint32(ns))) = G2 + 1
	g6 = ns
	g7 = G3
	goto f4
re:
	jb = *(*int32)(unsafe.Add(a, uint32(av)+16))
	GY = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < GY {
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = GY + 1
rf:
	nr = *(*int32)(unsafe.Add(a, uint32(av)+20))
	GZ = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741824 <= GZ {
		g6 = nr
		g7 = jb
		goto f4
	}
	G2 = GZ
	ns = nr
	G3 = jb
	goto f3
f2:
	if g5 < 3 {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Y9 = m.G1
	Za = m.G25
	Zb = *(*int32)(unsafe.Add(a, uint32(Za)))
	Zc = m.Env.PyErr_Format(m, Zb, Y9+98363, b+80)
	a = m.M
	goto gb
q4:
	GU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if GU == 2 {
		goto re
	}
	g5 = GU
	goto f2
rg:
	nq = 0
	GV = 2624
	if g5 < nq {
		nI = GV
		nJ = nq
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g5
	GW = m.G1
	if g5 == 1 {
		goto rh
	}
	GX = 24710
ri:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = GW + GX
	Zd = m.G25
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)))
	Zf = m.Env.PyErr_Format(m, Ze, GW+49421, b+96)
	a = m.M
	nI = GV
	nJ = nq
	goto aN
rh:
	GX = 98896
	goto ri
rd:
	g8 = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	if g8 == 0 {
		In = 1
		goto ch
	}
	Zh = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	Zi = Fn8223(m, Zh, 2)
	a = m.M
	if !(0 <= Zi) {
		cX = b
		cY = c
		cZ = n
		c0 = g8
		c1 = 2624
		c2 = K
		c3 = cC
		c4 = bi
		c5 = J
		c6 = Q
		c7 = j
		c8 = h
		c9 = i
		da = g
		db = d
		goto j
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < G9 {
		d5 = g8
		d6 = cC
		goto am
	}
	Ha = G9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ha
	if Ha != 0 {
		d5 = g8
		d6 = cC
		goto am
	}
	Hb = bi
	Hc = g8
	Hd = cC
	goto f5
q7:
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Hh
	if Hh != 0 {
		cD = d5
		bM = d6
		goto i
	}
	nu = d5
	nv = d6
	goto bg
hd:
	Zn = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	Zo = m.G43
	if Zn == Zo {
		goto rj
	}
	Hn = b + 700
	g9 = cE
	ny = 0
	Ho = -2147483647
rk:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ny
	aw = Fn7958(m, g9, Hn, Ho)
	a = m.M
	Fn7932(m, ny)
	a = m.M
	Hp = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Hp {
		goto gc
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Hq
	if Hq != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
gc:
	Zp = m.G5
	if aw != 0 {
		goto rl
	}
	s = 0
	t = bn
	u = au
	v = k
	w = Zp
	x = Hi
	goto a
rj:
	nw = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Hj = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < Hj {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(nx))) = Hj + 1
rm:
	Hk = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Hk {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(nw))) = Hk + 1
rn:
	Hl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < Hl {
		goto gd
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = Hm
	if Hm != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
gd:
	Hn = b + 696
	g9 = nw
	ny = nx
	Ho = 2
	goto rk
rl:
	Hr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Zq = m.G21
	if Hr == Zq {
		goto ro
	}
	Zr = m.G20
	if Hr != Zr {
		goto rp
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if Hs != 2 {
		ha = Hs
		goto ge
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(Ht)))
	Hu = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Hu {
		Hv = Ht
		goto rq
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = Hu + 1
	Zs = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Hv = Zs
rq:
	nz = *(*int32)(unsafe.Add(a, uint32(Hv)+4))
	Hw = *(*int32)(unsafe.Add(a, uint32(nz)))
	if Hw <= 1073741823 {
		HD = Hw
		nC = nz
		HE = jc
		goto gf
	}
	hb = nz
	hc = jc
gg:
	HF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < HF {
		d8 = hb
		d9 = hc
		goto an
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = HG
	if HG == 0 {
		HN = hb
		HO = aw
		HP = hc
		goto gh
	}
	d8 = hb
	d9 = hc
an:
	HQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < HQ {
		goto gi
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = HR
	if HR != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
gi:
	HS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if HS <= 1073741823 {
		goto rr
	}
	bN = 0
	bv = d9
	bO = k
	ax = d8
	je = 1
	goto I
gh:
	m.Env.X_Py_Dealloc(m, HO)
	a = m.M
	d8 = HN
	d9 = HP
	goto an
rs:
	HI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < HI {
		goto gj
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = HJ
	if HJ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gj:
	ZE = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(ZE)+112))
	d7 = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	if d7 != 0 {
		goto rt
	}
	Ig = 0
	goto cj
gk:
	nE = 2628
	nF = 0
	nG = HH
	goto aO
rp:
	ZD = m.G5
	bj = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if bj != 0 {
		goto rs
	}
	HH = ZD
	goto gk
gf:
	*(*int32)(unsafe.Add(a, uint32(nC))) = HD + 1
	hb = nC
	hc = HE
	goto gg
ru:
	jd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	HB = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < HB {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = HB + 1
rv:
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	HC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741824 <= HC {
		hb = nB
		hc = jd
		goto gg
	}
	HD = HC
	nC = nB
	HE = jd
	goto gf
ge:
	if ha < 3 {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	Zt = m.G1
	Zu = m.G25
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)))
	Zw = m.Env.PyErr_Format(m, Zv, Zt+98363, b+176)
	a = m.M
	Zx = m.G5
	HH = Zx
	goto gk
ro:
	Hx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if Hx == 2 {
		goto ru
	}
	ha = Hx
	goto ge
rw:
	nA = 0
	Zy = m.G5
	Hy = 2628
	if ha < nA {
		nE = Hy
		nF = nA
		nG = Zy
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ha
	Hz = m.G1
	if ha == 1 {
		goto rx
	}
	HA = 24710
ry:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Hz + HA
	Zz = m.G25
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)))
	ZB = m.Env.PyErr_Format(m, ZA, Hz+49421, b+192)
	a = m.M
	ZC = m.G5
	nE = Hy
	nF = nA
	nG = ZC
	goto aO
rx:
	HA = 98896
	goto ry
rt:
	hd = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	if hd == 0 {
		Ig = 1
		goto cj
	}
	HK = 0
	ZF = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	ZG = Fn8223(m, ZF, 2)
	a = m.M
	ZH = m.G5
	if !(HK <= ZG) {
		cX = b
		cY = c
		cZ = bn
		c0 = hd
		c1 = 2628
		c2 = au
		c3 = d7
		c4 = bj
		c5 = HK
		c6 = k
		c7 = j
		c8 = h
		c9 = i
		da = g
		db = ZH
		goto j
	}
	HL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < HL {
		d8 = hd
		d9 = d7
		goto an
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = HM
	if HM != 0 {
		d8 = hd
		d9 = d7
		goto an
	}
	HN = hd
	HO = bj
	HP = d7
	goto gh
rr:
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = HT
	HU = 0
	HV = 1
	if HT != 0 {
		bN = HU
		bv = d9
		bO = k
		ax = d8
		je = HV
		goto I
	}
	HW = HU
	HX = d8
	HY = k
	HZ = HV
	H0 = d9
	H1 = bn
	goto cm
hb:
	if je == 0 {
		goto rz
	}
	bP = ax
bh:
	hf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if hf != 0 {
		goto rA
	}
	s = bN
	t = bP
	u = bv
	v = bO
	w = d
	x = 2633
	goto a
rz:
	ZJ = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[302])))
	if ZK == 0 {
		goto gl
	}
	ZL = m.G31
	if ax == ZL {
		goto gm
	}
	ZM = m.G30
	if ax == ZM {
		goto gm
	}
	ZN = m.G5
	if ax != ZN {
		goto rB
	}
gm:
	ZO = m.G31
	H8 = base.B2i32(ax == ZO)
rC:
	if H8 == 0 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ax
	jf = 2631
	he = m.Env.PyTuple_FromArray(m, b+696, int32(1))
	a = m.M
	if he == 0 {
		jg = jf
		goto ao
	}
	ZP = m.G23
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)))
	Fn8001(m, ZQ, he, 0)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < H9 {
		jg = jf
		goto ao
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Ia
	if Ia != 0 {
		jg = jf
		goto ao
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = jf
	goto a
gl:
	Ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Ib {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Ib + 1
rD:
	Ic = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Ic {
		bP = d
		goto bh
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Id
	if Id != 0 {
		bP = d
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bP = d
	goto bh
ao:
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = jg
	goto a
rB:
	H7 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if 0 <= H7 {
		H8 = H7
		goto rC
	}
	jg = 2631
	goto ao
rA:
	Ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ie {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Ie + 1
rE:
	*(*int32)(unsafe.Add(a, uint32(hf)+16)) = c
	If = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < If {
		goto rF
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = If + 1
rF:
	*(*int32)(unsafe.Add(a, uint32(hf)+20)) = bP
	if c == 0 {
		dq = bN
		hR = b
		dr = bP
		ds = bv
		dt = bO
		du = g
		dv = d
		dw = h
		hS = hf
		dx = j
		dy = i
		goto u
	}
	hF = bN
	hG = b
	hH = c
	hI = bP
	hJ = bv
	hK = bO
	hL = g
	hM = d
	hN = h
	hO = hf
	hP = j
	hQ = i
	goto bm
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Ig
	Ik = m.G1
	if d7 != 0 {
		goto rG
	}
	Il = 24710
rH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Ik + Il
	ZT = m.G25
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)))
	ZV = m.Env.PyErr_Format(m, ZU, Ik+49421, b+208)
	a = m.M
	ZW = m.G5
	Im = ZW
	goto ha
rG:
	Il = 98896
	goto rH
g7:
	Is = 98896
	goto g8
g5:
	Iz = 98896
	goto g6
g3:
	IN = 98896
	goto g4
g0:
	Js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Js {
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Js + 1
rI:
	*(*int32)(unsafe.Add(a, uint32(jA)+16)) = c
	Jt = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= Jt {
		hn = ea
		jC = f
		jD = y
		jE = g
		jF = d
		jG = h
		ho = jA
		jH = j
		jI = i
		goto B
	}
	nR = Jt
	jB = ea
	nS = f
	nT = d
	nU = jA
	nV = y
	nW = h
	nX = g
	nY = i
	nZ = j
	goto aJ
gY:
	JB = 98896
	goto gZ
gO:
	Kq = 98896
	goto gP
}
func Fn8445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, d, e, l, n, o, p, q, r, s, t, f, g int32
	var u int32
	var v, w, h, i int64
	var x float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G36
	if c != j {
		r = m.G35
		if c != r {
			t = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
			a = m.M
			return t
		}
		x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		s = m.Env.PyFloat_FromDouble(m, base.F64_add(x, float64(-12)))
		a = m.M
		return s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				g = 0 - f
			} else {
				g = f
			}
			u = m.Env.PyLong_FromLong(m, g+-12)
			a = m.M
			return u
		}
		if e != 2 {
			n = m.G36
			o = *(*int32)(unsafe.Add(a, uint32(n)+48))
			p = *(*int32)(unsafe.Add(a, uint32(o)+4))
			q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return q
		}
		v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		h = v<<30 | w
		if d != 0 {
			i = 0 - h
		} else {
			i = h
		}
		l = m.Env.PyLong_FromLongLong(m, i+-12)
		a = m.M
		return l
	}
	k = m.Env.PyLong_FromLong(m, int32(-12))
	a = m.M
	return k
}
